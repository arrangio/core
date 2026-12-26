package geometry

import "fmt"

type Shape interface {
	Contains(lx, ly, lz int16) bool
	Bounds() (min, max Point)
	ForEachPoint(fn func(p Point) bool)
}

// simple shape - parallelepiped
type Box struct {
	W, H, D int16
}

// `NewBox` builds a `Box` and rejects negative dimensions
func NewBox(w, h, d int16) (Box, error) {
	if w < 0 || h < 0 || d < 0 {
		return Box{}, fmt.Errorf("box dimensions (%d, %d, %d) must be >= 0", w, h, d)
	}
	return Box{W: w, H: h, D: d}, nil
}

func (b Box) Contains(lx, ly, lz int16) bool {
	return lx >= 0 && lx < b.W && ly >= 0 && ly < b.H && lz >= 0 && lz < b.D
}

func (b Box) Bounds() (min, max Point) {
	w := b.W
	if w < 0 {
		w = 0
	}
	h := b.H
	if h < 0 {
		h = 0
	}
	d := b.D
	if d < 0 {
		d = 0
	}
	return Point{0, 0, 0}, Point{w, h, d}
}

func (b Box) ForEachPoint(fn func(p Point) bool) {
	for z := int16(0); z < b.D; z++ {
		for y := int16(0); y < b.H; y++ {
			for x := int16(0); x < b.W; x++ {
				if !fn(Point{x, y, z}) {
					return
				}
			}
		}
	}
}
