#ifndef _PERIPHERALS_DS_TD
#define _PERIPHERALS_DS_TD

include "base.td"

def DSPeripheral : PeripheralType<"DS", "Digital Signature"> {
  let accessWidth = 32;
  let registers = [
    RepeatingRegister<"C_MEM", 396, 0x0, 32, [
    ], "memory C">,
    RepeatingRegister<"IV", 4, 0x630, 32, [
      Field<"IV", 0, 32, Write, "IV block data.">,
    ], "IV block data.">,
    RepeatingRegister<"X_MEM", 128, 0x800, 32, [
    ], "memory X">,
    RepeatingRegister<"Z_MEM", 128, 0xa00, 32, [
    ], "memory Z">,
    Register<"SET_START", 0xe00, 32, [
      Field<"SET_START", 0, 1, Write, "Write 1 to this register to activate the DS peripheral.">,
    ], "Activates the DS peripheral">,
    Register<"SET_ME", 0xe04, 32, [
      Field<"SET_ME", 0, 1, Write, "Write 1 to this register to start DS operation.">,
    ], "Starts DS operation">,
    Register<"SET_FINISH", 0xe08, 32, [
      Field<"SET_FINISH", 0, 1, Write, "Write 1 to this register to end DS operation.">,
    ], "Ends DS operation">,
    Register<"QUERY_BUSY", 0xe0c, 32, [
      Field<"QUERY_BUSY", 0, 1, Read, "1: The DS peripheral is busy. 0: The DS peripheral is idle.">,
    ], "Status of the DS">,
    Register<"QUERY_KEY_WRONG", 0xe10, 32, [
      Field<"QUERY_KEY_WRONG", 0, 4, Read, "1-15: HMAC was activated, but the DS peripheral did not successfully receive the DS_KEY value from the HMAC peripheral. The biggest value is 15. 0: HMAC is not activated.">,
    ], "Checks the reason why DS_KEY is not ready.">,
    Register<"QUERY_CHECK", 0xe14, 32, [
      Field<"MD_ERROR", 0, 1, Read, "1: MD check fails. 0: MD check passes.">,
      Field<"PADDING_BAD", 1, 1, Read, "1: The padding check fails. 0: The padding check passes.">,
    ], "Queries DS check result">,
    Register<"DATE", 0xe20, 32, [
      Field<"DATE", 0, 30, ReadWrite, "Version control register.">,
    ], "Version control register">,
  ];
}

class DSInstance<string Name, int Base> : PeripheralInstance<Name, Base, DSPeripheral>;
def DS : DSInstance<"DS", 0x6003d000>;

#endif // _PERIPHERALS_DS_TD
