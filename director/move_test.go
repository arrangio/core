package director_test

import (
	"testing"

	"github.com/arrangio/core/director"
	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
	"github.com/arrangio/core/rules"
)

func TestMoves(t *testing.T) {
	tests := []DirectorTestCase{
		{
			Name: "ShiftOp: apply and revert updates anchor and delta correctly",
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
				e2 := rig.Entities[1]
				initialScore := rig.Director.CalculateTotalScore()
				oldAnchor := e2.State.Anchor

				move := director.ShiftOp(rig.State, 1, 9, -1, -1)
				delta := rig.Director.ApplyMove(move)
				wantDelta := director.Score{Hard: -2 * director.ScoreScale}
				if delta != wantDelta {
					t.Errorf("expected delta %+v, got %+v", wantDelta, delta)
				}
				wantAnchor := geometry.Point64{X: 10, Y: 0, Z: 0}
				if e2.State.Anchor != wantAnchor {
					t.Errorf("expected anchor %v, got %v", wantAnchor, e2.State.Anchor)
				}

				newTotal := rig.Director.CalculateTotalScore()
				if delta != newTotal.Sub(initialScore) {
					t.Errorf("ApplyMove delta = %+v, actual difference = %+v", delta, newTotal.Sub(initialScore))
				}

				rig.Director.RevertMove(move)
				if e2.State.Anchor != oldAnchor {
					t.Errorf("expected anchor %v after revert, got %v", oldAnchor, e2.State.Anchor)
				}
				if reverted := rig.Director.CalculateTotalScore(); reverted != initialScore {
					t.Errorf("expected reverted score %+v, got %+v", initialScore, reverted)
				}
			},
		},
		{
			Name: "TeleportOp: apply and revert correctly handles large jumps",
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
				e2 := rig.Entities[1]
				initialScore := rig.Director.CalculateTotalScore()
				oldAnchor := e2.State.Anchor
				newAnchor := geometry.Point64{X: 100, Y: 100, Z: 100}

				move := director.TeleportOp(rig.State, 1, newAnchor)
				delta := rig.Director.ApplyMove(move)
				wantDelta := director.Score{Hard: -2 * director.ScoreScale}
				if delta != wantDelta {
					t.Errorf("expected delta %+v, got %+v", wantDelta, delta)
				}
				if e2.State.Anchor != newAnchor {
					t.Errorf("expected anchor %v, got %v", newAnchor, e2.State.Anchor)
				}

				newTotal := rig.Director.CalculateTotalScore()
				if delta != newTotal.Sub(initialScore) {
					t.Errorf("ApplyMove delta = %+v, actual difference = %+v", delta, newTotal.Sub(initialScore))
				}

				rig.Director.RevertMove(move)
				if e2.State.Anchor != oldAnchor {
					t.Errorf("expected anchor %v after revert, got %v", oldAnchor, e2.State.Anchor)
				}
				if reverted := rig.Director.CalculateTotalScore(); reverted != initialScore {
					t.Errorf("expected reverted score %+v, got %+v", initialScore, reverted)
				}
			},
		},
		{
			Name: "RotationOp: apply and revert updates state and grid correctly",
			Entities: []entity.TestEntity{
				{ID: 1, Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}, W: 10, H: 2, D: 2, RotationMask: geometry.RotAll24, Rotation: 0},
				{ID: 2, Anchor: geometry.Point64{X: 5, Y: 0, Z: 0}, W: 2, H: 2, D: 2, RotationMask: geometry.RotAll24, Rotation: 0},
			},
			Rules: []rules.Rule{
				&rules.NoCollisionRule{
					Target:   rules.Selector{MatchAny: true},
					Obstacle: rules.Selector{MatchAny: true},
				},
			},
			Run: func(t *testing.T, rig *TestRig) {
				e1 := rig.Entities[0]
				initialScore := rig.Director.CalculateTotalScore()
				oldRot := e1.State.Rotation
				newRot := uint8(2)

				move := director.RotationOp(rig.State, 0, newRot)
				delta := rig.Director.ApplyMove(move)
				if e1.State.Rotation != newRot {
					t.Errorf("expected rotation %d, got %d", newRot, e1.State.Rotation)
				}

				newTotal := rig.Director.CalculateTotalScore()
				if delta != newTotal.Sub(initialScore) {
					t.Errorf("ApplyMove delta = %+v, actual difference = %+v", delta, newTotal.Sub(initialScore))
				}

				rig.Director.RevertMove(move)
				if e1.State.Rotation != oldRot {
					t.Errorf("expected rotation %d after revert, got %d", oldRot, e1.State.Rotation)
				}
				if reverted := rig.Director.CalculateTotalScore(); reverted != initialScore {
					t.Errorf("expected reverted score %+v, got %+v", initialScore, reverted)
				}
			},
		},
		{
			Name: "RotationOp: preserves worldMin across all rotations and restores anchor on revert",
			Entities: []entity.TestEntity{
				{ID: 1, Anchor: geometry.Point64{X: 10, Y: 20, Z: 30}, W: 10, H: 4, D: 2, RotationMask: geometry.RotAll24, Rotation: 0},
			},
			Rules: []rules.Rule{},
			Run: func(t *testing.T, rig *TestRig) {
				e1 := rig.Entities[0]
				origAnchor := e1.State.Anchor
				origMin, _ := e1.WorldBounds()

				for newRot := uint8(1); newRot < 24; newRot++ {
					move := director.RotationOp(rig.State, 0, newRot)
					rig.Director.ApplyMove(move)

					gotMin, _ := e1.WorldBounds()
					if gotMin != origMin {
						t.Fatalf("rot %d: expected worldMin %v, got %v", newRot, origMin, gotMin)
					}

					rig.Director.RevertMove(move)
					revMin, _ := e1.WorldBounds()
					if e1.State.Anchor != origAnchor || e1.State.Rotation != 0 || revMin != origMin {
						t.Fatalf("rot %d revert: anchor=%v rot=%d min=%v", newRot, e1.State.Anchor, e1.State.Rotation, revMin)
					}
				}
			},
		},
		{
			Name: "SwapOp: atomic two-entity swap computes exact delta and reverts cleanly",
			Entities: []entity.TestEntity{
				{ID: 1, Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}, W: 4, H: 2, D: 2},
				{ID: 2, Anchor: geometry.Point64{X: 2, Y: 0, Z: 0}, W: 2, H: 2, D: 2},
				{ID: 3, Anchor: geometry.Point64{X: 20, Y: 0, Z: 0}, W: 1, H: 2, D: 2},
			},
			Rules: []rules.Rule{
				&rules.NoCollisionRule{
					Target:   rules.Selector{MatchAny: true},
					Obstacle: rules.Selector{MatchAny: true},
				},
			},
			Run: func(t *testing.T, rig *TestRig) {
				initialScore := rig.Director.CalculateTotalScore()
				p0 := director.PoseOf(rig.Entities[0])
				p2 := director.PoseOf(rig.Entities[2])

				swap := director.SwapOp(rig.State, 0, 2)
				delta := rig.Director.ApplyMove(swap)
				newTotal := rig.Director.CalculateTotalScore()
				if delta != newTotal.Sub(initialScore) {
					t.Errorf("SwapOp delta = %+v, actual diff = %+v", delta, newTotal.Sub(initialScore))
				}
				if !newTotal.IsFeasible() {
					t.Errorf("expected feasible score after swapping out of collision, got %+v", newTotal)
				}

				rig.Director.RevertMove(swap)
				if reverted := rig.Director.CalculateTotalScore(); reverted != initialScore {
					t.Errorf("expected reverted score %+v, got %+v", initialScore, reverted)
				}
				if director.PoseOf(rig.Entities[0]) != p0 || director.PoseOf(rig.Entities[2]) != p2 {
					t.Errorf("expected original poses restored after RevertMove")
				}
			},
		},
	}

	for _, tc := range tests {
		RunDirectorTest(t, tc)
	}
}
