package rules

import (
	"github.com/arrangio/core/collision"
	"github.com/arrangio/core/entity"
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
