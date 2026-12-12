#ifndef _PERIPHERALS_RADIO_TD
#define _PERIPHERALS_RADIO_TD

include "base.td"

def RADIOPeripheral : PeripheralType<"RADIO", "2.4 GHz radio"> {
  let accessWidth = 32;
  let registers = [
    Register<"TASKS_TXEN", 0x0, 32, [
      Field<"TASKS_TXEN", 0, 1, Write, "Enable RADIO in TX mode", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Enable RADIO in TX mode">,
    Register<"TASKS_RXEN", 0x4, 32, [
      Field<"TASKS_RXEN", 0, 1, Write, "Enable RADIO in RX mode", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Enable RADIO in RX mode">,
    Register<"TASKS_START", 0x8, 32, [
      Field<"TASKS_START", 0, 1, Write, "Start RADIO", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Start RADIO">,
    Register<"TASKS_STOP", 0xc, 32, [
      Field<"TASKS_STOP", 0, 1, Write, "Stop RADIO", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Stop RADIO">,
    Register<"TASKS_DISABLE", 0x10, 32, [
      Field<"TASKS_DISABLE", 0, 1, Write, "Disable RADIO", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Disable RADIO">,
    Register<"TASKS_RSSISTART", 0x14, 32, [
      Field<"TASKS_RSSISTART", 0, 1, Write, "Start the RSSI and take one single sample of the receive signal strength", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Start the RSSI and take one single sample of the receive signal strength">,
    Register<"TASKS_RSSISTOP", 0x18, 32, [
      Field<"TASKS_RSSISTOP", 0, 1, Write, "Stop the RSSI measurement", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Stop the RSSI measurement">,
    Register<"TASKS_BCSTART", 0x1c, 32, [
      Field<"TASKS_BCSTART", 0, 1, Write, "Start the bit counter", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Start the bit counter">,
    Register<"TASKS_BCSTOP", 0x20, 32, [
      Field<"TASKS_BCSTOP", 0, 1, Write, "Stop the bit counter", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Stop the bit counter">,
    Register<"TASKS_EDSTART", 0x24, 32, [
      Field<"TASKS_EDSTART", 0, 1, Write, "Start the energy detect measurement used in IEEE 802.15.4 mode", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Start the energy detect measurement used in IEEE 802.15.4 mode">,
    Register<"TASKS_EDSTOP", 0x28, 32, [
      Field<"TASKS_EDSTOP", 0, 1, Write, "Stop the energy detect measurement", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Stop the energy detect measurement">,
    Register<"TASKS_CCASTART", 0x2c, 32, [
      Field<"TASKS_CCASTART", 0, 1, Write, "Start the clear channel assessment used in IEEE 802.15.4 mode", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Start the clear channel assessment used in IEEE 802.15.4 mode">,
    Register<"TASKS_CCASTOP", 0x30, 32, [
      Field<"TASKS_CCASTOP", 0, 1, Write, "Stop the clear channel assessment", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Stop the clear channel assessment">,
    Register<"EVENTS_READY", 0x100, 32, [
      Field<"EVENTS_READY", 0, 1, ReadWrite, "RADIO has ramped up and is ready to be started", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "RADIO has ramped up and is ready to be started">,
    Register<"EVENTS_ADDRESS", 0x104, 32, [
      Field<"EVENTS_ADDRESS", 0, 1, ReadWrite, "Address sent or received", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Address sent or received">,
    Register<"EVENTS_PAYLOAD", 0x108, 32, [
      Field<"EVENTS_PAYLOAD", 0, 1, ReadWrite, "Packet payload sent or received", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Packet payload sent or received">,
    Register<"EVENTS_END", 0x10c, 32, [
      Field<"EVENTS_END", 0, 1, ReadWrite, "Packet sent or received", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Packet sent or received">,
    Register<"EVENTS_DISABLED", 0x110, 32, [
      Field<"EVENTS_DISABLED", 0, 1, ReadWrite, "RADIO has been disabled", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "RADIO has been disabled">,
    Register<"EVENTS_DEVMATCH", 0x114, 32, [
      Field<"EVENTS_DEVMATCH", 0, 1, ReadWrite, "A device address match occurred on the last received packet", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "A device address match occurred on the last received packet">,
    Register<"EVENTS_DEVMISS", 0x118, 32, [
      Field<"EVENTS_DEVMISS", 0, 1, ReadWrite, "No device address match occurred on the last received packet", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "No device address match occurred on the last received packet">,
    Register<"EVENTS_RSSIEND", 0x11c, 32, [
      Field<"EVENTS_RSSIEND", 0, 1, ReadWrite, "Sampling of receive signal strength complete", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Sampling of receive signal strength complete">,
    Register<"EVENTS_BCMATCH", 0x128, 32, [
      Field<"EVENTS_BCMATCH", 0, 1, ReadWrite, "Bit counter reached bit count value", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Bit counter reached bit count value">,
    Register<"EVENTS_CRCOK", 0x130, 32, [
      Field<"EVENTS_CRCOK", 0, 1, ReadWrite, "Packet received with CRC ok", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Packet received with CRC ok">,
    Register<"EVENTS_CRCERROR", 0x134, 32, [
      Field<"EVENTS_CRCERROR", 0, 1, ReadWrite, "Packet received with CRC error", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Packet received with CRC error">,
    Register<"EVENTS_FRAMESTART", 0x138, 32, [
      Field<"EVENTS_FRAMESTART", 0, 1, ReadWrite, "IEEE 802.15.4 length field received", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "IEEE 802.15.4 length field received">,
    Register<"EVENTS_EDEND", 0x13c, 32, [
      Field<"EVENTS_EDEND", 0, 1, ReadWrite, "Sampling of energy detection complete. A new ED sample is ready for readout from the RADIO.EDSAMPLE register.", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Sampling of energy detection complete. A new ED sample is ready for readout from the RADIO.EDSAMPLE register.">,
    Register<"EVENTS_EDSTOPPED", 0x140, 32, [
      Field<"EVENTS_EDSTOPPED", 0, 1, ReadWrite, "The sampling of energy detection has stopped", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "The sampling of energy detection has stopped">,
    Register<"EVENTS_CCAIDLE", 0x144, 32, [
      Field<"EVENTS_CCAIDLE", 0, 1, ReadWrite, "Wireless medium in idle - clear to send", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Wireless medium in idle - clear to send">,
    Register<"EVENTS_CCABUSY", 0x148, 32, [
      Field<"EVENTS_CCABUSY", 0, 1, ReadWrite, "Wireless medium busy - do not send", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Wireless medium busy - do not send">,
    Register<"EVENTS_CCASTOPPED", 0x14c, 32, [
      Field<"EVENTS_CCASTOPPED", 0, 1, ReadWrite, "The CCA has stopped", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "The CCA has stopped">,
    Register<"EVENTS_RATEBOOST", 0x150, 32, [
      Field<"EVENTS_RATEBOOST", 0, 1, ReadWrite, "Ble_LR CI field received, receive mode is changed from Ble_LR125Kbit to Ble_LR500Kbit.", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Ble_LR CI field received, receive mode is changed from Ble_LR125Kbit to Ble_LR500Kbit.">,
    Register<"EVENTS_TXREADY", 0x154, 32, [
      Field<"EVENTS_TXREADY", 0, 1, ReadWrite, "RADIO has ramped up and is ready to be started TX path", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "RADIO has ramped up and is ready to be started TX path">,
    Register<"EVENTS_RXREADY", 0x158, 32, [
      Field<"EVENTS_RXREADY", 0, 1, ReadWrite, "RADIO has ramped up and is ready to be started RX path", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "RADIO has ramped up and is ready to be started RX path">,
    Register<"EVENTS_MHRMATCH", 0x15c, 32, [
      Field<"EVENTS_MHRMATCH", 0, 1, ReadWrite, "MAC header match found", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "MAC header match found">,
    Register<"EVENTS_SYNC", 0x168, 32, [
      Field<"EVENTS_SYNC", 0, 1, ReadWrite, "Preamble indicator.", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Preamble indicator.">,
    Register<"EVENTS_PHYEND", 0x16c, 32, [
      Field<"EVENTS_PHYEND", 0, 1, ReadWrite, "Generated in Ble_LR125Kbit, Ble_LR500Kbit and Ieee802154_250Kbit modes when last bit is sent on air.", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Generated in Ble_LR125Kbit, Ble_LR500Kbit and Ieee802154_250Kbit modes when last bit is sent on air.">,
    Register<"SHORTS", 0x200, 32, [
      Field<"READY_START", 0, 1, ReadWrite, "Shortcut between event READY and task START", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"END_DISABLE", 1, 1, ReadWrite, "Shortcut between event END and task DISABLE", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"DISABLED_TXEN", 2, 1, ReadWrite, "Shortcut between event DISABLED and task TXEN", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"DISABLED_RXEN", 3, 1, ReadWrite, "Shortcut between event DISABLED and task RXEN", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"ADDRESS_RSSISTART", 4, 1, ReadWrite, "Shortcut between event ADDRESS and task RSSISTART", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"END_START", 5, 1, ReadWrite, "Shortcut between event END and task START", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"ADDRESS_BCSTART", 6, 1, ReadWrite, "Shortcut between event ADDRESS and task BCSTART", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"DISABLED_RSSISTOP", 8, 1, ReadWrite, "Shortcut between event DISABLED and task RSSISTOP", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"RXREADY_CCASTART", 11, 1, ReadWrite, "Shortcut between event RXREADY and task CCASTART", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"CCAIDLE_TXEN", 12, 1, ReadWrite, "Shortcut between event CCAIDLE and task TXEN", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"CCABUSY_DISABLE", 13, 1, ReadWrite, "Shortcut between event CCABUSY and task DISABLE", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"FRAMESTART_BCSTART", 14, 1, ReadWrite, "Shortcut between event FRAMESTART and task BCSTART", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"READY_EDSTART", 15, 1, ReadWrite, "Shortcut between event READY and task EDSTART", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"EDEND_DISABLE", 16, 1, ReadWrite, "Shortcut between event EDEND and task DISABLE", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"CCAIDLE_STOP", 17, 1, ReadWrite, "Shortcut between event CCAIDLE and task STOP", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"TXREADY_START", 18, 1, ReadWrite, "Shortcut between event TXREADY and task START", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"RXREADY_START", 19, 1, ReadWrite, "Shortcut between event RXREADY and task START", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"PHYEND_DISABLE", 20, 1, ReadWrite, "Shortcut between event PHYEND and task DISABLE", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"PHYEND_START", 21, 1, ReadWrite, "Shortcut between event PHYEND and task START", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
    ], "Shortcuts between local events and tasks">,
    Register<"INTENSET", 0x304, 32, [
      Field<"READY", 0, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event READY", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"ADDRESS", 1, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event ADDRESS", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"PAYLOAD", 2, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event PAYLOAD", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"END", 3, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event END", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"DISABLED", 4, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event DISABLED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"DEVMATCH", 5, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event DEVMATCH", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"DEVMISS", 6, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event DEVMISS", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"RSSIEND", 7, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event RSSIEND", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"BCMATCH", 10, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event BCMATCH", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"CRCOK", 12, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event CRCOK", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"CRCERROR", 13, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event CRCERROR", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"FRAMESTART", 14, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event FRAMESTART", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"EDEND", 15, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event EDEND", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"EDSTOPPED", 16, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event EDSTOPPED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"CCAIDLE", 17, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event CCAIDLE", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"CCABUSY", 18, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event CCABUSY", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"CCASTOPPED", 19, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event CCASTOPPED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"RATEBOOST", 20, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event RATEBOOST", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"TXREADY", 21, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event TXREADY", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"RXREADY", 22, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event RXREADY", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"MHRMATCH", 23, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event MHRMATCH", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"SYNC", 26, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event SYNC", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"PHYEND", 27, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event PHYEND", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
    ], "Enable interrupt">,
    Register<"INTENCLR", 0x308, 32, [
      Field<"READY", 0, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event READY", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"ADDRESS", 1, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event ADDRESS", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"PAYLOAD", 2, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event PAYLOAD", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"END", 3, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event END", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"DISABLED", 4, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event DISABLED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"DEVMATCH", 5, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event DEVMATCH", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"DEVMISS", 6, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event DEVMISS", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"RSSIEND", 7, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event RSSIEND", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"BCMATCH", 10, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event BCMATCH", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"CRCOK", 12, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event CRCOK", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"CRCERROR", 13, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event CRCERROR", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"FRAMESTART", 14, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event FRAMESTART", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"EDEND", 15, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event EDEND", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"EDSTOPPED", 16, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event EDSTOPPED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"CCAIDLE", 17, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event CCAIDLE", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"CCABUSY", 18, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event CCABUSY", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"CCASTOPPED", 19, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event CCASTOPPED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"RATEBOOST", 20, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event RATEBOOST", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"TXREADY", 21, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event TXREADY", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"RXREADY", 22, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event RXREADY", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"MHRMATCH", 23, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event MHRMATCH", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"SYNC", 26, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event SYNC", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"PHYEND", 27, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event PHYEND", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
    ], "Disable interrupt">,
    Register<"CRCSTATUS", 0x400, 32, [
      Field<"CRCSTATUS", 0, 1, Read, "CRC status of packet received", [
        Enum<"CRCError", 0, "Packet received with CRC error">,
        Enum<"CRCOk", 1, "Packet received with CRC ok">,
      ]>,
    ], "CRC status">,
    Register<"RXMATCH", 0x408, 32, [
      Field<"RXMATCH", 0, 3, Read, "Received address">,
    ], "Received address">,
    Register<"RXCRC", 0x40c, 32, [
      Field<"RXCRC", 0, 24, Read, "CRC field of previously received packet">,
    ], "CRC field of previously received packet">,
    Register<"DAI", 0x410, 32, [
      Field<"DAI", 0, 3, Read, "Device address match index">,
    ], "Device address match index">,
    Register<"PDUSTAT", 0x414, 32, [
      Field<"PDUSTAT", 0, 1, Read, "Status on payload length vs. PCNF1.MAXLEN", [
        Enum<"LessThan", 0, "Payload less than PCNF1.MAXLEN">,
        Enum<"GreaterThan", 1, "Payload greater than PCNF1.MAXLEN">,
      ]>,
      Field<"CISTAT", 1, 2, Read, "Status on what rate packet is received with in Long Range", [
        Enum<"LR125kbit", 0, "Frame is received at 125kbps">,
        Enum<"LR500kbit", 1, "Frame is received at 500kbps">,
      ]>,
    ], "Payload status">,
    Register<"PACKETPTR", 0x504, 32, [
      Field<"PACKETPTR", 0, 32, ReadWrite, "Packet pointer">,
    ], "Packet pointer">,
    Register<"FREQUENCY", 0x508, 32, [
      Field<"FREQUENCY", 0, 7, ReadWrite, "Radio channel frequency">,
      Field<"MAP", 8, 1, ReadWrite, "Channel map selection.", [
        Enum<"Default", 0, "Channel map between 2400 MHZ .. 2500 MHz">,
        Enum<"Low", 1, "Channel map between 2360 MHZ .. 2460 MHz">,
      ]>,
    ], "Frequency">,
    Register<"TXPOWER", 0x50c, 32, [
      Field<"TXPOWER", 0, 8, ReadWrite, "RADIO output power", [
        Enum<"Pos8dBm", 8, "+8 dBm">,
        Enum<"Pos7dBm", 7, "+7 dBm">,
        Enum<"Pos6dBm", 6, "+6 dBm">,
        Enum<"Pos5dBm", 5, "+5 dBm">,
        Enum<"Pos4dBm", 4, "+4 dBm">,
        Enum<"Pos3dBm", 3, "+3 dBm">,
        Enum<"Pos2dBm", 2, "+2 dBm">,
        Enum<"0dBm", 0, "0 dBm">,
        Enum<"Neg4dBm", 252, "-4 dBm">,
        Enum<"Neg8dBm", 248, "-8 dBm">,
        Enum<"Neg12dBm", 244, "-12 dBm">,
        Enum<"Neg16dBm", 240, "-16 dBm">,
        Enum<"Neg20dBm", 236, "-20 dBm">,
        Enum<"Neg30dBm", 226, "Deprecated enumerator - -40 dBm">,
        Enum<"Neg40dBm", 216, "-40 dBm">,
      ]>,
    ], "Output power">,
    Register<"MODE", 0x510, 32, [
      Field<"MODE", 0, 4, ReadWrite, "Radio data rate and modulation setting. The radio supports frequency-shift keying (FSK) modulation.", [
        Enum<"Nrf_1Mbit", 0, "1 Mbit/s Nordic proprietary radio mode">,
        Enum<"Nrf_2Mbit", 1, "2 Mbit/s Nordic proprietary radio mode">,
        Enum<"Ble_1Mbit", 3, "1 Mbit/s BLE">,
        Enum<"Ble_2Mbit", 4, "2 Mbit/s BLE">,
        Enum<"Ble_LR125Kbit", 5, "Long range 125 kbit/s TX, 125 kbit/s and 500 kbit/s RX">,
        Enum<"Ble_LR500Kbit", 6, "Long range 500 kbit/s TX, 125 kbit/s and 500 kbit/s RX">,
        Enum<"Ieee802154_250Kbit", 15, "IEEE 802.15.4-2006 250 kbit/s">,
      ]>,
    ], "Data rate and modulation">,
    Register<"PCNF0", 0x514, 32, [
      Field<"LFLEN", 0, 4, ReadWrite, "Length on air of LENGTH field in number of bits.">,
      Field<"S0LEN", 8, 1, ReadWrite, "Length on air of S0 field in number of bytes.">,
      Field<"S1LEN", 16, 4, ReadWrite, "Length on air of S1 field in number of bits.">,
      Field<"S1INCL", 20, 1, ReadWrite, "Include or exclude S1 field in RAM", [
        Enum<"Automatic", 0, "Include S1 field in RAM only if S1LEN &gt; 0">,
        Enum<"Include", 1, "Always include S1 field in RAM independent of S1LEN">,
      ]>,
      Field<"CILEN", 22, 2, ReadWrite, "Length of code indicator - long range">,
      Field<"PLEN", 24, 2, ReadWrite, "Length of preamble on air. Decision point: TASKS_START task", [
        Enum<"8bit", 0, "8-bit preamble">,
        Enum<"16bit", 1, "16-bit preamble">,
        Enum<"32bitZero", 2, "32-bit zero preamble - used for IEEE 802.15.4">,
        Enum<"LongRange", 3, "Preamble - used for BLE long range">,
      ]>,
      Field<"CRCINC", 26, 1, ReadWrite, "Indicates if LENGTH field contains CRC or not", [
        Enum<"Exclude", 0, "LENGTH does not contain CRC">,
        Enum<"Include", 1, "LENGTH includes CRC">,
      ]>,
      Field<"TERMLEN", 29, 2, ReadWrite, "Length of TERM field in Long Range operation">,
    ], "Packet configuration register 0">,
    Register<"PCNF1", 0x518, 32, [
      Field<"MAXLEN", 0, 8, ReadWrite, "Maximum length of packet payload. If the packet payload is larger than MAXLEN, the radio will truncate the payload to MAXLEN.">,
      Field<"STATLEN", 8, 8, ReadWrite, "Static length in number of bytes">,
      Field<"BALEN", 16, 3, ReadWrite, "Base address length in number of bytes">,
      Field<"ENDIAN", 24, 1, ReadWrite, "On air endianness of packet, this applies to the S0, LENGTH, S1 and the PAYLOAD fields.", [
        Enum<"Little", 0, "Least significant bit on air first">,
        Enum<"Big", 1, "Most significant bit on air first">,
      ]>,
      Field<"WHITEEN", 25, 1, ReadWrite, "Enable or disable packet whitening", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
    ], "Packet configuration register 1">,
    Register<"BASE0", 0x51c, 32, [
      Field<"BASE0", 0, 32, ReadWrite, "Base address 0">,
    ], "Base address 0">,
    Register<"BASE1", 0x520, 32, [
      Field<"BASE1", 0, 32, ReadWrite, "Base address 1">,
    ], "Base address 1">,
    Register<"PREFIX0", 0x524, 32, [
      Field<"AP0", 0, 8, ReadWrite, "Address prefix 0.">,
      Field<"AP1", 8, 8, ReadWrite, "Address prefix 1.">,
      Field<"AP2", 16, 8, ReadWrite, "Address prefix 2.">,
      Field<"AP3", 24, 8, ReadWrite, "Address prefix 3.">,
    ], "Prefixes bytes for logical addresses 0-3">,
    Register<"PREFIX1", 0x528, 32, [
      Field<"AP4", 0, 8, ReadWrite, "Address prefix 4.">,
      Field<"AP5", 8, 8, ReadWrite, "Address prefix 5.">,
      Field<"AP6", 16, 8, ReadWrite, "Address prefix 6.">,
      Field<"AP7", 24, 8, ReadWrite, "Address prefix 7.">,
    ], "Prefixes bytes for logical addresses 4-7">,
    Register<"TXADDRESS", 0x52c, 32, [
      Field<"TXADDRESS", 0, 3, ReadWrite, "Transmit address select">,
    ], "Transmit address select">,
    Register<"RXADDRESSES", 0x530, 32, [
      Field<"ADDR0", 0, 1, ReadWrite, "Enable or disable reception on logical address 0.", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"ADDR1", 1, 1, ReadWrite, "Enable or disable reception on logical address 1.", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"ADDR2", 2, 1, ReadWrite, "Enable or disable reception on logical address 2.", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"ADDR3", 3, 1, ReadWrite, "Enable or disable reception on logical address 3.", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"ADDR4", 4, 1, ReadWrite, "Enable or disable reception on logical address 4.", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"ADDR5", 5, 1, ReadWrite, "Enable or disable reception on logical address 5.", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"ADDR6", 6, 1, ReadWrite, "Enable or disable reception on logical address 6.", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"ADDR7", 7, 1, ReadWrite, "Enable or disable reception on logical address 7.", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
    ], "Receive address select">,
    Register<"CRCCNF", 0x534, 32, [
      Field<"LEN", 0, 2, ReadWrite, "CRC length in number of bytes.", [
        Enum<"Disabled", 0, "CRC length is zero and CRC calculation is disabled">,
        Enum<"One", 1, "CRC length is one byte and CRC calculation is enabled">,
        Enum<"Two", 2, "CRC length is two bytes and CRC calculation is enabled">,
        Enum<"Three", 3, "CRC length is three bytes and CRC calculation is enabled">,
      ]>,
      Field<"SKIPADDR", 8, 2, ReadWrite, "Include or exclude packet address field out of CRC calculation.", [
        Enum<"Include", 0, "CRC calculation includes address field">,
        Enum<"Skip", 1, "CRC calculation does not include address field. The CRC calculation will start at the first byte after the address.">,
        Enum<"Ieee802154", 2, "CRC calculation as per 802.15.4 standard. Starting at first byte after length field.">,
      ]>,
    ], "CRC configuration">,
    Register<"CRCPOLY", 0x538, 32, [
      Field<"CRCPOLY", 0, 24, ReadWrite, "CRC polynomial">,
    ], "CRC polynomial">,
    Register<"CRCINIT", 0x53c, 32, [
      Field<"CRCINIT", 0, 24, ReadWrite, "CRC initial value">,
    ], "CRC initial value">,
    Register<"TIFS", 0x544, 32, [
      Field<"TIFS", 0, 10, ReadWrite, "Interframe spacing in us">,
    ], "Interframe spacing in us">,
    Register<"RSSISAMPLE", 0x548, 32, [
      Field<"RSSISAMPLE", 0, 7, Read, "RSSI sample">,
    ], "RSSI sample">,
    Register<"STATE", 0x550, 32, [
      Field<"STATE", 0, 4, Read, "Current radio state", [
        Enum<"Disabled", 0, "RADIO is in the Disabled state">,
        Enum<"RxRu", 1, "RADIO is in the RXRU state">,
        Enum<"RxIdle", 2, "RADIO is in the RXIDLE state">,
        Enum<"Rx", 3, "RADIO is in the RX state">,
        Enum<"RxDisable", 4, "RADIO is in the RXDISABLED state">,
        Enum<"TxRu", 9, "RADIO is in the TXRU state">,
        Enum<"TxIdle", 10, "RADIO is in the TXIDLE state">,
        Enum<"Tx", 11, "RADIO is in the TX state">,
        Enum<"TxDisable", 12, "RADIO is in the TXDISABLED state">,
      ]>,
    ], "Current radio state">,
    Register<"DATAWHITEIV", 0x554, 32, [
      Field<"DATAWHITEIV", 0, 7, ReadWrite, "Data whitening initial value. Bit 6 is hard-wired to '1', writing '0' to it has no effect, and it will always be read back and used by the device as '1'.">,
    ], "Data whitening initial value">,
    Register<"BCC", 0x560, 32, [
      Field<"BCC", 0, 32, ReadWrite, "Bit counter compare">,
    ], "Bit counter compare">,
    RepeatingRegister<"DAB", 8, 0x600, 32, [
      Field<"DAB", 0, 32, ReadWrite, "Device address base segment n">,
    ], "Description collection: Device address base segment n">,
    RepeatingRegister<"DAP", 8, 0x620, 32, [
      Field<"DAP", 0, 16, ReadWrite, "Device address prefix n">,
    ], "Description collection: Device address prefix n">,
    Register<"DACNF", 0x640, 32, [
      Field<"ENA0", 0, 1, ReadWrite, "Enable or disable device address matching using device address 0", [
        Enum<"Disabled", 0, "Disabled">,
        Enum<"Enabled", 1, "Enabled">,
      ]>,
      Field<"ENA1", 1, 1, ReadWrite, "Enable or disable device address matching using device address 1", [
        Enum<"Disabled", 0, "Disabled">,
        Enum<"Enabled", 1, "Enabled">,
      ]>,
      Field<"ENA2", 2, 1, ReadWrite, "Enable or disable device address matching using device address 2", [
        Enum<"Disabled", 0, "Disabled">,
        Enum<"Enabled", 1, "Enabled">,
      ]>,
      Field<"ENA3", 3, 1, ReadWrite, "Enable or disable device address matching using device address 3", [
        Enum<"Disabled", 0, "Disabled">,
        Enum<"Enabled", 1, "Enabled">,
      ]>,
      Field<"ENA4", 4, 1, ReadWrite, "Enable or disable device address matching using device address 4", [
        Enum<"Disabled", 0, "Disabled">,
        Enum<"Enabled", 1, "Enabled">,
      ]>,
      Field<"ENA5", 5, 1, ReadWrite, "Enable or disable device address matching using device address 5", [
        Enum<"Disabled", 0, "Disabled">,
        Enum<"Enabled", 1, "Enabled">,
      ]>,
      Field<"ENA6", 6, 1, ReadWrite, "Enable or disable device address matching using device address 6", [
        Enum<"Disabled", 0, "Disabled">,
        Enum<"Enabled", 1, "Enabled">,
      ]>,
      Field<"ENA7", 7, 1, ReadWrite, "Enable or disable device address matching using device address 7", [
        Enum<"Disabled", 0, "Disabled">,
        Enum<"Enabled", 1, "Enabled">,
      ]>,
      Field<"TXADD0", 8, 1, ReadWrite, "TxAdd for device address 0">,
      Field<"TXADD1", 9, 1, ReadWrite, "TxAdd for device address 1">,
      Field<"TXADD2", 10, 1, ReadWrite, "TxAdd for device address 2">,
      Field<"TXADD3", 11, 1, ReadWrite, "TxAdd for device address 3">,
      Field<"TXADD4", 12, 1, ReadWrite, "TxAdd for device address 4">,
      Field<"TXADD5", 13, 1, ReadWrite, "TxAdd for device address 5">,
      Field<"TXADD6", 14, 1, ReadWrite, "TxAdd for device address 6">,
      Field<"TXADD7", 15, 1, ReadWrite, "TxAdd for device address 7">,
    ], "Device address match configuration">,
    Register<"MHRMATCHCONF", 0x644, 32, [
      Field<"MHRMATCHCONF", 0, 32, ReadWrite, "Search pattern configuration">,
    ], "Search pattern configuration">,
    Register<"MHRMATCHMAS", 0x648, 32, [
      Field<"MHRMATCHMAS", 0, 32, ReadWrite, "Pattern mask">,
    ], "Pattern mask">,
    Register<"MODECNF0", 0x650, 32, [
      Field<"RU", 0, 1, ReadWrite, "Radio ramp-up time", [
        Enum<"Default", 0, "Default ramp-up time (tRXEN and tTXEN), compatible with firmware written for nRF51">,
        Enum<"Fast", 1, "Fast ramp-up (tRXEN,FAST and tTXEN,FAST), see electrical specification for more information">,
      ]>,
      Field<"DTX", 8, 2, ReadWrite, "Default TX value", [
        Enum<"B1", 0, "Transmit '1'">,
        Enum<"B0", 1, "Transmit '0'">,
        Enum<"Center", 2, "Transmit center frequency">,
      ]>,
    ], "Radio mode configuration register 0">,
    Register<"SFD", 0x660, 32, [
      Field<"SFD", 0, 8, ReadWrite, "IEEE 802.15.4 start of frame delimiter">,
    ], "IEEE 802.15.4 start of frame delimiter">,
    Register<"EDCNT", 0x664, 32, [
      Field<"EDCNT", 0, 21, ReadWrite, "IEEE 802.15.4 energy detect loop count">,
    ], "IEEE 802.15.4 energy detect loop count">,
    Register<"EDSAMPLE", 0x668, 32, [
      Field<"EDLVL", 0, 8, ReadWrite, "IEEE 802.15.4 energy detect level">,
    ], "IEEE 802.15.4 energy detect level">,
    Register<"CCACTRL", 0x66c, 32, [
      Field<"CCAMODE", 0, 3, ReadWrite, "CCA mode of operation", [
        Enum<"EdMode", 0, "Energy above threshold">,
        Enum<"CarrierMode", 1, "Carrier seen">,
        Enum<"CarrierAndEdMode", 2, "Energy above threshold AND carrier seen">,
        Enum<"CarrierOrEdMode", 3, "Energy above threshold OR carrier seen">,
        Enum<"EdModeTest1", 4, "Energy above threshold test mode that will abort when first ED measurement over threshold is seen. No averaging.">,
      ]>,
      Field<"CCAEDTHRES", 8, 8, ReadWrite, "CCA energy busy threshold. Used in all the CCA modes except CarrierMode.">,
      Field<"CCACORRTHRES", 16, 8, ReadWrite, "CCA correlator busy threshold. Only relevant to CarrierMode, CarrierAndEdMode and CarrierOrEdMode.">,
      Field<"CCACORRCNT", 24, 8, ReadWrite, "Limit for occurances above CCACORRTHRES. When not equal to zero the corrolator based signal detect is enabled.">,
    ], "IEEE 802.15.4 clear channel assessment control">,
    Register<"POWER", 0xffc, 32, [
      Field<"POWER", 0, 1, ReadWrite, "Peripheral power control. The peripheral and its registers will be reset to its initial state by switching the peripheral off and then back on again.", [
        Enum<"Disabled", 0, "Peripheral is powered off">,
        Enum<"Enabled", 1, "Peripheral is powered on">,
      ]>,
    ], "Peripheral power control">,
  ];
}

class RADIOInstance<string Name, int Base> : PeripheralInstance<Name, Base, RADIOPeripheral>;
def RADIO : RADIOInstance<"RADIO", 0x40001000>;

#endif // _PERIPHERALS_RADIO_TD
