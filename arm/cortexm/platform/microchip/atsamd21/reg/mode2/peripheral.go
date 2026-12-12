//go:build arm && cortexm && cortexm0 && cortexm0plus && armv6m && thumb && (atsamd21j18a || atsamd21e15a || atsamd21e15b || atsamd21e15bu || atsamd21e15cu || atsamd21e15l || atsamd21e16a || atsamd21e16b || atsamd21e16bu || atsamd21e16cu || atsamd21e16l || atsamd21e17a || atsamd21e17d || atsamd21e17du || atsamd21e17l || atsamd21e18a || atsamd21g15a || atsamd21g15b || atsamd21g15l || atsamd21g16a || atsamd21g16b || atsamd21g16l || atsamd21g17a || atsamd21g17au || atsamd21g17d || atsamd21g17l || atsamd21g18a || atsamd21g18au || atsamd21j15a || atsamd21j15b || atsamd21j16a || atsamd21j16b || atsamd21j17a || atsamd21j17d)

package mode2

import (
	"unsafe"
	"volatile"
)

var (
	Mode2 = (*_mode2)(unsafe.Pointer(uintptr(0x40001400)))
)

type _mode2 struct {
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
	Clock    RegisterClockType
	_        [4]byte
	Alarm    RegisterAlarmType
	Mask     RegisterMaskType
}

// RegisterCtrlType MODE2 Control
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
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xfce)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCtrlType) ClearBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xfce)&^mask)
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
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xfce)|RegisterCtrlFieldSwrstMask)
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
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xfcc)|RegisterCtrlFieldEnableMask)
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xfcc)&^RegisterCtrlFieldEnableMask)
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
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xfc2)|(uint16(value)<<RegisterCtrlFieldModeShift))
}

const (
	RegisterCtrlFieldClkrepShift = 6
	RegisterCtrlFieldClkrepMask  = 0x40
)

// GetClkrep Clock Representation
func (r *RegisterCtrlType) GetClkrep() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlFieldClkrepMask) != 0
}

// SetClkrep Clock Representation
func (r *RegisterCtrlType) SetClkrep(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xf8e)|RegisterCtrlFieldClkrepMask)
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xf8e)&^RegisterCtrlFieldClkrepMask)
	}
}

const (
	RegisterCtrlFieldMatchclrShift = 7
	RegisterCtrlFieldMatchclrMask  = 0x80
)

// GetMatchclr Clear on Match
func (r *RegisterCtrlType) GetMatchclr() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlFieldMatchclrMask) != 0
}

// SetMatchclr Clear on Match
func (r *RegisterCtrlType) SetMatchclr(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xf4e)|RegisterCtrlFieldMatchclrMask)
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xf4e)&^RegisterCtrlFieldMatchclrMask)
	}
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
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xce)|(uint16(value)<<RegisterCtrlFieldPrescalerShift))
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

// RegisterEvctrlType MODE2 Event Control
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
	RegisterEvctrlFieldAlarmeo0Shift = 8
	RegisterEvctrlFieldAlarmeo0Mask  = 0x100
)

// GetAlarmeo0 Alarm 0 Event Output Enable
func (r *RegisterEvctrlType) GetAlarmeo0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEvctrlFieldAlarmeo0Mask) != 0
}

// SetAlarmeo0 Alarm 0 Event Output Enable
func (r *RegisterEvctrlType) SetAlarmeo0(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEvctrlFieldAlarmeo0Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEvctrlFieldAlarmeo0Mask)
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

// RegisterIntenclrType MODE2 Interrupt Enable Clear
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
	RegisterIntenclrFieldAlarm0Shift = 0
	RegisterIntenclrFieldAlarm0Mask  = 0x1
)

// GetAlarm0 Alarm 0 Interrupt Enable
func (r *RegisterIntenclrType) GetAlarm0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldAlarm0Mask) != 0
}

// ClearAlarm0 Alarm 0 Interrupt Enable
//
// ClearAlarm0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearAlarm0() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldAlarm0Mask)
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

// RegisterIntensetType MODE2 Interrupt Enable Set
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
	RegisterIntensetFieldAlarm0Shift = 0
	RegisterIntensetFieldAlarm0Mask  = 0x1
)

// GetAlarm0 Alarm 0 Interrupt Enable
func (r *RegisterIntensetType) GetAlarm0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldAlarm0Mask) != 0
}

// SetAlarm0 Alarm 0 Interrupt Enable
//
// SetAlarm0 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetAlarm0() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldAlarm0Mask)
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

// RegisterIntflagType MODE2 Interrupt Flag Status and Clear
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
	RegisterIntflagFieldAlarm0Shift = 0
	RegisterIntflagFieldAlarm0Mask  = 0x1
)

// GetAlarm0 Alarm 0
func (r *RegisterIntflagType) GetAlarm0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldAlarm0Mask) != 0
}

// ClearAlarm0 Alarm 0
//
// ClearAlarm0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearAlarm0() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldAlarm0Mask)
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

// RegisterClockType MODE2 Clock Value
type RegisterClockType uint32

func (r *RegisterClockType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClockType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClockType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClockType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClockType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClockFieldSecondShift = 0
	RegisterClockFieldSecondMask  = 0x3f
)

// GetSecond Second
func (r *RegisterClockType) GetSecond() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClockFieldSecondMask) >> RegisterClockFieldSecondShift)
}

// SetSecond Second
func (r *RegisterClockType) SetSecond(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClockFieldSecondMask)|(uint32(value)<<RegisterClockFieldSecondShift))
}

const (
	RegisterClockFieldMinuteShift = 6
	RegisterClockFieldMinuteMask  = 0xfc0
)

// GetMinute Minute
func (r *RegisterClockType) GetMinute() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClockFieldMinuteMask) >> RegisterClockFieldMinuteShift)
}

// SetMinute Minute
func (r *RegisterClockType) SetMinute(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClockFieldMinuteMask)|(uint32(value)<<RegisterClockFieldMinuteShift))
}

type RegisterClockFieldHourEnumType uint8

const (
	// RegisterClockFieldHourEnumAm AM when CLKREP in 12-hour
	RegisterClockFieldHourEnumAm RegisterClockFieldHourEnumType = 0x0

	// RegisterClockFieldHourEnumPm PM when CLKREP in 12-hour
	RegisterClockFieldHourEnumPm RegisterClockFieldHourEnumType = 0x10

	RegisterClockFieldHourShift = 12
	RegisterClockFieldHourMask  = 0x1f000
)

// GetHour Hour
func (r *RegisterClockType) GetHour() RegisterClockFieldHourEnumType {
	return RegisterClockFieldHourEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterClockFieldHourMask) >> RegisterClockFieldHourShift)
}

// SetHour Hour
func (r *RegisterClockType) SetHour(value RegisterClockFieldHourEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClockFieldHourMask)|(uint32(value)<<RegisterClockFieldHourShift))
}

const (
	RegisterClockFieldDayShift = 17
	RegisterClockFieldDayMask  = 0x3e0000
)

// GetDay Day
func (r *RegisterClockType) GetDay() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClockFieldDayMask) >> RegisterClockFieldDayShift)
}

// SetDay Day
func (r *RegisterClockType) SetDay(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClockFieldDayMask)|(uint32(value)<<RegisterClockFieldDayShift))
}

const (
	RegisterClockFieldMonthShift = 22
	RegisterClockFieldMonthMask  = 0x3c00000
)

// GetMonth Month
func (r *RegisterClockType) GetMonth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClockFieldMonthMask) >> RegisterClockFieldMonthShift)
}

// SetMonth Month
func (r *RegisterClockType) SetMonth(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClockFieldMonthMask)|(uint32(value)<<RegisterClockFieldMonthShift))
}

const (
	RegisterClockFieldYearShift = 26
	RegisterClockFieldYearMask  = 0xfc000000
)

// GetYear Year
func (r *RegisterClockType) GetYear() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClockFieldYearMask) >> RegisterClockFieldYearShift)
}

// SetYear Year
func (r *RegisterClockType) SetYear(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClockFieldYearMask)|(uint32(value)<<RegisterClockFieldYearShift))
}

// RegisterAlarmType MODE2_ALARM Alarm n Value
type RegisterAlarmType uint32

func (r *RegisterAlarmType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAlarmType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAlarmType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAlarmType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAlarmType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAlarmFieldSecondShift = 0
	RegisterAlarmFieldSecondMask  = 0x3f
)

// GetSecond Second
func (r *RegisterAlarmType) GetSecond() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAlarmFieldSecondMask) >> RegisterAlarmFieldSecondShift)
}

// SetSecond Second
func (r *RegisterAlarmType) SetSecond(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAlarmFieldSecondMask)|(uint32(value)<<RegisterAlarmFieldSecondShift))
}

const (
	RegisterAlarmFieldMinuteShift = 6
	RegisterAlarmFieldMinuteMask  = 0xfc0
)

// GetMinute Minute
func (r *RegisterAlarmType) GetMinute() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAlarmFieldMinuteMask) >> RegisterAlarmFieldMinuteShift)
}

// SetMinute Minute
func (r *RegisterAlarmType) SetMinute(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAlarmFieldMinuteMask)|(uint32(value)<<RegisterAlarmFieldMinuteShift))
}

type RegisterAlarmFieldHourEnumType uint8

const (
	// RegisterAlarmFieldHourEnumAm Morning hour
	RegisterAlarmFieldHourEnumAm RegisterAlarmFieldHourEnumType = 0x0

	// RegisterAlarmFieldHourEnumPm Afternoon hour
	RegisterAlarmFieldHourEnumPm RegisterAlarmFieldHourEnumType = 0x10

	RegisterAlarmFieldHourShift = 12
	RegisterAlarmFieldHourMask  = 0x1f000
)

// GetHour Hour
func (r *RegisterAlarmType) GetHour() RegisterAlarmFieldHourEnumType {
	return RegisterAlarmFieldHourEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterAlarmFieldHourMask) >> RegisterAlarmFieldHourShift)
}

// SetHour Hour
func (r *RegisterAlarmType) SetHour(value RegisterAlarmFieldHourEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAlarmFieldHourMask)|(uint32(value)<<RegisterAlarmFieldHourShift))
}

const (
	RegisterAlarmFieldDayShift = 17
	RegisterAlarmFieldDayMask  = 0x3e0000
)

// GetDay Day
func (r *RegisterAlarmType) GetDay() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAlarmFieldDayMask) >> RegisterAlarmFieldDayShift)
}

// SetDay Day
func (r *RegisterAlarmType) SetDay(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAlarmFieldDayMask)|(uint32(value)<<RegisterAlarmFieldDayShift))
}

const (
	RegisterAlarmFieldMonthShift = 22
	RegisterAlarmFieldMonthMask  = 0x3c00000
)

// GetMonth Month
func (r *RegisterAlarmType) GetMonth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAlarmFieldMonthMask) >> RegisterAlarmFieldMonthShift)
}

// SetMonth Month
func (r *RegisterAlarmType) SetMonth(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAlarmFieldMonthMask)|(uint32(value)<<RegisterAlarmFieldMonthShift))
}

const (
	RegisterAlarmFieldYearShift = 26
	RegisterAlarmFieldYearMask  = 0xfc000000
)

// GetYear Year
func (r *RegisterAlarmType) GetYear() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAlarmFieldYearMask) >> RegisterAlarmFieldYearShift)
}

// SetYear Year
func (r *RegisterAlarmType) SetYear(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAlarmFieldYearMask)|(uint32(value)<<RegisterAlarmFieldYearShift))
}

// RegisterMaskType MODE2_ALARM Alarm n Mask
type RegisterMaskType uint8

func (r *RegisterMaskType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterMaskType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterMaskType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterMaskType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterMaskType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

type RegisterMaskFieldSelEnumType uint8

const (
	// RegisterMaskFieldSelEnumOff Alarm Disabled
	RegisterMaskFieldSelEnumOff RegisterMaskFieldSelEnumType = 0x0

	// RegisterMaskFieldSelEnumSs Match seconds only
	RegisterMaskFieldSelEnumSs RegisterMaskFieldSelEnumType = 0x1

	// RegisterMaskFieldSelEnumMmss Match seconds and minutes only
	RegisterMaskFieldSelEnumMmss RegisterMaskFieldSelEnumType = 0x2

	// RegisterMaskFieldSelEnumHhmmss Match seconds, minutes, and hours only
	RegisterMaskFieldSelEnumHhmmss RegisterMaskFieldSelEnumType = 0x3

	// RegisterMaskFieldSelEnumDdhhmmss Match seconds, minutes, hours, and days only
	RegisterMaskFieldSelEnumDdhhmmss RegisterMaskFieldSelEnumType = 0x4

	// RegisterMaskFieldSelEnumMmddhhmmss Match seconds, minutes, hours, days, and months only
	RegisterMaskFieldSelEnumMmddhhmmss RegisterMaskFieldSelEnumType = 0x5

	// RegisterMaskFieldSelEnumYymmddhhmmss Match seconds, minutes, hours, days, months, and years
	RegisterMaskFieldSelEnumYymmddhhmmss RegisterMaskFieldSelEnumType = 0x6

	RegisterMaskFieldSelShift = 0
	RegisterMaskFieldSelMask  = 0x7
)

// GetSel Alarm Mask Selection
func (r *RegisterMaskType) GetSel() RegisterMaskFieldSelEnumType {
	return RegisterMaskFieldSelEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterMaskFieldSelMask) >> RegisterMaskFieldSelShift)
}

// SetSel Alarm Mask Selection
func (r *RegisterMaskType) SetSel(value RegisterMaskFieldSelEnumType) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterMaskFieldSelMask)|(uint8(value)<<RegisterMaskFieldSelShift))
}
