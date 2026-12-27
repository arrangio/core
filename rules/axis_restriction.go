package rules

import (
	"fmt"

	"github.com/arrangio/core/entity"
)

// define the type of comparison
type Operator uint8

const (
	OpEq  Operator = iota // ==
	OpNot                 // !=
	OpLt                  // <
	OpLe                  // <=
	OpGt                  // >
	OpGe                  // >=
)

type AxisRestrictionRule struct {
	Axis   Axis     // target axis value (`AxisX`, `AxisY`, `AxisZ`)
	Op     Operator // comparison operator
	Ref    int64    // reference value to compare against
	Target Selector
}

// `Validate` checks that `Axis` and `Op` are valid enum values
func (r *AxisRestrictionRule) Validate() error {
	if r.Axis > AxisZ {
		return fmt.Errorf("axis restriction Axis %d is invalid", r.Axis)
	}
	if r.Op > OpGe {
		return fmt.Errorf("axis restriction Op %d is invalid", r.Op)
	}
	return nil
}

func (r *AxisRestrictionRule) IsUnary() bool { return true }

func (r *AxisRestrictionRule) Evaluate(subject *entity.Entity, ctx *RuleContext) float64 {
	if !r.Target.Matches(subject) {
		return 0.0
	}

	var val int64
	switch r.Axis {
	case AxisX:
		val = subject.State.Anchor.X
	case AxisY:
		val = subject.State.Anchor.Y
	case AxisZ:
		val = subject.State.Anchor.Z
	default:
		return 0.0
	}

	var matched bool
	switch r.Op {
	case OpEq:
		matched = val == r.Ref
	case OpNot:
		matched = val != r.Ref
	case OpLt:
		matched = val < r.Ref
	case OpLe:
		matched = val <= r.Ref
	case OpGt:
		matched = val > r.Ref
	case OpGe:
		matched = val >= r.Ref
	default:
		return 0.0
	}

	if matched {
		return 0.0
	}

	var diff int64
	switch r.Op {
	case OpEq:
		if val > r.Ref {
			diff = val - r.Ref
		} else {
			diff = r.Ref - val
		}
	case OpNot:
		return 1.0
	case OpLt:
		diff = val - r.Ref + 1
	case OpLe:
		diff = val - r.Ref
	case OpGt:
		diff = r.Ref - val + 1
	case OpGe:
		diff = r.Ref - val
	default:
		return 0.0
	}

	if diff <= 0 {
		return 0.0
	}

	return float64(diff)
}
