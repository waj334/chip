//go:build arm && cortexm && cortexm0 && cortexm0plus && armv6m && thumb && (atsamd21j18a || atsamd21e15a || atsamd21e15b || atsamd21e15bu || atsamd21e15cu || atsamd21e15l || atsamd21e16a || atsamd21e16b || atsamd21e16bu || atsamd21e16cu || atsamd21e16l || atsamd21e17a || atsamd21e17d || atsamd21e17du || atsamd21e17l || atsamd21e18a || atsamd21g15a || atsamd21g15b || atsamd21g15l || atsamd21g16a || atsamd21g16b || atsamd21g16l || atsamd21g17a || atsamd21g17au || atsamd21g17d || atsamd21g17l || atsamd21g18a || atsamd21g18au || atsamd21j15a || atsamd21j15b || atsamd21j16a || atsamd21j16b || atsamd21j17a || atsamd21j17d)

package mode1

import (
	"unsafe"
	"volatile"
)

var (
	Mode1 = (*_mode1)(unsafe.Pointer(uintptr(0x40001400)))
)

type _mode1 struct {
	Ctrl     RegisterCtrlType
	Readreq  RegisterReadreqType
	Evctrl   RegisterEvctrlType
	Intenclr RegisterIntenclrType
	Intenset RegisterIntensetType
	Intflag  RegisterIntflagType
	_        [1]byte
	Status   RegisterStatusType
	Dbgctrl  RegisterDbgctrlType
	Freqcorr RegisterFreqcorrType
	_        [3]byte
	Count    RegisterCountType
	_        [2]byte
	Per      RegisterPerType
	_        [2]byte
	Comp     [2]RegisterCompType
}

// RegisterCtrlType MODE1 Control
type RegisterCtrlType uint16

func (r *RegisterCtrlType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterCtrlType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCtrlType) StoreBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xf0e)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCtrlType) ClearBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xf0e)&^mask)
}

func (r *RegisterCtrlType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterCtrlFieldSwrstShift = 0
	RegisterCtrlFieldSwrstMask  = 0x1
)

// GetSwrst Software Reset
func (r *RegisterCtrlType) GetSwrst() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlFieldSwrstMask) != 0
}

// SetSwrst Software Reset
//
// SetSwrst sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrlType) SetSwrst() {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xf0e)|RegisterCtrlFieldSwrstMask)
}

const (
	RegisterCtrlFieldEnableShift = 1
	RegisterCtrlFieldEnableMask  = 0x2
)

// GetEnable Enable
func (r *RegisterCtrlType) GetEnable() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlFieldEnableMask) != 0
}

// SetEnable Enable
func (r *RegisterCtrlType) SetEnable(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xf0c)|RegisterCtrlFieldEnableMask)
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xf0c)&^RegisterCtrlFieldEnableMask)
	}
}

type RegisterCtrlFieldModeEnumType uint8

const (
	// RegisterCtrlFieldModeEnumCount32 Mode 0: 32-bit Counter
	RegisterCtrlFieldModeEnumCount32 RegisterCtrlFieldModeEnumType = 0x0

	// RegisterCtrlFieldModeEnumCount16 Mode 1: 16-bit Counter
	RegisterCtrlFieldModeEnumCount16 RegisterCtrlFieldModeEnumType = 0x1

	// RegisterCtrlFieldModeEnumClock Mode 2: Clock/Calendar
	RegisterCtrlFieldModeEnumClock RegisterCtrlFieldModeEnumType = 0x2

	RegisterCtrlFieldModeShift = 2
	RegisterCtrlFieldModeMask  = 0xc
)

// GetMode Operating Mode
func (r *RegisterCtrlType) GetMode() RegisterCtrlFieldModeEnumType {
	return RegisterCtrlFieldModeEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCtrlFieldModeMask) >> RegisterCtrlFieldModeShift)
}

// SetMode Operating Mode
func (r *RegisterCtrlType) SetMode(value RegisterCtrlFieldModeEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xf02)|(uint16(value)<<RegisterCtrlFieldModeShift))
}

type RegisterCtrlFieldPrescalerEnumType uint8

const (
	// RegisterCtrlFieldPrescalerEnumDiv1 CLK_RTC_CNT = GCLK_RTC/1
	RegisterCtrlFieldPrescalerEnumDiv1 RegisterCtrlFieldPrescalerEnumType = 0x0

	// RegisterCtrlFieldPrescalerEnumDiv2 CLK_RTC_CNT = GCLK_RTC/2
	RegisterCtrlFieldPrescalerEnumDiv2 RegisterCtrlFieldPrescalerEnumType = 0x1

	// RegisterCtrlFieldPrescalerEnumDiv4 CLK_RTC_CNT = GCLK_RTC/4
	RegisterCtrlFieldPrescalerEnumDiv4 RegisterCtrlFieldPrescalerEnumType = 0x2

	// RegisterCtrlFieldPrescalerEnumDiv8 CLK_RTC_CNT = GCLK_RTC/8
	RegisterCtrlFieldPrescalerEnumDiv8 RegisterCtrlFieldPrescalerEnumType = 0x3

	// RegisterCtrlFieldPrescalerEnumDiv16 CLK_RTC_CNT = GCLK_RTC/16
	RegisterCtrlFieldPrescalerEnumDiv16 RegisterCtrlFieldPrescalerEnumType = 0x4

	// RegisterCtrlFieldPrescalerEnumDiv32 CLK_RTC_CNT = GCLK_RTC/32
	RegisterCtrlFieldPrescalerEnumDiv32 RegisterCtrlFieldPrescalerEnumType = 0x5

	// RegisterCtrlFieldPrescalerEnumDiv64 CLK_RTC_CNT = GCLK_RTC/64
	RegisterCtrlFieldPrescalerEnumDiv64 RegisterCtrlFieldPrescalerEnumType = 0x6

	// RegisterCtrlFieldPrescalerEnumDiv128 CLK_RTC_CNT = GCLK_RTC/128
	RegisterCtrlFieldPrescalerEnumDiv128 RegisterCtrlFieldPrescalerEnumType = 0x7

	// RegisterCtrlFieldPrescalerEnumDiv256 CLK_RTC_CNT = GCLK_RTC/256
	RegisterCtrlFieldPrescalerEnumDiv256 RegisterCtrlFieldPrescalerEnumType = 0x8

	// RegisterCtrlFieldPrescalerEnumDiv512 CLK_RTC_CNT = GCLK_RTC/512
	RegisterCtrlFieldPrescalerEnumDiv512 RegisterCtrlFieldPrescalerEnumType = 0x9

	// RegisterCtrlFieldPrescalerEnumDiv1024 CLK_RTC_CNT = GCLK_RTC/1024
	RegisterCtrlFieldPrescalerEnumDiv1024 RegisterCtrlFieldPrescalerEnumType = 0xa

	RegisterCtrlFieldPrescalerShift = 8
	RegisterCtrlFieldPrescalerMask  = 0xf00
)

// GetPrescaler Prescaler
func (r *RegisterCtrlType) GetPrescaler() RegisterCtrlFieldPrescalerEnumType {
	return RegisterCtrlFieldPrescalerEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCtrlFieldPrescalerMask) >> RegisterCtrlFieldPrescalerShift)
}

// SetPrescaler Prescaler
func (r *RegisterCtrlType) SetPrescaler(value RegisterCtrlFieldPrescalerEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xe)|(uint16(value)<<RegisterCtrlFieldPrescalerShift))
}

// RegisterReadreqType Read Request
type RegisterReadreqType uint16

func (r *RegisterReadreqType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterReadreqType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterReadreqType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterReadreqType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterReadreqType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterReadreqFieldAddrShift = 0
	RegisterReadreqFieldAddrMask  = 0x3f
)

// GetAddr Address
func (r *RegisterReadreqType) GetAddr() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterReadreqFieldAddrMask) >> RegisterReadreqFieldAddrShift)
}

// SetAddr Address
func (r *RegisterReadreqType) SetAddr(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterReadreqFieldAddrMask)|(uint16(value)<<RegisterReadreqFieldAddrShift))
}

const (
	RegisterReadreqFieldRcontShift = 14
	RegisterReadreqFieldRcontMask  = 0x4000
)

// GetRcont Read Continuously
func (r *RegisterReadreqType) GetRcont() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterReadreqFieldRcontMask) != 0
}

// SetRcont Read Continuously
func (r *RegisterReadreqType) SetRcont(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterReadreqFieldRcontMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterReadreqFieldRcontMask)
	}
}

const (
	RegisterReadreqFieldRreqShift = 15
	RegisterReadreqFieldRreqMask  = 0x8000
)

// GetRreq Read Request
func (r *RegisterReadreqType) GetRreq() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterReadreqFieldRreqMask) != 0
}

// SetRreq Read Request
func (r *RegisterReadreqType) SetRreq(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterReadreqFieldRreqMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterReadreqFieldRreqMask)
	}
}

// RegisterEvctrlType MODE1 Event Control
type RegisterEvctrlType uint16

func (r *RegisterEvctrlType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterEvctrlType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterEvctrlType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterEvctrlType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterEvctrlType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterEvctrlFieldPereo0Shift = 0
	RegisterEvctrlFieldPereo0Mask  = 0x1
)

// GetPereo0 Periodic Interval 0 Event Output Enable
func (r *RegisterEvctrlType) GetPereo0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEvctrlFieldPereo0Mask) != 0
}

// SetPereo0 Periodic Interval 0 Event Output Enable
func (r *RegisterEvctrlType) SetPereo0(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEvctrlFieldPereo0Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEvctrlFieldPereo0Mask)
	}
}

const (
	RegisterEvctrlFieldPereo1Shift = 1
	RegisterEvctrlFieldPereo1Mask  = 0x2
)

// GetPereo1 Periodic Interval 1 Event Output Enable
func (r *RegisterEvctrlType) GetPereo1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEvctrlFieldPereo1Mask) != 0
}

// SetPereo1 Periodic Interval 1 Event Output Enable
func (r *RegisterEvctrlType) SetPereo1(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEvctrlFieldPereo1Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEvctrlFieldPereo1Mask)
	}
}

const (
	RegisterEvctrlFieldPereo2Shift = 2
	RegisterEvctrlFieldPereo2Mask  = 0x4
)

// GetPereo2 Periodic Interval 2 Event Output Enable
func (r *RegisterEvctrlType) GetPereo2() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEvctrlFieldPereo2Mask) != 0
}

// SetPereo2 Periodic Interval 2 Event Output Enable
func (r *RegisterEvctrlType) SetPereo2(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEvctrlFieldPereo2Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEvctrlFieldPereo2Mask)
	}
}

const (
	RegisterEvctrlFieldPereo3Shift = 3
	RegisterEvctrlFieldPereo3Mask  = 0x8
)

// GetPereo3 Periodic Interval 3 Event Output Enable
func (r *RegisterEvctrlType) GetPereo3() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEvctrlFieldPereo3Mask) != 0
}

// SetPereo3 Periodic Interval 3 Event Output Enable
func (r *RegisterEvctrlType) SetPereo3(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEvctrlFieldPereo3Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEvctrlFieldPereo3Mask)
	}
}

const (
	RegisterEvctrlFieldPereo4Shift = 4
	RegisterEvctrlFieldPereo4Mask  = 0x10
)

// GetPereo4 Periodic Interval 4 Event Output Enable
func (r *RegisterEvctrlType) GetPereo4() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEvctrlFieldPereo4Mask) != 0
}

// SetPereo4 Periodic Interval 4 Event Output Enable
func (r *RegisterEvctrlType) SetPereo4(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEvctrlFieldPereo4Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEvctrlFieldPereo4Mask)
	}
}

const (
	RegisterEvctrlFieldPereo5Shift = 5
	RegisterEvctrlFieldPereo5Mask  = 0x20
)

// GetPereo5 Periodic Interval 5 Event Output Enable
func (r *RegisterEvctrlType) GetPereo5() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEvctrlFieldPereo5Mask) != 0
}

// SetPereo5 Periodic Interval 5 Event Output Enable
func (r *RegisterEvctrlType) SetPereo5(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEvctrlFieldPereo5Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEvctrlFieldPereo5Mask)
	}
}

const (
	RegisterEvctrlFieldPereo6Shift = 6
	RegisterEvctrlFieldPereo6Mask  = 0x40
)

// GetPereo6 Periodic Interval 6 Event Output Enable
func (r *RegisterEvctrlType) GetPereo6() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEvctrlFieldPereo6Mask) != 0
}

// SetPereo6 Periodic Interval 6 Event Output Enable
func (r *RegisterEvctrlType) SetPereo6(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEvctrlFieldPereo6Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEvctrlFieldPereo6Mask)
	}
}

const (
	RegisterEvctrlFieldPereo7Shift = 7
	RegisterEvctrlFieldPereo7Mask  = 0x80
)

// GetPereo7 Periodic Interval 7 Event Output Enable
func (r *RegisterEvctrlType) GetPereo7() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEvctrlFieldPereo7Mask) != 0
}

// SetPereo7 Periodic Interval 7 Event Output Enable
func (r *RegisterEvctrlType) SetPereo7(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEvctrlFieldPereo7Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEvctrlFieldPereo7Mask)
	}
}

const (
	RegisterEvctrlFieldCmpeo0Shift = 8
	RegisterEvctrlFieldCmpeo0Mask  = 0x100
)

// GetCmpeo0 Compare 0 Event Output Enable
func (r *RegisterEvctrlType) GetCmpeo0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEvctrlFieldCmpeo0Mask) != 0
}

// SetCmpeo0 Compare 0 Event Output Enable
func (r *RegisterEvctrlType) SetCmpeo0(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEvctrlFieldCmpeo0Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEvctrlFieldCmpeo0Mask)
	}
}

const (
	RegisterEvctrlFieldCmpeo1Shift = 9
	RegisterEvctrlFieldCmpeo1Mask  = 0x200
)

// GetCmpeo1 Compare 1 Event Output Enable
func (r *RegisterEvctrlType) GetCmpeo1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEvctrlFieldCmpeo1Mask) != 0
}

// SetCmpeo1 Compare 1 Event Output Enable
func (r *RegisterEvctrlType) SetCmpeo1(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEvctrlFieldCmpeo1Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEvctrlFieldCmpeo1Mask)
	}
}

const (
	RegisterEvctrlFieldOvfeoShift = 15
	RegisterEvctrlFieldOvfeoMask  = 0x8000
)

// GetOvfeo Overflow Event Output Enable
func (r *RegisterEvctrlType) GetOvfeo() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEvctrlFieldOvfeoMask) != 0
}

// SetOvfeo Overflow Event Output Enable
func (r *RegisterEvctrlType) SetOvfeo(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEvctrlFieldOvfeoMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEvctrlFieldOvfeoMask)
	}
}

// RegisterIntenclrType MODE1 Interrupt Enable Clear
type RegisterIntenclrType uint8

func (r *RegisterIntenclrType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterIntenclrType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntenclrType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntenclrType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), 0)
}

func (r *RegisterIntenclrType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterIntenclrFieldCmp0Shift = 0
	RegisterIntenclrFieldCmp0Mask  = 0x1
)

// GetCmp0 Compare 0 Interrupt Enable
func (r *RegisterIntenclrType) GetCmp0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldCmp0Mask) != 0
}

// ClearCmp0 Compare 0 Interrupt Enable
//
// ClearCmp0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearCmp0() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldCmp0Mask)
}

const (
	RegisterIntenclrFieldCmp1Shift = 1
	RegisterIntenclrFieldCmp1Mask  = 0x2
)

// GetCmp1 Compare 1 Interrupt Enable
func (r *RegisterIntenclrType) GetCmp1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldCmp1Mask) != 0
}

// ClearCmp1 Compare 1 Interrupt Enable
//
// ClearCmp1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearCmp1() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldCmp1Mask)
}

const (
	RegisterIntenclrFieldSyncrdyShift = 6
	RegisterIntenclrFieldSyncrdyMask  = 0x40
)

// GetSyncrdy Synchronization Ready Interrupt Enable
func (r *RegisterIntenclrType) GetSyncrdy() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldSyncrdyMask) != 0
}

// ClearSyncrdy Synchronization Ready Interrupt Enable
//
// ClearSyncrdy clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearSyncrdy() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldSyncrdyMask)
}

const (
	RegisterIntenclrFieldOvfShift = 7
	RegisterIntenclrFieldOvfMask  = 0x80
)

// GetOvf Overflow Interrupt Enable
func (r *RegisterIntenclrType) GetOvf() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldOvfMask) != 0
}

// ClearOvf Overflow Interrupt Enable
//
// ClearOvf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearOvf() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldOvfMask)
}

// RegisterIntensetType MODE1 Interrupt Enable Set
type RegisterIntensetType uint8

func (r *RegisterIntensetType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterIntensetType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntensetType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntensetType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), 0)
}

func (r *RegisterIntensetType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterIntensetFieldCmp0Shift = 0
	RegisterIntensetFieldCmp0Mask  = 0x1
)

// GetCmp0 Compare 0 Interrupt Enable
func (r *RegisterIntensetType) GetCmp0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldCmp0Mask) != 0
}

// SetCmp0 Compare 0 Interrupt Enable
//
// SetCmp0 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetCmp0() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldCmp0Mask)
}

const (
	RegisterIntensetFieldCmp1Shift = 1
	RegisterIntensetFieldCmp1Mask  = 0x2
)

// GetCmp1 Compare 1 Interrupt Enable
func (r *RegisterIntensetType) GetCmp1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldCmp1Mask) != 0
}

// SetCmp1 Compare 1 Interrupt Enable
//
// SetCmp1 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetCmp1() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldCmp1Mask)
}

const (
	RegisterIntensetFieldSyncrdyShift = 6
	RegisterIntensetFieldSyncrdyMask  = 0x40
)

// GetSyncrdy Synchronization Ready Interrupt Enable
func (r *RegisterIntensetType) GetSyncrdy() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldSyncrdyMask) != 0
}

// SetSyncrdy Synchronization Ready Interrupt Enable
//
// SetSyncrdy sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetSyncrdy() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldSyncrdyMask)
}

const (
	RegisterIntensetFieldOvfShift = 7
	RegisterIntensetFieldOvfMask  = 0x80
)

// GetOvf Overflow Interrupt Enable
func (r *RegisterIntensetType) GetOvf() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldOvfMask) != 0
}

// SetOvf Overflow Interrupt Enable
//
// SetOvf sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetOvf() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldOvfMask)
}

// RegisterIntflagType MODE1 Interrupt Flag Status and Clear
type RegisterIntflagType uint8

func (r *RegisterIntflagType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterIntflagType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntflagType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntflagType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), 0)
}

func (r *RegisterIntflagType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterIntflagFieldCmp0Shift = 0
	RegisterIntflagFieldCmp0Mask  = 0x1
)

// GetCmp0 Compare 0
func (r *RegisterIntflagType) GetCmp0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldCmp0Mask) != 0
}

// ClearCmp0 Compare 0
//
// ClearCmp0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearCmp0() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldCmp0Mask)
}

const (
	RegisterIntflagFieldCmp1Shift = 1
	RegisterIntflagFieldCmp1Mask  = 0x2
)

// GetCmp1 Compare 1
func (r *RegisterIntflagType) GetCmp1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldCmp1Mask) != 0
}

// ClearCmp1 Compare 1
//
// ClearCmp1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearCmp1() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldCmp1Mask)
}

const (
	RegisterIntflagFieldSyncrdyShift = 6
	RegisterIntflagFieldSyncrdyMask  = 0x40
)

// GetSyncrdy Synchronization Ready
func (r *RegisterIntflagType) GetSyncrdy() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldSyncrdyMask) != 0
}

// ClearSyncrdy Synchronization Ready
//
// ClearSyncrdy clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearSyncrdy() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldSyncrdyMask)
}

const (
	RegisterIntflagFieldOvfShift = 7
	RegisterIntflagFieldOvfMask  = 0x80
)

// GetOvf Overflow
func (r *RegisterIntflagType) GetOvf() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldOvfMask) != 0
}

// ClearOvf Overflow
//
// ClearOvf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearOvf() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldOvfMask)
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

// GetSyncbusy Synchronization Busy
func (r *RegisterStatusType) GetSyncbusy() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterStatusFieldSyncbusyMask) != 0
}

// SetSyncbusy Synchronization Busy
func (r *RegisterStatusType) SetSyncbusy(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterStatusFieldSyncbusyMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterStatusFieldSyncbusyMask)
	}
}

// RegisterDbgctrlType Debug Control
type RegisterDbgctrlType uint8

func (r *RegisterDbgctrlType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterDbgctrlType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterDbgctrlType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterDbgctrlType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterDbgctrlType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterDbgctrlFieldDbgrunShift = 0
	RegisterDbgctrlFieldDbgrunMask  = 0x1
)

// GetDbgrun Run During Debug
func (r *RegisterDbgctrlType) GetDbgrun() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterDbgctrlFieldDbgrunMask) != 0
}

// SetDbgrun Run During Debug
func (r *RegisterDbgctrlType) SetDbgrun(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterDbgctrlFieldDbgrunMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterDbgctrlFieldDbgrunMask)
	}
}

// RegisterFreqcorrType Frequency Correction
type RegisterFreqcorrType uint8

func (r *RegisterFreqcorrType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterFreqcorrType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterFreqcorrType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterFreqcorrType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterFreqcorrType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterFreqcorrFieldValueShift = 0
	RegisterFreqcorrFieldValueMask  = 0x7f
)

// GetValue Correction Value
func (r *RegisterFreqcorrType) GetValue() uint8 {
	return uint8((volatile.LoadUint8((*uint8)(r)) & RegisterFreqcorrFieldValueMask) >> RegisterFreqcorrFieldValueShift)
}

// SetValue Correction Value
func (r *RegisterFreqcorrType) SetValue(value uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterFreqcorrFieldValueMask)|(uint8(value)<<RegisterFreqcorrFieldValueShift))
}

const (
	RegisterFreqcorrFieldSignShift = 7
	RegisterFreqcorrFieldSignMask  = 0x80
)

// GetSign Correction Sign
func (r *RegisterFreqcorrType) GetSign() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterFreqcorrFieldSignMask) != 0
}

// SetSign Correction Sign
func (r *RegisterFreqcorrType) SetSign(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterFreqcorrFieldSignMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterFreqcorrFieldSignMask)
	}
}

// RegisterCountType MODE1 Counter Value
type RegisterCountType uint16

func (r *RegisterCountType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterCountType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterCountType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterCountType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterCountType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterCountFieldCountShift = 0
	RegisterCountFieldCountMask  = 0xffff
)

// GetCount Counter Value
func (r *RegisterCountType) GetCount() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterCountFieldCountMask) >> RegisterCountFieldCountShift)
}

// SetCount Counter Value
func (r *RegisterCountType) SetCount(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCountFieldCountMask)|(uint16(value)<<RegisterCountFieldCountShift))
}

// RegisterPerType MODE1 Counter Period
type RegisterPerType uint16

func (r *RegisterPerType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterPerType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterPerType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterPerType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterPerType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterPerFieldPerShift = 0
	RegisterPerFieldPerMask  = 0xffff
)

// GetPer Counter Period
func (r *RegisterPerType) GetPer() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterPerFieldPerMask) >> RegisterPerFieldPerShift)
}

// SetPer Counter Period
func (r *RegisterPerType) SetPer(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterPerFieldPerMask)|(uint16(value)<<RegisterPerFieldPerShift))
}

// RegisterCompType MODE1 Compare n Value
type RegisterCompType uint16

func (r *RegisterCompType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterCompType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterCompType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterCompType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterCompType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterCompFieldCompShift = 0
	RegisterCompFieldCompMask  = 0xffff
)

// GetComp Compare Value
func (r *RegisterCompType) GetComp() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterCompFieldCompMask) >> RegisterCompFieldCompShift)
}

// SetComp Compare Value
func (r *RegisterCompType) SetComp(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCompFieldCompMask)|(uint16(value)<<RegisterCompFieldCompShift))
}
