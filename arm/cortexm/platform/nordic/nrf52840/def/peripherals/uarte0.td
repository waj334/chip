#ifndef _PERIPHERALS_UARTE0_TD
#define _PERIPHERALS_UARTE0_TD

include "base.td"

def UARTE0_PSELPeripheral : PeripheralType<"PSEL", "Unspecified"> {
  let accessWidth = 32;
  let registers = [
    Register<"RTS", 0x0, 32, [
      Field<"PIN", 0, 5, ReadWrite, "Pin number">,
      Field<"PORT", 5, 1, ReadWrite, "Port number">,
      Field<"CONNECT", 31, 1, ReadWrite, "Connection", [
        Enum<"Disconnected", 1, "Disconnect">,
        Enum<"Connected", 0, "Connect">,
      ]>,
    ], "Pin select for RTS signal">,
    Register<"TXD", 0x4, 32, [
      Field<"PIN", 0, 5, ReadWrite, "Pin number">,
      Field<"PORT", 5, 1, ReadWrite, "Port number">,
      Field<"CONNECT", 31, 1, ReadWrite, "Connection", [
        Enum<"Disconnected", 1, "Disconnect">,
        Enum<"Connected", 0, "Connect">,
      ]>,
    ], "Pin select for TXD signal">,
    Register<"CTS", 0x8, 32, [
      Field<"PIN", 0, 5, ReadWrite, "Pin number">,
      Field<"PORT", 5, 1, ReadWrite, "Port number">,
      Field<"CONNECT", 31, 1, ReadWrite, "Connection", [
        Enum<"Disconnected", 1, "Disconnect">,
        Enum<"Connected", 0, "Connect">,
      ]>,
    ], "Pin select for CTS signal">,
    Register<"RXD", 0xc, 32, [
      Field<"PIN", 0, 5, ReadWrite, "Pin number">,
      Field<"PORT", 5, 1, ReadWrite, "Port number">,
      Field<"CONNECT", 31, 1, ReadWrite, "Connection", [
        Enum<"Disconnected", 1, "Disconnect">,
        Enum<"Connected", 0, "Connect">,
      ]>,
    ], "Pin select for RXD signal">,
  ];
}

def UARTE0_RXDPeripheral : PeripheralType<"RXD", "RXD EasyDMA channel"> {
  let accessWidth = 32;
  let registers = [
    Register<"PTR", 0x0, 32, [
      Field<"PTR", 0, 32, ReadWrite, "Data pointer">,
    ], "Data pointer">,
    Register<"MAXCNT", 0x4, 32, [
      Field<"MAXCNT", 0, 16, ReadWrite, "Maximum number of bytes in receive buffer">,
    ], "Maximum number of bytes in receive buffer">,
    Register<"AMOUNT", 0x8, 32, [
      Field<"AMOUNT", 0, 16, Read, "Number of bytes transferred in the last transaction">,
    ], "Number of bytes transferred in the last transaction">,
  ];
}

def UARTE0_TXDPeripheral : PeripheralType<"TXD", "TXD EasyDMA channel"> {
  let accessWidth = 32;
  let registers = [
    Register<"PTR", 0x0, 32, [
      Field<"PTR", 0, 32, ReadWrite, "Data pointer">,
    ], "Data pointer">,
    Register<"MAXCNT", 0x4, 32, [
      Field<"MAXCNT", 0, 16, ReadWrite, "Maximum number of bytes in transmit buffer">,
    ], "Maximum number of bytes in transmit buffer">,
    Register<"AMOUNT", 0x8, 32, [
      Field<"AMOUNT", 0, 16, Read, "Number of bytes transferred in the last transaction">,
    ], "Number of bytes transferred in the last transaction">,
  ];
}

def UARTE0Peripheral : PeripheralType<"UARTE0", "UART with EasyDMA 0"> {
  let accessWidth = 32;
  let subgroups = [
    PeripheralSubgroup<"PSEL", 0x508, 1, UARTE0_PSELPeripheral, 0>,
    PeripheralSubgroup<"RXD", 0x534, 1, UARTE0_RXDPeripheral, 0>,
    PeripheralSubgroup<"TXD", 0x544, 1, UARTE0_TXDPeripheral, 0>,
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
    Register<"TASKS_FLUSHRX", 0x2c, 32, [
      Field<"TASKS_FLUSHRX", 0, 1, Write, "Flush RX FIFO into RX buffer", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Flush RX FIFO into RX buffer">,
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
      Field<"EVENTS_RXDRDY", 0, 1, ReadWrite, "Data received in RXD (but potentially not yet transferred to Data RAM)", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Data received in RXD (but potentially not yet transferred to Data RAM)">,
    Register<"EVENTS_ENDRX", 0x110, 32, [
      Field<"EVENTS_ENDRX", 0, 1, ReadWrite, "Receive buffer is filled up", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Receive buffer is filled up">,
    Register<"EVENTS_TXDRDY", 0x11c, 32, [
      Field<"EVENTS_TXDRDY", 0, 1, ReadWrite, "Data sent from TXD", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Data sent from TXD">,
    Register<"EVENTS_ENDTX", 0x120, 32, [
      Field<"EVENTS_ENDTX", 0, 1, ReadWrite, "Last TX byte transmitted", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Last TX byte transmitted">,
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
    Register<"EVENTS_RXSTARTED", 0x14c, 32, [
      Field<"EVENTS_RXSTARTED", 0, 1, ReadWrite, "UART receiver has started", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "UART receiver has started">,
    Register<"EVENTS_TXSTARTED", 0x150, 32, [
      Field<"EVENTS_TXSTARTED", 0, 1, ReadWrite, "UART transmitter has started", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "UART transmitter has started">,
    Register<"EVENTS_TXSTOPPED", 0x158, 32, [
      Field<"EVENTS_TXSTOPPED", 0, 1, ReadWrite, "Transmitter stopped", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Transmitter stopped">,
    Register<"SHORTS", 0x200, 32, [
      Field<"ENDRX_STARTRX", 5, 1, ReadWrite, "Shortcut between event ENDRX and task STARTRX", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"ENDRX_STOPRX", 6, 1, ReadWrite, "Shortcut between event ENDRX and task STOPRX", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
    ], "Shortcuts between local events and tasks">,
    Register<"INTEN", 0x300, 32, [
      Field<"CTS", 0, 1, ReadWrite, "Enable or disable interrupt for event CTS", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"NCTS", 1, 1, ReadWrite, "Enable or disable interrupt for event NCTS", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"RXDRDY", 2, 1, ReadWrite, "Enable or disable interrupt for event RXDRDY", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"ENDRX", 4, 1, ReadWrite, "Enable or disable interrupt for event ENDRX", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"TXDRDY", 7, 1, ReadWrite, "Enable or disable interrupt for event TXDRDY", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"ENDTX", 8, 1, ReadWrite, "Enable or disable interrupt for event ENDTX", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"ERROR", 9, 1, ReadWrite, "Enable or disable interrupt for event ERROR", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"RXTO", 17, 1, ReadWrite, "Enable or disable interrupt for event RXTO", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"RXSTARTED", 19, 1, ReadWrite, "Enable or disable interrupt for event RXSTARTED", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"TXSTARTED", 20, 1, ReadWrite, "Enable or disable interrupt for event TXSTARTED", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"TXSTOPPED", 22, 1, ReadWrite, "Enable or disable interrupt for event TXSTOPPED", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
    ], "Enable or disable interrupt">,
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
      Field<"ENDRX", 4, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event ENDRX", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"TXDRDY", 7, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event TXDRDY", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"ENDTX", 8, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event ENDTX", [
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
      Field<"RXSTARTED", 19, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event RXSTARTED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"TXSTARTED", 20, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event TXSTARTED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"TXSTOPPED", 22, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event TXSTOPPED", [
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
      Field<"ENDRX", 4, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event ENDRX", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"TXDRDY", 7, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event TXDRDY", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"ENDTX", 8, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event ENDTX", [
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
      Field<"RXSTARTED", 19, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event RXSTARTED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"TXSTARTED", 20, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event TXSTARTED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"TXSTOPPED", 22, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event TXSTOPPED", [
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
    ], "Error source This register is read/write one to clear.">,
    Register<"ENABLE", 0x500, 32, [
      Field<"ENABLE", 0, 4, ReadWrite, "Enable or disable UARTE", [
        Enum<"Disabled", 0, "Disable UARTE">,
        Enum<"Enabled", 8, "Enable UARTE">,
      ]>,
    ], "Enable UART">,
    Register<"BAUDRATE", 0x524, 32, [
      Field<"BAUDRATE", 0, 32, ReadWrite, "Baud rate", [
        Enum<"Baud1200", 323584, "1200 baud (actual rate: 1205)">,
        Enum<"Baud2400", 643072, "2400 baud (actual rate: 2396)">,
        Enum<"Baud4800", 1290240, "4800 baud (actual rate: 4808)">,
        Enum<"Baud9600", 2576384, "9600 baud (actual rate: 9598)">,
        Enum<"Baud14400", 3862528, "14400 baud (actual rate: 14401)">,
        Enum<"Baud19200", 5152768, "19200 baud (actual rate: 19208)">,
        Enum<"Baud28800", 7716864, "28800 baud (actual rate: 28777)">,
        Enum<"Baud31250", 8388608, "31250 baud">,
        Enum<"Baud38400", 10289152, "38400 baud (actual rate: 38369)">,
        Enum<"Baud56000", 15007744, "56000 baud (actual rate: 55944)">,
        Enum<"Baud57600", 15400960, "57600 baud (actual rate: 57554)">,
        Enum<"Baud76800", 20615168, "76800 baud (actual rate: 76923)">,
        Enum<"Baud115200", 30801920, "115200 baud (actual rate: 115108)">,
        Enum<"Baud230400", 61865984, "230400 baud (actual rate: 231884)">,
        Enum<"Baud250000", 67108864, "250000 baud">,
        Enum<"Baud460800", 121634816, "460800 baud (actual rate: 457143)">,
        Enum<"Baud921600", 251658240, "921600 baud (actual rate: 941176)">,
        Enum<"Baud1M", 268435456, "1 megabaud">,
      ]>,
    ], "Baud rate. Accuracy depends on the HFCLK source selected.">,
    Register<"CONFIG", 0x56c, 32, [
      Field<"HWFC", 0, 1, ReadWrite, "Hardware flow control", [
        Enum<"Disabled", 0, "Disabled">,
        Enum<"Enabled", 1, "Enabled">,
      ]>,
      Field<"PARITY", 1, 3, ReadWrite, "Parity", [
        Enum<"Excluded", 0, "Exclude parity bit">,
        Enum<"Included", 7, "Include even parity bit">,
      ]>,
      Field<"STOP", 4, 1, ReadWrite, "Stop bits", [
        Enum<"One", 0, "One stop bit">,
        Enum<"Two", 1, "Two stop bits">,
      ]>,
    ], "Configuration of parity and hardware flow control">,
  ];
}

class UARTE0Instance<string Name, int Base> : PeripheralInstance<Name, Base, UARTE0Peripheral>;
def UARTE0 : UARTE0Instance<"UARTE0", 0x40002000>;
def UARTE1 : UARTE0Instance<"UARTE1", 0x40028000>;

#endif // _PERIPHERALS_UARTE0_TD
