//go:build arm && cortexm && cortexm33 && armv8m_main && thumb && rp2350

package hstx_fifo

import (
	"unsafe"
	"volatile"
)

var (
	HstxFifo = (*_hstxFifo)(unsafe.Pointer(uintptr(0x50600000)))
)

type _hstxFifo struct {
	Stat RegisterStatType
	Fifo RegisterFifoType
}

// RegisterStatType FIFO status
type RegisterStatType uint32

func (r *RegisterStatType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStatType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStatType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStatType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStatType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStatFieldLevelShift = 0
	RegisterStatFieldLevelMask  = 0xff
)

func (r *RegisterStatType) GetLevel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterStatFieldLevelMask) >> RegisterStatFieldLevelShift)
}

const (
	RegisterStatFieldFullShift = 8
	RegisterStatFieldFullMask  = 0x100
)

func (r *RegisterStatType) GetFull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatFieldFullMask) != 0
}

const (
	RegisterStatFieldEmptyShift = 9
	RegisterStatFieldEmptyMask  = 0x200
)

func (r *RegisterStatType) GetEmpty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatFieldEmptyMask) != 0
}

const (
	RegisterStatFieldWofShift = 10
	RegisterStatFieldWofMask  = 0x400
)

// GetWof FIFO was written when full. Write 1 to clear.
func (r *RegisterStatType) GetWof() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatFieldWofMask) != 0
}

// SetWof FIFO was written when full. Write 1 to clear.
func (r *RegisterStatType) SetWof(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterStatFieldWofMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterStatFieldWofMask)
	}
}

// RegisterFifoType Write access to FIFO
type RegisterFifoType uint32

func (r *RegisterFifoType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFifoType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFifoType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFifoType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFifoType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFifoFieldFifoShift = 0
	RegisterFifoFieldFifoMask  = 0xffffffff
)

func (r *RegisterFifoType) SetFifo(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFifoFieldFifoMask)|(uint32(value)<<RegisterFifoFieldFifoShift))
}
