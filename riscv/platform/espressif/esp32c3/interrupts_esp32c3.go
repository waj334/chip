//go:build riscv && esp32c3 && esp32c3

package esp32c3

import "pkg.si-go.dev/chip/riscv/rv32"

const (
	// IrqWifiMac WIFI_MAC
	IrqWifiMac rv32.Interrupt = 0

	// IrqWifiMacNmi WIFI_MAC_NMI
	IrqWifiMacNmi rv32.Interrupt = 1

	// IrqWifiPwr WIFI_PWR
	IrqWifiPwr rv32.Interrupt = 2

	// IrqWifiBb WIFI_BB
	IrqWifiBb rv32.Interrupt = 3

	// IrqBtMac BT_MAC
	IrqBtMac rv32.Interrupt = 4

	// IrqBtBb BT_BB
	IrqBtBb rv32.Interrupt = 5

	// IrqBtBbNmi BT_BB_NMI
	IrqBtBbNmi rv32.Interrupt = 6

	// IrqRwbt RWBT
	IrqRwbt rv32.Interrupt = 7

	// IrqRwble RWBLE
	IrqRwble rv32.Interrupt = 8

	// IrqRwbtNmi RWBT_NMI
	IrqRwbtNmi rv32.Interrupt = 9

	// IrqRwbleNmi RWBLE_NMI
	IrqRwbleNmi rv32.Interrupt = 10

	// IrqI2cMaster I2C_MASTER
	IrqI2cMaster rv32.Interrupt = 11

	// IrqSlc0 SLC0
	IrqSlc0 rv32.Interrupt = 12

	// IrqSlc1 SLC1
	IrqSlc1 rv32.Interrupt = 13

	// IrqApbCtrl APB_CTRL
	IrqApbCtrl rv32.Interrupt = 14

	// IrqUhci0 UHCI0
	IrqUhci0 rv32.Interrupt = 15

	// IrqGpio GPIO
	IrqGpio rv32.Interrupt = 16

	// IrqGpioNmi GPIO_NMI
	IrqGpioNmi rv32.Interrupt = 17

	// IrqSpi1 SPI1
	IrqSpi1 rv32.Interrupt = 18

	// IrqSpi2 SPI2
	IrqSpi2 rv32.Interrupt = 19

	// IrqI2s0 I2S0
	IrqI2s0 rv32.Interrupt = 20

	// IrqUart0 UART0
	IrqUart0 rv32.Interrupt = 21

	// IrqUart1 UART1
	IrqUart1 rv32.Interrupt = 22

	// IrqLedc LEDC
	IrqLedc rv32.Interrupt = 23

	// IrqEfuse EFUSE
	IrqEfuse rv32.Interrupt = 24

	// IrqTwai0 TWAI0
	IrqTwai0 rv32.Interrupt = 25

	// IrqUsbDevice USB_DEVICE
	IrqUsbDevice rv32.Interrupt = 26

	// IrqRtcCore RTC_CORE
	IrqRtcCore rv32.Interrupt = 27

	// IrqRmt RMT
	IrqRmt rv32.Interrupt = 28

	// IrqI2cExt0 I2C_EXT0
	IrqI2cExt0 rv32.Interrupt = 29

	// IrqTimer1 TIMER1
	IrqTimer1 rv32.Interrupt = 30

	// IrqTimer2 TIMER2
	IrqTimer2 rv32.Interrupt = 31

	// IrqTg0T0Level TG0_T0_LEVEL
	IrqTg0T0Level rv32.Interrupt = 32

	// IrqTg0WdtLevel TG0_WDT_LEVEL
	IrqTg0WdtLevel rv32.Interrupt = 33

	// IrqTg1T0Level TG1_T0_LEVEL
	IrqTg1T0Level rv32.Interrupt = 34

	// IrqTg1WdtLevel TG1_WDT_LEVEL
	IrqTg1WdtLevel rv32.Interrupt = 35

	// IrqCacheIa CACHE_IA
	IrqCacheIa rv32.Interrupt = 36

	// IrqSystimerTarget0 SYSTIMER_TARGET0
	IrqSystimerTarget0 rv32.Interrupt = 37

	// IrqSystimerTarget1 SYSTIMER_TARGET1
	IrqSystimerTarget1 rv32.Interrupt = 38

	// IrqSystimerTarget2 SYSTIMER_TARGET2
	IrqSystimerTarget2 rv32.Interrupt = 39

	// IrqSpiMemRejectCache SPI_MEM_REJECT_CACHE
	IrqSpiMemRejectCache rv32.Interrupt = 40

	// IrqIcachePreload0 ICACHE_PRELOAD0
	IrqIcachePreload0 rv32.Interrupt = 41

	// IrqIcacheSync0 ICACHE_SYNC0
	IrqIcacheSync0 rv32.Interrupt = 42

	// IrqApbAdc APB_ADC
	IrqApbAdc rv32.Interrupt = 43

	// IrqDmaCh0 DMA_CH0
	IrqDmaCh0 rv32.Interrupt = 44

	// IrqDmaCh1 DMA_CH1
	IrqDmaCh1 rv32.Interrupt = 45

	// IrqDmaCh2 DMA_CH2
	IrqDmaCh2 rv32.Interrupt = 46

	// IrqRsa RSA
	IrqRsa rv32.Interrupt = 47

	// IrqAes AES
	IrqAes rv32.Interrupt = 48

	// IrqSha SHA
	IrqSha rv32.Interrupt = 49

	// IrqFromCpuIntr0 FROM_CPU_INTR0
	IrqFromCpuIntr0 rv32.Interrupt = 50

	// IrqFromCpuIntr1 FROM_CPU_INTR1
	IrqFromCpuIntr1 rv32.Interrupt = 51

	// IrqFromCpuIntr2 FROM_CPU_INTR2
	IrqFromCpuIntr2 rv32.Interrupt = 52

	// IrqFromCpuIntr3 FROM_CPU_INTR3
	IrqFromCpuIntr3 rv32.Interrupt = 53

	// IrqAssistDebug ASSIST_DEBUG
	IrqAssistDebug rv32.Interrupt = 54

	// IrqDmaApbperiPms DMA_APBPERI_PMS
	IrqDmaApbperiPms rv32.Interrupt = 55

	// IrqCore0Iram0Pms CORE0_IRAM0_PMS
	IrqCore0Iram0Pms rv32.Interrupt = 56

	// IrqCore0Dram0Pms CORE0_DRAM0_PMS
	IrqCore0Dram0Pms rv32.Interrupt = 57

	// IrqCore0PifPms CORE0_PIF_PMS
	IrqCore0PifPms rv32.Interrupt = 58

	// IrqCore0PifPmsSize CORE0_PIF_PMS_SIZE
	IrqCore0PifPmsSize rv32.Interrupt = 59

	// IrqBakPmsViolate BAK_PMS_VIOLATE
	IrqBakPmsViolate rv32.Interrupt = 60

	// IrqCacheCore0Acs CACHE_CORE0_ACS
	IrqCacheCore0Acs rv32.Interrupt = 61
)
