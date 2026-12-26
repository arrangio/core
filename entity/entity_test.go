package entity

import (
	"testing"

	"github.com/arrangio/core/geometry"
	"github.com/arrangio/core/tags"
)

func TestNewEntityDef_NormalizationAndUnwrap(t *testing.T) {
	// zero mask normalizes to `RotNone`; high bits are stripped; nested `*RotatedShape` is unwrapped
	box := geometry.Box{W: 4, H: 2, D: 1}
	rs := geometry.NewRotatedShape(box)
	rs.SetRotation(3)
	rsOuter := geometry.NewRotatedShape(rs)
	rsOuter.SetRotation(5)

	def := NewEntityDef(true, 0, []float64{2.5}, rsOuter, nil)
	if !def.IsStatic || def.RotationMask != geometry.RotNone || !def.boundsInit {
		t.Fatalf("unexpected def flags: static=%v mask=%b init=%v", def.IsStatic, def.RotationMask, def.boundsInit)
	}
	if def.Shape != box {
		t.Fatalf("expected unwrapped Box, got %T", def.Shape)
	}

	defHigh := NewEntityDef(false, geometry.RotationMask(1<<25|1<<3), nil, box, nil)
	if defHigh.RotationMask != geometry.RotationMask(1<<3) {
		t.Fatalf("expected high bits stripped, got %b", defHigh.RotationMask)
	}

	defNil := NewEntityDef(false, geometry.RotAll24, nil, nil, nil)
	if defNil.boundsInit {
		t.Fatal("nil shape should leave boundsInit false")
	}
	var nilRS *geometry.RotatedShape
	if unwrapShape(nilRS) != nil {
		t.Fatal("unwrapShape on typed-nil *RotatedShape must return nil")
	}
}

func TestNewEntity_AndNilDef(t *testing.T) {
	box := geometry.Box{W: 3, H: 2, D: 1}
	defSingle := NewEntityDef(false, geometry.RotationMask(1<<3), nil, box, nil)
	e := NewEntity(defSingle, 42, tags.NewMask(1, 5), geometry.Point64{X: 10, Y: 20, Z: 30})
	if e.GetID() != 42 || !e.State.Placed || e.GetRotation() != 3 {
		t.Fatalf("unexpected entity init: id=%d placed=%v rot=%d", e.GetID(), e.State.Placed, e.GetRotation())
	}
	if e.State.rotatedShape.GetRotation() != 3 {
		t.Fatalf("rotatedShape not synced with initial rotation 3: got %d", e.State.rotatedShape.GetRotation())
	}
	if !e.HasTags(tags.NewMask(1)) || e.HasTags(tags.NewMask(2)) {
		t.Fatal("HasTags mismatch")
	}

	eNilDef := NewEntity(nil, 7, tags.NewMask(), geometry.Point64{X: 1, Y: 2, Z: 3})
	if eNilDef.GetRotation() != 0 || !eNilDef.State.Placed {
		t.Fatalf("unexpected nil-def entity: rot=%d placed=%v", eNilDef.GetRotation(), eNilDef.State.Placed)
	}
}

func TestSetRotation_EnforcesMaskAllows(t *testing.T) {
	box := geometry.Box{W: 4, H: 2, D: 1}

	// RotAxisZ allows 4 rotations including 0; find one disallowed rotation
	var disallowed uint8
	for r := uint8(0); r < 24; r++ {
		if !geometry.RotAxisZ.Allows(r) {
			disallowed = r
			break
		}
	}
	eZ := NewEntity(NewEntityDef(false, geometry.RotAxisZ, nil, box, nil), 1, tags.NewMask(), geometry.Point64{})
	for r := uint8(0); r < 24; r++ {
		if geometry.RotAxisZ.Allows(r) {
			eZ.SetRotation(r)
			if eZ.GetRotation() != r || eZ.State.rotatedShape.GetRotation() != r {
				t.Fatalf("expected allowed rotation %d to succeed", r)
			}
		}
	}
	prev := eZ.GetRotation()
	eZ.SetRotation(disallowed)
	if eZ.GetRotation() != prev {
		t.Fatalf("disallowed rotation %d mutated state from %d to %d", disallowed, prev, eZ.GetRotation())
	}

	// rot >= 24 normalizes to 0 when 0 is allowed
	eZ.SetRotation(24)
	if eZ.GetRotation() != 0 {
		t.Fatalf("rot=24 should normalize to 0, got %d", eZ.GetRotation())
	}

	// single non-zero allowed rotation `1<<3` accepts 3 and rejects 0 / 24
	eFixed := NewEntity(NewEntityDef(false, geometry.RotationMask(1<<3), nil, box, nil), 2, tags.NewMask(), geometry.Point64{})
	eFixed.SetRotation(0)
	if eFixed.GetRotation() != 3 {
		t.Fatalf("single-bit mask must reject disallowed rotation 0, got %d", eFixed.GetRotation())
	}
	eFixed.SetRotation(24)
	if eFixed.GetRotation() != 3 {
		t.Fatalf("single-bit mask must reject rot=24 (->0), got %d", eFixed.GetRotation())
	}
	eFixed.SetRotation(3)
	if eFixed.GetRotation() != 3 {
		t.Fatalf("single-bit mask must accept rotation 3")
	}

	// RotNone rejects rotation 1
	eNone := NewEntity(NewEntityDef(false, geometry.RotNone, nil, box, nil), 3, tags.NewMask(), geometry.Point64{})
	eNone.SetRotation(1)
	if eNone.GetRotation() != 0 {
		t.Fatalf("RotNone must reject rotation 1, got %d", eNone.GetRotation())
	}

	// nil guards
	var nilE *Entity
	nilE.SetRotation(1)
	(&Entity{ID: 9}).SetRotation(1)
}

func TestAsFootprint_SyncAndNoDoubleRotation(t *testing.T) {
	box := geometry.Box{W: 4, H: 2, D: 1}
	e := NewEntity(NewEntityDef(false, geometry.RotAll24, nil, box, nil), 1, tags.NewMask(), geometry.Point64{X: 5, Y: 6, Z: 7})

	// direct mutation of exported `State.Rotation` must still produce synced `AsFootprint()`
	e.State.Rotation = 2
	fp := e.AsFootprint()
	if fp.GetRotation() != 2 {
		t.Fatalf("AsFootprint did not sync State.Rotation=2, got %d", fp.GetRotation())
	}

	// mutating the borrowed footprint must not desync the next `AsFootprint()` call
	fp.SetRotation(5)
	fp2 := e.AsFootprint()
	if fp2.GetRotation() != 2 {
		t.Fatalf("AsFootprint did not resync after external mutation, got %d", fp2.GetRotation())
	}

	// `Rotation >= 24` normalizes to 0
	e.State.Rotation = 24
	if fp0 := e.AsFootprint(); fp0.GetRotation() != 0 {
		t.Fatalf("rot=24 footprint should report 0, got %d", fp0.GetRotation())
	}

	// struct-literal Entity + EntityDef wrapping `*RotatedShape` must not double-rotate
	rs := geometry.NewRotatedShape(box)
	rs.SetRotation(3)
	lit := &Entity{
		ID:    2,
		Def:   &EntityDef{Shape: rs, RotationMask: geometry.RotAll24},
		State: &EntityState{Anchor: geometry.Point64{X: 1, Y: 2, Z: 3}, Rotation: 5, Placed: true},
	}
	litFP := lit.AsFootprint()
	wMin1, wMax1 := litFP.WorldBounds()
	wMin2, wMax2 := lit.WorldBounds()
	if wMin1 != wMin2 || wMax1 != wMax2 {
		t.Fatalf("literal EntityDef(*RotatedShape) mismatch: fp=(%v,%v) wb=(%v,%v)", wMin1, wMax1, wMin2, wMax2)
	}

	// nil / nil-State / nil-Def guards
	var nilE *Entity
	if nilE.AsFootprint() != (geometry.Footprint{}) {
		t.Fatal("nil entity AsFootprint must be zero")
	}
	if (&Entity{}).AsFootprint() != (geometry.Footprint{}) {
		t.Fatal("nil-state entity AsFootprint must be zero")
	}
	noDef := &Entity{State: &EntityState{Anchor: geometry.Point64{X: 9, Y: 8, Z: 7}}}
	if noDef.AsFootprint().Anchor != noDef.State.Anchor || noDef.AsFootprint().Shape != nil {
		t.Fatal("nil-def entity AsFootprint mismatch")
	}
}

func TestEntity_AsFootprintZeroAllocs(t *testing.T) {
	e := NewEntity(NewEntityDef(false, geometry.RotAll24, nil, geometry.Box{W: 4, H: 2, D: 1}, nil), 1, tags.NewMask(), geometry.Point64{})
	for _, rot := range []uint8{0, 3} {
		e.SetRotation(rot)
		allocs := testing.AllocsPerRun(1000, func() {
			_ = e.AsFootprint()
		})
		if allocs != 0 {
			t.Errorf("AsFootprint(rot=%d) allocated %.2f times/op, want 0", rot, allocs)
		}
	}
}

func TestEntity_WorldBoundsBoundsAtAndFacings(t *testing.T) {
	box := geometry.Box{W: 4, H: 2, D: 1}
	facings := geometry.Facings{"front": {X: 1, Y: 0, Z: 0}}
	// single rotation (`!CanRotate()`), yet `WorldFacingAt` must still evaluate caller's `rotation`
	def := NewEntityDef(false, geometry.RotNone, nil, box, &facings)
	e := NewEntity(def, 10, tags.NewMask(), geometry.Point64{X: 5, Y: 6, Z: 7})

	var rotForNegX uint8
	for r := uint8(0); r < 24; r++ {
		if d, ok := e.WorldFacingAt("front", r); ok && d == (geometry.Point64{X: -1, Y: 0, Z: 0}) {
			rotForNegX = r
			break
		}
	}
	if rotForNegX == 0 {
		t.Fatal("expected rotation turning +X facing to -X")
	}
	cur, ok := e.WorldFacing("front")
	if !ok || cur != (geometry.Point64{X: 1, Y: 0, Z: 0}) {
		t.Fatalf("WorldFacing(front) = (%v, %v)", cur, ok)
	}
	if _, ok := e.WorldFacing("missing"); ok {
		t.Fatal("missing marker should return false")
	}

	// cached BoundsAt vs WorldBounds including rot >= 24 fallback
	bMin, bMax := e.BoundsAt(geometry.Point64{X: 5, Y: 6, Z: 7}, 24)
	wMin, wMax := e.WorldBounds()
	if bMin != wMin || bMax != wMax {
		t.Fatalf("BoundsAt(24)=(%v,%v) != WorldBounds=(%v,%v)", bMin, bMax, wMin, wMax)
	}
	e.State.Rotation = 24
	if wbMin, wbMax := e.WorldBounds(); wbMin != wMin || wbMax != wMax {
		t.Fatalf("WorldBounds with rot=24 mismatched: (%v,%v)", wbMin, wbMax)
	}

	// fallback bounds when `Def.Shape == nil`
	noShape := &Entity{Def: &EntityDef{}, State: &EntityState{Anchor: geometry.Point64{X: 3, Y: 4, Z: 5}}}
	if nsMin, nsMax := noShape.WorldBounds(); nsMin != noShape.State.Anchor || nsMax != noShape.State.Anchor {
		t.Fatalf("nil-shape WorldBounds = (%v,%v), want anchor", nsMin, nsMax)
	}

	// nil receiver / nil Def / nil State guards
	var nilE *Entity
	if nilE.GetID() != 0 || nilE.GetRotation() != 0 || nilE.HasTags(tags.NewMask()) {
		t.Fatal("nil entity accessor guard failed")
	}
	if _, ok := nilE.WorldFacing("front"); ok {
		t.Fatal("nil entity WorldFacing should return false")
	}
	if _, ok := nilE.WorldFacingAt("front", 0); ok {
		t.Fatal("nil entity WorldFacingAt should return false")
	}
	if m1, m2 := nilE.WorldBounds(); m1 != (geometry.Point64{}) || m2 != (geometry.Point64{}) {
		t.Fatalf("nil entity WorldBounds = (%v,%v)", m1, m2)
	}
	pt := geometry.Point64{X: 2, Y: 3, Z: 4}
	if m1, m2 := nilE.BoundsAt(pt, 0); m1 != pt || m2 != pt {
		t.Fatalf("nil entity BoundsAt = (%v,%v), want %v", m1, m2, pt)
	}
	noDef := &Entity{State: &EntityState{Anchor: pt}}
	if m1, m2 := noDef.WorldBounds(); m1 != pt || m2 != pt {
		t.Fatalf("nil-def entity WorldBounds = (%v,%v), want %v", m1, m2, pt)
	}
}

func TestBuildTestEntity(t *testing.T) {
	e := BuildTestEntity(TestEntity{
		ID:       5,
		Anchor:   geometry.Point64{X: 1, Y: 2, Z: 3},
		Tags:     []int{0, 2},
		Rotation: 24,
	})
	if e.ID != 5 || e.GetRotation() != 0 || !e.HasTags(tags.NewMask(0, 2)) {
		t.Fatalf("unexpected BuildTestEntity result: %+v", e)
	}
	bMin, bMax := e.WorldBounds()
	if bMax.Sub(bMin) != (geometry.Point64{X: 1, Y: 1, Z: 1}) {
		t.Fatalf("default BuildTestEntity size = %v, want {1 1 1}", bMax.Sub(bMin))
	}
	eRot := BuildTestEntity(TestEntity{
		ID:       6,
		W:        4,
		H:        2,
		D:        3,
		Rotation: 1,
	})
	if eRot.GetRotation() != 1 || eRot.State.rotatedShape.GetRotation() != 1 {
		t.Fatalf("BuildTestEntity rotation not synced: %d / %d", eRot.GetRotation(), eRot.State.rotatedShape.GetRotation())
	}
}
