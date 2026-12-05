#ifndef _PERIPHERALS_SYSINFO_TD
#define _PERIPHERALS_SYSINFO_TD

include "base.td"

def SYSINFOPeripheral : PeripheralType<"SYSINFO"> {
  let accessWidth = 32;
  let registers = [
    Register<"CHIP_ID", 0x0, 32, [
      Field<"STOP_BIT", 0, 1, Read>,
      Field<"MANUFACTURER", 1, 11, Read>,
      Field<"PART", 12, 16, Read>,
      Field<"REVISION", 28, 4, Read>,
    ], "JEDEC JEP-106 compliant chip identifier.">,
    Register<"PACKAGE_SEL", 0x4, 32, [
      Field<"PACKAGE_SEL", 0, 1, Read>,
    ], "Package selection indicator, 0 = QFN80, 1 = QFN60">,
    Register<"PLATFORM", 0x8, 32, [
      Field<"FPGA", 0, 1, Read>,
      Field<"ASIC", 1, 1, Read>,
      Field<"HDLSIM", 2, 1, Read>,
      Field<"BATCHSIM", 3, 1, Read>,
      Field<"GATESIM", 4, 1, Read>,
    ], "Platform register. Allows software to know what environment it is running in during pre-production development. Post-production, the PLATFORM is always ASIC, non-SIM.">,
    Register<"GITREF_RP2350", 0x14, 32, [
      Field<"GITREF_RP2350", 0, 32, Read>,
    ], "Git hash of the chip source. Used to identify chip version.">,
  ];
}

class SYSINFOInstance<string Name, int Base> : PeripheralInstance<Name, Base, SYSINFOPeripheral>;
def SYSINFO : SYSINFOInstance<"SYSINFO", 0x40000000>;

#endif // _PERIPHERALS_SYSINFO_TD
