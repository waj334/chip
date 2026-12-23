#ifndef _PERIPHERALS_GPIO_SD_TD
#define _PERIPHERALS_GPIO_SD_TD

include "base.td"

def GPIO_SDPeripheral : PeripheralType<"GPIO_SD", "Sigma-Delta Modulation"> {
  let accessWidth = 32;
  let registers = [
    RepeatingRegister<"SIGMADELTA", 8, 0x0, 32, [
      Field<"SD0_IN", 0, 8, ReadWrite>,
      Field<"SD0_PRESCALE", 8, 8, ReadWrite>,
    ], "">,
    Register<"CG", 0x20, 32, [
      Field<"SD_CLK_EN", 31, 1, ReadWrite>,
    ], "">,
    Register<"MISC", 0x24, 32, [
      Field<"SPI_SWAP", 31, 1, ReadWrite>,
    ], "">,
    Register<"VERSION", 0x28, 32, [
      Field<"SD_DATE", 0, 28, ReadWrite>,
    ], "">,
  ];
}

class GPIO_SDInstance<string Name, int Base> : PeripheralInstance<Name, Base, GPIO_SDPeripheral>;
def GPIO_SD : GPIO_SDInstance<"GPIO_SD", 0x3ff44f00>;

#endif // _PERIPHERALS_GPIO_SD_TD
