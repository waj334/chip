//go:build stm32h7

package stm32h7

import (
	"pkg.si-go.dev/chip/arm/cortexm"
)

func init() {
	// SysTick counts at 100 MHz by default on every STM32H7 core.
	cortexm.SysTickFrequency = 100_000_000

	// NVIC priorities use all 8 bits of each priority register.
	cortexm.IrqPriorityMask = 0xFF
}
