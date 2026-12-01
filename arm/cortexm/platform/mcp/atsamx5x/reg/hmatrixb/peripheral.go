//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && (atsame54p20a || atsamd51g18a || atsamd51g19a || atsamd51j18a || atsamd51j19a || atsamd51j20a || atsamd51n19a || atsamd51n20a || atsamd51p19a || atsamd51p20a || atsame51g18a || atsame51g19a || atsame51j18a || atsame51j19a || atsame51j20a || atsame51n19a || atsame51n20a || atsame53j18a || atsame53j19a || atsame53j20a || atsame53n19a || atsame53n20a || atsame54n19a || atsame54n20a || atsame54p19a)

package hmatrixb

import (
	"unsafe"
	"volatile"
)

var (
	Hmatrixb = (*_hmatrixb)(unsafe.Pointer(uintptr(0x4100c000)))
)

type _hmatrixb struct {
	_   [128]byte
	Prs [16]_subPrs
}

type _subPrs struct {
	Pras RegisterPrasType
	Prbs RegisterPrbsType
}

// RegisterPrasType Priority A for Slave
type RegisterPrasType uint32

func (r *RegisterPrasType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPrasType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPrasType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPrasType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPrasType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterPrbsType Priority B for Slave
type RegisterPrbsType uint32

func (r *RegisterPrbsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPrbsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPrbsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPrbsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPrbsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}
