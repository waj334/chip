#ifndef _PERIPHERALS_ATSAMX5X_I2CM_TD
#define _PERIPHERALS_ATSAMX5X_I2CM_TD

include "base.td"

// Writes to the SyncedRegisters below are synchronized to the peripheral
// clock: SYNCBUSY reports the write in progress (datasheet "Write-Synchronized"
// property). Repeated and read-synchronized registers are not marked.
def I2CMPeripheral : PeripheralType<"I2CM", "Serial Communication Interface - I2C Master Mode"> {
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
      Field<"RUNSTDBY", 7, 1, ReadWrite, "Run in Standby">,
      Field<"PINOUT", 16, 1, ReadWrite, "Pin Usage">,
      Field<"SDAHOLD", 20, 2, ReadWrite, "SDA Hold Time", [
        Enum<"DISABLE", 0, "Disabled">,
        Enum<"V_75NS", 1, "50-100ns hold time">,
        Enum<"V_450NS", 2, "300-600ns hold time">,
        Enum<"V_600NS", 3, "400-800ns hold time">,
      ]>,
      Field<"MEXTTOEN", 22, 1, ReadWrite, "Master SCL Low Extend Timeout">,
      Field<"SEXTTOEN", 23, 1, ReadWrite, "Slave SCL Low Extend Timeout">,
      Field<"SPEED", 24, 2, ReadWrite, "Transfer Speed", [
        Enum<"STANDARD_AND_FAST_MODE", 0, "Standard Mode(Sm) Upto 100kHz and Fast Mode(Fm) Upto 400kHz">,
        Enum<"FASTPLUS_MODE", 1, "Fast-mode Plus Upto 1MHz">,
        Enum<"HIGH_SPEED_MODE", 2, "High-speed mode Upto 3.4MHz">,
      ]>,
      Field<"SCLSM", 27, 1, ReadWrite, "SCL Clock Stretch Mode">,
      Field<"INACTOUT", 28, 2, ReadWrite, "Inactive Time-Out", [
        Enum<"DISABLE", 0, "Disabled">,
        Enum<"V_55US", 1, "5-6 SCL Time-Out(50-60us)">,
        Enum<"V_105US", 2, "10-11 SCL Time-Out(100-110us)">,
        Enum<"V_205US", 3, "20-21 SCL Time-Out(200-210us)">,
      ]>,
      Field<"LOWTOUTEN", 30, 1, ReadWrite, "SCL Low Timeout Enable">,
    ], "I2CM Control A">,
    SyncedRegister<"CTRLB", 0x4, 32, WriteSync<"SYNCBUSY", "SYSOP", false>, [
      Field<"SMEN", 8, 1, ReadWrite, "Smart Mode Enable">,
      Field<"QCEN", 9, 1, ReadWrite, "Quick Command Enable">,
      Field<"CMD", 16, 2, ReadWrite, "Command">,
      Field<"ACKACT", 18, 1, ReadWrite, "Acknowledge Action">,
    ], "I2CM Control B">,
    Register<"CTRLC", 0x8, 32, [
      Field<"DATA32B", 24, 1, ReadWrite, "Data 32 Bit", [
        Enum<"DATA_TRANS_8BIT", 0, "Data transaction from/to DATA register are 8-bit">,
        Enum<"DATA_TRANS_32BIT", 1, "Data transaction from/to DATA register are 32-bit">,
      ]>,
    ], "I2CM Control C">,
    Register<"BAUD", 0xc, 32, [
      Field<"BAUD", 0, 8, ReadWrite, "Baud Rate Value">,
      Field<"BAUDLOW", 8, 8, ReadWrite, "Baud Rate Value Low">,
      Field<"HSBAUD", 16, 8, ReadWrite, "High Speed Baud Rate Value">,
      Field<"HSBAUDLOW", 24, 8, ReadWrite, "High Speed Baud Rate Value Low">,
    ], "I2CM Baud Rate">,
    Register<"INTENCLR", 0x14, 8, [
      Field<"MB", 0, 1, ReadWriteOneToClear, "Master On Bus Interrupt Disable">,
      Field<"SB", 1, 1, ReadWriteOneToClear, "Slave On Bus Interrupt Disable">,
      Field<"ERROR", 7, 1, ReadWriteOneToClear, "Combined Error Interrupt Disable">,
    ], "I2CM Interrupt Enable Clear">,
    Register<"INTENSET", 0x16, 8, [
      Field<"MB", 0, 1, ReadWriteOneToSet, "Master On Bus Interrupt Enable">,
      Field<"SB", 1, 1, ReadWriteOneToSet, "Slave On Bus Interrupt Enable">,
      Field<"ERROR", 7, 1, ReadWriteOneToSet, "Combined Error Interrupt Enable">,
    ], "I2CM Interrupt Enable Set">,
    Register<"INTFLAG", 0x18, 8, [
      Field<"MB", 0, 1, ReadWriteOneToClear, "Master On Bus Interrupt">,
      Field<"SB", 1, 1, ReadWriteOneToClear, "Slave On Bus Interrupt">,
      Field<"ERROR", 7, 1, ReadWriteOneToClear, "Combined Error Interrupt">,
    ], "I2CM Interrupt Flag Status and Clear">,
    SyncedRegister<"STATUS", 0x1a, 16, WriteSync<"SYNCBUSY", "SYSOP", false>, [
      Field<"BUSERR", 0, 1, ReadWriteOneToClear, "Bus Error">,
      Field<"ARBLOST", 1, 1, ReadWriteOneToClear, "Arbitration Lost">,
      Field<"RXNACK", 2, 1, Read, "Received Not Acknowledge">,
      Field<"BUSSTATE", 4, 2, ReadWrite, "Bus State">,
      Field<"LOWTOUT", 6, 1, ReadWriteOneToClear, "SCL Low Timeout">,
      Field<"CLKHOLD", 7, 1, Read, "Clock Hold">,
      Field<"MEXTTOUT", 8, 1, ReadWriteOneToClear, "Master SCL Low Extend Timeout">,
      Field<"SEXTTOUT", 9, 1, ReadWriteOneToClear, "Slave SCL Low Extend Timeout">,
      Field<"LENERR", 10, 1, ReadWriteOneToClear, "Length Error">,
    ], "I2CM Status">,
    Register<"SYNCBUSY", 0x1c, 32, [
      Field<"SWRST", 0, 1, ReadOnly, "Software Reset Synchronization Busy">,
      Field<"ENABLE", 1, 1, ReadOnly, "SERCOM Enable Synchronization Busy">,
      Field<"SYSOP", 2, 1, ReadOnly, "System Operation Synchronization Busy">,
      Field<"LENGTH", 4, 1, ReadOnly, "Length Synchronization Busy">,
    ], "I2CM Synchronization Busy">,
    SyncedRegister<"ADDR", 0x24, 32, WriteSync<"SYNCBUSY", "SYSOP", false>, [
      Field<"ADDR", 0, 11, ReadWrite, "Address Value">,
      Field<"LENEN", 13, 1, ReadWrite, "Length Enable">,
      Field<"HS", 14, 1, ReadWrite, "High Speed Mode">,
      Field<"TENBITEN", 15, 1, ReadWrite, "Ten Bit Addressing Enable">,
      Field<"LEN", 16, 8, ReadWrite, "Length">,
    ], "I2CM Address">,
    SyncedRegister<"DATA", 0x28, 8, WriteSync<"SYNCBUSY", "SYSOP", false>, [
      Field<"DATA", 0, 8, ReadWrite, "Data Value">,
    ], "I2CM Data">,
    Register<"DBGCTRL", 0x30, 8, [
      Field<"DBGSTOP", 0, 1, ReadWrite, "Debug Mode">,
    ], "I2CM Debug Control">,
  ];
}

def I2CM0 : PeripheralInstance<"I2CM0", 0x40003000, I2CMPeripheral>;
def I2CM1 : PeripheralInstance<"I2CM1", 0x40003400, I2CMPeripheral>;
def I2CM2 : PeripheralInstance<"I2CM2", 0x41012000, I2CMPeripheral>;
def I2CM3 : PeripheralInstance<"I2CM3", 0x41014000, I2CMPeripheral>;
def I2CM4 : PeripheralInstance<"I2CM4", 0x43000000, I2CMPeripheral>;
def I2CM5 : PeripheralInstance<"I2CM5", 0x43000400, I2CMPeripheral>;
def I2CM6 : PeripheralInstance<"I2CM6", 0x43000800, I2CMPeripheral>;
def I2CM7 : PeripheralInstance<"I2CM7", 0x43000c00, I2CMPeripheral>;
def I2CMGroup : PeripheralGroup<[ I2CM0, I2CM1, I2CM2, I2CM3, I2CM4, I2CM5, I2CM6, I2CM7 ]>;

#endif // _PERIPHERALS_ATSAMX5X_I2CM_TD
