#ifndef _PERIPHERALS_ATSAMX5X_GCLK_TD
#define _PERIPHERALS_ATSAMX5X_GCLK_TD

include "base.td"

// Writes to the SyncedRegisters below are synchronized to the peripheral
// clock: SYNCBUSY reports the write in progress (datasheet "Write-Synchronized"
// property). Repeated and read-synchronized registers are not marked.
def GCLKPeripheral : PeripheralType<"GCLK", "Generic Clock Generator"> {
  let registers = [
    SyncedRegister<"CTRLA", 0x0, 8, WriteSync<"SYNCBUSY", "SWRST", false>, [
      Field<"SWRST", 0, 1, ReadWriteOneToSet, "Software Reset">,
    ], "Control">,
    Register<"SYNCBUSY", 0x4, 32, [
      Field<"SWRST", 0, 1, ReadOnly, "Software Reset Synchroniation Busy bit">,
      Field<"GENCTRL", 2, 12, ReadOnly, "Generic Clock Generator Control n Synchronization Busy bits", [
        Enum<"GCLK0", 1, "Generic clock generator 0">,
        Enum<"GCLK1", 2, "Generic clock generator 1">,
        Enum<"GCLK2", 4, "Generic clock generator 2">,
        Enum<"GCLK3", 8, "Generic clock generator 3">,
        Enum<"GCLK4", 16, "Generic clock generator 4">,
        Enum<"GCLK5", 32, "Generic clock generator 5">,
        Enum<"GCLK6", 64, "Generic clock generator 6">,
        Enum<"GCLK7", 128, "Generic clock generator 7">,
        Enum<"GCLK8", 256, "Generic clock generator 8">,
        Enum<"GCLK9", 512, "Generic clock generator 9">,
        Enum<"GCLK10", 1024, "Generic clock generator 10">,
        Enum<"GCLK11", 2048, "Generic clock generator 11">,
      ]>,
    ], "Synchronization Busy">,
    RepeatingRegister<"GENCTRL", 12, 0x20, 32, [
      Field<"SRC", 0, 4, ReadWrite, "Source Select", [
        Enum<"XOSC0", 0, "XOSC0 oscillator output">,
        Enum<"XOSC1", 1, "XOSC1 oscillator output">,
        Enum<"GCLKIN", 2, "Generator input pad">,
        Enum<"GCLKGEN1", 3, "Generic clock generator 1 output">,
        Enum<"OSCULP32K", 4, "OSCULP32K oscillator output">,
        Enum<"XOSC32K", 5, "XOSC32K oscillator output">,
        Enum<"DFLL", 6, "DFLL output">,
        Enum<"DPLL0", 7, "DPLL0 output">,
        Enum<"DPLL1", 8, "DPLL1 output">,
      ]>,
      Field<"GENEN", 8, 1, ReadWrite, "Generic Clock Generator Enable">,
      Field<"IDC", 9, 1, ReadWrite, "Improve Duty Cycle">,
      Field<"OOV", 10, 1, ReadWrite, "Output Off Value">,
      Field<"OE", 11, 1, ReadWrite, "Output Enable">,
      Field<"DIVSEL", 12, 1, ReadWrite, "Divide Selection", [
        Enum<"DIV1", 0, "Divide input directly by divider factor">,
        Enum<"DIV2", 1, "Divide input by 2^(divider factor+ 1)">,
      ]>,
      Field<"RUNSTDBY", 13, 1, ReadWrite, "Run in Standby">,
      Field<"DIV", 16, 16, ReadWrite, "Division Factor">,
    ], "Generic Clock Generator Control">,
    RepeatingRegister<"PCHCTRL", 48, 0x80, 32, [
      Field<"GEN", 0, 4, ReadWrite, "Generic Clock Generator", [
        Enum<"GCLK0", 0, "Generic clock generator 0">,
        Enum<"GCLK1", 1, "Generic clock generator 1">,
        Enum<"GCLK2", 2, "Generic clock generator 2">,
        Enum<"GCLK3", 3, "Generic clock generator 3">,
        Enum<"GCLK4", 4, "Generic clock generator 4">,
        Enum<"GCLK5", 5, "Generic clock generator 5">,
        Enum<"GCLK6", 6, "Generic clock generator 6">,
        Enum<"GCLK7", 7, "Generic clock generator 7">,
        Enum<"GCLK8", 8, "Generic clock generator 8">,
        Enum<"GCLK9", 9, "Generic clock generator 9">,
        Enum<"GCLK10", 10, "Generic clock generator 10">,
        Enum<"GCLK11", 11, "Generic clock generator 11">,
      ]>,
      Field<"CHEN", 6, 1, ReadWrite, "Channel Enable">,
      Field<"WRTLOCK", 7, 1, ReadWrite, "Write Lock">,
    ], "Peripheral Clock Control">,
  ];
}

def GCLK : PeripheralInstance<"GCLK", 0x40001c00, GCLKPeripheral>;

#endif // _PERIPHERALS_ATSAMX5X_GCLK_TD
