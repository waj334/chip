//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && nrf52840

package acl

import (
	"unsafe"
	"volatile"
)

var (
	Acl = (*_acl)(unsafe.Pointer(uintptr(0x4001e000)))
)

type _acl struct {
	_   [2048]byte
	Acl [8]_subAcl
}

type _subAcl struct {
	Addr RegisterAddrType
	Size RegisterSizeType
	Perm RegisterPermType
	_    [4]byte
}

// RegisterAddrType Description cluster: Start address of region to protect. The start address must be word-aligned.
type RegisterAddrType uint32

func (r *RegisterAddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAddrFieldAddrShift = 0
	RegisterAddrFieldAddrMask  = 0xffffffff
)

// GetAddr Start address of flash region n. The start address must point to a flash page boundary.
func (r *RegisterAddrType) GetAddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAddrFieldAddrMask) >> RegisterAddrFieldAddrShift)
}

// SetAddr Start address of flash region n. The start address must point to a flash page boundary.
func (r *RegisterAddrType) SetAddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddrFieldAddrMask)|(uint32(value)<<RegisterAddrFieldAddrShift))
}

// RegisterSizeType Description cluster: Size of region to protect counting from address ACL[n].ADDR. Write '0' as no effect.
type RegisterSizeType uint32

func (r *RegisterSizeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSizeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSizeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSizeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSizeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSizeFieldSizeShift = 0
	RegisterSizeFieldSizeMask  = 0xffffffff
)

// GetSize Size of flash region n in bytes. Must be a multiple of the flash page size.
func (r *RegisterSizeType) GetSize() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSizeFieldSizeMask) >> RegisterSizeFieldSizeShift)
}

// SetSize Size of flash region n in bytes. Must be a multiple of the flash page size.
func (r *RegisterSizeType) SetSize(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSizeFieldSizeMask)|(uint32(value)<<RegisterSizeFieldSizeShift))
}

// RegisterPermType Description cluster: Access permissions for region n as defined by start address ACL[n].ADDR and size ACL[n].SIZE
type RegisterPermType uint32

func (r *RegisterPermType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPermType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPermType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPermType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPermType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPermFieldWriteEnumType bool

const (
	// RegisterPermFieldWriteEnumEnable Allow write and erase instructions to region n
	RegisterPermFieldWriteEnumEnable RegisterPermFieldWriteEnumType = false

	// RegisterPermFieldWriteEnumDisable Block write and erase instructions to region n
	RegisterPermFieldWriteEnumDisable RegisterPermFieldWriteEnumType = true

	RegisterPermFieldWriteShift = 1
	RegisterPermFieldWriteMask  = 0x2
)

// GetWrite Configure write and erase permissions for region n. Write '0' has no effect.
func (r *RegisterPermType) GetWrite() RegisterPermFieldWriteEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPermFieldWriteMask) != 0
}

// SetWrite Configure write and erase permissions for region n. Write '0' has no effect.
func (r *RegisterPermType) SetWrite(value RegisterPermFieldWriteEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPermFieldWriteMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPermFieldWriteMask)
	}
}

type RegisterPermFieldReadEnumType bool

const (
	// RegisterPermFieldReadEnumEnable Allow read instructions to region n
	RegisterPermFieldReadEnumEnable RegisterPermFieldReadEnumType = false

	// RegisterPermFieldReadEnumDisable Block read instructions to region n
	RegisterPermFieldReadEnumDisable RegisterPermFieldReadEnumType = true

	RegisterPermFieldReadShift = 2
	RegisterPermFieldReadMask  = 0x4
)

// GetRead Configure read permissions for region n. Write '0' has no effect.
func (r *RegisterPermType) GetRead() RegisterPermFieldReadEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPermFieldReadMask) != 0
}

// SetRead Configure read permissions for region n. Write '0' has no effect.
func (r *RegisterPermType) SetRead(value RegisterPermFieldReadEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPermFieldReadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPermFieldReadMask)
	}
}
