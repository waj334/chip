#ifndef _PERIPHERALS_RSA_TD
#define _PERIPHERALS_RSA_TD

include "base.td"

def RSAPeripheral : PeripheralType<"RSA", "RSA (Rivest Shamir Adleman) Accelerator"> {
  let accessWidth = 32;
  let registers = [
    RepeatingRegister<"M_MEM", 128, 0x0, 32, [
    ], "Memory M">,
    RepeatingRegister<"Z_MEM", 128, 0x200, 32, [
    ], "Memory Z">,
    RepeatingRegister<"Y_MEM", 128, 0x400, 32, [
    ], "Memory Y">,
    RepeatingRegister<"X_MEM", 128, 0x600, 32, [
    ], "Memory X">,
    Register<"M_PRIME", 0x800, 32, [
      Field<"M_PRIME", 0, 32, ReadWrite, "Stores M'">,
    ], "RSA M' register">,
    Register<"MODE", 0x804, 32, [
      Field<"MODE", 0, 7, ReadWrite, "Stores the RSA length mode">,
    ], "RSA length mode register">,
    Register<"CLEAN", 0x808, 32, [
      Field<"CLEAN", 0, 1, Read, "The content of this bit is 1 when memories complete initialization.">,
    ], "RSA clean register">,
    Register<"MODEXP_START", 0x80c, 32, [
      Field<"MODEXP_START", 0, 1, Write, "Set this bit to 1 to start the modular exponentiation.">,
    ], "Modular exponentiation trigger register.">,
    Register<"MODMULT_START", 0x810, 32, [
      Field<"MODMULT_START", 0, 1, Write, "Set this bit to 1 to start the modular multiplication">,
    ], "Modular multiplication trigger register.">,
    Register<"MULT_START", 0x814, 32, [
      Field<"MULT_START", 0, 1, Write, "Set this bit to 1 to start the multiplicaiton.">,
    ], "Normal multiplication trigger register.">,
    Register<"IDLE", 0x818, 32, [
      Field<"IDLE", 0, 1, Read, "The content of this bit is 1 when the RSA accelerator is idle.">,
    ], "RSA idle register">,
    Register<"CLEAR_INTERRUPT", 0x81c, 32, [
      Field<"CLEAR_INTERRUPT", 0, 1, WriteOneToClear, "set this bit to 1 to clear the RSA interrupt.">,
    ], "RSA interrupt clear register">,
    Register<"CONSTANT_TIME", 0x820, 32, [
      Field<"CONSTANT_TIME", 0, 1, ReadWrite, "Controls the CONSTANT_TIME option. 0: acceleration. 1: no acceleration(by default).">,
    ], "CONSTANT_TIME option control register">,
    Register<"SEARCH_ENABLE", 0x824, 32, [
      Field<"SEARCH_ENABLE", 0, 1, ReadWrite, "Controls the SEARCH option. 0: no acceleration(by default). 1: acceleration.">,
    ], "SEARCH option enable register">,
    Register<"SEARCH_POS", 0x828, 32, [
      Field<"SEARCH_POS", 0, 12, ReadWrite, "This field is used to configure the starting search position when the acceleration option of SEARCH is used.">,
    ], "RSA search position configure register">,
    Register<"INTERRUPT_ENA", 0x82c, 32, [
      Field<"INTERRUPT_ENA", 0, 1, ReadWrite, "Set this bit to 1 to enable the RSA interrupt. This option is enabled by default.">,
    ], "RSA interrupt enable register">,
    Register<"DATE", 0x830, 32, [
      Field<"DATE", 0, 30, ReadWrite, "rsa version information">,
    ], "RSA version control register">,
  ];
}

class RSAInstance<string Name, int Base> : PeripheralInstance<Name, Base, RSAPeripheral>;
def RSA : RSAInstance<"RSA", 0x6003c000>;

#endif // _PERIPHERALS_RSA_TD
