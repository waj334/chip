//go:build stm32h7x7 && cortexm4

package stm32h7x7

const (
	// hsemCoreID is the STM32H747/H757 bus-master COREID for Cortex-M4 (RM0399).
	hsemCoreID uint32 = 0x1

	// rccCoreAhb4EnrOff is RCC_C2_AHB4ENR (CPU2).
	rccCoreAhb4EnrOff uintptr = 0x1A0
)
