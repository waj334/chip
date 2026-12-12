#ifndef _PERIPHERALS_PERI_BACKUP_TD
#define _PERIPHERALS_PERI_BACKUP_TD

include "base.td"

def PERI_BACKUPPeripheral : PeripheralType<"PERI_BACKUP", "PERI_BACKUP Peripheral"> {
  let accessWidth = 32;
  let registers = [
    Register<"CONFIG", 0x0, 32, [
      Field<"FLOW_ERR", 0, 3, Read, "x">,
      Field<"ADDR_MAP_MODE", 3, 1, ReadWrite, "x">,
      Field<"BURST_LIMIT", 4, 5, ReadWrite, "x">,
      Field<"TOUT_THRES", 9, 10, ReadWrite, "x">,
      Field<"SIZE", 19, 10, ReadWrite, "x">,
      Field<"START", 29, 1, WriteOneToSet, "x">,
      Field<"TO_MEM", 30, 1, ReadWrite, "x">,
      Field<"ENA", 31, 1, ReadWrite, "x">,
    ], "x">,
    Register<"APB_ADDR", 0x4, 32, [
      Field<"APB_START_ADDR", 0, 32, ReadWrite, "x">,
    ], "x">,
    Register<"MEM_ADDR", 0x8, 32, [
      Field<"MEM_START_ADDR", 0, 32, ReadWrite, "x">,
    ], "x">,
    Register<"REG_MAP0", 0xc, 32, [
      Field<"MAP0", 0, 32, ReadWrite, "x">,
    ], "x">,
    Register<"REG_MAP1", 0x10, 32, [
      Field<"MAP1", 0, 32, ReadWrite, "x">,
    ], "x">,
    Register<"REG_MAP2", 0x14, 32, [
      Field<"MAP2", 0, 32, ReadWrite, "x">,
    ], "x">,
    Register<"REG_MAP3", 0x18, 32, [
      Field<"MAP3", 0, 32, ReadWrite, "x">,
    ], "x">,
    Register<"INT_RAW", 0x1c, 32, [
      Field<"DONE_INT_RAW", 0, 1, ReadWriteOneToClear, "x">,
      Field<"ERR_INT_RAW", 1, 1, ReadWriteOneToClear, "x">,
    ], "x">,
    Register<"INT_ST", 0x20, 32, [
      Field<"DONE_INT_ST", 0, 1, Read, "x">,
      Field<"ERR_INT_ST", 1, 1, Read, "x">,
    ], "x">,
    Register<"INT_ENA", 0x24, 32, [
      Field<"DONE_INT_ENA", 0, 1, ReadWrite, "x">,
      Field<"ERR_INT_ENA", 1, 1, ReadWrite, "x">,
    ], "x">,
    Register<"INT_CLR", 0x28, 32, [
      Field<"DONE_INT_CLR", 0, 1, WriteOneToClear, "x">,
      Field<"ERR_INT_CLR", 1, 1, WriteOneToClear, "x">,
    ], "x">,
    Register<"DATE", 0xfc, 32, [
      Field<"DATE", 0, 28, ReadWrite, "x">,
      Field<"CLK_EN", 31, 1, ReadWrite, "register file clk gating">,
    ], "x">,
  ];
}

class PERI_BACKUPInstance<string Name, int Base> : PeripheralInstance<Name, Base, PERI_BACKUPPeripheral>;
def PERI_BACKUP : PERI_BACKUPInstance<"PERI_BACKUP", 0x6002a000>;

#endif // _PERIPHERALS_PERI_BACKUP_TD
