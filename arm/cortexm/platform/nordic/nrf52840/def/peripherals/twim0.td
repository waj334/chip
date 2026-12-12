#ifndef _PERIPHERALS_TWIM0_TD
#define _PERIPHERALS_TWIM0_TD

include "base.td"

def TWIM0_PSELPeripheral : PeripheralType<"PSEL", "Unspecified"> {
  let accessWidth = 32;
  let registers = [
    Register<"SCL", 0x0, 32, [
      Field<"PIN", 0, 5, ReadWrite, "Pin number">,
      Field<"PORT", 5, 1, ReadWrite, "Port number">,
      Field<"CONNECT", 31, 1, ReadWrite, "Connection", [
        Enum<"Disconnected", 1, "Disconnect">,
        Enum<"Connected", 0, "Connect">,
      ]>,
    ], "Pin select for SCL signal">,
    Register<"SDA", 0x4, 32, [
      Field<"PIN", 0, 5, ReadWrite, "Pin number">,
      Field<"PORT", 5, 1, ReadWrite, "Port number">,
      Field<"CONNECT", 31, 1, ReadWrite, "Connection", [
        Enum<"Disconnected", 1, "Disconnect">,
        Enum<"Connected", 0, "Connect">,
      ]>,
    ], "Pin select for SDA signal">,
  ];
}

def TWIM0_RXDPeripheral : PeripheralType<"RXD", "RXD EasyDMA channel"> {
  let accessWidth = 32;
  let registers = [
    Register<"PTR", 0x0, 32, [
      Field<"PTR", 0, 32, ReadWrite, "Data pointer">,
    ], "Data pointer">,
    Register<"MAXCNT", 0x4, 32, [
      Field<"MAXCNT", 0, 16, ReadWrite, "Maximum number of bytes in receive buffer">,
    ], "Maximum number of bytes in receive buffer">,
    Register<"AMOUNT", 0x8, 32, [
      Field<"AMOUNT", 0, 16, Read, "Number of bytes transferred in the last transaction. In case of NACK error, includes the NACK'ed byte.">,
    ], "Number of bytes transferred in the last transaction">,
    Register<"LIST", 0xc, 32, [
      Field<"LIST", 0, 3, ReadWrite, "List type", [
        Enum<"Disabled", 0, "Disable EasyDMA list">,
        Enum<"ArrayList", 1, "Use array list">,
      ]>,
    ], "EasyDMA list type">,
  ];
}

def TWIM0_TXDPeripheral : PeripheralType<"TXD", "TXD EasyDMA channel"> {
  let accessWidth = 32;
  let registers = [
    Register<"PTR", 0x0, 32, [
      Field<"PTR", 0, 32, ReadWrite, "Data pointer">,
    ], "Data pointer">,
    Register<"MAXCNT", 0x4, 32, [
      Field<"MAXCNT", 0, 16, ReadWrite, "Maximum number of bytes in transmit buffer">,
    ], "Maximum number of bytes in transmit buffer">,
    Register<"AMOUNT", 0x8, 32, [
      Field<"AMOUNT", 0, 16, Read, "Number of bytes transferred in the last transaction. In case of NACK error, includes the NACK'ed byte.">,
    ], "Number of bytes transferred in the last transaction">,
    Register<"LIST", 0xc, 32, [
      Field<"LIST", 0, 3, ReadWrite, "List type", [
        Enum<"Disabled", 0, "Disable EasyDMA list">,
        Enum<"ArrayList", 1, "Use array list">,
      ]>,
    ], "EasyDMA list type">,
  ];
}

def TWIM0Peripheral : PeripheralType<"TWIM0", "I2C compatible Two-Wire Master Interface with EasyDMA 0"> {
  let accessWidth = 32;
  let subgroups = [
    PeripheralSubgroup<"PSEL", 0x508, 1, TWIM0_PSELPeripheral, 0>,
    PeripheralSubgroup<"RXD", 0x534, 1, TWIM0_RXDPeripheral, 0>,
    PeripheralSubgroup<"TXD", 0x544, 1, TWIM0_TXDPeripheral, 0>,
  ];
  let registers = [
    Register<"TASKS_STARTRX", 0x0, 32, [
      Field<"TASKS_STARTRX", 0, 1, Write, "Start TWI receive sequence", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Start TWI receive sequence">,
    Register<"TASKS_STARTTX", 0x8, 32, [
      Field<"TASKS_STARTTX", 0, 1, Write, "Start TWI transmit sequence", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Start TWI transmit sequence">,
    Register<"TASKS_STOP", 0x14, 32, [
      Field<"TASKS_STOP", 0, 1, Write, "Stop TWI transaction. Must be issued while the TWI master is not suspended.", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Stop TWI transaction. Must be issued while the TWI master is not suspended.">,
    Register<"TASKS_SUSPEND", 0x1c, 32, [
      Field<"TASKS_SUSPEND", 0, 1, Write, "Suspend TWI transaction", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Suspend TWI transaction">,
    Register<"TASKS_RESUME", 0x20, 32, [
      Field<"TASKS_RESUME", 0, 1, Write, "Resume TWI transaction", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Resume TWI transaction">,
    Register<"EVENTS_STOPPED", 0x104, 32, [
      Field<"EVENTS_STOPPED", 0, 1, ReadWrite, "TWI stopped", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "TWI stopped">,
    Register<"EVENTS_ERROR", 0x124, 32, [
      Field<"EVENTS_ERROR", 0, 1, ReadWrite, "TWI error", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "TWI error">,
    Register<"EVENTS_SUSPENDED", 0x148, 32, [
      Field<"EVENTS_SUSPENDED", 0, 1, ReadWrite, "SUSPEND task has been issued, TWI traffic is now suspended.", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "SUSPEND task has been issued, TWI traffic is now suspended.">,
    Register<"EVENTS_RXSTARTED", 0x14c, 32, [
      Field<"EVENTS_RXSTARTED", 0, 1, ReadWrite, "Receive sequence started", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Receive sequence started">,
    Register<"EVENTS_TXSTARTED", 0x150, 32, [
      Field<"EVENTS_TXSTARTED", 0, 1, ReadWrite, "Transmit sequence started", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Transmit sequence started">,
    Register<"EVENTS_LASTRX", 0x15c, 32, [
      Field<"EVENTS_LASTRX", 0, 1, ReadWrite, "Byte boundary, starting to receive the last byte", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Byte boundary, starting to receive the last byte">,
    Register<"EVENTS_LASTTX", 0x160, 32, [
      Field<"EVENTS_LASTTX", 0, 1, ReadWrite, "Byte boundary, starting to transmit the last byte", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Byte boundary, starting to transmit the last byte">,
    Register<"SHORTS", 0x200, 32, [
      Field<"LASTTX_STARTRX", 7, 1, ReadWrite, "Shortcut between event LASTTX and task STARTRX", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"LASTTX_SUSPEND", 8, 1, ReadWrite, "Shortcut between event LASTTX and task SUSPEND", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"LASTTX_STOP", 9, 1, ReadWrite, "Shortcut between event LASTTX and task STOP", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"LASTRX_STARTTX", 10, 1, ReadWrite, "Shortcut between event LASTRX and task STARTTX", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"LASTRX_SUSPEND", 11, 1, ReadWrite, "Shortcut between event LASTRX and task SUSPEND", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"LASTRX_STOP", 12, 1, ReadWrite, "Shortcut between event LASTRX and task STOP", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
    ], "Shortcuts between local events and tasks">,
    Register<"INTEN", 0x300, 32, [
      Field<"STOPPED", 1, 1, ReadWrite, "Enable or disable interrupt for event STOPPED", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"ERROR", 9, 1, ReadWrite, "Enable or disable interrupt for event ERROR", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"SUSPENDED", 18, 1, ReadWrite, "Enable or disable interrupt for event SUSPENDED", [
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
      Field<"LASTRX", 23, 1, ReadWrite, "Enable or disable interrupt for event LASTRX", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"LASTTX", 24, 1, ReadWrite, "Enable or disable interrupt for event LASTTX", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
    ], "Enable or disable interrupt">,
    Register<"INTENSET", 0x304, 32, [
      Field<"STOPPED", 1, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event STOPPED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"ERROR", 9, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event ERROR", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"SUSPENDED", 18, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event SUSPENDED", [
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
      Field<"LASTRX", 23, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event LASTRX", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"LASTTX", 24, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event LASTTX", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
    ], "Enable interrupt">,
    Register<"INTENCLR", 0x308, 32, [
      Field<"STOPPED", 1, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event STOPPED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"ERROR", 9, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event ERROR", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"SUSPENDED", 18, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event SUSPENDED", [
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
      Field<"LASTRX", 23, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event LASTRX", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"LASTTX", 24, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event LASTTX", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
    ], "Disable interrupt">,
    Register<"ERRORSRC", 0x4c4, 32, [
      Field<"OVERRUN", 0, 1, ReadWriteOneToClear, "Overrun error", [
        Enum<"NotReceived", 0, "Error did not occur">,
        Enum<"Received", 1, "Error occurred">,
      ]>,
      Field<"ANACK", 1, 1, ReadWriteOneToClear, "NACK received after sending the address (write '1' to clear)", [
        Enum<"NotReceived", 0, "Error did not occur">,
        Enum<"Received", 1, "Error occurred">,
      ]>,
      Field<"DNACK", 2, 1, ReadWriteOneToClear, "NACK received after sending a data byte (write '1' to clear)", [
        Enum<"NotReceived", 0, "Error did not occur">,
        Enum<"Received", 1, "Error occurred">,
      ]>,
    ], "Error source">,
    Register<"ENABLE", 0x500, 32, [
      Field<"ENABLE", 0, 4, ReadWrite, "Enable or disable TWIM", [
        Enum<"Disabled", 0, "Disable TWIM">,
        Enum<"Enabled", 6, "Enable TWIM">,
      ]>,
    ], "Enable TWIM">,
    Register<"FREQUENCY", 0x524, 32, [
      Field<"FREQUENCY", 0, 32, ReadWrite, "TWI master clock frequency", [
        Enum<"K100", 26738688, "100 kbps">,
        Enum<"K250", 67108864, "250 kbps">,
        Enum<"K400", 104857600, "400 kbps">,
      ]>,
    ], "TWI frequency. Accuracy depends on the HFCLK source selected.">,
    Register<"ADDRESS", 0x588, 32, [
      Field<"ADDRESS", 0, 7, ReadWrite, "Address used in the TWI transfer">,
    ], "Address used in the TWI transfer">,
  ];
}

class TWIM0Instance<string Name, int Base> : PeripheralInstance<Name, Base, TWIM0Peripheral>;
def TWIM0 : TWIM0Instance<"TWIM0", 0x40003000>;
def TWIM1 : TWIM0Instance<"TWIM1", 0x40004000>;

#endif // _PERIPHERALS_TWIM0_TD
