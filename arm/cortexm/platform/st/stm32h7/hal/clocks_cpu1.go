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
func ConfigureClocks() {
	ApplyClockConfig(DefaultClockConfig())
}

// ApplyClockConfig programs the STM32H7 power supply, voltage scaling,
// oscillators, PLLs, bus prescalers, Flash wait states, and peripheral kernel
// clock muxes from cfg.
//
// It touches no package globals and is safe to call from _preinit (before
// .data/.bss initialization). Call PublishClockConfig(cfg) during _postinit
// so peripheral drivers see the matching frequencies.
func ApplyClockConfig(cfg ClockConfig) {
	state := cortexm.DisableInterrupts()

	// Revision Y has no VOS0 overdrive and caps CPU1 at 400 MHz in VOS1;
	// revision V supports 480 MHz in VOS0.
	revY := isRevisionY()
	pllSrcHz := pllSourceHz(cfg)
	pll1N := effectivePLL1N(cfg, revY)

	d1cpre := dividerOrOne(cfg.D1CPRE)
	hpre := dividerOrOne(cfg.HPRE)
	d1ppre := dividerOrOne(cfg.D1PPRE)
	d2ppre1 := dividerOrOne(cfg.D2PPRE1)
	d2ppre2 := dividerOrOne(cfg.D2PPRE2)
	d3ppre := dividerOrOne(cfg.D3PPRE)

	pll1PHz, _, _ := pllOutputs(pllSrcHz, cfg.PLL1, pll1N)
	sysClkHz := pll1PHz
	if sysClkHz == 0 {
		sysClkHz = HsiFrequencyHz
	}
	cpu1Hz := sysClkHz / uint64(d1cpre)
	hclkHz := cpu1Hz / uint64(hpre)

	// 1. Supply & voltage scaling: LDO -> VOS1 -> VOS0 (when rev V > 400 MHz).
	// Clearing SDEN selects LDO on STM32H7x7 and locks LDO (SCUEN) on STM32H7x3/750.
	pwr.Pwr.Cr3.SetSden(false)
	for !pwr.Pwr.Csr1.GetActvosrdy() {
	}

	rcc.Rcc.Apb4enr.SetSyscfgen(true)
	_ = rcc.Rcc.Apb4enr.GetSyscfgen()
	cortexm.DSB()

	if pwr.Pwr.D3cr.GetVos() != pwr.RegisterD3crFieldVosEnumScale1 {
		pwr.Pwr.D3cr.SetVos(pwr.RegisterD3crFieldVosEnumScale1)
	}
	for !pwr.Pwr.D3cr.GetVosrdy() {
	}

	if !revY && cpu1Hz > 400_000_000 {
		syscfg.Syscfg.Pwrcr.SetOden(true)
		for !pwr.Pwr.D3cr.GetVosrdy() {
		}
	}

	// 2. Return SYSCLK to HSI and turn PLL1..3 off. This is a no-op out of
	// reset and required when a bootloader (such as Arduino's) hands over
	// running from PLL1.
	resetClockTree()

	// 3. Oscillators.
	if cfg.EnableRC48 {
		rcc.Rcc.Cr.SetRc48on(true)
		for !rcc.Rcc.Cr.GetRc48rdy() {
		}
	}
	if cfg.EnableHSE {
		if rcc.Rcc.Cr.GetHseon() {
			rcc.Rcc.Cr.SetHseon(false)
			for rcc.Rcc.Cr.GetHserdy() {
			}
		}
		rcc.Rcc.Cr.SetHsebyp(cfg.HSEBypass)
		rcc.Rcc.Cr.SetHseon(true)
		for !rcc.Rcc.Cr.GetHserdy() {
		}
	}
	if cfg.EnableLSE {
		// RCC_BDCR is write-protected until PWR_CR1.DBP is set.
		pwr.Pwr.Cr1.SetDbp(true)
		for !pwr.Pwr.Cr1.GetDbp() {
		}
		rcc.Rcc.Bdcr.SetLseon(true)
		for !rcc.Rcc.Bdcr.GetLserdy() {
		}
	}

	// 4. RTC prescaler & source mux.
	if cfg.DivRtcHSE != 0 {
		rcc.Rcc.Cfgr.SetRtcpre(uint8(cfg.DivRtcHSE))
	}
	switch cfg.RTCSource {
	case ClockSourceLse:
		rcc.Rcc.Bdcr.SetRtcsrc(1)
	case ClockSourceLsi:
		rcc.Rcc.Bdcr.SetRtcsrc(2)
	case ClockSourceHseRtc:
		rcc.Rcc.Bdcr.SetRtcsrc(3)
	}

	// 5. PLL source mux and dividers.
	switch cfg.PLLSource {
	case ClockSourceHse:
		rcc.Rcc.Pllckselr.SetPllsrc(rcc.RegisterPllckselrFieldPllsrcEnumHse)
	case ClockSourceHsi:
		rcc.Rcc.Pllckselr.SetPllsrc(rcc.RegisterPllckselrFieldPllsrcEnumHsi)
	case ClockSourceCsi:
		rcc.Rcc.Pllckselr.SetPllsrc(rcc.RegisterPllckselrFieldPllsrcEnumCsi)
	}

	configurePLL1(pllSrcHz, cfg.PLL1, pll1N)
	configurePLL2(pllSrcHz, cfg.PLL2)
	configurePLL3(pllSrcHz, cfg.PLL3)

	// 6. Bus prescalers — apply before switching SYSCLK so HCLK and the APBs
	// never briefly overshoot when SYSCLK jumps from HSI to PLL1.
	setD1cpre(d1cpre)
	setHpre(hpre)
	setD1ppre(d1ppre)
	setD2ppre1(d2ppre1)
	setD2ppre2(d2ppre2)
	setD3ppre(d3ppre)

	// 7. Flash wait states (RM0399 / RM0433 Table 17) — apply before raising
	// SYSCLK to PLL1.
	latency, wrhighfreq := flashTimingForHCLK(hclkHz)
	flash.Flash.Bank[0].Acr.SetLatency(latency)
	for flash.Flash.Bank[0].Acr.GetLatency() != latency {
	}
	flash.Flash.Bank[0].Acr.SetWrhighfreq(wrhighfreq)
	for flash.Flash.Bank[0].Acr.GetWrhighfreq() != wrhighfreq {
	}

	// 8. Start enabled PLLs and wait for lock.
	if cfg.PLL1.Enable && cfg.PLL1.M > 0 && pll1N > 0 {
		rcc.Rcc.Cr.SetPll1on(true)
	}
	if cfg.PLL2.Enable && cfg.PLL2.M > 0 && cfg.PLL2.N > 0 {
		rcc.Rcc.Cr.SetPll2on(true)
	}
	if cfg.PLL3.Enable && cfg.PLL3.M > 0 && cfg.PLL3.N > 0 {
		rcc.Rcc.Cr.SetPll3on(true)
	}
	if cfg.PLL1.Enable && cfg.PLL1.M > 0 && pll1N > 0 {
		for !rcc.Rcc.Cr.GetPll1rdy() {
		}
	}
	if cfg.PLL2.Enable && cfg.PLL2.M > 0 && cfg.PLL2.N > 0 {
		for !rcc.Rcc.Cr.GetPll2rdy() {
		}
	}
	if cfg.PLL3.Enable && cfg.PLL3.M > 0 && cfg.PLL3.N > 0 {
		for !rcc.Rcc.Cr.GetPll3rdy() {
		}
	}

	// 9. Switch SYSCLK to PLL1.
	if cfg.PLL1.Enable && cfg.PLL1.M > 0 && pll1N > 0 && cfg.PLL1.P > 0 {
		rcc.Rcc.Cfgr.SetSw(rcc.RegisterCfgrFieldSwEnumPll1)
		for rcc.Rcc.Cfgr.GetSws() != rcc.RegisterCfgrFieldSwsEnumPll1 {
		}
	}

	// 10. Peripheral kernel clock muxes.
	switch cfg.I2C13Source {
	case ClockSourcePclk1:
		rcc.Rcc.D2ccip2r.SetI2c123src(0)
	case ClockSourcePll3r:
		rcc.Rcc.D2ccip2r.SetI2c123src(1)
	case ClockSourceHsi:
		rcc.Rcc.D2ccip2r.SetI2c123src(2)
	case ClockSourceCsi:
		rcc.Rcc.D2ccip2r.SetI2c123src(3)
	}

	switch cfg.I2C4Source {
	case ClockSourcePclk4:
		rcc.Rcc.D3ccipr.SetI2c4src(0)
	case ClockSourcePll3r:
		rcc.Rcc.D3ccipr.SetI2c4src(1)
	case ClockSourceHsi:
		rcc.Rcc.D3ccipr.SetI2c4src(2)
	case ClockSourceCsi:
		rcc.Rcc.D3ccipr.SetI2c4src(3)
	}

	switch cfg.USART16Source {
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

	switch cfg.USART234578Source {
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

	switch cfg.SPI123Source {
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

	switch cfg.SPI45Source {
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

	switch cfg.SPI6Source {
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

	switch cfg.SDMMCSource {
	case ClockSourcePll1q:
		rcc.Rcc.D1ccipr.SetSdmmcsrc(false)
	case ClockSourcePll2r:
		rcc.Rcc.D1ccipr.SetSdmmcsrc(true)
	}

	switch cfg.RNGSource {
	case ClockSourceRc48:
		rcc.Rcc.D2ccip2r.SetRngsrc(0)
	case ClockSourcePll1q:
		rcc.Rcc.D2ccip2r.SetRngsrc(1)
	case ClockSourceLse:
		rcc.Rcc.D2ccip2r.SetRngsrc(2)
	case ClockSourceLsi:
		rcc.Rcc.D2ccip2r.SetRngsrc(3)
	}
	if cfg.RNGSource != ClockSourceNone {
		// hal/rand.go initializes RNG during package init.
		rcc.Rcc.Ahb2enr.SetRngen(true)
		_ = rcc.Rcc.Ahb2enr.GetRngen()
	}

	switch cfg.FMCSource {
	case ClockSourceHclk3:
		rcc.Rcc.D1ccipr.SetFmcsrc(0)
	case ClockSourcePll1q:
		rcc.Rcc.D1ccipr.SetFmcsrc(1)
	case ClockSourcePll2r:
		rcc.Rcc.D1ccipr.SetFmcsrc(2)
	case ClockSourcePerCk:
		rcc.Rcc.D1ccipr.SetFmcsrc(3)
	}

	switch cfg.QSPISource {
	case ClockSourceHclk3:
		rcc.Rcc.D1ccipr.SetQspisrc(0)
	case ClockSourcePll1q:
		rcc.Rcc.D1ccipr.SetQspisrc(1)
	case ClockSourcePll2r:
		rcc.Rcc.D1ccipr.SetQspisrc(2)
	case ClockSourcePerCk:
		rcc.Rcc.D1ccipr.SetQspisrc(3)
	}

	switch cfg.PerCKSource {
	case ClockSourceHsi:
		rcc.Rcc.D1ccipr.SetCkpersrc(0)
	case ClockSourceCsi:
		rcc.Rcc.D1ccipr.SetCkpersrc(1)
	case ClockSourceHse:
		rcc.Rcc.D1ccipr.SetCkpersrc(2)
	}

	switch cfg.ADCSource {
	case ClockSourcePll2p:
		rcc.Rcc.D3ccipr.SetAdcsrc(0)
	case ClockSourcePll3r:
		rcc.Rcc.D3ccipr.SetAdcsrc(1)
	case ClockSourcePerCk:
		rcc.Rcc.D3ccipr.SetAdcsrc(2)
	}

	cortexm.DSB()
	cortexm.EnableInterrupts(state)
}

func resetClockTree() {
	rcc.Rcc.Cr.SetHsion(true)
	for !rcc.Rcc.Cr.GetHsirdy() {
	}
	rcc.Rcc.Cfgr.SetSw(rcc.RegisterCfgrFieldSwEnumHsi)
	for rcc.Rcc.Cfgr.GetSws() != rcc.RegisterCfgrFieldSwsEnumHsi {
	}
	rcc.Rcc.Cr.SetPll1on(false)
	rcc.Rcc.Cr.SetPll2on(false)
	rcc.Rcc.Cr.SetPll3on(false)
	for rcc.Rcc.Cr.GetPll1rdy() || rcc.Rcc.Cr.GetPll2rdy() || rcc.Rcc.Cr.GetPll3rdy() {
	}
}

func pllRangeAndVCO(srcHz uint64, m uint8, n uint16) (rge uint8, medVCO bool) {
	inHz := srcHz / uint64(m)
	vcoHz := inHz * uint64(n)
	if inHz <= 2_000_000 && vcoHz < 192_000_000 {
		return 0, true
	}
	switch {
	case inHz < 2_000_000:
		return 0, false
	case inHz < 4_000_000:
		return 1, false
	case inHz < 8_000_000:
		return 2, false
	default:
		return 3, false
	}
}

func configurePLL1(srcHz uint64, p PLLConfig, n uint16) {
	if !p.Enable || p.M == 0 || n == 0 {
		rcc.Rcc.Pllckselr.SetDivm1(0)
		rcc.Rcc.Pllcfgr.SetDivp1en(false)
		rcc.Rcc.Pllcfgr.SetDivq1en(false)
		rcc.Rcc.Pllcfgr.SetDivr1en(false)
		return
	}
	rcc.Rcc.Pllckselr.SetDivm1(p.M)
	rcc.Rcc.Pllcfgr.SetPll1fracen(false)
	rcc.Rcc.Pll1fracr.SetFracn1(0)

	rge, medVCO := pllRangeAndVCO(srcHz, p.M, n)
	rcc.Rcc.Pllcfgr.SetPll1vcosel(medVCO)
	rcc.Rcc.Pllcfgr.SetPll1rge(rcc.RegisterPllcfgrFieldPll1rgeEnumType(rge))

	rcc.Rcc.Pll1divr.SetDivn1(n - 1)
	if p.P > 0 {
		rcc.Rcc.Pll1divr.SetDivp1(p.P - 1)
		rcc.Rcc.Pllcfgr.SetDivp1en(true)
	} else {
		rcc.Rcc.Pllcfgr.SetDivp1en(false)
	}
	if p.Q > 0 {
		rcc.Rcc.Pll1divr.SetDivq1(p.Q - 1)
		rcc.Rcc.Pllcfgr.SetDivq1en(true)
	} else {
		rcc.Rcc.Pllcfgr.SetDivq1en(false)
	}
	if p.R > 0 {
		rcc.Rcc.Pll1divr.SetDivr1(p.R - 1)
		rcc.Rcc.Pllcfgr.SetDivr1en(true)
	} else {
		rcc.Rcc.Pllcfgr.SetDivr1en(false)
	}
}

func configurePLL2(srcHz uint64, p PLLConfig) {
	if !p.Enable || p.M == 0 || p.N == 0 {
		rcc.Rcc.Pllckselr.SetDivm2(0)
		rcc.Rcc.Pllcfgr.SetDivp2en(false)
		rcc.Rcc.Pllcfgr.SetDivq2en(false)
		rcc.Rcc.Pllcfgr.SetDivr2en(false)
		return
	}
	rcc.Rcc.Pllckselr.SetDivm2(p.M)
	rcc.Rcc.Pllcfgr.SetPll2fracen(false)
	rcc.Rcc.Pll2fracr.SetFracn2(0)

	rge, medVCO := pllRangeAndVCO(srcHz, p.M, p.N)
	rcc.Rcc.Pllcfgr.SetPll2vcosel(medVCO)
	rcc.Rcc.Pllcfgr.SetPll2rge(rcc.RegisterPllcfgrFieldPll2rgeEnumType(rge))

	rcc.Rcc.Pll2divr.SetDivn2(p.N - 1)
	if p.P > 0 {
		rcc.Rcc.Pll2divr.SetDivp2(p.P - 1)
		rcc.Rcc.Pllcfgr.SetDivp2en(true)
	} else {
		rcc.Rcc.Pllcfgr.SetDivp2en(false)
	}
	if p.Q > 0 {
		rcc.Rcc.Pll2divr.SetDivq2(p.Q - 1)
		rcc.Rcc.Pllcfgr.SetDivq2en(true)
	} else {
		rcc.Rcc.Pllcfgr.SetDivq2en(false)
	}
	if p.R > 0 {
		rcc.Rcc.Pll2divr.SetDivr2(p.R - 1)
		rcc.Rcc.Pllcfgr.SetDivr2en(true)
	} else {
		rcc.Rcc.Pllcfgr.SetDivr2en(false)
	}
}

func configurePLL3(srcHz uint64, p PLLConfig) {
	if !p.Enable || p.M == 0 || p.N == 0 {
		rcc.Rcc.Pllckselr.SetDivm3(0)
		rcc.Rcc.Pllcfgr.SetDivp3en(false)
		rcc.Rcc.Pllcfgr.SetDivq3en(false)
		rcc.Rcc.Pllcfgr.SetDivr3en(false)
		return
	}
	rcc.Rcc.Pllckselr.SetDivm3(p.M)
	rcc.Rcc.Pllcfgr.SetPll3fracen(false)
	rcc.Rcc.Pll3fracr.SetFracn3(0)

	rge, medVCO := pllRangeAndVCO(srcHz, p.M, p.N)
	rcc.Rcc.Pllcfgr.SetPll3vcosel(medVCO)
	rcc.Rcc.Pllcfgr.SetPll3rge(rcc.RegisterPllcfgrFieldPll3rgeEnumType(rge))

	rcc.Rcc.Pll3divr.SetDivn3(p.N - 1)
	if p.P > 0 {
		rcc.Rcc.Pll3divr.SetDivp3(p.P - 1)
		rcc.Rcc.Pllcfgr.SetDivp3en(true)
	} else {
		rcc.Rcc.Pllcfgr.SetDivp3en(false)
	}
	if p.Q > 0 {
		rcc.Rcc.Pll3divr.SetDivq3(p.Q - 1)
		rcc.Rcc.Pllcfgr.SetDivq3en(true)
	} else {
		rcc.Rcc.Pllcfgr.SetDivq3en(false)
	}
	if p.R > 0 {
		rcc.Rcc.Pll3divr.SetDivr3(p.R - 1)
		rcc.Rcc.Pllcfgr.SetDivr3en(true)
	} else {
		rcc.Rcc.Pllcfgr.SetDivr3en(false)
	}
}

// flashTimingForHCLK returns RM0399 / RM0433 Table 17 (VOS0/VOS1) Flash ACR
// LATENCY and WRHIGHFREQ for the given AXI HCLK frequency.
func flashTimingForHCLK(hclkHz uint64) (latency, wrhighfreq uint8) {
	switch {
	case hclkHz <= 70_000_000:
		return 0, 0
	case hclkHz <= 140_000_000:
		return 1, 1
	case hclkHz <= 185_000_000:
		return 2, 1
	case hclkHz <= 210_000_000:
		return 2, 2
	case hclkHz <= 225_000_000:
		return 3, 2
	default:
		return 4, 3
	}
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
