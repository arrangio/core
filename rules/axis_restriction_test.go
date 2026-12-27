package rules_test

import (
	"testing"

	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
	"github.com/arrangio/core/rules"
)

func TestAxisRestrictionRule(t *testing.T) {
	tests := []struct {
		rule rules.Rule
		tc   RuleTestCase
	}{
		// OpEq (==)
		{
			rule: &rules.AxisRestrictionRule{
				Axis:   rules.AxisZ,
				Op:     rules.OpEq,
				Ref:    0,
				Target: rules.Selector{MatchAny: true},
			},
			tc: RuleTestCase{
				Name:     "OpEq: matched (Z == 0)",
				Subject:  entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 10, Y: 10, Z: 0}},
				Expected: 0.0,
			},
		},
		{
			rule: &rules.AxisRestrictionRule{
				Axis:   rules.AxisZ,
				Op:     rules.OpEq,
				Ref:    0,
				Target: rules.Selector{MatchAny: true},
			},
			tc: RuleTestCase{
				Name:     "OpEq: violation above Ref (Z = 1 -> diff = 1)",
				Subject:  entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 10, Y: 10, Z: 1}},
				Expected: 1.0,
			},
		},
		{
			rule: &rules.AxisRestrictionRule{
				Axis:   rules.AxisZ,
				Op:     rules.OpEq,
				Ref:    0,
				Target: rules.Selector{MatchAny: true},
			},
			tc: RuleTestCase{
				Name:     "OpEq: violation below Ref (Z = -2 -> diff = 2)",
				Subject:  entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 10, Y: 10, Z: -2}},
				Expected: 2.0,
			},
		},
		// OpNot (!=)
		{
			rule: &rules.AxisRestrictionRule{
				Axis:   rules.AxisX,
				Op:     rules.OpNot,
				Ref:    5,
				Target: rules.Selector{MatchAny: true},
			},
			tc: RuleTestCase{
				Name:     "OpNot: matched (X != 5)",
				Subject:  entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 10, Y: 0, Z: 0}},
				Expected: 0.0,
			},
		},
		{
			rule: &rules.AxisRestrictionRule{
				Axis:   rules.AxisX,
				Op:     rules.OpNot,
				Ref:    5,
				Target: rules.Selector{MatchAny: true},
			},
			tc: RuleTestCase{
				Name:     "OpNot: violation (X == 5 -> 1.0)",
				Subject:  entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 5, Y: 0, Z: 0}},
				Expected: 1.0,
			},
		},
		// OpLt (<)
		{
			rule: &rules.AxisRestrictionRule{
				Axis:   rules.AxisX,
				Op:     rules.OpLt,
				Ref:    10,
				Target: rules.Selector{MatchAny: true},
			},
			tc: RuleTestCase{
				Name:     "OpLt: matched (X = 9 < 10)",
				Subject:  entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 9, Y: 0, Z: 0}},
				Expected: 0.0,
			},
		},
		{
			rule: &rules.AxisRestrictionRule{
				Axis:   rules.AxisX,
				Op:     rules.OpLt,
				Ref:    10,
				Target: rules.Selector{MatchAny: true},
			},
			tc: RuleTestCase{
				Name:     "OpLt: violation (X = 10 -> diff = 10 - 9 = 1)",
				Subject:  entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 10, Y: 0, Z: 0}},
				Expected: 1.0,
			},
		},
		// OpLe (<=)
		{
			rule: &rules.AxisRestrictionRule{
				Axis:   rules.AxisY,
				Op:     rules.OpLe,
				Ref:    10,
				Target: rules.Selector{MatchAny: true},
			},
			tc: RuleTestCase{
				Name:     "OpLe: matched (Y = 10 <= 10)",
				Subject:  entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 0, Y: 10, Z: 0}},
				Expected: 0.0,
			},
		},
		{
			rule: &rules.AxisRestrictionRule{
				Axis:   rules.AxisY,
				Op:     rules.OpLe,
				Ref:    10,
				Target: rules.Selector{MatchAny: true},
			},
			tc: RuleTestCase{
				Name:     "OpLe: violation (Y = 12 -> diff = 12 - 10 = 2)",
				Subject:  entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 0, Y: 12, Z: 0}},
				Expected: 2.0,
			},
		},
		// OpGt (>)
		{
			rule: &rules.AxisRestrictionRule{
				Axis:   rules.AxisZ,
				Op:     rules.OpGt,
				Ref:    5,
				Target: rules.Selector{MatchAny: true},
			},
			tc: RuleTestCase{
				Name:     "OpGt: matched (Z = 6 > 5)",
				Subject:  entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 0, Y: 0, Z: 6}},
				Expected: 0.0,
			},
		},
		{
			rule: &rules.AxisRestrictionRule{
				Axis:   rules.AxisZ,
				Op:     rules.OpGt,
				Ref:    5,
				Target: rules.Selector{MatchAny: true},
			},
			tc: RuleTestCase{
				Name:     "OpGt: violation (Z = 5 -> diff = 6 - 5 = 1)",
				Subject:  entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 0, Y: 0, Z: 5}},
				Expected: 1.0,
			},
		},
		// OpGe (>=)
		{
			rule: &rules.AxisRestrictionRule{
				Axis:   rules.AxisY,
				Op:     rules.OpGe,
				Ref:    5,
				Target: rules.Selector{MatchAny: true},
			},
			tc: RuleTestCase{
				Name:     "OpGe: matched (Y = 5 >= 5)",
				Subject:  entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 0, Y: 5, Z: 0}},
				Expected: 0.0,
			},
		},
		{
			rule: &rules.AxisRestrictionRule{
				Axis:   rules.AxisY,
				Op:     rules.OpGe,
				Ref:    5,
				Target: rules.Selector{MatchAny: true},
			},
			tc: RuleTestCase{
				Name:     "OpGe: violation (Y = 3 -> diff = 5 - 3 = 2)",
				Subject:  entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 0, Y: 3, Z: 0}},
				Expected: 2.0,
			},
		},
		{
			rule: &rules.AxisRestrictionRule{
				Axis:   99, // this axis does not exists
				Op:     rules.OpEq,
				Ref:    0,
				Target: rules.Selector{MatchAny: true},
			},
			tc: RuleTestCase{
				Name:     "Invalid Axis returns 0.0",
				Subject:  entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}},
				Expected: 0.0,
			},
		},
	}

	for _, entry := range tests {
		RunRuleTest(t, entry.rule, entry.tc)
	}
}

func TestAxisRestrictionRuleValidateAndInvalidOp(t *testing.T) {
	e := entity.BuildTestEntity(entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 10}})
	badOp := &rules.AxisRestrictionRule{Axis: rules.AxisX, Op: rules.Operator(99), Ref: 0, Target: rules.Selector{MatchAny: true}}
	if got := badOp.Evaluate(e, nil); got != 0.0 {
		t.Fatalf("invalid Op got %g, want 0.0", got)
	}

	r := &rules.AxisRestrictionRule{Axis: rules.AxisZ, Op: rules.OpGe, Ref: 0, Target: rules.Selector{MatchAny: true}}
	if !r.IsUnary() {
		t.Fatal("AxisRestrictionRule.IsUnary() should be true")
	}
	if err := r.Validate(); err != nil {
		t.Fatalf("unexpected Validate error: %v", err)
	}
	if err := (&rules.AxisRestrictionRule{Axis: 5, Op: rules.OpEq}).Validate(); err == nil {
		t.Fatal("expected Validate error for invalid axis")
	}
	if err := (&rules.AxisRestrictionRule{Axis: rules.AxisX, Op: 9}).Validate(); err == nil {
		t.Fatal("expected Validate error for invalid op")
	}
}
