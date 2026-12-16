//go:build imxrt1062

// Package rng drives the NXP i.MX RT1062 True Random Number Generator (TRNG).
package rng

import (
	"runtime"
	"sync"

	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062/reg/ccm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062/reg/trng"
	corerng "pkg.si-go.dev/chip/core/hal/rng"
)

// Device is the i.MX RT1062 hardware TRNG. It implements core/hal/rng.RNG.
type Device struct {
	mutex   sync.Mutex
	started bool
	pool    [16]uint32
	poolIdx int
}

var (
	trngInstance Device
	// TRNG is the on-chip hardware True Random Number Generator.
	TRNG = &trngInstance
)

var _ corerng.RNG = (*Device)(nil)

const (
	mctlSAMPModeVonNeumann uint32 = 0
	mctlSAMPModeRaw        uint32 = 1
	mctlTRNGAcc            uint32 = 1 << 5
	mctlRstDef             uint32 = 1 << 6
	mctlForSclk            uint32 = 1 << 7
	mctlEntVal             uint32 = 1 << 10
	mctlErr                uint32 = 1 << 12
	mctlPrgm               uint32 = 1 << 16
)

func (d *Device) initLocked() {
	if d.started {
		return
	}
	// Ungate TRNG clock in CCM CCGR6 (CG6).
	ccm.Ccm.Ccgr6.StoreBits(3 << 12)

	hw := trng.Trng
	// Enter Program Mode, reset defaults, and apply NXP MCUXpresso SDK statistical
	// check limits calibrated for 512-bit ring-oscillator blocks.
	hw.Mctl.Store(mctlPrgm | mctlErr)
	hw.Mctl.Store(mctlPrgm | mctlRstDef | mctlErr)

	hw.Sdctl.Store((3200 << 16) | 512) // ENT_DLY=3200, SAMP_SIZE=512
	hw.Sblim.Store(63)
	hw.Scmisc.Store((1 << 16) | 32) // RTY_CT=1, LRUN_MAX=32
	hw.Frqmin.Store(1600)
	hw.Frqmax().Store(30000)
	hw.Scml().Store((122 << 16) | 317)  // MONO_RNG=122, MONO_MAX=317
	hw.Scr1l().Store((80 << 16) | 107)  // RUN1_RNG=80,  RUN1_MAX=107
	hw.Scr2l().Store((55 << 16) | 62)   // RUN2_RNG=55,  RUN2_MAX=62
	hw.Scr3l().Store((39 << 16) | 39)   // RUN3_RNG=39,  RUN3_MAX=39
	hw.Scr4l().Store((26 << 16) | 26)   // RUN4_RNG=26,  RUN4_MAX=26
	hw.Scr5l().Store((18 << 16) | 18)   // RUN5_RNG=18,  RUN5_MAX=18
	hw.Scr6pl().Store((17 << 16) | 17)  // RUN6P_RNG=17, RUN6P_MAX=17
	hw.Pkrmax.Store(1600)
	hw.Pkrrng.Store(570)

	// Switch to Run Mode with TRNG access enabled (MCTL.TRNG_ACC=1, PRGM=0).
	hw.Mctl.Store(mctlTRNGAcc | mctlSAMPModeRaw)
	// Trigger initial entropy generation by reading ENT[15].
	_ = hw.Ent[15].Load()

	d.poolIdx = len(d.pool)
	d.started = true
}

func (d *Device) refillLocked() {
	hw := trng.Trng
	for {
		mctl := hw.Mctl.Load()
		if mctl&mctlErr != 0 {
			// Clear transient statistical test flag (preserving TRNG_ACC) and trigger a fresh block.
			hw.Mctl.Store(mctlTRNGAcc | mctlSAMPModeRaw | mctlErr)
			_ = hw.Ent[15].Load()
			continue
		}
		if mctl&mctlEntVal != 0 {
			break
		}
		runtime.Gosched()
	}
	// Reading ENT[15] last clears ENT_VAL and starts generating the next 512 bits.
	for i := 0; i < 16; i++ {
		d.pool[i] = hw.Ent[i].Load()
	}
	d.poolIdx = 0
}

func (d *Device) nextWordLocked() uint32 {
	d.initLocked()
	if d.poolIdx >= len(d.pool) {
		d.refillLocked()
	}
	v := d.pool[d.poolIdx]
	d.poolIdx++
	return v
}

// Uint32 returns 32 random bits from the hardware TRNG.
func (d *Device) Uint32() uint32 {
	d.mutex.Lock()
	v := d.nextWordLocked()
	d.mutex.Unlock()
	return v
}

// Uint64 returns 64 random bits from the hardware TRNG.
func (d *Device) Uint64() uint64 {
	d.mutex.Lock()
	lo := d.nextWordLocked()
	hi := d.nextWordLocked()
	d.mutex.Unlock()
	return uint64(hi)<<32 | uint64(lo)
}

// Read fills p with random bytes from the hardware TRNG.
func (d *Device) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	d.mutex.Lock()
	i := 0
	for i < len(p) {
		w := d.nextWordLocked()
		for b := 0; b < 4 && i < len(p); b++ {
			p[i] = byte(w)
			w >>= 8
			i++
		}
	}
	d.mutex.Unlock()
	return len(p), nil
}
