package rules_test

import (
	"math"
	"testing"

	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
	"github.com/arrangio/core/rules"
	"github.com/arrangio/core/tags"
)

func TestOrientationRule(t *testing.T) {
	tagTarget := 1
	tagOther := 10

	targetSelector := rules.Selector{Mask: tags.NewMask().With(tagTarget)}

	defaultFacings := &geometry.Facings{
		"front": {X: 0, Y: 1, Z: 0},
	}

	tests := []struct {
		rule rules.Rule
		tc   RuleTestCase
	}{
		// non-matching selector
		{
			rule: &rules.OrientationRule{
				Target:       targetSelector,
				Marker:       "front",
				TargetVector: geometry.Point64{X: 0, Y: 1, Z: 0},
			},
			tc: RuleTestCase{
				Name: "Selector ignores non-matching entity -> 0.0",
				Subject: entity.TestEntity{
					ID:      1,
					Tags:    []int{tagOther},
					Facings: defaultFacings,
				},
				Expected: 0.0,
			},
		},

		// missing marker on matched entity
		{
			rule: &rules.OrientationRule{
				Target:       targetSelector,
				Marker:       "side", // no such marker
				TargetVector: geometry.Point64{X: 0, Y: 1, Z: 0},
			},
			tc: RuleTestCase{
				Name: "Missing marker -> 0.0",
				Subject: entity.TestEntity{
					ID:      1,
					Tags:    []int{tagTarget},
					Facings: defaultFacings,
				},
				Expected: 0.0,
			},
		},

		// perfect match
		{
			rule: &rules.OrientationRule{
				Target:       targetSelector,
				Marker:       "front",
				TargetVector: geometry.Point64{X: 0, Y: 1, Z: 0},
			},
			tc: RuleTestCase{
				Name: "Perfect match: front looks at +Y (cos 0° -> violation 0.0)",
				Subject: entity.TestEntity{
					ID:      1,
					Tags:    []int{tagTarget},
					Facings: defaultFacings,
				},
				Expected: 0.0,
			},
		},

		// looks at perpendicular direction
		{
			rule: &rules.OrientationRule{
				Target:       targetSelector,
				Marker:       "front",
				TargetVector: geometry.Point64{X: 1, Y: 0, Z: 0},
			},
			tc: RuleTestCase{
				Name: "Looks perpendicularly: front looks at +X (cos 90° -> violation 0.5)",
				Subject: entity.TestEntity{
					ID:      1,
					Tags:    []int{tagTarget},
					Facings: defaultFacings,
				},
				Expected: 0.5,
			},
		},

		// looks at opposite direction
		{
			rule: &rules.OrientationRule{
				Target:       targetSelector,
				Marker:       "front",
				TargetVector: geometry.Point64{X: 0, Y: -1, Z: 0},
			},
			tc: RuleTestCase{
				Name: "Looks at opposite direction: front looks at -Y (cos 180° -> violation 1.0)",
				Subject: entity.TestEntity{
					ID:      1,
					Tags:    []int{tagTarget},
					Facings: defaultFacings,
				},
				Expected: 1.0,
			},
		},
	}

	for _, entry := range tests {
		RunRuleTest(t, entry.rule, entry.tc)
	}
}

func TestOrientationRuleLargeVectorsAndValidate(t *testing.T) {
	facings := &geometry.Facings{"front": {X: -1, Y: 0, Z: 0}}
	def := entity.NewEntityDef(false, geometry.RotNone, nil, geometry.Box{W: 1, H: 1, D: 1}, facings)
	e := entity.NewEntity(def, 1, tags.NewMask(), geometry.Point64{})

	// `1 << 32` used to overflow int64 squared to 0 and falsely return violation 0.0
	r1 := &rules.OrientationRule{
		Target:       rules.Selector{MatchAny: true},
		Marker:       "front",
		TargetVector: geometry.Point64{X: 1 << 32, Y: 0, Z: 0},
	}
	if got := r1.Evaluate(e, nil); math.Abs(got-1.0) > 1e-9 {
		t.Fatalf("large TargetVector (1<<32) got %v, want 1.0", got)
	}

	// `3_100_000_000` squared used to become negative int64 -> NaN
	r2 := &rules.OrientationRule{
		Target:       rules.Selector{MatchAny: true},
		Marker:       "front",
		TargetVector: geometry.Point64{X: 3_100_000_000, Y: 0, Z: 0},
	}
	if got := r2.Evaluate(e, nil); math.IsNaN(got) || math.Abs(got-1.0) > 1e-9 {
		t.Fatalf("large TargetVector (3.1e9) got %v, want 1.0", got)
	}

	// 3D diagonal vector check so all components contribute
	diagFacings := &geometry.Facings{"front": {X: 1, Y: 1, Z: 1}}
	diagDef := entity.NewEntityDef(false, geometry.RotNone, nil, geometry.Box{W: 1, H: 1, D: 1}, diagFacings)
	diagEnt := entity.NewEntity(diagDef, 2, tags.NewMask(), geometry.Point64{})
	rDiag := &rules.OrientationRule{
		Target:       rules.Selector{MatchAny: true},
		Marker:       "front",
		TargetVector: geometry.Point64{X: 1, Y: 1, Z: 1},
	}
	if got := rDiag.Evaluate(diagEnt, nil); math.Abs(got) > 1e-9 {
		t.Fatalf("3D diagonal perfect match got %v, want 0.0", got)
	}

	if err := r1.Validate(); err != nil {
		t.Fatalf("unexpected Validate error: %v", err)
	}
	if err := (&rules.OrientationRule{Marker: "", TargetVector: geometry.Point64{X: 1}}).Validate(); err == nil {
		t.Fatal("expected Validate error for empty marker")
	}
	if err := (&rules.OrientationRule{Marker: "front", TargetVector: geometry.Point64{}}).Validate(); err == nil {
		t.Fatal("expected Validate error for zero TargetVector")
	}
	if !r1.IsUnary() {
		t.Fatal("OrientationRule.IsUnary() should be true")
	}
}
