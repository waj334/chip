//go:build stm32h7 && cortexm7

package hal

// The clock tree is programmed by the Cortex-M7 image only. A Cortex-M4 image
// gets the stub in clocks_cpu2.go.

import (
	"pkg.si-go.dev/chip/arm/cortexm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7/reg/flash"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7/reg/pwr"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7/reg/rcc"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7/reg/syscfg"
)

// CoreFrequencyHz returns the clock of the core running this image: CPU1
// (sys_d1cpre_ck) on the Cortex-M7.
func CoreFrequencyHz() uint64 { return Cpu1FrequencyHz }

// EnableAHB1Clock enables peripheral clocks in RCC_AHB1ENR for CPU1.
func EnableAHB1Clock(mask uint32) {
	rcc.Rcc.Ahb1enr.StoreBits(mask)
	_ = rcc.Rcc.Ahb1enr.Load()
}

// DisableAHB1Clock disables peripheral clocks in RCC_AHB1ENR for CPU1.
func DisableAHB1Clock(mask uint32) {
	rcc.Rcc.Ahb1enr.ClearBits(mask)
	_ = rcc.Rcc.Ahb1enr.Load()
}

// EnableAHB4Clock enables peripheral clocks in RCC_AHB4ENR for CPU1.
func EnableAHB4Clock(mask uint32) {
	rcc.Rcc.Ahb4enr.StoreBits(mask)
	_ = rcc.Rcc.Ahb4enr.Load()
}

// DisableAHB4Clock disables peripheral clocks in RCC_AHB4ENR for CPU1.
func DisableAHB4Clock(mask uint32) {
	rcc.Rcc.Ahb4enr.ClearBits(mask)
	_ = rcc.Rcc.Ahb4enr.Load()
}

// EnableAPB1LClock enables peripheral clocks in RCC_APB1LENR for CPU1.
func EnableAPB1LClock(mask uint32) {
	rcc.Rcc.Apb1lenr.StoreBits(mask)
	_ = rcc.Rcc.Apb1lenr.Load()
}

// DisableAPB1LClock disables peripheral clocks in RCC_APB1LENR for CPU1.
func DisableAPB1LClock(mask uint32) {
	rcc.Rcc.Apb1lenr.ClearBits(mask)
	_ = rcc.Rcc.Apb1lenr.Load()
}

// ConfigureClocks programs the chip's clock tree to the default configuration.
// It reads only constants and writes only to hardware registers. Safe to call
// from preinit because no global state is touched.
//
// Boards that need different settings replace this entirely with their own
// version (typically by providing their own preinit that does not call
// hal.ConfigureClocks).
func ConfigureClocks() {
	state := cortexm.DisableInterrupts()

	// Revision Y has no VOS0 overdrive and runs PLL1 at 800 MHz (400 MHz
	// CPU) in VOS1; revision V runs 960 MHz (480 MHz CPU) in VOS0.
	revY := isRevisionY()

	// VOS0 (480 MHz) is reachable only from VOS1.
	if pwr.Pwr.D3cr.GetVos() != pwr.RegisterD3crFieldVosEnumScale1 {
		pwr.Pwr.D3cr.SetVos(pwr.RegisterD3crFieldVosEnumScale1)
	}
	// LDO supply. On the STM32H7x7 this clears SDEN; on the STM32H7x3 the
	// same bit is SCUEN, and clearing it locks the LDO configuration.
	pwr.Pwr.Cr3.SetSden(false)

	rcc.Rcc.Apb4enr.SetSyscfgen(true)
	if !revY {
		syscfg.Syscfg.Pwrcr.SetOden(true)
	}
	for !pwr.Pwr.D3cr.GetVosrdy() {
	}

	if DefaultEnableRc48 {
		rcc.Rcc.Cr.SetRc48on(true)
		for !rcc.Rcc.Cr.GetRc48rdy() {
		}
	}
	if DefaultEnableHse {
		rcc.Rcc.Cr.SetHseon(true)
		for !rcc.Rcc.Cr.GetHserdy() {
		}
	}
	if DefaultEnableLse {
		// RCC_BDCR is write-protected until PWR_CR1.DBP is set; without it
		// the LSEON write is ignored. Then wait for the crystal, not LSEON.
		pwr.Pwr.Cr1.SetDbp(true)
		for !pwr.Pwr.Cr1.GetDbp() {
		}
		rcc.Rcc.Bdcr.SetLseon(true)
		for !rcc.Rcc.Bdcr.GetLserdy() {
		}
	}

	// RTC source mux.
	rcc.Rcc.Cfgr.SetRtcpre(uint8(DefaultDivRtcHse))
	switch DefaultRtcClockSource {
	case ClockSourceLse:
		rcc.Rcc.Bdcr.SetRtcsrc(1)
	case ClockSourceLsi:
		rcc.Rcc.Bdcr.SetRtcsrc(2)
	case ClockSourceHseRtc:
		rcc.Rcc.Bdcr.SetRtcsrc(3)
	}

	// PLL source mux.
	switch DefaultPllSource {
	case ClockSourceHse:
		rcc.Rcc.Pllckselr.SetPllsrc(rcc.RegisterPllckselrFieldPllsrcEnumHse)
	case ClockSourceHsi:
		rcc.Rcc.Pllckselr.SetPllsrc(rcc.RegisterPllckselrFieldPllsrcEnumHsi)
	case ClockSourceCsi:
		rcc.Rcc.Pllckselr.SetPllsrc(rcc.RegisterPllckselrFieldPllsrcEnumCsi)
	}

	// PLL input dividers.
	rcc.Rcc.Pllckselr.SetDivm1(DefaultDivm1)
	rcc.Rcc.Pllckselr.SetDivm2(DefaultDivm2)
	rcc.Rcc.Pllckselr.SetDivm3(DefaultDivm3)

	// PLL input range. Hardcoded for the default config (HSI/Divm1=16MHz,
	// HSI/Divm2=2MHz, HSI/Divm3=4MHz). Boards changing Divm values must
	// adjust these.
	rcc.Rcc.Pllcfgr.SetPll1rge(rcc.RegisterPllcfgrFieldPll1rgeEnum8to16mhz)
	rcc.Rcc.Pllcfgr.SetPll2rge(rcc.RegisterPllcfgrFieldPll2rgeEnum1to2mhz)
	rcc.Rcc.Pllcfgr.SetPll3rge(rcc.RegisterPllcfgrFieldPll3rgeEnum2to4mhz)

	// PLL multipliers and output dividers. Register fields are 0-based
	// (value = N-1).
	if revY {
		rcc.Rcc.Pll1divr.SetDivn1(revYDivn1 - 1)
	} else {
		rcc.Rcc.Pll1divr.SetDivn1(DefaultDivn1 - 1)
	}
	rcc.Rcc.Pll1divr.SetDivp1(DefaultDivp1 - 1)
	rcc.Rcc.Pll1divr.SetDivq1(DefaultDivq1 - 1)
	rcc.Rcc.Pll1divr.SetDivr1(DefaultDivr1 - 1)

	rcc.Rcc.Pll2divr.SetDivn2(DefaultDivn2 - 1)
	rcc.Rcc.Pll2divr.SetDivp2(DefaultDivp2 - 1)
	rcc.Rcc.Pll2divr.SetDivq2(DefaultDivq2 - 1)
	rcc.Rcc.Pll2divr.SetDivr2(DefaultDivr2 - 1)

	rcc.Rcc.Pll3divr.SetDivn3(DefaultDivn3 - 1)
	rcc.Rcc.Pll3divr.SetDivp3(DefaultDivp3 - 1)
	rcc.Rcc.Pll3divr.SetDivq3(DefaultDivq3 - 1)
	rcc.Rcc.Pll3divr.SetDivr3(DefaultDivr3 - 1)

	// Enable PLL outputs.
	rcc.Rcc.Pllcfgr.SetDivp1en(true)
	rcc.Rcc.Pllcfgr.SetDivq1en(true)
	rcc.Rcc.Pllcfgr.SetDivr1en(true)
	rcc.Rcc.Pllcfgr.SetDivp2en(true)
	rcc.Rcc.Pllcfgr.SetDivq2en(true)
	rcc.Rcc.Pllcfgr.SetDivr2en(true)
	rcc.Rcc.Pllcfgr.SetDivp3en(true)
	rcc.Rcc.Pllcfgr.SetDivq3en(true)
	rcc.Rcc.Pllcfgr.SetDivr3en(true)

	// Start the PLLs.
	rcc.Rcc.Cr.SetPll1on(true)
	rcc.Rcc.Cr.SetPll2on(true)
	rcc.Rcc.Cr.SetPll3on(true)

	// Bus prescalers — apply before switching SYSCLK so HCLK and the APBs
	// don't briefly overshoot when SYSCLK jumps from HSI to PLL1.
	setD1cpre(DefaultD1cpre)
	setHpre(DefaultHpre)
	setD1ppre(DefaultD1ppre)
	setD2ppre1(DefaultD2ppre1)
	setD2ppre2(DefaultD2ppre2)
	setD3ppre(DefaultD3ppre)

	// Wait for PLL1 lock.
	for !rcc.Rcc.Cr.GetPll1rdy() {
	}

	// Switch SYSCLK to PLL1.
	rcc.Rcc.Cfgr.SetSw(rcc.RegisterCfgrFieldSwEnumPll1)
	for rcc.Rcc.Cfgr.GetSws() != rcc.RegisterCfgrFieldSwsEnumPll1 {
	}

	// Flash wait states: VOS0 with 240 MHz AXI needs 4 and WRHIGHFREQ 3;
	// VOS1 with 200 MHz AXI (revision Y) needs 2 and WRHIGHFREQ 2.
	latency, wrhighfreq := uint8(4), uint8(3)
	if revY {
		latency, wrhighfreq = 2, 2
	}
	flash.Flash.Bank[0].Acr.SetLatency(latency)
	for flash.Flash.Bank[0].Acr.GetLatency() != latency {
	}
	flash.Flash.Bank[0].Acr.SetWrhighfreq(wrhighfreq)
	for flash.Flash.Bank[0].Acr.GetWrhighfreq() != wrhighfreq {
	}

	// GPIO clocks. All banks; boards can disable individual ones later.
	rcc.Rcc.Ahb4enr.SetGpioaen(true)
	rcc.Rcc.Ahb4enr.SetGpioben(true)
	rcc.Rcc.Ahb4enr.SetGpiocen(true)
	rcc.Rcc.Ahb4enr.SetGpioden(true)
	rcc.Rcc.Ahb4enr.SetGpioeen(true)
	rcc.Rcc.Ahb4enr.SetGpiofen(true)
	rcc.Rcc.Ahb4enr.SetGpiogen(true)
	rcc.Rcc.Ahb4enr.SetGpiohen(true)
	rcc.Rcc.Ahb4enr.SetGpioien(true)
	rcc.Rcc.Ahb4enr.SetGpiojen(true)
	rcc.Rcc.Ahb4enr.SetGpioken(true)

	// DAC, ADC, RNG infrastructure clocks.
	rcc.Rcc.Apb1lenr.SetDac12en(true)
	rcc.Rcc.D3ccipr.SetAdcsrc(0b00) // PLL2.
	rcc.Rcc.Ahb1enr.SetAdc12en(true)
	rcc.Rcc.Ahb4enr.SetAdc3en(true)
	rcc.Rcc.Ahb2enr.SetRngen(true)

	// Peripheral source muxes — hardcoded for the default config since
	// every selection is a known constant.

	// I2C1-3.
	switch DefaultI2c13Source {
	case ClockSourcePclk1:
		rcc.Rcc.D2ccip2r.SetI2c123src(0)
	case ClockSourcePll3r:
		rcc.Rcc.D2ccip2r.SetI2c123src(1)
	case ClockSourceHsi:
		rcc.Rcc.D2ccip2r.SetI2c123src(2)
	case ClockSourceCsi:
		rcc.Rcc.D2ccip2r.SetI2c123src(3)
	}

	// I2C4.
	switch DefaultI2c4Source {
	case ClockSourcePclk4:
		rcc.Rcc.D3ccipr.SetI2c4src(0)
	case ClockSourcePll3r:
		rcc.Rcc.D3ccipr.SetI2c4src(1)
	case ClockSourceHsi:
		rcc.Rcc.D3ccipr.SetI2c4src(2)
	case ClockSourceCsi:
		rcc.Rcc.D3ccipr.SetI2c4src(3)
	}

	// USART1/6.
	switch DefaultUsart16Source {
	case ClockSourcePclk2:
		rcc.Rcc.D2ccip2r.SetUsart16src(0)
	case ClockSourcePll2q:
		rcc.Rcc.D2ccip2r.SetUsart16src(1)
	case ClockSourcePll3q:
		rcc.Rcc.D2ccip2r.SetUsart16src(2)
	case ClockSourceHsi:
		rcc.Rcc.D2ccip2r.SetUsart16src(3)
	case ClockSourceCsi:
		rcc.Rcc.D2ccip2r.SetUsart16src(4)
	case ClockSourceLse:
		rcc.Rcc.D2ccip2r.SetUsart16src(5)
	}

	// USART2/3/4/5/7/8.
	switch DefaultUsart234578Source {
	case ClockSourcePclk1:
		rcc.Rcc.D2ccip2r.SetUsart234578src(0)
	case ClockSourcePll2q:
		rcc.Rcc.D2ccip2r.SetUsart234578src(1)
	case ClockSourcePll3q:
		rcc.Rcc.D2ccip2r.SetUsart234578src(2)
	case ClockSourceHsi:
		rcc.Rcc.D2ccip2r.SetUsart234578src(3)
	case ClockSourceCsi:
		rcc.Rcc.D2ccip2r.SetUsart234578src(4)
	case ClockSourceLse:
		rcc.Rcc.D2ccip2r.SetUsart234578src(5)
	}

	// SPI1/2/3.
	switch DefaultSpi123ClockSource {
	case ClockSourcePll1q:
		rcc.Rcc.D2ccip1r.SetSpi123src(0)
	case ClockSourcePll2p:
		rcc.Rcc.D2ccip1r.SetSpi123src(1)
	case ClockSourcePll3p:
		rcc.Rcc.D2ccip1r.SetSpi123src(2)
	case ClockSourceI2sCkin:
		rcc.Rcc.D2ccip1r.SetSpi123src(3)
	case ClockSourcePerCk:
		rcc.Rcc.D2ccip1r.SetSpi123src(4)
	}

	// SPI4/5.
	switch DefaultSpi45ClockSource {
	case ClockSourcePclk2:
		rcc.Rcc.D2ccip1r.SetSpi45src(0)
	case ClockSourcePll2q:
		rcc.Rcc.D2ccip1r.SetSpi45src(1)
	case ClockSourcePll3q:
		rcc.Rcc.D2ccip1r.SetSpi45src(2)
	case ClockSourceHsi:
		rcc.Rcc.D2ccip1r.SetSpi45src(3)
	case ClockSourceCsi:
		rcc.Rcc.D2ccip1r.SetSpi45src(4)
	case ClockSourceHse:
		rcc.Rcc.D2ccip1r.SetSpi45src(5)
	}

	// SPI6.
	switch DefaultSpi6ClockSource {
	case ClockSourcePclk4:
		rcc.Rcc.D3ccipr.SetSpi6src(0)
	case ClockSourcePll2q:
		rcc.Rcc.D3ccipr.SetSpi6src(1)
	case ClockSourcePll3q:
		rcc.Rcc.D3ccipr.SetSpi6src(2)
	case ClockSourceHsi:
		rcc.Rcc.D3ccipr.SetSpi6src(3)
	case ClockSourceCsi:
		rcc.Rcc.D3ccipr.SetSpi6src(4)
	case ClockSourceHse:
		rcc.Rcc.D3ccipr.SetSpi6src(5)
	}

	// SDMMC.
	switch DefaultSdmmcClockSource {
	case ClockSourcePll1q:
		rcc.Rcc.D1ccipr.SetSdmmcsrc(false)
	case ClockSourcePll2r:
		rcc.Rcc.D1ccipr.SetSdmmcsrc(true)
	}

	// RNG.
	switch DefaultRngClockSource {
	case ClockSourceRc48:
		rcc.Rcc.D2ccip2r.SetRngsrc(0)
	case ClockSourcePll1q:
		rcc.Rcc.D2ccip2r.SetRngsrc(1)
	case ClockSourceLse:
		rcc.Rcc.D2ccip2r.SetRngsrc(2)
	case ClockSourceLsi:
		rcc.Rcc.D2ccip2r.SetRngsrc(3)
	}

	// FMC.
	switch DefaultFmcClockSource {
	case ClockSourceHclk3:
		rcc.Rcc.D1ccipr.SetFmcsrc(0)
	case ClockSourcePll1q:
		rcc.Rcc.D1ccipr.SetFmcsrc(1)
	case ClockSourcePll2r:
		rcc.Rcc.D1ccipr.SetFmcsrc(2)
	case ClockSourcePerCk:
		rcc.Rcc.D1ccipr.SetFmcsrc(3)
	}

	cortexm.EnableInterrupts(state)
}

// Helper functions for divider→register-field translation. Each takes a
// constant Divider at every call site, so the compiler reduces these to a
// single register write at -O2.

func setD1cpre(d Divider) {
	switch d {
	case Div1:
		rcc.Rcc.D1cfgr.SetD1cpre(rcc.RegisterD1cfgrFieldD1cpreEnumDiv1)
	case Div2:
		rcc.Rcc.D1cfgr.SetD1cpre(rcc.RegisterD1cfgrFieldD1cpreEnumDiv2)
	case Div4:
		rcc.Rcc.D1cfgr.SetD1cpre(rcc.RegisterD1cfgrFieldD1cpreEnumDiv4)
	case Div8:
		rcc.Rcc.D1cfgr.SetD1cpre(rcc.RegisterD1cfgrFieldD1cpreEnumDiv8)
	case Div16:
		rcc.Rcc.D1cfgr.SetD1cpre(rcc.RegisterD1cfgrFieldD1cpreEnumDiv16)
	case Div64:
		rcc.Rcc.D1cfgr.SetD1cpre(rcc.RegisterD1cfgrFieldD1cpreEnumDiv64)
	case Div128:
		rcc.Rcc.D1cfgr.SetD1cpre(rcc.RegisterD1cfgrFieldD1cpreEnumDiv128)
	case Div256:
		rcc.Rcc.D1cfgr.SetD1cpre(rcc.RegisterD1cfgrFieldD1cpreEnumDiv256)
	case Div512:
		rcc.Rcc.D1cfgr.SetD1cpre(rcc.RegisterD1cfgrFieldD1cpreEnumDiv512)
	default:
		panic("invalid D1CPRE divider")
	}
}

func setHpre(d Divider) {
	switch d {
	case Div1:
		rcc.Rcc.D1cfgr.SetHpre(rcc.RegisterD1cfgrFieldHpreEnumDiv1)
	case Div2:
		rcc.Rcc.D1cfgr.SetHpre(rcc.RegisterD1cfgrFieldHpreEnumDiv2)
	case Div4:
		rcc.Rcc.D1cfgr.SetHpre(rcc.RegisterD1cfgrFieldHpreEnumDiv4)
	case Div8:
		rcc.Rcc.D1cfgr.SetHpre(rcc.RegisterD1cfgrFieldHpreEnumDiv8)
	case Div16:
		rcc.Rcc.D1cfgr.SetHpre(rcc.RegisterD1cfgrFieldHpreEnumDiv16)
	case Div64:
		rcc.Rcc.D1cfgr.SetHpre(rcc.RegisterD1cfgrFieldHpreEnumDiv64)
	case Div128:
		rcc.Rcc.D1cfgr.SetHpre(rcc.RegisterD1cfgrFieldHpreEnumDiv128)
	case Div256:
		rcc.Rcc.D1cfgr.SetHpre(rcc.RegisterD1cfgrFieldHpreEnumDiv256)
	case Div512:
		rcc.Rcc.D1cfgr.SetHpre(rcc.RegisterD1cfgrFieldHpreEnumDiv512)
	default:
		panic("invalid HPRE divider")
	}
}

func setD1ppre(d Divider) {
	switch d {
	case Div1:
		rcc.Rcc.D1cfgr.SetD1ppre(rcc.RegisterD1cfgrFieldD1ppreEnumDiv1)
	case Div2:
		rcc.Rcc.D1cfgr.SetD1ppre(rcc.RegisterD1cfgrFieldD1ppreEnumDiv2)
	case Div4:
		rcc.Rcc.D1cfgr.SetD1ppre(rcc.RegisterD1cfgrFieldD1ppreEnumDiv4)
	case Div8:
		rcc.Rcc.D1cfgr.SetD1ppre(rcc.RegisterD1cfgrFieldD1ppreEnumDiv8)
	case Div16:
		rcc.Rcc.D1cfgr.SetD1ppre(rcc.RegisterD1cfgrFieldD1ppreEnumDiv16)
	default:
		panic("invalid D1PPRE divider")
	}
}

func setD2ppre1(d Divider) {
	switch d {
	case Div1:
		rcc.Rcc.D2cfgr.SetD2ppre1(rcc.RegisterD2cfgrFieldD2ppre1EnumDiv1)
	case Div2:
		rcc.Rcc.D2cfgr.SetD2ppre1(rcc.RegisterD2cfgrFieldD2ppre1EnumDiv2)
	case Div4:
		rcc.Rcc.D2cfgr.SetD2ppre1(rcc.RegisterD2cfgrFieldD2ppre1EnumDiv4)
	case Div8:
		rcc.Rcc.D2cfgr.SetD2ppre1(rcc.RegisterD2cfgrFieldD2ppre1EnumDiv8)
	case Div16:
		rcc.Rcc.D2cfgr.SetD2ppre1(rcc.RegisterD2cfgrFieldD2ppre1EnumDiv16)
	default:
		panic("invalid D2PPRE1 divider")
	}
}

func setD2ppre2(d Divider) {
	switch d {
	case Div1:
		rcc.Rcc.D2cfgr.SetD2ppre2(rcc.RegisterD2cfgrFieldD2ppre2EnumDiv1)
	case Div2:
		rcc.Rcc.D2cfgr.SetD2ppre2(rcc.RegisterD2cfgrFieldD2ppre2EnumDiv2)
	case Div4:
		rcc.Rcc.D2cfgr.SetD2ppre2(rcc.RegisterD2cfgrFieldD2ppre2EnumDiv4)
	case Div8:
		rcc.Rcc.D2cfgr.SetD2ppre2(rcc.RegisterD2cfgrFieldD2ppre2EnumDiv8)
	case Div16:
		rcc.Rcc.D2cfgr.SetD2ppre2(rcc.RegisterD2cfgrFieldD2ppre2EnumDiv16)
	default:
		panic("invalid D2PPRE2 divider")
	}
}

func setD3ppre(d Divider) {
	switch d {
	case Div1:
		rcc.Rcc.D3cfgr.SetD3ppre(rcc.RegisterD3cfgrFieldD3ppreEnumDiv1)
	case Div2:
		rcc.Rcc.D3cfgr.SetD3ppre(rcc.RegisterD3cfgrFieldD3ppreEnumDiv2)
	case Div4:
		rcc.Rcc.D3cfgr.SetD3ppre(rcc.RegisterD3cfgrFieldD3ppreEnumDiv4)
	case Div8:
		rcc.Rcc.D3cfgr.SetD3ppre(rcc.RegisterD3cfgrFieldD3ppreEnumDiv8)
	case Div16:
		rcc.Rcc.D3cfgr.SetD3ppre(rcc.RegisterD3cfgrFieldD3ppreEnumDiv16)
	default:
		panic("invalid D3PPRE divider")
	}
}
