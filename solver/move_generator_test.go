package solver_test

import (
	"testing"

	"github.com/arrangio/core/director"
	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
	"github.com/arrangio/core/rules"
	"github.com/arrangio/core/solver"
)

func TestMoveGenerator(t *testing.T) {
	def := &entity.EntityDef{Shape: &geometry.Box{W: 2, H: 2, D: 2}, RotationMask: geometry.RotNone}
	e := entity.NewEntity(def, 1, rules.Selector{MatchAny: true}.Mask, geometry.Point64{X: 0, Y: 0, Z: 0})
	state := &director.State{Entities: []*entity.Entity{e}}
	gen := solver.NewMoveGenerator(42, geometry.Point64{}, geometry.Point64{X: 10, Y: 10, Z: 10}, solver.DefaultMoveWeights)

	t.Run("unbiased shifts", func(t *testing.T) {
		negXSeen := false
		for range 200 {
			m, ok := gen.NextRandom(state)
			if !ok {
				t.Fatalf("expected NextRandom to produce a move")
			}
			if m.Kind == director.MoveShift {
				ed := m.Edits[0]
				if ed.After == ed.Before {
					t.Fatalf("expected non-zero shift delta, got %+v", ed)
				}
				if ed.After.X < ed.Before.X {
					negXSeen = true
				}
			}
		}
		if !negXSeen {
			t.Errorf("expected negative X shifts to be generated")
		}
	})
}
