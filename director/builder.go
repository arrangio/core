package director

import (
	"fmt"
	"math"
	"math/bits"
	"reflect"

	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
	"github.com/arrangio/core/grid"
	"github.com/arrangio/core/rules"
	"github.com/arrangio/core/zones"
)

type initialSlotCfg struct {
	slot   int32
	placed bool
}

// `Builder` gathers scene entities, zones, domains, and rules and compiles them into a `State`
type Builder struct {
	worldMin geometry.Point64
	worldMax geometry.Point64
	cellSize int64

	entities         []*entity.Entity
	zones            []*zones.Zone
	slotGroups       []*SlotGroup
	domainsByID      map[uint64]PlacementDomain
	initialSlots     map[uint64]initialSlotCfg
	boundRules       []BoundRule
	distanceRules    []rules.DistanceRule
	pairRules        []rules.PairRule
	maxExpandedTerms int
	unplacedRules    []rules.UnplacedPenaltyRule
	zoneLoadRules    []rules.ZoneLoadRule
	bboxRules        []rules.BoundingBoxRule
	customAggregates []StatefulIndex
	errs             []error
}

// `NewBuilder` creates a scene builder for `[worldMin, worldMax)` with spatial grid cell size `cellSize`
func NewBuilder(worldMin, worldMax geometry.Point64, cellSize int64) *Builder {
	return &Builder{
		worldMin:     worldMin,
		worldMax:     worldMax,
		cellSize:     cellSize,
		domainsByID:  make(map[uint64]PlacementDomain),
		initialSlots: make(map[uint64]initialSlotCfg),
	}
}

// `AddEntities` appends movable or static entities to the scene
func (b *Builder) AddEntities(entities ...*entity.Entity) *Builder {
	b.entities = append(b.entities, entities...)
	return b
}

// `AddZones` appends static spatial zones to the scene
func (b *Builder) AddZones(z ...*zones.Zone) *Builder {
	b.zones = append(b.zones, z...)
	return b
}

// `AddSlotGroup` registers a discrete `SlotGroup` and returns its `SlotGroup` index
func (b *Builder) AddSlotGroup(group *SlotGroup) uint16 {
	idx := len(b.slotGroups)
	b.slotGroups = append(b.slotGroups, group)
	return uint16(idx) // #nosec G115 -- slot group count fits in uint16
}

// `SetDomain` sets the allowed `PlacementDomain` for the movable entity with `entityID`
func (b *Builder) SetDomain(entityID uint64, domain PlacementDomain) *Builder {
	b.domainsByID[entityID] = domain
	return b
}

// `SetEntitySlot` sets the starting slot index and `placed` flag for `entityID`
func (b *Builder) SetEntitySlot(entityID uint64, slot int32, placed bool) *Builder {
	b.initialSlots[entityID] = initialSlotCfg{slot: slot, placed: placed}
	return b
}

// `AddHardRule` registers any supported rule as mandatory with weight `1.0`
func (b *Builder) AddHardRule(rule any) *Builder {
	return b.addRule(rule, true, 1.0)
}

// `AddHardRuleWeighted` registers any supported rule as mandatory with custom `weight`
func (b *Builder) AddHardRuleWeighted(rule any, weight float64) *Builder {
	return b.addRule(rule, true, weight)
}

// `AddSoftRule` registers any supported rule as optional with custom `weight`
func (b *Builder) AddSoftRule(rule any, weight float64) *Builder {
	return b.addRule(rule, false, weight)
}

// `MaxExpandedTerms` caps the number of expanded relational terms during compilation
func (b *Builder) MaxExpandedTerms(limit int) *Builder {
	b.maxExpandedTerms = limit
	return b
}

// `AddAggregate` attaches a custom `StatefulIndex` directly to the built state
func (b *Builder) AddAggregate(idx StatefulIndex) *Builder {
	b.customAggregates = append(b.customAggregates, idx)
	return b
}

func (b *Builder) addRule(rule any, isHard bool, weight float64) *Builder {
	if math.IsNaN(weight) || math.IsInf(weight, 0) || weight <= 0 {
		b.errs = append(b.errs, fmt.Errorf("rule weight %v must be finite and > 0", weight))
		return b
	}
	if rule == nil || isTypedNil(rule) {
		b.errs = append(b.errs, fmt.Errorf("rule cannot be nil"))
		return b
	}
	if v, ok := rule.(rules.Validatable); ok {
		if err := v.Validate(); err != nil {
			b.errs = append(b.errs, err)
			return b
		}
	}

	switch r := rule.(type) {
	case rules.Rule:
		if isHard {
			b.boundRules = append(b.boundRules, HardWeighted(r, weight))
		} else {
			b.boundRules = append(b.boundRules, Soft(r, weight))
		}
	case rules.DistanceRule:
		r.IsHard = isHard
		r.Weight = weight
		b.distanceRules = append(b.distanceRules, r)
	case *rules.DistanceRule:
		cp := *r
		cp.IsHard = isHard
		cp.Weight = weight
		b.distanceRules = append(b.distanceRules, cp)
	case rules.PairRule:
		r.IsHard = isHard
		r.Weight = weight
		b.pairRules = append(b.pairRules, r)
	case *rules.PairRule:
		cp := *r
		cp.IsHard = isHard
		cp.Weight = weight
		b.pairRules = append(b.pairRules, cp)
	case rules.UnplacedPenaltyRule:
		r.IsHard = isHard
		r.Weight = weight
		b.unplacedRules = append(b.unplacedRules, r)
	case *rules.UnplacedPenaltyRule:
		cp := *r
		cp.IsHard = isHard
		cp.Weight = weight
		b.unplacedRules = append(b.unplacedRules, cp)
	case rules.ZoneLoadRule:
		r.IsHard = isHard
		r.Weight = weight
		b.zoneLoadRules = append(b.zoneLoadRules, r)
	case *rules.ZoneLoadRule:
		cp := *r
		cp.IsHard = isHard
		cp.Weight = weight
		b.zoneLoadRules = append(b.zoneLoadRules, cp)
	case rules.BoundingBoxRule:
		r.IsHard = isHard
		r.Weight = weight
		b.bboxRules = append(b.bboxRules, r)
	case *rules.BoundingBoxRule:
		cp := *r
		cp.IsHard = isHard
		cp.Weight = weight
		b.bboxRules = append(b.bboxRules, cp)
	default:
		b.errs = append(b.errs, fmt.Errorf("unsupported rule type %T", rule))
	}
	return b
}

func isTypedNil(v any) bool {
	rv := reflect.ValueOf(v)
	return rv.Kind() == reflect.Pointer && rv.IsNil()
}

// `Build` validates all inputs, builds spatial grids, compiles plans, and returns the ready `State`
func (b *Builder) Build() (*State, error) {
	if len(b.errs) > 0 {
		return nil, b.errs[0]
	}
	if b.worldMin.X >= b.worldMax.X || b.worldMin.Y >= b.worldMax.Y || b.worldMin.Z >= b.worldMax.Z {
		return nil, fmt.Errorf("invalid world bounds [%+v, %+v)", b.worldMin, b.worldMax)
	}
	shiftBits, err := cellShiftForSize(b.cellSize)
	if err != nil {
		return nil, err
	}
	for i, sg := range b.slotGroups {
		if sg == nil {
			return nil, fmt.Errorf("slot group %d cannot be nil", i)
		}
	}

	entityIDs := make(map[uint64]struct{}, len(b.entities))
	movableByID := make(map[uint64]*entity.Entity, len(b.entities))
	for i, e := range b.entities {
		if e == nil {
			return nil, fmt.Errorf("entity %d cannot be nil", i)
		}
		if e.Def == nil {
			return nil, fmt.Errorf("entity %d (id %d) has nil Def", i, e.ID)
		}
		if e.State == nil {
			return nil, fmt.Errorf("entity %d (id %d) has nil State", i, e.ID)
		}
		if _, dup := entityIDs[e.ID]; dup {
			return nil, fmt.Errorf("duplicate entity id %d", e.ID)
		}
		entityIDs[e.ID] = struct{}{}
		if !e.Def.IsStatic {
			movableByID[e.ID] = e
		}
	}

	zoneIDs := make(map[uint64]struct{}, len(b.zones))
	for i, z := range b.zones {
		if z == nil {
			return nil, fmt.Errorf("zone %d cannot be nil", i)
		}
		if _, dup := zoneIDs[z.ID]; dup {
			return nil, fmt.Errorf("duplicate zone id %d", z.ID)
		}
		zoneIDs[z.ID] = struct{}{}
	}

	for id, dom := range b.domainsByID {
		if _, ok := movableByID[id]; !ok {
			return nil, fmt.Errorf("SetDomain target %d is not a movable entity", id)
		}
		if dom.Kind == DomainSlots && int(dom.SlotGroup) >= len(b.slotGroups) {
			return nil, fmt.Errorf("entity %d references missing slot group %d", id, dom.SlotGroup)
		}
	}

	usedSlots := make(map[uint64]uint64, len(b.initialSlots))
	for id, cfg := range b.initialSlots {
		if _, ok := movableByID[id]; !ok {
			return nil, fmt.Errorf("SetEntitySlot target %d is not a movable entity", id)
		}
		if !cfg.placed || cfg.slot == NoSlot {
			continue
		}
		dom, hasDom := b.domainsByID[id]
		if !hasDom || dom.Kind != DomainSlots {
			return nil, fmt.Errorf("entity %d sets slot %d without DomainSlots", id, cfg.slot)
		}
		sg := b.slotGroups[dom.SlotGroup]
		if cfg.slot < 0 || int(cfg.slot) >= len(sg.Slots) {
			return nil, fmt.Errorf("entity %d slot %d out of range [0, %d)", id, cfg.slot, len(sg.Slots))
		}
		if !sg.IsFree(cfg.slot) {
			return nil, fmt.Errorf("entity %d slot %d in group %d is already occupied", id, cfg.slot, dom.SlotGroup)
		}
		key := uint64(dom.SlotGroup)<<32 | uint64(uint32(cfg.slot)) // #nosec G115 -- cfg.slot >= 0 checked above
		if prevID, dup := usedSlots[key]; dup {
			return nil, fmt.Errorf("slot %d in group %d assigned to both entity %d and %d", cfg.slot, dom.SlotGroup, prevID, id)
		}
		usedSlots[key] = id
	}

	eCap := len(b.entities) * 8
	if eCap < 64 {
		eCap = 64
	}
	eGrid, err := grid.NewGrid[*entity.Entity](
		shiftBits,
		b.worldMin.X, b.worldMin.Y, b.worldMin.Z,
		b.worldMax.X, b.worldMax.Y, b.worldMax.Z,
		eCap,
	)
	if err != nil {
		return nil, fmt.Errorf("create entity grid: %w", err)
	}

	zCap := len(b.zones) * 4
	if zCap < 16 {
		zCap = 16
	}
	zGrid, err := grid.NewGrid[*zones.Zone](
		shiftBits,
		b.worldMin.X, b.worldMin.Y, b.worldMin.Z,
		b.worldMax.X, b.worldMax.Y, b.worldMax.Z,
		zCap,
	)
	if err != nil {
		return nil, fmt.Errorf("create zone grid: %w", err)
	}
	for _, z := range b.zones {
		if !zGrid.Insert(z) {
			return nil, fmt.Errorf("zone %d out of world bounds", z.ID)
		}
	}

	for id, cfg := range b.initialSlots {
		e := movableByID[id]
		if !cfg.placed {
			e.State.Placed = false
			continue
		}
		e.State.Placed = true
		if cfg.slot != NoSlot {
			dom := b.domainsByID[id]
			e.State.Anchor = b.slotGroups[dom.SlotGroup].Slots[cfg.slot].Anchor
		}
	}

	for _, e := range b.entities {
		if !e.State.Placed {
			continue
		}
		if !eGrid.Insert(e) {
			return nil, fmt.Errorf("entity %d out of world bounds", e.ID)
		}
	}

	state := NewState(eGrid, zGrid, b.entities, b.boundRules)
	state.SetZones(b.zones)

	if len(b.domainsByID) > 0 || len(b.slotGroups) > 0 {
		domains := make([]PlacementDomain, len(state.Entities))
		defaultDom := PlacementDomain{
			Kind: DomainBox,
			Min:  b.worldMin,
			Max:  b.worldMax,
			Step: geometry.Point64{X: 1, Y: 1, Z: 1},
		}
		for i, e := range state.Entities {
			if dom, ok := b.domainsByID[e.ID]; ok {
				domains[i] = dom
			} else {
				domains[i] = defaultDom
			}
		}
		state.SetPlacement(domains, b.slotGroups)
	}

	if len(b.initialSlots) > 0 {
		for i, e := range state.Entities {
			if cfg, ok := b.initialSlots[e.ID]; ok {
				state.SetEntityPlacement(i, cfg.slot, cfg.placed)
			}
		}
	}

	if len(b.distanceRules) > 0 || len(b.pairRules) > 0 {
		plan, err := CompileRelational(state, RelationalSpecs{
			DistanceRules:    b.distanceRules,
			PairRules:        b.pairRules,
			MaxExpandedTerms: b.maxExpandedTerms,
		})
		if err != nil {
			return nil, fmt.Errorf("compile relational rules: %w", err)
		}
		if err := state.SetRelational(plan); err != nil {
			return nil, err
		}
	}

	aggs, err := b.buildAggregates()
	if err != nil {
		return nil, err
	}
	if len(aggs) > 0 {
		state.SetAggregates(aggs...)
	}

	return state, nil
}

func (b *Builder) buildAggregates() ([]StatefulIndex, error) {
	total := len(b.unplacedRules) + len(b.zoneLoadRules) + len(b.bboxRules) + len(b.customAggregates)
	if total == 0 {
		return nil, nil
	}
	aggs := make([]StatefulIndex, 0, total)
	for i, r := range b.unplacedRules {
		idx, err := NewUnplacedPenaltyIndex(r)
		if err != nil {
			return nil, fmt.Errorf("unplaced rule %d: %w", i, err)
		}
		aggs = append(aggs, idx)
	}
	for i, r := range b.zoneLoadRules {
		idx, err := NewZoneLoadIndex(r, b.zones)
		if err != nil {
			return nil, fmt.Errorf("zone load rule %d: %w", i, err)
		}
		aggs = append(aggs, idx)
	}
	for i, r := range b.bboxRules {
		idx, err := NewBoundingBoxIndex(r)
		if err != nil {
			return nil, fmt.Errorf("bounding box rule %d: %w", i, err)
		}
		aggs = append(aggs, idx)
	}
	aggs = append(aggs, b.customAggregates...)
	return aggs, nil
}

func cellShiftForSize(cellSize int64) (uint8, error) {
	if cellSize <= 0 {
		return 0, fmt.Errorf("cell size %d must be > 0", cellSize)
	}
	shift := bits.Len64(uint64(cellSize - 1))
	if shift > 30 {
		return 0, fmt.Errorf("cell size %d is too large", cellSize)
	}
	return uint8(shift), nil // #nosec G115 -- bounded <= 30 above
}
