//go:build xtensa && lx6 && atomics && (esp32 || esp32qemu)

package ledc

import (
	"unsafe"
	"volatile"
)

var (
	Ledc = (*_ledc)(unsafe.Pointer(uintptr(0x3ff59000)))
)

type _ledc struct {
	Hsch0conf0    RegisterHsch0conf0Type
	Hsch0hpoint   RegisterHsch0hpointType
	Hsch0duty     RegisterHsch0dutyType
	Hsch0conf1    RegisterHsch0conf1Type
	Hsch0dutyr    RegisterHsch0dutyrType
	Hsch1conf0    RegisterHsch1conf0Type
	Hsch1hpoint   RegisterHsch1hpointType
	Hsch1duty     RegisterHsch1dutyType
	Hsch1conf1    RegisterHsch1conf1Type
	Hsch1dutyr    RegisterHsch1dutyrType
	Hsch2conf0    RegisterHsch2conf0Type
	Hsch2hpoint   RegisterHsch2hpointType
	Hsch2duty     RegisterHsch2dutyType
	Hsch2conf1    RegisterHsch2conf1Type
	Hsch2dutyr    RegisterHsch2dutyrType
	Hsch3conf0    RegisterHsch3conf0Type
	Hsch3hpoint   RegisterHsch3hpointType
	Hsch3duty     RegisterHsch3dutyType
	Hsch3conf1    RegisterHsch3conf1Type
	Hsch3dutyr    RegisterHsch3dutyrType
	Hsch4conf0    RegisterHsch4conf0Type
	Hsch4hpoint   RegisterHsch4hpointType
	Hsch4duty     RegisterHsch4dutyType
	Hsch4conf1    RegisterHsch4conf1Type
	Hsch4dutyr    RegisterHsch4dutyrType
	Hsch5conf0    RegisterHsch5conf0Type
	Hsch5hpoint   RegisterHsch5hpointType
	Hsch5duty     RegisterHsch5dutyType
	Hsch5conf1    RegisterHsch5conf1Type
	Hsch5dutyr    RegisterHsch5dutyrType
	Hsch6conf0    RegisterHsch6conf0Type
	Hsch6hpoint   RegisterHsch6hpointType
	Hsch6duty     RegisterHsch6dutyType
	Hsch6conf1    RegisterHsch6conf1Type
	Hsch6dutyr    RegisterHsch6dutyrType
	Hsch7conf0    RegisterHsch7conf0Type
	Hsch7hpoint   RegisterHsch7hpointType
	Hsch7duty     RegisterHsch7dutyType
	Hsch7conf1    RegisterHsch7conf1Type
	Hsch7dutyr    RegisterHsch7dutyrType
	Lsch0conf0    RegisterLsch0conf0Type
	Lsch0hpoint   RegisterLsch0hpointType
	Lsch0duty     RegisterLsch0dutyType
	Lsch0conf1    RegisterLsch0conf1Type
	Lsch0dutyr    RegisterLsch0dutyrType
	Lsch1conf0    RegisterLsch1conf0Type
	Lsch1hpoint   RegisterLsch1hpointType
	Lsch1duty     RegisterLsch1dutyType
	Lsch1conf1    RegisterLsch1conf1Type
	Lsch1dutyr    RegisterLsch1dutyrType
	Lsch2conf0    RegisterLsch2conf0Type
	Lsch2hpoint   RegisterLsch2hpointType
	Lsch2duty     RegisterLsch2dutyType
	Lsch2conf1    RegisterLsch2conf1Type
	Lsch2dutyr    RegisterLsch2dutyrType
	Lsch3conf0    RegisterLsch3conf0Type
	Lsch3hpoint   RegisterLsch3hpointType
	Lsch3duty     RegisterLsch3dutyType
	Lsch3conf1    RegisterLsch3conf1Type
	Lsch3dutyr    RegisterLsch3dutyrType
	Lsch4conf0    RegisterLsch4conf0Type
	Lsch4hpoint   RegisterLsch4hpointType
	Lsch4duty     RegisterLsch4dutyType
	Lsch4conf1    RegisterLsch4conf1Type
	Lsch4dutyr    RegisterLsch4dutyrType
	Lsch5conf0    RegisterLsch5conf0Type
	Lsch5hpoint   RegisterLsch5hpointType
	Lsch5duty     RegisterLsch5dutyType
	Lsch5conf1    RegisterLsch5conf1Type
	Lsch5dutyr    RegisterLsch5dutyrType
	Lsch6conf0    RegisterLsch6conf0Type
	Lsch6hpoint   RegisterLsch6hpointType
	Lsch6duty     RegisterLsch6dutyType
	Lsch6conf1    RegisterLsch6conf1Type
	Lsch6dutyr    RegisterLsch6dutyrType
	Lsch7conf0    RegisterLsch7conf0Type
	Lsch7hpoint   RegisterLsch7hpointType
	Lsch7duty     RegisterLsch7dutyType
	Lsch7conf1    RegisterLsch7conf1Type
	Lsch7dutyr    RegisterLsch7dutyrType
	Hstimer0conf  RegisterHstimer0confType
	Hstimer0value RegisterHstimer0valueType
	Hstimer1conf  RegisterHstimer1confType
	Hstimer1value RegisterHstimer1valueType
	Hstimer2conf  RegisterHstimer2confType
	Hstimer2value RegisterHstimer2valueType
	Hstimer3conf  RegisterHstimer3confType
	Hstimer3value RegisterHstimer3valueType
	Lstimer0conf  RegisterLstimer0confType
	Lstimer0value RegisterLstimer0valueType
	Lstimer1conf  RegisterLstimer1confType
	Lstimer1value RegisterLstimer1valueType
	Lstimer2conf  RegisterLstimer2confType
	Lstimer2value RegisterLstimer2valueType
	Lstimer3conf  RegisterLstimer3confType
	Lstimer3value RegisterLstimer3valueType
	Intraw        RegisterIntrawType
	Intst         RegisterIntstType
	Intena        RegisterIntenaType
	Intclr        RegisterIntclrType
	Conf          RegisterConfType
	_             [104]byte
	Date          RegisterDateType
}

type RegisterHsch0conf0Type uint32

func (r *RegisterHsch0conf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHsch0conf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHsch0conf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHsch0conf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHsch0conf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHsch0conf0FieldTimerselShift = 0
	RegisterHsch0conf0FieldTimerselMask  = 0x3
)

// GetTimersel There are four high speed timers the two bits are used to select one of them for high speed channel0. 2'b00: seletc hstimer0. 2'b01: select hstimer1. 2'b10: select hstimer2. 2'b11: select hstimer3.
func (r *RegisterHsch0conf0Type) GetTimersel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHsch0conf0FieldTimerselMask) >> RegisterHsch0conf0FieldTimerselShift)
}

// SetTimersel There are four high speed timers the two bits are used to select one of them for high speed channel0. 2'b00: seletc hstimer0. 2'b01: select hstimer1. 2'b10: select hstimer2. 2'b11: select hstimer3.
func (r *RegisterHsch0conf0Type) SetTimersel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHsch0conf0FieldTimerselMask)|(uint32(value)<<RegisterHsch0conf0FieldTimerselShift))
}

const (
	RegisterHsch0conf0FieldSigoutenShift = 2
	RegisterHsch0conf0FieldSigoutenMask  = 0x4
)

// GetSigouten This is the output enable control bit for high speed channel0
func (r *RegisterHsch0conf0Type) GetSigouten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHsch0conf0FieldSigoutenMask) != 0
}

// SetSigouten This is the output enable control bit for high speed channel0
func (r *RegisterHsch0conf0Type) SetSigouten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHsch0conf0FieldSigoutenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHsch0conf0FieldSigoutenMask)
	}
}

const (
	RegisterHsch0conf0FieldIdlelvShift = 3
	RegisterHsch0conf0FieldIdlelvMask  = 0x8
)

// GetIdlelv This bit is used to control the output value when high speed channel0 is off.
func (r *RegisterHsch0conf0Type) GetIdlelv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHsch0conf0FieldIdlelvMask) != 0
}

// SetIdlelv This bit is used to control the output value when high speed channel0 is off.
func (r *RegisterHsch0conf0Type) SetIdlelv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHsch0conf0FieldIdlelvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHsch0conf0FieldIdlelvMask)
	}
}

type RegisterHsch0hpointType uint32

func (r *RegisterHsch0hpointType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHsch0hpointType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHsch0hpointType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHsch0hpointType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHsch0hpointType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHsch0hpointFieldHpointShift = 0
	RegisterHsch0hpointFieldHpointMask  = 0xfffff
)

// GetHpoint The output value changes to high when htimerx(x=[0 3]) selected by high speed channel0 has reached reg_hpoint_hsch0[19:0]
func (r *RegisterHsch0hpointType) GetHpoint() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHsch0hpointFieldHpointMask) >> RegisterHsch0hpointFieldHpointShift)
}

// SetHpoint The output value changes to high when htimerx(x=[0 3]) selected by high speed channel0 has reached reg_hpoint_hsch0[19:0]
func (r *RegisterHsch0hpointType) SetHpoint(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHsch0hpointFieldHpointMask)|(uint32(value)<<RegisterHsch0hpointFieldHpointShift))
}

type RegisterHsch0dutyType uint32

func (r *RegisterHsch0dutyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHsch0dutyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHsch0dutyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHsch0dutyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHsch0dutyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHsch0dutyFieldDutyShift = 0
	RegisterHsch0dutyFieldDutyMask  = 0x1ffffff
)

// GetDuty This register represents the current duty of the output signal for high speed channel0.
func (r *RegisterHsch0dutyType) GetDuty() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHsch0dutyFieldDutyMask) >> RegisterHsch0dutyFieldDutyShift)
}

// SetDuty This register represents the current duty of the output signal for high speed channel0.
func (r *RegisterHsch0dutyType) SetDuty(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHsch0dutyFieldDutyMask)|(uint32(value)<<RegisterHsch0dutyFieldDutyShift))
}

type RegisterHsch0conf1Type uint32

func (r *RegisterHsch0conf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHsch0conf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHsch0conf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHsch0conf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHsch0conf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHsch0conf1FieldDutyscaleShift = 0
	RegisterHsch0conf1FieldDutyscaleMask  = 0x3ff
)

// GetDutyscale This register controls the increase or decrease step scale for high speed channel0.
func (r *RegisterHsch0conf1Type) GetDutyscale() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHsch0conf1FieldDutyscaleMask) >> RegisterHsch0conf1FieldDutyscaleShift)
}

// SetDutyscale This register controls the increase or decrease step scale for high speed channel0.
func (r *RegisterHsch0conf1Type) SetDutyscale(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHsch0conf1FieldDutyscaleMask)|(uint32(value)<<RegisterHsch0conf1FieldDutyscaleShift))
}

const (
	RegisterHsch0conf1FieldDutycycleShift = 10
	RegisterHsch0conf1FieldDutycycleMask  = 0xffc00
)

// GetDutycycle This register is used to increase or decrease the duty every reg_duty_cycle_hsch0 cycles for high speed channel0.
func (r *RegisterHsch0conf1Type) GetDutycycle() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHsch0conf1FieldDutycycleMask) >> RegisterHsch0conf1FieldDutycycleShift)
}

// SetDutycycle This register is used to increase or decrease the duty every reg_duty_cycle_hsch0 cycles for high speed channel0.
func (r *RegisterHsch0conf1Type) SetDutycycle(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHsch0conf1FieldDutycycleMask)|(uint32(value)<<RegisterHsch0conf1FieldDutycycleShift))
}

const (
	RegisterHsch0conf1FieldDutynumShift = 20
	RegisterHsch0conf1FieldDutynumMask  = 0x3ff00000
)

// GetDutynum This register is used to control the num of increased or decreased times for high speed channel0.
func (r *RegisterHsch0conf1Type) GetDutynum() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHsch0conf1FieldDutynumMask) >> RegisterHsch0conf1FieldDutynumShift)
}

// SetDutynum This register is used to control the num of increased or decreased times for high speed channel0.
func (r *RegisterHsch0conf1Type) SetDutynum(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHsch0conf1FieldDutynumMask)|(uint32(value)<<RegisterHsch0conf1FieldDutynumShift))
}

const (
	RegisterHsch0conf1FieldDutyincShift = 30
	RegisterHsch0conf1FieldDutyincMask  = 0x40000000
)

// GetDutyinc This register is used to increase the duty of output signal or decrease the duty of output signal for high speed channel0.
func (r *RegisterHsch0conf1Type) GetDutyinc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHsch0conf1FieldDutyincMask) != 0
}

// SetDutyinc This register is used to increase the duty of output signal or decrease the duty of output signal for high speed channel0.
func (r *RegisterHsch0conf1Type) SetDutyinc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHsch0conf1FieldDutyincMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHsch0conf1FieldDutyincMask)
	}
}

const (
	RegisterHsch0conf1FieldDutystartShift = 31
	RegisterHsch0conf1FieldDutystartMask  = 0x80000000
)

// GetDutystart When reg_duty_num_hsch0 reg_duty_cycle_hsch0 and reg_duty_scale_hsch0 has been configured. these register won't take effect until set reg_duty_start_hsch0. this bit is automatically cleared by hardware.
func (r *RegisterHsch0conf1Type) GetDutystart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHsch0conf1FieldDutystartMask) != 0
}

// SetDutystart When reg_duty_num_hsch0 reg_duty_cycle_hsch0 and reg_duty_scale_hsch0 has been configured. these register won't take effect until set reg_duty_start_hsch0. this bit is automatically cleared by hardware.
func (r *RegisterHsch0conf1Type) SetDutystart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHsch0conf1FieldDutystartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHsch0conf1FieldDutystartMask)
	}
}

type RegisterHsch0dutyrType uint32

func (r *RegisterHsch0dutyrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHsch0dutyrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHsch0dutyrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHsch0dutyrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHsch0dutyrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHsch0dutyrFieldDutyrShift = 0
	RegisterHsch0dutyrFieldDutyrMask  = 0x1ffffff
)

// GetDutyr This register represents the current duty cycle of the output signal for high-speed channel %s
func (r *RegisterHsch0dutyrType) GetDutyr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHsch0dutyrFieldDutyrMask) >> RegisterHsch0dutyrFieldDutyrShift)
}

type RegisterHsch1conf0Type uint32

func (r *RegisterHsch1conf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHsch1conf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHsch1conf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHsch1conf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHsch1conf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHsch1conf0FieldTimerselShift = 0
	RegisterHsch1conf0FieldTimerselMask  = 0x3
)

// GetTimersel There are four high speed timers the two bits are used to select one of them for high speed channel0. 2'b00: seletc hstimer0. 2'b01: select hstimer1. 2'b10: select hstimer2. 2'b11: select hstimer3.
func (r *RegisterHsch1conf0Type) GetTimersel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHsch1conf0FieldTimerselMask) >> RegisterHsch1conf0FieldTimerselShift)
}

// SetTimersel There are four high speed timers the two bits are used to select one of them for high speed channel0. 2'b00: seletc hstimer0. 2'b01: select hstimer1. 2'b10: select hstimer2. 2'b11: select hstimer3.
func (r *RegisterHsch1conf0Type) SetTimersel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHsch1conf0FieldTimerselMask)|(uint32(value)<<RegisterHsch1conf0FieldTimerselShift))
}

const (
	RegisterHsch1conf0FieldSigoutenShift = 2
	RegisterHsch1conf0FieldSigoutenMask  = 0x4
)

// GetSigouten This is the output enable control bit for high speed channel0
func (r *RegisterHsch1conf0Type) GetSigouten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHsch1conf0FieldSigoutenMask) != 0
}

// SetSigouten This is the output enable control bit for high speed channel0
func (r *RegisterHsch1conf0Type) SetSigouten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHsch1conf0FieldSigoutenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHsch1conf0FieldSigoutenMask)
	}
}

const (
	RegisterHsch1conf0FieldIdlelvShift = 3
	RegisterHsch1conf0FieldIdlelvMask  = 0x8
)

// GetIdlelv This bit is used to control the output value when high speed channel0 is off.
func (r *RegisterHsch1conf0Type) GetIdlelv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHsch1conf0FieldIdlelvMask) != 0
}

// SetIdlelv This bit is used to control the output value when high speed channel0 is off.
func (r *RegisterHsch1conf0Type) SetIdlelv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHsch1conf0FieldIdlelvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHsch1conf0FieldIdlelvMask)
	}
}

type RegisterHsch1hpointType uint32

func (r *RegisterHsch1hpointType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHsch1hpointType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHsch1hpointType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHsch1hpointType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHsch1hpointType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHsch1hpointFieldHpointShift = 0
	RegisterHsch1hpointFieldHpointMask  = 0xfffff
)

// GetHpoint The output value changes to high when htimerx(x=[0 3]) selected by high speed channel0 has reached reg_hpoint_hsch0[19:0]
func (r *RegisterHsch1hpointType) GetHpoint() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHsch1hpointFieldHpointMask) >> RegisterHsch1hpointFieldHpointShift)
}

// SetHpoint The output value changes to high when htimerx(x=[0 3]) selected by high speed channel0 has reached reg_hpoint_hsch0[19:0]
func (r *RegisterHsch1hpointType) SetHpoint(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHsch1hpointFieldHpointMask)|(uint32(value)<<RegisterHsch1hpointFieldHpointShift))
}

type RegisterHsch1dutyType uint32

func (r *RegisterHsch1dutyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHsch1dutyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHsch1dutyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHsch1dutyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHsch1dutyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHsch1dutyFieldDutyShift = 0
	RegisterHsch1dutyFieldDutyMask  = 0x1ffffff
)

// GetDuty This register represents the current duty of the output signal for high speed channel0.
func (r *RegisterHsch1dutyType) GetDuty() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHsch1dutyFieldDutyMask) >> RegisterHsch1dutyFieldDutyShift)
}

// SetDuty This register represents the current duty of the output signal for high speed channel0.
func (r *RegisterHsch1dutyType) SetDuty(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHsch1dutyFieldDutyMask)|(uint32(value)<<RegisterHsch1dutyFieldDutyShift))
}

type RegisterHsch1conf1Type uint32

func (r *RegisterHsch1conf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHsch1conf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHsch1conf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHsch1conf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHsch1conf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHsch1conf1FieldDutyscaleShift = 0
	RegisterHsch1conf1FieldDutyscaleMask  = 0x3ff
)

// GetDutyscale This register controls the increase or decrease step scale for high speed channel0.
func (r *RegisterHsch1conf1Type) GetDutyscale() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHsch1conf1FieldDutyscaleMask) >> RegisterHsch1conf1FieldDutyscaleShift)
}

// SetDutyscale This register controls the increase or decrease step scale for high speed channel0.
func (r *RegisterHsch1conf1Type) SetDutyscale(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHsch1conf1FieldDutyscaleMask)|(uint32(value)<<RegisterHsch1conf1FieldDutyscaleShift))
}

const (
	RegisterHsch1conf1FieldDutycycleShift = 10
	RegisterHsch1conf1FieldDutycycleMask  = 0xffc00
)

// GetDutycycle This register is used to increase or decrease the duty every reg_duty_cycle_hsch0 cycles for high speed channel0.
func (r *RegisterHsch1conf1Type) GetDutycycle() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHsch1conf1FieldDutycycleMask) >> RegisterHsch1conf1FieldDutycycleShift)
}

// SetDutycycle This register is used to increase or decrease the duty every reg_duty_cycle_hsch0 cycles for high speed channel0.
func (r *RegisterHsch1conf1Type) SetDutycycle(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHsch1conf1FieldDutycycleMask)|(uint32(value)<<RegisterHsch1conf1FieldDutycycleShift))
}

const (
	RegisterHsch1conf1FieldDutynumShift = 20
	RegisterHsch1conf1FieldDutynumMask  = 0x3ff00000
)

// GetDutynum This register is used to control the num of increased or decreased times for high speed channel0.
func (r *RegisterHsch1conf1Type) GetDutynum() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHsch1conf1FieldDutynumMask) >> RegisterHsch1conf1FieldDutynumShift)
}

// SetDutynum This register is used to control the num of increased or decreased times for high speed channel0.
func (r *RegisterHsch1conf1Type) SetDutynum(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHsch1conf1FieldDutynumMask)|(uint32(value)<<RegisterHsch1conf1FieldDutynumShift))
}

const (
	RegisterHsch1conf1FieldDutyincShift = 30
	RegisterHsch1conf1FieldDutyincMask  = 0x40000000
)

// GetDutyinc This register is used to increase the duty of output signal or decrease the duty of output signal for high speed channel0.
func (r *RegisterHsch1conf1Type) GetDutyinc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHsch1conf1FieldDutyincMask) != 0
}

// SetDutyinc This register is used to increase the duty of output signal or decrease the duty of output signal for high speed channel0.
func (r *RegisterHsch1conf1Type) SetDutyinc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHsch1conf1FieldDutyincMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHsch1conf1FieldDutyincMask)
	}
}

const (
	RegisterHsch1conf1FieldDutystartShift = 31
	RegisterHsch1conf1FieldDutystartMask  = 0x80000000
)

// GetDutystart When reg_duty_num_hsch0 reg_duty_cycle_hsch0 and reg_duty_scale_hsch0 has been configured. these register won't take effect until set reg_duty_start_hsch0. this bit is automatically cleared by hardware.
func (r *RegisterHsch1conf1Type) GetDutystart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHsch1conf1FieldDutystartMask) != 0
}

// SetDutystart When reg_duty_num_hsch0 reg_duty_cycle_hsch0 and reg_duty_scale_hsch0 has been configured. these register won't take effect until set reg_duty_start_hsch0. this bit is automatically cleared by hardware.
func (r *RegisterHsch1conf1Type) SetDutystart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHsch1conf1FieldDutystartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHsch1conf1FieldDutystartMask)
	}
}

type RegisterHsch1dutyrType uint32

func (r *RegisterHsch1dutyrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHsch1dutyrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHsch1dutyrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHsch1dutyrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHsch1dutyrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHsch1dutyrFieldDutyrShift = 0
	RegisterHsch1dutyrFieldDutyrMask  = 0x1ffffff
)

// GetDutyr This register represents the current duty cycle of the output signal for high-speed channel %s
func (r *RegisterHsch1dutyrType) GetDutyr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHsch1dutyrFieldDutyrMask) >> RegisterHsch1dutyrFieldDutyrShift)
}

type RegisterHsch2conf0Type uint32

func (r *RegisterHsch2conf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHsch2conf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHsch2conf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHsch2conf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHsch2conf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHsch2conf0FieldTimerselShift = 0
	RegisterHsch2conf0FieldTimerselMask  = 0x3
)

// GetTimersel There are four high speed timers the two bits are used to select one of them for high speed channel0. 2'b00: seletc hstimer0. 2'b01: select hstimer1. 2'b10: select hstimer2. 2'b11: select hstimer3.
func (r *RegisterHsch2conf0Type) GetTimersel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHsch2conf0FieldTimerselMask) >> RegisterHsch2conf0FieldTimerselShift)
}

// SetTimersel There are four high speed timers the two bits are used to select one of them for high speed channel0. 2'b00: seletc hstimer0. 2'b01: select hstimer1. 2'b10: select hstimer2. 2'b11: select hstimer3.
func (r *RegisterHsch2conf0Type) SetTimersel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHsch2conf0FieldTimerselMask)|(uint32(value)<<RegisterHsch2conf0FieldTimerselShift))
}

const (
	RegisterHsch2conf0FieldSigoutenShift = 2
	RegisterHsch2conf0FieldSigoutenMask  = 0x4
)

// GetSigouten This is the output enable control bit for high speed channel0
func (r *RegisterHsch2conf0Type) GetSigouten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHsch2conf0FieldSigoutenMask) != 0
}

// SetSigouten This is the output enable control bit for high speed channel0
func (r *RegisterHsch2conf0Type) SetSigouten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHsch2conf0FieldSigoutenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHsch2conf0FieldSigoutenMask)
	}
}

const (
	RegisterHsch2conf0FieldIdlelvShift = 3
	RegisterHsch2conf0FieldIdlelvMask  = 0x8
)

// GetIdlelv This bit is used to control the output value when high speed channel0 is off.
func (r *RegisterHsch2conf0Type) GetIdlelv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHsch2conf0FieldIdlelvMask) != 0
}

// SetIdlelv This bit is used to control the output value when high speed channel0 is off.
func (r *RegisterHsch2conf0Type) SetIdlelv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHsch2conf0FieldIdlelvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHsch2conf0FieldIdlelvMask)
	}
}

type RegisterHsch2hpointType uint32

func (r *RegisterHsch2hpointType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHsch2hpointType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHsch2hpointType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHsch2hpointType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHsch2hpointType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHsch2hpointFieldHpointShift = 0
	RegisterHsch2hpointFieldHpointMask  = 0xfffff
)

// GetHpoint The output value changes to high when htimerx(x=[0 3]) selected by high speed channel0 has reached reg_hpoint_hsch0[19:0]
func (r *RegisterHsch2hpointType) GetHpoint() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHsch2hpointFieldHpointMask) >> RegisterHsch2hpointFieldHpointShift)
}

// SetHpoint The output value changes to high when htimerx(x=[0 3]) selected by high speed channel0 has reached reg_hpoint_hsch0[19:0]
func (r *RegisterHsch2hpointType) SetHpoint(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHsch2hpointFieldHpointMask)|(uint32(value)<<RegisterHsch2hpointFieldHpointShift))
}

type RegisterHsch2dutyType uint32

func (r *RegisterHsch2dutyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHsch2dutyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHsch2dutyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHsch2dutyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHsch2dutyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHsch2dutyFieldDutyShift = 0
	RegisterHsch2dutyFieldDutyMask  = 0x1ffffff
)

// GetDuty This register represents the current duty of the output signal for high speed channel0.
func (r *RegisterHsch2dutyType) GetDuty() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHsch2dutyFieldDutyMask) >> RegisterHsch2dutyFieldDutyShift)
}

// SetDuty This register represents the current duty of the output signal for high speed channel0.
func (r *RegisterHsch2dutyType) SetDuty(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHsch2dutyFieldDutyMask)|(uint32(value)<<RegisterHsch2dutyFieldDutyShift))
}

type RegisterHsch2conf1Type uint32

func (r *RegisterHsch2conf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHsch2conf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHsch2conf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHsch2conf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHsch2conf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHsch2conf1FieldDutyscaleShift = 0
	RegisterHsch2conf1FieldDutyscaleMask  = 0x3ff
)

// GetDutyscale This register controls the increase or decrease step scale for high speed channel0.
func (r *RegisterHsch2conf1Type) GetDutyscale() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHsch2conf1FieldDutyscaleMask) >> RegisterHsch2conf1FieldDutyscaleShift)
}

// SetDutyscale This register controls the increase or decrease step scale for high speed channel0.
func (r *RegisterHsch2conf1Type) SetDutyscale(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHsch2conf1FieldDutyscaleMask)|(uint32(value)<<RegisterHsch2conf1FieldDutyscaleShift))
}

const (
	RegisterHsch2conf1FieldDutycycleShift = 10
	RegisterHsch2conf1FieldDutycycleMask  = 0xffc00
)

// GetDutycycle This register is used to increase or decrease the duty every reg_duty_cycle_hsch0 cycles for high speed channel0.
func (r *RegisterHsch2conf1Type) GetDutycycle() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHsch2conf1FieldDutycycleMask) >> RegisterHsch2conf1FieldDutycycleShift)
}

// SetDutycycle This register is used to increase or decrease the duty every reg_duty_cycle_hsch0 cycles for high speed channel0.
func (r *RegisterHsch2conf1Type) SetDutycycle(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHsch2conf1FieldDutycycleMask)|(uint32(value)<<RegisterHsch2conf1FieldDutycycleShift))
}

const (
	RegisterHsch2conf1FieldDutynumShift = 20
	RegisterHsch2conf1FieldDutynumMask  = 0x3ff00000
)

// GetDutynum This register is used to control the num of increased or decreased times for high speed channel0.
func (r *RegisterHsch2conf1Type) GetDutynum() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHsch2conf1FieldDutynumMask) >> RegisterHsch2conf1FieldDutynumShift)
}

// SetDutynum This register is used to control the num of increased or decreased times for high speed channel0.
func (r *RegisterHsch2conf1Type) SetDutynum(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHsch2conf1FieldDutynumMask)|(uint32(value)<<RegisterHsch2conf1FieldDutynumShift))
}

const (
	RegisterHsch2conf1FieldDutyincShift = 30
	RegisterHsch2conf1FieldDutyincMask  = 0x40000000
)

// GetDutyinc This register is used to increase the duty of output signal or decrease the duty of output signal for high speed channel0.
func (r *RegisterHsch2conf1Type) GetDutyinc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHsch2conf1FieldDutyincMask) != 0
}

// SetDutyinc This register is used to increase the duty of output signal or decrease the duty of output signal for high speed channel0.
func (r *RegisterHsch2conf1Type) SetDutyinc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHsch2conf1FieldDutyincMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHsch2conf1FieldDutyincMask)
	}
}

const (
	RegisterHsch2conf1FieldDutystartShift = 31
	RegisterHsch2conf1FieldDutystartMask  = 0x80000000
)

// GetDutystart When reg_duty_num_hsch0 reg_duty_cycle_hsch0 and reg_duty_scale_hsch0 has been configured. these register won't take effect until set reg_duty_start_hsch0. this bit is automatically cleared by hardware.
func (r *RegisterHsch2conf1Type) GetDutystart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHsch2conf1FieldDutystartMask) != 0
}

// SetDutystart When reg_duty_num_hsch0 reg_duty_cycle_hsch0 and reg_duty_scale_hsch0 has been configured. these register won't take effect until set reg_duty_start_hsch0. this bit is automatically cleared by hardware.
func (r *RegisterHsch2conf1Type) SetDutystart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHsch2conf1FieldDutystartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHsch2conf1FieldDutystartMask)
	}
}

type RegisterHsch2dutyrType uint32

func (r *RegisterHsch2dutyrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHsch2dutyrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHsch2dutyrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHsch2dutyrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHsch2dutyrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHsch2dutyrFieldDutyrShift = 0
	RegisterHsch2dutyrFieldDutyrMask  = 0x1ffffff
)

// GetDutyr This register represents the current duty cycle of the output signal for high-speed channel %s
func (r *RegisterHsch2dutyrType) GetDutyr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHsch2dutyrFieldDutyrMask) >> RegisterHsch2dutyrFieldDutyrShift)
}

type RegisterHsch3conf0Type uint32

func (r *RegisterHsch3conf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHsch3conf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHsch3conf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHsch3conf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHsch3conf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHsch3conf0FieldTimerselShift = 0
	RegisterHsch3conf0FieldTimerselMask  = 0x3
)

// GetTimersel There are four high speed timers the two bits are used to select one of them for high speed channel0. 2'b00: seletc hstimer0. 2'b01: select hstimer1. 2'b10: select hstimer2. 2'b11: select hstimer3.
func (r *RegisterHsch3conf0Type) GetTimersel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHsch3conf0FieldTimerselMask) >> RegisterHsch3conf0FieldTimerselShift)
}

// SetTimersel There are four high speed timers the two bits are used to select one of them for high speed channel0. 2'b00: seletc hstimer0. 2'b01: select hstimer1. 2'b10: select hstimer2. 2'b11: select hstimer3.
func (r *RegisterHsch3conf0Type) SetTimersel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHsch3conf0FieldTimerselMask)|(uint32(value)<<RegisterHsch3conf0FieldTimerselShift))
}

const (
	RegisterHsch3conf0FieldSigoutenShift = 2
	RegisterHsch3conf0FieldSigoutenMask  = 0x4
)

// GetSigouten This is the output enable control bit for high speed channel0
func (r *RegisterHsch3conf0Type) GetSigouten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHsch3conf0FieldSigoutenMask) != 0
}

// SetSigouten This is the output enable control bit for high speed channel0
func (r *RegisterHsch3conf0Type) SetSigouten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHsch3conf0FieldSigoutenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHsch3conf0FieldSigoutenMask)
	}
}

const (
	RegisterHsch3conf0FieldIdlelvShift = 3
	RegisterHsch3conf0FieldIdlelvMask  = 0x8
)

// GetIdlelv This bit is used to control the output value when high speed channel0 is off.
func (r *RegisterHsch3conf0Type) GetIdlelv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHsch3conf0FieldIdlelvMask) != 0
}

// SetIdlelv This bit is used to control the output value when high speed channel0 is off.
func (r *RegisterHsch3conf0Type) SetIdlelv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHsch3conf0FieldIdlelvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHsch3conf0FieldIdlelvMask)
	}
}

type RegisterHsch3hpointType uint32

func (r *RegisterHsch3hpointType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHsch3hpointType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHsch3hpointType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHsch3hpointType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHsch3hpointType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHsch3hpointFieldHpointShift = 0
	RegisterHsch3hpointFieldHpointMask  = 0xfffff
)

// GetHpoint The output value changes to high when htimerx(x=[0 3]) selected by high speed channel0 has reached reg_hpoint_hsch0[19:0]
func (r *RegisterHsch3hpointType) GetHpoint() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHsch3hpointFieldHpointMask) >> RegisterHsch3hpointFieldHpointShift)
}

// SetHpoint The output value changes to high when htimerx(x=[0 3]) selected by high speed channel0 has reached reg_hpoint_hsch0[19:0]
func (r *RegisterHsch3hpointType) SetHpoint(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHsch3hpointFieldHpointMask)|(uint32(value)<<RegisterHsch3hpointFieldHpointShift))
}

type RegisterHsch3dutyType uint32

func (r *RegisterHsch3dutyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHsch3dutyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHsch3dutyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHsch3dutyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHsch3dutyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHsch3dutyFieldDutyShift = 0
	RegisterHsch3dutyFieldDutyMask  = 0x1ffffff
)

// GetDuty This register represents the current duty of the output signal for high speed channel0.
func (r *RegisterHsch3dutyType) GetDuty() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHsch3dutyFieldDutyMask) >> RegisterHsch3dutyFieldDutyShift)
}

// SetDuty This register represents the current duty of the output signal for high speed channel0.
func (r *RegisterHsch3dutyType) SetDuty(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHsch3dutyFieldDutyMask)|(uint32(value)<<RegisterHsch3dutyFieldDutyShift))
}

type RegisterHsch3conf1Type uint32

func (r *RegisterHsch3conf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHsch3conf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHsch3conf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHsch3conf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHsch3conf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHsch3conf1FieldDutyscaleShift = 0
	RegisterHsch3conf1FieldDutyscaleMask  = 0x3ff
)

// GetDutyscale This register controls the increase or decrease step scale for high speed channel0.
func (r *RegisterHsch3conf1Type) GetDutyscale() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHsch3conf1FieldDutyscaleMask) >> RegisterHsch3conf1FieldDutyscaleShift)
}

// SetDutyscale This register controls the increase or decrease step scale for high speed channel0.
func (r *RegisterHsch3conf1Type) SetDutyscale(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHsch3conf1FieldDutyscaleMask)|(uint32(value)<<RegisterHsch3conf1FieldDutyscaleShift))
}

const (
	RegisterHsch3conf1FieldDutycycleShift = 10
	RegisterHsch3conf1FieldDutycycleMask  = 0xffc00
)

// GetDutycycle This register is used to increase or decrease the duty every reg_duty_cycle_hsch0 cycles for high speed channel0.
func (r *RegisterHsch3conf1Type) GetDutycycle() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHsch3conf1FieldDutycycleMask) >> RegisterHsch3conf1FieldDutycycleShift)
}

// SetDutycycle This register is used to increase or decrease the duty every reg_duty_cycle_hsch0 cycles for high speed channel0.
func (r *RegisterHsch3conf1Type) SetDutycycle(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHsch3conf1FieldDutycycleMask)|(uint32(value)<<RegisterHsch3conf1FieldDutycycleShift))
}

const (
	RegisterHsch3conf1FieldDutynumShift = 20
	RegisterHsch3conf1FieldDutynumMask  = 0x3ff00000
)

// GetDutynum This register is used to control the num of increased or decreased times for high speed channel0.
func (r *RegisterHsch3conf1Type) GetDutynum() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHsch3conf1FieldDutynumMask) >> RegisterHsch3conf1FieldDutynumShift)
}

// SetDutynum This register is used to control the num of increased or decreased times for high speed channel0.
func (r *RegisterHsch3conf1Type) SetDutynum(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHsch3conf1FieldDutynumMask)|(uint32(value)<<RegisterHsch3conf1FieldDutynumShift))
}

const (
	RegisterHsch3conf1FieldDutyincShift = 30
	RegisterHsch3conf1FieldDutyincMask  = 0x40000000
)

// GetDutyinc This register is used to increase the duty of output signal or decrease the duty of output signal for high speed channel0.
func (r *RegisterHsch3conf1Type) GetDutyinc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHsch3conf1FieldDutyincMask) != 0
}

// SetDutyinc This register is used to increase the duty of output signal or decrease the duty of output signal for high speed channel0.
func (r *RegisterHsch3conf1Type) SetDutyinc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHsch3conf1FieldDutyincMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHsch3conf1FieldDutyincMask)
	}
}

const (
	RegisterHsch3conf1FieldDutystartShift = 31
	RegisterHsch3conf1FieldDutystartMask  = 0x80000000
)

// GetDutystart When reg_duty_num_hsch0 reg_duty_cycle_hsch0 and reg_duty_scale_hsch0 has been configured. these register won't take effect until set reg_duty_start_hsch0. this bit is automatically cleared by hardware.
func (r *RegisterHsch3conf1Type) GetDutystart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHsch3conf1FieldDutystartMask) != 0
}

// SetDutystart When reg_duty_num_hsch0 reg_duty_cycle_hsch0 and reg_duty_scale_hsch0 has been configured. these register won't take effect until set reg_duty_start_hsch0. this bit is automatically cleared by hardware.
func (r *RegisterHsch3conf1Type) SetDutystart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHsch3conf1FieldDutystartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHsch3conf1FieldDutystartMask)
	}
}

type RegisterHsch3dutyrType uint32

func (r *RegisterHsch3dutyrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHsch3dutyrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHsch3dutyrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHsch3dutyrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHsch3dutyrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHsch3dutyrFieldDutyrShift = 0
	RegisterHsch3dutyrFieldDutyrMask  = 0x1ffffff
)

// GetDutyr This register represents the current duty cycle of the output signal for high-speed channel %s
func (r *RegisterHsch3dutyrType) GetDutyr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHsch3dutyrFieldDutyrMask) >> RegisterHsch3dutyrFieldDutyrShift)
}

type RegisterHsch4conf0Type uint32

func (r *RegisterHsch4conf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHsch4conf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHsch4conf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHsch4conf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHsch4conf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHsch4conf0FieldTimerselShift = 0
	RegisterHsch4conf0FieldTimerselMask  = 0x3
)

// GetTimersel There are four high speed timers the two bits are used to select one of them for high speed channel0. 2'b00: seletc hstimer0. 2'b01: select hstimer1. 2'b10: select hstimer2. 2'b11: select hstimer3.
func (r *RegisterHsch4conf0Type) GetTimersel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHsch4conf0FieldTimerselMask) >> RegisterHsch4conf0FieldTimerselShift)
}

// SetTimersel There are four high speed timers the two bits are used to select one of them for high speed channel0. 2'b00: seletc hstimer0. 2'b01: select hstimer1. 2'b10: select hstimer2. 2'b11: select hstimer3.
func (r *RegisterHsch4conf0Type) SetTimersel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHsch4conf0FieldTimerselMask)|(uint32(value)<<RegisterHsch4conf0FieldTimerselShift))
}

const (
	RegisterHsch4conf0FieldSigoutenShift = 2
	RegisterHsch4conf0FieldSigoutenMask  = 0x4
)

// GetSigouten This is the output enable control bit for high speed channel0
func (r *RegisterHsch4conf0Type) GetSigouten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHsch4conf0FieldSigoutenMask) != 0
}

// SetSigouten This is the output enable control bit for high speed channel0
func (r *RegisterHsch4conf0Type) SetSigouten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHsch4conf0FieldSigoutenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHsch4conf0FieldSigoutenMask)
	}
}

const (
	RegisterHsch4conf0FieldIdlelvShift = 3
	RegisterHsch4conf0FieldIdlelvMask  = 0x8
)

// GetIdlelv This bit is used to control the output value when high speed channel0 is off.
func (r *RegisterHsch4conf0Type) GetIdlelv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHsch4conf0FieldIdlelvMask) != 0
}

// SetIdlelv This bit is used to control the output value when high speed channel0 is off.
func (r *RegisterHsch4conf0Type) SetIdlelv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHsch4conf0FieldIdlelvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHsch4conf0FieldIdlelvMask)
	}
}

type RegisterHsch4hpointType uint32

func (r *RegisterHsch4hpointType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHsch4hpointType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHsch4hpointType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHsch4hpointType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHsch4hpointType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHsch4hpointFieldHpointShift = 0
	RegisterHsch4hpointFieldHpointMask  = 0xfffff
)

// GetHpoint The output value changes to high when htimerx(x=[0 3]) selected by high speed channel0 has reached reg_hpoint_hsch0[19:0]
func (r *RegisterHsch4hpointType) GetHpoint() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHsch4hpointFieldHpointMask) >> RegisterHsch4hpointFieldHpointShift)
}

// SetHpoint The output value changes to high when htimerx(x=[0 3]) selected by high speed channel0 has reached reg_hpoint_hsch0[19:0]
func (r *RegisterHsch4hpointType) SetHpoint(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHsch4hpointFieldHpointMask)|(uint32(value)<<RegisterHsch4hpointFieldHpointShift))
}

type RegisterHsch4dutyType uint32

func (r *RegisterHsch4dutyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHsch4dutyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHsch4dutyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHsch4dutyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHsch4dutyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHsch4dutyFieldDutyShift = 0
	RegisterHsch4dutyFieldDutyMask  = 0x1ffffff
)

// GetDuty This register represents the current duty of the output signal for high speed channel0.
func (r *RegisterHsch4dutyType) GetDuty() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHsch4dutyFieldDutyMask) >> RegisterHsch4dutyFieldDutyShift)
}

// SetDuty This register represents the current duty of the output signal for high speed channel0.
func (r *RegisterHsch4dutyType) SetDuty(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHsch4dutyFieldDutyMask)|(uint32(value)<<RegisterHsch4dutyFieldDutyShift))
}

type RegisterHsch4conf1Type uint32

func (r *RegisterHsch4conf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHsch4conf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHsch4conf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHsch4conf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHsch4conf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHsch4conf1FieldDutyscaleShift = 0
	RegisterHsch4conf1FieldDutyscaleMask  = 0x3ff
)

// GetDutyscale This register controls the increase or decrease step scale for high speed channel0.
func (r *RegisterHsch4conf1Type) GetDutyscale() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHsch4conf1FieldDutyscaleMask) >> RegisterHsch4conf1FieldDutyscaleShift)
}

// SetDutyscale This register controls the increase or decrease step scale for high speed channel0.
func (r *RegisterHsch4conf1Type) SetDutyscale(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHsch4conf1FieldDutyscaleMask)|(uint32(value)<<RegisterHsch4conf1FieldDutyscaleShift))
}

const (
	RegisterHsch4conf1FieldDutycycleShift = 10
	RegisterHsch4conf1FieldDutycycleMask  = 0xffc00
)

// GetDutycycle This register is used to increase or decrease the duty every reg_duty_cycle_hsch0 cycles for high speed channel0.
func (r *RegisterHsch4conf1Type) GetDutycycle() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHsch4conf1FieldDutycycleMask) >> RegisterHsch4conf1FieldDutycycleShift)
}

// SetDutycycle This register is used to increase or decrease the duty every reg_duty_cycle_hsch0 cycles for high speed channel0.
func (r *RegisterHsch4conf1Type) SetDutycycle(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHsch4conf1FieldDutycycleMask)|(uint32(value)<<RegisterHsch4conf1FieldDutycycleShift))
}

const (
	RegisterHsch4conf1FieldDutynumShift = 20
	RegisterHsch4conf1FieldDutynumMask  = 0x3ff00000
)

// GetDutynum This register is used to control the num of increased or decreased times for high speed channel0.
func (r *RegisterHsch4conf1Type) GetDutynum() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHsch4conf1FieldDutynumMask) >> RegisterHsch4conf1FieldDutynumShift)
}

// SetDutynum This register is used to control the num of increased or decreased times for high speed channel0.
func (r *RegisterHsch4conf1Type) SetDutynum(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHsch4conf1FieldDutynumMask)|(uint32(value)<<RegisterHsch4conf1FieldDutynumShift))
}

const (
	RegisterHsch4conf1FieldDutyincShift = 30
	RegisterHsch4conf1FieldDutyincMask  = 0x40000000
)

// GetDutyinc This register is used to increase the duty of output signal or decrease the duty of output signal for high speed channel0.
func (r *RegisterHsch4conf1Type) GetDutyinc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHsch4conf1FieldDutyincMask) != 0
}

// SetDutyinc This register is used to increase the duty of output signal or decrease the duty of output signal for high speed channel0.
func (r *RegisterHsch4conf1Type) SetDutyinc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHsch4conf1FieldDutyincMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHsch4conf1FieldDutyincMask)
	}
}

const (
	RegisterHsch4conf1FieldDutystartShift = 31
	RegisterHsch4conf1FieldDutystartMask  = 0x80000000
)

// GetDutystart When reg_duty_num_hsch0 reg_duty_cycle_hsch0 and reg_duty_scale_hsch0 has been configured. these register won't take effect until set reg_duty_start_hsch0. this bit is automatically cleared by hardware.
func (r *RegisterHsch4conf1Type) GetDutystart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHsch4conf1FieldDutystartMask) != 0
}

// SetDutystart When reg_duty_num_hsch0 reg_duty_cycle_hsch0 and reg_duty_scale_hsch0 has been configured. these register won't take effect until set reg_duty_start_hsch0. this bit is automatically cleared by hardware.
func (r *RegisterHsch4conf1Type) SetDutystart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHsch4conf1FieldDutystartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHsch4conf1FieldDutystartMask)
	}
}

type RegisterHsch4dutyrType uint32

func (r *RegisterHsch4dutyrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHsch4dutyrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHsch4dutyrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHsch4dutyrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHsch4dutyrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHsch4dutyrFieldDutyrShift = 0
	RegisterHsch4dutyrFieldDutyrMask  = 0x1ffffff
)

// GetDutyr This register represents the current duty cycle of the output signal for high-speed channel %s
func (r *RegisterHsch4dutyrType) GetDutyr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHsch4dutyrFieldDutyrMask) >> RegisterHsch4dutyrFieldDutyrShift)
}

type RegisterHsch5conf0Type uint32

func (r *RegisterHsch5conf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHsch5conf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHsch5conf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHsch5conf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHsch5conf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHsch5conf0FieldTimerselShift = 0
	RegisterHsch5conf0FieldTimerselMask  = 0x3
)

// GetTimersel There are four high speed timers the two bits are used to select one of them for high speed channel0. 2'b00: seletc hstimer0. 2'b01: select hstimer1. 2'b10: select hstimer2. 2'b11: select hstimer3.
func (r *RegisterHsch5conf0Type) GetTimersel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHsch5conf0FieldTimerselMask) >> RegisterHsch5conf0FieldTimerselShift)
}

// SetTimersel There are four high speed timers the two bits are used to select one of them for high speed channel0. 2'b00: seletc hstimer0. 2'b01: select hstimer1. 2'b10: select hstimer2. 2'b11: select hstimer3.
func (r *RegisterHsch5conf0Type) SetTimersel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHsch5conf0FieldTimerselMask)|(uint32(value)<<RegisterHsch5conf0FieldTimerselShift))
}

const (
	RegisterHsch5conf0FieldSigoutenShift = 2
	RegisterHsch5conf0FieldSigoutenMask  = 0x4
)

// GetSigouten This is the output enable control bit for high speed channel0
func (r *RegisterHsch5conf0Type) GetSigouten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHsch5conf0FieldSigoutenMask) != 0
}

// SetSigouten This is the output enable control bit for high speed channel0
func (r *RegisterHsch5conf0Type) SetSigouten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHsch5conf0FieldSigoutenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHsch5conf0FieldSigoutenMask)
	}
}

const (
	RegisterHsch5conf0FieldIdlelvShift = 3
	RegisterHsch5conf0FieldIdlelvMask  = 0x8
)

// GetIdlelv This bit is used to control the output value when high speed channel0 is off.
func (r *RegisterHsch5conf0Type) GetIdlelv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHsch5conf0FieldIdlelvMask) != 0
}

// SetIdlelv This bit is used to control the output value when high speed channel0 is off.
func (r *RegisterHsch5conf0Type) SetIdlelv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHsch5conf0FieldIdlelvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHsch5conf0FieldIdlelvMask)
	}
}

type RegisterHsch5hpointType uint32

func (r *RegisterHsch5hpointType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHsch5hpointType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHsch5hpointType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHsch5hpointType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHsch5hpointType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHsch5hpointFieldHpointShift = 0
	RegisterHsch5hpointFieldHpointMask  = 0xfffff
)

// GetHpoint The output value changes to high when htimerx(x=[0 3]) selected by high speed channel0 has reached reg_hpoint_hsch0[19:0]
func (r *RegisterHsch5hpointType) GetHpoint() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHsch5hpointFieldHpointMask) >> RegisterHsch5hpointFieldHpointShift)
}

// SetHpoint The output value changes to high when htimerx(x=[0 3]) selected by high speed channel0 has reached reg_hpoint_hsch0[19:0]
func (r *RegisterHsch5hpointType) SetHpoint(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHsch5hpointFieldHpointMask)|(uint32(value)<<RegisterHsch5hpointFieldHpointShift))
}

type RegisterHsch5dutyType uint32

func (r *RegisterHsch5dutyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHsch5dutyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHsch5dutyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHsch5dutyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHsch5dutyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHsch5dutyFieldDutyShift = 0
	RegisterHsch5dutyFieldDutyMask  = 0x1ffffff
)

// GetDuty This register represents the current duty of the output signal for high speed channel0.
func (r *RegisterHsch5dutyType) GetDuty() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHsch5dutyFieldDutyMask) >> RegisterHsch5dutyFieldDutyShift)
}

// SetDuty This register represents the current duty of the output signal for high speed channel0.
func (r *RegisterHsch5dutyType) SetDuty(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHsch5dutyFieldDutyMask)|(uint32(value)<<RegisterHsch5dutyFieldDutyShift))
}

type RegisterHsch5conf1Type uint32

func (r *RegisterHsch5conf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHsch5conf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHsch5conf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHsch5conf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHsch5conf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHsch5conf1FieldDutyscaleShift = 0
	RegisterHsch5conf1FieldDutyscaleMask  = 0x3ff
)

// GetDutyscale This register controls the increase or decrease step scale for high speed channel0.
func (r *RegisterHsch5conf1Type) GetDutyscale() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHsch5conf1FieldDutyscaleMask) >> RegisterHsch5conf1FieldDutyscaleShift)
}

// SetDutyscale This register controls the increase or decrease step scale for high speed channel0.
func (r *RegisterHsch5conf1Type) SetDutyscale(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHsch5conf1FieldDutyscaleMask)|(uint32(value)<<RegisterHsch5conf1FieldDutyscaleShift))
}

const (
	RegisterHsch5conf1FieldDutycycleShift = 10
	RegisterHsch5conf1FieldDutycycleMask  = 0xffc00
)

// GetDutycycle This register is used to increase or decrease the duty every reg_duty_cycle_hsch0 cycles for high speed channel0.
func (r *RegisterHsch5conf1Type) GetDutycycle() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHsch5conf1FieldDutycycleMask) >> RegisterHsch5conf1FieldDutycycleShift)
}

// SetDutycycle This register is used to increase or decrease the duty every reg_duty_cycle_hsch0 cycles for high speed channel0.
func (r *RegisterHsch5conf1Type) SetDutycycle(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHsch5conf1FieldDutycycleMask)|(uint32(value)<<RegisterHsch5conf1FieldDutycycleShift))
}

const (
	RegisterHsch5conf1FieldDutynumShift = 20
	RegisterHsch5conf1FieldDutynumMask  = 0x3ff00000
)

// GetDutynum This register is used to control the num of increased or decreased times for high speed channel0.
func (r *RegisterHsch5conf1Type) GetDutynum() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHsch5conf1FieldDutynumMask) >> RegisterHsch5conf1FieldDutynumShift)
}

// SetDutynum This register is used to control the num of increased or decreased times for high speed channel0.
func (r *RegisterHsch5conf1Type) SetDutynum(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHsch5conf1FieldDutynumMask)|(uint32(value)<<RegisterHsch5conf1FieldDutynumShift))
}

const (
	RegisterHsch5conf1FieldDutyincShift = 30
	RegisterHsch5conf1FieldDutyincMask  = 0x40000000
)

// GetDutyinc This register is used to increase the duty of output signal or decrease the duty of output signal for high speed channel0.
func (r *RegisterHsch5conf1Type) GetDutyinc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHsch5conf1FieldDutyincMask) != 0
}

// SetDutyinc This register is used to increase the duty of output signal or decrease the duty of output signal for high speed channel0.
func (r *RegisterHsch5conf1Type) SetDutyinc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHsch5conf1FieldDutyincMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHsch5conf1FieldDutyincMask)
	}
}

const (
	RegisterHsch5conf1FieldDutystartShift = 31
	RegisterHsch5conf1FieldDutystartMask  = 0x80000000
)

// GetDutystart When reg_duty_num_hsch0 reg_duty_cycle_hsch0 and reg_duty_scale_hsch0 has been configured. these register won't take effect until set reg_duty_start_hsch0. this bit is automatically cleared by hardware.
func (r *RegisterHsch5conf1Type) GetDutystart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHsch5conf1FieldDutystartMask) != 0
}

// SetDutystart When reg_duty_num_hsch0 reg_duty_cycle_hsch0 and reg_duty_scale_hsch0 has been configured. these register won't take effect until set reg_duty_start_hsch0. this bit is automatically cleared by hardware.
func (r *RegisterHsch5conf1Type) SetDutystart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHsch5conf1FieldDutystartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHsch5conf1FieldDutystartMask)
	}
}

type RegisterHsch5dutyrType uint32

func (r *RegisterHsch5dutyrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHsch5dutyrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHsch5dutyrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHsch5dutyrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHsch5dutyrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHsch5dutyrFieldDutyrShift = 0
	RegisterHsch5dutyrFieldDutyrMask  = 0x1ffffff
)

// GetDutyr This register represents the current duty cycle of the output signal for high-speed channel %s
func (r *RegisterHsch5dutyrType) GetDutyr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHsch5dutyrFieldDutyrMask) >> RegisterHsch5dutyrFieldDutyrShift)
}

type RegisterHsch6conf0Type uint32

func (r *RegisterHsch6conf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHsch6conf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHsch6conf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHsch6conf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHsch6conf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHsch6conf0FieldTimerselShift = 0
	RegisterHsch6conf0FieldTimerselMask  = 0x3
)

// GetTimersel There are four high speed timers the two bits are used to select one of them for high speed channel0. 2'b00: seletc hstimer0. 2'b01: select hstimer1. 2'b10: select hstimer2. 2'b11: select hstimer3.
func (r *RegisterHsch6conf0Type) GetTimersel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHsch6conf0FieldTimerselMask) >> RegisterHsch6conf0FieldTimerselShift)
}

// SetTimersel There are four high speed timers the two bits are used to select one of them for high speed channel0. 2'b00: seletc hstimer0. 2'b01: select hstimer1. 2'b10: select hstimer2. 2'b11: select hstimer3.
func (r *RegisterHsch6conf0Type) SetTimersel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHsch6conf0FieldTimerselMask)|(uint32(value)<<RegisterHsch6conf0FieldTimerselShift))
}

const (
	RegisterHsch6conf0FieldSigoutenShift = 2
	RegisterHsch6conf0FieldSigoutenMask  = 0x4
)

// GetSigouten This is the output enable control bit for high speed channel0
func (r *RegisterHsch6conf0Type) GetSigouten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHsch6conf0FieldSigoutenMask) != 0
}

// SetSigouten This is the output enable control bit for high speed channel0
func (r *RegisterHsch6conf0Type) SetSigouten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHsch6conf0FieldSigoutenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHsch6conf0FieldSigoutenMask)
	}
}

const (
	RegisterHsch6conf0FieldIdlelvShift = 3
	RegisterHsch6conf0FieldIdlelvMask  = 0x8
)

// GetIdlelv This bit is used to control the output value when high speed channel0 is off.
func (r *RegisterHsch6conf0Type) GetIdlelv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHsch6conf0FieldIdlelvMask) != 0
}

// SetIdlelv This bit is used to control the output value when high speed channel0 is off.
func (r *RegisterHsch6conf0Type) SetIdlelv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHsch6conf0FieldIdlelvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHsch6conf0FieldIdlelvMask)
	}
}

type RegisterHsch6hpointType uint32

func (r *RegisterHsch6hpointType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHsch6hpointType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHsch6hpointType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHsch6hpointType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHsch6hpointType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHsch6hpointFieldHpointShift = 0
	RegisterHsch6hpointFieldHpointMask  = 0xfffff
)

// GetHpoint The output value changes to high when htimerx(x=[0 3]) selected by high speed channel0 has reached reg_hpoint_hsch0[19:0]
func (r *RegisterHsch6hpointType) GetHpoint() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHsch6hpointFieldHpointMask) >> RegisterHsch6hpointFieldHpointShift)
}

// SetHpoint The output value changes to high when htimerx(x=[0 3]) selected by high speed channel0 has reached reg_hpoint_hsch0[19:0]
func (r *RegisterHsch6hpointType) SetHpoint(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHsch6hpointFieldHpointMask)|(uint32(value)<<RegisterHsch6hpointFieldHpointShift))
}

type RegisterHsch6dutyType uint32

func (r *RegisterHsch6dutyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHsch6dutyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHsch6dutyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHsch6dutyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHsch6dutyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHsch6dutyFieldDutyShift = 0
	RegisterHsch6dutyFieldDutyMask  = 0x1ffffff
)

// GetDuty This register represents the current duty of the output signal for high speed channel0.
func (r *RegisterHsch6dutyType) GetDuty() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHsch6dutyFieldDutyMask) >> RegisterHsch6dutyFieldDutyShift)
}

// SetDuty This register represents the current duty of the output signal for high speed channel0.
func (r *RegisterHsch6dutyType) SetDuty(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHsch6dutyFieldDutyMask)|(uint32(value)<<RegisterHsch6dutyFieldDutyShift))
}

type RegisterHsch6conf1Type uint32

func (r *RegisterHsch6conf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHsch6conf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHsch6conf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHsch6conf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHsch6conf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHsch6conf1FieldDutyscaleShift = 0
	RegisterHsch6conf1FieldDutyscaleMask  = 0x3ff
)

// GetDutyscale This register controls the increase or decrease step scale for high speed channel0.
func (r *RegisterHsch6conf1Type) GetDutyscale() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHsch6conf1FieldDutyscaleMask) >> RegisterHsch6conf1FieldDutyscaleShift)
}

// SetDutyscale This register controls the increase or decrease step scale for high speed channel0.
func (r *RegisterHsch6conf1Type) SetDutyscale(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHsch6conf1FieldDutyscaleMask)|(uint32(value)<<RegisterHsch6conf1FieldDutyscaleShift))
}

const (
	RegisterHsch6conf1FieldDutycycleShift = 10
	RegisterHsch6conf1FieldDutycycleMask  = 0xffc00
)

// GetDutycycle This register is used to increase or decrease the duty every reg_duty_cycle_hsch0 cycles for high speed channel0.
func (r *RegisterHsch6conf1Type) GetDutycycle() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHsch6conf1FieldDutycycleMask) >> RegisterHsch6conf1FieldDutycycleShift)
}

// SetDutycycle This register is used to increase or decrease the duty every reg_duty_cycle_hsch0 cycles for high speed channel0.
func (r *RegisterHsch6conf1Type) SetDutycycle(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHsch6conf1FieldDutycycleMask)|(uint32(value)<<RegisterHsch6conf1FieldDutycycleShift))
}

const (
	RegisterHsch6conf1FieldDutynumShift = 20
	RegisterHsch6conf1FieldDutynumMask  = 0x3ff00000
)

// GetDutynum This register is used to control the num of increased or decreased times for high speed channel0.
func (r *RegisterHsch6conf1Type) GetDutynum() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHsch6conf1FieldDutynumMask) >> RegisterHsch6conf1FieldDutynumShift)
}

// SetDutynum This register is used to control the num of increased or decreased times for high speed channel0.
func (r *RegisterHsch6conf1Type) SetDutynum(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHsch6conf1FieldDutynumMask)|(uint32(value)<<RegisterHsch6conf1FieldDutynumShift))
}

const (
	RegisterHsch6conf1FieldDutyincShift = 30
	RegisterHsch6conf1FieldDutyincMask  = 0x40000000
)

// GetDutyinc This register is used to increase the duty of output signal or decrease the duty of output signal for high speed channel0.
func (r *RegisterHsch6conf1Type) GetDutyinc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHsch6conf1FieldDutyincMask) != 0
}

// SetDutyinc This register is used to increase the duty of output signal or decrease the duty of output signal for high speed channel0.
func (r *RegisterHsch6conf1Type) SetDutyinc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHsch6conf1FieldDutyincMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHsch6conf1FieldDutyincMask)
	}
}

const (
	RegisterHsch6conf1FieldDutystartShift = 31
	RegisterHsch6conf1FieldDutystartMask  = 0x80000000
)

// GetDutystart When reg_duty_num_hsch0 reg_duty_cycle_hsch0 and reg_duty_scale_hsch0 has been configured. these register won't take effect until set reg_duty_start_hsch0. this bit is automatically cleared by hardware.
func (r *RegisterHsch6conf1Type) GetDutystart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHsch6conf1FieldDutystartMask) != 0
}

// SetDutystart When reg_duty_num_hsch0 reg_duty_cycle_hsch0 and reg_duty_scale_hsch0 has been configured. these register won't take effect until set reg_duty_start_hsch0. this bit is automatically cleared by hardware.
func (r *RegisterHsch6conf1Type) SetDutystart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHsch6conf1FieldDutystartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHsch6conf1FieldDutystartMask)
	}
}

type RegisterHsch6dutyrType uint32

func (r *RegisterHsch6dutyrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHsch6dutyrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHsch6dutyrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHsch6dutyrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHsch6dutyrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHsch6dutyrFieldDutyrShift = 0
	RegisterHsch6dutyrFieldDutyrMask  = 0x1ffffff
)

// GetDutyr This register represents the current duty cycle of the output signal for high-speed channel %s
func (r *RegisterHsch6dutyrType) GetDutyr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHsch6dutyrFieldDutyrMask) >> RegisterHsch6dutyrFieldDutyrShift)
}

type RegisterHsch7conf0Type uint32

func (r *RegisterHsch7conf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHsch7conf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHsch7conf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHsch7conf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHsch7conf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHsch7conf0FieldTimerselShift = 0
	RegisterHsch7conf0FieldTimerselMask  = 0x3
)

// GetTimersel There are four high speed timers the two bits are used to select one of them for high speed channel0. 2'b00: seletc hstimer0. 2'b01: select hstimer1. 2'b10: select hstimer2. 2'b11: select hstimer3.
func (r *RegisterHsch7conf0Type) GetTimersel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHsch7conf0FieldTimerselMask) >> RegisterHsch7conf0FieldTimerselShift)
}

// SetTimersel There are four high speed timers the two bits are used to select one of them for high speed channel0. 2'b00: seletc hstimer0. 2'b01: select hstimer1. 2'b10: select hstimer2. 2'b11: select hstimer3.
func (r *RegisterHsch7conf0Type) SetTimersel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHsch7conf0FieldTimerselMask)|(uint32(value)<<RegisterHsch7conf0FieldTimerselShift))
}

const (
	RegisterHsch7conf0FieldSigoutenShift = 2
	RegisterHsch7conf0FieldSigoutenMask  = 0x4
)

// GetSigouten This is the output enable control bit for high speed channel0
func (r *RegisterHsch7conf0Type) GetSigouten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHsch7conf0FieldSigoutenMask) != 0
}

// SetSigouten This is the output enable control bit for high speed channel0
func (r *RegisterHsch7conf0Type) SetSigouten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHsch7conf0FieldSigoutenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHsch7conf0FieldSigoutenMask)
	}
}

const (
	RegisterHsch7conf0FieldIdlelvShift = 3
	RegisterHsch7conf0FieldIdlelvMask  = 0x8
)

// GetIdlelv This bit is used to control the output value when high speed channel0 is off.
func (r *RegisterHsch7conf0Type) GetIdlelv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHsch7conf0FieldIdlelvMask) != 0
}

// SetIdlelv This bit is used to control the output value when high speed channel0 is off.
func (r *RegisterHsch7conf0Type) SetIdlelv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHsch7conf0FieldIdlelvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHsch7conf0FieldIdlelvMask)
	}
}

type RegisterHsch7hpointType uint32

func (r *RegisterHsch7hpointType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHsch7hpointType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHsch7hpointType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHsch7hpointType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHsch7hpointType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHsch7hpointFieldHpointShift = 0
	RegisterHsch7hpointFieldHpointMask  = 0xfffff
)

// GetHpoint The output value changes to high when htimerx(x=[0 3]) selected by high speed channel0 has reached reg_hpoint_hsch0[19:0]
func (r *RegisterHsch7hpointType) GetHpoint() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHsch7hpointFieldHpointMask) >> RegisterHsch7hpointFieldHpointShift)
}

// SetHpoint The output value changes to high when htimerx(x=[0 3]) selected by high speed channel0 has reached reg_hpoint_hsch0[19:0]
func (r *RegisterHsch7hpointType) SetHpoint(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHsch7hpointFieldHpointMask)|(uint32(value)<<RegisterHsch7hpointFieldHpointShift))
}

type RegisterHsch7dutyType uint32

func (r *RegisterHsch7dutyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHsch7dutyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHsch7dutyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHsch7dutyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHsch7dutyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHsch7dutyFieldDutyShift = 0
	RegisterHsch7dutyFieldDutyMask  = 0x1ffffff
)

// GetDuty This register represents the current duty of the output signal for high speed channel0.
func (r *RegisterHsch7dutyType) GetDuty() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHsch7dutyFieldDutyMask) >> RegisterHsch7dutyFieldDutyShift)
}

// SetDuty This register represents the current duty of the output signal for high speed channel0.
func (r *RegisterHsch7dutyType) SetDuty(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHsch7dutyFieldDutyMask)|(uint32(value)<<RegisterHsch7dutyFieldDutyShift))
}

type RegisterHsch7conf1Type uint32

func (r *RegisterHsch7conf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHsch7conf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHsch7conf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHsch7conf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHsch7conf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHsch7conf1FieldDutyscaleShift = 0
	RegisterHsch7conf1FieldDutyscaleMask  = 0x3ff
)

// GetDutyscale This register controls the increase or decrease step scale for high speed channel0.
func (r *RegisterHsch7conf1Type) GetDutyscale() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHsch7conf1FieldDutyscaleMask) >> RegisterHsch7conf1FieldDutyscaleShift)
}

// SetDutyscale This register controls the increase or decrease step scale for high speed channel0.
func (r *RegisterHsch7conf1Type) SetDutyscale(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHsch7conf1FieldDutyscaleMask)|(uint32(value)<<RegisterHsch7conf1FieldDutyscaleShift))
}

const (
	RegisterHsch7conf1FieldDutycycleShift = 10
	RegisterHsch7conf1FieldDutycycleMask  = 0xffc00
)

// GetDutycycle This register is used to increase or decrease the duty every reg_duty_cycle_hsch0 cycles for high speed channel0.
func (r *RegisterHsch7conf1Type) GetDutycycle() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHsch7conf1FieldDutycycleMask) >> RegisterHsch7conf1FieldDutycycleShift)
}

// SetDutycycle This register is used to increase or decrease the duty every reg_duty_cycle_hsch0 cycles for high speed channel0.
func (r *RegisterHsch7conf1Type) SetDutycycle(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHsch7conf1FieldDutycycleMask)|(uint32(value)<<RegisterHsch7conf1FieldDutycycleShift))
}

const (
	RegisterHsch7conf1FieldDutynumShift = 20
	RegisterHsch7conf1FieldDutynumMask  = 0x3ff00000
)

// GetDutynum This register is used to control the num of increased or decreased times for high speed channel0.
func (r *RegisterHsch7conf1Type) GetDutynum() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHsch7conf1FieldDutynumMask) >> RegisterHsch7conf1FieldDutynumShift)
}

// SetDutynum This register is used to control the num of increased or decreased times for high speed channel0.
func (r *RegisterHsch7conf1Type) SetDutynum(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHsch7conf1FieldDutynumMask)|(uint32(value)<<RegisterHsch7conf1FieldDutynumShift))
}

const (
	RegisterHsch7conf1FieldDutyincShift = 30
	RegisterHsch7conf1FieldDutyincMask  = 0x40000000
)

// GetDutyinc This register is used to increase the duty of output signal or decrease the duty of output signal for high speed channel0.
func (r *RegisterHsch7conf1Type) GetDutyinc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHsch7conf1FieldDutyincMask) != 0
}

// SetDutyinc This register is used to increase the duty of output signal or decrease the duty of output signal for high speed channel0.
func (r *RegisterHsch7conf1Type) SetDutyinc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHsch7conf1FieldDutyincMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHsch7conf1FieldDutyincMask)
	}
}

const (
	RegisterHsch7conf1FieldDutystartShift = 31
	RegisterHsch7conf1FieldDutystartMask  = 0x80000000
)

// GetDutystart When reg_duty_num_hsch0 reg_duty_cycle_hsch0 and reg_duty_scale_hsch0 has been configured. these register won't take effect until set reg_duty_start_hsch0. this bit is automatically cleared by hardware.
func (r *RegisterHsch7conf1Type) GetDutystart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHsch7conf1FieldDutystartMask) != 0
}

// SetDutystart When reg_duty_num_hsch0 reg_duty_cycle_hsch0 and reg_duty_scale_hsch0 has been configured. these register won't take effect until set reg_duty_start_hsch0. this bit is automatically cleared by hardware.
func (r *RegisterHsch7conf1Type) SetDutystart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHsch7conf1FieldDutystartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHsch7conf1FieldDutystartMask)
	}
}

type RegisterHsch7dutyrType uint32

func (r *RegisterHsch7dutyrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHsch7dutyrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHsch7dutyrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHsch7dutyrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHsch7dutyrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHsch7dutyrFieldDutyrShift = 0
	RegisterHsch7dutyrFieldDutyrMask  = 0x1ffffff
)

// GetDutyr This register represents the current duty cycle of the output signal for high-speed channel %s
func (r *RegisterHsch7dutyrType) GetDutyr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHsch7dutyrFieldDutyrMask) >> RegisterHsch7dutyrFieldDutyrShift)
}

type RegisterLsch0conf0Type uint32

func (r *RegisterLsch0conf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLsch0conf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLsch0conf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLsch0conf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLsch0conf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLsch0conf0FieldTimerselShift = 0
	RegisterLsch0conf0FieldTimerselMask  = 0x3
)

// GetTimersel There are four low speed timers the two bits are used to select one of them for low speed channel0. 2'b00: seletc lstimer0. 2'b01: select lstimer1. 2'b10: select lstimer2. 2'b11: select lstimer3.
func (r *RegisterLsch0conf0Type) GetTimersel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLsch0conf0FieldTimerselMask) >> RegisterLsch0conf0FieldTimerselShift)
}

// SetTimersel There are four low speed timers the two bits are used to select one of them for low speed channel0. 2'b00: seletc lstimer0. 2'b01: select lstimer1. 2'b10: select lstimer2. 2'b11: select lstimer3.
func (r *RegisterLsch0conf0Type) SetTimersel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLsch0conf0FieldTimerselMask)|(uint32(value)<<RegisterLsch0conf0FieldTimerselShift))
}

const (
	RegisterLsch0conf0FieldSigoutenShift = 2
	RegisterLsch0conf0FieldSigoutenMask  = 0x4
)

// GetSigouten This is the output enable control bit for low speed channel0.
func (r *RegisterLsch0conf0Type) GetSigouten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLsch0conf0FieldSigoutenMask) != 0
}

// SetSigouten This is the output enable control bit for low speed channel0.
func (r *RegisterLsch0conf0Type) SetSigouten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLsch0conf0FieldSigoutenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLsch0conf0FieldSigoutenMask)
	}
}

const (
	RegisterLsch0conf0FieldIdlelvShift = 3
	RegisterLsch0conf0FieldIdlelvMask  = 0x8
)

// GetIdlelv This bit is used to control the output value when low speed channel0 is off.
func (r *RegisterLsch0conf0Type) GetIdlelv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLsch0conf0FieldIdlelvMask) != 0
}

// SetIdlelv This bit is used to control the output value when low speed channel0 is off.
func (r *RegisterLsch0conf0Type) SetIdlelv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLsch0conf0FieldIdlelvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLsch0conf0FieldIdlelvMask)
	}
}

const (
	RegisterLsch0conf0FieldParaupShift = 4
	RegisterLsch0conf0FieldParaupMask  = 0x10
)

// GetParaup This bit is used to update register LEDC_LSCH0_HPOINT and LEDC_LSCH0_DUTY for low speed channel0.
func (r *RegisterLsch0conf0Type) GetParaup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLsch0conf0FieldParaupMask) != 0
}

// SetParaup This bit is used to update register LEDC_LSCH0_HPOINT and LEDC_LSCH0_DUTY for low speed channel0.
func (r *RegisterLsch0conf0Type) SetParaup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLsch0conf0FieldParaupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLsch0conf0FieldParaupMask)
	}
}

type RegisterLsch0hpointType uint32

func (r *RegisterLsch0hpointType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLsch0hpointType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLsch0hpointType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLsch0hpointType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLsch0hpointType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLsch0hpointFieldHpointShift = 0
	RegisterLsch0hpointFieldHpointMask  = 0xfffff
)

// GetHpoint The output value changes to high when lstimerx(x=[0 3]) selected by low speed channel0 has reached reg_hpoint_lsch0[19:0]
func (r *RegisterLsch0hpointType) GetHpoint() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLsch0hpointFieldHpointMask) >> RegisterLsch0hpointFieldHpointShift)
}

// SetHpoint The output value changes to high when lstimerx(x=[0 3]) selected by low speed channel0 has reached reg_hpoint_lsch0[19:0]
func (r *RegisterLsch0hpointType) SetHpoint(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLsch0hpointFieldHpointMask)|(uint32(value)<<RegisterLsch0hpointFieldHpointShift))
}

type RegisterLsch0dutyType uint32

func (r *RegisterLsch0dutyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLsch0dutyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLsch0dutyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLsch0dutyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLsch0dutyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLsch0dutyFieldDutyShift = 0
	RegisterLsch0dutyFieldDutyMask  = 0x1ffffff
)

// GetDuty This register represents the current duty of the output signal for low speed channel0.
func (r *RegisterLsch0dutyType) GetDuty() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLsch0dutyFieldDutyMask) >> RegisterLsch0dutyFieldDutyShift)
}

// SetDuty This register represents the current duty of the output signal for low speed channel0.
func (r *RegisterLsch0dutyType) SetDuty(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLsch0dutyFieldDutyMask)|(uint32(value)<<RegisterLsch0dutyFieldDutyShift))
}

type RegisterLsch0conf1Type uint32

func (r *RegisterLsch0conf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLsch0conf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLsch0conf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLsch0conf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLsch0conf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLsch0conf1FieldDutyscaleShift = 0
	RegisterLsch0conf1FieldDutyscaleMask  = 0x3ff
)

// GetDutyscale This register controls the increase or decrease step scale for low speed channel0.
func (r *RegisterLsch0conf1Type) GetDutyscale() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLsch0conf1FieldDutyscaleMask) >> RegisterLsch0conf1FieldDutyscaleShift)
}

// SetDutyscale This register controls the increase or decrease step scale for low speed channel0.
func (r *RegisterLsch0conf1Type) SetDutyscale(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLsch0conf1FieldDutyscaleMask)|(uint32(value)<<RegisterLsch0conf1FieldDutyscaleShift))
}

const (
	RegisterLsch0conf1FieldDutycycleShift = 10
	RegisterLsch0conf1FieldDutycycleMask  = 0xffc00
)

// GetDutycycle This register is used to increase or decrease the duty every reg_duty_cycle_lsch0 cycles for low speed channel0.
func (r *RegisterLsch0conf1Type) GetDutycycle() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLsch0conf1FieldDutycycleMask) >> RegisterLsch0conf1FieldDutycycleShift)
}

// SetDutycycle This register is used to increase or decrease the duty every reg_duty_cycle_lsch0 cycles for low speed channel0.
func (r *RegisterLsch0conf1Type) SetDutycycle(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLsch0conf1FieldDutycycleMask)|(uint32(value)<<RegisterLsch0conf1FieldDutycycleShift))
}

const (
	RegisterLsch0conf1FieldDutynumShift = 20
	RegisterLsch0conf1FieldDutynumMask  = 0x3ff00000
)

// GetDutynum This register is used to control the num of increased or decreased times for low speed channel6.
func (r *RegisterLsch0conf1Type) GetDutynum() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLsch0conf1FieldDutynumMask) >> RegisterLsch0conf1FieldDutynumShift)
}

// SetDutynum This register is used to control the num of increased or decreased times for low speed channel6.
func (r *RegisterLsch0conf1Type) SetDutynum(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLsch0conf1FieldDutynumMask)|(uint32(value)<<RegisterLsch0conf1FieldDutynumShift))
}

const (
	RegisterLsch0conf1FieldDutyincShift = 30
	RegisterLsch0conf1FieldDutyincMask  = 0x40000000
)

// GetDutyinc This register is used to increase the duty of output signal or decrease the duty of output signal for low speed channel6.
func (r *RegisterLsch0conf1Type) GetDutyinc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLsch0conf1FieldDutyincMask) != 0
}

// SetDutyinc This register is used to increase the duty of output signal or decrease the duty of output signal for low speed channel6.
func (r *RegisterLsch0conf1Type) SetDutyinc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLsch0conf1FieldDutyincMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLsch0conf1FieldDutyincMask)
	}
}

const (
	RegisterLsch0conf1FieldDutystartShift = 31
	RegisterLsch0conf1FieldDutystartMask  = 0x80000000
)

// GetDutystart When reg_duty_num_hsch1 reg_duty_cycle_hsch1 and reg_duty_scale_hsch1 has been configured. these register won't take effect until set reg_duty_start_hsch1. this bit is automatically cleared by hardware.
func (r *RegisterLsch0conf1Type) GetDutystart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLsch0conf1FieldDutystartMask) != 0
}

// SetDutystart When reg_duty_num_hsch1 reg_duty_cycle_hsch1 and reg_duty_scale_hsch1 has been configured. these register won't take effect until set reg_duty_start_hsch1. this bit is automatically cleared by hardware.
func (r *RegisterLsch0conf1Type) SetDutystart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLsch0conf1FieldDutystartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLsch0conf1FieldDutystartMask)
	}
}

type RegisterLsch0dutyrType uint32

func (r *RegisterLsch0dutyrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLsch0dutyrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLsch0dutyrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLsch0dutyrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLsch0dutyrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLsch0dutyrFieldDutyrShift = 0
	RegisterLsch0dutyrFieldDutyrMask  = 0x1ffffff
)

// GetDutyr This register represents the current duty cycle of the output signal for low-speed channel %s
func (r *RegisterLsch0dutyrType) GetDutyr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLsch0dutyrFieldDutyrMask) >> RegisterLsch0dutyrFieldDutyrShift)
}

type RegisterLsch1conf0Type uint32

func (r *RegisterLsch1conf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLsch1conf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLsch1conf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLsch1conf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLsch1conf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLsch1conf0FieldTimerselShift = 0
	RegisterLsch1conf0FieldTimerselMask  = 0x3
)

// GetTimersel There are four low speed timers the two bits are used to select one of them for low speed channel0. 2'b00: seletc lstimer0. 2'b01: select lstimer1. 2'b10: select lstimer2. 2'b11: select lstimer3.
func (r *RegisterLsch1conf0Type) GetTimersel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLsch1conf0FieldTimerselMask) >> RegisterLsch1conf0FieldTimerselShift)
}

// SetTimersel There are four low speed timers the two bits are used to select one of them for low speed channel0. 2'b00: seletc lstimer0. 2'b01: select lstimer1. 2'b10: select lstimer2. 2'b11: select lstimer3.
func (r *RegisterLsch1conf0Type) SetTimersel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLsch1conf0FieldTimerselMask)|(uint32(value)<<RegisterLsch1conf0FieldTimerselShift))
}

const (
	RegisterLsch1conf0FieldSigoutenShift = 2
	RegisterLsch1conf0FieldSigoutenMask  = 0x4
)

// GetSigouten This is the output enable control bit for low speed channel0.
func (r *RegisterLsch1conf0Type) GetSigouten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLsch1conf0FieldSigoutenMask) != 0
}

// SetSigouten This is the output enable control bit for low speed channel0.
func (r *RegisterLsch1conf0Type) SetSigouten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLsch1conf0FieldSigoutenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLsch1conf0FieldSigoutenMask)
	}
}

const (
	RegisterLsch1conf0FieldIdlelvShift = 3
	RegisterLsch1conf0FieldIdlelvMask  = 0x8
)

// GetIdlelv This bit is used to control the output value when low speed channel0 is off.
func (r *RegisterLsch1conf0Type) GetIdlelv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLsch1conf0FieldIdlelvMask) != 0
}

// SetIdlelv This bit is used to control the output value when low speed channel0 is off.
func (r *RegisterLsch1conf0Type) SetIdlelv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLsch1conf0FieldIdlelvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLsch1conf0FieldIdlelvMask)
	}
}

const (
	RegisterLsch1conf0FieldParaupShift = 4
	RegisterLsch1conf0FieldParaupMask  = 0x10
)

// GetParaup This bit is used to update register LEDC_LSCH0_HPOINT and LEDC_LSCH0_DUTY for low speed channel0.
func (r *RegisterLsch1conf0Type) GetParaup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLsch1conf0FieldParaupMask) != 0
}

// SetParaup This bit is used to update register LEDC_LSCH0_HPOINT and LEDC_LSCH0_DUTY for low speed channel0.
func (r *RegisterLsch1conf0Type) SetParaup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLsch1conf0FieldParaupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLsch1conf0FieldParaupMask)
	}
}

type RegisterLsch1hpointType uint32

func (r *RegisterLsch1hpointType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLsch1hpointType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLsch1hpointType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLsch1hpointType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLsch1hpointType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLsch1hpointFieldHpointShift = 0
	RegisterLsch1hpointFieldHpointMask  = 0xfffff
)

// GetHpoint The output value changes to high when lstimerx(x=[0 3]) selected by low speed channel0 has reached reg_hpoint_lsch0[19:0]
func (r *RegisterLsch1hpointType) GetHpoint() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLsch1hpointFieldHpointMask) >> RegisterLsch1hpointFieldHpointShift)
}

// SetHpoint The output value changes to high when lstimerx(x=[0 3]) selected by low speed channel0 has reached reg_hpoint_lsch0[19:0]
func (r *RegisterLsch1hpointType) SetHpoint(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLsch1hpointFieldHpointMask)|(uint32(value)<<RegisterLsch1hpointFieldHpointShift))
}

type RegisterLsch1dutyType uint32

func (r *RegisterLsch1dutyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLsch1dutyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLsch1dutyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLsch1dutyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLsch1dutyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLsch1dutyFieldDutyShift = 0
	RegisterLsch1dutyFieldDutyMask  = 0x1ffffff
)

// GetDuty This register represents the current duty of the output signal for low speed channel0.
func (r *RegisterLsch1dutyType) GetDuty() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLsch1dutyFieldDutyMask) >> RegisterLsch1dutyFieldDutyShift)
}

// SetDuty This register represents the current duty of the output signal for low speed channel0.
func (r *RegisterLsch1dutyType) SetDuty(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLsch1dutyFieldDutyMask)|(uint32(value)<<RegisterLsch1dutyFieldDutyShift))
}

type RegisterLsch1conf1Type uint32

func (r *RegisterLsch1conf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLsch1conf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLsch1conf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLsch1conf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLsch1conf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLsch1conf1FieldDutyscaleShift = 0
	RegisterLsch1conf1FieldDutyscaleMask  = 0x3ff
)

// GetDutyscale This register controls the increase or decrease step scale for low speed channel0.
func (r *RegisterLsch1conf1Type) GetDutyscale() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLsch1conf1FieldDutyscaleMask) >> RegisterLsch1conf1FieldDutyscaleShift)
}

// SetDutyscale This register controls the increase or decrease step scale for low speed channel0.
func (r *RegisterLsch1conf1Type) SetDutyscale(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLsch1conf1FieldDutyscaleMask)|(uint32(value)<<RegisterLsch1conf1FieldDutyscaleShift))
}

const (
	RegisterLsch1conf1FieldDutycycleShift = 10
	RegisterLsch1conf1FieldDutycycleMask  = 0xffc00
)

// GetDutycycle This register is used to increase or decrease the duty every reg_duty_cycle_lsch0 cycles for low speed channel0.
func (r *RegisterLsch1conf1Type) GetDutycycle() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLsch1conf1FieldDutycycleMask) >> RegisterLsch1conf1FieldDutycycleShift)
}

// SetDutycycle This register is used to increase or decrease the duty every reg_duty_cycle_lsch0 cycles for low speed channel0.
func (r *RegisterLsch1conf1Type) SetDutycycle(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLsch1conf1FieldDutycycleMask)|(uint32(value)<<RegisterLsch1conf1FieldDutycycleShift))
}

const (
	RegisterLsch1conf1FieldDutynumShift = 20
	RegisterLsch1conf1FieldDutynumMask  = 0x3ff00000
)

// GetDutynum This register is used to control the num of increased or decreased times for low speed channel6.
func (r *RegisterLsch1conf1Type) GetDutynum() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLsch1conf1FieldDutynumMask) >> RegisterLsch1conf1FieldDutynumShift)
}

// SetDutynum This register is used to control the num of increased or decreased times for low speed channel6.
func (r *RegisterLsch1conf1Type) SetDutynum(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLsch1conf1FieldDutynumMask)|(uint32(value)<<RegisterLsch1conf1FieldDutynumShift))
}

const (
	RegisterLsch1conf1FieldDutyincShift = 30
	RegisterLsch1conf1FieldDutyincMask  = 0x40000000
)

// GetDutyinc This register is used to increase the duty of output signal or decrease the duty of output signal for low speed channel6.
func (r *RegisterLsch1conf1Type) GetDutyinc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLsch1conf1FieldDutyincMask) != 0
}

// SetDutyinc This register is used to increase the duty of output signal or decrease the duty of output signal for low speed channel6.
func (r *RegisterLsch1conf1Type) SetDutyinc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLsch1conf1FieldDutyincMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLsch1conf1FieldDutyincMask)
	}
}

const (
	RegisterLsch1conf1FieldDutystartShift = 31
	RegisterLsch1conf1FieldDutystartMask  = 0x80000000
)

// GetDutystart When reg_duty_num_hsch1 reg_duty_cycle_hsch1 and reg_duty_scale_hsch1 has been configured. these register won't take effect until set reg_duty_start_hsch1. this bit is automatically cleared by hardware.
func (r *RegisterLsch1conf1Type) GetDutystart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLsch1conf1FieldDutystartMask) != 0
}

// SetDutystart When reg_duty_num_hsch1 reg_duty_cycle_hsch1 and reg_duty_scale_hsch1 has been configured. these register won't take effect until set reg_duty_start_hsch1. this bit is automatically cleared by hardware.
func (r *RegisterLsch1conf1Type) SetDutystart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLsch1conf1FieldDutystartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLsch1conf1FieldDutystartMask)
	}
}

type RegisterLsch1dutyrType uint32

func (r *RegisterLsch1dutyrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLsch1dutyrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLsch1dutyrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLsch1dutyrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLsch1dutyrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLsch1dutyrFieldDutyrShift = 0
	RegisterLsch1dutyrFieldDutyrMask  = 0x1ffffff
)

// GetDutyr This register represents the current duty cycle of the output signal for low-speed channel %s
func (r *RegisterLsch1dutyrType) GetDutyr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLsch1dutyrFieldDutyrMask) >> RegisterLsch1dutyrFieldDutyrShift)
}

type RegisterLsch2conf0Type uint32

func (r *RegisterLsch2conf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLsch2conf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLsch2conf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLsch2conf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLsch2conf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLsch2conf0FieldTimerselShift = 0
	RegisterLsch2conf0FieldTimerselMask  = 0x3
)

// GetTimersel There are four low speed timers the two bits are used to select one of them for low speed channel0. 2'b00: seletc lstimer0. 2'b01: select lstimer1. 2'b10: select lstimer2. 2'b11: select lstimer3.
func (r *RegisterLsch2conf0Type) GetTimersel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLsch2conf0FieldTimerselMask) >> RegisterLsch2conf0FieldTimerselShift)
}

// SetTimersel There are four low speed timers the two bits are used to select one of them for low speed channel0. 2'b00: seletc lstimer0. 2'b01: select lstimer1. 2'b10: select lstimer2. 2'b11: select lstimer3.
func (r *RegisterLsch2conf0Type) SetTimersel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLsch2conf0FieldTimerselMask)|(uint32(value)<<RegisterLsch2conf0FieldTimerselShift))
}

const (
	RegisterLsch2conf0FieldSigoutenShift = 2
	RegisterLsch2conf0FieldSigoutenMask  = 0x4
)

// GetSigouten This is the output enable control bit for low speed channel0.
func (r *RegisterLsch2conf0Type) GetSigouten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLsch2conf0FieldSigoutenMask) != 0
}

// SetSigouten This is the output enable control bit for low speed channel0.
func (r *RegisterLsch2conf0Type) SetSigouten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLsch2conf0FieldSigoutenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLsch2conf0FieldSigoutenMask)
	}
}

const (
	RegisterLsch2conf0FieldIdlelvShift = 3
	RegisterLsch2conf0FieldIdlelvMask  = 0x8
)

// GetIdlelv This bit is used to control the output value when low speed channel0 is off.
func (r *RegisterLsch2conf0Type) GetIdlelv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLsch2conf0FieldIdlelvMask) != 0
}

// SetIdlelv This bit is used to control the output value when low speed channel0 is off.
func (r *RegisterLsch2conf0Type) SetIdlelv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLsch2conf0FieldIdlelvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLsch2conf0FieldIdlelvMask)
	}
}

const (
	RegisterLsch2conf0FieldParaupShift = 4
	RegisterLsch2conf0FieldParaupMask  = 0x10
)

// GetParaup This bit is used to update register LEDC_LSCH0_HPOINT and LEDC_LSCH0_DUTY for low speed channel0.
func (r *RegisterLsch2conf0Type) GetParaup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLsch2conf0FieldParaupMask) != 0
}

// SetParaup This bit is used to update register LEDC_LSCH0_HPOINT and LEDC_LSCH0_DUTY for low speed channel0.
func (r *RegisterLsch2conf0Type) SetParaup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLsch2conf0FieldParaupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLsch2conf0FieldParaupMask)
	}
}

type RegisterLsch2hpointType uint32

func (r *RegisterLsch2hpointType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLsch2hpointType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLsch2hpointType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLsch2hpointType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLsch2hpointType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLsch2hpointFieldHpointShift = 0
	RegisterLsch2hpointFieldHpointMask  = 0xfffff
)

// GetHpoint The output value changes to high when lstimerx(x=[0 3]) selected by low speed channel0 has reached reg_hpoint_lsch0[19:0]
func (r *RegisterLsch2hpointType) GetHpoint() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLsch2hpointFieldHpointMask) >> RegisterLsch2hpointFieldHpointShift)
}

// SetHpoint The output value changes to high when lstimerx(x=[0 3]) selected by low speed channel0 has reached reg_hpoint_lsch0[19:0]
func (r *RegisterLsch2hpointType) SetHpoint(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLsch2hpointFieldHpointMask)|(uint32(value)<<RegisterLsch2hpointFieldHpointShift))
}

type RegisterLsch2dutyType uint32

func (r *RegisterLsch2dutyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLsch2dutyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLsch2dutyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLsch2dutyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLsch2dutyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLsch2dutyFieldDutyShift = 0
	RegisterLsch2dutyFieldDutyMask  = 0x1ffffff
)

// GetDuty This register represents the current duty of the output signal for low speed channel0.
func (r *RegisterLsch2dutyType) GetDuty() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLsch2dutyFieldDutyMask) >> RegisterLsch2dutyFieldDutyShift)
}

// SetDuty This register represents the current duty of the output signal for low speed channel0.
func (r *RegisterLsch2dutyType) SetDuty(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLsch2dutyFieldDutyMask)|(uint32(value)<<RegisterLsch2dutyFieldDutyShift))
}

type RegisterLsch2conf1Type uint32

func (r *RegisterLsch2conf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLsch2conf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLsch2conf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLsch2conf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLsch2conf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLsch2conf1FieldDutyscaleShift = 0
	RegisterLsch2conf1FieldDutyscaleMask  = 0x3ff
)

// GetDutyscale This register controls the increase or decrease step scale for low speed channel0.
func (r *RegisterLsch2conf1Type) GetDutyscale() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLsch2conf1FieldDutyscaleMask) >> RegisterLsch2conf1FieldDutyscaleShift)
}

// SetDutyscale This register controls the increase or decrease step scale for low speed channel0.
func (r *RegisterLsch2conf1Type) SetDutyscale(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLsch2conf1FieldDutyscaleMask)|(uint32(value)<<RegisterLsch2conf1FieldDutyscaleShift))
}

const (
	RegisterLsch2conf1FieldDutycycleShift = 10
	RegisterLsch2conf1FieldDutycycleMask  = 0xffc00
)

// GetDutycycle This register is used to increase or decrease the duty every reg_duty_cycle_lsch0 cycles for low speed channel0.
func (r *RegisterLsch2conf1Type) GetDutycycle() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLsch2conf1FieldDutycycleMask) >> RegisterLsch2conf1FieldDutycycleShift)
}

// SetDutycycle This register is used to increase or decrease the duty every reg_duty_cycle_lsch0 cycles for low speed channel0.
func (r *RegisterLsch2conf1Type) SetDutycycle(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLsch2conf1FieldDutycycleMask)|(uint32(value)<<RegisterLsch2conf1FieldDutycycleShift))
}

const (
	RegisterLsch2conf1FieldDutynumShift = 20
	RegisterLsch2conf1FieldDutynumMask  = 0x3ff00000
)

// GetDutynum This register is used to control the num of increased or decreased times for low speed channel6.
func (r *RegisterLsch2conf1Type) GetDutynum() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLsch2conf1FieldDutynumMask) >> RegisterLsch2conf1FieldDutynumShift)
}

// SetDutynum This register is used to control the num of increased or decreased times for low speed channel6.
func (r *RegisterLsch2conf1Type) SetDutynum(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLsch2conf1FieldDutynumMask)|(uint32(value)<<RegisterLsch2conf1FieldDutynumShift))
}

const (
	RegisterLsch2conf1FieldDutyincShift = 30
	RegisterLsch2conf1FieldDutyincMask  = 0x40000000
)

// GetDutyinc This register is used to increase the duty of output signal or decrease the duty of output signal for low speed channel6.
func (r *RegisterLsch2conf1Type) GetDutyinc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLsch2conf1FieldDutyincMask) != 0
}

// SetDutyinc This register is used to increase the duty of output signal or decrease the duty of output signal for low speed channel6.
func (r *RegisterLsch2conf1Type) SetDutyinc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLsch2conf1FieldDutyincMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLsch2conf1FieldDutyincMask)
	}
}

const (
	RegisterLsch2conf1FieldDutystartShift = 31
	RegisterLsch2conf1FieldDutystartMask  = 0x80000000
)

// GetDutystart When reg_duty_num_hsch1 reg_duty_cycle_hsch1 and reg_duty_scale_hsch1 has been configured. these register won't take effect until set reg_duty_start_hsch1. this bit is automatically cleared by hardware.
func (r *RegisterLsch2conf1Type) GetDutystart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLsch2conf1FieldDutystartMask) != 0
}

// SetDutystart When reg_duty_num_hsch1 reg_duty_cycle_hsch1 and reg_duty_scale_hsch1 has been configured. these register won't take effect until set reg_duty_start_hsch1. this bit is automatically cleared by hardware.
func (r *RegisterLsch2conf1Type) SetDutystart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLsch2conf1FieldDutystartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLsch2conf1FieldDutystartMask)
	}
}

type RegisterLsch2dutyrType uint32

func (r *RegisterLsch2dutyrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLsch2dutyrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLsch2dutyrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLsch2dutyrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLsch2dutyrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLsch2dutyrFieldDutyrShift = 0
	RegisterLsch2dutyrFieldDutyrMask  = 0x1ffffff
)

// GetDutyr This register represents the current duty cycle of the output signal for low-speed channel %s
func (r *RegisterLsch2dutyrType) GetDutyr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLsch2dutyrFieldDutyrMask) >> RegisterLsch2dutyrFieldDutyrShift)
}

type RegisterLsch3conf0Type uint32

func (r *RegisterLsch3conf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLsch3conf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLsch3conf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLsch3conf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLsch3conf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLsch3conf0FieldTimerselShift = 0
	RegisterLsch3conf0FieldTimerselMask  = 0x3
)

// GetTimersel There are four low speed timers the two bits are used to select one of them for low speed channel0. 2'b00: seletc lstimer0. 2'b01: select lstimer1. 2'b10: select lstimer2. 2'b11: select lstimer3.
func (r *RegisterLsch3conf0Type) GetTimersel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLsch3conf0FieldTimerselMask) >> RegisterLsch3conf0FieldTimerselShift)
}

// SetTimersel There are four low speed timers the two bits are used to select one of them for low speed channel0. 2'b00: seletc lstimer0. 2'b01: select lstimer1. 2'b10: select lstimer2. 2'b11: select lstimer3.
func (r *RegisterLsch3conf0Type) SetTimersel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLsch3conf0FieldTimerselMask)|(uint32(value)<<RegisterLsch3conf0FieldTimerselShift))
}

const (
	RegisterLsch3conf0FieldSigoutenShift = 2
	RegisterLsch3conf0FieldSigoutenMask  = 0x4
)

// GetSigouten This is the output enable control bit for low speed channel0.
func (r *RegisterLsch3conf0Type) GetSigouten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLsch3conf0FieldSigoutenMask) != 0
}

// SetSigouten This is the output enable control bit for low speed channel0.
func (r *RegisterLsch3conf0Type) SetSigouten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLsch3conf0FieldSigoutenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLsch3conf0FieldSigoutenMask)
	}
}

const (
	RegisterLsch3conf0FieldIdlelvShift = 3
	RegisterLsch3conf0FieldIdlelvMask  = 0x8
)

// GetIdlelv This bit is used to control the output value when low speed channel0 is off.
func (r *RegisterLsch3conf0Type) GetIdlelv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLsch3conf0FieldIdlelvMask) != 0
}

// SetIdlelv This bit is used to control the output value when low speed channel0 is off.
func (r *RegisterLsch3conf0Type) SetIdlelv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLsch3conf0FieldIdlelvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLsch3conf0FieldIdlelvMask)
	}
}

const (
	RegisterLsch3conf0FieldParaupShift = 4
	RegisterLsch3conf0FieldParaupMask  = 0x10
)

// GetParaup This bit is used to update register LEDC_LSCH0_HPOINT and LEDC_LSCH0_DUTY for low speed channel0.
func (r *RegisterLsch3conf0Type) GetParaup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLsch3conf0FieldParaupMask) != 0
}

// SetParaup This bit is used to update register LEDC_LSCH0_HPOINT and LEDC_LSCH0_DUTY for low speed channel0.
func (r *RegisterLsch3conf0Type) SetParaup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLsch3conf0FieldParaupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLsch3conf0FieldParaupMask)
	}
}

type RegisterLsch3hpointType uint32

func (r *RegisterLsch3hpointType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLsch3hpointType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLsch3hpointType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLsch3hpointType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLsch3hpointType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLsch3hpointFieldHpointShift = 0
	RegisterLsch3hpointFieldHpointMask  = 0xfffff
)

// GetHpoint The output value changes to high when lstimerx(x=[0 3]) selected by low speed channel0 has reached reg_hpoint_lsch0[19:0]
func (r *RegisterLsch3hpointType) GetHpoint() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLsch3hpointFieldHpointMask) >> RegisterLsch3hpointFieldHpointShift)
}

// SetHpoint The output value changes to high when lstimerx(x=[0 3]) selected by low speed channel0 has reached reg_hpoint_lsch0[19:0]
func (r *RegisterLsch3hpointType) SetHpoint(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLsch3hpointFieldHpointMask)|(uint32(value)<<RegisterLsch3hpointFieldHpointShift))
}

type RegisterLsch3dutyType uint32

func (r *RegisterLsch3dutyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLsch3dutyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLsch3dutyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLsch3dutyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLsch3dutyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLsch3dutyFieldDutyShift = 0
	RegisterLsch3dutyFieldDutyMask  = 0x1ffffff
)

// GetDuty This register represents the current duty of the output signal for low speed channel0.
func (r *RegisterLsch3dutyType) GetDuty() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLsch3dutyFieldDutyMask) >> RegisterLsch3dutyFieldDutyShift)
}

// SetDuty This register represents the current duty of the output signal for low speed channel0.
func (r *RegisterLsch3dutyType) SetDuty(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLsch3dutyFieldDutyMask)|(uint32(value)<<RegisterLsch3dutyFieldDutyShift))
}

type RegisterLsch3conf1Type uint32

func (r *RegisterLsch3conf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLsch3conf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLsch3conf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLsch3conf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLsch3conf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLsch3conf1FieldDutyscaleShift = 0
	RegisterLsch3conf1FieldDutyscaleMask  = 0x3ff
)

// GetDutyscale This register controls the increase or decrease step scale for low speed channel0.
func (r *RegisterLsch3conf1Type) GetDutyscale() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLsch3conf1FieldDutyscaleMask) >> RegisterLsch3conf1FieldDutyscaleShift)
}

// SetDutyscale This register controls the increase or decrease step scale for low speed channel0.
func (r *RegisterLsch3conf1Type) SetDutyscale(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLsch3conf1FieldDutyscaleMask)|(uint32(value)<<RegisterLsch3conf1FieldDutyscaleShift))
}

const (
	RegisterLsch3conf1FieldDutycycleShift = 10
	RegisterLsch3conf1FieldDutycycleMask  = 0xffc00
)

// GetDutycycle This register is used to increase or decrease the duty every reg_duty_cycle_lsch0 cycles for low speed channel0.
func (r *RegisterLsch3conf1Type) GetDutycycle() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLsch3conf1FieldDutycycleMask) >> RegisterLsch3conf1FieldDutycycleShift)
}

// SetDutycycle This register is used to increase or decrease the duty every reg_duty_cycle_lsch0 cycles for low speed channel0.
func (r *RegisterLsch3conf1Type) SetDutycycle(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLsch3conf1FieldDutycycleMask)|(uint32(value)<<RegisterLsch3conf1FieldDutycycleShift))
}

const (
	RegisterLsch3conf1FieldDutynumShift = 20
	RegisterLsch3conf1FieldDutynumMask  = 0x3ff00000
)

// GetDutynum This register is used to control the num of increased or decreased times for low speed channel6.
func (r *RegisterLsch3conf1Type) GetDutynum() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLsch3conf1FieldDutynumMask) >> RegisterLsch3conf1FieldDutynumShift)
}

// SetDutynum This register is used to control the num of increased or decreased times for low speed channel6.
func (r *RegisterLsch3conf1Type) SetDutynum(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLsch3conf1FieldDutynumMask)|(uint32(value)<<RegisterLsch3conf1FieldDutynumShift))
}

const (
	RegisterLsch3conf1FieldDutyincShift = 30
	RegisterLsch3conf1FieldDutyincMask  = 0x40000000
)

// GetDutyinc This register is used to increase the duty of output signal or decrease the duty of output signal for low speed channel6.
func (r *RegisterLsch3conf1Type) GetDutyinc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLsch3conf1FieldDutyincMask) != 0
}

// SetDutyinc This register is used to increase the duty of output signal or decrease the duty of output signal for low speed channel6.
func (r *RegisterLsch3conf1Type) SetDutyinc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLsch3conf1FieldDutyincMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLsch3conf1FieldDutyincMask)
	}
}

const (
	RegisterLsch3conf1FieldDutystartShift = 31
	RegisterLsch3conf1FieldDutystartMask  = 0x80000000
)

// GetDutystart When reg_duty_num_hsch1 reg_duty_cycle_hsch1 and reg_duty_scale_hsch1 has been configured. these register won't take effect until set reg_duty_start_hsch1. this bit is automatically cleared by hardware.
func (r *RegisterLsch3conf1Type) GetDutystart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLsch3conf1FieldDutystartMask) != 0
}

// SetDutystart When reg_duty_num_hsch1 reg_duty_cycle_hsch1 and reg_duty_scale_hsch1 has been configured. these register won't take effect until set reg_duty_start_hsch1. this bit is automatically cleared by hardware.
func (r *RegisterLsch3conf1Type) SetDutystart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLsch3conf1FieldDutystartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLsch3conf1FieldDutystartMask)
	}
}

type RegisterLsch3dutyrType uint32

func (r *RegisterLsch3dutyrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLsch3dutyrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLsch3dutyrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLsch3dutyrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLsch3dutyrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLsch3dutyrFieldDutyrShift = 0
	RegisterLsch3dutyrFieldDutyrMask  = 0x1ffffff
)

// GetDutyr This register represents the current duty cycle of the output signal for low-speed channel %s
func (r *RegisterLsch3dutyrType) GetDutyr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLsch3dutyrFieldDutyrMask) >> RegisterLsch3dutyrFieldDutyrShift)
}

type RegisterLsch4conf0Type uint32

func (r *RegisterLsch4conf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLsch4conf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLsch4conf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLsch4conf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLsch4conf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLsch4conf0FieldTimerselShift = 0
	RegisterLsch4conf0FieldTimerselMask  = 0x3
)

// GetTimersel There are four low speed timers the two bits are used to select one of them for low speed channel0. 2'b00: seletc lstimer0. 2'b01: select lstimer1. 2'b10: select lstimer2. 2'b11: select lstimer3.
func (r *RegisterLsch4conf0Type) GetTimersel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLsch4conf0FieldTimerselMask) >> RegisterLsch4conf0FieldTimerselShift)
}

// SetTimersel There are four low speed timers the two bits are used to select one of them for low speed channel0. 2'b00: seletc lstimer0. 2'b01: select lstimer1. 2'b10: select lstimer2. 2'b11: select lstimer3.
func (r *RegisterLsch4conf0Type) SetTimersel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLsch4conf0FieldTimerselMask)|(uint32(value)<<RegisterLsch4conf0FieldTimerselShift))
}

const (
	RegisterLsch4conf0FieldSigoutenShift = 2
	RegisterLsch4conf0FieldSigoutenMask  = 0x4
)

// GetSigouten This is the output enable control bit for low speed channel0.
func (r *RegisterLsch4conf0Type) GetSigouten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLsch4conf0FieldSigoutenMask) != 0
}

// SetSigouten This is the output enable control bit for low speed channel0.
func (r *RegisterLsch4conf0Type) SetSigouten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLsch4conf0FieldSigoutenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLsch4conf0FieldSigoutenMask)
	}
}

const (
	RegisterLsch4conf0FieldIdlelvShift = 3
	RegisterLsch4conf0FieldIdlelvMask  = 0x8
)

// GetIdlelv This bit is used to control the output value when low speed channel0 is off.
func (r *RegisterLsch4conf0Type) GetIdlelv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLsch4conf0FieldIdlelvMask) != 0
}

// SetIdlelv This bit is used to control the output value when low speed channel0 is off.
func (r *RegisterLsch4conf0Type) SetIdlelv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLsch4conf0FieldIdlelvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLsch4conf0FieldIdlelvMask)
	}
}

const (
	RegisterLsch4conf0FieldParaupShift = 4
	RegisterLsch4conf0FieldParaupMask  = 0x10
)

// GetParaup This bit is used to update register LEDC_LSCH0_HPOINT and LEDC_LSCH0_DUTY for low speed channel0.
func (r *RegisterLsch4conf0Type) GetParaup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLsch4conf0FieldParaupMask) != 0
}

// SetParaup This bit is used to update register LEDC_LSCH0_HPOINT and LEDC_LSCH0_DUTY for low speed channel0.
func (r *RegisterLsch4conf0Type) SetParaup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLsch4conf0FieldParaupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLsch4conf0FieldParaupMask)
	}
}

type RegisterLsch4hpointType uint32

func (r *RegisterLsch4hpointType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLsch4hpointType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLsch4hpointType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLsch4hpointType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLsch4hpointType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLsch4hpointFieldHpointShift = 0
	RegisterLsch4hpointFieldHpointMask  = 0xfffff
)

// GetHpoint The output value changes to high when lstimerx(x=[0 3]) selected by low speed channel0 has reached reg_hpoint_lsch0[19:0]
func (r *RegisterLsch4hpointType) GetHpoint() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLsch4hpointFieldHpointMask) >> RegisterLsch4hpointFieldHpointShift)
}

// SetHpoint The output value changes to high when lstimerx(x=[0 3]) selected by low speed channel0 has reached reg_hpoint_lsch0[19:0]
func (r *RegisterLsch4hpointType) SetHpoint(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLsch4hpointFieldHpointMask)|(uint32(value)<<RegisterLsch4hpointFieldHpointShift))
}

type RegisterLsch4dutyType uint32

func (r *RegisterLsch4dutyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLsch4dutyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLsch4dutyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLsch4dutyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLsch4dutyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLsch4dutyFieldDutyShift = 0
	RegisterLsch4dutyFieldDutyMask  = 0x1ffffff
)

// GetDuty This register represents the current duty of the output signal for low speed channel0.
func (r *RegisterLsch4dutyType) GetDuty() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLsch4dutyFieldDutyMask) >> RegisterLsch4dutyFieldDutyShift)
}

// SetDuty This register represents the current duty of the output signal for low speed channel0.
func (r *RegisterLsch4dutyType) SetDuty(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLsch4dutyFieldDutyMask)|(uint32(value)<<RegisterLsch4dutyFieldDutyShift))
}

type RegisterLsch4conf1Type uint32

func (r *RegisterLsch4conf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLsch4conf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLsch4conf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLsch4conf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLsch4conf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLsch4conf1FieldDutyscaleShift = 0
	RegisterLsch4conf1FieldDutyscaleMask  = 0x3ff
)

// GetDutyscale This register controls the increase or decrease step scale for low speed channel0.
func (r *RegisterLsch4conf1Type) GetDutyscale() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLsch4conf1FieldDutyscaleMask) >> RegisterLsch4conf1FieldDutyscaleShift)
}

// SetDutyscale This register controls the increase or decrease step scale for low speed channel0.
func (r *RegisterLsch4conf1Type) SetDutyscale(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLsch4conf1FieldDutyscaleMask)|(uint32(value)<<RegisterLsch4conf1FieldDutyscaleShift))
}

const (
	RegisterLsch4conf1FieldDutycycleShift = 10
	RegisterLsch4conf1FieldDutycycleMask  = 0xffc00
)

// GetDutycycle This register is used to increase or decrease the duty every reg_duty_cycle_lsch0 cycles for low speed channel0.
func (r *RegisterLsch4conf1Type) GetDutycycle() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLsch4conf1FieldDutycycleMask) >> RegisterLsch4conf1FieldDutycycleShift)
}

// SetDutycycle This register is used to increase or decrease the duty every reg_duty_cycle_lsch0 cycles for low speed channel0.
func (r *RegisterLsch4conf1Type) SetDutycycle(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLsch4conf1FieldDutycycleMask)|(uint32(value)<<RegisterLsch4conf1FieldDutycycleShift))
}

const (
	RegisterLsch4conf1FieldDutynumShift = 20
	RegisterLsch4conf1FieldDutynumMask  = 0x3ff00000
)

// GetDutynum This register is used to control the num of increased or decreased times for low speed channel6.
func (r *RegisterLsch4conf1Type) GetDutynum() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLsch4conf1FieldDutynumMask) >> RegisterLsch4conf1FieldDutynumShift)
}

// SetDutynum This register is used to control the num of increased or decreased times for low speed channel6.
func (r *RegisterLsch4conf1Type) SetDutynum(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLsch4conf1FieldDutynumMask)|(uint32(value)<<RegisterLsch4conf1FieldDutynumShift))
}

const (
	RegisterLsch4conf1FieldDutyincShift = 30
	RegisterLsch4conf1FieldDutyincMask  = 0x40000000
)

// GetDutyinc This register is used to increase the duty of output signal or decrease the duty of output signal for low speed channel6.
func (r *RegisterLsch4conf1Type) GetDutyinc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLsch4conf1FieldDutyincMask) != 0
}

// SetDutyinc This register is used to increase the duty of output signal or decrease the duty of output signal for low speed channel6.
func (r *RegisterLsch4conf1Type) SetDutyinc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLsch4conf1FieldDutyincMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLsch4conf1FieldDutyincMask)
	}
}

const (
	RegisterLsch4conf1FieldDutystartShift = 31
	RegisterLsch4conf1FieldDutystartMask  = 0x80000000
)

// GetDutystart When reg_duty_num_hsch1 reg_duty_cycle_hsch1 and reg_duty_scale_hsch1 has been configured. these register won't take effect until set reg_duty_start_hsch1. this bit is automatically cleared by hardware.
func (r *RegisterLsch4conf1Type) GetDutystart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLsch4conf1FieldDutystartMask) != 0
}

// SetDutystart When reg_duty_num_hsch1 reg_duty_cycle_hsch1 and reg_duty_scale_hsch1 has been configured. these register won't take effect until set reg_duty_start_hsch1. this bit is automatically cleared by hardware.
func (r *RegisterLsch4conf1Type) SetDutystart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLsch4conf1FieldDutystartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLsch4conf1FieldDutystartMask)
	}
}

type RegisterLsch4dutyrType uint32

func (r *RegisterLsch4dutyrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLsch4dutyrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLsch4dutyrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLsch4dutyrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLsch4dutyrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLsch4dutyrFieldDutyrShift = 0
	RegisterLsch4dutyrFieldDutyrMask  = 0x1ffffff
)

// GetDutyr This register represents the current duty cycle of the output signal for low-speed channel %s
func (r *RegisterLsch4dutyrType) GetDutyr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLsch4dutyrFieldDutyrMask) >> RegisterLsch4dutyrFieldDutyrShift)
}

type RegisterLsch5conf0Type uint32

func (r *RegisterLsch5conf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLsch5conf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLsch5conf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLsch5conf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLsch5conf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLsch5conf0FieldTimerselShift = 0
	RegisterLsch5conf0FieldTimerselMask  = 0x3
)

// GetTimersel There are four low speed timers the two bits are used to select one of them for low speed channel0. 2'b00: seletc lstimer0. 2'b01: select lstimer1. 2'b10: select lstimer2. 2'b11: select lstimer3.
func (r *RegisterLsch5conf0Type) GetTimersel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLsch5conf0FieldTimerselMask) >> RegisterLsch5conf0FieldTimerselShift)
}

// SetTimersel There are four low speed timers the two bits are used to select one of them for low speed channel0. 2'b00: seletc lstimer0. 2'b01: select lstimer1. 2'b10: select lstimer2. 2'b11: select lstimer3.
func (r *RegisterLsch5conf0Type) SetTimersel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLsch5conf0FieldTimerselMask)|(uint32(value)<<RegisterLsch5conf0FieldTimerselShift))
}

const (
	RegisterLsch5conf0FieldSigoutenShift = 2
	RegisterLsch5conf0FieldSigoutenMask  = 0x4
)

// GetSigouten This is the output enable control bit for low speed channel0.
func (r *RegisterLsch5conf0Type) GetSigouten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLsch5conf0FieldSigoutenMask) != 0
}

// SetSigouten This is the output enable control bit for low speed channel0.
func (r *RegisterLsch5conf0Type) SetSigouten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLsch5conf0FieldSigoutenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLsch5conf0FieldSigoutenMask)
	}
}

const (
	RegisterLsch5conf0FieldIdlelvShift = 3
	RegisterLsch5conf0FieldIdlelvMask  = 0x8
)

// GetIdlelv This bit is used to control the output value when low speed channel0 is off.
func (r *RegisterLsch5conf0Type) GetIdlelv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLsch5conf0FieldIdlelvMask) != 0
}

// SetIdlelv This bit is used to control the output value when low speed channel0 is off.
func (r *RegisterLsch5conf0Type) SetIdlelv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLsch5conf0FieldIdlelvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLsch5conf0FieldIdlelvMask)
	}
}

const (
	RegisterLsch5conf0FieldParaupShift = 4
	RegisterLsch5conf0FieldParaupMask  = 0x10
)

// GetParaup This bit is used to update register LEDC_LSCH0_HPOINT and LEDC_LSCH0_DUTY for low speed channel0.
func (r *RegisterLsch5conf0Type) GetParaup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLsch5conf0FieldParaupMask) != 0
}

// SetParaup This bit is used to update register LEDC_LSCH0_HPOINT and LEDC_LSCH0_DUTY for low speed channel0.
func (r *RegisterLsch5conf0Type) SetParaup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLsch5conf0FieldParaupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLsch5conf0FieldParaupMask)
	}
}

type RegisterLsch5hpointType uint32

func (r *RegisterLsch5hpointType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLsch5hpointType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLsch5hpointType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLsch5hpointType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLsch5hpointType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLsch5hpointFieldHpointShift = 0
	RegisterLsch5hpointFieldHpointMask  = 0xfffff
)

// GetHpoint The output value changes to high when lstimerx(x=[0 3]) selected by low speed channel0 has reached reg_hpoint_lsch0[19:0]
func (r *RegisterLsch5hpointType) GetHpoint() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLsch5hpointFieldHpointMask) >> RegisterLsch5hpointFieldHpointShift)
}

// SetHpoint The output value changes to high when lstimerx(x=[0 3]) selected by low speed channel0 has reached reg_hpoint_lsch0[19:0]
func (r *RegisterLsch5hpointType) SetHpoint(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLsch5hpointFieldHpointMask)|(uint32(value)<<RegisterLsch5hpointFieldHpointShift))
}

type RegisterLsch5dutyType uint32

func (r *RegisterLsch5dutyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLsch5dutyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLsch5dutyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLsch5dutyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLsch5dutyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLsch5dutyFieldDutyShift = 0
	RegisterLsch5dutyFieldDutyMask  = 0x1ffffff
)

// GetDuty This register represents the current duty of the output signal for low speed channel0.
func (r *RegisterLsch5dutyType) GetDuty() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLsch5dutyFieldDutyMask) >> RegisterLsch5dutyFieldDutyShift)
}

// SetDuty This register represents the current duty of the output signal for low speed channel0.
func (r *RegisterLsch5dutyType) SetDuty(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLsch5dutyFieldDutyMask)|(uint32(value)<<RegisterLsch5dutyFieldDutyShift))
}

type RegisterLsch5conf1Type uint32

func (r *RegisterLsch5conf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLsch5conf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLsch5conf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLsch5conf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLsch5conf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLsch5conf1FieldDutyscaleShift = 0
	RegisterLsch5conf1FieldDutyscaleMask  = 0x3ff
)

// GetDutyscale This register controls the increase or decrease step scale for low speed channel0.
func (r *RegisterLsch5conf1Type) GetDutyscale() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLsch5conf1FieldDutyscaleMask) >> RegisterLsch5conf1FieldDutyscaleShift)
}

// SetDutyscale This register controls the increase or decrease step scale for low speed channel0.
func (r *RegisterLsch5conf1Type) SetDutyscale(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLsch5conf1FieldDutyscaleMask)|(uint32(value)<<RegisterLsch5conf1FieldDutyscaleShift))
}

const (
	RegisterLsch5conf1FieldDutycycleShift = 10
	RegisterLsch5conf1FieldDutycycleMask  = 0xffc00
)

// GetDutycycle This register is used to increase or decrease the duty every reg_duty_cycle_lsch0 cycles for low speed channel0.
func (r *RegisterLsch5conf1Type) GetDutycycle() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLsch5conf1FieldDutycycleMask) >> RegisterLsch5conf1FieldDutycycleShift)
}

// SetDutycycle This register is used to increase or decrease the duty every reg_duty_cycle_lsch0 cycles for low speed channel0.
func (r *RegisterLsch5conf1Type) SetDutycycle(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLsch5conf1FieldDutycycleMask)|(uint32(value)<<RegisterLsch5conf1FieldDutycycleShift))
}

const (
	RegisterLsch5conf1FieldDutynumShift = 20
	RegisterLsch5conf1FieldDutynumMask  = 0x3ff00000
)

// GetDutynum This register is used to control the num of increased or decreased times for low speed channel6.
func (r *RegisterLsch5conf1Type) GetDutynum() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLsch5conf1FieldDutynumMask) >> RegisterLsch5conf1FieldDutynumShift)
}

// SetDutynum This register is used to control the num of increased or decreased times for low speed channel6.
func (r *RegisterLsch5conf1Type) SetDutynum(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLsch5conf1FieldDutynumMask)|(uint32(value)<<RegisterLsch5conf1FieldDutynumShift))
}

const (
	RegisterLsch5conf1FieldDutyincShift = 30
	RegisterLsch5conf1FieldDutyincMask  = 0x40000000
)

// GetDutyinc This register is used to increase the duty of output signal or decrease the duty of output signal for low speed channel6.
func (r *RegisterLsch5conf1Type) GetDutyinc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLsch5conf1FieldDutyincMask) != 0
}

// SetDutyinc This register is used to increase the duty of output signal or decrease the duty of output signal for low speed channel6.
func (r *RegisterLsch5conf1Type) SetDutyinc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLsch5conf1FieldDutyincMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLsch5conf1FieldDutyincMask)
	}
}

const (
	RegisterLsch5conf1FieldDutystartShift = 31
	RegisterLsch5conf1FieldDutystartMask  = 0x80000000
)

// GetDutystart When reg_duty_num_hsch1 reg_duty_cycle_hsch1 and reg_duty_scale_hsch1 has been configured. these register won't take effect until set reg_duty_start_hsch1. this bit is automatically cleared by hardware.
func (r *RegisterLsch5conf1Type) GetDutystart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLsch5conf1FieldDutystartMask) != 0
}

// SetDutystart When reg_duty_num_hsch1 reg_duty_cycle_hsch1 and reg_duty_scale_hsch1 has been configured. these register won't take effect until set reg_duty_start_hsch1. this bit is automatically cleared by hardware.
func (r *RegisterLsch5conf1Type) SetDutystart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLsch5conf1FieldDutystartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLsch5conf1FieldDutystartMask)
	}
}

type RegisterLsch5dutyrType uint32

func (r *RegisterLsch5dutyrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLsch5dutyrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLsch5dutyrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLsch5dutyrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLsch5dutyrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLsch5dutyrFieldDutyrShift = 0
	RegisterLsch5dutyrFieldDutyrMask  = 0x1ffffff
)

// GetDutyr This register represents the current duty cycle of the output signal for low-speed channel %s
func (r *RegisterLsch5dutyrType) GetDutyr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLsch5dutyrFieldDutyrMask) >> RegisterLsch5dutyrFieldDutyrShift)
}

type RegisterLsch6conf0Type uint32

func (r *RegisterLsch6conf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLsch6conf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLsch6conf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLsch6conf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLsch6conf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLsch6conf0FieldTimerselShift = 0
	RegisterLsch6conf0FieldTimerselMask  = 0x3
)

// GetTimersel There are four low speed timers the two bits are used to select one of them for low speed channel0. 2'b00: seletc lstimer0. 2'b01: select lstimer1. 2'b10: select lstimer2. 2'b11: select lstimer3.
func (r *RegisterLsch6conf0Type) GetTimersel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLsch6conf0FieldTimerselMask) >> RegisterLsch6conf0FieldTimerselShift)
}

// SetTimersel There are four low speed timers the two bits are used to select one of them for low speed channel0. 2'b00: seletc lstimer0. 2'b01: select lstimer1. 2'b10: select lstimer2. 2'b11: select lstimer3.
func (r *RegisterLsch6conf0Type) SetTimersel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLsch6conf0FieldTimerselMask)|(uint32(value)<<RegisterLsch6conf0FieldTimerselShift))
}

const (
	RegisterLsch6conf0FieldSigoutenShift = 2
	RegisterLsch6conf0FieldSigoutenMask  = 0x4
)

// GetSigouten This is the output enable control bit for low speed channel0.
func (r *RegisterLsch6conf0Type) GetSigouten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLsch6conf0FieldSigoutenMask) != 0
}

// SetSigouten This is the output enable control bit for low speed channel0.
func (r *RegisterLsch6conf0Type) SetSigouten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLsch6conf0FieldSigoutenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLsch6conf0FieldSigoutenMask)
	}
}

const (
	RegisterLsch6conf0FieldIdlelvShift = 3
	RegisterLsch6conf0FieldIdlelvMask  = 0x8
)

// GetIdlelv This bit is used to control the output value when low speed channel0 is off.
func (r *RegisterLsch6conf0Type) GetIdlelv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLsch6conf0FieldIdlelvMask) != 0
}

// SetIdlelv This bit is used to control the output value when low speed channel0 is off.
func (r *RegisterLsch6conf0Type) SetIdlelv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLsch6conf0FieldIdlelvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLsch6conf0FieldIdlelvMask)
	}
}

const (
	RegisterLsch6conf0FieldParaupShift = 4
	RegisterLsch6conf0FieldParaupMask  = 0x10
)

// GetParaup This bit is used to update register LEDC_LSCH0_HPOINT and LEDC_LSCH0_DUTY for low speed channel0.
func (r *RegisterLsch6conf0Type) GetParaup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLsch6conf0FieldParaupMask) != 0
}

// SetParaup This bit is used to update register LEDC_LSCH0_HPOINT and LEDC_LSCH0_DUTY for low speed channel0.
func (r *RegisterLsch6conf0Type) SetParaup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLsch6conf0FieldParaupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLsch6conf0FieldParaupMask)
	}
}

type RegisterLsch6hpointType uint32

func (r *RegisterLsch6hpointType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLsch6hpointType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLsch6hpointType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLsch6hpointType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLsch6hpointType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLsch6hpointFieldHpointShift = 0
	RegisterLsch6hpointFieldHpointMask  = 0xfffff
)

// GetHpoint The output value changes to high when lstimerx(x=[0 3]) selected by low speed channel0 has reached reg_hpoint_lsch0[19:0]
func (r *RegisterLsch6hpointType) GetHpoint() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLsch6hpointFieldHpointMask) >> RegisterLsch6hpointFieldHpointShift)
}

// SetHpoint The output value changes to high when lstimerx(x=[0 3]) selected by low speed channel0 has reached reg_hpoint_lsch0[19:0]
func (r *RegisterLsch6hpointType) SetHpoint(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLsch6hpointFieldHpointMask)|(uint32(value)<<RegisterLsch6hpointFieldHpointShift))
}

type RegisterLsch6dutyType uint32

func (r *RegisterLsch6dutyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLsch6dutyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLsch6dutyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLsch6dutyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLsch6dutyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLsch6dutyFieldDutyShift = 0
	RegisterLsch6dutyFieldDutyMask  = 0x1ffffff
)

// GetDuty This register represents the current duty of the output signal for low speed channel0.
func (r *RegisterLsch6dutyType) GetDuty() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLsch6dutyFieldDutyMask) >> RegisterLsch6dutyFieldDutyShift)
}

// SetDuty This register represents the current duty of the output signal for low speed channel0.
func (r *RegisterLsch6dutyType) SetDuty(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLsch6dutyFieldDutyMask)|(uint32(value)<<RegisterLsch6dutyFieldDutyShift))
}

type RegisterLsch6conf1Type uint32

func (r *RegisterLsch6conf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLsch6conf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLsch6conf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLsch6conf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLsch6conf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLsch6conf1FieldDutyscaleShift = 0
	RegisterLsch6conf1FieldDutyscaleMask  = 0x3ff
)

// GetDutyscale This register controls the increase or decrease step scale for low speed channel0.
func (r *RegisterLsch6conf1Type) GetDutyscale() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLsch6conf1FieldDutyscaleMask) >> RegisterLsch6conf1FieldDutyscaleShift)
}

// SetDutyscale This register controls the increase or decrease step scale for low speed channel0.
func (r *RegisterLsch6conf1Type) SetDutyscale(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLsch6conf1FieldDutyscaleMask)|(uint32(value)<<RegisterLsch6conf1FieldDutyscaleShift))
}

const (
	RegisterLsch6conf1FieldDutycycleShift = 10
	RegisterLsch6conf1FieldDutycycleMask  = 0xffc00
)

// GetDutycycle This register is used to increase or decrease the duty every reg_duty_cycle_lsch0 cycles for low speed channel0.
func (r *RegisterLsch6conf1Type) GetDutycycle() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLsch6conf1FieldDutycycleMask) >> RegisterLsch6conf1FieldDutycycleShift)
}

// SetDutycycle This register is used to increase or decrease the duty every reg_duty_cycle_lsch0 cycles for low speed channel0.
func (r *RegisterLsch6conf1Type) SetDutycycle(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLsch6conf1FieldDutycycleMask)|(uint32(value)<<RegisterLsch6conf1FieldDutycycleShift))
}

const (
	RegisterLsch6conf1FieldDutynumShift = 20
	RegisterLsch6conf1FieldDutynumMask  = 0x3ff00000
)

// GetDutynum This register is used to control the num of increased or decreased times for low speed channel6.
func (r *RegisterLsch6conf1Type) GetDutynum() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLsch6conf1FieldDutynumMask) >> RegisterLsch6conf1FieldDutynumShift)
}

// SetDutynum This register is used to control the num of increased or decreased times for low speed channel6.
func (r *RegisterLsch6conf1Type) SetDutynum(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLsch6conf1FieldDutynumMask)|(uint32(value)<<RegisterLsch6conf1FieldDutynumShift))
}

const (
	RegisterLsch6conf1FieldDutyincShift = 30
	RegisterLsch6conf1FieldDutyincMask  = 0x40000000
)

// GetDutyinc This register is used to increase the duty of output signal or decrease the duty of output signal for low speed channel6.
func (r *RegisterLsch6conf1Type) GetDutyinc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLsch6conf1FieldDutyincMask) != 0
}

// SetDutyinc This register is used to increase the duty of output signal or decrease the duty of output signal for low speed channel6.
func (r *RegisterLsch6conf1Type) SetDutyinc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLsch6conf1FieldDutyincMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLsch6conf1FieldDutyincMask)
	}
}

const (
	RegisterLsch6conf1FieldDutystartShift = 31
	RegisterLsch6conf1FieldDutystartMask  = 0x80000000
)

// GetDutystart When reg_duty_num_hsch1 reg_duty_cycle_hsch1 and reg_duty_scale_hsch1 has been configured. these register won't take effect until set reg_duty_start_hsch1. this bit is automatically cleared by hardware.
func (r *RegisterLsch6conf1Type) GetDutystart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLsch6conf1FieldDutystartMask) != 0
}

// SetDutystart When reg_duty_num_hsch1 reg_duty_cycle_hsch1 and reg_duty_scale_hsch1 has been configured. these register won't take effect until set reg_duty_start_hsch1. this bit is automatically cleared by hardware.
func (r *RegisterLsch6conf1Type) SetDutystart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLsch6conf1FieldDutystartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLsch6conf1FieldDutystartMask)
	}
}

type RegisterLsch6dutyrType uint32

func (r *RegisterLsch6dutyrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLsch6dutyrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLsch6dutyrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLsch6dutyrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLsch6dutyrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLsch6dutyrFieldDutyrShift = 0
	RegisterLsch6dutyrFieldDutyrMask  = 0x1ffffff
)

// GetDutyr This register represents the current duty cycle of the output signal for low-speed channel %s
func (r *RegisterLsch6dutyrType) GetDutyr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLsch6dutyrFieldDutyrMask) >> RegisterLsch6dutyrFieldDutyrShift)
}

type RegisterLsch7conf0Type uint32

func (r *RegisterLsch7conf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLsch7conf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLsch7conf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLsch7conf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLsch7conf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLsch7conf0FieldTimerselShift = 0
	RegisterLsch7conf0FieldTimerselMask  = 0x3
)

// GetTimersel There are four low speed timers the two bits are used to select one of them for low speed channel0. 2'b00: seletc lstimer0. 2'b01: select lstimer1. 2'b10: select lstimer2. 2'b11: select lstimer3.
func (r *RegisterLsch7conf0Type) GetTimersel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLsch7conf0FieldTimerselMask) >> RegisterLsch7conf0FieldTimerselShift)
}

// SetTimersel There are four low speed timers the two bits are used to select one of them for low speed channel0. 2'b00: seletc lstimer0. 2'b01: select lstimer1. 2'b10: select lstimer2. 2'b11: select lstimer3.
func (r *RegisterLsch7conf0Type) SetTimersel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLsch7conf0FieldTimerselMask)|(uint32(value)<<RegisterLsch7conf0FieldTimerselShift))
}

const (
	RegisterLsch7conf0FieldSigoutenShift = 2
	RegisterLsch7conf0FieldSigoutenMask  = 0x4
)

// GetSigouten This is the output enable control bit for low speed channel0.
func (r *RegisterLsch7conf0Type) GetSigouten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLsch7conf0FieldSigoutenMask) != 0
}

// SetSigouten This is the output enable control bit for low speed channel0.
func (r *RegisterLsch7conf0Type) SetSigouten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLsch7conf0FieldSigoutenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLsch7conf0FieldSigoutenMask)
	}
}

const (
	RegisterLsch7conf0FieldIdlelvShift = 3
	RegisterLsch7conf0FieldIdlelvMask  = 0x8
)

// GetIdlelv This bit is used to control the output value when low speed channel0 is off.
func (r *RegisterLsch7conf0Type) GetIdlelv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLsch7conf0FieldIdlelvMask) != 0
}

// SetIdlelv This bit is used to control the output value when low speed channel0 is off.
func (r *RegisterLsch7conf0Type) SetIdlelv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLsch7conf0FieldIdlelvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLsch7conf0FieldIdlelvMask)
	}
}

const (
	RegisterLsch7conf0FieldParaupShift = 4
	RegisterLsch7conf0FieldParaupMask  = 0x10
)

// GetParaup This bit is used to update register LEDC_LSCH0_HPOINT and LEDC_LSCH0_DUTY for low speed channel0.
func (r *RegisterLsch7conf0Type) GetParaup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLsch7conf0FieldParaupMask) != 0
}

// SetParaup This bit is used to update register LEDC_LSCH0_HPOINT and LEDC_LSCH0_DUTY for low speed channel0.
func (r *RegisterLsch7conf0Type) SetParaup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLsch7conf0FieldParaupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLsch7conf0FieldParaupMask)
	}
}

type RegisterLsch7hpointType uint32

func (r *RegisterLsch7hpointType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLsch7hpointType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLsch7hpointType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLsch7hpointType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLsch7hpointType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLsch7hpointFieldHpointShift = 0
	RegisterLsch7hpointFieldHpointMask  = 0xfffff
)

// GetHpoint The output value changes to high when lstimerx(x=[0 3]) selected by low speed channel0 has reached reg_hpoint_lsch0[19:0]
func (r *RegisterLsch7hpointType) GetHpoint() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLsch7hpointFieldHpointMask) >> RegisterLsch7hpointFieldHpointShift)
}

// SetHpoint The output value changes to high when lstimerx(x=[0 3]) selected by low speed channel0 has reached reg_hpoint_lsch0[19:0]
func (r *RegisterLsch7hpointType) SetHpoint(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLsch7hpointFieldHpointMask)|(uint32(value)<<RegisterLsch7hpointFieldHpointShift))
}

type RegisterLsch7dutyType uint32

func (r *RegisterLsch7dutyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLsch7dutyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLsch7dutyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLsch7dutyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLsch7dutyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLsch7dutyFieldDutyShift = 0
	RegisterLsch7dutyFieldDutyMask  = 0x1ffffff
)

// GetDuty This register represents the current duty of the output signal for low speed channel0.
func (r *RegisterLsch7dutyType) GetDuty() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLsch7dutyFieldDutyMask) >> RegisterLsch7dutyFieldDutyShift)
}

// SetDuty This register represents the current duty of the output signal for low speed channel0.
func (r *RegisterLsch7dutyType) SetDuty(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLsch7dutyFieldDutyMask)|(uint32(value)<<RegisterLsch7dutyFieldDutyShift))
}

type RegisterLsch7conf1Type uint32

func (r *RegisterLsch7conf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLsch7conf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLsch7conf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLsch7conf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLsch7conf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLsch7conf1FieldDutyscaleShift = 0
	RegisterLsch7conf1FieldDutyscaleMask  = 0x3ff
)

// GetDutyscale This register controls the increase or decrease step scale for low speed channel0.
func (r *RegisterLsch7conf1Type) GetDutyscale() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLsch7conf1FieldDutyscaleMask) >> RegisterLsch7conf1FieldDutyscaleShift)
}

// SetDutyscale This register controls the increase or decrease step scale for low speed channel0.
func (r *RegisterLsch7conf1Type) SetDutyscale(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLsch7conf1FieldDutyscaleMask)|(uint32(value)<<RegisterLsch7conf1FieldDutyscaleShift))
}

const (
	RegisterLsch7conf1FieldDutycycleShift = 10
	RegisterLsch7conf1FieldDutycycleMask  = 0xffc00
)

// GetDutycycle This register is used to increase or decrease the duty every reg_duty_cycle_lsch0 cycles for low speed channel0.
func (r *RegisterLsch7conf1Type) GetDutycycle() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLsch7conf1FieldDutycycleMask) >> RegisterLsch7conf1FieldDutycycleShift)
}

// SetDutycycle This register is used to increase or decrease the duty every reg_duty_cycle_lsch0 cycles for low speed channel0.
func (r *RegisterLsch7conf1Type) SetDutycycle(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLsch7conf1FieldDutycycleMask)|(uint32(value)<<RegisterLsch7conf1FieldDutycycleShift))
}

const (
	RegisterLsch7conf1FieldDutynumShift = 20
	RegisterLsch7conf1FieldDutynumMask  = 0x3ff00000
)

// GetDutynum This register is used to control the num of increased or decreased times for low speed channel6.
func (r *RegisterLsch7conf1Type) GetDutynum() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLsch7conf1FieldDutynumMask) >> RegisterLsch7conf1FieldDutynumShift)
}

// SetDutynum This register is used to control the num of increased or decreased times for low speed channel6.
func (r *RegisterLsch7conf1Type) SetDutynum(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLsch7conf1FieldDutynumMask)|(uint32(value)<<RegisterLsch7conf1FieldDutynumShift))
}

const (
	RegisterLsch7conf1FieldDutyincShift = 30
	RegisterLsch7conf1FieldDutyincMask  = 0x40000000
)

// GetDutyinc This register is used to increase the duty of output signal or decrease the duty of output signal for low speed channel6.
func (r *RegisterLsch7conf1Type) GetDutyinc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLsch7conf1FieldDutyincMask) != 0
}

// SetDutyinc This register is used to increase the duty of output signal or decrease the duty of output signal for low speed channel6.
func (r *RegisterLsch7conf1Type) SetDutyinc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLsch7conf1FieldDutyincMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLsch7conf1FieldDutyincMask)
	}
}

const (
	RegisterLsch7conf1FieldDutystartShift = 31
	RegisterLsch7conf1FieldDutystartMask  = 0x80000000
)

// GetDutystart When reg_duty_num_hsch1 reg_duty_cycle_hsch1 and reg_duty_scale_hsch1 has been configured. these register won't take effect until set reg_duty_start_hsch1. this bit is automatically cleared by hardware.
func (r *RegisterLsch7conf1Type) GetDutystart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLsch7conf1FieldDutystartMask) != 0
}

// SetDutystart When reg_duty_num_hsch1 reg_duty_cycle_hsch1 and reg_duty_scale_hsch1 has been configured. these register won't take effect until set reg_duty_start_hsch1. this bit is automatically cleared by hardware.
func (r *RegisterLsch7conf1Type) SetDutystart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLsch7conf1FieldDutystartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLsch7conf1FieldDutystartMask)
	}
}

type RegisterLsch7dutyrType uint32

func (r *RegisterLsch7dutyrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLsch7dutyrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLsch7dutyrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLsch7dutyrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLsch7dutyrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLsch7dutyrFieldDutyrShift = 0
	RegisterLsch7dutyrFieldDutyrMask  = 0x1ffffff
)

// GetDutyr This register represents the current duty cycle of the output signal for low-speed channel %s
func (r *RegisterLsch7dutyrType) GetDutyr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLsch7dutyrFieldDutyrMask) >> RegisterLsch7dutyrFieldDutyrShift)
}

type RegisterHstimer0confType uint32

func (r *RegisterHstimer0confType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHstimer0confType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHstimer0confType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHstimer0confType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHstimer0confType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHstimer0confFieldDutyresShift = 0
	RegisterHstimer0confFieldDutyresMask  = 0x1f
)

// GetDutyres This register controls the range of the counter in high speed timer0. the counter range is [0 2**reg_hstimer0_lim] the max bit width for counter is 20.
func (r *RegisterHstimer0confType) GetDutyres() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHstimer0confFieldDutyresMask) >> RegisterHstimer0confFieldDutyresShift)
}

// SetDutyres This register controls the range of the counter in high speed timer0. the counter range is [0 2**reg_hstimer0_lim] the max bit width for counter is 20.
func (r *RegisterHstimer0confType) SetDutyres(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHstimer0confFieldDutyresMask)|(uint32(value)<<RegisterHstimer0confFieldDutyresShift))
}

const (
	RegisterHstimer0confFieldDivnumShift = 5
	RegisterHstimer0confFieldDivnumMask  = 0x7fffe0
)

// GetDivnum This register is used to configure parameter for divider in high speed timer0 the least significant eight bits represent the decimal part.
func (r *RegisterHstimer0confType) GetDivnum() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHstimer0confFieldDivnumMask) >> RegisterHstimer0confFieldDivnumShift)
}

// SetDivnum This register is used to configure parameter for divider in high speed timer0 the least significant eight bits represent the decimal part.
func (r *RegisterHstimer0confType) SetDivnum(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHstimer0confFieldDivnumMask)|(uint32(value)<<RegisterHstimer0confFieldDivnumShift))
}

const (
	RegisterHstimer0confFieldPauseShift = 23
	RegisterHstimer0confFieldPauseMask  = 0x800000
)

// GetPause This bit is used to pause the counter in high speed timer0
func (r *RegisterHstimer0confType) GetPause() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHstimer0confFieldPauseMask) != 0
}

// SetPause This bit is used to pause the counter in high speed timer0
func (r *RegisterHstimer0confType) SetPause(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHstimer0confFieldPauseMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHstimer0confFieldPauseMask)
	}
}

const (
	RegisterHstimer0confFieldRstShift = 24
	RegisterHstimer0confFieldRstMask  = 0x1000000
)

// GetRst This bit is used to reset high speed timer0 the counter will be 0 after reset.
func (r *RegisterHstimer0confType) GetRst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHstimer0confFieldRstMask) != 0
}

// SetRst This bit is used to reset high speed timer0 the counter will be 0 after reset.
func (r *RegisterHstimer0confType) SetRst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHstimer0confFieldRstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHstimer0confFieldRstMask)
	}
}

const (
	RegisterHstimer0confFieldTickselShift = 25
	RegisterHstimer0confFieldTickselMask  = 0x2000000
)

// GetTicksel This bit is used to choose apb_clk or ref_tick for high speed timer0. 1'b1:apb_clk 0:ref_tick
func (r *RegisterHstimer0confType) GetTicksel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHstimer0confFieldTickselMask) != 0
}

// SetTicksel This bit is used to choose apb_clk or ref_tick for high speed timer0. 1'b1:apb_clk 0:ref_tick
func (r *RegisterHstimer0confType) SetTicksel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHstimer0confFieldTickselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHstimer0confFieldTickselMask)
	}
}

type RegisterHstimer0valueType uint32

func (r *RegisterHstimer0valueType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHstimer0valueType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHstimer0valueType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHstimer0valueType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHstimer0valueType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHstimer0valueFieldCntShift = 0
	RegisterHstimer0valueFieldCntMask  = 0xfffff
)

// GetCnt software can read this register to get the current counter value in high speed timer0
func (r *RegisterHstimer0valueType) GetCnt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHstimer0valueFieldCntMask) >> RegisterHstimer0valueFieldCntShift)
}

type RegisterHstimer1confType uint32

func (r *RegisterHstimer1confType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHstimer1confType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHstimer1confType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHstimer1confType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHstimer1confType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHstimer1confFieldDutyresShift = 0
	RegisterHstimer1confFieldDutyresMask  = 0x1f
)

// GetDutyres This register controls the range of the counter in high speed timer0. the counter range is [0 2**reg_hstimer0_lim] the max bit width for counter is 20.
func (r *RegisterHstimer1confType) GetDutyres() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHstimer1confFieldDutyresMask) >> RegisterHstimer1confFieldDutyresShift)
}

// SetDutyres This register controls the range of the counter in high speed timer0. the counter range is [0 2**reg_hstimer0_lim] the max bit width for counter is 20.
func (r *RegisterHstimer1confType) SetDutyres(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHstimer1confFieldDutyresMask)|(uint32(value)<<RegisterHstimer1confFieldDutyresShift))
}

const (
	RegisterHstimer1confFieldDivnumShift = 5
	RegisterHstimer1confFieldDivnumMask  = 0x7fffe0
)

// GetDivnum This register is used to configure parameter for divider in high speed timer0 the least significant eight bits represent the decimal part.
func (r *RegisterHstimer1confType) GetDivnum() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHstimer1confFieldDivnumMask) >> RegisterHstimer1confFieldDivnumShift)
}

// SetDivnum This register is used to configure parameter for divider in high speed timer0 the least significant eight bits represent the decimal part.
func (r *RegisterHstimer1confType) SetDivnum(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHstimer1confFieldDivnumMask)|(uint32(value)<<RegisterHstimer1confFieldDivnumShift))
}

const (
	RegisterHstimer1confFieldPauseShift = 23
	RegisterHstimer1confFieldPauseMask  = 0x800000
)

// GetPause This bit is used to pause the counter in high speed timer0
func (r *RegisterHstimer1confType) GetPause() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHstimer1confFieldPauseMask) != 0
}

// SetPause This bit is used to pause the counter in high speed timer0
func (r *RegisterHstimer1confType) SetPause(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHstimer1confFieldPauseMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHstimer1confFieldPauseMask)
	}
}

const (
	RegisterHstimer1confFieldRstShift = 24
	RegisterHstimer1confFieldRstMask  = 0x1000000
)

// GetRst This bit is used to reset high speed timer0 the counter will be 0 after reset.
func (r *RegisterHstimer1confType) GetRst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHstimer1confFieldRstMask) != 0
}

// SetRst This bit is used to reset high speed timer0 the counter will be 0 after reset.
func (r *RegisterHstimer1confType) SetRst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHstimer1confFieldRstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHstimer1confFieldRstMask)
	}
}

const (
	RegisterHstimer1confFieldTickselShift = 25
	RegisterHstimer1confFieldTickselMask  = 0x2000000
)

// GetTicksel This bit is used to choose apb_clk or ref_tick for high speed timer0. 1'b1:apb_clk 0:ref_tick
func (r *RegisterHstimer1confType) GetTicksel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHstimer1confFieldTickselMask) != 0
}

// SetTicksel This bit is used to choose apb_clk or ref_tick for high speed timer0. 1'b1:apb_clk 0:ref_tick
func (r *RegisterHstimer1confType) SetTicksel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHstimer1confFieldTickselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHstimer1confFieldTickselMask)
	}
}

type RegisterHstimer1valueType uint32

func (r *RegisterHstimer1valueType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHstimer1valueType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHstimer1valueType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHstimer1valueType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHstimer1valueType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHstimer1valueFieldCntShift = 0
	RegisterHstimer1valueFieldCntMask  = 0xfffff
)

// GetCnt software can read this register to get the current counter value in high speed timer0
func (r *RegisterHstimer1valueType) GetCnt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHstimer1valueFieldCntMask) >> RegisterHstimer1valueFieldCntShift)
}

type RegisterHstimer2confType uint32

func (r *RegisterHstimer2confType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHstimer2confType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHstimer2confType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHstimer2confType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHstimer2confType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHstimer2confFieldDutyresShift = 0
	RegisterHstimer2confFieldDutyresMask  = 0x1f
)

// GetDutyres This register controls the range of the counter in high speed timer0. the counter range is [0 2**reg_hstimer0_lim] the max bit width for counter is 20.
func (r *RegisterHstimer2confType) GetDutyres() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHstimer2confFieldDutyresMask) >> RegisterHstimer2confFieldDutyresShift)
}

// SetDutyres This register controls the range of the counter in high speed timer0. the counter range is [0 2**reg_hstimer0_lim] the max bit width for counter is 20.
func (r *RegisterHstimer2confType) SetDutyres(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHstimer2confFieldDutyresMask)|(uint32(value)<<RegisterHstimer2confFieldDutyresShift))
}

const (
	RegisterHstimer2confFieldDivnumShift = 5
	RegisterHstimer2confFieldDivnumMask  = 0x7fffe0
)

// GetDivnum This register is used to configure parameter for divider in high speed timer0 the least significant eight bits represent the decimal part.
func (r *RegisterHstimer2confType) GetDivnum() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHstimer2confFieldDivnumMask) >> RegisterHstimer2confFieldDivnumShift)
}

// SetDivnum This register is used to configure parameter for divider in high speed timer0 the least significant eight bits represent the decimal part.
func (r *RegisterHstimer2confType) SetDivnum(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHstimer2confFieldDivnumMask)|(uint32(value)<<RegisterHstimer2confFieldDivnumShift))
}

const (
	RegisterHstimer2confFieldPauseShift = 23
	RegisterHstimer2confFieldPauseMask  = 0x800000
)

// GetPause This bit is used to pause the counter in high speed timer0
func (r *RegisterHstimer2confType) GetPause() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHstimer2confFieldPauseMask) != 0
}

// SetPause This bit is used to pause the counter in high speed timer0
func (r *RegisterHstimer2confType) SetPause(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHstimer2confFieldPauseMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHstimer2confFieldPauseMask)
	}
}

const (
	RegisterHstimer2confFieldRstShift = 24
	RegisterHstimer2confFieldRstMask  = 0x1000000
)

// GetRst This bit is used to reset high speed timer0 the counter will be 0 after reset.
func (r *RegisterHstimer2confType) GetRst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHstimer2confFieldRstMask) != 0
}

// SetRst This bit is used to reset high speed timer0 the counter will be 0 after reset.
func (r *RegisterHstimer2confType) SetRst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHstimer2confFieldRstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHstimer2confFieldRstMask)
	}
}

const (
	RegisterHstimer2confFieldTickselShift = 25
	RegisterHstimer2confFieldTickselMask  = 0x2000000
)

// GetTicksel This bit is used to choose apb_clk or ref_tick for high speed timer0. 1'b1:apb_clk 0:ref_tick
func (r *RegisterHstimer2confType) GetTicksel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHstimer2confFieldTickselMask) != 0
}

// SetTicksel This bit is used to choose apb_clk or ref_tick for high speed timer0. 1'b1:apb_clk 0:ref_tick
func (r *RegisterHstimer2confType) SetTicksel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHstimer2confFieldTickselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHstimer2confFieldTickselMask)
	}
}

type RegisterHstimer2valueType uint32

func (r *RegisterHstimer2valueType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHstimer2valueType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHstimer2valueType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHstimer2valueType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHstimer2valueType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHstimer2valueFieldCntShift = 0
	RegisterHstimer2valueFieldCntMask  = 0xfffff
)

// GetCnt software can read this register to get the current counter value in high speed timer0
func (r *RegisterHstimer2valueType) GetCnt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHstimer2valueFieldCntMask) >> RegisterHstimer2valueFieldCntShift)
}

type RegisterHstimer3confType uint32

func (r *RegisterHstimer3confType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHstimer3confType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHstimer3confType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHstimer3confType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHstimer3confType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHstimer3confFieldDutyresShift = 0
	RegisterHstimer3confFieldDutyresMask  = 0x1f
)

// GetDutyres This register controls the range of the counter in high speed timer0. the counter range is [0 2**reg_hstimer0_lim] the max bit width for counter is 20.
func (r *RegisterHstimer3confType) GetDutyres() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHstimer3confFieldDutyresMask) >> RegisterHstimer3confFieldDutyresShift)
}

// SetDutyres This register controls the range of the counter in high speed timer0. the counter range is [0 2**reg_hstimer0_lim] the max bit width for counter is 20.
func (r *RegisterHstimer3confType) SetDutyres(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHstimer3confFieldDutyresMask)|(uint32(value)<<RegisterHstimer3confFieldDutyresShift))
}

const (
	RegisterHstimer3confFieldDivnumShift = 5
	RegisterHstimer3confFieldDivnumMask  = 0x7fffe0
)

// GetDivnum This register is used to configure parameter for divider in high speed timer0 the least significant eight bits represent the decimal part.
func (r *RegisterHstimer3confType) GetDivnum() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHstimer3confFieldDivnumMask) >> RegisterHstimer3confFieldDivnumShift)
}

// SetDivnum This register is used to configure parameter for divider in high speed timer0 the least significant eight bits represent the decimal part.
func (r *RegisterHstimer3confType) SetDivnum(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHstimer3confFieldDivnumMask)|(uint32(value)<<RegisterHstimer3confFieldDivnumShift))
}

const (
	RegisterHstimer3confFieldPauseShift = 23
	RegisterHstimer3confFieldPauseMask  = 0x800000
)

// GetPause This bit is used to pause the counter in high speed timer0
func (r *RegisterHstimer3confType) GetPause() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHstimer3confFieldPauseMask) != 0
}

// SetPause This bit is used to pause the counter in high speed timer0
func (r *RegisterHstimer3confType) SetPause(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHstimer3confFieldPauseMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHstimer3confFieldPauseMask)
	}
}

const (
	RegisterHstimer3confFieldRstShift = 24
	RegisterHstimer3confFieldRstMask  = 0x1000000
)

// GetRst This bit is used to reset high speed timer0 the counter will be 0 after reset.
func (r *RegisterHstimer3confType) GetRst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHstimer3confFieldRstMask) != 0
}

// SetRst This bit is used to reset high speed timer0 the counter will be 0 after reset.
func (r *RegisterHstimer3confType) SetRst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHstimer3confFieldRstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHstimer3confFieldRstMask)
	}
}

const (
	RegisterHstimer3confFieldTickselShift = 25
	RegisterHstimer3confFieldTickselMask  = 0x2000000
)

// GetTicksel This bit is used to choose apb_clk or ref_tick for high speed timer0. 1'b1:apb_clk 0:ref_tick
func (r *RegisterHstimer3confType) GetTicksel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHstimer3confFieldTickselMask) != 0
}

// SetTicksel This bit is used to choose apb_clk or ref_tick for high speed timer0. 1'b1:apb_clk 0:ref_tick
func (r *RegisterHstimer3confType) SetTicksel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHstimer3confFieldTickselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHstimer3confFieldTickselMask)
	}
}

type RegisterHstimer3valueType uint32

func (r *RegisterHstimer3valueType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHstimer3valueType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHstimer3valueType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHstimer3valueType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHstimer3valueType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHstimer3valueFieldCntShift = 0
	RegisterHstimer3valueFieldCntMask  = 0xfffff
)

// GetCnt software can read this register to get the current counter value in high speed timer0
func (r *RegisterHstimer3valueType) GetCnt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHstimer3valueFieldCntMask) >> RegisterHstimer3valueFieldCntShift)
}

type RegisterLstimer0confType uint32

func (r *RegisterLstimer0confType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLstimer0confType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLstimer0confType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLstimer0confType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLstimer0confType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLstimer0confFieldDutyresShift = 0
	RegisterLstimer0confFieldDutyresMask  = 0x1f
)

// GetDutyres This register controls the range of the counter in low speed timer0. the counter range is [0 2**reg_lstimer0_lim] the max bit width for counter is 20.
func (r *RegisterLstimer0confType) GetDutyres() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLstimer0confFieldDutyresMask) >> RegisterLstimer0confFieldDutyresShift)
}

// SetDutyres This register controls the range of the counter in low speed timer0. the counter range is [0 2**reg_lstimer0_lim] the max bit width for counter is 20.
func (r *RegisterLstimer0confType) SetDutyres(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLstimer0confFieldDutyresMask)|(uint32(value)<<RegisterLstimer0confFieldDutyresShift))
}

const (
	RegisterLstimer0confFieldDivnumShift = 5
	RegisterLstimer0confFieldDivnumMask  = 0x7fffe0
)

// GetDivnum This register is used to configure parameter for divider in low speed timer0 the least significant eight bits represent the decimal part.
func (r *RegisterLstimer0confType) GetDivnum() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLstimer0confFieldDivnumMask) >> RegisterLstimer0confFieldDivnumShift)
}

// SetDivnum This register is used to configure parameter for divider in low speed timer0 the least significant eight bits represent the decimal part.
func (r *RegisterLstimer0confType) SetDivnum(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLstimer0confFieldDivnumMask)|(uint32(value)<<RegisterLstimer0confFieldDivnumShift))
}

const (
	RegisterLstimer0confFieldPauseShift = 23
	RegisterLstimer0confFieldPauseMask  = 0x800000
)

// GetPause This bit is used to pause the counter in low speed timer0.
func (r *RegisterLstimer0confType) GetPause() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLstimer0confFieldPauseMask) != 0
}

// SetPause This bit is used to pause the counter in low speed timer0.
func (r *RegisterLstimer0confType) SetPause(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLstimer0confFieldPauseMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLstimer0confFieldPauseMask)
	}
}

const (
	RegisterLstimer0confFieldRstShift = 24
	RegisterLstimer0confFieldRstMask  = 0x1000000
)

// GetRst This bit is used to reset low speed timer0 the counter will be 0 after reset.
func (r *RegisterLstimer0confType) GetRst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLstimer0confFieldRstMask) != 0
}

// SetRst This bit is used to reset low speed timer0 the counter will be 0 after reset.
func (r *RegisterLstimer0confType) SetRst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLstimer0confFieldRstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLstimer0confFieldRstMask)
	}
}

const (
	RegisterLstimer0confFieldTickselShift = 25
	RegisterLstimer0confFieldTickselMask  = 0x2000000
)

// GetTicksel This bit is used to choose slow_clk or ref_tick for low speed timer0. 1'b1:slow_clk 0:ref_tick
func (r *RegisterLstimer0confType) GetTicksel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLstimer0confFieldTickselMask) != 0
}

// SetTicksel This bit is used to choose slow_clk or ref_tick for low speed timer0. 1'b1:slow_clk 0:ref_tick
func (r *RegisterLstimer0confType) SetTicksel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLstimer0confFieldTickselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLstimer0confFieldTickselMask)
	}
}

const (
	RegisterLstimer0confFieldParaupShift = 26
	RegisterLstimer0confFieldParaupMask  = 0x4000000
)

// GetParaup Set this bit to update reg_div_num_lstime0 and reg_lstimer0_lim.
func (r *RegisterLstimer0confType) GetParaup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLstimer0confFieldParaupMask) != 0
}

// SetParaup Set this bit to update reg_div_num_lstime0 and reg_lstimer0_lim.
func (r *RegisterLstimer0confType) SetParaup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLstimer0confFieldParaupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLstimer0confFieldParaupMask)
	}
}

type RegisterLstimer0valueType uint32

func (r *RegisterLstimer0valueType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLstimer0valueType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLstimer0valueType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLstimer0valueType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLstimer0valueType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLstimer0valueFieldCntShift = 0
	RegisterLstimer0valueFieldCntMask  = 0xfffff
)

// GetCnt software can read this register to get the current counter value in low speed timer0.
func (r *RegisterLstimer0valueType) GetCnt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLstimer0valueFieldCntMask) >> RegisterLstimer0valueFieldCntShift)
}

type RegisterLstimer1confType uint32

func (r *RegisterLstimer1confType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLstimer1confType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLstimer1confType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLstimer1confType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLstimer1confType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLstimer1confFieldDutyresShift = 0
	RegisterLstimer1confFieldDutyresMask  = 0x1f
)

// GetDutyres This register controls the range of the counter in low speed timer0. the counter range is [0 2**reg_lstimer0_lim] the max bit width for counter is 20.
func (r *RegisterLstimer1confType) GetDutyres() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLstimer1confFieldDutyresMask) >> RegisterLstimer1confFieldDutyresShift)
}

// SetDutyres This register controls the range of the counter in low speed timer0. the counter range is [0 2**reg_lstimer0_lim] the max bit width for counter is 20.
func (r *RegisterLstimer1confType) SetDutyres(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLstimer1confFieldDutyresMask)|(uint32(value)<<RegisterLstimer1confFieldDutyresShift))
}

const (
	RegisterLstimer1confFieldDivnumShift = 5
	RegisterLstimer1confFieldDivnumMask  = 0x7fffe0
)

// GetDivnum This register is used to configure parameter for divider in low speed timer0 the least significant eight bits represent the decimal part.
func (r *RegisterLstimer1confType) GetDivnum() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLstimer1confFieldDivnumMask) >> RegisterLstimer1confFieldDivnumShift)
}

// SetDivnum This register is used to configure parameter for divider in low speed timer0 the least significant eight bits represent the decimal part.
func (r *RegisterLstimer1confType) SetDivnum(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLstimer1confFieldDivnumMask)|(uint32(value)<<RegisterLstimer1confFieldDivnumShift))
}

const (
	RegisterLstimer1confFieldPauseShift = 23
	RegisterLstimer1confFieldPauseMask  = 0x800000
)

// GetPause This bit is used to pause the counter in low speed timer0.
func (r *RegisterLstimer1confType) GetPause() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLstimer1confFieldPauseMask) != 0
}

// SetPause This bit is used to pause the counter in low speed timer0.
func (r *RegisterLstimer1confType) SetPause(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLstimer1confFieldPauseMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLstimer1confFieldPauseMask)
	}
}

const (
	RegisterLstimer1confFieldRstShift = 24
	RegisterLstimer1confFieldRstMask  = 0x1000000
)

// GetRst This bit is used to reset low speed timer0 the counter will be 0 after reset.
func (r *RegisterLstimer1confType) GetRst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLstimer1confFieldRstMask) != 0
}

// SetRst This bit is used to reset low speed timer0 the counter will be 0 after reset.
func (r *RegisterLstimer1confType) SetRst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLstimer1confFieldRstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLstimer1confFieldRstMask)
	}
}

const (
	RegisterLstimer1confFieldTickselShift = 25
	RegisterLstimer1confFieldTickselMask  = 0x2000000
)

// GetTicksel This bit is used to choose slow_clk or ref_tick for low speed timer0. 1'b1:slow_clk 0:ref_tick
func (r *RegisterLstimer1confType) GetTicksel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLstimer1confFieldTickselMask) != 0
}

// SetTicksel This bit is used to choose slow_clk or ref_tick for low speed timer0. 1'b1:slow_clk 0:ref_tick
func (r *RegisterLstimer1confType) SetTicksel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLstimer1confFieldTickselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLstimer1confFieldTickselMask)
	}
}

const (
	RegisterLstimer1confFieldParaupShift = 26
	RegisterLstimer1confFieldParaupMask  = 0x4000000
)

// GetParaup Set this bit to update reg_div_num_lstime0 and reg_lstimer0_lim.
func (r *RegisterLstimer1confType) GetParaup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLstimer1confFieldParaupMask) != 0
}

// SetParaup Set this bit to update reg_div_num_lstime0 and reg_lstimer0_lim.
func (r *RegisterLstimer1confType) SetParaup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLstimer1confFieldParaupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLstimer1confFieldParaupMask)
	}
}

type RegisterLstimer1valueType uint32

func (r *RegisterLstimer1valueType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLstimer1valueType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLstimer1valueType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLstimer1valueType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLstimer1valueType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLstimer1valueFieldCntShift = 0
	RegisterLstimer1valueFieldCntMask  = 0xfffff
)

// GetCnt software can read this register to get the current counter value in low speed timer0.
func (r *RegisterLstimer1valueType) GetCnt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLstimer1valueFieldCntMask) >> RegisterLstimer1valueFieldCntShift)
}

type RegisterLstimer2confType uint32

func (r *RegisterLstimer2confType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLstimer2confType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLstimer2confType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLstimer2confType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLstimer2confType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLstimer2confFieldDutyresShift = 0
	RegisterLstimer2confFieldDutyresMask  = 0x1f
)

// GetDutyres This register controls the range of the counter in low speed timer0. the counter range is [0 2**reg_lstimer0_lim] the max bit width for counter is 20.
func (r *RegisterLstimer2confType) GetDutyres() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLstimer2confFieldDutyresMask) >> RegisterLstimer2confFieldDutyresShift)
}

// SetDutyres This register controls the range of the counter in low speed timer0. the counter range is [0 2**reg_lstimer0_lim] the max bit width for counter is 20.
func (r *RegisterLstimer2confType) SetDutyres(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLstimer2confFieldDutyresMask)|(uint32(value)<<RegisterLstimer2confFieldDutyresShift))
}

const (
	RegisterLstimer2confFieldDivnumShift = 5
	RegisterLstimer2confFieldDivnumMask  = 0x7fffe0
)

// GetDivnum This register is used to configure parameter for divider in low speed timer0 the least significant eight bits represent the decimal part.
func (r *RegisterLstimer2confType) GetDivnum() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLstimer2confFieldDivnumMask) >> RegisterLstimer2confFieldDivnumShift)
}

// SetDivnum This register is used to configure parameter for divider in low speed timer0 the least significant eight bits represent the decimal part.
func (r *RegisterLstimer2confType) SetDivnum(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLstimer2confFieldDivnumMask)|(uint32(value)<<RegisterLstimer2confFieldDivnumShift))
}

const (
	RegisterLstimer2confFieldPauseShift = 23
	RegisterLstimer2confFieldPauseMask  = 0x800000
)

// GetPause This bit is used to pause the counter in low speed timer0.
func (r *RegisterLstimer2confType) GetPause() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLstimer2confFieldPauseMask) != 0
}

// SetPause This bit is used to pause the counter in low speed timer0.
func (r *RegisterLstimer2confType) SetPause(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLstimer2confFieldPauseMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLstimer2confFieldPauseMask)
	}
}

const (
	RegisterLstimer2confFieldRstShift = 24
	RegisterLstimer2confFieldRstMask  = 0x1000000
)

// GetRst This bit is used to reset low speed timer0 the counter will be 0 after reset.
func (r *RegisterLstimer2confType) GetRst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLstimer2confFieldRstMask) != 0
}

// SetRst This bit is used to reset low speed timer0 the counter will be 0 after reset.
func (r *RegisterLstimer2confType) SetRst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLstimer2confFieldRstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLstimer2confFieldRstMask)
	}
}

const (
	RegisterLstimer2confFieldTickselShift = 25
	RegisterLstimer2confFieldTickselMask  = 0x2000000
)

// GetTicksel This bit is used to choose slow_clk or ref_tick for low speed timer0. 1'b1:slow_clk 0:ref_tick
func (r *RegisterLstimer2confType) GetTicksel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLstimer2confFieldTickselMask) != 0
}

// SetTicksel This bit is used to choose slow_clk or ref_tick for low speed timer0. 1'b1:slow_clk 0:ref_tick
func (r *RegisterLstimer2confType) SetTicksel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLstimer2confFieldTickselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLstimer2confFieldTickselMask)
	}
}

const (
	RegisterLstimer2confFieldParaupShift = 26
	RegisterLstimer2confFieldParaupMask  = 0x4000000
)

// GetParaup Set this bit to update reg_div_num_lstime0 and reg_lstimer0_lim.
func (r *RegisterLstimer2confType) GetParaup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLstimer2confFieldParaupMask) != 0
}

// SetParaup Set this bit to update reg_div_num_lstime0 and reg_lstimer0_lim.
func (r *RegisterLstimer2confType) SetParaup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLstimer2confFieldParaupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLstimer2confFieldParaupMask)
	}
}

type RegisterLstimer2valueType uint32

func (r *RegisterLstimer2valueType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLstimer2valueType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLstimer2valueType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLstimer2valueType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLstimer2valueType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLstimer2valueFieldCntShift = 0
	RegisterLstimer2valueFieldCntMask  = 0xfffff
)

// GetCnt software can read this register to get the current counter value in low speed timer0.
func (r *RegisterLstimer2valueType) GetCnt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLstimer2valueFieldCntMask) >> RegisterLstimer2valueFieldCntShift)
}

type RegisterLstimer3confType uint32

func (r *RegisterLstimer3confType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLstimer3confType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLstimer3confType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLstimer3confType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLstimer3confType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLstimer3confFieldDutyresShift = 0
	RegisterLstimer3confFieldDutyresMask  = 0x1f
)

// GetDutyres This register controls the range of the counter in low speed timer0. the counter range is [0 2**reg_lstimer0_lim] the max bit width for counter is 20.
func (r *RegisterLstimer3confType) GetDutyres() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLstimer3confFieldDutyresMask) >> RegisterLstimer3confFieldDutyresShift)
}

// SetDutyres This register controls the range of the counter in low speed timer0. the counter range is [0 2**reg_lstimer0_lim] the max bit width for counter is 20.
func (r *RegisterLstimer3confType) SetDutyres(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLstimer3confFieldDutyresMask)|(uint32(value)<<RegisterLstimer3confFieldDutyresShift))
}

const (
	RegisterLstimer3confFieldDivnumShift = 5
	RegisterLstimer3confFieldDivnumMask  = 0x7fffe0
)

// GetDivnum This register is used to configure parameter for divider in low speed timer0 the least significant eight bits represent the decimal part.
func (r *RegisterLstimer3confType) GetDivnum() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLstimer3confFieldDivnumMask) >> RegisterLstimer3confFieldDivnumShift)
}

// SetDivnum This register is used to configure parameter for divider in low speed timer0 the least significant eight bits represent the decimal part.
func (r *RegisterLstimer3confType) SetDivnum(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLstimer3confFieldDivnumMask)|(uint32(value)<<RegisterLstimer3confFieldDivnumShift))
}

const (
	RegisterLstimer3confFieldPauseShift = 23
	RegisterLstimer3confFieldPauseMask  = 0x800000
)

// GetPause This bit is used to pause the counter in low speed timer0.
func (r *RegisterLstimer3confType) GetPause() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLstimer3confFieldPauseMask) != 0
}

// SetPause This bit is used to pause the counter in low speed timer0.
func (r *RegisterLstimer3confType) SetPause(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLstimer3confFieldPauseMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLstimer3confFieldPauseMask)
	}
}

const (
	RegisterLstimer3confFieldRstShift = 24
	RegisterLstimer3confFieldRstMask  = 0x1000000
)

// GetRst This bit is used to reset low speed timer0 the counter will be 0 after reset.
func (r *RegisterLstimer3confType) GetRst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLstimer3confFieldRstMask) != 0
}

// SetRst This bit is used to reset low speed timer0 the counter will be 0 after reset.
func (r *RegisterLstimer3confType) SetRst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLstimer3confFieldRstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLstimer3confFieldRstMask)
	}
}

const (
	RegisterLstimer3confFieldTickselShift = 25
	RegisterLstimer3confFieldTickselMask  = 0x2000000
)

// GetTicksel This bit is used to choose slow_clk or ref_tick for low speed timer0. 1'b1:slow_clk 0:ref_tick
func (r *RegisterLstimer3confType) GetTicksel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLstimer3confFieldTickselMask) != 0
}

// SetTicksel This bit is used to choose slow_clk or ref_tick for low speed timer0. 1'b1:slow_clk 0:ref_tick
func (r *RegisterLstimer3confType) SetTicksel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLstimer3confFieldTickselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLstimer3confFieldTickselMask)
	}
}

const (
	RegisterLstimer3confFieldParaupShift = 26
	RegisterLstimer3confFieldParaupMask  = 0x4000000
)

// GetParaup Set this bit to update reg_div_num_lstime0 and reg_lstimer0_lim.
func (r *RegisterLstimer3confType) GetParaup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLstimer3confFieldParaupMask) != 0
}

// SetParaup Set this bit to update reg_div_num_lstime0 and reg_lstimer0_lim.
func (r *RegisterLstimer3confType) SetParaup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLstimer3confFieldParaupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLstimer3confFieldParaupMask)
	}
}

type RegisterLstimer3valueType uint32

func (r *RegisterLstimer3valueType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLstimer3valueType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLstimer3valueType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLstimer3valueType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLstimer3valueType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLstimer3valueFieldCntShift = 0
	RegisterLstimer3valueFieldCntMask  = 0xfffff
)

// GetCnt software can read this register to get the current counter value in low speed timer0.
func (r *RegisterLstimer3valueType) GetCnt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLstimer3valueFieldCntMask) >> RegisterLstimer3valueFieldCntShift)
}

type RegisterIntrawType uint32

func (r *RegisterIntrawType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntrawType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntrawType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntrawType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntrawType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntrawFieldHstimer0ovfintrawShift = 0
	RegisterIntrawFieldHstimer0ovfintrawMask  = 0x1
)

// GetHstimer0ovfintraw The interrupt raw bit for high speed channel0 counter overflow.
func (r *RegisterIntrawType) GetHstimer0ovfintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldHstimer0ovfintrawMask) != 0
}

const (
	RegisterIntrawFieldHstimer1ovfintrawShift = 1
	RegisterIntrawFieldHstimer1ovfintrawMask  = 0x2
)

// GetHstimer1ovfintraw The interrupt raw bit for high speed channel1 counter overflow.
func (r *RegisterIntrawType) GetHstimer1ovfintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldHstimer1ovfintrawMask) != 0
}

const (
	RegisterIntrawFieldHstimer2ovfintrawShift = 2
	RegisterIntrawFieldHstimer2ovfintrawMask  = 0x4
)

// GetHstimer2ovfintraw The interrupt raw bit for high speed channel2 counter overflow.
func (r *RegisterIntrawType) GetHstimer2ovfintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldHstimer2ovfintrawMask) != 0
}

const (
	RegisterIntrawFieldHstimer3ovfintrawShift = 3
	RegisterIntrawFieldHstimer3ovfintrawMask  = 0x8
)

// GetHstimer3ovfintraw The interrupt raw bit for high speed channel3 counter overflow.
func (r *RegisterIntrawType) GetHstimer3ovfintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldHstimer3ovfintrawMask) != 0
}

const (
	RegisterIntrawFieldLstimer0ovfintrawShift = 4
	RegisterIntrawFieldLstimer0ovfintrawMask  = 0x10
)

// GetLstimer0ovfintraw The interrupt raw bit for low speed channel0 counter overflow.
func (r *RegisterIntrawType) GetLstimer0ovfintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldLstimer0ovfintrawMask) != 0
}

const (
	RegisterIntrawFieldLstimer1ovfintrawShift = 5
	RegisterIntrawFieldLstimer1ovfintrawMask  = 0x20
)

// GetLstimer1ovfintraw The interrupt raw bit for low speed channel1 counter overflow.
func (r *RegisterIntrawType) GetLstimer1ovfintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldLstimer1ovfintrawMask) != 0
}

const (
	RegisterIntrawFieldLstimer2ovfintrawShift = 6
	RegisterIntrawFieldLstimer2ovfintrawMask  = 0x40
)

// GetLstimer2ovfintraw The interrupt raw bit for low speed channel2 counter overflow.
func (r *RegisterIntrawType) GetLstimer2ovfintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldLstimer2ovfintrawMask) != 0
}

const (
	RegisterIntrawFieldLstimer3ovfintrawShift = 7
	RegisterIntrawFieldLstimer3ovfintrawMask  = 0x80
)

// GetLstimer3ovfintraw The interrupt raw bit for low speed channel3 counter overflow.
func (r *RegisterIntrawType) GetLstimer3ovfintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldLstimer3ovfintrawMask) != 0
}

const (
	RegisterIntrawFieldDutychngendhsch0intrawShift = 8
	RegisterIntrawFieldDutychngendhsch0intrawMask  = 0x100
)

// GetDutychngendhsch0intraw The interrupt raw bit for high speed channel 0 duty change done.
func (r *RegisterIntrawType) GetDutychngendhsch0intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldDutychngendhsch0intrawMask) != 0
}

const (
	RegisterIntrawFieldDutychngendhsch1intrawShift = 9
	RegisterIntrawFieldDutychngendhsch1intrawMask  = 0x200
)

// GetDutychngendhsch1intraw The interrupt raw bit for high speed channel 1 duty change done.
func (r *RegisterIntrawType) GetDutychngendhsch1intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldDutychngendhsch1intrawMask) != 0
}

const (
	RegisterIntrawFieldDutychngendhsch2intrawShift = 10
	RegisterIntrawFieldDutychngendhsch2intrawMask  = 0x400
)

// GetDutychngendhsch2intraw The interrupt raw bit for high speed channel 2 duty change done.
func (r *RegisterIntrawType) GetDutychngendhsch2intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldDutychngendhsch2intrawMask) != 0
}

const (
	RegisterIntrawFieldDutychngendhsch3intrawShift = 11
	RegisterIntrawFieldDutychngendhsch3intrawMask  = 0x800
)

// GetDutychngendhsch3intraw The interrupt raw bit for high speed channel 3 duty change done.
func (r *RegisterIntrawType) GetDutychngendhsch3intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldDutychngendhsch3intrawMask) != 0
}

const (
	RegisterIntrawFieldDutychngendhsch4intrawShift = 12
	RegisterIntrawFieldDutychngendhsch4intrawMask  = 0x1000
)

// GetDutychngendhsch4intraw The interrupt raw bit for high speed channel 4 duty change done.
func (r *RegisterIntrawType) GetDutychngendhsch4intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldDutychngendhsch4intrawMask) != 0
}

const (
	RegisterIntrawFieldDutychngendhsch5intrawShift = 13
	RegisterIntrawFieldDutychngendhsch5intrawMask  = 0x2000
)

// GetDutychngendhsch5intraw The interrupt raw bit for high speed channel 5 duty change done.
func (r *RegisterIntrawType) GetDutychngendhsch5intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldDutychngendhsch5intrawMask) != 0
}

const (
	RegisterIntrawFieldDutychngendhsch6intrawShift = 14
	RegisterIntrawFieldDutychngendhsch6intrawMask  = 0x4000
)

// GetDutychngendhsch6intraw The interrupt raw bit for high speed channel 6 duty change done.
func (r *RegisterIntrawType) GetDutychngendhsch6intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldDutychngendhsch6intrawMask) != 0
}

const (
	RegisterIntrawFieldDutychngendhsch7intrawShift = 15
	RegisterIntrawFieldDutychngendhsch7intrawMask  = 0x8000
)

// GetDutychngendhsch7intraw The interrupt raw bit for high speed channel 7 duty change done.
func (r *RegisterIntrawType) GetDutychngendhsch7intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldDutychngendhsch7intrawMask) != 0
}

const (
	RegisterIntrawFieldDutychngendlsch0intrawShift = 16
	RegisterIntrawFieldDutychngendlsch0intrawMask  = 0x10000
)

// GetDutychngendlsch0intraw The interrupt raw bit for low speed channel 0 duty change done.
func (r *RegisterIntrawType) GetDutychngendlsch0intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldDutychngendlsch0intrawMask) != 0
}

const (
	RegisterIntrawFieldDutychngendlsch1intrawShift = 17
	RegisterIntrawFieldDutychngendlsch1intrawMask  = 0x20000
)

// GetDutychngendlsch1intraw The interrupt raw bit for low speed channel 1 duty change done.
func (r *RegisterIntrawType) GetDutychngendlsch1intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldDutychngendlsch1intrawMask) != 0
}

const (
	RegisterIntrawFieldDutychngendlsch2intrawShift = 18
	RegisterIntrawFieldDutychngendlsch2intrawMask  = 0x40000
)

// GetDutychngendlsch2intraw The interrupt raw bit for low speed channel 2 duty change done.
func (r *RegisterIntrawType) GetDutychngendlsch2intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldDutychngendlsch2intrawMask) != 0
}

const (
	RegisterIntrawFieldDutychngendlsch3intrawShift = 19
	RegisterIntrawFieldDutychngendlsch3intrawMask  = 0x80000
)

// GetDutychngendlsch3intraw The interrupt raw bit for low speed channel 3 duty change done.
func (r *RegisterIntrawType) GetDutychngendlsch3intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldDutychngendlsch3intrawMask) != 0
}

const (
	RegisterIntrawFieldDutychngendlsch4intrawShift = 20
	RegisterIntrawFieldDutychngendlsch4intrawMask  = 0x100000
)

// GetDutychngendlsch4intraw The interrupt raw bit for low speed channel 4 duty change done.
func (r *RegisterIntrawType) GetDutychngendlsch4intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldDutychngendlsch4intrawMask) != 0
}

const (
	RegisterIntrawFieldDutychngendlsch5intrawShift = 21
	RegisterIntrawFieldDutychngendlsch5intrawMask  = 0x200000
)

// GetDutychngendlsch5intraw The interrupt raw bit for low speed channel 5 duty change done.
func (r *RegisterIntrawType) GetDutychngendlsch5intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldDutychngendlsch5intrawMask) != 0
}

const (
	RegisterIntrawFieldDutychngendlsch6intrawShift = 22
	RegisterIntrawFieldDutychngendlsch6intrawMask  = 0x400000
)

// GetDutychngendlsch6intraw The interrupt raw bit for low speed channel 6 duty change done.
func (r *RegisterIntrawType) GetDutychngendlsch6intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldDutychngendlsch6intrawMask) != 0
}

const (
	RegisterIntrawFieldDutychngendlsch7intrawShift = 23
	RegisterIntrawFieldDutychngendlsch7intrawMask  = 0x800000
)

// GetDutychngendlsch7intraw The interrupt raw bit for low speed channel 7 duty change done.
func (r *RegisterIntrawType) GetDutychngendlsch7intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldDutychngendlsch7intrawMask) != 0
}

type RegisterIntstType uint32

func (r *RegisterIntstType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntstType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntstType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntstType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntstType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntstFieldHstimer0ovfintstShift = 0
	RegisterIntstFieldHstimer0ovfintstMask  = 0x1
)

// GetHstimer0ovfintst The interrupt status bit for high speed channel0 counter overflow event.
func (r *RegisterIntstType) GetHstimer0ovfintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldHstimer0ovfintstMask) != 0
}

const (
	RegisterIntstFieldHstimer1ovfintstShift = 1
	RegisterIntstFieldHstimer1ovfintstMask  = 0x2
)

// GetHstimer1ovfintst The interrupt status bit for high speed channel1 counter overflow event.
func (r *RegisterIntstType) GetHstimer1ovfintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldHstimer1ovfintstMask) != 0
}

const (
	RegisterIntstFieldHstimer2ovfintstShift = 2
	RegisterIntstFieldHstimer2ovfintstMask  = 0x4
)

// GetHstimer2ovfintst The interrupt status bit for high speed channel2 counter overflow event.
func (r *RegisterIntstType) GetHstimer2ovfintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldHstimer2ovfintstMask) != 0
}

const (
	RegisterIntstFieldHstimer3ovfintstShift = 3
	RegisterIntstFieldHstimer3ovfintstMask  = 0x8
)

// GetHstimer3ovfintst The interrupt status bit for high speed channel3 counter overflow event.
func (r *RegisterIntstType) GetHstimer3ovfintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldHstimer3ovfintstMask) != 0
}

const (
	RegisterIntstFieldLstimer0ovfintstShift = 4
	RegisterIntstFieldLstimer0ovfintstMask  = 0x10
)

// GetLstimer0ovfintst The interrupt status bit for low speed channel0 counter overflow event.
func (r *RegisterIntstType) GetLstimer0ovfintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldLstimer0ovfintstMask) != 0
}

const (
	RegisterIntstFieldLstimer1ovfintstShift = 5
	RegisterIntstFieldLstimer1ovfintstMask  = 0x20
)

// GetLstimer1ovfintst The interrupt status bit for low speed channel1 counter overflow event.
func (r *RegisterIntstType) GetLstimer1ovfintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldLstimer1ovfintstMask) != 0
}

const (
	RegisterIntstFieldLstimer2ovfintstShift = 6
	RegisterIntstFieldLstimer2ovfintstMask  = 0x40
)

// GetLstimer2ovfintst The interrupt status bit for low speed channel2 counter overflow event.
func (r *RegisterIntstType) GetLstimer2ovfintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldLstimer2ovfintstMask) != 0
}

const (
	RegisterIntstFieldLstimer3ovfintstShift = 7
	RegisterIntstFieldLstimer3ovfintstMask  = 0x80
)

// GetLstimer3ovfintst The interrupt status bit for low speed channel3 counter overflow event.
func (r *RegisterIntstType) GetLstimer3ovfintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldLstimer3ovfintstMask) != 0
}

const (
	RegisterIntstFieldDutychngendhsch0intstShift = 8
	RegisterIntstFieldDutychngendhsch0intstMask  = 0x100
)

// GetDutychngendhsch0intst The interrupt status bit for high speed channel 0 duty change done event.
func (r *RegisterIntstType) GetDutychngendhsch0intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldDutychngendhsch0intstMask) != 0
}

const (
	RegisterIntstFieldDutychngendhsch1intstShift = 9
	RegisterIntstFieldDutychngendhsch1intstMask  = 0x200
)

// GetDutychngendhsch1intst The interrupt status bit for high speed channel 1 duty change done event.
func (r *RegisterIntstType) GetDutychngendhsch1intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldDutychngendhsch1intstMask) != 0
}

const (
	RegisterIntstFieldDutychngendhsch2intstShift = 10
	RegisterIntstFieldDutychngendhsch2intstMask  = 0x400
)

// GetDutychngendhsch2intst The interrupt status bit for high speed channel 2 duty change done event.
func (r *RegisterIntstType) GetDutychngendhsch2intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldDutychngendhsch2intstMask) != 0
}

const (
	RegisterIntstFieldDutychngendhsch3intstShift = 11
	RegisterIntstFieldDutychngendhsch3intstMask  = 0x800
)

// GetDutychngendhsch3intst The interrupt status bit for high speed channel 3 duty change done event.
func (r *RegisterIntstType) GetDutychngendhsch3intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldDutychngendhsch3intstMask) != 0
}

const (
	RegisterIntstFieldDutychngendhsch4intstShift = 12
	RegisterIntstFieldDutychngendhsch4intstMask  = 0x1000
)

// GetDutychngendhsch4intst The interrupt status bit for high speed channel 4 duty change done event.
func (r *RegisterIntstType) GetDutychngendhsch4intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldDutychngendhsch4intstMask) != 0
}

const (
	RegisterIntstFieldDutychngendhsch5intstShift = 13
	RegisterIntstFieldDutychngendhsch5intstMask  = 0x2000
)

// GetDutychngendhsch5intst The interrupt status bit for high speed channel 5 duty change done event.
func (r *RegisterIntstType) GetDutychngendhsch5intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldDutychngendhsch5intstMask) != 0
}

const (
	RegisterIntstFieldDutychngendhsch6intstShift = 14
	RegisterIntstFieldDutychngendhsch6intstMask  = 0x4000
)

// GetDutychngendhsch6intst The interrupt status bit for high speed channel 6 duty change done event.
func (r *RegisterIntstType) GetDutychngendhsch6intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldDutychngendhsch6intstMask) != 0
}

const (
	RegisterIntstFieldDutychngendhsch7intstShift = 15
	RegisterIntstFieldDutychngendhsch7intstMask  = 0x8000
)

// GetDutychngendhsch7intst The interrupt status bit for high speed channel 7 duty change done event.
func (r *RegisterIntstType) GetDutychngendhsch7intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldDutychngendhsch7intstMask) != 0
}

const (
	RegisterIntstFieldDutychngendlsch0intstShift = 16
	RegisterIntstFieldDutychngendlsch0intstMask  = 0x10000
)

// GetDutychngendlsch0intst The interrupt status bit for low speed channel 0 duty change done event.
func (r *RegisterIntstType) GetDutychngendlsch0intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldDutychngendlsch0intstMask) != 0
}

const (
	RegisterIntstFieldDutychngendlsch1intstShift = 17
	RegisterIntstFieldDutychngendlsch1intstMask  = 0x20000
)

// GetDutychngendlsch1intst The interrupt status bit for low speed channel 1 duty change done event.
func (r *RegisterIntstType) GetDutychngendlsch1intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldDutychngendlsch1intstMask) != 0
}

const (
	RegisterIntstFieldDutychngendlsch2intstShift = 18
	RegisterIntstFieldDutychngendlsch2intstMask  = 0x40000
)

// GetDutychngendlsch2intst The interrupt status bit for low speed channel 2 duty change done event.
func (r *RegisterIntstType) GetDutychngendlsch2intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldDutychngendlsch2intstMask) != 0
}

const (
	RegisterIntstFieldDutychngendlsch3intstShift = 19
	RegisterIntstFieldDutychngendlsch3intstMask  = 0x80000
)

// GetDutychngendlsch3intst The interrupt status bit for low speed channel 3 duty change done event.
func (r *RegisterIntstType) GetDutychngendlsch3intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldDutychngendlsch3intstMask) != 0
}

const (
	RegisterIntstFieldDutychngendlsch4intstShift = 20
	RegisterIntstFieldDutychngendlsch4intstMask  = 0x100000
)

// GetDutychngendlsch4intst The interrupt status bit for low speed channel 4 duty change done event.
func (r *RegisterIntstType) GetDutychngendlsch4intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldDutychngendlsch4intstMask) != 0
}

const (
	RegisterIntstFieldDutychngendlsch5intstShift = 21
	RegisterIntstFieldDutychngendlsch5intstMask  = 0x200000
)

// GetDutychngendlsch5intst The interrupt status bit for low speed channel 5 duty change done event.
func (r *RegisterIntstType) GetDutychngendlsch5intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldDutychngendlsch5intstMask) != 0
}

const (
	RegisterIntstFieldDutychngendlsch6intstShift = 22
	RegisterIntstFieldDutychngendlsch6intstMask  = 0x400000
)

// GetDutychngendlsch6intst The interrupt status bit for low speed channel 6 duty change done event.
func (r *RegisterIntstType) GetDutychngendlsch6intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldDutychngendlsch6intstMask) != 0
}

const (
	RegisterIntstFieldDutychngendlsch7intstShift = 23
	RegisterIntstFieldDutychngendlsch7intstMask  = 0x800000
)

// GetDutychngendlsch7intst The interrupt status bit for low speed channel 7 duty change done event
func (r *RegisterIntstType) GetDutychngendlsch7intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldDutychngendlsch7intstMask) != 0
}

type RegisterIntenaType uint32

func (r *RegisterIntenaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntenaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntenaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntenaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntenaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntenaFieldHstimer0ovfintenaShift = 0
	RegisterIntenaFieldHstimer0ovfintenaMask  = 0x1
)

// GetHstimer0ovfintena The interrupt enable bit for high speed channel0 counter overflow interrupt.
func (r *RegisterIntenaType) GetHstimer0ovfintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldHstimer0ovfintenaMask) != 0
}

// SetHstimer0ovfintena The interrupt enable bit for high speed channel0 counter overflow interrupt.
func (r *RegisterIntenaType) SetHstimer0ovfintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldHstimer0ovfintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldHstimer0ovfintenaMask)
	}
}

const (
	RegisterIntenaFieldHstimer1ovfintenaShift = 1
	RegisterIntenaFieldHstimer1ovfintenaMask  = 0x2
)

// GetHstimer1ovfintena The interrupt enable bit for high speed channel1 counter overflow interrupt.
func (r *RegisterIntenaType) GetHstimer1ovfintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldHstimer1ovfintenaMask) != 0
}

// SetHstimer1ovfintena The interrupt enable bit for high speed channel1 counter overflow interrupt.
func (r *RegisterIntenaType) SetHstimer1ovfintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldHstimer1ovfintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldHstimer1ovfintenaMask)
	}
}

const (
	RegisterIntenaFieldHstimer2ovfintenaShift = 2
	RegisterIntenaFieldHstimer2ovfintenaMask  = 0x4
)

// GetHstimer2ovfintena The interrupt enable bit for high speed channel2 counter overflow interrupt.
func (r *RegisterIntenaType) GetHstimer2ovfintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldHstimer2ovfintenaMask) != 0
}

// SetHstimer2ovfintena The interrupt enable bit for high speed channel2 counter overflow interrupt.
func (r *RegisterIntenaType) SetHstimer2ovfintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldHstimer2ovfintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldHstimer2ovfintenaMask)
	}
}

const (
	RegisterIntenaFieldHstimer3ovfintenaShift = 3
	RegisterIntenaFieldHstimer3ovfintenaMask  = 0x8
)

// GetHstimer3ovfintena The interrupt enable bit for high speed channel3 counter overflow interrupt.
func (r *RegisterIntenaType) GetHstimer3ovfintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldHstimer3ovfintenaMask) != 0
}

// SetHstimer3ovfintena The interrupt enable bit for high speed channel3 counter overflow interrupt.
func (r *RegisterIntenaType) SetHstimer3ovfintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldHstimer3ovfintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldHstimer3ovfintenaMask)
	}
}

const (
	RegisterIntenaFieldLstimer0ovfintenaShift = 4
	RegisterIntenaFieldLstimer0ovfintenaMask  = 0x10
)

// GetLstimer0ovfintena The interrupt enable bit for low speed channel0 counter overflow interrupt.
func (r *RegisterIntenaType) GetLstimer0ovfintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldLstimer0ovfintenaMask) != 0
}

// SetLstimer0ovfintena The interrupt enable bit for low speed channel0 counter overflow interrupt.
func (r *RegisterIntenaType) SetLstimer0ovfintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldLstimer0ovfintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldLstimer0ovfintenaMask)
	}
}

const (
	RegisterIntenaFieldLstimer1ovfintenaShift = 5
	RegisterIntenaFieldLstimer1ovfintenaMask  = 0x20
)

// GetLstimer1ovfintena The interrupt enable bit for low speed channel1 counter overflow interrupt.
func (r *RegisterIntenaType) GetLstimer1ovfintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldLstimer1ovfintenaMask) != 0
}

// SetLstimer1ovfintena The interrupt enable bit for low speed channel1 counter overflow interrupt.
func (r *RegisterIntenaType) SetLstimer1ovfintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldLstimer1ovfintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldLstimer1ovfintenaMask)
	}
}

const (
	RegisterIntenaFieldLstimer2ovfintenaShift = 6
	RegisterIntenaFieldLstimer2ovfintenaMask  = 0x40
)

// GetLstimer2ovfintena The interrupt enable bit for low speed channel2 counter overflow interrupt.
func (r *RegisterIntenaType) GetLstimer2ovfintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldLstimer2ovfintenaMask) != 0
}

// SetLstimer2ovfintena The interrupt enable bit for low speed channel2 counter overflow interrupt.
func (r *RegisterIntenaType) SetLstimer2ovfintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldLstimer2ovfintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldLstimer2ovfintenaMask)
	}
}

const (
	RegisterIntenaFieldLstimer3ovfintenaShift = 7
	RegisterIntenaFieldLstimer3ovfintenaMask  = 0x80
)

// GetLstimer3ovfintena The interrupt enable bit for low speed channel3 counter overflow interrupt.
func (r *RegisterIntenaType) GetLstimer3ovfintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldLstimer3ovfintenaMask) != 0
}

// SetLstimer3ovfintena The interrupt enable bit for low speed channel3 counter overflow interrupt.
func (r *RegisterIntenaType) SetLstimer3ovfintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldLstimer3ovfintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldLstimer3ovfintenaMask)
	}
}

const (
	RegisterIntenaFieldDutychngendhsch0intenaShift = 8
	RegisterIntenaFieldDutychngendhsch0intenaMask  = 0x100
)

// GetDutychngendhsch0intena The interrupt enable bit for high speed channel 0 duty change done interrupt.
func (r *RegisterIntenaType) GetDutychngendhsch0intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldDutychngendhsch0intenaMask) != 0
}

// SetDutychngendhsch0intena The interrupt enable bit for high speed channel 0 duty change done interrupt.
func (r *RegisterIntenaType) SetDutychngendhsch0intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldDutychngendhsch0intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldDutychngendhsch0intenaMask)
	}
}

const (
	RegisterIntenaFieldDutychngendhsch1intenaShift = 9
	RegisterIntenaFieldDutychngendhsch1intenaMask  = 0x200
)

// GetDutychngendhsch1intena The interrupt enable bit for high speed channel 1 duty change done interrupt.
func (r *RegisterIntenaType) GetDutychngendhsch1intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldDutychngendhsch1intenaMask) != 0
}

// SetDutychngendhsch1intena The interrupt enable bit for high speed channel 1 duty change done interrupt.
func (r *RegisterIntenaType) SetDutychngendhsch1intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldDutychngendhsch1intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldDutychngendhsch1intenaMask)
	}
}

const (
	RegisterIntenaFieldDutychngendhsch2intenaShift = 10
	RegisterIntenaFieldDutychngendhsch2intenaMask  = 0x400
)

// GetDutychngendhsch2intena The interrupt enable bit for high speed channel 2 duty change done interrupt.
func (r *RegisterIntenaType) GetDutychngendhsch2intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldDutychngendhsch2intenaMask) != 0
}

// SetDutychngendhsch2intena The interrupt enable bit for high speed channel 2 duty change done interrupt.
func (r *RegisterIntenaType) SetDutychngendhsch2intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldDutychngendhsch2intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldDutychngendhsch2intenaMask)
	}
}

const (
	RegisterIntenaFieldDutychngendhsch3intenaShift = 11
	RegisterIntenaFieldDutychngendhsch3intenaMask  = 0x800
)

// GetDutychngendhsch3intena The interrupt enable bit for high speed channel 3 duty change done interrupt.
func (r *RegisterIntenaType) GetDutychngendhsch3intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldDutychngendhsch3intenaMask) != 0
}

// SetDutychngendhsch3intena The interrupt enable bit for high speed channel 3 duty change done interrupt.
func (r *RegisterIntenaType) SetDutychngendhsch3intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldDutychngendhsch3intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldDutychngendhsch3intenaMask)
	}
}

const (
	RegisterIntenaFieldDutychngendhsch4intenaShift = 12
	RegisterIntenaFieldDutychngendhsch4intenaMask  = 0x1000
)

// GetDutychngendhsch4intena The interrupt enable bit for high speed channel 4 duty change done interrupt.
func (r *RegisterIntenaType) GetDutychngendhsch4intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldDutychngendhsch4intenaMask) != 0
}

// SetDutychngendhsch4intena The interrupt enable bit for high speed channel 4 duty change done interrupt.
func (r *RegisterIntenaType) SetDutychngendhsch4intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldDutychngendhsch4intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldDutychngendhsch4intenaMask)
	}
}

const (
	RegisterIntenaFieldDutychngendhsch5intenaShift = 13
	RegisterIntenaFieldDutychngendhsch5intenaMask  = 0x2000
)

// GetDutychngendhsch5intena The interrupt enable bit for high speed channel 5 duty change done interrupt.
func (r *RegisterIntenaType) GetDutychngendhsch5intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldDutychngendhsch5intenaMask) != 0
}

// SetDutychngendhsch5intena The interrupt enable bit for high speed channel 5 duty change done interrupt.
func (r *RegisterIntenaType) SetDutychngendhsch5intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldDutychngendhsch5intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldDutychngendhsch5intenaMask)
	}
}

const (
	RegisterIntenaFieldDutychngendhsch6intenaShift = 14
	RegisterIntenaFieldDutychngendhsch6intenaMask  = 0x4000
)

// GetDutychngendhsch6intena The interrupt enable bit for high speed channel 6 duty change done interrupt.
func (r *RegisterIntenaType) GetDutychngendhsch6intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldDutychngendhsch6intenaMask) != 0
}

// SetDutychngendhsch6intena The interrupt enable bit for high speed channel 6 duty change done interrupt.
func (r *RegisterIntenaType) SetDutychngendhsch6intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldDutychngendhsch6intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldDutychngendhsch6intenaMask)
	}
}

const (
	RegisterIntenaFieldDutychngendhsch7intenaShift = 15
	RegisterIntenaFieldDutychngendhsch7intenaMask  = 0x8000
)

// GetDutychngendhsch7intena The interrupt enable bit for high speed channel 7 duty change done interrupt.
func (r *RegisterIntenaType) GetDutychngendhsch7intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldDutychngendhsch7intenaMask) != 0
}

// SetDutychngendhsch7intena The interrupt enable bit for high speed channel 7 duty change done interrupt.
func (r *RegisterIntenaType) SetDutychngendhsch7intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldDutychngendhsch7intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldDutychngendhsch7intenaMask)
	}
}

const (
	RegisterIntenaFieldDutychngendlsch0intenaShift = 16
	RegisterIntenaFieldDutychngendlsch0intenaMask  = 0x10000
)

// GetDutychngendlsch0intena The interrupt enable bit for low speed channel 0 duty change done interrupt.
func (r *RegisterIntenaType) GetDutychngendlsch0intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldDutychngendlsch0intenaMask) != 0
}

// SetDutychngendlsch0intena The interrupt enable bit for low speed channel 0 duty change done interrupt.
func (r *RegisterIntenaType) SetDutychngendlsch0intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldDutychngendlsch0intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldDutychngendlsch0intenaMask)
	}
}

const (
	RegisterIntenaFieldDutychngendlsch1intenaShift = 17
	RegisterIntenaFieldDutychngendlsch1intenaMask  = 0x20000
)

// GetDutychngendlsch1intena The interrupt enable bit for low speed channel 1 duty change done interrupt.
func (r *RegisterIntenaType) GetDutychngendlsch1intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldDutychngendlsch1intenaMask) != 0
}

// SetDutychngendlsch1intena The interrupt enable bit for low speed channel 1 duty change done interrupt.
func (r *RegisterIntenaType) SetDutychngendlsch1intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldDutychngendlsch1intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldDutychngendlsch1intenaMask)
	}
}

const (
	RegisterIntenaFieldDutychngendlsch2intenaShift = 18
	RegisterIntenaFieldDutychngendlsch2intenaMask  = 0x40000
)

// GetDutychngendlsch2intena The interrupt enable bit for low speed channel 2 duty change done interrupt.
func (r *RegisterIntenaType) GetDutychngendlsch2intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldDutychngendlsch2intenaMask) != 0
}

// SetDutychngendlsch2intena The interrupt enable bit for low speed channel 2 duty change done interrupt.
func (r *RegisterIntenaType) SetDutychngendlsch2intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldDutychngendlsch2intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldDutychngendlsch2intenaMask)
	}
}

const (
	RegisterIntenaFieldDutychngendlsch3intenaShift = 19
	RegisterIntenaFieldDutychngendlsch3intenaMask  = 0x80000
)

// GetDutychngendlsch3intena The interrupt enable bit for low speed channel 3 duty change done interrupt.
func (r *RegisterIntenaType) GetDutychngendlsch3intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldDutychngendlsch3intenaMask) != 0
}

// SetDutychngendlsch3intena The interrupt enable bit for low speed channel 3 duty change done interrupt.
func (r *RegisterIntenaType) SetDutychngendlsch3intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldDutychngendlsch3intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldDutychngendlsch3intenaMask)
	}
}

const (
	RegisterIntenaFieldDutychngendlsch4intenaShift = 20
	RegisterIntenaFieldDutychngendlsch4intenaMask  = 0x100000
)

// GetDutychngendlsch4intena The interrupt enable bit for low speed channel 4 duty change done interrupt.
func (r *RegisterIntenaType) GetDutychngendlsch4intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldDutychngendlsch4intenaMask) != 0
}

// SetDutychngendlsch4intena The interrupt enable bit for low speed channel 4 duty change done interrupt.
func (r *RegisterIntenaType) SetDutychngendlsch4intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldDutychngendlsch4intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldDutychngendlsch4intenaMask)
	}
}

const (
	RegisterIntenaFieldDutychngendlsch5intenaShift = 21
	RegisterIntenaFieldDutychngendlsch5intenaMask  = 0x200000
)

// GetDutychngendlsch5intena The interrupt enable bit for low speed channel 5 duty change done interrupt.
func (r *RegisterIntenaType) GetDutychngendlsch5intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldDutychngendlsch5intenaMask) != 0
}

// SetDutychngendlsch5intena The interrupt enable bit for low speed channel 5 duty change done interrupt.
func (r *RegisterIntenaType) SetDutychngendlsch5intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldDutychngendlsch5intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldDutychngendlsch5intenaMask)
	}
}

const (
	RegisterIntenaFieldDutychngendlsch6intenaShift = 22
	RegisterIntenaFieldDutychngendlsch6intenaMask  = 0x400000
)

// GetDutychngendlsch6intena The interrupt enable bit for low speed channel 6 duty change done interrupt.
func (r *RegisterIntenaType) GetDutychngendlsch6intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldDutychngendlsch6intenaMask) != 0
}

// SetDutychngendlsch6intena The interrupt enable bit for low speed channel 6 duty change done interrupt.
func (r *RegisterIntenaType) SetDutychngendlsch6intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldDutychngendlsch6intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldDutychngendlsch6intenaMask)
	}
}

const (
	RegisterIntenaFieldDutychngendlsch7intenaShift = 23
	RegisterIntenaFieldDutychngendlsch7intenaMask  = 0x800000
)

// GetDutychngendlsch7intena The interrupt enable bit for low speed channel 7 duty change done interrupt.
func (r *RegisterIntenaType) GetDutychngendlsch7intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldDutychngendlsch7intenaMask) != 0
}

// SetDutychngendlsch7intena The interrupt enable bit for low speed channel 7 duty change done interrupt.
func (r *RegisterIntenaType) SetDutychngendlsch7intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldDutychngendlsch7intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldDutychngendlsch7intenaMask)
	}
}

type RegisterIntclrType uint32

func (r *RegisterIntclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntclrFieldHstimer0ovfintclrShift = 0
	RegisterIntclrFieldHstimer0ovfintclrMask  = 0x1
)

// SetHstimer0ovfintclr Set this bit to clear high speed channel0 counter overflow interrupt.
func (r *RegisterIntclrType) SetHstimer0ovfintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldHstimer0ovfintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldHstimer0ovfintclrMask)
	}
}

const (
	RegisterIntclrFieldHstimer1ovfintclrShift = 1
	RegisterIntclrFieldHstimer1ovfintclrMask  = 0x2
)

// SetHstimer1ovfintclr Set this bit to clear high speed channel1 counter overflow interrupt.
func (r *RegisterIntclrType) SetHstimer1ovfintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldHstimer1ovfintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldHstimer1ovfintclrMask)
	}
}

const (
	RegisterIntclrFieldHstimer2ovfintclrShift = 2
	RegisterIntclrFieldHstimer2ovfintclrMask  = 0x4
)

// SetHstimer2ovfintclr Set this bit to clear high speed channel2 counter overflow interrupt.
func (r *RegisterIntclrType) SetHstimer2ovfintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldHstimer2ovfintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldHstimer2ovfintclrMask)
	}
}

const (
	RegisterIntclrFieldHstimer3ovfintclrShift = 3
	RegisterIntclrFieldHstimer3ovfintclrMask  = 0x8
)

// SetHstimer3ovfintclr Set this bit to clear high speed channel3 counter overflow interrupt.
func (r *RegisterIntclrType) SetHstimer3ovfintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldHstimer3ovfintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldHstimer3ovfintclrMask)
	}
}

const (
	RegisterIntclrFieldLstimer0ovfintclrShift = 4
	RegisterIntclrFieldLstimer0ovfintclrMask  = 0x10
)

// SetLstimer0ovfintclr Set this bit to clear low speed channel0 counter overflow interrupt.
func (r *RegisterIntclrType) SetLstimer0ovfintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldLstimer0ovfintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldLstimer0ovfintclrMask)
	}
}

const (
	RegisterIntclrFieldLstimer1ovfintclrShift = 5
	RegisterIntclrFieldLstimer1ovfintclrMask  = 0x20
)

// SetLstimer1ovfintclr Set this bit to clear low speed channel1 counter overflow interrupt.
func (r *RegisterIntclrType) SetLstimer1ovfintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldLstimer1ovfintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldLstimer1ovfintclrMask)
	}
}

const (
	RegisterIntclrFieldLstimer2ovfintclrShift = 6
	RegisterIntclrFieldLstimer2ovfintclrMask  = 0x40
)

// SetLstimer2ovfintclr Set this bit to clear low speed channel2 counter overflow interrupt.
func (r *RegisterIntclrType) SetLstimer2ovfintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldLstimer2ovfintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldLstimer2ovfintclrMask)
	}
}

const (
	RegisterIntclrFieldLstimer3ovfintclrShift = 7
	RegisterIntclrFieldLstimer3ovfintclrMask  = 0x80
)

// SetLstimer3ovfintclr Set this bit to clear low speed channel3 counter overflow interrupt.
func (r *RegisterIntclrType) SetLstimer3ovfintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldLstimer3ovfintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldLstimer3ovfintclrMask)
	}
}

const (
	RegisterIntclrFieldDutychngendhsch0intclrShift = 8
	RegisterIntclrFieldDutychngendhsch0intclrMask  = 0x100
)

// SetDutychngendhsch0intclr Set this bit to clear high speed channel 0 duty change done interrupt.
func (r *RegisterIntclrType) SetDutychngendhsch0intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldDutychngendhsch0intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldDutychngendhsch0intclrMask)
	}
}

const (
	RegisterIntclrFieldDutychngendhsch1intclrShift = 9
	RegisterIntclrFieldDutychngendhsch1intclrMask  = 0x200
)

// SetDutychngendhsch1intclr Set this bit to clear high speed channel 1 duty change done interrupt.
func (r *RegisterIntclrType) SetDutychngendhsch1intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldDutychngendhsch1intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldDutychngendhsch1intclrMask)
	}
}

const (
	RegisterIntclrFieldDutychngendhsch2intclrShift = 10
	RegisterIntclrFieldDutychngendhsch2intclrMask  = 0x400
)

// SetDutychngendhsch2intclr Set this bit to clear high speed channel 2 duty change done interrupt.
func (r *RegisterIntclrType) SetDutychngendhsch2intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldDutychngendhsch2intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldDutychngendhsch2intclrMask)
	}
}

const (
	RegisterIntclrFieldDutychngendhsch3intclrShift = 11
	RegisterIntclrFieldDutychngendhsch3intclrMask  = 0x800
)

// SetDutychngendhsch3intclr Set this bit to clear high speed channel 3 duty change done interrupt.
func (r *RegisterIntclrType) SetDutychngendhsch3intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldDutychngendhsch3intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldDutychngendhsch3intclrMask)
	}
}

const (
	RegisterIntclrFieldDutychngendhsch4intclrShift = 12
	RegisterIntclrFieldDutychngendhsch4intclrMask  = 0x1000
)

// SetDutychngendhsch4intclr Set this bit to clear high speed channel 4 duty change done interrupt.
func (r *RegisterIntclrType) SetDutychngendhsch4intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldDutychngendhsch4intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldDutychngendhsch4intclrMask)
	}
}

const (
	RegisterIntclrFieldDutychngendhsch5intclrShift = 13
	RegisterIntclrFieldDutychngendhsch5intclrMask  = 0x2000
)

// SetDutychngendhsch5intclr Set this bit to clear high speed channel 5 duty change done interrupt.
func (r *RegisterIntclrType) SetDutychngendhsch5intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldDutychngendhsch5intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldDutychngendhsch5intclrMask)
	}
}

const (
	RegisterIntclrFieldDutychngendhsch6intclrShift = 14
	RegisterIntclrFieldDutychngendhsch6intclrMask  = 0x4000
)

// SetDutychngendhsch6intclr Set this bit to clear high speed channel 6 duty change done interrupt.
func (r *RegisterIntclrType) SetDutychngendhsch6intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldDutychngendhsch6intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldDutychngendhsch6intclrMask)
	}
}

const (
	RegisterIntclrFieldDutychngendhsch7intclrShift = 15
	RegisterIntclrFieldDutychngendhsch7intclrMask  = 0x8000
)

// SetDutychngendhsch7intclr Set this bit to clear high speed channel 7 duty change done interrupt.
func (r *RegisterIntclrType) SetDutychngendhsch7intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldDutychngendhsch7intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldDutychngendhsch7intclrMask)
	}
}

const (
	RegisterIntclrFieldDutychngendlsch0intclrShift = 16
	RegisterIntclrFieldDutychngendlsch0intclrMask  = 0x10000
)

// SetDutychngendlsch0intclr Set this bit to clear low speed channel 0 duty change done interrupt.
func (r *RegisterIntclrType) SetDutychngendlsch0intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldDutychngendlsch0intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldDutychngendlsch0intclrMask)
	}
}

const (
	RegisterIntclrFieldDutychngendlsch1intclrShift = 17
	RegisterIntclrFieldDutychngendlsch1intclrMask  = 0x20000
)

// SetDutychngendlsch1intclr Set this bit to clear low speed channel 1 duty change done interrupt.
func (r *RegisterIntclrType) SetDutychngendlsch1intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldDutychngendlsch1intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldDutychngendlsch1intclrMask)
	}
}

const (
	RegisterIntclrFieldDutychngendlsch2intclrShift = 18
	RegisterIntclrFieldDutychngendlsch2intclrMask  = 0x40000
)

// SetDutychngendlsch2intclr Set this bit to clear low speed channel 2 duty change done interrupt.
func (r *RegisterIntclrType) SetDutychngendlsch2intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldDutychngendlsch2intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldDutychngendlsch2intclrMask)
	}
}

const (
	RegisterIntclrFieldDutychngendlsch3intclrShift = 19
	RegisterIntclrFieldDutychngendlsch3intclrMask  = 0x80000
)

// SetDutychngendlsch3intclr Set this bit to clear low speed channel 3 duty change done interrupt.
func (r *RegisterIntclrType) SetDutychngendlsch3intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldDutychngendlsch3intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldDutychngendlsch3intclrMask)
	}
}

const (
	RegisterIntclrFieldDutychngendlsch4intclrShift = 20
	RegisterIntclrFieldDutychngendlsch4intclrMask  = 0x100000
)

// SetDutychngendlsch4intclr Set this bit to clear low speed channel 4 duty change done interrupt.
func (r *RegisterIntclrType) SetDutychngendlsch4intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldDutychngendlsch4intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldDutychngendlsch4intclrMask)
	}
}

const (
	RegisterIntclrFieldDutychngendlsch5intclrShift = 21
	RegisterIntclrFieldDutychngendlsch5intclrMask  = 0x200000
)

// SetDutychngendlsch5intclr Set this bit to clear low speed channel 5 duty change done interrupt.
func (r *RegisterIntclrType) SetDutychngendlsch5intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldDutychngendlsch5intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldDutychngendlsch5intclrMask)
	}
}

const (
	RegisterIntclrFieldDutychngendlsch6intclrShift = 22
	RegisterIntclrFieldDutychngendlsch6intclrMask  = 0x400000
)

// SetDutychngendlsch6intclr Set this bit to clear low speed channel 6 duty change done interrupt.
func (r *RegisterIntclrType) SetDutychngendlsch6intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldDutychngendlsch6intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldDutychngendlsch6intclrMask)
	}
}

const (
	RegisterIntclrFieldDutychngendlsch7intclrShift = 23
	RegisterIntclrFieldDutychngendlsch7intclrMask  = 0x800000
)

// SetDutychngendlsch7intclr Set this bit to clear low speed channel 7 duty change done interrupt.
func (r *RegisterIntclrType) SetDutychngendlsch7intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldDutychngendlsch7intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldDutychngendlsch7intclrMask)
	}
}

type RegisterConfType uint32

func (r *RegisterConfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterConfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterConfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterConfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterConfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterConfFieldApbclkselShift = 0
	RegisterConfFieldApbclkselMask  = 0x1
)

// GetApbclksel This bit is used to set the frequency of slow_clk. 1'b1:80mhz 1'b0:8mhz
func (r *RegisterConfType) GetApbclksel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldApbclkselMask) != 0
}

// SetApbclksel This bit is used to set the frequency of slow_clk. 1'b1:80mhz 1'b0:8mhz
func (r *RegisterConfType) SetApbclksel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldApbclkselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldApbclkselMask)
	}
}

type RegisterDateType uint32

func (r *RegisterDateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDateFieldDateShift = 0
	RegisterDateFieldDateMask  = 0xffffffff
)

// GetDate This register represents the version .
func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}

// SetDate This register represents the version .
func (r *RegisterDateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldDateMask)|(uint32(value)<<RegisterDateFieldDateShift))
}
