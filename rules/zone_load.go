package rules

import (
	"fmt"
	"math"
)

// `ZoneLoadRule` sets count limits, property sum limits, and active-zone penalty for zones matched by `ZoneSelector`
type ZoneLoadRule struct {
	Target            Selector
	ZoneSelector      Selector
	PropIndex         int // index into `EntityDef.Props`, or `< 0` when unused
	MinCount          int32
	HasMinCount       bool
	MaxCount          int32
	HasMaxCount       bool
	MinProp           float64
	HasMinProp        bool
	MaxProp           float64
	HasMaxProp        bool
	ActiveZonePenalty float64 // soft penalty per zone with `count > 0`
	IsHard            bool    // applies to count and property limits
	Weight            float64 // defaults to 1.0 when 0
	ActiveWeight      float64 // soft weight for `ActiveZonePenalty`, defaults to 1.0 when 0
}

// `Validate` checks count bounds, property bounds, and weights
func (r ZoneLoadRule) Validate() error {
	if r.HasMinCount && r.MinCount < 0 {
		return fmt.Errorf("zone load MinCount %d cannot be negative", r.MinCount)
	}
	if r.HasMaxCount && r.MaxCount < 0 {
		return fmt.Errorf("zone load MaxCount %d cannot be negative", r.MaxCount)
	}
	if r.HasMinCount && r.HasMaxCount && r.MinCount > r.MaxCount {
		return fmt.Errorf("zone load MinCount %d exceeds MaxCount %d", r.MinCount, r.MaxCount)
	}
	if (r.HasMinProp || r.HasMaxProp) && r.PropIndex < 0 {
		return fmt.Errorf("zone load PropIndex %d must be >= 0 when property bounds are enabled", r.PropIndex)
	}
	if r.HasMinProp && (math.IsNaN(r.MinProp) || math.IsInf(r.MinProp, 0)) {
		return fmt.Errorf("zone load MinProp %v must be finite", r.MinProp)
	}
	if r.HasMaxProp && (math.IsNaN(r.MaxProp) || math.IsInf(r.MaxProp, 0)) {
		return fmt.Errorf("zone load MaxProp %v must be finite", r.MaxProp)
	}
	if r.HasMinProp && r.HasMaxProp && r.MinProp > r.MaxProp {
		return fmt.Errorf("zone load MinProp %v exceeds MaxProp %v", r.MinProp, r.MaxProp)
	}
	if math.IsNaN(r.ActiveZonePenalty) || math.IsInf(r.ActiveZonePenalty, 0) || r.ActiveZonePenalty < 0 {
		return fmt.Errorf("zone load ActiveZonePenalty %v must be finite and >= 0", r.ActiveZonePenalty)
	}
	if math.IsNaN(r.Weight) || math.IsInf(r.Weight, 0) || r.Weight < 0 {
		return fmt.Errorf("zone load Weight %v must be finite and >= 0", r.Weight)
	}
	if math.IsNaN(r.ActiveWeight) || math.IsInf(r.ActiveWeight, 0) || r.ActiveWeight < 0 {
		return fmt.Errorf("zone load ActiveWeight %v must be finite and >= 0", r.ActiveWeight)
	}
	return nil
}

// `EffectiveWeight` returns `Weight` or `1.0` when `Weight` is zero
func (r ZoneLoadRule) EffectiveWeight() float64 {
	if r.Weight == 0 {
		return 1.0
	}
	return r.Weight
}

// `EffectiveActiveWeight` returns `ActiveWeight` or `1.0` when `ActiveWeight` is zero
func (r ZoneLoadRule) EffectiveActiveWeight() float64 {
	if r.ActiveWeight == 0 {
		return 1.0
	}
	return r.ActiveWeight
}

// `EvaluateCount` returns how far `count` is outside `[MinCount, MaxCount]`
func (r ZoneLoadRule) EvaluateCount(count int32) float64 {
	var violation float64
	if r.HasMinCount && count < r.MinCount {
		violation += float64(r.MinCount - count)
	}
	if r.HasMaxCount && count > r.MaxCount {
		violation += float64(count - r.MaxCount)
	}
	return violation
}

// `EvaluateProp` returns how far `propSum` is outside `[MinProp, MaxProp]`
func (r ZoneLoadRule) EvaluateProp(propSum float64) float64 {
	var violation float64
	if r.HasMinProp && propSum < r.MinProp {
		violation += r.MinProp - propSum
	}
	if r.HasMaxProp && propSum > r.MaxProp {
		violation += propSum - r.MaxProp
	}
	return violation
}
