//go:build esp32

// Package timer drives the four general-purpose timers of the ESP32's two
// timer groups (T0 and T1 in each of TIMG0 and TIMG1): 64-bit up counters
// ticking at 1 MHz from the 80 MHz APB clock, each with one alarm.
//
// The runtime's monotonic clock uses TIMG0's dedicated LACT counter, leaving
// all four timers here free for applications.
package timer

import (
	"time"
	"unsafe"
	"volatile"

	corehal "pkg.si-go.dev/chip/core/hal"
	coretimer "pkg.si-go.dev/chip/core/hal/timer"
	"pkg.si-go.dev/chip/xtensa/lx"
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32"
)

// Timer selects a timer group's timer.
type Timer uint8

const (
	TIMER0 Timer = 0 // TIMG0 T0
	TIMER1 Timer = 1 // TIMG1 T0
	TIMER2 Timer = 2 // TIMG0 T1
	TIMER3 Timer = 3 // TIMG1 T1
)

// AlarmFunc is called from the alarm interrupt with the tick it fired at.
type AlarmFunc = coretimer.AlarmFunc

var (
	_ coretimer.Counter = TIMER0
	_ coretimer.OneShot = TIMER0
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
	regIntEna  = 0x98
	regIntRaw  = 0x9C
	regIntClr  = 0xA4

	cfgAlarmEn  = 1 << 10
	cfgLevelInt = 1 << 11
	cfgDivShift = 13
	cfgIncrease = 1 << 30
	cfgEn       = 1 << 31

	// Frequency is the tick rate: 80 MHz APB divided by 80 = 1 MHz.
	Frequency = 1_000_000
	divider   = esp32.APBFrequency / Frequency // 80
)

type state struct {
	fn       AlarmFunc
	deadline uint64
	armed    bool
}

var alarms [4]state

func (t Timer) group() uintptr {
	if t&1 != 0 {
		return 0x3FF6_0000
	}
	return 0x3FF5_F000
}

func (t Timer) index() uintptr { return uintptr(t >> 1) }
func (t Timer) intBit() uint32 { return 1 << t.index() }

func (t Timer) reg(off uintptr) *uint32 {
	if off < regIntEna {
		off += t.index() * 0x24
	}
	return (*uint32)(unsafe.Pointer(t.group() + off))
}
func (t Timer) load(off uintptr) uint32     { return volatile.LoadUint32(t.reg(off)) }
func (t Timer) store(off uintptr, v uint32) { volatile.StoreUint32(t.reg(off), v) }

func (t Timer) irq() lx.Interrupt {
	switch t {
	case TIMER1:
		return esp32.IrqTg1T0Level
	case TIMER2:
		return esp32.IrqTg0T1Level
	case TIMER3:
		return esp32.IrqTg1T1Level
	}
	return esp32.IrqTg0T0Level
}

func (t Timer) periph() esp32.Peripheral {
	if t&1 != 0 {
		return esp32.PeriphTimerGroup1
	}
	return esp32.PeriphTimerGroup0
}

// Configure starts the timer counting up from zero at 1 MHz.
func (t Timer) Configure() error {
	if t > TIMER3 {
		return corehal.ErrInvalidParameter
	}
	if !t.periph().Enabled() {
		t.periph().Enable()
	}
	t.store(regConfig, 0)
	t.store(regLoadLo, 0)
	t.store(regLoadHi, 0)
	t.store(regLoad, 1)
	t.store(regConfig, divider<<cfgDivShift|cfgIncrease)
	t.store(regConfig, cfgLevelInt|divider<<cfgDivShift|cfgIncrease|cfgEn)
	t.irq().Enable()
	return nil
}

// Tick returns the current count.
func (t Timer) Tick() uint64 {
	s := esp32.Lock()
	t.store(regUpdate, 1)
	lo := t.load(regLo)
	hi := t.load(regHi)
	esp32.Unlock(s)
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

// SetOneShot calls fn from interrupt context once the count reaches deadline.
func (t Timer) SetOneShot(deadline uint64, fn AlarmFunc) {
	s := esp32.Lock()
	a := &alarms[t&3]
	a.fn, a.deadline, a.armed = fn, deadline, true
	t.store(regIntClr, t.intBit())
	t.store(regAlarmLo, uint32(a.deadline))
	t.store(regAlarmHi, uint32(a.deadline>>32))
	t.store(regConfig, t.load(regConfig)|cfgAlarmEn)
	t.store(regIntEna, t.load(regIntEna)|t.intBit())
	esp32.Unlock(s)
	if t.Tick() >= deadline {
		t.fire()
	}
}

// CancelOneShot disarms the alarm.
func (t Timer) CancelOneShot() {
	s := esp32.Lock()
	alarms[t&3].armed = false
	t.store(regConfig, t.load(regConfig)&^cfgAlarmEn)
	t.store(regIntEna, t.load(regIntEna)&^t.intBit())
	t.store(regIntClr, t.intBit())
	esp32.Unlock(s)
}

func (t Timer) fire() {
	s := esp32.Lock()
	a := &alarms[t&3]
	fn, armed, deadline := a.fn, a.armed, a.deadline
	a.armed = false
	t.store(regConfig, t.load(regConfig)&^cfgAlarmEn)
	t.store(regIntClr, t.intBit())
	esp32.Unlock(s)
	if armed && fn != nil {
		fn(deadline)
	}
}

//sigo:interrupt timer0Handler Tg0T0LevelHandler
func timer0Handler() { TIMER0.fire() }

//sigo:interrupt timer1Handler Tg1T0LevelHandler
func timer1Handler() { TIMER1.fire() }

//sigo:interrupt timer2Handler Tg0T1LevelHandler
func timer2Handler() { TIMER2.fire() }

//sigo:interrupt timer3Handler Tg1T1LevelHandler
func timer3Handler() { TIMER3.fire() }
