//go:build arm && cortexm && thumb2 && !fpu

package gdbstub

const hasHardwareFPU = false
const numGDBRegs = 17
