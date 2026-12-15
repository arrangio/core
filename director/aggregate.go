package director

import "github.com/arrangio/core/entity"

// `StatefulIndex` keeps running totals (like counts, sums, or min/max edges)
// so `ScoreDirector` does not have to scan the whole scene on every move
//
// `Reset` scans `entities` once at the start and fills internal buffers
// `BeforeEdit` runs before an entity moves so the index can subtract its old value
// `AfterEdit` runs after the entity moves so the index can add its new value
// `EvaluateScore` returns the current penalty in `O(1)`
// `Clone` makes a fresh empty copy with the same settings for fuzz checks and parallel runs
type StatefulIndex interface {
	Reset(entities []*entity.Entity)
	BeforeEdit(entityIdx int, e *entity.Entity, pose Pose)
	AfterEdit(entityIdx int, e *entity.Entity, pose Pose)
	EvaluateScore() Score
	Clone() StatefulIndex
}
