package geometry

type Point struct {
	X, Y, Z int16
}

// Point64 stores only global coordinates
type Point64 struct {
	X, Y, Z int64
}

// `Bounds64` represents a half-open 3D box `[Min, Max)` in world coordinates
type Bounds64 struct {
	Min, Max Point64
}

// `Center` returns the translation-invariant midpoint of `[Min, Max)`
func (b Bounds64) Center() Point64 {
	return BoundsCenter(b.Min, b.Max)
}

// `BoundsCenter` returns the midpoint of half-open `[min, max)`
func BoundsCenter(min, max Point64) Point64 {
	return Point64{
		X: min.X + (max.X-min.X)/2,
		Y: min.Y + (max.Y-min.Y)/2,
		Z: min.Z + (max.Z-min.Z)/2,
	}
}
