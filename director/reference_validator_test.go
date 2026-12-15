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
	"github.com/arrangio/core/tags"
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

// `freshGridScore` rebuilds a brand-new `EntityGrid` from `state.AllEntities`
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
	for _, e := range state.AllEntities {
		if !e.State.Placed {
			continue
		}
		if !freshGrid.Insert(e) {
			t.Fatalf("freshGrid.Insert failed for entity %d", e.ID)
		}
	}

	freshState := director.NewState(freshGrid, state.ZoneGrid, state.AllEntities, state.BoundRules)
	if len(state.Zones) > 0 {
		freshState.SetZones(state.Zones)
	}
	if state.Relational != nil {
		if err := freshState.SetRelational(state.Relational); err != nil {
			t.Fatalf("freshState.SetRelational failed: %v", err)
		}
	}
	if len(state.Aggregates) > 0 {
		clones := make([]director.StatefulIndex, len(state.Aggregates))
		for i, idx := range state.Aggregates {
			clones[i] = idx.Clone()
		}
		freshState.SetAggregates(clones...)
	}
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

// `fuzzDirectedUnplacedEval` checks both unplaced dependency and X ordering
type fuzzDirectedUnplacedEval struct{}

func (fuzzDirectedUnplacedEval) EvaluatePair(a, b *entity.Entity) float64 {
	if a.State.Placed && !b.State.Placed {
		return 2.0
	}
	if a.State.Placed && b.State.Placed && a.State.Anchor.X > b.State.Anchor.X {
		return float64(a.State.Anchor.X-b.State.Anchor.X) * 0.25
	}
	return 0
}

// `TestScoreDirectorRelationalFuzz100k` exercises local rules combined with `RelationalPlan`
// across 100,000 random moves including `PlaceOp`, `UnplaceOp`, `SwapOp`, static anchors,
// multiple metrics, and directed `EvalUnplaced` pair rules
func TestScoreDirectorRelationalFuzz100k(t *testing.T) {
	const (
		tagGroupA = 1
		tagGroupB = 2
		tagAnchor = 3
	)
	rng := rand.New(rand.NewPCG(99, 2026))

	movable := fuzzEntities(rng)
	for i := range movable {
		if i%2 == 0 {
			movable[i].Tags = []int{tagGroupA}
		} else {
			movable[i].Tags = []int{tagGroupB}
		}
	}

	// place one static anchor before movable entities and one after to verify `AllEntities` partitioning
	entities := make([]entity.TestEntity, 0, len(movable)+2)
	entities = append(entities, entity.TestEntity{
		ID: 101, IsStatic: true, Tags: []int{tagAnchor},
		Anchor: geometry.Point64{X: -18, Y: 0, Z: 0}, W: 2, H: 2, D: 2,
	})
	entities = append(entities, movable...)
	entities = append(entities, entity.TestEntity{
		ID: 102, IsStatic: true, Tags: []int{tagAnchor},
		Anchor: geometry.Point64{X: 18, Y: 0, Z: 0}, W: 2, H: 2, D: 2,
	})

	RunDirectorTest(t, DirectorTestCase{
		Name:     "100k random moves with RelationalPlan match full score and fresh grid",
		Entities: entities,
		Zones: []zones.TestZone{
			{ID: 1, Name: "no-go-1", Anchor: geometry.Point64{X: -15, Y: -15, Z: -10}, W: 10, H: 10, D: 20},
			{ID: 2, Name: "no-go-2", Anchor: geometry.Point64{X: 10, Y: 5, Z: -5}, W: 10, H: 10, D: 15},
		},
		Rules: []rules.Rule{
			&rules.NoCollisionRule{Target: rules.Selector{MatchAny: true}, Obstacle: rules.Selector{MatchAny: true}},
			&rules.ZoneExclusionRule{Target: rules.Selector{MatchAny: true}, Zone: rules.Selector{MatchAny: true}},
			&rules.SeparationRule{Target: rules.Selector{MatchAny: true}, Obstacle: rules.Selector{MatchAny: true}, MinDistance: 3},
		},
		Run: func(t *testing.T, rig *TestRig) {
			selA := rules.Selector{Mask: tags.NewMask().With(tagGroupA)}
			selB := rules.Selector{Mask: tags.NewMask().With(tagGroupB)}
			selAnchor := rules.Selector{Mask: tags.NewMask().With(tagAnchor)}

			plan, err := director.CompileRelational(rig.State, director.RelationalSpecs{
				DistanceRules: []rules.DistanceRule{
					{From: rules.ByID(1), To: rules.ByID(2), Bounds: rules.BandBounds(4, 18), Metric: geometry.L2Metric{}, IsHard: true, Weight: 1.5},
					{From: rules.ByID(3), To: rules.ByID(101), Bounds: rules.MaxBounds(20), Metric: geometry.L1Metric{}, Weight: 0.75},
					{From: rules.ByID(4), To: rules.ByID(5), Bounds: rules.AttractBounds(), Metric: geometry.LInfMetric{}, Weight: 0.5},
					{From: selA, To: selAnchor, Bounds: rules.MaxBounds(25), Metric: geometry.L1Metric{}, Weight: 1.0},
					{From: selA, To: selB, Bounds: rules.MinBounds(5), Metric: geometry.L2Metric{}, Weight: 0.5},
				},
				PairRules: []rules.PairRule{
					{From: rules.ByID(1), To: rules.ByID(2), Eval: fuzzDirectedUnplacedEval{}, Ordered: true, EvalUnplaced: true, IsHard: true, Weight: 2.0},
					{From: selA, To: selB, Eval: fuzzDirectedUnplacedEval{}, Ordered: true, EvalUnplaced: true, Weight: 0.5},
				},
			})
			if err != nil {
				t.Fatalf("CompileRelational failed: %v", err)
			}
			if err := rig.State.SetRelational(plan); err != nil {
				t.Fatalf("SetRelational failed: %v", err)
			}

			sd := director.NewScoreDirector(rig.State)
			gen := solver.NewMoveGenerator(
				99,
				geometry.Point64{X: -fuzzAreaHalfSize, Y: -fuzzAreaHalfSize, Z: -fuzzAreaHalfSize / 2},
				geometry.Point64{X: fuzzAreaHalfSize, Y: fuzzAreaHalfSize, Z: fuzzAreaHalfSize / 2},
				solver.DefaultMoveWeights,
			)
			runningScore := sd.CalculateTotalScore()

			for step := 0; step < fuzzSteps; step++ {
				var m director.MoveOp
				var ok bool
				if rng.IntN(100) < 10 {
					idx := rng.IntN(len(rig.State.Entities))
					if rig.State.IsPlaced(idx) {
						m = director.UnplaceOp(rig.State, idx)
						ok = true
					}
				}
				if !ok {
					m, ok = gen.NextRandom(rig.State)
					if !ok {
						t.Fatalf("step %d: NextRandom returned false", step)
					}
				}
				prevScore := runningScore

				delta := sd.ApplyMove(m)
				runningScore = runningScore.Add(delta)

				if full := sd.CalculateTotalScore(); runningScore != full {
					t.Fatalf("step %d (%s): running=%+v != full=%+v (delta=%+v)", step, m.Kind, runningScore, full, delta)
				}

				if step%fuzzCheckInterval == 0 || step == fuzzSteps-1 {
					if fresh := freshGridScore(t, rig.State); fresh != runningScore {
						t.Fatalf("step %d (%s): fresh=%+v != running=%+v", step, m.Kind, fresh, runningScore)
					}
				}

				if rng.IntN(100) < fuzzRevertPercent {
					sd.RevertMove(m)
					runningScore = prevScore
					if reverted := sd.CalculateTotalScore(); reverted != prevScore {
						t.Fatalf("step %d (%s): reverted=%+v != prev=%+v", step, m.Kind, reverted, prevScore)
					}
					for i := uint8(0); i < m.Count; i++ {
						ed := m.Edits[i]
						if got := rig.State.PoseOf(ed.Entity); got != ed.Before {
							t.Fatalf("step %d (%s): entity %d pose=%+v != before=%+v", step, m.Kind, ed.Entity, got, ed.Before)
						}
					}
				}
			}
		},
	})
}
