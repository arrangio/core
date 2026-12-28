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

// `poseCheckpoint` records only entities modified since the last `commit` for O(k) rollback
type poseCheckpoint struct {
	saved []director.Pose
	mark  []uint32
	dirty []int
	epoch uint32
	valid bool
}

func newPoseCheckpoint(n int) poseCheckpoint {
	return poseCheckpoint{
		saved: make([]director.Pose, n),
		mark:  make([]uint32, n),
	}
}

func (cp *poseCheckpoint) commit() {
	cp.valid = true
	cp.epoch++
	if cp.epoch == 0 {
		clear(cp.mark)
		cp.epoch = 1
	}
	cp.dirty = cp.dirty[:0]
}

func (cp *poseCheckpoint) recordBefore(idx int, before director.Pose) {
	if !cp.valid || idx < 0 || idx >= len(cp.mark) || cp.mark[idx] == cp.epoch {
		return
	}
	cp.mark[idx] = cp.epoch
	cp.saved[idx] = before
	cp.dirty = append(cp.dirty, idx)
}

func (cp *poseCheckpoint) recordMove(m director.MoveOp) {
	for i := uint8(0); i < m.Count; i++ {
		ed := m.Edits[i]
		cp.recordBefore(ed.Entity, ed.Before)
	}
}

func (cp *poseCheckpoint) restore(sd *director.ScoreDirector) {
	if !cp.valid {
		return
	}
	s := sd.State
	// unplace changed entities first so slot swaps never collide on occupied slots
	for _, idx := range cp.dirty {
		if s.IsPlaced(idx) && s.PoseOf(idx) != cp.saved[idx] {
			sd.ApplyMove(director.UnplaceOp(s, idx))
		}
	}
	for _, idx := range cp.dirty {
		if cp.saved[idx].Placed && s.PoseOf(idx) != cp.saved[idx] {
			sd.ApplyMove(director.PlaceOp(s, idx, cp.saved[idx]))
		}
	}
	cp.dirty = cp.dirty[:0]
	// advance `epoch` so future `recordBefore` calls without `commit` are not dropped
	cp.epoch++
	if cp.epoch == 0 {
		clear(cp.mark)
		cp.epoch = 1
	}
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

func (ls *LocalSearchSolver) runLNS(beforeScore director.Score, lambda, temp float64, polishing bool, lnsFails int) (director.Score, bool) {
	s := ls.sd.State
	n := len(s.Entities)

	seedIdx := ls.pickLNSSeed()
	if seedIdx < 0 {
		return beforeScore, false
	}

	seedSlotKind := seedIdx < len(s.Domains) && s.Domains[seedIdx].Kind == director.DomainSlots

	var k int
	stage := lnsFails % 3
	if seedSlotKind {
		frac := ls.cfg.LNSMinFrac + ls.rnd.Float64()*(ls.cfg.LNSMaxFrac-ls.cfg.LNSMinFrac)
		k = max(2, min(int(float64(n)*frac), min(n, 16)))
	} else {
		// escalate destroy size cyclically after consecutive non-improving LNS attempts
		switch stage {
		case 0:
			frac := 0.20 + ls.rnd.Float64()*0.20
			k = max(3, min(int(float64(n)*frac), min(n, 24)))
		case 1:
			frac := 0.40 + ls.rnd.Float64()*0.25
			k = max(3, min(int(float64(n)*frac), min(n, 40)))
		default:
			if !ls.cfg.AllowUnplace && n <= 48 {
				k = n
			} else if ls.cfg.AllowUnplace {
				frac := 0.50 + ls.rnd.Float64()*0.30
				k = max(3, min(int(float64(n)*frac), min(n, 48)))
			} else {
				frac := 0.35 + ls.rnd.Float64()*0.25
				k = max(3, min(int(float64(n)*frac), min(n, 36)))
			}
		}
	}

	seedAnchor := s.Entities[seedIdx].State.Anchor

	clear(ls.lnsPicked)
	ls.lnsIndices = ls.lnsIndices[:0]
	ls.lnsDists = ls.lnsDists[:0]
	ls.lnsIndices = append(ls.lnsIndices, seedIdx)
	ls.lnsDists = append(ls.lnsDists, 0)
	ls.lnsPicked[seedIdx] = true

	// select nearest placed entities of matching domain kind
	for i := 0; i < n; i++ {
		if i == seedIdx || !s.IsPlaced(i) {
			continue
		}
		isSlot := i < len(s.Domains) && s.Domains[i].Kind == director.DomainSlots
		if isSlot != seedSlotKind {
			continue
		}
		a := s.Entities[i].State.Anchor
		dx, dy, dz := a.X-seedAnchor.X, a.Y-seedAnchor.Y, a.Z-seedAnchor.Z
		ls.insertNearestCandidate(i, dx*dx+dy*dy+dz*dz, k)
	}

	ls.lnsCP.commit()
	for _, idx := range ls.lnsIndices {
		ls.lnsCP.recordBefore(idx, s.PoseOf(idx))
		if s.IsPlaced(idx) {
			ls.sd.ApplyMove(director.UnplaceOp(s, idx))
		}
	}

	orderNoise := 0.35
	if stage == 2 {
		if ls.cfg.AllowUnplace {
			orderNoise = 0.50
		} else {
			orderNoise = 0.45
		}
	}
	lnsSeed := ls.rnd.Int63()
	if seedSlotKind {
		if ls.cfg.AllowUnplace {
			ls.appendUnplacedSlots(seedSlotKind, k)
			for _, idx := range ls.lnsIndices {
				ls.lnsCP.recordBefore(idx, s.PoseOf(idx))
			}
		}
		NewSlotGreedyPlacer(SlotGreedyConfig{
			Seed:            lnsSeed,
			OrderNoise:      0.25,
			AllowInfeasible: true,
		}).PlaceSubset(ls.sd, ls.lnsIndices)
	} else if ls.cfg.AllowUnplace {
		// place currently unplaced box entities first so they can claim freed space
		unplacedOrder := ls.noisyVolumeOrder(collectUnplacedBoxes(s, ls.lnsPicked), orderNoise)
		ruinedOrder := ls.noisyVolumeOrder(ls.lnsIndices, orderNoise)
		recreateOrder := append(unplacedOrder, ruinedOrder...)
		for _, idx := range recreateOrder {
			ls.lnsCP.recordBefore(idx, s.PoseOf(idx))
		}
		NewExtremePointsPlacer(ExtremePointsConfig{
			Seed:            lnsSeed,
			MaxFrontier:     96,
			AllowInfeasible: false,
		}).PlaceSubsetOrdered(ls.sd, recreateOrder)
	} else {
		recreateOrder := ls.noisyVolumeOrder(ls.lnsIndices, orderNoise)
		NewExtremePointsPlacer(ExtremePointsConfig{
			Seed:            lnsSeed,
			MaxFrontier:     96,
			AllowInfeasible: true,
		}).PlaceSubsetOrdered(ls.sd, recreateOrder)
	}

	afterScore := ls.sd.CalculateTotalScore()
	delta := afterScore.Sub(beforeScore)
	becameFeasible := !beforeScore.IsFeasible() && afterScore.IsFeasible()
	if !becameFeasible && !ls.acceptMove(beforeScore, afterScore, delta, lambda, temp, polishing) {
		ls.lnsCP.restore(ls.sd)
		return beforeScore, false
	}

	// forward pre-LNS poses into best checkpoints before caller commits
	for _, idx := range ls.lnsCP.dirty {
		before := ls.lnsCP.saved[idx]
		ls.bestOverall.recordBefore(idx, before)
		ls.bestFeas.recordBefore(idx, before)
	}
	return afterScore, true
}

func (ls *LocalSearchSolver) appendUnplacedSlots(seedSlotKind bool, k int) {
	s := ls.sd.State
	n := len(s.Entities)
	addedUnplaced := 0
	maxUnplaced := max(1, k/2)
	startIdx := ls.rnd.Intn(n)
	for off := 0; off < n && addedUnplaced < maxUnplaced; off++ {
		i := (startIdx + off) % n
		if ls.lnsPicked[i] || s.IsPlaced(i) {
			continue
		}
		isSlot := i < len(s.Domains) && s.Domains[i].Kind == director.DomainSlots
		if isSlot != seedSlotKind {
			continue
		}
		ls.lnsIndices = append(ls.lnsIndices, i)
		ls.lnsPicked[i] = true
		addedUnplaced++
	}
}

func collectUnplacedBoxes(s *director.State, skip []bool) []int {
	var out []int
	for i := range s.Entities {
		if s.IsPlaced(i) || skip[i] {
			continue
		}
		if i < len(s.Domains) && s.Domains[i].Kind == director.DomainSlots {
			continue
		}
		out = append(out, i)
	}
	return out
}

func (ls *LocalSearchSolver) noisyVolumeOrder(indices []int, noise float64) []int {
	if len(indices) <= 1 {
		return slices.Clone(indices)
	}
	s := ls.sd.State
	scored := make([]scoredIndex, len(indices))
	for i, idx := range indices {
		e := s.Entities[idx]
		bMin, bMax := e.BoundsAt(geometry.Point64{}, e.GetRotation())
		vol := float64(max(1, bMax.X-bMin.X)) * float64(max(1, bMax.Y-bMin.Y)) * float64(max(1, bMax.Z-bMin.Z))
		if noise > 0 {
			vol *= 1.0 + noise*(2*ls.rnd.Float64()-1)
		}
		scored[i] = scoredIndex{idx: idx, key: vol}
	}
	slices.SortStableFunc(scored, func(a, b scoredIndex) int {
		if a.key > b.key {
			return -1
		}
		if a.key < b.key {
			return 1
		}
		return a.idx - b.idx
	})
	out := make([]int, len(scored))
	for i, item := range scored {
		out[i] = item.idx
	}
	return out
}

func (ls *LocalSearchSolver) insertNearestCandidate(idx int, distSq int64, k int) {
	if len(ls.lnsIndices) < k {
		ls.lnsIndices = append(ls.lnsIndices, idx)
		ls.lnsDists = append(ls.lnsDists, distSq)
		ls.lnsPicked[idx] = true
		for pos := len(ls.lnsIndices) - 1; pos > 1; pos-- {
			if ls.lnsDists[pos] < ls.lnsDists[pos-1] {
				ls.lnsDists[pos], ls.lnsDists[pos-1] = ls.lnsDists[pos-1], ls.lnsDists[pos]
				ls.lnsIndices[pos], ls.lnsIndices[pos-1] = ls.lnsIndices[pos-1], ls.lnsIndices[pos]
			} else {
				break
			}
		}
		return
	}
	if distSq >= ls.lnsDists[k-1] {
		return
	}
	ls.lnsPicked[ls.lnsIndices[k-1]] = false
	ls.lnsIndices[k-1] = idx
	ls.lnsDists[k-1] = distSq
	ls.lnsPicked[idx] = true
	for pos := k - 1; pos > 1; pos-- {
		if ls.lnsDists[pos] < ls.lnsDists[pos-1] {
			ls.lnsDists[pos], ls.lnsDists[pos-1] = ls.lnsDists[pos-1], ls.lnsDists[pos]
			ls.lnsIndices[pos], ls.lnsIndices[pos-1] = ls.lnsIndices[pos-1], ls.lnsIndices[pos]
		} else {
			break
		}
	}
}

func (ls *LocalSearchSolver) pickLNSSeed() int {
	s := ls.sd.State
	n := len(s.Entities)
	bestIdx := -1
	bestViol := -1.0
	samples := min(8, n)
	for t := 0; t < samples; t++ {
		idx := ls.rnd.Intn(n)
		if !s.IsPlaced(idx) {
			continue
		}
		if v := ls.entityLocalViolation(idx); v > bestViol {
			bestViol = v
			bestIdx = idx
		}
	}
	if bestIdx >= 0 {
		return bestIdx
	}
	for t := 0; t < n; t++ {
		idx := ls.rnd.Intn(n)
		if s.IsPlaced(idx) {
			return idx
		}
	}
	return -1
}

func (ls *LocalSearchSolver) entityLocalViolation(idx int) float64 {
	s := ls.sd.State
	if !s.IsPlaced(idx) {
		return 0
	}
	e := s.Entities[idx]
	sum := 0.0
	for _, br := range s.BoundRules {
		if v := br.Rule.Evaluate(e, s.RuleCtx); v > 0 {
			if br.IsHard {
				sum += 1000.0 * v * br.Weight()
			} else {
				sum += v * br.Weight()
			}
		}
	}
	// global `Aggregates` do not expose per-entity attribution
	if s.Relational != nil {
		rel := s.Relational.EvalEntity(idx, s.AllEntities)
		sum += 1000.0*rel.HardFloat() + rel.SoftFloat()
	}
	return sum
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
