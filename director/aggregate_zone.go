package director

import (
	"fmt"

	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
	"github.com/arrangio/core/rules"
	"github.com/arrangio/core/zones"
)

// `ZoneReducer` defines how one zone updates its custom state `T` and turns it into a `Score`
// implementations must keep all mutable state in `bucket` so `Clone` can share the reducer safely
type ZoneReducer[T any] interface {
	Add(bucket *T, e *entity.Entity)
	Remove(bucket *T, e *entity.Entity)
	Evaluate(z *zones.Zone, bucket *T) Score
}

type zoneEntry struct {
	zone *zones.Zone
	min  geometry.Point64
	max  geometry.Point64
}

// `ZoneAggregateIndex` tracks custom per-zone state `T` incrementally with zero heap allocations
type ZoneAggregateIndex[T any] struct {
	target      rules.Selector
	zones       []zoneEntry
	reducer     ZoneReducer[T]
	matched     []bool
	buckets     []T
	cachedScore Score
}

// `NewZoneAggregateIndex` filters zones with `zoneSelector` and builds an index driven by `reducer`
func NewZoneAggregateIndex[T any](
	target rules.Selector,
	zoneSelector rules.Selector,
	allZones []*zones.Zone,
	reducer ZoneReducer[T],
) (*ZoneAggregateIndex[T], error) {
	if reducer == nil {
		return nil, fmt.Errorf("zone reducer cannot be nil")
	}
	matchedZones := make([]zoneEntry, 0, len(allZones))
	for _, z := range allZones {
		if z == nil || !zoneSelector.MatchesZone(z) {
			continue
		}
		zMin, zMax := z.WorldBounds()
		matchedZones = append(matchedZones, zoneEntry{zone: z, min: zMin, max: zMax})
	}
	return &ZoneAggregateIndex[T]{
		target:  target,
		zones:   matchedZones,
		reducer: reducer,
		buckets: make([]T, len(matchedZones)),
	}, nil
}

// `Reset` clears all zone buckets and computes the starting state and score across `entities`
func (za *ZoneAggregateIndex[T]) Reset(entities []*entity.Entity) {
	if cap(za.matched) < len(entities) {
		za.matched = make([]bool, len(entities))
	} else {
		za.matched = za.matched[:len(entities)]
	}
	clear(za.buckets)
	za.cachedScore = Score{}

	for i, e := range entities {
		ok := e != nil && za.target.Matches(e)
		za.matched[i] = ok
		if !ok || !e.State.Placed {
			continue
		}
		bMin, bMax := e.WorldBounds()
		pt := geometry.BoundsCenter(bMin, bMax)
		for z := range za.zones {
			if containsPoint(za.zones[z].min, za.zones[z].max, pt) {
				za.reducer.Add(&za.buckets[z], e)
			}
		}
	}

	for z := range za.zones {
		za.cachedScore = za.cachedScore.Add(za.reducer.Evaluate(za.zones[z].zone, &za.buckets[z]))
	}
}

// `BeforeEdit` removes `e` from zones that held its old `pose`
func (za *ZoneAggregateIndex[T]) BeforeEdit(entityIdx int, e *entity.Entity, pose Pose) {
	za.applyZoneDelta(entityIdx, e, pose, false)
}

// `AfterEdit` adds `e` to zones that hold its new `pose`
func (za *ZoneAggregateIndex[T]) AfterEdit(entityIdx int, e *entity.Entity, pose Pose) {
	za.applyZoneDelta(entityIdx, e, pose, true)
}

// `EvaluateScore` returns the cached score across all tracked zones in `O(1)`
func (za *ZoneAggregateIndex[T]) EvaluateScore() Score {
	return za.cachedScore
}

// `Clone` returns an empty copy sharing the same zone bounds and reducer
func (za *ZoneAggregateIndex[T]) Clone() StatefulIndex {
	return &ZoneAggregateIndex[T]{
		target:  za.target,
		zones:   za.zones,
		reducer: za.reducer,
		buckets: make([]T, len(za.zones)),
	}
}

func (za *ZoneAggregateIndex[T]) applyZoneDelta(entityIdx int, e *entity.Entity, pose Pose, add bool) {
	if !pose.Placed || entityIdx < 0 || entityIdx >= len(za.matched) || !za.matched[entityIdx] {
		return
	}
	bMin, bMax := e.WorldBounds()
	pt := geometry.BoundsCenter(bMin, bMax)
	for z := range za.zones {
		if !containsPoint(za.zones[z].min, za.zones[z].max, pt) {
			continue
		}
		bucket := &za.buckets[z]
		zone := za.zones[z].zone
		za.cachedScore = za.cachedScore.Sub(za.reducer.Evaluate(zone, bucket))
		if add {
			za.reducer.Add(bucket, e)
		} else {
			za.reducer.Remove(bucket, e)
		}
		za.cachedScore = za.cachedScore.Add(za.reducer.Evaluate(zone, bucket))
	}
}

// `containsPoint` checks half-open `[minPt, maxPt)` so neighbor zones do not double-count
func containsPoint(minPt, maxPt, pt geometry.Point64) bool {
	return pt.X >= minPt.X && pt.X < maxPt.X &&
		pt.Y >= minPt.Y && pt.Y < maxPt.Y &&
		pt.Z >= minPt.Z && pt.Z < maxPt.Z
}
