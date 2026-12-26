package rules

import (
	"github.com/arrangio/core/collision"
	"github.com/arrangio/core/entity"
)

// ZoneExclusionRule prevents objects matching `Target` from entering zones matching `Zone`.
// Returns 0.0 if satisfied, or the sum of overlap depths with colliding zones.
type ZoneExclusionRule struct {
	Target Selector
	Zone   Selector
}

func (r *ZoneExclusionRule) IsUnary() bool { return true }

func (r *ZoneExclusionRule) Evaluate(subject *entity.Entity, ctx *RuleContext) float64 {
	if !r.Target.Matches(subject) {
		return 0.0
	}
	// foolproof -- if no zone grid defined, return 0.0 instead of panicking
	if ctx.ZoneGrid == nil {
		return 0.0
	}

	sMin, sMax := subject.WorldBounds()

	zones := ctx.ZoneGrid.QueryBuf(sMin, sMax, ctx.ZoneQCtx)
	subFp := subject.AsFootprint()
	var violation float64

	for _, z := range zones {
		if !r.Zone.MatchesZone(z) {
			continue
		}
		if collision.CheckCollision(&subFp, &z.Footprint) {
			zMin, zMax := z.WorldBounds()
			depth := CalculateOverlapDepth(sMin, sMax, zMin, zMax)
			violation += max(1.0, float64(depth))
		}
	}
	return violation
}
