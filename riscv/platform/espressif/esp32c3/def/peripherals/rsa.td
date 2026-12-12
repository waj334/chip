#ifndef _PERIPHERALS_RSA_TD
#define _PERIPHERALS_RSA_TD

include "base.td"

def RSAPeripheral : PeripheralType<"RSA", "RSA (Rivest Shamir Adleman) Accelerator"> {
  let accessWidth = 32;
  let registers = [
    RepeatingRegister<"M_MEM", 96, 0x0, 32, [
    ], "The memory that stores M">,
    RepeatingRegister<"Z_MEM", 96, 0x200, 32, [
    ], "The memory that stores Z">,
    RepeatingRegister<"Y_MEM", 96, 0x400, 32, [
    ], "The memory that stores Y">,
    RepeatingRegister<"X_MEM", 96, 0x600, 32, [
    ], "The memory that stores X">,
    Register<"M_PRIME", 0x800, 32, [
      Field<"M_PRIME", 0, 32, ReadWrite, "Those bits stores m'">,
    ], "RSA M_prime register">,
    Register<"MODE", 0x804, 32, [
      Field<"MODE", 0, 7, ReadWrite, "rsa mode (rsa length).">,
    ], "RSA mode register">,
    Register<"QUERY_CLEAN", 0x808, 32, [
      Field<"QUERY_CLEAN", 0, 1, Read, "query clean">,
    ], "RSA query clean register">,
    Register<"SET_START_MODEXP", 0x80c, 32, [
      Field<"SET_START_MODEXP", 0, 1, WriteOneToSet, "start modular exponentiation">,
    ], "RSA modular exponentiation trigger register.">,
    Register<"SET_START_MODMULT", 0x810, 32, [
      Field<"SET_START_MODMULT", 0, 1, WriteOneToSet, "start modular multiplication">,
    ], "RSA modular multiplication trigger register.">,
    Register<"SET_START_MULT", 0x814, 32, [
      Field<"SET_START_MULT", 0, 1, WriteOneToSet, "start multiplicaiton">,
    ], "RSA normal multiplication trigger register.">,
    Register<"QUERY_IDLE", 0x818, 32, [
      Field<"QUERY_IDLE", 0, 1, Read, "query rsa idle. 1'b0: busy, 1'b1: idle">,
    ], "RSA query idle register">,
    Register<"INT_CLR", 0x81c, 32, [
      Field<"CLEAR_INTERRUPT", 0, 1, WriteOneToClear, "set this bit to clear RSA interrupt.">,
    ], "RSA interrupt clear register">,
    Register<"CONSTANT_TIME", 0x820, 32, [
      Field<"CONSTANT_TIME", 0, 1, ReadWrite, "Configure this bit to 0 for acceleration. 0: with acceleration, 1: without acceleration(defalut).">,
    ], "RSA constant time option register">,
    Register<"SEARCH_ENABLE", 0x824, 32, [
      Field<"SEARCH_ENABLE", 0, 1, ReadWrite, "Configure this bit to 1 for acceleration. 1: with acceleration, 0: without acceleration(default). This option should be used together with RSA_SEARCH_POS.">,
    ], "RSA search option">,
    Register<"SEARCH_POS", 0x828, 32, [
      Field<"SEARCH_POS", 0, 12, ReadWrite, "Configure this field to set search position. This field should be used together with RSA_SEARCH_ENABLE. The field is only meaningful when RSA_SEARCH_ENABLE is high.">,
    ], "RSA search position configure register">,
    Register<"INT_ENA", 0x82c, 32, [
      Field<"INT_ENA", 0, 1, ReadWrite, "Set this bit to enable interrupt that occurs when rsa calculation is done. 1'b0: disable, 1'b1: enable(default).">,
    ], "RSA interrupt enable register">,
    Register<"DATE", 0x830, 32, [
      Field<"DATE", 0, 30, ReadWrite, "rsa version information">,
    ], "RSA version control register">,
  ];
}

class RSAInstance<string Name, int Base> : PeripheralInstance<Name, Base, RSAPeripheral>;
def RSA : RSAInstance<"RSA", 0x6003c000>;

#endif // _PERIPHERALS_RSA_TD
