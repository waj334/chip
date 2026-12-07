//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && nrf52840

package fpu

import (
	"unsafe"
	"volatile"
)

var (
	Fpu = (*_fpu)(unsafe.Pointer(uintptr(0x40026000)))
)

type _fpu struct {
	Unused RegisterUnusedType
}

// RegisterUnusedType Unused.
type RegisterUnusedType uint32

func (r *RegisterUnusedType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUnusedType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUnusedType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUnusedType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUnusedType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}
