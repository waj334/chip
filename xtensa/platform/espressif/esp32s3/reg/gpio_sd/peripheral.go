//go:build xtensa && lx7 && atomics && (esp32s3 || esp32s3qemu)

package gpio_sd

import (
	"unsafe"
	"volatile"
)

var (
	GpioSd = (*_gpioSd)(unsafe.Pointer(uintptr(0x60004f00)))
)

type _gpioSd struct {
	Sigmadelta        [8]RegisterSigmadeltaType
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
	RegisterSigmadeltaFieldSdinShift = 0
	RegisterSigmadeltaFieldSdinMask  = 0xff
)

// GetSdin This field is used to configure the duty cycle of sigma delta modulation output.
func (r *RegisterSigmadeltaType) GetSdin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSigmadeltaFieldSdinMask) >> RegisterSigmadeltaFieldSdinShift)
}

// SetSdin This field is used to configure the duty cycle of sigma delta modulation output.
func (r *RegisterSigmadeltaType) SetSdin(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSigmadeltaFieldSdinMask)|(uint32(value)<<RegisterSigmadeltaFieldSdinShift))
}

const (
	RegisterSigmadeltaFieldSdprescaleShift = 8
	RegisterSigmadeltaFieldSdprescaleMask  = 0xff00
)

// GetSdprescale This field is used to set a divider value to divide APB clock.
func (r *RegisterSigmadeltaType) GetSdprescale() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSigmadeltaFieldSdprescaleMask) >> RegisterSigmadeltaFieldSdprescaleShift)
}

// SetSdprescale This field is used to set a divider value to divide APB clock.
func (r *RegisterSigmadeltaType) SetSdprescale(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSigmadeltaFieldSdprescaleMask)|(uint32(value)<<RegisterSigmadeltaFieldSdprescaleShift))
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
