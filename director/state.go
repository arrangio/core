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
	EntityGrid *grid.Grid[*entity.Entity]
	ZoneGrid   *grid.Grid[*zones.Zone]
	Entities   []*entity.Entity   // only movable entities
	Rules      []rules.Rule       // active rules evaluated for each movable entity
	RuleCtx    *rules.RuleContext // reusable query buffers passed into `Rule.Evaluate`
	MaxRadius  int64              // largest `MaxInfluenceRadius` among all rules, used to expand neighbor search

	rotationMasks []geometry.RotationMask // cached `Def.RotationMask` per entity in `Entities`
}

// `NewState` filters out static entities, computes `MaxRadius`, and initializes `RuleCtx`
func NewState(
	eGrid *grid.Grid[*entity.Entity],
	zGrid *grid.Grid[*zones.Zone],
	allEntities []*entity.Entity,
	ruleSet []rules.Rule,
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

	maxRadius := int64(0)
	for _, r := range ruleSet {
		if rr, ok := r.(rules.RadiusRule); ok {
			rad := rr.MaxInfluenceRadius()
			if rad > maxRadius {
				maxRadius = rad
			}
		}
	}

	return &State{
		EntityGrid: eGrid,
		ZoneGrid:   zGrid,
		Entities:   movable,
		Rules:      ruleSet,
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
