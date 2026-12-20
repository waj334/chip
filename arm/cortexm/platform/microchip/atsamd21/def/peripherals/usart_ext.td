#ifndef _PERIPHERALS_ATSAMD21_USART_EXT_TD
#define _PERIPHERALS_ATSAMD21_USART_EXT_TD

include "base.td"

// Writes to the SyncedRegisters below are synchronized to the peripheral
// clock: SYNCBUSY reports the write in progress (datasheet "Write-Synchronized"
// property). Repeated and read-synchronized registers are not marked.
def USART_EXTPeripheral : PeripheralType<"USART_EXT", "Serial Communication Interface - USART EXTERNAL CLOCK Mode"> {
  let registers = [
    SyncedRegister<"CTRLA", 0x0, 32, WriteSync<"SYNCBUSY", "SWRST|ENABLE", false>, [
      Field<"SWRST", 0, 1, ReadWriteOneToSet, "Software Reset">,
      Field<"ENABLE", 1, 1, ReadWrite, "Enable">,
      Field<"MODE", 2, 3, ReadWrite, "Operating Mode", [
        Enum<"USART_EXT_CLK", 0, "USART with external clock">,
        Enum<"USART_INT_CLK", 1, "USART with internal clock">,
        Enum<"SPI_SLAVE", 2, "SPI in slave operation">,
        Enum<"SPI_MASTER", 3, "SPI in master operation">,
        Enum<"I2C_SLAVE", 4, "I2C slave operation">,
        Enum<"I2C_MASTER", 5, "I2C master operation">,
      ]>,
      Field<"RUNSTDBY", 7, 1, ReadWrite, "Run during Standby">,
      Field<"IBON", 8, 1, ReadWrite, "Immediate Buffer Overflow Notification">,
      Field<"SAMPR", 13, 3, ReadWrite, "Sample", [
        Enum<"V_16X_ARITHMETIC", 0, "16x over-sampling using arithmetic baudrate generation">,
        Enum<"V_16X_FRACTIONAL", 1, "16x over-sampling using fractional baudrate generation">,
        Enum<"V_8X_ARITHMETIC", 2, "8x over-sampling using arithmetic baudrate generation">,
        Enum<"V_8X_FRACTIONAL", 3, "8x over-sampling using fractional baudrate generation">,
        Enum<"V_3X_ARITHMETIC", 4, "3x over-sampling using arithmetic baudrate generation">,
      ]>,
      Field<"TXPO", 16, 2, ReadWrite, "Transmit Data Pinout", [
        Enum<"PAD0", 0, "PAD[0] = TxD; PAD[1] = XCK">,
        Enum<"PAD1", 1, "PAD[2] = TxD; PAD[3] = XCK">,
        Enum<"PAD2", 2, "PAD[0] = TxD; PAD[2] = RTS; PAD[3] = CTS">,
      ]>,
      Field<"RXPO", 20, 2, ReadWrite, "Receive Data Pinout", [
        Enum<"PAD0", 0, "SERCOM PAD[0] is used for data reception">,
        Enum<"PAD1", 1, "SERCOM PAD[1] is used for data reception">,
        Enum<"PAD2", 2, "SERCOM PAD[2] is used for data reception">,
        Enum<"PAD3", 3, "SERCOM PAD[3] is used for data reception">,
      ]>,
      Field<"SAMPA", 22, 2, ReadWrite, "Sample Adjustment", [
        Enum<"ADJ0", 0, "16x Over-sampling = 7-8-9; 8x Over-sampling = 3-4-5">,
        Enum<"ADJ1", 1, "16x Over-sampling = 9-10-11; 8x Over-sampling = 4-5-6">,
        Enum<"ADJ2", 2, "16x Over-sampling = 11-12-13; 8x Over-sampling = 5-6-7">,
        Enum<"ADJ3", 3, "16x Over-sampling = 13-14-15; 8x Over-sampling = 6-7-8">,
      ]>,
      Field<"FORM", 24, 4, ReadWrite, "Frame Format", [
        Enum<"USART_FRAME_NO_PARITY", 0, "USART frame">,
        Enum<"USART_FRAME_WITH_PARITY", 1, "USART frame with parity">,
        Enum<"USART_FRAME_AUTO_BAUD_NO_PARITY", 4, "Auto-baud - break detection and auto-baud">,
        Enum<"USART_FRAME_AUTO_BAUD_WITH_PARITY", 5, "Auto-baud - break detection and auto-baud with parity">,
      ]>,
      Field<"CMODE", 28, 1, ReadWrite, "Communication Mode", [
        Enum<"ASYNC", 0, "Asynchronous Communication">,
        Enum<"SYNC", 1, "Synchronous Communication">,
      ]>,
      Field<"CPOL", 29, 1, ReadWrite, "Clock Polarity", [
        Enum<"IDLE_LOW", 0, "TxD Change:- Rising XCK edge, RxD Sample:- Falling XCK edge">,
        Enum<"IDLE_HIGH", 1, "TxD Change:- Falling XCK edge, RxD Sample:- Rising XCK edge">,
      ]>,
      Field<"DORD", 30, 1, ReadWrite, "Data Order", [
        Enum<"MSB", 0, "MSB is transmitted first">,
        Enum<"LSB", 1, "LSB is transmitted first">,
      ]>,
    ], "USART_EXT Control A">,
    SyncedRegister<"CTRLB", 0x4, 32, WriteSync<"SYNCBUSY", "CTRLB", false>, [
      Field<"CHSIZE", 0, 3, ReadWrite, "Character Size", [
        Enum<"V_8_BIT", 0, "8 Bits">,
        Enum<"V_9_BIT", 1, "9 Bits">,
        Enum<"V_5_BIT", 5, "5 Bits">,
        Enum<"V_6_BIT", 6, "6 Bits">,
        Enum<"V_7_BIT", 7, "7 Bits">,
      ]>,
      Field<"SBMODE", 6, 1, ReadWrite, "Stop Bit Mode", [
        Enum<"V_1_BIT", 0, "One Stop Bit">,
        Enum<"V_2_BIT", 1, "Two Stop Bits">,
      ]>,
      Field<"COLDEN", 8, 1, ReadWrite, "Collision Detection Enable">,
      Field<"SFDE", 9, 1, ReadWrite, "Start of Frame Detection Enable">,
      Field<"ENC", 10, 1, ReadWrite, "Encoding Format">,
      Field<"PMODE", 13, 1, ReadWrite, "Parity Mode", [
        Enum<"EVEN", 0, "Even Parity">,
        Enum<"ODD", 1, "Odd Parity">,
      ]>,
      Field<"TXEN", 16, 1, ReadWrite, "Transmitter Enable">,
      Field<"RXEN", 17, 1, ReadWrite, "Receiver Enable">,
    ], "USART_EXT Control B">,
    Register<"BAUD", 0xc, 16, [
      Field<"FRAC_BAUD", 0, 13, ReadWrite, "Baud Rate Value">,
      Field<"FRACFP_BAUD", 0, 13, ReadWrite, "Baud Rate Value">,
      Field<"DEFAULT_BAUD", 0, 16, ReadWrite, "Baud Rate Value">,
      Field<"USARTFP_BAUD", 0, 16, ReadWrite, "Baud Rate Value">,
      Field<"FRAC_FP", 13, 3, ReadWrite, "Fractional Part">,
      Field<"FRACFP_FP", 13, 3, ReadWrite, "Fractional Part">,
    ], "USART_EXT Baud Rate">,
    Register<"RXPL", 0xe, 8, [
      Field<"RXPL", 0, 8, ReadWrite, "Receive Pulse Length">,
    ], "USART_EXT Receive Pulse Length">,
    Register<"INTENCLR", 0x14, 8, [
      Field<"DRE", 0, 1, ReadWriteOneToClear, "Data Register Empty Interrupt Disable">,
      Field<"TXC", 1, 1, ReadWriteOneToClear, "Transmit Complete Interrupt Disable">,
      Field<"RXC", 2, 1, ReadWriteOneToClear, "Receive Complete Interrupt Disable">,
      Field<"RXS", 3, 1, ReadWriteOneToClear, "Receive Start Interrupt Disable">,
      Field<"CTSIC", 4, 1, ReadWriteOneToClear, "Clear To Send Input Change Interrupt Disable">,
      Field<"RXBRK", 5, 1, ReadWriteOneToClear, "Break Received Interrupt Disable">,
      Field<"ERROR", 7, 1, ReadWriteOneToClear, "Combined Error Interrupt Disable">,
    ], "USART_EXT Interrupt Enable Clear">,
    Register<"INTENSET", 0x16, 8, [
      Field<"DRE", 0, 1, ReadWriteOneToSet, "Data Register Empty Interrupt Enable">,
      Field<"TXC", 1, 1, ReadWriteOneToSet, "Transmit Complete Interrupt Enable">,
      Field<"RXC", 2, 1, ReadWriteOneToSet, "Receive Complete Interrupt Enable">,
      Field<"RXS", 3, 1, ReadWriteOneToSet, "Receive Start Interrupt Enable">,
      Field<"CTSIC", 4, 1, ReadWriteOneToSet, "Clear To Send Input Change Interrupt Enable">,
      Field<"RXBRK", 5, 1, ReadWriteOneToSet, "Break Received Interrupt Enable">,
      Field<"ERROR", 7, 1, ReadWriteOneToSet, "Combined Error Interrupt Enable">,
    ], "USART_EXT Interrupt Enable Set">,
    Register<"INTFLAG", 0x18, 8, [
      Field<"DRE", 0, 1, ReadWriteOneToClear, "Data Register Empty Interrupt">,
      Field<"TXC", 1, 1, ReadWriteOneToClear, "Transmit Complete Interrupt">,
      Field<"RXC", 2, 1, ReadWriteOneToClear, "Receive Complete Interrupt">,
      Field<"RXS", 3, 1, ReadWriteOneToClear, "Receive Start Interrupt">,
      Field<"CTSIC", 4, 1, ReadWriteOneToClear, "Clear To Send Input Change Interrupt">,
      Field<"RXBRK", 5, 1, ReadWriteOneToClear, "Break Received Interrupt">,
      Field<"ERROR", 7, 1, ReadWriteOneToClear, "Combined Error Interrupt">,
    ], "USART_EXT Interrupt Flag Status and Clear">,
    Register<"STATUS", 0x1a, 16, [
      Field<"PERR", 0, 1, ReadWriteOneToClear, "Parity Error">,
      Field<"FERR", 1, 1, ReadWriteOneToClear, "Frame Error">,
      Field<"BUFOVF", 2, 1, ReadWriteOneToClear, "Buffer Overflow">,
      Field<"CTS", 3, 1, Read, "Clear To Send">,
      Field<"ISF", 4, 1, ReadWriteOneToClear, "Inconsistent Sync Field">,
      Field<"COLL", 5, 1, ReadWriteOneToClear, "Collision Detected">,
      Field<"TXE", 6, 1, Read, "Transmitter Empty">,
    ], "USART_EXT Status">,
    Register<"SYNCBUSY", 0x1c, 32, [
      Field<"SWRST", 0, 1, ReadOnly, "Software Reset Synchronization Busy">,
      Field<"ENABLE", 1, 1, ReadOnly, "SERCOM Enable Synchronization Busy">,
      Field<"CTRLB", 2, 1, ReadOnly, "CTRLB Synchronization Busy">,
    ], "USART_EXT Synchronization Busy">,
    Register<"DATA", 0x28, 16, [
      Field<"DATA", 0, 9, ReadWrite, "Data Value">,
    ], "USART_EXT Data">,
    Register<"DBGCTRL", 0x30, 8, [
      Field<"DBGSTOP", 0, 1, ReadWrite, "Debug Mode">,
    ], "USART_EXT Debug Control">,
  ];
}

def USART_EXT0 : PeripheralInstance<"USART_EXT0", 0x42000800, USART_EXTPeripheral>;
def USART_EXT1 : PeripheralInstance<"USART_EXT1", 0x42000c00, USART_EXTPeripheral>;
def USART_EXT2 : PeripheralInstance<"USART_EXT2", 0x42001000, USART_EXTPeripheral>;
def USART_EXT3 : PeripheralInstance<"USART_EXT3", 0x42001400, USART_EXTPeripheral>;
def USART_EXT4 : PeripheralInstance<"USART_EXT4", 0x42001800, USART_EXTPeripheral>;
def USART_EXT5 : PeripheralInstance<"USART_EXT5", 0x42001c00, USART_EXTPeripheral>;
def USART_EXTGroup : PeripheralGroup<[ USART_EXT0, USART_EXT1, USART_EXT2, USART_EXT3, USART_EXT4, USART_EXT5 ]>;

#endif // _PERIPHERALS_ATSAMD21_USART_EXT_TD
