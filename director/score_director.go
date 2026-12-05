package director

import (
	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/geometry"
	"github.com/arrangio/core/grid"
)

// `ScoreDirector` computes full scores and fast local deltas after move is being applied
type ScoreDirector struct {
	State          *State
	affectedBuffer []*entity.Entity                   // reusable list of entities whose score may change after a move
	qctx           *grid.QueryContext[*entity.Entity] // buffer for `EntityGrid.QueryBuf` calls inside `collectAffected`
	affectedSeen   *grid.QueryContext[*entity.Entity] // tracks seen entity IDs across old and new search boxes to avoid duplicates
}

func NewScoreDirector(state *State) *ScoreDirector {
	return &ScoreDirector{
		State:          state,
		affectedBuffer: make([]*entity.Entity, 0, 32),
		qctx:           grid.NewQueryContext[*entity.Entity](64),
		affectedSeen:   grid.NewQueryContext[*entity.Entity](64),
	}
}

// `CalculateTotalScore` sums `Evaluate` across all movable entities and all rules
func (sd *ScoreDirector) CalculateTotalScore() float64 {
	totalScore := 0.0

	for _, br := range sd.State.BoundRules {
		for _, e := range sd.State.Entities {
			totalScore += br.Rule.Evaluate(e, sd.State.RuleCtx)
		}
	}

	return totalScore
}

// `CalculateDelta` evaluates affected entities before and after `applyMove` call and returns the score change
func (sd *ScoreDirector) CalculateDelta(
	target *entity.Entity,
	oldMin, oldMax, newMin, newMax geometry.Point64,
	applyMove func(),
) float64 {
	affected := sd.collectAffected(target, oldMin, oldMax, newMin, newMax)
	oldScore := sd.evaluateList(affected)
	applyMove()
	newScore := sd.evaluateList(affected)

	return newScore - oldScore
}

// `evaluateList` runs `Evaluate()` for all entities in `entities`, returning their sum
func (sd *ScoreDirector) evaluateList(entities []*entity.Entity) float64 {
	score := 0.0
	for _, e := range entities {
		for _, br := range sd.State.BoundRules {
			score += br.Rule.Evaluate(e, sd.State.RuleCtx)
		}
	}
	return score
}

// `collectAffected` gathers `target` and all movable neighbors around its old and new bounds
func (sd *ScoreDirector) collectAffected(
	target *entity.Entity,
	oldMin, oldMax, newMin, newMax geometry.Point64,
) []*entity.Entity {
	sd.affectedSeen.Reset()
	sd.affectedBuffer = sd.affectedBuffer[:0]
	if target.Def != nil && !target.Def.IsStatic {
		sd.affectedBuffer = append(sd.affectedBuffer, target)
	}

	maxRad := sd.State.MaxRadius

	// query neighbors around the old position
	oldSearchMin := geometry.Point64{X: oldMin.X - maxRad, Y: oldMin.Y - maxRad, Z: oldMin.Z - maxRad}
	oldSearchMax := geometry.Point64{X: oldMax.X + maxRad, Y: oldMax.Y + maxRad, Z: oldMax.Z + maxRad}

	buf := sd.State.EntityGrid.QueryBuf(oldSearchMin, oldSearchMax, sd.qctx)

	for _, e := range buf {
		if e == target || (e.Def != nil && e.Def.IsStatic) || sd.affectedSeen.Seen(e.ID) {
			continue
		}

		sd.affectedBuffer = append(sd.affectedBuffer, e)
	}

	// query neighbors around the new position and deduplicate via `affectedSeen`
	newSearchMin := geometry.Point64{X: newMin.X - maxRad, Y: newMin.Y - maxRad, Z: newMin.Z - maxRad}
	newSearchMax := geometry.Point64{X: newMax.X + maxRad, Y: newMax.Y + maxRad, Z: newMax.Z + maxRad}

	buf = sd.State.EntityGrid.QueryBuf(newSearchMin, newSearchMax, sd.qctx)

	for _, e := range buf {
		if e == target || (e.Def != nil && e.Def.IsStatic) || sd.affectedSeen.Seen(e.ID) {
			continue
		}

		sd.affectedBuffer = append(sd.affectedBuffer, e)
	}

	return sd.affectedBuffer
}
