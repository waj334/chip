#ifndef _PERIPHERALS_ATSAMX5X_EIC_TD
#define _PERIPHERALS_ATSAMX5X_EIC_TD

include "base.td"

// Writes to the SyncedRegisters below are synchronized to the peripheral
// clock: SYNCBUSY reports the write in progress (datasheet "Write-Synchronized"
// property). Repeated and read-synchronized registers are not marked.
def EICPeripheral : PeripheralType<"EIC", "External Interrupt Controller"> {
  let registers = [
    SyncedRegister<"CTRLA", 0x0, 8, WriteSync<"SYNCBUSY", "SWRST|ENABLE", false>, [
      Field<"SWRST", 0, 1, ReadWriteOneToSet, "Software Reset">,
      Field<"ENABLE", 1, 1, ReadWrite, "Enable">,
      Field<"CKSEL", 4, 1, ReadWrite, "Clock Selection", [
        Enum<"CLK_GCLK", 0, "Clocked by GCLK">,
        Enum<"CLK_ULP32K", 1, "Clocked by ULP32K">,
      ]>,
    ], "Control A">,
    Register<"NMICTRL", 0x1, 8, [
      Field<"NMISENSE", 0, 3, ReadWrite, "Non-Maskable Interrupt Sense Configuration", [
        Enum<"NONE", 0, "No detection">,
        Enum<"RISE", 1, "Rising-edge detection">,
        Enum<"FALL", 2, "Falling-edge detection">,
        Enum<"BOTH", 3, "Both-edges detection">,
        Enum<"HIGH", 4, "High-level detection">,
        Enum<"LOW", 5, "Low-level detection">,
      ]>,
      Field<"NMIFILTEN", 3, 1, ReadWrite, "Non-Maskable Interrupt Filter Enable">,
      Field<"NMIASYNCH", 4, 1, ReadWrite, "Asynchronous Edge Detection Mode", [
        Enum<"SYNC", 0, "Edge detection is clock synchronously operated">,
        Enum<"ASYNC", 1, "Edge detection is clock asynchronously operated">,
      ]>,
    ], "Non-Maskable Interrupt Control">,
    Register<"NMIFLAG", 0x2, 16, [
      Field<"NMI", 0, 1, ReadWriteOneToClear, "Non-Maskable Interrupt">,
    ], "Non-Maskable Interrupt Flag Status and Clear">,
    Register<"SYNCBUSY", 0x4, 32, [
      Field<"SWRST", 0, 1, ReadOnly, "Software Reset Synchronization Busy Status">,
      Field<"ENABLE", 1, 1, ReadOnly, "Enable Synchronization Busy Status">,
    ], "Synchronization Busy">,
    Register<"EVCTRL", 0x8, 32, [
      Field<"EXTINTEO", 0, 16, ReadWrite, "External Interrupt Event Output Enable">,
    ], "Event Control">,
    Register<"INTENCLR", 0xc, 32, [
      Field<"EXTINT", 0, 16, ReadWriteOneToClear, "External Interrupt Enable">,
    ], "Interrupt Enable Clear">,
    Register<"INTENSET", 0x10, 32, [
      Field<"EXTINT", 0, 16, ReadWriteOneToSet, "External Interrupt Enable">,
    ], "Interrupt Enable Set">,
    Register<"INTFLAG", 0x14, 32, [
      Field<"EXTINT", 0, 16, ReadWriteOneToClear, "External Interrupt">,
    ], "Interrupt Flag Status and Clear">,
    Register<"ASYNCH", 0x18, 32, [
      Field<"ASYNCH", 0, 16, ReadWrite, "Asynchronous Edge Detection Mode", [
        Enum<"SYNC", 0, "Edge detection is clock synchronously operated">,
        Enum<"ASYNC", 1, "Edge detection is clock asynchronously operated">,
      ]>,
    ], "External Interrupt Asynchronous Mode">,
    RepeatingRegister<"CONFIG", 2, 0x1c, 32, [
      Field<"SENSE0", 0, 3, ReadWrite, "Input Sense Configuration 0", [
        Enum<"NONE", 0, "No detection">,
        Enum<"RISE", 1, "Rising edge detection">,
        Enum<"FALL", 2, "Falling edge detection">,
        Enum<"BOTH", 3, "Both edges detection">,
        Enum<"HIGH", 4, "High level detection">,
        Enum<"LOW", 5, "Low level detection">,
      ]>,
      Field<"FILTEN0", 3, 1, ReadWrite, "Filter Enable 0">,
      Field<"SENSE1", 4, 3, ReadWrite, "Input Sense Configuration 1", [
        Enum<"NONE", 0, "No detection">,
        Enum<"RISE", 1, "Rising edge detection">,
        Enum<"FALL", 2, "Falling edge detection">,
        Enum<"BOTH", 3, "Both edges detection">,
        Enum<"HIGH", 4, "High level detection">,
        Enum<"LOW", 5, "Low level detection">,
      ]>,
      Field<"FILTEN1", 7, 1, ReadWrite, "Filter Enable 1">,
      Field<"SENSE2", 8, 3, ReadWrite, "Input Sense Configuration 2", [
        Enum<"NONE", 0, "No detection">,
        Enum<"RISE", 1, "Rising edge detection">,
        Enum<"FALL", 2, "Falling edge detection">,
        Enum<"BOTH", 3, "Both edges detection">,
        Enum<"HIGH", 4, "High level detection">,
        Enum<"LOW", 5, "Low level detection">,
      ]>,
      Field<"FILTEN2", 11, 1, ReadWrite, "Filter Enable 2">,
      Field<"SENSE3", 12, 3, ReadWrite, "Input Sense Configuration 3", [
        Enum<"NONE", 0, "No detection">,
        Enum<"RISE", 1, "Rising edge detection">,
        Enum<"FALL", 2, "Falling edge detection">,
        Enum<"BOTH", 3, "Both edges detection">,
        Enum<"HIGH", 4, "High level detection">,
        Enum<"LOW", 5, "Low level detection">,
      ]>,
      Field<"FILTEN3", 15, 1, ReadWrite, "Filter Enable 3">,
      Field<"SENSE4", 16, 3, ReadWrite, "Input Sense Configuration 4", [
        Enum<"NONE", 0, "No detection">,
        Enum<"RISE", 1, "Rising edge detection">,
        Enum<"FALL", 2, "Falling edge detection">,
        Enum<"BOTH", 3, "Both edges detection">,
        Enum<"HIGH", 4, "High level detection">,
        Enum<"LOW", 5, "Low level detection">,
      ]>,
      Field<"FILTEN4", 19, 1, ReadWrite, "Filter Enable 4">,
      Field<"SENSE5", 20, 3, ReadWrite, "Input Sense Configuration 5", [
        Enum<"NONE", 0, "No detection">,
        Enum<"RISE", 1, "Rising edge detection">,
        Enum<"FALL", 2, "Falling edge detection">,
        Enum<"BOTH", 3, "Both edges detection">,
        Enum<"HIGH", 4, "High level detection">,
        Enum<"LOW", 5, "Low level detection">,
      ]>,
      Field<"FILTEN5", 23, 1, ReadWrite, "Filter Enable 5">,
      Field<"SENSE6", 24, 3, ReadWrite, "Input Sense Configuration 6", [
        Enum<"NONE", 0, "No detection">,
        Enum<"RISE", 1, "Rising edge detection">,
        Enum<"FALL", 2, "Falling edge detection">,
        Enum<"BOTH", 3, "Both edges detection">,
        Enum<"HIGH", 4, "High level detection">,
        Enum<"LOW", 5, "Low level detection">,
      ]>,
      Field<"FILTEN6", 27, 1, ReadWrite, "Filter Enable 6">,
      Field<"SENSE7", 28, 3, ReadWrite, "Input Sense Configuration 7", [
        Enum<"NONE", 0, "No detection">,
        Enum<"RISE", 1, "Rising edge detection">,
        Enum<"FALL", 2, "Falling edge detection">,
        Enum<"BOTH", 3, "Both edges detection">,
        Enum<"HIGH", 4, "High level detection">,
        Enum<"LOW", 5, "Low level detection">,
      ]>,
      Field<"FILTEN7", 31, 1, ReadWrite, "Filter Enable 7">,
    ], "External Interrupt Sense Configuration">,
    Register<"DEBOUNCEN", 0x30, 32, [
      Field<"DEBOUNCEN", 0, 16, ReadWrite, "Debouncer Enable">,
    ], "Debouncer Enable">,
    Register<"DPRESCALER", 0x34, 32, [
      Field<"PRESCALER0", 0, 3, ReadWrite, "Debouncer Prescaler", [
        Enum<"DIV2", 0, "EIC clock divided by 2">,
        Enum<"DIV4", 1, "EIC clock divided by 4">,
        Enum<"DIV8", 2, "EIC clock divided by 8">,
        Enum<"DIV16", 3, "EIC clock divided by 16">,
        Enum<"DIV32", 4, "EIC clock divided by 32">,
        Enum<"DIV64", 5, "EIC clock divided by 64">,
        Enum<"DIV128", 6, "EIC clock divided by 128">,
        Enum<"DIV256", 7, "EIC clock divided by 256">,
      ]>,
      Field<"STATES0", 3, 1, ReadWrite, "Debouncer number of states", [
        Enum<"LFREQ3", 0, "3 low frequency samples">,
        Enum<"LFREQ7", 1, "7 low frequency samples">,
      ]>,
      Field<"PRESCALER1", 4, 3, ReadWrite, "Debouncer Prescaler", [
        Enum<"DIV2", 0, "EIC clock divided by 2">,
        Enum<"DIV4", 1, "EIC clock divided by 4">,
        Enum<"DIV8", 2, "EIC clock divided by 8">,
        Enum<"DIV16", 3, "EIC clock divided by 16">,
        Enum<"DIV32", 4, "EIC clock divided by 32">,
        Enum<"DIV64", 5, "EIC clock divided by 64">,
        Enum<"DIV128", 6, "EIC clock divided by 128">,
        Enum<"DIV256", 7, "EIC clock divided by 256">,
      ]>,
      Field<"STATES1", 7, 1, ReadWrite, "Debouncer number of states", [
        Enum<"LFREQ3", 0, "3 low frequency samples">,
        Enum<"LFREQ7", 1, "7 low frequency samples">,
      ]>,
      Field<"TICKON", 16, 1, ReadWrite, "Pin Sampler frequency selection", [
        Enum<"CLK_GCLK_EIC", 0, "Clocked by GCLK">,
        Enum<"CLK_LFREQ", 1, "Clocked by Low Frequency Clock">,
      ]>,
    ], "Debouncer Prescaler">,
    Register<"PINSTATE", 0x38, 32, [
      Field<"PINSTATE", 0, 16, ReadOnly, "Pin State">,
    ], "Pin State">,
  ];
}

def EIC : PeripheralInstance<"EIC", 0x40002800, EICPeripheral>;

#endif // _PERIPHERALS_ATSAMX5X_EIC_TD
