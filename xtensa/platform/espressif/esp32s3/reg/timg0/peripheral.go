//go:build xtensa && lx7 && atomics && (esp32s3 || esp32s3qemu)

package timg0

import (
	"unsafe"
	"volatile"
)

var (
	Timg0 = (*_timg0)(unsafe.Pointer(uintptr(0x6001f000)))
	Timg1 = (*_timg0)(unsafe.Pointer(uintptr(0x60020000)))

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
	Intenatimers RegisterIntenatimersType
	Intrawtimers RegisterIntrawtimersType
	Intsttimers  RegisterIntsttimersType
	Intclrtimers RegisterIntclrtimersType
	Rtccalicfg2  RegisterRtccalicfg2Type
	_            [116]byte
	Ntimersdate  RegisterNtimersdateType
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

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterTconfigType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffe200)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterTconfigType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffe200)&^mask)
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
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffe000)|RegisterTconfigFieldUsextalMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffe000)&^RegisterTconfigFieldUsextalMask)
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
//
// SetAlarmen sets the field, leaving the other action fields of the register as they are.
func (r *RegisterTconfigType) SetAlarmen() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffe200)|RegisterTconfigFieldAlarmenMask)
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
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xe0000200)|(uint32(value)<<RegisterTconfigFieldDividerShift))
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
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xdfffe200)|RegisterTconfigFieldAutoreloadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xdfffe200)&^RegisterTconfigFieldAutoreloadMask)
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
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xbfffe200)|RegisterTconfigFieldIncreaseMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xbfffe200)&^RegisterTconfigFieldIncreaseMask)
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
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fffe200)|RegisterTconfigFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fffe200)&^RegisterTconfigFieldEnMask)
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

// RegisterThiType Timer %s current value, high 22 bits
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
	RegisterThiFieldHiMask  = 0x3fffff
)

// GetHi After writing to TIMG_T%sUPDATE_REG, the high 22 bits of the time-base counter of timer %s can be read here.
func (r *RegisterThiType) GetHi() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterThiFieldHiMask) >> RegisterThiFieldHiShift)
}

// RegisterTupdateType Write to copy current timer value to TIMGn_T%s_(LO/HI)_REG
type RegisterTupdateType uint32

func (r *RegisterTupdateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTupdateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterTupdateType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterTupdateType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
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
//
// SetUpdate sets the field, leaving the other action fields of the register as they are.
func (r *RegisterTupdateType) SetUpdate() {
	volatile.StoreUint32((*uint32)(r), RegisterTupdateFieldUpdateMask)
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
	RegisterTalarmhiFieldAlarmhiMask  = 0x3fffff
)

// GetAlarmhi Timer %s alarm trigger time-base counter value, high 22 bits.
func (r *RegisterTalarmhiType) GetAlarmhi() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTalarmhiFieldAlarmhiMask) >> RegisterTalarmhiFieldAlarmhiShift)
}

// SetAlarmhi Timer %s alarm trigger time-base counter value, high 22 bits.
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

// GetLoadlo Low 32 bits of the value that a reload will load onto timer %s time-base Counter.
func (r *RegisterTloadloType) GetLoadlo() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTloadloFieldLoadloMask) >> RegisterTloadloFieldLoadloShift)
}

// SetLoadlo Low 32 bits of the value that a reload will load onto timer %s time-base Counter.
func (r *RegisterTloadloType) SetLoadlo(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTloadloFieldLoadloMask)|(uint32(value)<<RegisterTloadloFieldLoadloShift))
}

// RegisterTloadhiType Timer %s reload value, high 22 bits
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
	RegisterTloadhiFieldLoadhiMask  = 0x3fffff
)

// GetLoadhi High 22 bits of the value that a reload will load onto timer %s time-base counter.
func (r *RegisterTloadhiType) GetLoadhi() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTloadhiFieldLoadhiMask) >> RegisterTloadhiFieldLoadhiShift)
}

// SetLoadhi High 22 bits of the value that a reload will load onto timer %s time-base counter.
func (r *RegisterTloadhiType) SetLoadhi(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTloadhiFieldLoadhiMask)|(uint32(value)<<RegisterTloadhiFieldLoadhiShift))
}

// RegisterTloadType Write to reload timer from TIMG_T%s_(LOADLOLOADHI)_REG
type RegisterTloadType uint32

func (r *RegisterTloadType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTloadType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterTloadType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterTloadType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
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
//
// SetLoad sets the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterTloadType) SetLoad(bits uint32) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterTloadFieldLoadShift) & RegisterTloadFieldLoadMask))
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

// GetWdtappcpureseten Reserved
func (r *RegisterWdtconfig0Type) GetWdtappcpureseten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtappcpuresetenMask) != 0
}

// SetWdtappcpureseten Reserved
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

// GetWdtsysresetlength System reset signal length selection. 0: 100 ns, 1: 200 ns, 2: 300 ns, 3: 400 ns, 4: 500 ns, 5: 800 ns, 6: 1.6 us, 7: 3.2 us.
func (r *RegisterWdtconfig0Type) GetWdtsysresetlength() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtsysresetlengthMask) >> RegisterWdtconfig0FieldWdtsysresetlengthShift)
}

// SetWdtsysresetlength System reset signal length selection. 0: 100 ns, 1: 200 ns, 2: 300 ns, 3: 400 ns, 4: 500 ns, 5: 800 ns, 6: 1.6 us, 7: 3.2 us.
func (r *RegisterWdtconfig0Type) SetWdtsysresetlength(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtsysresetlengthMask)|(uint32(value)<<RegisterWdtconfig0FieldWdtsysresetlengthShift))
}

const (
	RegisterWdtconfig0FieldWdtcpuresetlengthShift = 18
	RegisterWdtconfig0FieldWdtcpuresetlengthMask  = 0x1c0000
)

// GetWdtcpuresetlength CPU reset signal length selection. 0: 100 ns, 1: 200 ns, 2: 300 ns, 3: 400 ns, 4: 500 ns, 5: 800 ns, 6: 1.6 us, 7: 3.2 us.
func (r *RegisterWdtconfig0Type) GetWdtcpuresetlength() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtcpuresetlengthMask) >> RegisterWdtconfig0FieldWdtcpuresetlengthShift)
}

// SetWdtcpuresetlength CPU reset signal length selection. 0: 100 ns, 1: 200 ns, 2: 300 ns, 3: 400 ns, 4: 500 ns, 5: 800 ns, 6: 1.6 us, 7: 3.2 us.
func (r *RegisterWdtconfig0Type) SetWdtcpuresetlength(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtcpuresetlengthMask)|(uint32(value)<<RegisterWdtconfig0FieldWdtcpuresetlengthShift))
}

const (
	RegisterWdtconfig0FieldWdtstg3Shift = 23
	RegisterWdtconfig0FieldWdtstg3Mask  = 0x1800000
)

// GetWdtstg3 Stage 3 configuration. 0: off, 1: interrupt, 2: reset CPU, 3: reset system.
func (r *RegisterWdtconfig0Type) GetWdtstg3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtstg3Mask) >> RegisterWdtconfig0FieldWdtstg3Shift)
}

// SetWdtstg3 Stage 3 configuration. 0: off, 1: interrupt, 2: reset CPU, 3: reset system.
func (r *RegisterWdtconfig0Type) SetWdtstg3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtstg3Mask)|(uint32(value)<<RegisterWdtconfig0FieldWdtstg3Shift))
}

const (
	RegisterWdtconfig0FieldWdtstg2Shift = 25
	RegisterWdtconfig0FieldWdtstg2Mask  = 0x6000000
)

// GetWdtstg2 Stage 2 configuration. 0: off, 1: interrupt, 2: reset CPU, 3: reset system.
func (r *RegisterWdtconfig0Type) GetWdtstg2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtstg2Mask) >> RegisterWdtconfig0FieldWdtstg2Shift)
}

// SetWdtstg2 Stage 2 configuration. 0: off, 1: interrupt, 2: reset CPU, 3: reset system.
func (r *RegisterWdtconfig0Type) SetWdtstg2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtstg2Mask)|(uint32(value)<<RegisterWdtconfig0FieldWdtstg2Shift))
}

const (
	RegisterWdtconfig0FieldWdtstg1Shift = 27
	RegisterWdtconfig0FieldWdtstg1Mask  = 0x18000000
)

// GetWdtstg1 Stage 1 configuration. 0: off, 1: interrupt, 2: reset CPU, 3: reset system.
func (r *RegisterWdtconfig0Type) GetWdtstg1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtstg1Mask) >> RegisterWdtconfig0FieldWdtstg1Shift)
}

// SetWdtstg1 Stage 1 configuration. 0: off, 1: interrupt, 2: reset CPU, 3: reset system.
func (r *RegisterWdtconfig0Type) SetWdtstg1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtstg1Mask)|(uint32(value)<<RegisterWdtconfig0FieldWdtstg1Shift))
}

const (
	RegisterWdtconfig0FieldWdtstg0Shift = 29
	RegisterWdtconfig0FieldWdtstg0Mask  = 0x60000000
)

// GetWdtstg0 Stage 0 configuration. 0: off, 1: interrupt, 2: reset CPU, 3: reset system.
func (r *RegisterWdtconfig0Type) GetWdtstg0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtstg0Mask) >> RegisterWdtconfig0FieldWdtstg0Shift)
}

// SetWdtstg0 Stage 0 configuration. 0: off, 1: interrupt, 2: reset CPU, 3: reset system.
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

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterWdtfeedType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterWdtfeedType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterWdtfeedType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWdtfeedFieldWdtfeedShift = 0
	RegisterWdtfeedFieldWdtfeedMask  = 0xffffffff
)

// SetWdtfeed Write any value to feed the MWDT. (WO)
//
// SetWdtfeed sets the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterWdtfeedType) SetWdtfeed(bits uint32) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterWdtfeedFieldWdtfeedShift) & RegisterWdtfeedFieldWdtfeedMask))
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

// RegisterRtccalicfgType RTC calibration configure register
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

// GetRtccalistartcycling Reserved
func (r *RegisterRtccalicfgType) GetRtccalistartcycling() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtccalicfgFieldRtccalistartcyclingMask) != 0
}

// SetRtccalistartcycling Reserved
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

// GetRtccaliclksel 0:rtc slow clock. 1:clk_80m. 2:xtal_32k.
func (r *RegisterRtccalicfgType) GetRtccaliclksel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRtccalicfgFieldRtccaliclkselMask) >> RegisterRtccalicfgFieldRtccaliclkselShift)
}

// SetRtccaliclksel 0:rtc slow clock. 1:clk_80m. 2:xtal_32k.
func (r *RegisterRtccalicfgType) SetRtccaliclksel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtccalicfgFieldRtccaliclkselMask)|(uint32(value)<<RegisterRtccalicfgFieldRtccaliclkselShift))
}

const (
	RegisterRtccalicfgFieldRtccalirdyShift = 15
	RegisterRtccalicfgFieldRtccalirdyMask  = 0x8000
)

// GetRtccalirdy Reserved
func (r *RegisterRtccalicfgType) GetRtccalirdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtccalicfgFieldRtccalirdyMask) != 0
}

const (
	RegisterRtccalicfgFieldRtccalimaxShift = 16
	RegisterRtccalicfgFieldRtccalimaxMask  = 0x7fff0000
)

// GetRtccalimax Reserved
func (r *RegisterRtccalicfgType) GetRtccalimax() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRtccalicfgFieldRtccalimaxMask) >> RegisterRtccalicfgFieldRtccalimaxShift)
}

// SetRtccalimax Reserved
func (r *RegisterRtccalicfgType) SetRtccalimax(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtccalicfgFieldRtccalimaxMask)|(uint32(value)<<RegisterRtccalicfgFieldRtccalimaxShift))
}

const (
	RegisterRtccalicfgFieldRtccalistartShift = 31
	RegisterRtccalicfgFieldRtccalistartMask  = 0x80000000
)

// GetRtccalistart Reserved
func (r *RegisterRtccalicfgType) GetRtccalistart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtccalicfgFieldRtccalistartMask) != 0
}

// SetRtccalistart Reserved
func (r *RegisterRtccalicfgType) SetRtccalistart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRtccalicfgFieldRtccalistartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRtccalicfgFieldRtccalistartMask)
	}
}

// RegisterRtccalicfg1Type RTC calibration configure1 register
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

// GetRtccalicyclingdatavld Reserved
func (r *RegisterRtccalicfg1Type) GetRtccalicyclingdatavld() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtccalicfg1FieldRtccalicyclingdatavldMask) != 0
}

const (
	RegisterRtccalicfg1FieldRtccalivalueShift = 7
	RegisterRtccalicfg1FieldRtccalivalueMask  = 0xffffff80
)

// GetRtccalivalue Reserved
func (r *RegisterRtccalicfg1Type) GetRtccalivalue() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRtccalicfg1FieldRtccalivalueMask) >> RegisterRtccalicfg1FieldRtccalivalueShift)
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

// RegisterIntrawtimersType Raw interrupt status
type RegisterIntrawtimersType uint32

func (r *RegisterIntrawtimersType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntrawtimersType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntrawtimersType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntrawtimersType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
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

// ClearT0intraw The raw interrupt status bit for the TIMG_T0_INT interrupt.
//
// ClearT0intraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawtimersType) ClearT0intraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawtimersFieldT0intrawMask)
}

const (
	RegisterIntrawtimersFieldT1intrawShift = 1
	RegisterIntrawtimersFieldT1intrawMask  = 0x2
)

// GetT1intraw The raw interrupt status bit for the TIMG_T1_INT interrupt.
func (r *RegisterIntrawtimersType) GetT1intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawtimersFieldT1intrawMask) != 0
}

// ClearT1intraw The raw interrupt status bit for the TIMG_T1_INT interrupt.
//
// ClearT1intraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawtimersType) ClearT1intraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawtimersFieldT1intrawMask)
}

const (
	RegisterIntrawtimersFieldWdtintrawShift = 2
	RegisterIntrawtimersFieldWdtintrawMask  = 0x4
)

// GetWdtintraw The raw interrupt status bit for the TIMG_WDT_INT interrupt.
func (r *RegisterIntrawtimersType) GetWdtintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawtimersFieldWdtintrawMask) != 0
}

// ClearWdtintraw The raw interrupt status bit for the TIMG_WDT_INT interrupt.
//
// ClearWdtintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawtimersType) ClearWdtintraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawtimersFieldWdtintrawMask)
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

// RegisterIntclrtimersType Interrupt clear bits
type RegisterIntclrtimersType uint32

func (r *RegisterIntclrtimersType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntclrtimersType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntclrtimersType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntclrtimersType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterIntclrtimersType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntclrtimersFieldT0intclrShift = 0
	RegisterIntclrtimersFieldT0intclrMask  = 0x1
)

// ClearT0intclr Set this bit to clear the TIMG_T0_INT interrupt.
//
// ClearT0intclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrtimersType) ClearT0intclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrtimersFieldT0intclrMask)
}

const (
	RegisterIntclrtimersFieldT1intclrShift = 1
	RegisterIntclrtimersFieldT1intclrMask  = 0x2
)

// ClearT1intclr Set this bit to clear the TIMG_T1_INT interrupt.
//
// ClearT1intclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrtimersType) ClearT1intclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrtimersFieldT1intclrMask)
}

const (
	RegisterIntclrtimersFieldWdtintclrShift = 2
	RegisterIntclrtimersFieldWdtintclrMask  = 0x4
)

// ClearWdtintclr Set this bit to clear the TIMG_WDT_INT interrupt.
//
// ClearWdtintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrtimersType) ClearWdtintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrtimersFieldWdtintclrMask)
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

// RegisterNtimersdateType Timer version control register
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

// GetNtimersdate Timer version control register
func (r *RegisterNtimersdateType) GetNtimersdate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterNtimersdateFieldNtimersdateMask) >> RegisterNtimersdateFieldNtimersdateShift)
}

// SetNtimersdate Timer version control register
func (r *RegisterNtimersdateType) SetNtimersdate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNtimersdateFieldNtimersdateMask)|(uint32(value)<<RegisterNtimersdateFieldNtimersdateShift))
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

// GetClken Register clock gate signal. 1: The clock for software to read and write registers is always on. 0: The clock for software to read and write registers only exits when the operation happens.
func (r *RegisterRegclkType) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegclkFieldClkenMask) != 0
}

// SetClken Register clock gate signal. 1: The clock for software to read and write registers is always on. 0: The clock for software to read and write registers only exits when the operation happens.
func (r *RegisterRegclkType) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegclkFieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegclkFieldClkenMask)
	}
}
