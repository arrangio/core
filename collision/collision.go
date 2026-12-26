package collision

import "github.com/arrangio/core/geometry"

// `CheckCollision` reports whether two half-open footprints share at least one voxel
func CheckCollision(a, b *geometry.Footprint) bool {
	if a == nil || b == nil || isNilShape(a.Shape) || isNilShape(b.Shape) {
		return false
	}

	aMin, aMax := a.WorldBounds()
	bMin, bMax := b.WorldBounds()

	// degenerate objects with non-positive volume cannot collide
	if aMin.X >= aMax.X || aMin.Y >= aMax.Y || aMin.Z >= aMax.Z ||
		bMin.X >= bMax.X || bMin.Y >= bMax.Y || bMin.Z >= bMax.Z {
		return false
	}

	// broad-phase check for half-open `[min, max)` overlap
	if aMin.X >= bMax.X || aMax.X <= bMin.X ||
		aMin.Y >= bMax.Y || aMax.Y <= bMin.Y ||
		aMin.Z >= bMax.Z || aMax.Z <= bMin.Z {
		return false
	}

	// narrow phase: two pure boxes collide whenever their AABBs overlap
	aIsBox := isPureBox(a.Shape)
	bIsBox := isPureBox(b.Shape)
	if aIsBox && bIsBox {
		return true
	}

	oMin := geometry.Point64{
		X: max(aMin.X, bMin.X),
		Y: max(aMin.Y, bMin.Y),
		Z: max(aMin.Z, bMin.Z),
	}
	oMax := geometry.Point64{
		X: min(aMax.X, bMax.X),
		Y: min(aMax.Y, bMax.Y),
		Z: min(aMax.Z, bMax.Z),
	}
	volInter := (oMax.X - oMin.X) * (oMax.Y - oMin.Y) * (oMax.Z - oMin.Z)

	// #nosec G115 -- intersection lies inside both shapes' local int16 bounds
	localAMin := geometry.Point{
		X: int16(oMin.X - a.Anchor.X),
		Y: int16(oMin.Y - a.Anchor.Y),
		Z: int16(oMin.Z - a.Anchor.Z),
	}
	// #nosec G115 -- intersection lies inside both shapes' local int16 bounds
	localAMax := geometry.Point{
		X: int16(oMax.X - a.Anchor.X),
		Y: int16(oMax.Y - a.Anchor.Y),
		Z: int16(oMax.Z - a.Anchor.Z),
	}
	// #nosec G115 -- intersection lies inside both shapes' local int16 bounds
	localBMin := geometry.Point{
		X: int16(oMin.X - b.Anchor.X),
		Y: int16(oMin.Y - b.Anchor.Y),
		Z: int16(oMin.Z - b.Anchor.Z),
	}
	// #nosec G115 -- intersection lies inside both shapes' local int16 bounds
	localBMax := geometry.Point{
		X: int16(oMax.X - b.Anchor.X),
		Y: int16(oMax.Y - b.Anchor.Y),
		Z: int16(oMax.Z - b.Anchor.Z),
	}

	if bIsBox {
		return shapeOverlapsLocalBounds(a.Shape, localAMin, localAMax, volInter)
	}
	if aIsBox {
		return shapeOverlapsLocalBounds(b.Shape, localBMin, localBMax, volInter)
	}

	offX := int32(localBMin.X) - int32(localAMin.X)
	offY := int32(localBMin.Y) - int32(localAMin.Y)
	offZ := int32(localBMin.Z) - int32(localAMin.Z)

	countA, okA := shapePointCount(a.Shape)
	countB, okB := shapePointCount(b.Shape)

	// iterate sparse voxel points instead of scanning huge empty intersections
	if okA && int64(countA) <= volInter && (!okB || countA <= countB) {
		return forEachPointHitsOther(a.Shape, b.Shape, localAMin, localAMax, offX, offY, offZ)
	}
	if okB && int64(countB) <= volInter {
		return forEachPointHitsOther(b.Shape, a.Shape, localBMin, localBMax, -offX, -offY, -offZ)
	}

	bz := localBMin.Z
	for z := localAMin.Z; z < localAMax.Z; z++ {
		by := localBMin.Y
		for y := localAMin.Y; y < localAMax.Y; y++ {
			bx := localBMin.X
			for x := localAMin.X; x < localAMax.X; x++ {
				if a.Shape.Contains(x, y, z) && b.Shape.Contains(bx, by, bz) {
					return true
				}
				bx++
			}
			by++
		}
		bz++
	}
	return false
}

func isNilShape(s geometry.Shape) bool {
	if s == nil {
		return true
	}
	switch x := s.(type) {
	case *geometry.Box:
		return x == nil
	case *geometry.VoxelShape:
		return x == nil
	case *geometry.RotatedShape:
		return x == nil || isNilShape(x.Unwrap())
	default:
		return false
	}
}

func isPureBox(s geometry.Shape) bool {
	if s == nil {
		return false
	}
	if rs, ok := s.(*geometry.RotatedShape); ok {
		return isPureBox(rs.Unwrap())
	}
	switch s.(type) {
	case *geometry.Box, geometry.Box:
		return true
	default:
		return false
	}
}

func shapePointCount(s geometry.Shape) (int, bool) {
	for {
		rs, ok := s.(*geometry.RotatedShape)
		if !ok {
			break
		}
		s = rs.Unwrap()
	}
	vs, ok := s.(*geometry.VoxelShape)
	if !ok || vs == nil {
		return 0, false
	}
	return vs.PointCount(), true
}

func forEachPointHitsOther(src, dst geometry.Shape, minPt, maxPt geometry.Point, offX, offY, offZ int32) bool {
	// keep concrete `*geometry.VoxelShape` closure separate so it stays on the stack
	if vs, ok := src.(*geometry.VoxelShape); ok {
		hit := false
		vs.ForEachPoint(func(p geometry.Point) bool {
			if p.X >= minPt.X && p.X < maxPt.X &&
				p.Y >= minPt.Y && p.Y < maxPt.Y &&
				p.Z >= minPt.Z && p.Z < maxPt.Z {
				// #nosec G115 -- `p` is inside intersection so offset stays inside `dst` local int16 bounds
				dx := int16(int32(p.X) + offX)
				// #nosec G115 -- `p` is inside intersection so offset stays inside `dst` local int16 bounds
				dy := int16(int32(p.Y) + offY)
				// #nosec G115 -- `p` is inside intersection so offset stays inside `dst` local int16 bounds
				dz := int16(int32(p.Z) + offZ)
				if dst.Contains(dx, dy, dz) {
					hit = true
					return false
				}
			}
			return true
		})
		return hit
	}

	hit := false
	src.ForEachPoint(func(p geometry.Point) bool {
		if p.X >= minPt.X && p.X < maxPt.X &&
			p.Y >= minPt.Y && p.Y < maxPt.Y &&
			p.Z >= minPt.Z && p.Z < maxPt.Z {
			// #nosec G115 -- `p` is inside intersection so offset stays inside `dst` local int16 bounds
			dx := int16(int32(p.X) + offX)
			// #nosec G115 -- `p` is inside intersection so offset stays inside `dst` local int16 bounds
			dy := int16(int32(p.Y) + offY)
			// #nosec G115 -- `p` is inside intersection so offset stays inside `dst` local int16 bounds
			dz := int16(int32(p.Z) + offZ)
			if dst.Contains(dx, dy, dz) {
				hit = true
				return false
			}
		}
		return true
	})
	return hit
}

func shapeOverlapsLocalBounds(s geometry.Shape, minPt, maxPt geometry.Point, volInter int64) bool {
	if n, ok := shapePointCount(s); ok && int64(n) <= volInter {
		// keep concrete `*geometry.VoxelShape` closure separate so it stays on the stack
		if vs, ok := s.(*geometry.VoxelShape); ok {
			hit := false
			vs.ForEachPoint(func(p geometry.Point) bool {
				if p.X >= minPt.X && p.X < maxPt.X &&
					p.Y >= minPt.Y && p.Y < maxPt.Y &&
					p.Z >= minPt.Z && p.Z < maxPt.Z {
					hit = true
					return false
				}
				return true
			})
			return hit
		}

		hit := false
		s.ForEachPoint(func(p geometry.Point) bool {
			if p.X >= minPt.X && p.X < maxPt.X &&
				p.Y >= minPt.Y && p.Y < maxPt.Y &&
				p.Z >= minPt.Z && p.Z < maxPt.Z {
				hit = true
				return false
			}
			return true
		})
		return hit
	}

	for z := minPt.Z; z < maxPt.Z; z++ {
		for y := minPt.Y; y < maxPt.Y; y++ {
			for x := minPt.X; x < maxPt.X; x++ {
				if s.Contains(x, y, z) {
					return true
				}
			}
		}
	}
	return false
}
