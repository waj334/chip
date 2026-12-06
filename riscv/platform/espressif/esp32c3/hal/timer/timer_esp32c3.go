//go:build esp32c3

// Package timer drives the general-purpose timers of the ESP32-C3's two
// timer groups (TIMER0 in TIMG0, TIMER1 in TIMG1): 54-bit up counters
// ticking at 1 MHz from the crystal, each with one alarm.
//
// The scheduler's tick uses the system timer, not these.
package timer

import (
	"time"
	"unsafe"
	"volatile"

	corehal "pkg.si-go.dev/chip/core/hal"
	coretimer "pkg.si-go.dev/chip/core/hal/timer"
	"pkg.si-go.dev/chip/riscv/platform/espressif/esp32c3"
	"pkg.si-go.dev/chip/riscv/rv32"
)

// Timer selects a timer group's timer.
type Timer uint8

const (
	TIMER0 Timer = 0 // TIMG0 T0
	TIMER1 Timer = 1 // TIMG1 T0
)

// AlarmFunc is called from the alarm interrupt with the tick it fired at.
type AlarmFunc = coretimer.AlarmFunc

var (
	_ coretimer.Timer        = TIMER0
	_ coretimer.OneShotTimer = TIMER0
)

const (
	regConfig  = 0x00
	regLo      = 0x04
	regHi      = 0x08
	regUpdate  = 0x0C
	regAlarmLo = 0x10
	regAlarmHi = 0x14
	regLoadLo  = 0x18
	regLoadHi  = 0x1C
	regLoad    = 0x20
	regIntEna  = 0x70
	regIntRaw  = 0x74
	regIntClr  = 0x7C
	regRegClk  = 0xFC

	cfgUseXTAL   = 1 << 9
	cfgAlarmEn   = 1 << 10
	cfgDivCntRst = 1 << 12
	cfgDivShift  = 13
	cfgIncrease  = 1 << 30
	cfgEn        = 1 << 31
	intT0        = 1 << 0
	regClkEn     = 1 << 31
	counterMask  = 1<<54 - 1

	// Frequency is the tick rate: the 40 MHz crystal divided by 40.
	Frequency = 1_000_000
)

type state struct {
	fn       AlarmFunc
	deadline uint64
	armed    bool
}

var alarms [2]state

func (t Timer) base() uintptr {
	if t == TIMER1 {
		return 0x6002_0000
	}
	return 0x6001_F000
}

func (t Timer) reg(off uintptr) *uint32 { return (*uint32)(unsafe.Pointer(t.base() + off)) }
func (t Timer) load(off uintptr) uint32 { return volatile.LoadUint32(t.reg(off)) }
func (t Timer) store(off uintptr, v uint32) {
	volatile.StoreUint32(t.reg(off), v)
}

func (t Timer) irq() rv32.Interrupt {
	if t == TIMER1 {
		return esp32c3.IrqTg1T0Level
	}
	return esp32c3.IrqTg0T0Level
}

func (t Timer) periph() esp32c3.Peripheral {
	if t == TIMER1 {
		return esp32c3.PeriphTimerGroup1
	}
	return esp32c3.PeriphTimerGroup0
}

// Configure starts the timer counting up from zero at 1 MHz.
func (t Timer) Configure() error {
	if t > TIMER1 {
		return corehal.ErrInvalidParameter
	}
	if !t.periph().Enabled() {
		t.periph().Enable() // also holds the watchdog: leave it running otherwise
	}
	t.store(regRegClk, t.load(regRegClk)|regClkEn)
	t.store(regConfig, 0)
	t.store(regLoadLo, 0)
	t.store(regLoadHi, 0)
	t.store(regLoad, 1)
	t.store(regConfig, cfgUseXTAL|cfgDivCntRst|40<<cfgDivShift|cfgIncrease)
	t.store(regConfig, cfgUseXTAL|40<<cfgDivShift|cfgIncrease|cfgEn)
	t.irq().Enable()
	return nil
}

// Tick returns the current count.
func (t Timer) Tick() uint64 {
	s := rv32.DisableInterrupts()
	t.store(regUpdate, 1<<31)
	for t.load(regUpdate)&(1<<31) != 0 {
	}
	lo := t.load(regLo)
	hi := t.load(regHi)
	rv32.EnableInterrupts(s)
	return uint64(hi)<<32 | uint64(lo)
}

// Reset loads tick into the counter and starts it.
func (t Timer) Reset(tick uint64) {
	t.store(regLoadLo, uint32(tick))
	t.store(regLoadHi, uint32(tick>>32))
	t.store(regLoad, 1)
	t.store(regConfig, t.load(regConfig)|cfgEn)
}

// Stop pauses the counter.
func (t Timer) Stop() {
	t.store(regConfig, t.load(regConfig)&^cfgEn)
}

func (t Timer) Now() time.Time {
	return (time.Time{}).Add(time.Duration(t.Tick()) * time.Microsecond)
}

// Resolution is one tick: 1 µs.
func (t Timer) Resolution() time.Duration { return time.Microsecond }

// SetOneShot calls fn from interrupt context once the count reaches
// deadline (immediately if it already has).
func (t Timer) SetOneShot(deadline uint64, fn AlarmFunc) {
	s := rv32.DisableInterrupts()
	a := &alarms[t&1]
	a.fn, a.deadline, a.armed = fn, deadline&counterMask, true
	t.store(regIntClr, intT0)
	t.store(regAlarmLo, uint32(a.deadline))
	t.store(regAlarmHi, uint32(a.deadline>>32))
	t.store(regConfig, t.load(regConfig)|cfgAlarmEn)
	t.store(regIntEna, t.load(regIntEna)|intT0)
	rv32.EnableInterrupts(s)
	if t.Tick() >= deadline {
		// The comparator only fires on an exact crossing: catch a deadline
		// that has passed already.
		t.fire()
	}
}

// CancelOneShot disarms the alarm.
func (t Timer) CancelOneShot() {
	s := rv32.DisableInterrupts()
	alarms[t&1].armed = false
	t.store(regConfig, t.load(regConfig)&^cfgAlarmEn)
	t.store(regIntEna, t.load(regIntEna)&^intT0)
	t.store(regIntClr, intT0)
	rv32.EnableInterrupts(s)
}

func (t Timer) fire() {
	s := rv32.DisableInterrupts()
	a := &alarms[t&1]
	fn, armed, deadline := a.fn, a.armed, a.deadline
	a.armed = false
	t.store(regConfig, t.load(regConfig)&^cfgAlarmEn)
	t.store(regIntClr, intT0)
	rv32.EnableInterrupts(s)
	if armed && fn != nil {
		fn(deadline)
	}
}

//sigo:interrupt timer0Handler Tg0T0LevelHandler
func timer0Handler() { TIMER0.fire() }

//sigo:interrupt timer1Handler Tg1T0LevelHandler
func timer1Handler() { TIMER1.fire() }
