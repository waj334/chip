#ifndef _PERIPHERALS_EWM_TD
#define _PERIPHERALS_EWM_TD

include "base.td"

def EWMPeripheral : PeripheralType<"EWM", "EWM"> {
  let accessWidth = 32;
  let registers = [
    Register<"CTRL", 0x0, 8, [
      Field<"EWMEN", 0, 1, ReadWrite, "EWM enable.">,
      Field<"ASSIN", 1, 1, ReadWrite, "EWM_in's Assertion State Select.">,
      Field<"INEN", 2, 1, ReadWrite, "Input Enable.">,
      Field<"INTEN", 3, 1, ReadWrite, "Interrupt Enable.">,
    ], "Control Register">,
    Register<"SERV", 0x1, 8, [
      Field<"SERVICE", 0, 8, ReadWrite, "SERVICE">,
    ], "Service Register">,
    Register<"CMPL", 0x2, 8, [
      Field<"COMPAREL", 0, 8, ReadWrite, "COMPAREL">,
    ], "Compare Low Register">,
    Register<"CMPH", 0x3, 8, [
      Field<"COMPAREH", 0, 8, ReadWrite, "COMPAREH">,
    ], "Compare High Register">,
    Register<"CLKCTRL", 0x4, 8, [
      Field<"CLKSEL", 0, 2, ReadWrite, "CLKSEL">,
    ], "Clock Control Register">,
    Register<"CLKPRESCALER", 0x5, 8, [
      Field<"CLK_DIV", 0, 8, ReadWrite, "CLK_DIV">,
    ], "Clock Prescaler Register">,
  ];
}

class EWMInstance<string Name, int Base> : PeripheralInstance<Name, Base, EWMPeripheral>;
def EWM : EWMInstance<"EWM", 0x400b4000>;

#endif // _PERIPHERALS_EWM_TD
