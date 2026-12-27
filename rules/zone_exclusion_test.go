package rules_test

import (
	"testing"

	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
	"github.com/arrangio/core/rules"
	"github.com/arrangio/core/tags"
	"github.com/arrangio/core/zones"
)

func TestZoneExclusionRule(t *testing.T) {
	tagA := 1
	tagB := 2

	t.Run("Geometry", func(t *testing.T) {
		rule := &rules.ZoneExclusionRule{
			Target: rules.Selector{MatchAny: true},
			Zone:   rules.Selector{MatchAny: true},
		}

		tests := []RuleTestCase{
			{
				Name:    "No zones in grid -> 0.0",
				Subject: entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}},
				Zones:   []zones.TestZone{},
				Expected: 0.0,
			},
			{
				Name:    "Subject outside zone (separated) -> 0.0",
				Subject: entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}},
				Zones: []zones.TestZone{
					{ID: 10, Anchor: geometry.Point64{X: 5, Y: 0, Z: 0}, W: 3, H: 3, D: 3},
				},
				Expected: 0.0,
			},
			{
				Name:    "Subject touching zone boundary (no overlap) -> 0.0",
				Subject: entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}, W: 2, H: 2, D: 2},
				Zones: []zones.TestZone{
					{ID: 10, Anchor: geometry.Point64{X: 2, Y: 0, Z: 0}, W: 2, H: 2, D: 2},
				},
				Expected: 0.0,
			},
			{
				Name:    "Subject overlaps zone (depth 1) -> 1.0",
				Subject: entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}},
				Zones: []zones.TestZone{
					{ID: 10, Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}, W: 3, H: 3, D: 3},
				},
				Expected: 1.0,
			},
			{
				Name:    "Deep overlap with zone (depth 2 > shallow 1) -> 2.0",
				Subject: entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}, W: 3, H: 3, D: 3},
				Zones: []zones.TestZone{
					{ID: 10, Anchor: geometry.Point64{X: 1, Y: 0, Z: 0}, W: 3, H: 3, D: 3},
				},
				Expected: 2.0,
			},
			{
				Name:    "Multiple zones: only one overlaps -> 1.0",
				Subject: entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}},
				Zones: []zones.TestZone{
					{ID: 10, Anchor: geometry.Point64{X: 50, Y: 50, Z: 50}, W: 3, H: 3, D: 3}, // far away
					{ID: 11, Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}, W: 3, H: 3, D: 3},   // overlaps
				},
				Expected: 1.0,
			},
		}

		for _, tc := range tests {
			RunRuleTest(t, rule, tc)
		}
	})

	t.Run("Selectors", func(t *testing.T) {
		tests := []struct {
			rule rules.Rule
			tc   RuleTestCase
		}{
			{
				rule: &rules.ZoneExclusionRule{
					Target: rules.Selector{Mask: tags.NewMask().With(tagA)},
					Zone:   rules.Selector{MatchAny: true},
				},
				tc: RuleTestCase{
					Name:    "Subject tag mismatch -> ignore rule (violation 0.0)",
					Subject: entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}, Tags: []int{tagB}},
					Zones: []zones.TestZone{
						{ID: 10, Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}, W: 3, H: 3, D: 3},
					},
					Expected: 0.0,
				},
			},
			{
				rule: &rules.ZoneExclusionRule{
					Target: rules.Selector{MatchAny: true},
					Zone:   rules.Selector{Mask: tags.NewMask().With(tagA)},
				},
				tc: RuleTestCase{
					Name:    "Zone tag mismatch -> ignore zone (violation 0.0)",
					Subject: entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}},
					Zones: []zones.TestZone{
						{ID: 10, Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}, W: 3, H: 3, D: 3, Tags: []int{tagB}},
					},
					Expected: 0.0,
				},
			},
			{
				rule: &rules.ZoneExclusionRule{
					Target: rules.Selector{MatchAny: true},
					Zone:   rules.Selector{Mask: tags.NewMask().With(tagA)},
				},
				tc: RuleTestCase{
					Name:    "Zone tag match -> collision detected (violation 1.0)",
					Subject: entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}},
					Zones: []zones.TestZone{
						{ID: 10, Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}, W: 3, H: 3, D: 3, Tags: []int{tagA}},
					},
					Expected: 1.0,
				},
			},
			{
				rule: &rules.ZoneExclusionRule{
					Target: rules.Selector{MatchAny: true},
					Zone:   rules.Selector{TargetID: 42},
				},
				tc: RuleTestCase{
					Name:    "Zone TargetID match -> collision detected (violation 1.0)",
					Subject: entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}},
					Zones: []zones.TestZone{
						{ID: 42, Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}, W: 3, H: 3, D: 3},
					},
					Expected: 1.0,
				},
			},
		}

		for _, entry := range tests {
			RunRuleTest(t, entry.rule, entry.tc)
		}
	})
}

func TestZoneExclusionRuleUnaryAndNilZoneGrid(t *testing.T) {
	e := entity.BuildTestEntity(entity.TestEntity{ID: 1})
	ze := &rules.ZoneExclusionRule{Target: rules.Selector{MatchAny: true}, Zone: rules.Selector{MatchAny: true}}
	if !ze.IsUnary() {
		t.Fatal("ZoneExclusionRule.IsUnary() should be true")
	}
	if ze.Evaluate(e, &rules.RuleContext{}) != 0 {
		t.Fatal("nil ZoneGrid should return 0")
	}
}
