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
}

// `DefaultMoveWeights` provides a sensible defaults
var DefaultMoveWeights = MoveWeights{
	ShiftWeight:    70,
	TeleportWeight: 15,
	RotateWeight:   15,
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
		totalWeight: weights.ShiftWeight + weights.TeleportWeight + weights.RotateWeight,
		minX:        min.X, maxX: max.X,
		minY: min.Y, maxY: max.Y,
		minZ: min.Z, maxZ: max.Z,
	}
}

func (g *MoveGenerator) GenerateShift(target *entity.Entity, dx, dy, dz int64) director.Move {
	return &director.ShiftMove{
		Target:    target,
		OldAnchor: target.State.Anchor,
		NewAnchor: geometry.Point64{
			X: target.State.Anchor.X + dx,
			Y: target.State.Anchor.Y + dy,
			Z: target.State.Anchor.Z + dz,
		},
	}
}

func (g *MoveGenerator) GenerateTeleport(target *entity.Entity, newAnchor geometry.Point64) director.Move {
	return &director.TeleportMove{
		Target:    target,
		OldAnchor: target.State.Anchor,
		NewAnchor: newAnchor,
	}
}

func (g *MoveGenerator) GenerateRotation(target *entity.Entity, newRot uint8) director.Move {
	return &director.RotationMove{
		Target: target,
		OldRot: target.GetRotation(),
		NewRot: newRot,
	}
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

func (g *MoveGenerator) NextRandom(state *director.State) director.Move {
	if len(state.Entities) == 0 || g.totalWeight <= 0 {
		return nil
	}

	target := state.Entities[g.rnd.Intn(len(state.Entities))]
	val := g.rnd.Intn(g.totalWeight)

	// Roulette wheel selection
	if val < g.weights.ShiftWeight {
		dx, dy, dz := g.randomShiftDelta()
		return g.GenerateShift(target, dx, dy, dz)
	}
	val -= g.weights.ShiftWeight

	if val < g.weights.TeleportWeight {
		pt := geometry.Point64{
			X: g.randomInt64(g.minX, g.maxX),
			Y: g.randomInt64(g.minY, g.maxY),
			Z: g.randomInt64(g.minZ, g.maxZ),
		}
		return g.GenerateTeleport(target, pt)
	}

	if !target.Def.RotationMask.CanRotate() {
		dx, dy, dz := g.randomShiftDelta()
		return g.GenerateShift(target, dx, dy, dz)
	}

	oldRot := target.GetRotation()
	avail := target.Def.RotationMask.Without(oldRot)
	newRot, _ := avail.Nth(g.rnd.Intn(avail.Count()))
	return g.GenerateRotation(target, newRot)
}

func (g *MoveGenerator) randomInt64(min, max int64) int64 {
	if min >= max {
		return min
	}
	return min + g.rnd.Int63n(max-min)
}
