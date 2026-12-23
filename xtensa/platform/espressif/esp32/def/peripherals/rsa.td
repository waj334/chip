#ifndef _PERIPHERALS_RSA_TD
#define _PERIPHERALS_RSA_TD

include "base.td"

def RSAPeripheral : PeripheralType<"RSA", "RSA (Rivest Shamir Adleman) Accelerator"> {
  let accessWidth = 32;
  let registers = [
    RepeatingRegister<"M_MEM", 32, 0x0, 32, [], "Represents M">,
    RepeatingRegister<"Z_MEM", 32, 0x200, 32, [], "Represents Z">,
    RepeatingRegister<"Y_MEM", 32, 0x400, 32, [], "Represents Y">,
    RepeatingRegister<"X_MEM", 32, 0x600, 32, [], "Represents X">,
    Register<"M_PRIME", 0x800, 32, [
      Field<"M_PRIME", 0, 8, ReadWrite, "This register contains M’.">,
    ], "">,
    Register<"MODEXP_MODE", 0x804, 32, [
      Field<"MODEXP_MODE", 0, 3, ReadWrite, "This register contains the mode of modular exponentiation.">,
    ], "">,
    Register<"MODEXP_START", 0x808, 32, [
      Field<"MODEXP_START", 0, 1, Write, "Write 1 to start modular exponentiation.">,
    ], "">,
    Register<"MULT_MODE", 0x80c, 32, [
      Field<"MULT_MODE", 0, 4, ReadWrite, "This register contains the mode of modular multiplication and multiplication.">,
    ], "">,
    Register<"MULT_START", 0x810, 32, [
      Field<"MULT_START", 0, 1, Write, "Write 1 to start modular multiplication or multiplication.">,
    ], "">,
    Register<"INTERRUPT", 0x814, 32, [
      Field<"INTERRUPT", 0, 1, ReadWrite, "RSA interrupt status register. Will read 1 once an operation has completed.">,
    ], "">,
    Register<"CLEAN", 0x818, 32, [
      Field<"CLEAN", 0, 1, Read, "This bit will read 1 once the memory initialization is completed.">,
    ], "">,
  ];
}

class RSAInstance<string Name, int Base> : PeripheralInstance<Name, Base, RSAPeripheral>;
def RSA : RSAInstance<"RSA", 0x3ff02000>;

#endif // _PERIPHERALS_RSA_TD
