//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && nrf52840

package approtect

import (
	"unsafe"
	"volatile"
)

var (
	Approtect = (*_approtect)(unsafe.Pointer(uintptr(0x40000000)))
)

type _approtect struct {
	_            [1360]byte
	Forceprotect RegisterForceprotectType
	_            [4]byte
	Disable      RegisterDisableType
}

// RegisterForceprotectType Software force enable APPROTECT mechanism until next reset.
type RegisterForceprotectType uint32

func (r *RegisterForceprotectType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterForceprotectType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterForceprotectType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterForceprotectType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterForceprotectType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterForceprotectFieldForceprotectEnumType uint8

const (
	// RegisterForceprotectFieldForceprotectEnumForce Software force enable APPROTECT mechanism
	RegisterForceprotectFieldForceprotectEnumForce RegisterForceprotectFieldForceprotectEnumType = 0x0

	RegisterForceprotectFieldForceprotectShift = 0
	RegisterForceprotectFieldForceprotectMask  = 0xff
)

// GetForceprotect Write 0x0 to force enable APPROTECT mechanism
func (r *RegisterForceprotectType) GetForceprotect() RegisterForceprotectFieldForceprotectEnumType {
	return RegisterForceprotectFieldForceprotectEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterForceprotectFieldForceprotectMask) >> RegisterForceprotectFieldForceprotectShift)
}

// SetForceprotect Write 0x0 to force enable APPROTECT mechanism
func (r *RegisterForceprotectType) SetForceprotect(value RegisterForceprotectFieldForceprotectEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterForceprotectFieldForceprotectMask)|(uint32(value)<<RegisterForceprotectFieldForceprotectShift))
}

// RegisterDisableType Software disable APPROTECT mechanism
type RegisterDisableType uint32

func (r *RegisterDisableType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDisableType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDisableType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDisableType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDisableType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterDisableFieldDisableEnumType uint8

const (
	// RegisterDisableFieldDisableEnumSwdisable Software disable APPROTECT mechanism
	RegisterDisableFieldDisableEnumSwdisable RegisterDisableFieldDisableEnumType = 0x5a

	RegisterDisableFieldDisableShift = 0
	RegisterDisableFieldDisableMask  = 0xff
)

// GetDisable Software disable APPROTECT mechanism
func (r *RegisterDisableType) GetDisable() RegisterDisableFieldDisableEnumType {
	return RegisterDisableFieldDisableEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterDisableFieldDisableMask) >> RegisterDisableFieldDisableShift)
}

// SetDisable Software disable APPROTECT mechanism
func (r *RegisterDisableType) SetDisable(value RegisterDisableFieldDisableEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDisableFieldDisableMask)|(uint32(value)<<RegisterDisableFieldDisableShift))
}
