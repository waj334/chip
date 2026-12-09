//go:build xtensa && lx7 && atomics && (esp32s3 || esp32s3qemu)

package rng

import (
	"unsafe"
	"volatile"
)

var (
	Rng = (*_rng)(unsafe.Pointer(uintptr(0x60034f6c)))
)

type _rng struct {
	_    [272]byte
	Data RegisterDataType
}

// RegisterDataType Random number data
type RegisterDataType uint32

func (r *RegisterDataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}
