package director_test

import (
	"testing"

	"github.com/arrangio/core/director"
	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
	"github.com/arrangio/core/rules"
	"github.com/arrangio/core/zones"
)

func attachBenchRelational(b *testing.B, state *director.State, gridSide int, overrideMetric geometry.Metric) *director.ScoreDirector {
	b.Helper()
	var distRules []rules.DistanceRule
	var pairRules []rules.PairRule
	idAt := func(r, c int) uint64 { return uint64(r*gridSide + c + 1) }

	for r := 0; r < gridSide; r++ {
		for c := 0; c < gridSide; c++ {
			id := idAt(r, c)
			if c+1 < gridSide {
				m := overrideMetric
				if m == nil {
					m = geometry.L2Metric{}
				}
				distRules = append(distRules, rules.DistanceRule{
					From:   rules.ByID(id),
					To:     rules.ByID(idAt(r, c+1)),
					Bounds: rules.MaxBounds(15),
					Metric: m,
					Weight: 1,
				})
			}
			if r+1 < gridSide {
				m := overrideMetric
				if m == nil {
					m = geometry.L1Metric{}
				}
				distRules = append(distRules, rules.DistanceRule{
					From:   rules.ByID(id),
					To:     rules.ByID(idAt(r+1, c)),
					Bounds: rules.MaxBounds(15),
					Metric: m,
					Weight: 1,
				})
			}
		}
	}
	if overrideMetric == nil {
		pairRules = append(pairRules, rules.PairRule{
			From:    rules.ByID(1),
			To:      rules.ByID(2),
			Eval:    zeroAllocPairEval{},
			Ordered: true,
			Weight:  1,
		})
	}

	plan, err := director.CompileRelational(state, director.RelationalSpecs{
		DistanceRules: distRules,
		PairRules:     pairRules,
	})
	if err != nil {
		b.Fatalf("CompileRelational failed: %v", err)
	}
	if err := state.SetRelational(plan); err != nil {
		b.Fatalf("SetRelational failed: %v", err)
	}
	return director.NewScoreDirector(state)
}

func runMoveBench(b *testing.B, name string, sd *director.ScoreDirector, m director.MoveOp) {
	b.Helper()
	sd.ApplyMove(m)
	sd.RevertMove(m)
	b.Run(name, func(b *testing.B) {
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_ = sd.ApplyMove(m)
			sd.RevertMove(m)
		}
	})
}

func BenchmarkApplyMove(b *testing.B) {
	const (
		gridSide = 8
		spacing  = 10
		boxSize  = 4
	)

	entities := make([]entity.TestEntity, 0, gridSide*gridSide)
	var nextID uint64 = 1
	for row := 0; row < gridSide; row++ {
		for col := 0; col < gridSide; col++ {
			entities = append(entities, entity.TestEntity{
				ID:     nextID,
				Anchor: geometry.Point64{X: int64(col * spacing), Y: int64(row * spacing), Z: 0},
				W:      boxSize, H: boxSize, D: boxSize,
			})
			nextID++
		}
	}

	localRules := []rules.Rule{
		&rules.ContainmentRule{Target: rules.Selector{MatchAny: true}, Min: geometry.Point64{X: -50, Y: -50, Z: -50}, Max: geometry.Point64{X: 200, Y: 200, Z: 200}},
		&rules.ZoneExclusionRule{Target: rules.Selector{MatchAny: true}, Zone: rules.Selector{MatchAny: true}},
		&rules.NoCollisionRule{Target: rules.Selector{MatchAny: true}, Obstacle: rules.Selector{MatchAny: true}},
		&rules.SeparationRule{Target: rules.Selector{MatchAny: true}, Obstacle: rules.Selector{MatchAny: true}, MinDistance: 5},
	}
	zoneCfgs := []zones.TestZone{
		{ID: 1, Name: "no-go", Anchor: geometry.Point64{X: -10, Y: -10, Z: 0}, W: 8, H: 8, D: 8},
	}

	rigLocal := NewTestRig(b, DirectorTestCase{Entities: entities, Zones: zoneCfgs, Rules: localRules})
	shiftLocal := director.ShiftOp(0, rigLocal.State.Entities[0], 1, 1, 0)
	swapLocal := director.SwapOp(0, rigLocal.State.Entities[0], 1, rigLocal.State.Entities[1])
	runMoveBench(b, "SingleShift", rigLocal.Director, shiftLocal)
	runMoveBench(b, "SwapOp", rigLocal.Director, swapLocal)

	rigCSR := NewTestRig(b, DirectorTestCase{Entities: entities})
	sdCSR := attachBenchRelational(b, rigCSR.State, gridSide, nil)
	shiftCSR := director.ShiftOp(0, rigCSR.State.Entities[0], 1, 1, 0)
	swapCSR := director.SwapOp(0, rigCSR.State.Entities[0], 1, rigCSR.State.Entities[1])
	runMoveBench(b, "SingleShift_CSROnly", sdCSR, shiftCSR)
	runMoveBench(b, "Swap_CSROnly", sdCSR, swapCSR)

	rigBoth := NewTestRig(b, DirectorTestCase{Entities: entities, Zones: zoneCfgs, Rules: localRules})
	sdBoth := attachBenchRelational(b, rigBoth.State, gridSide, nil)
	shiftBoth := director.ShiftOp(0, rigBoth.State.Entities[0], 1, 1, 0)
	swapBoth := director.SwapOp(0, rigBoth.State.Entities[0], 1, rigBoth.State.Entities[1])
	runMoveBench(b, "SingleShift_LocalAndCSR", sdBoth, shiftBoth)
	runMoveBench(b, "Swap_LocalAndCSR", sdBoth, swapBoth)

	nav, err := geometry.NewNavGridMetric(geometry.NavGridConfig{
		WorldMin: geometry.Point64{X: 0, Y: 0, Z: 0},
		WorldMax: geometry.Point64{X: 100, Y: 100, Z: 0},
		Step:     10,
		Force2D:  true,
	}, []geometry.Bounds64{
		{Min: geometry.Point64{X: 30, Y: 0, Z: 0}, Max: geometry.Point64{X: 40, Y: 80, Z: 0}},
	})
	if err != nil {
		b.Fatalf("NewNavGridMetric failed: %v", err)
	}
	rigNav := NewTestRig(b, DirectorTestCase{Entities: entities})
	sdNav := attachBenchRelational(b, rigNav.State, gridSide, nav)
	shiftNav := director.ShiftOp(0, rigNav.State.Entities[0], 1, 1, 0)
	swapNav := director.SwapOp(0, rigNav.State.Entities[0], 1, rigNav.State.Entities[1])
	runMoveBench(b, "SingleShift_NavGrid", sdNav, shiftNav)
	runMoveBench(b, "Swap_NavGrid", sdNav, swapNav)
}

func BenchmarkApplyMoveAllPlans(b *testing.B) {
	const (
		gridSide = 8
		spacing  = 10
		boxSize  = 4
	)

	allBuilder := director.NewBuilder(
		geometry.Point64{X: -100, Y: -100, Z: -100},
		geometry.Point64{X: 250, Y: 250, Z: 250},
		8,
	)
	var nextID uint64 = 1
	for row := 0; row < gridSide; row++ {
		for col := 0; col < gridSide; col++ {
			e := entity.BuildTestEntity(entity.TestEntity{
				ID:     nextID,
				Anchor: geometry.Point64{X: int64(col * spacing), Y: int64(row * spacing), Z: 0},
				W:      boxSize, H: boxSize, D: boxSize,
			})
			e.Def.Props = []float64{1.0}
			allBuilder.AddEntities(e)
			nextID++
		}
	}

	allBuilder.AddZones(zones.BuildTestZone(zones.TestZone{
		ID: 1, Name: "no-go", Anchor: geometry.Point64{X: -10, Y: -10, Z: 0}, W: 8, H: 8, D: 8,
	}))
	allBuilder.
		AddHardRule(&rules.ContainmentRule{Target: rules.Selector{MatchAny: true}, Min: geometry.Point64{X: -50, Y: -50, Z: -50}, Max: geometry.Point64{X: 200, Y: 200, Z: 200}}).
		AddHardRule(&rules.ZoneExclusionRule{Target: rules.Selector{MatchAny: true}, Zone: rules.Selector{MatchAny: true}}).
		AddHardRule(&rules.NoCollisionRule{Target: rules.Selector{MatchAny: true}, Obstacle: rules.Selector{MatchAny: true}}).
		AddHardRule(&rules.SeparationRule{Target: rules.Selector{MatchAny: true}, Obstacle: rules.Selector{MatchAny: true}, MinDistance: 5})

	for r := 0; r < gridSide; r++ {
		for c := 0; c < gridSide; c++ {
			id := uint64(r*gridSide + c + 1)
			if c+1 < gridSide {
				allBuilder.AddSoftRule(&rules.DistanceRule{
					From: rules.ByID(id), To: rules.ByID(id + 1), Bounds: rules.MaxBounds(15), Metric: geometry.L2Metric{},
				}, 1.0)
			}
			if r+1 < gridSide {
				allBuilder.AddSoftRule(&rules.DistanceRule{
					From: rules.ByID(id), To: rules.ByID(id + uint64(gridSide)), Bounds: rules.MaxBounds(15), Metric: geometry.L1Metric{},
				}, 1.0)
			}
		}
	}
	allBuilder.
		AddHardRule(&rules.UnplacedPenaltyRule{Target: rules.Selector{MatchAny: true}, Penalty: 5}).
		AddHardRule(&rules.ZoneLoadRule{
			Target: rules.Selector{MatchAny: true}, ZoneSelector: rules.Selector{MatchAny: true},
			PropIndex: 0, HasMaxCount: true, MaxCount: 4, ActiveZonePenalty: 10,
		}).
		AddSoftRule(&rules.BoundingBoxRule{Target: rules.Selector{MatchAny: true}, Mode: rules.BBoxSumSpans}, 1.0)

	allState, err := allBuilder.Build()
	if err != nil {
		b.Fatalf("allBuilder.Build failed: %v", err)
	}
	sdAll := director.NewScoreDirector(allState)
	shiftAll := director.ShiftOp(0, allState.Entities[0], 1, 1, 0)
	swapAll := director.SwapOp(0, allState.Entities[0], 1, allState.Entities[1])
	runMoveBench(b, "SingleShift", sdAll, shiftAll)
	runMoveBench(b, "SwapOp", sdAll, swapAll)
}
