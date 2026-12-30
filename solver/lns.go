package solver

import (
	"slices"

	"github.com/arrangio/core/director"
	"github.com/arrangio/core/geometry"
)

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
