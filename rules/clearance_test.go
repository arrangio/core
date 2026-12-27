package rules_test

import (
	"testing"

	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
	"github.com/arrangio/core/rules"
	"github.com/arrangio/core/tags"
)

func TestClearanceRule(t *testing.T) {
	tagA := 10
	tagB := 20
	tagC := 30

	tests := []struct {
		rule rules.Rule
		tc   RuleTestCase
	}{
		{
			rule: &rules.ClearanceRule{
				Target:   rules.Selector{Mask: tags.NewMask().With(tagA)},
				Obstacle: rules.Selector{MatchAny: true},
				Padding:  geometry.Point64{X: 5, Y: 5, Z: 5},
			},
			tc: RuleTestCase{
				Name: "Subject does not match Target selector -> violation 0.0",
				Subject: entity.TestEntity{
					ID:     1,
					Anchor: geometry.Point64{X: 0, Y: 0, Z: 0},
					W:      2, H: 2, D: 2,
					Tags: []int{tagC},
				},
				Neighbors: []entity.TestEntity{
					{
						ID:     2,
						Anchor: geometry.Point64{X: 1, Y: 0, Z: 0},
						W:      2, H: 2, D: 2,
					},
				},
				Expected: 0.0,
			},
		},
		{
			rule: &rules.ClearanceRule{
				Target:   rules.Selector{MatchAny: true},
				Obstacle: rules.Selector{MatchAny: true},
				Padding:  geometry.Point64{X: 5, Y: 5, Z: 5},
			},
			tc: RuleTestCase{
				Name: "Obstacle is outside clearance zone -> violation 0.0",
				Subject: entity.TestEntity{
					ID:     1,
					Anchor: geometry.Point64{X: 0, Y: 0, Z: 0},
					W:      2, H: 2, D: 2,
				},
				Neighbors: []entity.TestEntity{
					{
						ID:     2,
						Anchor: geometry.Point64{X: 10, Y: 0, Z: 0},
						W:      2, H: 2, D: 2,
					},
				},
				Expected: 0.0,
			},
		},
		{
			rule: &rules.ClearanceRule{
				Target:   rules.Selector{MatchAny: true},
				Obstacle: rules.Selector{MatchAny: true},
				Padding:  geometry.Point64{X: 5, Y: 5, Z: 5},
			},
			tc: RuleTestCase{
				Name: "Obstacle touches boundary of clearance zone -> violation 0.0",
				Subject: entity.TestEntity{
					ID:     1,
					Anchor: geometry.Point64{X: 0, Y: 0, Z: 0},
					W:      2, H: 2, D: 2,
				},
				Neighbors: []entity.TestEntity{
					{
						ID:     2,
						Anchor: geometry.Point64{X: 7, Y: 0, Z: 0},
						W:      2, H: 2, D: 2,
					},
				},
				Expected: 0.0,
			},
		},
		{
			rule: &rules.ClearanceRule{
				Target:   rules.Selector{MatchAny: true},
				Obstacle: rules.Selector{MatchAny: true},
				Padding:  geometry.Point64{X: 5, Y: 5, Z: 5},
			},
			tc: RuleTestCase{
				Name: "Obstacle protrudes into clearance zone by 2 units -> violation 2.0",
				Subject: entity.TestEntity{
					ID:     1,
					Anchor: geometry.Point64{X: 0, Y: 0, Z: 0},
					W:      2, H: 2, D: 2,
				},
				Neighbors: []entity.TestEntity{
					{
						ID:     2,
						Anchor: geometry.Point64{X: 5, Y: 0, Z: 0},
						W:      2, H: 2, D: 2,
					},
				},
				Expected: 2.0,
			},
		},
		{
			rule: &rules.ClearanceRule{
				Target:   rules.Selector{MatchAny: true},
				Obstacle: rules.Selector{Mask: tags.NewMask().With(tagB)},
				Padding:  geometry.Point64{X: 5, Y: 5, Z: 5},
			},
			tc: RuleTestCase{
				Name: "Ignore neighbors that do not match Obstacle selector",
				Subject: entity.TestEntity{
					ID:     1,
					Anchor: geometry.Point64{X: 0, Y: 0, Z: 0},
					W:      2, H: 2, D: 2,
				},
				Neighbors: []entity.TestEntity{
					{
						ID:     2,
						Anchor: geometry.Point64{X: 1, Y: 0, Z: 0},
						W:      2, H: 2, D: 2,
						Tags: []int{tagC},
					},
				},
				Expected: 0.0,
			},
		},
		{
			rule: &rules.ClearanceRule{
				Target:   rules.Selector{MatchAny: true},
				Obstacle: rules.Selector{MatchAny: true},
				Padding:  geometry.Point64{X: 5, Y: 5, Z: 5},
			},
			tc: RuleTestCase{
				Name: "Rule ignores self match",
				Subject: entity.TestEntity{
					ID:     1,
					Anchor: geometry.Point64{X: 0, Y: 0, Z: 0},
					W:      2, H: 2, D: 2,
				},
				Neighbors: []entity.TestEntity{
					{
						ID:     1,
						Anchor: geometry.Point64{X: 0, Y: 0, Z: 0},
						W:      2, H: 2, D: 2,
					},
				},
				Expected: 0.0,
			},
		},
	}

	for _, entry := range tests {
		RunRuleTest(t, entry.rule, entry.tc)
	}
}

func TestClearanceRuleValidate(t *testing.T) {
	cl := &rules.ClearanceRule{Target: rules.Selector{MatchAny: true}, Obstacle: rules.Selector{MatchAny: true}, Padding: geometry.Point64{X: 1, Y: 3, Z: 2}}
	if cl.MaxInfluenceRadius() != 3 {
		t.Fatalf("ClearanceRule.MaxInfluenceRadius() = %d, want 3", cl.MaxInfluenceRadius())
	}
	if err := cl.Validate(); err != nil {
		t.Fatalf("unexpected Validate error: %v", err)
	}
	if err := (&rules.ClearanceRule{Padding: geometry.Point64{Z: -1}}).Validate(); err == nil {
		t.Fatal("expected ClearanceRule Validate error")
	}
}
