//go:build riscv && rv32 && rv32imc && esp32c3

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
	T0config     RegisterT0configType
	T0lo         RegisterT0loType
	T0hi         RegisterT0hiType
	T0update     RegisterT0updateType
	T0alarmlo    RegisterT0alarmloType
	T0alarmhi    RegisterT0alarmhiType
	T0loadlo     RegisterT0loadloType
	T0loadhi     RegisterT0loadhiType
	T0load       RegisterT0loadType
	_            [36]byte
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
	Ntimgdate    RegisterNtimgdateType
	Regclk       RegisterRegclkType
}

// RegisterT0configType TIMG_T0CONFIG_REG.
type RegisterT0configType uint32

func (r *RegisterT0configType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterT0configType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterT0configType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffe200)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterT0configType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffe200)&^mask)
}

func (r *RegisterT0configType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterT0configFieldUsextalShift = 9
	RegisterT0configFieldUsextalMask  = 0x200
)

// GetUsextal reg_t0_use_xtal.
func (r *RegisterT0configType) GetUsextal() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterT0configFieldUsextalMask) != 0
}

// SetUsextal reg_t0_use_xtal.
func (r *RegisterT0configType) SetUsextal(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffe000)|RegisterT0configFieldUsextalMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffe000)&^RegisterT0configFieldUsextalMask)
	}
}

const (
	RegisterT0configFieldAlarmenShift = 10
	RegisterT0configFieldAlarmenMask  = 0x400
)

// GetAlarmen reg_t0_alarm_en.
func (r *RegisterT0configType) GetAlarmen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterT0configFieldAlarmenMask) != 0
}

// SetAlarmen reg_t0_alarm_en.
//
// SetAlarmen sets the field, leaving the other action fields of the register as they are.
func (r *RegisterT0configType) SetAlarmen() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffe200)|RegisterT0configFieldAlarmenMask)
}

const (
	RegisterT0configFieldDivcntrstShift = 12
	RegisterT0configFieldDivcntrstMask  = 0x1000
)

// SetDivcntrst reg_t0_divcnt_rst.
//
// SetDivcntrst sets the field, leaving the other action fields of the register as they are.
func (r *RegisterT0configType) SetDivcntrst() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffe200)|RegisterT0configFieldDivcntrstMask)
}

const (
	RegisterT0configFieldDividerShift = 13
	RegisterT0configFieldDividerMask  = 0x1fffe000
)

// GetDivider reg_t0_divider.
func (r *RegisterT0configType) GetDivider() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterT0configFieldDividerMask) >> RegisterT0configFieldDividerShift)
}

// SetDivider reg_t0_divider.
func (r *RegisterT0configType) SetDivider(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xe0000200)|(uint32(value)<<RegisterT0configFieldDividerShift))
}

const (
	RegisterT0configFieldAutoreloadShift = 29
	RegisterT0configFieldAutoreloadMask  = 0x20000000
)

// GetAutoreload reg_t0_autoreload.
func (r *RegisterT0configType) GetAutoreload() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterT0configFieldAutoreloadMask) != 0
}

// SetAutoreload reg_t0_autoreload.
func (r *RegisterT0configType) SetAutoreload(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xdfffe200)|RegisterT0configFieldAutoreloadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xdfffe200)&^RegisterT0configFieldAutoreloadMask)
	}
}

const (
	RegisterT0configFieldIncreaseShift = 30
	RegisterT0configFieldIncreaseMask  = 0x40000000
)

// GetIncrease reg_t0_increase.
func (r *RegisterT0configType) GetIncrease() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterT0configFieldIncreaseMask) != 0
}

// SetIncrease reg_t0_increase.
func (r *RegisterT0configType) SetIncrease(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xbfffe200)|RegisterT0configFieldIncreaseMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xbfffe200)&^RegisterT0configFieldIncreaseMask)
	}
}

const (
	RegisterT0configFieldEnShift = 31
	RegisterT0configFieldEnMask  = 0x80000000
)

// GetEn reg_t0_en.
func (r *RegisterT0configType) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterT0configFieldEnMask) != 0
}

// SetEn reg_t0_en.
func (r *RegisterT0configType) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fffe200)|RegisterT0configFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fffe200)&^RegisterT0configFieldEnMask)
	}
}

// RegisterT0loType TIMG_T0LO_REG.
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

// GetLo t0_lo
func (r *RegisterT0loType) GetLo() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterT0loFieldLoMask) >> RegisterT0loFieldLoShift)
}

// RegisterT0hiType TIMG_T0HI_REG.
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
	RegisterT0hiFieldHiMask  = 0x3fffff
)

// GetHi t0_hi
func (r *RegisterT0hiType) GetHi() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterT0hiFieldHiMask) >> RegisterT0hiFieldHiShift)
}

// RegisterT0updateType TIMG_T0UPDATE_REG.
type RegisterT0updateType uint32

func (r *RegisterT0updateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterT0updateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterT0updateType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterT0updateType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterT0updateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterT0updateFieldUpdateShift = 31
	RegisterT0updateFieldUpdateMask  = 0x80000000
)

// GetUpdate t0_update
func (r *RegisterT0updateType) GetUpdate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterT0updateFieldUpdateMask) != 0
}

// SetUpdate t0_update
//
// SetUpdate sets the field, leaving the other action fields of the register as they are.
func (r *RegisterT0updateType) SetUpdate() {
	volatile.StoreUint32((*uint32)(r), RegisterT0updateFieldUpdateMask)
}

// RegisterT0alarmloType TIMG_T0ALARMLO_REG.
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

// GetAlarmlo reg_t0_alarm_lo.
func (r *RegisterT0alarmloType) GetAlarmlo() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterT0alarmloFieldAlarmloMask) >> RegisterT0alarmloFieldAlarmloShift)
}

// SetAlarmlo reg_t0_alarm_lo.
func (r *RegisterT0alarmloType) SetAlarmlo(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterT0alarmloFieldAlarmloMask)|(uint32(value)<<RegisterT0alarmloFieldAlarmloShift))
}

// RegisterT0alarmhiType TIMG_T0ALARMHI_REG.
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
	RegisterT0alarmhiFieldAlarmhiMask  = 0x3fffff
)

// GetAlarmhi reg_t0_alarm_hi.
func (r *RegisterT0alarmhiType) GetAlarmhi() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterT0alarmhiFieldAlarmhiMask) >> RegisterT0alarmhiFieldAlarmhiShift)
}

// SetAlarmhi reg_t0_alarm_hi.
func (r *RegisterT0alarmhiType) SetAlarmhi(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterT0alarmhiFieldAlarmhiMask)|(uint32(value)<<RegisterT0alarmhiFieldAlarmhiShift))
}

// RegisterT0loadloType TIMG_T0LOADLO_REG.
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

// GetLoadlo reg_t0_load_lo.
func (r *RegisterT0loadloType) GetLoadlo() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterT0loadloFieldLoadloMask) >> RegisterT0loadloFieldLoadloShift)
}

// SetLoadlo reg_t0_load_lo.
func (r *RegisterT0loadloType) SetLoadlo(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterT0loadloFieldLoadloMask)|(uint32(value)<<RegisterT0loadloFieldLoadloShift))
}

// RegisterT0loadhiType TIMG_T0LOADHI_REG.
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
	RegisterT0loadhiFieldLoadhiMask  = 0x3fffff
)

// GetLoadhi reg_t0_load_hi.
func (r *RegisterT0loadhiType) GetLoadhi() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterT0loadhiFieldLoadhiMask) >> RegisterT0loadhiFieldLoadhiShift)
}

// SetLoadhi reg_t0_load_hi.
func (r *RegisterT0loadhiType) SetLoadhi(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterT0loadhiFieldLoadhiMask)|(uint32(value)<<RegisterT0loadhiFieldLoadhiShift))
}

// RegisterT0loadType TIMG_T0LOAD_REG.
type RegisterT0loadType uint32

func (r *RegisterT0loadType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterT0loadType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterT0loadType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterT0loadType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterT0loadType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterT0loadFieldLoadShift = 0
	RegisterT0loadFieldLoadMask  = 0xffffffff
)

// SetLoad t0_load
//
// SetLoad sets the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterT0loadType) SetLoad(bits uint32) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterT0loadFieldLoadShift) & RegisterT0loadFieldLoadMask))
}

// RegisterWdtconfig0Type TIMG_WDTCONFIG0_REG.
type RegisterWdtconfig0Type uint32

func (r *RegisterWdtconfig0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWdtconfig0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterWdtconfig0Type) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffbff000)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterWdtconfig0Type) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffbff000)&^mask)
}

func (r *RegisterWdtconfig0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWdtconfig0FieldWdtappcpuresetenShift = 12
	RegisterWdtconfig0FieldWdtappcpuresetenMask  = 0x1000
)

// GetWdtappcpureseten reg_wdt_appcpu_reset_en.
func (r *RegisterWdtconfig0Type) GetWdtappcpureseten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtappcpuresetenMask) != 0
}

// SetWdtappcpureseten reg_wdt_appcpu_reset_en.
func (r *RegisterWdtconfig0Type) SetWdtappcpureseten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffbfe000)|RegisterWdtconfig0FieldWdtappcpuresetenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffbfe000)&^RegisterWdtconfig0FieldWdtappcpuresetenMask)
	}
}

const (
	RegisterWdtconfig0FieldWdtprocpuresetenShift = 13
	RegisterWdtconfig0FieldWdtprocpuresetenMask  = 0x2000
)

// GetWdtprocpureseten reg_wdt_procpu_reset_en.
func (r *RegisterWdtconfig0Type) GetWdtprocpureseten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtprocpuresetenMask) != 0
}

// SetWdtprocpureseten reg_wdt_procpu_reset_en.
func (r *RegisterWdtconfig0Type) SetWdtprocpureseten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffbfd000)|RegisterWdtconfig0FieldWdtprocpuresetenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffbfd000)&^RegisterWdtconfig0FieldWdtprocpuresetenMask)
	}
}

const (
	RegisterWdtconfig0FieldWdtflashbootmodenShift = 14
	RegisterWdtconfig0FieldWdtflashbootmodenMask  = 0x4000
)

// GetWdtflashbootmoden reg_wdt_flashboot_mod_en.
func (r *RegisterWdtconfig0Type) GetWdtflashbootmoden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtflashbootmodenMask) != 0
}

// SetWdtflashbootmoden reg_wdt_flashboot_mod_en.
func (r *RegisterWdtconfig0Type) SetWdtflashbootmoden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffbfb000)|RegisterWdtconfig0FieldWdtflashbootmodenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffbfb000)&^RegisterWdtconfig0FieldWdtflashbootmodenMask)
	}
}

const (
	RegisterWdtconfig0FieldWdtsysresetlengthShift = 15
	RegisterWdtconfig0FieldWdtsysresetlengthMask  = 0x38000
)

// GetWdtsysresetlength reg_wdt_sys_reset_length.
func (r *RegisterWdtconfig0Type) GetWdtsysresetlength() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtsysresetlengthMask) >> RegisterWdtconfig0FieldWdtsysresetlengthShift)
}

// SetWdtsysresetlength reg_wdt_sys_reset_length.
func (r *RegisterWdtconfig0Type) SetWdtsysresetlength(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffbc7000)|(uint32(value)<<RegisterWdtconfig0FieldWdtsysresetlengthShift))
}

const (
	RegisterWdtconfig0FieldWdtcpuresetlengthShift = 18
	RegisterWdtconfig0FieldWdtcpuresetlengthMask  = 0x1c0000
)

// GetWdtcpuresetlength reg_wdt_cpu_reset_length.
func (r *RegisterWdtconfig0Type) GetWdtcpuresetlength() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtcpuresetlengthMask) >> RegisterWdtconfig0FieldWdtcpuresetlengthShift)
}

// SetWdtcpuresetlength reg_wdt_cpu_reset_length.
func (r *RegisterWdtconfig0Type) SetWdtcpuresetlength(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffa3f000)|(uint32(value)<<RegisterWdtconfig0FieldWdtcpuresetlengthShift))
}

const (
	RegisterWdtconfig0FieldWdtusextalShift = 21
	RegisterWdtconfig0FieldWdtusextalMask  = 0x200000
)

// GetWdtusextal reg_wdt_use_xtal.
func (r *RegisterWdtconfig0Type) GetWdtusextal() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtusextalMask) != 0
}

// SetWdtusextal reg_wdt_use_xtal.
func (r *RegisterWdtconfig0Type) SetWdtusextal(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xff9ff000)|RegisterWdtconfig0FieldWdtusextalMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xff9ff000)&^RegisterWdtconfig0FieldWdtusextalMask)
	}
}

const (
	RegisterWdtconfig0FieldWdtconfupdateenShift = 22
	RegisterWdtconfig0FieldWdtconfupdateenMask  = 0x400000
)

// SetWdtconfupdateen reg_wdt_conf_update_en.
//
// SetWdtconfupdateen sets the field, leaving the other action fields of the register as they are.
func (r *RegisterWdtconfig0Type) SetWdtconfupdateen() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffbff000)|RegisterWdtconfig0FieldWdtconfupdateenMask)
}

const (
	RegisterWdtconfig0FieldWdtstg3Shift = 23
	RegisterWdtconfig0FieldWdtstg3Mask  = 0x1800000
)

// GetWdtstg3 reg_wdt_stg3.
func (r *RegisterWdtconfig0Type) GetWdtstg3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtstg3Mask) >> RegisterWdtconfig0FieldWdtstg3Shift)
}

// SetWdtstg3 reg_wdt_stg3.
func (r *RegisterWdtconfig0Type) SetWdtstg3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfe3ff000)|(uint32(value)<<RegisterWdtconfig0FieldWdtstg3Shift))
}

const (
	RegisterWdtconfig0FieldWdtstg2Shift = 25
	RegisterWdtconfig0FieldWdtstg2Mask  = 0x6000000
)

// GetWdtstg2 reg_wdt_stg2.
func (r *RegisterWdtconfig0Type) GetWdtstg2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtstg2Mask) >> RegisterWdtconfig0FieldWdtstg2Shift)
}

// SetWdtstg2 reg_wdt_stg2.
func (r *RegisterWdtconfig0Type) SetWdtstg2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf9bff000)|(uint32(value)<<RegisterWdtconfig0FieldWdtstg2Shift))
}

const (
	RegisterWdtconfig0FieldWdtstg1Shift = 27
	RegisterWdtconfig0FieldWdtstg1Mask  = 0x18000000
)

// GetWdtstg1 reg_wdt_stg1.
func (r *RegisterWdtconfig0Type) GetWdtstg1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtstg1Mask) >> RegisterWdtconfig0FieldWdtstg1Shift)
}

// SetWdtstg1 reg_wdt_stg1.
func (r *RegisterWdtconfig0Type) SetWdtstg1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xe7bff000)|(uint32(value)<<RegisterWdtconfig0FieldWdtstg1Shift))
}

const (
	RegisterWdtconfig0FieldWdtstg0Shift = 29
	RegisterWdtconfig0FieldWdtstg0Mask  = 0x60000000
)

// GetWdtstg0 reg_wdt_stg0.
func (r *RegisterWdtconfig0Type) GetWdtstg0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtstg0Mask) >> RegisterWdtconfig0FieldWdtstg0Shift)
}

// SetWdtstg0 reg_wdt_stg0.
func (r *RegisterWdtconfig0Type) SetWdtstg0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x9fbff000)|(uint32(value)<<RegisterWdtconfig0FieldWdtstg0Shift))
}

const (
	RegisterWdtconfig0FieldWdtenShift = 31
	RegisterWdtconfig0FieldWdtenMask  = 0x80000000
)

// GetWdten reg_wdt_en.
func (r *RegisterWdtconfig0Type) GetWdten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtenMask) != 0
}

// SetWdten reg_wdt_en.
func (r *RegisterWdtconfig0Type) SetWdten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fbff000)|RegisterWdtconfig0FieldWdtenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fbff000)&^RegisterWdtconfig0FieldWdtenMask)
	}
}

// RegisterWdtconfig1Type TIMG_WDTCONFIG1_REG.
type RegisterWdtconfig1Type uint32

func (r *RegisterWdtconfig1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWdtconfig1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterWdtconfig1Type) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffff0000)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterWdtconfig1Type) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffff0000)&^mask)
}

func (r *RegisterWdtconfig1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWdtconfig1FieldWdtdivcntrstShift = 0
	RegisterWdtconfig1FieldWdtdivcntrstMask  = 0x1
)

// SetWdtdivcntrst reg_wdt_divcnt_rst.
//
// SetWdtdivcntrst sets the field, leaving the other action fields of the register as they are.
func (r *RegisterWdtconfig1Type) SetWdtdivcntrst() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffff0000)|RegisterWdtconfig1FieldWdtdivcntrstMask)
}

const (
	RegisterWdtconfig1FieldWdtclkprescaleShift = 16
	RegisterWdtconfig1FieldWdtclkprescaleMask  = 0xffff0000
)

// GetWdtclkprescale reg_wdt_clk_prescale.
func (r *RegisterWdtconfig1Type) GetWdtclkprescale() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig1FieldWdtclkprescaleMask) >> RegisterWdtconfig1FieldWdtclkprescaleShift)
}

// SetWdtclkprescale reg_wdt_clk_prescale.
func (r *RegisterWdtconfig1Type) SetWdtclkprescale(value uint16) {
	volatile.StoreUint32((*uint32)(r), (uint32(value) << RegisterWdtconfig1FieldWdtclkprescaleShift))
}

// RegisterWdtconfig2Type TIMG_WDTCONFIG2_REG.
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

// GetWdtstg0hold reg_wdt_stg0_hold.
func (r *RegisterWdtconfig2Type) GetWdtstg0hold() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig2FieldWdtstg0holdMask) >> RegisterWdtconfig2FieldWdtstg0holdShift)
}

// SetWdtstg0hold reg_wdt_stg0_hold.
func (r *RegisterWdtconfig2Type) SetWdtstg0hold(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig2FieldWdtstg0holdMask)|(uint32(value)<<RegisterWdtconfig2FieldWdtstg0holdShift))
}

// RegisterWdtconfig3Type TIMG_WDTCONFIG3_REG.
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

// GetWdtstg1hold reg_wdt_stg1_hold.
func (r *RegisterWdtconfig3Type) GetWdtstg1hold() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig3FieldWdtstg1holdMask) >> RegisterWdtconfig3FieldWdtstg1holdShift)
}

// SetWdtstg1hold reg_wdt_stg1_hold.
func (r *RegisterWdtconfig3Type) SetWdtstg1hold(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig3FieldWdtstg1holdMask)|(uint32(value)<<RegisterWdtconfig3FieldWdtstg1holdShift))
}

// RegisterWdtconfig4Type TIMG_WDTCONFIG4_REG.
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

// GetWdtstg2hold reg_wdt_stg2_hold.
func (r *RegisterWdtconfig4Type) GetWdtstg2hold() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig4FieldWdtstg2holdMask) >> RegisterWdtconfig4FieldWdtstg2holdShift)
}

// SetWdtstg2hold reg_wdt_stg2_hold.
func (r *RegisterWdtconfig4Type) SetWdtstg2hold(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig4FieldWdtstg2holdMask)|(uint32(value)<<RegisterWdtconfig4FieldWdtstg2holdShift))
}

// RegisterWdtconfig5Type TIMG_WDTCONFIG5_REG.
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

// GetWdtstg3hold reg_wdt_stg3_hold.
func (r *RegisterWdtconfig5Type) GetWdtstg3hold() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig5FieldWdtstg3holdMask) >> RegisterWdtconfig5FieldWdtstg3holdShift)
}

// SetWdtstg3hold reg_wdt_stg3_hold.
func (r *RegisterWdtconfig5Type) SetWdtstg3hold(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig5FieldWdtstg3holdMask)|(uint32(value)<<RegisterWdtconfig5FieldWdtstg3holdShift))
}

// RegisterWdtfeedType TIMG_WDTFEED_REG.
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

// SetWdtfeed wdt_feed
//
// SetWdtfeed sets the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterWdtfeedType) SetWdtfeed(bits uint32) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterWdtfeedFieldWdtfeedShift) & RegisterWdtfeedFieldWdtfeedMask))
}

// RegisterWdtwprotectType TIMG_WDTWPROTECT_REG.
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

// GetWdtwkey reg_wdt_wkey.
func (r *RegisterWdtwprotectType) GetWdtwkey() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWdtwprotectFieldWdtwkeyMask) >> RegisterWdtwprotectFieldWdtwkeyShift)
}

// SetWdtwkey reg_wdt_wkey.
func (r *RegisterWdtwprotectType) SetWdtwkey(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtwprotectFieldWdtwkeyMask)|(uint32(value)<<RegisterWdtwprotectFieldWdtwkeyShift))
}

// RegisterRtccalicfgType TIMG_RTCCALICFG_REG.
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

// GetRtccalistartcycling reg_rtc_cali_start_cycling.
func (r *RegisterRtccalicfgType) GetRtccalistartcycling() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtccalicfgFieldRtccalistartcyclingMask) != 0
}

// SetRtccalistartcycling reg_rtc_cali_start_cycling.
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

// GetRtccaliclksel reg_rtc_cali_clk_sel.0:rtcslowclock.1:clk_80m.2:xtal_32k
func (r *RegisterRtccalicfgType) GetRtccaliclksel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRtccalicfgFieldRtccaliclkselMask) >> RegisterRtccalicfgFieldRtccaliclkselShift)
}

// SetRtccaliclksel reg_rtc_cali_clk_sel.0:rtcslowclock.1:clk_80m.2:xtal_32k
func (r *RegisterRtccalicfgType) SetRtccaliclksel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtccalicfgFieldRtccaliclkselMask)|(uint32(value)<<RegisterRtccalicfgFieldRtccaliclkselShift))
}

const (
	RegisterRtccalicfgFieldRtccalirdyShift = 15
	RegisterRtccalicfgFieldRtccalirdyMask  = 0x8000
)

// GetRtccalirdy rtc_cali_rdy
func (r *RegisterRtccalicfgType) GetRtccalirdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtccalicfgFieldRtccalirdyMask) != 0
}

const (
	RegisterRtccalicfgFieldRtccalimaxShift = 16
	RegisterRtccalicfgFieldRtccalimaxMask  = 0x7fff0000
)

// GetRtccalimax reg_rtc_cali_max.
func (r *RegisterRtccalicfgType) GetRtccalimax() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRtccalicfgFieldRtccalimaxMask) >> RegisterRtccalicfgFieldRtccalimaxShift)
}

// SetRtccalimax reg_rtc_cali_max.
func (r *RegisterRtccalicfgType) SetRtccalimax(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtccalicfgFieldRtccalimaxMask)|(uint32(value)<<RegisterRtccalicfgFieldRtccalimaxShift))
}

const (
	RegisterRtccalicfgFieldRtccalistartShift = 31
	RegisterRtccalicfgFieldRtccalistartMask  = 0x80000000
)

// GetRtccalistart reg_rtc_cali_start.
func (r *RegisterRtccalicfgType) GetRtccalistart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtccalicfgFieldRtccalistartMask) != 0
}

// SetRtccalistart reg_rtc_cali_start.
func (r *RegisterRtccalicfgType) SetRtccalistart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRtccalicfgFieldRtccalistartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRtccalicfgFieldRtccalistartMask)
	}
}

// RegisterRtccalicfg1Type TIMG_RTCCALICFG1_REG.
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

// GetRtccalicyclingdatavld rtc_cali_cycling_data_vld
func (r *RegisterRtccalicfg1Type) GetRtccalicyclingdatavld() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtccalicfg1FieldRtccalicyclingdatavldMask) != 0
}

const (
	RegisterRtccalicfg1FieldRtccalivalueShift = 7
	RegisterRtccalicfg1FieldRtccalivalueMask  = 0xffffff80
)

// GetRtccalivalue rtc_cali_value
func (r *RegisterRtccalicfg1Type) GetRtccalivalue() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRtccalicfg1FieldRtccalivalueMask) >> RegisterRtccalicfg1FieldRtccalivalueShift)
}

// RegisterIntenatimersType INT_ENA_TIMG_REG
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

// GetT0intena t0_int_ena
func (r *RegisterIntenatimersType) GetT0intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenatimersFieldT0intenaMask) != 0
}

// SetT0intena t0_int_ena
func (r *RegisterIntenatimersType) SetT0intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenatimersFieldT0intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenatimersFieldT0intenaMask)
	}
}

const (
	RegisterIntenatimersFieldWdtintenaShift = 1
	RegisterIntenatimersFieldWdtintenaMask  = 0x2
)

// GetWdtintena wdt_int_ena
func (r *RegisterIntenatimersType) GetWdtintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenatimersFieldWdtintenaMask) != 0
}

// SetWdtintena wdt_int_ena
func (r *RegisterIntenatimersType) SetWdtintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenatimersFieldWdtintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenatimersFieldWdtintenaMask)
	}
}

// RegisterIntrawtimersType INT_RAW_TIMG_REG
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

// GetT0intraw t0_int_raw
func (r *RegisterIntrawtimersType) GetT0intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawtimersFieldT0intrawMask) != 0
}

// ClearT0intraw t0_int_raw
//
// ClearT0intraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawtimersType) ClearT0intraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawtimersFieldT0intrawMask)
}

const (
	RegisterIntrawtimersFieldWdtintrawShift = 1
	RegisterIntrawtimersFieldWdtintrawMask  = 0x2
)

// GetWdtintraw wdt_int_raw
func (r *RegisterIntrawtimersType) GetWdtintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawtimersFieldWdtintrawMask) != 0
}

// ClearWdtintraw wdt_int_raw
//
// ClearWdtintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawtimersType) ClearWdtintraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawtimersFieldWdtintrawMask)
}

// RegisterIntsttimersType INT_ST_TIMG_REG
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

// GetT0intst t0_int_st
func (r *RegisterIntsttimersType) GetT0intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsttimersFieldT0intstMask) != 0
}

const (
	RegisterIntsttimersFieldWdtintstShift = 1
	RegisterIntsttimersFieldWdtintstMask  = 0x2
)

// GetWdtintst wdt_int_st
func (r *RegisterIntsttimersType) GetWdtintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsttimersFieldWdtintstMask) != 0
}

// RegisterIntclrtimersType INT_CLR_TIMG_REG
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

// ClearT0intclr t0_int_clr
//
// ClearT0intclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrtimersType) ClearT0intclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrtimersFieldT0intclrMask)
}

const (
	RegisterIntclrtimersFieldWdtintclrShift = 1
	RegisterIntclrtimersFieldWdtintclrMask  = 0x2
)

// ClearWdtintclr wdt_int_clr
//
// ClearWdtintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrtimersType) ClearWdtintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrtimersFieldWdtintclrMask)
}

// RegisterRtccalicfg2Type TIMG_RTCCALICFG2_REG.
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

// GetRtccalitimeout timeoutindicator
func (r *RegisterRtccalicfg2Type) GetRtccalitimeout() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtccalicfg2FieldRtccalitimeoutMask) != 0
}

const (
	RegisterRtccalicfg2FieldRtccalitimeoutrstcntShift = 3
	RegisterRtccalicfg2FieldRtccalitimeoutrstcntMask  = 0x78
)

// GetRtccalitimeoutrstcnt reg_rtc_cali_timeout_rst_cnt.Cyclesthatreleasecalibrationtimeoutreset
func (r *RegisterRtccalicfg2Type) GetRtccalitimeoutrstcnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRtccalicfg2FieldRtccalitimeoutrstcntMask) >> RegisterRtccalicfg2FieldRtccalitimeoutrstcntShift)
}

// SetRtccalitimeoutrstcnt reg_rtc_cali_timeout_rst_cnt.Cyclesthatreleasecalibrationtimeoutreset
func (r *RegisterRtccalicfg2Type) SetRtccalitimeoutrstcnt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtccalicfg2FieldRtccalitimeoutrstcntMask)|(uint32(value)<<RegisterRtccalicfg2FieldRtccalitimeoutrstcntShift))
}

const (
	RegisterRtccalicfg2FieldRtccalitimeoutthresShift = 7
	RegisterRtccalicfg2FieldRtccalitimeoutthresMask  = 0xffffff80
)

// GetRtccalitimeoutthres reg_rtc_cali_timeout_thres.timeoutifcalivaluecountsoverthreshold
func (r *RegisterRtccalicfg2Type) GetRtccalitimeoutthres() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRtccalicfg2FieldRtccalitimeoutthresMask) >> RegisterRtccalicfg2FieldRtccalitimeoutthresShift)
}

// SetRtccalitimeoutthres reg_rtc_cali_timeout_thres.timeoutifcalivaluecountsoverthreshold
func (r *RegisterRtccalicfg2Type) SetRtccalitimeoutthres(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtccalicfg2FieldRtccalitimeoutthresMask)|(uint32(value)<<RegisterRtccalicfg2FieldRtccalitimeoutthresShift))
}

// RegisterNtimgdateType TIMG_NTIMG_DATE_REG.
type RegisterNtimgdateType uint32

func (r *RegisterNtimgdateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNtimgdateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNtimgdateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNtimgdateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNtimgdateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNtimgdateFieldNtimgsdateShift = 0
	RegisterNtimgdateFieldNtimgsdateMask  = 0xfffffff
)

// GetNtimgsdate reg_ntimers_date.
func (r *RegisterNtimgdateType) GetNtimgsdate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterNtimgdateFieldNtimgsdateMask) >> RegisterNtimgdateFieldNtimgsdateShift)
}

// SetNtimgsdate reg_ntimers_date.
func (r *RegisterNtimgdateType) SetNtimgsdate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNtimgdateFieldNtimgsdateMask)|(uint32(value)<<RegisterNtimgdateFieldNtimgsdateShift))
}

// RegisterRegclkType TIMG_REGCLK_REG.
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
	RegisterRegclkFieldWdtclkisactiveShift = 29
	RegisterRegclkFieldWdtclkisactiveMask  = 0x20000000
)

// GetWdtclkisactive reg_wdt_clk_is_active.
func (r *RegisterRegclkType) GetWdtclkisactive() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegclkFieldWdtclkisactiveMask) != 0
}

// SetWdtclkisactive reg_wdt_clk_is_active.
func (r *RegisterRegclkType) SetWdtclkisactive(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegclkFieldWdtclkisactiveMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegclkFieldWdtclkisactiveMask)
	}
}

const (
	RegisterRegclkFieldTimerclkisactiveShift = 30
	RegisterRegclkFieldTimerclkisactiveMask  = 0x40000000
)

// GetTimerclkisactive reg_timer_clk_is_active.
func (r *RegisterRegclkType) GetTimerclkisactive() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegclkFieldTimerclkisactiveMask) != 0
}

// SetTimerclkisactive reg_timer_clk_is_active.
func (r *RegisterRegclkType) SetTimerclkisactive(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegclkFieldTimerclkisactiveMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegclkFieldTimerclkisactiveMask)
	}
}

const (
	RegisterRegclkFieldClkenShift = 31
	RegisterRegclkFieldClkenMask  = 0x80000000
)

// GetClken reg_clk_en.
func (r *RegisterRegclkType) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegclkFieldClkenMask) != 0
}

// SetClken reg_clk_en.
func (r *RegisterRegclkType) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegclkFieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegclkFieldClkenMask)
	}
}
