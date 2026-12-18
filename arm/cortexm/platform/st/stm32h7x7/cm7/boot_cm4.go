//go:build stm32h7x7 && cm7

package stm32h7x7

import (
	"unsafe"
	"volatile"

	"pkg.si-go.dev/chip/arm/cortexm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7/reg/flash"
)

// The Cortex-M4's boot addresses (RM0399 4.9.19 and 4.9.20). The generated
// flash register block follows the single-core STM32H743, where these
// offsets are reserved.
const (
	flashBoot4CurOff uintptr = 0x048 // FLASH_BOOT4_CURR: in effect
	flashBoot4PrgOff uintptr = 0x04C // FLASH_BOOT4_PRGR: to program

	// BOOT_CM4_ADD0, bits 15:0: bits 31:16 of the address the Cortex-M4
	// boots from with the BOOT pin low. BOOT_CM4_ADD1, bits 31:16, is the
	// BOOT pin high case, the system bootloader's, and is left alone.
	bootCM4Add0Mask uint32 = 0xFFFF

	optKey1 uint32 = 0x08192A3B
	optKey2 uint32 = 0x4C5D6E7F
)

func flashBoot4(off uintptr) *uint32 {
	return (*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(flash.Flash)) + off))
}

// CM4BootAddress returns the address the Cortex-M4 boots from with the BOOT
// pin low: the option byte BOOT_CM4_ADD0.
func CM4BootAddress() uintptr {
	return uintptr(volatile.LoadUint32(flashBoot4(flashBoot4CurOff))&bootCM4Add0Mask) << 16
}

// SetCM4BootAddress makes the Cortex-M4 boot from addr, the start of its
// image (its vector table), with the BOOT pin low. addr must be 64 KiB
// aligned; keep it on a 128 KiB flash sector boundary so the two images
// never share a sector.
//
// When the option byte BOOT_CM4_ADD0 already holds addr, it returns at once:
// option bytes are only written when they change. Otherwise it programs
// BOOT_CM4_ADD0 and resets the system, so both cores start over from the new
// option bytes; it does not return. Call it before BootCM4.
//
// It panics if addr isn't aligned, or if the flash refuses the change
// (RDP level 2 allows none).
func SetCM4BootAddress(addr uintptr) {
	if addr&0xFFFF != 0 || addr>>32 != 0 {
		panic("stm32h7x7: Cortex-M4 boot address isn't 64 KiB aligned")
	}
	want := uint32(addr >> 16)
	cur := flashBoot4(flashBoot4CurOff)
	if volatile.LoadUint32(cur)&bootCM4Add0Mask == want {
		return
	}

	// RM0399 4.4.3: unlock FLASH_OPTCR (unlocking it twice would lock it
	// until reset), write the _PRG register, start the change and wait.
	regs := &flash.Flash.Bank[0]
	for regs.Optsrcur.GetOptbusy() {
	}
	if regs.Optcr.GetOptlock() {
		regs.Optkeyr.Store(optKey1)
		regs.Optkeyr.Store(optKey2)
	}
	prg := flashBoot4(flashBoot4PrgOff)
	volatile.StoreUint32(prg, volatile.LoadUint32(prg)&^bootCM4Add0Mask|want)
	regs.Optcr.SetOptstart()
	for regs.Optsrcur.GetOptbusy() {
	}
	failed := regs.Optsrcur.GetOptchangeerr()
	if failed {
		regs.Optccr.ClearClroptchangeerr()
	}
	regs.Optcr.SetOptlock()

	// The option bytes are reloaded once the change completes.
	if failed || volatile.LoadUint32(cur)&bootCM4Add0Mask != want {
		panic("stm32h7x7: the flash refused the Cortex-M4 boot address (BOOT_CM4_ADD0)")
	}
	cortexm.SystemReset()
}
