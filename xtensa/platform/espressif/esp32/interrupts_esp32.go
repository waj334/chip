//go:build xtensa && esp32 && esp32

package esp32

import "pkg.si-go.dev/chip/xtensa/lx"

const (
	// IrqWifiMac WIFI_MAC
	IrqWifiMac lx.Interrupt = 0

	// IrqWifiMacNmi WIFI_MAC_NMI
	IrqWifiMacNmi lx.Interrupt = 1

	// IrqWifiBb WIFI_BB
	IrqWifiBb lx.Interrupt = 2

	// IrqBtMac BT_MAC
	IrqBtMac lx.Interrupt = 3

	// IrqBtBb BT_BB
	IrqBtBb lx.Interrupt = 4

	// IrqBtBbNmi BT_BB_NMI
	IrqBtBbNmi lx.Interrupt = 5

	// IrqRwbt RWBT
	IrqRwbt lx.Interrupt = 6

	// IrqRwble RWBLE
	IrqRwble lx.Interrupt = 7

	// IrqRwbtNmi RWBT_NMI
	IrqRwbtNmi lx.Interrupt = 8

	// IrqRwbleNmi RWBLE_NMI
	IrqRwbleNmi lx.Interrupt = 9

	// IrqSlc0 SLC0
	IrqSlc0 lx.Interrupt = 10

	// IrqSlc1 SLC1
	IrqSlc1 lx.Interrupt = 11

	// IrqUhci0 UHCI0
	IrqUhci0 lx.Interrupt = 12

	// IrqUhci1 UHCI1
	IrqUhci1 lx.Interrupt = 13

	// IrqTg0T0Level TG0_T0_LEVEL
	IrqTg0T0Level lx.Interrupt = 14

	// IrqTg0T1Level TG0_T1_LEVEL
	IrqTg0T1Level lx.Interrupt = 15

	// IrqTg0WdtLevel TG0_WDT_LEVEL
	IrqTg0WdtLevel lx.Interrupt = 16

	// IrqTg0LactLevel TG0_LACT_LEVEL
	IrqTg0LactLevel lx.Interrupt = 17

	// IrqTg1T0Level TG1_T0_LEVEL
	IrqTg1T0Level lx.Interrupt = 18

	// IrqTg1T1Level TG1_T1_LEVEL
	IrqTg1T1Level lx.Interrupt = 19

	// IrqTg1WdtLevel TG1_WDT_LEVEL
	IrqTg1WdtLevel lx.Interrupt = 20

	// IrqTg1LactLevel TG1_LACT_LEVEL
	IrqTg1LactLevel lx.Interrupt = 21

	// IrqGpio GPIO
	IrqGpio lx.Interrupt = 22

	// IrqGpioNmi GPIO_NMI
	IrqGpioNmi lx.Interrupt = 23

	// IrqFromCpuIntr0 FROM_CPU_INTR0
	IrqFromCpuIntr0 lx.Interrupt = 24

	// IrqFromCpuIntr1 FROM_CPU_INTR1
	IrqFromCpuIntr1 lx.Interrupt = 25

	// IrqFromCpuIntr2 FROM_CPU_INTR2
	IrqFromCpuIntr2 lx.Interrupt = 26

	// IrqFromCpuIntr3 FROM_CPU_INTR3
	IrqFromCpuIntr3 lx.Interrupt = 27

	// IrqSpi0 SPI0
	IrqSpi0 lx.Interrupt = 28

	// IrqSpi1 SPI1
	IrqSpi1 lx.Interrupt = 29

	// IrqSpi2 SPI2
	IrqSpi2 lx.Interrupt = 30

	// IrqSpi3 SPI3
	IrqSpi3 lx.Interrupt = 31

	// IrqI2s0 I2S0
	IrqI2s0 lx.Interrupt = 32

	// IrqI2s1 I2S1
	IrqI2s1 lx.Interrupt = 33

	// IrqUart0 UART0
	IrqUart0 lx.Interrupt = 34

	// IrqUart1 UART1
	IrqUart1 lx.Interrupt = 35

	// IrqUart2 UART2
	IrqUart2 lx.Interrupt = 36

	// IrqSdioHost SDIO_HOST
	IrqSdioHost lx.Interrupt = 37

	// IrqEthMac ETH_MAC
	IrqEthMac lx.Interrupt = 38

	// IrqPwm0 PWM0
	IrqPwm0 lx.Interrupt = 39

	// IrqPwm1 PWM1
	IrqPwm1 lx.Interrupt = 40

	// IrqLedc LEDC
	IrqLedc lx.Interrupt = 43

	// IrqEfuse EFUSE
	IrqEfuse lx.Interrupt = 44

	// IrqTwai TWAI
	IrqTwai lx.Interrupt = 45

	// IrqRtcCore RTC_CORE
	IrqRtcCore lx.Interrupt = 46

	// IrqRmt RMT
	IrqRmt lx.Interrupt = 47

	// IrqPcnt PCNT
	IrqPcnt lx.Interrupt = 48

	// IrqI2cExt0 I2C_EXT0
	IrqI2cExt0 lx.Interrupt = 49

	// IrqI2cExt1 I2C_EXT1
	IrqI2cExt1 lx.Interrupt = 50

	// IrqRsa RSA
	IrqRsa lx.Interrupt = 51

	// IrqSpi1Dma SPI1_DMA
	IrqSpi1Dma lx.Interrupt = 52

	// IrqSpi2Dma SPI2_DMA
	IrqSpi2Dma lx.Interrupt = 53

	// IrqSpi3Dma SPI3_DMA
	IrqSpi3Dma lx.Interrupt = 54

	// IrqWdt WDT
	IrqWdt lx.Interrupt = 55

	// IrqTimer1 TIMER1
	IrqTimer1 lx.Interrupt = 56

	// IrqTimer2 TIMER2
	IrqTimer2 lx.Interrupt = 57

	// IrqTg0T0Edge TG0_T0_EDGE
	IrqTg0T0Edge lx.Interrupt = 58

	// IrqTg0T1Edge TG0_T1_EDGE
	IrqTg0T1Edge lx.Interrupt = 59

	// IrqTg0WdtEdge TG0_WDT_EDGE
	IrqTg0WdtEdge lx.Interrupt = 60

	// IrqTg0LactEdge TG0_LACT_EDGE
	IrqTg0LactEdge lx.Interrupt = 61

	// IrqTg1T0Edge TG1_T0_EDGE
	IrqTg1T0Edge lx.Interrupt = 62

	// IrqTg1T1Edge TG1_T1_EDGE
	IrqTg1T1Edge lx.Interrupt = 63

	// IrqTg1WdtEdge TG1_WDT_EDGE
	IrqTg1WdtEdge lx.Interrupt = 64

	// IrqTg1LactEdge TG1_LACT_EDGE
	IrqTg1LactEdge lx.Interrupt = 65

	// IrqMmuIa MMU_IA
	IrqMmuIa lx.Interrupt = 66

	// IrqMpuIa MPU_IA
	IrqMpuIa lx.Interrupt = 67

	// IrqCacheIa CACHE_IA
	IrqCacheIa lx.Interrupt = 68
)
