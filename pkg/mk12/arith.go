package mk12

const WordMask uint16 = 0o7777

// Add performs 12-bit unsigned addition on two values stored as uint16.
// Returns the 12-bit sum and a carry flag indicating 12-bit overflow.
func Add(a, b uint16) (x uint16, c bool) {
	x = (a & WordMask) + (b & WordMask)
	if x > WordMask {
		c = true
		x &= WordMask
	}
	return x, c
}

// Complement returns the 12-bit one's complement of a.
func Complement(a uint16) uint16 {
	return (a ^ WordMask) & WordMask
}

// RotateRight rotates the 12-bit value a and link bit l right by 1 bit.
func RotateRight(a uint16, l bool) (x uint16, y bool) {
	if a&1 == 1 {
		y = true
	}
	x = (a & WordMask) >> 1
	if l {
		x |= 0b100000000000
	}
	return x, y
}

// RotateLeft rotates the 12-bit value a and link bit l left by 1 bit.
func RotateLeft(a uint16, l bool) (x uint16, y bool) {
	if (a>>11)&1 == 1 {
		y = true
	}
	x = (a << 1) & WordMask
	if l {
		x |= 0b1
	}
	return x, y
}
