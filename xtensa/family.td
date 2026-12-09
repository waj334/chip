#ifndef _XTENSA_FAMILY_TD
#define _XTENSA_FAMILY_TD

include "base.td"

// Define supported Xtensa family.
def Xtensa : Family<"xtensa">;

// XtensaFPU is the single-precision floating-point coprocessor of the ESP32
// and ESP32-S3 cores. The CPU names already select it in LLVM, so it adds
// no features; it tells sigoc the core has one.
def XtensaFPU : FPU<"fpu">;

// XtensaArchitecture is an Xtensa LX core running bare-metal with the
// windowed register ABI. Name is the LLVM CPU, which also selects the
// core's options (FPU, MAC16, loops, S32C1I...); Sysroot names the matching
// sysroot in SiGo's sysroot.mk. Defines tell the lx runtime's assembly which
// state a context switch saves: SIGO_XTENSA_FPU for f0-f15, FCR and FSR,
// SIGO_XTENSA_S32C1I for SCOMPARE1, SIGO_XTENSA_LOOPS for LBEG, LEND and
// LCOUNT, SIGO_XTENSA_MAC16 for ACCLO and ACCHI, and SIGO_XTENSA_BOOLEANS
// for BR.
class XtensaArchitecture<string Name, FPU Fpu, list<string> Tags, list<string> Defines>
        : Architecture<Name, Xtensa, "xtensa", "xtensa-unknown-elf", 4, 4, 16, 8, Fpu> {
    let tags = !listconcat([ "xtensa" ], Tags);
    let cflags = !listconcat([ "-mcpu=" # Name ], Defines);
    let sysroot = "xtensa-" # Name;
    let runtimePackages = [ "pkg.si-go.dev/chip/xtensa/lx" ];
}

// The ESP32 and ESP32-S3 cores have every option the lx runtime saves.
defvar xtensaFullDefines = [ "-DSIGO_XTENSA_FPU", "-DSIGO_XTENSA_S32C1I",
    "-DSIGO_XTENSA_LOOPS", "-DSIGO_XTENSA_MAC16", "-DSIGO_XTENSA_BOOLEANS" ];

// ESP32: Xtensa LX6 with the FPU and S32C1I.
def ESP32Arch : XtensaArchitecture<"esp32", XtensaFPU, [ "lx6", "atomics" ],
    xtensaFullDefines>;

// ESP32-S2: Xtensa LX7 without an FPU, S32C1I, loops, MAC16 or booleans.
def ESP32S2Arch : XtensaArchitecture<"esp32s2", NoFPU, [ "lx7" ], []>;

// ESP32-S3: Xtensa LX7 with the FPU and S32C1I.
def ESP32S3Arch : XtensaArchitecture<"esp32s3", XtensaFPU, [ "lx7", "atomics" ],
    xtensaFullDefines>;

#endif // _XTENSA_FAMILY_TD
