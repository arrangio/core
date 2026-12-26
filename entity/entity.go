package entity

import (
	"github.com/arrangio/core/geometry"
	"github.com/arrangio/core/tags"
)

func unwrapShape(s geometry.Shape) geometry.Shape {
	for {
		rs, ok := s.(*geometry.RotatedShape)
		if !ok {
			return s
		}
		if rs == nil {
			return nil
		}
		s = rs.Unwrap()
	}
}

// `EntityDef` holds the immutable definition of an entity
type EntityDef struct {
	IsStatic      bool
	RotationMask  geometry.RotationMask
	Props         []float64
	Shape         geometry.Shape
	Facings       *geometry.Facings
	rotatedBounds [24][2]geometry.Point
	boundsInit    bool
}

func (d *EntityDef) initRotatedBounds() {
	if d == nil || d.Shape == nil {
		return
	}
	for r := uint8(0); r < 24; r++ {
		minPt, maxPt := geometry.GetRotatedBounds(d.Shape, r)
		d.rotatedBounds[r][0] = minPt
		d.rotatedBounds[r][1] = maxPt
	}
	d.boundsInit = true
}

// `NewEntityDef` creates a shared `EntityDef` with normalized `rotationMask` and cached rotated bounds
func NewEntityDef(isStatic bool, rotationMask geometry.RotationMask, props []float64, shape geometry.Shape, facings *geometry.Facings) *EntityDef {
	shape = unwrapShape(shape)
	def := &EntityDef{
		IsStatic:     isStatic,
		RotationMask: rotationMask.Normalize(),
		Props:        props,
		Shape:        shape,
		Facings:      facings,
	}
	def.initRotatedBounds()
	return def
}

// `EntityState` holds the mutable state of an entity
type EntityState struct {
	Anchor       geometry.Point64
	Rotation     uint8
	Placed       bool
	rotatedShape geometry.RotatedShape
}

// `Entity` binds a shared `EntityDef` archetype to entity-specific state
type Entity struct {
	ID    uint64
	Tags  tags.Mask
	Def   *EntityDef
	State *EntityState
}

// `NewEntity` creates a placed `Entity` bound to `def` using its first allowed rotation
func NewEntity(def *EntityDef, id uint64, tagMask tags.Mask, anchor geometry.Point64) *Entity {
	var baseShape geometry.Shape
	var initialRot uint8
	if def != nil {
		baseShape = unwrapShape(def.Shape)
		initialRot = def.RotationMask.First()
	}
	rotShape := *geometry.NewRotatedShape(baseShape)
	rotShape.SetRotation(initialRot)

	return &Entity{
		ID:   id,
		Tags: tagMask,
		Def:  def,
		State: &EntityState{
			Anchor:       anchor,
			Rotation:     initialRot,
			Placed:       true,
			rotatedShape: rotShape,
		},
	}
}

func (e *Entity) HasTags(required tags.Mask) bool {
	if e == nil {
		return false
	}
	return e.Tags.Has(required)
}

// `AsFootprint` constructs a read-only `geometry.Footprint` view of `e`
// when `Rotation != 0`, `Shape` borrows `e.State.rotatedShape` so callers must not mutate it
func (e *Entity) AsFootprint() geometry.Footprint {
	if e == nil || e.State == nil {
		return geometry.Footprint{}
	}
	if e.Def == nil {
		return geometry.Footprint{Anchor: e.State.Anchor}
	}

	rot := e.State.Rotation
	if rot >= 24 {
		rot = 0
	}

	shape := unwrapShape(e.Def.Shape)
	if rot != 0 && shape != nil {
		if e.State.rotatedShape.Unwrap() == nil {
			e.State.rotatedShape = *geometry.NewRotatedShape(shape)
		}
		if e.State.rotatedShape.GetRotation() != rot {
			e.State.rotatedShape.SetRotation(rot)
		}
		shape = &e.State.rotatedShape
	}

	return geometry.Footprint{
		Anchor:  e.State.Anchor,
		Shape:   shape,
		Facings: e.Def.Facings,
	}
}

// `WorldFacingAt` delegates to `Footprint.WorldFacingAt` for the requested `rotation`
func (e *Entity) WorldFacingAt(marker string, rotation uint8) (geometry.Point64, bool) {
	if e == nil || e.Def == nil || e.State == nil {
		return geometry.Point64{}, false
	}
	fp := geometry.Footprint{
		Anchor:  e.State.Anchor,
		Shape:   e.Def.Shape,
		Facings: e.Def.Facings,
	}
	return fp.WorldFacingAt(marker, rotation)
}

// `WorldFacing` delegates to `WorldFacingAt` with current entity rotation
func (e *Entity) WorldFacing(marker string) (geometry.Point64, bool) {
	if e == nil || e.State == nil {
		return geometry.Point64{}, false
	}
	return e.WorldFacingAt(marker, e.State.Rotation)
}

// spatial interface implementation

func (e *Entity) GetID() uint64 {
	if e == nil {
		return 0
	}
	return e.ID
}

// `SetRotation` updates rotation when allowed by `e.Def.RotationMask`
func (e *Entity) SetRotation(rotation uint8) {
	if e == nil || e.State == nil {
		return
	}
	if rotation >= 24 {
		rotation = 0
	}
	if e.Def != nil && !e.Def.RotationMask.Normalize().Allows(rotation) {
		return
	}
	e.State.Rotation = rotation
	e.State.rotatedShape.SetRotation(rotation)
}

func (e *Entity) GetRotation() uint8 {
	if e == nil || e.State == nil {
		return 0
	}
	return e.State.Rotation
}

func (e *Entity) fallbackBounds(rotation uint8) (geometry.Point, geometry.Point) {
	if e.Def != nil && e.Def.Shape != nil {
		return geometry.GetRotatedBounds(unwrapShape(e.Def.Shape), rotation)
	}
	return geometry.Point{}, geometry.Point{}
}

func (e *Entity) BoundsAt(anchor geometry.Point64, rotation uint8) (geometry.Point64, geometry.Point64) {
	if e == nil || e.Def == nil {
		return anchor, anchor
	}
	if rotation >= 24 {
		rotation = 0
	}
	localMin := e.Def.rotatedBounds[rotation][0]
	localMax := e.Def.rotatedBounds[rotation][1]
	if !e.Def.boundsInit {
		localMin, localMax = e.fallbackBounds(rotation)
	}

	return geometry.Point64{
		X: anchor.X + int64(localMin.X),
		Y: anchor.Y + int64(localMin.Y),
		Z: anchor.Z + int64(localMin.Z),
	}, geometry.Point64{
		X: anchor.X + int64(localMax.X),
		Y: anchor.Y + int64(localMax.Y),
		Z: anchor.Z + int64(localMax.Z),
	}
}

func (e *Entity) WorldBounds() (geometry.Point64, geometry.Point64) {
	if e == nil || e.State == nil {
		return geometry.Point64{}, geometry.Point64{}
	}
	rot := e.State.Rotation
	if rot >= 24 {
		rot = 0
	}
	if e.Def == nil || !e.Def.boundsInit {
		return e.BoundsAt(e.State.Anchor, rot)
	}
	b := e.Def.rotatedBounds[rot]
	ax, ay, az := e.State.Anchor.X, e.State.Anchor.Y, e.State.Anchor.Z

	return geometry.Point64{
		X: ax + int64(b[0].X),
		Y: ay + int64(b[0].Y),
		Z: az + int64(b[0].Z),
	}, geometry.Point64{
		X: ax + int64(b[1].X),
		Y: ay + int64(b[1].Y),
		Z: az + int64(b[1].Z),
	}
}
