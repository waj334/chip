//go:build xtensa && lx7 && esp32s2

package io_mux

import (
	"unsafe"
	"volatile"
)

var (
	IoMux = (*_ioMux)(unsafe.Pointer(uintptr(0x3f409000)))
)

type _ioMux struct {
	Pinctrl RegisterPinctrlType
	Gpio0   RegisterGpio0Type
	Gpio1   RegisterGpio1Type
	Gpio2   RegisterGpio2Type
	Gpio3   RegisterGpio3Type
	Gpio4   RegisterGpio4Type
	Gpio5   RegisterGpio5Type
	Gpio6   RegisterGpio6Type
	Gpio7   RegisterGpio7Type
	Gpio8   RegisterGpio8Type
	Gpio9   RegisterGpio9Type
	Gpio10  RegisterGpio10Type
	Gpio11  RegisterGpio11Type
	Gpio12  RegisterGpio12Type
	Gpio13  RegisterGpio13Type
	Gpio14  RegisterGpio14Type
	Gpio15  RegisterGpio15Type
	Gpio16  RegisterGpio16Type
	Gpio17  RegisterGpio17Type
	Gpio18  RegisterGpio18Type
	Gpio19  RegisterGpio19Type
	Gpio20  RegisterGpio20Type
	Gpio21  RegisterGpio21Type
	_       [16]byte
	Gpio26  RegisterGpio26Type
	Gpio27  RegisterGpio27Type
	Gpio28  RegisterGpio28Type
	Gpio29  RegisterGpio29Type
	Gpio30  RegisterGpio30Type
	Gpio31  RegisterGpio31Type
	Gpio32  RegisterGpio32Type
	Gpio33  RegisterGpio33Type
	Gpio34  RegisterGpio34Type
	Gpio35  RegisterGpio35Type
	Gpio36  RegisterGpio36Type
	Gpio37  RegisterGpio37Type
	Gpio38  RegisterGpio38Type
	Gpio39  RegisterGpio39Type
	Gpio40  RegisterGpio40Type
	Gpio41  RegisterGpio41Type
	Gpio42  RegisterGpio42Type
	Gpio43  RegisterGpio43Type
	Gpio44  RegisterGpio44Type
	Gpio45  RegisterGpio45Type
	Gpio46  RegisterGpio46Type
	_       [60]byte
	Date    RegisterDateType
}

// RegisterPinctrlType Clock output configuration register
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
	RegisterPinctrlFieldPinclkout1Shift = 0
	RegisterPinctrlFieldPinclkout1Mask  = 0xf
)

// GetPinclkout1 Configure I2S0 clock output. 0: output I2S0 clock to CLK_OUT1. 15: disabled.
func (r *RegisterPinctrlType) GetPinclkout1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPinctrlFieldPinclkout1Mask) >> RegisterPinctrlFieldPinclkout1Shift)
}

// SetPinclkout1 Configure I2S0 clock output. 0: output I2S0 clock to CLK_OUT1. 15: disabled.
func (r *RegisterPinctrlType) SetPinclkout1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPinctrlFieldPinclkout1Mask)|(uint32(value)<<RegisterPinctrlFieldPinclkout1Shift))
}

const (
	RegisterPinctrlFieldPinclkout2Shift = 4
	RegisterPinctrlFieldPinclkout2Mask  = 0xf0
)

// GetPinclkout2 Configure I2S0 clock output. 0: output I2S0 clock to CLK_OUT2. 15: disabled.
func (r *RegisterPinctrlType) GetPinclkout2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPinctrlFieldPinclkout2Mask) >> RegisterPinctrlFieldPinclkout2Shift)
}

// SetPinclkout2 Configure I2S0 clock output. 0: output I2S0 clock to CLK_OUT2. 15: disabled.
func (r *RegisterPinctrlType) SetPinclkout2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPinctrlFieldPinclkout2Mask)|(uint32(value)<<RegisterPinctrlFieldPinclkout2Shift))
}

const (
	RegisterPinctrlFieldPinclkout3Shift = 8
	RegisterPinctrlFieldPinclkout3Mask  = 0xf00
)

// GetPinclkout3 Configure I2S0 clock output. 0: output I2S0 clock to CLK_OUT3. 15: disabled.
func (r *RegisterPinctrlType) GetPinclkout3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPinctrlFieldPinclkout3Mask) >> RegisterPinctrlFieldPinclkout3Shift)
}

// SetPinclkout3 Configure I2S0 clock output. 0: output I2S0 clock to CLK_OUT3. 15: disabled.
func (r *RegisterPinctrlType) SetPinclkout3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPinctrlFieldPinclkout3Mask)|(uint32(value)<<RegisterPinctrlFieldPinclkout3Shift))
}

const (
	RegisterPinctrlFieldSwitchprtnumShift = 12
	RegisterPinctrlFieldSwitchprtnumMask  = 0x7000
)

// GetSwitchprtnum IO pin power switch delay, delay unit is one APB clock.
func (r *RegisterPinctrlType) GetSwitchprtnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPinctrlFieldSwitchprtnumMask) >> RegisterPinctrlFieldSwitchprtnumShift)
}

// SetSwitchprtnum IO pin power switch delay, delay unit is one APB clock.
func (r *RegisterPinctrlType) SetSwitchprtnum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPinctrlFieldSwitchprtnumMask)|(uint32(value)<<RegisterPinctrlFieldSwitchprtnumShift))
}

const (
	RegisterPinctrlFieldPadpowerctrlShift = 15
	RegisterPinctrlFieldPadpowerctrlMask  = 0x8000
)

// GetPadpowerctrl Select power voltage for GPIO33 ~ GPIO37. 1: select VDD_SPI 1.8 V. 0: select VDD3P3_CPU 3.3 V.
func (r *RegisterPinctrlType) GetPadpowerctrl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPinctrlFieldPadpowerctrlMask) != 0
}

// SetPadpowerctrl Select power voltage for GPIO33 ~ GPIO37. 1: select VDD_SPI 1.8 V. 0: select VDD3P3_CPU 3.3 V.
func (r *RegisterPinctrlType) SetPadpowerctrl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPinctrlFieldPadpowerctrlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPinctrlFieldPadpowerctrlMask)
	}
}

// RegisterGpio0Type Configuration register for pin GPIO0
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

// GetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio0Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio0FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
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

// GetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio0Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio0FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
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

// GetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio0Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio0FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio0Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio0FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio0Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio0FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio0Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio0FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio0FieldMcuieMask)
	}
}

const (
	RegisterGpio0FieldFunwpdShift = 7
	RegisterGpio0FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio0Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio0FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio0Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio0FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio0Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio0FieldFunieMask) != 0
}

// SetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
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

// GetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio0Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio0FieldFundrvMask) >> RegisterGpio0FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio0Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio0FieldFundrvMask)|(uint32(value)<<RegisterGpio0FieldFundrvShift))
}

const (
	RegisterGpio0FieldMcuselShift = 12
	RegisterGpio0FieldMcuselMask  = 0x7000
)

// GetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio0Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio0FieldMcuselMask) >> RegisterGpio0FieldMcuselShift)
}

// SetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio0Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio0FieldMcuselMask)|(uint32(value)<<RegisterGpio0FieldMcuselShift))
}

const (
	RegisterGpio0FieldFilterenShift = 15
	RegisterGpio0FieldFilterenMask  = 0x8000
)

// GetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio0Type) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio0FieldFilterenMask) != 0
}

// SetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio0Type) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio0FieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio0FieldFilterenMask)
	}
}

// RegisterGpio1Type Configuration register for pin GPIO1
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

// GetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio1Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio1FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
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

// GetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio1Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio1FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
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

// GetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio1Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio1FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio1Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio1FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio1Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio1FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio1Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio1FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio1FieldMcuieMask)
	}
}

const (
	RegisterGpio1FieldFunwpdShift = 7
	RegisterGpio1FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio1Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio1FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio1Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio1FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio1Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio1FieldFunieMask) != 0
}

// SetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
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

// GetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio1Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio1FieldFundrvMask) >> RegisterGpio1FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio1Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio1FieldFundrvMask)|(uint32(value)<<RegisterGpio1FieldFundrvShift))
}

const (
	RegisterGpio1FieldMcuselShift = 12
	RegisterGpio1FieldMcuselMask  = 0x7000
)

// GetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio1Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio1FieldMcuselMask) >> RegisterGpio1FieldMcuselShift)
}

// SetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio1Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio1FieldMcuselMask)|(uint32(value)<<RegisterGpio1FieldMcuselShift))
}

const (
	RegisterGpio1FieldFilterenShift = 15
	RegisterGpio1FieldFilterenMask  = 0x8000
)

// GetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio1Type) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio1FieldFilterenMask) != 0
}

// SetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio1Type) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio1FieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio1FieldFilterenMask)
	}
}

// RegisterGpio2Type Configuration register for pin GPIO2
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

// GetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio2Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio2FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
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

// GetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio2Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio2FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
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

// GetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio2Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio2FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio2Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio2FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio2Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio2FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio2Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio2FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio2FieldMcuieMask)
	}
}

const (
	RegisterGpio2FieldFunwpdShift = 7
	RegisterGpio2FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio2Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio2FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio2Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio2FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio2Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio2FieldFunieMask) != 0
}

// SetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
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

// GetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio2Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio2FieldFundrvMask) >> RegisterGpio2FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio2Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio2FieldFundrvMask)|(uint32(value)<<RegisterGpio2FieldFundrvShift))
}

const (
	RegisterGpio2FieldMcuselShift = 12
	RegisterGpio2FieldMcuselMask  = 0x7000
)

// GetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio2Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio2FieldMcuselMask) >> RegisterGpio2FieldMcuselShift)
}

// SetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio2Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio2FieldMcuselMask)|(uint32(value)<<RegisterGpio2FieldMcuselShift))
}

const (
	RegisterGpio2FieldFilterenShift = 15
	RegisterGpio2FieldFilterenMask  = 0x8000
)

// GetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio2Type) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio2FieldFilterenMask) != 0
}

// SetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio2Type) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio2FieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio2FieldFilterenMask)
	}
}

// RegisterGpio3Type Configuration register for pin GPIO3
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

// GetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio3Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio3FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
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

// GetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio3Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio3FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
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

// GetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio3Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio3FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio3Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio3FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio3Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio3FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio3Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio3FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio3FieldMcuieMask)
	}
}

const (
	RegisterGpio3FieldFunwpdShift = 7
	RegisterGpio3FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio3Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio3FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio3Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio3FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio3Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio3FieldFunieMask) != 0
}

// SetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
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

// GetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio3Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio3FieldFundrvMask) >> RegisterGpio3FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio3Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio3FieldFundrvMask)|(uint32(value)<<RegisterGpio3FieldFundrvShift))
}

const (
	RegisterGpio3FieldMcuselShift = 12
	RegisterGpio3FieldMcuselMask  = 0x7000
)

// GetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio3Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio3FieldMcuselMask) >> RegisterGpio3FieldMcuselShift)
}

// SetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio3Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio3FieldMcuselMask)|(uint32(value)<<RegisterGpio3FieldMcuselShift))
}

const (
	RegisterGpio3FieldFilterenShift = 15
	RegisterGpio3FieldFilterenMask  = 0x8000
)

// GetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio3Type) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio3FieldFilterenMask) != 0
}

// SetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio3Type) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio3FieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio3FieldFilterenMask)
	}
}

// RegisterGpio4Type Configuration register for pin GPIO4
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

// GetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio4Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio4FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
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

// GetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio4Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio4FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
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

// GetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio4Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio4FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio4Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio4FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio4Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio4FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio4Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio4FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio4FieldMcuieMask)
	}
}

const (
	RegisterGpio4FieldFunwpdShift = 7
	RegisterGpio4FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio4Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio4FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio4Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio4FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio4Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio4FieldFunieMask) != 0
}

// SetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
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

// GetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio4Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio4FieldFundrvMask) >> RegisterGpio4FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio4Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio4FieldFundrvMask)|(uint32(value)<<RegisterGpio4FieldFundrvShift))
}

const (
	RegisterGpio4FieldMcuselShift = 12
	RegisterGpio4FieldMcuselMask  = 0x7000
)

// GetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio4Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio4FieldMcuselMask) >> RegisterGpio4FieldMcuselShift)
}

// SetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio4Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio4FieldMcuselMask)|(uint32(value)<<RegisterGpio4FieldMcuselShift))
}

const (
	RegisterGpio4FieldFilterenShift = 15
	RegisterGpio4FieldFilterenMask  = 0x8000
)

// GetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio4Type) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio4FieldFilterenMask) != 0
}

// SetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio4Type) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio4FieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio4FieldFilterenMask)
	}
}

// RegisterGpio5Type Configuration register for pin GPIO5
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

// GetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio5Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio5FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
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

// GetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio5Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio5FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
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

// GetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio5Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio5FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio5Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio5FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio5Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio5FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio5Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio5FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio5FieldMcuieMask)
	}
}

const (
	RegisterGpio5FieldFunwpdShift = 7
	RegisterGpio5FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio5Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio5FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio5Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio5FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio5Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio5FieldFunieMask) != 0
}

// SetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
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

// GetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio5Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio5FieldFundrvMask) >> RegisterGpio5FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio5Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio5FieldFundrvMask)|(uint32(value)<<RegisterGpio5FieldFundrvShift))
}

const (
	RegisterGpio5FieldMcuselShift = 12
	RegisterGpio5FieldMcuselMask  = 0x7000
)

// GetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio5Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio5FieldMcuselMask) >> RegisterGpio5FieldMcuselShift)
}

// SetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio5Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio5FieldMcuselMask)|(uint32(value)<<RegisterGpio5FieldMcuselShift))
}

const (
	RegisterGpio5FieldFilterenShift = 15
	RegisterGpio5FieldFilterenMask  = 0x8000
)

// GetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio5Type) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio5FieldFilterenMask) != 0
}

// SetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio5Type) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio5FieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio5FieldFilterenMask)
	}
}

// RegisterGpio6Type Configuration register for pin GPIO6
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

// GetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio6Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio6FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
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

// GetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio6Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio6FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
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

// GetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio6Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio6FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio6Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio6FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio6Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio6FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio6Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio6FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio6FieldMcuieMask)
	}
}

const (
	RegisterGpio6FieldFunwpdShift = 7
	RegisterGpio6FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio6Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio6FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio6Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio6FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio6Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio6FieldFunieMask) != 0
}

// SetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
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

// GetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio6Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio6FieldFundrvMask) >> RegisterGpio6FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio6Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio6FieldFundrvMask)|(uint32(value)<<RegisterGpio6FieldFundrvShift))
}

const (
	RegisterGpio6FieldMcuselShift = 12
	RegisterGpio6FieldMcuselMask  = 0x7000
)

// GetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio6Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio6FieldMcuselMask) >> RegisterGpio6FieldMcuselShift)
}

// SetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio6Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio6FieldMcuselMask)|(uint32(value)<<RegisterGpio6FieldMcuselShift))
}

const (
	RegisterGpio6FieldFilterenShift = 15
	RegisterGpio6FieldFilterenMask  = 0x8000
)

// GetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio6Type) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio6FieldFilterenMask) != 0
}

// SetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio6Type) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio6FieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio6FieldFilterenMask)
	}
}

// RegisterGpio7Type Configuration register for pin GPIO7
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

// GetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio7Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio7FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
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

// GetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio7Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio7FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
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

// GetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio7Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio7FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio7Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio7FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio7Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio7FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio7Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio7FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio7FieldMcuieMask)
	}
}

const (
	RegisterGpio7FieldFunwpdShift = 7
	RegisterGpio7FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio7Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio7FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio7Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio7FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio7Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio7FieldFunieMask) != 0
}

// SetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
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

// GetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio7Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio7FieldFundrvMask) >> RegisterGpio7FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio7Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio7FieldFundrvMask)|(uint32(value)<<RegisterGpio7FieldFundrvShift))
}

const (
	RegisterGpio7FieldMcuselShift = 12
	RegisterGpio7FieldMcuselMask  = 0x7000
)

// GetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio7Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio7FieldMcuselMask) >> RegisterGpio7FieldMcuselShift)
}

// SetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio7Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio7FieldMcuselMask)|(uint32(value)<<RegisterGpio7FieldMcuselShift))
}

const (
	RegisterGpio7FieldFilterenShift = 15
	RegisterGpio7FieldFilterenMask  = 0x8000
)

// GetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio7Type) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio7FieldFilterenMask) != 0
}

// SetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio7Type) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio7FieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio7FieldFilterenMask)
	}
}

// RegisterGpio8Type Configuration register for pin GPIO8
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

// GetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio8Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio8FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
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

// GetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio8Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio8FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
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

// GetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio8Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio8FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio8Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio8FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio8Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio8FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio8Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio8FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio8FieldMcuieMask)
	}
}

const (
	RegisterGpio8FieldFunwpdShift = 7
	RegisterGpio8FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio8Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio8FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio8Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio8FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio8Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio8FieldFunieMask) != 0
}

// SetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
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

// GetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio8Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio8FieldFundrvMask) >> RegisterGpio8FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio8Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio8FieldFundrvMask)|(uint32(value)<<RegisterGpio8FieldFundrvShift))
}

const (
	RegisterGpio8FieldMcuselShift = 12
	RegisterGpio8FieldMcuselMask  = 0x7000
)

// GetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio8Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio8FieldMcuselMask) >> RegisterGpio8FieldMcuselShift)
}

// SetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio8Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio8FieldMcuselMask)|(uint32(value)<<RegisterGpio8FieldMcuselShift))
}

const (
	RegisterGpio8FieldFilterenShift = 15
	RegisterGpio8FieldFilterenMask  = 0x8000
)

// GetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio8Type) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio8FieldFilterenMask) != 0
}

// SetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio8Type) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio8FieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio8FieldFilterenMask)
	}
}

// RegisterGpio9Type Configuration register for pin GPIO9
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

// GetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio9Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio9FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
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

// GetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio9Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio9FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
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

// GetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio9Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio9FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio9Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio9FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio9Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio9FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio9Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio9FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio9FieldMcuieMask)
	}
}

const (
	RegisterGpio9FieldFunwpdShift = 7
	RegisterGpio9FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio9Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio9FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio9Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio9FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio9Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio9FieldFunieMask) != 0
}

// SetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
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

// GetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio9Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio9FieldFundrvMask) >> RegisterGpio9FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio9Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio9FieldFundrvMask)|(uint32(value)<<RegisterGpio9FieldFundrvShift))
}

const (
	RegisterGpio9FieldMcuselShift = 12
	RegisterGpio9FieldMcuselMask  = 0x7000
)

// GetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio9Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio9FieldMcuselMask) >> RegisterGpio9FieldMcuselShift)
}

// SetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio9Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio9FieldMcuselMask)|(uint32(value)<<RegisterGpio9FieldMcuselShift))
}

const (
	RegisterGpio9FieldFilterenShift = 15
	RegisterGpio9FieldFilterenMask  = 0x8000
)

// GetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio9Type) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio9FieldFilterenMask) != 0
}

// SetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio9Type) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio9FieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio9FieldFilterenMask)
	}
}

// RegisterGpio10Type Configuration register for pin GPIO10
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

// GetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio10Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio10FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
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

// GetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio10Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio10FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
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

// GetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio10Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio10FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio10Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio10FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio10Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio10FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio10Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio10FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio10FieldMcuieMask)
	}
}

const (
	RegisterGpio10FieldFunwpdShift = 7
	RegisterGpio10FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio10Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio10FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio10Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio10FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio10Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio10FieldFunieMask) != 0
}

// SetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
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

// GetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio10Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio10FieldFundrvMask) >> RegisterGpio10FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio10Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio10FieldFundrvMask)|(uint32(value)<<RegisterGpio10FieldFundrvShift))
}

const (
	RegisterGpio10FieldMcuselShift = 12
	RegisterGpio10FieldMcuselMask  = 0x7000
)

// GetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio10Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio10FieldMcuselMask) >> RegisterGpio10FieldMcuselShift)
}

// SetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio10Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio10FieldMcuselMask)|(uint32(value)<<RegisterGpio10FieldMcuselShift))
}

const (
	RegisterGpio10FieldFilterenShift = 15
	RegisterGpio10FieldFilterenMask  = 0x8000
)

// GetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio10Type) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio10FieldFilterenMask) != 0
}

// SetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio10Type) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio10FieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio10FieldFilterenMask)
	}
}

// RegisterGpio11Type Configuration register for pin GPIO11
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

// GetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio11Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio11FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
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

// GetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio11Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio11FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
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

// GetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio11Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio11FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio11Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio11FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio11Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio11FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio11Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio11FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio11FieldMcuieMask)
	}
}

const (
	RegisterGpio11FieldFunwpdShift = 7
	RegisterGpio11FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio11Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio11FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio11Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio11FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio11Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio11FieldFunieMask) != 0
}

// SetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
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

// GetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio11Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio11FieldFundrvMask) >> RegisterGpio11FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio11Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio11FieldFundrvMask)|(uint32(value)<<RegisterGpio11FieldFundrvShift))
}

const (
	RegisterGpio11FieldMcuselShift = 12
	RegisterGpio11FieldMcuselMask  = 0x7000
)

// GetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio11Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio11FieldMcuselMask) >> RegisterGpio11FieldMcuselShift)
}

// SetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio11Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio11FieldMcuselMask)|(uint32(value)<<RegisterGpio11FieldMcuselShift))
}

const (
	RegisterGpio11FieldFilterenShift = 15
	RegisterGpio11FieldFilterenMask  = 0x8000
)

// GetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio11Type) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio11FieldFilterenMask) != 0
}

// SetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio11Type) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio11FieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio11FieldFilterenMask)
	}
}

// RegisterGpio12Type Configuration register for pin GPIO12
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

// GetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio12Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio12FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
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

// GetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio12Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio12FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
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

// GetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio12Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio12FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio12Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio12FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio12Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio12FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio12Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio12FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio12FieldMcuieMask)
	}
}

const (
	RegisterGpio12FieldFunwpdShift = 7
	RegisterGpio12FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio12Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio12FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio12Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio12FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio12Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio12FieldFunieMask) != 0
}

// SetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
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

// GetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio12Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio12FieldFundrvMask) >> RegisterGpio12FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio12Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio12FieldFundrvMask)|(uint32(value)<<RegisterGpio12FieldFundrvShift))
}

const (
	RegisterGpio12FieldMcuselShift = 12
	RegisterGpio12FieldMcuselMask  = 0x7000
)

// GetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio12Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio12FieldMcuselMask) >> RegisterGpio12FieldMcuselShift)
}

// SetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio12Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio12FieldMcuselMask)|(uint32(value)<<RegisterGpio12FieldMcuselShift))
}

const (
	RegisterGpio12FieldFilterenShift = 15
	RegisterGpio12FieldFilterenMask  = 0x8000
)

// GetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio12Type) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio12FieldFilterenMask) != 0
}

// SetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio12Type) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio12FieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio12FieldFilterenMask)
	}
}

// RegisterGpio13Type Configuration register for pin GPIO13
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

// GetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio13Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio13FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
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

// GetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio13Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio13FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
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

// GetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio13Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio13FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio13Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio13FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio13Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio13FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio13Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio13FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio13FieldMcuieMask)
	}
}

const (
	RegisterGpio13FieldFunwpdShift = 7
	RegisterGpio13FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio13Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio13FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio13Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio13FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio13Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio13FieldFunieMask) != 0
}

// SetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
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

// GetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio13Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio13FieldFundrvMask) >> RegisterGpio13FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio13Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio13FieldFundrvMask)|(uint32(value)<<RegisterGpio13FieldFundrvShift))
}

const (
	RegisterGpio13FieldMcuselShift = 12
	RegisterGpio13FieldMcuselMask  = 0x7000
)

// GetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio13Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio13FieldMcuselMask) >> RegisterGpio13FieldMcuselShift)
}

// SetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio13Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio13FieldMcuselMask)|(uint32(value)<<RegisterGpio13FieldMcuselShift))
}

const (
	RegisterGpio13FieldFilterenShift = 15
	RegisterGpio13FieldFilterenMask  = 0x8000
)

// GetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio13Type) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio13FieldFilterenMask) != 0
}

// SetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio13Type) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio13FieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio13FieldFilterenMask)
	}
}

// RegisterGpio14Type Configuration register for pin GPIO14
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

// GetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio14Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio14FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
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

// GetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio14Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio14FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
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

// GetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio14Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio14FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio14Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio14FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio14Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio14FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio14Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio14FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio14FieldMcuieMask)
	}
}

const (
	RegisterGpio14FieldFunwpdShift = 7
	RegisterGpio14FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio14Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio14FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio14Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio14FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio14Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio14FieldFunieMask) != 0
}

// SetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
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

// GetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio14Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio14FieldFundrvMask) >> RegisterGpio14FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio14Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio14FieldFundrvMask)|(uint32(value)<<RegisterGpio14FieldFundrvShift))
}

const (
	RegisterGpio14FieldMcuselShift = 12
	RegisterGpio14FieldMcuselMask  = 0x7000
)

// GetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio14Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio14FieldMcuselMask) >> RegisterGpio14FieldMcuselShift)
}

// SetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio14Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio14FieldMcuselMask)|(uint32(value)<<RegisterGpio14FieldMcuselShift))
}

const (
	RegisterGpio14FieldFilterenShift = 15
	RegisterGpio14FieldFilterenMask  = 0x8000
)

// GetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio14Type) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio14FieldFilterenMask) != 0
}

// SetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio14Type) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio14FieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio14FieldFilterenMask)
	}
}

// RegisterGpio15Type Configuration register for pin GPIO15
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

// GetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio15Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio15FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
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

// GetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio15Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio15FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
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

// GetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio15Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio15FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio15Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio15FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio15Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio15FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio15Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio15FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio15FieldMcuieMask)
	}
}

const (
	RegisterGpio15FieldFunwpdShift = 7
	RegisterGpio15FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio15Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio15FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio15Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio15FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio15Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio15FieldFunieMask) != 0
}

// SetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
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

// GetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio15Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio15FieldFundrvMask) >> RegisterGpio15FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio15Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio15FieldFundrvMask)|(uint32(value)<<RegisterGpio15FieldFundrvShift))
}

const (
	RegisterGpio15FieldMcuselShift = 12
	RegisterGpio15FieldMcuselMask  = 0x7000
)

// GetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio15Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio15FieldMcuselMask) >> RegisterGpio15FieldMcuselShift)
}

// SetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio15Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio15FieldMcuselMask)|(uint32(value)<<RegisterGpio15FieldMcuselShift))
}

const (
	RegisterGpio15FieldFilterenShift = 15
	RegisterGpio15FieldFilterenMask  = 0x8000
)

// GetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio15Type) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio15FieldFilterenMask) != 0
}

// SetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio15Type) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio15FieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio15FieldFilterenMask)
	}
}

// RegisterGpio16Type Configuration register for pin GPIO16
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

// GetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio16Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio16FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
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

// GetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio16Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio16FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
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

// GetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio16Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio16FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio16Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio16FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio16Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio16FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio16Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio16FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio16FieldMcuieMask)
	}
}

const (
	RegisterGpio16FieldFunwpdShift = 7
	RegisterGpio16FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio16Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio16FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio16Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio16FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio16Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio16FieldFunieMask) != 0
}

// SetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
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

// GetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio16Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio16FieldFundrvMask) >> RegisterGpio16FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio16Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio16FieldFundrvMask)|(uint32(value)<<RegisterGpio16FieldFundrvShift))
}

const (
	RegisterGpio16FieldMcuselShift = 12
	RegisterGpio16FieldMcuselMask  = 0x7000
)

// GetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio16Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio16FieldMcuselMask) >> RegisterGpio16FieldMcuselShift)
}

// SetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio16Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio16FieldMcuselMask)|(uint32(value)<<RegisterGpio16FieldMcuselShift))
}

const (
	RegisterGpio16FieldFilterenShift = 15
	RegisterGpio16FieldFilterenMask  = 0x8000
)

// GetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio16Type) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio16FieldFilterenMask) != 0
}

// SetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio16Type) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio16FieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio16FieldFilterenMask)
	}
}

// RegisterGpio17Type Configuration register for pin GPIO17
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

// GetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio17Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio17FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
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

// GetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio17Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio17FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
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

// GetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio17Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio17FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio17Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio17FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio17Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio17FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio17Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio17FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio17FieldMcuieMask)
	}
}

const (
	RegisterGpio17FieldFunwpdShift = 7
	RegisterGpio17FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio17Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio17FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio17Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio17FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio17Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio17FieldFunieMask) != 0
}

// SetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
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

// GetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio17Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio17FieldFundrvMask) >> RegisterGpio17FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio17Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio17FieldFundrvMask)|(uint32(value)<<RegisterGpio17FieldFundrvShift))
}

const (
	RegisterGpio17FieldMcuselShift = 12
	RegisterGpio17FieldMcuselMask  = 0x7000
)

// GetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio17Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio17FieldMcuselMask) >> RegisterGpio17FieldMcuselShift)
}

// SetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio17Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio17FieldMcuselMask)|(uint32(value)<<RegisterGpio17FieldMcuselShift))
}

const (
	RegisterGpio17FieldFilterenShift = 15
	RegisterGpio17FieldFilterenMask  = 0x8000
)

// GetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio17Type) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio17FieldFilterenMask) != 0
}

// SetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio17Type) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio17FieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio17FieldFilterenMask)
	}
}

// RegisterGpio18Type Configuration register for pin GPIO18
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

// GetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio18Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio18FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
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

// GetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio18Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio18FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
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

// GetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio18Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio18FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio18Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio18FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio18Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio18FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio18Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio18FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio18FieldMcuieMask)
	}
}

const (
	RegisterGpio18FieldFunwpdShift = 7
	RegisterGpio18FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio18Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio18FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio18Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio18FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio18Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio18FieldFunieMask) != 0
}

// SetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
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

// GetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio18Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio18FieldFundrvMask) >> RegisterGpio18FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio18Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio18FieldFundrvMask)|(uint32(value)<<RegisterGpio18FieldFundrvShift))
}

const (
	RegisterGpio18FieldMcuselShift = 12
	RegisterGpio18FieldMcuselMask  = 0x7000
)

// GetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio18Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio18FieldMcuselMask) >> RegisterGpio18FieldMcuselShift)
}

// SetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio18Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio18FieldMcuselMask)|(uint32(value)<<RegisterGpio18FieldMcuselShift))
}

const (
	RegisterGpio18FieldFilterenShift = 15
	RegisterGpio18FieldFilterenMask  = 0x8000
)

// GetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio18Type) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio18FieldFilterenMask) != 0
}

// SetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio18Type) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio18FieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio18FieldFilterenMask)
	}
}

// RegisterGpio19Type Configuration register for pin GPIO19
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

// GetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio19Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio19FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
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

// GetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio19Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio19FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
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

// GetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio19Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio19FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio19Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio19FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio19Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio19FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio19Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio19FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio19FieldMcuieMask)
	}
}

const (
	RegisterGpio19FieldFunwpdShift = 7
	RegisterGpio19FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio19Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio19FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio19Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio19FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio19Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio19FieldFunieMask) != 0
}

// SetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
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

// GetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio19Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio19FieldFundrvMask) >> RegisterGpio19FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio19Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio19FieldFundrvMask)|(uint32(value)<<RegisterGpio19FieldFundrvShift))
}

const (
	RegisterGpio19FieldMcuselShift = 12
	RegisterGpio19FieldMcuselMask  = 0x7000
)

// GetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio19Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio19FieldMcuselMask) >> RegisterGpio19FieldMcuselShift)
}

// SetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio19Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio19FieldMcuselMask)|(uint32(value)<<RegisterGpio19FieldMcuselShift))
}

const (
	RegisterGpio19FieldFilterenShift = 15
	RegisterGpio19FieldFilterenMask  = 0x8000
)

// GetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio19Type) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio19FieldFilterenMask) != 0
}

// SetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio19Type) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio19FieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio19FieldFilterenMask)
	}
}

// RegisterGpio20Type Configuration register for pin GPIO20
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

// GetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio20Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio20FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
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

// GetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio20Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio20FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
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

// GetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio20Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio20FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio20Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio20FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio20Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio20FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio20Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio20FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio20FieldMcuieMask)
	}
}

const (
	RegisterGpio20FieldFunwpdShift = 7
	RegisterGpio20FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio20Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio20FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio20Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio20FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio20Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio20FieldFunieMask) != 0
}

// SetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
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

// GetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio20Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio20FieldFundrvMask) >> RegisterGpio20FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio20Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio20FieldFundrvMask)|(uint32(value)<<RegisterGpio20FieldFundrvShift))
}

const (
	RegisterGpio20FieldMcuselShift = 12
	RegisterGpio20FieldMcuselMask  = 0x7000
)

// GetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio20Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio20FieldMcuselMask) >> RegisterGpio20FieldMcuselShift)
}

// SetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio20Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio20FieldMcuselMask)|(uint32(value)<<RegisterGpio20FieldMcuselShift))
}

const (
	RegisterGpio20FieldFilterenShift = 15
	RegisterGpio20FieldFilterenMask  = 0x8000
)

// GetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio20Type) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio20FieldFilterenMask) != 0
}

// SetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio20Type) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio20FieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio20FieldFilterenMask)
	}
}

// RegisterGpio21Type Configuration register for pin GPIO21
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

// GetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio21Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio21FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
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

// GetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio21Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio21FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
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

// GetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio21Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio21FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio21Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio21FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio21Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio21FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio21Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio21FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio21FieldMcuieMask)
	}
}

const (
	RegisterGpio21FieldFunwpdShift = 7
	RegisterGpio21FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio21Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio21FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio21Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio21FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio21Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio21FieldFunieMask) != 0
}

// SetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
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

// GetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio21Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio21FieldFundrvMask) >> RegisterGpio21FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio21Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio21FieldFundrvMask)|(uint32(value)<<RegisterGpio21FieldFundrvShift))
}

const (
	RegisterGpio21FieldMcuselShift = 12
	RegisterGpio21FieldMcuselMask  = 0x7000
)

// GetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio21Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio21FieldMcuselMask) >> RegisterGpio21FieldMcuselShift)
}

// SetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio21Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio21FieldMcuselMask)|(uint32(value)<<RegisterGpio21FieldMcuselShift))
}

const (
	RegisterGpio21FieldFilterenShift = 15
	RegisterGpio21FieldFilterenMask  = 0x8000
)

// GetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio21Type) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio21FieldFilterenMask) != 0
}

// SetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio21Type) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio21FieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio21FieldFilterenMask)
	}
}

// RegisterGpio26Type Configuration register for pin GPIO26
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

// GetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio26Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio26FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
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

// GetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio26Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio26FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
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

// GetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio26Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio26FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio26Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio26FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio26Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio26FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio26Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio26FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio26FieldMcuieMask)
	}
}

const (
	RegisterGpio26FieldFunwpdShift = 7
	RegisterGpio26FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio26Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio26FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio26Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio26FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio26Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio26FieldFunieMask) != 0
}

// SetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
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

// GetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio26Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio26FieldFundrvMask) >> RegisterGpio26FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio26Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio26FieldFundrvMask)|(uint32(value)<<RegisterGpio26FieldFundrvShift))
}

const (
	RegisterGpio26FieldMcuselShift = 12
	RegisterGpio26FieldMcuselMask  = 0x7000
)

// GetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio26Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio26FieldMcuselMask) >> RegisterGpio26FieldMcuselShift)
}

// SetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio26Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio26FieldMcuselMask)|(uint32(value)<<RegisterGpio26FieldMcuselShift))
}

const (
	RegisterGpio26FieldFilterenShift = 15
	RegisterGpio26FieldFilterenMask  = 0x8000
)

// GetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio26Type) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio26FieldFilterenMask) != 0
}

// SetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio26Type) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio26FieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio26FieldFilterenMask)
	}
}

// RegisterGpio27Type Configuration register for pin GPIO27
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

// GetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio27Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio27FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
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

// GetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio27Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio27FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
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

// GetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio27Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio27FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio27Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio27FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio27Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio27FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio27Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio27FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio27FieldMcuieMask)
	}
}

const (
	RegisterGpio27FieldFunwpdShift = 7
	RegisterGpio27FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio27Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio27FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio27Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio27FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio27Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio27FieldFunieMask) != 0
}

// SetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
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

// GetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio27Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio27FieldFundrvMask) >> RegisterGpio27FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio27Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio27FieldFundrvMask)|(uint32(value)<<RegisterGpio27FieldFundrvShift))
}

const (
	RegisterGpio27FieldMcuselShift = 12
	RegisterGpio27FieldMcuselMask  = 0x7000
)

// GetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio27Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio27FieldMcuselMask) >> RegisterGpio27FieldMcuselShift)
}

// SetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio27Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio27FieldMcuselMask)|(uint32(value)<<RegisterGpio27FieldMcuselShift))
}

const (
	RegisterGpio27FieldFilterenShift = 15
	RegisterGpio27FieldFilterenMask  = 0x8000
)

// GetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio27Type) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio27FieldFilterenMask) != 0
}

// SetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio27Type) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio27FieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio27FieldFilterenMask)
	}
}

// RegisterGpio28Type Configuration register for pin GPIO28
type RegisterGpio28Type uint32

func (r *RegisterGpio28Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio28Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio28Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio28Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio28Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio28FieldMcuoeShift = 0
	RegisterGpio28FieldMcuoeMask  = 0x1
)

// GetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio28Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio28FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio28Type) SetMcuoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio28FieldMcuoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio28FieldMcuoeMask)
	}
}

const (
	RegisterGpio28FieldSlpselShift = 1
	RegisterGpio28FieldSlpselMask  = 0x2
)

// GetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio28Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio28FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio28Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio28FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio28FieldSlpselMask)
	}
}

const (
	RegisterGpio28FieldMcuwpdShift = 2
	RegisterGpio28FieldMcuwpdMask  = 0x4
)

// GetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio28Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio28FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio28Type) SetMcuwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio28FieldMcuwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio28FieldMcuwpdMask)
	}
}

const (
	RegisterGpio28FieldMcuwpuShift = 3
	RegisterGpio28FieldMcuwpuMask  = 0x8
)

// GetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio28Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio28FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio28Type) SetMcuwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio28FieldMcuwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio28FieldMcuwpuMask)
	}
}

const (
	RegisterGpio28FieldMcuieShift = 4
	RegisterGpio28FieldMcuieMask  = 0x10
)

// GetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio28Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio28FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio28Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio28FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio28FieldMcuieMask)
	}
}

const (
	RegisterGpio28FieldFunwpdShift = 7
	RegisterGpio28FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio28Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio28FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio28Type) SetFunwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio28FieldFunwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio28FieldFunwpdMask)
	}
}

const (
	RegisterGpio28FieldFunwpuShift = 8
	RegisterGpio28FieldFunwpuMask  = 0x100
)

// GetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio28Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio28FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio28Type) SetFunwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio28FieldFunwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio28FieldFunwpuMask)
	}
}

const (
	RegisterGpio28FieldFunieShift = 9
	RegisterGpio28FieldFunieMask  = 0x200
)

// GetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio28Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio28FieldFunieMask) != 0
}

// SetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio28Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio28FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio28FieldFunieMask)
	}
}

const (
	RegisterGpio28FieldFundrvShift = 10
	RegisterGpio28FieldFundrvMask  = 0xc00
)

// GetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio28Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio28FieldFundrvMask) >> RegisterGpio28FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio28Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio28FieldFundrvMask)|(uint32(value)<<RegisterGpio28FieldFundrvShift))
}

const (
	RegisterGpio28FieldMcuselShift = 12
	RegisterGpio28FieldMcuselMask  = 0x7000
)

// GetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio28Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio28FieldMcuselMask) >> RegisterGpio28FieldMcuselShift)
}

// SetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio28Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio28FieldMcuselMask)|(uint32(value)<<RegisterGpio28FieldMcuselShift))
}

const (
	RegisterGpio28FieldFilterenShift = 15
	RegisterGpio28FieldFilterenMask  = 0x8000
)

// GetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio28Type) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio28FieldFilterenMask) != 0
}

// SetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio28Type) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio28FieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio28FieldFilterenMask)
	}
}

// RegisterGpio29Type Configuration register for pin GPIO29
type RegisterGpio29Type uint32

func (r *RegisterGpio29Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio29Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio29Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio29Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio29Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio29FieldMcuoeShift = 0
	RegisterGpio29FieldMcuoeMask  = 0x1
)

// GetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio29Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio29FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio29Type) SetMcuoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio29FieldMcuoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio29FieldMcuoeMask)
	}
}

const (
	RegisterGpio29FieldSlpselShift = 1
	RegisterGpio29FieldSlpselMask  = 0x2
)

// GetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio29Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio29FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio29Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio29FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio29FieldSlpselMask)
	}
}

const (
	RegisterGpio29FieldMcuwpdShift = 2
	RegisterGpio29FieldMcuwpdMask  = 0x4
)

// GetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio29Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio29FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio29Type) SetMcuwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio29FieldMcuwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio29FieldMcuwpdMask)
	}
}

const (
	RegisterGpio29FieldMcuwpuShift = 3
	RegisterGpio29FieldMcuwpuMask  = 0x8
)

// GetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio29Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio29FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio29Type) SetMcuwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio29FieldMcuwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio29FieldMcuwpuMask)
	}
}

const (
	RegisterGpio29FieldMcuieShift = 4
	RegisterGpio29FieldMcuieMask  = 0x10
)

// GetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio29Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio29FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio29Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio29FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio29FieldMcuieMask)
	}
}

const (
	RegisterGpio29FieldFunwpdShift = 7
	RegisterGpio29FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio29Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio29FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio29Type) SetFunwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio29FieldFunwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio29FieldFunwpdMask)
	}
}

const (
	RegisterGpio29FieldFunwpuShift = 8
	RegisterGpio29FieldFunwpuMask  = 0x100
)

// GetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio29Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio29FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio29Type) SetFunwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio29FieldFunwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio29FieldFunwpuMask)
	}
}

const (
	RegisterGpio29FieldFunieShift = 9
	RegisterGpio29FieldFunieMask  = 0x200
)

// GetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio29Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio29FieldFunieMask) != 0
}

// SetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio29Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio29FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio29FieldFunieMask)
	}
}

const (
	RegisterGpio29FieldFundrvShift = 10
	RegisterGpio29FieldFundrvMask  = 0xc00
)

// GetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio29Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio29FieldFundrvMask) >> RegisterGpio29FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio29Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio29FieldFundrvMask)|(uint32(value)<<RegisterGpio29FieldFundrvShift))
}

const (
	RegisterGpio29FieldMcuselShift = 12
	RegisterGpio29FieldMcuselMask  = 0x7000
)

// GetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio29Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio29FieldMcuselMask) >> RegisterGpio29FieldMcuselShift)
}

// SetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio29Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio29FieldMcuselMask)|(uint32(value)<<RegisterGpio29FieldMcuselShift))
}

const (
	RegisterGpio29FieldFilterenShift = 15
	RegisterGpio29FieldFilterenMask  = 0x8000
)

// GetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio29Type) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio29FieldFilterenMask) != 0
}

// SetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio29Type) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio29FieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio29FieldFilterenMask)
	}
}

// RegisterGpio30Type Configuration register for pin GPIO30
type RegisterGpio30Type uint32

func (r *RegisterGpio30Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio30Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio30Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio30Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio30Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio30FieldMcuoeShift = 0
	RegisterGpio30FieldMcuoeMask  = 0x1
)

// GetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio30Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio30FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio30Type) SetMcuoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio30FieldMcuoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio30FieldMcuoeMask)
	}
}

const (
	RegisterGpio30FieldSlpselShift = 1
	RegisterGpio30FieldSlpselMask  = 0x2
)

// GetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio30Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio30FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio30Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio30FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio30FieldSlpselMask)
	}
}

const (
	RegisterGpio30FieldMcuwpdShift = 2
	RegisterGpio30FieldMcuwpdMask  = 0x4
)

// GetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio30Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio30FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio30Type) SetMcuwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio30FieldMcuwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio30FieldMcuwpdMask)
	}
}

const (
	RegisterGpio30FieldMcuwpuShift = 3
	RegisterGpio30FieldMcuwpuMask  = 0x8
)

// GetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio30Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio30FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio30Type) SetMcuwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio30FieldMcuwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio30FieldMcuwpuMask)
	}
}

const (
	RegisterGpio30FieldMcuieShift = 4
	RegisterGpio30FieldMcuieMask  = 0x10
)

// GetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio30Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio30FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio30Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio30FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio30FieldMcuieMask)
	}
}

const (
	RegisterGpio30FieldFunwpdShift = 7
	RegisterGpio30FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio30Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio30FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio30Type) SetFunwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio30FieldFunwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio30FieldFunwpdMask)
	}
}

const (
	RegisterGpio30FieldFunwpuShift = 8
	RegisterGpio30FieldFunwpuMask  = 0x100
)

// GetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio30Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio30FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio30Type) SetFunwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio30FieldFunwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio30FieldFunwpuMask)
	}
}

const (
	RegisterGpio30FieldFunieShift = 9
	RegisterGpio30FieldFunieMask  = 0x200
)

// GetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio30Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio30FieldFunieMask) != 0
}

// SetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio30Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio30FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio30FieldFunieMask)
	}
}

const (
	RegisterGpio30FieldFundrvShift = 10
	RegisterGpio30FieldFundrvMask  = 0xc00
)

// GetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio30Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio30FieldFundrvMask) >> RegisterGpio30FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio30Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio30FieldFundrvMask)|(uint32(value)<<RegisterGpio30FieldFundrvShift))
}

const (
	RegisterGpio30FieldMcuselShift = 12
	RegisterGpio30FieldMcuselMask  = 0x7000
)

// GetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio30Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio30FieldMcuselMask) >> RegisterGpio30FieldMcuselShift)
}

// SetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio30Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio30FieldMcuselMask)|(uint32(value)<<RegisterGpio30FieldMcuselShift))
}

const (
	RegisterGpio30FieldFilterenShift = 15
	RegisterGpio30FieldFilterenMask  = 0x8000
)

// GetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio30Type) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio30FieldFilterenMask) != 0
}

// SetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio30Type) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio30FieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio30FieldFilterenMask)
	}
}

// RegisterGpio31Type Configuration register for pin GPIO31
type RegisterGpio31Type uint32

func (r *RegisterGpio31Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio31Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio31Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio31Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio31Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio31FieldMcuoeShift = 0
	RegisterGpio31FieldMcuoeMask  = 0x1
)

// GetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio31Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio31FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio31Type) SetMcuoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio31FieldMcuoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio31FieldMcuoeMask)
	}
}

const (
	RegisterGpio31FieldSlpselShift = 1
	RegisterGpio31FieldSlpselMask  = 0x2
)

// GetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio31Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio31FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio31Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio31FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio31FieldSlpselMask)
	}
}

const (
	RegisterGpio31FieldMcuwpdShift = 2
	RegisterGpio31FieldMcuwpdMask  = 0x4
)

// GetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio31Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio31FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio31Type) SetMcuwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio31FieldMcuwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio31FieldMcuwpdMask)
	}
}

const (
	RegisterGpio31FieldMcuwpuShift = 3
	RegisterGpio31FieldMcuwpuMask  = 0x8
)

// GetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio31Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio31FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio31Type) SetMcuwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio31FieldMcuwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio31FieldMcuwpuMask)
	}
}

const (
	RegisterGpio31FieldMcuieShift = 4
	RegisterGpio31FieldMcuieMask  = 0x10
)

// GetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio31Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio31FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio31Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio31FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio31FieldMcuieMask)
	}
}

const (
	RegisterGpio31FieldFunwpdShift = 7
	RegisterGpio31FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio31Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio31FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio31Type) SetFunwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio31FieldFunwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio31FieldFunwpdMask)
	}
}

const (
	RegisterGpio31FieldFunwpuShift = 8
	RegisterGpio31FieldFunwpuMask  = 0x100
)

// GetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio31Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio31FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio31Type) SetFunwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio31FieldFunwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio31FieldFunwpuMask)
	}
}

const (
	RegisterGpio31FieldFunieShift = 9
	RegisterGpio31FieldFunieMask  = 0x200
)

// GetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio31Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio31FieldFunieMask) != 0
}

// SetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio31Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio31FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio31FieldFunieMask)
	}
}

const (
	RegisterGpio31FieldFundrvShift = 10
	RegisterGpio31FieldFundrvMask  = 0xc00
)

// GetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio31Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio31FieldFundrvMask) >> RegisterGpio31FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio31Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio31FieldFundrvMask)|(uint32(value)<<RegisterGpio31FieldFundrvShift))
}

const (
	RegisterGpio31FieldMcuselShift = 12
	RegisterGpio31FieldMcuselMask  = 0x7000
)

// GetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio31Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio31FieldMcuselMask) >> RegisterGpio31FieldMcuselShift)
}

// SetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio31Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio31FieldMcuselMask)|(uint32(value)<<RegisterGpio31FieldMcuselShift))
}

const (
	RegisterGpio31FieldFilterenShift = 15
	RegisterGpio31FieldFilterenMask  = 0x8000
)

// GetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio31Type) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio31FieldFilterenMask) != 0
}

// SetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio31Type) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio31FieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio31FieldFilterenMask)
	}
}

// RegisterGpio32Type Configuration register for pin GPIO32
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

// GetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio32Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio32FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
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

// GetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio32Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio32FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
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

// GetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio32Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio32FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio32Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio32FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio32Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio32FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio32Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio32FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio32FieldMcuieMask)
	}
}

const (
	RegisterGpio32FieldFunwpdShift = 7
	RegisterGpio32FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio32Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio32FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio32Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio32FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio32Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio32FieldFunieMask) != 0
}

// SetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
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

// GetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio32Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio32FieldFundrvMask) >> RegisterGpio32FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio32Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio32FieldFundrvMask)|(uint32(value)<<RegisterGpio32FieldFundrvShift))
}

const (
	RegisterGpio32FieldMcuselShift = 12
	RegisterGpio32FieldMcuselMask  = 0x7000
)

// GetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio32Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio32FieldMcuselMask) >> RegisterGpio32FieldMcuselShift)
}

// SetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio32Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio32FieldMcuselMask)|(uint32(value)<<RegisterGpio32FieldMcuselShift))
}

const (
	RegisterGpio32FieldFilterenShift = 15
	RegisterGpio32FieldFilterenMask  = 0x8000
)

// GetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio32Type) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio32FieldFilterenMask) != 0
}

// SetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio32Type) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio32FieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio32FieldFilterenMask)
	}
}

// RegisterGpio33Type Configuration register for pin GPIO33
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

// GetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio33Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio33FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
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

// GetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio33Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio33FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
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

// GetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio33Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio33FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio33Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio33FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio33Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio33FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio33Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio33FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio33FieldMcuieMask)
	}
}

const (
	RegisterGpio33FieldFunwpdShift = 7
	RegisterGpio33FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio33Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio33FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio33Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio33FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio33Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio33FieldFunieMask) != 0
}

// SetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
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

// GetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio33Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio33FieldFundrvMask) >> RegisterGpio33FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio33Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio33FieldFundrvMask)|(uint32(value)<<RegisterGpio33FieldFundrvShift))
}

const (
	RegisterGpio33FieldMcuselShift = 12
	RegisterGpio33FieldMcuselMask  = 0x7000
)

// GetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio33Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio33FieldMcuselMask) >> RegisterGpio33FieldMcuselShift)
}

// SetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio33Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio33FieldMcuselMask)|(uint32(value)<<RegisterGpio33FieldMcuselShift))
}

const (
	RegisterGpio33FieldFilterenShift = 15
	RegisterGpio33FieldFilterenMask  = 0x8000
)

// GetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio33Type) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio33FieldFilterenMask) != 0
}

// SetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio33Type) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio33FieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio33FieldFilterenMask)
	}
}

// RegisterGpio34Type Configuration register for pin GPIO34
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

// GetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio34Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio34FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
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

// GetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio34Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio34FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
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

// GetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio34Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio34FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio34Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio34FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio34Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio34FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio34Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio34FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio34FieldMcuieMask)
	}
}

const (
	RegisterGpio34FieldFunwpdShift = 7
	RegisterGpio34FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio34Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio34FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio34Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio34FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio34Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio34FieldFunieMask) != 0
}

// SetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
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

// GetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio34Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio34FieldFundrvMask) >> RegisterGpio34FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio34Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio34FieldFundrvMask)|(uint32(value)<<RegisterGpio34FieldFundrvShift))
}

const (
	RegisterGpio34FieldMcuselShift = 12
	RegisterGpio34FieldMcuselMask  = 0x7000
)

// GetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio34Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio34FieldMcuselMask) >> RegisterGpio34FieldMcuselShift)
}

// SetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio34Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio34FieldMcuselMask)|(uint32(value)<<RegisterGpio34FieldMcuselShift))
}

const (
	RegisterGpio34FieldFilterenShift = 15
	RegisterGpio34FieldFilterenMask  = 0x8000
)

// GetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio34Type) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio34FieldFilterenMask) != 0
}

// SetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio34Type) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio34FieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio34FieldFilterenMask)
	}
}

// RegisterGpio35Type Configuration register for pin GPIO35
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

// GetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio35Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio35FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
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

// GetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio35Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio35FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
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

// GetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio35Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio35FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio35Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio35FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio35Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio35FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio35Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio35FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio35FieldMcuieMask)
	}
}

const (
	RegisterGpio35FieldFunwpdShift = 7
	RegisterGpio35FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio35Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio35FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio35Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio35FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio35Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio35FieldFunieMask) != 0
}

// SetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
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

// GetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio35Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio35FieldFundrvMask) >> RegisterGpio35FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio35Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio35FieldFundrvMask)|(uint32(value)<<RegisterGpio35FieldFundrvShift))
}

const (
	RegisterGpio35FieldMcuselShift = 12
	RegisterGpio35FieldMcuselMask  = 0x7000
)

// GetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio35Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio35FieldMcuselMask) >> RegisterGpio35FieldMcuselShift)
}

// SetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio35Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio35FieldMcuselMask)|(uint32(value)<<RegisterGpio35FieldMcuselShift))
}

const (
	RegisterGpio35FieldFilterenShift = 15
	RegisterGpio35FieldFilterenMask  = 0x8000
)

// GetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio35Type) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio35FieldFilterenMask) != 0
}

// SetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio35Type) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio35FieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio35FieldFilterenMask)
	}
}

// RegisterGpio36Type Configuration register for pin GPIO36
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

// GetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio36Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio36FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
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

// GetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio36Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio36FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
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

// GetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio36Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio36FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio36Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio36FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio36Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio36FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio36Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio36FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio36FieldMcuieMask)
	}
}

const (
	RegisterGpio36FieldFunwpdShift = 7
	RegisterGpio36FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio36Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio36FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio36Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio36FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio36Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio36FieldFunieMask) != 0
}

// SetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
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

// GetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio36Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio36FieldFundrvMask) >> RegisterGpio36FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio36Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio36FieldFundrvMask)|(uint32(value)<<RegisterGpio36FieldFundrvShift))
}

const (
	RegisterGpio36FieldMcuselShift = 12
	RegisterGpio36FieldMcuselMask  = 0x7000
)

// GetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio36Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio36FieldMcuselMask) >> RegisterGpio36FieldMcuselShift)
}

// SetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio36Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio36FieldMcuselMask)|(uint32(value)<<RegisterGpio36FieldMcuselShift))
}

const (
	RegisterGpio36FieldFilterenShift = 15
	RegisterGpio36FieldFilterenMask  = 0x8000
)

// GetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio36Type) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio36FieldFilterenMask) != 0
}

// SetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio36Type) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio36FieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio36FieldFilterenMask)
	}
}

// RegisterGpio37Type Configuration register for pin GPIO37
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

// GetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio37Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio37FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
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

// GetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio37Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio37FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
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

// GetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio37Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio37FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio37Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio37FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio37Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio37FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio37Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio37FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio37FieldMcuieMask)
	}
}

const (
	RegisterGpio37FieldFunwpdShift = 7
	RegisterGpio37FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio37Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio37FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio37Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio37FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio37Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio37FieldFunieMask) != 0
}

// SetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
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

// GetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio37Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio37FieldFundrvMask) >> RegisterGpio37FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio37Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio37FieldFundrvMask)|(uint32(value)<<RegisterGpio37FieldFundrvShift))
}

const (
	RegisterGpio37FieldMcuselShift = 12
	RegisterGpio37FieldMcuselMask  = 0x7000
)

// GetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio37Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio37FieldMcuselMask) >> RegisterGpio37FieldMcuselShift)
}

// SetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio37Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio37FieldMcuselMask)|(uint32(value)<<RegisterGpio37FieldMcuselShift))
}

const (
	RegisterGpio37FieldFilterenShift = 15
	RegisterGpio37FieldFilterenMask  = 0x8000
)

// GetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio37Type) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio37FieldFilterenMask) != 0
}

// SetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio37Type) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio37FieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio37FieldFilterenMask)
	}
}

// RegisterGpio38Type Configuration register for pin GPIO38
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

// GetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio38Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio38FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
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

// GetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio38Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio38FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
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

// GetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio38Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio38FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio38Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio38FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio38Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio38FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio38Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio38FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio38FieldMcuieMask)
	}
}

const (
	RegisterGpio38FieldFunwpdShift = 7
	RegisterGpio38FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio38Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio38FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio38Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio38FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio38Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio38FieldFunieMask) != 0
}

// SetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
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

// GetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio38Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio38FieldFundrvMask) >> RegisterGpio38FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio38Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio38FieldFundrvMask)|(uint32(value)<<RegisterGpio38FieldFundrvShift))
}

const (
	RegisterGpio38FieldMcuselShift = 12
	RegisterGpio38FieldMcuselMask  = 0x7000
)

// GetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio38Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio38FieldMcuselMask) >> RegisterGpio38FieldMcuselShift)
}

// SetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio38Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio38FieldMcuselMask)|(uint32(value)<<RegisterGpio38FieldMcuselShift))
}

const (
	RegisterGpio38FieldFilterenShift = 15
	RegisterGpio38FieldFilterenMask  = 0x8000
)

// GetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio38Type) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio38FieldFilterenMask) != 0
}

// SetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio38Type) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio38FieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio38FieldFilterenMask)
	}
}

// RegisterGpio39Type Configuration register for pin GPIO39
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

// GetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio39Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio39FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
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

// GetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio39Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio39FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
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

// GetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio39Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio39FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio39Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio39FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio39Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio39FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio39Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio39FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio39FieldMcuieMask)
	}
}

const (
	RegisterGpio39FieldFunwpdShift = 7
	RegisterGpio39FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio39Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio39FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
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

// GetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio39Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio39FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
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

// GetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio39Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio39FieldFunieMask) != 0
}

// SetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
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

// GetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio39Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio39FieldFundrvMask) >> RegisterGpio39FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio39Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio39FieldFundrvMask)|(uint32(value)<<RegisterGpio39FieldFundrvShift))
}

const (
	RegisterGpio39FieldMcuselShift = 12
	RegisterGpio39FieldMcuselMask  = 0x7000
)

// GetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio39Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio39FieldMcuselMask) >> RegisterGpio39FieldMcuselShift)
}

// SetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio39Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio39FieldMcuselMask)|(uint32(value)<<RegisterGpio39FieldMcuselShift))
}

const (
	RegisterGpio39FieldFilterenShift = 15
	RegisterGpio39FieldFilterenMask  = 0x8000
)

// GetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio39Type) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio39FieldFilterenMask) != 0
}

// SetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio39Type) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio39FieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio39FieldFilterenMask)
	}
}

// RegisterGpio40Type Configuration register for pin GPIO40
type RegisterGpio40Type uint32

func (r *RegisterGpio40Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio40Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio40Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio40Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio40Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio40FieldMcuoeShift = 0
	RegisterGpio40FieldMcuoeMask  = 0x1
)

// GetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio40Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio40FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio40Type) SetMcuoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio40FieldMcuoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio40FieldMcuoeMask)
	}
}

const (
	RegisterGpio40FieldSlpselShift = 1
	RegisterGpio40FieldSlpselMask  = 0x2
)

// GetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio40Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio40FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio40Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio40FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio40FieldSlpselMask)
	}
}

const (
	RegisterGpio40FieldMcuwpdShift = 2
	RegisterGpio40FieldMcuwpdMask  = 0x4
)

// GetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio40Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio40FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio40Type) SetMcuwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio40FieldMcuwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio40FieldMcuwpdMask)
	}
}

const (
	RegisterGpio40FieldMcuwpuShift = 3
	RegisterGpio40FieldMcuwpuMask  = 0x8
)

// GetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio40Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio40FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio40Type) SetMcuwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio40FieldMcuwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio40FieldMcuwpuMask)
	}
}

const (
	RegisterGpio40FieldMcuieShift = 4
	RegisterGpio40FieldMcuieMask  = 0x10
)

// GetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio40Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio40FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio40Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio40FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio40FieldMcuieMask)
	}
}

const (
	RegisterGpio40FieldFunwpdShift = 7
	RegisterGpio40FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio40Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio40FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio40Type) SetFunwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio40FieldFunwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio40FieldFunwpdMask)
	}
}

const (
	RegisterGpio40FieldFunwpuShift = 8
	RegisterGpio40FieldFunwpuMask  = 0x100
)

// GetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio40Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio40FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio40Type) SetFunwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio40FieldFunwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio40FieldFunwpuMask)
	}
}

const (
	RegisterGpio40FieldFunieShift = 9
	RegisterGpio40FieldFunieMask  = 0x200
)

// GetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio40Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio40FieldFunieMask) != 0
}

// SetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio40Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio40FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio40FieldFunieMask)
	}
}

const (
	RegisterGpio40FieldFundrvShift = 10
	RegisterGpio40FieldFundrvMask  = 0xc00
)

// GetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio40Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio40FieldFundrvMask) >> RegisterGpio40FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio40Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio40FieldFundrvMask)|(uint32(value)<<RegisterGpio40FieldFundrvShift))
}

const (
	RegisterGpio40FieldMcuselShift = 12
	RegisterGpio40FieldMcuselMask  = 0x7000
)

// GetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio40Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio40FieldMcuselMask) >> RegisterGpio40FieldMcuselShift)
}

// SetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio40Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio40FieldMcuselMask)|(uint32(value)<<RegisterGpio40FieldMcuselShift))
}

const (
	RegisterGpio40FieldFilterenShift = 15
	RegisterGpio40FieldFilterenMask  = 0x8000
)

// GetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio40Type) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio40FieldFilterenMask) != 0
}

// SetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio40Type) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio40FieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio40FieldFilterenMask)
	}
}

// RegisterGpio41Type Configuration register for pin GPIO41
type RegisterGpio41Type uint32

func (r *RegisterGpio41Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio41Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio41Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio41Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio41Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio41FieldMcuoeShift = 0
	RegisterGpio41FieldMcuoeMask  = 0x1
)

// GetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio41Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio41FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio41Type) SetMcuoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio41FieldMcuoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio41FieldMcuoeMask)
	}
}

const (
	RegisterGpio41FieldSlpselShift = 1
	RegisterGpio41FieldSlpselMask  = 0x2
)

// GetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio41Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio41FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio41Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio41FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio41FieldSlpselMask)
	}
}

const (
	RegisterGpio41FieldMcuwpdShift = 2
	RegisterGpio41FieldMcuwpdMask  = 0x4
)

// GetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio41Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio41FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio41Type) SetMcuwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio41FieldMcuwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio41FieldMcuwpdMask)
	}
}

const (
	RegisterGpio41FieldMcuwpuShift = 3
	RegisterGpio41FieldMcuwpuMask  = 0x8
)

// GetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio41Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio41FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio41Type) SetMcuwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio41FieldMcuwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio41FieldMcuwpuMask)
	}
}

const (
	RegisterGpio41FieldMcuieShift = 4
	RegisterGpio41FieldMcuieMask  = 0x10
)

// GetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio41Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio41FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio41Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio41FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio41FieldMcuieMask)
	}
}

const (
	RegisterGpio41FieldFunwpdShift = 7
	RegisterGpio41FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio41Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio41FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio41Type) SetFunwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio41FieldFunwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio41FieldFunwpdMask)
	}
}

const (
	RegisterGpio41FieldFunwpuShift = 8
	RegisterGpio41FieldFunwpuMask  = 0x100
)

// GetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio41Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio41FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio41Type) SetFunwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio41FieldFunwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio41FieldFunwpuMask)
	}
}

const (
	RegisterGpio41FieldFunieShift = 9
	RegisterGpio41FieldFunieMask  = 0x200
)

// GetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio41Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio41FieldFunieMask) != 0
}

// SetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio41Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio41FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio41FieldFunieMask)
	}
}

const (
	RegisterGpio41FieldFundrvShift = 10
	RegisterGpio41FieldFundrvMask  = 0xc00
)

// GetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio41Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio41FieldFundrvMask) >> RegisterGpio41FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio41Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio41FieldFundrvMask)|(uint32(value)<<RegisterGpio41FieldFundrvShift))
}

const (
	RegisterGpio41FieldMcuselShift = 12
	RegisterGpio41FieldMcuselMask  = 0x7000
)

// GetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio41Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio41FieldMcuselMask) >> RegisterGpio41FieldMcuselShift)
}

// SetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio41Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio41FieldMcuselMask)|(uint32(value)<<RegisterGpio41FieldMcuselShift))
}

const (
	RegisterGpio41FieldFilterenShift = 15
	RegisterGpio41FieldFilterenMask  = 0x8000
)

// GetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio41Type) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio41FieldFilterenMask) != 0
}

// SetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio41Type) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio41FieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio41FieldFilterenMask)
	}
}

// RegisterGpio42Type Configuration register for pin GPIO42
type RegisterGpio42Type uint32

func (r *RegisterGpio42Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio42Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio42Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio42Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio42Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio42FieldMcuoeShift = 0
	RegisterGpio42FieldMcuoeMask  = 0x1
)

// GetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio42Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio42FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio42Type) SetMcuoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio42FieldMcuoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio42FieldMcuoeMask)
	}
}

const (
	RegisterGpio42FieldSlpselShift = 1
	RegisterGpio42FieldSlpselMask  = 0x2
)

// GetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio42Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio42FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio42Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio42FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio42FieldSlpselMask)
	}
}

const (
	RegisterGpio42FieldMcuwpdShift = 2
	RegisterGpio42FieldMcuwpdMask  = 0x4
)

// GetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio42Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio42FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio42Type) SetMcuwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio42FieldMcuwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio42FieldMcuwpdMask)
	}
}

const (
	RegisterGpio42FieldMcuwpuShift = 3
	RegisterGpio42FieldMcuwpuMask  = 0x8
)

// GetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio42Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio42FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio42Type) SetMcuwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio42FieldMcuwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio42FieldMcuwpuMask)
	}
}

const (
	RegisterGpio42FieldMcuieShift = 4
	RegisterGpio42FieldMcuieMask  = 0x10
)

// GetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio42Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio42FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio42Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio42FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio42FieldMcuieMask)
	}
}

const (
	RegisterGpio42FieldFunwpdShift = 7
	RegisterGpio42FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio42Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio42FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio42Type) SetFunwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio42FieldFunwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio42FieldFunwpdMask)
	}
}

const (
	RegisterGpio42FieldFunwpuShift = 8
	RegisterGpio42FieldFunwpuMask  = 0x100
)

// GetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio42Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio42FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio42Type) SetFunwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio42FieldFunwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio42FieldFunwpuMask)
	}
}

const (
	RegisterGpio42FieldFunieShift = 9
	RegisterGpio42FieldFunieMask  = 0x200
)

// GetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio42Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio42FieldFunieMask) != 0
}

// SetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio42Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio42FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio42FieldFunieMask)
	}
}

const (
	RegisterGpio42FieldFundrvShift = 10
	RegisterGpio42FieldFundrvMask  = 0xc00
)

// GetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio42Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio42FieldFundrvMask) >> RegisterGpio42FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio42Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio42FieldFundrvMask)|(uint32(value)<<RegisterGpio42FieldFundrvShift))
}

const (
	RegisterGpio42FieldMcuselShift = 12
	RegisterGpio42FieldMcuselMask  = 0x7000
)

// GetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio42Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio42FieldMcuselMask) >> RegisterGpio42FieldMcuselShift)
}

// SetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio42Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio42FieldMcuselMask)|(uint32(value)<<RegisterGpio42FieldMcuselShift))
}

const (
	RegisterGpio42FieldFilterenShift = 15
	RegisterGpio42FieldFilterenMask  = 0x8000
)

// GetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio42Type) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio42FieldFilterenMask) != 0
}

// SetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio42Type) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio42FieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio42FieldFilterenMask)
	}
}

// RegisterGpio43Type Configuration register for pin GPIO43
type RegisterGpio43Type uint32

func (r *RegisterGpio43Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio43Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio43Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio43Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio43Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio43FieldMcuoeShift = 0
	RegisterGpio43FieldMcuoeMask  = 0x1
)

// GetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio43Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio43FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio43Type) SetMcuoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio43FieldMcuoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio43FieldMcuoeMask)
	}
}

const (
	RegisterGpio43FieldSlpselShift = 1
	RegisterGpio43FieldSlpselMask  = 0x2
)

// GetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio43Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio43FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio43Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio43FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio43FieldSlpselMask)
	}
}

const (
	RegisterGpio43FieldMcuwpdShift = 2
	RegisterGpio43FieldMcuwpdMask  = 0x4
)

// GetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio43Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio43FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio43Type) SetMcuwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio43FieldMcuwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio43FieldMcuwpdMask)
	}
}

const (
	RegisterGpio43FieldMcuwpuShift = 3
	RegisterGpio43FieldMcuwpuMask  = 0x8
)

// GetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio43Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio43FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio43Type) SetMcuwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio43FieldMcuwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio43FieldMcuwpuMask)
	}
}

const (
	RegisterGpio43FieldMcuieShift = 4
	RegisterGpio43FieldMcuieMask  = 0x10
)

// GetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio43Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio43FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio43Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio43FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio43FieldMcuieMask)
	}
}

const (
	RegisterGpio43FieldFunwpdShift = 7
	RegisterGpio43FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio43Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio43FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio43Type) SetFunwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio43FieldFunwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio43FieldFunwpdMask)
	}
}

const (
	RegisterGpio43FieldFunwpuShift = 8
	RegisterGpio43FieldFunwpuMask  = 0x100
)

// GetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio43Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio43FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio43Type) SetFunwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio43FieldFunwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio43FieldFunwpuMask)
	}
}

const (
	RegisterGpio43FieldFunieShift = 9
	RegisterGpio43FieldFunieMask  = 0x200
)

// GetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio43Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio43FieldFunieMask) != 0
}

// SetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio43Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio43FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio43FieldFunieMask)
	}
}

const (
	RegisterGpio43FieldFundrvShift = 10
	RegisterGpio43FieldFundrvMask  = 0xc00
)

// GetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio43Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio43FieldFundrvMask) >> RegisterGpio43FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio43Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio43FieldFundrvMask)|(uint32(value)<<RegisterGpio43FieldFundrvShift))
}

const (
	RegisterGpio43FieldMcuselShift = 12
	RegisterGpio43FieldMcuselMask  = 0x7000
)

// GetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio43Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio43FieldMcuselMask) >> RegisterGpio43FieldMcuselShift)
}

// SetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio43Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio43FieldMcuselMask)|(uint32(value)<<RegisterGpio43FieldMcuselShift))
}

const (
	RegisterGpio43FieldFilterenShift = 15
	RegisterGpio43FieldFilterenMask  = 0x8000
)

// GetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio43Type) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio43FieldFilterenMask) != 0
}

// SetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio43Type) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio43FieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio43FieldFilterenMask)
	}
}

// RegisterGpio44Type Configuration register for pin GPIO44
type RegisterGpio44Type uint32

func (r *RegisterGpio44Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio44Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio44Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio44Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio44Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio44FieldMcuoeShift = 0
	RegisterGpio44FieldMcuoeMask  = 0x1
)

// GetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio44Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio44FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio44Type) SetMcuoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio44FieldMcuoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio44FieldMcuoeMask)
	}
}

const (
	RegisterGpio44FieldSlpselShift = 1
	RegisterGpio44FieldSlpselMask  = 0x2
)

// GetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio44Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio44FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio44Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio44FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio44FieldSlpselMask)
	}
}

const (
	RegisterGpio44FieldMcuwpdShift = 2
	RegisterGpio44FieldMcuwpdMask  = 0x4
)

// GetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio44Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio44FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio44Type) SetMcuwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio44FieldMcuwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio44FieldMcuwpdMask)
	}
}

const (
	RegisterGpio44FieldMcuwpuShift = 3
	RegisterGpio44FieldMcuwpuMask  = 0x8
)

// GetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio44Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio44FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio44Type) SetMcuwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio44FieldMcuwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio44FieldMcuwpuMask)
	}
}

const (
	RegisterGpio44FieldMcuieShift = 4
	RegisterGpio44FieldMcuieMask  = 0x10
)

// GetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio44Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio44FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio44Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio44FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio44FieldMcuieMask)
	}
}

const (
	RegisterGpio44FieldFunwpdShift = 7
	RegisterGpio44FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio44Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio44FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio44Type) SetFunwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio44FieldFunwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio44FieldFunwpdMask)
	}
}

const (
	RegisterGpio44FieldFunwpuShift = 8
	RegisterGpio44FieldFunwpuMask  = 0x100
)

// GetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio44Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio44FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio44Type) SetFunwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio44FieldFunwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio44FieldFunwpuMask)
	}
}

const (
	RegisterGpio44FieldFunieShift = 9
	RegisterGpio44FieldFunieMask  = 0x200
)

// GetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio44Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio44FieldFunieMask) != 0
}

// SetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio44Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio44FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio44FieldFunieMask)
	}
}

const (
	RegisterGpio44FieldFundrvShift = 10
	RegisterGpio44FieldFundrvMask  = 0xc00
)

// GetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio44Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio44FieldFundrvMask) >> RegisterGpio44FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio44Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio44FieldFundrvMask)|(uint32(value)<<RegisterGpio44FieldFundrvShift))
}

const (
	RegisterGpio44FieldMcuselShift = 12
	RegisterGpio44FieldMcuselMask  = 0x7000
)

// GetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio44Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio44FieldMcuselMask) >> RegisterGpio44FieldMcuselShift)
}

// SetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio44Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio44FieldMcuselMask)|(uint32(value)<<RegisterGpio44FieldMcuselShift))
}

const (
	RegisterGpio44FieldFilterenShift = 15
	RegisterGpio44FieldFilterenMask  = 0x8000
)

// GetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio44Type) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio44FieldFilterenMask) != 0
}

// SetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio44Type) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio44FieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio44FieldFilterenMask)
	}
}

// RegisterGpio45Type Configuration register for pin GPIO45
type RegisterGpio45Type uint32

func (r *RegisterGpio45Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio45Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio45Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio45Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio45Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio45FieldMcuoeShift = 0
	RegisterGpio45FieldMcuoeMask  = 0x1
)

// GetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio45Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio45FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio45Type) SetMcuoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio45FieldMcuoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio45FieldMcuoeMask)
	}
}

const (
	RegisterGpio45FieldSlpselShift = 1
	RegisterGpio45FieldSlpselMask  = 0x2
)

// GetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio45Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio45FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio45Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio45FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio45FieldSlpselMask)
	}
}

const (
	RegisterGpio45FieldMcuwpdShift = 2
	RegisterGpio45FieldMcuwpdMask  = 0x4
)

// GetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio45Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio45FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio45Type) SetMcuwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio45FieldMcuwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio45FieldMcuwpdMask)
	}
}

const (
	RegisterGpio45FieldMcuwpuShift = 3
	RegisterGpio45FieldMcuwpuMask  = 0x8
)

// GetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio45Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio45FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio45Type) SetMcuwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio45FieldMcuwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio45FieldMcuwpuMask)
	}
}

const (
	RegisterGpio45FieldMcuieShift = 4
	RegisterGpio45FieldMcuieMask  = 0x10
)

// GetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio45Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio45FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio45Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio45FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio45FieldMcuieMask)
	}
}

const (
	RegisterGpio45FieldFunwpdShift = 7
	RegisterGpio45FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio45Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio45FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio45Type) SetFunwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio45FieldFunwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio45FieldFunwpdMask)
	}
}

const (
	RegisterGpio45FieldFunwpuShift = 8
	RegisterGpio45FieldFunwpuMask  = 0x100
)

// GetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio45Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio45FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio45Type) SetFunwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio45FieldFunwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio45FieldFunwpuMask)
	}
}

const (
	RegisterGpio45FieldFunieShift = 9
	RegisterGpio45FieldFunieMask  = 0x200
)

// GetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio45Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio45FieldFunieMask) != 0
}

// SetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio45Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio45FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio45FieldFunieMask)
	}
}

const (
	RegisterGpio45FieldFundrvShift = 10
	RegisterGpio45FieldFundrvMask  = 0xc00
)

// GetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio45Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio45FieldFundrvMask) >> RegisterGpio45FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio45Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio45FieldFundrvMask)|(uint32(value)<<RegisterGpio45FieldFundrvShift))
}

const (
	RegisterGpio45FieldMcuselShift = 12
	RegisterGpio45FieldMcuselMask  = 0x7000
)

// GetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio45Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio45FieldMcuselMask) >> RegisterGpio45FieldMcuselShift)
}

// SetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio45Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio45FieldMcuselMask)|(uint32(value)<<RegisterGpio45FieldMcuselShift))
}

const (
	RegisterGpio45FieldFilterenShift = 15
	RegisterGpio45FieldFilterenMask  = 0x8000
)

// GetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio45Type) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio45FieldFilterenMask) != 0
}

// SetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio45Type) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio45FieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio45FieldFilterenMask)
	}
}

// RegisterGpio46Type Configuration register for pin GPIO46
type RegisterGpio46Type uint32

func (r *RegisterGpio46Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio46Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio46Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio46Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio46Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio46FieldMcuoeShift = 0
	RegisterGpio46FieldMcuoeMask  = 0x1
)

// GetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio46Type) GetMcuoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio46FieldMcuoeMask) != 0
}

// SetMcuoe Output enable of the pin in sleep mode. 1: Output enabled. 0: Output disabled.
func (r *RegisterGpio46Type) SetMcuoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio46FieldMcuoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio46FieldMcuoeMask)
	}
}

const (
	RegisterGpio46FieldSlpselShift = 1
	RegisterGpio46FieldSlpselMask  = 0x2
)

// GetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio46Type) GetSlpsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio46FieldSlpselMask) != 0
}

// SetSlpsel Sleep mode selection of this pin. Set to 1 to put the pin in sleep mode.
func (r *RegisterGpio46Type) SetSlpsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio46FieldSlpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio46FieldSlpselMask)
	}
}

const (
	RegisterGpio46FieldMcuwpdShift = 2
	RegisterGpio46FieldMcuwpdMask  = 0x4
)

// GetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio46Type) GetMcuwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio46FieldMcuwpdMask) != 0
}

// SetMcuwpd Pull-down enable of the pin during sleep mode. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio46Type) SetMcuwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio46FieldMcuwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio46FieldMcuwpdMask)
	}
}

const (
	RegisterGpio46FieldMcuwpuShift = 3
	RegisterGpio46FieldMcuwpuMask  = 0x8
)

// GetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio46Type) GetMcuwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio46FieldMcuwpuMask) != 0
}

// SetMcuwpu Pull-up enable of the pin during sleep mode. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio46Type) SetMcuwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio46FieldMcuwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio46FieldMcuwpuMask)
	}
}

const (
	RegisterGpio46FieldMcuieShift = 4
	RegisterGpio46FieldMcuieMask  = 0x10
)

// GetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio46Type) GetMcuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio46FieldMcuieMask) != 0
}

// SetMcuie Input enable of the pin during sleep mode. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio46Type) SetMcuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio46FieldMcuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio46FieldMcuieMask)
	}
}

const (
	RegisterGpio46FieldFunwpdShift = 7
	RegisterGpio46FieldFunwpdMask  = 0x80
)

// GetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio46Type) GetFunwpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio46FieldFunwpdMask) != 0
}

// SetFunwpd Pull-down enable of the pin. 1: Internal pull-down enabled. 0: internal pull-down disabled.
func (r *RegisterGpio46Type) SetFunwpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio46FieldFunwpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio46FieldFunwpdMask)
	}
}

const (
	RegisterGpio46FieldFunwpuShift = 8
	RegisterGpio46FieldFunwpuMask  = 0x100
)

// GetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio46Type) GetFunwpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio46FieldFunwpuMask) != 0
}

// SetFunwpu Pull-up enable of the pin. 1: Internal pull-up enabled. 0: Internal pull-up disabled.
func (r *RegisterGpio46Type) SetFunwpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio46FieldFunwpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio46FieldFunwpuMask)
	}
}

const (
	RegisterGpio46FieldFunieShift = 9
	RegisterGpio46FieldFunieMask  = 0x200
)

// GetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio46Type) GetFunie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio46FieldFunieMask) != 0
}

// SetFunie Input enable of the pin. 1: Input enabled. 0: Input disabled.
func (r *RegisterGpio46Type) SetFunie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio46FieldFunieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio46FieldFunieMask)
	}
}

const (
	RegisterGpio46FieldFundrvShift = 10
	RegisterGpio46FieldFundrvMask  = 0xc00
)

// GetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio46Type) GetFundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio46FieldFundrvMask) >> RegisterGpio46FieldFundrvShift)
}

// SetFundrv Select the drive strength of the pin. 0: ~5 mA. 1: ~10 mA. 2: ~20 mA. 3: ~40 mA.
func (r *RegisterGpio46Type) SetFundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio46FieldFundrvMask)|(uint32(value)<<RegisterGpio46FieldFundrvShift))
}

const (
	RegisterGpio46FieldMcuselShift = 12
	RegisterGpio46FieldMcuselMask  = 0x7000
)

// GetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio46Type) GetMcusel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpio46FieldMcuselMask) >> RegisterGpio46FieldMcuselShift)
}

// SetMcusel Select IO MUX function for this signal. 0: Select Function 1. 1: Select Function 2, etc.
func (r *RegisterGpio46Type) SetMcusel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio46FieldMcuselMask)|(uint32(value)<<RegisterGpio46FieldMcuselShift))
}

const (
	RegisterGpio46FieldFilterenShift = 15
	RegisterGpio46FieldFilterenMask  = 0x8000
)

// GetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio46Type) GetFilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio46FieldFilterenMask) != 0
}

// SetFilteren Enable filter for pin input signals. 1: Filter enabled. 2: Filter disabled.
func (r *RegisterGpio46Type) SetFilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio46FieldFilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio46FieldFilterenMask)
	}
}

// RegisterDateType Version control register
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
	RegisterDateFieldVersionShift = 0
	RegisterDateFieldVersionMask  = 0xfffffff
)

// GetVersion Version control register
func (r *RegisterDateType) GetVersion() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldVersionMask) >> RegisterDateFieldVersionShift)
}

// SetVersion Version control register
func (r *RegisterDateType) SetVersion(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldVersionMask)|(uint32(value)<<RegisterDateFieldVersionShift))
}
