#ifndef _PERIPHERALS_ATSAMX5X_EVSYS_TD
#define _PERIPHERALS_ATSAMX5X_EVSYS_TD

include "base.td"

def EVSYS_CHANNELPeripheral : PeripheralType<"CHANNEL", ""> {
  let size = 8;
  let registers = [
    Register<"CHANNEL", 0x0, 32, [
      Field<"EVGEN", 0, 7, ReadWrite, "Event Generator Selection">,
      Field<"PATH", 8, 2, ReadWrite, "Path Selection", [
        Enum<"SYNCHRONOUS", 0, "Synchronous path">,
        Enum<"RESYNCHRONIZED", 1, "Resynchronized path">,
        Enum<"ASYNCHRONOUS", 2, "Asynchronous path">,
      ]>,
      Field<"EDGSEL", 10, 2, ReadWrite, "Edge Detection Selection", [
        Enum<"NO_EVT_OUTPUT", 0, "No event output when using the resynchronized or synchronous path">,
        Enum<"RISING_EDGE", 1, "Event detection only on the rising edge of the signal from the event generator when using the resynchronized or synchronous path">,
        Enum<"FALLING_EDGE", 2, "Event detection only on the falling edge of the signal from the event generator when using the resynchronized or synchronous path">,
        Enum<"BOTH_EDGES", 3, "Event detection on rising and falling edges of the signal from the event generator when using the resynchronized or synchronous path">,
      ]>,
      Field<"RUNSTDBY", 14, 1, ReadWrite, "Run in standby">,
      Field<"ONDEMAND", 15, 1, ReadWrite, "Generic Clock On Demand">,
    ], "Channel n Control">,
    Register<"CHINTENCLR", 0x4, 8, [
      Field<"OVR", 0, 1, ReadWriteOneToClear, "Channel Overrun Interrupt Disable">,
      Field<"EVD", 1, 1, ReadWriteOneToClear, "Channel Event Detected Interrupt Disable">,
    ], "Channel n Interrupt Enable Clear">,
    Register<"CHINTENSET", 0x5, 8, [
      Field<"OVR", 0, 1, ReadWriteOneToSet, "Channel Overrun Interrupt Enable">,
      Field<"EVD", 1, 1, ReadWriteOneToSet, "Channel Event Detected Interrupt Enable">,
    ], "Channel n Interrupt Enable Set">,
    Register<"CHINTFLAG", 0x6, 8, [
      Field<"OVR", 0, 1, ReadWriteOneToClear, "Channel Overrun">,
      Field<"EVD", 1, 1, ReadWriteOneToClear, "Channel Event Detected">,
    ], "Channel n Interrupt Flag Status and Clear">,
    Register<"CHSTATUS", 0x7, 8, [
      Field<"RDYUSR", 0, 1, ReadOnly, "Ready User">,
      Field<"BUSYCH", 1, 1, ReadOnly, "Busy Channel">,
    ], "Channel n Status">,
  ];
}

def EVSYSPeripheral : PeripheralType<"EVSYS", "Event System Interface"> {
  let subgroups = [
    PeripheralSubgroup<"CHANNEL", 0x20, 32, EVSYS_CHANNELPeripheral, 8>,
  ];
  let registers = [
    Register<"CTRLA", 0x0, 8, [
      Field<"SWRST", 0, 1, ReadWriteOneToSet, "Software Reset">,
    ], "Control">,
    Register<"SWEVT", 0x4, 32, [
      Field<"CHANNEL0", 0, 1, WriteOnly, "Channel 0 Software Selection">,
      Field<"CHANNEL1", 1, 1, WriteOnly, "Channel 1 Software Selection">,
      Field<"CHANNEL2", 2, 1, WriteOnly, "Channel 2 Software Selection">,
      Field<"CHANNEL3", 3, 1, WriteOnly, "Channel 3 Software Selection">,
      Field<"CHANNEL4", 4, 1, WriteOnly, "Channel 4 Software Selection">,
      Field<"CHANNEL5", 5, 1, WriteOnly, "Channel 5 Software Selection">,
      Field<"CHANNEL6", 6, 1, WriteOnly, "Channel 6 Software Selection">,
      Field<"CHANNEL7", 7, 1, WriteOnly, "Channel 7 Software Selection">,
      Field<"CHANNEL8", 8, 1, WriteOnly, "Channel 8 Software Selection">,
      Field<"CHANNEL9", 9, 1, WriteOnly, "Channel 9 Software Selection">,
      Field<"CHANNEL10", 10, 1, WriteOnly, "Channel 10 Software Selection">,
      Field<"CHANNEL11", 11, 1, WriteOnly, "Channel 11 Software Selection">,
      Field<"CHANNEL12", 12, 1, WriteOnly, "Channel 12 Software Selection">,
      Field<"CHANNEL13", 13, 1, WriteOnly, "Channel 13 Software Selection">,
      Field<"CHANNEL14", 14, 1, WriteOnly, "Channel 14 Software Selection">,
      Field<"CHANNEL15", 15, 1, WriteOnly, "Channel 15 Software Selection">,
      Field<"CHANNEL16", 16, 1, WriteOnly, "Channel 16 Software Selection">,
      Field<"CHANNEL17", 17, 1, WriteOnly, "Channel 17 Software Selection">,
      Field<"CHANNEL18", 18, 1, WriteOnly, "Channel 18 Software Selection">,
      Field<"CHANNEL19", 19, 1, WriteOnly, "Channel 19 Software Selection">,
      Field<"CHANNEL20", 20, 1, WriteOnly, "Channel 20 Software Selection">,
      Field<"CHANNEL21", 21, 1, WriteOnly, "Channel 21 Software Selection">,
      Field<"CHANNEL22", 22, 1, WriteOnly, "Channel 22 Software Selection">,
      Field<"CHANNEL23", 23, 1, WriteOnly, "Channel 23 Software Selection">,
      Field<"CHANNEL24", 24, 1, WriteOnly, "Channel 24 Software Selection">,
      Field<"CHANNEL25", 25, 1, WriteOnly, "Channel 25 Software Selection">,
      Field<"CHANNEL26", 26, 1, WriteOnly, "Channel 26 Software Selection">,
      Field<"CHANNEL27", 27, 1, WriteOnly, "Channel 27 Software Selection">,
      Field<"CHANNEL28", 28, 1, WriteOnly, "Channel 28 Software Selection">,
      Field<"CHANNEL29", 29, 1, WriteOnly, "Channel 29 Software Selection">,
      Field<"CHANNEL30", 30, 1, WriteOnly, "Channel 30 Software Selection">,
      Field<"CHANNEL31", 31, 1, WriteOnly, "Channel 31 Software Selection">,
    ], "Software Event">,
    Register<"PRICTRL", 0x8, 8, [
      Field<"PRI", 0, 4, ReadWrite, "Channel Priority Number">,
      Field<"RREN", 7, 1, ReadWrite, "Round-Robin Scheduling Enable">,
    ], "Priority Control">,
    Register<"INTPEND", 0x10, 16, [
      Field<"ID", 0, 4, ReadWrite, "Channel ID">,
      Field<"OVR", 8, 1, ReadWriteOneToClear, "Channel Overrun">,
      Field<"EVD", 9, 1, ReadWriteOneToClear, "Channel Event Detected">,
      Field<"READY", 14, 1, Read, "Ready">,
      Field<"BUSY", 15, 1, Read, "Busy">,
    ], "Channel Pending Interrupt">,
    Register<"INTSTATUS", 0x14, 32, [
      Field<"CHINT0", 0, 1, ReadOnly, "Channel 0 Pending Interrupt">,
      Field<"CHINT1", 1, 1, ReadOnly, "Channel 1 Pending Interrupt">,
      Field<"CHINT2", 2, 1, ReadOnly, "Channel 2 Pending Interrupt">,
      Field<"CHINT3", 3, 1, ReadOnly, "Channel 3 Pending Interrupt">,
      Field<"CHINT4", 4, 1, ReadOnly, "Channel 4 Pending Interrupt">,
      Field<"CHINT5", 5, 1, ReadOnly, "Channel 5 Pending Interrupt">,
      Field<"CHINT6", 6, 1, ReadOnly, "Channel 6 Pending Interrupt">,
      Field<"CHINT7", 7, 1, ReadOnly, "Channel 7 Pending Interrupt">,
      Field<"CHINT8", 8, 1, ReadOnly, "Channel 8 Pending Interrupt">,
      Field<"CHINT9", 9, 1, ReadOnly, "Channel 9 Pending Interrupt">,
      Field<"CHINT10", 10, 1, ReadOnly, "Channel 10 Pending Interrupt">,
      Field<"CHINT11", 11, 1, ReadOnly, "Channel 11 Pending Interrupt">,
    ], "Interrupt Status">,
    Register<"BUSYCH", 0x18, 32, [
      Field<"BUSYCH0", 0, 1, ReadOnly, "Busy Channel 0">,
      Field<"BUSYCH1", 1, 1, ReadOnly, "Busy Channel 1">,
      Field<"BUSYCH2", 2, 1, ReadOnly, "Busy Channel 2">,
      Field<"BUSYCH3", 3, 1, ReadOnly, "Busy Channel 3">,
      Field<"BUSYCH4", 4, 1, ReadOnly, "Busy Channel 4">,
      Field<"BUSYCH5", 5, 1, ReadOnly, "Busy Channel 5">,
      Field<"BUSYCH6", 6, 1, ReadOnly, "Busy Channel 6">,
      Field<"BUSYCH7", 7, 1, ReadOnly, "Busy Channel 7">,
      Field<"BUSYCH8", 8, 1, ReadOnly, "Busy Channel 8">,
      Field<"BUSYCH9", 9, 1, ReadOnly, "Busy Channel 9">,
      Field<"BUSYCH10", 10, 1, ReadOnly, "Busy Channel 10">,
      Field<"BUSYCH11", 11, 1, ReadOnly, "Busy Channel 11">,
    ], "Busy Channels">,
    Register<"READYUSR", 0x1c, 32, [
      Field<"READYUSR0", 0, 1, ReadOnly, "Ready User for Channel 0">,
      Field<"READYUSR1", 1, 1, ReadOnly, "Ready User for Channel 1">,
      Field<"READYUSR2", 2, 1, ReadOnly, "Ready User for Channel 2">,
      Field<"READYUSR3", 3, 1, ReadOnly, "Ready User for Channel 3">,
      Field<"READYUSR4", 4, 1, ReadOnly, "Ready User for Channel 4">,
      Field<"READYUSR5", 5, 1, ReadOnly, "Ready User for Channel 5">,
      Field<"READYUSR6", 6, 1, ReadOnly, "Ready User for Channel 6">,
      Field<"READYUSR7", 7, 1, ReadOnly, "Ready User for Channel 7">,
      Field<"READYUSR8", 8, 1, ReadOnly, "Ready User for Channel 8">,
      Field<"READYUSR9", 9, 1, ReadOnly, "Ready User for Channel 9">,
      Field<"READYUSR10", 10, 1, ReadOnly, "Ready User for Channel 10">,
      Field<"READYUSR11", 11, 1, ReadOnly, "Ready User for Channel 11">,
    ], "Ready Users">,
    RepeatingRegister<"USER", 67, 0x120, 32, [
      Field<"CHANNEL", 0, 6, ReadWrite, "Channel Event Selection">,
    ], "User Multiplexer n">,
  ];
}

def EVSYS : PeripheralInstance<"EVSYS", 0x4100e000, EVSYSPeripheral>;

#endif // _PERIPHERALS_ATSAMX5X_EVSYS_TD
