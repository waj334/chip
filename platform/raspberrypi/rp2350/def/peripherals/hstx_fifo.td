#ifndef _PERIPHERALS_HSTX_FIFO_TD
#define _PERIPHERALS_HSTX_FIFO_TD

include "base.td"

def HSTX_FIFOPeripheral : PeripheralType<"HSTX_FIFO", "FIFO status and write access for HSTX"> {
  let accessWidth = 32;
  let registers = [
    Register<"STAT", 0x0, 32, [
      Field<"LEVEL", 0, 8, Read>,
      Field<"FULL", 8, 1, Read>,
      Field<"EMPTY", 9, 1, Read>,
      Field<"WOF", 10, 1, ReadWriteOneToClear, "FIFO was written when full. Write 1 to clear.">,
    ], "FIFO status">,
    Register<"FIFO", 0x4, 32, [
      Field<"FIFO", 0, 32, Write>,
    ], "Write access to FIFO">,
  ];
}

class HSTX_FIFOInstance<string Name, int Base> : PeripheralInstance<Name, Base, HSTX_FIFOPeripheral>;
def HSTX_FIFO : HSTX_FIFOInstance<"HSTX_FIFO", 0x50600000>;

#endif // _PERIPHERALS_HSTX_FIFO_TD
