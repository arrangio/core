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

	// dot product of `worldFacing` and `TargetVector` vectors
	dot := float64(worldFacing.X*r.TargetVector.X +
		worldFacing.Y*r.TargetVector.Y +
		worldFacing.Z*r.TargetVector.Z)

	// lengths of `worldFacing` and `TargetVector` vectors
	lenFacing := math.Sqrt(float64(worldFacing.X*worldFacing.X + worldFacing.Y*worldFacing.Y + worldFacing.Z*worldFacing.Z))
	lenTarget := math.Sqrt(float64(r.TargetVector.X*r.TargetVector.X + r.TargetVector.Y*r.TargetVector.Y + r.TargetVector.Z*r.TargetVector.Z))

	if lenFacing == 0 || lenTarget == 0 {
		return 1.0
	}

	// angle between vectors `worldFacing` and `TargetSelector`
	cosTheta := dot / (lenFacing * lenTarget)

	if math.IsNaN(cosTheta) {
		return 0.0
	}

	// protection from float64 inaccuracy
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
