//go:build xtensa && lx6 && atomics && (esp32 || esp32qemu)

package nrx

import (
	"unsafe"
	"volatile"
)

var (
	Nrx = (*_nrx)(unsafe.Pointer(uintptr(0x3ff5cc00)))
)

type _nrx struct {
	_         [212]byte
	Nrxpdctrl RegisterNrxpdctrlType
}

// RegisterNrxpdctrlType WiFi RX control register
type RegisterNrxpdctrlType uint32

func (r *RegisterNrxpdctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNrxpdctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNrxpdctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNrxpdctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNrxpdctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNrxpdctrlFieldDemapforcepdShift = 0
	RegisterNrxpdctrlFieldDemapforcepdMask  = 0x1
)

func (r *RegisterNrxpdctrlType) GetDemapforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNrxpdctrlFieldDemapforcepdMask) != 0
}

func (r *RegisterNrxpdctrlType) SetDemapforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNrxpdctrlFieldDemapforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNrxpdctrlFieldDemapforcepdMask)
	}
}

const (
	RegisterNrxpdctrlFieldDemapforcepuShift = 1
	RegisterNrxpdctrlFieldDemapforcepuMask  = 0x2
)

func (r *RegisterNrxpdctrlType) GetDemapforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNrxpdctrlFieldDemapforcepuMask) != 0
}

func (r *RegisterNrxpdctrlType) SetDemapforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNrxpdctrlFieldDemapforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNrxpdctrlFieldDemapforcepuMask)
	}
}

const (
	RegisterNrxpdctrlFieldVitforcepdShift = 2
	RegisterNrxpdctrlFieldVitforcepdMask  = 0x4
)

func (r *RegisterNrxpdctrlType) GetVitforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNrxpdctrlFieldVitforcepdMask) != 0
}

func (r *RegisterNrxpdctrlType) SetVitforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNrxpdctrlFieldVitforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNrxpdctrlFieldVitforcepdMask)
	}
}

const (
	RegisterNrxpdctrlFieldVitforcepuShift = 3
	RegisterNrxpdctrlFieldVitforcepuMask  = 0x8
)

func (r *RegisterNrxpdctrlType) GetVitforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNrxpdctrlFieldVitforcepuMask) != 0
}

func (r *RegisterNrxpdctrlType) SetVitforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNrxpdctrlFieldVitforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNrxpdctrlFieldVitforcepuMask)
	}
}

const (
	RegisterNrxpdctrlFieldRxrotforcepdShift = 4
	RegisterNrxpdctrlFieldRxrotforcepdMask  = 0x10
)

func (r *RegisterNrxpdctrlType) GetRxrotforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNrxpdctrlFieldRxrotforcepdMask) != 0
}

func (r *RegisterNrxpdctrlType) SetRxrotforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNrxpdctrlFieldRxrotforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNrxpdctrlFieldRxrotforcepdMask)
	}
}

const (
	RegisterNrxpdctrlFieldRxrotforcepuShift = 5
	RegisterNrxpdctrlFieldRxrotforcepuMask  = 0x20
)

func (r *RegisterNrxpdctrlType) GetRxrotforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNrxpdctrlFieldRxrotforcepuMask) != 0
}

func (r *RegisterNrxpdctrlType) SetRxrotforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNrxpdctrlFieldRxrotforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNrxpdctrlFieldRxrotforcepuMask)
	}
}

const (
	RegisterNrxpdctrlFieldChanestforcepdShift = 6
	RegisterNrxpdctrlFieldChanestforcepdMask  = 0x40
)

func (r *RegisterNrxpdctrlType) GetChanestforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNrxpdctrlFieldChanestforcepdMask) != 0
}

func (r *RegisterNrxpdctrlType) SetChanestforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNrxpdctrlFieldChanestforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNrxpdctrlFieldChanestforcepdMask)
	}
}

const (
	RegisterNrxpdctrlFieldChanestforcepuShift = 7
	RegisterNrxpdctrlFieldChanestforcepuMask  = 0x80
)

func (r *RegisterNrxpdctrlType) GetChanestforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNrxpdctrlFieldChanestforcepuMask) != 0
}

func (r *RegisterNrxpdctrlType) SetChanestforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNrxpdctrlFieldChanestforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNrxpdctrlFieldChanestforcepuMask)
	}
}
