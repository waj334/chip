#ifndef _PERIPHERALS_APPROTECT_TD
#define _PERIPHERALS_APPROTECT_TD

include "base.td"

def APPROTECTPeripheral : PeripheralType<"APPROTECT", "Access Port Protection"> {
  let accessWidth = 32;
  let registers = [
    Register<"FORCEPROTECT", 0x550, 32, [
      Field<"FORCEPROTECT", 0, 8, ReadWrite, "Write 0x0 to force enable APPROTECT mechanism", [
        Enum<"Force", 0, "Software force enable APPROTECT mechanism">,
      ]>,
    ], "Software force enable APPROTECT mechanism until next reset.">,
    Register<"DISABLE", 0x558, 32, [
      Field<"DISABLE", 0, 8, ReadWrite, "Software disable APPROTECT mechanism", [
        Enum<"SwDisable", 90, "Software disable APPROTECT mechanism">,
      ]>,
    ], "Software disable APPROTECT mechanism">,
  ];
}

class APPROTECTInstance<string Name, int Base> : PeripheralInstance<Name, Base, APPROTECTPeripheral>;
def APPROTECT : APPROTECTInstance<"APPROTECT", 0x40000000>;

#endif // _PERIPHERALS_APPROTECT_TD
