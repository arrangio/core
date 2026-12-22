package solver

import (
	"github.com/arrangio/core/director"
	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
)

type scoredIndex struct {
	idx int
	key float64
}

// `distinctRotations` appends allowed rotations of `e` to `buf`, deduplicating symmetric box extents
func distinctRotations(e *entity.Entity, buf []uint8) []uint8 {
	buf = buf[:0]
	if e.Def == nil || e.Def.RotationMask == 0 {
		return append(buf, e.GetRotation())
	}

	dedupBox := false
	if e.Def.Facings == nil {
		switch e.Def.Shape.(type) {
		case geometry.Box, *geometry.Box:
			dedupBox = true
		}
	}

	var seenExt [6]geometry.Point64
	seenCount := 0

	for rot := uint8(0); rot < 24; rot++ {
		if !e.Def.RotationMask.Allows(rot) {
			continue
		}
		if dedupBox {
			bMin, bMax := e.BoundsAt(geometry.Point64{}, rot)
			ext := geometry.Point64{X: bMax.X - bMin.X, Y: bMax.Y - bMin.Y, Z: bMax.Z - bMin.Z}
			dup := false
			for j := 0; j < seenCount; j++ {
				if seenExt[j] == ext {
					dup = true
					break
				}
			}
			if dup {
				continue
			}
			if seenCount < len(seenExt) {
				seenExt[seenCount] = ext
				seenCount++
			}
		}
		buf = append(buf, rot)
	}

	if len(buf) == 0 {
		buf = append(buf, e.GetRotation())
	}
	return buf
}

// `boxDomainForEntity` returns the `PlacementDomain` for a box entity, falling back to `EntityGrid` bounds
func boxDomainForEntity(s *director.State, idx int) director.PlacementDomain {
	if idx >= 0 && idx < len(s.Domains) && s.Domains[idx].Kind == director.DomainBox {
		dom := s.Domains[idx]
		dom.Step = geometry.Point64{X: max(1, dom.Step.X), Y: max(1, dom.Step.Y), Z: max(1, dom.Step.Z)}
		return dom
	}
	var wMin, wMax geometry.Point64
	if s.EntityGrid != nil {
		wMin, wMax = s.EntityGrid.WorldBounds()
	}
	return director.PlacementDomain{
		Kind: director.DomainBox,
		Min:  wMin,
		Max:  wMax,
		Step: geometry.Point64{X: 1, Y: 1, Z: 1},
	}
}

func snapToStep(v, minV, maxV, step int64) int64 {
	if minV >= maxV || v <= minV {
		return minV
	}
	snapped := minV + ((v-minV)/step)*step
	if snapped > maxV {
		snapped = minV + ((maxV-minV)/step)*step
	}
	return snapped
}
