//go:build arm && cortexm && cortexm0 && cortexm0plus && armv6m && thumb && (atsamd21j18a || atsamd21e15a || atsamd21e15b || atsamd21e15bu || atsamd21e15cu || atsamd21e15l || atsamd21e16a || atsamd21e16b || atsamd21e16bu || atsamd21e16cu || atsamd21e16l || atsamd21e17a || atsamd21e17d || atsamd21e17du || atsamd21e17l || atsamd21e18a || atsamd21g15a || atsamd21g15b || atsamd21g15l || atsamd21g16a || atsamd21g16b || atsamd21g16l || atsamd21g17a || atsamd21g17au || atsamd21g17d || atsamd21g17l || atsamd21g18a || atsamd21g18au || atsamd21j15a || atsamd21j15b || atsamd21j16a || atsamd21j16b || atsamd21j17a || atsamd21j17d)

package gclk

import (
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

func (r *RegisterCtrlType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterCtrlType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCtrlType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCtrlType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), 0)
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
func (r *RegisterCtrlType) GetSwrst() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlFieldSwrstMask) != 0
}

// SetSwrst Software Reset
//
// SetSwrst sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrlType) SetSwrst() {
	volatile.StoreUint8((*uint8)(r), RegisterCtrlFieldSwrstMask)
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

func (r *RegisterGenctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGenctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGenctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGenctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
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
func (r *RegisterGenctrlType) GetId() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGenctrlFieldIdMask) >> RegisterGenctrlFieldIdShift)
}

// SetId Generic Clock Generator Selection
func (r *RegisterGenctrlType) SetId(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGenctrlFieldIdMask)|(uint32(value)<<RegisterGenctrlFieldIdShift))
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
func (r *RegisterGenctrlType) GetSrc() RegisterGenctrlFieldSrcEnumType {
	return RegisterGenctrlFieldSrcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGenctrlFieldSrcMask) >> RegisterGenctrlFieldSrcShift)
}

// SetSrc Source Select
func (r *RegisterGenctrlType) SetSrc(value RegisterGenctrlFieldSrcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGenctrlFieldSrcMask)|(uint32(value)<<RegisterGenctrlFieldSrcShift))
}

const (
	RegisterGenctrlFieldGenenShift = 16
	RegisterGenctrlFieldGenenMask  = 0x10000
)

// GetGenen Generic Clock Generator Enable
func (r *RegisterGenctrlType) GetGenen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGenctrlFieldGenenMask) != 0
}

// SetGenen Generic Clock Generator Enable
func (r *RegisterGenctrlType) SetGenen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGenctrlFieldGenenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGenctrlFieldGenenMask)
	}
}

const (
	RegisterGenctrlFieldIdcShift = 17
	RegisterGenctrlFieldIdcMask  = 0x20000
)

// GetIdc Improve Duty Cycle
func (r *RegisterGenctrlType) GetIdc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGenctrlFieldIdcMask) != 0
}

// SetIdc Improve Duty Cycle
func (r *RegisterGenctrlType) SetIdc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGenctrlFieldIdcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGenctrlFieldIdcMask)
	}
}

const (
	RegisterGenctrlFieldOovShift = 18
	RegisterGenctrlFieldOovMask  = 0x40000
)

// GetOov Output Off Value
func (r *RegisterGenctrlType) GetOov() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGenctrlFieldOovMask) != 0
}

// SetOov Output Off Value
func (r *RegisterGenctrlType) SetOov(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGenctrlFieldOovMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGenctrlFieldOovMask)
	}
}

const (
	RegisterGenctrlFieldOeShift = 19
	RegisterGenctrlFieldOeMask  = 0x80000
)

// GetOe Output Enable
func (r *RegisterGenctrlType) GetOe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGenctrlFieldOeMask) != 0
}

// SetOe Output Enable
func (r *RegisterGenctrlType) SetOe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGenctrlFieldOeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGenctrlFieldOeMask)
	}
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
func (r *RegisterGenctrlType) GetDivsel() RegisterGenctrlFieldDivselEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGenctrlFieldDivselMask) != 0
}

// SetDivsel Divide Selection
func (r *RegisterGenctrlType) SetDivsel(value RegisterGenctrlFieldDivselEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGenctrlFieldDivselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGenctrlFieldDivselMask)
	}
}

const (
	RegisterGenctrlFieldRunstdbyShift = 21
	RegisterGenctrlFieldRunstdbyMask  = 0x200000
)

// GetRunstdby Run in Standby
func (r *RegisterGenctrlType) GetRunstdby() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGenctrlFieldRunstdbyMask) != 0
}

// SetRunstdby Run in Standby
func (r *RegisterGenctrlType) SetRunstdby(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGenctrlFieldRunstdbyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGenctrlFieldRunstdbyMask)
	}
}

// RegisterGendivType Generic Clock Generator Division
type RegisterGendivType uint32

func (r *RegisterGendivType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGendivType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGendivType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGendivType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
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
func (r *RegisterGendivType) GetId() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGendivFieldIdMask) >> RegisterGendivFieldIdShift)
}

// SetId Generic Clock Generator Selection
func (r *RegisterGendivType) SetId(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGendivFieldIdMask)|(uint32(value)<<RegisterGendivFieldIdShift))
}

const (
	RegisterGendivFieldDivShift = 8
	RegisterGendivFieldDivMask  = 0xffff00
)

// GetDiv Division Factor
func (r *RegisterGendivType) GetDiv() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterGendivFieldDivMask) >> RegisterGendivFieldDivShift)
}

// SetDiv Division Factor
func (r *RegisterGendivType) SetDiv(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGendivFieldDivMask)|(uint32(value)<<RegisterGendivFieldDivShift))
}
