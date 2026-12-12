#ifndef _PERIPHERALS_ADC_TD
#define _PERIPHERALS_ADC_TD

include "base.td"

def ADCPeripheral : PeripheralType<"ADC", "Control and data interface to SAR ADC"> {
  let accessWidth = 32;
  let registers = [
    Register<"CS", 0x0, 32, [
      Field<"EN", 0, 1, ReadWrite, "Power on ADC and enable its clock. 1 - enabled. 0 - disabled.">,
      Field<"TS_EN", 1, 1, ReadWrite, "Power on temperature sensor. 1 - enabled. 0 - disabled.">,
      Field<"START_ONCE", 2, 1, ReadWriteOneToSet, "Start a single conversion. Self-clearing. Ignored if start_many is asserted.">,
      Field<"START_MANY", 3, 1, ReadWrite, "Continuously perform conversions whilst this bit is 1. A new conversion will start immediately after the previous finishes.">,
      Field<"READY", 8, 1, Read, "1 if the ADC is ready to start a new conversion. Implies any previous conversion has completed. 0 whilst conversion in progress.">,
      Field<"ERR", 9, 1, Read, "The most recent ADC conversion encountered an error; result is undefined or noisy.">,
      Field<"ERR_STICKY", 10, 1, ReadWriteOneToClear, "Some past ADC conversion encountered an error. Write 1 to clear.">,
      Field<"AINSEL", 12, 4, ReadWrite, "Select analog mux input. Updated automatically in round-robin mode. This is corrected for the package option so only ADC channels which are bonded are available, and in the correct order">,
      Field<"RROBIN", 16, 9, ReadWrite, "Round-robin sampling. 1 bit per channel. Set all bits to 0 to disable. Otherwise, the ADC will cycle through each enabled channel in a round-robin fashion. The first channel to be sampled will be the one currently indicated by AINSEL. AINSEL will be updated after each conversion with the newly-selected channel.">,
    ], "ADC Control and Status">,
    Register<"RESULT", 0x4, 32, [
      Field<"RESULT", 0, 12, Read>,
    ], "Result of most recent ADC conversion">,
    Register<"FCS", 0x8, 32, [
      Field<"EN", 0, 1, ReadWrite, "If 1: write result to the FIFO after each conversion.">,
      Field<"SHIFT", 1, 1, ReadWrite, "If 1: FIFO results are right-shifted to be one byte in size. Enables DMA to byte buffers.">,
      Field<"ERR", 2, 1, ReadWrite, "If 1: conversion error bit appears in the FIFO alongside the result">,
      Field<"DREQ_EN", 3, 1, ReadWrite, "If 1: assert DMA requests when FIFO contains data">,
      Field<"EMPTY", 8, 1, Read>,
      Field<"FULL", 9, 1, Read>,
      Field<"UNDER", 10, 1, ReadWriteOneToClear, "1 if the FIFO has been underflowed. Write 1 to clear.">,
      Field<"OVER", 11, 1, ReadWriteOneToClear, "1 if the FIFO has been overflowed. Write 1 to clear.">,
      Field<"LEVEL", 16, 4, Read, "The number of conversion results currently waiting in the FIFO">,
      Field<"THRESH", 24, 4, ReadWrite, "DREQ/IRQ asserted when level >= threshold">,
    ], "FIFO control and status">,
    Register<"FIFO", 0xc, 32, [
      Field<"VAL", 0, 12, ReadClear>,
      Field<"ERR", 15, 1, ReadClear, "1 if this particular sample experienced a conversion error. Remains in the same location if the sample is shifted.">,
    ], "Conversion result FIFO">,
    Register<"DIV", 0x10, 32, [
      Field<"FRAC", 0, 8, ReadWrite, "Fractional part of clock divisor. First-order delta-sigma.">,
      Field<"INT", 8, 16, ReadWrite, "Integer part of clock divisor.">,
    ], "Clock divider. If non-zero, CS_START_MANY will start conversions at regular intervals rather than back-to-back. The divider is reset when either of these fields are written. Total period is 1 + INT + FRAC / 256">,
    Register<"INTR", 0x14, 32, [
      Field<"FIFO", 0, 1, Read, "Triggered when the sample FIFO reaches a certain level. This level can be programmed via the FCS_THRESH field.">,
    ], "Raw Interrupts">,
    Register<"INTE", 0x18, 32, [
      Field<"FIFO", 0, 1, ReadWrite, "Triggered when the sample FIFO reaches a certain level. This level can be programmed via the FCS_THRESH field.">,
    ], "Interrupt Enable">,
    Register<"INTF", 0x1c, 32, [
      Field<"FIFO", 0, 1, ReadWrite, "Triggered when the sample FIFO reaches a certain level. This level can be programmed via the FCS_THRESH field.">,
    ], "Interrupt Force">,
    Register<"INTS", 0x20, 32, [
      Field<"FIFO", 0, 1, Read, "Triggered when the sample FIFO reaches a certain level. This level can be programmed via the FCS_THRESH field.">,
    ], "Interrupt status after masking & forcing">,
  ];
}

class ADCInstance<string Name, int Base> : PeripheralInstance<Name, Base, ADCPeripheral>;
def ADC : ADCInstance<"ADC", 0x400a0000>;

#endif // _PERIPHERALS_ADC_TD
