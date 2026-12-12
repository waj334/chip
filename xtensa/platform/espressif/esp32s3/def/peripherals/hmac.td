#ifndef _PERIPHERALS_HMAC_TD
#define _PERIPHERALS_HMAC_TD

include "base.td"

def HMACPeripheral : PeripheralType<"HMAC", "HMAC (Hash-based Message Authentication Code) Accelerator"> {
  let accessWidth = 32;
  let registers = [
    Register<"SET_START", 0x40, 32, [
      Field<"SET_START", 0, 1, WriteOneToSet, "Start hmac operation.">,
    ], "Process control register 0.">,
    Register<"SET_PARA_PURPOSE", 0x44, 32, [
      Field<"PURPOSE_SET", 0, 4, Write, "Set hmac parameter purpose.">,
    ], "Configure purpose.">,
    Register<"SET_PARA_KEY", 0x48, 32, [
      Field<"KEY_SET", 0, 3, Write, "Set hmac parameter key.">,
    ], "Configure key.">,
    Register<"SET_PARA_FINISH", 0x4c, 32, [
      Field<"SET_PARA_END", 0, 1, WriteOneToSet, "Finish hmac configuration.">,
    ], "Finish initial configuration.">,
    Register<"SET_MESSAGE_ONE", 0x50, 32, [
      Field<"SET_TEXT_ONE", 0, 1, WriteOneToSet, "Call SHA to calculate one message block.">,
    ], "Process control register 1.">,
    Register<"SET_MESSAGE_ING", 0x54, 32, [
      Field<"SET_TEXT_ING", 0, 1, WriteOneToSet, "Continue typical hmac.">,
    ], "Process control register 2.">,
    Register<"SET_MESSAGE_END", 0x58, 32, [
      Field<"SET_TEXT_END", 0, 1, WriteOneToSet, "Start hardware padding.">,
    ], "Process control register 3.">,
    Register<"SET_RESULT_FINISH", 0x5c, 32, [
      Field<"SET_RESULT_END", 0, 1, WriteOneToSet, "After read result from upstream, then let hmac back to idle.">,
    ], "Process control register 4.">,
    Register<"SET_INVALIDATE_JTAG", 0x60, 32, [
      Field<"SET_INVALIDATE_JTAG", 0, 1, WriteOneToSet, "Clear result from hmac downstream JTAG.">,
    ], "Invalidate register 0.">,
    Register<"SET_INVALIDATE_DS", 0x64, 32, [
      Field<"SET_INVALIDATE_DS", 0, 1, WriteOneToSet, "Clear result from hmac downstream DS.">,
    ], "Invalidate register 1.">,
    Register<"QUERY_ERROR", 0x68, 32, [
      Field<"QUERY_CHECK", 0, 1, Read, "Hmac configuration state. 0: key are agree with purpose. 1: error">,
    ], "Error register.">,
    Register<"QUERY_BUSY", 0x6c, 32, [
      Field<"BUSY_STATE", 0, 1, Read, "Hmac state. 1'b0: idle. 1'b1: busy">,
    ], "Busy register.">,
    RepeatingRegister<"WR_MESSAGE_MEM", 16, 0x80, 32, [
    ], "Message block memory.">,
    RepeatingRegister<"RD_RESULT_MEM", 8, 0xc0, 32, [
    ], "Result from upstream.">,
    Register<"SET_MESSAGE_PAD", 0xf0, 32, [
      Field<"SET_TEXT_PAD", 0, 1, WriteOneToSet, "Start software padding.">,
    ], "Process control register 5.">,
    Register<"ONE_BLOCK", 0xf4, 32, [
      Field<"SET_ONE_BLOCK", 0, 1, WriteOneToSet, "Don't have to do padding.">,
    ], "Process control register 6.">,
    Register<"SOFT_JTAG_CTRL", 0xf8, 32, [
      Field<"SOFT_JTAG_CTRL", 0, 1, Write, "Turn on JTAG verification.">,
    ], "Jtag register 0.">,
    Register<"WR_JTAG", 0xfc, 32, [
      Field<"WR_JTAG", 0, 32, Write, "32-bit of key to be compared.">,
    ], "Jtag register 1.">,
    Register<"DATE", 0x1fc, 32, [
      Field<"DATE", 0, 28, ReadWrite, "Hmac date information/ hmac version information.">,
    ], "Date register.">,
  ];
}

class HMACInstance<string Name, int Base> : PeripheralInstance<Name, Base, HMACPeripheral>;
def HMAC : HMACInstance<"HMAC", 0x6003e000>;

#endif // _PERIPHERALS_HMAC_TD
