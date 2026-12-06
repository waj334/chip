//go:build arm && cortexm && cortexm0 && cortexm0plus && armv6m && thumb && rp2040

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
	Platform     RegisterPlatformType
	_            [56]byte
	Gitrefrp2040 RegisterGitrefrp2040Type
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
	RegisterChipidFieldManufacturerShift = 0
	RegisterChipidFieldManufacturerMask  = 0xfff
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

// RegisterPlatformType Platform register. Allows software to know what environment it is running in.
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

// RegisterGitrefrp2040Type Git hash of the chip source. Used to identify chip version.
type RegisterGitrefrp2040Type uint32

func (r *RegisterGitrefrp2040Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGitrefrp2040Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGitrefrp2040Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGitrefrp2040Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGitrefrp2040Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGitrefrp2040FieldGitrefrp2040Shift = 0
	RegisterGitrefrp2040FieldGitrefrp2040Mask  = 0xffffffff
)

func (r *RegisterGitrefrp2040Type) GetGitrefrp2040() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterGitrefrp2040FieldGitrefrp2040Mask) >> RegisterGitrefrp2040FieldGitrefrp2040Shift)
}
