#ifndef _PERIPHERALS_I2C0_TD
#define _PERIPHERALS_I2C0_TD

include "base.td"

def I2C0Peripheral : PeripheralType<"I2C0", "I2C (Inter-Integrated Circuit) Controller 0"> {
  let accessWidth = 32;
  let registers = [
    Register<"SCL_LOW_PERIOD", 0x0, 32, [
      Field<"SCL_LOW_PERIOD", 0, 9, ReadWrite, "This register is used to configure for how long SCL remains low in master mode, in I2C module clock cycles.">,
    ], "Configures the low level width of the SCL Clock">,
    Register<"CTR", 0x4, 32, [
      Field<"SDA_FORCE_OUT", 0, 1, ReadWrite, "0: direct output; 1: open drain output.">,
      Field<"SCL_FORCE_OUT", 1, 1, ReadWrite, "0: direct output; 1: open drain output.">,
      Field<"SAMPLE_SCL_LEVEL", 2, 1, ReadWrite, "This register is used to select the sample mode. 1: sample SDA data on the SCL low level. 0: sample SDA data on the SCL high level.">,
      Field<"RX_FULL_ACK_LEVEL", 3, 1, ReadWrite, "This register is used to configure the ACK value that need to sent by master when the rx_fifo_cnt has reached the threshold.">,
      Field<"MS_MODE", 4, 1, ReadWrite, "Set this bit to configure the module as an I2C Master. Clear this bit to configure the module as an I2C Slave.">,
      Field<"TRANS_START", 5, 1, WriteOneToSet, "Set this bit to start sending the data in txfifo.">,
      Field<"TX_LSB_FIRST", 6, 1, ReadWrite, "This bit is used to control the sending mode for data needing to be sent. 1: send data from the least significant bit; 0: send data from the most significant bit.">,
      Field<"RX_LSB_FIRST", 7, 1, ReadWrite, "This bit is used to control the storage mode for received data. 1: receive data from the least significant bit; 0: receive data from the most significant bit.">,
      Field<"CLK_EN", 8, 1, ReadWrite, "Reserved">,
      Field<"ARBITRATION_EN", 9, 1, ReadWrite, "This is the enable bit for arbitration_lost.">,
      Field<"FSM_RST", 10, 1, WriteOneToSet, "This register is used to reset the scl FMS.">,
      Field<"CONF_UPGATE", 11, 1, WriteOneToSet, "synchronization bit">,
      Field<"SLV_TX_AUTO_START_EN", 12, 1, ReadWrite, "This is the enable bit for slave to send data automatically">,
      Field<"ADDR_10BIT_RW_CHECK_EN", 13, 1, ReadWrite, "This is the enable bit to check if the r/w bit of 10bit addressing consists with I2C protocol">,
      Field<"ADDR_BROADCASTING_EN", 14, 1, ReadWrite, "This is the enable bit to support the 7bit general call function.">,
    ], "Transmission setting">,
    Register<"SR", 0x8, 32, [
      Field<"RESP_REC", 0, 1, Read, "The received ACK value in master mode or slave mode. 0: ACK, 1: NACK.">,
      Field<"SLAVE_RW", 1, 1, Read, "When in slave mode, 1: master reads from slave; 0: master writes to slave.">,
      Field<"ARB_LOST", 3, 1, Read, "When the I2C controller loses control of SCL line, this register changes to 1.">,
      Field<"BUS_BUSY", 4, 1, Read, "1: the I2C bus is busy transferring data; 0: the I2C bus is in idle state.">,
      Field<"SLAVE_ADDRESSED", 5, 1, Read, "When configured as an I2C Slave, and the address sent by the master is equal to the address of the slave, then this bit will be of high level.">,
      Field<"RXFIFO_CNT", 8, 6, Read, "This field represents the amount of data needed to be sent.">,
      Field<"STRETCH_CAUSE", 14, 2, Read, "The cause of stretching SCL low in slave mode. 0: stretching SCL low at the beginning of I2C read data state. 1: stretching SCL low when I2C Tx FIFO is empty in slave mode. 2: stretching SCL low when I2C Rx FIFO is full in slave mode.">,
      Field<"TXFIFO_CNT", 18, 6, Read, "This field stores the amount of received data in RAM.">,
      Field<"SCL_MAIN_STATE_LAST", 24, 3, Read, "This field indicates the states of the I2C module state machine. 0: Idle; 1: Address shift; 2: ACK address; 3: Rx data; 4: Tx data; 5: Send ACK; 6: Wait ACK">,
      Field<"SCL_STATE_LAST", 28, 3, Read, "This field indicates the states of the state machine used to produce SCL. 0: Idle; 1: Start; 2: Negative edge; 3: Low; 4: Positive edge; 5: High; 6: Stop">,
    ], "Describe I2C work status.">,
    Register<"TO", 0xc, 32, [
      Field<"TIME_OUT_VALUE", 0, 5, ReadWrite, "This register is used to configure the timeout for receiving a data bit in APB clock cycles.">,
      Field<"TIME_OUT_EN", 5, 1, ReadWrite, "This is the enable bit for time out control.">,
    ], "Setting time out control for receiving data.">,
    Register<"SLAVE_ADDR", 0x10, 32, [
      Field<"SLAVE_ADDR", 0, 15, ReadWrite, "When configured as an I2C Slave, this field is used to configure the slave address.">,
      Field<"ADDR_10BIT_EN", 31, 1, ReadWrite, "This field is used to enable the slave 10-bit addressing mode in master mode.">,
    ], "Local slave address setting">,
    Register<"FIFO_ST", 0x14, 32, [
      Field<"RXFIFO_RADDR", 0, 5, Read, "This is the offset address of the APB reading from rxfifo">,
      Field<"RXFIFO_WADDR", 5, 5, Read, "This is the offset address of i2c module receiving data and writing to rxfifo.">,
      Field<"TXFIFO_RADDR", 10, 5, Read, "This is the offset address of i2c module reading from txfifo.">,
      Field<"TXFIFO_WADDR", 15, 5, Read, "This is the offset address of APB bus writing to txfifo.">,
      Field<"SLAVE_RW_POINT", 22, 8, Read, "The received data in I2C slave mode.">,
    ], "FIFO status register.">,
    Register<"FIFO_CONF", 0x18, 32, [
      Field<"RXFIFO_WM_THRHD", 0, 5, ReadWrite, "The water mark threshold of rx FIFO in nonfifo access mode. When reg_reg_fifo_prt_en is 1 and rx FIFO counter is bigger than reg_rxfifo_wm_thrhd[4:0], reg_rxfifo_wm_int_raw bit will be valid.">,
      Field<"TXFIFO_WM_THRHD", 5, 5, ReadWrite, "The water mark threshold of tx FIFO in nonfifo access mode. When reg_reg_fifo_prt_en is 1 and tx FIFO counter is smaller than reg_txfifo_wm_thrhd[4:0], reg_txfifo_wm_int_raw bit will be valid.">,
      Field<"NONFIFO_EN", 10, 1, ReadWrite, "Set this bit to enable APB nonfifo access.">,
      Field<"FIFO_ADDR_CFG_EN", 11, 1, ReadWrite, "When this bit is set to 1, the byte received after the I2C address byte represents the offset address in the I2C Slave RAM.">,
      Field<"RX_FIFO_RST", 12, 1, ReadWrite, "Set this bit to reset rx-fifo.">,
      Field<"TX_FIFO_RST", 13, 1, ReadWrite, "Set this bit to reset tx-fifo.">,
      Field<"FIFO_PRT_EN", 14, 1, ReadWrite, "The control enable bit of FIFO pointer in non-fifo access mode. This bit controls the valid bits and the interrupts of tx/rx_fifo overflow, underflow, full and empty.">,
    ], "FIFO configuration register.">,
    Register<"DATA", 0x1c, 32, [
      Field<"FIFO_RDATA", 0, 8, ReadWrite, "The value of rx FIFO read data.">,
    ], "Rx FIFO read data.">,
    Register<"INT_RAW", 0x20, 32, [
      Field<"RXFIFO_WM_INT_RAW", 0, 1, ReadWriteOneToClear, "The raw interrupt bit for I2C_RXFIFO_WM_INT interrupt.">,
      Field<"TXFIFO_WM_INT_RAW", 1, 1, ReadWriteOneToClear, "The raw interrupt bit for I2C_TXFIFO_WM_INT interrupt.">,
      Field<"RXFIFO_OVF_INT_RAW", 2, 1, ReadWriteOneToClear, "The raw interrupt bit for I2C_RXFIFO_OVF_INT interrupt.">,
      Field<"END_DETECT_INT_RAW", 3, 1, ReadWriteOneToClear, "The raw interrupt bit for the I2C_END_DETECT_INT interrupt.">,
      Field<"BYTE_TRANS_DONE_INT_RAW", 4, 1, ReadWriteOneToClear, "The raw interrupt bit for the I2C_END_DETECT_INT interrupt.">,
      Field<"ARBITRATION_LOST_INT_RAW", 5, 1, ReadWriteOneToClear, "The raw interrupt bit for the I2C_ARBITRATION_LOST_INT interrupt.">,
      Field<"MST_TXFIFO_UDF_INT_RAW", 6, 1, ReadWriteOneToClear, "The raw interrupt bit for I2C_TRANS_COMPLETE_INT interrupt.">,
      Field<"TRANS_COMPLETE_INT_RAW", 7, 1, ReadWriteOneToClear, "The raw interrupt bit for the I2C_TRANS_COMPLETE_INT interrupt.">,
      Field<"TIME_OUT_INT_RAW", 8, 1, ReadWriteOneToClear, "The raw interrupt bit for the I2C_TIME_OUT_INT interrupt.">,
      Field<"TRANS_START_INT_RAW", 9, 1, ReadWriteOneToClear, "The raw interrupt bit for the I2C_TRANS_START_INT interrupt.">,
      Field<"NACK_INT_RAW", 10, 1, ReadWriteOneToClear, "The raw interrupt bit for I2C_SLAVE_STRETCH_INT interrupt.">,
      Field<"TXFIFO_OVF_INT_RAW", 11, 1, ReadWriteOneToClear, "The raw interrupt bit for I2C_TXFIFO_OVF_INT interrupt.">,
      Field<"RXFIFO_UDF_INT_RAW", 12, 1, ReadWriteOneToClear, "The raw interrupt bit for I2C_RXFIFO_UDF_INT interrupt.">,
      Field<"SCL_ST_TO_INT_RAW", 13, 1, ReadWriteOneToClear, "The raw interrupt bit for I2C_SCL_ST_TO_INT interrupt.">,
      Field<"SCL_MAIN_ST_TO_INT_RAW", 14, 1, ReadWriteOneToClear, "The raw interrupt bit for I2C_SCL_MAIN_ST_TO_INT interrupt.">,
      Field<"DET_START_INT_RAW", 15, 1, ReadWriteOneToClear, "The raw interrupt bit for I2C_DET_START_INT interrupt.">,
      Field<"SLAVE_STRETCH_INT_RAW", 16, 1, ReadWriteOneToClear, "The raw interrupt bit for I2C_SLAVE_STRETCH_INT interrupt.">,
      Field<"GENERAL_CALL_INT_RAW", 17, 1, ReadWriteOneToClear, "The raw interrupt bit for I2C_GENARAL_CALL_INT interrupt.">,
    ], "Raw interrupt status">,
    Register<"INT_CLR", 0x24, 32, [
      Field<"RXFIFO_WM_INT_CLR", 0, 1, WriteOneToClear, "Set this bit to clear I2C_RXFIFO_WM_INT interrupt.">,
      Field<"TXFIFO_WM_INT_CLR", 1, 1, WriteOneToClear, "Set this bit to clear I2C_TXFIFO_WM_INT interrupt.">,
      Field<"RXFIFO_OVF_INT_CLR", 2, 1, WriteOneToClear, "Set this bit to clear I2C_RXFIFO_OVF_INT interrupt.">,
      Field<"END_DETECT_INT_CLR", 3, 1, WriteOneToClear, "Set this bit to clear the I2C_END_DETECT_INT interrupt.">,
      Field<"BYTE_TRANS_DONE_INT_CLR", 4, 1, WriteOneToClear, "Set this bit to clear the I2C_END_DETECT_INT interrupt.">,
      Field<"ARBITRATION_LOST_INT_CLR", 5, 1, WriteOneToClear, "Set this bit to clear the I2C_ARBITRATION_LOST_INT interrupt.">,
      Field<"MST_TXFIFO_UDF_INT_CLR", 6, 1, WriteOneToClear, "Set this bit to clear I2C_TRANS_COMPLETE_INT interrupt.">,
      Field<"TRANS_COMPLETE_INT_CLR", 7, 1, WriteOneToClear, "Set this bit to clear the I2C_TRANS_COMPLETE_INT interrupt.">,
      Field<"TIME_OUT_INT_CLR", 8, 1, WriteOneToClear, "Set this bit to clear the I2C_TIME_OUT_INT interrupt.">,
      Field<"TRANS_START_INT_CLR", 9, 1, WriteOneToClear, "Set this bit to clear the I2C_TRANS_START_INT interrupt.">,
      Field<"NACK_INT_CLR", 10, 1, WriteOneToClear, "Set this bit to clear I2C_SLAVE_STRETCH_INT interrupt.">,
      Field<"TXFIFO_OVF_INT_CLR", 11, 1, WriteOneToClear, "Set this bit to clear I2C_TXFIFO_OVF_INT interrupt.">,
      Field<"RXFIFO_UDF_INT_CLR", 12, 1, WriteOneToClear, "Set this bit to clear I2C_RXFIFO_UDF_INT interrupt.">,
      Field<"SCL_ST_TO_INT_CLR", 13, 1, WriteOneToClear, "Set this bit to clear I2C_SCL_ST_TO_INT interrupt.">,
      Field<"SCL_MAIN_ST_TO_INT_CLR", 14, 1, WriteOneToClear, "Set this bit to clear I2C_SCL_MAIN_ST_TO_INT interrupt.">,
      Field<"DET_START_INT_CLR", 15, 1, WriteOneToClear, "Set this bit to clear I2C_DET_START_INT interrupt.">,
      Field<"SLAVE_STRETCH_INT_CLR", 16, 1, WriteOneToClear, "Set this bit to clear I2C_SLAVE_STRETCH_INT interrupt.">,
      Field<"GENERAL_CALL_INT_CLR", 17, 1, WriteOneToClear, "Set this bit for I2C_GENARAL_CALL_INT interrupt.">,
    ], "Interrupt clear bits">,
    Register<"INT_ENA", 0x28, 32, [
      Field<"RXFIFO_WM_INT_ENA", 0, 1, ReadWrite, "The interrupt enable bit for I2C_RXFIFO_WM_INT interrupt.">,
      Field<"TXFIFO_WM_INT_ENA", 1, 1, ReadWrite, "The interrupt enable bit for I2C_TXFIFO_WM_INT interrupt.">,
      Field<"RXFIFO_OVF_INT_ENA", 2, 1, ReadWrite, "The interrupt enable bit for I2C_RXFIFO_OVF_INT interrupt.">,
      Field<"END_DETECT_INT_ENA", 3, 1, ReadWrite, "The interrupt enable bit for the I2C_END_DETECT_INT interrupt.">,
      Field<"BYTE_TRANS_DONE_INT_ENA", 4, 1, ReadWrite, "The interrupt enable bit for the I2C_END_DETECT_INT interrupt.">,
      Field<"ARBITRATION_LOST_INT_ENA", 5, 1, ReadWrite, "The interrupt enable bit for the I2C_ARBITRATION_LOST_INT interrupt.">,
      Field<"MST_TXFIFO_UDF_INT_ENA", 6, 1, ReadWrite, "The interrupt enable bit for I2C_TRANS_COMPLETE_INT interrupt.">,
      Field<"TRANS_COMPLETE_INT_ENA", 7, 1, ReadWrite, "The interrupt enable bit for the I2C_TRANS_COMPLETE_INT interrupt.">,
      Field<"TIME_OUT_INT_ENA", 8, 1, ReadWrite, "The interrupt enable bit for the I2C_TIME_OUT_INT interrupt.">,
      Field<"TRANS_START_INT_ENA", 9, 1, ReadWrite, "The interrupt enable bit for the I2C_TRANS_START_INT interrupt.">,
      Field<"NACK_INT_ENA", 10, 1, ReadWrite, "The interrupt enable bit for I2C_SLAVE_STRETCH_INT interrupt.">,
      Field<"TXFIFO_OVF_INT_ENA", 11, 1, ReadWrite, "The interrupt enable bit for I2C_TXFIFO_OVF_INT interrupt.">,
      Field<"RXFIFO_UDF_INT_ENA", 12, 1, ReadWrite, "The interrupt enable bit for I2C_RXFIFO_UDF_INT interrupt.">,
      Field<"SCL_ST_TO_INT_ENA", 13, 1, ReadWrite, "The interrupt enable bit for I2C_SCL_ST_TO_INT interrupt.">,
      Field<"SCL_MAIN_ST_TO_INT_ENA", 14, 1, ReadWrite, "The interrupt enable bit for I2C_SCL_MAIN_ST_TO_INT interrupt.">,
      Field<"DET_START_INT_ENA", 15, 1, ReadWrite, "The interrupt enable bit for I2C_DET_START_INT interrupt.">,
      Field<"SLAVE_STRETCH_INT_ENA", 16, 1, ReadWrite, "The interrupt enable bit for I2C_SLAVE_STRETCH_INT interrupt.">,
      Field<"GENERAL_CALL_INT_ENA", 17, 1, ReadWrite, "The interrupt enable bit for I2C_GENARAL_CALL_INT interrupt.">,
    ], "Interrupt enable bits">,
    Register<"INT_STATUS", 0x2c, 32, [
      Field<"RXFIFO_WM_INT_ST", 0, 1, Read, "The masked interrupt status bit for I2C_RXFIFO_WM_INT interrupt.">,
      Field<"TXFIFO_WM_INT_ST", 1, 1, Read, "The masked interrupt status bit for I2C_TXFIFO_WM_INT interrupt.">,
      Field<"RXFIFO_OVF_INT_ST", 2, 1, Read, "The masked interrupt status bit for I2C_RXFIFO_OVF_INT interrupt.">,
      Field<"END_DETECT_INT_ST", 3, 1, Read, "The masked interrupt status bit for the I2C_END_DETECT_INT interrupt.">,
      Field<"BYTE_TRANS_DONE_INT_ST", 4, 1, Read, "The masked interrupt status bit for the I2C_END_DETECT_INT interrupt.">,
      Field<"ARBITRATION_LOST_INT_ST", 5, 1, Read, "The masked interrupt status bit for the I2C_ARBITRATION_LOST_INT interrupt.">,
      Field<"MST_TXFIFO_UDF_INT_ST", 6, 1, Read, "The masked interrupt status bit for I2C_TRANS_COMPLETE_INT interrupt.">,
      Field<"TRANS_COMPLETE_INT_ST", 7, 1, Read, "The masked interrupt status bit for the I2C_TRANS_COMPLETE_INT interrupt.">,
      Field<"TIME_OUT_INT_ST", 8, 1, Read, "The masked interrupt status bit for the I2C_TIME_OUT_INT interrupt.">,
      Field<"TRANS_START_INT_ST", 9, 1, Read, "The masked interrupt status bit for the I2C_TRANS_START_INT interrupt.">,
      Field<"NACK_INT_ST", 10, 1, Read, "The masked interrupt status bit for I2C_SLAVE_STRETCH_INT interrupt.">,
      Field<"TXFIFO_OVF_INT_ST", 11, 1, Read, "The masked interrupt status bit for I2C_TXFIFO_OVF_INT interrupt.">,
      Field<"RXFIFO_UDF_INT_ST", 12, 1, Read, "The masked interrupt status bit for I2C_RXFIFO_UDF_INT interrupt.">,
      Field<"SCL_ST_TO_INT_ST", 13, 1, Read, "The masked interrupt status bit for I2C_SCL_ST_TO_INT interrupt.">,
      Field<"SCL_MAIN_ST_TO_INT_ST", 14, 1, Read, "The masked interrupt status bit for I2C_SCL_MAIN_ST_TO_INT interrupt.">,
      Field<"DET_START_INT_ST", 15, 1, Read, "The masked interrupt status bit for I2C_DET_START_INT interrupt.">,
      Field<"SLAVE_STRETCH_INT_ST", 16, 1, Read, "The masked interrupt status bit for I2C_SLAVE_STRETCH_INT interrupt.">,
      Field<"GENERAL_CALL_INT_ST", 17, 1, Read, "The masked interrupt status bit for I2C_GENARAL_CALL_INT interrupt.">,
    ], "Status of captured I2C communication events">,
    Register<"SDA_HOLD", 0x30, 32, [
      Field<"TIME", 0, 9, ReadWrite, "This register is used to configure the time to hold the data after the negative edge of SCL, in I2C module clock cycles.">,
    ], "Configures the hold time after a negative SCL edge.">,
    Register<"SDA_SAMPLE", 0x34, 32, [
      Field<"TIME", 0, 9, ReadWrite, "This register is used to configure for how long SDA is sampled, in I2C module clock cycles.">,
    ], "Configures the sample time after a positive SCL edge.">,
    Register<"SCL_HIGH_PERIOD", 0x38, 32, [
      Field<"SCL_HIGH_PERIOD", 0, 9, ReadWrite, "This register is used to configure for how long SCL remains high in master mode, in I2C module clock cycles.">,
      Field<"SCL_WAIT_HIGH_PERIOD", 9, 7, ReadWrite, "This register is used to configure for the SCL_FSM's waiting period for SCL high level in master mode, in I2C module clock cycles.">,
    ], "Configures the high level width of SCL">,
    Register<"SCL_START_HOLD", 0x40, 32, [
      Field<"TIME", 0, 9, ReadWrite, "This register is used to configure the time between the negative edge of SDA and the negative edge of SCL for a START condition, in I2C module clock cycles.">,
    ], "Configures the delay between the SDA and SCL negative edge for a start condition">,
    Register<"SCL_RSTART_SETUP", 0x44, 32, [
      Field<"TIME", 0, 9, ReadWrite, "This register is used to configure the time between the positive edge of SCL and the negative edge of SDA for a RESTART condition, in I2C module clock cycles.">,
    ], "Configures the delay between the positive edge of SCL and the negative edge of SDA">,
    Register<"SCL_STOP_HOLD", 0x48, 32, [
      Field<"TIME", 0, 9, ReadWrite, "This register is used to configure the delay after the STOP condition, in I2C module clock cycles.">,
    ], "Configures the delay after the SCL clock edge for a stop condition">,
    Register<"SCL_STOP_SETUP", 0x4c, 32, [
      Field<"TIME", 0, 9, ReadWrite, "This register is used to configure the time between the positive edge of SCL and the positive edge of SDA, in I2C module clock cycles.">,
    ], "Configures the delay between the SDA and SCL positive edge for a stop condition">,
    Register<"FILTER_CFG", 0x50, 32, [
      Field<"SCL_FILTER_THRES", 0, 4, ReadWrite, "When a pulse on the SCL input has smaller width than this register value in I2C module clock cycles, the I2C controller will ignore that pulse.">,
      Field<"SDA_FILTER_THRES", 4, 4, ReadWrite, "When a pulse on the SDA input has smaller width than this register value in I2C module clock cycles, the I2C controller will ignore that pulse.">,
      Field<"SCL_FILTER_EN", 8, 1, ReadWrite, "This is the filter enable bit for SCL.">,
      Field<"SDA_FILTER_EN", 9, 1, ReadWrite, "This is the filter enable bit for SDA.">,
    ], "SCL and SDA filter configuration register">,
    Register<"CLK_CONF", 0x54, 32, [
      Field<"SCLK_DIV_NUM", 0, 8, ReadWrite, "the integral part of the fractional divisor for i2c module">,
      Field<"SCLK_DIV_A", 8, 6, ReadWrite, "the numerator of the fractional part of the fractional divisor for i2c module">,
      Field<"SCLK_DIV_B", 14, 6, ReadWrite, "the denominator of the fractional part of the fractional divisor for i2c module">,
      Field<"SCLK_SEL", 20, 1, ReadWrite, "The clock selection for i2c module:0-XTAL;1-CLK_8MHz.">,
      Field<"SCLK_ACTIVE", 21, 1, ReadWrite, "The clock switch for i2c module">,
    ], "I2C CLK configuration register">,
    RepeatingRegister<"COMD", 8, 0x58, 32, [
      Field<"COMMAND", 0, 14, ReadWrite, "This is the content of command 0. It consists of three parts: op_code is the command, 0: RSTART; 1: WRITE; 2: READ; 3: STOP; 4: END. Byte_num represents the number of bytes that need to be sent or received. ack_check_en, ack_exp and ack are used to control the ACK bit. See I2C cmd structure for more Information.">,
      Field<"COMMAND_DONE", 31, 1, ReadWrite, "When command 0 is done in I2C Master mode, this bit changes to high level.">,
    ], "I2C command register %s">,
    Register<"SCL_ST_TIME_OUT", 0x78, 32, [
      Field<"SCL_ST_TO_I2C", 0, 5, ReadWrite, "The threshold value of SCL_FSM state unchanged period. It should be o more than 23">,
    ], "SCL status time out register">,
    Register<"SCL_MAIN_ST_TIME_OUT", 0x7c, 32, [
      Field<"SCL_MAIN_ST_TO_I2C", 0, 5, ReadWrite, "The threshold value of SCL_MAIN_FSM state unchanged period.nIt should be o more than 23">,
    ], "SCL main status time out register">,
    Register<"SCL_SP_CONF", 0x80, 32, [
      Field<"SCL_RST_SLV_EN", 0, 1, ReadWriteOneToSet, "When I2C master is IDLE, set this bit to send out SCL pulses. The number of pulses equals to reg_scl_rst_slv_num[4:0].">,
      Field<"SCL_RST_SLV_NUM", 1, 5, ReadWrite, "Configure the pulses of SCL generated in I2C master mode. Valid when reg_scl_rst_slv_en is 1.">,
      Field<"SCL_PD_EN", 6, 1, ReadWrite, "The power down enable bit for the I2C output SCL line. 1: Power down. 0: Not power down. Set reg_scl_force_out and reg_scl_pd_en to 1 to stretch SCL low.">,
      Field<"SDA_PD_EN", 7, 1, ReadWrite, "The power down enable bit for the I2C output SDA line. 1: Power down. 0: Not power down. Set reg_sda_force_out and reg_sda_pd_en to 1 to stretch SDA low.">,
    ], "Power configuration register">,
    Register<"SCL_STRETCH_CONF", 0x84, 32, [
      Field<"STRETCH_PROTECT_NUM", 0, 10, ReadWrite, "Configure the period of I2C slave stretching SCL line.">,
      Field<"SLAVE_SCL_STRETCH_EN", 10, 1, ReadWrite, "The enable bit for slave SCL stretch function. 1: Enable. 0: Disable. The SCL output line will be stretched low when reg_slave_scl_stretch_en is 1 and stretch event happens. The stretch cause can be seen in reg_stretch_cause.">,
      Field<"SLAVE_SCL_STRETCH_CLR", 11, 1, WriteOneToClear, "Set this bit to clear the I2C slave SCL stretch function.">,
      Field<"SLAVE_BYTE_ACK_CTL_EN", 12, 1, ReadWrite, "The enable bit for slave to control ACK level function.">,
      Field<"SLAVE_BYTE_ACK_LVL", 13, 1, ReadWrite, "Set the ACK level when slave controlling ACK level function enables.">,
    ], "Set SCL stretch of I2C slave">,
    Register<"DATE", 0xf8, 32, [
      Field<"DATE", 0, 32, ReadWrite, "This is the the version register.">,
    ], "Version register">,
    Register<"TXFIFO_START_ADDR", 0x100, 32, [
      Field<"TXFIFO_START_ADDR", 0, 32, Read, "This is the I2C txfifo first address.">,
    ], "I2C TXFIFO base address register">,
    Register<"RXFIFO_START_ADDR", 0x180, 32, [
      Field<"RXFIFO_START_ADDR", 0, 32, Read, "This is the I2C rxfifo first address.">,
    ], "I2C RXFIFO base address register">,
  ];
}

class I2C0Instance<string Name, int Base> : PeripheralInstance<Name, Base, I2C0Peripheral>;
def I2C0 : I2C0Instance<"I2C0", 0x60013000>;
def I2C1 : I2C0Instance<"I2C1", 0x60027000>;

#endif // _PERIPHERALS_I2C0_TD
