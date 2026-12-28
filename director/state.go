package director

import (
	"fmt"

	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
	"github.com/arrangio/core/grid"
	"github.com/arrangio/core/rules"
	"github.com/arrangio/core/zones"
)

// `State` holds the current spatial grids, movable entities, and active rules
type State struct {
	EntityGrid        *grid.Grid[*entity.Entity]
	ZoneGrid          *grid.Grid[*zones.Zone]
	AllEntities       []*entity.Entity   // `[movable..., static...]`
	Entities          []*entity.Entity   // prefix of `AllEntities` containing only movable entities
	BoundRules        []BoundRule        // all active bound rules
	UnaryRules        []BoundRule        // rules depending only on the subject entity and static zones
	LocalSpatialRules []BoundRule        // rules depending on nearby entities in `EntityGrid`
	Relational        *RelationalPlan    // compiled static-graph pairwise constraints
	Zones             []*zones.Zone      // static zones registered on the scene
	Aggregates        []StatefulIndex    // incremental aggregate indexes evaluated in O(1)
	RuleCtx           *rules.RuleContext // reusable query buffers passed into `Rule.Evaluate`
	MaxRadius         int64              // largest `MaxInfluenceRadius` among `LocalSpatialRules`
	Domains           []PlacementDomain  // optional per-entity placement domain
	SlotGroups        []*SlotGroup       // discrete slot groups referenced by `DomainSlots`

	rotationMasks []geometry.RotationMask // cached `Def.RotationMask` per entity in `Entities`
	entitySlots   []int32                 // current slot index per entity (`NoSlot` if none)
}

// `BindHard` wraps raw rules into mandatory `BoundRule` values with weight 1.0
func BindHard(raw []rules.Rule) []BoundRule {
	out := make([]BoundRule, len(raw))
	for i, r := range raw {
		out[i] = Hard(r)
	}
	return out
}

// `NewState` filters out static entities, computes `MaxRadius`, and initializes `RuleCtx`
func NewState(
	eGrid *grid.Grid[*entity.Entity],
	zGrid *grid.Grid[*zones.Zone],
	allEntities []*entity.Entity,
	ruleSet []BoundRule,
) *State {
	var movable []*entity.Entity
	var static []*entity.Entity
	var rotationMasks []geometry.RotationMask

	for _, e := range allEntities {
		if e.Def.IsStatic {
			static = append(static, e)
			continue
		}
		movable = append(movable, e)
		rotationMasks = append(rotationMasks, e.Def.RotationMask)
	}

	combined := make([]*entity.Entity, 0, len(movable)+len(static))
	combined = append(combined, movable...)
	combined = append(combined, static...)

	var unaryRules []BoundRule
	var localRules []BoundRule
	maxRadius := int64(0)
	for _, br := range ruleSet {
		if ur, ok := br.Rule.(rules.UnaryRule); ok && ur.IsUnary() {
			unaryRules = append(unaryRules, br)
			continue
		}
		localRules = append(localRules, br)
		if rr, ok := br.Rule.(rules.RadiusRule); ok {
			rad := rr.MaxInfluenceRadius()
			if rad > maxRadius {
				maxRadius = rad
			}
		}
	}

	entitySlots := make([]int32, len(movable))
	for i := range movable {
		entitySlots[i] = NoSlot
	}

	return &State{
		EntityGrid:        eGrid,
		ZoneGrid:          zGrid,
		AllEntities:       combined,
		Entities:          combined[:len(movable)],
		BoundRules:        ruleSet,
		UnaryRules:        unaryRules,
		LocalSpatialRules: localRules,
		RuleCtx: &rules.RuleContext{
			EntityGrid: eGrid,
			ZoneGrid:   zGrid,
			EntityQCtx: grid.NewQueryContext[*entity.Entity](64),
			ZoneQCtx:   grid.NewQueryContext[*zones.Zone](16),
		},
		MaxRadius:     maxRadius,
		rotationMasks: rotationMasks,
		entitySlots:   entitySlots,
	}
}

// `RotationMasks` returns the rotation masks slice in the same order as `State.Entities`
func (s *State) RotationMasks() []geometry.RotationMask {
	return s.rotationMasks
}

// `SetPlacement` binds each `State.Entities[i]` to its allowed `domains[i]` and shared `slotGroups`
func (s *State) SetPlacement(domains []PlacementDomain, slotGroups []*SlotGroup) {
	s.Domains = domains
	s.SlotGroups = slotGroups
}

// `SetRelational` validates and attaches `plan` to `s`
func (s *State) SetRelational(plan *RelationalPlan) error {
	if plan == nil {
		s.Relational = nil
		return nil
	}
	if len(plan.CSR.Offsets) != len(s.Entities)+1 {
		return fmt.Errorf("relational plan CSR offsets length %d does not match movable entities %d", len(plan.CSR.Offsets), len(s.Entities)+1)
	}
	for i, t := range plan.Terms {
		if int(t.A) >= len(s.AllEntities) || int(t.B) >= len(s.AllEntities) {
			return fmt.Errorf("relational term %d entity index (%d, %d) out of range %d", i, t.A, t.B, len(s.AllEntities))
		}
		if t.Kind == RelDistance && t.AuxID >= metricCustomBase {
			if int(t.AuxID-metricCustomBase) >= len(plan.CustomMetrics) {
				return fmt.Errorf("relational term %d custom metric index %d out of range", i, t.AuxID-metricCustomBase)
			}
		}
		if t.Kind == RelCustom {
			if int(t.AuxID) >= len(plan.CustomEvals) {
				return fmt.Errorf("relational term %d custom evaluator index %d out of range", i, t.AuxID)
			}
		}
	}
	s.Relational = plan
	return nil
}

// `SetZones` stores the static zones associated with `s`
func (s *State) SetZones(z []*zones.Zone) {
	s.Zones = z
}

// `SetAggregates` filters nil entries, resets each index on `State.Entities`, and attaches them to `s`
func (s *State) SetAggregates(indexes ...StatefulIndex) {
	if len(indexes) == 0 {
		s.Aggregates = nil
		return
	}
	active := make([]StatefulIndex, 0, len(indexes))
	for _, idx := range indexes {
		if idx == nil {
			continue
		}
		idx.Reset(s.Entities)
		active = append(active, idx)
	}
	if len(active) == 0 {
		s.Aggregates = nil
		return
	}
	s.Aggregates = active
}

// `IsPlaced` reports whether `State.Entities[entityIdx]` is currently placed on the scene
func (s *State) IsPlaced(entityIdx int) bool {
	return s.Entities[entityIdx].State.Placed
}

// `SlotOf` returns the current slot index of `State.Entities[entityIdx]` or `NoSlot`
func (s *State) SlotOf(entityIdx int) int32 {
	if len(s.entitySlots) == 0 {
		return NoSlot
	}
	return s.entitySlots[entityIdx]
}

// `PoseOf` returns the complete `Pose` of `State.Entities[entityIdx]`
func (s *State) PoseOf(entityIdx int) Pose {
	p := PoseOf(s.Entities[entityIdx])
	p.Slot = s.SlotOf(entityIdx)
	return p
}

// `SetEntityPlacement` updates slot and placed flags for `entityIdx` and syncs `SlotGroup`, `EntityGrid`, and `Aggregates`
func (s *State) SetEntityPlacement(entityIdx int, slot int32, placed bool) {
	if entityIdx < 0 || entityIdx >= len(s.Entities) {
		return
	}
	e := s.Entities[entityIdx]
	isSlotDom := entityIdx < len(s.Domains) &&
		s.Domains[entityIdx].Kind == DomainSlots &&
		int(s.Domains[entityIdx].SlotGroup) < len(s.SlotGroups)

	wasPlaced := e.State.Placed
	oldMin, oldMax := e.WorldBounds()
	oldSlot := s.SlotOf(entityIdx)

	if isSlotDom && wasPlaced && oldSlot != NoSlot {
		s.SlotGroups[s.Domains[entityIdx].SlotGroup].Release(oldSlot)
	}
	if !placed {
		slot = NoSlot
	}

	e.State.Placed = placed
	if placed && slot != NoSlot && isSlotDom {
		sg := s.SlotGroups[s.Domains[entityIdx].SlotGroup]
		if slot >= 0 && int(slot) < len(sg.Slots) && sg.IsFree(slot) {
			e.State.Anchor = sg.Slots[slot].Anchor
			sg.Occupy(slot, int32(entityIdx)) // #nosec G115 -- entity count fits in int32
		} else {
			slot = NoSlot
		}
	}
	if len(s.entitySlots) == len(s.Entities) {
		s.entitySlots[entityIdx] = slot
	}

	if s.EntityGrid != nil {
		switch {
		case wasPlaced && !placed:
			s.EntityGrid.Remove(e)
		case !wasPlaced && placed:
			s.EntityGrid.Insert(e)
		case wasPlaced && placed:
			newMin, newMax := e.WorldBounds()
			if oldMin != newMin || oldMax != newMax {
				s.EntityGrid.Move(e, oldMin, oldMax, newMin, newMax)
			}
		}
	}

	for _, idx := range s.Aggregates {
		idx.Reset(s.Entities)
	}
}
