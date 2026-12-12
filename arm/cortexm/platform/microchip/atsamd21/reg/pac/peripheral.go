//go:build arm && cortexm && cortexm0 && cortexm0plus && armv6m && thumb && (atsamd21j18a || atsamd21e15a || atsamd21e15b || atsamd21e15bu || atsamd21e15cu || atsamd21e15l || atsamd21e16a || atsamd21e16b || atsamd21e16bu || atsamd21e16cu || atsamd21e16l || atsamd21e17a || atsamd21e17d || atsamd21e17du || atsamd21e17l || atsamd21e18a || atsamd21g15a || atsamd21g15b || atsamd21g15l || atsamd21g16a || atsamd21g16b || atsamd21g16l || atsamd21g17a || atsamd21g17au || atsamd21g17d || atsamd21g17l || atsamd21g18a || atsamd21g18au || atsamd21j15a || atsamd21j15b || atsamd21j16a || atsamd21j16b || atsamd21j17a || atsamd21j17d)

package pac

import (
	"unsafe"
	"volatile"
)

var (
	Pac0 = (*_pac)(unsafe.Pointer(uintptr(0x40000000)))
	Pac1 = (*_pac)(unsafe.Pointer(uintptr(0x41000000)))
	Pac2 = (*_pac)(unsafe.Pointer(uintptr(0x42000000)))

	Instances = [3]*_pac{
		Pac0,
		Pac1,
		Pac2,
	}
)

type _pac struct {
	Wpclr RegisterWpclrType
	Wpset RegisterWpsetType
}

// RegisterWpclrType Write Protection Clear
type RegisterWpclrType uint32

func (r *RegisterWpclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWpclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterWpclrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterWpclrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterWpclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWpclrFieldWpShift = 1
	RegisterWpclrFieldWpMask  = 0xfffffffe
)

// GetWp Write Protection Clear
func (r *RegisterWpclrType) GetWp() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWpclrFieldWpMask) >> RegisterWpclrFieldWpShift)
}

// ClearWp Write Protection Clear
//
// ClearWp clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterWpclrType) ClearWp(bits uint32) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterWpclrFieldWpShift) & RegisterWpclrFieldWpMask))
}

// RegisterWpsetType Write Protection Set
type RegisterWpsetType uint32

func (r *RegisterWpsetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWpsetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterWpsetType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterWpsetType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterWpsetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWpsetFieldWpShift = 1
	RegisterWpsetFieldWpMask  = 0xfffffffe
)

// GetWp Write Protection Set
func (r *RegisterWpsetType) GetWp() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWpsetFieldWpMask) >> RegisterWpsetFieldWpShift)
}

// SetWp Write Protection Set
//
// SetWp sets the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterWpsetType) SetWp(bits uint32) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterWpsetFieldWpShift) & RegisterWpsetFieldWpMask))
}
