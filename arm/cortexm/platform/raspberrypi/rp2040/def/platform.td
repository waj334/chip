#ifndef _RASPBERRYPI_RP2040_TD
#define _RASPBERRYPI_RP2040_TD

// Raspberry Pi RP2040: Dual Cortex-M0+ @ 125 MHz, 264 KB SRAM, external QSPI
// XIP Flash at 0x10000000, Single-Cycle I/O (SIO) with 32 hardware spinlocks
// and inter-processor FIFOs, and Full-Speed USB 2.0 controller.

include "base.td"
include "arm/cortexm/interrupts.td"
include "arm/cortexm/registers.td"
include "arm/cortexm/variant.td"
include "arm/family.td"

// Peripheral definitions under peripherals/ are generated from RP2040.svd
// (pico-sdk src/rp2040/hardware_regs) by tbdef-gen.
include "peripherals/adc.td"
include "peripherals/busctrl.td"
include "peripherals/clocks.td"
include "peripherals/dma.td"
include "peripherals/i2c0.td"
include "peripherals/io_bank0.td"
include "peripherals/io_qspi.td"
include "peripherals/pads_bank0.td"
include "peripherals/pads_qspi.td"
include "peripherals/pio0.td"
include "peripherals/pll_sys.td"
include "peripherals/ppb.td"
include "peripherals/psm.td"
include "peripherals/pwm.td"
include "peripherals/resets.td"
include "peripherals/rosc.td"
include "peripherals/rtc.td"
include "peripherals/sio.td"
include "peripherals/spi0.td"
include "peripherals/ssi.td"
include "peripherals/syscfg.td"
include "peripherals/sysinfo.td"
include "peripherals/tbman.td"
include "peripherals/timer.td"
include "peripherals/uart0.td"
include "peripherals/usb.td"
include "peripherals/usb_device_dpram.td"
include "peripherals/virtual.td"
include "peripherals/vreg_and_chip_reset.td"
include "peripherals/watchdog.td"
include "peripherals/xip_ctrl.td"
include "peripherals/xosc.td"

defvar peripherals = [
  ADCPeripheral,
  BUSCTRLPeripheral,
  CLOCKSPeripheral,
  DMAPeripheral,
  I2C0Peripheral,
  IO_BANK0Peripheral,
  IO_QSPIPeripheral,
  PADS_BANK0Peripheral,
  PADS_QSPIPeripheral,
  PIO0Peripheral,
  PLL_SYSPeripheral,
  PPBPeripheral,
  PSMPeripheral,
  PWMPeripheral,
  RESETSPeripheral,
  ROSCPeripheral,
  RTCPeripheral,
  SIOPeripheral,
  SPI0Peripheral,
  SSIPeripheral,
  SYSCFGPeripheral,
  SYSINFOPeripheral,
  TBMANPeripheral,
  TIMERPeripheral,
  UART0Peripheral,
  USBPeripheral,
  USB_DEVICE_DPRAMPeripheral,
  VIRTUALPeripheral,
  VREG_AND_CHIP_RESETPeripheral,
  WATCHDOGPeripheral,
  XIP_CTRLPeripheral,
  XOSCPeripheral,
];


defvar tags = [ "raspberrypi", "rp2", "rp2040" ];

// Indexable instance tables (generated as <pkg>.Instances).
def UARTInstances : PeripheralGroup<[ UART0, UART1 ]>;
def SPIInstances  : PeripheralGroup<[ SPI0, SPI1 ]>;
def I2CInstances  : PeripheralGroup<[ I2C0, I2C1 ]>;
def PIOInstances  : PeripheralGroup<[ PIO0, PIO1 ]>;
def PLLInstances  : PeripheralGroup<[ PLL_SYS, PLL_USB ]>;

def FLASH : FlashMemoryRange<"FLASH", 0x10000000, MB<2>, true, ReadOnly, "External QSPI XIP Flash">;
def SRAM  : MemoryRange<"SRAM", 0x20000000, KB<264>, true, ReadWrite, "On-chip striped + banked SRAM">;

defvar memories = [ FLASH, SRAM ];

defvar interrupts = [
  Interrupt<"TIMER_IRQ_0",   0, "Timer alarm 0">,
  Interrupt<"TIMER_IRQ_1",   1, "Timer alarm 1">,
  Interrupt<"TIMER_IRQ_2",   2, "Timer alarm 2">,
  Interrupt<"TIMER_IRQ_3",   3, "Timer alarm 3">,
  Interrupt<"PWM_IRQ_WRAP",  4, "PWM wrap">,
  Interrupt<"USBCTRL_IRQ",   5, "USB controller">,
  Interrupt<"XIP_IRQ",       6, "XIP SSI">,
  Interrupt<"PIO0_IRQ_0",    7, "PIO0 IRQ 0">,
  Interrupt<"PIO0_IRQ_1",    8, "PIO0 IRQ 1">,
  Interrupt<"PIO1_IRQ_0",    9, "PIO1 IRQ 0">,
  Interrupt<"PIO1_IRQ_1",   10, "PIO1 IRQ 1">,
  Interrupt<"DMA_IRQ_0",    11, "DMA channel IRQ 0">,
  Interrupt<"DMA_IRQ_1",    12, "DMA channel IRQ 1">,
  Interrupt<"IO_IRQ_BANK0", 13, "GPIO Bank 0">,
  Interrupt<"IO_IRQ_QSPI",  14, "QSPI GPIO">,
  Interrupt<"SIO_IRQ_PROC0",15, "SIO FIFO IRQ for Core 0">,
  Interrupt<"SIO_IRQ_PROC1",16, "SIO FIFO IRQ for Core 1">,
  Interrupt<"CLOCKS_IRQ",   17, "Clocks">,
  Interrupt<"SPI0_IRQ",     18, "SPI0">,
  Interrupt<"SPI1_IRQ",     19, "SPI1">,
  Interrupt<"UART0_IRQ",    20, "UART0">,
  Interrupt<"UART1_IRQ",    21, "UART1">,
  Interrupt<"ADC_IRQ_FIFO", 22, "ADC FIFO">,
  Interrupt<"I2C0_IRQ",     23, "I2C0">,
  Interrupt<"I2C1_IRQ",     24, "I2C1">,
  Interrupt<"RTC_IRQ",      25, "RTC">,
];

def RP2040Flash : FlashConfig {
  let defaultProgrammer = "uf2";
  let debugInterface = "swd";
  let defaultSpeedKHz = 4000;
  let jlinkDevice = "RP2040_M0_0";
  let probeRsChip = "RP2040";
  let openocdInterface = "cmsis-dap";
  let openocdTarget = "rp2040";
  let uf2FamilyID = 0xe48bff56;
}

def RP2040Variant : ARMv6MVariant<"RP2040", memories, interrupts, KB<8>, tags,
    "Raspberry Pi RP2040 (2x Cortex-M0+)", FLASH, SRAM, SRAM, SRAM,
    RP2040Flash, 2> {
  // The 256-byte stage-2 XIP bootloader must sit at 0x10000000, before
  // .isr_vector (0x10000100).
  let linkerDefines = [ "PRE_TEXT_SECTIONS KEEP(*(.boot2)) . = ALIGN(256);" ];
}

defvar allVariants = [ RP2040Variant ];

def RP2040 : Series<"RP2040", CortexM0Plus> {
  let variants = allVariants;
  let peripheralTypes = peripherals;
  let runtimePackages = [
      "pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2040/def"
  ];
}

#endif // _RASPBERRYPI_RP2040_TD
