//go:build rp2040

package rp2040

import (
	"asm"
	"asm/register"
	"unsafe"
	"volatile"

	"pkg.si-go.dev/chip/arm/cortexm"
)

const (
	RegAliasXOR uintptr = 0x1000
	RegAliasSET uintptr = 0x2000
	RegAliasCLR uintptr = 0x3000

	ClocksBase   uintptr = 0x40008000
	ResetsBase   uintptr = 0x4000C000
	PSMBase      uintptr = 0x40010000
	IOBank0Base  uintptr = 0x40014000
	PadsBank0Base uintptr = 0x4001C000
	XOSCBase     uintptr = 0x40024000
	PLLSysBase   uintptr = 0x40028000
	PLLUSBBase   uintptr = 0x4002C000
	TimerBase    uintptr = 0x40054000
	WatchdogBase uintptr = 0x40058000
	SIOBase      uintptr = 0xD0000000

	ResetBitIOBank0   uint32 = 1 << 5
	ResetBitPadsBank0 uint32 = 1 << 8
	ResetBitPLLSys    uint32 = 1 << 12
	ResetBitPLLUSB    uint32 = 1 << 13
	ResetBitTimer     uint32 = 1 << 21
	ResetBitUART0     uint32 = 1 << 22
	ResetBitUART1     uint32 = 1 << 23
	ResetBitUSBCTRL   uint32 = 1 << 24

	// Default Raspberry Pi Pico onboard LED GPIO pin.
	DefaultLEDPin uint8 = 25
)

func regPtr(base, off uintptr) *uint32 {
	return (*uint32)(unsafe.Pointer(base + off))
}

// UnresetPeripheral releases resetMask in RESETS.RESET and waits for RESET_DONE.
func UnresetPeripheral(resetMask uint32) {
	volatile.StoreUint32(regPtr(ResetsBase+RegAliasCLR, 0x00), resetMask)
	for (volatile.LoadUint32(regPtr(ResetsBase, 0x08)) & resetMask) != resetMask {
	}
}

// ResetPeripheral pulses RESETS.RESET for resetMask and waits for RESET_DONE.
func ResetPeripheral(resetMask uint32) {
	volatile.StoreUint32(regPtr(ResetsBase+RegAliasSET, 0x00), resetMask)
	cortexm.DSB()
	UnresetPeripheral(resetMask)
}

func initPLL(pllBase uintptr, resetBit uint32, refDiv, fbDiv, postDiv1, postDiv2 uint32) {
	ResetPeripheral(resetBit)

	// Load reference divider and feedback multiplier.
	volatile.StoreUint32(regPtr(pllBase, 0x00), refDiv)
	volatile.StoreUint32(regPtr(pllBase, 0x08), fbDiv)

	// Power up VCO + main PLL (clear PD bit 0 and VCOPD bit 5).
	volatile.StoreUint32(regPtr(pllBase+RegAliasCLR, 0x04), (1<<0)|(1<<5))

	// Wait for PLL lock (CS bit 31).
	for (volatile.LoadUint32(regPtr(pllBase, 0x00)) & (1 << 31)) == 0 {
	}

	// Configure post-dividers and power them on (clear POSTDIVPD bit 3).
	volatile.StoreUint32(regPtr(pllBase, 0x0C), (postDiv1<<16)|(postDiv2<<12))
	volatile.StoreUint32(regPtr(pllBase+RegAliasCLR, 0x04), 1<<3)
}

//sigo:export _postinit
func postinit() {
	// 1. Start 12 MHz crystal oscillator (XOSC).
	volatile.StoreUint32(regPtr(XOSCBase, 0x0C), 47)         // ~1 ms startup delay
	volatile.StoreUint32(regPtr(XOSCBase, 0x00), 0x00FABAA0) // ENABLE + 1_15MHZ
	for (volatile.LoadUint32(regPtr(XOSCBase, 0x04)) & (1 << 31)) == 0 {
	}

	// 2. Switch clk_sys cleanly onto clk_ref before reconfiguring PLL_SYS.
	volatile.StoreUint32(regPtr(ClocksBase+RegAliasCLR, 0x3C), 0x3)
	for (volatile.LoadUint32(regPtr(ClocksBase, 0x44)) & 0x1) == 0 {
	}

	// 3. Switch clk_ref to XOSC (12 MHz, SRC = 0x2).
	volatile.StoreUint32(regPtr(ClocksBase, 0x30), 0x2)
	for (volatile.LoadUint32(regPtr(ClocksBase, 0x38)) & (1 << 2)) == 0 {
	}
	volatile.StoreUint32(regPtr(ClocksBase, 0x34), 1<<8)

	// 4. Configure PLL_SYS = 125 MHz (12 MHz * 125 / 6 / 2) and PLL_USB = 48 MHz (12 MHz * 100 / 5 / 5).
	initPLL(PLLSysBase, ResetBitPLLSys, 1, 125, 6, 2)
	initPLL(PLLUSBBase, ResetBitPLLUSB, 1, 100, 5, 5)

	// 5. Switch clk_sys to PLL_SYS (125 MHz: AUXSRC = 0, SRC = 1).
	volatile.StoreUint32(regPtr(ClocksBase, 0x40), 1<<8)
	volatile.StoreUint32(regPtr(ClocksBase, 0x3C), 0x1)
	for (volatile.LoadUint32(regPtr(ClocksBase, 0x44)) & (1 << 1)) == 0 {
	}

	// 6. Enable clk_usb = 48 MHz (PLL_USB, AUXSRC = 0, ENABLE = bit 11).
	volatile.StoreUint32(regPtr(ClocksBase, 0x58), 1<<8)
	volatile.StoreUint32(regPtr(ClocksBase, 0x54), 1<<11)

	// 7. Enable clk_peri = 125 MHz (clk_sys, AUXSRC = 0, ENABLE = bit 11).
	volatile.StoreUint32(regPtr(ClocksBase, 0x48), 1<<11)

	// 8. Enable 1 MHz watchdog tick (12 cycles of 12 MHz clk_ref) so TIMER ticks at 1 us.
	volatile.StoreUint32(regPtr(WatchdogBase, 0x2C), (1<<9)|12)

	// 9. Unreset GPIO banks and 64-bit microsecond timer.
	UnresetPeripheral(ResetBitIOBank0 | ResetBitPadsBank0 | ResetBitTimer)

	cortexm.SysTickFrequency = 125_000_000
}

// HardwareCoreID returns 0 on Core 0 and 1 on Core 1 via single-cycle SIO.CPUID.
func HardwareCoreID() uint32 {
	return volatile.LoadUint32(regPtr(SIOBase, 0x000))
}

// Micros returns the current 32-bit microsecond timestamp from TIMER.TIMERAWL.
func Micros() uint32 {
	return volatile.LoadUint32(regPtr(TimerBase, 0x28))
}

// SetPinOutput configures GPIO pin (0..29) for SIO software-controlled output.
func SetPinOutput(pin uint8) {
	if pin >= 30 {
		return
	}
	mask := uint32(1) << pin
	volatile.StoreUint32(regPtr(SIOBase, 0x028), mask) // GPIO_OE_CLR
	volatile.StoreUint32(regPtr(SIOBase, 0x018), mask) // GPIO_OUT_CLR
	// IO_BANK0 GPIOx_CTRL (+0x04 + 8*pin): FUNCSEL = 5 (SIO).
	volatile.StoreUint32(regPtr(IOBank0Base, uintptr(pin)*8+0x04), 5)
	// PADS_BANK0 GPIOx (+0x04 + 4*pin): clear OD (bit 7), enable IE (bit 6), 4mA drive (1<<4).
	volatile.StoreUint32(regPtr(PadsBank0Base, uintptr(pin)*4+0x04), (1<<6)|(1<<4))
	volatile.StoreUint32(regPtr(SIOBase, 0x024), mask) // GPIO_OE_SET
}

// WritePin drives GPIO pin high or low via single-cycle SIO.
func WritePin(pin uint8, high bool) {
	if pin >= 30 {
		return
	}
	mask := uint32(1) << pin
	if high {
		volatile.StoreUint32(regPtr(SIOBase, 0x014), mask)
	} else {
		volatile.StoreUint32(regPtr(SIOBase, 0x018), mask)
	}
}

// TogglePin toggles GPIO pin atomically via SIO.GPIO_OUT_XOR.
func TogglePin(pin uint8) {
	if pin >= 30 {
		return
	}
	volatile.StoreUint32(regPtr(SIOBase, 0x01C), uint32(1)<<pin)
}

// ResetUSBBoot halts Core 1 cleanly and invokes the RP2040 Bootrom's
// reset_usb_boot(usbActivityGpioPinMask, disableInterfaceMask) routine to
// reboot into the RPI-RP2 UF2 / PICOBOOT USB bootloader.
func ResetUSBBoot(usbActivityPinMask, disableInterfaceMask uint32) {
	cortexm.DisableInterrupts()

	// Reset Core 1 back into its Bootrom sleep loop via PSM.FRCE_OFF bit 16 (PROC1).
	const psmProc1Bit uint32 = 1 << 16
	volatile.StoreUint32(regPtr(PSMBase+RegAliasSET, 0x04), psmProc1Bit)
	for i := 0; i < 64; i++ {
		asm.Inline(`nop`)
	}
	volatile.StoreUint32(regPtr(PSMBase+RegAliasCLR, 0x04), psmProc1Bit)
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
