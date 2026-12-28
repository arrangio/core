package director

import (
	"math"
	"slices"
	"testing"
	"unsafe"

	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
	"github.com/arrangio/core/grid"
	"github.com/arrangio/core/rules"
)

// `fixedMetric` is a fake `geometry.Metric` that always returns `val` for testing custom metrics
type fixedMetric struct {
	val float64
}

func (m fixedMetric) Distance(_, _ geometry.Point64) float64 {
	return m.val
}

// `coPlacedEval` is a fake `PairEvaluator` that penalizes when `a` is placed but `b` is not
type coPlacedEval struct{}

func (coPlacedEval) EvaluatePair(a, b *entity.Entity) float64 {
	if a.State.Placed && !b.State.Placed {
		return 1
	}
	return 0
}

func TestRelTermSizeIs40Bytes(t *testing.T) {
	if got := unsafe.Sizeof(RelTerm{}); got != 40 {
		t.Fatalf("unsafe.Sizeof(RelTerm{}) = %d, want 40", got)
	}
}

func TestBuildCSRMovableStaticAndIsolated(t *testing.T) {
	// 5 movable (`0..4`, where `4` is isolated) and 2 static (`5, 6`)
	terms := []RelTerm{
		{A: 0, B: 1}, // tid 0: movable-movable
		{A: 1, B: 2}, // tid 1: movable-movable
		{A: 1, B: 3}, // tid 2: movable-movable
		{A: 2, B: 5}, // tid 3: movable-static
		{A: 5, B: 6}, // tid 4: static-static (0 entries in CSR)
	}

	csr, maxCap := buildCSR(5, terms)
	if len(csr.Offsets) != 6 {
		t.Fatalf("len(Offsets) = %d, want 6", len(csr.Offsets))
	}

	wantLists := [][]uint32{
		{0},
		{0, 1, 2},
		{1, 3},
		{2},
		nil,
	}
	for i, want := range wantLists {
		got := csr.TermsOf(i)
		if !slices.Equal(got, want) {
			t.Errorf("TermsOf(%d) = %v, want %v", i, got, want)
		}
	}

	// top1 = 3 (entity 1), top2 = 2 (entity 2), len(terms) = 5 -> min(5, 3+2) = 5
	if maxCap != 5 {
		t.Errorf("MaxTermBufCap = %d, want 5", maxCap)
	}
}

func TestEvalTermDistanceAndCustom(t *testing.T) {
	e0 := entity.BuildTestEntity(entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}, W: 2, H: 2, D: 2})  // center (1, 1, 1)
	e1 := entity.BuildTestEntity(entity.TestEntity{ID: 2, Anchor: geometry.Point64{X: 10, Y: 0, Z: 0}, W: 2, H: 2, D: 2}) // center (11, 1, 1), dist 10
	e2 := entity.BuildTestEntity(entity.TestEntity{ID: 3, Anchor: geometry.Point64{X: 5, Y: 0, Z: 0}, W: 2, H: 2, D: 2})  // center (6, 1, 1), dist 5 from e0
	e3 := entity.BuildTestEntity(entity.TestEntity{ID: 4, Anchor: geometry.Point64{X: 20, Y: 0, Z: 0}, W: 2, H: 2, D: 2})
	e3.State.Placed = false // unplaced

	all := []*entity.Entity{e0, e1, e2, e3}

	cases := []struct {
		name string
		term RelTerm
		want Score
	}{
		{
			name: "too close (d=5 < MinDist=8)",
			term: RelTerm{A: 0, B: 2, Param0: 8, Param1: 12, Weight: 2, AuxID: metricL2, Kind: RelDistance, IsHard: true},
			want: Score{Hard: 6 * ScoreScale}, // (8-5)*2
		},
		{
			name: "in band (d=10 in [8, 12])",
			term: RelTerm{A: 0, B: 1, Param0: 8, Param1: 12, Weight: 2, AuxID: metricL2, Kind: RelDistance, IsHard: true},
			want: Score{},
		},
		{
			name: "too far (d=10 > MaxDist=6)",
			term: RelTerm{A: 0, B: 1, Param0: 2, Param1: 6, Weight: 1.5, AuxID: metricL1, Kind: RelDistance, IsHard: false},
			want: Score{Soft: 6 * ScoreScale}, // (10-6)*1.5
		},
		{
			name: "+Inf upper bound (d=10 >= MinDist=5)",
			term: RelTerm{A: 0, B: 1, Param0: 5, Param1: math.Inf(1), Weight: 1, AuxID: metricLInf, Kind: RelDistance, IsHard: false},
			want: Score{},
		},
		{
			name: "attract (Min=0, Max=0 -> penalty d=10)",
			term: RelTerm{A: 0, B: 1, Param0: 0, Param1: 0, Weight: 1, AuxID: metricL2, Kind: RelDistance, IsHard: false},
			want: Score{Soft: 10 * ScoreScale},
		},
		{
			name: "unplaced skipped by default",
			term: RelTerm{A: 0, B: 3, Param0: 0, Param1: 0, Weight: 1, AuxID: metricL2, Kind: RelDistance, IsHard: true},
			want: Score{},
		},
		{
			name: "custom metric",
			term: RelTerm{A: 0, B: 1, Param0: 0, Param1: 4, Weight: 1, AuxID: metricCustomBase, Kind: RelDistance, IsHard: false},
			want: Score{Soft: 3 * ScoreScale}, // 7-4
		},
		{
			name: "RelCustom with RelFlagEvalUnplaced",
			term: RelTerm{A: 0, B: 3, Weight: 3, AuxID: 0, Kind: RelCustom, Flags: RelFlagEvalUnplaced, IsHard: true},
			want: Score{Hard: 3 * ScoreScale}, // 1*3
		},
		{
			name: "RelCustom without RelFlagEvalUnplaced",
			term: RelTerm{A: 0, B: 3, Weight: 3, AuxID: 0, Kind: RelCustom, IsHard: true},
			want: Score{},
		},
	}

	plan := &RelationalPlan{
		Terms:         make([]RelTerm, len(cases)),
		CustomMetrics: []geometry.Metric{fixedMetric{val: 7}},
		CustomEvals:   []rules.PairEvaluator{coPlacedEval{}},
	}
	for i, tc := range cases {
		plan.Terms[i] = tc.term
		t.Run(tc.name, func(t *testing.T) {
			if got := plan.evalTerm(uint32(i), all); got != tc.want {
				t.Errorf("evalTerm() = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func setupRelational(t *testing.T, entities []*entity.Entity, rawRules []rules.Rule, terms []RelTerm, evals ...rules.PairEvaluator) (*State, *ScoreDirector) {
	t.Helper()
	g, err := grid.NewGrid[*entity.Entity](3, -1000, -1000, -1000, 1000, 1000, 1000, 100)
	if err != nil {
		t.Fatalf("NewGrid failed: %v", err)
	}
	for _, e := range entities {
		if e.State.Placed && !g.Insert(e) {
			t.Fatalf("grid insert failed for entity %d", e.ID)
		}
	}
	st := NewState(g, nil, entities, BindHard(rawRules))
	if terms != nil {
		csr, maxCap := buildCSR(len(st.Entities), terms)
		if err := st.SetRelational(&RelationalPlan{
			Terms:         terms,
			CSR:           csr,
			CustomEvals:   evals,
			MaxTermBufCap: maxCap,
		}); err != nil {
			t.Fatalf("SetRelational failed: %v", err)
		}
	}
	return st, NewScoreDirector(st)
}

func TestStateSetRelationalValidation(t *testing.T) {
	all := []*entity.Entity{
		entity.BuildTestEntity(entity.TestEntity{ID: 1, W: 2, H: 2, D: 2}),
		entity.BuildTestEntity(entity.TestEntity{ID: 2, IsStatic: true, Anchor: geometry.Point64{X: 10}, W: 2, H: 2, D: 2}),
	}
	st, _ := setupRelational(t, all, nil, nil)

	if len(st.Entities) != 1 || len(st.AllEntities) != 2 {
		t.Fatalf("unexpected slices: movable=%d all=%d", len(st.Entities), len(st.AllEntities))
	}
	if err := st.SetRelational(nil); err != nil {
		t.Fatalf("SetRelational(nil): %v", err)
	}
	if err := st.SetRelational(&RelationalPlan{CSR: CSR{Offsets: []uint32{0}}}); err == nil {
		t.Fatalf("expected error on mismatched CSR offsets length")
	}

	badTerms := []RelTerm{{A: 0, B: 2, Kind: RelDistance}}
	badCSR, _ := buildCSR(1, badTerms)
	if err := st.SetRelational(&RelationalPlan{Terms: badTerms, CSR: badCSR}); err == nil {
		t.Fatalf("expected error on out-of-range entity index")
	}

	goodTerms := []RelTerm{{A: 0, B: 1, Param1: 5, Weight: 1, AuxID: metricL2, Kind: RelDistance}}
	goodCSR, maxCap := buildCSR(1, goodTerms)
	if err := st.SetRelational(&RelationalPlan{Terms: goodTerms, CSR: goodCSR, MaxTermBufCap: maxCap}); err != nil {
		t.Fatalf("SetRelational(good): %v", err)
	}
}

func TestScoreDirectorRelational(t *testing.T) {
	t.Run("SwapOp no double count", func(t *testing.T) {
		e0 := entity.BuildTestEntity(entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 0}, W: 2, H: 2, D: 2})
		e1 := entity.BuildTestEntity(entity.TestEntity{ID: 2, Anchor: geometry.Point64{X: 10}, W: 2, H: 2, D: 2})
		e2 := entity.BuildTestEntity(entity.TestEntity{ID: 3, Anchor: geometry.Point64{X: 30}, W: 2, H: 2, D: 2})
		_, sd := setupRelational(t, []*entity.Entity{e0, e1, e2}, nil, []RelTerm{
			{A: 0, B: 1, Weight: 1, AuxID: metricL1, Kind: RelDistance},
			{A: 1, B: 2, Weight: 2, AuxID: metricL1, Kind: RelDistance},
		})

		before := sd.CalculateTotalScore()
		swap := SwapOp(sd.State, 0, 1)
		delta := sd.ApplyMove(swap)
		if after := sd.CalculateTotalScore(); delta != after.Sub(before) {
			t.Fatalf("delta=%+v != actual=%+v", delta, after.Sub(before))
		}
		sd.RevertMove(swap)
		if got := sd.CalculateTotalScore(); got != before {
			t.Fatalf("reverted=%+v != before=%+v", got, before)
		}
	})

	t.Run("static entity", func(t *testing.T) {
		s0 := entity.BuildTestEntity(entity.TestEntity{ID: 2, IsStatic: true, Anchor: geometry.Point64{X: 0}, W: 2, H: 2, D: 2})
		e0 := entity.BuildTestEntity(entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 10}, W: 2, H: 2, D: 2})
		st, sd := setupRelational(t, []*entity.Entity{s0, e0}, nil, []RelTerm{
			{A: 0, B: 1, Param1: 5, Weight: 1, AuxID: metricL1, Kind: RelDistance, IsHard: true},
		})
		if st.Entities[0].ID != 1 || st.AllEntities[1].ID != 2 {
			t.Fatalf("AllEntities ordering wrong: movable=%v all=%v", st.Entities, st.AllEntities)
		}

		before := sd.CalculateTotalScore()
		shift := ShiftOp(st, 0, -5, 0, 0)
		delta := sd.ApplyMove(shift)
		if after := sd.CalculateTotalScore(); delta != (Score{Hard: -5 * ScoreScale}) || after != (Score{}) {
			t.Fatalf("delta=%+v after=%+v", delta, after)
		}
		sd.RevertMove(shift)
		if got := sd.CalculateTotalScore(); got != before {
			t.Fatalf("reverted=%+v != before=%+v", got, before)
		}
	})

	t.Run("PlaceOp and UnplaceOp", func(t *testing.T) {
		e0 := entity.BuildTestEntity(entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 0}, W: 2, H: 2, D: 2})
		e1 := entity.BuildTestEntity(entity.TestEntity{ID: 2, Anchor: geometry.Point64{X: 10}, W: 2, H: 2, D: 2})
		e1.State.Placed = false
		st, sd := setupRelational(t, []*entity.Entity{e0, e1}, nil, []RelTerm{
			{A: 0, B: 1, Weight: 1, AuxID: metricL1, Kind: RelDistance},
			{A: 0, B: 1, Weight: 2, AuxID: 0, Kind: RelCustom, Flags: RelFlagEvalUnplaced, IsHard: true},
		}, coPlacedEval{})

		before := sd.CalculateTotalScore()
		if before != (Score{Hard: 2 * ScoreScale}) {
			t.Fatalf("initial=%+v, want Hard=20000", before)
		}

		d1 := sd.ApplyMove(PlaceOp(st, 1, Pose{X: 4, Placed: true}))
		afterPlace := sd.CalculateTotalScore()
		if d1 != afterPlace.Sub(before) || afterPlace != (Score{Soft: 4 * ScoreScale}) {
			t.Fatalf("PlaceOp delta=%+v after=%+v", d1, afterPlace)
		}

		d2 := sd.ApplyMove(UnplaceOp(st, 1))
		if afterUnplace := sd.CalculateTotalScore(); d2 != afterUnplace.Sub(afterPlace) || afterUnplace != before {
			t.Fatalf("UnplaceOp delta=%+v after=%+v", d2, afterUnplace)
		}
	})

	t.Run("CSR-only mode", func(t *testing.T) {
		e0 := entity.BuildTestEntity(entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 0}, W: 2, H: 2, D: 2})
		e1 := entity.BuildTestEntity(entity.TestEntity{ID: 2, Anchor: geometry.Point64{X: 6}, W: 2, H: 2, D: 2})
		unary := []rules.Rule{
			&rules.ContainmentRule{
				Target: rules.Selector{MatchAny: true},
				Min:    geometry.Point64{X: -10, Y: -10, Z: -10},
				Max:    geometry.Point64{X: 100, Y: 100, Z: 100},
			},
		}
		st, sd := setupRelational(t, []*entity.Entity{e0, e1}, unary, []RelTerm{
			{A: 0, B: 1, Param1: 4, Weight: 1, AuxID: metricL1, Kind: RelDistance},
		})
		if len(st.LocalSpatialRules) != 0 {
			t.Fatalf("expected 0 LocalSpatialRules, got %d", len(st.LocalSpatialRules))
		}

		before := sd.CalculateTotalScore()
		shift := ShiftOp(st, 0, 2, 0, 0)
		delta := sd.ApplyMove(shift)
		if after := sd.CalculateTotalScore(); delta != after.Sub(before) || after != (Score{}) {
			t.Fatalf("delta=%+v after=%+v", delta, after)
		}
		sd.RevertMove(shift)
		if got := sd.CalculateTotalScore(); got != before {
			t.Fatalf("reverted=%+v != before=%+v", got, before)
		}
	})

	t.Run("epoch wrap", func(t *testing.T) {
		e0 := entity.BuildTestEntity(entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 0}, W: 2, H: 2, D: 2})
		e1 := entity.BuildTestEntity(entity.TestEntity{ID: 2, Anchor: geometry.Point64{X: 8}, W: 2, H: 2, D: 2})
		_, sd := setupRelational(t, []*entity.Entity{e0, e1}, nil, []RelTerm{
			{A: 0, B: 1, Weight: 1, AuxID: metricL1, Kind: RelDistance},
		})
		sd.termEpoch = math.MaxUint32
		sd.termStamp[0] = math.MaxUint32

		before := sd.CalculateTotalScore()
		delta := sd.ApplyMove(SwapOp(sd.State, 0, 1))
		if after := sd.CalculateTotalScore(); delta != after.Sub(before) || sd.termEpoch != 1 {
			t.Fatalf("delta=%+v actual=%+v epoch=%d", delta, after.Sub(before), sd.termEpoch)
		}
	})
}
