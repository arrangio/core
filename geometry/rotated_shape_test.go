package geometry

import (
	"testing"
)

// check `RotatedShape` methods
var (
	_ Shape     = (*RotatedShape)(nil)
	_ Rotatable = (*RotatedShape)(nil)
)

func TestRotatedShape_Guardrail(t *testing.T) {
	base := &Box{W: 1, H: 1, D: 1}
	rotated := NewRotatedShape(base)

	rotated.SetRotation(24) // no such rotation indexed 24
	if rotated.GetRotation() != 0 {
		t.Errorf("Expected index 24 to reset to 0, got %d", rotated.GetRotation())
	}
}

func TestRotatedShape_VolumeAndContains(t *testing.T) {
	shapes := []struct {
		name  string
		shape Shape
		count int
	}{
		{"Box 3x4x5", &Box{W: 3, H: 4, D: 5}, 60},
		{"Voxel Shape", NewVoxelShape([]Point{{0, 0, 0}, {1, 0, 0}, {0, 1, 0}, {0, 0, 1}}), 4},
	}

	for _, tc := range shapes {
		t.Run(tc.name, func(t *testing.T) {
			rotated := NewRotatedShape(tc.shape)
			for rot := uint8(0); rot < 24; rot++ {
				rotated.SetRotation(rot)

				expectedPoints := make(map[Point]bool)
				rotated.ForEachPoint(func(p Point) bool {
					expectedPoints[p] = true
					return true
				})

				min, max := rotated.Bounds()
				containsCount := 0

				for x := min.X; x < max.X; x++ {
					for y := min.Y; y < max.Y; y++ {
						for z := min.Z; z < max.Z; z++ {
							p := Point{x, y, z}
							if rotated.Contains(x, y, z) != expectedPoints[p] {
								t.Fatalf("rotation %d, Point %v: Contains mismatched", rot, p)
							}
							if rotated.Contains(x, y, z) {
								containsCount++
							}
						}
					}
				}

				if containsCount != tc.count {
					t.Fatalf("rotation %d: expected volume %d, got %d", rot, tc.count, containsCount)
				}
			}
		})
	}
}

func TestRotatedShape_NegativeContains(t *testing.T) {
	t.Run("Check points outside shape", func(t *testing.T) {
		shapes := []struct {
			name  string
			shape Shape
		}{
			{"Box 2x2x2", &Box{W: 2, H: 2, D: 2}},
			{"Voxel L-Shape", NewVoxelShape([]Point{{0, 0, 0}, {1, 0, 0}, {0, 1, 0}})},
		}

		for _, tc := range shapes {
			t.Run(tc.name, func(t *testing.T) {
				rotated := NewRotatedShape(tc.shape)

				for rot := uint8(0); rot < 24; rot++ {
					rotated.SetRotation(rot)
					min, max := rotated.Bounds()

					outside := []Point{
						{min.X - 1, min.Y, min.Z},
						{max.X + 1, min.Y, min.Z},
						{min.X, min.Y - 1, min.Z},
						{min.X, max.Y + 1, min.Z},
						{min.X, min.Y, min.Z - 1},
						{min.X, min.Y, max.Z + 1},
					}

					for _, p := range outside {
						if rotated.Contains(p.X, p.Y, p.Z) {
							t.Errorf("rotation %d: Contains(%v) returned for point outside Bounds() (%v..%v)",
								rot, p, min, max)
						}
					}
				}
			})
		}
	})

	t.Run("Internal voids of a VoxelShape", func(t *testing.T) {
		lShape := NewVoxelShape([]Point{
			{0, 0, 0},
			{1, 0, 0},
			{0, 1, 0},
		})

		rotated := NewRotatedShape(lShape)

		for rot := uint8(0); rot < 24; rot++ {
			rotated.SetRotation(rot)

			validPoints := make(map[Point]bool)
			rotated.ForEachPoint(func(p Point) bool {
				validPoints[p] = true
				return true
			})

			min, max := rotated.Bounds()

			for x := min.X; x < max.X; x++ {
				for y := min.Y; y < max.Y; y++ {
					for z := min.Z; z < max.Z; z++ {
						p := Point{x, y, z}
						if !validPoints[p] && rotated.Contains(x, y, z) {
							t.Errorf("rotation %d: Contains(%v) returned true for empty voxel inside Bounds()", rot, p)
						}
					}
				}
			}
		}
	})
}

func TestRotatedShape_BoundsTightness(t *testing.T) {
	shapes := []Shape{
		&Box{W: 2, H: 3, D: 4},
		NewVoxelShape([]Point{{0, 0, 0}, {2, 0, 0}, {0, 2, 0}}),
	}

	for _, shape := range shapes {
		rotated := NewRotatedShape(shape)

		for rot := uint8(0); rot < 24; rot++ {
			rotated.SetRotation(rot)
			min, max := rotated.Bounds()

			var hasMinX, hasMaxX, hasMinY, hasMaxY, hasMinZ, hasMaxZ bool

			rotated.ForEachPoint(func(p Point) bool {
				if p.X < min.X || p.X >= max.X ||
					p.Y < min.Y || p.Y >= max.Y ||
					p.Z < min.Z || p.Z >= max.Z {
					t.Fatalf("rotation %d: point %v is outside of reported Bounds() %v..%v", rot, p, min, max)
				}

				if p.X == min.X {
					hasMinX = true
				}
				if p.X == max.X-1 {
					hasMaxX = true
				}
				if p.Y == min.Y {
					hasMinY = true
				}
				if p.Y == max.Y-1 {
					hasMaxY = true
				}
				if p.Z == min.Z {
					hasMinZ = true
				}
				if p.Z == max.Z-1 {
					hasMaxZ = true
				}

				return true
			})

			if !hasMinX || !hasMaxX || !hasMinY || !hasMaxY || !hasMinZ || !hasMaxZ {
				t.Fatalf("rotation %d: Bounds() %v..%v is not tight for shape", rot, min, max)
			}
		}
	}
}

func TestRotatedShape_EmptyShape(t *testing.T) {
	empty := NewVoxelShape([]Point{})
	rotated := NewRotatedShape(empty)

	for rot := uint8(0); rot < 24; rot++ {
		rotated.SetRotation(rot)

		count := 0
		rotated.ForEachPoint(func(p Point) bool {
			count++
			return true
		})
		if count != 0 {
			t.Errorf("Expected 0 points for empty shape, got %d", count)
		}

		if rotated.Contains(0, 0, 0) {
			t.Errorf("Empty shape shouldn't contain any point")
		}
	}
}

// end-to-end rotation logic test
// prevents "symmetrically broken" math where both forward and inverse
// matrices are wrong in identical ways
func TestRotatedShape_SpecificRotationCheck(t *testing.T) {
	base := &Box{W: 1, H: 2, D: 3}
	rotated := NewRotatedShape(base)

	foundTargetRotation := false

	for i := uint8(0); i < 24; i++ {
		rotated.SetRotation(i)
		min, max := rotated.Bounds()

		dx := max.X - min.X
		dy := max.Y - min.Y
		dz := max.Z - min.Z

		if dx == 2 && dy == 1 && dz == 3 {
			foundTargetRotation = true
			matrix := rotationMatrices[i]

			srcPoint := Point{X: 0, Y: 1, Z: 2}

			dstPoint := applyForwardRotation(srcPoint, matrix)

			absX := dstPoint.X
			if absX < 0 {
				absX = -absX
			}
			absY := dstPoint.Y
			if absY < 0 {
				absY = -absY
			}
			absZ := dstPoint.Z
			if absZ < 0 {
				absZ = -absZ
			}

			if absX != 1 || absY != 0 || absZ != 2 {
				t.Errorf("Rotation %d: failed end-to-end. Got magnitudes %v, expected {1, 0, 2}",
					i, []int16{absX, absY, absZ})
			}

			if !rotated.Contains(dstPoint.X, dstPoint.Y, dstPoint.Z) {
				t.Errorf("Rotation %d: failed to contain expected mapped point %v", i, dstPoint)
			}
			break
		}
	}

	if !foundTargetRotation {
		t.Error("Could not find a valid 90-degree Z-axis rotation matrix in precomputed pool")
	}
}

func TestRotationMask_NthWithoutNormalizeFirst(t *testing.T) {
	allExceptZero := ^RotNone // sets bits 1..31 including invalid high bits 24..31
	if allExceptZero.Count() != 23 {
		t.Fatalf("Count() = %d, want 23", allExceptZero.Count())
	}
	if rot, ok := allExceptZero.Nth(23); ok {
		t.Fatalf("Nth(23) returned (%d, true), want (_, false)", rot)
	}
	if rot, ok := allExceptZero.Nth(1 << 30); ok {
		t.Fatalf("Nth(huge) returned (%d, true), want (_, false)", rot)
	}
	if rot, ok := RotationMask(1 << 25).Nth(0); ok {
		t.Fatalf("high-bit mask Nth(0) returned (%d, true), want (_, false)", rot)
	}
	if RotationMask(1<<25).Without(25) != RotationMask(1<<25) {
		t.Fatal("Without(25) should ignore out-of-range bit")
	}
	if RotationMask(0).Normalize() != RotNone || RotationMask(1<<25).Normalize() != RotNone {
		t.Fatal("empty/high-only Normalize should fall back to RotNone")
	}
	if got := RotationMask(1 << 3).First(); got != 3 {
		t.Fatalf("First() = %d, want 3", got)
	}
	if got := RotationMask(0).First(); got != 0 {
		t.Fatalf("zero First() = %d, want 0", got)
	}
}

func TestRotatedShape_MinInt16AndNilGuards(t *testing.T) {
	vs := NewVoxelShape([]Point{{X: -32768, Y: 0, Z: 0}})
	rs := NewRotatedShape(vs)
	// find a rotation that negates X (`m[0][0] == -1`)
	var negXRot uint8
	found := false
	for i := uint8(0); i < 24; i++ {
		if rotationMatrices[i][0][0] == -1 {
			negXRot = i
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected rotation negating X")
	}
	rs.SetRotation(negXRot)
	// inverse of `lx = -32768` is `+32768`, which is outside `int16` and must return false
	if rs.Contains(-32768, 0, 0) {
		t.Fatal("Contains(-32768, 0, 0) must return false without int16 wrap")
	}

	var nilRS *RotatedShape
	if nilRS.Unwrap() != nil || nilRS.GetRotation() != 0 || nilRS.Contains(0, 0, 0) {
		t.Fatal("nil RotatedShape guard failed")
	}
	nilRS.SetRotation(5)
	nilRS.ForEachPoint(func(Point) bool {
		t.Fatal("nil ForEachPoint should not invoke callback")
		return true
	})
	if bMin, bMax := nilRS.Bounds(); bMin != (Point{}) || bMax != (Point{}) {
		t.Fatalf("nil Bounds = (%v, %v)", bMin, bMax)
	}

	var nilBox *Box
	var nilVS *VoxelShape
	for _, s := range []Shape{nil, nilBox, nilVS, nilRS} {
		if bMin, bMax := GetRotatedBounds(s, 3); bMin != (Point{}) || bMax != (Point{}) {
			t.Fatalf("GetRotatedBounds(%T) = (%v, %v), want zero", s, bMin, bMax)
		}
	}
}

type customShapeStub struct {
	min, max Point
}

func (c customShapeStub) Contains(lx, ly, lz int16) bool {
	return lx >= c.min.X && lx < c.max.X && ly >= c.min.Y && ly < c.max.Y && lz >= c.min.Z && lz < c.max.Z
}

func (c customShapeStub) Bounds() (Point, Point) { return c.min, c.max }
func (c customShapeStub) ForEachPoint(func(Point) bool) {}

func TestRotationMask_CanRotateAllowsAxisAndNth(t *testing.T) {
	if RotationMask(0).CanRotate() || RotNone.CanRotate() || RotationMask(1<<5).CanRotate() || RotationMask(1<<25).CanRotate() {
		t.Fatal("single/empty/high-only masks must not report CanRotate()")
	}
	for _, m := range []RotationMask{RotAxisX, RotAxisY, RotAxisZ, RotAll24} {
		if !m.CanRotate() {
			t.Fatalf("mask %b should report CanRotate()", m)
		}
	}

	if RotAll24.Allows(24) || RotAll24.Allows(255) {
		t.Fatal("Allows must return false for rot >= 24")
	}

	axes := []struct {
		name string
		axis int
		mask RotationMask
	}{
		{"X", 0, RotAxisX},
		{"Y", 1, RotAxisY},
		{"Z", 2, RotAxisZ},
	}
	for _, ax := range axes {
		if ax.mask.Count() != 4 {
			t.Fatalf("RotAxis%s Count() = %d, want 4", ax.name, ax.mask.Count())
		}
		var allowed []uint8
		for r := uint8(0); r < 24; r++ {
			want := rotationMatrices[r][ax.axis][ax.axis] == 1
			if ax.mask.Allows(r) != want {
				t.Fatalf("RotAxis%s.Allows(%d) = %v, want %v", ax.name, r, !want, want)
			}
			if want {
				allowed = append(allowed, r)
			}
		}
		for i, wantRot := range allowed {
			got, ok := ax.mask.Nth(i)
			if !ok || got != wantRot {
				t.Fatalf("RotAxis%s.Nth(%d) = (%d, %v), want (%d, true)", ax.name, i, got, ok, wantRot)
			}
		}
		if _, ok := ax.mask.Nth(len(allowed)); ok {
			t.Fatalf("RotAxis%s.Nth(%d) should fail", ax.name, len(allowed))
		}
		if _, ok := ax.mask.Nth(-1); ok {
			t.Fatalf("RotAxis%s.Nth(-1) should fail", ax.name)
		}
		trimmed := ax.mask.Without(allowed[0])
		if trimmed.Allows(allowed[0]) || trimmed.Count() != 3 {
			t.Fatalf("RotAxis%s.Without(%d) failed", ax.name, allowed[0])
		}
		if ax.mask.Without(24) != ax.mask {
			t.Fatalf("Without(24) must be a no-op")
		}
	}

	for i := 0; i < 24; i++ {
		got, ok := RotAll24.Nth(i)
		if !ok || got != uint8(i) {
			t.Fatalf("RotAll24.Nth(%d) = (%d, %v), want (%d, true)", i, got, ok, i)
		}
	}
	if _, ok := RotAll24.Nth(24); ok {
		t.Fatal("RotAll24.Nth(24) must fail")
	}
}

func TestRotatedShape_UnwrapGetRotatedBoundsAndDegenerate(t *testing.T) {
	box := Box{W: 2, H: 3, D: 4}
	boxPtr := &Box{W: 2, H: 3, D: 4}
	vs := NewVoxelShape([]Point{{0, 0, 0}, {1, 2, 3}})
	rs := NewRotatedShape(box)
	if rs.Unwrap() != box {
		t.Fatal("Unwrap() did not return underlying shape")
	}
	rs.SetRotation(3)
	custom := customShapeStub{min: Point{0, 0, 0}, max: Point{2, 3, 4}}

	shapes := []Shape{box, boxPtr, vs, rs, custom}
	for _, s := range shapes {
		idMin, idMax := GetRotatedBounds(s, 0)
		wantMin, wantMax := s.Bounds()
		if idMin != wantMin || idMax != wantMax {
			t.Fatalf("GetRotatedBounds(%T, 0) = (%v, %v), want (%v, %v)", s, idMin, idMax, wantMin, wantMax)
		}
		ovMin, ovMax := GetRotatedBounds(s, 24)
		if ovMin != wantMin || ovMax != wantMax {
			t.Fatalf("GetRotatedBounds(%T, 24) = (%v, %v), want identity (%v, %v)", s, ovMin, ovMax, wantMin, wantMax)
		}
		rMin, rMax := GetRotatedBounds(s, 5)
		wantRMin, wantRMax := transformBounds(wantMin, wantMax, rotationMatrices[5])
		if rMin != wantRMin || rMax != wantRMax {
			t.Fatalf("GetRotatedBounds(%T, 5) = (%v, %v), want (%v, %v)", s, rMin, rMax, wantRMin, wantRMax)
		}
	}

	degenCases := [][2]Point{
		{{0, 0, 0}, {0, 2, 2}},
		{{0, 0, 0}, {2, 0, 2}},
		{{0, 0, 0}, {2, 2, 0}},
	}
	for _, dc := range degenCases {
		gotMin, gotMax := transformBounds(dc[0], dc[1], rotationMatrices[5])
		if gotMin != dc[0] || gotMax != dc[1] {
			t.Fatalf("degenerate transformBounds(%v, %v) = (%v, %v)", dc[0], dc[1], gotMin, gotMax)
		}
	}
}
