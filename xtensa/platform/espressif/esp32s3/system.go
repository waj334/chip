//go:build esp32s3

package esp32s3

import (
	"volatile"

	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32s3/reg/rtc_cntl"
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32s3/reg/timg0"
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
	systemCPUPerConf = 0x600C_0010
	systemSysclkConf = 0x600C_0060
	cpuPeriodSelMask = 3
	cpuPeriodSel160  = 1 // with either PLL frequency (320 or 480 MHz)
	socClkSelShift   = 10
	socClkSelMask    = 3
	socClkSelPLL     = 1
	defaultCPUMHz    = 160
	bootloaderCPUMHz = 80
)

// raiseCPUClock moves the core from the bootloader's 80 MHz to 160 MHz,
// ESP-IDF's default for the S3. Both run at the same core voltage; 240 MHz
// needs a higher one, set from eFuse calibration, so it is left alone. It
// runs before the core timer's rate is derived from the clock.
func raiseCPUClock() {
	sysclk := volatile.LoadUint32(reg32(systemSysclkConf))
	if sysclk>>socClkSelShift&socClkSelMask != socClkSelPLL || romGetCPUFrequency() != bootloaderCPUMHz {
		return
	}
	v := volatile.LoadUint32(reg32(systemCPUPerConf))
	volatile.StoreUint32(reg32(systemCPUPerConf), v&^cpuPeriodSelMask|cpuPeriodSel160)
	romUpdateCPUFrequency(defaultCPUMHz)
}

// System timer: unit 0 counts at 16 MHz from boot, the same count on both
// cores, unlike each core's CCOUNT.
const (
	systimerBase      = 0x6002_3000
	systimerConf      = systimerBase + 0x00
	systimerUnit0Op   = systimerBase + 0x04
	systimerUnit0Hi   = systimerBase + 0x40
	systimerUnit0Lo   = systimerBase + 0x44
	systimerClkEn     = 1 << 31
	systimerUnit0Work = 1 << 30
	systimerUpdate    = 1 << 30
	systimerValid     = 1 << 29

	// SystimerFrequency is the system timer's count rate.
	SystimerFrequency = 16_000_000
)

// startSystimer makes sure unit 0 counts. It only writes registers, so it
// runs in _preinit.
func startSystimer() {
	if !PeriphSystimer.Enabled() {
		clk, rst, mask := PeriphSystimer.regs()
		volatile.StoreUint32(clk, volatile.LoadUint32(clk)|mask)
		volatile.StoreUint32(rst, volatile.LoadUint32(rst)&^mask)
	}
	conf := reg32(systimerConf)
	volatile.StoreUint32(conf, volatile.LoadUint32(conf)|systimerClkEn|systimerUnit0Work)
}

// Ticks returns the system timer count (16 MHz, 52 bits).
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
// with the hardware even when a core misses scheduler ticks while its
// interrupts are masked (lx's default counts ticks).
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

// SystemReset resets the chip (digital system and CPUs) through the RTC
// controller; the bootloader runs again.
func SystemReset() {
	const rtcOptions0 = 0x6000_8000
	const swSysRst = 1 << 31
	volatile.StoreUint32(reg32(rtcOptions0), volatile.LoadUint32(reg32(rtcOptions0))|swSysRst)
	for {
	}
}
