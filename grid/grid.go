package grid

import (
	"fmt"
	"math"

	"github.com/arrangio/core/geometry"
)

const defaultSlotCapacity = 256  // needs to be a power of 2
const phi64 = 0x9e3779b97f4a7c15 // goldens ratio for fast 64-bit hashing

// gridNode is an element in a flat array `nodes`
// it is a node in a singly-linked list, links one entity to the next one in the same cell of the grid
type gridNode[T Spatial] struct {
	itemID uint64
	item   T
	next   int32 // index of the next node in the same cell chain (-1 if end of the list)
}

type Grid[T Spatial] struct {
	originX int64
	originY int64
	originZ int64

	shiftBits uint8 // determines the size of a single grid cell as a power of two
	sizeX     int64
	sizeY     int64
	sizeZ     int64
	strideY   int64 // precomputed offsets used to flatten 3D grid coordinates
	strideZ   int64 // into a single-dimensional `heads` slice index

	heads     []int32       // maps each 3D cell to the the starting index of its linked list inside `nodes`
	nodes     []gridNode[T] // stores all linked list nodes for all cells
	freeNodes []int32       // tracks which indices in the `nodes` are currently empty
}

const maxTotalCells = 50_000_000

// `maxObjectsPerCell` acts as the initial capacity for total entity-to-cell linkages allowed.
// The grid will dynamically grow if this limit is exceeded, but pre-allocating accurately avoids allocations.
// rule of thumb: `maxObjectsPerCell` = N * 8, where N is the number of entities
// assuming the worst of case of all 8 neighbor shapes overlapping at one cell.
func NewGrid[T Spatial](shiftBits uint8, minX, minY, minZ, maxX, maxY, maxZ int64, maxObjectsPerCell int) (*Grid[T], error) {
	if shiftBits >= 62 {
		return nil, fmt.Errorf("grid: invalid shiftBits (%d)", shiftBits)
	}
	if maxObjectsPerCell < 0 {
		return nil, fmt.Errorf("grid: invalid maxObjectsPerCell (%d)", maxObjectsPerCell)
	}
	if maxX < minX || maxY < minY || maxZ < minZ {
		return nil, fmt.Errorf("grid: invalid bounds [%d,%d]x[%d,%d]x[%d,%d]", minX, maxX, minY, maxY, minZ, maxZ)
	}

	cellsX := uint64(1)
	if maxX > minX {
		cellsX = ((uint64(maxX-minX) - 1) >> shiftBits) + 1 // #nosec G115 - maxX > minX
	}
	cellsY := uint64(1)
	if maxY > minY {
		cellsY = ((uint64(maxY-minY) - 1) >> shiftBits) + 1 // #nosec G115 - maxY > minY
	}
	cellsZ := uint64(1)
	if maxZ > minZ {
		cellsZ = ((uint64(maxZ-minZ) - 1) >> shiftBits) + 1 // #nosec G115 - maxZ > minZ
	}

	if cellsX > maxTotalCells || cellsY > maxTotalCells/cellsX || cellsZ > maxTotalCells/(cellsX*cellsY) {
		return nil, fmt.Errorf("grid: boundaries too large, exceeds 50M cells limit")
	}

	totalCells := int64(cellsX * cellsY * cellsZ) // #nosec G115 - bounded by maxTotalCells

	heads := make([]int32, totalCells)
	for i := range heads {
		heads[i] = -1
	}

	nodes := make([]gridNode[T], maxObjectsPerCell)
	freeNodes := make([]int32, maxObjectsPerCell)
	for i := 0; i < maxObjectsPerCell; i++ {
		freeNodes[i] = int32(i)
	}

	return &Grid[T]{
		originX:   minX,
		originY:   minY,
		originZ:   minZ,
		shiftBits: shiftBits,
		sizeX:     int64(cellsX),          // #nosec G115 - bounded by maxTotalCells
		sizeY:     int64(cellsY),          // #nosec G115 - bounded by maxTotalCells
		sizeZ:     int64(cellsZ),          // #nosec G115 - bounded by maxTotalCells
		strideY:   int64(cellsX),          // #nosec G115 - bounded by maxTotalCells
		strideZ:   int64(cellsX * cellsY), // #nosec G115 - bounded by maxTotalCells

		heads:     heads,
		nodes:     nodes,
		freeNodes: freeNodes,
	}, nil
}

func (g *Grid[T]) worldToCell(wx, wy, wz int64) (cx, cy, cz int64) {
	cx = (wx - g.originX) >> g.shiftBits
	cy = (wy - g.originY) >> g.shiftBits
	cz = (wz - g.originZ) >> g.shiftBits

	return cx, cy, cz
}

// maxBoundsToCell converts the upper bound of a half-open bounding box [minPt, maxPt)
// to cell coordinates by evaluating the inclusive maximum point max(minPt, maxPt - 1).
func (g *Grid[T]) maxBoundsToCell(minPt, maxPt geometry.Point64) (cx, cy, cz int64) {
	mx := minPt.X
	if maxPt.X > minPt.X {
		mx = maxPt.X - 1
	}
	my := minPt.Y
	if maxPt.Y > minPt.Y {
		my = maxPt.Y - 1
	}
	mz := minPt.Z
	if maxPt.Z > minPt.Z {
		mz = maxPt.Z - 1
	}
	return g.worldToCell(mx, my, mz)
}

func part1By2(n uint64) uint64 {
	n &= 0x1fffff
	n = (n | n<<32) & 0x1f00000000ffff
	n = (n | n<<16) & 0x1f0000ff0000ff
	n = (n | n<<8) & 0x100f00f00f00f00f
	n = (n | n<<4) & 0x10c30c30c30c30c3
	n = (n | n<<2) & 0x1249249249249249
	return n
}

func (g *Grid[T]) MortonKey(wx, wy, wz int64) uint64 {
	cx := uint64(min(0x1fffff, max(0, (wx-g.originX)>>g.shiftBits)))
	cy := uint64(min(0x1fffff, max(0, (wy-g.originY)>>g.shiftBits)))
	cz := uint64(min(0x1fffff, max(0, (wz-g.originZ)>>g.shiftBits)))
	return (part1By2(cz) << 2) | (part1By2(cy) << 1) | part1By2(cx)
}

func (g *Grid[T]) cellInBounds(minX, minY, minZ, maxX, maxY, maxZ int64) bool {
	return minX >= 0 && minY >= 0 && minZ >= 0 &&
		maxX < g.sizeX && maxY < g.sizeY && maxZ < g.sizeZ
}

// InBounds reports whether the half-open box [minPt, maxPt) lies completely within the grid
func (g *Grid[T]) InBounds(minPt, maxPt geometry.Point64) bool {
	minX, minY, minZ := g.worldToCell(minPt.X, minPt.Y, minPt.Z)
	maxX, maxY, maxZ := g.maxBoundsToCell(minPt, maxPt)
	return g.cellInBounds(minX, minY, minZ, maxX, maxY, maxZ)
}

func clampCell(c, size int64) int64 {
	if c < 0 {
		return 0
	}
	if c >= size {
		return size - 1
	}
	return c
}

// Insert indexes item into the grid cells it overlaps
// Returns true if item lies completely within the grid bounds, or false if it was clipped or outside
func (g *Grid[T]) Insert(item T) bool {
	minBounds, maxBounds := item.WorldBounds()
	itemID := item.GetID() // Hoist GetID() out of grid traversal loops

	minX, minY, minZ := g.worldToCell(minBounds.X, minBounds.Y, minBounds.Z)
	maxX, maxY, maxZ := g.maxBoundsToCell(minBounds, maxBounds)
	inBounds := g.cellInBounds(minX, minY, minZ, maxX, maxY, maxZ)

	// clamp to boundary cells so out-of-bounds items stay visible to `QueryBuf`
	minX = clampCell(minX, g.sizeX)
	minY = clampCell(minY, g.sizeY)
	minZ = clampCell(minZ, g.sizeZ)
	maxX = clampCell(maxX, g.sizeX)
	maxY = clampCell(maxY, g.sizeY)
	maxZ = clampCell(maxZ, g.sizeZ)

	if minX > maxX || minY > maxY || minZ > maxZ {
		return false
	}

	for z := minZ; z <= maxZ; z++ {
		zOffset := z * g.strideZ
		for y := minY; y <= maxY; y++ {
			yOffset := zOffset + (y * g.strideY)
			for x := minX; x <= maxX; x++ {
				cellIdx := x + yOffset
				g.addToCell(cellIdx, item, itemID)
			}
		}
	}
	return inBounds
}

func (g *Grid[T]) addToCell(cellIdx int64, item T, itemID uint64) {
	if len(g.freeNodes) == 0 {
		oldSize := len(g.nodes)
		newSize := oldSize * 2
		if newSize == 0 {
			newSize = 16
		}

		newNodes := make([]gridNode[T], newSize)
		copy(newNodes, g.nodes)
		g.nodes = newNodes

		for i := newSize - 1; i >= oldSize; i-- {
			g.freeNodes = append(g.freeNodes, int32(i))
		}
	}

	// use index from the end of slice
	nodeIdx := g.freeNodes[len(g.freeNodes)-1]
	// pop element from the end
	g.freeNodes = g.freeNodes[:len(g.freeNodes)-1]

	g.nodes[nodeIdx] = gridNode[T]{
		itemID: itemID,
		item:   item,
		next:   g.heads[cellIdx],
	}
	g.heads[cellIdx] = nodeIdx
}

func (g *Grid[T]) Remove(item T) {
	minBounds, maxBounds := item.WorldBounds()
	itemID := item.GetID() // Hoist GetID() out of grid traversal loops

	minX, minY, minZ := g.worldToCell(minBounds.X, minBounds.Y, minBounds.Z)
	maxX, maxY, maxZ := g.maxBoundsToCell(minBounds, maxBounds)

	// clamp to boundary cells matching `Insert`
	minX = clampCell(minX, g.sizeX)
	minY = clampCell(minY, g.sizeY)
	minZ = clampCell(minZ, g.sizeZ)
	maxX = clampCell(maxX, g.sizeX)
	maxY = clampCell(maxY, g.sizeY)
	maxZ = clampCell(maxZ, g.sizeZ)

	if minX > maxX || minY > maxY || minZ > maxZ {
		return
	}

	for z := minZ; z <= maxZ; z++ {
		zOffset := z * g.strideZ
		for y := minY; y <= maxY; y++ {
			yOffset := zOffset + (y * g.strideY)
			for x := minX; x <= maxX; x++ {
				cellIdx := x + yOffset
				g.removeFromCell(cellIdx, itemID)
			}
		}
	}
}

func (g *Grid[T]) removeFromCell(cellIdx int64, itemID uint64) {
	currentNodeIdx := g.heads[cellIdx]
	var prevNodeIdx int32 = -1

	// Fast path: nothing in the cell
	if currentNodeIdx == -1 {
		return
	}

	// iterate through the list of nodes
	for currentNodeIdx != -1 {
		node := g.nodes[currentNodeIdx]

		if node.itemID == itemID {
			if prevNodeIdx == -1 {
				g.heads[cellIdx] = node.next
			} else {
				g.nodes[prevNodeIdx].next = node.next
			}

			g.freeNodes = append(g.freeNodes, currentNodeIdx)
			// zero out node to prevent memory leaks
			var zero T
			g.nodes[currentNodeIdx].item = zero
			break
		}

		prevNodeIdx = currentNodeIdx
		currentNodeIdx = node.next
	}
}

// Move performs a differential update to the grid. It only removes the object
// from cells it no longer occupies and adds it to newly occupied cells
// Returns true if the new position lies completely within the grid bounds, or false if clipped or outside
func (g *Grid[T]) Move(item T, oldMin, oldMax, newMin, newMax geometry.Point64) bool {
	itemID := item.GetID() // Hoist GetID() out of grid traversal loops
	oldMinX, oldMinY, oldMinZ := g.worldToCell(oldMin.X, oldMin.Y, oldMin.Z)
	oldMaxX, oldMaxY, oldMaxZ := g.maxBoundsToCell(oldMin, oldMax)
	newMinX, newMinY, newMinZ := g.worldToCell(newMin.X, newMin.Y, newMin.Z)
	newMaxX, newMaxY, newMaxZ := g.maxBoundsToCell(newMin, newMax)
	inBounds := g.cellInBounds(newMinX, newMinY, newMinZ, newMaxX, newMaxY, newMaxZ)

	// clamp both old and new cell ranges to boundary cells so out-of-bounds items stay indexed
	oldMinX = clampCell(oldMinX, g.sizeX)
	oldMinY = clampCell(oldMinY, g.sizeY)
	oldMinZ = clampCell(oldMinZ, g.sizeZ)
	oldMaxX = clampCell(oldMaxX, g.sizeX)
	oldMaxY = clampCell(oldMaxY, g.sizeY)
	oldMaxZ = clampCell(oldMaxZ, g.sizeZ)

	newMinX = clampCell(newMinX, g.sizeX)
	newMinY = clampCell(newMinY, g.sizeY)
	newMinZ = clampCell(newMinZ, g.sizeZ)
	newMaxX = clampCell(newMaxX, g.sizeX)
	newMaxY = clampCell(newMaxY, g.sizeY)
	newMaxZ = clampCell(newMaxZ, g.sizeZ)

	// fast-path if the object remains in the same clamped cells
	if oldMinX == newMinX && oldMaxX == newMaxX &&
		oldMinY == newMinY && oldMaxY == newMaxY &&
		oldMinZ == newMinZ && oldMaxZ == newMaxZ {
		return inBounds
	}

	// remove from old cells that are no longer covered (`O(|old|)`)
	for z := oldMinZ; z <= oldMaxZ; z++ {
		zOffset := z * g.strideZ
		for y := oldMinY; y <= oldMaxY; y++ {
			yOffset := zOffset + (y * g.strideY)
			for x := oldMinX; x <= oldMaxX; x++ {
				inNew := x >= newMinX && x <= newMaxX && y >= newMinY && y <= newMaxY && z >= newMinZ && z <= newMaxZ
				if !inNew {
					g.removeFromCell(x+yOffset, itemID)
				}
			}
		}
	}

	// add to new cells that were not previously covered (`O(|new|)`)
	for z := newMinZ; z <= newMaxZ; z++ {
		zOffset := z * g.strideZ
		for y := newMinY; y <= newMaxY; y++ {
			yOffset := zOffset + (y * g.strideY)
			for x := newMinX; x <= newMaxX; x++ {
				inOld := x >= oldMinX && x <= oldMaxX && y >= oldMinY && y <= oldMaxY && z >= oldMinZ && z <= oldMaxZ
				if !inOld {
					g.addToCell(x+yOffset, item, itemID)
				}
			}
		}
	}
	return inBounds
}

func satAddCellExtent(origin, cells int64, shift uint8) int64 {
	uCells := uint64(cells) // #nosec G115 -- `cells >= 1`
	if shift > 0 && uCells > (math.MaxUint64>>shift) {
		return math.MaxInt64
	}
	extent := uCells << shift
	if extent >= geometry.AbsDiff(math.MaxInt64, origin) {
		return math.MaxInt64
	}
	return int64(uint64(origin) + extent) // #nosec G115 -- checked `< math.MaxInt64` above
}

func (g *Grid[T]) WorldBounds() (geometry.Point64, geometry.Point64) {
	return geometry.Point64{X: g.originX, Y: g.originY, Z: g.originZ}, geometry.Point64{
		X: satAddCellExtent(g.originX, g.sizeX, g.shiftBits),
		Y: satAddCellExtent(g.originY, g.sizeY, g.shiftBits),
		Z: satAddCellExtent(g.originZ, g.sizeZ, g.shiftBits),
	}
}

type querySlot struct {
	itemID  uint64
	queryID uint32
}

type QueryContext[T Spatial] struct {
	Buffer    []T
	BufferMin []geometry.Point64
	BufferMax []geometry.Point64

	fastSeen  [16]uint64
	fastCount int

	slots     []querySlot
	mask      int
	count     int
	queryID   uint32
	ExcludeID uint64
}

func NewQueryContext[T Spatial](initialCap int) *QueryContext[T] {
	slotCap := defaultSlotCapacity
	for slotCap < initialCap*2 {
		slotCap *= 2
	}

	return &QueryContext[T]{
		Buffer:    make([]T, 0, initialCap),
		BufferMin: make([]geometry.Point64, 0, initialCap),
		BufferMax: make([]geometry.Point64, 0, initialCap),
		slots:     make([]querySlot, slotCap),
		mask:      slotCap - 1,
		queryID:   1,
	}
}

func (qc *QueryContext[T]) Reset() {
	qc.Buffer = qc.Buffer[:0]
	qc.BufferMin = qc.BufferMin[:0]
	qc.BufferMax = qc.BufferMax[:0]
	qc.fastCount = 0
	qc.count = 0
	if qc.ExcludeID != 0 {
		qc.fastSeen[0] = qc.ExcludeID
		qc.fastCount = 1
	}
	qc.queryID++
	if qc.queryID == 0 {
		clear(qc.slots)
		qc.queryID = 1
	}
}

func (qc *QueryContext[T]) grow() {
	if qc.queryID == 0 {
		qc.queryID = 1
	}
	previousSlots := qc.slots
	newCapacity := len(previousSlots) * 2
	if newCapacity == 0 {
		newCapacity = defaultSlotCapacity
	}

	expandedSlots := make([]querySlot, newCapacity)
	newBitMask := newCapacity - 1
	currentQueryID := qc.queryID

	for slotIndex := range previousSlots {
		existingSlot := &previousSlots[slotIndex]
		if existingSlot.queryID == currentQueryID {
			targetIndex := int(existingSlot.itemID*phi64>>32) & newBitMask
			for expandedSlots[targetIndex].queryID == currentQueryID {
				targetIndex = (targetIndex + 1) & newBitMask
			}
			expandedSlots[targetIndex] = *existingSlot
		}
	}

	qc.slots = expandedSlots
	qc.mask = newBitMask
}

func (qc *QueryContext[T]) Seen(id uint64) bool {
	if qc.fastCount < 16 {
		for i := 0; i < qc.fastCount; i++ {
			if qc.fastSeen[i] == id {
				return true
			}
		}
		qc.fastSeen[qc.fastCount] = id
		qc.fastCount++
		return false
	}

	if qc.count == 0 {
		for i := 0; i < 16; i++ {
			qc.insertHash(qc.fastSeen[i])
		}
	}
	return qc.insertHash(id)
}

func (qc *QueryContext[T]) insertHash(id uint64) bool {
	if qc.queryID == 0 {
		qc.queryID = 1
	}
	if qc.count*2 >= len(qc.slots) {
		qc.grow()
	}

	idx := int(id*phi64>>32) & qc.mask
	for {
		s := &qc.slots[idx]
		if s.queryID != qc.queryID {
			s.queryID = qc.queryID
			s.itemID = id
			qc.count++
			return false
		}
		if s.itemID == id {
			return true
		}
		idx = (idx + 1) & qc.mask
	}
}

func axisMinCell(coord, origin, size int64, shift uint8) int64 {
	if coord <= origin {
		return 0
	}
	delta := geometry.AbsDiff(coord, origin)
	c := delta >> shift
	mask := (uint64(1) << shift) - 1
	// step back one cell when `searchMin` lands exactly on a cell boundary so half-open `[a, searchMin)` is included
	if (delta&mask) == 0 && c > 0 {
		c--
	}
	if c >= uint64(size) { // #nosec G115 -- `size >= 1`
		return size - 1
	}
	return int64(c) // #nosec G115 -- bounded by `size - 1`
}

func axisMaxCell(coord, origin, size int64, shift uint8) int64 {
	if coord < origin {
		return 0
	}
	c := geometry.AbsDiff(coord, origin) >> shift
	if c >= uint64(size) { // #nosec G115 -- `size >= 1`
		return size - 1
	}
	return int64(c) // #nosec G115 -- bounded by `size - 1`
}

// QueryBuf queries all entities whose [minB, maxB] bounds intersect the closed box [searchMin, searchMax].
// It does not mutate Grid state or entity state, making it safe for concurrent reads across goroutines.
func (g *Grid[T]) QueryBuf(searchMin, searchMax geometry.Point64, qctx *QueryContext[T]) []T {
	if qctx == nil {
		qctx = NewQueryContext[T](64)
	}
	qctx.Reset()

	if searchMin.X > searchMax.X || searchMin.Y > searchMax.Y || searchMin.Z > searchMax.Z {
		return qctx.Buffer
	}

	minX := axisMinCell(searchMin.X, g.originX, g.sizeX, g.shiftBits)
	minY := axisMinCell(searchMin.Y, g.originY, g.sizeY, g.shiftBits)
	minZ := axisMinCell(searchMin.Z, g.originZ, g.sizeZ, g.shiftBits)
	maxX := axisMaxCell(searchMax.X, g.originX, g.sizeX, g.shiftBits)
	maxY := axisMaxCell(searchMax.Y, g.originY, g.sizeY, g.shiftBits)
	maxZ := axisMaxCell(searchMax.Z, g.originZ, g.sizeZ, g.shiftBits)

	if minX > maxX || minY > maxY || minZ > maxZ {
		return qctx.Buffer
	}

	for z := minZ; z <= maxZ; z++ {
		zOffset := z * g.strideZ
		for y := minY; y <= maxY; y++ {
			yOffset := zOffset + (y * g.strideY)
			row := g.heads[yOffset+minX : yOffset+maxX+1]
			for _, nodeIdx := range row {
				for nodeIdx != -1 {
					node := &g.nodes[nodeIdx]
					if !qctx.Seen(node.itemID) {
						minB, maxB := node.item.WorldBounds()
						if maxB.X >= searchMin.X && minB.X <= searchMax.X &&
							maxB.Y >= searchMin.Y && minB.Y <= searchMax.Y &&
							maxB.Z >= searchMin.Z && minB.Z <= searchMax.Z {
							qctx.Buffer = append(qctx.Buffer, node.item)
							qctx.BufferMin = append(qctx.BufferMin, minB)
							qctx.BufferMax = append(qctx.BufferMax, maxB)
						}
					}
					nodeIdx = node.next
				}
			}
		}
	}
	return qctx.Buffer
}
