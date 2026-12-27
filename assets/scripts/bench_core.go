//go:build ignore

package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"time"

	"github.com/arrangio/core/director"
	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
	"github.com/arrangio/core/rules"
	"github.com/arrangio/core/solver"
	"github.com/arrangio/core/tags"
)

type itemSpec struct {
	ID uint64 `json:"id"`
	W  int16  `json:"w"`
	H  int16  `json:"h"`
}

type instanceSpec struct {
	N      int        `json:"n"`
	WorldW int64      `json:"world_w"`
	WorldH int64      `json:"world_h"`
	Items  []itemSpec `json:"items"`
	Edges  [][2]int   `json:"edges"`
}

type runResult struct {
	Seed           int64   `json:"seed"`
	Feasible       bool    `json:"feasible"`
	Hard           int64   `json:"hard"`
	ConstructiveMs float64 `json:"constructive_ms"`
	TTFFMs         float64 `json:"ttff_ms"`
	TotalMs        float64 `json:"total_ms"`
	Obj            int64   `json:"obj"`
	Iterations     int     `json:"iterations"`
}

type instanceResult struct {
	N              int         `json:"n"`
	WorldW         int64       `json:"world_w"`
	WorldH         int64       `json:"world_h"`
	ConstructiveMs float64     `json:"constructive_ms"`
	TTFFMs         float64     `json:"ttff_ms"`
	TotalMs        float64     `json:"total_ms"`
	Obj            int64       `json:"obj"`
	Feasible       bool        `json:"feasible"`
	Runs           []runResult `json:"runs"`
}

func abs64(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}

func calcObj(state *director.State, edges [][2]int) int64 {
	var total int64
	for _, ed := range edges {
		aMin, aMax := state.Entities[ed[0]].WorldBounds()
		bMin, bMax := state.Entities[ed[1]].WorldBounds()
		ca := geometry.BoundsCenter(aMin, aMax)
		cb := geometry.BoundsCenter(bMin, bMax)
		total += abs64(ca.X-cb.X) + abs64(ca.Y-cb.Y)
	}
	return total
}

func checkNoOverlap(state *director.State) bool {
	for i := 0; i < len(state.Entities); i++ {
		if !state.Entities[i].State.Placed {
			return false
		}
		aMin, aMax := state.Entities[i].WorldBounds()
		for j := i + 1; j < len(state.Entities); j++ {
			bMin, bMax := state.Entities[j].WorldBounds()
			if aMin.X < bMax.X && aMax.X > bMin.X && aMin.Y < bMax.Y && aMax.Y > bMin.Y {
				return false
			}
		}
	}
	return true
}

func solveOnce(inst instanceSpec, seed int64, lsIters int) runResult {
	worldMin := geometry.Point64{X: 0, Y: 0, Z: 0}
	worldMax := geometry.Point64{X: inst.WorldW, Y: inst.WorldH, Z: 16}

	b := director.NewBuilder(worldMin, worldMax, 32)
	for _, it := range inst.Items {
		shape, err := geometry.NewBox(it.W, it.H, 10)
		if err != nil {
			log.Fatal(err)
		}
		def := entity.NewEntityDef(false, geometry.RotNone, nil, shape, nil)
		e := entity.NewEntity(def, it.ID, tags.NewMask(), geometry.Point64{})
		e.State.Placed = false
		domain := director.PlacementDomain{
			Kind: director.DomainBox,
			Min:  worldMin,
			Max:  geometry.Point64{X: inst.WorldW - int64(it.W), Y: inst.WorldH - int64(it.H), Z: 0},
			Step: geometry.Point64{X: 1, Y: 1, Z: 1},
		}
		b.AddEntities(e).SetDomain(it.ID, domain)
	}

	anySel := rules.Selector{MatchAny: true}
	b.AddHardRule(&rules.ContainmentRule{Target: anySel, Min: worldMin, Max: worldMax}).
		AddHardRule(&rules.NoCollisionRule{Target: anySel, Obstacle: anySel})

	for _, ed := range inst.Edges {
		idA := inst.Items[ed[0]].ID
		idB := inst.Items[ed[1]].ID
		b.AddSoftRule(rules.DistanceRule{
			From:   rules.ByID(idA),
			To:     rules.ByID(idB),
			Bounds: rules.AttractBounds(),
			Metric: geometry.L1Metric{},
		}, 1.0)
	}

	state, err := b.Build()
	if err != nil {
		log.Fatal(err)
	}
	sd := director.NewScoreDirector(state)

	t0 := time.Now()
	placer := solver.NewExtremePointsPlacer(solver.ExtremePointsConfig{
		Seed:            seed,
		OrderNoise:      0.1,
		MaxFrontier:     64,
		AllowInfeasible: true,
	})
	consScore := placer.Place(sd)
	consDur := time.Since(t0)

	cfg := solver.DefaultLocalSearchConfig()
	cfg.Seed = seed
	cfg.MaxIterations = lsIters
	cfg.TimeBudget = 10 * time.Second
	cfg.EnableLNS = true
	cfg.EnablePolishing = true
	cfg.Mode = solver.RelaxAdaptive

	lsRes := solver.NewLocalSearchSolver(sd, cfg).Solve()
	totalDur := time.Since(t0)

	ttff := totalDur
	if consScore.IsFeasible() {
		ttff = consDur
	} else if lsRes.HasFeasible {
		ttff = consDur + lsRes.TimeToFirstFeasible
	}

	obj := calcObj(state, inst.Edges)
	feas := lsRes.HasFeasible && lsRes.FinalScore.IsFeasible() && checkNoOverlap(state)

	return runResult{
		Seed:           seed,
		Feasible:       feas,
		Hard:           lsRes.FinalScore.Hard,
		ConstructiveMs: float64(consDur.Microseconds()) / 1000.0,
		TTFFMs:         float64(ttff.Microseconds()) / 1000.0,
		TotalMs:        float64(totalDur.Microseconds()) / 1000.0,
		Obj:            obj,
		Iterations:     lsRes.Iterations,
	}
}

func main() {
	if len(os.Args) < 3 {
		log.Fatalf("usage: %s <instances.json> <out_results.json>", os.Args[0])
	}
	// keep `arrangio/core` pinned to one OS thread
	runtime.GOMAXPROCS(1)

	raw, err := os.ReadFile(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	var instances []instanceSpec
	if err := json.Unmarshal(raw, &instances); err != nil {
		log.Fatal(err)
	}

	itersByN := map[int]int{
		16:  6000,
		32:  12000,
		64:  24000,
		128: 48000,
	}

	seeds := []int64{1, 2, 3, 4, 5}
	var results []instanceResult
	for _, inst := range instances {
		lsIters := itersByN[inst.N]
		if lsIters == 0 {
			lsIters = 15000
		}
		var runs []runResult
		for _, seed := range seeds {
			runs = append(runs, solveOnce(inst, seed, lsIters))
		}
		// sort runs by feasibility then objective to pick the median run
		sort.Slice(runs, func(i, j int) bool {
			if runs[i].Feasible != runs[j].Feasible {
				return runs[i].Feasible
			}
			return runs[i].Obj < runs[j].Obj
		})
		med := runs[len(runs)/2]
		ir := instanceResult{
			N:              inst.N,
			WorldW:         inst.WorldW,
			WorldH:         inst.WorldH,
			ConstructiveMs: med.ConstructiveMs,
			TTFFMs:         med.TTFFMs,
			TotalMs:        med.TotalMs,
			Obj:            med.Obj,
			Feasible:       med.Feasible,
			Runs:           runs,
		}
		results = append(results, ir)
		fmt.Printf("N=%3d  feas=%v  cons=%.2fms  ttff=%.2fms  total=%.2fms  obj=%d\n",
			ir.N, ir.Feasible, ir.ConstructiveMs, ir.TTFFMs, ir.TotalMs, ir.Obj)
	}

	outPath := os.Args[2]
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		log.Fatal(err)
	}
	out, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(outPath, out, 0o644); err != nil {
		log.Fatal(err)
	}
}
