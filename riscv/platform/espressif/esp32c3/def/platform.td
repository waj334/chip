#ifndef _ESPRESSIF_ESP32C3_TD
#define _ESPRESSIF_ESP32C3_TD

// Espressif ESP32-C3: single RV32IMC core at up to 160 MHz, 400 KB SRAM
// (16 KB of it the flash cache), 384 KB ROM, external flash reached through
// the cache on the instruction (0x4200_0000) and data (0x3C00_0000) buses,
// 2.4 GHz Wi-Fi and Bluetooth LE.
//
// SiGo images boot from Espressif's second-stage bootloader, which loads
// the RAM segments and maps the flash segments before jumping to _start.

include "base.td"
include "riscv/family.td"

// Peripheral definitions under peripherals/ are generated from Espressif's
// esp32c3.svd (github.com/espressif/svd, Apache-2.0) by tbdef-gen.
include "peripherals/aes.td"
include "peripherals/apb_ctrl.td"
include "peripherals/apb_saradc.td"
include "peripherals/assist_debug.td"
include "peripherals/bb.td"
include "peripherals/dma.td"
include "peripherals/ds.td"
include "peripherals/efuse.td"
include "peripherals/extmem.td"
include "peripherals/gpio.td"
include "peripherals/gpio_sd.td"
include "peripherals/hmac.td"
include "peripherals/i2c0.td"
include "peripherals/i2s0.td"
include "peripherals/interrupt_core0.td"
include "peripherals/io_mux.td"
include "peripherals/ledc.td"
include "peripherals/rmt.td"
include "peripherals/rng.td"
include "peripherals/rsa.td"
include "peripherals/rtc_cntl.td"
include "peripherals/sensitive.td"
include "peripherals/sha.td"
include "peripherals/spi0.td"
include "peripherals/spi1.td"
include "peripherals/spi2.td"
include "peripherals/system.td"
include "peripherals/systimer.td"
include "peripherals/timg0.td"
include "peripherals/twai0.td"
include "peripherals/uart0.td"
include "peripherals/uhci0.td"
include "peripherals/usb_device.td"
include "peripherals/xts_aes.td"

defvar peripherals = [
  AESPeripheral,
  APB_CTRLPeripheral,
  APB_SARADCPeripheral,
  ASSIST_DEBUGPeripheral,
  BBPeripheral,
  DMAPeripheral,
  DSPeripheral,
  EFUSEPeripheral,
  EXTMEMPeripheral,
  GPIOPeripheral,
  GPIO_SDPeripheral,
  HMACPeripheral,
  I2C0Peripheral,
  I2S0Peripheral,
  INTERRUPT_CORE0Peripheral,
  IO_MUXPeripheral,
  LEDCPeripheral,
  RMTPeripheral,
  RNGPeripheral,
  RSAPeripheral,
  RTC_CNTLPeripheral,
  SENSITIVEPeripheral,
  SHAPeripheral,
  SPI0Peripheral,
  SPI1Peripheral,
  SPI2Peripheral,
  SYSTEMPeripheral,
  SYSTIMERPeripheral,
  TIMG0Peripheral,
  TWAI0Peripheral,
  UART0Peripheral,
  UHCI0Peripheral,
  USB_DEVICEPeripheral,
  XTS_AESPeripheral,
];

defvar tags = [ "espressif", "esp32", "esp32c3" ];

def UARTInstances : PeripheralGroup<[ UART0, UART1 ]>;
def TIMGInstances : PeripheralGroup<[ TIMG0, TIMG1 ]>;

// Flash windows. The bootloader maps the image's rodata segment at DROM and
// its code segment at IROM; both buses share one MMU table, so esp32c3.ld
// keeps their 64 KB pages apart.
def IROM : FlashMemoryRange<"IROM", 0x42000000, MB<4>, true, ReadOnly, "Flash, instruction bus">;
def DROM : FlashMemoryRange<"DROM", 0x3C000000, MB<4>, true, ReadOnly, "Flash, data bus">;

// SRAM1 seen from the instruction and the data bus: the same 384 KB at
// different addresses (IRAM = DRAM + 0x70_0000). esp32c3.ld places IRAM code
// first and starts DRAM data after it. The top of SRAM holds the
// bootloader while it runs (0x3FCD_6000-0x3FCD_A000 as DRAM) and ROM data
// (from 0x3FCD_E710): loaded segments stay below 0x3FCC_E000, and only the
// heap and stacks reach further.
def IRAM : MemoryRange<"IRAM", 0x40380000, KB<312>, true, ReadWrite, "SRAM1, instruction bus">;
def DRAM : MemoryRange<"DRAM", 0x3FC80000, KB<376>, true, ReadWrite, "SRAM1, data bus">;

defvar memories = [ IROM, DROM, IRAM, DRAM ];

// Interrupt-matrix sources. The platform routes enabled sources to a CPU
// interrupt line; these numbers index __irq_table.
defvar interrupts = [
  Interrupt<"WIFI_MAC", 0, "WIFI_MAC">,
  Interrupt<"WIFI_MAC_NMI", 1, "WIFI_MAC_NMI">,
  Interrupt<"WIFI_PWR", 2, "WIFI_PWR">,
  Interrupt<"WIFI_BB", 3, "WIFI_BB">,
  Interrupt<"BT_MAC", 4, "BT_MAC">,
  Interrupt<"BT_BB", 5, "BT_BB">,
  Interrupt<"BT_BB_NMI", 6, "BT_BB_NMI">,
  Interrupt<"RWBT", 7, "RWBT">,
  Interrupt<"RWBLE", 8, "RWBLE">,
  Interrupt<"RWBT_NMI", 9, "RWBT_NMI">,
  Interrupt<"RWBLE_NMI", 10, "RWBLE_NMI">,
  Interrupt<"I2C_MASTER", 11, "I2C_MASTER">,
  Interrupt<"SLC0", 12, "SLC0">,
  Interrupt<"SLC1", 13, "SLC1">,
  Interrupt<"APB_CTRL", 14, "APB_CTRL">,
  Interrupt<"UHCI0", 15, "UHCI0">,
  Interrupt<"GPIO", 16, "GPIO">,
  Interrupt<"GPIO_NMI", 17, "GPIO_NMI">,
  Interrupt<"SPI1", 18, "SPI1">,
  Interrupt<"SPI2", 19, "SPI2">,
  Interrupt<"I2S0", 20, "I2S0">,
  Interrupt<"UART0", 21, "UART0">,
  Interrupt<"UART1", 22, "UART1">,
  Interrupt<"LEDC", 23, "LEDC">,
  Interrupt<"EFUSE", 24, "EFUSE">,
  Interrupt<"TWAI0", 25, "TWAI0">,
  Interrupt<"USB_DEVICE", 26, "USB_DEVICE">,
  Interrupt<"RTC_CORE", 27, "RTC_CORE">,
  Interrupt<"RMT", 28, "RMT">,
  Interrupt<"I2C_EXT0", 29, "I2C_EXT0">,
  Interrupt<"TIMER1", 30, "TIMER1">,
  Interrupt<"TIMER2", 31, "TIMER2">,
  Interrupt<"TG0_T0_LEVEL", 32, "TG0_T0_LEVEL">,
  Interrupt<"TG0_WDT_LEVEL", 33, "TG0_WDT_LEVEL">,
  Interrupt<"TG1_T0_LEVEL", 34, "TG1_T0_LEVEL">,
  Interrupt<"TG1_WDT_LEVEL", 35, "TG1_WDT_LEVEL">,
  Interrupt<"CACHE_IA", 36, "CACHE_IA">,
  Interrupt<"SYSTIMER_TARGET0", 37, "SYSTIMER_TARGET0">,
  Interrupt<"SYSTIMER_TARGET1", 38, "SYSTIMER_TARGET1">,
  Interrupt<"SYSTIMER_TARGET2", 39, "SYSTIMER_TARGET2">,
  Interrupt<"SPI_MEM_REJECT_CACHE", 40, "SPI_MEM_REJECT_CACHE">,
  Interrupt<"ICACHE_PRELOAD0", 41, "ICACHE_PRELOAD0">,
  Interrupt<"ICACHE_SYNC0", 42, "ICACHE_SYNC0">,
  Interrupt<"APB_ADC", 43, "APB_ADC">,
  Interrupt<"DMA_CH0", 44, "DMA_CH0">,
  Interrupt<"DMA_CH1", 45, "DMA_CH1">,
  Interrupt<"DMA_CH2", 46, "DMA_CH2">,
  Interrupt<"RSA", 47, "RSA">,
  Interrupt<"AES", 48, "AES">,
  Interrupt<"SHA", 49, "SHA">,
  Interrupt<"FROM_CPU_INTR0", 50, "FROM_CPU_INTR0">,
  Interrupt<"FROM_CPU_INTR1", 51, "FROM_CPU_INTR1">,
  Interrupt<"FROM_CPU_INTR2", 52, "FROM_CPU_INTR2">,
  Interrupt<"FROM_CPU_INTR3", 53, "FROM_CPU_INTR3">,
  Interrupt<"ASSIST_DEBUG", 54, "ASSIST_DEBUG">,
  Interrupt<"DMA_APBPERI_PMS", 55, "DMA_APBPERI_PMS">,
  Interrupt<"CORE0_IRAM0_PMS", 56, "CORE0_IRAM0_PMS">,
  Interrupt<"CORE0_DRAM0_PMS", 57, "CORE0_DRAM0_PMS">,
  Interrupt<"CORE0_PIF_PMS", 58, "CORE0_PIF_PMS">,
  Interrupt<"CORE0_PIF_PMS_SIZE", 59, "CORE0_PIF_PMS_SIZE">,
  Interrupt<"BAK_PMS_VIOLATE", 60, "BAK_PMS_VIOLATE">,
  Interrupt<"CACHE_CORE0_ACS", 61, "CACHE_CORE0_ACS">,
];

def ESP32C3Flash : FlashConfig {
  let defaultProgrammer = "espserial";
  let debugInterface = "jtag";
  let openocdTarget = "esp32c3";
  let probeRsChip = "esp32c3";
  let jlinkDevice = "ESP32-C3";
  let espChip = "esp32c3";
}

def ESP32C3Variant : Variant<"ESP32C3", memories, interrupts, KB<8>, tags,
    "Espressif ESP32-C3 (RV32IMC)", IROM, DRAM, DRAM, DRAM, ESP32C3Flash> {
  let programLayout = "esp32c3.ld";
}

defvar allVariants = [ ESP32C3Variant ];

def ESP32C3 : Series<"ESP32C3", RV32IMC> {
  let variants = allVariants;
  let peripheralTypes = peripherals;
  let runtimePackages = [
      "pkg.si-go.dev/chip/riscv/platform/espressif/esp32c3/def"
  ];
}

#endif // _ESPRESSIF_ESP32C3_TD
