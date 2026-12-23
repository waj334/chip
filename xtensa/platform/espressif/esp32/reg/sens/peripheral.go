//go:build xtensa && lx6 && atomics && (esp32 || esp32qemu)

package sens

import (
	"unsafe"
	"volatile"
)

var (
	Sens = (*_sens)(unsafe.Pointer(uintptr(0x3ff48800)))
)

type _sens struct {
	Sarreadctrl    RegisterSarreadctrlType
	Sarreadstatus1 RegisterSarreadstatus1Type
	Sarmeaswait1   RegisterSarmeaswait1Type
	Sarmeaswait2   RegisterSarmeaswait2Type
	Sarmeasctrl    RegisterSarmeasctrlType
	Sarreadstatus2 RegisterSarreadstatus2Type
	Ulpcpsleepcyc0 RegisterUlpcpsleepcyc0Type
	Ulpcpsleepcyc1 RegisterUlpcpsleepcyc1Type
	Ulpcpsleepcyc2 RegisterUlpcpsleepcyc2Type
	Ulpcpsleepcyc3 RegisterUlpcpsleepcyc3Type
	Ulpcpsleepcyc4 RegisterUlpcpsleepcyc4Type
	Sarstartforce  RegisterSarstartforceType
	Sarmemwrctrl   RegisterSarmemwrctrlType
	Saratten1      RegisterSaratten1Type
	Saratten2      RegisterSaratten2Type
	Sarslaveaddr1  RegisterSarslaveaddr1Type
	Sarslaveaddr2  RegisterSarslaveaddr2Type
	Sarslaveaddr3  RegisterSarslaveaddr3Type
	Sarslaveaddr4  RegisterSarslaveaddr4Type
	Sartsensctrl   RegisterSartsensctrlType
	Sari2cctrl     RegisterSari2cctrlType
	Sarmeasstart1  RegisterSarmeasstart1Type
	Sartouchctrl1  RegisterSartouchctrl1Type
	Sartouchthres1 RegisterSartouchthres1Type
	Sartouchthres2 RegisterSartouchthres2Type
	Sartouchthres3 RegisterSartouchthres3Type
	Sartouchthres4 RegisterSartouchthres4Type
	Sartouchthres5 RegisterSartouchthres5Type
	Sartouchout1   RegisterSartouchout1Type
	Sartouchout2   RegisterSartouchout2Type
	Sartouchout3   RegisterSartouchout3Type
	Sartouchout4   RegisterSartouchout4Type
	Sartouchout5   RegisterSartouchout5Type
	Sartouchctrl2  RegisterSartouchctrl2Type
	_              [4]byte
	Sartouchenable RegisterSartouchenableType
	Sarreadctrl2   RegisterSarreadctrl2Type
	Sarmeasstart2  RegisterSarmeasstart2Type
	Sardacctrl1    RegisterSardacctrl1Type
	Sardacctrl2    RegisterSardacctrl2Type
	Sarmeasctrl2   RegisterSarmeasctrl2Type
	_              [84]byte
	Sarnouse       RegisterSarnouseType
	Sardate        RegisterSardateType
}

type RegisterSarreadctrlType uint32

func (r *RegisterSarreadctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSarreadctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSarreadctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSarreadctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSarreadctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSarreadctrlFieldSar1clkdivShift = 0
	RegisterSarreadctrlFieldSar1clkdivMask  = 0xff
)

// GetSar1clkdiv clock divider
func (r *RegisterSarreadctrlType) GetSar1clkdiv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarreadctrlFieldSar1clkdivMask) >> RegisterSarreadctrlFieldSar1clkdivShift)
}

// SetSar1clkdiv clock divider
func (r *RegisterSarreadctrlType) SetSar1clkdiv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarreadctrlFieldSar1clkdivMask)|(uint32(value)<<RegisterSarreadctrlFieldSar1clkdivShift))
}

const (
	RegisterSarreadctrlFieldSar1samplecycleShift = 8
	RegisterSarreadctrlFieldSar1samplecycleMask  = 0xff00
)

// GetSar1samplecycle sample cycles for SAR ADC1
func (r *RegisterSarreadctrlType) GetSar1samplecycle() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarreadctrlFieldSar1samplecycleMask) >> RegisterSarreadctrlFieldSar1samplecycleShift)
}

// SetSar1samplecycle sample cycles for SAR ADC1
func (r *RegisterSarreadctrlType) SetSar1samplecycle(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarreadctrlFieldSar1samplecycleMask)|(uint32(value)<<RegisterSarreadctrlFieldSar1samplecycleShift))
}

const (
	RegisterSarreadctrlFieldSar1samplebitShift = 16
	RegisterSarreadctrlFieldSar1samplebitMask  = 0x30000
)

// GetSar1samplebit 00: for 9-bit width 01: for 10-bit width 10: for 11-bit width 11: for 12-bit width
func (r *RegisterSarreadctrlType) GetSar1samplebit() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarreadctrlFieldSar1samplebitMask) >> RegisterSarreadctrlFieldSar1samplebitShift)
}

// SetSar1samplebit 00: for 9-bit width 01: for 10-bit width 10: for 11-bit width 11: for 12-bit width
func (r *RegisterSarreadctrlType) SetSar1samplebit(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarreadctrlFieldSar1samplebitMask)|(uint32(value)<<RegisterSarreadctrlFieldSar1samplebitShift))
}

const (
	RegisterSarreadctrlFieldSar1clkgatedShift = 18
	RegisterSarreadctrlFieldSar1clkgatedMask  = 0x40000
)

func (r *RegisterSarreadctrlType) GetSar1clkgated() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarreadctrlFieldSar1clkgatedMask) != 0
}

func (r *RegisterSarreadctrlType) SetSar1clkgated(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarreadctrlFieldSar1clkgatedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarreadctrlFieldSar1clkgatedMask)
	}
}

const (
	RegisterSarreadctrlFieldSar1samplenumShift = 19
	RegisterSarreadctrlFieldSar1samplenumMask  = 0x7f80000
)

func (r *RegisterSarreadctrlType) GetSar1samplenum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarreadctrlFieldSar1samplenumMask) >> RegisterSarreadctrlFieldSar1samplenumShift)
}

func (r *RegisterSarreadctrlType) SetSar1samplenum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarreadctrlFieldSar1samplenumMask)|(uint32(value)<<RegisterSarreadctrlFieldSar1samplenumShift))
}

const (
	RegisterSarreadctrlFieldSar1digforceShift = 27
	RegisterSarreadctrlFieldSar1digforceMask  = 0x8000000
)

// GetSar1digforce 1: SAR ADC1 controlled by DIG ADC1 CTRL 0: SAR ADC1 controlled by RTC ADC1 CTRL
func (r *RegisterSarreadctrlType) GetSar1digforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarreadctrlFieldSar1digforceMask) != 0
}

// SetSar1digforce 1: SAR ADC1 controlled by DIG ADC1 CTRL 0: SAR ADC1 controlled by RTC ADC1 CTRL
func (r *RegisterSarreadctrlType) SetSar1digforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarreadctrlFieldSar1digforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarreadctrlFieldSar1digforceMask)
	}
}

const (
	RegisterSarreadctrlFieldSar1datainvShift = 28
	RegisterSarreadctrlFieldSar1datainvMask  = 0x10000000
)

// GetSar1datainv Invert SAR ADC1 data
func (r *RegisterSarreadctrlType) GetSar1datainv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarreadctrlFieldSar1datainvMask) != 0
}

// SetSar1datainv Invert SAR ADC1 data
func (r *RegisterSarreadctrlType) SetSar1datainv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarreadctrlFieldSar1datainvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarreadctrlFieldSar1datainvMask)
	}
}

type RegisterSarreadstatus1Type uint32

func (r *RegisterSarreadstatus1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSarreadstatus1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSarreadstatus1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSarreadstatus1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSarreadstatus1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSarreadstatus1FieldSar1readerstatusShift = 0
	RegisterSarreadstatus1FieldSar1readerstatusMask  = 0xffffffff
)

func (r *RegisterSarreadstatus1Type) GetSar1readerstatus() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSarreadstatus1FieldSar1readerstatusMask) >> RegisterSarreadstatus1FieldSar1readerstatusShift)
}

type RegisterSarmeaswait1Type uint32

func (r *RegisterSarmeaswait1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSarmeaswait1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSarmeaswait1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSarmeaswait1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSarmeaswait1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSarmeaswait1FieldSarampwait1Shift = 0
	RegisterSarmeaswait1FieldSarampwait1Mask  = 0xffff
)

func (r *RegisterSarmeaswait1Type) GetSarampwait1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSarmeaswait1FieldSarampwait1Mask) >> RegisterSarmeaswait1FieldSarampwait1Shift)
}

func (r *RegisterSarmeaswait1Type) SetSarampwait1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarmeaswait1FieldSarampwait1Mask)|(uint32(value)<<RegisterSarmeaswait1FieldSarampwait1Shift))
}

const (
	RegisterSarmeaswait1FieldSarampwait2Shift = 16
	RegisterSarmeaswait1FieldSarampwait2Mask  = 0xffff0000
)

func (r *RegisterSarmeaswait1Type) GetSarampwait2() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSarmeaswait1FieldSarampwait2Mask) >> RegisterSarmeaswait1FieldSarampwait2Shift)
}

func (r *RegisterSarmeaswait1Type) SetSarampwait2(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarmeaswait1FieldSarampwait2Mask)|(uint32(value)<<RegisterSarmeaswait1FieldSarampwait2Shift))
}

type RegisterSarmeaswait2Type uint32

func (r *RegisterSarmeaswait2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSarmeaswait2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSarmeaswait2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSarmeaswait2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSarmeaswait2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSarmeaswait2FieldForcexpdsarswShift = 0
	RegisterSarmeaswait2FieldForcexpdsarswMask  = 0x1
)

func (r *RegisterSarmeaswait2Type) GetForcexpdsarsw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarmeaswait2FieldForcexpdsarswMask) != 0
}

func (r *RegisterSarmeaswait2Type) SetForcexpdsarsw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarmeaswait2FieldForcexpdsarswMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarmeaswait2FieldForcexpdsarswMask)
	}
}

const (
	RegisterSarmeaswait2FieldSarampwait3Shift = 0
	RegisterSarmeaswait2FieldSarampwait3Mask  = 0xffff
)

func (r *RegisterSarmeaswait2Type) GetSarampwait3() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSarmeaswait2FieldSarampwait3Mask) >> RegisterSarmeaswait2FieldSarampwait3Shift)
}

func (r *RegisterSarmeaswait2Type) SetSarampwait3(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarmeaswait2FieldSarampwait3Mask)|(uint32(value)<<RegisterSarmeaswait2FieldSarampwait3Shift))
}

const (
	RegisterSarmeaswait2FieldForcexpdampShift = 16
	RegisterSarmeaswait2FieldForcexpdampMask  = 0x30000
)

func (r *RegisterSarmeaswait2Type) GetForcexpdamp() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarmeaswait2FieldForcexpdampMask) >> RegisterSarmeaswait2FieldForcexpdampShift)
}

func (r *RegisterSarmeaswait2Type) SetForcexpdamp(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarmeaswait2FieldForcexpdampMask)|(uint32(value)<<RegisterSarmeaswait2FieldForcexpdampShift))
}

const (
	RegisterSarmeaswait2FieldForcexpdsarShift = 18
	RegisterSarmeaswait2FieldForcexpdsarMask  = 0xc0000
)

func (r *RegisterSarmeaswait2Type) GetForcexpdsar() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarmeaswait2FieldForcexpdsarMask) >> RegisterSarmeaswait2FieldForcexpdsarShift)
}

func (r *RegisterSarmeaswait2Type) SetForcexpdsar(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarmeaswait2FieldForcexpdsarMask)|(uint32(value)<<RegisterSarmeaswait2FieldForcexpdsarShift))
}

const (
	RegisterSarmeaswait2FieldSar2rstbwaitShift = 20
	RegisterSarmeaswait2FieldSar2rstbwaitMask  = 0xff00000
)

func (r *RegisterSarmeaswait2Type) GetSar2rstbwait() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarmeaswait2FieldSar2rstbwaitMask) >> RegisterSarmeaswait2FieldSar2rstbwaitShift)
}

func (r *RegisterSarmeaswait2Type) SetSar2rstbwait(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarmeaswait2FieldSar2rstbwaitMask)|(uint32(value)<<RegisterSarmeaswait2FieldSar2rstbwaitShift))
}

type RegisterSarmeasctrlType uint32

func (r *RegisterSarmeasctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSarmeasctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSarmeasctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSarmeasctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSarmeasctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSarmeasctrlFieldXpdsarampfsmShift = 0
	RegisterSarmeasctrlFieldXpdsarampfsmMask  = 0xf
)

func (r *RegisterSarmeasctrlType) GetXpdsarampfsm() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarmeasctrlFieldXpdsarampfsmMask) >> RegisterSarmeasctrlFieldXpdsarampfsmShift)
}

func (r *RegisterSarmeasctrlType) SetXpdsarampfsm(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarmeasctrlFieldXpdsarampfsmMask)|(uint32(value)<<RegisterSarmeasctrlFieldXpdsarampfsmShift))
}

const (
	RegisterSarmeasctrlFieldAmprstfbfsmShift = 4
	RegisterSarmeasctrlFieldAmprstfbfsmMask  = 0xf0
)

func (r *RegisterSarmeasctrlType) GetAmprstfbfsm() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarmeasctrlFieldAmprstfbfsmMask) >> RegisterSarmeasctrlFieldAmprstfbfsmShift)
}

func (r *RegisterSarmeasctrlType) SetAmprstfbfsm(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarmeasctrlFieldAmprstfbfsmMask)|(uint32(value)<<RegisterSarmeasctrlFieldAmprstfbfsmShift))
}

const (
	RegisterSarmeasctrlFieldAmpshortreffsmShift = 8
	RegisterSarmeasctrlFieldAmpshortreffsmMask  = 0xf00
)

func (r *RegisterSarmeasctrlType) GetAmpshortreffsm() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarmeasctrlFieldAmpshortreffsmMask) >> RegisterSarmeasctrlFieldAmpshortreffsmShift)
}

func (r *RegisterSarmeasctrlType) SetAmpshortreffsm(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarmeasctrlFieldAmpshortreffsmMask)|(uint32(value)<<RegisterSarmeasctrlFieldAmpshortreffsmShift))
}

const (
	RegisterSarmeasctrlFieldAmpshortrefgndfsmShift = 12
	RegisterSarmeasctrlFieldAmpshortrefgndfsmMask  = 0xf000
)

func (r *RegisterSarmeasctrlType) GetAmpshortrefgndfsm() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarmeasctrlFieldAmpshortrefgndfsmMask) >> RegisterSarmeasctrlFieldAmpshortrefgndfsmShift)
}

func (r *RegisterSarmeasctrlType) SetAmpshortrefgndfsm(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarmeasctrlFieldAmpshortrefgndfsmMask)|(uint32(value)<<RegisterSarmeasctrlFieldAmpshortrefgndfsmShift))
}

const (
	RegisterSarmeasctrlFieldXpdsarfsmShift = 16
	RegisterSarmeasctrlFieldXpdsarfsmMask  = 0xf0000
)

func (r *RegisterSarmeasctrlType) GetXpdsarfsm() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarmeasctrlFieldXpdsarfsmMask) >> RegisterSarmeasctrlFieldXpdsarfsmShift)
}

func (r *RegisterSarmeasctrlType) SetXpdsarfsm(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarmeasctrlFieldXpdsarfsmMask)|(uint32(value)<<RegisterSarmeasctrlFieldXpdsarfsmShift))
}

const (
	RegisterSarmeasctrlFieldSarrstbfsmShift = 20
	RegisterSarmeasctrlFieldSarrstbfsmMask  = 0xf00000
)

func (r *RegisterSarmeasctrlType) GetSarrstbfsm() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarmeasctrlFieldSarrstbfsmMask) >> RegisterSarmeasctrlFieldSarrstbfsmShift)
}

func (r *RegisterSarmeasctrlType) SetSarrstbfsm(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarmeasctrlFieldSarrstbfsmMask)|(uint32(value)<<RegisterSarmeasctrlFieldSarrstbfsmShift))
}

const (
	RegisterSarmeasctrlFieldSar2xpdwaitShift = 24
	RegisterSarmeasctrlFieldSar2xpdwaitMask  = 0xff000000
)

func (r *RegisterSarmeasctrlType) GetSar2xpdwait() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarmeasctrlFieldSar2xpdwaitMask) >> RegisterSarmeasctrlFieldSar2xpdwaitShift)
}

func (r *RegisterSarmeasctrlType) SetSar2xpdwait(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarmeasctrlFieldSar2xpdwaitMask)|(uint32(value)<<RegisterSarmeasctrlFieldSar2xpdwaitShift))
}

type RegisterSarreadstatus2Type uint32

func (r *RegisterSarreadstatus2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSarreadstatus2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSarreadstatus2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSarreadstatus2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSarreadstatus2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSarreadstatus2FieldSar2readerstatusShift = 0
	RegisterSarreadstatus2FieldSar2readerstatusMask  = 0xffffffff
)

func (r *RegisterSarreadstatus2Type) GetSar2readerstatus() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSarreadstatus2FieldSar2readerstatusMask) >> RegisterSarreadstatus2FieldSar2readerstatusShift)
}

type RegisterUlpcpsleepcyc0Type uint32

func (r *RegisterUlpcpsleepcyc0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUlpcpsleepcyc0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUlpcpsleepcyc0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUlpcpsleepcyc0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUlpcpsleepcyc0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUlpcpsleepcyc0FieldSleepcycless0Shift = 0
	RegisterUlpcpsleepcyc0FieldSleepcycless0Mask  = 0xffffffff
)

// GetSleepcycless0 sleep cycles for ULP-coprocessor timer
func (r *RegisterUlpcpsleepcyc0Type) GetSleepcycless0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterUlpcpsleepcyc0FieldSleepcycless0Mask) >> RegisterUlpcpsleepcyc0FieldSleepcycless0Shift)
}

// SetSleepcycless0 sleep cycles for ULP-coprocessor timer
func (r *RegisterUlpcpsleepcyc0Type) SetSleepcycless0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUlpcpsleepcyc0FieldSleepcycless0Mask)|(uint32(value)<<RegisterUlpcpsleepcyc0FieldSleepcycless0Shift))
}

type RegisterUlpcpsleepcyc1Type uint32

func (r *RegisterUlpcpsleepcyc1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUlpcpsleepcyc1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUlpcpsleepcyc1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUlpcpsleepcyc1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUlpcpsleepcyc1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUlpcpsleepcyc1FieldSleepcycless1Shift = 0
	RegisterUlpcpsleepcyc1FieldSleepcycless1Mask  = 0xffffffff
)

func (r *RegisterUlpcpsleepcyc1Type) GetSleepcycless1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterUlpcpsleepcyc1FieldSleepcycless1Mask) >> RegisterUlpcpsleepcyc1FieldSleepcycless1Shift)
}

func (r *RegisterUlpcpsleepcyc1Type) SetSleepcycless1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUlpcpsleepcyc1FieldSleepcycless1Mask)|(uint32(value)<<RegisterUlpcpsleepcyc1FieldSleepcycless1Shift))
}

type RegisterUlpcpsleepcyc2Type uint32

func (r *RegisterUlpcpsleepcyc2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUlpcpsleepcyc2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUlpcpsleepcyc2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUlpcpsleepcyc2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUlpcpsleepcyc2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUlpcpsleepcyc2FieldSleepcycless2Shift = 0
	RegisterUlpcpsleepcyc2FieldSleepcycless2Mask  = 0xffffffff
)

func (r *RegisterUlpcpsleepcyc2Type) GetSleepcycless2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterUlpcpsleepcyc2FieldSleepcycless2Mask) >> RegisterUlpcpsleepcyc2FieldSleepcycless2Shift)
}

func (r *RegisterUlpcpsleepcyc2Type) SetSleepcycless2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUlpcpsleepcyc2FieldSleepcycless2Mask)|(uint32(value)<<RegisterUlpcpsleepcyc2FieldSleepcycless2Shift))
}

type RegisterUlpcpsleepcyc3Type uint32

func (r *RegisterUlpcpsleepcyc3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUlpcpsleepcyc3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUlpcpsleepcyc3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUlpcpsleepcyc3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUlpcpsleepcyc3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUlpcpsleepcyc3FieldSleepcycless3Shift = 0
	RegisterUlpcpsleepcyc3FieldSleepcycless3Mask  = 0xffffffff
)

func (r *RegisterUlpcpsleepcyc3Type) GetSleepcycless3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterUlpcpsleepcyc3FieldSleepcycless3Mask) >> RegisterUlpcpsleepcyc3FieldSleepcycless3Shift)
}

func (r *RegisterUlpcpsleepcyc3Type) SetSleepcycless3(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUlpcpsleepcyc3FieldSleepcycless3Mask)|(uint32(value)<<RegisterUlpcpsleepcyc3FieldSleepcycless3Shift))
}

type RegisterUlpcpsleepcyc4Type uint32

func (r *RegisterUlpcpsleepcyc4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUlpcpsleepcyc4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUlpcpsleepcyc4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUlpcpsleepcyc4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUlpcpsleepcyc4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUlpcpsleepcyc4FieldSleepcycless4Shift = 0
	RegisterUlpcpsleepcyc4FieldSleepcycless4Mask  = 0xffffffff
)

func (r *RegisterUlpcpsleepcyc4Type) GetSleepcycless4() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterUlpcpsleepcyc4FieldSleepcycless4Mask) >> RegisterUlpcpsleepcyc4FieldSleepcycless4Shift)
}

func (r *RegisterUlpcpsleepcyc4Type) SetSleepcycless4(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUlpcpsleepcyc4FieldSleepcycless4Mask)|(uint32(value)<<RegisterUlpcpsleepcyc4FieldSleepcycless4Shift))
}

type RegisterSarstartforceType uint32

func (r *RegisterSarstartforceType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSarstartforceType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSarstartforceType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSarstartforceType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSarstartforceType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSarstartforceFieldSar1bitwidthShift = 0
	RegisterSarstartforceFieldSar1bitwidthMask  = 0x3
)

// GetSar1bitwidth 00: 9 bit 01: 10 bits 10: 11bits 11: 12bits
func (r *RegisterSarstartforceType) GetSar1bitwidth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarstartforceFieldSar1bitwidthMask) >> RegisterSarstartforceFieldSar1bitwidthShift)
}

// SetSar1bitwidth 00: 9 bit 01: 10 bits 10: 11bits 11: 12bits
func (r *RegisterSarstartforceType) SetSar1bitwidth(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarstartforceFieldSar1bitwidthMask)|(uint32(value)<<RegisterSarstartforceFieldSar1bitwidthShift))
}

const (
	RegisterSarstartforceFieldSar2bitwidthShift = 2
	RegisterSarstartforceFieldSar2bitwidthMask  = 0xc
)

// GetSar2bitwidth 00: 9 bit 01: 10 bits 10: 11bits 11: 12bits
func (r *RegisterSarstartforceType) GetSar2bitwidth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarstartforceFieldSar2bitwidthMask) >> RegisterSarstartforceFieldSar2bitwidthShift)
}

// SetSar2bitwidth 00: 9 bit 01: 10 bits 10: 11bits 11: 12bits
func (r *RegisterSarstartforceType) SetSar2bitwidth(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarstartforceFieldSar2bitwidthMask)|(uint32(value)<<RegisterSarstartforceFieldSar2bitwidthShift))
}

const (
	RegisterSarstartforceFieldSar2entestShift = 4
	RegisterSarstartforceFieldSar2entestMask  = 0x10
)

// GetSar2entest SAR2_EN_TEST only active when reg_sar2_dig_force = 0
func (r *RegisterSarstartforceType) GetSar2entest() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarstartforceFieldSar2entestMask) != 0
}

// SetSar2entest SAR2_EN_TEST only active when reg_sar2_dig_force = 0
func (r *RegisterSarstartforceType) SetSar2entest(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarstartforceFieldSar2entestMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarstartforceFieldSar2entestMask)
	}
}

const (
	RegisterSarstartforceFieldSar2pwdetcctShift = 5
	RegisterSarstartforceFieldSar2pwdetcctMask  = 0xe0
)

// GetSar2pwdetcct SAR2_PWDET_CCT PA power detector capacitance tuning.
func (r *RegisterSarstartforceType) GetSar2pwdetcct() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarstartforceFieldSar2pwdetcctMask) >> RegisterSarstartforceFieldSar2pwdetcctShift)
}

// SetSar2pwdetcct SAR2_PWDET_CCT PA power detector capacitance tuning.
func (r *RegisterSarstartforceType) SetSar2pwdetcct(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarstartforceFieldSar2pwdetcctMask)|(uint32(value)<<RegisterSarstartforceFieldSar2pwdetcctShift))
}

const (
	RegisterSarstartforceFieldUlpcpforcestarttopShift = 8
	RegisterSarstartforceFieldUlpcpforcestarttopMask  = 0x100
)

// GetUlpcpforcestarttop 1: ULP-coprocessor is started by SW 0: ULP-coprocessor is started by timer
func (r *RegisterSarstartforceType) GetUlpcpforcestarttop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarstartforceFieldUlpcpforcestarttopMask) != 0
}

// SetUlpcpforcestarttop 1: ULP-coprocessor is started by SW 0: ULP-coprocessor is started by timer
func (r *RegisterSarstartforceType) SetUlpcpforcestarttop(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarstartforceFieldUlpcpforcestarttopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarstartforceFieldUlpcpforcestarttopMask)
	}
}

const (
	RegisterSarstartforceFieldUlpcpstarttopShift = 9
	RegisterSarstartforceFieldUlpcpstarttopMask  = 0x200
)

// GetUlpcpstarttop Write 1 to start ULP-coprocessor only active when reg_ulp_cp_force_start_top = 1
func (r *RegisterSarstartforceType) GetUlpcpstarttop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarstartforceFieldUlpcpstarttopMask) != 0
}

// SetUlpcpstarttop Write 1 to start ULP-coprocessor only active when reg_ulp_cp_force_start_top = 1
func (r *RegisterSarstartforceType) SetUlpcpstarttop(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarstartforceFieldUlpcpstarttopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarstartforceFieldUlpcpstarttopMask)
	}
}

const (
	RegisterSarstartforceFieldSarclkenShift = 10
	RegisterSarstartforceFieldSarclkenMask  = 0x400
)

func (r *RegisterSarstartforceType) GetSarclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarstartforceFieldSarclkenMask) != 0
}

func (r *RegisterSarstartforceType) SetSarclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarstartforceFieldSarclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarstartforceFieldSarclkenMask)
	}
}

const (
	RegisterSarstartforceFieldPcinitShift = 11
	RegisterSarstartforceFieldPcinitMask  = 0x3ff800
)

// GetPcinit initialized PC for ULP-coprocessor
func (r *RegisterSarstartforceType) GetPcinit() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSarstartforceFieldPcinitMask) >> RegisterSarstartforceFieldPcinitShift)
}

// SetPcinit initialized PC for ULP-coprocessor
func (r *RegisterSarstartforceType) SetPcinit(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarstartforceFieldPcinitMask)|(uint32(value)<<RegisterSarstartforceFieldPcinitShift))
}

const (
	RegisterSarstartforceFieldSar2stopShift = 22
	RegisterSarstartforceFieldSar2stopMask  = 0x400000
)

// GetSar2stop stop SAR ADC2 conversion
func (r *RegisterSarstartforceType) GetSar2stop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarstartforceFieldSar2stopMask) != 0
}

// SetSar2stop stop SAR ADC2 conversion
func (r *RegisterSarstartforceType) SetSar2stop(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarstartforceFieldSar2stopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarstartforceFieldSar2stopMask)
	}
}

const (
	RegisterSarstartforceFieldSar1stopShift = 23
	RegisterSarstartforceFieldSar1stopMask  = 0x800000
)

// GetSar1stop stop SAR ADC1 conversion
func (r *RegisterSarstartforceType) GetSar1stop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarstartforceFieldSar1stopMask) != 0
}

// SetSar1stop stop SAR ADC1 conversion
func (r *RegisterSarstartforceType) SetSar1stop(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarstartforceFieldSar1stopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarstartforceFieldSar1stopMask)
	}
}

const (
	RegisterSarstartforceFieldSar2pwdetenShift = 24
	RegisterSarstartforceFieldSar2pwdetenMask  = 0x1000000
)

// GetSar2pwdeten N/A
func (r *RegisterSarstartforceType) GetSar2pwdeten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarstartforceFieldSar2pwdetenMask) != 0
}

// SetSar2pwdeten N/A
func (r *RegisterSarstartforceType) SetSar2pwdeten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarstartforceFieldSar2pwdetenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarstartforceFieldSar2pwdetenMask)
	}
}

type RegisterSarmemwrctrlType uint32

func (r *RegisterSarmemwrctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSarmemwrctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSarmemwrctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSarmemwrctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSarmemwrctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSarmemwrctrlFieldMemwraddrinitShift = 0
	RegisterSarmemwrctrlFieldMemwraddrinitMask  = 0x7ff
)

func (r *RegisterSarmemwrctrlType) GetMemwraddrinit() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSarmemwrctrlFieldMemwraddrinitMask) >> RegisterSarmemwrctrlFieldMemwraddrinitShift)
}

func (r *RegisterSarmemwrctrlType) SetMemwraddrinit(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarmemwrctrlFieldMemwraddrinitMask)|(uint32(value)<<RegisterSarmemwrctrlFieldMemwraddrinitShift))
}

const (
	RegisterSarmemwrctrlFieldMemwraddrsizeShift = 11
	RegisterSarmemwrctrlFieldMemwraddrsizeMask  = 0x3ff800
)

func (r *RegisterSarmemwrctrlType) GetMemwraddrsize() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSarmemwrctrlFieldMemwraddrsizeMask) >> RegisterSarmemwrctrlFieldMemwraddrsizeShift)
}

func (r *RegisterSarmemwrctrlType) SetMemwraddrsize(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarmemwrctrlFieldMemwraddrsizeMask)|(uint32(value)<<RegisterSarmemwrctrlFieldMemwraddrsizeShift))
}

const (
	RegisterSarmemwrctrlFieldRtcmemwroffstclrShift = 22
	RegisterSarmemwrctrlFieldRtcmemwroffstclrMask  = 0x400000
)

func (r *RegisterSarmemwrctrlType) SetRtcmemwroffstclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarmemwrctrlFieldRtcmemwroffstclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarmemwrctrlFieldRtcmemwroffstclrMask)
	}
}

type RegisterSaratten1Type uint32

func (r *RegisterSaratten1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSaratten1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSaratten1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSaratten1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSaratten1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSaratten1FieldSar1attenShift = 0
	RegisterSaratten1FieldSar1attenMask  = 0xffffffff
)

// GetSar1atten 2-bit attenuation for each pad 11:1dB 10:6dB 01:3dB 00:0dB
func (r *RegisterSaratten1Type) GetSar1atten() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSaratten1FieldSar1attenMask) >> RegisterSaratten1FieldSar1attenShift)
}

// SetSar1atten 2-bit attenuation for each pad 11:1dB 10:6dB 01:3dB 00:0dB
func (r *RegisterSaratten1Type) SetSar1atten(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSaratten1FieldSar1attenMask)|(uint32(value)<<RegisterSaratten1FieldSar1attenShift))
}

type RegisterSaratten2Type uint32

func (r *RegisterSaratten2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSaratten2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSaratten2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSaratten2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSaratten2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSaratten2FieldSar2attenShift = 0
	RegisterSaratten2FieldSar2attenMask  = 0xffffffff
)

// GetSar2atten 2-bit attenuation for each pad 11:1dB 10:6dB 01:3dB 00:0dB
func (r *RegisterSaratten2Type) GetSar2atten() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSaratten2FieldSar2attenMask) >> RegisterSaratten2FieldSar2attenShift)
}

// SetSar2atten 2-bit attenuation for each pad 11:1dB 10:6dB 01:3dB 00:0dB
func (r *RegisterSaratten2Type) SetSar2atten(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSaratten2FieldSar2attenMask)|(uint32(value)<<RegisterSaratten2FieldSar2attenShift))
}

type RegisterSarslaveaddr1Type uint32

func (r *RegisterSarslaveaddr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSarslaveaddr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSarslaveaddr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSarslaveaddr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSarslaveaddr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSarslaveaddr1FieldI2cslaveaddr1Shift = 0
	RegisterSarslaveaddr1FieldI2cslaveaddr1Mask  = 0x7ff
)

func (r *RegisterSarslaveaddr1Type) GetI2cslaveaddr1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSarslaveaddr1FieldI2cslaveaddr1Mask) >> RegisterSarslaveaddr1FieldI2cslaveaddr1Shift)
}

func (r *RegisterSarslaveaddr1Type) SetI2cslaveaddr1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarslaveaddr1FieldI2cslaveaddr1Mask)|(uint32(value)<<RegisterSarslaveaddr1FieldI2cslaveaddr1Shift))
}

const (
	RegisterSarslaveaddr1FieldI2cslaveaddr0Shift = 11
	RegisterSarslaveaddr1FieldI2cslaveaddr0Mask  = 0x3ff800
)

func (r *RegisterSarslaveaddr1Type) GetI2cslaveaddr0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSarslaveaddr1FieldI2cslaveaddr0Mask) >> RegisterSarslaveaddr1FieldI2cslaveaddr0Shift)
}

func (r *RegisterSarslaveaddr1Type) SetI2cslaveaddr0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarslaveaddr1FieldI2cslaveaddr0Mask)|(uint32(value)<<RegisterSarslaveaddr1FieldI2cslaveaddr0Shift))
}

const (
	RegisterSarslaveaddr1FieldMeasstatusShift = 22
	RegisterSarslaveaddr1FieldMeasstatusMask  = 0x3fc00000
)

func (r *RegisterSarslaveaddr1Type) GetMeasstatus() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarslaveaddr1FieldMeasstatusMask) >> RegisterSarslaveaddr1FieldMeasstatusShift)
}

type RegisterSarslaveaddr2Type uint32

func (r *RegisterSarslaveaddr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSarslaveaddr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSarslaveaddr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSarslaveaddr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSarslaveaddr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSarslaveaddr2FieldI2cslaveaddr3Shift = 0
	RegisterSarslaveaddr2FieldI2cslaveaddr3Mask  = 0x7ff
)

func (r *RegisterSarslaveaddr2Type) GetI2cslaveaddr3() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSarslaveaddr2FieldI2cslaveaddr3Mask) >> RegisterSarslaveaddr2FieldI2cslaveaddr3Shift)
}

func (r *RegisterSarslaveaddr2Type) SetI2cslaveaddr3(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarslaveaddr2FieldI2cslaveaddr3Mask)|(uint32(value)<<RegisterSarslaveaddr2FieldI2cslaveaddr3Shift))
}

const (
	RegisterSarslaveaddr2FieldI2cslaveaddr2Shift = 11
	RegisterSarslaveaddr2FieldI2cslaveaddr2Mask  = 0x3ff800
)

func (r *RegisterSarslaveaddr2Type) GetI2cslaveaddr2() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSarslaveaddr2FieldI2cslaveaddr2Mask) >> RegisterSarslaveaddr2FieldI2cslaveaddr2Shift)
}

func (r *RegisterSarslaveaddr2Type) SetI2cslaveaddr2(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarslaveaddr2FieldI2cslaveaddr2Mask)|(uint32(value)<<RegisterSarslaveaddr2FieldI2cslaveaddr2Shift))
}

type RegisterSarslaveaddr3Type uint32

func (r *RegisterSarslaveaddr3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSarslaveaddr3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSarslaveaddr3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSarslaveaddr3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSarslaveaddr3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSarslaveaddr3FieldI2cslaveaddr5Shift = 0
	RegisterSarslaveaddr3FieldI2cslaveaddr5Mask  = 0x7ff
)

func (r *RegisterSarslaveaddr3Type) GetI2cslaveaddr5() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSarslaveaddr3FieldI2cslaveaddr5Mask) >> RegisterSarslaveaddr3FieldI2cslaveaddr5Shift)
}

func (r *RegisterSarslaveaddr3Type) SetI2cslaveaddr5(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarslaveaddr3FieldI2cslaveaddr5Mask)|(uint32(value)<<RegisterSarslaveaddr3FieldI2cslaveaddr5Shift))
}

const (
	RegisterSarslaveaddr3FieldI2cslaveaddr4Shift = 11
	RegisterSarslaveaddr3FieldI2cslaveaddr4Mask  = 0x3ff800
)

func (r *RegisterSarslaveaddr3Type) GetI2cslaveaddr4() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSarslaveaddr3FieldI2cslaveaddr4Mask) >> RegisterSarslaveaddr3FieldI2cslaveaddr4Shift)
}

func (r *RegisterSarslaveaddr3Type) SetI2cslaveaddr4(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarslaveaddr3FieldI2cslaveaddr4Mask)|(uint32(value)<<RegisterSarslaveaddr3FieldI2cslaveaddr4Shift))
}

const (
	RegisterSarslaveaddr3FieldTsensoutShift = 22
	RegisterSarslaveaddr3FieldTsensoutMask  = 0x3fc00000
)

// GetTsensout temperature sensor data out
func (r *RegisterSarslaveaddr3Type) GetTsensout() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarslaveaddr3FieldTsensoutMask) >> RegisterSarslaveaddr3FieldTsensoutShift)
}

const (
	RegisterSarslaveaddr3FieldTsensrdyoutShift = 30
	RegisterSarslaveaddr3FieldTsensrdyoutMask  = 0x40000000
)

// GetTsensrdyout indicate temperature sensor out ready
func (r *RegisterSarslaveaddr3Type) GetTsensrdyout() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarslaveaddr3FieldTsensrdyoutMask) != 0
}

type RegisterSarslaveaddr4Type uint32

func (r *RegisterSarslaveaddr4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSarslaveaddr4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSarslaveaddr4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSarslaveaddr4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSarslaveaddr4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSarslaveaddr4FieldI2cslaveaddr7Shift = 0
	RegisterSarslaveaddr4FieldI2cslaveaddr7Mask  = 0x7ff
)

func (r *RegisterSarslaveaddr4Type) GetI2cslaveaddr7() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSarslaveaddr4FieldI2cslaveaddr7Mask) >> RegisterSarslaveaddr4FieldI2cslaveaddr7Shift)
}

func (r *RegisterSarslaveaddr4Type) SetI2cslaveaddr7(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarslaveaddr4FieldI2cslaveaddr7Mask)|(uint32(value)<<RegisterSarslaveaddr4FieldI2cslaveaddr7Shift))
}

const (
	RegisterSarslaveaddr4FieldI2cslaveaddr6Shift = 11
	RegisterSarslaveaddr4FieldI2cslaveaddr6Mask  = 0x3ff800
)

func (r *RegisterSarslaveaddr4Type) GetI2cslaveaddr6() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSarslaveaddr4FieldI2cslaveaddr6Mask) >> RegisterSarslaveaddr4FieldI2cslaveaddr6Shift)
}

func (r *RegisterSarslaveaddr4Type) SetI2cslaveaddr6(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarslaveaddr4FieldI2cslaveaddr6Mask)|(uint32(value)<<RegisterSarslaveaddr4FieldI2cslaveaddr6Shift))
}

const (
	RegisterSarslaveaddr4FieldI2crdataShift = 22
	RegisterSarslaveaddr4FieldI2crdataMask  = 0x3fc00000
)

// GetI2crdata I2C read data
func (r *RegisterSarslaveaddr4Type) GetI2crdata() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarslaveaddr4FieldI2crdataMask) >> RegisterSarslaveaddr4FieldI2crdataShift)
}

const (
	RegisterSarslaveaddr4FieldI2cdoneShift = 30
	RegisterSarslaveaddr4FieldI2cdoneMask  = 0x40000000
)

// GetI2cdone indicate I2C done
func (r *RegisterSarslaveaddr4Type) GetI2cdone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarslaveaddr4FieldI2cdoneMask) != 0
}

type RegisterSartsensctrlType uint32

func (r *RegisterSartsensctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSartsensctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSartsensctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSartsensctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSartsensctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSartsensctrlFieldTsensxpdwaitShift = 0
	RegisterSartsensctrlFieldTsensxpdwaitMask  = 0xfff
)

func (r *RegisterSartsensctrlType) GetTsensxpdwait() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSartsensctrlFieldTsensxpdwaitMask) >> RegisterSartsensctrlFieldTsensxpdwaitShift)
}

func (r *RegisterSartsensctrlType) SetTsensxpdwait(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartsensctrlFieldTsensxpdwaitMask)|(uint32(value)<<RegisterSartsensctrlFieldTsensxpdwaitShift))
}

const (
	RegisterSartsensctrlFieldTsensxpdforceShift = 12
	RegisterSartsensctrlFieldTsensxpdforceMask  = 0x1000
)

func (r *RegisterSartsensctrlType) GetTsensxpdforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSartsensctrlFieldTsensxpdforceMask) != 0
}

func (r *RegisterSartsensctrlType) SetTsensxpdforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSartsensctrlFieldTsensxpdforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSartsensctrlFieldTsensxpdforceMask)
	}
}

const (
	RegisterSartsensctrlFieldTsensclkinvShift = 13
	RegisterSartsensctrlFieldTsensclkinvMask  = 0x2000
)

func (r *RegisterSartsensctrlType) GetTsensclkinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSartsensctrlFieldTsensclkinvMask) != 0
}

func (r *RegisterSartsensctrlType) SetTsensclkinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSartsensctrlFieldTsensclkinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSartsensctrlFieldTsensclkinvMask)
	}
}

const (
	RegisterSartsensctrlFieldTsensclkgatedShift = 14
	RegisterSartsensctrlFieldTsensclkgatedMask  = 0x4000
)

func (r *RegisterSartsensctrlType) GetTsensclkgated() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSartsensctrlFieldTsensclkgatedMask) != 0
}

func (r *RegisterSartsensctrlType) SetTsensclkgated(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSartsensctrlFieldTsensclkgatedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSartsensctrlFieldTsensclkgatedMask)
	}
}

const (
	RegisterSartsensctrlFieldTsensininvShift = 15
	RegisterSartsensctrlFieldTsensininvMask  = 0x8000
)

// GetTsensininv invert temperature sensor data
func (r *RegisterSartsensctrlType) GetTsensininv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSartsensctrlFieldTsensininvMask) != 0
}

// SetTsensininv invert temperature sensor data
func (r *RegisterSartsensctrlType) SetTsensininv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSartsensctrlFieldTsensininvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSartsensctrlFieldTsensininvMask)
	}
}

const (
	RegisterSartsensctrlFieldTsensclkdivShift = 16
	RegisterSartsensctrlFieldTsensclkdivMask  = 0xff0000
)

// GetTsensclkdiv temperature sensor clock divider
func (r *RegisterSartsensctrlType) GetTsensclkdiv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartsensctrlFieldTsensclkdivMask) >> RegisterSartsensctrlFieldTsensclkdivShift)
}

// SetTsensclkdiv temperature sensor clock divider
func (r *RegisterSartsensctrlType) SetTsensclkdiv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartsensctrlFieldTsensclkdivMask)|(uint32(value)<<RegisterSartsensctrlFieldTsensclkdivShift))
}

const (
	RegisterSartsensctrlFieldTsenspowerupShift = 24
	RegisterSartsensctrlFieldTsenspowerupMask  = 0x1000000
)

// GetTsenspowerup temperature sensor power up
func (r *RegisterSartsensctrlType) GetTsenspowerup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSartsensctrlFieldTsenspowerupMask) != 0
}

// SetTsenspowerup temperature sensor power up
func (r *RegisterSartsensctrlType) SetTsenspowerup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSartsensctrlFieldTsenspowerupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSartsensctrlFieldTsenspowerupMask)
	}
}

const (
	RegisterSartsensctrlFieldTsenspowerupforceShift = 25
	RegisterSartsensctrlFieldTsenspowerupforceMask  = 0x2000000
)

// GetTsenspowerupforce 1: dump out & power up controlled by SW 0: by FSM
func (r *RegisterSartsensctrlType) GetTsenspowerupforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSartsensctrlFieldTsenspowerupforceMask) != 0
}

// SetTsenspowerupforce 1: dump out & power up controlled by SW 0: by FSM
func (r *RegisterSartsensctrlType) SetTsenspowerupforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSartsensctrlFieldTsenspowerupforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSartsensctrlFieldTsenspowerupforceMask)
	}
}

const (
	RegisterSartsensctrlFieldTsensdumpoutShift = 26
	RegisterSartsensctrlFieldTsensdumpoutMask  = 0x4000000
)

// GetTsensdumpout temperature sensor dump out only active when reg_tsens_power_up_force = 1
func (r *RegisterSartsensctrlType) GetTsensdumpout() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSartsensctrlFieldTsensdumpoutMask) != 0
}

// SetTsensdumpout temperature sensor dump out only active when reg_tsens_power_up_force = 1
func (r *RegisterSartsensctrlType) SetTsensdumpout(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSartsensctrlFieldTsensdumpoutMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSartsensctrlFieldTsensdumpoutMask)
	}
}

type RegisterSari2cctrlType uint32

func (r *RegisterSari2cctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSari2cctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSari2cctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSari2cctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSari2cctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSari2cctrlFieldSari2cctrlShift = 0
	RegisterSari2cctrlFieldSari2cctrlMask  = 0xfffffff
)

// GetSari2cctrl I2C control data only active when reg_sar_i2c_start_force = 1
func (r *RegisterSari2cctrlType) GetSari2cctrl() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSari2cctrlFieldSari2cctrlMask) >> RegisterSari2cctrlFieldSari2cctrlShift)
}

// SetSari2cctrl I2C control data only active when reg_sar_i2c_start_force = 1
func (r *RegisterSari2cctrlType) SetSari2cctrl(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSari2cctrlFieldSari2cctrlMask)|(uint32(value)<<RegisterSari2cctrlFieldSari2cctrlShift))
}

const (
	RegisterSari2cctrlFieldSari2cstartShift = 28
	RegisterSari2cctrlFieldSari2cstartMask  = 0x10000000
)

// GetSari2cstart start I2C only active when reg_sar_i2c_start_force = 1
func (r *RegisterSari2cctrlType) GetSari2cstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSari2cctrlFieldSari2cstartMask) != 0
}

// SetSari2cstart start I2C only active when reg_sar_i2c_start_force = 1
func (r *RegisterSari2cctrlType) SetSari2cstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSari2cctrlFieldSari2cstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSari2cctrlFieldSari2cstartMask)
	}
}

const (
	RegisterSari2cctrlFieldSari2cstartforceShift = 29
	RegisterSari2cctrlFieldSari2cstartforceMask  = 0x20000000
)

// GetSari2cstartforce 1: I2C started by SW 0: I2C started by FSM
func (r *RegisterSari2cctrlType) GetSari2cstartforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSari2cctrlFieldSari2cstartforceMask) != 0
}

// SetSari2cstartforce 1: I2C started by SW 0: I2C started by FSM
func (r *RegisterSari2cctrlType) SetSari2cstartforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSari2cctrlFieldSari2cstartforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSari2cctrlFieldSari2cstartforceMask)
	}
}

type RegisterSarmeasstart1Type uint32

func (r *RegisterSarmeasstart1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSarmeasstart1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSarmeasstart1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSarmeasstart1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSarmeasstart1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSarmeasstart1FieldMeas1datasarShift = 0
	RegisterSarmeasstart1FieldMeas1datasarMask  = 0xffff
)

// GetMeas1datasar SAR ADC1 data
func (r *RegisterSarmeasstart1Type) GetMeas1datasar() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSarmeasstart1FieldMeas1datasarMask) >> RegisterSarmeasstart1FieldMeas1datasarShift)
}

const (
	RegisterSarmeasstart1FieldMeas1donesarShift = 16
	RegisterSarmeasstart1FieldMeas1donesarMask  = 0x10000
)

// GetMeas1donesar SAR ADC1 conversion done indication
func (r *RegisterSarmeasstart1Type) GetMeas1donesar() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarmeasstart1FieldMeas1donesarMask) != 0
}

const (
	RegisterSarmeasstart1FieldMeas1startsarShift = 17
	RegisterSarmeasstart1FieldMeas1startsarMask  = 0x20000
)

// GetMeas1startsar SAR ADC1 controller (in RTC) starts conversion only active when reg_meas1_start_force = 1
func (r *RegisterSarmeasstart1Type) GetMeas1startsar() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarmeasstart1FieldMeas1startsarMask) != 0
}

// SetMeas1startsar SAR ADC1 controller (in RTC) starts conversion only active when reg_meas1_start_force = 1
func (r *RegisterSarmeasstart1Type) SetMeas1startsar(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarmeasstart1FieldMeas1startsarMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarmeasstart1FieldMeas1startsarMask)
	}
}

const (
	RegisterSarmeasstart1FieldMeas1startforceShift = 18
	RegisterSarmeasstart1FieldMeas1startforceMask  = 0x40000
)

// GetMeas1startforce 1: SAR ADC1 controller (in RTC) is started by SW 0: SAR ADC1 controller is started by ULP-coprocessor
func (r *RegisterSarmeasstart1Type) GetMeas1startforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarmeasstart1FieldMeas1startforceMask) != 0
}

// SetMeas1startforce 1: SAR ADC1 controller (in RTC) is started by SW 0: SAR ADC1 controller is started by ULP-coprocessor
func (r *RegisterSarmeasstart1Type) SetMeas1startforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarmeasstart1FieldMeas1startforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarmeasstart1FieldMeas1startforceMask)
	}
}

const (
	RegisterSarmeasstart1FieldSar1enpadShift = 19
	RegisterSarmeasstart1FieldSar1enpadMask  = 0x7ff80000
)

// GetSar1enpad SAR ADC1 pad enable bitmap only active when reg_sar1_en_pad_force = 1
func (r *RegisterSarmeasstart1Type) GetSar1enpad() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSarmeasstart1FieldSar1enpadMask) >> RegisterSarmeasstart1FieldSar1enpadShift)
}

// SetSar1enpad SAR ADC1 pad enable bitmap only active when reg_sar1_en_pad_force = 1
func (r *RegisterSarmeasstart1Type) SetSar1enpad(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarmeasstart1FieldSar1enpadMask)|(uint32(value)<<RegisterSarmeasstart1FieldSar1enpadShift))
}

const (
	RegisterSarmeasstart1FieldSar1enpadforceShift = 31
	RegisterSarmeasstart1FieldSar1enpadforceMask  = 0x80000000
)

// GetSar1enpadforce 1: SAR ADC1 pad enable bitmap is controlled by SW 0: SAR ADC1 pad enable bitmap is controlled by ULP-coprocessor
func (r *RegisterSarmeasstart1Type) GetSar1enpadforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarmeasstart1FieldSar1enpadforceMask) != 0
}

// SetSar1enpadforce 1: SAR ADC1 pad enable bitmap is controlled by SW 0: SAR ADC1 pad enable bitmap is controlled by ULP-coprocessor
func (r *RegisterSarmeasstart1Type) SetSar1enpadforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarmeasstart1FieldSar1enpadforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarmeasstart1FieldSar1enpadforceMask)
	}
}

type RegisterSartouchctrl1Type uint32

func (r *RegisterSartouchctrl1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSartouchctrl1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSartouchctrl1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSartouchctrl1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSartouchctrl1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSartouchctrl1FieldTouchmeasdelayShift = 0
	RegisterSartouchctrl1FieldTouchmeasdelayMask  = 0xffff
)

// GetTouchmeasdelay the meas length (in 8MHz)
func (r *RegisterSartouchctrl1Type) GetTouchmeasdelay() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchctrl1FieldTouchmeasdelayMask) >> RegisterSartouchctrl1FieldTouchmeasdelayShift)
}

// SetTouchmeasdelay the meas length (in 8MHz)
func (r *RegisterSartouchctrl1Type) SetTouchmeasdelay(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchctrl1FieldTouchmeasdelayMask)|(uint32(value)<<RegisterSartouchctrl1FieldTouchmeasdelayShift))
}

const (
	RegisterSartouchctrl1FieldTouchxpdwaitShift = 16
	RegisterSartouchctrl1FieldTouchxpdwaitMask  = 0xff0000
)

// GetTouchxpdwait the waiting cycles (in 8MHz) between TOUCH_START and TOUCH_XPD
func (r *RegisterSartouchctrl1Type) GetTouchxpdwait() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchctrl1FieldTouchxpdwaitMask) >> RegisterSartouchctrl1FieldTouchxpdwaitShift)
}

// SetTouchxpdwait the waiting cycles (in 8MHz) between TOUCH_START and TOUCH_XPD
func (r *RegisterSartouchctrl1Type) SetTouchxpdwait(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchctrl1FieldTouchxpdwaitMask)|(uint32(value)<<RegisterSartouchctrl1FieldTouchxpdwaitShift))
}

const (
	RegisterSartouchctrl1FieldTouchoutselShift = 24
	RegisterSartouchctrl1FieldTouchoutselMask  = 0x1000000
)

// GetTouchoutsel 1: when the counter is greater then the threshold the touch pad is considered as "touched" 0: when the counter is less than the threshold the touch pad is considered as "touched"
func (r *RegisterSartouchctrl1Type) GetTouchoutsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSartouchctrl1FieldTouchoutselMask) != 0
}

// SetTouchoutsel 1: when the counter is greater then the threshold the touch pad is considered as "touched" 0: when the counter is less than the threshold the touch pad is considered as "touched"
func (r *RegisterSartouchctrl1Type) SetTouchoutsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSartouchctrl1FieldTouchoutselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSartouchctrl1FieldTouchoutselMask)
	}
}

const (
	RegisterSartouchctrl1FieldTouchout1enShift = 25
	RegisterSartouchctrl1FieldTouchout1enMask  = 0x2000000
)

// GetTouchout1en 1: wakeup interrupt is generated if SET1 is "touched" 0: wakeup interrupt is generated only if SET1 & SET2 is both "touched"
func (r *RegisterSartouchctrl1Type) GetTouchout1en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSartouchctrl1FieldTouchout1enMask) != 0
}

// SetTouchout1en 1: wakeup interrupt is generated if SET1 is "touched" 0: wakeup interrupt is generated only if SET1 & SET2 is both "touched"
func (r *RegisterSartouchctrl1Type) SetTouchout1en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSartouchctrl1FieldTouchout1enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSartouchctrl1FieldTouchout1enMask)
	}
}

const (
	RegisterSartouchctrl1FieldXpdhallforceShift = 26
	RegisterSartouchctrl1FieldXpdhallforceMask  = 0x4000000
)

// GetXpdhallforce 1: XPD HALL is controlled by SW. 0: XPD HALL is controlled by FSM in ULP-coprocessor
func (r *RegisterSartouchctrl1Type) GetXpdhallforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSartouchctrl1FieldXpdhallforceMask) != 0
}

// SetXpdhallforce 1: XPD HALL is controlled by SW. 0: XPD HALL is controlled by FSM in ULP-coprocessor
func (r *RegisterSartouchctrl1Type) SetXpdhallforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSartouchctrl1FieldXpdhallforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSartouchctrl1FieldXpdhallforceMask)
	}
}

const (
	RegisterSartouchctrl1FieldHallphaseforceShift = 27
	RegisterSartouchctrl1FieldHallphaseforceMask  = 0x8000000
)

// GetHallphaseforce 1: HALL PHASE is controlled by SW 0: HALL PHASE is controlled by FSM in ULP-coprocessor
func (r *RegisterSartouchctrl1Type) GetHallphaseforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSartouchctrl1FieldHallphaseforceMask) != 0
}

// SetHallphaseforce 1: HALL PHASE is controlled by SW 0: HALL PHASE is controlled by FSM in ULP-coprocessor
func (r *RegisterSartouchctrl1Type) SetHallphaseforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSartouchctrl1FieldHallphaseforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSartouchctrl1FieldHallphaseforceMask)
	}
}

type RegisterSartouchthres1Type uint32

func (r *RegisterSartouchthres1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSartouchthres1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSartouchthres1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSartouchthres1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSartouchthres1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSartouchthres1FieldTouchoutth1Shift = 0
	RegisterSartouchthres1FieldTouchoutth1Mask  = 0xffff
)

// GetTouchoutth1 the threshold for touch pad 1
func (r *RegisterSartouchthres1Type) GetTouchoutth1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchthres1FieldTouchoutth1Mask) >> RegisterSartouchthres1FieldTouchoutth1Shift)
}

// SetTouchoutth1 the threshold for touch pad 1
func (r *RegisterSartouchthres1Type) SetTouchoutth1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchthres1FieldTouchoutth1Mask)|(uint32(value)<<RegisterSartouchthres1FieldTouchoutth1Shift))
}

const (
	RegisterSartouchthres1FieldTouchoutth0Shift = 16
	RegisterSartouchthres1FieldTouchoutth0Mask  = 0xffff0000
)

// GetTouchoutth0 the threshold for touch pad 0
func (r *RegisterSartouchthres1Type) GetTouchoutth0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchthres1FieldTouchoutth0Mask) >> RegisterSartouchthres1FieldTouchoutth0Shift)
}

// SetTouchoutth0 the threshold for touch pad 0
func (r *RegisterSartouchthres1Type) SetTouchoutth0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchthres1FieldTouchoutth0Mask)|(uint32(value)<<RegisterSartouchthres1FieldTouchoutth0Shift))
}

type RegisterSartouchthres2Type uint32

func (r *RegisterSartouchthres2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSartouchthres2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSartouchthres2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSartouchthres2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSartouchthres2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSartouchthres2FieldTouchoutth3Shift = 0
	RegisterSartouchthres2FieldTouchoutth3Mask  = 0xffff
)

// GetTouchoutth3 the threshold for touch pad 3
func (r *RegisterSartouchthres2Type) GetTouchoutth3() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchthres2FieldTouchoutth3Mask) >> RegisterSartouchthres2FieldTouchoutth3Shift)
}

// SetTouchoutth3 the threshold for touch pad 3
func (r *RegisterSartouchthres2Type) SetTouchoutth3(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchthres2FieldTouchoutth3Mask)|(uint32(value)<<RegisterSartouchthres2FieldTouchoutth3Shift))
}

const (
	RegisterSartouchthres2FieldTouchoutth2Shift = 16
	RegisterSartouchthres2FieldTouchoutth2Mask  = 0xffff0000
)

// GetTouchoutth2 the threshold for touch pad 2
func (r *RegisterSartouchthres2Type) GetTouchoutth2() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchthres2FieldTouchoutth2Mask) >> RegisterSartouchthres2FieldTouchoutth2Shift)
}

// SetTouchoutth2 the threshold for touch pad 2
func (r *RegisterSartouchthres2Type) SetTouchoutth2(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchthres2FieldTouchoutth2Mask)|(uint32(value)<<RegisterSartouchthres2FieldTouchoutth2Shift))
}

type RegisterSartouchthres3Type uint32

func (r *RegisterSartouchthres3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSartouchthres3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSartouchthres3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSartouchthres3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSartouchthres3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSartouchthres3FieldTouchoutth5Shift = 0
	RegisterSartouchthres3FieldTouchoutth5Mask  = 0xffff
)

// GetTouchoutth5 the threshold for touch pad 5
func (r *RegisterSartouchthres3Type) GetTouchoutth5() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchthres3FieldTouchoutth5Mask) >> RegisterSartouchthres3FieldTouchoutth5Shift)
}

// SetTouchoutth5 the threshold for touch pad 5
func (r *RegisterSartouchthres3Type) SetTouchoutth5(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchthres3FieldTouchoutth5Mask)|(uint32(value)<<RegisterSartouchthres3FieldTouchoutth5Shift))
}

const (
	RegisterSartouchthres3FieldTouchoutth4Shift = 16
	RegisterSartouchthres3FieldTouchoutth4Mask  = 0xffff0000
)

// GetTouchoutth4 the threshold for touch pad 4
func (r *RegisterSartouchthres3Type) GetTouchoutth4() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchthres3FieldTouchoutth4Mask) >> RegisterSartouchthres3FieldTouchoutth4Shift)
}

// SetTouchoutth4 the threshold for touch pad 4
func (r *RegisterSartouchthres3Type) SetTouchoutth4(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchthres3FieldTouchoutth4Mask)|(uint32(value)<<RegisterSartouchthres3FieldTouchoutth4Shift))
}

type RegisterSartouchthres4Type uint32

func (r *RegisterSartouchthres4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSartouchthres4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSartouchthres4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSartouchthres4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSartouchthres4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSartouchthres4FieldTouchoutth7Shift = 0
	RegisterSartouchthres4FieldTouchoutth7Mask  = 0xffff
)

// GetTouchoutth7 the threshold for touch pad 7
func (r *RegisterSartouchthres4Type) GetTouchoutth7() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchthres4FieldTouchoutth7Mask) >> RegisterSartouchthres4FieldTouchoutth7Shift)
}

// SetTouchoutth7 the threshold for touch pad 7
func (r *RegisterSartouchthres4Type) SetTouchoutth7(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchthres4FieldTouchoutth7Mask)|(uint32(value)<<RegisterSartouchthres4FieldTouchoutth7Shift))
}

const (
	RegisterSartouchthres4FieldTouchoutth6Shift = 16
	RegisterSartouchthres4FieldTouchoutth6Mask  = 0xffff0000
)

// GetTouchoutth6 the threshold for touch pad 6
func (r *RegisterSartouchthres4Type) GetTouchoutth6() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchthres4FieldTouchoutth6Mask) >> RegisterSartouchthres4FieldTouchoutth6Shift)
}

// SetTouchoutth6 the threshold for touch pad 6
func (r *RegisterSartouchthres4Type) SetTouchoutth6(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchthres4FieldTouchoutth6Mask)|(uint32(value)<<RegisterSartouchthres4FieldTouchoutth6Shift))
}

type RegisterSartouchthres5Type uint32

func (r *RegisterSartouchthres5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSartouchthres5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSartouchthres5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSartouchthres5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSartouchthres5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSartouchthres5FieldTouchoutth9Shift = 0
	RegisterSartouchthres5FieldTouchoutth9Mask  = 0xffff
)

// GetTouchoutth9 the threshold for touch pad 9
func (r *RegisterSartouchthres5Type) GetTouchoutth9() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchthres5FieldTouchoutth9Mask) >> RegisterSartouchthres5FieldTouchoutth9Shift)
}

// SetTouchoutth9 the threshold for touch pad 9
func (r *RegisterSartouchthres5Type) SetTouchoutth9(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchthres5FieldTouchoutth9Mask)|(uint32(value)<<RegisterSartouchthres5FieldTouchoutth9Shift))
}

const (
	RegisterSartouchthres5FieldTouchoutth8Shift = 16
	RegisterSartouchthres5FieldTouchoutth8Mask  = 0xffff0000
)

// GetTouchoutth8 the threshold for touch pad 8
func (r *RegisterSartouchthres5Type) GetTouchoutth8() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchthres5FieldTouchoutth8Mask) >> RegisterSartouchthres5FieldTouchoutth8Shift)
}

// SetTouchoutth8 the threshold for touch pad 8
func (r *RegisterSartouchthres5Type) SetTouchoutth8(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchthres5FieldTouchoutth8Mask)|(uint32(value)<<RegisterSartouchthres5FieldTouchoutth8Shift))
}

type RegisterSartouchout1Type uint32

func (r *RegisterSartouchout1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSartouchout1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSartouchout1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSartouchout1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSartouchout1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSartouchout1FieldTouchmeasout1Shift = 0
	RegisterSartouchout1FieldTouchmeasout1Mask  = 0xffff
)

// GetTouchmeasout1 the counter for touch pad 1
func (r *RegisterSartouchout1Type) GetTouchmeasout1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchout1FieldTouchmeasout1Mask) >> RegisterSartouchout1FieldTouchmeasout1Shift)
}

const (
	RegisterSartouchout1FieldTouchmeasout0Shift = 16
	RegisterSartouchout1FieldTouchmeasout0Mask  = 0xffff0000
)

// GetTouchmeasout0 the counter for touch pad 0
func (r *RegisterSartouchout1Type) GetTouchmeasout0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchout1FieldTouchmeasout0Mask) >> RegisterSartouchout1FieldTouchmeasout0Shift)
}

type RegisterSartouchout2Type uint32

func (r *RegisterSartouchout2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSartouchout2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSartouchout2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSartouchout2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSartouchout2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSartouchout2FieldTouchmeasout3Shift = 0
	RegisterSartouchout2FieldTouchmeasout3Mask  = 0xffff
)

// GetTouchmeasout3 the counter for touch pad 3
func (r *RegisterSartouchout2Type) GetTouchmeasout3() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchout2FieldTouchmeasout3Mask) >> RegisterSartouchout2FieldTouchmeasout3Shift)
}

const (
	RegisterSartouchout2FieldTouchmeasout2Shift = 16
	RegisterSartouchout2FieldTouchmeasout2Mask  = 0xffff0000
)

// GetTouchmeasout2 the counter for touch pad 2
func (r *RegisterSartouchout2Type) GetTouchmeasout2() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchout2FieldTouchmeasout2Mask) >> RegisterSartouchout2FieldTouchmeasout2Shift)
}

type RegisterSartouchout3Type uint32

func (r *RegisterSartouchout3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSartouchout3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSartouchout3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSartouchout3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSartouchout3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSartouchout3FieldTouchmeasout5Shift = 0
	RegisterSartouchout3FieldTouchmeasout5Mask  = 0xffff
)

// GetTouchmeasout5 the counter for touch pad 5
func (r *RegisterSartouchout3Type) GetTouchmeasout5() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchout3FieldTouchmeasout5Mask) >> RegisterSartouchout3FieldTouchmeasout5Shift)
}

const (
	RegisterSartouchout3FieldTouchmeasout4Shift = 16
	RegisterSartouchout3FieldTouchmeasout4Mask  = 0xffff0000
)

// GetTouchmeasout4 the counter for touch pad 4
func (r *RegisterSartouchout3Type) GetTouchmeasout4() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchout3FieldTouchmeasout4Mask) >> RegisterSartouchout3FieldTouchmeasout4Shift)
}

type RegisterSartouchout4Type uint32

func (r *RegisterSartouchout4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSartouchout4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSartouchout4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSartouchout4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSartouchout4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSartouchout4FieldTouchmeasout7Shift = 0
	RegisterSartouchout4FieldTouchmeasout7Mask  = 0xffff
)

// GetTouchmeasout7 the counter for touch pad 7
func (r *RegisterSartouchout4Type) GetTouchmeasout7() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchout4FieldTouchmeasout7Mask) >> RegisterSartouchout4FieldTouchmeasout7Shift)
}

const (
	RegisterSartouchout4FieldTouchmeasout6Shift = 16
	RegisterSartouchout4FieldTouchmeasout6Mask  = 0xffff0000
)

// GetTouchmeasout6 the counter for touch pad 6
func (r *RegisterSartouchout4Type) GetTouchmeasout6() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchout4FieldTouchmeasout6Mask) >> RegisterSartouchout4FieldTouchmeasout6Shift)
}

type RegisterSartouchout5Type uint32

func (r *RegisterSartouchout5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSartouchout5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSartouchout5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSartouchout5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSartouchout5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSartouchout5FieldTouchmeasout9Shift = 0
	RegisterSartouchout5FieldTouchmeasout9Mask  = 0xffff
)

// GetTouchmeasout9 the counter for touch pad 9
func (r *RegisterSartouchout5Type) GetTouchmeasout9() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchout5FieldTouchmeasout9Mask) >> RegisterSartouchout5FieldTouchmeasout9Shift)
}

const (
	RegisterSartouchout5FieldTouchmeasout8Shift = 16
	RegisterSartouchout5FieldTouchmeasout8Mask  = 0xffff0000
)

// GetTouchmeasout8 the counter for touch pad 8
func (r *RegisterSartouchout5Type) GetTouchmeasout8() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchout5FieldTouchmeasout8Mask) >> RegisterSartouchout5FieldTouchmeasout8Shift)
}

type RegisterSartouchctrl2Type uint32

func (r *RegisterSartouchctrl2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSartouchctrl2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSartouchctrl2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSartouchctrl2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSartouchctrl2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSartouchctrl2FieldTouchmeasenShift = 0
	RegisterSartouchctrl2FieldTouchmeasenMask  = 0x3ff
)

// GetTouchmeasen 10-bit register to indicate which pads are "touched"
func (r *RegisterSartouchctrl2Type) GetTouchmeasen() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchctrl2FieldTouchmeasenMask) >> RegisterSartouchctrl2FieldTouchmeasenShift)
}

const (
	RegisterSartouchctrl2FieldTouchmeasdoneShift = 10
	RegisterSartouchctrl2FieldTouchmeasdoneMask  = 0x400
)

// GetTouchmeasdone fsm set 1 to indicate touch touch meas is done
func (r *RegisterSartouchctrl2Type) GetTouchmeasdone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSartouchctrl2FieldTouchmeasdoneMask) != 0
}

const (
	RegisterSartouchctrl2FieldTouchstartfsmenShift = 11
	RegisterSartouchctrl2FieldTouchstartfsmenMask  = 0x800
)

// GetTouchstartfsmen 1: TOUCH_START & TOUCH_XPD is controlled by touch fsm 0: TOUCH_START & TOUCH_XPD is controlled by registers
func (r *RegisterSartouchctrl2Type) GetTouchstartfsmen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSartouchctrl2FieldTouchstartfsmenMask) != 0
}

// SetTouchstartfsmen 1: TOUCH_START & TOUCH_XPD is controlled by touch fsm 0: TOUCH_START & TOUCH_XPD is controlled by registers
func (r *RegisterSartouchctrl2Type) SetTouchstartfsmen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSartouchctrl2FieldTouchstartfsmenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSartouchctrl2FieldTouchstartfsmenMask)
	}
}

const (
	RegisterSartouchctrl2FieldTouchstartenShift = 12
	RegisterSartouchctrl2FieldTouchstartenMask  = 0x1000
)

// GetTouchstarten 1: start touch fsm valid when reg_touch_start_force is set
func (r *RegisterSartouchctrl2Type) GetTouchstarten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSartouchctrl2FieldTouchstartenMask) != 0
}

// SetTouchstarten 1: start touch fsm valid when reg_touch_start_force is set
func (r *RegisterSartouchctrl2Type) SetTouchstarten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSartouchctrl2FieldTouchstartenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSartouchctrl2FieldTouchstartenMask)
	}
}

const (
	RegisterSartouchctrl2FieldTouchstartforceShift = 13
	RegisterSartouchctrl2FieldTouchstartforceMask  = 0x2000
)

// GetTouchstartforce 1: to start touch fsm by SW 0: to start touch fsm by timer
func (r *RegisterSartouchctrl2Type) GetTouchstartforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSartouchctrl2FieldTouchstartforceMask) != 0
}

// SetTouchstartforce 1: to start touch fsm by SW 0: to start touch fsm by timer
func (r *RegisterSartouchctrl2Type) SetTouchstartforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSartouchctrl2FieldTouchstartforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSartouchctrl2FieldTouchstartforceMask)
	}
}

const (
	RegisterSartouchctrl2FieldTouchsleepcyclesShift = 14
	RegisterSartouchctrl2FieldTouchsleepcyclesMask  = 0x3fffc000
)

// GetTouchsleepcycles sleep cycles for timer
func (r *RegisterSartouchctrl2Type) GetTouchsleepcycles() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchctrl2FieldTouchsleepcyclesMask) >> RegisterSartouchctrl2FieldTouchsleepcyclesShift)
}

// SetTouchsleepcycles sleep cycles for timer
func (r *RegisterSartouchctrl2Type) SetTouchsleepcycles(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchctrl2FieldTouchsleepcyclesMask)|(uint32(value)<<RegisterSartouchctrl2FieldTouchsleepcyclesShift))
}

const (
	RegisterSartouchctrl2FieldTouchmeasenclrShift = 30
	RegisterSartouchctrl2FieldTouchmeasenclrMask  = 0x40000000
)

// SetTouchmeasenclr to clear reg_touch_meas_en
func (r *RegisterSartouchctrl2Type) SetTouchmeasenclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSartouchctrl2FieldTouchmeasenclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSartouchctrl2FieldTouchmeasenclrMask)
	}
}

type RegisterSartouchenableType uint32

func (r *RegisterSartouchenableType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSartouchenableType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSartouchenableType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSartouchenableType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSartouchenableType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSartouchenableFieldTouchpadworkenShift = 0
	RegisterSartouchenableFieldTouchpadworkenMask  = 0x3ff
)

// GetTouchpadworken Bitmap defining the working set during the measurement.
func (r *RegisterSartouchenableType) GetTouchpadworken() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchenableFieldTouchpadworkenMask) >> RegisterSartouchenableFieldTouchpadworkenShift)
}

// SetTouchpadworken Bitmap defining the working set during the measurement.
func (r *RegisterSartouchenableType) SetTouchpadworken(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchenableFieldTouchpadworkenMask)|(uint32(value)<<RegisterSartouchenableFieldTouchpadworkenShift))
}

const (
	RegisterSartouchenableFieldTouchpadouten2Shift = 10
	RegisterSartouchenableFieldTouchpadouten2Mask  = 0xffc00
)

// GetTouchpadouten2 Bitmap defining SET2 for generating wakeup interrupt. SET2 is "touched" only if at least one of touch pad in SET2 is "touched".
func (r *RegisterSartouchenableType) GetTouchpadouten2() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchenableFieldTouchpadouten2Mask) >> RegisterSartouchenableFieldTouchpadouten2Shift)
}

// SetTouchpadouten2 Bitmap defining SET2 for generating wakeup interrupt. SET2 is "touched" only if at least one of touch pad in SET2 is "touched".
func (r *RegisterSartouchenableType) SetTouchpadouten2(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchenableFieldTouchpadouten2Mask)|(uint32(value)<<RegisterSartouchenableFieldTouchpadouten2Shift))
}

const (
	RegisterSartouchenableFieldTouchpadouten1Shift = 20
	RegisterSartouchenableFieldTouchpadouten1Mask  = 0x3ff00000
)

// GetTouchpadouten1 Bitmap defining SET1 for generating wakeup interrupt. SET1 is "touched" only if at least one of touch pad in SET1 is "touched".
func (r *RegisterSartouchenableType) GetTouchpadouten1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSartouchenableFieldTouchpadouten1Mask) >> RegisterSartouchenableFieldTouchpadouten1Shift)
}

// SetTouchpadouten1 Bitmap defining SET1 for generating wakeup interrupt. SET1 is "touched" only if at least one of touch pad in SET1 is "touched".
func (r *RegisterSartouchenableType) SetTouchpadouten1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSartouchenableFieldTouchpadouten1Mask)|(uint32(value)<<RegisterSartouchenableFieldTouchpadouten1Shift))
}

type RegisterSarreadctrl2Type uint32

func (r *RegisterSarreadctrl2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSarreadctrl2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSarreadctrl2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSarreadctrl2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSarreadctrl2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSarreadctrl2FieldSar2clkdivShift = 0
	RegisterSarreadctrl2FieldSar2clkdivMask  = 0xff
)

// GetSar2clkdiv clock divider
func (r *RegisterSarreadctrl2Type) GetSar2clkdiv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarreadctrl2FieldSar2clkdivMask) >> RegisterSarreadctrl2FieldSar2clkdivShift)
}

// SetSar2clkdiv clock divider
func (r *RegisterSarreadctrl2Type) SetSar2clkdiv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarreadctrl2FieldSar2clkdivMask)|(uint32(value)<<RegisterSarreadctrl2FieldSar2clkdivShift))
}

const (
	RegisterSarreadctrl2FieldSar2samplecycleShift = 8
	RegisterSarreadctrl2FieldSar2samplecycleMask  = 0xff00
)

// GetSar2samplecycle sample cycles for SAR ADC2
func (r *RegisterSarreadctrl2Type) GetSar2samplecycle() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarreadctrl2FieldSar2samplecycleMask) >> RegisterSarreadctrl2FieldSar2samplecycleShift)
}

// SetSar2samplecycle sample cycles for SAR ADC2
func (r *RegisterSarreadctrl2Type) SetSar2samplecycle(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarreadctrl2FieldSar2samplecycleMask)|(uint32(value)<<RegisterSarreadctrl2FieldSar2samplecycleShift))
}

const (
	RegisterSarreadctrl2FieldSar2samplebitShift = 16
	RegisterSarreadctrl2FieldSar2samplebitMask  = 0x30000
)

// GetSar2samplebit 00: for 9-bit width 01: for 10-bit width 10: for 11-bit width 11: for 12-bit width
func (r *RegisterSarreadctrl2Type) GetSar2samplebit() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarreadctrl2FieldSar2samplebitMask) >> RegisterSarreadctrl2FieldSar2samplebitShift)
}

// SetSar2samplebit 00: for 9-bit width 01: for 10-bit width 10: for 11-bit width 11: for 12-bit width
func (r *RegisterSarreadctrl2Type) SetSar2samplebit(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarreadctrl2FieldSar2samplebitMask)|(uint32(value)<<RegisterSarreadctrl2FieldSar2samplebitShift))
}

const (
	RegisterSarreadctrl2FieldSar2clkgatedShift = 18
	RegisterSarreadctrl2FieldSar2clkgatedMask  = 0x40000
)

func (r *RegisterSarreadctrl2Type) GetSar2clkgated() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarreadctrl2FieldSar2clkgatedMask) != 0
}

func (r *RegisterSarreadctrl2Type) SetSar2clkgated(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarreadctrl2FieldSar2clkgatedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarreadctrl2FieldSar2clkgatedMask)
	}
}

const (
	RegisterSarreadctrl2FieldSar2samplenumShift = 19
	RegisterSarreadctrl2FieldSar2samplenumMask  = 0x7f80000
)

func (r *RegisterSarreadctrl2Type) GetSar2samplenum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarreadctrl2FieldSar2samplenumMask) >> RegisterSarreadctrl2FieldSar2samplenumShift)
}

func (r *RegisterSarreadctrl2Type) SetSar2samplenum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarreadctrl2FieldSar2samplenumMask)|(uint32(value)<<RegisterSarreadctrl2FieldSar2samplenumShift))
}

const (
	RegisterSarreadctrl2FieldSar2pwdetforceShift = 27
	RegisterSarreadctrl2FieldSar2pwdetforceMask  = 0x8000000
)

func (r *RegisterSarreadctrl2Type) GetSar2pwdetforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarreadctrl2FieldSar2pwdetforceMask) != 0
}

func (r *RegisterSarreadctrl2Type) SetSar2pwdetforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarreadctrl2FieldSar2pwdetforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarreadctrl2FieldSar2pwdetforceMask)
	}
}

const (
	RegisterSarreadctrl2FieldSar2digforceShift = 28
	RegisterSarreadctrl2FieldSar2digforceMask  = 0x10000000
)

// GetSar2digforce 1: SAR ADC2 controlled by DIG ADC2 CTRL or PWDET CTRL 0: SAR ADC2 controlled by RTC ADC2 CTRL
func (r *RegisterSarreadctrl2Type) GetSar2digforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarreadctrl2FieldSar2digforceMask) != 0
}

// SetSar2digforce 1: SAR ADC2 controlled by DIG ADC2 CTRL or PWDET CTRL 0: SAR ADC2 controlled by RTC ADC2 CTRL
func (r *RegisterSarreadctrl2Type) SetSar2digforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarreadctrl2FieldSar2digforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarreadctrl2FieldSar2digforceMask)
	}
}

const (
	RegisterSarreadctrl2FieldSar2datainvShift = 29
	RegisterSarreadctrl2FieldSar2datainvMask  = 0x20000000
)

// GetSar2datainv Invert SAR ADC2 data
func (r *RegisterSarreadctrl2Type) GetSar2datainv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarreadctrl2FieldSar2datainvMask) != 0
}

// SetSar2datainv Invert SAR ADC2 data
func (r *RegisterSarreadctrl2Type) SetSar2datainv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarreadctrl2FieldSar2datainvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarreadctrl2FieldSar2datainvMask)
	}
}

type RegisterSarmeasstart2Type uint32

func (r *RegisterSarmeasstart2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSarmeasstart2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSarmeasstart2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSarmeasstart2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSarmeasstart2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSarmeasstart2FieldMeas2datasarShift = 0
	RegisterSarmeasstart2FieldMeas2datasarMask  = 0xffff
)

// GetMeas2datasar SAR ADC2 data
func (r *RegisterSarmeasstart2Type) GetMeas2datasar() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSarmeasstart2FieldMeas2datasarMask) >> RegisterSarmeasstart2FieldMeas2datasarShift)
}

const (
	RegisterSarmeasstart2FieldMeas2donesarShift = 16
	RegisterSarmeasstart2FieldMeas2donesarMask  = 0x10000
)

// GetMeas2donesar SAR ADC2 conversion done indication
func (r *RegisterSarmeasstart2Type) GetMeas2donesar() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarmeasstart2FieldMeas2donesarMask) != 0
}

const (
	RegisterSarmeasstart2FieldMeas2startsarShift = 17
	RegisterSarmeasstart2FieldMeas2startsarMask  = 0x20000
)

// GetMeas2startsar SAR ADC2 controller (in RTC) starts conversion only active when reg_meas2_start_force = 1
func (r *RegisterSarmeasstart2Type) GetMeas2startsar() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarmeasstart2FieldMeas2startsarMask) != 0
}

// SetMeas2startsar SAR ADC2 controller (in RTC) starts conversion only active when reg_meas2_start_force = 1
func (r *RegisterSarmeasstart2Type) SetMeas2startsar(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarmeasstart2FieldMeas2startsarMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarmeasstart2FieldMeas2startsarMask)
	}
}

const (
	RegisterSarmeasstart2FieldMeas2startforceShift = 18
	RegisterSarmeasstart2FieldMeas2startforceMask  = 0x40000
)

// GetMeas2startforce 1: SAR ADC2 controller (in RTC) is started by SW 0: SAR ADC2 controller is started by ULP-coprocessor
func (r *RegisterSarmeasstart2Type) GetMeas2startforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarmeasstart2FieldMeas2startforceMask) != 0
}

// SetMeas2startforce 1: SAR ADC2 controller (in RTC) is started by SW 0: SAR ADC2 controller is started by ULP-coprocessor
func (r *RegisterSarmeasstart2Type) SetMeas2startforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarmeasstart2FieldMeas2startforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarmeasstart2FieldMeas2startforceMask)
	}
}

const (
	RegisterSarmeasstart2FieldSar2enpadShift = 19
	RegisterSarmeasstart2FieldSar2enpadMask  = 0x7ff80000
)

// GetSar2enpad SAR ADC2 pad enable bitmap only active when reg_sar2_en_pad_force = 1
func (r *RegisterSarmeasstart2Type) GetSar2enpad() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSarmeasstart2FieldSar2enpadMask) >> RegisterSarmeasstart2FieldSar2enpadShift)
}

// SetSar2enpad SAR ADC2 pad enable bitmap only active when reg_sar2_en_pad_force = 1
func (r *RegisterSarmeasstart2Type) SetSar2enpad(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarmeasstart2FieldSar2enpadMask)|(uint32(value)<<RegisterSarmeasstart2FieldSar2enpadShift))
}

const (
	RegisterSarmeasstart2FieldSar2enpadforceShift = 31
	RegisterSarmeasstart2FieldSar2enpadforceMask  = 0x80000000
)

// GetSar2enpadforce 1: SAR ADC2 pad enable bitmap is controlled by SW 0: SAR ADC2 pad enable bitmap is controlled by ULP-coprocessor
func (r *RegisterSarmeasstart2Type) GetSar2enpadforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarmeasstart2FieldSar2enpadforceMask) != 0
}

// SetSar2enpadforce 1: SAR ADC2 pad enable bitmap is controlled by SW 0: SAR ADC2 pad enable bitmap is controlled by ULP-coprocessor
func (r *RegisterSarmeasstart2Type) SetSar2enpadforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarmeasstart2FieldSar2enpadforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarmeasstart2FieldSar2enpadforceMask)
	}
}

type RegisterSardacctrl1Type uint32

func (r *RegisterSardacctrl1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSardacctrl1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSardacctrl1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSardacctrl1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSardacctrl1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSardacctrl1FieldSwfstepShift = 0
	RegisterSardacctrl1FieldSwfstepMask  = 0xffff
)

// GetSwfstep frequency step for CW generator can be used to adjust the frequency
func (r *RegisterSardacctrl1Type) GetSwfstep() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSardacctrl1FieldSwfstepMask) >> RegisterSardacctrl1FieldSwfstepShift)
}

// SetSwfstep frequency step for CW generator can be used to adjust the frequency
func (r *RegisterSardacctrl1Type) SetSwfstep(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSardacctrl1FieldSwfstepMask)|(uint32(value)<<RegisterSardacctrl1FieldSwfstepShift))
}

const (
	RegisterSardacctrl1FieldSwtoneenShift = 16
	RegisterSardacctrl1FieldSwtoneenMask  = 0x10000
)

// GetSwtoneen 1: enable CW generator 0: disable CW generator
func (r *RegisterSardacctrl1Type) GetSwtoneen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSardacctrl1FieldSwtoneenMask) != 0
}

// SetSwtoneen 1: enable CW generator 0: disable CW generator
func (r *RegisterSardacctrl1Type) SetSwtoneen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSardacctrl1FieldSwtoneenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSardacctrl1FieldSwtoneenMask)
	}
}

const (
	RegisterSardacctrl1FieldDebugbitselShift = 17
	RegisterSardacctrl1FieldDebugbitselMask  = 0x3e0000
)

func (r *RegisterSardacctrl1Type) GetDebugbitsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSardacctrl1FieldDebugbitselMask) >> RegisterSardacctrl1FieldDebugbitselShift)
}

func (r *RegisterSardacctrl1Type) SetDebugbitsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSardacctrl1FieldDebugbitselMask)|(uint32(value)<<RegisterSardacctrl1FieldDebugbitselShift))
}

const (
	RegisterSardacctrl1FieldDacdigforceShift = 22
	RegisterSardacctrl1FieldDacdigforceMask  = 0x400000
)

// GetDacdigforce 1: DAC1 & DAC2 use DMA 0: DAC1 & DAC2 do not use DMA
func (r *RegisterSardacctrl1Type) GetDacdigforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSardacctrl1FieldDacdigforceMask) != 0
}

// SetDacdigforce 1: DAC1 & DAC2 use DMA 0: DAC1 & DAC2 do not use DMA
func (r *RegisterSardacctrl1Type) SetDacdigforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSardacctrl1FieldDacdigforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSardacctrl1FieldDacdigforceMask)
	}
}

const (
	RegisterSardacctrl1FieldDacclkforcelowShift = 23
	RegisterSardacctrl1FieldDacclkforcelowMask  = 0x800000
)

// GetDacclkforcelow 1: force PDAC_CLK to low
func (r *RegisterSardacctrl1Type) GetDacclkforcelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSardacctrl1FieldDacclkforcelowMask) != 0
}

// SetDacclkforcelow 1: force PDAC_CLK to low
func (r *RegisterSardacctrl1Type) SetDacclkforcelow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSardacctrl1FieldDacclkforcelowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSardacctrl1FieldDacclkforcelowMask)
	}
}

const (
	RegisterSardacctrl1FieldDacclkforcehighShift = 24
	RegisterSardacctrl1FieldDacclkforcehighMask  = 0x1000000
)

// GetDacclkforcehigh 1: force PDAC_CLK to high
func (r *RegisterSardacctrl1Type) GetDacclkforcehigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSardacctrl1FieldDacclkforcehighMask) != 0
}

// SetDacclkforcehigh 1: force PDAC_CLK to high
func (r *RegisterSardacctrl1Type) SetDacclkforcehigh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSardacctrl1FieldDacclkforcehighMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSardacctrl1FieldDacclkforcehighMask)
	}
}

const (
	RegisterSardacctrl1FieldDacclkinvShift = 25
	RegisterSardacctrl1FieldDacclkinvMask  = 0x2000000
)

// GetDacclkinv 1: invert PDAC_CLK
func (r *RegisterSardacctrl1Type) GetDacclkinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSardacctrl1FieldDacclkinvMask) != 0
}

// SetDacclkinv 1: invert PDAC_CLK
func (r *RegisterSardacctrl1Type) SetDacclkinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSardacctrl1FieldDacclkinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSardacctrl1FieldDacclkinvMask)
	}
}

type RegisterSardacctrl2Type uint32

func (r *RegisterSardacctrl2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSardacctrl2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSardacctrl2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSardacctrl2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSardacctrl2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSardacctrl2FieldDacdc1Shift = 0
	RegisterSardacctrl2FieldDacdc1Mask  = 0xff
)

// GetDacdc1 DC offset for DAC1 CW generator
func (r *RegisterSardacctrl2Type) GetDacdc1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSardacctrl2FieldDacdc1Mask) >> RegisterSardacctrl2FieldDacdc1Shift)
}

// SetDacdc1 DC offset for DAC1 CW generator
func (r *RegisterSardacctrl2Type) SetDacdc1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSardacctrl2FieldDacdc1Mask)|(uint32(value)<<RegisterSardacctrl2FieldDacdc1Shift))
}

const (
	RegisterSardacctrl2FieldDacdc2Shift = 8
	RegisterSardacctrl2FieldDacdc2Mask  = 0xff00
)

// GetDacdc2 DC offset for DAC2 CW generator
func (r *RegisterSardacctrl2Type) GetDacdc2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSardacctrl2FieldDacdc2Mask) >> RegisterSardacctrl2FieldDacdc2Shift)
}

// SetDacdc2 DC offset for DAC2 CW generator
func (r *RegisterSardacctrl2Type) SetDacdc2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSardacctrl2FieldDacdc2Mask)|(uint32(value)<<RegisterSardacctrl2FieldDacdc2Shift))
}

const (
	RegisterSardacctrl2FieldDacscale1Shift = 16
	RegisterSardacctrl2FieldDacscale1Mask  = 0x30000
)

// GetDacscale1 00: no scale 01: scale to 1/2 10: scale to 1/4 scale to 1/8
func (r *RegisterSardacctrl2Type) GetDacscale1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSardacctrl2FieldDacscale1Mask) >> RegisterSardacctrl2FieldDacscale1Shift)
}

// SetDacscale1 00: no scale 01: scale to 1/2 10: scale to 1/4 scale to 1/8
func (r *RegisterSardacctrl2Type) SetDacscale1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSardacctrl2FieldDacscale1Mask)|(uint32(value)<<RegisterSardacctrl2FieldDacscale1Shift))
}

const (
	RegisterSardacctrl2FieldDacscale2Shift = 18
	RegisterSardacctrl2FieldDacscale2Mask  = 0xc0000
)

// GetDacscale2 00: no scale 01: scale to 1/2 10: scale to 1/4 scale to 1/8
func (r *RegisterSardacctrl2Type) GetDacscale2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSardacctrl2FieldDacscale2Mask) >> RegisterSardacctrl2FieldDacscale2Shift)
}

// SetDacscale2 00: no scale 01: scale to 1/2 10: scale to 1/4 scale to 1/8
func (r *RegisterSardacctrl2Type) SetDacscale2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSardacctrl2FieldDacscale2Mask)|(uint32(value)<<RegisterSardacctrl2FieldDacscale2Shift))
}

const (
	RegisterSardacctrl2FieldDacinv1Shift = 20
	RegisterSardacctrl2FieldDacinv1Mask  = 0x300000
)

// GetDacinv1 00: do not invert any bits 01: invert all bits 10: invert MSB 11: invert all bits except MSB
func (r *RegisterSardacctrl2Type) GetDacinv1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSardacctrl2FieldDacinv1Mask) >> RegisterSardacctrl2FieldDacinv1Shift)
}

// SetDacinv1 00: do not invert any bits 01: invert all bits 10: invert MSB 11: invert all bits except MSB
func (r *RegisterSardacctrl2Type) SetDacinv1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSardacctrl2FieldDacinv1Mask)|(uint32(value)<<RegisterSardacctrl2FieldDacinv1Shift))
}

const (
	RegisterSardacctrl2FieldDacinv2Shift = 22
	RegisterSardacctrl2FieldDacinv2Mask  = 0xc00000
)

// GetDacinv2 00: do not invert any bits 01: invert all bits 10: invert MSB 11: invert all bits except MSB
func (r *RegisterSardacctrl2Type) GetDacinv2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSardacctrl2FieldDacinv2Mask) >> RegisterSardacctrl2FieldDacinv2Shift)
}

// SetDacinv2 00: do not invert any bits 01: invert all bits 10: invert MSB 11: invert all bits except MSB
func (r *RegisterSardacctrl2Type) SetDacinv2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSardacctrl2FieldDacinv2Mask)|(uint32(value)<<RegisterSardacctrl2FieldDacinv2Shift))
}

const (
	RegisterSardacctrl2FieldDaccwen1Shift = 24
	RegisterSardacctrl2FieldDaccwen1Mask  = 0x1000000
)

// GetDaccwen1 1: to select CW generator as source to PDAC1_DAC[7:0] 0: to select register reg_pdac1_dac[7:0] as source to PDAC1_DAC[7:0]
func (r *RegisterSardacctrl2Type) GetDaccwen1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSardacctrl2FieldDaccwen1Mask) != 0
}

// SetDaccwen1 1: to select CW generator as source to PDAC1_DAC[7:0] 0: to select register reg_pdac1_dac[7:0] as source to PDAC1_DAC[7:0]
func (r *RegisterSardacctrl2Type) SetDaccwen1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSardacctrl2FieldDaccwen1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSardacctrl2FieldDaccwen1Mask)
	}
}

const (
	RegisterSardacctrl2FieldDaccwen2Shift = 25
	RegisterSardacctrl2FieldDaccwen2Mask  = 0x2000000
)

// GetDaccwen2 1: to select CW generator as source to PDAC2_DAC[7:0] 0: to select register reg_pdac2_dac[7:0] as source to PDAC2_DAC[7:0]
func (r *RegisterSardacctrl2Type) GetDaccwen2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSardacctrl2FieldDaccwen2Mask) != 0
}

// SetDaccwen2 1: to select CW generator as source to PDAC2_DAC[7:0] 0: to select register reg_pdac2_dac[7:0] as source to PDAC2_DAC[7:0]
func (r *RegisterSardacctrl2Type) SetDaccwen2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSardacctrl2FieldDaccwen2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSardacctrl2FieldDaccwen2Mask)
	}
}

type RegisterSarmeasctrl2Type uint32

func (r *RegisterSarmeasctrl2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSarmeasctrl2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSarmeasctrl2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSarmeasctrl2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSarmeasctrl2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSarmeasctrl2FieldSar1dacxpdfsmShift = 0
	RegisterSarmeasctrl2FieldSar1dacxpdfsmMask  = 0xf
)

func (r *RegisterSarmeasctrl2Type) GetSar1dacxpdfsm() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarmeasctrl2FieldSar1dacxpdfsmMask) >> RegisterSarmeasctrl2FieldSar1dacxpdfsmShift)
}

func (r *RegisterSarmeasctrl2Type) SetSar1dacxpdfsm(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarmeasctrl2FieldSar1dacxpdfsmMask)|(uint32(value)<<RegisterSarmeasctrl2FieldSar1dacxpdfsmShift))
}

const (
	RegisterSarmeasctrl2FieldSar1dacxpdfsmidleShift = 4
	RegisterSarmeasctrl2FieldSar1dacxpdfsmidleMask  = 0x10
)

func (r *RegisterSarmeasctrl2Type) GetSar1dacxpdfsmidle() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarmeasctrl2FieldSar1dacxpdfsmidleMask) != 0
}

func (r *RegisterSarmeasctrl2Type) SetSar1dacxpdfsmidle(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarmeasctrl2FieldSar1dacxpdfsmidleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarmeasctrl2FieldSar1dacxpdfsmidleMask)
	}
}

const (
	RegisterSarmeasctrl2FieldXpdsarampfsmidleShift = 5
	RegisterSarmeasctrl2FieldXpdsarampfsmidleMask  = 0x20
)

func (r *RegisterSarmeasctrl2Type) GetXpdsarampfsmidle() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarmeasctrl2FieldXpdsarampfsmidleMask) != 0
}

func (r *RegisterSarmeasctrl2Type) SetXpdsarampfsmidle(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarmeasctrl2FieldXpdsarampfsmidleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarmeasctrl2FieldXpdsarampfsmidleMask)
	}
}

const (
	RegisterSarmeasctrl2FieldAmprstfbfsmidleShift = 6
	RegisterSarmeasctrl2FieldAmprstfbfsmidleMask  = 0x40
)

func (r *RegisterSarmeasctrl2Type) GetAmprstfbfsmidle() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarmeasctrl2FieldAmprstfbfsmidleMask) != 0
}

func (r *RegisterSarmeasctrl2Type) SetAmprstfbfsmidle(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarmeasctrl2FieldAmprstfbfsmidleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarmeasctrl2FieldAmprstfbfsmidleMask)
	}
}

const (
	RegisterSarmeasctrl2FieldAmpshortreffsmidleShift = 7
	RegisterSarmeasctrl2FieldAmpshortreffsmidleMask  = 0x80
)

func (r *RegisterSarmeasctrl2Type) GetAmpshortreffsmidle() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarmeasctrl2FieldAmpshortreffsmidleMask) != 0
}

func (r *RegisterSarmeasctrl2Type) SetAmpshortreffsmidle(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarmeasctrl2FieldAmpshortreffsmidleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarmeasctrl2FieldAmpshortreffsmidleMask)
	}
}

const (
	RegisterSarmeasctrl2FieldAmpshortrefgndfsmidleShift = 8
	RegisterSarmeasctrl2FieldAmpshortrefgndfsmidleMask  = 0x100
)

func (r *RegisterSarmeasctrl2Type) GetAmpshortrefgndfsmidle() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarmeasctrl2FieldAmpshortrefgndfsmidleMask) != 0
}

func (r *RegisterSarmeasctrl2Type) SetAmpshortrefgndfsmidle(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarmeasctrl2FieldAmpshortrefgndfsmidleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarmeasctrl2FieldAmpshortrefgndfsmidleMask)
	}
}

const (
	RegisterSarmeasctrl2FieldXpdsarfsmidleShift = 9
	RegisterSarmeasctrl2FieldXpdsarfsmidleMask  = 0x200
)

func (r *RegisterSarmeasctrl2Type) GetXpdsarfsmidle() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarmeasctrl2FieldXpdsarfsmidleMask) != 0
}

func (r *RegisterSarmeasctrl2Type) SetXpdsarfsmidle(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarmeasctrl2FieldXpdsarfsmidleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarmeasctrl2FieldXpdsarfsmidleMask)
	}
}

const (
	RegisterSarmeasctrl2FieldSarrstbfsmidleShift = 10
	RegisterSarmeasctrl2FieldSarrstbfsmidleMask  = 0x400
)

func (r *RegisterSarmeasctrl2Type) GetSarrstbfsmidle() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSarmeasctrl2FieldSarrstbfsmidleMask) != 0
}

func (r *RegisterSarmeasctrl2Type) SetSarrstbfsmidle(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSarmeasctrl2FieldSarrstbfsmidleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSarmeasctrl2FieldSarrstbfsmidleMask)
	}
}

const (
	RegisterSarmeasctrl2FieldSar2rstbforceShift = 11
	RegisterSarmeasctrl2FieldSar2rstbforceMask  = 0x1800
)

func (r *RegisterSarmeasctrl2Type) GetSar2rstbforce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarmeasctrl2FieldSar2rstbforceMask) >> RegisterSarmeasctrl2FieldSar2rstbforceShift)
}

func (r *RegisterSarmeasctrl2Type) SetSar2rstbforce(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarmeasctrl2FieldSar2rstbforceMask)|(uint32(value)<<RegisterSarmeasctrl2FieldSar2rstbforceShift))
}

const (
	RegisterSarmeasctrl2FieldAmprstfbforceShift = 13
	RegisterSarmeasctrl2FieldAmprstfbforceMask  = 0x6000
)

func (r *RegisterSarmeasctrl2Type) GetAmprstfbforce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarmeasctrl2FieldAmprstfbforceMask) >> RegisterSarmeasctrl2FieldAmprstfbforceShift)
}

func (r *RegisterSarmeasctrl2Type) SetAmprstfbforce(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarmeasctrl2FieldAmprstfbforceMask)|(uint32(value)<<RegisterSarmeasctrl2FieldAmprstfbforceShift))
}

const (
	RegisterSarmeasctrl2FieldAmpshortrefforceShift = 15
	RegisterSarmeasctrl2FieldAmpshortrefforceMask  = 0x18000
)

func (r *RegisterSarmeasctrl2Type) GetAmpshortrefforce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarmeasctrl2FieldAmpshortrefforceMask) >> RegisterSarmeasctrl2FieldAmpshortrefforceShift)
}

func (r *RegisterSarmeasctrl2Type) SetAmpshortrefforce(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarmeasctrl2FieldAmpshortrefforceMask)|(uint32(value)<<RegisterSarmeasctrl2FieldAmpshortrefforceShift))
}

const (
	RegisterSarmeasctrl2FieldAmpshortrefgndforceShift = 17
	RegisterSarmeasctrl2FieldAmpshortrefgndforceMask  = 0x60000
)

func (r *RegisterSarmeasctrl2Type) GetAmpshortrefgndforce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSarmeasctrl2FieldAmpshortrefgndforceMask) >> RegisterSarmeasctrl2FieldAmpshortrefgndforceShift)
}

func (r *RegisterSarmeasctrl2Type) SetAmpshortrefgndforce(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarmeasctrl2FieldAmpshortrefgndforceMask)|(uint32(value)<<RegisterSarmeasctrl2FieldAmpshortrefgndforceShift))
}

type RegisterSarnouseType uint32

func (r *RegisterSarnouseType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSarnouseType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSarnouseType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSarnouseType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSarnouseType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSarnouseFieldSarnouseShift = 0
	RegisterSarnouseFieldSarnouseMask  = 0xffffffff
)

func (r *RegisterSarnouseType) GetSarnouse() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSarnouseFieldSarnouseMask) >> RegisterSarnouseFieldSarnouseShift)
}

func (r *RegisterSarnouseType) SetSarnouse(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarnouseFieldSarnouseMask)|(uint32(value)<<RegisterSarnouseFieldSarnouseShift))
}

type RegisterSardateType uint32

func (r *RegisterSardateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSardateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSardateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSardateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSardateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSardateFieldSardateShift = 0
	RegisterSardateFieldSardateMask  = 0xfffffff
)

func (r *RegisterSardateType) GetSardate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSardateFieldSardateMask) >> RegisterSardateFieldSardateShift)
}

func (r *RegisterSardateType) SetSardate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSardateFieldSardateMask)|(uint32(value)<<RegisterSardateFieldSardateShift))
}
