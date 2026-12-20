#ifndef _PERIPHERALS_ATSAMD21_WDT_TD
#define _PERIPHERALS_ATSAMD21_WDT_TD

include "base.td"

def WDTPeripheral : PeripheralType<"WDT", "Watchdog Timer"> {
  let registers = [
    Register<"CTRL", 0x0, 8, [
      Field<"ENABLE", 1, 1, ReadWrite, "Enable">,
      Field<"WEN", 2, 1, ReadWrite, "Watchdog Timer Window Mode Enable">,
      Field<"ALWAYSON", 7, 1, ReadWrite, "Always-On">,
    ], "Control">,
    Register<"CONFIG", 0x1, 8, [
      Field<"PER", 0, 4, ReadWrite, "Time-Out Period", [
        Enum<"V_8", 0, "8 clock cycles">,
        Enum<"V_16", 1, "16 clock cycles">,
        Enum<"V_32", 2, "32 clock cycles">,
        Enum<"V_64", 3, "64 clock cycles">,
        Enum<"V_128", 4, "128 clock cycles">,
        Enum<"V_256", 5, "256 clock cycles">,
        Enum<"V_512", 6, "512 clock cycles">,
        Enum<"V_1K", 7, "1024 clock cycles">,
        Enum<"V_2K", 8, "2048 clock cycles">,
        Enum<"V_4K", 9, "4096 clock cycles">,
        Enum<"V_8K", 10, "8192 clock cycles">,
        Enum<"V_16K", 11, "16384 clock cycles">,
      ]>,
      Field<"WINDOW", 4, 4, ReadWrite, "Window Mode Time-Out Period", [
        Enum<"V_8", 0, "8 clock cycles">,
        Enum<"V_16", 1, "16 clock cycles">,
        Enum<"V_32", 2, "32 clock cycles">,
        Enum<"V_64", 3, "64 clock cycles">,
        Enum<"V_128", 4, "128 clock cycles">,
        Enum<"V_256", 5, "256 clock cycles">,
        Enum<"V_512", 6, "512 clock cycles">,
        Enum<"V_1K", 7, "1024 clock cycles">,
        Enum<"V_2K", 8, "2048 clock cycles">,
        Enum<"V_4K", 9, "4096 clock cycles">,
        Enum<"V_8K", 10, "8192 clock cycles">,
        Enum<"V_16K", 11, "16384 clock cycles">,
      ]>,
    ], "Configuration">,
    Register<"EWCTRL", 0x2, 8, [
      Field<"EWOFFSET", 0, 4, ReadWrite, "Early Warning Interrupt Time Offset", [
        Enum<"V_8", 0, "8 clock cycles">,
        Enum<"V_16", 1, "16 clock cycles">,
        Enum<"V_32", 2, "32 clock cycles">,
        Enum<"V_64", 3, "64 clock cycles">,
        Enum<"V_128", 4, "128 clock cycles">,
        Enum<"V_256", 5, "256 clock cycles">,
        Enum<"V_512", 6, "512 clock cycles">,
        Enum<"V_1K", 7, "1024 clock cycles">,
        Enum<"V_2K", 8, "2048 clock cycles">,
        Enum<"V_4K", 9, "4096 clock cycles">,
        Enum<"V_8K", 10, "8192 clock cycles">,
        Enum<"V_16K", 11, "16384 clock cycles">,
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
    Register<"STATUS", 0x7, 8, [
      Field<"SYNCBUSY", 7, 1, ReadOnly, "Synchronization Busy">,
    ], "Status">,
    Register<"CLEAR", 0x8, 8, [
      Field<"CLEAR", 0, 8, WriteOnly, "Watchdog Clear", [
        Enum<"KEY", 165, "Clear Key">,
      ]>,
    ], "Clear">,
  ];
}

def WDT : PeripheralInstance<"WDT", 0x40001000, WDTPeripheral>;

#endif // _PERIPHERALS_ATSAMD21_WDT_TD
