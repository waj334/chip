//go:build stm32h7x7 && cortexm7

package pin

import (
	"unsafe"

	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7x7/reg/exti"
)

// This core's EXTI interrupt mask and pending registers for lines 0-31.
// Each core has its own set; this file selects CPU1 (Cortex-M7):
// EXTI_CPUIMR1 at 0x80 and EXTI_CPUPR1 at 0x88.
var (
	extiIMR1 = (*uint32)(unsafe.Pointer(&exti.Exti.Cpuimr1))
	extiPR1  = (*uint32)(unsafe.Pointer(&exti.Exti.Cpupr1))
)
