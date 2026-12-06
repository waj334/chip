#ifndef _RISCV_FAMILY_TD
#define _RISCV_FAMILY_TD

include "base.td"

// Define supported RISC-V family.
def RISCV : Family<"riscv">;

// RV32Architecture is a 32-bit RISC-V core running bare-metal in machine
// mode with the ilp32 ABI (soft float). Name is the LLVM CPU, Extensions the
// LLVM features beyond the base ISA, and March the clang -march string that
// selects the same ISA for C and assembly. Sysroot names the matching
// sysroot in SiGo's sysroot.mk.
class RV32Architecture<string Name, string March, list<string> Extensions, list<string> Tags, string Sysroot>
        : Architecture<Name, RISCV, "riscv32", "riscv32-unknown-elf", 4, 4, 16, 8> {
    let tags = !listconcat([ "riscv", "rv32" ], Tags);
    let features = Extensions;
    let cflags = [ "-march=" # March, "-mabi=ilp32" ];
    let sysroot = Sysroot;
    let runtimePackages = [ "pkg.si-go.dev/chip/riscv/rv32" ];
}

// RV32IMC: integer, multiply/divide and compressed instructions, no atomics
// (ESP32-C3).
def RV32IMC : RV32Architecture<"generic-rv32", "rv32imc_zicsr_zifencei",
    [ "m", "c", "zicsr", "zifencei" ], [ "rv32imc" ], "rv32imc-ilp32">;

// RV32IMAC: RV32IMC plus atomics (ESP32-C6, QEMU virt).
def RV32IMAC : RV32Architecture<"generic-rv32", "rv32imac_zicsr_zifencei",
    [ "m", "a", "c", "zicsr", "zifencei" ], [ "rv32imac", "atomics" ], "rv32imac-ilp32">;

// Hazard3: Raspberry Pi RP2350 RISC-V core (RV32IMAC + B/Zbkb + Zca/Zcb/Zcmp).
def Hazard3 : RV32Architecture<"rp2350-hazard3", "rv32imac_zicsr_zifencei_zba_zbb_zbs_zbkb",
    [ "m", "a", "c", "zicsr", "zifencei", "zba", "zbb", "zbs", "zbkb", "zca", "zcb", "zcmp" ],
    [ "rv32imac", "atomics", "hazard3" ], "rv32imac-ilp32"> {
    let cflags = [ "-mcpu=rp2350-hazard3", "-mabi=ilp32" ];
}

#endif // _RISCV_FAMILY_TD
