#ifndef _PERIPHERALS_NFCT_TD
#define _PERIPHERALS_NFCT_TD

include "base.td"

def NFCT_FRAMESTATUSPeripheral : PeripheralType<"FRAMESTATUS", "Unspecified"> {
  let accessWidth = 32;
  let registers = [
    Register<"RX", 0x0, 32, [
      Field<"CRCERROR", 0, 1, ReadWriteOneToClear, "No valid end of frame (EoF) detected", [
        Enum<"CRCCorrect", 0, "Valid CRC detected">,
        Enum<"CRCError", 1, "CRC received does not match local check">,
      ]>,
      Field<"PARITYSTATUS", 2, 1, ReadWriteOneToClear, "Parity status of received frame", [
        Enum<"ParityOK", 0, "Frame received with parity OK">,
        Enum<"ParityError", 1, "Frame received with parity error">,
      ]>,
      Field<"OVERRUN", 3, 1, ReadWriteOneToClear, "Overrun detected", [
        Enum<"NoOverrun", 0, "No overrun detected">,
        Enum<"Overrun", 1, "Overrun error">,
      ]>,
    ], "Result of last incoming frame">,
  ];
}

def NFCT_TXDPeripheral : PeripheralType<"TXD", "Unspecified"> {
  let accessWidth = 32;
  let registers = [
    Register<"FRAMECONFIG", 0x0, 32, [
      Field<"PARITY", 0, 1, ReadWrite, "Indicates if parity is added to the frame", [
        Enum<"NoParity", 0, "Parity is not added to TX frames">,
        Enum<"Parity", 1, "Parity is added to TX frames">,
      ]>,
      Field<"DISCARDMODE", 1, 1, ReadWrite, "Discarding unused bits at start or end of a frame", [
        Enum<"DiscardEnd", 0, "Unused bits are discarded at end of frame (EoF)">,
        Enum<"DiscardStart", 1, "Unused bits are discarded at start of frame (SoF)">,
      ]>,
      Field<"SOF", 2, 1, ReadWrite, "Adding SoF or not in TX frames", [
        Enum<"NoSoF", 0, "SoF symbol not added">,
        Enum<"SoF", 1, "SoF symbol added">,
      ]>,
      Field<"CRCMODETX", 4, 1, ReadWrite, "CRC mode for outgoing frames", [
        Enum<"NoCRCTX", 0, "CRC is not added to the frame">,
        Enum<"CRC16TX", 1, "16 bit CRC added to the frame based on all the data read from RAM that is used in the frame">,
      ]>,
    ], "Configuration of outgoing frames">,
    Register<"AMOUNT", 0x4, 32, [
      Field<"TXDATABITS", 0, 3, ReadWrite, "Number of bits in the last or first byte read from RAM that shall be included in the frame (excluding parity bit).">,
      Field<"TXDATABYTES", 3, 9, ReadWrite, "Number of complete bytes that shall be included in the frame, excluding CRC, parity and framing">,
    ], "Size of outgoing frame">,
  ];
}

def NFCT_RXDPeripheral : PeripheralType<"RXD", "Unspecified"> {
  let accessWidth = 32;
  let registers = [
    Register<"FRAMECONFIG", 0x0, 32, [
      Field<"PARITY", 0, 1, ReadWrite, "Indicates if parity expected in RX frame", [
        Enum<"NoParity", 0, "Parity is not expected in RX frames">,
        Enum<"Parity", 1, "Parity is expected in RX frames">,
      ]>,
      Field<"SOF", 2, 1, ReadWrite, "SoF expected or not in RX frames", [
        Enum<"NoSoF", 0, "SoF symbol is not expected in RX frames">,
        Enum<"SoF", 1, "SoF symbol is expected in RX frames">,
      ]>,
      Field<"CRCMODERX", 4, 1, ReadWrite, "CRC mode for incoming frames", [
        Enum<"NoCRCRX", 0, "CRC is not expected in RX frames">,
        Enum<"CRC16RX", 1, "Last 16 bits in RX frame is CRC, CRC is checked and CRCSTATUS updated">,
      ]>,
    ], "Configuration of incoming frames">,
    Register<"AMOUNT", 0x4, 32, [
      Field<"RXDATABITS", 0, 3, Read, "Number of bits in the last byte in the frame, if less than 8 (including CRC, but excluding parity and SoF/EoF framing).">,
      Field<"RXDATABYTES", 3, 9, Read, "Number of complete bytes received in the frame (including CRC, but excluding parity and SoF/EoF framing)">,
    ], "Size of last incoming frame">,
  ];
}

def NFCTPeripheral : PeripheralType<"NFCT", "NFC-A compatible radio"> {
  let accessWidth = 32;
  let subgroups = [
    PeripheralSubgroup<"FRAMESTATUS", 0x40c, 1, NFCT_FRAMESTATUSPeripheral, 0>,
    PeripheralSubgroup<"TXD", 0x518, 1, NFCT_TXDPeripheral, 0>,
    PeripheralSubgroup<"RXD", 0x520, 1, NFCT_RXDPeripheral, 0>,
  ];
  let registers = [
    Register<"TASKS_ACTIVATE", 0x0, 32, [
      Field<"TASKS_ACTIVATE", 0, 1, Write, "Activate NFCT peripheral for incoming and outgoing frames, change state to activated", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Activate NFCT peripheral for incoming and outgoing frames, change state to activated">,
    Register<"TASKS_DISABLE", 0x4, 32, [
      Field<"TASKS_DISABLE", 0, 1, Write, "Disable NFCT peripheral", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Disable NFCT peripheral">,
    Register<"TASKS_SENSE", 0x8, 32, [
      Field<"TASKS_SENSE", 0, 1, Write, "Enable NFC sense field mode, change state to sense mode", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Enable NFC sense field mode, change state to sense mode">,
    Register<"TASKS_STARTTX", 0xc, 32, [
      Field<"TASKS_STARTTX", 0, 1, Write, "Start transmission of an outgoing frame, change state to transmit", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Start transmission of an outgoing frame, change state to transmit">,
    Register<"TASKS_ENABLERXDATA", 0x1c, 32, [
      Field<"TASKS_ENABLERXDATA", 0, 1, Write, "Initializes the EasyDMA for receive.", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Initializes the EasyDMA for receive.">,
    Register<"TASKS_GOIDLE", 0x24, 32, [
      Field<"TASKS_GOIDLE", 0, 1, Write, "Force state machine to IDLE state", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Force state machine to IDLE state">,
    Register<"TASKS_GOSLEEP", 0x28, 32, [
      Field<"TASKS_GOSLEEP", 0, 1, Write, "Force state machine to SLEEP_A state", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Force state machine to SLEEP_A state">,
    Register<"EVENTS_READY", 0x100, 32, [
      Field<"EVENTS_READY", 0, 1, ReadWrite, "The NFCT peripheral is ready to receive and send frames", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "The NFCT peripheral is ready to receive and send frames">,
    Register<"EVENTS_FIELDDETECTED", 0x104, 32, [
      Field<"EVENTS_FIELDDETECTED", 0, 1, ReadWrite, "Remote NFC field detected", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Remote NFC field detected">,
    Register<"EVENTS_FIELDLOST", 0x108, 32, [
      Field<"EVENTS_FIELDLOST", 0, 1, ReadWrite, "Remote NFC field lost", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Remote NFC field lost">,
    Register<"EVENTS_TXFRAMESTART", 0x10c, 32, [
      Field<"EVENTS_TXFRAMESTART", 0, 1, ReadWrite, "Marks the start of the first symbol of a transmitted frame", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Marks the start of the first symbol of a transmitted frame">,
    Register<"EVENTS_TXFRAMEEND", 0x110, 32, [
      Field<"EVENTS_TXFRAMEEND", 0, 1, ReadWrite, "Marks the end of the last transmitted on-air symbol of a frame", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Marks the end of the last transmitted on-air symbol of a frame">,
    Register<"EVENTS_RXFRAMESTART", 0x114, 32, [
      Field<"EVENTS_RXFRAMESTART", 0, 1, ReadWrite, "Marks the end of the first symbol of a received frame", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Marks the end of the first symbol of a received frame">,
    Register<"EVENTS_RXFRAMEEND", 0x118, 32, [
      Field<"EVENTS_RXFRAMEEND", 0, 1, ReadWrite, "Received data has been checked (CRC, parity) and transferred to RAM, and EasyDMA has ended accessing the RX buffer", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Received data has been checked (CRC, parity) and transferred to RAM, and EasyDMA has ended accessing the RX buffer">,
    Register<"EVENTS_ERROR", 0x11c, 32, [
      Field<"EVENTS_ERROR", 0, 1, ReadWrite, "NFC error reported. The ERRORSTATUS register contains details on the source of the error.", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "NFC error reported. The ERRORSTATUS register contains details on the source of the error.">,
    Register<"EVENTS_RXERROR", 0x128, 32, [
      Field<"EVENTS_RXERROR", 0, 1, ReadWrite, "NFC RX frame error reported. The FRAMESTATUS.RX register contains details on the source of the error.", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "NFC RX frame error reported. The FRAMESTATUS.RX register contains details on the source of the error.">,
    Register<"EVENTS_ENDRX", 0x12c, 32, [
      Field<"EVENTS_ENDRX", 0, 1, ReadWrite, "RX buffer (as defined by PACKETPTR and MAXLEN) in Data RAM full.", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "RX buffer (as defined by PACKETPTR and MAXLEN) in Data RAM full.">,
    Register<"EVENTS_ENDTX", 0x130, 32, [
      Field<"EVENTS_ENDTX", 0, 1, ReadWrite, "Transmission of data in RAM has ended, and EasyDMA has ended accessing the TX buffer", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Transmission of data in RAM has ended, and EasyDMA has ended accessing the TX buffer">,
    Register<"EVENTS_AUTOCOLRESSTARTED", 0x138, 32, [
      Field<"EVENTS_AUTOCOLRESSTARTED", 0, 1, ReadWrite, "Auto collision resolution process has started", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Auto collision resolution process has started">,
    Register<"EVENTS_COLLISION", 0x148, 32, [
      Field<"EVENTS_COLLISION", 0, 1, ReadWrite, "NFC auto collision resolution error reported.", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "NFC auto collision resolution error reported.">,
    Register<"EVENTS_SELECTED", 0x14c, 32, [
      Field<"EVENTS_SELECTED", 0, 1, ReadWrite, "NFC auto collision resolution successfully completed", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "NFC auto collision resolution successfully completed">,
    Register<"EVENTS_STARTED", 0x150, 32, [
      Field<"EVENTS_STARTED", 0, 1, ReadWrite, "EasyDMA is ready to receive or send frames.", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "EasyDMA is ready to receive or send frames.">,
    Register<"SHORTS", 0x200, 32, [
      Field<"FIELDDETECTED_ACTIVATE", 0, 1, ReadWrite, "Shortcut between event FIELDDETECTED and task ACTIVATE", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"FIELDLOST_SENSE", 1, 1, ReadWrite, "Shortcut between event FIELDLOST and task SENSE", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"TXFRAMEEND_ENABLERXDATA", 5, 1, ReadWrite, "Shortcut between event TXFRAMEEND and task ENABLERXDATA", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
    ], "Shortcuts between local events and tasks">,
    Register<"INTEN", 0x300, 32, [
      Field<"READY", 0, 1, ReadWrite, "Enable or disable interrupt for event READY", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"FIELDDETECTED", 1, 1, ReadWrite, "Enable or disable interrupt for event FIELDDETECTED", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"FIELDLOST", 2, 1, ReadWrite, "Enable or disable interrupt for event FIELDLOST", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"TXFRAMESTART", 3, 1, ReadWrite, "Enable or disable interrupt for event TXFRAMESTART", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"TXFRAMEEND", 4, 1, ReadWrite, "Enable or disable interrupt for event TXFRAMEEND", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"RXFRAMESTART", 5, 1, ReadWrite, "Enable or disable interrupt for event RXFRAMESTART", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"RXFRAMEEND", 6, 1, ReadWrite, "Enable or disable interrupt for event RXFRAMEEND", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"ERROR", 7, 1, ReadWrite, "Enable or disable interrupt for event ERROR", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"RXERROR", 10, 1, ReadWrite, "Enable or disable interrupt for event RXERROR", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"ENDRX", 11, 1, ReadWrite, "Enable or disable interrupt for event ENDRX", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"ENDTX", 12, 1, ReadWrite, "Enable or disable interrupt for event ENDTX", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"AUTOCOLRESSTARTED", 14, 1, ReadWrite, "Enable or disable interrupt for event AUTOCOLRESSTARTED", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"COLLISION", 18, 1, ReadWrite, "Enable or disable interrupt for event COLLISION", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"SELECTED", 19, 1, ReadWrite, "Enable or disable interrupt for event SELECTED", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"STARTED", 20, 1, ReadWrite, "Enable or disable interrupt for event STARTED", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
    ], "Enable or disable interrupt">,
    Register<"INTENSET", 0x304, 32, [
      Field<"READY", 0, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event READY", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"FIELDDETECTED", 1, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event FIELDDETECTED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"FIELDLOST", 2, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event FIELDLOST", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"TXFRAMESTART", 3, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event TXFRAMESTART", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"TXFRAMEEND", 4, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event TXFRAMEEND", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"RXFRAMESTART", 5, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event RXFRAMESTART", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"RXFRAMEEND", 6, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event RXFRAMEEND", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"ERROR", 7, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event ERROR", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"RXERROR", 10, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event RXERROR", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"ENDRX", 11, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event ENDRX", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"ENDTX", 12, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event ENDTX", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"AUTOCOLRESSTARTED", 14, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event AUTOCOLRESSTARTED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"COLLISION", 18, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event COLLISION", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"SELECTED", 19, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event SELECTED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"STARTED", 20, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event STARTED", [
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
      Field<"FIELDDETECTED", 1, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event FIELDDETECTED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"FIELDLOST", 2, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event FIELDLOST", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"TXFRAMESTART", 3, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event TXFRAMESTART", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"TXFRAMEEND", 4, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event TXFRAMEEND", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"RXFRAMESTART", 5, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event RXFRAMESTART", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"RXFRAMEEND", 6, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event RXFRAMEEND", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"ERROR", 7, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event ERROR", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"RXERROR", 10, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event RXERROR", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"ENDRX", 11, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event ENDRX", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"ENDTX", 12, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event ENDTX", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"AUTOCOLRESSTARTED", 14, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event AUTOCOLRESSTARTED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"COLLISION", 18, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event COLLISION", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"SELECTED", 19, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event SELECTED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"STARTED", 20, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event STARTED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
    ], "Disable interrupt">,
    Register<"ERRORSTATUS", 0x404, 32, [
      Field<"FRAMEDELAYTIMEOUT", 0, 1, ReadWriteOneToClear, "No STARTTX task triggered before expiration of the time set in FRAMEDELAYMAX">,
    ], "NFC Error Status register">,
    Register<"NFCTAGSTATE", 0x410, 32, [
      Field<"NFCTAGSTATE", 0, 3, Read, "NfcTag state", [
        Enum<"Disabled", 0, "Disabled or sense">,
        Enum<"RampUp", 2, "RampUp">,
        Enum<"Idle", 3, "Idle">,
        Enum<"Receive", 4, "Receive">,
        Enum<"FrameDelay", 5, "FrameDelay">,
        Enum<"Transmit", 6, "Transmit">,
      ]>,
    ], "NfcTag state register">,
    Register<"SLEEPSTATE", 0x420, 32, [
      Field<"SLEEPSTATE", 0, 1, Read, "Reflects the sleep state during automatic collision resolution. Set to IDLE by a GOIDLE task. Set to SLEEP_A when a valid SLEEP_REQ frame is received or by a GOSLEEP task.", [
        Enum<"Idle", 0, "State is IDLE.">,
        Enum<"SleepA", 1, "State is SLEEP_A.">,
      ]>,
    ], "Sleep state during automatic collision resolution">,
    Register<"FIELDPRESENT", 0x43c, 32, [
      Field<"FIELDPRESENT", 0, 1, Read, "Indicates if a valid field is present. Available only in the activated state.", [
        Enum<"NoField", 0, "No valid field detected">,
        Enum<"FieldPresent", 1, "Valid field detected">,
      ]>,
      Field<"LOCKDETECT", 1, 1, Read, "Indicates if the low level has locked to the field", [
        Enum<"NotLocked", 0, "Not locked to field">,
        Enum<"Locked", 1, "Locked to field">,
      ]>,
    ], "Indicates the presence or not of a valid field">,
    Register<"FRAMEDELAYMIN", 0x504, 32, [
      Field<"FRAMEDELAYMIN", 0, 16, ReadWrite, "Minimum frame delay in number of 13.56 MHz clocks">,
    ], "Minimum frame delay">,
    Register<"FRAMEDELAYMAX", 0x508, 32, [
      Field<"FRAMEDELAYMAX", 0, 20, ReadWrite, "Maximum frame delay in number of 13.56 MHz clocks">,
    ], "Maximum frame delay">,
    Register<"FRAMEDELAYMODE", 0x50c, 32, [
      Field<"FRAMEDELAYMODE", 0, 2, ReadWrite, "Configuration register for the Frame Delay Timer", [
        Enum<"FreeRun", 0, "Transmission is independent of frame timer and will start when the STARTTX task is triggered. No timeout.">,
        Enum<"Window", 1, "Frame is transmitted between FRAMEDELAYMIN and FRAMEDELAYMAX">,
        Enum<"ExactVal", 2, "Frame is transmitted exactly at FRAMEDELAYMAX">,
        Enum<"WindowGrid", 3, "Frame is transmitted on a bit grid between FRAMEDELAYMIN and FRAMEDELAYMAX">,
      ]>,
    ], "Configuration register for the Frame Delay Timer">,
    Register<"PACKETPTR", 0x510, 32, [
      Field<"PTR", 0, 32, ReadWrite, "Packet pointer for TXD and RXD data storage in Data RAM. This address is a byte-aligned RAM address.">,
    ], "Packet pointer for TXD and RXD data storage in Data RAM">,
    Register<"MAXLEN", 0x514, 32, [
      Field<"MAXLEN", 0, 9, ReadWrite, "Size of the RAM buffer allocated to TXD and RXD data storage each">,
    ], "Size of the RAM buffer allocated to TXD and RXD data storage each">,
    Register<"NFCID1_LAST", 0x590, 32, [
      Field<"NFCID1_Z", 0, 8, ReadWrite, "NFCID1 byte Z (very last byte sent)">,
      Field<"NFCID1_Y", 8, 8, ReadWrite, "NFCID1 byte Y">,
      Field<"NFCID1_X", 16, 8, ReadWrite, "NFCID1 byte X">,
      Field<"NFCID1_W", 24, 8, ReadWrite, "NFCID1 byte W">,
    ], "Last NFCID1 part (4, 7 or 10 bytes ID)">,
    Register<"NFCID1_2ND_LAST", 0x594, 32, [
      Field<"NFCID1_V", 0, 8, ReadWrite, "NFCID1 byte V">,
      Field<"NFCID1_U", 8, 8, ReadWrite, "NFCID1 byte U">,
      Field<"NFCID1_T", 16, 8, ReadWrite, "NFCID1 byte T">,
    ], "Second last NFCID1 part (7 or 10 bytes ID)">,
    Register<"NFCID1_3RD_LAST", 0x598, 32, [
      Field<"NFCID1_S", 0, 8, ReadWrite, "NFCID1 byte S">,
      Field<"NFCID1_R", 8, 8, ReadWrite, "NFCID1 byte R">,
      Field<"NFCID1_Q", 16, 8, ReadWrite, "NFCID1 byte Q">,
    ], "Third last NFCID1 part (10 bytes ID)">,
    Register<"AUTOCOLRESCONFIG", 0x59c, 32, [
      Field<"MODE", 0, 1, ReadWrite, "Enables/disables auto collision resolution", [
        Enum<"Enabled", 0, "Auto collision resolution enabled">,
        Enum<"Disabled", 1, "Auto collision resolution disabled">,
      ]>,
    ], "Controls the auto collision resolution function. This setting must be done before the NFCT peripheral is activated.">,
    Register<"SENSRES", 0x5a0, 32, [
      Field<"BITFRAMESDD", 0, 5, ReadWrite, "Bit frame SDD as defined by the b5:b1 of byte 1 in SENS_RES response in the NFC Forum, NFC Digital Protocol Technical Specification", [
        Enum<"SDD00000", 0, "SDD pattern 00000">,
        Enum<"SDD00001", 1, "SDD pattern 00001">,
        Enum<"SDD00010", 2, "SDD pattern 00010">,
        Enum<"SDD00100", 4, "SDD pattern 00100">,
        Enum<"SDD01000", 8, "SDD pattern 01000">,
        Enum<"SDD10000", 16, "SDD pattern 10000">,
      ]>,
      Field<"RFU5", 5, 1, ReadWrite, "Reserved for future use. Shall be 0.">,
      Field<"NFCIDSIZE", 6, 2, ReadWrite, "NFCID1 size. This value is used by the auto collision resolution engine.", [
        Enum<"NFCID1Single", 0, "NFCID1 size: single (4 bytes)">,
        Enum<"NFCID1Double", 1, "NFCID1 size: double (7 bytes)">,
        Enum<"NFCID1Triple", 2, "NFCID1 size: triple (10 bytes)">,
      ]>,
      Field<"PLATFCONFIG", 8, 4, ReadWrite, "Tag platform configuration as defined by the b4:b1 of byte 2 in SENS_RES response in the NFC Forum, NFC Digital Protocol Technical Specification">,
      Field<"RFU74", 12, 4, ReadWrite, "Reserved for future use. Shall be 0.">,
    ], "NFC-A SENS_RES auto-response settings">,
    Register<"SELRES", 0x5a4, 32, [
      Field<"RFU10", 0, 2, ReadWrite, "Reserved for future use. Shall be 0.">,
      Field<"CASCADE", 2, 1, ReadWrite, "Cascade as defined by the b3 of SEL_RES response in the NFC Forum, NFC Digital Protocol Technical Specification (controlled by hardware, shall be 0)">,
      Field<"RFU43", 3, 2, ReadWrite, "Reserved for future use. Shall be 0.">,
      Field<"PROTOCOL", 5, 2, ReadWrite, "Protocol as defined by the b7:b6 of SEL_RES response in the NFC Forum, NFC Digital Protocol Technical Specification">,
      Field<"RFU7", 7, 1, ReadWrite, "Reserved for future use. Shall be 0.">,
    ], "NFC-A SEL_RES auto-response settings">,
  ];
}

class NFCTInstance<string Name, int Base> : PeripheralInstance<Name, Base, NFCTPeripheral>;
def NFCT : NFCTInstance<"NFCT", 0x40005000>;

#endif // _PERIPHERALS_NFCT_TD
