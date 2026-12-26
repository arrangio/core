package geometry

import (
	"cmp"
	"math"
	"slices"
)

const (
	maxDenseVoxels = 16_000_000 // ~2 MB bitset cap before switching to sparse binary search

	// `MaxRotatableVoxelCoord` is the largest `int16` coordinate with exact half-open `[min, max)` bounds under all 24 rotations
	MaxRotatableVoxelCoord int16 = math.MaxInt16 - 1
	// `MinRotatableVoxelCoord` is the smallest `int16` coordinate with exact half-open `[min, max)` bounds under all 24 rotations
	MinRotatableVoxelCoord int16 = -MaxRotatableVoxelCoord
)

// `VoxelShape` is defined by a deduplicated list of local points
// keep coordinates within `[MinRotatableVoxelCoord, MaxRotatableVoxelCoord]` for exact rotated half-open bounds
type VoxelShape struct {
	points    []Point  // store it for faster `ForEachPoint`
	bitset    []uint64 // for O(1) `Contains` function (1 bit = 1 voxel)
	minBounds Point
	maxBounds Point
	w         int
	h         int
	d         int
	strideY   int
	strideZ   int
}

func satInc(v int16) int16 {
	if v < math.MaxInt16 {
		return v + 1
	}
	return math.MaxInt16
}

func NewVoxelShape(points []Point) *VoxelShape {
	if len(points) == 0 {
		return &VoxelShape{}
	}

	min := points[0]
	max := points[0]

	for _, p := range points {
		if p.X < min.X {
			min.X = p.X
		}
		if p.Y < min.Y {
			min.Y = p.Y
		}
		if p.Z < min.Z {
			min.Z = p.Z
		}

		if p.X > max.X {
			max.X = p.X
		}
		if p.Y > max.Y {
			max.Y = p.Y
		}
		if p.Z > max.Z {
			max.Z = p.Z
		}
	}

	w := int(max.X) - int(min.X) + 1
	h := int(max.Y) - int(min.Y) + 1
	d := int(max.Z) - int(min.Z) + 1

	// make a copy of the points slice to prevent external mutation
	var pointsCopy []Point
	totalBits := int64(w) * int64(h) * int64(d)

	var bitset []uint64
	var strideY, strideZ int
	if totalBits <= maxDenseVoxels {
		strideY = w
		strideZ = w * h
		// (totalBits + 63) >> 6 = ceil(totalBits / 64)
		bitset = make([]uint64, (totalBits+63)>>6)
		pointsCopy = make([]Point, 0, len(points))

		for _, p := range points {
			// widen to int before subtraction to avoid int16 overflow across large spans
			dx := int(p.X) - int(min.X)
			dy := int(p.Y) - int(min.Y)
			dz := int(p.Z) - int(min.Z)

			idx := dz*strideZ + dy*strideY + dx
			bit := uint64(1) << (idx & 63)
			if (bitset[idx>>6] & bit) != 0 {
				continue
			}
			bitset[idx>>6] |= bit
			pointsCopy = append(pointsCopy, p)
		}
	} else {
		pointsCopy = make([]Point, len(points))
		copy(pointsCopy, points)
		slices.SortFunc(pointsCopy, cmpPoint)
		pointsCopy = slices.Compact(pointsCopy)
	}

	maxBounds := Point{
		X: satInc(max.X),
		Y: satInc(max.Y),
		Z: satInc(max.Z),
	}

	return &VoxelShape{
		points:    pointsCopy,
		bitset:    bitset,
		minBounds: min,
		maxBounds: maxBounds,
		w:         w,
		h:         h,
		d:         d,
		strideY:   strideY,
		strideZ:   strideZ,
	}
}

func cmpPoint(a, b Point) int {
	if a.Z != b.Z {
		return cmp.Compare(a.Z, b.Z)
	}
	if a.Y != b.Y {
		return cmp.Compare(a.Y, b.Y)
	}
	return cmp.Compare(a.X, b.X)
}

func (v *VoxelShape) Contains(lx, ly, lz int16) bool {
	if v == nil || len(v.points) == 0 {
		return false
	}
	dx := int(lx) - int(v.minBounds.X)
	dy := int(ly) - int(v.minBounds.Y)
	dz := int(lz) - int(v.minBounds.Z)

	if dx < 0 || dx >= v.w ||
		dy < 0 || dy >= v.h ||
		dz < 0 || dz >= v.d {
		return false
	}

	if v.bitset == nil {
		_, found := slices.BinarySearchFunc(v.points, Point{X: lx, Y: ly, Z: lz}, cmpPoint)
		return found
	}

	idx := dz*v.strideZ + dy*v.strideY + dx

	// (idx & 63) is a '1' bit at `idx` position, others are '0'
	// v.bitset[idx>>6] is a uint64-bucket where sought-for voxel is located
	// v.bitset[idx>>6] & (1 << (idx & 63)) is not 0 only if v.bitset[idx>>6] has '1' bit at idx
	return (v.bitset[idx>>6] & (1 << (idx & 63))) != 0
}

func (v *VoxelShape) Bounds() (min, max Point) {
	if v == nil || len(v.points) == 0 {
		return Point{}, Point{}
	}
	return v.minBounds, v.maxBounds
}

func (v *VoxelShape) ForEachPoint(fn func(p Point) bool) {
	if v == nil || len(v.points) == 0 {
		return
	}
	for _, p := range v.points {
		if !fn(p) {
			return
		}
	}
}

func (v *VoxelShape) PointCount() int {
	if v == nil {
		return 0
	}
	return len(v.points)
}
