//go:build arm && cortexm && thumb2 && fpu

package gdbstub

const hasHardwareFPU = true
const numGDBRegs = 50
