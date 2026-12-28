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
	combinedFuzzSteps = 20_000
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

// `assertSlotGroupInvariants` checks consistency between `SlotGroup` sparse sets and `State.SlotOf`
func assertSlotGroupInvariants(t *testing.T, state *director.State) {
	t.Helper()
	for sgIdx, sg := range state.SlotGroups {
		if len(sg.FreeSlots) > len(sg.Slots) {
			t.Fatalf("slot group %d: FreeSlots len %d > Slots len %d", sgIdx, len(sg.FreeSlots), len(sg.Slots))
		}
		freeSeen := make(map[int32]bool, len(sg.FreeSlots))
		for pos, slot := range sg.FreeSlots {
			if slot < 0 || int(slot) >= len(sg.Slots) {
				t.Fatalf("slot group %d: invalid free slot %d at pos %d", sgIdx, slot, pos)
			}
			if freeSeen[slot] {
				t.Fatalf("slot group %d: duplicate free slot %d", sgIdx, slot)
			}
			freeSeen[slot] = true
			if sg.Occupants[slot] != -1 {
				t.Fatalf("slot group %d: free slot %d has occupant %d", sgIdx, slot, sg.Occupants[slot])
			}
		}
		for slot, occ := range sg.Occupants {
			s := int32(slot) // #nosec G115 -- slot count fits in int32
			if occ == -1 {
				if !freeSeen[s] {
					t.Fatalf("slot group %d: empty slot %d missing from FreeSlots", sgIdx, slot)
				}
				continue
			}
			if freeSeen[s] {
				t.Fatalf("slot group %d: occupied slot %d present in FreeSlots", sgIdx, slot)
			}
			if occ < 0 || int(occ) >= len(state.Entities) {
				t.Fatalf("slot group %d: slot %d has invalid occupant %d", sgIdx, slot, occ)
			}
			if !state.IsPlaced(int(occ)) || state.SlotOf(int(occ)) != s {
				t.Fatalf("slot group %d: slot %d occupant %d mismatch (placed=%v slot=%d)", sgIdx, slot, occ, state.IsPlaced(int(occ)), state.SlotOf(int(occ)))
			}
		}
	}
	for i := range state.Entities {
		slot := state.SlotOf(i)
		if !state.IsPlaced(i) || i >= len(state.Domains) || state.Domains[i].Kind != director.DomainSlots {
			if slot != director.NoSlot {
				t.Fatalf("entity %d: unexpected slot %d (placed=%v)", i, slot, state.IsPlaced(i))
			}
			continue
		}
		sg := state.SlotGroups[state.Domains[i].SlotGroup]
		if slot != director.NoSlot && (slot < 0 || int(slot) >= len(sg.Occupants) || sg.Occupants[slot] != int32(i)) {
			t.Fatalf("entity %d: slot %d occupant mismatch", i, slot)
		}
	}
}

// `freshGridScore` rebuilds a brand-new `EntityGrid` from `state.AllEntities`
// and evaluates the full score to catch any `Grid.Move` or delta drift
func freshGridScore(t *testing.T, state *director.State) director.Score {
	t.Helper()

	wMin, wMax := state.EntityGrid.WorldBounds()
	maxSpan := max(uint64(wMax.X-wMin.X), uint64(wMax.Y-wMin.Y), uint64(wMax.Z-wMin.Z))
	var shiftBits uint8 = 3
	for shiftBits < 30 && (maxSpan>>shiftBits) > 64 {
		shiftBits++
	}
	eCap := len(state.AllEntities) * 8
	if eCap < 64 {
		eCap = 64
	}
	freshGrid, err := grid.NewGrid[*entity.Entity](
		shiftBits,
		wMin.X, wMin.Y, wMin.Z,
		wMax.X, wMax.Y, wMax.Z,
		eCap,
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
						if got := rig.State.PoseOf(ed.Entity); got != ed.Before {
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

// `TestScoreDirectorCombinedFuzz` builds a scene via `Builder` (auto cell size) combining all 4 plans,
// `SlotGroup`, rotated offset `VoxelShape`, `NavGridMetric`, static obstacles, and hostile edge moves
func TestScoreDirectorCombinedFuzz(t *testing.T) {
	rng := rand.New(rand.NewPCG(2026, 42))
	const (
		tagBox   = 1
		tagSlot  = 2
		tagWall  = 3
		tagZone  = 4
		wMinX    = -40
		wMaxX    = 40
		wMinZ    = -20
		wMaxZ    = 20
	)
	wMin := geometry.Point64{X: wMinX, Y: wMinX, Z: wMinZ}
	wMax := geometry.Point64{X: wMaxX, Y: wMaxX, Z: wMaxZ}
	facings := &geometry.Facings{"front": {X: 0, Y: 1, Z: 0}}

	b := director.NewBuilder(wMin, wMax, 0)

	// static wall obstacle
	wall := entity.BuildTestEntity(entity.TestEntity{
		ID: 100, IsStatic: true, Tags: []int{tagWall},
		Anchor: geometry.Point64{X: 0, Y: -10, Z: -5}, W: 6, H: 20, D: 10,
	})
	b.AddEntities(wall)

	// box-domain entities including an offset `VoxelShape`
	voxelShape := geometry.NewVoxelShape([]geometry.Point{
		{X: 1, Y: 0, Z: 0},
		{X: 2, Y: 0, Z: 0},
		{X: 2, Y: 1, Z: 0},
	})
	voxelDef := entity.NewEntityDef(false, geometry.RotAxisZ, []float64{1.5}, voxelShape, facings)
	voxelEnt := entity.NewEntity(voxelDef, 1, tags.NewMask(tagBox), geometry.Point64{X: -12, Y: 0, Z: 0})
	b.AddEntities(voxelEnt)
	b.SetDomain(1, director.PlacementDomain{
		Kind: director.DomainBox,
		Min:  geometry.Point64{X: -30, Y: -30, Z: -10},
		Max:  geometry.Point64{X: 30, Y: 30, Z: 10},
		Step: geometry.Point64{X: 1, Y: 1, Z: 1},
	})

	for id := uint64(2); id <= 7; id++ {
		mask := geometry.RotAll24
		if id%2 == 0 {
			mask = geometry.RotNone
		}
		box, err := geometry.NewBox(3, 2, 2)
		if err != nil {
			t.Fatal(err)
		}
		def := entity.NewEntityDef(false, mask, []float64{float64(id) * 0.4}, box, facings)
		e := entity.NewEntity(def, id, tags.NewMask(tagBox), geometry.Point64{
			X: int64(-20 + int(id)*4), Y: int64(-6 + int(id)*2), Z: 0,
		})
		b.AddEntities(e)
		b.SetDomain(id, director.PlacementDomain{
			Kind: director.DomainBox,
			Min:  geometry.Point64{X: -30, Y: -30, Z: -10},
			Max:  geometry.Point64{X: 30, Y: 30, Z: 10},
			Step: geometry.Point64{X: 1, Y: 1, Z: 1},
		})
	}

	// slot-domain entities sharing one `SlotGroup`
	slots := []director.SlotDef{
		{Anchor: geometry.Point64{X: -25, Y: 15, Z: 0}},
		{Anchor: geometry.Point64{X: -15, Y: 15, Z: 0}},
		{Anchor: geometry.Point64{X: 15, Y: 15, Z: 0}},
		{Anchor: geometry.Point64{X: 25, Y: 15, Z: 0}},
		{Anchor: geometry.Point64{X: 25, Y: -15, Z: 0}},
	}
	sgIdx := b.AddSlotGroup(director.NewSlotGroup(slots))
	slotDom := director.PlacementDomain{Kind: director.DomainSlots, SlotGroup: sgIdx}
	for i := 0; i < 4; i++ {
		id := uint64(8 + i)
		e := entity.BuildTestEntity(entity.TestEntity{
			ID: id, Tags: []int{tagSlot}, W: 2, H: 2, D: 2, RotationMask: geometry.RotAxisZ,
		})
		e.Def.Props = []float64{0.7}
		b.AddEntities(e).SetDomain(id, slotDom)
		if i < 3 {
			b.SetEntitySlot(id, int32(i), true)
		} else {
			b.SetEntitySlot(id, director.NoSlot, false)
		}
	}

	// two adjacent zones covering the play area
	z1 := zones.BuildTestZone(zones.TestZone{ID: 1, Name: "west", Tags: []int{tagZone}, Anchor: geometry.Point64{X: -40, Y: -40, Z: -20}, W: 40, H: 80, D: 40})
	z2 := zones.BuildTestZone(zones.TestZone{ID: 2, Name: "east", Tags: []int{tagZone}, Anchor: geometry.Point64{X: 0, Y: -40, Z: -20}, W: 40, H: 80, D: 40})
	b.AddZones(z1, z2)

	wallMin, wallMax := wall.WorldBounds()
	nav, err := geometry.NewNavGridMetric(geometry.NavGridConfig{
		WorldMin: geometry.Point64{X: wMinX, Y: wMinX, Z: wMinZ},
		WorldMax: geometry.Point64{X: wMaxX, Y: wMaxX, Z: wMaxZ},
		Step:     10,
		Force2D:  true,
	}, []geometry.Bounds64{{Min: wallMin, Max: wallMax}})
	if err != nil {
		t.Fatalf("NewNavGridMetric failed: %v", err)
	}

	anySel := rules.Selector{MatchAny: true}
	b.AddHardRule(&rules.ContainmentRule{Target: anySel, Min: wMin, Max: wMax}).
		AddSoftRule(&rules.OrientationRule{Target: rules.Selector{Mask: tags.NewMask(tagBox)}, Marker: "front", TargetVector: geometry.Point64{X: 0, Y: 1, Z: 0}}, 1.0).
		AddHardRule(&rules.ZoneExclusionRule{Target: rules.Selector{Mask: tags.NewMask(tagBox)}, Zone: rules.ByID(1)}).
		AddHardRule(&rules.NoCollisionRule{Target: anySel, Obstacle: anySel}).
		AddHardRule(&rules.ClearanceRule{Target: rules.Selector{Mask: tags.NewMask(tagBox)}, Obstacle: rules.Selector{Mask: tags.NewMask(tagWall)}, Padding: geometry.Point64{X: 2, Y: 2, Z: 0}}).
		AddSoftRule(&rules.AlignmentRule{Target: rules.Selector{Mask: tags.NewMask(tagBox)}, Axis: rules.AxisY, Radius: 12}, 0.5).
		AddSoftRule(rules.DistanceRule{From: rules.ByID(1), To: rules.ByID(2), Bounds: rules.MaxBounds(15), Metric: nav}, 1.0).
		AddHardRule(rules.DistanceRule{From: rules.ByID(8), To: rules.ByID(9), Bounds: rules.BandBounds(5, 35), Metric: geometry.L1Metric{}}).
		AddSoftRule(rules.PairRule{From: rules.ByID(1), To: rules.ByID(8), Eval: fuzzDirectedUnplacedEval{}, Ordered: true, EvalUnplaced: true}, 0.5).
		AddHardRule(rules.UnplacedPenaltyRule{Target: anySel, Penalty: 10}).
		AddHardRule(rules.ZoneLoadRule{Target: anySel, ZoneSelector: rules.Selector{Mask: tags.NewMask(tagZone)}, PropIndex: 0, HasMaxCount: true, MaxCount: 5, HasMaxProp: true, MaxProp: 6.0, ActiveZonePenalty: 5}).
		AddSoftRule(rules.BoundingBoxRule{Target: anySel, Axes: rules.BBoxAxesXY, Mode: rules.BBoxSumSpans}, 1.0)

	state, err := b.Build()
	if err != nil {
		t.Fatalf("Builder.Build failed: %v", err)
	}
	sd := director.NewScoreDirector(state)
	gen := solver.NewMoveGenerator(2026, geometry.Point64{X: -30, Y: -30, Z: -10}, geometry.Point64{X: 30, Y: 30, Z: 10}, solver.DefaultMoveWeights)

	assertSlotGroupInvariants(t, state)
	runningScore := sd.CalculateTotalScore()
	if fresh := freshGridScore(t, state); fresh != runningScore {
		t.Fatalf("initial fresh=%+v != running=%+v", fresh, runningScore)
	}

	for step := 0; step < combinedFuzzSteps; step++ {
		var m director.MoveOp
		var ok bool
		switch rng.IntN(20) {
		case 0:
			// empty no-op move
			m = director.MoveOp{}
			ok = true
		case 1:
			// self-swap no-op
			idx := rng.IntN(len(state.Entities))
			m = director.SwapOp(state, idx, idx)
			ok = true
		case 2:
			// illegal rotation attempt (returns no-op on RotNone entities)
			idx := rng.IntN(len(state.Entities))
			m = director.RotationOp(state, idx, 3)
			ok = true
		case 3:
			// unplace (including already-unplaced)
			idx := rng.IntN(len(state.Entities))
			m = director.UnplaceOp(state, idx)
			ok = true
		default:
			m, ok = gen.NextRandom(state)
		}
		if !ok {
			continue
		}

		prevScore := runningScore
		delta := sd.ApplyMove(m)
		runningScore = runningScore.Add(delta)

		if full := sd.CalculateTotalScore(); runningScore != full {
			t.Fatalf("step %d (%s): running=%+v != full=%+v (delta=%+v)", step, m.Kind, runningScore, full, delta)
		}
		if step%fuzzCheckInterval == 0 || step == combinedFuzzSteps-1 {
			assertSlotGroupInvariants(t, state)
			if fresh := freshGridScore(t, state); fresh != runningScore {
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
				if got := state.PoseOf(ed.Entity); got != ed.Before {
					t.Fatalf("step %d (%s): entity %d pose=%+v != before=%+v", step, m.Kind, ed.Entity, got, ed.Before)
				}
			}
		}
	}
}
