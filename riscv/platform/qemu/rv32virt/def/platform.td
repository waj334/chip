#ifndef _QEMU_RV32VIRT_TD
#define _QEMU_RV32VIRT_TD

// QEMU "virt" machine with a 32-bit RISC-V hart (qemu-system-riscv32). This
// platform exists for running programs headlessly with semihosting: the
// runtime uses the CLINT timer and the PLIC; no other devices are modelled.

include "base.td"
include "riscv/family.td"

defvar tags = [ "qemu", "virt" ];

// QEMU loads the ELF image straight into DRAM (-bios none), so code and data
// share it. The machine has 128 MB; the top 8 MB stay free because QEMU
// places the device tree after the image's last byte.
def DRAM : MemoryRange<"DRAM", 0x80000000, MB<120>, true, ReadWrite, "DRAM">;

defvar memories = [ DRAM ];

// PLIC sources.
defvar interrupts = [
  Interrupt<"UART0", 10, "NS16550A UART">,
];

def RV32VirtFlash : FlashConfig {
  let defaultProgrammer = "qemu";
  let qemuMachine = "virt";
  let qemuCPU = "rv32";
}

defvar allVariants = [
    Variant<"RV32Virt", memories, interrupts, KB<64>, tags,
        "QEMU virt (RV32IMAC)", DRAM, DRAM, DRAM, DRAM, RV32VirtFlash>,
];

def RV32Virt : Series<"RV32Virt", RV32IMAC> {
  let variants = allVariants;
  let peripheralTypes = [];
  let runtimePackages = [
      "pkg.si-go.dev/chip/riscv/platform/qemu/rv32virt/def"
  ];
}

#endif // _QEMU_RV32VIRT_TD
