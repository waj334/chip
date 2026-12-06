#ifndef _PERIPHERALS_BB_TD
#define _PERIPHERALS_BB_TD

include "base.td"

def BBPeripheral : PeripheralType<"BB", "BB Peripheral"> {
  let accessWidth = 32;
  let registers = [
    Register<"BBPD_CTRL", 0x54, 32, [
      Field<"DC_EST_FORCE_PD", 0, 1, ReadWrite>,
      Field<"DC_EST_FORCE_PU", 1, 1, ReadWrite>,
      Field<"FFT_FORCE_PD", 2, 1, ReadWrite>,
      Field<"FFT_FORCE_PU", 3, 1, ReadWrite>,
    ], "Baseband control register">,
  ];
}

class BBInstance<string Name, int Base> : PeripheralInstance<Name, Base, BBPeripheral>;
def BB : BBInstance<"BB", 0x6001d000>;

#endif // _PERIPHERALS_BB_TD
