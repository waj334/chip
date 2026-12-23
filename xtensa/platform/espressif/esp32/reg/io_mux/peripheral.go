//go:build xtensa && lx6 && atomics && (esp32 || esp32qemu)

package io_mux

import (
	"unsafe"
	"volatile"
)

var (
	IoMux = (*_ioMux)(unsafe.Pointer(uintptr(0x3ff49000)))
)

type _ioMux struct {
	Pinctrl RegisterPinctrlType
	Gpio36  RegisterGpio36Type
	Gpio37  RegisterGpio37Type
	Gpio38  RegisterGpio38Type
	Gpio39  RegisterGpio39Type
	Gpio34  RegisterGpio34Type
	Gpio35  RegisterGpio35Type
	Gpio32  RegisterGpio32Type
	Gpio33  RegisterGpio33Type
	Gpio25  RegisterGpio25Type
	Gpio26  RegisterGpio26Type
	Gpio27  RegisterGpio27Type
	Gpio14  RegisterGpio14Type
	Gpio12  RegisterGpio12Type
	Gpio13  RegisterGpio13Type
	Gpio15  RegisterGpio15Type
	Gpio2   RegisterGpio2Type
	Gpio0   RegisterGpio0Type
	Gpio4   RegisterGpio4Type
	Gpio16  RegisterGpio16Type
	Gpio17  RegisterGpio17Type
	Gpio9   RegisterGpio9Type
	Gpio10  RegisterGpio10Type
	Gpio11  RegisterGpio11Type
	Gpio6   RegisterGpio6Type
	Gpio7   RegisterGpio7Type
	Gpio8   RegisterGpio8Type
	Gpio5   RegisterGpio5Type
	Gpio18  RegisterGpio18Type
	Gpio19  RegisterGpio19Type
	Gpio20  RegisterGpio20Type
	Gpio21  RegisterGpio21Type
	Gpio22  RegisterGpio22Type
	Gpio3   RegisterGpio3Type
	Gpio1   RegisterGpio1Type
	Gpio23  RegisterGpio23Type
	Gpio24  RegisterGpio24Type
}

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
	RegisterPinctrlFieldClk1Shift = 0
	RegisterPinctrlFieldClk1Mask  = 0xf
)

// GetClk1 If you want to output clock for I2S0 to: CLK_OUT1, then set PIN_CTRL[3:0] = 0x0; CLK_OUT2, then set PIN_CTRL[3:0] = 0x0 and PIN_CTRL[7:4] = 0x0; CLK_OUT3, then set PIN_CTRL[3:0] = 0x0 and PIN_CTRL[11:8] = 0x0. If you want to output clock for I2S1 to: CLK_OUT1, then set PIN_CTRL[3:0] = 0xF; CLK_OUT2, then set PIN_CTRL[3:0] = 0xF and PIN_CTRL[7:4] = 0x0; CLK_OUT3, then set PIN_CTRL[3:0] = 0xF and PIN_CTRL[11:8] = 0x0.
func (r *RegisterPinctrlType) GetClk1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPinctrlFieldClk1Mask) >> RegisterPinctrlFieldClk1Shift)
}

// SetClk1 If you want to output clock for I2S0 to: CLK_OUT1, then set PIN_CTRL[3:0] = 0x0; CLK_OUT2, then set PIN_CTRL[3:0] = 0x0 and PIN_CTRL[7:4] = 0x0; CLK_OUT3, then set PIN_CTRL[3:0] = 0x0 and PIN_CTRL[11:8] = 0x0. If you want to output clock for I2S1 to: CLK_OUT1, then set PIN_CTRL[3:0] = 0xF; CLK_OUT2, then set PIN_CTRL[3:0] = 0xF and PIN_CTRL[7:4] = 0x0; CLK_OUT3, then set PIN_CTRL[3:0] = 0xF and PIN_CTRL[11:8] = 0x0.
func (r *RegisterPinctrlType) SetClk1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPinctrlFieldClk1Mask)|(uint32(value)<<RegisterPinctrlFieldClk1Shift))
}

const (
	RegisterPinctrlFieldClk2Shift = 4
	RegisterPinctrlFieldClk2Mask  = 0xf0
)

// GetClk2 If you want to output clock for I2S0 to: CLK_OUT1, then set PIN_CTRL[3:0] = 0x0; CLK_OUT2, then set PIN_CTRL[3:0] = 0x0 and PIN_CTRL[7:4] = 0x0; CLK_OUT3, then set PIN_CTRL[3:0] = 0x0 and PIN_CTRL[11:8] = 0x0. If you want to output clock for I2S1 to: CLK_OUT1, then set PIN_CTRL[3:0] = 0xF; CLK_OUT2, then set PIN_CTRL[3:0] = 0xF and PIN_CTRL[7:4] = 0x0; CLK_OUT3, then set PIN_CTRL[3:0] = 0xF and PIN_CTRL[11:8] = 0x0.
func (r *RegisterPinctrlType) GetClk2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPinctrlFieldClk2Mask) >> RegisterPinctrlFieldClk2Shift)
}

// SetClk2 If you want to output clock for I2S0 to: CLK_OUT1, then set PIN_CTRL[3:0] = 0x0; CLK_OUT2, then set PIN_CTRL[3:0] = 0x0 and PIN_CTRL[7:4] = 0x0; CLK_OUT3, then set PIN_CTRL[3:0] = 0x0 and PIN_CTRL[11:8] = 0x0. If you want to output clock for I2S1 to: CLK_OUT1, then set PIN_CTRL[3:0] = 0xF; CLK_OUT2, then set PIN_CTRL[3:0] = 0xF and PIN_CTRL[7:4] = 0x0; CLK_OUT3, then set PIN_CTRL[3:0] = 0xF and PIN_CTRL[11:8] = 0x0.
func (r *RegisterPinctrlType) SetClk2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPinctrlFieldClk2Mask)|(uint32(value)<<RegisterPinctrlFieldClk2Shift))
}

const (
	RegisterPinctrlFieldClk3Shift = 8
	RegisterPinctrlFieldClk3Mask  = 0xf00
)

// GetClk3 If you want to output clock for I2S0 to: CLK_OUT1, then set PIN_CTRL[3:0] = 0x0; CLK_OUT2, then set PIN_CTRL[3:0] = 0x0 and PIN_CTRL[7:4] = 0x0; CLK_OUT3, then set PIN_CTRL[3:0] = 0x0 and PIN_CTRL[11:8] = 0x0. If you want to output clock for I2S1 to: CLK_OUT1, then set PIN_CTRL[3:0] = 0xF; CLK_OUT2, then set PIN_CTRL[3:0] = 0xF and PIN_CTRL[7:4] = 0x0; CLK_OUT3, then set PIN_CTRL[3:0] = 0xF and PIN_CTRL[11:8] = 0x0.
func (r *RegisterPinctrlType) GetClk3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPinctrlFieldClk3Mask) >> RegisterPinctrlFieldClk3Shift)
}

// SetClk3 If you want to output clock for I2S0 to: CLK_OUT1, then set PIN_CTRL[3:0] = 0x0; CLK_OUT2, then set PIN_CTRL[3:0] = 0x0 and PIN_CTRL[7:4] = 0x0; CLK_OUT3, then set PIN_CTRL[3:0] = 0x0 and PIN_CTRL[11:8] = 0x0. If you want to output clock for I2S1 to: CLK_OUT1, then set PIN_CTRL[3:0] = 0xF; CLK_OUT2, then set PIN_CTRL[3:0] = 0xF and PIN_CTRL[7:4] = 0x0; CLK_OUT3, then set PIN_CTRL[3:0] = 0xF and PIN_CTRL[11:8] = 0x0.
func (r *RegisterPinctrlType) SetClk3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPinctrlFieldClk3Mask)|(uint32(value)<<RegisterPinctrlFieldClk3Shift))
}

type RegisterGpio36Type uint32

func (r *RegisterGpio36Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio36Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio36Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio36Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio36Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio36FieldMcuoeShift = 0
	RegisterGpio36FieldMcuoeMask  = 0x1
)

// GetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio36Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio36FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio36Type) SetMcuoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio36FieldMcuoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio36FieldMcuoeMask)
	}
}

const (
	RegisterGpio36FieldSlpselShift = 1
	RegisterGpio36FieldSlpselMask  = 0x2
)

// GetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio36Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio36FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio36Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio36FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio36FieldSlpselMask)
	}
}

const (
	RegisterGpio36FieldMcuwpdShift = 2
	RegisterGpio36FieldMcuwpdMask  = 0x4
)

// GetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio36Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio36FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio36Type) SetMcuwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio36FieldMcuwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio36FieldMcuwpdMask)
	}
}

const (
	RegisterGpio36FieldMcuwpuShift = 3
	RegisterGpio36FieldMcuwpuMask  = 0x8
)

// GetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio36Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio36FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio36Type) SetMcuwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio36FieldMcuwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio36FieldMcuwpuMask)
	}
}

const (
	RegisterGpio36FieldMcuieShift = 4
	RegisterGpio36FieldMcuieMask  = 0x10
)

// GetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio36Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio36FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio36Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio36FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio36FieldMcuieMask)
	}
}

const (
	RegisterGpio36FieldMcudrvShift = 5
	RegisterGpio36FieldMcudrvMask  = 0x60
)

// GetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio36Type) GetMcudrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio36FieldMcudrvMask) >> RegisterGpio36FieldMcudrvShift)
}

// SetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio36Type) SetMcudrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio36FieldMcudrvMask)|(uint32(value)<<RegisterGpio36FieldMcudrvShift))
}

const (
	RegisterGpio36FieldFunwpdShift = 7
	RegisterGpio36FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio36Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio36FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio36Type) SetFunwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio36FieldFunwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio36FieldFunwpdMask)
	}
}

const (
	RegisterGpio36FieldFunwpuShift = 8
	RegisterGpio36FieldFunwpuMask  = 0x100
)

// GetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio36Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio36FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio36Type) SetFunwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio36FieldFunwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio36FieldFunwpuMask)
	}
}

const (
	RegisterGpio36FieldFunieShift = 9
	RegisterGpio36FieldFunieMask  = 0x200
)

// GetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio36Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio36FieldFunieMask) != 0
}

// SetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio36Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio36FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio36FieldFunieMask)
	}
}

const (
	RegisterGpio36FieldFundrvShift = 10
	RegisterGpio36FieldFundrvMask  = 0xc00
)

// GetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio36Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio36FieldFundrvMask) >> RegisterGpio36FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio36Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio36FieldFundrvMask)|(uint32(value)<<RegisterGpio36FieldFundrvShift))
}

const (
	RegisterGpio36FieldMcuselShift = 12
	RegisterGpio36FieldMcuselMask  = 0x7000
)

// GetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio36Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio36FieldMcuselMask) >> RegisterGpio36FieldMcuselShift)
}

// SetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio36Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio36FieldMcuselMask)|(uint32(value)<<RegisterGpio36FieldMcuselShift))
}

type RegisterGpio37Type uint32

func (r *RegisterGpio37Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio37Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio37Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio37Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio37Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio37FieldMcuoeShift = 0
	RegisterGpio37FieldMcuoeMask  = 0x1
)

// GetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio37Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio37FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio37Type) SetMcuoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio37FieldMcuoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio37FieldMcuoeMask)
	}
}

const (
	RegisterGpio37FieldSlpselShift = 1
	RegisterGpio37FieldSlpselMask  = 0x2
)

// GetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio37Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio37FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio37Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio37FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio37FieldSlpselMask)
	}
}

const (
	RegisterGpio37FieldMcuwpdShift = 2
	RegisterGpio37FieldMcuwpdMask  = 0x4
)

// GetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio37Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio37FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio37Type) SetMcuwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio37FieldMcuwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio37FieldMcuwpdMask)
	}
}

const (
	RegisterGpio37FieldMcuwpuShift = 3
	RegisterGpio37FieldMcuwpuMask  = 0x8
)

// GetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio37Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio37FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio37Type) SetMcuwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio37FieldMcuwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio37FieldMcuwpuMask)
	}
}

const (
	RegisterGpio37FieldMcuieShift = 4
	RegisterGpio37FieldMcuieMask  = 0x10
)

// GetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio37Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio37FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio37Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio37FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio37FieldMcuieMask)
	}
}

const (
	RegisterGpio37FieldMcudrvShift = 5
	RegisterGpio37FieldMcudrvMask  = 0x60
)

// GetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio37Type) GetMcudrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio37FieldMcudrvMask) >> RegisterGpio37FieldMcudrvShift)
}

// SetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio37Type) SetMcudrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio37FieldMcudrvMask)|(uint32(value)<<RegisterGpio37FieldMcudrvShift))
}

const (
	RegisterGpio37FieldFunwpdShift = 7
	RegisterGpio37FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio37Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio37FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio37Type) SetFunwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio37FieldFunwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio37FieldFunwpdMask)
	}
}

const (
	RegisterGpio37FieldFunwpuShift = 8
	RegisterGpio37FieldFunwpuMask  = 0x100
)

// GetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio37Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio37FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio37Type) SetFunwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio37FieldFunwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio37FieldFunwpuMask)
	}
}

const (
	RegisterGpio37FieldFunieShift = 9
	RegisterGpio37FieldFunieMask  = 0x200
)

// GetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio37Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio37FieldFunieMask) != 0
}

// SetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio37Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio37FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio37FieldFunieMask)
	}
}

const (
	RegisterGpio37FieldFundrvShift = 10
	RegisterGpio37FieldFundrvMask  = 0xc00
)

// GetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio37Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio37FieldFundrvMask) >> RegisterGpio37FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio37Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio37FieldFundrvMask)|(uint32(value)<<RegisterGpio37FieldFundrvShift))
}

const (
	RegisterGpio37FieldMcuselShift = 12
	RegisterGpio37FieldMcuselMask  = 0x7000
)

// GetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio37Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio37FieldMcuselMask) >> RegisterGpio37FieldMcuselShift)
}

// SetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio37Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio37FieldMcuselMask)|(uint32(value)<<RegisterGpio37FieldMcuselShift))
}

type RegisterGpio38Type uint32

func (r *RegisterGpio38Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio38Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio38Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio38Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio38Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio38FieldMcuoeShift = 0
	RegisterGpio38FieldMcuoeMask  = 0x1
)

// GetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio38Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio38FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio38Type) SetMcuoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio38FieldMcuoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio38FieldMcuoeMask)
	}
}

const (
	RegisterGpio38FieldSlpselShift = 1
	RegisterGpio38FieldSlpselMask  = 0x2
)

// GetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio38Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio38FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio38Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio38FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio38FieldSlpselMask)
	}
}

const (
	RegisterGpio38FieldMcuwpdShift = 2
	RegisterGpio38FieldMcuwpdMask  = 0x4
)

// GetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio38Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio38FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio38Type) SetMcuwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio38FieldMcuwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio38FieldMcuwpdMask)
	}
}

const (
	RegisterGpio38FieldMcuwpuShift = 3
	RegisterGpio38FieldMcuwpuMask  = 0x8
)

// GetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio38Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio38FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio38Type) SetMcuwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio38FieldMcuwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio38FieldMcuwpuMask)
	}
}

const (
	RegisterGpio38FieldMcuieShift = 4
	RegisterGpio38FieldMcuieMask  = 0x10
)

// GetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio38Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio38FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio38Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio38FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio38FieldMcuieMask)
	}
}

const (
	RegisterGpio38FieldMcudrvShift = 5
	RegisterGpio38FieldMcudrvMask  = 0x60
)

// GetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio38Type) GetMcudrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio38FieldMcudrvMask) >> RegisterGpio38FieldMcudrvShift)
}

// SetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio38Type) SetMcudrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio38FieldMcudrvMask)|(uint32(value)<<RegisterGpio38FieldMcudrvShift))
}

const (
	RegisterGpio38FieldFunwpdShift = 7
	RegisterGpio38FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio38Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio38FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio38Type) SetFunwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio38FieldFunwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio38FieldFunwpdMask)
	}
}

const (
	RegisterGpio38FieldFunwpuShift = 8
	RegisterGpio38FieldFunwpuMask  = 0x100
)

// GetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio38Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio38FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio38Type) SetFunwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio38FieldFunwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio38FieldFunwpuMask)
	}
}

const (
	RegisterGpio38FieldFunieShift = 9
	RegisterGpio38FieldFunieMask  = 0x200
)

// GetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio38Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio38FieldFunieMask) != 0
}

// SetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio38Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio38FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio38FieldFunieMask)
	}
}

const (
	RegisterGpio38FieldFundrvShift = 10
	RegisterGpio38FieldFundrvMask  = 0xc00
)

// GetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio38Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio38FieldFundrvMask) >> RegisterGpio38FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio38Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio38FieldFundrvMask)|(uint32(value)<<RegisterGpio38FieldFundrvShift))
}

const (
	RegisterGpio38FieldMcuselShift = 12
	RegisterGpio38FieldMcuselMask  = 0x7000
)

// GetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio38Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio38FieldMcuselMask) >> RegisterGpio38FieldMcuselShift)
}

// SetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio38Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio38FieldMcuselMask)|(uint32(value)<<RegisterGpio38FieldMcuselShift))
}

type RegisterGpio39Type uint32

func (r *RegisterGpio39Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio39Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio39Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio39Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio39Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio39FieldMcuoeShift = 0
	RegisterGpio39FieldMcuoeMask  = 0x1
)

// GetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio39Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio39FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio39Type) SetMcuoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio39FieldMcuoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio39FieldMcuoeMask)
	}
}

const (
	RegisterGpio39FieldSlpselShift = 1
	RegisterGpio39FieldSlpselMask  = 0x2
)

// GetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio39Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio39FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio39Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio39FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio39FieldSlpselMask)
	}
}

const (
	RegisterGpio39FieldMcuwpdShift = 2
	RegisterGpio39FieldMcuwpdMask  = 0x4
)

// GetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio39Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio39FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio39Type) SetMcuwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio39FieldMcuwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio39FieldMcuwpdMask)
	}
}

const (
	RegisterGpio39FieldMcuwpuShift = 3
	RegisterGpio39FieldMcuwpuMask  = 0x8
)

// GetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio39Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio39FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio39Type) SetMcuwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio39FieldMcuwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio39FieldMcuwpuMask)
	}
}

const (
	RegisterGpio39FieldMcuieShift = 4
	RegisterGpio39FieldMcuieMask  = 0x10
)

// GetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio39Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio39FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio39Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio39FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio39FieldMcuieMask)
	}
}

const (
	RegisterGpio39FieldMcudrvShift = 5
	RegisterGpio39FieldMcudrvMask  = 0x60
)

// GetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio39Type) GetMcudrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio39FieldMcudrvMask) >> RegisterGpio39FieldMcudrvShift)
}

// SetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio39Type) SetMcudrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio39FieldMcudrvMask)|(uint32(value)<<RegisterGpio39FieldMcudrvShift))
}

const (
	RegisterGpio39FieldFunwpdShift = 7
	RegisterGpio39FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio39Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio39FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio39Type) SetFunwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio39FieldFunwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio39FieldFunwpdMask)
	}
}

const (
	RegisterGpio39FieldFunwpuShift = 8
	RegisterGpio39FieldFunwpuMask  = 0x100
)

// GetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio39Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio39FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio39Type) SetFunwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio39FieldFunwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio39FieldFunwpuMask)
	}
}

const (
	RegisterGpio39FieldFunieShift = 9
	RegisterGpio39FieldFunieMask  = 0x200
)

// GetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio39Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio39FieldFunieMask) != 0
}

// SetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio39Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio39FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio39FieldFunieMask)
	}
}

const (
	RegisterGpio39FieldFundrvShift = 10
	RegisterGpio39FieldFundrvMask  = 0xc00
)

// GetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio39Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio39FieldFundrvMask) >> RegisterGpio39FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio39Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio39FieldFundrvMask)|(uint32(value)<<RegisterGpio39FieldFundrvShift))
}

const (
	RegisterGpio39FieldMcuselShift = 12
	RegisterGpio39FieldMcuselMask  = 0x7000
)

// GetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio39Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio39FieldMcuselMask) >> RegisterGpio39FieldMcuselShift)
}

// SetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio39Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio39FieldMcuselMask)|(uint32(value)<<RegisterGpio39FieldMcuselShift))
}

type RegisterGpio34Type uint32

func (r *RegisterGpio34Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio34Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio34Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio34Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio34Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio34FieldMcuoeShift = 0
	RegisterGpio34FieldMcuoeMask  = 0x1
)

// GetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio34Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio34FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio34Type) SetMcuoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio34FieldMcuoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio34FieldMcuoeMask)
	}
}

const (
	RegisterGpio34FieldSlpselShift = 1
	RegisterGpio34FieldSlpselMask  = 0x2
)

// GetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio34Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio34FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio34Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio34FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio34FieldSlpselMask)
	}
}

const (
	RegisterGpio34FieldMcuwpdShift = 2
	RegisterGpio34FieldMcuwpdMask  = 0x4
)

// GetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio34Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio34FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio34Type) SetMcuwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio34FieldMcuwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio34FieldMcuwpdMask)
	}
}

const (
	RegisterGpio34FieldMcuwpuShift = 3
	RegisterGpio34FieldMcuwpuMask  = 0x8
)

// GetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio34Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio34FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio34Type) SetMcuwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio34FieldMcuwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio34FieldMcuwpuMask)
	}
}

const (
	RegisterGpio34FieldMcuieShift = 4
	RegisterGpio34FieldMcuieMask  = 0x10
)

// GetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio34Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio34FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio34Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio34FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio34FieldMcuieMask)
	}
}

const (
	RegisterGpio34FieldMcudrvShift = 5
	RegisterGpio34FieldMcudrvMask  = 0x60
)

// GetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio34Type) GetMcudrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio34FieldMcudrvMask) >> RegisterGpio34FieldMcudrvShift)
}

// SetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio34Type) SetMcudrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio34FieldMcudrvMask)|(uint32(value)<<RegisterGpio34FieldMcudrvShift))
}

const (
	RegisterGpio34FieldFunwpdShift = 7
	RegisterGpio34FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio34Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio34FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio34Type) SetFunwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio34FieldFunwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio34FieldFunwpdMask)
	}
}

const (
	RegisterGpio34FieldFunwpuShift = 8
	RegisterGpio34FieldFunwpuMask  = 0x100
)

// GetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio34Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio34FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio34Type) SetFunwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio34FieldFunwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio34FieldFunwpuMask)
	}
}

const (
	RegisterGpio34FieldFunieShift = 9
	RegisterGpio34FieldFunieMask  = 0x200
)

// GetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio34Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio34FieldFunieMask) != 0
}

// SetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio34Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio34FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio34FieldFunieMask)
	}
}

const (
	RegisterGpio34FieldFundrvShift = 10
	RegisterGpio34FieldFundrvMask  = 0xc00
)

// GetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio34Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio34FieldFundrvMask) >> RegisterGpio34FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio34Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio34FieldFundrvMask)|(uint32(value)<<RegisterGpio34FieldFundrvShift))
}

const (
	RegisterGpio34FieldMcuselShift = 12
	RegisterGpio34FieldMcuselMask  = 0x7000
)

// GetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio34Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio34FieldMcuselMask) >> RegisterGpio34FieldMcuselShift)
}

// SetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio34Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio34FieldMcuselMask)|(uint32(value)<<RegisterGpio34FieldMcuselShift))
}

type RegisterGpio35Type uint32

func (r *RegisterGpio35Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio35Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio35Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio35Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio35Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio35FieldMcuoeShift = 0
	RegisterGpio35FieldMcuoeMask  = 0x1
)

// GetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio35Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio35FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio35Type) SetMcuoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio35FieldMcuoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio35FieldMcuoeMask)
	}
}

const (
	RegisterGpio35FieldSlpselShift = 1
	RegisterGpio35FieldSlpselMask  = 0x2
)

// GetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio35Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio35FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio35Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio35FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio35FieldSlpselMask)
	}
}

const (
	RegisterGpio35FieldMcuwpdShift = 2
	RegisterGpio35FieldMcuwpdMask  = 0x4
)

// GetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio35Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio35FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio35Type) SetMcuwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio35FieldMcuwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio35FieldMcuwpdMask)
	}
}

const (
	RegisterGpio35FieldMcuwpuShift = 3
	RegisterGpio35FieldMcuwpuMask  = 0x8
)

// GetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio35Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio35FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio35Type) SetMcuwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio35FieldMcuwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio35FieldMcuwpuMask)
	}
}

const (
	RegisterGpio35FieldMcuieShift = 4
	RegisterGpio35FieldMcuieMask  = 0x10
)

// GetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio35Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio35FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio35Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio35FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio35FieldMcuieMask)
	}
}

const (
	RegisterGpio35FieldMcudrvShift = 5
	RegisterGpio35FieldMcudrvMask  = 0x60
)

// GetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio35Type) GetMcudrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio35FieldMcudrvMask) >> RegisterGpio35FieldMcudrvShift)
}

// SetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio35Type) SetMcudrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio35FieldMcudrvMask)|(uint32(value)<<RegisterGpio35FieldMcudrvShift))
}

const (
	RegisterGpio35FieldFunwpdShift = 7
	RegisterGpio35FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio35Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio35FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio35Type) SetFunwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio35FieldFunwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio35FieldFunwpdMask)
	}
}

const (
	RegisterGpio35FieldFunwpuShift = 8
	RegisterGpio35FieldFunwpuMask  = 0x100
)

// GetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio35Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio35FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio35Type) SetFunwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio35FieldFunwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio35FieldFunwpuMask)
	}
}

const (
	RegisterGpio35FieldFunieShift = 9
	RegisterGpio35FieldFunieMask  = 0x200
)

// GetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio35Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio35FieldFunieMask) != 0
}

// SetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio35Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio35FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio35FieldFunieMask)
	}
}

const (
	RegisterGpio35FieldFundrvShift = 10
	RegisterGpio35FieldFundrvMask  = 0xc00
)

// GetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio35Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio35FieldFundrvMask) >> RegisterGpio35FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio35Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio35FieldFundrvMask)|(uint32(value)<<RegisterGpio35FieldFundrvShift))
}

const (
	RegisterGpio35FieldMcuselShift = 12
	RegisterGpio35FieldMcuselMask  = 0x7000
)

// GetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio35Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio35FieldMcuselMask) >> RegisterGpio35FieldMcuselShift)
}

// SetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio35Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio35FieldMcuselMask)|(uint32(value)<<RegisterGpio35FieldMcuselShift))
}

type RegisterGpio32Type uint32

func (r *RegisterGpio32Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio32Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio32Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio32Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio32Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio32FieldMcuoeShift = 0
	RegisterGpio32FieldMcuoeMask  = 0x1
)

// GetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio32Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio32FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio32Type) SetMcuoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio32FieldMcuoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio32FieldMcuoeMask)
	}
}

const (
	RegisterGpio32FieldSlpselShift = 1
	RegisterGpio32FieldSlpselMask  = 0x2
)

// GetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio32Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio32FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio32Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio32FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio32FieldSlpselMask)
	}
}

const (
	RegisterGpio32FieldMcuwpdShift = 2
	RegisterGpio32FieldMcuwpdMask  = 0x4
)

// GetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio32Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio32FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio32Type) SetMcuwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio32FieldMcuwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio32FieldMcuwpdMask)
	}
}

const (
	RegisterGpio32FieldMcuwpuShift = 3
	RegisterGpio32FieldMcuwpuMask  = 0x8
)

// GetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio32Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio32FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio32Type) SetMcuwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio32FieldMcuwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio32FieldMcuwpuMask)
	}
}

const (
	RegisterGpio32FieldMcuieShift = 4
	RegisterGpio32FieldMcuieMask  = 0x10
)

// GetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio32Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio32FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio32Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio32FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio32FieldMcuieMask)
	}
}

const (
	RegisterGpio32FieldMcudrvShift = 5
	RegisterGpio32FieldMcudrvMask  = 0x60
)

// GetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio32Type) GetMcudrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio32FieldMcudrvMask) >> RegisterGpio32FieldMcudrvShift)
}

// SetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio32Type) SetMcudrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio32FieldMcudrvMask)|(uint32(value)<<RegisterGpio32FieldMcudrvShift))
}

const (
	RegisterGpio32FieldFunwpdShift = 7
	RegisterGpio32FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio32Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio32FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio32Type) SetFunwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio32FieldFunwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio32FieldFunwpdMask)
	}
}

const (
	RegisterGpio32FieldFunwpuShift = 8
	RegisterGpio32FieldFunwpuMask  = 0x100
)

// GetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio32Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio32FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio32Type) SetFunwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio32FieldFunwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio32FieldFunwpuMask)
	}
}

const (
	RegisterGpio32FieldFunieShift = 9
	RegisterGpio32FieldFunieMask  = 0x200
)

// GetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio32Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio32FieldFunieMask) != 0
}

// SetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio32Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio32FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio32FieldFunieMask)
	}
}

const (
	RegisterGpio32FieldFundrvShift = 10
	RegisterGpio32FieldFundrvMask  = 0xc00
)

// GetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio32Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio32FieldFundrvMask) >> RegisterGpio32FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio32Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio32FieldFundrvMask)|(uint32(value)<<RegisterGpio32FieldFundrvShift))
}

const (
	RegisterGpio32FieldMcuselShift = 12
	RegisterGpio32FieldMcuselMask  = 0x7000
)

// GetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio32Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio32FieldMcuselMask) >> RegisterGpio32FieldMcuselShift)
}

// SetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio32Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio32FieldMcuselMask)|(uint32(value)<<RegisterGpio32FieldMcuselShift))
}

type RegisterGpio33Type uint32

func (r *RegisterGpio33Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio33Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio33Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio33Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio33Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio33FieldMcuoeShift = 0
	RegisterGpio33FieldMcuoeMask  = 0x1
)

// GetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio33Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio33FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio33Type) SetMcuoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio33FieldMcuoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio33FieldMcuoeMask)
	}
}

const (
	RegisterGpio33FieldSlpselShift = 1
	RegisterGpio33FieldSlpselMask  = 0x2
)

// GetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio33Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio33FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio33Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio33FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio33FieldSlpselMask)
	}
}

const (
	RegisterGpio33FieldMcuwpdShift = 2
	RegisterGpio33FieldMcuwpdMask  = 0x4
)

// GetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio33Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio33FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio33Type) SetMcuwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio33FieldMcuwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio33FieldMcuwpdMask)
	}
}

const (
	RegisterGpio33FieldMcuwpuShift = 3
	RegisterGpio33FieldMcuwpuMask  = 0x8
)

// GetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio33Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio33FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio33Type) SetMcuwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio33FieldMcuwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio33FieldMcuwpuMask)
	}
}

const (
	RegisterGpio33FieldMcuieShift = 4
	RegisterGpio33FieldMcuieMask  = 0x10
)

// GetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio33Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio33FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio33Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio33FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio33FieldMcuieMask)
	}
}

const (
	RegisterGpio33FieldMcudrvShift = 5
	RegisterGpio33FieldMcudrvMask  = 0x60
)

// GetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio33Type) GetMcudrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio33FieldMcudrvMask) >> RegisterGpio33FieldMcudrvShift)
}

// SetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio33Type) SetMcudrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio33FieldMcudrvMask)|(uint32(value)<<RegisterGpio33FieldMcudrvShift))
}

const (
	RegisterGpio33FieldFunwpdShift = 7
	RegisterGpio33FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio33Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio33FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio33Type) SetFunwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio33FieldFunwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio33FieldFunwpdMask)
	}
}

const (
	RegisterGpio33FieldFunwpuShift = 8
	RegisterGpio33FieldFunwpuMask  = 0x100
)

// GetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio33Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio33FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio33Type) SetFunwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio33FieldFunwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio33FieldFunwpuMask)
	}
}

const (
	RegisterGpio33FieldFunieShift = 9
	RegisterGpio33FieldFunieMask  = 0x200
)

// GetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio33Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio33FieldFunieMask) != 0
}

// SetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio33Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio33FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio33FieldFunieMask)
	}
}

const (
	RegisterGpio33FieldFundrvShift = 10
	RegisterGpio33FieldFundrvMask  = 0xc00
)

// GetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio33Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio33FieldFundrvMask) >> RegisterGpio33FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio33Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio33FieldFundrvMask)|(uint32(value)<<RegisterGpio33FieldFundrvShift))
}

const (
	RegisterGpio33FieldMcuselShift = 12
	RegisterGpio33FieldMcuselMask  = 0x7000
)

// GetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio33Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio33FieldMcuselMask) >> RegisterGpio33FieldMcuselShift)
}

// SetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio33Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio33FieldMcuselMask)|(uint32(value)<<RegisterGpio33FieldMcuselShift))
}

type RegisterGpio25Type uint32

func (r *RegisterGpio25Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio25Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio25Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio25Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio25Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio25FieldMcuoeShift = 0
	RegisterGpio25FieldMcuoeMask  = 0x1
)

// GetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio25Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio25FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio25Type) SetMcuoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio25FieldMcuoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio25FieldMcuoeMask)
	}
}

const (
	RegisterGpio25FieldSlpselShift = 1
	RegisterGpio25FieldSlpselMask  = 0x2
)

// GetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio25Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio25FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio25Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio25FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio25FieldSlpselMask)
	}
}

const (
	RegisterGpio25FieldMcuwpdShift = 2
	RegisterGpio25FieldMcuwpdMask  = 0x4
)

// GetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio25Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio25FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio25Type) SetMcuwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio25FieldMcuwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio25FieldMcuwpdMask)
	}
}

const (
	RegisterGpio25FieldMcuwpuShift = 3
	RegisterGpio25FieldMcuwpuMask  = 0x8
)

// GetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio25Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio25FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio25Type) SetMcuwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio25FieldMcuwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio25FieldMcuwpuMask)
	}
}

const (
	RegisterGpio25FieldMcuieShift = 4
	RegisterGpio25FieldMcuieMask  = 0x10
)

// GetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio25Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio25FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio25Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio25FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio25FieldMcuieMask)
	}
}

const (
	RegisterGpio25FieldMcudrvShift = 5
	RegisterGpio25FieldMcudrvMask  = 0x60
)

// GetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio25Type) GetMcudrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio25FieldMcudrvMask) >> RegisterGpio25FieldMcudrvShift)
}

// SetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio25Type) SetMcudrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio25FieldMcudrvMask)|(uint32(value)<<RegisterGpio25FieldMcudrvShift))
}

const (
	RegisterGpio25FieldFunwpdShift = 7
	RegisterGpio25FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio25Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio25FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio25Type) SetFunwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio25FieldFunwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio25FieldFunwpdMask)
	}
}

const (
	RegisterGpio25FieldFunwpuShift = 8
	RegisterGpio25FieldFunwpuMask  = 0x100
)

// GetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio25Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio25FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio25Type) SetFunwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio25FieldFunwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio25FieldFunwpuMask)
	}
}

const (
	RegisterGpio25FieldFunieShift = 9
	RegisterGpio25FieldFunieMask  = 0x200
)

// GetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio25Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio25FieldFunieMask) != 0
}

// SetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio25Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio25FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio25FieldFunieMask)
	}
}

const (
	RegisterGpio25FieldFundrvShift = 10
	RegisterGpio25FieldFundrvMask  = 0xc00
)

// GetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio25Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio25FieldFundrvMask) >> RegisterGpio25FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio25Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio25FieldFundrvMask)|(uint32(value)<<RegisterGpio25FieldFundrvShift))
}

const (
	RegisterGpio25FieldMcuselShift = 12
	RegisterGpio25FieldMcuselMask  = 0x7000
)

// GetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio25Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio25FieldMcuselMask) >> RegisterGpio25FieldMcuselShift)
}

// SetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio25Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio25FieldMcuselMask)|(uint32(value)<<RegisterGpio25FieldMcuselShift))
}

type RegisterGpio26Type uint32

func (r *RegisterGpio26Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio26Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio26Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio26Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio26Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio26FieldMcuoeShift = 0
	RegisterGpio26FieldMcuoeMask  = 0x1
)

// GetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio26Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio26FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio26Type) SetMcuoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio26FieldMcuoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio26FieldMcuoeMask)
	}
}

const (
	RegisterGpio26FieldSlpselShift = 1
	RegisterGpio26FieldSlpselMask  = 0x2
)

// GetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio26Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio26FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio26Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio26FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio26FieldSlpselMask)
	}
}

const (
	RegisterGpio26FieldMcuwpdShift = 2
	RegisterGpio26FieldMcuwpdMask  = 0x4
)

// GetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio26Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio26FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio26Type) SetMcuwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio26FieldMcuwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio26FieldMcuwpdMask)
	}
}

const (
	RegisterGpio26FieldMcuwpuShift = 3
	RegisterGpio26FieldMcuwpuMask  = 0x8
)

// GetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio26Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio26FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio26Type) SetMcuwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio26FieldMcuwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio26FieldMcuwpuMask)
	}
}

const (
	RegisterGpio26FieldMcuieShift = 4
	RegisterGpio26FieldMcuieMask  = 0x10
)

// GetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio26Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio26FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio26Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio26FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio26FieldMcuieMask)
	}
}

const (
	RegisterGpio26FieldMcudrvShift = 5
	RegisterGpio26FieldMcudrvMask  = 0x60
)

// GetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio26Type) GetMcudrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio26FieldMcudrvMask) >> RegisterGpio26FieldMcudrvShift)
}

// SetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio26Type) SetMcudrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio26FieldMcudrvMask)|(uint32(value)<<RegisterGpio26FieldMcudrvShift))
}

const (
	RegisterGpio26FieldFunwpdShift = 7
	RegisterGpio26FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio26Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio26FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio26Type) SetFunwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio26FieldFunwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio26FieldFunwpdMask)
	}
}

const (
	RegisterGpio26FieldFunwpuShift = 8
	RegisterGpio26FieldFunwpuMask  = 0x100
)

// GetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio26Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio26FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio26Type) SetFunwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio26FieldFunwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio26FieldFunwpuMask)
	}
}

const (
	RegisterGpio26FieldFunieShift = 9
	RegisterGpio26FieldFunieMask  = 0x200
)

// GetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio26Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio26FieldFunieMask) != 0
}

// SetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio26Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio26FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio26FieldFunieMask)
	}
}

const (
	RegisterGpio26FieldFundrvShift = 10
	RegisterGpio26FieldFundrvMask  = 0xc00
)

// GetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio26Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio26FieldFundrvMask) >> RegisterGpio26FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio26Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio26FieldFundrvMask)|(uint32(value)<<RegisterGpio26FieldFundrvShift))
}

const (
	RegisterGpio26FieldMcuselShift = 12
	RegisterGpio26FieldMcuselMask  = 0x7000
)

// GetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio26Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio26FieldMcuselMask) >> RegisterGpio26FieldMcuselShift)
}

// SetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio26Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio26FieldMcuselMask)|(uint32(value)<<RegisterGpio26FieldMcuselShift))
}

type RegisterGpio27Type uint32

func (r *RegisterGpio27Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio27Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio27Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio27Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio27Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio27FieldMcuoeShift = 0
	RegisterGpio27FieldMcuoeMask  = 0x1
)

// GetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio27Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio27FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio27Type) SetMcuoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio27FieldMcuoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio27FieldMcuoeMask)
	}
}

const (
	RegisterGpio27FieldSlpselShift = 1
	RegisterGpio27FieldSlpselMask  = 0x2
)

// GetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio27Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio27FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio27Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio27FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio27FieldSlpselMask)
	}
}

const (
	RegisterGpio27FieldMcuwpdShift = 2
	RegisterGpio27FieldMcuwpdMask  = 0x4
)

// GetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio27Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio27FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio27Type) SetMcuwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio27FieldMcuwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio27FieldMcuwpdMask)
	}
}

const (
	RegisterGpio27FieldMcuwpuShift = 3
	RegisterGpio27FieldMcuwpuMask  = 0x8
)

// GetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio27Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio27FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio27Type) SetMcuwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio27FieldMcuwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio27FieldMcuwpuMask)
	}
}

const (
	RegisterGpio27FieldMcuieShift = 4
	RegisterGpio27FieldMcuieMask  = 0x10
)

// GetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio27Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio27FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio27Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio27FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio27FieldMcuieMask)
	}
}

const (
	RegisterGpio27FieldMcudrvShift = 5
	RegisterGpio27FieldMcudrvMask  = 0x60
)

// GetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio27Type) GetMcudrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio27FieldMcudrvMask) >> RegisterGpio27FieldMcudrvShift)
}

// SetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio27Type) SetMcudrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio27FieldMcudrvMask)|(uint32(value)<<RegisterGpio27FieldMcudrvShift))
}

const (
	RegisterGpio27FieldFunwpdShift = 7
	RegisterGpio27FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio27Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio27FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio27Type) SetFunwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio27FieldFunwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio27FieldFunwpdMask)
	}
}

const (
	RegisterGpio27FieldFunwpuShift = 8
	RegisterGpio27FieldFunwpuMask  = 0x100
)

// GetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio27Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio27FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio27Type) SetFunwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio27FieldFunwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio27FieldFunwpuMask)
	}
}

const (
	RegisterGpio27FieldFunieShift = 9
	RegisterGpio27FieldFunieMask  = 0x200
)

// GetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio27Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio27FieldFunieMask) != 0
}

// SetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio27Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio27FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio27FieldFunieMask)
	}
}

const (
	RegisterGpio27FieldFundrvShift = 10
	RegisterGpio27FieldFundrvMask  = 0xc00
)

// GetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio27Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio27FieldFundrvMask) >> RegisterGpio27FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio27Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio27FieldFundrvMask)|(uint32(value)<<RegisterGpio27FieldFundrvShift))
}

const (
	RegisterGpio27FieldMcuselShift = 12
	RegisterGpio27FieldMcuselMask  = 0x7000
)

// GetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio27Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio27FieldMcuselMask) >> RegisterGpio27FieldMcuselShift)
}

// SetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio27Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio27FieldMcuselMask)|(uint32(value)<<RegisterGpio27FieldMcuselShift))
}

type RegisterGpio14Type uint32

func (r *RegisterGpio14Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio14Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio14Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio14Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio14Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio14FieldMcuoeShift = 0
	RegisterGpio14FieldMcuoeMask  = 0x1
)

// GetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio14Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio14FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio14Type) SetMcuoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio14FieldMcuoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio14FieldMcuoeMask)
	}
}

const (
	RegisterGpio14FieldSlpselShift = 1
	RegisterGpio14FieldSlpselMask  = 0x2
)

// GetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio14Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio14FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio14Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio14FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio14FieldSlpselMask)
	}
}

const (
	RegisterGpio14FieldMcuwpdShift = 2
	RegisterGpio14FieldMcuwpdMask  = 0x4
)

// GetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio14Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio14FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio14Type) SetMcuwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio14FieldMcuwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio14FieldMcuwpdMask)
	}
}

const (
	RegisterGpio14FieldMcuwpuShift = 3
	RegisterGpio14FieldMcuwpuMask  = 0x8
)

// GetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio14Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio14FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio14Type) SetMcuwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio14FieldMcuwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio14FieldMcuwpuMask)
	}
}

const (
	RegisterGpio14FieldMcuieShift = 4
	RegisterGpio14FieldMcuieMask  = 0x10
)

// GetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio14Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio14FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio14Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio14FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio14FieldMcuieMask)
	}
}

const (
	RegisterGpio14FieldMcudrvShift = 5
	RegisterGpio14FieldMcudrvMask  = 0x60
)

// GetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio14Type) GetMcudrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio14FieldMcudrvMask) >> RegisterGpio14FieldMcudrvShift)
}

// SetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio14Type) SetMcudrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio14FieldMcudrvMask)|(uint32(value)<<RegisterGpio14FieldMcudrvShift))
}

const (
	RegisterGpio14FieldFunwpdShift = 7
	RegisterGpio14FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio14Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio14FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio14Type) SetFunwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio14FieldFunwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio14FieldFunwpdMask)
	}
}

const (
	RegisterGpio14FieldFunwpuShift = 8
	RegisterGpio14FieldFunwpuMask  = 0x100
)

// GetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio14Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio14FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio14Type) SetFunwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio14FieldFunwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio14FieldFunwpuMask)
	}
}

const (
	RegisterGpio14FieldFunieShift = 9
	RegisterGpio14FieldFunieMask  = 0x200
)

// GetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio14Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio14FieldFunieMask) != 0
}

// SetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio14Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio14FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio14FieldFunieMask)
	}
}

const (
	RegisterGpio14FieldFundrvShift = 10
	RegisterGpio14FieldFundrvMask  = 0xc00
)

// GetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio14Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio14FieldFundrvMask) >> RegisterGpio14FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio14Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio14FieldFundrvMask)|(uint32(value)<<RegisterGpio14FieldFundrvShift))
}

const (
	RegisterGpio14FieldMcuselShift = 12
	RegisterGpio14FieldMcuselMask  = 0x7000
)

// GetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio14Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio14FieldMcuselMask) >> RegisterGpio14FieldMcuselShift)
}

// SetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio14Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio14FieldMcuselMask)|(uint32(value)<<RegisterGpio14FieldMcuselShift))
}

type RegisterGpio12Type uint32

func (r *RegisterGpio12Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio12Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio12Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio12Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio12Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio12FieldMcuoeShift = 0
	RegisterGpio12FieldMcuoeMask  = 0x1
)

// GetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio12Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio12FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio12Type) SetMcuoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio12FieldMcuoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio12FieldMcuoeMask)
	}
}

const (
	RegisterGpio12FieldSlpselShift = 1
	RegisterGpio12FieldSlpselMask  = 0x2
)

// GetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio12Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio12FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio12Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio12FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio12FieldSlpselMask)
	}
}

const (
	RegisterGpio12FieldMcuwpdShift = 2
	RegisterGpio12FieldMcuwpdMask  = 0x4
)

// GetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio12Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio12FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio12Type) SetMcuwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio12FieldMcuwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio12FieldMcuwpdMask)
	}
}

const (
	RegisterGpio12FieldMcuwpuShift = 3
	RegisterGpio12FieldMcuwpuMask  = 0x8
)

// GetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio12Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio12FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio12Type) SetMcuwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio12FieldMcuwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio12FieldMcuwpuMask)
	}
}

const (
	RegisterGpio12FieldMcuieShift = 4
	RegisterGpio12FieldMcuieMask  = 0x10
)

// GetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio12Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio12FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio12Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio12FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio12FieldMcuieMask)
	}
}

const (
	RegisterGpio12FieldMcudrvShift = 5
	RegisterGpio12FieldMcudrvMask  = 0x60
)

// GetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio12Type) GetMcudrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio12FieldMcudrvMask) >> RegisterGpio12FieldMcudrvShift)
}

// SetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio12Type) SetMcudrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio12FieldMcudrvMask)|(uint32(value)<<RegisterGpio12FieldMcudrvShift))
}

const (
	RegisterGpio12FieldFunwpdShift = 7
	RegisterGpio12FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio12Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio12FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio12Type) SetFunwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio12FieldFunwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio12FieldFunwpdMask)
	}
}

const (
	RegisterGpio12FieldFunwpuShift = 8
	RegisterGpio12FieldFunwpuMask  = 0x100
)

// GetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio12Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio12FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio12Type) SetFunwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio12FieldFunwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio12FieldFunwpuMask)
	}
}

const (
	RegisterGpio12FieldFunieShift = 9
	RegisterGpio12FieldFunieMask  = 0x200
)

// GetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio12Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio12FieldFunieMask) != 0
}

// SetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio12Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio12FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio12FieldFunieMask)
	}
}

const (
	RegisterGpio12FieldFundrvShift = 10
	RegisterGpio12FieldFundrvMask  = 0xc00
)

// GetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio12Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio12FieldFundrvMask) >> RegisterGpio12FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio12Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio12FieldFundrvMask)|(uint32(value)<<RegisterGpio12FieldFundrvShift))
}

const (
	RegisterGpio12FieldMcuselShift = 12
	RegisterGpio12FieldMcuselMask  = 0x7000
)

// GetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio12Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio12FieldMcuselMask) >> RegisterGpio12FieldMcuselShift)
}

// SetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio12Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio12FieldMcuselMask)|(uint32(value)<<RegisterGpio12FieldMcuselShift))
}

type RegisterGpio13Type uint32

func (r *RegisterGpio13Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio13Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio13Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio13Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio13Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio13FieldMcuoeShift = 0
	RegisterGpio13FieldMcuoeMask  = 0x1
)

// GetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio13Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio13FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio13Type) SetMcuoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio13FieldMcuoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio13FieldMcuoeMask)
	}
}

const (
	RegisterGpio13FieldSlpselShift = 1
	RegisterGpio13FieldSlpselMask  = 0x2
)

// GetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio13Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio13FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio13Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio13FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio13FieldSlpselMask)
	}
}

const (
	RegisterGpio13FieldMcuwpdShift = 2
	RegisterGpio13FieldMcuwpdMask  = 0x4
)

// GetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio13Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio13FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio13Type) SetMcuwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio13FieldMcuwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio13FieldMcuwpdMask)
	}
}

const (
	RegisterGpio13FieldMcuwpuShift = 3
	RegisterGpio13FieldMcuwpuMask  = 0x8
)

// GetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio13Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio13FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio13Type) SetMcuwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio13FieldMcuwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio13FieldMcuwpuMask)
	}
}

const (
	RegisterGpio13FieldMcuieShift = 4
	RegisterGpio13FieldMcuieMask  = 0x10
)

// GetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio13Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio13FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio13Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio13FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio13FieldMcuieMask)
	}
}

const (
	RegisterGpio13FieldMcudrvShift = 5
	RegisterGpio13FieldMcudrvMask  = 0x60
)

// GetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio13Type) GetMcudrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio13FieldMcudrvMask) >> RegisterGpio13FieldMcudrvShift)
}

// SetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio13Type) SetMcudrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio13FieldMcudrvMask)|(uint32(value)<<RegisterGpio13FieldMcudrvShift))
}

const (
	RegisterGpio13FieldFunwpdShift = 7
	RegisterGpio13FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio13Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio13FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio13Type) SetFunwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio13FieldFunwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio13FieldFunwpdMask)
	}
}

const (
	RegisterGpio13FieldFunwpuShift = 8
	RegisterGpio13FieldFunwpuMask  = 0x100
)

// GetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio13Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio13FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio13Type) SetFunwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio13FieldFunwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio13FieldFunwpuMask)
	}
}

const (
	RegisterGpio13FieldFunieShift = 9
	RegisterGpio13FieldFunieMask  = 0x200
)

// GetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio13Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio13FieldFunieMask) != 0
}

// SetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio13Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio13FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio13FieldFunieMask)
	}
}

const (
	RegisterGpio13FieldFundrvShift = 10
	RegisterGpio13FieldFundrvMask  = 0xc00
)

// GetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio13Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio13FieldFundrvMask) >> RegisterGpio13FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio13Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio13FieldFundrvMask)|(uint32(value)<<RegisterGpio13FieldFundrvShift))
}

const (
	RegisterGpio13FieldMcuselShift = 12
	RegisterGpio13FieldMcuselMask  = 0x7000
)

// GetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio13Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio13FieldMcuselMask) >> RegisterGpio13FieldMcuselShift)
}

// SetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio13Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio13FieldMcuselMask)|(uint32(value)<<RegisterGpio13FieldMcuselShift))
}

type RegisterGpio15Type uint32

func (r *RegisterGpio15Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio15Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio15Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio15Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio15Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio15FieldMcuoeShift = 0
	RegisterGpio15FieldMcuoeMask  = 0x1
)

// GetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio15Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio15FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio15Type) SetMcuoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio15FieldMcuoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio15FieldMcuoeMask)
	}
}

const (
	RegisterGpio15FieldSlpselShift = 1
	RegisterGpio15FieldSlpselMask  = 0x2
)

// GetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio15Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio15FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio15Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio15FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio15FieldSlpselMask)
	}
}

const (
	RegisterGpio15FieldMcuwpdShift = 2
	RegisterGpio15FieldMcuwpdMask  = 0x4
)

// GetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio15Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio15FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio15Type) SetMcuwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio15FieldMcuwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio15FieldMcuwpdMask)
	}
}

const (
	RegisterGpio15FieldMcuwpuShift = 3
	RegisterGpio15FieldMcuwpuMask  = 0x8
)

// GetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio15Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio15FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio15Type) SetMcuwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio15FieldMcuwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio15FieldMcuwpuMask)
	}
}

const (
	RegisterGpio15FieldMcuieShift = 4
	RegisterGpio15FieldMcuieMask  = 0x10
)

// GetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio15Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio15FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio15Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio15FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio15FieldMcuieMask)
	}
}

const (
	RegisterGpio15FieldMcudrvShift = 5
	RegisterGpio15FieldMcudrvMask  = 0x60
)

// GetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio15Type) GetMcudrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio15FieldMcudrvMask) >> RegisterGpio15FieldMcudrvShift)
}

// SetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio15Type) SetMcudrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio15FieldMcudrvMask)|(uint32(value)<<RegisterGpio15FieldMcudrvShift))
}

const (
	RegisterGpio15FieldFunwpdShift = 7
	RegisterGpio15FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio15Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio15FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio15Type) SetFunwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio15FieldFunwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio15FieldFunwpdMask)
	}
}

const (
	RegisterGpio15FieldFunwpuShift = 8
	RegisterGpio15FieldFunwpuMask  = 0x100
)

// GetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio15Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio15FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio15Type) SetFunwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio15FieldFunwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio15FieldFunwpuMask)
	}
}

const (
	RegisterGpio15FieldFunieShift = 9
	RegisterGpio15FieldFunieMask  = 0x200
)

// GetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio15Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio15FieldFunieMask) != 0
}

// SetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio15Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio15FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio15FieldFunieMask)
	}
}

const (
	RegisterGpio15FieldFundrvShift = 10
	RegisterGpio15FieldFundrvMask  = 0xc00
)

// GetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio15Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio15FieldFundrvMask) >> RegisterGpio15FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio15Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio15FieldFundrvMask)|(uint32(value)<<RegisterGpio15FieldFundrvShift))
}

const (
	RegisterGpio15FieldMcuselShift = 12
	RegisterGpio15FieldMcuselMask  = 0x7000
)

// GetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio15Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio15FieldMcuselMask) >> RegisterGpio15FieldMcuselShift)
}

// SetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio15Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio15FieldMcuselMask)|(uint32(value)<<RegisterGpio15FieldMcuselShift))
}

type RegisterGpio2Type uint32

func (r *RegisterGpio2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio2FieldMcuoeShift = 0
	RegisterGpio2FieldMcuoeMask  = 0x1
)

// GetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio2Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio2FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio2Type) SetMcuoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio2FieldMcuoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio2FieldMcuoeMask)
	}
}

const (
	RegisterGpio2FieldSlpselShift = 1
	RegisterGpio2FieldSlpselMask  = 0x2
)

// GetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio2Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio2FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio2Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio2FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio2FieldSlpselMask)
	}
}

const (
	RegisterGpio2FieldMcuwpdShift = 2
	RegisterGpio2FieldMcuwpdMask  = 0x4
)

// GetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio2Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio2FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio2Type) SetMcuwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio2FieldMcuwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio2FieldMcuwpdMask)
	}
}

const (
	RegisterGpio2FieldMcuwpuShift = 3
	RegisterGpio2FieldMcuwpuMask  = 0x8
)

// GetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio2Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio2FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio2Type) SetMcuwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio2FieldMcuwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio2FieldMcuwpuMask)
	}
}

const (
	RegisterGpio2FieldMcuieShift = 4
	RegisterGpio2FieldMcuieMask  = 0x10
)

// GetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio2Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio2FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio2Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio2FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio2FieldMcuieMask)
	}
}

const (
	RegisterGpio2FieldMcudrvShift = 5
	RegisterGpio2FieldMcudrvMask  = 0x60
)

// GetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio2Type) GetMcudrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio2FieldMcudrvMask) >> RegisterGpio2FieldMcudrvShift)
}

// SetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio2Type) SetMcudrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio2FieldMcudrvMask)|(uint32(value)<<RegisterGpio2FieldMcudrvShift))
}

const (
	RegisterGpio2FieldFunwpdShift = 7
	RegisterGpio2FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio2Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio2FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio2Type) SetFunwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio2FieldFunwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio2FieldFunwpdMask)
	}
}

const (
	RegisterGpio2FieldFunwpuShift = 8
	RegisterGpio2FieldFunwpuMask  = 0x100
)

// GetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio2Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio2FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio2Type) SetFunwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio2FieldFunwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio2FieldFunwpuMask)
	}
}

const (
	RegisterGpio2FieldFunieShift = 9
	RegisterGpio2FieldFunieMask  = 0x200
)

// GetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio2Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio2FieldFunieMask) != 0
}

// SetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio2Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio2FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio2FieldFunieMask)
	}
}

const (
	RegisterGpio2FieldFundrvShift = 10
	RegisterGpio2FieldFundrvMask  = 0xc00
)

// GetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio2Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio2FieldFundrvMask) >> RegisterGpio2FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio2Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio2FieldFundrvMask)|(uint32(value)<<RegisterGpio2FieldFundrvShift))
}

const (
	RegisterGpio2FieldMcuselShift = 12
	RegisterGpio2FieldMcuselMask  = 0x7000
)

// GetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio2Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio2FieldMcuselMask) >> RegisterGpio2FieldMcuselShift)
}

// SetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio2Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio2FieldMcuselMask)|(uint32(value)<<RegisterGpio2FieldMcuselShift))
}

type RegisterGpio0Type uint32

func (r *RegisterGpio0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio0FieldMcuoeShift = 0
	RegisterGpio0FieldMcuoeMask  = 0x1
)

// GetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio0Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio0FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio0Type) SetMcuoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio0FieldMcuoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio0FieldMcuoeMask)
	}
}

const (
	RegisterGpio0FieldSlpselShift = 1
	RegisterGpio0FieldSlpselMask  = 0x2
)

// GetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio0Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio0FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio0Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio0FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio0FieldSlpselMask)
	}
}

const (
	RegisterGpio0FieldMcuwpdShift = 2
	RegisterGpio0FieldMcuwpdMask  = 0x4
)

// GetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio0Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio0FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio0Type) SetMcuwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio0FieldMcuwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio0FieldMcuwpdMask)
	}
}

const (
	RegisterGpio0FieldMcuwpuShift = 3
	RegisterGpio0FieldMcuwpuMask  = 0x8
)

// GetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio0Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio0FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio0Type) SetMcuwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio0FieldMcuwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio0FieldMcuwpuMask)
	}
}

const (
	RegisterGpio0FieldMcuieShift = 4
	RegisterGpio0FieldMcuieMask  = 0x10
)

// GetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio0Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio0FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio0Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio0FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio0FieldMcuieMask)
	}
}

const (
	RegisterGpio0FieldMcudrvShift = 5
	RegisterGpio0FieldMcudrvMask  = 0x60
)

// GetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio0Type) GetMcudrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio0FieldMcudrvMask) >> RegisterGpio0FieldMcudrvShift)
}

// SetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio0Type) SetMcudrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio0FieldMcudrvMask)|(uint32(value)<<RegisterGpio0FieldMcudrvShift))
}

const (
	RegisterGpio0FieldFunwpdShift = 7
	RegisterGpio0FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio0Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio0FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio0Type) SetFunwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio0FieldFunwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio0FieldFunwpdMask)
	}
}

const (
	RegisterGpio0FieldFunwpuShift = 8
	RegisterGpio0FieldFunwpuMask  = 0x100
)

// GetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio0Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio0FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio0Type) SetFunwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio0FieldFunwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio0FieldFunwpuMask)
	}
}

const (
	RegisterGpio0FieldFunieShift = 9
	RegisterGpio0FieldFunieMask  = 0x200
)

// GetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio0Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio0FieldFunieMask) != 0
}

// SetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio0Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio0FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio0FieldFunieMask)
	}
}

const (
	RegisterGpio0FieldFundrvShift = 10
	RegisterGpio0FieldFundrvMask  = 0xc00
)

// GetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio0Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio0FieldFundrvMask) >> RegisterGpio0FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio0Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio0FieldFundrvMask)|(uint32(value)<<RegisterGpio0FieldFundrvShift))
}

const (
	RegisterGpio0FieldMcuselShift = 12
	RegisterGpio0FieldMcuselMask  = 0x7000
)

// GetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio0Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio0FieldMcuselMask) >> RegisterGpio0FieldMcuselShift)
}

// SetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio0Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio0FieldMcuselMask)|(uint32(value)<<RegisterGpio0FieldMcuselShift))
}

type RegisterGpio4Type uint32

func (r *RegisterGpio4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio4FieldMcuoeShift = 0
	RegisterGpio4FieldMcuoeMask  = 0x1
)

// GetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio4Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio4FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio4Type) SetMcuoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio4FieldMcuoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio4FieldMcuoeMask)
	}
}

const (
	RegisterGpio4FieldSlpselShift = 1
	RegisterGpio4FieldSlpselMask  = 0x2
)

// GetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio4Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio4FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio4Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio4FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio4FieldSlpselMask)
	}
}

const (
	RegisterGpio4FieldMcuwpdShift = 2
	RegisterGpio4FieldMcuwpdMask  = 0x4
)

// GetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio4Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio4FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio4Type) SetMcuwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio4FieldMcuwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio4FieldMcuwpdMask)
	}
}

const (
	RegisterGpio4FieldMcuwpuShift = 3
	RegisterGpio4FieldMcuwpuMask  = 0x8
)

// GetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio4Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio4FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio4Type) SetMcuwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio4FieldMcuwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio4FieldMcuwpuMask)
	}
}

const (
	RegisterGpio4FieldMcuieShift = 4
	RegisterGpio4FieldMcuieMask  = 0x10
)

// GetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio4Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio4FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio4Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio4FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio4FieldMcuieMask)
	}
}

const (
	RegisterGpio4FieldMcudrvShift = 5
	RegisterGpio4FieldMcudrvMask  = 0x60
)

// GetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio4Type) GetMcudrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio4FieldMcudrvMask) >> RegisterGpio4FieldMcudrvShift)
}

// SetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio4Type) SetMcudrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio4FieldMcudrvMask)|(uint32(value)<<RegisterGpio4FieldMcudrvShift))
}

const (
	RegisterGpio4FieldFunwpdShift = 7
	RegisterGpio4FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio4Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio4FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio4Type) SetFunwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio4FieldFunwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio4FieldFunwpdMask)
	}
}

const (
	RegisterGpio4FieldFunwpuShift = 8
	RegisterGpio4FieldFunwpuMask  = 0x100
)

// GetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio4Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio4FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio4Type) SetFunwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio4FieldFunwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio4FieldFunwpuMask)
	}
}

const (
	RegisterGpio4FieldFunieShift = 9
	RegisterGpio4FieldFunieMask  = 0x200
)

// GetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio4Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio4FieldFunieMask) != 0
}

// SetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio4Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio4FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio4FieldFunieMask)
	}
}

const (
	RegisterGpio4FieldFundrvShift = 10
	RegisterGpio4FieldFundrvMask  = 0xc00
)

// GetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio4Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio4FieldFundrvMask) >> RegisterGpio4FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio4Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio4FieldFundrvMask)|(uint32(value)<<RegisterGpio4FieldFundrvShift))
}

const (
	RegisterGpio4FieldMcuselShift = 12
	RegisterGpio4FieldMcuselMask  = 0x7000
)

// GetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio4Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio4FieldMcuselMask) >> RegisterGpio4FieldMcuselShift)
}

// SetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio4Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio4FieldMcuselMask)|(uint32(value)<<RegisterGpio4FieldMcuselShift))
}

type RegisterGpio16Type uint32

func (r *RegisterGpio16Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio16Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio16Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio16Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio16Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio16FieldMcuoeShift = 0
	RegisterGpio16FieldMcuoeMask  = 0x1
)

// GetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio16Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio16FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio16Type) SetMcuoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio16FieldMcuoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio16FieldMcuoeMask)
	}
}

const (
	RegisterGpio16FieldSlpselShift = 1
	RegisterGpio16FieldSlpselMask  = 0x2
)

// GetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio16Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio16FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio16Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio16FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio16FieldSlpselMask)
	}
}

const (
	RegisterGpio16FieldMcuwpdShift = 2
	RegisterGpio16FieldMcuwpdMask  = 0x4
)

// GetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio16Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio16FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio16Type) SetMcuwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio16FieldMcuwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio16FieldMcuwpdMask)
	}
}

const (
	RegisterGpio16FieldMcuwpuShift = 3
	RegisterGpio16FieldMcuwpuMask  = 0x8
)

// GetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio16Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio16FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio16Type) SetMcuwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio16FieldMcuwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio16FieldMcuwpuMask)
	}
}

const (
	RegisterGpio16FieldMcuieShift = 4
	RegisterGpio16FieldMcuieMask  = 0x10
)

// GetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio16Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio16FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio16Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio16FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio16FieldMcuieMask)
	}
}

const (
	RegisterGpio16FieldMcudrvShift = 5
	RegisterGpio16FieldMcudrvMask  = 0x60
)

// GetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio16Type) GetMcudrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio16FieldMcudrvMask) >> RegisterGpio16FieldMcudrvShift)
}

// SetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio16Type) SetMcudrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio16FieldMcudrvMask)|(uint32(value)<<RegisterGpio16FieldMcudrvShift))
}

const (
	RegisterGpio16FieldFunwpdShift = 7
	RegisterGpio16FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio16Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio16FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio16Type) SetFunwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio16FieldFunwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio16FieldFunwpdMask)
	}
}

const (
	RegisterGpio16FieldFunwpuShift = 8
	RegisterGpio16FieldFunwpuMask  = 0x100
)

// GetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio16Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio16FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio16Type) SetFunwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio16FieldFunwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio16FieldFunwpuMask)
	}
}

const (
	RegisterGpio16FieldFunieShift = 9
	RegisterGpio16FieldFunieMask  = 0x200
)

// GetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio16Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio16FieldFunieMask) != 0
}

// SetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio16Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio16FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio16FieldFunieMask)
	}
}

const (
	RegisterGpio16FieldFundrvShift = 10
	RegisterGpio16FieldFundrvMask  = 0xc00
)

// GetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio16Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio16FieldFundrvMask) >> RegisterGpio16FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio16Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio16FieldFundrvMask)|(uint32(value)<<RegisterGpio16FieldFundrvShift))
}

const (
	RegisterGpio16FieldMcuselShift = 12
	RegisterGpio16FieldMcuselMask  = 0x7000
)

// GetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio16Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio16FieldMcuselMask) >> RegisterGpio16FieldMcuselShift)
}

// SetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio16Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio16FieldMcuselMask)|(uint32(value)<<RegisterGpio16FieldMcuselShift))
}

type RegisterGpio17Type uint32

func (r *RegisterGpio17Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio17Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio17Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio17Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio17Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio17FieldMcuoeShift = 0
	RegisterGpio17FieldMcuoeMask  = 0x1
)

// GetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio17Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio17FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio17Type) SetMcuoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio17FieldMcuoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio17FieldMcuoeMask)
	}
}

const (
	RegisterGpio17FieldSlpselShift = 1
	RegisterGpio17FieldSlpselMask  = 0x2
)

// GetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio17Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio17FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio17Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio17FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio17FieldSlpselMask)
	}
}

const (
	RegisterGpio17FieldMcuwpdShift = 2
	RegisterGpio17FieldMcuwpdMask  = 0x4
)

// GetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio17Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio17FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio17Type) SetMcuwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio17FieldMcuwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio17FieldMcuwpdMask)
	}
}

const (
	RegisterGpio17FieldMcuwpuShift = 3
	RegisterGpio17FieldMcuwpuMask  = 0x8
)

// GetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio17Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio17FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio17Type) SetMcuwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio17FieldMcuwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio17FieldMcuwpuMask)
	}
}

const (
	RegisterGpio17FieldMcuieShift = 4
	RegisterGpio17FieldMcuieMask  = 0x10
)

// GetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio17Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio17FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio17Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio17FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio17FieldMcuieMask)
	}
}

const (
	RegisterGpio17FieldMcudrvShift = 5
	RegisterGpio17FieldMcudrvMask  = 0x60
)

// GetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio17Type) GetMcudrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio17FieldMcudrvMask) >> RegisterGpio17FieldMcudrvShift)
}

// SetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio17Type) SetMcudrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio17FieldMcudrvMask)|(uint32(value)<<RegisterGpio17FieldMcudrvShift))
}

const (
	RegisterGpio17FieldFunwpdShift = 7
	RegisterGpio17FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio17Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio17FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio17Type) SetFunwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio17FieldFunwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio17FieldFunwpdMask)
	}
}

const (
	RegisterGpio17FieldFunwpuShift = 8
	RegisterGpio17FieldFunwpuMask  = 0x100
)

// GetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio17Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio17FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio17Type) SetFunwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio17FieldFunwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio17FieldFunwpuMask)
	}
}

const (
	RegisterGpio17FieldFunieShift = 9
	RegisterGpio17FieldFunieMask  = 0x200
)

// GetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio17Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio17FieldFunieMask) != 0
}

// SetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio17Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio17FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio17FieldFunieMask)
	}
}

const (
	RegisterGpio17FieldFundrvShift = 10
	RegisterGpio17FieldFundrvMask  = 0xc00
)

// GetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio17Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio17FieldFundrvMask) >> RegisterGpio17FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio17Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio17FieldFundrvMask)|(uint32(value)<<RegisterGpio17FieldFundrvShift))
}

const (
	RegisterGpio17FieldMcuselShift = 12
	RegisterGpio17FieldMcuselMask  = 0x7000
)

// GetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio17Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio17FieldMcuselMask) >> RegisterGpio17FieldMcuselShift)
}

// SetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio17Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio17FieldMcuselMask)|(uint32(value)<<RegisterGpio17FieldMcuselShift))
}

type RegisterGpio9Type uint32

func (r *RegisterGpio9Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio9Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio9Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio9Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio9Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio9FieldMcuoeShift = 0
	RegisterGpio9FieldMcuoeMask  = 0x1
)

// GetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio9Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio9FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio9Type) SetMcuoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio9FieldMcuoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio9FieldMcuoeMask)
	}
}

const (
	RegisterGpio9FieldSlpselShift = 1
	RegisterGpio9FieldSlpselMask  = 0x2
)

// GetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio9Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio9FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio9Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio9FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio9FieldSlpselMask)
	}
}

const (
	RegisterGpio9FieldMcuwpdShift = 2
	RegisterGpio9FieldMcuwpdMask  = 0x4
)

// GetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio9Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio9FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio9Type) SetMcuwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio9FieldMcuwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio9FieldMcuwpdMask)
	}
}

const (
	RegisterGpio9FieldMcuwpuShift = 3
	RegisterGpio9FieldMcuwpuMask  = 0x8
)

// GetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio9Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio9FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio9Type) SetMcuwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio9FieldMcuwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio9FieldMcuwpuMask)
	}
}

const (
	RegisterGpio9FieldMcuieShift = 4
	RegisterGpio9FieldMcuieMask  = 0x10
)

// GetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio9Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio9FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio9Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio9FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio9FieldMcuieMask)
	}
}

const (
	RegisterGpio9FieldMcudrvShift = 5
	RegisterGpio9FieldMcudrvMask  = 0x60
)

// GetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio9Type) GetMcudrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio9FieldMcudrvMask) >> RegisterGpio9FieldMcudrvShift)
}

// SetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio9Type) SetMcudrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio9FieldMcudrvMask)|(uint32(value)<<RegisterGpio9FieldMcudrvShift))
}

const (
	RegisterGpio9FieldFunwpdShift = 7
	RegisterGpio9FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio9Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio9FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio9Type) SetFunwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio9FieldFunwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio9FieldFunwpdMask)
	}
}

const (
	RegisterGpio9FieldFunwpuShift = 8
	RegisterGpio9FieldFunwpuMask  = 0x100
)

// GetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio9Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio9FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio9Type) SetFunwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio9FieldFunwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio9FieldFunwpuMask)
	}
}

const (
	RegisterGpio9FieldFunieShift = 9
	RegisterGpio9FieldFunieMask  = 0x200
)

// GetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio9Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio9FieldFunieMask) != 0
}

// SetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio9Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio9FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio9FieldFunieMask)
	}
}

const (
	RegisterGpio9FieldFundrvShift = 10
	RegisterGpio9FieldFundrvMask  = 0xc00
)

// GetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio9Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio9FieldFundrvMask) >> RegisterGpio9FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio9Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio9FieldFundrvMask)|(uint32(value)<<RegisterGpio9FieldFundrvShift))
}

const (
	RegisterGpio9FieldMcuselShift = 12
	RegisterGpio9FieldMcuselMask  = 0x7000
)

// GetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio9Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio9FieldMcuselMask) >> RegisterGpio9FieldMcuselShift)
}

// SetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio9Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio9FieldMcuselMask)|(uint32(value)<<RegisterGpio9FieldMcuselShift))
}

type RegisterGpio10Type uint32

func (r *RegisterGpio10Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio10Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio10Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio10Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio10Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio10FieldMcuoeShift = 0
	RegisterGpio10FieldMcuoeMask  = 0x1
)

// GetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio10Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio10FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio10Type) SetMcuoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio10FieldMcuoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio10FieldMcuoeMask)
	}
}

const (
	RegisterGpio10FieldSlpselShift = 1
	RegisterGpio10FieldSlpselMask  = 0x2
)

// GetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio10Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio10FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio10Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio10FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio10FieldSlpselMask)
	}
}

const (
	RegisterGpio10FieldMcuwpdShift = 2
	RegisterGpio10FieldMcuwpdMask  = 0x4
)

// GetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio10Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio10FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio10Type) SetMcuwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio10FieldMcuwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio10FieldMcuwpdMask)
	}
}

const (
	RegisterGpio10FieldMcuwpuShift = 3
	RegisterGpio10FieldMcuwpuMask  = 0x8
)

// GetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio10Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio10FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio10Type) SetMcuwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio10FieldMcuwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio10FieldMcuwpuMask)
	}
}

const (
	RegisterGpio10FieldMcuieShift = 4
	RegisterGpio10FieldMcuieMask  = 0x10
)

// GetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio10Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio10FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio10Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio10FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio10FieldMcuieMask)
	}
}

const (
	RegisterGpio10FieldMcudrvShift = 5
	RegisterGpio10FieldMcudrvMask  = 0x60
)

// GetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio10Type) GetMcudrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio10FieldMcudrvMask) >> RegisterGpio10FieldMcudrvShift)
}

// SetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio10Type) SetMcudrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio10FieldMcudrvMask)|(uint32(value)<<RegisterGpio10FieldMcudrvShift))
}

const (
	RegisterGpio10FieldFunwpdShift = 7
	RegisterGpio10FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio10Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio10FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio10Type) SetFunwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio10FieldFunwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio10FieldFunwpdMask)
	}
}

const (
	RegisterGpio10FieldFunwpuShift = 8
	RegisterGpio10FieldFunwpuMask  = 0x100
)

// GetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio10Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio10FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio10Type) SetFunwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio10FieldFunwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio10FieldFunwpuMask)
	}
}

const (
	RegisterGpio10FieldFunieShift = 9
	RegisterGpio10FieldFunieMask  = 0x200
)

// GetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio10Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio10FieldFunieMask) != 0
}

// SetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio10Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio10FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio10FieldFunieMask)
	}
}

const (
	RegisterGpio10FieldFundrvShift = 10
	RegisterGpio10FieldFundrvMask  = 0xc00
)

// GetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio10Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio10FieldFundrvMask) >> RegisterGpio10FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio10Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio10FieldFundrvMask)|(uint32(value)<<RegisterGpio10FieldFundrvShift))
}

const (
	RegisterGpio10FieldMcuselShift = 12
	RegisterGpio10FieldMcuselMask  = 0x7000
)

// GetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio10Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio10FieldMcuselMask) >> RegisterGpio10FieldMcuselShift)
}

// SetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio10Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio10FieldMcuselMask)|(uint32(value)<<RegisterGpio10FieldMcuselShift))
}

type RegisterGpio11Type uint32

func (r *RegisterGpio11Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio11Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio11Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio11Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio11Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio11FieldMcuoeShift = 0
	RegisterGpio11FieldMcuoeMask  = 0x1
)

// GetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio11Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio11FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio11Type) SetMcuoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio11FieldMcuoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio11FieldMcuoeMask)
	}
}

const (
	RegisterGpio11FieldSlpselShift = 1
	RegisterGpio11FieldSlpselMask  = 0x2
)

// GetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio11Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio11FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio11Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio11FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio11FieldSlpselMask)
	}
}

const (
	RegisterGpio11FieldMcuwpdShift = 2
	RegisterGpio11FieldMcuwpdMask  = 0x4
)

// GetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio11Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio11FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio11Type) SetMcuwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio11FieldMcuwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio11FieldMcuwpdMask)
	}
}

const (
	RegisterGpio11FieldMcuwpuShift = 3
	RegisterGpio11FieldMcuwpuMask  = 0x8
)

// GetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio11Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio11FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio11Type) SetMcuwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio11FieldMcuwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio11FieldMcuwpuMask)
	}
}

const (
	RegisterGpio11FieldMcuieShift = 4
	RegisterGpio11FieldMcuieMask  = 0x10
)

// GetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio11Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio11FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio11Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio11FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio11FieldMcuieMask)
	}
}

const (
	RegisterGpio11FieldMcudrvShift = 5
	RegisterGpio11FieldMcudrvMask  = 0x60
)

// GetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio11Type) GetMcudrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio11FieldMcudrvMask) >> RegisterGpio11FieldMcudrvShift)
}

// SetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio11Type) SetMcudrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio11FieldMcudrvMask)|(uint32(value)<<RegisterGpio11FieldMcudrvShift))
}

const (
	RegisterGpio11FieldFunwpdShift = 7
	RegisterGpio11FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio11Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio11FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio11Type) SetFunwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio11FieldFunwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio11FieldFunwpdMask)
	}
}

const (
	RegisterGpio11FieldFunwpuShift = 8
	RegisterGpio11FieldFunwpuMask  = 0x100
)

// GetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio11Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio11FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio11Type) SetFunwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio11FieldFunwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio11FieldFunwpuMask)
	}
}

const (
	RegisterGpio11FieldFunieShift = 9
	RegisterGpio11FieldFunieMask  = 0x200
)

// GetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio11Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio11FieldFunieMask) != 0
}

// SetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio11Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio11FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio11FieldFunieMask)
	}
}

const (
	RegisterGpio11FieldFundrvShift = 10
	RegisterGpio11FieldFundrvMask  = 0xc00
)

// GetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio11Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio11FieldFundrvMask) >> RegisterGpio11FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio11Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio11FieldFundrvMask)|(uint32(value)<<RegisterGpio11FieldFundrvShift))
}

const (
	RegisterGpio11FieldMcuselShift = 12
	RegisterGpio11FieldMcuselMask  = 0x7000
)

// GetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio11Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio11FieldMcuselMask) >> RegisterGpio11FieldMcuselShift)
}

// SetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio11Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio11FieldMcuselMask)|(uint32(value)<<RegisterGpio11FieldMcuselShift))
}

type RegisterGpio6Type uint32

func (r *RegisterGpio6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio6FieldMcuoeShift = 0
	RegisterGpio6FieldMcuoeMask  = 0x1
)

// GetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio6Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio6FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio6Type) SetMcuoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio6FieldMcuoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio6FieldMcuoeMask)
	}
}

const (
	RegisterGpio6FieldSlpselShift = 1
	RegisterGpio6FieldSlpselMask  = 0x2
)

// GetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio6Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio6FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio6Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio6FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio6FieldSlpselMask)
	}
}

const (
	RegisterGpio6FieldMcuwpdShift = 2
	RegisterGpio6FieldMcuwpdMask  = 0x4
)

// GetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio6Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio6FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio6Type) SetMcuwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio6FieldMcuwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio6FieldMcuwpdMask)
	}
}

const (
	RegisterGpio6FieldMcuwpuShift = 3
	RegisterGpio6FieldMcuwpuMask  = 0x8
)

// GetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio6Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio6FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio6Type) SetMcuwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio6FieldMcuwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio6FieldMcuwpuMask)
	}
}

const (
	RegisterGpio6FieldMcuieShift = 4
	RegisterGpio6FieldMcuieMask  = 0x10
)

// GetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio6Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio6FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio6Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio6FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio6FieldMcuieMask)
	}
}

const (
	RegisterGpio6FieldMcudrvShift = 5
	RegisterGpio6FieldMcudrvMask  = 0x60
)

// GetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio6Type) GetMcudrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio6FieldMcudrvMask) >> RegisterGpio6FieldMcudrvShift)
}

// SetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio6Type) SetMcudrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio6FieldMcudrvMask)|(uint32(value)<<RegisterGpio6FieldMcudrvShift))
}

const (
	RegisterGpio6FieldFunwpdShift = 7
	RegisterGpio6FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio6Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio6FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio6Type) SetFunwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio6FieldFunwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio6FieldFunwpdMask)
	}
}

const (
	RegisterGpio6FieldFunwpuShift = 8
	RegisterGpio6FieldFunwpuMask  = 0x100
)

// GetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio6Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio6FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio6Type) SetFunwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio6FieldFunwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio6FieldFunwpuMask)
	}
}

const (
	RegisterGpio6FieldFunieShift = 9
	RegisterGpio6FieldFunieMask  = 0x200
)

// GetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio6Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio6FieldFunieMask) != 0
}

// SetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio6Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio6FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio6FieldFunieMask)
	}
}

const (
	RegisterGpio6FieldFundrvShift = 10
	RegisterGpio6FieldFundrvMask  = 0xc00
)

// GetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio6Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio6FieldFundrvMask) >> RegisterGpio6FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio6Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio6FieldFundrvMask)|(uint32(value)<<RegisterGpio6FieldFundrvShift))
}

const (
	RegisterGpio6FieldMcuselShift = 12
	RegisterGpio6FieldMcuselMask  = 0x7000
)

// GetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio6Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio6FieldMcuselMask) >> RegisterGpio6FieldMcuselShift)
}

// SetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio6Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio6FieldMcuselMask)|(uint32(value)<<RegisterGpio6FieldMcuselShift))
}

type RegisterGpio7Type uint32

func (r *RegisterGpio7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio7FieldMcuoeShift = 0
	RegisterGpio7FieldMcuoeMask  = 0x1
)

// GetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio7Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio7FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio7Type) SetMcuoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio7FieldMcuoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio7FieldMcuoeMask)
	}
}

const (
	RegisterGpio7FieldSlpselShift = 1
	RegisterGpio7FieldSlpselMask  = 0x2
)

// GetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio7Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio7FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio7Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio7FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio7FieldSlpselMask)
	}
}

const (
	RegisterGpio7FieldMcuwpdShift = 2
	RegisterGpio7FieldMcuwpdMask  = 0x4
)

// GetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio7Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio7FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio7Type) SetMcuwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio7FieldMcuwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio7FieldMcuwpdMask)
	}
}

const (
	RegisterGpio7FieldMcuwpuShift = 3
	RegisterGpio7FieldMcuwpuMask  = 0x8
)

// GetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio7Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio7FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio7Type) SetMcuwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio7FieldMcuwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio7FieldMcuwpuMask)
	}
}

const (
	RegisterGpio7FieldMcuieShift = 4
	RegisterGpio7FieldMcuieMask  = 0x10
)

// GetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio7Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio7FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio7Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio7FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio7FieldMcuieMask)
	}
}

const (
	RegisterGpio7FieldMcudrvShift = 5
	RegisterGpio7FieldMcudrvMask  = 0x60
)

// GetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio7Type) GetMcudrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio7FieldMcudrvMask) >> RegisterGpio7FieldMcudrvShift)
}

// SetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio7Type) SetMcudrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio7FieldMcudrvMask)|(uint32(value)<<RegisterGpio7FieldMcudrvShift))
}

const (
	RegisterGpio7FieldFunwpdShift = 7
	RegisterGpio7FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio7Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio7FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio7Type) SetFunwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio7FieldFunwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio7FieldFunwpdMask)
	}
}

const (
	RegisterGpio7FieldFunwpuShift = 8
	RegisterGpio7FieldFunwpuMask  = 0x100
)

// GetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio7Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio7FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio7Type) SetFunwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio7FieldFunwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio7FieldFunwpuMask)
	}
}

const (
	RegisterGpio7FieldFunieShift = 9
	RegisterGpio7FieldFunieMask  = 0x200
)

// GetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio7Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio7FieldFunieMask) != 0
}

// SetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio7Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio7FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio7FieldFunieMask)
	}
}

const (
	RegisterGpio7FieldFundrvShift = 10
	RegisterGpio7FieldFundrvMask  = 0xc00
)

// GetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio7Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio7FieldFundrvMask) >> RegisterGpio7FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio7Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio7FieldFundrvMask)|(uint32(value)<<RegisterGpio7FieldFundrvShift))
}

const (
	RegisterGpio7FieldMcuselShift = 12
	RegisterGpio7FieldMcuselMask  = 0x7000
)

// GetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio7Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio7FieldMcuselMask) >> RegisterGpio7FieldMcuselShift)
}

// SetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio7Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio7FieldMcuselMask)|(uint32(value)<<RegisterGpio7FieldMcuselShift))
}

type RegisterGpio8Type uint32

func (r *RegisterGpio8Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio8Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio8Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio8Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio8Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio8FieldMcuoeShift = 0
	RegisterGpio8FieldMcuoeMask  = 0x1
)

// GetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio8Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio8FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio8Type) SetMcuoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio8FieldMcuoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio8FieldMcuoeMask)
	}
}

const (
	RegisterGpio8FieldSlpselShift = 1
	RegisterGpio8FieldSlpselMask  = 0x2
)

// GetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio8Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio8FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio8Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio8FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio8FieldSlpselMask)
	}
}

const (
	RegisterGpio8FieldMcuwpdShift = 2
	RegisterGpio8FieldMcuwpdMask  = 0x4
)

// GetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio8Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio8FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio8Type) SetMcuwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio8FieldMcuwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio8FieldMcuwpdMask)
	}
}

const (
	RegisterGpio8FieldMcuwpuShift = 3
	RegisterGpio8FieldMcuwpuMask  = 0x8
)

// GetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio8Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio8FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio8Type) SetMcuwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio8FieldMcuwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio8FieldMcuwpuMask)
	}
}

const (
	RegisterGpio8FieldMcuieShift = 4
	RegisterGpio8FieldMcuieMask  = 0x10
)

// GetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio8Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio8FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio8Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio8FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio8FieldMcuieMask)
	}
}

const (
	RegisterGpio8FieldMcudrvShift = 5
	RegisterGpio8FieldMcudrvMask  = 0x60
)

// GetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio8Type) GetMcudrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio8FieldMcudrvMask) >> RegisterGpio8FieldMcudrvShift)
}

// SetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio8Type) SetMcudrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio8FieldMcudrvMask)|(uint32(value)<<RegisterGpio8FieldMcudrvShift))
}

const (
	RegisterGpio8FieldFunwpdShift = 7
	RegisterGpio8FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio8Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio8FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio8Type) SetFunwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio8FieldFunwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio8FieldFunwpdMask)
	}
}

const (
	RegisterGpio8FieldFunwpuShift = 8
	RegisterGpio8FieldFunwpuMask  = 0x100
)

// GetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio8Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio8FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio8Type) SetFunwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio8FieldFunwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio8FieldFunwpuMask)
	}
}

const (
	RegisterGpio8FieldFunieShift = 9
	RegisterGpio8FieldFunieMask  = 0x200
)

// GetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio8Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio8FieldFunieMask) != 0
}

// SetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio8Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio8FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio8FieldFunieMask)
	}
}

const (
	RegisterGpio8FieldFundrvShift = 10
	RegisterGpio8FieldFundrvMask  = 0xc00
)

// GetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio8Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio8FieldFundrvMask) >> RegisterGpio8FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio8Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio8FieldFundrvMask)|(uint32(value)<<RegisterGpio8FieldFundrvShift))
}

const (
	RegisterGpio8FieldMcuselShift = 12
	RegisterGpio8FieldMcuselMask  = 0x7000
)

// GetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio8Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio8FieldMcuselMask) >> RegisterGpio8FieldMcuselShift)
}

// SetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio8Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio8FieldMcuselMask)|(uint32(value)<<RegisterGpio8FieldMcuselShift))
}

type RegisterGpio5Type uint32

func (r *RegisterGpio5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio5FieldMcuoeShift = 0
	RegisterGpio5FieldMcuoeMask  = 0x1
)

// GetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio5Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio5FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio5Type) SetMcuoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio5FieldMcuoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio5FieldMcuoeMask)
	}
}

const (
	RegisterGpio5FieldSlpselShift = 1
	RegisterGpio5FieldSlpselMask  = 0x2
)

// GetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio5Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio5FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio5Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio5FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio5FieldSlpselMask)
	}
}

const (
	RegisterGpio5FieldMcuwpdShift = 2
	RegisterGpio5FieldMcuwpdMask  = 0x4
)

// GetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio5Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio5FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio5Type) SetMcuwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio5FieldMcuwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio5FieldMcuwpdMask)
	}
}

const (
	RegisterGpio5FieldMcuwpuShift = 3
	RegisterGpio5FieldMcuwpuMask  = 0x8
)

// GetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio5Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio5FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio5Type) SetMcuwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio5FieldMcuwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio5FieldMcuwpuMask)
	}
}

const (
	RegisterGpio5FieldMcuieShift = 4
	RegisterGpio5FieldMcuieMask  = 0x10
)

// GetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio5Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio5FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio5Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio5FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio5FieldMcuieMask)
	}
}

const (
	RegisterGpio5FieldMcudrvShift = 5
	RegisterGpio5FieldMcudrvMask  = 0x60
)

// GetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio5Type) GetMcudrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio5FieldMcudrvMask) >> RegisterGpio5FieldMcudrvShift)
}

// SetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio5Type) SetMcudrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio5FieldMcudrvMask)|(uint32(value)<<RegisterGpio5FieldMcudrvShift))
}

const (
	RegisterGpio5FieldFunwpdShift = 7
	RegisterGpio5FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio5Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio5FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio5Type) SetFunwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio5FieldFunwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio5FieldFunwpdMask)
	}
}

const (
	RegisterGpio5FieldFunwpuShift = 8
	RegisterGpio5FieldFunwpuMask  = 0x100
)

// GetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio5Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio5FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio5Type) SetFunwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio5FieldFunwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio5FieldFunwpuMask)
	}
}

const (
	RegisterGpio5FieldFunieShift = 9
	RegisterGpio5FieldFunieMask  = 0x200
)

// GetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio5Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio5FieldFunieMask) != 0
}

// SetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio5Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio5FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio5FieldFunieMask)
	}
}

const (
	RegisterGpio5FieldFundrvShift = 10
	RegisterGpio5FieldFundrvMask  = 0xc00
)

// GetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio5Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio5FieldFundrvMask) >> RegisterGpio5FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio5Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio5FieldFundrvMask)|(uint32(value)<<RegisterGpio5FieldFundrvShift))
}

const (
	RegisterGpio5FieldMcuselShift = 12
	RegisterGpio5FieldMcuselMask  = 0x7000
)

// GetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio5Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio5FieldMcuselMask) >> RegisterGpio5FieldMcuselShift)
}

// SetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio5Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio5FieldMcuselMask)|(uint32(value)<<RegisterGpio5FieldMcuselShift))
}

type RegisterGpio18Type uint32

func (r *RegisterGpio18Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio18Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio18Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio18Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio18Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio18FieldMcuoeShift = 0
	RegisterGpio18FieldMcuoeMask  = 0x1
)

// GetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio18Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio18FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio18Type) SetMcuoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio18FieldMcuoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio18FieldMcuoeMask)
	}
}

const (
	RegisterGpio18FieldSlpselShift = 1
	RegisterGpio18FieldSlpselMask  = 0x2
)

// GetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio18Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio18FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio18Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio18FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio18FieldSlpselMask)
	}
}

const (
	RegisterGpio18FieldMcuwpdShift = 2
	RegisterGpio18FieldMcuwpdMask  = 0x4
)

// GetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio18Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio18FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio18Type) SetMcuwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio18FieldMcuwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio18FieldMcuwpdMask)
	}
}

const (
	RegisterGpio18FieldMcuwpuShift = 3
	RegisterGpio18FieldMcuwpuMask  = 0x8
)

// GetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio18Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio18FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio18Type) SetMcuwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio18FieldMcuwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio18FieldMcuwpuMask)
	}
}

const (
	RegisterGpio18FieldMcuieShift = 4
	RegisterGpio18FieldMcuieMask  = 0x10
)

// GetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio18Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio18FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio18Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio18FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio18FieldMcuieMask)
	}
}

const (
	RegisterGpio18FieldMcudrvShift = 5
	RegisterGpio18FieldMcudrvMask  = 0x60
)

// GetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio18Type) GetMcudrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio18FieldMcudrvMask) >> RegisterGpio18FieldMcudrvShift)
}

// SetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio18Type) SetMcudrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio18FieldMcudrvMask)|(uint32(value)<<RegisterGpio18FieldMcudrvShift))
}

const (
	RegisterGpio18FieldFunwpdShift = 7
	RegisterGpio18FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio18Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio18FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio18Type) SetFunwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio18FieldFunwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio18FieldFunwpdMask)
	}
}

const (
	RegisterGpio18FieldFunwpuShift = 8
	RegisterGpio18FieldFunwpuMask  = 0x100
)

// GetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio18Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio18FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio18Type) SetFunwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio18FieldFunwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio18FieldFunwpuMask)
	}
}

const (
	RegisterGpio18FieldFunieShift = 9
	RegisterGpio18FieldFunieMask  = 0x200
)

// GetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio18Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio18FieldFunieMask) != 0
}

// SetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio18Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio18FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio18FieldFunieMask)
	}
}

const (
	RegisterGpio18FieldFundrvShift = 10
	RegisterGpio18FieldFundrvMask  = 0xc00
)

// GetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio18Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio18FieldFundrvMask) >> RegisterGpio18FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio18Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio18FieldFundrvMask)|(uint32(value)<<RegisterGpio18FieldFundrvShift))
}

const (
	RegisterGpio18FieldMcuselShift = 12
	RegisterGpio18FieldMcuselMask  = 0x7000
)

// GetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio18Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio18FieldMcuselMask) >> RegisterGpio18FieldMcuselShift)
}

// SetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio18Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio18FieldMcuselMask)|(uint32(value)<<RegisterGpio18FieldMcuselShift))
}

type RegisterGpio19Type uint32

func (r *RegisterGpio19Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio19Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio19Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio19Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio19Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio19FieldMcuoeShift = 0
	RegisterGpio19FieldMcuoeMask  = 0x1
)

// GetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio19Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio19FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio19Type) SetMcuoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio19FieldMcuoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio19FieldMcuoeMask)
	}
}

const (
	RegisterGpio19FieldSlpselShift = 1
	RegisterGpio19FieldSlpselMask  = 0x2
)

// GetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio19Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio19FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio19Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio19FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio19FieldSlpselMask)
	}
}

const (
	RegisterGpio19FieldMcuwpdShift = 2
	RegisterGpio19FieldMcuwpdMask  = 0x4
)

// GetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio19Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio19FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio19Type) SetMcuwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio19FieldMcuwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio19FieldMcuwpdMask)
	}
}

const (
	RegisterGpio19FieldMcuwpuShift = 3
	RegisterGpio19FieldMcuwpuMask  = 0x8
)

// GetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio19Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio19FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio19Type) SetMcuwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio19FieldMcuwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio19FieldMcuwpuMask)
	}
}

const (
	RegisterGpio19FieldMcuieShift = 4
	RegisterGpio19FieldMcuieMask  = 0x10
)

// GetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio19Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio19FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio19Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio19FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio19FieldMcuieMask)
	}
}

const (
	RegisterGpio19FieldMcudrvShift = 5
	RegisterGpio19FieldMcudrvMask  = 0x60
)

// GetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio19Type) GetMcudrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio19FieldMcudrvMask) >> RegisterGpio19FieldMcudrvShift)
}

// SetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio19Type) SetMcudrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio19FieldMcudrvMask)|(uint32(value)<<RegisterGpio19FieldMcudrvShift))
}

const (
	RegisterGpio19FieldFunwpdShift = 7
	RegisterGpio19FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio19Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio19FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio19Type) SetFunwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio19FieldFunwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio19FieldFunwpdMask)
	}
}

const (
	RegisterGpio19FieldFunwpuShift = 8
	RegisterGpio19FieldFunwpuMask  = 0x100
)

// GetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio19Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio19FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio19Type) SetFunwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio19FieldFunwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio19FieldFunwpuMask)
	}
}

const (
	RegisterGpio19FieldFunieShift = 9
	RegisterGpio19FieldFunieMask  = 0x200
)

// GetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio19Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio19FieldFunieMask) != 0
}

// SetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio19Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio19FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio19FieldFunieMask)
	}
}

const (
	RegisterGpio19FieldFundrvShift = 10
	RegisterGpio19FieldFundrvMask  = 0xc00
)

// GetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio19Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio19FieldFundrvMask) >> RegisterGpio19FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio19Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio19FieldFundrvMask)|(uint32(value)<<RegisterGpio19FieldFundrvShift))
}

const (
	RegisterGpio19FieldMcuselShift = 12
	RegisterGpio19FieldMcuselMask  = 0x7000
)

// GetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio19Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio19FieldMcuselMask) >> RegisterGpio19FieldMcuselShift)
}

// SetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio19Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio19FieldMcuselMask)|(uint32(value)<<RegisterGpio19FieldMcuselShift))
}

type RegisterGpio20Type uint32

func (r *RegisterGpio20Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio20Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio20Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio20Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio20Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio20FieldMcuoeShift = 0
	RegisterGpio20FieldMcuoeMask  = 0x1
)

// GetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio20Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio20FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio20Type) SetMcuoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio20FieldMcuoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio20FieldMcuoeMask)
	}
}

const (
	RegisterGpio20FieldSlpselShift = 1
	RegisterGpio20FieldSlpselMask  = 0x2
)

// GetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio20Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio20FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio20Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio20FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio20FieldSlpselMask)
	}
}

const (
	RegisterGpio20FieldMcuwpdShift = 2
	RegisterGpio20FieldMcuwpdMask  = 0x4
)

// GetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio20Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio20FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio20Type) SetMcuwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio20FieldMcuwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio20FieldMcuwpdMask)
	}
}

const (
	RegisterGpio20FieldMcuwpuShift = 3
	RegisterGpio20FieldMcuwpuMask  = 0x8
)

// GetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio20Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio20FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio20Type) SetMcuwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio20FieldMcuwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio20FieldMcuwpuMask)
	}
}

const (
	RegisterGpio20FieldMcuieShift = 4
	RegisterGpio20FieldMcuieMask  = 0x10
)

// GetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio20Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio20FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio20Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio20FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio20FieldMcuieMask)
	}
}

const (
	RegisterGpio20FieldMcudrvShift = 5
	RegisterGpio20FieldMcudrvMask  = 0x60
)

// GetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio20Type) GetMcudrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio20FieldMcudrvMask) >> RegisterGpio20FieldMcudrvShift)
}

// SetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio20Type) SetMcudrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio20FieldMcudrvMask)|(uint32(value)<<RegisterGpio20FieldMcudrvShift))
}

const (
	RegisterGpio20FieldFunwpdShift = 7
	RegisterGpio20FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio20Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio20FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio20Type) SetFunwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio20FieldFunwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio20FieldFunwpdMask)
	}
}

const (
	RegisterGpio20FieldFunwpuShift = 8
	RegisterGpio20FieldFunwpuMask  = 0x100
)

// GetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio20Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio20FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio20Type) SetFunwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio20FieldFunwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio20FieldFunwpuMask)
	}
}

const (
	RegisterGpio20FieldFunieShift = 9
	RegisterGpio20FieldFunieMask  = 0x200
)

// GetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio20Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio20FieldFunieMask) != 0
}

// SetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio20Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio20FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio20FieldFunieMask)
	}
}

const (
	RegisterGpio20FieldFundrvShift = 10
	RegisterGpio20FieldFundrvMask  = 0xc00
)

// GetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio20Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio20FieldFundrvMask) >> RegisterGpio20FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio20Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio20FieldFundrvMask)|(uint32(value)<<RegisterGpio20FieldFundrvShift))
}

const (
	RegisterGpio20FieldMcuselShift = 12
	RegisterGpio20FieldMcuselMask  = 0x7000
)

// GetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio20Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio20FieldMcuselMask) >> RegisterGpio20FieldMcuselShift)
}

// SetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio20Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio20FieldMcuselMask)|(uint32(value)<<RegisterGpio20FieldMcuselShift))
}

type RegisterGpio21Type uint32

func (r *RegisterGpio21Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio21Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio21Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio21Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio21Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio21FieldMcuoeShift = 0
	RegisterGpio21FieldMcuoeMask  = 0x1
)

// GetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio21Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio21FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio21Type) SetMcuoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio21FieldMcuoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio21FieldMcuoeMask)
	}
}

const (
	RegisterGpio21FieldSlpselShift = 1
	RegisterGpio21FieldSlpselMask  = 0x2
)

// GetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio21Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio21FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio21Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio21FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio21FieldSlpselMask)
	}
}

const (
	RegisterGpio21FieldMcuwpdShift = 2
	RegisterGpio21FieldMcuwpdMask  = 0x4
)

// GetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio21Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio21FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio21Type) SetMcuwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio21FieldMcuwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio21FieldMcuwpdMask)
	}
}

const (
	RegisterGpio21FieldMcuwpuShift = 3
	RegisterGpio21FieldMcuwpuMask  = 0x8
)

// GetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio21Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio21FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio21Type) SetMcuwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio21FieldMcuwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio21FieldMcuwpuMask)
	}
}

const (
	RegisterGpio21FieldMcuieShift = 4
	RegisterGpio21FieldMcuieMask  = 0x10
)

// GetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio21Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio21FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio21Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio21FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio21FieldMcuieMask)
	}
}

const (
	RegisterGpio21FieldMcudrvShift = 5
	RegisterGpio21FieldMcudrvMask  = 0x60
)

// GetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio21Type) GetMcudrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio21FieldMcudrvMask) >> RegisterGpio21FieldMcudrvShift)
}

// SetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio21Type) SetMcudrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio21FieldMcudrvMask)|(uint32(value)<<RegisterGpio21FieldMcudrvShift))
}

const (
	RegisterGpio21FieldFunwpdShift = 7
	RegisterGpio21FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio21Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio21FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio21Type) SetFunwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio21FieldFunwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio21FieldFunwpdMask)
	}
}

const (
	RegisterGpio21FieldFunwpuShift = 8
	RegisterGpio21FieldFunwpuMask  = 0x100
)

// GetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio21Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio21FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio21Type) SetFunwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio21FieldFunwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio21FieldFunwpuMask)
	}
}

const (
	RegisterGpio21FieldFunieShift = 9
	RegisterGpio21FieldFunieMask  = 0x200
)

// GetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio21Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio21FieldFunieMask) != 0
}

// SetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio21Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio21FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio21FieldFunieMask)
	}
}

const (
	RegisterGpio21FieldFundrvShift = 10
	RegisterGpio21FieldFundrvMask  = 0xc00
)

// GetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio21Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio21FieldFundrvMask) >> RegisterGpio21FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio21Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio21FieldFundrvMask)|(uint32(value)<<RegisterGpio21FieldFundrvShift))
}

const (
	RegisterGpio21FieldMcuselShift = 12
	RegisterGpio21FieldMcuselMask  = 0x7000
)

// GetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio21Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio21FieldMcuselMask) >> RegisterGpio21FieldMcuselShift)
}

// SetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio21Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio21FieldMcuselMask)|(uint32(value)<<RegisterGpio21FieldMcuselShift))
}

type RegisterGpio22Type uint32

func (r *RegisterGpio22Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio22Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio22Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio22Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio22Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio22FieldMcuoeShift = 0
	RegisterGpio22FieldMcuoeMask  = 0x1
)

// GetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio22Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio22FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio22Type) SetMcuoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio22FieldMcuoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio22FieldMcuoeMask)
	}
}

const (
	RegisterGpio22FieldSlpselShift = 1
	RegisterGpio22FieldSlpselMask  = 0x2
)

// GetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio22Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio22FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio22Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio22FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio22FieldSlpselMask)
	}
}

const (
	RegisterGpio22FieldMcuwpdShift = 2
	RegisterGpio22FieldMcuwpdMask  = 0x4
)

// GetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio22Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio22FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio22Type) SetMcuwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio22FieldMcuwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio22FieldMcuwpdMask)
	}
}

const (
	RegisterGpio22FieldMcuwpuShift = 3
	RegisterGpio22FieldMcuwpuMask  = 0x8
)

// GetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio22Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio22FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio22Type) SetMcuwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio22FieldMcuwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio22FieldMcuwpuMask)
	}
}

const (
	RegisterGpio22FieldMcuieShift = 4
	RegisterGpio22FieldMcuieMask  = 0x10
)

// GetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio22Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio22FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio22Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio22FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio22FieldMcuieMask)
	}
}

const (
	RegisterGpio22FieldMcudrvShift = 5
	RegisterGpio22FieldMcudrvMask  = 0x60
)

// GetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio22Type) GetMcudrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio22FieldMcudrvMask) >> RegisterGpio22FieldMcudrvShift)
}

// SetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio22Type) SetMcudrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio22FieldMcudrvMask)|(uint32(value)<<RegisterGpio22FieldMcudrvShift))
}

const (
	RegisterGpio22FieldFunwpdShift = 7
	RegisterGpio22FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio22Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio22FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio22Type) SetFunwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio22FieldFunwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio22FieldFunwpdMask)
	}
}

const (
	RegisterGpio22FieldFunwpuShift = 8
	RegisterGpio22FieldFunwpuMask  = 0x100
)

// GetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio22Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio22FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio22Type) SetFunwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio22FieldFunwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio22FieldFunwpuMask)
	}
}

const (
	RegisterGpio22FieldFunieShift = 9
	RegisterGpio22FieldFunieMask  = 0x200
)

// GetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio22Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio22FieldFunieMask) != 0
}

// SetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio22Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio22FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio22FieldFunieMask)
	}
}

const (
	RegisterGpio22FieldFundrvShift = 10
	RegisterGpio22FieldFundrvMask  = 0xc00
)

// GetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio22Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio22FieldFundrvMask) >> RegisterGpio22FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio22Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio22FieldFundrvMask)|(uint32(value)<<RegisterGpio22FieldFundrvShift))
}

const (
	RegisterGpio22FieldMcuselShift = 12
	RegisterGpio22FieldMcuselMask  = 0x7000
)

// GetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio22Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio22FieldMcuselMask) >> RegisterGpio22FieldMcuselShift)
}

// SetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio22Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio22FieldMcuselMask)|(uint32(value)<<RegisterGpio22FieldMcuselShift))
}

type RegisterGpio3Type uint32

func (r *RegisterGpio3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio3FieldMcuoeShift = 0
	RegisterGpio3FieldMcuoeMask  = 0x1
)

// GetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio3Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio3FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio3Type) SetMcuoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio3FieldMcuoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio3FieldMcuoeMask)
	}
}

const (
	RegisterGpio3FieldSlpselShift = 1
	RegisterGpio3FieldSlpselMask  = 0x2
)

// GetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio3Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio3FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio3Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio3FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio3FieldSlpselMask)
	}
}

const (
	RegisterGpio3FieldMcuwpdShift = 2
	RegisterGpio3FieldMcuwpdMask  = 0x4
)

// GetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio3Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio3FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio3Type) SetMcuwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio3FieldMcuwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio3FieldMcuwpdMask)
	}
}

const (
	RegisterGpio3FieldMcuwpuShift = 3
	RegisterGpio3FieldMcuwpuMask  = 0x8
)

// GetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio3Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio3FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio3Type) SetMcuwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio3FieldMcuwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio3FieldMcuwpuMask)
	}
}

const (
	RegisterGpio3FieldMcuieShift = 4
	RegisterGpio3FieldMcuieMask  = 0x10
)

// GetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio3Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio3FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio3Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio3FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio3FieldMcuieMask)
	}
}

const (
	RegisterGpio3FieldMcudrvShift = 5
	RegisterGpio3FieldMcudrvMask  = 0x60
)

// GetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio3Type) GetMcudrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio3FieldMcudrvMask) >> RegisterGpio3FieldMcudrvShift)
}

// SetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio3Type) SetMcudrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio3FieldMcudrvMask)|(uint32(value)<<RegisterGpio3FieldMcudrvShift))
}

const (
	RegisterGpio3FieldFunwpdShift = 7
	RegisterGpio3FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio3Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio3FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio3Type) SetFunwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio3FieldFunwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio3FieldFunwpdMask)
	}
}

const (
	RegisterGpio3FieldFunwpuShift = 8
	RegisterGpio3FieldFunwpuMask  = 0x100
)

// GetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio3Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio3FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio3Type) SetFunwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio3FieldFunwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio3FieldFunwpuMask)
	}
}

const (
	RegisterGpio3FieldFunieShift = 9
	RegisterGpio3FieldFunieMask  = 0x200
)

// GetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio3Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio3FieldFunieMask) != 0
}

// SetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio3Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio3FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio3FieldFunieMask)
	}
}

const (
	RegisterGpio3FieldFundrvShift = 10
	RegisterGpio3FieldFundrvMask  = 0xc00
)

// GetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio3Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio3FieldFundrvMask) >> RegisterGpio3FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio3Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio3FieldFundrvMask)|(uint32(value)<<RegisterGpio3FieldFundrvShift))
}

const (
	RegisterGpio3FieldMcuselShift = 12
	RegisterGpio3FieldMcuselMask  = 0x7000
)

// GetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio3Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio3FieldMcuselMask) >> RegisterGpio3FieldMcuselShift)
}

// SetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio3Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio3FieldMcuselMask)|(uint32(value)<<RegisterGpio3FieldMcuselShift))
}

type RegisterGpio1Type uint32

func (r *RegisterGpio1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio1FieldMcuoeShift = 0
	RegisterGpio1FieldMcuoeMask  = 0x1
)

// GetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio1Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio1FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio1Type) SetMcuoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio1FieldMcuoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio1FieldMcuoeMask)
	}
}

const (
	RegisterGpio1FieldSlpselShift = 1
	RegisterGpio1FieldSlpselMask  = 0x2
)

// GetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio1Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio1FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio1Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio1FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio1FieldSlpselMask)
	}
}

const (
	RegisterGpio1FieldMcuwpdShift = 2
	RegisterGpio1FieldMcuwpdMask  = 0x4
)

// GetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio1Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio1FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio1Type) SetMcuwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio1FieldMcuwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio1FieldMcuwpdMask)
	}
}

const (
	RegisterGpio1FieldMcuwpuShift = 3
	RegisterGpio1FieldMcuwpuMask  = 0x8
)

// GetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio1Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio1FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio1Type) SetMcuwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio1FieldMcuwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio1FieldMcuwpuMask)
	}
}

const (
	RegisterGpio1FieldMcuieShift = 4
	RegisterGpio1FieldMcuieMask  = 0x10
)

// GetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio1Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio1FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio1Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio1FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio1FieldMcuieMask)
	}
}

const (
	RegisterGpio1FieldMcudrvShift = 5
	RegisterGpio1FieldMcudrvMask  = 0x60
)

// GetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio1Type) GetMcudrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio1FieldMcudrvMask) >> RegisterGpio1FieldMcudrvShift)
}

// SetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio1Type) SetMcudrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio1FieldMcudrvMask)|(uint32(value)<<RegisterGpio1FieldMcudrvShift))
}

const (
	RegisterGpio1FieldFunwpdShift = 7
	RegisterGpio1FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio1Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio1FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio1Type) SetFunwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio1FieldFunwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio1FieldFunwpdMask)
	}
}

const (
	RegisterGpio1FieldFunwpuShift = 8
	RegisterGpio1FieldFunwpuMask  = 0x100
)

// GetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio1Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio1FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio1Type) SetFunwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio1FieldFunwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio1FieldFunwpuMask)
	}
}

const (
	RegisterGpio1FieldFunieShift = 9
	RegisterGpio1FieldFunieMask  = 0x200
)

// GetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio1Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio1FieldFunieMask) != 0
}

// SetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio1Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio1FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio1FieldFunieMask)
	}
}

const (
	RegisterGpio1FieldFundrvShift = 10
	RegisterGpio1FieldFundrvMask  = 0xc00
)

// GetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio1Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio1FieldFundrvMask) >> RegisterGpio1FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio1Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio1FieldFundrvMask)|(uint32(value)<<RegisterGpio1FieldFundrvShift))
}

const (
	RegisterGpio1FieldMcuselShift = 12
	RegisterGpio1FieldMcuselMask  = 0x7000
)

// GetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio1Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio1FieldMcuselMask) >> RegisterGpio1FieldMcuselShift)
}

// SetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio1Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio1FieldMcuselMask)|(uint32(value)<<RegisterGpio1FieldMcuselShift))
}

type RegisterGpio23Type uint32

func (r *RegisterGpio23Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio23Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio23Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio23Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio23Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio23FieldMcuoeShift = 0
	RegisterGpio23FieldMcuoeMask  = 0x1
)

// GetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio23Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio23FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio23Type) SetMcuoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio23FieldMcuoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio23FieldMcuoeMask)
	}
}

const (
	RegisterGpio23FieldSlpselShift = 1
	RegisterGpio23FieldSlpselMask  = 0x2
)

// GetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio23Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio23FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio23Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio23FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio23FieldSlpselMask)
	}
}

const (
	RegisterGpio23FieldMcuwpdShift = 2
	RegisterGpio23FieldMcuwpdMask  = 0x4
)

// GetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio23Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio23FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio23Type) SetMcuwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio23FieldMcuwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio23FieldMcuwpdMask)
	}
}

const (
	RegisterGpio23FieldMcuwpuShift = 3
	RegisterGpio23FieldMcuwpuMask  = 0x8
)

// GetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio23Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio23FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio23Type) SetMcuwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio23FieldMcuwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio23FieldMcuwpuMask)
	}
}

const (
	RegisterGpio23FieldMcuieShift = 4
	RegisterGpio23FieldMcuieMask  = 0x10
)

// GetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio23Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio23FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio23Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio23FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio23FieldMcuieMask)
	}
}

const (
	RegisterGpio23FieldMcudrvShift = 5
	RegisterGpio23FieldMcudrvMask  = 0x60
)

// GetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio23Type) GetMcudrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio23FieldMcudrvMask) >> RegisterGpio23FieldMcudrvShift)
}

// SetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio23Type) SetMcudrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio23FieldMcudrvMask)|(uint32(value)<<RegisterGpio23FieldMcudrvShift))
}

const (
	RegisterGpio23FieldFunwpdShift = 7
	RegisterGpio23FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio23Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio23FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio23Type) SetFunwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio23FieldFunwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio23FieldFunwpdMask)
	}
}

const (
	RegisterGpio23FieldFunwpuShift = 8
	RegisterGpio23FieldFunwpuMask  = 0x100
)

// GetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio23Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio23FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio23Type) SetFunwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio23FieldFunwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio23FieldFunwpuMask)
	}
}

const (
	RegisterGpio23FieldFunieShift = 9
	RegisterGpio23FieldFunieMask  = 0x200
)

// GetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio23Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio23FieldFunieMask) != 0
}

// SetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio23Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio23FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio23FieldFunieMask)
	}
}

const (
	RegisterGpio23FieldFundrvShift = 10
	RegisterGpio23FieldFundrvMask  = 0xc00
)

// GetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio23Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio23FieldFundrvMask) >> RegisterGpio23FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio23Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio23FieldFundrvMask)|(uint32(value)<<RegisterGpio23FieldFundrvShift))
}

const (
	RegisterGpio23FieldMcuselShift = 12
	RegisterGpio23FieldMcuselMask  = 0x7000
)

// GetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio23Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio23FieldMcuselMask) >> RegisterGpio23FieldMcuselShift)
}

// SetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio23Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio23FieldMcuselMask)|(uint32(value)<<RegisterGpio23FieldMcuselShift))
}

type RegisterGpio24Type uint32

func (r *RegisterGpio24Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio24Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio24Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio24Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio24Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio24FieldMcuoeShift = 0
	RegisterGpio24FieldMcuoeMask  = 0x1
)

// GetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio24Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio24FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pad in sleep mode. 1: enable output; 0: disable output.
func (r *RegisterGpio24Type) SetMcuoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio24FieldMcuoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio24FieldMcuoeMask)
	}
}

const (
	RegisterGpio24FieldSlpselShift = 1
	RegisterGpio24FieldSlpselMask  = 0x2
)

// GetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio24Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio24FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pad. Set to 1 to put the pad in sleep mode.
func (r *RegisterGpio24Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio24FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio24FieldSlpselMask)
	}
}

const (
	RegisterGpio24FieldMcuwpdShift = 2
	RegisterGpio24FieldMcuwpdMask  = 0x4
)

// GetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio24Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio24FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pad during sleep mode. 1: internal pull-down enabled; 0: internal pull-down disabled.
func (r *RegisterGpio24Type) SetMcuwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio24FieldMcuwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio24FieldMcuwpdMask)
	}
}

const (
	RegisterGpio24FieldMcuwpuShift = 3
	RegisterGpio24FieldMcuwpuMask  = 0x8
)

// GetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio24Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio24FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pad during sleep mode. 1: internal pull-up enabled; 0: internal pull-up disabled.
func (r *RegisterGpio24Type) SetMcuwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio24FieldMcuwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio24FieldMcuwpuMask)
	}
}

const (
	RegisterGpio24FieldMcuieShift = 4
	RegisterGpio24FieldMcuieMask  = 0x10
)

// GetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio24Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio24FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pad during sleep mode. 1: input enabled; 0: input disabled.
func (r *RegisterGpio24Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio24FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio24FieldMcuieMask)
	}
}

const (
	RegisterGpio24FieldMcudrvShift = 5
	RegisterGpio24FieldMcudrvMask  = 0x60
)

// GetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio24Type) GetMcudrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio24FieldMcudrvMask) >> RegisterGpio24FieldMcudrvShift)
}

// SetMcudrv Select the drive strength of the pad during sleep mode. A higher value corresponds with a higher strength.
func (r *RegisterGpio24Type) SetMcudrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio24FieldMcudrvMask)|(uint32(value)<<RegisterGpio24FieldMcudrvShift))
}

const (
	RegisterGpio24FieldFunwpdShift = 7
	RegisterGpio24FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio24Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio24FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pad. 1: internal pull-down enabled, 0: internal pull-down disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull-down circuitry, therefore, their FUN_WPD is always 0.
func (r *RegisterGpio24Type) SetFunwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio24FieldFunwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio24FieldFunwpdMask)
	}
}

const (
	RegisterGpio24FieldFunwpuShift = 8
	RegisterGpio24FieldFunwpuMask  = 0x100
)

// GetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio24Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio24FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pad. 1: internal pull-up enabled; 0: internal pull-up disabled. GPIO pins 34-39 are input-only. These pins do not feature an output driver or internal pull- up/pull- down circuitry, therefore, their FUN_WPU is always 0.
func (r *RegisterGpio24Type) SetFunwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio24FieldFunwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio24FieldFunwpuMask)
	}
}

const (
	RegisterGpio24FieldFunieShift = 9
	RegisterGpio24FieldFunieMask  = 0x200
)

// GetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio24Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio24FieldFunieMask) != 0
}

// SetFunie Input enable of the pad. 1: input enabled; 0: input disabled.
func (r *RegisterGpio24Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio24FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio24FieldFunieMask)
	}
}

const (
	RegisterGpio24FieldFundrvShift = 10
	RegisterGpio24FieldFundrvMask  = 0xc00
)

// GetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio24Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio24FieldFundrvMask) >> RegisterGpio24FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pad. A higher value corresponds with a higher strength. For GPIO34-39, FUN_DRV is always 0. For detailed drive strength, please see note 8 in Table ”Notes on ESP32 Pin Lists”, in ESP32 Datasheet.
func (r *RegisterGpio24Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio24FieldFundrvMask)|(uint32(value)<<RegisterGpio24FieldFundrvShift))
}

const (
	RegisterGpio24FieldMcuselShift = 12
	RegisterGpio24FieldMcuselMask  = 0x7000
)

// GetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio24Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio24FieldMcuselMask) >> RegisterGpio24FieldMcuselShift)
}

// SetMcusel Select the IO_MUX function for this signal. 0 selects Function 0, 1 selects Function 1, etc.
func (r *RegisterGpio24Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio24FieldMcuselMask)|(uint32(value)<<RegisterGpio24FieldMcuselShift))
}
