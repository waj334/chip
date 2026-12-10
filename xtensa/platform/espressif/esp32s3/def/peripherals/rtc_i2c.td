#ifndef _PERIPHERALS_RTC_I2C_TD
#define _PERIPHERALS_RTC_I2C_TD

include "base.td"

def RTC_I2CPeripheral : PeripheralType<"RTC_I2C", "Low-power I2C (Inter-Integrated Circuit) Controller"> {
  let accessWidth = 32;
  let registers = [
    Register<"SCL_LOW", 0x0, 32, [
      Field<"PERIOD", 0, 20, ReadWrite, "time period that scl =0">,
    ], "configure low scl period">,
    Register<"CTRL", 0x4, 32, [
      Field<"SDA_FORCE_OUT", 0, 1, ReadWrite, "1=push pull,0=open drain">,
      Field<"SCL_FORCE_OUT", 1, 1, ReadWrite, "1=push pull,0=open drain">,
      Field<"MS_MODE", 2, 1, ReadWrite, "1=master,0=slave">,
      Field<"TRANS_START", 3, 1, ReadWrite, "force start">,
      Field<"TX_LSB_FIRST", 4, 1, ReadWrite, "transit lsb first">,
      Field<"RX_LSB_FIRST", 5, 1, ReadWrite, "receive lsb first">,
      Field<"I2C_CTRL_CLK_GATE_EN", 29, 1, ReadWrite, "configure i2c ctrl clk enable">,
      Field<"I2C_RESET", 30, 1, ReadWrite, "rtc i2c sw reset">,
      Field<"I2CCLK_EN", 31, 1, ReadWrite, "rtc i2c reg clk gating">,
    ], "configure i2c ctrl">,
    Register<"STATUS", 0x8, 32, [
      Field<"ACK_REC", 0, 1, Read, "ack response">,
      Field<"SLAVE_RW", 1, 1, Read, "slave read or write">,
      Field<"ARB_LOST", 2, 1, Read, "arbitration is lost">,
      Field<"BUS_BUSY", 3, 1, Read, "bus is busy">,
      Field<"SLAVE_ADDRESSED", 4, 1, Read, "slave reg sub address">,
      Field<"BYTE_TRANS", 5, 1, Read, "One byte transit done">,
      Field<"OP_CNT", 6, 2, Read, "which operation is working">,
      Field<"SHIFT", 16, 8, Read, "shifter content">,
      Field<"SCL_MAIN_STATE_LAST", 24, 3, Read, "i2c last main status">,
      Field<"SCL_STATE_LAST", 28, 3, Read, "scl last status">,
    ], "get i2c status">,
    Register<"TO", 0xc, 32, [
      Field<"TIME_OUT", 0, 20, ReadWrite, "time out threshold">,
    ], "configure time out">,
    Register<"SLAVE_ADDR", 0x10, 32, [
      Field<"SLAVE_ADDR", 0, 15, ReadWrite, "slave address">,
      Field<"ADDR_10BIT_EN", 31, 1, ReadWrite, "i2c 10bit mode enable">,
    ], "configure slave id">,
    Register<"SCL_HIGH", 0x14, 32, [
      Field<"PERIOD", 0, 20, ReadWrite, "time period that scl = 1">,
    ], "configure high scl period">,
    Register<"SDA_DUTY", 0x18, 32, [
      Field<"NUM", 0, 20, ReadWrite, "time period for SDA to toggle after SCL goes low">,
    ], "configure sda duty">,
    Register<"SCL_START_PERIOD", 0x1c, 32, [
      Field<"SCL_START_PERIOD", 0, 20, ReadWrite, "time period for SCL to toggle after I2C start is triggered">,
    ], "configure scl start period">,
    Register<"SCL_STOP_PERIOD", 0x20, 32, [
      Field<"SCL_STOP_PERIOD", 0, 20, ReadWrite, "time period for SCL to stop after I2C end is triggered">,
    ], "configure scl stop period">,
    Register<"INT_CLR", 0x24, 32, [
      Field<"SLAVE_TRAN_COMP_INT_CLR", 0, 1, Write, "clear slave transit complete interrupt">,
      Field<"ARBITRATION_LOST_INT_CLR", 1, 1, Write, "clear arbitration lost interrupt">,
      Field<"MASTER_TRAN_COMP_INT_CLR", 2, 1, Write, "clear master transit complete interrupt">,
      Field<"TRANS_COMPLETE_INT_CLR", 3, 1, Write, "clear transit complete interrupt">,
      Field<"TIME_OUT_INT_CLR", 4, 1, Write, "clear time out interrupt">,
      Field<"ACK_ERR_INT_CLR", 5, 1, Write, "clear ack error interrupt">,
      Field<"RX_DATA_INT_CLR", 6, 1, Write, "clear receive data interrupt">,
      Field<"TX_DATA_INT_CLR", 7, 1, Write, "clear transit load data complete interrupt">,
      Field<"DETECT_START_INT_CLR", 8, 1, Write, "clear detect start interrupt">,
    ], "interrupt clear register">,
    Register<"INT_RAW", 0x28, 32, [
      Field<"SLAVE_TRAN_COMP_INT_RAW", 0, 1, Read, "slave transit complete interrupt raw">,
      Field<"ARBITRATION_LOST_INT_RAW", 1, 1, Read, "arbitration lost interrupt raw">,
      Field<"MASTER_TRAN_COMP_INT_RAW", 2, 1, Read, "master transit complete interrupt raw">,
      Field<"TRANS_COMPLETE_INT_RAW", 3, 1, Read, "transit complete interrupt raw">,
      Field<"TIME_OUT_INT_RAW", 4, 1, Read, "time out interrupt raw">,
      Field<"ACK_ERR_INT_RAW", 5, 1, Read, "ack error interrupt raw">,
      Field<"RX_DATA_INT_RAW", 6, 1, Read, "receive data interrupt raw">,
      Field<"TX_DATA_INT_RAW", 7, 1, Read, "transit data interrupt raw">,
      Field<"DETECT_START_INT_RAW", 8, 1, Read, "detect start interrupt raw">,
    ], "interrupt raw register">,
    Register<"INT_ST", 0x2c, 32, [
      Field<"SLAVE_TRAN_COMP_INT_ST", 0, 1, Read, "slave transit complete interrupt state">,
      Field<"ARBITRATION_LOST_INT_ST", 1, 1, Read, "arbitration lost interrupt state">,
      Field<"MASTER_TRAN_COMP_INT_ST", 2, 1, Read, "master transit complete interrupt state">,
      Field<"TRANS_COMPLETE_INT_ST", 3, 1, Read, "transit complete interrupt state">,
      Field<"TIME_OUT_INT_ST", 4, 1, Read, "time out interrupt state">,
      Field<"ACK_ERR_INT_ST", 5, 1, Read, "ack error interrupt state">,
      Field<"RX_DATA_INT_ST", 6, 1, Read, "receive data interrupt state">,
      Field<"TX_DATA_INT_ST", 7, 1, Read, "transit data interrupt state">,
      Field<"DETECT_START_INT_ST", 8, 1, Read, "detect start interrupt state">,
    ], "interrupt state register">,
    Register<"INT_ENA", 0x30, 32, [
      Field<"SLAVE_TRAN_COMP_INT_ENA", 0, 1, ReadWrite, "enable slave transit complete interrupt">,
      Field<"ARBITRATION_LOST_INT_ENA", 1, 1, ReadWrite, "enable arbitration lost interrupt">,
      Field<"MASTER_TRAN_COMP_INT_ENA", 2, 1, ReadWrite, "enable master transit complete interrupt">,
      Field<"TRANS_COMPLETE_INT_ENA", 3, 1, ReadWrite, "enable transit complete interrupt">,
      Field<"TIME_OUT_INT_ENA", 4, 1, ReadWrite, "enable time out interrupt">,
      Field<"ACK_ERR_INT_ENA", 5, 1, ReadWrite, "enable eack error interrupt">,
      Field<"RX_DATA_INT_ENA", 6, 1, ReadWrite, "enable receive data interrupt">,
      Field<"TX_DATA_INT_ENA", 7, 1, ReadWrite, "enable transit data interrupt">,
      Field<"DETECT_START_INT_ENA", 8, 1, ReadWrite, "enable detect start interrupt">,
    ], "interrupt enable register">,
    Register<"DATA", 0x34, 32, [
      Field<"I2C_RDATA", 0, 8, Read, "data received">,
      Field<"SLAVE_TX_DATA", 8, 8, ReadWrite, "data sent by slave">,
      Field<"I2C_DONE", 31, 1, Read, "i2c done">,
    ], "get i2c data status">,
    Register<"CMD0", 0x38, 32, [
      Field<"COMMAND0", 0, 14, ReadWrite, "command0">,
      Field<"COMMAND0_DONE", 31, 1, Read, "command0_done">,
    ], "i2c commond0 register">,
    Register<"CMD1", 0x3c, 32, [
      Field<"COMMAND1", 0, 14, ReadWrite, "command1">,
      Field<"COMMAND1_DONE", 31, 1, Read, "command1_done">,
    ], "i2c commond1 register">,
    Register<"CMD2", 0x40, 32, [
      Field<"COMMAND2", 0, 14, ReadWrite, "command2">,
      Field<"COMMAND2_DONE", 31, 1, Read, "command2_done">,
    ], "i2c commond2 register">,
    Register<"CMD3", 0x44, 32, [
      Field<"COMMAND3", 0, 14, ReadWrite, "command3">,
      Field<"COMMAND3_DONE", 31, 1, Read, "command3_done">,
    ], "i2c commond3 register">,
    Register<"CMD4", 0x48, 32, [
      Field<"COMMAND4", 0, 14, ReadWrite, "command4">,
      Field<"COMMAND4_DONE", 31, 1, Read, "command4_done">,
    ], "i2c commond4 register">,
    Register<"CMD5", 0x4c, 32, [
      Field<"COMMAND5", 0, 14, ReadWrite, "command5">,
      Field<"COMMAND5_DONE", 31, 1, Read, "command5_done">,
    ], "i2c commond5_register">,
    Register<"CMD6", 0x50, 32, [
      Field<"COMMAND6", 0, 14, ReadWrite, "command6">,
      Field<"COMMAND6_DONE", 31, 1, Read, "command6_done">,
    ], "i2c commond6 register">,
    Register<"CMD7", 0x54, 32, [
      Field<"COMMAND7", 0, 14, ReadWrite, "command7">,
      Field<"COMMAND7_DONE", 31, 1, Read, "command7_done">,
    ], "i2c commond7 register">,
    Register<"CMD8", 0x58, 32, [
      Field<"COMMAND8", 0, 14, ReadWrite, "command8">,
      Field<"COMMAND8_DONE", 31, 1, Read, "command8_done">,
    ], "i2c commond8 register">,
    Register<"CMD9", 0x5c, 32, [
      Field<"COMMAND9", 0, 14, ReadWrite, "command9">,
      Field<"COMMAND9_DONE", 31, 1, Read, "command9_done">,
    ], "i2c commond9 register">,
    Register<"CMD10", 0x60, 32, [
      Field<"COMMAND10", 0, 14, ReadWrite, "command10">,
      Field<"COMMAND10_DONE", 31, 1, Read, "command10_done">,
    ], "i2c commond10 register">,
    Register<"CMD11", 0x64, 32, [
      Field<"COMMAND11", 0, 14, ReadWrite, "command11">,
      Field<"COMMAND11_DONE", 31, 1, Read, "command11_done">,
    ], "i2c commond11 register">,
    Register<"CMD12", 0x68, 32, [
      Field<"COMMAND12", 0, 14, ReadWrite, "command12">,
      Field<"COMMAND12_DONE", 31, 1, Read, "command12_done">,
    ], "i2c commond12 register">,
    Register<"CMD13", 0x6c, 32, [
      Field<"COMMAND13", 0, 14, ReadWrite, "command13">,
      Field<"COMMAND13_DONE", 31, 1, Read, "command13_done">,
    ], "i2c commond13 register">,
    Register<"CMD14", 0x70, 32, [
      Field<"COMMAND14", 0, 14, ReadWrite, "command14">,
      Field<"COMMAND14_DONE", 31, 1, Read, "command14_done">,
    ], "i2c commond14 register">,
    Register<"CMD15", 0x74, 32, [
      Field<"COMMAND15", 0, 14, ReadWrite, "command15">,
      Field<"COMMAND15_DONE", 31, 1, Read, "command15_done">,
    ], "i2c commond15 register">,
    Register<"DATE", 0xfc, 32, [
      Field<"I2C_DATE", 0, 28, ReadWrite, "version">,
    ], "version register">,
  ];
}

class RTC_I2CInstance<string Name, int Base> : PeripheralInstance<Name, Base, RTC_I2CPeripheral>;
def RTC_I2C : RTC_I2CInstance<"RTC_I2C", 0x60008c00>;

#endif // _PERIPHERALS_RTC_I2C_TD
