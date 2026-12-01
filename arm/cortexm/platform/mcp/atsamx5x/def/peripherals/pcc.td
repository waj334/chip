#ifndef _PERIPHERALS_ATSAMX5X_PCC_TD
#define _PERIPHERALS_ATSAMX5X_PCC_TD

include "base.td"

def PCCPeripheral : PeripheralType<"PCC", "Parallel Capture Controller"> {
  let registers = [
    Register<"MR", 0x0, 32, [
      Field<"PCEN", 0, 1, ReadWrite, "Parallel Capture Enable">,
      Field<"DSIZE", 4, 2, ReadWrite, "Data size">,
      Field<"SCALE", 8, 1, ReadWrite, "Scale data">,
      Field<"ALWYS", 9, 1, ReadWrite, "Always Sampling">,
      Field<"HALFS", 10, 1, ReadWrite, "Half Sampling">,
      Field<"FRSTS", 11, 1, ReadWrite, "First sample">,
      Field<"ISIZE", 16, 3, ReadWrite, "Input Data Size">,
      Field<"CID", 30, 2, ReadWrite, "Clear If Disabled">,
    ], "Mode Register">,
    Register<"IER", 0x4, 32, [
      Field<"DRDY", 0, 1, WriteOnly, "Data Ready Interrupt Enable">,
      Field<"OVRE", 1, 1, WriteOnly, "Overrun Error Interrupt Enable">,
    ], "Interrupt Enable Register">,
    Register<"IDR", 0x8, 32, [
      Field<"DRDY", 0, 1, WriteOnly, "Data Ready Interrupt Disable">,
      Field<"OVRE", 1, 1, WriteOnly, "Overrun Error Interrupt Disable">,
    ], "Interrupt Disable Register">,
    Register<"IMR", 0xc, 32, [
      Field<"DRDY", 0, 1, ReadOnly, "Data Ready Interrupt Mask">,
      Field<"OVRE", 1, 1, ReadOnly, "Overrun Error Interrupt Mask">,
    ], "Interrupt Mask Register">,
    Register<"ISR", 0x10, 32, [
      Field<"DRDY", 0, 1, ReadOnly, "Data Ready Interrupt Status">,
      Field<"OVRE", 1, 1, ReadOnly, "Overrun Error Interrupt Status">,
    ], "Interrupt Status Register">,
    Register<"RHR", 0x14, 32, [
      Field<"RDATA", 0, 32, ReadOnly, "Reception Data">,
    ], "Reception Holding Register">,
    Register<"WPMR", 0xe0, 32, [
      Field<"WPEN", 0, 1, ReadWrite, "Write Protection Enable">,
      Field<"WPKEY", 8, 24, ReadWrite, "Write Protection Key">,
    ], "Write Protection Mode Register">,
    Register<"WPSR", 0xe4, 32, [
      Field<"WPVS", 0, 1, ReadOnly, "Write Protection Violation Source">,
      Field<"WPVSRC", 8, 16, ReadOnly, "Write Protection Violation Status">,
    ], "Write Protection Status Register">,
  ];
}

def PCC : PeripheralInstance<"PCC", 0x43002c00, PCCPeripheral>;

#endif // _PERIPHERALS_ATSAMX5X_PCC_TD
