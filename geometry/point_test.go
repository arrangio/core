package geometry

import (
	"math"
	"testing"
)

func TestBoundsCenterTranslationInvariance(t *testing.T) {
	baseMin := Point64{X: 0, Y: 0, Z: 0}
	baseMax := Point64{X: 3, Y: 4, Z: 5}
	baseCenter := BoundsCenter(baseMin, baseMax)
	if baseCenter != (Point64{X: 1, Y: 2, Z: 2}) {
		t.Fatalf("base center = %v, want {1 2 2}", baseCenter)
	}

	shifts := []Point64{
		{X: -2, Y: -3, Z: -1},
		{X: -100, Y: 50, Z: -7},
		{X: math.MaxInt64 - 10, Y: math.MinInt64 + 10, Z: 0},
	}

	for _, s := range shifts {
		shiftedMin := Point64{X: baseMin.X + s.X, Y: baseMin.Y + s.Y, Z: baseMin.Z + s.Z}
		shiftedMax := Point64{X: baseMax.X + s.X, Y: baseMax.Y + s.Y, Z: baseMax.Z + s.Z}
		got := BoundsCenter(shiftedMin, shiftedMax)
		want := Point64{X: baseCenter.X + s.X, Y: baseCenter.Y + s.Y, Z: baseCenter.Z + s.Z}
		if got != want {
			t.Errorf("shift %v: BoundsCenter() = %v, want %v", s, got, want)
		}
	}
}
