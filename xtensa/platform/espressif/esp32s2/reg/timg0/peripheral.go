//go:build xtensa && lx7 && esp32s2

package timg0

import (
	"unsafe"
	"volatile"
)

var (
	Timg0 = (*_timg0)(unsafe.Pointer(uintptr(0x3f41f000)))
	Timg1 = (*_timg0)(unsafe.Pointer(uintptr(0x3f420000)))

	Instances = [2]*_timg0{
		Timg0,
		Timg1,
	}
)

type _timg0 struct {
	Tconfig      [2]RegisterTconfigType
	Thi          [2]RegisterThiType
	Talarmlo     [2]RegisterTalarmloType
	Tloadlo      [2]RegisterTloadloType
	Tload        [2]RegisterTloadType
	_            [32]byte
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
	Rtccalicfg2  RegisterRtccalicfg2Type
	_            [76]byte
	Timersdate   RegisterTimersdateType
	Regclk       RegisterRegclkType
}

func (p *_timg0) Tlo() *RegisterTloType {
	return (*RegisterTloType)(unsafe.Add(unsafe.Pointer(p), 0x4))
}

func (p *_timg0) Tupdate() *RegisterTupdateType {
	return (*RegisterTupdateType)(unsafe.Add(unsafe.Pointer(p), 0xc))
}

func (p *_timg0) Talarmhi() *RegisterTalarmhiType {
	return (*RegisterTalarmhiType)(unsafe.Add(unsafe.Pointer(p), 0x14))
}

func (p *_timg0) Tloadhi() *RegisterTloadhiType {
	return (*RegisterTloadhiType)(unsafe.Add(unsafe.Pointer(p), 0x1c))
}

// RegisterTconfigType Timer %s configuration register
type RegisterTconfigType uint32

func (r *RegisterTconfigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTconfigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTconfigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTconfigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTconfigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTconfigFieldUsextalShift = 9
	RegisterTconfigFieldUsextalMask  = 0x200
)

// GetUsextal 1: Use XTAL_CLK as the source clock of timer group. 0: Use APB_CLK as the source clock of timer group.
func (r *RegisterTconfigType) GetUsextal() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTconfigFieldUsextalMask) != 0
}

// SetUsextal 1: Use XTAL_CLK as the source clock of timer group. 0: Use APB_CLK as the source clock of timer group.
func (r *RegisterTconfigType) SetUsextal(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTconfigFieldUsextalMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTconfigFieldUsextalMask)
	}
}

const (
	RegisterTconfigFieldAlarmenShift = 10
	RegisterTconfigFieldAlarmenMask  = 0x400
)

// GetAlarmen When set, the alarm is enabled. This bit is automatically cleared once an alarm occurs.
func (r *RegisterTconfigType) GetAlarmen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTconfigFieldAlarmenMask) != 0
}

// SetAlarmen When set, the alarm is enabled. This bit is automatically cleared once an alarm occurs.
func (r *RegisterTconfigType) SetAlarmen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTconfigFieldAlarmenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTconfigFieldAlarmenMask)
	}
}

const (
	RegisterTconfigFieldLevelintenShift = 11
	RegisterTconfigFieldLevelintenMask  = 0x800
)

// GetLevelinten When set, an alarm will generate a level type interrupt.
func (r *RegisterTconfigType) GetLevelinten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTconfigFieldLevelintenMask) != 0
}

// SetLevelinten When set, an alarm will generate a level type interrupt.
func (r *RegisterTconfigType) SetLevelinten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTconfigFieldLevelintenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTconfigFieldLevelintenMask)
	}
}

const (
	RegisterTconfigFieldEdgeintenShift = 12
	RegisterTconfigFieldEdgeintenMask  = 0x1000
)

// GetEdgeinten When set, an alarm will generate an edge type interrupt.
func (r *RegisterTconfigType) GetEdgeinten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTconfigFieldEdgeintenMask) != 0
}

// SetEdgeinten When set, an alarm will generate an edge type interrupt.
func (r *RegisterTconfigType) SetEdgeinten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTconfigFieldEdgeintenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTconfigFieldEdgeintenMask)
	}
}

const (
	RegisterTconfigFieldDividerShift = 13
	RegisterTconfigFieldDividerMask  = 0x1fffe000
)

// GetDivider Timer %s clock (T%s_clk) prescaler value.
func (r *RegisterTconfigType) GetDivider() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTconfigFieldDividerMask) >> RegisterTconfigFieldDividerShift)
}

// SetDivider Timer %s clock (T%s_clk) prescaler value.
func (r *RegisterTconfigType) SetDivider(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTconfigFieldDividerMask)|(uint32(value)<<RegisterTconfigFieldDividerShift))
}

const (
	RegisterTconfigFieldAutoreloadShift = 29
	RegisterTconfigFieldAutoreloadMask  = 0x20000000
)

// GetAutoreload When set, timer %s auto-reload at alarm is enabled.
func (r *RegisterTconfigType) GetAutoreload() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTconfigFieldAutoreloadMask) != 0
}

// SetAutoreload When set, timer %s auto-reload at alarm is enabled.
func (r *RegisterTconfigType) SetAutoreload(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTconfigFieldAutoreloadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTconfigFieldAutoreloadMask)
	}
}

const (
	RegisterTconfigFieldIncreaseShift = 30
	RegisterTconfigFieldIncreaseMask  = 0x40000000
)

// GetIncrease When set, the timer %s time-base counter will increment every clock tick. When cleared, the timer %s time-base counter will decrement.
func (r *RegisterTconfigType) GetIncrease() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTconfigFieldIncreaseMask) != 0
}

// SetIncrease When set, the timer %s time-base counter will increment every clock tick. When cleared, the timer %s time-base counter will decrement.
func (r *RegisterTconfigType) SetIncrease(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTconfigFieldIncreaseMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTconfigFieldIncreaseMask)
	}
}

const (
	RegisterTconfigFieldEnShift = 31
	RegisterTconfigFieldEnMask  = 0x80000000
)

// GetEn When set, the timer %s time-base counter is enabled.
func (r *RegisterTconfigType) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTconfigFieldEnMask) != 0
}

// SetEn When set, the timer %s time-base counter is enabled.
func (r *RegisterTconfigType) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTconfigFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTconfigFieldEnMask)
	}
}

// RegisterTloType Timer %s current value, low 32 bits
type RegisterTloType uint32

func (r *RegisterTloType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTloType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTloType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTloType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTloType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTloFieldLoShift = 0
	RegisterTloFieldLoMask  = 0xffffffff
)

// GetLo After writing to TIMG_T%sUPDATE_REG, the low 32 bits of the time-base counter of timer %s can be read here.
func (r *RegisterTloType) GetLo() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTloFieldLoMask) >> RegisterTloFieldLoShift)
}

// RegisterThiType Timer %s current value, high 32 bits
type RegisterThiType uint32

func (r *RegisterThiType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterThiType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterThiType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterThiType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterThiType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterThiFieldHiShift = 0
	RegisterThiFieldHiMask  = 0xffffffff
)

// GetHi After writing to TIMG_T%sUPDATE_REG, the high 32 bits of the time-base counter of timer %s can be read here.
func (r *RegisterThiType) GetHi() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterThiFieldHiMask) >> RegisterThiFieldHiShift)
}

// RegisterTupdateType Write to copy current timer value to TIMG_T%sLO_REG or TIMGn_T%sHI_REG
type RegisterTupdateType uint32

func (r *RegisterTupdateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTupdateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTupdateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTupdateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTupdateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTupdateFieldUpdateShift = 31
	RegisterTupdateFieldUpdateMask  = 0x80000000
)

// GetUpdate After writing 0 or 1 to TIMG_T%sUPDATE_REG, the counter value is latched.
func (r *RegisterTupdateType) GetUpdate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTupdateFieldUpdateMask) != 0
}

// SetUpdate After writing 0 or 1 to TIMG_T%sUPDATE_REG, the counter value is latched.
func (r *RegisterTupdateType) SetUpdate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTupdateFieldUpdateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTupdateFieldUpdateMask)
	}
}

// RegisterTalarmloType Timer %s alarm value, low 32 bits
type RegisterTalarmloType uint32

func (r *RegisterTalarmloType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTalarmloType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTalarmloType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTalarmloType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTalarmloType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTalarmloFieldAlarmloShift = 0
	RegisterTalarmloFieldAlarmloMask  = 0xffffffff
)

// GetAlarmlo Timer %s alarm trigger time-base counter value, low 32 bits.
func (r *RegisterTalarmloType) GetAlarmlo() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTalarmloFieldAlarmloMask) >> RegisterTalarmloFieldAlarmloShift)
}

// SetAlarmlo Timer %s alarm trigger time-base counter value, low 32 bits.
func (r *RegisterTalarmloType) SetAlarmlo(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTalarmloFieldAlarmloMask)|(uint32(value)<<RegisterTalarmloFieldAlarmloShift))
}

// RegisterTalarmhiType Timer %s alarm value, high bits
type RegisterTalarmhiType uint32

func (r *RegisterTalarmhiType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTalarmhiType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTalarmhiType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTalarmhiType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTalarmhiType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTalarmhiFieldAlarmhiShift = 0
	RegisterTalarmhiFieldAlarmhiMask  = 0xffffffff
)

// GetAlarmhi Timer %s alarm trigger time-base counter value, high 32 bits.
func (r *RegisterTalarmhiType) GetAlarmhi() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTalarmhiFieldAlarmhiMask) >> RegisterTalarmhiFieldAlarmhiShift)
}

// SetAlarmhi Timer %s alarm trigger time-base counter value, high 32 bits.
func (r *RegisterTalarmhiType) SetAlarmhi(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTalarmhiFieldAlarmhiMask)|(uint32(value)<<RegisterTalarmhiFieldAlarmhiShift))
}

// RegisterTloadloType Timer %s reload value, low 32 bits
type RegisterTloadloType uint32

func (r *RegisterTloadloType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTloadloType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTloadloType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTloadloType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTloadloType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTloadloFieldLoadloShift = 0
	RegisterTloadloFieldLoadloMask  = 0xffffffff
)

// GetLoadlo Low 32 bits of the value that a reload will load onto timer %s time-base counter.
func (r *RegisterTloadloType) GetLoadlo() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTloadloFieldLoadloMask) >> RegisterTloadloFieldLoadloShift)
}

// SetLoadlo Low 32 bits of the value that a reload will load onto timer %s time-base counter.
func (r *RegisterTloadloType) SetLoadlo(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTloadloFieldLoadloMask)|(uint32(value)<<RegisterTloadloFieldLoadloShift))
}

// RegisterTloadhiType Timer %s reload value, high 32 bits
type RegisterTloadhiType uint32

func (r *RegisterTloadhiType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTloadhiType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTloadhiType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTloadhiType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTloadhiType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTloadhiFieldLoadhiShift = 0
	RegisterTloadhiFieldLoadhiMask  = 0xffffffff
)

// GetLoadhi High 32 bits of the value that a reload will load onto timer %s time-base counter.
func (r *RegisterTloadhiType) GetLoadhi() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTloadhiFieldLoadhiMask) >> RegisterTloadhiFieldLoadhiShift)
}

// SetLoadhi High 32 bits of the value that a reload will load onto timer %s time-base counter.
func (r *RegisterTloadhiType) SetLoadhi(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTloadhiFieldLoadhiMask)|(uint32(value)<<RegisterTloadhiFieldLoadhiShift))
}

// RegisterTloadType Write to reload timer from TIMG_T%sLOADLO_REG or TIMG_T%sLOADHI_REG
type RegisterTloadType uint32

func (r *RegisterTloadType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTloadType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTloadType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTloadType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTloadType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTloadFieldLoadShift = 0
	RegisterTloadFieldLoadMask  = 0xffffffff
)

// SetLoad Write any value to trigger a timer %s time-base counter reload.
func (r *RegisterTloadType) SetLoad(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTloadFieldLoadMask)|(uint32(value)<<RegisterTloadFieldLoadShift))
}

// RegisterWdtconfig0Type Watchdog timer configuration register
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
	RegisterWdtconfig0FieldWdtappcpuresetenShift = 12
	RegisterWdtconfig0FieldWdtappcpuresetenMask  = 0x1000
)

// GetWdtappcpureseten Reserved.
func (r *RegisterWdtconfig0Type) GetWdtappcpureseten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtappcpuresetenMask) != 0
}

// SetWdtappcpureseten Reserved.
func (r *RegisterWdtconfig0Type) SetWdtappcpureseten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdtconfig0FieldWdtappcpuresetenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtappcpuresetenMask)
	}
}

const (
	RegisterWdtconfig0FieldWdtprocpuresetenShift = 13
	RegisterWdtconfig0FieldWdtprocpuresetenMask  = 0x2000
)

// GetWdtprocpureseten WDT reset CPU enable.
func (r *RegisterWdtconfig0Type) GetWdtprocpureseten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtprocpuresetenMask) != 0
}

// SetWdtprocpureseten WDT reset CPU enable.
func (r *RegisterWdtconfig0Type) SetWdtprocpureseten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdtconfig0FieldWdtprocpuresetenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtprocpuresetenMask)
	}
}

const (
	RegisterWdtconfig0FieldWdtflashbootmodenShift = 14
	RegisterWdtconfig0FieldWdtflashbootmodenMask  = 0x4000
)

// GetWdtflashbootmoden When set, Flash boot protection is enabled.
func (r *RegisterWdtconfig0Type) GetWdtflashbootmoden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtflashbootmodenMask) != 0
}

// SetWdtflashbootmoden When set, Flash boot protection is enabled.
func (r *RegisterWdtconfig0Type) SetWdtflashbootmoden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdtconfig0FieldWdtflashbootmodenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtflashbootmodenMask)
	}
}

const (
	RegisterWdtconfig0FieldWdtsysresetlengthShift = 15
	RegisterWdtconfig0FieldWdtsysresetlengthMask  = 0x38000
)

// GetWdtsysresetlength System reset signal length selection. 0: 100 ns. 1: 200 ns. 2: 300 ns. 3: 400 ns. 4: 500 ns. 5: 800 ns. 6: 1.6 us. 7: 3.2 us.
func (r *RegisterWdtconfig0Type) GetWdtsysresetlength() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtsysresetlengthMask) >> RegisterWdtconfig0FieldWdtsysresetlengthShift)
}

// SetWdtsysresetlength System reset signal length selection. 0: 100 ns. 1: 200 ns. 2: 300 ns. 3: 400 ns. 4: 500 ns. 5: 800 ns. 6: 1.6 us. 7: 3.2 us.
func (r *RegisterWdtconfig0Type) SetWdtsysresetlength(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtsysresetlengthMask)|(uint32(value)<<RegisterWdtconfig0FieldWdtsysresetlengthShift))
}

const (
	RegisterWdtconfig0FieldWdtcpuresetlengthShift = 18
	RegisterWdtconfig0FieldWdtcpuresetlengthMask  = 0x1c0000
)

// GetWdtcpuresetlength CPU reset signal length selection. 0: 100 ns. 1: 200 ns. 2: 300 ns. 3: 400 ns. 4: 500 ns. 5: 800 ns. 6: 1.6 us. 7: 3.2 us.
func (r *RegisterWdtconfig0Type) GetWdtcpuresetlength() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtcpuresetlengthMask) >> RegisterWdtconfig0FieldWdtcpuresetlengthShift)
}

// SetWdtcpuresetlength CPU reset signal length selection. 0: 100 ns. 1: 200 ns. 2: 300 ns. 3: 400 ns. 4: 500 ns. 5: 800 ns. 6: 1.6 us. 7: 3.2 us.
func (r *RegisterWdtconfig0Type) SetWdtcpuresetlength(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtcpuresetlengthMask)|(uint32(value)<<RegisterWdtconfig0FieldWdtcpuresetlengthShift))
}

const (
	RegisterWdtconfig0FieldWdtlevelintenShift = 21
	RegisterWdtconfig0FieldWdtlevelintenMask  = 0x200000
)

// GetWdtlevelinten When set, a level type interrupt will occur at the timeout of a stage configured to generate an interrupt.
func (r *RegisterWdtconfig0Type) GetWdtlevelinten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtlevelintenMask) != 0
}

// SetWdtlevelinten When set, a level type interrupt will occur at the timeout of a stage configured to generate an interrupt.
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

// GetWdtedgeinten When set, an edge type interrupt will occur at the timeout of a stage configured to generate an interrupt.
func (r *RegisterWdtconfig0Type) GetWdtedgeinten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtedgeintenMask) != 0
}

// SetWdtedgeinten When set, an edge type interrupt will occur at the timeout of a stage configured to generate an interrupt.
func (r *RegisterWdtconfig0Type) SetWdtedgeinten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdtconfig0FieldWdtedgeintenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtedgeintenMask)
	}
}

const (
	RegisterWdtconfig0FieldWdtstg3Shift = 23
	RegisterWdtconfig0FieldWdtstg3Mask  = 0x1800000
)

// GetWdtstg3 Stage 3 configuration. 0: off. 1: interrupt. 2: reset CPU. 3: reset system.
func (r *RegisterWdtconfig0Type) GetWdtstg3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtstg3Mask) >> RegisterWdtconfig0FieldWdtstg3Shift)
}

// SetWdtstg3 Stage 3 configuration. 0: off. 1: interrupt. 2: reset CPU. 3: reset system.
func (r *RegisterWdtconfig0Type) SetWdtstg3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtstg3Mask)|(uint32(value)<<RegisterWdtconfig0FieldWdtstg3Shift))
}

const (
	RegisterWdtconfig0FieldWdtstg2Shift = 25
	RegisterWdtconfig0FieldWdtstg2Mask  = 0x6000000
)

// GetWdtstg2 Stage 2 configuration. 0: off. 1: interrupt. 2: reset CPU. 3: reset system.
func (r *RegisterWdtconfig0Type) GetWdtstg2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtstg2Mask) >> RegisterWdtconfig0FieldWdtstg2Shift)
}

// SetWdtstg2 Stage 2 configuration. 0: off. 1: interrupt. 2: reset CPU. 3: reset system.
func (r *RegisterWdtconfig0Type) SetWdtstg2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtstg2Mask)|(uint32(value)<<RegisterWdtconfig0FieldWdtstg2Shift))
}

const (
	RegisterWdtconfig0FieldWdtstg1Shift = 27
	RegisterWdtconfig0FieldWdtstg1Mask  = 0x18000000
)

// GetWdtstg1 Stage 1 configuration. 0: off. 1: interrupt. 2: reset CPU. 3: reset system.
func (r *RegisterWdtconfig0Type) GetWdtstg1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtstg1Mask) >> RegisterWdtconfig0FieldWdtstg1Shift)
}

// SetWdtstg1 Stage 1 configuration. 0: off. 1: interrupt. 2: reset CPU. 3: reset system.
func (r *RegisterWdtconfig0Type) SetWdtstg1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtstg1Mask)|(uint32(value)<<RegisterWdtconfig0FieldWdtstg1Shift))
}

const (
	RegisterWdtconfig0FieldWdtstg0Shift = 29
	RegisterWdtconfig0FieldWdtstg0Mask  = 0x60000000
)

// GetWdtstg0 Stage 0 configuration. 0: off. 1: interrupt. 2: reset CPU. 3: reset system.
func (r *RegisterWdtconfig0Type) GetWdtstg0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtstg0Mask) >> RegisterWdtconfig0FieldWdtstg0Shift)
}

// SetWdtstg0 Stage 0 configuration. 0: off. 1: interrupt. 2: reset CPU. 3: reset system.
func (r *RegisterWdtconfig0Type) SetWdtstg0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtstg0Mask)|(uint32(value)<<RegisterWdtconfig0FieldWdtstg0Shift))
}

const (
	RegisterWdtconfig0FieldWdtenShift = 31
	RegisterWdtconfig0FieldWdtenMask  = 0x80000000
)

// GetWdten When set, MWDT is enabled.
func (r *RegisterWdtconfig0Type) GetWdten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtenMask) != 0
}

// SetWdten When set, MWDT is enabled.
func (r *RegisterWdtconfig0Type) SetWdten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdtconfig0FieldWdtenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtenMask)
	}
}

// RegisterWdtconfig1Type Watchdog timer prescaler register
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

// GetWdtclkprescale MWDT clock prescaler value. MWDT clock period = 12.5 ns * TIMG_WDT_CLK_PRESCALE.
func (r *RegisterWdtconfig1Type) GetWdtclkprescale() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig1FieldWdtclkprescaleMask) >> RegisterWdtconfig1FieldWdtclkprescaleShift)
}

// SetWdtclkprescale MWDT clock prescaler value. MWDT clock period = 12.5 ns * TIMG_WDT_CLK_PRESCALE.
func (r *RegisterWdtconfig1Type) SetWdtclkprescale(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig1FieldWdtclkprescaleMask)|(uint32(value)<<RegisterWdtconfig1FieldWdtclkprescaleShift))
}

// RegisterWdtconfig2Type Watchdog timer stage 0 timeout value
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

// GetWdtstg0hold Stage 0 timeout value, in MWDT clock cycles.
func (r *RegisterWdtconfig2Type) GetWdtstg0hold() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig2FieldWdtstg0holdMask) >> RegisterWdtconfig2FieldWdtstg0holdShift)
}

// SetWdtstg0hold Stage 0 timeout value, in MWDT clock cycles.
func (r *RegisterWdtconfig2Type) SetWdtstg0hold(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig2FieldWdtstg0holdMask)|(uint32(value)<<RegisterWdtconfig2FieldWdtstg0holdShift))
}

// RegisterWdtconfig3Type Watchdog timer stage 1 timeout value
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

// GetWdtstg1hold Stage 1 timeout value, in MWDT clock cycles.
func (r *RegisterWdtconfig3Type) GetWdtstg1hold() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig3FieldWdtstg1holdMask) >> RegisterWdtconfig3FieldWdtstg1holdShift)
}

// SetWdtstg1hold Stage 1 timeout value, in MWDT clock cycles.
func (r *RegisterWdtconfig3Type) SetWdtstg1hold(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig3FieldWdtstg1holdMask)|(uint32(value)<<RegisterWdtconfig3FieldWdtstg1holdShift))
}

// RegisterWdtconfig4Type Watchdog timer stage 2 timeout value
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

// GetWdtstg2hold Stage 2 timeout value, in MWDT clock cycles.
func (r *RegisterWdtconfig4Type) GetWdtstg2hold() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig4FieldWdtstg2holdMask) >> RegisterWdtconfig4FieldWdtstg2holdShift)
}

// SetWdtstg2hold Stage 2 timeout value, in MWDT clock cycles.
func (r *RegisterWdtconfig4Type) SetWdtstg2hold(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig4FieldWdtstg2holdMask)|(uint32(value)<<RegisterWdtconfig4FieldWdtstg2holdShift))
}

// RegisterWdtconfig5Type Watchdog timer stage 3 timeout value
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

// GetWdtstg3hold Stage 3 timeout value, in MWDT clock cycles.
func (r *RegisterWdtconfig5Type) GetWdtstg3hold() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig5FieldWdtstg3holdMask) >> RegisterWdtconfig5FieldWdtstg3holdShift)
}

// SetWdtstg3hold Stage 3 timeout value, in MWDT clock cycles.
func (r *RegisterWdtconfig5Type) SetWdtstg3hold(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig5FieldWdtstg3holdMask)|(uint32(value)<<RegisterWdtconfig5FieldWdtstg3holdShift))
}

// RegisterWdtfeedType Write to feed the watchdog timer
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

// SetWdtfeed Write any value to feed the MWDT.
func (r *RegisterWdtfeedType) SetWdtfeed(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtfeedFieldWdtfeedMask)|(uint32(value)<<RegisterWdtfeedFieldWdtfeedShift))
}

// RegisterWdtwprotectType Watchdog write protect register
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

// GetWdtwkey If the register contains a different value than its reset value, write protection is enabled.
func (r *RegisterWdtwprotectType) GetWdtwkey() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWdtwprotectFieldWdtwkeyMask) >> RegisterWdtwprotectFieldWdtwkeyShift)
}

// SetWdtwkey If the register contains a different value than its reset value, write protection is enabled.
func (r *RegisterWdtwprotectType) SetWdtwkey(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtwprotectFieldWdtwkeyMask)|(uint32(value)<<RegisterWdtwprotectFieldWdtwkeyShift))
}

// RegisterRtccalicfgType RTC calibration configuration register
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

// GetRtccalistartcycling When set, periodic calibration is enabled.
func (r *RegisterRtccalicfgType) GetRtccalistartcycling() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtccalicfgFieldRtccalistartcyclingMask) != 0
}

// SetRtccalistartcycling When set, periodic calibration is enabled.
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

// GetRtccaliclksel Used to select the clock to be calibrated. 0: RTC_CLK. 1: RTC20M_D256_CLK. 2: XTAL32K_CLK.
func (r *RegisterRtccalicfgType) GetRtccaliclksel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRtccalicfgFieldRtccaliclkselMask) >> RegisterRtccalicfgFieldRtccaliclkselShift)
}

// SetRtccaliclksel Used to select the clock to be calibrated. 0: RTC_CLK. 1: RTC20M_D256_CLK. 2: XTAL32K_CLK.
func (r *RegisterRtccalicfgType) SetRtccaliclksel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtccalicfgFieldRtccaliclkselMask)|(uint32(value)<<RegisterRtccalicfgFieldRtccaliclkselShift))
}

const (
	RegisterRtccalicfgFieldRtccalirdyShift = 15
	RegisterRtccalicfgFieldRtccalirdyMask  = 0x8000
)

// GetRtccalirdy Set this bit to mark the completion of calibration.
func (r *RegisterRtccalicfgType) GetRtccalirdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtccalicfgFieldRtccalirdyMask) != 0
}

const (
	RegisterRtccalicfgFieldRtccalimaxShift = 16
	RegisterRtccalicfgFieldRtccalimaxMask  = 0x7fff0000
)

// GetRtccalimax Calibration time, in cycles of the clock to be calibrated.
func (r *RegisterRtccalicfgType) GetRtccalimax() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRtccalicfgFieldRtccalimaxMask) >> RegisterRtccalicfgFieldRtccalimaxShift)
}

// SetRtccalimax Calibration time, in cycles of the clock to be calibrated.
func (r *RegisterRtccalicfgType) SetRtccalimax(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtccalicfgFieldRtccalimaxMask)|(uint32(value)<<RegisterRtccalicfgFieldRtccalimaxShift))
}

const (
	RegisterRtccalicfgFieldRtccalistartShift = 31
	RegisterRtccalicfgFieldRtccalistartMask  = 0x80000000
)

// GetRtccalistart Set this bit to starts calibration.
func (r *RegisterRtccalicfgType) GetRtccalistart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtccalicfgFieldRtccalistartMask) != 0
}

// SetRtccalistart Set this bit to starts calibration.
func (r *RegisterRtccalicfgType) SetRtccalistart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRtccalicfgFieldRtccalistartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRtccalicfgFieldRtccalistartMask)
	}
}

// RegisterRtccalicfg1Type RTC calibration configuration register 1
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
	RegisterRtccalicfg1FieldRtccalicyclingdatavldShift = 0
	RegisterRtccalicfg1FieldRtccalicyclingdatavldMask  = 0x1
)

// GetRtccalicyclingdatavld Periodic calibration valid signal.
func (r *RegisterRtccalicfg1Type) GetRtccalicyclingdatavld() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtccalicfg1FieldRtccalicyclingdatavldMask) != 0
}

const (
	RegisterRtccalicfg1FieldRtccalivalueShift = 7
	RegisterRtccalicfg1FieldRtccalivalueMask  = 0xffffff80
)

// GetRtccalivalue Calibration value when cycles of clock to be calibrated reach TIMG_RTC_CALI_MAX, in unit of XTAL_CLK clock cycles.
func (r *RegisterRtccalicfg1Type) GetRtccalivalue() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRtccalicfg1FieldRtccalivalueMask) >> RegisterRtccalicfg1FieldRtccalivalueShift)
}

// RegisterLactconfigType LACT configuration register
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
	RegisterLactconfigFieldLactusereftickShift = 6
	RegisterLactconfigFieldLactusereftickMask  = 0x40
)

// GetLactusereftick Reserved.
func (r *RegisterLactconfigType) GetLactusereftick() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLactconfigFieldLactusereftickMask) != 0
}

// SetLactusereftick Reserved.
func (r *RegisterLactconfigType) SetLactusereftick(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLactconfigFieldLactusereftickMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLactconfigFieldLactusereftickMask)
	}
}

const (
	RegisterLactconfigFieldLactrtconlyShift = 7
	RegisterLactconfigFieldLactrtconlyMask  = 0x80
)

// GetLactrtconly Reserved.
func (r *RegisterLactconfigType) GetLactrtconly() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLactconfigFieldLactrtconlyMask) != 0
}

// SetLactrtconly Reserved.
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

// GetLactcpsten Reserved.
func (r *RegisterLactconfigType) GetLactcpsten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLactconfigFieldLactcpstenMask) != 0
}

// SetLactcpsten Reserved.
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

// GetLactlacen Reserved.
func (r *RegisterLactconfigType) GetLactlacen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLactconfigFieldLactlacenMask) != 0
}

// SetLactlacen Reserved.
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

// GetLactalarmen Reserved.
func (r *RegisterLactconfigType) GetLactalarmen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLactconfigFieldLactalarmenMask) != 0
}

// SetLactalarmen Reserved.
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

// GetLactlevelinten Reserved.
func (r *RegisterLactconfigType) GetLactlevelinten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLactconfigFieldLactlevelintenMask) != 0
}

// SetLactlevelinten Reserved.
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

// GetLactedgeinten Reserved.
func (r *RegisterLactconfigType) GetLactedgeinten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLactconfigFieldLactedgeintenMask) != 0
}

// SetLactedgeinten Reserved.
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

// GetLactdivider Reserved.
func (r *RegisterLactconfigType) GetLactdivider() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLactconfigFieldLactdividerMask) >> RegisterLactconfigFieldLactdividerShift)
}

// SetLactdivider Reserved.
func (r *RegisterLactconfigType) SetLactdivider(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLactconfigFieldLactdividerMask)|(uint32(value)<<RegisterLactconfigFieldLactdividerShift))
}

const (
	RegisterLactconfigFieldLactautoreloadShift = 29
	RegisterLactconfigFieldLactautoreloadMask  = 0x20000000
)

// GetLactautoreload Reserved.
func (r *RegisterLactconfigType) GetLactautoreload() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLactconfigFieldLactautoreloadMask) != 0
}

// SetLactautoreload Reserved.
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

// GetLactincrease Reserved.
func (r *RegisterLactconfigType) GetLactincrease() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLactconfigFieldLactincreaseMask) != 0
}

// SetLactincrease Reserved.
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

// GetLacten Reserved.
func (r *RegisterLactconfigType) GetLacten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLactconfigFieldLactenMask) != 0
}

// SetLacten Reserved.
func (r *RegisterLactconfigType) SetLacten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLactconfigFieldLactenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLactconfigFieldLactenMask)
	}
}

// RegisterLactrtcType LACT RTC register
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

// GetLactrtcsteplen Reserved.
func (r *RegisterLactrtcType) GetLactrtcsteplen() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLactrtcFieldLactrtcsteplenMask) >> RegisterLactrtcFieldLactrtcsteplenShift)
}

// SetLactrtcsteplen Reserved.
func (r *RegisterLactrtcType) SetLactrtcsteplen(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLactrtcFieldLactrtcsteplenMask)|(uint32(value)<<RegisterLactrtcFieldLactrtcsteplenShift))
}

// RegisterLactloType LACT low register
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

// GetLactlo Reserved.
func (r *RegisterLactloType) GetLactlo() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLactloFieldLactloMask) >> RegisterLactloFieldLactloShift)
}

// RegisterLacthiType LACT high register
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

// GetLacthi Reserved.
func (r *RegisterLacthiType) GetLacthi() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLacthiFieldLacthiMask) >> RegisterLacthiFieldLacthiShift)
}

// RegisterLactupdateType LACT update register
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

// SetLactupdate Reserved.
func (r *RegisterLactupdateType) SetLactupdate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLactupdateFieldLactupdateMask)|(uint32(value)<<RegisterLactupdateFieldLactupdateShift))
}

// RegisterLactalarmloType LACT alarm low register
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

// GetLactalarmlo Reserved.
func (r *RegisterLactalarmloType) GetLactalarmlo() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLactalarmloFieldLactalarmloMask) >> RegisterLactalarmloFieldLactalarmloShift)
}

// SetLactalarmlo Reserved.
func (r *RegisterLactalarmloType) SetLactalarmlo(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLactalarmloFieldLactalarmloMask)|(uint32(value)<<RegisterLactalarmloFieldLactalarmloShift))
}

// RegisterLactalarmhiType LACT alarm high register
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

// GetLactalarmhi Reserved.
func (r *RegisterLactalarmhiType) GetLactalarmhi() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLactalarmhiFieldLactalarmhiMask) >> RegisterLactalarmhiFieldLactalarmhiShift)
}

// SetLactalarmhi Reserved.
func (r *RegisterLactalarmhiType) SetLactalarmhi(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLactalarmhiFieldLactalarmhiMask)|(uint32(value)<<RegisterLactalarmhiFieldLactalarmhiShift))
}

// RegisterLactloadloType LACT load low register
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

// GetLactloadlo Reserved.
func (r *RegisterLactloadloType) GetLactloadlo() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLactloadloFieldLactloadloMask) >> RegisterLactloadloFieldLactloadloShift)
}

// SetLactloadlo Reserved.
func (r *RegisterLactloadloType) SetLactloadlo(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLactloadloFieldLactloadloMask)|(uint32(value)<<RegisterLactloadloFieldLactloadloShift))
}

// RegisterLactloadhiType Timer LACT load high register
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

// GetLactloadhi Reserved.
func (r *RegisterLactloadhiType) GetLactloadhi() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLactloadhiFieldLactloadhiMask) >> RegisterLactloadhiFieldLactloadhiShift)
}

// SetLactloadhi Reserved.
func (r *RegisterLactloadhiType) SetLactloadhi(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLactloadhiFieldLactloadhiMask)|(uint32(value)<<RegisterLactloadhiFieldLactloadhiShift))
}

// RegisterLactloadType Timer LACT load register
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

// SetLactload Reserved.
func (r *RegisterLactloadType) SetLactload(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLactloadFieldLactloadMask)|(uint32(value)<<RegisterLactloadFieldLactloadShift))
}

// RegisterIntenatimersType Interrupt enable bits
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

// GetT0intena The interrupt enable bit for the TIMG_T0_INT interrupt.
func (r *RegisterIntenatimersType) GetT0intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenatimersFieldT0intenaMask) != 0
}

// SetT0intena The interrupt enable bit for the TIMG_T0_INT interrupt.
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

// GetT1intena The interrupt enable bit for the TIMG_T1_INT interrupt.
func (r *RegisterIntenatimersType) GetT1intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenatimersFieldT1intenaMask) != 0
}

// SetT1intena The interrupt enable bit for the TIMG_T1_INT interrupt.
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

// GetWdtintena The interrupt enable bit for the TIMG_WDT_INT interrupt.
func (r *RegisterIntenatimersType) GetWdtintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenatimersFieldWdtintenaMask) != 0
}

// SetWdtintena The interrupt enable bit for the TIMG_WDT_INT interrupt.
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

// GetLactintena The interrupt enable bit for the TIMG_LACT_INT interrupt.
func (r *RegisterIntenatimersType) GetLactintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenatimersFieldLactintenaMask) != 0
}

// SetLactintena The interrupt enable bit for the TIMG_LACT_INT interrupt.
func (r *RegisterIntenatimersType) SetLactintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenatimersFieldLactintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenatimersFieldLactintenaMask)
	}
}

// RegisterIntrawtimersType Raw interrupt status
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

// GetT0intraw The raw interrupt status bit for the TIMG_T0_INT interrupt.
func (r *RegisterIntrawtimersType) GetT0intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawtimersFieldT0intrawMask) != 0
}

const (
	RegisterIntrawtimersFieldT1intrawShift = 1
	RegisterIntrawtimersFieldT1intrawMask  = 0x2
)

// GetT1intraw The raw interrupt status bit for the TIMG_T1_INT interrupt.
func (r *RegisterIntrawtimersType) GetT1intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawtimersFieldT1intrawMask) != 0
}

const (
	RegisterIntrawtimersFieldWdtintrawShift = 2
	RegisterIntrawtimersFieldWdtintrawMask  = 0x4
)

// GetWdtintraw The raw interrupt status bit for the TIMG_WDT_INT interrupt.
func (r *RegisterIntrawtimersType) GetWdtintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawtimersFieldWdtintrawMask) != 0
}

const (
	RegisterIntrawtimersFieldLactintrawShift = 3
	RegisterIntrawtimersFieldLactintrawMask  = 0x8
)

// GetLactintraw The raw interrupt status bit for the TIMG_LACT_INT interrupt.
func (r *RegisterIntrawtimersType) GetLactintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawtimersFieldLactintrawMask) != 0
}

// RegisterIntsttimersType Masked interrupt status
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

// GetT0intst The masked interrupt status bit for the TIMG_T0_INT interrupt.
func (r *RegisterIntsttimersType) GetT0intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsttimersFieldT0intstMask) != 0
}

const (
	RegisterIntsttimersFieldT1intstShift = 1
	RegisterIntsttimersFieldT1intstMask  = 0x2
)

// GetT1intst The masked interrupt status bit for the TIMG_T1_INT interrupt.
func (r *RegisterIntsttimersType) GetT1intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsttimersFieldT1intstMask) != 0
}

const (
	RegisterIntsttimersFieldWdtintstShift = 2
	RegisterIntsttimersFieldWdtintstMask  = 0x4
)

// GetWdtintst The masked interrupt status bit for the TIMG_WDT_INT interrupt.
func (r *RegisterIntsttimersType) GetWdtintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsttimersFieldWdtintstMask) != 0
}

const (
	RegisterIntsttimersFieldLactintstShift = 3
	RegisterIntsttimersFieldLactintstMask  = 0x8
)

// GetLactintst The masked interrupt status bit for the TIMG_LACT_INT interrupt.
func (r *RegisterIntsttimersType) GetLactintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsttimersFieldLactintstMask) != 0
}

// RegisterIntclrtimersType Interrupt clear bits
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

// SetT0intclr Set this bit to clear the TIMG_T0_INT interrupt.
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

// SetT1intclr Set this bit to clear the TIMG_T1_INT interrupt.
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

// SetWdtintclr Set this bit to clear the TIMG_WDT_INT interrupt.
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

// SetLactintclr Set this bit to clear the TIMG_LACT_INT interrupt.
func (r *RegisterIntclrtimersType) SetLactintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrtimersFieldLactintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrtimersFieldLactintclrMask)
	}
}

// RegisterRtccalicfg2Type Timer group calibration register
type RegisterRtccalicfg2Type uint32

func (r *RegisterRtccalicfg2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRtccalicfg2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRtccalicfg2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRtccalicfg2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRtccalicfg2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRtccalicfg2FieldRtccalitimeoutShift = 0
	RegisterRtccalicfg2FieldRtccalitimeoutMask  = 0x1
)

// GetRtccalitimeout RTC calibration timeout indicator
func (r *RegisterRtccalicfg2Type) GetRtccalitimeout() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtccalicfg2FieldRtccalitimeoutMask) != 0
}

const (
	RegisterRtccalicfg2FieldRtccalitimeoutrstcntShift = 3
	RegisterRtccalicfg2FieldRtccalitimeoutrstcntMask  = 0x78
)

// GetRtccalitimeoutrstcnt Cycles that release calibration timeout reset
func (r *RegisterRtccalicfg2Type) GetRtccalitimeoutrstcnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRtccalicfg2FieldRtccalitimeoutrstcntMask) >> RegisterRtccalicfg2FieldRtccalitimeoutrstcntShift)
}

// SetRtccalitimeoutrstcnt Cycles that release calibration timeout reset
func (r *RegisterRtccalicfg2Type) SetRtccalitimeoutrstcnt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtccalicfg2FieldRtccalitimeoutrstcntMask)|(uint32(value)<<RegisterRtccalicfg2FieldRtccalitimeoutrstcntShift))
}

const (
	RegisterRtccalicfg2FieldRtccalitimeoutthresShift = 7
	RegisterRtccalicfg2FieldRtccalitimeoutthresMask  = 0xffffff80
)

// GetRtccalitimeoutthres Threshold value for the RTC calibration timer. If the calibration timer's value exceeds this threshold, a timeout is triggered.
func (r *RegisterRtccalicfg2Type) GetRtccalitimeoutthres() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRtccalicfg2FieldRtccalitimeoutthresMask) >> RegisterRtccalicfg2FieldRtccalitimeoutthresShift)
}

// SetRtccalitimeoutthres Threshold value for the RTC calibration timer. If the calibration timer's value exceeds this threshold, a timeout is triggered.
func (r *RegisterRtccalicfg2Type) SetRtccalitimeoutthres(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtccalicfg2FieldRtccalitimeoutthresMask)|(uint32(value)<<RegisterRtccalicfg2FieldRtccalitimeoutthresShift))
}

// RegisterTimersdateType Version control register
type RegisterTimersdateType uint32

func (r *RegisterTimersdateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimersdateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimersdateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimersdateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimersdateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimersdateFieldTimersdateShift = 0
	RegisterTimersdateFieldTimersdateMask  = 0xfffffff
)

// GetTimersdate Version control register.
func (r *RegisterTimersdateType) GetTimersdate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTimersdateFieldTimersdateMask) >> RegisterTimersdateFieldTimersdateShift)
}

// SetTimersdate Version control register.
func (r *RegisterTimersdateType) SetTimersdate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimersdateFieldTimersdateMask)|(uint32(value)<<RegisterTimersdateFieldTimersdateShift))
}

// RegisterRegclkType Timer group clock gate register
type RegisterRegclkType uint32

func (r *RegisterRegclkType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRegclkType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRegclkType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRegclkType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRegclkType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRegclkFieldClkenShift = 31
	RegisterRegclkFieldClkenMask  = 0x80000000
)

// GetClken Register clock gate signal. 1: Registers can be read and written to by software. 0: Registers can not be read or written to by software.
func (r *RegisterRegclkType) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegclkFieldClkenMask) != 0
}

// SetClken Register clock gate signal. 1: Registers can be read and written to by software. 0: Registers can not be read or written to by software.
func (r *RegisterRegclkType) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegclkFieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegclkFieldClkenMask)
	}
}
