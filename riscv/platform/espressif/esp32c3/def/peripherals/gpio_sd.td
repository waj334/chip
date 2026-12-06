#ifndef _PERIPHERALS_GPIO_SD_TD
#define _PERIPHERALS_GPIO_SD_TD

include "base.td"

def GPIO_SDPeripheral : PeripheralType<"GPIO_SD", "Sigma-Delta Modulation"> {
  let accessWidth = 32;
  let registers = [
    RepeatingRegister<"SIGMADELTA", 4, 0x0, 32, [
      Field<"SD0_IN", 0, 8, ReadWrite, "This field is used to configure the duty cycle of sigma delta modulation output.">,
      Field<"SD0_PRESCALE", 8, 8, ReadWrite, "This field is used to set a divider value to divide APB clock.">,
    ], "Duty Cycle Configure Register of SDM%s">,
    Register<"SIGMADELTA_CG", 0x20, 32, [
      Field<"CLK_EN", 31, 1, ReadWrite, "Clock enable bit of configuration registers for sigma delta modulation.">,
    ], "Clock Gating Configure Register">,
    Register<"SIGMADELTA_MISC", 0x24, 32, [
      Field<"FUNCTION_CLK_EN", 30, 1, ReadWrite, "Clock enable bit of sigma delta modulation.">,
      Field<"SPI_SWAP", 31, 1, ReadWrite, "Reserved.">,
    ], "MISC Register">,
    Register<"SIGMADELTA_VERSION", 0x28, 32, [
      Field<"GPIO_SD_DATE", 0, 28, ReadWrite, "Version control register.">,
    ], "Version Control Register">,
  ];
}

class GPIO_SDInstance<string Name, int Base> : PeripheralInstance<Name, Base, GPIO_SDPeripheral>;
def GPIO_SD : GPIO_SDInstance<"GPIO_SD", 0x60004f00>;

#endif // _PERIPHERALS_GPIO_SD_TD
