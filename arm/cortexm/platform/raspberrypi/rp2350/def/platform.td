#ifndef _RASPBERRYPI_RP2350_TD
#define _RASPBERRYPI_RP2350_TD

// Raspberry Pi RP2350: Dual Cortex-M33 @ 150 MHz with FPU, 520 KB SRAM,
// external QSPI XIP Flash at 0x10000000, SIO hardware spinlocks, FIFOs,
// and cross-core doorbells.

include "base.td"
include "arm/cortexm/interrupts.td"
include "arm/cortexm/registers.td"
include "arm/cortexm/variant.td"
include "arm/family.td"

defvar tags = [ "raspberrypi", "rp2", "rp2350" ];

def FLASH : FlashMemoryRange<"FLASH", 0x10000000, MB<4>, true, ReadOnly, "External QSPI XIP Flash">;
def SRAM  : MemoryRange<"SRAM", 0x20000000, KB<520>, true, ReadWrite, "On-chip SRAM">;

defvar memories = [ FLASH, SRAM ];

defvar interrupts = [
  Interrupt<"TIMER0_IRQ_0", 0,  "Timer 0 alarm 0">,
  Interrupt<"TIMER0_IRQ_1", 1,  "Timer 0 alarm 1">,
  Interrupt<"TIMER0_IRQ_2", 2,  "Timer 0 alarm 2">,
  Interrupt<"TIMER0_IRQ_3", 3,  "Timer 0 alarm 3">,
  Interrupt<"TIMER1_IRQ_0", 4,  "Timer 1 alarm 0">,
  Interrupt<"TIMER1_IRQ_1", 5,  "Timer 1 alarm 1">,
  Interrupt<"TIMER1_IRQ_2", 6,  "Timer 1 alarm 2">,
  Interrupt<"TIMER1_IRQ_3", 7,  "Timer 1 alarm 3">,
  Interrupt<"PWM_IRQ_WRAP_0", 8, "PWM wrap 0">,
  Interrupt<"PWM_IRQ_WRAP_1", 9, "PWM wrap 1">,
  Interrupt<"DMA_IRQ_0",   10,  "DMA IRQ 0">,
  Interrupt<"DMA_IRQ_1",   11,  "DMA IRQ 1">,
  Interrupt<"DMA_IRQ_2",   12,  "DMA IRQ 2">,
  Interrupt<"DMA_IRQ_3",   13,  "DMA IRQ 3">,
  Interrupt<"USBCTRL_IRQ", 14,  "USB controller">,
  Interrupt<"PIO0_IRQ_0",  15,  "PIO0 IRQ 0">,
  Interrupt<"PIO0_IRQ_1",  16,  "PIO0 IRQ 1">,
  Interrupt<"PIO1_IRQ_0",  17,  "PIO1 IRQ 0">,
  Interrupt<"PIO1_IRQ_1",  18,  "PIO1 IRQ 1">,
  Interrupt<"PIO2_IRQ_0",  19,  "PIO2 IRQ 0">,
  Interrupt<"PIO2_IRQ_1",  20,  "PIO2 IRQ 1">,
  Interrupt<"IO_IRQ_BANK0",21,  "GPIO Bank 0">,
  Interrupt<"SIO_IRQ_FIFO",25,  "SIO FIFO IRQ (banked per core)">,
  Interrupt<"SIO_IRQ_BELL",26,  "SIO Doorbell IRQ (banked per core)">,
  Interrupt<"SPI0_IRQ",    31,  "SPI0">,
  Interrupt<"SPI1_IRQ",    32,  "SPI1">,
  Interrupt<"UART0_IRQ",   33,  "UART0">,
  Interrupt<"UART1_IRQ",   34,  "UART1">,
  Interrupt<"I2C0_IRQ",    36,  "I2C0">,
  Interrupt<"I2C1_IRQ",    37,  "I2C1">,
];

def RP2350Flash : FlashConfig {
  let defaultProgrammer = "uf2";
  let debugInterface = "swd";
  let defaultSpeedKHz = 4000;
  let jlinkDevice = "RP2350_M33_0";
  let probeRsChip = "RP235x";
  let openocdInterface = "cmsis-dap";
  let openocdTarget = "rp2350";
  let uf2FamilyID = 0xe48bff59;
}

defvar allVariants = [
    CortexMVariant<"RP2350", memories, interrupts, KB<8>, tags,
        "Raspberry Pi RP2350 (2x Cortex-M33)", FLASH, SRAM, SRAM, SRAM,
        RP2350Flash, 2>,
];

def RP2350 : Series<"RP2350", CortexM33> {
  let variants = allVariants;
  let peripheralTypes = [];
  let runtimePackages = [
      "pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2350/def"
  ];
}

#endif // _RASPBERRYPI_RP2350_TD
