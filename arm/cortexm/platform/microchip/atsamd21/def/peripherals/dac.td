#ifndef _PERIPHERALS_ATSAMD21_DAC_TD
#define _PERIPHERALS_ATSAMD21_DAC_TD

include "base.td"

def DACPeripheral : PeripheralType<"DAC", "Digital Analog Converter"> {
  let registers = [
    Register<"CTRLA", 0x0, 8, [
      Field<"SWRST", 0, 1, ReadWriteOneToSet, "Software Reset">,
      Field<"ENABLE", 1, 1, ReadWrite, "Enable">,
      Field<"RUNSTDBY", 2, 1, ReadWrite, "Run in Standby">,
    ], "Control A">,
    Register<"CTRLB", 0x1, 8, [
      Field<"EOEN", 0, 1, ReadWrite, "External Output Enable">,
      Field<"IOEN", 1, 1, ReadWrite, "Internal Output Enable">,
      Field<"LEFTADJ", 2, 1, ReadWrite, "Left Adjusted Data">,
      Field<"VPD", 3, 1, ReadWrite, "Voltage Pump Disable">,
      Field<"BDWP", 4, 1, ReadWrite, "Bypass DATABUF Write Protection">,
      Field<"REFSEL", 6, 2, ReadWrite, "Reference Selection", [
        Enum<"INT1V", 0, "Internal 1.0V reference">,
        Enum<"AVCC", 1, "AVCC">,
        Enum<"VREFP", 2, "External reference">,
      ]>,
    ], "Control B">,
    Register<"EVCTRL", 0x2, 8, [
      Field<"STARTEI", 0, 1, ReadWrite, "Start Conversion Event Input">,
      Field<"EMPTYEO", 1, 1, ReadWrite, "Data Buffer Empty Event Output">,
    ], "Event Control">,
    Register<"INTENCLR", 0x4, 8, [
      Field<"UNDERRUN", 0, 1, ReadWriteOneToClear, "Underrun Interrupt Enable">,
      Field<"EMPTY", 1, 1, ReadWriteOneToClear, "Data Buffer Empty Interrupt Enable">,
      Field<"SYNCRDY", 2, 1, ReadWriteOneToClear, "Synchronization Ready Interrupt Enable">,
    ], "Interrupt Enable Clear">,
    Register<"INTENSET", 0x5, 8, [
      Field<"UNDERRUN", 0, 1, ReadWriteOneToSet, "Underrun Interrupt Enable">,
      Field<"EMPTY", 1, 1, ReadWriteOneToSet, "Data Buffer Empty Interrupt Enable">,
      Field<"SYNCRDY", 2, 1, ReadWriteOneToSet, "Synchronization Ready Interrupt Enable">,
    ], "Interrupt Enable Set">,
    Register<"INTFLAG", 0x6, 8, [
      Field<"UNDERRUN", 0, 1, ReadWriteOneToClear, "Underrun">,
      Field<"EMPTY", 1, 1, ReadWriteOneToClear, "Data Buffer Empty">,
      Field<"SYNCRDY", 2, 1, ReadWriteOneToClear, "Synchronization Ready">,
    ], "Interrupt Flag Status and Clear">,
    Register<"STATUS", 0x7, 8, [
      Field<"SYNCBUSY", 7, 1, ReadOnly, "Synchronization Busy Status">,
    ], "Status">,
    Register<"DATA", 0x8, 16, [
      Field<"DATA", 0, 16, ReadWrite, "Data value to be converted">,
    ], "Data">,
    Register<"DATABUF", 0xc, 16, [
      Field<"DATABUF", 0, 16, ReadWrite, "Data Buffer">,
    ], "Data Buffer">,
  ];
}

def DAC : PeripheralInstance<"DAC", 0x42004800, DACPeripheral>;

#endif // _PERIPHERALS_ATSAMD21_DAC_TD
