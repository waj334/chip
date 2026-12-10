#ifndef _QEMU_XTENSA_SIM_TD
#define _QEMU_XTENSA_SIM_TD

// QEMU "sim" machine with two ESP32-S3 cores (qemu-system-xtensa from
// Espressif's QEMU, -machine sim -cpu esp32s3 -smp 2). It exists for running
// programs headlessly: output and the exit status go through QEMU's simcall
// semihosting, and each core's scheduler tick comes from its CCOMPARE0
// timer. The machine models no peripherals, so no cross-core interrupt
// either: each core polls a mailbox on its tick instead. Build with the
// nosmp tag for one core.

include "base.td"
include "xtensa/family.td"

defvar tags = [ "qemu", "sim" ];

// QEMU loads the ELF straight into the machine's system RAM (128 MB at
// 0x60000000), so code and data share it.
def SysRAM : MemoryRange<"SYSRAM", 0x60000000, MB<128>, true, ReadWrite, "SysRAM">;

// The core resets to the start of system ROM (64 MB at 0x50000000), which
// QEMU loads from the same ELF: the lx reset stub there jumps to _start.
def SysROM : MemoryRange<"SYSROM", 0x50000000, KB<64>, true, ReadOnly, "SysROM",
    Bit<32>, true>;

defvar memories = [ SysRAM, SysROM ];

// The sim machine has no interrupt controller: core interrupt lines are the
// only interrupts, and the runtime handles the one it uses (the timer).
defvar interrupts = []<Interrupt>;

def XtensaSimFlash : FlashConfig {
  let defaultProgrammer = "qemu";
  let qemuMachine = "sim";
  let qemuCPU = "esp32s3";
}

def ESP32S3SimVariant : Variant<"ESP32S3Sim", memories, interrupts, KB<64>, tags,
    "QEMU sim (2x ESP32-S3 core)", SysRAM, SysRAM, SysRAM, SysRAM, XtensaSimFlash, 2> {
  let linkerDefines = [ "RESET_VECTOR_REGION SYSROM" ];
}

defvar allVariants = [ ESP32S3SimVariant ];

def ESP32S3Sim : Series<"ESP32S3Sim", ESP32S3Arch> {
  let variants = allVariants;
  let peripheralTypes = [];
  let runtimePackages = [
      "pkg.si-go.dev/chip/xtensa/platform/qemu/esp32s3sim/def"
  ];
}

#endif // _QEMU_XTENSA_SIM_TD
