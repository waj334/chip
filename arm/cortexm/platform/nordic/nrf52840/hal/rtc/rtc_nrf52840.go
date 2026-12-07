//go:build nrf52840

// Package rtc implements a UTC real-time clock backed by the nRF52840 32.768 kHz
// RTC1 hardware counter (24-bit counter with overflow tracking).
package rtc

import (
	"sync/atomic"
	"time"

	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840/reg/rtc0"
	corehal "pkg.si-go.dev/chip/core/hal"
	corertc "pkg.si-go.dev/chip/core/hal/rtc"
)

// RTC is an nRF52840 real-time counter. It implements core/hal/rtc.RTC.
type RTC struct{}

var (
	rtcInstance RTC
	RTC1        = &rtcInstance
)

var _ corertc.RTC = (*RTC)(nil)

var (
	lock      nrf52840.IRQLock
	readyFlag uint32
	overflows uint32
	epochNano int64
)

// Configure starts RTC1 at 32.768 kHz (PRESCALER = 0) with 24-bit overflow IRQ.
func (r *RTC) Configure() error {
	state := lock.Lock()
	defer lock.Unlock(state)

	hw := rtc0.Rtc1
	hw.Tasksstop.Store(1)
	hw.Tasksclear.Store(1)
	hw.Prescaler.Store(0) // 32768 Hz
	hw.Eventsovrflw.Store(0)
	hw.Intenset.Store(1 << 1) // OVRFLW bit
	nrf52840.IrqRtc1.SetPriority(0x80)
	nrf52840.IrqRtc1.Enable()
	overflows = 0
	hw.Tasksstart.Store(1)
	return nil
}

func (r *RTC) Ready() bool {
	return atomic.LoadUint32(&readyFlag) != 0
}

func totalTicksLocked() uint64 {
	hw := rtc0.Rtc1
	if hw.Eventsovrflw.Load() != 0 {
		hw.Eventsovrflw.Store(0)
		overflows++
	}
	cnt := hw.Counter.Load() & 0x00FF_FFFF
	if hw.Eventsovrflw.Load() != 0 {
		hw.Eventsovrflw.Store(0)
		overflows++
		cnt = hw.Counter.Load() & 0x00FF_FFFF
	}
	return (uint64(overflows) << 24) | uint64(cnt)
}

func (r *RTC) Set(t time.Time) error {
	if err := r.Configure(); err != nil {
		return err
	}
	state := lock.Lock()
	epochNano = t.UTC().UnixNano()
	atomic.StoreUint32(&readyFlag, 1)
	lock.Unlock(state)
	return nil
}

func (r *RTC) Now() (time.Time, error) {
	if !r.Ready() {
		return time.Time{}, corehal.ErrNotReady
	}
	state := lock.Lock()
	ticks := totalTicksLocked()
	base := epochNano
	lock.Unlock(state)

	sec := ticks / nrf52840.LFCLKFrequencyHz
	rem := ticks % nrf52840.LFCLKFrequencyHz
	nsec := (rem * 1_000_000_000) / nrf52840.LFCLKFrequencyHz
	return time.Unix(0, base+int64(sec)*1_000_000_000+int64(nsec)).UTC(), nil
}

//sigo:interrupt rtc1Handler Rtc1Handler
func rtc1Handler() {
	hw := rtc0.Rtc1
	if hw.Eventsovrflw.Load() != 0 {
		hw.Eventsovrflw.Store(0)
		overflows++
	}
}
