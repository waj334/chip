//go:build rp2040

package rp2040

import (
	"asm"
	"asm/register"
	"unsafe"
	"volatile"

	"pkg.si-go.dev/chip/arm/cortexm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2040/reg/clocks"
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2040/reg/pll_sys"
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2040/reg/psm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2040/reg/resets"
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2040/reg/sio"
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2040/reg/timer"
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2040/reg/watchdog"
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2040/reg/xosc"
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
	ResetBitPLLSys    = resets.RegisterResetFieldPllsysMask
	ResetBitPLLUSB    = resets.RegisterResetFieldPllusbMask
	ResetBitPWM       = resets.RegisterResetFieldPwmMask
	ResetBitRTC       = resets.RegisterResetFieldRtcMask
	ResetBitSPI0      = resets.RegisterResetFieldSpi0Mask
	ResetBitSPI1      = resets.RegisterResetFieldSpi1Mask
	ResetBitSysinfo   = resets.RegisterResetFieldSysinfoMask
	ResetBitTimer     = resets.RegisterResetFieldTimerMask
	ResetBitUART0     = resets.RegisterResetFieldUart0Mask
	ResetBitUART1     = resets.RegisterResetFieldUart1Mask
	ResetBitUSBCTRL   = resets.RegisterResetFieldUsbctrlMask
)

const (
	// XOSCFrequencyHz is the crystal fitted on Raspberry Pi reference designs.
	XOSCFrequencyHz = 12_000_000
	// SysFrequencyHz is clk_sys (and clk_peri) after postinit: PLL_SYS 1500 MHz / 6 / 2.
	SysFrequencyHz = 125_000_000
	// USBFrequencyHz is clk_usb / clk_adc after postinit: PLL_USB 1200 MHz / 5 / 5.
	USBFrequencyHz = 48_000_000
	// PeriFrequencyHz is the clock feeding UART and SPI.
	PeriFrequencyHz = SysFrequencyHz
	// RTCFrequencyHz is clk_rtc after postinit: clk_usb / 1024.
	RTCFrequencyHz = USBFrequencyHz / 1024
)

// Alias returns ptr offset into one of the SET/CLR/XOR register aliases.
func Alias[T any](ptr *T, alias uintptr) *uint32 {
	return (*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(ptr)) + alias))
}

// ResetPeripheral asserts then releases the reset for every block in mask.
func ResetPeripheral(mask uint32) {
	volatile.StoreUint32(Alias(&resets.Resets.Reset, RegAliasSET), mask)
	cortexm.DSB()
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
// clk_ref = XOSC 12 MHz, clk_sys = clk_peri = 125 MHz, clk_usb = clk_adc =
// 48 MHz, clk_rtc = 46875 Hz, and a 1 MHz tick for TIMER and the watchdog.
//
//sigo:export _postinit
func postinit() {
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

	// 3. PLL_SYS = 12 MHz * 125 / 6 / 2 = 125 MHz, PLL_USB = 12 MHz * 100 / 5 / 5 = 48 MHz.
	initPLLs([2]pllConfig{
		{resetMask: ResetBitPLLSys, refdiv: 1, fbdiv: 125, postdiv1: 6, postdiv2: 2},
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

	// 6. clk_peri = clk_sys; clk_usb = clk_adc = PLL_USB; clk_rtc = PLL_USB / 1024.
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

	c.Clkrtcctrl.SetEnable(false)
	c.Clkrtcdiv.SetInt(USBFrequencyHz / RTCFrequencyHz)
	c.Clkrtcdiv.SetFrac(0)
	c.Clkrtcctrl.SetAuxsrc(clocks.RegisterClkrtcctrlFieldAuxsrcEnumClksrc_pll_usb)
	c.Clkrtcctrl.SetEnable(true)

	// 7. 1 MHz tick (clk_ref / 12) for TIMER and the watchdog.
	watchdog.Watchdog.Tick.SetCycles(XOSCFrequencyHz / 1_000_000)
	watchdog.Watchdog.Tick.SetEnable(true)

	// 8. Bring GPIO and the microsecond timer out of reset.
	UnresetPeripheral(ResetBitIOBank0 | ResetBitPadsBank0 | ResetBitTimer)

	cortexm.SysTickFrequency = SysFrequencyHz
}

// HardwareCoreID returns 0 on Core 0 and 1 on Core 1.
func HardwareCoreID() uint32 {
	return sio.Sio.Cpuid.Load()
}

// Micros returns the low 32 bits of the free-running TIMER microsecond counter.
func Micros() uint32 {
	return timer.Timer.Timerawl.Load()
}

// ResetUSBBoot halts Core 1 cleanly and invokes the RP2040 Bootrom's
// reset_usb_boot(usbActivityGpioPinMask, disableInterfaceMask) routine to
// reboot into the RPI-RP2 UF2 / PICOBOOT USB bootloader.
func ResetUSBBoot(usbActivityPinMask, disableInterfaceMask uint32) {
	cortexm.DisableInterrupts()

	// Reset Core 1 back into its Bootrom sleep loop via PSM.FRCE_OFF bit 16 (PROC1).
	const psmProc1Bit = psm.RegisterFrceoffFieldProc1Mask
	volatile.StoreUint32(Alias(&psm.Psm.Frceoff, RegAliasSET), psmProc1Bit)
	for i := 0; i < 64; i++ {
		asm.Inline(`nop`)
	}
	volatile.StoreUint32(Alias(&psm.Psm.Frceoff, RegAliasCLR), psmProc1Bit)
	cortexm.DSB()

	// Bootrom header at 0x00000014 holds uint16 pointer to rom_func_table, and
	// 0x00000018 holds uint16 pointer to rom_table_lookup(table, code).
	funcTable := uintptr(*(*uint16)(unsafe.Pointer(uintptr(0x00000014))))
	lookupFn := uintptr(*(*uint16)(unsafe.Pointer(uintptr(0x00000018))))
	code := uint32('U') | (uint32('B') << 8)

	var resetFn uintptr
	asm.Inline(`
		mov r0, {{funcTable}}
		mov r1, {{code}}
		blx {{lookupFn}}
		mov {{resetFn}}, r0
	`,
		asm.In(funcTable),
		asm.In(code),
		asm.In(lookupFn),
		asm.Out(&resetFn),
		asm.Clobber(register.R0),
		asm.Clobber(register.R1),
		asm.Clobber(register.R2),
		asm.Clobber(register.R3),
		asm.Clobber(register.LR),
		asm.Clobber(register.CC),
		asm.Clobber(register.Memory),
	)

	asm.Inline(`
		mov r0, {{usbActivityPinMask}}
		mov r1, {{disableInterfaceMask}}
		bx {{resetFn}}
	`,
		asm.In(usbActivityPinMask),
		asm.In(disableInterfaceMask),
		asm.In(resetFn),
		asm.Clobber(register.R0),
		asm.Clobber(register.R1),
		asm.Clobber(register.Memory),
	)

	for {
		cortexm.WFI()
	}
}
