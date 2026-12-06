#ifndef _PERIPHERALS_SYSINFO_TD
#define _PERIPHERALS_SYSINFO_TD

include "base.td"

def SYSINFOPeripheral : PeripheralType<"SYSINFO"> {
  let accessWidth = 32;
  let registers = [
    Register<"CHIP_ID", 0x0, 32, [
      Field<"MANUFACTURER", 0, 12, Read>,
      Field<"PART", 12, 16, Read>,
      Field<"REVISION", 28, 4, Read>,
    ], "JEDEC JEP-106 compliant chip identifier.">,
    Register<"PLATFORM", 0x4, 32, [
      Field<"FPGA", 0, 1, Read>,
      Field<"ASIC", 1, 1, Read>,
    ], "Platform register. Allows software to know what environment it is running in.">,
    Register<"GITREF_RP2040", 0x40, 32, [
      Field<"GITREF_RP2040", 0, 32, Read>,
    ], "Git hash of the chip source. Used to identify chip version.">,
  ];
}

class SYSINFOInstance<string Name, int Base> : PeripheralInstance<Name, Base, SYSINFOPeripheral>;
def SYSINFO : SYSINFOInstance<"SYSINFO", 0x40000000>;

#endif // _PERIPHERALS_SYSINFO_TD
