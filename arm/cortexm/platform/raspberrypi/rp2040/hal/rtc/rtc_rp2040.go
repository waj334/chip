//go:build rp2040

// Package rtc drives the RP2040 calendar real-time clock.
//
// The RTC counts seconds, minutes, hours, day, month and year (0..4095) in
// the clk_rtc domain (46875 Hz after startup, divided to 1 Hz). It loses
// its time on a chip reset, including a watchdog reset; Ready reports
// whether Set has been called since.
package rtc

import (
	"sync/atomic"
	"time"

	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2040"
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2040/reg/rtc"
	corehal "pkg.si-go.dev/chip/core/hal"
	corertc "pkg.si-go.dev/chip/core/hal/rtc"
)

// Rtc is the calendar clock.
type Rtc struct{}

// RTC is the single RP2040 RTC.
var (
	rtcInstance Rtc
	RTC         = &rtcInstance
)

var _ corertc.RTC = (*Rtc)(nil)

const (
	ctrlEnable  = rtc.RegisterCtrlFieldRtcenableMask
	ctrlActive  = rtc.RegisterCtrlFieldRtcactiveMask
	ctrlLoad    = rtc.RegisterCtrlFieldLoadMask
	ctrlNotLeap = rtc.RegisterCtrlFieldForcenotleapyearMask

	// Field positions shared by SETUP_0/RTC_1 and SETUP_1/RTC_0.
	yearShift  = 12
	monthShift = 8
	dotwShift  = 24
	hourShift  = 16
	minShift   = 8

	// clk_rtc runs at 46875 Hz: a sync between clock domains takes a few
	// of its cycles (~21 µs each).
	syncTimeoutUs = 10_000
	syncCycles    = 3 * (1_000_000/rp2040.RTCFrequencyHz + 1)
)

var inited uint32

// ensureInit takes the RTC out of reset and sets the 1 Hz divider. A block
// that already left reset keeps its time.
func ensureInit() {
	if atomic.LoadUint32(&inited) == 0 {
		rp2040.UnresetPeripheral(rp2040.ResetBitRTC)
		rtc.Rtc.Clkdivm1.Store(rp2040.RTCFrequencyHz - 1)
		atomic.StoreUint32(&inited, 1)
	}
}

// Configure takes the RTC out of reset. Set calls it.
func (r *Rtc) Configure() error {
	ensureInit()
	return nil
}

// Ready reports whether the RTC is running, i.e. Set has been called.
func (r *Rtc) Ready() bool {
	return atomic.LoadUint32(&inited) != 0 && rtc.Rtc.Ctrl.Load()&ctrlActive != 0
}

// Now returns the current UTC time, or hal.ErrNotReady before Set.
func (r *Rtc) Now() (time.Time, error) {
	if !r.Ready() {
		return time.Time{}, corehal.ErrNotReady
	}
	// RTC_0 must be read before RTC_1: reading it latches RTC_1.
	t0 := rtc.Rtc.Rtc0.Load()
	t1 := rtc.Rtc.Rtc1.Load()
	return time.Date(int(t1>>yearShift&0xFFF), time.Month(t1>>monthShift&0xF), int(t1&0x1F),
		int(t0>>hourShift&0x1F), int(t0>>minShift&0x3F), int(t0&0x3F), 0, time.UTC), nil
}

// Set loads t (converted to UTC, truncated to the second) and starts the
// clock. Years outside 0..4095 are rejected.
//
// The divider is not reset by LOAD, so the first second after Set may be
// short by up to a second.
func (r *Rtc) Set(t time.Time) error {
	t = t.UTC()
	year := t.Year()
	if year < 0 || year > 4095 || t.Add(-time.Second).Year() < 0 {
		return corehal.ErrInvalidParameter
	}
	ensureInit()
	// The counters step once as soon as the RTC is enabled after LOAD, then
	// every second: load the second before t so that they read t.
	t = t.Add(-time.Second)
	year = t.Year()
	c := rtc.Rtc
	c.Ctrl.Store(0)
	if !waitCtrl(ctrlActive, 0) {
		return corehal.ErrTimeout
	}
	c.Setup0.Store(uint32(year)<<yearShift | uint32(t.Month())<<monthShift | uint32(t.Day()))
	c.Setup1.Store(uint32(t.Weekday())<<dotwShift | uint32(t.Hour())<<hourShift |
		uint32(t.Minute())<<minShift | uint32(t.Second()))
	// The hardware treats every year divisible by 4 as a leap year.
	var notLeap uint32
	if year%100 == 0 && year%400 != 0 {
		notLeap = ctrlNotLeap
	}
	c.Ctrl.Store(ctrlLoad | notLeap)
	c.Ctrl.Store(ctrlEnable | notLeap)
	if !waitCtrl(ctrlActive, ctrlActive) {
		return corehal.ErrTimeout
	}
	// The counters show the loaded time only a few clk_rtc cycles later.
	start := rp2040.Micros()
	for rp2040.Micros()-start < syncCycles {
	}
	return nil
}

func waitCtrl(mask, want uint32) bool {
	start := rp2040.Micros()
	for rtc.Rtc.Ctrl.Load()&mask != want {
		if rp2040.Micros()-start > syncTimeoutUs {
			return false
		}
	}
	return true
}
