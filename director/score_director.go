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

// `CalculateTotalScore` sums `BoundRule.EvaluateScore` across all movable entities
func (sd *ScoreDirector) CalculateTotalScore() Score {
	var total Score

	for _, br := range sd.State.BoundRules {
		for _, e := range sd.State.Entities {
			total = total.Add(br.EvaluateScore(br.Rule.Evaluate(e, sd.State.RuleCtx)))
		}
	}

	return total
}

// `CalculateDelta` evaluates affected entities before and after `applyMove` call and returns the score change
func (sd *ScoreDirector) CalculateDelta(
	target *entity.Entity,
	oldMin, oldMax, newMin, newMax geometry.Point64,
	applyMove func(),
) Score {
	affected := sd.collectAffected(target, oldMin, oldMax, newMin, newMax)
	oldScore := sd.evaluateList(affected)
	applyMove()
	newScore := sd.evaluateList(affected)

	return newScore.Sub(oldScore)
}

// `ApplyMove` atomically applies all edits in `m` and returns the exact score delta
func (sd *ScoreDirector) ApplyMove(m MoveOp) Score {
	edits := m.Edits[:m.Count]
	sd.affectedSeen.Reset()
	sd.affectedBuffer = sd.affectedBuffer[:0]

	for _, ed := range edits {
		e := sd.State.Entities[ed.Entity]
		sd.addAffectedEntity(e)
		oldMin, oldMax := e.BoundsAt(geometry.Point64{X: ed.Before.X, Y: ed.Before.Y, Z: ed.Before.Z}, ed.Before.Rot)
		newMin, newMax := e.BoundsAt(geometry.Point64{X: ed.After.X, Y: ed.After.Y, Z: ed.After.Z}, ed.After.Rot)
		sd.addNeighborsInBox(oldMin, oldMax)
		sd.addNeighborsInBox(newMin, newMax)
	}

	oldScore := sd.evaluateList(sd.affectedBuffer)
	for _, ed := range edits {
		applyPose(sd.State.Entities[ed.Entity], sd.State.EntityGrid, ed.Before, ed.After)
	}
	newScore := sd.evaluateList(sd.affectedBuffer)

	return newScore.Sub(oldScore)
}

// `RevertMove` restores all entities touched by `m` back to their `Before` poses
func (sd *ScoreDirector) RevertMove(m MoveOp) {
	edits := m.Edits[:m.Count]
	for i := len(edits) - 1; i >= 0; i-- {
		ed := edits[i]
		applyPose(sd.State.Entities[ed.Entity], sd.State.EntityGrid, ed.After, ed.Before)
	}
}

// `evaluateList` sums `BoundRule.EvaluateScore` for all entities in `entities`
func (sd *ScoreDirector) evaluateList(entities []*entity.Entity) Score {
	var total Score
	for _, e := range entities {
		for _, br := range sd.State.BoundRules {
			total = total.Add(br.EvaluateScore(br.Rule.Evaluate(e, sd.State.RuleCtx)))
		}
	}
	return total
}

func (sd *ScoreDirector) addAffectedEntity(e *entity.Entity) {
	if e == nil || (e.Def != nil && e.Def.IsStatic) || sd.affectedSeen.Seen(e.ID) {
		return
	}
	sd.affectedBuffer = append(sd.affectedBuffer, e)
}

func (sd *ScoreDirector) addNeighborsInBox(minPt, maxPt geometry.Point64) {
	maxRad := sd.State.MaxRadius
	searchMin := geometry.Point64{X: minPt.X - maxRad, Y: minPt.Y - maxRad, Z: minPt.Z - maxRad}
	searchMax := geometry.Point64{X: maxPt.X + maxRad, Y: maxPt.Y + maxRad, Z: maxPt.Z + maxRad}

	buf := sd.State.EntityGrid.QueryBuf(searchMin, searchMax, sd.qctx)
	for _, e := range buf {
		sd.addAffectedEntity(e)
	}
}

// `collectAffected` gathers `target` and all movable neighbors around its old and new bounds
func (sd *ScoreDirector) collectAffected(
	target *entity.Entity,
	oldMin, oldMax, newMin, newMax geometry.Point64,
) []*entity.Entity {
	sd.affectedSeen.Reset()
	sd.affectedBuffer = sd.affectedBuffer[:0]
	sd.addAffectedEntity(target)

	// query neighbors around the old and new positions and deduplicate via `affectedSeen`
	sd.addNeighborsInBox(oldMin, oldMax)
	sd.addNeighborsInBox(newMin, newMax)

	return sd.affectedBuffer
}
