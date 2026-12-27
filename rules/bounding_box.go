package rules

import (
	"fmt"
	"math"

	"github.com/arrangio/core/geometry"
)

// `BBoxAxisMask` selects which axes contribute to a `BoundingBoxRule`
type BBoxAxisMask uint8

// axis bits for `BoundingBoxRule.Axes`
const (
	BBoxAxisX   BBoxAxisMask = 1 << 0
	BBoxAxisY   BBoxAxisMask = 1 << 1
	BBoxAxisZ   BBoxAxisMask = 1 << 2
	BBoxAxesXY               = BBoxAxisX | BBoxAxisY
	BBoxAxesXYZ              = BBoxAxisX | BBoxAxisY | BBoxAxisZ
)

// `BBoxMode` picks how axis sizes (`max - min`) turn into one number
type BBoxMode uint8

const (
	BBoxSumSpans BBoxMode = iota
	BBoxMaxSpan
	BBoxAreaXY
	BBoxVolume
)

// `BBoxEvaluator` computes a custom value from the current box `[minPt, maxPt)`
type BBoxEvaluator interface {
	EvaluateBox(minPt, maxPt geometry.Point64) float64
}

// `BoundingBoxRule` puts a box around all placed entities matched by `Target`
// it shrinks that box as much as possible, or penalizes it when it grows past `MaxLimit`
type BoundingBoxRule struct {
	Target      Selector
	Axes        BBoxAxisMask // bitmask of `BBoxAxisX`, `BBoxAxisY`, `BBoxAxisZ`; defaults to `BBoxAxesXYZ` when 0
	Mode        BBoxMode     // defaults to `BBoxSumSpans` when `Eval` is nil
	Eval        BBoxEvaluator
	MaxLimit    float64
	HasMaxLimit bool
	IsHard      bool
	Weight      float64 // defaults to 1.0 when 0
}

// `Validate` checks `Axes`, `Mode`, `MaxLimit`, and `Weight`
func (r BoundingBoxRule) Validate() error {
	if r.Axes&^BBoxAxesXYZ != 0 {
		return fmt.Errorf("bounding box Axes 0x%x has invalid bits", r.Axes)
	}
	if r.Mode > BBoxVolume {
		return fmt.Errorf("invalid bounding box mode %d", r.Mode)
	}
	if r.HasMaxLimit && (math.IsNaN(r.MaxLimit) || math.IsInf(r.MaxLimit, 0) || r.MaxLimit < 0) {
		return fmt.Errorf("bounding box MaxLimit %v must be finite and >= 0", r.MaxLimit)
	}
	if math.IsNaN(r.Weight) || math.IsInf(r.Weight, 0) || r.Weight < 0 {
		return fmt.Errorf("bounding box Weight %v must be finite and >= 0", r.Weight)
	}
	return nil
}

// `EffectiveWeight` returns `Weight` or `1.0` when `Weight` is zero
func (r BoundingBoxRule) EffectiveWeight() float64 {
	if r.Weight == 0 {
		return 1.0
	}
	return r.Weight
}

// `NormalizedAxes` returns the active axis bitmask with defaults applied for `0`, `BBoxAreaXY`, and `BBoxVolume`
func (r BoundingBoxRule) NormalizedAxes() BBoxAxisMask {
	axes := r.Axes & BBoxAxesXYZ
	if r.Eval == nil {
		switch r.Mode {
		case BBoxAreaXY:
			return BBoxAxesXY
		case BBoxVolume:
			return BBoxAxesXYZ
		}
	}
	if axes == 0 {
		return BBoxAxesXYZ
	}
	return axes
}

// `EvaluateBox` computes the raw box violation for `[minPt, maxPt)`
func (r BoundingBoxRule) EvaluateBox(minPt, maxPt geometry.Point64) float64 {
	var metric float64
	if r.Eval != nil {
		metric = r.Eval.EvaluateBox(minPt, maxPt)
	} else {
		axes := r.NormalizedAxes()
		var spans [3]int64
		if (axes&BBoxAxisX) != 0 && maxPt.X > minPt.X {
			spans[0] = maxPt.X - minPt.X
		}
		if (axes&BBoxAxisY) != 0 && maxPt.Y > minPt.Y {
			spans[1] = maxPt.Y - minPt.Y
		}
		if (axes&BBoxAxisZ) != 0 && maxPt.Z > minPt.Z {
			spans[2] = maxPt.Z - minPt.Z
		}

		switch r.Mode {
		case BBoxSumSpans:
			metric = float64(spans[0]) + float64(spans[1]) + float64(spans[2])
		case BBoxMaxSpan:
			maxSpan := int64(0)
			for a := 0; a < 3; a++ {
				if (axes&(1<<a)) != 0 && spans[a] > maxSpan {
					maxSpan = spans[a]
				}
			}
			metric = float64(maxSpan)
		case BBoxAreaXY:
			metric = float64(spans[0]) * float64(spans[1])
		case BBoxVolume:
			metric = float64(spans[0]) * float64(spans[1]) * float64(spans[2])
		}
	}

	violation := metric
	if r.HasMaxLimit {
		violation = metric - r.MaxLimit
	}
	if violation <= 0 || math.IsNaN(violation) {
		return 0
	}
	return violation
}
