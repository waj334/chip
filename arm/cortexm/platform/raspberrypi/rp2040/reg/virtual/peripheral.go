//go:build arm && cortexm && cortexm0 && cortexm0plus && armv6m && thumb && rp2040

package virtual

import (
	"unsafe"
	"volatile"
)

var (
	Virtual = (*_virtual)(unsafe.Pointer(uintptr(0x0)))
)

type _virtual struct {
	Dummy RegisterDummyType
}

// RegisterDummyType Dummy register for schema compliance
type RegisterDummyType uint32

func (r *RegisterDummyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDummyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDummyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDummyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDummyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDummyFieldDummyShift = 0
	RegisterDummyFieldDummyMask  = 0xffffffff
)

func (r *RegisterDummyType) GetDummy() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDummyFieldDummyMask) >> RegisterDummyFieldDummyShift)
}
