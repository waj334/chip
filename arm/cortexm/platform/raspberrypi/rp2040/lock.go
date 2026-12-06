//go:build rp2040

package rp2040

import (
	"sync/atomic"

	"pkg.si-go.dev/chip/arm/cortexm"
)

// IRQLock is a cross-core spinlock that also masks interrupts on the core
// holding it, for state shared between both cores and interrupt handlers.
// The zero value is unlocked. Hold it only for short, non-blocking sections.
//
// It is built on sync/atomic, which the runtime implements with SIO hardware
// spinlocks on the RP2040 (the Cortex-M0+ has no LDREX/STREX).
type IRQLock struct {
	v uint32
}

// Lock masks interrupts, then spins until the lock is free. It returns the
// previous interrupt state for Unlock.
func (l *IRQLock) Lock() (state uint32) {
	for {
		state = cortexm.DisableInterrupts()
		if atomic.CompareAndSwapUint32(&l.v, 0, 1) {
			return state
		}
		cortexm.EnableInterrupts(state)
	}
}

// Unlock releases the lock and restores the interrupt state Lock returned.
func (l *IRQLock) Unlock(state uint32) {
	atomic.StoreUint32(&l.v, 0)
	cortexm.EnableInterrupts(state)
}
