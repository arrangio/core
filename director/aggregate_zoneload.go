package director

import (
	"math"

	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/rules"
	"github.com/arrangio/core/zones"
)

type zoneLoadBucket struct {
	count   int32
	propSum int64
}

type zoneLoadReducer struct {
	rule          rules.ZoneLoadRule
	weight        float64
	activeUnit    Score
	minPropScaled int64
	maxPropScaled int64
}

// `ZoneLoadIndex` is a `ZoneAggregateIndex` tracking entity count and scaled `Props` sum per zone
type ZoneLoadIndex = ZoneAggregateIndex[zoneLoadBucket]

// `NewZoneLoadIndex` checks `rule` and creates a `ZoneLoadIndex` over matching zones
func NewZoneLoadIndex(rule rules.ZoneLoadRule, allZones []*zones.Zone) (*ZoneLoadIndex, error) {
	if err := rule.Validate(); err != nil {
		return nil, err
	}
	reducer := &zoneLoadReducer{
		rule:          rule,
		weight:        rule.EffectiveWeight(),
		activeUnit:    scoreViolation(rule.ActiveZonePenalty, false, rule.EffectiveActiveWeight()),
		minPropScaled: scaleSignedProp(rule.MinProp),
		maxPropScaled: scaleSignedProp(rule.MaxProp),
	}
	return NewZoneAggregateIndex(rule.Target, rule.ZoneSelector, allZones, reducer)
}

func (r *zoneLoadReducer) entityProp(e *entity.Entity) int64 {
	if r.rule.PropIndex >= 0 && e.Def != nil && r.rule.PropIndex < len(e.Def.Props) {
		return scaleSignedProp(e.Def.Props[r.rule.PropIndex])
	}
	return 0
}

func (r *zoneLoadReducer) Add(bucket *zoneLoadBucket, e *entity.Entity) {
	bucket.count++
	bucket.propSum += r.entityProp(e)
}

func (r *zoneLoadReducer) Remove(bucket *zoneLoadBucket, e *entity.Entity) {
	bucket.count--
	bucket.propSum -= r.entityProp(e)
}

func (r *zoneLoadReducer) Evaluate(_ *zones.Zone, bucket *zoneLoadBucket) Score {
	var total Score
	cnt := bucket.count
	if v := r.rule.EvaluateCount(cnt); v > 0 {
		total = total.Add(scoreViolation(v, r.rule.IsHard, r.weight))
	}

	prop := bucket.propSum
	if r.rule.HasMinProp && prop < r.minPropScaled {
		total = total.Add(scoreViolation((float64(r.minPropScaled)-float64(prop))/float64(ScoreScale), r.rule.IsHard, r.weight))
	}
	if r.rule.HasMaxProp && prop > r.maxPropScaled {
		total = total.Add(scoreViolation((float64(prop)-float64(r.maxPropScaled))/float64(ScoreScale), r.rule.IsHard, r.weight))
	}

	if cnt > 0 && (r.activeUnit.Hard != 0 || r.activeUnit.Soft != 0) {
		total = total.Add(r.activeUnit)
	}
	return total
}

func scaleSignedProp(v float64) int64 {
	if math.IsNaN(v) {
		return 0
	}
	if math.IsInf(v, 1) {
		return maxSafeScore
	}
	if math.IsInf(v, -1) {
		return -maxSafeScore
	}
	scaled := math.Round(v * float64(ScoreScale))
	if scaled >= float64(maxSafeScore) {
		return maxSafeScore
	}
	if scaled <= float64(-maxSafeScore) {
		return -maxSafeScore
	}
	return int64(scaled)
}
