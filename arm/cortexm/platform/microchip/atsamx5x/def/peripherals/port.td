#ifndef _PERIPHERALS_ATSAMX5X_PORT_TD
#define _PERIPHERALS_ATSAMX5X_PORT_TD

include "base.td"

def PORTPeripheral : RepeatingPeripheralType<"PORT", 4, "Port Module"> {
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
      Field<"OUT", 0, 32, ReadWrite, "PORT Data Output Value">,
    ], "Data Output Value">,
    Register<"OUTCLR", 0x14, 32, [
      Field<"OUTCLR", 0, 32, ReadWriteOneToClear, "PORT Data Output Value Clear">,
    ], "Data Output Value Clear">,
    Register<"OUTSET", 0x18, 32, [
      Field<"OUTSET", 0, 32, ReadWriteOneToSet, "PORT Data Output Value Set">,
    ], "Data Output Value Set">,
    Register<"OUTTGL", 0x1c, 32, [
      Field<"OUTTGL", 0, 32, ReadWriteOneToToggle, "PORT Data Output Value Toggle">,
    ], "Data Output Value Toggle">,
    Register<"IN", 0x20, 32, [
      Field<"IN", 0, 32, ReadOnly, "PORT Data Input Value">,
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
    Register<"EVCTRL", 0x2c, 32, [
      Field<"PID0", 0, 5, ReadWrite, "PORT Event Pin Identifier 0">,
      Field<"EVACT0", 5, 2, ReadWrite, "PORT Event Action 0", [
        Enum<"OUT", 0, "Event output to pin">,
        Enum<"SET", 1, "Set output register of pin on event">,
        Enum<"CLR", 2, "Clear output register of pin on event">,
        Enum<"TGL", 3, "Toggle output register of pin on event">,
      ]>,
      Field<"PORTEI0", 7, 1, ReadWrite, "PORT Event Input Enable 0">,
      Field<"PID1", 8, 5, ReadWrite, "PORT Event Pin Identifier 1">,
      Field<"EVACT1", 13, 2, ReadWrite, "PORT Event Action 1">,
      Field<"PORTEI1", 15, 1, ReadWrite, "PORT Event Input Enable 1">,
      Field<"PID2", 16, 5, ReadWrite, "PORT Event Pin Identifier 2">,
      Field<"EVACT2", 21, 2, ReadWrite, "PORT Event Action 2">,
      Field<"PORTEI2", 23, 1, ReadWrite, "PORT Event Input Enable 2">,
      Field<"PID3", 24, 5, ReadWrite, "PORT Event Pin Identifier 3">,
      Field<"EVACT3", 29, 2, ReadWrite, "PORT Event Action 3">,
      Field<"PORTEI3", 31, 1, ReadWrite, "PORT Event Input Enable 3">,
    ], "Event Input Control">,
    RepeatingRegister<"PMUX", 16, 0x30, 8, [
      Field<"PMUXE", 0, 4, ReadWrite, "Peripheral Multiplexing for Even-Numbered Pin">,
      Field<"PMUXO", 4, 4, ReadWrite, "Peripheral Multiplexing for Odd-Numbered Pin">,
    ], "Peripheral Multiplexing">,
    RepeatingRegister<"PINCFG", 32, 0x40, 8, [
      Field<"PMUXEN", 0, 1, ReadWrite, "Peripheral Multiplexer Enable">,
      Field<"INEN", 1, 1, ReadWrite, "Input Enable">,
      Field<"PULLEN", 2, 1, ReadWrite, "Pull Enable">,
      Field<"DRVSTR", 6, 1, ReadWrite, "Output Driver Strength Selection">,
    ], "Pin Configuration">,
  ];
}

def PORT : PeripheralInstance<"PORT", 0x41008000, PORTPeripheral>;

#endif // _PERIPHERALS_ATSAMX5X_PORT_TD
