#ifndef _PERIPHERALS_ATSAMX5X_WDT_TD
#define _PERIPHERALS_ATSAMX5X_WDT_TD

include "base.td"

// Writes to the SyncedRegisters below are synchronized to the peripheral
// clock: SYNCBUSY reports the write in progress (datasheet "Write-Synchronized"
// property). Repeated and read-synchronized registers are not marked.
def WDTPeripheral : PeripheralType<"WDT", "Watchdog Timer"> {
  let registers = [
    SyncedRegister<"CTRLA", 0x0, 8, WriteSync<"SYNCBUSY", "ENABLE|WEN|ALWAYSON", false>, [
      Field<"ENABLE", 1, 1, ReadWrite, "Enable">,
      Field<"WEN", 2, 1, ReadWrite, "Watchdog Timer Window Mode Enable">,
      Field<"ALWAYSON", 7, 1, ReadWrite, "Always-On">,
    ], "Control">,
    Register<"CONFIG", 0x1, 8, [
      Field<"PER", 0, 4, ReadWrite, "Time-Out Period", [
        Enum<"CYC8", 0, "8 clock cycles">,
        Enum<"CYC16", 1, "16 clock cycles">,
        Enum<"CYC32", 2, "32 clock cycles">,
        Enum<"CYC64", 3, "64 clock cycles">,
        Enum<"CYC128", 4, "128 clock cycles">,
        Enum<"CYC256", 5, "256 clock cycles">,
        Enum<"CYC512", 6, "512 clock cycles">,
        Enum<"CYC1024", 7, "1024 clock cycles">,
        Enum<"CYC2048", 8, "2048 clock cycles">,
        Enum<"CYC4096", 9, "4096 clock cycles">,
        Enum<"CYC8192", 10, "8192 clock cycles">,
        Enum<"CYC16384", 11, "16384 clock cycles">,
      ]>,
      Field<"WINDOW", 4, 4, ReadWrite, "Window Mode Time-Out Period", [
        Enum<"CYC8", 0, "8 clock cycles">,
        Enum<"CYC16", 1, "16 clock cycles">,
        Enum<"CYC32", 2, "32 clock cycles">,
        Enum<"CYC64", 3, "64 clock cycles">,
        Enum<"CYC128", 4, "128 clock cycles">,
        Enum<"CYC256", 5, "256 clock cycles">,
        Enum<"CYC512", 6, "512 clock cycles">,
        Enum<"CYC1024", 7, "1024 clock cycles">,
        Enum<"CYC2048", 8, "2048 clock cycles">,
        Enum<"CYC4096", 9, "4096 clock cycles">,
        Enum<"CYC8192", 10, "8192 clock cycles">,
        Enum<"CYC16384", 11, "16384 clock cycles">,
      ]>,
    ], "Configuration">,
    Register<"EWCTRL", 0x2, 8, [
      Field<"EWOFFSET", 0, 4, ReadWrite, "Early Warning Interrupt Time Offset", [
        Enum<"CYC8", 0, "8 clock cycles">,
        Enum<"CYC16", 1, "16 clock cycles">,
        Enum<"CYC32", 2, "32 clock cycles">,
        Enum<"CYC64", 3, "64 clock cycles">,
        Enum<"CYC128", 4, "128 clock cycles">,
        Enum<"CYC256", 5, "256 clock cycles">,
        Enum<"CYC512", 6, "512 clock cycles">,
        Enum<"CYC1024", 7, "1024 clock cycles">,
        Enum<"CYC2048", 8, "2048 clock cycles">,
        Enum<"CYC4096", 9, "4096 clock cycles">,
        Enum<"CYC8192", 10, "8192 clock cycles">,
        Enum<"CYC16384", 11, "16384 clock cycles">,
      ]>,
    ], "Early Warning Interrupt Control">,
    Register<"INTENCLR", 0x4, 8, [
      Field<"EW", 0, 1, ReadWriteOneToClear, "Early Warning Interrupt Enable">,
    ], "Interrupt Enable Clear">,
    Register<"INTENSET", 0x5, 8, [
      Field<"EW", 0, 1, ReadWriteOneToSet, "Early Warning Interrupt Enable">,
    ], "Interrupt Enable Set">,
    Register<"INTFLAG", 0x6, 8, [
      Field<"EW", 0, 1, ReadWriteOneToClear, "Early Warning">,
    ], "Interrupt Flag Status and Clear">,
    Register<"SYNCBUSY", 0x8, 32, [
      Field<"ENABLE", 1, 1, ReadOnly, "Enable Synchronization Busy">,
      Field<"WEN", 2, 1, ReadOnly, "Window Enable Synchronization Busy">,
      Field<"ALWAYSON", 3, 1, ReadOnly, "Always-On Synchronization Busy">,
      Field<"CLEAR", 4, 1, ReadOnly, "Clear Synchronization Busy">,
    ], "Synchronization Busy">,
    SyncedRegister<"CLEAR", 0xc, 8, WriteSync<"SYNCBUSY", "CLEAR", false>, [
      Field<"CLEAR", 0, 8, WriteOnly, "Watchdog Clear", [
        Enum<"KEY", 165, "Clear Key">,
      ]>,
    ], "Clear">,
  ];
}

def WDT : PeripheralInstance<"WDT", 0x40002000, WDTPeripheral>;

#endif // _PERIPHERALS_ATSAMX5X_WDT_TD
