#ifndef _PERIPHERALS_TWI0_TD
#define _PERIPHERALS_TWI0_TD

include "base.td"

def TWI0_PSELPeripheral : PeripheralType<"PSEL", "Unspecified"> {
  let accessWidth = 32;
  let registers = [
    Register<"SCL", 0x0, 32, [
      Field<"PIN", 0, 5, ReadWrite, "Pin number">,
      Field<"PORT", 5, 1, ReadWrite, "Port number">,
      Field<"CONNECT", 31, 1, ReadWrite, "Connection", [
        Enum<"Disconnected", 1, "Disconnect">,
        Enum<"Connected", 0, "Connect">,
      ]>,
    ], "Pin select for SCL">,
    Register<"SDA", 0x4, 32, [
      Field<"PIN", 0, 5, ReadWrite, "Pin number">,
      Field<"PORT", 5, 1, ReadWrite, "Port number">,
      Field<"CONNECT", 31, 1, ReadWrite, "Connection", [
        Enum<"Disconnected", 1, "Disconnect">,
        Enum<"Connected", 0, "Connect">,
      ]>,
    ], "Pin select for SDA">,
  ];
}

def TWI0Peripheral : PeripheralType<"TWI0", "I2C compatible Two-Wire Interface 0"> {
  let accessWidth = 32;
  let subgroups = [
    PeripheralSubgroup<"PSEL", 0x508, 1, TWI0_PSELPeripheral, 0>,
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
    Register<"EVENTS_STOPPED", 0x104, 32, [
      Field<"EVENTS_STOPPED", 0, 1, ReadWrite, "TWI stopped", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "TWI stopped">,
    Register<"EVENTS_RXDREADY", 0x108, 32, [
      Field<"EVENTS_RXDREADY", 0, 1, ReadWrite, "TWI RXD byte received", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "TWI RXD byte received">,
    Register<"EVENTS_TXDSENT", 0x11c, 32, [
      Field<"EVENTS_TXDSENT", 0, 1, ReadWrite, "TWI TXD byte sent", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "TWI TXD byte sent">,
    Register<"EVENTS_ERROR", 0x124, 32, [
      Field<"EVENTS_ERROR", 0, 1, ReadWrite, "TWI error", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "TWI error">,
    Register<"EVENTS_BB", 0x138, 32, [
      Field<"EVENTS_BB", 0, 1, ReadWrite, "TWI byte boundary, generated before each byte that is sent or received", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "TWI byte boundary, generated before each byte that is sent or received">,
    Register<"EVENTS_SUSPENDED", 0x148, 32, [
      Field<"EVENTS_SUSPENDED", 0, 1, ReadWrite, "TWI entered the suspended state", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "TWI entered the suspended state">,
    Register<"SHORTS", 0x200, 32, [
      Field<"BB_SUSPEND", 0, 1, ReadWrite, "Shortcut between event BB and task SUSPEND", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"BB_STOP", 1, 1, ReadWrite, "Shortcut between event BB and task STOP", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
    ], "Shortcuts between local events and tasks">,
    Register<"INTENSET", 0x304, 32, [
      Field<"STOPPED", 1, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event STOPPED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"RXDREADY", 2, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event RXDREADY", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"TXDSENT", 7, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event TXDSENT", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"ERROR", 9, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event ERROR", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"BB", 14, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event BB", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"SUSPENDED", 18, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event SUSPENDED", [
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
      Field<"RXDREADY", 2, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event RXDREADY", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"TXDSENT", 7, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event TXDSENT", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"ERROR", 9, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event ERROR", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"BB", 14, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event BB", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"SUSPENDED", 18, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event SUSPENDED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
    ], "Disable interrupt">,
    Register<"ERRORSRC", 0x4c4, 32, [
      Field<"OVERRUN", 0, 1, ReadWriteOneToClear, "Overrun error", [
        Enum<"NotPresent", 0, "Read: no overrun occured">,
        Enum<"Present", 1, "Read: overrun occured">,
      ]>,
      Field<"ANACK", 1, 1, ReadWriteOneToClear, "NACK received after sending the address (write '1' to clear)", [
        Enum<"NotPresent", 0, "Read: error not present">,
        Enum<"Present", 1, "Read: error present">,
      ]>,
      Field<"DNACK", 2, 1, ReadWriteOneToClear, "NACK received after sending a data byte (write '1' to clear)", [
        Enum<"NotPresent", 0, "Read: error not present">,
        Enum<"Present", 1, "Read: error present">,
      ]>,
    ], "Error source">,
    Register<"ENABLE", 0x500, 32, [
      Field<"ENABLE", 0, 4, ReadWrite, "Enable or disable TWI", [
        Enum<"Disabled", 0, "Disable TWI">,
        Enum<"Enabled", 5, "Enable TWI">,
      ]>,
    ], "Enable TWI">,
    Register<"RXD", 0x518, 32, [
      Field<"RXD", 0, 8, Read, "RXD register">,
    ], "RXD register">,
    Register<"TXD", 0x51c, 32, [
      Field<"TXD", 0, 8, ReadWrite, "TXD register">,
    ], "TXD register">,
    Register<"FREQUENCY", 0x524, 32, [
      Field<"FREQUENCY", 0, 32, ReadWrite, "TWI master clock frequency", [
        Enum<"K100", 26738688, "100 kbps">,
        Enum<"K250", 67108864, "250 kbps">,
        Enum<"K400", 107479040, "400 kbps (actual rate 410.256 kbps)">,
      ]>,
    ], "TWI frequency. Accuracy depends on the HFCLK source selected.">,
    Register<"ADDRESS", 0x588, 32, [
      Field<"ADDRESS", 0, 7, ReadWrite, "Address used in the TWI transfer">,
    ], "Address used in the TWI transfer">,
  ];
}

class TWI0Instance<string Name, int Base> : PeripheralInstance<Name, Base, TWI0Peripheral>;
def TWI0 : TWI0Instance<"TWI0", 0x40003000>;
def TWI1 : TWI0Instance<"TWI1", 0x40004000>;

#endif // _PERIPHERALS_TWI0_TD
