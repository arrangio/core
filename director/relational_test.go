package director

import (
	"math"
	"slices"
	"testing"
	"unsafe"

	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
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
		CustomEvals:   []PairEvaluator{coPlacedEval{}},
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
