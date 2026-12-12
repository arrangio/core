package rules

import (
	"testing"

	"github.com/arrangio/core/tags"
)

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
