#ifndef _PERIPHERALS_QSPI_TD
#define _PERIPHERALS_QSPI_TD

include "base.td"

def QSPI_READPeripheral : PeripheralType<"READ", "Unspecified"> {
  let accessWidth = 32;
  let registers = [
    Register<"SRC", 0x0, 32, [
      Field<"SRC", 0, 32, ReadWrite, "Word-aligned flash memory source address.">,
    ], "Flash memory source address">,
    Register<"DST", 0x4, 32, [
      Field<"DST", 0, 32, ReadWrite, "Word-aligned RAM destination address.">,
    ], "RAM destination address">,
    Register<"CNT", 0x8, 32, [
      Field<"CNT", 0, 18, ReadWrite, "Read transfer length in number of bytes. The length must be a multiple of 4 bytes.">,
    ], "Read transfer length">,
  ];
}

def QSPI_WRITEPeripheral : PeripheralType<"WRITE", "Unspecified"> {
  let accessWidth = 32;
  let registers = [
    Register<"DST", 0x0, 32, [
      Field<"DST", 0, 32, ReadWrite, "Word-aligned flash destination address.">,
    ], "Flash destination address">,
    Register<"SRC", 0x4, 32, [
      Field<"SRC", 0, 32, ReadWrite, "Word-aligned RAM source address.">,
    ], "RAM source address">,
    Register<"CNT", 0x8, 32, [
      Field<"CNT", 0, 18, ReadWrite, "Write transfer length in number of bytes. The length must be a multiple of 4 bytes.">,
    ], "Write transfer length">,
  ];
}

def QSPI_ERASEPeripheral : PeripheralType<"ERASE", "Unspecified"> {
  let accessWidth = 32;
  let registers = [
    Register<"PTR", 0x0, 32, [
      Field<"PTR", 0, 32, ReadWrite, "Word-aligned start address of block to be erased.">,
    ], "Start address of flash block to be erased">,
    Register<"LEN", 0x4, 32, [
      Field<"LEN", 0, 2, ReadWrite, "LEN", [
        Enum<"4KB", 0, "Erase 4 kB block (flash command 0x20)">,
        Enum<"64KB", 1, "Erase 64 kB block (flash command 0xD8)">,
        Enum<"All", 2, "Erase all (flash command 0xC7)">,
      ]>,
    ], "Size of block to be erased.">,
  ];
}

def QSPI_PSELPeripheral : PeripheralType<"PSEL", "Unspecified"> {
  let accessWidth = 32;
  let registers = [
    Register<"SCK", 0x0, 32, [
      Field<"PIN", 0, 5, ReadWrite, "Pin number">,
      Field<"PORT", 5, 1, ReadWrite, "Port number">,
      Field<"CONNECT", 31, 1, ReadWrite, "Connection", [
        Enum<"Disconnected", 1, "Disconnect">,
        Enum<"Connected", 0, "Connect">,
      ]>,
    ], "Pin select for serial clock SCK">,
    Register<"CSN", 0x4, 32, [
      Field<"PIN", 0, 5, ReadWrite, "Pin number">,
      Field<"PORT", 5, 1, ReadWrite, "Port number">,
      Field<"CONNECT", 31, 1, ReadWrite, "Connection", [
        Enum<"Disconnected", 1, "Disconnect">,
        Enum<"Connected", 0, "Connect">,
      ]>,
    ], "Pin select for chip select signal CSN.">,
    Register<"IO0", 0xc, 32, [
      Field<"PIN", 0, 5, ReadWrite, "Pin number">,
      Field<"PORT", 5, 1, ReadWrite, "Port number">,
      Field<"CONNECT", 31, 1, ReadWrite, "Connection", [
        Enum<"Disconnected", 1, "Disconnect">,
        Enum<"Connected", 0, "Connect">,
      ]>,
    ], "Pin select for serial data MOSI/IO0.">,
    Register<"IO1", 0x10, 32, [
      Field<"PIN", 0, 5, ReadWrite, "Pin number">,
      Field<"PORT", 5, 1, ReadWrite, "Port number">,
      Field<"CONNECT", 31, 1, ReadWrite, "Connection", [
        Enum<"Disconnected", 1, "Disconnect">,
        Enum<"Connected", 0, "Connect">,
      ]>,
    ], "Pin select for serial data MISO/IO1.">,
    Register<"IO2", 0x14, 32, [
      Field<"PIN", 0, 5, ReadWrite, "Pin number">,
      Field<"PORT", 5, 1, ReadWrite, "Port number">,
      Field<"CONNECT", 31, 1, ReadWrite, "Connection", [
        Enum<"Disconnected", 1, "Disconnect">,
        Enum<"Connected", 0, "Connect">,
      ]>,
    ], "Pin select for serial data IO2.">,
    Register<"IO3", 0x18, 32, [
      Field<"PIN", 0, 5, ReadWrite, "Pin number">,
      Field<"PORT", 5, 1, ReadWrite, "Port number">,
      Field<"CONNECT", 31, 1, ReadWrite, "Connection", [
        Enum<"Disconnected", 1, "Disconnect">,
        Enum<"Connected", 0, "Connect">,
      ]>,
    ], "Pin select for serial data IO3.">,
  ];
}

def QSPIPeripheral : PeripheralType<"QSPI", "External flash interface"> {
  let accessWidth = 32;
  let subgroups = [
    PeripheralSubgroup<"READ", 0x504, 1, QSPI_READPeripheral, 0>,
    PeripheralSubgroup<"WRITE", 0x510, 1, QSPI_WRITEPeripheral, 0>,
    PeripheralSubgroup<"ERASE", 0x51c, 1, QSPI_ERASEPeripheral, 0>,
    PeripheralSubgroup<"PSEL", 0x524, 1, QSPI_PSELPeripheral, 0>,
  ];
  let registers = [
    Register<"TASKS_ACTIVATE", 0x0, 32, [
      Field<"TASKS_ACTIVATE", 0, 1, Write, "Activate QSPI interface", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Activate QSPI interface">,
    Register<"TASKS_READSTART", 0x4, 32, [
      Field<"TASKS_READSTART", 0, 1, Write, "Start transfer from external flash memory to internal RAM", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Start transfer from external flash memory to internal RAM">,
    Register<"TASKS_WRITESTART", 0x8, 32, [
      Field<"TASKS_WRITESTART", 0, 1, Write, "Start transfer from internal RAM to external flash memory", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Start transfer from internal RAM to external flash memory">,
    Register<"TASKS_ERASESTART", 0xc, 32, [
      Field<"TASKS_ERASESTART", 0, 1, Write, "Start external flash memory erase operation", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Start external flash memory erase operation">,
    Register<"TASKS_DEACTIVATE", 0x10, 32, [
      Field<"TASKS_DEACTIVATE", 0, 1, Write, "Deactivate QSPI interface", [
        Enum<"Trigger", 1, "Trigger task">,
      ]>,
    ], "Deactivate QSPI interface">,
    Register<"EVENTS_READY", 0x100, 32, [
      Field<"EVENTS_READY", 0, 1, ReadWrite, "QSPI peripheral is ready. This event will be generated as a response to any QSPI task.", [
        Enum<"NotGenerated", 0, "Event not generated">,
        Enum<"Generated", 1, "Event generated">,
      ]>,
    ], "QSPI peripheral is ready. This event will be generated as a response to any QSPI task.">,
    Register<"INTEN", 0x300, 32, [
      Field<"READY", 0, 1, ReadWrite, "Enable or disable interrupt for event READY", [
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
    ], "Enable interrupt">,
    Register<"INTENCLR", 0x308, 32, [
      Field<"READY", 0, 1, ReadWriteOneToClear, "Write '1' to disable interrupt for event READY", [
        Enum<"Disabled", 0, "Read: Disabled">,
        Enum<"Enabled", 1, "Read: Enabled">,
        Enum<"Clear", 1, "Disable">,
      ]>,
    ], "Disable interrupt">,
    Register<"ENABLE", 0x500, 32, [
      Field<"ENABLE", 0, 1, ReadWrite, "Enable or disable QSPI", [
        Enum<"Disabled", 0, "Disable QSPI">,
        Enum<"Enabled", 1, "Enable QSPI">,
      ]>,
    ], "Enable QSPI peripheral and acquire the pins selected in PSELn registers">,
    Register<"XIPOFFSET", 0x540, 32, [
      Field<"XIPOFFSET", 0, 32, ReadWrite, "Address offset into the external memory for Execute in Place operation. Value must be a multiple of 4.">,
    ], "Address offset into the external memory for Execute in Place operation.">,
    Register<"IFCONFIG0", 0x544, 32, [
      Field<"READOC", 0, 3, ReadWrite, "Configure number of data lines and opcode used for reading.", [
        Enum<"FASTREAD", 0, "Single data line SPI. FAST_READ (opcode 0x0B).">,
        Enum<"READ2O", 1, "Dual data line SPI. READ2O (opcode 0x3B).">,
        Enum<"READ2IO", 2, "Dual data line SPI. READ2IO (opcode 0xBB).">,
        Enum<"READ4O", 3, "Quad data line SPI. READ4O (opcode 0x6B).">,
        Enum<"READ4IO", 4, "Quad data line SPI. READ4IO (opcode 0xEB).">,
      ]>,
      Field<"WRITEOC", 3, 3, ReadWrite, "Configure number of data lines and opcode used for writing.", [
        Enum<"PP", 0, "Single data line SPI. PP (opcode 0x02).">,
        Enum<"PP2O", 1, "Dual data line SPI. PP2O (opcode 0xA2).">,
        Enum<"PP4O", 2, "Quad data line SPI. PP4O (opcode 0x32).">,
        Enum<"PP4IO", 3, "Quad data line SPI. PP4IO (opcode 0x38).">,
      ]>,
      Field<"ADDRMODE", 6, 1, ReadWrite, "Addressing mode.", [
        Enum<"24BIT", 0, "24-bit addressing.">,
        Enum<"32BIT", 1, "32-bit addressing.">,
      ]>,
      Field<"DPMENABLE", 7, 1, ReadWrite, "Enable deep power-down mode (DPM) feature.", [
        Enum<"Disable", 0, "Disable DPM feature.">,
        Enum<"Enable", 1, "Enable DPM feature.">,
      ]>,
      Field<"PPSIZE", 12, 1, ReadWrite, "Page size for commands PP, PP2O, PP4O and PP4IO.", [
        Enum<"256Bytes", 0, "256 bytes.">,
        Enum<"512Bytes", 1, "512 bytes.">,
      ]>,
    ], "Interface configuration.">,
    Register<"IFCONFIG1", 0x600, 32, [
      Field<"SCKDELAY", 0, 8, ReadWrite, "Minimum amount of time that the CSN pin must stay high before it can go low again. Value is specified in number of 16 MHz periods (62.5 ns).">,
      Field<"DPMEN", 24, 1, ReadWrite, "Enter/exit deep power-down mode (DPM) for external flash memory.", [
        Enum<"Exit", 0, "Exit DPM.">,
        Enum<"Enter", 1, "Enter DPM.">,
      ]>,
      Field<"SPIMODE", 25, 1, ReadWrite, "Select SPI mode.", [
        Enum<"MODE0", 0, "Mode 0: Data are captured on the clock rising edge and data is output on a falling edge. Base level of clock is 0 (CPOL=0, CPHA=0).">,
        Enum<"MODE3", 1, "Mode 3: Data are captured on the clock falling edge and data is output on a rising edge. Base level of clock is 1 (CPOL=1, CPHA=1).">,
      ]>,
      Field<"SCKFREQ", 28, 4, ReadWrite, "SCK frequency is given as 32 MHz / (SCKFREQ + 1).">,
    ], "Interface configuration.">,
    Register<"STATUS", 0x604, 32, [
      Field<"DPM", 2, 1, Read, "Deep power-down mode (DPM) status of external flash.", [
        Enum<"Disabled", 0, "External flash is not in DPM.">,
        Enum<"Enabled", 1, "External flash is in DPM.">,
      ]>,
      Field<"READY", 3, 1, Read, "Ready status.", [
        Enum<"READY", 1, "QSPI peripheral is ready. It is allowed to trigger new tasks, writing custom instructions or enter/exit DPM.">,
        Enum<"BUSY", 0, "QSPI peripheral is busy. It is not allowed to trigger any new tasks, writing custom instructions or enter/exit DPM.">,
      ]>,
      Field<"SREG", 24, 8, Read, "Value of external flash device Status Register. When the external flash has two bytes status register this field includes the value of the low byte.">,
    ], "Status register.">,
    Register<"DPMDUR", 0x614, 32, [
      Field<"ENTER", 0, 16, ReadWrite, "Duration needed by external flash to enter DPM. Duration is given as ENTER * 256 * 62.5 ns.">,
      Field<"EXIT", 16, 16, ReadWrite, "Duration needed by external flash to exit DPM. Duration is given as EXIT * 256 * 62.5 ns.">,
    ], "Set the duration required to enter/exit deep power-down mode (DPM).">,
    Register<"ADDRCONF", 0x624, 32, [
      Field<"OPCODE", 0, 8, ReadWrite, "Opcode that enters the 32-bit addressing mode.">,
      Field<"BYTE0", 8, 8, ReadWrite, "Byte 0 following opcode.">,
      Field<"BYTE1", 16, 8, ReadWrite, "Byte 1 following byte 0.">,
      Field<"MODE", 24, 2, ReadWrite, "Extended addressing mode.", [
        Enum<"NoInstr", 0, "Do not send any instruction.">,
        Enum<"Opcode", 1, "Send opcode.">,
        Enum<"OpByte0", 2, "Send opcode, byte0.">,
        Enum<"All", 3, "Send opcode, byte0, byte1.">,
      ]>,
      Field<"WIPWAIT", 26, 1, ReadWrite, "Wait for write complete before sending command.", [
        Enum<"Disable", 0, "No wait.">,
        Enum<"Enable", 1, "Wait.">,
      ]>,
      Field<"WREN", 27, 1, ReadWrite, "Send WREN (write enable opcode 0x06) before instruction.", [
        Enum<"Disable", 0, "Do not send WREN.">,
        Enum<"Enable", 1, "Send WREN.">,
      ]>,
    ], "Extended address configuration.">,
    Register<"CINSTRCONF", 0x634, 32, [
      Field<"OPCODE", 0, 8, ReadWrite, "Opcode of Custom instruction.">,
      Field<"LENGTH", 8, 4, ReadWrite, "Length of custom instruction in number of bytes.", [
        Enum<"1B", 1, "Send opcode only.">,
        Enum<"2B", 2, "Send opcode, CINSTRDAT0.BYTE0.">,
        Enum<"3B", 3, "Send opcode, CINSTRDAT0.BYTE0 -&gt; CINSTRDAT0.BYTE1.">,
        Enum<"4B", 4, "Send opcode, CINSTRDAT0.BYTE0 -&gt; CINSTRDAT0.BYTE2.">,
        Enum<"5B", 5, "Send opcode, CINSTRDAT0.BYTE0 -&gt; CINSTRDAT0.BYTE3.">,
        Enum<"6B", 6, "Send opcode, CINSTRDAT0.BYTE0 -&gt; CINSTRDAT1.BYTE4.">,
        Enum<"7B", 7, "Send opcode, CINSTRDAT0.BYTE0 -&gt; CINSTRDAT1.BYTE5.">,
        Enum<"8B", 8, "Send opcode, CINSTRDAT0.BYTE0 -&gt; CINSTRDAT1.BYTE6.">,
        Enum<"9B", 9, "Send opcode, CINSTRDAT0.BYTE0 -&gt; CINSTRDAT1.BYTE7.">,
      ]>,
      Field<"LIO2", 12, 1, ReadWrite, "Level of the IO2 pin (if connected) during transmission of custom instruction.">,
      Field<"LIO3", 13, 1, ReadWrite, "Level of the IO3 pin (if connected) during transmission of custom instruction.">,
      Field<"WIPWAIT", 14, 1, ReadWrite, "Wait for write complete before sending command.", [
        Enum<"Disable", 0, "No wait.">,
        Enum<"Enable", 1, "Wait.">,
      ]>,
      Field<"WREN", 15, 1, ReadWrite, "Send WREN (write enable opcode 0x06) before instruction.", [
        Enum<"Disable", 0, "Do not send WREN.">,
        Enum<"Enable", 1, "Send WREN.">,
      ]>,
      Field<"LFEN", 16, 1, ReadWrite, "Enable long frame mode. When enabled, a custom instruction transaction has to be ended by writing the LFSTOP field.", [
        Enum<"Disable", 0, "Long frame mode disabled">,
        Enum<"Enable", 1, "Long frame mode enabled">,
      ]>,
      Field<"LFSTOP", 17, 1, ReadWrite, "Stop (finalize) long frame transaction", [
        Enum<"Stop", 1, "Stop">,
      ]>,
    ], "Custom instruction configuration register.">,
    Register<"CINSTRDAT0", 0x638, 32, [
      Field<"BYTE0", 0, 8, ReadWrite, "Data byte 0">,
      Field<"BYTE1", 8, 8, ReadWrite, "Data byte 1">,
      Field<"BYTE2", 16, 8, ReadWrite, "Data byte 2">,
      Field<"BYTE3", 24, 8, ReadWrite, "Data byte 3">,
    ], "Custom instruction data register 0.">,
    Register<"CINSTRDAT1", 0x63c, 32, [
      Field<"BYTE4", 0, 8, ReadWrite, "Data byte 4">,
      Field<"BYTE5", 8, 8, ReadWrite, "Data byte 5">,
      Field<"BYTE6", 16, 8, ReadWrite, "Data byte 6">,
      Field<"BYTE7", 24, 8, ReadWrite, "Data byte 7">,
    ], "Custom instruction data register 1.">,
    Register<"IFTIMING", 0x640, 32, [
      Field<"RXDELAY", 8, 3, ReadWrite, "Timing related to sampling of the input serial data. The value of RXDELAY specifies the number of 64 MHz cycles (15.625 ns) delay from the the rising edge of the SPI Clock (SCK) until the input serial data is sampled. As en example, if set to 0 the input serial data is sampled on the rising edge of SCK.">,
    ], "SPI interface timing.">,
  ];
}

class QSPIInstance<string Name, int Base> : PeripheralInstance<Name, Base, QSPIPeripheral>;
def QSPI : QSPIInstance<"QSPI", 0x40029000>;

#endif // _PERIPHERALS_QSPI_TD
