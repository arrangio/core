package director_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/arrangio/core/director"
	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
	"github.com/arrangio/core/rules"
	"github.com/arrangio/core/zones"
)

func TestBuilderValidationErrors(t *testing.T) {
	wMin := geometry.Point64{X: -100, Y: -100, Z: -100}
	wMax := geometry.Point64{X: 100, Y: 100, Z: 100}
	newEnt := func(id uint64, static bool) *entity.Entity {
		return entity.BuildTestEntity(entity.TestEntity{
			ID:       id,
			IsStatic: static,
			Anchor:   geometry.Point64{X: 0, Y: 0, Z: 0},
			W:        2, H: 2, D: 2,
		})
	}
	newZone := func(id uint64) *zones.Zone {
		return zones.BuildTestZone(zones.TestZone{
			ID: id, Name: fmt.Sprintf("z-%d", id),
			Anchor: geometry.Point64{X: 0, Y: 0, Z: 0},
			W:      10, H: 10, D: 10,
		})
	}

	tests := []struct {
		name  string
		build func() (*director.State, error)
	}{
		{
			name: "invalid world bounds",
			build: func() (*director.State, error) {
				return director.NewBuilder(wMax, wMin, 8).Build()
			},
		},
		{
			name: "negative cell size",
			build: func() (*director.State, error) {
				return director.NewBuilder(wMin, wMax, -1).Build()
			},
		},
		{
			name: "nil rule",
			build: func() (*director.State, error) {
				return director.NewBuilder(wMin, wMax, 8).AddHardRule(nil).Build()
			},
		},
		{
			name: "typed nil rule",
			build: func() (*director.State, error) {
				return director.NewBuilder(wMin, wMax, 8).AddHardRule((*rules.DistanceRule)(nil)).Build()
			},
		},
		{
			name: "unsupported rule type",
			build: func() (*director.State, error) {
				return director.NewBuilder(wMin, wMax, 8).AddHardRule("not a rule").Build()
			},
		},
		{
			name: "non-positive soft weight",
			build: func() (*director.State, error) {
				return director.NewBuilder(wMin, wMax, 8).AddSoftRule(&rules.BoundingBoxRule{}, 0).Build()
			},
		},
		{
			name: "nil entity",
			build: func() (*director.State, error) {
				return director.NewBuilder(wMin, wMax, 8).AddEntities(nil).Build()
			},
		},
		{
			name: "duplicate entity ID",
			build: func() (*director.State, error) {
				return director.NewBuilder(wMin, wMax, 8).AddEntities(newEnt(1, false), newEnt(1, false)).Build()
			},
		},
		{
			name: "nil zone",
			build: func() (*director.State, error) {
				return director.NewBuilder(wMin, wMax, 8).AddZones(nil).Build()
			},
		},
		{
			name: "duplicate zone ID",
			build: func() (*director.State, error) {
				return director.NewBuilder(wMin, wMax, 8).AddZones(newZone(1), newZone(1)).Build()
			},
		},
		{
			name: "SetDomain on static entity",
			build: func() (*director.State, error) {
				return director.NewBuilder(wMin, wMax, 8).
					AddEntities(newEnt(10, true)).
					SetDomain(10, director.PlacementDomain{Kind: director.DomainBox, Min: wMin, Max: geometry.Point64{X: wMax.X - 1, Y: wMax.Y - 1, Z: wMax.Z - 1}, Step: geometry.Point64{X: 1, Y: 1, Z: 1}}).
					Build()
			},
		},
		{
			name: "invalid SlotGroup index",
			build: func() (*director.State, error) {
				return director.NewBuilder(wMin, wMax, 8).
					AddEntities(newEnt(1, false)).
					SetDomain(1, director.PlacementDomain{Kind: director.DomainSlots, SlotGroup: 2}).
					Build()
			},
		},
		{
			name: "duplicate slot assignment",
			build: func() (*director.State, error) {
				b := director.NewBuilder(wMin, wMax, 8)
				sg := b.AddSlotGroup(director.NewSlotGroup([]director.SlotDef{{Anchor: geometry.Point64{X: 0}}}))
				dom := director.PlacementDomain{Kind: director.DomainSlots, SlotGroup: sg}
				return b.AddEntities(newEnt(1, false), newEnt(2, false)).
					SetDomain(1, dom).SetDomain(2, dom).
					SetEntitySlot(1, 0, true).SetEntitySlot(2, 0, true).
					Build()
			},
		},
		{
			name: "invalid aggregate rule",
			build: func() (*director.State, error) {
				return director.NewBuilder(wMin, wMax, 8).
					AddEntities(newEnt(1, false)).
					AddHardRule(rules.UnplacedPenaltyRule{Penalty: -1}).
					Build()
			},
		},
		{
			name: "entity out of world bounds",
			build: func() (*director.State, error) {
				far := entity.BuildTestEntity(entity.TestEntity{
					ID: 1, Anchor: geometry.Point64{X: 500, Y: 0, Z: 0}, W: 2, H: 2, D: 2,
				})
				return director.NewBuilder(wMin, wMax, 8).AddEntities(far).Build()
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := tc.build(); err == nil {
				t.Fatalf("expected error for %q, got nil", tc.name)
			}
		})
	}
}

func TestBuilderAllFourPlans(t *testing.T) {
	wMin := geometry.Point64{X: -100, Y: -100, Z: -100}
	wMax := geometry.Point64{X: 100, Y: 100, Z: 100}

	e1 := entity.BuildTestEntity(entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 3, Y: 1, Z: 0}, W: 2, H: 2, D: 2})
	e2 := entity.BuildTestEntity(entity.TestEntity{ID: 2, Anchor: geometry.Point64{X: 12, Y: 1, Z: 0}, W: 2, H: 2, D: 2})
	e3 := entity.BuildTestEntity(entity.TestEntity{ID: 3, Anchor: geometry.Point64{X: 5, Y: 5, Z: 0}, W: 2, H: 2, D: 2})
	e1.Def.Props = []float64{2.0}
	e2.Def.Props = []float64{2.5}
	e3.Def.Props = []float64{1.0}

	z1 := zones.BuildTestZone(zones.TestZone{ID: 1, Name: "zone-1", Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}, W: 10, H: 10, D: 10})
	z2 := zones.BuildTestZone(zones.TestZone{ID: 2, Name: "zone-2", Anchor: geometry.Point64{X: 10, Y: 0, Z: 0}, W: 10, H: 10, D: 10})

	state, err := director.NewBuilder(wMin, wMax, 8).
		AddEntities(e1, e2, e3).
		AddZones(z1, z2).
		AddHardRule(&rules.AxisRestrictionRule{Target: rules.Selector{MatchAny: true}, Axis: rules.AxisX, Op: rules.OpGe, Ref: 0}).
		AddHardRule(&rules.NoCollisionRule{Target: rules.Selector{MatchAny: true}, Obstacle: rules.Selector{MatchAny: true}}).
		AddSoftRule(&rules.DistanceRule{From: rules.ByID(1), To: rules.ByID(2), Bounds: rules.MaxBounds(8), Metric: geometry.L1Metric{}}, 1.0).
		AddHardRule(&rules.UnplacedPenaltyRule{Target: rules.Selector{MatchAny: true}, Penalty: 5}).
		AddHardRule(&rules.ZoneLoadRule{
			Target: rules.Selector{MatchAny: true}, ZoneSelector: rules.Selector{MatchAny: true},
			PropIndex: 0, HasMaxCount: true, MaxCount: 2, HasMaxProp: true, MaxProp: 3.5, ActiveZonePenalty: 4,
		}).
		AddSoftRule(&rules.BoundingBoxRule{Target: rules.Selector{MatchAny: true}, Axes: rules.BBoxAxesXY, Mode: rules.BBoxSumSpans}, 1.0).
		Build()
	if err != nil {
		t.Fatalf("Build failed: %v", err)
	}

	sd := director.NewScoreDirector(state)

	initScore := sd.CalculateTotalScore()
	if fresh := freshGridScore(t, state); fresh != initScore {
		t.Fatalf("initial freshGridScore = %+v, want %+v", fresh, initScore)
	}

	// moving entity 2 into zone-1 triggers count/prop overload and updates distance and bounding box
	moveIntoZone1 := director.TeleportOp(state, 1, geometry.Point64{X: 7, Y: 1, Z: 0})
	before := sd.CalculateTotalScore()
	delta := sd.ApplyMove(moveIntoZone1)
	after := sd.CalculateTotalScore()
	if delta != after.Sub(before) {
		t.Fatalf("ApplyMove delta = %+v, want %+v", delta, after.Sub(before))
	}
	if fresh := freshGridScore(t, state); fresh != after {
		t.Fatalf("after ApplyMove freshGridScore = %+v, want %+v", fresh, after)
	}
	sd.RevertMove(moveIntoZone1)
	if reverted := sd.CalculateTotalScore(); reverted != initScore {
		t.Fatalf("after RevertMove total = %+v, want %+v", reverted, initScore)
	}

	unplace := director.UnplaceOp(state, 2)
	deltaU := sd.ApplyMove(unplace)
	afterU := sd.CalculateTotalScore()
	if deltaU != afterU.Sub(initScore) {
		t.Fatalf("UnplaceOp delta = %+v, want %+v", deltaU, afterU.Sub(initScore))
	}
	if fresh := freshGridScore(t, state); fresh != afterU {
		t.Fatalf("after UnplaceOp freshGridScore = %+v, want %+v", fresh, afterU)
	}
	sd.RevertMove(unplace)

	shift := director.ShiftOp(state, 0, 1, 0, 0)
	swap := director.SwapOp(state, 0, 1)
	assertZeroAllocsShiftAndSwap(t, sd, shift, swap)
}

func TestBuilderSlotPlacement(t *testing.T) {
	wMin := geometry.Point64{X: -50, Y: -50, Z: -50}
	wMax := geometry.Point64{X: 50, Y: 50, Z: 50}

	e1 := entity.BuildTestEntity(entity.TestEntity{ID: 1, Anchor: geometry.Point64{}, W: 2, H: 2, D: 2})
	e2 := entity.BuildTestEntity(entity.TestEntity{ID: 2, Anchor: geometry.Point64{}, W: 2, H: 2, D: 2})

	sg := director.NewSlotGroup([]director.SlotDef{
		{Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}},
		{Anchor: geometry.Point64{X: 10, Y: 0, Z: 0}},
		{Anchor: geometry.Point64{X: 20, Y: 0, Z: 0}},
	})

	b := director.NewBuilder(wMin, wMax, 8)
	sgIdx := b.AddSlotGroup(sg)
	dom := director.PlacementDomain{Kind: director.DomainSlots, SlotGroup: sgIdx}

	state, err := b.AddEntities(e1, e2).
		SetDomain(1, dom).SetDomain(2, dom).
		SetEntitySlot(1, 0, true).SetEntitySlot(2, 1, true).
		AddSoftRule(&rules.DistanceRule{From: rules.ByID(1), To: rules.ByID(2), Bounds: rules.AttractBounds(), Metric: geometry.L1Metric{}}, 1.0).
		AddHardRule(&rules.UnplacedPenaltyRule{Target: rules.Selector{MatchAny: true}, Penalty: 50}).
		Build()
	if err != nil {
		t.Fatalf("Build failed: %v", err)
	}
	builtSG := state.SlotGroups[sgIdx]
	if sg.FreeCount() != 3 {
		t.Fatalf("input SlotGroup mutated: free=%d, want 3", sg.FreeCount())
	}
	if builtSG.FreeCount() != 1 || state.SlotOf(0) != 0 || state.SlotOf(1) != 1 {
		t.Fatalf("unexpected initial slots: free=%d slot0=%d slot1=%d", builtSG.FreeCount(), state.SlotOf(0), state.SlotOf(1))
	}

	sd := director.NewScoreDirector(state)
	if got := sd.CalculateTotalScore(); got != (director.Score{Soft: 10 * director.ScoreScale}) {
		t.Fatalf("initial score = %+v, want Soft=10*ScoreScale", got)
	}

	assign := director.AssignOp(state, 0, 2)
	delta := sd.ApplyMove(assign)
	if delta != (director.Score{}) || state.SlotOf(0) != 2 || !builtSG.IsFree(0) || builtSG.IsFree(2) {
		t.Fatalf("AssignOp mismatch: delta=%+v slot0=%d free0=%v free2=%v", delta, state.SlotOf(0), builtSG.IsFree(0), builtSG.IsFree(2))
	}

	swap := director.SwapOp(state, 0, 1)
	_ = sd.ApplyMove(swap)
	if state.SlotOf(0) != 1 || state.SlotOf(1) != 2 {
		t.Fatalf("SwapOp slots = (%d, %d), want (1, 2)", state.SlotOf(0), state.SlotOf(1))
	}

	unplace := director.UnplaceOp(state, 0)
	_ = sd.ApplyMove(unplace)
	if !builtSG.IsFree(1) || builtSG.FreeCount() != 2 || sd.CalculateTotalScore().Hard != 50*director.ScoreScale {
		t.Fatalf("after UnplaceOp: free=%d score=%+v", builtSG.FreeCount(), sd.CalculateTotalScore())
	}

	sd.RevertMove(unplace)
	sd.RevertMove(swap)
	sd.RevertMove(assign)
	if state.SlotOf(0) != 0 || state.SlotOf(1) != 1 || builtSG.FreeCount() != 1 {
		t.Fatalf("after full revert: slot0=%d slot1=%d free=%d", state.SlotOf(0), state.SlotOf(1), builtSG.FreeCount())
	}
}

func ExampleNewBuilder() {
	b1 := entity.BuildTestEntity(entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}, W: 4, H: 4, D: 4})
	b2 := entity.BuildTestEntity(entity.TestEntity{ID: 2, Anchor: geometry.Point64{X: 2, Y: 0, Z: 0}, W: 4, H: 4, D: 4})

	state, err := director.NewBuilder(
		geometry.Point64{X: -100, Y: -100, Z: -100},
		geometry.Point64{X: 100, Y: 100, Z: 100},
		16,
	).
		AddEntities(b1, b2).
		AddHardRule(&rules.NoCollisionRule{Target: rules.Selector{MatchAny: true}, Obstacle: rules.Selector{MatchAny: true}}).
		AddSoftRule(&rules.DistanceRule{From: rules.ByID(1), To: rules.ByID(2), Bounds: rules.AttractBounds(), Metric: geometry.L1Metric{}}, 1.0).
		AddSoftRule(&rules.BoundingBoxRule{Target: rules.Selector{MatchAny: true}, Axes: rules.BBoxAxisX, Mode: rules.BBoxSumSpans}, 1.0).
		Build()
	if err != nil {
		panic(err)
	}

	sd := director.NewScoreDirector(state)
	score := sd.CalculateTotalScore()
	fmt.Printf("hard=%.1f soft=%.1f\n", score.HardFloat(), score.SoftFloat())
	// Output:
	// hard=4.0 soft=8.0
}

func TestBuilder_ValidatesRules(t *testing.T) {
	wMin := geometry.Point64{X: -10, Y: -10, Z: -10}
	wMax := geometry.Point64{X: 10, Y: 10, Z: 10}
	badRules := []struct {
		name string
		rule any
	}{
		{"separation_negative", &rules.SeparationRule{MinDistance: -1}},
		{"proximity_negative", &rules.ProximityRule{MaxDist: -1}},
		{"clearance_negative", &rules.ClearanceRule{Padding: geometry.Point64{X: -1}}},
		{"alignment_bad_axis", &rules.AlignmentRule{Axis: 99}},
		{"alignment_negative_radius", &rules.AlignmentRule{Axis: rules.AxisX, Radius: -1}},
		{"containment_inverted", &rules.ContainmentRule{Min: geometry.Point64{X: 5}, Max: geometry.Point64{X: 1}}},
		{"axis_restriction_bad_axis", &rules.AxisRestrictionRule{Axis: 9}},
		{"axis_restriction_bad_op", &rules.AxisRestrictionRule{Axis: rules.AxisX, Op: 99}},
		{"orientation_empty_marker", &rules.OrientationRule{TargetVector: geometry.Point64{Y: 1}}},
		{"orientation_zero_vector", &rules.OrientationRule{Marker: "front"}},
		{"distance_negative_min", rules.DistanceRule{Bounds: rules.MinBounds(-1)}},
		{"distance_inverted_bounds", rules.DistanceRule{Bounds: rules.BandBounds(10, 5)}},
		{"pair_nil_eval", rules.PairRule{}},
	}
	for _, tc := range badRules {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := director.NewBuilder(wMin, wMax, 8).AddHardRule(tc.rule).Build(); err == nil {
				t.Fatalf("expected Build error for %s, got nil", tc.name)
			}
		})
	}
}

func TestBuilderFixesAndIdempotency(t *testing.T) {
	wMin := geometry.Point64{X: 0, Y: 0, Z: 0}
	wMax := geometry.Point64{X: 40, Y: 40, Z: 20}

	// auto cellSize == 0 + defaultDom.Max == worldMax - 1 + soft ZoneLoadRule ActiveWeight
	e := entity.BuildTestEntity(entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 2, Y: 2, Z: 0}, W: 2, H: 2, D: 2})
	z := zones.BuildTestZone(zones.TestZone{ID: 1, Name: "bin", Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}, W: 40, H: 40, D: 20})
	b := director.NewBuilder(wMin, wMax, 0).
		AddEntities(e).
		AddZones(z)
	b.AddSlotGroup(director.NewSlotGroup([]director.SlotDef{{Anchor: geometry.Point64{X: 1, Y: 1, Z: 0}}}))
	b.AddSoftRule(rules.ZoneLoadRule{
		Target: rules.Selector{MatchAny: true}, ZoneSelector: rules.ByID(1),
		PropIndex: -1, ActiveZonePenalty: 2.0,
	}, 3.0)
	s1, err := b.Build()
	if err != nil {
		t.Fatalf("first Build failed: %v", err)
	}
	wantMax := geometry.Point64{X: wMax.X - 1, Y: wMax.Y - 1, Z: wMax.Z - 1}
	if s1.Domains[0].Max != wantMax {
		t.Fatalf("defaultDom.Max=%v, want %v", s1.Domains[0].Max, wantMax)
	}
	if got := director.NewScoreDirector(s1).CalculateTotalScore(); got.Soft != 6*director.ScoreScale {
		t.Fatalf("soft ZoneLoadRule ActiveWeight not applied: got %+v, want Soft=6*ScoreScale", got)
	}

	// second Build must succeed independently
	s2, err := b.Build()
	if err != nil {
		t.Fatalf("second Build failed: %v", err)
	}
	if s1.SlotGroups[0] == s2.SlotGroups[0] {
		t.Fatal("Build reused same SlotGroup pointer across builds")
	}

	// strict validation & errors.Join
	var nilAgg *director.UnplacedPenaltyIndex
	_, err = director.NewBuilder(wMin, wMax, 8).
		AddHardRule(nil).
		AddAggregate(nilAgg).
		Build()
	if err == nil || !strings.Contains(err.Error(), "rule") || !strings.Contains(err.Error(), "aggregate") {
		t.Fatalf("expected joined errors, got: %v", err)
	}
	if _, err := director.NewBuilder(wMin, wMax, 8).MaxExpandedTerms(-1).Build(); err == nil {
		t.Fatal("expected error for negative MaxExpandedTerms without relational rules")
	}
	if _, err := director.NewBuilder(wMin, wMax, 8).
		AddEntities(entity.BuildTestEntity(entity.TestEntity{ID: 1, W: 1, H: 1, D: 1})).
		SetDomain(1, director.PlacementDomain{Kind: director.DomainBox, Min: wMin, Max: wMax}).
		Build(); err == nil {
		t.Fatal("expected error for DomainBox.Max == worldMax")
	}
	if _, err := director.NewBuilder(wMin, wMax, 8).
		AddEntities(entity.BuildTestEntity(entity.TestEntity{ID: 1, W: 1, H: 1, D: 1})).
		SetEntitySlot(1, 0, false).
		Build(); err == nil {
		t.Fatal("expected error for SetEntitySlot with placed=false and slot != NoSlot")
	}
	bOut := director.NewBuilder(wMin, wMax, 8)
	bOut.AddSlotGroup(director.NewSlotGroup([]director.SlotDef{{Anchor: wMax}}))
	if _, err := bOut.Build(); err == nil {
		t.Fatal("expected error for out-of-bounds slot anchor")
	}
}
