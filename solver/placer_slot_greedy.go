package solver

import (
	"math/rand"
	"slices"

	"github.com/arrangio/core/director"
)

const defaultMaxSlotCandidates = 64

// `SlotGreedyConfig` configures `SlotGreedyPlacer`
type SlotGreedyConfig struct {
	Seed            int64
	OrderNoise      float64
	MaxCandidates   int
	AllowInfeasible bool
}

// `SlotGreedyPlacer` places `DomainSlots` entities ordered by incident relational weight
type SlotGreedyPlacer struct {
	cfg SlotGreedyConfig
	rnd *rand.Rand
}

// `NewSlotGreedyPlacer` returns a `SlotGreedyPlacer` with normalized defaults
func NewSlotGreedyPlacer(cfg SlotGreedyConfig) *SlotGreedyPlacer {
	if cfg.MaxCandidates <= 0 {
		cfg.MaxCandidates = defaultMaxSlotCandidates
	}
	seed := cfg.Seed
	if seed == 0 {
		seed = 1
	}
	return &SlotGreedyPlacer{
		cfg: cfg,
		rnd: rand.New(rand.NewSource(seed)), // #nosec G404 -- deterministic PRNG for search ordering
	}
}

// `Place` places all unplaced `DomainSlots` entities and returns total score
func (p *SlotGreedyPlacer) Place(sd *director.ScoreDirector) director.Score {
	indices := make([]int, len(sd.State.Entities))
	for i := range indices {
		indices[i] = i
	}
	return p.PlaceSubset(sd, indices)
}

// `PlaceSubset` places unplaced `DomainSlots` entities in `indices` and returns total score
func (p *SlotGreedyPlacer) PlaceSubset(sd *director.ScoreDirector, indices []int) director.Score {
	s := sd.State
	order := make([]scoredIndex, 0, len(indices))
	for _, idx := range indices {
		if idx < 0 || idx >= len(s.Entities) || s.IsPlaced(idx) {
			continue
		}
		if idx >= len(s.Domains) || s.Domains[idx].Kind != director.DomainSlots {
			continue
		}
		w := incidentRelationalWeight(s, idx)
		if p.cfg.OrderNoise > 0 {
			noise := 1.0 + p.cfg.OrderNoise*(2*p.rnd.Float64()-1)
			w = (w + 1.0) * noise
		}
		order = append(order, scoredIndex{idx: idx, key: w})
	}

	slices.SortStableFunc(order, func(a, b scoredIndex) int {
		if a.key > b.key {
			return -1
		}
		if a.key < b.key {
			return 1
		}
		return a.idx - b.idx
	})

	var candidates []int32
	for _, item := range order {
		candidates = p.placeBestSlot(sd, item.idx, candidates)
	}
	return sd.CalculateTotalScore()
}

func incidentRelationalWeight(s *director.State, entityIdx int) float64 {
	if s.Relational == nil {
		return 0
	}
	sum := 0.0
	for _, tid := range s.Relational.CSR.TermsOf(entityIdx) {
		sum += s.Relational.Terms[tid].Weight
	}
	return sum
}

func (p *SlotGreedyPlacer) placeBestSlot(sd *director.ScoreDirector, idx int, scratch []int32) []int32 {
	s := sd.State
	dom := s.Domains[idx]
	sg := s.SlotGroups[dom.SlotGroup]
	freeCount := sg.FreeCount()
	if freeCount == 0 {
		return scratch
	}

	scratch = scratch[:0]
	if freeCount <= p.cfg.MaxCandidates {
		scratch = append(scratch, sg.FreeSlots...)
	} else {
		// sample distinct indices without replacement using Floyd's algorithm
		m := p.cfg.MaxCandidates
		for j := freeCount - m; j < freeCount; j++ {
			pick := p.rnd.Intn(j + 1)
			slot := sg.FreeSlots[pick]
			dup := false
			for _, prev := range scratch {
				if prev == slot {
					dup = true
					break
				}
			}
			if dup {
				slot = sg.FreeSlots[j]
			}
			scratch = append(scratch, slot)
		}
	}

	hasBest := false
	var bestSlot int32
	var bestDelta director.Score

	for _, slot := range scratch {
		m := director.AssignOp(s, idx, slot)
		delta := sd.ApplyMove(m)
		sd.RevertMove(m)

		if delta.Hard > 0 && !p.cfg.AllowInfeasible {
			continue
		}
		if !hasBest || delta.BetterThan(bestDelta) {
			hasBest = true
			bestSlot = slot
			bestDelta = delta
		}
	}

	if hasBest {
		sd.ApplyMove(director.AssignOp(s, idx, bestSlot))
	}
	return scratch
}
