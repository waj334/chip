#ifndef _PERIPHERALS_CRYPTOCELL_TD
#define _PERIPHERALS_CRYPTOCELL_TD

include "base.td"

def CRYPTOCELLPeripheral : PeripheralType<"CRYPTOCELL", "ARM TrustZone CryptoCell register interface"> {
  let accessWidth = 32;
  let registers = [
    Register<"ENABLE", 0x500, 32, [
      Field<"ENABLE", 0, 1, ReadWrite, "Enable or disable the CRYPTOCELL subsystem", [
        Enum<"Disabled", 0, "CRYPTOCELL subsystem disabled">,
        Enum<"Enabled", 1, "CRYPTOCELL subsystem enabled.">,
      ]>,
    ], "Enable CRYPTOCELL subsystem">,
  ];
}

class CRYPTOCELLInstance<string Name, int Base> : PeripheralInstance<Name, Base, CRYPTOCELLPeripheral>;
def CRYPTOCELL : CRYPTOCELLInstance<"CRYPTOCELL", 0x5002a000>;

#endif // _PERIPHERALS_CRYPTOCELL_TD
