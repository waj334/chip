#ifndef _PERIPHERALS_ATSAMD21_COUNT8_TD
#define _PERIPHERALS_ATSAMD21_COUNT8_TD

include "base.td"

def COUNT8Peripheral : PeripheralType<"COUNT8", "Basic Timer Counter - 8-bit Counter Mode"> {
  let registers = [
    Register<"CTRLA", 0x0, 16, [
      Field<"SWRST", 0, 1, ReadWriteOneToSet, "Software Reset">,
      Field<"ENABLE", 1, 1, ReadWrite, "Enable">,
      Field<"MODE", 2, 2, ReadWrite, "TC Mode", [
        Enum<"COUNT16", 0, "Counter in 16-bit mode">,
        Enum<"COUNT8", 1, "Counter in 8-bit mode">,
        Enum<"COUNT32", 2, "Counter in 32-bit mode">,
      ]>,
      Field<"WAVEGEN", 5, 2, ReadWrite, "Waveform Generation Operation", [
        Enum<"NFRQ", 0, "">,
        Enum<"MFRQ", 1, "">,
        Enum<"NPWM", 2, "">,
        Enum<"MPWM", 3, "">,
      ]>,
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
      Field<"RUNSTDBY", 11, 1, ReadWrite, "Run in Standby">,
      Field<"PRESCSYNC", 12, 2, ReadWrite, "Prescaler and Counter Synchronization", [
        Enum<"GCLK", 0, "Reload or reset the counter on next generic clock">,
        Enum<"PRESC", 1, "Reload or reset the counter on next prescaler clock">,
        Enum<"RESYNC", 2, "Reload or reset the counter on next generic clock. Reset the prescaler counter">,
      ]>,
    ], "Control A">,
    Register<"READREQ", 0x2, 16, [
      Field<"ADDR", 0, 5, ReadWrite, "Address">,
      Field<"RCONT", 14, 1, ReadWrite, "Read Continuously">,
      Field<"RREQ", 15, 1, ReadWrite, "Read Request">,
    ], "Read Request">,
    Register<"CTRLBCLR", 0x4, 8, [
      Field<"DIR", 0, 1, ReadWriteOneToClear, "Counter Direction">,
      Field<"ONESHOT", 2, 1, ReadWriteOneToClear, "One-Shot">,
      Field<"CMD", 6, 2, ReadWriteOneToClear, "Command", [
        Enum<"NONE", 0, "No action">,
        Enum<"RETRIGGER", 1, "Force a start, restart or retrigger">,
        Enum<"STOP", 2, "Force a stop">,
      ]>,
    ], "Control B Clear">,
    Register<"CTRLBSET", 0x5, 8, [
      Field<"DIR", 0, 1, ReadWriteOneToSet, "Counter Direction">,
      Field<"ONESHOT", 2, 1, ReadWriteOneToSet, "One-Shot">,
      Field<"CMD", 6, 2, ReadWriteOneToSet, "Command", [
        Enum<"NONE", 0, "No action">,
        Enum<"RETRIGGER", 1, "Force a start, restart or retrigger">,
        Enum<"STOP", 2, "Force a stop">,
      ]>,
    ], "Control B Set">,
    Register<"CTRLC", 0x6, 8, [
      Field<"INVEN0", 0, 1, ReadWrite, "Output Waveform 0 Invert Enable">,
      Field<"INVEN1", 1, 1, ReadWrite, "Output Waveform 1 Invert Enable">,
      Field<"CPTEN0", 4, 1, ReadWrite, "Capture Channel 0 Enable">,
      Field<"CPTEN1", 5, 1, ReadWrite, "Capture Channel 1 Enable">,
    ], "Control C">,
    Register<"DBGCTRL", 0x8, 8, [
      Field<"DBGRUN", 0, 1, ReadWrite, "Debug Run Mode">,
    ], "Debug Control">,
    Register<"EVCTRL", 0xa, 16, [
      Field<"EVACT", 0, 3, ReadWrite, "Event Action", [
        Enum<"OFF", 0, "Event action disabled">,
        Enum<"RETRIGGER", 1, "Start, restart or retrigger TC on event">,
        Enum<"COUNT", 2, "Count on event">,
        Enum<"START", 3, "Start TC on event">,
        Enum<"PPW", 5, "Period captured in CC0, pulse width in CC1">,
        Enum<"PWP", 6, "Period captured in CC1, pulse width in CC0">,
      ]>,
      Field<"TCINV", 4, 1, ReadWrite, "TC Inverted Event Input">,
      Field<"TCEI", 5, 1, ReadWrite, "TC Event Input">,
      Field<"OVFEO", 8, 1, ReadWrite, "Overflow/Underflow Event Output Enable">,
      Field<"MCEO0", 12, 1, ReadWrite, "Match or Capture Channel 0 Event Output Enable">,
      Field<"MCEO1", 13, 1, ReadWrite, "Match or Capture Channel 1 Event Output Enable">,
    ], "Event Control">,
    Register<"INTENCLR", 0xc, 8, [
      Field<"OVF", 0, 1, ReadWriteOneToClear, "Overflow Interrupt Enable">,
      Field<"ERR", 1, 1, ReadWriteOneToClear, "Error Interrupt Enable">,
      Field<"SYNCRDY", 3, 1, ReadWriteOneToClear, "Synchronization Ready Interrupt Enable">,
      Field<"MC0", 4, 1, ReadWriteOneToClear, "Match or Capture Channel 0 Interrupt Enable">,
      Field<"MC1", 5, 1, ReadWriteOneToClear, "Match or Capture Channel 1 Interrupt Enable">,
    ], "Interrupt Enable Clear">,
    Register<"INTENSET", 0xd, 8, [
      Field<"OVF", 0, 1, ReadWriteOneToSet, "Overflow Interrupt Enable">,
      Field<"ERR", 1, 1, ReadWriteOneToSet, "Error Interrupt Enable">,
      Field<"SYNCRDY", 3, 1, ReadWriteOneToSet, "Synchronization Ready Interrupt Enable">,
      Field<"MC0", 4, 1, ReadWriteOneToSet, "Match or Capture Channel 0 Interrupt Enable">,
      Field<"MC1", 5, 1, ReadWriteOneToSet, "Match or Capture Channel 1 Interrupt Enable">,
    ], "Interrupt Enable Set">,
    Register<"INTFLAG", 0xe, 8, [
      Field<"OVF", 0, 1, ReadWriteOneToClear, "Overflow">,
      Field<"ERR", 1, 1, ReadWriteOneToClear, "Error">,
      Field<"SYNCRDY", 3, 1, ReadWriteOneToClear, "Synchronization Ready">,
      Field<"MC0", 4, 1, ReadWriteOneToClear, "Match or Capture Channel 0">,
      Field<"MC1", 5, 1, ReadWriteOneToClear, "Match or Capture Channel 1">,
    ], "Interrupt Flag Status and Clear">,
    Register<"STATUS", 0xf, 8, [
      Field<"STOP", 3, 1, ReadOnly, "Stop">,
      Field<"SLAVE", 4, 1, ReadOnly, "Slave">,
      Field<"SYNCBUSY", 7, 1, ReadOnly, "Synchronization Busy">,
    ], "Status">,
    Register<"COUNT", 0x10, 8, [
      Field<"COUNT", 0, 8, ReadWrite, "Counter Value">,
    ], "COUNT8 Counter Value">,
    Register<"PER", 0x14, 8, [
      Field<"PER", 0, 8, ReadWrite, "Period Value">,
    ], "COUNT8 Period Value">,
    RepeatingRegister<"CC", 2, 0x18, 8, [
      Field<"CC", 0, 8, ReadWrite, "Compare/Capture Value">,
    ], "COUNT8 Compare/Capture">,
  ];
}

def COUNT80 : PeripheralInstance<"COUNT80", 0x42002c00, COUNT8Peripheral>;
def COUNT81 : PeripheralInstance<"COUNT81", 0x42003000, COUNT8Peripheral>;
def COUNT82 : PeripheralInstance<"COUNT82", 0x42003400, COUNT8Peripheral>;
def COUNT83 : PeripheralInstance<"COUNT83", 0x42003800, COUNT8Peripheral>;
def COUNT84 : PeripheralInstance<"COUNT84", 0x42003c00, COUNT8Peripheral>;
def COUNT8Group : PeripheralGroup<[ COUNT80, COUNT81, COUNT82, COUNT83, COUNT84 ]>;

#endif // _PERIPHERALS_ATSAMD21_COUNT8_TD
