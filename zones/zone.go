package zones

import (
	"github.com/arrangio/core/geometry"
	"github.com/arrangio/core/tags"
)

// `Zone` defines a static spatial region with optional tags
type Zone struct {
	ID        uint64
	Name      string
	Footprint geometry.Footprint
	Tags      tags.Mask
}

// `NewZone` creates a static `Zone` from an arbitrary `geometry.Shape`
func NewZone(id uint64, name string, anchor geometry.Point64, shape geometry.Shape, tagMask tags.Mask) *Zone {
	return &Zone{
		ID:   id,
		Name: name,
		Footprint: geometry.Footprint{
			Anchor: anchor,
			Shape:  shape,
		},
		Tags: tagMask,
	}
}

// `NewBoxZone` creates a box-shaped `Zone` and rejects negative dimensions
func NewBoxZone(id uint64, name string, anchor geometry.Point64, w, h, d int16, tagMask tags.Mask) (*Zone, error) {
	box, err := geometry.NewBox(w, h, d)
	if err != nil {
		return nil, err
	}
	return NewZone(id, name, anchor, box, tagMask), nil
}

func (z *Zone) GetID() uint64 {
	if z == nil {
		return 0
	}
	return z.ID
}

func (z *Zone) WorldBounds() (geometry.Point64, geometry.Point64) {
	if z == nil {
		return geometry.Point64{}, geometry.Point64{}
	}
	return z.Footprint.WorldBounds()
}

// `HasTags` reports whether `z` carries all tags in `required`
func (z *Zone) HasTags(required tags.Mask) bool {
	if z == nil {
		return false
	}
	return z.Tags.Has(required)
}

// `ContainsPoint` reports whether world point `p` lies inside `z`
func (z *Zone) ContainsPoint(p geometry.Point64) bool {
	if z == nil {
		return false
	}
	return z.Footprint.ContainsPoint(p.X, p.Y, p.Z)
}
