package director

import (
	"slices"

	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
	"github.com/arrangio/core/rules"
)

const (
	metricL1         uint16 = 0
	metricL2         uint16 = 1
	metricLInf       uint16 = 2
	metricCustomBase uint16 = 3
)

// `RelKind` selects the evaluation semantics of a `RelTerm`
type RelKind uint8

const (
	RelDistance RelKind = iota
	RelCustom
)

// `RelFlagEvalUnplaced` allows a term to be evaluated even when an endpoint has `!Placed`
const RelFlagEvalUnplaced uint8 = 1 << 0

// `RelTerm` stores one compiled pairwise constraint in 40 pointer-free bytes
type RelTerm struct {
	A, B   uint32
	Param0 float64
	Param1 float64
	Weight float64
	AuxID  uint16
	Kind   RelKind
	Flags  uint8
	IsHard bool
}

// `CSR` maps each movable entity index to a contiguous slice of term ids
type CSR struct {
	Offsets []uint32
	Terms   []uint32
}

// `TermsOf` returns the slice of term ids touching `entityIdx`
func (c *CSR) TermsOf(entityIdx int) []uint32 {
	if entityIdx < 0 || entityIdx+1 >= len(c.Offsets) {
		return nil
	}
	return c.Terms[c.Offsets[entityIdx]:c.Offsets[entityIdx+1]]
}

// `RelationalPlan` holds compiled relational terms and their CSR adjacency index
type RelationalPlan struct {
	Terms         []RelTerm
	CSR           CSR
	CustomMetrics []geometry.Metric
	CustomEvals   []rules.PairEvaluator
	MaxTermBufCap int
}

// `buildCSR` builds flat adjacency lists for movable entities `0..numMovable-1` in 3 linear passes
func buildCSR(numMovable int, terms []RelTerm) (CSR, int) {
	offsets := make([]uint32, numMovable+1)
	if numMovable == 0 || len(terms) == 0 {
		return CSR{Offsets: offsets}, 0
	}

	// pass 1: count how many terms touch each movable entity
	// `idx < numMovable` means movable because `AllEntities` holds `[movable..., static...]`
	deg := make([]uint32, numMovable)
	var top1, top2 uint32
	for _, t := range terms {
		if int(t.A) < numMovable {
			deg[t.A]++
		}
		// guard `t.B != t.A` so a self-loop is not counted twice
		if t.B != t.A && int(t.B) < numMovable {
			deg[t.B]++
		}
	}

	// pass 2: turn degrees into `offsets` prefix sums (`offsets[i]:offsets[i+1]` reserves space in `csrTerms`)
	// example for `deg = [1, 3, 0, 1]`:
	//   `csrTerms` = `[ e0 | e1 e1 e1 | e3 ]` (indices `0..4`, len `5`)
	//   `offsets`  = `[ 0,   1,          4, 4, 5 ]` (isolated `e2` has `offsets[2] == offsets[3] == 4`)
	// track `top1` and `top2` degrees because a `SwapOp` moves at most 2 entities at once
	for i := 0; i < numMovable; i++ {
		d := deg[i]
		if d > top1 {
			top2 = top1
			top1 = d
		} else if d > top2 {
			top2 = d
		}
		offsets[i+1] = offsets[i] + d
	}

	// pass 3: scatter term ids into flat `csrTerms`
	csrTerms := make([]uint32, offsets[numMovable])
	cursor := slices.Clone(offsets)
	for tid, t := range terms {
		if int(t.A) < numMovable {
			csrTerms[cursor[t.A]] = uint32(tid)
			cursor[t.A]++
		}
		if t.B != t.A && int(t.B) < numMovable {
			csrTerms[cursor[t.B]] = uint32(tid)
			cursor[t.B]++
		}
	}

	// `maxCap` is the exact capacity needed for `ScoreDirector.termBuf` to deduplicate any `SwapOp` with 0 allocs
	maxCap := int(top1 + top2)
	if len(terms) < maxCap {
		maxCap = len(terms)
	}
	return CSR{Offsets: offsets, Terms: csrTerms}, maxCap
}

// `evalTerm` computes the fixed-point `Score` for term `tid` on `allEntities`
func (p *RelationalPlan) evalTerm(tid uint32, allEntities []*entity.Entity) Score {
	t := p.Terms[tid]
	a := allEntities[t.A]
	b := allEntities[t.B]
	if a == nil || b == nil || a.State == nil || b.State == nil {
		return Score{}
	}
	if t.Flags&RelFlagEvalUnplaced == 0 && (!a.State.Placed || !b.State.Placed) {
		return Score{}
	}

	var violation float64
	switch t.Kind {
	case RelDistance:
		aMin, aMax := a.WorldBounds()
		bMin, bMax := b.WorldBounds()
		pA := geometry.BoundsCenter(aMin, aMax)
		pB := geometry.BoundsCenter(bMin, bMax)

		var d float64
		switch t.AuxID {
		case metricL1:
			d = (geometry.L1Metric{}).Distance(pA, pB)
		case metricL2:
			d = (geometry.L2Metric{}).Distance(pA, pB)
		case metricLInf:
			d = (geometry.LInfMetric{}).Distance(pA, pB)
		default:
			d = p.CustomMetrics[t.AuxID-metricCustomBase].Distance(pA, pB)
		}

		if d < t.Param0 {
			violation = t.Param0 - d
		} else if d > t.Param1 {
			violation = d - t.Param1
		}
	case RelCustom:
		violation = p.CustomEvals[t.AuxID].EvaluatePair(a, b)
	}

	return scoreViolation(violation, t.IsHard, t.Weight)
}

// `EvalEntity` sums scores for all relational terms incident to movable entity `entityIdx`
func (p *RelationalPlan) EvalEntity(entityIdx int, allEntities []*entity.Entity) Score {
	if p == nil || entityIdx < 0 || entityIdx >= len(p.CSR.Offsets)-1 {
		return Score{}
	}
	var total Score
	for _, tid := range p.CSR.TermsOf(entityIdx) {
		total = total.Add(p.evalTerm(tid, allEntities))
	}
	return total
}
