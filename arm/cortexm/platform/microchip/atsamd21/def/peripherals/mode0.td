#ifndef _PERIPHERALS_ATSAMD21_MODE0_TD
#define _PERIPHERALS_ATSAMD21_MODE0_TD

include "base.td"

def MODE0Peripheral : PeripheralType<"MODE0", "Real-Time Counter - 32-bit Counter with Single 32-bit Compare"> {
  let registers = [
    Register<"CTRL", 0x0, 16, [
      Field<"SWRST", 0, 1, ReadWriteOneToSet, "Software Reset">,
      Field<"ENABLE", 1, 1, ReadWrite, "Enable">,
      Field<"MODE", 2, 2, ReadWrite, "Operating Mode", [
        Enum<"COUNT32", 0, "Mode 0: 32-bit Counter">,
        Enum<"COUNT16", 1, "Mode 1: 16-bit Counter">,
        Enum<"CLOCK", 2, "Mode 2: Clock/Calendar">,
      ]>,
      Field<"MATCHCLR", 7, 1, ReadWrite, "Clear on Match">,
      Field<"PRESCALER", 8, 4, ReadWrite, "Prescaler", [
        Enum<"DIV1", 0, "CLK_RTC_CNT = GCLK_RTC/1">,
        Enum<"DIV2", 1, "CLK_RTC_CNT = GCLK_RTC/2">,
        Enum<"DIV4", 2, "CLK_RTC_CNT = GCLK_RTC/4">,
        Enum<"DIV8", 3, "CLK_RTC_CNT = GCLK_RTC/8">,
        Enum<"DIV16", 4, "CLK_RTC_CNT = GCLK_RTC/16">,
        Enum<"DIV32", 5, "CLK_RTC_CNT = GCLK_RTC/32">,
        Enum<"DIV64", 6, "CLK_RTC_CNT = GCLK_RTC/64">,
        Enum<"DIV128", 7, "CLK_RTC_CNT = GCLK_RTC/128">,
        Enum<"DIV256", 8, "CLK_RTC_CNT = GCLK_RTC/256">,
        Enum<"DIV512", 9, "CLK_RTC_CNT = GCLK_RTC/512">,
        Enum<"DIV1024", 10, "CLK_RTC_CNT = GCLK_RTC/1024">,
      ]>,
    ], "MODE0 Control">,
    Register<"READREQ", 0x2, 16, [
      Field<"ADDR", 0, 6, ReadWrite, "Address">,
      Field<"RCONT", 14, 1, ReadWrite, "Read Continuously">,
      Field<"RREQ", 15, 1, ReadWrite, "Read Request">,
    ], "Read Request">,
    Register<"EVCTRL", 0x4, 16, [
      Field<"PEREO0", 0, 1, ReadWrite, "Periodic Interval 0 Event Output Enable">,
      Field<"PEREO1", 1, 1, ReadWrite, "Periodic Interval 1 Event Output Enable">,
      Field<"PEREO2", 2, 1, ReadWrite, "Periodic Interval 2 Event Output Enable">,
      Field<"PEREO3", 3, 1, ReadWrite, "Periodic Interval 3 Event Output Enable">,
      Field<"PEREO4", 4, 1, ReadWrite, "Periodic Interval 4 Event Output Enable">,
      Field<"PEREO5", 5, 1, ReadWrite, "Periodic Interval 5 Event Output Enable">,
      Field<"PEREO6", 6, 1, ReadWrite, "Periodic Interval 6 Event Output Enable">,
      Field<"PEREO7", 7, 1, ReadWrite, "Periodic Interval 7 Event Output Enable">,
      Field<"CMPEO0", 8, 1, ReadWrite, "Compare 0 Event Output Enable">,
      Field<"OVFEO", 15, 1, ReadWrite, "Overflow Event Output Enable">,
    ], "MODE0 Event Control">,
    Register<"INTENCLR", 0x6, 8, [
      Field<"CMP0", 0, 1, ReadWriteOneToClear, "Compare 0 Interrupt Enable">,
      Field<"SYNCRDY", 6, 1, ReadWriteOneToClear, "Synchronization Ready Interrupt Enable">,
      Field<"OVF", 7, 1, ReadWriteOneToClear, "Overflow Interrupt Enable">,
    ], "MODE0 Interrupt Enable Clear">,
    Register<"INTENSET", 0x7, 8, [
      Field<"CMP0", 0, 1, ReadWriteOneToSet, "Compare 0 Interrupt Enable">,
      Field<"SYNCRDY", 6, 1, ReadWriteOneToSet, "Synchronization Ready Interrupt Enable">,
      Field<"OVF", 7, 1, ReadWriteOneToSet, "Overflow Interrupt Enable">,
    ], "MODE0 Interrupt Enable Set">,
    Register<"INTFLAG", 0x8, 8, [
      Field<"CMP0", 0, 1, ReadWriteOneToClear, "Compare 0">,
      Field<"SYNCRDY", 6, 1, ReadWriteOneToClear, "Synchronization Ready">,
      Field<"OVF", 7, 1, ReadWriteOneToClear, "Overflow">,
    ], "MODE0 Interrupt Flag Status and Clear">,
    Register<"STATUS", 0xa, 8, [
      Field<"SYNCBUSY", 7, 1, ReadWrite, "Synchronization Busy">,
    ], "Status">,
    Register<"DBGCTRL", 0xb, 8, [
      Field<"DBGRUN", 0, 1, ReadWrite, "Run During Debug">,
    ], "Debug Control">,
    Register<"FREQCORR", 0xc, 8, [
      Field<"VALUE", 0, 7, ReadWrite, "Correction Value">,
      Field<"SIGN", 7, 1, ReadWrite, "Correction Sign">,
    ], "Frequency Correction">,
    Register<"COUNT", 0x10, 32, [
      Field<"COUNT", 0, 32, ReadWrite, "Counter Value">,
    ], "MODE0 Counter Value">,
    Register<"COMP", 0x18, 32, [
      Field<"COMP", 0, 32, ReadWrite, "Compare Value">,
    ], "MODE0 Compare n Value">,
  ];
}

def MODE0 : PeripheralInstance<"MODE0", 0x40001400, MODE0Peripheral>;

#endif // _PERIPHERALS_ATSAMD21_MODE0_TD
