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

func (r *RegisterWpclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWpclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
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

// SetWp Write Protection Clear
func (r *RegisterWpclrType) SetWp(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWpclrFieldWpMask)|(uint32(value)<<RegisterWpclrFieldWpShift))
}

// RegisterWpsetType Write Protection Set
type RegisterWpsetType uint32

func (r *RegisterWpsetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWpsetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWpsetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWpsetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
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
func (r *RegisterWpsetType) SetWp(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWpsetFieldWpMask)|(uint32(value)<<RegisterWpsetFieldWpShift))
}
