package solver

import "github.com/arrangio/core/director"

// `poseCheckpoint` records only entities modified since the last `commit` for O(k) rollback
type poseCheckpoint struct {
	saved []director.Pose
	mark  []bool
	dirty []int
}

func newPoseCheckpoint(n int) poseCheckpoint {
	return poseCheckpoint{
		saved: make([]director.Pose, n),
		mark:  make([]bool, n),
	}
}

func (cp *poseCheckpoint) commit() {
	for _, idx := range cp.dirty {
		cp.mark[idx] = false
	}
	cp.dirty = cp.dirty[:0]
}

func (cp *poseCheckpoint) recordBefore(idx int, before director.Pose) {
	if idx < 0 || idx >= len(cp.mark) || cp.mark[idx] {
		return
	}
	cp.mark[idx] = true
	cp.saved[idx] = before
	cp.dirty = append(cp.dirty, idx)
}

func (cp *poseCheckpoint) recordMove(m director.MoveOp) {
	for i := uint8(0); i < m.Count; i++ {
		ed := m.Edits[i]
		cp.recordBefore(ed.Entity, ed.Before)
	}
}

func (cp *poseCheckpoint) restore(sd *director.ScoreDirector) {
	s := sd.State
	// unplace changed entities first so slot swaps never collide on occupied slots
	for _, idx := range cp.dirty {
		if s.IsPlaced(idx) && s.PoseOf(idx) != cp.saved[idx] {
			sd.ApplyMove(director.UnplaceOp(s, idx))
		}
	}
	for _, idx := range cp.dirty {
		if cp.saved[idx].Placed && s.PoseOf(idx) != cp.saved[idx] {
			sd.ApplyMove(director.PlaceOp(s, idx, cp.saved[idx]))
		}
	}
	cp.commit()
}
