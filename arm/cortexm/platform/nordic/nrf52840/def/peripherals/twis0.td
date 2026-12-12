#ifndef _PERIPHERALS_TWIS0_TD
#define _PERIPHERALS_TWIS0_TD

include "base.td"

def TWIS0_PSELPeripheral : PeripheralType<"PSEL", "Unspecified"> {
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

def TWIS0_RXDPeripheral : PeripheralType<"RXD", "RXD EasyDMA channel"> {
  let accessWidth = 32;
  let registers = [
    Register<"PTR", 0x0, 32, [
      Field<"PTR", 0, 32, ReadWrite, "RXD Data pointer">,
    ], "RXD Data pointer">,
    Register<"MAXCNT", 0x4, 32, [
      Field<"MAXCNT", 0, 16, ReadWrite, "Maximum number of bytes in RXD buffer">,
    ], "Maximum number of bytes in RXD buffer">,
    Register<"AMOUNT", 0x8, 32, [
      Field<"AMOUNT", 0, 16, Read, "Number of bytes transferred in the last RXD transaction">,
    ], "Number of bytes transferred in the last RXD transaction">,
    Register<"LIST", 0xc, 32, [
      Field<"LIST", 0, 2, ReadWrite, "List type", [
        Enum<"Disabled", 0, "Disable EasyDMA list">,
        Enum<"ArrayList", 1, "Use array list">,
      ]>,
    ], "EasyDMA list type">,
  ];
}

def TWIS0_TXDPeripheral : PeripheralType<"TXD", "TXD EasyDMA channel"> {
  let accessWidth = 32;
  let registers = [
    Register<"PTR", 0x0, 32, [
      Field<"PTR", 0, 32, ReadWrite, "TXD Data pointer">,
    ], "TXD Data pointer">,
    Register<"MAXCNT", 0x4, 32, [
      Field<"MAXCNT", 0, 16, ReadWrite, "Maximum number of bytes in TXD buffer">,
    ], "Maximum number of bytes in TXD buffer">,
    Register<"AMOUNT", 0x8, 32, [
      Field<"AMOUNT", 0, 16, Read, "Number of bytes transferred in the last TXD transaction">,
    ], "Number of bytes transferred in the last TXD transaction">,
    Register<"LIST", 0xc, 32, [
      Field<"LIST", 0, 2, ReadWrite, "List type", [
        Enum<"Disabled", 0, "Disable EasyDMA list">,
        Enum<"ArrayList", 1, "Use array list">,
      ]>,
    ], "EasyDMA list type">,
  ];
}

def TWIS0Peripheral : PeripheralType<"TWIS0", "I2C compatible Two-Wire Slave Interface with EasyDMA 0"> {
  let accessWidth = 32;
  let subgroups = [
    PeripheralSubgroup<"PSEL", 0x508, 1, TWIS0_PSELPeripheral, 0>,
    PeripheralSubgroup<"RXD", 0x534, 1, TWIS0_RXDPeripheral, 0>,
    PeripheralSubgroup<"TXD", 0x544, 1, TWIS0_TXDPeripheral, 0>,
  ];
  let registers = [
    Register<"TASKS_STOP", 0x14, 32, [
      Field<"TASKS_STOP", 0, 1, Write, "Stop TWI transaction", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Stop TWI transaction">,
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
    Register<"TASKS_PREPARERX", 0x30, 32, [
      Field<"TASKS_PREPARERX", 0, 1, Write, "Prepare the TWI slave to respond to a write command", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Prepare the TWI slave to respond to a write command">,
    Register<"TASKS_PREPARETX", 0x34, 32, [
      Field<"TASKS_PREPARETX", 0, 1, Write, "Prepare the TWI slave to respond to a read command", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Prepare the TWI slave to respond to a read command">,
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
    Register<"EVENTS_WRITE", 0x164, 32, [
      Field<"EVENTS_WRITE", 0, 1, ReadWrite, "Write command received", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Write command received">,
    Register<"EVENTS_READ", 0x168, 32, [
      Field<"EVENTS_READ", 0, 1, ReadWrite, "Read command received", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Read command received">,
    Register<"SHORTS", 0x200, 32, [
      Field<"WRITE_SUSPEND", 13, 1, ReadWrite, "Shortcut between event WRITE and task SUSPEND", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"READ_SUSPEND", 14, 1, ReadWrite, "Shortcut between event READ and task SUSPEND", [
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
      Field<"RXSTARTED", 19, 1, ReadWrite, "Enable or disable interrupt for event RXSTARTED", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"TXSTARTED", 20, 1, ReadWrite, "Enable or disable interrupt for event TXSTARTED", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"WRITE", 25, 1, ReadWrite, "Enable or disable interrupt for event WRITE", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"READ", 26, 1, ReadWrite, "Enable or disable interrupt for event READ", [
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
      Field<"WRITE", 25, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event WRITE", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"READ", 26, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event READ", [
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
      Field<"WRITE", 25, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event WRITE", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"READ", 26, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event READ", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
    ], "Disable interrupt">,
    Register<"ERRORSRC", 0x4d0, 32, [
      Field<"OVERFLOW", 0, 1, ReadWriteOneToClear, "RX buffer overflow detected, and prevented", [
        Enum<"NotDetected", 0, "Error did not occur">,
        Enum<"Detected", 1, "Error occurred">,
      ]>,
      Field<"DNACK", 2, 1, ReadWriteOneToClear, "NACK sent after receiving a data byte", [
        Enum<"NotReceived", 0, "Error did not occur">,
        Enum<"Received", 1, "Error occurred">,
      ]>,
      Field<"OVERREAD", 3, 1, ReadWriteOneToClear, "TX buffer over-read detected, and prevented", [
        Enum<"NotDetected", 0, "Error did not occur">,
        Enum<"Detected", 1, "Error occurred">,
      ]>,
    ], "Error source">,
    Register<"MATCH", 0x4d4, 32, [
      Field<"MATCH", 0, 1, Read, "Indication of which address in {ADDRESS} that matched the incoming address">,
    ], "Status register indicating which address had a match">,
    Register<"ENABLE", 0x500, 32, [
      Field<"ENABLE", 0, 4, ReadWrite, "Enable or disable TWIS", [
        Enum<"Disabled", 0, "Disable TWIS">,
        Enum<"Enabled", 9, "Enable TWIS">,
      ]>,
    ], "Enable TWIS">,
    RepeatingRegister<"ADDRESS", 2, 0x588, 32, [
      Field<"ADDRESS", 0, 7, ReadWrite, "TWI slave address">,
    ], "Description collection: TWI slave address n">,
    Register<"CONFIG", 0x594, 32, [
      Field<"ADDRESS0", 0, 1, ReadWrite, "Enable or disable address matching on ADDRESS[0]", [
        Enum<"Disabled", 0, "Disabled">,
        Enum<"Enabled", 1, "Enabled">,
      ]>,
      Field<"ADDRESS1", 1, 1, ReadWrite, "Enable or disable address matching on ADDRESS[1]", [
        Enum<"Disabled", 0, "Disabled">,
        Enum<"Enabled", 1, "Enabled">,
      ]>,
    ], "Configuration register for the address match mechanism">,
    Register<"ORC", 0x5c0, 32, [
      Field<"ORC", 0, 8, ReadWrite, "Over-read character. Character sent out in case of an over-read of the transmit buffer.">,
    ], "Over-read character. Character sent out in case of an over-read of the transmit buffer.">,
  ];
}

class TWIS0Instance<string Name, int Base> : PeripheralInstance<Name, Base, TWIS0Peripheral>;
def TWIS0 : TWIS0Instance<"TWIS0", 0x40003000>;
def TWIS1 : TWIS0Instance<"TWIS1", 0x40004000>;

#endif // _PERIPHERALS_TWIS0_TD
