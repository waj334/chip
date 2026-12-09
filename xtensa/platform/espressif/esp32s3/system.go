//go:build esp32s3

package esp32s3

import (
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

// cpuFrequency returns the core clock in Hz, as the ROM and the bootloader
// recorded it (CCOUNT counts at this rate).
func cpuFrequency() uint32 {
	return romGetCPUFrequency() * 1_000_000
}
