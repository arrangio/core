//go:build slow

package solver

import (
	"math/rand"
	"testing"
	"time"

	"github.com/arrangio/core/director"
	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
	"github.com/arrangio/core/grid"
	"github.com/arrangio/core/rules"
	"github.com/arrangio/core/tags"
)

func TestHybrid1M(t *testing.T) {
	const (
		numObjects        = 1_000_000
		gridSize          = int64(10_000)
		gridShiftBits     = uint8(4)
		maxObjectsPerCell = 4_000_000
		tagItem           = 1
		tagHub            = 2
	)

	tBuildStart := time.Now()
	eg, err := grid.NewGrid[*entity.Entity](
		gridShiftBits,
		-128, -128, -128,
		gridSize+128, gridSize+128, 256,
		maxObjectsPerCell,
	)
	if err != nil {
		t.Fatalf("new grid: %v", err)
	}

	allEntities := make([]*entity.Entity, numObjects)
	rnd := rand.New(rand.NewSource(42)) // #nosec G404 -- deterministic benchmark generator
	selItem := rules.Selector{Mask: tags.NewMask().With(tagItem)}
	selHub := rules.Selector{Mask: tags.NewMask().With(tagHub)}
	selAll := rules.Selector{MatchAny: true}
	maxXY := gridSize - 20

	for i := 0; i < numObjects; i++ {
		pt := geometry.Point64{X: rnd.Int63n(maxXY), Y: rnd.Int63n(maxXY), Z: 0}
		var w, h, d int16
		var tag int
		if i%10 == 0 {
			tag = tagHub
			w, h, d = 16, 12, 6
		} else {
			tag = tagItem
			switch i % 4 {
			case 0:
				w, h, d = 4, 4, 3
			case 1:
				w, h, d = 7, 5, 4
			case 2:
				w, h, d = 10, 8, 5
			default:
				w, h, d = 6, 6, 4
			}
		}
		e := entity.BuildTestEntity(entity.TestEntity{
			ID:     uint64(i + 1),
			Anchor: pt,
			W:      w,
			H:      h,
			D:      d,
			Tags:   []int{tag},
		})
		e.State.Placed = true
		allEntities[i] = e
		eg.Insert(e)
	}

	boundRules := []director.BoundRule{
		director.Hard(&rules.NoCollisionRule{Target: selAll, Obstacle: selAll}),
		director.Hard(&rules.ClearanceRule{Target: selItem, Obstacle: selHub, Padding: geometry.Point64{X: 2, Y: 2, Z: 0}}),
		director.Hard(&rules.SeparationRule{Target: selItem, Obstacle: selItem, MinDistance: 3}),
		director.Hard(&rules.ContainmentRule{
			Target: selAll,
			Min:    geometry.Point64{X: 0, Y: 0, Z: 0},
			Max:    geometry.Point64{X: gridSize, Y: gridSize, Z: 100},
		}),
	}

	state := director.NewState(eg, nil, allEntities, boundRules)
	sd := director.NewScoreDirector(state)
	tBuild := time.Since(tBuildStart)

	initScore := sd.CalculateTotalScore()
	t.Logf("Build (N=%d): %v | initScore: Hard=%.2f Soft=%.2f",
		numObjects, tBuild, initScore.HardFloat(), initScore.SoftFloat())

	fsCfg := DefaultForceSolverConfig()
	fsCfg.MaxIterations = 100
	fs := NewForceSolver(state, fsCfg)
	defer func() { _ = fs.Close() }()
	fsRes := fs.Solve()
	afterFS := sd.CalculateTotalScore()
	t.Logf("ForceSolver: %v | iters=%d stress=%d violators=%d | Hard=%.2f Soft=%.2f",
		fsRes.Duration, fsRes.Iterations, fsRes.FinalStress, fsRes.ViolatorsCount,
		afterFS.HardFloat(), afterFS.SoftFloat())

	lsCfg := DefaultLocalSearchConfig()
	lsCfg.Seed = 42
	lsCfg.Mode = RelaxAdaptive
	lsCfg.EnableLNS = false
	lsCfg.TimeBudget = 15 * time.Second
	lsCfg.MaxIterations = 0

	lsRes := NewLocalSearchSolver(sd, lsCfg).Solve()
	t.Logf("LocalSearchSolver: %v | iters=%d accepted=%d mps=%.0f feasible=%v | Hard=%.2f Soft=%.2f",
		lsRes.Duration, lsRes.Iterations, lsRes.AcceptedMoves, lsRes.MovesPerSec,
		lsRes.HasFeasible, lsRes.FinalScore.HardFloat(), lsRes.FinalScore.SoftFloat())

	recomputed := sd.CalculateTotalScore()
	if lsRes.FinalScore != recomputed {
		t.Fatalf("score drift: result=%+v recomputed=%+v", lsRes.FinalScore, recomputed)
	}
}
