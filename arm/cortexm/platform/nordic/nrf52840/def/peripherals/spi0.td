#ifndef _PERIPHERALS_SPI0_TD
#define _PERIPHERALS_SPI0_TD

include "base.td"

def SPI0_PSELPeripheral : PeripheralType<"PSEL", "Unspecified"> {
  let accessWidth = 32;
  let registers = [
    Register<"SCK", 0x0, 32, [
      Field<"PIN", 0, 5, ReadWrite, "Pin number">,
      Field<"PORT", 5, 1, ReadWrite, "Port number">,
      Field<"CONNECT", 31, 1, ReadWrite, "Connection", [
        Enum<"Disconnected", 1, "Disconnect">,
        Enum<"Connected", 0, "Connect">,
      ]>,
    ], "Pin select for SCK">,
    Register<"MOSI", 0x4, 32, [
      Field<"PIN", 0, 5, ReadWrite, "Pin number">,
      Field<"PORT", 5, 1, ReadWrite, "Port number">,
      Field<"CONNECT", 31, 1, ReadWrite, "Connection", [
        Enum<"Disconnected", 1, "Disconnect">,
        Enum<"Connected", 0, "Connect">,
      ]>,
    ], "Pin select for MOSI signal">,
    Register<"MISO", 0x8, 32, [
      Field<"PIN", 0, 5, ReadWrite, "Pin number">,
      Field<"PORT", 5, 1, ReadWrite, "Port number">,
      Field<"CONNECT", 31, 1, ReadWrite, "Connection", [
        Enum<"Disconnected", 1, "Disconnect">,
        Enum<"Connected", 0, "Connect">,
      ]>,
    ], "Pin select for MISO signal">,
  ];
}

def SPI0Peripheral : PeripheralType<"SPI0", "Serial Peripheral Interface 0"> {
  let accessWidth = 32;
  let subgroups = [
    PeripheralSubgroup<"PSEL", 0x508, 1, SPI0_PSELPeripheral, 0>,
  ];
  let registers = [
    Register<"EVENTS_READY", 0x108, 32, [
      Field<"EVENTS_READY", 0, 1, ReadWrite, "TXD byte sent and RXD byte received", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "TXD byte sent and RXD byte received">,
    Register<"INTENSET", 0x304, 32, [
      Field<"READY", 2, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event READY", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
    ], "Enable interrupt">,
    Register<"INTENCLR", 0x308, 32, [
      Field<"READY", 2, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event READY", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
    ], "Disable interrupt">,
    Register<"ENABLE", 0x500, 32, [
      Field<"ENABLE", 0, 4, ReadWrite, "Enable or disable SPI", [
        Enum<"Disabled", 0, "Disable SPI">,
        Enum<"Enabled", 1, "Enable SPI">,
      ]>,
    ], "Enable SPI">,
    Register<"RXD", 0x518, 32, [
      Field<"RXD", 0, 8, Read, "RX data received. Double buffered">,
    ], "RXD register">,
    Register<"TXD", 0x51c, 32, [
      Field<"TXD", 0, 8, ReadWrite, "TX data to send. Double buffered.">,
    ], "TXD register">,
    Register<"FREQUENCY", 0x524, 32, [
      Field<"FREQUENCY", 0, 32, ReadWrite, "SPI master data rate", [
        Enum<"K125", 33554432, "125 kbps">,
        Enum<"K250", 67108864, "250 kbps">,
        Enum<"K500", 134217728, "500 kbps">,
        Enum<"M1", 268435456, "1 Mbps">,
        Enum<"M2", 536870912, "2 Mbps">,
        Enum<"M4", 1073741824, "4 Mbps">,
        Enum<"M8", 2147483648, "8 Mbps">,
      ]>,
    ], "SPI frequency. Accuracy depends on the HFCLK source selected.">,
    Register<"CONFIG", 0x554, 32, [
      Field<"ORDER", 0, 1, ReadWrite, "Bit order", [
        Enum<"MsbFirst", 0, "Most significant bit shifted out first">,
        Enum<"LsbFirst", 1, "Least significant bit shifted out first">,
      ]>,
      Field<"CPHA", 1, 1, ReadWrite, "Serial clock (SCK) phase", [
        Enum<"Leading", 0, "Sample on leading edge of clock, shift serial data on trailing edge">,
        Enum<"Trailing", 1, "Sample on trailing edge of clock, shift serial data on leading edge">,
      ]>,
      Field<"CPOL", 2, 1, ReadWrite, "Serial clock (SCK) polarity", [
        Enum<"ActiveHigh", 0, "Active high">,
        Enum<"ActiveLow", 1, "Active low">,
      ]>,
    ], "Configuration register">,
  ];
}

class SPI0Instance<string Name, int Base> : PeripheralInstance<Name, Base, SPI0Peripheral>;
def SPI0 : SPI0Instance<"SPI0", 0x40003000>;
def SPI1 : SPI0Instance<"SPI1", 0x40004000>;
def SPI2 : SPI0Instance<"SPI2", 0x40023000>;

#endif // _PERIPHERALS_SPI0_TD
