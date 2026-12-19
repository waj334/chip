//go:build arm && cortexm && thumb2 && nilguard

package gdbstub

// ignoreNilGuardRegion tells mpuAllowsByte to ignore the region the runtime
// uses to fault nil pointer accesses (cortexm.initNilGuard), so the debugger
// can still read the first 4 KB. The probes reach it: they run with the MPU
// suspended.
const ignoreNilGuardRegion = true
