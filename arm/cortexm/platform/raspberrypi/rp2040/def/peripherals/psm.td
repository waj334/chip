#ifndef _PERIPHERALS_PSM_TD
#define _PERIPHERALS_PSM_TD

include "base.td"

def PSMPeripheral : PeripheralType<"PSM"> {
  let accessWidth = 32;
  let registers = [
    Register<"FRCE_ON", 0x0, 32, [
      Field<"ROSC", 0, 1, ReadWrite>,
      Field<"XOSC", 1, 1, ReadWrite>,
      Field<"CLOCKS", 2, 1, ReadWrite>,
      Field<"RESETS", 3, 1, ReadWrite>,
      Field<"BUSFABRIC", 4, 1, ReadWrite>,
      Field<"ROM", 5, 1, ReadWrite>,
      Field<"SRAM0", 6, 1, ReadWrite>,
      Field<"SRAM1", 7, 1, ReadWrite>,
      Field<"SRAM2", 8, 1, ReadWrite>,
      Field<"SRAM3", 9, 1, ReadWrite>,
      Field<"SRAM4", 10, 1, ReadWrite>,
      Field<"SRAM5", 11, 1, ReadWrite>,
      Field<"XIP", 12, 1, ReadWrite>,
      Field<"VREG_AND_CHIP_RESET", 13, 1, ReadWrite>,
      Field<"SIO", 14, 1, ReadWrite>,
      Field<"PROC0", 15, 1, ReadWrite>,
      Field<"PROC1", 16, 1, ReadWrite>,
    ], "Force block out of reset (i.e. power it on)">,
    Register<"FRCE_OFF", 0x4, 32, [
      Field<"ROSC", 0, 1, ReadWrite>,
      Field<"XOSC", 1, 1, ReadWrite>,
      Field<"CLOCKS", 2, 1, ReadWrite>,
      Field<"RESETS", 3, 1, ReadWrite>,
      Field<"BUSFABRIC", 4, 1, ReadWrite>,
      Field<"ROM", 5, 1, ReadWrite>,
      Field<"SRAM0", 6, 1, ReadWrite>,
      Field<"SRAM1", 7, 1, ReadWrite>,
      Field<"SRAM2", 8, 1, ReadWrite>,
      Field<"SRAM3", 9, 1, ReadWrite>,
      Field<"SRAM4", 10, 1, ReadWrite>,
      Field<"SRAM5", 11, 1, ReadWrite>,
      Field<"XIP", 12, 1, ReadWrite>,
      Field<"VREG_AND_CHIP_RESET", 13, 1, ReadWrite>,
      Field<"SIO", 14, 1, ReadWrite>,
      Field<"PROC0", 15, 1, ReadWrite>,
      Field<"PROC1", 16, 1, ReadWrite>,
    ], "Force into reset (i.e. power it off)">,
    Register<"WDSEL", 0x8, 32, [
      Field<"ROSC", 0, 1, ReadWrite>,
      Field<"XOSC", 1, 1, ReadWrite>,
      Field<"CLOCKS", 2, 1, ReadWrite>,
      Field<"RESETS", 3, 1, ReadWrite>,
      Field<"BUSFABRIC", 4, 1, ReadWrite>,
      Field<"ROM", 5, 1, ReadWrite>,
      Field<"SRAM0", 6, 1, ReadWrite>,
      Field<"SRAM1", 7, 1, ReadWrite>,
      Field<"SRAM2", 8, 1, ReadWrite>,
      Field<"SRAM3", 9, 1, ReadWrite>,
      Field<"SRAM4", 10, 1, ReadWrite>,
      Field<"SRAM5", 11, 1, ReadWrite>,
      Field<"XIP", 12, 1, ReadWrite>,
      Field<"VREG_AND_CHIP_RESET", 13, 1, ReadWrite>,
      Field<"SIO", 14, 1, ReadWrite>,
      Field<"PROC0", 15, 1, ReadWrite>,
      Field<"PROC1", 16, 1, ReadWrite>,
    ], "Set to 1 if this peripheral should be reset when the watchdog fires.">,
    Register<"DONE", 0xc, 32, [
      Field<"ROSC", 0, 1, Read>,
      Field<"XOSC", 1, 1, Read>,
      Field<"CLOCKS", 2, 1, Read>,
      Field<"RESETS", 3, 1, Read>,
      Field<"BUSFABRIC", 4, 1, Read>,
      Field<"ROM", 5, 1, Read>,
      Field<"SRAM0", 6, 1, Read>,
      Field<"SRAM1", 7, 1, Read>,
      Field<"SRAM2", 8, 1, Read>,
      Field<"SRAM3", 9, 1, Read>,
      Field<"SRAM4", 10, 1, Read>,
      Field<"SRAM5", 11, 1, Read>,
      Field<"XIP", 12, 1, Read>,
      Field<"VREG_AND_CHIP_RESET", 13, 1, Read>,
      Field<"SIO", 14, 1, Read>,
      Field<"PROC0", 15, 1, Read>,
      Field<"PROC1", 16, 1, Read>,
    ], "Indicates the peripheral's registers are ready to access.">,
  ];
}

class PSMInstance<string Name, int Base> : PeripheralInstance<Name, Base, PSMPeripheral>;
def PSM : PSMInstance<"PSM", 0x40010000>;

#endif // _PERIPHERALS_PSM_TD
