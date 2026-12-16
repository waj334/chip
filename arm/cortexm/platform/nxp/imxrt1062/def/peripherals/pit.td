#ifndef _PERIPHERALS_PIT_TD
#define _PERIPHERALS_PIT_TD

include "base.td"

def PIT_TIMERPeripheral : PeripheralType<"TIMER", "no description available"> {
  let accessWidth = 32;
  let size = 0x10;
  let registers = [
    Register<"LDVAL", 0x0, 32, [
      Field<"TSV", 0, 32, ReadWrite, "Timer Start Value">,
    ], "Timer Load Value Register">,
    Register<"CVAL", 0x4, 32, [
      Field<"TVL", 0, 32, Read, "Current Timer Value">,
    ], "Current Timer Value Register">,
    Register<"TCTRL", 0x8, 32, [
      Field<"TEN", 0, 1, ReadWrite, "Timer Enable", [
        Enum<"TEN_0", 0, "Timer n is disabled.">,
        Enum<"TEN_1", 1, "Timer n is enabled.">,
      ]>,
      Field<"TIE", 1, 1, ReadWrite, "Timer Interrupt Enable", [
        Enum<"TIE_0", 0, "Interrupt requests from Timer n are disabled.">,
        Enum<"TIE_1", 1, "Interrupt will be requested whenever TIF is set.">,
      ]>,
      Field<"CHN", 2, 1, ReadWrite, "Chain Mode", [
        Enum<"CHN_0", 0, "Timer is not chained.">,
        Enum<"CHN_1", 1, "Timer is chained to previous timer. For example, for Channel 2, if this field is set, Timer 2 is chained to Timer 1.">,
      ]>,
    ], "Timer Control Register">,
    Register<"TFLG", 0xc, 32, [
      Field<"TIF", 0, 1, ReadWriteOneToClear, "Timer Interrupt Flag", [
        Enum<"TIF_0", 0, "Timeout has not yet occurred.">,
        Enum<"TIF_1", 1, "Timeout has occurred.">,
      ]>,
    ], "Timer Flag Register">,
  ];
}

def PITPeripheral : PeripheralType<"PIT", "PIT"> {
  let accessWidth = 32;
  let subgroups = [
    PeripheralSubgroup<"TIMER", 0x100, 4, PIT_TIMERPeripheral, 16>,
  ];
  let registers = [
    Register<"MCR", 0x0, 32, [
      Field<"FRZ", 0, 1, ReadWrite, "Freeze", [
        Enum<"FRZ_0", 0, "Timers continue to run in Debug mode.">,
        Enum<"FRZ_1", 1, "Timers are stopped in Debug mode.">,
      ]>,
      Field<"MDIS", 1, 1, ReadWrite, "Module Disable - (PIT section)", [
        Enum<"MDIS_0", 0, "Clock for standard PIT timers is enabled.">,
        Enum<"MDIS_1", 1, "Clock for standard PIT timers is disabled.">,
      ]>,
    ], "PIT Module Control Register">,
    Register<"LTMR64H", 0xe0, 32, [
      Field<"LTH", 0, 32, Read, "Life Timer value">,
    ], "PIT Upper Lifetime Timer Register">,
    Register<"LTMR64L", 0xe4, 32, [
      Field<"LTL", 0, 32, Read, "Life Timer value">,
    ], "PIT Lower Lifetime Timer Register">,
  ];
}

class PITInstance<string Name, int Base> : PeripheralInstance<Name, Base, PITPeripheral>;
def PIT : PITInstance<"PIT", 0x40084000>;

#endif // _PERIPHERALS_PIT_TD
