//go:build rp2350 || rp2350_riscv

package adc

import (
	"unsafe"
	"volatile"
)

var (
	Adc = (*_adc)(unsafe.Pointer(uintptr(0x400a0000)))
)

type _adc struct {
	Cs     RegisterCsType
	Result RegisterResultType
	Fcs    RegisterFcsType
	Fifo   RegisterFifoType
	Div    RegisterDivType
	Intr   RegisterIntrType
	Inte   RegisterInteType
	Intf   RegisterIntfType
	Ints   RegisterIntsType
}

// RegisterCsType ADC Control and Status
type RegisterCsType uint32

func (r *RegisterCsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCsType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1fff00b)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCsType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1fff00b)&^mask)
}

func (r *RegisterCsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCsFieldEnShift = 0
	RegisterCsFieldEnMask  = 0x1
)

// GetEn Power on ADC and enable its clock. 1 - enabled. 0 - disabled.
func (r *RegisterCsType) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsFieldEnMask) != 0
}

// SetEn Power on ADC and enable its clock. 1 - enabled. 0 - disabled.
func (r *RegisterCsType) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1fff00a)|RegisterCsFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1fff00a)&^RegisterCsFieldEnMask)
	}
}

const (
	RegisterCsFieldTsenShift = 1
	RegisterCsFieldTsenMask  = 0x2
)

// GetTsen Power on temperature sensor. 1 - enabled. 0 - disabled.
func (r *RegisterCsType) GetTsen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsFieldTsenMask) != 0
}

// SetTsen Power on temperature sensor. 1 - enabled. 0 - disabled.
func (r *RegisterCsType) SetTsen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1fff009)|RegisterCsFieldTsenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1fff009)&^RegisterCsFieldTsenMask)
	}
}

const (
	RegisterCsFieldStartonceShift = 2
	RegisterCsFieldStartonceMask  = 0x4
)

// GetStartonce Start a single conversion. Self-clearing. Ignored if start_many is asserted.
func (r *RegisterCsType) GetStartonce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsFieldStartonceMask) != 0
}

// SetStartonce Start a single conversion. Self-clearing. Ignored if start_many is asserted.
//
// SetStartonce sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCsType) SetStartonce() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1fff00b)|RegisterCsFieldStartonceMask)
}

const (
	RegisterCsFieldStartmanyShift = 3
	RegisterCsFieldStartmanyMask  = 0x8
)

// GetStartmany Continuously perform conversions whilst this bit is 1. A new conversion will start immediately after the previous finishes.
func (r *RegisterCsType) GetStartmany() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsFieldStartmanyMask) != 0
}

// SetStartmany Continuously perform conversions whilst this bit is 1. A new conversion will start immediately after the previous finishes.
func (r *RegisterCsType) SetStartmany(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1fff003)|RegisterCsFieldStartmanyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1fff003)&^RegisterCsFieldStartmanyMask)
	}
}

const (
	RegisterCsFieldReadyShift = 8
	RegisterCsFieldReadyMask  = 0x100
)

// GetReady 1 if the ADC is ready to start a new conversion. Implies any previous conversion has completed. 0 whilst conversion in progress.
func (r *RegisterCsType) GetReady() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsFieldReadyMask) != 0
}

const (
	RegisterCsFieldErrShift = 9
	RegisterCsFieldErrMask  = 0x200
)

// GetErr The most recent ADC conversion encountered an error; result is undefined or noisy.
func (r *RegisterCsType) GetErr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsFieldErrMask) != 0
}

const (
	RegisterCsFieldErrstickyShift = 10
	RegisterCsFieldErrstickyMask  = 0x400
)

// GetErrsticky Some past ADC conversion encountered an error. Write 1 to clear.
func (r *RegisterCsType) GetErrsticky() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsFieldErrstickyMask) != 0
}

// ClearErrsticky Some past ADC conversion encountered an error. Write 1 to clear.
//
// ClearErrsticky clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCsType) ClearErrsticky() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1fff00b)|RegisterCsFieldErrstickyMask)
}

const (
	RegisterCsFieldAinselShift = 12
	RegisterCsFieldAinselMask  = 0xf000
)

// GetAinsel Select analog mux input. Updated automatically in round-robin mode. This is corrected for the package option so only ADC channels which are bonded are available, and in the correct order
func (r *RegisterCsType) GetAinsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCsFieldAinselMask) >> RegisterCsFieldAinselShift)
}

// SetAinsel Select analog mux input. Updated automatically in round-robin mode. This is corrected for the package option so only ADC channels which are bonded are available, and in the correct order
func (r *RegisterCsType) SetAinsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1ff000b)|(uint32(value)<<RegisterCsFieldAinselShift))
}

const (
	RegisterCsFieldRrobinShift = 16
	RegisterCsFieldRrobinMask  = 0x1ff0000
)

// GetRrobin Round-robin sampling. 1 bit per channel. Set all bits to 0 to disable. Otherwise, the ADC will cycle through each enabled channel in a round-robin fashion. The first channel to be sampled will be the one currently indicated by AINSEL. AINSEL will be updated after each conversion with the newly-selected channel.
func (r *RegisterCsType) GetRrobin() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCsFieldRrobinMask) >> RegisterCsFieldRrobinShift)
}

// SetRrobin Round-robin sampling. 1 bit per channel. Set all bits to 0 to disable. Otherwise, the ADC will cycle through each enabled channel in a round-robin fashion. The first channel to be sampled will be the one currently indicated by AINSEL. AINSEL will be updated after each conversion with the newly-selected channel.
func (r *RegisterCsType) SetRrobin(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf00b)|(uint32(value)<<RegisterCsFieldRrobinShift))
}

// RegisterResultType Result of most recent ADC conversion
type RegisterResultType uint32

func (r *RegisterResultType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterResultType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterResultType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterResultType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterResultType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterResultFieldResultShift = 0
	RegisterResultFieldResultMask  = 0xfff
)

func (r *RegisterResultType) GetResult() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterResultFieldResultMask) >> RegisterResultFieldResultShift)
}

// RegisterFcsType FIFO control and status
type RegisterFcsType uint32

func (r *RegisterFcsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFcsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterFcsType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf00000f)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterFcsType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf00000f)&^mask)
}

func (r *RegisterFcsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFcsFieldEnShift = 0
	RegisterFcsFieldEnMask  = 0x1
)

// GetEn If 1: write result to the FIFO after each conversion.
func (r *RegisterFcsType) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFcsFieldEnMask) != 0
}

// SetEn If 1: write result to the FIFO after each conversion.
func (r *RegisterFcsType) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf00000e)|RegisterFcsFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf00000e)&^RegisterFcsFieldEnMask)
	}
}

const (
	RegisterFcsFieldShiftShift = 1
	RegisterFcsFieldShiftMask  = 0x2
)

// GetShift If 1: FIFO results are right-shifted to be one byte in size. Enables DMA to byte buffers.
func (r *RegisterFcsType) GetShift() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFcsFieldShiftMask) != 0
}

// SetShift If 1: FIFO results are right-shifted to be one byte in size. Enables DMA to byte buffers.
func (r *RegisterFcsType) SetShift(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf00000d)|RegisterFcsFieldShiftMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf00000d)&^RegisterFcsFieldShiftMask)
	}
}

const (
	RegisterFcsFieldErrShift = 2
	RegisterFcsFieldErrMask  = 0x4
)

// GetErr If 1: conversion error bit appears in the FIFO alongside the result
func (r *RegisterFcsType) GetErr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFcsFieldErrMask) != 0
}

// SetErr If 1: conversion error bit appears in the FIFO alongside the result
func (r *RegisterFcsType) SetErr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf00000b)|RegisterFcsFieldErrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf00000b)&^RegisterFcsFieldErrMask)
	}
}

const (
	RegisterFcsFieldDreqenShift = 3
	RegisterFcsFieldDreqenMask  = 0x8
)

// GetDreqen If 1: assert DMA requests when FIFO contains data
func (r *RegisterFcsType) GetDreqen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFcsFieldDreqenMask) != 0
}

// SetDreqen If 1: assert DMA requests when FIFO contains data
func (r *RegisterFcsType) SetDreqen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf000007)|RegisterFcsFieldDreqenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf000007)&^RegisterFcsFieldDreqenMask)
	}
}

const (
	RegisterFcsFieldEmptyShift = 8
	RegisterFcsFieldEmptyMask  = 0x100
)

func (r *RegisterFcsType) GetEmpty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFcsFieldEmptyMask) != 0
}

const (
	RegisterFcsFieldFullShift = 9
	RegisterFcsFieldFullMask  = 0x200
)

func (r *RegisterFcsType) GetFull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFcsFieldFullMask) != 0
}

const (
	RegisterFcsFieldUnderShift = 10
	RegisterFcsFieldUnderMask  = 0x400
)

// GetUnder 1 if the FIFO has been underflowed. Write 1 to clear.
func (r *RegisterFcsType) GetUnder() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFcsFieldUnderMask) != 0
}

// ClearUnder 1 if the FIFO has been underflowed. Write 1 to clear.
//
// ClearUnder clears the field, leaving the other action fields of the register as they are.
func (r *RegisterFcsType) ClearUnder() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf00000f)|RegisterFcsFieldUnderMask)
}

const (
	RegisterFcsFieldOverShift = 11
	RegisterFcsFieldOverMask  = 0x800
)

// GetOver 1 if the FIFO has been overflowed. Write 1 to clear.
func (r *RegisterFcsType) GetOver() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFcsFieldOverMask) != 0
}

// ClearOver 1 if the FIFO has been overflowed. Write 1 to clear.
//
// ClearOver clears the field, leaving the other action fields of the register as they are.
func (r *RegisterFcsType) ClearOver() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf00000f)|RegisterFcsFieldOverMask)
}

const (
	RegisterFcsFieldLevelShift = 16
	RegisterFcsFieldLevelMask  = 0xf0000
)

// GetLevel The number of conversion results currently waiting in the FIFO
func (r *RegisterFcsType) GetLevel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFcsFieldLevelMask) >> RegisterFcsFieldLevelShift)
}

const (
	RegisterFcsFieldThreshShift = 24
	RegisterFcsFieldThreshMask  = 0xf000000
)

// GetThresh DREQ/IRQ asserted when level >= threshold
func (r *RegisterFcsType) GetThresh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFcsFieldThreshMask) >> RegisterFcsFieldThreshShift)
}

// SetThresh DREQ/IRQ asserted when level >= threshold
func (r *RegisterFcsType) SetThresh(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf)|(uint32(value)<<RegisterFcsFieldThreshShift))
}

// RegisterFifoType Conversion result FIFO
type RegisterFifoType uint32

func (r *RegisterFifoType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFifoType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFifoType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFifoType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFifoType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFifoFieldValShift = 0
	RegisterFifoFieldValMask  = 0xfff
)

// Reading the register clears Val, Err.
func (r *RegisterFifoType) GetVal() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterFifoFieldValMask) >> RegisterFifoFieldValShift)
}

const (
	RegisterFifoFieldErrShift = 15
	RegisterFifoFieldErrMask  = 0x8000
)

// GetErr 1 if this particular sample experienced a conversion error. Remains in the same location if the sample is shifted.
//
// Reading the register clears Val, Err.
func (r *RegisterFifoType) GetErr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFifoFieldErrMask) != 0
}

// RegisterDivType Clock divider. If non-zero, CS_START_MANY will start conversions at regular intervals rather than back-to-back. The divider is reset when either of these fields are written. Total period is 1 + INT + FRAC / 256
type RegisterDivType uint32

func (r *RegisterDivType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDivType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDivType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDivType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDivType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDivFieldFracShift = 0
	RegisterDivFieldFracMask  = 0xff
)

// GetFrac Fractional part of clock divisor. First-order delta-sigma.
func (r *RegisterDivType) GetFrac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDivFieldFracMask) >> RegisterDivFieldFracShift)
}

// SetFrac Fractional part of clock divisor. First-order delta-sigma.
func (r *RegisterDivType) SetFrac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDivFieldFracMask)|(uint32(value)<<RegisterDivFieldFracShift))
}

const (
	RegisterDivFieldIntShift = 8
	RegisterDivFieldIntMask  = 0xffff00
)

// GetInt Integer part of clock divisor.
func (r *RegisterDivType) GetInt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDivFieldIntMask) >> RegisterDivFieldIntShift)
}

// SetInt Integer part of clock divisor.
func (r *RegisterDivType) SetInt(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDivFieldIntMask)|(uint32(value)<<RegisterDivFieldIntShift))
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
	RegisterIntrFieldFifoShift = 0
	RegisterIntrFieldFifoMask  = 0x1
)

// GetFifo Triggered when the sample FIFO reaches a certain level. This level can be programmed via the FCS_THRESH field.
func (r *RegisterIntrType) GetFifo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldFifoMask) != 0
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
	RegisterInteFieldFifoShift = 0
	RegisterInteFieldFifoMask  = 0x1
)

// GetFifo Triggered when the sample FIFO reaches a certain level. This level can be programmed via the FCS_THRESH field.
func (r *RegisterInteType) GetFifo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInteFieldFifoMask) != 0
}

// SetFifo Triggered when the sample FIFO reaches a certain level. This level can be programmed via the FCS_THRESH field.
func (r *RegisterInteType) SetFifo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInteFieldFifoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInteFieldFifoMask)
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
	RegisterIntfFieldFifoShift = 0
	RegisterIntfFieldFifoMask  = 0x1
)

// GetFifo Triggered when the sample FIFO reaches a certain level. This level can be programmed via the FCS_THRESH field.
func (r *RegisterIntfType) GetFifo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntfFieldFifoMask) != 0
}

// SetFifo Triggered when the sample FIFO reaches a certain level. This level can be programmed via the FCS_THRESH field.
func (r *RegisterIntfType) SetFifo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntfFieldFifoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntfFieldFifoMask)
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
	RegisterIntsFieldFifoShift = 0
	RegisterIntsFieldFifoMask  = 0x1
)

// GetFifo Triggered when the sample FIFO reaches a certain level. This level can be programmed via the FCS_THRESH field.
func (r *RegisterIntsType) GetFifo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsFieldFifoMask) != 0
}
