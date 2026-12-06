//go:build rp2350

package rp2350

import (
	"unsafe"
	"volatile"

	"pkg.si-go.dev/chip/platform/raspberrypi/rp2350/reg/clocks"
	"pkg.si-go.dev/chip/platform/raspberrypi/rp2350/reg/pll_sys"
	"pkg.si-go.dev/chip/platform/raspberrypi/rp2350/reg/resets"
	"pkg.si-go.dev/chip/platform/raspberrypi/rp2350/reg/sio"
	"pkg.si-go.dev/chip/platform/raspberrypi/rp2350/reg/ticks"
	"pkg.si-go.dev/chip/platform/raspberrypi/rp2350/reg/timer0"
	"pkg.si-go.dev/chip/platform/raspberrypi/rp2350/reg/xosc"
)

// Atomic register aliases available on every APB/AHB peripheral.
const (
	RegAliasXOR uintptr = 0x1000
	RegAliasSET uintptr = 0x2000
	RegAliasCLR uintptr = 0x3000
)

// Peripheral reset masks for ResetPeripheral / UnresetPeripheral.
const (
	ResetBitADC       = resets.RegisterResetFieldAdcMask
	ResetBitDMA       = resets.RegisterResetFieldDmaMask
	ResetBitI2C0      = resets.RegisterResetFieldI2c0Mask
	ResetBitI2C1      = resets.RegisterResetFieldI2c1Mask
	ResetBitIOBank0   = resets.RegisterResetFieldIobank0Mask
	ResetBitPadsBank0 = resets.RegisterResetFieldPadsbank0Mask
	ResetBitPIO0      = resets.RegisterResetFieldPio0Mask
	ResetBitPIO1      = resets.RegisterResetFieldPio1Mask
	ResetBitPIO2      = resets.RegisterResetFieldPio2Mask
	ResetBitPLLSys    = resets.RegisterResetFieldPllsysMask
	ResetBitPLLUSB    = resets.RegisterResetFieldPllusbMask
	ResetBitPWM       = resets.RegisterResetFieldPwmMask
	ResetBitSHA256    = resets.RegisterResetFieldSha256Mask
	ResetBitSPI0      = resets.RegisterResetFieldSpi0Mask
	ResetBitSPI1      = resets.RegisterResetFieldSpi1Mask
	ResetBitSysinfo   = resets.RegisterResetFieldSysinfoMask
	ResetBitTimer0    = resets.RegisterResetFieldTimer0Mask
	ResetBitTimer1    = resets.RegisterResetFieldTimer1Mask
	ResetBitTRNG      = resets.RegisterResetFieldTrngMask
	ResetBitUART0     = resets.RegisterResetFieldUart0Mask
	ResetBitUART1     = resets.RegisterResetFieldUart1Mask
	ResetBitUSBCTRL   = resets.RegisterResetFieldUsbctrlMask
)

const (
	// XOSCFrequencyHz is the crystal fitted on Raspberry Pi reference designs.
	XOSCFrequencyHz = 12_000_000
	// SysFrequencyHz is clk_sys (and clk_peri) after postinit: PLL_SYS 1500 MHz / 5 / 2.
	SysFrequencyHz = 150_000_000
	// USBFrequencyHz is clk_usb / clk_adc after postinit: PLL_USB 1200 MHz / 5 / 5.
	USBFrequencyHz = 48_000_000
	// PeriFrequencyHz is the clock feeding UART and SPI.
	PeriFrequencyHz = SysFrequencyHz
)

// Alias returns ptr offset into one of the SET/CLR/XOR register aliases.
func Alias[T any](ptr *T, alias uintptr) *uint32 {
	return (*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(ptr)) + alias))
}

// ResetPeripheral asserts then releases the reset for every block in mask.
func ResetPeripheral(mask uint32) {
	volatile.StoreUint32(Alias(&resets.Resets.Reset, RegAliasSET), mask)
	DSB()
	UnresetPeripheral(mask)
}

// UnresetPeripheral releases the reset for every block in mask and waits for RESET_DONE.
func UnresetPeripheral(mask uint32) {
	volatile.StoreUint32(Alias(&resets.Resets.Reset, RegAliasCLR), mask)
	for resets.Resets.Resetdone.Load()&mask != mask {
	}
}

// pllConfig describes one PLL: out = 12 MHz / refdiv * fbdiv / postdiv1 / postdiv2.
type pllConfig struct {
	resetMask          uint32
	refdiv             uint8
	fbdiv              uint16
	postdiv1, postdiv2 uint8
}

func initPLLs(cfgs [2]pllConfig) {
	for i, cfg := range cfgs {
		pll := pll_sys.Instances[i]
		ResetPeripheral(cfg.resetMask)
		pll.Cs.SetRefdiv(cfg.refdiv)
		pll.Fbdivint.SetFbdivint(cfg.fbdiv)
		// Power up the main PLL and VCO, then wait for lock.
		pll.Pwr.SetPd(false)
		pll.Pwr.SetVcopd(false)
		for !pll.Cs.GetLock() {
		}
		pll.Prim.SetPostdiv1(cfg.postdiv1)
		pll.Prim.SetPostdiv2(cfg.postdiv2)
		pll.Pwr.SetPostdivpd(false)
	}
}

// postinit brings the clock tree up to the Raspberry Pi SDK defaults:
// clk_ref = XOSC 12 MHz, clk_sys = clk_peri = 150 MHz, clk_usb = clk_adc = 48 MHz,
// and 1 MHz ticks for TIMER0, TIMER1, the watchdog, and (on Hazard3) MTIME.
//
//sigo:export _postinit
func postinit() {
	archPreClockInit()
	if HardwareCoreID() != 0 {
		// In AMP configurations, Core 0 has already configured XOSC, PLLs,
		// system/USB clocks, and shared peripherals; only run per-core/ISA setup.
		archPostClockInit()
		return
	}

	c := clocks.Clocks

	// 1. Start the 12 MHz crystal oscillator (~1 ms startup delay).
	xosc.Xosc.Startup.SetDelay(47)
	xosc.Xosc.Ctrl.SetFreqrange(xosc.RegisterCtrlFieldFreqrangeEnum1_15mhz)
	xosc.Xosc.Ctrl.SetEnable(xosc.RegisterCtrlFieldEnableEnumEnable)
	for !xosc.Xosc.Status.GetStable() {
	}

	// 2. Move clk_sys and clk_ref onto glitchless sources before touching the PLLs.
	c.Clksysctrl.SetSrc(clocks.RegisterClksysctrlFieldSrcEnumClk_ref)
	for c.Clksysselected.Load()&0x1 == 0 {
	}
	c.Clkrefctrl.SetSrc(clocks.RegisterClkrefctrlFieldSrcEnumRosc_clksrc_ph)
	for c.Clkrefselected.Load()&0x1 == 0 {
	}

	// 3. PLL_SYS = 12 MHz * 125 / 5 / 2 = 150 MHz, PLL_USB = 12 MHz * 100 / 5 / 5 = 48 MHz.
	initPLLs([2]pllConfig{
		{resetMask: ResetBitPLLSys, refdiv: 1, fbdiv: 125, postdiv1: 5, postdiv2: 2},
		{resetMask: ResetBitPLLUSB, refdiv: 1, fbdiv: 100, postdiv1: 5, postdiv2: 5},
	})

	// 4. clk_ref = XOSC / 1.
	c.Clkrefdiv.SetInt(1)
	c.Clkrefctrl.SetSrc(clocks.RegisterClkrefctrlFieldSrcEnumXosc_clksrc)
	for c.Clkrefselected.Load()&(1<<2) == 0 {
	}

	// 5. clk_sys = PLL_SYS / 1 via the aux mux.
	c.Clksysdiv.SetInt(1)
	c.Clksysdiv.SetFrac(0)
	c.Clksysctrl.SetAuxsrc(clocks.RegisterClksysctrlFieldAuxsrcEnumClksrc_pll_sys)
	c.Clksysctrl.SetSrc(clocks.RegisterClksysctrlFieldSrcEnumClksrc_clk_sys_aux)
	for c.Clksysselected.Load()&(1<<1) == 0 {
	}

	// 6. clk_peri = clk_sys, clk_usb = clk_adc = PLL_USB.
	c.Clkperictrl.SetEnable(false)
	c.Clkperictrl.SetAuxsrc(clocks.RegisterClkperictrlFieldAuxsrcEnumClk_sys)
	c.Clkperictrl.SetEnable(true)

	c.Clkusbctrl.SetEnable(false)
	c.Clkusbdiv.SetInt(1)
	c.Clkusbctrl.SetAuxsrc(clocks.RegisterClkusbctrlFieldAuxsrcEnumClksrc_pll_usb)
	c.Clkusbctrl.SetEnable(true)

	c.Clkadcctrl.SetEnable(false)
	c.Clkadcdiv.SetInt(1)
	c.Clkadcctrl.SetAuxsrc(clocks.RegisterClkadcctrlFieldAuxsrcEnumClksrc_pll_usb)
	c.Clkadcctrl.SetEnable(true)

	// 7. 1 MHz tick generators (clk_ref / 12) for TIMER0, TIMER1 and the watchdog.
	const tickCycles = XOSCFrequencyHz / 1_000_000
	ticks.Ticks.Timer0cycles.SetTimer0cycles(tickCycles)
	ticks.Ticks.Timer0ctrl.SetEnable(true)
	ticks.Ticks.Timer1cycles.SetTimer1cycles(tickCycles)
	ticks.Ticks.Timer1ctrl.SetEnable(true)
	ticks.Ticks.Watchdogcycles.SetWatchdogcycles(tickCycles)
	ticks.Ticks.Watchdogctrl.SetEnable(true)

	// 8. Bring GPIO and the microsecond timer out of reset.
	UnresetPeripheral(ResetBitIOBank0 | ResetBitPadsBank0 | ResetBitTimer0)

	archPostClockInit()
}

// HardwareCoreID returns 0 on Core 0 and 1 on Core 1.
func HardwareCoreID() uint32 {
	return sio.Sio.Cpuid.Load()
}

// Micros returns the low 32 bits of the free-running TIMER0 microsecond counter.
func Micros() uint32 {
	return timer0.Timer0.Timerawl.Load()
}

const (
	romFuncReboot     uint32 = uint32('R') | uint32('B')<<8
	rebootTypeBootsel uint32 = 0x2
)

// ResetUSBBoot error codes, returned when the bootrom did not reboot.
const (
	ErrRebootLookup  int32 = -1000
	ErrRebootTimeout int32 = -1001
)
