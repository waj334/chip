#ifndef _PERIPHERALS_VIRTUAL_TD
#define _PERIPHERALS_VIRTUAL_TD

include "base.td"

def VIRTUALPeripheral : PeripheralType<"VIRTUAL"> {
  let accessWidth = 32;
  let registers = [
    Register<"DUMMY", 0x0, 32, [
      Field<"DUMMY", 0, 32, Read>,
    ], "Dummy register for schema compliance">,
  ];
}

class VIRTUALInstance<string Name, int Base> : PeripheralInstance<Name, Base, VIRTUALPeripheral>;
def VIRTUAL : VIRTUALInstance<"VIRTUAL", 0x0>;

#endif // _PERIPHERALS_VIRTUAL_TD
