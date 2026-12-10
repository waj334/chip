#ifndef _PERIPHERALS_RNG_TD
#define _PERIPHERALS_RNG_TD

include "base.td"

def RNGPeripheral : PeripheralType<"RNG", "Hardware Random Number Generator"> {
  let accessWidth = 32;
  let registers = [
    Register<"DATA", 0x110, 32, [
    ], "Random number data">,
  ];
}

class RNGInstance<string Name, int Base> : PeripheralInstance<Name, Base, RNGPeripheral>;
def RNG : RNGInstance<"RNG", 0x60034f6c>;

#endif // _PERIPHERALS_RNG_TD
