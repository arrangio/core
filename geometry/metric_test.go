package geometry

import (
	"math"
	"testing"
)

func TestMetricsBasicAndSymmetry(t *testing.T) {
	a := Point64{X: 0, Y: 0, Z: 0}
	b := Point64{X: 3, Y: 4, Z: 0}

	tests := []struct {
		name   string
		metric Metric
		want   float64
	}{
		{name: "L1", metric: L1Metric{}, want: 7},
		{name: "L2", metric: L2Metric{}, want: 5},
		{name: "LInf", metric: LInfMetric{}, want: 4},
	}

	for _, tc := range tests {
		if got := tc.metric.Distance(a, b); got != tc.want {
			t.Errorf("%s(%v, %v) = %v, want %v", tc.name, a, b, got, tc.want)
		}
		if got := tc.metric.Distance(b, a); got != tc.want {
			t.Errorf("%s(%v, %v) symmetry = %v, want %v", tc.name, b, a, got, tc.want)
		}
		if got := tc.metric.Distance(b, b); got != 0 {
			t.Errorf("%s(%v, %v) self = %v, want 0", tc.name, b, b, got)
		}
	}
}

func TestMetricsInt64NoOverflow(t *testing.T) {
	a := Point64{X: math.MaxInt64, Y: math.MinInt64, Z: 0}
	b := Point64{X: -10, Y: 10, Z: 0}

	dx := uint64(math.MaxInt64) + 10
	dy := uint64(math.MaxInt64) + 1 + 10

	if got := (L1Metric{}).Distance(a, b); got != float64(dx)+float64(dy) {
		t.Errorf("L1 overflow check = %v, want %v", got, float64(dx)+float64(dy))
	}
	if got := (LInfMetric{}).Distance(a, b); got != float64(dy) {
		t.Errorf("LInf overflow check = %v, want %v", got, float64(dy))
	}
	if got := (L2Metric{}).Distance(a, b); math.IsNaN(got) || math.IsInf(got, 0) || got <= 0 {
		t.Errorf("L2 overflow check produced invalid value %v", got)
	}
}

func TestLInfMetricDominantAxes(t *testing.T) {
	origin := Point64{}
	cases := []struct {
		pt   Point64
		want float64
	}{
		{Point64{X: 9, Y: 2, Z: 3}, 9},
		{Point64{X: 2, Y: 8, Z: 3}, 8},
		{Point64{X: 2, Y: 3, Z: 7}, 7},
	}
	for _, tc := range cases {
		if got := (LInfMetric{}).Distance(origin, tc.pt); got != tc.want {
			t.Errorf("LInf(%v) = %v, want %v", tc.pt, got, tc.want)
		}
	}
}
