package collision

import (
	"testing"

	"github.com/arrangio/core/geometry"
)

func TestCheckCollision(t *testing.T) {
	// cube 2 x 2 x 2
	box := geometry.Box{W: 2, H: 2, D: 2}

	objA := &geometry.Footprint{
		Anchor: geometry.Point64{X: 0, Y: 0, Z: 0},
		Shape:  box,
	}

	objB := &geometry.Footprint{
		Anchor: geometry.Point64{X: 1, Y: 0, Z: 0}, // overlaps with A
		Shape:  box,
	}

	objC := &geometry.Footprint{
		Anchor: geometry.Point64{X: 10, Y: 10, Z: 10}, // too far
		Shape:  box,
	}

	t.Run("Should detect collision", func(t *testing.T) {
		if !CheckCollision(objA, objB) {
			t.Error("Collision between A and B was not detected")
		}
	})

	t.Run("Should not detect collision", func(t *testing.T) {
		if CheckCollision(objA, objC) {
			t.Error("Collision between A and C detected, but should not have")
		}
	})

	t.Run("Should not detect collision for 0-volume box", func(t *testing.T) {
		box0 := geometry.Box{W: 0, H: 0, D: 0}
		fp0 := &geometry.Footprint{
			Anchor: geometry.Point64{X: 1, Y: 1, Z: 1},
			Shape:  box0,
		}
		if CheckCollision(objA, fp0) {
			t.Error("Collision between box and 0-volume box detected, but should not have")
		}
		if CheckCollision(fp0, objA) {
			t.Error("Collision between 0-volume box and box detected, but should not have")
		}
	})
}

func TestVoxelShapeCollision(t *testing.T) {
	// two L-shaped objects
	lShape := []geometry.Point{
		{X: 0, Y: 0, Z: 0},
		{X: 1, Y: 0, Z: 0},
		{X: 0, Y: 1, Z: 0},
	}

	shapeA := geometry.NewVoxelShape(lShape)
	shapeB := geometry.NewVoxelShape(lShape)

	objA := &geometry.Footprint{
		Anchor: geometry.Point64{X: 0, Y: 0, Z: 0},
		Shape:  shapeA,
	}

	t.Run("Collision with itself", func(t *testing.T) {
		targetB := &geometry.Footprint{
			Anchor: geometry.Point64{X: 0, Y: 0, Z: 0},
			Shape:  shapeB,
		}
		if !CheckCollision(objA, targetB) {
			t.Error("VoxelShape should collide with itself at same position")
		}
	})

	t.Run("Collision at offset", func(t *testing.T) {
		// move objects B to offset (1, 0, 0)
		// should collide at (0 ,0, 0)
		targetB := &geometry.Footprint{
			Anchor: geometry.Point64{X: 1, Y: 0, Z: 0},
			Shape:  shapeB,
		}
		if !CheckCollision(objA, targetB) {
			t.Error("VoxelShape should collide when shifted")
		}
	})

	t.Run("No collision", func(t *testing.T) {
		targetB := &geometry.Footprint{
			Anchor: geometry.Point64{X: 10, Y: 10, Z: 10},
			Shape:  shapeB,
		}
		if CheckCollision(objA, targetB) {
			t.Error("VoxelShape should not collide when far away")
		}
	})
}

type customVoxelStub struct {
	pts []geometry.Point
	min geometry.Point
	max geometry.Point
}

func newCustomVoxelStub(pts []geometry.Point) *customVoxelStub {
	minPt, maxPt := pts[0], pts[0]
	for _, p := range pts[1:] {
		minPt.X = min(minPt.X, p.X)
		minPt.Y = min(minPt.Y, p.Y)
		minPt.Z = min(minPt.Z, p.Z)
		maxPt.X = max(maxPt.X, p.X)
		maxPt.Y = max(maxPt.Y, p.Y)
		maxPt.Z = max(maxPt.Z, p.Z)
	}
	return &customVoxelStub{
		pts: pts,
		min: minPt,
		max: geometry.Point{X: maxPt.X + 1, Y: maxPt.Y + 1, Z: maxPt.Z + 1},
	}
}

func (c *customVoxelStub) Contains(lx, ly, lz int16) bool {
	for _, p := range c.pts {
		if p.X == lx && p.Y == ly && p.Z == lz {
			return true
		}
	}
	return false
}

func (c *customVoxelStub) Bounds() (geometry.Point, geometry.Point) { return c.min, c.max }

func (c *customVoxelStub) ForEachPoint(fn func(geometry.Point) bool) {
	for _, p := range c.pts {
		if !fn(p) {
			return
		}
	}
}

func TestCheckCollision_NilAndTypedNilGuards(t *testing.T) {
	valid := &geometry.Footprint{Shape: geometry.Box{W: 2, H: 2, D: 2}}
	var nilBox *geometry.Box
	var nilVS *geometry.VoxelShape
	var nilRS *geometry.RotatedShape

	bad := []*geometry.Footprint{
		nil,
		{Shape: nil},
		{Shape: nilBox},
		{Shape: nilVS},
		{Shape: nilRS},
		{Shape: geometry.NewRotatedShape(nil)},
		{Shape: geometry.NewRotatedShape(nilVS)},
	}
	for i, fp := range bad {
		if CheckCollision(fp, valid) || CheckCollision(valid, fp) {
			t.Fatalf("bad footprint %d should not collide", i)
		}
	}
}

func TestCheckCollision_HalfOpenTouchingAndNegativeBox(t *testing.T) {
	base := &geometry.Footprint{Shape: geometry.Box{W: 4, H: 4, D: 4}}
	offsets := []geometry.Point64{
		{X: 4, Y: 0, Z: 0},
		{X: -4, Y: 0, Z: 0},
		{X: 0, Y: 4, Z: 0},
		{X: 0, Y: -4, Z: 0},
		{X: 0, Y: 0, Z: 4},
		{X: 0, Y: 0, Z: -4},
	}
	for _, off := range offsets {
		other := &geometry.Footprint{Anchor: off, Shape: geometry.Box{W: 4, H: 4, D: 4}}
		if CheckCollision(base, other) {
			t.Fatalf("touching boxes at offset %v must not collide", off)
		}
	}

	neg := &geometry.Footprint{Shape: geometry.Box{W: -2, H: 4, D: 4}}
	if CheckCollision(base, neg) || CheckCollision(neg, base) {
		t.Fatal("negative-dimension box must not collide")
	}
}

func TestCheckCollision_BoxVariantsAndSymmetry(t *testing.T) {
	boxVal := geometry.Box{W: 4, H: 2, D: 2}
	boxPtr := &geometry.Box{W: 4, H: 2, D: 2}
	rotBox := geometry.NewRotatedShape(boxVal)
	rotBox.SetRotation(1)

	shapes := []geometry.Shape{boxVal, boxPtr, rotBox}
	for _, sa := range shapes {
		for _, sb := range shapes {
			fa := &geometry.Footprint{Shape: sa}
			fbHit := &geometry.Footprint{Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}, Shape: sb}
			fbMiss := &geometry.Footprint{Anchor: geometry.Point64{X: 20, Y: 0, Z: 0}, Shape: sb}
			if !CheckCollision(fa, fbHit) {
				t.Fatalf("expected hit for (%T, %T)", sa, sb)
			}
			if CheckCollision(fa, fbMiss) {
				t.Fatalf("expected miss for (%T, %T)", sa, sb)
			}
		}
	}
}

func TestCheckCollision_SparseAndRotatedVoxelShapes(t *testing.T) {
	sparse := geometry.NewVoxelShape([]geometry.Point{
		{X: -500, Y: -500, Z: -500},
		{X: 500, Y: 500, Z: 500},
	})
	rotSparse := geometry.NewRotatedShape(sparse)
	rotSparse.SetRotation(3)

	// compute one rotated point so we can test an exact hit on the rotated shape
	var hitPt geometry.Point
	rotSparse.ForEachPoint(func(p geometry.Point) bool {
		hitPt = p
		return false
	})

	fpSparse := &geometry.Footprint{Shape: sparse}
	fpSparseHit := &geometry.Footprint{Shape: sparse}
	fpSparseMiss := &geometry.Footprint{Anchor: geometry.Point64{X: 1, Y: 0, Z: 0}, Shape: sparse}
	fpRot := &geometry.Footprint{Shape: rotSparse}
	fpRotMiss := &geometry.Footprint{Anchor: geometry.Point64{X: 1, Y: 0, Z: 0}, Shape: rotSparse}
	fpBoxAtVoid := &geometry.Footprint{Anchor: geometry.Point64{X: -10, Y: -10, Z: -10}, Shape: geometry.Box{W: 20, H: 20, D: 20}}
	fpBoxAtHit := &geometry.Footprint{Anchor: geometry.Point64{X: int64(hitPt.X), Y: int64(hitPt.Y), Z: int64(hitPt.Z)}, Shape: geometry.Box{W: 1, H: 1, D: 1}}

	rotBox := geometry.NewRotatedShape(geometry.Box{W: 20, H: 20, D: 20})
	rotBox.SetRotation(2)
	fpRotBoxAtVoid := &geometry.Footprint{Anchor: geometry.Point64{X: -10, Y: -10, Z: -10}, Shape: rotBox}

	cases := []struct {
		name string
		a, b *geometry.Footprint
		want bool
	}{
		{"sparse vs sparse hit", fpSparse, fpSparseHit, true},
		{"sparse vs sparse miss", fpSparse, fpSparseMiss, false},
		{"rotated sparse vs rotated sparse hit", fpRot, fpRot, true},
		{"rotated sparse vs rotated sparse miss", fpRot, fpRotMiss, false},
		{"sparse vs rotated sparse miss", fpSparse, fpRotMiss, false},
		{"box in sparse void", fpBoxAtVoid, fpSparse, false},
		{"sparse vs box in void", fpSparse, fpBoxAtVoid, false},
		{"rotated box in rotated sparse void", fpRotBoxAtVoid, fpRot, false},
		{"rotated sparse vs box exact hit", fpRot, fpBoxAtHit, true},
	}

	for _, tc := range cases {
		if got := CheckCollision(tc.a, tc.b); got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
		if got := CheckCollision(tc.b, tc.a); got != tc.want {
			t.Errorf("%s (swapped): got %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestCheckCollision_DenseVolumeScanAndCustomShapes(t *testing.T) {
	// solid 4x4x4 voxel cube (`PointCount == 64`); small overlap has `volInter == 1 < 64`
	var pts []geometry.Point
	for z := int16(0); z < 4; z++ {
		for y := int16(0); y < 4; y++ {
			for x := int16(0); x < 4; x++ {
				pts = append(pts, geometry.Point{X: x, Y: y, Z: z})
			}
		}
	}
	dense := geometry.NewVoxelShape(pts)
	// hollow corner voxel at (3,3,3) removed so a 1x1x1 intersection there misses
	hollowPts := pts[:len(pts)-1]
	hollow := geometry.NewVoxelShape(hollowPts)

	fpDense := &geometry.Footprint{Shape: dense}
	fpHollow := &geometry.Footprint{Shape: hollow}
	fpCorner := &geometry.Footprint{Anchor: geometry.Point64{X: 3, Y: 3, Z: 3}, Shape: geometry.Box{W: 1, H: 1, D: 1}}
	fpSmallHit := &geometry.Footprint{Anchor: geometry.Point64{X: 3, Y: 3, Z: 2}, Shape: dense}
	fpSmallMiss := &geometry.Footprint{Anchor: geometry.Point64{X: 3, Y: 3, Z: 3}, Shape: hollow}

	if !CheckCollision(fpDense, fpCorner) || CheckCollision(fpHollow, fpCorner) {
		t.Fatal("dense box volume-scan branch failed")
	}
	if !CheckCollision(fpDense, fpSmallHit) || CheckCollision(fpHollow, fpSmallMiss) {
		t.Fatal("dense voxel-voxel volume-scan branch failed")
	}

	// test smaller-point-count selection when A has more points than B
	smallVS := geometry.NewVoxelShape([]geometry.Point{{X: 0, Y: 0, Z: 0}, {X: 2, Y: 0, Z: 0}})
	fpSmallVS := &geometry.Footprint{Anchor: geometry.Point64{X: 1, Y: 0, Z: 0}, Shape: smallVS}
	if !CheckCollision(fpDense, fpSmallVS) || !CheckCollision(fpSmallVS, fpDense) {
		t.Fatal("asymmetric voxel point-count branch failed")
	}

	// custom Shape implementations (fallback `Contains` scan)
	customA := &geometry.Footprint{Shape: newCustomVoxelStub([]geometry.Point{{X: 0, Y: 0, Z: 0}, {X: 2, Y: 2, Z: 2}})}
	customB := &geometry.Footprint{Anchor: geometry.Point64{X: 2, Y: 2, Z: 2}, Shape: newCustomVoxelStub([]geometry.Point{{X: 0, Y: 0, Z: 0}})}
	customMiss := &geometry.Footprint{Anchor: geometry.Point64{X: 1, Y: 1, Z: 1}, Shape: newCustomVoxelStub([]geometry.Point{{X: 0, Y: 0, Z: 0}})}

	if !CheckCollision(customA, customB) || !CheckCollision(customB, customA) {
		t.Fatal("custom-custom collision hit failed")
	}
	if CheckCollision(customA, customMiss) || CheckCollision(customMiss, customA) {
		t.Fatal("custom-custom collision miss failed")
	}
	// custom vs box hit and miss
	if !CheckCollision(customA, &geometry.Footprint{Shape: geometry.Box{W: 1, H: 1, D: 1}}) {
		t.Fatal("custom vs box hit failed")
	}
	if CheckCollision(customA, &geometry.Footprint{Anchor: geometry.Point64{X: 1, Y: 1, Z: 1}, Shape: geometry.Box{W: 1, H: 1, D: 1}}) {
		t.Fatal("custom vs box miss failed")
	}
}

func TestCheckCollision_ZeroAllocs(t *testing.T) {
	boxA := &geometry.Footprint{Shape: geometry.Box{W: 4, H: 4, D: 4}}
	boxB := &geometry.Footprint{Anchor: geometry.Point64{X: 2, Y: 0, Z: 0}, Shape: geometry.Box{W: 4, H: 4, D: 4}}
	vs := geometry.NewVoxelShape([]geometry.Point{{X: 0, Y: 0, Z: 0}, {X: 3, Y: 0, Z: 0}})
	fpVS := &geometry.Footprint{Shape: vs}
	fpVS2 := &geometry.Footprint{Anchor: geometry.Point64{X: 3, Y: 0, Z: 0}, Shape: vs}

	cases := []struct {
		name string
		a, b *geometry.Footprint
	}{
		{"box-box", boxA, boxB},
		{"box-voxel", boxA, fpVS},
		{"voxel-voxel", fpVS, fpVS2},
	}
	for _, tc := range cases {
		allocs := testing.AllocsPerRun(1000, func() {
			_ = CheckCollision(tc.a, tc.b)
		})
		if allocs != 0 {
			t.Errorf("%s allocated %.2f times/op, want 0", tc.name, allocs)
		}
	}
}

func TestCheckCollision_Asymmetric3DOffsets(t *testing.T) {
	// 1. sparse VoxelShape vs VoxelShape with distinct non-zero offsets on all 3 axes
	shapeA := geometry.NewVoxelShape([]geometry.Point{
		{X: 0, Y: 0, Z: 0},
		{X: 10, Y: 10, Z: 10},
	})
	shapeB := geometry.NewVoxelShape([]geometry.Point{
		{X: 0, Y: 0, Z: 0},
		{X: 4, Y: 6, Z: 8},
		{X: 12, Y: 12, Z: 12},
	})
	fpA := &geometry.Footprint{Anchor: geometry.Point64{X: 3, Y: 5, Z: 7}, Shape: shapeA}
	fpB := &geometry.Footprint{Anchor: geometry.Point64{X: 9, Y: 9, Z: 9}, Shape: shapeB}

	if !CheckCollision(fpA, fpB) || !CheckCollision(fpB, fpA) {
		t.Fatal("expected collision at world point (13, 15, 17)")
	}
	for _, d := range []geometry.Point64{
		{X: 1, Y: 0, Z: 0},
		{X: -1, Y: 0, Z: 0},
		{X: 0, Y: 1, Z: 0},
		{X: 0, Y: -1, Z: 0},
		{X: 0, Y: 0, Z: 1},
		{X: 0, Y: 0, Z: -1},
	} {
		shifted := &geometry.Footprint{Anchor: fpB.Anchor.Add(d), Shape: shapeB}
		if CheckCollision(fpA, shifted) || CheckCollision(shifted, fpA) {
			t.Fatalf("unexpected collision after shift %v", d)
		}
	}

	// 2. rotated sparse VoxelShape vs VoxelShape (hits fallback `src.ForEachPoint` branch)
	rotA := geometry.NewRotatedShape(shapeA)
	rotA.SetRotation(3)
	var rotPts []geometry.Point
	rotA.ForEachPoint(func(p geometry.Point) bool {
		rotPts = append(rotPts, p)
		return true
	})
	anchorRotA := geometry.Point64{X: 3, Y: 5, Z: 7}
	targetPt := geometry.Point{X: 4, Y: 6, Z: 8}
	anchorB2 := geometry.Point64{
		X: anchorRotA.X + int64(rotPts[1].X) - int64(targetPt.X),
		Y: anchorRotA.Y + int64(rotPts[1].Y) - int64(targetPt.Y),
		Z: anchorRotA.Z + int64(rotPts[1].Z) - int64(targetPt.Z),
	}
	fpRotA := &geometry.Footprint{Anchor: anchorRotA, Shape: rotA}
	fpB2 := &geometry.Footprint{Anchor: anchorB2, Shape: shapeB}
	if !CheckCollision(fpRotA, fpB2) || !CheckCollision(fpB2, fpRotA) {
		t.Fatal("expected rotated sparse collision")
	}
	for _, d := range []geometry.Point64{
		{X: 1, Y: 0, Z: 0},
		{X: 0, Y: 1, Z: 0},
		{X: 0, Y: 0, Z: 1},
	} {
		shifted := &geometry.Footprint{Anchor: fpB2.Anchor.Add(d), Shape: shapeB}
		if CheckCollision(fpRotA, shifted) || CheckCollision(shifted, fpRotA) {
			t.Fatalf("unexpected rotated sparse collision after shift %v", d)
		}
	}

	// 3. dense volume-scan branch with 3x3x3 overlap and hit only at the far corner (tests `bx++`, `by++`, `bz++`)
	customA := &geometry.Footprint{
		Anchor: geometry.Point64{X: 0, Y: 0, Z: 0},
		Shape:  newCustomVoxelStub([]geometry.Point{{X: 0, Y: 0, Z: 0}, {X: 4, Y: 5, Z: 6}}),
	}
	customB := &geometry.Footprint{
		Anchor: geometry.Point64{X: 2, Y: 3, Z: 4},
		Shape:  newCustomVoxelStub([]geometry.Point{{X: 0, Y: 0, Z: 0}, {X: 2, Y: 2, Z: 2}, {X: 5, Y: 5, Z: 5}}),
	}
	if !CheckCollision(customA, customB) || !CheckCollision(customB, customA) {
		t.Fatal("expected far-corner hit in 3x3x3 volume scan")
	}
	customBMiss := &geometry.Footprint{
		Anchor: customB.Anchor,
		Shape:  newCustomVoxelStub([]geometry.Point{{X: 0, Y: 0, Z: 0}, {X: 5, Y: 5, Z: 5}}),
	}
	if CheckCollision(customA, customBMiss) || CheckCollision(customBMiss, customA) {
		t.Fatal("unexpected hit in 3x3x3 volume scan")
	}

	// 4. degenerate zero-height and zero-depth boxes
	validBox := &geometry.Footprint{Shape: geometry.Box{W: 4, H: 4, D: 4}}
	for _, b := range []geometry.Box{{W: 4, H: 0, D: 4}, {W: 4, H: 4, D: 0}} {
		fpDeg := &geometry.Footprint{Shape: b}
		if CheckCollision(validBox, fpDeg) || CheckCollision(fpDeg, validBox) {
			t.Fatalf("degenerate box %+v must not collide", b)
		}
	}

	// 5. local bounds axis boundaries in `shapeOverlapsLocalBounds`
	midSparse := geometry.NewVoxelShape([]geometry.Point{
		{X: 0, Y: 0, Z: 0},
		{X: 5, Y: 5, Z: 5},
		{X: 10, Y: 10, Z: 10},
	})
	rotMid := geometry.NewRotatedShape(midSparse)
	rotMid.SetRotation(5)
	var midRotPt geometry.Point
	i := 0
	rotMid.ForEachPoint(func(p geometry.Point) bool {
		if i == 1 {
			midRotPt = p
			return false
		}
		i++
		return true
	})

	for _, tc := range []struct {
		name string
		s    geometry.Shape
		pt   geometry.Point64
	}{
		{"voxel", midSparse, geometry.Point64{X: 5, Y: 5, Z: 5}},
		{"rotated", rotMid, geometry.Point64{X: int64(midRotPt.X), Y: int64(midRotPt.Y), Z: int64(midRotPt.Z)}},
	} {
		fpShape := &geometry.Footprint{Shape: tc.s}
		probeHit := &geometry.Footprint{Anchor: tc.pt, Shape: geometry.Box{W: 1, H: 1, D: 1}}
		if !CheckCollision(fpShape, probeHit) || !CheckCollision(probeHit, fpShape) {
			t.Fatalf("%s probe hit failed at %v", tc.name, tc.pt)
		}
		for _, d := range []geometry.Point64{
			{X: -1, Y: 0, Z: 0},
			{X: 1, Y: 0, Z: 0},
			{X: 0, Y: -1, Z: 0},
			{X: 0, Y: 1, Z: 0},
			{X: 0, Y: 0, Z: -1},
			{X: 0, Y: 0, Z: 1},
		} {
			probeMiss := &geometry.Footprint{Anchor: tc.pt.Add(d), Shape: geometry.Box{W: 1, H: 1, D: 1}}
			if CheckCollision(fpShape, probeMiss) || CheckCollision(probeMiss, fpShape) {
				t.Fatalf("%s probe unexpectedly hit at offset %v", tc.name, d)
			}
		}
	}
}
