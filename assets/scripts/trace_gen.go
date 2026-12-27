//go:build ignore

package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"time"

	"github.com/arrangio/core/director"
	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
	"github.com/arrangio/core/rules"
	"github.com/arrangio/core/solver"
	"github.com/arrangio/core/tags"
	"github.com/arrangio/core/zones"
)

type boxSpec struct {
	ID    uint64 `json:"id"`
	Label string `json:"label"`
	Color string `json:"color"`
	W     int64  `json:"w"`
	H     int64  `json:"h"`
	D     int64  `json:"d"`
}

type poseSnap struct {
	ID   uint64 `json:"id"`
	MinX int64  `json:"min_x"`
	MinY int64  `json:"min_y"`
	MinZ int64  `json:"min_z"`
	MaxX int64  `json:"max_x"`
	MaxY int64  `json:"max_y"`
	MaxZ int64  `json:"max_z"`
	Rot  uint8  `json:"rot"`
}

type snapshot struct {
	Iter  int        `json:"iter"`
	Hard  float64    `json:"hard"`
	Soft  float64    `json:"soft"`
	Poses []poseSnap `json:"poses"`
}

type zoneSpec struct {
	X int64  `json:"x"`
	Y int64  `json:"y"`
	Z int64  `json:"z"`
	W int64  `json:"w"`
	H int64  `json:"h"`
	D int64  `json:"d"`
	L string `json:"label"`
}

type linkSpec struct {
	A      uint64  `json:"a"`
	B      uint64  `json:"b"`
	MaxDst float64 `json:"max_dist"`
}

type trace struct {
	Title    string     `json:"title"`
	WorldW   int64      `json:"world_w"`
	WorldH   int64      `json:"world_h"`
	WorldD   int64      `json:"world_d"`
	Items    []boxSpec  `json:"items"`
	Zones    []zoneSpec `json:"zones"`
	Links    []linkSpec `json:"links"`
	Frames   []snapshot `json:"frames"`
	Feasible bool       `json:"feasible"`
}

func capture(sd *director.ScoreDirector, iter int) snapshot {
	sc := sd.CalculateTotalScore()
	poses := make([]poseSnap, len(sd.State.Entities))
	for i, e := range sd.State.Entities {
		bMin, bMax := e.WorldBounds()
		poses[i] = poseSnap{
			ID:   e.ID,
			MinX: bMin.X,
			MinY: bMin.Y,
			MinZ: bMin.Z,
			MaxX: bMax.X,
			MaxY: bMax.Y,
			MaxZ: bMax.Z,
			Rot:  e.State.Rotation,
		}
	}
	return snapshot{
		Iter:  iter,
		Hard:  sc.HardFloat(),
		Soft:  math.Round(sc.SoftFloat()*10) / 10,
		Poses: poses,
	}
}

func genDemo3D(outPath string) {
	worldMin := geometry.Point64{X: 0, Y: 0, Z: 0}
	worldMax := geometry.Point64{X: 300, Y: 200, Z: 80}

	type itemCfg struct {
		id         uint64
		label      string
		color      string
		w, h, d    int16
		initAnchor geometry.Point64
	}
	cfgs := []itemCfg{
		{1, "A1", "#ff8018", 42, 30, 32, geometry.Point64{X: 118, Y: 78, Z: 0}},
		{2, "A2", "#ff8018", 38, 28, 22, geometry.Point64{X: 128, Y: 82, Z: 0}},
		{3, "A3", "#ff8018", 32, 28, 26, geometry.Point64{X: 136, Y: 86, Z: 0}},
		{4, "B1", "#4b82b8", 44, 28, 42, geometry.Point64{X: 124, Y: 90, Z: 0}},
		{5, "B2", "#4b82b8", 36, 30, 28, geometry.Point64{X: 134, Y: 94, Z: 0}},
		{6, "B3", "#4b82b8", 34, 26, 36, geometry.Point64{X: 142, Y: 76, Z: 0}},
		{7, "C1", "#6d7d94", 46, 32, 20, geometry.Point64{X: 116, Y: 88, Z: 0}},
		{8, "C2", "#6d7d94", 36, 26, 30, geometry.Point64{X: 140, Y: 80, Z: 0}},
		{9, "C3", "#6d7d94", 30, 26, 44, geometry.Point64{X: 126, Y: 72, Z: 0}},
		{10, "C4", "#55a37e", 38, 28, 24, geometry.Point64{X: 132, Y: 96, Z: 0}},
	}

	b := director.NewBuilder(worldMin, worldMax, 16)
	var items []boxSpec
	for _, c := range cfgs {
		shape, err := geometry.NewBox(c.w, c.h, c.d)
		if err != nil {
			log.Fatal(err)
		}
		def := entity.NewEntityDef(false, geometry.RotAxisZ, nil, shape, nil)
		e := entity.NewEntity(def, c.id, tags.NewMask(), c.initAnchor)
		domain := director.PlacementDomain{
			Kind: director.DomainBox,
			Min:  geometry.Point64{X: 12, Y: 12, Z: 0},
			Max:  geometry.Point64{X: 288, Y: 188, Z: 0},
			Step: geometry.Point64{X: 2, Y: 2, Z: 1},
		}
		b.AddEntities(e).SetDomain(c.id, domain)
		items = append(items, boxSpec{
			ID: c.id, Label: c.label, Color: c.color,
			W: int64(c.w), H: int64(c.h), D: int64(c.d),
		})
	}

	keepout, err := zones.NewBoxZone(1, "keepout", geometry.Point64{X: 108, Y: 64, Z: 0}, 84, 72, 56, tags.NewMask())
	if err != nil {
		log.Fatal(err)
	}
	b.AddZones(keepout)

	links := []linkSpec{
		{1, 4, 65},
		{2, 5, 65},
		{3, 6, 65},
		{1, 2, 60},
		{7, 10, 70},
	}

	anySel := rules.Selector{MatchAny: true}
	b.AddHardRule(&rules.ContainmentRule{Target: anySel, Min: worldMin, Max: worldMax}).
		AddHardRule(&rules.NoCollisionRule{Target: anySel, Obstacle: anySel}).
		AddHardRule(&rules.ZoneExclusionRule{Target: anySel, Zone: rules.ByID(1)})
	for _, lk := range links {
		b.AddSoftRule(rules.DistanceRule{
			From:   rules.ByID(lk.A),
			To:     rules.ByID(lk.B),
			Bounds: rules.MaxBounds(lk.MaxDst),
			Metric: geometry.L2Metric{},
		}, 1.0)
	}

	state, err := b.Build()
	if err != nil {
		log.Fatal(err)
	}
	sd := director.NewScoreDirector(state)

	// capture real intermediate snapshots from sequential `LocalSearchSolver` chunks
	checkpoints := []int{25, 60, 120, 250, 500, 1200, 3000, 8000}
	frames := []snapshot{capture(sd, 0)}
	totalIter := 0
	for idx, iters := range checkpoints {
		cfg := solver.DefaultLocalSearchConfig()
		cfg.Seed = int64(100 + idx)
		cfg.MaxIterations = iters
		cfg.TimeBudget = 2 * time.Second
		cfg.Mode = solver.RelaxAdaptive
		cfg.EnableLNS = idx >= 4
		cfg.EnablePolishing = idx == len(checkpoints)-1
		if idx < 3 {
			cfg.InitialTemp = 60.0
			cfg.FinalTemp = 8.0
		} else {
			cfg.InitialTemp = 15.0
			cfg.FinalTemp = 0.2
		}
		res := solver.NewLocalSearchSolver(sd, cfg).Solve()
		totalIter += res.Iterations
		frames = append(frames, capture(sd, totalIter))
	}

	last := frames[len(frames)-1]
	fmt.Printf("demo3d: frames=%d final iter=%d hard=%.2f soft=%.2f\n", len(frames), last.Iter, last.Hard, last.Soft)

	writeJSON(outPath, trace{
		Title:  "demo-3d",
		WorldW: worldMax.X,
		WorldH: worldMax.Y,
		WorldD: worldMax.Z,
		Items:  items,
		Zones: []zoneSpec{
			{X: 108, Y: 64, Z: 0, W: 84, H: 72, D: 56, L: "keepout"},
		},
		Links:    links,
		Frames:   frames,
		Feasible: last.Hard == 0,
	})
}

func genQuickStart(outPath string) {
	shape, err := geometry.NewBox(20, 20, 10)
	if err != nil {
		log.Fatal(err)
	}
	def := entity.NewEntityDef(false, geometry.RotAxisZ, nil, shape, nil)

	worldMin := geometry.Point64{X: 0, Y: 0, Z: 0}
	worldMax := geometry.Point64{X: 100, Y: 100, Z: 20}
	domain := director.PlacementDomain{
		Kind: director.DomainBox,
		Min:  worldMin,
		Max:  geometry.Point64{X: 80, Y: 80, Z: 0},
		Step: geometry.Point64{X: 1, Y: 1, Z: 1},
	}

	b := director.NewBuilder(worldMin, worldMax, 16)
	colors := []string{"#ff8018", "#ff8018", "#4b82b8", "#4b82b8"}
	var items []boxSpec
	for i := uint64(1); i <= 4; i++ {
		e := entity.NewEntity(def, i, tags.NewMask(), geometry.Point64{X: 0, Y: 0, Z: 0})
		b.AddEntities(e).SetDomain(i, domain)
		items = append(items, boxSpec{
			ID: i, Label: fmt.Sprintf("#%d", i), Color: colors[i-1],
			W: 20, H: 20, D: 10,
		})
	}

	anyEntity := rules.Selector{MatchAny: true}
	b.AddHardRule(&rules.ContainmentRule{Target: anyEntity, Min: worldMin, Max: worldMax}).
		AddHardRule(&rules.NoCollisionRule{Target: anyEntity, Obstacle: anyEntity}).
		AddSoftRule(rules.DistanceRule{
			From:   rules.ByID(1),
			To:     rules.ByID(2),
			Bounds: rules.MaxBounds(30),
		}, 1.0)

	state, err := b.Build()
	if err != nil {
		log.Fatal(err)
	}
	sd := director.NewScoreDirector(state)

	checkpoints := []int{20, 60, 150, 400, 1200, 3000}
	frames := []snapshot{capture(sd, 0)}
	totalIter := 0
	for idx, iters := range checkpoints {
		cfg := solver.DefaultLocalSearchConfig()
		cfg.Seed = 42 + int64(idx)
		cfg.MaxIterations = iters
		cfg.TimeBudget = 500 * time.Millisecond
		res := solver.NewLocalSearchSolver(sd, cfg).Solve()
		totalIter += res.Iterations
		frames = append(frames, capture(sd, totalIter))
	}

	last := frames[len(frames)-1]
	fmt.Printf("quickstart: frames=%d final iter=%d hard=%.2f soft=%.2f\n", len(frames), last.Iter, last.Hard, last.Soft)

	writeJSON(outPath, trace{
		Title:    "quickstart",
		WorldW:   worldMax.X,
		WorldH:   worldMax.Y,
		WorldD:   worldMax.Z,
		Items:    items,
		Links:    []linkSpec{{1, 2, 30}},
		Frames:   frames,
		Feasible: last.Hard == 0,
	})
}

func writeJSON(path string, v any) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		log.Fatal(err)
	}
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		log.Fatal(err)
	}
}

func main() {
	if len(os.Args) < 2 {
		log.Fatalf("usage: %s <traces_dir>", os.Args[0])
	}
	outDir := os.Args[1]
	genDemo3D(filepath.Join(outDir, "demo_trace.json"))
	genQuickStart(filepath.Join(outDir, "quickstart_trace.json"))
}
