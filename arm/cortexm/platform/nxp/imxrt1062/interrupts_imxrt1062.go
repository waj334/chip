//go:build arm && !riscv && !xtensa && imxrt1062 && imxrt1062

package imxrt1062

import "pkg.si-go.dev/chip/arm/cortexm"

const (
	// IrqReset Reset Vector, invoked on Power up and warm reset.
	IrqReset cortexm.Interrupt = -15

	// IrqNmi Non maskable Interrupt, cannot be stopped or preempted.
	IrqNmi cortexm.Interrupt = -14

	// IrqHardfault Hard Fault, all classes of Fault.
	IrqHardfault cortexm.Interrupt = -13

	// IrqMemoryManage Memory Management, MPU mismatch, including Access Violation and No Match.
	IrqMemoryManage cortexm.Interrupt = -12

	// IrqBusFault Bus Fault, Pre-Fetch-, Memory Access Fault, other address/memory related Fault.
	IrqBusFault cortexm.Interrupt = -11

	// IrqUsageFault Usage Fault, i.e. Undef Instruction, Illegal State Transition
	IrqUsageFault cortexm.Interrupt = -10

	// IrqSvCall System Service Call via SVC instruction.
	IrqSvCall cortexm.Interrupt = -5

	// IrqDebugMonitor Debug Monitor.
	IrqDebugMonitor cortexm.Interrupt = -4

	// IrqPendSv Pendable request for system service.
	IrqPendSv cortexm.Interrupt = -2

	// IrqSysTick System Tick Timer.
	IrqSysTick cortexm.Interrupt = -1

	IrqDma0Dma16         cortexm.Interrupt = 0
	IrqDma1Dma17         cortexm.Interrupt = 1
	IrqDma2Dma18         cortexm.Interrupt = 2
	IrqDma3Dma19         cortexm.Interrupt = 3
	IrqDma4Dma20         cortexm.Interrupt = 4
	IrqDma5Dma21         cortexm.Interrupt = 5
	IrqDma6Dma22         cortexm.Interrupt = 6
	IrqDma7Dma23         cortexm.Interrupt = 7
	IrqDma8Dma24         cortexm.Interrupt = 8
	IrqDma9Dma25         cortexm.Interrupt = 9
	IrqDma10Dma26        cortexm.Interrupt = 10
	IrqDma11Dma27        cortexm.Interrupt = 11
	IrqDma12Dma28        cortexm.Interrupt = 12
	IrqDma13Dma29        cortexm.Interrupt = 13
	IrqDma14Dma30        cortexm.Interrupt = 14
	IrqDma15Dma31        cortexm.Interrupt = 15
	IrqDmaError          cortexm.Interrupt = 16
	IrqCti0Error         cortexm.Interrupt = 17
	IrqCti1Error         cortexm.Interrupt = 18
	IrqCore              cortexm.Interrupt = 19
	IrqLpuart1           cortexm.Interrupt = 20
	IrqLpuart2           cortexm.Interrupt = 21
	IrqLpuart3           cortexm.Interrupt = 22
	IrqLpuart4           cortexm.Interrupt = 23
	IrqLpuart5           cortexm.Interrupt = 24
	IrqLpuart6           cortexm.Interrupt = 25
	IrqLpuart7           cortexm.Interrupt = 26
	IrqLpuart8           cortexm.Interrupt = 27
	IrqLpi2c1            cortexm.Interrupt = 28
	IrqLpi2c2            cortexm.Interrupt = 29
	IrqLpi2c3            cortexm.Interrupt = 30
	IrqLpi2c4            cortexm.Interrupt = 31
	IrqLpspi1            cortexm.Interrupt = 32
	IrqLpspi2            cortexm.Interrupt = 33
	IrqLpspi3            cortexm.Interrupt = 34
	IrqLpspi4            cortexm.Interrupt = 35
	IrqCan1              cortexm.Interrupt = 36
	IrqCan2              cortexm.Interrupt = 37
	IrqFlexram           cortexm.Interrupt = 38
	IrqKpp               cortexm.Interrupt = 39
	IrqTscDig            cortexm.Interrupt = 40
	IrqGprIrq            cortexm.Interrupt = 41
	IrqLcdif             cortexm.Interrupt = 42
	IrqCsi               cortexm.Interrupt = 43
	IrqPxp               cortexm.Interrupt = 44
	IrqWdog2             cortexm.Interrupt = 45
	IrqSnvsHpWrapper     cortexm.Interrupt = 46
	IrqSnvsHpWrapperTz   cortexm.Interrupt = 47
	IrqSnvsLpWrapper     cortexm.Interrupt = 48
	IrqCsu               cortexm.Interrupt = 49
	IrqDcp               cortexm.Interrupt = 50
	IrqDcpVmi            cortexm.Interrupt = 51
	IrqReserved68        cortexm.Interrupt = 52
	IrqTrng              cortexm.Interrupt = 53
	IrqSjc               cortexm.Interrupt = 54
	IrqBee               cortexm.Interrupt = 55
	IrqSai1              cortexm.Interrupt = 56
	IrqSai2              cortexm.Interrupt = 57
	IrqSai3Rx            cortexm.Interrupt = 58
	IrqSai3Tx            cortexm.Interrupt = 59
	IrqSpdif             cortexm.Interrupt = 60
	IrqPmuEvent          cortexm.Interrupt = 61
	IrqReserved78        cortexm.Interrupt = 62
	IrqTempLowHigh       cortexm.Interrupt = 63
	IrqTempPanic         cortexm.Interrupt = 64
	IrqUsbPhy1           cortexm.Interrupt = 65
	IrqUsbPhy2           cortexm.Interrupt = 66
	IrqAdc1              cortexm.Interrupt = 67
	IrqAdc2              cortexm.Interrupt = 68
	IrqDcdc              cortexm.Interrupt = 69
	IrqReserved86        cortexm.Interrupt = 70
	IrqReserved87        cortexm.Interrupt = 71
	IrqGpio1Int0         cortexm.Interrupt = 72
	IrqGpio1Int1         cortexm.Interrupt = 73
	IrqGpio1Int2         cortexm.Interrupt = 74
	IrqGpio1Int3         cortexm.Interrupt = 75
	IrqGpio1Int4         cortexm.Interrupt = 76
	IrqGpio1Int5         cortexm.Interrupt = 77
	IrqGpio1Int6         cortexm.Interrupt = 78
	IrqGpio1Int7         cortexm.Interrupt = 79
	IrqGpio1Combined015  cortexm.Interrupt = 80
	IrqGpio1Combined1631 cortexm.Interrupt = 81
	IrqGpio2Combined015  cortexm.Interrupt = 82
	IrqGpio2Combined1631 cortexm.Interrupt = 83
	IrqGpio3Combined015  cortexm.Interrupt = 84
	IrqGpio3Combined1631 cortexm.Interrupt = 85
	IrqGpio4Combined015  cortexm.Interrupt = 86
	IrqGpio4Combined1631 cortexm.Interrupt = 87
	IrqGpio5Combined015  cortexm.Interrupt = 88
	IrqGpio5Combined1631 cortexm.Interrupt = 89
	IrqFlexio1           cortexm.Interrupt = 90
	IrqFlexio2           cortexm.Interrupt = 91
	IrqWdog1             cortexm.Interrupt = 92
	IrqRtwdog            cortexm.Interrupt = 93
	IrqEwm               cortexm.Interrupt = 94
	IrqCcm1              cortexm.Interrupt = 95
	IrqCcm2              cortexm.Interrupt = 96
	IrqGpc               cortexm.Interrupt = 97
	IrqSrc               cortexm.Interrupt = 98
	IrqReserved115       cortexm.Interrupt = 99
	IrqGpt1              cortexm.Interrupt = 100
	IrqGpt2              cortexm.Interrupt = 101
	IrqPwm10             cortexm.Interrupt = 102
	IrqPwm11             cortexm.Interrupt = 103
	IrqPwm12             cortexm.Interrupt = 104
	IrqPwm13             cortexm.Interrupt = 105
	IrqPwm1Fault         cortexm.Interrupt = 106
	IrqFlexspi2          cortexm.Interrupt = 107
	IrqFlexspi           cortexm.Interrupt = 108
	IrqSemc              cortexm.Interrupt = 109
	IrqUsdhc1            cortexm.Interrupt = 110
	IrqUsdhc2            cortexm.Interrupt = 111
	IrqUsbOtg2           cortexm.Interrupt = 112
	IrqUsbOtg1           cortexm.Interrupt = 113
	IrqEnet              cortexm.Interrupt = 114
	IrqEnet1588Timer     cortexm.Interrupt = 115
	IrqXbar1Irq01        cortexm.Interrupt = 116
	IrqXbar1Irq23        cortexm.Interrupt = 117
	IrqAdcEtcIrq0        cortexm.Interrupt = 118
	IrqAdcEtcIrq1        cortexm.Interrupt = 119
	IrqAdcEtcIrq2        cortexm.Interrupt = 120
	IrqAdcEtcErrorIrq    cortexm.Interrupt = 121
	IrqPit               cortexm.Interrupt = 122
	IrqAcmp1             cortexm.Interrupt = 123
	IrqAcmp2             cortexm.Interrupt = 124
	IrqAcmp3             cortexm.Interrupt = 125
	IrqAcmp4             cortexm.Interrupt = 126
	IrqReserved143       cortexm.Interrupt = 127
	IrqReserved144       cortexm.Interrupt = 128
	IrqEnc1              cortexm.Interrupt = 129
	IrqEnc2              cortexm.Interrupt = 130
	IrqEnc3              cortexm.Interrupt = 131
	IrqEnc4              cortexm.Interrupt = 132
	IrqTmr1              cortexm.Interrupt = 133
	IrqTmr2              cortexm.Interrupt = 134
	IrqTmr3              cortexm.Interrupt = 135
	IrqTmr4              cortexm.Interrupt = 136
	IrqPwm20             cortexm.Interrupt = 137
	IrqPwm21             cortexm.Interrupt = 138
	IrqPwm22             cortexm.Interrupt = 139
	IrqPwm23             cortexm.Interrupt = 140
	IrqPwm2Fault         cortexm.Interrupt = 141
	IrqPwm30             cortexm.Interrupt = 142
	IrqPwm31             cortexm.Interrupt = 143
	IrqPwm32             cortexm.Interrupt = 144
	IrqPwm33             cortexm.Interrupt = 145
	IrqPwm3Fault         cortexm.Interrupt = 146
	IrqPwm40             cortexm.Interrupt = 147
	IrqPwm41             cortexm.Interrupt = 148
	IrqPwm42             cortexm.Interrupt = 149
	IrqPwm43             cortexm.Interrupt = 150
	IrqPwm4Fault         cortexm.Interrupt = 151
	IrqEnet2             cortexm.Interrupt = 152
	IrqEnet21588Timer    cortexm.Interrupt = 153
	IrqCan3              cortexm.Interrupt = 154
	IrqReserved171       cortexm.Interrupt = 155
	IrqFlexio3           cortexm.Interrupt = 156
	IrqGpio6789          cortexm.Interrupt = 157
)
