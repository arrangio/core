package rules

import (
	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
	"github.com/arrangio/core/grid"
	"github.com/arrangio/core/zones"
)

// axis definitions for some rules
const (
	AxisX uint8 = iota
	AxisY
	AxisZ
)

// `ForceAccum` accumulates all the forces applied to a single object
type ForceAccum struct {
	DX, DY, DZ int64
	Penalty    int64 // modulo of all forces applied to a single object
	BestRot    uint8
	RotScore   float64 // how much does object want to be rotated
}

type ForceContext struct {
	Neighbors   []*entity.Entity
	Zones       []*zones.Zone
	NeighborMin []geometry.Point64
	NeighborMax []geometry.Point64
	SubjectMin  geometry.Point64
	SubjectMax  geometry.Point64
	HasBounds   bool
}

type RuleContext struct {
	EntityGrid *grid.Grid[*entity.Entity]
	ZoneGrid   *grid.Grid[*zones.Zone]
	EntityQCtx *grid.QueryContext[*entity.Entity]
	ZoneQCtx   *grid.QueryContext[*zones.Zone]
}

type Rule interface {
	// Evaluate returns a non-negative violation magnitude (0.0 means satisfied or not applicable).
	Evaluate(subject *entity.Entity, ctx *RuleContext) float64
}

// `ForceRule` is an optional interface for rules that provide continuous repulsion/attraction forces
type ForceRule interface {
	ComputeForce(subject *entity.Entity, forceCtx *ForceContext) ForceAccum
}

// `UnaryRule` marks rules whose `Evaluate` depends only on the subject and static zones
type UnaryRule interface {
	IsUnary() bool
}

// `Validatable` is an optional interface for rules that validate their configuration
type Validatable interface {
	Validate() error
}

// returns the length of intersection of two segments
func CalculateAxisOverlap(aMin, aMax, bMin, bMax int64) int64 {
	overlapMin := max(aMin, bMin)
	overlapMax := min(aMax, bMax)
	return max(0, overlapMax-overlapMin)
}

// CalculateOverlapDepth returns the minimum axis overlap depth of two AABBs, or 0 if disjoint.
func CalculateOverlapDepth(aMin, aMax, bMin, bMax geometry.Point64) int64 {
	ox := CalculateAxisOverlap(aMin.X, aMax.X, bMin.X, bMax.X)
	if ox <= 0 {
		return 0
	}
	oy := CalculateAxisOverlap(aMin.Y, aMax.Y, bMin.Y, bMax.Y)
	if oy <= 0 {
		return 0
	}
	oz := CalculateAxisOverlap(aMin.Z, aMax.Z, bMin.Z, bMax.Z)
	if oz <= 0 {
		return 0
	}
	return min(ox, min(oy, oz))
}

func AbsI64(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}

func CalculateRepulsion(subMin, subMax, nMin, nMax geometry.Point64, subID, nID uint64, twoSided bool) (dx, dy, dz int64) {
	overlapX := CalculateAxisOverlap(subMin.X, subMax.X, nMin.X, nMax.X)
	if overlapX <= 0 {
		return 0, 0, 0
	}
	overlapY := CalculateAxisOverlap(subMin.Y, subMax.Y, nMin.Y, nMax.Y)
	if overlapY <= 0 {
		return 0, 0, 0
	}
	overlapZ := CalculateAxisOverlap(subMin.Z, subMax.Z, nMin.Z, nMax.Z)
	if overlapZ <= 0 {
		return 0, 0, 0
	}

	subMidX, nMidX := subMin.X+subMax.X, nMin.X+nMax.X
	subMidY, nMidY := subMin.Y+subMax.Y, nMin.Y+nMax.Y
	subMidZ, nMidZ := subMin.Z+subMax.Z, nMin.Z+nMax.Z

	bestOverlap := min(overlapX, min(overlapY, overlapZ))
	disp := bestOverlap
	if twoSided && disp > 1 {
		disp = (disp + 1) / 2
	}

	switch bestOverlap {
	case overlapX:
		if subMidX > nMidX || (subMidX == nMidX && subID > nID) {
			dx = disp
		} else {
			dx = -disp
		}
	case overlapY:
		if subMidY > nMidY || (subMidY == nMidY && subID > nID) {
			dy = disp
		} else {
			dy = -disp
		}
	case overlapZ:
		if subMidZ > nMidZ || (subMidZ == nMidZ && subID > nID) {
			dz = disp
		} else {
			dz = -disp
		}
	}

	return dx, dy, dz
}
