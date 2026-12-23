package rules

import (
	"fmt"
	"math"

	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
)

// calculate attraction/distance scores to the closest object matching `Selector`
// scaled from 0.0 to 1.0

type ProximityRule struct {
	Target         Selector
	To             Selector
	MaxDist        int64 // define rule's search scope and normalization factor
	RequireClosest bool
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
	anchor := subject.State.Anchor

	searchMin := geometry.Point64{
		X: anchor.X - r.MaxDist,
		Y: anchor.Y - r.MaxDist,
		Z: anchor.Z - r.MaxDist,
	}
	searchMax := geometry.Point64{
		X: anchor.X + r.MaxDist,
		Y: anchor.Y + r.MaxDist,
		Z: anchor.Z + r.MaxDist,
	}

	neighbors := ctx.EntityGrid.QueryBuf(searchMin, searchMax, ctx.EntityQCtx)

	maxDistF := float64(r.MaxDist)
	minDist := maxDistF
	found := false

	for _, neighbor := range neighbors {
		if subject.ID == neighbor.ID || !r.To.Matches(neighbor) {
			continue
		}

		nAnchor := neighbor.State.Anchor
		dx := float64(anchor.X - nAnchor.X)
		dy := float64(anchor.Y - nAnchor.Y)
		dz := float64(anchor.Z - nAnchor.Z)

		d := math.Sqrt(dx*dx + dy*dy + dz*dz)
		if d < minDist {
			minDist = d
			found = true
		}
	}

	if !found {
		return maxDistF
	}

	return minDist
}

func (r *ProximityRule) ComputeForce(subject *entity.Entity, forceCtx *ForceContext) ForceAccum {
	var accum ForceAccum
	if !r.Target.Matches(subject) || r.MaxDist <= 0 {
		return accum
	}
	anchor := subject.State.Anchor
	minDistSq := math.Inf(1)
	var bestNeighbor *entity.Entity

	for _, neighbor := range forceCtx.Neighbors {
		if subject.ID == neighbor.ID || !r.To.Matches(neighbor) {
			continue
		}
		nAnchor := neighbor.State.Anchor
		dx := float64(anchor.X - nAnchor.X)
		dy := float64(anchor.Y - nAnchor.Y)
		dz := float64(anchor.Z - nAnchor.Z)
		distSq := dx*dx + dy*dy + dz*dz
		if distSq < minDistSq {
			minDistSq = distSq
			bestNeighbor = neighbor
		}
	}

	if bestNeighbor == nil {
		accum.Penalty = r.MaxDist
		return accum
	}

	nAnchor := bestNeighbor.State.Anchor
	accum.DX = nAnchor.X - anchor.X
	accum.DY = nAnchor.Y - anchor.Y
	accum.DZ = nAnchor.Z - anchor.Z
	dist := int64(math.Round(math.Sqrt(minDistSq)))
	if dist > r.MaxDist {
		accum.Penalty = r.MaxDist
	} else {
		accum.Penalty = dist
	}

	return accum
}
