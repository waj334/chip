//go:build xtensa && lx7 && atomics && (esp32s3 || esp32s3qemu)

package bb

import (
	"unsafe"
	"volatile"
)

var (
	Bb = (*_bb)(unsafe.Pointer(uintptr(0x6001d000)))
)

type _bb struct {
	_        [84]byte
	Bbpdctrl RegisterBbpdctrlType
}

// RegisterBbpdctrlType Baseband control register
type RegisterBbpdctrlType uint32

func (r *RegisterBbpdctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBbpdctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBbpdctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBbpdctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBbpdctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBbpdctrlFieldDcestforcepdShift = 0
	RegisterBbpdctrlFieldDcestforcepdMask  = 0x1
)

func (r *RegisterBbpdctrlType) GetDcestforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBbpdctrlFieldDcestforcepdMask) != 0
}

func (r *RegisterBbpdctrlType) SetDcestforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBbpdctrlFieldDcestforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBbpdctrlFieldDcestforcepdMask)
	}
}

const (
	RegisterBbpdctrlFieldDcestforcepuShift = 1
	RegisterBbpdctrlFieldDcestforcepuMask  = 0x2
)

func (r *RegisterBbpdctrlType) GetDcestforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBbpdctrlFieldDcestforcepuMask) != 0
}

func (r *RegisterBbpdctrlType) SetDcestforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBbpdctrlFieldDcestforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBbpdctrlFieldDcestforcepuMask)
	}
}

const (
	RegisterBbpdctrlFieldFftforcepdShift = 2
	RegisterBbpdctrlFieldFftforcepdMask  = 0x4
)

func (r *RegisterBbpdctrlType) GetFftforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBbpdctrlFieldFftforcepdMask) != 0
}

func (r *RegisterBbpdctrlType) SetFftforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBbpdctrlFieldFftforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBbpdctrlFieldFftforcepdMask)
	}
}

const (
	RegisterBbpdctrlFieldFftforcepuShift = 3
	RegisterBbpdctrlFieldFftforcepuMask  = 0x8
)

func (r *RegisterBbpdctrlType) GetFftforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBbpdctrlFieldFftforcepuMask) != 0
}

func (r *RegisterBbpdctrlType) SetFftforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBbpdctrlFieldFftforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBbpdctrlFieldFftforcepuMask)
	}
}
