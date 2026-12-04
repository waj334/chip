#ifndef _QEMU_MPS2_AN521_TD
#define _QEMU_MPS2_AN521_TD

// QEMU "mps2-an521" machine: Arm MPS2+ FPGA board running the AN521 SSE-200
// dual Cortex-M33 subsystem with Message Handling Units (MHU0/MHU1) and ARM
// semihosting. Provides both a 2-core SMP variant ("mps2an521") and
// partitioned per-core AMP variants ("mps2an521-cpu0", "mps2an521-cpu1").

include "base.td"
include "arm/cortexm/interrupts.td"
include "arm/cortexm/registers.td"
include "arm/cortexm/variant.td"
include "arm/family.td"

defvar tags = [ "qemu", "mps2", "sse200" ];

// Shared / SMP memory layout (Secure aliases matching AN521 reset state).
def SSRAM1   : FlashMemoryRange<"SSRAM1", 0x10000000, MB<4>, true, ReadWrite, "ZBT SSRAM1 (code)">;
def SSRAM23  : MemoryRange<"SSRAM23", 0x38000000, MB<4>, true, ReadWrite, "ZBT SSRAM2/3 (data)">;
def PSRAM    : MemoryRange<"PSRAM", 0x80000000, MB<15>, true, ReadWrite, "PSRAM (heap)">;
def IPC_SRAM : MemoryRange<"IPC_SRAM", 0x80F00000, KB<64>, false, ReadWrite, "Shared IPC SRAM">;

// Partitioned AMP memory regions for CPU0 and CPU1.
def SSRAM1_CPU0  : FlashMemoryRange<"SSRAM1_CPU0", 0x10000000, MB<2>, true, ReadWrite, "CPU0 ZBT SSRAM1 (code)">;
def SSRAM23_CPU0 : MemoryRange<"SSRAM23_CPU0", 0x38000000, MB<2>, true, ReadWrite, "CPU0 ZBT SSRAM2/3 (data)">;
def PSRAM_CPU0   : MemoryRange<"PSRAM_CPU0", 0x80000000, MB<7>, true, ReadWrite, "CPU0 PSRAM (heap)">;

def SSRAM1_CPU1  : FlashMemoryRange<"SSRAM1_CPU1", 0x10200000, MB<2>, true, ReadWrite, "CPU1 ZBT SSRAM1 (code)">;
def SSRAM23_CPU1 : MemoryRange<"SSRAM23_CPU1", 0x38200000, MB<2>, true, ReadWrite, "CPU1 ZBT SSRAM2/3 (data)">;
def PSRAM_CPU1   : MemoryRange<"PSRAM_CPU1", 0x80700000, MB<7>, true, ReadWrite, "CPU1 PSRAM (heap)">;

defvar smpMemories  = [ SSRAM1, SSRAM23, PSRAM, IPC_SRAM ];
defvar cpu0Memories = [ SSRAM1_CPU0, SSRAM23_CPU0, PSRAM_CPU0, IPC_SRAM ];
defvar cpu1Memories = [ SSRAM1_CPU1, SSRAM23_CPU1, PSRAM_CPU1, IPC_SRAM ];

defvar interrupts = [
  Interrupt<"NONSEC_WATCHDOG_RESET", 0, "Non-Secure Watchdog Reset Request">,
  Interrupt<"NONSEC_WATCHDOG",       1, "Non-Secure Watchdog Interrupt">,
  Interrupt<"S32K_TIMER",            2, "S32K Timer Interrupt">,
  Interrupt<"TIMER0",                3, "CMSDK Timer 0 Interrupt">,
  Interrupt<"TIMER1",                4, "CMSDK Timer 1 Interrupt">,
  Interrupt<"DUALTIMER",             5, "CMSDK Dual Timer Interrupt">,
  Interrupt<"MHU0",                  6, "Message Handling Unit 0 Interrupt">,
  Interrupt<"MHU1",                  7, "Message Handling Unit 1 Interrupt">,
  Interrupt<"MPC",                   9, "MPC Combined (Secure) Interrupt">,
  Interrupt<"PPC",                  10, "PPC Combined (Secure) Interrupt">,
  Interrupt<"MSC",                  11, "MSC Combined (Secure) Interrupt">,
  Interrupt<"BRIDGE_ERROR",         12, "Bridge Error Combined (Secure) Interrupt">,
  Interrupt<"UARTRX0",              32, "UART 0 Receive Interrupt">,
  Interrupt<"UARTTX0",              33, "UART 0 Transmit Interrupt">,
];

def MPS2AN521Flash : FlashConfig {
  let defaultProgrammer = "qemu";
  let qemuMachine = "mps2-an521";
  let qemuCPU = "cortex-m33";
}

defvar allVariants = [
    CortexMVariant<"MPS2AN521", smpMemories, interrupts, KB<64>, tags,
        "QEMU mps2-an521 (2x Cortex-M33 SMP)", SSRAM1, SSRAM23, PSRAM, SSRAM23,
        MPS2AN521Flash, 2, IPC_SRAM>,
    CortexMVariant<"MPS2AN521-CPU0", cpu0Memories, interrupts, KB<64>, !listconcat(tags, [ "amp", "cpu0" ]),
        "QEMU mps2-an521 CPU0 (Cortex-M33 AMP)", SSRAM1_CPU0, SSRAM23_CPU0, PSRAM_CPU0, SSRAM23_CPU0,
        MPS2AN521Flash, 1, IPC_SRAM>,
    CortexMVariant<"MPS2AN521-CPU1", cpu1Memories, interrupts, KB<64>, !listconcat(tags, [ "amp", "cpu1" ]),
        "QEMU mps2-an521 CPU1 (Cortex-M33 AMP)", SSRAM1_CPU1, SSRAM23_CPU1, PSRAM_CPU1, SSRAM23_CPU1,
        MPS2AN521Flash, 1, IPC_SRAM>,
];

def MPS2AN521 : Series<"MPS2AN521", CortexM33> {
  let variants = allVariants;
  let peripheralTypes = [];
  let runtimePackages = [
      "pkg.si-go.dev/chip/arm/cortexm/platform/qemu/mps2an521/def"
  ];
}

#endif // _QEMU_MPS2_AN521_TD
