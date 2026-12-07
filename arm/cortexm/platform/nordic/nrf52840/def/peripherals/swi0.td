#ifndef _PERIPHERALS_SWI0_TD
#define _PERIPHERALS_SWI0_TD

include "base.td"

def SWI0Peripheral : PeripheralType<"SWI0", "Software interrupt 0"> {
  let accessWidth = 32;
  let registers = [
    Register<"UNUSED", 0x0, 32, [
    ], "Unused.">,
  ];
}

class SWI0Instance<string Name, int Base> : PeripheralInstance<Name, Base, SWI0Peripheral>;
def SWI0 : SWI0Instance<"SWI0", 0x40014000>;
def SWI1 : SWI0Instance<"SWI1", 0x40015000>;
def SWI2 : SWI0Instance<"SWI2", 0x40016000>;
def SWI3 : SWI0Instance<"SWI3", 0x40017000>;
def SWI4 : SWI0Instance<"SWI4", 0x40018000>;
def SWI5 : SWI0Instance<"SWI5", 0x40019000>;

#endif // _PERIPHERALS_SWI0_TD
