#ifndef _PERIPHERALS_AES_TD
#define _PERIPHERALS_AES_TD

include "base.td"

def AESPeripheral : PeripheralType<"AES", "AES (Advanced Encryption Standard) Accelerator"> {
  let accessWidth = 32;
  let registers = [
    Register<"START", 0x0, 32, [
      Field<"START", 0, 1, Write, "Write 1 to start the AES operation.">,
    ], "">,
    Register<"IDLE", 0x4, 32, [
      Field<"IDLE", 0, 1, Read, "AES Idle register. Reads ’zero’ while the AES Accelerator is busy processing; reads ’one’ otherwise.">,
    ], "">,
    Register<"MODE", 0x8, 32, [
      Field<"MODE", 0, 8, ReadWrite, "Selects the AES accelerator mode of operation. See Table 22-1 for details.">,
    ], "">,
    RepeatingRegister<"KEY", 8, 0x10, 32, [
      Field<"KEY", 0, 8, ReadWrite, "AES key material register.">,
    ], "">,
    RepeatingRegister<"TEXT", 4, 0x30, 32, [
      Field<"TEXT", 0, 8, ReadWrite, "Plaintext and ciphertext register.">,
    ], "">,
    Register<"ENDIAN", 0x40, 32, [
      Field<"ENDIAN", 0, 2, ReadWrite, "Endianness selection register. See Table 22-2 for details.">,
    ], "">,
  ];
}

class AESInstance<string Name, int Base> : PeripheralInstance<Name, Base, AESPeripheral>;
def AES : AESInstance<"AES", 0x3ff01000>;

#endif // _PERIPHERALS_AES_TD
