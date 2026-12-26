package geometry

import (
	"math"
	"testing"
)

func TestBoundsCenterTranslationInvariance(t *testing.T) {
	baseMin := Point64{X: 0, Y: 0, Z: 0}
	baseMax := Point64{X: 3, Y: 4, Z: 5}
	baseCenter := BoundsCenter(baseMin, baseMax)
	if baseCenter != (Point64{X: 1, Y: 2, Z: 2}) {
		t.Fatalf("base center = %v, want {1 2 2}", baseCenter)
	}

	shifts := []Point64{
		{X: -2, Y: -3, Z: -1},
		{X: -100, Y: 50, Z: -7},
		{X: math.MaxInt64 - 10, Y: math.MinInt64 + 10, Z: 0},
	}

	for _, s := range shifts {
		shiftedMin := Point64{X: baseMin.X + s.X, Y: baseMin.Y + s.Y, Z: baseMin.Z + s.Z}
		shiftedMax := Point64{X: baseMax.X + s.X, Y: baseMax.Y + s.Y, Z: baseMax.Z + s.Z}
		got := BoundsCenter(shiftedMin, shiftedMax)
		want := Point64{X: baseCenter.X + s.X, Y: baseCenter.Y + s.Y, Z: baseCenter.Z + s.Z}
		if got != want {
			t.Errorf("shift %v: BoundsCenter() = %v, want %v", s, got, want)
		}
	}
}

func TestBoundsCenterNoOverflow(t *testing.T) {
	const big = int64(5_000_000_000_000_000_000)
	got := BoundsCenter(Point64{X: -big, Y: math.MinInt64, Z: 0}, Point64{X: big, Y: math.MaxInt64, Z: math.MaxInt64})
	want := Point64{X: 0, Y: -1, Z: math.MaxInt64 / 2}
	if got != want {
		t.Fatalf("BoundsCenter overflow case = %v, want %v", got, want)
	}
}

func TestPointAndBounds64Helpers(t *testing.T) {
	p := Point{X: 1, Y: 2, Z: 3}.Add(Point{X: 4, Y: -1, Z: 2})
	if p != (Point{X: 5, Y: 1, Z: 5}) {
		t.Fatalf("Point.Add = %v", p)
	}
	if p.Sub(Point{X: 2, Y: 1, Z: 5}) != (Point{X: 3, Y: 0, Z: 0}) {
		t.Fatalf("Point.Sub mismatch")
	}

	p64 := Point64{X: 10, Y: 20, Z: 30}.Add(Point64{X: -5, Y: 1, Z: 2})
	if p64 != (Point64{X: 5, Y: 21, Z: 32}) {
		t.Fatalf("Point64.Add = %v", p64)
	}
	if p64.Sub(Point64{X: 5, Y: 1, Z: 2}) != (Point64{X: 0, Y: 20, Z: 30}) {
		t.Fatalf("Point64.Sub mismatch")
	}

	a := Bounds64{Min: Point64{0, 0, 0}, Max: Point64{10, 10, 10}}
	b := Bounds64{Min: Point64{5, 5, 5}, Max: Point64{15, 12, 8}}
	empty := Bounds64{Min: Point64{5, 5, 5}, Max: Point64{5, 10, 10}}

	if a.IsEmpty() || !empty.IsEmpty() {
		t.Fatal("IsEmpty mismatch")
	}
	if a.Size() != (Point64{10, 10, 10}) || empty.Size() != (Point64{0, 5, 5}) {
		t.Fatalf("Size mismatch: a=%v empty=%v", a.Size(), empty.Size())
	}
	inv := Bounds64{Min: Point64{10, 10, 10}, Max: Point64{5, 4, 3}}
	if !inv.IsEmpty() || inv.Size() != (Point64{0, 0, 0}) {
		t.Fatalf("inverted bounds mismatch: empty=%v size=%v", inv.IsEmpty(), inv.Size())
	}
	if a.Center() != BoundsCenter(a.Min, a.Max) {
		t.Fatalf("Center() = %v, want %v", a.Center(), BoundsCenter(a.Min, a.Max))
	}
	if !a.Contains(Point64{0, 0, 0}) ||
		a.Contains(Point64{-1, 0, 0}) || a.Contains(Point64{10, 0, 0}) ||
		a.Contains(Point64{0, -1, 0}) || a.Contains(Point64{0, 10, 0}) ||
		a.Contains(Point64{0, 0, -1}) || a.Contains(Point64{0, 0, 10}) {
		t.Fatal("Contains half-open check failed")
	}
	if !a.Overlaps(b) || a.Overlaps(empty) || empty.Overlaps(a) {
		t.Fatal("Overlaps mismatch")
	}
	if a.Overlaps(Bounds64{Min: Point64{10, 0, 0}, Max: Point64{20, 10, 10}}) ||
		a.Overlaps(Bounds64{Min: Point64{-10, 0, 0}, Max: Point64{0, 10, 10}}) ||
		a.Overlaps(Bounds64{Min: Point64{0, 10, 0}, Max: Point64{10, 20, 10}}) ||
		a.Overlaps(Bounds64{Min: Point64{0, -10, 0}, Max: Point64{10, 0, 10}}) ||
		a.Overlaps(Bounds64{Min: Point64{0, 0, 10}, Max: Point64{10, 10, 20}}) ||
		a.Overlaps(Bounds64{Min: Point64{0, 0, -10}, Max: Point64{10, 10, 0}}) {
		t.Fatal("touching half-open boxes must not overlap")
	}
	if got := a.Intersection(b); got != (Bounds64{Min: Point64{5, 5, 5}, Max: Point64{10, 10, 8}}) {
		t.Fatalf("Intersection = %+v", got)
	}
	if got := a.Intersection(empty); got != (Bounds64{}) {
		t.Fatalf("disjoint Intersection = %+v", got)
	}
	if got := a.Union(b); got != (Bounds64{Min: Point64{0, 0, 0}, Max: Point64{15, 12, 10}}) {
		t.Fatalf("Union = %+v", got)
	}
	if a.Union(empty) != a || empty.Union(b) != b {
		t.Fatal("Union with empty failed")
	}
}
