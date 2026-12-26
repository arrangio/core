package geometry

import (
	"math"
	"testing"
)

func TestBox(t *testing.T) {
	b := Box{W: 10, H: 10, D: 10}

	tests := []struct {
		lx, ly, lz int16
		want       bool
	}{
		{0, 0, 0, true},
		{9, 9, 9, true}, // [0, 10)
		{-1, 0, 0, false},
		{10, 0, 0, false},
	}

	for _, tt := range tests {
		if got := b.Contains(tt.lx, tt.ly, tt.lz); got != tt.want {
			t.Errorf("Box.Contains(%d, %d, %d) = %v; want %v", tt.lx, tt.ly, tt.lz, got, tt.want)
		}
	}
}

func TestVoxelShape(t *testing.T) {
	// create L-shaped object
	pts := []Point{{1, 1, 1}, {2, 2, 2}}
	shape := NewVoxelShape(pts)

	t.Run("Valid points", func(t *testing.T) {
		if !shape.Contains(1, 1, 1) || !shape.Contains(2, 2, 2) {
			t.Error("VoxelShape failed to find existing points")
		}
	})

	t.Run("Invalid points", func(t *testing.T) {
		if shape.Contains(0, 0, 0) {
			t.Error("VoxelShape found non-existent point")
		}
	})

	t.Run("Bounds check", func(t *testing.T) {
		min, max := shape.Bounds()
		if min != (Point{1, 1, 1}) || max != (Point{3, 3, 3}) {
			t.Errorf("Wrong bounds: got %v to %v", min, max)
		}
	})
}

func TestFootprint(t *testing.T) {
	fp := Footprint{
		Anchor: Point64{X: 1000, Y: 2000, Z: 3000},
		Shape:  Box{W: 5, H: 5, D: 5},
	}

	tests := []struct {
		name       string
		wx, wy, wz int64
		want       bool
	}{
		{"Center of object", 1002, 2002, 3002, true},
		{"Boundary (min)", 1000, 2000, 3000, true},
		{"Boundary (max-1)", 1004, 2004, 3004, true},
		{"Outside", 1005, 2000, 3000, false},
		{"Far away", 0, 0, 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := fp.ContainsPoint(tt.wx, tt.wy, tt.wz); got != tt.want {
				t.Errorf("%s: ContainsPoint(%d,%d,%d) = %v; want %v",
					tt.name, tt.wx, tt.wy, tt.wz, got, tt.want)
			}
		})
	}
}

// test for two-step "is point inside" check
func TestFootprint_OverflowProtection(t *testing.T) {
	fp := Footprint{
		Anchor: Point64{X: 1_000_000_000, Y: 1_000_000_000, Z: 1_000_000_000},
		Shape:  Box{W: 5, H: 5, D: 5},
	}

	if fp.ContainsPoint(0, 0, 0) {
		t.Error("Should not find point far away")
	}
}

func Test_ForEachPoint(t *testing.T) {
	t.Run("Iterate through Box", func(t *testing.T) {
		box := Box{W: 2, H: 2, D: 2}
		count := 0
		box.ForEachPoint(func(p Point) bool {
			count++
			return true
		})
		if count != 8 {
			t.Errorf("Box expected 8 points, got %d", count)
		}
	})

	t.Run("Iterate through VoxelShape", func(t *testing.T) {
		pts := []Point{{0, 0, 0}, {1, 1, 1}, {2, 2, 2}}
		shape := NewVoxelShape(pts)

		count := 0
		shape.ForEachPoint(func(p Point) bool {
			count++
			return true
		})

		if count != 3 {
			t.Errorf("VoxelShape expected 3 points, got %d", count)
		}
	})
}

func TestNewBoxAndNegativeBoundsClamp(t *testing.T) {
	if _, err := NewBox(-1, 2, 3); err == nil {
		t.Fatal("expected error for negative width")
	}
	if _, err := NewBox(1, -2, 3); err == nil {
		t.Fatal("expected error for negative height")
	}
	if _, err := NewBox(1, 2, -3); err == nil {
		t.Fatal("expected error for negative depth")
	}
	b, err := NewBox(4, 5, 6)
	if err != nil {
		t.Fatalf("NewBox: %v", err)
	}
	if bMin, bMax := b.Bounds(); bMin != (Point{}) || bMax != (Point{4, 5, 6}) {
		t.Fatalf("NewBox bounds = (%v, %v)", bMin, bMax)
	}
	neg := Box{W: -5, H: 2, D: -1}
	if bMin, bMax := neg.Bounds(); bMin != (Point{}) || bMax != (Point{0, 2, 0}) {
		t.Fatalf("negative Box bounds = (%v, %v), want ({0 0 0}, {0 2 0})", bMin, bMax)
	}
	zero, err := NewBox(0, 0, 0)
	if err != nil {
		t.Fatalf("NewBox(0,0,0) unexpected error: %v", err)
	}
	if bMin, bMax := zero.Bounds(); bMin != (Point{}) || bMax != (Point{}) {
		t.Fatalf("zero Box bounds = (%v, %v)", bMin, bMax)
	}
	// early exit in Box.ForEachPoint
	visited := 0
	b.ForEachPoint(func(Point) bool {
		visited++
		return false
	})
	if visited != 1 {
		t.Fatalf("Box.ForEachPoint visited %d points after early stop, want 1", visited)
	}
}

func TestFootprintWorldBoundsRotationAndFacings(t *testing.T) {
	anchor := Point64{X: 10, Y: -20, Z: 30}
	box := Box{W: 2, H: 3, D: 4}
	boxPtr := &Box{W: 2, H: 3, D: 4}
	vs := NewVoxelShape([]Point{{0, 0, 0}, {1, 2, 3}})
	rs := NewRotatedShape(box)
	rs.SetRotation(1)
	custom := customShapeStub{min: Point{0, 0, 0}, max: Point{2, 3, 4}}

	for _, s := range []Shape{box, boxPtr, vs, rs, custom} {
		fp := Footprint{Anchor: anchor, Shape: s}
		lMin, lMax := s.Bounds()
		wMin, wMax := fp.WorldBounds()
		wantMin := Point64{X: anchor.X + int64(lMin.X), Y: anchor.Y + int64(lMin.Y), Z: anchor.Z + int64(lMin.Z)}
		wantMax := Point64{X: anchor.X + int64(lMax.X), Y: anchor.Y + int64(lMax.Y), Z: anchor.Z + int64(lMax.Z)}
		if wMin != wantMin || wMax != wantMax {
			t.Fatalf("WorldBounds(%T) = (%v, %v), want (%v, %v)", s, wMin, wMax, wantMin, wantMax)
		}
	}

	staticFP := Footprint{Anchor: anchor, Shape: box}
	if staticFP.SetRotation(3) || staticFP.GetRotation() != 0 {
		t.Fatal("non-rotatable Footprint should refuse SetRotation and report 0")
	}
	rotFP := Footprint{Anchor: anchor, Shape: NewRotatedShape(box)}
	if !rotFP.SetRotation(5) || rotFP.GetRotation() != 5 {
		t.Fatalf("rotatable Footprint SetRotation/GetRotation failed: got %d", rotFP.GetRotation())
	}

	// nil Facings: default "front" and unknown marker
	if d, ok := staticFP.WorldFacing("front"); !ok || d != (Point64{X: 0, Y: 1, Z: 0}) {
		t.Fatalf("default front facing = (%v, %v)", d, ok)
	}
	if _, ok := staticFP.WorldFacing("missing"); ok {
		t.Fatal("unknown marker should return false without Facings")
	}

	// custom Facings with non-zero X, Y, Z across all 24 rotations
	vec := Point{X: 2, Y: 3, Z: 5}
	facings := Facings{"probe": vec}
	fp := Footprint{Anchor: anchor, Shape: NewRotatedShape(box), Facings: &facings}
	if _, ok := fp.WorldFacingAt("missing", 0); ok {
		t.Fatal("unknown marker should return false with Facings")
	}
	if d, ok := fp.WorldFacingAt("front", 0); !ok || d != (Point64{X: 0, Y: 1, Z: 0}) {
		t.Fatalf("fallback front facing with Facings map = (%v, %v)", d, ok)
	}
	for r := uint8(0); r < 24; r++ {
		m := rotationMatrices[r]
		want := Point64{
			X: int64(vec.X)*int64(m[0][0]) + int64(vec.Y)*int64(m[0][1]) + int64(vec.Z)*int64(m[0][2]),
			Y: int64(vec.X)*int64(m[1][0]) + int64(vec.Y)*int64(m[1][1]) + int64(vec.Z)*int64(m[1][2]),
			Z: int64(vec.X)*int64(m[2][0]) + int64(vec.Y)*int64(m[2][1]) + int64(vec.Z)*int64(m[2][2]),
		}
		got, ok := fp.WorldFacingAt("probe", r)
		if !ok || got != want {
			t.Fatalf("WorldFacingAt(probe, %d) = (%v, %v), want (%v, true)", r, got, ok, want)
		}
	}
	if d, ok := fp.WorldFacingAt("probe", 24); !ok || d != (Point64{X: 2, Y: 3, Z: 5}) {
		t.Fatalf("WorldFacingAt(rot=24) = (%v, %v), want identity", d, ok)
	}
	fp.SetRotation(7)
	gotCur, ok1 := fp.WorldFacing("probe")
	gotAt, ok2 := fp.WorldFacingAt("probe", 7)
	if !ok1 || !ok2 || gotCur != gotAt {
		t.Fatalf("WorldFacing mismatch: cur=(%v,%v) at=(%v,%v)", gotCur, ok1, gotAt, ok2)
	}
}

func TestFootprintNilGuardsAndFacingOverflow(t *testing.T) {
	var nilFP *Footprint
	if nilFP.IsInsideBound(0, 0, 0) || nilFP.ContainsPoint(0, 0, 0) || nilFP.SetRotation(1) || nilFP.GetRotation() != 0 {
		t.Fatal("nil Footprint guard failed")
	}
	if bMin, bMax := nilFP.WorldBounds(); bMin != (Point64{}) || bMax != (Point64{}) {
		t.Fatalf("nil Footprint.WorldBounds = (%v, %v)", bMin, bMax)
	}
	if _, ok := nilFP.WorldFacing("front"); ok {
		t.Fatal("nil Footprint.WorldFacing should return false")
	}

	var nilBox *Box
	var nilVS *VoxelShape
	var nilRS *RotatedShape
	for _, s := range []Shape{nil, nilBox, nilVS, nilRS} {
		fp := Footprint{Anchor: Point64{X: 7, Y: 8, Z: 9}, Shape: s}
		if bMin, bMax := fp.WorldBounds(); bMin != fp.Anchor || bMax != fp.Anchor {
			t.Fatalf("nil shape %T WorldBounds = (%v, %v), want anchor", s, bMin, bMax)
		}
	}

	facings := Facings{"front": {X: math.MinInt16, Y: 0, Z: 0}}
	fp := Footprint{Shape: Box{W: 1, H: 1, D: 1}, Facings: &facings}
	var negXRot uint8
	for i := uint8(0); i < 24; i++ {
		if rotationMatrices[i][0][0] == -1 {
			negXRot = i
			break
		}
	}
	got, ok := fp.WorldFacingAt("front", negXRot)
	if !ok || got.X != 32768 {
		t.Fatalf("WorldFacingAt(MinInt16, negX) = (%v, %v), want X=32768", got, ok)
	}
}

func TestVoxelShape_DeduplicationAndNilGuards(t *testing.T) {
	// dense mode
	dense := NewVoxelShape([]Point{{0, 0, 0}, {1, 0, 0}, {0, 0, 0}, {1, 0, 0}})
	if dense.PointCount() != 2 {
		t.Fatalf("dense PointCount() = %d, want 2", dense.PointCount())
	}
	seen := 0
	dense.ForEachPoint(func(Point) bool {
		seen++
		return true
	})
	if seen != 2 {
		t.Fatalf("dense ForEachPoint saw %d points, want 2", seen)
	}
	early := 0
	dense.ForEachPoint(func(Point) bool {
		early++
		return false
	})
	if early != 1 {
		t.Fatalf("dense ForEachPoint early stop saw %d points, want 1", early)
	}

	// sparse mode (span > maxDenseVoxels) covering shared Z and Y branches in `cmpPoint`
	sparsePts := []Point{
		{X: 500, Y: 500, Z: 500},
		{X: 500, Y: 0, Z: -500},
		{X: 0, Y: -500, Z: -500},
		{X: -500, Y: -500, Z: -500},
		{X: 500, Y: -500, Z: -500},
		{X: 500, Y: 500, Z: 500},
		{X: -500, Y: -500, Z: -500},
	}
	sparse := NewVoxelShape(sparsePts)
	if sparse.PointCount() != 5 {
		t.Fatalf("sparse PointCount() = %d, want 5", sparse.PointCount())
	}
	for _, p := range sparsePts {
		if !sparse.Contains(p.X, p.Y, p.Z) {
			t.Fatalf("sparse missing point %v", p)
		}
	}
	if sparse.Contains(-501, -500, -500) || sparse.Contains(501, 500, 500) ||
		sparse.Contains(0, -501, 0) || sparse.Contains(0, 501, 0) ||
		sparse.Contains(0, 0, -501) || sparse.Contains(0, 0, 501) ||
		sparse.Contains(0, 0, 0) {
		t.Fatal("sparse Contains mismatch on outside/void points")
	}

	// verify rotatable coordinate limits preserve non-empty exact bounds under all 24 rotations
	if MinRotatableVoxelCoord != -32766 || MaxRotatableVoxelCoord != 32766 {
		t.Fatalf("unexpected rotatable voxel limits: [%d, %d]", MinRotatableVoxelCoord, MaxRotatableVoxelCoord)
	}
	edge := NewVoxelShape([]Point{
		{X: MinRotatableVoxelCoord, Y: 0, Z: 0},
		{X: MaxRotatableVoxelCoord, Y: 0, Z: 0},
	})
	rotEdge := NewRotatedShape(edge)
	for r := uint8(0); r < 24; r++ {
		rotEdge.SetRotation(r)
		bMin, bMax := rotEdge.Bounds()
		if bMin.X >= bMax.X || bMin.Y >= bMax.Y || bMin.Z >= bMax.Z {
			t.Fatalf("rotation %d collapsed bounds: (%v, %v)", r, bMin, bMax)
		}
	}

	var nilVS *VoxelShape
	if nilVS.Contains(0, 0, 0) || nilVS.PointCount() != 0 {
		t.Fatal("nil VoxelShape guard failed")
	}
	if bMin, bMax := nilVS.Bounds(); bMin != (Point{}) || bMax != (Point{}) {
		t.Fatalf("nil VoxelShape Bounds = (%v, %v)", bMin, bMax)
	}
	nilVS.ForEachPoint(func(Point) bool {
		t.Fatal("nil VoxelShape ForEachPoint should not invoke callback")
		return true
	})
}
