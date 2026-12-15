#ifndef _PERIPHERALS_RTC_I2C_TD
#define _PERIPHERALS_RTC_I2C_TD

include "base.td"

def RTC_I2CPeripheral : PeripheralType<"RTC_I2C", "Low-power I2C (Inter-Integrated Circuit) Controller"> {
  let accessWidth = 32;
  let registers = [
    Register<"SCL_LOW", 0x0, 32, [
      Field<"PERIOD", 0, 20, ReadWrite, "This register is used to configure how many clock cycles SCL remains low.">,
    ], "Configure the low level width of SCL">,
    Register<"CTRL", 0x4, 32, [
      Field<"SDA_FORCE_OUT", 0, 1, ReadWrite, "SDA output mode. 0: open drain. 1: push pull.">,
      Field<"SCL_FORCE_OUT", 1, 1, ReadWrite, "SCL output mode. 0: open drain. 1: push pull.">,
      Field<"MS_MODE", 2, 1, ReadWrite, "Set this bit to configure RTC I²C as a master.">,
      Field<"TRANS_START", 3, 1, ReadWrite, "Set this bit to 1, RTC I2C starts sending data.">,
      Field<"TX_LSB_FIRST", 4, 1, ReadWrite, "This bit is used to control the sending mode. 0: send data from the most significant bit. 1: send data from the least significant bit.">,
      Field<"RX_LSB_FIRST", 5, 1, ReadWrite, "This bit is used to control the storage mode for received data. 0: receive data from the most significant bit. 1: receive data from the least significant bit.">,
      Field<"CLK_GATE_EN", 29, 1, ReadWrite, "RTC I²C controller clock gate.">,
      Field<"RESET", 30, 1, ReadWrite, "RTC I²C software reset.">,
      Field<"CLK_EN", 31, 1, ReadWrite, "rtc i2c reg clk gating">,
    ], "Transmission setting">,
    Register<"STATUS", 0x8, 32, [
      Field<"ACK_REC", 0, 1, Read, "The received ACK value. 0: ACK. 1: NACK.">,
      Field<"SLAVE_RW", 1, 1, Read, "0: master writes to slave. 1: master reads from slave.">,
      Field<"ARB_LOST", 2, 1, Read, "When the RTC I2C loses control of SCL line, the register changes to 1.">,
      Field<"BUS_BUSY", 3, 1, Read, "0: RTC I2C bus is in idle state. 1: RTC I2C bus is busy transferring data.">,
      Field<"SLAVE_ADDRESSED", 4, 1, Read, "When the address sent by the master matches the address of the slave, then this bit will be set.">,
      Field<"BYTE_TRANS", 5, 1, Read, "This field changes to 1 when one byte is transferred.">,
      Field<"OP_CNT", 6, 2, Read, "Indicate which operation is working.">,
      Field<"SHIFT", 16, 8, Read, "shifter content">,
      Field<"SCL_MAIN_STATE_LAST", 24, 3, Read, "i2c last main status">,
      Field<"SCL_STATE_LAST", 28, 3, Read, "scl last status">,
    ], "RTC I2C status">,
    Register<"TO", 0xc, 32, [
      Field<"TIME_OUT", 0, 20, ReadWrite, "Timeout threshold">,
    ], "Configure RTC I2C timeout">,
    Register<"SLAVE_ADDR", 0x10, 32, [
      Field<"SLAVE_ADDR", 0, 15, ReadWrite, "slave address">,
      Field<"ADDR_10BIT_EN", 31, 1, ReadWrite, "This field is used to enable the slave 10-bit addressing mode.">,
    ], "Configure slave address">,
    Register<"SCL_HIGH", 0x14, 32, [
      Field<"PERIOD", 0, 20, ReadWrite, "This register is used to configure how many cycles SCL remains high.">,
    ], "Configure the high level width of SCL">,
    Register<"SDA_DUTY", 0x18, 32, [
      Field<"NUM", 0, 20, ReadWrite, "The number of clock cycles between the SDA switch and the falling edge of SCL.">,
    ], "Configure the SDA hold time after a negative SCL edge">,
    Register<"SCL_START_PERIOD", 0x1c, 32, [
      Field<"SCL_START_PERIOD", 0, 20, ReadWrite, "Number of clock cycles to wait after generating a start condition.">,
    ], "Configure the delay between the SDA and SCL negative edge for a start condition">,
    Register<"SCL_STOP_PERIOD", 0x20, 32, [
      Field<"SCL_STOP_PERIOD", 0, 20, ReadWrite, "Number of clock cycles to wait before generating a stop condition.">,
    ], "Configure the delay between SDA and SCL positive edge for a stop condition">,
    Register<"INT_CLR", 0x24, 32, [
      Field<"SLAVE_TRAN_COMP_INT_CLR", 0, 1, Write, "RTC_I2C_SLAVE_TRAN_COMP_INT interrupt clear bit">,
      Field<"ARBITRATION_LOST_INT_CLR", 1, 1, Write, "RTC_I2C_ARBITRATION_LOST_INT interrupt clear bit">,
      Field<"MASTER_TRAN_COMP_INT_CLR", 2, 1, Write, "RTC_I2C_MASTER_TRAN_COMP_INT interrupt clear bit">,
      Field<"TRANS_COMPLETE_INT_CLR", 3, 1, Write, "RTC_I2C_TRANS_COMPLETE_INT interrupt clear bit">,
      Field<"TIME_OUT_INT_CLR", 4, 1, Write, "RTC_I2C_TIME_OUT_INT interrupt clear bit">,
      Field<"ACK_ERR_INT_CLR", 5, 1, Write, "RTC_I2C_ACK_ERR_INT interrupt clear bit">,
      Field<"RX_DATA_INT_CLR", 6, 1, Write, "RTC_I2C_RX_DATA_INT interrupt clear bit">,
      Field<"TX_DATA_INT_CLR", 7, 1, Write, "RTC_I2C_TX_DATA_INT interrupt clear bit">,
      Field<"DETECT_START_INT_CLR", 8, 1, Write, "RTC_I2C_DETECT_START_INT interrupt clear bit">,
    ], "Clear RTC I2C interrupt">,
    Register<"INT_RAW", 0x28, 32, [
      Field<"SLAVE_TRAN_COMP_INT_RAW", 0, 1, Read, "RTC_I2C_SLAVE_TRAN_COMP_INT interrupt raw bit">,
      Field<"ARBITRATION_LOST_INT_RAW", 1, 1, Read, "RTC_I2C_ARBITRATION_LOST_INT interrupt raw bit">,
      Field<"MASTER_TRAN_COMP_INT_RAW", 2, 1, Read, "RTC_I2C_MASTER_TRAN_COMP_INT interrupt raw bit">,
      Field<"TRANS_COMPLETE_INT_RAW", 3, 1, Read, "RTC_I2C_TRANS_COMPLETE_INT interrupt raw bit">,
      Field<"TIME_OUT_INT_RAW", 4, 1, Read, "RTC_I2C_TIME_OUT_INT interrupt raw bit">,
      Field<"ACK_ERR_INT_RAW", 5, 1, Read, "RTC_I2C_ACK_ERR_INT interrupt raw bit">,
      Field<"RX_DATA_INT_RAW", 6, 1, Read, "RTC_I2C_RX_DATA_INT interrupt raw bit">,
      Field<"TX_DATA_INT_RAW", 7, 1, Read, "RTC_I2C_TX_DATA_INT interrupt raw bit">,
      Field<"DETECT_START_INT_RAW", 8, 1, Read, "RTC_I2C_DETECT_START_INT interrupt raw bit">,
    ], "RTC I2C raw interrupt">,
    Register<"INT_ST", 0x2c, 32, [
      Field<"SLAVE_TRAN_COMP_INT_ST", 0, 1, Read, "RTC_I2C_SLAVE_TRAN_COMP_INT interrupt status bit">,
      Field<"ARBITRATION_LOST_INT_ST", 1, 1, Read, "RTC_I2C_ARBITRATION_LOST_INT interrupt status bit">,
      Field<"MASTER_TRAN_COMP_INT_ST", 2, 1, Read, "RTC_I2C_MASTER_TRAN_COMP_INT interrupt status bit">,
      Field<"TRANS_COMPLETE_INT_ST", 3, 1, Read, "RTC_I2C_TRANS_COMPLETE_INT interrupt status bit">,
      Field<"TIME_OUT_INT_ST", 4, 1, Read, "RTC_I2C_TIME_OUT_INT interrupt status bit">,
      Field<"ACK_ERR_INT_ST", 5, 1, Read, "RTC_I2C_ACK_ERR_INT interrupt status bit">,
      Field<"RX_DATA_INT_ST", 6, 1, Read, "RTC_I2C_RX_DATA_INT interrupt status bit">,
      Field<"TX_DATA_INT_ST", 7, 1, Read, "RTC_I2C_TX_DATA_INT interrupt status bit">,
      Field<"DETECT_START_INT_ST", 8, 1, Read, "RTC_I2C_DETECT_START_INT interrupt status bit">,
    ], "RTC I2C interrupt status">,
    Register<"INT_ENA", 0x30, 32, [
      Field<"SLAVE_TRAN_COMP_INT_ENA", 0, 1, ReadWrite, "RTC_I2C_SLAVE_TRAN_COMP_INT interrupt enable bit">,
      Field<"ARBITRATION_LOST_INT_ENA", 1, 1, ReadWrite, "RTC_I2C_ARBITRATION_LOST_INT interrupt enable bit">,
      Field<"MASTER_TRAN_COMP_INT_ENA", 2, 1, ReadWrite, "RTC_I2C_MASTER_TRAN_COMP_INT interrupt enable bit">,
      Field<"TRANS_COMPLETE_INT_ENA", 3, 1, ReadWrite, "RTC_I2C_TRANS_COMPLETE_INT interrupt enable bit">,
      Field<"TIME_OUT_INT_ENA", 4, 1, ReadWrite, "RTC_I2C_TIME_OUT_INT interrupt enable bit">,
      Field<"ACK_ERR_INT_ENA", 5, 1, ReadWrite, "RTC_I2C_ACK_ERR_INT interrupt enable bit">,
      Field<"RX_DATA_INT_ENA", 6, 1, ReadWrite, "RTC_I2C_RX_DATA_INT interrupt enable bit">,
      Field<"TX_DATA_INT_ENA", 7, 1, ReadWrite, "RTC_I2C_TX_DATA_INT interrupt enable bit">,
      Field<"DETECT_START_INT_ENA", 8, 1, ReadWrite, "RTC_I2C_DETECT_START_INT interrupt enable bit">,
    ], "Enable RTC I2C interrupt">,
    Register<"DATA", 0x34, 32, [
      Field<"RDATA", 0, 8, Read, "Data received">,
      Field<"SLAVE_TX_DATA", 8, 8, ReadWrite, "The data sent by slave">,
      Field<"DONE", 31, 1, Read, "RTC I2C transmission is done.">,
    ], "RTC I2C read data">,
    RepeatingRegister<"CMD", 16, 0x38, 32, [
      Field<"COMMAND", 0, 14, ReadWrite, "Content of command 0. For more information, please refer to the register I2C_COMD0_REG in Chapter I²C Controller">,
      Field<"COMMAND_DONE", 31, 1, Read, "When command 0 is done, this bit changes to 1.">,
    ], "RTC I2C Command %s">,
    Register<"DATE", 0xfc, 32, [
      Field<"DATE", 0, 28, ReadWrite, "Version control register">,
    ], "Version control register">,
  ];
}

class RTC_I2CInstance<string Name, int Base> : PeripheralInstance<Name, Base, RTC_I2CPeripheral>;
def RTC_I2C : RTC_I2CInstance<"RTC_I2C", 0x3f408c00>;

#endif // _PERIPHERALS_RTC_I2C_TD
