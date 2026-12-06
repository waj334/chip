//go:build riscv && rv32 && rv32imc && esp32c3

package system

import (
	"unsafe"
	"volatile"
)

var (
	System = (*_system)(unsafe.Pointer(uintptr(0x600c0000)))
)

type _system struct {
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
	_                                   [3936]byte
	Systemregdate                       RegisterSystemregdateType
}

// RegisterCpupericlkenType cpu_peripheral clock gating register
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

// GetClkenassistdebug reg_clk_en_assist_debug
func (r *RegisterCpupericlkenType) GetClkenassistdebug() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpupericlkenFieldClkenassistdebugMask) != 0
}

// SetClkenassistdebug reg_clk_en_assist_debug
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

// GetClkendedicatedgpio reg_clk_en_dedicated_gpio
func (r *RegisterCpupericlkenType) GetClkendedicatedgpio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpupericlkenFieldClkendedicatedgpioMask) != 0
}

// SetClkendedicatedgpio reg_clk_en_dedicated_gpio
func (r *RegisterCpupericlkenType) SetClkendedicatedgpio(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpupericlkenFieldClkendedicatedgpioMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpupericlkenFieldClkendedicatedgpioMask)
	}
}

// RegisterCpuperirstenType cpu_peripheral reset register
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

// GetRstenassistdebug reg_rst_en_assist_debug
func (r *RegisterCpuperirstenType) GetRstenassistdebug() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpuperirstenFieldRstenassistdebugMask) != 0
}

// SetRstenassistdebug reg_rst_en_assist_debug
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

// GetRstendedicatedgpio reg_rst_en_dedicated_gpio
func (r *RegisterCpuperirstenType) GetRstendedicatedgpio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpuperirstenFieldRstendedicatedgpioMask) != 0
}

// SetRstendedicatedgpio reg_rst_en_dedicated_gpio
func (r *RegisterCpuperirstenType) SetRstendedicatedgpio(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpuperirstenFieldRstendedicatedgpioMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpuperirstenFieldRstendedicatedgpioMask)
	}
}

// RegisterCpuperconfType cpu clock config register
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

// GetCpuperiodsel reg_cpuperiod_sel
func (r *RegisterCpuperconfType) GetCpuperiodsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuperconfFieldCpuperiodselMask) >> RegisterCpuperconfFieldCpuperiodselShift)
}

// SetCpuperiodsel reg_cpuperiod_sel
func (r *RegisterCpuperconfType) SetCpuperiodsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuperconfFieldCpuperiodselMask)|(uint32(value)<<RegisterCpuperconfFieldCpuperiodselShift))
}

const (
	RegisterCpuperconfFieldPllfreqselShift = 2
	RegisterCpuperconfFieldPllfreqselMask  = 0x4
)

// GetPllfreqsel reg_pll_freq_sel
func (r *RegisterCpuperconfType) GetPllfreqsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpuperconfFieldPllfreqselMask) != 0
}

// SetPllfreqsel reg_pll_freq_sel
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

// GetCpuwaitmodeforceon reg_cpu_wait_mode_force_on
func (r *RegisterCpuperconfType) GetCpuwaitmodeforceon() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpuperconfFieldCpuwaitmodeforceonMask) != 0
}

// SetCpuwaitmodeforceon reg_cpu_wait_mode_force_on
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

// GetCpuwaitidelaynum reg_cpu_waiti_delay_num
func (r *RegisterCpuperconfType) GetCpuwaitidelaynum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuperconfFieldCpuwaitidelaynumMask) >> RegisterCpuperconfFieldCpuwaitidelaynumShift)
}

// SetCpuwaitidelaynum reg_cpu_waiti_delay_num
func (r *RegisterCpuperconfType) SetCpuwaitidelaynum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuperconfFieldCpuwaitidelaynumMask)|(uint32(value)<<RegisterCpuperconfFieldCpuwaitidelaynumShift))
}

// RegisterMempdmaskType memory power down mask register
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

// GetLslpmempdmask reg_lslp_mem_pd_mask
func (r *RegisterMempdmaskType) GetLslpmempdmask() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMempdmaskFieldLslpmempdmaskMask) != 0
}

// SetLslpmempdmask reg_lslp_mem_pd_mask
func (r *RegisterMempdmaskType) SetLslpmempdmask(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMempdmaskFieldLslpmempdmaskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMempdmaskFieldLslpmempdmaskMask)
	}
}

// RegisterPeripclken0Type peripheral clock gating register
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

// GetTimersclken reg_timers_clk_en
func (r *RegisterPeripclken0Type) GetTimersclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldTimersclkenMask) != 0
}

// SetTimersclken reg_timers_clk_en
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

// GetSpi01clken reg_spi01_clk_en
func (r *RegisterPeripclken0Type) GetSpi01clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldSpi01clkenMask) != 0
}

// SetSpi01clken reg_spi01_clk_en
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

// GetUartclken reg_uart_clk_en
func (r *RegisterPeripclken0Type) GetUartclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldUartclkenMask) != 0
}

// SetUartclken reg_uart_clk_en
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

// GetWdgclken reg_wdg_clk_en
func (r *RegisterPeripclken0Type) GetWdgclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldWdgclkenMask) != 0
}

// SetWdgclken reg_wdg_clk_en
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

// GetI2s0clken reg_i2s0_clk_en
func (r *RegisterPeripclken0Type) GetI2s0clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldI2s0clkenMask) != 0
}

// SetI2s0clken reg_i2s0_clk_en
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

// GetUart1clken reg_uart1_clk_en
func (r *RegisterPeripclken0Type) GetUart1clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldUart1clkenMask) != 0
}

// SetUart1clken reg_uart1_clk_en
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

// GetSpi2clken reg_spi2_clk_en
func (r *RegisterPeripclken0Type) GetSpi2clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldSpi2clkenMask) != 0
}

// SetSpi2clken reg_spi2_clk_en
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

// GetI2cext0clken reg_ext0_clk_en
func (r *RegisterPeripclken0Type) GetI2cext0clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldI2cext0clkenMask) != 0
}

// SetI2cext0clken reg_ext0_clk_en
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

// GetUhci0clken reg_uhci0_clk_en
func (r *RegisterPeripclken0Type) GetUhci0clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldUhci0clkenMask) != 0
}

// SetUhci0clken reg_uhci0_clk_en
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

// GetRmtclken reg_rmt_clk_en
func (r *RegisterPeripclken0Type) GetRmtclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldRmtclkenMask) != 0
}

// SetRmtclken reg_rmt_clk_en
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

// GetPcntclken reg_pcnt_clk_en
func (r *RegisterPeripclken0Type) GetPcntclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldPcntclkenMask) != 0
}

// SetPcntclken reg_pcnt_clk_en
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

// GetLedcclken reg_ledc_clk_en
func (r *RegisterPeripclken0Type) GetLedcclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldLedcclkenMask) != 0
}

// SetLedcclken reg_ledc_clk_en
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

// GetUhci1clken reg_uhci1_clk_en
func (r *RegisterPeripclken0Type) GetUhci1clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldUhci1clkenMask) != 0
}

// SetUhci1clken reg_uhci1_clk_en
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

// GetTimergroupclken reg_timergroup_clk_en
func (r *RegisterPeripclken0Type) GetTimergroupclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldTimergroupclkenMask) != 0
}

// SetTimergroupclken reg_timergroup_clk_en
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

// GetEfuseclken reg_efuse_clk_en
func (r *RegisterPeripclken0Type) GetEfuseclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldEfuseclkenMask) != 0
}

// SetEfuseclken reg_efuse_clk_en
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

// GetTimergroup1clken reg_timergroup1_clk_en
func (r *RegisterPeripclken0Type) GetTimergroup1clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldTimergroup1clkenMask) != 0
}

// SetTimergroup1clken reg_timergroup1_clk_en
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

// GetSpi3clken reg_spi3_clk_en
func (r *RegisterPeripclken0Type) GetSpi3clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldSpi3clkenMask) != 0
}

// SetSpi3clken reg_spi3_clk_en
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

// GetPwm0clken reg_pwm0_clk_en
func (r *RegisterPeripclken0Type) GetPwm0clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldPwm0clkenMask) != 0
}

// SetPwm0clken reg_pwm0_clk_en
func (r *RegisterPeripclken0Type) SetPwm0clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldPwm0clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldPwm0clkenMask)
	}
}

const (
	RegisterPeripclken0FieldExt1clkenShift = 18
	RegisterPeripclken0FieldExt1clkenMask  = 0x40000
)

// GetExt1clken reg_ext1_clk_en
func (r *RegisterPeripclken0Type) GetExt1clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldExt1clkenMask) != 0
}

// SetExt1clken reg_ext1_clk_en
func (r *RegisterPeripclken0Type) SetExt1clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldExt1clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldExt1clkenMask)
	}
}

const (
	RegisterPeripclken0FieldTwaiclkenShift = 19
	RegisterPeripclken0FieldTwaiclkenMask  = 0x80000
)

// GetTwaiclken reg_can_clk_en
func (r *RegisterPeripclken0Type) GetTwaiclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldTwaiclkenMask) != 0
}

// SetTwaiclken reg_can_clk_en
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

// GetPwm1clken reg_pwm1_clk_en
func (r *RegisterPeripclken0Type) GetPwm1clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldPwm1clkenMask) != 0
}

// SetPwm1clken reg_pwm1_clk_en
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

// GetI2s1clken reg_i2s1_clk_en
func (r *RegisterPeripclken0Type) GetI2s1clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldI2s1clkenMask) != 0
}

// SetI2s1clken reg_i2s1_clk_en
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

// GetSpi2dmaclken reg_spi2_dma_clk_en
func (r *RegisterPeripclken0Type) GetSpi2dmaclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldSpi2dmaclkenMask) != 0
}

// SetSpi2dmaclken reg_spi2_dma_clk_en
func (r *RegisterPeripclken0Type) SetSpi2dmaclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldSpi2dmaclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldSpi2dmaclkenMask)
	}
}

const (
	RegisterPeripclken0FieldUsbdeviceclkenShift = 23
	RegisterPeripclken0FieldUsbdeviceclkenMask  = 0x800000
)

// GetUsbdeviceclken reg_usb_device_clk_en
func (r *RegisterPeripclken0Type) GetUsbdeviceclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldUsbdeviceclkenMask) != 0
}

// SetUsbdeviceclken reg_usb_device_clk_en
func (r *RegisterPeripclken0Type) SetUsbdeviceclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldUsbdeviceclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldUsbdeviceclkenMask)
	}
}

const (
	RegisterPeripclken0FieldUartmemclkenShift = 24
	RegisterPeripclken0FieldUartmemclkenMask  = 0x1000000
)

// GetUartmemclken reg_uart_mem_clk_en
func (r *RegisterPeripclken0Type) GetUartmemclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldUartmemclkenMask) != 0
}

// SetUartmemclken reg_uart_mem_clk_en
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

// GetPwm2clken reg_pwm2_clk_en
func (r *RegisterPeripclken0Type) GetPwm2clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldPwm2clkenMask) != 0
}

// SetPwm2clken reg_pwm2_clk_en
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

// GetPwm3clken reg_pwm3_clk_en
func (r *RegisterPeripclken0Type) GetPwm3clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldPwm3clkenMask) != 0
}

// SetPwm3clken reg_pwm3_clk_en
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

// GetSpi3dmaclken reg_spi3_dma_clk_en
func (r *RegisterPeripclken0Type) GetSpi3dmaclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldSpi3dmaclkenMask) != 0
}

// SetSpi3dmaclken reg_spi3_dma_clk_en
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

// GetApbsaradcclken reg_apb_saradc_clk_en
func (r *RegisterPeripclken0Type) GetApbsaradcclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldApbsaradcclkenMask) != 0
}

// SetApbsaradcclken reg_apb_saradc_clk_en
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

// GetSystimerclken reg_systimer_clk_en
func (r *RegisterPeripclken0Type) GetSystimerclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldSystimerclkenMask) != 0
}

// SetSystimerclken reg_systimer_clk_en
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

// GetAdc2arbclken reg_adc2_arb_clk_en
func (r *RegisterPeripclken0Type) GetAdc2arbclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldAdc2arbclkenMask) != 0
}

// SetAdc2arbclken reg_adc2_arb_clk_en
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

// GetSpi4clken reg_spi4_clk_en
func (r *RegisterPeripclken0Type) GetSpi4clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldSpi4clkenMask) != 0
}

// SetSpi4clken reg_spi4_clk_en
func (r *RegisterPeripclken0Type) SetSpi4clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldSpi4clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldSpi4clkenMask)
	}
}

// RegisterPeripclken1Type peripheral clock gating register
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
	RegisterPeripclken1FieldCryptoaesclkenShift = 1
	RegisterPeripclken1FieldCryptoaesclkenMask  = 0x2
)

// GetCryptoaesclken reg_crypto_aes_clk_en
func (r *RegisterPeripclken1Type) GetCryptoaesclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken1FieldCryptoaesclkenMask) != 0
}

// SetCryptoaesclken reg_crypto_aes_clk_en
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

// GetCryptoshaclken reg_crypto_sha_clk_en
func (r *RegisterPeripclken1Type) GetCryptoshaclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken1FieldCryptoshaclkenMask) != 0
}

// SetCryptoshaclken reg_crypto_sha_clk_en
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

// GetCryptorsaclken reg_crypto_rsa_clk_en
func (r *RegisterPeripclken1Type) GetCryptorsaclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken1FieldCryptorsaclkenMask) != 0
}

// SetCryptorsaclken reg_crypto_rsa_clk_en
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

// GetCryptodsclken reg_crypto_ds_clk_en
func (r *RegisterPeripclken1Type) GetCryptodsclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken1FieldCryptodsclkenMask) != 0
}

// SetCryptodsclken reg_crypto_ds_clk_en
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

// GetCryptohmacclken reg_crypto_hmac_clk_en
func (r *RegisterPeripclken1Type) GetCryptohmacclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken1FieldCryptohmacclkenMask) != 0
}

// SetCryptohmacclken reg_crypto_hmac_clk_en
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

// GetDmaclken reg_dma_clk_en
func (r *RegisterPeripclken1Type) GetDmaclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken1FieldDmaclkenMask) != 0
}

// SetDmaclken reg_dma_clk_en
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

// GetSdiohostclken reg_sdio_host_clk_en
func (r *RegisterPeripclken1Type) GetSdiohostclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken1FieldSdiohostclkenMask) != 0
}

// SetSdiohostclken reg_sdio_host_clk_en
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

// GetLcdcamclken reg_lcd_cam_clk_en
func (r *RegisterPeripclken1Type) GetLcdcamclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken1FieldLcdcamclkenMask) != 0
}

// SetLcdcamclken reg_lcd_cam_clk_en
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

// GetUart2clken reg_uart2_clk_en
func (r *RegisterPeripclken1Type) GetUart2clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken1FieldUart2clkenMask) != 0
}

// SetUart2clken reg_uart2_clk_en
func (r *RegisterPeripclken1Type) SetUart2clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken1FieldUart2clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken1FieldUart2clkenMask)
	}
}

const (
	RegisterPeripclken1FieldTsensclkenShift = 10
	RegisterPeripclken1FieldTsensclkenMask  = 0x400
)

// GetTsensclken reg_tsens_clk_en
func (r *RegisterPeripclken1Type) GetTsensclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken1FieldTsensclkenMask) != 0
}

// SetTsensclken reg_tsens_clk_en
func (r *RegisterPeripclken1Type) SetTsensclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken1FieldTsensclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken1FieldTsensclkenMask)
	}
}

// RegisterPeriprsten0Type reserved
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

// GetTimersrst reg_timers_rst
func (r *RegisterPeriprsten0Type) GetTimersrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldTimersrstMask) != 0
}

// SetTimersrst reg_timers_rst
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

// GetSpi01rst reg_spi01_rst
func (r *RegisterPeriprsten0Type) GetSpi01rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldSpi01rstMask) != 0
}

// SetSpi01rst reg_spi01_rst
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

// GetUartrst reg_uart_rst
func (r *RegisterPeriprsten0Type) GetUartrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldUartrstMask) != 0
}

// SetUartrst reg_uart_rst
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

// GetWdgrst reg_wdg_rst
func (r *RegisterPeriprsten0Type) GetWdgrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldWdgrstMask) != 0
}

// SetWdgrst reg_wdg_rst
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

// GetI2s0rst reg_i2s0_rst
func (r *RegisterPeriprsten0Type) GetI2s0rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldI2s0rstMask) != 0
}

// SetI2s0rst reg_i2s0_rst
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

// GetUart1rst reg_uart1_rst
func (r *RegisterPeriprsten0Type) GetUart1rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldUart1rstMask) != 0
}

// SetUart1rst reg_uart1_rst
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

// GetSpi2rst reg_spi2_rst
func (r *RegisterPeriprsten0Type) GetSpi2rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldSpi2rstMask) != 0
}

// SetSpi2rst reg_spi2_rst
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

// GetI2cext0rst reg_ext0_rst
func (r *RegisterPeriprsten0Type) GetI2cext0rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldI2cext0rstMask) != 0
}

// SetI2cext0rst reg_ext0_rst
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

// GetUhci0rst reg_uhci0_rst
func (r *RegisterPeriprsten0Type) GetUhci0rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldUhci0rstMask) != 0
}

// SetUhci0rst reg_uhci0_rst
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

// GetRmtrst reg_rmt_rst
func (r *RegisterPeriprsten0Type) GetRmtrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldRmtrstMask) != 0
}

// SetRmtrst reg_rmt_rst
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

// GetPcntrst reg_pcnt_rst
func (r *RegisterPeriprsten0Type) GetPcntrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldPcntrstMask) != 0
}

// SetPcntrst reg_pcnt_rst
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

// GetLedcrst reg_ledc_rst
func (r *RegisterPeriprsten0Type) GetLedcrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldLedcrstMask) != 0
}

// SetLedcrst reg_ledc_rst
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

// GetUhci1rst reg_uhci1_rst
func (r *RegisterPeriprsten0Type) GetUhci1rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldUhci1rstMask) != 0
}

// SetUhci1rst reg_uhci1_rst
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

// GetTimergrouprst reg_timergroup_rst
func (r *RegisterPeriprsten0Type) GetTimergrouprst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldTimergrouprstMask) != 0
}

// SetTimergrouprst reg_timergroup_rst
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

// GetEfuserst reg_efuse_rst
func (r *RegisterPeriprsten0Type) GetEfuserst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldEfuserstMask) != 0
}

// SetEfuserst reg_efuse_rst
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

// GetTimergroup1rst reg_timergroup1_rst
func (r *RegisterPeriprsten0Type) GetTimergroup1rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldTimergroup1rstMask) != 0
}

// SetTimergroup1rst reg_timergroup1_rst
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

// GetSpi3rst reg_spi3_rst
func (r *RegisterPeriprsten0Type) GetSpi3rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldSpi3rstMask) != 0
}

// SetSpi3rst reg_spi3_rst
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

// GetPwm0rst reg_pwm0_rst
func (r *RegisterPeriprsten0Type) GetPwm0rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldPwm0rstMask) != 0
}

// SetPwm0rst reg_pwm0_rst
func (r *RegisterPeriprsten0Type) SetPwm0rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldPwm0rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldPwm0rstMask)
	}
}

const (
	RegisterPeriprsten0FieldExt1rstShift = 18
	RegisterPeriprsten0FieldExt1rstMask  = 0x40000
)

// GetExt1rst reg_ext1_rst
func (r *RegisterPeriprsten0Type) GetExt1rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldExt1rstMask) != 0
}

// SetExt1rst reg_ext1_rst
func (r *RegisterPeriprsten0Type) SetExt1rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldExt1rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldExt1rstMask)
	}
}

const (
	RegisterPeriprsten0FieldTwairstShift = 19
	RegisterPeriprsten0FieldTwairstMask  = 0x80000
)

// GetTwairst reg_can_rst
func (r *RegisterPeriprsten0Type) GetTwairst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldTwairstMask) != 0
}

// SetTwairst reg_can_rst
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

// GetPwm1rst reg_pwm1_rst
func (r *RegisterPeriprsten0Type) GetPwm1rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldPwm1rstMask) != 0
}

// SetPwm1rst reg_pwm1_rst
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

// GetI2s1rst reg_i2s1_rst
func (r *RegisterPeriprsten0Type) GetI2s1rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldI2s1rstMask) != 0
}

// SetI2s1rst reg_i2s1_rst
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

// GetSpi2dmarst reg_spi2_dma_rst
func (r *RegisterPeriprsten0Type) GetSpi2dmarst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldSpi2dmarstMask) != 0
}

// SetSpi2dmarst reg_spi2_dma_rst
func (r *RegisterPeriprsten0Type) SetSpi2dmarst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldSpi2dmarstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldSpi2dmarstMask)
	}
}

const (
	RegisterPeriprsten0FieldUsbdevicerstShift = 23
	RegisterPeriprsten0FieldUsbdevicerstMask  = 0x800000
)

// GetUsbdevicerst reg_usb_device_rst
func (r *RegisterPeriprsten0Type) GetUsbdevicerst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldUsbdevicerstMask) != 0
}

// SetUsbdevicerst reg_usb_device_rst
func (r *RegisterPeriprsten0Type) SetUsbdevicerst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldUsbdevicerstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldUsbdevicerstMask)
	}
}

const (
	RegisterPeriprsten0FieldUartmemrstShift = 24
	RegisterPeriprsten0FieldUartmemrstMask  = 0x1000000
)

// GetUartmemrst reg_uart_mem_rst
func (r *RegisterPeriprsten0Type) GetUartmemrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldUartmemrstMask) != 0
}

// SetUartmemrst reg_uart_mem_rst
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

// GetPwm2rst reg_pwm2_rst
func (r *RegisterPeriprsten0Type) GetPwm2rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldPwm2rstMask) != 0
}

// SetPwm2rst reg_pwm2_rst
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

// GetPwm3rst reg_pwm3_rst
func (r *RegisterPeriprsten0Type) GetPwm3rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldPwm3rstMask) != 0
}

// SetPwm3rst reg_pwm3_rst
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

// GetSpi3dmarst reg_spi3_dma_rst
func (r *RegisterPeriprsten0Type) GetSpi3dmarst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldSpi3dmarstMask) != 0
}

// SetSpi3dmarst reg_spi3_dma_rst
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

// GetApbsaradcrst reg_apb_saradc_rst
func (r *RegisterPeriprsten0Type) GetApbsaradcrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldApbsaradcrstMask) != 0
}

// SetApbsaradcrst reg_apb_saradc_rst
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

// GetSystimerrst reg_systimer_rst
func (r *RegisterPeriprsten0Type) GetSystimerrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldSystimerrstMask) != 0
}

// SetSystimerrst reg_systimer_rst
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

// GetAdc2arbrst reg_adc2_arb_rst
func (r *RegisterPeriprsten0Type) GetAdc2arbrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldAdc2arbrstMask) != 0
}

// SetAdc2arbrst reg_adc2_arb_rst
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

// GetSpi4rst reg_spi4_rst
func (r *RegisterPeriprsten0Type) GetSpi4rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldSpi4rstMask) != 0
}

// SetSpi4rst reg_spi4_rst
func (r *RegisterPeriprsten0Type) SetSpi4rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldSpi4rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldSpi4rstMask)
	}
}

// RegisterPeriprsten1Type peripheral reset register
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
	RegisterPeriprsten1FieldCryptoaesrstShift = 1
	RegisterPeriprsten1FieldCryptoaesrstMask  = 0x2
)

// GetCryptoaesrst reg_crypto_aes_rst
func (r *RegisterPeriprsten1Type) GetCryptoaesrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten1FieldCryptoaesrstMask) != 0
}

// SetCryptoaesrst reg_crypto_aes_rst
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

// GetCryptosharst reg_crypto_sha_rst
func (r *RegisterPeriprsten1Type) GetCryptosharst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten1FieldCryptosharstMask) != 0
}

// SetCryptosharst reg_crypto_sha_rst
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

// GetCryptorsarst reg_crypto_rsa_rst
func (r *RegisterPeriprsten1Type) GetCryptorsarst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten1FieldCryptorsarstMask) != 0
}

// SetCryptorsarst reg_crypto_rsa_rst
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

// GetCryptodsrst reg_crypto_ds_rst
func (r *RegisterPeriprsten1Type) GetCryptodsrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten1FieldCryptodsrstMask) != 0
}

// SetCryptodsrst reg_crypto_ds_rst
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

// GetCryptohmacrst reg_crypto_hmac_rst
func (r *RegisterPeriprsten1Type) GetCryptohmacrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten1FieldCryptohmacrstMask) != 0
}

// SetCryptohmacrst reg_crypto_hmac_rst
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

// GetDmarst reg_dma_rst
func (r *RegisterPeriprsten1Type) GetDmarst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten1FieldDmarstMask) != 0
}

// SetDmarst reg_dma_rst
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

// GetSdiohostrst reg_sdio_host_rst
func (r *RegisterPeriprsten1Type) GetSdiohostrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten1FieldSdiohostrstMask) != 0
}

// SetSdiohostrst reg_sdio_host_rst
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

// GetLcdcamrst reg_lcd_cam_rst
func (r *RegisterPeriprsten1Type) GetLcdcamrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten1FieldLcdcamrstMask) != 0
}

// SetLcdcamrst reg_lcd_cam_rst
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

// GetUart2rst reg_uart2_rst
func (r *RegisterPeriprsten1Type) GetUart2rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten1FieldUart2rstMask) != 0
}

// SetUart2rst reg_uart2_rst
func (r *RegisterPeriprsten1Type) SetUart2rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten1FieldUart2rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten1FieldUart2rstMask)
	}
}

const (
	RegisterPeriprsten1FieldTsensrstShift = 10
	RegisterPeriprsten1FieldTsensrstMask  = 0x400
)

// GetTsensrst reg_tsens_rst
func (r *RegisterPeriprsten1Type) GetTsensrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten1FieldTsensrstMask) != 0
}

// SetTsensrst reg_tsens_rst
func (r *RegisterPeriprsten1Type) SetTsensrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten1FieldTsensrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten1FieldTsensrstMask)
	}
}

// RegisterBtlpckdivintType clock config register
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

// GetBtlpckdivnum reg_bt_lpck_div_num
func (r *RegisterBtlpckdivintType) GetBtlpckdivnum() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBtlpckdivintFieldBtlpckdivnumMask) >> RegisterBtlpckdivintFieldBtlpckdivnumShift)
}

// SetBtlpckdivnum reg_bt_lpck_div_num
func (r *RegisterBtlpckdivintType) SetBtlpckdivnum(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBtlpckdivintFieldBtlpckdivnumMask)|(uint32(value)<<RegisterBtlpckdivintFieldBtlpckdivnumShift))
}

// RegisterBtlpckdivfracType clock config register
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

// GetBtlpckdivb reg_bt_lpck_div_b
func (r *RegisterBtlpckdivfracType) GetBtlpckdivb() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBtlpckdivfracFieldBtlpckdivbMask) >> RegisterBtlpckdivfracFieldBtlpckdivbShift)
}

// SetBtlpckdivb reg_bt_lpck_div_b
func (r *RegisterBtlpckdivfracType) SetBtlpckdivb(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBtlpckdivfracFieldBtlpckdivbMask)|(uint32(value)<<RegisterBtlpckdivfracFieldBtlpckdivbShift))
}

const (
	RegisterBtlpckdivfracFieldBtlpckdivaShift = 12
	RegisterBtlpckdivfracFieldBtlpckdivaMask  = 0xfff000
)

// GetBtlpckdiva reg_bt_lpck_div_a
func (r *RegisterBtlpckdivfracType) GetBtlpckdiva() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBtlpckdivfracFieldBtlpckdivaMask) >> RegisterBtlpckdivfracFieldBtlpckdivaShift)
}

// SetBtlpckdiva reg_bt_lpck_div_a
func (r *RegisterBtlpckdivfracType) SetBtlpckdiva(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBtlpckdivfracFieldBtlpckdivaMask)|(uint32(value)<<RegisterBtlpckdivfracFieldBtlpckdivaShift))
}

const (
	RegisterBtlpckdivfracFieldLpclkselrtcslowShift = 24
	RegisterBtlpckdivfracFieldLpclkselrtcslowMask  = 0x1000000
)

// GetLpclkselrtcslow reg_lpclk_sel_rtc_slow
func (r *RegisterBtlpckdivfracType) GetLpclkselrtcslow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBtlpckdivfracFieldLpclkselrtcslowMask) != 0
}

// SetLpclkselrtcslow reg_lpclk_sel_rtc_slow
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

// GetLpclksel8m reg_lpclk_sel_8m
func (r *RegisterBtlpckdivfracType) GetLpclksel8m() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBtlpckdivfracFieldLpclksel8mMask) != 0
}

// SetLpclksel8m reg_lpclk_sel_8m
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

// GetLpclkselxtal reg_lpclk_sel_xtal
func (r *RegisterBtlpckdivfracType) GetLpclkselxtal() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBtlpckdivfracFieldLpclkselxtalMask) != 0
}

// SetLpclkselxtal reg_lpclk_sel_xtal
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

// GetLpclkselxtal32k reg_lpclk_sel_xtal32k
func (r *RegisterBtlpckdivfracType) GetLpclkselxtal32k() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBtlpckdivfracFieldLpclkselxtal32kMask) != 0
}

// SetLpclkselxtal32k reg_lpclk_sel_xtal32k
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

// GetLpclkrtcen reg_lpclk_rtc_en
func (r *RegisterBtlpckdivfracType) GetLpclkrtcen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBtlpckdivfracFieldLpclkrtcenMask) != 0
}

// SetLpclkrtcen reg_lpclk_rtc_en
func (r *RegisterBtlpckdivfracType) SetLpclkrtcen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBtlpckdivfracFieldLpclkrtcenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBtlpckdivfracFieldLpclkrtcenMask)
	}
}

// RegisterCpuintrfromcpu0Type interrupt generate register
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

// GetCpuintrfromcpu0 reg_cpu_intr_from_cpu_0
func (r *RegisterCpuintrfromcpu0Type) GetCpuintrfromcpu0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpuintrfromcpu0FieldCpuintrfromcpu0Mask) != 0
}

// SetCpuintrfromcpu0 reg_cpu_intr_from_cpu_0
func (r *RegisterCpuintrfromcpu0Type) SetCpuintrfromcpu0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpuintrfromcpu0FieldCpuintrfromcpu0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpuintrfromcpu0FieldCpuintrfromcpu0Mask)
	}
}

// RegisterCpuintrfromcpu1Type interrupt generate register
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

// GetCpuintrfromcpu1 reg_cpu_intr_from_cpu_1
func (r *RegisterCpuintrfromcpu1Type) GetCpuintrfromcpu1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpuintrfromcpu1FieldCpuintrfromcpu1Mask) != 0
}

// SetCpuintrfromcpu1 reg_cpu_intr_from_cpu_1
func (r *RegisterCpuintrfromcpu1Type) SetCpuintrfromcpu1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpuintrfromcpu1FieldCpuintrfromcpu1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpuintrfromcpu1FieldCpuintrfromcpu1Mask)
	}
}

// RegisterCpuintrfromcpu2Type interrupt generate register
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

// GetCpuintrfromcpu2 reg_cpu_intr_from_cpu_2
func (r *RegisterCpuintrfromcpu2Type) GetCpuintrfromcpu2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpuintrfromcpu2FieldCpuintrfromcpu2Mask) != 0
}

// SetCpuintrfromcpu2 reg_cpu_intr_from_cpu_2
func (r *RegisterCpuintrfromcpu2Type) SetCpuintrfromcpu2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpuintrfromcpu2FieldCpuintrfromcpu2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpuintrfromcpu2FieldCpuintrfromcpu2Mask)
	}
}

// RegisterCpuintrfromcpu3Type interrupt generate register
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

// GetCpuintrfromcpu3 reg_cpu_intr_from_cpu_3
func (r *RegisterCpuintrfromcpu3Type) GetCpuintrfromcpu3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpuintrfromcpu3FieldCpuintrfromcpu3Mask) != 0
}

// SetCpuintrfromcpu3 reg_cpu_intr_from_cpu_3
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

// GetRsamempd reg_rsa_mem_pd
func (r *RegisterRsapdctrlType) GetRsamempd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRsapdctrlFieldRsamempdMask) != 0
}

// SetRsamempd reg_rsa_mem_pd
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

// GetRsamemforcepu reg_rsa_mem_force_pu
func (r *RegisterRsapdctrlType) GetRsamemforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRsapdctrlFieldRsamemforcepuMask) != 0
}

// SetRsamemforcepu reg_rsa_mem_force_pu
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

// GetRsamemforcepd reg_rsa_mem_force_pd
func (r *RegisterRsapdctrlType) GetRsamemforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRsapdctrlFieldRsamemforcepdMask) != 0
}

// SetRsamemforcepd reg_rsa_mem_force_pd
func (r *RegisterRsapdctrlType) SetRsamemforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRsapdctrlFieldRsamemforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRsapdctrlFieldRsamemforcepdMask)
	}
}

// RegisterEdmactrlType EDMA clock and reset register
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

// GetEdmaclkon reg_edma_clk_on
func (r *RegisterEdmactrlType) GetEdmaclkon() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEdmactrlFieldEdmaclkonMask) != 0
}

// SetEdmaclkon reg_edma_clk_on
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

// GetEdmareset reg_edma_reset
func (r *RegisterEdmactrlType) GetEdmareset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEdmactrlFieldEdmaresetMask) != 0
}

// SetEdmareset reg_edma_reset
func (r *RegisterEdmactrlType) SetEdmareset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEdmactrlFieldEdmaresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEdmactrlFieldEdmaresetMask)
	}
}

// RegisterCachecontrolType cache control register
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

// GetIcacheclkon reg_icache_clk_on
func (r *RegisterCachecontrolType) GetIcacheclkon() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachecontrolFieldIcacheclkonMask) != 0
}

// SetIcacheclkon reg_icache_clk_on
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

// GetIcachereset reg_icache_reset
func (r *RegisterCachecontrolType) GetIcachereset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachecontrolFieldIcacheresetMask) != 0
}

// SetIcachereset reg_icache_reset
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

// GetDcacheclkon reg_dcache_clk_on
func (r *RegisterCachecontrolType) GetDcacheclkon() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachecontrolFieldDcacheclkonMask) != 0
}

// SetDcacheclkon reg_dcache_clk_on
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

// GetDcachereset reg_dcache_reset
func (r *RegisterCachecontrolType) GetDcachereset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachecontrolFieldDcacheresetMask) != 0
}

// SetDcachereset reg_dcache_reset
func (r *RegisterCachecontrolType) SetDcachereset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachecontrolFieldDcacheresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachecontrolFieldDcacheresetMask)
	}
}

// RegisterExternaldeviceencryptdecryptcontrolType SYSTEM_EXTERNAL_DEVICE_ENCRYPT_DECRYPT_CONTROL_REG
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

// GetEnablespimanualencrypt reg_enable_spi_manual_encrypt
func (r *RegisterExternaldeviceencryptdecryptcontrolType) GetEnablespimanualencrypt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExternaldeviceencryptdecryptcontrolFieldEnablespimanualencryptMask) != 0
}

// SetEnablespimanualencrypt reg_enable_spi_manual_encrypt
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

// GetEnabledownloaddbencrypt reg_enable_download_db_encrypt
func (r *RegisterExternaldeviceencryptdecryptcontrolType) GetEnabledownloaddbencrypt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExternaldeviceencryptdecryptcontrolFieldEnabledownloaddbencryptMask) != 0
}

// SetEnabledownloaddbencrypt reg_enable_download_db_encrypt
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

// GetEnabledownloadg0cbdecrypt reg_enable_download_g0cb_decrypt
func (r *RegisterExternaldeviceencryptdecryptcontrolType) GetEnabledownloadg0cbdecrypt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExternaldeviceencryptdecryptcontrolFieldEnabledownloadg0cbdecryptMask) != 0
}

// SetEnabledownloadg0cbdecrypt reg_enable_download_g0cb_decrypt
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

// GetEnabledownloadmanualencrypt reg_enable_download_manual_encrypt
func (r *RegisterExternaldeviceencryptdecryptcontrolType) GetEnabledownloadmanualencrypt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExternaldeviceencryptdecryptcontrolFieldEnabledownloadmanualencryptMask) != 0
}

// SetEnabledownloadmanualencrypt reg_enable_download_manual_encrypt
func (r *RegisterExternaldeviceencryptdecryptcontrolType) SetEnabledownloadmanualencrypt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExternaldeviceencryptdecryptcontrolFieldEnabledownloadmanualencryptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExternaldeviceencryptdecryptcontrolFieldEnabledownloadmanualencryptMask)
	}
}

// RegisterRtcfastmemconfigType fast memory config register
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

// GetRtcmemcrcstart reg_rtc_mem_crc_start
func (r *RegisterRtcfastmemconfigType) GetRtcmemcrcstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcfastmemconfigFieldRtcmemcrcstartMask) != 0
}

// SetRtcmemcrcstart reg_rtc_mem_crc_start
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

// GetRtcmemcrcaddr reg_rtc_mem_crc_addr
func (r *RegisterRtcfastmemconfigType) GetRtcmemcrcaddr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRtcfastmemconfigFieldRtcmemcrcaddrMask) >> RegisterRtcfastmemconfigFieldRtcmemcrcaddrShift)
}

// SetRtcmemcrcaddr reg_rtc_mem_crc_addr
func (r *RegisterRtcfastmemconfigType) SetRtcmemcrcaddr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtcfastmemconfigFieldRtcmemcrcaddrMask)|(uint32(value)<<RegisterRtcfastmemconfigFieldRtcmemcrcaddrShift))
}

const (
	RegisterRtcfastmemconfigFieldRtcmemcrclenShift = 20
	RegisterRtcfastmemconfigFieldRtcmemcrclenMask  = 0x7ff00000
)

// GetRtcmemcrclen reg_rtc_mem_crc_len
func (r *RegisterRtcfastmemconfigType) GetRtcmemcrclen() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRtcfastmemconfigFieldRtcmemcrclenMask) >> RegisterRtcfastmemconfigFieldRtcmemcrclenShift)
}

// SetRtcmemcrclen reg_rtc_mem_crc_len
func (r *RegisterRtcfastmemconfigType) SetRtcmemcrclen(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtcfastmemconfigFieldRtcmemcrclenMask)|(uint32(value)<<RegisterRtcfastmemconfigFieldRtcmemcrclenShift))
}

const (
	RegisterRtcfastmemconfigFieldRtcmemcrcfinishShift = 31
	RegisterRtcfastmemconfigFieldRtcmemcrcfinishMask  = 0x80000000
)

// GetRtcmemcrcfinish reg_rtc_mem_crc_finish
func (r *RegisterRtcfastmemconfigType) GetRtcmemcrcfinish() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcfastmemconfigFieldRtcmemcrcfinishMask) != 0
}

// RegisterRtcfastmemcrcType reserved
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

// GetRtcmemcrcres reg_rtc_mem_crc_res
func (r *RegisterRtcfastmemcrcType) GetRtcmemcrcres() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRtcfastmemcrcFieldRtcmemcrcresMask) >> RegisterRtcfastmemcrcFieldRtcmemcrcresShift)
}

// RegisterRedundantecoctrlType eco register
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

// GetRedundantecodrive reg_redundant_eco_drive
func (r *RegisterRedundantecoctrlType) GetRedundantecodrive() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRedundantecoctrlFieldRedundantecodriveMask) != 0
}

// SetRedundantecodrive reg_redundant_eco_drive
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

// GetRedundantecoresult reg_redundant_eco_result
func (r *RegisterRedundantecoctrlType) GetRedundantecoresult() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRedundantecoctrlFieldRedundantecoresultMask) != 0
}

// RegisterClockgateType clock gating register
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

// GetClken reg_clk_en
func (r *RegisterClockgateType) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClockgateFieldClkenMask) != 0
}

// SetClken reg_clk_en
func (r *RegisterClockgateType) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClockgateFieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClockgateFieldClkenMask)
	}
}

// RegisterSysclkconfType system clock config register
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

// GetPredivcnt reg_pre_div_cnt
func (r *RegisterSysclkconfType) GetPredivcnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSysclkconfFieldPredivcntMask) >> RegisterSysclkconfFieldPredivcntShift)
}

// SetPredivcnt reg_pre_div_cnt
func (r *RegisterSysclkconfType) SetPredivcnt(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSysclkconfFieldPredivcntMask)|(uint32(value)<<RegisterSysclkconfFieldPredivcntShift))
}

const (
	RegisterSysclkconfFieldSocclkselShift = 10
	RegisterSysclkconfFieldSocclkselMask  = 0xc00
)

// GetSocclksel reg_soc_clk_sel
func (r *RegisterSysclkconfType) GetSocclksel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSysclkconfFieldSocclkselMask) >> RegisterSysclkconfFieldSocclkselShift)
}

// SetSocclksel reg_soc_clk_sel
func (r *RegisterSysclkconfType) SetSocclksel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSysclkconfFieldSocclkselMask)|(uint32(value)<<RegisterSysclkconfFieldSocclkselShift))
}

const (
	RegisterSysclkconfFieldClkxtalfreqShift = 12
	RegisterSysclkconfFieldClkxtalfreqMask  = 0x7f000
)

// GetClkxtalfreq reg_clk_xtal_freq
func (r *RegisterSysclkconfType) GetClkxtalfreq() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSysclkconfFieldClkxtalfreqMask) >> RegisterSysclkconfFieldClkxtalfreqShift)
}

const (
	RegisterSysclkconfFieldClkdivenShift = 19
	RegisterSysclkconfFieldClkdivenMask  = 0x80000
)

// GetClkdiven reg_clk_div_en
func (r *RegisterSysclkconfType) GetClkdiven() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSysclkconfFieldClkdivenMask) != 0
}

// RegisterMempvtType mem pvt register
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

// GetMempathlen reg_mem_path_len
func (r *RegisterMempvtType) GetMempathlen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMempvtFieldMempathlenMask) >> RegisterMempvtFieldMempathlenShift)
}

// SetMempathlen reg_mem_path_len
func (r *RegisterMempvtType) SetMempathlen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMempvtFieldMempathlenMask)|(uint32(value)<<RegisterMempvtFieldMempathlenShift))
}

const (
	RegisterMempvtFieldMemerrcntclrShift = 4
	RegisterMempvtFieldMemerrcntclrMask  = 0x10
)

// SetMemerrcntclr reg_mem_err_cnt_clr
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

// GetMonitoren reg_mem_pvt_monitor_en
func (r *RegisterMempvtType) GetMonitoren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMempvtFieldMonitorenMask) != 0
}

// SetMonitoren reg_mem_pvt_monitor_en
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

// GetMemtimingerrcnt reg_mem_timing_err_cnt
func (r *RegisterMempvtType) GetMemtimingerrcnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterMempvtFieldMemtimingerrcntMask) >> RegisterMempvtFieldMemtimingerrcntShift)
}

const (
	RegisterMempvtFieldMemvtselShift = 22
	RegisterMempvtFieldMemvtselMask  = 0xc00000
)

// GetMemvtsel reg_mem_vt_sel
func (r *RegisterMempvtType) GetMemvtsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMempvtFieldMemvtselMask) >> RegisterMempvtFieldMemvtselShift)
}

// SetMemvtsel reg_mem_vt_sel
func (r *RegisterMempvtType) SetMemvtsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMempvtFieldMemvtselMask)|(uint32(value)<<RegisterMempvtFieldMemvtselShift))
}

// RegisterCombpvtlvtconfType mem pvt register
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

// GetCombpathlenlvt reg_comb_path_len_lvt
func (r *RegisterCombpvtlvtconfType) GetCombpathlenlvt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCombpvtlvtconfFieldCombpathlenlvtMask) >> RegisterCombpvtlvtconfFieldCombpathlenlvtShift)
}

// SetCombpathlenlvt reg_comb_path_len_lvt
func (r *RegisterCombpvtlvtconfType) SetCombpathlenlvt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCombpvtlvtconfFieldCombpathlenlvtMask)|(uint32(value)<<RegisterCombpvtlvtconfFieldCombpathlenlvtShift))
}

const (
	RegisterCombpvtlvtconfFieldComberrcntclrlvtShift = 5
	RegisterCombpvtlvtconfFieldComberrcntclrlvtMask  = 0x20
)

// SetComberrcntclrlvt reg_comb_err_cnt_clr_lvt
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

// GetCombpvtmonitorenlvt reg_comb_pvt_monitor_en_lvt
func (r *RegisterCombpvtlvtconfType) GetCombpvtmonitorenlvt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCombpvtlvtconfFieldCombpvtmonitorenlvtMask) != 0
}

// SetCombpvtmonitorenlvt reg_comb_pvt_monitor_en_lvt
func (r *RegisterCombpvtlvtconfType) SetCombpvtmonitorenlvt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCombpvtlvtconfFieldCombpvtmonitorenlvtMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCombpvtlvtconfFieldCombpvtmonitorenlvtMask)
	}
}

// RegisterCombpvtnvtconfType mem pvt register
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

// GetCombpathlennvt reg_comb_path_len_nvt
func (r *RegisterCombpvtnvtconfType) GetCombpathlennvt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCombpvtnvtconfFieldCombpathlennvtMask) >> RegisterCombpvtnvtconfFieldCombpathlennvtShift)
}

// SetCombpathlennvt reg_comb_path_len_nvt
func (r *RegisterCombpvtnvtconfType) SetCombpathlennvt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCombpvtnvtconfFieldCombpathlennvtMask)|(uint32(value)<<RegisterCombpvtnvtconfFieldCombpathlennvtShift))
}

const (
	RegisterCombpvtnvtconfFieldComberrcntclrnvtShift = 5
	RegisterCombpvtnvtconfFieldComberrcntclrnvtMask  = 0x20
)

// SetComberrcntclrnvt reg_comb_err_cnt_clr_nvt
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

// GetCombpvtmonitorennvt reg_comb_pvt_monitor_en_nvt
func (r *RegisterCombpvtnvtconfType) GetCombpvtmonitorennvt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCombpvtnvtconfFieldCombpvtmonitorennvtMask) != 0
}

// SetCombpvtmonitorennvt reg_comb_pvt_monitor_en_nvt
func (r *RegisterCombpvtnvtconfType) SetCombpvtmonitorennvt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCombpvtnvtconfFieldCombpvtmonitorennvtMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCombpvtnvtconfFieldCombpvtmonitorennvtMask)
	}
}

// RegisterCombpvthvtconfType mem pvt register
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

// GetCombpathlenhvt reg_comb_path_len_hvt
func (r *RegisterCombpvthvtconfType) GetCombpathlenhvt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCombpvthvtconfFieldCombpathlenhvtMask) >> RegisterCombpvthvtconfFieldCombpathlenhvtShift)
}

// SetCombpathlenhvt reg_comb_path_len_hvt
func (r *RegisterCombpvthvtconfType) SetCombpathlenhvt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCombpvthvtconfFieldCombpathlenhvtMask)|(uint32(value)<<RegisterCombpvthvtconfFieldCombpathlenhvtShift))
}

const (
	RegisterCombpvthvtconfFieldComberrcntclrhvtShift = 5
	RegisterCombpvthvtconfFieldComberrcntclrhvtMask  = 0x20
)

// SetComberrcntclrhvt reg_comb_err_cnt_clr_hvt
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

// GetCombpvtmonitorenhvt reg_comb_pvt_monitor_en_hvt
func (r *RegisterCombpvthvtconfType) GetCombpvtmonitorenhvt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCombpvthvtconfFieldCombpvtmonitorenhvtMask) != 0
}

// SetCombpvtmonitorenhvt reg_comb_pvt_monitor_en_hvt
func (r *RegisterCombpvthvtconfType) SetCombpvtmonitorenhvt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCombpvthvtconfFieldCombpvtmonitorenhvtMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCombpvthvtconfFieldCombpvtmonitorenhvtMask)
	}
}

// RegisterCombpvterrlvtsite0Type mem pvt register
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

// GetCombtimingerrcntlvtsite0 reg_comb_timing_err_cnt_lvt_site0
func (r *RegisterCombpvterrlvtsite0Type) GetCombtimingerrcntlvtsite0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCombpvterrlvtsite0FieldCombtimingerrcntlvtsite0Mask) >> RegisterCombpvterrlvtsite0FieldCombtimingerrcntlvtsite0Shift)
}

// RegisterCombpvterrnvtsite0Type mem pvt register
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

// GetCombtimingerrcntnvtsite0 reg_comb_timing_err_cnt_nvt_site0
func (r *RegisterCombpvterrnvtsite0Type) GetCombtimingerrcntnvtsite0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCombpvterrnvtsite0FieldCombtimingerrcntnvtsite0Mask) >> RegisterCombpvterrnvtsite0FieldCombtimingerrcntnvtsite0Shift)
}

// RegisterCombpvterrhvtsite0Type mem pvt register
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

// GetCombtimingerrcnthvtsite0 reg_comb_timing_err_cnt_hvt_site0
func (r *RegisterCombpvterrhvtsite0Type) GetCombtimingerrcnthvtsite0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCombpvterrhvtsite0FieldCombtimingerrcnthvtsite0Mask) >> RegisterCombpvterrhvtsite0FieldCombtimingerrcnthvtsite0Shift)
}

// RegisterCombpvterrlvtsite1Type mem pvt register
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

// GetCombtimingerrcntlvtsite1 reg_comb_timing_err_cnt_lvt_site1
func (r *RegisterCombpvterrlvtsite1Type) GetCombtimingerrcntlvtsite1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCombpvterrlvtsite1FieldCombtimingerrcntlvtsite1Mask) >> RegisterCombpvterrlvtsite1FieldCombtimingerrcntlvtsite1Shift)
}

// RegisterCombpvterrnvtsite1Type mem pvt register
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

// GetCombtimingerrcntnvtsite1 reg_comb_timing_err_cnt_nvt_site1
func (r *RegisterCombpvterrnvtsite1Type) GetCombtimingerrcntnvtsite1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCombpvterrnvtsite1FieldCombtimingerrcntnvtsite1Mask) >> RegisterCombpvterrnvtsite1FieldCombtimingerrcntnvtsite1Shift)
}

// RegisterCombpvterrhvtsite1Type mem pvt register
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

// GetCombtimingerrcnthvtsite1 reg_comb_timing_err_cnt_hvt_site1
func (r *RegisterCombpvterrhvtsite1Type) GetCombtimingerrcnthvtsite1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCombpvterrhvtsite1FieldCombtimingerrcnthvtsite1Mask) >> RegisterCombpvterrhvtsite1FieldCombtimingerrcnthvtsite1Shift)
}

// RegisterCombpvterrlvtsite2Type mem pvt register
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

// GetCombtimingerrcntlvtsite2 reg_comb_timing_err_cnt_lvt_site2
func (r *RegisterCombpvterrlvtsite2Type) GetCombtimingerrcntlvtsite2() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCombpvterrlvtsite2FieldCombtimingerrcntlvtsite2Mask) >> RegisterCombpvterrlvtsite2FieldCombtimingerrcntlvtsite2Shift)
}

// RegisterCombpvterrnvtsite2Type mem pvt register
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

// GetCombtimingerrcntnvtsite2 reg_comb_timing_err_cnt_nvt_site2
func (r *RegisterCombpvterrnvtsite2Type) GetCombtimingerrcntnvtsite2() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCombpvterrnvtsite2FieldCombtimingerrcntnvtsite2Mask) >> RegisterCombpvterrnvtsite2FieldCombtimingerrcntnvtsite2Shift)
}

// RegisterCombpvterrhvtsite2Type mem pvt register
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

// GetCombtimingerrcnthvtsite2 reg_comb_timing_err_cnt_hvt_site2
func (r *RegisterCombpvterrhvtsite2Type) GetCombtimingerrcnthvtsite2() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCombpvterrhvtsite2FieldCombtimingerrcnthvtsite2Mask) >> RegisterCombpvterrhvtsite2FieldCombtimingerrcnthvtsite2Shift)
}

// RegisterCombpvterrlvtsite3Type mem pvt register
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

// GetCombtimingerrcntlvtsite3 reg_comb_timing_err_cnt_lvt_site3
func (r *RegisterCombpvterrlvtsite3Type) GetCombtimingerrcntlvtsite3() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCombpvterrlvtsite3FieldCombtimingerrcntlvtsite3Mask) >> RegisterCombpvterrlvtsite3FieldCombtimingerrcntlvtsite3Shift)
}

// RegisterCombpvterrnvtsite3Type mem pvt register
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

// GetCombtimingerrcntnvtsite3 reg_comb_timing_err_cnt_nvt_site3
func (r *RegisterCombpvterrnvtsite3Type) GetCombtimingerrcntnvtsite3() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCombpvterrnvtsite3FieldCombtimingerrcntnvtsite3Mask) >> RegisterCombpvterrnvtsite3FieldCombtimingerrcntnvtsite3Shift)
}

// RegisterCombpvterrhvtsite3Type mem pvt register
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

// GetCombtimingerrcnthvtsite3 reg_comb_timing_err_cnt_hvt_site3
func (r *RegisterCombpvterrhvtsite3Type) GetCombtimingerrcnthvtsite3() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCombpvterrhvtsite3FieldCombtimingerrcnthvtsite3Mask) >> RegisterCombpvterrhvtsite3FieldCombtimingerrcnthvtsite3Shift)
}

// RegisterSystemregdateType Version register
type RegisterSystemregdateType uint32

func (r *RegisterSystemregdateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSystemregdateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSystemregdateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSystemregdateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSystemregdateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSystemregdateFieldSystemregdateShift = 0
	RegisterSystemregdateFieldSystemregdateMask  = 0xfffffff
)

// GetSystemregdate reg_system_reg_date
func (r *RegisterSystemregdateType) GetSystemregdate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSystemregdateFieldSystemregdateMask) >> RegisterSystemregdateFieldSystemregdateShift)
}

// SetSystemregdate reg_system_reg_date
func (r *RegisterSystemregdateType) SetSystemregdate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSystemregdateFieldSystemregdateMask)|(uint32(value)<<RegisterSystemregdateFieldSystemregdateShift))
}
