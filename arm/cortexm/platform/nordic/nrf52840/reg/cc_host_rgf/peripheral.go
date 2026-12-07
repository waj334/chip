//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && nrf52840

package cc_host_rgf

import (
	"unsafe"
	"volatile"
)

var (
	CcHostRgf = (*_ccHostRgf)(unsafe.Pointer(uintptr(0x5002a000)))
)

type _ccHostRgf struct {
	_                [6712]byte
	Hostcryptokeysel RegisterHostcryptokeyselType
	_                [16]byte
	Hostiotkprtllock RegisterHostiotkprtllockType
	Hostiotkdr0      RegisterHostiotkdr0Type
	Hostiotkdr1      RegisterHostiotkdr1Type
	Hostiotkdr2      RegisterHostiotkdr2Type
	Hostiotkdr3      RegisterHostiotkdr3Type
	Hostiotlcs       RegisterHostiotlcsType
}

// RegisterHostcryptokeyselType AES hardware key select
type RegisterHostcryptokeyselType uint32

func (r *RegisterHostcryptokeyselType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostcryptokeyselType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostcryptokeyselType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostcryptokeyselType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostcryptokeyselType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterHostcryptokeyselFieldHost_cryptokey_selEnumType uint8

const (
	// RegisterHostcryptokeyselFieldHostcryptokeyselEnumK_dr Use device root key K_DR from CRYPTOCELL AO power domain
	RegisterHostcryptokeyselFieldHostcryptokeyselEnumK_dr RegisterHostcryptokeyselFieldHost_cryptokey_selEnumType = 0x0

	// RegisterHostcryptokeyselFieldHostcryptokeyselEnumK_prtl Use hard-coded RTL key K_PRTL
	RegisterHostcryptokeyselFieldHostcryptokeyselEnumK_prtl RegisterHostcryptokeyselFieldHost_cryptokey_selEnumType = 0x1

	// RegisterHostcryptokeyselFieldHostcryptokeyselEnumSession Use provided session key
	RegisterHostcryptokeyselFieldHostcryptokeyselEnumSession RegisterHostcryptokeyselFieldHost_cryptokey_selEnumType = 0x2

	RegisterHostcryptokeyselFieldHostcryptokeyselShift = 0
	RegisterHostcryptokeyselFieldHostcryptokeyselMask  = 0x3
)

// GetHostcryptokeysel Select the source of the HW key that is used by the AES engine
func (r *RegisterHostcryptokeyselType) GetHostcryptokeysel() RegisterHostcryptokeyselFieldHost_cryptokey_selEnumType {
	return RegisterHostcryptokeyselFieldHost_cryptokey_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterHostcryptokeyselFieldHostcryptokeyselMask) >> RegisterHostcryptokeyselFieldHostcryptokeyselShift)
}

// SetHostcryptokeysel Select the source of the HW key that is used by the AES engine
func (r *RegisterHostcryptokeyselType) SetHostcryptokeysel(value RegisterHostcryptokeyselFieldHost_cryptokey_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostcryptokeyselFieldHostcryptokeyselMask)|(uint32(value)<<RegisterHostcryptokeyselFieldHostcryptokeyselShift))
}

// RegisterHostiotkprtllockType This write-once register is the K_PRTL lock register. When this register is set, K_PRTL cannot be used and a zeroed key will be used instead. The value of this register is saved in the CRYPTOCELL AO power domain.
type RegisterHostiotkprtllockType uint32

func (r *RegisterHostiotkprtllockType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostiotkprtllockType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostiotkprtllockType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostiotkprtllockType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostiotkprtllockType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterHostiotkprtllockFieldHost_iot_kprtl_lockEnumType bool

const (
	// RegisterHostiotkprtllockFieldHostiotkprtllockEnumDisabled K_PRTL can be selected for use from register HOST_CRYPTOKEY_SEL
	RegisterHostiotkprtllockFieldHostiotkprtllockEnumDisabled RegisterHostiotkprtllockFieldHost_iot_kprtl_lockEnumType = false

	// RegisterHostiotkprtllockFieldHostiotkprtllockEnumEnabled K_PRTL has been locked until next power-on reset (POR). If K_PRTL is selected anyway, a zeroed key will be used instead.
	RegisterHostiotkprtllockFieldHostiotkprtllockEnumEnabled RegisterHostiotkprtllockFieldHost_iot_kprtl_lockEnumType = true

	RegisterHostiotkprtllockFieldHostiotkprtllockShift = 0
	RegisterHostiotkprtllockFieldHostiotkprtllockMask  = 0x1
)

// GetHostiotkprtllock This register is the K_PRTL lock register. When this register is set, K_PRTL cannot be used and a zeroed key will be used instead. The value of this register is saved in the CRYPTOCELL AO power domain.
func (r *RegisterHostiotkprtllockType) GetHostiotkprtllock() RegisterHostiotkprtllockFieldHost_iot_kprtl_lockEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostiotkprtllockFieldHostiotkprtllockMask) != 0
}

// SetHostiotkprtllock This register is the K_PRTL lock register. When this register is set, K_PRTL cannot be used and a zeroed key will be used instead. The value of this register is saved in the CRYPTOCELL AO power domain.
func (r *RegisterHostiotkprtllockType) SetHostiotkprtllock(value RegisterHostiotkprtllockFieldHost_iot_kprtl_lockEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostiotkprtllockFieldHostiotkprtllockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostiotkprtllockFieldHostiotkprtllockMask)
	}
}

// RegisterHostiotkdr0Type This register holds bits 31:0 of K_DR. The value of this register is saved in the CRYPTOCELL AO power domain. Reading from this address returns the K_DR valid status indicating if K_DR is successfully retained.
type RegisterHostiotkdr0Type uint32

func (r *RegisterHostiotkdr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostiotkdr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostiotkdr0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostiotkdr0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostiotkdr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostiotkdr0FieldHostiotkdr0Shift = 0
	RegisterHostiotkdr0FieldHostiotkdr0Mask  = 0xffffffff
)

// GetHostiotkdr0 Write: K_DR bits 31:0. Read: 0x00000000 when 128-bit K_DR key value is not yet retained in the CRYPTOCELL AO power domain. Read: 0x00000001 when 128-bit K_DR key value is successfully retained in the CRYPTOCELL AO power domain.
func (r *RegisterHostiotkdr0Type) GetHostiotkdr0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHostiotkdr0FieldHostiotkdr0Mask) >> RegisterHostiotkdr0FieldHostiotkdr0Shift)
}

// SetHostiotkdr0 Write: K_DR bits 31:0. Read: 0x00000000 when 128-bit K_DR key value is not yet retained in the CRYPTOCELL AO power domain. Read: 0x00000001 when 128-bit K_DR key value is successfully retained in the CRYPTOCELL AO power domain.
func (r *RegisterHostiotkdr0Type) SetHostiotkdr0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostiotkdr0FieldHostiotkdr0Mask)|(uint32(value)<<RegisterHostiotkdr0FieldHostiotkdr0Shift))
}

// RegisterHostiotkdr1Type This register holds bits 63:32 of K_DR. The value of this register is saved in the CRYPTOCELL AO power domain.
type RegisterHostiotkdr1Type uint32

func (r *RegisterHostiotkdr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostiotkdr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostiotkdr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostiotkdr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostiotkdr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostiotkdr1FieldHostiotkdr1Shift = 0
	RegisterHostiotkdr1FieldHostiotkdr1Mask  = 0xffffffff
)

// SetHostiotkdr1 K_DR bits 63:32
func (r *RegisterHostiotkdr1Type) SetHostiotkdr1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostiotkdr1FieldHostiotkdr1Mask)|(uint32(value)<<RegisterHostiotkdr1FieldHostiotkdr1Shift))
}

// RegisterHostiotkdr2Type This register holds bits 95:64 of K_DR. The value of this register is saved in the CRYPTOCELL AO power domain.
type RegisterHostiotkdr2Type uint32

func (r *RegisterHostiotkdr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostiotkdr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostiotkdr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostiotkdr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostiotkdr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostiotkdr2FieldHostiotkdr2Shift = 0
	RegisterHostiotkdr2FieldHostiotkdr2Mask  = 0xffffffff
)

// SetHostiotkdr2 K_DR bits 95:64
func (r *RegisterHostiotkdr2Type) SetHostiotkdr2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostiotkdr2FieldHostiotkdr2Mask)|(uint32(value)<<RegisterHostiotkdr2FieldHostiotkdr2Shift))
}

// RegisterHostiotkdr3Type This register holds bits 127:96 of K_DR. The value of this register is saved in the CRYPTOCELL AO power domain.
type RegisterHostiotkdr3Type uint32

func (r *RegisterHostiotkdr3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostiotkdr3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostiotkdr3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostiotkdr3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostiotkdr3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostiotkdr3FieldHostiotkdr3Shift = 0
	RegisterHostiotkdr3FieldHostiotkdr3Mask  = 0xffffffff
)

// SetHostiotkdr3 K_DR bits 127:96
func (r *RegisterHostiotkdr3Type) SetHostiotkdr3(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostiotkdr3FieldHostiotkdr3Mask)|(uint32(value)<<RegisterHostiotkdr3FieldHostiotkdr3Shift))
}

// RegisterHostiotlcsType Controls lifecycle state (LCS) for CRYPTOCELL subsystem
type RegisterHostiotlcsType uint32

func (r *RegisterHostiotlcsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostiotlcsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostiotlcsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostiotlcsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostiotlcsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterHostiotlcsFieldLcsEnumType uint8

const (
	// RegisterHostiotlcsFieldLcsEnumDebug CC310 operates in debug mode
	RegisterHostiotlcsFieldLcsEnumDebug RegisterHostiotlcsFieldLcsEnumType = 0x0

	// RegisterHostiotlcsFieldLcsEnumSecure CC310 operates in secure mode
	RegisterHostiotlcsFieldLcsEnumSecure RegisterHostiotlcsFieldLcsEnumType = 0x2

	RegisterHostiotlcsFieldLcsShift = 0
	RegisterHostiotlcsFieldLcsMask  = 0x7
)

// GetLcs Lifecycle state value. This field is write-once per reset.
func (r *RegisterHostiotlcsType) GetLcs() RegisterHostiotlcsFieldLcsEnumType {
	return RegisterHostiotlcsFieldLcsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterHostiotlcsFieldLcsMask) >> RegisterHostiotlcsFieldLcsShift)
}

// SetLcs Lifecycle state value. This field is write-once per reset.
func (r *RegisterHostiotlcsType) SetLcs(value RegisterHostiotlcsFieldLcsEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostiotlcsFieldLcsMask)|(uint32(value)<<RegisterHostiotlcsFieldLcsShift))
}

type RegisterHostiotlcsFieldLcs_is_validEnumType bool

const (
	// RegisterHostiotlcsFieldLcsisvalidEnumInvalid Valid LCS not yet retained in the CRYPTOCELL AO power domain
	RegisterHostiotlcsFieldLcsisvalidEnumInvalid RegisterHostiotlcsFieldLcs_is_validEnumType = false

	// RegisterHostiotlcsFieldLcsisvalidEnumValid Valid LCS successfully retained in the CRYPTOCELL AO power domain
	RegisterHostiotlcsFieldLcsisvalidEnumValid RegisterHostiotlcsFieldLcs_is_validEnumType = true

	RegisterHostiotlcsFieldLcsisvalidShift = 8
	RegisterHostiotlcsFieldLcsisvalidMask  = 0x100
)

// GetLcsisvalid Read-only field. Indicates if CRYPTOCELL LCS has been successfully configured since last reset.
func (r *RegisterHostiotlcsType) GetLcsisvalid() RegisterHostiotlcsFieldLcs_is_validEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostiotlcsFieldLcsisvalidMask) != 0
}

// SetLcsisvalid Read-only field. Indicates if CRYPTOCELL LCS has been successfully configured since last reset.
func (r *RegisterHostiotlcsType) SetLcsisvalid(value RegisterHostiotlcsFieldLcs_is_validEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostiotlcsFieldLcsisvalidMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostiotlcsFieldLcsisvalidMask)
	}
}
