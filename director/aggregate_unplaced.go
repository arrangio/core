package director

import (
	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/rules"
)

// `UnplacedPenaltyIndex` counts how many matched entities are currently unplaced
type UnplacedPenaltyIndex struct {
	rule      rules.UnplacedPenaltyRule
	unitScore Score
	matched   []bool
	unplaced  int64
}

// `NewUnplacedPenaltyIndex` checks `rule` and creates an `UnplacedPenaltyIndex`
func NewUnplacedPenaltyIndex(rule rules.UnplacedPenaltyRule) (*UnplacedPenaltyIndex, error) {
	if err := rule.Validate(); err != nil {
		return nil, err
	}
	return &UnplacedPenaltyIndex{
		rule:      rule,
		unitScore: scoreViolation(rule.EffectivePenalty(), rule.IsHard, rule.EffectiveWeight()),
	}, nil
}

// `Reset` marks matched entities and counts how many start unplaced
func (u *UnplacedPenaltyIndex) Reset(entities []*entity.Entity) {
	if cap(u.matched) < len(entities) {
		u.matched = make([]bool, len(entities))
	} else {
		u.matched = u.matched[:len(entities)]
	}
	u.unplaced = 0
	for i, e := range entities {
		ok := e != nil && u.rule.Target.Matches(e)
		u.matched[i] = ok
		if ok && !e.State.Placed {
			u.unplaced++
		}
	}
}

// `BeforeEdit` drops the old unplaced count if `pose` was unplaced
func (u *UnplacedPenaltyIndex) BeforeEdit(entityIdx int, _ *entity.Entity, pose Pose) {
	if entityIdx >= 0 && entityIdx < len(u.matched) && u.matched[entityIdx] && !pose.Placed {
		u.unplaced--
	}
}

// `AfterEdit` adds to the unplaced count if `pose` is unplaced
func (u *UnplacedPenaltyIndex) AfterEdit(entityIdx int, _ *entity.Entity, pose Pose) {
	if entityIdx >= 0 && entityIdx < len(u.matched) && u.matched[entityIdx] && !pose.Placed {
		u.unplaced++
	}
}

// `EvaluateScore` returns `unplaced * unitScore` in `O(1)`
func (u *UnplacedPenaltyIndex) EvaluateScore() Score {
	if u.unplaced <= 0 {
		return Score{}
	}
	return Score{
		Hard: satMulScore(u.unitScore.Hard, u.unplaced),
		Soft: satMulScore(u.unitScore.Soft, u.unplaced),
	}
}

// `Clone` returns an empty copy with the same settings
func (u *UnplacedPenaltyIndex) Clone() StatefulIndex {
	return &UnplacedPenaltyIndex{
		rule:      u.rule,
		unitScore: u.unitScore,
	}
}

func satMulScore(unit, count int64) int64 {
	if unit <= 0 || count <= 0 {
		return 0
	}
	if unit > maxSafeScore/count {
		return maxSafeScore
	}
	return unit * count
}
