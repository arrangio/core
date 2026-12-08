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

// `CalculateTotalScore` sums `BoundRule.EvaluateScore` across all placed movable entities
func (sd *ScoreDirector) CalculateTotalScore() Score {
	var total Score

	for _, br := range sd.State.BoundRules {
		for i, e := range sd.State.Entities {
			if !sd.State.IsPlaced(i) {
				continue
			}
			total = total.Add(br.EvaluateScore(br.Rule.Evaluate(e, sd.State.RuleCtx)))
		}
	}

	return total
}

// `ApplyMove` atomically applies all edits in `m` and returns the exact score delta
func (sd *ScoreDirector) ApplyMove(m MoveOp) Score {
	edits := m.Edits[:m.Count]

	if len(sd.State.LocalSpatialRules) == 0 {
		oldScore := sd.evalUnary(edits)
		sd.applyEdits(edits, false)
		return sd.evalUnary(edits).Sub(oldScore)
	}

	sd.affectedSeen.Reset()
	sd.affectedBuffer = sd.affectedBuffer[:0]

	for _, ed := range edits {
		e := sd.State.Entities[ed.Entity]
		sd.addAffectedEntity(e)
		if ed.Before.Placed {
			oldMin, oldMax := e.BoundsAt(geometry.Point64{X: ed.Before.X, Y: ed.Before.Y, Z: ed.Before.Z}, ed.Before.Rot)
			sd.addNeighborsInBox(oldMin, oldMax)
		}
		if ed.After.Placed {
			newMin, newMax := e.BoundsAt(geometry.Point64{X: ed.After.X, Y: ed.After.Y, Z: ed.After.Z}, ed.After.Rot)
			sd.addNeighborsInBox(newMin, newMax)
		}
	}

	oldScore := sd.evalUnary(edits).Add(sd.evalLocal(sd.affectedBuffer))
	sd.applyEdits(edits, false)
	newScore := sd.evalUnary(edits).Add(sd.evalLocal(sd.affectedBuffer))

	return newScore.Sub(oldScore)
}

// `RevertMove` restores all entities touched by `m` back to their `Before` poses
func (sd *ScoreDirector) RevertMove(m MoveOp) {
	sd.applyEdits(m.Edits[:m.Count], true)
}

func (sd *ScoreDirector) applyEdits(edits []Edit, reverse bool) {
	// release all departing slots first so two-entity swaps in the same `SlotGroup` never collide
	for _, ed := range edits {
		oldPose := ed.Before
		if reverse {
			oldPose = ed.After
		}
		if oldPose.Placed && oldPose.Slot != NoSlot && ed.Entity < len(sd.State.Domains) {
			dom := sd.State.Domains[ed.Entity]
			if dom.Kind == DomainSlots {
				sd.State.SlotGroups[dom.SlotGroup].Release(oldPose.Slot)
			}
		}
	}

	if reverse {
		for i := len(edits) - 1; i >= 0; i-- {
			ed := edits[i]
			applyPose(sd.State.Entities[ed.Entity], sd.State.EntityGrid, ed.After, ed.Before)
			sd.setEntitySlot(ed.Entity, ed.Before.Slot)
		}
	} else {
		for _, ed := range edits {
			applyPose(sd.State.Entities[ed.Entity], sd.State.EntityGrid, ed.Before, ed.After)
			sd.setEntitySlot(ed.Entity, ed.After.Slot)
		}
	}

	for _, ed := range edits {
		newPose := ed.After
		if reverse {
			newPose = ed.Before
		}
		if newPose.Placed && newPose.Slot != NoSlot && ed.Entity < len(sd.State.Domains) {
			dom := sd.State.Domains[ed.Entity]
			if dom.Kind == DomainSlots {
				sd.State.SlotGroups[dom.SlotGroup].Occupy(newPose.Slot, int32(ed.Entity)) // #nosec G115 -- entity count fits in int32
			}
		}
	}
}

func (sd *ScoreDirector) setEntitySlot(entityIdx int, slot int32) {
	if len(sd.State.entitySlots) == len(sd.State.Entities) {
		sd.State.entitySlots[entityIdx] = slot
	}
}

// `evalUnary` evaluates `UnaryRules` only for placed entities directly changed by `edits`
func (sd *ScoreDirector) evalUnary(edits []Edit) Score {
	if len(sd.State.UnaryRules) == 0 {
		return Score{}
	}
	var total Score
	for _, ed := range edits {
		e := sd.State.Entities[ed.Entity]
		if !e.State.Placed {
			continue
		}
		for _, br := range sd.State.UnaryRules {
			total = total.Add(br.EvaluateScore(br.Rule.Evaluate(e, sd.State.RuleCtx)))
		}
	}
	return total
}

// `evalLocal` sums `LocalSpatialRules` for all placed deduplicated entities in `entities`
func (sd *ScoreDirector) evalLocal(entities []*entity.Entity) Score {
	var total Score
	for _, e := range entities {
		if !e.State.Placed {
			continue
		}
		for _, br := range sd.State.LocalSpatialRules {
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
