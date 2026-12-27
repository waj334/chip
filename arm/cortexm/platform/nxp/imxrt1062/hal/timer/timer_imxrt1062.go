//go:build imxrt1062

// Package timer drives the NXP i.MX RT1062 General Purpose Timer (GPT1) as a
// 1 MHz 64-bit monotonic Counter and OneShot alarm scheduler, and exposes the
// 4-channel Periodic Interrupt Timer (PIT0..PIT3) driven by the 24 MHz PERCLK.
//
// GPT2 is owned by package imxrt1062 to back imxrt1062.Micros and DelayMicros;
// GPT2Counter exposes it as a read-only Counter.
package timer

import (
	"time"

	"pkg.si-go.dev/chip/arm/cortexm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062/reg/ccm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062/reg/gpt1"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062/reg/pit"
	corehal "pkg.si-go.dev/chip/core/hal"
	coretimer "pkg.si-go.dev/chip/core/hal/timer"
)

// AlarmFunc is invoked from interrupt context when a GPT1 alarm fires.
type AlarmFunc = coretimer.AlarmFunc

// NumAlarms is the number of output-compare alarm channels on GPT1.
const NumAlarms = 3

// GPT is the GPT1 1 MHz free-running counter and one-shot alarm timer.
type GPT struct {
	started  bool
	highWord uint32
	lastLow  uint32
	alarms   [NumAlarms]struct {
		fn       AlarmFunc
		deadline uint64
		armed    bool
	}
}

var (
	gpt1State GPT
	// GPT1 is the primary 1 MHz Counter and OneShot timer.
	GPT1 = &gpt1State
)

var (
	_ coretimer.Counter = (*GPT)(nil)
	_ coretimer.OneShot = (*GPT)(nil)
)

const (
	gptSRRollover uint32 = 1 << 5
)

func (g *GPT) ensureStarted() {
	if g.started {
		return
	}
	state := cortexm.DisableInterrupts()
	if !g.started {
		// Ungate GPT1 bus and serial clocks in CCGR1 (CG10, CG11).
		ccm.Ccm.Ccgr1.StoreBits((3 << 20) | (3 << 22))
		hw := gpt1.Gpt1
		hw.Cr.Store(0)
		hw.Ir.Store(0)
		hw.Sr.Store(0x3F)
		hw.Cr.Store(1 << 15) // SWR
		for hw.Cr.Load()&(1<<15) != 0 {
		}
		hw.Pr.Store(23)            // 24 MHz / 24 = 1 MHz (1 us/tick)
		hw.Ir.Store(gptSRRollover) // Rollover interrupt keeps 64-bit count monotonic
		hw.Cr.Store((1 << 9) | (1 << 6) | (1 << 3) | (1 << 1) | 1)
		imxrt1062.IrqGpt1.SetPriority(0x80)
		imxrt1062.IrqGpt1.Enable()
		g.started = true
	}
	cortexm.EnableInterrupts(state)
}

// Resolution returns 1 microsecond per tick.
func (g *GPT) Resolution() time.Duration {
	return time.Microsecond
}

// Tick returns the monotonic 64-bit microsecond count on GPT1.
func (g *GPT) Tick() uint64 {
	g.ensureStarted()
	state := cortexm.DisableInterrupts()
	lo := g.sampleLocked()
	hi := g.highWord
	cortexm.EnableInterrupts(state)
	return uint64(hi)<<32 | uint64(lo)
}

func (g *GPT) sampleLocked() uint32 {
	hw := gpt1.Gpt1
	lo := hw.Cnt.Load()
	if lo < g.lastLow {
		g.highWord++
		hw.Sr.Store(gptSRRollover)
	} else if hw.Sr.Load()&gptSRRollover != 0 {
		lo2 := hw.Cnt.Load()
		if lo2 < g.lastLow {
			g.highWord++
		}
		lo = lo2
		hw.Sr.Store(gptSRRollover)
	}
	g.lastLow = lo
	return lo
}

// SetOneShot arms channel 0 to invoke fn once Tick() >= deadline.
func (g *GPT) SetOneShot(deadline uint64, fn AlarmFunc) {
	_ = g.SetAlarm(0, deadline, fn)
}

// CancelOneShot disarms channel 0.
func (g *GPT) CancelOneShot() {
	g.CancelAlarm(0)
}

// SetAlarm arms compare channel ch (0..2) on GPT1.
func (g *GPT) SetAlarm(ch int, deadline uint64, fn AlarmFunc) error {
	if ch < 0 || ch >= NumAlarms {
		return corehal.ErrInvalidParameter
	}
	if fn == nil {
		g.CancelAlarm(ch)
		return nil
	}
	g.ensureStarted()

	hw := gpt1.Gpt1
	bit := uint32(1) << uint(ch)

	state := cortexm.DisableInterrupts()
	lo := g.sampleLocked()
	now := uint64(g.highWord)<<32 | uint64(lo)

	target := uint32(deadline)
	if deadline <= now+2 {
		target = hw.Cnt.Load() + 3
		deadline = now
	}

	g.alarms[ch].fn = fn
	g.alarms[ch].deadline = deadline
	g.alarms[ch].armed = true

	hw.Ir.ClearBits(bit)
	setGPT1OCR(ch, target)
	hw.Sr.Store(bit)
	hw.Ir.StoreBits(bit)

	// Guard against narrow short-deadline race where CNT passed target before Ir was set.
	if int32(hw.Cnt.Load()-target) >= 0 && deadline <= now+8 {
		setGPT1OCR(ch, hw.Cnt.Load()+4)
	}
	cortexm.EnableInterrupts(state)
	return nil
}

// CancelAlarm disarms compare channel ch (0..2) on GPT1.
func (g *GPT) CancelAlarm(ch int) {
	if ch < 0 || ch >= NumAlarms || !g.started {
		return
	}
	hw := gpt1.Gpt1
	bit := uint32(1) << uint(ch)
	state := cortexm.DisableInterrupts()
	hw.Ir.ClearBits(bit)
	hw.Sr.Store(bit)
	g.alarms[ch].armed = false
	g.alarms[ch].fn = nil
	cortexm.EnableInterrupts(state)
}

func setGPT1OCR(ch int, val uint32) {
	hw := gpt1.Gpt1
	switch ch {
	case 0:
		hw.Ocr1.Store(val)
	case 1:
		hw.Ocr2.Store(val)
	case 2:
		hw.Ocr3.Store(val)
	}
}

func (g *GPT) handleIRQ() {
	hw := gpt1.Gpt1
	sr := hw.Sr.Load() & hw.Ir.Load()
	if sr == 0 {
		return
	}
	if sr&gptSRRollover != 0 {
		hw.Sr.Store(gptSRRollover)
	}
	lo := g.sampleLocked()
	now := uint64(g.highWord)<<32 | uint64(lo)

	for ch := 0; ch < NumAlarms; ch++ {
		bit := uint32(1) << uint(ch)
		if sr&bit == 0 {
			continue
		}
		hw.Sr.Store(bit)
		if !g.alarms[ch].armed {
			hw.Ir.ClearBits(bit)
			continue
		}
		if now < g.alarms[ch].deadline {
			// Multi-wrap alarm > 2^32 us in the future; wait for target wrap.
			continue
		}
		fn := g.alarms[ch].fn
		g.alarms[ch].armed = false
		g.alarms[ch].fn = nil
		hw.Ir.ClearBits(bit)
		if fn != nil {
			fn(now)
		}
	}
}

//sigo:interrupt gpt1Handler Gpt1Handler
func gpt1Handler() {
	GPT1.handleIRQ()
}

// GPT2Counter exposes the system 1 MHz GPT2 timer as a read-only Counter.
type gpt2Counter struct{}

var GPT2Counter coretimer.Counter = gpt2Counter{}

func (gpt2Counter) Tick() uint64              { return imxrt1062.Micros64() }
func (gpt2Counter) Resolution() time.Duration { return time.Microsecond }

// PITChannel drives one of the four 32-bit Periodic Interrupt Timer channels
// (PIT0..PIT3) clocked from the 24 MHz PERCLK root.
type PITChannel uint8

var _ coretimer.Periodic = PIT0

const (
	PIT0 PITChannel = 0
	PIT1 PITChannel = 1
	PIT2 PITChannel = 2
	PIT3 PITChannel = 3
)

var pitCallbacks [4]func()

// StartPeriodic arms PIT channel p (0..3) to fire fn every period.
func (p PITChannel) StartPeriodic(period time.Duration, fn func()) error {
	if p > PIT3 || period <= 0 || fn == nil {
		return corehal.ErrInvalidParameter
	}
	// 24 ticks per microsecond at 24 MHz PERCLK.
	ticks := (uint64(period)*24 + 500) / 1000
	if ticks < 2 {
		ticks = 2
	}
	if ticks > 0xFFFF_FFFF {
		return corehal.ErrInvalidParameter
	}

	ccm.Ccm.Ccgr1.StoreBits(3 << 12) // PIT
	pit.Pit.Mcr.Store(0)             // MDIS=0, FRZ=0

	state := cortexm.DisableInterrupts()
	ch := &pit.Pit.Timer[p]
	ch.Tctrl.Store(0)
	ch.Tflg.Store(1)
	pitCallbacks[p] = fn
	ch.Ldval.Store(uint32(ticks - 1))
	ch.Tctrl.Store((1 << 1) | 1) // TIE | TEN
	imxrt1062.IrqPit.SetPriority(0x80)
	imxrt1062.IrqPit.Enable()
	cortexm.EnableInterrupts(state)
	return nil
}

// Stop disables PIT channel p.
func (p PITChannel) Stop() {
	if p > PIT3 {
		return
	}
	state := cortexm.DisableInterrupts()
	ch := &pit.Pit.Timer[p]
	ch.Tctrl.Store(0)
	ch.Tflg.Store(1)
	pitCallbacks[p] = nil
	cortexm.EnableInterrupts(state)
}

//sigo:interrupt pitHandler PitHandler
func pitHandler() {
	for i := 0; i < 4; i++ {
		ch := &pit.Pit.Timer[i]
		if ch.Tflg.Load()&1 == 0 {
			continue
		}
		ch.Tflg.Store(1)
		if fn := pitCallbacks[i]; fn != nil {
			fn()
		}
	}
}
