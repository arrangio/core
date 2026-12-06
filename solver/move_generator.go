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

func (g *MoveGenerator) NextRandom(state *director.State) (director.MoveOp, bool) {
	n := len(state.Entities)
	if n == 0 || g.totalWeight <= 0 {
		return director.MoveOp{}, false
	}

	idxA := g.rnd.Intn(n)
	target := state.Entities[idxA]
	val := g.rnd.Intn(g.totalWeight)

	if val < g.weights.ShiftWeight {
		dx, dy, dz := g.randomShiftDelta()
		return g.GenerateShift(idxA, target, dx, dy, dz), true
	}
	val -= g.weights.ShiftWeight

	if val < g.weights.TeleportWeight {
		pt := geometry.Point64{
			X: g.randomInt64(g.minX, g.maxX),
			Y: g.randomInt64(g.minY, g.maxY),
			Z: g.randomInt64(g.minZ, g.maxZ),
		}
		return g.GenerateTeleport(idxA, target, pt), true
	}
	val -= g.weights.TeleportWeight

	if val < g.weights.RotateWeight {
		if target.Def == nil || !target.Def.RotationMask.CanRotate() {
			dx, dy, dz := g.randomShiftDelta()
			return g.GenerateShift(idxA, target, dx, dy, dz), true
		}
		avail := target.Def.RotationMask.Without(target.GetRotation())
		newRot, _ := avail.Nth(g.rnd.Intn(avail.Count()))
		return g.GenerateRotation(idxA, target, newRot), true
	}

	if n < 2 {
		dx, dy, dz := g.randomShiftDelta()
		return g.GenerateShift(idxA, target, dx, dy, dz), true
	}
	idxB := g.rnd.Intn(n - 1)
	if idxB >= idxA {
		idxB++
	}
	return g.GenerateSwap(idxA, target, idxB, state.Entities[idxB]), true
}

func (g *MoveGenerator) randomInt64(min, max int64) int64 {
	if min >= max {
		return min
	}
	return min + g.rnd.Int63n(max-min)
}
