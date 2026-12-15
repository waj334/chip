//go:build stm32h7x3

package stm32h7x3

import (
	// The shared STM32H7 package sets SysTick and NVIC defaults.
	_ "pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7"
)
