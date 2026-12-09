//go:build xtensa && lx7 && atomics && (esp32s3 || esp32s3qemu)

package system

import (
	"unsafe"
	"volatile"
)

var (
	System = (*_system)(unsafe.Pointer(uintptr(0x600c0000)))
)

type _system struct {
	Core1control0                       RegisterCore1control0Type
	Core1control1                       RegisterCore1control1Type
	Cpupericlken                        RegisterCpupericlkenType
	Cpuperirsten                        RegisterCpuperirstenType
	Cpuperconf                          RegisterCpuperconfType
	Mempdmask                           RegisterMempdmaskType
	Peripclken0                         RegisterPeripclken0Type
	Peripclken1                         RegisterPeripclken1Type
	Periprsten0                         RegisterPeriprsten0Type
	Periprsten1                         RegisterPeriprsten1Type
	Btlpckdivint                        RegisterBtlpckdivintType
	Btlpckdivfrac                       RegisterBtlpckdivfracType
	Cpuintrfromcpu0                     RegisterCpuintrfromcpu0Type
	Cpuintrfromcpu1                     RegisterCpuintrfromcpu1Type
	Cpuintrfromcpu2                     RegisterCpuintrfromcpu2Type
	Cpuintrfromcpu3                     RegisterCpuintrfromcpu3Type
	Rsapdctrl                           RegisterRsapdctrlType
	Edmactrl                            RegisterEdmactrlType
	Cachecontrol                        RegisterCachecontrolType
	Externaldeviceencryptdecryptcontrol RegisterExternaldeviceencryptdecryptcontrolType
	Rtcfastmemconfig                    RegisterRtcfastmemconfigType
	Rtcfastmemcrc                       RegisterRtcfastmemcrcType
	Redundantecoctrl                    RegisterRedundantecoctrlType
	Clockgate                           RegisterClockgateType
	Sysclkconf                          RegisterSysclkconfType
	Mempvt                              RegisterMempvtType
	Combpvtlvtconf                      RegisterCombpvtlvtconfType
	Combpvtnvtconf                      RegisterCombpvtnvtconfType
	Combpvthvtconf                      RegisterCombpvthvtconfType
	Combpvterrlvtsite0                  RegisterCombpvterrlvtsite0Type
	Combpvterrnvtsite0                  RegisterCombpvterrnvtsite0Type
	Combpvterrhvtsite0                  RegisterCombpvterrhvtsite0Type
	Combpvterrlvtsite1                  RegisterCombpvterrlvtsite1Type
	Combpvterrnvtsite1                  RegisterCombpvterrnvtsite1Type
	Combpvterrhvtsite1                  RegisterCombpvterrhvtsite1Type
	Combpvterrlvtsite2                  RegisterCombpvterrlvtsite2Type
	Combpvterrnvtsite2                  RegisterCombpvterrnvtsite2Type
	Combpvterrhvtsite2                  RegisterCombpvterrhvtsite2Type
	Combpvterrlvtsite3                  RegisterCombpvterrlvtsite3Type
	Combpvterrnvtsite3                  RegisterCombpvterrnvtsite3Type
	Combpvterrhvtsite3                  RegisterCombpvterrhvtsite3Type
	_                                   [3928]byte
	Date                                RegisterDateType
}

// RegisterCore1control0Type Core0 control regiter 0
type RegisterCore1control0Type uint32

func (r *RegisterCore1control0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1control0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1control0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1control0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1control0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1control0FieldControlcore1runstallShift = 0
	RegisterCore1control0FieldControlcore1runstallMask  = 0x1
)

// GetControlcore1runstall Set 1 to stall core1
func (r *RegisterCore1control0Type) GetControlcore1runstall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1control0FieldControlcore1runstallMask) != 0
}

// SetControlcore1runstall Set 1 to stall core1
func (r *RegisterCore1control0Type) SetControlcore1runstall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1control0FieldControlcore1runstallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1control0FieldControlcore1runstallMask)
	}
}

const (
	RegisterCore1control0FieldControlcore1clkgateenShift = 1
	RegisterCore1control0FieldControlcore1clkgateenMask  = 0x2
)

// GetControlcore1clkgateen Set 1 to open core1 clock
func (r *RegisterCore1control0Type) GetControlcore1clkgateen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1control0FieldControlcore1clkgateenMask) != 0
}

// SetControlcore1clkgateen Set 1 to open core1 clock
func (r *RegisterCore1control0Type) SetControlcore1clkgateen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1control0FieldControlcore1clkgateenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1control0FieldControlcore1clkgateenMask)
	}
}

const (
	RegisterCore1control0FieldControlcore1resetingShift = 2
	RegisterCore1control0FieldControlcore1resetingMask  = 0x4
)

// GetControlcore1reseting Set 1 to let core1 reset
func (r *RegisterCore1control0Type) GetControlcore1reseting() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1control0FieldControlcore1resetingMask) != 0
}

// SetControlcore1reseting Set 1 to let core1 reset
func (r *RegisterCore1control0Type) SetControlcore1reseting(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1control0FieldControlcore1resetingMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1control0FieldControlcore1resetingMask)
	}
}

// RegisterCore1control1Type Core0 control regiter 1
type RegisterCore1control1Type uint32

func (r *RegisterCore1control1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1control1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1control1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1control1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1control1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1control1FieldControlcore1messageShift = 0
	RegisterCore1control1FieldControlcore1messageMask  = 0xffffffff
)

// GetControlcore1message it's only a R/W register, no function, software can write any value
func (r *RegisterCore1control1Type) GetControlcore1message() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1control1FieldControlcore1messageMask) >> RegisterCore1control1FieldControlcore1messageShift)
}

// SetControlcore1message it's only a R/W register, no function, software can write any value
func (r *RegisterCore1control1Type) SetControlcore1message(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1control1FieldControlcore1messageMask)|(uint32(value)<<RegisterCore1control1FieldControlcore1messageShift))
}

// RegisterCpupericlkenType cpu_peripheral clock configuration register
type RegisterCpupericlkenType uint32

func (r *RegisterCpupericlkenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpupericlkenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpupericlkenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpupericlkenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpupericlkenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpupericlkenFieldClkenassistdebugShift = 6
	RegisterCpupericlkenFieldClkenassistdebugMask  = 0x40
)

// GetClkenassistdebug Set 1 to open assist_debug module clock
func (r *RegisterCpupericlkenType) GetClkenassistdebug() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpupericlkenFieldClkenassistdebugMask) != 0
}

// SetClkenassistdebug Set 1 to open assist_debug module clock
func (r *RegisterCpupericlkenType) SetClkenassistdebug(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpupericlkenFieldClkenassistdebugMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpupericlkenFieldClkenassistdebugMask)
	}
}

const (
	RegisterCpupericlkenFieldClkendedicatedgpioShift = 7
	RegisterCpupericlkenFieldClkendedicatedgpioMask  = 0x80
)

// GetClkendedicatedgpio Set 1 to open dedicated_gpio module clk
func (r *RegisterCpupericlkenType) GetClkendedicatedgpio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpupericlkenFieldClkendedicatedgpioMask) != 0
}

// SetClkendedicatedgpio Set 1 to open dedicated_gpio module clk
func (r *RegisterCpupericlkenType) SetClkendedicatedgpio(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpupericlkenFieldClkendedicatedgpioMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpupericlkenFieldClkendedicatedgpioMask)
	}
}

// RegisterCpuperirstenType cpu_peripheral reset configuration regsiter
type RegisterCpuperirstenType uint32

func (r *RegisterCpuperirstenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuperirstenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuperirstenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuperirstenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuperirstenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuperirstenFieldRstenassistdebugShift = 6
	RegisterCpuperirstenFieldRstenassistdebugMask  = 0x40
)

// GetRstenassistdebug Set 1 to let assist_debug module reset
func (r *RegisterCpuperirstenType) GetRstenassistdebug() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpuperirstenFieldRstenassistdebugMask) != 0
}

// SetRstenassistdebug Set 1 to let assist_debug module reset
func (r *RegisterCpuperirstenType) SetRstenassistdebug(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpuperirstenFieldRstenassistdebugMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpuperirstenFieldRstenassistdebugMask)
	}
}

const (
	RegisterCpuperirstenFieldRstendedicatedgpioShift = 7
	RegisterCpuperirstenFieldRstendedicatedgpioMask  = 0x80
)

// GetRstendedicatedgpio Set 1 to let dedicated_gpio module reset
func (r *RegisterCpuperirstenType) GetRstendedicatedgpio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpuperirstenFieldRstendedicatedgpioMask) != 0
}

// SetRstendedicatedgpio Set 1 to let dedicated_gpio module reset
func (r *RegisterCpuperirstenType) SetRstendedicatedgpio(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpuperirstenFieldRstendedicatedgpioMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpuperirstenFieldRstendedicatedgpioMask)
	}
}

// RegisterCpuperconfType cpu peripheral clock configuration register
type RegisterCpuperconfType uint32

func (r *RegisterCpuperconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuperconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuperconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuperconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuperconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuperconfFieldCpuperiodselShift = 0
	RegisterCpuperconfFieldCpuperiodselMask  = 0x3
)

// GetCpuperiodsel This field used to sel cpu clock frequent.
func (r *RegisterCpuperconfType) GetCpuperiodsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuperconfFieldCpuperiodselMask) >> RegisterCpuperconfFieldCpuperiodselShift)
}

// SetCpuperiodsel This field used to sel cpu clock frequent.
func (r *RegisterCpuperconfType) SetCpuperiodsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuperconfFieldCpuperiodselMask)|(uint32(value)<<RegisterCpuperconfFieldCpuperiodselShift))
}

const (
	RegisterCpuperconfFieldPllfreqselShift = 2
	RegisterCpuperconfFieldPllfreqselMask  = 0x4
)

// GetPllfreqsel This field used to sel pll frequent.
func (r *RegisterCpuperconfType) GetPllfreqsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpuperconfFieldPllfreqselMask) != 0
}

// SetPllfreqsel This field used to sel pll frequent.
func (r *RegisterCpuperconfType) SetPllfreqsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpuperconfFieldPllfreqselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpuperconfFieldPllfreqselMask)
	}
}

const (
	RegisterCpuperconfFieldCpuwaitmodeforceonShift = 3
	RegisterCpuperconfFieldCpuwaitmodeforceonMask  = 0x8
)

// GetCpuwaitmodeforceon Set 1 to force cpu_waiti_clk enable.
func (r *RegisterCpuperconfType) GetCpuwaitmodeforceon() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpuperconfFieldCpuwaitmodeforceonMask) != 0
}

// SetCpuwaitmodeforceon Set 1 to force cpu_waiti_clk enable.
func (r *RegisterCpuperconfType) SetCpuwaitmodeforceon(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpuperconfFieldCpuwaitmodeforceonMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpuperconfFieldCpuwaitmodeforceonMask)
	}
}

const (
	RegisterCpuperconfFieldCpuwaitidelaynumShift = 4
	RegisterCpuperconfFieldCpuwaitidelaynumMask  = 0xf0
)

// GetCpuwaitidelaynum This field used to set delay cycle when cpu enter waiti mode, after delay waiti_clk will close
func (r *RegisterCpuperconfType) GetCpuwaitidelaynum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuperconfFieldCpuwaitidelaynumMask) >> RegisterCpuperconfFieldCpuwaitidelaynumShift)
}

// SetCpuwaitidelaynum This field used to set delay cycle when cpu enter waiti mode, after delay waiti_clk will close
func (r *RegisterCpuperconfType) SetCpuwaitidelaynum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuperconfFieldCpuwaitidelaynumMask)|(uint32(value)<<RegisterCpuperconfFieldCpuwaitidelaynumShift))
}

// RegisterMempdmaskType memory power down mask configuration register
type RegisterMempdmaskType uint32

func (r *RegisterMempdmaskType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMempdmaskType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMempdmaskType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMempdmaskType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMempdmaskType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMempdmaskFieldLslpmempdmaskShift = 0
	RegisterMempdmaskFieldLslpmempdmaskMask  = 0x1
)

// GetLslpmempdmask Set 1 to mask memory power down.
func (r *RegisterMempdmaskType) GetLslpmempdmask() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMempdmaskFieldLslpmempdmaskMask) != 0
}

// SetLslpmempdmask Set 1 to mask memory power down.
func (r *RegisterMempdmaskType) SetLslpmempdmask(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMempdmaskFieldLslpmempdmaskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMempdmaskFieldLslpmempdmaskMask)
	}
}

// RegisterPeripclken0Type peripheral clock configuration regsiter 0
type RegisterPeripclken0Type uint32

func (r *RegisterPeripclken0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPeripclken0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPeripclken0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPeripclken0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPeripclken0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPeripclken0FieldTimersclkenShift = 0
	RegisterPeripclken0FieldTimersclkenMask  = 0x1
)

// GetTimersclken Set 1 to enable TIMERS clock
func (r *RegisterPeripclken0Type) GetTimersclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldTimersclkenMask) != 0
}

// SetTimersclken Set 1 to enable TIMERS clock
func (r *RegisterPeripclken0Type) SetTimersclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldTimersclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldTimersclkenMask)
	}
}

const (
	RegisterPeripclken0FieldSpi01clkenShift = 1
	RegisterPeripclken0FieldSpi01clkenMask  = 0x2
)

// GetSpi01clken Set 1 to enable SPI01 clock
func (r *RegisterPeripclken0Type) GetSpi01clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldSpi01clkenMask) != 0
}

// SetSpi01clken Set 1 to enable SPI01 clock
func (r *RegisterPeripclken0Type) SetSpi01clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldSpi01clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldSpi01clkenMask)
	}
}

const (
	RegisterPeripclken0FieldUartclkenShift = 2
	RegisterPeripclken0FieldUartclkenMask  = 0x4
)

// GetUartclken Set 1 to enable UART clock
func (r *RegisterPeripclken0Type) GetUartclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldUartclkenMask) != 0
}

// SetUartclken Set 1 to enable UART clock
func (r *RegisterPeripclken0Type) SetUartclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldUartclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldUartclkenMask)
	}
}

const (
	RegisterPeripclken0FieldWdgclkenShift = 3
	RegisterPeripclken0FieldWdgclkenMask  = 0x8
)

// GetWdgclken Set 1 to enable WDG clock
func (r *RegisterPeripclken0Type) GetWdgclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldWdgclkenMask) != 0
}

// SetWdgclken Set 1 to enable WDG clock
func (r *RegisterPeripclken0Type) SetWdgclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldWdgclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldWdgclkenMask)
	}
}

const (
	RegisterPeripclken0FieldI2s0clkenShift = 4
	RegisterPeripclken0FieldI2s0clkenMask  = 0x10
)

// GetI2s0clken Set 1 to enable I2S0 clock
func (r *RegisterPeripclken0Type) GetI2s0clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldI2s0clkenMask) != 0
}

// SetI2s0clken Set 1 to enable I2S0 clock
func (r *RegisterPeripclken0Type) SetI2s0clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldI2s0clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldI2s0clkenMask)
	}
}

const (
	RegisterPeripclken0FieldUart1clkenShift = 5
	RegisterPeripclken0FieldUart1clkenMask  = 0x20
)

// GetUart1clken Set 1 to enable UART1 clock
func (r *RegisterPeripclken0Type) GetUart1clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldUart1clkenMask) != 0
}

// SetUart1clken Set 1 to enable UART1 clock
func (r *RegisterPeripclken0Type) SetUart1clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldUart1clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldUart1clkenMask)
	}
}

const (
	RegisterPeripclken0FieldSpi2clkenShift = 6
	RegisterPeripclken0FieldSpi2clkenMask  = 0x40
)

// GetSpi2clken Set 1 to enable SPI2 clock
func (r *RegisterPeripclken0Type) GetSpi2clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldSpi2clkenMask) != 0
}

// SetSpi2clken Set 1 to enable SPI2 clock
func (r *RegisterPeripclken0Type) SetSpi2clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldSpi2clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldSpi2clkenMask)
	}
}

const (
	RegisterPeripclken0FieldI2cext0clkenShift = 7
	RegisterPeripclken0FieldI2cext0clkenMask  = 0x80
)

// GetI2cext0clken Set 1 to enable I2C_EXT0 clock
func (r *RegisterPeripclken0Type) GetI2cext0clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldI2cext0clkenMask) != 0
}

// SetI2cext0clken Set 1 to enable I2C_EXT0 clock
func (r *RegisterPeripclken0Type) SetI2cext0clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldI2cext0clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldI2cext0clkenMask)
	}
}

const (
	RegisterPeripclken0FieldUhci0clkenShift = 8
	RegisterPeripclken0FieldUhci0clkenMask  = 0x100
)

// GetUhci0clken Set 1 to enable UHCI0 clock
func (r *RegisterPeripclken0Type) GetUhci0clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldUhci0clkenMask) != 0
}

// SetUhci0clken Set 1 to enable UHCI0 clock
func (r *RegisterPeripclken0Type) SetUhci0clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldUhci0clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldUhci0clkenMask)
	}
}

const (
	RegisterPeripclken0FieldRmtclkenShift = 9
	RegisterPeripclken0FieldRmtclkenMask  = 0x200
)

// GetRmtclken Set 1 to enable RMT clock
func (r *RegisterPeripclken0Type) GetRmtclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldRmtclkenMask) != 0
}

// SetRmtclken Set 1 to enable RMT clock
func (r *RegisterPeripclken0Type) SetRmtclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldRmtclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldRmtclkenMask)
	}
}

const (
	RegisterPeripclken0FieldPcntclkenShift = 10
	RegisterPeripclken0FieldPcntclkenMask  = 0x400
)

// GetPcntclken Set 1 to enable PCNT clock
func (r *RegisterPeripclken0Type) GetPcntclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldPcntclkenMask) != 0
}

// SetPcntclken Set 1 to enable PCNT clock
func (r *RegisterPeripclken0Type) SetPcntclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldPcntclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldPcntclkenMask)
	}
}

const (
	RegisterPeripclken0FieldLedcclkenShift = 11
	RegisterPeripclken0FieldLedcclkenMask  = 0x800
)

// GetLedcclken Set 1 to enable LEDC clock
func (r *RegisterPeripclken0Type) GetLedcclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldLedcclkenMask) != 0
}

// SetLedcclken Set 1 to enable LEDC clock
func (r *RegisterPeripclken0Type) SetLedcclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldLedcclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldLedcclkenMask)
	}
}

const (
	RegisterPeripclken0FieldUhci1clkenShift = 12
	RegisterPeripclken0FieldUhci1clkenMask  = 0x1000
)

// GetUhci1clken Set 1 to enable UHCI1 clock
func (r *RegisterPeripclken0Type) GetUhci1clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldUhci1clkenMask) != 0
}

// SetUhci1clken Set 1 to enable UHCI1 clock
func (r *RegisterPeripclken0Type) SetUhci1clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldUhci1clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldUhci1clkenMask)
	}
}

const (
	RegisterPeripclken0FieldTimergroupclkenShift = 13
	RegisterPeripclken0FieldTimergroupclkenMask  = 0x2000
)

// GetTimergroupclken Set 1 to enable TIMERGROUP clock
func (r *RegisterPeripclken0Type) GetTimergroupclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldTimergroupclkenMask) != 0
}

// SetTimergroupclken Set 1 to enable TIMERGROUP clock
func (r *RegisterPeripclken0Type) SetTimergroupclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldTimergroupclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldTimergroupclkenMask)
	}
}

const (
	RegisterPeripclken0FieldEfuseclkenShift = 14
	RegisterPeripclken0FieldEfuseclkenMask  = 0x4000
)

// GetEfuseclken Set 1 to enable EFUSE clock
func (r *RegisterPeripclken0Type) GetEfuseclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldEfuseclkenMask) != 0
}

// SetEfuseclken Set 1 to enable EFUSE clock
func (r *RegisterPeripclken0Type) SetEfuseclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldEfuseclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldEfuseclkenMask)
	}
}

const (
	RegisterPeripclken0FieldTimergroup1clkenShift = 15
	RegisterPeripclken0FieldTimergroup1clkenMask  = 0x8000
)

// GetTimergroup1clken Set 1 to enable TIMERGROUP1 clock
func (r *RegisterPeripclken0Type) GetTimergroup1clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldTimergroup1clkenMask) != 0
}

// SetTimergroup1clken Set 1 to enable TIMERGROUP1 clock
func (r *RegisterPeripclken0Type) SetTimergroup1clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldTimergroup1clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldTimergroup1clkenMask)
	}
}

const (
	RegisterPeripclken0FieldSpi3clkenShift = 16
	RegisterPeripclken0FieldSpi3clkenMask  = 0x10000
)

// GetSpi3clken Set 1 to enable SPI3 clock
func (r *RegisterPeripclken0Type) GetSpi3clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldSpi3clkenMask) != 0
}

// SetSpi3clken Set 1 to enable SPI3 clock
func (r *RegisterPeripclken0Type) SetSpi3clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldSpi3clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldSpi3clkenMask)
	}
}

const (
	RegisterPeripclken0FieldPwm0clkenShift = 17
	RegisterPeripclken0FieldPwm0clkenMask  = 0x20000
)

// GetPwm0clken Set 1 to enable PWM0 clock
func (r *RegisterPeripclken0Type) GetPwm0clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldPwm0clkenMask) != 0
}

// SetPwm0clken Set 1 to enable PWM0 clock
func (r *RegisterPeripclken0Type) SetPwm0clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldPwm0clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldPwm0clkenMask)
	}
}

const (
	RegisterPeripclken0FieldI2cext1clkenShift = 18
	RegisterPeripclken0FieldI2cext1clkenMask  = 0x40000
)

// GetI2cext1clken Set 1 to enable I2C_EXT1 clock
func (r *RegisterPeripclken0Type) GetI2cext1clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldI2cext1clkenMask) != 0
}

// SetI2cext1clken Set 1 to enable I2C_EXT1 clock
func (r *RegisterPeripclken0Type) SetI2cext1clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldI2cext1clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldI2cext1clkenMask)
	}
}

const (
	RegisterPeripclken0FieldTwaiclkenShift = 19
	RegisterPeripclken0FieldTwaiclkenMask  = 0x80000
)

// GetTwaiclken Set 1 to enable CAN clock
func (r *RegisterPeripclken0Type) GetTwaiclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldTwaiclkenMask) != 0
}

// SetTwaiclken Set 1 to enable CAN clock
func (r *RegisterPeripclken0Type) SetTwaiclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldTwaiclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldTwaiclkenMask)
	}
}

const (
	RegisterPeripclken0FieldPwm1clkenShift = 20
	RegisterPeripclken0FieldPwm1clkenMask  = 0x100000
)

// GetPwm1clken Set 1 to enable PWM1 clock
func (r *RegisterPeripclken0Type) GetPwm1clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldPwm1clkenMask) != 0
}

// SetPwm1clken Set 1 to enable PWM1 clock
func (r *RegisterPeripclken0Type) SetPwm1clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldPwm1clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldPwm1clkenMask)
	}
}

const (
	RegisterPeripclken0FieldI2s1clkenShift = 21
	RegisterPeripclken0FieldI2s1clkenMask  = 0x200000
)

// GetI2s1clken Set 1 to enable I2S1 clock
func (r *RegisterPeripclken0Type) GetI2s1clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldI2s1clkenMask) != 0
}

// SetI2s1clken Set 1 to enable I2S1 clock
func (r *RegisterPeripclken0Type) SetI2s1clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldI2s1clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldI2s1clkenMask)
	}
}

const (
	RegisterPeripclken0FieldSpi2dmaclkenShift = 22
	RegisterPeripclken0FieldSpi2dmaclkenMask  = 0x400000
)

// GetSpi2dmaclken Set 1 to enable SPI2_DMA clock
func (r *RegisterPeripclken0Type) GetSpi2dmaclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldSpi2dmaclkenMask) != 0
}

// SetSpi2dmaclken Set 1 to enable SPI2_DMA clock
func (r *RegisterPeripclken0Type) SetSpi2dmaclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldSpi2dmaclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldSpi2dmaclkenMask)
	}
}

const (
	RegisterPeripclken0FieldUsbclkenShift = 23
	RegisterPeripclken0FieldUsbclkenMask  = 0x800000
)

// GetUsbclken Set 1 to enable USB clock
func (r *RegisterPeripclken0Type) GetUsbclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldUsbclkenMask) != 0
}

// SetUsbclken Set 1 to enable USB clock
func (r *RegisterPeripclken0Type) SetUsbclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldUsbclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldUsbclkenMask)
	}
}

const (
	RegisterPeripclken0FieldUartmemclkenShift = 24
	RegisterPeripclken0FieldUartmemclkenMask  = 0x1000000
)

// GetUartmemclken Set 1 to enable UART_MEM clock
func (r *RegisterPeripclken0Type) GetUartmemclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldUartmemclkenMask) != 0
}

// SetUartmemclken Set 1 to enable UART_MEM clock
func (r *RegisterPeripclken0Type) SetUartmemclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldUartmemclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldUartmemclkenMask)
	}
}

const (
	RegisterPeripclken0FieldPwm2clkenShift = 25
	RegisterPeripclken0FieldPwm2clkenMask  = 0x2000000
)

// GetPwm2clken Set 1 to enable PWM2 clock
func (r *RegisterPeripclken0Type) GetPwm2clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldPwm2clkenMask) != 0
}

// SetPwm2clken Set 1 to enable PWM2 clock
func (r *RegisterPeripclken0Type) SetPwm2clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldPwm2clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldPwm2clkenMask)
	}
}

const (
	RegisterPeripclken0FieldPwm3clkenShift = 26
	RegisterPeripclken0FieldPwm3clkenMask  = 0x4000000
)

// GetPwm3clken Set 1 to enable PWM3 clock
func (r *RegisterPeripclken0Type) GetPwm3clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldPwm3clkenMask) != 0
}

// SetPwm3clken Set 1 to enable PWM3 clock
func (r *RegisterPeripclken0Type) SetPwm3clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldPwm3clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldPwm3clkenMask)
	}
}

const (
	RegisterPeripclken0FieldSpi3dmaclkenShift = 27
	RegisterPeripclken0FieldSpi3dmaclkenMask  = 0x8000000
)

// GetSpi3dmaclken Set 1 to enable SPI4 clock
func (r *RegisterPeripclken0Type) GetSpi3dmaclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldSpi3dmaclkenMask) != 0
}

// SetSpi3dmaclken Set 1 to enable SPI4 clock
func (r *RegisterPeripclken0Type) SetSpi3dmaclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldSpi3dmaclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldSpi3dmaclkenMask)
	}
}

const (
	RegisterPeripclken0FieldApbsaradcclkenShift = 28
	RegisterPeripclken0FieldApbsaradcclkenMask  = 0x10000000
)

// GetApbsaradcclken Set 1 to enable APB_SARADC clock
func (r *RegisterPeripclken0Type) GetApbsaradcclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldApbsaradcclkenMask) != 0
}

// SetApbsaradcclken Set 1 to enable APB_SARADC clock
func (r *RegisterPeripclken0Type) SetApbsaradcclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldApbsaradcclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldApbsaradcclkenMask)
	}
}

const (
	RegisterPeripclken0FieldSystimerclkenShift = 29
	RegisterPeripclken0FieldSystimerclkenMask  = 0x20000000
)

// GetSystimerclken Set 1 to enable SYSTEMTIMER clock
func (r *RegisterPeripclken0Type) GetSystimerclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldSystimerclkenMask) != 0
}

// SetSystimerclken Set 1 to enable SYSTEMTIMER clock
func (r *RegisterPeripclken0Type) SetSystimerclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldSystimerclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldSystimerclkenMask)
	}
}

const (
	RegisterPeripclken0FieldAdc2arbclkenShift = 30
	RegisterPeripclken0FieldAdc2arbclkenMask  = 0x40000000
)

// GetAdc2arbclken Set 1 to enable ADC2_ARB clock
func (r *RegisterPeripclken0Type) GetAdc2arbclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldAdc2arbclkenMask) != 0
}

// SetAdc2arbclken Set 1 to enable ADC2_ARB clock
func (r *RegisterPeripclken0Type) SetAdc2arbclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldAdc2arbclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldAdc2arbclkenMask)
	}
}

const (
	RegisterPeripclken0FieldSpi4clkenShift = 31
	RegisterPeripclken0FieldSpi4clkenMask  = 0x80000000
)

// GetSpi4clken Set 1 to enable SPI4 clock
func (r *RegisterPeripclken0Type) GetSpi4clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldSpi4clkenMask) != 0
}

// SetSpi4clken Set 1 to enable SPI4 clock
func (r *RegisterPeripclken0Type) SetSpi4clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldSpi4clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldSpi4clkenMask)
	}
}

// RegisterPeripclken1Type peripheral clock configuration regsiter 1
type RegisterPeripclken1Type uint32

func (r *RegisterPeripclken1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPeripclken1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPeripclken1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPeripclken1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPeripclken1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPeripclken1FieldPeribackupclkenShift = 0
	RegisterPeripclken1FieldPeribackupclkenMask  = 0x1
)

// GetPeribackupclken Set 1 to enable BACKUP clock
func (r *RegisterPeripclken1Type) GetPeribackupclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken1FieldPeribackupclkenMask) != 0
}

// SetPeribackupclken Set 1 to enable BACKUP clock
func (r *RegisterPeripclken1Type) SetPeribackupclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken1FieldPeribackupclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken1FieldPeribackupclkenMask)
	}
}

const (
	RegisterPeripclken1FieldCryptoaesclkenShift = 1
	RegisterPeripclken1FieldCryptoaesclkenMask  = 0x2
)

// GetCryptoaesclken Set 1 to enable AES clock
func (r *RegisterPeripclken1Type) GetCryptoaesclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken1FieldCryptoaesclkenMask) != 0
}

// SetCryptoaesclken Set 1 to enable AES clock
func (r *RegisterPeripclken1Type) SetCryptoaesclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken1FieldCryptoaesclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken1FieldCryptoaesclkenMask)
	}
}

const (
	RegisterPeripclken1FieldCryptoshaclkenShift = 2
	RegisterPeripclken1FieldCryptoshaclkenMask  = 0x4
)

// GetCryptoshaclken Set 1 to enable SHA clock
func (r *RegisterPeripclken1Type) GetCryptoshaclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken1FieldCryptoshaclkenMask) != 0
}

// SetCryptoshaclken Set 1 to enable SHA clock
func (r *RegisterPeripclken1Type) SetCryptoshaclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken1FieldCryptoshaclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken1FieldCryptoshaclkenMask)
	}
}

const (
	RegisterPeripclken1FieldCryptorsaclkenShift = 3
	RegisterPeripclken1FieldCryptorsaclkenMask  = 0x8
)

// GetCryptorsaclken Set 1 to enable RSA clock
func (r *RegisterPeripclken1Type) GetCryptorsaclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken1FieldCryptorsaclkenMask) != 0
}

// SetCryptorsaclken Set 1 to enable RSA clock
func (r *RegisterPeripclken1Type) SetCryptorsaclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken1FieldCryptorsaclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken1FieldCryptorsaclkenMask)
	}
}

const (
	RegisterPeripclken1FieldCryptodsclkenShift = 4
	RegisterPeripclken1FieldCryptodsclkenMask  = 0x10
)

// GetCryptodsclken Set 1 to enable DS clock
func (r *RegisterPeripclken1Type) GetCryptodsclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken1FieldCryptodsclkenMask) != 0
}

// SetCryptodsclken Set 1 to enable DS clock
func (r *RegisterPeripclken1Type) SetCryptodsclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken1FieldCryptodsclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken1FieldCryptodsclkenMask)
	}
}

const (
	RegisterPeripclken1FieldCryptohmacclkenShift = 5
	RegisterPeripclken1FieldCryptohmacclkenMask  = 0x20
)

// GetCryptohmacclken Set 1 to enable HMAC clock
func (r *RegisterPeripclken1Type) GetCryptohmacclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken1FieldCryptohmacclkenMask) != 0
}

// SetCryptohmacclken Set 1 to enable HMAC clock
func (r *RegisterPeripclken1Type) SetCryptohmacclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken1FieldCryptohmacclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken1FieldCryptohmacclkenMask)
	}
}

const (
	RegisterPeripclken1FieldDmaclkenShift = 6
	RegisterPeripclken1FieldDmaclkenMask  = 0x40
)

// GetDmaclken Set 1 to enable DMA clock
func (r *RegisterPeripclken1Type) GetDmaclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken1FieldDmaclkenMask) != 0
}

// SetDmaclken Set 1 to enable DMA clock
func (r *RegisterPeripclken1Type) SetDmaclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken1FieldDmaclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken1FieldDmaclkenMask)
	}
}

const (
	RegisterPeripclken1FieldSdiohostclkenShift = 7
	RegisterPeripclken1FieldSdiohostclkenMask  = 0x80
)

// GetSdiohostclken Set 1 to enable SDIO_HOST clock
func (r *RegisterPeripclken1Type) GetSdiohostclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken1FieldSdiohostclkenMask) != 0
}

// SetSdiohostclken Set 1 to enable SDIO_HOST clock
func (r *RegisterPeripclken1Type) SetSdiohostclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken1FieldSdiohostclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken1FieldSdiohostclkenMask)
	}
}

const (
	RegisterPeripclken1FieldLcdcamclkenShift = 8
	RegisterPeripclken1FieldLcdcamclkenMask  = 0x100
)

// GetLcdcamclken Set 1 to enable LCD_CAM clock
func (r *RegisterPeripclken1Type) GetLcdcamclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken1FieldLcdcamclkenMask) != 0
}

// SetLcdcamclken Set 1 to enable LCD_CAM clock
func (r *RegisterPeripclken1Type) SetLcdcamclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken1FieldLcdcamclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken1FieldLcdcamclkenMask)
	}
}

const (
	RegisterPeripclken1FieldUart2clkenShift = 9
	RegisterPeripclken1FieldUart2clkenMask  = 0x200
)

// GetUart2clken Set 1 to enable UART2 clock
func (r *RegisterPeripclken1Type) GetUart2clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken1FieldUart2clkenMask) != 0
}

// SetUart2clken Set 1 to enable UART2 clock
func (r *RegisterPeripclken1Type) SetUart2clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken1FieldUart2clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken1FieldUart2clkenMask)
	}
}

const (
	RegisterPeripclken1FieldUsbdeviceclkenShift = 10
	RegisterPeripclken1FieldUsbdeviceclkenMask  = 0x400
)

// GetUsbdeviceclken Set 1 to enable USB_DEVICE clock
func (r *RegisterPeripclken1Type) GetUsbdeviceclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken1FieldUsbdeviceclkenMask) != 0
}

// SetUsbdeviceclken Set 1 to enable USB_DEVICE clock
func (r *RegisterPeripclken1Type) SetUsbdeviceclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken1FieldUsbdeviceclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken1FieldUsbdeviceclkenMask)
	}
}

// RegisterPeriprsten0Type peripheral reset configuration register0
type RegisterPeriprsten0Type uint32

func (r *RegisterPeriprsten0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPeriprsten0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPeriprsten0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPeriprsten0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPeriprsten0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPeriprsten0FieldTimersrstShift = 0
	RegisterPeriprsten0FieldTimersrstMask  = 0x1
)

// GetTimersrst Set 1 to let TIMERS reset
func (r *RegisterPeriprsten0Type) GetTimersrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldTimersrstMask) != 0
}

// SetTimersrst Set 1 to let TIMERS reset
func (r *RegisterPeriprsten0Type) SetTimersrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldTimersrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldTimersrstMask)
	}
}

const (
	RegisterPeriprsten0FieldSpi01rstShift = 1
	RegisterPeriprsten0FieldSpi01rstMask  = 0x2
)

// GetSpi01rst Set 1 to let SPI01 reset
func (r *RegisterPeriprsten0Type) GetSpi01rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldSpi01rstMask) != 0
}

// SetSpi01rst Set 1 to let SPI01 reset
func (r *RegisterPeriprsten0Type) SetSpi01rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldSpi01rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldSpi01rstMask)
	}
}

const (
	RegisterPeriprsten0FieldUartrstShift = 2
	RegisterPeriprsten0FieldUartrstMask  = 0x4
)

// GetUartrst Set 1 to let UART reset
func (r *RegisterPeriprsten0Type) GetUartrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldUartrstMask) != 0
}

// SetUartrst Set 1 to let UART reset
func (r *RegisterPeriprsten0Type) SetUartrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldUartrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldUartrstMask)
	}
}

const (
	RegisterPeriprsten0FieldWdgrstShift = 3
	RegisterPeriprsten0FieldWdgrstMask  = 0x8
)

// GetWdgrst Set 1 to let WDG reset
func (r *RegisterPeriprsten0Type) GetWdgrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldWdgrstMask) != 0
}

// SetWdgrst Set 1 to let WDG reset
func (r *RegisterPeriprsten0Type) SetWdgrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldWdgrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldWdgrstMask)
	}
}

const (
	RegisterPeriprsten0FieldI2s0rstShift = 4
	RegisterPeriprsten0FieldI2s0rstMask  = 0x10
)

// GetI2s0rst Set 1 to let I2S0 reset
func (r *RegisterPeriprsten0Type) GetI2s0rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldI2s0rstMask) != 0
}

// SetI2s0rst Set 1 to let I2S0 reset
func (r *RegisterPeriprsten0Type) SetI2s0rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldI2s0rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldI2s0rstMask)
	}
}

const (
	RegisterPeriprsten0FieldUart1rstShift = 5
	RegisterPeriprsten0FieldUart1rstMask  = 0x20
)

// GetUart1rst Set 1 to let UART1 reset
func (r *RegisterPeriprsten0Type) GetUart1rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldUart1rstMask) != 0
}

// SetUart1rst Set 1 to let UART1 reset
func (r *RegisterPeriprsten0Type) SetUart1rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldUart1rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldUart1rstMask)
	}
}

const (
	RegisterPeriprsten0FieldSpi2rstShift = 6
	RegisterPeriprsten0FieldSpi2rstMask  = 0x40
)

// GetSpi2rst Set 1 to let SPI2 reset
func (r *RegisterPeriprsten0Type) GetSpi2rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldSpi2rstMask) != 0
}

// SetSpi2rst Set 1 to let SPI2 reset
func (r *RegisterPeriprsten0Type) SetSpi2rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldSpi2rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldSpi2rstMask)
	}
}

const (
	RegisterPeriprsten0FieldI2cext0rstShift = 7
	RegisterPeriprsten0FieldI2cext0rstMask  = 0x80
)

// GetI2cext0rst Set 1 to let I2C_EXT0 reset
func (r *RegisterPeriprsten0Type) GetI2cext0rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldI2cext0rstMask) != 0
}

// SetI2cext0rst Set 1 to let I2C_EXT0 reset
func (r *RegisterPeriprsten0Type) SetI2cext0rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldI2cext0rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldI2cext0rstMask)
	}
}

const (
	RegisterPeriprsten0FieldUhci0rstShift = 8
	RegisterPeriprsten0FieldUhci0rstMask  = 0x100
)

// GetUhci0rst Set 1 to let UHCI0 reset
func (r *RegisterPeriprsten0Type) GetUhci0rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldUhci0rstMask) != 0
}

// SetUhci0rst Set 1 to let UHCI0 reset
func (r *RegisterPeriprsten0Type) SetUhci0rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldUhci0rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldUhci0rstMask)
	}
}

const (
	RegisterPeriprsten0FieldRmtrstShift = 9
	RegisterPeriprsten0FieldRmtrstMask  = 0x200
)

// GetRmtrst Set 1 to let RMT reset
func (r *RegisterPeriprsten0Type) GetRmtrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldRmtrstMask) != 0
}

// SetRmtrst Set 1 to let RMT reset
func (r *RegisterPeriprsten0Type) SetRmtrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldRmtrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldRmtrstMask)
	}
}

const (
	RegisterPeriprsten0FieldPcntrstShift = 10
	RegisterPeriprsten0FieldPcntrstMask  = 0x400
)

// GetPcntrst Set 1 to let PCNT reset
func (r *RegisterPeriprsten0Type) GetPcntrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldPcntrstMask) != 0
}

// SetPcntrst Set 1 to let PCNT reset
func (r *RegisterPeriprsten0Type) SetPcntrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldPcntrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldPcntrstMask)
	}
}

const (
	RegisterPeriprsten0FieldLedcrstShift = 11
	RegisterPeriprsten0FieldLedcrstMask  = 0x800
)

// GetLedcrst Set 1 to let LEDC reset
func (r *RegisterPeriprsten0Type) GetLedcrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldLedcrstMask) != 0
}

// SetLedcrst Set 1 to let LEDC reset
func (r *RegisterPeriprsten0Type) SetLedcrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldLedcrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldLedcrstMask)
	}
}

const (
	RegisterPeriprsten0FieldUhci1rstShift = 12
	RegisterPeriprsten0FieldUhci1rstMask  = 0x1000
)

// GetUhci1rst Set 1 to let UHCI1 reset
func (r *RegisterPeriprsten0Type) GetUhci1rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldUhci1rstMask) != 0
}

// SetUhci1rst Set 1 to let UHCI1 reset
func (r *RegisterPeriprsten0Type) SetUhci1rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldUhci1rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldUhci1rstMask)
	}
}

const (
	RegisterPeriprsten0FieldTimergrouprstShift = 13
	RegisterPeriprsten0FieldTimergrouprstMask  = 0x2000
)

// GetTimergrouprst Set 1 to let TIMERGROUP reset
func (r *RegisterPeriprsten0Type) GetTimergrouprst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldTimergrouprstMask) != 0
}

// SetTimergrouprst Set 1 to let TIMERGROUP reset
func (r *RegisterPeriprsten0Type) SetTimergrouprst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldTimergrouprstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldTimergrouprstMask)
	}
}

const (
	RegisterPeriprsten0FieldEfuserstShift = 14
	RegisterPeriprsten0FieldEfuserstMask  = 0x4000
)

// GetEfuserst Set 1 to let EFUSE reset
func (r *RegisterPeriprsten0Type) GetEfuserst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldEfuserstMask) != 0
}

// SetEfuserst Set 1 to let EFUSE reset
func (r *RegisterPeriprsten0Type) SetEfuserst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldEfuserstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldEfuserstMask)
	}
}

const (
	RegisterPeriprsten0FieldTimergroup1rstShift = 15
	RegisterPeriprsten0FieldTimergroup1rstMask  = 0x8000
)

// GetTimergroup1rst Set 1 to let TIMERGROUP1 reset
func (r *RegisterPeriprsten0Type) GetTimergroup1rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldTimergroup1rstMask) != 0
}

// SetTimergroup1rst Set 1 to let TIMERGROUP1 reset
func (r *RegisterPeriprsten0Type) SetTimergroup1rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldTimergroup1rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldTimergroup1rstMask)
	}
}

const (
	RegisterPeriprsten0FieldSpi3rstShift = 16
	RegisterPeriprsten0FieldSpi3rstMask  = 0x10000
)

// GetSpi3rst Set 1 to let SPI3 reset
func (r *RegisterPeriprsten0Type) GetSpi3rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldSpi3rstMask) != 0
}

// SetSpi3rst Set 1 to let SPI3 reset
func (r *RegisterPeriprsten0Type) SetSpi3rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldSpi3rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldSpi3rstMask)
	}
}

const (
	RegisterPeriprsten0FieldPwm0rstShift = 17
	RegisterPeriprsten0FieldPwm0rstMask  = 0x20000
)

// GetPwm0rst Set 1 to let PWM0 reset
func (r *RegisterPeriprsten0Type) GetPwm0rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldPwm0rstMask) != 0
}

// SetPwm0rst Set 1 to let PWM0 reset
func (r *RegisterPeriprsten0Type) SetPwm0rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldPwm0rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldPwm0rstMask)
	}
}

const (
	RegisterPeriprsten0FieldI2cext1rstShift = 18
	RegisterPeriprsten0FieldI2cext1rstMask  = 0x40000
)

// GetI2cext1rst Set 1 to let I2C_EXT1 reset
func (r *RegisterPeriprsten0Type) GetI2cext1rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldI2cext1rstMask) != 0
}

// SetI2cext1rst Set 1 to let I2C_EXT1 reset
func (r *RegisterPeriprsten0Type) SetI2cext1rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldI2cext1rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldI2cext1rstMask)
	}
}

const (
	RegisterPeriprsten0FieldTwairstShift = 19
	RegisterPeriprsten0FieldTwairstMask  = 0x80000
)

// GetTwairst Set 1 to let CAN reset
func (r *RegisterPeriprsten0Type) GetTwairst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldTwairstMask) != 0
}

// SetTwairst Set 1 to let CAN reset
func (r *RegisterPeriprsten0Type) SetTwairst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldTwairstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldTwairstMask)
	}
}

const (
	RegisterPeriprsten0FieldPwm1rstShift = 20
	RegisterPeriprsten0FieldPwm1rstMask  = 0x100000
)

// GetPwm1rst Set 1 to let PWM1 reset
func (r *RegisterPeriprsten0Type) GetPwm1rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldPwm1rstMask) != 0
}

// SetPwm1rst Set 1 to let PWM1 reset
func (r *RegisterPeriprsten0Type) SetPwm1rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldPwm1rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldPwm1rstMask)
	}
}

const (
	RegisterPeriprsten0FieldI2s1rstShift = 21
	RegisterPeriprsten0FieldI2s1rstMask  = 0x200000
)

// GetI2s1rst Set 1 to let I2S1 reset
func (r *RegisterPeriprsten0Type) GetI2s1rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldI2s1rstMask) != 0
}

// SetI2s1rst Set 1 to let I2S1 reset
func (r *RegisterPeriprsten0Type) SetI2s1rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldI2s1rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldI2s1rstMask)
	}
}

const (
	RegisterPeriprsten0FieldSpi2dmarstShift = 22
	RegisterPeriprsten0FieldSpi2dmarstMask  = 0x400000
)

// GetSpi2dmarst Set 1 to let SPI2 reset
func (r *RegisterPeriprsten0Type) GetSpi2dmarst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldSpi2dmarstMask) != 0
}

// SetSpi2dmarst Set 1 to let SPI2 reset
func (r *RegisterPeriprsten0Type) SetSpi2dmarst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldSpi2dmarstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldSpi2dmarstMask)
	}
}

const (
	RegisterPeriprsten0FieldUsbrstShift = 23
	RegisterPeriprsten0FieldUsbrstMask  = 0x800000
)

// GetUsbrst Set 1 to let USB reset
func (r *RegisterPeriprsten0Type) GetUsbrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldUsbrstMask) != 0
}

// SetUsbrst Set 1 to let USB reset
func (r *RegisterPeriprsten0Type) SetUsbrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldUsbrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldUsbrstMask)
	}
}

const (
	RegisterPeriprsten0FieldUartmemrstShift = 24
	RegisterPeriprsten0FieldUartmemrstMask  = 0x1000000
)

// GetUartmemrst Set 1 to let UART_MEM reset
func (r *RegisterPeriprsten0Type) GetUartmemrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldUartmemrstMask) != 0
}

// SetUartmemrst Set 1 to let UART_MEM reset
func (r *RegisterPeriprsten0Type) SetUartmemrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldUartmemrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldUartmemrstMask)
	}
}

const (
	RegisterPeriprsten0FieldPwm2rstShift = 25
	RegisterPeriprsten0FieldPwm2rstMask  = 0x2000000
)

// GetPwm2rst Set 1 to let PWM2 reset
func (r *RegisterPeriprsten0Type) GetPwm2rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldPwm2rstMask) != 0
}

// SetPwm2rst Set 1 to let PWM2 reset
func (r *RegisterPeriprsten0Type) SetPwm2rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldPwm2rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldPwm2rstMask)
	}
}

const (
	RegisterPeriprsten0FieldPwm3rstShift = 26
	RegisterPeriprsten0FieldPwm3rstMask  = 0x4000000
)

// GetPwm3rst Set 1 to let PWM3 reset
func (r *RegisterPeriprsten0Type) GetPwm3rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldPwm3rstMask) != 0
}

// SetPwm3rst Set 1 to let PWM3 reset
func (r *RegisterPeriprsten0Type) SetPwm3rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldPwm3rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldPwm3rstMask)
	}
}

const (
	RegisterPeriprsten0FieldSpi3dmarstShift = 27
	RegisterPeriprsten0FieldSpi3dmarstMask  = 0x8000000
)

// GetSpi3dmarst Set 1 to let SPI3 reset
func (r *RegisterPeriprsten0Type) GetSpi3dmarst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldSpi3dmarstMask) != 0
}

// SetSpi3dmarst Set 1 to let SPI3 reset
func (r *RegisterPeriprsten0Type) SetSpi3dmarst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldSpi3dmarstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldSpi3dmarstMask)
	}
}

const (
	RegisterPeriprsten0FieldApbsaradcrstShift = 28
	RegisterPeriprsten0FieldApbsaradcrstMask  = 0x10000000
)

// GetApbsaradcrst Set 1 to let APB_SARADC reset
func (r *RegisterPeriprsten0Type) GetApbsaradcrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldApbsaradcrstMask) != 0
}

// SetApbsaradcrst Set 1 to let APB_SARADC reset
func (r *RegisterPeriprsten0Type) SetApbsaradcrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldApbsaradcrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldApbsaradcrstMask)
	}
}

const (
	RegisterPeriprsten0FieldSystimerrstShift = 29
	RegisterPeriprsten0FieldSystimerrstMask  = 0x20000000
)

// GetSystimerrst Set 1 to let SYSTIMER reset
func (r *RegisterPeriprsten0Type) GetSystimerrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldSystimerrstMask) != 0
}

// SetSystimerrst Set 1 to let SYSTIMER reset
func (r *RegisterPeriprsten0Type) SetSystimerrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldSystimerrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldSystimerrstMask)
	}
}

const (
	RegisterPeriprsten0FieldAdc2arbrstShift = 30
	RegisterPeriprsten0FieldAdc2arbrstMask  = 0x40000000
)

// GetAdc2arbrst Set 1 to let ADC2_ARB reset
func (r *RegisterPeriprsten0Type) GetAdc2arbrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldAdc2arbrstMask) != 0
}

// SetAdc2arbrst Set 1 to let ADC2_ARB reset
func (r *RegisterPeriprsten0Type) SetAdc2arbrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldAdc2arbrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldAdc2arbrstMask)
	}
}

const (
	RegisterPeriprsten0FieldSpi4rstShift = 31
	RegisterPeriprsten0FieldSpi4rstMask  = 0x80000000
)

// GetSpi4rst Set 1 to let SPI4 reset
func (r *RegisterPeriprsten0Type) GetSpi4rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldSpi4rstMask) != 0
}

// SetSpi4rst Set 1 to let SPI4 reset
func (r *RegisterPeriprsten0Type) SetSpi4rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldSpi4rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldSpi4rstMask)
	}
}

// RegisterPeriprsten1Type peripheral reset configuration regsiter 1
type RegisterPeriprsten1Type uint32

func (r *RegisterPeriprsten1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPeriprsten1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPeriprsten1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPeriprsten1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPeriprsten1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPeriprsten1FieldPeribackuprstShift = 0
	RegisterPeriprsten1FieldPeribackuprstMask  = 0x1
)

// GetPeribackuprst Set 1 to let BACKUP reset
func (r *RegisterPeriprsten1Type) GetPeribackuprst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten1FieldPeribackuprstMask) != 0
}

// SetPeribackuprst Set 1 to let BACKUP reset
func (r *RegisterPeriprsten1Type) SetPeribackuprst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten1FieldPeribackuprstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten1FieldPeribackuprstMask)
	}
}

const (
	RegisterPeriprsten1FieldCryptoaesrstShift = 1
	RegisterPeriprsten1FieldCryptoaesrstMask  = 0x2
)

// GetCryptoaesrst Set 1 to let CRYPTO_AES reset
func (r *RegisterPeriprsten1Type) GetCryptoaesrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten1FieldCryptoaesrstMask) != 0
}

// SetCryptoaesrst Set 1 to let CRYPTO_AES reset
func (r *RegisterPeriprsten1Type) SetCryptoaesrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten1FieldCryptoaesrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten1FieldCryptoaesrstMask)
	}
}

const (
	RegisterPeriprsten1FieldCryptosharstShift = 2
	RegisterPeriprsten1FieldCryptosharstMask  = 0x4
)

// GetCryptosharst Set 1 to let CRYPTO_SHA reset
func (r *RegisterPeriprsten1Type) GetCryptosharst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten1FieldCryptosharstMask) != 0
}

// SetCryptosharst Set 1 to let CRYPTO_SHA reset
func (r *RegisterPeriprsten1Type) SetCryptosharst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten1FieldCryptosharstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten1FieldCryptosharstMask)
	}
}

const (
	RegisterPeriprsten1FieldCryptorsarstShift = 3
	RegisterPeriprsten1FieldCryptorsarstMask  = 0x8
)

// GetCryptorsarst Set 1 to let CRYPTO_RSA reset
func (r *RegisterPeriprsten1Type) GetCryptorsarst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten1FieldCryptorsarstMask) != 0
}

// SetCryptorsarst Set 1 to let CRYPTO_RSA reset
func (r *RegisterPeriprsten1Type) SetCryptorsarst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten1FieldCryptorsarstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten1FieldCryptorsarstMask)
	}
}

const (
	RegisterPeriprsten1FieldCryptodsrstShift = 4
	RegisterPeriprsten1FieldCryptodsrstMask  = 0x10
)

// GetCryptodsrst Set 1 to let CRYPTO_DS reset
func (r *RegisterPeriprsten1Type) GetCryptodsrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten1FieldCryptodsrstMask) != 0
}

// SetCryptodsrst Set 1 to let CRYPTO_DS reset
func (r *RegisterPeriprsten1Type) SetCryptodsrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten1FieldCryptodsrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten1FieldCryptodsrstMask)
	}
}

const (
	RegisterPeriprsten1FieldCryptohmacrstShift = 5
	RegisterPeriprsten1FieldCryptohmacrstMask  = 0x20
)

// GetCryptohmacrst Set 1 to let CRYPTO_HMAC reset
func (r *RegisterPeriprsten1Type) GetCryptohmacrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten1FieldCryptohmacrstMask) != 0
}

// SetCryptohmacrst Set 1 to let CRYPTO_HMAC reset
func (r *RegisterPeriprsten1Type) SetCryptohmacrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten1FieldCryptohmacrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten1FieldCryptohmacrstMask)
	}
}

const (
	RegisterPeriprsten1FieldDmarstShift = 6
	RegisterPeriprsten1FieldDmarstMask  = 0x40
)

// GetDmarst Set 1 to let DMA reset
func (r *RegisterPeriprsten1Type) GetDmarst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten1FieldDmarstMask) != 0
}

// SetDmarst Set 1 to let DMA reset
func (r *RegisterPeriprsten1Type) SetDmarst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten1FieldDmarstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten1FieldDmarstMask)
	}
}

const (
	RegisterPeriprsten1FieldSdiohostrstShift = 7
	RegisterPeriprsten1FieldSdiohostrstMask  = 0x80
)

// GetSdiohostrst Set 1 to let SDIO_HOST reset
func (r *RegisterPeriprsten1Type) GetSdiohostrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten1FieldSdiohostrstMask) != 0
}

// SetSdiohostrst Set 1 to let SDIO_HOST reset
func (r *RegisterPeriprsten1Type) SetSdiohostrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten1FieldSdiohostrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten1FieldSdiohostrstMask)
	}
}

const (
	RegisterPeriprsten1FieldLcdcamrstShift = 8
	RegisterPeriprsten1FieldLcdcamrstMask  = 0x100
)

// GetLcdcamrst Set 1 to let LCD_CAM reset
func (r *RegisterPeriprsten1Type) GetLcdcamrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten1FieldLcdcamrstMask) != 0
}

// SetLcdcamrst Set 1 to let LCD_CAM reset
func (r *RegisterPeriprsten1Type) SetLcdcamrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten1FieldLcdcamrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten1FieldLcdcamrstMask)
	}
}

const (
	RegisterPeriprsten1FieldUart2rstShift = 9
	RegisterPeriprsten1FieldUart2rstMask  = 0x200
)

// GetUart2rst Set 1 to let UART2 reset
func (r *RegisterPeriprsten1Type) GetUart2rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten1FieldUart2rstMask) != 0
}

// SetUart2rst Set 1 to let UART2 reset
func (r *RegisterPeriprsten1Type) SetUart2rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten1FieldUart2rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten1FieldUart2rstMask)
	}
}

const (
	RegisterPeriprsten1FieldUsbdevicerstShift = 10
	RegisterPeriprsten1FieldUsbdevicerstMask  = 0x400
)

// GetUsbdevicerst Set 1 to let USB_DEVICE reset
func (r *RegisterPeriprsten1Type) GetUsbdevicerst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten1FieldUsbdevicerstMask) != 0
}

// SetUsbdevicerst Set 1 to let USB_DEVICE reset
func (r *RegisterPeriprsten1Type) SetUsbdevicerst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten1FieldUsbdevicerstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten1FieldUsbdevicerstMask)
	}
}

// RegisterBtlpckdivintType low power clock frequent division factor configuration regsiter
type RegisterBtlpckdivintType uint32

func (r *RegisterBtlpckdivintType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBtlpckdivintType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBtlpckdivintType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBtlpckdivintType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBtlpckdivintType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBtlpckdivintFieldBtlpckdivnumShift = 0
	RegisterBtlpckdivintFieldBtlpckdivnumMask  = 0xfff
)

// GetBtlpckdivnum This field is lower power clock frequent division factor
func (r *RegisterBtlpckdivintType) GetBtlpckdivnum() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBtlpckdivintFieldBtlpckdivnumMask) >> RegisterBtlpckdivintFieldBtlpckdivnumShift)
}

// SetBtlpckdivnum This field is lower power clock frequent division factor
func (r *RegisterBtlpckdivintType) SetBtlpckdivnum(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBtlpckdivintFieldBtlpckdivnumMask)|(uint32(value)<<RegisterBtlpckdivintFieldBtlpckdivnumShift))
}

// RegisterBtlpckdivfracType low power clock configuration register
type RegisterBtlpckdivfracType uint32

func (r *RegisterBtlpckdivfracType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBtlpckdivfracType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBtlpckdivfracType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBtlpckdivfracType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBtlpckdivfracType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBtlpckdivfracFieldBtlpckdivbShift = 0
	RegisterBtlpckdivfracFieldBtlpckdivbMask  = 0xfff
)

// GetBtlpckdivb This field is lower power clock frequent division factor b
func (r *RegisterBtlpckdivfracType) GetBtlpckdivb() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBtlpckdivfracFieldBtlpckdivbMask) >> RegisterBtlpckdivfracFieldBtlpckdivbShift)
}

// SetBtlpckdivb This field is lower power clock frequent division factor b
func (r *RegisterBtlpckdivfracType) SetBtlpckdivb(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBtlpckdivfracFieldBtlpckdivbMask)|(uint32(value)<<RegisterBtlpckdivfracFieldBtlpckdivbShift))
}

const (
	RegisterBtlpckdivfracFieldBtlpckdivaShift = 12
	RegisterBtlpckdivfracFieldBtlpckdivaMask  = 0xfff000
)

// GetBtlpckdiva This field is lower power clock frequent division factor a
func (r *RegisterBtlpckdivfracType) GetBtlpckdiva() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBtlpckdivfracFieldBtlpckdivaMask) >> RegisterBtlpckdivfracFieldBtlpckdivaShift)
}

// SetBtlpckdiva This field is lower power clock frequent division factor a
func (r *RegisterBtlpckdivfracType) SetBtlpckdiva(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBtlpckdivfracFieldBtlpckdivaMask)|(uint32(value)<<RegisterBtlpckdivfracFieldBtlpckdivaShift))
}

const (
	RegisterBtlpckdivfracFieldLpclkselrtcslowShift = 24
	RegisterBtlpckdivfracFieldLpclkselrtcslowMask  = 0x1000000
)

// GetLpclkselrtcslow Set 1 to select rtc-slow clock as rtc low power clock
func (r *RegisterBtlpckdivfracType) GetLpclkselrtcslow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBtlpckdivfracFieldLpclkselrtcslowMask) != 0
}

// SetLpclkselrtcslow Set 1 to select rtc-slow clock as rtc low power clock
func (r *RegisterBtlpckdivfracType) SetLpclkselrtcslow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBtlpckdivfracFieldLpclkselrtcslowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBtlpckdivfracFieldLpclkselrtcslowMask)
	}
}

const (
	RegisterBtlpckdivfracFieldLpclksel8mShift = 25
	RegisterBtlpckdivfracFieldLpclksel8mMask  = 0x2000000
)

// GetLpclksel8m Set 1 to select 8m clock as rtc low power clock
func (r *RegisterBtlpckdivfracType) GetLpclksel8m() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBtlpckdivfracFieldLpclksel8mMask) != 0
}

// SetLpclksel8m Set 1 to select 8m clock as rtc low power clock
func (r *RegisterBtlpckdivfracType) SetLpclksel8m(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBtlpckdivfracFieldLpclksel8mMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBtlpckdivfracFieldLpclksel8mMask)
	}
}

const (
	RegisterBtlpckdivfracFieldLpclkselxtalShift = 26
	RegisterBtlpckdivfracFieldLpclkselxtalMask  = 0x4000000
)

// GetLpclkselxtal Set 1 to select xtal clock as rtc low power clock
func (r *RegisterBtlpckdivfracType) GetLpclkselxtal() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBtlpckdivfracFieldLpclkselxtalMask) != 0
}

// SetLpclkselxtal Set 1 to select xtal clock as rtc low power clock
func (r *RegisterBtlpckdivfracType) SetLpclkselxtal(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBtlpckdivfracFieldLpclkselxtalMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBtlpckdivfracFieldLpclkselxtalMask)
	}
}

const (
	RegisterBtlpckdivfracFieldLpclkselxtal32kShift = 27
	RegisterBtlpckdivfracFieldLpclkselxtal32kMask  = 0x8000000
)

// GetLpclkselxtal32k Set 1 to select xtal32k clock as low power clock
func (r *RegisterBtlpckdivfracType) GetLpclkselxtal32k() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBtlpckdivfracFieldLpclkselxtal32kMask) != 0
}

// SetLpclkselxtal32k Set 1 to select xtal32k clock as low power clock
func (r *RegisterBtlpckdivfracType) SetLpclkselxtal32k(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBtlpckdivfracFieldLpclkselxtal32kMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBtlpckdivfracFieldLpclkselxtal32kMask)
	}
}

const (
	RegisterBtlpckdivfracFieldLpclkrtcenShift = 28
	RegisterBtlpckdivfracFieldLpclkrtcenMask  = 0x10000000
)

// GetLpclkrtcen Set 1 to enable RTC low power clock
func (r *RegisterBtlpckdivfracType) GetLpclkrtcen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBtlpckdivfracFieldLpclkrtcenMask) != 0
}

// SetLpclkrtcen Set 1 to enable RTC low power clock
func (r *RegisterBtlpckdivfracType) SetLpclkrtcen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBtlpckdivfracFieldLpclkrtcenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBtlpckdivfracFieldLpclkrtcenMask)
	}
}

// RegisterCpuintrfromcpu0Type interrupt source register 0
type RegisterCpuintrfromcpu0Type uint32

func (r *RegisterCpuintrfromcpu0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuintrfromcpu0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuintrfromcpu0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuintrfromcpu0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuintrfromcpu0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuintrfromcpu0FieldCpuintrfromcpu0Shift = 0
	RegisterCpuintrfromcpu0FieldCpuintrfromcpu0Mask  = 0x1
)

// GetCpuintrfromcpu0 Set 1 to generate cpu interrupt 0
func (r *RegisterCpuintrfromcpu0Type) GetCpuintrfromcpu0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpuintrfromcpu0FieldCpuintrfromcpu0Mask) != 0
}

// SetCpuintrfromcpu0 Set 1 to generate cpu interrupt 0
func (r *RegisterCpuintrfromcpu0Type) SetCpuintrfromcpu0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpuintrfromcpu0FieldCpuintrfromcpu0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpuintrfromcpu0FieldCpuintrfromcpu0Mask)
	}
}

// RegisterCpuintrfromcpu1Type interrupt source register 1
type RegisterCpuintrfromcpu1Type uint32

func (r *RegisterCpuintrfromcpu1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuintrfromcpu1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuintrfromcpu1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuintrfromcpu1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuintrfromcpu1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuintrfromcpu1FieldCpuintrfromcpu1Shift = 0
	RegisterCpuintrfromcpu1FieldCpuintrfromcpu1Mask  = 0x1
)

// GetCpuintrfromcpu1 Set 1 to generate cpu interrupt 1
func (r *RegisterCpuintrfromcpu1Type) GetCpuintrfromcpu1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpuintrfromcpu1FieldCpuintrfromcpu1Mask) != 0
}

// SetCpuintrfromcpu1 Set 1 to generate cpu interrupt 1
func (r *RegisterCpuintrfromcpu1Type) SetCpuintrfromcpu1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpuintrfromcpu1FieldCpuintrfromcpu1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpuintrfromcpu1FieldCpuintrfromcpu1Mask)
	}
}

// RegisterCpuintrfromcpu2Type interrupt source register 2
type RegisterCpuintrfromcpu2Type uint32

func (r *RegisterCpuintrfromcpu2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuintrfromcpu2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuintrfromcpu2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuintrfromcpu2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuintrfromcpu2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuintrfromcpu2FieldCpuintrfromcpu2Shift = 0
	RegisterCpuintrfromcpu2FieldCpuintrfromcpu2Mask  = 0x1
)

// GetCpuintrfromcpu2 Set 1 to generate cpu interrupt 2
func (r *RegisterCpuintrfromcpu2Type) GetCpuintrfromcpu2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpuintrfromcpu2FieldCpuintrfromcpu2Mask) != 0
}

// SetCpuintrfromcpu2 Set 1 to generate cpu interrupt 2
func (r *RegisterCpuintrfromcpu2Type) SetCpuintrfromcpu2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpuintrfromcpu2FieldCpuintrfromcpu2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpuintrfromcpu2FieldCpuintrfromcpu2Mask)
	}
}

// RegisterCpuintrfromcpu3Type interrupt source register 3
type RegisterCpuintrfromcpu3Type uint32

func (r *RegisterCpuintrfromcpu3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuintrfromcpu3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuintrfromcpu3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuintrfromcpu3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuintrfromcpu3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuintrfromcpu3FieldCpuintrfromcpu3Shift = 0
	RegisterCpuintrfromcpu3FieldCpuintrfromcpu3Mask  = 0x1
)

// GetCpuintrfromcpu3 Set 1 to generate cpu interrupt 3
func (r *RegisterCpuintrfromcpu3Type) GetCpuintrfromcpu3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpuintrfromcpu3FieldCpuintrfromcpu3Mask) != 0
}

// SetCpuintrfromcpu3 Set 1 to generate cpu interrupt 3
func (r *RegisterCpuintrfromcpu3Type) SetCpuintrfromcpu3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpuintrfromcpu3FieldCpuintrfromcpu3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpuintrfromcpu3FieldCpuintrfromcpu3Mask)
	}
}

// RegisterRsapdctrlType rsa memory power control register
type RegisterRsapdctrlType uint32

func (r *RegisterRsapdctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRsapdctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRsapdctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRsapdctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRsapdctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRsapdctrlFieldRsamempdShift = 0
	RegisterRsapdctrlFieldRsamempdMask  = 0x1
)

// GetRsamempd Set 1 to power down RSA memory. This bit has the lowest priority.When Digital Signature occupies the RSA, this bit is invalid.
func (r *RegisterRsapdctrlType) GetRsamempd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRsapdctrlFieldRsamempdMask) != 0
}

// SetRsamempd Set 1 to power down RSA memory. This bit has the lowest priority.When Digital Signature occupies the RSA, this bit is invalid.
func (r *RegisterRsapdctrlType) SetRsamempd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRsapdctrlFieldRsamempdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRsapdctrlFieldRsamempdMask)
	}
}

const (
	RegisterRsapdctrlFieldRsamemforcepuShift = 1
	RegisterRsapdctrlFieldRsamemforcepuMask  = 0x2
)

// GetRsamemforcepu Set 1 to force power up RSA memory, this bit has the second highest priority.
func (r *RegisterRsapdctrlType) GetRsamemforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRsapdctrlFieldRsamemforcepuMask) != 0
}

// SetRsamemforcepu Set 1 to force power up RSA memory, this bit has the second highest priority.
func (r *RegisterRsapdctrlType) SetRsamemforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRsapdctrlFieldRsamemforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRsapdctrlFieldRsamemforcepuMask)
	}
}

const (
	RegisterRsapdctrlFieldRsamemforcepdShift = 2
	RegisterRsapdctrlFieldRsamemforcepdMask  = 0x4
)

// GetRsamemforcepd Set 1 to force power down RSA memory,this bit has the highest priority.
func (r *RegisterRsapdctrlType) GetRsamemforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRsapdctrlFieldRsamemforcepdMask) != 0
}

// SetRsamemforcepd Set 1 to force power down RSA memory,this bit has the highest priority.
func (r *RegisterRsapdctrlType) SetRsamemforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRsapdctrlFieldRsamemforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRsapdctrlFieldRsamemforcepdMask)
	}
}

// RegisterEdmactrlType EDMA control register
type RegisterEdmactrlType uint32

func (r *RegisterEdmactrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEdmactrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEdmactrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEdmactrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEdmactrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEdmactrlFieldEdmaclkonShift = 0
	RegisterEdmactrlFieldEdmaclkonMask  = 0x1
)

// GetEdmaclkon Set 1 to enable EDMA clock.
func (r *RegisterEdmactrlType) GetEdmaclkon() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEdmactrlFieldEdmaclkonMask) != 0
}

// SetEdmaclkon Set 1 to enable EDMA clock.
func (r *RegisterEdmactrlType) SetEdmaclkon(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEdmactrlFieldEdmaclkonMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEdmactrlFieldEdmaclkonMask)
	}
}

const (
	RegisterEdmactrlFieldEdmaresetShift = 1
	RegisterEdmactrlFieldEdmaresetMask  = 0x2
)

// GetEdmareset Set 1 to let EDMA reset
func (r *RegisterEdmactrlType) GetEdmareset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEdmactrlFieldEdmaresetMask) != 0
}

// SetEdmareset Set 1 to let EDMA reset
func (r *RegisterEdmactrlType) SetEdmareset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEdmactrlFieldEdmaresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEdmactrlFieldEdmaresetMask)
	}
}

// RegisterCachecontrolType Cache control register
type RegisterCachecontrolType uint32

func (r *RegisterCachecontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCachecontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCachecontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCachecontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCachecontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCachecontrolFieldIcacheclkonShift = 0
	RegisterCachecontrolFieldIcacheclkonMask  = 0x1
)

// GetIcacheclkon Set 1 to enable icache clock
func (r *RegisterCachecontrolType) GetIcacheclkon() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachecontrolFieldIcacheclkonMask) != 0
}

// SetIcacheclkon Set 1 to enable icache clock
func (r *RegisterCachecontrolType) SetIcacheclkon(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachecontrolFieldIcacheclkonMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachecontrolFieldIcacheclkonMask)
	}
}

const (
	RegisterCachecontrolFieldIcacheresetShift = 1
	RegisterCachecontrolFieldIcacheresetMask  = 0x2
)

// GetIcachereset Set 1 to let icache reset
func (r *RegisterCachecontrolType) GetIcachereset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachecontrolFieldIcacheresetMask) != 0
}

// SetIcachereset Set 1 to let icache reset
func (r *RegisterCachecontrolType) SetIcachereset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachecontrolFieldIcacheresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachecontrolFieldIcacheresetMask)
	}
}

const (
	RegisterCachecontrolFieldDcacheclkonShift = 2
	RegisterCachecontrolFieldDcacheclkonMask  = 0x4
)

// GetDcacheclkon Set 1 to enable dcache clock
func (r *RegisterCachecontrolType) GetDcacheclkon() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachecontrolFieldDcacheclkonMask) != 0
}

// SetDcacheclkon Set 1 to enable dcache clock
func (r *RegisterCachecontrolType) SetDcacheclkon(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachecontrolFieldDcacheclkonMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachecontrolFieldDcacheclkonMask)
	}
}

const (
	RegisterCachecontrolFieldDcacheresetShift = 3
	RegisterCachecontrolFieldDcacheresetMask  = 0x8
)

// GetDcachereset Set 1 to let dcache reset
func (r *RegisterCachecontrolType) GetDcachereset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachecontrolFieldDcacheresetMask) != 0
}

// SetDcachereset Set 1 to let dcache reset
func (r *RegisterCachecontrolType) SetDcachereset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachecontrolFieldDcacheresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachecontrolFieldDcacheresetMask)
	}
}

// RegisterExternaldeviceencryptdecryptcontrolType External memory encrypt and decrypt control register
type RegisterExternaldeviceencryptdecryptcontrolType uint32

func (r *RegisterExternaldeviceencryptdecryptcontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterExternaldeviceencryptdecryptcontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterExternaldeviceencryptdecryptcontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterExternaldeviceencryptdecryptcontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterExternaldeviceencryptdecryptcontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterExternaldeviceencryptdecryptcontrolFieldEnablespimanualencryptShift = 0
	RegisterExternaldeviceencryptdecryptcontrolFieldEnablespimanualencryptMask  = 0x1
)

// GetEnablespimanualencrypt Set 1 to enable the SPI manual encrypt.
func (r *RegisterExternaldeviceencryptdecryptcontrolType) GetEnablespimanualencrypt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExternaldeviceencryptdecryptcontrolFieldEnablespimanualencryptMask) != 0
}

// SetEnablespimanualencrypt Set 1 to enable the SPI manual encrypt.
func (r *RegisterExternaldeviceencryptdecryptcontrolType) SetEnablespimanualencrypt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExternaldeviceencryptdecryptcontrolFieldEnablespimanualencryptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExternaldeviceencryptdecryptcontrolFieldEnablespimanualencryptMask)
	}
}

const (
	RegisterExternaldeviceencryptdecryptcontrolFieldEnabledownloaddbencryptShift = 1
	RegisterExternaldeviceencryptdecryptcontrolFieldEnabledownloaddbencryptMask  = 0x2
)

// GetEnabledownloaddbencrypt Set 1 to enable download DB encrypt.
func (r *RegisterExternaldeviceencryptdecryptcontrolType) GetEnabledownloaddbencrypt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExternaldeviceencryptdecryptcontrolFieldEnabledownloaddbencryptMask) != 0
}

// SetEnabledownloaddbencrypt Set 1 to enable download DB encrypt.
func (r *RegisterExternaldeviceencryptdecryptcontrolType) SetEnabledownloaddbencrypt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExternaldeviceencryptdecryptcontrolFieldEnabledownloaddbencryptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExternaldeviceencryptdecryptcontrolFieldEnabledownloaddbencryptMask)
	}
}

const (
	RegisterExternaldeviceencryptdecryptcontrolFieldEnabledownloadg0cbdecryptShift = 2
	RegisterExternaldeviceencryptdecryptcontrolFieldEnabledownloadg0cbdecryptMask  = 0x4
)

// GetEnabledownloadg0cbdecrypt Set 1 to enable download G0CB decrypt
func (r *RegisterExternaldeviceencryptdecryptcontrolType) GetEnabledownloadg0cbdecrypt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExternaldeviceencryptdecryptcontrolFieldEnabledownloadg0cbdecryptMask) != 0
}

// SetEnabledownloadg0cbdecrypt Set 1 to enable download G0CB decrypt
func (r *RegisterExternaldeviceencryptdecryptcontrolType) SetEnabledownloadg0cbdecrypt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExternaldeviceencryptdecryptcontrolFieldEnabledownloadg0cbdecryptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExternaldeviceencryptdecryptcontrolFieldEnabledownloadg0cbdecryptMask)
	}
}

const (
	RegisterExternaldeviceencryptdecryptcontrolFieldEnabledownloadmanualencryptShift = 3
	RegisterExternaldeviceencryptdecryptcontrolFieldEnabledownloadmanualencryptMask  = 0x8
)

// GetEnabledownloadmanualencrypt Set 1 to enable download manual encrypt
func (r *RegisterExternaldeviceencryptdecryptcontrolType) GetEnabledownloadmanualencrypt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExternaldeviceencryptdecryptcontrolFieldEnabledownloadmanualencryptMask) != 0
}

// SetEnabledownloadmanualencrypt Set 1 to enable download manual encrypt
func (r *RegisterExternaldeviceencryptdecryptcontrolType) SetEnabledownloadmanualencrypt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExternaldeviceencryptdecryptcontrolFieldEnabledownloadmanualencryptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExternaldeviceencryptdecryptcontrolFieldEnabledownloadmanualencryptMask)
	}
}

// RegisterRtcfastmemconfigType RTC fast memory configuration register
type RegisterRtcfastmemconfigType uint32

func (r *RegisterRtcfastmemconfigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRtcfastmemconfigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRtcfastmemconfigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRtcfastmemconfigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRtcfastmemconfigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRtcfastmemconfigFieldRtcmemcrcstartShift = 8
	RegisterRtcfastmemconfigFieldRtcmemcrcstartMask  = 0x100
)

// GetRtcmemcrcstart Set 1 to start the CRC of RTC memory
func (r *RegisterRtcfastmemconfigType) GetRtcmemcrcstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcfastmemconfigFieldRtcmemcrcstartMask) != 0
}

// SetRtcmemcrcstart Set 1 to start the CRC of RTC memory
func (r *RegisterRtcfastmemconfigType) SetRtcmemcrcstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRtcfastmemconfigFieldRtcmemcrcstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRtcfastmemconfigFieldRtcmemcrcstartMask)
	}
}

const (
	RegisterRtcfastmemconfigFieldRtcmemcrcaddrShift = 9
	RegisterRtcfastmemconfigFieldRtcmemcrcaddrMask  = 0xffe00
)

// GetRtcmemcrcaddr This field is used to set address of RTC memory for CRC.
func (r *RegisterRtcfastmemconfigType) GetRtcmemcrcaddr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRtcfastmemconfigFieldRtcmemcrcaddrMask) >> RegisterRtcfastmemconfigFieldRtcmemcrcaddrShift)
}

// SetRtcmemcrcaddr This field is used to set address of RTC memory for CRC.
func (r *RegisterRtcfastmemconfigType) SetRtcmemcrcaddr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtcfastmemconfigFieldRtcmemcrcaddrMask)|(uint32(value)<<RegisterRtcfastmemconfigFieldRtcmemcrcaddrShift))
}

const (
	RegisterRtcfastmemconfigFieldRtcmemcrclenShift = 20
	RegisterRtcfastmemconfigFieldRtcmemcrclenMask  = 0x7ff00000
)

// GetRtcmemcrclen This field is used to set length of RTC memory for CRC based on start address.
func (r *RegisterRtcfastmemconfigType) GetRtcmemcrclen() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRtcfastmemconfigFieldRtcmemcrclenMask) >> RegisterRtcfastmemconfigFieldRtcmemcrclenShift)
}

// SetRtcmemcrclen This field is used to set length of RTC memory for CRC based on start address.
func (r *RegisterRtcfastmemconfigType) SetRtcmemcrclen(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtcfastmemconfigFieldRtcmemcrclenMask)|(uint32(value)<<RegisterRtcfastmemconfigFieldRtcmemcrclenShift))
}

const (
	RegisterRtcfastmemconfigFieldRtcmemcrcfinishShift = 31
	RegisterRtcfastmemconfigFieldRtcmemcrcfinishMask  = 0x80000000
)

// GetRtcmemcrcfinish This bit stores the status of RTC memory CRC.1 means finished.
func (r *RegisterRtcfastmemconfigType) GetRtcmemcrcfinish() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcfastmemconfigFieldRtcmemcrcfinishMask) != 0
}

// RegisterRtcfastmemcrcType RTC fast memory CRC control register
type RegisterRtcfastmemcrcType uint32

func (r *RegisterRtcfastmemcrcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRtcfastmemcrcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRtcfastmemcrcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRtcfastmemcrcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRtcfastmemcrcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRtcfastmemcrcFieldRtcmemcrcresShift = 0
	RegisterRtcfastmemcrcFieldRtcmemcrcresMask  = 0xffffffff
)

// GetRtcmemcrcres This field stores the CRC result of RTC memory.
func (r *RegisterRtcfastmemcrcType) GetRtcmemcrcres() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRtcfastmemcrcFieldRtcmemcrcresMask) >> RegisterRtcfastmemcrcFieldRtcmemcrcresShift)
}

// RegisterRedundantecoctrlType ******* Description ***********
type RegisterRedundantecoctrlType uint32

func (r *RegisterRedundantecoctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRedundantecoctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRedundantecoctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRedundantecoctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRedundantecoctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRedundantecoctrlFieldRedundantecodriveShift = 0
	RegisterRedundantecoctrlFieldRedundantecodriveMask  = 0x1
)

// GetRedundantecodrive ******* Description ***********
func (r *RegisterRedundantecoctrlType) GetRedundantecodrive() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRedundantecoctrlFieldRedundantecodriveMask) != 0
}

// SetRedundantecodrive ******* Description ***********
func (r *RegisterRedundantecoctrlType) SetRedundantecodrive(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRedundantecoctrlFieldRedundantecodriveMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRedundantecoctrlFieldRedundantecodriveMask)
	}
}

const (
	RegisterRedundantecoctrlFieldRedundantecoresultShift = 1
	RegisterRedundantecoctrlFieldRedundantecoresultMask  = 0x2
)

// GetRedundantecoresult ******* Description ***********
func (r *RegisterRedundantecoctrlType) GetRedundantecoresult() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRedundantecoctrlFieldRedundantecoresultMask) != 0
}

// RegisterClockgateType ******* Description ***********
type RegisterClockgateType uint32

func (r *RegisterClockgateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClockgateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClockgateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClockgateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClockgateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClockgateFieldClkenShift = 0
	RegisterClockgateFieldClkenMask  = 0x1
)

// GetClken ******* Description ***********
func (r *RegisterClockgateType) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClockgateFieldClkenMask) != 0
}

// SetClken ******* Description ***********
func (r *RegisterClockgateType) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClockgateFieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClockgateFieldClkenMask)
	}
}

// RegisterSysclkconfType System clock configuration register.
type RegisterSysclkconfType uint32

func (r *RegisterSysclkconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSysclkconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSysclkconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSysclkconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSysclkconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSysclkconfFieldPredivcntShift = 0
	RegisterSysclkconfFieldPredivcntMask  = 0x3ff
)

// GetPredivcnt This field is used to set the count of prescaler of XTAL_CLK.
func (r *RegisterSysclkconfType) GetPredivcnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSysclkconfFieldPredivcntMask) >> RegisterSysclkconfFieldPredivcntShift)
}

// SetPredivcnt This field is used to set the count of prescaler of XTAL_CLK.
func (r *RegisterSysclkconfType) SetPredivcnt(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSysclkconfFieldPredivcntMask)|(uint32(value)<<RegisterSysclkconfFieldPredivcntShift))
}

const (
	RegisterSysclkconfFieldSocclkselShift = 10
	RegisterSysclkconfFieldSocclkselMask  = 0xc00
)

// GetSocclksel This field is used to select soc clock.
func (r *RegisterSysclkconfType) GetSocclksel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSysclkconfFieldSocclkselMask) >> RegisterSysclkconfFieldSocclkselShift)
}

// SetSocclksel This field is used to select soc clock.
func (r *RegisterSysclkconfType) SetSocclksel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSysclkconfFieldSocclkselMask)|(uint32(value)<<RegisterSysclkconfFieldSocclkselShift))
}

const (
	RegisterSysclkconfFieldClkxtalfreqShift = 12
	RegisterSysclkconfFieldClkxtalfreqMask  = 0x7f000
)

// GetClkxtalfreq This field is used to read xtal frequency in MHz.
func (r *RegisterSysclkconfType) GetClkxtalfreq() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSysclkconfFieldClkxtalfreqMask) >> RegisterSysclkconfFieldClkxtalfreqShift)
}

const (
	RegisterSysclkconfFieldClkdivenShift = 19
	RegisterSysclkconfFieldClkdivenMask  = 0x80000
)

// GetClkdiven Reserved.
func (r *RegisterSysclkconfType) GetClkdiven() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSysclkconfFieldClkdivenMask) != 0
}

// RegisterMempvtType ******* Description ***********
type RegisterMempvtType uint32

func (r *RegisterMempvtType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMempvtType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMempvtType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMempvtType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMempvtType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMempvtFieldMempathlenShift = 0
	RegisterMempvtFieldMempathlenMask  = 0xf
)

// GetMempathlen ******* Description ***********
func (r *RegisterMempvtType) GetMempathlen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMempvtFieldMempathlenMask) >> RegisterMempvtFieldMempathlenShift)
}

// SetMempathlen ******* Description ***********
func (r *RegisterMempvtType) SetMempathlen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMempvtFieldMempathlenMask)|(uint32(value)<<RegisterMempvtFieldMempathlenShift))
}

const (
	RegisterMempvtFieldMemerrcntclrShift = 4
	RegisterMempvtFieldMemerrcntclrMask  = 0x10
)

// SetMemerrcntclr ******* Description ***********
func (r *RegisterMempvtType) SetMemerrcntclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMempvtFieldMemerrcntclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMempvtFieldMemerrcntclrMask)
	}
}

const (
	RegisterMempvtFieldMonitorenShift = 5
	RegisterMempvtFieldMonitorenMask  = 0x20
)

// GetMonitoren ******* Description ***********
func (r *RegisterMempvtType) GetMonitoren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMempvtFieldMonitorenMask) != 0
}

// SetMonitoren ******* Description ***********
func (r *RegisterMempvtType) SetMonitoren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMempvtFieldMonitorenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMempvtFieldMonitorenMask)
	}
}

const (
	RegisterMempvtFieldMemtimingerrcntShift = 6
	RegisterMempvtFieldMemtimingerrcntMask  = 0x3fffc0
)

// GetMemtimingerrcnt ******* Description ***********
func (r *RegisterMempvtType) GetMemtimingerrcnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterMempvtFieldMemtimingerrcntMask) >> RegisterMempvtFieldMemtimingerrcntShift)
}

const (
	RegisterMempvtFieldMemvtselShift = 22
	RegisterMempvtFieldMemvtselMask  = 0xc00000
)

// GetMemvtsel ******* Description ***********
func (r *RegisterMempvtType) GetMemvtsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMempvtFieldMemvtselMask) >> RegisterMempvtFieldMemvtselShift)
}

// SetMemvtsel ******* Description ***********
func (r *RegisterMempvtType) SetMemvtsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMempvtFieldMemvtselMask)|(uint32(value)<<RegisterMempvtFieldMemvtselShift))
}

// RegisterCombpvtlvtconfType ******* Description ***********
type RegisterCombpvtlvtconfType uint32

func (r *RegisterCombpvtlvtconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCombpvtlvtconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCombpvtlvtconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCombpvtlvtconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCombpvtlvtconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCombpvtlvtconfFieldCombpathlenlvtShift = 0
	RegisterCombpvtlvtconfFieldCombpathlenlvtMask  = 0x1f
)

// GetCombpathlenlvt ******* Description ***********
func (r *RegisterCombpvtlvtconfType) GetCombpathlenlvt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCombpvtlvtconfFieldCombpathlenlvtMask) >> RegisterCombpvtlvtconfFieldCombpathlenlvtShift)
}

// SetCombpathlenlvt ******* Description ***********
func (r *RegisterCombpvtlvtconfType) SetCombpathlenlvt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCombpvtlvtconfFieldCombpathlenlvtMask)|(uint32(value)<<RegisterCombpvtlvtconfFieldCombpathlenlvtShift))
}

const (
	RegisterCombpvtlvtconfFieldComberrcntclrlvtShift = 5
	RegisterCombpvtlvtconfFieldComberrcntclrlvtMask  = 0x20
)

// SetComberrcntclrlvt ******* Description ***********
func (r *RegisterCombpvtlvtconfType) SetComberrcntclrlvt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCombpvtlvtconfFieldComberrcntclrlvtMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCombpvtlvtconfFieldComberrcntclrlvtMask)
	}
}

const (
	RegisterCombpvtlvtconfFieldCombpvtmonitorenlvtShift = 6
	RegisterCombpvtlvtconfFieldCombpvtmonitorenlvtMask  = 0x40
)

// GetCombpvtmonitorenlvt ******* Description ***********
func (r *RegisterCombpvtlvtconfType) GetCombpvtmonitorenlvt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCombpvtlvtconfFieldCombpvtmonitorenlvtMask) != 0
}

// SetCombpvtmonitorenlvt ******* Description ***********
func (r *RegisterCombpvtlvtconfType) SetCombpvtmonitorenlvt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCombpvtlvtconfFieldCombpvtmonitorenlvtMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCombpvtlvtconfFieldCombpvtmonitorenlvtMask)
	}
}

// RegisterCombpvtnvtconfType ******* Description ***********
type RegisterCombpvtnvtconfType uint32

func (r *RegisterCombpvtnvtconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCombpvtnvtconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCombpvtnvtconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCombpvtnvtconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCombpvtnvtconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCombpvtnvtconfFieldCombpathlennvtShift = 0
	RegisterCombpvtnvtconfFieldCombpathlennvtMask  = 0x1f
)

// GetCombpathlennvt ******* Description ***********
func (r *RegisterCombpvtnvtconfType) GetCombpathlennvt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCombpvtnvtconfFieldCombpathlennvtMask) >> RegisterCombpvtnvtconfFieldCombpathlennvtShift)
}

// SetCombpathlennvt ******* Description ***********
func (r *RegisterCombpvtnvtconfType) SetCombpathlennvt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCombpvtnvtconfFieldCombpathlennvtMask)|(uint32(value)<<RegisterCombpvtnvtconfFieldCombpathlennvtShift))
}

const (
	RegisterCombpvtnvtconfFieldComberrcntclrnvtShift = 5
	RegisterCombpvtnvtconfFieldComberrcntclrnvtMask  = 0x20
)

// SetComberrcntclrnvt ******* Description ***********
func (r *RegisterCombpvtnvtconfType) SetComberrcntclrnvt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCombpvtnvtconfFieldComberrcntclrnvtMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCombpvtnvtconfFieldComberrcntclrnvtMask)
	}
}

const (
	RegisterCombpvtnvtconfFieldCombpvtmonitorennvtShift = 6
	RegisterCombpvtnvtconfFieldCombpvtmonitorennvtMask  = 0x40
)

// GetCombpvtmonitorennvt ******* Description ***********
func (r *RegisterCombpvtnvtconfType) GetCombpvtmonitorennvt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCombpvtnvtconfFieldCombpvtmonitorennvtMask) != 0
}

// SetCombpvtmonitorennvt ******* Description ***********
func (r *RegisterCombpvtnvtconfType) SetCombpvtmonitorennvt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCombpvtnvtconfFieldCombpvtmonitorennvtMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCombpvtnvtconfFieldCombpvtmonitorennvtMask)
	}
}

// RegisterCombpvthvtconfType ******* Description ***********
type RegisterCombpvthvtconfType uint32

func (r *RegisterCombpvthvtconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCombpvthvtconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCombpvthvtconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCombpvthvtconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCombpvthvtconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCombpvthvtconfFieldCombpathlenhvtShift = 0
	RegisterCombpvthvtconfFieldCombpathlenhvtMask  = 0x1f
)

// GetCombpathlenhvt ******* Description ***********
func (r *RegisterCombpvthvtconfType) GetCombpathlenhvt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCombpvthvtconfFieldCombpathlenhvtMask) >> RegisterCombpvthvtconfFieldCombpathlenhvtShift)
}

// SetCombpathlenhvt ******* Description ***********
func (r *RegisterCombpvthvtconfType) SetCombpathlenhvt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCombpvthvtconfFieldCombpathlenhvtMask)|(uint32(value)<<RegisterCombpvthvtconfFieldCombpathlenhvtShift))
}

const (
	RegisterCombpvthvtconfFieldComberrcntclrhvtShift = 5
	RegisterCombpvthvtconfFieldComberrcntclrhvtMask  = 0x20
)

// SetComberrcntclrhvt ******* Description ***********
func (r *RegisterCombpvthvtconfType) SetComberrcntclrhvt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCombpvthvtconfFieldComberrcntclrhvtMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCombpvthvtconfFieldComberrcntclrhvtMask)
	}
}

const (
	RegisterCombpvthvtconfFieldCombpvtmonitorenhvtShift = 6
	RegisterCombpvthvtconfFieldCombpvtmonitorenhvtMask  = 0x40
)

// GetCombpvtmonitorenhvt ******* Description ***********
func (r *RegisterCombpvthvtconfType) GetCombpvtmonitorenhvt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCombpvthvtconfFieldCombpvtmonitorenhvtMask) != 0
}

// SetCombpvtmonitorenhvt ******* Description ***********
func (r *RegisterCombpvthvtconfType) SetCombpvtmonitorenhvt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCombpvthvtconfFieldCombpvtmonitorenhvtMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCombpvthvtconfFieldCombpvtmonitorenhvtMask)
	}
}

// RegisterCombpvterrlvtsite0Type ******* Description ***********
type RegisterCombpvterrlvtsite0Type uint32

func (r *RegisterCombpvterrlvtsite0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCombpvterrlvtsite0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCombpvterrlvtsite0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCombpvterrlvtsite0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCombpvterrlvtsite0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCombpvterrlvtsite0FieldCombtimingerrcntlvtsite0Shift = 0
	RegisterCombpvterrlvtsite0FieldCombtimingerrcntlvtsite0Mask  = 0xffff
)

// GetCombtimingerrcntlvtsite0 ******* Description ***********
func (r *RegisterCombpvterrlvtsite0Type) GetCombtimingerrcntlvtsite0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCombpvterrlvtsite0FieldCombtimingerrcntlvtsite0Mask) >> RegisterCombpvterrlvtsite0FieldCombtimingerrcntlvtsite0Shift)
}

// RegisterCombpvterrnvtsite0Type ******* Description ***********
type RegisterCombpvterrnvtsite0Type uint32

func (r *RegisterCombpvterrnvtsite0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCombpvterrnvtsite0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCombpvterrnvtsite0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCombpvterrnvtsite0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCombpvterrnvtsite0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCombpvterrnvtsite0FieldCombtimingerrcntnvtsite0Shift = 0
	RegisterCombpvterrnvtsite0FieldCombtimingerrcntnvtsite0Mask  = 0xffff
)

// GetCombtimingerrcntnvtsite0 ******* Description ***********
func (r *RegisterCombpvterrnvtsite0Type) GetCombtimingerrcntnvtsite0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCombpvterrnvtsite0FieldCombtimingerrcntnvtsite0Mask) >> RegisterCombpvterrnvtsite0FieldCombtimingerrcntnvtsite0Shift)
}

// RegisterCombpvterrhvtsite0Type ******* Description ***********
type RegisterCombpvterrhvtsite0Type uint32

func (r *RegisterCombpvterrhvtsite0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCombpvterrhvtsite0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCombpvterrhvtsite0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCombpvterrhvtsite0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCombpvterrhvtsite0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCombpvterrhvtsite0FieldCombtimingerrcnthvtsite0Shift = 0
	RegisterCombpvterrhvtsite0FieldCombtimingerrcnthvtsite0Mask  = 0xffff
)

// GetCombtimingerrcnthvtsite0 ******* Description ***********
func (r *RegisterCombpvterrhvtsite0Type) GetCombtimingerrcnthvtsite0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCombpvterrhvtsite0FieldCombtimingerrcnthvtsite0Mask) >> RegisterCombpvterrhvtsite0FieldCombtimingerrcnthvtsite0Shift)
}

// RegisterCombpvterrlvtsite1Type ******* Description ***********
type RegisterCombpvterrlvtsite1Type uint32

func (r *RegisterCombpvterrlvtsite1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCombpvterrlvtsite1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCombpvterrlvtsite1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCombpvterrlvtsite1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCombpvterrlvtsite1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCombpvterrlvtsite1FieldCombtimingerrcntlvtsite1Shift = 0
	RegisterCombpvterrlvtsite1FieldCombtimingerrcntlvtsite1Mask  = 0xffff
)

// GetCombtimingerrcntlvtsite1 ******* Description ***********
func (r *RegisterCombpvterrlvtsite1Type) GetCombtimingerrcntlvtsite1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCombpvterrlvtsite1FieldCombtimingerrcntlvtsite1Mask) >> RegisterCombpvterrlvtsite1FieldCombtimingerrcntlvtsite1Shift)
}

// RegisterCombpvterrnvtsite1Type ******* Description ***********
type RegisterCombpvterrnvtsite1Type uint32

func (r *RegisterCombpvterrnvtsite1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCombpvterrnvtsite1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCombpvterrnvtsite1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCombpvterrnvtsite1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCombpvterrnvtsite1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCombpvterrnvtsite1FieldCombtimingerrcntnvtsite1Shift = 0
	RegisterCombpvterrnvtsite1FieldCombtimingerrcntnvtsite1Mask  = 0xffff
)

// GetCombtimingerrcntnvtsite1 ******* Description ***********
func (r *RegisterCombpvterrnvtsite1Type) GetCombtimingerrcntnvtsite1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCombpvterrnvtsite1FieldCombtimingerrcntnvtsite1Mask) >> RegisterCombpvterrnvtsite1FieldCombtimingerrcntnvtsite1Shift)
}

// RegisterCombpvterrhvtsite1Type ******* Description ***********
type RegisterCombpvterrhvtsite1Type uint32

func (r *RegisterCombpvterrhvtsite1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCombpvterrhvtsite1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCombpvterrhvtsite1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCombpvterrhvtsite1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCombpvterrhvtsite1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCombpvterrhvtsite1FieldCombtimingerrcnthvtsite1Shift = 0
	RegisterCombpvterrhvtsite1FieldCombtimingerrcnthvtsite1Mask  = 0xffff
)

// GetCombtimingerrcnthvtsite1 ******* Description ***********
func (r *RegisterCombpvterrhvtsite1Type) GetCombtimingerrcnthvtsite1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCombpvterrhvtsite1FieldCombtimingerrcnthvtsite1Mask) >> RegisterCombpvterrhvtsite1FieldCombtimingerrcnthvtsite1Shift)
}

// RegisterCombpvterrlvtsite2Type ******* Description ***********
type RegisterCombpvterrlvtsite2Type uint32

func (r *RegisterCombpvterrlvtsite2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCombpvterrlvtsite2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCombpvterrlvtsite2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCombpvterrlvtsite2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCombpvterrlvtsite2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCombpvterrlvtsite2FieldCombtimingerrcntlvtsite2Shift = 0
	RegisterCombpvterrlvtsite2FieldCombtimingerrcntlvtsite2Mask  = 0xffff
)

// GetCombtimingerrcntlvtsite2 ******* Description ***********
func (r *RegisterCombpvterrlvtsite2Type) GetCombtimingerrcntlvtsite2() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCombpvterrlvtsite2FieldCombtimingerrcntlvtsite2Mask) >> RegisterCombpvterrlvtsite2FieldCombtimingerrcntlvtsite2Shift)
}

// RegisterCombpvterrnvtsite2Type ******* Description ***********
type RegisterCombpvterrnvtsite2Type uint32

func (r *RegisterCombpvterrnvtsite2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCombpvterrnvtsite2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCombpvterrnvtsite2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCombpvterrnvtsite2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCombpvterrnvtsite2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCombpvterrnvtsite2FieldCombtimingerrcntnvtsite2Shift = 0
	RegisterCombpvterrnvtsite2FieldCombtimingerrcntnvtsite2Mask  = 0xffff
)

// GetCombtimingerrcntnvtsite2 ******* Description ***********
func (r *RegisterCombpvterrnvtsite2Type) GetCombtimingerrcntnvtsite2() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCombpvterrnvtsite2FieldCombtimingerrcntnvtsite2Mask) >> RegisterCombpvterrnvtsite2FieldCombtimingerrcntnvtsite2Shift)
}

// RegisterCombpvterrhvtsite2Type ******* Description ***********
type RegisterCombpvterrhvtsite2Type uint32

func (r *RegisterCombpvterrhvtsite2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCombpvterrhvtsite2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCombpvterrhvtsite2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCombpvterrhvtsite2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCombpvterrhvtsite2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCombpvterrhvtsite2FieldCombtimingerrcnthvtsite2Shift = 0
	RegisterCombpvterrhvtsite2FieldCombtimingerrcnthvtsite2Mask  = 0xffff
)

// GetCombtimingerrcnthvtsite2 ******* Description ***********
func (r *RegisterCombpvterrhvtsite2Type) GetCombtimingerrcnthvtsite2() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCombpvterrhvtsite2FieldCombtimingerrcnthvtsite2Mask) >> RegisterCombpvterrhvtsite2FieldCombtimingerrcnthvtsite2Shift)
}

// RegisterCombpvterrlvtsite3Type ******* Description ***********
type RegisterCombpvterrlvtsite3Type uint32

func (r *RegisterCombpvterrlvtsite3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCombpvterrlvtsite3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCombpvterrlvtsite3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCombpvterrlvtsite3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCombpvterrlvtsite3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCombpvterrlvtsite3FieldCombtimingerrcntlvtsite3Shift = 0
	RegisterCombpvterrlvtsite3FieldCombtimingerrcntlvtsite3Mask  = 0xffff
)

// GetCombtimingerrcntlvtsite3 ******* Description ***********
func (r *RegisterCombpvterrlvtsite3Type) GetCombtimingerrcntlvtsite3() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCombpvterrlvtsite3FieldCombtimingerrcntlvtsite3Mask) >> RegisterCombpvterrlvtsite3FieldCombtimingerrcntlvtsite3Shift)
}

// RegisterCombpvterrnvtsite3Type ******* Description ***********
type RegisterCombpvterrnvtsite3Type uint32

func (r *RegisterCombpvterrnvtsite3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCombpvterrnvtsite3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCombpvterrnvtsite3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCombpvterrnvtsite3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCombpvterrnvtsite3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCombpvterrnvtsite3FieldCombtimingerrcntnvtsite3Shift = 0
	RegisterCombpvterrnvtsite3FieldCombtimingerrcntnvtsite3Mask  = 0xffff
)

// GetCombtimingerrcntnvtsite3 ******* Description ***********
func (r *RegisterCombpvterrnvtsite3Type) GetCombtimingerrcntnvtsite3() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCombpvterrnvtsite3FieldCombtimingerrcntnvtsite3Mask) >> RegisterCombpvterrnvtsite3FieldCombtimingerrcntnvtsite3Shift)
}

// RegisterCombpvterrhvtsite3Type ******* Description ***********
type RegisterCombpvterrhvtsite3Type uint32

func (r *RegisterCombpvterrhvtsite3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCombpvterrhvtsite3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCombpvterrhvtsite3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCombpvterrhvtsite3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCombpvterrhvtsite3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCombpvterrhvtsite3FieldCombtimingerrcnthvtsite3Shift = 0
	RegisterCombpvterrhvtsite3FieldCombtimingerrcnthvtsite3Mask  = 0xffff
)

// GetCombtimingerrcnthvtsite3 ******* Description ***********
func (r *RegisterCombpvterrhvtsite3Type) GetCombtimingerrcnthvtsite3() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCombpvterrhvtsite3FieldCombtimingerrcnthvtsite3Mask) >> RegisterCombpvterrhvtsite3FieldCombtimingerrcnthvtsite3Shift)
}

// RegisterDateType version register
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
	RegisterDateFieldDateShift = 0
	RegisterDateFieldDateMask  = 0xfffffff
)

// GetDate version register
func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}

// SetDate version register
func (r *RegisterDateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldDateMask)|(uint32(value)<<RegisterDateFieldDateShift))
}
