#ifndef _ESPRESSIF_ESP32S2_TD
#define _ESPRESSIF_ESP32S2_TD

// Espressif ESP32-S2: one Xtensa LX7 core at up to 240 MHz without an FPU,
// 320 KB SRAM, 128 KB ROM, external flash (and in-package or external PSRAM)
// reached through the cache, 2.4 GHz Wi-Fi and a USB 1.1 OTG controller.
//
// SiGo images boot from Espressif's second-stage bootloader, which loads
// the RAM segments and maps the flash segments before jumping to
// _esp32s2_start (boot.S).

include "base.td"
include "xtensa/family.td"

// Peripheral definitions under peripherals/ are generated from Espressif's
// esp32s2.svd (github.com/espressif/svd, Apache-2.0) by tbdef-gen. The SVD
// addresses peripherals on the data bus (0x3F40_0000 up).

include "peripherals/aes.td"
include "peripherals/apb_saradc.td"
include "peripherals/bb.td"
include "peripherals/dedicated_gpio.td"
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
include "peripherals/pcnt.td"
include "peripherals/pms.td"
include "peripherals/rmt.td"
include "peripherals/rng.td"
include "peripherals/rsa.td"
include "peripherals/rtc_cntl.td"
include "peripherals/rtc_i2c.td"
include "peripherals/rtc_io.td"
include "peripherals/sens.td"
include "peripherals/sha.td"
include "peripherals/spi0.td"
include "peripherals/syscon.td"
include "peripherals/system.td"
include "peripherals/systimer.td"
include "peripherals/timg0.td"
include "peripherals/twai0.td"
include "peripherals/uart0.td"
include "peripherals/uhci0.td"
include "peripherals/usb0.td"
include "peripherals/usb_wrap.td"
include "peripherals/xts_aes.td"

defvar peripherals = [
  AESPeripheral,
  APB_SARADCPeripheral,
  BBPeripheral,
  DEDICATED_GPIOPeripheral,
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
  PCNTPeripheral,
  PMSPeripheral,
  RMTPeripheral,
  RNGPeripheral,
  RSAPeripheral,
  RTC_CNTLPeripheral,
  RTC_I2CPeripheral,
  RTC_IOPeripheral,
  SENSPeripheral,
  SHAPeripheral,
  SPI0Peripheral,
  SYSCONPeripheral,
  SYSTEMPeripheral,
  SYSTIMERPeripheral,
  TIMG0Peripheral,
  TWAI0Peripheral,
  UART0Peripheral,
  UHCI0Peripheral,
  USB0Peripheral,
  USB_WRAPPeripheral,
  XTS_AESPeripheral,
];

defvar tags = [ "espressif", "esp32s2" ];

def UARTInstances : PeripheralGroup<[ UART0, UART1 ]>;
def TIMGInstances : PeripheralGroup<[ TIMG0, TIMG1 ]>;

// Flash windows. The bootloader maps the image's code segment at IROM
// (IRAM0's cache range) and its rodata segment at DROM (DROM0). Both are
// served by the instruction cache, through separate parts of its MMU
// table, so unlike the ESP32-S3 their 64 KB pages need not be kept apart.
def IROM : FlashMemoryRange<"IROM", 0x40080000, KB<7680>, true, ReadOnly, "Flash, instruction bus">;
def DROM : FlashMemoryRange<"DROM", 0x3F000000, KB<4032>, true, ReadOnly, "Flash, data bus">;

// Internal SRAM seen from the instruction and the data bus: the same
// memory at different addresses (IRAM = DRAM + 0x7_0000). The first 16 KB
// are the 8 KB instruction and 8 KB data caches (boot.S), as in ESP-IDF's
// default configuration. esp32s2.ld places IRAM code first and starts DRAM
// data after it. The second-stage bootloader runs from 0x3FFD_E000 up while
// it loads the app, and the ROM's start-up stack and data take 0x3FFF_C000
// up: loaded segments stay below the first, the heap and stacks below the
// second.
def IRAM : MemoryRange<"IRAM", 0x40024000, KB<288>, true, ReadWrite, "SRAM, instruction bus">;
def DRAM : MemoryRange<"DRAM", 0x3FFB4000, KB<288>, true, ReadWrite, "SRAM, data bus">;

// External (or in-package on ESP32-S2FN4R2) Quad SPI PSRAM mapped through
// the 8 KB data cache's DRAM0 window (psram.go).
def PSRAM : MemoryRange<"PSRAM", 0x3F500000, MB<2>, true, ReadWrite, "PSRAM, data bus">;

defvar memories = [ IROM, DROM, IRAM, DRAM, PSRAM ];

// Interrupt-matrix sources (ESP32-S2 TRM, "Interrupt Matrix"), numbered as
// the matrix's map registers. The platform routes every enabled source to
// one CPU line (interrupts.go); these numbers index __irq_table. Sources
// 36 and 41-44 are reserved.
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
  Interrupt<"SLC0", 11, "SLC0">,
  Interrupt<"SLC1", 12, "SLC1">,
  Interrupt<"UHCI0", 13, "UHCI0">,
  Interrupt<"UHCI1", 14, "UHCI1">,
  Interrupt<"TG0_T0_LEVEL", 15, "TG0_T0_LEVEL">,
  Interrupt<"TG0_T1_LEVEL", 16, "TG0_T1_LEVEL">,
  Interrupt<"TG0_WDT_LEVEL", 17, "TG0_WDT_LEVEL">,
  Interrupt<"TG0_LACT_LEVEL", 18, "TG0_LACT_LEVEL">,
  Interrupt<"TG1_T0_LEVEL", 19, "TG1_T0_LEVEL">,
  Interrupt<"TG1_T1_LEVEL", 20, "TG1_T1_LEVEL">,
  Interrupt<"TG1_WDT_LEVEL", 21, "TG1_WDT_LEVEL">,
  Interrupt<"TG1_LACT_LEVEL", 22, "TG1_LACT_LEVEL">,
  Interrupt<"GPIO", 23, "GPIO">,
  Interrupt<"GPIO_NMI", 24, "GPIO_NMI">,
  Interrupt<"GPIO2", 25, "GPIO2">,
  Interrupt<"GPIO_NMI2", 26, "GPIO_NMI2">,
  Interrupt<"DEDICATED_GPIO", 27, "DEDICATED_GPIO">,
  Interrupt<"FROM_CPU_INTR0", 28, "FROM_CPU_INTR0">,
  Interrupt<"FROM_CPU_INTR1", 29, "FROM_CPU_INTR1">,
  Interrupt<"FROM_CPU_INTR2", 30, "FROM_CPU_INTR2">,
  Interrupt<"FROM_CPU_INTR3", 31, "FROM_CPU_INTR3">,
  Interrupt<"SPI1", 32, "SPI1">,
  Interrupt<"SPI2", 33, "SPI2">,
  Interrupt<"SPI3", 34, "SPI3">,
  Interrupt<"I2S0", 35, "I2S0">,
  Interrupt<"UART0", 37, "UART0">,
  Interrupt<"UART1", 38, "UART1">,
  Interrupt<"UART2", 39, "UART2">,
  Interrupt<"SDIO_HOST", 40, "SDIO_HOST">,
  Interrupt<"LEDC", 45, "LEDC">,
  Interrupt<"EFUSE", 46, "EFUSE">,
  Interrupt<"TWAI", 47, "TWAI">,
  Interrupt<"USB", 48, "USB">,
  Interrupt<"RTC_CORE", 49, "RTC_CORE">,
  Interrupt<"RMT", 50, "RMT">,
  Interrupt<"PCNT", 51, "PCNT">,
  Interrupt<"I2C_EXT0", 52, "I2C_EXT0">,
  Interrupt<"I2C_EXT1", 53, "I2C_EXT1">,
  Interrupt<"RSA", 54, "RSA">,
  Interrupt<"SHA", 55, "SHA">,
  Interrupt<"AES", 56, "AES">,
  Interrupt<"SPI2_DMA", 57, "SPI2_DMA">,
  Interrupt<"SPI3_DMA", 58, "SPI3_DMA">,
  Interrupt<"WDT", 59, "WDT">,
  Interrupt<"TIMER1", 60, "TIMER1">,
  Interrupt<"TIMER2", 61, "TIMER2">,
  Interrupt<"TG0_T0_EDGE", 62, "TG0_T0_EDGE">,
  Interrupt<"TG0_T1_EDGE", 63, "TG0_T1_EDGE">,
  Interrupt<"TG0_WDT_EDGE", 64, "TG0_WDT_EDGE">,
  Interrupt<"TG0_LACT_EDGE", 65, "TG0_LACT_EDGE">,
  Interrupt<"TG1_T0_EDGE", 66, "TG1_T0_EDGE">,
  Interrupt<"TG1_T1_EDGE", 67, "TG1_T1_EDGE">,
  Interrupt<"TG1_WDT_EDGE", 68, "TG1_WDT_EDGE">,
  Interrupt<"TG1_LACT_EDGE", 69, "TG1_LACT_EDGE">,
  Interrupt<"CACHE_IA", 70, "CACHE_IA">,
  Interrupt<"SYSTIMER_TARGET0", 71, "SYSTIMER_TARGET0">,
  Interrupt<"SYSTIMER_TARGET1", 72, "SYSTIMER_TARGET1">,
  Interrupt<"SYSTIMER_TARGET2", 73, "SYSTIMER_TARGET2">,
  Interrupt<"ASSIST_DEBUG", 74, "ASSIST_DEBUG">,
  Interrupt<"PMS_PRO_IRAM0_ILG", 75, "PMS_PRO_IRAM0_ILG">,
  Interrupt<"PMS_PRO_DRAM0_ILG", 76, "PMS_PRO_DRAM0_ILG">,
  Interrupt<"PMS_PRO_DPORT_ILG", 77, "PMS_PRO_DPORT_ILG">,
  Interrupt<"PMS_PRO_AHB_ILG", 78, "PMS_PRO_AHB_ILG">,
  Interrupt<"PMS_PRO_CACHE_ILG", 79, "PMS_PRO_CACHE_ILG">,
  Interrupt<"PMS_DMA_APB_I_ILG", 80, "PMS_DMA_APB_I_ILG">,
  Interrupt<"PMS_DMA_RX_I_ILG", 81, "PMS_DMA_RX_I_ILG">,
  Interrupt<"PMS_DMA_TX_I_ILG", 82, "PMS_DMA_TX_I_ILG">,
  Interrupt<"SPI_MEM_REJECT_CACHE", 83, "SPI_MEM_REJECT_CACHE">,
  Interrupt<"DMA_COPY", 84, "DMA_COPY">,
  Interrupt<"SPI4_DMA", 85, "SPI4_DMA">,
  Interrupt<"SPI4", 86, "SPI4">,
  Interrupt<"ICACHE_PRELOAD", 87, "ICACHE_PRELOAD">,
  Interrupt<"DCACHE_PRELOAD", 88, "DCACHE_PRELOAD">,
  Interrupt<"APB_ADC", 89, "APB_ADC">,
  Interrupt<"CRYPTO_DMA", 90, "CRYPTO_DMA">,
  Interrupt<"CPU_PERI_ERROR", 91, "CPU_PERI_ERROR">,
  Interrupt<"APB_PERI_ERROR", 92, "APB_PERI_ERROR">,
  Interrupt<"DCACHE_SYNC", 93, "DCACHE_SYNC">,
  Interrupt<"ICACHE_SYNC", 94, "ICACHE_SYNC">,
];

def ESP32S2Flash : FlashConfig {
  let defaultProgrammer = "espserial";
  let debugInterface = "jtag";
  let openocdTarget = "esp32s2";
  let probeRsChip = "esp32s2";
  let espChip = "esp32s2";
}

def ESP32S2Variant : Variant<"ESP32S2", memories, interrupts, KB<8>, tags,
    "Espressif ESP32-S2 (Xtensa LX7)", IROM, DRAM, DRAM, DRAM, ESP32S2Flash, 1> {
  let programLayout = "esp32s2.ld";
}

defvar allVariants = [ ESP32S2Variant ];

def ESP32S2 : Series<"ESP32S2", ESP32S2Arch> {
  let variants = allVariants;
  let peripheralTypes = peripherals;
  let runtimePackages = [
      "pkg.si-go.dev/chip/xtensa/platform/espressif/esp32s2/def"
  ];
}

#endif // _ESPRESSIF_ESP32S2_TD
