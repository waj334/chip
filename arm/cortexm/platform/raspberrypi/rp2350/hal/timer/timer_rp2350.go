//go:build rp2350

// Package timer drives the RP2350 64-bit microsecond timers (TIMER0, TIMER1)
// and their four alarms each.
//
// TIMER0's counter also backs rp2350.Micros; Reset and Stop on TIMER0 affect it.
package timer

import (
	"sync/atomic"
	"time"
	"unsafe"

	"pkg.si-go.dev/chip/arm/cortexm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2350"
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2350/reg/timer0"
	corehal "pkg.si-go.dev/chip/core/hal"
	coretimer "pkg.si-go.dev/chip/core/hal/timer"
)

// Timer selects TIMER0 or TIMER1.
type Timer uint8

const (
	TIMER0 Timer = 0
	TIMER1 Timer = 1
)

// NumAlarms is the number of hardware alarms per timer. Alarm 0 backs
// SetOneShot.
const NumAlarms = 4

// AlarmFunc is called from the alarm interrupt with the tick it fired at.
type AlarmFunc = coretimer.AlarmFunc

var (
	_ coretimer.Timer        = TIMER0
	_ coretimer.OneShotTimer = TIMER0
)

type alarmState struct {
	fn       AlarmFunc
	deadline uint64
	armed    bool
}

var (
	lock   rp2350.IRQLock
	alarms [2][NumAlarms]alarmState
)

// farStep bounds how far ahead a 32-bit alarm compare is programmed; later
// deadlines are reached in hops.
const farStep = 1 << 31

// timer1Inited records that TIMER1 left reset (TIMER0 leaves it at startup).
var timer1Inited uint32

// ensure takes TIMER1 out of reset on first use: accessing a block held in
// reset stalls the bus.
func (t Timer) ensure() {
	if t&1 == 1 && atomic.LoadUint32(&timer1Inited) == 0 {
		rp2350.UnresetPeripheral(rp2350.ResetBitTimer1)
		atomic.StoreUint32(&timer1Inited, 1)
	}
}

func (t Timer) irq(alarm int) cortexm.Interrupt {
	return rp2350.IrqTimer0Irq0 + cortexm.Interrupt(int(t&1)*NumAlarms+alarm)
}

// Configure takes the timer out of reset. TIMER0 is already running after
// startup; its count is preserved. The 1 MHz tick is set up by startup.
func (t Timer) Configure() error {
	if t > TIMER1 {
		return corehal.ErrInvalidParameter
	}
	if t == TIMER1 {
		t.ensure()
	} else {
		rp2350.UnresetPeripheral(rp2350.ResetBitTimer0)
	}
	return nil
}

// Tick returns the 64-bit microsecond count.
func (t Timer) Tick() uint64 {
	t.ensure()
	r := timer0.Instances[t&1]
	for {
		hi := r.Timerawh.Load()
		lo := r.Timerawl.Load()
		if r.Timerawh.Load() == hi {
			return uint64(hi)<<32 | uint64(lo)
		}
	}
}

// Reset sets the count to tick and resumes counting. Armed alarms are
// reprogrammed against the new count.
func (t Timer) Reset(tick uint64) {
	t.ensure()
	r := timer0.Instances[t&1]
	state := lock.Lock()
	r.Timelw.Store(uint32(tick))
	r.Timehw.Store(uint32(tick >> 32)) // latches both halves
	r.Pause.Store(0)
	for a := 0; a < NumAlarms; a++ {
		if alarms[t&1][a].armed {
			t.programLocked(a)
		}
	}
	lock.Unlock(state)
}

// Stop pauses the count. Reset resumes it.
func (t Timer) Stop() {
	t.ensure()
	timer0.Instances[t&1].Pause.Store(1)
}

// Now returns the count as a time since the zero time.Time.
func (t Timer) Now() time.Time {
	return (time.Time{}).Add(time.Duration(t.Tick()) * time.Microsecond)
}

// Resolution is one tick: 1 µs.
func (t Timer) Resolution() time.Duration {
	return time.Microsecond
}

// SetAlarm arms alarm (0..3) to call fn at the first tick >= deadline,
// replacing any pending callback on it. fn always runs from the alarm
// interrupt, even when deadline has already passed. A nil fn cancels.
func (t Timer) SetAlarm(alarm int, deadline uint64, fn AlarmFunc) error {
	if t > TIMER1 || alarm < 0 || alarm >= NumAlarms {
		return corehal.ErrInvalidParameter
	}
	if fn == nil {
		t.CancelAlarm(alarm)
		return nil
	}
	state := lock.Lock()
	st := &alarms[t&1][alarm]
	st.fn = fn
	st.deadline = deadline
	st.armed = true
	t.ensure()
	r := timer0.Instances[t&1]
	r.Inte.StoreBits(1 << alarm)
	irq := t.irq(alarm)
	irq.SetPriority(0x80)
	irq.Enable()
	t.programLocked(alarm)
	lock.Unlock(state)
	return nil
}

// CancelAlarm disarms alarm without calling its callback.
func (t Timer) CancelAlarm(alarm int) {
	if t > TIMER1 || alarm < 0 || alarm >= NumAlarms {
		return
	}
	t.ensure()
	r := timer0.Instances[t&1]
	state := lock.Lock()
	alarms[t&1][alarm] = alarmState{}
	r.Armed.Store(1 << alarm)
	r.Intf.ClearBits(1 << alarm)
	r.Intr.Store(1 << alarm)
	lock.Unlock(state)
}

// SetOneShot implements timer.OneShotTimer on alarm 0.
func (t Timer) SetOneShot(deadline uint64, fn AlarmFunc) {
	_ = t.SetAlarm(0, deadline, fn)
}

// CancelOneShot implements timer.OneShotTimer.
func (t Timer) CancelOneShot() {
	t.CancelAlarm(0)
}

// programLocked writes the 32-bit compare for alarm, hopping toward far
// deadlines, and forces the interrupt if the deadline is already due.
func (t Timer) programLocked(alarm int) {
	t.ensure()
	r := timer0.Instances[t&1]
	st := &alarms[t&1][alarm]
	now := t.Tick()
	target := st.deadline
	if target > now && target-now > farStep {
		target = now + farStep
	}
	// ALARM0..3 are consecutive words; writing one arms it.
	alarmReg := (*timer0.RegisterAlarm0Type)(unsafe.Add(unsafe.Pointer(&r.Alarm0), alarm*4))
	alarmReg.Store(uint32(target))
	// The compare is an equality match on the low word: if the target passed
	// while it was being written, the alarm would wait a full wrap.
	if t.Tick() >= target {
		r.Armed.Store(1 << alarm)
		r.Intf.StoreBits(1 << alarm)
	}
}

func handle(t Timer, alarm int) {
	t.ensure()
	r := timer0.Instances[t&1]
	state := lock.Lock()
	r.Intf.ClearBits(1 << alarm)
	r.Intr.Store(1 << alarm)
	st := &alarms[t&1][alarm]
	if !st.armed {
		lock.Unlock(state)
		return
	}
	now := t.Tick()
	if now < st.deadline {
		t.programLocked(alarm) // intermediate hop
		lock.Unlock(state)
		return
	}
	fn := st.fn
	st.armed = false
	st.fn = nil
	lock.Unlock(state)
	fn(now)
}

//sigo:interrupt timer0Irq0Handler Timer0Irq0Handler
func timer0Irq0Handler() { handle(TIMER0, 0) }

//sigo:interrupt timer0Irq1Handler Timer0Irq1Handler
func timer0Irq1Handler() { handle(TIMER0, 1) }

//sigo:interrupt timer0Irq2Handler Timer0Irq2Handler
func timer0Irq2Handler() { handle(TIMER0, 2) }

//sigo:interrupt timer0Irq3Handler Timer0Irq3Handler
func timer0Irq3Handler() { handle(TIMER0, 3) }

//sigo:interrupt timer1Irq0Handler Timer1Irq0Handler
func timer1Irq0Handler() { handle(TIMER1, 0) }

//sigo:interrupt timer1Irq1Handler Timer1Irq1Handler
func timer1Irq1Handler() { handle(TIMER1, 1) }

//sigo:interrupt timer1Irq2Handler Timer1Irq2Handler
func timer1Irq2Handler() { handle(TIMER1, 2) }

//sigo:interrupt timer1Irq3Handler Timer1Irq3Handler
func timer1Irq3Handler() { handle(TIMER1, 3) }
