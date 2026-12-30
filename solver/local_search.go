package solver

import (
	"math"
	"math/rand"
	"slices"
	"time"

	"github.com/arrangio/core/director"
	"github.com/arrangio/core/geometry"
)

// `RelaxationMode` controls how `LocalSearchSolver` handles infeasible moves
type RelaxationMode uint8

const (
	RelaxStrict   RelaxationMode = iota // reject infeasible moves from feasible states
	RelaxFixed                          // fixed penalty multiplier `FixedLambda`
	RelaxAdaptive                       // windowed adaptive controller for `lambda`
)

// `LocalSearchConfig` configures simulated annealing, feasibility relaxation, and LNS
type LocalSearchConfig struct {
	Seed                  int64
	TimeBudget            time.Duration
	MaxIterations         int
	Mode                  RelaxationMode
	InitialTemp           float64
	FinalTemp             float64
	FixedLambda           float64
	InitialLambda         float64
	WindowSize            int
	TargetInfeasibleRatio float64
	Eta0                  float64
	MinLambda             float64
	MaxLambda             float64
	EnablePolishing       bool
	PolishFraction        float64
	PolishLambda          float64
	EnableLNS             bool
	LNSStagnation         int
	LNSMinFrac            float64
	LNSMaxFrac            float64
	AllowUnplace          bool
	MoveWeights           MoveWeights
}

// `DefaultLocalSearchConfig` returns sensible defaults from the solver specification
func DefaultLocalSearchConfig() LocalSearchConfig {
	return LocalSearchConfig{
		Seed:                  1,
		MaxIterations:         100_000,
		Mode:                  RelaxAdaptive,
		InitialTemp:           10.0,
		FinalTemp:             0.01,
		FixedLambda:           10.0,
		InitialLambda:         1.0,
		WindowSize:            128,
		TargetInfeasibleRatio: 0.06,
		Eta0:                  0.5,
		MinLambda:             0.1,
		MaxLambda:             1e5,
		EnablePolishing:       true,
		PolishFraction:        0.15,
		PolishLambda:          1e4,
		EnableLNS:             false,
		LNSStagnation:         8000,
		LNSMinFrac:            0.05,
		LNSMaxFrac:            0.15,
		AllowUnplace:          false,
		MoveWeights:           DefaultMoveWeights,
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

// `LocalSearchSolver` runs simulated annealing with windowed relaxation and optional LNS
type LocalSearchSolver struct {
	sd  *director.ScoreDirector
	cfg LocalSearchConfig
	rnd *rand.Rand
	mg  *MoveGenerator

	bestOverall poseCheckpoint
	bestFeas    poseCheckpoint
	lnsCP       poseCheckpoint
	active      activeSet

	lnsPicked  []bool
	lnsIndices []int
	lnsDists   []int64
}

const defaultUnplaceWeight = 5

// `NewLocalSearchSolver` constructs a `LocalSearchSolver` for `sd`
func NewLocalSearchSolver(sd *director.ScoreDirector, cfg LocalSearchConfig) *LocalSearchSolver {
	cfg = normalizeLocalSearchConfig(cfg)
	n := len(sd.State.Entities)
	var wMin, wMax geometry.Point64
	if sd.State.EntityGrid != nil {
		wMin, wMax = sd.State.EntityGrid.WorldBounds()
	}
	mg := NewMoveGenerator(cfg.Seed, wMin, wMax, cfg.MoveWeights)
	mg.MultiScaleShift = true

	return &LocalSearchSolver{
		sd:          sd,
		cfg:         cfg,
		rnd:         rand.New(rand.NewSource(cfg.Seed)), // #nosec G404 -- deterministic PRNG for local search
		mg:          mg,
		bestOverall: newPoseCheckpoint(n),
		bestFeas:    newPoseCheckpoint(n),
		lnsCP:       newPoseCheckpoint(n),
		active:      newActiveSet(n),
		lnsPicked:   make([]bool, n),
		lnsIndices:  make([]int, 0, 24),
		lnsDists:    make([]int64, 0, 24),
	}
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
	if cfg.InitialTemp <= 0 {
		cfg.InitialTemp = def.InitialTemp
	}
	if cfg.FinalTemp <= 0 {
		cfg.FinalTemp = def.FinalTemp
	}
	if cfg.FinalTemp > cfg.InitialTemp {
		cfg.FinalTemp = cfg.InitialTemp
	}
	if cfg.FixedLambda <= 0 {
		cfg.FixedLambda = def.FixedLambda
	}
	if cfg.InitialLambda <= 0 {
		cfg.InitialLambda = def.InitialLambda
	}
	if cfg.WindowSize <= 0 {
		cfg.WindowSize = def.WindowSize
	}
	if cfg.TargetInfeasibleRatio <= 0 || cfg.TargetInfeasibleRatio >= 1 {
		cfg.TargetInfeasibleRatio = def.TargetInfeasibleRatio
	}
	if cfg.Eta0 <= 0 {
		cfg.Eta0 = def.Eta0
	}
	if cfg.MinLambda <= 0 {
		cfg.MinLambda = def.MinLambda
	}
	if cfg.MaxLambda < cfg.MinLambda {
		cfg.MaxLambda = def.MaxLambda
	}
	if cfg.PolishFraction <= 0 || cfg.PolishFraction >= 1 {
		cfg.PolishFraction = def.PolishFraction
	}
	if cfg.PolishLambda <= 0 {
		cfg.PolishLambda = def.PolishLambda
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

// `Solve` runs the local search loop and restores the best feasible or overall state found
func (ls *LocalSearchSolver) Solve() LocalSearchResult {
	s := ls.sd.State
	n := len(s.Entities)
	start := time.Now()

	currentScore := ls.sd.CalculateTotalScore()
	bestOverallScore := currentScore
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

	ls.bestOverall.commit()
	if hasFeasible {
		ls.bestFeas.commit()
	} else {
		ls.rebuildActive()
	}

	lambda := ls.initialLambda()
	logLambda := math.Log(lambda)
	logMinLambda := math.Log(ls.cfg.MinLambda)
	logMaxLambda := math.Log(ls.cfg.MaxLambda)

	infeasibleInWindow := 0
	feasImprovedInWindow := false
	windowIdx := 0
	itersSinceBest := 0
	acceptedMoves := 0
	lnsAttempts := 0
	lnsAccepted := 0

	var elapsed time.Duration
	progress := 0.0
	iters := 0
	tStart := ls.cfg.InitialTemp
	tEnd := ls.cfg.FinalTemp
	if n > 0 {
		var initLambda float64
		tStart, tEnd, initLambda = ls.calibrateParams()
		if ls.cfg.Mode == RelaxAdaptive {
			lambda = initLambda
			logLambda = math.Log(lambda)
		}
	}
	tempRatio := tEnd / tStart
	baseLNSStag := ls.cfg.LNSStagnation
	maxLNSStag := ls.cfg.LNSStagnation * 4
	lnsFails := 0
	effectiveLNSStag := baseLNSStag
	searchStart := time.Now()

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

		temp := tStart * math.Pow(tempRatio, progress)
		polishing := ls.cfg.EnablePolishing && ls.cfg.Mode != RelaxStrict && progress >= 1.0-ls.cfg.PolishFraction
		if polishing && lambda < ls.cfg.PolishLambda {
			lambda = ls.cfg.PolishLambda
			logLambda = math.Log(lambda)
		}

		if ls.cfg.EnableLNS && itersSinceBest >= effectiveLNSStag && progress < 0.95 && n >= 2 {
			lnsAttempts++
			lnsImprovedBest := false
			afterScore, accepted := ls.runLNS(currentScore, lambda, temp, polishing, lnsFails)
			if accepted {
				currentScore = afterScore
				acceptedMoves++
				lnsAccepted++
				if currentScore.IsFeasible() {
					ls.active.clear()
				} else {
					ls.rebuildActive()
				}
				if currentScore.BetterThan(bestOverallScore) {
					bestOverallScore = currentScore
					ls.bestOverall.commit()
					if !hasFeasible {
						lnsImprovedBest = true
					}
				}
				if currentScore.IsFeasible() && (!hasFeasible || currentScore.BetterThan(bestFeasibleScore)) {
					if !hasFeasible {
						timeToFirstFeasible = time.Since(start)
					}
					hasFeasible = true
					bestFeasibleScore = currentScore
					ls.bestFeas.commit()
					lnsImprovedBest = true
					feasImprovedInWindow = true
				}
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
			nextScore := currentScore.Add(delta)
			if ls.acceptMove(currentScore, nextScore, delta, lambda, temp, polishing) {
				ls.bestOverall.recordMove(m)
				ls.bestFeas.recordMove(m)
				currentScore = nextScore
				acceptedMoves++
				ls.updateActive(currentScore, delta, m)
				if currentScore.BetterThan(bestOverallScore) {
					bestOverallScore = currentScore
					ls.bestOverall.commit()
					itersSinceBest = 0
				}
				if currentScore.IsFeasible() && (!hasFeasible || currentScore.BetterThan(bestFeasibleScore)) {
					if !hasFeasible {
						timeToFirstFeasible = time.Since(start)
					}
					hasFeasible = true
					bestFeasibleScore = currentScore
					ls.bestFeas.commit()
					itersSinceBest = 0
					feasImprovedInWindow = true
				}
			} else {
				ls.sd.RevertMove(m)
			}
		}

		if !currentScore.IsFeasible() {
			infeasibleInWindow++
		}

		if ls.cfg.Mode == RelaxAdaptive && !polishing && iters%ls.cfg.WindowSize == 0 {
			windowIdx++
			qk := float64(infeasibleInWindow) / float64(ls.cfg.WindowSize)
			step := ls.cfg.Eta0 / math.Pow(float64(windowIdx), 0.6)
			diff := qk - ls.cfg.TargetInfeasibleRatio
			// lower `lambda` only when the search is not making feasible progress
			if diff > 0 || !feasImprovedInWindow {
				logLambda += step * diff
				if logLambda < logMinLambda {
					logLambda = logMinLambda
				} else if logLambda > logMaxLambda {
					logLambda = logMaxLambda
				}
				lambda = math.Exp(logLambda)
			}
			infeasibleInWindow = 0
			feasImprovedInWindow = false
		}
	}

	finalScore := bestOverallScore
	if hasFeasible {
		ls.bestFeas.restore(ls.sd)
		finalScore = bestFeasibleScore
	} else {
		ls.bestOverall.restore(ls.sd)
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
	n := len(s.Entities)
	if n == 0 {
		return director.MoveOp{}, false
	}
	var idxA int
	if !feasible && len(ls.active.items) > 0 && ls.rnd.Intn(2) == 0 {
		idxA = ls.active.pick(ls.rnd)
	} else {
		idxA = ls.rnd.Intn(n)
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

func (ls *LocalSearchSolver) updateActive(cur, _ director.Score, m director.MoveOp) {
	if cur.IsFeasible() {
		ls.active.clear()
		return
	}
	s := ls.sd.State
	for i := uint8(0); i < m.Count; i++ {
		idx := m.Edits[i].Entity
		if !s.IsPlaced(idx) || ls.entityHardViolation(idx) > 0 {
			ls.active.add(idx)
		} else {
			ls.active.remove(idx)
		}
	}
}

func (ls *LocalSearchSolver) initialLambda() float64 {
	switch ls.cfg.Mode {
	case RelaxFixed:
		return ls.cfg.FixedLambda
	case RelaxAdaptive:
		return ls.cfg.InitialLambda
	default:
		return 1.0
	}
}

func (ls *LocalSearchSolver) acceptMove(cur, next, delta director.Score, lambda, temp float64, polishing bool) bool {
	if polishing && cur.IsFeasible() && !next.IsFeasible() {
		return false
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
		dSoft := delta.SoftFloat()
		if dSoft <= 0 {
			return true
		}
		return temp > 0 && ls.rnd.Float64() < math.Exp(-dSoft/temp)
	}

	dE := delta.SoftFloat() + lambda*delta.HardFloat()
	if dE <= 0 {
		return true
	}
	return temp > 0 && ls.rnd.Float64() < math.Exp(-dE/temp)
}

func (ls *LocalSearchSolver) calibrateParams() (float64, float64, float64) {
	tStart := ls.cfg.InitialTemp
	tEnd := ls.cfg.FinalTemp
	initLambda := ls.cfg.InitialLambda
	var softDeltas [64]float64
	var hardDeltas [64]float64
	softCnt := 0
	hardCnt := 0
	for i := 0; i < 64; i++ {
		m, ok := ls.mg.NextRandom(ls.sd.State)
		if !ok {
			continue
		}
		d := ls.sd.ApplyMove(m)
		ls.sd.RevertMove(m)
		if absSoft := math.Abs(d.SoftFloat()); absSoft > 0 {
			softDeltas[softCnt] = absSoft
			softCnt++
		}
		if absHard := math.Abs(d.HardFloat()); absHard > 0 {
			hardDeltas[hardCnt] = absHard
			hardCnt++
		}
	}
	var medSoft, medHard float64
	if softCnt > 0 {
		sample := softDeltas[:softCnt]
		slices.Sort(sample)
		medSoft = sample[softCnt/2]
		tStart = max(1e-3, medSoft*1.5)
		tEnd = min(tStart, max(1e-6, tStart*1e-3))
	}
	if hardCnt > 0 {
		sample := hardDeltas[:hardCnt]
		slices.Sort(sample)
		medHard = sample[hardCnt/2]
	}
	if ls.cfg.Mode == RelaxAdaptive && medSoft > 0 && medHard > 0 {
		scaled := 2.0 * medSoft / medHard
		if scaled < ls.cfg.MinLambda {
			scaled = ls.cfg.MinLambda
		} else if scaled > ls.cfg.MaxLambda {
			scaled = ls.cfg.MaxLambda
		}
		if scaled > initLambda {
			initLambda = scaled
		}
	}
	return tStart, tEnd, initLambda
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
