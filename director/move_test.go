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

				move := &director.ShiftMove{
					Target:    e2,
					OldAnchor: oldAnchor,
					NewAnchor: newAnchor,
				}

				delta := move.Apply(rig.Director)
				wantDelta := director.Score{Hard: -2 * director.ScoreScale}
				if delta != wantDelta {
					t.Errorf("expected delta %+v, got %+v", wantDelta, delta)
				}
				if e2.State.Anchor != newAnchor {
					t.Errorf("expected anchor %v, got %v", newAnchor, e2.State.Anchor)
				}

				newTotalScore := rig.Director.CalculateTotalScore()
				if delta != newTotalScore.Sub(initialScore) {
					t.Errorf("CalculateDelta = %+v, but actual difference is %+v", delta, newTotalScore.Sub(initialScore))
				}

				move.Revert(rig.Director)
				if e2.State.Anchor != oldAnchor {
					t.Errorf("expected anchor %v after revert, got %v", oldAnchor, e2.State.Anchor)
				}

				revertedScore := rig.Director.CalculateTotalScore()
				if revertedScore != initialScore {
					t.Errorf("expected reverted score %+v, got %+v", initialScore, revertedScore)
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

				move := &director.TeleportMove{
					Target:    e2,
					OldAnchor: oldAnchor,
					NewAnchor: newAnchor,
				}

				delta := move.Apply(rig.Director)
				wantDelta := director.Score{Hard: -2 * director.ScoreScale}
				if delta != wantDelta {
					t.Errorf("expected delta %+v, got %+v", wantDelta, delta)
				}
				if e2.State.Anchor != newAnchor {
					t.Errorf("expected anchor %v, got %v", newAnchor, e2.State.Anchor)
				}

				newTotalScore := rig.Director.CalculateTotalScore()
				if delta != newTotalScore.Sub(initialScore) {
					t.Errorf("CalculateDelta = %+v, but actual difference is %+v", delta, newTotalScore.Sub(initialScore))
				}

				move.Revert(rig.Director)
				if e2.State.Anchor != oldAnchor {
					t.Errorf("expected anchor %v after revert, got %v", oldAnchor, e2.State.Anchor)
				}

				revertedScore := rig.Director.CalculateTotalScore()
				if revertedScore != initialScore {
					t.Errorf("expected reverted score %+v, got %+v", initialScore, revertedScore)
				}
			},
		},
		{
			Name: "RotationMove: apply and revert updates state and grid correctly",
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
				e1 := rig.GetEntity(1)
				initialScore := rig.Director.CalculateTotalScore()

				oldRot := e1.State.Rotation
				newRot := uint8(2)

				move := &director.RotationMove{
					Target: e1,
					OldRot: oldRot,
					NewRot: newRot,
				}

				delta := move.Apply(rig.Director)

				if e1.State.Rotation != newRot {
					t.Errorf("expected rotation %d, got %d", newRot, e1.State.Rotation)
				}

				newTotalScore := rig.Director.CalculateTotalScore()
				if delta != newTotalScore.Sub(initialScore) {
					t.Errorf("CalculateDelta = %+v, but actual difference is %+v", delta, newTotalScore.Sub(initialScore))
				}

				move.Revert(rig.Director)
				if e1.State.Rotation != oldRot {
					t.Errorf("expected rotation %d after revert, got %d", oldRot, e1.State.Rotation)
				}

				revertedScore := rig.Director.CalculateTotalScore()
				if revertedScore != initialScore {
					t.Errorf("expected reverted score %+v, got %+v", initialScore, revertedScore)
				}
			},
		},
		{
			Name: "RotationMove: preserves worldMin across all rotations and restores anchor on revert",
			Entities: []entity.TestEntity{
				{ID: 1, Anchor: geometry.Point64{X: 10, Y: 20, Z: 30}, W: 10, H: 4, D: 2, RotationMask: geometry.RotAll24, Rotation: 0},
			},
			Rules: []rules.Rule{},
			Run: func(t *testing.T, rig *TestRig) {
				e1 := rig.GetEntity(1)
				origAnchor := e1.State.Anchor
				origMin, _ := e1.WorldBounds()

				for newRot := uint8(1); newRot < 24; newRot++ {
					move := &director.RotationMove{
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
		{
			Name: "SwapMove: atomic two-entity swap computes exact delta and reverts cleanly",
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
				p1 := director.PoseOf(rig.State.Entities[0])
				p3 := director.PoseOf(rig.State.Entities[2])

				swap := director.SwapMove(
					director.Edit{Entity: 0, Before: p1, After: p3},
					director.Edit{Entity: 2, Before: p3, After: p1},
				)

				delta := rig.Director.ApplyMove(swap)
				newTotal := rig.Director.CalculateTotalScore()
				if delta != newTotal.Sub(initialScore) {
					t.Errorf("SwapMove delta = %+v, actual diff = %+v", delta, newTotal.Sub(initialScore))
				}
				if !newTotal.IsFeasible() {
					t.Errorf("expected feasible score after swapping out of collision, got %+v", newTotal)
				}

				rig.Director.RevertMove(swap)
				if reverted := rig.Director.CalculateTotalScore(); reverted != initialScore {
					t.Errorf("expected reverted score %+v, got %+v", initialScore, reverted)
				}
				if director.PoseOf(rig.State.Entities[0]) != p1 || director.PoseOf(rig.State.Entities[2]) != p3 {
					t.Errorf("expected original poses restored after RevertMove")
				}
			},
		},
	}

	for _, tc := range tests {
		RunDirectorTest(t, tc)
	}
}
