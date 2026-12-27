//go:build stm32h7x7 && cortexm7

package stm32h7x7

const (
	// hsemCoreID is the STM32H747/H757 bus-master COREID for Cortex-M7 (RM0399).
	hsemCoreID uint32 = 0x3

	// rccCoreAhb4EnrOff is RCC_AHB4ENR (CPU1).
	rccCoreAhb4EnrOff uintptr = 0x0E0
)
