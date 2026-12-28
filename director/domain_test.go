package director_test

import (
	"testing"

	"github.com/arrangio/core/director"
	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
	"github.com/arrangio/core/grid"
	"github.com/arrangio/core/rules"
)

func TestSlotGroup(t *testing.T) {
	slots := []director.SlotDef{
		{Anchor: geometry.Point64{X: 0}},
		{Anchor: geometry.Point64{X: 10}},
		{Anchor: geometry.Point64{X: 20}},
		{Anchor: geometry.Point64{X: 30}},
		{Anchor: geometry.Point64{X: 40}},
	}
	sg := director.NewSlotGroup(slots)

	if sg.FreeCount() != 5 {
		t.Fatalf("expected 5 free slots, got %d", sg.FreeCount())
	}

	sg.Occupy(1, 0)
	sg.Occupy(3, 1)
	if sg.FreeCount() != 3 || sg.IsFree(1) || sg.IsFree(3) || !sg.IsFree(0) {
		t.Fatalf("after occupy: free=%v occupants=%v", sg.FreeSlots, sg.Occupants)
	}

	sg.Release(1)
	if sg.FreeCount() != 4 || !sg.IsFree(1) || sg.Occupants[1] != -1 {
		t.Fatalf("after release: free=%v occupants=%v", sg.FreeSlots, sg.Occupants)
	}

	seen := make(map[int32]bool)
	for _, s := range sg.FreeSlots {
		if seen[s] {
			t.Fatalf("duplicate slot %d in FreeSlots: %v", s, sg.FreeSlots)
		}
		seen[s] = true
	}
}

func TestPlacedMoves(t *testing.T) {
	entities := []entity.TestEntity{
		{ID: 1, Anchor: geometry.Point64{X: 0}, W: 4, H: 4, D: 4},
		{ID: 2, Anchor: geometry.Point64{X: 2}, W: 4, H: 4, D: 4},
	}
	noCollision := []rules.Rule{
		&rules.NoCollisionRule{Target: rules.Selector{MatchAny: true}, Obstacle: rules.Selector{MatchAny: true}},
	}
	state, sd := newTestDirector(t, entities, nil, noCollision)

	initial := sd.CalculateTotalScore()
	if initial.IsFeasible() {
		t.Fatalf("expected initial collision, got %+v", initial)
	}

	// unplace colliding entity -> feasible
	unplace := director.UnplaceOp(state, 1)
	delta := sd.ApplyMove(unplace)
	afterUnplace := sd.CalculateTotalScore()
	if delta != afterUnplace.Sub(initial) || !afterUnplace.IsFeasible() || state.IsPlaced(1) {
		t.Fatalf("UnplaceOp: delta=%+v after=%+v placed=%v", delta, afterUnplace, state.IsPlaced(1))
	}

	// place entity at free coordinate -> stays feasible
	place := director.PlaceOp(state, 1, director.Pose{X: 10, Slot: director.NoSlot, Placed: true})
	deltaPlace := sd.ApplyMove(place)
	afterPlace := sd.CalculateTotalScore()
	if deltaPlace != afterPlace.Sub(afterUnplace) || !afterPlace.IsFeasible() || !state.IsPlaced(1) {
		t.Fatalf("PlaceOp: delta=%+v after=%+v placed=%v", deltaPlace, afterPlace, state.IsPlaced(1))
	}

	// revert both moves -> restores initial collision and pose
	sd.RevertMove(place)
	sd.RevertMove(unplace)
	if got := sd.CalculateTotalScore(); got != initial {
		t.Fatalf("after revert: score=%+v, want %+v", got, initial)
	}
	if got := state.PoseOf(1); got != unplace.Edits[0].Before {
		t.Fatalf("after revert: pose=%+v, want %+v", got, unplace.Edits[0].Before)
	}
}

func TestSlotMoves(t *testing.T) {
	entities := []entity.TestEntity{
		{ID: 1, Anchor: geometry.Point64{X: 0}, W: 2, H: 2, D: 2},
		{ID: 2, Anchor: geometry.Point64{X: 10}, W: 2, H: 2, D: 2},
	}
	noCollision := []rules.Rule{
		&rules.NoCollisionRule{Target: rules.Selector{MatchAny: true}, Obstacle: rules.Selector{MatchAny: true}},
	}
	state, sd := newTestDirector(t, entities, nil, noCollision)

	sg := director.NewSlotGroup([]director.SlotDef{
		{Anchor: geometry.Point64{X: 0}},
		{Anchor: geometry.Point64{X: 10}},
		{Anchor: geometry.Point64{X: 20}},
	})
	state.SetPlacement([]director.PlacementDomain{
		{Kind: director.DomainSlots, SlotGroup: 0},
		{Kind: director.DomainSlots, SlotGroup: 0},
	}, []*director.SlotGroup{sg})
	state.SetEntityPlacement(0, 0, true)
	state.SetEntityPlacement(1, 1, true)

	// AssignOp: move entity 0 from slot 0 to free slot 2
	assign := director.AssignOp(state, 0, 2)
	before := sd.CalculateTotalScore()
	delta := sd.ApplyMove(assign)
	if delta != sd.CalculateTotalScore().Sub(before) || !sg.IsFree(0) || sg.IsFree(2) || state.SlotOf(0) != 2 {
		t.Fatalf("AssignOp failed: delta=%+v occupants=%v slot=%d", delta, sg.Occupants, state.SlotOf(0))
	}
	sd.RevertMove(assign)
	if state.SlotOf(0) != 0 || sg.IsFree(0) || !sg.IsFree(2) {
		t.Fatalf("AssignOp revert failed: occupants=%v slot=%d", sg.Occupants, state.SlotOf(0))
	}

	// SwapOp: atomically swap slots 0 and 1
	swap := director.SwapOp(state, 0, 1)
	deltaSwap := sd.ApplyMove(swap)
	if deltaSwap != sd.CalculateTotalScore().Sub(before) || state.SlotOf(0) != 1 || state.SlotOf(1) != 0 {
		t.Fatalf("SwapOp failed: delta=%+v occupants=%v", deltaSwap, sg.Occupants)
	}
	sd.RevertMove(swap)
	if state.SlotOf(0) != 0 || state.SlotOf(1) != 1 {
		t.Fatalf("SwapOp revert failed: occupants=%v", sg.Occupants)
	}

	// verify 0 allocs/op on both slot moves
	if allocs := testing.AllocsPerRun(100, func() {
		_ = sd.ApplyMove(assign)
		sd.RevertMove(assign)
	}); allocs != 0 {
		t.Errorf("AssignOp allocated %.2f times/op, want 0", allocs)
	}
	if allocs := testing.AllocsPerRun(100, func() {
		_ = sd.ApplyMove(swap)
		sd.RevertMove(swap)
	}); allocs != 0 {
		t.Errorf("SwapOp allocated %.2f times/op, want 0", allocs)
	}
}

func TestSlotGroupAndSetEntityPlacementGuards(t *testing.T) {
	sg := director.NewSlotGroup([]director.SlotDef{
		{Anchor: geometry.Point64{X: 0}},
		{Anchor: geometry.Point64{X: 10}},
	})
	sg.Occupy(-1, 0)
	sg.Occupy(99, 0)
	sg.Occupy(0, -1)
	if sg.FreeCount() != 2 {
		t.Fatalf("invalid Occupy mutated FreeCount: %d", sg.FreeCount())
	}
	sg.Occupy(0, 1)
	sg.Occupy(0, 2) // already occupied -> ignored
	if sg.Occupants[0] != 1 {
		t.Fatalf("double Occupy overwrote occupant: got %d, want 1", sg.Occupants[0])
	}
	sg.Release(-1)
	sg.Release(99)
	sg.Release(1) // already free -> ignored
	if sg.FreeCount() != 1 {
		t.Fatalf("invalid Release mutated FreeCount: %d", sg.FreeCount())
	}

	g, err := grid.NewGrid[*entity.Entity](3, -20, -20, -20, 40, 40, 40, 64)
	if err != nil {
		t.Fatal(err)
	}
	e := entity.BuildTestEntity(entity.TestEntity{ID: 1, W: 2, H: 2, D: 2})
	state := director.NewState(g, nil, []*entity.Entity{e}, nil)
	state.SetPlacement([]director.PlacementDomain{{Kind: director.DomainSlots, SlotGroup: 0}}, []*director.SlotGroup{sg})
	unplacedIdx, err := director.NewUnplacedPenaltyIndex(rules.UnplacedPenaltyRule{Target: rules.Selector{MatchAny: true}, Penalty: 5, IsHard: true})
	if err != nil {
		t.Fatal(err)
	}
	state.SetAggregates(unplacedIdx)

	state.SetEntityPlacement(0, 1, true)
	if state.SlotOf(0) != 1 || state.Entities[0].State.Anchor.X != 10 || sg.Occupants[1] != 0 {
		t.Fatalf("SetEntityPlacement(0, 1, true) did not sync slot/anchor")
	}
	sd := director.NewScoreDirector(state)
	if got := sd.CalculateTotalScore(); got != (director.Score{}) {
		t.Fatalf("score after placing in slot = %+v, want zero", got)
	}
	state.SetEntityPlacement(0, 1, false)
	if state.SlotOf(0) != director.NoSlot || sg.FreeCount() != 1 || sd.CalculateTotalScore().Hard != 5*director.ScoreScale {
		t.Fatalf("SetEntityPlacement unplace did not sync slot/aggregate")
	}
}
