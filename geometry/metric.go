package geometry

import "math"

// `Metric` measures distance between two world points
type Metric interface {
	Distance(a, b Point64) float64
}

// `L1Metric` computes Manhattan distance between two points
type L1Metric struct{}

// `L2Metric` computes Euclidean distance between two points
type L2Metric struct{}

// `LInfMetric` computes Chebyshev distance between two points
type LInfMetric struct{}

// `AbsDiff` returns `|a - b|` as `uint64` without signed overflow
func AbsDiff(a, b int64) uint64 {
	if a >= b {
		return uint64(a - b) // #nosec G115 -- two's-complement diff is exact as uint64
	}
	return uint64(b - a) // #nosec G115 -- two's-complement diff is exact as uint64
}

// `Distance` returns `|a.X-b.X| + |a.Y-b.Y| + |a.Z-b.Z|`
func (L1Metric) Distance(a, b Point64) float64 {
	dx := float64(AbsDiff(a.X, b.X))
	dy := float64(AbsDiff(a.Y, b.Y))
	dz := float64(AbsDiff(a.Z, b.Z))
	return dx + dy + dz
}

// `Distance` returns Euclidean distance between `a` and `b`
func (L2Metric) Distance(a, b Point64) float64 {
	dx := float64(AbsDiff(a.X, b.X))
	dy := float64(AbsDiff(a.Y, b.Y))
	dz := float64(AbsDiff(a.Z, b.Z))
	return math.Sqrt(dx*dx + dy*dy + dz*dz)
}

// `Distance` returns `max(|a.X-b.X|, |a.Y-b.Y|, |a.Z-b.Z|)`
func (LInfMetric) Distance(a, b Point64) float64 {
	dx := AbsDiff(a.X, b.X)
	dy := AbsDiff(a.Y, b.Y)
	dz := AbsDiff(a.Z, b.Z)
	m := dx
	if dy > m {
		m = dy
	}
	if dz > m {
		m = dz
	}
	return float64(m)
}
