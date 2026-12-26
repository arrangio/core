package geometry

type Point struct {
	X, Y, Z int16
}

// `Add` returns the component-wise sum of `p` and `other`
func (p Point) Add(other Point) Point {
	return Point{X: p.X + other.X, Y: p.Y + other.Y, Z: p.Z + other.Z}
}

// `Sub` returns the component-wise difference `p - other`
func (p Point) Sub(other Point) Point {
	return Point{X: p.X - other.X, Y: p.Y - other.Y, Z: p.Z - other.Z}
}

// Point64 stores only global coordinates
type Point64 struct {
	X, Y, Z int64
}

// `Add` returns the component-wise sum of `p` and `other`
func (p Point64) Add(other Point64) Point64 {
	return Point64{X: p.X + other.X, Y: p.Y + other.Y, Z: p.Z + other.Z}
}

// `Sub` returns the component-wise difference `p - other`
func (p Point64) Sub(other Point64) Point64 {
	return Point64{X: p.X - other.X, Y: p.Y - other.Y, Z: p.Z - other.Z}
}

// `Bounds64` represents a half-open 3D box `[Min, Max)` in world coordinates
type Bounds64 struct {
	Min, Max Point64
}

// `IsEmpty` reports whether `[Min, Max)` has zero or negative extent on any axis
func (b Bounds64) IsEmpty() bool {
	return b.Min.X >= b.Max.X || b.Min.Y >= b.Max.Y || b.Min.Z >= b.Max.Z
}

// `Size` returns the non-negative extent of `[Min, Max)` per axis
func (b Bounds64) Size() Point64 {
	var sz Point64
	if b.Max.X > b.Min.X {
		sz.X = b.Max.X - b.Min.X
	}
	if b.Max.Y > b.Min.Y {
		sz.Y = b.Max.Y - b.Min.Y
	}
	if b.Max.Z > b.Min.Z {
		sz.Z = b.Max.Z - b.Min.Z
	}
	return sz
}

// `Contains` reports whether `p` lies inside half-open `[Min, Max)`
func (b Bounds64) Contains(p Point64) bool {
	return p.X >= b.Min.X && p.X < b.Max.X &&
		p.Y >= b.Min.Y && p.Y < b.Max.Y &&
		p.Z >= b.Min.Z && p.Z < b.Max.Z
}

// `Overlaps` reports whether `b` and `other` share a non-empty intersection
func (b Bounds64) Overlaps(other Bounds64) bool {
	if b.IsEmpty() || other.IsEmpty() {
		return false
	}
	return b.Min.X < other.Max.X && other.Min.X < b.Max.X &&
		b.Min.Y < other.Max.Y && other.Min.Y < b.Max.Y &&
		b.Min.Z < other.Max.Z && other.Min.Z < b.Max.Z
}

// `Intersection` returns the overlapping box of `b` and `other`, or zero `Bounds64` if disjoint
func (b Bounds64) Intersection(other Bounds64) Bounds64 {
	if !b.Overlaps(other) {
		return Bounds64{}
	}
	return Bounds64{
		Min: Point64{
			X: max(b.Min.X, other.Min.X),
			Y: max(b.Min.Y, other.Min.Y),
			Z: max(b.Min.Z, other.Min.Z),
		},
		Max: Point64{
			X: min(b.Max.X, other.Max.X),
			Y: min(b.Max.Y, other.Max.Y),
			Z: min(b.Max.Z, other.Max.Z),
		},
	}
}

// `Union` returns the smallest box containing both `b` and `other`
func (b Bounds64) Union(other Bounds64) Bounds64 {
	if b.IsEmpty() {
		return other
	}
	if other.IsEmpty() {
		return b
	}
	return Bounds64{
		Min: Point64{
			X: min(b.Min.X, other.Min.X),
			Y: min(b.Min.Y, other.Min.Y),
			Z: min(b.Min.Z, other.Min.Z),
		},
		Max: Point64{
			X: max(b.Max.X, other.Max.X),
			Y: max(b.Max.Y, other.Max.Y),
			Z: max(b.Max.Z, other.Max.Z),
		},
	}
}

// `Center` returns the translation-invariant midpoint of `[Min, Max)`
func (b Bounds64) Center() Point64 {
	return BoundsCenter(b.Min, b.Max)
}

func midInt64(a, b int64) int64 {
	// `(a&b) + ((a^b)>>1)` computes exact `floor((a+b)/2)` without overflow
	return (a & b) + ((a ^ b) >> 1)
}

// `BoundsCenter` returns the midpoint of half-open `[min, max)` without `int64` overflow
func BoundsCenter(min, max Point64) Point64 {
	return Point64{
		X: midInt64(min.X, max.X),
		Y: midInt64(min.Y, max.Y),
		Z: midInt64(min.Z, max.Z),
	}
}
