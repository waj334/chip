package lx

import "pkg.si-go.dev/chip/core/hal/cycles"

// CCount is the core's CCOUNT special register, which counts core clock
// cycles from reset.
type CCount struct{}

// CCOUNT is the core's cycle counter.
var CCOUNT CCount

var _ cycles.Counter = CCount{}

// Start does nothing: CCOUNT always counts.
func (CCount) Start() error {
	return nil
}

// Cycles returns CCOUNT.
func (CCount) Cycles() uint32 {
	return CycleCount()
}
