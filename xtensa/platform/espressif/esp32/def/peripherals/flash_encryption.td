#ifndef _PERIPHERALS_FLASH_ENCRYPTION_TD
#define _PERIPHERALS_FLASH_ENCRYPTION_TD

include "base.td"

def FLASH_ENCRYPTIONPeripheral : PeripheralType<"FLASH_ENCRYPTION", "FLASH_ENCRYPTION Peripheral"> {
  let accessWidth = 32;
  let registers = [
    RepeatingRegister<"BUFFER", 8, 0x0, 32, [
      Field<"BUFFER", 0, 8, Write, "Data buffers for encryption.">,
    ], "">,
    Register<"START", 0x20, 32, [
      Field<"FLASH_START", 0, 8, Write, "Set this bit to start encryption operation on data buffer.">,
    ], "">,
    Register<"ADDRESS", 0x24, 32, [
      Field<"ADDRESS", 0, 8, Write, "The physical address on the off-chip flash must be 8-word boundary aligned.">,
    ], "">,
    Register<"DONE", 0x28, 32, [
      Field<"FLASH_DONE", 0, 1, Read, "Set this bit when encryption operation is complete.">,
    ], "">,
  ];
}

class FLASH_ENCRYPTIONInstance<string Name, int Base> : PeripheralInstance<Name, Base, FLASH_ENCRYPTIONPeripheral>;
def FLASH_ENCRYPTION : FLASH_ENCRYPTIONInstance<"FLASH_ENCRYPTION", 0x3ff46000>;

#endif // _PERIPHERALS_FLASH_ENCRYPTION_TD
