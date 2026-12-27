package rules_test

import (
	"testing"

	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
	"github.com/arrangio/core/grid"
	"github.com/arrangio/core/rules"
	"github.com/arrangio/core/tags"
)

func TestAlignmentRule(t *testing.T) {
	tagRack := 10
	tagOther := 20

	tests := []struct {
		rule rules.Rule
		tc   RuleTestCase
	}{
		// test basic alignment on each axis
		{
			rule: &rules.AlignmentRule{
				Target: rules.Selector{MatchAny: true},
				Axis:   rules.AxisX,
				Radius: 50,
			},
			tc: RuleTestCase{
				Name:    "Perfect alignment on X axis (X=10 for both)",
				Subject: entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 10, Y: 0, Z: 0}},
				Neighbors: []entity.TestEntity{
					{ID: 2, Anchor: geometry.Point64{X: 10, Y: 20, Z: 5}},
				},
				Expected: 0.0,
			},
		},
		{
			rule: &rules.AlignmentRule{
				Target: rules.Selector{MatchAny: true},
				Axis:   rules.AxisY,
				Radius: 50,
			},
			tc: RuleTestCase{
				Name:    "Perfect alignment on Y axis (Y=15 for both)",
				Subject: entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 5, Y: 15, Z: 0}},
				Neighbors: []entity.TestEntity{
					{ID: 2, Anchor: geometry.Point64{X: 30, Y: 15, Z: 10}},
				},
				Expected: 0.0,
			},
		},
		{
			rule: &rules.AlignmentRule{
				Target: rules.Selector{MatchAny: true},
				Axis:   rules.AxisZ,
				Radius: 50,
			},
			tc: RuleTestCase{
				Name:    "Perfect alignment on Z axis (Z=0 for both)",
				Subject: entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}},
				Neighbors: []entity.TestEntity{
					{ID: 2, Anchor: geometry.Point64{X: 12, Y: 8, Z: 0}},
				},
				Expected: 0.0,
			},
		},
		// test score being calculated correctly
		{
			rule: &rules.AlignmentRule{
				Target: rules.Selector{MatchAny: true},
				Axis:   rules.AxisX,
				Radius: 50,
			},
			tc: RuleTestCase{
				Name:    "Misalignment by 1 unit on X (diff=1 -> violation 1.0)",
				Subject: entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 11, Y: 0, Z: 0}},
				Neighbors: []entity.TestEntity{
					{ID: 2, Anchor: geometry.Point64{X: 10, Y: 5, Z: 0}},
				},
				Expected: 1.0,
			},
		},
		{
			rule: &rules.AlignmentRule{
				Target: rules.Selector{MatchAny: true},
				Axis:   rules.AxisY,
				Radius: 50,
			},
			tc: RuleTestCase{
				Name:    "Misalignment by 3 units on Y (diff=3 -> violation 3.0)",
				Subject: entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 0, Y: 10, Z: 0}},
				Neighbors: []entity.TestEntity{
					{ID: 2, Anchor: geometry.Point64{X: 0, Y: 7, Z: 0}},
				},
				Expected: 3.0,
			},
		},
		// choose the closest neighbor
		{
			rule: &rules.AlignmentRule{
				Target: rules.Selector{MatchAny: true},
				Axis:   rules.AxisX,
				Radius: 50,
			},
			tc: RuleTestCase{
				Name:    "Selects neighbor with minimum diff (diff=2 vs diff=10 -> uses minDiff=2)",
				Subject: entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 12, Y: 0, Z: 0}},
				Neighbors: []entity.TestEntity{
					{ID: 2, Anchor: geometry.Point64{X: 2, Y: 0, Z: 0}},  // diff = 10
					{ID: 3, Anchor: geometry.Point64{X: 10, Y: 0, Z: 0}}, // diff = 2 (closest)
				},
				Expected: 2.0,
			},
		},
		// test how rule works with `Selector`
		{
			rule: &rules.AlignmentRule{
				Target: rules.Selector{Mask: tags.NewMask().With(tagRack)},
				Axis:   rules.AxisX,
				Radius: 50,
			},
			tc: RuleTestCase{
				Name:    "Ignore neighbor with non-matching Selector",
				Subject: entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 10, Y: 0, Z: 0}},
				Neighbors: []entity.TestEntity{
					{ID: 2, Anchor: geometry.Point64{X: 10, Y: 0, Z: 0}, Tags: []int{tagOther}},
				},
				Expected: 0.0,
			},
		},
		{
			rule: &rules.AlignmentRule{
				Target: rules.Selector{MatchAny: true},
				Axis:   rules.AxisX,
				Radius: 50,
			},
			tc: RuleTestCase{
				Name:    "Ignore self",
				Subject: entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 10, Y: 0, Z: 0}},
				Neighbors: []entity.TestEntity{
					{ID: 1, Anchor: geometry.Point64{X: 10, Y: 0, Z: 0}}, // same ID
				},
				Expected: 0.0,
			},
		},
		// neighbor outside of `Radius`
		{
			rule: &rules.AlignmentRule{
				Target: rules.Selector{MatchAny: true},
				Axis:   rules.AxisX,
				Radius: 10,
			},
			tc: RuleTestCase{
				Name:    "Neighbor outside search radius",
				Subject: entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}},
				Neighbors: []entity.TestEntity{
					{ID: 2, Anchor: geometry.Point64{X: 100, Y: 100, Z: 100}},
				},
				Expected: 0.0, // no neighbors in search radius
			},
		},
		// non-valid axis
		{
			rule: &rules.AlignmentRule{
				Target: rules.Selector{MatchAny: true},
				Axis:   99, // this axis does not exists
				Radius: 50,
			},
			tc: RuleTestCase{
				Name:     "Invalid axis",
				Subject:  entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}},
				Expected: 0.0,
			},
		},
	}

	for _, entry := range tests {
		RunRuleTest(t, entry.rule, entry.tc)
	}
}

func TestAlignmentRuleSymmetryBoundsCenterAndRadius(t *testing.T) {
	ruleY := &rules.AlignmentRule{Target: rules.Selector{MatchAny: true}, Axis: rules.AxisY, Radius: 5}
	ruleX := &rules.AlignmentRule{Target: rules.Selector{MatchAny: true}, Axis: rules.AxisX, Radius: 5}

	boxA := entity.TestEntity{ID: 1, Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}, W: 20, H: 2, D: 2}
	boxB := entity.TestEntity{ID: 2, Anchor: geometry.Point64{X: 14, Y: 1, Z: 0}, W: 2, H: 2, D: 2}
	RunRuleTest(t, ruleY, RuleTestCase{Name: "unequal boxes A", Subject: boxA, Neighbors: []entity.TestEntity{boxB}, Expected: 1.0})
	RunRuleTest(t, ruleY, RuleTestCase{Name: "unequal boxes B", Subject: boxB, Neighbors: []entity.TestEntity{boxA}, Expected: 1.0})

	// neighbor aligned on X (diff=0) but outside Radius on Y (diff=10 > 5) must be ignored
	RunRuleTest(t, ruleX, RuleTestCase{
		Name:      "outside radius on Y",
		Subject:   entity.TestEntity{ID: 3, Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}, W: 2, H: 2, D: 2},
		Neighbors: []entity.TestEntity{{ID: 4, Anchor: geometry.Point64{X: 0, Y: 10, Z: 0}, W: 2, H: 2, D: 2}},
		Expected:  0.0,
	})

	// exact Z radius boundary: diff == Radius included, diff == Radius+1 excluded
	z0 := entity.TestEntity{ID: 5, Anchor: geometry.Point64{X: 0, Y: 0, Z: 0}, W: 2, H: 2, D: 2}
	RunRuleTest(t, ruleX, RuleTestCase{
		Name:      "exact Z boundary included",
		Subject:   z0,
		Neighbors: []entity.TestEntity{{ID: 6, Anchor: geometry.Point64{X: 1, Y: 0, Z: 5}, W: 2, H: 2, D: 2}},
		Expected:  1.0,
	})
	RunRuleTest(t, ruleX, RuleTestCase{
		Name:      "beyond Z boundary excluded",
		Subject:   z0,
		Neighbors: []entity.TestEntity{{ID: 7, Anchor: geometry.Point64{X: 1, Y: 0, Z: 6}, W: 2, H: 2, D: 2}},
		Expected:  0.0,
	})
	RunRuleTest(t, &rules.AlignmentRule{Target: rules.Selector{MatchAny: true}, Axis: rules.AxisX, Radius: 0}, RuleTestCase{
		Name:     "radius 0",
		Subject:  boxA,
		Expected: 0.0,
	})

	// offset VoxelShape: center is used instead of Anchor
	g, err := grid.NewGrid[*entity.Entity](3, -100, -100, -100, 100, 100, 100, 16)
	if err != nil {
		t.Fatal(err)
	}
	vA := entity.NewEntity(entity.NewEntityDef(false, geometry.RotNone, nil, geometry.NewVoxelShape([]geometry.Point{{X: 10, Y: 0, Z: 0}}), nil), 10, tags.NewMask(), geometry.Point64{X: 0, Y: 0, Z: 0})
	vB := entity.NewEntity(entity.NewEntityDef(false, geometry.RotNone, nil, geometry.NewVoxelShape([]geometry.Point{{X: 0, Y: 0, Z: 0}}), nil), 11, tags.NewMask(), geometry.Point64{X: 10, Y: 2, Z: 0})
	g.Insert(vA)
	g.Insert(vB)
	ctx := &rules.RuleContext{EntityGrid: g, EntityQCtx: grid.NewQueryContext[*entity.Entity](16)}
	if got := ruleY.Evaluate(vA, ctx); got != 2.0 {
		t.Fatalf("offset voxel alignment got %v, want 2.0", got)
	}
	if got := ruleY.Evaluate(vB, ctx); got != 2.0 {
		t.Fatalf("offset voxel reverse alignment got %v, want 2.0", got)
	}

	if ruleY.MaxInfluenceRadius() != 5 {
		t.Fatalf("MaxInfluenceRadius() = %d, want 5", ruleY.MaxInfluenceRadius())
	}
	if err := (&rules.AlignmentRule{Axis: rules.AxisZ, Radius: 0}).Validate(); err != nil {
		t.Fatalf("unexpected Validate error: %v", err)
	}
	if err := (&rules.AlignmentRule{Axis: 9, Radius: 1}).Validate(); err == nil {
		t.Fatal("expected Validate error for invalid axis")
	}
	if err := (&rules.AlignmentRule{Axis: rules.AxisX, Radius: -1}).Validate(); err == nil {
		t.Fatal("expected Validate error for negative radius")
	}
}
