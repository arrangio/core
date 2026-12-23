package rules

import (
	"fmt"

	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
)

// check for padding from objects with matching `Obstacle` Selector
type ClearanceRule struct {
	Target   Selector
	Obstacle Selector // distance from
	Padding  geometry.Point64
}

// `Validate` checks that all `Padding` components are non-negative
func (r *ClearanceRule) Validate() error {
	if r.Padding.X < 0 || r.Padding.Y < 0 || r.Padding.Z < 0 {
		return fmt.Errorf("clearance Padding %v must be >= [0, 0, 0]", r.Padding)
	}
	return nil
}

func (r *ClearanceRule) MaxInfluenceRadius() int64 {
	maxPadding := r.Padding.X
	if r.Padding.Y > maxPadding {
		maxPadding = r.Padding.Y
	}
	if r.Padding.Z > maxPadding {
		maxPadding = r.Padding.Z
	}
	return maxPadding
}

func (r *ClearanceRule) Evaluate(subject *entity.Entity, ctx *RuleContext) float64 {
	if !r.Target.Matches(subject) {
		return 0.0
	}

	subMin, subMax := subject.WorldBounds()

	clearanceMin := geometry.Point64{
		X: subMin.X - r.Padding.X,
		Y: subMin.Y - r.Padding.Y,
		Z: subMin.Z - r.Padding.Z,
	}

	clearanceMax := geometry.Point64{
		X: subMax.X + r.Padding.X,
		Y: subMax.Y + r.Padding.Y,
		Z: subMax.Z + r.Padding.Z,
	}

	neighbors := ctx.EntityGrid.QueryBuf(clearanceMin, clearanceMax, ctx.EntityQCtx)

	var violation float64

	for _, neighbor := range neighbors {
		if neighbor.ID == subject.ID || !r.Obstacle.Matches(neighbor) {
			continue
		}

		nMin, nMax := neighbor.WorldBounds()

		penX := CalculateAxisOverlap(clearanceMin.X, clearanceMax.X, nMin.X, nMax.X)
		penY := CalculateAxisOverlap(clearanceMin.Y, clearanceMax.Y, nMin.Y, nMax.Y)
		penZ := CalculateAxisOverlap(clearanceMin.Z, clearanceMax.Z, nMin.Z, nMax.Z)

		// overlap in 3D occurs is if only all three axes overlap
		if penX > 0 && penY > 0 && penZ > 0 {
			minPen := min(penX, penY, penZ)
			violation += float64(minPen)
		}
	}

	return violation
}

func (r *ClearanceRule) ComputeForce(subject *entity.Entity, forceCtx *ForceContext) ForceAccum {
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
	subMin.X -= r.Padding.X
	subMin.Y -= r.Padding.Y
	subMin.Z -= r.Padding.Z
	subMax.X += r.Padding.X
	subMax.Y += r.Padding.Y
	subMax.Z += r.Padding.Z

	for i, neighbor := range forceCtx.Neighbors {
		if subject.ID == neighbor.ID || !r.Obstacle.Matches(neighbor) {
			continue
		}
		var nMin, nMax geometry.Point64
		if forceCtx != nil && i < len(forceCtx.NeighborMin) {
			nMin, nMax = forceCtx.NeighborMin[i], forceCtx.NeighborMax[i]
		} else {
			nMin, nMax = neighbor.WorldBounds()
		}
		twoSided := neighbor.Def == nil || !neighbor.Def.IsStatic
		dx, dy, dz := CalculateRepulsion(subMin, subMax, nMin, nMax, subject.GetID(), neighbor.GetID(), twoSided)
		accum.DX += dx
		accum.DY += dy
		accum.DZ += dz
		accum.Penalty += AbsI64(dx) + AbsI64(dy) + AbsI64(dz)
	}
	return accum
}
