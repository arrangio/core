package solver

import (
	"testing"
	"time"

	"github.com/arrangio/core/director"
	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
	"github.com/arrangio/core/rules"
	"github.com/arrangio/core/tags"
	"github.com/arrangio/core/zones"
)

func buildBoxScene(t testing.TB, count int, placed bool) (*director.State, *director.ScoreDirector) {
	t.Helper()
	b := director.NewBuilder(geometry.Point64{X: 0, Y: 0, Z: 0}, geometry.Point64{X: 100, Y: 100, Z: 100}, 16)
	for i := 0; i < count; i++ {
		e := entity.BuildTestEntity(entity.TestEntity{
			ID:           uint64(i + 1),
			W:            15,
			H:            15,
			D:            15,
			RotationMask: geometry.RotAll24,
			Anchor:       geometry.Point64{X: int64((i * 7) % 70), Y: int64((i * 11) % 70), Z: 0},
		})
		e.State.Placed = placed
		b.AddEntities(e)
		b.SetDomain(e.ID, director.PlacementDomain{
			Kind: director.DomainBox,
			Min:  geometry.Point64{X: 0, Y: 0, Z: 0},
			Max:  geometry.Point64{X: 99, Y: 99, Z: 99},
			Step: geometry.Point64{X: 1, Y: 1, Z: 1},
		})
	}
	b.AddHardRule(&rules.NoCollisionRule{Target: rules.Selector{MatchAny: true}, Obstacle: rules.Selector{MatchAny: true}})
	b.AddHardRule(&rules.ContainmentRule{
		Target: rules.Selector{MatchAny: true},
		Min:    geometry.Point64{X: 0, Y: 0, Z: 0},
		Max:    geometry.Point64{X: 100, Y: 100, Z: 100},
	})
	b.AddSoftRule(&rules.BoundingBoxRule{Target: rules.Selector{MatchAny: true}, Axes: rules.BBoxAxesXYZ}, 1.0)

	state, err := b.Build()
	if err != nil {
		t.Fatalf("build box scene: %v", err)
	}
	return state, director.NewScoreDirector(state)
}

func buildSlotScene(t testing.TB, numEntities, numSlots int) (*director.State, *director.ScoreDirector) {
	t.Helper()
	b := director.NewBuilder(geometry.Point64{X: 0, Y: 0, Z: 0}, geometry.Point64{X: 1000, Y: 200, Z: 100}, 32)
	slots := make([]director.SlotDef, numSlots)
	for i := 0; i < numSlots; i++ {
		slots[i] = director.SlotDef{
			Anchor: geometry.Point64{X: int64(i * 10), Y: 10, Z: 0},
		}
	}
	sg := director.NewSlotGroup(slots)
	sgIdx := b.AddSlotGroup(sg)

	for i := 0; i < numEntities; i++ {
		e := entity.BuildTestEntity(entity.TestEntity{
			ID:           uint64(i + 1),
			W:            4,
			H:            4,
			D:            4,
			RotationMask: geometry.RotNone,
		})
		e.State.Placed = true
		b.AddEntities(e)
		b.SetDomain(e.ID, director.PlacementDomain{
			Kind:      director.DomainSlots,
			SlotGroup: sgIdx,
		})
		b.SetEntitySlot(e.ID, int32(i), true)
	}

	for i := 0; i < numEntities-1; i++ {
		b.AddSoftRule(&rules.DistanceRule{
			From:   rules.ByID(uint64(i + 1)),
			To:     rules.ByID(uint64(i + 2)),
			Bounds: rules.AttractBounds(),
			Metric: geometry.L1Metric{},
		}, 1.0)
	}

	state, err := b.Build()
	if err != nil {
		t.Fatalf("build slot scene: %v", err)
	}
	return state, director.NewScoreDirector(state)
}

func TestPlacersAndZeroDrift(t *testing.T) {
	t.Run("ExtremePointsPlacer", func(t *testing.T) {
		state, sd := buildBoxScene(t, 20, false)
		score := NewExtremePointsPlacer(ExtremePointsConfig{Seed: 7}).Place(sd)
		if got := sd.CalculateTotalScore(); score != got {
			t.Fatalf("score mismatch: got %+v, want %+v", score, got)
		}
		if !score.IsFeasible() {
			t.Fatalf("expected feasible placement, got %+v", score)
		}
		for i := range state.Entities {
			if !state.IsPlaced(i) {
				t.Fatalf("entity %d was not placed", i)
			}
		}
	})

	t.Run("SlotGreedyPlacer", func(t *testing.T) {
		b := director.NewBuilder(geometry.Point64{X: 0, Y: 0, Z: 0}, geometry.Point64{X: 400, Y: 100, Z: 100}, 16)
		slots := make([]director.SlotDef, 10)
		for i := range slots {
			slots[i] = director.SlotDef{Anchor: geometry.Point64{X: int64(i * 20), Y: 10, Z: 0}}
		}
		sg := director.NewSlotGroup(slots)
		sgIdx := b.AddSlotGroup(sg)
		for i := 0; i < 6; i++ {
			e := entity.BuildTestEntity(entity.TestEntity{
				ID:           uint64(i + 1),
				W:            5,
				H:            5,
				D:            5,
				RotationMask: geometry.RotNone,
			})
			e.State.Placed = false
			b.AddEntities(e)
			b.SetDomain(e.ID, director.PlacementDomain{Kind: director.DomainSlots, SlotGroup: sgIdx})
			b.SetEntitySlot(e.ID, director.NoSlot, false)
		}
		b.AddSoftRule(&rules.DistanceRule{
			From:   rules.ByID(1),
			To:     rules.ByID(2),
			Bounds: rules.AttractBounds(),
			Metric: geometry.L1Metric{},
		}, 5.0)
		b.AddZones(zones.BuildTestZone(zones.TestZone{
			ID: 1, Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}, W: 400, H: 100, D: 100, Tags: []int{1},
		}))
		b.AddHardRule(&rules.ZoneLoadRule{
			Target:       rules.Selector{MatchAny: true},
			ZoneSelector: rules.Selector{Mask: tags.NewMask().With(1)},
			MaxCount:     6,
			HasMaxCount:  true,
		})
		state, err := b.Build()
		if err != nil {
			t.Fatalf("build slot scene: %v", err)
		}
		sd := director.NewScoreDirector(state)
		score := NewSlotGreedyPlacer(SlotGreedyConfig{Seed: 3}).Place(sd)
		if got := sd.CalculateTotalScore(); score != got {
			t.Fatalf("score mismatch: got %+v, want %+v", score, got)
		}
		if !score.IsFeasible() {
			t.Fatalf("expected feasible slot placement, got %+v", score)
		}
		for i := range state.Entities {
			if !state.IsPlaced(i) {
				t.Fatalf("entity %d unplaced", i)
			}
		}
	})
}

func TestLocalSearchSolverModesAndLNS(t *testing.T) {
	modes := []struct {
		name      string
		mode      RelaxationMode
		enableLNS bool
	}{
		{name: "RelaxStrict", mode: RelaxStrict},
		{name: "RelaxFixed", mode: RelaxFixed},
		{name: "RelaxAdaptive", mode: RelaxAdaptive},
		{name: "RelaxAdaptiveLNS", mode: RelaxAdaptive, enableLNS: true},
	}

	for _, tc := range modes {
		t.Run(tc.name, func(t *testing.T) {
			_, sd := buildBoxScene(t, 14, true)
			cfg := DefaultLocalSearchConfig()
			cfg.Seed = 42
			cfg.MaxIterations = 15_000
			cfg.Mode = tc.mode
			cfg.EnableLNS = tc.enableLNS
			cfg.LNSStagnation = 2000

			res := NewLocalSearchSolver(sd, cfg).Solve()
			recomputed := sd.CalculateTotalScore()
			if res.FinalScore != recomputed {
				t.Fatalf("score drift: result=%+v recomputed=%+v", res.FinalScore, recomputed)
			}
			if !res.HasFeasible || !res.FinalScore.IsFeasible() {
				t.Fatalf("expected feasible solution, got %+v", res.FinalScore)
			}
		})
	}
}

func TestLocalSearchLargeScale(t *testing.T) {
	const n = 5000
	b := director.NewBuilder(geometry.Point64{X: 0, Y: 0, Z: 0}, geometry.Point64{X: 500, Y: 500, Z: 100}, 16)
	for i := 0; i < n; i++ {
		placed := i%2 == 0
		anchor := geometry.Point64{
			X: int64((i * 13) % 480),
			Y: int64((i * 29) % 480),
			Z: int64((i * 7) % 80),
		}
		e := entity.BuildTestEntity(entity.TestEntity{
			ID:           uint64(i + 1),
			W:            8,
			H:            8,
			D:            8,
			RotationMask: geometry.RotNone,
			Anchor:       anchor,
		})
		e.State.Placed = placed
		b.AddEntities(e)
		b.SetDomain(e.ID, director.PlacementDomain{
			Kind: director.DomainBox,
			Min:  geometry.Point64{X: 0, Y: 0, Z: 0},
			Max:  geometry.Point64{X: 499, Y: 499, Z: 99},
			Step: geometry.Point64{X: 1, Y: 1, Z: 1},
		})
	}
	b.AddHardRule(&rules.NoCollisionRule{Target: rules.Selector{MatchAny: true}, Obstacle: rules.Selector{MatchAny: true}})
	b.AddHardRule(&rules.ContainmentRule{
		Target: rules.Selector{MatchAny: true},
		Min:    geometry.Point64{X: 0, Y: 0, Z: 0},
		Max:    geometry.Point64{X: 500, Y: 500, Z: 100},
	})

	state, err := b.Build()
	if err != nil {
		t.Fatalf("build large scene: %v", err)
	}
	sd := director.NewScoreDirector(state)

	start := time.Now()
	NewExtremePointsPlacer(ExtremePointsConfig{Seed: 7, MaxFrontier: 64, AllowInfeasible: true}).Place(sd)
	cfg := DefaultLocalSearchConfig()
	cfg.Seed = 42
	cfg.MaxIterations = 10_000
	cfg.Mode = RelaxAdaptive
	cfg.EnableLNS = false
	res := NewLocalSearchSolver(sd, cfg).Solve()
	elapsed := time.Since(start)

	recomputed := sd.CalculateTotalScore()
	if res.FinalScore != recomputed {
		t.Fatalf("score drift: result=%+v recomputed=%+v", res.FinalScore, recomputed)
	}
	t.Logf("N=%d finished in %v (%.0f moves/s)", n, elapsed, res.MovesPerSec)
}

func BenchmarkLocalSearchBoxMoves(b *testing.B) {
	_, sd := buildBoxScene(b, 25, true)
	cfg := DefaultLocalSearchConfig()
	cfg.Seed = 11
	cfg.TimeBudget = 0
	cfg.MaxIterations = b.N
	cfg.EnableLNS = false
	cfg.Mode = RelaxAdaptive

	ls := NewLocalSearchSolver(sd, cfg)
	b.ReportAllocs()
	b.ResetTimer()
	res := ls.Solve()
	b.StopTimer()

	if res.Iterations != b.N {
		b.Fatalf("expected %d iterations, got %d", b.N, res.Iterations)
	}
}

func BenchmarkLocalSearchSlotMoves(b *testing.B) {
	_, sd := buildSlotScene(b, 40, 80)
	cfg := DefaultLocalSearchConfig()
	cfg.Seed = 11
	cfg.TimeBudget = 0
	cfg.MaxIterations = b.N
	cfg.EnableLNS = false
	cfg.Mode = RelaxAdaptive

	ls := NewLocalSearchSolver(sd, cfg)
	b.ReportAllocs()
	b.ResetTimer()
	res := ls.Solve()
	b.StopTimer()

	if res.Iterations != b.N {
		b.Fatalf("expected %d iterations, got %d", b.N, res.Iterations)
	}
}

func TestLocalSearchDeterministicSeed(t *testing.T) {
	run := func() (director.Score, []director.Pose) {
		s, sd := buildBoxScene(t, 12, true)
		cfg := DefaultLocalSearchConfig()
		cfg.Seed = 12345
		cfg.TimeBudget = 0
		cfg.MaxIterations = 4000
		cfg.Mode = RelaxAdaptive
		cfg.EnableLNS = true
		cfg.LNSStagnation = 1000
		res := NewLocalSearchSolver(sd, cfg).Solve()
		poses := make([]director.Pose, len(s.Entities))
		for i := range s.Entities {
			poses[i] = s.PoseOf(i)
		}
		return res.FinalScore, poses
	}

	scoreA, posesA := run()
	scoreB, posesB := run()
	if scoreA != scoreB {
		t.Fatalf("expected identical score for same seed, got %+v vs %+v", scoreA, scoreB)
	}
	for i := range posesA {
		if posesA[i] != posesB[i] {
			t.Fatalf("pose mismatch at entity %d: %+v vs %+v", i, posesA[i], posesB[i])
		}
	}
}

func TestLocalSearchDomainSlotsAndUnplace(t *testing.T) {
	s, sd := buildSlotScene(t, 8, 12)
	cfg := DefaultLocalSearchConfig()
	cfg.Seed = 77
	cfg.TimeBudget = 0
	cfg.MaxIterations = 5000
	cfg.Mode = RelaxAdaptive
	cfg.AllowUnplace = true
	cfg.EnableLNS = true
	cfg.LNSStagnation = 1500

	res := NewLocalSearchSolver(sd, cfg).Solve()
	recomputed := sd.CalculateTotalScore()
	if res.FinalScore != recomputed {
		t.Fatalf("slot score drift: result=%+v recomputed=%+v", res.FinalScore, recomputed)
	}
	if len(s.Entities) != 8 {
		t.Fatalf("unexpected entity count: %d", len(s.Entities))
	}
}

func TestLocalSearchRelationalActiveSet(t *testing.T) {
	b := director.NewBuilder(
		geometry.Point64{X: 0, Y: 0, Z: 0},
		geometry.Point64{X: 200, Y: 50, Z: 50},
		16,
	)
	def := entity.NewEntityDef(false, geometry.RotNone, nil, geometry.Box{W: 4, H: 4, D: 4}, nil)
	e1 := entity.NewEntity(def, 1, tags.NewMask(), geometry.Point64{X: 0, Y: 0, Z: 0})
	e2 := entity.NewEntity(def, 2, tags.NewMask(), geometry.Point64{X: 100, Y: 0, Z: 0})
	e1.State.Placed = true
	e2.State.Placed = true
	b.AddEntities(e1, e2)
	b.AddHardRule(&rules.DistanceRule{
		From:   rules.ByID(1),
		To:     rules.ByID(2),
		Bounds: rules.BandBounds(0, 10),
		Metric: geometry.L1Metric{},
	})
	s, err := b.Build()
	if err != nil {
		t.Fatalf("build failed: %v", err)
	}
	sd := director.NewScoreDirector(s)
	cfg := DefaultLocalSearchConfig()
	cfg.Seed = 9
	cfg.MaxIterations = 100
	ls := NewLocalSearchSolver(sd, cfg)

	if v := ls.entityHardViolation(0); v <= 0 {
		t.Fatalf("expected positive hard violation from relational rule for entity 0, got %v", v)
	}
	if v := ls.entityLocalViolation(1); v <= 0 {
		t.Fatalf("expected positive local violation from relational rule for entity 1, got %v", v)
	}

	ls.rebuildActive()
	if len(ls.active.items) != 2 {
		t.Fatalf("expected both entities in active set, got %v", ls.active.items)
	}
}

func TestLocalSearchBudgetAndEmpty(t *testing.T) {
	cfg := DefaultLocalSearchConfig()
	cfg.TimeBudget = -time.Second
	cfg.MaxIterations = 0
	norm := normalizeLocalSearchConfig(cfg)
	if norm.TimeBudget != 0 || norm.MaxIterations <= 0 {
		t.Fatalf("expected finite budget, got TimeBudget=%v MaxIterations=%d", norm.TimeBudget, norm.MaxIterations)
	}

	empty := director.NewState(nil, nil, nil, nil)
	res := NewLocalSearchSolver(director.NewScoreDirector(empty), cfg).Solve()
	if res.Iterations != 0 || !res.HasFeasible {
		t.Fatalf("expected immediate empty result, got %+v", res)
	}
}

func TestPoseCheckpoint(t *testing.T) {
	s, sd := buildBoxScene(t, 4, true)
	cp := newPoseCheckpoint(len(s.Entities))

	for round := 0; round < 3; round++ {
		initial := make([]director.Pose, len(s.Entities))
		for i := range s.Entities {
			initial[i] = s.PoseOf(i)
		}
		cp.commit()

		m1 := director.TeleportOp(s, 0, geometry.Point64{X: int64(20 + round), Y: 20, Z: 0})
		sd.ApplyMove(m1)
		cp.recordMove(m1)

		m2 := director.SwapOp(s, 0, 1)
		sd.ApplyMove(m2)
		cp.recordMove(m2)

		m3 := director.TeleportOp(s, 2, geometry.Point64{X: 50, Y: int64(50 + round), Z: 0})
		sd.ApplyMove(m3)
		cp.recordMove(m3)

		cp.restore(sd)
		for i := range s.Entities {
			if got := s.PoseOf(i); got != initial[i] {
				t.Fatalf("round %d entity %d: got %+v, want %+v", round, i, got, initial[i])
			}
		}
		if len(cp.dirty) != 0 {
			t.Fatalf("round %d: expected empty dirty list after restore, got %v", round, cp.dirty)
		}
		for i, m := range cp.mark {
			if m {
				t.Fatalf("round %d: mark[%d] should be false after restore", round, i)
			}
		}
	}
}

func TestActiveSetTracksNeighbors(t *testing.T) {
	t.Run("local spatial collision", func(t *testing.T) {
		b := director.NewBuilder(
			geometry.Point64{X: 0, Y: 0, Z: 0},
			geometry.Point64{X: 100, Y: 100, Z: 100},
			16,
		)
		def := entity.NewEntityDef(false, geometry.RotNone, nil, geometry.Box{W: 10, H: 10, D: 10}, nil)
		e0 := entity.NewEntity(def, 1, tags.NewMask(), geometry.Point64{X: 0, Y: 0, Z: 0})
		e1 := entity.NewEntity(def, 2, tags.NewMask(), geometry.Point64{X: 20, Y: 0, Z: 0})
		e2 := entity.NewEntity(def, 3, tags.NewMask(), geometry.Point64{X: 60, Y: 0, Z: 0})
		e3 := entity.NewEntity(def, 4, tags.NewMask(), geometry.Point64{X: 62, Y: 0, Z: 0}) // keeps global state infeasible
		e0.State.Placed, e1.State.Placed, e2.State.Placed, e3.State.Placed = true, true, true, true
		b.AddEntities(e0, e1, e2, e3)
		b.AddHardRule(&rules.NoCollisionRule{
			Target:   rules.Selector{MatchAny: true},
			Obstacle: rules.Selector{MatchAny: true},
		})
		s, err := b.Build()
		if err != nil {
			t.Fatalf("build failed: %v", err)
		}
		sd := director.NewScoreDirector(s)
		ls := NewLocalSearchSolver(sd, DefaultLocalSearchConfig())
		score := sd.CalculateTotalScore()
		ls.rebuildActive()
		if ls.active.pos[1] >= 0 {
			t.Fatalf("expected entity 1 to start feasible and inactive")
		}

		// move entity 0 into collision with entity 1
		mIn := director.TeleportOp(s, 0, geometry.Point64{X: 18, Y: 0, Z: 0})
		score = score.Add(sd.ApplyMove(mIn))
		ls.updateActive(score, mIn)
		if ls.active.pos[0] < 0 || ls.active.pos[1] < 0 {
			t.Fatalf("expected both entity 0 and neighbor 1 in active set, pos=%v", ls.active.pos)
		}

		// move entity 0 back away from entity 1
		mOut := director.TeleportOp(s, 0, geometry.Point64{X: 0, Y: 0, Z: 0})
		score = score.Add(sd.ApplyMove(mOut))
		ls.updateActive(score, mOut)
		if ls.active.pos[0] >= 0 || ls.active.pos[1] >= 0 {
			t.Fatalf("expected both entity 0 and neighbor 1 removed from active set, pos=%v", ls.active.pos)
		}
	})

	t.Run("relational hard distance", func(t *testing.T) {
		b := director.NewBuilder(
			geometry.Point64{X: 0, Y: 0, Z: 0},
			geometry.Point64{X: 200, Y: 50, Z: 50},
			16,
		)
		def := entity.NewEntityDef(false, geometry.RotNone, nil, geometry.Box{W: 4, H: 4, D: 4}, nil)
		e0 := entity.NewEntity(def, 1, tags.NewMask(), geometry.Point64{X: 0, Y: 0, Z: 0})
		e1 := entity.NewEntity(def, 2, tags.NewMask(), geometry.Point64{X: 5, Y: 0, Z: 0})
		e2 := entity.NewEntity(def, 3, tags.NewMask(), geometry.Point64{X: 100, Y: 0, Z: 0})
		e3 := entity.NewEntity(def, 4, tags.NewMask(), geometry.Point64{X: 150, Y: 0, Z: 0})
		e0.State.Placed, e1.State.Placed, e2.State.Placed, e3.State.Placed = true, true, true, true
		b.AddEntities(e0, e1, e2, e3)
		b.AddHardRule(&rules.DistanceRule{
			From:   rules.ByID(1),
			To:     rules.ByID(2),
			Bounds: rules.BandBounds(0, 10),
			Metric: geometry.L1Metric{},
		})
		b.AddHardRule(&rules.DistanceRule{
			From:   rules.ByID(3),
			To:     rules.ByID(4),
			Bounds: rules.BandBounds(0, 10),
			Metric: geometry.L1Metric{},
		})
		s, err := b.Build()
		if err != nil {
			t.Fatalf("build failed: %v", err)
		}
		sd := director.NewScoreDirector(s)
		ls := NewLocalSearchSolver(sd, DefaultLocalSearchConfig())
		score := sd.CalculateTotalScore()
		ls.rebuildActive()
		if ls.active.pos[0] >= 0 || ls.active.pos[1] >= 0 {
			t.Fatalf("expected pair (0,1) to start inactive, pos=%v", ls.active.pos)
		}

		// pull entity 0 far away from entity 1
		mFar := director.TeleportOp(s, 0, geometry.Point64{X: 40, Y: 0, Z: 0})
		score = score.Add(sd.ApplyMove(mFar))
		ls.updateActive(score, mFar)
		if ls.active.pos[0] < 0 || ls.active.pos[1] < 0 {
			t.Fatalf("expected pair (0,1) added to active set, pos=%v", ls.active.pos)
		}

		// return entity 0 close to entity 1
		mNear := director.TeleportOp(s, 0, geometry.Point64{X: 0, Y: 0, Z: 0})
		score = score.Add(sd.ApplyMove(mNear))
		ls.updateActive(score, mNear)
		if ls.active.pos[0] >= 0 || ls.active.pos[1] >= 0 {
			t.Fatalf("expected pair (0,1) removed from active set, pos=%v", ls.active.pos)
		}
	})
}

func TestLAHCAcceptance(t *testing.T) {
	t.Run("adaptive mode accepts up to late energy", func(t *testing.T) {
		_, sd := buildBoxScene(t, 4, true)
		ls := NewLocalSearchSolver(sd, DefaultLocalSearchConfig())

		cur := director.Score{Hard: 0, Soft: 100 * director.ScoreScale}
		late := director.Score{Hard: 0, Soft: 150 * director.ScoreScale}

		nextWorseButOk := director.Score{Hard: 0, Soft: 140 * director.ScoreScale}
		if !ls.acceptMove(cur, nextWorseButOk, nextWorseButOk.Sub(cur), late, 1.0, false) {
			t.Fatalf("expected move <= late energy to be accepted")
		}

		nextTooWorse := director.Score{Hard: 0, Soft: 160 * director.ScoreScale}
		if ls.acceptMove(cur, nextTooWorse, nextTooWorse.Sub(cur), late, 1.0, false) {
			t.Fatalf("expected move > late energy to be rejected")
		}
	})

	t.Run("strict mode keeps feasibility and compares against late", func(t *testing.T) {
		_, sd := buildBoxScene(t, 4, true)
		cfg := DefaultLocalSearchConfig()
		cfg.Mode = RelaxStrict
		ls := NewLocalSearchSolver(sd, cfg)

		curFeas := director.Score{Hard: 0, Soft: 100 * director.ScoreScale}
		lateInfeas := director.Score{Hard: 5 * director.ScoreScale, Soft: 0}
		nextInfeas := director.Score{Hard: 1 * director.ScoreScale, Soft: 0}
		if ls.acceptMove(curFeas, nextInfeas, nextInfeas.Sub(curFeas), lateInfeas, 1.0, false) {
			t.Fatalf("expected feasible -> infeasible move to be rejected in strict mode")
		}

		lateFeas := director.Score{Hard: 0, Soft: 150 * director.ScoreScale}
		nextOk := director.Score{Hard: 0, Soft: 140 * director.ScoreScale}
		if !ls.acceptMove(curFeas, nextOk, nextOk.Sub(curFeas), lateFeas, 1.0, false) {
			t.Fatalf("expected feasible move <= late score to be accepted in strict mode")
		}

		nextBad := director.Score{Hard: 0, Soft: 160 * director.ScoreScale}
		if ls.acceptMove(curFeas, nextBad, nextBad.Sub(curFeas), lateFeas, 1.0, false) {
			t.Fatalf("expected feasible move > late score to be rejected in strict mode")
		}

		curInf := director.Score{Hard: 10, Soft: 100}
		nextWorseSoft := director.Score{Hard: 10, Soft: 1000}
		lateHigherHard := director.Score{Hard: 50, Soft: 0}
		if ls.acceptMove(curInf, nextWorseSoft, nextWorseSoft.Sub(curInf), lateHigherHard, 1.0, false) {
			t.Fatalf("expected infeasible soft worsening against higher-hard late to be rejected in strict mode")
		}
	})

	t.Run("stale infeasible late does not allow hard regression", func(t *testing.T) {
		_, sd := buildBoxScene(t, 4, true)
		ls := NewLocalSearchSolver(sd, DefaultLocalSearchConfig())

		cur := director.Score{Hard: 10, Soft: 100}
		nextWorseHard := director.Score{Hard: 20, Soft: 100}
		lateVeryInfeas := director.Score{Hard: 100, Soft: 100}
		if ls.acceptMove(cur, nextWorseHard, nextWorseHard.Sub(cur), lateVeryInfeas, 1.0, false) {
			t.Fatalf("expected move worsening hard to be rejected against stale infeasible late")
		}

		nextWorseSoft := director.Score{Hard: 10, Soft: 200}
		lateMoreInfeas := director.Score{Hard: 50, Soft: 100}
		if ls.acceptMove(cur, nextWorseSoft, nextWorseSoft.Sub(cur), lateMoreInfeas, 1.0, false) {
			t.Fatalf("expected uphill move to be rejected against more-infeasible late")
		}
	})
}

func TestLexicographicPolishing(t *testing.T) {
	_, sd := buildBoxScene(t, 4, true)
	ls := NewLocalSearchSolver(sd, DefaultLocalSearchConfig())

	const hugeSoft = 1_000_000_000 * director.ScoreScale
	const tinyLambda = 1e-6
	badLate := director.Score{Hard: 1000, Soft: hugeSoft}

	// feasible to infeasible must be rejected even with huge soft improvement and bad `late`
	curFeas := director.Score{Hard: 0, Soft: hugeSoft}
	nextInfeas := director.Score{Hard: 1, Soft: 0}
	if ls.acceptMove(curFeas, nextInfeas, nextInfeas.Sub(curFeas), badLate, tinyLambda, true) {
		t.Fatalf("expected feasible -> infeasible move to be rejected during polishing")
	}

	// lower `Hard` must be accepted even with huge soft worsening
	curInf := director.Score{Hard: 10, Soft: 0}
	nextLowerHard := director.Score{Hard: 9, Soft: hugeSoft}
	if !ls.acceptMove(curInf, nextLowerHard, nextLowerHard.Sub(curInf), badLate, tinyLambda, true) {
		t.Fatalf("expected hard-improving move to be accepted during polishing")
	}

	// higher `Hard` must be rejected even with huge soft improvement and bad `late`
	curInfHighSoft := director.Score{Hard: 10, Soft: hugeSoft}
	nextHigherHard := director.Score{Hard: 11, Soft: 0}
	if ls.acceptMove(curInfHighSoft, nextHigherHard, nextHigherHard.Sub(curInfHighSoft), badLate, tinyLambda, true) {
		t.Fatalf("expected hard-worsening move to be rejected during polishing")
	}

	// equal `Hard` compares `Soft` strictly and ignores `late`
	curEq := director.Score{Hard: 10, Soft: 100}
	nextBetterSoft := director.Score{Hard: 10, Soft: 50}
	if !ls.acceptMove(curEq, nextBetterSoft, nextBetterSoft.Sub(curEq), badLate, tinyLambda, true) {
		t.Fatalf("expected soft-improving move with equal hard to be accepted during polishing")
	}
	nextWorseSoft := director.Score{Hard: 10, Soft: 150}
	if ls.acceptMove(curEq, nextWorseSoft, nextWorseSoft.Sub(curEq), badLate, tinyLambda, true) {
		t.Fatalf("expected soft-worsening move with equal hard to be rejected during polishing")
	}
}

func TestLocalSearchScaleInvariance(t *testing.T) {
	buildScaled := func(softWeight float64) *director.ScoreDirector {
		b := director.NewBuilder(geometry.Point64{X: 0, Y: 0, Z: 0}, geometry.Point64{X: 100, Y: 100, Z: 100}, 16)
		for i := 0; i < 12; i++ {
			e := entity.BuildTestEntity(entity.TestEntity{
				ID:           uint64(i + 1),
				W:            15,
				H:            15,
				D:            15,
				RotationMask: geometry.RotAll24,
				Anchor:       geometry.Point64{X: int64((i * 7) % 70), Y: int64((i * 11) % 70), Z: 0},
			})
			e.State.Placed = true
			b.AddEntities(e)
			b.SetDomain(e.ID, director.PlacementDomain{
				Kind: director.DomainBox,
				Min:  geometry.Point64{X: 0, Y: 0, Z: 0},
				Max:  geometry.Point64{X: 99, Y: 99, Z: 99},
				Step: geometry.Point64{X: 1, Y: 1, Z: 1},
			})
		}
		b.AddHardRule(&rules.NoCollisionRule{Target: rules.Selector{MatchAny: true}, Obstacle: rules.Selector{MatchAny: true}})
		b.AddHardRule(&rules.ContainmentRule{
			Target: rules.Selector{MatchAny: true},
			Min:    geometry.Point64{X: 0, Y: 0, Z: 0},
			Max:    geometry.Point64{X: 100, Y: 100, Z: 100},
		})
		b.AddSoftRule(&rules.BoundingBoxRule{Target: rules.Selector{MatchAny: true}, Axes: rules.BBoxAxesXYZ}, softWeight)

		state, err := b.Build()
		if err != nil {
			t.Fatalf("build scaled scene (%g): %v", softWeight, err)
		}
		return director.NewScoreDirector(state)
	}

	run := func(scale float64) LocalSearchResult {
		cfg := DefaultLocalSearchConfig()
		cfg.Seed = 42
		cfg.MaxIterations = 15_000
		cfg.Mode = RelaxAdaptive
		return NewLocalSearchSolver(buildScaled(scale), cfg).Solve()
	}

	resLow := run(1e-3)
	resBase := run(1.0)
	resHigh := run(1e4)

	for _, tc := range []struct {
		name  string
		scale float64
		res   LocalSearchResult
	}{
		{"low", 1e-3, resLow},
		{"base", 1.0, resBase},
		{"high", 1e4, resHigh},
	} {
		if !tc.res.HasFeasible || !tc.res.FinalScore.IsFeasible() {
			t.Fatalf("%s (scale=%g): expected feasible solution, got %+v", tc.name, tc.scale, tc.res.FinalScore)
		}
	}

	normLow := resLow.FinalScore.SoftFloat() / 1e-3
	normBase := resBase.FinalScore.SoftFloat()
	normHigh := resHigh.FinalScore.SoftFloat() / 1e4
	if normBase > 0 {
		if normLow > 2.0*normBase || normLow < 0.5*normBase {
			t.Fatalf("normalized soft drifted at 1e-3: low=%v base=%v", normLow, normBase)
		}
		if normHigh > 2.0*normBase || normHigh < 0.5*normBase {
			t.Fatalf("normalized soft drifted at 1e4: high=%v base=%v", normHigh, normBase)
		}
	}

	highRatio := resHigh.FinalLambda / resBase.FinalLambda
	if highRatio < 1e3 || highRatio > 1e5 {
		t.Fatalf("lambda did not scale at 1e4: high=%v base=%v ratio=%v", resHigh.FinalLambda, resBase.FinalLambda, highRatio)
	}
	lowRatio := resLow.FinalLambda / resBase.FinalLambda
	if lowRatio < 1e-4 || lowRatio > 1e-2 {
		t.Fatalf("lambda did not scale at 1e-3: low=%v base=%v ratio=%v", resLow.FinalLambda, resBase.FinalLambda, lowRatio)
	}
}
