#ifndef _PERIPHERALS_HMAC_TD
#define _PERIPHERALS_HMAC_TD

include "base.td"

def HMACPeripheral : PeripheralType<"HMAC", "HMAC (Hash-based Message Authentication Code) Accelerator"> {
  let accessWidth = 32;
  let registers = [
    Register<"SET_START", 0x40, 32, [
      Field<"SET_START", 0, 1, Write, "Set this bit to enable HMAC.">,
    ], "HMAC start control register">,
    Register<"SET_PARA_PURPOSE", 0x44, 32, [
      Field<"PURPOSE_SET", 0, 4, Write, "Set hmac purpose.">,
    ], "HMAC parameter configuration register">,
    Register<"SET_PARA_KEY", 0x48, 32, [
      Field<"KEY_SET", 0, 3, Write, "Select hmac key.">,
    ], "HMAC key configuration register">,
    Register<"SET_PARA_FINISH", 0x4c, 32, [
      Field<"SET_PARA_END", 0, 1, Write, "Set this bit to finish HMAC configuration.">,
    ], "HMAC configuration completion register">,
    Register<"SET_MESSAGE_ONE", 0x50, 32, [
      Field<"SET_TEXT_ONE", 0, 1, Write, "Call SHA to calculate one message block.">,
    ], "HMAC one message control register">,
    Register<"SET_MESSAGE_ING", 0x54, 32, [
      Field<"SET_TEXT_ING", 0, 1, Write, "Set this bit to show there are still some message blocks to be processed.">,
    ], "HMAC message continue register">,
    Register<"SET_MESSAGE_END", 0x58, 32, [
      Field<"SET_TEXT_END", 0, 1, Write, "Set this bit to start hardware padding.">,
    ], "HMAC message end register">,
    Register<"SET_RESULT_FINISH", 0x5c, 32, [
      Field<"SET_RESULT_END", 0, 1, Write, "Set this bit to end upstream and clear the calculation result.">,
    ], "HMAC read result completion register">,
    Register<"SET_INVALIDATE_JTAG", 0x60, 32, [
      Field<"SET_INVALIDATE_JTAG", 0, 1, Write, "Set this bit to clear calculation results in JTAG re-enable function under downstream mode.">,
    ], "Invalidate JTAG result register">,
    Register<"SET_INVALIDATE_DS", 0x64, 32, [
      Field<"SET_INVALIDATE_DS", 0, 1, Write, "Set this bit to clear calculation results in DS function under downstream mode.">,
    ], "Invalidate digital signature result register">,
    Register<"QUERY_ERROR", 0x68, 32, [
      Field<"QUERY_CHECK", 0, 1, Read, "Hmac error status. 0: hmac key and purpose match. 1: error.">,
    ], "The matching result between key and purpose user configured">,
    Register<"QUERY_BUSY", 0x6c, 32, [
      Field<"BUSY_STATE", 0, 1, Read, "The state of Hmac. 1'b0: idle. 1'b1: busy.">,
    ], "The busy state of HMAC module">,
    RepeatingRegister<"WR_MESSAGE", 16, 0x80, 32, [
      Field<"WDATA", 0, 32, Write, "Store the %sth 32-bit of message.">,
    ], "Message register %s">,
    RepeatingRegister<"RD_RESULT", 8, 0xc0, 32, [
      Field<"RDATA", 0, 32, Read, "Read the %sth 32-bit of hash result.">,
    ], "Hash result register %s">,
    Register<"SET_MESSAGE_PAD", 0xf0, 32, [
      Field<"SET_TEXT_PAD", 0, 1, Write, "Set this bit to let software do padding job.">,
    ], "Software padding register">,
    Register<"ONE_BLOCK", 0xf4, 32, [
      Field<"SET_ONE_BLOCK", 0, 1, Write, "Set this bit to show no padding is required.">,
    ], "One block message register.">,
    Register<"DATE", 0xf8, 32, [
      Field<"DATE", 0, 30, ReadWrite, "Version control register.">,
    ], "Version control register">,
  ];
}

class HMACInstance<string Name, int Base> : PeripheralInstance<Name, Base, HMACPeripheral>;
def HMAC : HMACInstance<"HMAC", 0x6003e000>;

#endif // _PERIPHERALS_HMAC_TD
