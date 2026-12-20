#ifndef _PERIPHERALS_ATSAMD21_AC_TD
#define _PERIPHERALS_ATSAMD21_AC_TD

include "base.td"

def ACPeripheral : PeripheralType<"AC", "Analog Comparators"> {
  let registers = [
    Register<"CTRLA", 0x0, 8, [
      Field<"SWRST", 0, 1, ReadWriteOneToSet, "Software Reset">,
      Field<"ENABLE", 1, 1, ReadWrite, "Enable">,
      Field<"RUNSTDBY", 2, 1, ReadWrite, "Run in Standby">,
      Field<"LPMUX", 7, 1, ReadWrite, "Low-Power Mux">,
    ], "Control A">,
    Register<"CTRLB", 0x1, 8, [
      Field<"START0", 0, 1, WriteOnly, "Comparator 0 Start Comparison">,
      Field<"START1", 1, 1, WriteOnly, "Comparator 1 Start Comparison">,
    ], "Control B">,
    Register<"EVCTRL", 0x2, 16, [
      Field<"COMPEO0", 0, 1, ReadWrite, "Comparator 0 Event Output Enable">,
      Field<"COMPEO1", 1, 1, ReadWrite, "Comparator 1 Event Output Enable">,
      Field<"WINEO0", 4, 1, ReadWrite, "Window 0 Event Output Enable">,
      Field<"COMPEI0", 8, 1, ReadWrite, "Comparator 0 Event Input">,
      Field<"COMPEI1", 9, 1, ReadWrite, "Comparator 1 Event Input">,
    ], "Event Control">,
    Register<"INTENCLR", 0x4, 8, [
      Field<"COMP0", 0, 1, ReadWriteOneToClear, "Comparator 0 Interrupt Enable">,
      Field<"COMP1", 1, 1, ReadWriteOneToClear, "Comparator 1 Interrupt Enable">,
      Field<"WIN0", 4, 1, ReadWriteOneToClear, "Window 0 Interrupt Enable">,
    ], "Interrupt Enable Clear">,
    Register<"INTENSET", 0x5, 8, [
      Field<"COMP0", 0, 1, ReadWriteOneToSet, "Comparator 0 Interrupt Enable">,
      Field<"COMP1", 1, 1, ReadWriteOneToSet, "Comparator 1 Interrupt Enable">,
      Field<"WIN0", 4, 1, ReadWriteOneToSet, "Window 0 Interrupt Enable">,
    ], "Interrupt Enable Set">,
    Register<"INTFLAG", 0x6, 8, [
      Field<"COMP0", 0, 1, ReadWriteOneToClear, "Comparator 0">,
      Field<"COMP1", 1, 1, ReadWriteOneToClear, "Comparator 1">,
      Field<"WIN0", 4, 1, ReadWriteOneToClear, "Window 0">,
    ], "Interrupt Flag Status and Clear">,
    Register<"STATUSA", 0x8, 8, [
      Field<"STATE0", 0, 1, ReadOnly, "Comparator 0 Current State">,
      Field<"STATE1", 1, 1, ReadOnly, "Comparator 1 Current State">,
      Field<"WSTATE0", 4, 2, ReadOnly, "Window 0 Current State", [
        Enum<"ABOVE", 0, "Signal is above window">,
        Enum<"INSIDE", 1, "Signal is inside window">,
        Enum<"BELOW", 2, "Signal is below window">,
      ]>,
    ], "Status A">,
    Register<"STATUSB", 0x9, 8, [
      Field<"READY0", 0, 1, ReadOnly, "Comparator 0 Ready">,
      Field<"READY1", 1, 1, ReadOnly, "Comparator 1 Ready">,
      Field<"SYNCBUSY", 7, 1, ReadOnly, "Synchronization Busy">,
    ], "Status B">,
    Register<"STATUSC", 0xa, 8, [
      Field<"STATE0", 0, 1, ReadOnly, "Comparator 0 Current State">,
      Field<"STATE1", 1, 1, ReadOnly, "Comparator 1 Current State">,
      Field<"WSTATE0", 4, 2, ReadOnly, "Window 0 Current State", [
        Enum<"ABOVE", 0, "Signal is above window">,
        Enum<"INSIDE", 1, "Signal is inside window">,
        Enum<"BELOW", 2, "Signal is below window">,
      ]>,
    ], "Status C">,
    Register<"WINCTRL", 0xc, 8, [
      Field<"WEN0", 0, 1, ReadWrite, "Window 0 Mode Enable">,
      Field<"WINTSEL0", 1, 2, ReadWrite, "Window 0 Interrupt Selection", [
        Enum<"ABOVE", 0, "Interrupt on signal above window">,
        Enum<"INSIDE", 1, "Interrupt on signal inside window">,
        Enum<"BELOW", 2, "Interrupt on signal below window">,
        Enum<"OUTSIDE", 3, "Interrupt on signal outside window">,
      ]>,
    ], "Window Control">,
    RepeatingRegister<"COMPCTRL", 2, 0x10, 32, [
      Field<"ENABLE", 0, 1, ReadWrite, "Enable">,
      Field<"SINGLE", 1, 1, ReadWrite, "Single-Shot Mode">,
      Field<"SPEED", 2, 2, ReadWrite, "Speed Selection", [
        Enum<"LOW", 0, "Low speed">,
        Enum<"HIGH", 1, "High speed">,
      ]>,
      Field<"INTSEL", 5, 2, ReadWrite, "Interrupt Selection", [
        Enum<"TOGGLE", 0, "Interrupt on comparator output toggle">,
        Enum<"RISING", 1, "Interrupt on comparator output rising">,
        Enum<"FALLING", 2, "Interrupt on comparator output falling">,
        Enum<"EOC", 3, "Interrupt on end of comparison (single-shot mode only)">,
      ]>,
      Field<"MUXNEG", 8, 3, ReadWrite, "Negative Input Mux Selection", [
        Enum<"PIN0", 0, "I/O pin 0">,
        Enum<"PIN1", 1, "I/O pin 1">,
        Enum<"PIN2", 2, "I/O pin 2">,
        Enum<"PIN3", 3, "I/O pin 3">,
        Enum<"GND", 4, "Ground">,
        Enum<"VSCALE", 5, "VDD scaler">,
        Enum<"BANDGAP", 6, "Internal bandgap voltage">,
        Enum<"DAC", 7, "DAC output">,
      ]>,
      Field<"MUXPOS", 12, 2, ReadWrite, "Positive Input Mux Selection", [
        Enum<"PIN0", 0, "I/O pin 0">,
        Enum<"PIN1", 1, "I/O pin 1">,
        Enum<"PIN2", 2, "I/O pin 2">,
        Enum<"PIN3", 3, "I/O pin 3">,
      ]>,
      Field<"SWAP", 15, 1, ReadWrite, "Swap Inputs and Invert">,
      Field<"OUT", 16, 2, ReadWrite, "Output", [
        Enum<"OFF", 0, "The output of COMPn is not routed to the COMPn I/O port">,
        Enum<"ASYNC", 1, "The asynchronous output of COMPn is routed to the COMPn I/O port">,
        Enum<"SYNC", 2, "The synchronous output (including filtering) of COMPn is routed to the COMPn I/O port">,
      ]>,
      Field<"HYST", 19, 1, ReadWrite, "Hysteresis Enable">,
      Field<"FLEN", 24, 3, ReadWrite, "Filter Length", [
        Enum<"OFF", 0, "No filtering">,
        Enum<"MAJ3", 1, "3-bit majority function (2 of 3)">,
        Enum<"MAJ5", 2, "5-bit majority function (3 of 5)">,
      ]>,
    ], "Comparator Control n">,
    RepeatingRegister<"SCALER", 2, 0x20, 8, [
      Field<"VALUE", 0, 6, ReadWrite, "Scaler Value">,
    ], "Scaler n">,
  ];
}

def AC : PeripheralInstance<"AC", 0x42004400, ACPeripheral>;

#endif // _PERIPHERALS_ATSAMD21_AC_TD
