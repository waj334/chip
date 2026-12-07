//go:build rp2350

// Package rng reads the RP2350 hardware true random number generator (TRNG).
//
// The TRNG collects 192 bits per round from a ring-oscillator entropy source
// with its von Neumann, CRNGT and autocorrelation health tests enabled; a
// round that fails a test is discarded and collected again.
package rng

import (
	"runtime"
	"sync"

	corerng "pkg.si-go.dev/chip/core/hal/rng"
	"pkg.si-go.dev/chip/platform/raspberrypi/rp2350"
	"pkg.si-go.dev/chip/platform/raspberrypi/rp2350/reg/trng"
)

// Trng is the RP2350 true random number generator. It implements
// core/hal/rng.RNG.
type Trng struct {
	mutex  sync.Mutex
	inited bool
	buf    [6]uint32
	avail  int // unread words at the end of buf
}

// TRNG is the single RP2350 true random number generator.
var (
	rngInstance Trng
	TRNG        = &rngInstance
)

var _ corerng.RNG = (*Trng)(nil)

const (
	isrEHRValid    = trng.RegisterRngisrFieldEhrvalidMask
	isrAutocorrErr = trng.RegisterRngisrFieldAutocorrerrMask
	isrAll         = 0xF

	// clk_sys cycles between ring-oscillator samples (minimum 17). A 192-bit
	// round takes roughly 192 * 4 (von Neumann) * sampleCycles / clk_sys:
	// about 5 ms at 150 MHz.
	sampleCycles = 1024

	roundTimeoutUs = 100_000
)

// Init takes the TRNG out of reset. Uint64 calls it on first use.
func (r *Trng) Init() {
	r.mutex.Lock()
	r.initLocked()
	r.mutex.Unlock()
}

func (r *Trng) initLocked() {
	if r.inited {
		return
	}
	rp2350.ResetPeripheral(rp2350.ResetBitTRNG)
	configure()
	r.inited = true
}

func configure() {
	t := trng.Trng
	t.Rngimr.Store(isrAll)      // polled: mask all interrupt sources
	t.Trngdebugcontrol.Store(0) // all health tests enabled
	t.Trngconfig.Store(0)       // shortest ring-oscillator chain
	t.Samplecnt1.Store(sampleCycles)
	t.Rngicr.Store(isrAll)
}

// collectLocked runs one 192-bit round into buf.
func (r *Trng) collectLocked() {
	t := trng.Trng
	for {
		t.Rngicr.Store(isrAll)
		t.Rndsourceenable.Store(1)
		start := rp2350.Micros()
		for t.Trngvalid.Load()&1 == 0 {
			if t.Rngisr.Load()&isrAutocorrErr != 0 ||
				rp2350.Micros()-start > roundTimeoutUs {
				break
			}
			runtime.Gosched()
		}
		if t.Trngvalid.Load()&1 != 0 {
			r.buf[0] = t.Ehrdata0.Load()
			r.buf[1] = t.Ehrdata1.Load()
			r.buf[2] = t.Ehrdata2.Load()
			r.buf[3] = t.Ehrdata3.Load()
			r.buf[4] = t.Ehrdata4.Load()
			r.buf[5] = t.Ehrdata5.Load() // reading EHR_DATA5 starts a new round
			t.Rndsourceenable.Store(0)
			t.Rngicr.Store(isrAll)
			r.avail = len(r.buf)
			return
		}
		// Autocorrelation failure or a stuck source: the TRNG stops until it
		// is reset.
		t.Rndsourceenable.Store(0)
		t.Trngswreset.Store(1)
		for t.Trngbusy.Load()&1 != 0 {
		}
		configure()
	}
}

// Uint32 returns 32 random bits.
func (r *Trng) Uint32() uint32 {
	r.mutex.Lock()
	r.initLocked()
	if r.avail == 0 {
		r.collectLocked()
	}
	r.avail--
	v := r.buf[r.avail]
	r.buf[r.avail] = 0
	r.mutex.Unlock()
	return v
}

// Uint64 returns 64 random bits.
func (r *Trng) Uint64() uint64 {
	return uint64(r.Uint32())<<32 | uint64(r.Uint32())
}

// Read fills p with random bytes. It never fails.
func (r *Trng) Read(p []byte) (int, error) {
	for i := 0; i < len(p); i += 4 {
		v := r.Uint32()
		for j := 0; j < 4 && i+j < len(p); j++ {
			p[i+j] = byte(v >> (8 * j))
		}
	}
	return len(p), nil
}
