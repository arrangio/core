package rules

import (
	"github.com/arrangio/core/collision"
	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
)

type NoCollisionRule struct {
	Target   Selector
	Obstacle Selector
}

// check if object overlaps with objects nearby having `Obstacle` Selector
func (r *NoCollisionRule) Evaluate(subject *entity.Entity, ctx *RuleContext) float64 {
	if !r.Target.Matches(subject) {
		return 0.0
	}

	minBounds, maxBounds := subject.WorldBounds()

	neighbors := ctx.EntityGrid.QueryBuf(minBounds, maxBounds, ctx.EntityQCtx)

	subFp := subject.AsFootprint()
	var violation float64

	for _, neighbor := range neighbors {
		if subject.ID == neighbor.ID {
			continue
		}

		if !r.Obstacle.Matches(neighbor) {
			continue
		}

		nFp := neighbor.AsFootprint()
		if collision.CheckCollision(&subFp, &nFp) {
			nMin, nMax := neighbor.WorldBounds()
			depth := CalculateOverlapDepth(minBounds, maxBounds, nMin, nMax)
			violation += max(1.0, float64(depth))
		}
	}

	return violation
}

func (r *NoCollisionRule) ComputeForce(subject *entity.Entity, forceCtx *ForceContext) ForceAccum {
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
	subFp := subject.AsFootprint()
	_, subIsBox := subFp.Shape.(geometry.Box)
	if !subIsBox {
		_, subIsBox = subFp.Shape.(*geometry.Box)
	}
	for i, neighbor := range forceCtx.Neighbors {
		if subject.ID == neighbor.ID || !r.Obstacle.Matches(neighbor) {
			continue
		}
		if !subIsBox {
			nFp := neighbor.AsFootprint()
			if !collision.CheckCollision(&subFp, &nFp) {
				continue
			}
		} else {
			nFp := neighbor.AsFootprint()
			_, nIsBox := nFp.Shape.(geometry.Box)
			if !nIsBox {
				_, nIsBox = nFp.Shape.(*geometry.Box)
			}
			if !nIsBox && !collision.CheckCollision(&subFp, &nFp) {
				continue
			}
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
