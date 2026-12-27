package rules_test

import (
	"testing"

	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
	"github.com/arrangio/core/rules"
	"github.com/arrangio/core/tags"
	"github.com/arrangio/core/zones"
)

func TestSelectorConstructorsAndEdgeCases(t *testing.T) {
	e1 := entity.BuildTestEntity(entity.TestEntity{ID: 1, Tags: []int{3}})
	e7 := entity.BuildTestEntity(entity.TestEntity{ID: 7, Tags: []int{5}})
	z7, err := zones.NewBoxZone(7, "z7", geometry.Point64{}, 1, 1, 1, tags.NewMask(5))
	if err != nil {
		t.Fatal(err)
	}

	matchAll := rules.Selector{MatchAny: true}
	if !matchAll.Matches(e1) || !matchAll.MatchesZone(z7) {
		t.Fatal("MatchAll should match entity and zone")
	}

	byID7 := rules.ByID(7)
	if !byID7.IsDirectID() {
		t.Fatal("ByID(7).IsDirectID() = false, want true")
	}
	if byID7.Matches(e1) || !byID7.Matches(e7) {
		t.Fatalf("ByID(7) mismatch: e1=%v e7=%v", byID7.Matches(e1), byID7.Matches(e7))
	}
	if !byID7.MatchesZone(z7) {
		t.Fatal("ByID(7) should match zone with ID 7")
	}

	byID0 := rules.ByID(0)
	if byID0.IsDirectID() || byID0.Matches(e1) {
		t.Fatal("ByID(0) means unset and should match nothing")
	}

	byTag := rules.Selector{Mask: tags.NewMask(3)}
	if !byTag.Matches(e1) || byTag.Matches(e7) {
		t.Fatal("ByTags mismatch")
	}
	if byTag.IsDirectID() {
		t.Fatal("ByTags should not be direct ID")
	}

	combined := rules.Selector{TargetID: 7, Mask: tags.NewMask(5)}
	if !combined.Matches(e7) || combined.Matches(e1) {
		t.Fatal("combined TargetID+Mask mismatch")
	}
	combinedMiss := rules.Selector{TargetID: 7, Mask: tags.NewMask(9)}
	if combinedMiss.Matches(e7) {
		t.Fatal("combined TargetID+Mask with wrong tag should not match")
	}
	if combined.IsDirectID() {
		t.Fatal("combined TargetID+Mask should not be direct ID")
	}

	empty := rules.Selector{}
	if empty.Matches(e1) {
		t.Fatal("empty selector should match nothing")
	}
}
