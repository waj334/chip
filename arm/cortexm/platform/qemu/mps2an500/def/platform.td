#ifndef _QEMU_MPS2_AN500_TD
#define _QEMU_MPS2_AN500_TD

// QEMU "mps2-an500" machine: an Arm MPS2 FPGA board running the AN500 image
// (Cortex-M7 with double-precision FPU). This platform exists for running
// programs headlessly under qemu-system-arm with semihosting (no peripherals
// beyond the core are modelled here).

include "base.td"
include "arm/cortexm/interrupts.td"
include "arm/cortexm/registers.td"
include "arm/cortexm/variant.td"
include "arm/family.td"

defvar tags = [ "qemu", "mps2" ];

def SSRAM1 : FlashMemoryRange<"SSRAM1", 0x00000000, MB<4>, true, ReadWrite, "ZBT SSRAM1 (code)">;
def SSRAM23 : MemoryRange<"SSRAM23", 0x20000000, MB<4>, true, ReadWrite, "ZBT SSRAM2 and SSRAM3 (data)">;
def PSRAM : MemoryRange<"PSRAM", 0x60000000, MB<16>, true, ReadWrite, "PSRAM (heap)">;

defvar memories = [ SSRAM1, SSRAM23, PSRAM ];

defvar interrupts = [
  Interrupt<"UARTRX0", 0, "UART 0 receive interrupt">,
];

def MPS2AN500Flash : FlashConfig {
  let defaultProgrammer = "qemu";
  let qemuMachine = "mps2-an500";
  let qemuCPU = "cortex-m7";
}

defvar allVariants = [
    CortexMVariant<"MPS2AN500", memories, interrupts, KB<64>, tags,
        "QEMU mps2-an500 (Cortex-M7)", SSRAM1, SSRAM23, PSRAM, SSRAM23, MPS2AN500Flash>,
];

def MPS2AN500 : Series<"MPS2AN500", CortexM7> {
  let variants = allVariants;
  let peripheralTypes = [];
  let runtimePackages = [
      "pkg.si-go.dev/chip/arm/cortexm/platform/qemu/mps2an500/def"
  ];
}

#endif // _QEMU_MPS2_AN500_TD
