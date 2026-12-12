//go:build xtensa && lx7 && atomics && (esp32s3 || esp32s3qemu)

package mcpwm0

import (
	"unsafe"
	"volatile"
)

var (
	Mcpwm0 = (*_mcpwm0)(unsafe.Pointer(uintptr(0x6001e000)))
	Mcpwm1 = (*_mcpwm0)(unsafe.Pointer(uintptr(0x6002c000)))
)

type _mcpwm0 struct {
	Clkcfg           RegisterClkcfgType
	Timer0cfg0       RegisterTimer0cfg0Type
	Timer0cfg1       RegisterTimer0cfg1Type
	Timer0sync       RegisterTimer0syncType
	Timer0status     RegisterTimer0statusType
	Timer1cfg0       RegisterTimer1cfg0Type
	Timer1cfg1       RegisterTimer1cfg1Type
	Timer1sync       RegisterTimer1syncType
	Timer1status     RegisterTimer1statusType
	Timer2cfg0       RegisterTimer2cfg0Type
	Timer2cfg1       RegisterTimer2cfg1Type
	Timer2sync       RegisterTimer2syncType
	Timer2status     RegisterTimer2statusType
	Timersyncicfg    RegisterTimersyncicfgType
	Operatortimersel RegisterOperatortimerselType
	Cmpr0cfg         RegisterCmpr0cfgType
	Cmpr0value0      RegisterCmpr0value0Type
	Cmpr0value1      RegisterCmpr0value1Type
	Gen0cfg0         RegisterGen0cfg0Type
	Gen0force        RegisterGen0forceType
	Gen0a            RegisterGen0aType
	Gen0b            RegisterGen0bType
	Db0cfg           RegisterDb0cfgType
	Db0fedcfg        RegisterDb0fedcfgType
	Db0redcfg        RegisterDb0redcfgType
	Chopper0cfg      RegisterChopper0cfgType
	Tz0cfg0          RegisterTz0cfg0Type
	Tz0cfg1          RegisterTz0cfg1Type
	Tz0status        RegisterTz0statusType
	Cmpr1cfg         RegisterCmpr1cfgType
	Cmpr1value0      RegisterCmpr1value0Type
	Cmpr1value1      RegisterCmpr1value1Type
	Gen1cfg0         RegisterGen1cfg0Type
	Gen1force        RegisterGen1forceType
	Gen1a            RegisterGen1aType
	Gen1b            RegisterGen1bType
	Db1cfg           RegisterDb1cfgType
	Db1fedcfg        RegisterDb1fedcfgType
	Db1redcfg        RegisterDb1redcfgType
	Chopper1cfg      RegisterChopper1cfgType
	Tz1cfg0          RegisterTz1cfg0Type
	Tz1cfg1          RegisterTz1cfg1Type
	Tz1status        RegisterTz1statusType
	Cmpr2cfg         RegisterCmpr2cfgType
	Cmpr2value0      RegisterCmpr2value0Type
	Cmpr2value1      RegisterCmpr2value1Type
	Gen2cfg0         RegisterGen2cfg0Type
	Gen2force        RegisterGen2forceType
	Gen2a            RegisterGen2aType
	Gen2b            RegisterGen2bType
	Db2cfg           RegisterDb2cfgType
	Db2fedcfg        RegisterDb2fedcfgType
	Db2redcfg        RegisterDb2redcfgType
	Chopper2cfg      RegisterChopper2cfgType
	Tz2cfg0          RegisterTz2cfg0Type
	Tz2cfg1          RegisterTz2cfg1Type
	Tz2status        RegisterTz2statusType
	Faultdetect      RegisterFaultdetectType
	Captimercfg      RegisterCaptimercfgType
	Captimerphase    RegisterCaptimerphaseType
	Capch0cfg        RegisterCapch0cfgType
	Capch1cfg        RegisterCapch1cfgType
	Capch2cfg        RegisterCapch2cfgType
	Capch0           RegisterCapch0Type
	Capch1           RegisterCapch1Type
	Capch2           RegisterCapch2Type
	Capstatus        RegisterCapstatusType
	Updatecfg        RegisterUpdatecfgType
	Intena           RegisterIntenaType
	Intraw           RegisterIntrawType
	Intst            RegisterIntstType
	Intclr           RegisterIntclrType
	Clk              RegisterClkType
	Version          RegisterVersionType
}

// RegisterClkcfgType PWM clock prescaler register.
type RegisterClkcfgType uint32

func (r *RegisterClkcfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClkcfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClkcfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClkcfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClkcfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClkcfgFieldClkprescaleShift = 0
	RegisterClkcfgFieldClkprescaleMask  = 0xff
)

// GetClkprescale Period of PWM_clk = 6.25ns * (PWM_CLK_PRESCALE + 1)
func (r *RegisterClkcfgType) GetClkprescale() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkcfgFieldClkprescaleMask) >> RegisterClkcfgFieldClkprescaleShift)
}

// SetClkprescale Period of PWM_clk = 6.25ns * (PWM_CLK_PRESCALE + 1)
func (r *RegisterClkcfgType) SetClkprescale(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkcfgFieldClkprescaleMask)|(uint32(value)<<RegisterClkcfgFieldClkprescaleShift))
}

// RegisterTimer0cfg0Type PWM timer0 period and update method configuration register.
type RegisterTimer0cfg0Type uint32

func (r *RegisterTimer0cfg0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimer0cfg0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimer0cfg0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimer0cfg0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimer0cfg0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimer0cfg0FieldTimer0prescaleShift = 0
	RegisterTimer0cfg0FieldTimer0prescaleMask  = 0xff
)

// GetTimer0prescale period of PT0_clk = Period of PWM_clk * (PWM_TIMER0_PRESCALE + 1)
func (r *RegisterTimer0cfg0Type) GetTimer0prescale() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer0cfg0FieldTimer0prescaleMask) >> RegisterTimer0cfg0FieldTimer0prescaleShift)
}

// SetTimer0prescale period of PT0_clk = Period of PWM_clk * (PWM_TIMER0_PRESCALE + 1)
func (r *RegisterTimer0cfg0Type) SetTimer0prescale(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer0cfg0FieldTimer0prescaleMask)|(uint32(value)<<RegisterTimer0cfg0FieldTimer0prescaleShift))
}

const (
	RegisterTimer0cfg0FieldTimer0periodShift = 8
	RegisterTimer0cfg0FieldTimer0periodMask  = 0xffff00
)

// GetTimer0period period shadow register of PWM timer0
func (r *RegisterTimer0cfg0Type) GetTimer0period() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimer0cfg0FieldTimer0periodMask) >> RegisterTimer0cfg0FieldTimer0periodShift)
}

// SetTimer0period period shadow register of PWM timer0
func (r *RegisterTimer0cfg0Type) SetTimer0period(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer0cfg0FieldTimer0periodMask)|(uint32(value)<<RegisterTimer0cfg0FieldTimer0periodShift))
}

const (
	RegisterTimer0cfg0FieldTimer0periodupmethodShift = 24
	RegisterTimer0cfg0FieldTimer0periodupmethodMask  = 0x3000000
)

// GetTimer0periodupmethod Update method for active register of PWM timer0 period, 0: immediate, 1: TEZ, 2: sync, 3: TEZ | sync. TEZ here and below means timer equal zero event
func (r *RegisterTimer0cfg0Type) GetTimer0periodupmethod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer0cfg0FieldTimer0periodupmethodMask) >> RegisterTimer0cfg0FieldTimer0periodupmethodShift)
}

// SetTimer0periodupmethod Update method for active register of PWM timer0 period, 0: immediate, 1: TEZ, 2: sync, 3: TEZ | sync. TEZ here and below means timer equal zero event
func (r *RegisterTimer0cfg0Type) SetTimer0periodupmethod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer0cfg0FieldTimer0periodupmethodMask)|(uint32(value)<<RegisterTimer0cfg0FieldTimer0periodupmethodShift))
}

// RegisterTimer0cfg1Type PWM timer0 working mode and start/stop control configuration register.
type RegisterTimer0cfg1Type uint32

func (r *RegisterTimer0cfg1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimer0cfg1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterTimer0cfg1Type) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x18)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterTimer0cfg1Type) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x18)&^mask)
}

func (r *RegisterTimer0cfg1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimer0cfg1FieldTimer0startShift = 0
	RegisterTimer0cfg1FieldTimer0startMask  = 0x7
)

// GetTimer0start PWM timer0 start and stop control. 0: if PWM timer0 starts, then stops at TEZ, 1: if timer0 starts, then stops at TEP, 2: PWM timer0 starts and runs on, 3: timer0 starts and stops at the next TEZ, 4: timer0 starts and stops at the next TEP. TEP here and below means the event that happens when the timer equals to period
func (r *RegisterTimer0cfg1Type) GetTimer0start() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer0cfg1FieldTimer0startMask) >> RegisterTimer0cfg1FieldTimer0startShift)
}

// SetTimer0start PWM timer0 start and stop control. 0: if PWM timer0 starts, then stops at TEZ, 1: if timer0 starts, then stops at TEP, 2: PWM timer0 starts and runs on, 3: timer0 starts and stops at the next TEZ, 4: timer0 starts and stops at the next TEP. TEP here and below means the event that happens when the timer equals to period
//
// SetTimer0start sets the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterTimer0cfg1Type) SetTimer0start(bits uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x18)|((uint32(bits)<<RegisterTimer0cfg1FieldTimer0startShift)&RegisterTimer0cfg1FieldTimer0startMask))
}

const (
	RegisterTimer0cfg1FieldTimer0modShift = 3
	RegisterTimer0cfg1FieldTimer0modMask  = 0x18
)

// GetTimer0mod PWM timer0 working mode, 0: freeze, 1: increase mode, 2: decrease mode, 3: up-down mode
func (r *RegisterTimer0cfg1Type) GetTimer0mod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer0cfg1FieldTimer0modMask) >> RegisterTimer0cfg1FieldTimer0modShift)
}

// SetTimer0mod PWM timer0 working mode, 0: freeze, 1: increase mode, 2: decrease mode, 3: up-down mode
func (r *RegisterTimer0cfg1Type) SetTimer0mod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (uint32(value) << RegisterTimer0cfg1FieldTimer0modShift))
}

// RegisterTimer0syncType PWM timer0 sync function configuration register.
type RegisterTimer0syncType uint32

func (r *RegisterTimer0syncType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimer0syncType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimer0syncType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimer0syncType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimer0syncType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimer0syncFieldTimer0syncienShift = 0
	RegisterTimer0syncFieldTimer0syncienMask  = 0x1
)

// GetTimer0syncien When set, timer reloading with phase on sync input event is enabled.
func (r *RegisterTimer0syncType) GetTimer0syncien() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimer0syncFieldTimer0syncienMask) != 0
}

// SetTimer0syncien When set, timer reloading with phase on sync input event is enabled.
func (r *RegisterTimer0syncType) SetTimer0syncien(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimer0syncFieldTimer0syncienMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimer0syncFieldTimer0syncienMask)
	}
}

const (
	RegisterTimer0syncFieldSwShift = 1
	RegisterTimer0syncFieldSwMask  = 0x2
)

// GetSw Toggling this bit will trigger a software sync.
func (r *RegisterTimer0syncType) GetSw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimer0syncFieldSwMask) != 0
}

// SetSw Toggling this bit will trigger a software sync.
func (r *RegisterTimer0syncType) SetSw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimer0syncFieldSwMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimer0syncFieldSwMask)
	}
}

const (
	RegisterTimer0syncFieldTimer0syncoselShift = 2
	RegisterTimer0syncFieldTimer0syncoselMask  = 0xc
)

// GetTimer0syncosel PWM timer0 sync_out selection, 0: synci, 1: TEZ, 2: TEP, otherwise:sync out is software sync
func (r *RegisterTimer0syncType) GetTimer0syncosel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer0syncFieldTimer0syncoselMask) >> RegisterTimer0syncFieldTimer0syncoselShift)
}

// SetTimer0syncosel PWM timer0 sync_out selection, 0: synci, 1: TEZ, 2: TEP, otherwise:sync out is software sync
func (r *RegisterTimer0syncType) SetTimer0syncosel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer0syncFieldTimer0syncoselMask)|(uint32(value)<<RegisterTimer0syncFieldTimer0syncoselShift))
}

const (
	RegisterTimer0syncFieldTimer0phaseShift = 4
	RegisterTimer0syncFieldTimer0phaseMask  = 0xffff0
)

// GetTimer0phase phase for timer reload on sync event
func (r *RegisterTimer0syncType) GetTimer0phase() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimer0syncFieldTimer0phaseMask) >> RegisterTimer0syncFieldTimer0phaseShift)
}

// SetTimer0phase phase for timer reload on sync event
func (r *RegisterTimer0syncType) SetTimer0phase(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer0syncFieldTimer0phaseMask)|(uint32(value)<<RegisterTimer0syncFieldTimer0phaseShift))
}

const (
	RegisterTimer0syncFieldTimer0phasedirectionShift = 20
	RegisterTimer0syncFieldTimer0phasedirectionMask  = 0x100000
)

// GetTimer0phasedirection Configure the PWM timer0's direction when timer0 mode is up-down mode. 0: increase; 1: decrease.
func (r *RegisterTimer0syncType) GetTimer0phasedirection() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimer0syncFieldTimer0phasedirectionMask) != 0
}

// SetTimer0phasedirection Configure the PWM timer0's direction when timer0 mode is up-down mode. 0: increase; 1: decrease.
func (r *RegisterTimer0syncType) SetTimer0phasedirection(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimer0syncFieldTimer0phasedirectionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimer0syncFieldTimer0phasedirectionMask)
	}
}

// RegisterTimer0statusType PWM timer0 status register.
type RegisterTimer0statusType uint32

func (r *RegisterTimer0statusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimer0statusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimer0statusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimer0statusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimer0statusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimer0statusFieldTimer0valueShift = 0
	RegisterTimer0statusFieldTimer0valueMask  = 0xffff
)

// GetTimer0value current PWM timer0 counter value
func (r *RegisterTimer0statusType) GetTimer0value() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimer0statusFieldTimer0valueMask) >> RegisterTimer0statusFieldTimer0valueShift)
}

const (
	RegisterTimer0statusFieldTimer0directionShift = 16
	RegisterTimer0statusFieldTimer0directionMask  = 0x10000
)

// GetTimer0direction current PWM timer0 counter direction, 0: increment 1: decrement
func (r *RegisterTimer0statusType) GetTimer0direction() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimer0statusFieldTimer0directionMask) != 0
}

// RegisterTimer1cfg0Type PWM timer1 period and update method configuration register.
type RegisterTimer1cfg0Type uint32

func (r *RegisterTimer1cfg0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimer1cfg0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimer1cfg0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimer1cfg0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimer1cfg0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimer1cfg0FieldTimer1prescaleShift = 0
	RegisterTimer1cfg0FieldTimer1prescaleMask  = 0xff
)

// GetTimer1prescale period of PT0_clk = Period of PWM_clk * (PWM_timer1_PRESCALE + 1)
func (r *RegisterTimer1cfg0Type) GetTimer1prescale() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer1cfg0FieldTimer1prescaleMask) >> RegisterTimer1cfg0FieldTimer1prescaleShift)
}

// SetTimer1prescale period of PT0_clk = Period of PWM_clk * (PWM_timer1_PRESCALE + 1)
func (r *RegisterTimer1cfg0Type) SetTimer1prescale(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer1cfg0FieldTimer1prescaleMask)|(uint32(value)<<RegisterTimer1cfg0FieldTimer1prescaleShift))
}

const (
	RegisterTimer1cfg0FieldTimer1periodShift = 8
	RegisterTimer1cfg0FieldTimer1periodMask  = 0xffff00
)

// GetTimer1period period shadow register of PWM timer1
func (r *RegisterTimer1cfg0Type) GetTimer1period() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimer1cfg0FieldTimer1periodMask) >> RegisterTimer1cfg0FieldTimer1periodShift)
}

// SetTimer1period period shadow register of PWM timer1
func (r *RegisterTimer1cfg0Type) SetTimer1period(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer1cfg0FieldTimer1periodMask)|(uint32(value)<<RegisterTimer1cfg0FieldTimer1periodShift))
}

const (
	RegisterTimer1cfg0FieldTimer1periodupmethodShift = 24
	RegisterTimer1cfg0FieldTimer1periodupmethodMask  = 0x3000000
)

// GetTimer1periodupmethod Update method for active register of PWM timer1 period, 0: immediate, 1: TEZ, 2: sync, 3: TEZ | sync. TEZ here and below means timer equal zero event
func (r *RegisterTimer1cfg0Type) GetTimer1periodupmethod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer1cfg0FieldTimer1periodupmethodMask) >> RegisterTimer1cfg0FieldTimer1periodupmethodShift)
}

// SetTimer1periodupmethod Update method for active register of PWM timer1 period, 0: immediate, 1: TEZ, 2: sync, 3: TEZ | sync. TEZ here and below means timer equal zero event
func (r *RegisterTimer1cfg0Type) SetTimer1periodupmethod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer1cfg0FieldTimer1periodupmethodMask)|(uint32(value)<<RegisterTimer1cfg0FieldTimer1periodupmethodShift))
}

// RegisterTimer1cfg1Type PWM timer1 working mode and start/stop control configuration register.
type RegisterTimer1cfg1Type uint32

func (r *RegisterTimer1cfg1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimer1cfg1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterTimer1cfg1Type) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x18)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterTimer1cfg1Type) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x18)&^mask)
}

func (r *RegisterTimer1cfg1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimer1cfg1FieldTimer1startShift = 0
	RegisterTimer1cfg1FieldTimer1startMask  = 0x7
)

// GetTimer1start PWM timer1 start and stop control. 0: if PWM timer1 starts, then stops at TEZ, 1: if timer1 starts, then stops at TEP, 2: PWM timer1 starts and runs on, 3: timer1 starts and stops at the next TEZ, 4: timer1 starts and stops at the next TEP. TEP here and below means the event that happens when the timer equals to period
func (r *RegisterTimer1cfg1Type) GetTimer1start() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer1cfg1FieldTimer1startMask) >> RegisterTimer1cfg1FieldTimer1startShift)
}

// SetTimer1start PWM timer1 start and stop control. 0: if PWM timer1 starts, then stops at TEZ, 1: if timer1 starts, then stops at TEP, 2: PWM timer1 starts and runs on, 3: timer1 starts and stops at the next TEZ, 4: timer1 starts and stops at the next TEP. TEP here and below means the event that happens when the timer equals to period
//
// SetTimer1start sets the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterTimer1cfg1Type) SetTimer1start(bits uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x18)|((uint32(bits)<<RegisterTimer1cfg1FieldTimer1startShift)&RegisterTimer1cfg1FieldTimer1startMask))
}

const (
	RegisterTimer1cfg1FieldTimer1modShift = 3
	RegisterTimer1cfg1FieldTimer1modMask  = 0x18
)

// GetTimer1mod PWM timer1 working mode, 0: freeze, 1: increase mode, 2: decrease mode, 3: up-down mode
func (r *RegisterTimer1cfg1Type) GetTimer1mod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer1cfg1FieldTimer1modMask) >> RegisterTimer1cfg1FieldTimer1modShift)
}

// SetTimer1mod PWM timer1 working mode, 0: freeze, 1: increase mode, 2: decrease mode, 3: up-down mode
func (r *RegisterTimer1cfg1Type) SetTimer1mod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (uint32(value) << RegisterTimer1cfg1FieldTimer1modShift))
}

// RegisterTimer1syncType PWM timer1 sync function configuration register.
type RegisterTimer1syncType uint32

func (r *RegisterTimer1syncType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimer1syncType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimer1syncType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimer1syncType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimer1syncType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimer1syncFieldTimer1syncienShift = 0
	RegisterTimer1syncFieldTimer1syncienMask  = 0x1
)

// GetTimer1syncien When set, timer reloading with phase on sync input event is enabled.
func (r *RegisterTimer1syncType) GetTimer1syncien() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimer1syncFieldTimer1syncienMask) != 0
}

// SetTimer1syncien When set, timer reloading with phase on sync input event is enabled.
func (r *RegisterTimer1syncType) SetTimer1syncien(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimer1syncFieldTimer1syncienMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimer1syncFieldTimer1syncienMask)
	}
}

const (
	RegisterTimer1syncFieldSwShift = 1
	RegisterTimer1syncFieldSwMask  = 0x2
)

// GetSw Toggling this bit will trigger a software sync.
func (r *RegisterTimer1syncType) GetSw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimer1syncFieldSwMask) != 0
}

// SetSw Toggling this bit will trigger a software sync.
func (r *RegisterTimer1syncType) SetSw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimer1syncFieldSwMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimer1syncFieldSwMask)
	}
}

const (
	RegisterTimer1syncFieldTimer1syncoselShift = 2
	RegisterTimer1syncFieldTimer1syncoselMask  = 0xc
)

// GetTimer1syncosel PWM timer1 sync_out selection, 0: synci, 1: TEZ, 2: TEP, otherwise:sync out is software sync
func (r *RegisterTimer1syncType) GetTimer1syncosel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer1syncFieldTimer1syncoselMask) >> RegisterTimer1syncFieldTimer1syncoselShift)
}

// SetTimer1syncosel PWM timer1 sync_out selection, 0: synci, 1: TEZ, 2: TEP, otherwise:sync out is software sync
func (r *RegisterTimer1syncType) SetTimer1syncosel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer1syncFieldTimer1syncoselMask)|(uint32(value)<<RegisterTimer1syncFieldTimer1syncoselShift))
}

const (
	RegisterTimer1syncFieldTimer1phaseShift = 4
	RegisterTimer1syncFieldTimer1phaseMask  = 0xffff0
)

// GetTimer1phase phase for timer reload on sync event
func (r *RegisterTimer1syncType) GetTimer1phase() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimer1syncFieldTimer1phaseMask) >> RegisterTimer1syncFieldTimer1phaseShift)
}

// SetTimer1phase phase for timer reload on sync event
func (r *RegisterTimer1syncType) SetTimer1phase(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer1syncFieldTimer1phaseMask)|(uint32(value)<<RegisterTimer1syncFieldTimer1phaseShift))
}

const (
	RegisterTimer1syncFieldTimer1phasedirectionShift = 20
	RegisterTimer1syncFieldTimer1phasedirectionMask  = 0x100000
)

// GetTimer1phasedirection Configure the PWM timer1's direction when timer1 mode is up-down mode. 0: increase; 1: decrease.
func (r *RegisterTimer1syncType) GetTimer1phasedirection() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimer1syncFieldTimer1phasedirectionMask) != 0
}

// SetTimer1phasedirection Configure the PWM timer1's direction when timer1 mode is up-down mode. 0: increase; 1: decrease.
func (r *RegisterTimer1syncType) SetTimer1phasedirection(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimer1syncFieldTimer1phasedirectionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimer1syncFieldTimer1phasedirectionMask)
	}
}

// RegisterTimer1statusType PWM timer1 status register.
type RegisterTimer1statusType uint32

func (r *RegisterTimer1statusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimer1statusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimer1statusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimer1statusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimer1statusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimer1statusFieldTimer1valueShift = 0
	RegisterTimer1statusFieldTimer1valueMask  = 0xffff
)

// GetTimer1value current PWM timer1 counter value
func (r *RegisterTimer1statusType) GetTimer1value() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimer1statusFieldTimer1valueMask) >> RegisterTimer1statusFieldTimer1valueShift)
}

const (
	RegisterTimer1statusFieldTimer1directionShift = 16
	RegisterTimer1statusFieldTimer1directionMask  = 0x10000
)

// GetTimer1direction current PWM timer1 counter direction, 0: increment 1: decrement
func (r *RegisterTimer1statusType) GetTimer1direction() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimer1statusFieldTimer1directionMask) != 0
}

// RegisterTimer2cfg0Type PWM timer2 period and update method configuration register.
type RegisterTimer2cfg0Type uint32

func (r *RegisterTimer2cfg0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimer2cfg0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimer2cfg0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimer2cfg0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimer2cfg0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimer2cfg0FieldTimer2prescaleShift = 0
	RegisterTimer2cfg0FieldTimer2prescaleMask  = 0xff
)

// GetTimer2prescale period of PT0_clk = Period of PWM_clk * (PWM_timer2_PRESCALE + 1)
func (r *RegisterTimer2cfg0Type) GetTimer2prescale() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer2cfg0FieldTimer2prescaleMask) >> RegisterTimer2cfg0FieldTimer2prescaleShift)
}

// SetTimer2prescale period of PT0_clk = Period of PWM_clk * (PWM_timer2_PRESCALE + 1)
func (r *RegisterTimer2cfg0Type) SetTimer2prescale(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer2cfg0FieldTimer2prescaleMask)|(uint32(value)<<RegisterTimer2cfg0FieldTimer2prescaleShift))
}

const (
	RegisterTimer2cfg0FieldTimer2periodShift = 8
	RegisterTimer2cfg0FieldTimer2periodMask  = 0xffff00
)

// GetTimer2period period shadow register of PWM timer2
func (r *RegisterTimer2cfg0Type) GetTimer2period() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimer2cfg0FieldTimer2periodMask) >> RegisterTimer2cfg0FieldTimer2periodShift)
}

// SetTimer2period period shadow register of PWM timer2
func (r *RegisterTimer2cfg0Type) SetTimer2period(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer2cfg0FieldTimer2periodMask)|(uint32(value)<<RegisterTimer2cfg0FieldTimer2periodShift))
}

const (
	RegisterTimer2cfg0FieldTimer2periodupmethodShift = 24
	RegisterTimer2cfg0FieldTimer2periodupmethodMask  = 0x3000000
)

// GetTimer2periodupmethod Update method for active register of PWM timer2 period, 0: immediate, 1: TEZ, 2: sync, 3: TEZ | sync. TEZ here and below means timer equal zero event
func (r *RegisterTimer2cfg0Type) GetTimer2periodupmethod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer2cfg0FieldTimer2periodupmethodMask) >> RegisterTimer2cfg0FieldTimer2periodupmethodShift)
}

// SetTimer2periodupmethod Update method for active register of PWM timer2 period, 0: immediate, 1: TEZ, 2: sync, 3: TEZ | sync. TEZ here and below means timer equal zero event
func (r *RegisterTimer2cfg0Type) SetTimer2periodupmethod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer2cfg0FieldTimer2periodupmethodMask)|(uint32(value)<<RegisterTimer2cfg0FieldTimer2periodupmethodShift))
}

// RegisterTimer2cfg1Type PWM timer2 working mode and start/stop control configuration register.
type RegisterTimer2cfg1Type uint32

func (r *RegisterTimer2cfg1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimer2cfg1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterTimer2cfg1Type) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x18)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterTimer2cfg1Type) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x18)&^mask)
}

func (r *RegisterTimer2cfg1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimer2cfg1FieldTimer2startShift = 0
	RegisterTimer2cfg1FieldTimer2startMask  = 0x7
)

// GetTimer2start PWM timer2 start and stop control. 0: if PWM timer2 starts, then stops at TEZ, 1: if timer2 starts, then stops at TEP, 2: PWM timer2 starts and runs on, 3: timer2 starts and stops at the next TEZ, 4: timer2 starts and stops at the next TEP. TEP here and below means the event that happens when the timer equals to period
func (r *RegisterTimer2cfg1Type) GetTimer2start() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer2cfg1FieldTimer2startMask) >> RegisterTimer2cfg1FieldTimer2startShift)
}

// SetTimer2start PWM timer2 start and stop control. 0: if PWM timer2 starts, then stops at TEZ, 1: if timer2 starts, then stops at TEP, 2: PWM timer2 starts and runs on, 3: timer2 starts and stops at the next TEZ, 4: timer2 starts and stops at the next TEP. TEP here and below means the event that happens when the timer equals to period
//
// SetTimer2start sets the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterTimer2cfg1Type) SetTimer2start(bits uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x18)|((uint32(bits)<<RegisterTimer2cfg1FieldTimer2startShift)&RegisterTimer2cfg1FieldTimer2startMask))
}

const (
	RegisterTimer2cfg1FieldTimer2modShift = 3
	RegisterTimer2cfg1FieldTimer2modMask  = 0x18
)

// GetTimer2mod PWM timer2 working mode, 0: freeze, 1: increase mode, 2: decrease mode, 3: up-down mode
func (r *RegisterTimer2cfg1Type) GetTimer2mod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer2cfg1FieldTimer2modMask) >> RegisterTimer2cfg1FieldTimer2modShift)
}

// SetTimer2mod PWM timer2 working mode, 0: freeze, 1: increase mode, 2: decrease mode, 3: up-down mode
func (r *RegisterTimer2cfg1Type) SetTimer2mod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (uint32(value) << RegisterTimer2cfg1FieldTimer2modShift))
}

// RegisterTimer2syncType PWM timer2 sync function configuration register.
type RegisterTimer2syncType uint32

func (r *RegisterTimer2syncType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimer2syncType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimer2syncType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimer2syncType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimer2syncType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimer2syncFieldTimer2syncienShift = 0
	RegisterTimer2syncFieldTimer2syncienMask  = 0x1
)

// GetTimer2syncien When set, timer reloading with phase on sync input event is enabled.
func (r *RegisterTimer2syncType) GetTimer2syncien() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimer2syncFieldTimer2syncienMask) != 0
}

// SetTimer2syncien When set, timer reloading with phase on sync input event is enabled.
func (r *RegisterTimer2syncType) SetTimer2syncien(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimer2syncFieldTimer2syncienMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimer2syncFieldTimer2syncienMask)
	}
}

const (
	RegisterTimer2syncFieldSwShift = 1
	RegisterTimer2syncFieldSwMask  = 0x2
)

// GetSw Toggling this bit will trigger a software sync.
func (r *RegisterTimer2syncType) GetSw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimer2syncFieldSwMask) != 0
}

// SetSw Toggling this bit will trigger a software sync.
func (r *RegisterTimer2syncType) SetSw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimer2syncFieldSwMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimer2syncFieldSwMask)
	}
}

const (
	RegisterTimer2syncFieldTimer2syncoselShift = 2
	RegisterTimer2syncFieldTimer2syncoselMask  = 0xc
)

// GetTimer2syncosel PWM timer2 sync_out selection, 0: synci, 1: TEZ, 2: TEP, otherwise:sync out is software sync
func (r *RegisterTimer2syncType) GetTimer2syncosel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer2syncFieldTimer2syncoselMask) >> RegisterTimer2syncFieldTimer2syncoselShift)
}

// SetTimer2syncosel PWM timer2 sync_out selection, 0: synci, 1: TEZ, 2: TEP, otherwise:sync out is software sync
func (r *RegisterTimer2syncType) SetTimer2syncosel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer2syncFieldTimer2syncoselMask)|(uint32(value)<<RegisterTimer2syncFieldTimer2syncoselShift))
}

const (
	RegisterTimer2syncFieldTimer2phaseShift = 4
	RegisterTimer2syncFieldTimer2phaseMask  = 0xffff0
)

// GetTimer2phase phase for timer reload on sync event
func (r *RegisterTimer2syncType) GetTimer2phase() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimer2syncFieldTimer2phaseMask) >> RegisterTimer2syncFieldTimer2phaseShift)
}

// SetTimer2phase phase for timer reload on sync event
func (r *RegisterTimer2syncType) SetTimer2phase(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer2syncFieldTimer2phaseMask)|(uint32(value)<<RegisterTimer2syncFieldTimer2phaseShift))
}

const (
	RegisterTimer2syncFieldTimer2phasedirectionShift = 20
	RegisterTimer2syncFieldTimer2phasedirectionMask  = 0x100000
)

// GetTimer2phasedirection Configure the PWM timer2's direction when timer2 mode is up-down mode. 0: increase; 1: decrease.
func (r *RegisterTimer2syncType) GetTimer2phasedirection() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimer2syncFieldTimer2phasedirectionMask) != 0
}

// SetTimer2phasedirection Configure the PWM timer2's direction when timer2 mode is up-down mode. 0: increase; 1: decrease.
func (r *RegisterTimer2syncType) SetTimer2phasedirection(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimer2syncFieldTimer2phasedirectionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimer2syncFieldTimer2phasedirectionMask)
	}
}

// RegisterTimer2statusType PWM timer2 status register.
type RegisterTimer2statusType uint32

func (r *RegisterTimer2statusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimer2statusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimer2statusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimer2statusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimer2statusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimer2statusFieldTimer2valueShift = 0
	RegisterTimer2statusFieldTimer2valueMask  = 0xffff
)

// GetTimer2value current PWM timer2 counter value
func (r *RegisterTimer2statusType) GetTimer2value() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimer2statusFieldTimer2valueMask) >> RegisterTimer2statusFieldTimer2valueShift)
}

const (
	RegisterTimer2statusFieldTimer2directionShift = 16
	RegisterTimer2statusFieldTimer2directionMask  = 0x10000
)

// GetTimer2direction current PWM timer2 counter direction, 0: increment 1: decrement
func (r *RegisterTimer2statusType) GetTimer2direction() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimer2statusFieldTimer2directionMask) != 0
}

// RegisterTimersyncicfgType Synchronization input selection for three PWM timers.
type RegisterTimersyncicfgType uint32

func (r *RegisterTimersyncicfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimersyncicfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimersyncicfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimersyncicfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimersyncicfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimersyncicfgFieldTimer0synciselShift = 0
	RegisterTimersyncicfgFieldTimer0synciselMask  = 0x7
)

// GetTimer0syncisel select sync input for PWM timer0, 1: PWM timer0 sync_out, 2: PWM timer1 sync_out, 3: PWM timer2 sync_out, 4: SYNC0 from GPIO matrix, 5: SYNC1 from GPIO matrix, 6: SYNC2 from GPIO matrix, other values: no sync input selected
func (r *RegisterTimersyncicfgType) GetTimer0syncisel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimersyncicfgFieldTimer0synciselMask) >> RegisterTimersyncicfgFieldTimer0synciselShift)
}

// SetTimer0syncisel select sync input for PWM timer0, 1: PWM timer0 sync_out, 2: PWM timer1 sync_out, 3: PWM timer2 sync_out, 4: SYNC0 from GPIO matrix, 5: SYNC1 from GPIO matrix, 6: SYNC2 from GPIO matrix, other values: no sync input selected
func (r *RegisterTimersyncicfgType) SetTimer0syncisel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimersyncicfgFieldTimer0synciselMask)|(uint32(value)<<RegisterTimersyncicfgFieldTimer0synciselShift))
}

const (
	RegisterTimersyncicfgFieldTimer1synciselShift = 3
	RegisterTimersyncicfgFieldTimer1synciselMask  = 0x38
)

// GetTimer1syncisel select sync input for PWM timer1, 1: PWM timer0 sync_out, 2: PWM timer1 sync_out, 3: PWM timer2 sync_out, 4: SYNC0 from GPIO matrix, 5: SYNC1 from GPIO matrix, 6: SYNC2 from GPIO matrix, other values: no sync input selected
func (r *RegisterTimersyncicfgType) GetTimer1syncisel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimersyncicfgFieldTimer1synciselMask) >> RegisterTimersyncicfgFieldTimer1synciselShift)
}

// SetTimer1syncisel select sync input for PWM timer1, 1: PWM timer0 sync_out, 2: PWM timer1 sync_out, 3: PWM timer2 sync_out, 4: SYNC0 from GPIO matrix, 5: SYNC1 from GPIO matrix, 6: SYNC2 from GPIO matrix, other values: no sync input selected
func (r *RegisterTimersyncicfgType) SetTimer1syncisel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimersyncicfgFieldTimer1synciselMask)|(uint32(value)<<RegisterTimersyncicfgFieldTimer1synciselShift))
}

const (
	RegisterTimersyncicfgFieldTimer2synciselShift = 6
	RegisterTimersyncicfgFieldTimer2synciselMask  = 0x1c0
)

// GetTimer2syncisel select sync input for PWM timer2, 1: PWM timer0 sync_out, 2: PWM timer1 sync_out, 3: PWM timer2 sync_out, 4: SYNC0 from GPIO matrix, 5: SYNC1 from GPIO matrix, 6: SYNC2 from GPIO matrix, other values: no sync input selected
func (r *RegisterTimersyncicfgType) GetTimer2syncisel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimersyncicfgFieldTimer2synciselMask) >> RegisterTimersyncicfgFieldTimer2synciselShift)
}

// SetTimer2syncisel select sync input for PWM timer2, 1: PWM timer0 sync_out, 2: PWM timer1 sync_out, 3: PWM timer2 sync_out, 4: SYNC0 from GPIO matrix, 5: SYNC1 from GPIO matrix, 6: SYNC2 from GPIO matrix, other values: no sync input selected
func (r *RegisterTimersyncicfgType) SetTimer2syncisel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimersyncicfgFieldTimer2synciselMask)|(uint32(value)<<RegisterTimersyncicfgFieldTimer2synciselShift))
}

const (
	RegisterTimersyncicfgFieldExternalsynci0invertShift = 9
	RegisterTimersyncicfgFieldExternalsynci0invertMask  = 0x200
)

// GetExternalsynci0invert invert SYNC0 from GPIO matrix
func (r *RegisterTimersyncicfgType) GetExternalsynci0invert() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimersyncicfgFieldExternalsynci0invertMask) != 0
}

// SetExternalsynci0invert invert SYNC0 from GPIO matrix
func (r *RegisterTimersyncicfgType) SetExternalsynci0invert(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimersyncicfgFieldExternalsynci0invertMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimersyncicfgFieldExternalsynci0invertMask)
	}
}

const (
	RegisterTimersyncicfgFieldExternalsynci1invertShift = 10
	RegisterTimersyncicfgFieldExternalsynci1invertMask  = 0x400
)

// GetExternalsynci1invert invert SYNC1 from GPIO matrix
func (r *RegisterTimersyncicfgType) GetExternalsynci1invert() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimersyncicfgFieldExternalsynci1invertMask) != 0
}

// SetExternalsynci1invert invert SYNC1 from GPIO matrix
func (r *RegisterTimersyncicfgType) SetExternalsynci1invert(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimersyncicfgFieldExternalsynci1invertMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimersyncicfgFieldExternalsynci1invertMask)
	}
}

const (
	RegisterTimersyncicfgFieldExternalsynci2invertShift = 11
	RegisterTimersyncicfgFieldExternalsynci2invertMask  = 0x800
)

// GetExternalsynci2invert invert SYNC2 from GPIO matrix
func (r *RegisterTimersyncicfgType) GetExternalsynci2invert() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimersyncicfgFieldExternalsynci2invertMask) != 0
}

// SetExternalsynci2invert invert SYNC2 from GPIO matrix
func (r *RegisterTimersyncicfgType) SetExternalsynci2invert(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimersyncicfgFieldExternalsynci2invertMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimersyncicfgFieldExternalsynci2invertMask)
	}
}

// RegisterOperatortimerselType Select specific timer for PWM operators.
type RegisterOperatortimerselType uint32

func (r *RegisterOperatortimerselType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOperatortimerselType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOperatortimerselType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOperatortimerselType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOperatortimerselType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOperatortimerselFieldOperator0timerselShift = 0
	RegisterOperatortimerselFieldOperator0timerselMask  = 0x3
)

// GetOperator0timersel Select which PWM timer's is the timing reference for PWM operator0, 0: timer0, 1: timer1, 2: timer2
func (r *RegisterOperatortimerselType) GetOperator0timersel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOperatortimerselFieldOperator0timerselMask) >> RegisterOperatortimerselFieldOperator0timerselShift)
}

// SetOperator0timersel Select which PWM timer's is the timing reference for PWM operator0, 0: timer0, 1: timer1, 2: timer2
func (r *RegisterOperatortimerselType) SetOperator0timersel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOperatortimerselFieldOperator0timerselMask)|(uint32(value)<<RegisterOperatortimerselFieldOperator0timerselShift))
}

const (
	RegisterOperatortimerselFieldOperator1timerselShift = 2
	RegisterOperatortimerselFieldOperator1timerselMask  = 0xc
)

// GetOperator1timersel Select which PWM timer's is the timing reference for PWM operator1, 0: timer0, 1: timer1, 2: timer2
func (r *RegisterOperatortimerselType) GetOperator1timersel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOperatortimerselFieldOperator1timerselMask) >> RegisterOperatortimerselFieldOperator1timerselShift)
}

// SetOperator1timersel Select which PWM timer's is the timing reference for PWM operator1, 0: timer0, 1: timer1, 2: timer2
func (r *RegisterOperatortimerselType) SetOperator1timersel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOperatortimerselFieldOperator1timerselMask)|(uint32(value)<<RegisterOperatortimerselFieldOperator1timerselShift))
}

const (
	RegisterOperatortimerselFieldOperator2timerselShift = 4
	RegisterOperatortimerselFieldOperator2timerselMask  = 0x30
)

// GetOperator2timersel Select which PWM timer's is the timing reference for PWM operator2, 0: timer0, 1: timer1, 2: timer2
func (r *RegisterOperatortimerselType) GetOperator2timersel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOperatortimerselFieldOperator2timerselMask) >> RegisterOperatortimerselFieldOperator2timerselShift)
}

// SetOperator2timersel Select which PWM timer's is the timing reference for PWM operator2, 0: timer0, 1: timer1, 2: timer2
func (r *RegisterOperatortimerselType) SetOperator2timersel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOperatortimerselFieldOperator2timerselMask)|(uint32(value)<<RegisterOperatortimerselFieldOperator2timerselShift))
}

// RegisterCmpr0cfgType Transfer status and update method for time stamp registers A and B
type RegisterCmpr0cfgType uint32

func (r *RegisterCmpr0cfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCmpr0cfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCmpr0cfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCmpr0cfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCmpr0cfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCmpr0cfgFieldCmpr0aupmethodShift = 0
	RegisterCmpr0cfgFieldCmpr0aupmethodMask  = 0xf
)

// GetCmpr0aupmethod Update method for PWM generator 0 time stamp A's active register. When all bits are set to 0: immediately, when bit0 is set to 1: TEZ, when bit1 is set to 1: TEP,when bit2 is set to 1: sync, when bit3 is set to 1: disable the update.
func (r *RegisterCmpr0cfgType) GetCmpr0aupmethod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCmpr0cfgFieldCmpr0aupmethodMask) >> RegisterCmpr0cfgFieldCmpr0aupmethodShift)
}

// SetCmpr0aupmethod Update method for PWM generator 0 time stamp A's active register. When all bits are set to 0: immediately, when bit0 is set to 1: TEZ, when bit1 is set to 1: TEP,when bit2 is set to 1: sync, when bit3 is set to 1: disable the update.
func (r *RegisterCmpr0cfgType) SetCmpr0aupmethod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCmpr0cfgFieldCmpr0aupmethodMask)|(uint32(value)<<RegisterCmpr0cfgFieldCmpr0aupmethodShift))
}

const (
	RegisterCmpr0cfgFieldCmpr0bupmethodShift = 4
	RegisterCmpr0cfgFieldCmpr0bupmethodMask  = 0xf0
)

// GetCmpr0bupmethod Update method for PWM generator 0 time stamp B's active register. When all bits are set to 0: immediately, when bit0 is set to 1: TEZ, when bit1 is set to 1: TEP,when bit2 is set to 1: sync, when bit3 is set to 1: disable the update.
func (r *RegisterCmpr0cfgType) GetCmpr0bupmethod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCmpr0cfgFieldCmpr0bupmethodMask) >> RegisterCmpr0cfgFieldCmpr0bupmethodShift)
}

// SetCmpr0bupmethod Update method for PWM generator 0 time stamp B's active register. When all bits are set to 0: immediately, when bit0 is set to 1: TEZ, when bit1 is set to 1: TEP,when bit2 is set to 1: sync, when bit3 is set to 1: disable the update.
func (r *RegisterCmpr0cfgType) SetCmpr0bupmethod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCmpr0cfgFieldCmpr0bupmethodMask)|(uint32(value)<<RegisterCmpr0cfgFieldCmpr0bupmethodShift))
}

const (
	RegisterCmpr0cfgFieldCmpr0ashdwfullShift = 8
	RegisterCmpr0cfgFieldCmpr0ashdwfullMask  = 0x100
)

// GetCmpr0ashdwfull Set and reset by hardware. If set, PWM generator 0 time stamp A's shadow reg is filled and waiting to be transferred to A's active reg. If cleared, A's active reg has been updated with shadow register latest value
func (r *RegisterCmpr0cfgType) GetCmpr0ashdwfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmpr0cfgFieldCmpr0ashdwfullMask) != 0
}

// SetCmpr0ashdwfull Set and reset by hardware. If set, PWM generator 0 time stamp A's shadow reg is filled and waiting to be transferred to A's active reg. If cleared, A's active reg has been updated with shadow register latest value
func (r *RegisterCmpr0cfgType) SetCmpr0ashdwfull(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCmpr0cfgFieldCmpr0ashdwfullMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCmpr0cfgFieldCmpr0ashdwfullMask)
	}
}

const (
	RegisterCmpr0cfgFieldCmpr0bshdwfullShift = 9
	RegisterCmpr0cfgFieldCmpr0bshdwfullMask  = 0x200
)

// GetCmpr0bshdwfull Set and reset by hardware. If set, PWM generator 0 time stamp B's shadow reg is filled and waiting to be transferred to B's active reg. If cleared, B's active reg has been updated with shadow register latest value
func (r *RegisterCmpr0cfgType) GetCmpr0bshdwfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmpr0cfgFieldCmpr0bshdwfullMask) != 0
}

// SetCmpr0bshdwfull Set and reset by hardware. If set, PWM generator 0 time stamp B's shadow reg is filled and waiting to be transferred to B's active reg. If cleared, B's active reg has been updated with shadow register latest value
func (r *RegisterCmpr0cfgType) SetCmpr0bshdwfull(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCmpr0cfgFieldCmpr0bshdwfullMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCmpr0cfgFieldCmpr0bshdwfullMask)
	}
}

// RegisterCmpr0value0Type Shadow register for register A.
type RegisterCmpr0value0Type uint32

func (r *RegisterCmpr0value0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCmpr0value0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCmpr0value0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCmpr0value0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCmpr0value0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCmpr0value0FieldCmpr0aShift = 0
	RegisterCmpr0value0FieldCmpr0aMask  = 0xffff
)

// GetCmpr0a PWM generator 0 time stamp A's shadow register
func (r *RegisterCmpr0value0Type) GetCmpr0a() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCmpr0value0FieldCmpr0aMask) >> RegisterCmpr0value0FieldCmpr0aShift)
}

// SetCmpr0a PWM generator 0 time stamp A's shadow register
func (r *RegisterCmpr0value0Type) SetCmpr0a(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCmpr0value0FieldCmpr0aMask)|(uint32(value)<<RegisterCmpr0value0FieldCmpr0aShift))
}

// RegisterCmpr0value1Type Shadow register for register B.
type RegisterCmpr0value1Type uint32

func (r *RegisterCmpr0value1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCmpr0value1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCmpr0value1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCmpr0value1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCmpr0value1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCmpr0value1FieldCmpr0bShift = 0
	RegisterCmpr0value1FieldCmpr0bMask  = 0xffff
)

// GetCmpr0b PWM generator 0 time stamp B's shadow register
func (r *RegisterCmpr0value1Type) GetCmpr0b() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCmpr0value1FieldCmpr0bMask) >> RegisterCmpr0value1FieldCmpr0bShift)
}

// SetCmpr0b PWM generator 0 time stamp B's shadow register
func (r *RegisterCmpr0value1Type) SetCmpr0b(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCmpr0value1FieldCmpr0bMask)|(uint32(value)<<RegisterCmpr0value1FieldCmpr0bShift))
}

// RegisterGen0cfg0Type Fault event T0 and T1 handling
type RegisterGen0cfg0Type uint32

func (r *RegisterGen0cfg0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGen0cfg0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGen0cfg0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGen0cfg0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGen0cfg0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGen0cfg0FieldGen0cfgupmethodShift = 0
	RegisterGen0cfg0FieldGen0cfgupmethodMask  = 0xf
)

// GetGen0cfgupmethod Update method for PWM generator 0's active register of configuration. When all bits are set to 0: immediately, when bit0 is set to 1: TEZ, when bit1 is set to 1:
func (r *RegisterGen0cfg0Type) GetGen0cfgupmethod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0cfg0FieldGen0cfgupmethodMask) >> RegisterGen0cfg0FieldGen0cfgupmethodShift)
}

// SetGen0cfgupmethod Update method for PWM generator 0's active register of configuration. When all bits are set to 0: immediately, when bit0 is set to 1: TEZ, when bit1 is set to 1:
func (r *RegisterGen0cfg0Type) SetGen0cfgupmethod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0cfg0FieldGen0cfgupmethodMask)|(uint32(value)<<RegisterGen0cfg0FieldGen0cfgupmethodShift))
}

const (
	RegisterGen0cfg0FieldGen0t0selShift = 4
	RegisterGen0cfg0FieldGen0t0selMask  = 0x70
)

// GetGen0t0sel Source selection for PWM generator 0 event_t0, take effect immediately, 0: fault_event0, 1: fault_event1, 2: fault_event2, 3: sync_taken, 4: none
func (r *RegisterGen0cfg0Type) GetGen0t0sel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0cfg0FieldGen0t0selMask) >> RegisterGen0cfg0FieldGen0t0selShift)
}

// SetGen0t0sel Source selection for PWM generator 0 event_t0, take effect immediately, 0: fault_event0, 1: fault_event1, 2: fault_event2, 3: sync_taken, 4: none
func (r *RegisterGen0cfg0Type) SetGen0t0sel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0cfg0FieldGen0t0selMask)|(uint32(value)<<RegisterGen0cfg0FieldGen0t0selShift))
}

const (
	RegisterGen0cfg0FieldGen0t1selShift = 7
	RegisterGen0cfg0FieldGen0t1selMask  = 0x380
)

// GetGen0t1sel Source selection for PWM generator 0 event_t1, take effect immediately, 0: fault_event0, 1: fault_event1, 2: fault_event2, 3: sync_taken, 4: none
func (r *RegisterGen0cfg0Type) GetGen0t1sel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0cfg0FieldGen0t1selMask) >> RegisterGen0cfg0FieldGen0t1selShift)
}

// SetGen0t1sel Source selection for PWM generator 0 event_t1, take effect immediately, 0: fault_event0, 1: fault_event1, 2: fault_event2, 3: sync_taken, 4: none
func (r *RegisterGen0cfg0Type) SetGen0t1sel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0cfg0FieldGen0t1selMask)|(uint32(value)<<RegisterGen0cfg0FieldGen0t1selShift))
}

// RegisterGen0forceType Permissives to force PWM0A and PWM0B outputs by software
type RegisterGen0forceType uint32

func (r *RegisterGen0forceType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGen0forceType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGen0forceType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGen0forceType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGen0forceType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGen0forceFieldGen0cntuforceupmethodShift = 0
	RegisterGen0forceFieldGen0cntuforceupmethodMask  = 0x3f
)

// GetGen0cntuforceupmethod Updating method for continuous software force of PWM generator0. When all bits are set to 0: immediately, when bit0 is set to 1: TEZ,,when bit1 is set to 1: TEP, when bit2 is set to 1: TEA, when bit3 is set to 1: TEB, when bit4 is set to 1: sync, when bit5 is set to 1: disable update. (TEA/B here and below means an event generated when the timer's value equals to that of register A/B.)
func (r *RegisterGen0forceType) GetGen0cntuforceupmethod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0forceFieldGen0cntuforceupmethodMask) >> RegisterGen0forceFieldGen0cntuforceupmethodShift)
}

// SetGen0cntuforceupmethod Updating method for continuous software force of PWM generator0. When all bits are set to 0: immediately, when bit0 is set to 1: TEZ,,when bit1 is set to 1: TEP, when bit2 is set to 1: TEA, when bit3 is set to 1: TEB, when bit4 is set to 1: sync, when bit5 is set to 1: disable update. (TEA/B here and below means an event generated when the timer's value equals to that of register A/B.)
func (r *RegisterGen0forceType) SetGen0cntuforceupmethod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0forceFieldGen0cntuforceupmethodMask)|(uint32(value)<<RegisterGen0forceFieldGen0cntuforceupmethodShift))
}

const (
	RegisterGen0forceFieldGen0acntuforcemodeShift = 6
	RegisterGen0forceFieldGen0acntuforcemodeMask  = 0xc0
)

// GetGen0acntuforcemode Continuous software force mode for PWM0A. 0: disabled, 1: low, 2: high, 3: disabled
func (r *RegisterGen0forceType) GetGen0acntuforcemode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0forceFieldGen0acntuforcemodeMask) >> RegisterGen0forceFieldGen0acntuforcemodeShift)
}

// SetGen0acntuforcemode Continuous software force mode for PWM0A. 0: disabled, 1: low, 2: high, 3: disabled
func (r *RegisterGen0forceType) SetGen0acntuforcemode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0forceFieldGen0acntuforcemodeMask)|(uint32(value)<<RegisterGen0forceFieldGen0acntuforcemodeShift))
}

const (
	RegisterGen0forceFieldGen0bcntuforcemodeShift = 8
	RegisterGen0forceFieldGen0bcntuforcemodeMask  = 0x300
)

// GetGen0bcntuforcemode Continuous software force mode for PWM0B. 0: disabled, 1: low, 2: high, 3: disabled
func (r *RegisterGen0forceType) GetGen0bcntuforcemode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0forceFieldGen0bcntuforcemodeMask) >> RegisterGen0forceFieldGen0bcntuforcemodeShift)
}

// SetGen0bcntuforcemode Continuous software force mode for PWM0B. 0: disabled, 1: low, 2: high, 3: disabled
func (r *RegisterGen0forceType) SetGen0bcntuforcemode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0forceFieldGen0bcntuforcemodeMask)|(uint32(value)<<RegisterGen0forceFieldGen0bcntuforcemodeShift))
}

const (
	RegisterGen0forceFieldGen0anciforceShift = 10
	RegisterGen0forceFieldGen0anciforceMask  = 0x400
)

// GetGen0anciforce Trigger of non-continuous immediate software-force event for PWM0A, a toggle will trigger a force event.
func (r *RegisterGen0forceType) GetGen0anciforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGen0forceFieldGen0anciforceMask) != 0
}

// SetGen0anciforce Trigger of non-continuous immediate software-force event for PWM0A, a toggle will trigger a force event.
func (r *RegisterGen0forceType) SetGen0anciforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGen0forceFieldGen0anciforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGen0forceFieldGen0anciforceMask)
	}
}

const (
	RegisterGen0forceFieldGen0anciforcemodeShift = 11
	RegisterGen0forceFieldGen0anciforcemodeMask  = 0x1800
)

// GetGen0anciforcemode non-continuous immediate software force mode for PWM0A, 0: disabled, 1: low, 2: high, 3: disabled
func (r *RegisterGen0forceType) GetGen0anciforcemode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0forceFieldGen0anciforcemodeMask) >> RegisterGen0forceFieldGen0anciforcemodeShift)
}

// SetGen0anciforcemode non-continuous immediate software force mode for PWM0A, 0: disabled, 1: low, 2: high, 3: disabled
func (r *RegisterGen0forceType) SetGen0anciforcemode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0forceFieldGen0anciforcemodeMask)|(uint32(value)<<RegisterGen0forceFieldGen0anciforcemodeShift))
}

const (
	RegisterGen0forceFieldGen0bnciforceShift = 13
	RegisterGen0forceFieldGen0bnciforceMask  = 0x2000
)

// GetGen0bnciforce Trigger of non-continuous immediate software-force event for PWM0B, a toggle will trigger a force event.
func (r *RegisterGen0forceType) GetGen0bnciforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGen0forceFieldGen0bnciforceMask) != 0
}

// SetGen0bnciforce Trigger of non-continuous immediate software-force event for PWM0B, a toggle will trigger a force event.
func (r *RegisterGen0forceType) SetGen0bnciforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGen0forceFieldGen0bnciforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGen0forceFieldGen0bnciforceMask)
	}
}

const (
	RegisterGen0forceFieldGen0bnciforcemodeShift = 14
	RegisterGen0forceFieldGen0bnciforcemodeMask  = 0xc000
)

// GetGen0bnciforcemode non-continuous immediate software force mode for PWM0B, 0: disabled, 1: low, 2: high, 3: disabled
func (r *RegisterGen0forceType) GetGen0bnciforcemode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0forceFieldGen0bnciforcemodeMask) >> RegisterGen0forceFieldGen0bnciforcemodeShift)
}

// SetGen0bnciforcemode non-continuous immediate software force mode for PWM0B, 0: disabled, 1: low, 2: high, 3: disabled
func (r *RegisterGen0forceType) SetGen0bnciforcemode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0forceFieldGen0bnciforcemodeMask)|(uint32(value)<<RegisterGen0forceFieldGen0bnciforcemodeShift))
}

// RegisterGen0aType Actions triggered by events on PWM0A
type RegisterGen0aType uint32

func (r *RegisterGen0aType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGen0aType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGen0aType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGen0aType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGen0aType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGen0aFieldUtezShift = 0
	RegisterGen0aFieldUtezMask  = 0x3
)

// GetUtez Action on PWM0A triggered by event TEZ when timer increasing
func (r *RegisterGen0aType) GetUtez() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0aFieldUtezMask) >> RegisterGen0aFieldUtezShift)
}

// SetUtez Action on PWM0A triggered by event TEZ when timer increasing
func (r *RegisterGen0aType) SetUtez(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0aFieldUtezMask)|(uint32(value)<<RegisterGen0aFieldUtezShift))
}

const (
	RegisterGen0aFieldUtepShift = 2
	RegisterGen0aFieldUtepMask  = 0xc
)

// GetUtep Action on PWM0A triggered by event TEP when timer increasing
func (r *RegisterGen0aType) GetUtep() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0aFieldUtepMask) >> RegisterGen0aFieldUtepShift)
}

// SetUtep Action on PWM0A triggered by event TEP when timer increasing
func (r *RegisterGen0aType) SetUtep(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0aFieldUtepMask)|(uint32(value)<<RegisterGen0aFieldUtepShift))
}

const (
	RegisterGen0aFieldUteaShift = 4
	RegisterGen0aFieldUteaMask  = 0x30
)

// GetUtea Action on PWM0A triggered by event TEA when timer increasing
func (r *RegisterGen0aType) GetUtea() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0aFieldUteaMask) >> RegisterGen0aFieldUteaShift)
}

// SetUtea Action on PWM0A triggered by event TEA when timer increasing
func (r *RegisterGen0aType) SetUtea(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0aFieldUteaMask)|(uint32(value)<<RegisterGen0aFieldUteaShift))
}

const (
	RegisterGen0aFieldUtebShift = 6
	RegisterGen0aFieldUtebMask  = 0xc0
)

// GetUteb Action on PWM0A triggered by event TEB when timer increasing
func (r *RegisterGen0aType) GetUteb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0aFieldUtebMask) >> RegisterGen0aFieldUtebShift)
}

// SetUteb Action on PWM0A triggered by event TEB when timer increasing
func (r *RegisterGen0aType) SetUteb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0aFieldUtebMask)|(uint32(value)<<RegisterGen0aFieldUtebShift))
}

const (
	RegisterGen0aFieldUt0Shift = 8
	RegisterGen0aFieldUt0Mask  = 0x300
)

// GetUt0 Action on PWM0A triggered by event_t0 when timer increasing
func (r *RegisterGen0aType) GetUt0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0aFieldUt0Mask) >> RegisterGen0aFieldUt0Shift)
}

// SetUt0 Action on PWM0A triggered by event_t0 when timer increasing
func (r *RegisterGen0aType) SetUt0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0aFieldUt0Mask)|(uint32(value)<<RegisterGen0aFieldUt0Shift))
}

const (
	RegisterGen0aFieldUt1Shift = 10
	RegisterGen0aFieldUt1Mask  = 0xc00
)

// GetUt1 Action on PWM0A triggered by event_t1 when timer increasing
func (r *RegisterGen0aType) GetUt1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0aFieldUt1Mask) >> RegisterGen0aFieldUt1Shift)
}

// SetUt1 Action on PWM0A triggered by event_t1 when timer increasing
func (r *RegisterGen0aType) SetUt1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0aFieldUt1Mask)|(uint32(value)<<RegisterGen0aFieldUt1Shift))
}

const (
	RegisterGen0aFieldDtezShift = 12
	RegisterGen0aFieldDtezMask  = 0x3000
)

// GetDtez Action on PWM0A triggered by event TEZ when timer decreasing
func (r *RegisterGen0aType) GetDtez() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0aFieldDtezMask) >> RegisterGen0aFieldDtezShift)
}

// SetDtez Action on PWM0A triggered by event TEZ when timer decreasing
func (r *RegisterGen0aType) SetDtez(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0aFieldDtezMask)|(uint32(value)<<RegisterGen0aFieldDtezShift))
}

const (
	RegisterGen0aFieldDtepShift = 14
	RegisterGen0aFieldDtepMask  = 0xc000
)

// GetDtep Action on PWM0A triggered by event TEP when timer decreasing
func (r *RegisterGen0aType) GetDtep() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0aFieldDtepMask) >> RegisterGen0aFieldDtepShift)
}

// SetDtep Action on PWM0A triggered by event TEP when timer decreasing
func (r *RegisterGen0aType) SetDtep(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0aFieldDtepMask)|(uint32(value)<<RegisterGen0aFieldDtepShift))
}

const (
	RegisterGen0aFieldDteaShift = 16
	RegisterGen0aFieldDteaMask  = 0x30000
)

// GetDtea Action on PWM0A triggered by event TEA when timer decreasing
func (r *RegisterGen0aType) GetDtea() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0aFieldDteaMask) >> RegisterGen0aFieldDteaShift)
}

// SetDtea Action on PWM0A triggered by event TEA when timer decreasing
func (r *RegisterGen0aType) SetDtea(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0aFieldDteaMask)|(uint32(value)<<RegisterGen0aFieldDteaShift))
}

const (
	RegisterGen0aFieldDtebShift = 18
	RegisterGen0aFieldDtebMask  = 0xc0000
)

// GetDteb Action on PWM0A triggered by event TEB when timer decreasing
func (r *RegisterGen0aType) GetDteb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0aFieldDtebMask) >> RegisterGen0aFieldDtebShift)
}

// SetDteb Action on PWM0A triggered by event TEB when timer decreasing
func (r *RegisterGen0aType) SetDteb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0aFieldDtebMask)|(uint32(value)<<RegisterGen0aFieldDtebShift))
}

const (
	RegisterGen0aFieldDt0Shift = 20
	RegisterGen0aFieldDt0Mask  = 0x300000
)

// GetDt0 Action on PWM0A triggered by event_t0 when timer decreasing
func (r *RegisterGen0aType) GetDt0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0aFieldDt0Mask) >> RegisterGen0aFieldDt0Shift)
}

// SetDt0 Action on PWM0A triggered by event_t0 when timer decreasing
func (r *RegisterGen0aType) SetDt0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0aFieldDt0Mask)|(uint32(value)<<RegisterGen0aFieldDt0Shift))
}

const (
	RegisterGen0aFieldDt1Shift = 22
	RegisterGen0aFieldDt1Mask  = 0xc00000
)

// GetDt1 Action on PWM0A triggered by event_t1 when timer decreasing. 0: no change, 1: low, 2: high, 3: toggle
func (r *RegisterGen0aType) GetDt1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0aFieldDt1Mask) >> RegisterGen0aFieldDt1Shift)
}

// SetDt1 Action on PWM0A triggered by event_t1 when timer decreasing. 0: no change, 1: low, 2: high, 3: toggle
func (r *RegisterGen0aType) SetDt1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0aFieldDt1Mask)|(uint32(value)<<RegisterGen0aFieldDt1Shift))
}

// RegisterGen0bType Actions triggered by events on PWM0B
type RegisterGen0bType uint32

func (r *RegisterGen0bType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGen0bType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGen0bType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGen0bType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGen0bType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGen0bFieldUtezShift = 0
	RegisterGen0bFieldUtezMask  = 0x3
)

// GetUtez Action on PWM0B triggered by event TEZ when timer increasing
func (r *RegisterGen0bType) GetUtez() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0bFieldUtezMask) >> RegisterGen0bFieldUtezShift)
}

// SetUtez Action on PWM0B triggered by event TEZ when timer increasing
func (r *RegisterGen0bType) SetUtez(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0bFieldUtezMask)|(uint32(value)<<RegisterGen0bFieldUtezShift))
}

const (
	RegisterGen0bFieldUtepShift = 2
	RegisterGen0bFieldUtepMask  = 0xc
)

// GetUtep Action on PWM0B triggered by event TEP when timer increasing
func (r *RegisterGen0bType) GetUtep() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0bFieldUtepMask) >> RegisterGen0bFieldUtepShift)
}

// SetUtep Action on PWM0B triggered by event TEP when timer increasing
func (r *RegisterGen0bType) SetUtep(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0bFieldUtepMask)|(uint32(value)<<RegisterGen0bFieldUtepShift))
}

const (
	RegisterGen0bFieldUteaShift = 4
	RegisterGen0bFieldUteaMask  = 0x30
)

// GetUtea Action on PWM0B triggered by event TEA when timer increasing
func (r *RegisterGen0bType) GetUtea() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0bFieldUteaMask) >> RegisterGen0bFieldUteaShift)
}

// SetUtea Action on PWM0B triggered by event TEA when timer increasing
func (r *RegisterGen0bType) SetUtea(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0bFieldUteaMask)|(uint32(value)<<RegisterGen0bFieldUteaShift))
}

const (
	RegisterGen0bFieldUtebShift = 6
	RegisterGen0bFieldUtebMask  = 0xc0
)

// GetUteb Action on PWM0B triggered by event TEB when timer increasing
func (r *RegisterGen0bType) GetUteb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0bFieldUtebMask) >> RegisterGen0bFieldUtebShift)
}

// SetUteb Action on PWM0B triggered by event TEB when timer increasing
func (r *RegisterGen0bType) SetUteb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0bFieldUtebMask)|(uint32(value)<<RegisterGen0bFieldUtebShift))
}

const (
	RegisterGen0bFieldUt0Shift = 8
	RegisterGen0bFieldUt0Mask  = 0x300
)

// GetUt0 Action on PWM0B triggered by event_t0 when timer increasing
func (r *RegisterGen0bType) GetUt0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0bFieldUt0Mask) >> RegisterGen0bFieldUt0Shift)
}

// SetUt0 Action on PWM0B triggered by event_t0 when timer increasing
func (r *RegisterGen0bType) SetUt0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0bFieldUt0Mask)|(uint32(value)<<RegisterGen0bFieldUt0Shift))
}

const (
	RegisterGen0bFieldUt1Shift = 10
	RegisterGen0bFieldUt1Mask  = 0xc00
)

// GetUt1 Action on PWM0B triggered by event_t1 when timer increasing
func (r *RegisterGen0bType) GetUt1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0bFieldUt1Mask) >> RegisterGen0bFieldUt1Shift)
}

// SetUt1 Action on PWM0B triggered by event_t1 when timer increasing
func (r *RegisterGen0bType) SetUt1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0bFieldUt1Mask)|(uint32(value)<<RegisterGen0bFieldUt1Shift))
}

const (
	RegisterGen0bFieldDtezShift = 12
	RegisterGen0bFieldDtezMask  = 0x3000
)

// GetDtez Action on PWM0B triggered by event TEZ when timer decreasing
func (r *RegisterGen0bType) GetDtez() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0bFieldDtezMask) >> RegisterGen0bFieldDtezShift)
}

// SetDtez Action on PWM0B triggered by event TEZ when timer decreasing
func (r *RegisterGen0bType) SetDtez(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0bFieldDtezMask)|(uint32(value)<<RegisterGen0bFieldDtezShift))
}

const (
	RegisterGen0bFieldDtepShift = 14
	RegisterGen0bFieldDtepMask  = 0xc000
)

// GetDtep Action on PWM0B triggered by event TEP when timer decreasing
func (r *RegisterGen0bType) GetDtep() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0bFieldDtepMask) >> RegisterGen0bFieldDtepShift)
}

// SetDtep Action on PWM0B triggered by event TEP when timer decreasing
func (r *RegisterGen0bType) SetDtep(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0bFieldDtepMask)|(uint32(value)<<RegisterGen0bFieldDtepShift))
}

const (
	RegisterGen0bFieldDteaShift = 16
	RegisterGen0bFieldDteaMask  = 0x30000
)

// GetDtea Action on PWM0B triggered by event TEA when timer decreasing
func (r *RegisterGen0bType) GetDtea() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0bFieldDteaMask) >> RegisterGen0bFieldDteaShift)
}

// SetDtea Action on PWM0B triggered by event TEA when timer decreasing
func (r *RegisterGen0bType) SetDtea(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0bFieldDteaMask)|(uint32(value)<<RegisterGen0bFieldDteaShift))
}

const (
	RegisterGen0bFieldDtebShift = 18
	RegisterGen0bFieldDtebMask  = 0xc0000
)

// GetDteb Action on PWM0B triggered by event TEB when timer decreasing
func (r *RegisterGen0bType) GetDteb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0bFieldDtebMask) >> RegisterGen0bFieldDtebShift)
}

// SetDteb Action on PWM0B triggered by event TEB when timer decreasing
func (r *RegisterGen0bType) SetDteb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0bFieldDtebMask)|(uint32(value)<<RegisterGen0bFieldDtebShift))
}

const (
	RegisterGen0bFieldDt0Shift = 20
	RegisterGen0bFieldDt0Mask  = 0x300000
)

// GetDt0 Action on PWM0B triggered by event_t0 when timer decreasing
func (r *RegisterGen0bType) GetDt0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0bFieldDt0Mask) >> RegisterGen0bFieldDt0Shift)
}

// SetDt0 Action on PWM0B triggered by event_t0 when timer decreasing
func (r *RegisterGen0bType) SetDt0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0bFieldDt0Mask)|(uint32(value)<<RegisterGen0bFieldDt0Shift))
}

const (
	RegisterGen0bFieldDt1Shift = 22
	RegisterGen0bFieldDt1Mask  = 0xc00000
)

// GetDt1 Action on PWM0B triggered by event_t1 when timer decreasing. 0: no change, 1: low, 2: high, 3: toggle
func (r *RegisterGen0bType) GetDt1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0bFieldDt1Mask) >> RegisterGen0bFieldDt1Shift)
}

// SetDt1 Action on PWM0B triggered by event_t1 when timer decreasing. 0: no change, 1: low, 2: high, 3: toggle
func (r *RegisterGen0bType) SetDt1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0bFieldDt1Mask)|(uint32(value)<<RegisterGen0bFieldDt1Shift))
}

// RegisterDb0cfgType dead time type selection and configuration
type RegisterDb0cfgType uint32

func (r *RegisterDb0cfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDb0cfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDb0cfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDb0cfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDb0cfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDb0cfgFieldDb0fedupmethodShift = 0
	RegisterDb0cfgFieldDb0fedupmethodMask  = 0xf
)

// GetDb0fedupmethod Update method for FED (falling edge delay) active register. 0: immediate, bit0: tez, bit1: tep, bit2: sync, bit3: freeze
func (r *RegisterDb0cfgType) GetDb0fedupmethod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDb0cfgFieldDb0fedupmethodMask) >> RegisterDb0cfgFieldDb0fedupmethodShift)
}

// SetDb0fedupmethod Update method for FED (falling edge delay) active register. 0: immediate, bit0: tez, bit1: tep, bit2: sync, bit3: freeze
func (r *RegisterDb0cfgType) SetDb0fedupmethod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDb0cfgFieldDb0fedupmethodMask)|(uint32(value)<<RegisterDb0cfgFieldDb0fedupmethodShift))
}

const (
	RegisterDb0cfgFieldDb0redupmethodShift = 4
	RegisterDb0cfgFieldDb0redupmethodMask  = 0xf0
)

// GetDb0redupmethod Update method for RED (rising edge delay) active register. 0: immediate, bit0: tez, bit1: tep, bit2: sync, bit3: freeze
func (r *RegisterDb0cfgType) GetDb0redupmethod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDb0cfgFieldDb0redupmethodMask) >> RegisterDb0cfgFieldDb0redupmethodShift)
}

// SetDb0redupmethod Update method for RED (rising edge delay) active register. 0: immediate, bit0: tez, bit1: tep, bit2: sync, bit3: freeze
func (r *RegisterDb0cfgType) SetDb0redupmethod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDb0cfgFieldDb0redupmethodMask)|(uint32(value)<<RegisterDb0cfgFieldDb0redupmethodShift))
}

const (
	RegisterDb0cfgFieldDb0debmodeShift = 8
	RegisterDb0cfgFieldDb0debmodeMask  = 0x100
)

// GetDb0debmode S8 in documentation, dual-edge B mode, 0: fed/red take effect on different path separately, 1: fed/red take effect on B path, A out is in bypass or dulpB mode
func (r *RegisterDb0cfgType) GetDb0debmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDb0cfgFieldDb0debmodeMask) != 0
}

// SetDb0debmode S8 in documentation, dual-edge B mode, 0: fed/red take effect on different path separately, 1: fed/red take effect on B path, A out is in bypass or dulpB mode
func (r *RegisterDb0cfgType) SetDb0debmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDb0cfgFieldDb0debmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDb0cfgFieldDb0debmodeMask)
	}
}

const (
	RegisterDb0cfgFieldDb0aoutswapShift = 9
	RegisterDb0cfgFieldDb0aoutswapMask  = 0x200
)

// GetDb0aoutswap S6 in documentation
func (r *RegisterDb0cfgType) GetDb0aoutswap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDb0cfgFieldDb0aoutswapMask) != 0
}

// SetDb0aoutswap S6 in documentation
func (r *RegisterDb0cfgType) SetDb0aoutswap(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDb0cfgFieldDb0aoutswapMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDb0cfgFieldDb0aoutswapMask)
	}
}

const (
	RegisterDb0cfgFieldDb0boutswapShift = 10
	RegisterDb0cfgFieldDb0boutswapMask  = 0x400
)

// GetDb0boutswap S7 in documentation
func (r *RegisterDb0cfgType) GetDb0boutswap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDb0cfgFieldDb0boutswapMask) != 0
}

// SetDb0boutswap S7 in documentation
func (r *RegisterDb0cfgType) SetDb0boutswap(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDb0cfgFieldDb0boutswapMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDb0cfgFieldDb0boutswapMask)
	}
}

const (
	RegisterDb0cfgFieldDb0redinselShift = 11
	RegisterDb0cfgFieldDb0redinselMask  = 0x800
)

// GetDb0redinsel S4 in documentation
func (r *RegisterDb0cfgType) GetDb0redinsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDb0cfgFieldDb0redinselMask) != 0
}

// SetDb0redinsel S4 in documentation
func (r *RegisterDb0cfgType) SetDb0redinsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDb0cfgFieldDb0redinselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDb0cfgFieldDb0redinselMask)
	}
}

const (
	RegisterDb0cfgFieldDb0fedinselShift = 12
	RegisterDb0cfgFieldDb0fedinselMask  = 0x1000
)

// GetDb0fedinsel S5 in documentation
func (r *RegisterDb0cfgType) GetDb0fedinsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDb0cfgFieldDb0fedinselMask) != 0
}

// SetDb0fedinsel S5 in documentation
func (r *RegisterDb0cfgType) SetDb0fedinsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDb0cfgFieldDb0fedinselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDb0cfgFieldDb0fedinselMask)
	}
}

const (
	RegisterDb0cfgFieldDb0redoutinvertShift = 13
	RegisterDb0cfgFieldDb0redoutinvertMask  = 0x2000
)

// GetDb0redoutinvert S2 in documentation
func (r *RegisterDb0cfgType) GetDb0redoutinvert() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDb0cfgFieldDb0redoutinvertMask) != 0
}

// SetDb0redoutinvert S2 in documentation
func (r *RegisterDb0cfgType) SetDb0redoutinvert(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDb0cfgFieldDb0redoutinvertMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDb0cfgFieldDb0redoutinvertMask)
	}
}

const (
	RegisterDb0cfgFieldDb0fedoutinvertShift = 14
	RegisterDb0cfgFieldDb0fedoutinvertMask  = 0x4000
)

// GetDb0fedoutinvert S3 in documentation
func (r *RegisterDb0cfgType) GetDb0fedoutinvert() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDb0cfgFieldDb0fedoutinvertMask) != 0
}

// SetDb0fedoutinvert S3 in documentation
func (r *RegisterDb0cfgType) SetDb0fedoutinvert(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDb0cfgFieldDb0fedoutinvertMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDb0cfgFieldDb0fedoutinvertMask)
	}
}

const (
	RegisterDb0cfgFieldDb0aoutbypassShift = 15
	RegisterDb0cfgFieldDb0aoutbypassMask  = 0x8000
)

// GetDb0aoutbypass S1 in documentation
func (r *RegisterDb0cfgType) GetDb0aoutbypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDb0cfgFieldDb0aoutbypassMask) != 0
}

// SetDb0aoutbypass S1 in documentation
func (r *RegisterDb0cfgType) SetDb0aoutbypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDb0cfgFieldDb0aoutbypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDb0cfgFieldDb0aoutbypassMask)
	}
}

const (
	RegisterDb0cfgFieldDb0boutbypassShift = 16
	RegisterDb0cfgFieldDb0boutbypassMask  = 0x10000
)

// GetDb0boutbypass S0 in documentation
func (r *RegisterDb0cfgType) GetDb0boutbypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDb0cfgFieldDb0boutbypassMask) != 0
}

// SetDb0boutbypass S0 in documentation
func (r *RegisterDb0cfgType) SetDb0boutbypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDb0cfgFieldDb0boutbypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDb0cfgFieldDb0boutbypassMask)
	}
}

const (
	RegisterDb0cfgFieldDb0clkselShift = 17
	RegisterDb0cfgFieldDb0clkselMask  = 0x20000
)

// GetDb0clksel Dead time generator 0 clock selection. 0: PWM_clk, 1: PT_clk
func (r *RegisterDb0cfgType) GetDb0clksel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDb0cfgFieldDb0clkselMask) != 0
}

// SetDb0clksel Dead time generator 0 clock selection. 0: PWM_clk, 1: PT_clk
func (r *RegisterDb0cfgType) SetDb0clksel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDb0cfgFieldDb0clkselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDb0cfgFieldDb0clkselMask)
	}
}

// RegisterDb0fedcfgType Shadow register for falling edge delay (FED).
type RegisterDb0fedcfgType uint32

func (r *RegisterDb0fedcfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDb0fedcfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDb0fedcfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDb0fedcfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDb0fedcfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDb0fedcfgFieldDb0fedShift = 0
	RegisterDb0fedcfgFieldDb0fedMask  = 0xffff
)

// GetDb0fed Shadow register for FED
func (r *RegisterDb0fedcfgType) GetDb0fed() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDb0fedcfgFieldDb0fedMask) >> RegisterDb0fedcfgFieldDb0fedShift)
}

// SetDb0fed Shadow register for FED
func (r *RegisterDb0fedcfgType) SetDb0fed(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDb0fedcfgFieldDb0fedMask)|(uint32(value)<<RegisterDb0fedcfgFieldDb0fedShift))
}

// RegisterDb0redcfgType Shadow register for rising edge delay (RED).
type RegisterDb0redcfgType uint32

func (r *RegisterDb0redcfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDb0redcfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDb0redcfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDb0redcfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDb0redcfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDb0redcfgFieldDb0redShift = 0
	RegisterDb0redcfgFieldDb0redMask  = 0xffff
)

// GetDb0red Shadow register for RED
func (r *RegisterDb0redcfgType) GetDb0red() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDb0redcfgFieldDb0redMask) >> RegisterDb0redcfgFieldDb0redShift)
}

// SetDb0red Shadow register for RED
func (r *RegisterDb0redcfgType) SetDb0red(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDb0redcfgFieldDb0redMask)|(uint32(value)<<RegisterDb0redcfgFieldDb0redShift))
}

// RegisterChopper0cfgType Carrier enable and configuratoin
type RegisterChopper0cfgType uint32

func (r *RegisterChopper0cfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterChopper0cfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterChopper0cfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterChopper0cfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterChopper0cfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterChopper0cfgFieldChopper0enShift = 0
	RegisterChopper0cfgFieldChopper0enMask  = 0x1
)

// GetChopper0en When set, carrier0 function is enabled. When cleared, carrier0 is bypassed
func (r *RegisterChopper0cfgType) GetChopper0en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChopper0cfgFieldChopper0enMask) != 0
}

// SetChopper0en When set, carrier0 function is enabled. When cleared, carrier0 is bypassed
func (r *RegisterChopper0cfgType) SetChopper0en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChopper0cfgFieldChopper0enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChopper0cfgFieldChopper0enMask)
	}
}

const (
	RegisterChopper0cfgFieldChopper0prescaleShift = 1
	RegisterChopper0cfgFieldChopper0prescaleMask  = 0x1e
)

// GetChopper0prescale PWM carrier0 clock (PC_clk) prescale value. Period of PC_clk = period of PWM_clk * (PWM_CARRIER0_PRESCALE + 1)
func (r *RegisterChopper0cfgType) GetChopper0prescale() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterChopper0cfgFieldChopper0prescaleMask) >> RegisterChopper0cfgFieldChopper0prescaleShift)
}

// SetChopper0prescale PWM carrier0 clock (PC_clk) prescale value. Period of PC_clk = period of PWM_clk * (PWM_CARRIER0_PRESCALE + 1)
func (r *RegisterChopper0cfgType) SetChopper0prescale(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChopper0cfgFieldChopper0prescaleMask)|(uint32(value)<<RegisterChopper0cfgFieldChopper0prescaleShift))
}

const (
	RegisterChopper0cfgFieldChopper0dutyShift = 5
	RegisterChopper0cfgFieldChopper0dutyMask  = 0xe0
)

// GetChopper0duty carrier duty selection. Duty = PWM_CARRIER0_DUTY / 8
func (r *RegisterChopper0cfgType) GetChopper0duty() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterChopper0cfgFieldChopper0dutyMask) >> RegisterChopper0cfgFieldChopper0dutyShift)
}

// SetChopper0duty carrier duty selection. Duty = PWM_CARRIER0_DUTY / 8
func (r *RegisterChopper0cfgType) SetChopper0duty(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChopper0cfgFieldChopper0dutyMask)|(uint32(value)<<RegisterChopper0cfgFieldChopper0dutyShift))
}

const (
	RegisterChopper0cfgFieldChopper0oshtwthShift = 8
	RegisterChopper0cfgFieldChopper0oshtwthMask  = 0xf00
)

// GetChopper0oshtwth width of the fist pulse in number of periods of the carrier
func (r *RegisterChopper0cfgType) GetChopper0oshtwth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterChopper0cfgFieldChopper0oshtwthMask) >> RegisterChopper0cfgFieldChopper0oshtwthShift)
}

// SetChopper0oshtwth width of the fist pulse in number of periods of the carrier
func (r *RegisterChopper0cfgType) SetChopper0oshtwth(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChopper0cfgFieldChopper0oshtwthMask)|(uint32(value)<<RegisterChopper0cfgFieldChopper0oshtwthShift))
}

const (
	RegisterChopper0cfgFieldChopper0outinvertShift = 12
	RegisterChopper0cfgFieldChopper0outinvertMask  = 0x1000
)

// GetChopper0outinvert when set, invert the output of PWM0A and PWM0B for this submodule
func (r *RegisterChopper0cfgType) GetChopper0outinvert() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChopper0cfgFieldChopper0outinvertMask) != 0
}

// SetChopper0outinvert when set, invert the output of PWM0A and PWM0B for this submodule
func (r *RegisterChopper0cfgType) SetChopper0outinvert(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChopper0cfgFieldChopper0outinvertMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChopper0cfgFieldChopper0outinvertMask)
	}
}

const (
	RegisterChopper0cfgFieldChopper0ininvertShift = 13
	RegisterChopper0cfgFieldChopper0ininvertMask  = 0x2000
)

// GetChopper0ininvert when set, invert the input of PWM0A and PWM0B for this submodule
func (r *RegisterChopper0cfgType) GetChopper0ininvert() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChopper0cfgFieldChopper0ininvertMask) != 0
}

// SetChopper0ininvert when set, invert the input of PWM0A and PWM0B for this submodule
func (r *RegisterChopper0cfgType) SetChopper0ininvert(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChopper0cfgFieldChopper0ininvertMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChopper0cfgFieldChopper0ininvertMask)
	}
}

// RegisterTz0cfg0Type Actions on PWM0A and PWM0B trip events
type RegisterTz0cfg0Type uint32

func (r *RegisterTz0cfg0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTz0cfg0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTz0cfg0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTz0cfg0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTz0cfg0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTz0cfg0FieldTz0swcbcShift = 0
	RegisterTz0cfg0FieldTz0swcbcMask  = 0x1
)

// GetTz0swcbc Enable register for software force cycle-by-cycle mode action. 0: disable, 1: enable
func (r *RegisterTz0cfg0Type) GetTz0swcbc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTz0cfg0FieldTz0swcbcMask) != 0
}

// SetTz0swcbc Enable register for software force cycle-by-cycle mode action. 0: disable, 1: enable
func (r *RegisterTz0cfg0Type) SetTz0swcbc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTz0cfg0FieldTz0swcbcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTz0cfg0FieldTz0swcbcMask)
	}
}

const (
	RegisterTz0cfg0FieldTz0f2cbcShift = 1
	RegisterTz0cfg0FieldTz0f2cbcMask  = 0x2
)

// GetTz0f2cbc event_f2 will trigger cycle-by-cycle mode action. 0: disable, 1: enable
func (r *RegisterTz0cfg0Type) GetTz0f2cbc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTz0cfg0FieldTz0f2cbcMask) != 0
}

// SetTz0f2cbc event_f2 will trigger cycle-by-cycle mode action. 0: disable, 1: enable
func (r *RegisterTz0cfg0Type) SetTz0f2cbc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTz0cfg0FieldTz0f2cbcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTz0cfg0FieldTz0f2cbcMask)
	}
}

const (
	RegisterTz0cfg0FieldTz0f1cbcShift = 2
	RegisterTz0cfg0FieldTz0f1cbcMask  = 0x4
)

// GetTz0f1cbc event_f1 will trigger cycle-by-cycle mode action. 0: disable, 1: enable
func (r *RegisterTz0cfg0Type) GetTz0f1cbc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTz0cfg0FieldTz0f1cbcMask) != 0
}

// SetTz0f1cbc event_f1 will trigger cycle-by-cycle mode action. 0: disable, 1: enable
func (r *RegisterTz0cfg0Type) SetTz0f1cbc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTz0cfg0FieldTz0f1cbcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTz0cfg0FieldTz0f1cbcMask)
	}
}

const (
	RegisterTz0cfg0FieldTz0f0cbcShift = 3
	RegisterTz0cfg0FieldTz0f0cbcMask  = 0x8
)

// GetTz0f0cbc event_f0 will trigger cycle-by-cycle mode action. 0: disable, 1: enable
func (r *RegisterTz0cfg0Type) GetTz0f0cbc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTz0cfg0FieldTz0f0cbcMask) != 0
}

// SetTz0f0cbc event_f0 will trigger cycle-by-cycle mode action. 0: disable, 1: enable
func (r *RegisterTz0cfg0Type) SetTz0f0cbc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTz0cfg0FieldTz0f0cbcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTz0cfg0FieldTz0f0cbcMask)
	}
}

const (
	RegisterTz0cfg0FieldTz0swostShift = 4
	RegisterTz0cfg0FieldTz0swostMask  = 0x10
)

// GetTz0swost Enable register for software force one-shot mode action. 0: disable, 1: enable
func (r *RegisterTz0cfg0Type) GetTz0swost() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTz0cfg0FieldTz0swostMask) != 0
}

// SetTz0swost Enable register for software force one-shot mode action. 0: disable, 1: enable
func (r *RegisterTz0cfg0Type) SetTz0swost(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTz0cfg0FieldTz0swostMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTz0cfg0FieldTz0swostMask)
	}
}

const (
	RegisterTz0cfg0FieldTz0f2ostShift = 5
	RegisterTz0cfg0FieldTz0f2ostMask  = 0x20
)

// GetTz0f2ost event_f2 will trigger one-shot mode action. 0: disable, 1: enable
func (r *RegisterTz0cfg0Type) GetTz0f2ost() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTz0cfg0FieldTz0f2ostMask) != 0
}

// SetTz0f2ost event_f2 will trigger one-shot mode action. 0: disable, 1: enable
func (r *RegisterTz0cfg0Type) SetTz0f2ost(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTz0cfg0FieldTz0f2ostMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTz0cfg0FieldTz0f2ostMask)
	}
}

const (
	RegisterTz0cfg0FieldTz0f1ostShift = 6
	RegisterTz0cfg0FieldTz0f1ostMask  = 0x40
)

// GetTz0f1ost event_f1 will trigger one-shot mode action. 0: disable, 1: enable
func (r *RegisterTz0cfg0Type) GetTz0f1ost() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTz0cfg0FieldTz0f1ostMask) != 0
}

// SetTz0f1ost event_f1 will trigger one-shot mode action. 0: disable, 1: enable
func (r *RegisterTz0cfg0Type) SetTz0f1ost(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTz0cfg0FieldTz0f1ostMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTz0cfg0FieldTz0f1ostMask)
	}
}

const (
	RegisterTz0cfg0FieldTz0f0ostShift = 7
	RegisterTz0cfg0FieldTz0f0ostMask  = 0x80
)

// GetTz0f0ost event_f0 will trigger one-shot mode action. 0: disable, 1: enable
func (r *RegisterTz0cfg0Type) GetTz0f0ost() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTz0cfg0FieldTz0f0ostMask) != 0
}

// SetTz0f0ost event_f0 will trigger one-shot mode action. 0: disable, 1: enable
func (r *RegisterTz0cfg0Type) SetTz0f0ost(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTz0cfg0FieldTz0f0ostMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTz0cfg0FieldTz0f0ostMask)
	}
}

const (
	RegisterTz0cfg0FieldTz0acbcdShift = 8
	RegisterTz0cfg0FieldTz0acbcdMask  = 0x300
)

// GetTz0acbcd Cycle-by-cycle mode action on PWM0A when fault event occurs and timer is decreasing. 0: do nothing, 1: force lo, 2: force hi, 3: toggle
func (r *RegisterTz0cfg0Type) GetTz0acbcd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTz0cfg0FieldTz0acbcdMask) >> RegisterTz0cfg0FieldTz0acbcdShift)
}

// SetTz0acbcd Cycle-by-cycle mode action on PWM0A when fault event occurs and timer is decreasing. 0: do nothing, 1: force lo, 2: force hi, 3: toggle
func (r *RegisterTz0cfg0Type) SetTz0acbcd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTz0cfg0FieldTz0acbcdMask)|(uint32(value)<<RegisterTz0cfg0FieldTz0acbcdShift))
}

const (
	RegisterTz0cfg0FieldTz0acbcuShift = 10
	RegisterTz0cfg0FieldTz0acbcuMask  = 0xc00
)

// GetTz0acbcu Cycle-by-cycle mode action on PWM0A when fault event occurs and timer is increasing. 0: do nothing, 1: force lo, 2: force hi, 3: toggle
func (r *RegisterTz0cfg0Type) GetTz0acbcu() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTz0cfg0FieldTz0acbcuMask) >> RegisterTz0cfg0FieldTz0acbcuShift)
}

// SetTz0acbcu Cycle-by-cycle mode action on PWM0A when fault event occurs and timer is increasing. 0: do nothing, 1: force lo, 2: force hi, 3: toggle
func (r *RegisterTz0cfg0Type) SetTz0acbcu(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTz0cfg0FieldTz0acbcuMask)|(uint32(value)<<RegisterTz0cfg0FieldTz0acbcuShift))
}

const (
	RegisterTz0cfg0FieldTz0aostdShift = 12
	RegisterTz0cfg0FieldTz0aostdMask  = 0x3000
)

// GetTz0aostd One-shot mode action on PWM0A when fault event occurs and timer is decreasing. 0: do nothing, 1: force lo, 2: force hi, 3: toggle
func (r *RegisterTz0cfg0Type) GetTz0aostd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTz0cfg0FieldTz0aostdMask) >> RegisterTz0cfg0FieldTz0aostdShift)
}

// SetTz0aostd One-shot mode action on PWM0A when fault event occurs and timer is decreasing. 0: do nothing, 1: force lo, 2: force hi, 3: toggle
func (r *RegisterTz0cfg0Type) SetTz0aostd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTz0cfg0FieldTz0aostdMask)|(uint32(value)<<RegisterTz0cfg0FieldTz0aostdShift))
}

const (
	RegisterTz0cfg0FieldTz0aostuShift = 14
	RegisterTz0cfg0FieldTz0aostuMask  = 0xc000
)

// GetTz0aostu One-shot mode action on PWM0A when fault event occurs and timer is increasing. 0: do nothing, 1: force lo, 2: force hi, 3: toggle
func (r *RegisterTz0cfg0Type) GetTz0aostu() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTz0cfg0FieldTz0aostuMask) >> RegisterTz0cfg0FieldTz0aostuShift)
}

// SetTz0aostu One-shot mode action on PWM0A when fault event occurs and timer is increasing. 0: do nothing, 1: force lo, 2: force hi, 3: toggle
func (r *RegisterTz0cfg0Type) SetTz0aostu(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTz0cfg0FieldTz0aostuMask)|(uint32(value)<<RegisterTz0cfg0FieldTz0aostuShift))
}

const (
	RegisterTz0cfg0FieldTz0bcbcdShift = 16
	RegisterTz0cfg0FieldTz0bcbcdMask  = 0x30000
)

// GetTz0bcbcd Cycle-by-cycle mode action on PWM0B when fault event occurs and timer is decreasing. 0: do nothing, 1: force lo, 2: force hi, 3: toggle
func (r *RegisterTz0cfg0Type) GetTz0bcbcd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTz0cfg0FieldTz0bcbcdMask) >> RegisterTz0cfg0FieldTz0bcbcdShift)
}

// SetTz0bcbcd Cycle-by-cycle mode action on PWM0B when fault event occurs and timer is decreasing. 0: do nothing, 1: force lo, 2: force hi, 3: toggle
func (r *RegisterTz0cfg0Type) SetTz0bcbcd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTz0cfg0FieldTz0bcbcdMask)|(uint32(value)<<RegisterTz0cfg0FieldTz0bcbcdShift))
}

const (
	RegisterTz0cfg0FieldTz0bcbcuShift = 18
	RegisterTz0cfg0FieldTz0bcbcuMask  = 0xc0000
)

// GetTz0bcbcu Cycle-by-cycle mode action on PWM0B when fault event occurs and timer is increasing. 0: do nothing, 1: force lo, 2: force hi, 3: toggle
func (r *RegisterTz0cfg0Type) GetTz0bcbcu() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTz0cfg0FieldTz0bcbcuMask) >> RegisterTz0cfg0FieldTz0bcbcuShift)
}

// SetTz0bcbcu Cycle-by-cycle mode action on PWM0B when fault event occurs and timer is increasing. 0: do nothing, 1: force lo, 2: force hi, 3: toggle
func (r *RegisterTz0cfg0Type) SetTz0bcbcu(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTz0cfg0FieldTz0bcbcuMask)|(uint32(value)<<RegisterTz0cfg0FieldTz0bcbcuShift))
}

const (
	RegisterTz0cfg0FieldTz0bostdShift = 20
	RegisterTz0cfg0FieldTz0bostdMask  = 0x300000
)

// GetTz0bostd One-shot mode action on PWM0B when fault event occurs and timer is decreasing. 0: do nothing, 1: force lo, 2: force hi, 3: toggle
func (r *RegisterTz0cfg0Type) GetTz0bostd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTz0cfg0FieldTz0bostdMask) >> RegisterTz0cfg0FieldTz0bostdShift)
}

// SetTz0bostd One-shot mode action on PWM0B when fault event occurs and timer is decreasing. 0: do nothing, 1: force lo, 2: force hi, 3: toggle
func (r *RegisterTz0cfg0Type) SetTz0bostd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTz0cfg0FieldTz0bostdMask)|(uint32(value)<<RegisterTz0cfg0FieldTz0bostdShift))
}

const (
	RegisterTz0cfg0FieldTz0bostuShift = 22
	RegisterTz0cfg0FieldTz0bostuMask  = 0xc00000
)

// GetTz0bostu One-shot mode action on PWM0B when fault event occurs and timer is increasing. 0: do nothing, 1: force lo, 2: force hi, 3: toggle
func (r *RegisterTz0cfg0Type) GetTz0bostu() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTz0cfg0FieldTz0bostuMask) >> RegisterTz0cfg0FieldTz0bostuShift)
}

// SetTz0bostu One-shot mode action on PWM0B when fault event occurs and timer is increasing. 0: do nothing, 1: force lo, 2: force hi, 3: toggle
func (r *RegisterTz0cfg0Type) SetTz0bostu(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTz0cfg0FieldTz0bostuMask)|(uint32(value)<<RegisterTz0cfg0FieldTz0bostuShift))
}

// RegisterTz0cfg1Type Software triggers for fault handler actions
type RegisterTz0cfg1Type uint32

func (r *RegisterTz0cfg1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTz0cfg1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTz0cfg1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTz0cfg1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTz0cfg1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTz0cfg1FieldTz0clrostShift = 0
	RegisterTz0cfg1FieldTz0clrostMask  = 0x1
)

// GetTz0clrost a rising edge will clear on going one-shot mode action
func (r *RegisterTz0cfg1Type) GetTz0clrost() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTz0cfg1FieldTz0clrostMask) != 0
}

// SetTz0clrost a rising edge will clear on going one-shot mode action
func (r *RegisterTz0cfg1Type) SetTz0clrost(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTz0cfg1FieldTz0clrostMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTz0cfg1FieldTz0clrostMask)
	}
}

const (
	RegisterTz0cfg1FieldTz0cbcpulseShift = 1
	RegisterTz0cfg1FieldTz0cbcpulseMask  = 0x6
)

// GetTz0cbcpulse cycle-by-cycle mode action refresh moment selection. Bit0: TEZ, bit1:TEP
func (r *RegisterTz0cfg1Type) GetTz0cbcpulse() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTz0cfg1FieldTz0cbcpulseMask) >> RegisterTz0cfg1FieldTz0cbcpulseShift)
}

// SetTz0cbcpulse cycle-by-cycle mode action refresh moment selection. Bit0: TEZ, bit1:TEP
func (r *RegisterTz0cfg1Type) SetTz0cbcpulse(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTz0cfg1FieldTz0cbcpulseMask)|(uint32(value)<<RegisterTz0cfg1FieldTz0cbcpulseShift))
}

const (
	RegisterTz0cfg1FieldTz0forcecbcShift = 3
	RegisterTz0cfg1FieldTz0forcecbcMask  = 0x8
)

// GetTz0forcecbc a toggle trigger a cycle-by-cycle mode action
func (r *RegisterTz0cfg1Type) GetTz0forcecbc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTz0cfg1FieldTz0forcecbcMask) != 0
}

// SetTz0forcecbc a toggle trigger a cycle-by-cycle mode action
func (r *RegisterTz0cfg1Type) SetTz0forcecbc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTz0cfg1FieldTz0forcecbcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTz0cfg1FieldTz0forcecbcMask)
	}
}

const (
	RegisterTz0cfg1FieldTz0forceostShift = 4
	RegisterTz0cfg1FieldTz0forceostMask  = 0x10
)

// GetTz0forceost a toggle (software negate its value) triggers a one-shot mode action
func (r *RegisterTz0cfg1Type) GetTz0forceost() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTz0cfg1FieldTz0forceostMask) != 0
}

// SetTz0forceost a toggle (software negate its value) triggers a one-shot mode action
func (r *RegisterTz0cfg1Type) SetTz0forceost(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTz0cfg1FieldTz0forceostMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTz0cfg1FieldTz0forceostMask)
	}
}

// RegisterTz0statusType Status of fault events.
type RegisterTz0statusType uint32

func (r *RegisterTz0statusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTz0statusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTz0statusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTz0statusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTz0statusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTz0statusFieldTz0cbconShift = 0
	RegisterTz0statusFieldTz0cbconMask  = 0x1
)

// GetTz0cbcon Set and reset by hardware. If set, a cycle-by-cycle mode action is on going
func (r *RegisterTz0statusType) GetTz0cbcon() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTz0statusFieldTz0cbconMask) != 0
}

const (
	RegisterTz0statusFieldTz0ostonShift = 1
	RegisterTz0statusFieldTz0ostonMask  = 0x2
)

// GetTz0oston Set and reset by hardware. If set, an one-shot mode action is on going
func (r *RegisterTz0statusType) GetTz0oston() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTz0statusFieldTz0ostonMask) != 0
}

// RegisterCmpr1cfgType Transfer status and update method for time stamp registers A and B
type RegisterCmpr1cfgType uint32

func (r *RegisterCmpr1cfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCmpr1cfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCmpr1cfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCmpr1cfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCmpr1cfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCmpr1cfgFieldCmpr1aupmethodShift = 0
	RegisterCmpr1cfgFieldCmpr1aupmethodMask  = 0xf
)

// GetCmpr1aupmethod Update method for PWM generator 1 time stamp A's active register. When all bits are set to 0: immediately, when bit0 is set to 1: TEZ, when bit1 is set to 1: TEP,when bit2 is set to 1: sync, when bit3 is set to 1: disable the update.
func (r *RegisterCmpr1cfgType) GetCmpr1aupmethod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCmpr1cfgFieldCmpr1aupmethodMask) >> RegisterCmpr1cfgFieldCmpr1aupmethodShift)
}

// SetCmpr1aupmethod Update method for PWM generator 1 time stamp A's active register. When all bits are set to 0: immediately, when bit0 is set to 1: TEZ, when bit1 is set to 1: TEP,when bit2 is set to 1: sync, when bit3 is set to 1: disable the update.
func (r *RegisterCmpr1cfgType) SetCmpr1aupmethod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCmpr1cfgFieldCmpr1aupmethodMask)|(uint32(value)<<RegisterCmpr1cfgFieldCmpr1aupmethodShift))
}

const (
	RegisterCmpr1cfgFieldCmpr1bupmethodShift = 4
	RegisterCmpr1cfgFieldCmpr1bupmethodMask  = 0xf0
)

// GetCmpr1bupmethod Update method for PWM generator 1 time stamp B's active register. When all bits are set to 0: immediately, when bit0 is set to 1: TEZ, when bit1 is set to 1: TEP,when bit2 is set to 1: sync, when bit3 is set to 1: disable the update.
func (r *RegisterCmpr1cfgType) GetCmpr1bupmethod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCmpr1cfgFieldCmpr1bupmethodMask) >> RegisterCmpr1cfgFieldCmpr1bupmethodShift)
}

// SetCmpr1bupmethod Update method for PWM generator 1 time stamp B's active register. When all bits are set to 0: immediately, when bit0 is set to 1: TEZ, when bit1 is set to 1: TEP,when bit2 is set to 1: sync, when bit3 is set to 1: disable the update.
func (r *RegisterCmpr1cfgType) SetCmpr1bupmethod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCmpr1cfgFieldCmpr1bupmethodMask)|(uint32(value)<<RegisterCmpr1cfgFieldCmpr1bupmethodShift))
}

const (
	RegisterCmpr1cfgFieldCmpr1ashdwfullShift = 8
	RegisterCmpr1cfgFieldCmpr1ashdwfullMask  = 0x100
)

// GetCmpr1ashdwfull Set and reset by hardware. If set, PWM generator 1 time stamp A's shadow reg is filled and waiting to be transferred to A's active reg. If cleared, A's active reg has been updated with shadow register latest value
func (r *RegisterCmpr1cfgType) GetCmpr1ashdwfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmpr1cfgFieldCmpr1ashdwfullMask) != 0
}

// SetCmpr1ashdwfull Set and reset by hardware. If set, PWM generator 1 time stamp A's shadow reg is filled and waiting to be transferred to A's active reg. If cleared, A's active reg has been updated with shadow register latest value
func (r *RegisterCmpr1cfgType) SetCmpr1ashdwfull(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCmpr1cfgFieldCmpr1ashdwfullMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCmpr1cfgFieldCmpr1ashdwfullMask)
	}
}

const (
	RegisterCmpr1cfgFieldCmpr1bshdwfullShift = 9
	RegisterCmpr1cfgFieldCmpr1bshdwfullMask  = 0x200
)

// GetCmpr1bshdwfull Set and reset by hardware. If set, PWM generator 1 time stamp B's shadow reg is filled and waiting to be transferred to B's active reg. If cleared, B's active reg has been updated with shadow register latest value
func (r *RegisterCmpr1cfgType) GetCmpr1bshdwfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmpr1cfgFieldCmpr1bshdwfullMask) != 0
}

// SetCmpr1bshdwfull Set and reset by hardware. If set, PWM generator 1 time stamp B's shadow reg is filled and waiting to be transferred to B's active reg. If cleared, B's active reg has been updated with shadow register latest value
func (r *RegisterCmpr1cfgType) SetCmpr1bshdwfull(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCmpr1cfgFieldCmpr1bshdwfullMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCmpr1cfgFieldCmpr1bshdwfullMask)
	}
}

// RegisterCmpr1value0Type Shadow register for register A.
type RegisterCmpr1value0Type uint32

func (r *RegisterCmpr1value0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCmpr1value0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCmpr1value0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCmpr1value0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCmpr1value0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCmpr1value0FieldCmpr1aShift = 0
	RegisterCmpr1value0FieldCmpr1aMask  = 0xffff
)

// GetCmpr1a PWM generator 1 time stamp A's shadow register
func (r *RegisterCmpr1value0Type) GetCmpr1a() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCmpr1value0FieldCmpr1aMask) >> RegisterCmpr1value0FieldCmpr1aShift)
}

// SetCmpr1a PWM generator 1 time stamp A's shadow register
func (r *RegisterCmpr1value0Type) SetCmpr1a(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCmpr1value0FieldCmpr1aMask)|(uint32(value)<<RegisterCmpr1value0FieldCmpr1aShift))
}

// RegisterCmpr1value1Type Shadow register for register B.
type RegisterCmpr1value1Type uint32

func (r *RegisterCmpr1value1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCmpr1value1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCmpr1value1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCmpr1value1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCmpr1value1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCmpr1value1FieldCmpr1bShift = 0
	RegisterCmpr1value1FieldCmpr1bMask  = 0xffff
)

// GetCmpr1b PWM generator 1 time stamp B's shadow register
func (r *RegisterCmpr1value1Type) GetCmpr1b() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCmpr1value1FieldCmpr1bMask) >> RegisterCmpr1value1FieldCmpr1bShift)
}

// SetCmpr1b PWM generator 1 time stamp B's shadow register
func (r *RegisterCmpr1value1Type) SetCmpr1b(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCmpr1value1FieldCmpr1bMask)|(uint32(value)<<RegisterCmpr1value1FieldCmpr1bShift))
}

// RegisterGen1cfg0Type Fault event T0 and T1 handling
type RegisterGen1cfg0Type uint32

func (r *RegisterGen1cfg0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGen1cfg0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGen1cfg0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGen1cfg0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGen1cfg0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGen1cfg0FieldGen1cfgupmethodShift = 0
	RegisterGen1cfg0FieldGen1cfgupmethodMask  = 0xf
)

// GetGen1cfgupmethod Update method for PWM generator 1's active register of configuration. When all bits are set to 0: immediately, when bit0 is set to 1: TEZ, when bit1 is set to 1:
func (r *RegisterGen1cfg0Type) GetGen1cfgupmethod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1cfg0FieldGen1cfgupmethodMask) >> RegisterGen1cfg0FieldGen1cfgupmethodShift)
}

// SetGen1cfgupmethod Update method for PWM generator 1's active register of configuration. When all bits are set to 0: immediately, when bit0 is set to 1: TEZ, when bit1 is set to 1:
func (r *RegisterGen1cfg0Type) SetGen1cfgupmethod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1cfg0FieldGen1cfgupmethodMask)|(uint32(value)<<RegisterGen1cfg0FieldGen1cfgupmethodShift))
}

const (
	RegisterGen1cfg0FieldGen1t0selShift = 4
	RegisterGen1cfg0FieldGen1t0selMask  = 0x70
)

// GetGen1t0sel Source selection for PWM generator 1 event_t0, take effect immediately, 0: fault_event0, 1: fault_event1, 2: fault_event2, 3: sync_taken, 4: none
func (r *RegisterGen1cfg0Type) GetGen1t0sel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1cfg0FieldGen1t0selMask) >> RegisterGen1cfg0FieldGen1t0selShift)
}

// SetGen1t0sel Source selection for PWM generator 1 event_t0, take effect immediately, 0: fault_event0, 1: fault_event1, 2: fault_event2, 3: sync_taken, 4: none
func (r *RegisterGen1cfg0Type) SetGen1t0sel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1cfg0FieldGen1t0selMask)|(uint32(value)<<RegisterGen1cfg0FieldGen1t0selShift))
}

const (
	RegisterGen1cfg0FieldGen1t1selShift = 7
	RegisterGen1cfg0FieldGen1t1selMask  = 0x380
)

// GetGen1t1sel Source selection for PWM generator 1 event_t1, take effect immediately, 0: fault_event0, 1: fault_event1, 2: fault_event2, 3: sync_taken, 4: none
func (r *RegisterGen1cfg0Type) GetGen1t1sel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1cfg0FieldGen1t1selMask) >> RegisterGen1cfg0FieldGen1t1selShift)
}

// SetGen1t1sel Source selection for PWM generator 1 event_t1, take effect immediately, 0: fault_event0, 1: fault_event1, 2: fault_event2, 3: sync_taken, 4: none
func (r *RegisterGen1cfg0Type) SetGen1t1sel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1cfg0FieldGen1t1selMask)|(uint32(value)<<RegisterGen1cfg0FieldGen1t1selShift))
}

// RegisterGen1forceType Permissives to force PWM1A and PWM1B outputs by software
type RegisterGen1forceType uint32

func (r *RegisterGen1forceType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGen1forceType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGen1forceType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGen1forceType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGen1forceType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGen1forceFieldGen1cntuforceupmethodShift = 0
	RegisterGen1forceFieldGen1cntuforceupmethodMask  = 0x3f
)

// GetGen1cntuforceupmethod Updating method for continuous software force of PWM generator 1. When all bits are set to 0: immediately, when bit0 is set to 1: TEZ,,when bit1 is set to 1: TEP, when bit2 is set to 1: TEA, when bit3 is set to 1: TEB, when bit4 is set to 1: sync, when bit5 is set to 1: disable update. (TEA/B here and below means an event generated when the timer's value equals to that of register A/B.)
func (r *RegisterGen1forceType) GetGen1cntuforceupmethod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1forceFieldGen1cntuforceupmethodMask) >> RegisterGen1forceFieldGen1cntuforceupmethodShift)
}

// SetGen1cntuforceupmethod Updating method for continuous software force of PWM generator 1. When all bits are set to 0: immediately, when bit0 is set to 1: TEZ,,when bit1 is set to 1: TEP, when bit2 is set to 1: TEA, when bit3 is set to 1: TEB, when bit4 is set to 1: sync, when bit5 is set to 1: disable update. (TEA/B here and below means an event generated when the timer's value equals to that of register A/B.)
func (r *RegisterGen1forceType) SetGen1cntuforceupmethod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1forceFieldGen1cntuforceupmethodMask)|(uint32(value)<<RegisterGen1forceFieldGen1cntuforceupmethodShift))
}

const (
	RegisterGen1forceFieldGen1acntuforcemodeShift = 6
	RegisterGen1forceFieldGen1acntuforcemodeMask  = 0xc0
)

// GetGen1acntuforcemode Continuous software force mode for PWM1A. 0: disabled, 1: low, 2: high, 3: disabled
func (r *RegisterGen1forceType) GetGen1acntuforcemode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1forceFieldGen1acntuforcemodeMask) >> RegisterGen1forceFieldGen1acntuforcemodeShift)
}

// SetGen1acntuforcemode Continuous software force mode for PWM1A. 0: disabled, 1: low, 2: high, 3: disabled
func (r *RegisterGen1forceType) SetGen1acntuforcemode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1forceFieldGen1acntuforcemodeMask)|(uint32(value)<<RegisterGen1forceFieldGen1acntuforcemodeShift))
}

const (
	RegisterGen1forceFieldGen1bcntuforcemodeShift = 8
	RegisterGen1forceFieldGen1bcntuforcemodeMask  = 0x300
)

// GetGen1bcntuforcemode Continuous software force mode for PWM1B. 0: disabled, 1: low, 2: high, 3: disabled
func (r *RegisterGen1forceType) GetGen1bcntuforcemode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1forceFieldGen1bcntuforcemodeMask) >> RegisterGen1forceFieldGen1bcntuforcemodeShift)
}

// SetGen1bcntuforcemode Continuous software force mode for PWM1B. 0: disabled, 1: low, 2: high, 3: disabled
func (r *RegisterGen1forceType) SetGen1bcntuforcemode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1forceFieldGen1bcntuforcemodeMask)|(uint32(value)<<RegisterGen1forceFieldGen1bcntuforcemodeShift))
}

const (
	RegisterGen1forceFieldGen1anciforceShift = 10
	RegisterGen1forceFieldGen1anciforceMask  = 0x400
)

// GetGen1anciforce Trigger of non-continuous immediate software-force event for PWM1A, a toggle will trigger a force event.
func (r *RegisterGen1forceType) GetGen1anciforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGen1forceFieldGen1anciforceMask) != 0
}

// SetGen1anciforce Trigger of non-continuous immediate software-force event for PWM1A, a toggle will trigger a force event.
func (r *RegisterGen1forceType) SetGen1anciforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGen1forceFieldGen1anciforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGen1forceFieldGen1anciforceMask)
	}
}

const (
	RegisterGen1forceFieldGen1anciforcemodeShift = 11
	RegisterGen1forceFieldGen1anciforcemodeMask  = 0x1800
)

// GetGen1anciforcemode non-continuous immediate software force mode for PWM1A, 0: disabled, 1: low, 2: high, 3: disabled
func (r *RegisterGen1forceType) GetGen1anciforcemode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1forceFieldGen1anciforcemodeMask) >> RegisterGen1forceFieldGen1anciforcemodeShift)
}

// SetGen1anciforcemode non-continuous immediate software force mode for PWM1A, 0: disabled, 1: low, 2: high, 3: disabled
func (r *RegisterGen1forceType) SetGen1anciforcemode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1forceFieldGen1anciforcemodeMask)|(uint32(value)<<RegisterGen1forceFieldGen1anciforcemodeShift))
}

const (
	RegisterGen1forceFieldGen1bnciforceShift = 13
	RegisterGen1forceFieldGen1bnciforceMask  = 0x2000
)

// GetGen1bnciforce Trigger of non-continuous immediate software-force event for PWM1B, a toggle will trigger a force event.
func (r *RegisterGen1forceType) GetGen1bnciforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGen1forceFieldGen1bnciforceMask) != 0
}

// SetGen1bnciforce Trigger of non-continuous immediate software-force event for PWM1B, a toggle will trigger a force event.
func (r *RegisterGen1forceType) SetGen1bnciforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGen1forceFieldGen1bnciforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGen1forceFieldGen1bnciforceMask)
	}
}

const (
	RegisterGen1forceFieldGen1bnciforcemodeShift = 14
	RegisterGen1forceFieldGen1bnciforcemodeMask  = 0xc000
)

// GetGen1bnciforcemode non-continuous immediate software force mode for PWM1B, 0: disabled, 1: low, 2: high, 3: disabled
func (r *RegisterGen1forceType) GetGen1bnciforcemode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1forceFieldGen1bnciforcemodeMask) >> RegisterGen1forceFieldGen1bnciforcemodeShift)
}

// SetGen1bnciforcemode non-continuous immediate software force mode for PWM1B, 0: disabled, 1: low, 2: high, 3: disabled
func (r *RegisterGen1forceType) SetGen1bnciforcemode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1forceFieldGen1bnciforcemodeMask)|(uint32(value)<<RegisterGen1forceFieldGen1bnciforcemodeShift))
}

// RegisterGen1aType Actions triggered by events on PWM1A
type RegisterGen1aType uint32

func (r *RegisterGen1aType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGen1aType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGen1aType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGen1aType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGen1aType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGen1aFieldUtezShift = 0
	RegisterGen1aFieldUtezMask  = 0x3
)

// GetUtez Action on PWM1A triggered by event TEZ when timer increasing
func (r *RegisterGen1aType) GetUtez() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1aFieldUtezMask) >> RegisterGen1aFieldUtezShift)
}

// SetUtez Action on PWM1A triggered by event TEZ when timer increasing
func (r *RegisterGen1aType) SetUtez(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1aFieldUtezMask)|(uint32(value)<<RegisterGen1aFieldUtezShift))
}

const (
	RegisterGen1aFieldUtepShift = 2
	RegisterGen1aFieldUtepMask  = 0xc
)

// GetUtep Action on PWM1A triggered by event TEP when timer increasing
func (r *RegisterGen1aType) GetUtep() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1aFieldUtepMask) >> RegisterGen1aFieldUtepShift)
}

// SetUtep Action on PWM1A triggered by event TEP when timer increasing
func (r *RegisterGen1aType) SetUtep(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1aFieldUtepMask)|(uint32(value)<<RegisterGen1aFieldUtepShift))
}

const (
	RegisterGen1aFieldUteaShift = 4
	RegisterGen1aFieldUteaMask  = 0x30
)

// GetUtea Action on PWM1A triggered by event TEA when timer increasing
func (r *RegisterGen1aType) GetUtea() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1aFieldUteaMask) >> RegisterGen1aFieldUteaShift)
}

// SetUtea Action on PWM1A triggered by event TEA when timer increasing
func (r *RegisterGen1aType) SetUtea(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1aFieldUteaMask)|(uint32(value)<<RegisterGen1aFieldUteaShift))
}

const (
	RegisterGen1aFieldUtebShift = 6
	RegisterGen1aFieldUtebMask  = 0xc0
)

// GetUteb Action on PWM1A triggered by event TEB when timer increasing
func (r *RegisterGen1aType) GetUteb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1aFieldUtebMask) >> RegisterGen1aFieldUtebShift)
}

// SetUteb Action on PWM1A triggered by event TEB when timer increasing
func (r *RegisterGen1aType) SetUteb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1aFieldUtebMask)|(uint32(value)<<RegisterGen1aFieldUtebShift))
}

const (
	RegisterGen1aFieldUt0Shift = 8
	RegisterGen1aFieldUt0Mask  = 0x300
)

// GetUt0 Action on PWM1A triggered by event_t0 when timer increasing
func (r *RegisterGen1aType) GetUt0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1aFieldUt0Mask) >> RegisterGen1aFieldUt0Shift)
}

// SetUt0 Action on PWM1A triggered by event_t0 when timer increasing
func (r *RegisterGen1aType) SetUt0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1aFieldUt0Mask)|(uint32(value)<<RegisterGen1aFieldUt0Shift))
}

const (
	RegisterGen1aFieldUt1Shift = 10
	RegisterGen1aFieldUt1Mask  = 0xc00
)

// GetUt1 Action on PWM1A triggered by event_t1 when timer increasing
func (r *RegisterGen1aType) GetUt1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1aFieldUt1Mask) >> RegisterGen1aFieldUt1Shift)
}

// SetUt1 Action on PWM1A triggered by event_t1 when timer increasing
func (r *RegisterGen1aType) SetUt1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1aFieldUt1Mask)|(uint32(value)<<RegisterGen1aFieldUt1Shift))
}

const (
	RegisterGen1aFieldDtezShift = 12
	RegisterGen1aFieldDtezMask  = 0x3000
)

// GetDtez Action on PWM1A triggered by event TEZ when timer decreasing
func (r *RegisterGen1aType) GetDtez() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1aFieldDtezMask) >> RegisterGen1aFieldDtezShift)
}

// SetDtez Action on PWM1A triggered by event TEZ when timer decreasing
func (r *RegisterGen1aType) SetDtez(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1aFieldDtezMask)|(uint32(value)<<RegisterGen1aFieldDtezShift))
}

const (
	RegisterGen1aFieldDtepShift = 14
	RegisterGen1aFieldDtepMask  = 0xc000
)

// GetDtep Action on PWM1A triggered by event TEP when timer decreasing
func (r *RegisterGen1aType) GetDtep() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1aFieldDtepMask) >> RegisterGen1aFieldDtepShift)
}

// SetDtep Action on PWM1A triggered by event TEP when timer decreasing
func (r *RegisterGen1aType) SetDtep(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1aFieldDtepMask)|(uint32(value)<<RegisterGen1aFieldDtepShift))
}

const (
	RegisterGen1aFieldDteaShift = 16
	RegisterGen1aFieldDteaMask  = 0x30000
)

// GetDtea Action on PWM1A triggered by event TEA when timer decreasing
func (r *RegisterGen1aType) GetDtea() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1aFieldDteaMask) >> RegisterGen1aFieldDteaShift)
}

// SetDtea Action on PWM1A triggered by event TEA when timer decreasing
func (r *RegisterGen1aType) SetDtea(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1aFieldDteaMask)|(uint32(value)<<RegisterGen1aFieldDteaShift))
}

const (
	RegisterGen1aFieldDtebShift = 18
	RegisterGen1aFieldDtebMask  = 0xc0000
)

// GetDteb Action on PWM1A triggered by event TEB when timer decreasing
func (r *RegisterGen1aType) GetDteb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1aFieldDtebMask) >> RegisterGen1aFieldDtebShift)
}

// SetDteb Action on PWM1A triggered by event TEB when timer decreasing
func (r *RegisterGen1aType) SetDteb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1aFieldDtebMask)|(uint32(value)<<RegisterGen1aFieldDtebShift))
}

const (
	RegisterGen1aFieldDt0Shift = 20
	RegisterGen1aFieldDt0Mask  = 0x300000
)

// GetDt0 Action on PWM1A triggered by event_t0 when timer decreasing
func (r *RegisterGen1aType) GetDt0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1aFieldDt0Mask) >> RegisterGen1aFieldDt0Shift)
}

// SetDt0 Action on PWM1A triggered by event_t0 when timer decreasing
func (r *RegisterGen1aType) SetDt0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1aFieldDt0Mask)|(uint32(value)<<RegisterGen1aFieldDt0Shift))
}

const (
	RegisterGen1aFieldDt1Shift = 22
	RegisterGen1aFieldDt1Mask  = 0xc00000
)

// GetDt1 Action on PWM1A triggered by event_t1 when timer decreasing. 0: no change, 1: low, 2: high, 3: toggle
func (r *RegisterGen1aType) GetDt1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1aFieldDt1Mask) >> RegisterGen1aFieldDt1Shift)
}

// SetDt1 Action on PWM1A triggered by event_t1 when timer decreasing. 0: no change, 1: low, 2: high, 3: toggle
func (r *RegisterGen1aType) SetDt1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1aFieldDt1Mask)|(uint32(value)<<RegisterGen1aFieldDt1Shift))
}

// RegisterGen1bType Actions triggered by events on PWM1B
type RegisterGen1bType uint32

func (r *RegisterGen1bType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGen1bType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGen1bType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGen1bType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGen1bType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGen1bFieldUtezShift = 0
	RegisterGen1bFieldUtezMask  = 0x3
)

// GetUtez Action on PWM1B triggered by event TEZ when timer increasing
func (r *RegisterGen1bType) GetUtez() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1bFieldUtezMask) >> RegisterGen1bFieldUtezShift)
}

// SetUtez Action on PWM1B triggered by event TEZ when timer increasing
func (r *RegisterGen1bType) SetUtez(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1bFieldUtezMask)|(uint32(value)<<RegisterGen1bFieldUtezShift))
}

const (
	RegisterGen1bFieldUtepShift = 2
	RegisterGen1bFieldUtepMask  = 0xc
)

// GetUtep Action on PWM1B triggered by event TEP when timer increasing
func (r *RegisterGen1bType) GetUtep() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1bFieldUtepMask) >> RegisterGen1bFieldUtepShift)
}

// SetUtep Action on PWM1B triggered by event TEP when timer increasing
func (r *RegisterGen1bType) SetUtep(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1bFieldUtepMask)|(uint32(value)<<RegisterGen1bFieldUtepShift))
}

const (
	RegisterGen1bFieldUteaShift = 4
	RegisterGen1bFieldUteaMask  = 0x30
)

// GetUtea Action on PWM1B triggered by event TEA when timer increasing
func (r *RegisterGen1bType) GetUtea() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1bFieldUteaMask) >> RegisterGen1bFieldUteaShift)
}

// SetUtea Action on PWM1B triggered by event TEA when timer increasing
func (r *RegisterGen1bType) SetUtea(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1bFieldUteaMask)|(uint32(value)<<RegisterGen1bFieldUteaShift))
}

const (
	RegisterGen1bFieldUtebShift = 6
	RegisterGen1bFieldUtebMask  = 0xc0
)

// GetUteb Action on PWM1B triggered by event TEB when timer increasing
func (r *RegisterGen1bType) GetUteb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1bFieldUtebMask) >> RegisterGen1bFieldUtebShift)
}

// SetUteb Action on PWM1B triggered by event TEB when timer increasing
func (r *RegisterGen1bType) SetUteb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1bFieldUtebMask)|(uint32(value)<<RegisterGen1bFieldUtebShift))
}

const (
	RegisterGen1bFieldUt0Shift = 8
	RegisterGen1bFieldUt0Mask  = 0x300
)

// GetUt0 Action on PWM1B triggered by event_t0 when timer increasing
func (r *RegisterGen1bType) GetUt0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1bFieldUt0Mask) >> RegisterGen1bFieldUt0Shift)
}

// SetUt0 Action on PWM1B triggered by event_t0 when timer increasing
func (r *RegisterGen1bType) SetUt0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1bFieldUt0Mask)|(uint32(value)<<RegisterGen1bFieldUt0Shift))
}

const (
	RegisterGen1bFieldUt1Shift = 10
	RegisterGen1bFieldUt1Mask  = 0xc00
)

// GetUt1 Action on PWM1B triggered by event_t1 when timer increasing
func (r *RegisterGen1bType) GetUt1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1bFieldUt1Mask) >> RegisterGen1bFieldUt1Shift)
}

// SetUt1 Action on PWM1B triggered by event_t1 when timer increasing
func (r *RegisterGen1bType) SetUt1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1bFieldUt1Mask)|(uint32(value)<<RegisterGen1bFieldUt1Shift))
}

const (
	RegisterGen1bFieldDtezShift = 12
	RegisterGen1bFieldDtezMask  = 0x3000
)

// GetDtez Action on PWM1B triggered by event TEZ when timer decreasing
func (r *RegisterGen1bType) GetDtez() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1bFieldDtezMask) >> RegisterGen1bFieldDtezShift)
}

// SetDtez Action on PWM1B triggered by event TEZ when timer decreasing
func (r *RegisterGen1bType) SetDtez(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1bFieldDtezMask)|(uint32(value)<<RegisterGen1bFieldDtezShift))
}

const (
	RegisterGen1bFieldDtepShift = 14
	RegisterGen1bFieldDtepMask  = 0xc000
)

// GetDtep Action on PWM1B triggered by event TEP when timer decreasing
func (r *RegisterGen1bType) GetDtep() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1bFieldDtepMask) >> RegisterGen1bFieldDtepShift)
}

// SetDtep Action on PWM1B triggered by event TEP when timer decreasing
func (r *RegisterGen1bType) SetDtep(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1bFieldDtepMask)|(uint32(value)<<RegisterGen1bFieldDtepShift))
}

const (
	RegisterGen1bFieldDteaShift = 16
	RegisterGen1bFieldDteaMask  = 0x30000
)

// GetDtea Action on PWM1B triggered by event TEA when timer decreasing
func (r *RegisterGen1bType) GetDtea() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1bFieldDteaMask) >> RegisterGen1bFieldDteaShift)
}

// SetDtea Action on PWM1B triggered by event TEA when timer decreasing
func (r *RegisterGen1bType) SetDtea(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1bFieldDteaMask)|(uint32(value)<<RegisterGen1bFieldDteaShift))
}

const (
	RegisterGen1bFieldDtebShift = 18
	RegisterGen1bFieldDtebMask  = 0xc0000
)

// GetDteb Action on PWM1B triggered by event TEB when timer decreasing
func (r *RegisterGen1bType) GetDteb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1bFieldDtebMask) >> RegisterGen1bFieldDtebShift)
}

// SetDteb Action on PWM1B triggered by event TEB when timer decreasing
func (r *RegisterGen1bType) SetDteb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1bFieldDtebMask)|(uint32(value)<<RegisterGen1bFieldDtebShift))
}

const (
	RegisterGen1bFieldDt0Shift = 20
	RegisterGen1bFieldDt0Mask  = 0x300000
)

// GetDt0 Action on PWM1B triggered by event_t0 when timer decreasing
func (r *RegisterGen1bType) GetDt0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1bFieldDt0Mask) >> RegisterGen1bFieldDt0Shift)
}

// SetDt0 Action on PWM1B triggered by event_t0 when timer decreasing
func (r *RegisterGen1bType) SetDt0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1bFieldDt0Mask)|(uint32(value)<<RegisterGen1bFieldDt0Shift))
}

const (
	RegisterGen1bFieldDt1Shift = 22
	RegisterGen1bFieldDt1Mask  = 0xc00000
)

// GetDt1 Action on PWM1B triggered by event_t1 when timer decreasing. 0: no change, 1: low, 2: high, 3: toggle
func (r *RegisterGen1bType) GetDt1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1bFieldDt1Mask) >> RegisterGen1bFieldDt1Shift)
}

// SetDt1 Action on PWM1B triggered by event_t1 when timer decreasing. 0: no change, 1: low, 2: high, 3: toggle
func (r *RegisterGen1bType) SetDt1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1bFieldDt1Mask)|(uint32(value)<<RegisterGen1bFieldDt1Shift))
}

// RegisterDb1cfgType dead time type selection and configuration
type RegisterDb1cfgType uint32

func (r *RegisterDb1cfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDb1cfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDb1cfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDb1cfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDb1cfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDb1cfgFieldDb1fedupmethodShift = 0
	RegisterDb1cfgFieldDb1fedupmethodMask  = 0xf
)

// GetDb1fedupmethod Update method for FED (falling edge delay) active register. 0: immediate, bit0: tez, bit1: tep, bit2: sync, bit3: freeze
func (r *RegisterDb1cfgType) GetDb1fedupmethod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDb1cfgFieldDb1fedupmethodMask) >> RegisterDb1cfgFieldDb1fedupmethodShift)
}

// SetDb1fedupmethod Update method for FED (falling edge delay) active register. 0: immediate, bit0: tez, bit1: tep, bit2: sync, bit3: freeze
func (r *RegisterDb1cfgType) SetDb1fedupmethod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDb1cfgFieldDb1fedupmethodMask)|(uint32(value)<<RegisterDb1cfgFieldDb1fedupmethodShift))
}

const (
	RegisterDb1cfgFieldDb1redupmethodShift = 4
	RegisterDb1cfgFieldDb1redupmethodMask  = 0xf0
)

// GetDb1redupmethod Update method for RED (rising edge delay) active register. 0: immediate, bit0: tez, bit1: tep, bit2: sync, bit3: freeze
func (r *RegisterDb1cfgType) GetDb1redupmethod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDb1cfgFieldDb1redupmethodMask) >> RegisterDb1cfgFieldDb1redupmethodShift)
}

// SetDb1redupmethod Update method for RED (rising edge delay) active register. 0: immediate, bit0: tez, bit1: tep, bit2: sync, bit3: freeze
func (r *RegisterDb1cfgType) SetDb1redupmethod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDb1cfgFieldDb1redupmethodMask)|(uint32(value)<<RegisterDb1cfgFieldDb1redupmethodShift))
}

const (
	RegisterDb1cfgFieldDb1debmodeShift = 8
	RegisterDb1cfgFieldDb1debmodeMask  = 0x100
)

// GetDb1debmode S8 in documentation, dual-edge B mode, 0: fed/red take effect on different path separately, 1: fed/red take effect on B path, A out is in bypass or dulpB mode
func (r *RegisterDb1cfgType) GetDb1debmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDb1cfgFieldDb1debmodeMask) != 0
}

// SetDb1debmode S8 in documentation, dual-edge B mode, 0: fed/red take effect on different path separately, 1: fed/red take effect on B path, A out is in bypass or dulpB mode
func (r *RegisterDb1cfgType) SetDb1debmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDb1cfgFieldDb1debmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDb1cfgFieldDb1debmodeMask)
	}
}

const (
	RegisterDb1cfgFieldDb1aoutswapShift = 9
	RegisterDb1cfgFieldDb1aoutswapMask  = 0x200
)

// GetDb1aoutswap S6 in documentation
func (r *RegisterDb1cfgType) GetDb1aoutswap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDb1cfgFieldDb1aoutswapMask) != 0
}

// SetDb1aoutswap S6 in documentation
func (r *RegisterDb1cfgType) SetDb1aoutswap(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDb1cfgFieldDb1aoutswapMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDb1cfgFieldDb1aoutswapMask)
	}
}

const (
	RegisterDb1cfgFieldDb1boutswapShift = 10
	RegisterDb1cfgFieldDb1boutswapMask  = 0x400
)

// GetDb1boutswap S7 in documentation
func (r *RegisterDb1cfgType) GetDb1boutswap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDb1cfgFieldDb1boutswapMask) != 0
}

// SetDb1boutswap S7 in documentation
func (r *RegisterDb1cfgType) SetDb1boutswap(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDb1cfgFieldDb1boutswapMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDb1cfgFieldDb1boutswapMask)
	}
}

const (
	RegisterDb1cfgFieldDb1redinselShift = 11
	RegisterDb1cfgFieldDb1redinselMask  = 0x800
)

// GetDb1redinsel S4 in documentation
func (r *RegisterDb1cfgType) GetDb1redinsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDb1cfgFieldDb1redinselMask) != 0
}

// SetDb1redinsel S4 in documentation
func (r *RegisterDb1cfgType) SetDb1redinsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDb1cfgFieldDb1redinselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDb1cfgFieldDb1redinselMask)
	}
}

const (
	RegisterDb1cfgFieldDb1fedinselShift = 12
	RegisterDb1cfgFieldDb1fedinselMask  = 0x1000
)

// GetDb1fedinsel S5 in documentation
func (r *RegisterDb1cfgType) GetDb1fedinsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDb1cfgFieldDb1fedinselMask) != 0
}

// SetDb1fedinsel S5 in documentation
func (r *RegisterDb1cfgType) SetDb1fedinsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDb1cfgFieldDb1fedinselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDb1cfgFieldDb1fedinselMask)
	}
}

const (
	RegisterDb1cfgFieldDb1redoutinvertShift = 13
	RegisterDb1cfgFieldDb1redoutinvertMask  = 0x2000
)

// GetDb1redoutinvert S2 in documentation
func (r *RegisterDb1cfgType) GetDb1redoutinvert() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDb1cfgFieldDb1redoutinvertMask) != 0
}

// SetDb1redoutinvert S2 in documentation
func (r *RegisterDb1cfgType) SetDb1redoutinvert(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDb1cfgFieldDb1redoutinvertMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDb1cfgFieldDb1redoutinvertMask)
	}
}

const (
	RegisterDb1cfgFieldDb1fedoutinvertShift = 14
	RegisterDb1cfgFieldDb1fedoutinvertMask  = 0x4000
)

// GetDb1fedoutinvert S3 in documentation
func (r *RegisterDb1cfgType) GetDb1fedoutinvert() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDb1cfgFieldDb1fedoutinvertMask) != 0
}

// SetDb1fedoutinvert S3 in documentation
func (r *RegisterDb1cfgType) SetDb1fedoutinvert(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDb1cfgFieldDb1fedoutinvertMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDb1cfgFieldDb1fedoutinvertMask)
	}
}

const (
	RegisterDb1cfgFieldDb1aoutbypassShift = 15
	RegisterDb1cfgFieldDb1aoutbypassMask  = 0x8000
)

// GetDb1aoutbypass S1 in documentation
func (r *RegisterDb1cfgType) GetDb1aoutbypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDb1cfgFieldDb1aoutbypassMask) != 0
}

// SetDb1aoutbypass S1 in documentation
func (r *RegisterDb1cfgType) SetDb1aoutbypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDb1cfgFieldDb1aoutbypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDb1cfgFieldDb1aoutbypassMask)
	}
}

const (
	RegisterDb1cfgFieldDb1boutbypassShift = 16
	RegisterDb1cfgFieldDb1boutbypassMask  = 0x10000
)

// GetDb1boutbypass S0 in documentation
func (r *RegisterDb1cfgType) GetDb1boutbypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDb1cfgFieldDb1boutbypassMask) != 0
}

// SetDb1boutbypass S0 in documentation
func (r *RegisterDb1cfgType) SetDb1boutbypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDb1cfgFieldDb1boutbypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDb1cfgFieldDb1boutbypassMask)
	}
}

const (
	RegisterDb1cfgFieldDb1clkselShift = 17
	RegisterDb1cfgFieldDb1clkselMask  = 0x20000
)

// GetDb1clksel Dead time generator 1 clock selection. 0: PWM_clk, 1: PT_clk
func (r *RegisterDb1cfgType) GetDb1clksel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDb1cfgFieldDb1clkselMask) != 0
}

// SetDb1clksel Dead time generator 1 clock selection. 0: PWM_clk, 1: PT_clk
func (r *RegisterDb1cfgType) SetDb1clksel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDb1cfgFieldDb1clkselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDb1cfgFieldDb1clkselMask)
	}
}

// RegisterDb1fedcfgType Shadow register for falling edge delay (FED).
type RegisterDb1fedcfgType uint32

func (r *RegisterDb1fedcfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDb1fedcfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDb1fedcfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDb1fedcfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDb1fedcfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDb1fedcfgFieldDb1fedShift = 0
	RegisterDb1fedcfgFieldDb1fedMask  = 0xffff
)

// GetDb1fed Shadow register for FED
func (r *RegisterDb1fedcfgType) GetDb1fed() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDb1fedcfgFieldDb1fedMask) >> RegisterDb1fedcfgFieldDb1fedShift)
}

// SetDb1fed Shadow register for FED
func (r *RegisterDb1fedcfgType) SetDb1fed(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDb1fedcfgFieldDb1fedMask)|(uint32(value)<<RegisterDb1fedcfgFieldDb1fedShift))
}

// RegisterDb1redcfgType Shadow register for rising edge delay (RED).
type RegisterDb1redcfgType uint32

func (r *RegisterDb1redcfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDb1redcfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDb1redcfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDb1redcfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDb1redcfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDb1redcfgFieldDb1redShift = 0
	RegisterDb1redcfgFieldDb1redMask  = 0xffff
)

// GetDb1red Shadow register for RED
func (r *RegisterDb1redcfgType) GetDb1red() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDb1redcfgFieldDb1redMask) >> RegisterDb1redcfgFieldDb1redShift)
}

// SetDb1red Shadow register for RED
func (r *RegisterDb1redcfgType) SetDb1red(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDb1redcfgFieldDb1redMask)|(uint32(value)<<RegisterDb1redcfgFieldDb1redShift))
}

// RegisterChopper1cfgType Carrier enable and configuratoin
type RegisterChopper1cfgType uint32

func (r *RegisterChopper1cfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterChopper1cfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterChopper1cfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterChopper1cfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterChopper1cfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterChopper1cfgFieldChopper1enShift = 0
	RegisterChopper1cfgFieldChopper1enMask  = 0x1
)

// GetChopper1en When set, carrier0 function is enabled. When cleared, carrier0 is bypassed
func (r *RegisterChopper1cfgType) GetChopper1en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChopper1cfgFieldChopper1enMask) != 0
}

// SetChopper1en When set, carrier0 function is enabled. When cleared, carrier0 is bypassed
func (r *RegisterChopper1cfgType) SetChopper1en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChopper1cfgFieldChopper1enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChopper1cfgFieldChopper1enMask)
	}
}

const (
	RegisterChopper1cfgFieldChopper1prescaleShift = 1
	RegisterChopper1cfgFieldChopper1prescaleMask  = 0x1e
)

// GetChopper1prescale PWM carrier0 clock (PC_clk) prescale value. Period of PC_clk = period of PWM_clk * (PWM_CARRIER0_PRESCALE + 1)
func (r *RegisterChopper1cfgType) GetChopper1prescale() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterChopper1cfgFieldChopper1prescaleMask) >> RegisterChopper1cfgFieldChopper1prescaleShift)
}

// SetChopper1prescale PWM carrier0 clock (PC_clk) prescale value. Period of PC_clk = period of PWM_clk * (PWM_CARRIER0_PRESCALE + 1)
func (r *RegisterChopper1cfgType) SetChopper1prescale(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChopper1cfgFieldChopper1prescaleMask)|(uint32(value)<<RegisterChopper1cfgFieldChopper1prescaleShift))
}

const (
	RegisterChopper1cfgFieldChopper1dutyShift = 5
	RegisterChopper1cfgFieldChopper1dutyMask  = 0xe0
)

// GetChopper1duty carrier duty selection. Duty = PWM_CARRIER0_DUTY / 8
func (r *RegisterChopper1cfgType) GetChopper1duty() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterChopper1cfgFieldChopper1dutyMask) >> RegisterChopper1cfgFieldChopper1dutyShift)
}

// SetChopper1duty carrier duty selection. Duty = PWM_CARRIER0_DUTY / 8
func (r *RegisterChopper1cfgType) SetChopper1duty(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChopper1cfgFieldChopper1dutyMask)|(uint32(value)<<RegisterChopper1cfgFieldChopper1dutyShift))
}

const (
	RegisterChopper1cfgFieldChopper1oshtwthShift = 8
	RegisterChopper1cfgFieldChopper1oshtwthMask  = 0xf00
)

// GetChopper1oshtwth width of the fist pulse in number of periods of the carrier
func (r *RegisterChopper1cfgType) GetChopper1oshtwth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterChopper1cfgFieldChopper1oshtwthMask) >> RegisterChopper1cfgFieldChopper1oshtwthShift)
}

// SetChopper1oshtwth width of the fist pulse in number of periods of the carrier
func (r *RegisterChopper1cfgType) SetChopper1oshtwth(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChopper1cfgFieldChopper1oshtwthMask)|(uint32(value)<<RegisterChopper1cfgFieldChopper1oshtwthShift))
}

const (
	RegisterChopper1cfgFieldChopper1outinvertShift = 12
	RegisterChopper1cfgFieldChopper1outinvertMask  = 0x1000
)

// GetChopper1outinvert when set, invert the output of PWM1A and PWM1B for this submodule
func (r *RegisterChopper1cfgType) GetChopper1outinvert() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChopper1cfgFieldChopper1outinvertMask) != 0
}

// SetChopper1outinvert when set, invert the output of PWM1A and PWM1B for this submodule
func (r *RegisterChopper1cfgType) SetChopper1outinvert(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChopper1cfgFieldChopper1outinvertMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChopper1cfgFieldChopper1outinvertMask)
	}
}

const (
	RegisterChopper1cfgFieldChopper1ininvertShift = 13
	RegisterChopper1cfgFieldChopper1ininvertMask  = 0x2000
)

// GetChopper1ininvert when set, invert the input of PWM1A and PWM1B for this submodule
func (r *RegisterChopper1cfgType) GetChopper1ininvert() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChopper1cfgFieldChopper1ininvertMask) != 0
}

// SetChopper1ininvert when set, invert the input of PWM1A and PWM1B for this submodule
func (r *RegisterChopper1cfgType) SetChopper1ininvert(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChopper1cfgFieldChopper1ininvertMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChopper1cfgFieldChopper1ininvertMask)
	}
}

// RegisterTz1cfg0Type Actions on PWM1A and PWM1B trip events
type RegisterTz1cfg0Type uint32

func (r *RegisterTz1cfg0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTz1cfg0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTz1cfg0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTz1cfg0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTz1cfg0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTz1cfg0FieldTz1swcbcShift = 0
	RegisterTz1cfg0FieldTz1swcbcMask  = 0x1
)

// GetTz1swcbc Enable register for software force cycle-by-cycle mode action. 0: disable, 1: enable
func (r *RegisterTz1cfg0Type) GetTz1swcbc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTz1cfg0FieldTz1swcbcMask) != 0
}

// SetTz1swcbc Enable register for software force cycle-by-cycle mode action. 0: disable, 1: enable
func (r *RegisterTz1cfg0Type) SetTz1swcbc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTz1cfg0FieldTz1swcbcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTz1cfg0FieldTz1swcbcMask)
	}
}

const (
	RegisterTz1cfg0FieldTz1f2cbcShift = 1
	RegisterTz1cfg0FieldTz1f2cbcMask  = 0x2
)

// GetTz1f2cbc event_f2 will trigger cycle-by-cycle mode action. 0: disable, 1: enable
func (r *RegisterTz1cfg0Type) GetTz1f2cbc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTz1cfg0FieldTz1f2cbcMask) != 0
}

// SetTz1f2cbc event_f2 will trigger cycle-by-cycle mode action. 0: disable, 1: enable
func (r *RegisterTz1cfg0Type) SetTz1f2cbc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTz1cfg0FieldTz1f2cbcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTz1cfg0FieldTz1f2cbcMask)
	}
}

const (
	RegisterTz1cfg0FieldTz1f1cbcShift = 2
	RegisterTz1cfg0FieldTz1f1cbcMask  = 0x4
)

// GetTz1f1cbc event_f1 will trigger cycle-by-cycle mode action. 0: disable, 1: enable
func (r *RegisterTz1cfg0Type) GetTz1f1cbc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTz1cfg0FieldTz1f1cbcMask) != 0
}

// SetTz1f1cbc event_f1 will trigger cycle-by-cycle mode action. 0: disable, 1: enable
func (r *RegisterTz1cfg0Type) SetTz1f1cbc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTz1cfg0FieldTz1f1cbcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTz1cfg0FieldTz1f1cbcMask)
	}
}

const (
	RegisterTz1cfg0FieldTz1f0cbcShift = 3
	RegisterTz1cfg0FieldTz1f0cbcMask  = 0x8
)

// GetTz1f0cbc event_f0 will trigger cycle-by-cycle mode action. 0: disable, 1: enable
func (r *RegisterTz1cfg0Type) GetTz1f0cbc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTz1cfg0FieldTz1f0cbcMask) != 0
}

// SetTz1f0cbc event_f0 will trigger cycle-by-cycle mode action. 0: disable, 1: enable
func (r *RegisterTz1cfg0Type) SetTz1f0cbc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTz1cfg0FieldTz1f0cbcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTz1cfg0FieldTz1f0cbcMask)
	}
}

const (
	RegisterTz1cfg0FieldTz1swostShift = 4
	RegisterTz1cfg0FieldTz1swostMask  = 0x10
)

// GetTz1swost Enable register for software force one-shot mode action. 0: disable, 1: enable
func (r *RegisterTz1cfg0Type) GetTz1swost() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTz1cfg0FieldTz1swostMask) != 0
}

// SetTz1swost Enable register for software force one-shot mode action. 0: disable, 1: enable
func (r *RegisterTz1cfg0Type) SetTz1swost(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTz1cfg0FieldTz1swostMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTz1cfg0FieldTz1swostMask)
	}
}

const (
	RegisterTz1cfg0FieldTz1f2ostShift = 5
	RegisterTz1cfg0FieldTz1f2ostMask  = 0x20
)

// GetTz1f2ost event_f2 will trigger one-shot mode action. 0: disable, 1: enable
func (r *RegisterTz1cfg0Type) GetTz1f2ost() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTz1cfg0FieldTz1f2ostMask) != 0
}

// SetTz1f2ost event_f2 will trigger one-shot mode action. 0: disable, 1: enable
func (r *RegisterTz1cfg0Type) SetTz1f2ost(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTz1cfg0FieldTz1f2ostMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTz1cfg0FieldTz1f2ostMask)
	}
}

const (
	RegisterTz1cfg0FieldTz1f1ostShift = 6
	RegisterTz1cfg0FieldTz1f1ostMask  = 0x40
)

// GetTz1f1ost event_f1 will trigger one-shot mode action. 0: disable, 1: enable
func (r *RegisterTz1cfg0Type) GetTz1f1ost() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTz1cfg0FieldTz1f1ostMask) != 0
}

// SetTz1f1ost event_f1 will trigger one-shot mode action. 0: disable, 1: enable
func (r *RegisterTz1cfg0Type) SetTz1f1ost(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTz1cfg0FieldTz1f1ostMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTz1cfg0FieldTz1f1ostMask)
	}
}

const (
	RegisterTz1cfg0FieldTz1f0ostShift = 7
	RegisterTz1cfg0FieldTz1f0ostMask  = 0x80
)

// GetTz1f0ost event_f0 will trigger one-shot mode action. 0: disable, 1: enable
func (r *RegisterTz1cfg0Type) GetTz1f0ost() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTz1cfg0FieldTz1f0ostMask) != 0
}

// SetTz1f0ost event_f0 will trigger one-shot mode action. 0: disable, 1: enable
func (r *RegisterTz1cfg0Type) SetTz1f0ost(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTz1cfg0FieldTz1f0ostMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTz1cfg0FieldTz1f0ostMask)
	}
}

const (
	RegisterTz1cfg0FieldTz1acbcdShift = 8
	RegisterTz1cfg0FieldTz1acbcdMask  = 0x300
)

// GetTz1acbcd Cycle-by-cycle mode action on PWM1A when fault event occurs and timer is decreasing. 0: do nothing, 1: force lo, 2: force hi, 3: toggle
func (r *RegisterTz1cfg0Type) GetTz1acbcd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTz1cfg0FieldTz1acbcdMask) >> RegisterTz1cfg0FieldTz1acbcdShift)
}

// SetTz1acbcd Cycle-by-cycle mode action on PWM1A when fault event occurs and timer is decreasing. 0: do nothing, 1: force lo, 2: force hi, 3: toggle
func (r *RegisterTz1cfg0Type) SetTz1acbcd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTz1cfg0FieldTz1acbcdMask)|(uint32(value)<<RegisterTz1cfg0FieldTz1acbcdShift))
}

const (
	RegisterTz1cfg0FieldTz1acbcuShift = 10
	RegisterTz1cfg0FieldTz1acbcuMask  = 0xc00
)

// GetTz1acbcu Cycle-by-cycle mode action on PWM1A when fault event occurs and timer is increasing. 0: do nothing, 1: force lo, 2: force hi, 3: toggle
func (r *RegisterTz1cfg0Type) GetTz1acbcu() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTz1cfg0FieldTz1acbcuMask) >> RegisterTz1cfg0FieldTz1acbcuShift)
}

// SetTz1acbcu Cycle-by-cycle mode action on PWM1A when fault event occurs and timer is increasing. 0: do nothing, 1: force lo, 2: force hi, 3: toggle
func (r *RegisterTz1cfg0Type) SetTz1acbcu(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTz1cfg0FieldTz1acbcuMask)|(uint32(value)<<RegisterTz1cfg0FieldTz1acbcuShift))
}

const (
	RegisterTz1cfg0FieldTz1aostdShift = 12
	RegisterTz1cfg0FieldTz1aostdMask  = 0x3000
)

// GetTz1aostd One-shot mode action on PWM1A when fault event occurs and timer is decreasing. 0: do nothing, 1: force lo, 2: force hi, 3: toggle
func (r *RegisterTz1cfg0Type) GetTz1aostd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTz1cfg0FieldTz1aostdMask) >> RegisterTz1cfg0FieldTz1aostdShift)
}

// SetTz1aostd One-shot mode action on PWM1A when fault event occurs and timer is decreasing. 0: do nothing, 1: force lo, 2: force hi, 3: toggle
func (r *RegisterTz1cfg0Type) SetTz1aostd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTz1cfg0FieldTz1aostdMask)|(uint32(value)<<RegisterTz1cfg0FieldTz1aostdShift))
}

const (
	RegisterTz1cfg0FieldTz1aostuShift = 14
	RegisterTz1cfg0FieldTz1aostuMask  = 0xc000
)

// GetTz1aostu One-shot mode action on PWM1A when fault event occurs and timer is increasing. 0: do nothing, 1: force lo, 2: force hi, 3: toggle
func (r *RegisterTz1cfg0Type) GetTz1aostu() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTz1cfg0FieldTz1aostuMask) >> RegisterTz1cfg0FieldTz1aostuShift)
}

// SetTz1aostu One-shot mode action on PWM1A when fault event occurs and timer is increasing. 0: do nothing, 1: force lo, 2: force hi, 3: toggle
func (r *RegisterTz1cfg0Type) SetTz1aostu(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTz1cfg0FieldTz1aostuMask)|(uint32(value)<<RegisterTz1cfg0FieldTz1aostuShift))
}

const (
	RegisterTz1cfg0FieldTz1bcbcdShift = 16
	RegisterTz1cfg0FieldTz1bcbcdMask  = 0x30000
)

// GetTz1bcbcd Cycle-by-cycle mode action on PWM1B when fault event occurs and timer is decreasing. 0: do nothing, 1: force lo, 2: force hi, 3: toggle
func (r *RegisterTz1cfg0Type) GetTz1bcbcd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTz1cfg0FieldTz1bcbcdMask) >> RegisterTz1cfg0FieldTz1bcbcdShift)
}

// SetTz1bcbcd Cycle-by-cycle mode action on PWM1B when fault event occurs and timer is decreasing. 0: do nothing, 1: force lo, 2: force hi, 3: toggle
func (r *RegisterTz1cfg0Type) SetTz1bcbcd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTz1cfg0FieldTz1bcbcdMask)|(uint32(value)<<RegisterTz1cfg0FieldTz1bcbcdShift))
}

const (
	RegisterTz1cfg0FieldTz1bcbcuShift = 18
	RegisterTz1cfg0FieldTz1bcbcuMask  = 0xc0000
)

// GetTz1bcbcu Cycle-by-cycle mode action on PWM1B when fault event occurs and timer is increasing. 0: do nothing, 1: force lo, 2: force hi, 3: toggle
func (r *RegisterTz1cfg0Type) GetTz1bcbcu() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTz1cfg0FieldTz1bcbcuMask) >> RegisterTz1cfg0FieldTz1bcbcuShift)
}

// SetTz1bcbcu Cycle-by-cycle mode action on PWM1B when fault event occurs and timer is increasing. 0: do nothing, 1: force lo, 2: force hi, 3: toggle
func (r *RegisterTz1cfg0Type) SetTz1bcbcu(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTz1cfg0FieldTz1bcbcuMask)|(uint32(value)<<RegisterTz1cfg0FieldTz1bcbcuShift))
}

const (
	RegisterTz1cfg0FieldTz1bostdShift = 20
	RegisterTz1cfg0FieldTz1bostdMask  = 0x300000
)

// GetTz1bostd One-shot mode action on PWM1B when fault event occurs and timer is decreasing. 0: do nothing, 1: force lo, 2: force hi, 3: toggle
func (r *RegisterTz1cfg0Type) GetTz1bostd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTz1cfg0FieldTz1bostdMask) >> RegisterTz1cfg0FieldTz1bostdShift)
}

// SetTz1bostd One-shot mode action on PWM1B when fault event occurs and timer is decreasing. 0: do nothing, 1: force lo, 2: force hi, 3: toggle
func (r *RegisterTz1cfg0Type) SetTz1bostd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTz1cfg0FieldTz1bostdMask)|(uint32(value)<<RegisterTz1cfg0FieldTz1bostdShift))
}

const (
	RegisterTz1cfg0FieldTz1bostuShift = 22
	RegisterTz1cfg0FieldTz1bostuMask  = 0xc00000
)

// GetTz1bostu One-shot mode action on PWM1B when fault event occurs and timer is increasing. 0: do nothing, 1: force lo, 2: force hi, 3: toggle
func (r *RegisterTz1cfg0Type) GetTz1bostu() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTz1cfg0FieldTz1bostuMask) >> RegisterTz1cfg0FieldTz1bostuShift)
}

// SetTz1bostu One-shot mode action on PWM1B when fault event occurs and timer is increasing. 0: do nothing, 1: force lo, 2: force hi, 3: toggle
func (r *RegisterTz1cfg0Type) SetTz1bostu(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTz1cfg0FieldTz1bostuMask)|(uint32(value)<<RegisterTz1cfg0FieldTz1bostuShift))
}

// RegisterTz1cfg1Type Software triggers for fault handler actions
type RegisterTz1cfg1Type uint32

func (r *RegisterTz1cfg1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTz1cfg1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTz1cfg1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTz1cfg1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTz1cfg1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTz1cfg1FieldTz1clrostShift = 0
	RegisterTz1cfg1FieldTz1clrostMask  = 0x1
)

// GetTz1clrost a rising edge will clear on going one-shot mode action
func (r *RegisterTz1cfg1Type) GetTz1clrost() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTz1cfg1FieldTz1clrostMask) != 0
}

// SetTz1clrost a rising edge will clear on going one-shot mode action
func (r *RegisterTz1cfg1Type) SetTz1clrost(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTz1cfg1FieldTz1clrostMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTz1cfg1FieldTz1clrostMask)
	}
}

const (
	RegisterTz1cfg1FieldTz1cbcpulseShift = 1
	RegisterTz1cfg1FieldTz1cbcpulseMask  = 0x6
)

// GetTz1cbcpulse cycle-by-cycle mode action refresh moment selection. Bit0: TEZ, bit1:TEP
func (r *RegisterTz1cfg1Type) GetTz1cbcpulse() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTz1cfg1FieldTz1cbcpulseMask) >> RegisterTz1cfg1FieldTz1cbcpulseShift)
}

// SetTz1cbcpulse cycle-by-cycle mode action refresh moment selection. Bit0: TEZ, bit1:TEP
func (r *RegisterTz1cfg1Type) SetTz1cbcpulse(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTz1cfg1FieldTz1cbcpulseMask)|(uint32(value)<<RegisterTz1cfg1FieldTz1cbcpulseShift))
}

const (
	RegisterTz1cfg1FieldTz1forcecbcShift = 3
	RegisterTz1cfg1FieldTz1forcecbcMask  = 0x8
)

// GetTz1forcecbc a toggle trigger a cycle-by-cycle mode action
func (r *RegisterTz1cfg1Type) GetTz1forcecbc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTz1cfg1FieldTz1forcecbcMask) != 0
}

// SetTz1forcecbc a toggle trigger a cycle-by-cycle mode action
func (r *RegisterTz1cfg1Type) SetTz1forcecbc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTz1cfg1FieldTz1forcecbcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTz1cfg1FieldTz1forcecbcMask)
	}
}

const (
	RegisterTz1cfg1FieldTz1forceostShift = 4
	RegisterTz1cfg1FieldTz1forceostMask  = 0x10
)

// GetTz1forceost a toggle (software negate its value) triggers a one-shot mode action
func (r *RegisterTz1cfg1Type) GetTz1forceost() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTz1cfg1FieldTz1forceostMask) != 0
}

// SetTz1forceost a toggle (software negate its value) triggers a one-shot mode action
func (r *RegisterTz1cfg1Type) SetTz1forceost(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTz1cfg1FieldTz1forceostMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTz1cfg1FieldTz1forceostMask)
	}
}

// RegisterTz1statusType Status of fault events.
type RegisterTz1statusType uint32

func (r *RegisterTz1statusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTz1statusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTz1statusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTz1statusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTz1statusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTz1statusFieldTz1cbconShift = 0
	RegisterTz1statusFieldTz1cbconMask  = 0x1
)

// GetTz1cbcon Set and reset by hardware. If set, a cycle-by-cycle mode action is on going
func (r *RegisterTz1statusType) GetTz1cbcon() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTz1statusFieldTz1cbconMask) != 0
}

const (
	RegisterTz1statusFieldTz1ostonShift = 1
	RegisterTz1statusFieldTz1ostonMask  = 0x2
)

// GetTz1oston Set and reset by hardware. If set, an one-shot mode action is on going
func (r *RegisterTz1statusType) GetTz1oston() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTz1statusFieldTz1ostonMask) != 0
}

// RegisterCmpr2cfgType Transfer status and update method for time stamp registers A and B
type RegisterCmpr2cfgType uint32

func (r *RegisterCmpr2cfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCmpr2cfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCmpr2cfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCmpr2cfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCmpr2cfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCmpr2cfgFieldCmpr2aupmethodShift = 0
	RegisterCmpr2cfgFieldCmpr2aupmethodMask  = 0xf
)

// GetCmpr2aupmethod Update method for PWM generator 2 time stamp A's active register. When all bits are set to 0: immediately, when bit0 is set to 1: TEZ, when bit1 is set to 1: TEP,when bit2 is set to 1: sync, when bit3 is set to 1: disable the update.
func (r *RegisterCmpr2cfgType) GetCmpr2aupmethod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCmpr2cfgFieldCmpr2aupmethodMask) >> RegisterCmpr2cfgFieldCmpr2aupmethodShift)
}

// SetCmpr2aupmethod Update method for PWM generator 2 time stamp A's active register. When all bits are set to 0: immediately, when bit0 is set to 1: TEZ, when bit1 is set to 1: TEP,when bit2 is set to 1: sync, when bit3 is set to 1: disable the update.
func (r *RegisterCmpr2cfgType) SetCmpr2aupmethod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCmpr2cfgFieldCmpr2aupmethodMask)|(uint32(value)<<RegisterCmpr2cfgFieldCmpr2aupmethodShift))
}

const (
	RegisterCmpr2cfgFieldCmpr2bupmethodShift = 4
	RegisterCmpr2cfgFieldCmpr2bupmethodMask  = 0xf0
)

// GetCmpr2bupmethod Update method for PWM generator 2 time stamp B's active register. When all bits are set to 0: immediately, when bit0 is set to 1: TEZ, when bit1 is set to 1: TEP,when bit2 is set to 1: sync, when bit3 is set to 1: disable the update.
func (r *RegisterCmpr2cfgType) GetCmpr2bupmethod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCmpr2cfgFieldCmpr2bupmethodMask) >> RegisterCmpr2cfgFieldCmpr2bupmethodShift)
}

// SetCmpr2bupmethod Update method for PWM generator 2 time stamp B's active register. When all bits are set to 0: immediately, when bit0 is set to 1: TEZ, when bit1 is set to 1: TEP,when bit2 is set to 1: sync, when bit3 is set to 1: disable the update.
func (r *RegisterCmpr2cfgType) SetCmpr2bupmethod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCmpr2cfgFieldCmpr2bupmethodMask)|(uint32(value)<<RegisterCmpr2cfgFieldCmpr2bupmethodShift))
}

const (
	RegisterCmpr2cfgFieldCmpr2ashdwfullShift = 8
	RegisterCmpr2cfgFieldCmpr2ashdwfullMask  = 0x100
)

// GetCmpr2ashdwfull Set and reset by hardware. If set, PWM generator 2 time stamp A's shadow reg is filled and waiting to be transferred to A's active reg. If cleared, A's active reg has been updated with shadow register latest value
func (r *RegisterCmpr2cfgType) GetCmpr2ashdwfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmpr2cfgFieldCmpr2ashdwfullMask) != 0
}

// SetCmpr2ashdwfull Set and reset by hardware. If set, PWM generator 2 time stamp A's shadow reg is filled and waiting to be transferred to A's active reg. If cleared, A's active reg has been updated with shadow register latest value
func (r *RegisterCmpr2cfgType) SetCmpr2ashdwfull(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCmpr2cfgFieldCmpr2ashdwfullMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCmpr2cfgFieldCmpr2ashdwfullMask)
	}
}

const (
	RegisterCmpr2cfgFieldCmpr2bshdwfullShift = 9
	RegisterCmpr2cfgFieldCmpr2bshdwfullMask  = 0x200
)

// GetCmpr2bshdwfull Set and reset by hardware. If set, PWM generator 2 time stamp B's shadow reg is filled and waiting to be transferred to B's active reg. If cleared, B's active reg has been updated with shadow register latest value
func (r *RegisterCmpr2cfgType) GetCmpr2bshdwfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmpr2cfgFieldCmpr2bshdwfullMask) != 0
}

// SetCmpr2bshdwfull Set and reset by hardware. If set, PWM generator 2 time stamp B's shadow reg is filled and waiting to be transferred to B's active reg. If cleared, B's active reg has been updated with shadow register latest value
func (r *RegisterCmpr2cfgType) SetCmpr2bshdwfull(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCmpr2cfgFieldCmpr2bshdwfullMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCmpr2cfgFieldCmpr2bshdwfullMask)
	}
}

// RegisterCmpr2value0Type Shadow register for register A.
type RegisterCmpr2value0Type uint32

func (r *RegisterCmpr2value0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCmpr2value0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCmpr2value0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCmpr2value0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCmpr2value0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCmpr2value0FieldCmpr2aShift = 0
	RegisterCmpr2value0FieldCmpr2aMask  = 0xffff
)

// GetCmpr2a PWM generator 2 time stamp A's shadow register
func (r *RegisterCmpr2value0Type) GetCmpr2a() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCmpr2value0FieldCmpr2aMask) >> RegisterCmpr2value0FieldCmpr2aShift)
}

// SetCmpr2a PWM generator 2 time stamp A's shadow register
func (r *RegisterCmpr2value0Type) SetCmpr2a(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCmpr2value0FieldCmpr2aMask)|(uint32(value)<<RegisterCmpr2value0FieldCmpr2aShift))
}

// RegisterCmpr2value1Type Shadow register for register B.
type RegisterCmpr2value1Type uint32

func (r *RegisterCmpr2value1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCmpr2value1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCmpr2value1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCmpr2value1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCmpr2value1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCmpr2value1FieldCmpr2bShift = 0
	RegisterCmpr2value1FieldCmpr2bMask  = 0xffff
)

// GetCmpr2b PWM generator 2 time stamp B's shadow register
func (r *RegisterCmpr2value1Type) GetCmpr2b() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCmpr2value1FieldCmpr2bMask) >> RegisterCmpr2value1FieldCmpr2bShift)
}

// SetCmpr2b PWM generator 2 time stamp B's shadow register
func (r *RegisterCmpr2value1Type) SetCmpr2b(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCmpr2value1FieldCmpr2bMask)|(uint32(value)<<RegisterCmpr2value1FieldCmpr2bShift))
}

// RegisterGen2cfg0Type Fault event T0 and T1 handling
type RegisterGen2cfg0Type uint32

func (r *RegisterGen2cfg0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGen2cfg0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGen2cfg0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGen2cfg0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGen2cfg0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGen2cfg0FieldGen2cfgupmethodShift = 0
	RegisterGen2cfg0FieldGen2cfgupmethodMask  = 0xf
)

// GetGen2cfgupmethod Update method for PWM generator 2's active register of configuration. When all bits are set to 0: immediately, when bit0 is set to 1: TEZ, when bit1 is set to 1:
func (r *RegisterGen2cfg0Type) GetGen2cfgupmethod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2cfg0FieldGen2cfgupmethodMask) >> RegisterGen2cfg0FieldGen2cfgupmethodShift)
}

// SetGen2cfgupmethod Update method for PWM generator 2's active register of configuration. When all bits are set to 0: immediately, when bit0 is set to 1: TEZ, when bit1 is set to 1:
func (r *RegisterGen2cfg0Type) SetGen2cfgupmethod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2cfg0FieldGen2cfgupmethodMask)|(uint32(value)<<RegisterGen2cfg0FieldGen2cfgupmethodShift))
}

const (
	RegisterGen2cfg0FieldGen2t0selShift = 4
	RegisterGen2cfg0FieldGen2t0selMask  = 0x70
)

// GetGen2t0sel Source selection for PWM generator 2 event_t0, take effect immediately, 0: fault_event0, 1: fault_event1, 2: fault_event2, 3: sync_taken, 4: none
func (r *RegisterGen2cfg0Type) GetGen2t0sel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2cfg0FieldGen2t0selMask) >> RegisterGen2cfg0FieldGen2t0selShift)
}

// SetGen2t0sel Source selection for PWM generator 2 event_t0, take effect immediately, 0: fault_event0, 1: fault_event1, 2: fault_event2, 3: sync_taken, 4: none
func (r *RegisterGen2cfg0Type) SetGen2t0sel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2cfg0FieldGen2t0selMask)|(uint32(value)<<RegisterGen2cfg0FieldGen2t0selShift))
}

const (
	RegisterGen2cfg0FieldGen2t1selShift = 7
	RegisterGen2cfg0FieldGen2t1selMask  = 0x380
)

// GetGen2t1sel Source selection for PWM generator 2 event_t1, take effect immediately, 0: fault_event0, 1: fault_event1, 2: fault_event2, 3: sync_taken, 4: none
func (r *RegisterGen2cfg0Type) GetGen2t1sel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2cfg0FieldGen2t1selMask) >> RegisterGen2cfg0FieldGen2t1selShift)
}

// SetGen2t1sel Source selection for PWM generator 2 event_t1, take effect immediately, 0: fault_event0, 1: fault_event1, 2: fault_event2, 3: sync_taken, 4: none
func (r *RegisterGen2cfg0Type) SetGen2t1sel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2cfg0FieldGen2t1selMask)|(uint32(value)<<RegisterGen2cfg0FieldGen2t1selShift))
}

// RegisterGen2forceType Permissives to force PWM2A and PWM2B outputs by software
type RegisterGen2forceType uint32

func (r *RegisterGen2forceType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGen2forceType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGen2forceType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGen2forceType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGen2forceType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGen2forceFieldGen2cntuforceupmethodShift = 0
	RegisterGen2forceFieldGen2cntuforceupmethodMask  = 0x3f
)

// GetGen2cntuforceupmethod Updating method for continuous software force of PWM generator 2. When all bits are set to 0: immediately, when bit0 is set to 1: TEZ,,when bit1 is set to 1: TEP, when bit2 is set to 1: TEA, when bit3 is set to 1: TEB, when bit4 is set to 1: sync, when bit5 is set to 1: disable update. (TEA/B here and below means an event generated when the timer's value equals to that of register A/B.)
func (r *RegisterGen2forceType) GetGen2cntuforceupmethod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2forceFieldGen2cntuforceupmethodMask) >> RegisterGen2forceFieldGen2cntuforceupmethodShift)
}

// SetGen2cntuforceupmethod Updating method for continuous software force of PWM generator 2. When all bits are set to 0: immediately, when bit0 is set to 1: TEZ,,when bit1 is set to 1: TEP, when bit2 is set to 1: TEA, when bit3 is set to 1: TEB, when bit4 is set to 1: sync, when bit5 is set to 1: disable update. (TEA/B here and below means an event generated when the timer's value equals to that of register A/B.)
func (r *RegisterGen2forceType) SetGen2cntuforceupmethod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2forceFieldGen2cntuforceupmethodMask)|(uint32(value)<<RegisterGen2forceFieldGen2cntuforceupmethodShift))
}

const (
	RegisterGen2forceFieldGen2acntuforcemodeShift = 6
	RegisterGen2forceFieldGen2acntuforcemodeMask  = 0xc0
)

// GetGen2acntuforcemode Continuous software force mode for PWM2A. 0: disabled, 1: low, 2: high, 3: disabled
func (r *RegisterGen2forceType) GetGen2acntuforcemode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2forceFieldGen2acntuforcemodeMask) >> RegisterGen2forceFieldGen2acntuforcemodeShift)
}

// SetGen2acntuforcemode Continuous software force mode for PWM2A. 0: disabled, 1: low, 2: high, 3: disabled
func (r *RegisterGen2forceType) SetGen2acntuforcemode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2forceFieldGen2acntuforcemodeMask)|(uint32(value)<<RegisterGen2forceFieldGen2acntuforcemodeShift))
}

const (
	RegisterGen2forceFieldGen2bcntuforcemodeShift = 8
	RegisterGen2forceFieldGen2bcntuforcemodeMask  = 0x300
)

// GetGen2bcntuforcemode Continuous software force mode for PWM2B. 0: disabled, 1: low, 2: high, 3: disabled
func (r *RegisterGen2forceType) GetGen2bcntuforcemode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2forceFieldGen2bcntuforcemodeMask) >> RegisterGen2forceFieldGen2bcntuforcemodeShift)
}

// SetGen2bcntuforcemode Continuous software force mode for PWM2B. 0: disabled, 1: low, 2: high, 3: disabled
func (r *RegisterGen2forceType) SetGen2bcntuforcemode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2forceFieldGen2bcntuforcemodeMask)|(uint32(value)<<RegisterGen2forceFieldGen2bcntuforcemodeShift))
}

const (
	RegisterGen2forceFieldGen2anciforceShift = 10
	RegisterGen2forceFieldGen2anciforceMask  = 0x400
)

// GetGen2anciforce Trigger of non-continuous immediate software-force event for PWM2A, a toggle will trigger a force event.
func (r *RegisterGen2forceType) GetGen2anciforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGen2forceFieldGen2anciforceMask) != 0
}

// SetGen2anciforce Trigger of non-continuous immediate software-force event for PWM2A, a toggle will trigger a force event.
func (r *RegisterGen2forceType) SetGen2anciforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGen2forceFieldGen2anciforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGen2forceFieldGen2anciforceMask)
	}
}

const (
	RegisterGen2forceFieldGen2anciforcemodeShift = 11
	RegisterGen2forceFieldGen2anciforcemodeMask  = 0x1800
)

// GetGen2anciforcemode non-continuous immediate software force mode for PWM2A, 0: disabled, 1: low, 2: high, 3: disabled
func (r *RegisterGen2forceType) GetGen2anciforcemode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2forceFieldGen2anciforcemodeMask) >> RegisterGen2forceFieldGen2anciforcemodeShift)
}

// SetGen2anciforcemode non-continuous immediate software force mode for PWM2A, 0: disabled, 1: low, 2: high, 3: disabled
func (r *RegisterGen2forceType) SetGen2anciforcemode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2forceFieldGen2anciforcemodeMask)|(uint32(value)<<RegisterGen2forceFieldGen2anciforcemodeShift))
}

const (
	RegisterGen2forceFieldGen2bnciforceShift = 13
	RegisterGen2forceFieldGen2bnciforceMask  = 0x2000
)

// GetGen2bnciforce Trigger of non-continuous immediate software-force event for PWM2B, a toggle will trigger a force event.
func (r *RegisterGen2forceType) GetGen2bnciforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGen2forceFieldGen2bnciforceMask) != 0
}

// SetGen2bnciforce Trigger of non-continuous immediate software-force event for PWM2B, a toggle will trigger a force event.
func (r *RegisterGen2forceType) SetGen2bnciforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGen2forceFieldGen2bnciforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGen2forceFieldGen2bnciforceMask)
	}
}

const (
	RegisterGen2forceFieldGen2bnciforcemodeShift = 14
	RegisterGen2forceFieldGen2bnciforcemodeMask  = 0xc000
)

// GetGen2bnciforcemode non-continuous immediate software force mode for PWM2B, 0: disabled, 1: low, 2: high, 3: disabled
func (r *RegisterGen2forceType) GetGen2bnciforcemode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2forceFieldGen2bnciforcemodeMask) >> RegisterGen2forceFieldGen2bnciforcemodeShift)
}

// SetGen2bnciforcemode non-continuous immediate software force mode for PWM2B, 0: disabled, 1: low, 2: high, 3: disabled
func (r *RegisterGen2forceType) SetGen2bnciforcemode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2forceFieldGen2bnciforcemodeMask)|(uint32(value)<<RegisterGen2forceFieldGen2bnciforcemodeShift))
}

// RegisterGen2aType Actions triggered by events on PWM2A
type RegisterGen2aType uint32

func (r *RegisterGen2aType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGen2aType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGen2aType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGen2aType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGen2aType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGen2aFieldUtezShift = 0
	RegisterGen2aFieldUtezMask  = 0x3
)

// GetUtez Action on PWM2A triggered by event TEZ when timer increasing
func (r *RegisterGen2aType) GetUtez() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2aFieldUtezMask) >> RegisterGen2aFieldUtezShift)
}

// SetUtez Action on PWM2A triggered by event TEZ when timer increasing
func (r *RegisterGen2aType) SetUtez(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2aFieldUtezMask)|(uint32(value)<<RegisterGen2aFieldUtezShift))
}

const (
	RegisterGen2aFieldUtepShift = 2
	RegisterGen2aFieldUtepMask  = 0xc
)

// GetUtep Action on PWM2A triggered by event TEP when timer increasing
func (r *RegisterGen2aType) GetUtep() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2aFieldUtepMask) >> RegisterGen2aFieldUtepShift)
}

// SetUtep Action on PWM2A triggered by event TEP when timer increasing
func (r *RegisterGen2aType) SetUtep(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2aFieldUtepMask)|(uint32(value)<<RegisterGen2aFieldUtepShift))
}

const (
	RegisterGen2aFieldUteaShift = 4
	RegisterGen2aFieldUteaMask  = 0x30
)

// GetUtea Action on PWM2A triggered by event TEA when timer increasing
func (r *RegisterGen2aType) GetUtea() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2aFieldUteaMask) >> RegisterGen2aFieldUteaShift)
}

// SetUtea Action on PWM2A triggered by event TEA when timer increasing
func (r *RegisterGen2aType) SetUtea(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2aFieldUteaMask)|(uint32(value)<<RegisterGen2aFieldUteaShift))
}

const (
	RegisterGen2aFieldUtebShift = 6
	RegisterGen2aFieldUtebMask  = 0xc0
)

// GetUteb Action on PWM2A triggered by event TEB when timer increasing
func (r *RegisterGen2aType) GetUteb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2aFieldUtebMask) >> RegisterGen2aFieldUtebShift)
}

// SetUteb Action on PWM2A triggered by event TEB when timer increasing
func (r *RegisterGen2aType) SetUteb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2aFieldUtebMask)|(uint32(value)<<RegisterGen2aFieldUtebShift))
}

const (
	RegisterGen2aFieldUt0Shift = 8
	RegisterGen2aFieldUt0Mask  = 0x300
)

// GetUt0 Action on PWM2A triggered by event_t0 when timer increasing
func (r *RegisterGen2aType) GetUt0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2aFieldUt0Mask) >> RegisterGen2aFieldUt0Shift)
}

// SetUt0 Action on PWM2A triggered by event_t0 when timer increasing
func (r *RegisterGen2aType) SetUt0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2aFieldUt0Mask)|(uint32(value)<<RegisterGen2aFieldUt0Shift))
}

const (
	RegisterGen2aFieldUt1Shift = 10
	RegisterGen2aFieldUt1Mask  = 0xc00
)

// GetUt1 Action on PWM2A triggered by event_t1 when timer increasing
func (r *RegisterGen2aType) GetUt1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2aFieldUt1Mask) >> RegisterGen2aFieldUt1Shift)
}

// SetUt1 Action on PWM2A triggered by event_t1 when timer increasing
func (r *RegisterGen2aType) SetUt1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2aFieldUt1Mask)|(uint32(value)<<RegisterGen2aFieldUt1Shift))
}

const (
	RegisterGen2aFieldDtezShift = 12
	RegisterGen2aFieldDtezMask  = 0x3000
)

// GetDtez Action on PWM2A triggered by event TEZ when timer decreasing
func (r *RegisterGen2aType) GetDtez() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2aFieldDtezMask) >> RegisterGen2aFieldDtezShift)
}

// SetDtez Action on PWM2A triggered by event TEZ when timer decreasing
func (r *RegisterGen2aType) SetDtez(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2aFieldDtezMask)|(uint32(value)<<RegisterGen2aFieldDtezShift))
}

const (
	RegisterGen2aFieldDtepShift = 14
	RegisterGen2aFieldDtepMask  = 0xc000
)

// GetDtep Action on PWM2A triggered by event TEP when timer decreasing
func (r *RegisterGen2aType) GetDtep() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2aFieldDtepMask) >> RegisterGen2aFieldDtepShift)
}

// SetDtep Action on PWM2A triggered by event TEP when timer decreasing
func (r *RegisterGen2aType) SetDtep(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2aFieldDtepMask)|(uint32(value)<<RegisterGen2aFieldDtepShift))
}

const (
	RegisterGen2aFieldDteaShift = 16
	RegisterGen2aFieldDteaMask  = 0x30000
)

// GetDtea Action on PWM2A triggered by event TEA when timer decreasing
func (r *RegisterGen2aType) GetDtea() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2aFieldDteaMask) >> RegisterGen2aFieldDteaShift)
}

// SetDtea Action on PWM2A triggered by event TEA when timer decreasing
func (r *RegisterGen2aType) SetDtea(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2aFieldDteaMask)|(uint32(value)<<RegisterGen2aFieldDteaShift))
}

const (
	RegisterGen2aFieldDtebShift = 18
	RegisterGen2aFieldDtebMask  = 0xc0000
)

// GetDteb Action on PWM2A triggered by event TEB when timer decreasing
func (r *RegisterGen2aType) GetDteb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2aFieldDtebMask) >> RegisterGen2aFieldDtebShift)
}

// SetDteb Action on PWM2A triggered by event TEB when timer decreasing
func (r *RegisterGen2aType) SetDteb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2aFieldDtebMask)|(uint32(value)<<RegisterGen2aFieldDtebShift))
}

const (
	RegisterGen2aFieldDt0Shift = 20
	RegisterGen2aFieldDt0Mask  = 0x300000
)

// GetDt0 Action on PWM2A triggered by event_t0 when timer decreasing
func (r *RegisterGen2aType) GetDt0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2aFieldDt0Mask) >> RegisterGen2aFieldDt0Shift)
}

// SetDt0 Action on PWM2A triggered by event_t0 when timer decreasing
func (r *RegisterGen2aType) SetDt0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2aFieldDt0Mask)|(uint32(value)<<RegisterGen2aFieldDt0Shift))
}

const (
	RegisterGen2aFieldDt1Shift = 22
	RegisterGen2aFieldDt1Mask  = 0xc00000
)

// GetDt1 Action on PWM2A triggered by event_t1 when timer decreasing. 0: no change, 1: low, 2: high, 3: toggle
func (r *RegisterGen2aType) GetDt1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2aFieldDt1Mask) >> RegisterGen2aFieldDt1Shift)
}

// SetDt1 Action on PWM2A triggered by event_t1 when timer decreasing. 0: no change, 1: low, 2: high, 3: toggle
func (r *RegisterGen2aType) SetDt1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2aFieldDt1Mask)|(uint32(value)<<RegisterGen2aFieldDt1Shift))
}

// RegisterGen2bType Actions triggered by events on PWM2B
type RegisterGen2bType uint32

func (r *RegisterGen2bType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGen2bType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGen2bType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGen2bType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGen2bType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGen2bFieldUtezShift = 0
	RegisterGen2bFieldUtezMask  = 0x3
)

// GetUtez Action on PWM2B triggered by event TEZ when timer increasing
func (r *RegisterGen2bType) GetUtez() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2bFieldUtezMask) >> RegisterGen2bFieldUtezShift)
}

// SetUtez Action on PWM2B triggered by event TEZ when timer increasing
func (r *RegisterGen2bType) SetUtez(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2bFieldUtezMask)|(uint32(value)<<RegisterGen2bFieldUtezShift))
}

const (
	RegisterGen2bFieldUtepShift = 2
	RegisterGen2bFieldUtepMask  = 0xc
)

// GetUtep Action on PWM2B triggered by event TEP when timer increasing
func (r *RegisterGen2bType) GetUtep() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2bFieldUtepMask) >> RegisterGen2bFieldUtepShift)
}

// SetUtep Action on PWM2B triggered by event TEP when timer increasing
func (r *RegisterGen2bType) SetUtep(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2bFieldUtepMask)|(uint32(value)<<RegisterGen2bFieldUtepShift))
}

const (
	RegisterGen2bFieldUteaShift = 4
	RegisterGen2bFieldUteaMask  = 0x30
)

// GetUtea Action on PWM2B triggered by event TEA when timer increasing
func (r *RegisterGen2bType) GetUtea() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2bFieldUteaMask) >> RegisterGen2bFieldUteaShift)
}

// SetUtea Action on PWM2B triggered by event TEA when timer increasing
func (r *RegisterGen2bType) SetUtea(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2bFieldUteaMask)|(uint32(value)<<RegisterGen2bFieldUteaShift))
}

const (
	RegisterGen2bFieldUtebShift = 6
	RegisterGen2bFieldUtebMask  = 0xc0
)

// GetUteb Action on PWM2B triggered by event TEB when timer increasing
func (r *RegisterGen2bType) GetUteb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2bFieldUtebMask) >> RegisterGen2bFieldUtebShift)
}

// SetUteb Action on PWM2B triggered by event TEB when timer increasing
func (r *RegisterGen2bType) SetUteb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2bFieldUtebMask)|(uint32(value)<<RegisterGen2bFieldUtebShift))
}

const (
	RegisterGen2bFieldUt0Shift = 8
	RegisterGen2bFieldUt0Mask  = 0x300
)

// GetUt0 Action on PWM2B triggered by event_t0 when timer increasing
func (r *RegisterGen2bType) GetUt0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2bFieldUt0Mask) >> RegisterGen2bFieldUt0Shift)
}

// SetUt0 Action on PWM2B triggered by event_t0 when timer increasing
func (r *RegisterGen2bType) SetUt0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2bFieldUt0Mask)|(uint32(value)<<RegisterGen2bFieldUt0Shift))
}

const (
	RegisterGen2bFieldUt1Shift = 10
	RegisterGen2bFieldUt1Mask  = 0xc00
)

// GetUt1 Action on PWM2B triggered by event_t1 when timer increasing
func (r *RegisterGen2bType) GetUt1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2bFieldUt1Mask) >> RegisterGen2bFieldUt1Shift)
}

// SetUt1 Action on PWM2B triggered by event_t1 when timer increasing
func (r *RegisterGen2bType) SetUt1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2bFieldUt1Mask)|(uint32(value)<<RegisterGen2bFieldUt1Shift))
}

const (
	RegisterGen2bFieldDtezShift = 12
	RegisterGen2bFieldDtezMask  = 0x3000
)

// GetDtez Action on PWM2B triggered by event TEZ when timer decreasing
func (r *RegisterGen2bType) GetDtez() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2bFieldDtezMask) >> RegisterGen2bFieldDtezShift)
}

// SetDtez Action on PWM2B triggered by event TEZ when timer decreasing
func (r *RegisterGen2bType) SetDtez(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2bFieldDtezMask)|(uint32(value)<<RegisterGen2bFieldDtezShift))
}

const (
	RegisterGen2bFieldDtepShift = 14
	RegisterGen2bFieldDtepMask  = 0xc000
)

// GetDtep Action on PWM2B triggered by event TEP when timer decreasing
func (r *RegisterGen2bType) GetDtep() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2bFieldDtepMask) >> RegisterGen2bFieldDtepShift)
}

// SetDtep Action on PWM2B triggered by event TEP when timer decreasing
func (r *RegisterGen2bType) SetDtep(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2bFieldDtepMask)|(uint32(value)<<RegisterGen2bFieldDtepShift))
}

const (
	RegisterGen2bFieldDteaShift = 16
	RegisterGen2bFieldDteaMask  = 0x30000
)

// GetDtea Action on PWM2B triggered by event TEA when timer decreasing
func (r *RegisterGen2bType) GetDtea() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2bFieldDteaMask) >> RegisterGen2bFieldDteaShift)
}

// SetDtea Action on PWM2B triggered by event TEA when timer decreasing
func (r *RegisterGen2bType) SetDtea(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2bFieldDteaMask)|(uint32(value)<<RegisterGen2bFieldDteaShift))
}

const (
	RegisterGen2bFieldDtebShift = 18
	RegisterGen2bFieldDtebMask  = 0xc0000
)

// GetDteb Action on PWM2B triggered by event TEB when timer decreasing
func (r *RegisterGen2bType) GetDteb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2bFieldDtebMask) >> RegisterGen2bFieldDtebShift)
}

// SetDteb Action on PWM2B triggered by event TEB when timer decreasing
func (r *RegisterGen2bType) SetDteb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2bFieldDtebMask)|(uint32(value)<<RegisterGen2bFieldDtebShift))
}

const (
	RegisterGen2bFieldDt0Shift = 20
	RegisterGen2bFieldDt0Mask  = 0x300000
)

// GetDt0 Action on PWM2B triggered by event_t0 when timer decreasing
func (r *RegisterGen2bType) GetDt0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2bFieldDt0Mask) >> RegisterGen2bFieldDt0Shift)
}

// SetDt0 Action on PWM2B triggered by event_t0 when timer decreasing
func (r *RegisterGen2bType) SetDt0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2bFieldDt0Mask)|(uint32(value)<<RegisterGen2bFieldDt0Shift))
}

const (
	RegisterGen2bFieldDt1Shift = 22
	RegisterGen2bFieldDt1Mask  = 0xc00000
)

// GetDt1 Action on PWM2B triggered by event_t1 when timer decreasing. 0: no change, 1: low, 2: high, 3: toggle
func (r *RegisterGen2bType) GetDt1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2bFieldDt1Mask) >> RegisterGen2bFieldDt1Shift)
}

// SetDt1 Action on PWM2B triggered by event_t1 when timer decreasing. 0: no change, 1: low, 2: high, 3: toggle
func (r *RegisterGen2bType) SetDt1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2bFieldDt1Mask)|(uint32(value)<<RegisterGen2bFieldDt1Shift))
}

// RegisterDb2cfgType dead time type selection and configuration
type RegisterDb2cfgType uint32

func (r *RegisterDb2cfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDb2cfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDb2cfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDb2cfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDb2cfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDb2cfgFieldDb2fedupmethodShift = 0
	RegisterDb2cfgFieldDb2fedupmethodMask  = 0xf
)

// GetDb2fedupmethod Update method for FED (falling edge delay) active register. 0: immediate, bit0: tez, bit1: tep, bit2: sync, bit3: freeze
func (r *RegisterDb2cfgType) GetDb2fedupmethod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDb2cfgFieldDb2fedupmethodMask) >> RegisterDb2cfgFieldDb2fedupmethodShift)
}

// SetDb2fedupmethod Update method for FED (falling edge delay) active register. 0: immediate, bit0: tez, bit1: tep, bit2: sync, bit3: freeze
func (r *RegisterDb2cfgType) SetDb2fedupmethod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDb2cfgFieldDb2fedupmethodMask)|(uint32(value)<<RegisterDb2cfgFieldDb2fedupmethodShift))
}

const (
	RegisterDb2cfgFieldDb2redupmethodShift = 4
	RegisterDb2cfgFieldDb2redupmethodMask  = 0xf0
)

// GetDb2redupmethod Update method for RED (rising edge delay) active register. 0: immediate, bit0: tez, bit1: tep, bit2: sync, bit3: freeze
func (r *RegisterDb2cfgType) GetDb2redupmethod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDb2cfgFieldDb2redupmethodMask) >> RegisterDb2cfgFieldDb2redupmethodShift)
}

// SetDb2redupmethod Update method for RED (rising edge delay) active register. 0: immediate, bit0: tez, bit1: tep, bit2: sync, bit3: freeze
func (r *RegisterDb2cfgType) SetDb2redupmethod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDb2cfgFieldDb2redupmethodMask)|(uint32(value)<<RegisterDb2cfgFieldDb2redupmethodShift))
}

const (
	RegisterDb2cfgFieldDb2debmodeShift = 8
	RegisterDb2cfgFieldDb2debmodeMask  = 0x100
)

// GetDb2debmode S8 in documentation, dual-edge B mode, 0: fed/red take effect on different path separately, 1: fed/red take effect on B path, A out is in bypass or dulpB mode
func (r *RegisterDb2cfgType) GetDb2debmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDb2cfgFieldDb2debmodeMask) != 0
}

// SetDb2debmode S8 in documentation, dual-edge B mode, 0: fed/red take effect on different path separately, 1: fed/red take effect on B path, A out is in bypass or dulpB mode
func (r *RegisterDb2cfgType) SetDb2debmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDb2cfgFieldDb2debmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDb2cfgFieldDb2debmodeMask)
	}
}

const (
	RegisterDb2cfgFieldDb2aoutswapShift = 9
	RegisterDb2cfgFieldDb2aoutswapMask  = 0x200
)

// GetDb2aoutswap S6 in documentation
func (r *RegisterDb2cfgType) GetDb2aoutswap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDb2cfgFieldDb2aoutswapMask) != 0
}

// SetDb2aoutswap S6 in documentation
func (r *RegisterDb2cfgType) SetDb2aoutswap(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDb2cfgFieldDb2aoutswapMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDb2cfgFieldDb2aoutswapMask)
	}
}

const (
	RegisterDb2cfgFieldDb2boutswapShift = 10
	RegisterDb2cfgFieldDb2boutswapMask  = 0x400
)

// GetDb2boutswap S7 in documentation
func (r *RegisterDb2cfgType) GetDb2boutswap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDb2cfgFieldDb2boutswapMask) != 0
}

// SetDb2boutswap S7 in documentation
func (r *RegisterDb2cfgType) SetDb2boutswap(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDb2cfgFieldDb2boutswapMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDb2cfgFieldDb2boutswapMask)
	}
}

const (
	RegisterDb2cfgFieldDb2redinselShift = 11
	RegisterDb2cfgFieldDb2redinselMask  = 0x800
)

// GetDb2redinsel S4 in documentation
func (r *RegisterDb2cfgType) GetDb2redinsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDb2cfgFieldDb2redinselMask) != 0
}

// SetDb2redinsel S4 in documentation
func (r *RegisterDb2cfgType) SetDb2redinsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDb2cfgFieldDb2redinselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDb2cfgFieldDb2redinselMask)
	}
}

const (
	RegisterDb2cfgFieldDb2fedinselShift = 12
	RegisterDb2cfgFieldDb2fedinselMask  = 0x1000
)

// GetDb2fedinsel S5 in documentation
func (r *RegisterDb2cfgType) GetDb2fedinsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDb2cfgFieldDb2fedinselMask) != 0
}

// SetDb2fedinsel S5 in documentation
func (r *RegisterDb2cfgType) SetDb2fedinsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDb2cfgFieldDb2fedinselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDb2cfgFieldDb2fedinselMask)
	}
}

const (
	RegisterDb2cfgFieldDb2redoutinvertShift = 13
	RegisterDb2cfgFieldDb2redoutinvertMask  = 0x2000
)

// GetDb2redoutinvert S2 in documentation
func (r *RegisterDb2cfgType) GetDb2redoutinvert() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDb2cfgFieldDb2redoutinvertMask) != 0
}

// SetDb2redoutinvert S2 in documentation
func (r *RegisterDb2cfgType) SetDb2redoutinvert(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDb2cfgFieldDb2redoutinvertMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDb2cfgFieldDb2redoutinvertMask)
	}
}

const (
	RegisterDb2cfgFieldDb2fedoutinvertShift = 14
	RegisterDb2cfgFieldDb2fedoutinvertMask  = 0x4000
)

// GetDb2fedoutinvert S3 in documentation
func (r *RegisterDb2cfgType) GetDb2fedoutinvert() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDb2cfgFieldDb2fedoutinvertMask) != 0
}

// SetDb2fedoutinvert S3 in documentation
func (r *RegisterDb2cfgType) SetDb2fedoutinvert(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDb2cfgFieldDb2fedoutinvertMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDb2cfgFieldDb2fedoutinvertMask)
	}
}

const (
	RegisterDb2cfgFieldDb2aoutbypassShift = 15
	RegisterDb2cfgFieldDb2aoutbypassMask  = 0x8000
)

// GetDb2aoutbypass S1 in documentation
func (r *RegisterDb2cfgType) GetDb2aoutbypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDb2cfgFieldDb2aoutbypassMask) != 0
}

// SetDb2aoutbypass S1 in documentation
func (r *RegisterDb2cfgType) SetDb2aoutbypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDb2cfgFieldDb2aoutbypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDb2cfgFieldDb2aoutbypassMask)
	}
}

const (
	RegisterDb2cfgFieldDb2boutbypassShift = 16
	RegisterDb2cfgFieldDb2boutbypassMask  = 0x10000
)

// GetDb2boutbypass S0 in documentation
func (r *RegisterDb2cfgType) GetDb2boutbypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDb2cfgFieldDb2boutbypassMask) != 0
}

// SetDb2boutbypass S0 in documentation
func (r *RegisterDb2cfgType) SetDb2boutbypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDb2cfgFieldDb2boutbypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDb2cfgFieldDb2boutbypassMask)
	}
}

const (
	RegisterDb2cfgFieldDb2clkselShift = 17
	RegisterDb2cfgFieldDb2clkselMask  = 0x20000
)

// GetDb2clksel Dead time generator 2 clock selection. 0: PWM_clk, 1: PT_clk
func (r *RegisterDb2cfgType) GetDb2clksel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDb2cfgFieldDb2clkselMask) != 0
}

// SetDb2clksel Dead time generator 2 clock selection. 0: PWM_clk, 1: PT_clk
func (r *RegisterDb2cfgType) SetDb2clksel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDb2cfgFieldDb2clkselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDb2cfgFieldDb2clkselMask)
	}
}

// RegisterDb2fedcfgType Shadow register for falling edge delay (FED).
type RegisterDb2fedcfgType uint32

func (r *RegisterDb2fedcfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDb2fedcfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDb2fedcfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDb2fedcfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDb2fedcfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDb2fedcfgFieldDb2fedShift = 0
	RegisterDb2fedcfgFieldDb2fedMask  = 0xffff
)

// GetDb2fed Shadow register for FED
func (r *RegisterDb2fedcfgType) GetDb2fed() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDb2fedcfgFieldDb2fedMask) >> RegisterDb2fedcfgFieldDb2fedShift)
}

// SetDb2fed Shadow register for FED
func (r *RegisterDb2fedcfgType) SetDb2fed(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDb2fedcfgFieldDb2fedMask)|(uint32(value)<<RegisterDb2fedcfgFieldDb2fedShift))
}

// RegisterDb2redcfgType Shadow register for rising edge delay (RED).
type RegisterDb2redcfgType uint32

func (r *RegisterDb2redcfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDb2redcfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDb2redcfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDb2redcfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDb2redcfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDb2redcfgFieldDb2redShift = 0
	RegisterDb2redcfgFieldDb2redMask  = 0xffff
)

// GetDb2red Shadow register for RED
func (r *RegisterDb2redcfgType) GetDb2red() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDb2redcfgFieldDb2redMask) >> RegisterDb2redcfgFieldDb2redShift)
}

// SetDb2red Shadow register for RED
func (r *RegisterDb2redcfgType) SetDb2red(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDb2redcfgFieldDb2redMask)|(uint32(value)<<RegisterDb2redcfgFieldDb2redShift))
}

// RegisterChopper2cfgType Carrier enable and configuratoin
type RegisterChopper2cfgType uint32

func (r *RegisterChopper2cfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterChopper2cfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterChopper2cfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterChopper2cfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterChopper2cfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterChopper2cfgFieldChopper2enShift = 0
	RegisterChopper2cfgFieldChopper2enMask  = 0x1
)

// GetChopper2en When set, carrier0 function is enabled. When cleared, carrier0 is bypassed
func (r *RegisterChopper2cfgType) GetChopper2en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChopper2cfgFieldChopper2enMask) != 0
}

// SetChopper2en When set, carrier0 function is enabled. When cleared, carrier0 is bypassed
func (r *RegisterChopper2cfgType) SetChopper2en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChopper2cfgFieldChopper2enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChopper2cfgFieldChopper2enMask)
	}
}

const (
	RegisterChopper2cfgFieldChopper2prescaleShift = 1
	RegisterChopper2cfgFieldChopper2prescaleMask  = 0x1e
)

// GetChopper2prescale PWM carrier0 clock (PC_clk) prescale value. Period of PC_clk = period of PWM_clk * (PWM_CARRIER0_PRESCALE + 1)
func (r *RegisterChopper2cfgType) GetChopper2prescale() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterChopper2cfgFieldChopper2prescaleMask) >> RegisterChopper2cfgFieldChopper2prescaleShift)
}

// SetChopper2prescale PWM carrier0 clock (PC_clk) prescale value. Period of PC_clk = period of PWM_clk * (PWM_CARRIER0_PRESCALE + 1)
func (r *RegisterChopper2cfgType) SetChopper2prescale(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChopper2cfgFieldChopper2prescaleMask)|(uint32(value)<<RegisterChopper2cfgFieldChopper2prescaleShift))
}

const (
	RegisterChopper2cfgFieldChopper2dutyShift = 5
	RegisterChopper2cfgFieldChopper2dutyMask  = 0xe0
)

// GetChopper2duty carrier duty selection. Duty = PWM_CARRIER0_DUTY / 8
func (r *RegisterChopper2cfgType) GetChopper2duty() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterChopper2cfgFieldChopper2dutyMask) >> RegisterChopper2cfgFieldChopper2dutyShift)
}

// SetChopper2duty carrier duty selection. Duty = PWM_CARRIER0_DUTY / 8
func (r *RegisterChopper2cfgType) SetChopper2duty(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChopper2cfgFieldChopper2dutyMask)|(uint32(value)<<RegisterChopper2cfgFieldChopper2dutyShift))
}

const (
	RegisterChopper2cfgFieldChopper2oshtwthShift = 8
	RegisterChopper2cfgFieldChopper2oshtwthMask  = 0xf00
)

// GetChopper2oshtwth width of the fist pulse in number of periods of the carrier
func (r *RegisterChopper2cfgType) GetChopper2oshtwth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterChopper2cfgFieldChopper2oshtwthMask) >> RegisterChopper2cfgFieldChopper2oshtwthShift)
}

// SetChopper2oshtwth width of the fist pulse in number of periods of the carrier
func (r *RegisterChopper2cfgType) SetChopper2oshtwth(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChopper2cfgFieldChopper2oshtwthMask)|(uint32(value)<<RegisterChopper2cfgFieldChopper2oshtwthShift))
}

const (
	RegisterChopper2cfgFieldChopper2outinvertShift = 12
	RegisterChopper2cfgFieldChopper2outinvertMask  = 0x1000
)

// GetChopper2outinvert when set, invert the output of PWM2A and PWM2B for this submodule
func (r *RegisterChopper2cfgType) GetChopper2outinvert() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChopper2cfgFieldChopper2outinvertMask) != 0
}

// SetChopper2outinvert when set, invert the output of PWM2A and PWM2B for this submodule
func (r *RegisterChopper2cfgType) SetChopper2outinvert(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChopper2cfgFieldChopper2outinvertMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChopper2cfgFieldChopper2outinvertMask)
	}
}

const (
	RegisterChopper2cfgFieldChopper2ininvertShift = 13
	RegisterChopper2cfgFieldChopper2ininvertMask  = 0x2000
)

// GetChopper2ininvert when set, invert the input of PWM2A and PWM2B for this submodule
func (r *RegisterChopper2cfgType) GetChopper2ininvert() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChopper2cfgFieldChopper2ininvertMask) != 0
}

// SetChopper2ininvert when set, invert the input of PWM2A and PWM2B for this submodule
func (r *RegisterChopper2cfgType) SetChopper2ininvert(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChopper2cfgFieldChopper2ininvertMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChopper2cfgFieldChopper2ininvertMask)
	}
}

// RegisterTz2cfg0Type Actions on PWM2A and PWM2B trip events
type RegisterTz2cfg0Type uint32

func (r *RegisterTz2cfg0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTz2cfg0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTz2cfg0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTz2cfg0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTz2cfg0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTz2cfg0FieldTz2swcbcShift = 0
	RegisterTz2cfg0FieldTz2swcbcMask  = 0x1
)

// GetTz2swcbc Enable register for software force cycle-by-cycle mode action. 0: disable, 1: enable
func (r *RegisterTz2cfg0Type) GetTz2swcbc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTz2cfg0FieldTz2swcbcMask) != 0
}

// SetTz2swcbc Enable register for software force cycle-by-cycle mode action. 0: disable, 1: enable
func (r *RegisterTz2cfg0Type) SetTz2swcbc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTz2cfg0FieldTz2swcbcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTz2cfg0FieldTz2swcbcMask)
	}
}

const (
	RegisterTz2cfg0FieldTz2f2cbcShift = 1
	RegisterTz2cfg0FieldTz2f2cbcMask  = 0x2
)

// GetTz2f2cbc event_f2 will trigger cycle-by-cycle mode action. 0: disable, 1: enable
func (r *RegisterTz2cfg0Type) GetTz2f2cbc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTz2cfg0FieldTz2f2cbcMask) != 0
}

// SetTz2f2cbc event_f2 will trigger cycle-by-cycle mode action. 0: disable, 1: enable
func (r *RegisterTz2cfg0Type) SetTz2f2cbc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTz2cfg0FieldTz2f2cbcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTz2cfg0FieldTz2f2cbcMask)
	}
}

const (
	RegisterTz2cfg0FieldTz2f1cbcShift = 2
	RegisterTz2cfg0FieldTz2f1cbcMask  = 0x4
)

// GetTz2f1cbc event_f1 will trigger cycle-by-cycle mode action. 0: disable, 1: enable
func (r *RegisterTz2cfg0Type) GetTz2f1cbc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTz2cfg0FieldTz2f1cbcMask) != 0
}

// SetTz2f1cbc event_f1 will trigger cycle-by-cycle mode action. 0: disable, 1: enable
func (r *RegisterTz2cfg0Type) SetTz2f1cbc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTz2cfg0FieldTz2f1cbcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTz2cfg0FieldTz2f1cbcMask)
	}
}

const (
	RegisterTz2cfg0FieldTz2f0cbcShift = 3
	RegisterTz2cfg0FieldTz2f0cbcMask  = 0x8
)

// GetTz2f0cbc event_f0 will trigger cycle-by-cycle mode action. 0: disable, 1: enable
func (r *RegisterTz2cfg0Type) GetTz2f0cbc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTz2cfg0FieldTz2f0cbcMask) != 0
}

// SetTz2f0cbc event_f0 will trigger cycle-by-cycle mode action. 0: disable, 1: enable
func (r *RegisterTz2cfg0Type) SetTz2f0cbc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTz2cfg0FieldTz2f0cbcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTz2cfg0FieldTz2f0cbcMask)
	}
}

const (
	RegisterTz2cfg0FieldTz2swostShift = 4
	RegisterTz2cfg0FieldTz2swostMask  = 0x10
)

// GetTz2swost Enable register for software force one-shot mode action. 0: disable, 1: enable
func (r *RegisterTz2cfg0Type) GetTz2swost() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTz2cfg0FieldTz2swostMask) != 0
}

// SetTz2swost Enable register for software force one-shot mode action. 0: disable, 1: enable
func (r *RegisterTz2cfg0Type) SetTz2swost(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTz2cfg0FieldTz2swostMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTz2cfg0FieldTz2swostMask)
	}
}

const (
	RegisterTz2cfg0FieldTz2f2ostShift = 5
	RegisterTz2cfg0FieldTz2f2ostMask  = 0x20
)

// GetTz2f2ost event_f2 will trigger one-shot mode action. 0: disable, 1: enable
func (r *RegisterTz2cfg0Type) GetTz2f2ost() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTz2cfg0FieldTz2f2ostMask) != 0
}

// SetTz2f2ost event_f2 will trigger one-shot mode action. 0: disable, 1: enable
func (r *RegisterTz2cfg0Type) SetTz2f2ost(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTz2cfg0FieldTz2f2ostMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTz2cfg0FieldTz2f2ostMask)
	}
}

const (
	RegisterTz2cfg0FieldTz2f1ostShift = 6
	RegisterTz2cfg0FieldTz2f1ostMask  = 0x40
)

// GetTz2f1ost event_f1 will trigger one-shot mode action. 0: disable, 1: enable
func (r *RegisterTz2cfg0Type) GetTz2f1ost() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTz2cfg0FieldTz2f1ostMask) != 0
}

// SetTz2f1ost event_f1 will trigger one-shot mode action. 0: disable, 1: enable
func (r *RegisterTz2cfg0Type) SetTz2f1ost(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTz2cfg0FieldTz2f1ostMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTz2cfg0FieldTz2f1ostMask)
	}
}

const (
	RegisterTz2cfg0FieldTz2f0ostShift = 7
	RegisterTz2cfg0FieldTz2f0ostMask  = 0x80
)

// GetTz2f0ost event_f0 will trigger one-shot mode action. 0: disable, 1: enable
func (r *RegisterTz2cfg0Type) GetTz2f0ost() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTz2cfg0FieldTz2f0ostMask) != 0
}

// SetTz2f0ost event_f0 will trigger one-shot mode action. 0: disable, 1: enable
func (r *RegisterTz2cfg0Type) SetTz2f0ost(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTz2cfg0FieldTz2f0ostMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTz2cfg0FieldTz2f0ostMask)
	}
}

const (
	RegisterTz2cfg0FieldTz2acbcdShift = 8
	RegisterTz2cfg0FieldTz2acbcdMask  = 0x300
)

// GetTz2acbcd Cycle-by-cycle mode action on PWM2A when fault event occurs and timer is decreasing. 0: do nothing, 1: force lo, 2: force hi, 3: toggle
func (r *RegisterTz2cfg0Type) GetTz2acbcd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTz2cfg0FieldTz2acbcdMask) >> RegisterTz2cfg0FieldTz2acbcdShift)
}

// SetTz2acbcd Cycle-by-cycle mode action on PWM2A when fault event occurs and timer is decreasing. 0: do nothing, 1: force lo, 2: force hi, 3: toggle
func (r *RegisterTz2cfg0Type) SetTz2acbcd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTz2cfg0FieldTz2acbcdMask)|(uint32(value)<<RegisterTz2cfg0FieldTz2acbcdShift))
}

const (
	RegisterTz2cfg0FieldTz2acbcuShift = 10
	RegisterTz2cfg0FieldTz2acbcuMask  = 0xc00
)

// GetTz2acbcu Cycle-by-cycle mode action on PWM2A when fault event occurs and timer is increasing. 0: do nothing, 1: force lo, 2: force hi, 3: toggle
func (r *RegisterTz2cfg0Type) GetTz2acbcu() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTz2cfg0FieldTz2acbcuMask) >> RegisterTz2cfg0FieldTz2acbcuShift)
}

// SetTz2acbcu Cycle-by-cycle mode action on PWM2A when fault event occurs and timer is increasing. 0: do nothing, 1: force lo, 2: force hi, 3: toggle
func (r *RegisterTz2cfg0Type) SetTz2acbcu(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTz2cfg0FieldTz2acbcuMask)|(uint32(value)<<RegisterTz2cfg0FieldTz2acbcuShift))
}

const (
	RegisterTz2cfg0FieldTz2aostdShift = 12
	RegisterTz2cfg0FieldTz2aostdMask  = 0x3000
)

// GetTz2aostd One-shot mode action on PWM2A when fault event occurs and timer is decreasing. 0: do nothing, 1: force lo, 2: force hi, 3: toggle
func (r *RegisterTz2cfg0Type) GetTz2aostd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTz2cfg0FieldTz2aostdMask) >> RegisterTz2cfg0FieldTz2aostdShift)
}

// SetTz2aostd One-shot mode action on PWM2A when fault event occurs and timer is decreasing. 0: do nothing, 1: force lo, 2: force hi, 3: toggle
func (r *RegisterTz2cfg0Type) SetTz2aostd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTz2cfg0FieldTz2aostdMask)|(uint32(value)<<RegisterTz2cfg0FieldTz2aostdShift))
}

const (
	RegisterTz2cfg0FieldTz2aostuShift = 14
	RegisterTz2cfg0FieldTz2aostuMask  = 0xc000
)

// GetTz2aostu One-shot mode action on PWM2A when fault event occurs and timer is increasing. 0: do nothing, 1: force lo, 2: force hi, 3: toggle
func (r *RegisterTz2cfg0Type) GetTz2aostu() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTz2cfg0FieldTz2aostuMask) >> RegisterTz2cfg0FieldTz2aostuShift)
}

// SetTz2aostu One-shot mode action on PWM2A when fault event occurs and timer is increasing. 0: do nothing, 1: force lo, 2: force hi, 3: toggle
func (r *RegisterTz2cfg0Type) SetTz2aostu(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTz2cfg0FieldTz2aostuMask)|(uint32(value)<<RegisterTz2cfg0FieldTz2aostuShift))
}

const (
	RegisterTz2cfg0FieldTz2bcbcdShift = 16
	RegisterTz2cfg0FieldTz2bcbcdMask  = 0x30000
)

// GetTz2bcbcd Cycle-by-cycle mode action on PWM2B when fault event occurs and timer is decreasing. 0: do nothing, 1: force lo, 2: force hi, 3: toggle
func (r *RegisterTz2cfg0Type) GetTz2bcbcd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTz2cfg0FieldTz2bcbcdMask) >> RegisterTz2cfg0FieldTz2bcbcdShift)
}

// SetTz2bcbcd Cycle-by-cycle mode action on PWM2B when fault event occurs and timer is decreasing. 0: do nothing, 1: force lo, 2: force hi, 3: toggle
func (r *RegisterTz2cfg0Type) SetTz2bcbcd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTz2cfg0FieldTz2bcbcdMask)|(uint32(value)<<RegisterTz2cfg0FieldTz2bcbcdShift))
}

const (
	RegisterTz2cfg0FieldTz2bcbcuShift = 18
	RegisterTz2cfg0FieldTz2bcbcuMask  = 0xc0000
)

// GetTz2bcbcu Cycle-by-cycle mode action on PWM2B when fault event occurs and timer is increasing. 0: do nothing, 1: force lo, 2: force hi, 3: toggle
func (r *RegisterTz2cfg0Type) GetTz2bcbcu() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTz2cfg0FieldTz2bcbcuMask) >> RegisterTz2cfg0FieldTz2bcbcuShift)
}

// SetTz2bcbcu Cycle-by-cycle mode action on PWM2B when fault event occurs and timer is increasing. 0: do nothing, 1: force lo, 2: force hi, 3: toggle
func (r *RegisterTz2cfg0Type) SetTz2bcbcu(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTz2cfg0FieldTz2bcbcuMask)|(uint32(value)<<RegisterTz2cfg0FieldTz2bcbcuShift))
}

const (
	RegisterTz2cfg0FieldTz2bostdShift = 20
	RegisterTz2cfg0FieldTz2bostdMask  = 0x300000
)

// GetTz2bostd One-shot mode action on PWM2B when fault event occurs and timer is decreasing. 0: do nothing, 1: force lo, 2: force hi, 3: toggle
func (r *RegisterTz2cfg0Type) GetTz2bostd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTz2cfg0FieldTz2bostdMask) >> RegisterTz2cfg0FieldTz2bostdShift)
}

// SetTz2bostd One-shot mode action on PWM2B when fault event occurs and timer is decreasing. 0: do nothing, 1: force lo, 2: force hi, 3: toggle
func (r *RegisterTz2cfg0Type) SetTz2bostd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTz2cfg0FieldTz2bostdMask)|(uint32(value)<<RegisterTz2cfg0FieldTz2bostdShift))
}

const (
	RegisterTz2cfg0FieldTz2bostuShift = 22
	RegisterTz2cfg0FieldTz2bostuMask  = 0xc00000
)

// GetTz2bostu One-shot mode action on PWM2B when fault event occurs and timer is increasing. 0: do nothing, 1: force lo, 2: force hi, 3: toggle
func (r *RegisterTz2cfg0Type) GetTz2bostu() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTz2cfg0FieldTz2bostuMask) >> RegisterTz2cfg0FieldTz2bostuShift)
}

// SetTz2bostu One-shot mode action on PWM2B when fault event occurs and timer is increasing. 0: do nothing, 1: force lo, 2: force hi, 3: toggle
func (r *RegisterTz2cfg0Type) SetTz2bostu(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTz2cfg0FieldTz2bostuMask)|(uint32(value)<<RegisterTz2cfg0FieldTz2bostuShift))
}

// RegisterTz2cfg1Type Software triggers for fault handler actions
type RegisterTz2cfg1Type uint32

func (r *RegisterTz2cfg1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTz2cfg1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTz2cfg1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTz2cfg1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTz2cfg1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTz2cfg1FieldTz2clrostShift = 0
	RegisterTz2cfg1FieldTz2clrostMask  = 0x1
)

// GetTz2clrost a rising edge will clear on going one-shot mode action
func (r *RegisterTz2cfg1Type) GetTz2clrost() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTz2cfg1FieldTz2clrostMask) != 0
}

// SetTz2clrost a rising edge will clear on going one-shot mode action
func (r *RegisterTz2cfg1Type) SetTz2clrost(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTz2cfg1FieldTz2clrostMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTz2cfg1FieldTz2clrostMask)
	}
}

const (
	RegisterTz2cfg1FieldTz2cbcpulseShift = 1
	RegisterTz2cfg1FieldTz2cbcpulseMask  = 0x6
)

// GetTz2cbcpulse cycle-by-cycle mode action refresh moment selection. Bit0: TEZ, bit1:TEP
func (r *RegisterTz2cfg1Type) GetTz2cbcpulse() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTz2cfg1FieldTz2cbcpulseMask) >> RegisterTz2cfg1FieldTz2cbcpulseShift)
}

// SetTz2cbcpulse cycle-by-cycle mode action refresh moment selection. Bit0: TEZ, bit1:TEP
func (r *RegisterTz2cfg1Type) SetTz2cbcpulse(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTz2cfg1FieldTz2cbcpulseMask)|(uint32(value)<<RegisterTz2cfg1FieldTz2cbcpulseShift))
}

const (
	RegisterTz2cfg1FieldTz2forcecbcShift = 3
	RegisterTz2cfg1FieldTz2forcecbcMask  = 0x8
)

// GetTz2forcecbc a toggle trigger a cycle-by-cycle mode action
func (r *RegisterTz2cfg1Type) GetTz2forcecbc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTz2cfg1FieldTz2forcecbcMask) != 0
}

// SetTz2forcecbc a toggle trigger a cycle-by-cycle mode action
func (r *RegisterTz2cfg1Type) SetTz2forcecbc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTz2cfg1FieldTz2forcecbcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTz2cfg1FieldTz2forcecbcMask)
	}
}

const (
	RegisterTz2cfg1FieldTz2forceostShift = 4
	RegisterTz2cfg1FieldTz2forceostMask  = 0x10
)

// GetTz2forceost a toggle (software negate its value) triggers a one-shot mode action
func (r *RegisterTz2cfg1Type) GetTz2forceost() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTz2cfg1FieldTz2forceostMask) != 0
}

// SetTz2forceost a toggle (software negate its value) triggers a one-shot mode action
func (r *RegisterTz2cfg1Type) SetTz2forceost(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTz2cfg1FieldTz2forceostMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTz2cfg1FieldTz2forceostMask)
	}
}

// RegisterTz2statusType Status of fault events.
type RegisterTz2statusType uint32

func (r *RegisterTz2statusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTz2statusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTz2statusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTz2statusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTz2statusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTz2statusFieldTz2cbconShift = 0
	RegisterTz2statusFieldTz2cbconMask  = 0x1
)

// GetTz2cbcon Set and reset by hardware. If set, a cycle-by-cycle mode action is on going
func (r *RegisterTz2statusType) GetTz2cbcon() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTz2statusFieldTz2cbconMask) != 0
}

const (
	RegisterTz2statusFieldTz2ostonShift = 1
	RegisterTz2statusFieldTz2ostonMask  = 0x2
)

// GetTz2oston Set and reset by hardware. If set, an one-shot mode action is on going
func (r *RegisterTz2statusType) GetTz2oston() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTz2statusFieldTz2ostonMask) != 0
}

// RegisterFaultdetectType Fault detection configuration and status
type RegisterFaultdetectType uint32

func (r *RegisterFaultdetectType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFaultdetectType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFaultdetectType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFaultdetectType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFaultdetectType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFaultdetectFieldF0enShift = 0
	RegisterFaultdetectFieldF0enMask  = 0x1
)

// GetF0en When set, event_f0 generation is enabled
func (r *RegisterFaultdetectType) GetF0en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFaultdetectFieldF0enMask) != 0
}

// SetF0en When set, event_f0 generation is enabled
func (r *RegisterFaultdetectType) SetF0en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFaultdetectFieldF0enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFaultdetectFieldF0enMask)
	}
}

const (
	RegisterFaultdetectFieldF1enShift = 1
	RegisterFaultdetectFieldF1enMask  = 0x2
)

// GetF1en When set, event_f1 generation is enabled
func (r *RegisterFaultdetectType) GetF1en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFaultdetectFieldF1enMask) != 0
}

// SetF1en When set, event_f1 generation is enabled
func (r *RegisterFaultdetectType) SetF1en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFaultdetectFieldF1enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFaultdetectFieldF1enMask)
	}
}

const (
	RegisterFaultdetectFieldF2enShift = 2
	RegisterFaultdetectFieldF2enMask  = 0x4
)

// GetF2en When set, event_f2 generation is enabled
func (r *RegisterFaultdetectType) GetF2en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFaultdetectFieldF2enMask) != 0
}

// SetF2en When set, event_f2 generation is enabled
func (r *RegisterFaultdetectType) SetF2en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFaultdetectFieldF2enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFaultdetectFieldF2enMask)
	}
}

const (
	RegisterFaultdetectFieldF0poleShift = 3
	RegisterFaultdetectFieldF0poleMask  = 0x8
)

// GetF0pole Set event_f0 trigger polarity on FAULT2 source from GPIO matrix. 0: level low, 1: level high
func (r *RegisterFaultdetectType) GetF0pole() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFaultdetectFieldF0poleMask) != 0
}

// SetF0pole Set event_f0 trigger polarity on FAULT2 source from GPIO matrix. 0: level low, 1: level high
func (r *RegisterFaultdetectType) SetF0pole(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFaultdetectFieldF0poleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFaultdetectFieldF0poleMask)
	}
}

const (
	RegisterFaultdetectFieldF1poleShift = 4
	RegisterFaultdetectFieldF1poleMask  = 0x10
)

// GetF1pole Set event_f1 trigger polarity on FAULT2 source from GPIO matrix. 0: level low, 1: level high
func (r *RegisterFaultdetectType) GetF1pole() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFaultdetectFieldF1poleMask) != 0
}

// SetF1pole Set event_f1 trigger polarity on FAULT2 source from GPIO matrix. 0: level low, 1: level high
func (r *RegisterFaultdetectType) SetF1pole(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFaultdetectFieldF1poleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFaultdetectFieldF1poleMask)
	}
}

const (
	RegisterFaultdetectFieldF2poleShift = 5
	RegisterFaultdetectFieldF2poleMask  = 0x20
)

// GetF2pole Set event_f2 trigger polarity on FAULT2 source from GPIO matrix. 0: level low, 1: level high
func (r *RegisterFaultdetectType) GetF2pole() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFaultdetectFieldF2poleMask) != 0
}

// SetF2pole Set event_f2 trigger polarity on FAULT2 source from GPIO matrix. 0: level low, 1: level high
func (r *RegisterFaultdetectType) SetF2pole(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFaultdetectFieldF2poleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFaultdetectFieldF2poleMask)
	}
}

const (
	RegisterFaultdetectFieldEventf0Shift = 6
	RegisterFaultdetectFieldEventf0Mask  = 0x40
)

// GetEventf0 Set and reset by hardware. If set, event_f0 is on going
func (r *RegisterFaultdetectType) GetEventf0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFaultdetectFieldEventf0Mask) != 0
}

const (
	RegisterFaultdetectFieldEventf1Shift = 7
	RegisterFaultdetectFieldEventf1Mask  = 0x80
)

// GetEventf1 Set and reset by hardware. If set, event_f1 is on going
func (r *RegisterFaultdetectType) GetEventf1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFaultdetectFieldEventf1Mask) != 0
}

const (
	RegisterFaultdetectFieldEventf2Shift = 8
	RegisterFaultdetectFieldEventf2Mask  = 0x100
)

// GetEventf2 Set and reset by hardware. If set, event_f2 is on going
func (r *RegisterFaultdetectType) GetEventf2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFaultdetectFieldEventf2Mask) != 0
}

// RegisterCaptimercfgType Configure capture timer
type RegisterCaptimercfgType uint32

func (r *RegisterCaptimercfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCaptimercfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCaptimercfgType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1f)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCaptimercfgType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1f)&^mask)
}

func (r *RegisterCaptimercfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCaptimercfgFieldCaptimerenShift = 0
	RegisterCaptimercfgFieldCaptimerenMask  = 0x1
)

// GetCaptimeren When set, capture timer incrementing under APB_clk is enabled.
func (r *RegisterCaptimercfgType) GetCaptimeren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCaptimercfgFieldCaptimerenMask) != 0
}

// SetCaptimeren When set, capture timer incrementing under APB_clk is enabled.
func (r *RegisterCaptimercfgType) SetCaptimeren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1e)|RegisterCaptimercfgFieldCaptimerenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1e)&^RegisterCaptimercfgFieldCaptimerenMask)
	}
}

const (
	RegisterCaptimercfgFieldCapsyncienShift = 1
	RegisterCaptimercfgFieldCapsyncienMask  = 0x2
)

// GetCapsyncien When set, capture timer sync is enabled.
func (r *RegisterCaptimercfgType) GetCapsyncien() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCaptimercfgFieldCapsyncienMask) != 0
}

// SetCapsyncien When set, capture timer sync is enabled.
func (r *RegisterCaptimercfgType) SetCapsyncien(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1d)|RegisterCaptimercfgFieldCapsyncienMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1d)&^RegisterCaptimercfgFieldCapsyncienMask)
	}
}

const (
	RegisterCaptimercfgFieldCapsynciselShift = 2
	RegisterCaptimercfgFieldCapsynciselMask  = 0x1c
)

// GetCapsyncisel capture module sync input selection. 0: none, 1: timer0 sync_out, 2: timer1 sync_out, 3: timer2 sync_out, 4: SYNC0 from GPIO matrix, 5: SYNC1 from GPIO matrix, 6: SYNC2 from GPIO matrix
func (r *RegisterCaptimercfgType) GetCapsyncisel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCaptimercfgFieldCapsynciselMask) >> RegisterCaptimercfgFieldCapsynciselShift)
}

// SetCapsyncisel capture module sync input selection. 0: none, 1: timer0 sync_out, 2: timer1 sync_out, 3: timer2 sync_out, 4: SYNC0 from GPIO matrix, 5: SYNC1 from GPIO matrix, 6: SYNC2 from GPIO matrix
func (r *RegisterCaptimercfgType) SetCapsyncisel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3)|(uint32(value)<<RegisterCaptimercfgFieldCapsynciselShift))
}

const (
	RegisterCaptimercfgFieldCapsyncswShift = 5
	RegisterCaptimercfgFieldCapsyncswMask  = 0x20
)

// SetCapsyncsw Write 1 will force a capture timer sync, capture timer is loaded with value in phase register.
//
// SetCapsyncsw sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCaptimercfgType) SetCapsyncsw() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1f)|RegisterCaptimercfgFieldCapsyncswMask)
}

// RegisterCaptimerphaseType Phase for capture timer sync
type RegisterCaptimerphaseType uint32

func (r *RegisterCaptimerphaseType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCaptimerphaseType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCaptimerphaseType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCaptimerphaseType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCaptimerphaseType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCaptimerphaseFieldCapphaseShift = 0
	RegisterCaptimerphaseFieldCapphaseMask  = 0xffffffff
)

// GetCapphase Phase value for capture timer sync operation.
func (r *RegisterCaptimerphaseType) GetCapphase() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCaptimerphaseFieldCapphaseMask) >> RegisterCaptimerphaseFieldCapphaseShift)
}

// SetCapphase Phase value for capture timer sync operation.
func (r *RegisterCaptimerphaseType) SetCapphase(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCaptimerphaseFieldCapphaseMask)|(uint32(value)<<RegisterCaptimerphaseFieldCapphaseShift))
}

// RegisterCapch0cfgType Capture channel 0 configuration and enable
type RegisterCapch0cfgType uint32

func (r *RegisterCapch0cfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCapch0cfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCapch0cfgType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfff)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCapch0cfgType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfff)&^mask)
}

func (r *RegisterCapch0cfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCapch0cfgFieldCap0enShift = 0
	RegisterCapch0cfgFieldCap0enMask  = 0x1
)

// GetCap0en When set, capture on channel 0 is enabled
func (r *RegisterCapch0cfgType) GetCap0en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCapch0cfgFieldCap0enMask) != 0
}

// SetCap0en When set, capture on channel 0 is enabled
func (r *RegisterCapch0cfgType) SetCap0en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffe)|RegisterCapch0cfgFieldCap0enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffe)&^RegisterCapch0cfgFieldCap0enMask)
	}
}

const (
	RegisterCapch0cfgFieldCap0modeShift = 1
	RegisterCapch0cfgFieldCap0modeMask  = 0x6
)

// GetCap0mode Edge of capture on channel 0 after prescaling. When bit0 is set to 1: enable capture on the negative edge, When bit1 is set to 1: enable capture on the positive edge.
func (r *RegisterCapch0cfgType) GetCap0mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCapch0cfgFieldCap0modeMask) >> RegisterCapch0cfgFieldCap0modeShift)
}

// SetCap0mode Edge of capture on channel 0 after prescaling. When bit0 is set to 1: enable capture on the negative edge, When bit1 is set to 1: enable capture on the positive edge.
func (r *RegisterCapch0cfgType) SetCap0mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xff9)|(uint32(value)<<RegisterCapch0cfgFieldCap0modeShift))
}

const (
	RegisterCapch0cfgFieldCap0prescaleShift = 3
	RegisterCapch0cfgFieldCap0prescaleMask  = 0x7f8
)

// GetCap0prescale Value of prescaling on possitive edge of CAP0. Prescale value = PWM_CAP0_PRESCALE + 1
func (r *RegisterCapch0cfgType) GetCap0prescale() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCapch0cfgFieldCap0prescaleMask) >> RegisterCapch0cfgFieldCap0prescaleShift)
}

// SetCap0prescale Value of prescaling on possitive edge of CAP0. Prescale value = PWM_CAP0_PRESCALE + 1
func (r *RegisterCapch0cfgType) SetCap0prescale(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x807)|(uint32(value)<<RegisterCapch0cfgFieldCap0prescaleShift))
}

const (
	RegisterCapch0cfgFieldCap0ininvertShift = 11
	RegisterCapch0cfgFieldCap0ininvertMask  = 0x800
)

// GetCap0ininvert when set, CAP0 form GPIO matrix is inverted before prescale
func (r *RegisterCapch0cfgType) GetCap0ininvert() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCapch0cfgFieldCap0ininvertMask) != 0
}

// SetCap0ininvert when set, CAP0 form GPIO matrix is inverted before prescale
func (r *RegisterCapch0cfgType) SetCap0ininvert(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ff)|RegisterCapch0cfgFieldCap0ininvertMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ff)&^RegisterCapch0cfgFieldCap0ininvertMask)
	}
}

const (
	RegisterCapch0cfgFieldCap0swShift = 12
	RegisterCapch0cfgFieldCap0swMask  = 0x1000
)

// SetCap0sw Write 1 will trigger a software forced capture on channel 0
//
// SetCap0sw sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCapch0cfgType) SetCap0sw() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfff)|RegisterCapch0cfgFieldCap0swMask)
}

// RegisterCapch1cfgType Capture channel 1 configuration and enable
type RegisterCapch1cfgType uint32

func (r *RegisterCapch1cfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCapch1cfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCapch1cfgType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfff)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCapch1cfgType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfff)&^mask)
}

func (r *RegisterCapch1cfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCapch1cfgFieldCap1enShift = 0
	RegisterCapch1cfgFieldCap1enMask  = 0x1
)

// GetCap1en When set, capture on channel 2 is enabled
func (r *RegisterCapch1cfgType) GetCap1en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCapch1cfgFieldCap1enMask) != 0
}

// SetCap1en When set, capture on channel 2 is enabled
func (r *RegisterCapch1cfgType) SetCap1en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffe)|RegisterCapch1cfgFieldCap1enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffe)&^RegisterCapch1cfgFieldCap1enMask)
	}
}

const (
	RegisterCapch1cfgFieldCap1modeShift = 1
	RegisterCapch1cfgFieldCap1modeMask  = 0x6
)

// GetCap1mode Edge of capture on channel 1 after prescaling. When bit0 is set to 1: enable capture on the negative edge, When bit1 is set to 1: enable capture on the positive edge.
func (r *RegisterCapch1cfgType) GetCap1mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCapch1cfgFieldCap1modeMask) >> RegisterCapch1cfgFieldCap1modeShift)
}

// SetCap1mode Edge of capture on channel 1 after prescaling. When bit0 is set to 1: enable capture on the negative edge, When bit1 is set to 1: enable capture on the positive edge.
func (r *RegisterCapch1cfgType) SetCap1mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xff9)|(uint32(value)<<RegisterCapch1cfgFieldCap1modeShift))
}

const (
	RegisterCapch1cfgFieldCap1prescaleShift = 3
	RegisterCapch1cfgFieldCap1prescaleMask  = 0x7f8
)

// GetCap1prescale Value of prescaling on possitive edge of CAP1. Prescale value = PWM_CAP1_PRESCALE + 1
func (r *RegisterCapch1cfgType) GetCap1prescale() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCapch1cfgFieldCap1prescaleMask) >> RegisterCapch1cfgFieldCap1prescaleShift)
}

// SetCap1prescale Value of prescaling on possitive edge of CAP1. Prescale value = PWM_CAP1_PRESCALE + 1
func (r *RegisterCapch1cfgType) SetCap1prescale(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x807)|(uint32(value)<<RegisterCapch1cfgFieldCap1prescaleShift))
}

const (
	RegisterCapch1cfgFieldCap1ininvertShift = 11
	RegisterCapch1cfgFieldCap1ininvertMask  = 0x800
)

// GetCap1ininvert when set, CAP1 form GPIO matrix is inverted before prescale
func (r *RegisterCapch1cfgType) GetCap1ininvert() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCapch1cfgFieldCap1ininvertMask) != 0
}

// SetCap1ininvert when set, CAP1 form GPIO matrix is inverted before prescale
func (r *RegisterCapch1cfgType) SetCap1ininvert(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ff)|RegisterCapch1cfgFieldCap1ininvertMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ff)&^RegisterCapch1cfgFieldCap1ininvertMask)
	}
}

const (
	RegisterCapch1cfgFieldCap1swShift = 12
	RegisterCapch1cfgFieldCap1swMask  = 0x1000
)

// SetCap1sw Write 1 will trigger a software forced capture on channel 1
//
// SetCap1sw sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCapch1cfgType) SetCap1sw() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfff)|RegisterCapch1cfgFieldCap1swMask)
}

// RegisterCapch2cfgType Capture channel 2 configuration and enable
type RegisterCapch2cfgType uint32

func (r *RegisterCapch2cfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCapch2cfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCapch2cfgType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfff)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCapch2cfgType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfff)&^mask)
}

func (r *RegisterCapch2cfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCapch2cfgFieldCap2enShift = 0
	RegisterCapch2cfgFieldCap2enMask  = 0x1
)

// GetCap2en When set, capture on channel 2 is enabled
func (r *RegisterCapch2cfgType) GetCap2en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCapch2cfgFieldCap2enMask) != 0
}

// SetCap2en When set, capture on channel 2 is enabled
func (r *RegisterCapch2cfgType) SetCap2en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffe)|RegisterCapch2cfgFieldCap2enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffe)&^RegisterCapch2cfgFieldCap2enMask)
	}
}

const (
	RegisterCapch2cfgFieldCap2modeShift = 1
	RegisterCapch2cfgFieldCap2modeMask  = 0x6
)

// GetCap2mode Edge of capture on channel 2 after prescaling. When bit0 is set to 1: enable capture on the negative edge, When bit1 is set to 1: enable capture on the positive edge.
func (r *RegisterCapch2cfgType) GetCap2mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCapch2cfgFieldCap2modeMask) >> RegisterCapch2cfgFieldCap2modeShift)
}

// SetCap2mode Edge of capture on channel 2 after prescaling. When bit0 is set to 1: enable capture on the negative edge, When bit1 is set to 1: enable capture on the positive edge.
func (r *RegisterCapch2cfgType) SetCap2mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xff9)|(uint32(value)<<RegisterCapch2cfgFieldCap2modeShift))
}

const (
	RegisterCapch2cfgFieldCap2prescaleShift = 3
	RegisterCapch2cfgFieldCap2prescaleMask  = 0x7f8
)

// GetCap2prescale Value of prescaling on possitive edge of CAP2. Prescale value = PWM_CAP2_PRESCALE + 1
func (r *RegisterCapch2cfgType) GetCap2prescale() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCapch2cfgFieldCap2prescaleMask) >> RegisterCapch2cfgFieldCap2prescaleShift)
}

// SetCap2prescale Value of prescaling on possitive edge of CAP2. Prescale value = PWM_CAP2_PRESCALE + 1
func (r *RegisterCapch2cfgType) SetCap2prescale(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x807)|(uint32(value)<<RegisterCapch2cfgFieldCap2prescaleShift))
}

const (
	RegisterCapch2cfgFieldCap2ininvertShift = 11
	RegisterCapch2cfgFieldCap2ininvertMask  = 0x800
)

// GetCap2ininvert when set, CAP2 form GPIO matrix is inverted before prescale
func (r *RegisterCapch2cfgType) GetCap2ininvert() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCapch2cfgFieldCap2ininvertMask) != 0
}

// SetCap2ininvert when set, CAP2 form GPIO matrix is inverted before prescale
func (r *RegisterCapch2cfgType) SetCap2ininvert(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ff)|RegisterCapch2cfgFieldCap2ininvertMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ff)&^RegisterCapch2cfgFieldCap2ininvertMask)
	}
}

const (
	RegisterCapch2cfgFieldCap2swShift = 12
	RegisterCapch2cfgFieldCap2swMask  = 0x1000
)

// SetCap2sw Write 1 will trigger a software forced capture on channel 2
//
// SetCap2sw sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCapch2cfgType) SetCap2sw() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfff)|RegisterCapch2cfgFieldCap2swMask)
}

// RegisterCapch0Type Value of last capture on channel 0
type RegisterCapch0Type uint32

func (r *RegisterCapch0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCapch0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCapch0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCapch0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCapch0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCapch0FieldCap0valueShift = 0
	RegisterCapch0FieldCap0valueMask  = 0xffffffff
)

// GetCap0value Value of last capture on channel 0
func (r *RegisterCapch0Type) GetCap0value() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCapch0FieldCap0valueMask) >> RegisterCapch0FieldCap0valueShift)
}

// RegisterCapch1Type Value of last capture on channel 1
type RegisterCapch1Type uint32

func (r *RegisterCapch1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCapch1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCapch1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCapch1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCapch1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCapch1FieldCap1valueShift = 0
	RegisterCapch1FieldCap1valueMask  = 0xffffffff
)

// GetCap1value Value of last capture on channel 1
func (r *RegisterCapch1Type) GetCap1value() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCapch1FieldCap1valueMask) >> RegisterCapch1FieldCap1valueShift)
}

// RegisterCapch2Type Value of last capture on channel 2
type RegisterCapch2Type uint32

func (r *RegisterCapch2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCapch2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCapch2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCapch2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCapch2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCapch2FieldCap2valueShift = 0
	RegisterCapch2FieldCap2valueMask  = 0xffffffff
)

// GetCap2value Value of last capture on channel 2
func (r *RegisterCapch2Type) GetCap2value() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCapch2FieldCap2valueMask) >> RegisterCapch2FieldCap2valueShift)
}

// RegisterCapstatusType Edge of last capture trigger
type RegisterCapstatusType uint32

func (r *RegisterCapstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCapstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCapstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCapstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCapstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCapstatusFieldCap0edgeShift = 0
	RegisterCapstatusFieldCap0edgeMask  = 0x1
)

// GetCap0edge Edge of last capture trigger on channel 0, 0: posedge, 1: negedge
func (r *RegisterCapstatusType) GetCap0edge() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCapstatusFieldCap0edgeMask) != 0
}

const (
	RegisterCapstatusFieldCap1edgeShift = 1
	RegisterCapstatusFieldCap1edgeMask  = 0x2
)

// GetCap1edge Edge of last capture trigger on channel 1, 0: posedge, 1: negedge
func (r *RegisterCapstatusType) GetCap1edge() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCapstatusFieldCap1edgeMask) != 0
}

const (
	RegisterCapstatusFieldCap2edgeShift = 2
	RegisterCapstatusFieldCap2edgeMask  = 0x4
)

// GetCap2edge Edge of last capture trigger on channel 2, 0: posedge, 1: negedge
func (r *RegisterCapstatusType) GetCap2edge() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCapstatusFieldCap2edgeMask) != 0
}

// RegisterUpdatecfgType Enable update.
type RegisterUpdatecfgType uint32

func (r *RegisterUpdatecfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUpdatecfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUpdatecfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUpdatecfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUpdatecfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUpdatecfgFieldGlobalupenShift = 0
	RegisterUpdatecfgFieldGlobalupenMask  = 0x1
)

// GetGlobalupen The global enable of update of all active registers in MCPWM module
func (r *RegisterUpdatecfgType) GetGlobalupen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUpdatecfgFieldGlobalupenMask) != 0
}

// SetGlobalupen The global enable of update of all active registers in MCPWM module
func (r *RegisterUpdatecfgType) SetGlobalupen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUpdatecfgFieldGlobalupenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUpdatecfgFieldGlobalupenMask)
	}
}

const (
	RegisterUpdatecfgFieldGlobalforceupShift = 1
	RegisterUpdatecfgFieldGlobalforceupMask  = 0x2
)

// GetGlobalforceup a toggle (software invert its value) will trigger a forced update of all active registers in MCPWM module
func (r *RegisterUpdatecfgType) GetGlobalforceup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUpdatecfgFieldGlobalforceupMask) != 0
}

// SetGlobalforceup a toggle (software invert its value) will trigger a forced update of all active registers in MCPWM module
func (r *RegisterUpdatecfgType) SetGlobalforceup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUpdatecfgFieldGlobalforceupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUpdatecfgFieldGlobalforceupMask)
	}
}

const (
	RegisterUpdatecfgFieldOp0upenShift = 2
	RegisterUpdatecfgFieldOp0upenMask  = 0x4
)

// GetOp0upen When set and PWM_GLOBAL_UP_EN is set, update of active registers in PWM operator 0 are enabled
func (r *RegisterUpdatecfgType) GetOp0upen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUpdatecfgFieldOp0upenMask) != 0
}

// SetOp0upen When set and PWM_GLOBAL_UP_EN is set, update of active registers in PWM operator 0 are enabled
func (r *RegisterUpdatecfgType) SetOp0upen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUpdatecfgFieldOp0upenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUpdatecfgFieldOp0upenMask)
	}
}

const (
	RegisterUpdatecfgFieldOp0forceupShift = 3
	RegisterUpdatecfgFieldOp0forceupMask  = 0x8
)

// GetOp0forceup a toggle (software invert its value) will trigger a forced update of active registers in PWM operator 0
func (r *RegisterUpdatecfgType) GetOp0forceup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUpdatecfgFieldOp0forceupMask) != 0
}

// SetOp0forceup a toggle (software invert its value) will trigger a forced update of active registers in PWM operator 0
func (r *RegisterUpdatecfgType) SetOp0forceup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUpdatecfgFieldOp0forceupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUpdatecfgFieldOp0forceupMask)
	}
}

const (
	RegisterUpdatecfgFieldOp1upenShift = 4
	RegisterUpdatecfgFieldOp1upenMask  = 0x10
)

// GetOp1upen When set and PWM_GLOBAL_UP_EN is set, update of active registers in PWM operator 1 are enabled
func (r *RegisterUpdatecfgType) GetOp1upen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUpdatecfgFieldOp1upenMask) != 0
}

// SetOp1upen When set and PWM_GLOBAL_UP_EN is set, update of active registers in PWM operator 1 are enabled
func (r *RegisterUpdatecfgType) SetOp1upen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUpdatecfgFieldOp1upenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUpdatecfgFieldOp1upenMask)
	}
}

const (
	RegisterUpdatecfgFieldOp1forceupShift = 5
	RegisterUpdatecfgFieldOp1forceupMask  = 0x20
)

// GetOp1forceup a toggle (software invert its value) will trigger a forced update of active registers in PWM operator 1
func (r *RegisterUpdatecfgType) GetOp1forceup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUpdatecfgFieldOp1forceupMask) != 0
}

// SetOp1forceup a toggle (software invert its value) will trigger a forced update of active registers in PWM operator 1
func (r *RegisterUpdatecfgType) SetOp1forceup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUpdatecfgFieldOp1forceupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUpdatecfgFieldOp1forceupMask)
	}
}

const (
	RegisterUpdatecfgFieldOp2upenShift = 6
	RegisterUpdatecfgFieldOp2upenMask  = 0x40
)

// GetOp2upen When set and PWM_GLOBAL_UP_EN is set, update of active registers in PWM operator 2 are enabled
func (r *RegisterUpdatecfgType) GetOp2upen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUpdatecfgFieldOp2upenMask) != 0
}

// SetOp2upen When set and PWM_GLOBAL_UP_EN is set, update of active registers in PWM operator 2 are enabled
func (r *RegisterUpdatecfgType) SetOp2upen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUpdatecfgFieldOp2upenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUpdatecfgFieldOp2upenMask)
	}
}

const (
	RegisterUpdatecfgFieldOp2forceupShift = 7
	RegisterUpdatecfgFieldOp2forceupMask  = 0x80
)

// GetOp2forceup a toggle (software invert its value) will trigger a forced update of active registers in PWM operator 2
func (r *RegisterUpdatecfgType) GetOp2forceup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUpdatecfgFieldOp2forceupMask) != 0
}

// SetOp2forceup a toggle (software invert its value) will trigger a forced update of active registers in PWM operator 2
func (r *RegisterUpdatecfgType) SetOp2forceup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUpdatecfgFieldOp2forceupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUpdatecfgFieldOp2forceupMask)
	}
}

// RegisterIntenaType Interrupt enable bits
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
	RegisterIntenaFieldTimer0stopintenaShift = 0
	RegisterIntenaFieldTimer0stopintenaMask  = 0x1
)

// GetTimer0stopintena The enable bit for the interrupt triggered when the timer 0 stops.
func (r *RegisterIntenaType) GetTimer0stopintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTimer0stopintenaMask) != 0
}

// SetTimer0stopintena The enable bit for the interrupt triggered when the timer 0 stops.
func (r *RegisterIntenaType) SetTimer0stopintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTimer0stopintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTimer0stopintenaMask)
	}
}

const (
	RegisterIntenaFieldTimer1stopintenaShift = 1
	RegisterIntenaFieldTimer1stopintenaMask  = 0x2
)

// GetTimer1stopintena The enable bit for the interrupt triggered when the timer 1 stops.
func (r *RegisterIntenaType) GetTimer1stopintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTimer1stopintenaMask) != 0
}

// SetTimer1stopintena The enable bit for the interrupt triggered when the timer 1 stops.
func (r *RegisterIntenaType) SetTimer1stopintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTimer1stopintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTimer1stopintenaMask)
	}
}

const (
	RegisterIntenaFieldTimer2stopintenaShift = 2
	RegisterIntenaFieldTimer2stopintenaMask  = 0x4
)

// GetTimer2stopintena The enable bit for the interrupt triggered when the timer 2 stops.
func (r *RegisterIntenaType) GetTimer2stopintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTimer2stopintenaMask) != 0
}

// SetTimer2stopintena The enable bit for the interrupt triggered when the timer 2 stops.
func (r *RegisterIntenaType) SetTimer2stopintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTimer2stopintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTimer2stopintenaMask)
	}
}

const (
	RegisterIntenaFieldTimer0tezintenaShift = 3
	RegisterIntenaFieldTimer0tezintenaMask  = 0x8
)

// GetTimer0tezintena The enable bit for the interrupt triggered by a PWM timer 0 TEZ event.
func (r *RegisterIntenaType) GetTimer0tezintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTimer0tezintenaMask) != 0
}

// SetTimer0tezintena The enable bit for the interrupt triggered by a PWM timer 0 TEZ event.
func (r *RegisterIntenaType) SetTimer0tezintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTimer0tezintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTimer0tezintenaMask)
	}
}

const (
	RegisterIntenaFieldTimer1tezintenaShift = 4
	RegisterIntenaFieldTimer1tezintenaMask  = 0x10
)

// GetTimer1tezintena The enable bit for the interrupt triggered by a PWM timer 1 TEZ event.
func (r *RegisterIntenaType) GetTimer1tezintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTimer1tezintenaMask) != 0
}

// SetTimer1tezintena The enable bit for the interrupt triggered by a PWM timer 1 TEZ event.
func (r *RegisterIntenaType) SetTimer1tezintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTimer1tezintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTimer1tezintenaMask)
	}
}

const (
	RegisterIntenaFieldTimer2tezintenaShift = 5
	RegisterIntenaFieldTimer2tezintenaMask  = 0x20
)

// GetTimer2tezintena The enable bit for the interrupt triggered by a PWM timer 2 TEZ event.
func (r *RegisterIntenaType) GetTimer2tezintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTimer2tezintenaMask) != 0
}

// SetTimer2tezintena The enable bit for the interrupt triggered by a PWM timer 2 TEZ event.
func (r *RegisterIntenaType) SetTimer2tezintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTimer2tezintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTimer2tezintenaMask)
	}
}

const (
	RegisterIntenaFieldTimer0tepintenaShift = 6
	RegisterIntenaFieldTimer0tepintenaMask  = 0x40
)

// GetTimer0tepintena The enable bit for the interrupt triggered by a PWM timer 0 TEP event.
func (r *RegisterIntenaType) GetTimer0tepintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTimer0tepintenaMask) != 0
}

// SetTimer0tepintena The enable bit for the interrupt triggered by a PWM timer 0 TEP event.
func (r *RegisterIntenaType) SetTimer0tepintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTimer0tepintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTimer0tepintenaMask)
	}
}

const (
	RegisterIntenaFieldTimer1tepintenaShift = 7
	RegisterIntenaFieldTimer1tepintenaMask  = 0x80
)

// GetTimer1tepintena The enable bit for the interrupt triggered by a PWM timer 1 TEP event.
func (r *RegisterIntenaType) GetTimer1tepintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTimer1tepintenaMask) != 0
}

// SetTimer1tepintena The enable bit for the interrupt triggered by a PWM timer 1 TEP event.
func (r *RegisterIntenaType) SetTimer1tepintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTimer1tepintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTimer1tepintenaMask)
	}
}

const (
	RegisterIntenaFieldTimer2tepintenaShift = 8
	RegisterIntenaFieldTimer2tepintenaMask  = 0x100
)

// GetTimer2tepintena The enable bit for the interrupt triggered by a PWM timer 2 TEP event.
func (r *RegisterIntenaType) GetTimer2tepintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTimer2tepintenaMask) != 0
}

// SetTimer2tepintena The enable bit for the interrupt triggered by a PWM timer 2 TEP event.
func (r *RegisterIntenaType) SetTimer2tepintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTimer2tepintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTimer2tepintenaMask)
	}
}

const (
	RegisterIntenaFieldFault0intenaShift = 9
	RegisterIntenaFieldFault0intenaMask  = 0x200
)

// GetFault0intena The enable bit for the interrupt triggered when event_f0 starts.
func (r *RegisterIntenaType) GetFault0intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldFault0intenaMask) != 0
}

// SetFault0intena The enable bit for the interrupt triggered when event_f0 starts.
func (r *RegisterIntenaType) SetFault0intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldFault0intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldFault0intenaMask)
	}
}

const (
	RegisterIntenaFieldFault1intenaShift = 10
	RegisterIntenaFieldFault1intenaMask  = 0x400
)

// GetFault1intena The enable bit for the interrupt triggered when event_f1 starts.
func (r *RegisterIntenaType) GetFault1intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldFault1intenaMask) != 0
}

// SetFault1intena The enable bit for the interrupt triggered when event_f1 starts.
func (r *RegisterIntenaType) SetFault1intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldFault1intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldFault1intenaMask)
	}
}

const (
	RegisterIntenaFieldFault2intenaShift = 11
	RegisterIntenaFieldFault2intenaMask  = 0x800
)

// GetFault2intena The enable bit for the interrupt triggered when event_f2 starts.
func (r *RegisterIntenaType) GetFault2intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldFault2intenaMask) != 0
}

// SetFault2intena The enable bit for the interrupt triggered when event_f2 starts.
func (r *RegisterIntenaType) SetFault2intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldFault2intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldFault2intenaMask)
	}
}

const (
	RegisterIntenaFieldFault0clrintenaShift = 12
	RegisterIntenaFieldFault0clrintenaMask  = 0x1000
)

// GetFault0clrintena The enable bit for the interrupt triggered when event_f0 ends.
func (r *RegisterIntenaType) GetFault0clrintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldFault0clrintenaMask) != 0
}

// SetFault0clrintena The enable bit for the interrupt triggered when event_f0 ends.
func (r *RegisterIntenaType) SetFault0clrintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldFault0clrintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldFault0clrintenaMask)
	}
}

const (
	RegisterIntenaFieldFault1clrintenaShift = 13
	RegisterIntenaFieldFault1clrintenaMask  = 0x2000
)

// GetFault1clrintena The enable bit for the interrupt triggered when event_f1 ends.
func (r *RegisterIntenaType) GetFault1clrintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldFault1clrintenaMask) != 0
}

// SetFault1clrintena The enable bit for the interrupt triggered when event_f1 ends.
func (r *RegisterIntenaType) SetFault1clrintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldFault1clrintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldFault1clrintenaMask)
	}
}

const (
	RegisterIntenaFieldFault2clrintenaShift = 14
	RegisterIntenaFieldFault2clrintenaMask  = 0x4000
)

// GetFault2clrintena The enable bit for the interrupt triggered when event_f2 ends.
func (r *RegisterIntenaType) GetFault2clrintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldFault2clrintenaMask) != 0
}

// SetFault2clrintena The enable bit for the interrupt triggered when event_f2 ends.
func (r *RegisterIntenaType) SetFault2clrintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldFault2clrintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldFault2clrintenaMask)
	}
}

const (
	RegisterIntenaFieldCmpr0teaintenaShift = 15
	RegisterIntenaFieldCmpr0teaintenaMask  = 0x8000
)

// GetCmpr0teaintena The enable bit for the interrupt triggered by a PWM operator 0 TEA event
func (r *RegisterIntenaType) GetCmpr0teaintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldCmpr0teaintenaMask) != 0
}

// SetCmpr0teaintena The enable bit for the interrupt triggered by a PWM operator 0 TEA event
func (r *RegisterIntenaType) SetCmpr0teaintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldCmpr0teaintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldCmpr0teaintenaMask)
	}
}

const (
	RegisterIntenaFieldCmpr1teaintenaShift = 16
	RegisterIntenaFieldCmpr1teaintenaMask  = 0x10000
)

// GetCmpr1teaintena The enable bit for the interrupt triggered by a PWM operator 1 TEA event
func (r *RegisterIntenaType) GetCmpr1teaintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldCmpr1teaintenaMask) != 0
}

// SetCmpr1teaintena The enable bit for the interrupt triggered by a PWM operator 1 TEA event
func (r *RegisterIntenaType) SetCmpr1teaintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldCmpr1teaintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldCmpr1teaintenaMask)
	}
}

const (
	RegisterIntenaFieldCmpr2teaintenaShift = 17
	RegisterIntenaFieldCmpr2teaintenaMask  = 0x20000
)

// GetCmpr2teaintena The enable bit for the interrupt triggered by a PWM operator 2 TEA event
func (r *RegisterIntenaType) GetCmpr2teaintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldCmpr2teaintenaMask) != 0
}

// SetCmpr2teaintena The enable bit for the interrupt triggered by a PWM operator 2 TEA event
func (r *RegisterIntenaType) SetCmpr2teaintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldCmpr2teaintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldCmpr2teaintenaMask)
	}
}

const (
	RegisterIntenaFieldCmpr0tebintenaShift = 18
	RegisterIntenaFieldCmpr0tebintenaMask  = 0x40000
)

// GetCmpr0tebintena The enable bit for the interrupt triggered by a PWM operator 0 TEB event
func (r *RegisterIntenaType) GetCmpr0tebintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldCmpr0tebintenaMask) != 0
}

// SetCmpr0tebintena The enable bit for the interrupt triggered by a PWM operator 0 TEB event
func (r *RegisterIntenaType) SetCmpr0tebintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldCmpr0tebintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldCmpr0tebintenaMask)
	}
}

const (
	RegisterIntenaFieldCmpr1tebintenaShift = 19
	RegisterIntenaFieldCmpr1tebintenaMask  = 0x80000
)

// GetCmpr1tebintena The enable bit for the interrupt triggered by a PWM operator 1 TEB event
func (r *RegisterIntenaType) GetCmpr1tebintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldCmpr1tebintenaMask) != 0
}

// SetCmpr1tebintena The enable bit for the interrupt triggered by a PWM operator 1 TEB event
func (r *RegisterIntenaType) SetCmpr1tebintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldCmpr1tebintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldCmpr1tebintenaMask)
	}
}

const (
	RegisterIntenaFieldCmpr2tebintenaShift = 20
	RegisterIntenaFieldCmpr2tebintenaMask  = 0x100000
)

// GetCmpr2tebintena The enable bit for the interrupt triggered by a PWM operator 2 TEB event
func (r *RegisterIntenaType) GetCmpr2tebintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldCmpr2tebintenaMask) != 0
}

// SetCmpr2tebintena The enable bit for the interrupt triggered by a PWM operator 2 TEB event
func (r *RegisterIntenaType) SetCmpr2tebintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldCmpr2tebintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldCmpr2tebintenaMask)
	}
}

const (
	RegisterIntenaFieldTz0cbcintenaShift = 21
	RegisterIntenaFieldTz0cbcintenaMask  = 0x200000
)

// GetTz0cbcintena The enable bit for the interrupt triggered by a cycle-by-cycle mode action on PWM0.
func (r *RegisterIntenaType) GetTz0cbcintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTz0cbcintenaMask) != 0
}

// SetTz0cbcintena The enable bit for the interrupt triggered by a cycle-by-cycle mode action on PWM0.
func (r *RegisterIntenaType) SetTz0cbcintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTz0cbcintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTz0cbcintenaMask)
	}
}

const (
	RegisterIntenaFieldTz1cbcintenaShift = 22
	RegisterIntenaFieldTz1cbcintenaMask  = 0x400000
)

// GetTz1cbcintena The enable bit for the interrupt triggered by a cycle-by-cycle mode action on PWM1.
func (r *RegisterIntenaType) GetTz1cbcintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTz1cbcintenaMask) != 0
}

// SetTz1cbcintena The enable bit for the interrupt triggered by a cycle-by-cycle mode action on PWM1.
func (r *RegisterIntenaType) SetTz1cbcintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTz1cbcintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTz1cbcintenaMask)
	}
}

const (
	RegisterIntenaFieldTz2cbcintenaShift = 23
	RegisterIntenaFieldTz2cbcintenaMask  = 0x800000
)

// GetTz2cbcintena The enable bit for the interrupt triggered by a cycle-by-cycle mode action on PWM2.
func (r *RegisterIntenaType) GetTz2cbcintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTz2cbcintenaMask) != 0
}

// SetTz2cbcintena The enable bit for the interrupt triggered by a cycle-by-cycle mode action on PWM2.
func (r *RegisterIntenaType) SetTz2cbcintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTz2cbcintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTz2cbcintenaMask)
	}
}

const (
	RegisterIntenaFieldTz0ostintenaShift = 24
	RegisterIntenaFieldTz0ostintenaMask  = 0x1000000
)

// GetTz0ostintena The enable bit for the interrupt triggered by a one-shot mode action on PWM0.
func (r *RegisterIntenaType) GetTz0ostintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTz0ostintenaMask) != 0
}

// SetTz0ostintena The enable bit for the interrupt triggered by a one-shot mode action on PWM0.
func (r *RegisterIntenaType) SetTz0ostintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTz0ostintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTz0ostintenaMask)
	}
}

const (
	RegisterIntenaFieldTz1ostintenaShift = 25
	RegisterIntenaFieldTz1ostintenaMask  = 0x2000000
)

// GetTz1ostintena The enable bit for the interrupt triggered by a one-shot mode action on PWM1.
func (r *RegisterIntenaType) GetTz1ostintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTz1ostintenaMask) != 0
}

// SetTz1ostintena The enable bit for the interrupt triggered by a one-shot mode action on PWM1.
func (r *RegisterIntenaType) SetTz1ostintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTz1ostintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTz1ostintenaMask)
	}
}

const (
	RegisterIntenaFieldTz2ostintenaShift = 26
	RegisterIntenaFieldTz2ostintenaMask  = 0x4000000
)

// GetTz2ostintena The enable bit for the interrupt triggered by a one-shot mode action on PWM2.
func (r *RegisterIntenaType) GetTz2ostintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTz2ostintenaMask) != 0
}

// SetTz2ostintena The enable bit for the interrupt triggered by a one-shot mode action on PWM2.
func (r *RegisterIntenaType) SetTz2ostintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTz2ostintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTz2ostintenaMask)
	}
}

const (
	RegisterIntenaFieldCap0intenaShift = 27
	RegisterIntenaFieldCap0intenaMask  = 0x8000000
)

// GetCap0intena The enable bit for the interrupt triggered by capture on channel 0.
func (r *RegisterIntenaType) GetCap0intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldCap0intenaMask) != 0
}

// SetCap0intena The enable bit for the interrupt triggered by capture on channel 0.
func (r *RegisterIntenaType) SetCap0intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldCap0intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldCap0intenaMask)
	}
}

const (
	RegisterIntenaFieldCap1intenaShift = 28
	RegisterIntenaFieldCap1intenaMask  = 0x10000000
)

// GetCap1intena The enable bit for the interrupt triggered by capture on channel 1.
func (r *RegisterIntenaType) GetCap1intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldCap1intenaMask) != 0
}

// SetCap1intena The enable bit for the interrupt triggered by capture on channel 1.
func (r *RegisterIntenaType) SetCap1intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldCap1intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldCap1intenaMask)
	}
}

const (
	RegisterIntenaFieldCap2intenaShift = 29
	RegisterIntenaFieldCap2intenaMask  = 0x20000000
)

// GetCap2intena The enable bit for the interrupt triggered by capture on channel 2.
func (r *RegisterIntenaType) GetCap2intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldCap2intenaMask) != 0
}

// SetCap2intena The enable bit for the interrupt triggered by capture on channel 2.
func (r *RegisterIntenaType) SetCap2intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldCap2intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldCap2intenaMask)
	}
}

// RegisterIntrawType Raw interrupt status
type RegisterIntrawType uint32

func (r *RegisterIntrawType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntrawType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntrawType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ff8000)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntrawType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ff8000)&^mask)
}

func (r *RegisterIntrawType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntrawFieldTimer0stopintrawShift = 0
	RegisterIntrawFieldTimer0stopintrawMask  = 0x1
)

// GetTimer0stopintraw The raw status bit for the interrupt triggered when the timer 0 stops.
func (r *RegisterIntrawType) GetTimer0stopintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTimer0stopintrawMask) != 0
}

// ClearTimer0stopintraw The raw status bit for the interrupt triggered when the timer 0 stops.
//
// ClearTimer0stopintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearTimer0stopintraw() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ff8000)|RegisterIntrawFieldTimer0stopintrawMask)
}

const (
	RegisterIntrawFieldTimer1stopintrawShift = 1
	RegisterIntrawFieldTimer1stopintrawMask  = 0x2
)

// GetTimer1stopintraw The raw status bit for the interrupt triggered when the timer 1 stops.
func (r *RegisterIntrawType) GetTimer1stopintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTimer1stopintrawMask) != 0
}

// ClearTimer1stopintraw The raw status bit for the interrupt triggered when the timer 1 stops.
//
// ClearTimer1stopintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearTimer1stopintraw() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ff8000)|RegisterIntrawFieldTimer1stopintrawMask)
}

const (
	RegisterIntrawFieldTimer2stopintrawShift = 2
	RegisterIntrawFieldTimer2stopintrawMask  = 0x4
)

// GetTimer2stopintraw The raw status bit for the interrupt triggered when the timer 2 stops.
func (r *RegisterIntrawType) GetTimer2stopintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTimer2stopintrawMask) != 0
}

// ClearTimer2stopintraw The raw status bit for the interrupt triggered when the timer 2 stops.
//
// ClearTimer2stopintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearTimer2stopintraw() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ff8000)|RegisterIntrawFieldTimer2stopintrawMask)
}

const (
	RegisterIntrawFieldTimer0tezintrawShift = 3
	RegisterIntrawFieldTimer0tezintrawMask  = 0x8
)

// GetTimer0tezintraw The raw status bit for the interrupt triggered by a PWM timer 0 TEZ event.
func (r *RegisterIntrawType) GetTimer0tezintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTimer0tezintrawMask) != 0
}

// ClearTimer0tezintraw The raw status bit for the interrupt triggered by a PWM timer 0 TEZ event.
//
// ClearTimer0tezintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearTimer0tezintraw() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ff8000)|RegisterIntrawFieldTimer0tezintrawMask)
}

const (
	RegisterIntrawFieldTimer1tezintrawShift = 4
	RegisterIntrawFieldTimer1tezintrawMask  = 0x10
)

// GetTimer1tezintraw The raw status bit for the interrupt triggered by a PWM timer 1 TEZ event.
func (r *RegisterIntrawType) GetTimer1tezintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTimer1tezintrawMask) != 0
}

// ClearTimer1tezintraw The raw status bit for the interrupt triggered by a PWM timer 1 TEZ event.
//
// ClearTimer1tezintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearTimer1tezintraw() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ff8000)|RegisterIntrawFieldTimer1tezintrawMask)
}

const (
	RegisterIntrawFieldTimer2tezintrawShift = 5
	RegisterIntrawFieldTimer2tezintrawMask  = 0x20
)

// GetTimer2tezintraw The raw status bit for the interrupt triggered by a PWM timer 2 TEZ event.
func (r *RegisterIntrawType) GetTimer2tezintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTimer2tezintrawMask) != 0
}

// ClearTimer2tezintraw The raw status bit for the interrupt triggered by a PWM timer 2 TEZ event.
//
// ClearTimer2tezintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearTimer2tezintraw() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ff8000)|RegisterIntrawFieldTimer2tezintrawMask)
}

const (
	RegisterIntrawFieldTimer0tepintrawShift = 6
	RegisterIntrawFieldTimer0tepintrawMask  = 0x40
)

// GetTimer0tepintraw The raw status bit for the interrupt triggered by a PWM timer 0 TEP event.
func (r *RegisterIntrawType) GetTimer0tepintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTimer0tepintrawMask) != 0
}

// ClearTimer0tepintraw The raw status bit for the interrupt triggered by a PWM timer 0 TEP event.
//
// ClearTimer0tepintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearTimer0tepintraw() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ff8000)|RegisterIntrawFieldTimer0tepintrawMask)
}

const (
	RegisterIntrawFieldTimer1tepintrawShift = 7
	RegisterIntrawFieldTimer1tepintrawMask  = 0x80
)

// GetTimer1tepintraw The raw status bit for the interrupt triggered by a PWM timer 1 TEP event.
func (r *RegisterIntrawType) GetTimer1tepintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTimer1tepintrawMask) != 0
}

// ClearTimer1tepintraw The raw status bit for the interrupt triggered by a PWM timer 1 TEP event.
//
// ClearTimer1tepintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearTimer1tepintraw() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ff8000)|RegisterIntrawFieldTimer1tepintrawMask)
}

const (
	RegisterIntrawFieldTimer2tepintrawShift = 8
	RegisterIntrawFieldTimer2tepintrawMask  = 0x100
)

// GetTimer2tepintraw The raw status bit for the interrupt triggered by a PWM timer 2 TEP event.
func (r *RegisterIntrawType) GetTimer2tepintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTimer2tepintrawMask) != 0
}

// ClearTimer2tepintraw The raw status bit for the interrupt triggered by a PWM timer 2 TEP event.
//
// ClearTimer2tepintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearTimer2tepintraw() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ff8000)|RegisterIntrawFieldTimer2tepintrawMask)
}

const (
	RegisterIntrawFieldFault0intrawShift = 9
	RegisterIntrawFieldFault0intrawMask  = 0x200
)

// GetFault0intraw The raw status bit for the interrupt triggered when event_f0 starts.
func (r *RegisterIntrawType) GetFault0intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldFault0intrawMask) != 0
}

// ClearFault0intraw The raw status bit for the interrupt triggered when event_f0 starts.
//
// ClearFault0intraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearFault0intraw() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ff8000)|RegisterIntrawFieldFault0intrawMask)
}

const (
	RegisterIntrawFieldFault1intrawShift = 10
	RegisterIntrawFieldFault1intrawMask  = 0x400
)

// GetFault1intraw The raw status bit for the interrupt triggered when event_f1 starts.
func (r *RegisterIntrawType) GetFault1intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldFault1intrawMask) != 0
}

// ClearFault1intraw The raw status bit for the interrupt triggered when event_f1 starts.
//
// ClearFault1intraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearFault1intraw() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ff8000)|RegisterIntrawFieldFault1intrawMask)
}

const (
	RegisterIntrawFieldFault2intrawShift = 11
	RegisterIntrawFieldFault2intrawMask  = 0x800
)

// GetFault2intraw The raw status bit for the interrupt triggered when event_f2 starts.
func (r *RegisterIntrawType) GetFault2intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldFault2intrawMask) != 0
}

// ClearFault2intraw The raw status bit for the interrupt triggered when event_f2 starts.
//
// ClearFault2intraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearFault2intraw() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ff8000)|RegisterIntrawFieldFault2intrawMask)
}

const (
	RegisterIntrawFieldFault0clrintrawShift = 12
	RegisterIntrawFieldFault0clrintrawMask  = 0x1000
)

// GetFault0clrintraw The raw status bit for the interrupt triggered when event_f0 ends.
func (r *RegisterIntrawType) GetFault0clrintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldFault0clrintrawMask) != 0
}

// ClearFault0clrintraw The raw status bit for the interrupt triggered when event_f0 ends.
//
// ClearFault0clrintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearFault0clrintraw() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ff8000)|RegisterIntrawFieldFault0clrintrawMask)
}

const (
	RegisterIntrawFieldFault1clrintrawShift = 13
	RegisterIntrawFieldFault1clrintrawMask  = 0x2000
)

// GetFault1clrintraw The raw status bit for the interrupt triggered when event_f1 ends.
func (r *RegisterIntrawType) GetFault1clrintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldFault1clrintrawMask) != 0
}

// ClearFault1clrintraw The raw status bit for the interrupt triggered when event_f1 ends.
//
// ClearFault1clrintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearFault1clrintraw() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ff8000)|RegisterIntrawFieldFault1clrintrawMask)
}

const (
	RegisterIntrawFieldFault2clrintrawShift = 14
	RegisterIntrawFieldFault2clrintrawMask  = 0x4000
)

// GetFault2clrintraw The raw status bit for the interrupt triggered when event_f2 ends.
func (r *RegisterIntrawType) GetFault2clrintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldFault2clrintrawMask) != 0
}

// ClearFault2clrintraw The raw status bit for the interrupt triggered when event_f2 ends.
//
// ClearFault2clrintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearFault2clrintraw() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ff8000)|RegisterIntrawFieldFault2clrintrawMask)
}

const (
	RegisterIntrawFieldCmpr0teaintrawShift = 15
	RegisterIntrawFieldCmpr0teaintrawMask  = 0x8000
)

// GetCmpr0teaintraw The raw status bit for the interrupt triggered by a PWM operator 0 TEA event
func (r *RegisterIntrawType) GetCmpr0teaintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldCmpr0teaintrawMask) != 0
}

// SetCmpr0teaintraw The raw status bit for the interrupt triggered by a PWM operator 0 TEA event
func (r *RegisterIntrawType) SetCmpr0teaintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ff0000)|RegisterIntrawFieldCmpr0teaintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ff0000)&^RegisterIntrawFieldCmpr0teaintrawMask)
	}
}

const (
	RegisterIntrawFieldCmpr1teaintrawShift = 16
	RegisterIntrawFieldCmpr1teaintrawMask  = 0x10000
)

// GetCmpr1teaintraw The raw status bit for the interrupt triggered by a PWM operator 1 TEA event
func (r *RegisterIntrawType) GetCmpr1teaintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldCmpr1teaintrawMask) != 0
}

// SetCmpr1teaintraw The raw status bit for the interrupt triggered by a PWM operator 1 TEA event
func (r *RegisterIntrawType) SetCmpr1teaintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fe8000)|RegisterIntrawFieldCmpr1teaintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fe8000)&^RegisterIntrawFieldCmpr1teaintrawMask)
	}
}

const (
	RegisterIntrawFieldCmpr2teaintrawShift = 17
	RegisterIntrawFieldCmpr2teaintrawMask  = 0x20000
)

// GetCmpr2teaintraw The raw status bit for the interrupt triggered by a PWM operator 2 TEA event
func (r *RegisterIntrawType) GetCmpr2teaintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldCmpr2teaintrawMask) != 0
}

// SetCmpr2teaintraw The raw status bit for the interrupt triggered by a PWM operator 2 TEA event
func (r *RegisterIntrawType) SetCmpr2teaintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fd8000)|RegisterIntrawFieldCmpr2teaintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fd8000)&^RegisterIntrawFieldCmpr2teaintrawMask)
	}
}

const (
	RegisterIntrawFieldCmpr0tebintrawShift = 18
	RegisterIntrawFieldCmpr0tebintrawMask  = 0x40000
)

// GetCmpr0tebintraw The raw status bit for the interrupt triggered by a PWM operator 0 TEB event
func (r *RegisterIntrawType) GetCmpr0tebintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldCmpr0tebintrawMask) != 0
}

// SetCmpr0tebintraw The raw status bit for the interrupt triggered by a PWM operator 0 TEB event
func (r *RegisterIntrawType) SetCmpr0tebintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fb8000)|RegisterIntrawFieldCmpr0tebintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fb8000)&^RegisterIntrawFieldCmpr0tebintrawMask)
	}
}

const (
	RegisterIntrawFieldCmpr1tebintrawShift = 19
	RegisterIntrawFieldCmpr1tebintrawMask  = 0x80000
)

// GetCmpr1tebintraw The raw status bit for the interrupt triggered by a PWM operator 1 TEB event
func (r *RegisterIntrawType) GetCmpr1tebintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldCmpr1tebintrawMask) != 0
}

// SetCmpr1tebintraw The raw status bit for the interrupt triggered by a PWM operator 1 TEB event
func (r *RegisterIntrawType) SetCmpr1tebintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7f78000)|RegisterIntrawFieldCmpr1tebintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7f78000)&^RegisterIntrawFieldCmpr1tebintrawMask)
	}
}

const (
	RegisterIntrawFieldCmpr2tebintrawShift = 20
	RegisterIntrawFieldCmpr2tebintrawMask  = 0x100000
)

// GetCmpr2tebintraw The raw status bit for the interrupt triggered by a PWM operator 2 TEB event
func (r *RegisterIntrawType) GetCmpr2tebintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldCmpr2tebintrawMask) != 0
}

// SetCmpr2tebintraw The raw status bit for the interrupt triggered by a PWM operator 2 TEB event
func (r *RegisterIntrawType) SetCmpr2tebintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ef8000)|RegisterIntrawFieldCmpr2tebintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ef8000)&^RegisterIntrawFieldCmpr2tebintrawMask)
	}
}

const (
	RegisterIntrawFieldTz0cbcintrawShift = 21
	RegisterIntrawFieldTz0cbcintrawMask  = 0x200000
)

// GetTz0cbcintraw The raw status bit for the interrupt triggered by a cycle-by-cycle mode action on PWM0.
func (r *RegisterIntrawType) GetTz0cbcintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTz0cbcintrawMask) != 0
}

// SetTz0cbcintraw The raw status bit for the interrupt triggered by a cycle-by-cycle mode action on PWM0.
func (r *RegisterIntrawType) SetTz0cbcintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7df8000)|RegisterIntrawFieldTz0cbcintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7df8000)&^RegisterIntrawFieldTz0cbcintrawMask)
	}
}

const (
	RegisterIntrawFieldTz1cbcintrawShift = 22
	RegisterIntrawFieldTz1cbcintrawMask  = 0x400000
)

// GetTz1cbcintraw The raw status bit for the interrupt triggered by a cycle-by-cycle mode action on PWM1.
func (r *RegisterIntrawType) GetTz1cbcintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTz1cbcintrawMask) != 0
}

// SetTz1cbcintraw The raw status bit for the interrupt triggered by a cycle-by-cycle mode action on PWM1.
func (r *RegisterIntrawType) SetTz1cbcintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7bf8000)|RegisterIntrawFieldTz1cbcintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7bf8000)&^RegisterIntrawFieldTz1cbcintrawMask)
	}
}

const (
	RegisterIntrawFieldTz2cbcintrawShift = 23
	RegisterIntrawFieldTz2cbcintrawMask  = 0x800000
)

// GetTz2cbcintraw The raw status bit for the interrupt triggered by a cycle-by-cycle mode action on PWM2.
func (r *RegisterIntrawType) GetTz2cbcintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTz2cbcintrawMask) != 0
}

// SetTz2cbcintraw The raw status bit for the interrupt triggered by a cycle-by-cycle mode action on PWM2.
func (r *RegisterIntrawType) SetTz2cbcintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x77f8000)|RegisterIntrawFieldTz2cbcintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x77f8000)&^RegisterIntrawFieldTz2cbcintrawMask)
	}
}

const (
	RegisterIntrawFieldTz0ostintrawShift = 24
	RegisterIntrawFieldTz0ostintrawMask  = 0x1000000
)

// GetTz0ostintraw The raw status bit for the interrupt triggered by a one-shot mode action on PWM0.
func (r *RegisterIntrawType) GetTz0ostintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTz0ostintrawMask) != 0
}

// SetTz0ostintraw The raw status bit for the interrupt triggered by a one-shot mode action on PWM0.
func (r *RegisterIntrawType) SetTz0ostintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x6ff8000)|RegisterIntrawFieldTz0ostintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x6ff8000)&^RegisterIntrawFieldTz0ostintrawMask)
	}
}

const (
	RegisterIntrawFieldTz1ostintrawShift = 25
	RegisterIntrawFieldTz1ostintrawMask  = 0x2000000
)

// GetTz1ostintraw The raw status bit for the interrupt triggered by a one-shot mode action on PWM1.
func (r *RegisterIntrawType) GetTz1ostintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTz1ostintrawMask) != 0
}

// SetTz1ostintraw The raw status bit for the interrupt triggered by a one-shot mode action on PWM1.
func (r *RegisterIntrawType) SetTz1ostintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x5ff8000)|RegisterIntrawFieldTz1ostintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x5ff8000)&^RegisterIntrawFieldTz1ostintrawMask)
	}
}

const (
	RegisterIntrawFieldTz2ostintrawShift = 26
	RegisterIntrawFieldTz2ostintrawMask  = 0x4000000
)

// GetTz2ostintraw The raw status bit for the interrupt triggered by a one-shot mode action on PWM2.
func (r *RegisterIntrawType) GetTz2ostintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTz2ostintrawMask) != 0
}

// SetTz2ostintraw The raw status bit for the interrupt triggered by a one-shot mode action on PWM2.
func (r *RegisterIntrawType) SetTz2ostintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3ff8000)|RegisterIntrawFieldTz2ostintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3ff8000)&^RegisterIntrawFieldTz2ostintrawMask)
	}
}

const (
	RegisterIntrawFieldCap0intrawShift = 27
	RegisterIntrawFieldCap0intrawMask  = 0x8000000
)

// GetCap0intraw The raw status bit for the interrupt triggered by capture on channel 0.
func (r *RegisterIntrawType) GetCap0intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldCap0intrawMask) != 0
}

// ClearCap0intraw The raw status bit for the interrupt triggered by capture on channel 0.
//
// ClearCap0intraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearCap0intraw() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ff8000)|RegisterIntrawFieldCap0intrawMask)
}

const (
	RegisterIntrawFieldCap1intrawShift = 28
	RegisterIntrawFieldCap1intrawMask  = 0x10000000
)

// GetCap1intraw The raw status bit for the interrupt triggered by capture on channel 1.
func (r *RegisterIntrawType) GetCap1intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldCap1intrawMask) != 0
}

// ClearCap1intraw The raw status bit for the interrupt triggered by capture on channel 1.
//
// ClearCap1intraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearCap1intraw() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ff8000)|RegisterIntrawFieldCap1intrawMask)
}

const (
	RegisterIntrawFieldCap2intrawShift = 29
	RegisterIntrawFieldCap2intrawMask  = 0x20000000
)

// GetCap2intraw The raw status bit for the interrupt triggered by capture on channel 2.
func (r *RegisterIntrawType) GetCap2intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldCap2intrawMask) != 0
}

// ClearCap2intraw The raw status bit for the interrupt triggered by capture on channel 2.
//
// ClearCap2intraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearCap2intraw() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ff8000)|RegisterIntrawFieldCap2intrawMask)
}

// RegisterIntstType Masked interrupt status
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
	RegisterIntstFieldTimer0stopintstShift = 0
	RegisterIntstFieldTimer0stopintstMask  = 0x1
)

// GetTimer0stopintst The masked status bit for the interrupt triggered when the timer 0 stops.
func (r *RegisterIntstType) GetTimer0stopintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTimer0stopintstMask) != 0
}

const (
	RegisterIntstFieldTimer1stopintstShift = 1
	RegisterIntstFieldTimer1stopintstMask  = 0x2
)

// GetTimer1stopintst The masked status bit for the interrupt triggered when the timer 1 stops.
func (r *RegisterIntstType) GetTimer1stopintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTimer1stopintstMask) != 0
}

const (
	RegisterIntstFieldTimer2stopintstShift = 2
	RegisterIntstFieldTimer2stopintstMask  = 0x4
)

// GetTimer2stopintst The masked status bit for the interrupt triggered when the timer 2 stops.
func (r *RegisterIntstType) GetTimer2stopintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTimer2stopintstMask) != 0
}

const (
	RegisterIntstFieldTimer0tezintstShift = 3
	RegisterIntstFieldTimer0tezintstMask  = 0x8
)

// GetTimer0tezintst The masked status bit for the interrupt triggered by a PWM timer 0 TEZ event.
func (r *RegisterIntstType) GetTimer0tezintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTimer0tezintstMask) != 0
}

const (
	RegisterIntstFieldTimer1tezintstShift = 4
	RegisterIntstFieldTimer1tezintstMask  = 0x10
)

// GetTimer1tezintst The masked status bit for the interrupt triggered by a PWM timer 1 TEZ event.
func (r *RegisterIntstType) GetTimer1tezintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTimer1tezintstMask) != 0
}

const (
	RegisterIntstFieldTimer2tezintstShift = 5
	RegisterIntstFieldTimer2tezintstMask  = 0x20
)

// GetTimer2tezintst The masked status bit for the interrupt triggered by a PWM timer 2 TEZ event.
func (r *RegisterIntstType) GetTimer2tezintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTimer2tezintstMask) != 0
}

const (
	RegisterIntstFieldTimer0tepintstShift = 6
	RegisterIntstFieldTimer0tepintstMask  = 0x40
)

// GetTimer0tepintst The masked status bit for the interrupt triggered by a PWM timer 0 TEP event.
func (r *RegisterIntstType) GetTimer0tepintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTimer0tepintstMask) != 0
}

const (
	RegisterIntstFieldTimer1tepintstShift = 7
	RegisterIntstFieldTimer1tepintstMask  = 0x80
)

// GetTimer1tepintst The masked status bit for the interrupt triggered by a PWM timer 1 TEP event.
func (r *RegisterIntstType) GetTimer1tepintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTimer1tepintstMask) != 0
}

const (
	RegisterIntstFieldTimer2tepintstShift = 8
	RegisterIntstFieldTimer2tepintstMask  = 0x100
)

// GetTimer2tepintst The masked status bit for the interrupt triggered by a PWM timer 2 TEP event.
func (r *RegisterIntstType) GetTimer2tepintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTimer2tepintstMask) != 0
}

const (
	RegisterIntstFieldFault0intstShift = 9
	RegisterIntstFieldFault0intstMask  = 0x200
)

// GetFault0intst The masked status bit for the interrupt triggered when event_f0 starts.
func (r *RegisterIntstType) GetFault0intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldFault0intstMask) != 0
}

const (
	RegisterIntstFieldFault1intstShift = 10
	RegisterIntstFieldFault1intstMask  = 0x400
)

// GetFault1intst The masked status bit for the interrupt triggered when event_f1 starts.
func (r *RegisterIntstType) GetFault1intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldFault1intstMask) != 0
}

const (
	RegisterIntstFieldFault2intstShift = 11
	RegisterIntstFieldFault2intstMask  = 0x800
)

// GetFault2intst The masked status bit for the interrupt triggered when event_f2 starts.
func (r *RegisterIntstType) GetFault2intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldFault2intstMask) != 0
}

const (
	RegisterIntstFieldFault0clrintstShift = 12
	RegisterIntstFieldFault0clrintstMask  = 0x1000
)

// GetFault0clrintst The masked status bit for the interrupt triggered when event_f0 ends.
func (r *RegisterIntstType) GetFault0clrintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldFault0clrintstMask) != 0
}

const (
	RegisterIntstFieldFault1clrintstShift = 13
	RegisterIntstFieldFault1clrintstMask  = 0x2000
)

// GetFault1clrintst The masked status bit for the interrupt triggered when event_f1 ends.
func (r *RegisterIntstType) GetFault1clrintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldFault1clrintstMask) != 0
}

const (
	RegisterIntstFieldFault2clrintstShift = 14
	RegisterIntstFieldFault2clrintstMask  = 0x4000
)

// GetFault2clrintst The masked status bit for the interrupt triggered when event_f2 ends.
func (r *RegisterIntstType) GetFault2clrintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldFault2clrintstMask) != 0
}

const (
	RegisterIntstFieldCmpr0teaintstShift = 15
	RegisterIntstFieldCmpr0teaintstMask  = 0x8000
)

// GetCmpr0teaintst The masked status bit for the interrupt triggered by a PWM operator 0 TEA event
func (r *RegisterIntstType) GetCmpr0teaintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldCmpr0teaintstMask) != 0
}

const (
	RegisterIntstFieldCmpr1teaintstShift = 16
	RegisterIntstFieldCmpr1teaintstMask  = 0x10000
)

// GetCmpr1teaintst The masked status bit for the interrupt triggered by a PWM operator 1 TEA event
func (r *RegisterIntstType) GetCmpr1teaintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldCmpr1teaintstMask) != 0
}

const (
	RegisterIntstFieldCmpr2teaintstShift = 17
	RegisterIntstFieldCmpr2teaintstMask  = 0x20000
)

// GetCmpr2teaintst The masked status bit for the interrupt triggered by a PWM operator 2 TEA event
func (r *RegisterIntstType) GetCmpr2teaintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldCmpr2teaintstMask) != 0
}

const (
	RegisterIntstFieldCmpr0tebintstShift = 18
	RegisterIntstFieldCmpr0tebintstMask  = 0x40000
)

// GetCmpr0tebintst The masked status bit for the interrupt triggered by a PWM operator 0 TEB event
func (r *RegisterIntstType) GetCmpr0tebintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldCmpr0tebintstMask) != 0
}

const (
	RegisterIntstFieldCmpr1tebintstShift = 19
	RegisterIntstFieldCmpr1tebintstMask  = 0x80000
)

// GetCmpr1tebintst The masked status bit for the interrupt triggered by a PWM operator 1 TEB event
func (r *RegisterIntstType) GetCmpr1tebintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldCmpr1tebintstMask) != 0
}

const (
	RegisterIntstFieldCmpr2tebintstShift = 20
	RegisterIntstFieldCmpr2tebintstMask  = 0x100000
)

// GetCmpr2tebintst The masked status bit for the interrupt triggered by a PWM operator 2 TEB event
func (r *RegisterIntstType) GetCmpr2tebintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldCmpr2tebintstMask) != 0
}

const (
	RegisterIntstFieldTz0cbcintstShift = 21
	RegisterIntstFieldTz0cbcintstMask  = 0x200000
)

// GetTz0cbcintst The masked status bit for the interrupt triggered by a cycle-by-cycle mode action on PWM0.
func (r *RegisterIntstType) GetTz0cbcintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTz0cbcintstMask) != 0
}

const (
	RegisterIntstFieldTz1cbcintstShift = 22
	RegisterIntstFieldTz1cbcintstMask  = 0x400000
)

// GetTz1cbcintst The masked status bit for the interrupt triggered by a cycle-by-cycle mode action on PWM1.
func (r *RegisterIntstType) GetTz1cbcintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTz1cbcintstMask) != 0
}

const (
	RegisterIntstFieldTz2cbcintstShift = 23
	RegisterIntstFieldTz2cbcintstMask  = 0x800000
)

// GetTz2cbcintst The masked status bit for the interrupt triggered by a cycle-by-cycle mode action on PWM2.
func (r *RegisterIntstType) GetTz2cbcintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTz2cbcintstMask) != 0
}

const (
	RegisterIntstFieldTz0ostintstShift = 24
	RegisterIntstFieldTz0ostintstMask  = 0x1000000
)

// GetTz0ostintst The masked status bit for the interrupt triggered by a one-shot mode action on PWM0.
func (r *RegisterIntstType) GetTz0ostintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTz0ostintstMask) != 0
}

const (
	RegisterIntstFieldTz1ostintstShift = 25
	RegisterIntstFieldTz1ostintstMask  = 0x2000000
)

// GetTz1ostintst The masked status bit for the interrupt triggered by a one-shot mode action on PWM1.
func (r *RegisterIntstType) GetTz1ostintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTz1ostintstMask) != 0
}

const (
	RegisterIntstFieldTz2ostintstShift = 26
	RegisterIntstFieldTz2ostintstMask  = 0x4000000
)

// GetTz2ostintst The masked status bit for the interrupt triggered by a one-shot mode action on PWM2.
func (r *RegisterIntstType) GetTz2ostintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTz2ostintstMask) != 0
}

const (
	RegisterIntstFieldCap0intstShift = 27
	RegisterIntstFieldCap0intstMask  = 0x8000000
)

// GetCap0intst The masked status bit for the interrupt triggered by capture on channel 0.
func (r *RegisterIntstType) GetCap0intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldCap0intstMask) != 0
}

const (
	RegisterIntstFieldCap1intstShift = 28
	RegisterIntstFieldCap1intstMask  = 0x10000000
)

// GetCap1intst The masked status bit for the interrupt triggered by capture on channel 1.
func (r *RegisterIntstType) GetCap1intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldCap1intstMask) != 0
}

const (
	RegisterIntstFieldCap2intstShift = 29
	RegisterIntstFieldCap2intstMask  = 0x20000000
)

// GetCap2intst The masked status bit for the interrupt triggered by capture on channel 2.
func (r *RegisterIntstType) GetCap2intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldCap2intstMask) != 0
}

// RegisterIntclrType Interrupt clear bits
type RegisterIntclrType uint32

func (r *RegisterIntclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntclrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntclrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterIntclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntclrFieldTimer0stopintclrShift = 0
	RegisterIntclrFieldTimer0stopintclrMask  = 0x1
)

// ClearTimer0stopintclr Set this bit to clear the interrupt triggered when the timer 0 stops.
//
// ClearTimer0stopintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearTimer0stopintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldTimer0stopintclrMask)
}

const (
	RegisterIntclrFieldTimer1stopintclrShift = 1
	RegisterIntclrFieldTimer1stopintclrMask  = 0x2
)

// ClearTimer1stopintclr Set this bit to clear the interrupt triggered when the timer 1 stops.
//
// ClearTimer1stopintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearTimer1stopintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldTimer1stopintclrMask)
}

const (
	RegisterIntclrFieldTimer2stopintclrShift = 2
	RegisterIntclrFieldTimer2stopintclrMask  = 0x4
)

// ClearTimer2stopintclr Set this bit to clear the interrupt triggered when the timer 2 stops.
//
// ClearTimer2stopintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearTimer2stopintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldTimer2stopintclrMask)
}

const (
	RegisterIntclrFieldTimer0tezintclrShift = 3
	RegisterIntclrFieldTimer0tezintclrMask  = 0x8
)

// ClearTimer0tezintclr Set this bit to clear the interrupt triggered by a PWM timer 0 TEZ event.
//
// ClearTimer0tezintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearTimer0tezintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldTimer0tezintclrMask)
}

const (
	RegisterIntclrFieldTimer1tezintclrShift = 4
	RegisterIntclrFieldTimer1tezintclrMask  = 0x10
)

// ClearTimer1tezintclr Set this bit to clear the interrupt triggered by a PWM timer 1 TEZ event.
//
// ClearTimer1tezintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearTimer1tezintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldTimer1tezintclrMask)
}

const (
	RegisterIntclrFieldTimer2tezintclrShift = 5
	RegisterIntclrFieldTimer2tezintclrMask  = 0x20
)

// ClearTimer2tezintclr Set this bit to clear the interrupt triggered by a PWM timer 2 TEZ event.
//
// ClearTimer2tezintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearTimer2tezintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldTimer2tezintclrMask)
}

const (
	RegisterIntclrFieldTimer0tepintclrShift = 6
	RegisterIntclrFieldTimer0tepintclrMask  = 0x40
)

// ClearTimer0tepintclr Set this bit to clear the interrupt triggered by a PWM timer 0 TEP event.
//
// ClearTimer0tepintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearTimer0tepintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldTimer0tepintclrMask)
}

const (
	RegisterIntclrFieldTimer1tepintclrShift = 7
	RegisterIntclrFieldTimer1tepintclrMask  = 0x80
)

// ClearTimer1tepintclr Set this bit to clear the interrupt triggered by a PWM timer 1 TEP event.
//
// ClearTimer1tepintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearTimer1tepintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldTimer1tepintclrMask)
}

const (
	RegisterIntclrFieldTimer2tepintclrShift = 8
	RegisterIntclrFieldTimer2tepintclrMask  = 0x100
)

// ClearTimer2tepintclr Set this bit to clear the interrupt triggered by a PWM timer 2 TEP event.
//
// ClearTimer2tepintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearTimer2tepintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldTimer2tepintclrMask)
}

const (
	RegisterIntclrFieldFault0intclrShift = 9
	RegisterIntclrFieldFault0intclrMask  = 0x200
)

// ClearFault0intclr Set this bit to clear the interrupt triggered when event_f0 starts.
//
// ClearFault0intclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearFault0intclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldFault0intclrMask)
}

const (
	RegisterIntclrFieldFault1intclrShift = 10
	RegisterIntclrFieldFault1intclrMask  = 0x400
)

// ClearFault1intclr Set this bit to clear the interrupt triggered when event_f1 starts.
//
// ClearFault1intclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearFault1intclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldFault1intclrMask)
}

const (
	RegisterIntclrFieldFault2intclrShift = 11
	RegisterIntclrFieldFault2intclrMask  = 0x800
)

// ClearFault2intclr Set this bit to clear the interrupt triggered when event_f2 starts.
//
// ClearFault2intclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearFault2intclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldFault2intclrMask)
}

const (
	RegisterIntclrFieldFault0clrintclrShift = 12
	RegisterIntclrFieldFault0clrintclrMask  = 0x1000
)

// ClearFault0clrintclr Set this bit to clear the interrupt triggered when event_f0 ends.
//
// ClearFault0clrintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearFault0clrintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldFault0clrintclrMask)
}

const (
	RegisterIntclrFieldFault1clrintclrShift = 13
	RegisterIntclrFieldFault1clrintclrMask  = 0x2000
)

// ClearFault1clrintclr Set this bit to clear the interrupt triggered when event_f1 ends.
//
// ClearFault1clrintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearFault1clrintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldFault1clrintclrMask)
}

const (
	RegisterIntclrFieldFault2clrintclrShift = 14
	RegisterIntclrFieldFault2clrintclrMask  = 0x4000
)

// ClearFault2clrintclr Set this bit to clear the interrupt triggered when event_f2 ends.
//
// ClearFault2clrintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearFault2clrintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldFault2clrintclrMask)
}

const (
	RegisterIntclrFieldCmpr0teaintclrShift = 15
	RegisterIntclrFieldCmpr0teaintclrMask  = 0x8000
)

// SetCmpr0teaintclr Set this bit to clear the interrupt triggered by a PWM operator 0 TEA event
func (r *RegisterIntclrType) SetCmpr0teaintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldCmpr0teaintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), 0)
	}
}

const (
	RegisterIntclrFieldCmpr1teaintclrShift = 16
	RegisterIntclrFieldCmpr1teaintclrMask  = 0x10000
)

// SetCmpr1teaintclr Set this bit to clear the interrupt triggered by a PWM operator 1 TEA event
func (r *RegisterIntclrType) SetCmpr1teaintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldCmpr1teaintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), 0)
	}
}

const (
	RegisterIntclrFieldCmpr2teaintclrShift = 17
	RegisterIntclrFieldCmpr2teaintclrMask  = 0x20000
)

// SetCmpr2teaintclr Set this bit to clear the interrupt triggered by a PWM operator 2 TEA event
func (r *RegisterIntclrType) SetCmpr2teaintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldCmpr2teaintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), 0)
	}
}

const (
	RegisterIntclrFieldCmpr0tebintclrShift = 18
	RegisterIntclrFieldCmpr0tebintclrMask  = 0x40000
)

// SetCmpr0tebintclr Set this bit to clear the interrupt triggered by a PWM operator 0 TEB event
func (r *RegisterIntclrType) SetCmpr0tebintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldCmpr0tebintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), 0)
	}
}

const (
	RegisterIntclrFieldCmpr1tebintclrShift = 19
	RegisterIntclrFieldCmpr1tebintclrMask  = 0x80000
)

// SetCmpr1tebintclr Set this bit to clear the interrupt triggered by a PWM operator 1 TEB event
func (r *RegisterIntclrType) SetCmpr1tebintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldCmpr1tebintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), 0)
	}
}

const (
	RegisterIntclrFieldCmpr2tebintclrShift = 20
	RegisterIntclrFieldCmpr2tebintclrMask  = 0x100000
)

// SetCmpr2tebintclr Set this bit to clear the interrupt triggered by a PWM operator 2 TEB event
func (r *RegisterIntclrType) SetCmpr2tebintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldCmpr2tebintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), 0)
	}
}

const (
	RegisterIntclrFieldTz0cbcintclrShift = 21
	RegisterIntclrFieldTz0cbcintclrMask  = 0x200000
)

// SetTz0cbcintclr Set this bit to clear the interrupt triggered by a cycle-by-cycle mode action on PWM0.
func (r *RegisterIntclrType) SetTz0cbcintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldTz0cbcintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), 0)
	}
}

const (
	RegisterIntclrFieldTz1cbcintclrShift = 22
	RegisterIntclrFieldTz1cbcintclrMask  = 0x400000
)

// SetTz1cbcintclr Set this bit to clear the interrupt triggered by a cycle-by-cycle mode action on PWM1.
func (r *RegisterIntclrType) SetTz1cbcintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldTz1cbcintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), 0)
	}
}

const (
	RegisterIntclrFieldTz2cbcintclrShift = 23
	RegisterIntclrFieldTz2cbcintclrMask  = 0x800000
)

// SetTz2cbcintclr Set this bit to clear the interrupt triggered by a cycle-by-cycle mode action on PWM2.
func (r *RegisterIntclrType) SetTz2cbcintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldTz2cbcintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), 0)
	}
}

const (
	RegisterIntclrFieldTz0ostintclrShift = 24
	RegisterIntclrFieldTz0ostintclrMask  = 0x1000000
)

// SetTz0ostintclr Set this bit to clear the interrupt triggered by a one-shot mode action on PWM0.
func (r *RegisterIntclrType) SetTz0ostintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldTz0ostintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), 0)
	}
}

const (
	RegisterIntclrFieldTz1ostintclrShift = 25
	RegisterIntclrFieldTz1ostintclrMask  = 0x2000000
)

// SetTz1ostintclr Set this bit to clear the interrupt triggered by a one-shot mode action on PWM1.
func (r *RegisterIntclrType) SetTz1ostintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldTz1ostintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), 0)
	}
}

const (
	RegisterIntclrFieldTz2ostintclrShift = 26
	RegisterIntclrFieldTz2ostintclrMask  = 0x4000000
)

// SetTz2ostintclr Set this bit to clear the interrupt triggered by a one-shot mode action on PWM2.
func (r *RegisterIntclrType) SetTz2ostintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldTz2ostintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), 0)
	}
}

const (
	RegisterIntclrFieldCap0intclrShift = 27
	RegisterIntclrFieldCap0intclrMask  = 0x8000000
)

// ClearCap0intclr Set this bit to clear the interrupt triggered by capture on channel 0.
//
// ClearCap0intclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearCap0intclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldCap0intclrMask)
}

const (
	RegisterIntclrFieldCap1intclrShift = 28
	RegisterIntclrFieldCap1intclrMask  = 0x10000000
)

// ClearCap1intclr Set this bit to clear the interrupt triggered by capture on channel 1.
//
// ClearCap1intclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearCap1intclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldCap1intclrMask)
}

const (
	RegisterIntclrFieldCap2intclrShift = 29
	RegisterIntclrFieldCap2intclrMask  = 0x20000000
)

// ClearCap2intclr Set this bit to clear the interrupt triggered by capture on channel 2.
//
// ClearCap2intclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearCap2intclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldCap2intclrMask)
}

// RegisterClkType MCPWM APB configuration register
type RegisterClkType uint32

func (r *RegisterClkType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClkType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClkType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClkType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClkType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClkFieldEnShift = 0
	RegisterClkFieldEnMask  = 0x1
)

// GetEn Force clock on for this register file
func (r *RegisterClkType) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkFieldEnMask) != 0
}

// SetEn Force clock on for this register file
func (r *RegisterClkType) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkFieldEnMask)
	}
}

// RegisterVersionType Version register.
type RegisterVersionType uint32

func (r *RegisterVersionType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterVersionType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterVersionType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterVersionType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterVersionType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterVersionFieldDateShift = 0
	RegisterVersionFieldDateMask  = 0xfffffff
)

// GetDate Version of this register file
func (r *RegisterVersionType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterVersionFieldDateMask) >> RegisterVersionFieldDateShift)
}

// SetDate Version of this register file
func (r *RegisterVersionType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterVersionFieldDateMask)|(uint32(value)<<RegisterVersionFieldDateShift))
}
