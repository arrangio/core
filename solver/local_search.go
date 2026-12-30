package solver

import (
	"math"
	"math/rand"
	"slices"
	"time"

	"github.com/arrangio/core/director"
	"github.com/arrangio/core/geometry"
)

const (
	defaultSeed          int64   = 1
	defaultMaxIterations int     = 100_000
	defaultLambda        float64 = 1.0
	defaultFixedLambda   float64 = 10.0
	defaultUnplaceWeight int     = 5

	// two-quantile Boltzmann temperature calibration from trial moves
	calibSamples          = 64
	calibStartAcceptProb  = 0.50
	calibEndAcceptProb    = 0.005
	calibMaxEndTempRatio  = 0.01
	calibDefaultStartTemp = 10.0
	calibDefaultEndTemp   = 0.1
	calibMinTemp          = 1e-6

	// windowed adaptive relaxation controller (Robbins-Monro)
	adaptiveWindowSize    = 128
	targetInfeasibleRatio = 0.06
	adaptiveEta0          = 0.5
	adaptiveDecayExp      = 0.6
	minLambda             = 0.1
	maxLambda             = 1e5

	// exact-penalty polishing phase at the end of the search budget
	polishFraction    = 0.15
	polishLambdaMin   = 1e4
	polishLambdaScale = 100.0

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
	RelaxAdaptive                       // windowed adaptive controller for `lambda`
)

// `LocalSearchConfig` configures simulated annealing, feasibility relaxation, and optional LNS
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

// `LocalSearchSolver` runs simulated annealing with windowed relaxation and optional LNS
type LocalSearchSolver struct {
	sd  *director.ScoreDirector
	cfg LocalSearchConfig
	rnd *rand.Rand
	mg  *MoveGenerator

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
		sd:     sd,
		cfg:    cfg,
		rnd:    rand.New(rand.NewSource(cfg.Seed)), // #nosec G404 -- deterministic PRNG for local search
		mg:     mg,
		best:   newPoseCheckpoint(n),
		active: newActiveSet(n),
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
			FinalLambda:       ls.defaultLambda(),
		}
	}

	ls.best.commit()
	ls.active.clear()
	if !hasFeasible {
		ls.rebuildActive()
	}

	tStart, tEnd, lambda, polishLambda := ls.calibrateParams()
	logLambda := math.Log(lambda)
	logMinLambda := math.Log(minLambda)
	logMaxLambda := math.Log(maxLambda)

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
	tempRatio := tEnd / tStart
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
			}
			feasImprovedInWindow = true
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

		temp := tStart * math.Pow(tempRatio, progress)
		polishing := ls.cfg.EnablePolishing && ls.cfg.Mode != RelaxStrict && progress >= 1.0-polishFraction
		if polishing && lambda < polishLambda {
			lambda = polishLambda
			logLambda = math.Log(lambda)
		}

		if ls.cfg.EnableLNS && !polishing && itersSinceBest >= effectiveLNSStag && n >= 2 {
			lnsAttempts++
			lnsImprovedBest := false
			afterScore, accepted := ls.runLNS(currentScore, lambda, temp, lnsFails)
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
			nextScore := currentScore.Add(delta)
			if ls.acceptMove(currentScore, nextScore, delta, lambda, temp, polishing) {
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

		if !currentScore.IsFeasible() {
			infeasibleInWindow++
		}

		if ls.cfg.Mode == RelaxAdaptive && !polishing && iters%adaptiveWindowSize == 0 {
			windowIdx++
			qk := float64(infeasibleInWindow) / float64(adaptiveWindowSize)
			step := adaptiveEta0 / math.Pow(float64(windowIdx), adaptiveDecayExp)
			diff := qk - targetInfeasibleRatio
			// lower `lambda` only when the search is not making feasible progress
			if diff > 0 || !feasImprovedInWindow {
				logLambda = clampFloat(logLambda+step*diff, logMinLambda, logMaxLambda)
				lambda = math.Exp(logLambda)
			}
			infeasibleInWindow = 0
			feasImprovedInWindow = false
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

func (ls *LocalSearchSolver) defaultLambda() float64 {
	switch ls.cfg.Mode {
	case RelaxFixed:
		if ls.cfg.Lambda > 0 {
			return ls.cfg.Lambda
		}
		return defaultFixedLambda
	case RelaxAdaptive:
		if ls.cfg.Lambda > 0 {
			return clampFloat(ls.cfg.Lambda, minLambda, maxLambda)
		}
		return defaultLambda
	default:
		return 1.0
	}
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

// `calibrateParams` estimates starting and ending temperatures using two-quantile Boltzmann probabilities
// and sets `lambda` and `polishLambda` from sampled move deltas
func (ls *LocalSearchSolver) calibrateParams() (tStart, tEnd, lambda, polishLambda float64) {
	var softDeltas [calibSamples]float64
	var hardDeltas [calibSamples]float64
	softCnt := 0
	hardCnt := 0
	for i := 0; i < calibSamples; i++ {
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

	var medSoft, lowSoft, medHard, lowHard float64
	if softCnt > 0 {
		sample := softDeltas[:softCnt]
		slices.Sort(sample)
		medSoft = sample[softCnt/2]
		lowSoft = sample[softCnt/10]
	}
	if hardCnt > 0 {
		sample := hardDeltas[:hardCnt]
		slices.Sort(sample)
		medHard = sample[hardCnt/2]
		lowHard = sample[hardCnt/10]
	}

	lambda = ls.defaultLambda()
	if ls.cfg.Mode == RelaxAdaptive && ls.cfg.Lambda == 0 && medSoft > 0 && medHard > 0 {
		lambda = clampFloat(2.0*medSoft/medHard, defaultLambda, maxLambda)
	}

	polishLambda = polishLambdaMin
	if medSoft > 0 && medHard > 0 {
		polishLambda = clampFloat(polishLambdaScale*medSoft/medHard, polishLambdaMin, maxLambda)
	}

	typDelta := medSoft
	lowDelta := lowSoft
	if typDelta == 0 && medHard > 0 {
		typDelta = lambda * medHard
		lowDelta = lambda * lowHard
	}
	if typDelta > 0 {
		tStart = max(calibMinTemp, -typDelta/math.Log(calibStartAcceptProb))
		tEnd = max(calibMinTemp, -lowDelta/math.Log(calibEndAcceptProb))
		tEnd = min(tEnd, max(calibMinTemp, tStart*calibMaxEndTempRatio))
	} else {
		tStart = calibDefaultStartTemp
		tEnd = calibDefaultEndTemp
	}

	return tStart, tEnd, lambda, polishLambda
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
