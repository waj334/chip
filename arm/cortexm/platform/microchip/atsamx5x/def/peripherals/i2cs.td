#ifndef _PERIPHERALS_ATSAMX5X_I2CS_TD
#define _PERIPHERALS_ATSAMX5X_I2CS_TD

include "base.td"

// Writes to the SyncedRegisters below are synchronized to the peripheral
// clock: SYNCBUSY reports the write in progress (datasheet "Write-Synchronized"
// property). Repeated and read-synchronized registers are not marked.
def I2CSPeripheral : PeripheralType<"I2CS", "Serial Communication Interface - I2C Slave Mode"> {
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
      Field<"PINOUT", 16, 1, ReadWrite, "Pin Usage">,
      Field<"SDAHOLD", 20, 2, ReadWrite, "SDA Hold Time", [
        Enum<"DISABLE", 0, "Disabled">,
        Enum<"V_75NS", 1, "50-100ns hold time">,
        Enum<"V_450NS", 2, "300-600ns hold time">,
        Enum<"V_600NS", 3, "400-800ns hold time">,
      ]>,
      Field<"SEXTTOEN", 23, 1, ReadWrite, "Slave SCL Low Extend Timeout">,
      Field<"SPEED", 24, 2, ReadWrite, "Transfer Speed", [
        Enum<"STANDARD_AND_FAST_MODE", 0, "Standard Mode(Sm) Upto 100kHz and Fast Mode(Fm) Upto 400kHz">,
        Enum<"FASTPLUS_MODE", 1, "Fast-mode Plus Upto 1MHz">,
        Enum<"HIGH_SPEED_MODE", 2, "High-speed mode Upto 3.4MHz">,
      ]>,
      Field<"SCLSM", 27, 1, ReadWrite, "SCL Clock Stretch Mode">,
      Field<"LOWTOUTEN", 30, 1, ReadWrite, "SCL Low Timeout Enable">,
    ], "I2CS Control A">,
    Register<"CTRLB", 0x4, 32, [
      Field<"SMEN", 8, 1, ReadWrite, "Smart Mode Enable">,
      Field<"GCMD", 9, 1, ReadWrite, "PMBus Group Command">,
      Field<"AACKEN", 10, 1, ReadWrite, "Automatic Address Acknowledge">,
      Field<"AMODE", 14, 2, ReadWrite, "Address Mode">,
      Field<"CMD", 16, 2, ReadWrite, "Command">,
      Field<"ACKACT", 18, 1, ReadWrite, "Acknowledge Action">,
    ], "I2CS Control B">,
    Register<"CTRLC", 0x8, 32, [
      Field<"SDASETUP", 0, 4, ReadWrite, "SDA Setup Time">,
      Field<"DATA32B", 24, 1, ReadWrite, "Data 32 Bit", [
        Enum<"DATA_TRANS_8BIT", 0, "Data transaction from/to DATA register are 8-bit">,
        Enum<"DATA_TRANS_32BIT", 1, "Data transaction from/to DATA register are 32-bit">,
      ]>,
    ], "I2CS Control C">,
    Register<"INTENCLR", 0x14, 8, [
      Field<"PREC", 0, 1, ReadWriteOneToClear, "Stop Received Interrupt Disable">,
      Field<"AMATCH", 1, 1, ReadWriteOneToClear, "Address Match Interrupt Disable">,
      Field<"DRDY", 2, 1, ReadWriteOneToClear, "Data Interrupt Disable">,
      Field<"ERROR", 7, 1, ReadWriteOneToClear, "Combined Error Interrupt Disable">,
    ], "I2CS Interrupt Enable Clear">,
    Register<"INTENSET", 0x16, 8, [
      Field<"PREC", 0, 1, ReadWriteOneToSet, "Stop Received Interrupt Enable">,
      Field<"AMATCH", 1, 1, ReadWriteOneToSet, "Address Match Interrupt Enable">,
      Field<"DRDY", 2, 1, ReadWriteOneToSet, "Data Interrupt Enable">,
      Field<"ERROR", 7, 1, ReadWriteOneToSet, "Combined Error Interrupt Enable">,
    ], "I2CS Interrupt Enable Set">,
    Register<"INTFLAG", 0x18, 8, [
      Field<"PREC", 0, 1, ReadWriteOneToClear, "Stop Received Interrupt">,
      Field<"AMATCH", 1, 1, ReadWriteOneToClear, "Address Match Interrupt">,
      Field<"DRDY", 2, 1, ReadWriteOneToClear, "Data Interrupt">,
      Field<"ERROR", 7, 1, ReadWriteOneToClear, "Combined Error Interrupt">,
    ], "I2CS Interrupt Flag Status and Clear">,
    Register<"STATUS", 0x1a, 16, [
      Field<"BUSERR", 0, 1, ReadWriteOneToClear, "Bus Error">,
      Field<"COLL", 1, 1, ReadWriteOneToClear, "Transmit Collision">,
      Field<"RXNACK", 2, 1, Read, "Received Not Acknowledge">,
      Field<"DIR", 3, 1, Read, "Read/Write Direction">,
      Field<"SR", 4, 1, Read, "Repeated Start">,
      Field<"LOWTOUT", 6, 1, ReadWriteOneToClear, "SCL Low Timeout">,
      Field<"CLKHOLD", 7, 1, Read, "Clock Hold">,
      Field<"SEXTTOUT", 9, 1, ReadWriteOneToClear, "Slave SCL Low Extend Timeout">,
      Field<"HS", 10, 1, ReadWriteOneToClear, "High Speed">,
      Field<"LENERR", 11, 1, ReadWriteOneToClear, "Transaction Length Error">,
    ], "I2CS Status">,
    Register<"SYNCBUSY", 0x1c, 32, [
      Field<"SWRST", 0, 1, ReadOnly, "Software Reset Synchronization Busy">,
      Field<"ENABLE", 1, 1, ReadOnly, "SERCOM Enable Synchronization Busy">,
      Field<"LENGTH", 4, 1, ReadOnly, "Length Synchronization Busy">,
    ], "I2CS Synchronization Busy">,
    SyncedRegister<"LENGTH", 0x22, 16, WriteSync<"SYNCBUSY", "LENGTH", false>, [
      Field<"LEN", 0, 8, ReadWrite, "Data Length">,
      Field<"LENEN", 8, 1, ReadWrite, "Data Length Enable">,
    ], "I2CS Length">,
    Register<"ADDR", 0x24, 32, [
      Field<"GENCEN", 0, 1, ReadWrite, "General Call Address Enable">,
      Field<"ADDR", 1, 10, ReadWrite, "Address Value">,
      Field<"TENBITEN", 15, 1, ReadWrite, "Ten Bit Addressing Enable">,
      Field<"ADDRMASK", 17, 10, ReadWrite, "Address Mask">,
    ], "I2CS Address">,
    Register<"DATA", 0x28, 32, [
      Field<"DATA", 0, 32, ReadWrite, "Data Value">,
    ], "I2CS Data">,
  ];
}

def I2CS0 : PeripheralInstance<"I2CS0", 0x40003000, I2CSPeripheral>;
def I2CS1 : PeripheralInstance<"I2CS1", 0x40003400, I2CSPeripheral>;
def I2CS2 : PeripheralInstance<"I2CS2", 0x41012000, I2CSPeripheral>;
def I2CS3 : PeripheralInstance<"I2CS3", 0x41014000, I2CSPeripheral>;
def I2CS4 : PeripheralInstance<"I2CS4", 0x43000000, I2CSPeripheral>;
def I2CS5 : PeripheralInstance<"I2CS5", 0x43000400, I2CSPeripheral>;
def I2CS6 : PeripheralInstance<"I2CS6", 0x43000800, I2CSPeripheral>;
def I2CS7 : PeripheralInstance<"I2CS7", 0x43000c00, I2CSPeripheral>;
def I2CSGroup : PeripheralGroup<[ I2CS0, I2CS1, I2CS2, I2CS3, I2CS4, I2CS5, I2CS6, I2CS7 ]>;

#endif // _PERIPHERALS_ATSAMX5X_I2CS_TD
