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
	termStamp      []uint32                           // epoch marks per term id to deduplicate multi-edit moves
	termEpoch      uint32                             // current deduplication epoch
	termBuf        []uint32                           // reusable buffer of unique touched term ids
}

func NewScoreDirector(state *State) *ScoreDirector {
	var termStamp []uint32
	var termBuf []uint32
	if state != nil && state.Relational != nil {
		termStamp = make([]uint32, len(state.Relational.Terms))
		termBuf = make([]uint32, 0, state.Relational.MaxTermBufCap)
	}
	return &ScoreDirector{
		State:          state,
		affectedBuffer: make([]*entity.Entity, 0, 32),
		qctx:           grid.NewQueryContext[*entity.Entity](64),
		affectedSeen:   grid.NewQueryContext[*entity.Entity](64),
		termStamp:      termStamp,
		termBuf:        termBuf,
	}
}

// `CalculateTotalScore` sums `BoundRule.EvaluateScore` across all placed movable entities and relational terms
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

	if plan := sd.State.Relational; plan != nil {
		for tid := uint32(0); tid < uint32(len(plan.Terms)); tid++ { // #nosec G115 -- term count fits in uint32
			total = total.Add(plan.evalTerm(tid, sd.State.AllEntities))
		}
	}

	total = total.Add(sd.evalAggregates())

	return total
}

// `ApplyMove` atomically applies all edits in `m` and returns the exact score delta
func (sd *ScoreDirector) ApplyMove(m MoveOp) Score {
	if m.Count == 0 {
		return Score{}
	}
	edits := m.Edits[:m.Count]
	hasLocal := len(sd.State.LocalSpatialRules) > 0
	hasRel := sd.State.Relational != nil && len(sd.State.Relational.Terms) > 0
	hasAgg := len(sd.State.Aggregates) > 0

	if !hasLocal && !hasRel {
		sd.affectedBuffer = sd.affectedBuffer[:0]
		oldScore := sd.evalUnary(edits)
		if hasAgg {
			oldScore = oldScore.Add(sd.evalAggregates())
		}
		sd.applyEdits(edits, false)
		newScore := sd.evalUnary(edits)
		if hasAgg {
			newScore = newScore.Add(sd.evalAggregates())
		}
		return newScore.Sub(oldScore)
	}

	var touchedTerms []uint32
	if hasRel {
		if len(edits) == 1 {
			touchedTerms = sd.State.Relational.CSR.TermsOf(edits[0].Entity)
		} else {
			touchedTerms = sd.collectTerms(edits)
		}
	}

	if hasLocal {
		sd.affectedSeen.Reset()
		sd.affectedBuffer = sd.affectedBuffer[:0]

		for _, ed := range edits {
			e := sd.State.Entities[ed.Entity]
			sd.addAffectedEntity(e)
			if ed.Before.Placed {
				oldMin, oldMax := e.WorldBounds()
				sd.addNeighborsInBox(oldMin, oldMax)
			}
			if ed.After.Placed {
				afterRot := ed.After.Rot
				if e.Def != nil && !e.Def.RotationMask.Allows(afterRot) {
					afterRot = e.GetRotation()
				}
				newMin, newMax := e.BoundsAt(geometry.Point64{X: ed.After.X, Y: ed.After.Y, Z: ed.After.Z}, afterRot)
				sd.addNeighborsInBox(newMin, newMax)
			}
		}
	}

	oldScore := sd.evalUnary(edits)
	if hasLocal {
		oldScore = oldScore.Add(sd.evalLocal(sd.affectedBuffer))
	}
	if hasRel {
		oldScore = oldScore.Add(sd.evalRelational(touchedTerms))
	}
	if hasAgg {
		oldScore = oldScore.Add(sd.evalAggregates())
	}

	sd.applyEdits(edits, false)

	newScore := sd.evalUnary(edits)
	if hasLocal {
		newScore = newScore.Add(sd.evalLocal(sd.affectedBuffer))
	}
	if hasRel {
		newScore = newScore.Add(sd.evalRelational(touchedTerms))
	}
	if hasAgg {
		newScore = newScore.Add(sd.evalAggregates())
	}

	return newScore.Sub(oldScore)
}

// `LastAffected` returns the deduplicated movable entities touched by the last `ApplyMove` local query
func (sd *ScoreDirector) LastAffected() []*entity.Entity {
	return sd.affectedBuffer
}

// `RevertMove` restores all entities touched by `m` back to their `Before` poses
func (sd *ScoreDirector) RevertMove(m MoveOp) {
	if m.Count == 0 {
		return
	}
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

	if len(sd.State.Aggregates) > 0 {
		for _, ed := range edits {
			oldPose := ed.Before
			if reverse {
				oldPose = ed.After
			}
			e := sd.State.Entities[ed.Entity]
			for _, idx := range sd.State.Aggregates {
				idx.BeforeEdit(ed.Entity, e, oldPose)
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

	if len(sd.State.Aggregates) > 0 {
		for _, ed := range edits {
			newPose := ed.After
			if reverse {
				newPose = ed.Before
			}
			e := sd.State.Entities[ed.Entity]
			for _, idx := range sd.State.Aggregates {
				idx.AfterEdit(ed.Entity, e, newPose)
			}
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

// `ensureRelationalBuffers` lazily grows `termStamp` and `termBuf` when a plan is attached after `NewScoreDirector`
func (sd *ScoreDirector) ensureRelationalBuffers() {
	plan := sd.State.Relational
	if len(sd.termStamp) < len(plan.Terms) {
		sd.termStamp = make([]uint32, len(plan.Terms))
		sd.termEpoch = 0
	}
	if cap(sd.termBuf) < plan.MaxTermBufCap {
		sd.termBuf = make([]uint32, 0, plan.MaxTermBufCap)
	}
}

// `collectTerms` gathers unique relational term ids touched by `edits` using epoch stamping
func (sd *ScoreDirector) collectTerms(edits []Edit) []uint32 {
	sd.ensureRelationalBuffers()
	sd.termEpoch++
	if sd.termEpoch == 0 {
		clear(sd.termStamp)
		sd.termEpoch = 1
	}
	sd.termBuf = sd.termBuf[:0]
	for _, ed := range edits {
		for _, tid := range sd.State.Relational.CSR.TermsOf(ed.Entity) {
			if sd.termStamp[tid] == sd.termEpoch {
				continue
			}
			sd.termStamp[tid] = sd.termEpoch
			sd.termBuf = append(sd.termBuf, tid)
		}
	}
	return sd.termBuf
}

// `evalRelational` sums scores for the relational terms listed in `termIDs`
func (sd *ScoreDirector) evalRelational(termIDs []uint32) Score {
	plan := sd.State.Relational
	var total Score
	for _, tid := range termIDs {
		total = total.Add(plan.evalTerm(tid, sd.State.AllEntities))
	}
	return total
}

// `evalAggregates` sums scores across all attached `StatefulIndex` instances
func (sd *ScoreDirector) evalAggregates() Score {
	var total Score
	for _, idx := range sd.State.Aggregates {
		total = total.Add(idx.EvaluateScore())
	}
	return total
}
