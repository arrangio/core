package rules

import (
	"github.com/arrangio/core/collision"
	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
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

func (r *ZoneExclusionRule) ComputeForce(subject *entity.Entity, forceCtx *ForceContext) ForceAccum {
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
	for _, z := range forceCtx.Zones {
		if !r.Zone.MatchesZone(z) || !collision.CheckCollision(&subFp, &z.Footprint) {
			continue
		}

		zMin, zMax := z.WorldBounds()
		dx, dy, dz := CalculateRepulsion(subMin, subMax, zMin, zMax, subject.GetID(), z.GetID(), false)
		accum.DX += dx
		accum.DY += dy
		accum.DZ += dz
		accum.Penalty += AbsI64(dx) + AbsI64(dy) + AbsI64(dz)
	}
	return accum
}
