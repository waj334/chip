//go:build arm && cortexm && cortexm0 && cortexm0plus && armv6m && thumb && (atsamd21j18a || atsamd21e15a || atsamd21e15b || atsamd21e15bu || atsamd21e15cu || atsamd21e15l || atsamd21e16a || atsamd21e16b || atsamd21e16bu || atsamd21e16cu || atsamd21e16l || atsamd21e17a || atsamd21e17d || atsamd21e17du || atsamd21e17l || atsamd21e18a || atsamd21g15a || atsamd21g15b || atsamd21g15l || atsamd21g16a || atsamd21g16b || atsamd21g16l || atsamd21g17a || atsamd21g17au || atsamd21g17d || atsamd21g17l || atsamd21g18a || atsamd21g18au || atsamd21j15a || atsamd21j15b || atsamd21j16a || atsamd21j16b || atsamd21j17a || atsamd21j17d)

package gclk

import (
	"runtime"
	"unsafe"
	"volatile"
)

var (
	Gclk = (*_gclk)(unsafe.Pointer(uintptr(0x40000c00)))
)

type _gclk struct {
	Ctrl    RegisterCtrlType
	Status  RegisterStatusType
	Clkctrl RegisterClkctrlType
	Genctrl RegisterGenctrlType
	Gendiv  RegisterGendivType
}

// RegisterCtrlType Control
type RegisterCtrlType uint8

// Load reads the register. A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

// Store writes value without waiting for the write to complete: see
// StoreAndWait.
func (r *RegisterCtrlType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
// It waits for the write to complete.
func (r *RegisterCtrlType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), mask)
	r.WaitWrite()
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
// It waits for the write to complete.
func (r *RegisterCtrlType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), 0)
	r.WaitWrite()
}

func (r *RegisterCtrlType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterCtrlFieldSwrstShift = 0
	RegisterCtrlFieldSwrstMask  = 0x1
)

// GetSwrst Software Reset
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlType) GetSwrst() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlFieldSwrstMask) != 0
}

// SetSwrst Software Reset
//
// The setter waits for the write to complete (see WaitWrite).
//
// SetSwrst sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrlType) SetSwrst() {
	volatile.StoreUint8((*uint8)(r), RegisterCtrlFieldSwrstMask)
	r.WaitWrite()
}

// RegisterCtrlValue is a whole value of the CTRL register, built with the With
// methods and written with StoreValue. Build values in it rather than
// in a variable of the register type: the register's setters wait on its
// write-synchronization flag, which only the register itself has.
type RegisterCtrlValue uint8

// LoadValue reads the register. A read may be stale while a write is in
// progress (see WriteComplete).
func (r *RegisterCtrlType) LoadValue() RegisterCtrlValue {
	return RegisterCtrlValue(volatile.LoadUint8((*uint8)(r)))
}

// StoreValue writes v to the register in one store and waits for the
// write to complete (see WaitWrite).
func (r *RegisterCtrlType) StoreValue(v RegisterCtrlValue) {
	volatile.StoreUint8((*uint8)(r), uint8(v))
	r.WaitWrite()
}

// GetSwrst returns the SWRST field of v.
func (v RegisterCtrlValue) GetSwrst() bool {
	return v&RegisterCtrlFieldSwrstMask != 0
}

// WithSwrst returns v with the SWRST field set to value.
func (v RegisterCtrlValue) WithSwrst(value bool) RegisterCtrlValue {
	if value {
		return v | RegisterCtrlFieldSwrstMask
	}
	return v &^ RegisterCtrlFieldSwrstMask
}

// WriteComplete reports whether the last write to the register has
// completed: STATUS.SYNCBUSY is clear. Until then the register must not be written
// again, and a read may return a stale value.
func (r *RegisterCtrlType) WriteComplete() bool {
	return volatile.LoadUint8((*uint8)(unsafe.Add(unsafe.Pointer(r), 1)))&0x80 == 0
}

// WaitWrite waits, yielding, until the last write to the register has
// completed (STATUS.SYNCBUSY is clear). It does not time out: the peripheral's
// clock must be running.
func (r *RegisterCtrlType) WaitWrite() {
	for !(volatile.LoadUint8((*uint8)(unsafe.Add(unsafe.Pointer(r), 1)))&0x80 == 0) {
		runtime.Gosched()
	}
}

// StoreAndWait stores value, then waits for the write to complete (see
// WaitWrite).
func (r *RegisterCtrlType) StoreAndWait(value uint8) {
	r.Store(value)
	r.WaitWrite()
}

// RegisterStatusType Status
type RegisterStatusType uint8

func (r *RegisterStatusType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterStatusType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterStatusType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterStatusType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterStatusType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterStatusFieldSyncbusyShift = 7
	RegisterStatusFieldSyncbusyMask  = 0x80
)

// GetSyncbusy Synchronization Busy Status
func (r *RegisterStatusType) GetSyncbusy() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterStatusFieldSyncbusyMask) != 0
}

// RegisterClkctrlType Generic Clock Control
type RegisterClkctrlType uint16

func (r *RegisterClkctrlType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterClkctrlType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterClkctrlType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterClkctrlType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterClkctrlType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterClkctrlFieldIdEnumType uint8

const (
	// RegisterClkctrlFieldIdEnumDfll48 DFLL48
	RegisterClkctrlFieldIdEnumDfll48 RegisterClkctrlFieldIdEnumType = 0x0

	// RegisterClkctrlFieldIdEnumFdpll FDPLL
	RegisterClkctrlFieldIdEnumFdpll RegisterClkctrlFieldIdEnumType = 0x1

	// RegisterClkctrlFieldIdEnumFdpll32k FDPLL32K
	RegisterClkctrlFieldIdEnumFdpll32k RegisterClkctrlFieldIdEnumType = 0x2

	// RegisterClkctrlFieldIdEnumWdt WDT
	RegisterClkctrlFieldIdEnumWdt RegisterClkctrlFieldIdEnumType = 0x3

	// RegisterClkctrlFieldIdEnumRtc RTC
	RegisterClkctrlFieldIdEnumRtc RegisterClkctrlFieldIdEnumType = 0x4

	// RegisterClkctrlFieldIdEnumEic EIC
	RegisterClkctrlFieldIdEnumEic RegisterClkctrlFieldIdEnumType = 0x5

	// RegisterClkctrlFieldIdEnumUsb USB
	RegisterClkctrlFieldIdEnumUsb RegisterClkctrlFieldIdEnumType = 0x6

	// RegisterClkctrlFieldIdEnumEvsys_0 EVSYS_0
	RegisterClkctrlFieldIdEnumEvsys_0 RegisterClkctrlFieldIdEnumType = 0x7

	// RegisterClkctrlFieldIdEnumEvsys_1 EVSYS_1
	RegisterClkctrlFieldIdEnumEvsys_1 RegisterClkctrlFieldIdEnumType = 0x8

	// RegisterClkctrlFieldIdEnumEvsys_2 EVSYS_2
	RegisterClkctrlFieldIdEnumEvsys_2 RegisterClkctrlFieldIdEnumType = 0x9

	// RegisterClkctrlFieldIdEnumEvsys_3 EVSYS_3
	RegisterClkctrlFieldIdEnumEvsys_3 RegisterClkctrlFieldIdEnumType = 0xa

	// RegisterClkctrlFieldIdEnumEvsys_4 EVSYS_4
	RegisterClkctrlFieldIdEnumEvsys_4 RegisterClkctrlFieldIdEnumType = 0xb

	// RegisterClkctrlFieldIdEnumEvsys_5 EVSYS_5
	RegisterClkctrlFieldIdEnumEvsys_5 RegisterClkctrlFieldIdEnumType = 0xc

	// RegisterClkctrlFieldIdEnumEvsys_6 EVSYS_6
	RegisterClkctrlFieldIdEnumEvsys_6 RegisterClkctrlFieldIdEnumType = 0xd

	// RegisterClkctrlFieldIdEnumEvsys_7 EVSYS_7
	RegisterClkctrlFieldIdEnumEvsys_7 RegisterClkctrlFieldIdEnumType = 0xe

	// RegisterClkctrlFieldIdEnumEvsys_8 EVSYS_8
	RegisterClkctrlFieldIdEnumEvsys_8 RegisterClkctrlFieldIdEnumType = 0xf

	// RegisterClkctrlFieldIdEnumEvsys_9 EVSYS_9
	RegisterClkctrlFieldIdEnumEvsys_9 RegisterClkctrlFieldIdEnumType = 0x10

	// RegisterClkctrlFieldIdEnumEvsys_10 EVSYS_10
	RegisterClkctrlFieldIdEnumEvsys_10 RegisterClkctrlFieldIdEnumType = 0x11

	// RegisterClkctrlFieldIdEnumEvsys_11 EVSYS_11
	RegisterClkctrlFieldIdEnumEvsys_11 RegisterClkctrlFieldIdEnumType = 0x12

	// RegisterClkctrlFieldIdEnumSercomx_slow SERCOMX_SLOW
	RegisterClkctrlFieldIdEnumSercomx_slow RegisterClkctrlFieldIdEnumType = 0x13

	// RegisterClkctrlFieldIdEnumSercom0_core SERCOM0_CORE
	RegisterClkctrlFieldIdEnumSercom0_core RegisterClkctrlFieldIdEnumType = 0x14

	// RegisterClkctrlFieldIdEnumSercom1_core SERCOM1_CORE
	RegisterClkctrlFieldIdEnumSercom1_core RegisterClkctrlFieldIdEnumType = 0x15

	// RegisterClkctrlFieldIdEnumSercom2_core SERCOM2_CORE
	RegisterClkctrlFieldIdEnumSercom2_core RegisterClkctrlFieldIdEnumType = 0x16

	// RegisterClkctrlFieldIdEnumSercom3_core SERCOM3_CORE
	RegisterClkctrlFieldIdEnumSercom3_core RegisterClkctrlFieldIdEnumType = 0x17

	// RegisterClkctrlFieldIdEnumSercom4_core SERCOM4_CORE
	RegisterClkctrlFieldIdEnumSercom4_core RegisterClkctrlFieldIdEnumType = 0x18

	// RegisterClkctrlFieldIdEnumSercom5_core SERCOM5_CORE
	RegisterClkctrlFieldIdEnumSercom5_core RegisterClkctrlFieldIdEnumType = 0x19

	// RegisterClkctrlFieldIdEnumTcc0_tcc1 TCC0_TCC1
	RegisterClkctrlFieldIdEnumTcc0_tcc1 RegisterClkctrlFieldIdEnumType = 0x1a

	// RegisterClkctrlFieldIdEnumTcc2_tc3 TCC2_TC3
	RegisterClkctrlFieldIdEnumTcc2_tc3 RegisterClkctrlFieldIdEnumType = 0x1b

	// RegisterClkctrlFieldIdEnumTc4_tc5 TC4_TC5
	RegisterClkctrlFieldIdEnumTc4_tc5 RegisterClkctrlFieldIdEnumType = 0x1c

	// RegisterClkctrlFieldIdEnumTc6_tc7 TC6_TC7
	RegisterClkctrlFieldIdEnumTc6_tc7 RegisterClkctrlFieldIdEnumType = 0x1d

	// RegisterClkctrlFieldIdEnumAdc ADC
	RegisterClkctrlFieldIdEnumAdc RegisterClkctrlFieldIdEnumType = 0x1e

	// RegisterClkctrlFieldIdEnumAc_dig AC_DIG
	RegisterClkctrlFieldIdEnumAc_dig RegisterClkctrlFieldIdEnumType = 0x1f

	// RegisterClkctrlFieldIdEnumAc_ana AC_ANA
	RegisterClkctrlFieldIdEnumAc_ana RegisterClkctrlFieldIdEnumType = 0x20

	// RegisterClkctrlFieldIdEnumDac DAC
	RegisterClkctrlFieldIdEnumDac RegisterClkctrlFieldIdEnumType = 0x21

	// RegisterClkctrlFieldIdEnumI2s_0 I2S_0
	RegisterClkctrlFieldIdEnumI2s_0 RegisterClkctrlFieldIdEnumType = 0x23

	// RegisterClkctrlFieldIdEnumI2s_1 I2S_1
	RegisterClkctrlFieldIdEnumI2s_1 RegisterClkctrlFieldIdEnumType = 0x24

	RegisterClkctrlFieldIdShift = 0
	RegisterClkctrlFieldIdMask  = 0x3f
)

// GetId Generic Clock Selection ID
func (r *RegisterClkctrlType) GetId() RegisterClkctrlFieldIdEnumType {
	return RegisterClkctrlFieldIdEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterClkctrlFieldIdMask) >> RegisterClkctrlFieldIdShift)
}

// SetId Generic Clock Selection ID
func (r *RegisterClkctrlType) SetId(value RegisterClkctrlFieldIdEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterClkctrlFieldIdMask)|(uint16(value)<<RegisterClkctrlFieldIdShift))
}

type RegisterClkctrlFieldGenEnumType uint8

const (
	// RegisterClkctrlFieldGenEnumGclk0 Generic clock generator 0
	RegisterClkctrlFieldGenEnumGclk0 RegisterClkctrlFieldGenEnumType = 0x0

	// RegisterClkctrlFieldGenEnumGclk1 Generic clock generator 1
	RegisterClkctrlFieldGenEnumGclk1 RegisterClkctrlFieldGenEnumType = 0x1

	// RegisterClkctrlFieldGenEnumGclk2 Generic clock generator 2
	RegisterClkctrlFieldGenEnumGclk2 RegisterClkctrlFieldGenEnumType = 0x2

	// RegisterClkctrlFieldGenEnumGclk3 Generic clock generator 3
	RegisterClkctrlFieldGenEnumGclk3 RegisterClkctrlFieldGenEnumType = 0x3

	// RegisterClkctrlFieldGenEnumGclk4 Generic clock generator 4
	RegisterClkctrlFieldGenEnumGclk4 RegisterClkctrlFieldGenEnumType = 0x4

	// RegisterClkctrlFieldGenEnumGclk5 Generic clock generator 5
	RegisterClkctrlFieldGenEnumGclk5 RegisterClkctrlFieldGenEnumType = 0x5

	// RegisterClkctrlFieldGenEnumGclk6 Generic clock generator 6
	RegisterClkctrlFieldGenEnumGclk6 RegisterClkctrlFieldGenEnumType = 0x6

	// RegisterClkctrlFieldGenEnumGclk7 Generic clock generator 7
	RegisterClkctrlFieldGenEnumGclk7 RegisterClkctrlFieldGenEnumType = 0x7

	// RegisterClkctrlFieldGenEnumGclk8 Generic clock generator 8
	RegisterClkctrlFieldGenEnumGclk8 RegisterClkctrlFieldGenEnumType = 0x8

	RegisterClkctrlFieldGenShift = 8
	RegisterClkctrlFieldGenMask  = 0xf00
)

// GetGen Generic Clock Generator
func (r *RegisterClkctrlType) GetGen() RegisterClkctrlFieldGenEnumType {
	return RegisterClkctrlFieldGenEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterClkctrlFieldGenMask) >> RegisterClkctrlFieldGenShift)
}

// SetGen Generic Clock Generator
func (r *RegisterClkctrlType) SetGen(value RegisterClkctrlFieldGenEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterClkctrlFieldGenMask)|(uint16(value)<<RegisterClkctrlFieldGenShift))
}

const (
	RegisterClkctrlFieldClkenShift = 14
	RegisterClkctrlFieldClkenMask  = 0x4000
)

// GetClken Clock Enable
func (r *RegisterClkctrlType) GetClken() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterClkctrlFieldClkenMask) != 0
}

// SetClken Clock Enable
func (r *RegisterClkctrlType) SetClken(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterClkctrlFieldClkenMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterClkctrlFieldClkenMask)
	}
}

const (
	RegisterClkctrlFieldWrtlockShift = 15
	RegisterClkctrlFieldWrtlockMask  = 0x8000
)

// GetWrtlock Write Lock
func (r *RegisterClkctrlType) GetWrtlock() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterClkctrlFieldWrtlockMask) != 0
}

// SetWrtlock Write Lock
func (r *RegisterClkctrlType) SetWrtlock(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterClkctrlFieldWrtlockMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterClkctrlFieldWrtlockMask)
	}
}

// RegisterGenctrlType Generic Clock Generator Control
type RegisterGenctrlType uint32

// Load reads the register. A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterGenctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

// Store writes value without waiting for the write to complete: see
// StoreAndWait.
func (r *RegisterGenctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits sets the bits in mask and waits for the write to complete.
func (r *RegisterGenctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
	r.WaitWrite()
}

// ClearBits clears the bits in mask and waits for the write to complete.
func (r *RegisterGenctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
	r.WaitWrite()
}

func (r *RegisterGenctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGenctrlFieldIdShift = 0
	RegisterGenctrlFieldIdMask  = 0xf
)

// GetId Generic Clock Generator Selection
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterGenctrlType) GetId() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGenctrlFieldIdMask) >> RegisterGenctrlFieldIdShift)
}

// SetId Generic Clock Generator Selection
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterGenctrlType) SetId(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGenctrlFieldIdMask)|(uint32(value)<<RegisterGenctrlFieldIdShift))
	r.WaitWrite()
}

type RegisterGenctrlFieldSrcEnumType uint8

const (
	// RegisterGenctrlFieldSrcEnumXosc XOSC oscillator output
	RegisterGenctrlFieldSrcEnumXosc RegisterGenctrlFieldSrcEnumType = 0x0

	// RegisterGenctrlFieldSrcEnumGclkin Generator input pad
	RegisterGenctrlFieldSrcEnumGclkin RegisterGenctrlFieldSrcEnumType = 0x1

	// RegisterGenctrlFieldSrcEnumGclkgen1 Generic clock generator 1 output
	RegisterGenctrlFieldSrcEnumGclkgen1 RegisterGenctrlFieldSrcEnumType = 0x2

	// RegisterGenctrlFieldSrcEnumOsculp32k OSCULP32K oscillator output
	RegisterGenctrlFieldSrcEnumOsculp32k RegisterGenctrlFieldSrcEnumType = 0x3

	// RegisterGenctrlFieldSrcEnumOsc32k OSC32K oscillator output
	RegisterGenctrlFieldSrcEnumOsc32k RegisterGenctrlFieldSrcEnumType = 0x4

	// RegisterGenctrlFieldSrcEnumXosc32k XOSC32K oscillator output
	RegisterGenctrlFieldSrcEnumXosc32k RegisterGenctrlFieldSrcEnumType = 0x5

	// RegisterGenctrlFieldSrcEnumOsc8m OSC8M oscillator output
	RegisterGenctrlFieldSrcEnumOsc8m RegisterGenctrlFieldSrcEnumType = 0x6

	// RegisterGenctrlFieldSrcEnumDfll48m DFLL48M output
	RegisterGenctrlFieldSrcEnumDfll48m RegisterGenctrlFieldSrcEnumType = 0x7

	// RegisterGenctrlFieldSrcEnumDpll96m DPLL96M output
	RegisterGenctrlFieldSrcEnumDpll96m RegisterGenctrlFieldSrcEnumType = 0x8

	RegisterGenctrlFieldSrcShift = 8
	RegisterGenctrlFieldSrcMask  = 0x1f00
)

// GetSrc Source Select
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterGenctrlType) GetSrc() RegisterGenctrlFieldSrcEnumType {
	return RegisterGenctrlFieldSrcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGenctrlFieldSrcMask) >> RegisterGenctrlFieldSrcShift)
}

// SetSrc Source Select
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterGenctrlType) SetSrc(value RegisterGenctrlFieldSrcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGenctrlFieldSrcMask)|(uint32(value)<<RegisterGenctrlFieldSrcShift))
	r.WaitWrite()
}

const (
	RegisterGenctrlFieldGenenShift = 16
	RegisterGenctrlFieldGenenMask  = 0x10000
)

// GetGenen Generic Clock Generator Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterGenctrlType) GetGenen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGenctrlFieldGenenMask) != 0
}

// SetGenen Generic Clock Generator Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterGenctrlType) SetGenen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGenctrlFieldGenenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGenctrlFieldGenenMask)
	}
	r.WaitWrite()
}

const (
	RegisterGenctrlFieldIdcShift = 17
	RegisterGenctrlFieldIdcMask  = 0x20000
)

// GetIdc Improve Duty Cycle
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterGenctrlType) GetIdc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGenctrlFieldIdcMask) != 0
}

// SetIdc Improve Duty Cycle
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterGenctrlType) SetIdc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGenctrlFieldIdcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGenctrlFieldIdcMask)
	}
	r.WaitWrite()
}

const (
	RegisterGenctrlFieldOovShift = 18
	RegisterGenctrlFieldOovMask  = 0x40000
)

// GetOov Output Off Value
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterGenctrlType) GetOov() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGenctrlFieldOovMask) != 0
}

// SetOov Output Off Value
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterGenctrlType) SetOov(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGenctrlFieldOovMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGenctrlFieldOovMask)
	}
	r.WaitWrite()
}

const (
	RegisterGenctrlFieldOeShift = 19
	RegisterGenctrlFieldOeMask  = 0x80000
)

// GetOe Output Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterGenctrlType) GetOe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGenctrlFieldOeMask) != 0
}

// SetOe Output Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterGenctrlType) SetOe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGenctrlFieldOeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGenctrlFieldOeMask)
	}
	r.WaitWrite()
}

type RegisterGenctrlFieldDivselEnumType bool

const (
	// RegisterGenctrlFieldDivselEnumDiv1 Divide input directly by divider factor
	RegisterGenctrlFieldDivselEnumDiv1 RegisterGenctrlFieldDivselEnumType = false

	// RegisterGenctrlFieldDivselEnumDiv2 Divide input by 2^(divider factor+ 1)
	RegisterGenctrlFieldDivselEnumDiv2 RegisterGenctrlFieldDivselEnumType = true

	RegisterGenctrlFieldDivselShift = 20
	RegisterGenctrlFieldDivselMask  = 0x100000
)

// GetDivsel Divide Selection
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterGenctrlType) GetDivsel() RegisterGenctrlFieldDivselEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGenctrlFieldDivselMask) != 0
}

// SetDivsel Divide Selection
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterGenctrlType) SetDivsel(value RegisterGenctrlFieldDivselEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGenctrlFieldDivselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGenctrlFieldDivselMask)
	}
	r.WaitWrite()
}

const (
	RegisterGenctrlFieldRunstdbyShift = 21
	RegisterGenctrlFieldRunstdbyMask  = 0x200000
)

// GetRunstdby Run in Standby
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterGenctrlType) GetRunstdby() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGenctrlFieldRunstdbyMask) != 0
}

// SetRunstdby Run in Standby
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterGenctrlType) SetRunstdby(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGenctrlFieldRunstdbyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGenctrlFieldRunstdbyMask)
	}
	r.WaitWrite()
}

// RegisterGenctrlValue is a whole value of the GENCTRL register, built with the With
// methods and written with StoreValue. Build values in it rather than
// in a variable of the register type: the register's setters wait on its
// write-synchronization flag, which only the register itself has.
type RegisterGenctrlValue uint32

// LoadValue reads the register. A read may be stale while a write is in
// progress (see WriteComplete).
func (r *RegisterGenctrlType) LoadValue() RegisterGenctrlValue {
	return RegisterGenctrlValue(volatile.LoadUint32((*uint32)(r)))
}

// StoreValue writes v to the register in one store and waits for the
// write to complete (see WaitWrite).
func (r *RegisterGenctrlType) StoreValue(v RegisterGenctrlValue) {
	volatile.StoreUint32((*uint32)(r), uint32(v))
	r.WaitWrite()
}

// GetId returns the ID field of v.
func (v RegisterGenctrlValue) GetId() uint8 {
	return uint8((v & RegisterGenctrlFieldIdMask) >> RegisterGenctrlFieldIdShift)
}

// WithId returns v with the ID field set to value.
func (v RegisterGenctrlValue) WithId(value uint8) RegisterGenctrlValue {
	return (v &^ RegisterGenctrlFieldIdMask) | ((RegisterGenctrlValue(value) << RegisterGenctrlFieldIdShift) & RegisterGenctrlFieldIdMask)
}

// GetSrc returns the SRC field of v.
func (v RegisterGenctrlValue) GetSrc() RegisterGenctrlFieldSrcEnumType {
	return RegisterGenctrlFieldSrcEnumType((v & RegisterGenctrlFieldSrcMask) >> RegisterGenctrlFieldSrcShift)
}

// WithSrc returns v with the SRC field set to value.
func (v RegisterGenctrlValue) WithSrc(value RegisterGenctrlFieldSrcEnumType) RegisterGenctrlValue {
	return (v &^ RegisterGenctrlFieldSrcMask) | ((RegisterGenctrlValue(value) << RegisterGenctrlFieldSrcShift) & RegisterGenctrlFieldSrcMask)
}

// GetGenen returns the GENEN field of v.
func (v RegisterGenctrlValue) GetGenen() bool {
	return v&RegisterGenctrlFieldGenenMask != 0
}

// WithGenen returns v with the GENEN field set to value.
func (v RegisterGenctrlValue) WithGenen(value bool) RegisterGenctrlValue {
	if value {
		return v | RegisterGenctrlFieldGenenMask
	}
	return v &^ RegisterGenctrlFieldGenenMask
}

// GetIdc returns the IDC field of v.
func (v RegisterGenctrlValue) GetIdc() bool {
	return v&RegisterGenctrlFieldIdcMask != 0
}

// WithIdc returns v with the IDC field set to value.
func (v RegisterGenctrlValue) WithIdc(value bool) RegisterGenctrlValue {
	if value {
		return v | RegisterGenctrlFieldIdcMask
	}
	return v &^ RegisterGenctrlFieldIdcMask
}

// GetOov returns the OOV field of v.
func (v RegisterGenctrlValue) GetOov() bool {
	return v&RegisterGenctrlFieldOovMask != 0
}

// WithOov returns v with the OOV field set to value.
func (v RegisterGenctrlValue) WithOov(value bool) RegisterGenctrlValue {
	if value {
		return v | RegisterGenctrlFieldOovMask
	}
	return v &^ RegisterGenctrlFieldOovMask
}

// GetOe returns the OE field of v.
func (v RegisterGenctrlValue) GetOe() bool {
	return v&RegisterGenctrlFieldOeMask != 0
}

// WithOe returns v with the OE field set to value.
func (v RegisterGenctrlValue) WithOe(value bool) RegisterGenctrlValue {
	if value {
		return v | RegisterGenctrlFieldOeMask
	}
	return v &^ RegisterGenctrlFieldOeMask
}

// GetDivsel returns the DIVSEL field of v.
func (v RegisterGenctrlValue) GetDivsel() RegisterGenctrlFieldDivselEnumType {
	return RegisterGenctrlFieldDivselEnumType(v&RegisterGenctrlFieldDivselMask != 0)
}

// WithDivsel returns v with the DIVSEL field set to value.
func (v RegisterGenctrlValue) WithDivsel(value RegisterGenctrlFieldDivselEnumType) RegisterGenctrlValue {
	if value {
		return v | RegisterGenctrlFieldDivselMask
	}
	return v &^ RegisterGenctrlFieldDivselMask
}

// GetRunstdby returns the RUNSTDBY field of v.
func (v RegisterGenctrlValue) GetRunstdby() bool {
	return v&RegisterGenctrlFieldRunstdbyMask != 0
}

// WithRunstdby returns v with the RUNSTDBY field set to value.
func (v RegisterGenctrlValue) WithRunstdby(value bool) RegisterGenctrlValue {
	if value {
		return v | RegisterGenctrlFieldRunstdbyMask
	}
	return v &^ RegisterGenctrlFieldRunstdbyMask
}

// WriteComplete reports whether the last write to the register has
// completed: STATUS.SYNCBUSY is clear. Until then the register must not be written
// again, and a read may return a stale value.
func (r *RegisterGenctrlType) WriteComplete() bool {
	return volatile.LoadUint8((*uint8)(unsafe.Add(unsafe.Pointer(r), -3)))&0x80 == 0
}

// WaitWrite waits, yielding, until the last write to the register has
// completed (STATUS.SYNCBUSY is clear). It does not time out: the peripheral's
// clock must be running.
func (r *RegisterGenctrlType) WaitWrite() {
	for !(volatile.LoadUint8((*uint8)(unsafe.Add(unsafe.Pointer(r), -3)))&0x80 == 0) {
		runtime.Gosched()
	}
}

// StoreAndWait stores value, then waits for the write to complete (see
// WaitWrite).
func (r *RegisterGenctrlType) StoreAndWait(value uint32) {
	r.Store(value)
	r.WaitWrite()
}

// RegisterGendivType Generic Clock Generator Division
type RegisterGendivType uint32

// Load reads the register. A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterGendivType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

// Store writes value without waiting for the write to complete: see
// StoreAndWait.
func (r *RegisterGendivType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits sets the bits in mask and waits for the write to complete.
func (r *RegisterGendivType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
	r.WaitWrite()
}

// ClearBits clears the bits in mask and waits for the write to complete.
func (r *RegisterGendivType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
	r.WaitWrite()
}

func (r *RegisterGendivType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGendivFieldIdShift = 0
	RegisterGendivFieldIdMask  = 0xf
)

// GetId Generic Clock Generator Selection
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterGendivType) GetId() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGendivFieldIdMask) >> RegisterGendivFieldIdShift)
}

// SetId Generic Clock Generator Selection
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterGendivType) SetId(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGendivFieldIdMask)|(uint32(value)<<RegisterGendivFieldIdShift))
	r.WaitWrite()
}

const (
	RegisterGendivFieldDivShift = 8
	RegisterGendivFieldDivMask  = 0xffff00
)

// GetDiv Division Factor
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterGendivType) GetDiv() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterGendivFieldDivMask) >> RegisterGendivFieldDivShift)
}

// SetDiv Division Factor
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterGendivType) SetDiv(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGendivFieldDivMask)|(uint32(value)<<RegisterGendivFieldDivShift))
	r.WaitWrite()
}

// RegisterGendivValue is a whole value of the GENDIV register, built with the With
// methods and written with StoreValue. Build values in it rather than
// in a variable of the register type: the register's setters wait on its
// write-synchronization flag, which only the register itself has.
type RegisterGendivValue uint32

// LoadValue reads the register. A read may be stale while a write is in
// progress (see WriteComplete).
func (r *RegisterGendivType) LoadValue() RegisterGendivValue {
	return RegisterGendivValue(volatile.LoadUint32((*uint32)(r)))
}

// StoreValue writes v to the register in one store and waits for the
// write to complete (see WaitWrite).
func (r *RegisterGendivType) StoreValue(v RegisterGendivValue) {
	volatile.StoreUint32((*uint32)(r), uint32(v))
	r.WaitWrite()
}

// GetId returns the ID field of v.
func (v RegisterGendivValue) GetId() uint8 {
	return uint8((v & RegisterGendivFieldIdMask) >> RegisterGendivFieldIdShift)
}

// WithId returns v with the ID field set to value.
func (v RegisterGendivValue) WithId(value uint8) RegisterGendivValue {
	return (v &^ RegisterGendivFieldIdMask) | ((RegisterGendivValue(value) << RegisterGendivFieldIdShift) & RegisterGendivFieldIdMask)
}

// GetDiv returns the DIV field of v.
func (v RegisterGendivValue) GetDiv() uint16 {
	return uint16((v & RegisterGendivFieldDivMask) >> RegisterGendivFieldDivShift)
}

// WithDiv returns v with the DIV field set to value.
func (v RegisterGendivValue) WithDiv(value uint16) RegisterGendivValue {
	return (v &^ RegisterGendivFieldDivMask) | ((RegisterGendivValue(value) << RegisterGendivFieldDivShift) & RegisterGendivFieldDivMask)
}

// WriteComplete reports whether the last write to the register has
// completed: STATUS.SYNCBUSY is clear. Until then the register must not be written
// again, and a read may return a stale value.
func (r *RegisterGendivType) WriteComplete() bool {
	return volatile.LoadUint8((*uint8)(unsafe.Add(unsafe.Pointer(r), -7)))&0x80 == 0
}

// WaitWrite waits, yielding, until the last write to the register has
// completed (STATUS.SYNCBUSY is clear). It does not time out: the peripheral's
// clock must be running.
func (r *RegisterGendivType) WaitWrite() {
	for !(volatile.LoadUint8((*uint8)(unsafe.Add(unsafe.Pointer(r), -7)))&0x80 == 0) {
		runtime.Gosched()
	}
}

// StoreAndWait stores value, then waits for the write to complete (see
// WaitWrite).
func (r *RegisterGendivType) StoreAndWait(value uint32) {
	r.Store(value)
	r.WaitWrite()
}
