package solver

import (
	"math"
	"math/rand"
	"time"

	"github.com/arrangio/core/director"
	"github.com/arrangio/core/geometry"
)

const (
	defaultSeed          int64 = 1
	defaultMaxIterations int   = 100_000
	defaultUnplaceWeight int   = 5

	// Late Acceptance Hill Climbing history length
	lahcHistoryLen = 400

	// strategic oscillation bounds relative to scene scale `S0 = scaleSoft / scaleHard`
	oscFactor      = 2.0
	minTildeLambda = 1e-4
	maxTildeLambda = 1e4

	// lexicographic polishing phase at the end of the search budget
	polishFraction = 0.15

	// default LNS settings
	defaultLNSStagnation = 8000
	defaultLNSMinFrac    = 0.05
	defaultLNSMaxFrac    = 0.15
)

// `RelaxationMode` controls how `LocalSearchSolver` handles infeasible moves
type RelaxationMode uint8

const (
	RelaxStrict   RelaxationMode = iota // reject infeasible moves from feasible states
	RelaxFixed                          // fixed penalty multiplier `Lambda`
	RelaxAdaptive                       // adaptive strategic oscillation for `lambda`
)

// `LocalSearchConfig` configures Late Acceptance Hill Climbing, feasibility relaxation, and optional LNS
type LocalSearchConfig struct {
	Seed                   int64
	TimeBudget             time.Duration
	MaxIterations          int
	Mode                   RelaxationMode
	Lambda                 float64 // fixed penalty in `RelaxFixed`, initial penalty in `RelaxAdaptive` (`0` = auto/default)
	EnablePolishing        bool
	EnableLNS              bool
	LNSStagnation          int
	LNSMinFrac             float64
	LNSMaxFrac             float64
	AllowUnplace           bool
	DisableMultiScaleShift bool
	MoveWeights            MoveWeights
}

// `DefaultLocalSearchConfig` returns sensible defaults from the solver specification
func DefaultLocalSearchConfig() LocalSearchConfig {
	return LocalSearchConfig{
		Seed:            defaultSeed,
		MaxIterations:   defaultMaxIterations,
		Mode:            RelaxAdaptive,
		Lambda:          0,
		EnablePolishing: true,
		EnableLNS:       false,
		LNSStagnation:   defaultLNSStagnation,
		LNSMinFrac:      defaultLNSMinFrac,
		LNSMaxFrac:      defaultLNSMaxFrac,
		AllowUnplace:    false,
		MoveWeights:     DefaultMoveWeights,
	}
}

// `LocalSearchResult` summarizes the solution and telemetry of `LocalSearchSolver.Solve`
type LocalSearchResult struct {
	FinalScore          director.Score
	BestFeasibleScore   director.Score
	HasFeasible         bool
	Iterations          int
	AcceptedMoves       int
	LNSAttempts         int
	LNSAccepted         int
	Duration            time.Duration
	TimeToFirstFeasible time.Duration
	FinalLambda         float64
	MovesPerSec         float64
}

// `activeSet` tracks infeasible entity indices in a sparse set for O(1) add, remove, and pick
type activeSet struct {
	items []int
	pos   []int32
}

func newActiveSet(n int) activeSet {
	pos := make([]int32, n)
	for i := range pos {
		pos[i] = -1
	}
	return activeSet{pos: pos}
}

func (a *activeSet) add(idx int) {
	if idx < 0 || idx >= len(a.pos) || a.pos[idx] >= 0 {
		return
	}
	a.pos[idx] = int32(len(a.items)) // #nosec G115 -- active entity count fits in int32
	a.items = append(a.items, idx)
}

func (a *activeSet) remove(idx int) {
	if idx < 0 || idx >= len(a.pos) {
		return
	}
	p := a.pos[idx]
	if p < 0 {
		return
	}
	lastIdx := len(a.items) - 1
	last := a.items[lastIdx]
	a.items[p] = last
	a.pos[last] = p
	a.items = a.items[:lastIdx]
	a.pos[idx] = -1
}

func (a *activeSet) clear() {
	for _, idx := range a.items {
		a.pos[idx] = -1
	}
	a.items = a.items[:0]
}

func (a *activeSet) pick(rnd *rand.Rand) int {
	return a.items[rnd.Intn(len(a.items))]
}

// `LocalSearchSolver` runs Late Acceptance Hill Climbing with strategic oscillation and optional LNS
type LocalSearchSolver struct {
	sd  *director.ScoreDirector
	cfg LocalSearchConfig
	rnd *rand.Rand
	mg  *MoveGenerator

	history []director.Score
	best    poseCheckpoint
	active  activeSet
	idToIdx map[uint64]int

	lnsCP      poseCheckpoint
	lnsPicked  []bool
	lnsIndices []int
	lnsDists   []int64
}

// `NewLocalSearchSolver` constructs a `LocalSearchSolver` for `sd`
func NewLocalSearchSolver(sd *director.ScoreDirector, cfg LocalSearchConfig) *LocalSearchSolver {
	cfg = normalizeLocalSearchConfig(cfg)
	n := len(sd.State.Entities)
	var wMin, wMax geometry.Point64
	if sd.State.EntityGrid != nil {
		wMin, wMax = sd.State.EntityGrid.WorldBounds()
	}
	mg := NewMoveGenerator(cfg.Seed, wMin, wMax, cfg.MoveWeights)
	if cfg.DisableMultiScaleShift {
		mg.MultiScaleShift = false
	}

	ls := &LocalSearchSolver{
		sd:      sd,
		cfg:     cfg,
		rnd:     rand.New(rand.NewSource(cfg.Seed)), // #nosec G404 -- deterministic PRNG for local search
		mg:      mg,
		history: make([]director.Score, lahcHistoryLen),
		best:    newPoseCheckpoint(n),
		active:  newActiveSet(n),
	}
	if len(sd.State.LocalSpatialRules) > 0 && n > 0 {
		ls.idToIdx = make(map[uint64]int, n)
		for i, e := range sd.State.Entities {
			ls.idToIdx[e.ID] = i
		}
	}
	if cfg.EnableLNS {
		ls.lnsCP = newPoseCheckpoint(n)
		ls.lnsPicked = make([]bool, n)
		ls.lnsIndices = make([]int, 0, 24)
		ls.lnsDists = make([]int64, 0, 24)
	}
	return ls
}

func normalizeLocalSearchConfig(cfg LocalSearchConfig) LocalSearchConfig {
	def := DefaultLocalSearchConfig()
	if cfg.Seed == 0 {
		cfg.Seed = def.Seed
	}
	if cfg.TimeBudget < 0 {
		cfg.TimeBudget = 0
	}
	if cfg.TimeBudget == 0 && cfg.MaxIterations <= 0 {
		cfg.MaxIterations = def.MaxIterations
	}
	if cfg.Lambda < 0 || math.IsNaN(cfg.Lambda) || math.IsInf(cfg.Lambda, 0) {
		cfg.Lambda = 0
	}
	if cfg.LNSStagnation <= 0 {
		cfg.LNSStagnation = def.LNSStagnation
	}
	if cfg.LNSMinFrac <= 0 {
		cfg.LNSMinFrac = def.LNSMinFrac
	}
	if cfg.LNSMaxFrac < cfg.LNSMinFrac {
		cfg.LNSMaxFrac = max(cfg.LNSMinFrac, def.LNSMaxFrac)
	}
	w := cfg.MoveWeights
	if w.ShiftWeight+w.TeleportWeight+w.RotateWeight+w.SwapWeight+w.UnplaceWeight <= 0 {
		cfg.MoveWeights = def.MoveWeights
	}
	if cfg.AllowUnplace && cfg.MoveWeights.UnplaceWeight <= 0 {
		cfg.MoveWeights.UnplaceWeight = defaultUnplaceWeight
	}
	return cfg
}

// `Solve` runs the local search loop and restores the best state found
func (ls *LocalSearchSolver) Solve() LocalSearchResult {
	s := ls.sd.State
	n := len(s.Entities)
	start := time.Now()

	currentScore := ls.sd.CalculateTotalScore()
	bestScore := currentScore
	hasFeasible := currentScore.IsFeasible()
	var bestFeasibleScore director.Score
	var timeToFirstFeasible time.Duration
	if hasFeasible {
		bestFeasibleScore = currentScore
	}
	if n == 0 {
		return LocalSearchResult{
			FinalScore:        currentScore,
			BestFeasibleScore: bestFeasibleScore,
			HasFeasible:       hasFeasible,
			Duration:          time.Since(start),
			FinalLambda:       ls.initialLambda(),
		}
	}

	ls.best.commit()
	ls.active.clear()
	if !hasFeasible {
		ls.rebuildActive()
	}

	histLen := len(ls.history)
	if ls.cfg.MaxIterations > 0 && ls.cfg.MaxIterations/8 < histLen {
		histLen = max(1, ls.cfg.MaxIterations/8)
	}
	for i := 0; i < histLen; i++ {
		ls.history[i] = currentScore
	}
	scaleSoft := 0.0
	scaleHard := 0.0
	hasSceneScale := false
	tildeLambda := 1.0
	lambda := ls.initialLambda()
	infeasSteps := 0
	feasStagSteps := 0
	infeasStride := max(1, n)
	relaxStride := max(histLen, n)

	itersSinceBest := 0
	acceptedMoves := 0
	lnsAttempts := 0
	lnsAccepted := 0

	var elapsed time.Duration
	progress := 0.0
	iters := 0
	polished := false
	baseLNSStag := ls.cfg.LNSStagnation
	maxLNSStag := ls.cfg.LNSStagnation * 4
	lnsFails := 0
	effectiveLNSStag := baseLNSStag
	searchStart := time.Now()

	recordBest := func(score director.Score) bool {
		if !score.BetterThan(bestScore) {
			return false
		}
		bestScore = score
		ls.best.commit()
		if score.IsFeasible() {
			if !hasFeasible {
				timeToFirstFeasible = time.Since(start)
				hasFeasible = true
				for i := 0; i < histLen; i++ {
					ls.history[i] = score
				}
			}
			feasStagSteps = 0
		}
		return true
	}

	for ls.cfg.MaxIterations <= 0 || iters < ls.cfg.MaxIterations {
		if ls.cfg.TimeBudget > 0 && (iters&1023) == 0 {
			elapsed = time.Since(searchStart)
			if elapsed >= ls.cfg.TimeBudget {
				break
			}
		}
		var timeProg, iterProg float64
		if ls.cfg.TimeBudget > 0 {
			timeProg = float64(elapsed) / float64(ls.cfg.TimeBudget)
		}
		if ls.cfg.MaxIterations > 0 {
			iterProg = float64(iters) / float64(ls.cfg.MaxIterations)
		}
		progress = max(timeProg, iterProg)
		if progress > 1.0 {
			progress = 1.0
		}

		v := iters % histLen
		late := ls.history[v]
		polishing := ls.cfg.EnablePolishing && ls.cfg.Mode != RelaxStrict && progress >= 1.0-polishFraction
		if polishing && !polished {
			polished = true
			if bestScore.BetterThan(currentScore) {
				ls.best.restore(ls.sd)
				currentScore = bestScore
				if currentScore.IsFeasible() {
					ls.active.clear()
				} else {
					ls.rebuildActive()
				}
			}
		}

		if ls.cfg.EnableLNS && !polishing && itersSinceBest >= effectiveLNSStag && n >= 2 {
			lnsAttempts++
			lnsImprovedBest := false
			afterScore, accepted := ls.runLNS(currentScore, late, lambda, lnsFails)
			if accepted {
				currentScore = afterScore
				acceptedMoves++
				lnsAccepted++
				if currentScore.IsFeasible() {
					ls.active.clear()
				} else {
					ls.rebuildActive()
				}
				lnsImprovedBest = recordBest(currentScore)
			}
			if lnsImprovedBest {
				lnsFails = 0
				effectiveLNSStag = baseLNSStag
			} else {
				lnsFails++
				effectiveLNSStag = min(maxLNSStag, effectiveLNSStag+max(1, baseLNSStag/2))
			}
			itersSinceBest = 0
		}

		iters++
		itersSinceBest++

		if m, ok := ls.nextMove(currentScore.IsFeasible()); ok {
			delta := ls.sd.ApplyMove(m)
			updateFrugalMedian(&scaleSoft, math.Abs(delta.SoftFloat()))
			updateFrugalMedian(&scaleHard, math.Abs(delta.HardFloat()))
			switch ls.cfg.Mode {
			case RelaxFixed:
				if ls.cfg.Lambda > 0 {
					lambda = ls.cfg.Lambda
				} else if scaleSoft > 0 && scaleHard > 0 {
					lambda = scaleSoft / scaleHard
				} else {
					lambda = 1.0
				}
			case RelaxAdaptive:
				if scaleSoft > 0 && scaleHard > 0 {
					sceneScale := scaleSoft / scaleHard
					if !hasSceneScale {
						hasSceneScale = true
						if ls.cfg.Lambda > 0 {
							tildeLambda = clampFloat(ls.cfg.Lambda/sceneScale, minTildeLambda, maxTildeLambda)
						}
					}
					lambda = sceneScale * tildeLambda
				} else if ls.cfg.Lambda > 0 {
					lambda = ls.cfg.Lambda * tildeLambda
				} else {
					lambda = tildeLambda
				}
			}

			nextScore := currentScore.Add(delta)
			if ls.acceptMove(currentScore, nextScore, delta, late, lambda, polishing) {
				ls.best.recordMove(m)
				currentScore = nextScore
				acceptedMoves++
				ls.updateActive(currentScore, m)
				if recordBest(currentScore) {
					itersSinceBest = 0
				}
			} else {
				ls.sd.RevertMove(m)
			}
		}

		// non-increasing LAHC history update
		if ls.cfg.Mode == RelaxStrict || polishing {
			if currentScore.BetterThan(ls.history[v]) {
				ls.history[v] = currentScore
			}
		} else if currentScore.IsFeasible() {
			if !ls.history[v].IsFeasible() || currentScore.Soft < ls.history[v].Soft {
				ls.history[v] = currentScore
			}
		} else if !ls.history[v].IsFeasible() && scoreEnergy(currentScore, lambda) < scoreEnergy(ls.history[v], lambda) {
			ls.history[v] = currentScore
		}

		if ls.cfg.Mode == RelaxAdaptive && !polishing {
			if !currentScore.IsFeasible() {
				infeasSteps++
				feasStagSteps = 0
				if infeasSteps >= infeasStride {
					tildeLambda = min(tildeLambda*oscFactor, maxTildeLambda)
					infeasSteps = 0
				}
			} else {
				feasStagSteps++
				if feasStagSteps >= relaxStride {
					tildeLambda = max(tildeLambda/oscFactor, minTildeLambda)
					feasStagSteps = 0
					infeasSteps = 0
				}
			}
		}
	}

	ls.best.restore(ls.sd)
	finalScore := bestScore
	if hasFeasible {
		bestFeasibleScore = bestScore
	}

	searchDur := time.Since(searchStart)
	dur := time.Since(start)
	movesPerSec := 0.0
	if searchDur > 0 {
		movesPerSec = float64(iters) / searchDur.Seconds()
	}

	return LocalSearchResult{
		FinalScore:          finalScore,
		BestFeasibleScore:   bestFeasibleScore,
		HasFeasible:         hasFeasible,
		Iterations:          iters,
		AcceptedMoves:       acceptedMoves,
		LNSAttempts:         lnsAttempts,
		LNSAccepted:         lnsAccepted,
		Duration:            dur,
		TimeToFirstFeasible: timeToFirstFeasible,
		FinalLambda:         lambda,
		MovesPerSec:         movesPerSec,
	}
}

func (ls *LocalSearchSolver) nextMove(feasible bool) (director.MoveOp, bool) {
	s := ls.sd.State
	var idxA int
	if !feasible && len(ls.active.items) > 0 && ls.rnd.Intn(2) == 0 {
		idxA = ls.active.pick(ls.rnd)
	} else {
		idxA = ls.rnd.Intn(len(s.Entities))
	}
	return ls.mg.NextForEntity(s, idxA)
}

func (ls *LocalSearchSolver) rebuildActive() {
	s := ls.sd.State
	ls.active.clear()
	for i := 0; i < len(s.Entities); i++ {
		if !s.IsPlaced(i) || ls.entityHardViolation(i) > 0 {
			ls.active.add(i)
		}
	}
}

func (ls *LocalSearchSolver) syncActiveEntity(idx int) {
	if !ls.sd.State.IsPlaced(idx) || ls.entityHardViolation(idx) > 0 {
		ls.active.add(idx)
	} else {
		ls.active.remove(idx)
	}
}

func (ls *LocalSearchSolver) updateActive(cur director.Score, m director.MoveOp) {
	if cur.IsFeasible() {
		ls.active.clear()
		return
	}
	s := ls.sd.State
	n := len(s.Entities)
	for i := uint8(0); i < m.Count; i++ {
		idx := m.Edits[i].Entity
		// `LastAffected` already includes moved entities when `LocalSpatialRules` is non-empty
		if len(s.LocalSpatialRules) == 0 {
			ls.syncActiveEntity(idx)
		}
		if s.Relational != nil {
			for _, tid := range s.Relational.CSR.TermsOf(idx) {
				t := s.Relational.Terms[tid]
				if !t.IsHard {
					continue
				}
				other := int(t.A)
				if other == idx {
					other = int(t.B)
				}
				if other >= 0 && other < n && other != idx {
					ls.syncActiveEntity(other)
				}
			}
		}
	}
	if len(s.LocalSpatialRules) > 0 {
		for _, e := range ls.sd.LastAffected() {
			if idx, ok := ls.idToIdx[e.ID]; ok {
				ls.syncActiveEntity(idx)
			}
		}
	}
}

func (ls *LocalSearchSolver) initialLambda() float64 {
	if ls.cfg.Lambda > 0 {
		return ls.cfg.Lambda
	}
	return 1.0
}

func updateFrugalMedian(med *float64, x float64) {
	if x <= 0 {
		return
	}
	if *med <= 0 {
		*med = x
		return
	}
	if x == *med {
		return
	}
	const step = 1.05
	if x > *med {
		*med *= step
	} else {
		*med /= step
	}
}

func scoreEnergy(s director.Score, lambda float64) float64 {
	return s.SoftFloat() + lambda*s.HardFloat()
}

func clampFloat(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func (ls *LocalSearchSolver) acceptMove(cur, next, delta, late director.Score, lambda float64, polishing bool) bool {
	if polishing {
		if cur.IsFeasible() && !next.IsFeasible() {
			return false
		}
		if !cur.IsFeasible() {
			if next.Hard < cur.Hard {
				return true
			}
			if next.Hard > cur.Hard {
				return false
			}
		}
		return next.Soft <= cur.Soft
	}
	if ls.cfg.Mode == RelaxStrict {
		if cur.IsFeasible() && !next.IsFeasible() {
			return false
		}
		if !cur.IsFeasible() {
			if next.Hard < cur.Hard {
				return true
			}
			if next.Hard > cur.Hard {
				return false
			}
		}
		return next.Soft <= cur.Soft || (late.Hard == next.Hard && next.Soft <= late.Soft)
	}

	dE := delta.SoftFloat() + lambda*delta.HardFloat()
	if dE <= 0 {
		return true
	}
	// never use stale LAHC history to worsen `Hard` or compare against a more-infeasible `late` entry
	if next.Hard > cur.Hard || late.Hard > cur.Hard {
		return false
	}
	return scoreEnergy(next, lambda) <= scoreEnergy(late, lambda)
}

func (ls *LocalSearchSolver) entityHardViolation(idx int) float64 {
	s := ls.sd.State
	if !s.IsPlaced(idx) {
		return 0
	}
	e := s.Entities[idx]
	sum := 0.0
	for _, br := range s.BoundRules {
		if !br.IsHard {
			continue
		}
		if v := br.Rule.Evaluate(e, s.RuleCtx); v > 0 {
			sum += v * br.Weight()
		}
	}
	// global `Aggregates` do not expose per-entity attribution
	if s.Relational != nil {
		sum += s.Relational.EvalEntity(idx, s.AllEntities).HardFloat()
	}
	return sum
}
