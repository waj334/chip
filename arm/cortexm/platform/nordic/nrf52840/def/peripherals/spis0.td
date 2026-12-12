#ifndef _PERIPHERALS_SPIS0_TD
#define _PERIPHERALS_SPIS0_TD

include "base.td"

def SPIS0_PSELPeripheral : PeripheralType<"PSEL", "Unspecified"> {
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
    Register<"MISO", 0x4, 32, [
      Field<"PIN", 0, 5, ReadWrite, "Pin number">,
      Field<"PORT", 5, 1, ReadWrite, "Port number">,
      Field<"CONNECT", 31, 1, ReadWrite, "Connection", [
        Enum<"Disconnected", 1, "Disconnect">,
        Enum<"Connected", 0, "Connect">,
      ]>,
    ], "Pin select for MISO signal">,
    Register<"MOSI", 0x8, 32, [
      Field<"PIN", 0, 5, ReadWrite, "Pin number">,
      Field<"PORT", 5, 1, ReadWrite, "Port number">,
      Field<"CONNECT", 31, 1, ReadWrite, "Connection", [
        Enum<"Disconnected", 1, "Disconnect">,
        Enum<"Connected", 0, "Connect">,
      ]>,
    ], "Pin select for MOSI signal">,
    Register<"CSN", 0xc, 32, [
      Field<"PIN", 0, 5, ReadWrite, "Pin number">,
      Field<"PORT", 5, 1, ReadWrite, "Port number">,
      Field<"CONNECT", 31, 1, ReadWrite, "Connection", [
        Enum<"Disconnected", 1, "Disconnect">,
        Enum<"Connected", 0, "Connect">,
      ]>,
    ], "Pin select for CSN signal">,
  ];
}

def SPIS0_RXDPeripheral : PeripheralType<"RXD", "Unspecified"> {
  let accessWidth = 32;
  let registers = [
    Register<"PTR", 0x0, 32, [
      Field<"PTR", 0, 32, ReadWrite, "RXD data pointer">,
    ], "RXD data pointer">,
    Register<"MAXCNT", 0x4, 32, [
      Field<"MAXCNT", 0, 16, ReadWrite, "Maximum number of bytes in receive buffer">,
    ], "Maximum number of bytes in receive buffer">,
    Register<"AMOUNT", 0x8, 32, [
      Field<"AMOUNT", 0, 16, Read, "Number of bytes received in the last granted transaction">,
    ], "Number of bytes received in last granted transaction">,
    Register<"LIST", 0xc, 32, [
      Field<"LIST", 0, 2, ReadWrite, "List type", [
        Enum<"Disabled", 0, "Disable EasyDMA list">,
        Enum<"ArrayList", 1, "Use array list">,
      ]>,
    ], "EasyDMA list type">,
  ];
}

def SPIS0_TXDPeripheral : PeripheralType<"TXD", "Unspecified"> {
  let accessWidth = 32;
  let registers = [
    Register<"PTR", 0x0, 32, [
      Field<"PTR", 0, 32, ReadWrite, "TXD data pointer">,
    ], "TXD data pointer">,
    Register<"MAXCNT", 0x4, 32, [
      Field<"MAXCNT", 0, 16, ReadWrite, "Maximum number of bytes in transmit buffer">,
    ], "Maximum number of bytes in transmit buffer">,
    Register<"AMOUNT", 0x8, 32, [
      Field<"AMOUNT", 0, 16, Read, "Number of bytes transmitted in last granted transaction">,
    ], "Number of bytes transmitted in last granted transaction">,
    Register<"LIST", 0xc, 32, [
      Field<"LIST", 0, 2, ReadWrite, "List type", [
        Enum<"Disabled", 0, "Disable EasyDMA list">,
        Enum<"ArrayList", 1, "Use array list">,
      ]>,
    ], "EasyDMA list type">,
  ];
}

def SPIS0Peripheral : PeripheralType<"SPIS0", "SPI Slave 0"> {
  let accessWidth = 32;
  let subgroups = [
    PeripheralSubgroup<"PSEL", 0x508, 1, SPIS0_PSELPeripheral, 0>,
    PeripheralSubgroup<"RXD", 0x534, 1, SPIS0_RXDPeripheral, 0>,
    PeripheralSubgroup<"TXD", 0x544, 1, SPIS0_TXDPeripheral, 0>,
  ];
  let registers = [
    Register<"TASKS_ACQUIRE", 0x24, 32, [
      Field<"TASKS_ACQUIRE", 0, 1, Write, "Acquire SPI semaphore", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Acquire SPI semaphore">,
    Register<"TASKS_RELEASE", 0x28, 32, [
      Field<"TASKS_RELEASE", 0, 1, Write, "Release SPI semaphore, enabling the SPI slave to acquire it", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Release SPI semaphore, enabling the SPI slave to acquire it">,
    Register<"EVENTS_END", 0x104, 32, [
      Field<"EVENTS_END", 0, 1, ReadWrite, "Granted transaction completed", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Granted transaction completed">,
    Register<"EVENTS_ENDRX", 0x110, 32, [
      Field<"EVENTS_ENDRX", 0, 1, ReadWrite, "End of RXD buffer reached", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "End of RXD buffer reached">,
    Register<"EVENTS_ACQUIRED", 0x128, 32, [
      Field<"EVENTS_ACQUIRED", 0, 1, ReadWrite, "Semaphore acquired", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Semaphore acquired">,
    Register<"SHORTS", 0x200, 32, [
      Field<"END_ACQUIRE", 2, 1, ReadWrite, "Shortcut between event END and task ACQUIRE", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
    ], "Shortcuts between local events and tasks">,
    Register<"INTENSET", 0x304, 32, [
      Field<"END", 1, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event END", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"ENDRX", 4, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event ENDRX", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"ACQUIRED", 10, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event ACQUIRED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
    ], "Enable interrupt">,
    Register<"INTENCLR", 0x308, 32, [
      Field<"END", 1, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event END", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"ENDRX", 4, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event ENDRX", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"ACQUIRED", 10, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event ACQUIRED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
    ], "Disable interrupt">,
    Register<"SEMSTAT", 0x400, 32, [
      Field<"SEMSTAT", 0, 2, Read, "Semaphore status", [
        Enum<"Free", 0, "Semaphore is free">,
        Enum<"CPU", 1, "Semaphore is assigned to CPU">,
        Enum<"SPIS", 2, "Semaphore is assigned to SPI slave">,
        Enum<"CPUPending", 3, "Semaphore is assigned to SPI but a handover to the CPU is pending">,
      ]>,
    ], "Semaphore status register">,
    Register<"STATUS", 0x440, 32, [
      Field<"OVERREAD", 0, 1, ReadWriteOneToClear, "TX buffer over-read detected, and prevented", [
        Enum<"NotPresent", 0, "Read: error not present">,
        Enum<"Present", 1, "Read: error present">,
        Enum<"Clear", 1, "Write: clear error on writing '1'">,
      ]>,
      Field<"OVERFLOW", 1, 1, ReadWriteOneToClear, "RX buffer overflow detected, and prevented", [
        Enum<"NotPresent", 0, "Read: error not present">,
        Enum<"Present", 1, "Read: error present">,
        Enum<"Clear", 1, "Write: clear error on writing '1'">,
      ]>,
    ], "Status from last transaction">,
    Register<"ENABLE", 0x500, 32, [
      Field<"ENABLE", 0, 4, ReadWrite, "Enable or disable SPI slave", [
        Enum<"Disabled", 0, "Disable SPI slave">,
        Enum<"Enabled", 2, "Enable SPI slave">,
      ]>,
    ], "Enable SPI slave">,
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
    Register<"DEF", 0x55c, 32, [
      Field<"DEF", 0, 8, ReadWrite, "Default character. Character clocked out in case of an ignored transaction.">,
    ], "Default character. Character clocked out in case of an ignored transaction.">,
    Register<"ORC", 0x5c0, 32, [
      Field<"ORC", 0, 8, ReadWrite, "Over-read character. Character clocked out after an over-read of the transmit buffer.">,
    ], "Over-read character">,
  ];
}

class SPIS0Instance<string Name, int Base> : PeripheralInstance<Name, Base, SPIS0Peripheral>;
def SPIS0 : SPIS0Instance<"SPIS0", 0x40003000>;
def SPIS1 : SPIS0Instance<"SPIS1", 0x40004000>;
def SPIS2 : SPIS0Instance<"SPIS2", 0x40023000>;

#endif // _PERIPHERALS_SPIS0_TD
