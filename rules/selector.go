package rules

import (
	"github.com/arrangio/core/entity"
	"github.com/arrangio/core/tags"
	"github.com/arrangio/core/zones"
)

// `Selector` filters entities or zones by ID, tag mask, or `MatchAny`
// `TargetID == 0` means unset (valid entity and zone IDs start at 1)
type Selector struct {
	TargetID uint64
	Mask     tags.Mask
	MatchAny bool
}

func (s *Selector) matches(id uint64, mask tags.Mask) bool {
	if s.MatchAny {
		return true
	}
	if s.TargetID != 0 && id != s.TargetID {
		return false
	}

	if s.Mask.HasTags() && !mask.Has(s.Mask) {
		return false
	}

	if s.TargetID == 0 && !s.Mask.HasTags() {
		return false
	}

	return true
}

func (s *Selector) Matches(e *entity.Entity) bool {
	return s.matches(e.ID, e.Tags)
}

func (s *Selector) MatchesZone(z *zones.Zone) bool {
	return s.matches(z.ID, z.Tags)
}

// `ByID` builds a `Selector` matching a single entity or zone ID (`0` means unset)
func ByID(id uint64) Selector {
	return Selector{TargetID: id}
}

// `IsDirectID` reports whether `s` selects only one entity by `TargetID`
func (s Selector) IsDirectID() bool {
	return !s.MatchAny && s.TargetID != 0 && !s.Mask.HasTags()
}
