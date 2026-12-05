//go:build stm32h7x7 && cortexm4

package pin

import (
	"unsafe"

	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7x7/reg/exti"
)

// This core's EXTI interrupt mask and pending registers for lines 0-31.
// Each core has its own set; this file selects CPU2 (Cortex-M4):
// EXTI_C2IMR1 at 0xC0 and EXTI_C2PR1 at 0xC8.
var (
	extiIMR1 = (*uint32)(unsafe.Pointer(&exti.Exti.C2imr1))
	extiPR1  = (*uint32)(unsafe.Pointer(&exti.Exti.C2pr1))
)
