#ifndef _PERIPHERALS_ATSAMX5X_TRNG_TD
#define _PERIPHERALS_ATSAMX5X_TRNG_TD

include "base.td"

def TRNGPeripheral : PeripheralType<"TRNG", "True Random Generator"> {
  let registers = [
    Register<"CTRLA", 0x0, 8, [
      Field<"ENABLE", 1, 1, ReadWrite, "Enable">,
      Field<"RUNSTDBY", 6, 1, ReadWrite, "Run in Standby">,
    ], "Control A">,
    Register<"EVCTRL", 0x4, 8, [
      Field<"DATARDYEO", 0, 1, ReadWrite, "Data Ready Event Output">,
    ], "Event Control">,
    Register<"INTENCLR", 0x8, 8, [
      Field<"DATARDY", 0, 1, ReadWriteOneToClear, "Data Ready Interrupt Enable">,
    ], "Interrupt Enable Clear">,
    Register<"INTENSET", 0x9, 8, [
      Field<"DATARDY", 0, 1, ReadWriteOneToSet, "Data Ready Interrupt Enable">,
    ], "Interrupt Enable Set">,
    Register<"INTFLAG", 0xa, 8, [
      Field<"DATARDY", 0, 1, ReadWriteOneToClear, "Data Ready Interrupt Flag">,
    ], "Interrupt Flag Status and Clear">,
    Register<"DATA", 0x20, 32, [
      Field<"DATA", 0, 32, ReadOnly, "Output Data">,
    ], "Output Data">,
  ];
}

def TRNG : PeripheralInstance<"TRNG", 0x42002800, TRNGPeripheral>;

#endif // _PERIPHERALS_ATSAMX5X_TRNG_TD
