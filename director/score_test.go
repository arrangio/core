package director_test

import (
	"math"
	"testing"

	"github.com/arrangio/core/director"
)

func TestScore(t *testing.T) {
	t.Run("feasibility and ordering", func(t *testing.T) {
		feasibleHighSoft := director.Score{Hard: 0, Soft: 500_000}
		feasibleLowSoft := director.Score{Hard: 0, Soft: 10_000}
		infeasible := director.Score{Hard: 1, Soft: 0}

		if !feasibleHighSoft.IsFeasible() || infeasible.IsFeasible() {
			t.Fatalf("unexpected IsFeasible results")
		}
		if !feasibleHighSoft.BetterThan(infeasible) {
			t.Errorf("feasible score must always beat infeasible score")
		}
		if !feasibleLowSoft.BetterThan(feasibleHighSoft) {
			t.Errorf("lower soft must win when hard is equal")
		}
		if infeasible.BetterThan(infeasible) {
			t.Errorf("equal scores must not be strictly better")
		}
	})

	t.Run("arithmetic and float conversion", func(t *testing.T) {
		a := director.Score{Hard: 20_000, Soft: 5_000}
		b := director.Score{Hard: 10_000, Soft: 2_500}

		sum := a.Add(b)
		if sum != (director.Score{Hard: 30_000, Soft: 7_500}) {
			t.Errorf("unexpected Add result: %+v", sum)
		}
		diff := sum.Sub(b)
		if diff != a {
			t.Errorf("unexpected Sub result: %+v", diff)
		}
		if math.Abs(a.HardFloat()-2.0) > 1e-9 || math.Abs(a.SoftFloat()-0.5) > 1e-9 {
			t.Errorf("unexpected float conversion: hard=%f soft=%f", a.HardFloat(), a.SoftFloat())
		}
	})
}

func TestBoundRule_EvaluateScore(t *testing.T) {
	hardRule := director.Hard(nil)
	softRule := director.Soft(nil, 2.0)

	if got := hardRule.EvaluateScore(0); got != (director.Score{}) {
		t.Errorf("zero violation must give zero score, got %+v", got)
	}
	if got := hardRule.EvaluateScore(-5); got != (director.Score{}) {
		t.Errorf("negative violation must give zero score, got %+v", got)
	}
	if got := hardRule.EvaluateScore(math.NaN()); got != (director.Score{}) {
		t.Errorf("NaN violation must give zero score, got %+v", got)
	}
	if got := hardRule.EvaluateScore(1e-9); got.Hard != 1 || got.Soft != 0 {
		t.Errorf("tiny positive hard violation must give Hard=1, got %+v", got)
	}
	if got := hardRule.EvaluateScore(0.5); got.Hard != 5_000 || got.Soft != 0 {
		t.Errorf("fractional hard violation 0.5 must give Hard=5000, got %+v", got)
	}
	if got := hardRule.EvaluateScore(math.Inf(1)); got.Hard <= 0 {
		t.Errorf("+Inf violation must clamp to positive Hard, got %+v", got)
	}
	if got := softRule.EvaluateScore(0.25); got.Hard != 0 || got.Soft != 5_000 {
		t.Errorf("soft violation 0.25 * 2.0 must give Soft=5000, got %+v", got)
	}
	if got := director.Soft(nil, -3.0); got.Weight() != 0 {
		t.Errorf("negative weight must sanitize to 0, got %f", got.Weight())
	}
}

func TestScoreInfWeightAndSaturatedSum(t *testing.T) {
	if got := director.Soft(nil, math.Inf(1)); got.Weight() != 0 {
		t.Fatalf("+Inf soft weight sanitized to %v, want 0", got.Weight())
	}
	if got := director.HardWeighted(nil, math.Inf(1)); got.Weight() != 0 {
		t.Fatalf("+Inf hard weight sanitized to %v, want 0", got.Weight())
	}

	huge := director.Hard(nil).EvaluateScore(math.Inf(1))
	sum := huge.Add(huge).Add(huge).Add(huge)
	if sum.Hard <= 0 {
		t.Fatalf("sum of 4 saturated scores overflowed: %+v", sum)
	}
	if !huge.BetterThan(sum) {
		t.Fatalf("expected %+v better than %+v", huge, sum)
	}
}
