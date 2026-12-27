package rules

import (
	"fmt"
	"math"

	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
)

type OrientationRule struct {
	Target       Selector
	Marker       string
	TargetVector geometry.Point64
}

// `Validate` checks that `Marker` is non-empty and `TargetVector` is non-zero
func (r *OrientationRule) Validate() error {
	if r.Marker == "" {
		return fmt.Errorf("orientation Marker cannot be empty")
	}
	if r.TargetVector == (geometry.Point64{}) {
		return fmt.Errorf("orientation TargetVector cannot be zero")
	}
	return nil
}

func (r *OrientationRule) IsUnary() bool { return true }

func (r *OrientationRule) scoreFacing(worldFacing geometry.Point64) float64 {
	// we can calculate an angle between two vectors by using dot product:
	// dot_product = |a| * |b| * cos_theta
	// cos_theta = dot_product / (|a| * |b|)

	// convert components to `float64` before squaring or multiplying to avoid `int64` overflow
	fx, fy, fz := float64(worldFacing.X), float64(worldFacing.Y), float64(worldFacing.Z)
	tx, ty, tz := float64(r.TargetVector.X), float64(r.TargetVector.Y), float64(r.TargetVector.Z)

	lenFacing := math.Sqrt(fx*fx + fy*fy + fz*fz)
	lenTarget := math.Sqrt(tx*tx + ty*ty + tz*tz)
	if lenFacing == 0 || lenTarget == 0 {
		return 1.0
	}

	// angle between vectors `worldFacing` and `TargetSelector`
	cosTheta := (fx*tx + fy*ty + fz*tz) / (lenFacing * lenTarget)
	if math.IsNaN(cosTheta) {
		return 0.0
	}

	// clamp to `[-1, 1]` against floating-point rounding
	if cosTheta > 1.0 {
		cosTheta = 1.0
	} else if cosTheta < -1.0 {
		cosTheta = -1.0
	}

	// cos(0°)   = 1.0  -> Score = 1.0 (perfect)
	// cos(90°)  = 0.0  -> Score = 0.5 (perpendicularly)
	// cos(180°) = -1.0 -> Score = 0.0 (looks at the opposite direction)
	return (cosTheta + 1.0) / 2.0
}

func (r *OrientationRule) Evaluate(e *entity.Entity, ctx *RuleContext) float64 {
	if !r.Target.Matches(e) {
		return 0.0
	}

	worldFacing, ok := e.WorldFacing(r.Marker)

	// object has no facing with such Marker
	if !ok {
		return 0.0
	}

	return 1.0 - r.scoreFacing(worldFacing)
}
