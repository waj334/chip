#ifndef _RASPBERRYPI_RP2350_TD
#define _RASPBERRYPI_RP2350_TD

// Raspberry Pi RP2350: Dual Cortex-M33 @ 150 MHz with FPU, 520 KB SRAM,
// external QSPI XIP Flash at 0x10000000, SIO hardware spinlocks, FIFOs,
// and cross-core doorbells.
//
// Peripheral definitions under peripherals/ are generated from RP2350.svd by
// tbdef-gen. Everything below the peripheral list is maintained by hand.

include "base.td"
include "arm/cortexm/interrupts.td"
include "arm/cortexm/registers.td"
include "arm/cortexm/variant.td"
include "arm/family.td"
include "riscv/family.td"

include "peripherals/accessctrl.td"
include "peripherals/adc.td"
include "peripherals/bootram.td"
include "peripherals/busctrl.td"
include "peripherals/clocks.td"
include "peripherals/coresight_trace.td"
include "peripherals/dma.td"
include "peripherals/eppb.td"
include "peripherals/glitch_detector.td"
include "peripherals/hstx_ctrl.td"
include "peripherals/hstx_fifo.td"
include "peripherals/i2c0.td"
include "peripherals/io_bank0.td"
include "peripherals/io_qspi.td"
include "peripherals/otp.td"
include "peripherals/otp_data.td"
include "peripherals/otp_data_raw.td"
include "peripherals/pads_bank0.td"
include "peripherals/pads_qspi.td"
include "peripherals/pio0.td"
include "peripherals/pll_sys.td"
include "peripherals/powman.td"
include "peripherals/ppb.td"
include "peripherals/psm.td"
include "peripherals/pwm.td"
include "peripherals/qmi.td"
include "peripherals/resets.td"
include "peripherals/rosc.td"
include "peripherals/sha256.td"
include "peripherals/sio.td"
include "peripherals/spi0.td"
include "peripherals/syscfg.td"
include "peripherals/sysinfo.td"
include "peripherals/tbman.td"
include "peripherals/ticks.td"
include "peripherals/timer0.td"
include "peripherals/trng.td"
include "peripherals/uart0.td"
include "peripherals/usb.td"
include "peripherals/usb_device_dpram.td"
include "peripherals/virtual.td"
include "peripherals/watchdog.td"
include "peripherals/xip_aux.td"
include "peripherals/xip_ctrl.td"
include "peripherals/xosc.td"

defvar peripherals = [
  ACCESSCTRLPeripheral,
  ADCPeripheral,
  BOOTRAMPeripheral,
  BUSCTRLPeripheral,
  CLOCKSPeripheral,
  CORESIGHT_TRACEPeripheral,
  DMAPeripheral,
  EPPBPeripheral,
  GLITCH_DETECTORPeripheral,
  HSTX_CTRLPeripheral,
  HSTX_FIFOPeripheral,
  I2C0Peripheral,
  IO_BANK0Peripheral,
  IO_QSPIPeripheral,
  OTPPeripheral,
  OTP_DATAPeripheral,
  OTP_DATA_RAWPeripheral,
  PADS_BANK0Peripheral,
  PADS_QSPIPeripheral,
  PIO0Peripheral,
  PLL_SYSPeripheral,
  POWMANPeripheral,
  PPBPeripheral,
  PSMPeripheral,
  PWMPeripheral,
  QMIPeripheral,
  RESETSPeripheral,
  ROSCPeripheral,
  SHA256Peripheral,
  SIOPeripheral,
  SPI0Peripheral,
  SYSCFGPeripheral,
  SYSINFOPeripheral,
  TBMANPeripheral,
  TICKSPeripheral,
  TIMER0Peripheral,
  TRNGPeripheral,
  UART0Peripheral,
  USBPeripheral,
  USB_DEVICE_DPRAMPeripheral,
  VIRTUALPeripheral,
  WATCHDOGPeripheral,
  XIP_AUXPeripheral,
  XIP_CTRLPeripheral,
  XOSCPeripheral,
];

defvar interrupts = [
  Interrupt<"TIMER0_IRQ_0", 0>,
  Interrupt<"TIMER0_IRQ_1", 1>,
  Interrupt<"TIMER0_IRQ_2", 2>,
  Interrupt<"TIMER0_IRQ_3", 3>,
  Interrupt<"TIMER1_IRQ_0", 4>,
  Interrupt<"TIMER1_IRQ_1", 5>,
  Interrupt<"TIMER1_IRQ_2", 6>,
  Interrupt<"TIMER1_IRQ_3", 7>,
  Interrupt<"PWM_IRQ_WRAP_0", 8>,
  Interrupt<"PWM_IRQ_WRAP_1", 9>,
  Interrupt<"DMA_IRQ_0", 10>,
  Interrupt<"DMA_IRQ_1", 11>,
  Interrupt<"DMA_IRQ_2", 12>,
  Interrupt<"DMA_IRQ_3", 13>,
  Interrupt<"USBCTRL_IRQ", 14>,
  Interrupt<"PIO0_IRQ_0", 15>,
  Interrupt<"PIO0_IRQ_1", 16>,
  Interrupt<"PIO1_IRQ_0", 17>,
  Interrupt<"PIO1_IRQ_1", 18>,
  Interrupt<"PIO2_IRQ_0", 19>,
  Interrupt<"PIO2_IRQ_1", 20>,
  Interrupt<"IO_IRQ_BANK0", 21>,
  Interrupt<"IO_IRQ_BANK0_NS", 22>,
  Interrupt<"IO_IRQ_QSPI", 23>,
  Interrupt<"IO_IRQ_QSPI_NS", 24>,
  Interrupt<"SIO_IRQ_FIFO", 25>,
  Interrupt<"SIO_IRQ_BELL", 26>,
  Interrupt<"SIO_IRQ_FIFO_NS", 27>,
  Interrupt<"SIO_IRQ_BELL_NS", 28>,
  Interrupt<"SIO_IRQ_MTIMECMP", 29>,
  Interrupt<"CLOCKS_IRQ", 30>,
  Interrupt<"SPI0_IRQ", 31>,
  Interrupt<"SPI1_IRQ", 32>,
  Interrupt<"UART0_IRQ", 33>,
  Interrupt<"UART1_IRQ", 34>,
  Interrupt<"ADC_IRQ_FIFO", 35>,
  Interrupt<"I2C0_IRQ", 36>,
  Interrupt<"I2C1_IRQ", 37>,
  Interrupt<"OTP_IRQ", 38>,
  Interrupt<"TRNG_IRQ", 39>,
  Interrupt<"PROC0_IRQ_CTI", 40>,
  Interrupt<"PROC1_IRQ_CTI", 41>,
  Interrupt<"PLL_SYS_IRQ", 42>,
  Interrupt<"PLL_USB_IRQ", 43>,
  Interrupt<"POWMAN_IRQ_POW", 44>,
  Interrupt<"POWMAN_IRQ_TIMER", 45>,
  Interrupt<"SPARE_IRQ_0", 46>,
  Interrupt<"SPARE_IRQ_1", 47>,
  Interrupt<"SPARE_IRQ_2", 48>,
  Interrupt<"SPARE_IRQ_3", 49>,
  Interrupt<"SPARE_IRQ_4", 50>,
  Interrupt<"SPARE_IRQ_5", 51>,
];

defvar tags = [ "raspberrypi", "rp2", "rp2350" ];

// Indexable instance tables (generated as <pkg>.Instances).
def UARTInstances  : PeripheralGroup<[ UART0, UART1 ]>;
def SPIInstances   : PeripheralGroup<[ SPI0, SPI1 ]>;
def I2CInstances   : PeripheralGroup<[ I2C0, I2C1 ]>;
def PIOInstances   : PeripheralGroup<[ PIO0, PIO1, PIO2 ]>;
def TimerInstances : PeripheralGroup<[ TIMER0, TIMER1 ]>;
def PLLInstances   : PeripheralGroup<[ PLL_SYS, PLL_USB ]>;

def FLASH : FlashMemoryRange<"FLASH", 0x10000000, MB<4>, true, ReadOnly, "External QSPI XIP Flash">;
def SRAM  : MemoryRange<"SRAM", 0x20000000, KB<520>, true, ReadWrite, "On-chip SRAM (SRAM0-9)">;

defvar memories = [ FLASH, SRAM ];

def RP2350Flash : FlashConfig {
  let defaultProgrammer = "uf2";
  let debugInterface = "swd";
  let defaultSpeedKHz = 4000;
  let jlinkDevice = "RP2350_M33_0";
  let probeRsChip = "RP235x";
  let openocdInterface = "interface/cmsis-dap.cfg";
  let openocdTarget = "target/rp2350.cfg";
  let uf2FamilyID = 0xe48bff59;
}

def RP2350RiscvFlash : FlashConfig {
  let defaultProgrammer = "uf2";
  let debugInterface = "swd";
  let defaultSpeedKHz = 4000;
  let jlinkDevice = "RP2350_RV32_0";
  let probeRsChip = "RP235x";
  let openocdInterface = "interface/cmsis-dap.cfg";
  let openocdTarget = "target/rp2350-riscv.cfg";
  let uf2FamilyID = 0xe48bff5a;
}

def RP2350Variant : CortexMVariant<"RP2350", memories, interrupts, KB<8>, tags,
    "Raspberry Pi RP2350 (2x Cortex-M33)", FLASH, SRAM, SRAM, SRAM,
    RP2350Flash, 2> {
  // The bootrom requires a PICOBIN IMAGE_DEF block within the first 4 KB of flash.
  let linkerDefines = [ "POST_VECTOR_SECTIONS . = ALIGN(4); KEEP(*(.picobin_block))" ];
}

def RP2350RiscvVariant : Variant<"RP2350-RISCV", memories, interrupts, KB<8>, tags,
    "Raspberry Pi RP2350 (2x Hazard3 RISC-V)", FLASH, SRAM, SRAM, SRAM,
    RP2350RiscvFlash, 2> {
  let arch = Hazard3;
  // The bootrom requires a PICOBIN IMAGE_DEF block within the first 4 KB of flash.
  let linkerDefines = [ "POST_VECTOR_SECTIONS . = ALIGN(4); KEEP(*(.picobin_block))" ];
}

def RP2350 : Series<"RP2350", CortexM33> {
  let variants = [ RP2350Variant, RP2350RiscvVariant ];
  let peripheralTypes = peripherals;
  let runtimePackages = [
      "pkg.si-go.dev/chip/platform/raspberrypi/rp2350/def"
  ];
}

#endif // _RASPBERRYPI_RP2350_TD
