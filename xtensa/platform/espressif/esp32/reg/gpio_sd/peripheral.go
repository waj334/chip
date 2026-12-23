//go:build xtensa && lx6 && atomics && (esp32 || esp32qemu)

package gpio_sd

import (
	"unsafe"
	"volatile"
)

var (
	GpioSd = (*_gpioSd)(unsafe.Pointer(uintptr(0x3ff44f00)))
)

type _gpioSd struct {
	Sigmadelta [8]RegisterSigmadeltaType
	Cg         RegisterCgType
	Misc       RegisterMiscType
	Version    RegisterVersionType
}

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

func (r *RegisterSigmadeltaType) GetSd0in() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSigmadeltaFieldSd0inMask) >> RegisterSigmadeltaFieldSd0inShift)
}

func (r *RegisterSigmadeltaType) SetSd0in(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSigmadeltaFieldSd0inMask)|(uint32(value)<<RegisterSigmadeltaFieldSd0inShift))
}

const (
	RegisterSigmadeltaFieldSd0prescaleShift = 8
	RegisterSigmadeltaFieldSd0prescaleMask  = 0xff00
)

func (r *RegisterSigmadeltaType) GetSd0prescale() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSigmadeltaFieldSd0prescaleMask) >> RegisterSigmadeltaFieldSd0prescaleShift)
}

func (r *RegisterSigmadeltaType) SetSd0prescale(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSigmadeltaFieldSd0prescaleMask)|(uint32(value)<<RegisterSigmadeltaFieldSd0prescaleShift))
}

type RegisterCgType uint32

func (r *RegisterCgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCgFieldSdclkenShift = 31
	RegisterCgFieldSdclkenMask  = 0x80000000
)

func (r *RegisterCgType) GetSdclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCgFieldSdclkenMask) != 0
}

func (r *RegisterCgType) SetSdclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCgFieldSdclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCgFieldSdclkenMask)
	}
}

type RegisterMiscType uint32

func (r *RegisterMiscType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMiscType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMiscType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMiscType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMiscType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMiscFieldSpiswapShift = 31
	RegisterMiscFieldSpiswapMask  = 0x80000000
)

func (r *RegisterMiscType) GetSpiswap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMiscFieldSpiswapMask) != 0
}

func (r *RegisterMiscType) SetSpiswap(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMiscFieldSpiswapMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMiscFieldSpiswapMask)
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
	RegisterVersionFieldSddateShift = 0
	RegisterVersionFieldSddateMask  = 0xfffffff
)

func (r *RegisterVersionType) GetSddate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterVersionFieldSddateMask) >> RegisterVersionFieldSddateShift)
}

func (r *RegisterVersionType) SetSddate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterVersionFieldSddateMask)|(uint32(value)<<RegisterVersionFieldSddateShift))
}
