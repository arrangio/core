package solver_test

import (
	"testing"

	"github.com/arrangio/core/director"
	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
	"github.com/arrangio/core/rules"
	"github.com/arrangio/core/solver"
	"github.com/arrangio/core/tags"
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

func TestNextSlotMoveUnplacedWhenFullSwaps(t *testing.T) {
	b := director.NewBuilder(
		geometry.Point64{X: 0, Y: 0, Z: 0},
		geometry.Point64{X: 50, Y: 50, Z: 50},
		16,
	)
	sg := director.NewSlotGroup([]director.SlotDef{
		{Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}},
		{Anchor: geometry.Point64{X: 20, Y: 0, Z: 0}},
	})
	sgIdx := b.AddSlotGroup(sg)

	def := entity.NewEntityDef(false, geometry.RotNone, nil, geometry.Box{W: 4, H: 4, D: 4}, nil)
	for i := 0; i < 3; i++ {
		e := entity.NewEntity(def, uint64(i+1), tags.NewMask(), geometry.Point64{})
		placed := i < 2
		e.State.Placed = placed
		b.AddEntities(e)
		b.SetDomain(e.ID, director.PlacementDomain{Kind: director.DomainSlots, SlotGroup: sgIdx})
		if placed {
			b.SetEntitySlot(e.ID, int32(i), true)
		} else {
			b.SetEntitySlot(e.ID, director.NoSlot, false)
		}
	}
	b.AddHardRule(&rules.UnplacedPenaltyRule{Target: rules.Selector{MatchAny: true}, Penalty: 100.0})
	b.AddSoftRule(&rules.DistanceRule{
		From:   rules.ByID(3),
		To:     rules.ByID(1),
		Bounds: rules.AttractBounds(),
		Metric: geometry.L1Metric{},
	}, 1.0)

	state, err := b.Build()
	if err != nil {
		t.Fatalf("build failed: %v", err)
	}
	sg = state.SlotGroups[sgIdx]
	sd := director.NewScoreDirector(state)
	beforeScore := sd.CalculateTotalScore()
	beforePoses := [3]director.Pose{state.PoseOf(0), state.PoseOf(1), state.PoseOf(2)}
	beforeOcc := [2]int32{sg.Occupants[0], sg.Occupants[1]}

	gen := solver.NewMoveGenerator(42, geometry.Point64{}, geometry.Point64{X: 50, Y: 50, Z: 50}, solver.DefaultMoveWeights)
	var replaced [2]bool
	for range 30 {
		m, ok := gen.NextForEntity(state, 2)
		if !ok {
			t.Fatalf("expected NextForEntity to return a swap move when all slots are full")
		}
		if m.Kind != director.MoveSwap {
			t.Fatalf("expected MoveSwap, got %v", m.Kind)
		}

		delta := sd.ApplyMove(m)
		afterScore := sd.CalculateTotalScore()
		if beforeScore.Add(delta) != afterScore {
			t.Fatalf("score drift after ApplyMove: before+delta=%+v recomputed=%+v", beforeScore.Add(delta), afterScore)
		}
		if !state.IsPlaced(2) || state.SlotOf(2) == director.NoSlot {
			t.Fatalf("expected entity 2 to be placed in a valid slot, got pose=%+v", state.PoseOf(2))
		}
		if sg.FreeCount() != 0 {
			t.Fatalf("expected FreeCount == 0 after swap, got %d", sg.FreeCount())
		}

		// find which former occupant was replaced
		replacedSlot := state.SlotOf(2)
		replacedIdx := int(beforeOcc[replacedSlot])
		if replacedIdx != 0 && replacedIdx != 1 {
			t.Fatalf("unexpected replaced entity index %d", replacedIdx)
		}
		replaced[replacedIdx] = true
		if state.IsPlaced(replacedIdx) || state.SlotOf(replacedIdx) != director.NoSlot {
			t.Fatalf("expected replaced entity %d to be unplaced with NoSlot, got pose=%+v", replacedIdx, state.PoseOf(replacedIdx))
		}
		if int(sg.Occupants[replacedSlot]) != 2 {
			t.Fatalf("expected slot %d occupant to be 2, got %d", replacedSlot, sg.Occupants[replacedSlot])
		}

		sd.RevertMove(m)
		if revertedScore := sd.CalculateTotalScore(); revertedScore != beforeScore {
			t.Fatalf("score drift after RevertMove: got %+v want %+v", revertedScore, beforeScore)
		}
		for i := range beforePoses {
			if got := state.PoseOf(i); got != beforePoses[i] {
				t.Fatalf("pose mismatch after RevertMove for entity %d: got %+v want %+v", i, got, beforePoses[i])
			}
		}
		for sIdx := range beforeOcc {
			if sg.Occupants[sIdx] != beforeOcc[sIdx] {
				t.Fatalf("occupant mismatch after RevertMove for slot %d: got %d want %d", sIdx, sg.Occupants[sIdx], beforeOcc[sIdx])
			}
		}
	}
	if !replaced[0] || !replaced[1] {
		t.Fatalf("expected both occupants 0 and 1 to be replaced at least once, got %v", replaced)
	}
}

func TestNextSlotMoveEmptySlotGroup(t *testing.T) {
	b := director.NewBuilder(
		geometry.Point64{X: 0, Y: 0, Z: 0},
		geometry.Point64{X: 50, Y: 50, Z: 50},
		16,
	)
	sgIdx := b.AddSlotGroup(director.NewSlotGroup(nil))
	def := entity.NewEntityDef(false, geometry.RotNone, nil, geometry.Box{W: 4, H: 4, D: 4}, nil)
	e := entity.NewEntity(def, 1, tags.NewMask(), geometry.Point64{})
	e.State.Placed = false
	b.AddEntities(e)
	b.SetDomain(e.ID, director.PlacementDomain{Kind: director.DomainSlots, SlotGroup: sgIdx})
	b.SetEntitySlot(e.ID, director.NoSlot, false)

	state, err := b.Build()
	if err != nil {
		t.Fatalf("build failed: %v", err)
	}
	gen := solver.NewMoveGenerator(1, geometry.Point64{}, geometry.Point64{X: 50, Y: 50, Z: 50}, solver.DefaultMoveWeights)
	if _, ok := gen.NextForEntity(state, 0); ok {
		t.Fatalf("expected no move for unplaced entity in empty SlotGroup")
	}
}
