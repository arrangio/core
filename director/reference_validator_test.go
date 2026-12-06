package director_test

import (
	"math/rand/v2"
	"testing"

	"github.com/arrangio/core/director"
	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
	"github.com/arrangio/core/grid"
	"github.com/arrangio/core/rules"
	"github.com/arrangio/core/solver"
	"github.com/arrangio/core/zones"
)

const (
	fuzzSteps         = 100_000
	fuzzEntityCount   = 16
	fuzzAreaHalfSize  = 30
	fuzzRevertPercent = 30
	fuzzCheckInterval = 1000
	fuzzGridBound     = 1000
	fuzzGridCellSize  = 100
)

func fuzzEntities(rng *rand.Rand) []entity.TestEntity {
	out := make([]entity.TestEntity, 0, fuzzEntityCount)
	for i := 0; i < fuzzEntityCount; i++ {
		mask := geometry.RotAll24
		if i%3 == 0 {
			mask = geometry.RotNone
		}
		out = append(out, entity.TestEntity{
			ID: uint64(i + 1),
			Anchor: geometry.Point64{
				X: int64(rng.IntN(fuzzAreaHalfSize*2) - fuzzAreaHalfSize),
				Y: int64(rng.IntN(fuzzAreaHalfSize*2) - fuzzAreaHalfSize),
				Z: int64(rng.IntN(fuzzAreaHalfSize) - fuzzAreaHalfSize/2),
			},
			W:            int16(2 + rng.IntN(5)),
			H:            int16(2 + rng.IntN(4)),
			D:            int16(2 + rng.IntN(4)),
			RotationMask: mask,
		})
	}
	return out
}

// `freshGridScore` rebuilds a brand-new `EntityGrid` from `state.Entities`
// and evaluates the full score to catch any `Grid.Move` or delta drift
func freshGridScore(t *testing.T, state *director.State) director.Score {
	t.Helper()

	freshGrid, err := grid.NewGrid[*entity.Entity](
		3,
		-fuzzGridBound, -fuzzGridBound, -fuzzGridBound,
		fuzzGridBound, fuzzGridBound, fuzzGridBound,
		fuzzGridCellSize,
	)
	if err != nil {
		t.Fatalf("NewGrid failed: %v", err)
	}
	for _, e := range state.Entities {
		if !freshGrid.Insert(e) {
			t.Fatalf("freshGrid.Insert failed for entity %d", e.ID)
		}
	}

	freshState := director.NewState(freshGrid, state.ZoneGrid, state.Entities, state.BoundRules)
	return director.NewScoreDirector(freshState).CalculateTotalScore()
}

// `TestScoreDirectorFuzz100k` runs 100,000 random `MoveOp` steps across
// collision, zone, separation, and proximity rules to verify three invariants:
// 1. incremental `ApplyMove` deltas never drift from `CalculateTotalScore`
// 2. incremental `EntityGrid.Move` updates match a freshly built `EntityGrid`
// 3. `RevertMove` restores both the exact previous `Score` and entity `Pose` values
func TestScoreDirectorFuzz100k(t *testing.T) {
	rng := rand.New(rand.NewPCG(42, 2026))

	RunDirectorTest(t, DirectorTestCase{
		Name:     "100k random moves match full score and fresh grid without drift",
		Entities: fuzzEntities(rng),
		Zones: []zones.TestZone{
			{ID: 1, Name: "no-go-1", Anchor: geometry.Point64{X: -15, Y: -15, Z: -10}, W: 10, H: 10, D: 20},
			{ID: 2, Name: "no-go-2", Anchor: geometry.Point64{X: 10, Y: 5, Z: -5}, W: 10, H: 10, D: 15},
		},
		Rules: []rules.Rule{
			&rules.NoCollisionRule{Target: rules.Selector{MatchAny: true}, Obstacle: rules.Selector{MatchAny: true}},
			&rules.ZoneExclusionRule{Target: rules.Selector{MatchAny: true}, Zone: rules.Selector{MatchAny: true}},
			&rules.SeparationRule{Target: rules.Selector{MatchAny: true}, Obstacle: rules.Selector{MatchAny: true}, MinDistance: 3},
			&rules.ProximityRule{Target: rules.Selector{MatchAny: true}, To: rules.Selector{MatchAny: true}, MaxDist: 10},
		},
		Run: func(t *testing.T, rig *TestRig) {
			gen := solver.NewMoveGenerator(
				42,
				geometry.Point64{X: -fuzzAreaHalfSize, Y: -fuzzAreaHalfSize, Z: -fuzzAreaHalfSize / 2},
				geometry.Point64{X: fuzzAreaHalfSize, Y: fuzzAreaHalfSize, Z: fuzzAreaHalfSize / 2},
				solver.DefaultMoveWeights,
			)
			runningScore := rig.Director.CalculateTotalScore()

			for step := 0; step < fuzzSteps; step++ {
				m, ok := gen.NextRandom(rig.State)
				if !ok {
					t.Fatalf("step %d: NextRandom returned false", step)
				}
				prevScore := runningScore

				delta := rig.Director.ApplyMove(m)
				runningScore = runningScore.Add(delta)

				// check delta invariance against full evaluation on every step
				if full := rig.Director.CalculateTotalScore(); runningScore != full {
					t.Fatalf("step %d (%s): running=%+v != full=%+v (delta=%+v)", step, m.Kind, runningScore, full, delta)
				}

				// periodically rebuild `EntityGrid` from scratch to catch any `Grid.Move` drift
				if step%fuzzCheckInterval == 0 || step == fuzzSteps-1 {
					if fresh := freshGridScore(t, rig.State); fresh != runningScore {
						t.Fatalf("step %d (%s): fresh=%+v != running=%+v", step, m.Kind, fresh, runningScore)
					}
				}

				// randomly reject ~30% of moves to verify clean `RevertMove` rollback
				if rng.IntN(100) < fuzzRevertPercent {
					rig.Director.RevertMove(m)
					runningScore = prevScore
					if reverted := rig.Director.CalculateTotalScore(); reverted != prevScore {
						t.Fatalf("step %d (%s): reverted=%+v != prev=%+v", step, m.Kind, reverted, prevScore)
					}
					for i := uint8(0); i < m.Count; i++ {
						ed := m.Edits[i]
						if got := director.PoseOf(rig.Entities[ed.Entity]); got != ed.Before {
							t.Fatalf("step %d (%s): entity %d pose=%+v != before=%+v", step, m.Kind, ed.Entity, got, ed.Before)
						}
					}
				}
			}
		},
	})
}
