#ifndef _ESPRESSIF_ESP32_TD
#define _ESPRESSIF_ESP32_TD

// Espressif ESP32: two Xtensa LX6 cores at up to 240 MHz with an FPU,
// 520 KB SRAM, 448 KB ROM, external flash (and optional PSRAM) reached
// through per-core 32 KB caches on the instruction (0x400D_0000) and data
// (0x3F40_0000) buses, 2.4 GHz Wi-Fi and Bluetooth/BLE.
//
// SiGo images boot from Espressif's second-stage bootloader, which loads
// the RAM segments and maps the flash segments before jumping to
// _esp32_start on core 0. Core 1 starts when the runtime releases it
// (smp.go).

include "base.td"
include "xtensa/family.td"

// Peripheral definitions under peripherals/ are generated from Espressif's
// esp32.svd (github.com/espressif/svd, Apache-2.0) by tbdef-gen.
include "peripherals/aes.td"
include "peripherals/apb_ctrl.td"
include "peripherals/bb.td"
include "peripherals/dport.td"
include "peripherals/efuse.td"
include "peripherals/emac_dma.td"
include "peripherals/emac_ext.td"
include "peripherals/emac_mac.td"
include "peripherals/flash_encryption.td"
include "peripherals/frc_timer.td"
include "peripherals/gpio.td"
include "peripherals/gpio_sd.td"
include "peripherals/hinf.td"
include "peripherals/i2c0.td"
include "peripherals/i2s0.td"
include "peripherals/io_mux.td"
include "peripherals/ledc.td"
include "peripherals/mcpwm0.td"
include "peripherals/nrx.td"
include "peripherals/pcnt.td"
include "peripherals/rmt.td"
include "peripherals/rng.td"
include "peripherals/rsa.td"
include "peripherals/rtc_cntl.td"
include "peripherals/rtc_i2c.td"
include "peripherals/rtc_io.td"
include "peripherals/sdhost.td"
include "peripherals/sens.td"
include "peripherals/sha.td"
include "peripherals/slc.td"
include "peripherals/slchost.td"
include "peripherals/spi0.td"
include "peripherals/timg0.td"
include "peripherals/twai0.td"
include "peripherals/uart0.td"
include "peripherals/uhci0.td"

defvar peripherals = [
  AESPeripheral,
  APB_CTRLPeripheral,
  BBPeripheral,
  DPORTPeripheral,
  EFUSEPeripheral,
  EMAC_DMAPeripheral,
  EMAC_EXTPeripheral,
  EMAC_MACPeripheral,
  FLASH_ENCRYPTIONPeripheral,
  FRC_TIMERPeripheral,
  GPIOPeripheral,
  GPIO_SDPeripheral,
  HINFPeripheral,
  I2C0Peripheral,
  I2S0Peripheral,
  IO_MUXPeripheral,
  LEDCPeripheral,
  MCPWM0Peripheral,
  NRXPeripheral,
  PCNTPeripheral,
  RMTPeripheral,
  RNGPeripheral,
  RSAPeripheral,
  RTC_CNTLPeripheral,
  RTC_I2CPeripheral,
  RTC_IOPeripheral,
  SDHOSTPeripheral,
  SENSPeripheral,
  SHAPeripheral,
  SLCPeripheral,
  SLCHOSTPeripheral,
  SPI0Peripheral,
  TIMG0Peripheral,
  TWAI0Peripheral,
  UART0Peripheral,
  UHCI0Peripheral,
];

defvar tags = [ "espressif", "esp32" ];

def UARTInstances : PeripheralGroup<[ UART0, UART1, UART2 ]>;
def TIMGInstances : PeripheralGroup<[ TIMG0, TIMG1 ]>;
def I2CInstances : PeripheralGroup<[ I2C0, I2C1 ]>;
def SPIInstances : PeripheralGroup<[ SPI0, SPI1, SPI2, SPI3 ]>;

// Flash windows. The bootloader maps rodata at DROM (0x3F40_0000, 4 MB)
// and code at IROM (0x400D_0000, 3264 KB) into separate ranges of the
// per-core Flash MMU tables.
def IROM : FlashMemoryRange<"IROM", 0x400D0000, KB<3264>, true, ReadOnly, "Flash, instruction bus">;
def DROM : FlashMemoryRange<"DROM", 0x3F400000, MB<4>, true, ReadOnly, "Flash, data bus">;

// Dedicated instruction SRAM0 (0x4008_0000..0x400A_0000, 128 KB), separate
// from DRAM2/DRAM1. 0x4007_0000..0x4008_0000 holds the two 32 KB caches.
def IRAM : MemoryRange<"IRAM", 0x40080000, KB<128>, true, ReadWrite, "SRAM0, instruction bus">;

// Unused SRAM2 Classic BT BR/EDR exchange memory (0x3FFB_2730..0x3FFB_8000,
// 22736 B), used for per-core boot stacks on non-PSRAM ESP32 so all 111 KB
// of SRAM1 remains contiguous for the Go/libc heap.
def BOOTSTACK : MemoryRange<"BOOTSTACK", 0x3FFB2730, B<22736>, false, ReadWrite, "SRAM2, boot stacks">;

// Unused SRAM2 gap between BTDM .bss and BTDM misc (0x3FFB_9A20..0x3FFB_DB20,
// 16640 B), used for per-core trap stacks (2 * 8 KB).
def TRAPSTACK : MemoryRange<"TRAPSTACK", 0x3FFB9A20, B<16640>, false, ReadWrite, "SRAM2, trap stacks">;

// Internal data SRAM2 (0x3FFB_DB60..0x3FFE_0000, 140448 B). Starts above
// 0x3FFA_E000..0x3FFB_DB5C so mask ROM data and the Bluetooth controller's
// fixed .data, exchange memory and .bss regions are never overwritten.
// Loaded segments (.data) must end below 0x3FFD_C200.
def DRAM : MemoryRange<"DRAM", 0x3FFBDB60, B<140448>, false, ReadWrite, "SRAM2, data bus">;

// Internal data SRAM1 (0x3FFE_4360..0x4000_0000, 113824 B). Starts above
// rom_pro_data (0x3FFE_0000..0x3FFE_0440), the ROM boot stack, and
// rom_app_data (0x3FFE_3F20..0x3FFE_4350).
def SRAM1 : MemoryRange<"SRAM1", 0x3FFE4360, B<113824>, false, ReadWrite, "SRAM1, data bus">;

defvar memories = [ IROM, DROM, IRAM, BOOTSTACK, TRAPSTACK, DRAM, SRAM1 ];

// PSRAM as the ESP32QEMU variant maps it (psram.go): the 4 MB EXTRAM_DATA
// window, which Espressif's QEMU backs with -m 4M.
def PSRAM : MemoryRange<"PSRAM", 0x3F800000, MB<4>, false, ReadWrite, "PSRAM, data bus">;

defvar qemuMemories = [ IROM, DROM, IRAM, BOOTSTACK, TRAPSTACK, DRAM, SRAM1, PSRAM ];

// Interrupt-matrix sources (ESP32 TRM, "Interrupt Matrix"), numbered as
// the matrix's map registers (0..68). Sources 41 and 42 are reserved.
defvar interrupts = [
  Interrupt<"WIFI_MAC", 0, "WIFI_MAC">,
  Interrupt<"WIFI_MAC_NMI", 1, "WIFI_MAC_NMI">,
  Interrupt<"WIFI_BB", 2, "WIFI_BB">,
  Interrupt<"BT_MAC", 3, "BT_MAC">,
  Interrupt<"BT_BB", 4, "BT_BB">,
  Interrupt<"BT_BB_NMI", 5, "BT_BB_NMI">,
  Interrupt<"RWBT", 6, "RWBT">,
  Interrupt<"RWBLE", 7, "RWBLE">,
  Interrupt<"RWBT_NMI", 8, "RWBT_NMI">,
  Interrupt<"RWBLE_NMI", 9, "RWBLE_NMI">,
  Interrupt<"SLC0", 10, "SLC0">,
  Interrupt<"SLC1", 11, "SLC1">,
  Interrupt<"UHCI0", 12, "UHCI0">,
  Interrupt<"UHCI1", 13, "UHCI1">,
  Interrupt<"TG0_T0_LEVEL", 14, "TG0_T0_LEVEL">,
  Interrupt<"TG0_T1_LEVEL", 15, "TG0_T1_LEVEL">,
  Interrupt<"TG0_WDT_LEVEL", 16, "TG0_WDT_LEVEL">,
  Interrupt<"TG0_LACT_LEVEL", 17, "TG0_LACT_LEVEL">,
  Interrupt<"TG1_T0_LEVEL", 18, "TG1_T0_LEVEL">,
  Interrupt<"TG1_T1_LEVEL", 19, "TG1_T1_LEVEL">,
  Interrupt<"TG1_WDT_LEVEL", 20, "TG1_WDT_LEVEL">,
  Interrupt<"TG1_LACT_LEVEL", 21, "TG1_LACT_LEVEL">,
  Interrupt<"GPIO", 22, "GPIO">,
  Interrupt<"GPIO_NMI", 23, "GPIO_NMI">,
  Interrupt<"FROM_CPU_INTR0", 24, "FROM_CPU_INTR0">,
  Interrupt<"FROM_CPU_INTR1", 25, "FROM_CPU_INTR1">,
  Interrupt<"FROM_CPU_INTR2", 26, "FROM_CPU_INTR2">,
  Interrupt<"FROM_CPU_INTR3", 27, "FROM_CPU_INTR3">,
  Interrupt<"SPI0", 28, "SPI0">,
  Interrupt<"SPI1", 29, "SPI1">,
  Interrupt<"SPI2", 30, "SPI2">,
  Interrupt<"SPI3", 31, "SPI3">,
  Interrupt<"I2S0", 32, "I2S0">,
  Interrupt<"I2S1", 33, "I2S1">,
  Interrupt<"UART0", 34, "UART0">,
  Interrupt<"UART1", 35, "UART1">,
  Interrupt<"UART2", 36, "UART2">,
  Interrupt<"SDIO_HOST", 37, "SDIO_HOST">,
  Interrupt<"ETH_MAC", 38, "ETH_MAC">,
  Interrupt<"PWM0", 39, "PWM0">,
  Interrupt<"PWM1", 40, "PWM1">,
  Interrupt<"LEDC", 43, "LEDC">,
  Interrupt<"EFUSE", 44, "EFUSE">,
  Interrupt<"TWAI", 45, "TWAI">,
  Interrupt<"RTC_CORE", 46, "RTC_CORE">,
  Interrupt<"RMT", 47, "RMT">,
  Interrupt<"PCNT", 48, "PCNT">,
  Interrupt<"I2C_EXT0", 49, "I2C_EXT0">,
  Interrupt<"I2C_EXT1", 50, "I2C_EXT1">,
  Interrupt<"RSA", 51, "RSA">,
  Interrupt<"SPI1_DMA", 52, "SPI1_DMA">,
  Interrupt<"SPI2_DMA", 53, "SPI2_DMA">,
  Interrupt<"SPI3_DMA", 54, "SPI3_DMA">,
  Interrupt<"WDT", 55, "WDT">,
  Interrupt<"TIMER1", 56, "TIMER1">,
  Interrupt<"TIMER2", 57, "TIMER2">,
  Interrupt<"TG0_T0_EDGE", 58, "TG0_T0_EDGE">,
  Interrupt<"TG0_T1_EDGE", 59, "TG0_T1_EDGE">,
  Interrupt<"TG0_WDT_EDGE", 60, "TG0_WDT_EDGE">,
  Interrupt<"TG0_LACT_EDGE", 61, "TG0_LACT_EDGE">,
  Interrupt<"TG1_T0_EDGE", 62, "TG1_T0_EDGE">,
  Interrupt<"TG1_T1_EDGE", 63, "TG1_T1_EDGE">,
  Interrupt<"TG1_WDT_EDGE", 64, "TG1_WDT_EDGE">,
  Interrupt<"TG1_LACT_EDGE", 65, "TG1_LACT_EDGE">,
  Interrupt<"MMU_IA", 66, "MMU_IA">,
  Interrupt<"MPU_IA", 67, "MPU_IA">,
  Interrupt<"CACHE_IA", 68, "CACHE_IA">,
];

def ESP32Flash : FlashConfig {
  let defaultProgrammer = "espserial";
  let debugInterface = "jtag";
  let openocdTarget = "esp32";
  let probeRsChip = "esp32";
  let espChip = "esp32";
  let qemuMachine = "esp32";
}

def ESP32Variant : Variant<"ESP32", memories, interrupts, KB<8>, tags,
    "Espressif ESP32 (2x Xtensa LX6)", IROM, DRAM, SRAM1, BOOTSTACK, ESP32Flash, 2> {
  let programLayout = "esp32.ld";
}

// ESP32QEMU is the chip under Espressif's QEMU (-machine esp32 -m 4M) with
// the heap in 4 MB PSRAM, for running programs larger than internal SRAM
// allows, such as the language tests.
def ESP32QEMUVariant : Variant<"ESP32QEMU", qemuMemories, []<Interrupt>, KB<8>,
    !listconcat(tags, [ "qemu", "psram" ]),
    "Espressif ESP32 under QEMU, heap in 4 MB PSRAM", IROM, DRAM, PSRAM, SRAM1, ESP32Flash, 2> {
  let programLayout = "esp32.ld";
}

defvar allVariants = [ ESP32Variant, ESP32QEMUVariant ];

def ESP32 : Series<"ESP32", ESP32Arch> {
  let variants = allVariants;
  let peripheralTypes = peripherals;
  let runtimePackages = [
    "pkg.si-go.dev/chip/xtensa/platform/espressif/esp32/def",
  ];
}

#endif // _ESPRESSIF_ESP32_TD
