package rules_test

import (
	"math"
	"testing"

	"github.com/arrangio/core/rules"
)

func TestZoneLoadRuleValidationAndEvaluation(t *testing.T) {
	badZL := []rules.ZoneLoadRule{
		{HasMinCount: true, MinCount: -1},
		{HasMaxCount: true, MaxCount: -1},
		{HasMinCount: true, MinCount: 5, HasMaxCount: true, MaxCount: 2},
		{HasMinProp: true, PropIndex: -1},
		{HasMaxProp: true, PropIndex: -1},
		{HasMinProp: true, PropIndex: 0, MinProp: math.NaN()},
		{HasMaxProp: true, PropIndex: 0, MaxProp: math.Inf(1)},
		{HasMinProp: true, HasMaxProp: true, PropIndex: 0, MinProp: 10, MaxProp: 5},
		{ActiveZonePenalty: -1},
		{Weight: -1},
		{ActiveWeight: -1},
	}
	for i, r := range badZL {
		if err := r.Validate(); err == nil {
			t.Errorf("ZoneLoadRule[%d] %+v: expected Validate error", i, r)
		}
	}

	zl := rules.ZoneLoadRule{
		PropIndex:   0,
		HasMinCount: true, MinCount: 2,
		HasMaxCount: true, MaxCount: 5,
		HasMinProp: true, MinProp: 10,
		HasMaxProp: true, MaxProp: 20,
	}
	if err := zl.Validate(); err != nil {
		t.Fatalf("unexpected ZoneLoadRule Validate error: %v", err)
	}
	if zl.EffectiveWeight() != 1.0 || zl.EffectiveActiveWeight() != 1.0 {
		t.Fatal("default weights should be 1.0")
	}
	zl.Weight = 3
	zl.ActiveWeight = 4
	if zl.EffectiveWeight() != 3 || zl.EffectiveActiveWeight() != 4 {
		t.Fatal("explicit weights mismatch")
	}
	if got := zl.EvaluateCount(0); got != 2 {
		t.Fatalf("EvaluateCount(0) = %v, want 2", got)
	}
	if got := zl.EvaluateCount(8); got != 3 {
		t.Fatalf("EvaluateCount(8) = %v, want 3", got)
	}
	if got := zl.EvaluateCount(3); got != 0 {
		t.Fatalf("EvaluateCount(3) = %v, want 0", got)
	}
	if got := zl.EvaluateProp(4); got != 6 {
		t.Fatalf("EvaluateProp(4) = %v, want 6", got)
	}
	if got := zl.EvaluateProp(25); got != 5 {
		t.Fatalf("EvaluateProp(25) = %v, want 5", got)
	}
	if got := zl.EvaluateProp(15); got != 0 {
		t.Fatalf("EvaluateProp(15) = %v, want 0", got)
	}
}
