package solver_test

import (
	"math"
	"testing"

	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
	"github.com/arrangio/core/rules"
	"github.com/arrangio/core/solver"
)

func TestMoves(t *testing.T) {
	tests := []SolverTestCase{
		{
			Name: "ShiftMove: apply and revert updates anchor and delta correctly",
			Entities: []entity.TestEntity{
				{ID: 1, Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}, W: 2, H: 2, D: 2},
				{ID: 2, Anchor: geometry.Point64{X: 1, Y: 1, Z: 1}, W: 2, H: 2, D: 2},
			},
			Rules: []rules.Rule{
				&rules.NoCollisionRule{
					Target:   rules.Selector{MatchAny: true},
					Obstacle: rules.Selector{MatchAny: true},
				},
			},
			Run: func(t *testing.T, rig *TestRig) {
				e2 := rig.GetEntity(2)
				initialScore := rig.Director.CalculateTotalScore()

				oldAnchor := e2.State.Anchor
				newAnchor := geometry.Point64{X: 10, Y: 0, Z: 0}

				move := &solver.ShiftMove{
					Target:    e2,
					OldAnchor: oldAnchor,
					NewAnchor: newAnchor,
				}

				delta := move.Apply(rig.Director)

				if math.Abs(delta-(-2.0)) > 1e-9 {
					t.Errorf("expected delta -2.0, got %f", delta)
				}
				if e2.State.Anchor != newAnchor {
					t.Errorf("expected anchor %v, got %v", newAnchor, e2.State.Anchor)
				}

				newTotalScore := rig.Director.CalculateTotalScore()
				if math.Abs(delta-(newTotalScore-initialScore)) > 1e-9 {
					t.Errorf("CalculateDelta = %f, but actual difference is %f", delta, newTotalScore-initialScore)
				}

				move.Revert(rig.Director)
				if e2.State.Anchor != oldAnchor {
					t.Errorf("expected anchor %v after revert, got %v", oldAnchor, e2.State.Anchor)
				}

				revertedScore := rig.Director.CalculateTotalScore()
				if math.Abs(revertedScore-initialScore) > 1e-9 {
					t.Errorf("expected reverted score %f, got %f", initialScore, revertedScore)
				}
			},
		},
		{
			Name: "TeleportMove: apply and revert correctly handles large jumps",
			Entities: []entity.TestEntity{
				{ID: 1, Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}, W: 2, H: 2, D: 2},
				{ID: 2, Anchor: geometry.Point64{X: 1, Y: 1, Z: 1}, W: 2, H: 2, D: 2},
			},
			Rules: []rules.Rule{
				&rules.NoCollisionRule{
					Target:   rules.Selector{MatchAny: true},
					Obstacle: rules.Selector{MatchAny: true},
				},
			},
			Run: func(t *testing.T, rig *TestRig) {
				e2 := rig.GetEntity(2)
				initialScore := rig.Director.CalculateTotalScore()

				oldAnchor := e2.State.Anchor
				newAnchor := geometry.Point64{X: 100, Y: 100, Z: 100}

				move := &solver.TeleportMove{
					Target:    e2,
					OldAnchor: oldAnchor,
					NewAnchor: newAnchor,
				}

				delta := move.Apply(rig.Director)

				if math.Abs(delta-(-2.0)) > 1e-9 {
					t.Errorf("expected delta -2.0, got %f", delta)
				}
				if e2.State.Anchor != newAnchor {
					t.Errorf("expected anchor %v, got %v", newAnchor, e2.State.Anchor)
				}

				newTotalScore := rig.Director.CalculateTotalScore()
				if math.Abs(delta-(newTotalScore-initialScore)) > 1e-9 {
					t.Errorf("CalculateDelta = %f, but actual difference is %f", delta, newTotalScore-initialScore)
				}

				move.Revert(rig.Director)
				if e2.State.Anchor != oldAnchor {
					t.Errorf("expected anchor %v after revert, got %v", oldAnchor, e2.State.Anchor)
				}

				revertedScore := rig.Director.CalculateTotalScore()
				if math.Abs(revertedScore-initialScore) > 1e-9 {
					t.Errorf("expected reverted score %f, got %f", initialScore, revertedScore)
				}
			},
		},
		{
			Name: "RotationMove: apply and revert updates state and grid correctly",
			Entities: []entity.TestEntity{
				{ID: 1, Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}, W: 10, H: 2, D: 2, RotationMask: (1 << 24) - 1, Rotation: 0},
				{ID: 2, Anchor: geometry.Point64{X: 5, Y: 0, Z: 0}, W: 2, H: 2, D: 2, RotationMask: (1 << 24) - 1, Rotation: 0},
			},
			Rules: []rules.Rule{
				&rules.NoCollisionRule{
					Target:   rules.Selector{MatchAny: true},
					Obstacle: rules.Selector{MatchAny: true},
				},
			},
			Run: func(t *testing.T, rig *TestRig) {
				e1 := rig.GetEntity(1)
				initialScore := rig.Director.CalculateTotalScore()

				oldRot := e1.State.Rotation
				newRot := uint8(2)

				move := &solver.RotationMove{
					Target: e1,
					OldRot: oldRot,
					NewRot: newRot,
				}

				delta := move.Apply(rig.Director)

				if e1.State.Rotation != newRot {
					t.Errorf("expected rotation %d, got %d", newRot, e1.State.Rotation)
				}

				newTotalScore := rig.Director.CalculateTotalScore()
				if math.Abs(delta-(newTotalScore-initialScore)) > 1e-9 {
					t.Errorf("CalculateDelta = %f, but actual difference is %f", delta, newTotalScore-initialScore)
				}

				move.Revert(rig.Director)
				if e1.State.Rotation != oldRot {
					t.Errorf("expected rotation %d after revert, got %d", oldRot, e1.State.Rotation)
				}

				revertedScore := rig.Director.CalculateTotalScore()
				if math.Abs(revertedScore-initialScore) > 1e-9 {
					t.Errorf("expected reverted score %f, got %f", initialScore, revertedScore)
				}
			},
		},
		{
			Name: "RotationMove: preserves worldMin across all rotations and restores anchor on revert",
			Entities: []entity.TestEntity{
				{ID: 1, Anchor: geometry.Point64{X: 10, Y: 20, Z: 30}, W: 10, H: 4, D: 2, RotationMask: (1 << 24) - 1, Rotation: 0},
			},
			Rules: []rules.Rule{},
			Run: func(t *testing.T, rig *TestRig) {
				e1 := rig.GetEntity(1)
				origAnchor := e1.State.Anchor
				origMin, _ := e1.WorldBounds()

				for newRot := uint8(1); newRot < 24; newRot++ {
					move := &solver.RotationMove{
						Target: e1,
						OldRot: 0,
						NewRot: newRot,
					}
					move.Apply(rig.Director)

					gotMin, _ := e1.WorldBounds()
					if gotMin != origMin {
						t.Fatalf("rot %d: expected worldMin %v, got %v", newRot, origMin, gotMin)
					}

					move.Revert(rig.Director)
					revMin, _ := e1.WorldBounds()
					if e1.State.Anchor != origAnchor || e1.State.Rotation != 0 || revMin != origMin {
						t.Fatalf("rot %d revert: anchor=%v rot=%d min=%v", newRot, e1.State.Anchor, e1.State.Rotation, revMin)
					}
				}
			},
		},
	}

	for _, tc := range tests {
		RunSolverTest(t, tc)
	}
}

func TestMoveGenerator(t *testing.T) {
	def := &entity.EntityDef{Shape: &geometry.Box{W: 2, H: 2, D: 2}, RotationMask: geometry.RotNone}
	e := entity.NewEntity(def, 1, rules.Selector{MatchAny: true}.Mask, geometry.Point64{X: 0, Y: 0, Z: 0})
	state := &solver.State{Entities: []*entity.Entity{e}}
	gen := solver.NewMoveGenerator(42, geometry.Point64{}, geometry.Point64{X: 10, Y: 10, Z: 10}, solver.DefaultMoveWeights)

	t.Run("unbiased shifts", func(t *testing.T) {
		negXSeen := false
		for range 200 {
			m := gen.NextRandom(state)
			if sm, ok := m.(*solver.ShiftMove); ok {
				if sm.NewAnchor == sm.OldAnchor {
					t.Fatalf("expected non-zero shift delta, got %+v", sm)
				}
				if sm.NewAnchor.X < sm.OldAnchor.X {
					negXSeen = true
				}
			}
		}
		if !negXSeen {
			t.Errorf("expected negative X shifts to be generated")
		}
	})
}
