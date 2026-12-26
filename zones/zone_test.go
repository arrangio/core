package zones

import (
	"testing"

	"github.com/arrangio/core/geometry"
	"github.com/arrangio/core/tags"
)

func TestNewBoxZoneAndValidation(t *testing.T) {
	if _, err := NewBoxZone(1, "bad", geometry.Point64{}, -1, 2, 3, tags.NewMask()); err == nil {
		t.Fatal("expected error for negative zone dimensions")
	}

	z, err := NewBoxZone(10, "aisle", geometry.Point64{X: 10, Y: 20, Z: 30}, 5, 6, 7, tags.NewMask(1, 3))
	if err != nil {
		t.Fatalf("NewBoxZone: %v", err)
	}
	if z.GetID() != 10 || z.Name != "aisle" {
		t.Fatalf("unexpected zone metadata: id=%d name=%q", z.GetID(), z.Name)
	}
	bMin, bMax := z.WorldBounds()
	if bMin != (geometry.Point64{X: 10, Y: 20, Z: 30}) || bMax != (geometry.Point64{X: 15, Y: 26, Z: 37}) {
		t.Fatalf("WorldBounds() = (%v, %v)", bMin, bMax)
	}
	if !z.HasTags(tags.NewMask()) || !z.HasTags(tags.NewMask(1)) || z.HasTags(tags.NewMask(2)) {
		t.Fatal("HasTags mismatch")
	}
	if !z.ContainsPoint(geometry.Point64{X: 10, Y: 20, Z: 30}) ||
		!z.ContainsPoint(geometry.Point64{X: 14, Y: 25, Z: 36}) ||
		z.ContainsPoint(geometry.Point64{X: 15, Y: 20, Z: 30}) ||
		z.ContainsPoint(geometry.Point64{X: 10, Y: 26, Z: 30}) ||
		z.ContainsPoint(geometry.Point64{X: 10, Y: 20, Z: 37}) ||
		z.ContainsPoint(geometry.Point64{X: 9, Y: 20, Z: 30}) {
		t.Fatal("ContainsPoint half-open check failed")
	}
}

func TestNewZoneVoxelAndNilGuards(t *testing.T) {
	vs := geometry.NewVoxelShape([]geometry.Point{{X: 0, Y: 0, Z: 0}, {X: 2, Y: 0, Z: 0}})
	z := NewZone(3, "l-zone", geometry.Point64{X: 100, Y: 0, Z: 0}, vs, tags.NewMask(4))
	if !z.ContainsPoint(geometry.Point64{X: 100, Y: 0, Z: 0}) ||
		!z.ContainsPoint(geometry.Point64{X: 102, Y: 0, Z: 0}) ||
		z.ContainsPoint(geometry.Point64{X: 101, Y: 0, Z: 0}) {
		t.Fatal("voxel zone ContainsPoint mismatch")
	}

	nilShapeZone := &Zone{ID: 7, Footprint: geometry.Footprint{Anchor: geometry.Point64{X: 5, Y: 6, Z: 7}}}
	if m1, m2 := nilShapeZone.WorldBounds(); m1 != nilShapeZone.Footprint.Anchor || m2 != nilShapeZone.Footprint.Anchor {
		t.Fatalf("nil-shape WorldBounds = (%v, %v), want anchor", m1, m2)
	}

	var nilZ *Zone
	if nilZ.GetID() != 0 || nilZ.HasTags(tags.NewMask()) || nilZ.ContainsPoint(geometry.Point64{}) {
		t.Fatal("nil Zone guard failed")
	}
	if m1, m2 := nilZ.WorldBounds(); m1 != (geometry.Point64{}) || m2 != (geometry.Point64{}) {
		t.Fatalf("nil Zone WorldBounds = (%v, %v)", m1, m2)
	}
}

func TestBuildTestZone(t *testing.T) {
	z := BuildTestZone(TestZone{
		ID:     1,
		Name:   "default",
		Anchor: geometry.Point64{X: 2, Y: 3, Z: 4},
		Tags:   []int{0, 5},
	})
	bMin, bMax := z.WorldBounds()
	if bMax.Sub(bMin) != (geometry.Point64{X: 1, Y: 1, Z: 1}) || !z.HasTags(tags.NewMask(0, 5)) {
		t.Fatalf("unexpected default BuildTestZone: (%v, %v) tags=%s", bMin, bMax, z.Tags)
	}

	zCustom := BuildTestZone(TestZone{ID: 2, W: 4, H: 5, D: 6})
	cMin, cMax := zCustom.WorldBounds()
	if cMax.Sub(cMin) != (geometry.Point64{X: 4, Y: 5, Z: 6}) {
		t.Fatalf("unexpected custom BuildTestZone size: %v", cMax.Sub(cMin))
	}
}
