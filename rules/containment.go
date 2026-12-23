package rules

import (
	"fmt"

	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
)

// keep objects with matching `Selector` in cube from `Min` to `Max`
type ContainmentRule struct {
	Target Selector
	Min    geometry.Point64
	Max    geometry.Point64
}

// `Validate` checks that `Min` does not exceed `Max` on any axis
func (r *ContainmentRule) Validate() error {
	if r.Min.X > r.Max.X || r.Min.Y > r.Max.Y || r.Min.Z > r.Max.Z {
		return fmt.Errorf("containment bounds [%v, %v] are invalid", r.Min, r.Max)
	}
	return nil
}

func (r *ContainmentRule) IsUnary() bool { return true }

func (r *ContainmentRule) Evaluate(subject *entity.Entity, ctx *RuleContext) float64 {
	if !r.Target.Matches(subject) {
		return 0.0
	}

	subMin, subMax := subject.WorldBounds()

	// `diff` stores a value that shows how far from the cube's bounds min and max points of the subject are
	var diff int64

	if subMin.X < r.Min.X {
		diff += (r.Min.X - subMin.X)
	}
	if subMax.X > r.Max.X {
		diff += (subMax.X - r.Max.X)
	}

	if subMin.Y < r.Min.Y {
		diff += (r.Min.Y - subMin.Y)
	}
	if subMax.Y > r.Max.Y {
		diff += (subMax.Y - r.Max.Y)
	}

	if subMin.Z < r.Min.Z {
		diff += (r.Min.Z - subMin.Z)
	}
	if subMax.Z > r.Max.Z {
		diff += (subMax.Z - r.Max.Z)
	}

	if diff <= 0 {
		return 0.0
	}

	return float64(diff)
}

func (r *ContainmentRule) ComputeForce(subject *entity.Entity, forceCtx *ForceContext) ForceAccum {
	var accum ForceAccum
	if !r.Target.Matches(subject) {
		return accum
	}

	var subMin, subMax geometry.Point64
	if forceCtx != nil && forceCtx.HasBounds {
		subMin, subMax = forceCtx.SubjectMin, forceCtx.SubjectMax
	} else {
		subMin, subMax = subject.WorldBounds()
	}

	var penX, penY, penZ int64

	if subMin.X < r.Min.X {
		push := r.Min.X - subMin.X
		accum.DX += push
		penX += push
	}
	if subMax.X > r.Max.X {
		push := subMax.X - r.Max.X
		accum.DX -= push
		penX += push
	}

	if subMin.Y < r.Min.Y {
		push := r.Min.Y - subMin.Y
		accum.DY += push
		penY += push
	}
	if subMax.Y > r.Max.Y {
		push := subMax.Y - r.Max.Y
		accum.DY -= push
		penY += push
	}

	if subMin.Z < r.Min.Z {
		push := r.Min.Z - subMin.Z
		accum.DZ += push
		penZ += push
	}
	if subMax.Z > r.Max.Z {
		push := subMax.Z - r.Max.Z
		accum.DZ -= push
		penZ += push
	}

	accum.Penalty = penX + penY + penZ
	return accum
}
