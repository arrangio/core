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
	// `NoSlot` marks a `Pose` that is not bound to a discrete slot
	NoSlot int32 = -1
)

// `MoveKind` identifies the solver operator that produced a `MoveOp`
type MoveKind uint8

const (
	MoveShift MoveKind = iota
	MoveTeleport
	MoveRotation
	MoveAssign
	MoveSwap
	MovePlace
	MoveUnplace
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
	case MoveAssign:
		return "assign"
	case MoveSwap:
		return "swap"
	case MovePlace:
		return "place"
	case MoveUnplace:
		return "unplace"
	default:
		return "unknown"
	}
}

// `Pose` is a compact snapshot of a single entity's placement state
type Pose struct {
	X, Y, Z int64
	Slot    int32 // `NoSlot` (-1) for `DomainBox`
	Rot     uint8
	Placed  bool // false when the entity is in the unplaced reserve pool
}

// `PoseOf` reads the current `Pose` of `e`
func PoseOf(e *entity.Entity) Pose {
	return Pose{
		X:      e.State.Anchor.X,
		Y:      e.State.Anchor.Y,
		Z:      e.State.Anchor.Z,
		Slot:   NoSlot,
		Rot:    e.GetRotation(),
		Placed: e.State.Placed,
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

// `ShiftOp` builds a `MoveShift` for `e` by `(dx, dy, dz)`
func ShiftOp(entityIdx int, e *entity.Entity, dx, dy, dz int64) MoveOp {
	before := PoseOf(e)
	after := before
	after.X += dx
	after.Y += dy
	after.Z += dz
	return SingleMove(MoveShift, Edit{Entity: entityIdx, Before: before, After: after})
}

// `TeleportOp` builds a `MoveTeleport` for `e` to `newAnchor`
func TeleportOp(entityIdx int, e *entity.Entity, newAnchor geometry.Point64) MoveOp {
	before := PoseOf(e)
	after := before
	after.X = newAnchor.X
	after.Y = newAnchor.Y
	after.Z = newAnchor.Z
	return SingleMove(MoveTeleport, Edit{Entity: entityIdx, Before: before, After: after})
}

// `RotationOp` builds a `MoveRotation` for `e` to `newRot` while keeping its world min corner fixed
func RotationOp(entityIdx int, e *entity.Entity, newRot uint8) MoveOp {
	before := PoseOf(e)
	oldMin, _ := e.BoundsAt(geometry.Point64{X: before.X, Y: before.Y, Z: before.Z}, before.Rot)
	rotMin, _ := e.BoundsAt(geometry.Point64{}, newRot)
	after := before
	after.X = oldMin.X - rotMin.X
	after.Y = oldMin.Y - rotMin.Y
	after.Z = oldMin.Z - rotMin.Z
	after.Rot = newRot
	return SingleMove(MoveRotation, Edit{Entity: entityIdx, Before: before, After: after})
}

// `SwapOp` builds a `MoveSwap` exchanging the anchor positions of `a` and `b`
func SwapOp(idxA int, a *entity.Entity, idxB int, b *entity.Entity) MoveOp {
	beforeA := PoseOf(a)
	beforeB := PoseOf(b)
	afterA := beforeA
	afterA.X, afterA.Y, afterA.Z, afterA.Slot = beforeB.X, beforeB.Y, beforeB.Z, beforeB.Slot
	afterB := beforeB
	afterB.X, afterB.Y, afterB.Z, afterB.Slot = beforeA.X, beforeA.Y, beforeA.Z, beforeA.Slot
	return SwapMove(
		Edit{Entity: idxA, Before: beforeA, After: afterA},
		Edit{Entity: idxB, Before: beforeB, After: afterB},
	)
}

// `SwapInState` builds a `MoveSwap` using full `State` poses (preserving `Slot` and `Placed`)
func SwapInState(s *State, idxA, idxB int) MoveOp {
	beforeA := s.PoseOf(idxA)
	beforeB := s.PoseOf(idxB)
	afterA := beforeA
	afterA.X, afterA.Y, afterA.Z, afterA.Slot, afterA.Placed = beforeB.X, beforeB.Y, beforeB.Z, beforeB.Slot, beforeB.Placed
	afterB := beforeB
	afterB.X, afterB.Y, afterB.Z, afterB.Slot, afterB.Placed = beforeA.X, beforeA.Y, beforeA.Z, beforeA.Slot, beforeA.Placed
	return SwapMove(
		Edit{Entity: idxA, Before: beforeA, After: afterA},
		Edit{Entity: idxB, Before: beforeB, After: afterB},
	)
}

// `AssignOp` builds a `MoveAssign` moving `entityIdx` into `targetSlot`
func AssignOp(s *State, entityIdx int, targetSlot int32) MoveOp {
	before := s.PoseOf(entityIdx)
	dom := s.Domains[entityIdx]
	slotDef := s.SlotGroups[dom.SlotGroup].Slots[targetSlot]
	after := Pose{
		X:      slotDef.Anchor.X,
		Y:      slotDef.Anchor.Y,
		Z:      slotDef.Anchor.Z,
		Slot:   targetSlot,
		Rot:    before.Rot,
		Placed: true,
	}
	return SingleMove(MoveAssign, Edit{Entity: entityIdx, Before: before, After: after})
}

// `PlaceOp` builds a `MovePlace` inserting an unplaced entity at `targetPose`
func PlaceOp(s *State, entityIdx int, targetPose Pose) MoveOp {
	before := s.PoseOf(entityIdx)
	targetPose.Placed = true
	return SingleMove(MovePlace, Edit{Entity: entityIdx, Before: before, After: targetPose})
}

// `UnplaceOp` builds a `MoveUnplace` moving `entityIdx` into the unplaced reserve pool
func UnplaceOp(s *State, entityIdx int) MoveOp {
	before := s.PoseOf(entityIdx)
	after := before
	after.Slot = NoSlot
	after.Placed = false
	return SingleMove(MoveUnplace, Edit{Entity: entityIdx, Before: before, After: after})
}

func applyPose(e *entity.Entity, g *grid.Grid[*entity.Entity], oldPose, newPose Pose) {
	if oldPose.Placed && !newPose.Placed {
		g.Remove(e)
	}

	e.State.Anchor = geometry.Point64{X: newPose.X, Y: newPose.Y, Z: newPose.Z}
	e.State.Placed = newPose.Placed
	if newPose.Rot != oldPose.Rot {
		e.SetRotation(newPose.Rot)
	}

	switch {
	case oldPose.Placed && newPose.Placed:
		oldMin, oldMax := e.BoundsAt(geometry.Point64{X: oldPose.X, Y: oldPose.Y, Z: oldPose.Z}, oldPose.Rot)
		newMin, newMax := e.BoundsAt(geometry.Point64{X: newPose.X, Y: newPose.Y, Z: newPose.Z}, newPose.Rot)
		g.Move(e, oldMin, oldMax, newMin, newMax)
	case !oldPose.Placed && newPose.Placed:
		g.Insert(e)
	}
}
