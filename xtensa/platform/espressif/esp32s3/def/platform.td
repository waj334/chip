#ifndef _ESPRESSIF_ESP32S3_TD
#define _ESPRESSIF_ESP32S3_TD

// Espressif ESP32-S3: two Xtensa LX7 cores at up to 240 MHz with an FPU,
// 512 KB SRAM, 384 KB ROM, external flash (and optional PSRAM) reached
// through the cache on the instruction (0x4200_0000) and data (0x3C00_0000)
// buses, 2.4 GHz Wi-Fi and Bluetooth LE.
//
// SiGo images boot from Espressif's second-stage bootloader, which loads
// the RAM segments and maps the flash segments before jumping to _start on
// core 0. Core 1 starts when the runtime releases it (smp.go).

include "base.td"
include "xtensa/family.td"

// Peripheral definitions under peripherals/ are generated from Espressif's
// esp32s3.svd (github.com/espressif/svd, Apache-2.0) by tbdef-gen.
include "peripherals/aes.td"
include "peripherals/apb_ctrl.td"
include "peripherals/apb_saradc.td"
include "peripherals/assist_debug.td"
include "peripherals/bb.td"
include "peripherals/dma.td"
include "peripherals/ds.td"
include "peripherals/efuse.td"
include "peripherals/extmem.td"
include "peripherals/gpio_sd.td"
include "peripherals/gpio.td"
include "peripherals/hmac.td"
include "peripherals/i2c0.td"
include "peripherals/i2s0.td"
include "peripherals/i2s1.td"
include "peripherals/interrupt_core0.td"
include "peripherals/interrupt_core1.td"
include "peripherals/io_mux.td"
include "peripherals/lcd_cam.td"
include "peripherals/ledc.td"
include "peripherals/mcpwm0.td"
include "peripherals/pcnt.td"
include "peripherals/peri_backup.td"
include "peripherals/rmt.td"
include "peripherals/rng.td"
include "peripherals/rsa.td"
include "peripherals/rtc_cntl.td"
include "peripherals/rtc_i2c.td"
include "peripherals/rtc_io.td"
include "peripherals/sdhost.td"
include "peripherals/sensitive.td"
include "peripherals/sens.td"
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
include "peripherals/usb0.td"
include "peripherals/usb_device.td"
include "peripherals/usb_wrap.td"
include "peripherals/wcl.td"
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
  I2S1Peripheral,
  INTERRUPT_CORE0Peripheral,
  INTERRUPT_CORE1Peripheral,
  IO_MUXPeripheral,
  LCD_CAMPeripheral,
  LEDCPeripheral,
  MCPWM0Peripheral,
  PCNTPeripheral,
  PERI_BACKUPPeripheral,
  RMTPeripheral,
  RNGPeripheral,
  RSAPeripheral,
  RTC_CNTLPeripheral,
  RTC_I2CPeripheral,
  RTC_IOPeripheral,
  SDHOSTPeripheral,
  SENSITIVEPeripheral,
  SENSPeripheral,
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
  USB0Peripheral,
  USB_DEVICEPeripheral,
  USB_WRAPPeripheral,
  WCLPeripheral,
  XTS_AESPeripheral,
];

defvar tags = [ "espressif", "esp32s3" ];

def UARTInstances : PeripheralGroup<[ UART0, UART1, UART2 ]>;
def TIMGInstances : PeripheralGroup<[ TIMG0, TIMG1 ]>;

// Flash windows. The bootloader maps the image's rodata segment at DROM and
// its code segment at IROM; both buses share one MMU table, so esp32s3.ld
// keeps their 64 KB pages apart.
def IROM : FlashMemoryRange<"IROM", 0x42000000, MB<32>, true, ReadOnly, "Flash, instruction bus">;
def DROM : FlashMemoryRange<"DROM", 0x3C000000, MB<32>, true, ReadOnly, "Flash, data bus">;

// Internal SRAM1 seen from the instruction and the data bus: the same
// memory at different addresses (IRAM = DRAM + 0x6F_0000). esp32s3.ld
// places IRAM code first and starts DRAM data after it. SRAM0 below
// 0x4037_8000 is instruction-only and partly the instruction cache, so it
// stays unused. The second-stage bootloader runs from 0x3FCD_B700 up while
// it loads the app, and the ROM keeps its data and the boot stacks above
// 0x3FCE_9700: loaded segments stay below the first, the heap and stacks
// below the second.
def IRAM : MemoryRange<"IRAM", 0x40378000, KB<389>, true, ReadWrite, "SRAM1, instruction bus">;
def DRAM : MemoryRange<"DRAM", 0x3FC88000, KB<389>, true, ReadWrite, "SRAM1, data bus">;

defvar memories = [ IROM, DROM, IRAM, DRAM ];

// PSRAM as the ESP32S3QEMU variant maps it (psram.go): the top half of the
// data-bus window, which Espressif's QEMU backs with -m 16M.
def PSRAM : MemoryRange<"PSRAM", 0x3D000000, MB<16>, true, ReadWrite, "PSRAM, data bus">;

defvar qemuMemories = [ IROM, DROM, IRAM, DRAM, PSRAM ];

// Interrupt-matrix sources (ESP32-S3 TRM, "Interrupt Matrix"), numbered as
// the matrix's map registers. The platform routes every enabled source to
// one core-0 CPU line (interrupts.go); these numbers index __irq_table. The
// runtime routes FROM_CPU_INTR0/1 itself (smp.go).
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
  Interrupt<"UHCI0", 14, "UHCI0">,
  Interrupt<"UHCI1", 15, "UHCI1">,
  Interrupt<"GPIO", 16, "GPIO">,
  Interrupt<"GPIO_NMI", 17, "GPIO_NMI">,
  Interrupt<"GPIO_APP", 18, "GPIO_APP">,
  Interrupt<"GPIO_APP_NMI", 19, "GPIO_APP_NMI">,
  Interrupt<"SPI1", 20, "SPI1">,
  Interrupt<"SPI2", 21, "SPI2">,
  Interrupt<"SPI3", 22, "SPI3">,
  Interrupt<"SPI4", 23, "SPI4">,
  Interrupt<"LCD_CAM", 24, "LCD_CAM">,
  Interrupt<"I2S0", 25, "I2S0">,
  Interrupt<"I2S1", 26, "I2S1">,
  Interrupt<"UART0", 27, "UART0">,
  Interrupt<"UART1", 28, "UART1">,
  Interrupt<"UART2", 29, "UART2">,
  Interrupt<"SDIO_HOST", 30, "SDIO_HOST">,
  Interrupt<"MCPWM0", 31, "MCPWM0">,
  Interrupt<"MCPWM1", 32, "MCPWM1">,
  Interrupt<"PWM2", 33, "PWM2">,
  Interrupt<"PWM3", 34, "PWM3">,
  Interrupt<"LEDC", 35, "LEDC">,
  Interrupt<"EFUSE", 36, "EFUSE">,
  Interrupt<"TWAI0", 37, "TWAI0">,
  Interrupt<"USB", 38, "USB">,
  Interrupt<"RTC_CORE", 39, "RTC_CORE">,
  Interrupt<"RMT", 40, "RMT">,
  Interrupt<"PCNT", 41, "PCNT">,
  Interrupt<"I2C_EXT0", 42, "I2C_EXT0">,
  Interrupt<"I2C_EXT1", 43, "I2C_EXT1">,
  Interrupt<"SPI2_DMA", 44, "SPI2_DMA">,
  Interrupt<"SPI3_DMA", 45, "SPI3_DMA">,
  Interrupt<"SPI4_DMA", 46, "SPI4_DMA">,
  Interrupt<"WDT", 47, "WDT">,
  Interrupt<"TIMER1", 48, "TIMER1">,
  Interrupt<"TIMER2", 49, "TIMER2">,
  Interrupt<"TG0_T0_LEVEL", 50, "TG0_T0_LEVEL">,
  Interrupt<"TG0_T1_LEVEL", 51, "TG0_T1_LEVEL">,
  Interrupt<"TG0_WDT_LEVEL", 52, "TG0_WDT_LEVEL">,
  Interrupt<"TG1_T0_LEVEL", 53, "TG1_T0_LEVEL">,
  Interrupt<"TG1_T1_LEVEL", 54, "TG1_T1_LEVEL">,
  Interrupt<"TG1_WDT_LEVEL", 55, "TG1_WDT_LEVEL">,
  Interrupt<"CACHE_IA", 56, "CACHE_IA">,
  Interrupt<"SYSTIMER_TARGET0", 57, "SYSTIMER_TARGET0">,
  Interrupt<"SYSTIMER_TARGET1", 58, "SYSTIMER_TARGET1">,
  Interrupt<"SYSTIMER_TARGET2", 59, "SYSTIMER_TARGET2">,
  Interrupt<"SPI_MEM_REJECT_CACHE", 60, "SPI_MEM_REJECT_CACHE">,
  Interrupt<"DCACHE_PRELOAD0", 61, "DCACHE_PRELOAD0">,
  Interrupt<"ICACHE_PRELOAD0", 62, "ICACHE_PRELOAD0">,
  Interrupt<"DCACHE_SYNC0", 63, "DCACHE_SYNC0">,
  Interrupt<"ICACHE_SYNC0", 64, "ICACHE_SYNC0">,
  Interrupt<"APB_ADC", 65, "APB_ADC">,
  Interrupt<"DMA_IN_CH0", 66, "DMA_IN_CH0">,
  Interrupt<"DMA_IN_CH1", 67, "DMA_IN_CH1">,
  Interrupt<"DMA_IN_CH2", 68, "DMA_IN_CH2">,
  Interrupt<"DMA_IN_CH3", 69, "DMA_IN_CH3">,
  Interrupt<"DMA_IN_CH4", 70, "DMA_IN_CH4">,
  Interrupt<"DMA_OUT_CH0", 71, "DMA_OUT_CH0">,
  Interrupt<"DMA_OUT_CH1", 72, "DMA_OUT_CH1">,
  Interrupt<"DMA_OUT_CH2", 73, "DMA_OUT_CH2">,
  Interrupt<"DMA_OUT_CH3", 74, "DMA_OUT_CH3">,
  Interrupt<"DMA_OUT_CH4", 75, "DMA_OUT_CH4">,
  Interrupt<"RSA", 76, "RSA">,
  Interrupt<"AES", 77, "AES">,
  Interrupt<"SHA", 78, "SHA">,
  Interrupt<"FROM_CPU_INTR0", 79, "FROM_CPU_INTR0">,
  Interrupt<"FROM_CPU_INTR1", 80, "FROM_CPU_INTR1">,
  Interrupt<"FROM_CPU_INTR2", 81, "FROM_CPU_INTR2">,
  Interrupt<"FROM_CPU_INTR3", 82, "FROM_CPU_INTR3">,
  Interrupt<"ASSIST_DEBUG", 83, "ASSIST_DEBUG">,
  Interrupt<"DMA_APBPERI_PMS", 84, "DMA_APBPERI_PMS">,
  Interrupt<"CORE0_IRAM0_PMS", 85, "CORE0_IRAM0_PMS">,
  Interrupt<"CORE0_DRAM0_PMS", 86, "CORE0_DRAM0_PMS">,
  Interrupt<"CORE0_PIF_PMS", 87, "CORE0_PIF_PMS">,
  Interrupt<"CORE0_PIF_PMS_SIZE", 88, "CORE0_PIF_PMS_SIZE">,
  Interrupt<"CORE1_IRAM0_PMS", 89, "CORE1_IRAM0_PMS">,
  Interrupt<"CORE1_DRAM0_PMS", 90, "CORE1_DRAM0_PMS">,
  Interrupt<"CORE1_PIF_PMS", 91, "CORE1_PIF_PMS">,
  Interrupt<"CORE1_PIF_PMS_SIZE", 92, "CORE1_PIF_PMS_SIZE">,
  Interrupt<"BACKUP_PMS_VIOLATE", 93, "BACKUP_PMS_VIOLATE">,
  Interrupt<"CACHE_CORE0_ACS", 94, "CACHE_CORE0_ACS">,
  Interrupt<"CACHE_CORE1_ACS", 95, "CACHE_CORE1_ACS">,
  Interrupt<"USB_DEVICE", 96, "USB_DEVICE">,
  Interrupt<"PERI_BACKUP", 97, "PERI_BACKUP">,
  Interrupt<"DMA_EXTMEM_REJECT", 98, "DMA_EXTMEM_REJECT">,
];

def ESP32S3Flash : FlashConfig {
  let defaultProgrammer = "espserial";
  let debugInterface = "jtag";
  let openocdTarget = "esp32s3";
  let probeRsChip = "esp32s3";
  let espChip = "esp32s3";
  let qemuMachine = "esp32s3";
}

def ESP32S3Variant : Variant<"ESP32S3", memories, interrupts, KB<8>, tags,
    "Espressif ESP32-S3 (2x Xtensa LX7)", IROM, DRAM, DRAM, DRAM, ESP32S3Flash, 2> {
  let programLayout = "esp32s3.ld";
}

// ESP32S3QEMU is the chip under Espressif's QEMU (-machine esp32s3 -m 16M)
// with the heap in PSRAM, for running programs larger than internal SRAM
// allows, such as the language tests. It maps PSRAM without initializing
// the PSRAM controller, which QEMU does not need and a board does.
// The QEMU variant lists no interrupts of its own: it builds with the
// esp32s3 tag, so the ESP32S3 variant's interrupts_esp32s3.go serves it
// and a second one would collide. isr_ files are picked by the exact
// variant name, so the hand-written isr_esp32s3qemu.S includes
// isr_esp32s3.S.
def ESP32S3QEMUVariant : Variant<"ESP32S3QEMU", qemuMemories, []<Interrupt>, KB<8>,
    !listconcat(tags, [ "qemu", "psram" ]),
    "Espressif ESP32-S3 under QEMU, heap in 16 MB PSRAM", IROM, DRAM, PSRAM, DRAM, ESP32S3Flash, 2> {
  let programLayout = "esp32s3.ld";
}

defvar allVariants = [ ESP32S3Variant, ESP32S3QEMUVariant ];

def ESP32S3 : Series<"ESP32S3", ESP32S3Arch> {
  let variants = allVariants;
  let peripheralTypes = peripherals;
  let runtimePackages = [
      "pkg.si-go.dev/chip/xtensa/platform/espressif/esp32s3/def"
  ];
}

#endif // _ESPRESSIF_ESP32S3_TD
