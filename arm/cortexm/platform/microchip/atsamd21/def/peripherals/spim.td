#ifndef _PERIPHERALS_ATSAMD21_SPIM_TD
#define _PERIPHERALS_ATSAMD21_SPIM_TD

include "base.td"

// Writes to the SyncedRegisters below are synchronized to the peripheral
// clock: SYNCBUSY reports the write in progress (datasheet "Write-Synchronized"
// property). Repeated and read-synchronized registers are not marked.
def SPIMPeripheral : PeripheralType<"SPIM", "Serial Communication Interface - SPI Master Mode"> {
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
      Field<"DOPO", 16, 2, ReadWrite, "Data Out Pinout", [
        Enum<"PAD0", 0, "DO on PAD[0], SCK on PAD[1] and SS on PAD[2]">,
        Enum<"PAD1", 1, "DO on PAD[2], SCK on PAD[3] and SS on PAD[1]">,
        Enum<"PAD2", 2, "DO on PAD[3], SCK on PAD[1] and SS on PAD[2]">,
        Enum<"PAD3", 3, "DO on PAD[0], SCK on PAD[3] and SS on PAD[1]">,
      ]>,
      Field<"DIPO", 20, 2, ReadWrite, "Data In Pinout", [
        Enum<"PAD0", 0, "SERCOM PAD[0]">,
        Enum<"PAD1", 1, "SERCOM PAD[1]">,
        Enum<"PAD2", 2, "SERCOM PAD[2]">,
        Enum<"PAD3", 3, "SERCOM PAD[3]">,
      ]>,
      Field<"FORM", 24, 4, ReadWrite, "Frame Format", [
        Enum<"SPI_FRAME", 0, "SPI Frame">,
        Enum<"SPI_FRAME_WITH_ADDR", 2, "SPI Frame with Addr">,
      ]>,
      Field<"CPHA", 28, 1, ReadWrite, "Clock Phase", [
        Enum<"LEADING_EDGE", 0, "The data is sampled on a leading SCK edge and changed on a trailing SCK edge">,
        Enum<"TRAILING_EDGE", 1, "The data is sampled on a trailing SCK edge and changed on a leading SCK edge">,
      ]>,
      Field<"CPOL", 29, 1, ReadWrite, "Clock Polarity", [
        Enum<"IDLE_LOW", 0, "SCK is low when idle">,
        Enum<"IDLE_HIGH", 1, "SCK is high when idle">,
      ]>,
      Field<"DORD", 30, 1, ReadWrite, "Data Order", [
        Enum<"MSB", 0, "MSB is transferred first">,
        Enum<"LSB", 1, "LSB is transferred first">,
      ]>,
    ], "SPIM Control A">,
    SyncedRegister<"CTRLB", 0x4, 32, WriteSync<"SYNCBUSY", "CTRLB", false>, [
      Field<"CHSIZE", 0, 3, ReadWrite, "Character Size", [
        Enum<"V_8_BIT", 0, "8 bits">,
        Enum<"V_9_BIT", 1, "9 bits">,
      ]>,
      Field<"PLOADEN", 6, 1, ReadWrite, "Data Preload Enable">,
      Field<"SSDE", 9, 1, ReadWrite, "Slave Select Low Detect Enable">,
      Field<"MSSEN", 13, 1, ReadWrite, "Master Slave Select Enable">,
      Field<"AMODE", 14, 2, ReadWrite, "Address Mode", [
        Enum<"MASK", 0, "SPI Address mask">,
        Enum<"V_2_ADDRESSES", 1, "Two unique Addressess">,
        Enum<"RANGE", 2, "Address Range">,
      ]>,
      Field<"RXEN", 17, 1, ReadWrite, "Receiver Enable">,
    ], "SPIM Control B">,
    Register<"BAUD", 0xc, 8, [
      Field<"BAUD", 0, 8, ReadWrite, "Baud Rate Value">,
    ], "SPIM Baud Rate">,
    Register<"INTENCLR", 0x14, 8, [
      Field<"DRE", 0, 1, ReadWriteOneToClear, "Data Register Empty Interrupt Disable">,
      Field<"TXC", 1, 1, ReadWriteOneToClear, "Transmit Complete Interrupt Disable">,
      Field<"RXC", 2, 1, ReadWriteOneToClear, "Receive Complete Interrupt Disable">,
      Field<"SSL", 3, 1, ReadWriteOneToClear, "Slave Select Low Interrupt Disable">,
      Field<"ERROR", 7, 1, ReadWriteOneToClear, "Combined Error Interrupt Disable">,
    ], "SPIM Interrupt Enable Clear">,
    Register<"INTENSET", 0x16, 8, [
      Field<"DRE", 0, 1, ReadWriteOneToSet, "Data Register Empty Interrupt Enable">,
      Field<"TXC", 1, 1, ReadWriteOneToSet, "Transmit Complete Interrupt Enable">,
      Field<"RXC", 2, 1, ReadWriteOneToSet, "Receive Complete Interrupt Enable">,
      Field<"SSL", 3, 1, ReadWriteOneToSet, "Slave Select Low Interrupt Enable">,
      Field<"ERROR", 7, 1, ReadWriteOneToSet, "Combined Error Interrupt Enable">,
    ], "SPIM Interrupt Enable Set">,
    Register<"INTFLAG", 0x18, 8, [
      Field<"DRE", 0, 1, ReadWriteOneToClear, "Data Register Empty Interrupt">,
      Field<"TXC", 1, 1, ReadWriteOneToClear, "Transmit Complete Interrupt">,
      Field<"RXC", 2, 1, ReadWriteOneToClear, "Receive Complete Interrupt">,
      Field<"SSL", 3, 1, ReadWriteOneToClear, "Slave Select Low Interrupt Flag">,
      Field<"ERROR", 7, 1, ReadWriteOneToClear, "Combined Error Interrupt">,
    ], "SPIM Interrupt Flag Status and Clear">,
    Register<"STATUS", 0x1a, 16, [
      Field<"BUFOVF", 2, 1, ReadWriteOneToClear, "Buffer Overflow">,
    ], "SPIM Status">,
    Register<"SYNCBUSY", 0x1c, 32, [
      Field<"SWRST", 0, 1, ReadOnly, "Software Reset Synchronization Busy">,
      Field<"ENABLE", 1, 1, ReadOnly, "SERCOM Enable Synchronization Busy">,
      Field<"CTRLB", 2, 1, ReadOnly, "CTRLB Synchronization Busy">,
    ], "SPIM Synchronization Busy">,
    Register<"ADDR", 0x24, 32, [
      Field<"ADDR", 0, 8, ReadWrite, "Address Value">,
      Field<"ADDRMASK", 16, 8, ReadWrite, "Address Mask">,
    ], "SPIM Address">,
    Register<"DATA", 0x28, 32, [
      Field<"DATA", 0, 9, ReadWrite, "Data Value">,
    ], "SPIM Data">,
    Register<"DBGCTRL", 0x30, 8, [
      Field<"DBGSTOP", 0, 1, ReadWrite, "Debug Mode">,
    ], "SPIM Debug Control">,
  ];
}

def SPIM0 : PeripheralInstance<"SPIM0", 0x42000800, SPIMPeripheral>;
def SPIM1 : PeripheralInstance<"SPIM1", 0x42000c00, SPIMPeripheral>;
def SPIM2 : PeripheralInstance<"SPIM2", 0x42001000, SPIMPeripheral>;
def SPIM3 : PeripheralInstance<"SPIM3", 0x42001400, SPIMPeripheral>;
def SPIM4 : PeripheralInstance<"SPIM4", 0x42001800, SPIMPeripheral>;
def SPIM5 : PeripheralInstance<"SPIM5", 0x42001c00, SPIMPeripheral>;
def SPIMGroup : PeripheralGroup<[ SPIM0, SPIM1, SPIM2, SPIM3, SPIM4, SPIM5 ]>;

#endif // _PERIPHERALS_ATSAMD21_SPIM_TD
