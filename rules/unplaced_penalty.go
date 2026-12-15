package rules

import (
	"fmt"
	"math"
)

// `UnplacedPenaltyRule` sets the penalty for each unplaced entity matched by `Target`
type UnplacedPenaltyRule struct {
	Target  Selector
	Penalty float64 // raw penalty per unplaced entity, defaults to 1.0 when 0
	IsHard  bool
	Weight  float64 // rule weight, defaults to 1.0 when 0
}

// `Validate` checks that `Penalty` and `Weight` are finite and non-negative
func (r UnplacedPenaltyRule) Validate() error {
	if math.IsNaN(r.Penalty) || math.IsInf(r.Penalty, 0) || r.Penalty < 0 {
		return fmt.Errorf("unplaced penalty %v must be finite and >= 0", r.Penalty)
	}
	if math.IsNaN(r.Weight) || math.IsInf(r.Weight, 0) || r.Weight < 0 {
		return fmt.Errorf("unplaced weight %v must be finite and >= 0", r.Weight)
	}
	return nil
}

// `EffectivePenalty` returns `Penalty` or `1.0` when `Penalty` is zero
func (r UnplacedPenaltyRule) EffectivePenalty() float64 {
	if r.Penalty == 0 {
		return 1.0
	}
	return r.Penalty
}

// `EffectiveWeight` returns `Weight` or `1.0` when `Weight` is zero
func (r UnplacedPenaltyRule) EffectiveWeight() float64 {
	if r.Weight == 0 {
		return 1.0
	}
	return r.Weight
}

// `EvaluateCount` returns the raw unplaced penalty for `unplaced` entities
func (r UnplacedPenaltyRule) EvaluateCount(unplaced int64) float64 {
	if unplaced <= 0 {
		return 0
	}
	return float64(unplaced) * r.EffectivePenalty()
}
