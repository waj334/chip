#ifndef _PERIPHERALS_RTC_TD
#define _PERIPHERALS_RTC_TD

include "base.td"

def RTCPeripheral : PeripheralType<"RTC", "Register block to control RTC"> {
  let accessWidth = 32;
  let registers = [
    Register<"CLKDIV_M1", 0x0, 32, [
      Field<"CLKDIV_M1", 0, 16, ReadWrite>,
    ], "Divider minus 1 for the 1 second counter. Safe to change the value when RTC is not enabled.">,
    Register<"SETUP_0", 0x4, 32, [
      Field<"DAY", 0, 5, ReadWrite, "Day of the month (1..31)">,
      Field<"MONTH", 8, 4, ReadWrite, "Month (1..12)">,
      Field<"YEAR", 12, 12, ReadWrite, "Year">,
    ], "RTC setup register 0">,
    Register<"SETUP_1", 0x8, 32, [
      Field<"SEC", 0, 6, ReadWrite, "Seconds">,
      Field<"MIN", 8, 6, ReadWrite, "Minutes">,
      Field<"HOUR", 16, 5, ReadWrite, "Hours">,
      Field<"DOTW", 24, 3, ReadWrite, "Day of the week: 1-Monday...0-Sunday ISO 8601 mod 7">,
    ], "RTC setup register 1">,
    Register<"CTRL", 0xc, 32, [
      Field<"RTC_ENABLE", 0, 1, ReadWrite, "Enable RTC">,
      Field<"RTC_ACTIVE", 1, 1, Read, "RTC enabled (running)">,
      Field<"LOAD", 4, 1, ReadWriteOneToSet, "Load RTC">,
      Field<"FORCE_NOTLEAPYEAR", 8, 1, ReadWrite, "If set, leapyear is forced off. Useful for years divisible by 100 but not by 400">,
    ], "RTC Control and status">,
    Register<"IRQ_SETUP_0", 0x10, 32, [
      Field<"DAY", 0, 5, ReadWrite, "Day of the month (1..31)">,
      Field<"MONTH", 8, 4, ReadWrite, "Month (1..12)">,
      Field<"YEAR", 12, 12, ReadWrite, "Year">,
      Field<"DAY_ENA", 24, 1, ReadWrite, "Enable day matching">,
      Field<"MONTH_ENA", 25, 1, ReadWrite, "Enable month matching">,
      Field<"YEAR_ENA", 26, 1, ReadWrite, "Enable year matching">,
      Field<"MATCH_ENA", 28, 1, ReadWrite, "Global match enable. Don't change any other value while this one is enabled">,
      Field<"MATCH_ACTIVE", 29, 1, Read>,
    ], "Interrupt setup register 0">,
    Register<"IRQ_SETUP_1", 0x14, 32, [
      Field<"SEC", 0, 6, ReadWrite, "Seconds">,
      Field<"MIN", 8, 6, ReadWrite, "Minutes">,
      Field<"HOUR", 16, 5, ReadWrite, "Hours">,
      Field<"DOTW", 24, 3, ReadWrite, "Day of the week">,
      Field<"SEC_ENA", 28, 1, ReadWrite, "Enable second matching">,
      Field<"MIN_ENA", 29, 1, ReadWrite, "Enable minute matching">,
      Field<"HOUR_ENA", 30, 1, ReadWrite, "Enable hour matching">,
      Field<"DOTW_ENA", 31, 1, ReadWrite, "Enable day of the week matching">,
    ], "Interrupt setup register 1">,
    Register<"RTC_1", 0x18, 32, [
      Field<"DAY", 0, 5, Read, "Day of the month (1..31)">,
      Field<"MONTH", 8, 4, Read, "Month (1..12)">,
      Field<"YEAR", 12, 12, Read, "Year">,
    ], "RTC register 1.">,
    Register<"RTC_0", 0x1c, 32, [
      Field<"SEC", 0, 6, ReadClear, "Seconds">,
      Field<"MIN", 8, 6, ReadClear, "Minutes">,
      Field<"HOUR", 16, 5, ReadClear, "Hours">,
      Field<"DOTW", 24, 3, ReadClear, "Day of the week">,
    ], "RTC register 0 Read this before RTC 1!">,
    Register<"INTR", 0x20, 32, [
      Field<"RTC", 0, 1, Read>,
    ], "Raw Interrupts">,
    Register<"INTE", 0x24, 32, [
      Field<"RTC", 0, 1, ReadWrite>,
    ], "Interrupt Enable">,
    Register<"INTF", 0x28, 32, [
      Field<"RTC", 0, 1, ReadWrite>,
    ], "Interrupt Force">,
    Register<"INTS", 0x2c, 32, [
      Field<"RTC", 0, 1, Read>,
    ], "Interrupt status after masking & forcing">,
  ];
}

class RTCInstance<string Name, int Base> : PeripheralInstance<Name, Base, RTCPeripheral>;
def RTC : RTCInstance<"RTC", 0x4005c000>;

#endif // _PERIPHERALS_RTC_TD
