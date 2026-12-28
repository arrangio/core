package director

import (
	"math"

	"github.com/arrangio/core/rules"
)

// `ScoreScale` is a fixed-point multiplier with 4 decimal places of precision
const ScoreScale int64 = 10_000

const maxSafeScore = math.MaxInt64 / 1024

// `Score` stores hard and soft constraint violations in fixed-point `ScoreScale` units
type Score struct {
	Hard int64 // sum of mandatory rule violations, 0 means feasible
	Soft int64 // weighted sum of soft rule penalties
}

// `IsFeasible` reports whether all hard rules are satisfied
func (s Score) IsFeasible() bool {
	return s.Hard == 0
}

// `BetterThan` reports whether `s` has strictly lower violation than `other`
func (s Score) BetterThan(other Score) bool {
	if s.Hard != other.Hard {
		return s.Hard < other.Hard
	}
	return s.Soft < other.Soft
}

// `Add` returns the component-wise sum of `s` and `d`
func (s Score) Add(d Score) Score {
	return Score{
		Hard: s.Hard + d.Hard,
		Soft: s.Soft + d.Soft,
	}
}

// `Sub` returns the component-wise difference `s - d`
func (s Score) Sub(d Score) Score {
	return Score{
		Hard: s.Hard - d.Hard,
		Soft: s.Soft - d.Soft,
	}
}

// `HardFloat` converts `Hard` back to unscaled `float64` for logging and SA energy
func (s Score) HardFloat() float64 {
	return float64(s.Hard) / float64(ScoreScale)
}

// `SoftFloat` converts `Soft` back to unscaled `float64` for logging and SA energy
func (s Score) SoftFloat() float64 {
	return float64(s.Soft) / float64(ScoreScale)
}

func scaleToInt64(v float64) int64 {
	if v <= 0 || math.IsNaN(v) {
		return 0
	}
	if math.IsInf(v, 1) {
		return maxSafeScore
	}
	scaled := math.Round(v * float64(ScoreScale))
	if scaled >= float64(maxSafeScore) {
		return maxSafeScore
	}
	return int64(scaled)
}

func sanitizeWeight(w float64) float64 {
	if w < 0 || math.IsNaN(w) || math.IsInf(w, 0) {
		return 0
	}
	return w
}

// `BoundRule` binds a geometry `rules.Rule` to a problem with hardness and weight
type BoundRule struct {
	Rule   rules.Rule
	IsHard bool
	weight float64 // kept private so callers cannot leave it zero by accident
}

// `Hard` creates a mandatory `BoundRule` with default weight 1.0
func Hard(rule rules.Rule) BoundRule {
	return BoundRule{Rule: rule, IsHard: true, weight: 1.0}
}

// `HardWeighted` creates a mandatory `BoundRule` with a custom non-negative `weight`
func HardWeighted(rule rules.Rule, weight float64) BoundRule {
	return BoundRule{Rule: rule, IsHard: true, weight: sanitizeWeight(weight)}
}

// `Soft` creates an optional `BoundRule` with a custom non-negative `weight`
func Soft(rule rules.Rule, weight float64) BoundRule {
	return BoundRule{Rule: rule, IsHard: false, weight: sanitizeWeight(weight)}
}

// `Weight` returns the non-negative rule weight
func (b BoundRule) Weight() float64 {
	return b.weight
}

// `scoreViolation` converts a raw `violation >= 0` into a fixed-point `Score`
func scoreViolation(violation float64, isHard bool, weight float64) Score {
	if violation <= 0 || math.IsNaN(violation) || weight <= 0 {
		return Score{}
	}
	scaled := scaleToInt64(violation * weight)
	if isHard {
		if scaled < 1 {
			scaled = 1
		}
		return Score{Hard: scaled}
	}
	return Score{Soft: scaled}
}

// `EvaluateScore` converts a raw `violation >= 0` into a fixed-point `Score`
func (b BoundRule) EvaluateScore(violation float64) Score {
	return scoreViolation(violation, b.IsHard, b.weight)
}
