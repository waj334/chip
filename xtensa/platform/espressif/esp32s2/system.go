//go:build esp32s2

package esp32s2

import (
	"volatile"

	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32s2/reg/rtc_cntl"
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32s2/reg/timg0"
)

const (
	// Write-protect keys of the watchdog configuration registers.
	wdtWriteKey = 0x50D83AA1
	swdWriteKey = 0x8F1D312A
)

// disableWatchdogs stops the watchdogs the ROM and the bootloader leave
// running: the RTC watchdog, the super watchdog (which can only be fed or
// set to feed itself) and both timer groups' main watchdogs.
func disableWatchdogs() {
	rtc := rtc_cntl.RtcCntl
	rtc.Wdtwprotect.Store(wdtWriteKey)
	rtc.Wdtconfig0.Store(0)
	rtc.Wdtwprotect.Store(0)

	rtc.Swdwprotect.Store(swdWriteKey)
	rtc.Swdconf.StoreBits(rtc_cntl.RegisterSwdconfFieldSwdautofeedenMask)
	rtc.Swdwprotect.Store(0)

	timg0.Timg0.Wdtwprotect.Store(wdtWriteKey)
	timg0.Timg0.Wdtconfig0.Store(0)
	timg0.Timg0.Wdtwprotect.Store(0)

	timg0.Timg1.Wdtwprotect.Store(wdtWriteKey)
	timg0.Timg1.Wdtconfig0.Store(0)
	timg0.Timg1.Wdtwprotect.Store(0)
}

//sigo:extern ets_get_cpu_frequency
func romGetCPUFrequency() uint32

//sigo:extern ets_update_cpu_frequency
func romUpdateCPUFrequency(mhz uint32)

// cpuFrequency returns the core clock in Hz, as the ROM records it (CCOUNT
// counts at this rate).
func cpuFrequency() uint32 {
	return romGetCPUFrequency() * 1_000_000
}

const (
	systemCPUPerConf = systemBase + 0x18
	systemSysclkConf = systemBase + 0x8C
	cpuPeriodSelMask = 3
	cpuPeriodSel160  = 1 // with either PLL frequency (320 or 480 MHz)
	socClkSelShift   = 10
	socClkSelMask    = 3
	socClkSelPLL     = 1
	defaultCPUMHz    = 160
	bootloaderCPUMHz = 80
)

// raiseCPUClock moves the core from the bootloader's 80 MHz to 160 MHz,
// ESP-IDF's default for the S2. Both run at the same core voltage; 240 MHz
// needs a higher one, so it is left alone. It runs before the core timer's
// rate is derived from the clock.
func raiseCPUClock() {
	sysclk := volatile.LoadUint32(reg32(systemSysclkConf))
	if sysclk>>socClkSelShift&socClkSelMask != socClkSelPLL || romGetCPUFrequency() != bootloaderCPUMHz {
		return
	}
	v := volatile.LoadUint32(reg32(systemCPUPerConf))
	volatile.StoreUint32(reg32(systemCPUPerConf), v&^cpuPeriodSelMask|cpuPeriodSel160)
	romUpdateCPUFrequency(defaultCPUMHz)
}

// System timer: one 64-bit counter. It counts APB cycles (80 MHz) from the
// PLL and adds two per crystal cycle (40 MHz) otherwise, so it advances at
// 80 MHz whichever clock the CPU runs from (ESP-IDF configures it the same
// way).
const (
	systimerBase      = 0x3F42_3000
	systimerConf      = systimerBase + 0x00
	systimerStep      = systimerBase + 0x10
	systimerUnit0Op   = systimerBase + 0x38
	systimerUnit0Hi   = systimerBase + 0x3C
	systimerUnit0Lo   = systimerBase + 0x40
	systimerClkEn     = 1 << 31
	systimerUpdate    = 1 << 31
	systimerValid     = 1 << 30
	systimerXtalStep  = 2
	systimerPLLStep   = 1
	systimerPLLShift  = 10
	// SystimerFrequency is the system timer's count rate.
	SystimerFrequency = 80_000_000
)

// startSystimer makes sure the counter runs at SystimerFrequency. It only
// writes registers, so it runs in _preinit.
func startSystimer() {
	if !PeriphSystimer.Enabled() {
		clk, rst, mask := PeriphSystimer.regs()
		volatile.StoreUint32(clk, volatile.LoadUint32(clk)|mask)
		volatile.StoreUint32(rst, volatile.LoadUint32(rst)&^mask)
	}
	volatile.StoreUint32(reg32(systimerStep), systimerPLLStep<<systimerPLLShift|systimerXtalStep)
	conf := reg32(systimerConf)
	volatile.StoreUint32(conf, volatile.LoadUint32(conf)|systimerClkEn)
}

// Ticks returns the system timer count (80 MHz, 64 bits).
func Ticks() uint64 {
	state := Lock()
	volatile.StoreUint32(reg32(systimerUnit0Op), systimerUpdate)
	for volatile.LoadUint32(reg32(systimerUnit0Op))&systimerValid == 0 {
	}
	hi := volatile.LoadUint32(reg32(systimerUnit0Hi))
	lo := volatile.LoadUint32(reg32(systimerUnit0Lo))
	Unlock(state)
	return uint64(hi)<<32 | uint64(lo)
}

// nanotime is the runtime's clock: the system timer, so time keeps step
// with the hardware even when scheduler ticks are missed while interrupts
// are masked (lx's default counts ticks).
//
//sigo:export nanotime runtime.nanotime
func nanotime() uint64 {
	return Ticks() * 1000 / (SystimerFrequency / 1_000_000)
}

// Micros returns microseconds since boot from the system timer.
func Micros() uint64 {
	return Ticks() / (SystimerFrequency / 1_000_000)
}

// DelayMicros busy-waits for us microseconds.
func DelayMicros(us uint32) {
	end := Ticks() + uint64(us)*(SystimerFrequency/1_000_000)
	for Ticks() < end {
	}
}

const (
	rtcOptions0 = 0x3F40_8000
	rtcUSBConf  = 0x3F40_810C
	rtcOptions1 = 0x3F40_8128

	swSysRst              = 1 << 31
	forceDownloadBoot     = 1 << 0
	rtcUSBResetDisable    = 1 << 17
	rtcIOMuxResetDisable  = 1 << 18
)

// SystemReset resets the chip (digital system and CPU) through the RTC
// controller; the bootloader runs again.
func SystemReset() {
	volatile.StoreUint32(reg32(rtcUSBConf), volatile.LoadUint32(reg32(rtcUSBConf))&^(rtcUSBResetDisable|rtcIOMuxResetDisable))
	volatile.StoreUint32(reg32(rtcOptions0), volatile.LoadUint32(reg32(rtcOptions0))|swSysRst)
	for {
	}
}

// ResetToBootloader resets the chip into the ROM's download mode, where the
// USB-CDC (or UART) serial loader waits for a flasher, as holding GPIO0 low
// at reset does. The flag survives the reset; the ROM clears it.
func ResetToBootloader() {
	volatile.StoreUint32(reg32(rtcOptions1), volatile.LoadUint32(reg32(rtcOptions1))|forceDownloadBoot)
	SystemReset()
}
