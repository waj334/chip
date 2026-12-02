package pwm

import (
	"time"

	corehal "pkg.si-go.dev/chip/core/hal"
	corepwm "pkg.si-go.dev/chip/core/hal/pwm"
)

type timebaseParams struct {
	psc        uint16
	arr        uint32
	maxCompare uint32
	actualHz   uint32
	actualNs   int64
}

// solveTimebase computes the smallest 16-bit prescaler (PSC) that maximizes the
// auto-reload count (ARR) within maxCounter for the requested carrier frequency
// or period.
//
// For EdgeAligned mode, maxCounter is capped at counterMask-1 so maxCompare =
// ARR+1 fits inside the hardware CCR register, allowing both 0% (CCR=0) and
// 100% static active output (CCR=ARR+1) without wrap pulses.
// For CenterAligned mode, period = 2*ARR*(PSC+1) timer clocks and maxCompare =
// ARR achieves 0%..100% symmetrically.
func solveTimebase(
	timerClkHz uint64,
	freqHz uint32,
	period time.Duration,
	counterMask uint32,
	alignment corepwm.Alignment,
) (timebaseParams, error) {
	if timerClkHz == 0 || counterMask < 2 {
		return timebaseParams{}, corehal.ErrInvalidConfig
	}

	var totalClocks uint64
	if period > 0 {
		pNs := uint64(period)
		// Rounded: timerClkHz * periodNs / 1e9
		// Avoid uint64 overflow when timerClkHz (~240e6) * pNs (>76s):
		sec := pNs / uint64(time.Second)
		remNs := pNs % uint64(time.Second)
		totalClocks = sec*timerClkHz + (remNs*timerClkHz+500_000_000)/1_000_000_000
	} else {
		if freqHz == 0 {
			freqHz = 1_000
		}
		totalClocks = (timerClkHz + uint64(freqHz)/2) / uint64(freqHz)
	}

	if alignment == corepwm.CenterAligned {
		// Center-aligned period is 2 * ARR * (PSC + 1) clocks.
		halfClocks := (totalClocks + 1) / 2
		if halfClocks == 0 {
			halfClocks = 1
		}
		maxARR := uint64(counterMask)
		psc64 := (halfClocks + maxARR - 1) / maxARR
		if psc64 == 0 {
			psc64 = 1
		}
		if psc64 > 65536 {
			return timebaseParams{}, corehal.ErrInvalidParameter
		}
		arr64 := (halfClocks + psc64/2) / psc64
		if arr64 < 1 {
			arr64 = 1
		}
		if arr64 > maxARR {
			arr64 = maxARR
		}
		actualClocks := 2 * arr64 * psc64
		return finalizeTimebase(timerClkHz, uint16(psc64-1), uint32(arr64), uint32(arr64), actualClocks), nil
	}

	// Edge-aligned mode: period is (ARR + 1) * (PSC + 1) clocks.
	// Cap (ARR + 1) <= counterMask so CCR = ARR + 1 fits in CCR without overflow.
	maxTicks := uint64(counterMask)
	if totalClocks < 2 {
		totalClocks = 2
	}
	psc64 := (totalClocks + maxTicks - 1) / maxTicks
	if psc64 == 0 {
		psc64 = 1
	}
	if psc64 > 65536 {
		return timebaseParams{}, corehal.ErrInvalidParameter
	}
	ticks64 := (totalClocks + psc64/2) / psc64
	if ticks64 < 2 {
		ticks64 = 2
	}
	if ticks64 > maxTicks {
		ticks64 = maxTicks
	}
	arr := uint32(ticks64 - 1)
	maxCmp := uint32(ticks64)
	actualClocks := ticks64 * psc64
	return finalizeTimebase(timerClkHz, uint16(psc64-1), arr, maxCmp, actualClocks), nil
}

func finalizeTimebase(timerClkHz uint64, psc uint16, arr, maxCmp uint32, actualClocks uint64) timebaseParams {
	var hz uint32
	if actualClocks > 0 {
		hz64 := (timerClkHz + actualClocks/2) / actualClocks
		if hz64 > 0xFFFF_FFFF {
			hz = 0xFFFF_FFFF
		} else {
			hz = uint32(hz64)
		}
	}
	// actualNs = actualClocks * 1e9 / timerClkHz without overflow:
	sec := actualClocks / timerClkHz
	rem := actualClocks % timerClkHz
	ns := sec*1_000_000_000 + (rem*1_000_000_000+timerClkHz/2)/timerClkHz
	return timebaseParams{
		psc:        psc,
		arr:        arr,
		maxCompare: maxCmp,
		actualHz:   hz,
		actualNs:   int64(ns),
	}
}

// encodeDeadTime computes CR1.CKD (0=/1, 1=/2, 2=/4) and BDTR.DTG[7:0] for the
// requested dead-time duration on STM32 advanced/break timers.
func encodeDeadTime(timerClkHz uint64, deadTime time.Duration) (ckd uint8, dtg uint8, err error) {
	if deadTime <= 0 {
		return 0, 0, nil
	}
	if timerClkHz == 0 {
		return 0, 0, corehal.ErrInvalidConfig
	}

	dtNs := uint64(deadTime)
	// Try CKD dividers 1 (ckd=0), 2 (ckd=1), 4 (ckd=2).
	for ckdShift := uint8(0); ckdShift <= 2; ckdShift++ {
		dtsHz := timerClkHz >> ckdShift
		// Ceiling ticks so dead-time is never shorter than requested (safety margin
		// against shoot-through in half-bridge drivers).
		ticks := (dtNs*dtsHz + 999_999_999) / 1_000_000_000
		if ticks <= 127 {
			return ckdShift, uint8(ticks), nil
		}
		if ticks <= 254 {
			step := (ticks + 1) / 2 // ceiling to multiple of 2 in [64..127]
			if step < 64 {
				step = 64
			}
			return ckdShift, 0x80 | uint8(step-64), nil
		}
		if ticks <= 504 {
			step := (ticks + 7) / 8 // ceiling to multiple of 8 in [32..63]
			if step < 32 {
				step = 32
			}
			return ckdShift, 0xC0 | uint8(step-32), nil
		}
		if ticks <= 1008 {
			step := (ticks + 15) / 16 // ceiling to multiple of 16 in [32..63]
			if step < 32 {
				step = 32
			}
			return ckdShift, 0xE0 | uint8(step-32), nil
		}
	}
	return 0, 0, corehal.ErrInvalidParameter
}
