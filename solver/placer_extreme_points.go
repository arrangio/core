package solver

import (
	"cmp"
	"math/rand"
	"slices"

	"github.com/arrangio/core/director"
	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
	"github.com/arrangio/core/grid"
	"github.com/arrangio/core/rules"
)

const defaultMaxFrontier = 256

// `ExtremePointsConfig` configures `ExtremePointsPlacer`
type ExtremePointsConfig struct {
	Seed            int64
	OrderNoise      float64
	MaxFrontier     int
	AllowInfeasible bool
}

// `ExtremePointsPlacer` places `DomainBox` entities using an extreme-point frontier
type ExtremePointsPlacer struct {
	cfg ExtremePointsConfig
	rnd *rand.Rand
}

// `NewExtremePointsPlacer` returns an `ExtremePointsPlacer` with normalized defaults
func NewExtremePointsPlacer(cfg ExtremePointsConfig) *ExtremePointsPlacer {
	if cfg.MaxFrontier <= 0 {
		cfg.MaxFrontier = defaultMaxFrontier
	}
	seed := cfg.Seed
	if seed == 0 {
		seed = 1
	}
	return &ExtremePointsPlacer{
		cfg: cfg,
		rnd: rand.New(rand.NewSource(seed)), // #nosec G404 -- deterministic PRNG for search ordering
	}
}

// `Place` places all unplaced `DomainBox` entities and returns total score
func (p *ExtremePointsPlacer) Place(sd *director.ScoreDirector) director.Score {
	indices := make([]int, len(sd.State.Entities))
	for i := range indices {
		indices[i] = i
	}
	return p.PlaceSubset(sd, indices)
}

// `PlaceSubset` places unplaced `DomainBox` entities in `indices` ordered by volume and returns total score
func (p *ExtremePointsPlacer) PlaceSubset(sd *director.ScoreDirector, indices []int) director.Score {
	s := sd.State
	order := make([]scoredIndex, 0, len(indices))
	for _, idx := range indices {
		if idx < 0 || idx >= len(s.Entities) || s.IsPlaced(idx) {
			continue
		}
		if idx < len(s.Domains) && s.Domains[idx].Kind == director.DomainSlots {
			continue
		}
		e := s.Entities[idx]
		bMin, bMax := e.BoundsAt(geometry.Point64{}, e.GetRotation())
		vol := float64(max(1, bMax.X-bMin.X)) * float64(max(1, bMax.Y-bMin.Y)) * float64(max(1, bMax.Z-bMin.Z))
		if p.cfg.OrderNoise > 0 {
			vol *= 1.0 + p.cfg.OrderNoise*(2*p.rnd.Float64()-1)
		}
		order = append(order, scoredIndex{idx: idx, key: vol})
	}
	if len(order) == 0 {
		return sd.CalculateTotalScore()
	}

	slices.SortStableFunc(order, func(a, b scoredIndex) int {
		if a.key > b.key {
			return -1
		}
		if a.key < b.key {
			return 1
		}
		return a.idx - b.idx
	})

	ordered := make([]int, len(order))
	for i, item := range order {
		ordered[i] = item.idx
	}
	return p.PlaceSubsetOrdered(sd, ordered)
}

// `PlaceSubsetOrdered` places unplaced `DomainBox` entities in the exact `orderedIndices` order
func (p *ExtremePointsPlacer) PlaceSubsetOrdered(sd *director.ScoreDirector, orderedIndices []int) director.Score {
	s := sd.State
	filtered := make([]int, 0, len(orderedIndices))
	for _, idx := range orderedIndices {
		if idx < 0 || idx >= len(s.Entities) || s.IsPlaced(idx) {
			continue
		}
		if idx < len(s.Domains) && s.Domains[idx].Kind == director.DomainSlots {
			continue
		}
		filtered = append(filtered, idx)
	}
	if len(filtered) == 0 {
		return sd.CalculateTotalScore()
	}

	hasContain, containMin, containMax, hasHardNoCol := detectBoxPreFilters(s)
	qctx := grid.NewQueryContext[*entity.Entity](64)

	frontier := make([]geometry.Point64, 0, p.cfg.MaxFrontier)
	for _, idx := range filtered {
		dom := boxDomainForEntity(s, idx)
		frontier = appendUniquePoint(frontier, dom.Min)
	}

	// seed frontier from already-placed entities and zones, capped on large scenes
	refDom := boxDomainForEntity(s, filtered[0])
	seededPlaced := 0
	hugeScene := len(s.AllEntities) > 1024
	for _, e := range s.AllEntities {
		if !e.State.Placed {
			continue
		}
		bMin, bMax := e.WorldBounds()
		frontier = addExtremePointsForBounds(frontier, s.EntityGrid, qctx, bMin, bMax, refDom)
		seededPlaced++
		if hugeScene && (seededPlaced >= p.cfg.MaxFrontier || len(frontier) >= p.cfg.MaxFrontier*2) {
			break
		}
	}
	for _, z := range s.Zones {
		zMin, zMax := z.WorldBounds()
		if zMin.X >= refDom.Min.X && zMin.X <= refDom.Max.X &&
			zMin.Y >= refDom.Min.Y && zMin.Y <= refDom.Max.Y &&
			zMin.Z >= refDom.Min.Z && zMin.Z <= refDom.Max.Z {
			snapped := geometry.Point64{
				X: snapToStep(zMin.X, refDom.Min.X, refDom.Max.X, refDom.Step.X),
				Y: snapToStep(zMin.Y, refDom.Min.Y, refDom.Max.Y, refDom.Step.Y),
				Z: snapToStep(zMin.Z, refDom.Min.Z, refDom.Max.Z, refDom.Step.Z),
			}
			frontier = appendUniquePoint(frontier, snapped)
		}
		frontier = addExtremePointsForBounds(frontier, s.EntityGrid, qctx, zMin, zMax, refDom)
	}
	if !hugeScene {
		for _, e := range s.AllEntities {
			if !e.State.Placed {
				continue
			}
			bMin, bMax := e.WorldBounds()
			frontier = evictAbsorbedPoints(frontier, bMin, bMax)
		}
	} else if s.EntityGrid != nil {
		kept := 0
		for _, pt := range frontier {
			pMax := geometry.Point64{X: pt.X + 1, Y: pt.Y + 1, Z: pt.Z + 1}
			if !hasBoxGridOverlap(s.EntityGrid, pt, pMax, qctx) {
				frontier[kept] = pt
				kept++
			}
		}
		frontier = frontier[:kept]
	}
	frontier = trimFrontier(frontier, p.cfg.MaxFrontier)

	var rotBuf [24]uint8
	for _, idx := range filtered {
		e := s.Entities[idx]
		dom := boxDomainForEntity(s, idx)
		rots := distinctRotations(e, rotBuf[:0])
		isBox := isBoxEntity(e)

		// ensure entity's own `dom.Min` is always considered when not strictly covered
		frontier = appendUniquePoint(frontier, dom.Min)

		wallMin, wallMax := dom.Min, dom.Max
		if hasContain {
			wallMin, wallMax = containMin, containMax
		}

		hasBest := false
		var bestPose director.Pose
		var bestDelta director.Score
		var bestPt geometry.Point64
		var bestContact int64

		for _, rawPt := range frontier {
			pt := geometry.Point64{
				X: snapToStep(rawPt.X, dom.Min.X, dom.Max.X, dom.Step.X),
				Y: snapToStep(rawPt.Y, dom.Min.Y, dom.Max.Y, dom.Step.Y),
				Z: snapToStep(rawPt.Z, dom.Min.Z, dom.Max.Z, dom.Step.Z),
			}
			for _, rot := range rots {
				rotMin, rotMax := e.BoundsAt(geometry.Point64{}, rot)
				candMin := pt
				candMax := geometry.Point64{
					X: pt.X + (rotMax.X - rotMin.X),
					Y: pt.Y + (rotMax.Y - rotMin.Y),
					Z: pt.Z + (rotMax.Z - rotMin.Z),
				}

				if !p.cfg.AllowInfeasible || (hasBest && bestDelta.Hard <= 0) {
					if hasContain && (candMin.X < containMin.X || candMin.Y < containMin.Y || candMin.Z < containMin.Z ||
						candMax.X > containMax.X || candMax.Y > containMax.Y || candMax.Z > containMax.Z) {
						continue
					}
					if hasHardNoCol && isBox && s.EntityGrid != nil && hasBoxGridOverlap(s.EntityGrid, candMin, candMax, qctx) {
						continue
					}
				}

				anchor := geometry.Point64{
					X: pt.X - rotMin.X,
					Y: pt.Y - rotMin.Y,
					Z: pt.Z - rotMin.Z,
				}
				if idx < len(s.Domains) && s.Domains[idx].Kind == director.DomainBox {
					if anchor.X < dom.Min.X || anchor.Y < dom.Min.Y || anchor.Z < dom.Min.Z ||
						anchor.X > dom.Max.X || anchor.Y > dom.Max.Y || anchor.Z > dom.Max.Z {
						if !p.cfg.AllowInfeasible || (hasBest && bestDelta.Hard <= 0) {
							continue
						}
					}
				}
				pose := director.Pose{
					X: anchor.X, Y: anchor.Y, Z: anchor.Z,
					Slot: director.NoSlot, Rot: rot, Placed: true,
				}
				m := director.PlaceOp(s, idx, pose)
				delta := sd.ApplyMove(m)
				sd.RevertMove(m)

				if delta.Hard > 0 && !p.cfg.AllowInfeasible {
					continue
				}

				var contact int64
				better := false
				if !hasBest || delta.BetterThan(bestDelta) {
					better = true
					if delta.Hard <= 0 {
						contact = computeContactArea(candMin, candMax, wallMin, wallMax, s.EntityGrid, qctx)
					}
				} else if delta == bestDelta {
					if delta.Hard <= 0 {
						contact = computeContactArea(candMin, candMax, wallMin, wallMax, s.EntityGrid, qctx)
					}
					if contact > bestContact {
						better = true
					} else if contact == bestContact && pointOrderLess(pt, bestPt) {
						better = true
					}
				}

				if better {
					hasBest = true
					bestPose = pose
					bestDelta = delta
					bestPt = pt
					bestContact = contact
				}
			}
		}

		if hasBest {
			sd.ApplyMove(director.PlaceOp(s, idx, bestPose))
			bMin, bMax := e.WorldBounds()
			frontier = evictAbsorbedPoints(frontier, bMin, bMax)
			frontier = addExtremePointsForBounds(frontier, s.EntityGrid, qctx, bMin, bMax, dom)
			frontier = trimFrontier(frontier, p.cfg.MaxFrontier)
		}
	}

	return sd.CalculateTotalScore()
}

func isBoxEntity(e *entity.Entity) bool {
	if e == nil || e.Def == nil {
		return false
	}
	switch e.Def.Shape.(type) {
	case geometry.Box, *geometry.Box:
		return true
	default:
		return false
	}
}

func detectBoxPreFilters(s *director.State) (hasContain bool, cMin, cMax geometry.Point64, hasHardNoCol bool) {
	for _, br := range s.UnaryRules {
		if !br.IsHard {
			continue
		}
		if cr, ok := br.Rule.(*rules.ContainmentRule); ok && cr.Target.MatchAny {
			if !hasContain {
				hasContain = true
				cMin, cMax = cr.Min, cr.Max
			} else {
				cMin.X = max(cMin.X, cr.Min.X)
				cMin.Y = max(cMin.Y, cr.Min.Y)
				cMin.Z = max(cMin.Z, cr.Min.Z)
				cMax.X = min(cMax.X, cr.Max.X)
				cMax.Y = min(cMax.Y, cr.Max.Y)
				cMax.Z = min(cMax.Z, cr.Max.Z)
			}
		}
	}
	for _, br := range s.LocalSpatialRules {
		if !br.IsHard {
			continue
		}
		if nc, ok := br.Rule.(*rules.NoCollisionRule); ok && nc.Target.MatchAny && nc.Obstacle.MatchAny {
			hasHardNoCol = true
			break
		}
	}
	return hasContain, cMin, cMax, hasHardNoCol
}

func hasBoxGridOverlap(g *grid.Grid[*entity.Entity], candMin, candMax geometry.Point64, qctx *grid.QueryContext[*entity.Entity]) bool {
	neighbors := g.QueryBuf(candMin, candMax, qctx)
	for _, nb := range neighbors {
		if !nb.State.Placed || !isBoxEntity(nb) {
			continue
		}
		nMin, nMax := nb.WorldBounds()
		if candMin.X < nMax.X && candMax.X > nMin.X &&
			candMin.Y < nMax.Y && candMax.Y > nMin.Y &&
			candMin.Z < nMax.Z && candMax.Z > nMin.Z {
			return true
		}
	}
	return false
}

func computeContactArea(candMin, candMax, wallMin, wallMax geometry.Point64, g *grid.Grid[*entity.Entity], qctx *grid.QueryContext[*entity.Entity]) int64 {
	dx := candMax.X - candMin.X
	dy := candMax.Y - candMin.Y
	dz := candMax.Z - candMin.Z
	var area int64

	if candMin.X == wallMin.X {
		area += dy * dz
	}
	if candMax.X == wallMax.X {
		area += dy * dz
	}
	if candMin.Y == wallMin.Y {
		area += dx * dz
	}
	if candMax.Y == wallMax.Y {
		area += dx * dz
	}
	if candMin.Z == wallMin.Z {
		area += dx * dy
	}
	if candMax.Z == wallMax.Z {
		area += dx * dy
	}

	if g == nil {
		return area
	}
	qMin := geometry.Point64{X: candMin.X - 1, Y: candMin.Y - 1, Z: candMin.Z - 1}
	qMax := geometry.Point64{X: candMax.X + 1, Y: candMax.Y + 1, Z: candMax.Z + 1}
	neighbors := g.QueryBuf(qMin, qMax, qctx)
	for _, nb := range neighbors {
		if !nb.State.Placed {
			continue
		}
		nMin, nMax := nb.WorldBounds()
		ox := min(candMax.X, nMax.X) - max(candMin.X, nMin.X)
		oy := min(candMax.Y, nMax.Y) - max(candMin.Y, nMin.Y)
		oz := min(candMax.Z, nMax.Z) - max(candMin.Z, nMin.Z)
		if (candMin.X == nMax.X || candMax.X == nMin.X) && oy > 0 && oz > 0 {
			area += oy * oz
		}
		if (candMin.Y == nMax.Y || candMax.Y == nMin.Y) && ox > 0 && oz > 0 {
			area += ox * oz
		}
		if (candMin.Z == nMax.Z || candMax.Z == nMin.Z) && ox > 0 && oy > 0 {
			area += ox * oy
		}
	}
	return area
}

func evictAbsorbedPoints(frontier []geometry.Point64, bMin, bMax geometry.Point64) []geometry.Point64 {
	n := 0
	for _, pt := range frontier {
		if pt.X >= bMin.X && pt.X < bMax.X &&
			pt.Y >= bMin.Y && pt.Y < bMax.Y &&
			pt.Z >= bMin.Z && pt.Z < bMax.Z {
			continue
		}
		frontier[n] = pt
		n++
	}
	return frontier[:n]
}

// `projectRay` casts a thin 1D grid query from `origin` along negative `axis` down to `minCoord`
func projectRay(g *grid.Grid[*entity.Entity], qctx *grid.QueryContext[*entity.Entity], origin geometry.Point64, axis int, minCoord int64) int64 {
	if g == nil {
		return minCoord
	}
	qMin := origin
	qMax := geometry.Point64{X: origin.X + 1, Y: origin.Y + 1, Z: origin.Z + 1}
	var limit int64
	switch axis {
	case 0:
		limit = origin.X
		qMin.X, qMax.X = minCoord, limit
	case 1:
		limit = origin.Y
		qMin.Y, qMax.Y = minCoord, limit
	default:
		limit = origin.Z
		qMin.Z, qMax.Z = minCoord, limit
	}
	if limit <= minCoord {
		return minCoord
	}

	best := minCoord
	for _, other := range g.QueryBuf(qMin, qMax, qctx) {
		if !other.State.Placed {
			continue
		}
		oMin, oMax := other.WorldBounds()
		switch axis {
		case 0:
			if oMax.X <= limit && oMax.X > best && oMin.Y <= origin.Y && origin.Y < oMax.Y && oMin.Z <= origin.Z && origin.Z < oMax.Z {
				best = oMax.X
			}
		case 1:
			if oMax.Y <= limit && oMax.Y > best && oMin.X <= origin.X && origin.X < oMax.X && oMin.Z <= origin.Z && origin.Z < oMax.Z {
				best = oMax.Y
			}
		default:
			if oMax.Z <= limit && oMax.Z > best && oMin.X <= origin.X && origin.X < oMax.X && oMin.Y <= origin.Y && origin.Y < oMax.Y {
				best = oMax.Z
			}
		}
	}
	return best
}

func addExtremePointsForBounds(frontier []geometry.Point64, g *grid.Grid[*entity.Entity], qctx *grid.QueryContext[*entity.Entity], bMin, bMax geometry.Point64, dom director.PlacementDomain) []geometry.Point64 {
	// project rays along `-X`, `-Y`, `-Z` from each new corner using `g`
	ox := geometry.Point64{X: bMax.X, Y: bMin.Y, Z: bMin.Z}
	oy := geometry.Point64{X: bMin.X, Y: bMax.Y, Z: bMin.Z}
	oz := geometry.Point64{X: bMin.X, Y: bMin.Y, Z: bMax.Z}

	candidates := [9]geometry.Point64{
		ox,
		oy,
		oz,
		{X: bMax.X, Y: projectRay(g, qctx, ox, 1, dom.Min.Y), Z: bMin.Z},
		{X: bMax.X, Y: bMin.Y, Z: projectRay(g, qctx, ox, 2, dom.Min.Z)},
		{X: projectRay(g, qctx, oy, 0, dom.Min.X), Y: bMax.Y, Z: bMin.Z},
		{X: bMin.X, Y: bMax.Y, Z: projectRay(g, qctx, oy, 2, dom.Min.Z)},
		{X: projectRay(g, qctx, oz, 0, dom.Min.X), Y: bMin.Y, Z: bMax.Z},
		{X: bMin.X, Y: projectRay(g, qctx, oz, 1, dom.Min.Y), Z: bMax.Z},
	}
	for _, pt := range candidates {
		if pt.X < dom.Min.X || pt.X > dom.Max.X ||
			pt.Y < dom.Min.Y || pt.Y > dom.Max.Y ||
			pt.Z < dom.Min.Z || pt.Z > dom.Max.Z {
			continue
		}
		snapped := geometry.Point64{
			X: snapToStep(pt.X, dom.Min.X, dom.Max.X, dom.Step.X),
			Y: snapToStep(pt.Y, dom.Min.Y, dom.Max.Y, dom.Step.Y),
			Z: snapToStep(pt.Z, dom.Min.Z, dom.Max.Z, dom.Step.Z),
		}
		frontier = appendUniquePoint(frontier, snapped)
	}
	return frontier
}

func appendUniquePoint(pts []geometry.Point64, pt geometry.Point64) []geometry.Point64 {
	for _, existing := range pts {
		if existing == pt {
			return pts
		}
	}
	return append(pts, pt)
}

func pointOrderLess(a, b geometry.Point64) bool {
	if a.Z != b.Z {
		return a.Z < b.Z
	}
	if a.X != b.X {
		return a.X < b.X
	}
	return a.Y < b.Y
}

func trimFrontier(frontier []geometry.Point64, maxFrontier int) []geometry.Point64 {
	if len(frontier) <= maxFrontier {
		return frontier
	}
	slices.SortFunc(frontier, func(a, b geometry.Point64) int {
		if c := cmp.Compare(a.Z, b.Z); c != 0 {
			return c
		}
		if c := cmp.Compare(a.X, b.X); c != 0 {
			return c
		}
		return cmp.Compare(a.Y, b.Y)
	})
	return frontier[:maxFrontier]
}
