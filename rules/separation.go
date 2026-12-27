package rules

import (
	"fmt"

	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
)

// keep objects with `Target` Selector at least further
// than `MinDistance` from objects with `Obstacle` Selector
type SeparationRule struct {
	Target      Selector
	Obstacle    Selector
	MinDistance int64
}

// `Validate` checks that `MinDistance` is non-negative
func (r *SeparationRule) Validate() error {
	if r.MinDistance < 0 {
		return fmt.Errorf("separation MinDistance %d must be >= 0", r.MinDistance)
	}
	return nil
}

func (r *SeparationRule) MaxInfluenceRadius() int64 {
	return r.MinDistance
}

func (r *SeparationRule) Evaluate(e *entity.Entity, ctx *RuleContext) float64 {
	if r.MinDistance <= 0 || !r.Target.Matches(e) {
		return 0.0
	}

	var violation float64

	sMin, sMax := e.WorldBounds()

	searchMin := geometry.Point64{
		X: sMin.X - r.MinDistance,
		Y: sMin.Y - r.MinDistance,
		Z: sMin.Z - r.MinDistance,
	}
	searchMax := geometry.Point64{
		X: sMax.X + r.MinDistance,
		Y: sMax.Y + r.MinDistance,
		Z: sMax.Z + r.MinDistance,
	}

	neighbors := ctx.EntityGrid.QueryBuf(searchMin, searchMax, ctx.EntityQCtx)

	// iterate through all objects in `searchMin` to `searchMax` range
	for _, neighbor := range neighbors {
		if neighbor.ID == e.ID || !r.Obstacle.Matches(neighbor) {
			continue
		}

		nMin, nMax := neighbor.WorldBounds()

		distX := dist(sMin.X, sMax.X, nMin.X, nMax.X)
		distY := dist(sMin.Y, sMax.Y, nMin.Y, nMax.Y)
		distZ := dist(sMin.Z, sMax.Z, nMin.Z, nMax.Z)

		// find the largest gap along all axes
		maxDist := max(distX, max(distY, distZ))

		if maxDist < r.MinDistance {
			violation += float64(r.MinDistance - maxDist)
		}
	}
	return violation
}

// `dist` calculates the length of a gap between two segments
func dist(minA, maxA, minB, maxB int64) int64 {
	if maxA <= minB {
		return minB - maxA
	}
	if maxB <= minA {
		return minA - maxB
	}

	// segments overlap
	return 0
}
