package director

import (
	"math"
	"testing"

	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
	"github.com/arrangio/core/grid"
	"github.com/arrangio/core/rules"
	"github.com/arrangio/core/tags"
)

const (
	testTagA      = 1
	testTagB      = 2
	testTagStatic = 3
)

// `nonComparableMetric` uses a slice field so `reflect.TypeOf(m).Comparable()` is false
type nonComparableMetric struct {
	offsets []float64
}

func (m nonComparableMetric) Distance(a, b geometry.Point64) float64 {
	d := (geometry.L1Metric{}).Distance(a, b)
	if len(m.offsets) > 0 {
		return d + m.offsets[0]
	}
	return d
}

// `axisOrderEval` penalizes when `a` is not strictly left of `b` along X
type axisOrderEval struct{}

func (axisOrderEval) EvaluatePair(a, b *entity.Entity) float64 {
	if a.State.Anchor.X < b.State.Anchor.X {
		return 0
	}
	return float64(a.State.Anchor.X-b.State.Anchor.X) + 1
}

// `nonComparableEval` uses a slice field to verify uncomparable `rules.PairEvaluator` registration
type nonComparableEval struct {
	bias []float64
}

func (e nonComparableEval) EvaluatePair(_, _ *entity.Entity) float64 {
	if len(e.bias) > 0 {
		return e.bias[0]
	}
	return 1
}

func newCompileTestState(t *testing.T, entities []*entity.Entity, rawRules []rules.Rule) *State {
	t.Helper()
	g, err := grid.NewGrid[*entity.Entity](3, -1000, -1000, -1000, 1000, 1000, 1000, 100)
	if err != nil {
		t.Fatalf("NewGrid failed: %v", err)
	}
	for _, e := range entities {
		if e.State.Placed && !g.Insert(e) {
			t.Fatalf("grid insert failed for entity %d", e.ID)
		}
	}
	return NewState(g, nil, entities, BindHard(rawRules))
}

func TestCompileRelationalDistanceExpansionAndDedup(t *testing.T) {
	t.Run("disjoint 3x2 expands to 6 terms", func(t *testing.T) {
		entities := []*entity.Entity{
			entity.BuildTestEntity(entity.TestEntity{ID: 1, Tags: []int{testTagA}, W: 2, H: 2, D: 2}),
			entity.BuildTestEntity(entity.TestEntity{ID: 2, Tags: []int{testTagA}, W: 2, H: 2, D: 2}),
			entity.BuildTestEntity(entity.TestEntity{ID: 3, Tags: []int{testTagA}, W: 2, H: 2, D: 2}),
			entity.BuildTestEntity(entity.TestEntity{ID: 4, Tags: []int{testTagB}, W: 2, H: 2, D: 2}),
			entity.BuildTestEntity(entity.TestEntity{ID: 5, Tags: []int{testTagB}, W: 2, H: 2, D: 2}),
		}
		st := newCompileTestState(t, entities, nil)

		plan, err := CompileRelational(st, RelationalSpecs{
			DistanceRules: []rules.DistanceRule{
				{
					From:   rules.Selector{Mask: tags.NewMask().With(testTagA)},
					To:     rules.Selector{Mask: tags.NewMask().With(testTagB)},
					Bounds: rules.MaxBounds(10),
					Weight: 1,
				},
			},
		})
		if err != nil {
			t.Fatalf("CompileRelational failed: %v", err)
		}
		if len(plan.Terms) != 6 {
			t.Fatalf("len(Terms) = %d, want 6", len(plan.Terms))
		}
	})

	t.Run("From == To on 3 entities expands to 3 undirected terms", func(t *testing.T) {
		entities := []*entity.Entity{
			entity.BuildTestEntity(entity.TestEntity{ID: 1, Tags: []int{testTagA}, W: 2, H: 2, D: 2}),
			entity.BuildTestEntity(entity.TestEntity{ID: 2, Tags: []int{testTagA}, W: 2, H: 2, D: 2}),
			entity.BuildTestEntity(entity.TestEntity{ID: 3, Tags: []int{testTagA}, W: 2, H: 2, D: 2}),
		}
		st := newCompileTestState(t, entities, nil)

		sel := rules.Selector{Mask: tags.NewMask().With(testTagA)}
		plan, err := CompileRelational(st, RelationalSpecs{
			DistanceRules: []rules.DistanceRule{
				{From: sel, To: sel, Bounds: rules.MinBounds(4), Weight: 2},
			},
		})
		if err != nil {
			t.Fatalf("CompileRelational failed: %v", err)
		}
		if len(plan.Terms) != 3 {
			t.Fatalf("len(Terms) = %d, want 3", len(plan.Terms))
		}
		for i, term := range plan.Terms {
			if term.A >= term.B {
				t.Errorf("term %d not canonicalized: (%d, %d)", i, term.A, term.B)
			}
			if !math.IsInf(term.Param1, 1) {
				t.Errorf("term %d Param1 = %v, want +Inf", i, term.Param1)
			}
		}
	})

	t.Run("partially overlapping selectors deduplicate undirected pairs", func(t *testing.T) {
		entities := []*entity.Entity{
			entity.BuildTestEntity(entity.TestEntity{ID: 1, Tags: []int{testTagA}, W: 2, H: 2, D: 2}),
			entity.BuildTestEntity(entity.TestEntity{ID: 2, Tags: []int{testTagA, testTagB}, W: 2, H: 2, D: 2}),
			entity.BuildTestEntity(entity.TestEntity{ID: 3, Tags: []int{testTagB}, W: 2, H: 2, D: 2}),
		}
		st := newCompileTestState(t, entities, nil)

		plan, err := CompileRelational(st, RelationalSpecs{
			DistanceRules: []rules.DistanceRule{
				{
					From:   rules.Selector{Mask: tags.NewMask().With(testTagA)},
					To:     rules.Selector{Mask: tags.NewMask().With(testTagB)},
					Bounds: rules.BandBounds(2, 8),
					Weight: 1,
				},
			},
		})
		if err != nil {
			t.Fatalf("CompileRelational failed: %v", err)
		}
		if len(plan.Terms) != 3 {
			t.Fatalf("len(Terms) = %d, want 3", len(plan.Terms))
		}
	})
}

func TestCompileRelationalPairRuleAndDirectID(t *testing.T) {
	entities := []*entity.Entity{
		entity.BuildTestEntity(entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 0}, Tags: []int{testTagA, testTagB}, W: 2, H: 2, D: 2}),
		entity.BuildTestEntity(entity.TestEntity{ID: 2, Anchor: geometry.Point64{X: 10}, Tags: []int{testTagA, testTagB}, W: 2, H: 2, D: 2}),
	}
	st := newCompileTestState(t, entities, nil)

	selA := rules.Selector{Mask: tags.NewMask().With(testTagA)}
	selB := rules.Selector{Mask: tags.NewMask().With(testTagB)}

	orderedPlan, err := CompileRelational(st, RelationalSpecs{
		PairRules: []rules.PairRule{
			{From: selA, To: selB, Eval: axisOrderEval{}, Ordered: true, IsHard: true, Weight: 1},
		},
	})
	if err != nil {
		t.Fatalf("ordered CompileRelational failed: %v", err)
	}
	if len(orderedPlan.Terms) != 2 {
		t.Fatalf("ordered len(Terms) = %d, want 2", len(orderedPlan.Terms))
	}
	if orderedPlan.Terms[0].A == orderedPlan.Terms[1].A && orderedPlan.Terms[0].B == orderedPlan.Terms[1].B {
		t.Fatalf("expected distinct directed terms, got %+v", orderedPlan.Terms)
	}
	// `(0, 1)` passes (`X:0 < X:10`), `(1, 0)` violates (`10 - 0 + 1 = 11`)
	s0 := orderedPlan.evalTerm(0, st.AllEntities)
	s1 := orderedPlan.evalTerm(1, st.AllEntities)
	if s0 != (Score{}) || s1 != (Score{Hard: 11 * ScoreScale}) {
		t.Fatalf("ordered evals = (%+v, %+v), want (0, Hard=110000)", s0, s1)
	}

	unorderedPlan, err := CompileRelational(st, RelationalSpecs{
		PairRules: []rules.PairRule{
			{From: selA, To: selB, Eval: axisOrderEval{}, Ordered: false, IsHard: true, Weight: 1},
		},
	})
	if err != nil {
		t.Fatalf("unordered CompileRelational failed: %v", err)
	}
	if len(unorderedPlan.Terms) != 1 {
		t.Fatalf("unordered len(Terms) = %d, want 1", len(unorderedPlan.Terms))
	}

	// direct `rules.ByID` pair preserves `(A, B)` order and uncomparable `rules.PairEvaluator`
	edgePlan, err := CompileRelational(st, RelationalSpecs{
		PairRules: []rules.PairRule{
			{From: rules.ByID(2), To: rules.ByID(1), Eval: nonComparableEval{bias: []float64{2.5}}, Ordered: true, EvalUnplaced: true, Weight: 2},
		},
	})
	if err != nil {
		t.Fatalf("ByID PairRule CompileRelational failed: %v", err)
	}
	if len(edgePlan.Terms) != 1 {
		t.Fatalf("len(Terms) = %d, want 1", len(edgePlan.Terms))
	}
	term := edgePlan.Terms[0]
	if term.A != 1 || term.B != 0 || term.Flags != RelFlagEvalUnplaced {
		t.Fatalf("unexpected ByID term: %+v", term)
	}
	if got := edgePlan.evalTerm(0, st.AllEntities); got != (Score{Soft: 5 * ScoreScale}) {
		t.Fatalf("ByID PairRule evalTerm = %+v, want Soft=50000", got)
	}
}

func TestCompileRelationalCoPlacedWithPlaceAndUnplace(t *testing.T) {
	e0 := entity.BuildTestEntity(entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 0}, Tags: []int{testTagA}, W: 2, H: 2, D: 2})
	e1 := entity.BuildTestEntity(entity.TestEntity{ID: 2, Anchor: geometry.Point64{X: 5}, Tags: []int{testTagB}, W: 2, H: 2, D: 2})
	e1.State.Placed = false

	st := newCompileTestState(t, []*entity.Entity{e0, e1}, nil)
	plan, err := CompileRelational(st, RelationalSpecs{
		PairRules: []rules.PairRule{
			{
				From:         rules.Selector{Mask: tags.NewMask().With(testTagA)},
				To:           rules.Selector{Mask: tags.NewMask().With(testTagB)},
				Eval:         coPlacedEval{},
				Ordered:      true,
				EvalUnplaced: true,
				IsHard:       true,
				Weight:       3,
			},
		},
	})
	if err != nil {
		t.Fatalf("CompileRelational failed: %v", err)
	}
	if err := st.SetRelational(plan); err != nil {
		t.Fatalf("SetRelational failed: %v", err)
	}
	sd := NewScoreDirector(st)

	initial := sd.CalculateTotalScore()
	if initial != (Score{Hard: 3 * ScoreScale}) {
		t.Fatalf("initial = %+v, want Hard=30000", initial)
	}

	place := PlaceOp(st, 1, Pose{X: 4, Placed: true})
	d1 := sd.ApplyMove(place)
	afterPlace := sd.CalculateTotalScore()
	if d1 != afterPlace.Sub(initial) || afterPlace != (Score{}) {
		t.Fatalf("PlaceOp delta=%+v after=%+v", d1, afterPlace)
	}

	unplace := UnplaceOp(st, 1)
	d2 := sd.ApplyMove(unplace)
	afterUnplace := sd.CalculateTotalScore()
	if d2 != afterUnplace.Sub(afterPlace) || afterUnplace != initial {
		t.Fatalf("UnplaceOp delta=%+v after=%+v", d2, afterUnplace)
	}

	sd.RevertMove(unplace)
	if reverted := sd.CalculateTotalScore(); reverted != afterPlace {
		t.Fatalf("RevertMove(UnplaceOp) = %+v, want %+v", reverted, afterPlace)
	}
}

func TestCompileRelationalStaticEdgesAndMultipleRules(t *testing.T) {
	s0 := entity.BuildTestEntity(entity.TestEntity{ID: 100, IsStatic: true, Anchor: geometry.Point64{X: 0}, Tags: []int{testTagStatic}, W: 2, H: 2, D: 2})
	e0 := entity.BuildTestEntity(entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 10}, Tags: []int{testTagA}, W: 2, H: 2, D: 2})
	e1 := entity.BuildTestEntity(entity.TestEntity{ID: 2, Anchor: geometry.Point64{X: 20}, Tags: []int{testTagA}, W: 2, H: 2, D: 2})

	st := newCompileTestState(t, []*entity.Entity{s0, e0, e1}, []rules.Rule{
		&rules.SeparationRule{Target: rules.Selector{MatchAny: true}, Obstacle: rules.Selector{MatchAny: true}, MinDistance: 2},
	})
	radBefore := st.MaxRadius

	plan, err := CompileRelational(st, RelationalSpecs{
		DistanceRules: []rules.DistanceRule{
			// explicit `rules.ByID` movable-to-static and movable-to-movable rules
			{From: rules.ByID(1), To: rules.ByID(100), Bounds: rules.MaxBounds(5), Metric: geometry.L1Metric{}, IsHard: true, Weight: 1},
			{From: rules.ByID(1), To: rules.ByID(2), Bounds: rules.AttractBounds(), Metric: geometry.L1Metric{}, Weight: 1},
			// selector movable-to-static plus a second rule on `(1, 2)`
			{From: rules.Selector{Mask: tags.NewMask().With(testTagA)}, To: rules.Selector{Mask: tags.NewMask().With(testTagStatic)}, Bounds: rules.MaxBounds(15), Metric: geometry.L1Metric{}, Weight: 2},
			{From: rules.ByID(1), To: rules.ByID(2), Bounds: rules.MinBounds(15), Metric: geometry.L1Metric{}, Weight: 1},
		},
	})
	if err != nil {
		t.Fatalf("CompileRelational failed: %v", err)
	}
	if err := st.SetRelational(plan); err != nil {
		t.Fatalf("SetRelational failed: %v", err)
	}
	if st.MaxRadius != radBefore {
		t.Fatalf("MaxRadius changed from %d to %d", radBefore, st.MaxRadius)
	}
	// 2 explicit `rules.ByID` + 2 `(testTagA, testTagStatic)` + 1 second `(1, 2)` rule = 5 terms
	if len(plan.Terms) != 5 {
		t.Fatalf("len(Terms) = %d, want 5", len(plan.Terms))
	}
	if len(plan.CSR.Offsets) != len(st.Entities)+1 {
		t.Fatalf("len(CSR.Offsets) = %d, want %d", len(plan.CSR.Offsets), len(st.Entities)+1)
	}

	sd := NewScoreDirector(st)
	before := sd.CalculateTotalScore()
	shift := ShiftOp(st, 0, -5, 0, 0)
	delta := sd.ApplyMove(shift)
	after := sd.CalculateTotalScore()
	if delta != after.Sub(before) {
		t.Fatalf("delta=%+v != actual=%+v", delta, after.Sub(before))
	}
	sd.RevertMove(shift)
	if reverted := sd.CalculateTotalScore(); reverted != before {
		t.Fatalf("reverted=%+v != before=%+v", reverted, before)
	}
}

func TestCompileRelationalMetricRegistration(t *testing.T) {
	entities := []*entity.Entity{
		entity.BuildTestEntity(entity.TestEntity{ID: 1, W: 2, H: 2, D: 2}),
		entity.BuildTestEntity(entity.TestEntity{ID: 2, Anchor: geometry.Point64{X: 10}, W: 2, H: 2, D: 2}),
	}
	st := newCompileTestState(t, entities, nil)

	cmComparable := fixedMetric{val: 3}
	cmUncomparable := nonComparableMetric{offsets: []float64{1}}

	plan, err := CompileRelational(st, RelationalSpecs{
		DistanceRules: []rules.DistanceRule{
			{From: rules.ByID(1), To: rules.ByID(2), Bounds: rules.MaxBounds(10), Metric: nil, Weight: 1},
			{From: rules.ByID(1), To: rules.ByID(2), Bounds: rules.MaxBounds(10), Metric: geometry.L1Metric{}, Weight: 1},
			{From: rules.ByID(1), To: rules.ByID(2), Bounds: rules.MaxBounds(10), Metric: &geometry.L2Metric{}, Weight: 1},
			{From: rules.ByID(1), To: rules.ByID(2), Bounds: rules.MaxBounds(10), Metric: &geometry.LInfMetric{}, Weight: 1},
			{From: rules.ByID(1), To: rules.ByID(2), Bounds: rules.MaxBounds(10), Metric: cmComparable, Weight: 1},
			{From: rules.ByID(1), To: rules.ByID(2), Bounds: rules.MaxBounds(10), Metric: cmComparable, Weight: 2},
			{From: rules.ByID(1), To: rules.ByID(2), Bounds: rules.MaxBounds(10), Metric: cmUncomparable, Weight: 1},
		},
	})
	if err != nil {
		t.Fatalf("CompileRelational failed: %v", err)
	}
	wantAux := []uint16{metricL2, metricL1, metricL2, metricLInf, metricCustomBase, metricCustomBase, metricCustomBase + 1}
	for i, want := range wantAux {
		if plan.Terms[i].AuxID != want {
			t.Errorf("term %d AuxID = %d, want %d", i, plan.Terms[i].AuxID, want)
		}
	}
	if len(plan.CustomMetrics) != 2 {
		t.Fatalf("len(CustomMetrics) = %d, want 2", len(plan.CustomMetrics))
	}
}

func TestCompileRelationalValidationErrors(t *testing.T) {
	entities := []*entity.Entity{
		entity.BuildTestEntity(entity.TestEntity{ID: 1, Tags: []int{testTagA}, W: 2, H: 2, D: 2}),
		entity.BuildTestEntity(entity.TestEntity{ID: 2, Tags: []int{testTagA}, W: 2, H: 2, D: 2}),
		entity.BuildTestEntity(entity.TestEntity{ID: 3, Tags: []int{testTagA}, W: 2, H: 2, D: 2}),
	}
	st := newCompileTestState(t, entities, nil)

	cases := []struct {
		name  string
		state *State
		specs RelationalSpecs
	}{
		{
			name:  "nil state",
			state: nil,
		},
		{
			name:  "negative MaxExpandedTerms",
			state: st,
			specs: RelationalSpecs{MaxExpandedTerms: -1},
		},
		{
			name:  "exceed MaxExpandedTerms",
			state: st,
			specs: RelationalSpecs{
				MaxExpandedTerms: 2,
				DistanceRules: []rules.DistanceRule{
					{
						From:   rules.Selector{Mask: tags.NewMask().With(testTagA)},
						To:     rules.Selector{Mask: tags.NewMask().With(testTagA)},
						Bounds: rules.MaxBounds(5),
						Weight: 1,
					},
				},
			},
		},
		{
			name:  "MinDist < 0",
			state: st,
			specs: RelationalSpecs{DistanceRules: []rules.DistanceRule{{From: rules.ByID(1), To: rules.ByID(2), Bounds: rules.MinBounds(-1), Weight: 1}}},
		},
		{
			name:  "MinDist NaN",
			state: st,
			specs: RelationalSpecs{DistanceRules: []rules.DistanceRule{{From: rules.ByID(1), To: rules.ByID(2), Bounds: rules.MinBounds(math.NaN()), Weight: 1}}},
		},
		{
			name:  "MinDist +Inf",
			state: st,
			specs: RelationalSpecs{DistanceRules: []rules.DistanceRule{{From: rules.ByID(1), To: rules.ByID(2), Bounds: rules.MinBounds(math.Inf(1)), Weight: 1}}},
		},
		{
			name:  "HasMax and MaxDist < 0",
			state: st,
			specs: RelationalSpecs{DistanceRules: []rules.DistanceRule{{From: rules.ByID(1), To: rules.ByID(2), Bounds: rules.MaxBounds(-2), Weight: 1}}},
		},
		{
			name:  "MaxDist NaN",
			state: st,
			specs: RelationalSpecs{DistanceRules: []rules.DistanceRule{{From: rules.ByID(1), To: rules.ByID(2), Bounds: rules.MaxBounds(math.NaN()), Weight: 1}}},
		},
		{
			name:  "MaxDist +Inf",
			state: st,
			specs: RelationalSpecs{DistanceRules: []rules.DistanceRule{{From: rules.ByID(1), To: rules.ByID(2), Bounds: rules.MaxBounds(math.Inf(1)), Weight: 1}}},
		},
		{
			name:  "MaxDist < MinDist",
			state: st,
			specs: RelationalSpecs{DistanceRules: []rules.DistanceRule{{From: rules.ByID(1), To: rules.ByID(2), Bounds: rules.BandBounds(10, 5), Weight: 1}}},
		},
		{
			name:  "Weight zero",
			state: st,
			specs: RelationalSpecs{DistanceRules: []rules.DistanceRule{{From: rules.ByID(1), To: rules.ByID(2), Bounds: rules.MaxBounds(5), Weight: 0}}},
		},
		{
			name:  "Weight negative",
			state: st,
			specs: RelationalSpecs{DistanceRules: []rules.DistanceRule{{From: rules.ByID(1), To: rules.ByID(2), Bounds: rules.MaxBounds(5), Weight: -1}}},
		},
		{
			name:  "Weight NaN",
			state: st,
			specs: RelationalSpecs{DistanceRules: []rules.DistanceRule{{From: rules.ByID(1), To: rules.ByID(2), Bounds: rules.MaxBounds(5), Weight: math.NaN()}}},
		},
		{
			name:  "Weight +Inf",
			state: st,
			specs: RelationalSpecs{DistanceRules: []rules.DistanceRule{{From: rules.ByID(1), To: rules.ByID(2), Bounds: rules.MaxBounds(5), Weight: math.Inf(1)}}},
		},
		{
			name:  "PairRule nil Eval",
			state: st,
			specs: RelationalSpecs{PairRules: []rules.PairRule{{From: rules.ByID(1), To: rules.ByID(2), Weight: 1}}},
		},
		{
			name:  "unknown From ByID in DistanceRule",
			state: st,
			specs: RelationalSpecs{DistanceRules: []rules.DistanceRule{{From: rules.ByID(999), To: rules.ByID(2), Bounds: rules.MaxBounds(5), Weight: 1}}},
		},
		{
			name:  "unknown To ByID in PairRule",
			state: st,
			specs: RelationalSpecs{PairRules: []rules.PairRule{{From: rules.ByID(1), To: rules.ByID(999), Eval: coPlacedEval{}, Weight: 1}}},
		},
		{
			name:  "self-loop ByID in DistanceRule",
			state: st,
			specs: RelationalSpecs{DistanceRules: []rules.DistanceRule{{From: rules.ByID(1), To: rules.ByID(1), Bounds: rules.MaxBounds(5), Weight: 1}}},
		},
		{
			name:  "self-loop ByID in PairRule",
			state: st,
			specs: RelationalSpecs{PairRules: []rules.PairRule{{From: rules.ByID(2), To: rules.ByID(2), Eval: coPlacedEval{}, Weight: 1}}},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := CompileRelational(tc.state, tc.specs); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

type ifaceHolder struct{ v any }

func (ifaceHolder) Distance(a, b geometry.Point64) float64 { return 0 }
func (ifaceHolder) EvaluatePair(a, b *entity.Entity) float64 { return 0 }

func TestCompileRelationalEdgeCases(t *testing.T) {
	m1 := entity.BuildTestEntity(entity.TestEntity{ID: 1, Tags: []int{1}, W: 2, H: 2, D: 2})
	s1 := entity.BuildTestEntity(entity.TestEntity{ID: 2, IsStatic: true, Tags: []int{1}, W: 2, H: 2, D: 2})
	s2 := entity.BuildTestEntity(entity.TestEntity{ID: 3, IsStatic: true, Tags: []int{1}, W: 2, H: 2, D: 2})
	st := newCompileTestState(t, []*entity.Entity{m1, s1, s2}, nil)

	// unhashable value inside interface field must not panic
	plan, err := CompileRelational(st, RelationalSpecs{
		DistanceRules: []rules.DistanceRule{
			{From: rules.ByID(1), To: rules.ByID(2), Bounds: rules.MaxBounds(10), Metric: ifaceHolder{v: []int{1, 2}}, Weight: 1},
		},
		PairRules: []rules.PairRule{
			{From: rules.ByID(1), To: rules.ByID(2), Eval: ifaceHolder{v: []int{3, 4}}, Weight: 1},
		},
	})
	if err != nil || len(plan.Terms) != 2 {
		t.Fatalf("unhashable interface field failed: len=%d err=%v", len(plan.Terms), err)
	}

	// typed-nil evaluator and metric must be rejected
	var nilMetric *geometry.NavGridMetric
	if _, err := CompileRelational(st, RelationalSpecs{
		DistanceRules: []rules.DistanceRule{{From: rules.ByID(1), To: rules.ByID(2), Bounds: rules.MaxBounds(5), Metric: nilMetric, Weight: 1}},
	}); err == nil {
		t.Fatal("expected error for typed-nil metric")
	}
	var nilEval *ifaceHolder
	if _, err := CompileRelational(st, RelationalSpecs{
		PairRules: []rules.PairRule{{From: rules.ByID(1), To: rules.ByID(2), Eval: nilEval, Weight: 1}},
	}); err == nil {
		t.Fatal("expected error for typed-nil pair evaluator")
	}

	// selector expansion skips static-static pair (s1, s2) so MaxExpandedTerms=2 fits (m1, s1) and (m1, s2)
	planSkip, err := CompileRelational(st, RelationalSpecs{
		DistanceRules: []rules.DistanceRule{
			{From: rules.Selector{Mask: tags.NewMask(1)}, To: rules.Selector{Mask: tags.NewMask(1)}, Bounds: rules.MaxBounds(10), Weight: 1},
		},
		MaxExpandedTerms: 2,
	})
	if err != nil || len(planSkip.Terms) != 2 {
		t.Fatalf("expected 2 non-static pairs, got len=%d err=%v", len(planSkip.Terms), err)
	}
}
