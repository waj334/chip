#ifndef _PERIPHERALS_XBARB2_TD
#define _PERIPHERALS_XBARB2_TD

include "base.td"

def XBARB2Peripheral : PeripheralType<"XBARB2", "Crossbar Switch"> {
  let accessWidth = 32;
  let registers = [
    Register<"SEL0", 0x0, 16, [
      Field<"SEL0", 0, 6, ReadWrite, "Input (XBARB_INn) to be muxed to XBARB_OUT0 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL1", 8, 6, ReadWrite, "Input (XBARB_INn) to be muxed to XBARB_OUT1 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar B Select Register 0">,
    Register<"SEL1", 0x2, 16, [
      Field<"SEL2", 0, 6, ReadWrite, "Input (XBARB_INn) to be muxed to XBARB_OUT2 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL3", 8, 6, ReadWrite, "Input (XBARB_INn) to be muxed to XBARB_OUT3 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar B Select Register 1">,
    Register<"SEL2", 0x4, 16, [
      Field<"SEL4", 0, 6, ReadWrite, "Input (XBARB_INn) to be muxed to XBARB_OUT4 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL5", 8, 6, ReadWrite, "Input (XBARB_INn) to be muxed to XBARB_OUT5 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar B Select Register 2">,
    Register<"SEL3", 0x6, 16, [
      Field<"SEL6", 0, 6, ReadWrite, "Input (XBARB_INn) to be muxed to XBARB_OUT6 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL7", 8, 6, ReadWrite, "Input (XBARB_INn) to be muxed to XBARB_OUT7 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar B Select Register 3">,
    Register<"SEL4", 0x8, 16, [
      Field<"SEL8", 0, 6, ReadWrite, "Input (XBARB_INn) to be muxed to XBARB_OUT8 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL9", 8, 6, ReadWrite, "Input (XBARB_INn) to be muxed to XBARB_OUT9 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar B Select Register 4">,
    Register<"SEL5", 0xa, 16, [
      Field<"SEL10", 0, 6, ReadWrite, "Input (XBARB_INn) to be muxed to XBARB_OUT10 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL11", 8, 6, ReadWrite, "Input (XBARB_INn) to be muxed to XBARB_OUT11 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar B Select Register 5">,
    Register<"SEL6", 0xc, 16, [
      Field<"SEL12", 0, 6, ReadWrite, "Input (XBARB_INn) to be muxed to XBARB_OUT12 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL13", 8, 6, ReadWrite, "Input (XBARB_INn) to be muxed to XBARB_OUT13 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar B Select Register 6">,
    Register<"SEL7", 0xe, 16, [
      Field<"SEL14", 0, 6, ReadWrite, "Input (XBARB_INn) to be muxed to XBARB_OUT14 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL15", 8, 6, ReadWrite, "Input (XBARB_INn) to be muxed to XBARB_OUT15 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar B Select Register 7">,
  ];
}

class XBARB2Instance<string Name, int Base> : PeripheralInstance<Name, Base, XBARB2Peripheral>;
def XBARB2 : XBARB2Instance<"XBARB2", 0x403c0000>;
def XBARB3 : XBARB2Instance<"XBARB3", 0x403c4000>;

#endif // _PERIPHERALS_XBARB2_TD
