package geometry

import "math"

type Rotatable interface {
	SetRotation(matrixIdx uint8)
	GetRotation() uint8
}

// decorator that virtualize rotations
// instead of changing underlying `Shape`, it dynamically
// applies rotation matrices to the `Shape` points
type RotatedShape struct {
	underlying Shape
	matrixIdx  uint8
}

func NewRotatedShape(base Shape) *RotatedShape {
	return &RotatedShape{
		underlying: base,
		matrixIdx:  0,
	}
}

func (r *RotatedShape) Unwrap() Shape {
	if r == nil {
		return nil
	}
	return r.underlying
}

func (r *RotatedShape) SetRotation(matrixIdx uint8) {
	if r == nil {
		return
	}
	if matrixIdx >= 24 {
		matrixIdx = 0
	}
	r.matrixIdx = matrixIdx
}

func (r *RotatedShape) GetRotation() uint8 {
	if r == nil {
		return 0
	}
	return r.matrixIdx
}

func GetRotatedBounds(base Shape, rotationIdx uint8) (Point, Point) {
	if base == nil {
		return Point{}, Point{}
	}
	var minBase, maxBase Point

	// OPTIMIZATION: Devirtualize Shape.Bounds() for known fast paths.
	switch s := base.(type) {
	case Box:
		minBase, maxBase = s.Bounds()
	case *Box:
		if s == nil {
			return Point{}, Point{}
		}
		minBase, maxBase = s.Bounds()
	case *VoxelShape:
		if s == nil {
			return Point{}, Point{}
		}
		minBase, maxBase = s.Bounds()
	case *RotatedShape:
		if s == nil {
			return Point{}, Point{}
		}
		minBase, maxBase = s.Bounds()
	default:
		minBase, maxBase = base.Bounds()
	}

	if rotationIdx == 0 {
		return minBase, maxBase
	}

	if rotationIdx >= 24 {
		rotationIdx = 0
	}

	return transformBounds(minBase, maxBase, rotationMatrices[rotationIdx])
}

// *trick*: instead of rotating shape, we rotate the incoming point backward
// using the inverse matrix and query unrotated base shape
func (r *RotatedShape) Contains(lx, ly, lz int16) bool {
	if r == nil || r.underlying == nil {
		return false
	}
	matrix := rotationMatrices[r.matrixIdx]

	// widen to int32 so negating `math.MinInt16` does not wrap back to negative
	invX := int32(matrix[0][0])*int32(lx) + int32(matrix[1][0])*int32(ly) + int32(matrix[2][0])*int32(lz)
	invY := int32(matrix[0][1])*int32(lx) + int32(matrix[1][1])*int32(ly) + int32(matrix[2][1])*int32(lz)
	invZ := int32(matrix[0][2])*int32(lx) + int32(matrix[1][2])*int32(ly) + int32(matrix[2][2])*int32(lz)
	if invX < math.MinInt16 || invX > math.MaxInt16 ||
		invY < math.MinInt16 || invY > math.MaxInt16 ||
		invZ < math.MinInt16 || invZ > math.MaxInt16 {
		return false
	}

	return r.underlying.Contains(int16(invX), int16(invY), int16(invZ))
}

// return `RotatedShape` bounding box
func (r *RotatedShape) Bounds() (min, max Point) {
	if r == nil || r.underlying == nil {
		return Point{}, Point{}
	}
	minBase, maxBase := r.underlying.Bounds()

	if r.matrixIdx == 0 {
		return minBase, maxBase
	}

	matrix := rotationMatrices[r.matrixIdx]
	return transformBounds(minBase, maxBase, matrix)
}

// iterate over all points of the shape, applying a forward rotation to each
func (r *RotatedShape) ForEachPoint(fn func(p Point) bool) {
	if r == nil || r.underlying == nil {
		return
	}
	if r.matrixIdx == 0 {
		r.underlying.ForEachPoint(fn)
		return
	}

	matrix := rotationMatrices[r.matrixIdx]
	r.underlying.ForEachPoint(func(p Point) bool {
		return fn(applyForwardRotation(p, matrix))
	})
}
