package director

import (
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
	Entities          []*entity.Entity   // only movable entities
	BoundRules        []BoundRule        // all active bound rules
	UnaryRules        []BoundRule        // rules depending only on the subject entity and static zones
	LocalSpatialRules []BoundRule        // rules depending on nearby entities in `EntityGrid`
	RuleCtx           *rules.RuleContext // reusable query buffers passed into `Rule.Evaluate`
	MaxRadius         int64              // largest `MaxInfluenceRadius` among `LocalSpatialRules`

	rotationMasks []geometry.RotationMask // cached `Def.RotationMask` per entity in `Entities`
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
	var rotationMasks []geometry.RotationMask

	for _, e := range allEntities {
		if e.Def.IsStatic {
			continue
		}
		movable = append(movable, e)
		rotationMasks = append(rotationMasks, e.Def.RotationMask)
	}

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

	return &State{
		EntityGrid:        eGrid,
		ZoneGrid:          zGrid,
		Entities:          movable,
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
	}
}

// `RotationMasks` returns the rotation masks slice in the same order as `State.Entities`
func (s *State) RotationMasks() []geometry.RotationMask {
	return s.rotationMasks
}
