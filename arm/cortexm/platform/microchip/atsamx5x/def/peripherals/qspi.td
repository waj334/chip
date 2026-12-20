#ifndef _PERIPHERALS_ATSAMX5X_QSPI_TD
#define _PERIPHERALS_ATSAMX5X_QSPI_TD

include "base.td"

def QSPIPeripheral : PeripheralType<"QSPI", "Quad SPI interface"> {
  let registers = [
    Register<"CTRLA", 0x0, 32, [
      Field<"SWRST", 0, 1, ReadWriteOneToSet, "Software Reset">,
      Field<"ENABLE", 1, 1, ReadWrite, "Enable">,
      Field<"LASTXFER", 24, 1, ReadWrite, "Last Transfer">,
    ], "Control A">,
    Register<"CTRLB", 0x4, 32, [
      Field<"MODE", 0, 1, ReadWrite, "Serial Memory Mode", [
        Enum<"SPI", 0, "SPI operating mode">,
        Enum<"MEMORY", 1, "Serial Memory operating mode">,
      ]>,
      Field<"LOOPEN", 1, 1, ReadWrite, "Local Loopback Enable">,
      Field<"WDRBT", 2, 1, ReadWrite, "Wait Data Read Before Transfer">,
      Field<"SMEMREG", 3, 1, ReadWrite, "Serial Memory reg">,
      Field<"CSMODE", 4, 2, ReadWrite, "Chip Select Mode", [
        Enum<"NORELOAD", 0, "The chip select is deasserted if TD has not been reloaded before the end of the current transfer.">,
        Enum<"LASTXFER", 1, "The chip select is deasserted when the bit LASTXFER is written at 1 and the character written in TD has been transferred.">,
        Enum<"SYSTEMATICALLY", 2, "The chip select is deasserted systematically after each transfer.">,
      ]>,
      Field<"DATALEN", 8, 4, ReadWrite, "Data Length", [
        Enum<"V_8BITS", 0, "8-bits transfer">,
        Enum<"V_9BITS", 1, "9 bits transfer">,
        Enum<"V_10BITS", 2, "10-bits transfer">,
        Enum<"V_11BITS", 3, "11-bits transfer">,
        Enum<"V_12BITS", 4, "12-bits transfer">,
        Enum<"V_13BITS", 5, "13-bits transfer">,
        Enum<"V_14BITS", 6, "14-bits transfer">,
        Enum<"V_15BITS", 7, "15-bits transfer">,
        Enum<"V_16BITS", 8, "16-bits transfer">,
      ]>,
      Field<"DLYBCT", 16, 8, ReadWrite, "Delay Between Consecutive Transfers">,
      Field<"DLYCS", 24, 8, ReadWrite, "Minimum Inactive CS Delay">,
    ], "Control B">,
    Register<"BAUD", 0x8, 32, [
      Field<"CPOL", 0, 1, ReadWrite, "Clock Polarity">,
      Field<"CPHA", 1, 1, ReadWrite, "Clock Phase">,
      Field<"BAUD", 8, 8, ReadWrite, "Serial Clock Baud Rate">,
      Field<"DLYBS", 16, 8, ReadWrite, "Delay Before SCK">,
    ], "Baud Rate">,
    Register<"RXDATA", 0xc, 32, [
      Field<"DATA", 0, 16, ReadOnly, "Receive Data">,
    ], "Receive Data">,
    Register<"TXDATA", 0x10, 32, [
      Field<"DATA", 0, 16, WriteOnly, "Transmit Data">,
    ], "Transmit Data">,
    Register<"INTENCLR", 0x14, 32, [
      Field<"RXC", 0, 1, ReadWriteOneToClear, "Receive Data Register Full Interrupt Disable">,
      Field<"DRE", 1, 1, ReadWriteOneToClear, "Transmit Data Register Empty Interrupt Disable">,
      Field<"TXC", 2, 1, ReadWriteOneToClear, "Transmission Complete Interrupt Disable">,
      Field<"ERROR", 3, 1, ReadWriteOneToClear, "Overrun Error Interrupt Disable">,
      Field<"CSRISE", 8, 1, ReadWriteOneToClear, "Chip Select Rise Interrupt Disable">,
      Field<"INSTREND", 10, 1, ReadWriteOneToClear, "Instruction End Interrupt Disable">,
    ], "Interrupt Enable Clear">,
    Register<"INTENSET", 0x18, 32, [
      Field<"RXC", 0, 1, ReadWriteOneToSet, "Receive Data Register Full Interrupt Enable">,
      Field<"DRE", 1, 1, ReadWriteOneToSet, "Transmit Data Register Empty Interrupt Enable">,
      Field<"TXC", 2, 1, ReadWriteOneToSet, "Transmission Complete Interrupt Enable">,
      Field<"ERROR", 3, 1, ReadWriteOneToSet, "Overrun Error Interrupt Enable">,
      Field<"CSRISE", 8, 1, ReadWriteOneToSet, "Chip Select Rise Interrupt Enable">,
      Field<"INSTREND", 10, 1, ReadWriteOneToSet, "Instruction End Interrupt Enable">,
    ], "Interrupt Enable Set">,
    Register<"INTFLAG", 0x1c, 32, [
      Field<"RXC", 0, 1, ReadWriteOneToClear, "Receive Data Register Full">,
      Field<"DRE", 1, 1, ReadWriteOneToClear, "Transmit Data Register Empty">,
      Field<"TXC", 2, 1, ReadWriteOneToClear, "Transmission Complete">,
      Field<"ERROR", 3, 1, ReadWriteOneToClear, "Overrun Error">,
      Field<"CSRISE", 8, 1, ReadWriteOneToClear, "Chip Select Rise">,
      Field<"INSTREND", 10, 1, ReadWriteOneToClear, "Instruction End">,
    ], "Interrupt Flag Status and Clear">,
    Register<"STATUS", 0x20, 32, [
      Field<"ENABLE", 1, 1, ReadOnly, "Enable">,
      Field<"CSSTATUS", 9, 1, ReadOnly, "Chip Select">,
    ], "Status Register">,
    Register<"INSTRADDR", 0x30, 32, [
      Field<"ADDR", 0, 32, ReadWrite, "Instruction Address">,
    ], "Instruction Address">,
    Register<"INSTRCTRL", 0x34, 32, [
      Field<"INSTR", 0, 8, ReadWrite, "Instruction Code">,
      Field<"OPTCODE", 16, 8, ReadWrite, "Option Code">,
    ], "Instruction Code">,
    Register<"INSTRFRAME", 0x38, 32, [
      Field<"WIDTH", 0, 3, ReadWrite, "Instruction Code, Address, Option Code and Data Width", [
        Enum<"SINGLE_BIT_SPI", 0, "Instruction: Single-bit SPI / Address-Option: Single-bit SPI / Data: Single-bit SPI">,
        Enum<"DUAL_OUTPUT", 1, "Instruction: Single-bit SPI / Address-Option: Single-bit SPI / Data: Dual SPI">,
        Enum<"QUAD_OUTPUT", 2, "Instruction: Single-bit SPI / Address-Option: Single-bit SPI / Data: Quad SPI">,
        Enum<"DUAL_IO", 3, "Instruction: Single-bit SPI / Address-Option: Dual SPI / Data: Dual SPI">,
        Enum<"QUAD_IO", 4, "Instruction: Single-bit SPI / Address-Option: Quad SPI / Data: Quad SPI">,
        Enum<"DUAL_CMD", 5, "Instruction: Dual SPI / Address-Option: Dual SPI / Data: Dual SPI">,
        Enum<"QUAD_CMD", 6, "Instruction: Quad SPI / Address-Option: Quad SPI / Data: Quad SPI">,
      ]>,
      Field<"INSTREN", 4, 1, ReadWrite, "Instruction Enable">,
      Field<"ADDREN", 5, 1, ReadWrite, "Address Enable">,
      Field<"OPTCODEEN", 6, 1, ReadWrite, "Option Enable">,
      Field<"DATAEN", 7, 1, ReadWrite, "Data Enable">,
      Field<"OPTCODELEN", 8, 2, ReadWrite, "Option Code Length", [
        Enum<"V_1BIT", 0, "1-bit length option code">,
        Enum<"V_2BITS", 1, "2-bits length option code">,
        Enum<"V_4BITS", 2, "4-bits length option code">,
        Enum<"V_8BITS", 3, "8-bits length option code">,
      ]>,
      Field<"ADDRLEN", 10, 1, ReadWrite, "Address Length", [
        Enum<"V_24BITS", 0, "24-bits address length">,
        Enum<"V_32BITS", 1, "32-bits address length">,
      ]>,
      Field<"TFRTYPE", 12, 2, ReadWrite, "Data Transfer Type", [
        Enum<"READ", 0, "Read transfer from the serial memory.Scrambling is not performed.Read at random location (fetch) in the serial flash memory is not possible.">,
        Enum<"READMEMORY", 1, "Read data transfer from the serial memory.If enabled, scrambling is performed.Read at random location (fetch) in the serial flash memory is possible.">,
        Enum<"WRITE", 2, "Write transfer into the serial memory.Scrambling is not performed.">,
        Enum<"WRITEMEMORY", 3, "Write data transfer into the serial memory.If enabled, scrambling is performed.">,
      ]>,
      Field<"CRMODE", 14, 1, ReadWrite, "Continuous Read Mode">,
      Field<"DDREN", 15, 1, ReadWrite, "Double Data Rate Enable">,
      Field<"DUMMYLEN", 16, 5, ReadWrite, "Dummy Cycles Length">,
    ], "Instruction Frame">,
    Register<"SCRAMBCTRL", 0x40, 32, [
      Field<"ENABLE", 0, 1, ReadWrite, "Scrambling/Unscrambling Enable">,
      Field<"RANDOMDIS", 1, 1, ReadWrite, "Scrambling/Unscrambling Random Value Disable">,
    ], "Scrambling Mode">,
    Register<"SCRAMBKEY", 0x44, 32, [
      Field<"KEY", 0, 32, WriteOnly, "Scrambling User Key">,
    ], "Scrambling Key">,
  ];
}

def QSPI : PeripheralInstance<"QSPI", 0x42003400, QSPIPeripheral>;

#endif // _PERIPHERALS_ATSAMX5X_QSPI_TD
