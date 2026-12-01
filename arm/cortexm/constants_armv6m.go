//go:build armv6m

package cortexm

const (
	defaultPsrValue uintptr = 0x0100_0000 // EPSR.T must always be set on Cortex-M (ARMv6-M is Thumb-only).
	thumbEnabledBit         = 1
)
