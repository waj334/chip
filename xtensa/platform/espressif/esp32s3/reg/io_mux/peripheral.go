//go:build xtensa && lx7 && atomics && (esp32s3 || esp32s3qemu)

package io_mux

import (
	"unsafe"
	"volatile"
)

var (
	IoMux = (*_ioMux)(unsafe.Pointer(uintptr(0x60009000)))
)

type _ioMux struct {
	Pinctrl RegisterPinctrlType
	Gpio    [49]RegisterGpioType
	_       [52]byte
	Date    RegisterDateType
}

// RegisterPinctrlType Clock Output Configuration Register
type RegisterPinctrlType uint32

func (r *RegisterPinctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPinctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPinctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPinctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPinctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPinctrlFieldClkout1Shift = 0
	RegisterPinctrlFieldClkout1Mask  = 0xf
)

// GetClkout1 If you want to output clock for I2S to CLK_OUT_out1, set this register to 0x0. CLK_OUT_out1 can be found in peripheral output signals.
func (r *RegisterPinctrlType) GetClkout1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPinctrlFieldClkout1Mask) >> RegisterPinctrlFieldClkout1Shift)
}

// SetClkout1 If you want to output clock for I2S to CLK_OUT_out1, set this register to 0x0. CLK_OUT_out1 can be found in peripheral output signals.
func (r *RegisterPinctrlType) SetClkout1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPinctrlFieldClkout1Mask)|(uint32(value)<<RegisterPinctrlFieldClkout1Shift))
}

const (
	RegisterPinctrlFieldClkout2Shift = 4
	RegisterPinctrlFieldClkout2Mask  = 0xf0
)

// GetClkout2 If you want to output clock for I2S to CLK_OUT_out2, set this register to 0x0. CLK_OUT_out2 can be found in peripheral output signals.
func (r *RegisterPinctrlType) GetClkout2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPinctrlFieldClkout2Mask) >> RegisterPinctrlFieldClkout2Shift)
}

// SetClkout2 If you want to output clock for I2S to CLK_OUT_out2, set this register to 0x0. CLK_OUT_out2 can be found in peripheral output signals.
func (r *RegisterPinctrlType) SetClkout2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPinctrlFieldClkout2Mask)|(uint32(value)<<RegisterPinctrlFieldClkout2Shift))
}

const (
	RegisterPinctrlFieldClkout3Shift = 8
	RegisterPinctrlFieldClkout3Mask  = 0xf00
)

// GetClkout3 If you want to output clock for I2S to CLK_OUT_out3, set this register to 0x0. CLK_OUT_out3 can be found in peripheral output signals.
func (r *RegisterPinctrlType) GetClkout3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPinctrlFieldClkout3Mask) >> RegisterPinctrlFieldClkout3Shift)
}

// SetClkout3 If you want to output clock for I2S to CLK_OUT_out3, set this register to 0x0. CLK_OUT_out3 can be found in peripheral output signals.
func (r *RegisterPinctrlType) SetClkout3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPinctrlFieldClkout3Mask)|(uint32(value)<<RegisterPinctrlFieldClkout3Shift))
}

// RegisterGpioType IO MUX Configure Register for pad GPIO0
type RegisterGpioType uint32

func (r *RegisterGpioType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpioType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpioType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpioType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpioType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpioFieldMcuoeShift = 0
	RegisterGpioFieldMcuoeMask  = 0x1
)

// GetMcuoe Output enable of the pad in sleep mode. 1: output enabled; 0: output disabled.
func (r *RegisterGpioType) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioFieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pad in sleep mode. 1: output enabled; 0: output disabled.
func (r *RegisterGpioType) SetMcuoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpioFieldMcuoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpioFieldMcuoeMask)
	}
}

const (
	RegisterGpioFieldSlpselShift = 1
	RegisterGpioFieldSlpselMask  = 0x2
)

// GetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in pad mode.
func (r *RegisterGpioType) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioFieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in pad mode.
func (r *RegisterGpioType) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpioFieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpioFieldSlpselMask)
	}
}

const (
	RegisterGpioFieldMcuwpdShift = 2
	RegisterGpioFieldMcuwpdMask  = 0x4
)

// GetMcuwpd Pull-down enable of the pad in sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpioType) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioFieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pad in sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpioType) SetMcuwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpioFieldMcuwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpioFieldMcuwpdMask)
	}
}

const (
	RegisterGpioFieldMcuwpuShift = 3
	RegisterGpioFieldMcuwpuMask  = 0x8
)

// GetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpioType) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioFieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpioType) SetMcuwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpioFieldMcuwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpioFieldMcuwpuMask)
	}
}

const (
	RegisterGpioFieldMcuieShift = 4
	RegisterGpioFieldMcuieMask  = 0x10
)

// GetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpioType) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioFieldMcuieMask) != 0
}

// SetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpioType) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpioFieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpioFieldMcuieMask)
	}
}

const (
	RegisterGpioFieldFunwpdShift = 7
	RegisterGpioFieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpioType) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioFieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpioType) SetFunwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpioFieldFunwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpioFieldFunwpdMask)
	}
}

const (
	RegisterGpioFieldFunwpuShift = 8
	RegisterGpioFieldFunwpuMask  = 0x100
)

// GetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpioType) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioFieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpioType) SetFunwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpioFieldFunwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpioFieldFunwpuMask)
	}
}

const (
	RegisterGpioFieldFunieShift = 9
	RegisterGpioFieldFunieMask  = 0x200
)

// GetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpioType) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioFieldFunieMask) != 0
}

// SetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpioType) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpioFieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpioFieldFunieMask)
	}
}

const (
	RegisterGpioFieldFundrvShift = 10
	RegisterGpioFieldFundrvMask  = 0xc00
)

// GetFundrv Select the drive strength of the pad. 0: ~5 mA; 1: ~10mA; 2: ~20mA; 3: ~40mA.
func (r *RegisterGpioType) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpioFieldFundrvMask) >> RegisterGpioFieldFundrvShift)
}

// SetFundrv Select the drive strength of the pad. 0: ~5 mA; 1: ~10mA; 2: ~20mA; 3: ~40mA.
func (r *RegisterGpioType) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpioFieldFundrvMask)|(uint32(value)<<RegisterGpioFieldFundrvShift))
}

const (
	RegisterGpioFieldMcuselShift = 12
	RegisterGpioFieldMcuselMask  = 0x7000
)

// GetMcusel Select IO MUX function for this signal. 0: Select Function 1; 1: Select Function 2; etc.
func (r *RegisterGpioType) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpioFieldMcuselMask) >> RegisterGpioFieldMcuselShift)
}

// SetMcusel Select IO MUX function for this signal. 0: Select Function 1; 1: Select Function 2; etc.
func (r *RegisterGpioType) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpioFieldMcuselMask)|(uint32(value)<<RegisterGpioFieldMcuselShift))
}

const (
	RegisterGpioFieldFilterenShift = 15
	RegisterGpioFieldFilterenMask  = 0x8000
)

// GetFilteren Enable filter for pin input signals. 1: Filter enabled; 2: Filter disabled.
func (r *RegisterGpioType) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioFieldFilterenMask) != 0
}

// SetFilteren Enable filter for pin input signals. 1: Filter enabled; 2: Filter disabled.
func (r *RegisterGpioType) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpioFieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpioFieldFilterenMask)
	}
}

// RegisterDateType IO MUX Version Control Register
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
	RegisterDateFieldRegdateShift = 0
	RegisterDateFieldRegdateMask  = 0xfffffff
)

// GetRegdate Version control register
func (r *RegisterDateType) GetRegdate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldRegdateMask) >> RegisterDateFieldRegdateShift)
}

// SetRegdate Version control register
func (r *RegisterDateType) SetRegdate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldRegdateMask)|(uint32(value)<<RegisterDateFieldRegdateShift))
}
