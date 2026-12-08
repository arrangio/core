package solver

import (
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
}

// `DefaultMoveWeights` provides sensible defaults
var DefaultMoveWeights = MoveWeights{
	ShiftWeight:    65,
	TeleportWeight: 15,
	RotateWeight:   10,
	SwapWeight:     10,
}

type MoveGenerator struct {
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
		rnd:         rand.New(rand.NewSource(seed)), // #nosec G404 -- here faster is better, no need for crypto rand
		weights:     weights,
		totalWeight: weights.ShiftWeight + weights.TeleportWeight + weights.RotateWeight + weights.SwapWeight,
		minX:        min.X, maxX: max.X,
		minY: min.Y, maxY: max.Y,
		minZ: min.Z, maxZ: max.Z,
	}
}

func (g *MoveGenerator) GenerateShift(entityIdx int, target *entity.Entity, dx, dy, dz int64) director.MoveOp {
	return director.ShiftOp(entityIdx, target, dx, dy, dz)
}

func (g *MoveGenerator) GenerateTeleport(entityIdx int, target *entity.Entity, newAnchor geometry.Point64) director.MoveOp {
	return director.TeleportOp(entityIdx, target, newAnchor)
}

func (g *MoveGenerator) GenerateRotation(entityIdx int, target *entity.Entity, newRot uint8) director.MoveOp {
	return director.RotationOp(entityIdx, target, newRot)
}

func (g *MoveGenerator) GenerateSwap(idxA int, a *entity.Entity, idxB int, b *entity.Entity) director.MoveOp {
	return director.SwapOp(idxA, a, idxB, b)
}

func (g *MoveGenerator) NextRandom(state *director.State) (director.MoveOp, bool) {
	n := len(state.Entities)
	if n == 0 || g.totalWeight <= 0 {
		return director.MoveOp{}, false
	}

	idxA := g.rnd.Intn(n)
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
		pt := g.randomPoint(minPt, maxPt, step)
		return director.PlaceOp(state, idxA, director.Pose{
			X: pt.X, Y: pt.Y, Z: pt.Z, Slot: director.NoSlot, Rot: target.GetRotation(), Placed: true,
		}), true
	}

	val := g.rnd.Intn(g.totalWeight)
	if val < g.weights.ShiftWeight {
		return g.shiftedMove(idxA, target, minPt, maxPt, step, hasDomain), true
	}
	val -= g.weights.ShiftWeight

	if val < g.weights.TeleportWeight {
		return g.GenerateTeleport(idxA, target, g.randomPoint(minPt, maxPt, step)), true
	}
	val -= g.weights.TeleportWeight

	if val < g.weights.RotateWeight {
		if target.Def != nil && target.Def.RotationMask.CanRotate() {
			avail := target.Def.RotationMask.Without(target.GetRotation())
			if cnt := avail.Count(); cnt > 0 {
				newRot, _ := avail.Nth(g.rnd.Intn(cnt))
				return g.GenerateRotation(idxA, target, newRot), true
			}
		}
		return g.shiftedMove(idxA, target, minPt, maxPt, step, hasDomain), true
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
		return g.GenerateSwap(idxA, target, idxB, other), true
	}
	return g.shiftedMove(idxA, target, minPt, maxPt, step, hasDomain), true
}

// `nextSlotMove` picks an O(1) free slot via `AssignOp` or swaps within the same `SlotGroup`
func (g *MoveGenerator) nextSlotMove(state *director.State, idxA int) (director.MoveOp, bool) {
	dom := state.Domains[idxA]
	sg := state.SlotGroups[dom.SlotGroup]

	if sg.FreeCount() > 0 && (!state.IsPlaced(idxA) || g.rnd.Intn(g.totalWeight) >= g.weights.SwapWeight) {
		slotIdx := sg.FreeSlots[g.rnd.Intn(sg.FreeCount())]
		return director.AssignOp(state, idxA, slotIdx), true
	}
	if !state.IsPlaced(idxA) {
		return director.MoveOp{}, false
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
			return director.SwapInState(state, idxA, idxB), true
		}
	}
	return director.MoveOp{}, false
}

// `shiftedMove` creates a 3D step move aligned and clamped to `DomainBox` when `clamp` is true
func (g *MoveGenerator) shiftedMove(idx int, target *entity.Entity, minPt, maxPt, step geometry.Point64, clamp bool) director.MoveOp {
	dx, dy, dz := g.randomShiftDelta()
	dx, dy, dz = dx*step.X, dy*step.Y, dz*step.Z
	if clamp {
		cur := target.State.Anchor
		dx = stepAxis(cur.X, dx, minPt.X, maxPt.X, step.X)
		dy = stepAxis(cur.Y, dy, minPt.Y, maxPt.Y, step.Y)
		dz = stepAxis(cur.Z, dz, minPt.Z, maxPt.Z, step.Z)
	}
	return g.GenerateShift(idx, target, dx, dy, dz)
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
