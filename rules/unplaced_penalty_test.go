package rules_test

import (
	"math"
	"testing"

	"github.com/arrangio/core/rules"
)

func TestUnplacedPenaltyRuleValidationAndEvaluation(t *testing.T) {
	for i, r := range []rules.UnplacedPenaltyRule{
		{Penalty: -1}, {Penalty: math.NaN()}, {Weight: -1}, {Weight: math.Inf(1)},
	} {
		if err := r.Validate(); err == nil {
			t.Errorf("UnplacedPenaltyRule[%d] %+v: expected Validate error", i, r)
		}
	}
	up := rules.UnplacedPenaltyRule{}
	if err := up.Validate(); err != nil {
		t.Fatalf("unexpected UnplacedPenaltyRule Validate error: %v", err)
	}
	if up.EffectivePenalty() != 1.0 || up.EffectiveWeight() != 1.0 {
		t.Fatal("UnplacedPenaltyRule defaults should be 1.0")
	}
	if up.EvaluateCount(0) != 0 || up.EvaluateCount(-2) != 0 || up.EvaluateCount(3) != 3 {
		t.Fatal("UnplacedPenaltyRule EvaluateCount mismatch")
	}
	up.Penalty = 2.5
	up.Weight = 4
	if up.EffectivePenalty() != 2.5 || up.EffectiveWeight() != 4 || up.EvaluateCount(4) != 10 {
		t.Fatal("UnplacedPenaltyRule explicit values mismatch")
	}
}
