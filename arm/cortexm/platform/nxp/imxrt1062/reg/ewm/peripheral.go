//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package ewm

import (
	"unsafe"
	"volatile"
)

var (
	Ewm = (*_ewm)(unsafe.Pointer(uintptr(0x400b4000)))
)

type _ewm struct {
	Ctrl         RegisterCtrlType
	Serv         RegisterServType
	Cmpl         RegisterCmplType
	Cmph         RegisterCmphType
	Clkctrl      RegisterClkctrlType
	Clkprescaler RegisterClkprescalerType
}

// RegisterCtrlType Control Register
type RegisterCtrlType uint8

func (r *RegisterCtrlType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterCtrlType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterCtrlType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterCtrlType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterCtrlType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterCtrlFieldEwmenShift = 0
	RegisterCtrlFieldEwmenMask  = 0x1
)

// GetEwmen EWM enable.
func (r *RegisterCtrlType) GetEwmen() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlFieldEwmenMask) != 0
}

// SetEwmen EWM enable.
func (r *RegisterCtrlType) SetEwmen(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterCtrlFieldEwmenMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterCtrlFieldEwmenMask)
	}
}

const (
	RegisterCtrlFieldAssinShift = 1
	RegisterCtrlFieldAssinMask  = 0x2
)

// GetAssin EWM_in's Assertion State Select.
func (r *RegisterCtrlType) GetAssin() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlFieldAssinMask) != 0
}

// SetAssin EWM_in's Assertion State Select.
func (r *RegisterCtrlType) SetAssin(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterCtrlFieldAssinMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterCtrlFieldAssinMask)
	}
}

const (
	RegisterCtrlFieldInenShift = 2
	RegisterCtrlFieldInenMask  = 0x4
)

// GetInen Input Enable.
func (r *RegisterCtrlType) GetInen() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlFieldInenMask) != 0
}

// SetInen Input Enable.
func (r *RegisterCtrlType) SetInen(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterCtrlFieldInenMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterCtrlFieldInenMask)
	}
}

const (
	RegisterCtrlFieldIntenShift = 3
	RegisterCtrlFieldIntenMask  = 0x8
)

// GetInten Interrupt Enable.
func (r *RegisterCtrlType) GetInten() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlFieldIntenMask) != 0
}

// SetInten Interrupt Enable.
func (r *RegisterCtrlType) SetInten(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterCtrlFieldIntenMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterCtrlFieldIntenMask)
	}
}

// RegisterServType Service Register
type RegisterServType uint8

func (r *RegisterServType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterServType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterServType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterServType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterServType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterServFieldServiceShift = 0
	RegisterServFieldServiceMask  = 0xff
)

// GetService SERVICE
func (r *RegisterServType) GetService() uint8 {
	return uint8((volatile.LoadUint8((*uint8)(r)) & RegisterServFieldServiceMask) >> RegisterServFieldServiceShift)
}

// SetService SERVICE
func (r *RegisterServType) SetService(value uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterServFieldServiceMask)|(uint8(value)<<RegisterServFieldServiceShift))
}

// RegisterCmplType Compare Low Register
type RegisterCmplType uint8

func (r *RegisterCmplType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterCmplType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterCmplType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterCmplType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterCmplType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterCmplFieldComparelShift = 0
	RegisterCmplFieldComparelMask  = 0xff
)

// GetComparel COMPAREL
func (r *RegisterCmplType) GetComparel() uint8 {
	return uint8((volatile.LoadUint8((*uint8)(r)) & RegisterCmplFieldComparelMask) >> RegisterCmplFieldComparelShift)
}

// SetComparel COMPAREL
func (r *RegisterCmplType) SetComparel(value uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterCmplFieldComparelMask)|(uint8(value)<<RegisterCmplFieldComparelShift))
}

// RegisterCmphType Compare High Register
type RegisterCmphType uint8

func (r *RegisterCmphType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterCmphType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterCmphType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterCmphType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterCmphType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterCmphFieldComparehShift = 0
	RegisterCmphFieldComparehMask  = 0xff
)

// GetCompareh COMPAREH
func (r *RegisterCmphType) GetCompareh() uint8 {
	return uint8((volatile.LoadUint8((*uint8)(r)) & RegisterCmphFieldComparehMask) >> RegisterCmphFieldComparehShift)
}

// SetCompareh COMPAREH
func (r *RegisterCmphType) SetCompareh(value uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterCmphFieldComparehMask)|(uint8(value)<<RegisterCmphFieldComparehShift))
}

// RegisterClkctrlType Clock Control Register
type RegisterClkctrlType uint8

func (r *RegisterClkctrlType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterClkctrlType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterClkctrlType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterClkctrlType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterClkctrlType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterClkctrlFieldClkselShift = 0
	RegisterClkctrlFieldClkselMask  = 0x3
)

// GetClksel CLKSEL
func (r *RegisterClkctrlType) GetClksel() uint8 {
	return uint8((volatile.LoadUint8((*uint8)(r)) & RegisterClkctrlFieldClkselMask) >> RegisterClkctrlFieldClkselShift)
}

// SetClksel CLKSEL
func (r *RegisterClkctrlType) SetClksel(value uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterClkctrlFieldClkselMask)|(uint8(value)<<RegisterClkctrlFieldClkselShift))
}

// RegisterClkprescalerType Clock Prescaler Register
type RegisterClkprescalerType uint8

func (r *RegisterClkprescalerType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterClkprescalerType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterClkprescalerType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterClkprescalerType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterClkprescalerType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterClkprescalerFieldClkdivShift = 0
	RegisterClkprescalerFieldClkdivMask  = 0xff
)

// GetClkdiv CLK_DIV
func (r *RegisterClkprescalerType) GetClkdiv() uint8 {
	return uint8((volatile.LoadUint8((*uint8)(r)) & RegisterClkprescalerFieldClkdivMask) >> RegisterClkprescalerFieldClkdivShift)
}

// SetClkdiv CLK_DIV
func (r *RegisterClkprescalerType) SetClkdiv(value uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterClkprescalerFieldClkdivMask)|(uint8(value)<<RegisterClkprescalerFieldClkdivShift))
}
