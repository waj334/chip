#ifndef _PERIPHERALS_NRX_TD
#define _PERIPHERALS_NRX_TD

include "base.td"

def NRXPeripheral : PeripheralType<"NRX", "NRX Peripheral"> {
  let accessWidth = 32;
  let registers = [
    Register<"NRXPD_CTRL", 0xd4, 32, [
      Field<"DEMAP_FORCE_PD", 0, 1, ReadWrite>,
      Field<"DEMAP_FORCE_PU", 1, 1, ReadWrite>,
      Field<"VIT_FORCE_PD", 2, 1, ReadWrite>,
      Field<"VIT_FORCE_PU", 3, 1, ReadWrite>,
      Field<"RX_ROT_FORCE_PD", 4, 1, ReadWrite>,
      Field<"RX_ROT_FORCE_PU", 5, 1, ReadWrite>,
      Field<"CHAN_EST_FORCE_PD", 6, 1, ReadWrite>,
      Field<"CHAN_EST_FORCE_PU", 7, 1, ReadWrite>,
    ], "WiFi RX control register">,
  ];
}

class NRXInstance<string Name, int Base> : PeripheralInstance<Name, Base, NRXPeripheral>;
def NRX : NRXInstance<"NRX", 0x3ff5cc00>;

#endif // _PERIPHERALS_NRX_TD
