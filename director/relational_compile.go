package director

import (
	"fmt"
	"math"
	"reflect"

	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
	"github.com/arrangio/core/rules"
)

// `DefaultMaxExpandedTerms` caps expanded terms when `MaxExpandedTerms` is zero
const DefaultMaxExpandedTerms = 200_000

// `RelationalSpecs` groups all relational rules to compile into a `RelationalPlan`
type RelationalSpecs struct {
	DistanceRules    []rules.DistanceRule
	PairRules        []rules.PairRule
	MaxExpandedTerms int
}

// `relCompiler` holds temporary tables used only during one `CompileRelational` call
type relCompiler struct {
	all           []*entity.Entity
	numMovable    int
	idToIdx       map[uint64]uint32
	maxTerms      int
	terms         []RelTerm
	customMetrics []geometry.Metric
	metricCache   map[any]uint16
	customEvals   []rules.PairEvaluator
	evalCache     map[any]uint16
}

// `CompileRelational` expands distance and pair rules into a flat `RelationalPlan`
func CompileRelational(state *State, specs RelationalSpecs) (*RelationalPlan, error) {
	if state == nil {
		return nil, fmt.Errorf("state cannot be nil")
	}
	if specs.MaxExpandedTerms < 0 {
		return nil, fmt.Errorf("max expanded terms %d cannot be negative", specs.MaxExpandedTerms)
	}
	maxTerms := specs.MaxExpandedTerms
	if maxTerms == 0 {
		maxTerms = DefaultMaxExpandedTerms
	}

	idToIdx := make(map[uint64]uint32, len(state.AllEntities))
	for i, e := range state.AllEntities {
		idToIdx[e.ID] = uint32(i)
	}

	c := &relCompiler{
		all:         state.AllEntities,
		numMovable:  len(state.Entities),
		idToIdx:     idToIdx,
		maxTerms:    maxTerms,
		metricCache: make(map[any]uint16),
		evalCache:   make(map[any]uint16),
	}

	for i, rule := range specs.DistanceRules {
		p0, p1, err := validateBounds(rule.Bounds)
		if err != nil {
			return nil, fmt.Errorf("distance rule %d: %w", i, err)
		}
		if err := validateWeight(rule.Weight); err != nil {
			return nil, fmt.Errorf("distance rule %d: %w", i, err)
		}
		auxID, err := c.registerMetric(rule.Metric)
		if err != nil {
			return nil, fmt.Errorf("distance rule %d: %w", i, err)
		}
		if err := c.expand(rule.From, rule.To, false, RelTerm{
			Param0: p0, Param1: p1, Weight: rule.Weight, AuxID: auxID, Kind: RelDistance, IsHard: rule.IsHard,
		}); err != nil {
			return nil, fmt.Errorf("distance rule %d: %w", i, err)
		}
	}

	for i, rule := range specs.PairRules {
		if rule.Eval == nil || isTypedNil(rule.Eval) {
			return nil, fmt.Errorf("pair rule %d: pair evaluator cannot be nil", i)
		}
		if err := validateWeight(rule.Weight); err != nil {
			return nil, fmt.Errorf("pair rule %d: %w", i, err)
		}
		auxID, err := intern(&c.customEvals, c.evalCache, 0, rule.Eval)
		if err != nil {
			return nil, fmt.Errorf("pair rule %d: %w", i, err)
		}
		var flags uint8
		if rule.EvalUnplaced {
			flags |= RelFlagEvalUnplaced
		}
		if err := c.expand(rule.From, rule.To, rule.Ordered, RelTerm{
			Weight: rule.Weight, AuxID: auxID, Kind: RelCustom, Flags: flags, IsHard: rule.IsHard,
		}); err != nil {
			return nil, fmt.Errorf("pair rule %d: %w", i, err)
		}
	}

	csr, maxCap := buildCSR(len(state.Entities), c.terms)
	return &RelationalPlan{
		Terms:         c.terms,
		CSR:           csr,
		CustomMetrics: c.customMetrics,
		CustomEvals:   c.customEvals,
		MaxTermBufCap: maxCap,
	}, nil
}

// `addTerm` appends `t` to `c.terms` and stops if `c.maxTerms` is reached
func (c *relCompiler) addTerm(t RelTerm) error {
	if len(c.terms) >= c.maxTerms {
		return fmt.Errorf("expanded relational terms exceed limit %d", c.maxTerms)
	}
	c.terms = append(c.terms, t)
	return nil
}

// `lookupID` resolves an entity `id` to its dense index in `State.AllEntities`
func (c *relCompiler) lookupID(id uint64) (uint32, error) {
	idx, ok := c.idToIdx[id]
	if !ok {
		return 0, fmt.Errorf("unknown entity id %d", id)
	}
	return idx, nil
}

// `match` returns dense indices in `c.all` matched by `sel`, using O(1) lookup for a direct ID
func (c *relCompiler) match(sel *rules.Selector) ([]uint32, error) {
	if sel.IsDirectID() {
		idx, err := c.lookupID(sel.TargetID)
		if err != nil {
			return nil, err
		}
		return []uint32{idx}, nil
	}
	var out []uint32
	for i, e := range c.all {
		if sel.Matches(e) {
			out = append(out, uint32(i))
		}
	}
	return out, nil
}

// `expand` generates `RelTerm` pairs from `from` and `to` using `tmpl` as a template
// direct ID pairs take a fast path and reject self-loops, while selector pairs are deduplicated per rule
func (c *relCompiler) expand(from, to rules.Selector, ordered bool, tmpl RelTerm) error {
	if from.IsDirectID() && to.IsDirectID() {
		a, err := c.lookupID(from.TargetID)
		if err != nil {
			return err
		}
		b, err := c.lookupID(to.TargetID)
		if err != nil {
			return err
		}
		if a == b {
			return fmt.Errorf("self-loop on entity id %d is not allowed", from.TargetID)
		}
		tmpl.A, tmpl.B = a, b
		return c.addTerm(tmpl)
	}

	fromIdxs, err := c.match(&from)
	if err != nil {
		return err
	}
	toIdxs, err := c.match(&to)
	if err != nil {
		return err
	}
	if len(fromIdxs) == 0 || len(toIdxs) == 0 {
		return nil
	}

	seen := make(map[uint64]struct{})
	for _, a := range fromIdxs {
		for _, b := range toIdxs {
			if a == b {
				continue
			}
			// skip static-static pairs during selector expansion so they do not fill the term budget
			if int(a) >= c.numMovable && int(b) >= c.numMovable {
				continue
			}
			ta, tb := a, b
			if !ordered && ta > tb {
				ta, tb = tb, ta
			}
			key := uint64(ta)<<32 | uint64(tb)
			if _, dup := seen[key]; dup {
				continue
			}
			seen[key] = struct{}{}
			tmpl.A, tmpl.B = ta, tb
			if err := c.addTerm(tmpl); err != nil {
				return err
			}
		}
	}
	return nil
}

// `registerMetric` maps built-in metrics to inline IDs `0..2` and interns custom metrics at `metricCustomBase+`
func (c *relCompiler) registerMetric(m geometry.Metric) (uint16, error) {
	switch m.(type) {
	case nil, geometry.L2Metric, *geometry.L2Metric:
		return metricL2, nil
	case geometry.L1Metric, *geometry.L1Metric:
		return metricL1, nil
	case geometry.LInfMetric, *geometry.LInfMetric:
		return metricLInf, nil
	default:
		if isTypedNil(m) {
			return 0, fmt.Errorf("metric cannot be nil")
		}
		return intern(&c.customMetrics, c.metricCache, metricCustomBase, m)
	}
}

// `intern` stores a custom entry `v` in `items` and reuses its index via `cache` when `v` is comparable
func intern[T any](items *[]T, cache map[any]uint16, base uint16, v T) (uint16, error) {
	comparable := reflect.ValueOf(v).Comparable()
	if comparable {
		if id, ok := cache[v]; ok {
			return id, nil
		}
	}
	if int(base)+len(*items) > math.MaxUint16 {
		return 0, fmt.Errorf("custom registry limit exceeded")
	}
	id := base + uint16(len(*items)) // #nosec G115 -- bounded by math.MaxUint16 check above
	*items = append(*items, v)
	if comparable {
		cache[v] = id
	}
	return id, nil
}

// `validateBounds` rejects invalid `MinDist` / `MaxDist` values and turns `!HasMax` into `+Inf`
func validateBounds(b rules.DistanceBounds) (float64, float64, error) {
	if math.IsNaN(b.MinDist) || math.IsInf(b.MinDist, 0) || b.MinDist < 0 {
		return 0, 0, fmt.Errorf("invalid MinDist %v", b.MinDist)
	}
	if math.IsNaN(b.MaxDist) || math.IsInf(b.MaxDist, 0) {
		return 0, 0, fmt.Errorf("invalid MaxDist %v", b.MaxDist)
	}
	if !b.HasMax {
		return b.MinDist, math.Inf(1), nil
	}
	if b.MaxDist < 0 || b.MaxDist < b.MinDist {
		return 0, 0, fmt.Errorf("invalid bounds [%v, %v]", b.MinDist, b.MaxDist)
	}
	return b.MinDist, b.MaxDist, nil
}

// `validateWeight` checks that a rule weight is finite and greater than zero
func validateWeight(w float64) error {
	if math.IsNaN(w) || math.IsInf(w, 0) || w <= 0 {
		return fmt.Errorf("weight %v must be finite and > 0", w)
	}
	return nil
}
