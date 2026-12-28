package director_test

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/arrangio/core/director"
	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
	"github.com/arrangio/core/rules"
	"github.com/arrangio/core/solver"
	"github.com/arrangio/core/tags"
	"github.com/arrangio/core/zones"
)

func assertAggregateStep(t *testing.T, rig *TestRig, m director.MoveOp, expected director.Score) {
	t.Helper()
	before := rig.Director.CalculateTotalScore()
	delta := rig.Director.ApplyMove(m)
	after := rig.Director.CalculateTotalScore()

	if after != expected {
		t.Fatalf("after ApplyMove(%s): total = %+v, want %+v", m.Kind, after, expected)
	}
	if delta != after.Sub(before) {
		t.Fatalf("after ApplyMove(%s): delta = %+v, want %+v", m.Kind, delta, after.Sub(before))
	}
	if fresh := freshGridScore(t, rig.State); fresh != after {
		t.Fatalf("after ApplyMove(%s): freshGridScore = %+v, want %+v", m.Kind, fresh, after)
	}

	rig.Director.RevertMove(m)
	if reverted := rig.Director.CalculateTotalScore(); reverted != before {
		t.Fatalf("after RevertMove(%s): total = %+v, want %+v", m.Kind, reverted, before)
	}
	if fresh := freshGridScore(t, rig.State); fresh != before {
		t.Fatalf("after RevertMove(%s): freshGridScore = %+v, want %+v", m.Kind, fresh, before)
	}
}

func TestSetAggregatesIgnoresNil(t *testing.T) {
	RunDirectorTest(t, DirectorTestCase{
		Name: "SetAggregates ignores nil and clears on empty call",
		Entities: []entity.TestEntity{
			{ID: 1, Anchor: geometry.Point64{X: 5, Y: 0, Z: 0}, W: 1, H: 1, D: 1},
		},
		Run: func(t *testing.T, rig *TestRig) {
			idx, err := director.NewUnplacedPenaltyIndex(rules.UnplacedPenaltyRule{
				Target:  rules.Selector{MatchAny: true},
				Penalty: 5,
				IsHard:  true,
			})
			if err != nil {
				t.Fatal(err)
			}

			rig.State.SetAggregates(nil, idx, nil)
			if len(rig.State.Aggregates) != 1 {
				t.Fatalf("len(Aggregates) = %d, want 1", len(rig.State.Aggregates))
			}

			unplace := director.UnplaceOp(rig.State, 0)
			rig.Director.ApplyMove(unplace)
			if got := rig.Director.CalculateTotalScore(); got != (director.Score{Hard: 5 * director.ScoreScale}) {
				t.Fatalf("total while unplaced = %+v, want Hard=5*ScoreScale", got)
			}

			rig.State.SetAggregates(nil)
			if len(rig.State.Aggregates) != 0 {
				t.Fatalf("len(Aggregates) after all-nil = %d, want 0", len(rig.State.Aggregates))
			}

			rig.State.SetAggregates(idx)
			rig.State.SetAggregates()
			if len(rig.State.Aggregates) != 0 {
				t.Fatalf("len(Aggregates) after empty call = %d, want 0", len(rig.State.Aggregates))
			}
			if got := rig.Director.CalculateTotalScore(); got != (director.Score{}) {
				t.Fatalf("total after clear = %+v, want zero", got)
			}
		},
	})
}

func TestAggregateFastPath(t *testing.T) {
	RunDirectorTest(t, DirectorTestCase{
		Name: "fast path evaluates unary and aggregate deltas with zero allocs",
		Entities: []entity.TestEntity{
			{ID: 1, Anchor: geometry.Point64{X: 3, Y: 0, Z: 0}, W: 2, H: 2, D: 2},
			{ID: 2, Anchor: geometry.Point64{X: 7, Y: 0, Z: 0}, W: 2, H: 2, D: 2},
			{ID: 3, IsStatic: true, Anchor: geometry.Point64{X: 100, Y: 0, Z: 0}, W: 2, H: 2, D: 2},
		},
		Rules: []rules.Rule{
			&rules.AxisRestrictionRule{Target: rules.Selector{MatchAny: true}, Axis: rules.AxisX, Op: rules.OpGe, Ref: 4},
		},
		Run: func(t *testing.T, rig *TestRig) {
			unplacedIdx, err := director.NewUnplacedPenaltyIndex(rules.UnplacedPenaltyRule{
				Target:  rules.Selector{MatchAny: true},
				Penalty: 5,
				IsHard:  true,
			})
			if err != nil {
				t.Fatal(err)
			}
			bboxIdx, err := director.NewBoundingBoxIndex(rules.BoundingBoxRule{
				Target: rules.Selector{MatchAny: true},
				Axes:   rules.BBoxAxisX,
				Mode:   rules.BBoxSumSpans,
			})
			if err != nil {
				t.Fatal(err)
			}
			rig.State.SetAggregates(unplacedIdx, bboxIdx)

			wantInitial := director.Score{Hard: 1 * director.ScoreScale, Soft: 6 * director.ScoreScale}
			if got := rig.Director.CalculateTotalScore(); got != wantInitial {
				t.Fatalf("initial total = %+v, want %+v", got, wantInitial)
			}

			shift := director.ShiftOp(rig.State, 0, 4, 0, 0)
			assertAggregateStep(t, rig, shift, director.Score{Hard: 0, Soft: 2 * director.ScoreScale})

			swap := director.SwapOp(rig.State, 0, 1)
			assertAggregateStep(t, rig, swap, wantInitial)

			unplace := director.UnplaceOp(rig.State, 1)
			beforeUnplace := rig.Director.CalculateTotalScore()
			deltaUnplace := rig.Director.ApplyMove(unplace)
			afterUnplace := rig.Director.CalculateTotalScore()
			wantUnplace := director.Score{Hard: 6 * director.ScoreScale, Soft: 2 * director.ScoreScale}
			if afterUnplace != wantUnplace || deltaUnplace != afterUnplace.Sub(beforeUnplace) {
				t.Fatalf("UnplaceOp got total=%+v delta=%+v, want total=%+v", afterUnplace, deltaUnplace, wantUnplace)
			}
			if fresh := freshGridScore(t, rig.State); fresh != afterUnplace {
				t.Fatalf("UnplaceOp freshGridScore = %+v, want %+v", fresh, afterUnplace)
			}

			place := director.PlaceOp(rig.State, 1, director.Pose{X: 12, Y: 0, Z: 0, Slot: director.NoSlot})
			assertAggregateStep(t, rig, place, director.Score{Hard: 1 * director.ScoreScale, Soft: 11 * director.ScoreScale})

			rig.Director.RevertMove(unplace)
			if reverted := rig.Director.CalculateTotalScore(); reverted != wantInitial {
				t.Fatalf("after RevertMove(unplace): total = %+v, want %+v", reverted, wantInitial)
			}

			assertZeroAllocsShiftAndSwap(t, rig.Director, shift, swap)
		},
	})
}

func TestUnplacedPenaltyIndex(t *testing.T) {
	if _, err := director.NewUnplacedPenaltyIndex(rules.UnplacedPenaltyRule{Penalty: -1}); err == nil {
		t.Fatal("expected error for negative penalty")
	}
	if _, err := director.NewUnplacedPenaltyIndex(rules.UnplacedPenaltyRule{Weight: math.NaN()}); err == nil {
		t.Fatal("expected error for NaN weight")
	}

	const tagImportant = 1
	RunDirectorTest(t, DirectorTestCase{
		Name: "tracks unplaced matched entities across UnplaceOp, PlaceOp, and RevertMove",
		Entities: []entity.TestEntity{
			{ID: 1, Tags: []int{tagImportant}, Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}, W: 2, H: 2, D: 2},
			{ID: 2, Tags: []int{tagImportant}, Anchor: geometry.Point64{X: 5, Y: 0, Z: 0}, W: 2, H: 2, D: 2},
			{ID: 3, Anchor: geometry.Point64{X: 10, Y: 0, Z: 0}, W: 2, H: 2, D: 2},
		},
		Run: func(t *testing.T, rig *TestRig) {
			idx, err := director.NewUnplacedPenaltyIndex(rules.UnplacedPenaltyRule{
				Target:  rules.Selector{Mask: tags.NewMask().With(tagImportant)},
				Penalty: 3.5,
				IsHard:  true,
				Weight:  2.0,
			})
			if err != nil {
				t.Fatalf("NewUnplacedPenaltyIndex failed: %v", err)
			}
			rig.State.SetAggregates(idx)

			if got := rig.Director.CalculateTotalScore(); got != (director.Score{}) {
				t.Fatalf("initial score = %+v, want zero", got)
			}

			// unplacing unmatched entity 3 keeps score zero
			unplaceOther := director.UnplaceOp(rig.State, 2)
			assertAggregateStep(t, rig, unplaceOther, director.Score{})

			// unplace entity 1 -> 3.5 * 2.0 * ScoreScale = 7 * ScoreScale Hard
			unplace1 := director.UnplaceOp(rig.State, 0)
			before := rig.Director.CalculateTotalScore()
			delta := rig.Director.ApplyMove(unplace1)
			wantOne := director.Score{Hard: 7 * director.ScoreScale}
			if delta != wantOne || rig.Director.CalculateTotalScore() != wantOne {
				t.Fatalf("after unplace1: delta=%+v total=%+v, want %+v", delta, rig.Director.CalculateTotalScore(), wantOne)
			}
			if fresh := freshGridScore(t, rig.State); fresh != wantOne {
				t.Fatalf("after unplace1: fresh=%+v, want %+v", fresh, wantOne)
			}

			// place entity 1 back -> returns to zero
			place1 := director.PlaceOp(rig.State, 0, director.Pose{X: 2, Y: 0, Z: 0, Slot: director.NoSlot})
			assertAggregateStep(t, rig, place1, director.Score{})

			rig.Director.RevertMove(unplace1)
			if got := rig.Director.CalculateTotalScore(); got != before {
				t.Fatalf("after RevertMove(unplace1): got=%+v, want %+v", got, before)
			}
		},
	})
}

func TestZoneLoadIndex(t *testing.T) {
	if _, err := director.NewZoneLoadIndex(rules.ZoneLoadRule{HasMinCount: true, MinCount: -1}, nil); err == nil {
		t.Fatal("expected error for negative MinCount")
	}
	if _, err := director.NewZoneLoadIndex(rules.ZoneLoadRule{HasMinCount: true, MinCount: 3, HasMaxCount: true, MaxCount: 1}, nil); err == nil {
		t.Fatal("expected error when MinCount > MaxCount")
	}
	if _, err := director.NewZoneLoadIndex(rules.ZoneLoadRule{HasMaxProp: true, MaxProp: 10, PropIndex: -1}, nil); err == nil {
		t.Fatal("expected error when PropIndex < 0 with prop quota")
	}
	if _, err := director.NewZoneLoadIndex(rules.ZoneLoadRule{ActiveZonePenalty: -1}, nil); err == nil {
		t.Fatal("expected error for negative ActiveZonePenalty")
	}

	const tagBin = 1
	RunDirectorTest(t, DirectorTestCase{
		Name: "tracks count quotas, scaled props without drift, and active zone penalty",
		Entities: []entity.TestEntity{
			{ID: 1, Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}, W: 1, H: 1, D: 1},
			{ID: 2, Anchor: geometry.Point64{X: 1, Y: 0, Z: 0}, W: 1, H: 1, D: 1},
			{ID: 3, Anchor: geometry.Point64{X: 10, Y: 0, Z: 0}, W: 1, H: 1, D: 1},
		},
		Zones: []zones.TestZone{
			{ID: 1, Name: "bin-1", Tags: []int{tagBin}, Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}, W: 10, H: 10, D: 10},
			{ID: 2, Name: "bin-2", Tags: []int{tagBin}, Anchor: geometry.Point64{X: 10, Y: 0, Z: 0}, W: 10, H: 10, D: 10},
		},
		Run: func(t *testing.T, rig *TestRig) {
			// fractional props that would drift under naive float accumulation
			rig.Entities[0].Def.Props = []float64{0.1}
			rig.Entities[1].Def.Props = []float64{0.2}
			rig.Entities[2].Def.Props = []float64{0.3}

			idx, err := director.NewZoneLoadIndex(rules.ZoneLoadRule{
				Target:            rules.Selector{MatchAny: true},
				ZoneSelector:      rules.Selector{Mask: tags.NewMask().With(tagBin)},
				PropIndex:         0,
				HasMaxCount:       true,
				MaxCount:          2,
				HasMaxProp:        true,
				MaxProp:           0.5,
				ActiveZonePenalty: 10,
				IsHard:            true,
				Weight:            1,
				ActiveWeight:      1,
			}, rig.Zones)
			if err != nil {
				t.Fatalf("NewZoneLoadIndex failed: %v", err)
			}
			rig.State.SetZones(rig.Zones)
			rig.State.SetAggregates(idx)

			// initially both bins active (Soft: 20 * ScoreScale), quotas satisfied
			wantInit := director.Score{Soft: 20 * director.ScoreScale}
			if got := rig.Director.CalculateTotalScore(); got != wantInit {
				t.Fatalf("initial score = %+v, want %+v", got, wantInit)
			}

			// move entity 3 from bin-2 [10,20) to bin-1 [0,10):
			// bin-1 has 3 objs (excess 1) and 0.6 prop (excess 0.1) -> Hard = 1.1 * ScoreScale
			// only bin-1 is active -> Soft = 10 * ScoreScale
			moveIntoBin1 := director.TeleportOp(rig.State, 2, geometry.Point64{X: 2, Y: 0, Z: 0})
			assertAggregateStep(t, rig, moveIntoBin1, director.Score{
				Hard: 11_000,
				Soft: 10 * director.ScoreScale,
			})

			// half-open upper boundary check: X=10 is outside bin-1 [0,10) and inside bin-2 [10,20);
			// X=20 is outside bin-2 [10,20)
			moveOutsideAll := director.TeleportOp(rig.State, 2, geometry.Point64{X: 20, Y: 0, Z: 0})
			assertAggregateStep(t, rig, moveOutsideAll, director.Score{
				Soft: 10 * director.ScoreScale,
			})

			// repeated moves back and forth must leave zero float drift
			for i := 0; i < 100; i++ {
				m := director.TeleportOp(rig.State, 0, geometry.Point64{X: 11, Y: 0, Z: 0})
				_ = rig.Director.ApplyMove(m)
				if i%2 == 0 {
					rig.Director.RevertMove(m)
				} else {
					back := director.TeleportOp(rig.State, 0, geometry.Point64{X: 0, Y: 0, Z: 0})
					rig.Director.ApplyMove(back)
				}
			}
			if got := rig.Director.CalculateTotalScore(); got != wantInit {
				t.Fatalf("after repeated prop moves: got=%+v, want %+v", got, wantInit)
			}
			if fresh := freshGridScore(t, rig.State); fresh != wantInit {
				t.Fatalf("freshGridScore = %+v, want %+v", fresh, wantInit)
			}
		},
	})
}

func TestBoundingBoxIndex(t *testing.T) {
	if _, err := director.NewBoundingBoxIndex(rules.BoundingBoxRule{Mode: rules.BBoxMode(99)}); err == nil {
		t.Fatal("expected error for invalid BBoxMode")
	}
	if _, err := director.NewBoundingBoxIndex(rules.BoundingBoxRule{HasMaxLimit: true, MaxLimit: -5}); err == nil {
		t.Fatal("expected error for negative MaxLimit")
	}

	RunDirectorTest(t, DirectorTestCase{
		Name: "tracks all modes, boundary tie-breaking, rotation, unplace to empty, and revert",
		Entities: []entity.TestEntity{
			{ID: 1, Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}, W: 4, H: 2, D: 2, RotationMask: geometry.RotAll24},
			{ID: 2, Anchor: geometry.Point64{X: 10, Y: 3, Z: 0}, W: 2, H: 5, D: 3, RotationMask: geometry.RotAll24},
			{ID: 3, Anchor: geometry.Point64{X: 0, Y: 1, Z: 0}, W: 2, H: 2, D: 2},
		},
		Run: func(t *testing.T, rig *TestRig) {
			sumIdx, err := director.NewBoundingBoxIndex(rules.BoundingBoxRule{
				Target: rules.Selector{MatchAny: true},
				Mode:   rules.BBoxSumSpans,
			})
			if err != nil {
				t.Fatalf("NewBoundingBoxIndex(sum) failed: %v", err)
			}
			maxIdx, err := director.NewBoundingBoxIndex(rules.BoundingBoxRule{
				Target:      rules.Selector{MatchAny: true},
				Mode:        rules.BBoxMaxSpan,
				HasMaxLimit: true,
				MaxLimit:    10,
				IsHard:      true,
			})
			if err != nil {
				t.Fatalf("NewBoundingBoxIndex(max) failed: %v", err)
			}
			areaIdx, err := director.NewBoundingBoxIndex(rules.BoundingBoxRule{
				Target: rules.Selector{MatchAny: true},
				Mode:   rules.BBoxAreaXY,
			})
			if err != nil {
				t.Fatalf("NewBoundingBoxIndex(area) failed: %v", err)
			}
			volIdx, err := director.NewBoundingBoxIndex(rules.BoundingBoxRule{
				Target: rules.Selector{MatchAny: true},
				Mode:   rules.BBoxVolume,
			})
			if err != nil {
				t.Fatalf("NewBoundingBoxIndex(vol) failed: %v", err)
			}

			rig.State.SetAggregates(sumIdx, maxIdx, areaIdx, volIdx)

			// bounds: X [0,12) span=12, Y [0,8) span=8, Z [0,3) span=3
			// sum=23, max=12 (excess 2 Hard), area=96, vol=288 -> Soft = (23+96+288)*ScoreScale = 407*ScoreScale
			wantInit := director.Score{
				Hard: 2 * director.ScoreScale,
				Soft: 407 * director.ScoreScale,
			}
			if got := rig.Director.CalculateTotalScore(); got != wantInit {
				t.Fatalf("initial score = %+v, want %+v", got, wantInit)
			}

			// shrink max X from 12 to 8 by moving entity 2 inward to X=6 -> X [0,8) span=8, Y [0,8) span=8, Z [0,3) span=3
			// sum=19, max=8 (<=10 -> Hard 0), area=64, vol=192 -> Soft = 275*ScoreScale
			moveInward := director.TeleportOp(rig.State, 1, geometry.Point64{X: 6, Y: 3, Z: 0})
			assertAggregateStep(t, rig, moveInward, director.Score{Soft: 275 * director.ScoreScale})

			// rotate entity 1 by 90 deg around Z so W=4,H=2 becomes W=2,H=4 -> Y [0,8), X [0,12), Z [0,3)
			var rot90 uint8
			for r := uint8(1); r < 24; r++ {
				bMin, bMax := rig.Entities[0].BoundsAt(geometry.Point64{}, r)
				if bMax.X-bMin.X == 2 && bMax.Y-bMin.Y == 4 {
					rot90 = r
					break
				}
			}
			if rot90 == 0 {
				t.Fatal("failed to find 90-degree Z rotation")
			}
			rotOp := director.RotationOp(rig.State, 0, rot90)
			assertAggregateStep(t, rig, rotOp, wantInit)

			// unplace all 3 entities -> score drops to zero, then revert all 3 back to wantInit
			u0 := director.UnplaceOp(rig.State, 0)
			rig.Director.ApplyMove(u0)
			u1 := director.UnplaceOp(rig.State, 1)
			rig.Director.ApplyMove(u1)
			u2 := director.UnplaceOp(rig.State, 2)
			rig.Director.ApplyMove(u2)
			if got := rig.Director.CalculateTotalScore(); got != (director.Score{}) {
				t.Fatalf("after unplacing all entities: got=%+v, want zero", got)
			}
			if fresh := freshGridScore(t, rig.State); fresh != (director.Score{}) {
				t.Fatalf("after unplacing all entities: fresh=%+v, want zero", fresh)
			}

			// place one entity into empty index and check
			p0 := director.PlaceOp(rig.State, 0, director.Pose{X: 1, Y: 1, Z: 1, Slot: director.NoSlot})
			rig.Director.ApplyMove(p0)
			if fresh := freshGridScore(t, rig.State); fresh != rig.Director.CalculateTotalScore() {
				t.Fatalf("after PlaceOp on empty bbox: fresh=%+v != calc=%+v", fresh, rig.Director.CalculateTotalScore())
			}

			rig.Director.RevertMove(p0)
			rig.Director.RevertMove(u2)
			rig.Director.RevertMove(u1)
			rig.Director.RevertMove(u0)
			if got := rig.Director.CalculateTotalScore(); got != wantInit {
				t.Fatalf("after reverting all: got=%+v, want %+v", got, wantInit)
			}
		},
	})
}

func TestBuiltInAggregatesZeroAllocs(t *testing.T) {
	RunDirectorTest(t, DirectorTestCase{
		Name: "all 3 aggregate indexes with NoCollisionRule stay at 0 allocs/op",
		Entities: []entity.TestEntity{
			{ID: 1, Anchor: geometry.Point64{X: 1, Y: 1, Z: 0}, W: 2, H: 2, D: 2},
			{ID: 2, Anchor: geometry.Point64{X: 12, Y: 1, Z: 0}, W: 2, H: 2, D: 2},
			{ID: 3, Anchor: geometry.Point64{X: 5, Y: 5, Z: 0}, W: 2, H: 2, D: 2},
		},
		Zones: []zones.TestZone{
			{ID: 1, Name: "zone-a", Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}, W: 10, H: 10, D: 10},
			{ID: 2, Name: "zone-b", Anchor: geometry.Point64{X: 10, Y: 0, Z: 0}, W: 10, H: 10, D: 10},
		},
		Rules: []rules.Rule{
			&rules.NoCollisionRule{Target: rules.Selector{MatchAny: true}, Obstacle: rules.Selector{MatchAny: true}},
		},
		Run: func(t *testing.T, rig *TestRig) {
			rig.Entities[0].Def.Props = []float64{2.5}
			rig.Entities[1].Def.Props = []float64{3.0}
			rig.Entities[2].Def.Props = []float64{1.5}

			unplacedIdx, err := director.NewUnplacedPenaltyIndex(rules.UnplacedPenaltyRule{
				Target:  rules.Selector{MatchAny: true},
				Penalty: 5,
				IsHard:  true,
			})
			if err != nil {
				t.Fatal(err)
			}
			zoneIdx, err := director.NewZoneLoadIndex(rules.ZoneLoadRule{
				Target:            rules.Selector{MatchAny: true},
				ZoneSelector:      rules.Selector{MatchAny: true},
				PropIndex:         0,
				HasMaxCount:       true,
				MaxCount:          2,
				HasMaxProp:        true,
				MaxProp:           4.0,
				ActiveZonePenalty: 10,
				IsHard:            true,
			}, rig.Zones)
			if err != nil {
				t.Fatal(err)
			}
			bboxIdx, err := director.NewBoundingBoxIndex(rules.BoundingBoxRule{
				Target: rules.Selector{MatchAny: true},
				Mode:   rules.BBoxSumSpans,
			})
			if err != nil {
				t.Fatal(err)
			}

			rig.State.SetZones(rig.Zones)
			rig.State.SetAggregates(unplacedIdx, zoneIdx, bboxIdx)

			shift := director.ShiftOp(rig.State, 0, 1, 0, 0)
			swap := director.SwapOp(rig.State, 0, 1)
			assertZeroAllocsShiftAndSwap(t, rig.Director, shift, swap)

			unplace := director.UnplaceOp(rig.State, 0)
			rig.Director.ApplyMove(unplace)
			rig.Director.RevertMove(unplace)
			if allocs := testing.AllocsPerRun(100, func() {
				_ = rig.Director.ApplyMove(unplace)
				rig.Director.RevertMove(unplace)
			}); allocs != 0 {
				t.Errorf("UnplaceOp Apply+Revert allocated %.2f times/op, want 0", allocs)
			}
		},
	})
}

func TestScoreDirectorFuzz100kWithAggregates(t *testing.T) {
	rng := rand.New(rand.NewPCG(77, 2026))
	entities := fuzzEntities(rng)

	RunDirectorTest(t, DirectorTestCase{
		Name:     "100k random moves with all 3 aggregate indexes match CalculateTotalScore and freshGridScore",
		Entities: entities,
		Zones: []zones.TestZone{
			{ID: 1, Name: "sector-west", Anchor: geometry.Point64{X: -30, Y: -30, Z: -20}, W: 30, H: 60, D: 40},
			{ID: 2, Name: "sector-east", Anchor: geometry.Point64{X: 0, Y: -30, Z: -20}, W: 30, H: 60, D: 40},
		},
		Rules: []rules.Rule{
			&rules.NoCollisionRule{Target: rules.Selector{MatchAny: true}, Obstacle: rules.Selector{MatchAny: true}},
			&rules.ZoneExclusionRule{Target: rules.Selector{MatchAny: true}, Zone: rules.ByID(1)},
		},
		Run: func(t *testing.T, rig *TestRig) {
			for i, e := range rig.State.Entities {
				e.Def.Props = []float64{float64(i%5+1) * 0.35}
			}

			unplacedIdx, err := director.NewUnplacedPenaltyIndex(rules.UnplacedPenaltyRule{
				Target:  rules.Selector{MatchAny: true},
				Penalty: 4.0,
				IsHard:  true,
			})
			if err != nil {
				t.Fatal(err)
			}
			zoneIdx, err := director.NewZoneLoadIndex(rules.ZoneLoadRule{
				Target:            rules.Selector{MatchAny: true},
				ZoneSelector:      rules.Selector{MatchAny: true},
				PropIndex:         0,
				HasMinCount:       true,
				MinCount:          2,
				HasMaxCount:       true,
				MaxCount:          6,
				HasMaxProp:        true,
				MaxProp:           5.5,
				ActiveZonePenalty: 8.0,
				IsHard:            true,
			}, rig.Zones)
			if err != nil {
				t.Fatal(err)
			}
			bboxIdx, err := director.NewBoundingBoxIndex(rules.BoundingBoxRule{
				Target: rules.Selector{MatchAny: true},
				Mode:   rules.BBoxSumSpans,
			})
			if err != nil {
				t.Fatal(err)
			}

			rig.State.SetZones(rig.Zones)
			rig.State.SetAggregates(unplacedIdx, zoneIdx, bboxIdx)

			gen := solver.NewMoveGenerator(
				77,
				geometry.Point64{X: -fuzzAreaHalfSize, Y: -fuzzAreaHalfSize, Z: -fuzzAreaHalfSize / 2},
				geometry.Point64{X: fuzzAreaHalfSize, Y: fuzzAreaHalfSize, Z: fuzzAreaHalfSize / 2},
				solver.DefaultMoveWeights,
			)
			runningScore := rig.Director.CalculateTotalScore()

			for step := 0; step < fuzzSteps; step++ {
				var m director.MoveOp
				var ok bool
				if rng.IntN(100) < 10 {
					idx := rng.IntN(len(rig.State.Entities))
					if rig.State.IsPlaced(idx) {
						m = director.UnplaceOp(rig.State, idx)
						ok = true
					}
				}
				if !ok {
					m, ok = gen.NextRandom(rig.State)
					if !ok {
						t.Fatalf("step %d: NextRandom returned false", step)
					}
				}
				prevScore := runningScore

				delta := rig.Director.ApplyMove(m)
				runningScore = runningScore.Add(delta)

				if full := rig.Director.CalculateTotalScore(); runningScore != full {
					t.Fatalf("step %d (%s): running=%+v != full=%+v (delta=%+v)", step, m.Kind, runningScore, full, delta)
				}

				if step%fuzzCheckInterval == 0 || step == fuzzSteps-1 {
					if fresh := freshGridScore(t, rig.State); fresh != runningScore {
						t.Fatalf("step %d (%s): fresh=%+v != running=%+v", step, m.Kind, fresh, runningScore)
					}
				}

				if rng.IntN(100) < fuzzRevertPercent {
					rig.Director.RevertMove(m)
					runningScore = prevScore
					if reverted := rig.Director.CalculateTotalScore(); reverted != prevScore {
						t.Fatalf("step %d (%s): reverted=%+v != prev=%+v", step, m.Kind, reverted, prevScore)
					}
					for i := uint8(0); i < m.Count; i++ {
						ed := m.Edits[i]
						if got := rig.State.PoseOf(ed.Entity); got != ed.Before {
							t.Fatalf("step %d (%s): entity %d pose=%+v != before=%+v", step, m.Kind, ed.Entity, got, ed.Before)
						}
					}
				}
			}
		},
	})
}

type tagAntiAffinityBucket struct {
	specialCount int32
}

type tagAntiAffinityReducer struct {
	specialTag tags.Mask
}

func (r tagAntiAffinityReducer) Add(bucket *tagAntiAffinityBucket, e *entity.Entity) {
	if e.Tags.Has(r.specialTag) {
		bucket.specialCount++
	}
}

func (r tagAntiAffinityReducer) Remove(bucket *tagAntiAffinityBucket, e *entity.Entity) {
	if e.Tags.Has(r.specialTag) {
		bucket.specialCount--
	}
}

func (r tagAntiAffinityReducer) Evaluate(_ *zones.Zone, bucket *tagAntiAffinityBucket) director.Score {
	if bucket.specialCount <= 1 {
		return director.Score{}
	}
	return director.Score{Hard: int64(bucket.specialCount-1) * director.ScoreScale}
}

func TestZoneAggregateCustomReducer(t *testing.T) {
	if _, err := director.NewZoneAggregateIndex[tagAntiAffinityBucket](
		rules.Selector{MatchAny: true},
		rules.Selector{MatchAny: true},
		nil,
		nil,
	); err == nil {
		t.Fatal("expected error for nil ZoneReducer")
	}

	const tagLeader = 1
	RunDirectorTest(t, DirectorTestCase{
		Name: "custom ZoneReducer enforces anti-affinity per zone with zero allocs",
		Entities: []entity.TestEntity{
			{ID: 1, Tags: []int{tagLeader}, Anchor: geometry.Point64{X: 1, Y: 1, Z: 0}, W: 1, H: 1, D: 1},
			{ID: 2, Tags: []int{tagLeader}, Anchor: geometry.Point64{X: 11, Y: 1, Z: 0}, W: 1, H: 1, D: 1},
			{ID: 3, Anchor: geometry.Point64{X: 2, Y: 2, Z: 0}, W: 1, H: 1, D: 1},
		},
		Zones: []zones.TestZone{
			{ID: 1, Name: "row-1", Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}, W: 10, H: 10, D: 10},
			{ID: 2, Name: "row-2", Anchor: geometry.Point64{X: 10, Y: 0, Z: 0}, W: 10, H: 10, D: 10},
		},
		Run: func(t *testing.T, rig *TestRig) {
			idx, err := director.NewZoneAggregateIndex[tagAntiAffinityBucket](
				rules.Selector{MatchAny: true},
				rules.Selector{MatchAny: true},
				rig.Zones,
				tagAntiAffinityReducer{specialTag: tags.NewMask().With(tagLeader)},
			)
			if err != nil {
				t.Fatalf("NewZoneAggregateIndex failed: %v", err)
			}
			rig.State.SetZones(rig.Zones)
			rig.State.SetAggregates(idx)

			if got := rig.Director.CalculateTotalScore(); got != (director.Score{}) {
				t.Fatalf("initial score = %+v, want zero", got)
			}

			// moving leader 2 into row-1 creates 2 leaders in row-1 -> 1*ScoreScale Hard
			intoRow1 := director.TeleportOp(rig.State, 1, geometry.Point64{X: 3, Y: 3, Z: 0})
			assertAggregateStep(t, rig, intoRow1, director.Score{Hard: 1 * director.ScoreScale})

			shift := director.ShiftOp(rig.State, 0, 1, 0, 0)
			swap := director.SwapOp(rig.State, 0, 1)
			assertZeroAllocsShiftAndSwap(t, rig.Director, shift, swap)
		},
	})
}

type weightedPerimeterEval struct{}

func (weightedPerimeterEval) EvaluateBox(minPt, maxPt geometry.Point64) float64 {
	return float64(2*(maxPt.X-minPt.X) + (maxPt.Y - minPt.Y))
}

func TestBoundingBoxCustomEvaluator(t *testing.T) {
	RunDirectorTest(t, DirectorTestCase{
		Name: "custom BBoxEvaluator scores custom box formula with zero allocs",
		Entities: []entity.TestEntity{
			{ID: 1, Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}, W: 2, H: 2, D: 2},
			{ID: 2, Anchor: geometry.Point64{X: 6, Y: 3, Z: 0}, W: 2, H: 2, D: 2},
		},
		Run: func(t *testing.T, rig *TestRig) {
			idx, err := director.NewBoundingBoxIndex(rules.BoundingBoxRule{
				Target: rules.Selector{MatchAny: true},
				Axes:   rules.BBoxAxesXY,
				Eval:   weightedPerimeterEval{},
			})
			if err != nil {
				t.Fatalf("NewBoundingBoxIndex failed: %v", err)
			}
			rig.State.SetAggregates(idx)

			// spanX=8 [0,8), spanY=5 [0,5) -> 2*8 + 5 = 21
			wantInit := director.Score{Soft: 21 * director.ScoreScale}
			if got := rig.Director.CalculateTotalScore(); got != wantInit {
				t.Fatalf("initial score = %+v, want %+v", got, wantInit)
			}

			// move entity 2 to X=4 -> spanX=6, spanY=5 -> 2*6 + 5 = 17
			inward := director.TeleportOp(rig.State, 1, geometry.Point64{X: 4, Y: 3, Z: 0})
			assertAggregateStep(t, rig, inward, director.Score{Soft: 17 * director.ScoreScale})

			shift := director.ShiftOp(rig.State, 0, 1, 0, 0)
			swap := director.SwapOp(rig.State, 0, 1)
			assertZeroAllocsShiftAndSwap(t, rig.Director, shift, swap)
		},
	})
}

func TestZoneAggregateUsesBoundsCenter(t *testing.T) {
	RunDirectorTest(t, DirectorTestCase{
		Name: "in-place rotation keeping BoundsCenter in zone does not move zone count",
		Entities: []entity.TestEntity{
			{ID: 1, Anchor: geometry.Point64{X: 1, Y: 1, Z: 0}, W: 6, H: 2, D: 2, RotationMask: geometry.RotAxisZ},
		},
		Zones: []zones.TestZone{
			{ID: 1, Name: "left", Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}, W: 5, H: 10, D: 10},
			{ID: 2, Name: "right", Anchor: geometry.Point64{X: 5, Y: 0, Z: 0}, W: 5, H: 10, D: 10},
		},
		Run: func(t *testing.T, rig *TestRig) {
			// entity bounds [1,7)x[1,3)x[0,2) -> center (4,2,1) in left zone [0,5)
			idx, err := director.NewZoneLoadIndex(rules.ZoneLoadRule{
				Target:       rules.Selector{MatchAny: true},
				ZoneSelector: rules.ByID(2),
				HasMaxCount:  true,
				MaxCount:     0,
				IsHard:       true,
			}, rig.Zones)
			if err != nil {
				t.Fatal(err)
			}
			rig.State.SetAggregates(idx)
			if got := rig.Director.CalculateTotalScore(); got != (director.Score{}) {
				t.Fatalf("initial score=%+v, want zero", got)
			}

			// move to X=2 -> bounds [2,8) -> center (5,2,1) enters right zone [5,10)
			shift := director.ShiftOp(rig.State, 0, 1, 0, 0)
			delta := rig.Director.ApplyMove(shift)
			want := director.Score{Hard: 1 * director.ScoreScale}
			if delta != want || rig.Director.CalculateTotalScore() != want {
				t.Fatalf("delta=%+v total=%+v, want %+v", delta, rig.Director.CalculateTotalScore(), want)
			}
			rig.Director.RevertMove(shift)
			if got := rig.Director.CalculateTotalScore(); got != (director.Score{}) {
				t.Fatalf("reverted=%+v, want zero", got)
			}
		},
	})
}

func TestZoneLoadExtremePropsNoOverflow(t *testing.T) {
	e := entity.BuildTestEntity(entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 1, Y: 1, Z: 0}, W: 1, H: 1, D: 1})
	e.Def.Props = []float64{-1e15}
	z := zones.BuildTestZone(zones.TestZone{ID: 1, Name: "z", Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}, W: 10, H: 10, D: 10})
	state, err := director.NewBuilder(geometry.Point64{X: -10, Y: -10, Z: -10}, geometry.Point64{X: 20, Y: 20, Z: 20}, 8).
		AddEntities(e).
		AddZones(z).
		AddHardRule(rules.ZoneLoadRule{
			Target: rules.Selector{MatchAny: true}, ZoneSelector: rules.ByID(1),
			PropIndex: 0, HasMinProp: true, MinProp: 1e15,
		}).
		Build()
	if err != nil {
		t.Fatal(err)
	}
	score := director.NewScoreDirector(state).CalculateTotalScore()
	if score.Hard <= 0 {
		t.Fatalf("expected positive hard violation on extreme prop diff, got %+v", score)
	}
}

func TestUnplacedPenaltyTinyWeightAccumulates(t *testing.T) {
	wMin := geometry.Point64{X: -10, Y: -10, Z: -10}
	wMax := geometry.Point64{X: 10, Y: 10, Z: 10}
	b := director.NewBuilder(wMin, wMax, 8)
	for id := uint64(1); id <= 20; id++ {
		e := entity.BuildTestEntity(entity.TestEntity{ID: id, W: 1, H: 1, D: 1})
		e.State.Placed = false
		b.AddEntities(e)
	}
	state, err := b.AddSoftRule(rules.UnplacedPenaltyRule{
		Target:  rules.Selector{MatchAny: true},
		Penalty: 0.00001, // rounds to 0 per entity, but 20 * 0.00001 = 0.0002 -> Soft=2
	}, 1.0).Build()
	if err != nil {
		t.Fatal(err)
	}
	got := director.NewScoreDirector(state).CalculateTotalScore()
	if got.Soft != 2 {
		t.Fatalf("got Soft=%d, want 2", got.Soft)
	}
}
