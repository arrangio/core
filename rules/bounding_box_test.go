package rules_test

import (
	"math"
	"testing"

	"github.com/arrangio/core/geometry"
	"github.com/arrangio/core/rules"
)

type stubBBoxEval struct{ val float64 }

func (s stubBBoxEval) EvaluateBox(_, _ geometry.Point64) float64 { return s.val }

func TestBoundingBoxRuleValidationAxesAndModes(t *testing.T) {
	if err := (rules.BoundingBoxRule{Axes: 0x08}).Validate(); err == nil {
		t.Fatal("expected error for extra Axes bits")
	}
	if err := (rules.BoundingBoxRule{Mode: 99}).Validate(); err == nil {
		t.Fatal("expected error for invalid Mode")
	}
	if err := (rules.BoundingBoxRule{HasMaxLimit: true, MaxLimit: -1}).Validate(); err == nil {
		t.Fatal("expected error for negative MaxLimit")
	}
	if err := (rules.BoundingBoxRule{Weight: math.NaN()}).Validate(); err == nil {
		t.Fatal("expected error for NaN Weight")
	}
	if err := (rules.BoundingBoxRule{Axes: rules.BBoxAxesXY, Mode: rules.BBoxAreaXY, HasMaxLimit: true, MaxLimit: 10}).Validate(); err != nil {
		t.Fatalf("unexpected Validate error: %v", err)
	}

	if got := (rules.BoundingBoxRule{}).EffectiveWeight(); got != 1.0 {
		t.Fatalf("EffectiveWeight() = %v, want 1.0", got)
	}
	if got := (rules.BoundingBoxRule{Weight: 2.5}).EffectiveWeight(); got != 2.5 {
		t.Fatalf("EffectiveWeight() = %v, want 2.5", got)
	}

	// BBoxAreaXY must NOT enable Z tracking
	if got := (rules.BoundingBoxRule{Mode: rules.BBoxAreaXY}).NormalizedAxes(); got != rules.BBoxAxesXY {
		t.Fatalf("BBoxAreaXY NormalizedAxes = 0x%x, want BBoxAxesXY (0x%x)", got, rules.BBoxAxesXY)
	}
	if got := (rules.BoundingBoxRule{Mode: rules.BBoxAreaXY, Axes: rules.BBoxAxisZ}).NormalizedAxes(); got != rules.BBoxAxesXY {
		t.Fatalf("BBoxAreaXY with Z should return BBoxAxesXY, got 0x%x", got)
	}
	if got := (rules.BoundingBoxRule{Mode: rules.BBoxVolume, Axes: rules.BBoxAxisX}).NormalizedAxes(); got != rules.BBoxAxesXYZ {
		t.Fatalf("BBoxVolume should return BBoxAxesXYZ, got 0x%x", got)
	}
	if got := (rules.BoundingBoxRule{Mode: rules.BBoxSumSpans}).NormalizedAxes(); got != rules.BBoxAxesXYZ {
		t.Fatalf("default NormalizedAxes should return BBoxAxesXYZ, got 0x%x", got)
	}

	lo := geometry.Point64{X: 1, Y: 2, Z: 3}
	hi := geometry.Point64{X: 5, Y: 8, Z: 13} // spans: 4, 6, 10
	if got := (rules.BoundingBoxRule{Mode: rules.BBoxSumSpans}).EvaluateBox(lo, hi); got != 20 {
		t.Fatalf("BBoxSumSpans = %v, want 20", got)
	}
	if got := (rules.BoundingBoxRule{Mode: rules.BBoxMaxSpan, Axes: rules.BBoxAxesXY}).EvaluateBox(lo, hi); got != 6 {
		t.Fatalf("BBoxMaxSpan(XY) = %v, want 6", got)
	}
	if got := (rules.BoundingBoxRule{Mode: rules.BBoxAreaXY}).EvaluateBox(lo, hi); got != 24 {
		t.Fatalf("BBoxAreaXY = %v, want 24", got)
	}
	if got := (rules.BoundingBoxRule{Mode: rules.BBoxVolume}).EvaluateBox(lo, hi); got != 240 {
		t.Fatalf("BBoxVolume = %v, want 240", got)
	}
	if got := (rules.BoundingBoxRule{Mode: rules.BBoxVolume, HasMaxLimit: true, MaxLimit: 200}).EvaluateBox(lo, hi); got != 40 {
		t.Fatalf("BBoxVolume with MaxLimit = %v, want 40", got)
	}
	if got := (rules.BoundingBoxRule{Mode: rules.BBoxVolume, HasMaxLimit: true, MaxLimit: 300}).EvaluateBox(lo, hi); got != 0 {
		t.Fatalf("BBoxVolume under MaxLimit = %v, want 0", got)
	}
	if got := (rules.BoundingBoxRule{Eval: stubBBoxEval{val: 7}}).EvaluateBox(lo, hi); got != 7 {
		t.Fatalf("custom BBoxEvaluator = %v, want 7", got)
	}
	if got := (rules.BoundingBoxRule{Eval: stubBBoxEval{val: math.NaN()}}).EvaluateBox(lo, hi); got != 0 {
		t.Fatalf("NaN BBoxEvaluator = %v, want 0", got)
	}
}
