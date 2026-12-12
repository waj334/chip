//go:build arm && cortexm && cortexm0 && cortexm0plus && armv6m && thumb && rp2040

package rtc

import (
	"unsafe"
	"volatile"
)

var (
	Rtc = (*_rtc)(unsafe.Pointer(uintptr(0x4005c000)))
)

type _rtc struct {
	Clkdivm1  RegisterClkdivm1Type
	Setup0    RegisterSetup0Type
	Setup1    RegisterSetup1Type
	Ctrl      RegisterCtrlType
	Irqsetup0 RegisterIrqsetup0Type
	Irqsetup1 RegisterIrqsetup1Type
	Rtc1      RegisterRtc1Type
	Rtc0      RegisterRtc0Type
	Intr      RegisterIntrType
	Inte      RegisterInteType
	Intf      RegisterIntfType
	Ints      RegisterIntsType
}

// RegisterClkdivm1Type Divider minus 1 for the 1 second counter. Safe to change the value when RTC is not enabled.
type RegisterClkdivm1Type uint32

func (r *RegisterClkdivm1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClkdivm1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClkdivm1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClkdivm1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClkdivm1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClkdivm1FieldClkdivm1Shift = 0
	RegisterClkdivm1FieldClkdivm1Mask  = 0xffff
)

func (r *RegisterClkdivm1Type) GetClkdivm1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterClkdivm1FieldClkdivm1Mask) >> RegisterClkdivm1FieldClkdivm1Shift)
}

func (r *RegisterClkdivm1Type) SetClkdivm1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkdivm1FieldClkdivm1Mask)|(uint32(value)<<RegisterClkdivm1FieldClkdivm1Shift))
}

// RegisterSetup0Type RTC setup register 0
type RegisterSetup0Type uint32

func (r *RegisterSetup0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSetup0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSetup0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSetup0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSetup0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSetup0FieldDayShift = 0
	RegisterSetup0FieldDayMask  = 0x1f
)

// GetDay Day of the month (1..31)
func (r *RegisterSetup0Type) GetDay() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSetup0FieldDayMask) >> RegisterSetup0FieldDayShift)
}

// SetDay Day of the month (1..31)
func (r *RegisterSetup0Type) SetDay(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSetup0FieldDayMask)|(uint32(value)<<RegisterSetup0FieldDayShift))
}

const (
	RegisterSetup0FieldMonthShift = 8
	RegisterSetup0FieldMonthMask  = 0xf00
)

// GetMonth Month (1..12)
func (r *RegisterSetup0Type) GetMonth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSetup0FieldMonthMask) >> RegisterSetup0FieldMonthShift)
}

// SetMonth Month (1..12)
func (r *RegisterSetup0Type) SetMonth(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSetup0FieldMonthMask)|(uint32(value)<<RegisterSetup0FieldMonthShift))
}

const (
	RegisterSetup0FieldYearShift = 12
	RegisterSetup0FieldYearMask  = 0xfff000
)

// GetYear Year
func (r *RegisterSetup0Type) GetYear() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSetup0FieldYearMask) >> RegisterSetup0FieldYearShift)
}

// SetYear Year
func (r *RegisterSetup0Type) SetYear(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSetup0FieldYearMask)|(uint32(value)<<RegisterSetup0FieldYearShift))
}

// RegisterSetup1Type RTC setup register 1
type RegisterSetup1Type uint32

func (r *RegisterSetup1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSetup1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSetup1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSetup1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSetup1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSetup1FieldSecShift = 0
	RegisterSetup1FieldSecMask  = 0x3f
)

// GetSec Seconds
func (r *RegisterSetup1Type) GetSec() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSetup1FieldSecMask) >> RegisterSetup1FieldSecShift)
}

// SetSec Seconds
func (r *RegisterSetup1Type) SetSec(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSetup1FieldSecMask)|(uint32(value)<<RegisterSetup1FieldSecShift))
}

const (
	RegisterSetup1FieldMinShift = 8
	RegisterSetup1FieldMinMask  = 0x3f00
)

// GetMin Minutes
func (r *RegisterSetup1Type) GetMin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSetup1FieldMinMask) >> RegisterSetup1FieldMinShift)
}

// SetMin Minutes
func (r *RegisterSetup1Type) SetMin(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSetup1FieldMinMask)|(uint32(value)<<RegisterSetup1FieldMinShift))
}

const (
	RegisterSetup1FieldHourShift = 16
	RegisterSetup1FieldHourMask  = 0x1f0000
)

// GetHour Hours
func (r *RegisterSetup1Type) GetHour() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSetup1FieldHourMask) >> RegisterSetup1FieldHourShift)
}

// SetHour Hours
func (r *RegisterSetup1Type) SetHour(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSetup1FieldHourMask)|(uint32(value)<<RegisterSetup1FieldHourShift))
}

const (
	RegisterSetup1FieldDotwShift = 24
	RegisterSetup1FieldDotwMask  = 0x7000000
)

// GetDotw Day of the week: 1-Monday...0-Sunday ISO 8601 mod 7
func (r *RegisterSetup1Type) GetDotw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSetup1FieldDotwMask) >> RegisterSetup1FieldDotwShift)
}

// SetDotw Day of the week: 1-Monday...0-Sunday ISO 8601 mod 7
func (r *RegisterSetup1Type) SetDotw(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSetup1FieldDotwMask)|(uint32(value)<<RegisterSetup1FieldDotwShift))
}

// RegisterCtrlType RTC Control and status
type RegisterCtrlType uint32

func (r *RegisterCtrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCtrlType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x101)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCtrlType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x101)&^mask)
}

func (r *RegisterCtrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtrlFieldRtcenableShift = 0
	RegisterCtrlFieldRtcenableMask  = 0x1
)

// GetRtcenable Enable RTC
func (r *RegisterCtrlType) GetRtcenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldRtcenableMask) != 0
}

// SetRtcenable Enable RTC
func (r *RegisterCtrlType) SetRtcenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x100)|RegisterCtrlFieldRtcenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x100)&^RegisterCtrlFieldRtcenableMask)
	}
}

const (
	RegisterCtrlFieldRtcactiveShift = 1
	RegisterCtrlFieldRtcactiveMask  = 0x2
)

// GetRtcactive RTC enabled (running)
func (r *RegisterCtrlType) GetRtcactive() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldRtcactiveMask) != 0
}

const (
	RegisterCtrlFieldLoadShift = 4
	RegisterCtrlFieldLoadMask  = 0x10
)

// GetLoad Load RTC
func (r *RegisterCtrlType) GetLoad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldLoadMask) != 0
}

// SetLoad Load RTC
//
// SetLoad sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrlType) SetLoad() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x101)|RegisterCtrlFieldLoadMask)
}

const (
	RegisterCtrlFieldForcenotleapyearShift = 8
	RegisterCtrlFieldForcenotleapyearMask  = 0x100
)

// GetForcenotleapyear If set, leapyear is forced off. Useful for years divisible by 100 but not by 400
func (r *RegisterCtrlType) GetForcenotleapyear() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldForcenotleapyearMask) != 0
}

// SetForcenotleapyear If set, leapyear is forced off. Useful for years divisible by 100 but not by 400
func (r *RegisterCtrlType) SetForcenotleapyear(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1)|RegisterCtrlFieldForcenotleapyearMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1)&^RegisterCtrlFieldForcenotleapyearMask)
	}
}

// RegisterIrqsetup0Type Interrupt setup register 0
type RegisterIrqsetup0Type uint32

func (r *RegisterIrqsetup0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIrqsetup0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIrqsetup0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIrqsetup0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIrqsetup0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIrqsetup0FieldDayShift = 0
	RegisterIrqsetup0FieldDayMask  = 0x1f
)

// GetDay Day of the month (1..31)
func (r *RegisterIrqsetup0Type) GetDay() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIrqsetup0FieldDayMask) >> RegisterIrqsetup0FieldDayShift)
}

// SetDay Day of the month (1..31)
func (r *RegisterIrqsetup0Type) SetDay(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIrqsetup0FieldDayMask)|(uint32(value)<<RegisterIrqsetup0FieldDayShift))
}

const (
	RegisterIrqsetup0FieldMonthShift = 8
	RegisterIrqsetup0FieldMonthMask  = 0xf00
)

// GetMonth Month (1..12)
func (r *RegisterIrqsetup0Type) GetMonth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIrqsetup0FieldMonthMask) >> RegisterIrqsetup0FieldMonthShift)
}

// SetMonth Month (1..12)
func (r *RegisterIrqsetup0Type) SetMonth(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIrqsetup0FieldMonthMask)|(uint32(value)<<RegisterIrqsetup0FieldMonthShift))
}

const (
	RegisterIrqsetup0FieldYearShift = 12
	RegisterIrqsetup0FieldYearMask  = 0xfff000
)

// GetYear Year
func (r *RegisterIrqsetup0Type) GetYear() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIrqsetup0FieldYearMask) >> RegisterIrqsetup0FieldYearShift)
}

// SetYear Year
func (r *RegisterIrqsetup0Type) SetYear(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIrqsetup0FieldYearMask)|(uint32(value)<<RegisterIrqsetup0FieldYearShift))
}

const (
	RegisterIrqsetup0FieldDayenaShift = 24
	RegisterIrqsetup0FieldDayenaMask  = 0x1000000
)

// GetDayena Enable day matching
func (r *RegisterIrqsetup0Type) GetDayena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrqsetup0FieldDayenaMask) != 0
}

// SetDayena Enable day matching
func (r *RegisterIrqsetup0Type) SetDayena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrqsetup0FieldDayenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrqsetup0FieldDayenaMask)
	}
}

const (
	RegisterIrqsetup0FieldMonthenaShift = 25
	RegisterIrqsetup0FieldMonthenaMask  = 0x2000000
)

// GetMonthena Enable month matching
func (r *RegisterIrqsetup0Type) GetMonthena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrqsetup0FieldMonthenaMask) != 0
}

// SetMonthena Enable month matching
func (r *RegisterIrqsetup0Type) SetMonthena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrqsetup0FieldMonthenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrqsetup0FieldMonthenaMask)
	}
}

const (
	RegisterIrqsetup0FieldYearenaShift = 26
	RegisterIrqsetup0FieldYearenaMask  = 0x4000000
)

// GetYearena Enable year matching
func (r *RegisterIrqsetup0Type) GetYearena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrqsetup0FieldYearenaMask) != 0
}

// SetYearena Enable year matching
func (r *RegisterIrqsetup0Type) SetYearena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrqsetup0FieldYearenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrqsetup0FieldYearenaMask)
	}
}

const (
	RegisterIrqsetup0FieldMatchenaShift = 28
	RegisterIrqsetup0FieldMatchenaMask  = 0x10000000
)

// GetMatchena Global match enable. Don't change any other value while this one is enabled
func (r *RegisterIrqsetup0Type) GetMatchena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrqsetup0FieldMatchenaMask) != 0
}

// SetMatchena Global match enable. Don't change any other value while this one is enabled
func (r *RegisterIrqsetup0Type) SetMatchena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrqsetup0FieldMatchenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrqsetup0FieldMatchenaMask)
	}
}

const (
	RegisterIrqsetup0FieldMatchactiveShift = 29
	RegisterIrqsetup0FieldMatchactiveMask  = 0x20000000
)

func (r *RegisterIrqsetup0Type) GetMatchactive() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrqsetup0FieldMatchactiveMask) != 0
}

// RegisterIrqsetup1Type Interrupt setup register 1
type RegisterIrqsetup1Type uint32

func (r *RegisterIrqsetup1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIrqsetup1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIrqsetup1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIrqsetup1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIrqsetup1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIrqsetup1FieldSecShift = 0
	RegisterIrqsetup1FieldSecMask  = 0x3f
)

// GetSec Seconds
func (r *RegisterIrqsetup1Type) GetSec() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIrqsetup1FieldSecMask) >> RegisterIrqsetup1FieldSecShift)
}

// SetSec Seconds
func (r *RegisterIrqsetup1Type) SetSec(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIrqsetup1FieldSecMask)|(uint32(value)<<RegisterIrqsetup1FieldSecShift))
}

const (
	RegisterIrqsetup1FieldMinShift = 8
	RegisterIrqsetup1FieldMinMask  = 0x3f00
)

// GetMin Minutes
func (r *RegisterIrqsetup1Type) GetMin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIrqsetup1FieldMinMask) >> RegisterIrqsetup1FieldMinShift)
}

// SetMin Minutes
func (r *RegisterIrqsetup1Type) SetMin(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIrqsetup1FieldMinMask)|(uint32(value)<<RegisterIrqsetup1FieldMinShift))
}

const (
	RegisterIrqsetup1FieldHourShift = 16
	RegisterIrqsetup1FieldHourMask  = 0x1f0000
)

// GetHour Hours
func (r *RegisterIrqsetup1Type) GetHour() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIrqsetup1FieldHourMask) >> RegisterIrqsetup1FieldHourShift)
}

// SetHour Hours
func (r *RegisterIrqsetup1Type) SetHour(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIrqsetup1FieldHourMask)|(uint32(value)<<RegisterIrqsetup1FieldHourShift))
}

const (
	RegisterIrqsetup1FieldDotwShift = 24
	RegisterIrqsetup1FieldDotwMask  = 0x7000000
)

// GetDotw Day of the week
func (r *RegisterIrqsetup1Type) GetDotw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIrqsetup1FieldDotwMask) >> RegisterIrqsetup1FieldDotwShift)
}

// SetDotw Day of the week
func (r *RegisterIrqsetup1Type) SetDotw(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIrqsetup1FieldDotwMask)|(uint32(value)<<RegisterIrqsetup1FieldDotwShift))
}

const (
	RegisterIrqsetup1FieldSecenaShift = 28
	RegisterIrqsetup1FieldSecenaMask  = 0x10000000
)

// GetSecena Enable second matching
func (r *RegisterIrqsetup1Type) GetSecena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrqsetup1FieldSecenaMask) != 0
}

// SetSecena Enable second matching
func (r *RegisterIrqsetup1Type) SetSecena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrqsetup1FieldSecenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrqsetup1FieldSecenaMask)
	}
}

const (
	RegisterIrqsetup1FieldMinenaShift = 29
	RegisterIrqsetup1FieldMinenaMask  = 0x20000000
)

// GetMinena Enable minute matching
func (r *RegisterIrqsetup1Type) GetMinena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrqsetup1FieldMinenaMask) != 0
}

// SetMinena Enable minute matching
func (r *RegisterIrqsetup1Type) SetMinena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrqsetup1FieldMinenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrqsetup1FieldMinenaMask)
	}
}

const (
	RegisterIrqsetup1FieldHourenaShift = 30
	RegisterIrqsetup1FieldHourenaMask  = 0x40000000
)

// GetHourena Enable hour matching
func (r *RegisterIrqsetup1Type) GetHourena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrqsetup1FieldHourenaMask) != 0
}

// SetHourena Enable hour matching
func (r *RegisterIrqsetup1Type) SetHourena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrqsetup1FieldHourenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrqsetup1FieldHourenaMask)
	}
}

const (
	RegisterIrqsetup1FieldDotwenaShift = 31
	RegisterIrqsetup1FieldDotwenaMask  = 0x80000000
)

// GetDotwena Enable day of the week matching
func (r *RegisterIrqsetup1Type) GetDotwena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrqsetup1FieldDotwenaMask) != 0
}

// SetDotwena Enable day of the week matching
func (r *RegisterIrqsetup1Type) SetDotwena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrqsetup1FieldDotwenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrqsetup1FieldDotwenaMask)
	}
}

// RegisterRtc1Type RTC register 1.
type RegisterRtc1Type uint32

func (r *RegisterRtc1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRtc1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRtc1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRtc1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRtc1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRtc1FieldDayShift = 0
	RegisterRtc1FieldDayMask  = 0x1f
)

// GetDay Day of the month (1..31)
func (r *RegisterRtc1Type) GetDay() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRtc1FieldDayMask) >> RegisterRtc1FieldDayShift)
}

const (
	RegisterRtc1FieldMonthShift = 8
	RegisterRtc1FieldMonthMask  = 0xf00
)

// GetMonth Month (1..12)
func (r *RegisterRtc1Type) GetMonth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRtc1FieldMonthMask) >> RegisterRtc1FieldMonthShift)
}

const (
	RegisterRtc1FieldYearShift = 12
	RegisterRtc1FieldYearMask  = 0xfff000
)

// GetYear Year
func (r *RegisterRtc1Type) GetYear() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRtc1FieldYearMask) >> RegisterRtc1FieldYearShift)
}

// RegisterRtc0Type RTC register 0 Read this before RTC 1!
type RegisterRtc0Type uint32

func (r *RegisterRtc0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRtc0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRtc0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRtc0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRtc0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRtc0FieldSecShift = 0
	RegisterRtc0FieldSecMask  = 0x3f
)

// GetSec Seconds
//
// Reading the register clears Sec, Min, Hour, Dotw.
func (r *RegisterRtc0Type) GetSec() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRtc0FieldSecMask) >> RegisterRtc0FieldSecShift)
}

const (
	RegisterRtc0FieldMinShift = 8
	RegisterRtc0FieldMinMask  = 0x3f00
)

// GetMin Minutes
//
// Reading the register clears Sec, Min, Hour, Dotw.
func (r *RegisterRtc0Type) GetMin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRtc0FieldMinMask) >> RegisterRtc0FieldMinShift)
}

const (
	RegisterRtc0FieldHourShift = 16
	RegisterRtc0FieldHourMask  = 0x1f0000
)

// GetHour Hours
//
// Reading the register clears Sec, Min, Hour, Dotw.
func (r *RegisterRtc0Type) GetHour() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRtc0FieldHourMask) >> RegisterRtc0FieldHourShift)
}

const (
	RegisterRtc0FieldDotwShift = 24
	RegisterRtc0FieldDotwMask  = 0x7000000
)

// GetDotw Day of the week
//
// Reading the register clears Sec, Min, Hour, Dotw.
func (r *RegisterRtc0Type) GetDotw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRtc0FieldDotwMask) >> RegisterRtc0FieldDotwShift)
}

// RegisterIntrType Raw Interrupts
type RegisterIntrType uint32

func (r *RegisterIntrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntrFieldRtcShift = 0
	RegisterIntrFieldRtcMask  = 0x1
)

func (r *RegisterIntrType) GetRtc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldRtcMask) != 0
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
	RegisterInteFieldRtcShift = 0
	RegisterInteFieldRtcMask  = 0x1
)

func (r *RegisterInteType) GetRtc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInteFieldRtcMask) != 0
}

func (r *RegisterInteType) SetRtc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInteFieldRtcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInteFieldRtcMask)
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
	RegisterIntfFieldRtcShift = 0
	RegisterIntfFieldRtcMask  = 0x1
)

func (r *RegisterIntfType) GetRtc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntfFieldRtcMask) != 0
}

func (r *RegisterIntfType) SetRtc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntfFieldRtcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntfFieldRtcMask)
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
	RegisterIntsFieldRtcShift = 0
	RegisterIntsFieldRtcMask  = 0x1
)

func (r *RegisterIntsType) GetRtc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsFieldRtcMask) != 0
}
