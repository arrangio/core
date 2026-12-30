package solver

import (
	"math/bits"
	"math/rand"
	"time"

	"github.com/arrangio/core/director"
	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
)

// `MoveWeights` defines the probabilities (weights) of each move type
// being selected during random generation
type MoveWeights struct {
	ShiftWeight    int
	TeleportWeight int
	RotateWeight   int
	SwapWeight     int
	UnplaceWeight  int
}

// `DefaultMoveWeights` provides sensible defaults
var DefaultMoveWeights = MoveWeights{
	ShiftWeight:    65,
	TeleportWeight: 15,
	RotateWeight:   10,
	SwapWeight:     10,
}

type MoveGenerator struct {
	MultiScaleShift bool

	rnd         *rand.Rand
	weights     MoveWeights
	totalWeight int

	minX, maxX int64
	minY, maxY int64
	minZ, maxZ int64
}

func NewMoveGenerator(seed int64, min, max geometry.Point64, weights MoveWeights) *MoveGenerator {
	if seed == 0 {
		seed = time.Now().UnixNano()
	}
	return &MoveGenerator{
		MultiScaleShift: true,
		rnd:             rand.New(rand.NewSource(seed)), // #nosec G404 -- here faster is better, no need for crypto rand
		weights:     weights,
		totalWeight: weights.ShiftWeight + weights.TeleportWeight + weights.RotateWeight + weights.SwapWeight + weights.UnplaceWeight,
		minX:        min.X, maxX: max.X,
		minY: min.Y, maxY: max.Y,
		minZ: min.Z, maxZ: max.Z,
	}
}

func (g *MoveGenerator) GenerateShift(state *director.State, entityIdx int, dx, dy, dz int64) director.MoveOp {
	return director.ShiftOp(state, entityIdx, dx, dy, dz)
}

func (g *MoveGenerator) GenerateTeleport(state *director.State, entityIdx int, newAnchor geometry.Point64) director.MoveOp {
	return director.TeleportOp(state, entityIdx, newAnchor)
}

func (g *MoveGenerator) GenerateRotation(state *director.State, entityIdx int, newRot uint8) director.MoveOp {
	return director.RotationOp(state, entityIdx, newRot)
}

func (g *MoveGenerator) GenerateSwap(state *director.State, idxA, idxB int) director.MoveOp {
	return director.SwapOp(state, idxA, idxB)
}

func (g *MoveGenerator) NextRandom(state *director.State) (director.MoveOp, bool) {
	n := len(state.Entities)
	if n == 0 || g.totalWeight <= 0 {
		return director.MoveOp{}, false
	}
	return g.NextForEntity(state, g.rnd.Intn(n))
}

// `NextForEntity` generates a move targeting entity `idxA`
func (g *MoveGenerator) NextForEntity(state *director.State, idxA int) (director.MoveOp, bool) {
	n := len(state.Entities)
	if idxA < 0 || idxA >= n || g.totalWeight <= 0 {
		return director.MoveOp{}, false
	}
	target := state.Entities[idxA]
	if idxA < len(state.Domains) && state.Domains[idxA].Kind == director.DomainSlots {
		return g.nextSlotMove(state, idxA)
	}
	return g.nextBoxMove(state, idxA, target)
}

// `nextBoxMove` generates a box-domain or un-domained move for `idxA`
func (g *MoveGenerator) nextBoxMove(state *director.State, idxA int, target *entity.Entity) (director.MoveOp, bool) {
	minPt := geometry.Point64{X: g.minX, Y: g.minY, Z: g.minZ}
	maxPt := geometry.Point64{X: g.maxX, Y: g.maxY, Z: g.maxZ}
	step := geometry.Point64{X: 1, Y: 1, Z: 1}
	hasDomain := idxA < len(state.Domains) && state.Domains[idxA].Kind == director.DomainBox
	if hasDomain {
		dom := state.Domains[idxA]
		minPt, maxPt = dom.Min, dom.Max
		step = geometry.Point64{X: max(1, dom.Step.X), Y: max(1, dom.Step.Y), Z: max(1, dom.Step.Z)}
	}

	if !state.IsPlaced(idxA) {
		rot := target.GetRotation()
		if target.Def != nil && target.Def.RotationMask.CanRotate() {
			if cnt := target.Def.RotationMask.Count(); cnt > 0 {
				rot, _ = target.Def.RotationMask.Nth(g.rnd.Intn(cnt))
			}
		}
		pt := g.randomPoint(minPt, maxPt, step)
		return director.PlaceOp(state, idxA, director.Pose{
			X: pt.X, Y: pt.Y, Z: pt.Z, Slot: director.NoSlot, Rot: rot, Placed: true,
		}), true
	}

	val := g.rnd.Intn(g.totalWeight)
	if val < g.weights.UnplaceWeight {
		return director.UnplaceOp(state, idxA), true
	}
	val -= g.weights.UnplaceWeight

	if val < g.weights.ShiftWeight {
		return g.shiftedMove(state, idxA, target, minPt, maxPt, step, hasDomain), true
	}
	val -= g.weights.ShiftWeight

	if val < g.weights.TeleportWeight {
		return g.GenerateTeleport(state, idxA, g.randomPoint(minPt, maxPt, step)), true
	}
	val -= g.weights.TeleportWeight

	if val < g.weights.RotateWeight {
		if target.Def != nil && target.Def.RotationMask.CanRotate() {
			avail := target.Def.RotationMask.Without(target.GetRotation())
			if cnt := avail.Count(); cnt > 0 {
				newRot, _ := avail.Nth(g.rnd.Intn(cnt))
				return g.GenerateRotation(state, idxA, newRot), true
			}
		}
		return g.shiftedMove(state, idxA, target, minPt, maxPt, step, hasDomain), true
	}

	n := len(state.Entities)
	for attempt := 0; attempt < 4 && n >= 2; attempt++ {
		idxB := g.rnd.Intn(n - 1)
		if idxB >= idxA {
			idxB++
		}
		if !state.IsPlaced(idxB) {
			continue
		}
		other := state.Entities[idxB]
		bHasDomain := idxB < len(state.Domains)
		if bHasDomain && state.Domains[idxB].Kind == director.DomainSlots {
			continue
		}
		if (hasDomain && !fitsInDomain(other.State.Anchor, state.Domains[idxA])) ||
			(bHasDomain && !fitsInDomain(target.State.Anchor, state.Domains[idxB])) {
			continue
		}
		return director.SwapOp(state, idxA, idxB), true
	}
	return g.shiftedMove(state, idxA, target, minPt, maxPt, step, hasDomain), true
}

// `nextSlotMove` picks an O(1) free slot via `AssignOp` or swaps within the same `SlotGroup`
func (g *MoveGenerator) nextSlotMove(state *director.State, idxA int) (director.MoveOp, bool) {
	dom := state.Domains[idxA]
	sg := state.SlotGroups[dom.SlotGroup]

	if !state.IsPlaced(idxA) {
		if sg.FreeCount() > 0 {
			slotIdx := sg.FreeSlots[g.rnd.Intn(sg.FreeCount())]
			return director.AssignOp(state, idxA, slotIdx), true
		}
		// when all slots are full, atomically replace a random occupant instead of stalling
		if len(sg.Occupants) > 0 {
			idxB := int(sg.Occupants[g.rnd.Intn(len(sg.Occupants))])
			if idxB >= 0 && idxB != idxA {
				return director.SwapOp(state, idxA, idxB), true
			}
		}
		return director.MoveOp{}, false
	}

	val := g.rnd.Intn(g.totalWeight)
	if val < g.weights.UnplaceWeight {
		return director.UnplaceOp(state, idxA), true
	}
	val -= g.weights.UnplaceWeight

	if sg.FreeCount() > 0 && val >= g.weights.SwapWeight {
		slotIdx := sg.FreeSlots[g.rnd.Intn(sg.FreeCount())]
		return director.AssignOp(state, idxA, slotIdx), true
	}

	for attempt := 0; attempt < 4 && len(state.Entities) >= 2; attempt++ {
		idxB := g.rnd.Intn(len(state.Entities) - 1)
		if idxB >= idxA {
			idxB++
		}
		if !state.IsPlaced(idxB) || idxB >= len(state.Domains) {
			continue
		}
		otherDom := state.Domains[idxB]
		if otherDom.Kind == director.DomainSlots && otherDom.SlotGroup == dom.SlotGroup {
			return director.SwapOp(state, idxA, idxB), true
		}
	}
	return director.MoveOp{}, false
}

// `shiftedMove` creates a 3D step move aligned and clamped to `DomainBox` when `clamp` is set or axis bounds are non-degenerate
func (g *MoveGenerator) shiftedMove(state *director.State, idx int, target *entity.Entity, minPt, maxPt, step geometry.Point64, clamp bool) director.MoveOp {
	dx, dy, dz := g.randomShiftDelta()
	if g.MultiScaleShift && g.rnd.Intn(2) == 1 {
		dx *= g.scaleMagnitude(minPt.X, maxPt.X, step.X)
		dy *= g.scaleMagnitude(minPt.Y, maxPt.Y, step.Y)
		dz *= g.scaleMagnitude(minPt.Z, maxPt.Z, step.Z)
	} else {
		dx, dy, dz = dx*step.X, dy*step.Y, dz*step.Z
	}
	if clamp || minPt != maxPt {
		cur := target.State.Anchor
		if clamp || minPt.X < maxPt.X {
			dx = stepAxis(cur.X, dx, minPt.X, maxPt.X, step.X)
		}
		if clamp || minPt.Y < maxPt.Y {
			dy = stepAxis(cur.Y, dy, minPt.Y, maxPt.Y, step.Y)
		}
		if clamp || minPt.Z < maxPt.Z {
			dz = stepAxis(cur.Z, dz, minPt.Z, maxPt.Z, step.Z)
		}
	}
	return g.GenerateShift(state, idx, dx, dy, dz)
}

func (g *MoveGenerator) scaleMagnitude(minV, maxV, step int64) int64 {
	if step <= 0 {
		step = 1
	}
	if minV >= maxV {
		return step
	}
	limit := (maxV - minV) / 4
	if limit <= step {
		return step
	}
	maxMult := limit / step
	if maxMult <= 1 {
		return step
	}
	maxK := bits.Len64(uint64(maxMult)) - 1
	if maxK <= 0 {
		return step
	}
	return step << g.rnd.Intn(maxK+1)
}

func (g *MoveGenerator) randomShiftDelta() (dx, dy, dz int64) {
	idx := g.rnd.Intn(26)
	if idx >= 13 { // skip (0, 0, 0)
		idx++
	}
	dx = int64(idx%3) - 1
	dy = int64((idx/3)%3) - 1
	dz = int64(idx/9) - 1
	return dx, dy, dz
}

// `randomPoint` samples a step-aligned 3D point inside `[minPt, maxPt]`
func (g *MoveGenerator) randomPoint(minPt, maxPt, step geometry.Point64) geometry.Point64 {
	return geometry.Point64{
		X: g.randomSteppedInt64(minPt.X, maxPt.X, step.X),
		Y: g.randomSteppedInt64(minPt.Y, maxPt.Y, step.Y),
		Z: g.randomSteppedInt64(minPt.Z, maxPt.Z, step.Z),
	}
}

// `randomSteppedInt64` returns `minV + k*step` within `[minV, maxV]`
func (g *MoveGenerator) randomSteppedInt64(minV, maxV, step int64) int64 {
	if minV >= maxV {
		return minV
	}
	steps := (maxV - minV) / step
	if steps <= 0 {
		return minV
	}
	return minV + g.rnd.Int63n(steps+1)*step
}

// `stepAxis` clamps `cur + delta` to `[minV, maxAligned]` without breaking `step` alignment
func stepAxis(cur, delta, minV, maxV, step int64) int64 {
	if minV >= maxV {
		return minV - cur
	}
	maxAligned := minV + ((maxV-minV)/step)*step
	next := cur + delta
	if next < minV {
		return minV - cur
	}
	if next > maxAligned {
		return maxAligned - cur
	}
	return delta
}

// `fitsInDomain` reports whether `p` lies within `dom` bounds and aligns with `dom.Step`
func fitsInDomain(p geometry.Point64, dom director.PlacementDomain) bool {
	if dom.Kind != director.DomainBox {
		return false
	}
	return p.X >= dom.Min.X && p.X <= dom.Max.X && (dom.Step.X <= 1 || (p.X-dom.Min.X)%dom.Step.X == 0) &&
		p.Y >= dom.Min.Y && p.Y <= dom.Max.Y && (dom.Step.Y <= 1 || (p.Y-dom.Min.Y)%dom.Step.Y == 0) &&
		p.Z >= dom.Min.Z && p.Z <= dom.Max.Z && (dom.Step.Z <= 1 || (p.Z-dom.Min.Z)%dom.Step.Z == 0)
}
