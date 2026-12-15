//go:build xtensa && esp32s2 && esp32s2

package esp32s2

import "pkg.si-go.dev/chip/xtensa/lx"

const (
	// IrqWifiMac WIFI_MAC
	IrqWifiMac lx.Interrupt = 0

	// IrqWifiMacNmi WIFI_MAC_NMI
	IrqWifiMacNmi lx.Interrupt = 1

	// IrqWifiPwr WIFI_PWR
	IrqWifiPwr lx.Interrupt = 2

	// IrqWifiBb WIFI_BB
	IrqWifiBb lx.Interrupt = 3

	// IrqBtMac BT_MAC
	IrqBtMac lx.Interrupt = 4

	// IrqBtBb BT_BB
	IrqBtBb lx.Interrupt = 5

	// IrqBtBbNmi BT_BB_NMI
	IrqBtBbNmi lx.Interrupt = 6

	// IrqRwbt RWBT
	IrqRwbt lx.Interrupt = 7

	// IrqRwble RWBLE
	IrqRwble lx.Interrupt = 8

	// IrqRwbtNmi RWBT_NMI
	IrqRwbtNmi lx.Interrupt = 9

	// IrqRwbleNmi RWBLE_NMI
	IrqRwbleNmi lx.Interrupt = 10

	// IrqSlc0 SLC0
	IrqSlc0 lx.Interrupt = 11

	// IrqSlc1 SLC1
	IrqSlc1 lx.Interrupt = 12

	// IrqUhci0 UHCI0
	IrqUhci0 lx.Interrupt = 13

	// IrqUhci1 UHCI1
	IrqUhci1 lx.Interrupt = 14

	// IrqTg0T0Level TG0_T0_LEVEL
	IrqTg0T0Level lx.Interrupt = 15

	// IrqTg0T1Level TG0_T1_LEVEL
	IrqTg0T1Level lx.Interrupt = 16

	// IrqTg0WdtLevel TG0_WDT_LEVEL
	IrqTg0WdtLevel lx.Interrupt = 17

	// IrqTg0LactLevel TG0_LACT_LEVEL
	IrqTg0LactLevel lx.Interrupt = 18

	// IrqTg1T0Level TG1_T0_LEVEL
	IrqTg1T0Level lx.Interrupt = 19

	// IrqTg1T1Level TG1_T1_LEVEL
	IrqTg1T1Level lx.Interrupt = 20

	// IrqTg1WdtLevel TG1_WDT_LEVEL
	IrqTg1WdtLevel lx.Interrupt = 21

	// IrqTg1LactLevel TG1_LACT_LEVEL
	IrqTg1LactLevel lx.Interrupt = 22

	// IrqGpio GPIO
	IrqGpio lx.Interrupt = 23

	// IrqGpioNmi GPIO_NMI
	IrqGpioNmi lx.Interrupt = 24

	// IrqGpio2 GPIO2
	IrqGpio2 lx.Interrupt = 25

	// IrqGpioNmi2 GPIO_NMI2
	IrqGpioNmi2 lx.Interrupt = 26

	// IrqDedicatedGpio DEDICATED_GPIO
	IrqDedicatedGpio lx.Interrupt = 27

	// IrqFromCpuIntr0 FROM_CPU_INTR0
	IrqFromCpuIntr0 lx.Interrupt = 28

	// IrqFromCpuIntr1 FROM_CPU_INTR1
	IrqFromCpuIntr1 lx.Interrupt = 29

	// IrqFromCpuIntr2 FROM_CPU_INTR2
	IrqFromCpuIntr2 lx.Interrupt = 30

	// IrqFromCpuIntr3 FROM_CPU_INTR3
	IrqFromCpuIntr3 lx.Interrupt = 31

	// IrqSpi1 SPI1
	IrqSpi1 lx.Interrupt = 32

	// IrqSpi2 SPI2
	IrqSpi2 lx.Interrupt = 33

	// IrqSpi3 SPI3
	IrqSpi3 lx.Interrupt = 34

	// IrqI2s0 I2S0
	IrqI2s0 lx.Interrupt = 35

	// IrqUart0 UART0
	IrqUart0 lx.Interrupt = 37

	// IrqUart1 UART1
	IrqUart1 lx.Interrupt = 38

	// IrqUart2 UART2
	IrqUart2 lx.Interrupt = 39

	// IrqSdioHost SDIO_HOST
	IrqSdioHost lx.Interrupt = 40

	// IrqLedc LEDC
	IrqLedc lx.Interrupt = 45

	// IrqEfuse EFUSE
	IrqEfuse lx.Interrupt = 46

	// IrqTwai TWAI
	IrqTwai lx.Interrupt = 47

	// IrqUsb USB
	IrqUsb lx.Interrupt = 48

	// IrqRtcCore RTC_CORE
	IrqRtcCore lx.Interrupt = 49

	// IrqRmt RMT
	IrqRmt lx.Interrupt = 50

	// IrqPcnt PCNT
	IrqPcnt lx.Interrupt = 51

	// IrqI2cExt0 I2C_EXT0
	IrqI2cExt0 lx.Interrupt = 52

	// IrqI2cExt1 I2C_EXT1
	IrqI2cExt1 lx.Interrupt = 53

	// IrqRsa RSA
	IrqRsa lx.Interrupt = 54

	// IrqSha SHA
	IrqSha lx.Interrupt = 55

	// IrqAes AES
	IrqAes lx.Interrupt = 56

	// IrqSpi2Dma SPI2_DMA
	IrqSpi2Dma lx.Interrupt = 57

	// IrqSpi3Dma SPI3_DMA
	IrqSpi3Dma lx.Interrupt = 58

	// IrqWdt WDT
	IrqWdt lx.Interrupt = 59

	// IrqTimer1 TIMER1
	IrqTimer1 lx.Interrupt = 60

	// IrqTimer2 TIMER2
	IrqTimer2 lx.Interrupt = 61

	// IrqTg0T0Edge TG0_T0_EDGE
	IrqTg0T0Edge lx.Interrupt = 62

	// IrqTg0T1Edge TG0_T1_EDGE
	IrqTg0T1Edge lx.Interrupt = 63

	// IrqTg0WdtEdge TG0_WDT_EDGE
	IrqTg0WdtEdge lx.Interrupt = 64

	// IrqTg0LactEdge TG0_LACT_EDGE
	IrqTg0LactEdge lx.Interrupt = 65

	// IrqTg1T0Edge TG1_T0_EDGE
	IrqTg1T0Edge lx.Interrupt = 66

	// IrqTg1T1Edge TG1_T1_EDGE
	IrqTg1T1Edge lx.Interrupt = 67

	// IrqTg1WdtEdge TG1_WDT_EDGE
	IrqTg1WdtEdge lx.Interrupt = 68

	// IrqTg1LactEdge TG1_LACT_EDGE
	IrqTg1LactEdge lx.Interrupt = 69

	// IrqCacheIa CACHE_IA
	IrqCacheIa lx.Interrupt = 70

	// IrqSystimerTarget0 SYSTIMER_TARGET0
	IrqSystimerTarget0 lx.Interrupt = 71

	// IrqSystimerTarget1 SYSTIMER_TARGET1
	IrqSystimerTarget1 lx.Interrupt = 72

	// IrqSystimerTarget2 SYSTIMER_TARGET2
	IrqSystimerTarget2 lx.Interrupt = 73

	// IrqAssistDebug ASSIST_DEBUG
	IrqAssistDebug lx.Interrupt = 74

	// IrqPmsProIram0Ilg PMS_PRO_IRAM0_ILG
	IrqPmsProIram0Ilg lx.Interrupt = 75

	// IrqPmsProDram0Ilg PMS_PRO_DRAM0_ILG
	IrqPmsProDram0Ilg lx.Interrupt = 76

	// IrqPmsProDportIlg PMS_PRO_DPORT_ILG
	IrqPmsProDportIlg lx.Interrupt = 77

	// IrqPmsProAhbIlg PMS_PRO_AHB_ILG
	IrqPmsProAhbIlg lx.Interrupt = 78

	// IrqPmsProCacheIlg PMS_PRO_CACHE_ILG
	IrqPmsProCacheIlg lx.Interrupt = 79

	// IrqPmsDmaApbIIlg PMS_DMA_APB_I_ILG
	IrqPmsDmaApbIIlg lx.Interrupt = 80

	// IrqPmsDmaRxIIlg PMS_DMA_RX_I_ILG
	IrqPmsDmaRxIIlg lx.Interrupt = 81

	// IrqPmsDmaTxIIlg PMS_DMA_TX_I_ILG
	IrqPmsDmaTxIIlg lx.Interrupt = 82

	// IrqSpiMemRejectCache SPI_MEM_REJECT_CACHE
	IrqSpiMemRejectCache lx.Interrupt = 83

	// IrqDmaCopy DMA_COPY
	IrqDmaCopy lx.Interrupt = 84

	// IrqSpi4Dma SPI4_DMA
	IrqSpi4Dma lx.Interrupt = 85

	// IrqSpi4 SPI4
	IrqSpi4 lx.Interrupt = 86

	// IrqIcachePreload ICACHE_PRELOAD
	IrqIcachePreload lx.Interrupt = 87

	// IrqDcachePreload DCACHE_PRELOAD
	IrqDcachePreload lx.Interrupt = 88

	// IrqApbAdc APB_ADC
	IrqApbAdc lx.Interrupt = 89

	// IrqCryptoDma CRYPTO_DMA
	IrqCryptoDma lx.Interrupt = 90

	// IrqCpuPeriError CPU_PERI_ERROR
	IrqCpuPeriError lx.Interrupt = 91

	// IrqApbPeriError APB_PERI_ERROR
	IrqApbPeriError lx.Interrupt = 92

	// IrqDcacheSync DCACHE_SYNC
	IrqDcacheSync lx.Interrupt = 93

	// IrqIcacheSync ICACHE_SYNC
	IrqIcacheSync lx.Interrupt = 94
)
