//go:build xtensa && lx6 && atomics && (esp32 || esp32qemu)

package mcpwm0

import (
	"unsafe"
	"volatile"
)

var (
	Mcpwm0 = (*_mcpwm0)(unsafe.Pointer(uintptr(0x3ff5e000)))
	Mcpwm1 = (*_mcpwm0)(unsafe.Pointer(uintptr(0x3ff6c000)))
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
	Gen0stmpcfg      RegisterGen0stmpcfgType
	Gen0tstmpa       RegisterGen0tstmpaType
	Gen0tstmpb       RegisterGen0tstmpbType
	Gen0cfg0         RegisterGen0cfg0Type
	Gen0force        RegisterGen0forceType
	Gen0a            RegisterGen0aType
	Gen0b            RegisterGen0bType
	Dt0cfg           RegisterDt0cfgType
	Dt0fedcfg        RegisterDt0fedcfgType
	Dt0redcfg        RegisterDt0redcfgType
	Carrier0cfg      RegisterCarrier0cfgType
	Fh0cfg0          RegisterFh0cfg0Type
	Fh0cfg1          RegisterFh0cfg1Type
	Fh0status        RegisterFh0statusType
	Gen1stmpcfg      RegisterGen1stmpcfgType
	Gen1tstmpa       RegisterGen1tstmpaType
	Gen1tstmpb       RegisterGen1tstmpbType
	Gen1cfg0         RegisterGen1cfg0Type
	Gen1force        RegisterGen1forceType
	Gen1a            RegisterGen1aType
	Gen1b            RegisterGen1bType
	Dt1cfg           RegisterDt1cfgType
	Dt1fedcfg        RegisterDt1fedcfgType
	Dt1redcfg        RegisterDt1redcfgType
	Carrier1cfg      RegisterCarrier1cfgType
	Fh1cfg0          RegisterFh1cfg0Type
	Fh1cfg1          RegisterFh1cfg1Type
	Fh1status        RegisterFh1statusType
	Gen2stmpcfg      RegisterGen2stmpcfgType
	Gen2tstmpa       RegisterGen2tstmpaType
	Gen2tstmpb       RegisterGen2tstmpbType
	Gen2cfg0         RegisterGen2cfg0Type
	Gen2force        RegisterGen2forceType
	Gen2a            RegisterGen2aType
	Gen2b            RegisterGen2bType
	Dt2cfg           RegisterDt2cfgType
	Dt2fedcfg        RegisterDt2fedcfgType
	Dt2redcfg        RegisterDt2redcfgType
	Carrier2cfg      RegisterCarrier2cfgType
	Fh2cfg0          RegisterFh2cfg0Type
	Fh2cfg1          RegisterFh2cfg1Type
	Fh2status        RegisterFh2statusType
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

func (r *RegisterClkcfgType) GetClkprescale() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkcfgFieldClkprescaleMask) >> RegisterClkcfgFieldClkprescaleShift)
}

func (r *RegisterClkcfgType) SetClkprescale(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkcfgFieldClkprescaleMask)|(uint32(value)<<RegisterClkcfgFieldClkprescaleShift))
}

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

func (r *RegisterTimer0cfg0Type) GetTimer0prescale() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer0cfg0FieldTimer0prescaleMask) >> RegisterTimer0cfg0FieldTimer0prescaleShift)
}

func (r *RegisterTimer0cfg0Type) SetTimer0prescale(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer0cfg0FieldTimer0prescaleMask)|(uint32(value)<<RegisterTimer0cfg0FieldTimer0prescaleShift))
}

const (
	RegisterTimer0cfg0FieldTimer0periodShift = 8
	RegisterTimer0cfg0FieldTimer0periodMask  = 0xffff00
)

func (r *RegisterTimer0cfg0Type) GetTimer0period() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimer0cfg0FieldTimer0periodMask) >> RegisterTimer0cfg0FieldTimer0periodShift)
}

func (r *RegisterTimer0cfg0Type) SetTimer0period(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer0cfg0FieldTimer0periodMask)|(uint32(value)<<RegisterTimer0cfg0FieldTimer0periodShift))
}

const (
	RegisterTimer0cfg0FieldTimer0periodupmethodShift = 24
	RegisterTimer0cfg0FieldTimer0periodupmethodMask  = 0x3000000
)

func (r *RegisterTimer0cfg0Type) GetTimer0periodupmethod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer0cfg0FieldTimer0periodupmethodMask) >> RegisterTimer0cfg0FieldTimer0periodupmethodShift)
}

func (r *RegisterTimer0cfg0Type) SetTimer0periodupmethod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer0cfg0FieldTimer0periodupmethodMask)|(uint32(value)<<RegisterTimer0cfg0FieldTimer0periodupmethodShift))
}

type RegisterTimer0cfg1Type uint32

func (r *RegisterTimer0cfg1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimer0cfg1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimer0cfg1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimer0cfg1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimer0cfg1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimer0cfg1FieldTimer0startShift = 0
	RegisterTimer0cfg1FieldTimer0startMask  = 0x7
)

func (r *RegisterTimer0cfg1Type) GetTimer0start() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer0cfg1FieldTimer0startMask) >> RegisterTimer0cfg1FieldTimer0startShift)
}

func (r *RegisterTimer0cfg1Type) SetTimer0start(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer0cfg1FieldTimer0startMask)|(uint32(value)<<RegisterTimer0cfg1FieldTimer0startShift))
}

const (
	RegisterTimer0cfg1FieldTimer0modShift = 3
	RegisterTimer0cfg1FieldTimer0modMask  = 0x18
)

func (r *RegisterTimer0cfg1Type) GetTimer0mod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer0cfg1FieldTimer0modMask) >> RegisterTimer0cfg1FieldTimer0modShift)
}

func (r *RegisterTimer0cfg1Type) SetTimer0mod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer0cfg1FieldTimer0modMask)|(uint32(value)<<RegisterTimer0cfg1FieldTimer0modShift))
}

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

func (r *RegisterTimer0syncType) GetTimer0syncien() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimer0syncFieldTimer0syncienMask) != 0
}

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

func (r *RegisterTimer0syncType) GetSw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimer0syncFieldSwMask) != 0
}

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

func (r *RegisterTimer0syncType) GetTimer0syncosel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer0syncFieldTimer0syncoselMask) >> RegisterTimer0syncFieldTimer0syncoselShift)
}

func (r *RegisterTimer0syncType) SetTimer0syncosel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer0syncFieldTimer0syncoselMask)|(uint32(value)<<RegisterTimer0syncFieldTimer0syncoselShift))
}

const (
	RegisterTimer0syncFieldTimer0phaseShift = 4
	RegisterTimer0syncFieldTimer0phaseMask  = 0xffff0
)

func (r *RegisterTimer0syncType) GetTimer0phase() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimer0syncFieldTimer0phaseMask) >> RegisterTimer0syncFieldTimer0phaseShift)
}

func (r *RegisterTimer0syncType) SetTimer0phase(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer0syncFieldTimer0phaseMask)|(uint32(value)<<RegisterTimer0syncFieldTimer0phaseShift))
}

const (
	RegisterTimer0syncFieldTimer0phasedirectionShift = 20
	RegisterTimer0syncFieldTimer0phasedirectionMask  = 0x100000
)

func (r *RegisterTimer0syncType) GetTimer0phasedirection() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimer0syncFieldTimer0phasedirectionMask) != 0
}

func (r *RegisterTimer0syncType) SetTimer0phasedirection(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimer0syncFieldTimer0phasedirectionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimer0syncFieldTimer0phasedirectionMask)
	}
}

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

func (r *RegisterTimer0statusType) GetTimer0value() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimer0statusFieldTimer0valueMask) >> RegisterTimer0statusFieldTimer0valueShift)
}

const (
	RegisterTimer0statusFieldTimer0directionShift = 16
	RegisterTimer0statusFieldTimer0directionMask  = 0x10000
)

func (r *RegisterTimer0statusType) GetTimer0direction() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimer0statusFieldTimer0directionMask) != 0
}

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

func (r *RegisterTimer1cfg0Type) GetTimer1prescale() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer1cfg0FieldTimer1prescaleMask) >> RegisterTimer1cfg0FieldTimer1prescaleShift)
}

func (r *RegisterTimer1cfg0Type) SetTimer1prescale(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer1cfg0FieldTimer1prescaleMask)|(uint32(value)<<RegisterTimer1cfg0FieldTimer1prescaleShift))
}

const (
	RegisterTimer1cfg0FieldTimer1periodShift = 8
	RegisterTimer1cfg0FieldTimer1periodMask  = 0xffff00
)

func (r *RegisterTimer1cfg0Type) GetTimer1period() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimer1cfg0FieldTimer1periodMask) >> RegisterTimer1cfg0FieldTimer1periodShift)
}

func (r *RegisterTimer1cfg0Type) SetTimer1period(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer1cfg0FieldTimer1periodMask)|(uint32(value)<<RegisterTimer1cfg0FieldTimer1periodShift))
}

const (
	RegisterTimer1cfg0FieldTimer1periodupmethodShift = 24
	RegisterTimer1cfg0FieldTimer1periodupmethodMask  = 0x3000000
)

func (r *RegisterTimer1cfg0Type) GetTimer1periodupmethod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer1cfg0FieldTimer1periodupmethodMask) >> RegisterTimer1cfg0FieldTimer1periodupmethodShift)
}

func (r *RegisterTimer1cfg0Type) SetTimer1periodupmethod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer1cfg0FieldTimer1periodupmethodMask)|(uint32(value)<<RegisterTimer1cfg0FieldTimer1periodupmethodShift))
}

type RegisterTimer1cfg1Type uint32

func (r *RegisterTimer1cfg1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimer1cfg1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimer1cfg1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimer1cfg1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimer1cfg1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimer1cfg1FieldTimer1startShift = 0
	RegisterTimer1cfg1FieldTimer1startMask  = 0x7
)

func (r *RegisterTimer1cfg1Type) GetTimer1start() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer1cfg1FieldTimer1startMask) >> RegisterTimer1cfg1FieldTimer1startShift)
}

func (r *RegisterTimer1cfg1Type) SetTimer1start(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer1cfg1FieldTimer1startMask)|(uint32(value)<<RegisterTimer1cfg1FieldTimer1startShift))
}

const (
	RegisterTimer1cfg1FieldTimer1modShift = 3
	RegisterTimer1cfg1FieldTimer1modMask  = 0x18
)

func (r *RegisterTimer1cfg1Type) GetTimer1mod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer1cfg1FieldTimer1modMask) >> RegisterTimer1cfg1FieldTimer1modShift)
}

func (r *RegisterTimer1cfg1Type) SetTimer1mod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer1cfg1FieldTimer1modMask)|(uint32(value)<<RegisterTimer1cfg1FieldTimer1modShift))
}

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

func (r *RegisterTimer1syncType) GetTimer1syncien() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimer1syncFieldTimer1syncienMask) != 0
}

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

func (r *RegisterTimer1syncType) GetSw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimer1syncFieldSwMask) != 0
}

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

func (r *RegisterTimer1syncType) GetTimer1syncosel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer1syncFieldTimer1syncoselMask) >> RegisterTimer1syncFieldTimer1syncoselShift)
}

func (r *RegisterTimer1syncType) SetTimer1syncosel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer1syncFieldTimer1syncoselMask)|(uint32(value)<<RegisterTimer1syncFieldTimer1syncoselShift))
}

const (
	RegisterTimer1syncFieldTimer1phaseShift = 4
	RegisterTimer1syncFieldTimer1phaseMask  = 0xffff0
)

func (r *RegisterTimer1syncType) GetTimer1phase() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimer1syncFieldTimer1phaseMask) >> RegisterTimer1syncFieldTimer1phaseShift)
}

func (r *RegisterTimer1syncType) SetTimer1phase(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer1syncFieldTimer1phaseMask)|(uint32(value)<<RegisterTimer1syncFieldTimer1phaseShift))
}

const (
	RegisterTimer1syncFieldTimer1phasedirectionShift = 20
	RegisterTimer1syncFieldTimer1phasedirectionMask  = 0x100000
)

func (r *RegisterTimer1syncType) GetTimer1phasedirection() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimer1syncFieldTimer1phasedirectionMask) != 0
}

func (r *RegisterTimer1syncType) SetTimer1phasedirection(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimer1syncFieldTimer1phasedirectionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimer1syncFieldTimer1phasedirectionMask)
	}
}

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

func (r *RegisterTimer1statusType) GetTimer1value() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimer1statusFieldTimer1valueMask) >> RegisterTimer1statusFieldTimer1valueShift)
}

const (
	RegisterTimer1statusFieldTimer1directionShift = 16
	RegisterTimer1statusFieldTimer1directionMask  = 0x10000
)

func (r *RegisterTimer1statusType) GetTimer1direction() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimer1statusFieldTimer1directionMask) != 0
}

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

func (r *RegisterTimer2cfg0Type) GetTimer2prescale() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer2cfg0FieldTimer2prescaleMask) >> RegisterTimer2cfg0FieldTimer2prescaleShift)
}

func (r *RegisterTimer2cfg0Type) SetTimer2prescale(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer2cfg0FieldTimer2prescaleMask)|(uint32(value)<<RegisterTimer2cfg0FieldTimer2prescaleShift))
}

const (
	RegisterTimer2cfg0FieldTimer2periodShift = 8
	RegisterTimer2cfg0FieldTimer2periodMask  = 0xffff00
)

func (r *RegisterTimer2cfg0Type) GetTimer2period() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimer2cfg0FieldTimer2periodMask) >> RegisterTimer2cfg0FieldTimer2periodShift)
}

func (r *RegisterTimer2cfg0Type) SetTimer2period(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer2cfg0FieldTimer2periodMask)|(uint32(value)<<RegisterTimer2cfg0FieldTimer2periodShift))
}

const (
	RegisterTimer2cfg0FieldTimer2periodupmethodShift = 24
	RegisterTimer2cfg0FieldTimer2periodupmethodMask  = 0x3000000
)

func (r *RegisterTimer2cfg0Type) GetTimer2periodupmethod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer2cfg0FieldTimer2periodupmethodMask) >> RegisterTimer2cfg0FieldTimer2periodupmethodShift)
}

func (r *RegisterTimer2cfg0Type) SetTimer2periodupmethod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer2cfg0FieldTimer2periodupmethodMask)|(uint32(value)<<RegisterTimer2cfg0FieldTimer2periodupmethodShift))
}

type RegisterTimer2cfg1Type uint32

func (r *RegisterTimer2cfg1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimer2cfg1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimer2cfg1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimer2cfg1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimer2cfg1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimer2cfg1FieldTimer2startShift = 0
	RegisterTimer2cfg1FieldTimer2startMask  = 0x7
)

func (r *RegisterTimer2cfg1Type) GetTimer2start() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer2cfg1FieldTimer2startMask) >> RegisterTimer2cfg1FieldTimer2startShift)
}

func (r *RegisterTimer2cfg1Type) SetTimer2start(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer2cfg1FieldTimer2startMask)|(uint32(value)<<RegisterTimer2cfg1FieldTimer2startShift))
}

const (
	RegisterTimer2cfg1FieldTimer2modShift = 3
	RegisterTimer2cfg1FieldTimer2modMask  = 0x18
)

func (r *RegisterTimer2cfg1Type) GetTimer2mod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer2cfg1FieldTimer2modMask) >> RegisterTimer2cfg1FieldTimer2modShift)
}

func (r *RegisterTimer2cfg1Type) SetTimer2mod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer2cfg1FieldTimer2modMask)|(uint32(value)<<RegisterTimer2cfg1FieldTimer2modShift))
}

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

func (r *RegisterTimer2syncType) GetTimer2syncien() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimer2syncFieldTimer2syncienMask) != 0
}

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

func (r *RegisterTimer2syncType) GetSw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimer2syncFieldSwMask) != 0
}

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

func (r *RegisterTimer2syncType) GetTimer2syncosel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer2syncFieldTimer2syncoselMask) >> RegisterTimer2syncFieldTimer2syncoselShift)
}

func (r *RegisterTimer2syncType) SetTimer2syncosel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer2syncFieldTimer2syncoselMask)|(uint32(value)<<RegisterTimer2syncFieldTimer2syncoselShift))
}

const (
	RegisterTimer2syncFieldTimer2phaseShift = 4
	RegisterTimer2syncFieldTimer2phaseMask  = 0xffff0
)

func (r *RegisterTimer2syncType) GetTimer2phase() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimer2syncFieldTimer2phaseMask) >> RegisterTimer2syncFieldTimer2phaseShift)
}

func (r *RegisterTimer2syncType) SetTimer2phase(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer2syncFieldTimer2phaseMask)|(uint32(value)<<RegisterTimer2syncFieldTimer2phaseShift))
}

const (
	RegisterTimer2syncFieldTimer2phasedirectionShift = 20
	RegisterTimer2syncFieldTimer2phasedirectionMask  = 0x100000
)

func (r *RegisterTimer2syncType) GetTimer2phasedirection() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimer2syncFieldTimer2phasedirectionMask) != 0
}

func (r *RegisterTimer2syncType) SetTimer2phasedirection(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimer2syncFieldTimer2phasedirectionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimer2syncFieldTimer2phasedirectionMask)
	}
}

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

func (r *RegisterTimer2statusType) GetTimer2value() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimer2statusFieldTimer2valueMask) >> RegisterTimer2statusFieldTimer2valueShift)
}

const (
	RegisterTimer2statusFieldTimer2directionShift = 16
	RegisterTimer2statusFieldTimer2directionMask  = 0x10000
)

func (r *RegisterTimer2statusType) GetTimer2direction() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimer2statusFieldTimer2directionMask) != 0
}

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

func (r *RegisterTimersyncicfgType) GetTimer0syncisel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimersyncicfgFieldTimer0synciselMask) >> RegisterTimersyncicfgFieldTimer0synciselShift)
}

func (r *RegisterTimersyncicfgType) SetTimer0syncisel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimersyncicfgFieldTimer0synciselMask)|(uint32(value)<<RegisterTimersyncicfgFieldTimer0synciselShift))
}

const (
	RegisterTimersyncicfgFieldTimer1synciselShift = 3
	RegisterTimersyncicfgFieldTimer1synciselMask  = 0x38
)

func (r *RegisterTimersyncicfgType) GetTimer1syncisel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimersyncicfgFieldTimer1synciselMask) >> RegisterTimersyncicfgFieldTimer1synciselShift)
}

func (r *RegisterTimersyncicfgType) SetTimer1syncisel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimersyncicfgFieldTimer1synciselMask)|(uint32(value)<<RegisterTimersyncicfgFieldTimer1synciselShift))
}

const (
	RegisterTimersyncicfgFieldTimer2synciselShift = 6
	RegisterTimersyncicfgFieldTimer2synciselMask  = 0x1c0
)

func (r *RegisterTimersyncicfgType) GetTimer2syncisel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimersyncicfgFieldTimer2synciselMask) >> RegisterTimersyncicfgFieldTimer2synciselShift)
}

func (r *RegisterTimersyncicfgType) SetTimer2syncisel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimersyncicfgFieldTimer2synciselMask)|(uint32(value)<<RegisterTimersyncicfgFieldTimer2synciselShift))
}

const (
	RegisterTimersyncicfgFieldExternalsynci0invertShift = 9
	RegisterTimersyncicfgFieldExternalsynci0invertMask  = 0x200
)

func (r *RegisterTimersyncicfgType) GetExternalsynci0invert() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimersyncicfgFieldExternalsynci0invertMask) != 0
}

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

func (r *RegisterTimersyncicfgType) GetExternalsynci1invert() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimersyncicfgFieldExternalsynci1invertMask) != 0
}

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

func (r *RegisterTimersyncicfgType) GetExternalsynci2invert() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimersyncicfgFieldExternalsynci2invertMask) != 0
}

func (r *RegisterTimersyncicfgType) SetExternalsynci2invert(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimersyncicfgFieldExternalsynci2invertMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimersyncicfgFieldExternalsynci2invertMask)
	}
}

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

func (r *RegisterOperatortimerselType) GetOperator0timersel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOperatortimerselFieldOperator0timerselMask) >> RegisterOperatortimerselFieldOperator0timerselShift)
}

func (r *RegisterOperatortimerselType) SetOperator0timersel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOperatortimerselFieldOperator0timerselMask)|(uint32(value)<<RegisterOperatortimerselFieldOperator0timerselShift))
}

const (
	RegisterOperatortimerselFieldOperator1timerselShift = 2
	RegisterOperatortimerselFieldOperator1timerselMask  = 0xc
)

func (r *RegisterOperatortimerselType) GetOperator1timersel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOperatortimerselFieldOperator1timerselMask) >> RegisterOperatortimerselFieldOperator1timerselShift)
}

func (r *RegisterOperatortimerselType) SetOperator1timersel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOperatortimerselFieldOperator1timerselMask)|(uint32(value)<<RegisterOperatortimerselFieldOperator1timerselShift))
}

const (
	RegisterOperatortimerselFieldOperator2timerselShift = 4
	RegisterOperatortimerselFieldOperator2timerselMask  = 0x30
)

func (r *RegisterOperatortimerselType) GetOperator2timersel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOperatortimerselFieldOperator2timerselMask) >> RegisterOperatortimerselFieldOperator2timerselShift)
}

func (r *RegisterOperatortimerselType) SetOperator2timersel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOperatortimerselFieldOperator2timerselMask)|(uint32(value)<<RegisterOperatortimerselFieldOperator2timerselShift))
}

type RegisterGen0stmpcfgType uint32

func (r *RegisterGen0stmpcfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGen0stmpcfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGen0stmpcfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGen0stmpcfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGen0stmpcfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGen0stmpcfgFieldGen0aupmethodShift = 0
	RegisterGen0stmpcfgFieldGen0aupmethodMask  = 0xf
)

func (r *RegisterGen0stmpcfgType) GetGen0aupmethod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0stmpcfgFieldGen0aupmethodMask) >> RegisterGen0stmpcfgFieldGen0aupmethodShift)
}

func (r *RegisterGen0stmpcfgType) SetGen0aupmethod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0stmpcfgFieldGen0aupmethodMask)|(uint32(value)<<RegisterGen0stmpcfgFieldGen0aupmethodShift))
}

const (
	RegisterGen0stmpcfgFieldGen0bupmethodShift = 4
	RegisterGen0stmpcfgFieldGen0bupmethodMask  = 0xf0
)

func (r *RegisterGen0stmpcfgType) GetGen0bupmethod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0stmpcfgFieldGen0bupmethodMask) >> RegisterGen0stmpcfgFieldGen0bupmethodShift)
}

func (r *RegisterGen0stmpcfgType) SetGen0bupmethod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0stmpcfgFieldGen0bupmethodMask)|(uint32(value)<<RegisterGen0stmpcfgFieldGen0bupmethodShift))
}

const (
	RegisterGen0stmpcfgFieldGen0ashdwfullShift = 8
	RegisterGen0stmpcfgFieldGen0ashdwfullMask  = 0x100
)

func (r *RegisterGen0stmpcfgType) GetGen0ashdwfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGen0stmpcfgFieldGen0ashdwfullMask) != 0
}

func (r *RegisterGen0stmpcfgType) SetGen0ashdwfull(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGen0stmpcfgFieldGen0ashdwfullMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGen0stmpcfgFieldGen0ashdwfullMask)
	}
}

const (
	RegisterGen0stmpcfgFieldGen0bshdwfullShift = 9
	RegisterGen0stmpcfgFieldGen0bshdwfullMask  = 0x200
)

func (r *RegisterGen0stmpcfgType) GetGen0bshdwfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGen0stmpcfgFieldGen0bshdwfullMask) != 0
}

func (r *RegisterGen0stmpcfgType) SetGen0bshdwfull(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGen0stmpcfgFieldGen0bshdwfullMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGen0stmpcfgFieldGen0bshdwfullMask)
	}
}

type RegisterGen0tstmpaType uint32

func (r *RegisterGen0tstmpaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGen0tstmpaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGen0tstmpaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGen0tstmpaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGen0tstmpaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGen0tstmpaFieldGen0aShift = 0
	RegisterGen0tstmpaFieldGen0aMask  = 0xffff
)

func (r *RegisterGen0tstmpaType) GetGen0a() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterGen0tstmpaFieldGen0aMask) >> RegisterGen0tstmpaFieldGen0aShift)
}

func (r *RegisterGen0tstmpaType) SetGen0a(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0tstmpaFieldGen0aMask)|(uint32(value)<<RegisterGen0tstmpaFieldGen0aShift))
}

type RegisterGen0tstmpbType uint32

func (r *RegisterGen0tstmpbType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGen0tstmpbType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGen0tstmpbType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGen0tstmpbType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGen0tstmpbType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGen0tstmpbFieldGen0bShift = 0
	RegisterGen0tstmpbFieldGen0bMask  = 0xffff
)

func (r *RegisterGen0tstmpbType) GetGen0b() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterGen0tstmpbFieldGen0bMask) >> RegisterGen0tstmpbFieldGen0bShift)
}

func (r *RegisterGen0tstmpbType) SetGen0b(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0tstmpbFieldGen0bMask)|(uint32(value)<<RegisterGen0tstmpbFieldGen0bShift))
}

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

func (r *RegisterGen0cfg0Type) GetGen0cfgupmethod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0cfg0FieldGen0cfgupmethodMask) >> RegisterGen0cfg0FieldGen0cfgupmethodShift)
}

func (r *RegisterGen0cfg0Type) SetGen0cfgupmethod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0cfg0FieldGen0cfgupmethodMask)|(uint32(value)<<RegisterGen0cfg0FieldGen0cfgupmethodShift))
}

const (
	RegisterGen0cfg0FieldGen0t0selShift = 4
	RegisterGen0cfg0FieldGen0t0selMask  = 0x70
)

func (r *RegisterGen0cfg0Type) GetGen0t0sel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0cfg0FieldGen0t0selMask) >> RegisterGen0cfg0FieldGen0t0selShift)
}

func (r *RegisterGen0cfg0Type) SetGen0t0sel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0cfg0FieldGen0t0selMask)|(uint32(value)<<RegisterGen0cfg0FieldGen0t0selShift))
}

const (
	RegisterGen0cfg0FieldGen0t1selShift = 7
	RegisterGen0cfg0FieldGen0t1selMask  = 0x380
)

func (r *RegisterGen0cfg0Type) GetGen0t1sel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0cfg0FieldGen0t1selMask) >> RegisterGen0cfg0FieldGen0t1selShift)
}

func (r *RegisterGen0cfg0Type) SetGen0t1sel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0cfg0FieldGen0t1selMask)|(uint32(value)<<RegisterGen0cfg0FieldGen0t1selShift))
}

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

func (r *RegisterGen0forceType) GetGen0cntuforceupmethod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0forceFieldGen0cntuforceupmethodMask) >> RegisterGen0forceFieldGen0cntuforceupmethodShift)
}

func (r *RegisterGen0forceType) SetGen0cntuforceupmethod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0forceFieldGen0cntuforceupmethodMask)|(uint32(value)<<RegisterGen0forceFieldGen0cntuforceupmethodShift))
}

const (
	RegisterGen0forceFieldGen0acntuforcemodeShift = 6
	RegisterGen0forceFieldGen0acntuforcemodeMask  = 0xc0
)

func (r *RegisterGen0forceType) GetGen0acntuforcemode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0forceFieldGen0acntuforcemodeMask) >> RegisterGen0forceFieldGen0acntuforcemodeShift)
}

func (r *RegisterGen0forceType) SetGen0acntuforcemode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0forceFieldGen0acntuforcemodeMask)|(uint32(value)<<RegisterGen0forceFieldGen0acntuforcemodeShift))
}

const (
	RegisterGen0forceFieldGen0bcntuforcemodeShift = 8
	RegisterGen0forceFieldGen0bcntuforcemodeMask  = 0x300
)

func (r *RegisterGen0forceType) GetGen0bcntuforcemode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0forceFieldGen0bcntuforcemodeMask) >> RegisterGen0forceFieldGen0bcntuforcemodeShift)
}

func (r *RegisterGen0forceType) SetGen0bcntuforcemode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0forceFieldGen0bcntuforcemodeMask)|(uint32(value)<<RegisterGen0forceFieldGen0bcntuforcemodeShift))
}

const (
	RegisterGen0forceFieldGen0anciforceShift = 10
	RegisterGen0forceFieldGen0anciforceMask  = 0x400
)

func (r *RegisterGen0forceType) GetGen0anciforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGen0forceFieldGen0anciforceMask) != 0
}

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

func (r *RegisterGen0forceType) GetGen0anciforcemode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0forceFieldGen0anciforcemodeMask) >> RegisterGen0forceFieldGen0anciforcemodeShift)
}

func (r *RegisterGen0forceType) SetGen0anciforcemode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0forceFieldGen0anciforcemodeMask)|(uint32(value)<<RegisterGen0forceFieldGen0anciforcemodeShift))
}

const (
	RegisterGen0forceFieldGen0bnciforceShift = 13
	RegisterGen0forceFieldGen0bnciforceMask  = 0x2000
)

func (r *RegisterGen0forceType) GetGen0bnciforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGen0forceFieldGen0bnciforceMask) != 0
}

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

func (r *RegisterGen0forceType) GetGen0bnciforcemode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0forceFieldGen0bnciforcemodeMask) >> RegisterGen0forceFieldGen0bnciforcemodeShift)
}

func (r *RegisterGen0forceType) SetGen0bnciforcemode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0forceFieldGen0bnciforcemodeMask)|(uint32(value)<<RegisterGen0forceFieldGen0bnciforcemodeShift))
}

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

func (r *RegisterGen0aType) GetUtez() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0aFieldUtezMask) >> RegisterGen0aFieldUtezShift)
}

func (r *RegisterGen0aType) SetUtez(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0aFieldUtezMask)|(uint32(value)<<RegisterGen0aFieldUtezShift))
}

const (
	RegisterGen0aFieldUtepShift = 2
	RegisterGen0aFieldUtepMask  = 0xc
)

func (r *RegisterGen0aType) GetUtep() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0aFieldUtepMask) >> RegisterGen0aFieldUtepShift)
}

func (r *RegisterGen0aType) SetUtep(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0aFieldUtepMask)|(uint32(value)<<RegisterGen0aFieldUtepShift))
}

const (
	RegisterGen0aFieldUteaShift = 4
	RegisterGen0aFieldUteaMask  = 0x30
)

func (r *RegisterGen0aType) GetUtea() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0aFieldUteaMask) >> RegisterGen0aFieldUteaShift)
}

func (r *RegisterGen0aType) SetUtea(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0aFieldUteaMask)|(uint32(value)<<RegisterGen0aFieldUteaShift))
}

const (
	RegisterGen0aFieldUtebShift = 6
	RegisterGen0aFieldUtebMask  = 0xc0
)

func (r *RegisterGen0aType) GetUteb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0aFieldUtebMask) >> RegisterGen0aFieldUtebShift)
}

func (r *RegisterGen0aType) SetUteb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0aFieldUtebMask)|(uint32(value)<<RegisterGen0aFieldUtebShift))
}

const (
	RegisterGen0aFieldUt0Shift = 8
	RegisterGen0aFieldUt0Mask  = 0x300
)

func (r *RegisterGen0aType) GetUt0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0aFieldUt0Mask) >> RegisterGen0aFieldUt0Shift)
}

func (r *RegisterGen0aType) SetUt0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0aFieldUt0Mask)|(uint32(value)<<RegisterGen0aFieldUt0Shift))
}

const (
	RegisterGen0aFieldUt1Shift = 10
	RegisterGen0aFieldUt1Mask  = 0xc00
)

func (r *RegisterGen0aType) GetUt1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0aFieldUt1Mask) >> RegisterGen0aFieldUt1Shift)
}

func (r *RegisterGen0aType) SetUt1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0aFieldUt1Mask)|(uint32(value)<<RegisterGen0aFieldUt1Shift))
}

const (
	RegisterGen0aFieldDtezShift = 12
	RegisterGen0aFieldDtezMask  = 0x3000
)

func (r *RegisterGen0aType) GetDtez() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0aFieldDtezMask) >> RegisterGen0aFieldDtezShift)
}

func (r *RegisterGen0aType) SetDtez(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0aFieldDtezMask)|(uint32(value)<<RegisterGen0aFieldDtezShift))
}

const (
	RegisterGen0aFieldDtepShift = 14
	RegisterGen0aFieldDtepMask  = 0xc000
)

func (r *RegisterGen0aType) GetDtep() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0aFieldDtepMask) >> RegisterGen0aFieldDtepShift)
}

func (r *RegisterGen0aType) SetDtep(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0aFieldDtepMask)|(uint32(value)<<RegisterGen0aFieldDtepShift))
}

const (
	RegisterGen0aFieldDteaShift = 16
	RegisterGen0aFieldDteaMask  = 0x30000
)

func (r *RegisterGen0aType) GetDtea() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0aFieldDteaMask) >> RegisterGen0aFieldDteaShift)
}

func (r *RegisterGen0aType) SetDtea(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0aFieldDteaMask)|(uint32(value)<<RegisterGen0aFieldDteaShift))
}

const (
	RegisterGen0aFieldDtebShift = 18
	RegisterGen0aFieldDtebMask  = 0xc0000
)

func (r *RegisterGen0aType) GetDteb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0aFieldDtebMask) >> RegisterGen0aFieldDtebShift)
}

func (r *RegisterGen0aType) SetDteb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0aFieldDtebMask)|(uint32(value)<<RegisterGen0aFieldDtebShift))
}

const (
	RegisterGen0aFieldDt0Shift = 20
	RegisterGen0aFieldDt0Mask  = 0x300000
)

func (r *RegisterGen0aType) GetDt0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0aFieldDt0Mask) >> RegisterGen0aFieldDt0Shift)
}

func (r *RegisterGen0aType) SetDt0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0aFieldDt0Mask)|(uint32(value)<<RegisterGen0aFieldDt0Shift))
}

const (
	RegisterGen0aFieldDt1Shift = 22
	RegisterGen0aFieldDt1Mask  = 0xc00000
)

func (r *RegisterGen0aType) GetDt1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0aFieldDt1Mask) >> RegisterGen0aFieldDt1Shift)
}

func (r *RegisterGen0aType) SetDt1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0aFieldDt1Mask)|(uint32(value)<<RegisterGen0aFieldDt1Shift))
}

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

func (r *RegisterGen0bType) GetUtez() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0bFieldUtezMask) >> RegisterGen0bFieldUtezShift)
}

func (r *RegisterGen0bType) SetUtez(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0bFieldUtezMask)|(uint32(value)<<RegisterGen0bFieldUtezShift))
}

const (
	RegisterGen0bFieldUtepShift = 2
	RegisterGen0bFieldUtepMask  = 0xc
)

func (r *RegisterGen0bType) GetUtep() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0bFieldUtepMask) >> RegisterGen0bFieldUtepShift)
}

func (r *RegisterGen0bType) SetUtep(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0bFieldUtepMask)|(uint32(value)<<RegisterGen0bFieldUtepShift))
}

const (
	RegisterGen0bFieldUteaShift = 4
	RegisterGen0bFieldUteaMask  = 0x30
)

func (r *RegisterGen0bType) GetUtea() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0bFieldUteaMask) >> RegisterGen0bFieldUteaShift)
}

func (r *RegisterGen0bType) SetUtea(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0bFieldUteaMask)|(uint32(value)<<RegisterGen0bFieldUteaShift))
}

const (
	RegisterGen0bFieldUtebShift = 6
	RegisterGen0bFieldUtebMask  = 0xc0
)

func (r *RegisterGen0bType) GetUteb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0bFieldUtebMask) >> RegisterGen0bFieldUtebShift)
}

func (r *RegisterGen0bType) SetUteb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0bFieldUtebMask)|(uint32(value)<<RegisterGen0bFieldUtebShift))
}

const (
	RegisterGen0bFieldUt0Shift = 8
	RegisterGen0bFieldUt0Mask  = 0x300
)

func (r *RegisterGen0bType) GetUt0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0bFieldUt0Mask) >> RegisterGen0bFieldUt0Shift)
}

func (r *RegisterGen0bType) SetUt0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0bFieldUt0Mask)|(uint32(value)<<RegisterGen0bFieldUt0Shift))
}

const (
	RegisterGen0bFieldUt1Shift = 10
	RegisterGen0bFieldUt1Mask  = 0xc00
)

func (r *RegisterGen0bType) GetUt1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0bFieldUt1Mask) >> RegisterGen0bFieldUt1Shift)
}

func (r *RegisterGen0bType) SetUt1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0bFieldUt1Mask)|(uint32(value)<<RegisterGen0bFieldUt1Shift))
}

const (
	RegisterGen0bFieldDtezShift = 12
	RegisterGen0bFieldDtezMask  = 0x3000
)

func (r *RegisterGen0bType) GetDtez() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0bFieldDtezMask) >> RegisterGen0bFieldDtezShift)
}

func (r *RegisterGen0bType) SetDtez(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0bFieldDtezMask)|(uint32(value)<<RegisterGen0bFieldDtezShift))
}

const (
	RegisterGen0bFieldDtepShift = 14
	RegisterGen0bFieldDtepMask  = 0xc000
)

func (r *RegisterGen0bType) GetDtep() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0bFieldDtepMask) >> RegisterGen0bFieldDtepShift)
}

func (r *RegisterGen0bType) SetDtep(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0bFieldDtepMask)|(uint32(value)<<RegisterGen0bFieldDtepShift))
}

const (
	RegisterGen0bFieldDteaShift = 16
	RegisterGen0bFieldDteaMask  = 0x30000
)

func (r *RegisterGen0bType) GetDtea() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0bFieldDteaMask) >> RegisterGen0bFieldDteaShift)
}

func (r *RegisterGen0bType) SetDtea(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0bFieldDteaMask)|(uint32(value)<<RegisterGen0bFieldDteaShift))
}

const (
	RegisterGen0bFieldDtebShift = 18
	RegisterGen0bFieldDtebMask  = 0xc0000
)

func (r *RegisterGen0bType) GetDteb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0bFieldDtebMask) >> RegisterGen0bFieldDtebShift)
}

func (r *RegisterGen0bType) SetDteb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0bFieldDtebMask)|(uint32(value)<<RegisterGen0bFieldDtebShift))
}

const (
	RegisterGen0bFieldDt0Shift = 20
	RegisterGen0bFieldDt0Mask  = 0x300000
)

func (r *RegisterGen0bType) GetDt0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0bFieldDt0Mask) >> RegisterGen0bFieldDt0Shift)
}

func (r *RegisterGen0bType) SetDt0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0bFieldDt0Mask)|(uint32(value)<<RegisterGen0bFieldDt0Shift))
}

const (
	RegisterGen0bFieldDt1Shift = 22
	RegisterGen0bFieldDt1Mask  = 0xc00000
)

func (r *RegisterGen0bType) GetDt1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen0bFieldDt1Mask) >> RegisterGen0bFieldDt1Shift)
}

func (r *RegisterGen0bType) SetDt1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen0bFieldDt1Mask)|(uint32(value)<<RegisterGen0bFieldDt1Shift))
}

type RegisterDt0cfgType uint32

func (r *RegisterDt0cfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDt0cfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDt0cfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDt0cfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDt0cfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDt0cfgFieldDt0fedupmethodShift = 0
	RegisterDt0cfgFieldDt0fedupmethodMask  = 0xf
)

func (r *RegisterDt0cfgType) GetDt0fedupmethod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDt0cfgFieldDt0fedupmethodMask) >> RegisterDt0cfgFieldDt0fedupmethodShift)
}

func (r *RegisterDt0cfgType) SetDt0fedupmethod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDt0cfgFieldDt0fedupmethodMask)|(uint32(value)<<RegisterDt0cfgFieldDt0fedupmethodShift))
}

const (
	RegisterDt0cfgFieldDt0redupmethodShift = 4
	RegisterDt0cfgFieldDt0redupmethodMask  = 0xf0
)

func (r *RegisterDt0cfgType) GetDt0redupmethod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDt0cfgFieldDt0redupmethodMask) >> RegisterDt0cfgFieldDt0redupmethodShift)
}

func (r *RegisterDt0cfgType) SetDt0redupmethod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDt0cfgFieldDt0redupmethodMask)|(uint32(value)<<RegisterDt0cfgFieldDt0redupmethodShift))
}

const (
	RegisterDt0cfgFieldDt0debmodeShift = 8
	RegisterDt0cfgFieldDt0debmodeMask  = 0x100
)

func (r *RegisterDt0cfgType) GetDt0debmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDt0cfgFieldDt0debmodeMask) != 0
}

func (r *RegisterDt0cfgType) SetDt0debmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDt0cfgFieldDt0debmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDt0cfgFieldDt0debmodeMask)
	}
}

const (
	RegisterDt0cfgFieldDt0aoutswapShift = 9
	RegisterDt0cfgFieldDt0aoutswapMask  = 0x200
)

func (r *RegisterDt0cfgType) GetDt0aoutswap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDt0cfgFieldDt0aoutswapMask) != 0
}

func (r *RegisterDt0cfgType) SetDt0aoutswap(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDt0cfgFieldDt0aoutswapMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDt0cfgFieldDt0aoutswapMask)
	}
}

const (
	RegisterDt0cfgFieldDt0boutswapShift = 10
	RegisterDt0cfgFieldDt0boutswapMask  = 0x400
)

func (r *RegisterDt0cfgType) GetDt0boutswap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDt0cfgFieldDt0boutswapMask) != 0
}

func (r *RegisterDt0cfgType) SetDt0boutswap(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDt0cfgFieldDt0boutswapMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDt0cfgFieldDt0boutswapMask)
	}
}

const (
	RegisterDt0cfgFieldDt0redinselShift = 11
	RegisterDt0cfgFieldDt0redinselMask  = 0x800
)

func (r *RegisterDt0cfgType) GetDt0redinsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDt0cfgFieldDt0redinselMask) != 0
}

func (r *RegisterDt0cfgType) SetDt0redinsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDt0cfgFieldDt0redinselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDt0cfgFieldDt0redinselMask)
	}
}

const (
	RegisterDt0cfgFieldDt0fedinselShift = 12
	RegisterDt0cfgFieldDt0fedinselMask  = 0x1000
)

func (r *RegisterDt0cfgType) GetDt0fedinsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDt0cfgFieldDt0fedinselMask) != 0
}

func (r *RegisterDt0cfgType) SetDt0fedinsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDt0cfgFieldDt0fedinselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDt0cfgFieldDt0fedinselMask)
	}
}

const (
	RegisterDt0cfgFieldDt0redoutinvertShift = 13
	RegisterDt0cfgFieldDt0redoutinvertMask  = 0x2000
)

func (r *RegisterDt0cfgType) GetDt0redoutinvert() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDt0cfgFieldDt0redoutinvertMask) != 0
}

func (r *RegisterDt0cfgType) SetDt0redoutinvert(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDt0cfgFieldDt0redoutinvertMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDt0cfgFieldDt0redoutinvertMask)
	}
}

const (
	RegisterDt0cfgFieldDt0fedoutinvertShift = 14
	RegisterDt0cfgFieldDt0fedoutinvertMask  = 0x4000
)

func (r *RegisterDt0cfgType) GetDt0fedoutinvert() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDt0cfgFieldDt0fedoutinvertMask) != 0
}

func (r *RegisterDt0cfgType) SetDt0fedoutinvert(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDt0cfgFieldDt0fedoutinvertMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDt0cfgFieldDt0fedoutinvertMask)
	}
}

const (
	RegisterDt0cfgFieldDt0aoutbypassShift = 15
	RegisterDt0cfgFieldDt0aoutbypassMask  = 0x8000
)

func (r *RegisterDt0cfgType) GetDt0aoutbypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDt0cfgFieldDt0aoutbypassMask) != 0
}

func (r *RegisterDt0cfgType) SetDt0aoutbypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDt0cfgFieldDt0aoutbypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDt0cfgFieldDt0aoutbypassMask)
	}
}

const (
	RegisterDt0cfgFieldDt0boutbypassShift = 16
	RegisterDt0cfgFieldDt0boutbypassMask  = 0x10000
)

func (r *RegisterDt0cfgType) GetDt0boutbypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDt0cfgFieldDt0boutbypassMask) != 0
}

func (r *RegisterDt0cfgType) SetDt0boutbypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDt0cfgFieldDt0boutbypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDt0cfgFieldDt0boutbypassMask)
	}
}

const (
	RegisterDt0cfgFieldDt0clkselShift = 17
	RegisterDt0cfgFieldDt0clkselMask  = 0x20000
)

func (r *RegisterDt0cfgType) GetDt0clksel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDt0cfgFieldDt0clkselMask) != 0
}

func (r *RegisterDt0cfgType) SetDt0clksel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDt0cfgFieldDt0clkselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDt0cfgFieldDt0clkselMask)
	}
}

type RegisterDt0fedcfgType uint32

func (r *RegisterDt0fedcfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDt0fedcfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDt0fedcfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDt0fedcfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDt0fedcfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDt0fedcfgFieldDt0fedShift = 0
	RegisterDt0fedcfgFieldDt0fedMask  = 0xffff
)

func (r *RegisterDt0fedcfgType) GetDt0fed() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDt0fedcfgFieldDt0fedMask) >> RegisterDt0fedcfgFieldDt0fedShift)
}

func (r *RegisterDt0fedcfgType) SetDt0fed(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDt0fedcfgFieldDt0fedMask)|(uint32(value)<<RegisterDt0fedcfgFieldDt0fedShift))
}

type RegisterDt0redcfgType uint32

func (r *RegisterDt0redcfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDt0redcfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDt0redcfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDt0redcfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDt0redcfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDt0redcfgFieldDt0redShift = 0
	RegisterDt0redcfgFieldDt0redMask  = 0xffff
)

func (r *RegisterDt0redcfgType) GetDt0red() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDt0redcfgFieldDt0redMask) >> RegisterDt0redcfgFieldDt0redShift)
}

func (r *RegisterDt0redcfgType) SetDt0red(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDt0redcfgFieldDt0redMask)|(uint32(value)<<RegisterDt0redcfgFieldDt0redShift))
}

type RegisterCarrier0cfgType uint32

func (r *RegisterCarrier0cfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCarrier0cfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCarrier0cfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCarrier0cfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCarrier0cfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCarrier0cfgFieldCarrier0enShift = 0
	RegisterCarrier0cfgFieldCarrier0enMask  = 0x1
)

func (r *RegisterCarrier0cfgType) GetCarrier0en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCarrier0cfgFieldCarrier0enMask) != 0
}

func (r *RegisterCarrier0cfgType) SetCarrier0en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCarrier0cfgFieldCarrier0enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCarrier0cfgFieldCarrier0enMask)
	}
}

const (
	RegisterCarrier0cfgFieldCarrier0prescaleShift = 1
	RegisterCarrier0cfgFieldCarrier0prescaleMask  = 0x1e
)

func (r *RegisterCarrier0cfgType) GetCarrier0prescale() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCarrier0cfgFieldCarrier0prescaleMask) >> RegisterCarrier0cfgFieldCarrier0prescaleShift)
}

func (r *RegisterCarrier0cfgType) SetCarrier0prescale(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCarrier0cfgFieldCarrier0prescaleMask)|(uint32(value)<<RegisterCarrier0cfgFieldCarrier0prescaleShift))
}

const (
	RegisterCarrier0cfgFieldCarrier0dutyShift = 5
	RegisterCarrier0cfgFieldCarrier0dutyMask  = 0xe0
)

func (r *RegisterCarrier0cfgType) GetCarrier0duty() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCarrier0cfgFieldCarrier0dutyMask) >> RegisterCarrier0cfgFieldCarrier0dutyShift)
}

func (r *RegisterCarrier0cfgType) SetCarrier0duty(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCarrier0cfgFieldCarrier0dutyMask)|(uint32(value)<<RegisterCarrier0cfgFieldCarrier0dutyShift))
}

const (
	RegisterCarrier0cfgFieldCarrier0oshtwthShift = 8
	RegisterCarrier0cfgFieldCarrier0oshtwthMask  = 0xf00
)

func (r *RegisterCarrier0cfgType) GetCarrier0oshtwth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCarrier0cfgFieldCarrier0oshtwthMask) >> RegisterCarrier0cfgFieldCarrier0oshtwthShift)
}

func (r *RegisterCarrier0cfgType) SetCarrier0oshtwth(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCarrier0cfgFieldCarrier0oshtwthMask)|(uint32(value)<<RegisterCarrier0cfgFieldCarrier0oshtwthShift))
}

const (
	RegisterCarrier0cfgFieldCarrier0outinvertShift = 12
	RegisterCarrier0cfgFieldCarrier0outinvertMask  = 0x1000
)

func (r *RegisterCarrier0cfgType) GetCarrier0outinvert() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCarrier0cfgFieldCarrier0outinvertMask) != 0
}

func (r *RegisterCarrier0cfgType) SetCarrier0outinvert(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCarrier0cfgFieldCarrier0outinvertMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCarrier0cfgFieldCarrier0outinvertMask)
	}
}

const (
	RegisterCarrier0cfgFieldCarrier0ininvertShift = 13
	RegisterCarrier0cfgFieldCarrier0ininvertMask  = 0x2000
)

func (r *RegisterCarrier0cfgType) GetCarrier0ininvert() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCarrier0cfgFieldCarrier0ininvertMask) != 0
}

func (r *RegisterCarrier0cfgType) SetCarrier0ininvert(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCarrier0cfgFieldCarrier0ininvertMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCarrier0cfgFieldCarrier0ininvertMask)
	}
}

type RegisterFh0cfg0Type uint32

func (r *RegisterFh0cfg0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFh0cfg0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFh0cfg0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFh0cfg0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFh0cfg0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFh0cfg0FieldFh0swcbcShift = 0
	RegisterFh0cfg0FieldFh0swcbcMask  = 0x1
)

func (r *RegisterFh0cfg0Type) GetFh0swcbc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFh0cfg0FieldFh0swcbcMask) != 0
}

func (r *RegisterFh0cfg0Type) SetFh0swcbc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFh0cfg0FieldFh0swcbcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFh0cfg0FieldFh0swcbcMask)
	}
}

const (
	RegisterFh0cfg0FieldFh0f2cbcShift = 1
	RegisterFh0cfg0FieldFh0f2cbcMask  = 0x2
)

func (r *RegisterFh0cfg0Type) GetFh0f2cbc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFh0cfg0FieldFh0f2cbcMask) != 0
}

func (r *RegisterFh0cfg0Type) SetFh0f2cbc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFh0cfg0FieldFh0f2cbcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFh0cfg0FieldFh0f2cbcMask)
	}
}

const (
	RegisterFh0cfg0FieldFh0f1cbcShift = 2
	RegisterFh0cfg0FieldFh0f1cbcMask  = 0x4
)

func (r *RegisterFh0cfg0Type) GetFh0f1cbc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFh0cfg0FieldFh0f1cbcMask) != 0
}

func (r *RegisterFh0cfg0Type) SetFh0f1cbc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFh0cfg0FieldFh0f1cbcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFh0cfg0FieldFh0f1cbcMask)
	}
}

const (
	RegisterFh0cfg0FieldFh0f0cbcShift = 3
	RegisterFh0cfg0FieldFh0f0cbcMask  = 0x8
)

func (r *RegisterFh0cfg0Type) GetFh0f0cbc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFh0cfg0FieldFh0f0cbcMask) != 0
}

func (r *RegisterFh0cfg0Type) SetFh0f0cbc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFh0cfg0FieldFh0f0cbcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFh0cfg0FieldFh0f0cbcMask)
	}
}

const (
	RegisterFh0cfg0FieldFh0swostShift = 4
	RegisterFh0cfg0FieldFh0swostMask  = 0x10
)

func (r *RegisterFh0cfg0Type) GetFh0swost() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFh0cfg0FieldFh0swostMask) != 0
}

func (r *RegisterFh0cfg0Type) SetFh0swost(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFh0cfg0FieldFh0swostMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFh0cfg0FieldFh0swostMask)
	}
}

const (
	RegisterFh0cfg0FieldFh0f2ostShift = 5
	RegisterFh0cfg0FieldFh0f2ostMask  = 0x20
)

func (r *RegisterFh0cfg0Type) GetFh0f2ost() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFh0cfg0FieldFh0f2ostMask) != 0
}

func (r *RegisterFh0cfg0Type) SetFh0f2ost(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFh0cfg0FieldFh0f2ostMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFh0cfg0FieldFh0f2ostMask)
	}
}

const (
	RegisterFh0cfg0FieldFh0f1ostShift = 6
	RegisterFh0cfg0FieldFh0f1ostMask  = 0x40
)

func (r *RegisterFh0cfg0Type) GetFh0f1ost() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFh0cfg0FieldFh0f1ostMask) != 0
}

func (r *RegisterFh0cfg0Type) SetFh0f1ost(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFh0cfg0FieldFh0f1ostMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFh0cfg0FieldFh0f1ostMask)
	}
}

const (
	RegisterFh0cfg0FieldFh0f0ostShift = 7
	RegisterFh0cfg0FieldFh0f0ostMask  = 0x80
)

func (r *RegisterFh0cfg0Type) GetFh0f0ost() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFh0cfg0FieldFh0f0ostMask) != 0
}

func (r *RegisterFh0cfg0Type) SetFh0f0ost(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFh0cfg0FieldFh0f0ostMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFh0cfg0FieldFh0f0ostMask)
	}
}

const (
	RegisterFh0cfg0FieldFh0acbcdShift = 8
	RegisterFh0cfg0FieldFh0acbcdMask  = 0x300
)

func (r *RegisterFh0cfg0Type) GetFh0acbcd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFh0cfg0FieldFh0acbcdMask) >> RegisterFh0cfg0FieldFh0acbcdShift)
}

func (r *RegisterFh0cfg0Type) SetFh0acbcd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFh0cfg0FieldFh0acbcdMask)|(uint32(value)<<RegisterFh0cfg0FieldFh0acbcdShift))
}

const (
	RegisterFh0cfg0FieldFh0acbcuShift = 10
	RegisterFh0cfg0FieldFh0acbcuMask  = 0xc00
)

func (r *RegisterFh0cfg0Type) GetFh0acbcu() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFh0cfg0FieldFh0acbcuMask) >> RegisterFh0cfg0FieldFh0acbcuShift)
}

func (r *RegisterFh0cfg0Type) SetFh0acbcu(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFh0cfg0FieldFh0acbcuMask)|(uint32(value)<<RegisterFh0cfg0FieldFh0acbcuShift))
}

const (
	RegisterFh0cfg0FieldFh0aostdShift = 12
	RegisterFh0cfg0FieldFh0aostdMask  = 0x3000
)

func (r *RegisterFh0cfg0Type) GetFh0aostd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFh0cfg0FieldFh0aostdMask) >> RegisterFh0cfg0FieldFh0aostdShift)
}

func (r *RegisterFh0cfg0Type) SetFh0aostd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFh0cfg0FieldFh0aostdMask)|(uint32(value)<<RegisterFh0cfg0FieldFh0aostdShift))
}

const (
	RegisterFh0cfg0FieldFh0aostuShift = 14
	RegisterFh0cfg0FieldFh0aostuMask  = 0xc000
)

func (r *RegisterFh0cfg0Type) GetFh0aostu() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFh0cfg0FieldFh0aostuMask) >> RegisterFh0cfg0FieldFh0aostuShift)
}

func (r *RegisterFh0cfg0Type) SetFh0aostu(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFh0cfg0FieldFh0aostuMask)|(uint32(value)<<RegisterFh0cfg0FieldFh0aostuShift))
}

const (
	RegisterFh0cfg0FieldFh0bcbcdShift = 16
	RegisterFh0cfg0FieldFh0bcbcdMask  = 0x30000
)

func (r *RegisterFh0cfg0Type) GetFh0bcbcd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFh0cfg0FieldFh0bcbcdMask) >> RegisterFh0cfg0FieldFh0bcbcdShift)
}

func (r *RegisterFh0cfg0Type) SetFh0bcbcd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFh0cfg0FieldFh0bcbcdMask)|(uint32(value)<<RegisterFh0cfg0FieldFh0bcbcdShift))
}

const (
	RegisterFh0cfg0FieldFh0bcbcuShift = 18
	RegisterFh0cfg0FieldFh0bcbcuMask  = 0xc0000
)

func (r *RegisterFh0cfg0Type) GetFh0bcbcu() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFh0cfg0FieldFh0bcbcuMask) >> RegisterFh0cfg0FieldFh0bcbcuShift)
}

func (r *RegisterFh0cfg0Type) SetFh0bcbcu(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFh0cfg0FieldFh0bcbcuMask)|(uint32(value)<<RegisterFh0cfg0FieldFh0bcbcuShift))
}

const (
	RegisterFh0cfg0FieldFh0bostdShift = 20
	RegisterFh0cfg0FieldFh0bostdMask  = 0x300000
)

func (r *RegisterFh0cfg0Type) GetFh0bostd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFh0cfg0FieldFh0bostdMask) >> RegisterFh0cfg0FieldFh0bostdShift)
}

func (r *RegisterFh0cfg0Type) SetFh0bostd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFh0cfg0FieldFh0bostdMask)|(uint32(value)<<RegisterFh0cfg0FieldFh0bostdShift))
}

const (
	RegisterFh0cfg0FieldFh0bostuShift = 22
	RegisterFh0cfg0FieldFh0bostuMask  = 0xc00000
)

func (r *RegisterFh0cfg0Type) GetFh0bostu() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFh0cfg0FieldFh0bostuMask) >> RegisterFh0cfg0FieldFh0bostuShift)
}

func (r *RegisterFh0cfg0Type) SetFh0bostu(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFh0cfg0FieldFh0bostuMask)|(uint32(value)<<RegisterFh0cfg0FieldFh0bostuShift))
}

type RegisterFh0cfg1Type uint32

func (r *RegisterFh0cfg1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFh0cfg1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFh0cfg1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFh0cfg1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFh0cfg1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFh0cfg1FieldFh0clrostShift = 0
	RegisterFh0cfg1FieldFh0clrostMask  = 0x1
)

func (r *RegisterFh0cfg1Type) GetFh0clrost() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFh0cfg1FieldFh0clrostMask) != 0
}

func (r *RegisterFh0cfg1Type) SetFh0clrost(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFh0cfg1FieldFh0clrostMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFh0cfg1FieldFh0clrostMask)
	}
}

const (
	RegisterFh0cfg1FieldFh0cbcpulseShift = 1
	RegisterFh0cfg1FieldFh0cbcpulseMask  = 0x6
)

func (r *RegisterFh0cfg1Type) GetFh0cbcpulse() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFh0cfg1FieldFh0cbcpulseMask) >> RegisterFh0cfg1FieldFh0cbcpulseShift)
}

func (r *RegisterFh0cfg1Type) SetFh0cbcpulse(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFh0cfg1FieldFh0cbcpulseMask)|(uint32(value)<<RegisterFh0cfg1FieldFh0cbcpulseShift))
}

const (
	RegisterFh0cfg1FieldFh0forcecbcShift = 3
	RegisterFh0cfg1FieldFh0forcecbcMask  = 0x8
)

func (r *RegisterFh0cfg1Type) GetFh0forcecbc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFh0cfg1FieldFh0forcecbcMask) != 0
}

func (r *RegisterFh0cfg1Type) SetFh0forcecbc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFh0cfg1FieldFh0forcecbcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFh0cfg1FieldFh0forcecbcMask)
	}
}

const (
	RegisterFh0cfg1FieldFh0forceostShift = 4
	RegisterFh0cfg1FieldFh0forceostMask  = 0x10
)

func (r *RegisterFh0cfg1Type) GetFh0forceost() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFh0cfg1FieldFh0forceostMask) != 0
}

func (r *RegisterFh0cfg1Type) SetFh0forceost(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFh0cfg1FieldFh0forceostMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFh0cfg1FieldFh0forceostMask)
	}
}

type RegisterFh0statusType uint32

func (r *RegisterFh0statusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFh0statusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFh0statusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFh0statusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFh0statusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFh0statusFieldFh0cbconShift = 0
	RegisterFh0statusFieldFh0cbconMask  = 0x1
)

func (r *RegisterFh0statusType) GetFh0cbcon() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFh0statusFieldFh0cbconMask) != 0
}

const (
	RegisterFh0statusFieldFh0ostonShift = 1
	RegisterFh0statusFieldFh0ostonMask  = 0x2
)

func (r *RegisterFh0statusType) GetFh0oston() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFh0statusFieldFh0ostonMask) != 0
}

type RegisterGen1stmpcfgType uint32

func (r *RegisterGen1stmpcfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGen1stmpcfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGen1stmpcfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGen1stmpcfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGen1stmpcfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGen1stmpcfgFieldGen1aupmethodShift = 0
	RegisterGen1stmpcfgFieldGen1aupmethodMask  = 0xf
)

func (r *RegisterGen1stmpcfgType) GetGen1aupmethod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1stmpcfgFieldGen1aupmethodMask) >> RegisterGen1stmpcfgFieldGen1aupmethodShift)
}

func (r *RegisterGen1stmpcfgType) SetGen1aupmethod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1stmpcfgFieldGen1aupmethodMask)|(uint32(value)<<RegisterGen1stmpcfgFieldGen1aupmethodShift))
}

const (
	RegisterGen1stmpcfgFieldGen1bupmethodShift = 4
	RegisterGen1stmpcfgFieldGen1bupmethodMask  = 0xf0
)

func (r *RegisterGen1stmpcfgType) GetGen1bupmethod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1stmpcfgFieldGen1bupmethodMask) >> RegisterGen1stmpcfgFieldGen1bupmethodShift)
}

func (r *RegisterGen1stmpcfgType) SetGen1bupmethod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1stmpcfgFieldGen1bupmethodMask)|(uint32(value)<<RegisterGen1stmpcfgFieldGen1bupmethodShift))
}

const (
	RegisterGen1stmpcfgFieldGen1ashdwfullShift = 8
	RegisterGen1stmpcfgFieldGen1ashdwfullMask  = 0x100
)

func (r *RegisterGen1stmpcfgType) GetGen1ashdwfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGen1stmpcfgFieldGen1ashdwfullMask) != 0
}

func (r *RegisterGen1stmpcfgType) SetGen1ashdwfull(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGen1stmpcfgFieldGen1ashdwfullMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGen1stmpcfgFieldGen1ashdwfullMask)
	}
}

const (
	RegisterGen1stmpcfgFieldGen1bshdwfullShift = 9
	RegisterGen1stmpcfgFieldGen1bshdwfullMask  = 0x200
)

func (r *RegisterGen1stmpcfgType) GetGen1bshdwfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGen1stmpcfgFieldGen1bshdwfullMask) != 0
}

func (r *RegisterGen1stmpcfgType) SetGen1bshdwfull(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGen1stmpcfgFieldGen1bshdwfullMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGen1stmpcfgFieldGen1bshdwfullMask)
	}
}

type RegisterGen1tstmpaType uint32

func (r *RegisterGen1tstmpaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGen1tstmpaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGen1tstmpaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGen1tstmpaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGen1tstmpaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGen1tstmpaFieldGen1aShift = 0
	RegisterGen1tstmpaFieldGen1aMask  = 0xffff
)

func (r *RegisterGen1tstmpaType) GetGen1a() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterGen1tstmpaFieldGen1aMask) >> RegisterGen1tstmpaFieldGen1aShift)
}

func (r *RegisterGen1tstmpaType) SetGen1a(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1tstmpaFieldGen1aMask)|(uint32(value)<<RegisterGen1tstmpaFieldGen1aShift))
}

type RegisterGen1tstmpbType uint32

func (r *RegisterGen1tstmpbType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGen1tstmpbType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGen1tstmpbType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGen1tstmpbType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGen1tstmpbType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGen1tstmpbFieldGen1bShift = 0
	RegisterGen1tstmpbFieldGen1bMask  = 0xffff
)

func (r *RegisterGen1tstmpbType) GetGen1b() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterGen1tstmpbFieldGen1bMask) >> RegisterGen1tstmpbFieldGen1bShift)
}

func (r *RegisterGen1tstmpbType) SetGen1b(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1tstmpbFieldGen1bMask)|(uint32(value)<<RegisterGen1tstmpbFieldGen1bShift))
}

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

func (r *RegisterGen1cfg0Type) GetGen1cfgupmethod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1cfg0FieldGen1cfgupmethodMask) >> RegisterGen1cfg0FieldGen1cfgupmethodShift)
}

func (r *RegisterGen1cfg0Type) SetGen1cfgupmethod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1cfg0FieldGen1cfgupmethodMask)|(uint32(value)<<RegisterGen1cfg0FieldGen1cfgupmethodShift))
}

const (
	RegisterGen1cfg0FieldGen1t0selShift = 4
	RegisterGen1cfg0FieldGen1t0selMask  = 0x70
)

func (r *RegisterGen1cfg0Type) GetGen1t0sel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1cfg0FieldGen1t0selMask) >> RegisterGen1cfg0FieldGen1t0selShift)
}

func (r *RegisterGen1cfg0Type) SetGen1t0sel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1cfg0FieldGen1t0selMask)|(uint32(value)<<RegisterGen1cfg0FieldGen1t0selShift))
}

const (
	RegisterGen1cfg0FieldGen1t1selShift = 7
	RegisterGen1cfg0FieldGen1t1selMask  = 0x380
)

func (r *RegisterGen1cfg0Type) GetGen1t1sel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1cfg0FieldGen1t1selMask) >> RegisterGen1cfg0FieldGen1t1selShift)
}

func (r *RegisterGen1cfg0Type) SetGen1t1sel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1cfg0FieldGen1t1selMask)|(uint32(value)<<RegisterGen1cfg0FieldGen1t1selShift))
}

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

func (r *RegisterGen1forceType) GetGen1cntuforceupmethod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1forceFieldGen1cntuforceupmethodMask) >> RegisterGen1forceFieldGen1cntuforceupmethodShift)
}

func (r *RegisterGen1forceType) SetGen1cntuforceupmethod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1forceFieldGen1cntuforceupmethodMask)|(uint32(value)<<RegisterGen1forceFieldGen1cntuforceupmethodShift))
}

const (
	RegisterGen1forceFieldGen1acntuforcemodeShift = 6
	RegisterGen1forceFieldGen1acntuforcemodeMask  = 0xc0
)

func (r *RegisterGen1forceType) GetGen1acntuforcemode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1forceFieldGen1acntuforcemodeMask) >> RegisterGen1forceFieldGen1acntuforcemodeShift)
}

func (r *RegisterGen1forceType) SetGen1acntuforcemode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1forceFieldGen1acntuforcemodeMask)|(uint32(value)<<RegisterGen1forceFieldGen1acntuforcemodeShift))
}

const (
	RegisterGen1forceFieldGen1bcntuforcemodeShift = 8
	RegisterGen1forceFieldGen1bcntuforcemodeMask  = 0x300
)

func (r *RegisterGen1forceType) GetGen1bcntuforcemode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1forceFieldGen1bcntuforcemodeMask) >> RegisterGen1forceFieldGen1bcntuforcemodeShift)
}

func (r *RegisterGen1forceType) SetGen1bcntuforcemode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1forceFieldGen1bcntuforcemodeMask)|(uint32(value)<<RegisterGen1forceFieldGen1bcntuforcemodeShift))
}

const (
	RegisterGen1forceFieldGen1anciforceShift = 10
	RegisterGen1forceFieldGen1anciforceMask  = 0x400
)

func (r *RegisterGen1forceType) GetGen1anciforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGen1forceFieldGen1anciforceMask) != 0
}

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

func (r *RegisterGen1forceType) GetGen1anciforcemode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1forceFieldGen1anciforcemodeMask) >> RegisterGen1forceFieldGen1anciforcemodeShift)
}

func (r *RegisterGen1forceType) SetGen1anciforcemode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1forceFieldGen1anciforcemodeMask)|(uint32(value)<<RegisterGen1forceFieldGen1anciforcemodeShift))
}

const (
	RegisterGen1forceFieldGen1bnciforceShift = 13
	RegisterGen1forceFieldGen1bnciforceMask  = 0x2000
)

func (r *RegisterGen1forceType) GetGen1bnciforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGen1forceFieldGen1bnciforceMask) != 0
}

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

func (r *RegisterGen1forceType) GetGen1bnciforcemode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1forceFieldGen1bnciforcemodeMask) >> RegisterGen1forceFieldGen1bnciforcemodeShift)
}

func (r *RegisterGen1forceType) SetGen1bnciforcemode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1forceFieldGen1bnciforcemodeMask)|(uint32(value)<<RegisterGen1forceFieldGen1bnciforcemodeShift))
}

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

func (r *RegisterGen1aType) GetUtez() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1aFieldUtezMask) >> RegisterGen1aFieldUtezShift)
}

func (r *RegisterGen1aType) SetUtez(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1aFieldUtezMask)|(uint32(value)<<RegisterGen1aFieldUtezShift))
}

const (
	RegisterGen1aFieldUtepShift = 2
	RegisterGen1aFieldUtepMask  = 0xc
)

func (r *RegisterGen1aType) GetUtep() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1aFieldUtepMask) >> RegisterGen1aFieldUtepShift)
}

func (r *RegisterGen1aType) SetUtep(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1aFieldUtepMask)|(uint32(value)<<RegisterGen1aFieldUtepShift))
}

const (
	RegisterGen1aFieldUteaShift = 4
	RegisterGen1aFieldUteaMask  = 0x30
)

func (r *RegisterGen1aType) GetUtea() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1aFieldUteaMask) >> RegisterGen1aFieldUteaShift)
}

func (r *RegisterGen1aType) SetUtea(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1aFieldUteaMask)|(uint32(value)<<RegisterGen1aFieldUteaShift))
}

const (
	RegisterGen1aFieldUtebShift = 6
	RegisterGen1aFieldUtebMask  = 0xc0
)

func (r *RegisterGen1aType) GetUteb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1aFieldUtebMask) >> RegisterGen1aFieldUtebShift)
}

func (r *RegisterGen1aType) SetUteb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1aFieldUtebMask)|(uint32(value)<<RegisterGen1aFieldUtebShift))
}

const (
	RegisterGen1aFieldUt0Shift = 8
	RegisterGen1aFieldUt0Mask  = 0x300
)

func (r *RegisterGen1aType) GetUt0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1aFieldUt0Mask) >> RegisterGen1aFieldUt0Shift)
}

func (r *RegisterGen1aType) SetUt0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1aFieldUt0Mask)|(uint32(value)<<RegisterGen1aFieldUt0Shift))
}

const (
	RegisterGen1aFieldUt1Shift = 10
	RegisterGen1aFieldUt1Mask  = 0xc00
)

func (r *RegisterGen1aType) GetUt1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1aFieldUt1Mask) >> RegisterGen1aFieldUt1Shift)
}

func (r *RegisterGen1aType) SetUt1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1aFieldUt1Mask)|(uint32(value)<<RegisterGen1aFieldUt1Shift))
}

const (
	RegisterGen1aFieldDtezShift = 12
	RegisterGen1aFieldDtezMask  = 0x3000
)

func (r *RegisterGen1aType) GetDtez() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1aFieldDtezMask) >> RegisterGen1aFieldDtezShift)
}

func (r *RegisterGen1aType) SetDtez(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1aFieldDtezMask)|(uint32(value)<<RegisterGen1aFieldDtezShift))
}

const (
	RegisterGen1aFieldDtepShift = 14
	RegisterGen1aFieldDtepMask  = 0xc000
)

func (r *RegisterGen1aType) GetDtep() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1aFieldDtepMask) >> RegisterGen1aFieldDtepShift)
}

func (r *RegisterGen1aType) SetDtep(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1aFieldDtepMask)|(uint32(value)<<RegisterGen1aFieldDtepShift))
}

const (
	RegisterGen1aFieldDteaShift = 16
	RegisterGen1aFieldDteaMask  = 0x30000
)

func (r *RegisterGen1aType) GetDtea() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1aFieldDteaMask) >> RegisterGen1aFieldDteaShift)
}

func (r *RegisterGen1aType) SetDtea(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1aFieldDteaMask)|(uint32(value)<<RegisterGen1aFieldDteaShift))
}

const (
	RegisterGen1aFieldDtebShift = 18
	RegisterGen1aFieldDtebMask  = 0xc0000
)

func (r *RegisterGen1aType) GetDteb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1aFieldDtebMask) >> RegisterGen1aFieldDtebShift)
}

func (r *RegisterGen1aType) SetDteb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1aFieldDtebMask)|(uint32(value)<<RegisterGen1aFieldDtebShift))
}

const (
	RegisterGen1aFieldDt0Shift = 20
	RegisterGen1aFieldDt0Mask  = 0x300000
)

func (r *RegisterGen1aType) GetDt0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1aFieldDt0Mask) >> RegisterGen1aFieldDt0Shift)
}

func (r *RegisterGen1aType) SetDt0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1aFieldDt0Mask)|(uint32(value)<<RegisterGen1aFieldDt0Shift))
}

const (
	RegisterGen1aFieldDt1Shift = 22
	RegisterGen1aFieldDt1Mask  = 0xc00000
)

func (r *RegisterGen1aType) GetDt1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1aFieldDt1Mask) >> RegisterGen1aFieldDt1Shift)
}

func (r *RegisterGen1aType) SetDt1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1aFieldDt1Mask)|(uint32(value)<<RegisterGen1aFieldDt1Shift))
}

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

func (r *RegisterGen1bType) GetUtez() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1bFieldUtezMask) >> RegisterGen1bFieldUtezShift)
}

func (r *RegisterGen1bType) SetUtez(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1bFieldUtezMask)|(uint32(value)<<RegisterGen1bFieldUtezShift))
}

const (
	RegisterGen1bFieldUtepShift = 2
	RegisterGen1bFieldUtepMask  = 0xc
)

func (r *RegisterGen1bType) GetUtep() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1bFieldUtepMask) >> RegisterGen1bFieldUtepShift)
}

func (r *RegisterGen1bType) SetUtep(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1bFieldUtepMask)|(uint32(value)<<RegisterGen1bFieldUtepShift))
}

const (
	RegisterGen1bFieldUteaShift = 4
	RegisterGen1bFieldUteaMask  = 0x30
)

func (r *RegisterGen1bType) GetUtea() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1bFieldUteaMask) >> RegisterGen1bFieldUteaShift)
}

func (r *RegisterGen1bType) SetUtea(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1bFieldUteaMask)|(uint32(value)<<RegisterGen1bFieldUteaShift))
}

const (
	RegisterGen1bFieldUtebShift = 6
	RegisterGen1bFieldUtebMask  = 0xc0
)

func (r *RegisterGen1bType) GetUteb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1bFieldUtebMask) >> RegisterGen1bFieldUtebShift)
}

func (r *RegisterGen1bType) SetUteb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1bFieldUtebMask)|(uint32(value)<<RegisterGen1bFieldUtebShift))
}

const (
	RegisterGen1bFieldUt0Shift = 8
	RegisterGen1bFieldUt0Mask  = 0x300
)

func (r *RegisterGen1bType) GetUt0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1bFieldUt0Mask) >> RegisterGen1bFieldUt0Shift)
}

func (r *RegisterGen1bType) SetUt0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1bFieldUt0Mask)|(uint32(value)<<RegisterGen1bFieldUt0Shift))
}

const (
	RegisterGen1bFieldUt1Shift = 10
	RegisterGen1bFieldUt1Mask  = 0xc00
)

func (r *RegisterGen1bType) GetUt1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1bFieldUt1Mask) >> RegisterGen1bFieldUt1Shift)
}

func (r *RegisterGen1bType) SetUt1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1bFieldUt1Mask)|(uint32(value)<<RegisterGen1bFieldUt1Shift))
}

const (
	RegisterGen1bFieldDtezShift = 12
	RegisterGen1bFieldDtezMask  = 0x3000
)

func (r *RegisterGen1bType) GetDtez() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1bFieldDtezMask) >> RegisterGen1bFieldDtezShift)
}

func (r *RegisterGen1bType) SetDtez(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1bFieldDtezMask)|(uint32(value)<<RegisterGen1bFieldDtezShift))
}

const (
	RegisterGen1bFieldDtepShift = 14
	RegisterGen1bFieldDtepMask  = 0xc000
)

func (r *RegisterGen1bType) GetDtep() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1bFieldDtepMask) >> RegisterGen1bFieldDtepShift)
}

func (r *RegisterGen1bType) SetDtep(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1bFieldDtepMask)|(uint32(value)<<RegisterGen1bFieldDtepShift))
}

const (
	RegisterGen1bFieldDteaShift = 16
	RegisterGen1bFieldDteaMask  = 0x30000
)

func (r *RegisterGen1bType) GetDtea() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1bFieldDteaMask) >> RegisterGen1bFieldDteaShift)
}

func (r *RegisterGen1bType) SetDtea(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1bFieldDteaMask)|(uint32(value)<<RegisterGen1bFieldDteaShift))
}

const (
	RegisterGen1bFieldDtebShift = 18
	RegisterGen1bFieldDtebMask  = 0xc0000
)

func (r *RegisterGen1bType) GetDteb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1bFieldDtebMask) >> RegisterGen1bFieldDtebShift)
}

func (r *RegisterGen1bType) SetDteb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1bFieldDtebMask)|(uint32(value)<<RegisterGen1bFieldDtebShift))
}

const (
	RegisterGen1bFieldDt0Shift = 20
	RegisterGen1bFieldDt0Mask  = 0x300000
)

func (r *RegisterGen1bType) GetDt0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1bFieldDt0Mask) >> RegisterGen1bFieldDt0Shift)
}

func (r *RegisterGen1bType) SetDt0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1bFieldDt0Mask)|(uint32(value)<<RegisterGen1bFieldDt0Shift))
}

const (
	RegisterGen1bFieldDt1Shift = 22
	RegisterGen1bFieldDt1Mask  = 0xc00000
)

func (r *RegisterGen1bType) GetDt1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen1bFieldDt1Mask) >> RegisterGen1bFieldDt1Shift)
}

func (r *RegisterGen1bType) SetDt1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen1bFieldDt1Mask)|(uint32(value)<<RegisterGen1bFieldDt1Shift))
}

type RegisterDt1cfgType uint32

func (r *RegisterDt1cfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDt1cfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDt1cfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDt1cfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDt1cfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDt1cfgFieldDt1fedupmethodShift = 0
	RegisterDt1cfgFieldDt1fedupmethodMask  = 0xf
)

func (r *RegisterDt1cfgType) GetDt1fedupmethod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDt1cfgFieldDt1fedupmethodMask) >> RegisterDt1cfgFieldDt1fedupmethodShift)
}

func (r *RegisterDt1cfgType) SetDt1fedupmethod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDt1cfgFieldDt1fedupmethodMask)|(uint32(value)<<RegisterDt1cfgFieldDt1fedupmethodShift))
}

const (
	RegisterDt1cfgFieldDt1redupmethodShift = 4
	RegisterDt1cfgFieldDt1redupmethodMask  = 0xf0
)

func (r *RegisterDt1cfgType) GetDt1redupmethod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDt1cfgFieldDt1redupmethodMask) >> RegisterDt1cfgFieldDt1redupmethodShift)
}

func (r *RegisterDt1cfgType) SetDt1redupmethod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDt1cfgFieldDt1redupmethodMask)|(uint32(value)<<RegisterDt1cfgFieldDt1redupmethodShift))
}

const (
	RegisterDt1cfgFieldDt1debmodeShift = 8
	RegisterDt1cfgFieldDt1debmodeMask  = 0x100
)

func (r *RegisterDt1cfgType) GetDt1debmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDt1cfgFieldDt1debmodeMask) != 0
}

func (r *RegisterDt1cfgType) SetDt1debmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDt1cfgFieldDt1debmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDt1cfgFieldDt1debmodeMask)
	}
}

const (
	RegisterDt1cfgFieldDt1aoutswapShift = 9
	RegisterDt1cfgFieldDt1aoutswapMask  = 0x200
)

func (r *RegisterDt1cfgType) GetDt1aoutswap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDt1cfgFieldDt1aoutswapMask) != 0
}

func (r *RegisterDt1cfgType) SetDt1aoutswap(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDt1cfgFieldDt1aoutswapMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDt1cfgFieldDt1aoutswapMask)
	}
}

const (
	RegisterDt1cfgFieldDt1boutswapShift = 10
	RegisterDt1cfgFieldDt1boutswapMask  = 0x400
)

func (r *RegisterDt1cfgType) GetDt1boutswap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDt1cfgFieldDt1boutswapMask) != 0
}

func (r *RegisterDt1cfgType) SetDt1boutswap(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDt1cfgFieldDt1boutswapMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDt1cfgFieldDt1boutswapMask)
	}
}

const (
	RegisterDt1cfgFieldDt1redinselShift = 11
	RegisterDt1cfgFieldDt1redinselMask  = 0x800
)

func (r *RegisterDt1cfgType) GetDt1redinsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDt1cfgFieldDt1redinselMask) != 0
}

func (r *RegisterDt1cfgType) SetDt1redinsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDt1cfgFieldDt1redinselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDt1cfgFieldDt1redinselMask)
	}
}

const (
	RegisterDt1cfgFieldDt1fedinselShift = 12
	RegisterDt1cfgFieldDt1fedinselMask  = 0x1000
)

func (r *RegisterDt1cfgType) GetDt1fedinsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDt1cfgFieldDt1fedinselMask) != 0
}

func (r *RegisterDt1cfgType) SetDt1fedinsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDt1cfgFieldDt1fedinselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDt1cfgFieldDt1fedinselMask)
	}
}

const (
	RegisterDt1cfgFieldDt1redoutinvertShift = 13
	RegisterDt1cfgFieldDt1redoutinvertMask  = 0x2000
)

func (r *RegisterDt1cfgType) GetDt1redoutinvert() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDt1cfgFieldDt1redoutinvertMask) != 0
}

func (r *RegisterDt1cfgType) SetDt1redoutinvert(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDt1cfgFieldDt1redoutinvertMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDt1cfgFieldDt1redoutinvertMask)
	}
}

const (
	RegisterDt1cfgFieldDt1fedoutinvertShift = 14
	RegisterDt1cfgFieldDt1fedoutinvertMask  = 0x4000
)

func (r *RegisterDt1cfgType) GetDt1fedoutinvert() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDt1cfgFieldDt1fedoutinvertMask) != 0
}

func (r *RegisterDt1cfgType) SetDt1fedoutinvert(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDt1cfgFieldDt1fedoutinvertMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDt1cfgFieldDt1fedoutinvertMask)
	}
}

const (
	RegisterDt1cfgFieldDt1aoutbypassShift = 15
	RegisterDt1cfgFieldDt1aoutbypassMask  = 0x8000
)

func (r *RegisterDt1cfgType) GetDt1aoutbypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDt1cfgFieldDt1aoutbypassMask) != 0
}

func (r *RegisterDt1cfgType) SetDt1aoutbypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDt1cfgFieldDt1aoutbypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDt1cfgFieldDt1aoutbypassMask)
	}
}

const (
	RegisterDt1cfgFieldDt1boutbypassShift = 16
	RegisterDt1cfgFieldDt1boutbypassMask  = 0x10000
)

func (r *RegisterDt1cfgType) GetDt1boutbypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDt1cfgFieldDt1boutbypassMask) != 0
}

func (r *RegisterDt1cfgType) SetDt1boutbypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDt1cfgFieldDt1boutbypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDt1cfgFieldDt1boutbypassMask)
	}
}

const (
	RegisterDt1cfgFieldDt1clkselShift = 17
	RegisterDt1cfgFieldDt1clkselMask  = 0x20000
)

func (r *RegisterDt1cfgType) GetDt1clksel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDt1cfgFieldDt1clkselMask) != 0
}

func (r *RegisterDt1cfgType) SetDt1clksel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDt1cfgFieldDt1clkselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDt1cfgFieldDt1clkselMask)
	}
}

type RegisterDt1fedcfgType uint32

func (r *RegisterDt1fedcfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDt1fedcfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDt1fedcfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDt1fedcfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDt1fedcfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDt1fedcfgFieldDt1fedShift = 0
	RegisterDt1fedcfgFieldDt1fedMask  = 0xffff
)

func (r *RegisterDt1fedcfgType) GetDt1fed() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDt1fedcfgFieldDt1fedMask) >> RegisterDt1fedcfgFieldDt1fedShift)
}

func (r *RegisterDt1fedcfgType) SetDt1fed(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDt1fedcfgFieldDt1fedMask)|(uint32(value)<<RegisterDt1fedcfgFieldDt1fedShift))
}

type RegisterDt1redcfgType uint32

func (r *RegisterDt1redcfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDt1redcfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDt1redcfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDt1redcfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDt1redcfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDt1redcfgFieldDt1redShift = 0
	RegisterDt1redcfgFieldDt1redMask  = 0xffff
)

func (r *RegisterDt1redcfgType) GetDt1red() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDt1redcfgFieldDt1redMask) >> RegisterDt1redcfgFieldDt1redShift)
}

func (r *RegisterDt1redcfgType) SetDt1red(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDt1redcfgFieldDt1redMask)|(uint32(value)<<RegisterDt1redcfgFieldDt1redShift))
}

type RegisterCarrier1cfgType uint32

func (r *RegisterCarrier1cfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCarrier1cfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCarrier1cfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCarrier1cfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCarrier1cfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCarrier1cfgFieldCarrier1enShift = 0
	RegisterCarrier1cfgFieldCarrier1enMask  = 0x1
)

func (r *RegisterCarrier1cfgType) GetCarrier1en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCarrier1cfgFieldCarrier1enMask) != 0
}

func (r *RegisterCarrier1cfgType) SetCarrier1en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCarrier1cfgFieldCarrier1enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCarrier1cfgFieldCarrier1enMask)
	}
}

const (
	RegisterCarrier1cfgFieldCarrier1prescaleShift = 1
	RegisterCarrier1cfgFieldCarrier1prescaleMask  = 0x1e
)

func (r *RegisterCarrier1cfgType) GetCarrier1prescale() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCarrier1cfgFieldCarrier1prescaleMask) >> RegisterCarrier1cfgFieldCarrier1prescaleShift)
}

func (r *RegisterCarrier1cfgType) SetCarrier1prescale(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCarrier1cfgFieldCarrier1prescaleMask)|(uint32(value)<<RegisterCarrier1cfgFieldCarrier1prescaleShift))
}

const (
	RegisterCarrier1cfgFieldCarrier1dutyShift = 5
	RegisterCarrier1cfgFieldCarrier1dutyMask  = 0xe0
)

func (r *RegisterCarrier1cfgType) GetCarrier1duty() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCarrier1cfgFieldCarrier1dutyMask) >> RegisterCarrier1cfgFieldCarrier1dutyShift)
}

func (r *RegisterCarrier1cfgType) SetCarrier1duty(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCarrier1cfgFieldCarrier1dutyMask)|(uint32(value)<<RegisterCarrier1cfgFieldCarrier1dutyShift))
}

const (
	RegisterCarrier1cfgFieldCarrier1oshtwthShift = 8
	RegisterCarrier1cfgFieldCarrier1oshtwthMask  = 0xf00
)

func (r *RegisterCarrier1cfgType) GetCarrier1oshtwth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCarrier1cfgFieldCarrier1oshtwthMask) >> RegisterCarrier1cfgFieldCarrier1oshtwthShift)
}

func (r *RegisterCarrier1cfgType) SetCarrier1oshtwth(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCarrier1cfgFieldCarrier1oshtwthMask)|(uint32(value)<<RegisterCarrier1cfgFieldCarrier1oshtwthShift))
}

const (
	RegisterCarrier1cfgFieldCarrier1outinvertShift = 12
	RegisterCarrier1cfgFieldCarrier1outinvertMask  = 0x1000
)

func (r *RegisterCarrier1cfgType) GetCarrier1outinvert() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCarrier1cfgFieldCarrier1outinvertMask) != 0
}

func (r *RegisterCarrier1cfgType) SetCarrier1outinvert(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCarrier1cfgFieldCarrier1outinvertMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCarrier1cfgFieldCarrier1outinvertMask)
	}
}

const (
	RegisterCarrier1cfgFieldCarrier1ininvertShift = 13
	RegisterCarrier1cfgFieldCarrier1ininvertMask  = 0x2000
)

func (r *RegisterCarrier1cfgType) GetCarrier1ininvert() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCarrier1cfgFieldCarrier1ininvertMask) != 0
}

func (r *RegisterCarrier1cfgType) SetCarrier1ininvert(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCarrier1cfgFieldCarrier1ininvertMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCarrier1cfgFieldCarrier1ininvertMask)
	}
}

type RegisterFh1cfg0Type uint32

func (r *RegisterFh1cfg0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFh1cfg0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFh1cfg0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFh1cfg0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFh1cfg0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFh1cfg0FieldFh1swcbcShift = 0
	RegisterFh1cfg0FieldFh1swcbcMask  = 0x1
)

func (r *RegisterFh1cfg0Type) GetFh1swcbc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFh1cfg0FieldFh1swcbcMask) != 0
}

func (r *RegisterFh1cfg0Type) SetFh1swcbc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFh1cfg0FieldFh1swcbcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFh1cfg0FieldFh1swcbcMask)
	}
}

const (
	RegisterFh1cfg0FieldFh1f2cbcShift = 1
	RegisterFh1cfg0FieldFh1f2cbcMask  = 0x2
)

func (r *RegisterFh1cfg0Type) GetFh1f2cbc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFh1cfg0FieldFh1f2cbcMask) != 0
}

func (r *RegisterFh1cfg0Type) SetFh1f2cbc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFh1cfg0FieldFh1f2cbcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFh1cfg0FieldFh1f2cbcMask)
	}
}

const (
	RegisterFh1cfg0FieldFh1f1cbcShift = 2
	RegisterFh1cfg0FieldFh1f1cbcMask  = 0x4
)

func (r *RegisterFh1cfg0Type) GetFh1f1cbc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFh1cfg0FieldFh1f1cbcMask) != 0
}

func (r *RegisterFh1cfg0Type) SetFh1f1cbc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFh1cfg0FieldFh1f1cbcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFh1cfg0FieldFh1f1cbcMask)
	}
}

const (
	RegisterFh1cfg0FieldFh1f0cbcShift = 3
	RegisterFh1cfg0FieldFh1f0cbcMask  = 0x8
)

func (r *RegisterFh1cfg0Type) GetFh1f0cbc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFh1cfg0FieldFh1f0cbcMask) != 0
}

func (r *RegisterFh1cfg0Type) SetFh1f0cbc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFh1cfg0FieldFh1f0cbcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFh1cfg0FieldFh1f0cbcMask)
	}
}

const (
	RegisterFh1cfg0FieldFh1swostShift = 4
	RegisterFh1cfg0FieldFh1swostMask  = 0x10
)

func (r *RegisterFh1cfg0Type) GetFh1swost() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFh1cfg0FieldFh1swostMask) != 0
}

func (r *RegisterFh1cfg0Type) SetFh1swost(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFh1cfg0FieldFh1swostMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFh1cfg0FieldFh1swostMask)
	}
}

const (
	RegisterFh1cfg0FieldFh1f2ostShift = 5
	RegisterFh1cfg0FieldFh1f2ostMask  = 0x20
)

func (r *RegisterFh1cfg0Type) GetFh1f2ost() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFh1cfg0FieldFh1f2ostMask) != 0
}

func (r *RegisterFh1cfg0Type) SetFh1f2ost(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFh1cfg0FieldFh1f2ostMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFh1cfg0FieldFh1f2ostMask)
	}
}

const (
	RegisterFh1cfg0FieldFh1f1ostShift = 6
	RegisterFh1cfg0FieldFh1f1ostMask  = 0x40
)

func (r *RegisterFh1cfg0Type) GetFh1f1ost() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFh1cfg0FieldFh1f1ostMask) != 0
}

func (r *RegisterFh1cfg0Type) SetFh1f1ost(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFh1cfg0FieldFh1f1ostMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFh1cfg0FieldFh1f1ostMask)
	}
}

const (
	RegisterFh1cfg0FieldFh1f0ostShift = 7
	RegisterFh1cfg0FieldFh1f0ostMask  = 0x80
)

func (r *RegisterFh1cfg0Type) GetFh1f0ost() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFh1cfg0FieldFh1f0ostMask) != 0
}

func (r *RegisterFh1cfg0Type) SetFh1f0ost(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFh1cfg0FieldFh1f0ostMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFh1cfg0FieldFh1f0ostMask)
	}
}

const (
	RegisterFh1cfg0FieldFh1acbcdShift = 8
	RegisterFh1cfg0FieldFh1acbcdMask  = 0x300
)

func (r *RegisterFh1cfg0Type) GetFh1acbcd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFh1cfg0FieldFh1acbcdMask) >> RegisterFh1cfg0FieldFh1acbcdShift)
}

func (r *RegisterFh1cfg0Type) SetFh1acbcd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFh1cfg0FieldFh1acbcdMask)|(uint32(value)<<RegisterFh1cfg0FieldFh1acbcdShift))
}

const (
	RegisterFh1cfg0FieldFh1acbcuShift = 10
	RegisterFh1cfg0FieldFh1acbcuMask  = 0xc00
)

func (r *RegisterFh1cfg0Type) GetFh1acbcu() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFh1cfg0FieldFh1acbcuMask) >> RegisterFh1cfg0FieldFh1acbcuShift)
}

func (r *RegisterFh1cfg0Type) SetFh1acbcu(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFh1cfg0FieldFh1acbcuMask)|(uint32(value)<<RegisterFh1cfg0FieldFh1acbcuShift))
}

const (
	RegisterFh1cfg0FieldFh1aostdShift = 12
	RegisterFh1cfg0FieldFh1aostdMask  = 0x3000
)

func (r *RegisterFh1cfg0Type) GetFh1aostd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFh1cfg0FieldFh1aostdMask) >> RegisterFh1cfg0FieldFh1aostdShift)
}

func (r *RegisterFh1cfg0Type) SetFh1aostd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFh1cfg0FieldFh1aostdMask)|(uint32(value)<<RegisterFh1cfg0FieldFh1aostdShift))
}

const (
	RegisterFh1cfg0FieldFh1aostuShift = 14
	RegisterFh1cfg0FieldFh1aostuMask  = 0xc000
)

func (r *RegisterFh1cfg0Type) GetFh1aostu() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFh1cfg0FieldFh1aostuMask) >> RegisterFh1cfg0FieldFh1aostuShift)
}

func (r *RegisterFh1cfg0Type) SetFh1aostu(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFh1cfg0FieldFh1aostuMask)|(uint32(value)<<RegisterFh1cfg0FieldFh1aostuShift))
}

const (
	RegisterFh1cfg0FieldFh1bcbcdShift = 16
	RegisterFh1cfg0FieldFh1bcbcdMask  = 0x30000
)

func (r *RegisterFh1cfg0Type) GetFh1bcbcd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFh1cfg0FieldFh1bcbcdMask) >> RegisterFh1cfg0FieldFh1bcbcdShift)
}

func (r *RegisterFh1cfg0Type) SetFh1bcbcd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFh1cfg0FieldFh1bcbcdMask)|(uint32(value)<<RegisterFh1cfg0FieldFh1bcbcdShift))
}

const (
	RegisterFh1cfg0FieldFh1bcbcuShift = 18
	RegisterFh1cfg0FieldFh1bcbcuMask  = 0xc0000
)

func (r *RegisterFh1cfg0Type) GetFh1bcbcu() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFh1cfg0FieldFh1bcbcuMask) >> RegisterFh1cfg0FieldFh1bcbcuShift)
}

func (r *RegisterFh1cfg0Type) SetFh1bcbcu(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFh1cfg0FieldFh1bcbcuMask)|(uint32(value)<<RegisterFh1cfg0FieldFh1bcbcuShift))
}

const (
	RegisterFh1cfg0FieldFh1bostdShift = 20
	RegisterFh1cfg0FieldFh1bostdMask  = 0x300000
)

func (r *RegisterFh1cfg0Type) GetFh1bostd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFh1cfg0FieldFh1bostdMask) >> RegisterFh1cfg0FieldFh1bostdShift)
}

func (r *RegisterFh1cfg0Type) SetFh1bostd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFh1cfg0FieldFh1bostdMask)|(uint32(value)<<RegisterFh1cfg0FieldFh1bostdShift))
}

const (
	RegisterFh1cfg0FieldFh1bostuShift = 22
	RegisterFh1cfg0FieldFh1bostuMask  = 0xc00000
)

func (r *RegisterFh1cfg0Type) GetFh1bostu() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFh1cfg0FieldFh1bostuMask) >> RegisterFh1cfg0FieldFh1bostuShift)
}

func (r *RegisterFh1cfg0Type) SetFh1bostu(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFh1cfg0FieldFh1bostuMask)|(uint32(value)<<RegisterFh1cfg0FieldFh1bostuShift))
}

type RegisterFh1cfg1Type uint32

func (r *RegisterFh1cfg1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFh1cfg1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFh1cfg1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFh1cfg1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFh1cfg1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFh1cfg1FieldFh1clrostShift = 0
	RegisterFh1cfg1FieldFh1clrostMask  = 0x1
)

func (r *RegisterFh1cfg1Type) GetFh1clrost() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFh1cfg1FieldFh1clrostMask) != 0
}

func (r *RegisterFh1cfg1Type) SetFh1clrost(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFh1cfg1FieldFh1clrostMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFh1cfg1FieldFh1clrostMask)
	}
}

const (
	RegisterFh1cfg1FieldFh1cbcpulseShift = 1
	RegisterFh1cfg1FieldFh1cbcpulseMask  = 0x6
)

func (r *RegisterFh1cfg1Type) GetFh1cbcpulse() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFh1cfg1FieldFh1cbcpulseMask) >> RegisterFh1cfg1FieldFh1cbcpulseShift)
}

func (r *RegisterFh1cfg1Type) SetFh1cbcpulse(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFh1cfg1FieldFh1cbcpulseMask)|(uint32(value)<<RegisterFh1cfg1FieldFh1cbcpulseShift))
}

const (
	RegisterFh1cfg1FieldFh1forcecbcShift = 3
	RegisterFh1cfg1FieldFh1forcecbcMask  = 0x8
)

func (r *RegisterFh1cfg1Type) GetFh1forcecbc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFh1cfg1FieldFh1forcecbcMask) != 0
}

func (r *RegisterFh1cfg1Type) SetFh1forcecbc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFh1cfg1FieldFh1forcecbcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFh1cfg1FieldFh1forcecbcMask)
	}
}

const (
	RegisterFh1cfg1FieldFh1forceostShift = 4
	RegisterFh1cfg1FieldFh1forceostMask  = 0x10
)

func (r *RegisterFh1cfg1Type) GetFh1forceost() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFh1cfg1FieldFh1forceostMask) != 0
}

func (r *RegisterFh1cfg1Type) SetFh1forceost(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFh1cfg1FieldFh1forceostMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFh1cfg1FieldFh1forceostMask)
	}
}

type RegisterFh1statusType uint32

func (r *RegisterFh1statusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFh1statusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFh1statusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFh1statusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFh1statusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFh1statusFieldFh1cbconShift = 0
	RegisterFh1statusFieldFh1cbconMask  = 0x1
)

func (r *RegisterFh1statusType) GetFh1cbcon() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFh1statusFieldFh1cbconMask) != 0
}

const (
	RegisterFh1statusFieldFh1ostonShift = 1
	RegisterFh1statusFieldFh1ostonMask  = 0x2
)

func (r *RegisterFh1statusType) GetFh1oston() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFh1statusFieldFh1ostonMask) != 0
}

type RegisterGen2stmpcfgType uint32

func (r *RegisterGen2stmpcfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGen2stmpcfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGen2stmpcfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGen2stmpcfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGen2stmpcfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGen2stmpcfgFieldGen2aupmethodShift = 0
	RegisterGen2stmpcfgFieldGen2aupmethodMask  = 0xf
)

func (r *RegisterGen2stmpcfgType) GetGen2aupmethod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2stmpcfgFieldGen2aupmethodMask) >> RegisterGen2stmpcfgFieldGen2aupmethodShift)
}

func (r *RegisterGen2stmpcfgType) SetGen2aupmethod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2stmpcfgFieldGen2aupmethodMask)|(uint32(value)<<RegisterGen2stmpcfgFieldGen2aupmethodShift))
}

const (
	RegisterGen2stmpcfgFieldGen2bupmethodShift = 4
	RegisterGen2stmpcfgFieldGen2bupmethodMask  = 0xf0
)

func (r *RegisterGen2stmpcfgType) GetGen2bupmethod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2stmpcfgFieldGen2bupmethodMask) >> RegisterGen2stmpcfgFieldGen2bupmethodShift)
}

func (r *RegisterGen2stmpcfgType) SetGen2bupmethod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2stmpcfgFieldGen2bupmethodMask)|(uint32(value)<<RegisterGen2stmpcfgFieldGen2bupmethodShift))
}

const (
	RegisterGen2stmpcfgFieldGen2ashdwfullShift = 8
	RegisterGen2stmpcfgFieldGen2ashdwfullMask  = 0x100
)

func (r *RegisterGen2stmpcfgType) GetGen2ashdwfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGen2stmpcfgFieldGen2ashdwfullMask) != 0
}

func (r *RegisterGen2stmpcfgType) SetGen2ashdwfull(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGen2stmpcfgFieldGen2ashdwfullMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGen2stmpcfgFieldGen2ashdwfullMask)
	}
}

const (
	RegisterGen2stmpcfgFieldGen2bshdwfullShift = 9
	RegisterGen2stmpcfgFieldGen2bshdwfullMask  = 0x200
)

func (r *RegisterGen2stmpcfgType) GetGen2bshdwfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGen2stmpcfgFieldGen2bshdwfullMask) != 0
}

func (r *RegisterGen2stmpcfgType) SetGen2bshdwfull(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGen2stmpcfgFieldGen2bshdwfullMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGen2stmpcfgFieldGen2bshdwfullMask)
	}
}

type RegisterGen2tstmpaType uint32

func (r *RegisterGen2tstmpaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGen2tstmpaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGen2tstmpaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGen2tstmpaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGen2tstmpaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGen2tstmpaFieldGen2aShift = 0
	RegisterGen2tstmpaFieldGen2aMask  = 0xffff
)

func (r *RegisterGen2tstmpaType) GetGen2a() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterGen2tstmpaFieldGen2aMask) >> RegisterGen2tstmpaFieldGen2aShift)
}

func (r *RegisterGen2tstmpaType) SetGen2a(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2tstmpaFieldGen2aMask)|(uint32(value)<<RegisterGen2tstmpaFieldGen2aShift))
}

type RegisterGen2tstmpbType uint32

func (r *RegisterGen2tstmpbType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGen2tstmpbType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGen2tstmpbType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGen2tstmpbType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGen2tstmpbType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGen2tstmpbFieldGen2bShift = 0
	RegisterGen2tstmpbFieldGen2bMask  = 0xffff
)

func (r *RegisterGen2tstmpbType) GetGen2b() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterGen2tstmpbFieldGen2bMask) >> RegisterGen2tstmpbFieldGen2bShift)
}

func (r *RegisterGen2tstmpbType) SetGen2b(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2tstmpbFieldGen2bMask)|(uint32(value)<<RegisterGen2tstmpbFieldGen2bShift))
}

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

func (r *RegisterGen2cfg0Type) GetGen2cfgupmethod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2cfg0FieldGen2cfgupmethodMask) >> RegisterGen2cfg0FieldGen2cfgupmethodShift)
}

func (r *RegisterGen2cfg0Type) SetGen2cfgupmethod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2cfg0FieldGen2cfgupmethodMask)|(uint32(value)<<RegisterGen2cfg0FieldGen2cfgupmethodShift))
}

const (
	RegisterGen2cfg0FieldGen2t0selShift = 4
	RegisterGen2cfg0FieldGen2t0selMask  = 0x70
)

func (r *RegisterGen2cfg0Type) GetGen2t0sel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2cfg0FieldGen2t0selMask) >> RegisterGen2cfg0FieldGen2t0selShift)
}

func (r *RegisterGen2cfg0Type) SetGen2t0sel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2cfg0FieldGen2t0selMask)|(uint32(value)<<RegisterGen2cfg0FieldGen2t0selShift))
}

const (
	RegisterGen2cfg0FieldGen2t1selShift = 7
	RegisterGen2cfg0FieldGen2t1selMask  = 0x380
)

func (r *RegisterGen2cfg0Type) GetGen2t1sel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2cfg0FieldGen2t1selMask) >> RegisterGen2cfg0FieldGen2t1selShift)
}

func (r *RegisterGen2cfg0Type) SetGen2t1sel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2cfg0FieldGen2t1selMask)|(uint32(value)<<RegisterGen2cfg0FieldGen2t1selShift))
}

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

func (r *RegisterGen2forceType) GetGen2cntuforceupmethod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2forceFieldGen2cntuforceupmethodMask) >> RegisterGen2forceFieldGen2cntuforceupmethodShift)
}

func (r *RegisterGen2forceType) SetGen2cntuforceupmethod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2forceFieldGen2cntuforceupmethodMask)|(uint32(value)<<RegisterGen2forceFieldGen2cntuforceupmethodShift))
}

const (
	RegisterGen2forceFieldGen2acntuforcemodeShift = 6
	RegisterGen2forceFieldGen2acntuforcemodeMask  = 0xc0
)

func (r *RegisterGen2forceType) GetGen2acntuforcemode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2forceFieldGen2acntuforcemodeMask) >> RegisterGen2forceFieldGen2acntuforcemodeShift)
}

func (r *RegisterGen2forceType) SetGen2acntuforcemode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2forceFieldGen2acntuforcemodeMask)|(uint32(value)<<RegisterGen2forceFieldGen2acntuforcemodeShift))
}

const (
	RegisterGen2forceFieldGen2bcntuforcemodeShift = 8
	RegisterGen2forceFieldGen2bcntuforcemodeMask  = 0x300
)

func (r *RegisterGen2forceType) GetGen2bcntuforcemode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2forceFieldGen2bcntuforcemodeMask) >> RegisterGen2forceFieldGen2bcntuforcemodeShift)
}

func (r *RegisterGen2forceType) SetGen2bcntuforcemode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2forceFieldGen2bcntuforcemodeMask)|(uint32(value)<<RegisterGen2forceFieldGen2bcntuforcemodeShift))
}

const (
	RegisterGen2forceFieldGen2anciforceShift = 10
	RegisterGen2forceFieldGen2anciforceMask  = 0x400
)

func (r *RegisterGen2forceType) GetGen2anciforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGen2forceFieldGen2anciforceMask) != 0
}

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

func (r *RegisterGen2forceType) GetGen2anciforcemode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2forceFieldGen2anciforcemodeMask) >> RegisterGen2forceFieldGen2anciforcemodeShift)
}

func (r *RegisterGen2forceType) SetGen2anciforcemode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2forceFieldGen2anciforcemodeMask)|(uint32(value)<<RegisterGen2forceFieldGen2anciforcemodeShift))
}

const (
	RegisterGen2forceFieldGen2bnciforceShift = 13
	RegisterGen2forceFieldGen2bnciforceMask  = 0x2000
)

func (r *RegisterGen2forceType) GetGen2bnciforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGen2forceFieldGen2bnciforceMask) != 0
}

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

func (r *RegisterGen2forceType) GetGen2bnciforcemode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2forceFieldGen2bnciforcemodeMask) >> RegisterGen2forceFieldGen2bnciforcemodeShift)
}

func (r *RegisterGen2forceType) SetGen2bnciforcemode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2forceFieldGen2bnciforcemodeMask)|(uint32(value)<<RegisterGen2forceFieldGen2bnciforcemodeShift))
}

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

func (r *RegisterGen2aType) GetUtez() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2aFieldUtezMask) >> RegisterGen2aFieldUtezShift)
}

func (r *RegisterGen2aType) SetUtez(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2aFieldUtezMask)|(uint32(value)<<RegisterGen2aFieldUtezShift))
}

const (
	RegisterGen2aFieldUtepShift = 2
	RegisterGen2aFieldUtepMask  = 0xc
)

func (r *RegisterGen2aType) GetUtep() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2aFieldUtepMask) >> RegisterGen2aFieldUtepShift)
}

func (r *RegisterGen2aType) SetUtep(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2aFieldUtepMask)|(uint32(value)<<RegisterGen2aFieldUtepShift))
}

const (
	RegisterGen2aFieldUteaShift = 4
	RegisterGen2aFieldUteaMask  = 0x30
)

func (r *RegisterGen2aType) GetUtea() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2aFieldUteaMask) >> RegisterGen2aFieldUteaShift)
}

func (r *RegisterGen2aType) SetUtea(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2aFieldUteaMask)|(uint32(value)<<RegisterGen2aFieldUteaShift))
}

const (
	RegisterGen2aFieldUtebShift = 6
	RegisterGen2aFieldUtebMask  = 0xc0
)

func (r *RegisterGen2aType) GetUteb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2aFieldUtebMask) >> RegisterGen2aFieldUtebShift)
}

func (r *RegisterGen2aType) SetUteb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2aFieldUtebMask)|(uint32(value)<<RegisterGen2aFieldUtebShift))
}

const (
	RegisterGen2aFieldUt0Shift = 8
	RegisterGen2aFieldUt0Mask  = 0x300
)

func (r *RegisterGen2aType) GetUt0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2aFieldUt0Mask) >> RegisterGen2aFieldUt0Shift)
}

func (r *RegisterGen2aType) SetUt0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2aFieldUt0Mask)|(uint32(value)<<RegisterGen2aFieldUt0Shift))
}

const (
	RegisterGen2aFieldUt1Shift = 10
	RegisterGen2aFieldUt1Mask  = 0xc00
)

func (r *RegisterGen2aType) GetUt1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2aFieldUt1Mask) >> RegisterGen2aFieldUt1Shift)
}

func (r *RegisterGen2aType) SetUt1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2aFieldUt1Mask)|(uint32(value)<<RegisterGen2aFieldUt1Shift))
}

const (
	RegisterGen2aFieldDtezShift = 12
	RegisterGen2aFieldDtezMask  = 0x3000
)

func (r *RegisterGen2aType) GetDtez() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2aFieldDtezMask) >> RegisterGen2aFieldDtezShift)
}

func (r *RegisterGen2aType) SetDtez(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2aFieldDtezMask)|(uint32(value)<<RegisterGen2aFieldDtezShift))
}

const (
	RegisterGen2aFieldDtepShift = 14
	RegisterGen2aFieldDtepMask  = 0xc000
)

func (r *RegisterGen2aType) GetDtep() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2aFieldDtepMask) >> RegisterGen2aFieldDtepShift)
}

func (r *RegisterGen2aType) SetDtep(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2aFieldDtepMask)|(uint32(value)<<RegisterGen2aFieldDtepShift))
}

const (
	RegisterGen2aFieldDteaShift = 16
	RegisterGen2aFieldDteaMask  = 0x30000
)

func (r *RegisterGen2aType) GetDtea() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2aFieldDteaMask) >> RegisterGen2aFieldDteaShift)
}

func (r *RegisterGen2aType) SetDtea(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2aFieldDteaMask)|(uint32(value)<<RegisterGen2aFieldDteaShift))
}

const (
	RegisterGen2aFieldDtebShift = 18
	RegisterGen2aFieldDtebMask  = 0xc0000
)

func (r *RegisterGen2aType) GetDteb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2aFieldDtebMask) >> RegisterGen2aFieldDtebShift)
}

func (r *RegisterGen2aType) SetDteb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2aFieldDtebMask)|(uint32(value)<<RegisterGen2aFieldDtebShift))
}

const (
	RegisterGen2aFieldDt0Shift = 20
	RegisterGen2aFieldDt0Mask  = 0x300000
)

func (r *RegisterGen2aType) GetDt0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2aFieldDt0Mask) >> RegisterGen2aFieldDt0Shift)
}

func (r *RegisterGen2aType) SetDt0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2aFieldDt0Mask)|(uint32(value)<<RegisterGen2aFieldDt0Shift))
}

const (
	RegisterGen2aFieldDt1Shift = 22
	RegisterGen2aFieldDt1Mask  = 0xc00000
)

func (r *RegisterGen2aType) GetDt1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2aFieldDt1Mask) >> RegisterGen2aFieldDt1Shift)
}

func (r *RegisterGen2aType) SetDt1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2aFieldDt1Mask)|(uint32(value)<<RegisterGen2aFieldDt1Shift))
}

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

func (r *RegisterGen2bType) GetUtez() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2bFieldUtezMask) >> RegisterGen2bFieldUtezShift)
}

func (r *RegisterGen2bType) SetUtez(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2bFieldUtezMask)|(uint32(value)<<RegisterGen2bFieldUtezShift))
}

const (
	RegisterGen2bFieldUtepShift = 2
	RegisterGen2bFieldUtepMask  = 0xc
)

func (r *RegisterGen2bType) GetUtep() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2bFieldUtepMask) >> RegisterGen2bFieldUtepShift)
}

func (r *RegisterGen2bType) SetUtep(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2bFieldUtepMask)|(uint32(value)<<RegisterGen2bFieldUtepShift))
}

const (
	RegisterGen2bFieldUteaShift = 4
	RegisterGen2bFieldUteaMask  = 0x30
)

func (r *RegisterGen2bType) GetUtea() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2bFieldUteaMask) >> RegisterGen2bFieldUteaShift)
}

func (r *RegisterGen2bType) SetUtea(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2bFieldUteaMask)|(uint32(value)<<RegisterGen2bFieldUteaShift))
}

const (
	RegisterGen2bFieldUtebShift = 6
	RegisterGen2bFieldUtebMask  = 0xc0
)

func (r *RegisterGen2bType) GetUteb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2bFieldUtebMask) >> RegisterGen2bFieldUtebShift)
}

func (r *RegisterGen2bType) SetUteb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2bFieldUtebMask)|(uint32(value)<<RegisterGen2bFieldUtebShift))
}

const (
	RegisterGen2bFieldUt0Shift = 8
	RegisterGen2bFieldUt0Mask  = 0x300
)

func (r *RegisterGen2bType) GetUt0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2bFieldUt0Mask) >> RegisterGen2bFieldUt0Shift)
}

func (r *RegisterGen2bType) SetUt0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2bFieldUt0Mask)|(uint32(value)<<RegisterGen2bFieldUt0Shift))
}

const (
	RegisterGen2bFieldUt1Shift = 10
	RegisterGen2bFieldUt1Mask  = 0xc00
)

func (r *RegisterGen2bType) GetUt1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2bFieldUt1Mask) >> RegisterGen2bFieldUt1Shift)
}

func (r *RegisterGen2bType) SetUt1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2bFieldUt1Mask)|(uint32(value)<<RegisterGen2bFieldUt1Shift))
}

const (
	RegisterGen2bFieldDtezShift = 12
	RegisterGen2bFieldDtezMask  = 0x3000
)

func (r *RegisterGen2bType) GetDtez() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2bFieldDtezMask) >> RegisterGen2bFieldDtezShift)
}

func (r *RegisterGen2bType) SetDtez(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2bFieldDtezMask)|(uint32(value)<<RegisterGen2bFieldDtezShift))
}

const (
	RegisterGen2bFieldDtepShift = 14
	RegisterGen2bFieldDtepMask  = 0xc000
)

func (r *RegisterGen2bType) GetDtep() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2bFieldDtepMask) >> RegisterGen2bFieldDtepShift)
}

func (r *RegisterGen2bType) SetDtep(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2bFieldDtepMask)|(uint32(value)<<RegisterGen2bFieldDtepShift))
}

const (
	RegisterGen2bFieldDteaShift = 16
	RegisterGen2bFieldDteaMask  = 0x30000
)

func (r *RegisterGen2bType) GetDtea() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2bFieldDteaMask) >> RegisterGen2bFieldDteaShift)
}

func (r *RegisterGen2bType) SetDtea(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2bFieldDteaMask)|(uint32(value)<<RegisterGen2bFieldDteaShift))
}

const (
	RegisterGen2bFieldDtebShift = 18
	RegisterGen2bFieldDtebMask  = 0xc0000
)

func (r *RegisterGen2bType) GetDteb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2bFieldDtebMask) >> RegisterGen2bFieldDtebShift)
}

func (r *RegisterGen2bType) SetDteb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2bFieldDtebMask)|(uint32(value)<<RegisterGen2bFieldDtebShift))
}

const (
	RegisterGen2bFieldDt0Shift = 20
	RegisterGen2bFieldDt0Mask  = 0x300000
)

func (r *RegisterGen2bType) GetDt0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2bFieldDt0Mask) >> RegisterGen2bFieldDt0Shift)
}

func (r *RegisterGen2bType) SetDt0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2bFieldDt0Mask)|(uint32(value)<<RegisterGen2bFieldDt0Shift))
}

const (
	RegisterGen2bFieldDt1Shift = 22
	RegisterGen2bFieldDt1Mask  = 0xc00000
)

func (r *RegisterGen2bType) GetDt1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGen2bFieldDt1Mask) >> RegisterGen2bFieldDt1Shift)
}

func (r *RegisterGen2bType) SetDt1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGen2bFieldDt1Mask)|(uint32(value)<<RegisterGen2bFieldDt1Shift))
}

type RegisterDt2cfgType uint32

func (r *RegisterDt2cfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDt2cfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDt2cfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDt2cfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDt2cfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDt2cfgFieldDt2fedupmethodShift = 0
	RegisterDt2cfgFieldDt2fedupmethodMask  = 0xf
)

func (r *RegisterDt2cfgType) GetDt2fedupmethod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDt2cfgFieldDt2fedupmethodMask) >> RegisterDt2cfgFieldDt2fedupmethodShift)
}

func (r *RegisterDt2cfgType) SetDt2fedupmethod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDt2cfgFieldDt2fedupmethodMask)|(uint32(value)<<RegisterDt2cfgFieldDt2fedupmethodShift))
}

const (
	RegisterDt2cfgFieldDt2redupmethodShift = 4
	RegisterDt2cfgFieldDt2redupmethodMask  = 0xf0
)

func (r *RegisterDt2cfgType) GetDt2redupmethod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDt2cfgFieldDt2redupmethodMask) >> RegisterDt2cfgFieldDt2redupmethodShift)
}

func (r *RegisterDt2cfgType) SetDt2redupmethod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDt2cfgFieldDt2redupmethodMask)|(uint32(value)<<RegisterDt2cfgFieldDt2redupmethodShift))
}

const (
	RegisterDt2cfgFieldDt2debmodeShift = 8
	RegisterDt2cfgFieldDt2debmodeMask  = 0x100
)

func (r *RegisterDt2cfgType) GetDt2debmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDt2cfgFieldDt2debmodeMask) != 0
}

func (r *RegisterDt2cfgType) SetDt2debmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDt2cfgFieldDt2debmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDt2cfgFieldDt2debmodeMask)
	}
}

const (
	RegisterDt2cfgFieldDt2aoutswapShift = 9
	RegisterDt2cfgFieldDt2aoutswapMask  = 0x200
)

func (r *RegisterDt2cfgType) GetDt2aoutswap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDt2cfgFieldDt2aoutswapMask) != 0
}

func (r *RegisterDt2cfgType) SetDt2aoutswap(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDt2cfgFieldDt2aoutswapMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDt2cfgFieldDt2aoutswapMask)
	}
}

const (
	RegisterDt2cfgFieldDt2boutswapShift = 10
	RegisterDt2cfgFieldDt2boutswapMask  = 0x400
)

func (r *RegisterDt2cfgType) GetDt2boutswap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDt2cfgFieldDt2boutswapMask) != 0
}

func (r *RegisterDt2cfgType) SetDt2boutswap(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDt2cfgFieldDt2boutswapMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDt2cfgFieldDt2boutswapMask)
	}
}

const (
	RegisterDt2cfgFieldDt2redinselShift = 11
	RegisterDt2cfgFieldDt2redinselMask  = 0x800
)

func (r *RegisterDt2cfgType) GetDt2redinsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDt2cfgFieldDt2redinselMask) != 0
}

func (r *RegisterDt2cfgType) SetDt2redinsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDt2cfgFieldDt2redinselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDt2cfgFieldDt2redinselMask)
	}
}

const (
	RegisterDt2cfgFieldDt2fedinselShift = 12
	RegisterDt2cfgFieldDt2fedinselMask  = 0x1000
)

func (r *RegisterDt2cfgType) GetDt2fedinsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDt2cfgFieldDt2fedinselMask) != 0
}

func (r *RegisterDt2cfgType) SetDt2fedinsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDt2cfgFieldDt2fedinselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDt2cfgFieldDt2fedinselMask)
	}
}

const (
	RegisterDt2cfgFieldDt2redoutinvertShift = 13
	RegisterDt2cfgFieldDt2redoutinvertMask  = 0x2000
)

func (r *RegisterDt2cfgType) GetDt2redoutinvert() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDt2cfgFieldDt2redoutinvertMask) != 0
}

func (r *RegisterDt2cfgType) SetDt2redoutinvert(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDt2cfgFieldDt2redoutinvertMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDt2cfgFieldDt2redoutinvertMask)
	}
}

const (
	RegisterDt2cfgFieldDt2fedoutinvertShift = 14
	RegisterDt2cfgFieldDt2fedoutinvertMask  = 0x4000
)

func (r *RegisterDt2cfgType) GetDt2fedoutinvert() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDt2cfgFieldDt2fedoutinvertMask) != 0
}

func (r *RegisterDt2cfgType) SetDt2fedoutinvert(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDt2cfgFieldDt2fedoutinvertMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDt2cfgFieldDt2fedoutinvertMask)
	}
}

const (
	RegisterDt2cfgFieldDt2aoutbypassShift = 15
	RegisterDt2cfgFieldDt2aoutbypassMask  = 0x8000
)

func (r *RegisterDt2cfgType) GetDt2aoutbypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDt2cfgFieldDt2aoutbypassMask) != 0
}

func (r *RegisterDt2cfgType) SetDt2aoutbypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDt2cfgFieldDt2aoutbypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDt2cfgFieldDt2aoutbypassMask)
	}
}

const (
	RegisterDt2cfgFieldDt2boutbypassShift = 16
	RegisterDt2cfgFieldDt2boutbypassMask  = 0x10000
)

func (r *RegisterDt2cfgType) GetDt2boutbypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDt2cfgFieldDt2boutbypassMask) != 0
}

func (r *RegisterDt2cfgType) SetDt2boutbypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDt2cfgFieldDt2boutbypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDt2cfgFieldDt2boutbypassMask)
	}
}

const (
	RegisterDt2cfgFieldDt2clkselShift = 17
	RegisterDt2cfgFieldDt2clkselMask  = 0x20000
)

func (r *RegisterDt2cfgType) GetDt2clksel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDt2cfgFieldDt2clkselMask) != 0
}

func (r *RegisterDt2cfgType) SetDt2clksel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDt2cfgFieldDt2clkselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDt2cfgFieldDt2clkselMask)
	}
}

type RegisterDt2fedcfgType uint32

func (r *RegisterDt2fedcfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDt2fedcfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDt2fedcfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDt2fedcfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDt2fedcfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDt2fedcfgFieldDt2fedShift = 0
	RegisterDt2fedcfgFieldDt2fedMask  = 0xffff
)

func (r *RegisterDt2fedcfgType) GetDt2fed() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDt2fedcfgFieldDt2fedMask) >> RegisterDt2fedcfgFieldDt2fedShift)
}

func (r *RegisterDt2fedcfgType) SetDt2fed(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDt2fedcfgFieldDt2fedMask)|(uint32(value)<<RegisterDt2fedcfgFieldDt2fedShift))
}

type RegisterDt2redcfgType uint32

func (r *RegisterDt2redcfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDt2redcfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDt2redcfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDt2redcfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDt2redcfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDt2redcfgFieldDt2redShift = 0
	RegisterDt2redcfgFieldDt2redMask  = 0xffff
)

func (r *RegisterDt2redcfgType) GetDt2red() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDt2redcfgFieldDt2redMask) >> RegisterDt2redcfgFieldDt2redShift)
}

func (r *RegisterDt2redcfgType) SetDt2red(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDt2redcfgFieldDt2redMask)|(uint32(value)<<RegisterDt2redcfgFieldDt2redShift))
}

type RegisterCarrier2cfgType uint32

func (r *RegisterCarrier2cfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCarrier2cfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCarrier2cfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCarrier2cfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCarrier2cfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCarrier2cfgFieldCarrier2enShift = 0
	RegisterCarrier2cfgFieldCarrier2enMask  = 0x1
)

func (r *RegisterCarrier2cfgType) GetCarrier2en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCarrier2cfgFieldCarrier2enMask) != 0
}

func (r *RegisterCarrier2cfgType) SetCarrier2en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCarrier2cfgFieldCarrier2enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCarrier2cfgFieldCarrier2enMask)
	}
}

const (
	RegisterCarrier2cfgFieldCarrier2prescaleShift = 1
	RegisterCarrier2cfgFieldCarrier2prescaleMask  = 0x1e
)

func (r *RegisterCarrier2cfgType) GetCarrier2prescale() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCarrier2cfgFieldCarrier2prescaleMask) >> RegisterCarrier2cfgFieldCarrier2prescaleShift)
}

func (r *RegisterCarrier2cfgType) SetCarrier2prescale(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCarrier2cfgFieldCarrier2prescaleMask)|(uint32(value)<<RegisterCarrier2cfgFieldCarrier2prescaleShift))
}

const (
	RegisterCarrier2cfgFieldCarrier2dutyShift = 5
	RegisterCarrier2cfgFieldCarrier2dutyMask  = 0xe0
)

func (r *RegisterCarrier2cfgType) GetCarrier2duty() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCarrier2cfgFieldCarrier2dutyMask) >> RegisterCarrier2cfgFieldCarrier2dutyShift)
}

func (r *RegisterCarrier2cfgType) SetCarrier2duty(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCarrier2cfgFieldCarrier2dutyMask)|(uint32(value)<<RegisterCarrier2cfgFieldCarrier2dutyShift))
}

const (
	RegisterCarrier2cfgFieldCarrier2oshtwthShift = 8
	RegisterCarrier2cfgFieldCarrier2oshtwthMask  = 0xf00
)

func (r *RegisterCarrier2cfgType) GetCarrier2oshtwth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCarrier2cfgFieldCarrier2oshtwthMask) >> RegisterCarrier2cfgFieldCarrier2oshtwthShift)
}

func (r *RegisterCarrier2cfgType) SetCarrier2oshtwth(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCarrier2cfgFieldCarrier2oshtwthMask)|(uint32(value)<<RegisterCarrier2cfgFieldCarrier2oshtwthShift))
}

const (
	RegisterCarrier2cfgFieldCarrier2outinvertShift = 12
	RegisterCarrier2cfgFieldCarrier2outinvertMask  = 0x1000
)

func (r *RegisterCarrier2cfgType) GetCarrier2outinvert() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCarrier2cfgFieldCarrier2outinvertMask) != 0
}

func (r *RegisterCarrier2cfgType) SetCarrier2outinvert(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCarrier2cfgFieldCarrier2outinvertMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCarrier2cfgFieldCarrier2outinvertMask)
	}
}

const (
	RegisterCarrier2cfgFieldCarrier2ininvertShift = 13
	RegisterCarrier2cfgFieldCarrier2ininvertMask  = 0x2000
)

func (r *RegisterCarrier2cfgType) GetCarrier2ininvert() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCarrier2cfgFieldCarrier2ininvertMask) != 0
}

func (r *RegisterCarrier2cfgType) SetCarrier2ininvert(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCarrier2cfgFieldCarrier2ininvertMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCarrier2cfgFieldCarrier2ininvertMask)
	}
}

type RegisterFh2cfg0Type uint32

func (r *RegisterFh2cfg0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFh2cfg0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFh2cfg0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFh2cfg0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFh2cfg0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFh2cfg0FieldFh2swcbcShift = 0
	RegisterFh2cfg0FieldFh2swcbcMask  = 0x1
)

func (r *RegisterFh2cfg0Type) GetFh2swcbc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFh2cfg0FieldFh2swcbcMask) != 0
}

func (r *RegisterFh2cfg0Type) SetFh2swcbc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFh2cfg0FieldFh2swcbcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFh2cfg0FieldFh2swcbcMask)
	}
}

const (
	RegisterFh2cfg0FieldFh2f2cbcShift = 1
	RegisterFh2cfg0FieldFh2f2cbcMask  = 0x2
)

func (r *RegisterFh2cfg0Type) GetFh2f2cbc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFh2cfg0FieldFh2f2cbcMask) != 0
}

func (r *RegisterFh2cfg0Type) SetFh2f2cbc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFh2cfg0FieldFh2f2cbcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFh2cfg0FieldFh2f2cbcMask)
	}
}

const (
	RegisterFh2cfg0FieldFh2f1cbcShift = 2
	RegisterFh2cfg0FieldFh2f1cbcMask  = 0x4
)

func (r *RegisterFh2cfg0Type) GetFh2f1cbc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFh2cfg0FieldFh2f1cbcMask) != 0
}

func (r *RegisterFh2cfg0Type) SetFh2f1cbc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFh2cfg0FieldFh2f1cbcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFh2cfg0FieldFh2f1cbcMask)
	}
}

const (
	RegisterFh2cfg0FieldFh2f0cbcShift = 3
	RegisterFh2cfg0FieldFh2f0cbcMask  = 0x8
)

func (r *RegisterFh2cfg0Type) GetFh2f0cbc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFh2cfg0FieldFh2f0cbcMask) != 0
}

func (r *RegisterFh2cfg0Type) SetFh2f0cbc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFh2cfg0FieldFh2f0cbcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFh2cfg0FieldFh2f0cbcMask)
	}
}

const (
	RegisterFh2cfg0FieldFh2swostShift = 4
	RegisterFh2cfg0FieldFh2swostMask  = 0x10
)

func (r *RegisterFh2cfg0Type) GetFh2swost() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFh2cfg0FieldFh2swostMask) != 0
}

func (r *RegisterFh2cfg0Type) SetFh2swost(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFh2cfg0FieldFh2swostMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFh2cfg0FieldFh2swostMask)
	}
}

const (
	RegisterFh2cfg0FieldFh2f2ostShift = 5
	RegisterFh2cfg0FieldFh2f2ostMask  = 0x20
)

func (r *RegisterFh2cfg0Type) GetFh2f2ost() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFh2cfg0FieldFh2f2ostMask) != 0
}

func (r *RegisterFh2cfg0Type) SetFh2f2ost(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFh2cfg0FieldFh2f2ostMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFh2cfg0FieldFh2f2ostMask)
	}
}

const (
	RegisterFh2cfg0FieldFh2f1ostShift = 6
	RegisterFh2cfg0FieldFh2f1ostMask  = 0x40
)

func (r *RegisterFh2cfg0Type) GetFh2f1ost() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFh2cfg0FieldFh2f1ostMask) != 0
}

func (r *RegisterFh2cfg0Type) SetFh2f1ost(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFh2cfg0FieldFh2f1ostMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFh2cfg0FieldFh2f1ostMask)
	}
}

const (
	RegisterFh2cfg0FieldFh2f0ostShift = 7
	RegisterFh2cfg0FieldFh2f0ostMask  = 0x80
)

func (r *RegisterFh2cfg0Type) GetFh2f0ost() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFh2cfg0FieldFh2f0ostMask) != 0
}

func (r *RegisterFh2cfg0Type) SetFh2f0ost(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFh2cfg0FieldFh2f0ostMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFh2cfg0FieldFh2f0ostMask)
	}
}

const (
	RegisterFh2cfg0FieldFh2acbcdShift = 8
	RegisterFh2cfg0FieldFh2acbcdMask  = 0x300
)

func (r *RegisterFh2cfg0Type) GetFh2acbcd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFh2cfg0FieldFh2acbcdMask) >> RegisterFh2cfg0FieldFh2acbcdShift)
}

func (r *RegisterFh2cfg0Type) SetFh2acbcd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFh2cfg0FieldFh2acbcdMask)|(uint32(value)<<RegisterFh2cfg0FieldFh2acbcdShift))
}

const (
	RegisterFh2cfg0FieldFh2acbcuShift = 10
	RegisterFh2cfg0FieldFh2acbcuMask  = 0xc00
)

func (r *RegisterFh2cfg0Type) GetFh2acbcu() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFh2cfg0FieldFh2acbcuMask) >> RegisterFh2cfg0FieldFh2acbcuShift)
}

func (r *RegisterFh2cfg0Type) SetFh2acbcu(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFh2cfg0FieldFh2acbcuMask)|(uint32(value)<<RegisterFh2cfg0FieldFh2acbcuShift))
}

const (
	RegisterFh2cfg0FieldFh2aostdShift = 12
	RegisterFh2cfg0FieldFh2aostdMask  = 0x3000
)

func (r *RegisterFh2cfg0Type) GetFh2aostd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFh2cfg0FieldFh2aostdMask) >> RegisterFh2cfg0FieldFh2aostdShift)
}

func (r *RegisterFh2cfg0Type) SetFh2aostd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFh2cfg0FieldFh2aostdMask)|(uint32(value)<<RegisterFh2cfg0FieldFh2aostdShift))
}

const (
	RegisterFh2cfg0FieldFh2aostuShift = 14
	RegisterFh2cfg0FieldFh2aostuMask  = 0xc000
)

func (r *RegisterFh2cfg0Type) GetFh2aostu() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFh2cfg0FieldFh2aostuMask) >> RegisterFh2cfg0FieldFh2aostuShift)
}

func (r *RegisterFh2cfg0Type) SetFh2aostu(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFh2cfg0FieldFh2aostuMask)|(uint32(value)<<RegisterFh2cfg0FieldFh2aostuShift))
}

const (
	RegisterFh2cfg0FieldFh2bcbcdShift = 16
	RegisterFh2cfg0FieldFh2bcbcdMask  = 0x30000
)

func (r *RegisterFh2cfg0Type) GetFh2bcbcd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFh2cfg0FieldFh2bcbcdMask) >> RegisterFh2cfg0FieldFh2bcbcdShift)
}

func (r *RegisterFh2cfg0Type) SetFh2bcbcd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFh2cfg0FieldFh2bcbcdMask)|(uint32(value)<<RegisterFh2cfg0FieldFh2bcbcdShift))
}

const (
	RegisterFh2cfg0FieldFh2bcbcuShift = 18
	RegisterFh2cfg0FieldFh2bcbcuMask  = 0xc0000
)

func (r *RegisterFh2cfg0Type) GetFh2bcbcu() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFh2cfg0FieldFh2bcbcuMask) >> RegisterFh2cfg0FieldFh2bcbcuShift)
}

func (r *RegisterFh2cfg0Type) SetFh2bcbcu(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFh2cfg0FieldFh2bcbcuMask)|(uint32(value)<<RegisterFh2cfg0FieldFh2bcbcuShift))
}

const (
	RegisterFh2cfg0FieldFh2bostdShift = 20
	RegisterFh2cfg0FieldFh2bostdMask  = 0x300000
)

func (r *RegisterFh2cfg0Type) GetFh2bostd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFh2cfg0FieldFh2bostdMask) >> RegisterFh2cfg0FieldFh2bostdShift)
}

func (r *RegisterFh2cfg0Type) SetFh2bostd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFh2cfg0FieldFh2bostdMask)|(uint32(value)<<RegisterFh2cfg0FieldFh2bostdShift))
}

const (
	RegisterFh2cfg0FieldFh2bostuShift = 22
	RegisterFh2cfg0FieldFh2bostuMask  = 0xc00000
)

func (r *RegisterFh2cfg0Type) GetFh2bostu() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFh2cfg0FieldFh2bostuMask) >> RegisterFh2cfg0FieldFh2bostuShift)
}

func (r *RegisterFh2cfg0Type) SetFh2bostu(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFh2cfg0FieldFh2bostuMask)|(uint32(value)<<RegisterFh2cfg0FieldFh2bostuShift))
}

type RegisterFh2cfg1Type uint32

func (r *RegisterFh2cfg1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFh2cfg1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFh2cfg1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFh2cfg1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFh2cfg1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFh2cfg1FieldFh2clrostShift = 0
	RegisterFh2cfg1FieldFh2clrostMask  = 0x1
)

func (r *RegisterFh2cfg1Type) GetFh2clrost() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFh2cfg1FieldFh2clrostMask) != 0
}

func (r *RegisterFh2cfg1Type) SetFh2clrost(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFh2cfg1FieldFh2clrostMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFh2cfg1FieldFh2clrostMask)
	}
}

const (
	RegisterFh2cfg1FieldFh2cbcpulseShift = 1
	RegisterFh2cfg1FieldFh2cbcpulseMask  = 0x6
)

func (r *RegisterFh2cfg1Type) GetFh2cbcpulse() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFh2cfg1FieldFh2cbcpulseMask) >> RegisterFh2cfg1FieldFh2cbcpulseShift)
}

func (r *RegisterFh2cfg1Type) SetFh2cbcpulse(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFh2cfg1FieldFh2cbcpulseMask)|(uint32(value)<<RegisterFh2cfg1FieldFh2cbcpulseShift))
}

const (
	RegisterFh2cfg1FieldFh2forcecbcShift = 3
	RegisterFh2cfg1FieldFh2forcecbcMask  = 0x8
)

func (r *RegisterFh2cfg1Type) GetFh2forcecbc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFh2cfg1FieldFh2forcecbcMask) != 0
}

func (r *RegisterFh2cfg1Type) SetFh2forcecbc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFh2cfg1FieldFh2forcecbcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFh2cfg1FieldFh2forcecbcMask)
	}
}

const (
	RegisterFh2cfg1FieldFh2forceostShift = 4
	RegisterFh2cfg1FieldFh2forceostMask  = 0x10
)

func (r *RegisterFh2cfg1Type) GetFh2forceost() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFh2cfg1FieldFh2forceostMask) != 0
}

func (r *RegisterFh2cfg1Type) SetFh2forceost(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFh2cfg1FieldFh2forceostMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFh2cfg1FieldFh2forceostMask)
	}
}

type RegisterFh2statusType uint32

func (r *RegisterFh2statusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFh2statusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFh2statusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFh2statusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFh2statusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFh2statusFieldFh2cbconShift = 0
	RegisterFh2statusFieldFh2cbconMask  = 0x1
)

func (r *RegisterFh2statusType) GetFh2cbcon() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFh2statusFieldFh2cbconMask) != 0
}

const (
	RegisterFh2statusFieldFh2ostonShift = 1
	RegisterFh2statusFieldFh2ostonMask  = 0x2
)

func (r *RegisterFh2statusType) GetFh2oston() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFh2statusFieldFh2ostonMask) != 0
}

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

func (r *RegisterFaultdetectType) GetF0en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFaultdetectFieldF0enMask) != 0
}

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

func (r *RegisterFaultdetectType) GetF1en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFaultdetectFieldF1enMask) != 0
}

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

func (r *RegisterFaultdetectType) GetF2en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFaultdetectFieldF2enMask) != 0
}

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

func (r *RegisterFaultdetectType) GetF0pole() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFaultdetectFieldF0poleMask) != 0
}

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

func (r *RegisterFaultdetectType) GetF1pole() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFaultdetectFieldF1poleMask) != 0
}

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

func (r *RegisterFaultdetectType) GetF2pole() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFaultdetectFieldF2poleMask) != 0
}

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

func (r *RegisterFaultdetectType) GetEventf0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFaultdetectFieldEventf0Mask) != 0
}

const (
	RegisterFaultdetectFieldEventf1Shift = 7
	RegisterFaultdetectFieldEventf1Mask  = 0x80
)

func (r *RegisterFaultdetectType) GetEventf1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFaultdetectFieldEventf1Mask) != 0
}

const (
	RegisterFaultdetectFieldEventf2Shift = 8
	RegisterFaultdetectFieldEventf2Mask  = 0x100
)

func (r *RegisterFaultdetectType) GetEventf2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFaultdetectFieldEventf2Mask) != 0
}

type RegisterCaptimercfgType uint32

func (r *RegisterCaptimercfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCaptimercfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCaptimercfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCaptimercfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCaptimercfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCaptimercfgFieldCaptimerenShift = 0
	RegisterCaptimercfgFieldCaptimerenMask  = 0x1
)

func (r *RegisterCaptimercfgType) GetCaptimeren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCaptimercfgFieldCaptimerenMask) != 0
}

func (r *RegisterCaptimercfgType) SetCaptimeren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCaptimercfgFieldCaptimerenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCaptimercfgFieldCaptimerenMask)
	}
}

const (
	RegisterCaptimercfgFieldCapsyncienShift = 1
	RegisterCaptimercfgFieldCapsyncienMask  = 0x2
)

func (r *RegisterCaptimercfgType) GetCapsyncien() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCaptimercfgFieldCapsyncienMask) != 0
}

func (r *RegisterCaptimercfgType) SetCapsyncien(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCaptimercfgFieldCapsyncienMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCaptimercfgFieldCapsyncienMask)
	}
}

const (
	RegisterCaptimercfgFieldCapsynciselShift = 2
	RegisterCaptimercfgFieldCapsynciselMask  = 0x1c
)

func (r *RegisterCaptimercfgType) GetCapsyncisel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCaptimercfgFieldCapsynciselMask) >> RegisterCaptimercfgFieldCapsynciselShift)
}

func (r *RegisterCaptimercfgType) SetCapsyncisel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCaptimercfgFieldCapsynciselMask)|(uint32(value)<<RegisterCaptimercfgFieldCapsynciselShift))
}

const (
	RegisterCaptimercfgFieldCapsyncswShift = 5
	RegisterCaptimercfgFieldCapsyncswMask  = 0x20
)

func (r *RegisterCaptimercfgType) SetCapsyncsw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCaptimercfgFieldCapsyncswMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCaptimercfgFieldCapsyncswMask)
	}
}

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
	RegisterCaptimerphaseFieldCaptimerphaseShift = 0
	RegisterCaptimerphaseFieldCaptimerphaseMask  = 0xffffffff
)

func (r *RegisterCaptimerphaseType) GetCaptimerphase() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCaptimerphaseFieldCaptimerphaseMask) >> RegisterCaptimerphaseFieldCaptimerphaseShift)
}

func (r *RegisterCaptimerphaseType) SetCaptimerphase(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCaptimerphaseFieldCaptimerphaseMask)|(uint32(value)<<RegisterCaptimerphaseFieldCaptimerphaseShift))
}

type RegisterCapch0cfgType uint32

func (r *RegisterCapch0cfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCapch0cfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCapch0cfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCapch0cfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCapch0cfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCapch0cfgFieldCap0enShift = 0
	RegisterCapch0cfgFieldCap0enMask  = 0x1
)

func (r *RegisterCapch0cfgType) GetCap0en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCapch0cfgFieldCap0enMask) != 0
}

func (r *RegisterCapch0cfgType) SetCap0en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCapch0cfgFieldCap0enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCapch0cfgFieldCap0enMask)
	}
}

const (
	RegisterCapch0cfgFieldCap0modeShift = 1
	RegisterCapch0cfgFieldCap0modeMask  = 0x6
)

func (r *RegisterCapch0cfgType) GetCap0mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCapch0cfgFieldCap0modeMask) >> RegisterCapch0cfgFieldCap0modeShift)
}

func (r *RegisterCapch0cfgType) SetCap0mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCapch0cfgFieldCap0modeMask)|(uint32(value)<<RegisterCapch0cfgFieldCap0modeShift))
}

const (
	RegisterCapch0cfgFieldCap0prescaleShift = 3
	RegisterCapch0cfgFieldCap0prescaleMask  = 0x7f8
)

func (r *RegisterCapch0cfgType) GetCap0prescale() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCapch0cfgFieldCap0prescaleMask) >> RegisterCapch0cfgFieldCap0prescaleShift)
}

func (r *RegisterCapch0cfgType) SetCap0prescale(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCapch0cfgFieldCap0prescaleMask)|(uint32(value)<<RegisterCapch0cfgFieldCap0prescaleShift))
}

const (
	RegisterCapch0cfgFieldCap0ininvertShift = 11
	RegisterCapch0cfgFieldCap0ininvertMask  = 0x800
)

func (r *RegisterCapch0cfgType) GetCap0ininvert() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCapch0cfgFieldCap0ininvertMask) != 0
}

func (r *RegisterCapch0cfgType) SetCap0ininvert(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCapch0cfgFieldCap0ininvertMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCapch0cfgFieldCap0ininvertMask)
	}
}

const (
	RegisterCapch0cfgFieldCap0swShift = 12
	RegisterCapch0cfgFieldCap0swMask  = 0x1000
)

func (r *RegisterCapch0cfgType) SetCap0sw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCapch0cfgFieldCap0swMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCapch0cfgFieldCap0swMask)
	}
}

type RegisterCapch1cfgType uint32

func (r *RegisterCapch1cfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCapch1cfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCapch1cfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCapch1cfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCapch1cfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCapch1cfgFieldCap1enShift = 0
	RegisterCapch1cfgFieldCap1enMask  = 0x1
)

func (r *RegisterCapch1cfgType) GetCap1en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCapch1cfgFieldCap1enMask) != 0
}

func (r *RegisterCapch1cfgType) SetCap1en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCapch1cfgFieldCap1enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCapch1cfgFieldCap1enMask)
	}
}

const (
	RegisterCapch1cfgFieldCap1modeShift = 1
	RegisterCapch1cfgFieldCap1modeMask  = 0x6
)

func (r *RegisterCapch1cfgType) GetCap1mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCapch1cfgFieldCap1modeMask) >> RegisterCapch1cfgFieldCap1modeShift)
}

func (r *RegisterCapch1cfgType) SetCap1mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCapch1cfgFieldCap1modeMask)|(uint32(value)<<RegisterCapch1cfgFieldCap1modeShift))
}

const (
	RegisterCapch1cfgFieldCap1prescaleShift = 3
	RegisterCapch1cfgFieldCap1prescaleMask  = 0x7f8
)

func (r *RegisterCapch1cfgType) GetCap1prescale() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCapch1cfgFieldCap1prescaleMask) >> RegisterCapch1cfgFieldCap1prescaleShift)
}

func (r *RegisterCapch1cfgType) SetCap1prescale(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCapch1cfgFieldCap1prescaleMask)|(uint32(value)<<RegisterCapch1cfgFieldCap1prescaleShift))
}

const (
	RegisterCapch1cfgFieldCap1ininvertShift = 11
	RegisterCapch1cfgFieldCap1ininvertMask  = 0x800
)

func (r *RegisterCapch1cfgType) GetCap1ininvert() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCapch1cfgFieldCap1ininvertMask) != 0
}

func (r *RegisterCapch1cfgType) SetCap1ininvert(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCapch1cfgFieldCap1ininvertMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCapch1cfgFieldCap1ininvertMask)
	}
}

const (
	RegisterCapch1cfgFieldCap1swShift = 12
	RegisterCapch1cfgFieldCap1swMask  = 0x1000
)

func (r *RegisterCapch1cfgType) SetCap1sw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCapch1cfgFieldCap1swMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCapch1cfgFieldCap1swMask)
	}
}

type RegisterCapch2cfgType uint32

func (r *RegisterCapch2cfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCapch2cfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCapch2cfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCapch2cfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCapch2cfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCapch2cfgFieldCap2enShift = 0
	RegisterCapch2cfgFieldCap2enMask  = 0x1
)

func (r *RegisterCapch2cfgType) GetCap2en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCapch2cfgFieldCap2enMask) != 0
}

func (r *RegisterCapch2cfgType) SetCap2en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCapch2cfgFieldCap2enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCapch2cfgFieldCap2enMask)
	}
}

const (
	RegisterCapch2cfgFieldCap2modeShift = 1
	RegisterCapch2cfgFieldCap2modeMask  = 0x6
)

func (r *RegisterCapch2cfgType) GetCap2mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCapch2cfgFieldCap2modeMask) >> RegisterCapch2cfgFieldCap2modeShift)
}

func (r *RegisterCapch2cfgType) SetCap2mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCapch2cfgFieldCap2modeMask)|(uint32(value)<<RegisterCapch2cfgFieldCap2modeShift))
}

const (
	RegisterCapch2cfgFieldCap2prescaleShift = 3
	RegisterCapch2cfgFieldCap2prescaleMask  = 0x7f8
)

func (r *RegisterCapch2cfgType) GetCap2prescale() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCapch2cfgFieldCap2prescaleMask) >> RegisterCapch2cfgFieldCap2prescaleShift)
}

func (r *RegisterCapch2cfgType) SetCap2prescale(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCapch2cfgFieldCap2prescaleMask)|(uint32(value)<<RegisterCapch2cfgFieldCap2prescaleShift))
}

const (
	RegisterCapch2cfgFieldCap2ininvertShift = 11
	RegisterCapch2cfgFieldCap2ininvertMask  = 0x800
)

func (r *RegisterCapch2cfgType) GetCap2ininvert() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCapch2cfgFieldCap2ininvertMask) != 0
}

func (r *RegisterCapch2cfgType) SetCap2ininvert(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCapch2cfgFieldCap2ininvertMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCapch2cfgFieldCap2ininvertMask)
	}
}

const (
	RegisterCapch2cfgFieldCap2swShift = 12
	RegisterCapch2cfgFieldCap2swMask  = 0x1000
)

func (r *RegisterCapch2cfgType) SetCap2sw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCapch2cfgFieldCap2swMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCapch2cfgFieldCap2swMask)
	}
}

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

func (r *RegisterCapch0Type) GetCap0value() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCapch0FieldCap0valueMask) >> RegisterCapch0FieldCap0valueShift)
}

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

func (r *RegisterCapch1Type) GetCap1value() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCapch1FieldCap1valueMask) >> RegisterCapch1FieldCap1valueShift)
}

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

func (r *RegisterCapch2Type) GetCap2value() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCapch2FieldCap2valueMask) >> RegisterCapch2FieldCap2valueShift)
}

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

func (r *RegisterCapstatusType) GetCap0edge() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCapstatusFieldCap0edgeMask) != 0
}

const (
	RegisterCapstatusFieldCap1edgeShift = 1
	RegisterCapstatusFieldCap1edgeMask  = 0x2
)

func (r *RegisterCapstatusType) GetCap1edge() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCapstatusFieldCap1edgeMask) != 0
}

const (
	RegisterCapstatusFieldCap2edgeShift = 2
	RegisterCapstatusFieldCap2edgeMask  = 0x4
)

func (r *RegisterCapstatusType) GetCap2edge() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCapstatusFieldCap2edgeMask) != 0
}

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

func (r *RegisterUpdatecfgType) GetGlobalupen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUpdatecfgFieldGlobalupenMask) != 0
}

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

func (r *RegisterUpdatecfgType) GetGlobalforceup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUpdatecfgFieldGlobalforceupMask) != 0
}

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

func (r *RegisterUpdatecfgType) GetOp0upen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUpdatecfgFieldOp0upenMask) != 0
}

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

func (r *RegisterUpdatecfgType) GetOp0forceup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUpdatecfgFieldOp0forceupMask) != 0
}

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

func (r *RegisterUpdatecfgType) GetOp1upen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUpdatecfgFieldOp1upenMask) != 0
}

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

func (r *RegisterUpdatecfgType) GetOp1forceup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUpdatecfgFieldOp1forceupMask) != 0
}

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

func (r *RegisterUpdatecfgType) GetOp2upen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUpdatecfgFieldOp2upenMask) != 0
}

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

func (r *RegisterUpdatecfgType) GetOp2forceup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUpdatecfgFieldOp2forceupMask) != 0
}

func (r *RegisterUpdatecfgType) SetOp2forceup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUpdatecfgFieldOp2forceupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUpdatecfgFieldOp2forceupMask)
	}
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
	RegisterIntenaFieldTimer0stopintenaShift = 0
	RegisterIntenaFieldTimer0stopintenaMask  = 0x1
)

func (r *RegisterIntenaType) GetTimer0stopintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTimer0stopintenaMask) != 0
}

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

func (r *RegisterIntenaType) GetTimer1stopintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTimer1stopintenaMask) != 0
}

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

func (r *RegisterIntenaType) GetTimer2stopintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTimer2stopintenaMask) != 0
}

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

func (r *RegisterIntenaType) GetTimer0tezintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTimer0tezintenaMask) != 0
}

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

func (r *RegisterIntenaType) GetTimer1tezintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTimer1tezintenaMask) != 0
}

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

func (r *RegisterIntenaType) GetTimer2tezintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTimer2tezintenaMask) != 0
}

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

func (r *RegisterIntenaType) GetTimer0tepintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTimer0tepintenaMask) != 0
}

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

func (r *RegisterIntenaType) GetTimer1tepintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTimer1tepintenaMask) != 0
}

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

func (r *RegisterIntenaType) GetTimer2tepintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTimer2tepintenaMask) != 0
}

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

func (r *RegisterIntenaType) GetFault0intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldFault0intenaMask) != 0
}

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

func (r *RegisterIntenaType) GetFault1intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldFault1intenaMask) != 0
}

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

func (r *RegisterIntenaType) GetFault2intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldFault2intenaMask) != 0
}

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

func (r *RegisterIntenaType) GetFault0clrintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldFault0clrintenaMask) != 0
}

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

func (r *RegisterIntenaType) GetFault1clrintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldFault1clrintenaMask) != 0
}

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

func (r *RegisterIntenaType) GetFault2clrintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldFault2clrintenaMask) != 0
}

func (r *RegisterIntenaType) SetFault2clrintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldFault2clrintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldFault2clrintenaMask)
	}
}

const (
	RegisterIntenaFieldOp0teaintenaShift = 15
	RegisterIntenaFieldOp0teaintenaMask  = 0x8000
)

func (r *RegisterIntenaType) GetOp0teaintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldOp0teaintenaMask) != 0
}

func (r *RegisterIntenaType) SetOp0teaintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldOp0teaintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldOp0teaintenaMask)
	}
}

const (
	RegisterIntenaFieldOp1teaintenaShift = 16
	RegisterIntenaFieldOp1teaintenaMask  = 0x10000
)

func (r *RegisterIntenaType) GetOp1teaintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldOp1teaintenaMask) != 0
}

func (r *RegisterIntenaType) SetOp1teaintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldOp1teaintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldOp1teaintenaMask)
	}
}

const (
	RegisterIntenaFieldOp2teaintenaShift = 17
	RegisterIntenaFieldOp2teaintenaMask  = 0x20000
)

func (r *RegisterIntenaType) GetOp2teaintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldOp2teaintenaMask) != 0
}

func (r *RegisterIntenaType) SetOp2teaintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldOp2teaintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldOp2teaintenaMask)
	}
}

const (
	RegisterIntenaFieldOp0tebintenaShift = 18
	RegisterIntenaFieldOp0tebintenaMask  = 0x40000
)

func (r *RegisterIntenaType) GetOp0tebintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldOp0tebintenaMask) != 0
}

func (r *RegisterIntenaType) SetOp0tebintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldOp0tebintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldOp0tebintenaMask)
	}
}

const (
	RegisterIntenaFieldOp1tebintenaShift = 19
	RegisterIntenaFieldOp1tebintenaMask  = 0x80000
)

func (r *RegisterIntenaType) GetOp1tebintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldOp1tebintenaMask) != 0
}

func (r *RegisterIntenaType) SetOp1tebintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldOp1tebintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldOp1tebintenaMask)
	}
}

const (
	RegisterIntenaFieldOp2tebintenaShift = 20
	RegisterIntenaFieldOp2tebintenaMask  = 0x100000
)

func (r *RegisterIntenaType) GetOp2tebintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldOp2tebintenaMask) != 0
}

func (r *RegisterIntenaType) SetOp2tebintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldOp2tebintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldOp2tebintenaMask)
	}
}

const (
	RegisterIntenaFieldFh0cbcintenaShift = 21
	RegisterIntenaFieldFh0cbcintenaMask  = 0x200000
)

func (r *RegisterIntenaType) GetFh0cbcintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldFh0cbcintenaMask) != 0
}

func (r *RegisterIntenaType) SetFh0cbcintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldFh0cbcintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldFh0cbcintenaMask)
	}
}

const (
	RegisterIntenaFieldFh1cbcintenaShift = 22
	RegisterIntenaFieldFh1cbcintenaMask  = 0x400000
)

func (r *RegisterIntenaType) GetFh1cbcintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldFh1cbcintenaMask) != 0
}

func (r *RegisterIntenaType) SetFh1cbcintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldFh1cbcintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldFh1cbcintenaMask)
	}
}

const (
	RegisterIntenaFieldFh2cbcintenaShift = 23
	RegisterIntenaFieldFh2cbcintenaMask  = 0x800000
)

func (r *RegisterIntenaType) GetFh2cbcintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldFh2cbcintenaMask) != 0
}

func (r *RegisterIntenaType) SetFh2cbcintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldFh2cbcintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldFh2cbcintenaMask)
	}
}

const (
	RegisterIntenaFieldFh0ostintenaShift = 24
	RegisterIntenaFieldFh0ostintenaMask  = 0x1000000
)

func (r *RegisterIntenaType) GetFh0ostintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldFh0ostintenaMask) != 0
}

func (r *RegisterIntenaType) SetFh0ostintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldFh0ostintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldFh0ostintenaMask)
	}
}

const (
	RegisterIntenaFieldFh1ostintenaShift = 25
	RegisterIntenaFieldFh1ostintenaMask  = 0x2000000
)

func (r *RegisterIntenaType) GetFh1ostintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldFh1ostintenaMask) != 0
}

func (r *RegisterIntenaType) SetFh1ostintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldFh1ostintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldFh1ostintenaMask)
	}
}

const (
	RegisterIntenaFieldFh2ostintenaShift = 26
	RegisterIntenaFieldFh2ostintenaMask  = 0x4000000
)

func (r *RegisterIntenaType) GetFh2ostintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldFh2ostintenaMask) != 0
}

func (r *RegisterIntenaType) SetFh2ostintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldFh2ostintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldFh2ostintenaMask)
	}
}

const (
	RegisterIntenaFieldCap0intenaShift = 27
	RegisterIntenaFieldCap0intenaMask  = 0x8000000
)

func (r *RegisterIntenaType) GetCap0intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldCap0intenaMask) != 0
}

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

func (r *RegisterIntenaType) GetCap1intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldCap1intenaMask) != 0
}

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

func (r *RegisterIntenaType) GetCap2intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldCap2intenaMask) != 0
}

func (r *RegisterIntenaType) SetCap2intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldCap2intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldCap2intenaMask)
	}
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
	RegisterIntrawFieldTimer0stopintrawShift = 0
	RegisterIntrawFieldTimer0stopintrawMask  = 0x1
)

func (r *RegisterIntrawType) GetTimer0stopintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTimer0stopintrawMask) != 0
}

const (
	RegisterIntrawFieldTimer1stopintrawShift = 1
	RegisterIntrawFieldTimer1stopintrawMask  = 0x2
)

func (r *RegisterIntrawType) GetTimer1stopintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTimer1stopintrawMask) != 0
}

const (
	RegisterIntrawFieldTimer2stopintrawShift = 2
	RegisterIntrawFieldTimer2stopintrawMask  = 0x4
)

func (r *RegisterIntrawType) GetTimer2stopintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTimer2stopintrawMask) != 0
}

const (
	RegisterIntrawFieldTimer0tezintrawShift = 3
	RegisterIntrawFieldTimer0tezintrawMask  = 0x8
)

func (r *RegisterIntrawType) GetTimer0tezintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTimer0tezintrawMask) != 0
}

const (
	RegisterIntrawFieldTimer1tezintrawShift = 4
	RegisterIntrawFieldTimer1tezintrawMask  = 0x10
)

func (r *RegisterIntrawType) GetTimer1tezintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTimer1tezintrawMask) != 0
}

const (
	RegisterIntrawFieldTimer2tezintrawShift = 5
	RegisterIntrawFieldTimer2tezintrawMask  = 0x20
)

func (r *RegisterIntrawType) GetTimer2tezintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTimer2tezintrawMask) != 0
}

const (
	RegisterIntrawFieldTimer0tepintrawShift = 6
	RegisterIntrawFieldTimer0tepintrawMask  = 0x40
)

func (r *RegisterIntrawType) GetTimer0tepintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTimer0tepintrawMask) != 0
}

const (
	RegisterIntrawFieldTimer1tepintrawShift = 7
	RegisterIntrawFieldTimer1tepintrawMask  = 0x80
)

func (r *RegisterIntrawType) GetTimer1tepintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTimer1tepintrawMask) != 0
}

const (
	RegisterIntrawFieldTimer2tepintrawShift = 8
	RegisterIntrawFieldTimer2tepintrawMask  = 0x100
)

func (r *RegisterIntrawType) GetTimer2tepintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTimer2tepintrawMask) != 0
}

const (
	RegisterIntrawFieldFault0intrawShift = 9
	RegisterIntrawFieldFault0intrawMask  = 0x200
)

func (r *RegisterIntrawType) GetFault0intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldFault0intrawMask) != 0
}

const (
	RegisterIntrawFieldFault1intrawShift = 10
	RegisterIntrawFieldFault1intrawMask  = 0x400
)

func (r *RegisterIntrawType) GetFault1intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldFault1intrawMask) != 0
}

const (
	RegisterIntrawFieldFault2intrawShift = 11
	RegisterIntrawFieldFault2intrawMask  = 0x800
)

func (r *RegisterIntrawType) GetFault2intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldFault2intrawMask) != 0
}

const (
	RegisterIntrawFieldFault0clrintrawShift = 12
	RegisterIntrawFieldFault0clrintrawMask  = 0x1000
)

func (r *RegisterIntrawType) GetFault0clrintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldFault0clrintrawMask) != 0
}

const (
	RegisterIntrawFieldFault1clrintrawShift = 13
	RegisterIntrawFieldFault1clrintrawMask  = 0x2000
)

func (r *RegisterIntrawType) GetFault1clrintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldFault1clrintrawMask) != 0
}

const (
	RegisterIntrawFieldFault2clrintrawShift = 14
	RegisterIntrawFieldFault2clrintrawMask  = 0x4000
)

func (r *RegisterIntrawType) GetFault2clrintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldFault2clrintrawMask) != 0
}

const (
	RegisterIntrawFieldOp0teaintrawShift = 15
	RegisterIntrawFieldOp0teaintrawMask  = 0x8000
)

func (r *RegisterIntrawType) GetOp0teaintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldOp0teaintrawMask) != 0
}

const (
	RegisterIntrawFieldOp1teaintrawShift = 16
	RegisterIntrawFieldOp1teaintrawMask  = 0x10000
)

func (r *RegisterIntrawType) GetOp1teaintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldOp1teaintrawMask) != 0
}

const (
	RegisterIntrawFieldOp2teaintrawShift = 17
	RegisterIntrawFieldOp2teaintrawMask  = 0x20000
)

func (r *RegisterIntrawType) GetOp2teaintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldOp2teaintrawMask) != 0
}

const (
	RegisterIntrawFieldOp0tebintrawShift = 18
	RegisterIntrawFieldOp0tebintrawMask  = 0x40000
)

func (r *RegisterIntrawType) GetOp0tebintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldOp0tebintrawMask) != 0
}

const (
	RegisterIntrawFieldOp1tebintrawShift = 19
	RegisterIntrawFieldOp1tebintrawMask  = 0x80000
)

func (r *RegisterIntrawType) GetOp1tebintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldOp1tebintrawMask) != 0
}

const (
	RegisterIntrawFieldOp2tebintrawShift = 20
	RegisterIntrawFieldOp2tebintrawMask  = 0x100000
)

func (r *RegisterIntrawType) GetOp2tebintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldOp2tebintrawMask) != 0
}

const (
	RegisterIntrawFieldFh0cbcintrawShift = 21
	RegisterIntrawFieldFh0cbcintrawMask  = 0x200000
)

func (r *RegisterIntrawType) GetFh0cbcintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldFh0cbcintrawMask) != 0
}

const (
	RegisterIntrawFieldFh1cbcintrawShift = 22
	RegisterIntrawFieldFh1cbcintrawMask  = 0x400000
)

func (r *RegisterIntrawType) GetFh1cbcintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldFh1cbcintrawMask) != 0
}

const (
	RegisterIntrawFieldFh2cbcintrawShift = 23
	RegisterIntrawFieldFh2cbcintrawMask  = 0x800000
)

func (r *RegisterIntrawType) GetFh2cbcintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldFh2cbcintrawMask) != 0
}

const (
	RegisterIntrawFieldFh0ostintrawShift = 24
	RegisterIntrawFieldFh0ostintrawMask  = 0x1000000
)

func (r *RegisterIntrawType) GetFh0ostintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldFh0ostintrawMask) != 0
}

const (
	RegisterIntrawFieldFh1ostintrawShift = 25
	RegisterIntrawFieldFh1ostintrawMask  = 0x2000000
)

func (r *RegisterIntrawType) GetFh1ostintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldFh1ostintrawMask) != 0
}

const (
	RegisterIntrawFieldFh2ostintrawShift = 26
	RegisterIntrawFieldFh2ostintrawMask  = 0x4000000
)

func (r *RegisterIntrawType) GetFh2ostintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldFh2ostintrawMask) != 0
}

const (
	RegisterIntrawFieldCap0intrawShift = 27
	RegisterIntrawFieldCap0intrawMask  = 0x8000000
)

func (r *RegisterIntrawType) GetCap0intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldCap0intrawMask) != 0
}

const (
	RegisterIntrawFieldCap1intrawShift = 28
	RegisterIntrawFieldCap1intrawMask  = 0x10000000
)

func (r *RegisterIntrawType) GetCap1intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldCap1intrawMask) != 0
}

const (
	RegisterIntrawFieldCap2intrawShift = 29
	RegisterIntrawFieldCap2intrawMask  = 0x20000000
)

func (r *RegisterIntrawType) GetCap2intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldCap2intrawMask) != 0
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
	RegisterIntstFieldTimer0stopintstShift = 0
	RegisterIntstFieldTimer0stopintstMask  = 0x1
)

func (r *RegisterIntstType) GetTimer0stopintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTimer0stopintstMask) != 0
}

const (
	RegisterIntstFieldTimer1stopintstShift = 1
	RegisterIntstFieldTimer1stopintstMask  = 0x2
)

func (r *RegisterIntstType) GetTimer1stopintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTimer1stopintstMask) != 0
}

const (
	RegisterIntstFieldTimer2stopintstShift = 2
	RegisterIntstFieldTimer2stopintstMask  = 0x4
)

func (r *RegisterIntstType) GetTimer2stopintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTimer2stopintstMask) != 0
}

const (
	RegisterIntstFieldTimer0tezintstShift = 3
	RegisterIntstFieldTimer0tezintstMask  = 0x8
)

func (r *RegisterIntstType) GetTimer0tezintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTimer0tezintstMask) != 0
}

const (
	RegisterIntstFieldTimer1tezintstShift = 4
	RegisterIntstFieldTimer1tezintstMask  = 0x10
)

func (r *RegisterIntstType) GetTimer1tezintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTimer1tezintstMask) != 0
}

const (
	RegisterIntstFieldTimer2tezintstShift = 5
	RegisterIntstFieldTimer2tezintstMask  = 0x20
)

func (r *RegisterIntstType) GetTimer2tezintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTimer2tezintstMask) != 0
}

const (
	RegisterIntstFieldTimer0tepintstShift = 6
	RegisterIntstFieldTimer0tepintstMask  = 0x40
)

func (r *RegisterIntstType) GetTimer0tepintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTimer0tepintstMask) != 0
}

const (
	RegisterIntstFieldTimer1tepintstShift = 7
	RegisterIntstFieldTimer1tepintstMask  = 0x80
)

func (r *RegisterIntstType) GetTimer1tepintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTimer1tepintstMask) != 0
}

const (
	RegisterIntstFieldTimer2tepintstShift = 8
	RegisterIntstFieldTimer2tepintstMask  = 0x100
)

func (r *RegisterIntstType) GetTimer2tepintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTimer2tepintstMask) != 0
}

const (
	RegisterIntstFieldFault0intstShift = 9
	RegisterIntstFieldFault0intstMask  = 0x200
)

func (r *RegisterIntstType) GetFault0intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldFault0intstMask) != 0
}

const (
	RegisterIntstFieldFault1intstShift = 10
	RegisterIntstFieldFault1intstMask  = 0x400
)

func (r *RegisterIntstType) GetFault1intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldFault1intstMask) != 0
}

const (
	RegisterIntstFieldFault2intstShift = 11
	RegisterIntstFieldFault2intstMask  = 0x800
)

func (r *RegisterIntstType) GetFault2intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldFault2intstMask) != 0
}

const (
	RegisterIntstFieldFault0clrintstShift = 12
	RegisterIntstFieldFault0clrintstMask  = 0x1000
)

func (r *RegisterIntstType) GetFault0clrintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldFault0clrintstMask) != 0
}

const (
	RegisterIntstFieldFault1clrintstShift = 13
	RegisterIntstFieldFault1clrintstMask  = 0x2000
)

func (r *RegisterIntstType) GetFault1clrintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldFault1clrintstMask) != 0
}

const (
	RegisterIntstFieldFault2clrintstShift = 14
	RegisterIntstFieldFault2clrintstMask  = 0x4000
)

func (r *RegisterIntstType) GetFault2clrintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldFault2clrintstMask) != 0
}

const (
	RegisterIntstFieldOp0teaintstShift = 15
	RegisterIntstFieldOp0teaintstMask  = 0x8000
)

func (r *RegisterIntstType) GetOp0teaintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldOp0teaintstMask) != 0
}

const (
	RegisterIntstFieldOp1teaintstShift = 16
	RegisterIntstFieldOp1teaintstMask  = 0x10000
)

func (r *RegisterIntstType) GetOp1teaintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldOp1teaintstMask) != 0
}

const (
	RegisterIntstFieldOp2teaintstShift = 17
	RegisterIntstFieldOp2teaintstMask  = 0x20000
)

func (r *RegisterIntstType) GetOp2teaintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldOp2teaintstMask) != 0
}

const (
	RegisterIntstFieldOp0tebintstShift = 18
	RegisterIntstFieldOp0tebintstMask  = 0x40000
)

func (r *RegisterIntstType) GetOp0tebintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldOp0tebintstMask) != 0
}

const (
	RegisterIntstFieldOp1tebintstShift = 19
	RegisterIntstFieldOp1tebintstMask  = 0x80000
)

func (r *RegisterIntstType) GetOp1tebintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldOp1tebintstMask) != 0
}

const (
	RegisterIntstFieldOp2tebintstShift = 20
	RegisterIntstFieldOp2tebintstMask  = 0x100000
)

func (r *RegisterIntstType) GetOp2tebintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldOp2tebintstMask) != 0
}

const (
	RegisterIntstFieldFh0cbcintstShift = 21
	RegisterIntstFieldFh0cbcintstMask  = 0x200000
)

func (r *RegisterIntstType) GetFh0cbcintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldFh0cbcintstMask) != 0
}

const (
	RegisterIntstFieldFh1cbcintstShift = 22
	RegisterIntstFieldFh1cbcintstMask  = 0x400000
)

func (r *RegisterIntstType) GetFh1cbcintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldFh1cbcintstMask) != 0
}

const (
	RegisterIntstFieldFh2cbcintstShift = 23
	RegisterIntstFieldFh2cbcintstMask  = 0x800000
)

func (r *RegisterIntstType) GetFh2cbcintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldFh2cbcintstMask) != 0
}

const (
	RegisterIntstFieldFh0ostintstShift = 24
	RegisterIntstFieldFh0ostintstMask  = 0x1000000
)

func (r *RegisterIntstType) GetFh0ostintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldFh0ostintstMask) != 0
}

const (
	RegisterIntstFieldFh1ostintstShift = 25
	RegisterIntstFieldFh1ostintstMask  = 0x2000000
)

func (r *RegisterIntstType) GetFh1ostintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldFh1ostintstMask) != 0
}

const (
	RegisterIntstFieldFh2ostintstShift = 26
	RegisterIntstFieldFh2ostintstMask  = 0x4000000
)

func (r *RegisterIntstType) GetFh2ostintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldFh2ostintstMask) != 0
}

const (
	RegisterIntstFieldCap0intstShift = 27
	RegisterIntstFieldCap0intstMask  = 0x8000000
)

func (r *RegisterIntstType) GetCap0intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldCap0intstMask) != 0
}

const (
	RegisterIntstFieldCap1intstShift = 28
	RegisterIntstFieldCap1intstMask  = 0x10000000
)

func (r *RegisterIntstType) GetCap1intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldCap1intstMask) != 0
}

const (
	RegisterIntstFieldCap2intstShift = 29
	RegisterIntstFieldCap2intstMask  = 0x20000000
)

func (r *RegisterIntstType) GetCap2intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldCap2intstMask) != 0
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
	RegisterIntclrFieldTimer0stopintclrShift = 0
	RegisterIntclrFieldTimer0stopintclrMask  = 0x1
)

func (r *RegisterIntclrType) SetTimer0stopintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldTimer0stopintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldTimer0stopintclrMask)
	}
}

const (
	RegisterIntclrFieldTimer1stopintclrShift = 1
	RegisterIntclrFieldTimer1stopintclrMask  = 0x2
)

func (r *RegisterIntclrType) SetTimer1stopintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldTimer1stopintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldTimer1stopintclrMask)
	}
}

const (
	RegisterIntclrFieldTimer2stopintclrShift = 2
	RegisterIntclrFieldTimer2stopintclrMask  = 0x4
)

func (r *RegisterIntclrType) SetTimer2stopintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldTimer2stopintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldTimer2stopintclrMask)
	}
}

const (
	RegisterIntclrFieldTimer0tezintclrShift = 3
	RegisterIntclrFieldTimer0tezintclrMask  = 0x8
)

func (r *RegisterIntclrType) SetTimer0tezintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldTimer0tezintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldTimer0tezintclrMask)
	}
}

const (
	RegisterIntclrFieldTimer1tezintclrShift = 4
	RegisterIntclrFieldTimer1tezintclrMask  = 0x10
)

func (r *RegisterIntclrType) SetTimer1tezintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldTimer1tezintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldTimer1tezintclrMask)
	}
}

const (
	RegisterIntclrFieldTimer2tezintclrShift = 5
	RegisterIntclrFieldTimer2tezintclrMask  = 0x20
)

func (r *RegisterIntclrType) SetTimer2tezintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldTimer2tezintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldTimer2tezintclrMask)
	}
}

const (
	RegisterIntclrFieldTimer0tepintclrShift = 6
	RegisterIntclrFieldTimer0tepintclrMask  = 0x40
)

func (r *RegisterIntclrType) SetTimer0tepintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldTimer0tepintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldTimer0tepintclrMask)
	}
}

const (
	RegisterIntclrFieldTimer1tepintclrShift = 7
	RegisterIntclrFieldTimer1tepintclrMask  = 0x80
)

func (r *RegisterIntclrType) SetTimer1tepintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldTimer1tepintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldTimer1tepintclrMask)
	}
}

const (
	RegisterIntclrFieldTimer2tepintclrShift = 8
	RegisterIntclrFieldTimer2tepintclrMask  = 0x100
)

func (r *RegisterIntclrType) SetTimer2tepintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldTimer2tepintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldTimer2tepintclrMask)
	}
}

const (
	RegisterIntclrFieldFault0intclrShift = 9
	RegisterIntclrFieldFault0intclrMask  = 0x200
)

func (r *RegisterIntclrType) SetFault0intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldFault0intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldFault0intclrMask)
	}
}

const (
	RegisterIntclrFieldFault1intclrShift = 10
	RegisterIntclrFieldFault1intclrMask  = 0x400
)

func (r *RegisterIntclrType) SetFault1intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldFault1intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldFault1intclrMask)
	}
}

const (
	RegisterIntclrFieldFault2intclrShift = 11
	RegisterIntclrFieldFault2intclrMask  = 0x800
)

func (r *RegisterIntclrType) SetFault2intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldFault2intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldFault2intclrMask)
	}
}

const (
	RegisterIntclrFieldFault0clrintclrShift = 12
	RegisterIntclrFieldFault0clrintclrMask  = 0x1000
)

func (r *RegisterIntclrType) SetFault0clrintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldFault0clrintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldFault0clrintclrMask)
	}
}

const (
	RegisterIntclrFieldFault1clrintclrShift = 13
	RegisterIntclrFieldFault1clrintclrMask  = 0x2000
)

func (r *RegisterIntclrType) SetFault1clrintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldFault1clrintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldFault1clrintclrMask)
	}
}

const (
	RegisterIntclrFieldFault2clrintclrShift = 14
	RegisterIntclrFieldFault2clrintclrMask  = 0x4000
)

func (r *RegisterIntclrType) SetFault2clrintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldFault2clrintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldFault2clrintclrMask)
	}
}

const (
	RegisterIntclrFieldOp0teaintclrShift = 15
	RegisterIntclrFieldOp0teaintclrMask  = 0x8000
)

func (r *RegisterIntclrType) SetOp0teaintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldOp0teaintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldOp0teaintclrMask)
	}
}

const (
	RegisterIntclrFieldOp1teaintclrShift = 16
	RegisterIntclrFieldOp1teaintclrMask  = 0x10000
)

func (r *RegisterIntclrType) SetOp1teaintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldOp1teaintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldOp1teaintclrMask)
	}
}

const (
	RegisterIntclrFieldOp2teaintclrShift = 17
	RegisterIntclrFieldOp2teaintclrMask  = 0x20000
)

func (r *RegisterIntclrType) SetOp2teaintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldOp2teaintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldOp2teaintclrMask)
	}
}

const (
	RegisterIntclrFieldOp0tebintclrShift = 18
	RegisterIntclrFieldOp0tebintclrMask  = 0x40000
)

func (r *RegisterIntclrType) SetOp0tebintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldOp0tebintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldOp0tebintclrMask)
	}
}

const (
	RegisterIntclrFieldOp1tebintclrShift = 19
	RegisterIntclrFieldOp1tebintclrMask  = 0x80000
)

func (r *RegisterIntclrType) SetOp1tebintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldOp1tebintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldOp1tebintclrMask)
	}
}

const (
	RegisterIntclrFieldOp2tebintclrShift = 20
	RegisterIntclrFieldOp2tebintclrMask  = 0x100000
)

func (r *RegisterIntclrType) SetOp2tebintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldOp2tebintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldOp2tebintclrMask)
	}
}

const (
	RegisterIntclrFieldFh0cbcintclrShift = 21
	RegisterIntclrFieldFh0cbcintclrMask  = 0x200000
)

func (r *RegisterIntclrType) SetFh0cbcintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldFh0cbcintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldFh0cbcintclrMask)
	}
}

const (
	RegisterIntclrFieldFh1cbcintclrShift = 22
	RegisterIntclrFieldFh1cbcintclrMask  = 0x400000
)

func (r *RegisterIntclrType) SetFh1cbcintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldFh1cbcintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldFh1cbcintclrMask)
	}
}

const (
	RegisterIntclrFieldFh2cbcintclrShift = 23
	RegisterIntclrFieldFh2cbcintclrMask  = 0x800000
)

func (r *RegisterIntclrType) SetFh2cbcintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldFh2cbcintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldFh2cbcintclrMask)
	}
}

const (
	RegisterIntclrFieldFh0ostintclrShift = 24
	RegisterIntclrFieldFh0ostintclrMask  = 0x1000000
)

func (r *RegisterIntclrType) SetFh0ostintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldFh0ostintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldFh0ostintclrMask)
	}
}

const (
	RegisterIntclrFieldFh1ostintclrShift = 25
	RegisterIntclrFieldFh1ostintclrMask  = 0x2000000
)

func (r *RegisterIntclrType) SetFh1ostintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldFh1ostintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldFh1ostintclrMask)
	}
}

const (
	RegisterIntclrFieldFh2ostintclrShift = 26
	RegisterIntclrFieldFh2ostintclrMask  = 0x4000000
)

func (r *RegisterIntclrType) SetFh2ostintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldFh2ostintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldFh2ostintclrMask)
	}
}

const (
	RegisterIntclrFieldCap0intclrShift = 27
	RegisterIntclrFieldCap0intclrMask  = 0x8000000
)

func (r *RegisterIntclrType) SetCap0intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldCap0intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldCap0intclrMask)
	}
}

const (
	RegisterIntclrFieldCap1intclrShift = 28
	RegisterIntclrFieldCap1intclrMask  = 0x10000000
)

func (r *RegisterIntclrType) SetCap1intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldCap1intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldCap1intclrMask)
	}
}

const (
	RegisterIntclrFieldCap2intclrShift = 29
	RegisterIntclrFieldCap2intclrMask  = 0x20000000
)

func (r *RegisterIntclrType) SetCap2intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldCap2intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldCap2intclrMask)
	}
}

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

func (r *RegisterClkType) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkFieldEnMask) != 0
}

func (r *RegisterClkType) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkFieldEnMask)
	}
}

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

func (r *RegisterVersionType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterVersionFieldDateMask) >> RegisterVersionFieldDateShift)
}

func (r *RegisterVersionType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterVersionFieldDateMask)|(uint32(value)<<RegisterVersionFieldDateShift))
}
