package director

import (
	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
	"github.com/arrangio/core/grid"
)

const (
	// `SingleEditCount` marks a move that updates one entity
	SingleEditCount uint8 = 1
	// `SwapEditCount` marks a move that updates two entities
	SwapEditCount uint8 = 2
)

// `MoveKind` identifies the solver operator that produced a `MoveOp`
type MoveKind uint8

const (
	MoveShift MoveKind = iota
	MoveTeleport
	MoveRotation
	MoveSwap
)

// `String` returns the human-readable name of `k`
func (k MoveKind) String() string {
	switch k {
	case MoveShift:
		return "shift"
	case MoveTeleport:
		return "teleport"
	case MoveRotation:
		return "rotation"
	case MoveSwap:
		return "swap"
	default:
		return "unknown"
	}
}

// `Pose` is a compact snapshot of a single entity's anchor and rotation
type Pose struct {
	X, Y, Z int64
	Rot     uint8
}

// `PoseOf` reads the current `Pose` of `e`
func PoseOf(e *entity.Entity) Pose {
	return Pose{
		X:   e.State.Anchor.X,
		Y:   e.State.Anchor.Y,
		Z:   e.State.Anchor.Z,
		Rot: e.GetRotation(),
	}
}

// `Edit` records one entity's pose before and after a move for allocation-free revert
type Edit struct {
	Entity int // index in `State.Entities`
	Before Pose
	After  Pose
}

// `MoveOp` is a stack-allocated value-type move (`SingleEditCount` or `SwapEditCount`)
type MoveOp struct {
	Kind  MoveKind
	Count uint8
	Edits [2]Edit
}

// `SingleMove` creates a `MoveOp` of `kind` for moving or rotating one entity
func SingleMove(kind MoveKind, edit Edit) MoveOp {
	return MoveOp{
		Kind:  kind,
		Count: SingleEditCount,
		Edits: [2]Edit{edit},
	}
}

// `SwapMove` creates a `MoveOp` that moves two entities in one transaction
func SwapMove(a, b Edit) MoveOp {
	return MoveOp{
		Kind:  MoveSwap,
		Count: SwapEditCount,
		Edits: [2]Edit{a, b},
	}
}

func applyPose(e *entity.Entity, g *grid.Grid[*entity.Entity], oldPose, newPose Pose) {
	oldMin, oldMax := e.BoundsAt(geometry.Point64{X: oldPose.X, Y: oldPose.Y, Z: oldPose.Z}, oldPose.Rot)
	newMin, newMax := e.BoundsAt(geometry.Point64{X: newPose.X, Y: newPose.Y, Z: newPose.Z}, newPose.Rot)
	e.State.Anchor = geometry.Point64{X: newPose.X, Y: newPose.Y, Z: newPose.Z}
	if newPose.Rot != oldPose.Rot {
		e.SetRotation(newPose.Rot)
	}
	g.Move(e, oldMin, oldMax, newMin, newMax)
}
