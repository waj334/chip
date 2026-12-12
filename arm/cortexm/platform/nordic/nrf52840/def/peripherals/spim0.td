#ifndef _PERIPHERALS_SPIM0_TD
#define _PERIPHERALS_SPIM0_TD

include "base.td"

def SPIM0_PSELPeripheral : PeripheralType<"PSEL", "Unspecified"> {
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
    Register<"MOSI", 0x4, 32, [
      Field<"PIN", 0, 5, ReadWrite, "Pin number">,
      Field<"PORT", 5, 1, ReadWrite, "Port number">,
      Field<"CONNECT", 31, 1, ReadWrite, "Connection", [
        Enum<"Disconnected", 1, "Disconnect">,
        Enum<"Connected", 0, "Connect">,
      ]>,
    ], "Pin select for MOSI signal">,
    Register<"MISO", 0x8, 32, [
      Field<"PIN", 0, 5, ReadWrite, "Pin number">,
      Field<"PORT", 5, 1, ReadWrite, "Port number">,
      Field<"CONNECT", 31, 1, ReadWrite, "Connection", [
        Enum<"Disconnected", 1, "Disconnect">,
        Enum<"Connected", 0, "Connect">,
      ]>,
    ], "Pin select for MISO signal">,
    Register<"CSN", 0xc, 32, [
      Field<"PIN", 0, 5, ReadWrite, "Pin number">,
      Field<"PORT", 5, 1, ReadWrite, "Port number">,
      Field<"CONNECT", 31, 1, ReadWrite, "Connection", [
        Enum<"Disconnected", 1, "Disconnect">,
        Enum<"Connected", 0, "Connect">,
      ]>,
    ], "Pin select for CSN">,
  ];
}

def SPIM0_RXDPeripheral : PeripheralType<"RXD", "RXD EasyDMA channel"> {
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
    Register<"LIST", 0xc, 32, [
      Field<"LIST", 0, 2, ReadWrite, "List type", [
        Enum<"Disabled", 0, "Disable EasyDMA list">,
        Enum<"ArrayList", 1, "Use array list">,
      ]>,
    ], "EasyDMA list type">,
  ];
}

def SPIM0_TXDPeripheral : PeripheralType<"TXD", "TXD EasyDMA channel"> {
  let accessWidth = 32;
  let registers = [
    Register<"PTR", 0x0, 32, [
      Field<"PTR", 0, 32, ReadWrite, "Data pointer">,
    ], "Data pointer">,
    Register<"MAXCNT", 0x4, 32, [
      Field<"MAXCNT", 0, 16, ReadWrite, "Maximum number of bytes in transmit buffer">,
    ], "Number of bytes in transmit buffer">,
    Register<"AMOUNT", 0x8, 32, [
      Field<"AMOUNT", 0, 16, Read, "Number of bytes transferred in the last transaction">,
    ], "Number of bytes transferred in the last transaction">,
    Register<"LIST", 0xc, 32, [
      Field<"LIST", 0, 2, ReadWrite, "List type", [
        Enum<"Disabled", 0, "Disable EasyDMA list">,
        Enum<"ArrayList", 1, "Use array list">,
      ]>,
    ], "EasyDMA list type">,
  ];
}

def SPIM0_IFTIMINGPeripheral : PeripheralType<"IFTIMING", "Unspecified"> {
  let accessWidth = 32;
  let registers = [
    Register<"RXDELAY", 0x0, 32, [
      Field<"RXDELAY", 0, 3, ReadWrite, "Sample delay for input serial data on MISO. The value specifies the number of 64 MHz clock cycles (15.625 ns) delay from the the sampling edge of SCK (leading edge for CONFIG.CPHA = 0, trailing edge for CONFIG.CPHA = 1) until the input serial data is sampled. As en example, if RXDELAY = 0 and CONFIG.CPHA = 0, the input serial data is sampled on the rising edge of SCK.">,
    ], "Sample delay for input serial data on MISO">,
    Register<"CSNDUR", 0x4, 32, [
      Field<"CSNDUR", 0, 8, ReadWrite, "Minimum duration between edge of CSN and edge of SCK and minimum duration CSN must stay high between transactions. The value is specified in number of 64 MHz clock cycles (15.625 ns).">,
    ], "Minimum duration between edge of CSN and edge of SCK and minimum duration CSN must stay high between transactions">,
  ];
}

def SPIM0Peripheral : PeripheralType<"SPIM0", "Serial Peripheral Interface Master with EasyDMA 0"> {
  let accessWidth = 32;
  let subgroups = [
    PeripheralSubgroup<"PSEL", 0x508, 1, SPIM0_PSELPeripheral, 0>,
    PeripheralSubgroup<"RXD", 0x534, 1, SPIM0_RXDPeripheral, 0>,
    PeripheralSubgroup<"TXD", 0x544, 1, SPIM0_TXDPeripheral, 0>,
    PeripheralSubgroup<"IFTIMING", 0x560, 1, SPIM0_IFTIMINGPeripheral, 0>,
  ];
  let registers = [
    Register<"TASKS_START", 0x10, 32, [
      Field<"TASKS_START", 0, 1, Write, "Start SPI transaction", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Start SPI transaction">,
    Register<"TASKS_STOP", 0x14, 32, [
      Field<"TASKS_STOP", 0, 1, Write, "Stop SPI transaction", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Stop SPI transaction">,
    Register<"TASKS_SUSPEND", 0x1c, 32, [
      Field<"TASKS_SUSPEND", 0, 1, Write, "Suspend SPI transaction", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Suspend SPI transaction">,
    Register<"TASKS_RESUME", 0x20, 32, [
      Field<"TASKS_RESUME", 0, 1, Write, "Resume SPI transaction", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Resume SPI transaction">,
    Register<"EVENTS_STOPPED", 0x104, 32, [
      Field<"EVENTS_STOPPED", 0, 1, ReadWrite, "SPI transaction has stopped", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "SPI transaction has stopped">,
    Register<"EVENTS_ENDRX", 0x110, 32, [
      Field<"EVENTS_ENDRX", 0, 1, ReadWrite, "End of RXD buffer reached", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "End of RXD buffer reached">,
    Register<"EVENTS_END", 0x118, 32, [
      Field<"EVENTS_END", 0, 1, ReadWrite, "End of RXD buffer and TXD buffer reached", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "End of RXD buffer and TXD buffer reached">,
    Register<"EVENTS_ENDTX", 0x120, 32, [
      Field<"EVENTS_ENDTX", 0, 1, ReadWrite, "End of TXD buffer reached", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "End of TXD buffer reached">,
    Register<"EVENTS_STARTED", 0x14c, 32, [
      Field<"EVENTS_STARTED", 0, 1, ReadWrite, "Transaction started", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "Transaction started">,
    Register<"SHORTS", 0x200, 32, [
      Field<"END_START", 17, 1, ReadWrite, "Shortcut between event END and task START", [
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
      Field<"ENDRX", 4, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event ENDRX", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"END", 6, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event END", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"ENDTX", 8, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event ENDTX", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Set", 1, "Enable">,
      ]>,
      Field<"STARTED", 19, 1, ReadWriteOneToSet, "Write '1' to enable interrupt for event STARTED", [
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
      Field<"ENDRX", 4, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event ENDRX", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"END", 6, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event END", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"ENDTX", 8, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event ENDTX", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
      Field<"STARTED", 19, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event STARTED", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
    ], "Disable interrupt">,
    Register<"STALLSTAT", 0x400, 32, [
      Field<"TX", 0, 1, ReadWrite, "Stall status for EasyDMA RAM reads", [
        Enum<"NOSTALL", 0, "No stall">,
        Enum<"STALL", 1, "A stall has occurred">,
      ]>,
      Field<"RX", 1, 1, ReadWrite, "Stall status for EasyDMA RAM writes", [
        Enum<"NOSTALL", 0, "No stall">,
        Enum<"STALL", 1, "A stall has occurred">,
      ]>,
    ], "Stall status for EasyDMA RAM accesses. The fields in this register are set to STALL by hardware whenever a stall occurs and can be cleared (set to NOSTALL) by the CPU.">,
    Register<"ENABLE", 0x500, 32, [
      Field<"ENABLE", 0, 4, ReadWrite, "Enable or disable SPIM", [
        Enum<"Disabled", 0, "Disable SPIM">,
        Enum<"Enabled", 7, "Enable SPIM">,
      ]>,
    ], "Enable SPIM">,
    Register<"FREQUENCY", 0x524, 32, [
      Field<"FREQUENCY", 0, 32, ReadWrite, "SPI master data rate", [
        Enum<"K125", 33554432, "125 kbps">,
        Enum<"K250", 67108864, "250 kbps">,
        Enum<"K500", 134217728, "500 kbps">,
        Enum<"M1", 268435456, "1 Mbps">,
        Enum<"M2", 536870912, "2 Mbps">,
        Enum<"M4", 1073741824, "4 Mbps">,
        Enum<"M8", 2147483648, "8 Mbps">,
        Enum<"M16", 167772160, "16 Mbps">,
        Enum<"M32", 335544320, "32 Mbps">,
      ]>,
    ], "SPI frequency. Accuracy depends on the HFCLK source selected.">,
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
    Register<"CSNPOL", 0x568, 32, [
      Field<"CSNPOL", 0, 1, ReadWrite, "Polarity of CSN output", [
        Enum<"LOW", 0, "Active low (idle state high)">,
        Enum<"HIGH", 1, "Active high (idle state low)">,
      ]>,
    ], "Polarity of CSN output">,
    Register<"PSELDCX", 0x56c, 32, [
      Field<"PIN", 0, 5, ReadWrite, "Pin number">,
      Field<"PORT", 5, 1, ReadWrite, "Port number">,
      Field<"CONNECT", 31, 1, ReadWrite, "Connection", [
        Enum<"Disconnected", 1, "Disconnect">,
        Enum<"Connected", 0, "Connect">,
      ]>,
    ], "Pin select for DCX signal">,
    Register<"DCXCNT", 0x570, 32, [
      Field<"DCXCNT", 0, 4, ReadWrite, "This register specifies the number of command bytes preceding the data bytes. The PSEL.DCX line will be low during transmission of command bytes and high during transmission of data bytes. Value 0xF indicates that all bytes are command bytes.">,
    ], "DCX configuration">,
    Register<"ORC", 0x5c0, 32, [
      Field<"ORC", 0, 8, ReadWrite, "Byte transmitted after TXD.MAXCNT bytes have been transmitted in the case when RXD.MAXCNT is greater than TXD.MAXCNT.">,
    ], "Byte transmitted after TXD.MAXCNT bytes have been transmitted in the case when RXD.MAXCNT is greater than TXD.MAXCNT">,
  ];
}

class SPIM0Instance<string Name, int Base> : PeripheralInstance<Name, Base, SPIM0Peripheral>;
def SPIM0 : SPIM0Instance<"SPIM0", 0x40003000>;
def SPIM1 : SPIM0Instance<"SPIM1", 0x40004000>;
def SPIM2 : SPIM0Instance<"SPIM2", 0x40023000>;
def SPIM3 : SPIM0Instance<"SPIM3", 0x4002f000>;

#endif // _PERIPHERALS_SPIM0_TD
