//go:build xtensa && esp32s3 && esp32s3

package esp32s3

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

	// IrqI2cMaster I2C_MASTER
	IrqI2cMaster lx.Interrupt = 11

	// IrqSlc0 SLC0
	IrqSlc0 lx.Interrupt = 12

	// IrqSlc1 SLC1
	IrqSlc1 lx.Interrupt = 13

	// IrqUhci0 UHCI0
	IrqUhci0 lx.Interrupt = 14

	// IrqUhci1 UHCI1
	IrqUhci1 lx.Interrupt = 15

	// IrqGpio GPIO
	IrqGpio lx.Interrupt = 16

	// IrqGpioNmi GPIO_NMI
	IrqGpioNmi lx.Interrupt = 17

	// IrqGpioApp GPIO_APP
	IrqGpioApp lx.Interrupt = 18

	// IrqGpioAppNmi GPIO_APP_NMI
	IrqGpioAppNmi lx.Interrupt = 19

	// IrqSpi1 SPI1
	IrqSpi1 lx.Interrupt = 20

	// IrqSpi2 SPI2
	IrqSpi2 lx.Interrupt = 21

	// IrqSpi3 SPI3
	IrqSpi3 lx.Interrupt = 22

	// IrqSpi4 SPI4
	IrqSpi4 lx.Interrupt = 23

	// IrqLcdCam LCD_CAM
	IrqLcdCam lx.Interrupt = 24

	// IrqI2s0 I2S0
	IrqI2s0 lx.Interrupt = 25

	// IrqI2s1 I2S1
	IrqI2s1 lx.Interrupt = 26

	// IrqUart0 UART0
	IrqUart0 lx.Interrupt = 27

	// IrqUart1 UART1
	IrqUart1 lx.Interrupt = 28

	// IrqUart2 UART2
	IrqUart2 lx.Interrupt = 29

	// IrqSdioHost SDIO_HOST
	IrqSdioHost lx.Interrupt = 30

	// IrqMcpwm0 MCPWM0
	IrqMcpwm0 lx.Interrupt = 31

	// IrqMcpwm1 MCPWM1
	IrqMcpwm1 lx.Interrupt = 32

	// IrqPwm2 PWM2
	IrqPwm2 lx.Interrupt = 33

	// IrqPwm3 PWM3
	IrqPwm3 lx.Interrupt = 34

	// IrqLedc LEDC
	IrqLedc lx.Interrupt = 35

	// IrqEfuse EFUSE
	IrqEfuse lx.Interrupt = 36

	// IrqTwai0 TWAI0
	IrqTwai0 lx.Interrupt = 37

	// IrqUsb USB
	IrqUsb lx.Interrupt = 38

	// IrqRtcCore RTC_CORE
	IrqRtcCore lx.Interrupt = 39

	// IrqRmt RMT
	IrqRmt lx.Interrupt = 40

	// IrqPcnt PCNT
	IrqPcnt lx.Interrupt = 41

	// IrqI2cExt0 I2C_EXT0
	IrqI2cExt0 lx.Interrupt = 42

	// IrqI2cExt1 I2C_EXT1
	IrqI2cExt1 lx.Interrupt = 43

	// IrqSpi2Dma SPI2_DMA
	IrqSpi2Dma lx.Interrupt = 44

	// IrqSpi3Dma SPI3_DMA
	IrqSpi3Dma lx.Interrupt = 45

	// IrqSpi4Dma SPI4_DMA
	IrqSpi4Dma lx.Interrupt = 46

	// IrqWdt WDT
	IrqWdt lx.Interrupt = 47

	// IrqTimer1 TIMER1
	IrqTimer1 lx.Interrupt = 48

	// IrqTimer2 TIMER2
	IrqTimer2 lx.Interrupt = 49

	// IrqTg0T0Level TG0_T0_LEVEL
	IrqTg0T0Level lx.Interrupt = 50

	// IrqTg0T1Level TG0_T1_LEVEL
	IrqTg0T1Level lx.Interrupt = 51

	// IrqTg0WdtLevel TG0_WDT_LEVEL
	IrqTg0WdtLevel lx.Interrupt = 52

	// IrqTg1T0Level TG1_T0_LEVEL
	IrqTg1T0Level lx.Interrupt = 53

	// IrqTg1T1Level TG1_T1_LEVEL
	IrqTg1T1Level lx.Interrupt = 54

	// IrqTg1WdtLevel TG1_WDT_LEVEL
	IrqTg1WdtLevel lx.Interrupt = 55

	// IrqCacheIa CACHE_IA
	IrqCacheIa lx.Interrupt = 56

	// IrqSystimerTarget0 SYSTIMER_TARGET0
	IrqSystimerTarget0 lx.Interrupt = 57

	// IrqSystimerTarget1 SYSTIMER_TARGET1
	IrqSystimerTarget1 lx.Interrupt = 58

	// IrqSystimerTarget2 SYSTIMER_TARGET2
	IrqSystimerTarget2 lx.Interrupt = 59

	// IrqSpiMemRejectCache SPI_MEM_REJECT_CACHE
	IrqSpiMemRejectCache lx.Interrupt = 60

	// IrqDcachePreload0 DCACHE_PRELOAD0
	IrqDcachePreload0 lx.Interrupt = 61

	// IrqIcachePreload0 ICACHE_PRELOAD0
	IrqIcachePreload0 lx.Interrupt = 62

	// IrqDcacheSync0 DCACHE_SYNC0
	IrqDcacheSync0 lx.Interrupt = 63

	// IrqIcacheSync0 ICACHE_SYNC0
	IrqIcacheSync0 lx.Interrupt = 64

	// IrqApbAdc APB_ADC
	IrqApbAdc lx.Interrupt = 65

	// IrqDmaInCh0 DMA_IN_CH0
	IrqDmaInCh0 lx.Interrupt = 66

	// IrqDmaInCh1 DMA_IN_CH1
	IrqDmaInCh1 lx.Interrupt = 67

	// IrqDmaInCh2 DMA_IN_CH2
	IrqDmaInCh2 lx.Interrupt = 68

	// IrqDmaInCh3 DMA_IN_CH3
	IrqDmaInCh3 lx.Interrupt = 69

	// IrqDmaInCh4 DMA_IN_CH4
	IrqDmaInCh4 lx.Interrupt = 70

	// IrqDmaOutCh0 DMA_OUT_CH0
	IrqDmaOutCh0 lx.Interrupt = 71

	// IrqDmaOutCh1 DMA_OUT_CH1
	IrqDmaOutCh1 lx.Interrupt = 72

	// IrqDmaOutCh2 DMA_OUT_CH2
	IrqDmaOutCh2 lx.Interrupt = 73

	// IrqDmaOutCh3 DMA_OUT_CH3
	IrqDmaOutCh3 lx.Interrupt = 74

	// IrqDmaOutCh4 DMA_OUT_CH4
	IrqDmaOutCh4 lx.Interrupt = 75

	// IrqRsa RSA
	IrqRsa lx.Interrupt = 76

	// IrqAes AES
	IrqAes lx.Interrupt = 77

	// IrqSha SHA
	IrqSha lx.Interrupt = 78

	// IrqFromCpuIntr0 FROM_CPU_INTR0
	IrqFromCpuIntr0 lx.Interrupt = 79

	// IrqFromCpuIntr1 FROM_CPU_INTR1
	IrqFromCpuIntr1 lx.Interrupt = 80

	// IrqFromCpuIntr2 FROM_CPU_INTR2
	IrqFromCpuIntr2 lx.Interrupt = 81

	// IrqFromCpuIntr3 FROM_CPU_INTR3
	IrqFromCpuIntr3 lx.Interrupt = 82

	// IrqAssistDebug ASSIST_DEBUG
	IrqAssistDebug lx.Interrupt = 83

	// IrqDmaApbperiPms DMA_APBPERI_PMS
	IrqDmaApbperiPms lx.Interrupt = 84

	// IrqCore0Iram0Pms CORE0_IRAM0_PMS
	IrqCore0Iram0Pms lx.Interrupt = 85

	// IrqCore0Dram0Pms CORE0_DRAM0_PMS
	IrqCore0Dram0Pms lx.Interrupt = 86

	// IrqCore0PifPms CORE0_PIF_PMS
	IrqCore0PifPms lx.Interrupt = 87

	// IrqCore0PifPmsSize CORE0_PIF_PMS_SIZE
	IrqCore0PifPmsSize lx.Interrupt = 88

	// IrqCore1Iram0Pms CORE1_IRAM0_PMS
	IrqCore1Iram0Pms lx.Interrupt = 89

	// IrqCore1Dram0Pms CORE1_DRAM0_PMS
	IrqCore1Dram0Pms lx.Interrupt = 90

	// IrqCore1PifPms CORE1_PIF_PMS
	IrqCore1PifPms lx.Interrupt = 91

	// IrqCore1PifPmsSize CORE1_PIF_PMS_SIZE
	IrqCore1PifPmsSize lx.Interrupt = 92

	// IrqBackupPmsViolate BACKUP_PMS_VIOLATE
	IrqBackupPmsViolate lx.Interrupt = 93

	// IrqCacheCore0Acs CACHE_CORE0_ACS
	IrqCacheCore0Acs lx.Interrupt = 94

	// IrqCacheCore1Acs CACHE_CORE1_ACS
	IrqCacheCore1Acs lx.Interrupt = 95

	// IrqUsbDevice USB_DEVICE
	IrqUsbDevice lx.Interrupt = 96

	// IrqPeriBackup PERI_BACKUP
	IrqPeriBackup lx.Interrupt = 97

	// IrqDmaExtmemReject DMA_EXTMEM_REJECT
	IrqDmaExtmemReject lx.Interrupt = 98
)
