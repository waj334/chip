//go:build nilguard && !armv7m

package cortexm

// The nilguard build tag leaves the compiler's nil checks for accesses near
// address 0 to an ARMv7-M MPU region, which this core doesn't have.
var _ = nilguardNeedsAnARMv7MMPU
