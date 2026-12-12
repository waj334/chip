//go:build rp2350 || rp2350_riscv

package pll_sys

import (
	"unsafe"
	"volatile"
)

var (
	PllSys = (*_pllSys)(unsafe.Pointer(uintptr(0x40050000)))
	PllUsb = (*_pllSys)(unsafe.Pointer(uintptr(0x40058000)))

	Instances = [2]*_pllSys{
		PllSys,
		PllUsb,
	}
)

type _pllSys struct {
	Cs       RegisterCsType
	Pwr      RegisterPwrType
	Fbdivint RegisterFbdivintType
	Prim     RegisterPrimType
	Intr     RegisterIntrType
	Inte     RegisterInteType
	Intf     RegisterIntfType
	Ints     RegisterIntsType
}

// RegisterCsType Control and Status GENERAL CONSTRAINTS: Reference clock frequency min=5MHz, max=800MHz Feedback divider min=16, max=320 VCO frequency min=750MHz, max=1600MHz
type RegisterCsType uint32

func (r *RegisterCsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCsType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x13f)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCsType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x13f)&^mask)
}

func (r *RegisterCsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCsFieldRefdivShift = 0
	RegisterCsFieldRefdivMask  = 0x3f
)

// GetRefdiv Divides the PLL input reference clock. Behaviour is undefined for div=0. PLL output will be unpredictable during refdiv changes, wait for lock=1 before using it.
func (r *RegisterCsType) GetRefdiv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCsFieldRefdivMask) >> RegisterCsFieldRefdivShift)
}

// SetRefdiv Divides the PLL input reference clock. Behaviour is undefined for div=0. PLL output will be unpredictable during refdiv changes, wait for lock=1 before using it.
func (r *RegisterCsType) SetRefdiv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x100)|(uint32(value)<<RegisterCsFieldRefdivShift))
}

const (
	RegisterCsFieldBypassShift = 8
	RegisterCsFieldBypassMask  = 0x100
)

// GetBypass Passes the reference clock to the output instead of the divided VCO. The VCO continues to run so the user can switch between the reference clock and the divided VCO but the output will glitch when doing so.
func (r *RegisterCsType) GetBypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsFieldBypassMask) != 0
}

// SetBypass Passes the reference clock to the output instead of the divided VCO. The VCO continues to run so the user can switch between the reference clock and the divided VCO but the output will glitch when doing so.
func (r *RegisterCsType) SetBypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f)|RegisterCsFieldBypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f)&^RegisterCsFieldBypassMask)
	}
}

const (
	RegisterCsFieldLocknShift = 30
	RegisterCsFieldLocknMask  = 0x40000000
)

// GetLockn PLL is not locked Ideally this is cleared when PLL lock is seen and this should never normally be set
func (r *RegisterCsType) GetLockn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsFieldLocknMask) != 0
}

// ClearLockn PLL is not locked Ideally this is cleared when PLL lock is seen and this should never normally be set
//
// ClearLockn clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCsType) ClearLockn() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x13f)|RegisterCsFieldLocknMask)
}

const (
	RegisterCsFieldLockShift = 31
	RegisterCsFieldLockMask  = 0x80000000
)

// GetLock PLL is locked
func (r *RegisterCsType) GetLock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsFieldLockMask) != 0
}

// RegisterPwrType Controls the PLL power modes.
type RegisterPwrType uint32

func (r *RegisterPwrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPwrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPwrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPwrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPwrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPwrFieldPdShift = 0
	RegisterPwrFieldPdMask  = 0x1
)

// GetPd PLL powerdown To save power set high when PLL output not required.
func (r *RegisterPwrType) GetPd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwrFieldPdMask) != 0
}

// SetPd PLL powerdown To save power set high when PLL output not required.
func (r *RegisterPwrType) SetPd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwrFieldPdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwrFieldPdMask)
	}
}

const (
	RegisterPwrFieldDsmpdShift = 2
	RegisterPwrFieldDsmpdMask  = 0x4
)

// GetDsmpd PLL DSM powerdown Nothing is achieved by setting this low.
func (r *RegisterPwrType) GetDsmpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwrFieldDsmpdMask) != 0
}

// SetDsmpd PLL DSM powerdown Nothing is achieved by setting this low.
func (r *RegisterPwrType) SetDsmpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwrFieldDsmpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwrFieldDsmpdMask)
	}
}

const (
	RegisterPwrFieldPostdivpdShift = 3
	RegisterPwrFieldPostdivpdMask  = 0x8
)

// GetPostdivpd PLL post divider powerdown To save power set high when PLL output not required or bypass=1.
func (r *RegisterPwrType) GetPostdivpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwrFieldPostdivpdMask) != 0
}

// SetPostdivpd PLL post divider powerdown To save power set high when PLL output not required or bypass=1.
func (r *RegisterPwrType) SetPostdivpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwrFieldPostdivpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwrFieldPostdivpdMask)
	}
}

const (
	RegisterPwrFieldVcopdShift = 5
	RegisterPwrFieldVcopdMask  = 0x20
)

// GetVcopd PLL VCO powerdown To save power set high when PLL output not required or bypass=1.
func (r *RegisterPwrType) GetVcopd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwrFieldVcopdMask) != 0
}

// SetVcopd PLL VCO powerdown To save power set high when PLL output not required or bypass=1.
func (r *RegisterPwrType) SetVcopd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwrFieldVcopdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwrFieldVcopdMask)
	}
}

// RegisterFbdivintType Feedback divisor (note: this PLL does not support fractional division)
type RegisterFbdivintType uint32

func (r *RegisterFbdivintType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFbdivintType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFbdivintType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFbdivintType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFbdivintType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFbdivintFieldFbdivintShift = 0
	RegisterFbdivintFieldFbdivintMask  = 0xfff
)

// GetFbdivint see ctrl reg description for constraints
func (r *RegisterFbdivintType) GetFbdivint() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterFbdivintFieldFbdivintMask) >> RegisterFbdivintFieldFbdivintShift)
}

// SetFbdivint see ctrl reg description for constraints
func (r *RegisterFbdivintType) SetFbdivint(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFbdivintFieldFbdivintMask)|(uint32(value)<<RegisterFbdivintFieldFbdivintShift))
}

// RegisterPrimType Controls the PLL post dividers for the primary output (note: this PLL does not have a secondary output) the primary output is driven from VCO divided by postdiv1*postdiv2
type RegisterPrimType uint32

func (r *RegisterPrimType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPrimType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPrimType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPrimType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPrimType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPrimFieldPostdiv2Shift = 12
	RegisterPrimFieldPostdiv2Mask  = 0x7000
)

// GetPostdiv2 divide by 1-7
func (r *RegisterPrimType) GetPostdiv2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPrimFieldPostdiv2Mask) >> RegisterPrimFieldPostdiv2Shift)
}

// SetPostdiv2 divide by 1-7
func (r *RegisterPrimType) SetPostdiv2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPrimFieldPostdiv2Mask)|(uint32(value)<<RegisterPrimFieldPostdiv2Shift))
}

const (
	RegisterPrimFieldPostdiv1Shift = 16
	RegisterPrimFieldPostdiv1Mask  = 0x70000
)

// GetPostdiv1 divide by 1-7
func (r *RegisterPrimType) GetPostdiv1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPrimFieldPostdiv1Mask) >> RegisterPrimFieldPostdiv1Shift)
}

// SetPostdiv1 divide by 1-7
func (r *RegisterPrimType) SetPostdiv1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPrimFieldPostdiv1Mask)|(uint32(value)<<RegisterPrimFieldPostdiv1Shift))
}

// RegisterIntrType Raw Interrupts
type RegisterIntrType uint32

func (r *RegisterIntrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterIntrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntrFieldLocknstickyShift = 0
	RegisterIntrFieldLocknstickyMask  = 0x1
)

func (r *RegisterIntrType) GetLocknsticky() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldLocknstickyMask) != 0
}

// ClearLocknsticky clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrType) ClearLocknsticky() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrFieldLocknstickyMask)
}

// RegisterInteType Interrupt Enable
type RegisterInteType uint32

func (r *RegisterInteType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInteType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInteType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInteType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInteType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInteFieldLocknstickyShift = 0
	RegisterInteFieldLocknstickyMask  = 0x1
)

func (r *RegisterInteType) GetLocknsticky() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInteFieldLocknstickyMask) != 0
}

func (r *RegisterInteType) SetLocknsticky(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInteFieldLocknstickyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInteFieldLocknstickyMask)
	}
}

// RegisterIntfType Interrupt Force
type RegisterIntfType uint32

func (r *RegisterIntfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntfFieldLocknstickyShift = 0
	RegisterIntfFieldLocknstickyMask  = 0x1
)

func (r *RegisterIntfType) GetLocknsticky() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntfFieldLocknstickyMask) != 0
}

func (r *RegisterIntfType) SetLocknsticky(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntfFieldLocknstickyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntfFieldLocknstickyMask)
	}
}

// RegisterIntsType Interrupt status after masking & forcing
type RegisterIntsType uint32

func (r *RegisterIntsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntsFieldLocknstickyShift = 0
	RegisterIntsFieldLocknstickyMask  = 0x1
)

func (r *RegisterIntsType) GetLocknsticky() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsFieldLocknstickyMask) != 0
}
