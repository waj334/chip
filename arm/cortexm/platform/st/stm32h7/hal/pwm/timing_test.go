package pwm

import (
	"testing"
	"time"

	corepwm "pkg.si-go.dev/chip/core/hal/pwm"
)

const stm32h7TimerClkHz = 240_000_000

func decodeHardwareDeadTimeNs(timerClkHz uint64, ckd, dtg uint8) uint64 {
	dtsHz := timerClkHz >> ckd
	var ticks uint64
	switch {
	case dtg&0x80 == 0:
		ticks = uint64(dtg & 0x7F)
	case dtg&0xC0 == 0x80:
		ticks = (64 + uint64(dtg&0x3F)) * 2
	case dtg&0xE0 == 0xC0:
		ticks = (32 + uint64(dtg&0x1F)) * 8
	default:
		ticks = (32 + uint64(dtg&0x1F)) * 16
	}
	return (ticks * 1_000_000_000) / dtsHz
}

func TestSolveTimebase240MHz(t *testing.T) {
	// 1. 25 kHz quiet motor control on 16-bit TIM1 (EdgeAligned):
	tb, err := solveTimebase(stm32h7TimerClkHz, 25_000, 0, 0xFFFF, corepwm.EdgeAligned)
	if err != nil {
		t.Fatalf("25 kHz edge: %v", err)
	}
	if tb.psc != 0 || tb.arr != 9599 || tb.maxCompare != 9600 || tb.actualHz != 25_000 {
		t.Fatalf("25 kHz edge = %+v, want psc=0 arr=9599 max=9600 hz=25000", tb)
	}

	// 2. 25 kHz motor control on 16-bit TIM1 (CenterAligned):
	tbCenter, err := solveTimebase(stm32h7TimerClkHz, 25_000, 0, 0xFFFF, corepwm.CenterAligned)
	if err != nil {
		t.Fatalf("25 kHz center: %v", err)
	}
	if tbCenter.psc != 0 || tbCenter.arr != 4800 || tbCenter.maxCompare != 4800 || tbCenter.actualHz != 25_000 {
		t.Fatalf("25 kHz center = %+v, want psc=0 arr=4800 max=4800 hz=25000", tbCenter)
	}

	// 3. 50 Hz servo control (20 ms period) on 16-bit timer:
	tbServo16, err := solveTimebase(stm32h7TimerClkHz, 0, 20*time.Millisecond, 0xFFFF, corepwm.EdgeAligned)
	if err != nil {
		t.Fatalf("50 Hz 16-bit: %v", err)
	}
	if tbServo16.maxCompare > 0xFFFF || tbServo16.maxCompare < 60000 {
		t.Fatalf("50 Hz 16-bit maxCompare = %d, want in [60000..65535]", tbServo16.maxCompare)
	}
	if tbServo16.actualHz != 50 {
		t.Fatalf("50 Hz 16-bit actualHz = %d, want 50", tbServo16.actualHz)
	}

	// 4. 50 Hz servo control on 32-bit TIM5 (unprescaled 4.8M tick resolution!):
	tbServo32, err := solveTimebase(stm32h7TimerClkHz, 0, 20*time.Millisecond, 0xFFFF_FFFF, corepwm.EdgeAligned)
	if err != nil {
		t.Fatalf("50 Hz 32-bit: %v", err)
	}
	if tbServo32.psc != 0 || tbServo32.maxCompare != 4_800_000 {
		t.Fatalf("50 Hz 32-bit = %+v, want psc=0 max=4800000", tbServo32)
	}

	// 5. 1 Hz slow period on 16-bit timer:
	tb1Hz, err := solveTimebase(stm32h7TimerClkHz, 1, 0, 0xFFFF, corepwm.EdgeAligned)
	if err != nil {
		t.Fatalf("1 Hz 16-bit: %v", err)
	}
	if tb1Hz.actualHz != 1 || tb1Hz.maxCompare > 0xFFFF {
		t.Fatalf("1 Hz 16-bit = %+v", tb1Hz)
	}
}

func TestEncodeDeadTime(t *testing.T) {
	cases := []time.Duration{
		50 * time.Nanosecond,
		200 * time.Nanosecond,
		750 * time.Nanosecond,
		1500 * time.Nanosecond,
		3 * time.Microsecond,
		10 * time.Microsecond,
	}
	for _, want := range cases {
		ckd, dtg, err := encodeDeadTime(stm32h7TimerClkHz, want)
		if err != nil {
			t.Fatalf("encodeDeadTime(%v): %v", want, err)
		}
		gotNs := decodeHardwareDeadTimeNs(stm32h7TimerClkHz, ckd, dtg)
		// Allow 1ns integer truncation when converting back from 240 MHz ticks:
		if gotNs+4 < uint64(want) {
			t.Fatalf("encodeDeadTime(%v) -> ckd=%d dtg=0x%02x (%d ns < %d ns)", want, ckd, dtg, gotNs, want)
		}
		// Should remain within reasonable step granularity (< 15% above requested).
		if gotNs > uint64(want)*115/100+10 {
			t.Fatalf("encodeDeadTime(%v) -> %d ns (too coarse)", want, gotNs)
		}
	}
}
