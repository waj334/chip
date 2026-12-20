#ifndef _PERIPHERALS_ATSAMX5X_OSC32KCTRL_TD
#define _PERIPHERALS_ATSAMX5X_OSC32KCTRL_TD

include "base.td"

def OSC32KCTRLPeripheral : PeripheralType<"OSC32KCTRL", "32kHz Oscillators Control"> {
  let registers = [
    Register<"INTENCLR", 0x0, 32, [
      Field<"XOSC32KRDY", 0, 1, ReadWriteOneToClear, "XOSC32K Ready Interrupt Enable">,
      Field<"XOSC32KFAIL", 2, 1, ReadWriteOneToClear, "XOSC32K Clock Failure Detector Interrupt Enable">,
    ], "Interrupt Enable Clear">,
    Register<"INTENSET", 0x4, 32, [
      Field<"XOSC32KRDY", 0, 1, ReadWriteOneToSet, "XOSC32K Ready Interrupt Enable">,
      Field<"XOSC32KFAIL", 2, 1, ReadWriteOneToSet, "XOSC32K Clock Failure Detector Interrupt Enable">,
    ], "Interrupt Enable Set">,
    Register<"INTFLAG", 0x8, 32, [
      Field<"XOSC32KRDY", 0, 1, ReadWriteOneToClear, "XOSC32K Ready">,
      Field<"XOSC32KFAIL", 2, 1, ReadWriteOneToClear, "XOSC32K Clock Failure Detector">,
    ], "Interrupt Flag Status and Clear">,
    Register<"STATUS", 0xc, 32, [
      Field<"XOSC32KRDY", 0, 1, ReadOnly, "XOSC32K Ready">,
      Field<"XOSC32KFAIL", 2, 1, ReadOnly, "XOSC32K Clock Failure Detector">,
      Field<"XOSC32KSW", 3, 1, ReadOnly, "XOSC32K Clock switch">,
    ], "Power and Clocks Status">,
    Register<"RTCCTRL", 0x10, 8, [
      Field<"RTCSEL", 0, 3, ReadWrite, "RTC Clock Selection", [
        Enum<"ULP1K", 0, "1.024kHz from 32kHz internal ULP oscillator">,
        Enum<"ULP32K", 1, "32.768kHz from 32kHz internal ULP oscillator">,
        Enum<"XOSC1K", 4, "1.024kHz from 32.768kHz internal oscillator">,
        Enum<"XOSC32K", 5, "32.768kHz from 32.768kHz external crystal oscillator">,
      ]>,
    ], "RTC Clock Selection">,
    Register<"XOSC32K", 0x14, 16, [
      Field<"ENABLE", 1, 1, ReadWrite, "Oscillator Enable">,
      Field<"XTALEN", 2, 1, ReadWrite, "Crystal Oscillator Enable">,
      Field<"EN32K", 3, 1, ReadWrite, "32kHz Output Enable">,
      Field<"EN1K", 4, 1, ReadWrite, "1kHz Output Enable">,
      Field<"RUNSTDBY", 6, 1, ReadWrite, "Run in Standby">,
      Field<"ONDEMAND", 7, 1, ReadWrite, "On Demand Control">,
      Field<"STARTUP", 8, 3, ReadWrite, "Oscillator Start-Up Time", [
        Enum<"CYCLE2048", 0, "62.6 ms">,
        Enum<"CYCLE4096", 1, "125 ms">,
        Enum<"CYCLE16384", 2, "500 ms">,
        Enum<"CYCLE32768", 3, "1000 ms">,
        Enum<"CYCLE65536", 4, "2000 ms">,
        Enum<"CYCLE131072", 5, "4000 ms">,
        Enum<"CYCLE262144", 6, "8000 ms">,
      ]>,
      Field<"WRTLOCK", 12, 1, ReadWrite, "Write Lock">,
      Field<"CGM", 13, 2, ReadWrite, "Control Gain Mode", [
        Enum<"XT", 1, "Standard mode">,
        Enum<"HS", 2, "High Speed mode">,
      ]>,
    ], "32kHz External Crystal Oscillator (XOSC32K) Control">,
    Register<"CFDCTRL", 0x16, 8, [
      Field<"CFDEN", 0, 1, ReadWrite, "Clock Failure Detector Enable">,
      Field<"SWBACK", 1, 1, ReadWrite, "Clock Switch Back">,
      Field<"CFDPRESC", 2, 1, ReadWrite, "Clock Failure Detector Prescaler">,
    ], "Clock Failure Detector Control">,
    Register<"EVCTRL", 0x17, 8, [
      Field<"CFDEO", 0, 1, ReadWrite, "Clock Failure Detector Event Output Enable">,
    ], "Event Control">,
    Register<"OSCULP32K", 0x1c, 32, [
      Field<"EN32K", 1, 1, ReadWrite, "Enable Out 32k">,
      Field<"EN1K", 2, 1, ReadWrite, "Enable Out 1k">,
      Field<"CALIB", 8, 6, ReadWrite, "Oscillator Calibration">,
      Field<"WRTLOCK", 15, 1, ReadWrite, "Write Lock">,
    ], "32kHz Ultra Low Power Internal Oscillator (OSCULP32K) Control">,
  ];
}

def OSC32KCTRL : PeripheralInstance<"OSC32KCTRL", 0x40001400, OSC32KCTRLPeripheral>;

#endif // _PERIPHERALS_ATSAMX5X_OSC32KCTRL_TD
