package rules

import (
	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
	"github.com/arrangio/core/grid"
	"github.com/arrangio/core/zones"
)

// `Axis` identifies one coordinate axis used by spatial rules
type Axis uint8

const (
	AxisX Axis = iota
	AxisY
	AxisZ
)

type RuleContext struct {
	EntityGrid *grid.Grid[*entity.Entity]
	ZoneGrid   *grid.Grid[*zones.Zone]
	EntityQCtx *grid.QueryContext[*entity.Entity]
	ZoneQCtx   *grid.QueryContext[*zones.Zone]
}

// `Rule` evaluates one placed entity against the current scene context
// callers such as `ScoreDirector` only invoke `Evaluate` on placed entities, so rules do not check `subject.State.Placed`
type Rule interface {
	// `Evaluate` returns a non-negative violation magnitude (0.0 means satisfied or not applicable)
	Evaluate(subject *entity.Entity, ctx *RuleContext) float64
}

// `UnaryRule` marks rules whose `Evaluate` depends only on the subject and static zones
type UnaryRule interface {
	IsUnary() bool
}

// `Validatable` is an optional interface for rules that validate their configuration
type Validatable interface {
	Validate() error
}

// `CalculateAxisOverlap` returns the length of intersection of two segments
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
