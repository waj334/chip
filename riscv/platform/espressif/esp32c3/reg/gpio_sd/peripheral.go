//go:build riscv && rv32 && rv32imc && esp32c3

package gpio_sd

import (
	"unsafe"
	"volatile"
)

var (
	GpioSd = (*_gpioSd)(unsafe.Pointer(uintptr(0x60004f00)))
)

type _gpioSd struct {
	Sigmadelta        [4]RegisterSigmadeltaType
	_                 [16]byte
	Sigmadeltacg      RegisterSigmadeltacgType
	Sigmadeltamisc    RegisterSigmadeltamiscType
	Sigmadeltaversion RegisterSigmadeltaversionType
}

// RegisterSigmadeltaType Duty Cycle Configure Register of SDM%s
type RegisterSigmadeltaType uint32

func (r *RegisterSigmadeltaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSigmadeltaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSigmadeltaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSigmadeltaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSigmadeltaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSigmadeltaFieldSd0inShift = 0
	RegisterSigmadeltaFieldSd0inMask  = 0xff
)

// GetSd0in This field is used to configure the duty cycle of sigma delta modulation output.
func (r *RegisterSigmadeltaType) GetSd0in() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSigmadeltaFieldSd0inMask) >> RegisterSigmadeltaFieldSd0inShift)
}

// SetSd0in This field is used to configure the duty cycle of sigma delta modulation output.
func (r *RegisterSigmadeltaType) SetSd0in(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSigmadeltaFieldSd0inMask)|(uint32(value)<<RegisterSigmadeltaFieldSd0inShift))
}

const (
	RegisterSigmadeltaFieldSd0prescaleShift = 8
	RegisterSigmadeltaFieldSd0prescaleMask  = 0xff00
)

// GetSd0prescale This field is used to set a divider value to divide APB clock.
func (r *RegisterSigmadeltaType) GetSd0prescale() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSigmadeltaFieldSd0prescaleMask) >> RegisterSigmadeltaFieldSd0prescaleShift)
}

// SetSd0prescale This field is used to set a divider value to divide APB clock.
func (r *RegisterSigmadeltaType) SetSd0prescale(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSigmadeltaFieldSd0prescaleMask)|(uint32(value)<<RegisterSigmadeltaFieldSd0prescaleShift))
}

// RegisterSigmadeltacgType Clock Gating Configure Register
type RegisterSigmadeltacgType uint32

func (r *RegisterSigmadeltacgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSigmadeltacgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSigmadeltacgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSigmadeltacgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSigmadeltacgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSigmadeltacgFieldClkenShift = 31
	RegisterSigmadeltacgFieldClkenMask  = 0x80000000
)

// GetClken Clock enable bit of configuration registers for sigma delta modulation.
func (r *RegisterSigmadeltacgType) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSigmadeltacgFieldClkenMask) != 0
}

// SetClken Clock enable bit of configuration registers for sigma delta modulation.
func (r *RegisterSigmadeltacgType) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSigmadeltacgFieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSigmadeltacgFieldClkenMask)
	}
}

// RegisterSigmadeltamiscType MISC Register
type RegisterSigmadeltamiscType uint32

func (r *RegisterSigmadeltamiscType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSigmadeltamiscType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSigmadeltamiscType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSigmadeltamiscType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSigmadeltamiscType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSigmadeltamiscFieldFunctionclkenShift = 30
	RegisterSigmadeltamiscFieldFunctionclkenMask  = 0x40000000
)

// GetFunctionclken Clock enable bit of sigma delta modulation.
func (r *RegisterSigmadeltamiscType) GetFunctionclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSigmadeltamiscFieldFunctionclkenMask) != 0
}

// SetFunctionclken Clock enable bit of sigma delta modulation.
func (r *RegisterSigmadeltamiscType) SetFunctionclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSigmadeltamiscFieldFunctionclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSigmadeltamiscFieldFunctionclkenMask)
	}
}

const (
	RegisterSigmadeltamiscFieldSpiswapShift = 31
	RegisterSigmadeltamiscFieldSpiswapMask  = 0x80000000
)

// GetSpiswap Reserved.
func (r *RegisterSigmadeltamiscType) GetSpiswap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSigmadeltamiscFieldSpiswapMask) != 0
}

// SetSpiswap Reserved.
func (r *RegisterSigmadeltamiscType) SetSpiswap(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSigmadeltamiscFieldSpiswapMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSigmadeltamiscFieldSpiswapMask)
	}
}

// RegisterSigmadeltaversionType Version Control Register
type RegisterSigmadeltaversionType uint32

func (r *RegisterSigmadeltaversionType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSigmadeltaversionType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSigmadeltaversionType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSigmadeltaversionType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSigmadeltaversionType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSigmadeltaversionFieldGpiosddateShift = 0
	RegisterSigmadeltaversionFieldGpiosddateMask  = 0xfffffff
)

// GetGpiosddate Version control register.
func (r *RegisterSigmadeltaversionType) GetGpiosddate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSigmadeltaversionFieldGpiosddateMask) >> RegisterSigmadeltaversionFieldGpiosddateShift)
}

// SetGpiosddate Version control register.
func (r *RegisterSigmadeltaversionType) SetGpiosddate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSigmadeltaversionFieldGpiosddateMask)|(uint32(value)<<RegisterSigmadeltaversionFieldGpiosddateShift))
}
