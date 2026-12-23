//go:build xtensa && lx6 && atomics && (esp32 || esp32qemu)

package timg0

import (
	"unsafe"
	"volatile"
)

var (
	Timg0 = (*_timg0)(unsafe.Pointer(uintptr(0x3ff5f000)))
	Timg1 = (*_timg0)(unsafe.Pointer(uintptr(0x3ff60000)))

	Instances = [2]*_timg0{
		Timg0,
		Timg1,
	}
)

type _timg0 struct {
	T0config     RegisterT0configType
	T0lo         RegisterT0loType
	T0hi         RegisterT0hiType
	T0update     RegisterT0updateType
	T0alarmlo    RegisterT0alarmloType
	T0alarmhi    RegisterT0alarmhiType
	T0loadlo     RegisterT0loadloType
	T0loadhi     RegisterT0loadhiType
	T0load       RegisterT0loadType
	T1config     RegisterT1configType
	T1lo         RegisterT1loType
	T1hi         RegisterT1hiType
	T1update     RegisterT1updateType
	T1alarmlo    RegisterT1alarmloType
	T1alarmhi    RegisterT1alarmhiType
	T1loadlo     RegisterT1loadloType
	T1loadhi     RegisterT1loadhiType
	T1load       RegisterT1loadType
	Wdtconfig0   RegisterWdtconfig0Type
	Wdtconfig1   RegisterWdtconfig1Type
	Wdtconfig2   RegisterWdtconfig2Type
	Wdtconfig3   RegisterWdtconfig3Type
	Wdtconfig4   RegisterWdtconfig4Type
	Wdtconfig5   RegisterWdtconfig5Type
	Wdtfeed      RegisterWdtfeedType
	Wdtwprotect  RegisterWdtwprotectType
	Rtccalicfg   RegisterRtccalicfgType
	Rtccalicfg1  RegisterRtccalicfg1Type
	Lactconfig   RegisterLactconfigType
	Lactrtc      RegisterLactrtcType
	Lactlo       RegisterLactloType
	Lacthi       RegisterLacthiType
	Lactupdate   RegisterLactupdateType
	Lactalarmlo  RegisterLactalarmloType
	Lactalarmhi  RegisterLactalarmhiType
	Lactloadlo   RegisterLactloadloType
	Lactloadhi   RegisterLactloadhiType
	Lactload     RegisterLactloadType
	Intenatimers RegisterIntenatimersType
	Intrawtimers RegisterIntrawtimersType
	Intsttimers  RegisterIntsttimersType
	Intclrtimers RegisterIntclrtimersType
	_            [80]byte
	Ntimersdate  RegisterNtimersdateType
	Timgclk      RegisterTimgclkType
}

type RegisterT0configType uint32

func (r *RegisterT0configType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterT0configType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterT0configType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterT0configType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterT0configType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterT0configFieldAlarmenShift = 10
	RegisterT0configFieldAlarmenMask  = 0x400
)

// GetAlarmen When set alarm is enabled
func (r *RegisterT0configType) GetAlarmen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterT0configFieldAlarmenMask) != 0
}

// SetAlarmen When set alarm is enabled
func (r *RegisterT0configType) SetAlarmen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterT0configFieldAlarmenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterT0configFieldAlarmenMask)
	}
}

const (
	RegisterT0configFieldLevelintenShift = 11
	RegisterT0configFieldLevelintenMask  = 0x800
)

// GetLevelinten When set level type interrupt will be generated during alarm
func (r *RegisterT0configType) GetLevelinten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterT0configFieldLevelintenMask) != 0
}

// SetLevelinten When set level type interrupt will be generated during alarm
func (r *RegisterT0configType) SetLevelinten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterT0configFieldLevelintenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterT0configFieldLevelintenMask)
	}
}

const (
	RegisterT0configFieldEdgeintenShift = 12
	RegisterT0configFieldEdgeintenMask  = 0x1000
)

// GetEdgeinten When set edge type interrupt will be generated during alarm
func (r *RegisterT0configType) GetEdgeinten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterT0configFieldEdgeintenMask) != 0
}

// SetEdgeinten When set edge type interrupt will be generated during alarm
func (r *RegisterT0configType) SetEdgeinten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterT0configFieldEdgeintenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterT0configFieldEdgeintenMask)
	}
}

const (
	RegisterT0configFieldDividerShift = 13
	RegisterT0configFieldDividerMask  = 0x1fffe000
)

// GetDivider Timer 0 clock (T0_clk) prescale value.
func (r *RegisterT0configType) GetDivider() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterT0configFieldDividerMask) >> RegisterT0configFieldDividerShift)
}

// SetDivider Timer 0 clock (T0_clk) prescale value.
func (r *RegisterT0configType) SetDivider(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterT0configFieldDividerMask)|(uint32(value)<<RegisterT0configFieldDividerShift))
}

const (
	RegisterT0configFieldAutoreloadShift = 29
	RegisterT0configFieldAutoreloadMask  = 0x20000000
)

// GetAutoreload When set timer 0 auto-reload at alarming is enabled
func (r *RegisterT0configType) GetAutoreload() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterT0configFieldAutoreloadMask) != 0
}

// SetAutoreload When set timer 0 auto-reload at alarming is enabled
func (r *RegisterT0configType) SetAutoreload(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterT0configFieldAutoreloadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterT0configFieldAutoreloadMask)
	}
}

const (
	RegisterT0configFieldIncreaseShift = 30
	RegisterT0configFieldIncreaseMask  = 0x40000000
)

// GetIncrease When set timer 0 time-base counter increment. When cleared timer 0 time-base counter decrement.
func (r *RegisterT0configType) GetIncrease() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterT0configFieldIncreaseMask) != 0
}

// SetIncrease When set timer 0 time-base counter increment. When cleared timer 0 time-base counter decrement.
func (r *RegisterT0configType) SetIncrease(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterT0configFieldIncreaseMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterT0configFieldIncreaseMask)
	}
}

const (
	RegisterT0configFieldEnShift = 31
	RegisterT0configFieldEnMask  = 0x80000000
)

// GetEn When set timer 0 time-base counter is enabled
func (r *RegisterT0configType) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterT0configFieldEnMask) != 0
}

// SetEn When set timer 0 time-base counter is enabled
func (r *RegisterT0configType) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterT0configFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterT0configFieldEnMask)
	}
}

type RegisterT0loType uint32

func (r *RegisterT0loType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterT0loType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterT0loType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterT0loType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterT0loType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterT0loFieldLoShift = 0
	RegisterT0loFieldLoMask  = 0xffffffff
)

// GetLo Register to store timer 0 time-base counter current value lower 32 bits.
func (r *RegisterT0loType) GetLo() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterT0loFieldLoMask) >> RegisterT0loFieldLoShift)
}

type RegisterT0hiType uint32

func (r *RegisterT0hiType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterT0hiType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterT0hiType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterT0hiType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterT0hiType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterT0hiFieldHiShift = 0
	RegisterT0hiFieldHiMask  = 0xffffffff
)

// GetHi Register to store timer 0 time-base counter current value higher 32 bits.
func (r *RegisterT0hiType) GetHi() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterT0hiFieldHiMask) >> RegisterT0hiFieldHiShift)
}

type RegisterT0updateType uint32

func (r *RegisterT0updateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterT0updateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterT0updateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterT0updateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterT0updateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterT0updateFieldUpdateShift = 0
	RegisterT0updateFieldUpdateMask  = 0xffffffff
)

// SetUpdate Write any value will trigger a timer 0 time-base counter value update (timer 0 current value will be stored in registers above)
func (r *RegisterT0updateType) SetUpdate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterT0updateFieldUpdateMask)|(uint32(value)<<RegisterT0updateFieldUpdateShift))
}

type RegisterT0alarmloType uint32

func (r *RegisterT0alarmloType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterT0alarmloType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterT0alarmloType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterT0alarmloType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterT0alarmloType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterT0alarmloFieldAlarmloShift = 0
	RegisterT0alarmloFieldAlarmloMask  = 0xffffffff
)

// GetAlarmlo Timer 0 time-base counter value lower 32 bits that will trigger the alarm
func (r *RegisterT0alarmloType) GetAlarmlo() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterT0alarmloFieldAlarmloMask) >> RegisterT0alarmloFieldAlarmloShift)
}

// SetAlarmlo Timer 0 time-base counter value lower 32 bits that will trigger the alarm
func (r *RegisterT0alarmloType) SetAlarmlo(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterT0alarmloFieldAlarmloMask)|(uint32(value)<<RegisterT0alarmloFieldAlarmloShift))
}

type RegisterT0alarmhiType uint32

func (r *RegisterT0alarmhiType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterT0alarmhiType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterT0alarmhiType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterT0alarmhiType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterT0alarmhiType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterT0alarmhiFieldAlarmhiShift = 0
	RegisterT0alarmhiFieldAlarmhiMask  = 0xffffffff
)

// GetAlarmhi Timer 0 time-base counter value higher 32 bits that will trigger the alarm
func (r *RegisterT0alarmhiType) GetAlarmhi() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterT0alarmhiFieldAlarmhiMask) >> RegisterT0alarmhiFieldAlarmhiShift)
}

// SetAlarmhi Timer 0 time-base counter value higher 32 bits that will trigger the alarm
func (r *RegisterT0alarmhiType) SetAlarmhi(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterT0alarmhiFieldAlarmhiMask)|(uint32(value)<<RegisterT0alarmhiFieldAlarmhiShift))
}

type RegisterT0loadloType uint32

func (r *RegisterT0loadloType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterT0loadloType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterT0loadloType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterT0loadloType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterT0loadloType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterT0loadloFieldLoadloShift = 0
	RegisterT0loadloFieldLoadloMask  = 0xffffffff
)

// GetLoadlo Lower 32 bits of the value that will load into timer 0 time-base counter
func (r *RegisterT0loadloType) GetLoadlo() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterT0loadloFieldLoadloMask) >> RegisterT0loadloFieldLoadloShift)
}

// SetLoadlo Lower 32 bits of the value that will load into timer 0 time-base counter
func (r *RegisterT0loadloType) SetLoadlo(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterT0loadloFieldLoadloMask)|(uint32(value)<<RegisterT0loadloFieldLoadloShift))
}

type RegisterT0loadhiType uint32

func (r *RegisterT0loadhiType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterT0loadhiType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterT0loadhiType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterT0loadhiType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterT0loadhiType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterT0loadhiFieldLoadhiShift = 0
	RegisterT0loadhiFieldLoadhiMask  = 0xffffffff
)

// GetLoadhi higher 32 bits of the value that will load into timer 0 time-base counter
func (r *RegisterT0loadhiType) GetLoadhi() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterT0loadhiFieldLoadhiMask) >> RegisterT0loadhiFieldLoadhiShift)
}

// SetLoadhi higher 32 bits of the value that will load into timer 0 time-base counter
func (r *RegisterT0loadhiType) SetLoadhi(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterT0loadhiFieldLoadhiMask)|(uint32(value)<<RegisterT0loadhiFieldLoadhiShift))
}

type RegisterT0loadType uint32

func (r *RegisterT0loadType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterT0loadType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterT0loadType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterT0loadType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterT0loadType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterT0loadFieldLoadShift = 0
	RegisterT0loadFieldLoadMask  = 0xffffffff
)

// SetLoad Write any value will trigger timer 0 time-base counter reload
func (r *RegisterT0loadType) SetLoad(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterT0loadFieldLoadMask)|(uint32(value)<<RegisterT0loadFieldLoadShift))
}

type RegisterT1configType uint32

func (r *RegisterT1configType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterT1configType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterT1configType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterT1configType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterT1configType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterT1configFieldAlarmenShift = 10
	RegisterT1configFieldAlarmenMask  = 0x400
)

// GetAlarmen When set alarm is enabled
func (r *RegisterT1configType) GetAlarmen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterT1configFieldAlarmenMask) != 0
}

// SetAlarmen When set alarm is enabled
func (r *RegisterT1configType) SetAlarmen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterT1configFieldAlarmenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterT1configFieldAlarmenMask)
	}
}

const (
	RegisterT1configFieldLevelintenShift = 11
	RegisterT1configFieldLevelintenMask  = 0x800
)

// GetLevelinten When set level type interrupt will be generated during alarm
func (r *RegisterT1configType) GetLevelinten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterT1configFieldLevelintenMask) != 0
}

// SetLevelinten When set level type interrupt will be generated during alarm
func (r *RegisterT1configType) SetLevelinten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterT1configFieldLevelintenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterT1configFieldLevelintenMask)
	}
}

const (
	RegisterT1configFieldEdgeintenShift = 12
	RegisterT1configFieldEdgeintenMask  = 0x1000
)

// GetEdgeinten When set edge type interrupt will be generated during alarm
func (r *RegisterT1configType) GetEdgeinten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterT1configFieldEdgeintenMask) != 0
}

// SetEdgeinten When set edge type interrupt will be generated during alarm
func (r *RegisterT1configType) SetEdgeinten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterT1configFieldEdgeintenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterT1configFieldEdgeintenMask)
	}
}

const (
	RegisterT1configFieldDividerShift = 13
	RegisterT1configFieldDividerMask  = 0x1fffe000
)

// GetDivider Timer 1 clock (T1_clk) prescale value.
func (r *RegisterT1configType) GetDivider() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterT1configFieldDividerMask) >> RegisterT1configFieldDividerShift)
}

// SetDivider Timer 1 clock (T1_clk) prescale value.
func (r *RegisterT1configType) SetDivider(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterT1configFieldDividerMask)|(uint32(value)<<RegisterT1configFieldDividerShift))
}

const (
	RegisterT1configFieldAutoreloadShift = 29
	RegisterT1configFieldAutoreloadMask  = 0x20000000
)

// GetAutoreload When set timer 1 auto-reload at alarming is enabled
func (r *RegisterT1configType) GetAutoreload() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterT1configFieldAutoreloadMask) != 0
}

// SetAutoreload When set timer 1 auto-reload at alarming is enabled
func (r *RegisterT1configType) SetAutoreload(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterT1configFieldAutoreloadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterT1configFieldAutoreloadMask)
	}
}

const (
	RegisterT1configFieldIncreaseShift = 30
	RegisterT1configFieldIncreaseMask  = 0x40000000
)

// GetIncrease When set timer 1 time-base counter increment. When cleared timer 1 time-base counter decrement.
func (r *RegisterT1configType) GetIncrease() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterT1configFieldIncreaseMask) != 0
}

// SetIncrease When set timer 1 time-base counter increment. When cleared timer 1 time-base counter decrement.
func (r *RegisterT1configType) SetIncrease(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterT1configFieldIncreaseMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterT1configFieldIncreaseMask)
	}
}

const (
	RegisterT1configFieldEnShift = 31
	RegisterT1configFieldEnMask  = 0x80000000
)

// GetEn When set timer 1 time-base counter is enabled
func (r *RegisterT1configType) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterT1configFieldEnMask) != 0
}

// SetEn When set timer 1 time-base counter is enabled
func (r *RegisterT1configType) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterT1configFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterT1configFieldEnMask)
	}
}

type RegisterT1loType uint32

func (r *RegisterT1loType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterT1loType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterT1loType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterT1loType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterT1loType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterT1loFieldLoShift = 0
	RegisterT1loFieldLoMask  = 0xffffffff
)

// GetLo Register to store timer 1 time-base counter current value lower 32 bits.
func (r *RegisterT1loType) GetLo() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterT1loFieldLoMask) >> RegisterT1loFieldLoShift)
}

type RegisterT1hiType uint32

func (r *RegisterT1hiType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterT1hiType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterT1hiType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterT1hiType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterT1hiType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterT1hiFieldHiShift = 0
	RegisterT1hiFieldHiMask  = 0xffffffff
)

// GetHi Register to store timer 1 time-base counter current value higher 32 bits.
func (r *RegisterT1hiType) GetHi() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterT1hiFieldHiMask) >> RegisterT1hiFieldHiShift)
}

type RegisterT1updateType uint32

func (r *RegisterT1updateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterT1updateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterT1updateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterT1updateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterT1updateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterT1updateFieldUpdateShift = 0
	RegisterT1updateFieldUpdateMask  = 0xffffffff
)

// SetUpdate Write any value will trigger a timer 1 time-base counter value update (timer 1 current value will be stored in registers above)
func (r *RegisterT1updateType) SetUpdate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterT1updateFieldUpdateMask)|(uint32(value)<<RegisterT1updateFieldUpdateShift))
}

type RegisterT1alarmloType uint32

func (r *RegisterT1alarmloType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterT1alarmloType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterT1alarmloType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterT1alarmloType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterT1alarmloType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterT1alarmloFieldAlarmloShift = 0
	RegisterT1alarmloFieldAlarmloMask  = 0xffffffff
)

// GetAlarmlo Timer 1 time-base counter value lower 32 bits that will trigger the alarm
func (r *RegisterT1alarmloType) GetAlarmlo() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterT1alarmloFieldAlarmloMask) >> RegisterT1alarmloFieldAlarmloShift)
}

// SetAlarmlo Timer 1 time-base counter value lower 32 bits that will trigger the alarm
func (r *RegisterT1alarmloType) SetAlarmlo(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterT1alarmloFieldAlarmloMask)|(uint32(value)<<RegisterT1alarmloFieldAlarmloShift))
}

type RegisterT1alarmhiType uint32

func (r *RegisterT1alarmhiType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterT1alarmhiType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterT1alarmhiType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterT1alarmhiType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterT1alarmhiType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterT1alarmhiFieldAlarmhiShift = 0
	RegisterT1alarmhiFieldAlarmhiMask  = 0xffffffff
)

// GetAlarmhi Timer 1 time-base counter value higher 32 bits that will trigger the alarm
func (r *RegisterT1alarmhiType) GetAlarmhi() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterT1alarmhiFieldAlarmhiMask) >> RegisterT1alarmhiFieldAlarmhiShift)
}

// SetAlarmhi Timer 1 time-base counter value higher 32 bits that will trigger the alarm
func (r *RegisterT1alarmhiType) SetAlarmhi(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterT1alarmhiFieldAlarmhiMask)|(uint32(value)<<RegisterT1alarmhiFieldAlarmhiShift))
}

type RegisterT1loadloType uint32

func (r *RegisterT1loadloType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterT1loadloType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterT1loadloType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterT1loadloType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterT1loadloType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterT1loadloFieldLoadloShift = 0
	RegisterT1loadloFieldLoadloMask  = 0xffffffff
)

// GetLoadlo Lower 32 bits of the value that will load into timer 1 time-base counter
func (r *RegisterT1loadloType) GetLoadlo() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterT1loadloFieldLoadloMask) >> RegisterT1loadloFieldLoadloShift)
}

// SetLoadlo Lower 32 bits of the value that will load into timer 1 time-base counter
func (r *RegisterT1loadloType) SetLoadlo(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterT1loadloFieldLoadloMask)|(uint32(value)<<RegisterT1loadloFieldLoadloShift))
}

type RegisterT1loadhiType uint32

func (r *RegisterT1loadhiType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterT1loadhiType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterT1loadhiType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterT1loadhiType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterT1loadhiType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterT1loadhiFieldLoadhiShift = 0
	RegisterT1loadhiFieldLoadhiMask  = 0xffffffff
)

// GetLoadhi higher 32 bits of the value that will load into timer 1 time-base counter
func (r *RegisterT1loadhiType) GetLoadhi() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterT1loadhiFieldLoadhiMask) >> RegisterT1loadhiFieldLoadhiShift)
}

// SetLoadhi higher 32 bits of the value that will load into timer 1 time-base counter
func (r *RegisterT1loadhiType) SetLoadhi(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterT1loadhiFieldLoadhiMask)|(uint32(value)<<RegisterT1loadhiFieldLoadhiShift))
}

type RegisterT1loadType uint32

func (r *RegisterT1loadType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterT1loadType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterT1loadType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterT1loadType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterT1loadType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterT1loadFieldLoadShift = 0
	RegisterT1loadFieldLoadMask  = 0xffffffff
)

// SetLoad Write any value will trigger timer 1 time-base counter reload
func (r *RegisterT1loadType) SetLoad(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterT1loadFieldLoadMask)|(uint32(value)<<RegisterT1loadFieldLoadShift))
}

type RegisterWdtconfig0Type uint32

func (r *RegisterWdtconfig0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWdtconfig0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWdtconfig0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWdtconfig0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWdtconfig0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWdtconfig0FieldWdtflashbootmodenShift = 14
	RegisterWdtconfig0FieldWdtflashbootmodenMask  = 0x4000
)

// GetWdtflashbootmoden When set flash boot protection is enabled
func (r *RegisterWdtconfig0Type) GetWdtflashbootmoden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtflashbootmodenMask) != 0
}

// SetWdtflashbootmoden When set flash boot protection is enabled
func (r *RegisterWdtconfig0Type) SetWdtflashbootmoden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdtconfig0FieldWdtflashbootmodenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtflashbootmodenMask)
	}
}

type RegisterWdtconfig0FieldWdt_sys_reset_lengthEnumType uint8

const (
	// RegisterWdtconfig0FieldWdtsysresetlengthEnumNs100 100ns
	RegisterWdtconfig0FieldWdtsysresetlengthEnumNs100 RegisterWdtconfig0FieldWdt_sys_reset_lengthEnumType = 0x0

	// RegisterWdtconfig0FieldWdtsysresetlengthEnumNs200 200ns
	RegisterWdtconfig0FieldWdtsysresetlengthEnumNs200 RegisterWdtconfig0FieldWdt_sys_reset_lengthEnumType = 0x1

	// RegisterWdtconfig0FieldWdtsysresetlengthEnumNs300 300ns
	RegisterWdtconfig0FieldWdtsysresetlengthEnumNs300 RegisterWdtconfig0FieldWdt_sys_reset_lengthEnumType = 0x2

	// RegisterWdtconfig0FieldWdtsysresetlengthEnumNs400 400ns
	RegisterWdtconfig0FieldWdtsysresetlengthEnumNs400 RegisterWdtconfig0FieldWdt_sys_reset_lengthEnumType = 0x3

	// RegisterWdtconfig0FieldWdtsysresetlengthEnumNs500 500ns
	RegisterWdtconfig0FieldWdtsysresetlengthEnumNs500 RegisterWdtconfig0FieldWdt_sys_reset_lengthEnumType = 0x4

	// RegisterWdtconfig0FieldWdtsysresetlengthEnumNs800 800ns
	RegisterWdtconfig0FieldWdtsysresetlengthEnumNs800 RegisterWdtconfig0FieldWdt_sys_reset_lengthEnumType = 0x5

	// RegisterWdtconfig0FieldWdtsysresetlengthEnumNs1600 1.6us
	RegisterWdtconfig0FieldWdtsysresetlengthEnumNs1600 RegisterWdtconfig0FieldWdt_sys_reset_lengthEnumType = 0x6

	// RegisterWdtconfig0FieldWdtsysresetlengthEnumNs3200 3.2us
	RegisterWdtconfig0FieldWdtsysresetlengthEnumNs3200 RegisterWdtconfig0FieldWdt_sys_reset_lengthEnumType = 0x7

	RegisterWdtconfig0FieldWdtsysresetlengthShift = 15
	RegisterWdtconfig0FieldWdtsysresetlengthMask  = 0x38000
)

// GetWdtsysresetlength length of system reset selection. 0: 100ns 1: 200ns 2: 300ns 3: 400ns 4: 500ns 5: 800ns 6: 1.6us 7: 3.2us
func (r *RegisterWdtconfig0Type) GetWdtsysresetlength() RegisterWdtconfig0FieldWdt_sys_reset_lengthEnumType {
	return RegisterWdtconfig0FieldWdt_sys_reset_lengthEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtsysresetlengthMask) >> RegisterWdtconfig0FieldWdtsysresetlengthShift)
}

// SetWdtsysresetlength length of system reset selection. 0: 100ns 1: 200ns 2: 300ns 3: 400ns 4: 500ns 5: 800ns 6: 1.6us 7: 3.2us
func (r *RegisterWdtconfig0Type) SetWdtsysresetlength(value RegisterWdtconfig0FieldWdt_sys_reset_lengthEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtsysresetlengthMask)|(uint32(value)<<RegisterWdtconfig0FieldWdtsysresetlengthShift))
}

type RegisterWdtconfig0FieldWdt_cpu_reset_lengthEnumType uint8

const (
	// RegisterWdtconfig0FieldWdtcpuresetlengthEnumNs100 100ns
	RegisterWdtconfig0FieldWdtcpuresetlengthEnumNs100 RegisterWdtconfig0FieldWdt_cpu_reset_lengthEnumType = 0x0

	// RegisterWdtconfig0FieldWdtcpuresetlengthEnumNs200 200ns
	RegisterWdtconfig0FieldWdtcpuresetlengthEnumNs200 RegisterWdtconfig0FieldWdt_cpu_reset_lengthEnumType = 0x1

	// RegisterWdtconfig0FieldWdtcpuresetlengthEnumNs300 300ns
	RegisterWdtconfig0FieldWdtcpuresetlengthEnumNs300 RegisterWdtconfig0FieldWdt_cpu_reset_lengthEnumType = 0x2

	// RegisterWdtconfig0FieldWdtcpuresetlengthEnumNs400 400ns
	RegisterWdtconfig0FieldWdtcpuresetlengthEnumNs400 RegisterWdtconfig0FieldWdt_cpu_reset_lengthEnumType = 0x3

	// RegisterWdtconfig0FieldWdtcpuresetlengthEnumNs500 500ns
	RegisterWdtconfig0FieldWdtcpuresetlengthEnumNs500 RegisterWdtconfig0FieldWdt_cpu_reset_lengthEnumType = 0x4

	// RegisterWdtconfig0FieldWdtcpuresetlengthEnumNs800 800ns
	RegisterWdtconfig0FieldWdtcpuresetlengthEnumNs800 RegisterWdtconfig0FieldWdt_cpu_reset_lengthEnumType = 0x5

	// RegisterWdtconfig0FieldWdtcpuresetlengthEnumNs1600 1.6us
	RegisterWdtconfig0FieldWdtcpuresetlengthEnumNs1600 RegisterWdtconfig0FieldWdt_cpu_reset_lengthEnumType = 0x6

	// RegisterWdtconfig0FieldWdtcpuresetlengthEnumNs3200 3.2us
	RegisterWdtconfig0FieldWdtcpuresetlengthEnumNs3200 RegisterWdtconfig0FieldWdt_cpu_reset_lengthEnumType = 0x7

	RegisterWdtconfig0FieldWdtcpuresetlengthShift = 18
	RegisterWdtconfig0FieldWdtcpuresetlengthMask  = 0x1c0000
)

// GetWdtcpuresetlength length of CPU reset selection. 0: 100ns 1: 200ns 2: 300ns 3: 400ns 4: 500ns 5: 800ns 6: 1.6us 7: 3.2us
func (r *RegisterWdtconfig0Type) GetWdtcpuresetlength() RegisterWdtconfig0FieldWdt_cpu_reset_lengthEnumType {
	return RegisterWdtconfig0FieldWdt_cpu_reset_lengthEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtcpuresetlengthMask) >> RegisterWdtconfig0FieldWdtcpuresetlengthShift)
}

// SetWdtcpuresetlength length of CPU reset selection. 0: 100ns 1: 200ns 2: 300ns 3: 400ns 4: 500ns 5: 800ns 6: 1.6us 7: 3.2us
func (r *RegisterWdtconfig0Type) SetWdtcpuresetlength(value RegisterWdtconfig0FieldWdt_cpu_reset_lengthEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtcpuresetlengthMask)|(uint32(value)<<RegisterWdtconfig0FieldWdtcpuresetlengthShift))
}

const (
	RegisterWdtconfig0FieldWdtlevelintenShift = 21
	RegisterWdtconfig0FieldWdtlevelintenMask  = 0x200000
)

// GetWdtlevelinten When set level type interrupt generation is enabled
func (r *RegisterWdtconfig0Type) GetWdtlevelinten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtlevelintenMask) != 0
}

// SetWdtlevelinten When set level type interrupt generation is enabled
func (r *RegisterWdtconfig0Type) SetWdtlevelinten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdtconfig0FieldWdtlevelintenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtlevelintenMask)
	}
}

const (
	RegisterWdtconfig0FieldWdtedgeintenShift = 22
	RegisterWdtconfig0FieldWdtedgeintenMask  = 0x400000
)

// GetWdtedgeinten When set edge type interrupt generation is enabled
func (r *RegisterWdtconfig0Type) GetWdtedgeinten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtedgeintenMask) != 0
}

// SetWdtedgeinten When set edge type interrupt generation is enabled
func (r *RegisterWdtconfig0Type) SetWdtedgeinten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdtconfig0FieldWdtedgeintenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtedgeintenMask)
	}
}

type RegisterWdtconfig0FieldWdt_stg3EnumType uint8

const (
	// RegisterWdtconfig0FieldWdtstg3EnumOff Off
	RegisterWdtconfig0FieldWdtstg3EnumOff RegisterWdtconfig0FieldWdt_stg3EnumType = 0x0

	// RegisterWdtconfig0FieldWdtstg3EnumInterrupt Interrupt
	RegisterWdtconfig0FieldWdtstg3EnumInterrupt RegisterWdtconfig0FieldWdt_stg3EnumType = 0x1

	// RegisterWdtconfig0FieldWdtstg3EnumReset Reset CPU
	RegisterWdtconfig0FieldWdtstg3EnumReset RegisterWdtconfig0FieldWdt_stg3EnumType = 0x2

	// RegisterWdtconfig0FieldWdtstg3EnumReset_sys Reset system
	RegisterWdtconfig0FieldWdtstg3EnumReset_sys RegisterWdtconfig0FieldWdt_stg3EnumType = 0x3

	RegisterWdtconfig0FieldWdtstg3Shift = 23
	RegisterWdtconfig0FieldWdtstg3Mask  = 0x1800000
)

// GetWdtstg3 Stage 3 configuration. 0: off 1: interrupt 2: reset CPU 3: reset system
func (r *RegisterWdtconfig0Type) GetWdtstg3() RegisterWdtconfig0FieldWdt_stg3EnumType {
	return RegisterWdtconfig0FieldWdt_stg3EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtstg3Mask) >> RegisterWdtconfig0FieldWdtstg3Shift)
}

// SetWdtstg3 Stage 3 configuration. 0: off 1: interrupt 2: reset CPU 3: reset system
func (r *RegisterWdtconfig0Type) SetWdtstg3(value RegisterWdtconfig0FieldWdt_stg3EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtstg3Mask)|(uint32(value)<<RegisterWdtconfig0FieldWdtstg3Shift))
}

const (
	RegisterWdtconfig0FieldWdtstg2Shift = 25
	RegisterWdtconfig0FieldWdtstg2Mask  = 0x6000000
)

// GetWdtstg2 Stage 2 configuration. 0: off 1: interrupt 2: reset CPU 3: reset system
func (r *RegisterWdtconfig0Type) GetWdtstg2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtstg2Mask) >> RegisterWdtconfig0FieldWdtstg2Shift)
}

// SetWdtstg2 Stage 2 configuration. 0: off 1: interrupt 2: reset CPU 3: reset system
func (r *RegisterWdtconfig0Type) SetWdtstg2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtstg2Mask)|(uint32(value)<<RegisterWdtconfig0FieldWdtstg2Shift))
}

const (
	RegisterWdtconfig0FieldWdtstg1Shift = 27
	RegisterWdtconfig0FieldWdtstg1Mask  = 0x18000000
)

// GetWdtstg1 Stage 1 configuration. 0: off 1: interrupt 2: reset CPU 3: reset system
func (r *RegisterWdtconfig0Type) GetWdtstg1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtstg1Mask) >> RegisterWdtconfig0FieldWdtstg1Shift)
}

// SetWdtstg1 Stage 1 configuration. 0: off 1: interrupt 2: reset CPU 3: reset system
func (r *RegisterWdtconfig0Type) SetWdtstg1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtstg1Mask)|(uint32(value)<<RegisterWdtconfig0FieldWdtstg1Shift))
}

const (
	RegisterWdtconfig0FieldWdtstg0Shift = 29
	RegisterWdtconfig0FieldWdtstg0Mask  = 0x60000000
)

// GetWdtstg0 Stage 0 configuration. 0: off 1: interrupt 2: reset CPU 3: reset system
func (r *RegisterWdtconfig0Type) GetWdtstg0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtstg0Mask) >> RegisterWdtconfig0FieldWdtstg0Shift)
}

// SetWdtstg0 Stage 0 configuration. 0: off 1: interrupt 2: reset CPU 3: reset system
func (r *RegisterWdtconfig0Type) SetWdtstg0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtstg0Mask)|(uint32(value)<<RegisterWdtconfig0FieldWdtstg0Shift))
}

const (
	RegisterWdtconfig0FieldWdtenShift = 31
	RegisterWdtconfig0FieldWdtenMask  = 0x80000000
)

// GetWdten When set SWDT is enabled
func (r *RegisterWdtconfig0Type) GetWdten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtenMask) != 0
}

// SetWdten When set SWDT is enabled
func (r *RegisterWdtconfig0Type) SetWdten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdtconfig0FieldWdtenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtenMask)
	}
}

type RegisterWdtconfig1Type uint32

func (r *RegisterWdtconfig1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWdtconfig1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWdtconfig1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWdtconfig1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWdtconfig1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWdtconfig1FieldWdtclkprescaleShift = 16
	RegisterWdtconfig1FieldWdtclkprescaleMask  = 0xffff0000
)

// GetWdtclkprescale SWDT clock prescale value. Period = 12.5ns * value stored in this register
func (r *RegisterWdtconfig1Type) GetWdtclkprescale() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig1FieldWdtclkprescaleMask) >> RegisterWdtconfig1FieldWdtclkprescaleShift)
}

// SetWdtclkprescale SWDT clock prescale value. Period = 12.5ns * value stored in this register
func (r *RegisterWdtconfig1Type) SetWdtclkprescale(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig1FieldWdtclkprescaleMask)|(uint32(value)<<RegisterWdtconfig1FieldWdtclkprescaleShift))
}

type RegisterWdtconfig2Type uint32

func (r *RegisterWdtconfig2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWdtconfig2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWdtconfig2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWdtconfig2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWdtconfig2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWdtconfig2FieldWdtstg0holdShift = 0
	RegisterWdtconfig2FieldWdtstg0holdMask  = 0xffffffff
)

// GetWdtstg0hold Stage 0 timeout value in SWDT clock cycles
func (r *RegisterWdtconfig2Type) GetWdtstg0hold() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig2FieldWdtstg0holdMask) >> RegisterWdtconfig2FieldWdtstg0holdShift)
}

// SetWdtstg0hold Stage 0 timeout value in SWDT clock cycles
func (r *RegisterWdtconfig2Type) SetWdtstg0hold(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig2FieldWdtstg0holdMask)|(uint32(value)<<RegisterWdtconfig2FieldWdtstg0holdShift))
}

type RegisterWdtconfig3Type uint32

func (r *RegisterWdtconfig3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWdtconfig3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWdtconfig3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWdtconfig3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWdtconfig3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWdtconfig3FieldWdtstg1holdShift = 0
	RegisterWdtconfig3FieldWdtstg1holdMask  = 0xffffffff
)

// GetWdtstg1hold Stage 1 timeout value in SWDT clock cycles
func (r *RegisterWdtconfig3Type) GetWdtstg1hold() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig3FieldWdtstg1holdMask) >> RegisterWdtconfig3FieldWdtstg1holdShift)
}

// SetWdtstg1hold Stage 1 timeout value in SWDT clock cycles
func (r *RegisterWdtconfig3Type) SetWdtstg1hold(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig3FieldWdtstg1holdMask)|(uint32(value)<<RegisterWdtconfig3FieldWdtstg1holdShift))
}

type RegisterWdtconfig4Type uint32

func (r *RegisterWdtconfig4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWdtconfig4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWdtconfig4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWdtconfig4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWdtconfig4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWdtconfig4FieldWdtstg2holdShift = 0
	RegisterWdtconfig4FieldWdtstg2holdMask  = 0xffffffff
)

// GetWdtstg2hold Stage 2 timeout value in SWDT clock cycles
func (r *RegisterWdtconfig4Type) GetWdtstg2hold() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig4FieldWdtstg2holdMask) >> RegisterWdtconfig4FieldWdtstg2holdShift)
}

// SetWdtstg2hold Stage 2 timeout value in SWDT clock cycles
func (r *RegisterWdtconfig4Type) SetWdtstg2hold(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig4FieldWdtstg2holdMask)|(uint32(value)<<RegisterWdtconfig4FieldWdtstg2holdShift))
}

type RegisterWdtconfig5Type uint32

func (r *RegisterWdtconfig5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWdtconfig5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWdtconfig5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWdtconfig5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWdtconfig5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWdtconfig5FieldWdtstg3holdShift = 0
	RegisterWdtconfig5FieldWdtstg3holdMask  = 0xffffffff
)

// GetWdtstg3hold Stage 3 timeout value in SWDT clock cycles
func (r *RegisterWdtconfig5Type) GetWdtstg3hold() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig5FieldWdtstg3holdMask) >> RegisterWdtconfig5FieldWdtstg3holdShift)
}

// SetWdtstg3hold Stage 3 timeout value in SWDT clock cycles
func (r *RegisterWdtconfig5Type) SetWdtstg3hold(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig5FieldWdtstg3holdMask)|(uint32(value)<<RegisterWdtconfig5FieldWdtstg3holdShift))
}

type RegisterWdtfeedType uint32

func (r *RegisterWdtfeedType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWdtfeedType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWdtfeedType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWdtfeedType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWdtfeedType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWdtfeedFieldWdtfeedShift = 0
	RegisterWdtfeedFieldWdtfeedMask  = 0xffffffff
)

// SetWdtfeed Write any value will feed SWDT
func (r *RegisterWdtfeedType) SetWdtfeed(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtfeedFieldWdtfeedMask)|(uint32(value)<<RegisterWdtfeedFieldWdtfeedShift))
}

type RegisterWdtwprotectType uint32

func (r *RegisterWdtwprotectType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWdtwprotectType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWdtwprotectType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWdtwprotectType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWdtwprotectType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWdtwprotectFieldWdtwkeyShift = 0
	RegisterWdtwprotectFieldWdtwkeyMask  = 0xffffffff
)

// GetWdtwkey If change its value from default then write protection is on.
func (r *RegisterWdtwprotectType) GetWdtwkey() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWdtwprotectFieldWdtwkeyMask) >> RegisterWdtwprotectFieldWdtwkeyShift)
}

// SetWdtwkey If change its value from default then write protection is on.
func (r *RegisterWdtwprotectType) SetWdtwkey(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtwprotectFieldWdtwkeyMask)|(uint32(value)<<RegisterWdtwprotectFieldWdtwkeyShift))
}

type RegisterRtccalicfgType uint32

func (r *RegisterRtccalicfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRtccalicfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRtccalicfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRtccalicfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRtccalicfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRtccalicfgFieldRtccalistartcyclingShift = 12
	RegisterRtccalicfgFieldRtccalistartcyclingMask  = 0x1000
)

func (r *RegisterRtccalicfgType) GetRtccalistartcycling() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtccalicfgFieldRtccalistartcyclingMask) != 0
}

func (r *RegisterRtccalicfgType) SetRtccalistartcycling(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRtccalicfgFieldRtccalistartcyclingMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRtccalicfgFieldRtccalistartcyclingMask)
	}
}

const (
	RegisterRtccalicfgFieldRtccaliclkselShift = 13
	RegisterRtccalicfgFieldRtccaliclkselMask  = 0x6000
)

func (r *RegisterRtccalicfgType) GetRtccaliclksel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRtccalicfgFieldRtccaliclkselMask) >> RegisterRtccalicfgFieldRtccaliclkselShift)
}

func (r *RegisterRtccalicfgType) SetRtccaliclksel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtccalicfgFieldRtccaliclkselMask)|(uint32(value)<<RegisterRtccalicfgFieldRtccaliclkselShift))
}

const (
	RegisterRtccalicfgFieldRtccalirdyShift = 15
	RegisterRtccalicfgFieldRtccalirdyMask  = 0x8000
)

func (r *RegisterRtccalicfgType) GetRtccalirdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtccalicfgFieldRtccalirdyMask) != 0
}

const (
	RegisterRtccalicfgFieldRtccalimaxShift = 16
	RegisterRtccalicfgFieldRtccalimaxMask  = 0x7fff0000
)

func (r *RegisterRtccalicfgType) GetRtccalimax() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRtccalicfgFieldRtccalimaxMask) >> RegisterRtccalicfgFieldRtccalimaxShift)
}

func (r *RegisterRtccalicfgType) SetRtccalimax(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtccalicfgFieldRtccalimaxMask)|(uint32(value)<<RegisterRtccalicfgFieldRtccalimaxShift))
}

const (
	RegisterRtccalicfgFieldRtccalistartShift = 31
	RegisterRtccalicfgFieldRtccalistartMask  = 0x80000000
)

func (r *RegisterRtccalicfgType) GetRtccalistart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtccalicfgFieldRtccalistartMask) != 0
}

func (r *RegisterRtccalicfgType) SetRtccalistart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRtccalicfgFieldRtccalistartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRtccalicfgFieldRtccalistartMask)
	}
}

type RegisterRtccalicfg1Type uint32

func (r *RegisterRtccalicfg1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRtccalicfg1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRtccalicfg1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRtccalicfg1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRtccalicfg1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRtccalicfg1FieldRtccalivalueShift = 7
	RegisterRtccalicfg1FieldRtccalivalueMask  = 0xffffff80
)

func (r *RegisterRtccalicfg1Type) GetRtccalivalue() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRtccalicfg1FieldRtccalivalueMask) >> RegisterRtccalicfg1FieldRtccalivalueShift)
}

type RegisterLactconfigType uint32

func (r *RegisterLactconfigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLactconfigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLactconfigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLactconfigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLactconfigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLactconfigFieldLactrtconlyShift = 7
	RegisterLactconfigFieldLactrtconlyMask  = 0x80
)

func (r *RegisterLactconfigType) GetLactrtconly() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLactconfigFieldLactrtconlyMask) != 0
}

func (r *RegisterLactconfigType) SetLactrtconly(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLactconfigFieldLactrtconlyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLactconfigFieldLactrtconlyMask)
	}
}

const (
	RegisterLactconfigFieldLactcpstenShift = 8
	RegisterLactconfigFieldLactcpstenMask  = 0x100
)

func (r *RegisterLactconfigType) GetLactcpsten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLactconfigFieldLactcpstenMask) != 0
}

func (r *RegisterLactconfigType) SetLactcpsten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLactconfigFieldLactcpstenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLactconfigFieldLactcpstenMask)
	}
}

const (
	RegisterLactconfigFieldLactlacenShift = 9
	RegisterLactconfigFieldLactlacenMask  = 0x200
)

func (r *RegisterLactconfigType) GetLactlacen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLactconfigFieldLactlacenMask) != 0
}

func (r *RegisterLactconfigType) SetLactlacen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLactconfigFieldLactlacenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLactconfigFieldLactlacenMask)
	}
}

const (
	RegisterLactconfigFieldLactalarmenShift = 10
	RegisterLactconfigFieldLactalarmenMask  = 0x400
)

func (r *RegisterLactconfigType) GetLactalarmen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLactconfigFieldLactalarmenMask) != 0
}

func (r *RegisterLactconfigType) SetLactalarmen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLactconfigFieldLactalarmenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLactconfigFieldLactalarmenMask)
	}
}

const (
	RegisterLactconfigFieldLactlevelintenShift = 11
	RegisterLactconfigFieldLactlevelintenMask  = 0x800
)

func (r *RegisterLactconfigType) GetLactlevelinten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLactconfigFieldLactlevelintenMask) != 0
}

func (r *RegisterLactconfigType) SetLactlevelinten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLactconfigFieldLactlevelintenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLactconfigFieldLactlevelintenMask)
	}
}

const (
	RegisterLactconfigFieldLactedgeintenShift = 12
	RegisterLactconfigFieldLactedgeintenMask  = 0x1000
)

func (r *RegisterLactconfigType) GetLactedgeinten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLactconfigFieldLactedgeintenMask) != 0
}

func (r *RegisterLactconfigType) SetLactedgeinten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLactconfigFieldLactedgeintenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLactconfigFieldLactedgeintenMask)
	}
}

const (
	RegisterLactconfigFieldLactdividerShift = 13
	RegisterLactconfigFieldLactdividerMask  = 0x1fffe000
)

func (r *RegisterLactconfigType) GetLactdivider() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLactconfigFieldLactdividerMask) >> RegisterLactconfigFieldLactdividerShift)
}

func (r *RegisterLactconfigType) SetLactdivider(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLactconfigFieldLactdividerMask)|(uint32(value)<<RegisterLactconfigFieldLactdividerShift))
}

const (
	RegisterLactconfigFieldLactautoreloadShift = 29
	RegisterLactconfigFieldLactautoreloadMask  = 0x20000000
)

func (r *RegisterLactconfigType) GetLactautoreload() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLactconfigFieldLactautoreloadMask) != 0
}

func (r *RegisterLactconfigType) SetLactautoreload(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLactconfigFieldLactautoreloadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLactconfigFieldLactautoreloadMask)
	}
}

const (
	RegisterLactconfigFieldLactincreaseShift = 30
	RegisterLactconfigFieldLactincreaseMask  = 0x40000000
)

func (r *RegisterLactconfigType) GetLactincrease() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLactconfigFieldLactincreaseMask) != 0
}

func (r *RegisterLactconfigType) SetLactincrease(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLactconfigFieldLactincreaseMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLactconfigFieldLactincreaseMask)
	}
}

const (
	RegisterLactconfigFieldLactenShift = 31
	RegisterLactconfigFieldLactenMask  = 0x80000000
)

func (r *RegisterLactconfigType) GetLacten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLactconfigFieldLactenMask) != 0
}

func (r *RegisterLactconfigType) SetLacten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLactconfigFieldLactenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLactconfigFieldLactenMask)
	}
}

type RegisterLactrtcType uint32

func (r *RegisterLactrtcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLactrtcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLactrtcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLactrtcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLactrtcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLactrtcFieldLactrtcsteplenShift = 6
	RegisterLactrtcFieldLactrtcsteplenMask  = 0xffffffc0
)

func (r *RegisterLactrtcType) GetLactrtcsteplen() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLactrtcFieldLactrtcsteplenMask) >> RegisterLactrtcFieldLactrtcsteplenShift)
}

func (r *RegisterLactrtcType) SetLactrtcsteplen(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLactrtcFieldLactrtcsteplenMask)|(uint32(value)<<RegisterLactrtcFieldLactrtcsteplenShift))
}

type RegisterLactloType uint32

func (r *RegisterLactloType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLactloType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLactloType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLactloType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLactloType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLactloFieldLactloShift = 0
	RegisterLactloFieldLactloMask  = 0xffffffff
)

func (r *RegisterLactloType) GetLactlo() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLactloFieldLactloMask) >> RegisterLactloFieldLactloShift)
}

type RegisterLacthiType uint32

func (r *RegisterLacthiType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLacthiType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLacthiType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLacthiType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLacthiType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLacthiFieldLacthiShift = 0
	RegisterLacthiFieldLacthiMask  = 0xffffffff
)

func (r *RegisterLacthiType) GetLacthi() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLacthiFieldLacthiMask) >> RegisterLacthiFieldLacthiShift)
}

type RegisterLactupdateType uint32

func (r *RegisterLactupdateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLactupdateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLactupdateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLactupdateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLactupdateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLactupdateFieldLactupdateShift = 0
	RegisterLactupdateFieldLactupdateMask  = 0xffffffff
)

func (r *RegisterLactupdateType) SetLactupdate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLactupdateFieldLactupdateMask)|(uint32(value)<<RegisterLactupdateFieldLactupdateShift))
}

type RegisterLactalarmloType uint32

func (r *RegisterLactalarmloType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLactalarmloType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLactalarmloType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLactalarmloType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLactalarmloType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLactalarmloFieldLactalarmloShift = 0
	RegisterLactalarmloFieldLactalarmloMask  = 0xffffffff
)

func (r *RegisterLactalarmloType) GetLactalarmlo() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLactalarmloFieldLactalarmloMask) >> RegisterLactalarmloFieldLactalarmloShift)
}

func (r *RegisterLactalarmloType) SetLactalarmlo(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLactalarmloFieldLactalarmloMask)|(uint32(value)<<RegisterLactalarmloFieldLactalarmloShift))
}

type RegisterLactalarmhiType uint32

func (r *RegisterLactalarmhiType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLactalarmhiType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLactalarmhiType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLactalarmhiType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLactalarmhiType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLactalarmhiFieldLactalarmhiShift = 0
	RegisterLactalarmhiFieldLactalarmhiMask  = 0xffffffff
)

func (r *RegisterLactalarmhiType) GetLactalarmhi() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLactalarmhiFieldLactalarmhiMask) >> RegisterLactalarmhiFieldLactalarmhiShift)
}

func (r *RegisterLactalarmhiType) SetLactalarmhi(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLactalarmhiFieldLactalarmhiMask)|(uint32(value)<<RegisterLactalarmhiFieldLactalarmhiShift))
}

type RegisterLactloadloType uint32

func (r *RegisterLactloadloType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLactloadloType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLactloadloType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLactloadloType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLactloadloType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLactloadloFieldLactloadloShift = 0
	RegisterLactloadloFieldLactloadloMask  = 0xffffffff
)

func (r *RegisterLactloadloType) GetLactloadlo() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLactloadloFieldLactloadloMask) >> RegisterLactloadloFieldLactloadloShift)
}

func (r *RegisterLactloadloType) SetLactloadlo(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLactloadloFieldLactloadloMask)|(uint32(value)<<RegisterLactloadloFieldLactloadloShift))
}

type RegisterLactloadhiType uint32

func (r *RegisterLactloadhiType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLactloadhiType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLactloadhiType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLactloadhiType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLactloadhiType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLactloadhiFieldLactloadhiShift = 0
	RegisterLactloadhiFieldLactloadhiMask  = 0xffffffff
)

func (r *RegisterLactloadhiType) GetLactloadhi() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLactloadhiFieldLactloadhiMask) >> RegisterLactloadhiFieldLactloadhiShift)
}

func (r *RegisterLactloadhiType) SetLactloadhi(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLactloadhiFieldLactloadhiMask)|(uint32(value)<<RegisterLactloadhiFieldLactloadhiShift))
}

type RegisterLactloadType uint32

func (r *RegisterLactloadType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLactloadType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLactloadType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLactloadType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLactloadType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLactloadFieldLactloadShift = 0
	RegisterLactloadFieldLactloadMask  = 0xffffffff
)

func (r *RegisterLactloadType) SetLactload(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLactloadFieldLactloadMask)|(uint32(value)<<RegisterLactloadFieldLactloadShift))
}

type RegisterIntenatimersType uint32

func (r *RegisterIntenatimersType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntenatimersType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntenatimersType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntenatimersType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntenatimersType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntenatimersFieldT0intenaShift = 0
	RegisterIntenatimersFieldT0intenaMask  = 0x1
)

// GetT0intena interrupt when timer0 alarm
func (r *RegisterIntenatimersType) GetT0intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenatimersFieldT0intenaMask) != 0
}

// SetT0intena interrupt when timer0 alarm
func (r *RegisterIntenatimersType) SetT0intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenatimersFieldT0intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenatimersFieldT0intenaMask)
	}
}

const (
	RegisterIntenatimersFieldT1intenaShift = 1
	RegisterIntenatimersFieldT1intenaMask  = 0x2
)

// GetT1intena interrupt when timer1 alarm
func (r *RegisterIntenatimersType) GetT1intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenatimersFieldT1intenaMask) != 0
}

// SetT1intena interrupt when timer1 alarm
func (r *RegisterIntenatimersType) SetT1intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenatimersFieldT1intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenatimersFieldT1intenaMask)
	}
}

const (
	RegisterIntenatimersFieldWdtintenaShift = 2
	RegisterIntenatimersFieldWdtintenaMask  = 0x4
)

// GetWdtintena Interrupt when an interrupt stage timeout
func (r *RegisterIntenatimersType) GetWdtintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenatimersFieldWdtintenaMask) != 0
}

// SetWdtintena Interrupt when an interrupt stage timeout
func (r *RegisterIntenatimersType) SetWdtintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenatimersFieldWdtintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenatimersFieldWdtintenaMask)
	}
}

const (
	RegisterIntenatimersFieldLactintenaShift = 3
	RegisterIntenatimersFieldLactintenaMask  = 0x8
)

func (r *RegisterIntenatimersType) GetLactintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenatimersFieldLactintenaMask) != 0
}

func (r *RegisterIntenatimersType) SetLactintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenatimersFieldLactintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenatimersFieldLactintenaMask)
	}
}

type RegisterIntrawtimersType uint32

func (r *RegisterIntrawtimersType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntrawtimersType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntrawtimersType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntrawtimersType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntrawtimersType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntrawtimersFieldT0intrawShift = 0
	RegisterIntrawtimersFieldT0intrawMask  = 0x1
)

// GetT0intraw interrupt when timer0 alarm
func (r *RegisterIntrawtimersType) GetT0intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawtimersFieldT0intrawMask) != 0
}

const (
	RegisterIntrawtimersFieldT1intrawShift = 1
	RegisterIntrawtimersFieldT1intrawMask  = 0x2
)

// GetT1intraw interrupt when timer1 alarm
func (r *RegisterIntrawtimersType) GetT1intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawtimersFieldT1intrawMask) != 0
}

const (
	RegisterIntrawtimersFieldWdtintrawShift = 2
	RegisterIntrawtimersFieldWdtintrawMask  = 0x4
)

// GetWdtintraw Interrupt when an interrupt stage timeout
func (r *RegisterIntrawtimersType) GetWdtintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawtimersFieldWdtintrawMask) != 0
}

const (
	RegisterIntrawtimersFieldLactintrawShift = 3
	RegisterIntrawtimersFieldLactintrawMask  = 0x8
)

func (r *RegisterIntrawtimersType) GetLactintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawtimersFieldLactintrawMask) != 0
}

type RegisterIntsttimersType uint32

func (r *RegisterIntsttimersType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntsttimersType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntsttimersType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntsttimersType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntsttimersType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntsttimersFieldT0intstShift = 0
	RegisterIntsttimersFieldT0intstMask  = 0x1
)

// GetT0intst interrupt when timer0 alarm
func (r *RegisterIntsttimersType) GetT0intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsttimersFieldT0intstMask) != 0
}

const (
	RegisterIntsttimersFieldT1intstShift = 1
	RegisterIntsttimersFieldT1intstMask  = 0x2
)

// GetT1intst interrupt when timer1 alarm
func (r *RegisterIntsttimersType) GetT1intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsttimersFieldT1intstMask) != 0
}

const (
	RegisterIntsttimersFieldWdtintstShift = 2
	RegisterIntsttimersFieldWdtintstMask  = 0x4
)

// GetWdtintst Interrupt when an interrupt stage timeout
func (r *RegisterIntsttimersType) GetWdtintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsttimersFieldWdtintstMask) != 0
}

const (
	RegisterIntsttimersFieldLactintstShift = 3
	RegisterIntsttimersFieldLactintstMask  = 0x8
)

func (r *RegisterIntsttimersType) GetLactintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsttimersFieldLactintstMask) != 0
}

type RegisterIntclrtimersType uint32

func (r *RegisterIntclrtimersType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntclrtimersType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntclrtimersType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntclrtimersType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntclrtimersType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntclrtimersFieldT0intclrShift = 0
	RegisterIntclrtimersFieldT0intclrMask  = 0x1
)

// SetT0intclr interrupt when timer0 alarm
func (r *RegisterIntclrtimersType) SetT0intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrtimersFieldT0intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrtimersFieldT0intclrMask)
	}
}

const (
	RegisterIntclrtimersFieldT1intclrShift = 1
	RegisterIntclrtimersFieldT1intclrMask  = 0x2
)

// SetT1intclr interrupt when timer1 alarm
func (r *RegisterIntclrtimersType) SetT1intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrtimersFieldT1intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrtimersFieldT1intclrMask)
	}
}

const (
	RegisterIntclrtimersFieldWdtintclrShift = 2
	RegisterIntclrtimersFieldWdtintclrMask  = 0x4
)

// SetWdtintclr Interrupt when an interrupt stage timeout
func (r *RegisterIntclrtimersType) SetWdtintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrtimersFieldWdtintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrtimersFieldWdtintclrMask)
	}
}

const (
	RegisterIntclrtimersFieldLactintclrShift = 3
	RegisterIntclrtimersFieldLactintclrMask  = 0x8
)

func (r *RegisterIntclrtimersType) SetLactintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrtimersFieldLactintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrtimersFieldLactintclrMask)
	}
}

type RegisterNtimersdateType uint32

func (r *RegisterNtimersdateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNtimersdateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNtimersdateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNtimersdateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNtimersdateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNtimersdateFieldNtimersdateShift = 0
	RegisterNtimersdateFieldNtimersdateMask  = 0xfffffff
)

// GetNtimersdate Version of this regfile
func (r *RegisterNtimersdateType) GetNtimersdate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterNtimersdateFieldNtimersdateMask) >> RegisterNtimersdateFieldNtimersdateShift)
}

// SetNtimersdate Version of this regfile
func (r *RegisterNtimersdateType) SetNtimersdate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNtimersdateFieldNtimersdateMask)|(uint32(value)<<RegisterNtimersdateFieldNtimersdateShift))
}

type RegisterTimgclkType uint32

func (r *RegisterTimgclkType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimgclkType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimgclkType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimgclkType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimgclkType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimgclkFieldClkenShift = 31
	RegisterTimgclkFieldClkenMask  = 0x80000000
)

// GetClken Force clock enable for this regfile
func (r *RegisterTimgclkType) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimgclkFieldClkenMask) != 0
}

// SetClken Force clock enable for this regfile
func (r *RegisterTimgclkType) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimgclkFieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimgclkFieldClkenMask)
	}
}
