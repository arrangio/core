package rules

import (
	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
)

// `PairEvaluator` computes a non-negative violation for an ordered entity pair `(a, b)`
type PairEvaluator interface {
	EvaluatePair(a, b *entity.Entity) float64
}

// `DistanceBounds` defines safe lower and upper distance thresholds
type DistanceBounds struct {
	MinDist, MaxDist float64
	HasMax           bool
}

// `AttractBounds` creates bounds with zero target distance `[0, 0]`
func AttractBounds() DistanceBounds { return DistanceBounds{HasMax: true} }

// `MinBounds` creates bounds with only a lower threshold `min`
func MinBounds(min float64) DistanceBounds { return DistanceBounds{MinDist: min} }

// `MaxBounds` creates bounds with only an upper threshold `max`
func MaxBounds(max float64) DistanceBounds { return DistanceBounds{MaxDist: max, HasMax: true} }

// `BandBounds` creates bounds requiring distance inside `[min, max]`
func BandBounds(min, max float64) DistanceBounds {
	return DistanceBounds{MinDist: min, MaxDist: max, HasMax: true}
}

// `DistanceRule` constrains distance between entities matched by `From` and `To`
type DistanceRule struct {
	From, To Selector
	Bounds   DistanceBounds
	Metric   geometry.Metric // `nil` defaults to `L2Metric`
	IsHard   bool
	Weight   float64
}

// `PairRule` evaluates a custom `PairEvaluator` between entities matched by `From` and `To`
type PairRule struct {
	From, To     Selector
	Eval         PairEvaluator
	Ordered      bool // `true` keeps `(a, b)` and `(b, a)` distinct for directed rules
	EvalUnplaced bool
	IsHard       bool
	Weight       float64
}
