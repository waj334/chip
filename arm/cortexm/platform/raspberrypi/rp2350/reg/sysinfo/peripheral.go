//go:build arm && cortexm && cortexm33 && armv8m_main && thumb && rp2350

package sysinfo

import (
	"unsafe"
	"volatile"
)

var (
	Sysinfo = (*_sysinfo)(unsafe.Pointer(uintptr(0x40000000)))
)

type _sysinfo struct {
	Chipid       RegisterChipidType
	Packagesel   RegisterPackageselType
	Platform     RegisterPlatformType
	_            [8]byte
	Gitrefrp2350 RegisterGitrefrp2350Type
}

// RegisterChipidType JEDEC JEP-106 compliant chip identifier.
type RegisterChipidType uint32

func (r *RegisterChipidType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterChipidType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterChipidType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterChipidType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterChipidType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterChipidFieldStopbitShift = 0
	RegisterChipidFieldStopbitMask  = 0x1
)

func (r *RegisterChipidType) GetStopbit() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChipidFieldStopbitMask) != 0
}

const (
	RegisterChipidFieldManufacturerShift = 1
	RegisterChipidFieldManufacturerMask  = 0xffe
)

func (r *RegisterChipidType) GetManufacturer() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterChipidFieldManufacturerMask) >> RegisterChipidFieldManufacturerShift)
}

const (
	RegisterChipidFieldPartShift = 12
	RegisterChipidFieldPartMask  = 0xffff000
)

func (r *RegisterChipidType) GetPart() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterChipidFieldPartMask) >> RegisterChipidFieldPartShift)
}

const (
	RegisterChipidFieldRevisionShift = 28
	RegisterChipidFieldRevisionMask  = 0xf0000000
)

func (r *RegisterChipidType) GetRevision() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterChipidFieldRevisionMask) >> RegisterChipidFieldRevisionShift)
}

// RegisterPackageselType Package selection indicator, 0 = QFN80, 1 = QFN60
type RegisterPackageselType uint32

func (r *RegisterPackageselType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPackageselType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPackageselType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPackageselType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPackageselType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPackageselFieldPackageselShift = 0
	RegisterPackageselFieldPackageselMask  = 0x1
)

func (r *RegisterPackageselType) GetPackagesel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPackageselFieldPackageselMask) != 0
}

// RegisterPlatformType Platform register. Allows software to know what environment it is running in during pre-production development. Post-production, the PLATFORM is always ASIC, non-SIM.
type RegisterPlatformType uint32

func (r *RegisterPlatformType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPlatformType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPlatformType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPlatformType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPlatformType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPlatformFieldFpgaShift = 0
	RegisterPlatformFieldFpgaMask  = 0x1
)

func (r *RegisterPlatformType) GetFpga() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPlatformFieldFpgaMask) != 0
}

const (
	RegisterPlatformFieldAsicShift = 1
	RegisterPlatformFieldAsicMask  = 0x2
)

func (r *RegisterPlatformType) GetAsic() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPlatformFieldAsicMask) != 0
}

const (
	RegisterPlatformFieldHdlsimShift = 2
	RegisterPlatformFieldHdlsimMask  = 0x4
)

func (r *RegisterPlatformType) GetHdlsim() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPlatformFieldHdlsimMask) != 0
}

const (
	RegisterPlatformFieldBatchsimShift = 3
	RegisterPlatformFieldBatchsimMask  = 0x8
)

func (r *RegisterPlatformType) GetBatchsim() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPlatformFieldBatchsimMask) != 0
}

const (
	RegisterPlatformFieldGatesimShift = 4
	RegisterPlatformFieldGatesimMask  = 0x10
)

func (r *RegisterPlatformType) GetGatesim() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPlatformFieldGatesimMask) != 0
}

// RegisterGitrefrp2350Type Git hash of the chip source. Used to identify chip version.
type RegisterGitrefrp2350Type uint32

func (r *RegisterGitrefrp2350Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGitrefrp2350Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGitrefrp2350Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGitrefrp2350Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGitrefrp2350Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGitrefrp2350FieldGitrefrp2350Shift = 0
	RegisterGitrefrp2350FieldGitrefrp2350Mask  = 0xffffffff
)

func (r *RegisterGitrefrp2350Type) GetGitrefrp2350() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterGitrefrp2350FieldGitrefrp2350Mask) >> RegisterGitrefrp2350FieldGitrefrp2350Shift)
}
