#ifndef _PERIPHERALS_SHA_TD
#define _PERIPHERALS_SHA_TD

include "base.td"

def SHAPeripheral : PeripheralType<"SHA", "SHA (Secure Hash Algorithm) Accelerator"> {
  let accessWidth = 32;
  let registers = [
    RepeatingRegister<"TEXT", 32, 0x0, 32, [
      Field<"TEXT", 0, 32, ReadWrite, "SHA Message block and hash result register.">,
    ], "">,
    Register<"SHA1_START", 0x80, 32, [
      Field<"SHA1_START", 0, 1, Write, "Write 1 to start an SHA-1 operation on the first message block.">,
    ], "">,
    Register<"SHA1_CONTINUE", 0x84, 32, [
      Field<"SHA1_CONTINUE", 0, 1, Write, "Write 1 to continue the SHA-1 operation with subsequent blocks.">,
    ], "">,
    Register<"SHA1_LOAD", 0x88, 32, [
      Field<"SHA1_LOAD", 0, 1, Write, "Write 1 to finish the SHA-1 operation to calculate the final message hash.">,
    ], "">,
    Register<"SHA1_BUSY", 0x8c, 32, [
      Field<"SHA1_BUSY", 0, 1, Read, "SHA-1 operation status: 1 if the SHA accelerator is processing data, 0 if it is idle.">,
    ], "">,
    Register<"SHA256_START", 0x90, 32, [
      Field<"SHA256_START", 0, 1, Write, "Write 1 to start an SHA-256 operation on the first message block.">,
    ], "">,
    Register<"SHA256_CONTINUE", 0x94, 32, [
      Field<"SHA256_CONTINUE", 0, 1, Write, "Write 1 to continue the SHA-256 operation with subsequent blocks.">,
    ], "">,
    Register<"SHA256_LOAD", 0x98, 32, [
      Field<"SHA256_LOAD", 0, 1, Write, "Write 1 to finish the SHA-256 operation to calculate the final message hash.">,
    ], "">,
    Register<"SHA256_BUSY", 0x9c, 32, [
      Field<"SHA256_BUSY", 0, 1, Read, "SHA-256 operation status: 1 if the SHA accelerator is processing data, 0 if it is idle.">,
    ], "">,
    Register<"SHA384_START", 0xa0, 32, [
      Field<"SHA384_START", 0, 1, Write, "Write 1 to start an SHA-384 operation on the first message block.">,
    ], "">,
    Register<"SHA384_CONTINUE", 0xa4, 32, [
      Field<"SHA384_CONTINUE", 0, 1, Write, "Write 1 to continue the SHA-384 operation with subsequent blocks.">,
    ], "">,
    Register<"SHA384_LOAD", 0xa8, 32, [
      Field<"SHA384_LOAD", 0, 1, Write, "Write 1 to finish the SHA-384 operation to calculate the final message hash.">,
    ], "">,
    Register<"SHA384_BUSY", 0xac, 32, [
      Field<"SHA384_BUSY", 0, 1, Read, "SHA-384 operation status: 1 if the SHA accelerator is processing data, 0 if it is idle.">,
    ], "">,
    Register<"SHA512_START", 0xb0, 32, [
      Field<"SHA512_START", 0, 1, Write, "Write 1 to start an SHA-512 operation on the first message block.">,
    ], "">,
    Register<"SHA512_CONTINUE", 0xb4, 32, [
      Field<"SHA512_CONTINUE", 0, 1, Write, "Write 1 to continue the SHA-512 operation with subsequent blocks.">,
    ], "">,
    Register<"SHA512_LOAD", 0xb8, 32, [
      Field<"SHA512_LOAD", 0, 1, Write, "Write 1 to finish the SHA-512 operation to calculate the final message hash.">,
    ], "">,
    Register<"SHA512_BUSY", 0xbc, 32, [
      Field<"SHA512_BUSY", 0, 1, Read, "SHA-512 operation status: 1 if the SHA accelerator is processing data, 0 if it is idle.">,
    ], "">,
  ];
}

class SHAInstance<string Name, int Base> : PeripheralInstance<Name, Base, SHAPeripheral>;
def SHA : SHAInstance<"SHA", 0x3ff03000>;

#endif // _PERIPHERALS_SHA_TD
