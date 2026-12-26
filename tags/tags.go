package tags

import (
	"math/bits"
	"slices"
	"strconv"
	"strings"
)

// `MaxTagID` is the largest valid 0-based tag id stored in `Mask`
const MaxTagID = 65535

type Mask struct {
	// tags which are used more often than others
	fastBits uint64

	// use this if there are more than 64 tags
	dynamicIDs []uint16
}

// `NewMask` builds a `Mask` containing all valid ids from `tagIDs`
func NewMask(tagIDs ...int) Mask {
	var m Mask
	for _, id := range tagIDs {
		m = m.With(id)
	}
	return m
}

// `HasTags` reports whether `m` contains at least one tag id
func (m Mask) HasTags() bool {
	return m.fastBits != 0 || len(m.dynamicIDs) > 0
}

// `HasID` reports whether `m` contains `tagID`
func (m Mask) HasID(tagID int) bool {
	if tagID < 0 || tagID > MaxTagID {
		return false
	}
	if tagID < 64 {
		// #nosec G115 -- `tagID` is bounded to `[0, 63]`
		return (m.fastBits & (1 << uint64(tagID))) != 0
	}
	// #nosec G115 -- `tagID` is bounded to `[64, MaxTagID]`
	_, found := slices.BinarySearch(m.dynamicIDs, uint16(tagID))
	return found
}

// `Has` reports whether `m` contains all tags from `other`
func (m Mask) Has(other Mask) bool {
	if (m.fastBits & other.fastBits) != other.fastBits {
		return false
	}

	if len(other.dynamicIDs) == 0 {
		return true
	}

	i, j := 0, 0
	lenM := len(m.dynamicIDs)
	lenOther := len(other.dynamicIDs)

	for i < lenM && j < lenOther {
		mVal := m.dynamicIDs[i]
		otherVal := other.dynamicIDs[j]

		if mVal < otherVal {
			i++
		} else if mVal > otherVal {
			return false
		} else {
			i++
			j++
		}
	}

	return j == lenOther
}

// `HasAny` reports whether `m` shares at least one tag with `other`
func (m Mask) HasAny(other Mask) bool {
	if (m.fastBits & other.fastBits) != 0 {
		return true
	}
	i, j := 0, 0
	for i < len(m.dynamicIDs) && j < len(other.dynamicIDs) {
		mv := m.dynamicIDs[i]
		ov := other.dynamicIDs[j]
		if mv < ov {
			i++
		} else if mv > ov {
			j++
		} else {
			return true
		}
	}
	return false
}

// `With` returns a copy of `m` with `tagID` added
// ids outside `[0, MaxTagID]` are ignored
func (m Mask) With(tagID int) Mask {
	if tagID < 0 || tagID > MaxTagID {
		return m
	}

	if tagID < 64 {
		// #nosec G115 -- safe because `tagID` is bounded to `[0, 63]`
		m.fastBits |= (1 << uint64(tagID))
		return m
	}

	// #nosec G115 -- safe because `tagID` is bounded to `[64, MaxTagID]`
	dynID := uint16(tagID)
	idx, found := slices.BinarySearch(m.dynamicIDs, dynID)
	if !found {
		// create independent slice to ensure branching works
		oldDyn := m.dynamicIDs
		m.dynamicIDs = make([]uint16, len(oldDyn)+1)

		copy(m.dynamicIDs[:idx], oldDyn[:idx])
		copy(m.dynamicIDs[idx+1:], oldDyn[idx:])
		m.dynamicIDs[idx] = dynID
	}

	return m
}

// `Without` returns a copy of `m` with `tagID` removed
func (m Mask) Without(tagID int) Mask {
	if tagID < 0 || tagID > MaxTagID {
		return m
	}
	if tagID < 64 {
		// #nosec G115 -- safe because `tagID` is bounded to `[0, 63]`
		m.fastBits &^= (1 << uint64(tagID))
		return m
	}
	// #nosec G115 -- safe because `tagID` is bounded to `[64, MaxTagID]`
	dynID := uint16(tagID)
	idx, found := slices.BinarySearch(m.dynamicIDs, dynID)
	if !found {
		return m
	}
	if len(m.dynamicIDs) == 1 {
		m.dynamicIDs = nil
		return m
	}
	oldDyn := m.dynamicIDs
	m.dynamicIDs = make([]uint16, len(oldDyn)-1)
	copy(m.dynamicIDs[:idx], oldDyn[:idx])
	copy(m.dynamicIDs[idx:], oldDyn[idx+1:])
	return m
}

// `Union` returns a `Mask` containing all tags from `m` and `other`
func (m Mask) Union(other Mask) Mask {
	out := Mask{fastBits: m.fastBits | other.fastBits}
	if len(other.dynamicIDs) == 0 {
		out.dynamicIDs = m.dynamicIDs
		return out
	}
	if len(m.dynamicIDs) == 0 {
		out.dynamicIDs = other.dynamicIDs
		return out
	}
	merged := make([]uint16, 0, len(m.dynamicIDs)+len(other.dynamicIDs))
	i, j := 0, 0
	for i < len(m.dynamicIDs) && j < len(other.dynamicIDs) {
		mv := m.dynamicIDs[i]
		ov := other.dynamicIDs[j]
		if mv < ov {
			merged = append(merged, mv)
			i++
		} else if mv > ov {
			merged = append(merged, ov)
			j++
		} else {
			merged = append(merged, mv)
			i++
			j++
		}
	}
	merged = append(merged, m.dynamicIDs[i:]...)
	merged = append(merged, other.dynamicIDs[j:]...)
	out.dynamicIDs = merged
	return out
}

// `Equal` reports whether `m` and `other` contain the exact same tags
func (m Mask) Equal(other Mask) bool {
	return m.fastBits == other.fastBits && slices.Equal(m.dynamicIDs, other.dynamicIDs)
}

// `Count` returns the total number of set tags in `m`
func (m Mask) Count() int {
	return bits.OnesCount64(m.fastBits) + len(m.dynamicIDs)
}

// `String` formats set tag ids in ascending order
func (m Mask) String() string {
	if !m.HasTags() {
		return "{}"
	}
	var b strings.Builder
	b.WriteByte('{')
	first := true
	fb := m.fastBits
	for fb != 0 {
		id := bits.TrailingZeros64(fb)
		if !first {
			b.WriteString(", ")
		}
		b.WriteString(strconv.Itoa(id))
		first = false
		fb &= fb - 1
	}
	for _, id := range m.dynamicIDs {
		if !first {
			b.WriteString(", ")
		}
		b.WriteString(strconv.Itoa(int(id)))
		first = false
	}
	b.WriteByte('}')
	return b.String()
}
