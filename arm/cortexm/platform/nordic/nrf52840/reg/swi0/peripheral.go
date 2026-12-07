//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && nrf52840

package swi0

import (
	"unsafe"
	"volatile"
)

var (
	Swi0 = (*_swi0)(unsafe.Pointer(uintptr(0x40014000)))
	Swi1 = (*_swi0)(unsafe.Pointer(uintptr(0x40015000)))
	Swi2 = (*_swi0)(unsafe.Pointer(uintptr(0x40016000)))
	Swi3 = (*_swi0)(unsafe.Pointer(uintptr(0x40017000)))
	Swi4 = (*_swi0)(unsafe.Pointer(uintptr(0x40018000)))
	Swi5 = (*_swi0)(unsafe.Pointer(uintptr(0x40019000)))

	Instances = [6]*_swi0{
		Swi0,
		Swi1,
		Swi2,
		Swi3,
		Swi4,
		Swi5,
	}
)

type _swi0 struct {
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
