//go:build esp32

// Package watchdog drives the TIMG0 main system watchdog: when it is not fed
// within the timeout it resets the chip.
package watchdog

import (
	"time"
	"unsafe"
	"volatile"

	corehal "pkg.si-go.dev/chip/core/hal"
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32"
)

const (
	base       = 0x3FF5_F000 // TIMG0
	regConfig0 = 0x48
	regConfig1 = 0x4C
	regStg0    = 0x50
	regFeed    = 0x60
	regProtect = 0x64

	wdtKey = 0x50D8_3AA1

	cfgEn          = 1 << 31
	cfgStg0Shift   = 29
	cfgStgResetSys = 3
	cfgSysRstLen   = 7 << 15
	cfgCPURstLen   = 7 << 18
	cfg1PrescShift = 16

	// 80 MHz APB / 40000 = 2 kHz ticks (2 ticks/ms).
	prescale     = esp32.APBFrequency / 2000
	ticksPerMs   = 2
	maxTimeoutMs = 0xFFFF_FFFF / ticksPerMs

	rtcResetState = 0x3FF4_8034
)

var timeoutMs uint32

func reg(off uintptr) *uint32 { return (*uint32)(unsafe.Pointer(uintptr(base) + off)) }

func unlocked(fn func()) {
	volatile.StoreUint32(reg(regProtect), wdtKey)
	fn()
	volatile.StoreUint32(reg(regProtect), 0)
}

// Configure sets the timeout (1 ms to about 24 days).
func Configure(timeout time.Duration) error {
	ms := timeout / time.Millisecond
	if ms < 1 || ms > maxTimeoutMs {
		return corehal.ErrInvalidParameter
	}
	timeoutMs = uint32(ms)
	unlocked(func() {
		volatile.StoreUint32(reg(regConfig0), 0)
		volatile.StoreUint32(reg(regConfig1), prescale<<cfg1PrescShift)
		volatile.StoreUint32(reg(regStg0), timeoutMs*ticksPerMs)
		volatile.StoreUint32(reg(regConfig0), cfgSysRstLen|cfgCPURstLen)
	})
	return nil
}

// Start arms the watchdog.
func Start() {
	unlocked(func() {
		volatile.StoreUint32(reg(regFeed), 1)
		volatile.StoreUint32(reg(regConfig0), cfgEn|cfgStgResetSys<<cfgStg0Shift|cfgSysRstLen|cfgCPURstLen)
	})
}

// Stop disarms the watchdog.
func Stop() {
	unlocked(func() {
		volatile.StoreUint32(reg(regConfig0), 0)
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
	esp32.SystemReset()
}

// Reason is the cause of the last CPU reset (RTC_CNTL RESET_CAUSE_PROCPU).
type Reason uint8

const (
	ReasonPowerOn        Reason = 0x01
	ReasonSoftwareSys    Reason = 0x03
	ReasonOWDT           Reason = 0x04
	ReasonDeepSleep      Reason = 0x05
	ReasonSDIO           Reason = 0x06
	ReasonTG0Watchdog    Reason = 0x07
	ReasonTG1Watchdog    Reason = 0x08
	ReasonRTCWatchdog    Reason = 0x09
	ReasonIntrusion      Reason = 0x0A
	ReasonTG0CPU         Reason = 0x0B
	ReasonSoftwareCPU    Reason = 0x0C
	ReasonRTCWatchdogCPU Reason = 0x0D
	ReasonExtCPU         Reason = 0x0E
	ReasonBrownout       Reason = 0x0F
	ReasonRTCWatchdogRTC Reason = 0x10
)

// LastReason returns why PRO_CPU last reset.
func LastReason() Reason {
	return Reason(volatile.LoadUint32((*uint32)(unsafe.Pointer(uintptr(rtcResetState)))) & 0x3F)
}

// WatchdogReset reports whether the last reset came from a watchdog.
func (r Reason) WatchdogReset() bool {
	switch r {
	case ReasonOWDT, ReasonTG0Watchdog, ReasonTG1Watchdog, ReasonRTCWatchdog,
		ReasonTG0CPU, ReasonRTCWatchdogCPU, ReasonRTCWatchdogRTC:
		return true
	}
	return false
}
