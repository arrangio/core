package director

import (
	"github.com/arrangio/core/geometry"
	"github.com/arrangio/core/tags"
)

// `DomainKind` selects whether an entity moves in a box region or across discrete slots
type DomainKind uint8

const (
	DomainBox   DomainKind = iota // 3D volume or 2.5D plane with coordinate step
	DomainSlots                   // discrete set of predefined slots in a `SlotGroup`
)

// `PlacementDomain` constrains where an entity is allowed to be placed
type PlacementDomain struct {
	Kind      DomainKind
	Min, Max  geometry.Point64 // anchor bounds for `DomainBox`
	Step      geometry.Point64 // coordinate step >= {1,1,1} for `DomainBox`
	SlotGroup uint16           // index into `State.SlotGroups` for `DomainSlots`
}

// `SlotDef` describes one discrete mounting slot
type SlotDef struct {
	Anchor geometry.Point64
	Tags   tags.Mask
}

// `SlotGroup` tracks slot occupancy and supports O(1) free-slot sampling via a sparse set
type SlotGroup struct {
	Slots     []SlotDef
	Occupants []int32 // -1 if free, otherwise index in `State.Entities`
	FreeSlots []int32 // dense list of currently free slot indices
	freePos   []int32 // slot index -> position in `FreeSlots`, or -1 if occupied
}

// `NewSlotGroup` initializes an empty `SlotGroup` with all slots marked free
func NewSlotGroup(slots []SlotDef) *SlotGroup {
	n := len(slots)
	occupants := make([]int32, n)
	freeSlots := make([]int32, n)
	freePos := make([]int32, n)
	for i := 0; i < n; i++ {
		occupants[i] = -1
		freeSlots[i] = int32(i) // #nosec G115 -- slot count fits in int32
		freePos[i] = int32(i)   // #nosec G115 -- slot count fits in int32
	}
	return &SlotGroup{
		Slots:     slots,
		Occupants: occupants,
		FreeSlots: freeSlots,
		freePos:   freePos,
	}
}

// `IsFree` reports whether `slot` is valid and currently unoccupied
func (sg *SlotGroup) IsFree(slot int32) bool {
	return slot >= 0 && int(slot) < len(sg.Occupants) && sg.Occupants[slot] == -1
}

// `FreeCount` returns the number of unoccupied slots
func (sg *SlotGroup) FreeCount() int {
	return len(sg.FreeSlots)
}

// `Occupy` assigns `entityIdx` to `slot` and removes `slot` from `FreeSlots` in O(1)
func (sg *SlotGroup) Occupy(slot int32, entityIdx int32) {
	if !sg.IsFree(slot) || entityIdx < 0 {
		return
	}
	pos := sg.freePos[slot]
	if pos >= 0 {
		lastIdx := len(sg.FreeSlots) - 1
		lastSlot := sg.FreeSlots[lastIdx]
		sg.FreeSlots[pos] = lastSlot
		sg.freePos[lastSlot] = pos
		sg.FreeSlots = sg.FreeSlots[:lastIdx]
		sg.freePos[slot] = -1
	}
	sg.Occupants[slot] = entityIdx
}

// `Release` marks `slot` as free and appends it back to `FreeSlots` in O(1)
func (sg *SlotGroup) Release(slot int32) {
	if slot < 0 || int(slot) >= len(sg.Occupants) || sg.Occupants[slot] == -1 {
		return
	}
	sg.Occupants[slot] = -1
	if sg.freePos[slot] < 0 {
		sg.freePos[slot] = int32(len(sg.FreeSlots)) // #nosec G115 -- slot count fits in int32
		sg.FreeSlots = append(sg.FreeSlots, slot)
	}
}
