#ifndef _PERIPHERALS_USBD_TD
#define _PERIPHERALS_USBD_TD

include "base.td"

def USBD_HALTEDPeripheral : PeripheralType<"HALTED", "Unspecified"> {
  let accessWidth = 32;
  let registers = [
    RepeatingRegister<"EPIN", 8, 0x0, 32, [
      Field<"GETSTATUS", 0, 16, Read, "IN endpoint halted status. Can be used as is as response to a GetStatus() request to endpoint.", [
        Enum<"NotHalted", 0, "Endpoint is not halted">,
        Enum<"Halted", 1, "Endpoint is halted">,
      ]>,
    ], "Description collection: IN endpoint halted status. Can be used as is as response to a GetStatus() request to endpoint.">,
    RepeatingRegister<"EPOUT", 8, 0x24, 32, [
      Field<"GETSTATUS", 0, 16, Read, "OUT endpoint halted status. Can be used as is as response to a GetStatus() request to endpoint.", [
        Enum<"NotHalted", 0, "Endpoint is not halted">,
        Enum<"Halted", 1, "Endpoint is halted">,
      ]>,
    ], "Description collection: OUT endpoint halted status. Can be used as is as response to a GetStatus() request to endpoint.">,
  ];
}

def USBD_SIZEPeripheral : PeripheralType<"SIZE", "Unspecified"> {
  let accessWidth = 32;
  let registers = [
    RepeatingRegister<"EPOUT", 8, 0x0, 32, [
      Field<"SIZE", 0, 7, ReadWrite, "Number of bytes received last in the data stage of this OUT endpoint">,
    ], "Description collection: Number of bytes received last in the data stage of this OUT endpoint">,
    Register<"ISOOUT", 0x20, 32, [
      Field<"SIZE", 0, 10, Read, "Number of bytes received last on this ISO OUT data endpoint">,
      Field<"ZERO", 16, 1, Read, "Zero-length data packet received", [
        Enum<"Normal", 0, "No zero-length data received, use value in SIZE">,
        Enum<"ZeroData", 1, "Zero-length data received, ignore value in SIZE">,
      ]>,
    ], "Number of bytes received last on this ISO OUT data endpoint">,
  ];
}

def USBD_EPINPeripheral : PeripheralType<"EPIN", "Unspecified"> {
  let accessWidth = 32;
  let size = 0x14;
  let registers = [
    Register<"PTR", 0x0, 32, [
      Field<"PTR", 0, 32, ReadWrite, "Data pointer">,
    ], "Description cluster: Data pointer">,
    Register<"MAXCNT", 0x4, 32, [
      Field<"MAXCNT", 0, 7, ReadWrite, "Maximum number of bytes to transfer">,
    ], "Description cluster: Maximum number of bytes to transfer">,
    Register<"AMOUNT", 0x8, 32, [
      Field<"AMOUNT", 0, 7, Read, "Number of bytes transferred in the last transaction">,
    ], "Description cluster: Number of bytes transferred in the last transaction">,
  ];
}

def USBD_ISOINPeripheral : PeripheralType<"ISOIN", "Unspecified"> {
  let accessWidth = 32;
  let registers = [
    Register<"PTR", 0x0, 32, [
      Field<"PTR", 0, 32, ReadWrite, "Data pointer">,
    ], "Data pointer">,
    Register<"MAXCNT", 0x4, 32, [
      Field<"MAXCNT", 0, 10, ReadWrite, "Maximum number of bytes to transfer">,
    ], "Maximum number of bytes to transfer">,
    Register<"AMOUNT", 0x8, 32, [
      Field<"AMOUNT", 0, 10, Read, "Number of bytes transferred in the last transaction">,
    ], "Number of bytes transferred in the last transaction">,
  ];
}

def USBD_EPOUTPeripheral : PeripheralType<"EPOUT", "Unspecified"> {
  let accessWidth = 32;
  let size = 0x14;
  let registers = [
    Register<"PTR", 0x0, 32, [
      Field<"PTR", 0, 32, ReadWrite, "Data pointer">,
    ], "Description cluster: Data pointer">,
    Register<"MAXCNT", 0x4, 32, [
      Field<"MAXCNT", 0, 7, ReadWrite, "Maximum number of bytes to transfer">,
    ], "Description cluster: Maximum number of bytes to transfer">,
    Register<"AMOUNT", 0x8, 32, [
      Field<"AMOUNT", 0, 7, Read, "Number of bytes transferred in the last transaction">,
    ], "Description cluster: Number of bytes transferred in the last transaction">,
  ];
}

def USBD_ISOOUTPeripheral : PeripheralType<"ISOOUT", "Unspecified"> {
  let accessWidth = 32;
  let registers = [
    Register<"PTR", 0x0, 32, [
      Field<"PTR", 0, 32, ReadWrite, "Data pointer">,
    ], "Data pointer">,
    Register<"MAXCNT", 0x4, 32, [
      Field<"MAXCNT", 0, 10, ReadWrite, "Maximum number of bytes to transfer">,
    ], "Maximum number of bytes to transfer">,
    Register<"AMOUNT", 0x8, 32, [
      Field<"AMOUNT", 0, 10, Read, "Number of bytes transferred in the last transaction">,
    ], "Number of bytes transferred in the last transaction">,
  ];
}

def USBDPeripheral : PeripheralType<"USBD", "Universal serial bus device"> {
  let accessWidth = 32;
  let subgroups = [
    PeripheralSubgroup<"HALTED", 0x420, 1, USBD_HALTEDPeripheral, 0>,
    PeripheralSubgroup<"SIZE", 0x4a0, 1, USBD_SIZEPeripheral, 0>,
    PeripheralSubgroup<"EPIN", 0x600, 8, USBD_EPINPeripheral, 20>,
    PeripheralSubgroup<"ISOIN", 0x6a0, 1, USBD_ISOINPeripheral, 0>,
    PeripheralSubgroup<"EPOUT", 0x700, 8, USBD_EPOUTPeripheral, 20>,
    PeripheralSubgroup<"ISOOUT", 0x7a0, 1, USBD_ISOOUTPeripheral, 0>,
  ];
  let registers = [
    RepeatingRegister<"TASKS_STARTEPIN", 8, 0x4, 32, [
      Field<"TASKS_STARTEPIN", 0, 1, Write, "Captures the EPIN[n].PTR and EPIN[n].MAXCNT registers values, and enables endpoint IN n to respond to traffic from host", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Description collection: Captures the EPIN[n].PTR and EPIN[n].MAXCNT registers values, and enables endpoint IN n to respond to traffic from host">,
    Register<"TASKS_STARTISOIN", 0x24, 32, [
      Field<"TASKS_STARTISOIN", 0, 1, Write, "Captures the ISOIN.PTR and ISOIN.MAXCNT registers values, and enables sending data on ISO endpoint", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Captures the ISOIN.PTR and ISOIN.MAXCNT registers values, and enables sending data on ISO endpoint">,
    RepeatingRegister<"TASKS_STARTEPOUT", 8, 0x28, 32, [
      Field<"TASKS_STARTEPOUT", 0, 1, Write, "Captures the EPOUT[n].PTR and EPOUT[n].MAXCNT registers values, and enables endpoint n to respond to traffic from host", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Description collection: Captures the EPOUT[n].PTR and EPOUT[n].MAXCNT registers values, and enables endpoint n to respond to traffic from host">,
    Register<"TASKS_STARTISOOUT", 0x48, 32, [
      Field<"TASKS_STARTISOOUT", 0, 1, Write, "Captures the ISOOUT.PTR and ISOOUT.MAXCNT registers values, and enables receiving of data on ISO endpoint", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Captures the ISOOUT.PTR and ISOOUT.MAXCNT registers values, and enables receiving of data on ISO endpoint">,
    Register<"TASKS_EP0RCVOUT", 0x4c, 32, [
      Field<"TASKS_EP0RCVOUT", 0, 1, Write, "Allows OUT data stage on control endpoint 0", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Allows OUT data stage on control endpoint 0">,
    Register<"TASKS_EP0STATUS", 0x50, 32, [
      Field<"TASKS_EP0STATUS", 0, 1, Write, "Allows status stage on control endpoint 0", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Allows status stage on control endpoint 0">,
    Register<"TASKS_EP0STALL", 0x54, 32, [
      Field<"TASKS_EP0STALL", 0, 1, Write, "Stalls data and status stage on control endpoint 0", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Stalls data and status stage on control endpoint 0">,
    Register<"TASKS_DPDMDRIVE", 0x58, 32, [
      Field<"TASKS_DPDMDRIVE", 0, 1, Write, "Forces D+ and D- lines into the state defined in the DPDMVALUE register", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Forces D+ and D- lines into the state defined in the DPDMVALUE register">,
    Register<"TASKS_DPDMNODRIVE", 0x5c, 32, [
      Field<"TASKS_DPDMNODRIVE", 0, 1, Write, "Stops forcing D+ and D- lines into any state (USB engine takes control)", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Stops forcing D+ and D- lines into any state (USB engine takes control)">,
    Register<"EVENTS_USBRESET", 0x100, 32, [
      Field<"EVENTS_USBRESET", 0, 1, ReadWrite, "Signals that a USB reset condition has been detected on USB lines", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Signals that a USB reset condition has been detected on USB lines">,
    Register<"EVENTS_STARTED", 0x104, 32, [
      Field<"EVENTS_STARTED", 0, 1, ReadWrite, "Confirms that the EPIN[n].PTR and EPIN[n].MAXCNT, or EPOUT[n].PTR and EPOUT[n].MAXCNT registers have been captured on all endpoints reported in the EPSTATUS register", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Confirms that the EPIN[n].PTR and EPIN[n].MAXCNT, or EPOUT[n].PTR and EPOUT[n].MAXCNT registers have been captured on all endpoints reported in the EPSTATUS register">,
    RepeatingRegister<"EVENTS_ENDEPIN", 8, 0x108, 32, [
      Field<"EVENTS_ENDEPIN", 0, 1, ReadWrite, "The whole EPIN[n] buffer has been consumed. The buffer can be accessed safely by software.", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Description collection: The whole EPIN[n] buffer has been consumed. The buffer can be accessed safely by software.">,
    Register<"EVENTS_EP0DATADONE", 0x128, 32, [
      Field<"EVENTS_EP0DATADONE", 0, 1, ReadWrite, "An acknowledged data transfer has taken place on the control endpoint", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "An acknowledged data transfer has taken place on the control endpoint">,
    Register<"EVENTS_ENDISOIN", 0x12c, 32, [
      Field<"EVENTS_ENDISOIN", 0, 1, ReadWrite, "The whole ISOIN buffer has been consumed. The buffer can be accessed safely by software.", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "The whole ISOIN buffer has been consumed. The buffer can be accessed safely by software.">,
    RepeatingRegister<"EVENTS_ENDEPOUT", 8, 0x130, 32, [
      Field<"EVENTS_ENDEPOUT", 0, 1, ReadWrite, "The whole EPOUT[n] buffer has been consumed. The buffer can be accessed safely by software.", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Description collection: The whole EPOUT[n] buffer has been consumed. The buffer can be accessed safely by software.">,
    Register<"EVENTS_ENDISOOUT", 0x150, 32, [
      Field<"EVENTS_ENDISOOUT", 0, 1, ReadWrite, "The whole ISOOUT buffer has been consumed. The buffer can be accessed safely by software.", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "The whole ISOOUT buffer has been consumed. The buffer can be accessed safely by software.">,
    Register<"EVENTS_SOF", 0x154, 32, [
      Field<"EVENTS_SOF", 0, 1, ReadWrite, "Signals that a SOF (start of frame) condition has been detected on USB lines", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Signals that a SOF (start of frame) condition has been detected on USB lines">,
    Register<"EVENTS_USBEVENT", 0x158, 32, [
      Field<"EVENTS_USBEVENT", 0, 1, ReadWrite, "An event or an error not covered by specific events has occurred. Check EVENTCAUSE register to find the cause.", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "An event or an error not covered by specific events has occurred. Check EVENTCAUSE register to find the cause.">,
    Register<"EVENTS_EP0SETUP", 0x15c, 32, [
      Field<"EVENTS_EP0SETUP", 0, 1, ReadWrite, "A valid SETUP token has been received (and acknowledged) on the control endpoint", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "A valid SETUP token has been received (and acknowledged) on the control endpoint">,
    Register<"EVENTS_EPDATA", 0x160, 32, [
      Field<"EVENTS_EPDATA", 0, 1, ReadWrite, "A data transfer has occurred on a data endpoint, indicated by the EPDATASTATUS register", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "A data transfer has occurred on a data endpoint, indicated by the EPDATASTATUS register">,
    Register<"SHORTS", 0x200, 32, [
      Field<"EP0DATADONE_STARTEPIN0", 0, 1, ReadWrite, "Shortcut between event EP0DATADONE and task STARTEPIN[0]", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"EP0DATADONE_STARTEPOUT0", 1, 1, ReadWrite, "Shortcut between event EP0DATADONE and task STARTEPOUT[0]", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"EP0DATADONE_EP0STATUS", 2, 1, ReadWrite, "Shortcut between event EP0DATADONE and task EP0STATUS", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"ENDEPOUT0_EP0STATUS", 3, 1, ReadWrite, "Shortcut between event ENDEPOUT[0] and task EP0STATUS", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
      Field<"ENDEPOUT0_EP0RCVOUT", 4, 1, ReadWrite, "Shortcut between event ENDEPOUT[0] and task EP0RCVOUT", [
        Enum<"Disabled", 0, "Disable shortcut">,
        Enum<"Enabled", 1, "Enable shortcut">,
      ]>,
    ], "Shortcuts between local events and tasks">,
    Register<"INTEN", 0x300, 32, [
      Field<"USBRESET", 0, 1, ReadWrite, "Enable or disable interrupt for event USBRESET", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"STARTED", 1, 1, ReadWrite, "Enable or disable interrupt for event STARTED", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"ENDEPIN0", 2, 1, ReadWrite, "Enable or disable interrupt for event ENDEPIN[0]", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"ENDEPIN1", 3, 1, ReadWrite, "Enable or disable interrupt for event ENDEPIN[1]", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"ENDEPIN2", 4, 1, ReadWrite, "Enable or disable interrupt for event ENDEPIN[2]", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"ENDEPIN3", 5, 1, ReadWrite, "Enable or disable interrupt for event ENDEPIN[3]", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"ENDEPIN4", 6, 1, ReadWrite, "Enable or disable interrupt for event ENDEPIN[4]", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"ENDEPIN5", 7, 1, ReadWrite, "Enable or disable interrupt for event ENDEPIN[5]", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"ENDEPIN6", 8, 1, ReadWrite, "Enable or disable interrupt for event ENDEPIN[6]", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"ENDEPIN7", 9, 1, ReadWrite, "Enable or disable interrupt for event ENDEPIN[7]", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"EP0DATADONE", 10, 1, ReadWrite, "Enable or disable interrupt for event EP0DATADONE", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"ENDISOIN", 11, 1, ReadWrite, "Enable or disable interrupt for event ENDISOIN", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"ENDEPOUT0", 12, 1, ReadWrite, "Enable or disable interrupt for event ENDEPOUT[0]", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"ENDEPOUT1", 13, 1, ReadWrite, "Enable or disable interrupt for event ENDEPOUT[1]", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"ENDEPOUT2", 14, 1, ReadWrite, "Enable or disable interrupt for event ENDEPOUT[2]", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"ENDEPOUT3", 15, 1, ReadWrite, "Enable or disable interrupt for event ENDEPOUT[3]", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"ENDEPOUT4", 16, 1, ReadWrite, "Enable or disable interrupt for event ENDEPOUT[4]", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"ENDEPOUT5", 17, 1, ReadWrite, "Enable or disable interrupt for event ENDEPOUT[5]", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"ENDEPOUT6", 18, 1, ReadWrite, "Enable or disable interrupt for event ENDEPOUT[6]", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"ENDEPOUT7", 19, 1, ReadWrite, "Enable or disable interrupt for event ENDEPOUT[7]", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"ENDISOOUT", 20, 1, ReadWrite, "Enable or disable interrupt for event ENDISOOUT", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"SOF", 21, 1, ReadWrite, "Enable or disable interrupt for event SOF", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"USBEVENT", 22, 1, ReadWrite, "Enable or disable interrupt for event USBEVENT", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"EP0SETUP", 23, 1, ReadWrite, "Enable or disable interrupt for event EP0SETUP", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
      Field<"EPDATA", 24, 1, ReadWrite, "Enable or disable interrupt for event EPDATA", [
        Enum<"Disabled", 0, "Disable">,
        Enum<"Enabled", 1, "Enable">,
      ]>,
    ], "Enable or disable interrupt">,
    Register<"INTENSET", 0x304, 32, [
      Field<"USBRESET", 0, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event USBRESET", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"STARTED", 1, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event STARTED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"ENDEPIN0", 2, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event ENDEPIN[0]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"ENDEPIN1", 3, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event ENDEPIN[1]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"ENDEPIN2", 4, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event ENDEPIN[2]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"ENDEPIN3", 5, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event ENDEPIN[3]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"ENDEPIN4", 6, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event ENDEPIN[4]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"ENDEPIN5", 7, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event ENDEPIN[5]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"ENDEPIN6", 8, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event ENDEPIN[6]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"ENDEPIN7", 9, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event ENDEPIN[7]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"EP0DATADONE", 10, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event EP0DATADONE", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"ENDISOIN", 11, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event ENDISOIN", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"ENDEPOUT0", 12, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event ENDEPOUT[0]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"ENDEPOUT1", 13, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event ENDEPOUT[1]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"ENDEPOUT2", 14, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event ENDEPOUT[2]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"ENDEPOUT3", 15, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event ENDEPOUT[3]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"ENDEPOUT4", 16, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event ENDEPOUT[4]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"ENDEPOUT5", 17, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event ENDEPOUT[5]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"ENDEPOUT6", 18, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event ENDEPOUT[6]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"ENDEPOUT7", 19, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event ENDEPOUT[7]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"ENDISOOUT", 20, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event ENDISOOUT", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"SOF", 21, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event SOF", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"USBEVENT", 22, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event USBEVENT", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"EP0SETUP", 23, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event EP0SETUP", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"EPDATA", 24, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event EPDATA", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
    ], "Enable interrupt">,
    Register<"INTENCLR", 0x308, 32, [
      Field<"USBRESET", 0, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event USBRESET", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"STARTED", 1, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event STARTED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"ENDEPIN0", 2, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event ENDEPIN[0]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"ENDEPIN1", 3, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event ENDEPIN[1]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"ENDEPIN2", 4, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event ENDEPIN[2]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"ENDEPIN3", 5, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event ENDEPIN[3]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"ENDEPIN4", 6, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event ENDEPIN[4]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"ENDEPIN5", 7, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event ENDEPIN[5]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"ENDEPIN6", 8, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event ENDEPIN[6]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"ENDEPIN7", 9, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event ENDEPIN[7]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"EP0DATADONE", 10, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event EP0DATADONE", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"ENDISOIN", 11, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event ENDISOIN", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"ENDEPOUT0", 12, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event ENDEPOUT[0]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"ENDEPOUT1", 13, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event ENDEPOUT[1]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"ENDEPOUT2", 14, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event ENDEPOUT[2]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"ENDEPOUT3", 15, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event ENDEPOUT[3]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"ENDEPOUT4", 16, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event ENDEPOUT[4]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"ENDEPOUT5", 17, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event ENDEPOUT[5]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"ENDEPOUT6", 18, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event ENDEPOUT[6]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"ENDEPOUT7", 19, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event ENDEPOUT[7]", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"ENDISOOUT", 20, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event ENDISOOUT", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"SOF", 21, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event SOF", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"USBEVENT", 22, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event USBEVENT", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"EP0SETUP", 23, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event EP0SETUP", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"EPDATA", 24, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event EPDATA", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
    ], "Disable interrupt">,
    Register<"EVENTCAUSE", 0x400, 32, [
      Field<"ISOOUTCRC", 0, 1, ReadWriteOneToClear, "CRC error was detected on isochronous OUT endpoint 8. Write '1' to clear.", [
        Enum<"NotDetected", 0, "No error detected">,
        Enum<"Detected", 1, "Error detected">,
      ]>,
      Field<"SUSPEND", 8, 1, ReadWriteOneToClear, "Signals that USB lines have been idle long enough for the device to enter suspend. Write '1' to clear.", [
        Enum<"NotDetected", 0, "Suspend not detected">,
        Enum<"Detected", 1, "Suspend detected">,
      ]>,
      Field<"RESUME", 9, 1, ReadWriteOneToClear, "Signals that a RESUME condition (K state or activity restart) has been detected on USB lines. Write '1' to clear.", [
        Enum<"NotDetected", 0, "Resume not detected">,
        Enum<"Detected", 1, "Resume detected">,
      ]>,
      Field<"USBWUALLOWED", 10, 1, ReadWriteOneToClear, "USB MAC has been woken up and operational. Write '1' to clear.", [
        Enum<"NotAllowed", 0, "Wake up not allowed">,
        Enum<"Allowed", 1, "Wake up allowed">,
      ]>,
      Field<"READY", 11, 1, ReadWriteOneToClear, "USB device is ready for normal operation. Write '1' to clear.", [
        Enum<"NotDetected", 0, "USBEVENT was not issued due to USBD peripheral ready">,
        Enum<"Ready", 1, "USBD peripheral is ready">,
      ]>,
    ], "Details on what caused the USBEVENT event">,
    Register<"EPSTATUS", 0x468, 32, [
      Field<"EPIN0", 0, 1, ReadWriteOneToClear, "Captured state of endpoint's EasyDMA registers. Write '1' to clear.", [
        Enum<"NoData", 0, "EasyDMA registers have not been captured for this endpoint">,
        Enum<"DataDone", 1, "EasyDMA registers have been captured for this endpoint">,
      ]>,
      Field<"EPIN1", 1, 1, ReadWriteOneToClear, "Captured state of endpoint's EasyDMA registers. Write '1' to clear.", [
        Enum<"NoData", 0, "EasyDMA registers have not been captured for this endpoint">,
        Enum<"DataDone", 1, "EasyDMA registers have been captured for this endpoint">,
      ]>,
      Field<"EPIN2", 2, 1, ReadWriteOneToClear, "Captured state of endpoint's EasyDMA registers. Write '1' to clear.", [
        Enum<"NoData", 0, "EasyDMA registers have not been captured for this endpoint">,
        Enum<"DataDone", 1, "EasyDMA registers have been captured for this endpoint">,
      ]>,
      Field<"EPIN3", 3, 1, ReadWriteOneToClear, "Captured state of endpoint's EasyDMA registers. Write '1' to clear.", [
        Enum<"NoData", 0, "EasyDMA registers have not been captured for this endpoint">,
        Enum<"DataDone", 1, "EasyDMA registers have been captured for this endpoint">,
      ]>,
      Field<"EPIN4", 4, 1, ReadWriteOneToClear, "Captured state of endpoint's EasyDMA registers. Write '1' to clear.", [
        Enum<"NoData", 0, "EasyDMA registers have not been captured for this endpoint">,
        Enum<"DataDone", 1, "EasyDMA registers have been captured for this endpoint">,
      ]>,
      Field<"EPIN5", 5, 1, ReadWriteOneToClear, "Captured state of endpoint's EasyDMA registers. Write '1' to clear.", [
        Enum<"NoData", 0, "EasyDMA registers have not been captured for this endpoint">,
        Enum<"DataDone", 1, "EasyDMA registers have been captured for this endpoint">,
      ]>,
      Field<"EPIN6", 6, 1, ReadWriteOneToClear, "Captured state of endpoint's EasyDMA registers. Write '1' to clear.", [
        Enum<"NoData", 0, "EasyDMA registers have not been captured for this endpoint">,
        Enum<"DataDone", 1, "EasyDMA registers have been captured for this endpoint">,
      ]>,
      Field<"EPIN7", 7, 1, ReadWriteOneToClear, "Captured state of endpoint's EasyDMA registers. Write '1' to clear.", [
        Enum<"NoData", 0, "EasyDMA registers have not been captured for this endpoint">,
        Enum<"DataDone", 1, "EasyDMA registers have been captured for this endpoint">,
      ]>,
      Field<"EPIN8", 8, 1, ReadWriteOneToClear, "Captured state of endpoint's EasyDMA registers. Write '1' to clear.", [
        Enum<"NoData", 0, "EasyDMA registers have not been captured for this endpoint">,
        Enum<"DataDone", 1, "EasyDMA registers have been captured for this endpoint">,
      ]>,
      Field<"EPOUT0", 16, 1, ReadWriteOneToClear, "Captured state of endpoint's EasyDMA registers. Write '1' to clear.", [
        Enum<"NoData", 0, "EasyDMA registers have not been captured for this endpoint">,
        Enum<"DataDone", 1, "EasyDMA registers have been captured for this endpoint">,
      ]>,
      Field<"EPOUT1", 17, 1, ReadWriteOneToClear, "Captured state of endpoint's EasyDMA registers. Write '1' to clear.", [
        Enum<"NoData", 0, "EasyDMA registers have not been captured for this endpoint">,
        Enum<"DataDone", 1, "EasyDMA registers have been captured for this endpoint">,
      ]>,
      Field<"EPOUT2", 18, 1, ReadWriteOneToClear, "Captured state of endpoint's EasyDMA registers. Write '1' to clear.", [
        Enum<"NoData", 0, "EasyDMA registers have not been captured for this endpoint">,
        Enum<"DataDone", 1, "EasyDMA registers have been captured for this endpoint">,
      ]>,
      Field<"EPOUT3", 19, 1, ReadWriteOneToClear, "Captured state of endpoint's EasyDMA registers. Write '1' to clear.", [
        Enum<"NoData", 0, "EasyDMA registers have not been captured for this endpoint">,
        Enum<"DataDone", 1, "EasyDMA registers have been captured for this endpoint">,
      ]>,
      Field<"EPOUT4", 20, 1, ReadWriteOneToClear, "Captured state of endpoint's EasyDMA registers. Write '1' to clear.", [
        Enum<"NoData", 0, "EasyDMA registers have not been captured for this endpoint">,
        Enum<"DataDone", 1, "EasyDMA registers have been captured for this endpoint">,
      ]>,
      Field<"EPOUT5", 21, 1, ReadWriteOneToClear, "Captured state of endpoint's EasyDMA registers. Write '1' to clear.", [
        Enum<"NoData", 0, "EasyDMA registers have not been captured for this endpoint">,
        Enum<"DataDone", 1, "EasyDMA registers have been captured for this endpoint">,
      ]>,
      Field<"EPOUT6", 22, 1, ReadWriteOneToClear, "Captured state of endpoint's EasyDMA registers. Write '1' to clear.", [
        Enum<"NoData", 0, "EasyDMA registers have not been captured for this endpoint">,
        Enum<"DataDone", 1, "EasyDMA registers have been captured for this endpoint">,
      ]>,
      Field<"EPOUT7", 23, 1, ReadWriteOneToClear, "Captured state of endpoint's EasyDMA registers. Write '1' to clear.", [
        Enum<"NoData", 0, "EasyDMA registers have not been captured for this endpoint">,
        Enum<"DataDone", 1, "EasyDMA registers have been captured for this endpoint">,
      ]>,
      Field<"EPOUT8", 24, 1, ReadWriteOneToClear, "Captured state of endpoint's EasyDMA registers. Write '1' to clear.", [
        Enum<"NoData", 0, "EasyDMA registers have not been captured for this endpoint">,
        Enum<"DataDone", 1, "EasyDMA registers have been captured for this endpoint">,
      ]>,
    ], "Provides information on which endpoint's EasyDMA registers have been captured">,
    Register<"EPDATASTATUS", 0x46c, 32, [
      Field<"EPIN1", 1, 1, ReadWriteOneToClear, "Acknowledged data transfer on this IN endpoint. Write '1' to clear.", [
        Enum<"NotDone", 0, "No acknowledged data transfer on this endpoint">,
        Enum<"DataDone", 1, "Acknowledged data transfer on this endpoint has occurred">,
      ]>,
      Field<"EPIN2", 2, 1, ReadWriteOneToClear, "Acknowledged data transfer on this IN endpoint. Write '1' to clear.", [
        Enum<"NotDone", 0, "No acknowledged data transfer on this endpoint">,
        Enum<"DataDone", 1, "Acknowledged data transfer on this endpoint has occurred">,
      ]>,
      Field<"EPIN3", 3, 1, ReadWriteOneToClear, "Acknowledged data transfer on this IN endpoint. Write '1' to clear.", [
        Enum<"NotDone", 0, "No acknowledged data transfer on this endpoint">,
        Enum<"DataDone", 1, "Acknowledged data transfer on this endpoint has occurred">,
      ]>,
      Field<"EPIN4", 4, 1, ReadWriteOneToClear, "Acknowledged data transfer on this IN endpoint. Write '1' to clear.", [
        Enum<"NotDone", 0, "No acknowledged data transfer on this endpoint">,
        Enum<"DataDone", 1, "Acknowledged data transfer on this endpoint has occurred">,
      ]>,
      Field<"EPIN5", 5, 1, ReadWriteOneToClear, "Acknowledged data transfer on this IN endpoint. Write '1' to clear.", [
        Enum<"NotDone", 0, "No acknowledged data transfer on this endpoint">,
        Enum<"DataDone", 1, "Acknowledged data transfer on this endpoint has occurred">,
      ]>,
      Field<"EPIN6", 6, 1, ReadWriteOneToClear, "Acknowledged data transfer on this IN endpoint. Write '1' to clear.", [
        Enum<"NotDone", 0, "No acknowledged data transfer on this endpoint">,
        Enum<"DataDone", 1, "Acknowledged data transfer on this endpoint has occurred">,
      ]>,
      Field<"EPIN7", 7, 1, ReadWriteOneToClear, "Acknowledged data transfer on this IN endpoint. Write '1' to clear.", [
        Enum<"NotDone", 0, "No acknowledged data transfer on this endpoint">,
        Enum<"DataDone", 1, "Acknowledged data transfer on this endpoint has occurred">,
      ]>,
      Field<"EPOUT1", 17, 1, ReadWriteOneToClear, "Acknowledged data transfer on this OUT endpoint. Write '1' to clear.", [
        Enum<"NotStarted", 0, "No acknowledged data transfer on this endpoint">,
        Enum<"Started", 1, "Acknowledged data transfer on this endpoint has occurred">,
      ]>,
      Field<"EPOUT2", 18, 1, ReadWriteOneToClear, "Acknowledged data transfer on this OUT endpoint. Write '1' to clear.", [
        Enum<"NotStarted", 0, "No acknowledged data transfer on this endpoint">,
        Enum<"Started", 1, "Acknowledged data transfer on this endpoint has occurred">,
      ]>,
      Field<"EPOUT3", 19, 1, ReadWriteOneToClear, "Acknowledged data transfer on this OUT endpoint. Write '1' to clear.", [
        Enum<"NotStarted", 0, "No acknowledged data transfer on this endpoint">,
        Enum<"Started", 1, "Acknowledged data transfer on this endpoint has occurred">,
      ]>,
      Field<"EPOUT4", 20, 1, ReadWriteOneToClear, "Acknowledged data transfer on this OUT endpoint. Write '1' to clear.", [
        Enum<"NotStarted", 0, "No acknowledged data transfer on this endpoint">,
        Enum<"Started", 1, "Acknowledged data transfer on this endpoint has occurred">,
      ]>,
      Field<"EPOUT5", 21, 1, ReadWriteOneToClear, "Acknowledged data transfer on this OUT endpoint. Write '1' to clear.", [
        Enum<"NotStarted", 0, "No acknowledged data transfer on this endpoint">,
        Enum<"Started", 1, "Acknowledged data transfer on this endpoint has occurred">,
      ]>,
      Field<"EPOUT6", 22, 1, ReadWriteOneToClear, "Acknowledged data transfer on this OUT endpoint. Write '1' to clear.", [
        Enum<"NotStarted", 0, "No acknowledged data transfer on this endpoint">,
        Enum<"Started", 1, "Acknowledged data transfer on this endpoint has occurred">,
      ]>,
      Field<"EPOUT7", 23, 1, ReadWriteOneToClear, "Acknowledged data transfer on this OUT endpoint. Write '1' to clear.", [
        Enum<"NotStarted", 0, "No acknowledged data transfer on this endpoint">,
        Enum<"Started", 1, "Acknowledged data transfer on this endpoint has occurred">,
      ]>,
    ], "Provides information on which endpoint(s) an acknowledged data transfer has occurred (EPDATA event)">,
    Register<"USBADDR", 0x470, 32, [
      Field<"ADDR", 0, 7, Read, "Device USB address">,
    ], "Device USB address">,
    Register<"BMREQUESTTYPE", 0x480, 32, [
      Field<"RECIPIENT", 0, 5, Read, "Data transfer type", [
        Enum<"Device", 0, "Device">,
        Enum<"Interface", 1, "Interface">,
        Enum<"Endpoint", 2, "Endpoint">,
        Enum<"Other", 3, "Other">,
      ]>,
      Field<"TYPE", 5, 2, Read, "Data transfer type", [
        Enum<"Standard", 0, "Standard">,
        Enum<"Class", 1, "Class">,
        Enum<"Vendor", 2, "Vendor">,
      ]>,
      Field<"DIRECTION", 7, 1, Read, "Data transfer direction", [
        Enum<"HostToDevice", 0, "Host-to-device">,
        Enum<"DeviceToHost", 1, "Device-to-host">,
      ]>,
    ], "SETUP data, byte 0, bmRequestType">,
    Register<"BREQUEST", 0x484, 32, [
      Field<"BREQUEST", 0, 8, Read, "SETUP data, byte 1, bRequest. Values provided for standard requests only, user must implement class and vendor values.", [
        Enum<"STD_GET_STATUS", 0, "Standard request GET_STATUS">,
        Enum<"STD_CLEAR_FEATURE", 1, "Standard request CLEAR_FEATURE">,
        Enum<"STD_SET_FEATURE", 3, "Standard request SET_FEATURE">,
        Enum<"STD_SET_ADDRESS", 5, "Standard request SET_ADDRESS">,
        Enum<"STD_GET_DESCRIPTOR", 6, "Standard request GET_DESCRIPTOR">,
        Enum<"STD_SET_DESCRIPTOR", 7, "Standard request SET_DESCRIPTOR">,
        Enum<"STD_GET_CONFIGURATION", 8, "Standard request GET_CONFIGURATION">,
        Enum<"STD_SET_CONFIGURATION", 9, "Standard request SET_CONFIGURATION">,
        Enum<"STD_GET_INTERFACE", 10, "Standard request GET_INTERFACE">,
        Enum<"STD_SET_INTERFACE", 11, "Standard request SET_INTERFACE">,
        Enum<"STD_SYNCH_FRAME", 12, "Standard request SYNCH_FRAME">,
      ]>,
    ], "SETUP data, byte 1, bRequest">,
    Register<"WVALUEL", 0x488, 32, [
      Field<"WVALUEL", 0, 8, Read, "SETUP data, byte 2, LSB of wValue">,
    ], "SETUP data, byte 2, LSB of wValue">,
    Register<"WVALUEH", 0x48c, 32, [
      Field<"WVALUEH", 0, 8, Read, "SETUP data, byte 3, MSB of wValue">,
    ], "SETUP data, byte 3, MSB of wValue">,
    Register<"WINDEXL", 0x490, 32, [
      Field<"WINDEXL", 0, 8, Read, "SETUP data, byte 4, LSB of wIndex">,
    ], "SETUP data, byte 4, LSB of wIndex">,
    Register<"WINDEXH", 0x494, 32, [
      Field<"WINDEXH", 0, 8, Read, "SETUP data, byte 5, MSB of wIndex">,
    ], "SETUP data, byte 5, MSB of wIndex">,
    Register<"WLENGTHL", 0x498, 32, [
      Field<"WLENGTHL", 0, 8, Read, "SETUP data, byte 6, LSB of wLength">,
    ], "SETUP data, byte 6, LSB of wLength">,
    Register<"WLENGTHH", 0x49c, 32, [
      Field<"WLENGTHH", 0, 8, Read, "SETUP data, byte 7, MSB of wLength">,
    ], "SETUP data, byte 7, MSB of wLength">,
    Register<"ENABLE", 0x500, 32, [
      Field<"ENABLE", 0, 1, ReadWrite, "Enable USB", [
        Enum<"Disabled", 0, "USB peripheral is disabled">,
        Enum<"Enabled", 1, "USB peripheral is enabled">,
      ]>,
    ], "Enable USB">,
    Register<"USBPULLUP", 0x504, 32, [
      Field<"CONNECT", 0, 1, ReadWrite, "Control of the USB pull-up on the D+ line", [
        Enum<"Disabled", 0, "Pull-up is disconnected">,
        Enum<"Enabled", 1, "Pull-up is connected to D+">,
      ]>,
    ], "Control of the USB pull-up">,
    Register<"DPDMVALUE", 0x508, 32, [
      Field<"STATE", 0, 5, ReadWrite, "State D+ and D- lines will be forced into by the DPDMDRIVE task", [
        Enum<"Resume", 1, "D+ forced low, D- forced high (K state) for a timing preset in hardware (50 us or 5 ms, depending on bus state)">,
        Enum<"J", 2, "D+ forced high, D- forced low (J state)">,
        Enum<"K", 4, "D+ forced low, D- forced high (K state)">,
      ]>,
    ], "State D+ and D- lines will be forced into by the DPDMDRIVE task. The DPDMNODRIVE task reverts the control of the lines to MAC IP (no forcing).">,
    Register<"DTOGGLE", 0x50c, 32, [
      Field<"EP", 0, 3, ReadWrite, "Select bulk endpoint number">,
      Field<"IO", 7, 1, ReadWrite, "Selects IN or OUT endpoint", [
        Enum<"Out", 0, "Selects OUT endpoint">,
        Enum<"In", 1, "Selects IN endpoint">,
      ]>,
      Field<"VALUE", 8, 2, ReadWrite, "Data toggle value", [
        Enum<"Nop", 0, "No action on data toggle when writing the register with this value">,
        Enum<"Data0", 1, "Data toggle is DATA0 on endpoint set by EP and IO">,
        Enum<"Data1", 2, "Data toggle is DATA1 on endpoint set by EP and IO">,
      ]>,
    ], "Data toggle control and status">,
    Register<"EPINEN", 0x510, 32, [
      Field<"IN0", 0, 1, ReadWrite, "Enable IN endpoint 0", [
        Enum<"Disable", 0, "Disable endpoint IN 0 (no response to IN tokens)">,
        Enum<"Enable", 1, "Enable endpoint IN 0 (response to IN tokens)">,
      ]>,
      Field<"IN1", 1, 1, ReadWrite, "Enable IN endpoint 1", [
        Enum<"Disable", 0, "Disable endpoint IN 1 (no response to IN tokens)">,
        Enum<"Enable", 1, "Enable endpoint IN 1 (response to IN tokens)">,
      ]>,
      Field<"IN2", 2, 1, ReadWrite, "Enable IN endpoint 2", [
        Enum<"Disable", 0, "Disable endpoint IN 2 (no response to IN tokens)">,
        Enum<"Enable", 1, "Enable endpoint IN 2 (response to IN tokens)">,
      ]>,
      Field<"IN3", 3, 1, ReadWrite, "Enable IN endpoint 3", [
        Enum<"Disable", 0, "Disable endpoint IN 3 (no response to IN tokens)">,
        Enum<"Enable", 1, "Enable endpoint IN 3 (response to IN tokens)">,
      ]>,
      Field<"IN4", 4, 1, ReadWrite, "Enable IN endpoint 4", [
        Enum<"Disable", 0, "Disable endpoint IN 4 (no response to IN tokens)">,
        Enum<"Enable", 1, "Enable endpoint IN 4 (response to IN tokens)">,
      ]>,
      Field<"IN5", 5, 1, ReadWrite, "Enable IN endpoint 5", [
        Enum<"Disable", 0, "Disable endpoint IN 5 (no response to IN tokens)">,
        Enum<"Enable", 1, "Enable endpoint IN 5 (response to IN tokens)">,
      ]>,
      Field<"IN6", 6, 1, ReadWrite, "Enable IN endpoint 6", [
        Enum<"Disable", 0, "Disable endpoint IN 6 (no response to IN tokens)">,
        Enum<"Enable", 1, "Enable endpoint IN 6 (response to IN tokens)">,
      ]>,
      Field<"IN7", 7, 1, ReadWrite, "Enable IN endpoint 7", [
        Enum<"Disable", 0, "Disable endpoint IN 7 (no response to IN tokens)">,
        Enum<"Enable", 1, "Enable endpoint IN 7 (response to IN tokens)">,
      ]>,
      Field<"ISOIN", 8, 1, ReadWrite, "Enable ISO IN endpoint", [
        Enum<"Disable", 0, "Disable ISO IN endpoint 8">,
        Enum<"Enable", 1, "Enable ISO IN endpoint 8">,
      ]>,
    ], "Endpoint IN enable">,
    Register<"EPOUTEN", 0x514, 32, [
      Field<"OUT0", 0, 1, ReadWrite, "Enable OUT endpoint 0", [
        Enum<"Disable", 0, "Disable endpoint OUT 0 (no response to OUT tokens)">,
        Enum<"Enable", 1, "Enable endpoint OUT 0 (response to OUT tokens)">,
      ]>,
      Field<"OUT1", 1, 1, ReadWrite, "Enable OUT endpoint 1", [
        Enum<"Disable", 0, "Disable endpoint OUT 1 (no response to OUT tokens)">,
        Enum<"Enable", 1, "Enable endpoint OUT 1 (response to OUT tokens)">,
      ]>,
      Field<"OUT2", 2, 1, ReadWrite, "Enable OUT endpoint 2", [
        Enum<"Disable", 0, "Disable endpoint OUT 2 (no response to OUT tokens)">,
        Enum<"Enable", 1, "Enable endpoint OUT 2 (response to OUT tokens)">,
      ]>,
      Field<"OUT3", 3, 1, ReadWrite, "Enable OUT endpoint 3", [
        Enum<"Disable", 0, "Disable endpoint OUT 3 (no response to OUT tokens)">,
        Enum<"Enable", 1, "Enable endpoint OUT 3 (response to OUT tokens)">,
      ]>,
      Field<"OUT4", 4, 1, ReadWrite, "Enable OUT endpoint 4", [
        Enum<"Disable", 0, "Disable endpoint OUT 4 (no response to OUT tokens)">,
        Enum<"Enable", 1, "Enable endpoint OUT 4 (response to OUT tokens)">,
      ]>,
      Field<"OUT5", 5, 1, ReadWrite, "Enable OUT endpoint 5", [
        Enum<"Disable", 0, "Disable endpoint OUT 5 (no response to OUT tokens)">,
        Enum<"Enable", 1, "Enable endpoint OUT 5 (response to OUT tokens)">,
      ]>,
      Field<"OUT6", 6, 1, ReadWrite, "Enable OUT endpoint 6", [
        Enum<"Disable", 0, "Disable endpoint OUT 6 (no response to OUT tokens)">,
        Enum<"Enable", 1, "Enable endpoint OUT 6 (response to OUT tokens)">,
      ]>,
      Field<"OUT7", 7, 1, ReadWrite, "Enable OUT endpoint 7", [
        Enum<"Disable", 0, "Disable endpoint OUT 7 (no response to OUT tokens)">,
        Enum<"Enable", 1, "Enable endpoint OUT 7 (response to OUT tokens)">,
      ]>,
      Field<"ISOOUT", 8, 1, ReadWrite, "Enable ISO OUT endpoint 8", [
        Enum<"Disable", 0, "Disable ISO OUT endpoint 8">,
        Enum<"Enable", 1, "Enable ISO OUT endpoint 8">,
      ]>,
    ], "Endpoint OUT enable">,
    Register<"EPSTALL", 0x518, 32, [
      Field<"EP", 0, 3, Write, "Select endpoint number">,
      Field<"IO", 7, 1, Write, "Selects IN or OUT endpoint", [
        Enum<"Out", 0, "Selects OUT endpoint">,
        Enum<"In", 1, "Selects IN endpoint">,
      ]>,
      Field<"STALL", 8, 1, Write, "Stall selected endpoint", [
        Enum<"UnStall", 0, "Don't stall selected endpoint">,
        Enum<"Stall", 1, "Stall selected endpoint">,
      ]>,
    ], "STALL endpoints">,
    Register<"ISOSPLIT", 0x51c, 32, [
      Field<"SPLIT", 0, 16, ReadWrite, "Controls the split of ISO buffers", [
        Enum<"OneDir", 0, "Full buffer dedicated to either ISO IN or OUT">,
        Enum<"HalfIN", 128, "Lower half for IN, upper half for OUT">,
      ]>,
    ], "Controls the split of ISO buffers">,
    Register<"FRAMECNTR", 0x520, 32, [
      Field<"FRAMECNTR", 0, 11, Read, "Returns the current value of the start of frame counter">,
    ], "Returns the current value of the start of frame counter">,
    Register<"LOWPOWER", 0x52c, 32, [
      Field<"LOWPOWER", 0, 1, ReadWrite, "Controls USBD peripheral low-power mode during USB suspend", [
        Enum<"ForceNormal", 0, "Software must write this value to exit low power mode and before performing a remote wake-up">,
        Enum<"LowPower", 1, "Software must write this value to enter low power mode after DMA and software have finished interacting with the USB peripheral">,
      ]>,
    ], "Controls USBD peripheral low power mode during USB suspend">,
    Register<"ISOINCONFIG", 0x530, 32, [
      Field<"RESPONSE", 0, 1, ReadWrite, "Controls the response of the ISO IN endpoint to an IN token when no data is ready to be sent", [
        Enum<"NoResp", 0, "Endpoint does not respond in that case">,
        Enum<"ZeroData", 1, "Endpoint responds with a zero-length data packet in that case">,
      ]>,
    ], "Controls the response of the ISO IN endpoint to an IN token when no data is ready to be sent">,
  ];
}

class USBDInstance<string Name, int Base> : PeripheralInstance<Name, Base, USBDPeripheral>;
def USBD : USBDInstance<"USBD", 0x40027000>;

#endif // _PERIPHERALS_USBD_TD
