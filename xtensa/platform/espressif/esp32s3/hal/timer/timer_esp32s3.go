//go:build esp32s3

// Package timer drives the general-purpose timers of the ESP32-S3's two
// timer groups (T0 and T1 in each of TIMG0 and TIMG1): 54-bit up counters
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
	"pkg.si-go.dev/chip/xtensa/lx"
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32s3"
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

var alarms [4]state

// group is the timer's TIMG base; its own registers are 0x24 apart.
func (t Timer) group() uintptr {
	if t&1 != 0 {
		return 0x6002_0000
	}
	return 0x6001_F000
}

// index is the timer's number within its group.
func (t Timer) index() uintptr { return uintptr(t >> 1) }

// intBit is the timer's bit in its group's interrupt registers.
func (t Timer) intBit() uint32 { return 1 << t.index() }

func (t Timer) reg(off uintptr) *uint32 {
	if off < regIntEna {
		off += t.index() * 0x24
	}
	return (*uint32)(unsafe.Pointer(t.group() + off))
}
func (t Timer) load(off uintptr) uint32 { return volatile.LoadUint32(t.reg(off)) }
func (t Timer) store(off uintptr, v uint32) {
	volatile.StoreUint32(t.reg(off), v)
}

func (t Timer) irq() lx.Interrupt {
	switch t {
	case TIMER1:
		return esp32s3.IrqTg1T0Level
	case TIMER2:
		return esp32s3.IrqTg0T1Level
	case TIMER3:
		return esp32s3.IrqTg1T1Level
	}
	return esp32s3.IrqTg0T0Level
}

func (t Timer) periph() esp32s3.Peripheral {
	if t&1 != 0 {
		return esp32s3.PeriphTimerGroup1
	}
	return esp32s3.PeriphTimerGroup0
}

// Configure starts the timer counting up from zero at 1 MHz.
func (t Timer) Configure() error {
	if t > TIMER3 {
		return corehal.ErrInvalidParameter
	}
	if !t.periph().Enabled() {
		t.periph().Enable() // also holds the watchdog: leave it running otherwise
	}
	s := esp32s3.Lock()
	t.store(regRegClk, t.load(regRegClk)|regClkEn)
	esp32s3.Unlock(s)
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
	s := esp32s3.Lock()
	t.store(regUpdate, 1<<31)
	for t.load(regUpdate)&(1<<31) != 0 {
	}
	lo := t.load(regLo)
	hi := t.load(regHi)
	esp32s3.Unlock(s)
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
	s := esp32s3.Lock()
	a := &alarms[t&3]
	a.fn, a.deadline, a.armed = fn, deadline&counterMask, true
	t.store(regIntClr, t.intBit())
	t.store(regAlarmLo, uint32(a.deadline))
	t.store(regAlarmHi, uint32(a.deadline>>32))
	t.store(regConfig, t.load(regConfig)|cfgAlarmEn)
	t.store(regIntEna, t.load(regIntEna)|t.intBit())
	esp32s3.Unlock(s)
	if t.Tick() >= deadline {
		// The comparator only fires on an exact crossing: catch a deadline
		// that has passed already.
		t.fire()
	}
}

// CancelOneShot disarms the alarm.
func (t Timer) CancelOneShot() {
	s := esp32s3.Lock()
	alarms[t&3].armed = false
	t.store(regConfig, t.load(regConfig)&^cfgAlarmEn)
	t.store(regIntEna, t.load(regIntEna)&^t.intBit())
	t.store(regIntClr, t.intBit())
	esp32s3.Unlock(s)
}

func (t Timer) fire() {
	s := esp32s3.Lock()
	a := &alarms[t&3]
	fn, armed, deadline := a.fn, a.armed, a.deadline
	a.armed = false
	t.store(regConfig, t.load(regConfig)&^cfgAlarmEn)
	t.store(regIntClr, t.intBit())
	esp32s3.Unlock(s)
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
