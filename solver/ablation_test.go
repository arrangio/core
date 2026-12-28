//go:build slow

package solver

import (
	"fmt"
	"math"
	"math/rand"
	"slices"
	"testing"
	"time"

	"github.com/arrangio/core/director"
	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
	"github.com/arrangio/core/rules"
	"github.com/arrangio/core/tags"
	"github.com/arrangio/core/zones"
)

const ablationSeeds = 15

type seedMetrics struct {
	feasible    bool
	hard        float64
	ttffMs      float64
	primary     float64
	soft        float64
	movesPerSec float64
}

func summarizeMetrics(runs []seedMetrics) (feasPct float64, hardMed, ttffMed, priMed, priIQR, softMed, softIQR, mpsMed float64) {
	n := len(runs)
	if n == 0 {
		return
	}
	feasCount := 0
	hards := make([]float64, 0, n)
	ttffs := make([]float64, 0, n)
	primaries := make([]float64, 0, n)
	softs := make([]float64, 0, n)
	mps := make([]float64, 0, n)
	for _, r := range runs {
		hards = append(hards, r.hard)
		if r.feasible {
			feasCount++
			ttffs = append(ttffs, r.ttffMs)
			primaries = append(primaries, r.primary)
			softs = append(softs, r.soft)
		}
		if r.movesPerSec > 0 {
			mps = append(mps, r.movesPerSec)
		}
	}
	feasPct = 100.0 * float64(feasCount) / float64(n)
	hardMed, _ = medianIQR(hards)
	ttffMed, _ = medianIQR(ttffs)
	priMed, priIQR = medianIQR(primaries)
	softMed, softIQR = medianIQR(softs)
	mpsMed, _ = medianIQR(mps)
	return
}

func medianIQR(vals []float64) (med, iqr float64) {
	if len(vals) == 0 {
		return math.NaN(), math.NaN()
	}
	cp := slices.Clone(vals)
	slices.Sort(cp)
	med = percentile(cp, 0.5)
	q25 := percentile(cp, 0.25)
	q75 := percentile(cp, 0.75)
	return med, q75 - q25
}

func percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return math.NaN()
	}
	if len(sorted) == 1 {
		return sorted[0]
	}
	pos := p * float64(len(sorted)-1)
	lo := int(math.Floor(pos))
	hi := int(math.Ceil(pos))
	if lo == hi {
		return sorted[lo]
	}
	frac := pos - float64(lo)
	return sorted[lo]*(1-frac) + sorted[hi]*frac
}

func fmtVsCons(name string, consFeas, cfgFeas, consPri, cfgPri float64) string {
	if name == "Constructive" {
		return "-"
	}
	if consFeas == 0 && cfgFeas > 0 {
		return fmt.Sprintf("0->%.0f%%F", cfgFeas)
	}
	if math.IsNaN(consPri) || math.IsNaN(cfgPri) || consPri == 0 {
		return "-"
	}
	pct := 100.0 * (cfgPri - consPri) / math.Abs(consPri)
	return fmt.Sprintf("%+.1f%%", pct)
}

func logAblationTable(t *testing.T, title, primaryLabel string, order []string, results map[string][]seedMetrics) {
	t.Helper()
	var consFeas, consPri float64
	if consRuns, ok := results["Constructive"]; ok {
		consFeas, _, _, consPri, _, _, _, _ = summarizeMetrics(consRuns)
	}
	t.Logf("\n=== %s ===", title)
	t.Logf("%-14s | %6s | %8s | %8s | %-21s | %8s | %-21s | %10s",
		"Config", "Feas%", "HardMed", "TTFF(ms)", primaryLabel+" (Med/IQR)", "vs Cons", "Soft (Med/IQR)", "Moves/s")
	for _, name := range order {
		runs := results[name]
		feasPct, hardMed, ttffMed, priMed, priIQR, softMed, softIQR, mpsMed := summarizeMetrics(runs)
		condMark := " "
		if feasPct < 100.0 {
			condMark = "*"
		}
		hardStr := "-"
		if feasPct < 100.0 {
			hardStr = fmtOptFloat(hardMed)
		}
		t.Logf("%-14s | %5.1f%% | %8s | %8s | %9.2f / %8.2f%s | %8s | %9.2f / %8.2f%s | %10s",
			name,
			feasPct,
			hardStr,
			fmtOptFloat(ttffMed),
			priMed, priIQR, condMark,
			fmtVsCons(name, consFeas, feasPct, consPri, priMed),
			softMed, softIQR, condMark,
			fmtOptMoves(mpsMed),
		)
	}
}

func requireFeas(t *testing.T, domain string, results map[string][]seedMetrics, cfg string, minFeas float64) {
	t.Helper()
	feasPct, hardMed, _, _, _, _, _, _ := summarizeMetrics(results[cfg])
	if feasPct < minFeas {
		t.Errorf("%s [%s]: Feas%% = %.1f%% < %.1f%% (HardMed=%.2f)", domain, cfg, feasPct, minFeas, hardMed)
	}
}

func fmtOptFloat(v float64) string {
	if math.IsNaN(v) {
		return "-"
	}
	return fmt.Sprintf("%.2f", v)
}

func fmtOptMoves(v float64) string {
	if math.IsNaN(v) || v == 0 {
		return "-"
	}
	return fmt.Sprintf("%.0f", v)
}

func makeBoxEntityWithTag(id uint64, size geometry.Point, rotMask geometry.RotationMask, tagID int, anchor geometry.Point64, placed bool, props []float64) *entity.Entity {
	shape := geometry.Box{W: size.X, H: size.Y, D: size.Z}
	def := entity.NewEntityDef(false, rotMask, props, shape, nil)
	m := tags.NewMask()
	if tagID > 0 {
		m = m.With(tagID)
	}
	e := entity.NewEntity(def, id, m, anchor)
	e.State.Placed = placed
	return e
}

func boxVolume(e *entity.Entity) int64 {
	bMin, bMax := e.BoundsAt(geometry.Point64{}, e.GetRotation())
	return max(0, bMax.X-bMin.X) * max(0, bMax.Y-bMin.Y) * max(0, bMax.Z-bMin.Z)
}

func allEntitiesPlaced(s *director.State) bool {
	for i := range s.Entities {
		if !s.IsPlaced(i) {
			return false
		}
	}
	return true
}

// --- Domain 1A: Single-Container 3D Knapsack (BR-style) ---

func buildKnapsackScene(seed int64, rotMask geometry.RotationMask, randomInit bool) (*director.State, *director.ScoreDirector, int64) {
	const (
		contX = 587
		contY = 233
		contZ = 220
	)
	rnd := rand.New(rand.NewSource(seed)) // #nosec G404 -- deterministic benchmark generator
	type boxType struct {
		size  geometry.Point
		tagID int
		vol   int64
	}
	types := make([]boxType, 8)
	for i := range types {
		w := int16(55 + rnd.Intn(70))
		h := int16(40 + rnd.Intn(65))
		d := int16(40 + rnd.Intn(65))
		types[i] = boxType{
			size:  geometry.Point{X: w, Y: h, Z: d},
			tagID: i + 1,
			vol:   int64(w) * int64(h) * int64(d),
		}
	}

	contVol := int64(contX) * int64(contY) * int64(contZ)
	targetVol := int64(float64(contVol) * 1.25)

	b := director.NewBuilder(
		geometry.Point64{X: 0, Y: 0, Z: 0},
		geometry.Point64{X: contX, Y: contY, Z: contZ},
		64,
	)

	var totalVol int64
	var nextID uint64 = 1
	for totalVol < targetVol && nextID <= 128 {
		tp := types[rnd.Intn(len(types))]
		var anchor geometry.Point64
		if randomInit {
			anchor = geometry.Point64{
				X: int64(rnd.Intn(contX - int(tp.size.X) + 1)),
				Y: int64(rnd.Intn(contY - int(tp.size.Y) + 1)),
				Z: int64(rnd.Intn(contZ - int(tp.size.Z) + 1)),
			}
		}
		e := makeBoxEntityWithTag(nextID, tp.size, rotMask, tp.tagID, anchor, randomInit, nil)
		b.AddEntities(e)
		b.SetDomain(e.ID, director.PlacementDomain{
			Kind: director.DomainBox,
			Min:  geometry.Point64{X: 0, Y: 0, Z: 0},
			Max:  geometry.Point64{X: contX - 1, Y: contY - 1, Z: contZ - 1},
			Step: geometry.Point64{X: 1, Y: 1, Z: 1},
		})
		totalVol += tp.vol
		nextID++
	}

	b.AddHardRule(&rules.NoCollisionRule{Target: rules.Selector{MatchAny: true}, Obstacle: rules.Selector{MatchAny: true}})
	b.AddHardRule(&rules.ContainmentRule{
		Target: rules.Selector{MatchAny: true},
		Min:    geometry.Point64{X: 0, Y: 0, Z: 0},
		Max:    geometry.Point64{X: contX, Y: contY, Z: contZ},
	})
	for _, tp := range types {
		b.AddSoftRule(&rules.UnplacedPenaltyRule{
			Target:  rules.Selector{Mask: tags.NewMask().With(tp.tagID)},
			Penalty: float64(tp.vol) / 10000.0,
		}, 1.0)
	}

	state, err := b.Build()
	if err != nil {
		panic(err)
	}
	return state, director.NewScoreDirector(state), contVol
}

func runKnapsackAblation(t *testing.T, title string, rotMask geometry.RotationMask) {
	t.Helper()
	budget := 150 * time.Millisecond
	order := []string{"Constructive", "LS-Random", "Warm+LS", "Warm+LS+LNS"}
	results := make(map[string][]seedMetrics, len(order))

	for sIdx := 0; sIdx < ablationSeeds; sIdx++ {
		seed := int64(1000 + sIdx*17)
		for _, cfgName := range order {
			randomInit := cfgName == "LS-Random"
			state, sd, contVol := buildKnapsackScene(seed, rotMask, randomInit)

			var res LocalSearchResult
			var score director.Score
			var ttff float64

			switch cfgName {
			case "Constructive":
				t0 := time.Now()
				score = NewExtremePointsPlacer(ExtremePointsConfig{Seed: seed, AllowInfeasible: false}).Place(sd)
				if score.IsFeasible() {
					ttff = float64(time.Since(t0).Microseconds()) / 1000.0
				}
			case "LS-Random":
				lsCfg := DefaultLocalSearchConfig()
				lsCfg.Seed = seed
				lsCfg.TimeBudget = budget
				lsCfg.MaxIterations = 0
				lsCfg.Mode = RelaxAdaptive
				lsCfg.AllowUnplace = true
				lsCfg.EnableLNS = false
				res = NewLocalSearchSolver(sd, lsCfg).Solve()
				score = res.FinalScore
				ttff = float64(res.TimeToFirstFeasible.Microseconds()) / 1000.0
			case "Warm+LS", "Warm+LS+LNS":
				t0 := time.Now()
				cScore := NewExtremePointsPlacer(ExtremePointsConfig{Seed: seed, AllowInfeasible: false}).Place(sd)
				consDur := time.Since(t0)
				rem := budget - consDur
				if rem < time.Millisecond {
					rem = time.Millisecond
				}
				lsCfg := DefaultLocalSearchConfig()
				lsCfg.Seed = seed
				lsCfg.TimeBudget = rem
				lsCfg.MaxIterations = 0
				lsCfg.Mode = RelaxAdaptive
				lsCfg.AllowUnplace = true
				lsCfg.EnableLNS = cfgName == "Warm+LS+LNS"
				lsCfg.LNSStagnation = 5000
				res = NewLocalSearchSolver(sd, lsCfg).Solve()
				score = res.FinalScore
				if cScore.IsFeasible() {
					ttff = float64(consDur.Microseconds()) / 1000.0
				} else if res.HasFeasible {
					ttff = float64((consDur + res.TimeToFirstFeasible).Microseconds()) / 1000.0
				}
			}

			var placedVol int64
			for i, e := range state.Entities {
				if state.IsPlaced(i) {
					placedVol += boxVolume(e)
				}
			}
			utilPct := 100.0 * float64(placedVol) / float64(contVol)
			results[cfgName] = append(results[cfgName], seedMetrics{
				feasible:    score.IsFeasible(),
				hard:        score.HardFloat(),
				ttffMs:      ttff,
				primary:     utilPct,
				soft:        score.SoftFloat(),
				movesPerSec: res.MovesPerSec,
			})
		}
	}
	logAblationTable(t, title, "Util%↑", order, results)
	requireFeas(t, title, results, "Warm+LS+LNS", 100.0)
	_, _, _, utilMed, _, _, _, _ := summarizeMetrics(results["Warm+LS+LNS"])
	minUtil := 70.0
	if rotMask == geometry.RotAll24 {
		minUtil = 75.0
	}
	if utilMed < minUtil {
		t.Errorf("%s [Warm+LS+LNS]: Util%% = %.2f < %.2f", title, utilMed, minUtil)
	}
}

// --- Domain 1B: 3D Strip Packing (MPV Class 9 Exact Optimum = 100) ---

type rect3 struct {
	x, y, z int16
	w, h, d int16
}

func guillotineCube25(seed int64) []geometry.Point {
	rnd := rand.New(rand.NewSource(seed)) // #nosec G404 -- deterministic benchmark generator
	boxes := []rect3{{0, 0, 0, 100, 100, 100}}
	for len(boxes) < 25 {
		bestIdx := -1
		bestVol := int64(-1)
		for i, bx := range boxes {
			if bx.w < 10 && bx.h < 10 && bx.d < 10 {
				continue
			}
			vol := int64(bx.w) * int64(bx.h) * int64(bx.d)
			if vol > bestVol {
				bestVol = vol
				bestIdx = i
			}
		}
		if bestIdx < 0 {
			break
		}
		bx := boxes[bestIdx]
		var axes []int
		if bx.w >= 10 {
			axes = append(axes, 0)
		}
		if bx.h >= 10 {
			axes = append(axes, 1)
		}
		if bx.d >= 10 {
			axes = append(axes, 2)
		}
		axis := axes[rnd.Intn(len(axes))]
		var b1, b2 rect3
		b1, b2 = bx, bx
		switch axis {
		case 0:
			cut := int16(5 + rnd.Intn(int(bx.w)-9))
			b1.w = cut
			b2.x += cut
			b2.w = bx.w - cut
		case 1:
			cut := int16(5 + rnd.Intn(int(bx.h)-9))
			b1.h = cut
			b2.y += cut
			b2.h = bx.h - cut
		case 2:
			cut := int16(5 + rnd.Intn(int(bx.d)-9))
			b1.d = cut
			b2.z += cut
			b2.d = bx.d - cut
		}
		boxes[bestIdx] = b1
		boxes = append(boxes, b2)
	}
	out := make([]geometry.Point, len(boxes))
	for i, bx := range boxes {
		out[i] = geometry.Point{X: bx.w, Y: bx.h, Z: bx.d}
	}
	return out
}

func buildStripScene(seed int64, randomInit bool) (*director.State, *director.ScoreDirector) {
	rnd := rand.New(rand.NewSource(seed)) // #nosec G404 -- deterministic benchmark generator
	sizes := guillotineCube25(seed)
	b := director.NewBuilder(
		geometry.Point64{X: 0, Y: 0, Z: 0},
		geometry.Point64{X: 300, Y: 100, Z: 100},
		16,
	)
	for i, sz := range sizes {
		var anchor geometry.Point64
		if randomInit {
			anchor = geometry.Point64{
				X: int64(rnd.Intn(300 - int(sz.X) + 1)),
				Y: int64(rnd.Intn(100 - int(sz.Y) + 1)),
				Z: int64(rnd.Intn(100 - int(sz.Z) + 1)),
			}
		}
		e := makeBoxEntityWithTag(uint64(i+1), sz, geometry.RotNone, 0, anchor, randomInit, nil)
		b.AddEntities(e)
		b.SetDomain(e.ID, director.PlacementDomain{
			Kind: director.DomainBox,
			Min:  geometry.Point64{X: 0, Y: 0, Z: 0},
			Max:  geometry.Point64{X: 299, Y: 99, Z: 99},
			Step: geometry.Point64{X: 1, Y: 1, Z: 1},
		})
	}
	b.AddHardRule(&rules.NoCollisionRule{Target: rules.Selector{MatchAny: true}, Obstacle: rules.Selector{MatchAny: true}})
	b.AddHardRule(&rules.ContainmentRule{
		Target: rules.Selector{MatchAny: true},
		Min:    geometry.Point64{X: 0, Y: 0, Z: 0},
		Max:    geometry.Point64{X: 300, Y: 100, Z: 100},
	})
	b.AddHardRule(&rules.UnplacedPenaltyRule{Target: rules.Selector{MatchAny: true}, Penalty: 1000.0})
	b.AddSoftRule(&rules.BoundingBoxRule{Target: rules.Selector{MatchAny: true}, Axes: rules.BBoxAxisX}, 1.0)

	state, err := b.Build()
	if err != nil {
		panic(err)
	}
	return state, director.NewScoreDirector(state)
}

func runStripAblation(t *testing.T) {
	t.Helper()
	budget := 150 * time.Millisecond
	order := []string{"Constructive", "LS-Random", "Warm+LS", "Warm+LS+LNS"}
	results := make(map[string][]seedMetrics, len(order))

	for sIdx := 0; sIdx < ablationSeeds; sIdx++ {
		seed := int64(2000 + sIdx*19)
		for _, cfgName := range order {
			randomInit := cfgName == "LS-Random"
			state, sd := buildStripScene(seed, randomInit)

			var res LocalSearchResult
			var score director.Score
			var ttff float64

			switch cfgName {
			case "Constructive":
				t0 := time.Now()
				score = NewExtremePointsPlacer(ExtremePointsConfig{Seed: seed, AllowInfeasible: false}).Place(sd)
				if score.IsFeasible() && allEntitiesPlaced(state) {
					ttff = float64(time.Since(t0).Microseconds()) / 1000.0
				}
			case "LS-Random":
				lsCfg := DefaultLocalSearchConfig()
				lsCfg.Seed = seed
				lsCfg.TimeBudget = budget
				lsCfg.MaxIterations = 0
				lsCfg.Mode = RelaxAdaptive
				lsCfg.EnableLNS = false
				res = NewLocalSearchSolver(sd, lsCfg).Solve()
				score = res.FinalScore
				ttff = float64(res.TimeToFirstFeasible.Microseconds()) / 1000.0
			case "Warm+LS", "Warm+LS+LNS":
				t0 := time.Now()
				cScore := NewExtremePointsPlacer(ExtremePointsConfig{Seed: seed, AllowInfeasible: true}).Place(sd)
				consDur := time.Since(t0)
				rem := budget - consDur
				if rem < time.Millisecond {
					rem = time.Millisecond
				}
				lsCfg := DefaultLocalSearchConfig()
				lsCfg.Seed = seed
				lsCfg.TimeBudget = rem
				lsCfg.MaxIterations = 0
				lsCfg.Mode = RelaxAdaptive
				lsCfg.EnableLNS = cfgName == "Warm+LS+LNS"
				lsCfg.LNSStagnation = 5000
				res = NewLocalSearchSolver(sd, lsCfg).Solve()
				score = res.FinalScore
				if cScore.IsFeasible() {
					ttff = float64(consDur.Microseconds()) / 1000.0
				} else if res.HasFeasible {
					ttff = float64((consDur + res.TimeToFirstFeasible).Microseconds()) / 1000.0
				}
			}

			var minX, maxX int64 = math.MaxInt64, math.MinInt64
			for i, e := range state.Entities {
				if !state.IsPlaced(i) {
					continue
				}
				bMin, bMax := e.WorldBounds()
				if bMin.X < minX {
					minX = bMin.X
				}
				if bMax.X > maxX {
					maxX = bMax.X
				}
			}
			span := float64(maxX - minX)
			gapPct := (span - 100.0)
			results[cfgName] = append(results[cfgName], seedMetrics{
				feasible:    score.IsFeasible() && allEntitiesPlaced(state),
				hard:        score.HardFloat(),
				ttffMs:      ttff,
				primary:     gapPct,
				soft:        span,
				movesPerSec: res.MovesPerSec,
			})
		}
	}
	logAblationTable(t, "Domain 1B: 3D Strip Packing (MPV Class 9, Opt=100, RotNone, 150ms)", "Gap%↓", order, results)
	requireFeas(t, "Domain 1B", results, "Warm+LS+LNS", 100.0)
}

// --- Domain 1C: Multi-Bin 3D-BPP via ZoneLoadRule ---

func buildMultiBinScene(seed int64, randomInit bool) (*director.State, *director.ScoreDirector) {
	rnd := rand.New(rand.NewSource(seed)) // #nosec G404 -- deterministic benchmark generator
	const (
		numBins = 6
		binSize = 100
		wallGap = 10
		worldX  = numBins*binSize + (numBins-1)*wallGap
	)

	b := director.NewBuilder(
		geometry.Point64{X: 0, Y: 0, Z: 0},
		geometry.Point64{X: worldX, Y: binSize, Z: binSize},
		32,
	)

	const (
		tagBin  = 1
		tagWall = 2
	)
	for i := 0; i < numBins; i++ {
		x0 := int64(i * (binSize + wallGap))
		b.AddZones(zones.BuildTestZone(zones.TestZone{
			ID:     uint64(100 + i),
			Anchor: geometry.Point64{X: x0, Y: 0, Z: 0},
			W:      binSize, H: binSize, D: binSize,
			Tags: []int{tagBin},
		}))
		if i < numBins-1 {
			b.AddZones(zones.BuildTestZone(zones.TestZone{
				ID:     uint64(200 + i),
				Anchor: geometry.Point64{X: x0 + binSize, Y: 0, Z: 0},
				W:      wallGap, H: binSize, D: binSize,
				Tags: []int{tagWall},
			}))
		}
	}

	for i := 0; i < 30; i++ {
		sz := geometry.Point{
			X: int16(20 + rnd.Intn(36)),
			Y: int16(20 + rnd.Intn(36)),
			Z: int16(20 + rnd.Intn(36)),
		}
		var anchor geometry.Point64
		if randomInit {
			// sample uniformly across the full `DomainBox` without avoiding walls
			anchor = geometry.Point64{
				X: int64(rnd.Intn(worldX - int(sz.X) + 1)),
				Y: int64(rnd.Intn(binSize - int(sz.Y) + 1)),
				Z: int64(rnd.Intn(binSize - int(sz.Z) + 1)),
			}
		}
		e := makeBoxEntityWithTag(uint64(i+1), sz, geometry.RotAll24, 0, anchor, randomInit, nil)
		b.AddEntities(e)
		b.SetDomain(e.ID, director.PlacementDomain{
			Kind: director.DomainBox,
			Min:  geometry.Point64{X: 0, Y: 0, Z: 0},
			Max:  geometry.Point64{X: worldX - 1, Y: binSize - 1, Z: binSize - 1},
			Step: geometry.Point64{X: 1, Y: 1, Z: 1},
		})
	}

	b.AddHardRule(&rules.NoCollisionRule{Target: rules.Selector{MatchAny: true}, Obstacle: rules.Selector{MatchAny: true}})
	b.AddHardRule(&rules.ContainmentRule{
		Target: rules.Selector{MatchAny: true},
		Min:    geometry.Point64{X: 0, Y: 0, Z: 0},
		Max:    geometry.Point64{X: worldX, Y: binSize, Z: binSize},
	})
	b.AddHardRule(&rules.ZoneExclusionRule{
		Target: rules.Selector{MatchAny: true},
		Zone:   rules.Selector{Mask: tags.NewMask().With(tagWall)},
	})
	b.AddHardRule(&rules.UnplacedPenaltyRule{Target: rules.Selector{MatchAny: true}, Penalty: 1000.0})
	b.AddSoftRule(&rules.ZoneLoadRule{
		Target:            rules.Selector{MatchAny: true},
		ZoneSelector:      rules.Selector{Mask: tags.NewMask().With(tagBin)},
		PropIndex:         -1,
		ActiveZonePenalty: 100.0,
	}, 1.0)

	state, err := b.Build()
	if err != nil {
		panic(err)
	}
	return state, director.NewScoreDirector(state)
}

func runMultiBinAblation(t *testing.T) {
	t.Helper()
	budget := 150 * time.Millisecond
	order := []string{"Constructive", "LS-Random", "Warm+LS", "Warm+LS+LNS"}
	results := make(map[string][]seedMetrics, len(order))

	for sIdx := 0; sIdx < ablationSeeds; sIdx++ {
		seed := int64(3000 + sIdx*23)
		for _, cfgName := range order {
			randomInit := cfgName == "LS-Random"
			state, sd := buildMultiBinScene(seed, randomInit)

			var res LocalSearchResult
			var score director.Score
			var ttff float64

			switch cfgName {
			case "Constructive":
				t0 := time.Now()
				score = NewExtremePointsPlacer(ExtremePointsConfig{Seed: seed, AllowInfeasible: false}).Place(sd)
				if score.IsFeasible() && allEntitiesPlaced(state) {
					ttff = float64(time.Since(t0).Microseconds()) / 1000.0
				}
			case "LS-Random":
				lsCfg := DefaultLocalSearchConfig()
				lsCfg.Seed = seed
				lsCfg.TimeBudget = budget
				lsCfg.MaxIterations = 0
				lsCfg.Mode = RelaxAdaptive
				lsCfg.EnableLNS = false
				res = NewLocalSearchSolver(sd, lsCfg).Solve()
				score = res.FinalScore
				ttff = float64(res.TimeToFirstFeasible.Microseconds()) / 1000.0
			case "Warm+LS", "Warm+LS+LNS":
				t0 := time.Now()
				cScore := NewExtremePointsPlacer(ExtremePointsConfig{Seed: seed, AllowInfeasible: true}).Place(sd)
				consDur := time.Since(t0)
				rem := budget - consDur
				if rem < time.Millisecond {
					rem = time.Millisecond
				}
				lsCfg := DefaultLocalSearchConfig()
				lsCfg.Seed = seed
				lsCfg.TimeBudget = rem
				lsCfg.MaxIterations = 0
				lsCfg.Mode = RelaxAdaptive
				lsCfg.EnableLNS = cfgName == "Warm+LS+LNS"
				lsCfg.LNSStagnation = 5000
				res = NewLocalSearchSolver(sd, lsCfg).Solve()
				score = res.FinalScore
				if cScore.IsFeasible() {
					ttff = float64(consDur.Microseconds()) / 1000.0
				} else if res.HasFeasible {
					ttff = float64((consDur + res.TimeToFirstFeasible).Microseconds()) / 1000.0
				}
			}

			var usedMask uint32
			for i, e := range state.Entities {
				if !state.IsPlaced(i) {
					continue
				}
				bMin, bMax := e.WorldBounds()
				c := geometry.BoundsCenter(bMin, bMax)
				binIdx := int(c.X / 110)
				if binIdx >= 0 && binIdx < 32 {
					usedMask |= 1 << binIdx
				}
			}
			activeBins := 0
			for bIdx := 0; bIdx < 6; bIdx++ {
				if usedMask&(1<<bIdx) != 0 {
					activeBins++
				}
			}

			results[cfgName] = append(results[cfgName], seedMetrics{
				feasible:    score.IsFeasible() && allEntitiesPlaced(state),
				hard:        score.HardFloat(),
				ttffMs:      ttff,
				primary:     float64(activeBins),
				soft:        score.SoftFloat(),
				movesPerSec: res.MovesPerSec,
			})
		}
	}
	logAblationTable(t, "Domain 1C: Multi-Bin 3D-BPP via ZoneLoadRule (30 boxes, 6 bins, 150ms)", "Bins↓", order, results)
	requireFeas(t, "Domain 1C", results, "Warm+LS+LNS", 100.0)
	if _, _, _, binsMed, _, _, _, _ := summarizeMetrics(results["Warm+LS+LNS"]); binsMed > 4.0 {
		t.Errorf("Domain 1C [Warm+LS+LNS]: Bins = %.2f > 4.0", binsMed)
	}
}

// --- Domain 2A & 2B: Graph Slotting with ZoneLoadRule ---

type slotEdge struct {
	u, v   int
	weight float64
}

func buildSlotGraphScene(seed int64, nEntities, nZones, slotsPerZone, nEdges int, maxLoad float64, randomInit bool) (*director.State, *director.ScoreDirector, []slotEdge, []float64, []geometry.Point64, float64) {
	rnd := rand.New(rand.NewSource(seed)) // #nosec G404 -- deterministic benchmark generator
	totalSlots := nZones * slotsPerZone
	worldX := int64(nZones*50 + 100)
	worldY := int64(slotsPerZone*20 + 100)

	b := director.NewBuilder(
		geometry.Point64{X: 0, Y: 0, Z: 0},
		geometry.Point64{X: worldX, Y: worldY, Z: 64},
		32,
	)

	const zoneTag = 1
	slots := make([]director.SlotDef, totalSlots)
	slotCenters := make([]geometry.Point64, totalSlots)
	for z := 0; z < nZones; z++ {
		zx := int64(10 + z*50)
		b.AddZones(zones.BuildTestZone(zones.TestZone{
			ID:     uint64(1000 + z),
			Anchor: geometry.Point64{X: zx, Y: 10, Z: 0},
			W:      40, H: int16(slotsPerZone*20 + 10), D: 32,
			Tags: []int{zoneTag},
		}))
		for k := 0; k < slotsPerZone; k++ {
			sIdx := z*slotsPerZone + k
			anchor := geometry.Point64{X: zx + 10, Y: int64(15 + k*20), Z: 0}
			slots[sIdx] = director.SlotDef{Anchor: anchor}
			slotCenters[sIdx] = geometry.Point64{X: anchor.X + 2, Y: anchor.Y + 2, Z: 2}
		}
	}
	sg := director.NewSlotGroup(slots)
	sgIdx := b.AddSlotGroup(sg)

	perm := rnd.Perm(totalSlots)
	loads := make([]float64, nEntities)
	totalLoad := 0.0
	maxSingleLoad := 0.0
	for i := 0; i < nEntities; i++ {
		loads[i] = float64(10 + rnd.Intn(21))
		totalLoad += loads[i]
		if loads[i] > maxSingleLoad {
			maxSingleLoad = loads[i]
		}
		e := makeBoxEntityWithTag(uint64(i+1), geometry.Point{X: 4, Y: 4, Z: 4}, geometry.RotNone, 0, geometry.Point64{}, randomInit, []float64{loads[i]})
		b.AddEntities(e)
		b.SetDomain(e.ID, director.PlacementDomain{Kind: director.DomainSlots, SlotGroup: sgIdx})
		if randomInit {
			b.SetEntitySlot(e.ID, int32(perm[i]), true)
		} else {
			b.SetEntitySlot(e.ID, director.NoSlot, false)
		}
	}
	if maxLoad <= 0 {
		maxLoad = math.Ceil(totalLoad / float64(nZones) * 1.15)
		if maxLoad < maxSingleLoad {
			maxLoad = maxSingleLoad
		}
	}

	edges := make([]slotEdge, 0, nEdges)
	seenEdge := make(map[int]struct{}, nEdges)
	for len(edges) < nEdges {
		u := rnd.Intn(nEntities)
		v := rnd.Intn(nEntities)
		if u == v {
			continue
		}
		if u > v {
			u, v = v, u
		}
		key := u*nEntities + v
		if _, dup := seenEdge[key]; dup {
			continue
		}
		seenEdge[key] = struct{}{}
		w := 0.5 + float64(rnd.Intn(5))*0.5
		edges = append(edges, slotEdge{u: u, v: v, weight: w})
		b.AddSoftRule(&rules.DistanceRule{
			From:   rules.ByID(uint64(u + 1)),
			To:     rules.ByID(uint64(v + 1)),
			Bounds: rules.AttractBounds(),
			Metric: geometry.L1Metric{},
		}, w)
	}

	b.AddHardRule(&rules.UnplacedPenaltyRule{Target: rules.Selector{MatchAny: true}, Penalty: 1000.0})
	b.AddHardRule(&rules.ZoneLoadRule{
		Target:       rules.Selector{MatchAny: true},
		ZoneSelector: rules.Selector{Mask: tags.NewMask().With(zoneTag)},
		PropIndex:    0,
		MaxProp:      maxLoad,
		HasMaxProp:   true,
	})

	state, err := b.Build()
	if err != nil {
		panic(err)
	}
	return state, director.NewScoreDirector(state), edges, loads, slotCenters, maxLoad
}

func solveSmallSlotExact(nEntities, nZones, slotsPerZone int, edges []slotEdge, loads []float64, slotCenters []geometry.Point64, maxLoad float64) float64 {
	totalSlots := nZones * slotsPerZone
	adj := make([][]slotEdge, nEntities)
	for _, ed := range edges {
		if ed.u < ed.v {
			adj[ed.v] = append(adj[ed.v], ed)
		} else {
			adj[ed.u] = append(adj[ed.u], slotEdge{u: ed.v, v: ed.u, weight: ed.weight})
		}
	}

	assigned := make([]int, nEntities)
	usedSlot := make([]bool, totalSlots)
	zoneLoad := make([]float64, nZones)
	bestCost := math.Inf(1)

	var dfs func(idx int, curCost float64)
	dfs = func(idx int, curCost float64) {
		if curCost >= bestCost {
			return
		}
		if idx == nEntities {
			bestCost = curCost
			return
		}
		for s := 0; s < totalSlots; s++ {
			if usedSlot[s] {
				continue
			}
			z := s / slotsPerZone
			if zoneLoad[z]+loads[idx] > maxLoad+1e-9 {
				continue
			}
			added := 0.0
			cA := slotCenters[s]
			for _, ed := range adj[idx] {
				cB := slotCenters[assigned[ed.u]]
				d := (geometry.L1Metric{}).Distance(cA, cB)
				added += float64(math.Round(d*ed.weight*float64(director.ScoreScale))) / float64(director.ScoreScale)
			}
			if curCost+added >= bestCost {
				continue
			}
			usedSlot[s] = true
			zoneLoad[z] += loads[idx]
			assigned[idx] = s
			dfs(idx+1, curCost+added)
			zoneLoad[z] -= loads[idx]
			usedSlot[s] = false
		}
	}
	dfs(0, 0)
	return bestCost
}

func runSlotAblation(t *testing.T, title string, nEntities, nZones, slotsPerZone, nEdges int, maxLoad float64, budget time.Duration, checkExact bool) {
	t.Helper()
	order := []string{"Constructive", "LS-Random", "Warm+LS", "Warm+LS+LNS"}
	results := make(map[string][]seedMetrics, len(order))

	for sIdx := 0; sIdx < ablationSeeds; sIdx++ {
		seed := int64(4000 + sIdx*29)
		var exactOpt float64
		if checkExact {
			_, _, edges, loads, slotCenters, capVal := buildSlotGraphScene(seed, nEntities, nZones, slotsPerZone, nEdges, maxLoad, false)
			exactOpt = solveSmallSlotExact(nEntities, nZones, slotsPerZone, edges, loads, slotCenters, capVal)
		}

		for _, cfgName := range order {
			randomInit := cfgName == "LS-Random"
			state, sd, _, _, _, _ := buildSlotGraphScene(seed, nEntities, nZones, slotsPerZone, nEdges, maxLoad, randomInit)

			var res LocalSearchResult
			var score director.Score
			var ttff float64

			switch cfgName {
			case "Constructive":
				t0 := time.Now()
				score = NewSlotGreedyPlacer(SlotGreedyConfig{Seed: seed, AllowInfeasible: false}).Place(sd)
				if score.IsFeasible() && allEntitiesPlaced(state) {
					ttff = float64(time.Since(t0).Microseconds()) / 1000.0
				}
			case "LS-Random":
				lsCfg := DefaultLocalSearchConfig()
				lsCfg.Seed = seed
				lsCfg.TimeBudget = budget
				lsCfg.MaxIterations = 0
				lsCfg.Mode = RelaxAdaptive
				lsCfg.EnableLNS = false
				res = NewLocalSearchSolver(sd, lsCfg).Solve()
				score = res.FinalScore
				ttff = float64(res.TimeToFirstFeasible.Microseconds()) / 1000.0
			case "Warm+LS", "Warm+LS+LNS":
				t0 := time.Now()
				cScore := NewSlotGreedyPlacer(SlotGreedyConfig{Seed: seed, AllowInfeasible: true}).Place(sd)
				consDur := time.Since(t0)
				rem := budget - consDur
				if rem < time.Millisecond {
					rem = time.Millisecond
				}
				lsCfg := DefaultLocalSearchConfig()
				lsCfg.Seed = seed
				lsCfg.TimeBudget = rem
				lsCfg.MaxIterations = 0
				lsCfg.Mode = RelaxAdaptive
				lsCfg.EnableLNS = cfgName == "Warm+LS+LNS"
				lsCfg.LNSStagnation = 5000
				res = NewLocalSearchSolver(sd, lsCfg).Solve()
				score = res.FinalScore
				if cScore.IsFeasible() {
					ttff = float64(consDur.Microseconds()) / 1000.0
				} else if res.HasFeasible {
					ttff = float64((consDur + res.TimeToFirstFeasible).Microseconds()) / 1000.0
				}
			}

			primary := score.SoftFloat()
			if checkExact && exactOpt > 0 && !math.IsInf(exactOpt, 1) {
				primary = 100.0 * (score.SoftFloat() - exactOpt) / exactOpt
			}
			results[cfgName] = append(results[cfgName], seedMetrics{
				feasible:    score.IsFeasible() && allEntitiesPlaced(state),
				hard:        score.HardFloat(),
				ttffMs:      ttff,
				primary:     primary,
				soft:        score.SoftFloat(),
				movesPerSec: res.MovesPerSec,
			})
		}
	}

	priLabel := "Soft↓"
	if checkExact {
		priLabel = "OptGap%↓"
	}
	logAblationTable(t, title, priLabel, order, results)
	requireFeas(t, title, results, "Warm+LS+LNS", 100.0)
	_, _, _, fullPri, _, _, _, _ := summarizeMetrics(results["Warm+LS+LNS"])
	if checkExact {
		if fullPri > 2.0 {
			t.Errorf("%s [Warm+LS+LNS]: OptGap%% = %.2f > 2.0", title, fullPri)
		}
	} else {
		_, _, _, consPri, _, _, _, _ := summarizeMetrics(results["Constructive"])
		if fullPri >= consPri*0.75 {
			t.Errorf("%s [Warm+LS+LNS]: Soft = %.2f >= 0.75 * Constructive (%.2f)", title, fullPri, consPri)
		}
	}
}

// --- Domain 3: 2.5D Obstacle Layout (NavGridMetric vs L1Metric) ---

func makeLShapeVoxels() []geometry.Point {
	var pts []geometry.Point
	for x := int16(0); x < 12; x++ {
		for y := int16(0); y < 6; y++ {
			for z := int16(0); z < 10; z++ {
				pts = append(pts, geometry.Point{X: x, Y: y, Z: z})
			}
		}
	}
	for x := int16(0); x < 6; x++ {
		for y := int16(6); y < 12; y++ {
			for z := int16(0); z < 10; z++ {
				pts = append(pts, geometry.Point{X: x, Y: y, Z: z})
			}
		}
	}
	return pts
}

func buildObstacleLayoutScene(seed int64, metric geometry.Metric, randomInit bool) (*director.State, *director.ScoreDirector, *geometry.NavGridMetric, []slotEdge) {
	rnd := rand.New(rand.NewSource(seed)) // #nosec G404 -- deterministic benchmark generator
	const (
		wX = 200
		wY = 120
		wZ = 40
	)
	b := director.NewBuilder(
		geometry.Point64{X: 0, Y: 0, Z: 0},
		geometry.Point64{X: wX, Y: wY, Z: wZ},
		16,
	)

	wallBounds := []geometry.Bounds64{
		{Min: geometry.Point64{X: 64, Y: 0, Z: 0}, Max: geometry.Point64{X: 72, Y: 88, Z: 30}},
		{Min: geometry.Point64{X: 132, Y: 32, Z: 0}, Max: geometry.Point64{X: 140, Y: 120, Z: 30}},
	}
	navMetric, err := geometry.NewNavGridMetric(geometry.NavGridConfig{
		WorldMin:     geometry.Point64{X: 0, Y: 0, Z: 0},
		WorldMax:     geometry.Point64{X: wX, Y: wY, Z: wZ},
		Step:         4,
		Force2D:      true,
		MaxPairCells: 4096,
	}, wallBounds)
	if err != nil {
		panic(err)
	}
	if metric == nil {
		metric = navMetric
	}

	for i, wb := range wallBounds {
		sz := geometry.Point{
			X: int16(wb.Max.X - wb.Min.X),
			Y: int16(wb.Max.Y - wb.Min.Y),
			Z: int16(wb.Max.Z - wb.Min.Z),
		}
		def := entity.NewEntityDef(true, geometry.RotNone, nil, geometry.Box{W: sz.X, H: sz.Y, D: sz.Z}, nil)
		wEnt := entity.NewEntity(def, uint64(900+i), tags.NewMask(), wb.Min)
		wEnt.State.Placed = true
		b.AddEntities(wEnt)
	}

	const corridorTag = 1
	b.AddZones(zones.BuildTestZone(zones.TestZone{
		ID:     500,
		Anchor: geometry.Point64{X: 0, Y: 96, Z: 0},
		W:      52, H: 24, D: 30,
		Tags: []int{corridorTag},
	}))

	lShape := geometry.NewVoxelShape(makeLShapeVoxels())
	for i := 0; i < 20; i++ {
		var shape geometry.Shape
		var sx, sy int
		if i < 14 {
			w := int16(8 + rnd.Intn(7))
			h := int16(8 + rnd.Intn(7))
			shape = geometry.Box{W: w, H: h, D: 10}
			sx, sy = int(w), int(h)
		} else {
			shape = lShape
			sx, sy = 12, 12
		}
		var anchor geometry.Point64
		if randomInit {
			anchor = geometry.Point64{
				X: int64(rnd.Intn(wX - sx + 1)),
				Y: int64(rnd.Intn(wY - sy + 1)),
				Z: 0,
			}
		}
		def := entity.NewEntityDef(false, geometry.RotAxisZ, nil, shape, nil)
		e := entity.NewEntity(def, uint64(i+1), tags.NewMask(), anchor)
		e.State.Placed = randomInit
		b.AddEntities(e)
		b.SetDomain(e.ID, director.PlacementDomain{
			Kind: director.DomainBox,
			Min:  geometry.Point64{X: 0, Y: 0, Z: 0},
			Max:  geometry.Point64{X: wX - 1, Y: wY - 1, Z: 0},
			Step: geometry.Point64{X: 1, Y: 1, Z: 1},
		})
	}

	edges := make([]slotEdge, 0, 35)
	seen := make(map[int]struct{}, 35)
	for len(edges) < 35 {
		u := rnd.Intn(20)
		v := rnd.Intn(20)
		if u == v {
			continue
		}
		if u > v {
			u, v = v, u
		}
		key := u*20 + v
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		w := 0.5 + float64(rnd.Intn(4))*0.5
		edges = append(edges, slotEdge{u: u, v: v, weight: w})
		b.AddSoftRule(&rules.DistanceRule{
			From:   rules.ByID(uint64(u + 1)),
			To:     rules.ByID(uint64(v + 1)),
			Bounds: rules.AttractBounds(),
			Metric: metric,
		}, w)
	}

	b.AddHardRule(&rules.NoCollisionRule{Target: rules.Selector{MatchAny: true}, Obstacle: rules.Selector{MatchAny: true}})
	b.AddHardRule(&rules.ContainmentRule{
		Target: rules.Selector{MatchAny: true},
		Min:    geometry.Point64{X: 0, Y: 0, Z: 0},
		Max:    geometry.Point64{X: wX, Y: wY, Z: wZ},
	})
	b.AddHardRule(&rules.ZoneExclusionRule{
		Target: rules.Selector{MatchAny: true},
		Zone:   rules.Selector{Mask: tags.NewMask().With(corridorTag)},
	})
	b.AddHardRule(&rules.UnplacedPenaltyRule{Target: rules.Selector{MatchAny: true}, Penalty: 1000.0})

	state, err := b.Build()
	if err != nil {
		panic(err)
	}
	return state, director.NewScoreDirector(state), navMetric, edges
}

func evalTrueNavDistance(state *director.State, nav *geometry.NavGridMetric, edges []slotEdge) float64 {
	sum := 0.0
	for _, ed := range edges {
		if !state.IsPlaced(ed.u) || !state.IsPlaced(ed.v) {
			continue
		}
		aMin, aMax := state.Entities[ed.u].WorldBounds()
		bMin, bMax := state.Entities[ed.v].WorldBounds()
		pA := geometry.BoundsCenter(aMin, aMax)
		pB := geometry.BoundsCenter(bMin, bMax)
		sum += nav.Distance(pA, pB) * ed.weight
	}
	return sum
}

func runObstacleLayoutAblation(t *testing.T) {
	t.Helper()
	budget := 150 * time.Millisecond
	order := []string{"Constructive", "LS-Random", "Warm+LS", "Full-L1", "Warm+LS+LNS"}
	results := make(map[string][]seedMetrics, len(order))

	for sIdx := 0; sIdx < ablationSeeds; sIdx++ {
		seed := int64(5000 + sIdx*31)
		for _, cfgName := range order {
			randomInit := cfgName == "LS-Random"
			var optMetric geometry.Metric
			if cfgName == "Full-L1" {
				optMetric = geometry.L1Metric{}
			}
			state, sd, navMetric, edges := buildObstacleLayoutScene(seed, optMetric, randomInit)

			var res LocalSearchResult
			var score director.Score
			var ttff float64

			switch cfgName {
			case "Constructive":
				t0 := time.Now()
				score = NewExtremePointsPlacer(ExtremePointsConfig{Seed: seed, AllowInfeasible: false}).Place(sd)
				if score.IsFeasible() && allEntitiesPlaced(state) {
					ttff = float64(time.Since(t0).Microseconds()) / 1000.0
				}
			case "LS-Random":
				lsCfg := DefaultLocalSearchConfig()
				lsCfg.Seed = seed
				lsCfg.TimeBudget = budget
				lsCfg.MaxIterations = 0
				lsCfg.Mode = RelaxAdaptive
				lsCfg.EnableLNS = false
				res = NewLocalSearchSolver(sd, lsCfg).Solve()
				score = res.FinalScore
				ttff = float64(res.TimeToFirstFeasible.Microseconds()) / 1000.0
			case "Warm+LS", "Full-L1", "Warm+LS+LNS":
				t0 := time.Now()
				cScore := NewExtremePointsPlacer(ExtremePointsConfig{Seed: seed, AllowInfeasible: true}).Place(sd)
				consDur := time.Since(t0)
				rem := budget - consDur
				if rem < time.Millisecond {
					rem = time.Millisecond
				}
				lsCfg := DefaultLocalSearchConfig()
				lsCfg.Seed = seed
				lsCfg.TimeBudget = rem
				lsCfg.MaxIterations = 0
				lsCfg.Mode = RelaxAdaptive
				lsCfg.EnableLNS = cfgName != "Warm+LS"
				lsCfg.LNSStagnation = 5000
				res = NewLocalSearchSolver(sd, lsCfg).Solve()
				score = res.FinalScore
				if cScore.IsFeasible() {
					ttff = float64(consDur.Microseconds()) / 1000.0
				} else if res.HasFeasible {
					ttff = float64((consDur + res.TimeToFirstFeasible).Microseconds()) / 1000.0
				}
			}

			trueNav := evalTrueNavDistance(state, navMetric, edges)
			results[cfgName] = append(results[cfgName], seedMetrics{
				feasible:    score.IsFeasible() && allEntitiesPlaced(state),
				hard:        score.HardFloat(),
				ttffMs:      ttff,
				primary:     trueNav,
				soft:        score.SoftFloat(),
				movesPerSec: res.MovesPerSec,
			})
		}
	}
	logAblationTable(t, "Domain 3: 2.5D Obstacle Layout (20 entities, NavGrid vs L1, 150ms)", "NavDist↓", order, results)
	requireFeas(t, "Domain 3", results, "Warm+LS+LNS", 100.0)
	_, _, _, navFull, _, _, _, _ := summarizeMetrics(results["Warm+LS+LNS"])
	_, _, _, navL1, _, _, _, _ := summarizeMetrics(results["Full-L1"])
	_, _, _, navCons, _, _, _, _ := summarizeMetrics(results["Constructive"])
	if navFull >= navL1 {
		t.Errorf("Domain 3: NavDist(Warm+LS+LNS) = %.2f >= NavDist(Full-L1) = %.2f", navFull, navL1)
	}
	if navFull >= navCons {
		t.Errorf("Domain 3: NavDist(Warm+LS+LNS) = %.2f >= NavDist(Constructive) = %.2f", navFull, navCons)
	}
}

// --- Domain 4: Mixed Hybrid (Slots + Free 3D Boxes + Cross-Domain Graph + Clearance + ZoneLoad) ---

func buildMixedHybridScene(seed int64, randomInit bool) (*director.State, *director.ScoreDirector) {
	rnd := rand.New(rand.NewSource(seed)) // #nosec G404 -- deterministic benchmark generator
	const (
		wX        = 180
		wY        = 120
		wZ        = 60
		nSlotEnts = 8
		nBoxEnts  = 12
		nZones    = 2
		zoneTag   = 1
		boxTag    = 2
	)
	b := director.NewBuilder(
		geometry.Point64{X: 0, Y: 0, Z: 0},
		geometry.Point64{X: wX, Y: wY, Z: wZ},
		16,
	)

	slots := make([]director.SlotDef, 0, nZones*6)
	for z := 0; z < nZones; z++ {
		zx := int64(8 + z*30)
		b.AddZones(zones.BuildTestZone(zones.TestZone{
			ID:     uint64(2000 + z),
			Anchor: geometry.Point64{X: zx, Y: 8, Z: 0},
			W:      22, H: 104, D: 24,
			Tags: []int{zoneTag},
		}))
		for k := 0; k < 6; k++ {
			slots = append(slots, director.SlotDef{
				Anchor: geometry.Point64{X: zx + 6, Y: int64(14 + k*16), Z: 0},
			})
		}
	}
	sg := director.NewSlotGroup(slots)
	sgIdx := b.AddSlotGroup(sg)
	perm := rnd.Perm(len(slots))

	for i := 0; i < nSlotEnts; i++ {
		load := float64(10 + rnd.Intn(16))
		e := makeBoxEntityWithTag(uint64(i+1), geometry.Point{X: 8, Y: 8, Z: 8}, geometry.RotNone, 0, geometry.Point64{}, randomInit, []float64{load})
		b.AddEntities(e)
		b.SetDomain(e.ID, director.PlacementDomain{Kind: director.DomainSlots, SlotGroup: sgIdx})
		if randomInit {
			b.SetEntitySlot(e.ID, int32(perm[i]), true)
		} else {
			b.SetEntitySlot(e.ID, director.NoSlot, false)
		}
	}

	for i := 0; i < nBoxEnts; i++ {
		sz := geometry.Point{
			X: int16(10 + rnd.Intn(11)),
			Y: int16(10 + rnd.Intn(11)),
			Z: int16(10 + rnd.Intn(11)),
		}
		var anchor geometry.Point64
		if randomInit {
			anchor = geometry.Point64{
				X: int64(70 + rnd.Intn(wX-70-int(sz.X)+1)),
				Y: int64(rnd.Intn(wY - int(sz.Y) + 1)),
				Z: int64(rnd.Intn(wZ - int(sz.Z) + 1)),
			}
		}
		e := makeBoxEntityWithTag(uint64(nSlotEnts+i+1), sz, geometry.RotAll24, boxTag, anchor, randomInit, nil)
		b.AddEntities(e)
		b.SetDomain(e.ID, director.PlacementDomain{
			Kind: director.DomainBox,
			Min:  geometry.Point64{X: 70, Y: 0, Z: 0},
			Max:  geometry.Point64{X: wX - 1, Y: wY - 1, Z: wZ - 1},
			Step: geometry.Point64{X: 1, Y: 1, Z: 1},
		})
	}

	// cross-domain edges connect slot-bound entities to free 3D box entities
	for i := 0; i < 20; i++ {
		u := rnd.Intn(nSlotEnts)
		v := nSlotEnts + rnd.Intn(nBoxEnts)
		w := 0.5 + float64(rnd.Intn(4))*0.5
		b.AddSoftRule(&rules.DistanceRule{
			From:   rules.ByID(uint64(u + 1)),
			To:     rules.ByID(uint64(v + 1)),
			Bounds: rules.AttractBounds(),
			Metric: geometry.L1Metric{},
		}, w)
	}

	boxMask := tags.NewMask().With(boxTag)
	b.AddHardRule(&rules.NoCollisionRule{Target: rules.Selector{MatchAny: true}, Obstacle: rules.Selector{MatchAny: true}})
	b.AddHardRule(&rules.ClearanceRule{
		Target:   rules.Selector{Mask: boxMask},
		Obstacle: rules.Selector{Mask: boxMask},
		Padding:  geometry.Point64{X: 2, Y: 2, Z: 2},
	})
	b.AddHardRule(&rules.ContainmentRule{
		Target: rules.Selector{MatchAny: true},
		Min:    geometry.Point64{X: 0, Y: 0, Z: 0},
		Max:    geometry.Point64{X: wX, Y: wY, Z: wZ},
	})
	b.AddHardRule(&rules.ZoneLoadRule{
		Target:       rules.Selector{MatchAny: true},
		ZoneSelector: rules.Selector{Mask: tags.NewMask().With(zoneTag)},
		PropIndex:    0,
		MaxProp:      95.0,
		HasMaxProp:   true,
	})
	b.AddHardRule(&rules.UnplacedPenaltyRule{Target: rules.Selector{MatchAny: true}, Penalty: 1000.0})

	state, err := b.Build()
	if err != nil {
		panic(err)
	}
	return state, director.NewScoreDirector(state)
}

func runMixedHybridAblation(t *testing.T) {
	t.Helper()
	budget := 150 * time.Millisecond
	order := []string{"Constructive", "LS-Random", "Warm+LS", "Warm+LS+LNS"}
	results := make(map[string][]seedMetrics, len(order))

	for sIdx := 0; sIdx < ablationSeeds; sIdx++ {
		seed := int64(6000 + sIdx*37)
		for _, cfgName := range order {
			randomInit := cfgName == "LS-Random"
			state, sd := buildMixedHybridScene(seed, randomInit)

			var res LocalSearchResult
			var score director.Score
			var ttff float64

			switch cfgName {
			case "Constructive":
				t0 := time.Now()
				NewSlotGreedyPlacer(SlotGreedyConfig{Seed: seed, AllowInfeasible: false}).Place(sd)
				score = NewExtremePointsPlacer(ExtremePointsConfig{Seed: seed, AllowInfeasible: false}).Place(sd)
				if score.IsFeasible() && allEntitiesPlaced(state) {
					ttff = float64(time.Since(t0).Microseconds()) / 1000.0
				}
			case "LS-Random":
				lsCfg := DefaultLocalSearchConfig()
				lsCfg.Seed = seed
				lsCfg.TimeBudget = budget
				lsCfg.MaxIterations = 0
				lsCfg.Mode = RelaxAdaptive
				lsCfg.EnableLNS = false
				res = NewLocalSearchSolver(sd, lsCfg).Solve()
				score = res.FinalScore
				ttff = float64(res.TimeToFirstFeasible.Microseconds()) / 1000.0
			case "Warm+LS", "Warm+LS+LNS":
				t0 := time.Now()
				NewSlotGreedyPlacer(SlotGreedyConfig{Seed: seed, AllowInfeasible: true}).Place(sd)
				cScore := NewExtremePointsPlacer(ExtremePointsConfig{Seed: seed, AllowInfeasible: true}).Place(sd)
				consDur := time.Since(t0)
				rem := budget - consDur
				if rem < time.Millisecond {
					rem = time.Millisecond
				}
				lsCfg := DefaultLocalSearchConfig()
				lsCfg.Seed = seed
				lsCfg.TimeBudget = rem
				lsCfg.MaxIterations = 0
				lsCfg.Mode = RelaxAdaptive
				lsCfg.EnableLNS = cfgName == "Warm+LS+LNS"
				lsCfg.LNSStagnation = 5000
				res = NewLocalSearchSolver(sd, lsCfg).Solve()
				score = res.FinalScore
				if cScore.IsFeasible() {
					ttff = float64(consDur.Microseconds()) / 1000.0
				} else if res.HasFeasible {
					ttff = float64((consDur + res.TimeToFirstFeasible).Microseconds()) / 1000.0
				}
			}

			results[cfgName] = append(results[cfgName], seedMetrics{
				feasible:    score.IsFeasible() && allEntitiesPlaced(state),
				hard:        score.HardFloat(),
				ttffMs:      ttff,
				primary:     score.SoftFloat(),
				soft:        score.SoftFloat(),
				movesPerSec: res.MovesPerSec,
			})
		}
	}
	logAblationTable(t, "Domain 4: Mixed Hybrid (8 slots + 12 boxes, cross-domain graph, 150ms)", "Soft↓", order, results)
	requireFeas(t, "Domain 4", results, "LS-Random", 100.0)
	requireFeas(t, "Domain 4", results, "Warm+LS", 100.0)
	requireFeas(t, "Domain 4", results, "Warm+LS+LNS", 100.0)
}

// --- Domain 5: Orientation + Alignment + Separation + Z-Axis BoundingBox + VoxelShapes ---

func buildOrientedZStackScene(seed int64, randomInit bool) (*director.State, *director.ScoreDirector) {
	rnd := rand.New(rand.NewSource(seed)) // #nosec G404 -- deterministic benchmark generator
	const (
		wX = 80
		wY = 80
		wZ = 160
		n  = 16
	)
	b := director.NewBuilder(
		geometry.Point64{X: 0, Y: 0, Z: 0},
		geometry.Point64{X: wX, Y: wY, Z: wZ},
		16,
	)

	facings := &geometry.Facings{"front": {X: 0, Y: 1, Z: 0}}
	lShape := geometry.NewVoxelShape(makeLShapeVoxels())
	for i := 0; i < n; i++ {
		var shape geometry.Shape
		var sx, sy, sz int
		if i < 12 {
			w := int16(12 + rnd.Intn(9))
			h := int16(12 + rnd.Intn(9))
			d := int16(10 + rnd.Intn(7))
			shape = geometry.Box{W: w, H: h, D: d}
			sx, sy, sz = int(w), int(h), int(d)
		} else {
			shape = lShape
			sx, sy, sz = 12, 12, 10
		}
		var anchor geometry.Point64
		if randomInit {
			anchor = geometry.Point64{
				X: int64(rnd.Intn(wX - sx + 1)),
				Y: int64(rnd.Intn(wY - sy + 1)),
				Z: int64(rnd.Intn(wZ - sz + 1)),
			}
		}
		def := entity.NewEntityDef(false, geometry.RotAxisZ, nil, shape, facings)
		e := entity.NewEntity(def, uint64(i+1), tags.NewMask(), anchor)
		e.State.Placed = randomInit
		b.AddEntities(e)
		b.SetDomain(e.ID, director.PlacementDomain{
			Kind: director.DomainBox,
			Min:  geometry.Point64{X: 0, Y: 0, Z: 0},
			Max:  geometry.Point64{X: wX - 1, Y: wY - 1, Z: wZ - 1},
			Step: geometry.Point64{X: 1, Y: 1, Z: 1},
		})
	}

	b.AddHardRule(&rules.NoCollisionRule{Target: rules.Selector{MatchAny: true}, Obstacle: rules.Selector{MatchAny: true}})
	b.AddHardRule(&rules.SeparationRule{
		Target:      rules.Selector{MatchAny: true},
		Obstacle:    rules.Selector{MatchAny: true},
		MinDistance: 2,
	})
	b.AddHardRule(&rules.ContainmentRule{
		Target: rules.Selector{MatchAny: true},
		Min:    geometry.Point64{X: 0, Y: 0, Z: 0},
		Max:    geometry.Point64{X: wX, Y: wY, Z: wZ},
	})
	b.AddHardRule(&rules.OrientationRule{
		Target:       rules.Selector{MatchAny: true},
		Marker:       "front",
		TargetVector: geometry.Point64{X: 1, Y: 0, Z: 0},
	})
	b.AddHardRule(&rules.UnplacedPenaltyRule{Target: rules.Selector{MatchAny: true}, Penalty: 1000.0})
	b.AddSoftRule(&rules.BoundingBoxRule{Target: rules.Selector{MatchAny: true}, Axes: rules.BBoxAxisZ}, 1.0)
	b.AddSoftRule(&rules.AlignmentRule{Target: rules.Selector{MatchAny: true}, Axis: 0, Radius: 40}, 0.2)

	state, err := b.Build()
	if err != nil {
		panic(err)
	}
	return state, director.NewScoreDirector(state)
}

func runOrientedZStackAblation(t *testing.T) {
	t.Helper()
	budget := 150 * time.Millisecond
	order := []string{"Constructive", "LS-Random", "Warm+LS", "Warm+LS+LNS"}
	results := make(map[string][]seedMetrics, len(order))

	for sIdx := 0; sIdx < ablationSeeds; sIdx++ {
		seed := int64(7000 + sIdx*41)
		for _, cfgName := range order {
			randomInit := cfgName == "LS-Random"
			state, sd := buildOrientedZStackScene(seed, randomInit)

			var res LocalSearchResult
			var score director.Score
			var ttff float64

			switch cfgName {
			case "Constructive":
				t0 := time.Now()
				score = NewExtremePointsPlacer(ExtremePointsConfig{Seed: seed, AllowInfeasible: false}).Place(sd)
				if score.IsFeasible() && allEntitiesPlaced(state) {
					ttff = float64(time.Since(t0).Microseconds()) / 1000.0
				}
			case "LS-Random":
				lsCfg := DefaultLocalSearchConfig()
				lsCfg.Seed = seed
				lsCfg.TimeBudget = budget
				lsCfg.MaxIterations = 0
				lsCfg.Mode = RelaxAdaptive
				lsCfg.EnableLNS = false
				res = NewLocalSearchSolver(sd, lsCfg).Solve()
				score = res.FinalScore
				ttff = float64(res.TimeToFirstFeasible.Microseconds()) / 1000.0
			case "Warm+LS", "Warm+LS+LNS":
				t0 := time.Now()
				cScore := NewExtremePointsPlacer(ExtremePointsConfig{Seed: seed, AllowInfeasible: true}).Place(sd)
				consDur := time.Since(t0)
				rem := budget - consDur
				if rem < time.Millisecond {
					rem = time.Millisecond
				}
				lsCfg := DefaultLocalSearchConfig()
				lsCfg.Seed = seed
				lsCfg.TimeBudget = rem
				lsCfg.MaxIterations = 0
				lsCfg.Mode = RelaxAdaptive
				lsCfg.EnableLNS = cfgName == "Warm+LS+LNS"
				lsCfg.LNSStagnation = 5000
				res = NewLocalSearchSolver(sd, lsCfg).Solve()
				score = res.FinalScore
				if cScore.IsFeasible() {
					ttff = float64(consDur.Microseconds()) / 1000.0
				} else if res.HasFeasible {
					ttff = float64((consDur + res.TimeToFirstFeasible).Microseconds()) / 1000.0
				}
			}

			var minZ, maxZ int64 = math.MaxInt64, math.MinInt64
			for i, e := range state.Entities {
				if !state.IsPlaced(i) {
					continue
				}
				bMin, bMax := e.WorldBounds()
				if bMin.Z < minZ {
					minZ = bMin.Z
				}
				if bMax.Z > maxZ {
					maxZ = bMax.Z
				}
			}
			zSpan := float64(maxZ - minZ)
			results[cfgName] = append(results[cfgName], seedMetrics{
				feasible:    score.IsFeasible() && allEntitiesPlaced(state),
				hard:        score.HardFloat(),
				ttffMs:      ttff,
				primary:     zSpan,
				soft:        score.SoftFloat(),
				movesPerSec: res.MovesPerSec,
			})
		}
	}
	logAblationTable(t, "Domain 5: Oriented Z-Stack (16 entities, VoxelShapes, Sep+Align+Orient, 150ms)", "ZSpan↓", order, results)
	requireFeas(t, "Domain 5", results, "LS-Random", 100.0)
	requireFeas(t, "Domain 5", results, "Warm+LS", 100.0)
	requireFeas(t, "Domain 5", results, "Warm+LS+LNS", 100.0)
}

func TestSolverAblation(t *testing.T) {
	runKnapsackAblation(t, "Domain 1A-RotNone: 3D Knapsack (587x233x220, 125% vol, 150ms)", geometry.RotNone)
	runKnapsackAblation(t, "Domain 1A-RotAll24: 3D Knapsack (587x233x220, 125% vol, 150ms)", geometry.RotAll24)
	runStripAblation(t)
	runMultiBinAblation(t)
	runSlotAblation(t, "Domain 2A: Small Graph Slotting (N=8, 10 slots, 14 edges, 50ms)", 8, 2, 5, 14, 0, 50*time.Millisecond, true)
	runSlotAblation(t, "Domain 2B: Large Graph Slotting (N=200, 1000 slots, 600 edges, 200ms)", 200, 20, 50, 600, 350.0, 200*time.Millisecond, false)
	runObstacleLayoutAblation(t)
	runMixedHybridAblation(t)
	runOrientedZStackAblation(t)
}
