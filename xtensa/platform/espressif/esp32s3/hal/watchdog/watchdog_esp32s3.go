//go:build esp32s3

// Package watchdog drives the TIMG0 main system watchdog: when it is not
// fed within the timeout it resets the chip. Startup disables every
// watchdog; Configure and Start arm this one.
package watchdog

import (
	"time"
	"unsafe"
	"volatile"

	corehal "pkg.si-go.dev/chip/core/hal"
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32s3"
)

const (
	base       = 0x6001_F000 // TIMG0
	regConfig0 = 0x48
	regConfig1 = 0x4C
	regStg0    = 0x50
	regFeed    = 0x60
	regProtect = 0x64

	wdtKey = 0x50D8_3AA1

	cfgEn          = 1 << 31
	cfgStg0Shift   = 29
	cfgStgResetSys = 3
	cfgUpdateEn    = 1 << 22
	cfgUseXTAL     = 1 << 21
	cfgSysRstLen   = 7 << 15 // 3.2 µs
	cfgCPURstLen   = 7 << 18
	cfg1DivRst     = 1 << 0
	cfg1PrescShift = 16

	// The watchdog counts 1 kHz ticks: the crystal divided by 40000.
	prescale = esp32s3.XTALFrequency / 1000

	rtcResetState = 0x6000_8038
)

var timeoutMs uint32

func reg(off uintptr) *uint32 { return (*uint32)(unsafe.Pointer(uintptr(base) + off)) }

func unlocked(fn func()) {
	volatile.StoreUint32(reg(regProtect), wdtKey)
	fn()
	volatile.StoreUint32(reg(regProtect), 0)
}

// Configure sets the timeout (1 ms to about 49 days). The watchdog stays
// stopped until Start.
func Configure(timeout time.Duration) error {
	ms := timeout / time.Millisecond
	if ms < 1 || ms > 0xFFFF_FFFF {
		return corehal.ErrInvalidParameter
	}
	timeoutMs = uint32(ms)
	unlocked(func() {
		volatile.StoreUint32(reg(regConfig0), 0)
		volatile.StoreUint32(reg(regConfig1), prescale<<cfg1PrescShift|cfg1DivRst)
		volatile.StoreUint32(reg(regStg0), timeoutMs)
		volatile.StoreUint32(reg(regConfig0), cfgUseXTAL|cfgSysRstLen|cfgCPURstLen|cfgUpdateEn)
	})
	return nil
}

// Start arms the watchdog; it resets the chip unless fed within the timeout.
func Start() {
	unlocked(func() {
		volatile.StoreUint32(reg(regFeed), 1)
		volatile.StoreUint32(reg(regConfig0), cfgEn|cfgStgResetSys<<cfgStg0Shift|cfgUseXTAL|cfgSysRstLen|cfgCPURstLen|cfgUpdateEn)
	})
}

// Stop disarms the watchdog.
func Stop() {
	unlocked(func() {
		volatile.StoreUint32(reg(regConfig0), cfgUpdateEn)
	})
}

// Feed restarts the timeout.
func Feed() {
	unlocked(func() {
		volatile.StoreUint32(reg(regFeed), 1)
	})
}

// Timeout returns the configured timeout.
func Timeout() time.Duration { return time.Duration(timeoutMs) * time.Millisecond }

// Reboot resets the chip at once.
func Reboot() {
	esp32s3.SystemReset()
}

// Reason is the cause of the last CPU reset (RTC_CNTL RESET_CAUSE_PROCPU),
// with ESP-IDF's ESP32-S3 codes.
type Reason uint8

const (
	ReasonPowerOn        Reason = 0x01 // also brownout and super watchdog
	ReasonSoftwareSys    Reason = 0x03
	ReasonDeepSleep      Reason = 0x05
	ReasonTG0Watchdog    Reason = 0x07
	ReasonTG1Watchdog    Reason = 0x08
	ReasonRTCWatchdog    Reason = 0x09
	ReasonTG0CPU         Reason = 0x0B // TG0 watchdog, CPU only
	ReasonSoftwareCPU    Reason = 0x0C
	ReasonRTCWatchdogCPU Reason = 0x0D
	ReasonBrownout       Reason = 0x0F
	ReasonRTCWatchdogRTC Reason = 0x10
	ReasonTG1CPU         Reason = 0x11
	ReasonSuperWatchdog  Reason = 0x12
	ReasonGlitch         Reason = 0x13
	ReasonEfuseCRC       Reason = 0x14
	ReasonUSBUART        Reason = 0x15
	ReasonUSBJTAG        Reason = 0x16
	ReasonPowerGlitch    Reason = 0x17
)

// LastReason returns why the CPU last reset.
func LastReason() Reason {
	return Reason(volatile.LoadUint32((*uint32)(unsafe.Pointer(uintptr(rtcResetState)))) & 0x3F)
}

// WatchdogReset reports whether the last reset came from a watchdog.
func (r Reason) WatchdogReset() bool {
	switch r {
	case ReasonTG0Watchdog, ReasonTG1Watchdog, ReasonRTCWatchdog, ReasonTG0CPU,
		ReasonRTCWatchdogCPU, ReasonRTCWatchdogRTC, ReasonTG1CPU, ReasonSuperWatchdog:
		return true
	}
	return false
}
