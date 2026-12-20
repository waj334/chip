#ifndef _PERIPHERALS_ATSAMX5X_COUNT8_TD
#define _PERIPHERALS_ATSAMX5X_COUNT8_TD

include "base.td"

// Writes to the SyncedRegisters below are synchronized to the peripheral
// clock: SYNCBUSY reports the write in progress (datasheet "Write-Synchronized"
// property). Repeated and read-synchronized registers are not marked.
def COUNT8Peripheral : PeripheralType<"COUNT8", "Basic Timer Counter - 8-bit Counter Mode"> {
  let registers = [
    SyncedRegister<"CTRLA", 0x0, 32, WriteSync<"SYNCBUSY", "SWRST|ENABLE", false>, [
      Field<"SWRST", 0, 1, ReadWriteOneToSet, "Software Reset">,
      Field<"ENABLE", 1, 1, ReadWrite, "Enable">,
      Field<"MODE", 2, 2, ReadWrite, "Timer Counter Mode", [
        Enum<"COUNT16", 0, "Counter in 16-bit mode">,
        Enum<"COUNT8", 1, "Counter in 8-bit mode">,
        Enum<"COUNT32", 2, "Counter in 32-bit mode">,
      ]>,
      Field<"PRESCSYNC", 4, 2, ReadWrite, "Prescaler and Counter Synchronization", [
        Enum<"GCLK", 0, "Reload or reset the counter on next generic clock">,
        Enum<"PRESC", 1, "Reload or reset the counter on next prescaler clock">,
        Enum<"RESYNC", 2, "Reload or reset the counter on next generic clock and reset the prescaler counter">,
      ]>,
      Field<"RUNSTDBY", 6, 1, ReadWrite, "Run during Standby">,
      Field<"ONDEMAND", 7, 1, ReadWrite, "Clock On Demand">,
      Field<"PRESCALER", 8, 3, ReadWrite, "Prescaler", [
        Enum<"DIV1", 0, "Prescaler: GCLK_TC">,
        Enum<"DIV2", 1, "Prescaler: GCLK_TC/2">,
        Enum<"DIV4", 2, "Prescaler: GCLK_TC/4">,
        Enum<"DIV8", 3, "Prescaler: GCLK_TC/8">,
        Enum<"DIV16", 4, "Prescaler: GCLK_TC/16">,
        Enum<"DIV64", 5, "Prescaler: GCLK_TC/64">,
        Enum<"DIV256", 6, "Prescaler: GCLK_TC/256">,
        Enum<"DIV1024", 7, "Prescaler: GCLK_TC/1024">,
      ]>,
      Field<"ALOCK", 11, 1, ReadWrite, "Auto Lock">,
      Field<"CAPTEN0", 16, 1, ReadWrite, "Capture Channel 0 Enable">,
      Field<"CAPTEN1", 17, 1, ReadWrite, "Capture Channel 1 Enable">,
      Field<"COPEN0", 20, 1, ReadWrite, "Capture On Pin 0 Enable">,
      Field<"COPEN1", 21, 1, ReadWrite, "Capture On Pin 1 Enable">,
      Field<"CAPTMODE0", 24, 2, ReadWrite, "Capture Mode Channel 0", [
        Enum<"DEFAULT", 0, "Default capture">,
        Enum<"CAPTMIN", 1, "Minimum capture">,
        Enum<"CAPTMAX", 2, "Maximum capture">,
      ]>,
      Field<"CAPTMODE1", 27, 2, ReadWrite, "Capture mode Channel 1", [
        Enum<"DEFAULT", 0, "Default capture">,
        Enum<"CAPTMIN", 1, "Minimum capture">,
        Enum<"CAPTMAX", 2, "Maximum capture">,
      ]>,
    ], "Control A">,
    SyncedRegister<"CTRLBCLR", 0x4, 8, WriteSync<"SYNCBUSY", "CTRLB", false>, [
      Field<"DIR", 0, 1, ReadWriteOneToClear, "Counter Direction">,
      Field<"LUPD", 1, 1, ReadWriteOneToClear, "Lock Update">,
      Field<"ONESHOT", 2, 1, ReadWriteOneToClear, "One-Shot on Counter">,
      Field<"CMD", 5, 3, ReadWriteOneToClear, "Command", [
        Enum<"NONE", 0, "No action">,
        Enum<"RETRIGGER", 1, "Force a start, restart or retrigger">,
        Enum<"STOP", 2, "Force a stop">,
        Enum<"UPDATE", 3, "Force update of double-buffered register">,
        Enum<"READSYNC", 4, "Force a read synchronization of COUNT">,
        Enum<"DMAOS", 5, "One-shot DMA trigger">,
      ]>,
    ], "Control B Clear">,
    SyncedRegister<"CTRLBSET", 0x5, 8, WriteSync<"SYNCBUSY", "CTRLB", false>, [
      Field<"DIR", 0, 1, ReadWriteOneToSet, "Counter Direction">,
      Field<"LUPD", 1, 1, ReadWriteOneToSet, "Lock Update">,
      Field<"ONESHOT", 2, 1, ReadWriteOneToSet, "One-Shot on Counter">,
      Field<"CMD", 5, 3, ReadWriteOneToSet, "Command", [
        Enum<"NONE", 0, "No action">,
        Enum<"RETRIGGER", 1, "Force a start, restart or retrigger">,
        Enum<"STOP", 2, "Force a stop">,
        Enum<"UPDATE", 3, "Force update of double-buffered register">,
        Enum<"READSYNC", 4, "Force a read synchronization of COUNT">,
        Enum<"DMAOS", 5, "One-shot DMA trigger">,
      ]>,
    ], "Control B Set">,
    Register<"EVCTRL", 0x6, 16, [
      Field<"EVACT", 0, 3, ReadWrite, "Event Action", [
        Enum<"OFF", 0, "Event action disabled">,
        Enum<"RETRIGGER", 1, "Start, restart or retrigger TC on event">,
        Enum<"COUNT", 2, "Count on event">,
        Enum<"START", 3, "Start TC on event">,
        Enum<"STAMP", 4, "Time stamp capture">,
        Enum<"PPW", 5, "Period catured in CC0, pulse width in CC1">,
        Enum<"PWP", 6, "Period catured in CC1, pulse width in CC0">,
        Enum<"PW", 7, "Pulse width capture">,
      ]>,
      Field<"TCINV", 4, 1, ReadWrite, "TC Event Input Polarity">,
      Field<"TCEI", 5, 1, ReadWrite, "TC Event Enable">,
      Field<"OVFEO", 8, 1, ReadWrite, "Event Output Enable">,
      Field<"MCEO0", 12, 1, ReadWrite, "MC Event Output Enable 0">,
      Field<"MCEO1", 13, 1, ReadWrite, "MC Event Output Enable 1">,
    ], "Event Control">,
    Register<"INTENCLR", 0x8, 8, [
      Field<"OVF", 0, 1, ReadWriteOneToClear, "OVF Interrupt Disable">,
      Field<"ERR", 1, 1, ReadWriteOneToClear, "ERR Interrupt Disable">,
      Field<"MC0", 4, 1, ReadWriteOneToClear, "MC Interrupt Disable 0">,
      Field<"MC1", 5, 1, ReadWriteOneToClear, "MC Interrupt Disable 1">,
    ], "Interrupt Enable Clear">,
    Register<"INTENSET", 0x9, 8, [
      Field<"OVF", 0, 1, ReadWriteOneToSet, "OVF Interrupt Enable">,
      Field<"ERR", 1, 1, ReadWriteOneToSet, "ERR Interrupt Enable">,
      Field<"MC0", 4, 1, ReadWriteOneToSet, "MC Interrupt Enable 0">,
      Field<"MC1", 5, 1, ReadWriteOneToSet, "MC Interrupt Enable 1">,
    ], "Interrupt Enable Set">,
    Register<"INTFLAG", 0xa, 8, [
      Field<"OVF", 0, 1, ReadWriteOneToClear, "OVF Interrupt Flag">,
      Field<"ERR", 1, 1, ReadWriteOneToClear, "ERR Interrupt Flag">,
      Field<"MC0", 4, 1, ReadWriteOneToClear, "MC Interrupt Flag 0">,
      Field<"MC1", 5, 1, ReadWriteOneToClear, "MC Interrupt Flag 1">,
    ], "Interrupt Flag Status and Clear">,
    SyncedRegister<"STATUS", 0xb, 8, WriteSync<"SYNCBUSY", "STATUS", false>, [
      Field<"STOP", 0, 1, Read, "Stop Status Flag">,
      Field<"SLAVE", 1, 1, Read, "Slave Status Flag">,
      Field<"PERBUFV", 3, 1, ReadWriteOneToClear, "Synchronization Busy Status">,
      Field<"CCBUFV0", 4, 1, ReadWriteOneToClear, "Compare channel buffer 0 valid">,
      Field<"CCBUFV1", 5, 1, ReadWriteOneToClear, "Compare channel buffer 1 valid">,
    ], "Status">,
    Register<"WAVE", 0xc, 8, [
      Field<"WAVEGEN", 0, 2, ReadWrite, "Waveform Generation Mode", [
        Enum<"NFRQ", 0, "Normal frequency">,
        Enum<"MFRQ", 1, "Match frequency">,
        Enum<"NPWM", 2, "Normal PWM">,
        Enum<"MPWM", 3, "Match PWM">,
      ]>,
    ], "Waveform Generation Control">,
    Register<"DRVCTRL", 0xd, 8, [
      Field<"INVEN0", 0, 1, ReadWrite, "Output Waveform Invert Enable 0">,
      Field<"INVEN1", 1, 1, ReadWrite, "Output Waveform Invert Enable 1">,
    ], "Control C">,
    Register<"DBGCTRL", 0xf, 8, [
      Field<"DBGRUN", 0, 1, ReadWrite, "Run During Debug">,
    ], "Debug Control">,
    Register<"SYNCBUSY", 0x10, 32, [
      Field<"SWRST", 0, 1, ReadOnly, "swrst">,
      Field<"ENABLE", 1, 1, ReadOnly, "enable">,
      Field<"CTRLB", 2, 1, ReadOnly, "CTRLB">,
      Field<"STATUS", 3, 1, ReadOnly, "STATUS">,
      Field<"COUNT", 4, 1, ReadOnly, "Counter">,
      Field<"PER", 5, 1, ReadOnly, "Period">,
      Field<"CC0", 6, 1, ReadOnly, "Compare Channel 0">,
      Field<"CC1", 7, 1, ReadOnly, "Compare Channel 1">,
    ], "Synchronization Status">,
    SyncedRegister<"COUNT", 0x14, 8, WriteSync<"SYNCBUSY", "COUNT", false>, [
      Field<"COUNT", 0, 8, ReadWrite, "Counter Value">,
    ], "COUNT8 Count">,
    SyncedRegister<"PER", 0x1b, 8, WriteSync<"SYNCBUSY", "PER", false>, [
      Field<"PER", 0, 8, ReadWrite, "Period Value">,
    ], "COUNT8 Period">,
    RepeatingRegister<"CC", 2, 0x1c, 8, [
      Field<"CC", 0, 8, ReadWrite, "Counter/Compare Value">,
    ], "COUNT8 Compare and Capture">,
    Register<"PERBUF", 0x2f, 8, [
      Field<"PERBUF", 0, 8, ReadWrite, "Period Buffer Value">,
    ], "COUNT8 Period Buffer">,
    RepeatingRegister<"CCBUF", 2, 0x30, 8, [
      Field<"CCBUF", 0, 8, ReadWrite, "Counter/Compare Buffer Value">,
    ], "COUNT8 Compare and Capture Buffer">,
  ];
}

def COUNT80 : PeripheralInstance<"COUNT80", 0x40003800, COUNT8Peripheral>;
def COUNT81 : PeripheralInstance<"COUNT81", 0x40003c00, COUNT8Peripheral>;
def COUNT82 : PeripheralInstance<"COUNT82", 0x4101a000, COUNT8Peripheral>;
def COUNT83 : PeripheralInstance<"COUNT83", 0x4101c000, COUNT8Peripheral>;
def COUNT84 : PeripheralInstance<"COUNT84", 0x42001400, COUNT8Peripheral>;
def COUNT85 : PeripheralInstance<"COUNT85", 0x42001800, COUNT8Peripheral>;
def COUNT86 : PeripheralInstance<"COUNT86", 0x43001400, COUNT8Peripheral>;
def COUNT87 : PeripheralInstance<"COUNT87", 0x43001800, COUNT8Peripheral>;
def COUNT8Group : PeripheralGroup<[ COUNT80, COUNT81, COUNT82, COUNT83, COUNT84, COUNT85, COUNT86, COUNT87 ]>;

#endif // _PERIPHERALS_ATSAMX5X_COUNT8_TD
