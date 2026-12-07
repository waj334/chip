package pwm

import (
	"testing"
	"time"

	"pkg.si-go.dev/chip/core/hal/timer"
)

type mockPin struct {
	level       bool
	transitions int
}

func (p *mockPin) Set(on bool) {
	if p.level != on {
		p.level = on
		p.transitions++
	}
}

type mockOneShotTimer struct {
	now      uint64
	res      time.Duration
	armed    bool
	deadline uint64
	cb       timer.AlarmFunc
	armCount int
}

func (m *mockOneShotTimer) Tick() uint64              { return m.now }
func (m *mockOneShotTimer) Resolution() time.Duration { return m.res }

func (m *mockOneShotTimer) SetOneShot(deadline uint64, fn timer.AlarmFunc) {
	m.armed = fn != nil
	m.deadline = deadline
	m.cb = fn
	if fn != nil {
		m.armCount++
	}
}

func (m *mockOneShotTimer) CancelOneShot() {
	m.armed = false
	m.cb = nil
}

func (m *mockOneShotTimer) stepNext() bool {
	if !m.armed || m.cb == nil {
		return false
	}
	if m.deadline > m.now {
		m.now = m.deadline
	}
	fn := m.cb
	m.armed = false
	m.cb = nil
	fn(m.now)
	return true
}

func TestScaleDutyAndPulseWidth(t *testing.T) {
	if _, ok := ScaleDuty(1, 0, 1000); ok {
		t.Fatal("expected denom=0 to fail")
	}
	if got, ok := ScaleDuty(0, 255, 1000); !ok || got != 0 {
		t.Fatalf("ScaleDuty(0/255) = (%d, %v), want (0, true)", got, ok)
	}
	if got, ok := ScaleDuty(255, 255, 1000); !ok || got != 1000 {
		t.Fatalf("ScaleDuty(255/255) = (%d, %v), want (1000, true)", got, ok)
	}
	if got, ok := ScaleDuty(1, 2, 9600); !ok || got != 4800 {
		t.Fatalf("ScaleDuty(1/2, 9600) = (%d, %v), want (4800, true)", got, ok)
	}

	// 1.5 ms servo neutral pulse inside a 20 ms (50 Hz) frame with Max=20000:
	got, ok := PulseWidthToTicks(1500*time.Microsecond, 20*time.Millisecond, 20000)
	if !ok || got != 1500 {
		t.Fatalf("PulseWidthToTicks(1.5ms/20ms) = (%d, %v), want (1500, true)", got, ok)
	}
}

func TestGamma16Properties(t *testing.T) {
	if got := Gamma16(0); got != 0 {
		t.Fatalf("Gamma16(0) = %d, want 0", got)
	}
	if got := Gamma16(1); got == 0 {
		t.Fatal("Gamma16(1) should be non-zero")
	}
	if got := Gamma16(255); got != 65535 {
		t.Fatalf("Gamma16(255) = %d, want 65535", got)
	}
	prev := uint16(0)
	for i := 1; i <= 255; i++ {
		cur := Gamma16(uint8(i))
		if cur < prev {
			t.Fatalf("Gamma16 not monotonic at %d: %d < %d", i, cur, prev)
		}
		prev = cur
	}
	// Midpoint (128) should be noticeably below linear 50% (32768) for perceptual gamma.
	if mid := Gamma16(128); mid >= 24000 || mid <= 6000 {
		t.Fatalf("Gamma16(128) = %d, expected perceptual mid-range", mid)
	}
}

func TestSoftwareGroupEdgeSchedulingAndStaticIdle(t *testing.T) {
	tmr := &mockOneShotTimer{now: 1000, res: time.Microsecond}
	var grp SoftwareGroup[*mockPin, *mockOneShotTimer]
	if err := grp.Configure(SoftwareConfig[*mockOneShotTimer]{
		Timer:     tmr,
		Frequency: 500, // 2000 us period
	}); err != nil {
		t.Fatalf("Configure: %v", err)
	}
	if grp.Max() != 2000 {
		t.Fatalf("Max() = %d, want 2000", grp.Max())
	}

	pR := &mockPin{level: false}
	pG := &mockPin{level: false}
	pB := &mockPin{level: true}

	// Common-anode active-low RGB channels + active-high motor/LED channel:
	chR, err := grp.AddChannel(SoftwareChannelConfig[*mockPin]{Pin: pR, Polarity: ActiveLow})
	if err != nil {
		t.Fatalf("AddChannel R: %v", err)
	}
	chG, err := grp.AddChannel(SoftwareChannelConfig[*mockPin]{Pin: pG, Polarity: ActiveLow})
	if err != nil {
		t.Fatalf("AddChannel G: %v", err)
	}
	chM, err := grp.AddChannel(SoftwareChannelConfig[*mockPin]{Pin: pB, Polarity: ActiveHigh})
	if err != nil {
		t.Fatalf("AddChannel M: %v", err)
	}

	// At 0% initial duty, active-low pins must be HIGH (off) and active-high LOW,
	// with zero timer interrupts armed.
	if !pR.level || !pG.level || pB.level {
		t.Fatalf("initial pin levels = (%v, %v, %v), want (true, true, false)", pR.level, pG.level, pB.level)
	}
	if tmr.armed {
		t.Fatal("timer should not be armed when all channels are static 0%")
	}

	// Setting 100% static duty should also stay interrupt-free!
	chR.Set(2000)
	if pR.level != false || tmr.armed {
		t.Fatalf("100%% active-low: level=%v armed=%v, want false/false", pR.level, tmr.armed)
	}

	// Set intermediate duties: R=25% (500 ticks), G=25% (500 ticks, coalesced!), M=75% (1500 ticks).
	if err := chR.SetDuty(1, 4); err != nil {
		t.Fatal(err)
	}
	if err := chG.SetDuty(1, 4); err != nil {
		t.Fatal(err)
	}
	if err := chM.SetDuty(3, 4); err != nil {
		t.Fatal(err)
	}
	if !tmr.armed {
		t.Fatal("expected timer armed for intermediate duties")
	}

	// Step 0: start of period at t=1000 -> R=low(on), G=low(on), M=high(on), next edge at +500 (t=1500).
	tmr.stepNext()
	if pR.level != false || pG.level != false || pB.level != true {
		t.Fatalf("at t=0: levels=(%v,%v,%v), want (false,false,true)", pR.level, pG.level, pB.level)
	}
	if tmr.deadline != 1500 {
		t.Fatalf("coalesced first edge deadline = %d, want 1500", tmr.deadline)
	}

	// Step 1: at t=1500 (+500 us) -> R and G turn off (high), M stays on (high), next edge at +1500 (t=2500).
	tmr.stepNext()
	if pR.level != true || pG.level != true || pB.level != true {
		t.Fatalf("at t=500: levels=(%v,%v,%v), want (true,true,true)", pR.level, pG.level, pB.level)
	}
	if tmr.deadline != 2500 {
		t.Fatalf("second edge deadline = %d, want 2500", tmr.deadline)
	}

	// Step 2: at t=2500 (+1500 us) -> M turns off (low), next edge is period wrap at t=3000.
	tmr.stepNext()
	if pB.level != false || tmr.deadline != 3000 {
		t.Fatalf("at t=1500: M=%v deadline=%d, want false/3000", pB.level, tmr.deadline)
	}

	// Returning all channels to static 0%/100% stops the interrupt chain on next step.
	chR.Set(0)
	chG.Set(2000)
	chM.Set(0)
	tmr.stepNext()
	if tmr.armed {
		t.Fatal("expected timer to park once all channels return to static levels")
	}
	if pR.level != true || pG.level != false || pB.level != false {
		t.Fatalf("parked levels=(%v,%v,%v), want (true,false,false)", pR.level, pG.level, pB.level)
	}
}

func TestSoftwareZeroAllocations(t *testing.T) {
	tmr := &mockOneShotTimer{now: 100, res: time.Microsecond}
	var grp SoftwareGroup[*mockPin, *mockOneShotTimer]
	if err := grp.Configure(SoftwareConfig[*mockOneShotTimer]{Timer: tmr, Frequency: 1000}); err != nil {
		t.Fatal(err)
	}
	p := &mockPin{}
	ch, err := grp.AddChannel(SoftwareChannelConfig[*mockPin]{Pin: p, Polarity: ActiveHigh})
	if err != nil {
		t.Fatal(err)
	}

	allocs := testing.AllocsPerRun(100, func() {
		_ = ch.SetDuty(333, 1000)
		tmr.stepNext()
		_ = ch.SetPulseWidth(500 * time.Microsecond)
		tmr.stepNext()
	})
	if allocs != 0 {
		t.Fatalf("SoftwareGroup hot path allocated %.1f objects/run, want 0", allocs)
	}
}
