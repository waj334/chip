#ifndef _PERIPHERALS_ATSAMX5X_FREQM_TD
#define _PERIPHERALS_ATSAMX5X_FREQM_TD

include "base.td"

// Writes to the SyncedRegisters below are synchronized to the peripheral
// clock: SYNCBUSY reports the write in progress (datasheet "Write-Synchronized"
// property). Repeated and read-synchronized registers are not marked.
def FREQMPeripheral : PeripheralType<"FREQM", "Frequency Meter"> {
  let registers = [
    SyncedRegister<"CTRLA", 0x0, 8, WriteSync<"SYNCBUSY", "SWRST|ENABLE", false>, [
      Field<"SWRST", 0, 1, ReadWriteOneToSet, "Software Reset">,
      Field<"ENABLE", 1, 1, ReadWrite, "Enable">,
    ], "Control A Register">,
    Register<"CTRLB", 0x1, 8, [
      Field<"START", 0, 1, WriteOnly, "Start Measurement">,
    ], "Control B Register">,
    Register<"CFGA", 0x2, 16, [
      Field<"REFNUM", 0, 8, ReadWrite, "Number of Reference Clock Cycles">,
    ], "Config A register">,
    Register<"INTENCLR", 0x8, 8, [
      Field<"DONE", 0, 1, ReadWriteOneToClear, "Measurement Done Interrupt Enable">,
    ], "Interrupt Enable Clear Register">,
    Register<"INTENSET", 0x9, 8, [
      Field<"DONE", 0, 1, ReadWriteOneToSet, "Measurement Done Interrupt Enable">,
    ], "Interrupt Enable Set Register">,
    Register<"INTFLAG", 0xa, 8, [
      Field<"DONE", 0, 1, ReadWriteOneToClear, "Measurement Done">,
    ], "Interrupt Flag Register">,
    Register<"STATUS", 0xb, 8, [
      Field<"BUSY", 0, 1, Read, "FREQM Status">,
      Field<"OVF", 1, 1, ReadWriteOneToClear, "Sticky Count Value Overflow">,
    ], "Status Register">,
    Register<"SYNCBUSY", 0xc, 32, [
      Field<"SWRST", 0, 1, ReadOnly, "Software Reset">,
      Field<"ENABLE", 1, 1, ReadOnly, "Enable">,
    ], "Synchronization Busy Register">,
    Register<"VALUE", 0x10, 32, [
      Field<"VALUE", 0, 24, ReadOnly, "Measurement Value">,
    ], "Count Value Register">,
  ];
}

def FREQM : PeripheralInstance<"FREQM", 0x40002c00, FREQMPeripheral>;

#endif // _PERIPHERALS_ATSAMX5X_FREQM_TD
