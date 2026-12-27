package rules

import (
	"math"
	"testing"

	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
	"github.com/arrangio/core/tags"
)

type stubPairEval struct{}

func (stubPairEval) EvaluatePair(_, _ *entity.Entity) float64 { return 0 }

func TestSelectorByIDAndIsDirectID(t *testing.T) {
	byID := ByID(42)
	if byID.TargetID != 42 || byID.MatchAny || byID.Mask.HasTags() {
		t.Fatalf("ByID(42) = %+v", byID)
	}
	if !byID.IsDirectID() {
		t.Errorf("ByID(42).IsDirectID() = false, want true")
	}

	cases := []struct {
		name string
		sel  Selector
		want bool
	}{
		{name: "empty", sel: Selector{}, want: false},
		{name: "MatchAny", sel: Selector{MatchAny: true, TargetID: 42}, want: false},
		{name: "TargetID with tags", sel: Selector{TargetID: 42, Mask: tags.NewMask().With(1)}, want: false},
		{name: "tags only", sel: Selector{Mask: tags.NewMask().With(1)}, want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.sel.IsDirectID(); got != tc.want {
				t.Errorf("IsDirectID() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestDistanceBoundsConstructors(t *testing.T) {
	if got := AttractBounds(); got != (DistanceBounds{MinDist: 0, MaxDist: 0, HasMax: true}) {
		t.Errorf("AttractBounds() = %+v", got)
	}
	if got := MinBounds(5); got != (DistanceBounds{MinDist: 5, HasMax: false}) {
		t.Errorf("MinBounds(5) = %+v", got)
	}
	if got := MaxBounds(12); got != (DistanceBounds{MinDist: 0, MaxDist: 12, HasMax: true}) {
		t.Errorf("MaxBounds(12) = %+v", got)
	}
	if got := BandBounds(3, 9); got != (DistanceBounds{MinDist: 3, MaxDist: 9, HasMax: true}) {
		t.Errorf("BandBounds(3, 9) = %+v", got)
	}
}

func TestRelationalValidateMatchesCompiler(t *testing.T) {
	badDist := []DistanceRule{
		{Bounds: MinBounds(-1)},
		{Bounds: MinBounds(math.NaN())},
		{Bounds: MinBounds(math.Inf(1))},
		{Bounds: DistanceBounds{MaxDist: math.NaN(), HasMax: false}},
		{Bounds: DistanceBounds{MaxDist: math.Inf(1), HasMax: false}},
		{Bounds: MaxBounds(-1)},
		{Bounds: BandBounds(5, 2)},
		{Bounds: MaxBounds(5), Weight: -1},
		{Bounds: MaxBounds(5), Weight: math.NaN()},
		{Bounds: MaxBounds(5), Weight: math.Inf(1)},
	}
	for i, dr := range badDist {
		if err := dr.Validate(); err == nil {
			t.Errorf("DistanceRule[%d] %+v: expected Validate error", i, dr)
		}
	}
	if err := (DistanceRule{Bounds: BandBounds(1, 5), Metric: geometry.L1Metric{}, Weight: 0}).Validate(); err != nil {
		t.Fatalf("valid DistanceRule with Weight 0 failed: %v", err)
	}

	badPair := []PairRule{
		{Eval: nil},
		{Eval: stubPairEval{}, Weight: -1},
		{Eval: stubPairEval{}, Weight: math.NaN()},
		{Eval: stubPairEval{}, Weight: math.Inf(1)},
	}
	for i, pr := range badPair {
		if err := pr.Validate(); err == nil {
			t.Errorf("PairRule[%d] %+v: expected Validate error", i, pr)
		}
	}
	if err := (PairRule{Eval: stubPairEval{}, Weight: 2}).Validate(); err != nil {
		t.Fatalf("valid PairRule failed: %v", err)
	}
}
