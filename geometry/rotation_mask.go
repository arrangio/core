package geometry

import "math/bits"

const (
	RotNone  RotationMask = 1 << 0
	RotAll24 RotationMask = (1 << 24) - 1
)

// '1' in i-th bit of `RotationMask` means that rotation
// `rotationMatrices[i]` is allowed, '0' - disallowed
type RotationMask uint32

var RotAxisX = axisRotationMask(0) // allows rotation only around the axis X
var RotAxisY = axisRotationMask(1) // allows rotation only around the axis Y
var RotAxisZ = axisRotationMask(2) // allows rotation only around the axis Z

func axisRotationMask(axis uint8) RotationMask {
	if axis >= 3 {
		return 0
	}
	var mask RotationMask
	mask = 0
	for i := 0; i < 24; i++ {
		if rotationMatrices[i][axis][axis] == 1 {
			mask |= 1 << i
		}
	}
	return mask
}

// return true if entity can rotate, false otherwise
func (m RotationMask) CanRotate() bool {
	m &= RotAll24
	return (m & (m - 1)) != 0
}

// check whether `rotationMatrices[rot]` is allowed
func (m RotationMask) Allows(rot uint8) bool {
	if rot >= 24 {
		return false
	}
	return (m & (1 << rot)) != 0
}

// how many rotations are allowed
func (m RotationMask) Count() int {
	// bitwise AND to erase 8 high bits
	return bits.OnesCount32(uint32(m & RotAll24))
}

// return n-th allowed rotation if n <= allowed rotations
func (m RotationMask) Nth(n int) (uint8, bool) {
	if n < 0 || n >= 24 {
		return 0, false
	}
	x := m & RotAll24
	for i := 0; i < n && x != 0; i++ {
		x &= (x - 1)
	}
	if x == 0 {
		return 0, false
	}
	return uint8(bits.TrailingZeros32(uint32(x))), true // #nosec G115 -- bounded to `[0, 23]`
}

func (m RotationMask) Without(rot uint8) RotationMask {
	if rot >= 24 {
		return m
	}
	return m &^ (1 << rot)
}

// `Normalize` masks out high bits and falls back to `RotNone` when empty
func (m RotationMask) Normalize() RotationMask {
	m &= RotAll24
	if m == 0 {
		return RotNone
	}
	return m
}

// `First` returns the lowest allowed rotation index after normalizing `m`
func (m RotationMask) First() uint8 {
	return uint8(bits.TrailingZeros32(uint32(m.Normalize()))) // #nosec G115 -- bounded to `[0, 23]`
}
