package director

import (
	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
	"github.com/arrangio/core/rules"
)

// `bboxAxis` tracks the leftmost and rightmost edge on one axis
// `minCount` and `maxCount` count entities sitting on each edge so we rescan only when the last one leaves
type bboxAxis struct {
	minVal   int64
	maxVal   int64
	minCount int32
	maxCount int32
	entMin   []int64
	entMax   []int64
}

// `BoundingBoxIndex` keeps the tight box around all placed matched entities
type BoundingBoxIndex struct {
	rule        rules.BoundingBoxRule
	weight      float64
	axes        [3]bboxAxis
	matched     []bool
	entPlaced   []bool
	placedCount int
}

// `NewBoundingBoxIndex` checks `rule` and sets default axes and weight
func NewBoundingBoxIndex(rule rules.BoundingBoxRule) (*BoundingBoxIndex, error) {
	if err := rule.Validate(); err != nil {
		return nil, err
	}
	rule.Axes = rule.NormalizedAxes()
	return &BoundingBoxIndex{
		rule:   rule,
		weight: rule.EffectiveWeight(),
	}, nil
}

// `Reset` prepares entity bound slices and finds initial axis edges
func (b *BoundingBoxIndex) Reset(entities []*entity.Entity) {
	n := len(entities)
	if cap(b.matched) < n {
		b.matched = make([]bool, n)
		b.entPlaced = make([]bool, n)
	} else {
		b.matched = b.matched[:n]
		b.entPlaced = b.entPlaced[:n]
	}

	for a := 0; a < 3; a++ {
		if !b.axisEnabled(a) {
			continue
		}
		if cap(b.axes[a].entMin) < n {
			b.axes[a].entMin = make([]int64, n)
			b.axes[a].entMax = make([]int64, n)
		} else {
			b.axes[a].entMin = b.axes[a].entMin[:n]
			b.axes[a].entMax = b.axes[a].entMax[:n]
		}
		b.axes[a].minVal = 0
		b.axes[a].maxVal = 0
		b.axes[a].minCount = 0
		b.axes[a].maxCount = 0
	}

	b.placedCount = 0
	for i, e := range entities {
		ok := e != nil && b.rule.Target.Matches(e)
		b.matched[i] = ok
		if !ok || !e.State.Placed {
			b.entPlaced[i] = false
			continue
		}

		b.entPlaced[i] = true
		bMin, bMax := e.WorldBounds()
		wasEmpty := b.placedCount == 0
		b.placedCount++
		b.insertBounds(i, bMin, bMax, wasEmpty)
	}
}

// `BeforeEdit` drops old bounds and rescans an axis only when its last edge entity leaves
func (b *BoundingBoxIndex) BeforeEdit(entityIdx int, _ *entity.Entity, pose Pose) {
	if !pose.Placed || entityIdx < 0 || entityIdx >= len(b.matched) || !b.matched[entityIdx] || !b.entPlaced[entityIdx] {
		return
	}
	b.placedCount--
	b.entPlaced[entityIdx] = false

	if b.placedCount == 0 {
		for a := 0; a < 3; a++ {
			if b.axisEnabled(a) {
				b.axes[a].minVal = 0
				b.axes[a].maxVal = 0
				b.axes[a].minCount = 0
				b.axes[a].maxCount = 0
			}
		}
		return
	}

	for a := 0; a < 3; a++ {
		if !b.axisEnabled(a) {
			continue
		}
		ax := &b.axes[a]
		if ax.entMin[entityIdx] == ax.minVal {
			ax.minCount--
			if ax.minCount == 0 {
				ax.recomputeMin(b.entPlaced)
			}
		}
		if ax.entMax[entityIdx] == ax.maxVal {
			ax.maxCount--
			if ax.maxCount == 0 {
				ax.recomputeMax(b.entPlaced)
			}
		}
	}
}

// `AfterEdit` adds new bounds and widens axis edges if needed
func (b *BoundingBoxIndex) AfterEdit(entityIdx int, e *entity.Entity, pose Pose) {
	if !pose.Placed || entityIdx < 0 || entityIdx >= len(b.matched) || !b.matched[entityIdx] {
		return
	}
	bMin, bMax := e.BoundsAt(geometry.Point64{X: pose.X, Y: pose.Y, Z: pose.Z}, pose.Rot)
	wasEmpty := b.placedCount == 0
	b.placedCount++
	b.entPlaced[entityIdx] = true
	b.insertBounds(entityIdx, bMin, bMax, wasEmpty)
}

// `EvaluateScore` turns the current axis sizes into a `Score` in `O(1)`
func (b *BoundingBoxIndex) EvaluateScore() Score {
	if b.placedCount == 0 {
		return Score{}
	}

	var minPt, maxPt geometry.Point64
	if b.axisEnabled(0) {
		minPt.X, maxPt.X = b.axes[0].minVal, b.axes[0].maxVal
	}
	if b.axisEnabled(1) {
		minPt.Y, maxPt.Y = b.axes[1].minVal, b.axes[1].maxVal
	}
	if b.axisEnabled(2) {
		minPt.Z, maxPt.Z = b.axes[2].minVal, b.axes[2].maxVal
	}
	return scoreViolation(b.rule.EvaluateBox(minPt, maxPt), b.rule.IsHard, b.weight)
}

// `Clone` returns an empty copy with the same settings
func (b *BoundingBoxIndex) Clone() StatefulIndex {
	return &BoundingBoxIndex{
		rule:   b.rule,
		weight: b.weight,
	}
}

func (b *BoundingBoxIndex) axisEnabled(a int) bool {
	return (b.rule.Axes & (1 << a)) != 0
}

func (b *BoundingBoxIndex) insertBounds(entityIdx int, bMin, bMax geometry.Point64, wasEmpty bool) {
	mins := [3]int64{bMin.X, bMin.Y, bMin.Z}
	maxs := [3]int64{bMax.X, bMax.Y, bMax.Z}

	for a := 0; a < 3; a++ {
		if !b.axisEnabled(a) {
			continue
		}
		ax := &b.axes[a]
		lo, hi := mins[a], maxs[a]
		ax.entMin[entityIdx] = lo
		ax.entMax[entityIdx] = hi

		if wasEmpty {
			ax.minVal = lo
			ax.minCount = 1
			ax.maxVal = hi
			ax.maxCount = 1
			continue
		}
		if lo < ax.minVal {
			ax.minVal = lo
			ax.minCount = 1
		} else if lo == ax.minVal {
			ax.minCount++
		}
		if hi > ax.maxVal {
			ax.maxVal = hi
			ax.maxCount = 1
		} else if hi == ax.maxVal {
			ax.maxCount++
		}
	}
}

func (ax *bboxAxis) recomputeMin(entPlaced []bool) {
	first := true
	for i, placed := range entPlaced {
		if !placed {
			continue
		}
		v := ax.entMin[i]
		if first || v < ax.minVal {
			ax.minVal = v
			ax.minCount = 1
			first = false
		} else if v == ax.minVal {
			ax.minCount++
		}
	}
}

func (ax *bboxAxis) recomputeMax(entPlaced []bool) {
	first := true
	for i, placed := range entPlaced {
		if !placed {
			continue
		}
		v := ax.entMax[i]
		if first || v > ax.maxVal {
			ax.maxVal = v
			ax.maxCount = 1
			first = false
		} else if v == ax.maxVal {
			ax.maxCount++
		}
	}
}
