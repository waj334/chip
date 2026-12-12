//go:build arm && cortexm && cortexm0 && cortexm0plus && armv6m && thumb && (atsamd21j18a || atsamd21e15a || atsamd21e15b || atsamd21e15bu || atsamd21e15cu || atsamd21e15l || atsamd21e16a || atsamd21e16b || atsamd21e16bu || atsamd21e16cu || atsamd21e16l || atsamd21e17a || atsamd21e17d || atsamd21e17du || atsamd21e17l || atsamd21e18a || atsamd21g15a || atsamd21g15b || atsamd21g15l || atsamd21g16a || atsamd21g16b || atsamd21g16l || atsamd21g17a || atsamd21g17au || atsamd21g17d || atsamd21g17l || atsamd21g18a || atsamd21g18au || atsamd21j15a || atsamd21j15b || atsamd21j16a || atsamd21j16b || atsamd21j17a || atsamd21j17d)

package port

import (
	"unsafe"
	"volatile"
)

var (
	Port = (*_port)(unsafe.Pointer(uintptr(0x41004400)))
)

type _port struct {
	Group [2]_regsPort
}

type _regsPort struct {
	Dir      RegisterDirType
	Dirclr   RegisterDirclrType
	Dirset   RegisterDirsetType
	Dirtgl   RegisterDirtglType
	Out      RegisterOutType
	Outclr   RegisterOutclrType
	Outset   RegisterOutsetType
	Outtgl   RegisterOuttglType
	In       RegisterInType
	Ctrl     RegisterCtrlType
	Wrconfig RegisterWrconfigType
	_        [4]byte
	Pmux     [16]RegisterPmuxType
	Pincfg   [32]RegisterPincfgType
	_        [32]byte
}

// RegisterDirType Data Direction
type RegisterDirType uint32

func (r *RegisterDirType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDirType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDirType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDirType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDirType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDirFieldDirShift = 0
	RegisterDirFieldDirMask  = 0xffffffff
)

// GetDir Port Data Direction
func (r *RegisterDirType) GetDir() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDirFieldDirMask) >> RegisterDirFieldDirShift)
}

// SetDir Port Data Direction
func (r *RegisterDirType) SetDir(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDirFieldDirMask)|(uint32(value)<<RegisterDirFieldDirShift))
}

// RegisterDirclrType Data Direction Clear
type RegisterDirclrType uint32

func (r *RegisterDirclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDirclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterDirclrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterDirclrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterDirclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDirclrFieldDirclrShift = 0
	RegisterDirclrFieldDirclrMask  = 0xffffffff
)

// GetDirclr Port Data Direction Clear
func (r *RegisterDirclrType) GetDirclr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDirclrFieldDirclrMask) >> RegisterDirclrFieldDirclrShift)
}

// ClearDirclr Port Data Direction Clear
//
// ClearDirclr clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterDirclrType) ClearDirclr(bits uint32) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterDirclrFieldDirclrShift) & RegisterDirclrFieldDirclrMask))
}

// RegisterDirsetType Data Direction Set
type RegisterDirsetType uint32

func (r *RegisterDirsetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDirsetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterDirsetType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterDirsetType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterDirsetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDirsetFieldDirsetShift = 0
	RegisterDirsetFieldDirsetMask  = 0xffffffff
)

// GetDirset Port Data Direction Set
func (r *RegisterDirsetType) GetDirset() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDirsetFieldDirsetMask) >> RegisterDirsetFieldDirsetShift)
}

// SetDirset Port Data Direction Set
//
// SetDirset sets the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterDirsetType) SetDirset(bits uint32) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterDirsetFieldDirsetShift) & RegisterDirsetFieldDirsetMask))
}

// RegisterDirtglType Data Direction Toggle
type RegisterDirtglType uint32

func (r *RegisterDirtglType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDirtglType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterDirtglType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterDirtglType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterDirtglType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDirtglFieldDirtglShift = 0
	RegisterDirtglFieldDirtglMask  = 0xffffffff
)

// GetDirtgl Port Data Direction Toggle
func (r *RegisterDirtglType) GetDirtgl() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDirtglFieldDirtglMask) >> RegisterDirtglFieldDirtglShift)
}

// ToggleDirtgl Port Data Direction Toggle
//
// ToggleDirtgl toggles the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterDirtglType) ToggleDirtgl(bits uint32) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterDirtglFieldDirtglShift) & RegisterDirtglFieldDirtglMask))
}

// RegisterOutType Data Output Value
type RegisterOutType uint32

func (r *RegisterOutType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutFieldOutShift = 0
	RegisterOutFieldOutMask  = 0xffffffff
)

// GetOut Port Data Output Value
func (r *RegisterOutType) GetOut() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOutFieldOutMask) >> RegisterOutFieldOutShift)
}

// SetOut Port Data Output Value
func (r *RegisterOutType) SetOut(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutFieldOutMask)|(uint32(value)<<RegisterOutFieldOutShift))
}

// RegisterOutclrType Data Output Value Clear
type RegisterOutclrType uint32

func (r *RegisterOutclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterOutclrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterOutclrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterOutclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutclrFieldOutclrShift = 0
	RegisterOutclrFieldOutclrMask  = 0xffffffff
)

// GetOutclr Port Data Output Value Clear
func (r *RegisterOutclrType) GetOutclr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOutclrFieldOutclrMask) >> RegisterOutclrFieldOutclrShift)
}

// ClearOutclr Port Data Output Value Clear
//
// ClearOutclr clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterOutclrType) ClearOutclr(bits uint32) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterOutclrFieldOutclrShift) & RegisterOutclrFieldOutclrMask))
}

// RegisterOutsetType Data Output Value Set
type RegisterOutsetType uint32

func (r *RegisterOutsetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutsetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterOutsetType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterOutsetType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterOutsetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutsetFieldOutsetShift = 0
	RegisterOutsetFieldOutsetMask  = 0xffffffff
)

// GetOutset Port Data Output Value Set
func (r *RegisterOutsetType) GetOutset() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOutsetFieldOutsetMask) >> RegisterOutsetFieldOutsetShift)
}

// SetOutset Port Data Output Value Set
//
// SetOutset sets the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterOutsetType) SetOutset(bits uint32) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterOutsetFieldOutsetShift) & RegisterOutsetFieldOutsetMask))
}

// RegisterOuttglType Data Output Value Toggle
type RegisterOuttglType uint32

func (r *RegisterOuttglType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOuttglType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterOuttglType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterOuttglType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterOuttglType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOuttglFieldOuttglShift = 0
	RegisterOuttglFieldOuttglMask  = 0xffffffff
)

// GetOuttgl Port Data Output Value Toggle
func (r *RegisterOuttglType) GetOuttgl() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOuttglFieldOuttglMask) >> RegisterOuttglFieldOuttglShift)
}

// ToggleOuttgl Port Data Output Value Toggle
//
// ToggleOuttgl toggles the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterOuttglType) ToggleOuttgl(bits uint32) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterOuttglFieldOuttglShift) & RegisterOuttglFieldOuttglMask))
}

// RegisterInType Data Input Value
type RegisterInType uint32

func (r *RegisterInType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInFieldInShift = 0
	RegisterInFieldInMask  = 0xffffffff
)

// GetIn Port Data Input Value
func (r *RegisterInType) GetIn() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInFieldInMask) >> RegisterInFieldInShift)
}

// RegisterCtrlType Control
type RegisterCtrlType uint32

func (r *RegisterCtrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtrlFieldSamplingShift = 0
	RegisterCtrlFieldSamplingMask  = 0xffffffff
)

// GetSampling Input Sampling Mode
func (r *RegisterCtrlType) GetSampling() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldSamplingMask) >> RegisterCtrlFieldSamplingShift)
}

// SetSampling Input Sampling Mode
func (r *RegisterCtrlType) SetSampling(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldSamplingMask)|(uint32(value)<<RegisterCtrlFieldSamplingShift))
}

// RegisterWrconfigType Write Configuration
type RegisterWrconfigType uint32

func (r *RegisterWrconfigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWrconfigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWrconfigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWrconfigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWrconfigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWrconfigFieldPinmaskShift = 0
	RegisterWrconfigFieldPinmaskMask  = 0xffff
)

// SetPinmask Pin Mask for Multiple Pin Configuration
func (r *RegisterWrconfigType) SetPinmask(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWrconfigFieldPinmaskMask)|(uint32(value)<<RegisterWrconfigFieldPinmaskShift))
}

const (
	RegisterWrconfigFieldPmuxenShift = 16
	RegisterWrconfigFieldPmuxenMask  = 0x10000
)

// SetPmuxen Peripheral Multiplexer Enable
func (r *RegisterWrconfigType) SetPmuxen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWrconfigFieldPmuxenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWrconfigFieldPmuxenMask)
	}
}

const (
	RegisterWrconfigFieldInenShift = 17
	RegisterWrconfigFieldInenMask  = 0x20000
)

// SetInen Input Enable
func (r *RegisterWrconfigType) SetInen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWrconfigFieldInenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWrconfigFieldInenMask)
	}
}

const (
	RegisterWrconfigFieldPullenShift = 18
	RegisterWrconfigFieldPullenMask  = 0x40000
)

// SetPullen Pull Enable
func (r *RegisterWrconfigType) SetPullen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWrconfigFieldPullenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWrconfigFieldPullenMask)
	}
}

const (
	RegisterWrconfigFieldDrvstrShift = 22
	RegisterWrconfigFieldDrvstrMask  = 0x400000
)

// SetDrvstr Output Driver Strength Selection
func (r *RegisterWrconfigType) SetDrvstr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWrconfigFieldDrvstrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWrconfigFieldDrvstrMask)
	}
}

const (
	RegisterWrconfigFieldPmuxShift = 24
	RegisterWrconfigFieldPmuxMask  = 0xf000000
)

// SetPmux Peripheral Multiplexing
func (r *RegisterWrconfigType) SetPmux(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWrconfigFieldPmuxMask)|(uint32(value)<<RegisterWrconfigFieldPmuxShift))
}

const (
	RegisterWrconfigFieldWrpmuxShift = 28
	RegisterWrconfigFieldWrpmuxMask  = 0x10000000
)

// SetWrpmux Write PMUX
func (r *RegisterWrconfigType) SetWrpmux(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWrconfigFieldWrpmuxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWrconfigFieldWrpmuxMask)
	}
}

const (
	RegisterWrconfigFieldWrpincfgShift = 30
	RegisterWrconfigFieldWrpincfgMask  = 0x40000000
)

// SetWrpincfg Write PINCFG
func (r *RegisterWrconfigType) SetWrpincfg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWrconfigFieldWrpincfgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWrconfigFieldWrpincfgMask)
	}
}

const (
	RegisterWrconfigFieldHwselShift = 31
	RegisterWrconfigFieldHwselMask  = 0x80000000
)

// SetHwsel Half-Word Select
func (r *RegisterWrconfigType) SetHwsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWrconfigFieldHwselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWrconfigFieldHwselMask)
	}
}

// RegisterPmuxType Peripheral Multiplexing n
type RegisterPmuxType uint8

func (r *RegisterPmuxType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterPmuxType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterPmuxType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterPmuxType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterPmuxType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

type RegisterPmuxFieldPmuxeEnumType uint8

const (
	// RegisterPmuxFieldPmuxeEnumA Peripheral function A selected
	RegisterPmuxFieldPmuxeEnumA RegisterPmuxFieldPmuxeEnumType = 0x0

	// RegisterPmuxFieldPmuxeEnumB Peripheral function B selected
	RegisterPmuxFieldPmuxeEnumB RegisterPmuxFieldPmuxeEnumType = 0x1

	// RegisterPmuxFieldPmuxeEnumC Peripheral function C selected
	RegisterPmuxFieldPmuxeEnumC RegisterPmuxFieldPmuxeEnumType = 0x2

	// RegisterPmuxFieldPmuxeEnumD Peripheral function D selected
	RegisterPmuxFieldPmuxeEnumD RegisterPmuxFieldPmuxeEnumType = 0x3

	// RegisterPmuxFieldPmuxeEnumE Peripheral function E selected
	RegisterPmuxFieldPmuxeEnumE RegisterPmuxFieldPmuxeEnumType = 0x4

	// RegisterPmuxFieldPmuxeEnumF Peripheral function F selected
	RegisterPmuxFieldPmuxeEnumF RegisterPmuxFieldPmuxeEnumType = 0x5

	// RegisterPmuxFieldPmuxeEnumG Peripheral function G selected
	RegisterPmuxFieldPmuxeEnumG RegisterPmuxFieldPmuxeEnumType = 0x6

	// RegisterPmuxFieldPmuxeEnumH Peripheral function H selected
	RegisterPmuxFieldPmuxeEnumH RegisterPmuxFieldPmuxeEnumType = 0x7

	RegisterPmuxFieldPmuxeShift = 0
	RegisterPmuxFieldPmuxeMask  = 0xf
)

// GetPmuxe Peripheral Multiplexing Even
func (r *RegisterPmuxType) GetPmuxe() RegisterPmuxFieldPmuxeEnumType {
	return RegisterPmuxFieldPmuxeEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterPmuxFieldPmuxeMask) >> RegisterPmuxFieldPmuxeShift)
}

// SetPmuxe Peripheral Multiplexing Even
func (r *RegisterPmuxType) SetPmuxe(value RegisterPmuxFieldPmuxeEnumType) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterPmuxFieldPmuxeMask)|(uint8(value)<<RegisterPmuxFieldPmuxeShift))
}

type RegisterPmuxFieldPmuxoEnumType uint8

const (
	// RegisterPmuxFieldPmuxoEnumA Peripheral function A selected
	RegisterPmuxFieldPmuxoEnumA RegisterPmuxFieldPmuxoEnumType = 0x0

	// RegisterPmuxFieldPmuxoEnumB Peripheral function B selected
	RegisterPmuxFieldPmuxoEnumB RegisterPmuxFieldPmuxoEnumType = 0x1

	// RegisterPmuxFieldPmuxoEnumC Peripheral function C selected
	RegisterPmuxFieldPmuxoEnumC RegisterPmuxFieldPmuxoEnumType = 0x2

	// RegisterPmuxFieldPmuxoEnumD Peripheral function D selected
	RegisterPmuxFieldPmuxoEnumD RegisterPmuxFieldPmuxoEnumType = 0x3

	// RegisterPmuxFieldPmuxoEnumE Peripheral function E selected
	RegisterPmuxFieldPmuxoEnumE RegisterPmuxFieldPmuxoEnumType = 0x4

	// RegisterPmuxFieldPmuxoEnumF Peripheral function F selected
	RegisterPmuxFieldPmuxoEnumF RegisterPmuxFieldPmuxoEnumType = 0x5

	// RegisterPmuxFieldPmuxoEnumG Peripheral function G selected
	RegisterPmuxFieldPmuxoEnumG RegisterPmuxFieldPmuxoEnumType = 0x6

	// RegisterPmuxFieldPmuxoEnumH Peripheral function H selected
	RegisterPmuxFieldPmuxoEnumH RegisterPmuxFieldPmuxoEnumType = 0x7

	RegisterPmuxFieldPmuxoShift = 4
	RegisterPmuxFieldPmuxoMask  = 0xf0
)

// GetPmuxo Peripheral Multiplexing Odd
func (r *RegisterPmuxType) GetPmuxo() RegisterPmuxFieldPmuxoEnumType {
	return RegisterPmuxFieldPmuxoEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterPmuxFieldPmuxoMask) >> RegisterPmuxFieldPmuxoShift)
}

// SetPmuxo Peripheral Multiplexing Odd
func (r *RegisterPmuxType) SetPmuxo(value RegisterPmuxFieldPmuxoEnumType) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterPmuxFieldPmuxoMask)|(uint8(value)<<RegisterPmuxFieldPmuxoShift))
}

// RegisterPincfgType Pin Configuration n
type RegisterPincfgType uint8

func (r *RegisterPincfgType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterPincfgType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterPincfgType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterPincfgType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterPincfgType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterPincfgFieldPmuxenShift = 0
	RegisterPincfgFieldPmuxenMask  = 0x1
)

// GetPmuxen Peripheral Multiplexer Enable
func (r *RegisterPincfgType) GetPmuxen() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterPincfgFieldPmuxenMask) != 0
}

// SetPmuxen Peripheral Multiplexer Enable
func (r *RegisterPincfgType) SetPmuxen(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterPincfgFieldPmuxenMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterPincfgFieldPmuxenMask)
	}
}

const (
	RegisterPincfgFieldInenShift = 1
	RegisterPincfgFieldInenMask  = 0x2
)

// GetInen Input Enable
func (r *RegisterPincfgType) GetInen() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterPincfgFieldInenMask) != 0
}

// SetInen Input Enable
func (r *RegisterPincfgType) SetInen(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterPincfgFieldInenMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterPincfgFieldInenMask)
	}
}

const (
	RegisterPincfgFieldPullenShift = 2
	RegisterPincfgFieldPullenMask  = 0x4
)

// GetPullen Pull Enable
func (r *RegisterPincfgType) GetPullen() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterPincfgFieldPullenMask) != 0
}

// SetPullen Pull Enable
func (r *RegisterPincfgType) SetPullen(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterPincfgFieldPullenMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterPincfgFieldPullenMask)
	}
}

const (
	RegisterPincfgFieldDrvstrShift = 6
	RegisterPincfgFieldDrvstrMask  = 0x40
)

// GetDrvstr Output Driver Strength Selection
func (r *RegisterPincfgType) GetDrvstr() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterPincfgFieldDrvstrMask) != 0
}

// SetDrvstr Output Driver Strength Selection
func (r *RegisterPincfgType) SetDrvstr(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterPincfgFieldDrvstrMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterPincfgFieldDrvstrMask)
	}
}
