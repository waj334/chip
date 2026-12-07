//go:build nrf52840

// Package timer drives the nRF52840 32-bit 1 MHz hardware timers (TIMER1..TIMER3;
// TIMER0 is reserved for multiprotocol radio timing and TIMER4 drives system Micros).
package timer

import (
	"time"

	"pkg.si-go.dev/chip/arm/cortexm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840/reg/timer0"
	corehal "pkg.si-go.dev/chip/core/hal"
	coretimer "pkg.si-go.dev/chip/core/hal/timer"
)

// Timer identifies one of the application 1 MHz hardware timers (TIMER1..TIMER3).
type Timer uint8

const (
	TIMER1 Timer = 1
	TIMER2 Timer = 2
	TIMER3 Timer = 3
)

type AlarmFunc = coretimer.AlarmFunc

var (
	_ coretimer.Counter = TIMER1
	_ coretimer.OneShot = TIMER1
)

type timerState struct {
	configured bool
	running    bool
	baseTick   uint64
	lastRaw    uint32
	high       uint32
	armed      bool
	deadline   uint64
	fn         AlarmFunc
}

var (
	lock   nrf52840.IRQLock
	states [4]timerState
)

const farStep = 1 << 30

func (t Timer) valid() bool {
	return t >= TIMER1 && t <= TIMER3
}

func (t Timer) irq() cortexm.Interrupt {
	switch t {
	case TIMER1:
		return nrf52840.IrqTimer1
	case TIMER2:
		return nrf52840.IrqTimer2
	default:
		return nrf52840.IrqTimer3
	}
}

func (t Timer) Configure() error {
	if !t.valid() {
		return corehal.ErrInvalidParameter
	}
	state := lock.Lock()
	defer lock.Unlock(state)

	r := timer0.Instances[t]
	r.Tasksstop.Store(1)
	r.Tasksclear.Store(1)
	r.Intenclr.Store(0xFFFFFFFF)
	r.Shorts.Store(0)
	r.Mode.Store(0)      // Timer
	r.Bitmode.Store(3)   // 32-bit
	r.Prescaler.Store(4) // 16 MHz / 2^4 = 1 MHz
	r.Tasksstart.Store(1)

	states[t] = timerState{configured: true, running: true}
	t.irq().SetPriority(0x80)
	t.irq().Enable()
	return nil
}

func (t Timer) tickLocked() uint64 {
	if !states[t].configured {
		return 0
	}
	r := timer0.Instances[t]
	// TIMER0..TIMER2 implement CC[0..3] (TIMER3..4 implement CC[0..5]); use CC[3] for capture.
	r.Taskscapture[3].Store(1)
	raw := r.Cc[3].Load()
	st := &states[t]
	if raw < st.lastRaw {
		st.high++
	}
	st.lastRaw = raw
	return st.baseTick + (uint64(st.high)<<32 | uint64(raw))
}

func (t Timer) Tick() uint64 {
	if !t.valid() {
		return 0
	}
	state := lock.Lock()
	if !states[t].configured {
		lock.Unlock(state)
		_ = t.Configure()
		state = lock.Lock()
	}
	v := t.tickLocked()
	lock.Unlock(state)
	return v
}

func (t Timer) Reset(tick uint64) {
	if !t.valid() {
		return
	}
	if !states[t].configured {
		_ = t.Configure()
	}
	state := lock.Lock()
	r := timer0.Instances[t]
	r.Tasksstop.Store(1)
	r.Tasksclear.Store(1)
	st := &states[t]
	st.baseTick = tick
	st.lastRaw = 0
	st.high = 0
	st.running = true
	r.Tasksstart.Store(1)
	if st.armed {
		t.programAlarmLocked()
	}
	lock.Unlock(state)
}

func (t Timer) Stop() {
	if !t.valid() || !states[t].configured {
		return
	}
	state := lock.Lock()
	timer0.Instances[t].Tasksstop.Store(1)
	states[t].running = false
	lock.Unlock(state)
}

func (t Timer) Now() time.Time {
	return time.Time{}.Add(time.Duration(t.Tick()) * time.Microsecond)
}

func (t Timer) Resolution() time.Duration {
	return time.Microsecond
}

func (t Timer) programAlarmLocked() {
	r := timer0.Instances[t]
	st := &states[t]
	now := t.tickLocked()
	var delta uint64
	if st.deadline > now {
		delta = st.deadline - now
	}
	if delta < 4 {
		delta = 4
	}
	if delta > farStep {
		delta = farStep
	}
	r.Taskscapture[2].Store(1)
	curRaw := r.Cc[2].Load()
	r.Eventscompare[0].Store(0)
	r.Cc[0].Store(curRaw + uint32(delta))
	r.Intenset.Store(1 << 16) // COMPARE0
}

func (t Timer) SetOneShot(deadline uint64, fn AlarmFunc) {
	if !t.valid() {
		return
	}
	if fn == nil {
		t.CancelOneShot()
		return
	}
	if !states[t].configured {
		_ = t.Configure()
	}
	state := lock.Lock()
	states[t].fn = fn
	states[t].deadline = deadline
	states[t].armed = true
	t.programAlarmLocked()
	lock.Unlock(state)
}

func (t Timer) CancelOneShot() {
	if !t.valid() || !states[t].configured {
		return
	}
	state := lock.Lock()
	timer0.Instances[t].Intenclr.Store(1 << 16)
	timer0.Instances[t].Eventscompare[0].Store(0)
	states[t].armed = false
	states[t].fn = nil
	lock.Unlock(state)
}

func (t Timer) handleIRQ() {
	r := timer0.Instances[t]
	if r.Eventscompare[0].Load() == 0 {
		return
	}
	r.Eventscompare[0].Store(0)
	st := &states[t]
	if !st.armed {
		r.Intenclr.Store(1 << 16)
		return
	}
	now := t.tickLocked()
	if now < st.deadline {
		t.programAlarmLocked()
		return
	}
	r.Intenclr.Store(1 << 16)
	fn := st.fn
	st.armed = false
	st.fn = nil
	if fn != nil {
		fn(now)
	}
}

//sigo:interrupt timer1Handler Timer1Handler
func timer1Handler() { TIMER1.handleIRQ() }

//sigo:interrupt timer2Handler Timer2Handler
func timer2Handler() { TIMER2.handleIRQ() }

//sigo:interrupt timer3Handler Timer3Handler
func timer3Handler() { TIMER3.handleIRQ() }
