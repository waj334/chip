//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package romc

import (
	"unsafe"
	"volatile"
)

var (
	Romc = (*_romc)(unsafe.Pointer(uintptr(0x40180000)))
)

type _romc struct {
	_            [212]byte
	Rompatchd    [8]RegisterRompatchdType
	Rompatchcntl RegisterRompatchcntlType
	Rompatchenh  RegisterRompatchenhType
	Rompatchenl  RegisterRompatchenlType
	Rompatcha    [16]RegisterRompatchaType
	_            [200]byte
	Rompatchsr   RegisterRompatchsrType
}

// RegisterRompatchdType ROMC Data Registers
type RegisterRompatchdType uint32

func (r *RegisterRompatchdType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRompatchdType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRompatchdType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRompatchdType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRompatchdType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRompatchdFieldDataxShift = 0
	RegisterRompatchdFieldDataxMask  = 0xffffffff
)

// GetDatax Data Fix Registers - Stores the data used for 1-word data fix operations
func (r *RegisterRompatchdType) GetDatax() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRompatchdFieldDataxMask) >> RegisterRompatchdFieldDataxShift)
}

// SetDatax Data Fix Registers - Stores the data used for 1-word data fix operations
func (r *RegisterRompatchdType) SetDatax(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRompatchdFieldDataxMask)|(uint32(value)<<RegisterRompatchdFieldDataxShift))
}

// RegisterRompatchcntlType ROMC Control Register
type RegisterRompatchcntlType uint32

func (r *RegisterRompatchcntlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRompatchcntlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRompatchcntlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRompatchcntlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRompatchcntlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterRompatchcntlFieldDatafixEnumType uint8

const (
	// RegisterRompatchcntlFieldDatafixEnumDatafix_0 Address comparator triggers a opcode patch
	RegisterRompatchcntlFieldDatafixEnumDatafix_0 RegisterRompatchcntlFieldDatafixEnumType = 0x0

	// RegisterRompatchcntlFieldDatafixEnumDatafix_1 Address comparator triggers a data fix
	RegisterRompatchcntlFieldDatafixEnumDatafix_1 RegisterRompatchcntlFieldDatafixEnumType = 0x1

	RegisterRompatchcntlFieldDatafixShift = 0
	RegisterRompatchcntlFieldDatafixMask  = 0xff
)

// GetDatafix Data Fix Enable - Controls the use of the first 8 address comparators for 1-word data fix or for code patch routine
func (r *RegisterRompatchcntlType) GetDatafix() RegisterRompatchcntlFieldDatafixEnumType {
	return RegisterRompatchcntlFieldDatafixEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRompatchcntlFieldDatafixMask) >> RegisterRompatchcntlFieldDatafixShift)
}

// SetDatafix Data Fix Enable - Controls the use of the first 8 address comparators for 1-word data fix or for code patch routine
func (r *RegisterRompatchcntlType) SetDatafix(value RegisterRompatchcntlFieldDatafixEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRompatchcntlFieldDatafixMask)|(uint32(value)<<RegisterRompatchcntlFieldDatafixShift))
}

type RegisterRompatchcntlFieldDisEnumType bool

const (
	// RegisterRompatchcntlFieldDisEnumDis_0 Does not affect any ROMC functions (default)
	RegisterRompatchcntlFieldDisEnumDis_0 RegisterRompatchcntlFieldDisEnumType = false

	// RegisterRompatchcntlFieldDisEnumDis_1 Disable all ROMC functions: data fixing, and opcode patching
	RegisterRompatchcntlFieldDisEnumDis_1 RegisterRompatchcntlFieldDisEnumType = true

	RegisterRompatchcntlFieldDisShift = 29
	RegisterRompatchcntlFieldDisMask  = 0x20000000
)

// GetDis ROMC Disable -- This bit, when set, disables all ROMC operations
func (r *RegisterRompatchcntlType) GetDis() RegisterRompatchcntlFieldDisEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRompatchcntlFieldDisMask) != 0
}

// SetDis ROMC Disable -- This bit, when set, disables all ROMC operations
func (r *RegisterRompatchcntlType) SetDis(value RegisterRompatchcntlFieldDisEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRompatchcntlFieldDisMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRompatchcntlFieldDisMask)
	}
}

// RegisterRompatchenhType ROMC Enable Register High
type RegisterRompatchenhType uint32

func (r *RegisterRompatchenhType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRompatchenhType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRompatchenhType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRompatchenhType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRompatchenhType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterRompatchenlType ROMC Enable Register Low
type RegisterRompatchenlType uint32

func (r *RegisterRompatchenlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRompatchenlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRompatchenlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRompatchenlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRompatchenlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterRompatchenlFieldEnableEnumType uint16

const (
	// RegisterRompatchenlFieldEnableEnumEnable_0 Address comparator disabled
	RegisterRompatchenlFieldEnableEnumEnable_0 RegisterRompatchenlFieldEnableEnumType = 0x0

	// RegisterRompatchenlFieldEnableEnumEnable_1 Address comparator enabled, ROMC will trigger a opcode patch or data fix event upon matching of the associated address
	RegisterRompatchenlFieldEnableEnumEnable_1 RegisterRompatchenlFieldEnableEnumType = 0x1

	RegisterRompatchenlFieldEnableShift = 0
	RegisterRompatchenlFieldEnableMask  = 0xffff
)

// GetEnable Enable Address Comparator - This bit enables the corresponding address comparator to trigger an event
func (r *RegisterRompatchenlType) GetEnable() RegisterRompatchenlFieldEnableEnumType {
	return RegisterRompatchenlFieldEnableEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRompatchenlFieldEnableMask) >> RegisterRompatchenlFieldEnableShift)
}

// SetEnable Enable Address Comparator - This bit enables the corresponding address comparator to trigger an event
func (r *RegisterRompatchenlType) SetEnable(value RegisterRompatchenlFieldEnableEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRompatchenlFieldEnableMask)|(uint32(value)<<RegisterRompatchenlFieldEnableShift))
}

// RegisterRompatchaType ROMC Address Registers
type RegisterRompatchaType uint32

func (r *RegisterRompatchaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRompatchaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRompatchaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRompatchaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRompatchaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterRompatchaFieldThumbxEnumType bool

const (
	// RegisterRompatchaFieldThumbxEnumThumbx_0 Arm patch
	RegisterRompatchaFieldThumbxEnumThumbx_0 RegisterRompatchaFieldThumbxEnumType = false

	// RegisterRompatchaFieldThumbxEnumThumbx_1 THUMB patch (ignore if data fix)
	RegisterRompatchaFieldThumbxEnumThumbx_1 RegisterRompatchaFieldThumbxEnumType = true

	RegisterRompatchaFieldThumbxShift = 0
	RegisterRompatchaFieldThumbxMask  = 0x1
)

// GetThumbx THUMB Comparator Select - Indicates that this address will trigger a THUMB opcode patch or an Arm opcode patch
func (r *RegisterRompatchaType) GetThumbx() RegisterRompatchaFieldThumbxEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRompatchaFieldThumbxMask) != 0
}

// SetThumbx THUMB Comparator Select - Indicates that this address will trigger a THUMB opcode patch or an Arm opcode patch
func (r *RegisterRompatchaType) SetThumbx(value RegisterRompatchaFieldThumbxEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRompatchaFieldThumbxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRompatchaFieldThumbxMask)
	}
}

const (
	RegisterRompatchaFieldAddrxShift = 1
	RegisterRompatchaFieldAddrxMask  = 0x7ffffe
)

// GetAddrx Address Comparator Registers - Indicates the memory address to be watched
func (r *RegisterRompatchaType) GetAddrx() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRompatchaFieldAddrxMask) >> RegisterRompatchaFieldAddrxShift)
}

// SetAddrx Address Comparator Registers - Indicates the memory address to be watched
func (r *RegisterRompatchaType) SetAddrx(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRompatchaFieldAddrxMask)|(uint32(value)<<RegisterRompatchaFieldAddrxShift))
}

// RegisterRompatchsrType ROMC Status Register
type RegisterRompatchsrType uint32

func (r *RegisterRompatchsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRompatchsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterRompatchsrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterRompatchsrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterRompatchsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterRompatchsrFieldSourceEnumType uint8

const (
	// RegisterRompatchsrFieldSourceEnumSource_0 Address Comparator 0 matched
	RegisterRompatchsrFieldSourceEnumSource_0 RegisterRompatchsrFieldSourceEnumType = 0x0

	// RegisterRompatchsrFieldSourceEnumSource_1 Address Comparator 1 matched
	RegisterRompatchsrFieldSourceEnumSource_1 RegisterRompatchsrFieldSourceEnumType = 0x1

	// RegisterRompatchsrFieldSourceEnumSource_15 Address Comparator 15 matched
	RegisterRompatchsrFieldSourceEnumSource_15 RegisterRompatchsrFieldSourceEnumType = 0xf

	RegisterRompatchsrFieldSourceShift = 0
	RegisterRompatchsrFieldSourceMask  = 0x3f
)

// GetSource ROMC Source Number - Binary encoding of the number of the address comparator which has an address match in the most recent patch event on ROMC AHB
func (r *RegisterRompatchsrType) GetSource() RegisterRompatchsrFieldSourceEnumType {
	return RegisterRompatchsrFieldSourceEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRompatchsrFieldSourceMask) >> RegisterRompatchsrFieldSourceShift)
}

type RegisterRompatchsrFieldSwEnumType bool

const (
	// RegisterRompatchsrFieldSwEnumSw_0 no event or comparator collisions
	RegisterRompatchsrFieldSwEnumSw_0 RegisterRompatchsrFieldSwEnumType = false

	// RegisterRompatchsrFieldSwEnumSw_1 a collision has occurred
	RegisterRompatchsrFieldSwEnumSw_1 RegisterRompatchsrFieldSwEnumType = true

	RegisterRompatchsrFieldSwShift = 17
	RegisterRompatchsrFieldSwMask  = 0x20000
)

// GetSw ROMC AHB Multiple Address Comparator matches Indicator - Indicates that multiple address comparator matches occurred
func (r *RegisterRompatchsrType) GetSw() RegisterRompatchsrFieldSwEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRompatchsrFieldSwMask) != 0
}

// ClearSw ROMC AHB Multiple Address Comparator matches Indicator - Indicates that multiple address comparator matches occurred
//
// ClearSw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterRompatchsrType) ClearSw() {
	volatile.StoreUint32((*uint32)(r), RegisterRompatchsrFieldSwMask)
}
