#ifndef _PERIPHERALS_XBARA1_TD
#define _PERIPHERALS_XBARA1_TD

include "base.td"

def XBARA1Peripheral : PeripheralType<"XBARA1", "Crossbar Switch"> {
  let accessWidth = 32;
  let registers = [
    Register<"SEL0", 0x0, 16, [
      Field<"SEL0", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT0 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL1", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT1 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 0">,
    Register<"SEL1", 0x2, 16, [
      Field<"SEL2", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT2 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL3", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT3 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 1">,
    Register<"SEL2", 0x4, 16, [
      Field<"SEL4", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT4 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL5", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT5 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 2">,
    Register<"SEL3", 0x6, 16, [
      Field<"SEL6", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT6 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL7", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT7 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 3">,
    Register<"SEL4", 0x8, 16, [
      Field<"SEL8", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT8 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL9", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT9 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 4">,
    Register<"SEL5", 0xa, 16, [
      Field<"SEL10", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT10 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL11", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT11 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 5">,
    Register<"SEL6", 0xc, 16, [
      Field<"SEL12", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT12 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL13", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT13 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 6">,
    Register<"SEL7", 0xe, 16, [
      Field<"SEL14", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT14 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL15", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT15 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 7">,
    Register<"SEL8", 0x10, 16, [
      Field<"SEL16", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT16 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL17", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT17 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 8">,
    Register<"SEL9", 0x12, 16, [
      Field<"SEL18", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT18 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL19", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT19 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 9">,
    Register<"SEL10", 0x14, 16, [
      Field<"SEL20", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT20 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL21", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT21 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 10">,
    Register<"SEL11", 0x16, 16, [
      Field<"SEL22", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT22 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL23", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT23 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 11">,
    Register<"SEL12", 0x18, 16, [
      Field<"SEL24", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT24 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL25", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT25 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 12">,
    Register<"SEL13", 0x1a, 16, [
      Field<"SEL26", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT26 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL27", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT27 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 13">,
    Register<"SEL14", 0x1c, 16, [
      Field<"SEL28", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT28 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL29", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT29 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 14">,
    Register<"SEL15", 0x1e, 16, [
      Field<"SEL30", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT30 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL31", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT31 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 15">,
    Register<"SEL16", 0x20, 16, [
      Field<"SEL32", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT32 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL33", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT33 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 16">,
    Register<"SEL17", 0x22, 16, [
      Field<"SEL34", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT34 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL35", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT35 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 17">,
    Register<"SEL18", 0x24, 16, [
      Field<"SEL36", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT36 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL37", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT37 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 18">,
    Register<"SEL19", 0x26, 16, [
      Field<"SEL38", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT38 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL39", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT39 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 19">,
    Register<"SEL20", 0x28, 16, [
      Field<"SEL40", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT40 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL41", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT41 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 20">,
    Register<"SEL21", 0x2a, 16, [
      Field<"SEL42", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT42 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL43", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT43 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 21">,
    Register<"SEL22", 0x2c, 16, [
      Field<"SEL44", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT44 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL45", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT45 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 22">,
    Register<"SEL23", 0x2e, 16, [
      Field<"SEL46", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT46 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL47", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT47 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 23">,
    Register<"SEL24", 0x30, 16, [
      Field<"SEL48", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT48 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL49", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT49 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 24">,
    Register<"SEL25", 0x32, 16, [
      Field<"SEL50", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT50 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL51", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT51 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 25">,
    Register<"SEL26", 0x34, 16, [
      Field<"SEL52", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT52 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL53", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT53 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 26">,
    Register<"SEL27", 0x36, 16, [
      Field<"SEL54", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT54 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL55", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT55 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 27">,
    Register<"SEL28", 0x38, 16, [
      Field<"SEL56", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT56 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL57", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT57 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 28">,
    Register<"SEL29", 0x3a, 16, [
      Field<"SEL58", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT58 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL59", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT59 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 29">,
    Register<"SEL30", 0x3c, 16, [
      Field<"SEL60", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT60 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL61", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT61 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 30">,
    Register<"SEL31", 0x3e, 16, [
      Field<"SEL62", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT62 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL63", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT63 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 31">,
    Register<"SEL32", 0x40, 16, [
      Field<"SEL64", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT64 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL65", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT65 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 32">,
    Register<"SEL33", 0x42, 16, [
      Field<"SEL66", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT66 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL67", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT67 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 33">,
    Register<"SEL34", 0x44, 16, [
      Field<"SEL68", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT68 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL69", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT69 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 34">,
    Register<"SEL35", 0x46, 16, [
      Field<"SEL70", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT70 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL71", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT71 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 35">,
    Register<"SEL36", 0x48, 16, [
      Field<"SEL72", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT72 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL73", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT73 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 36">,
    Register<"SEL37", 0x4a, 16, [
      Field<"SEL74", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT74 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL75", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT75 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 37">,
    Register<"SEL38", 0x4c, 16, [
      Field<"SEL76", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT76 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL77", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT77 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 38">,
    Register<"SEL39", 0x4e, 16, [
      Field<"SEL78", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT78 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL79", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT79 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 39">,
    Register<"SEL40", 0x50, 16, [
      Field<"SEL80", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT80 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL81", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT81 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 40">,
    Register<"SEL41", 0x52, 16, [
      Field<"SEL82", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT82 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL83", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT83 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 41">,
    Register<"SEL42", 0x54, 16, [
      Field<"SEL84", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT84 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL85", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT85 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 42">,
    Register<"SEL43", 0x56, 16, [
      Field<"SEL86", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT86 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL87", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT87 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 43">,
    Register<"SEL44", 0x58, 16, [
      Field<"SEL88", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT88 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL89", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT89 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 44">,
    Register<"SEL45", 0x5a, 16, [
      Field<"SEL90", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT90 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL91", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT91 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 45">,
    Register<"SEL46", 0x5c, 16, [
      Field<"SEL92", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT92 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL93", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT93 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 46">,
    Register<"SEL47", 0x5e, 16, [
      Field<"SEL94", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT94 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL95", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT95 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 47">,
    Register<"SEL48", 0x60, 16, [
      Field<"SEL96", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT96 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL97", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT97 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 48">,
    Register<"SEL49", 0x62, 16, [
      Field<"SEL98", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT98 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL99", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT99 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 49">,
    Register<"SEL50", 0x64, 16, [
      Field<"SEL100", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT100 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL101", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT101 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 50">,
    Register<"SEL51", 0x66, 16, [
      Field<"SEL102", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT102 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL103", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT103 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 51">,
    Register<"SEL52", 0x68, 16, [
      Field<"SEL104", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT104 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL105", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT105 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 52">,
    Register<"SEL53", 0x6a, 16, [
      Field<"SEL106", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT106 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL107", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT107 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 53">,
    Register<"SEL54", 0x6c, 16, [
      Field<"SEL108", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT108 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL109", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT109 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 54">,
    Register<"SEL55", 0x6e, 16, [
      Field<"SEL110", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT110 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL111", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT111 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 55">,
    Register<"SEL56", 0x70, 16, [
      Field<"SEL112", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT112 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL113", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT113 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 56">,
    Register<"SEL57", 0x72, 16, [
      Field<"SEL114", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT114 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL115", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT115 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 57">,
    Register<"SEL58", 0x74, 16, [
      Field<"SEL116", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT116 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL117", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT117 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 58">,
    Register<"SEL59", 0x76, 16, [
      Field<"SEL118", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT118 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL119", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT119 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 59">,
    Register<"SEL60", 0x78, 16, [
      Field<"SEL120", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT120 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL121", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT121 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 60">,
    Register<"SEL61", 0x7a, 16, [
      Field<"SEL122", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT122 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL123", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT123 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 61">,
    Register<"SEL62", 0x7c, 16, [
      Field<"SEL124", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT124 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL125", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT125 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 62">,
    Register<"SEL63", 0x7e, 16, [
      Field<"SEL126", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT126 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL127", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT127 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 63">,
    Register<"SEL64", 0x80, 16, [
      Field<"SEL128", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT128 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL129", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT129 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 64">,
    Register<"SEL65", 0x82, 16, [
      Field<"SEL130", 0, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT130 (refer to Functional Description section for input/output assignment)">,
      Field<"SEL131", 8, 7, ReadWrite, "Input (XBARA_INn) to be muxed to XBARA_OUT131 (refer to Functional Description section for input/output assignment)">,
    ], "Crossbar A Select Register 65">,
    Register<"CTRL0", 0x84, 16, [
      Field<"DEN0", 0, 1, ReadWrite, "DMA Enable for XBAR_OUT0", [
        Enum<"DEN0_0", 0, "DMA disabled">,
        Enum<"DEN0_1", 1, "DMA enabled">,
      ]>,
      Field<"IEN0", 1, 1, ReadWrite, "Interrupt Enable for XBAR_OUT0", [
        Enum<"IEN0_0", 0, "Interrupt disabled">,
        Enum<"IEN0_1", 1, "Interrupt enabled">,
      ]>,
      Field<"EDGE0", 2, 2, ReadWrite, "Active edge for edge detection on XBAR_OUT0", [
        Enum<"EDGE0_0", 0, "STS0 never asserts">,
        Enum<"EDGE0_1", 1, "STS0 asserts on rising edges of XBAR_OUT0">,
        Enum<"EDGE0_2", 2, "STS0 asserts on falling edges of XBAR_OUT0">,
        Enum<"EDGE0_3", 3, "STS0 asserts on rising and falling edges of XBAR_OUT0">,
      ]>,
      Field<"STS0", 4, 1, ReadWriteOneToClear, "Edge detection status for XBAR_OUT0", [
        Enum<"STS0_0", 0, "Active edge not yet detected on XBAR_OUT0">,
        Enum<"STS0_1", 1, "Active edge detected on XBAR_OUT0">,
      ]>,
      Field<"DEN1", 8, 1, ReadWrite, "DMA Enable for XBAR_OUT1", [
        Enum<"DEN1_0", 0, "DMA disabled">,
        Enum<"DEN1_1", 1, "DMA enabled">,
      ]>,
      Field<"IEN1", 9, 1, ReadWrite, "Interrupt Enable for XBAR_OUT1", [
        Enum<"IEN1_0", 0, "Interrupt disabled">,
        Enum<"IEN1_1", 1, "Interrupt enabled">,
      ]>,
      Field<"EDGE1", 10, 2, ReadWrite, "Active edge for edge detection on XBAR_OUT1", [
        Enum<"EDGE1_0", 0, "STS1 never asserts">,
        Enum<"EDGE1_1", 1, "STS1 asserts on rising edges of XBAR_OUT1">,
        Enum<"EDGE1_2", 2, "STS1 asserts on falling edges of XBAR_OUT1">,
        Enum<"EDGE1_3", 3, "STS1 asserts on rising and falling edges of XBAR_OUT1">,
      ]>,
      Field<"STS1", 12, 1, ReadWriteOneToClear, "Edge detection status for XBAR_OUT1", [
        Enum<"STS1_0", 0, "Active edge not yet detected on XBAR_OUT1">,
        Enum<"STS1_1", 1, "Active edge detected on XBAR_OUT1">,
      ]>,
    ], "Crossbar A Control Register 0">,
    Register<"CTRL1", 0x86, 16, [
      Field<"DEN2", 0, 1, ReadWrite, "DMA Enable for XBAR_OUT2", [
        Enum<"DEN2_0", 0, "DMA disabled">,
        Enum<"DEN2_1", 1, "DMA enabled">,
      ]>,
      Field<"IEN2", 1, 1, ReadWrite, "Interrupt Enable for XBAR_OUT2", [
        Enum<"IEN2_0", 0, "Interrupt disabled">,
        Enum<"IEN2_1", 1, "Interrupt enabled">,
      ]>,
      Field<"EDGE2", 2, 2, ReadWrite, "Active edge for edge detection on XBAR_OUT2", [
        Enum<"EDGE2_0", 0, "STS2 never asserts">,
        Enum<"EDGE2_1", 1, "STS2 asserts on rising edges of XBAR_OUT2">,
        Enum<"EDGE2_2", 2, "STS2 asserts on falling edges of XBAR_OUT2">,
        Enum<"EDGE2_3", 3, "STS2 asserts on rising and falling edges of XBAR_OUT2">,
      ]>,
      Field<"STS2", 4, 1, ReadWriteOneToClear, "Edge detection status for XBAR_OUT2", [
        Enum<"STS2_0", 0, "Active edge not yet detected on XBAR_OUT2">,
        Enum<"STS2_1", 1, "Active edge detected on XBAR_OUT2">,
      ]>,
      Field<"DEN3", 8, 1, ReadWrite, "DMA Enable for XBAR_OUT3", [
        Enum<"DEN3_0", 0, "DMA disabled">,
        Enum<"DEN3_1", 1, "DMA enabled">,
      ]>,
      Field<"IEN3", 9, 1, ReadWrite, "Interrupt Enable for XBAR_OUT3", [
        Enum<"IEN3_0", 0, "Interrupt disabled">,
        Enum<"IEN3_1", 1, "Interrupt enabled">,
      ]>,
      Field<"EDGE3", 10, 2, ReadWrite, "Active edge for edge detection on XBAR_OUT3", [
        Enum<"EDGE3_0", 0, "STS3 never asserts">,
        Enum<"EDGE3_1", 1, "STS3 asserts on rising edges of XBAR_OUT3">,
        Enum<"EDGE3_2", 2, "STS3 asserts on falling edges of XBAR_OUT3">,
        Enum<"EDGE3_3", 3, "STS3 asserts on rising and falling edges of XBAR_OUT3">,
      ]>,
      Field<"STS3", 12, 1, ReadWriteOneToClear, "Edge detection status for XBAR_OUT3", [
        Enum<"STS3_0", 0, "Active edge not yet detected on XBAR_OUT3">,
        Enum<"STS3_1", 1, "Active edge detected on XBAR_OUT3">,
      ]>,
    ], "Crossbar A Control Register 1">,
  ];
}

class XBARA1Instance<string Name, int Base> : PeripheralInstance<Name, Base, XBARA1Peripheral>;
def XBARA1 : XBARA1Instance<"XBARA1", 0x403bc000>;

#endif // _PERIPHERALS_XBARA1_TD
