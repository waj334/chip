#ifndef _PERIPHERALS_FRC_TIMER_TD
#define _PERIPHERALS_FRC_TIMER_TD

include "base.td"

def FRC_TIMERPeripheral : PeripheralType<"FRC_TIMER", "FRC_TIMER Peripheral"> {
  let accessWidth = 32;
  let registers = [
    Register<"TIMER_LOAD", 0x0, 32, [
      Field<"VALUE", 0, 8, ReadWrite>,
    ], "">,
    Register<"TIMER_COUNT", 0x4, 32, [
      Field<"TIMER_COUNT", 0, 8, ReadWrite>,
    ], "">,
    Register<"TIMER_CTRL", 0x8, 32, [
      Field<"TIMER_PRESCALER", 1, 8, ReadWrite>,
    ], "">,
    Register<"TIMER_INT", 0xc, 32, [
      Field<"CLR", 0, 1, ReadWrite>,
    ], "">,
    Register<"TIMER_ALARM", 0x10, 32, [
      Field<"TIMER_ALARM", 0, 8, ReadWrite>,
    ], "">,
  ];
}

class FRC_TIMERInstance<string Name, int Base> : PeripheralInstance<Name, Base, FRC_TIMERPeripheral>;
def FRC_TIMER : FRC_TIMERInstance<"FRC_TIMER", 0x3ff47000>;

#endif // _PERIPHERALS_FRC_TIMER_TD
