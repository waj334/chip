#ifndef _PERIPHERALS_ATSAMX5X_RAMECC_TD
#define _PERIPHERALS_ATSAMX5X_RAMECC_TD

include "base.td"

def RAMECCPeripheral : PeripheralType<"RAMECC", "RAM ECC"> {
  let registers = [
    Register<"INTENCLR", 0x0, 8, [
      Field<"SINGLEE", 0, 1, ReadWriteOneToClear, "Single Bit ECC Error Interrupt Enable Clear">,
      Field<"DUALE", 1, 1, ReadWriteOneToClear, "Dual Bit ECC Error Interrupt Enable Clear">,
    ], "Interrupt Enable Clear">,
    Register<"INTENSET", 0x1, 8, [
      Field<"SINGLEE", 0, 1, ReadWriteOneToSet, "Single Bit ECC Error Interrupt Enable Set">,
      Field<"DUALE", 1, 1, ReadWriteOneToSet, "Dual Bit ECC Error Interrupt Enable Set">,
    ], "Interrupt Enable Set">,
    Register<"INTFLAG", 0x2, 8, [
      Field<"SINGLEE", 0, 1, ReadWriteOneToClear, "Single Bit ECC Error Interrupt">,
      Field<"DUALE", 1, 1, ReadWriteOneToClear, "Dual Bit ECC Error Interrupt">,
    ], "Interrupt Flag">,
    Register<"STATUS", 0x3, 8, [
      Field<"ECCDIS", 0, 1, ReadOnly, "ECC Disable">,
    ], "Status">,
    Register<"ERRADDR", 0x4, 32, [
      Field<"ERRADDR", 0, 17, ReadOnly, "Error Address">,
    ], "Error Address">,
    Register<"DBGCTRL", 0xf, 8, [
      Field<"ECCDIS", 0, 1, ReadWrite, "ECC Disable">,
      Field<"ECCELOG", 1, 1, ReadWrite, "ECC Error Log">,
    ], "Debug Control">,
  ];
}

def RAMECC : PeripheralInstance<"RAMECC", 0x41020000, RAMECCPeripheral>;

#endif // _PERIPHERALS_ATSAMX5X_RAMECC_TD
