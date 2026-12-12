#ifndef _PERIPHERALS_UART0_TD
#define _PERIPHERALS_UART0_TD

include "base.td"

def UART0_PSELPeripheral : PeripheralType<"PSEL", "Unspecified"> {
  let accessWidth = 32;
  let registers = [
    Register<"RTS", 0x0, 32, [
      Field<"PIN", 0, 5, ReadWrite, "Pin number">,
      Field<"PORT", 5, 1, ReadWrite, "Port number">,
      Field<"CONNECT", 31, 1, ReadWrite, "Connection", [
        Enum<"Disconnected", 1, "Disconnect">,
        Enum<"Connected", 0, "Connect">,
      ]>,
    ], "Pin select for RTS">,
    Register<"TXD", 0x4, 32, [
      Field<"PIN", 0, 5, ReadWrite, "Pin number">,
      Field<"PORT", 5, 1, ReadWrite, "Port number">,
      Field<"CONNECT", 31, 1, ReadWrite, "Connection", [
        Enum<"Disconnected", 1, "Disconnect">,
        Enum<"Connected", 0, "Connect">,
      ]>,
    ], "Pin select for TXD">,
    Register<"CTS", 0x8, 32, [
      Field<"PIN", 0, 5, ReadWrite, "Pin number">,
      Field<"PORT", 5, 1, ReadWrite, "Port number">,
      Field<"CONNECT", 31, 1, ReadWrite, "Connection", [
        Enum<"Disconnected", 1, "Disconnect">,
        Enum<"Connected", 0, "Connect">,
      ]>,
    ], "Pin select for CTS">,
    Register<"RXD", 0xc, 32, [
      Field<"PIN", 0, 5, ReadWrite, "Pin number">,
      Field<"PORT", 5, 1, ReadWrite, "Port number">,
      Field<"CONNECT", 31, 1, ReadWrite, "Connection", [
        Enum<"Disconnected", 1, "Disconnect">,
        Enum<"Connected", 0, "Connect">,
      ]>,
    ], "Pin select for RXD">,
  ];
}

def UART0Peripheral : PeripheralType<"UART0", "Universal Asynchronous Receiver/Transmitter"> {
  let accessWidth = 32;
  let subgroups = [
    PeripheralSubgroup<"PSEL", 0x508, 1, UART0_PSELPeripheral, 0>,
  ];
  let registers = [
    Register<"TASKS_STARTRX", 0x0, 32, [
      Field<"TASKS_STARTRX", 0, 1, Write, "Start UART receiver", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Start UART receiver">,
    Register<"TASKS_STOPRX", 0x4, 32, [
      Field<"TASKS_STOPRX", 0, 1, Write, "Stop UART receiver", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Stop UART receiver">,
    Register<"TASKS_STARTTX", 0x8, 32, [
      Field<"TASKS_STARTTX", 0, 1, Write, "Start UART transmitter", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Start UART transmitter">,
    Register<"TASKS_STOPTX", 0xc, 32, [
      Field<"TASKS_STOPTX", 0, 1, Write, "Stop UART transmitter", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Stop UART transmitter">,
    Register<"TASKS_SUSPEND", 0x1c, 32, [
      Field<"TASKS_SUSPEND", 0, 1, Write, "Suspend UART", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Suspend UART">,
    Register<"EVENTS_CTS", 0x100, 32, [
      Field<"EVENTS_CTS", 0, 1, ReadWrite, "CTS is activated (set low). Clear To Send.", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "CTS is activated (set low). Clear To Send.">,
    Register<"EVENTS_NCTS", 0x104, 32, [
      Field<"EVENTS_NCTS", 0, 1, ReadWrite, "CTS is deactivated (set high). Not Clear To Send.", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "CTS is deactivated (set high). Not Clear To Send.">,
    Register<"EVENTS_RXDRDY", 0x108, 32, [
      Field<"EVENTS_RXDRDY", 0, 1, ReadWrite, "Data received in RXD", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Data received in RXD">,
    Register<"EVENTS_TXDRDY", 0x11c, 32, [
      Field<"EVENTS_TXDRDY", 0, 1, ReadWrite, "Data sent from TXD", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Data sent from TXD">,
    Register<"EVENTS_ERROR", 0x124, 32, [
      Field<"EVENTS_ERROR", 0, 1, ReadWrite, "Error detected", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Error detected">,
    Register<"EVENTS_RXTO", 0x144, 32, [
      Field<"EVENTS_RXTO", 0, 1, ReadWrite, "Receiver timeout", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Receiver timeout">,
    Register<"SHORTS", 0x200, 32, [
      Field<"CTS_STARTRX", 3, 1, ReadWrite, "Shortcut between event CTS and task STARTRX", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"NCTS_STOPRX", 4, 1, ReadWrite, "Shortcut between event NCTS and task STOPRX", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
    ], "Shortcuts between local events and tasks">,
    Register<"INTENSET", 0x304, 32, [
      Field<"CTS", 0, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event CTS", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"NCTS", 1, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event NCTS", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"RXDRDY", 2, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event RXDRDY", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"TXDRDY", 7, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event TXDRDY", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"ERROR", 9, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event ERROR", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"RXTO", 17, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event RXTO", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
    ], "Enable interrupt">,
    Register<"INTENCLR", 0x308, 32, [
      Field<"CTS", 0, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event CTS", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"NCTS", 1, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event NCTS", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"RXDRDY", 2, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event RXDRDY", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"TXDRDY", 7, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event TXDRDY", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"ERROR", 9, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event ERROR", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"RXTO", 17, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event RXTO", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
    ], "Disable interrupt">,
    Register<"ERRORSRC", 0x480, 32, [
      Field<"OVERRUN", 0, 1, ReadWriteOneToClear, "Overrun error", [
        Enum<"NotPresent", 0, "Read: error not present">,
        Enum<"Present", 1, "Read: error present">,
      ]>,
      Field<"PARITY", 1, 1, ReadWriteOneToClear, "Parity error", [
        Enum<"NotPresent", 0, "Read: error not present">,
        Enum<"Present", 1, "Read: error present">,
      ]>,
      Field<"FRAMING", 2, 1, ReadWriteOneToClear, "Framing error occurred", [
        Enum<"NotPresent", 0, "Read: error not present">,
        Enum<"Present", 1, "Read: error present">,
      ]>,
      Field<"BREAK", 3, 1, ReadWriteOneToClear, "Break condition", [
        Enum<"NotPresent", 0, "Read: error not present">,
        Enum<"Present", 1, "Read: error present">,
      ]>,
    ], "Error source">,
    Register<"ENABLE", 0x500, 32, [
      Field<"ENABLE", 0, 4, ReadWrite, "Enable or disable UART", [
        Enum<"Disabled", 0, "Disable UART">,
        Enum<"Enabled", 4, "Enable UART">,
      ]>,
    ], "Enable UART">,
    Register<"RXD", 0x518, 32, [
      Field<"RXD", 0, 8, Read, "RX data received in previous transfers, double buffered">,
    ], "RXD register">,
    Register<"TXD", 0x51c, 32, [
      Field<"TXD", 0, 8, Write, "TX data to be transferred">,
    ], "TXD register">,
    Register<"BAUDRATE", 0x524, 32, [
      Field<"BAUDRATE", 0, 32, ReadWrite, "Baud rate", [
        Enum<"Baud1200", 323584, "1200 baud (actual rate: 1205)">,
        Enum<"Baud2400", 643072, "2400 baud (actual rate: 2396)">,
        Enum<"Baud4800", 1290240, "4800 baud (actual rate: 4808)">,
        Enum<"Baud9600", 2576384, "9600 baud (actual rate: 9598)">,
        Enum<"Baud14400", 3866624, "14400 baud (actual rate: 14414)">,
        Enum<"Baud19200", 5152768, "19200 baud (actual rate: 19208)">,
        Enum<"Baud28800", 7729152, "28800 baud (actual rate: 28829)">,
        Enum<"Baud31250", 8388608, "31250 baud">,
        Enum<"Baud38400", 10309632, "38400 baud (actual rate: 38462)">,
        Enum<"Baud56000", 15007744, "56000 baud (actual rate: 55944)">,
        Enum<"Baud57600", 15462400, "57600 baud (actual rate: 57762)">,
        Enum<"Baud76800", 20615168, "76800 baud (actual rate: 76923)">,
        Enum<"Baud115200", 30924800, "115200 baud (actual rate: 115942)">,
        Enum<"Baud230400", 61845504, "230400 baud (actual rate: 231884)">,
        Enum<"Baud250000", 67108864, "250000 baud">,
        Enum<"Baud460800", 123695104, "460800 baud (actual rate: 470588)">,
        Enum<"Baud921600", 247386112, "921600 baud (actual rate: 941176)">,
        Enum<"Baud1M", 268435456, "1Mega baud">,
      ]>,
    ], "Baud rate. Accuracy depends on the HFCLK source selected.">,
    Register<"CONFIG", 0x56c, 32, [
      Field<"HWFC", 0, 1, ReadWrite, "Hardware flow control", [
        Enum<"Disabled", 0, "Disabled">,
        Enum<"Enabled", 1, "Enabled">,
      ]>,
      Field<"PARITY", 1, 3, ReadWrite, "Parity", [
        Enum<"Excluded", 0, "Exclude parity bit">,
        Enum<"Included", 7, "Include parity bit">,
      ]>,
      Field<"STOP", 4, 1, ReadWrite, "Stop bits", [
        Enum<"One", 0, "One stop bit">,
        Enum<"Two", 1, "Two stop bits">,
      ]>,
    ], "Configuration of parity and hardware flow control">,
  ];
}

class UART0Instance<string Name, int Base> : PeripheralInstance<Name, Base, UART0Peripheral>;
def UART0 : UART0Instance<"UART0", 0x40002000>;

#endif // _PERIPHERALS_UART0_TD
