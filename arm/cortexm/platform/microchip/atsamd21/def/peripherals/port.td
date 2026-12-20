#ifndef _PERIPHERALS_ATSAMD21_PORT_TD
#define _PERIPHERALS_ATSAMD21_PORT_TD

include "base.td"

def PORTPeripheral : RepeatingPeripheralType<"PORT", 2, "Port Module"> {
  let arrayLabel = "Group";
  let size = 128;
  let registers = [
    Register<"DIR", 0x0, 32, [
      Field<"DIR", 0, 32, ReadWrite, "Port Data Direction">,
    ], "Data Direction">,
    Register<"DIRCLR", 0x4, 32, [
      Field<"DIRCLR", 0, 32, ReadWriteOneToClear, "Port Data Direction Clear">,
    ], "Data Direction Clear">,
    Register<"DIRSET", 0x8, 32, [
      Field<"DIRSET", 0, 32, ReadWriteOneToSet, "Port Data Direction Set">,
    ], "Data Direction Set">,
    Register<"DIRTGL", 0xc, 32, [
      Field<"DIRTGL", 0, 32, ReadWriteOneToToggle, "Port Data Direction Toggle">,
    ], "Data Direction Toggle">,
    Register<"OUT", 0x10, 32, [
      Field<"OUT", 0, 32, ReadWrite, "Port Data Output Value">,
    ], "Data Output Value">,
    Register<"OUTCLR", 0x14, 32, [
      Field<"OUTCLR", 0, 32, ReadWriteOneToClear, "Port Data Output Value Clear">,
    ], "Data Output Value Clear">,
    Register<"OUTSET", 0x18, 32, [
      Field<"OUTSET", 0, 32, ReadWriteOneToSet, "Port Data Output Value Set">,
    ], "Data Output Value Set">,
    Register<"OUTTGL", 0x1c, 32, [
      Field<"OUTTGL", 0, 32, ReadWriteOneToToggle, "Port Data Output Value Toggle">,
    ], "Data Output Value Toggle">,
    Register<"IN", 0x20, 32, [
      Field<"IN", 0, 32, ReadOnly, "Port Data Input Value">,
    ], "Data Input Value">,
    Register<"CTRL", 0x24, 32, [
      Field<"SAMPLING", 0, 32, ReadWrite, "Input Sampling Mode">,
    ], "Control">,
    Register<"WRCONFIG", 0x28, 32, [
      Field<"PINMASK", 0, 16, WriteOnly, "Pin Mask for Multiple Pin Configuration">,
      Field<"PMUXEN", 16, 1, WriteOnly, "Peripheral Multiplexer Enable">,
      Field<"INEN", 17, 1, WriteOnly, "Input Enable">,
      Field<"PULLEN", 18, 1, WriteOnly, "Pull Enable">,
      Field<"DRVSTR", 22, 1, WriteOnly, "Output Driver Strength Selection">,
      Field<"PMUX", 24, 4, WriteOnly, "Peripheral Multiplexing">,
      Field<"WRPMUX", 28, 1, WriteOnly, "Write PMUX">,
      Field<"WRPINCFG", 30, 1, WriteOnly, "Write PINCFG">,
      Field<"HWSEL", 31, 1, WriteOnly, "Half-Word Select">,
    ], "Write Configuration">,
    RepeatingRegister<"PMUX", 16, 0x30, 8, [
      Field<"PMUXE", 0, 4, ReadWrite, "Peripheral Multiplexing Even", [
        Enum<"A", 0, "Peripheral function A selected">,
        Enum<"B", 1, "Peripheral function B selected">,
        Enum<"C", 2, "Peripheral function C selected">,
        Enum<"D", 3, "Peripheral function D selected">,
        Enum<"E", 4, "Peripheral function E selected">,
        Enum<"F", 5, "Peripheral function F selected">,
        Enum<"G", 6, "Peripheral function G selected">,
        Enum<"H", 7, "Peripheral function H selected">,
      ]>,
      Field<"PMUXO", 4, 4, ReadWrite, "Peripheral Multiplexing Odd", [
        Enum<"A", 0, "Peripheral function A selected">,
        Enum<"B", 1, "Peripheral function B selected">,
        Enum<"C", 2, "Peripheral function C selected">,
        Enum<"D", 3, "Peripheral function D selected">,
        Enum<"E", 4, "Peripheral function E selected">,
        Enum<"F", 5, "Peripheral function F selected">,
        Enum<"G", 6, "Peripheral function G selected">,
        Enum<"H", 7, "Peripheral function H selected">,
      ]>,
    ], "Peripheral Multiplexing n">,
    RepeatingRegister<"PINCFG", 32, 0x40, 8, [
      Field<"PMUXEN", 0, 1, ReadWrite, "Peripheral Multiplexer Enable">,
      Field<"INEN", 1, 1, ReadWrite, "Input Enable">,
      Field<"PULLEN", 2, 1, ReadWrite, "Pull Enable">,
      Field<"DRVSTR", 6, 1, ReadWrite, "Output Driver Strength Selection">,
    ], "Pin Configuration n">,
  ];
}

def PORT : PeripheralInstance<"PORT", 0x41004400, PORTPeripheral>;

#endif // _PERIPHERALS_ATSAMD21_PORT_TD
