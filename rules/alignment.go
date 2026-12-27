package rules

import (
	"fmt"
	"math"

	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
)

// `AlignmentRule` penalizes misalignment along `Axis` with the closest matching neighbor center inside `Radius`
type AlignmentRule struct {
	Target Selector
	Axis   Axis
	Radius int64 // define search radius for this rule
}

// `Validate` checks that `Axis` is valid and `Radius` is non-negative
func (r *AlignmentRule) Validate() error {
	if r.Axis > AxisZ {
		return fmt.Errorf("alignment Axis %d is invalid", r.Axis)
	}
	if r.Radius < 0 {
		return fmt.Errorf("alignment Radius %d must be >= 0", r.Radius)
	}
	return nil
}

func (r *AlignmentRule) MaxInfluenceRadius() int64 {
	return r.Radius
}

func (r *AlignmentRule) Evaluate(subject *entity.Entity, ctx *RuleContext) float64 {
	if r.Radius <= 0 || r.Axis > AxisZ || !r.Target.Matches(subject) {
		return 0.0
	}

	sMin, sMax := subject.WorldBounds()
	center := geometry.BoundsCenter(sMin, sMax)

	var sVal int64
	switch r.Axis {
	case AxisX:
		sVal = center.X
	case AxisY:
		sVal = center.Y
	case AxisZ:
		sVal = center.Z
	}

	searchMin := geometry.Point64{
		X: center.X - r.Radius,
		Y: center.Y - r.Radius,
		Z: center.Z - r.Radius,
	}
	searchMax := geometry.Point64{
		X: center.X + r.Radius,
		Y: center.Y + r.Radius,
		Z: center.Z + r.Radius,
	}
	neighbors := ctx.EntityGrid.QueryBuf(searchMin, searchMax, ctx.EntityQCtx)

	uRad := uint64(r.Radius) // #nosec G115 -- checked r.Radius > 0 above
	var minDiff uint64 = math.MaxUint64
	var found bool

	for _, neighbor := range neighbors {
		// align only with objects whose `BoundsCenter` sits within `Radius` on all 3 axes
		if subject.ID == neighbor.ID || !r.Target.Matches(neighbor) {
			continue
		}

		nMin, nMax := neighbor.WorldBounds()
		nCenter := geometry.BoundsCenter(nMin, nMax)
		if geometry.AbsDiff(center.X, nCenter.X) > uRad ||
			geometry.AbsDiff(center.Y, nCenter.Y) > uRad ||
			geometry.AbsDiff(center.Z, nCenter.Z) > uRad {
			continue
		}

		var nVal int64
		switch r.Axis {
		case AxisX:
			nVal = nCenter.X
		case AxisY:
			nVal = nCenter.Y
		case AxisZ:
			nVal = nCenter.Z
		}

		diff := geometry.AbsDiff(sVal, nVal)
		if !found || diff < minDiff {
			minDiff = diff
			found = true
		}
	}

	if !found || minDiff == 0 {
		return 0.0
	}

	return float64(minDiff)
}
