package rules_test

import (
	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
	"github.com/arrangio/core/rules"
	"github.com/arrangio/core/tags"
	"testing"
)

func TestSeparationRule(t *testing.T) {
	tagA := 10
	tagB := 20

	selectorA := rules.Selector{Mask: tags.NewMask().With(tagA)}
	selectorB := rules.Selector{Mask: tags.NewMask().With(tagB)}

	baseRule := &rules.SeparationRule{
		Target:      selectorA,
		Obstacle:    selectorB,
		MinDistance: 5,
	}

	tests := []struct {
		rule rules.Rule
		tc   RuleTestCase
	}{
		{
			rule: baseRule,
			tc: RuleTestCase{
				Name: "Ignore object with non-matching Selector",
				Subject: entity.TestEntity{
					ID:     1,
					Anchor: geometry.Point64{X: 0, Y: 0, Z: 0},
					Tags:   []int{tagB},
				},
				Neighbors: []entity.TestEntity{
					{
						ID:     2,
						Anchor: geometry.Point64{X: 1, Y: 0, Z: 0},
						Tags:   []int{tagB},
					},
				},
				Expected: 0.0,
			},
		},

		{
			rule: baseRule,
			tc: RuleTestCase{
				Name: "No obstacles in a grid",
				Subject: entity.TestEntity{
					ID:     1,
					Anchor: geometry.Point64{X: 0, Y: 0, Z: 0},
					Tags:   []int{tagA},
				},
				Neighbors: []entity.TestEntity{},
				Expected:  0.0,
			},
		},

		{
			rule: baseRule,
			tc: RuleTestCase{
				Name: "Obstacle is exactly `MinDistance` far away",
				Subject: entity.TestEntity{
					ID:     1,
					Anchor: geometry.Point64{X: 0, Y: 0, Z: 0},
					W:      2, H: 2, D: 2,
					Tags: []int{tagA},
				},
				Neighbors: []entity.TestEntity{
					{
						ID:     2,
						Anchor: geometry.Point64{X: 7, Y: 0, Z: 0},
						W:      2, H: 2, D: 2,
						Tags: []int{tagB},
					},
				},
				Expected: 0.0,
			},
		},

		{
			rule: baseRule,
			tc: RuleTestCase{
				Name: "Obstacle is inside separation zone (dist=2, min=5) -> violation 3.0",
				Subject: entity.TestEntity{
					ID:     1,
					Anchor: geometry.Point64{X: 0, Y: 0, Z: 0},
					W:      2, H: 2, D: 2,
					Tags: []int{tagA},
				},
				Neighbors: []entity.TestEntity{
					{
						ID:     2,
						Anchor: geometry.Point64{X: 4, Y: 0, Z: 0},
						W:      2, H: 2, D: 2,
						Tags: []int{tagB},
					},
				},
				Expected: 3.0,
			},
		},

		{
			rule: baseRule,
			tc: RuleTestCase{
				Name: "Obstacle overlaps or touches -> violation 5.0",
				Subject: entity.TestEntity{
					ID:     1,
					Anchor: geometry.Point64{X: 0, Y: 0, Z: 0},
					W:      2, H: 2, D: 2,
					Tags: []int{tagA},
				},
				Neighbors: []entity.TestEntity{
					{
						ID:     2,
						Anchor: geometry.Point64{X: 1, Y: 0, Z: 0},
						W:      2, H: 2, D: 2,
						Tags: []int{tagB},
					},
				},
				Expected: 5.0,
			},
		},
	}

	for _, entry := range tests {
		RunRuleTest(t, entry.rule, entry.tc)
	}
}

func TestSeparationRuleValidateAndZero(t *testing.T) {
	sep := &rules.SeparationRule{Target: rules.Selector{MatchAny: true}, Obstacle: rules.Selector{MatchAny: true}, MinDistance: 5}
	if sep.MaxInfluenceRadius() != 5 {
		t.Fatalf("SeparationRule.MaxInfluenceRadius() = %d, want 5", sep.MaxInfluenceRadius())
	}
	RunRuleTest(t, &rules.SeparationRule{Target: rules.Selector{MatchAny: true}, MinDistance: 0}, RuleTestCase{
		Name:     "MinDistance 0",
		Subject:  entity.TestEntity{ID: 1},
		Expected: 0.0,
	})
	if err := sep.Validate(); err != nil {
		t.Fatalf("unexpected Validate error: %v", err)
	}
	if err := (&rules.SeparationRule{MinDistance: -1}).Validate(); err == nil {
		t.Fatal("expected SeparationRule Validate error")
	}
}
