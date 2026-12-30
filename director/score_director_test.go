package director_test

import (
	"testing"

	"github.com/arrangio/core/director"
	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
	"github.com/arrangio/core/rules"
	"github.com/arrangio/core/tags"
)

func TestScoreDirector(t *testing.T) {
	tests := []DirectorTestCase{
		{
			Name: "TotalScore: fully colliding entities get 2 * ScoreScale",
			Entities: []entity.TestEntity{
				{ID: 1, Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}, W: 1, H: 1, D: 1},
				{ID: 2, Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}, W: 1, H: 1, D: 1},
			},
			Rules: []rules.Rule{
				&rules.NoCollisionRule{
					Target:   rules.Selector{MatchAny: true},
					Obstacle: rules.Selector{MatchAny: true},
				},
			},
			Run: func(t *testing.T, rig *TestRig) {
				score := rig.Director.CalculateTotalScore()
				want := director.Score{Hard: 2 * director.ScoreScale}
				if score != want {
					t.Errorf("expected total score %+v, got %+v", want, score)
				}
			},
		},
		{
			Name: "TotalScore: multiple rules applied together",
			Entities: []entity.TestEntity{
				{ID: 1, Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}, W: 2, H: 2, D: 2},
				{ID: 2, Anchor: geometry.Point64{X: 5, Y: 0, Z: 0}, W: 2, H: 2, D: 2}, // violates clearance
			},
			Rules: []rules.Rule{
				&rules.NoCollisionRule{
					Target:   rules.Selector{MatchAny: true},
					Obstacle: rules.Selector{MatchAny: true},
				},
				&rules.ClearanceRule{
					Target:   rules.Selector{MatchAny: true},
					Obstacle: rules.Selector{MatchAny: true},
					Padding:  geometry.Point64{X: 10, Y: 10, Z: 10},
				},
			},
			Run: func(t *testing.T, rig *TestRig) {
				score := rig.Director.CalculateTotalScore()
				if score.Hard <= 0 {
					t.Errorf("expected positive Hard violation due to clearance penalty, got %+v", score)
				}
			},
		},
		{
			Name: "Delta: resolve collision by moving entity far away",
			Entities: []entity.TestEntity{
				{ID: 1, Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}, W: 2, H: 2, D: 2},
				{ID: 2, Anchor: geometry.Point64{X: 1, Y: 1, Z: 1}, W: 2, H: 2, D: 2}, // colliding
				{ID: 3, Anchor: geometry.Point64{X: 100, Y: 100, Z: 100}, W: 2, H: 2, D: 2},
			},
			Rules: []rules.Rule{
				&rules.NoCollisionRule{
					Target:   rules.Selector{MatchAny: true},
					Obstacle: rules.Selector{MatchAny: true},
				},
			},
			Run: func(t *testing.T, rig *TestRig) {
				initialScore := rig.Director.CalculateTotalScore()

				delta := rig.Director.ApplyMove(director.TeleportOp(rig.State, 1, geometry.Point64{X: 10, Y: 0, Z: 0}))
				newTotalScore := rig.Director.CalculateTotalScore()

				wantDelta := director.Score{Hard: -2 * director.ScoreScale}
				if delta != wantDelta {
					t.Errorf("expected delta %+v, got %+v", wantDelta, delta)
				}

				if delta != newTotalScore.Sub(initialScore) {
					t.Errorf("ApplyMove = %+v, but actual difference is %+v", delta, newTotalScore.Sub(initialScore))
				}
			},
		},
		{
			Name: "Delta: move entity into collision",
			Entities: []entity.TestEntity{
				{ID: 1, Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}, W: 2, H: 2, D: 2},
				{ID: 2, Anchor: geometry.Point64{X: 10, Y: 0, Z: 0}, W: 2, H: 2, D: 2},
			},
			Rules: []rules.Rule{
				&rules.NoCollisionRule{
					Target:   rules.Selector{MatchAny: true},
					Obstacle: rules.Selector{MatchAny: true},
				},
			},
			Run: func(t *testing.T, rig *TestRig) {
				initialScore := rig.Director.CalculateTotalScore()

				delta := rig.Director.ApplyMove(director.TeleportOp(rig.State, 1, geometry.Point64{X: 0, Y: 0, Z: 0}))
				newTotalScore := rig.Director.CalculateTotalScore()

				wantDelta := director.Score{Hard: 4 * director.ScoreScale}
				if delta != wantDelta {
					t.Errorf("expected delta %+v, got %+v", wantDelta, delta)
				}

				if delta != newTotalScore.Sub(initialScore) {
					t.Errorf("ApplyMove = %+v, but actual difference is %+v", delta, newTotalScore.Sub(initialScore))
				}
			},
		},
		{
			Name: "Delta: moving entity outside max radius has no effect on distant entities",
			Entities: []entity.TestEntity{
				{ID: 1, Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}, W: 1, H: 1, D: 1},
				{ID: 2, Anchor: geometry.Point64{X: 100, Y: 100, Z: 100}, W: 1, H: 1, D: 1},
			},
			Rules: []rules.Rule{
				&rules.SeparationRule{
					Target:      rules.Selector{MatchAny: true},
					Obstacle:    rules.Selector{MatchAny: true},
					MinDistance: 10,
				},
			},
			Run: func(t *testing.T, rig *TestRig) {
				initialScore := rig.Director.CalculateTotalScore()

				delta := rig.Director.ApplyMove(director.TeleportOp(rig.State, 1, geometry.Point64{X: 150, Y: 150, Z: 150}))
				newTotalScore := rig.Director.CalculateTotalScore()
				if delta != (director.Score{}) {
					t.Errorf("expected zero delta, got %+v", delta)
				}

				if delta != newTotalScore.Sub(initialScore) {
					t.Errorf("ApplyMove = %+v, but actual difference is %+v", delta, newTotalScore.Sub(initialScore))
				}
			},
		},
		{
			Name: "Delta: static obstacle does not skew delta on MatchAny rule",
			Entities: []entity.TestEntity{
				{ID: 1, IsStatic: true, Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}, W: 2, H: 2, D: 2},
				{ID: 2, Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}, W: 2, H: 2, D: 2},
			},
			Rules: []rules.Rule{
				&rules.NoCollisionRule{
					Target:   rules.Selector{MatchAny: true},
					Obstacle: rules.Selector{MatchAny: true},
				},
			},
			Run: func(t *testing.T, rig *TestRig) {
				initialScore := rig.Director.CalculateTotalScore()

				delta := rig.Director.ApplyMove(director.TeleportOp(rig.State, 0, geometry.Point64{X: 10, Y: 0, Z: 0}))
				newTotalScore := rig.Director.CalculateTotalScore()

				wantDelta := director.Score{Hard: -2 * director.ScoreScale}
				if delta != wantDelta {
					t.Errorf("expected delta %+v, got %+v", wantDelta, delta)
				}

				if delta != newTotalScore.Sub(initialScore) {
					t.Errorf("ApplyMove = %+v, but actual difference is %+v", delta, newTotalScore.Sub(initialScore))
				}
			},
		},
	}

	for _, tc := range tests {
		RunDirectorTest(t, tc)
	}
}

type zeroAllocPairEval struct{}

func (zeroAllocPairEval) EvaluatePair(a, b *entity.Entity) float64 {
	if a.State.Placed && !b.State.Placed {
		return 1
	}
	if a.State.Anchor.X > b.State.Anchor.X {
		return float64(a.State.Anchor.X - b.State.Anchor.X)
	}
	return 0
}

func assertZeroAllocsShiftAndSwap(t *testing.T, sd *director.ScoreDirector, shift, swap director.MoveOp) {
	t.Helper()
	sd.ApplyMove(shift)
	sd.RevertMove(shift)
	sd.ApplyMove(swap)
	sd.RevertMove(swap)

	if allocs := testing.AllocsPerRun(100, func() {
		_ = sd.ApplyMove(shift)
		sd.RevertMove(shift)
	}); allocs != 0 {
		t.Errorf("SingleMove Apply+Revert allocated %.2f times/op, want 0", allocs)
	}

	if allocs := testing.AllocsPerRun(100, func() {
		_ = sd.ApplyMove(swap)
		sd.RevertMove(swap)
	}); allocs != 0 {
		t.Errorf("SwapMove Apply+Revert allocated %.2f times/op, want 0", allocs)
	}
}

func TestScoreDirectorZeroAllocs(t *testing.T) {
	RunDirectorTest(t, DirectorTestCase{
		Name: "LocalOnly",
		Entities: []entity.TestEntity{
			{ID: 1, Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}, W: 4, H: 2, D: 2},
			{ID: 2, Anchor: geometry.Point64{X: 3, Y: 0, Z: 0}, W: 4, H: 2, D: 2},
			{ID: 3, Anchor: geometry.Point64{X: 12, Y: 0, Z: 0}, W: 2, H: 2, D: 2},
		},
		Rules: []rules.Rule{
			&rules.NoCollisionRule{
				Target:   rules.Selector{MatchAny: true},
				Obstacle: rules.Selector{MatchAny: true},
			},
			&rules.SeparationRule{
				Target:      rules.Selector{MatchAny: true},
				Obstacle:    rules.Selector{MatchAny: true},
				MinDistance: 3,
			},
		},
		Run: func(t *testing.T, rig *TestRig) {
			p0 := director.PoseOf(rig.Entities[0])
			p1 := director.PoseOf(rig.Entities[1])

			shift := director.SingleMove(director.MoveShift, director.Edit{
				Entity: 0,
				Before: p0,
				After:  director.Pose{X: p0.X + 1, Y: p0.Y + 1, Z: p0.Z, Rot: p0.Rot, Slot: director.NoSlot, Placed: true},
			})
			swap := director.SwapMove(
				director.Edit{Entity: 0, Before: p0, After: p1},
				director.Edit{Entity: 1, Before: p1, After: p0},
			)
			assertZeroAllocsShiftAndSwap(t, rig.Director, shift, swap)
		},
	})

	RunDirectorTest(t, DirectorTestCase{
		Name: "CSROnly",
		Entities: []entity.TestEntity{
			{ID: 1, Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}, W: 2, H: 2, D: 2},
			{ID: 2, Anchor: geometry.Point64{X: 5, Y: 0, Z: 0}, W: 2, H: 2, D: 2},
			{ID: 3, Anchor: geometry.Point64{X: 12, Y: 0, Z: 0}, W: 2, H: 2, D: 2},
			{ID: 4, Anchor: geometry.Point64{X: 20, Y: 0, Z: 0}, W: 2, H: 2, D: 2},
			{ID: 100, IsStatic: true, Anchor: geometry.Point64{X: 8, Y: 4, Z: 0}, W: 2, H: 2, D: 2},
		},
		Run: func(t *testing.T, rig *TestRig) {
			plan, err := director.CompileRelational(rig.State, director.RelationalSpecs{
				DistanceRules: []rules.DistanceRule{
					{From: rules.ByID(1), To: rules.ByID(2), Bounds: rules.BandBounds(2, 8), Metric: geometry.L2Metric{}, IsHard: true, Weight: 1},
					{From: rules.ByID(1), To: rules.ByID(100), Bounds: rules.MaxBounds(15), Metric: geometry.L1Metric{}, Weight: 1},
					{From: rules.ByID(2), To: rules.ByID(3), Bounds: rules.MinBounds(4), Metric: geometry.LInfMetric{}, Weight: 1},
				},
				PairRules: []rules.PairRule{
					{From: rules.ByID(1), To: rules.ByID(2), Eval: zeroAllocPairEval{}, Ordered: true, EvalUnplaced: true, IsHard: true, Weight: 2},
					{From: rules.ByID(3), To: rules.ByID(4), Eval: zeroAllocPairEval{}, Ordered: true, Weight: 1},
				},
			})
			if err != nil {
				t.Fatalf("CompileRelational failed: %v", err)
			}
			if err := rig.State.SetRelational(plan); err != nil {
				t.Fatalf("SetRelational failed: %v", err)
			}
			sd := director.NewScoreDirector(rig.State)

			shift := director.ShiftOp(rig.State, 0, 1, 1, 0)
			swap := director.SwapOp(rig.State, 0, 1)
			assertZeroAllocsShiftAndSwap(t, sd, shift, swap)

			unplace := director.UnplaceOp(rig.State, 1)
			sd.ApplyMove(unplace)
			sd.RevertMove(unplace)
			if allocs := testing.AllocsPerRun(100, func() {
				_ = sd.ApplyMove(unplace)
				sd.RevertMove(unplace)
			}); allocs != 0 {
				t.Errorf("UnplaceOp Apply+Revert allocated %.2f times/op, want 0", allocs)
			}
		},
	})

	RunDirectorTest(t, DirectorTestCase{
		Name: "LocalAndCSR",
		Entities: []entity.TestEntity{
			{ID: 1, Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}, W: 4, H: 2, D: 2},
			{ID: 2, Anchor: geometry.Point64{X: 3, Y: 0, Z: 0}, W: 4, H: 2, D: 2},
			{ID: 3, Anchor: geometry.Point64{X: 12, Y: 0, Z: 0}, W: 2, H: 2, D: 2},
			{ID: 100, IsStatic: true, Anchor: geometry.Point64{X: 6, Y: 6, Z: 0}, W: 2, H: 2, D: 2},
		},
		Rules: []rules.Rule{
			&rules.NoCollisionRule{
				Target:   rules.Selector{MatchAny: true},
				Obstacle: rules.Selector{MatchAny: true},
			},
			&rules.SeparationRule{
				Target:      rules.Selector{MatchAny: true},
				Obstacle:    rules.Selector{MatchAny: true},
				MinDistance: 3,
			},
		},
		Run: func(t *testing.T, rig *TestRig) {
			plan, err := director.CompileRelational(rig.State, director.RelationalSpecs{
				DistanceRules: []rules.DistanceRule{
					{From: rules.ByID(1), To: rules.ByID(2), Bounds: rules.MaxBounds(10), Metric: geometry.L2Metric{}, Weight: 1},
					{From: rules.ByID(1), To: rules.ByID(100), Bounds: rules.MaxBounds(12), Metric: geometry.L1Metric{}, Weight: 1},
				},
				PairRules: []rules.PairRule{
					{From: rules.ByID(1), To: rules.ByID(3), Eval: zeroAllocPairEval{}, Ordered: true, EvalUnplaced: true, IsHard: true, Weight: 1},
				},
			})
			if err != nil {
				t.Fatalf("CompileRelational failed: %v", err)
			}
			if err := rig.State.SetRelational(plan); err != nil {
				t.Fatalf("SetRelational failed: %v", err)
			}
			sd := director.NewScoreDirector(rig.State)

			shift := director.ShiftOp(rig.State, 0, 1, 1, 0)
			swap := director.SwapOp(rig.State, 0, 1)
			assertZeroAllocsShiftAndSwap(t, sd, shift, swap)
		},
	})
}

func TestScoreDirectorNavGridMetric(t *testing.T) {
	RunDirectorTest(t, DirectorTestCase{
		Name: "NavGridDetourAndZeroAllocs",
		Entities: []entity.TestEntity{
			{ID: 1, Anchor: geometry.Point64{X: 12, Y: 2, Z: 0}, W: 4, H: 4, D: 4},
			{ID: 2, Anchor: geometry.Point64{X: 32, Y: 2, Z: 0}, W: 4, H: 4, D: 4},
			{ID: 100, IsStatic: true, Anchor: geometry.Point64{X: 20, Y: 0, Z: 0}, W: 10, H: 30, D: 10},
		},
		Run: func(t *testing.T, rig *TestRig) {
			wallMin, wallMax := rig.Entities[2].WorldBounds()
			nav, err := geometry.NewNavGridMetric(geometry.NavGridConfig{
				WorldMin: geometry.Point64{X: 0, Y: 0, Z: 0},
				WorldMax: geometry.Point64{X: 50, Y: 40, Z: 10},
				Step:     10,
				Force2D:  true,
			}, []geometry.Bounds64{{Min: wallMin, Max: wallMax}})
			if err != nil {
				t.Fatalf("NewNavGridMetric failed: %v", err)
			}

			plan, err := director.CompileRelational(rig.State, director.RelationalSpecs{
				DistanceRules: []rules.DistanceRule{
					{From: rules.ByID(1), To: rules.ByID(2), Bounds: rules.AttractBounds(), Metric: nav, Weight: 1},
				},
			})
			if err != nil {
				t.Fatalf("CompileRelational failed: %v", err)
			}
			if err := rig.State.SetRelational(plan); err != nil {
				t.Fatalf("SetRelational failed: %v", err)
			}
			sd := director.NewScoreDirector(rig.State)

			startScore := sd.CalculateTotalScore()
			if startScore.Soft != 80*director.ScoreScale {
				t.Fatalf("start Soft = %d, want %d", startScore.Soft, 80*director.ScoreScale)
			}

			shiftUp := director.ShiftOp(rig.State, 0, 0, 10, 0)
			delta := sd.ApplyMove(shiftUp)
			afterShift := sd.CalculateTotalScore()
			if delta != afterShift.Sub(startScore) {
				t.Errorf("shift delta = %+v, want %+v", delta, afterShift.Sub(startScore))
			}
			if afterShift.Soft >= startScore.Soft {
				t.Errorf("moving toward doorway should improve Soft score: before=%d, after=%d", startScore.Soft, afterShift.Soft)
			}

			sd.RevertMove(shiftUp)
			if reverted := sd.CalculateTotalScore(); reverted != startScore {
				t.Errorf("reverted score = %+v, want %+v", reverted, startScore)
			}

			swap := director.SwapOp(rig.State, 0, 1)
			swapDelta := sd.ApplyMove(swap)
			afterSwap := sd.CalculateTotalScore()
			if swapDelta != afterSwap.Sub(startScore) {
				t.Errorf("swap delta = %+v, want %+v", swapDelta, afterSwap.Sub(startScore))
			}
			sd.RevertMove(swap)
			if reverted := sd.CalculateTotalScore(); reverted != startScore {
				t.Errorf("reverted swap score = %+v, want %+v", reverted, startScore)
			}

			shiftSmall := director.ShiftOp(rig.State, 0, 1, 1, 0)
			assertZeroAllocsShiftAndSwap(t, sd, shiftSmall, swap)
		},
	})
}

func TestScoreDirectorZeroDriftOutOfBoundsRotated(t *testing.T) {
	b := director.NewBuilder(
		geometry.Point64{X: 0, Y: 0, Z: 0},
		geometry.Point64{X: 64, Y: 64, Z: 64},
		16,
	)
	def := entity.NewEntityDef(false, geometry.RotAll24, nil, geometry.Box{W: 20, H: 15, D: 10}, nil)
	e0 := entity.NewEntity(def, 1, tags.NewMask(), geometry.Point64{X: 2, Y: 5, Z: 2})
	e1 := entity.NewEntity(def, 2, tags.NewMask(), geometry.Point64{X: 0, Y: 5, Z: 0})
	b.AddEntities(e0, e1)
	b.AddHardRule(&rules.NoCollisionRule{
		Target:   rules.Selector{MatchAny: true},
		Obstacle: rules.Selector{MatchAny: true},
	})
	b.AddHardRule(&rules.ContainmentRule{
		Target: rules.Selector{MatchAny: true},
		Min:    geometry.Point64{X: 0, Y: 0, Z: 0},
		Max:    geometry.Point64{X: 64, Y: 64, Z: 64},
	})

	s, err := b.Build()
	if err != nil {
		t.Fatalf("build failed: %v", err)
	}
	sd := director.NewScoreDirector(s)
	running := sd.CalculateTotalScore()

	check := func(label string, m director.MoveOp) {
		t.Helper()
		delta := sd.ApplyMove(m)
		running = running.Add(delta)
		recomputed := sd.CalculateTotalScore()
		if running != recomputed {
			t.Fatalf("%s: drift running=%+v recomputed=%+v delta=%+v", label, running, recomputed, delta)
		}
		if running.Hard < 0 {
			t.Fatalf("%s: negative Hard score %+v", label, running)
		}
	}

	// rotate entity 0 into negative coordinates outside the grid
	check("rot0_18", director.RotationOp(s, 0, 18))
	check("shift0_out", director.ShiftOp(s, 0, -25, 0, -10))
	check("shift1_touch", director.ShiftOp(s, 1, -20, 0, -5))
	check("rot1_18", director.RotationOp(s, 1, 18))
	check("shift0_in", director.ShiftOp(s, 0, 10, 0, 5))
	check("unplace0", director.UnplaceOp(s, 0))
	check("place0_neg", director.PlaceOp(s, 0, director.Pose{X: -30, Y: 5, Z: -10, Slot: director.NoSlot, Rot: 18, Placed: true}))
	check("shift0_near", director.ShiftOp(s, 0, 15, 0, 5))
	check("rot0_0", director.RotationOp(s, 0, 0))
	check("swap01", director.SwapOp(s, 0, 1))
}
