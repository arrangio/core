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
	Axis   uint8    // target axis value ('X', 'Y', 'Z')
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
		diff = val - (r.Ref - 1)
	case OpLe:
		diff = val - r.Ref
	case OpGt:
		diff = (r.Ref + 1) - val
	case OpGe:
		diff = r.Ref - val
	}

	if diff <= 0 {
		return 0.0
	}

	return float64(diff)
}

func (r *AxisRestrictionRule) ComputeForce(subject *entity.Entity, forceCtx *ForceContext) ForceAccum {
	var accum ForceAccum

	if !r.Target.Matches(subject) {
		return accum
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
		return accum
	}

	var push int64
	switch r.Op {
	case OpEq:
		if val != r.Ref {
			push = r.Ref - val
		}
	case OpNot:
		if val == r.Ref {
			if subject.ID&1 == 0 {
				push = 1
			} else {
				push = -1
			}
		}
	case OpLt:
		if val >= r.Ref {
			push = (r.Ref - 1) - val
		}
	case OpLe:
		if val > r.Ref {
			push = r.Ref - val
		}
	case OpGt:
		if val <= r.Ref {
			push = (r.Ref + 1) - val
		}
	case OpGe:
		if val < r.Ref {
			push = r.Ref - val
		}
	}

	if push != 0 {
		accum.Penalty = AbsI64(push)
		switch r.Axis {
		case AxisX:
			accum.DX = push
		case AxisY:
			accum.DY = push
		case AxisZ:
			accum.DZ = push
		}
	}
	return accum
}
