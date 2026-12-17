//go:build imxrt1062

// Package imxrt1062 provides startup, clock tree initialization (600 MHz ARM
// PLL1, 480 MHz USB1 PLL3, 24 MHz crystal peripheral roots), MPU and L1 I/D
// cache configuration, FlexSPI2 QSPI PSRAM detection, microsecond timing, and
// HalfKay bootloader reset helpers for the NXP i.MX RT1062 SoC.
package imxrt1062

import (
	"asm"
	"sync/atomic"
	"unsafe"
	"volatile"

	"pkg.si-go.dev/chip/arm/cortexm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062/reg/ccm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062/reg/ccm_analog"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062/reg/dcdc"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062/reg/flexspi"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062/reg/gpt1"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062/reg/iomuxc"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062/reg/iomuxc_gpr"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062/reg/ocotp"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062/reg/pit"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062/reg/pmu"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062/reg/rtwdog"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062/reg/snvs"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062/reg/usb1"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062/reg/usbphy1"
	"pkg.si-go.dev/chip/arm/cortexm/reg/cmo"
	"pkg.si-go.dev/chip/arm/cortexm/reg/mpu"
	"pkg.si-go.dev/chip/arm/cortexm/reg/scb"
)

const (
	// CPUFrequencyHz is the default Cortex-M7 core clock frequency (600 MHz).
	CPUFrequencyHz = 600_000_000

	// AHBFrequencyHz is the AHB bus clock frequency (600 MHz).
	AHBFrequencyHz = 600_000_000

	// IPGFrequencyHz is the IPG peripheral bus clock frequency (150 MHz).
	IPGFrequencyHz = 150_000_000

	// OscFrequencyHz is the 24 MHz external crystal oscillator frequency.
	OscFrequencyHz = 24_000_000

	// PerclkFrequencyHz is the clock root feeding GPT1, GPT2, and PIT (24 MHz).
	PerclkFrequencyHz = 24_000_000

	// UARTClockFrequencyHz is the clock root feeding LPUART1..8 (24 MHz).
	UARTClockFrequencyHz = 24_000_000

	// LPSPIClockFrequencyHz is the clock root feeding LPSPI1..4 (PLL2 528 MHz / 4 = 132 MHz).
	LPSPIClockFrequencyHz = 132_000_000

	// LPI2CClockFrequencyHz is the clock root feeding LPI2C1..4 (PLL3 / 8 = 60 MHz).
	LPI2CClockFrequencyHz = 60_000_000

	// Memory map bounds.
	ITCMStart   uintptr = 0x0000_0000
	ITCMEnd     uintptr = 0x0002_0000
	DTCMStart   uintptr = 0x2000_0000
	DTCMEnd     uintptr = 0x2006_0000
	OCRAM2Start uintptr = 0x2020_0000
	OCRAM2End   uintptr = 0x2028_0000
	FlashStart  uintptr = 0x6000_0000
	PSRAMStart  uintptr = 0x7000_0000
)

var (
	cpuFreqHz          uint32 = CPUFrequencyHz
	ipgFreqHz          uint32 = IPGFrequencyHz
	detectedPSRAMBytes uint32
	microsHigh         uint32
	microsLastLow      uint32
)

// CPUFrequency returns the active ARM Cortex-M7 core clock frequency in Hz.
func CPUFrequency() uint32 { return cpuFreqHz }

// IPGFrequency returns the active IPG peripheral bus clock frequency in Hz.
func IPGFrequency() uint32 { return ipgFreqHz }

// PSRAMSize returns the detected external FlexSPI2 QSPI PSRAM capacity in bytes
// (0, 8 MiB, or 16 MiB). Call InitPSRAM first when building without -tags psram.
func PSRAMSize() uint32 { return atomic.LoadUint32(&detectedPSRAMBytes) }

// InDTCM reports whether ptr lies in uncached Data TCM.
func InDTCM(ptr unsafe.Pointer) bool {
	a := uintptr(ptr)
	return a >= DTCMStart && a < DTCMEnd
}

// postinit configures watchdogs, bandgap bias, PLL3 (480 MHz USB1), DCDC 1.25 V
// and PLL1 (600 MHz ARM), deterministic peripheral clock roots, fast GPIO6..9
// pad routing, 1 MHz free-running GPT2 microsecond timing, optional FlexSPI2
// PSRAM, and the Cortex-M7 MPU + L1 I/D caches before runtime.initgc() runs.
//
//sigo:export _postinit
func postinit() {
	disableRTWDOG()

	// Use bandgap-based bias currents for best analog/PLL performance.
	pmu.Pmu.Misc0set.Store(1 << 3)

	// Configure System PLL2 (528 MHz) and USB1 PLL3 (480 MHz) PFD fractional dividers.
	ccm_analog.CcmAnalog.Pfd528.Store(0x2018_101B) // PFD0=352, PFD1=594, PFD2=396, PFD3=297 MHz
	ccm_analog.CcmAnalog.Pfd480.Store(0x1311_0D0C) // PFD0=720, PFD1=664, PFD2=508, PFD3=454.7 MHz

	// Bring up PLL3 (USB1 480 MHz) first so setARMClock can use 120 MHz PERIPH_CLK2
	// cleanly while re-locking PLL1.
	StartUSB1PLL()

	// Raise DCDC to 1.25 V and lock ARM PLL1 at 1200 MHz / 2 = 600 MHz (IPG = 150 MHz).
	setARMClock(CPUFrequencyHz)

	// Ungate core infrastructure clocks (IOMUXC, IOMUXC_GPR, IOMUXC_SNVS, OCOTP, GPIO1..5).
	ccm.Ccm.Ccgr0.StoreBits(3 << 30)                                       // GPIO2
	ccm.Ccm.Ccgr1.StoreBits((3 << 26) | (3 << 12))                         // GPIO1, PIT
	ccm.Ccm.Ccgr2.StoreBits((3 << 26) | (3 << 12) | (3 << 4))              // GPIO3, OCOTP, IOMUXC_SNVS
	ccm.Ccm.Ccgr3.StoreBits((3 << 30) | (3 << 28) | (3 << 18) | (3 << 12)) // IOMUXC_SNVS_GPR, OCRAM, FLEXRAM, GPIO4
	ccm.Ccm.Ccgr4.StoreBits((3 << 4) | (3 << 2))                           // IOMUXC_GPR, IOMUXC
	ccm.Ccm.Ccgr5.StoreBits((3 << 30) | (3 << 28))                         // SNVS_LP, SNVS_HP

	// Peripheral clock roots:
	// - PERCLK (GPT1/GPT2/PIT): 24 MHz osc / 1 = 24 MHz
	cscmr1 := ccm.Ccm.Cscmr1.Load()
	cscmr1 = (cscmr1 &^ 0x3F) | (1 << 6) // PERCLK_PODF=0, PERCLK_CLK_SEL=1 (osc_clk)
	ccm.Ccm.Cscmr1.Store(cscmr1)

	// - UART (LPUART1..8): 24 MHz osc / 1 = 24 MHz
	cscdr1 := ccm.Ccm.Cscdr1.Load()
	cscdr1 = (cscdr1 &^ 0x3F) | (1 << 6) // UART_CLK_PODF=0, UART_CLK_SEL=1 (osc_clk)
	ccm.Ccm.Cscdr1.Store(cscdr1)

	// - LPSPI (LPSPI1..4): PLL2 (528 MHz) / 4 = 132 MHz
	cbcmr := ccm.Ccm.Cbcmr.Load()
	cbcmr = (cbcmr &^ ((0x3 << 4) | (0x7 << 26))) | (2 << 4) | (3 << 26)
	ccm.Ccm.Cbcmr.Store(cbcmr)

	// - LPI2C (LPI2C1..4): PLL3 / 8 (60 MHz) / 1 = 60 MHz
	cscdr2 := ccm.Ccm.Cscdr2.Load()
	cscdr2 &^= (1 << 18) | (0x3F << 19) // LPI2C_CLK_SEL=0 (pll3_60m), LPI2C_CLK_PODF=0
	ccm.Ccm.Cscdr2.Store(cscdr2)

	// Route GPIO1..4 pads to single-cycle fast GPIO6..9 on the Cortex-M7 local bus.
	iomuxc_gpr.IomuxcGpr.Gpr26.Store(0xFFFF_FFFF)
	iomuxc_gpr.IomuxcGpr.Gpr27.Store(0xFFFF_FFFF)
	iomuxc_gpr.IomuxcGpr.Gpr28.Store(0xFFFF_FFFF)
	iomuxc_gpr.IomuxcGpr.Gpr29.Store(0xFFFF_FFFF)

	// Stop PIT channels left running by the NXP Boot ROM.
	pit.Pit.Mcr.Store(0)
	for i := 0; i < 4; i++ {
		pit.Pit.Timer[i].Tctrl.Store(0)
	}

	// Ensure SNVS SRTC/RTC counters are running.
	if snvs.Snvs.Lpcr.Load()&1 == 0 {
		snvs.Snvs.Lpcr.StoreBits(1)
	}
	snvs.Snvs.Hpcr.StoreBits(1 | (1 << 1))

	// Start free-running 1 MHz microsecond counter on GPT2 (24 MHz PERCLK / 24).
	initGPT2Micros()

	// Configure Cortex-M7 1 kHz SysTick from the 600 MHz core clock.
	cortexm.SysTickFrequency = cpuFreqHz

	// Configure MPU (DTCM uncached, OCRAM2 & Flash cached WBWA, 32-byte NULL trap)
	// and enable L1 I-Cache and D-Cache.
	configureMPUAndCaches(0)

	// When built with -tags psram, probe FlexSPI2 PSRAM before initgc() touches HEAP.
	if autoInitPSRAM {
		InitPSRAM()
	}
}

func disableRTWDOG() {
	const (
		rtwdogUnlockKey = 0xD928_C520
		rtwdogEnMask    = 1 << 7
		rtwdogUlkMask   = 1 << 11
		rtwdogCmd32Mask = 1 << 13
		rtwdogUpdate    = 1 << 5
	)
	if rtwdog.Rtwdog.Cs.Load()&rtwdogEnMask == 0 {
		return
	}
	rtwdog.Rtwdog.Cnt.Store(rtwdogUnlockKey)
	for i := 0; i < 1024 && rtwdog.Rtwdog.Cs.Load()&rtwdogUlkMask == 0; i++ {
	}
	rtwdog.Rtwdog.Toval.Store(0xFFFF)
	rtwdog.Rtwdog.Cs.Store((rtwdog.Rtwdog.Cs.Load() &^ rtwdogEnMask) | rtwdogCmd32Mask | rtwdogUpdate)
}

// StartUSB1PLL powers up and locks PLL3 (USB1 480 MHz PLL) and enables its USB clocks.
func StartUSB1PLL() {
	const (
		pllBypass     = 1 << 16
		pllPower      = 1 << 12
		pllEnable     = 1 << 13
		pllDivSelect  = 1 << 1
		pllEnUSBClks  = 1 << 6
		pllLock       = 1 << 31
		pllBypassMask = 0x3 << 14
	)
	for {
		n := ccm_analog.CcmAnalog.Pllusb1.Load()
		if n&pllDivSelect != 0 {
			ccm_analog.CcmAnalog.Pllusb1clr.Store(pllBypassMask)
			ccm_analog.CcmAnalog.Pllusb1set.Store(pllBypass)
			ccm_analog.CcmAnalog.Pllusb1clr.Store(pllPower | pllDivSelect | pllEnable | pllEnUSBClks)
			continue
		}
		if n&pllEnable == 0 {
			ccm_analog.CcmAnalog.Pllusb1set.Store(pllEnable)
			continue
		}
		if n&pllPower == 0 {
			ccm_analog.CcmAnalog.Pllusb1set.Store(pllPower)
			continue
		}
		if n&pllLock == 0 {
			continue
		}
		if n&pllBypass != 0 {
			ccm_analog.CcmAnalog.Pllusb1clr.Store(pllBypass)
			continue
		}
		if n&pllEnUSBClks == 0 {
			ccm_analog.CcmAnalog.Pllusb1set.Store(pllEnUSBClks)
			continue
		}
		return
	}
}

func setARMClock(freq uint32) {
	const (
		dcdcTrgMask      = 0x1F
		dcdcStsDCOK      = 1 << 31
		cbcdrPeriphSel   = 1 << 25
		cbcdrPeriph2Mask = 0x7 << 27
		cbcdrAHBMask     = 0x7 << 10
		cbcdrIPGMask     = 0x3 << 8
		cbcmrPeriph2Mask = 0x3 << 12
		cbcmrPrePeriph   = 0x3 << 18
		cdhiprPeriph2Bsy = 1 << 3
		cdhiprPeriphBsy  = 1 << 5
		cdhiprARMBsy     = 1 << 16
		cdhiprAHBBsy     = 1 << 1

		pllArmLock      = 1 << 31
		pllArmBypass    = 1 << 16
		pllArmEnable    = 1 << 13
		pllArmPowerdown = 1 << 12
		pllArmDivMask   = 0x7F
	)

	// 1. Ensure DCDC clock is enabled and raise VDD_SOC to 1.25 V for 600 MHz.
	ccm.Ccm.Ccgr6.StoreBits(3 << 6) // CG3 = DCDC
	var mv uint32 = 1150
	if freq > 528_000_000 {
		mv = 1250
	} else if freq > 460_000_000 {
		mv = 1175
	}
	trg := (mv - 800) / 25
	reg3 := dcdc.Dcdc.Reg3.Load()
	if (reg3 & dcdcTrgMask) < trg {
		dcdc.Dcdc.Reg3.Store((reg3 &^ dcdcTrgMask) | (trg & dcdcTrgMask))
		for dcdc.Dcdc.Reg0.Load()&dcdcStsDCOK == 0 {
		}
	}

	// 2. Switch CPU/AHB temporarily onto PERIPH_CLK2 (120 MHz from USB1 PLL / 4)
	// before re-locking ARM PLL1.
	cbcdr := ccm.Ccm.Cbcdr.Load()
	cbcmr := ccm.Ccm.Cbcmr.Load()
	if cbcdr&cbcdrPeriphSel == 0 {
		const usbNeed = (1 << 13) | (1 << 12) | (1 << 31) | (1 << 6)
		var sel, div uint32 = 1, 0 // 24 MHz crystal fallback
		if ccm_analog.CcmAnalog.Pllusb1.Load()&usbNeed == usbNeed {
			sel, div = 0, 3 // PLL3 480 MHz / 4 = 120 MHz
		}
		if (cbcdr & cbcdrPeriph2Mask) != (div << 27) {
			cbcdr = (cbcdr &^ cbcdrPeriph2Mask) | (div << 27)
			ccm.Ccm.Cbcdr.Store(cbcdr)
		}
		if (cbcmr & cbcmrPeriph2Mask) != (sel << 12) {
			cbcmr = (cbcmr &^ cbcmrPeriph2Mask) | (sel << 12)
			ccm.Ccm.Cbcmr.Store(cbcmr)
			for ccm.Ccm.Cdhipr.Load()&cdhiprPeriph2Bsy != 0 {
			}
		}
		cbcdr |= cbcdrPeriphSel
		ccm.Ccm.Cbcdr.Store(cbcdr)
		for ccm.Ccm.Cdhipr.Load()&cdhiprPeriphBsy != 0 {
		}
	}

	// 3. Compute PLL1 multiplier and dividers: PLL1 = 24 MHz * mult / 2.
	var divARM, divAHB uint32 = 1, 1
	for freq*divARM*divAHB < 648_000_000 {
		if divARM < 8 {
			divARM++
		} else if divAHB < 5 {
			divAHB++
			divARM = 1
		} else {
			break
		}
	}
	mult := (freq*divARM*divAHB + 6_000_000) / 12_000_000
	if mult > 108 {
		mult = 108
	} else if mult < 54 {
		mult = 54
	}
	freq = mult * 12_000_000 / divARM / divAHB

	// 4. Configure and lock ARM PLL1.
	const pllCheckMask = pllArmLock | pllArmBypass | pllArmEnable | pllArmPowerdown | pllArmDivMask
	wantPLL := pllArmLock | pllArmEnable | mult
	if (ccm_analog.CcmAnalog.Pllarm.Load() & pllCheckMask) != wantPLL {
		ccm_analog.CcmAnalog.Pllarm.Store(pllArmPowerdown)
		ccm_analog.CcmAnalog.Pllarm.Store(pllArmEnable | mult)
		for ccm_analog.CcmAnalog.Pllarm.Load()&pllArmLock == 0 {
		}
	}

	// 5. Set ARM_PODF, AHB_PODF, IPG_PODF, and PRE_PERIPH_CLK_SEL = 3 (divided PLL1).
	if (ccm.Ccm.Cacrr.Load() & 0x7) != (divARM - 1) {
		ccm.Ccm.Cacrr.Store(divARM - 1)
		for ccm.Ccm.Cdhipr.Load()&cdhiprARMBsy != 0 {
		}
	}
	cbcdr = ccm.Ccm.Cbcdr.Load()
	if (cbcdr & cbcdrAHBMask) != ((divAHB - 1) << 10) {
		cbcdr = (cbcdr &^ cbcdrAHBMask) | ((divAHB - 1) << 10)
		ccm.Ccm.Cbcdr.Store(cbcdr)
		for ccm.Ccm.Cdhipr.Load()&cdhiprAHBBsy != 0 {
		}
	}
	divIPG := (freq + 149_999_999) / 150_000_000
	if divIPG > 4 {
		divIPG = 4
	} else if divIPG < 1 {
		divIPG = 1
	}
	if (cbcdr & cbcdrIPGMask) != ((divIPG - 1) << 8) {
		cbcdr = (cbcdr &^ cbcdrIPGMask) | ((divIPG - 1) << 8)
		ccm.Ccm.Cbcdr.Store(cbcdr)
	}

	cbcmr = ccm.Ccm.Cbcmr.Load()
	if (cbcmr & cbcmrPrePeriph) != (3 << 18) {
		ccm.Ccm.Cbcmr.Store((cbcmr &^ cbcmrPrePeriph) | (3 << 18))
	}

	// 6. Switch back from PERIPH_CLK2 onto PRE_PERIPH_CLK (PLL1).
	ccm.Ccm.Cbcdr.ClearBits(cbcdrPeriphSel)
	for ccm.Ccm.Cdhipr.Load()&cdhiprPeriphBsy != 0 {
	}

	cpuFreqHz = freq
	ipgFreqHz = freq / divIPG
}

func initGPT2Micros() {
	// Ungate GPT2 bus and serial clocks in CCGR0 (CG12, CG13).
	ccm.Ccm.Ccgr0.StoreBits((3 << 24) | (3 << 26))

	g := gpt1.Gpt2
	g.Cr.Store(0)
	g.Ir.Store(0)
	g.Sr.Store(0x3F)
	g.Cr.Store(1 << 15) // SWR
	for g.Cr.Load()&(1<<15) != 0 {
	}
	// Prescaler = 24 - 1 -> 24 MHz PERCLK / 24 = 1 MHz (1 tick = 1 us).
	g.Pr.Store(23)
	// CLKSRC = 1 (Peripheral Clock = PERCLK 24 MHz), FRR = 1 (Free-Run 32-bit),
	// ENMOD = 1 (reset counter to 0 on enable), WAITEN = 1, EN = 1.
	g.Cr.Store((1 << 6) | (1 << 9) | (1 << 3) | (1 << 1) | 1)
}

// Micros returns the lower 32 bits of the free-running 1 MHz GPT2 counter.
func Micros() uint32 {
	return gpt1.Gpt2.Cnt.Load()
}

// Micros64 returns a monotonic 64-bit microsecond timestamp since startup.
func Micros64() uint64 {
	state := cortexm.DisableInterrupts()
	lo := gpt1.Gpt2.Cnt.Load()
	hi := microsHigh
	if lo < microsLastLow {
		hi++
		microsHigh = hi
	}
	microsLastLow = lo
	cortexm.EnableInterrupts(state)
	return uint64(hi)<<32 | uint64(lo)
}

// DelayMicros busy-waits for at least us microseconds using the 1 MHz GPT2 timer.
func DelayMicros(us uint32) {
	start := gpt1.Gpt2.Cnt.Load()
	for gpt1.Gpt2.Cnt.Load()-start < us {
	}
}

// MPU RASR helpers (ARMv7-M Architecture Reference Manual B3.5).
const (
	mpuEnable    uint32 = 1 << 0
	mpuB         uint32 = 1 << 16
	mpuC         uint32 = 1 << 17
	mpuTEX0      uint32 = 0 << 19
	mpuTEX1      uint32 = 1 << 19
	mpuTEX2      uint32 = 2 << 19
	mpuAPNoAcc   uint32 = 0 << 24
	mpuAPRW      uint32 = 3 << 24
	mpuAPRO      uint32 = 7 << 24
	mpuXN        uint32 = 1 << 28
	mpuRbarValid uint32 = 1 << 4

	mpuMemCacheWT   = mpuTEX0 | mpuC
	mpuMemCacheWBWA = mpuTEX1 | mpuC | mpuB
	mpuMemNoCache   = mpuTEX1
	mpuDevNoCache   = mpuTEX2
)

func mpuSize(log2Bytes uint32) uint32 {
	return ((log2Bytes - 1) << 1) | mpuEnable
}

func configureMPUAndCaches(psramBytes uint32) {
	cortexm.DSB()
	mpu.Mpu.Ctrl.Store(0)

	setRegion := func(region uint32, base uint32, rasr uint32) {
		mpu.Mpu.Rbar.Store((base & 0xFFFF_FFE0) | mpuRbarValid | (region & 0xF))
		mpu.Mpu.Rasr.Store(rasr)
	}

	// Region 0: 4 GB background no-access guard against Cortex-M7 speculative AXI fetches.
	setRegion(0, 0x0000_0000, mpuTEX0|mpuAPNoAcc|mpuXN|mpuSize(32))

	// Region 1: ITCM (128 KB at 0x00000000, uncached, executable).
	setRegion(1, 0x0000_0000, mpuMemNoCache|mpuAPRW|mpuSize(17))

	// Region 2: Boot ROM (128 KB at 0x00200000, write-through cached, read-only, executable).
	setRegion(2, 0x0020_0000, mpuMemCacheWT|mpuAPRO|mpuSize(17))

	// Region 3: DTCM (512 KB aperture at 0x20000000, uncached for USB DMA, RW, XN).
	setRegion(3, 0x2000_0000, mpuMemNoCache|mpuAPRW|mpuXN|mpuSize(19))

	// Region 4: OCRAM2 (512 KB AXI SRAM at 0x20200000, cached WBWA for Go heap, RW).
	setRegion(4, 0x2020_0000, mpuMemCacheWBWA|mpuAPRW|mpuSize(19))

	// Region 5: Peripherals (AIPS-1..4 + fast GPIO6..9: 64 MB at 0x40000000, Device, RW, XN).
	setRegion(5, 0x4000_0000, mpuDevNoCache|mpuAPRW|mpuXN|mpuSize(26))

	// Region 6: FlexSPI1 XIP Flash (16 MB aperture at 0x60000000, cached WBWA, RO, executable).
	setRegion(6, 0x6000_0000, mpuMemCacheWBWA|mpuAPRO|mpuSize(24))

	// Region 7: FlexSPI2 external QSPI PSRAM at 0x70000000, sized strictly to detected chips
	// so speculative reads cannot stall FlexSPI2 when no PSRAM is fitted.
	var psramRASR uint32
	switch {
	case psramBytes >= 16<<20:
		psramRASR = mpuMemCacheWBWA | mpuAPRW | mpuXN | mpuSize(24) // 16 MB
	case psramBytes >= 8<<20:
		psramRASR = mpuMemCacheWBWA | mpuAPRW | mpuXN | mpuSize(23) // 8 MB
	default:
		psramRASR = 0 // disabled
	}
	setRegion(7, 0x7000_0000, psramRASR)

	// Region 8 (overrides Region 1 at 0x00000000..0x0000001F): NULL pointer dereference trap.
	setRegion(8, 0x0000_0000, mpuDevNoCache|mpuAPNoAcc|mpuXN|mpuSize(5))

	mpu.Mpu.Ctrl.Store(mpu.RegisterCtrlFieldEnableMask)
	cortexm.DSB()
	cortexm.ISB()

	// Enable Cortex-M7 L1 I-Cache and D-Cache if not already active.
	ccr := scb.Scb.Ccr.Load()
	const (
		ccrDC = 1 << 16
		ccrIC = 1 << 17
	)
	if ccr&(ccrIC|ccrDC) != (ccrIC | ccrDC) {
		cmo.Cmo.Iciallu.Store(0)
		cortexm.DSB()
		cortexm.ISB()

		if ccr&ccrDC == 0 {
			invalidateAllDCache()
		}
		scb.Scb.Ccr.Store(ccr | ccrIC | ccrDC)
		cortexm.DSB()
		cortexm.ISB()
	}
}

func invalidateAllDCache() {
	scb.Scb.Csselr.Store(0) // Level 1 data cache
	cortexm.DSB()
	ccsidr := scb.Scb.Ccsidr.Load()
	sets := ((ccsidr >> 13) & 0x7FFF) + 1
	ways := ((ccsidr >> 3) & 0x3FF) + 1
	for set := uint32(0); set < sets; set++ {
		for way := uint32(0); way < ways; way++ {
			cmo.Cmo.Dcisw.Store(((way & 0x3) << 30) | ((set & 0x1FF) << 5))
		}
	}
	cortexm.DSB()
	cortexm.ISB()
}

// InitPSRAM configures FlexSPI2 on GPIO_EMC_22..29 (the external QSPI PSRAM /
// flash pads on Teensy 4.1), probes CS0 and CS1 at 0x70000000, switches any
// detected 8 MB or 16 MB PSRAM chips into 105.6 MHz QPI mode, updates the MPU
// aperture for 0x70000000, and returns the total detected PSRAM size in bytes.
func InitPSRAM() uint32 {
	if sz := atomic.LoadUint32(&detectedPSRAMBytes); sz > 0 {
		return sz
	}

	// Configure IOMUXC pads GPIO_EMC_22..29 for FlexSPI2_A (ALT8 | SION).
	ic := iomuxc.Iomuxc
	ic.Swpadctlpadgpioemc22.Store(0x1B0F9)
	ic.Swpadctlpadgpioemc23.Store(0x110F9)
	ic.Swpadctlpadgpioemc24.Store(0x1B0F9)
	ic.Swpadctlpadgpioemc25.Store(0x100F9)
	ic.Swpadctlpadgpioemc26.Store(0x170F9)
	ic.Swpadctlpadgpioemc27.Store(0x170F9)
	ic.Swpadctlpadgpioemc28.Store(0x170F9)
	ic.Swpadctlpadgpioemc29.Store(0x170F9)

	const alt8SION = 8 | 0x10
	ic.Swmuxctlpadgpioemc22.Store(alt8SION) // FLEXSPI2_A_SS1_B
	ic.Swmuxctlpadgpioemc23.Store(alt8SION) // FLEXSPI2_A_DQS
	ic.Swmuxctlpadgpioemc24.Store(alt8SION) // FLEXSPI2_A_SS0_B
	ic.Swmuxctlpadgpioemc25.Store(alt8SION) // FLEXSPI2_A_SCLK
	ic.Swmuxctlpadgpioemc26.Store(alt8SION) // FLEXSPI2_A_DATA0
	ic.Swmuxctlpadgpioemc27.Store(alt8SION) // FLEXSPI2_A_DATA1
	ic.Swmuxctlpadgpioemc28.Store(alt8SION) // FLEXSPI2_A_DATA2
	ic.Swmuxctlpadgpioemc29.Store(alt8SION) // FLEXSPI2_A_DATA3

	ic.Flexspi2ippinddqsfaselectinput.Store(1)
	ic.Flexspi2ippindiofabit0selectinput.Store(1)
	ic.Flexspi2ippindiofabit1selectinput.Store(1)
	ic.Flexspi2ippindiofabit2selectinput.Store(1)
	ic.Flexspi2ippindiofabit3selectinput.Store(1)
	ic.Flexspi2ippindsckfaselectinput.Store(1)

	// FlexSPI2 root clock = PLL2 (528 MHz) / 5 = 105.6 MHz (CBCMR FLEXSPI2_CLK_SEL=3, FLEXSPI2_PODF=4).
	cbcmr := ccm.Ccm.Cbcmr.Load()
	cbcmr = (cbcmr &^ ((0x3 << 8) | (0x7 << 29))) | (3 << 8) | (4 << 29)
	ccm.Ccm.Cbcmr.Store(cbcmr)
	ccm.Ccm.Ccgr7.StoreBits(3 << 2) // CG1 = FLEXSPI2

	fs := flexspi.Flexspi2
	fs.Mcr0.StoreBits(1 << 1)                                        // MDIS
	fs.Mcr0.Store((0xFF << 24) | (0xFF << 16) | (1 << 4) | (1 << 1)) // AHBGRANTWAIT=0xFF, IPGRANTWAIT=0xFF, RXCLKSRC=1, MDIS=1
	fs.Mcr1.Store(0xFFFF_FFFF)
	fs.Mcr2.Store(0x20 << 24) // RESUMEWAIT=0x20

	fs.Ahbcr.Store(0)
	const rxBufCfg = (1 << 31) | 64 // PREFETCHEN | BUFSZ=64 (512 bytes)
	fs.Ahbrxbuf0cr0.Store(rxBufCfg)
	fs.Ahbrxbuf1cr0.Store(rxBufCfg)
	fs.Ahbrxbuf2cr0.Store(0)
	fs.Ahbrxbuf3cr0.Store(0)

	fs.Iprxfcr.Store(1) // CLRIPRXF
	fs.Iptxfcr.Store(1) // CLRIPTXF
	fs.Inten.Store(0)

	// TCSH=1, TCSS=1; AWRSEQID=6 (write QPI), ARDSEQID=5 (read QPI).
	const flshCR1 = (1 << 5) | 1
	const flshCR2 = (6 << 16) | 5
	fs.Flshcr1[0].Store(flshCR1)
	fs.Flshcr2[0].Store(flshCR2)
	fs.Flshcr1[1].Store(flshCR1)
	fs.Flshcr2[1].Store(flshCR2)

	// Initial 16 MB chip apertures during ID probe.
	fs.Flsha1cr0.Store(16 << 10)
	fs.Flsha2cr0.Store(16 << 10)

	fs.Mcr0.ClearBits(1 << 1) // clear MDIS

	const lutKey = 0x5AF0_5AF0
	fs.Lutkey.Store(lutKey)
	fs.Lutcr.Store(2) // UNLOCK
	for i := 0; i < 64; i++ {
		fs.Lut[i].Store(0)
	}
	fs.Mcr0.StoreBits(1 << 0) // SWRESET
	for fs.Mcr0.Load()&1 != 0 {
	}

	fs.Lutkey.Store(lutKey)
	fs.Lutcr.Store(2) // UNLOCK

	lutInst := func(op, pads, operand uint32) uint32 {
		return ((op & 0x3F) << 10) | ((pads & 0x3) << 8) | (operand & 0xFF)
	}
	const (
		opCmdSDR   = 0x01
		opRAddrSDR = 0x02
		opDummySDR = 0x0C
		opWriteSDR = 0x08
		opReadSDR  = 0x09
		pads1      = 0
		pads4      = 2
	)
	// Seq 0: Exit QPI (0xF5, 4 pads)
	fs.Lut[0].Store(lutInst(opCmdSDR, pads4, 0xF5))
	// Seq 1: Reset Enable (0x66, 1 pad)
	fs.Lut[4].Store(lutInst(opCmdSDR, pads1, 0x66))
	// Seq 2: Reset (0x99, 1 pad)
	fs.Lut[8].Store(lutInst(opCmdSDR, pads1, 0x99))
	// Seq 3: Read ID (0x9F + 24 dummy bits + read, 1 pad)
	fs.Lut[12].Store(lutInst(opCmdSDR, pads1, 0x9F) | (lutInst(opDummySDR, pads1, 24) << 16))
	fs.Lut[13].Store(lutInst(opReadSDR, pads1, 1))
	// Seq 4: Enter QPI (0x35, 1 pad)
	fs.Lut[16].Store(lutInst(opCmdSDR, pads1, 0x35))
	// Seq 5: QPI Fast Read (0xEB + 24-bit addr + 6 dummy cycles + read, 4 pads)
	fs.Lut[20].Store(lutInst(opCmdSDR, pads4, 0xEB) | (lutInst(opRAddrSDR, pads4, 24) << 16))
	fs.Lut[21].Store(lutInst(opDummySDR, pads4, 6) | (lutInst(opReadSDR, pads4, 1) << 16))
	// Seq 6: QPI Write (0x38 + 24-bit addr + write, 4 pads)
	fs.Lut[24].Store(lutInst(opCmdSDR, pads4, 0x38) | (lutInst(opRAddrSDR, pads4, 24) << 16))
	fs.Lut[25].Store(lutInst(opWriteSDR, pads4, 1))

	sizeMB1 := flexspi2ProbeChipMB(0)
	var totalMB uint32
	if sizeMB1 > 0 {
		fs.Flsha1cr0.Store(sizeMB1 << 10)
		flexspi2ExecCmd(4, 0) // enter QPI on CS0
		sizeMB2 := flexspi2ProbeChipMB(sizeMB1 << 20)
		totalMB = sizeMB1 + sizeMB2
		if sizeMB2 > 0 {
			fs.Flsha2cr0.Store(32 << 10)
			flexspi2ExecCmd(4, sizeMB1<<20) // enter QPI on CS1
		} else {
			fs.Flsha1cr0.Store(32 << 10)
			fs.Flsha2cr0.Store(16 << 10)
		}
	}

	totalBytes := totalMB << 20
	atomic.StoreUint32(&detectedPSRAMBytes, totalBytes)
	configureMPUAndCaches(totalBytes)
	return totalBytes
}

func flexspi2ExecCmd(seqID, addr uint32) {
	fs := flexspi.Flexspi2
	fs.Ipcr0.Store(addr)
	fs.Ipcr1.Store(seqID << 16)
	fs.Ipcmd.Store(1)
	for fs.Intr.Load()&1 == 0 {
	}
	fs.Intr.Store(1)
}

func flexspi2ProbeChipMB(addr uint32) uint32 {
	flexspi2ExecCmd(0, addr) // exit QPI
	flexspi2ExecCmd(1, addr) // reset enable
	flexspi2ExecCmd(2, addr) // reset
	DelayMicros(50)

	fs := flexspi.Flexspi2
	fs.Iprxfcr.Store(1) // clear RX FIFO
	fs.Ipcr0.Store(addr)
	fs.Ipcr1.Store((3 << 16) | 4) // seq 3, 4 bytes
	fs.Ipcmd.Store(1)
	for fs.Intr.Load()&1 == 0 {
	}
	id := fs.Rfdr[0].Load()
	fs.Intr.Store(1 | (1 << 5)) // IPCMDDONE | IPRXWA

	switch id & 0xFFFF {
	case 0x5D0D: // AP Memory / Espressif / Lyontek 64 Mbit (8 MB)
		return 8
	case 0x5D9D: // ISSI
		switch (id >> 21) & 0x7 {
		case 0b011:
			return 8
		case 0b100:
			return 16
		}
	}
	return 0
}

// UniqueID returns the factory 64-bit wafer/lot unique ID from OCOTP CFG0/CFG1.
func UniqueID() uint64 {
	lo := ocotp.Ocotp.Cfg0.Load()
	hi := ocotp.Ocotp.Cfg1.Load()
	return uint64(hi)<<32 | uint64(lo)
}

// MACAddress returns the factory IEEE 802.3 48-bit MAC address from OCOTP MAC0/MAC1.
func MACAddress() [6]byte {
	m1 := ocotp.Ocotp.Mac1.Load()
	m0 := ocotp.Ocotp.Mac0.Load()
	return [6]byte{
		byte(m1 >> 8),
		byte(m1),
		byte(m0 >> 24),
		byte(m0 >> 16),
		byte(m0 >> 8),
		byte(m0),
	}
}

// SystemReset triggers a Cortex-M7 system reset via SCB.AIRCR.
func SystemReset() {
	cortexm.SystemReset()
}

// ResetToBootloader detaches USB1 and enters the Teensy HalfKay bootloader via
// `bkpt #251` (which signals the MKL02 bootloader IC monitoring debug halt).
// On HAB-locked chips (OCOTP_CFG5 bit 1), it falls back to the NXP ROM serial
// downloader entry point.
func ResetToBootloader() {
	cortexm.DisableInterrupts()
	if (ccm.Ccm.Ccgr6.Load() & 0x3) != 0 {
		usb1.Usb1.Usbcmd.Store(0)
		usbphy1.Usbphy1.Ctrlset.Store(1 << 31) // SFTRST
	}
	// Clear DEMCR.MON_EN so bkpt #251 signals the MKL02 bootloader IC rather
	// than routing to an on-target DebugMonitorHandler when built with gdbstub.
	demcr := (*uint32)(unsafe.Pointer(uintptr(0xE000_EDFC)))
	volatile.StoreUint32(demcr, volatile.LoadUint32(demcr)&^(1<<16))
	cortexm.DSB()
	if ocotp.Ocotp.Cfg5.Load()&0x02 == 0 {
		for {
			asm.Inline(`bkpt #251`)
		}
	}
	// HAB-locked fallback into NXP Boot ROM SDP loader.
	iomuxc_gpr.IomuxcGpr.Gpr16.Store(0x0020_0003)
	volatile.StoreUint32((*uint32)(unsafe.Pointer(uintptr(0x2020_8000))), 0xEB12_0000)
	cortexm.SystemReset()
}
