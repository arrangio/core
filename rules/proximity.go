package rules

import (
	"fmt"

	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
)

// `ProximityRule` returns Euclidean distance between `BoundsCenter` points of `subject` and the closest matching neighbor, capped at `MaxDist`
type ProximityRule struct {
	Target  Selector
	To      Selector
	MaxDist int64 // define rule's search scope and fallback penalty
}

// `Validate` checks that `MaxDist` is non-negative
func (r *ProximityRule) Validate() error {
	if r.MaxDist < 0 {
		return fmt.Errorf("proximity MaxDist %d must be >= 0", r.MaxDist)
	}
	return nil
}

func (r *ProximityRule) MaxInfluenceRadius() int64 {
	return r.MaxDist
}

func (r *ProximityRule) Evaluate(subject *entity.Entity, ctx *RuleContext) float64 {
	if r.MaxDist <= 0 || !r.Target.Matches(subject) {
		return 0.0
	}

	sMin, sMax := subject.WorldBounds()
	center := geometry.BoundsCenter(sMin, sMax)

	searchMin := geometry.Point64{
		X: center.X - r.MaxDist,
		Y: center.Y - r.MaxDist,
		Z: center.Z - r.MaxDist,
	}
	searchMax := geometry.Point64{
		X: center.X + r.MaxDist,
		Y: center.Y + r.MaxDist,
		Z: center.Z + r.MaxDist,
	}
	neighbors := ctx.EntityGrid.QueryBuf(searchMin, searchMax, ctx.EntityQCtx)

	minDist := float64(r.MaxDist)
	for _, neighbor := range neighbors {
		if subject.ID == neighbor.ID || !r.To.Matches(neighbor) {
			continue
		}

		nMin, nMax := neighbor.WorldBounds()
		nCenter := geometry.BoundsCenter(nMin, nMax)
		d := (geometry.L2Metric{}).Distance(center, nCenter)
		if d < minDist {
			minDist = d
		}
	}

	return minDist
}
