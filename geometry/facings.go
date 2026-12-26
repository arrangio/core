package geometry

// map semantic marker names to local direction vectors that show the edges of the object
// Point is a direction vector here, for example:
//
//	Point{X: 0, Y: 1, Z: 0} -> Facing forward (+Y)
type Facings map[string]Point

// apply current rotation to the direction vector if shape is rotatable
func (f *Footprint) WorldFacing(marker string) (Point64, bool) {
	if f == nil {
		return Point64{}, false
	}
	rot := uint8(0)
	if rs, ok := f.Shape.(Rotatable); ok {
		rot = rs.GetRotation()
	}
	return f.WorldFacingAt(marker, rot)
}

// applies `rotation` to the direction vector stored in `Facings` map
func (f *Footprint) WorldFacingAt(marker string, rotation uint8) (Point64, bool) {
	if f == nil {
		return Point64{}, false
	}
	localVec := Point{X: 0, Y: 1, Z: 0} // default fallback = front

	if f.Facings != nil {
		if vec, ok := (*f.Facings)[marker]; ok {
			localVec = vec
		} else if marker != "front" {
			return Point64{}, false
		}
	} else if marker != "front" {
		return Point64{}, false
	}

	if rotation >= 24 {
		rotation = 0
	}
	m := rotationMatrices[rotation]

	// widen to int64 before multiplying so `math.MinInt16 * -1` does not wrap
	return Point64{
		X: int64(localVec.X)*int64(m[0][0]) + int64(localVec.Y)*int64(m[0][1]) + int64(localVec.Z)*int64(m[0][2]),
		Y: int64(localVec.X)*int64(m[1][0]) + int64(localVec.Y)*int64(m[1][1]) + int64(localVec.Z)*int64(m[1][2]),
		Z: int64(localVec.X)*int64(m[2][0]) + int64(localVec.Y)*int64(m[2][1]) + int64(localVec.Z)*int64(m[2][2]),
	}, true
}
