#ifndef _PERIPHERALS_ATSAMD21_GCLK_TD
#define _PERIPHERALS_ATSAMD21_GCLK_TD

include "base.td"

// Writes to the SyncedRegisters below are synchronized to the peripheral
// clock: STATUS reports the write in progress (datasheet "Write-Synchronized"
// property). Repeated and read-synchronized registers are not marked.
def GCLKPeripheral : PeripheralType<"GCLK", "Generic Clock Generator"> {
  let registers = [
    SyncedRegister<"CTRL", 0x0, 8, WriteSync<"STATUS", "SYNCBUSY", false>, [
      Field<"SWRST", 0, 1, ReadWriteOneToSet, "Software Reset">,
    ], "Control">,
    Register<"STATUS", 0x1, 8, [
      Field<"SYNCBUSY", 7, 1, ReadOnly, "Synchronization Busy Status">,
    ], "Status">,
    Register<"CLKCTRL", 0x2, 16, [
      Field<"ID", 0, 6, ReadWrite, "Generic Clock Selection ID", [
        Enum<"DFLL48", 0, "DFLL48">,
        Enum<"FDPLL", 1, "FDPLL">,
        Enum<"FDPLL32K", 2, "FDPLL32K">,
        Enum<"WDT", 3, "WDT">,
        Enum<"RTC", 4, "RTC">,
        Enum<"EIC", 5, "EIC">,
        Enum<"USB", 6, "USB">,
        Enum<"EVSYS_0", 7, "EVSYS_0">,
        Enum<"EVSYS_1", 8, "EVSYS_1">,
        Enum<"EVSYS_2", 9, "EVSYS_2">,
        Enum<"EVSYS_3", 10, "EVSYS_3">,
        Enum<"EVSYS_4", 11, "EVSYS_4">,
        Enum<"EVSYS_5", 12, "EVSYS_5">,
        Enum<"EVSYS_6", 13, "EVSYS_6">,
        Enum<"EVSYS_7", 14, "EVSYS_7">,
        Enum<"EVSYS_8", 15, "EVSYS_8">,
        Enum<"EVSYS_9", 16, "EVSYS_9">,
        Enum<"EVSYS_10", 17, "EVSYS_10">,
        Enum<"EVSYS_11", 18, "EVSYS_11">,
        Enum<"SERCOMX_SLOW", 19, "SERCOMX_SLOW">,
        Enum<"SERCOM0_CORE", 20, "SERCOM0_CORE">,
        Enum<"SERCOM1_CORE", 21, "SERCOM1_CORE">,
        Enum<"SERCOM2_CORE", 22, "SERCOM2_CORE">,
        Enum<"SERCOM3_CORE", 23, "SERCOM3_CORE">,
        Enum<"SERCOM4_CORE", 24, "SERCOM4_CORE">,
        Enum<"SERCOM5_CORE", 25, "SERCOM5_CORE">,
        Enum<"TCC0_TCC1", 26, "TCC0_TCC1">,
        Enum<"TCC2_TC3", 27, "TCC2_TC3">,
        Enum<"TC4_TC5", 28, "TC4_TC5">,
        Enum<"TC6_TC7", 29, "TC6_TC7">,
        Enum<"ADC", 30, "ADC">,
        Enum<"AC_DIG", 31, "AC_DIG">,
        Enum<"AC_ANA", 32, "AC_ANA">,
        Enum<"DAC", 33, "DAC">,
        Enum<"I2S_0", 35, "I2S_0">,
        Enum<"I2S_1", 36, "I2S_1">,
      ]>,
      Field<"GEN", 8, 4, ReadWrite, "Generic Clock Generator", [
        Enum<"GCLK0", 0, "Generic clock generator 0">,
        Enum<"GCLK1", 1, "Generic clock generator 1">,
        Enum<"GCLK2", 2, "Generic clock generator 2">,
        Enum<"GCLK3", 3, "Generic clock generator 3">,
        Enum<"GCLK4", 4, "Generic clock generator 4">,
        Enum<"GCLK5", 5, "Generic clock generator 5">,
        Enum<"GCLK6", 6, "Generic clock generator 6">,
        Enum<"GCLK7", 7, "Generic clock generator 7">,
        Enum<"GCLK8", 8, "Generic clock generator 8">,
      ]>,
      Field<"CLKEN", 14, 1, ReadWrite, "Clock Enable">,
      Field<"WRTLOCK", 15, 1, ReadWrite, "Write Lock">,
    ], "Generic Clock Control">,
    SyncedRegister<"GENCTRL", 0x4, 32, WriteSync<"STATUS", "SYNCBUSY", false>, [
      Field<"ID", 0, 4, ReadWrite, "Generic Clock Generator Selection">,
      Field<"SRC", 8, 5, ReadWrite, "Source Select", [
        Enum<"XOSC", 0, "XOSC oscillator output">,
        Enum<"GCLKIN", 1, "Generator input pad">,
        Enum<"GCLKGEN1", 2, "Generic clock generator 1 output">,
        Enum<"OSCULP32K", 3, "OSCULP32K oscillator output">,
        Enum<"OSC32K", 4, "OSC32K oscillator output">,
        Enum<"XOSC32K", 5, "XOSC32K oscillator output">,
        Enum<"OSC8M", 6, "OSC8M oscillator output">,
        Enum<"DFLL48M", 7, "DFLL48M output">,
        Enum<"DPLL96M", 8, "DPLL96M output">,
      ]>,
      Field<"GENEN", 16, 1, ReadWrite, "Generic Clock Generator Enable">,
      Field<"IDC", 17, 1, ReadWrite, "Improve Duty Cycle">,
      Field<"OOV", 18, 1, ReadWrite, "Output Off Value">,
      Field<"OE", 19, 1, ReadWrite, "Output Enable">,
      Field<"DIVSEL", 20, 1, ReadWrite, "Divide Selection", [
        Enum<"DIV1", 0, "Divide input directly by divider factor">,
        Enum<"DIV2", 1, "Divide input by 2^(divider factor+ 1)">,
      ]>,
      Field<"RUNSTDBY", 21, 1, ReadWrite, "Run in Standby">,
    ], "Generic Clock Generator Control">,
    SyncedRegister<"GENDIV", 0x8, 32, WriteSync<"STATUS", "SYNCBUSY", false>, [
      Field<"ID", 0, 4, ReadWrite, "Generic Clock Generator Selection">,
      Field<"DIV", 8, 16, ReadWrite, "Division Factor">,
    ], "Generic Clock Generator Division">,
  ];
}

def GCLK : PeripheralInstance<"GCLK", 0x40000c00, GCLKPeripheral>;

#endif // _PERIPHERALS_ATSAMD21_GCLK_TD
