package rules_test

import (
	"math"
	"testing"

	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
	"github.com/arrangio/core/grid"
	"github.com/arrangio/core/rules"
	"github.com/arrangio/core/tags"
)

func TestProximityRule(t *testing.T) {
	tagTarget := 1
	tagOther := 2

	t.Run("Geometry", func(t *testing.T) {
		rule := &rules.ProximityRule{
			Target:  rules.Selector{MatchAny: true},
			To:      rules.Selector{MatchAny: true},
			MaxDist: 10,
		}

		tests := []RuleTestCase{
			{
				Name:      "No neighbors in MaxDist radius -> MaxDist (10.0)",
				Subject:   entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 50, Y: 50, Z: 50}},
				Neighbors: []entity.TestEntity{},
				Expected:  10.0,
			},
			{
				Name:    "Entities have matching Anchors -> 0.0",
				Subject: entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 50, Y: 50, Z: 50}},
				Neighbors: []entity.TestEntity{
					{ID: 2, Anchor: geometry.Point64{X: 50, Y: 50, Z: 50}},
				},
				Expected: 0.0,
			},
			{
				Name:    "Neighbor is (3, 4, 0) away -> dist = 5.0",
				Subject: entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 50, Y: 50, Z: 50}},
				Neighbors: []entity.TestEntity{
					{ID: 2, Anchor: geometry.Point64{X: 53, Y: 54, Z: 50}},
				},
				Expected: 5.0,
			},
			{
				Name:    "Neighbor is out of MaxDist -> MaxDist (10.0)",
				Subject: entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 50, Y: 50, Z: 50}},
				Neighbors: []entity.TestEntity{
					{ID: 2, Anchor: geometry.Point64{X: 61, Y: 50, Z: 50}},
				},
				Expected: 10.0,
			},
			{
				Name:    "Multiple neighbors -> select closest (dist = 2.0)",
				Subject: entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 50, Y: 50, Z: 50}},
				Neighbors: []entity.TestEntity{
					{ID: 2, Anchor: geometry.Point64{X: 53, Y: 54, Z: 50}}, // dist = 5
					{ID: 3, Anchor: geometry.Point64{X: 50, Y: 52, Z: 50}}, // dist = 2
				},
				Expected: 2.0,
			},
			{
				Name:    "Ignore self -> MaxDist (10.0)",
				Subject: entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 50, Y: 50, Z: 50}},
				Neighbors: []entity.TestEntity{
					{ID: 1, Anchor: geometry.Point64{X: 50, Y: 50, Z: 50}},
				},
				Expected: 10.0,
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
				rule: &rules.ProximityRule{
					Target:  rules.Selector{Mask: tags.NewMask().With(tagTarget)},
					To:      rules.Selector{MatchAny: true},
					MaxDist: 10,
				},
				tc: RuleTestCase{
					Name:      "Subject tag mismatch -> ignore rule (violation 0.0)",
					Subject:   entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 50, Y: 50, Z: 50}, Tags: []int{tagOther}},
					Neighbors: []entity.TestEntity{{ID: 2, Anchor: geometry.Point64{X: 50, Y: 50, Z: 50}}},
					Expected:  0.0,
				},
			},
			{
				rule: &rules.ProximityRule{
					Target:  rules.Selector{MatchAny: true},
					To:      rules.Selector{Mask: tags.NewMask().With(tagTarget)},
					MaxDist: 10,
				},
				tc: RuleTestCase{
					Name:    "To tag match -> ignore closest with wrong tag, pick matching (dist = 5.0)",
					Subject: entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 50, Y: 50, Z: 50}},
					Neighbors: []entity.TestEntity{
						{ID: 2, Anchor: geometry.Point64{X: 50, Y: 50, Z: 50}, Tags: []int{tagOther}},  // dist = 0, wrong tag
						{ID: 3, Anchor: geometry.Point64{X: 53, Y: 54, Z: 50}, Tags: []int{tagTarget}}, // dist = 5, matching tag
					},
					Expected: 5.0,
				},
			},
			{
				rule: &rules.ProximityRule{
					Target:  rules.Selector{MatchAny: true},
					To:      rules.Selector{TargetID: 42},
					MaxDist: 10,
				},
				tc: RuleTestCase{
					Name:      "To matches specific TargetID -> violation 0.0",
					Subject:   entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 50, Y: 50, Z: 50}},
					Neighbors: []entity.TestEntity{{ID: 42, Anchor: geometry.Point64{X: 50, Y: 50, Z: 50}}},
					Expected:  0.0,
				},
			},
		}

		for _, entry := range tests {
			RunRuleTest(t, entry.rule, entry.tc)
		}
	})
}

func TestProximityRuleBoundsCenterAndGuards(t *testing.T) {
	// offset VoxelShape: vA has world voxel [10, 11) with Anchor (0, 0, 0)
	g, err := grid.NewGrid[*entity.Entity](3, -100, -100, -100, 100, 100, 100, 16)
	if err != nil {
		t.Fatal(err)
	}
	vA := entity.NewEntity(entity.NewEntityDef(false, geometry.RotNone, nil, geometry.NewVoxelShape([]geometry.Point{{X: 10, Y: 0, Z: 0}}), nil), 1, tags.NewMask(), geometry.Point64{X: 0, Y: 0, Z: 0})
	vB := entity.NewEntity(entity.NewEntityDef(false, geometry.RotNone, nil, geometry.NewVoxelShape([]geometry.Point{{X: 0, Y: 0, Z: 0}}), nil), 2, tags.NewMask(), geometry.Point64{X: 13, Y: 4, Z: 0})
	g.Insert(vA)
	g.Insert(vB)
	ctx := &rules.RuleContext{EntityGrid: g, EntityQCtx: grid.NewQueryContext[*entity.Entity](16)}

	rule := &rules.ProximityRule{Target: rules.Selector{MatchAny: true}, To: rules.Selector{MatchAny: true}, MaxDist: 10}
	// centers are (10, 0, 0) and (13, 4, 0) -> Euclidean distance 5.0
	if got := rule.Evaluate(vA, ctx); math.Abs(got-5.0) > 1e-9 {
		t.Fatalf("ProximityRule offset voxel got %v, want 5.0", got)
	}
	if got := rule.Evaluate(vB, ctx); math.Abs(got-5.0) > 1e-9 {
		t.Fatalf("ProximityRule reverse offset voxel got %v, want 5.0", got)
	}

	if rule.MaxInfluenceRadius() != 10 {
		t.Fatalf("MaxInfluenceRadius() = %d, want 10", rule.MaxInfluenceRadius())
	}
	if err := (&rules.ProximityRule{MaxDist: 0}).Validate(); err != nil {
		t.Fatalf("unexpected Validate error: %v", err)
	}
	if err := (&rules.ProximityRule{MaxDist: -1}).Validate(); err == nil {
		t.Fatal("expected Validate error for negative MaxDist")
	}
	RunRuleTest(t, &rules.ProximityRule{Target: rules.Selector{MatchAny: true}, To: rules.Selector{MatchAny: true}, MaxDist: 0}, RuleTestCase{
		Name:     "MaxDist 0",
		Subject:  entity.TestEntity{ID: 1},
		Expected: 0.0,
	})
}
