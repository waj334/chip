#ifndef _PERIPHERALS_DS_TD
#define _PERIPHERALS_DS_TD

include "base.td"

def DSPeripheral : PeripheralType<"DS", "Digital Signature"> {
  let accessWidth = 32;
  let registers = [
    RepeatingRegister<"Y_MEM", 128, 0x0, 32, [
    ], "memory that stores Y">,
    RepeatingRegister<"M_MEM", 128, 0x200, 32, [
    ], "memory that stores M">,
    RepeatingRegister<"RB_MEM", 128, 0x400, 32, [
    ], "memory that stores Rb">,
    RepeatingRegister<"BOX_MEM", 12, 0x600, 32, [
    ], "memory that stores BOX">,
    RepeatingRegister<"X_MEM", 128, 0x800, 32, [
    ], "memory that stores X">,
    RepeatingRegister<"Z_MEM", 128, 0xa00, 32, [
    ], "memory that stores Z">,
    Register<"SET_START", 0xe00, 32, [
      Field<"SET_START", 0, 1, WriteOneToSet, "set this bit to start DS operation.">,
    ], "DS start control register">,
    Register<"SET_CONTINUE", 0xe04, 32, [
      Field<"SET_CONTINUE", 0, 1, WriteOneToSet, "set this bit to continue DS operation.">,
    ], "DS continue control register">,
    Register<"SET_FINISH", 0xe08, 32, [
      Field<"SET_FINISH", 0, 1, WriteOneToSet, "Set this bit to finish DS process.">,
    ], "DS finish control register">,
    Register<"QUERY_BUSY", 0xe0c, 32, [
      Field<"QUERY_BUSY", 0, 1, Read, "digital signature state. 1'b0: idle, 1'b1: busy">,
    ], "DS query busy register">,
    Register<"QUERY_KEY_WRONG", 0xe10, 32, [
      Field<"QUERY_KEY_WRONG", 0, 4, Read, "digital signature key wrong counter">,
    ], "DS query key-wrong counter register">,
    Register<"QUERY_CHECK", 0xe14, 32, [
      Field<"MD_ERROR", 0, 1, Read, "MD checkout result. 1'b0: MD check pass, 1'b1: MD check fail">,
      Field<"PADDING_BAD", 1, 1, Read, "padding checkout result. 1'b0: a good padding, 1'b1: a bad padding">,
    ], "DS query check result register">,
    Register<"DATE", 0xe20, 32, [
      Field<"DATE", 0, 30, ReadWrite, "ds version information">,
    ], "DS version control register">,
  ];
}

class DSInstance<string Name, int Base> : PeripheralInstance<Name, Base, DSPeripheral>;
def DS : DSInstance<"DS", 0x6003d000>;

#endif // _PERIPHERALS_DS_TD
