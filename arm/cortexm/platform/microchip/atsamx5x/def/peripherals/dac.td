#ifndef _PERIPHERALS_ATSAMX5X_DAC_TD
#define _PERIPHERALS_ATSAMX5X_DAC_TD

include "base.td"

// Writes to the SyncedRegisters below are synchronized to the peripheral
// clock: SYNCBUSY reports the write in progress (datasheet "Write-Synchronized"
// property). Repeated and read-synchronized registers are not marked.
def DACPeripheral : PeripheralType<"DAC", "Digital-to-Analog Converter"> {
  let registers = [
    SyncedRegister<"CTRLA", 0x0, 8, WriteSync<"SYNCBUSY", "SWRST|ENABLE", false>, [
      Field<"SWRST", 0, 1, ReadWriteOneToSet, "Software Reset">,
      Field<"ENABLE", 1, 1, ReadWrite, "Enable DAC Controller">,
    ], "Control A">,
    Register<"CTRLB", 0x1, 8, [
      Field<"DIFF", 0, 1, ReadWrite, "Differential mode enable">,
      Field<"REFSEL", 1, 2, ReadWrite, "Reference Selection for DAC0/1", [
        Enum<"VREFPU", 0, "External reference unbuffered">,
        Enum<"VDDANA", 1, "Analog supply">,
        Enum<"VREFPB", 2, "External reference buffered">,
        Enum<"INTREF", 3, "Internal bandgap reference">,
      ]>,
    ], "Control B">,
    Register<"EVCTRL", 0x2, 8, [
      Field<"STARTEI0", 0, 1, ReadWrite, "Start Conversion Event Input DAC 0">,
      Field<"STARTEI1", 1, 1, ReadWrite, "Start Conversion Event Input DAC 1">,
      Field<"EMPTYEO0", 2, 1, ReadWrite, "Data Buffer Empty Event Output DAC 0">,
      Field<"EMPTYEO1", 3, 1, ReadWrite, "Data Buffer Empty Event Output DAC 1">,
      Field<"INVEI0", 4, 1, ReadWrite, "Enable Invertion of DAC 0 input event">,
      Field<"INVEI1", 5, 1, ReadWrite, "Enable Invertion of DAC 1 input event">,
      Field<"RESRDYEO0", 6, 1, ReadWrite, "Result Ready Event Output 0">,
      Field<"RESRDYEO1", 7, 1, ReadWrite, "Result Ready Event Output 1">,
    ], "Event Control">,
    Register<"INTENCLR", 0x4, 8, [
      Field<"UNDERRUN0", 0, 1, ReadWriteOneToClear, "Underrun 0 Interrupt Enable">,
      Field<"UNDERRUN1", 1, 1, ReadWriteOneToClear, "Underrun 1 Interrupt Enable">,
      Field<"EMPTY0", 2, 1, ReadWriteOneToClear, "Data Buffer 0 Empty Interrupt Enable">,
      Field<"EMPTY1", 3, 1, ReadWriteOneToClear, "Data Buffer 1 Empty Interrupt Enable">,
      Field<"RESRDY0", 4, 1, ReadWriteOneToClear, "Result 0 Ready Interrupt Enable">,
      Field<"RESRDY1", 5, 1, ReadWriteOneToClear, "Result 1 Ready Interrupt Enable">,
      Field<"OVERRUN0", 6, 1, ReadWriteOneToClear, "Overrun 0 Interrupt Enable">,
      Field<"OVERRUN1", 7, 1, ReadWriteOneToClear, "Overrun 1 Interrupt Enable">,
    ], "Interrupt Enable Clear">,
    Register<"INTENSET", 0x5, 8, [
      Field<"UNDERRUN0", 0, 1, ReadWriteOneToSet, "Underrun 0 Interrupt Enable">,
      Field<"UNDERRUN1", 1, 1, ReadWriteOneToSet, "Underrun 1 Interrupt Enable">,
      Field<"EMPTY0", 2, 1, ReadWriteOneToSet, "Data Buffer 0 Empty Interrupt Enable">,
      Field<"EMPTY1", 3, 1, ReadWriteOneToSet, "Data Buffer 1 Empty Interrupt Enable">,
      Field<"RESRDY0", 4, 1, ReadWriteOneToSet, "Result 0 Ready Interrupt Enable">,
      Field<"RESRDY1", 5, 1, ReadWriteOneToSet, "Result 1 Ready Interrupt Enable">,
      Field<"OVERRUN0", 6, 1, ReadWriteOneToSet, "Overrun 0 Interrupt Enable">,
      Field<"OVERRUN1", 7, 1, ReadWriteOneToSet, "Overrun 1 Interrupt Enable">,
    ], "Interrupt Enable Set">,
    Register<"INTFLAG", 0x6, 8, [
      Field<"UNDERRUN0", 0, 1, ReadWriteOneToClear, "Result 0 Underrun">,
      Field<"UNDERRUN1", 1, 1, ReadWriteOneToClear, "Result 1 Underrun">,
      Field<"EMPTY0", 2, 1, ReadWriteOneToClear, "Data Buffer 0 Empty">,
      Field<"EMPTY1", 3, 1, ReadWriteOneToClear, "Data Buffer 1 Empty">,
      Field<"RESRDY0", 4, 1, ReadWriteOneToClear, "Result 0 Ready">,
      Field<"RESRDY1", 5, 1, ReadWriteOneToClear, "Result 1 Ready">,
      Field<"OVERRUN0", 6, 1, ReadWriteOneToClear, "Result 0 Overrun">,
      Field<"OVERRUN1", 7, 1, ReadWriteOneToClear, "Result 1 Overrun">,
    ], "Interrupt Flag Status and Clear">,
    Register<"STATUS", 0x7, 8, [
      Field<"READY0", 0, 1, ReadOnly, "DAC 0 Startup Ready">,
      Field<"READY1", 1, 1, ReadOnly, "DAC 1 Startup Ready">,
      Field<"EOC0", 2, 1, ReadOnly, "DAC 0 End of Conversion">,
      Field<"EOC1", 3, 1, ReadOnly, "DAC 1 End of Conversion">,
    ], "Status">,
    Register<"SYNCBUSY", 0x8, 32, [
      Field<"SWRST", 0, 1, ReadOnly, "Software Reset">,
      Field<"ENABLE", 1, 1, ReadOnly, "DAC Enable Status">,
      Field<"DATA0", 2, 1, ReadOnly, "Data DAC 0">,
      Field<"DATA1", 3, 1, ReadOnly, "Data DAC 1">,
      Field<"DATABUF0", 4, 1, ReadOnly, "Data Buffer DAC 0">,
      Field<"DATABUF1", 5, 1, ReadOnly, "Data Buffer DAC 1">,
    ], "Synchronization Busy">,
    RepeatingRegister<"DACCTRL", 2, 0xc, 16, [
      Field<"LEFTADJ", 0, 1, ReadWrite, "Left Adjusted Data">,
      Field<"ENABLE", 1, 1, ReadWrite, "Enable DAC0">,
      Field<"CCTRL", 2, 2, ReadWrite, "Current Control", [
        Enum<"CC100K", 0, "100kSPS">,
        Enum<"CC1M", 1, "500kSPS">,
        Enum<"CC12M", 2, "1MSPS">,
      ]>,
      Field<"FEXT", 5, 1, ReadWrite, "Standalone Filter">,
      Field<"RUNSTDBY", 6, 1, ReadWrite, "Run in Standby">,
      Field<"DITHER", 7, 1, ReadWrite, "Dithering Mode">,
      Field<"REFRESH", 8, 4, ReadWrite, "Refresh period", [
        Enum<"REFRESH_0", 0, "Do not Refresh">,
        Enum<"REFRESH_1", 1, "Refresh every 30 us">,
        Enum<"REFRESH_2", 2, "Refresh every 60 us">,
        Enum<"REFRESH_3", 3, "Refresh every 90 us">,
        Enum<"REFRESH_4", 4, "Refresh every 120 us">,
        Enum<"REFRESH_5", 5, "Refresh every 150 us">,
        Enum<"REFRESH_6", 6, "Refresh every 180 us">,
        Enum<"REFRESH_7", 7, "Refresh every 210 us">,
        Enum<"REFRESH_8", 8, "Refresh every 240 us">,
        Enum<"REFRESH_9", 9, "Refresh every 270 us">,
        Enum<"REFRESH_10", 10, "Refresh every 300 us">,
        Enum<"REFRESH_11", 11, "Refresh every 330 us">,
        Enum<"REFRESH_12", 12, "Refresh every 360 us">,
        Enum<"REFRESH_13", 13, "Refresh every 390 us">,
        Enum<"REFRESH_14", 14, "Refresh every 420 us">,
        Enum<"REFRESH_15", 15, "Refresh every 450 us">,
      ]>,
      Field<"OSR", 13, 3, ReadWrite, "Sampling Rate", [
        Enum<"OSR_1", 0, "No Over Sampling">,
        Enum<"OSR_2", 1, "2x Over Sampling Ratio">,
        Enum<"OSR_4", 2, "4x Over Sampling Ratio">,
        Enum<"OSR_8", 3, "8x Over Sampling Ratio">,
        Enum<"OSR_16", 4, "16x Over Sampling Ratio">,
        Enum<"OSR_32", 5, "32x Over Sampling Ratio">,
      ]>,
    ], "DAC n Control">,
    RepeatingRegister<"DATA", 2, 0x10, 16, [
      Field<"DATA", 0, 16, WriteOnly, "DAC0 Data">,
    ], "DAC n Data">,
    RepeatingRegister<"DATABUF", 2, 0x14, 16, [
      Field<"DATABUF", 0, 16, WriteOnly, "DAC0 Data Buffer">,
    ], "DAC n Data Buffer">,
    Register<"DBGCTRL", 0x18, 8, [
      Field<"DBGRUN", 0, 1, ReadWrite, "Debug Run">,
    ], "Debug Control">,
    RepeatingRegister<"RESULT", 2, 0x1c, 16, [
      Field<"RESULT", 0, 16, ReadOnly, "Filter Result">,
    ], "Filter Result">,
  ];
}

def DAC : PeripheralInstance<"DAC", 0x43002400, DACPeripheral>;

#endif // _PERIPHERALS_ATSAMX5X_DAC_TD
