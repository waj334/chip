#ifndef _PERIPHERALS_TBMAN_TD
#define _PERIPHERALS_TBMAN_TD

include "base.td"

def TBMANPeripheral : PeripheralType<"TBMAN", "Testbench manager. Allows the programmer to know what platform their software is running on."> {
  let accessWidth = 32;
  let registers = [
    Register<"PLATFORM", 0x0, 32, [
      Field<"ASIC", 0, 1, Read, "Indicates the platform is an ASIC">,
      Field<"FPGA", 1, 1, Read, "Indicates the platform is an FPGA">,
      Field<"HDLSIM", 2, 1, Read, "Indicates the platform is a simulation">,
    ], "Indicates the type of platform in use">,
  ];
}

class TBMANInstance<string Name, int Base> : PeripheralInstance<Name, Base, TBMANPeripheral>;
def TBMAN : TBMANInstance<"TBMAN", 0x40160000>;

#endif // _PERIPHERALS_TBMAN_TD
