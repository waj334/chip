#ifndef _QEMU_XTENSA_ESP32S2SIM_TD
#define _QEMU_XTENSA_ESP32S2SIM_TD

// QEMU "sim" machine running code built for the ESP32-S2's core
// (qemu-system-xtensa from Espressif's QEMU, -machine sim -cpu esp32s3).
// Espressif's QEMU models no ESP32-S2 core, but the S2's core options are a
// subset of the S3's: it has no FPU, S32C1I, zero-overhead loops, MAC16 or
// booleans, so code built for it (soft-float, atomics through interrupt
// masking, one core) runs unchanged on an S3 core. It exists for running
// programs headlessly, such as the language tests: output and the exit
// status go through QEMU's simcall semihosting, and the scheduler tick
// comes from CCOMPARE0. The machine models no peripherals.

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

def XtensaS2SimFlash : FlashConfig {
  let defaultProgrammer = "qemu";
  let qemuMachine = "sim";
  let qemuCPU = "esp32s3";
}

def ESP32S2SimVariant : Variant<"ESP32S2Sim", memories, interrupts, KB<64>, tags,
    "QEMU sim (ESP32-S2 code on an ESP32-S3 core)", SysRAM, SysRAM, SysRAM, SysRAM,
    XtensaS2SimFlash, 1> {
  let linkerDefines = [ "RESET_VECTOR_REGION SYSROM" ];
}

defvar allVariants = [ ESP32S2SimVariant ];

def ESP32S2Sim : Series<"ESP32S2Sim", ESP32S2Arch> {
  let variants = allVariants;
  let peripheralTypes = [];
  let runtimePackages = [
      "pkg.si-go.dev/chip/xtensa/platform/qemu/esp32s2sim/def"
  ];
}

#endif // _QEMU_XTENSA_ESP32S2SIM_TD
