#ifndef _PERIPHERALS_I2C0_TD
#define _PERIPHERALS_I2C0_TD

include "base.td"

def I2C0Peripheral : PeripheralType<"I2C0", "I2C (Inter-Integrated Circuit) Controller 0"> {
  let accessWidth = 32;
  let registers = [
    Register<"SCL_LOW_PERIOD", 0x0, 32, [
      Field<"SCL_LOW_PERIOD", 0, 14, ReadWrite, "This register is used to configure the low level width of SCL clock.">,
    ], "">,
    Register<"CTR", 0x4, 32, [
      Field<"SDA_FORCE_OUT", 0, 1, ReadWrite, "1: normally ouput sda data 0: exchange the function of sda_o and sda_oe (sda_o is the original internal output sda signal sda_oe is the enable bit for the internal output sda signal)">,
      Field<"SCL_FORCE_OUT", 1, 1, ReadWrite, "1: normally ouput scl clock 0: exchange the function of scl_o and scl_oe (scl_o is the original internal output scl signal scl_oe is the enable bit for the internal output scl signal)">,
      Field<"SAMPLE_SCL_LEVEL", 2, 1, ReadWrite, "Set this bit to sample data in SCL low level. clear this bit to sample data in SCL high level.">,
      Field<"MS_MODE", 4, 1, ReadWrite, "Set this bit to configure the module as i2c master clear this bit to configure the module as i2c slave.">,
      Field<"TRANS_START", 5, 1, ReadWrite, "Set this bit to start sending data in txfifo.">,
      Field<"TX_LSB_FIRST", 6, 1, ReadWrite, "This bit is used to control the sending mode for data need to be send. 1: receive data from most significant bit 0: receive data from least significant bit">,
      Field<"RX_LSB_FIRST", 7, 1, ReadWrite, "This bit is used to control the storage mode for received datas. 1: receive data from most significant bit 0: receive data from least significant bit">,
      Field<"CLK_EN", 8, 1, ReadWrite, "This is the clock gating control bit for reading or writing registers.">,
    ], "">,
    Register<"SR", 0x8, 32, [
      Field<"ACK_REC", 0, 1, Read, "This register stores the value of ACK bit.">,
      Field<"SLAVE_RW", 1, 1, Read, "when in slave mode 1: master read slave 0: master write slave.">,
      Field<"TIME_OUT", 2, 1, Read, "when I2C takes more than time_out_reg clocks to receive a data then this register changes to high level.">,
      Field<"ARB_LOST", 3, 1, Read, "when I2C lost control of SDA line this register changes to high level.">,
      Field<"BUS_BUSY", 4, 1, Read, "1:I2C bus is busy transferring data. 0:I2C bus is in idle state.">,
      Field<"SLAVE_ADDRESSED", 5, 1, Read, "when configured as i2c slave and the address send by master is equal to slave's address then this bit will be high level.">,
      Field<"BYTE_TRANS", 6, 1, Read, "This register changes to high level when one byte is transferred.">,
      Field<"RXFIFO_CNT", 8, 6, Read, "This register represent the amount of data need to send.">,
      Field<"TXFIFO_CNT", 18, 6, Read, "This register stores the amount of received data in ram.">,
      Field<"SCL_MAIN_STATE_LAST", 24, 3, Read, "This register stores the value of state machine for i2c module. 3'h0: SCL_MAIN_IDLE 3'h1: SCL_ADDRESS_SHIFT 3'h2: SCL_ACK_ADDRESS 3'h3: SCL_RX_DATA 3'h4 SCL_TX_DATA 3'h5:SCL_SEND_ACK 3'h6:SCL_WAIT_ACK">,
      Field<"SCL_STATE_LAST", 28, 3, Read, "This register stores the value of state machine to produce SCL. 3'h0: SCL_IDLE 3'h1:SCL_START 3'h2:SCL_LOW_EDGE 3'h3: SCL_LOW 3'h4:SCL_HIGH_EDGE 3'h5:SCL_HIGH 3'h6:SCL_STOP">,
    ], "">,
    Register<"TO", 0xc, 32, [
      Field<"TIME_OUT", 0, 20, ReadWrite, "This register is used to configure the max clock number of receiving a data.">,
    ], "">,
    Register<"SLAVE_ADDR", 0x10, 32, [
      Field<"SLAVE_ADDR", 0, 15, ReadWrite, "when configured as i2c slave this register is used to configure slave's address.">,
      Field<"ADDR_10BIT_EN", 31, 1, ReadWrite, "This register is used to enable slave 10bit address mode.">,
    ], "">,
    Register<"RXFIFO_ST", 0x14, 32, [
      Field<"RXFIFO_START_ADDR", 0, 5, Read, "This is the offset address of the last receiving data as described in nonfifo_rx_thres_register.">,
      Field<"RXFIFO_END_ADDR", 5, 5, Read, "This is the offset address of the first receiving data as described in nonfifo_rx_thres_register.">,
      Field<"TXFIFO_START_ADDR", 10, 5, Read, "This is the offset address of the first sending data as described in nonfifo_tx_thres register.">,
      Field<"TXFIFO_END_ADDR", 15, 5, Read, "This is the offset address of the last sending data as described in nonfifo_tx_thres register.">,
    ], "">,
    Register<"FIFO_CONF", 0x18, 32, [
      Field<"RXFIFO_FULL_THRHD", 0, 5, ReadWrite>,
      Field<"TXFIFO_EMPTY_THRHD", 5, 5, ReadWrite, "Config txfifo empty threhd value when using apb fifo access">,
      Field<"NONFIFO_EN", 10, 1, ReadWrite, "Set this bit to enble apb nonfifo access.">,
      Field<"FIFO_ADDR_CFG_EN", 11, 1, ReadWrite, "When this bit is set to 1 then the byte after address represent the offset address of I2C Slave's ram.">,
      Field<"RX_FIFO_RST", 12, 1, ReadWrite, "Set this bit to reset rx fifo when using apb fifo access.">,
      Field<"TX_FIFO_RST", 13, 1, ReadWrite, "Set this bit to reset tx fifo when using apb fifo access.">,
      Field<"NONFIFO_RX_THRES", 14, 6, ReadWrite, "when I2C receives more than nonfifo_rx_thres data it will produce rx_send_full_int_raw interrupt and update the current offset address of the receiving data.">,
      Field<"NONFIFO_TX_THRES", 20, 6, ReadWrite, "when I2C sends more than nonfifo_tx_thres data it will produce tx_send_empty_int_raw interrupt and update the current offset address of the sending data.">,
    ], "">,
    Register<"DATA", 0x1c, 32, [
      Field<"FIFO_RDATA", 0, 8, Read, "The register represent the byte data read from rxfifo when use apb fifo access">,
    ], "">,
    Register<"INT_RAW", 0x20, 32, [
      Field<"RXFIFO_FULL_INT_RAW", 0, 1, Read, "The raw interrupt status bit for rxfifo full when use apb fifo access.">,
      Field<"TXFIFO_EMPTY_INT_RAW", 1, 1, Read, "The raw interrupt status bit for txfifo empty when use apb fifo access.">,
      Field<"RXFIFO_OVF_INT_RAW", 2, 1, Read, "The raw interrupt status bit for receiving data overflow when use apb fifo access.">,
      Field<"END_DETECT_INT_RAW", 3, 1, Read, "The raw interrupt status bit for end_detect_int interrupt. when I2C deals with the END command it will produce end_detect_int interrupt.">,
      Field<"SLAVE_TRAN_COMP_INT_RAW", 4, 1, Read, "The raw interrupt status bit for slave_tran_comp_int interrupt. when I2C Slave detectsthe STOP bit it will produce slave_tran_comp_int interrupt.">,
      Field<"ARBITRATION_LOST_INT_RAW", 5, 1, Read, "The raw interrupt status bit for arbitration_lost_int interrupt.when I2C lost the usage right of I2C BUS it will produce arbitration_lost_int interrupt.">,
      Field<"MASTER_TRAN_COMP_INT_RAW", 6, 1, Read, "The raw interrupt status bit for master_tra_comp_int interrupt. when I2C Master sends or receives a byte it will produce master_tran_comp_int interrupt.">,
      Field<"TRANS_COMPLETE_INT_RAW", 7, 1, Read, "The raw interrupt status bit for trans_complete_int interrupt. when I2C Master finished STOP command it will produce trans_complete_int interrupt.">,
      Field<"TIME_OUT_INT_RAW", 8, 1, Read, "The raw interrupt status bit for time_out_int interrupt. when I2C takes a lot of time to receive a data it will produce time_out_int interrupt.">,
      Field<"TRANS_START_INT_RAW", 9, 1, Read, "The raw interrupt status bit for trans_start_int interrupt. when I2C sends the START bit it will produce trans_start_int interrupt.">,
      Field<"ACK_ERR_INT_RAW", 10, 1, Read, "The raw interrupt status bit for ack_err_int interrupt. when I2C receives a wrong ACK bit it will produce ack_err_int interrupt..">,
      Field<"RX_REC_FULL_INT_RAW", 11, 1, Read, "The raw interrupt status bit for rx_rec_full_int interrupt. when I2C receives more data than nonfifo_rx_thres it will produce rx_rec_full_int interrupt.">,
      Field<"TX_SEND_EMPTY_INT_RAW", 12, 1, Read, "The raw interrupt status bit for tx_send_empty_int interrupt.when I2C sends more data than nonfifo_tx_thres it will produce tx_send_empty_int interrupt..">,
    ], "">,
    Register<"INT_CLR", 0x24, 32, [
      Field<"RXFIFO_FULL_INT_CLR", 0, 1, Write, "Set this bit to clear the rxfifo_full_int interrupt.">,
      Field<"TXFIFO_EMPTY_INT_CLR", 1, 1, Write, "Set this bit to clear the txfifo_empty_int interrupt.">,
      Field<"RXFIFO_OVF_INT_CLR", 2, 1, Write, "Set this bit to clear the rxfifo_ovf_int interrupt.">,
      Field<"END_DETECT_INT_CLR", 3, 1, Write, "Set this bit to clear the end_detect_int interrupt.">,
      Field<"SLAVE_TRAN_COMP_INT_CLR", 4, 1, Write, "Set this bit to clear the slave_tran_comp_int interrupt.">,
      Field<"ARBITRATION_LOST_INT_CLR", 5, 1, Write, "Set this bit to clear the arbitration_lost_int interrupt.">,
      Field<"MASTER_TRAN_COMP_INT_CLR", 6, 1, Write, "Set this bit to clear the master_tran_comp interrupt.">,
      Field<"TRANS_COMPLETE_INT_CLR", 7, 1, Write, "Set this bit to clear the trans_complete_int interrupt.">,
      Field<"TIME_OUT_INT_CLR", 8, 1, Write, "Set this bit to clear the time_out_int interrupt.">,
      Field<"TRANS_START_INT_CLR", 9, 1, Write, "Set this bit to clear the trans_start_int interrupt.">,
      Field<"ACK_ERR_INT_CLR", 10, 1, Write, "Set this bit to clear the ack_err_int interrupt.">,
      Field<"RX_REC_FULL_INT_CLR", 11, 1, Write, "Set this bit to clear the rx_rec_full_int interrupt.">,
      Field<"TX_SEND_EMPTY_INT_CLR", 12, 1, Write, "Set this bit to clear the tx_send_empty_int interrupt.">,
    ], "">,
    Register<"INT_ENA", 0x28, 32, [
      Field<"RXFIFO_FULL_INT_ENA", 0, 1, ReadWrite, "The enable bit for rxfifo_full_int interrupt.">,
      Field<"TXFIFO_EMPTY_INT_ENA", 1, 1, ReadWrite, "The enable bit for txfifo_empty_int interrupt.">,
      Field<"RXFIFO_OVF_INT_ENA", 2, 1, ReadWrite, "The enable bit for rxfifo_ovf_int interrupt.">,
      Field<"END_DETECT_INT_ENA", 3, 1, ReadWrite, "The enable bit for end_detect_int interrupt.">,
      Field<"SLAVE_TRAN_COMP_INT_ENA", 4, 1, ReadWrite, "The enable bit for slave_tran_comp_int interrupt.">,
      Field<"ARBITRATION_LOST_INT_ENA", 5, 1, ReadWrite, "The enable bit for arbitration_lost_int interrupt.">,
      Field<"MASTER_TRAN_COMP_INT_ENA", 6, 1, ReadWrite, "The enable bit for master_tran_comp_int interrupt.">,
      Field<"TRANS_COMPLETE_INT_ENA", 7, 1, ReadWrite, "The enable bit for trans_complete_int interrupt.">,
      Field<"TIME_OUT_INT_ENA", 8, 1, ReadWrite, "The enable bit for time_out_int interrupt.">,
      Field<"TRANS_START_INT_ENA", 9, 1, ReadWrite, "The enable bit for trans_start_int interrupt.">,
      Field<"ACK_ERR_INT_ENA", 10, 1, ReadWrite, "The enable bit for ack_err_int interrupt.">,
      Field<"RX_REC_FULL_INT_ENA", 11, 1, ReadWrite, "The enable bit for rx_rec_full_int interrupt.">,
      Field<"TX_SEND_EMPTY_INT_ENA", 12, 1, ReadWrite, "The enable bit for tx_send_empty_int interrupt.">,
    ], "">,
    Register<"INT_STATUS", 0x2c, 32, [
      Field<"RXFIFO_FULL_INT_ST", 0, 1, Read, "The masked interrupt status for rxfifo_full_int interrupt.">,
      Field<"TXFIFO_EMPTY_INT_ST", 1, 1, Read, "The masked interrupt status for txfifo_empty_int interrupt.">,
      Field<"RXFIFO_OVF_INT_ST", 2, 1, Read, "The masked interrupt status for rxfifo_ovf_int interrupt.">,
      Field<"END_DETECT_INT_ST", 3, 1, Read, "The masked interrupt status for end_detect_int interrupt.">,
      Field<"SLAVE_TRAN_COMP_INT_ST", 4, 1, Read, "The masked interrupt status for slave_tran_comp_int interrupt.">,
      Field<"ARBITRATION_LOST_INT_ST", 5, 1, Read, "The masked interrupt status for arbitration_lost_int interrupt.">,
      Field<"MASTER_TRAN_COMP_INT_ST", 6, 1, Read, "The masked interrupt status for master_tran_comp_int interrupt.">,
      Field<"TRANS_COMPLETE_INT_ST", 7, 1, Read, "The masked interrupt status for trans_complete_int interrupt.">,
      Field<"TIME_OUT_INT_ST", 8, 1, Read, "The masked interrupt status for time_out_int interrupt.">,
      Field<"TRANS_START_INT_ST", 9, 1, Read, "The masked interrupt status for trans_start_int interrupt.">,
      Field<"ACK_ERR_INT_ST", 10, 1, Read, "The masked interrupt status for ack_err_int interrupt.">,
      Field<"RX_REC_FULL_INT_ST", 11, 1, Read, "The masked interrupt status for rx_rec_full_int interrupt.">,
      Field<"TX_SEND_EMPTY_INT_ST", 12, 1, Read, "The masked interrupt status for tx_send_empty_int interrupt.">,
    ], "">,
    Register<"SDA_HOLD", 0x30, 32, [
      Field<"TIME", 0, 10, ReadWrite, "This register is used to configure the clock num I2C used to hold the data after the negedge of SCL.">,
    ], "">,
    Register<"SDA_SAMPLE", 0x34, 32, [
      Field<"TIME", 0, 10, ReadWrite, "This register is used to configure the clock num I2C used to sample data on SDA after the posedge of SCL">,
    ], "">,
    Register<"SCL_HIGH_PERIOD", 0x38, 32, [
      Field<"SCL_HIGH_PERIOD", 0, 14, ReadWrite, "This register is used to configure the clock num during SCL is low level.">,
    ], "">,
    Register<"SCL_START_HOLD", 0x40, 32, [
      Field<"TIME", 0, 10, ReadWrite, "This register is used to configure the clock num between the negedge of SDA and negedge of SCL for start mark.">,
    ], "">,
    Register<"SCL_RSTART_SETUP", 0x44, 32, [
      Field<"TIME", 0, 10, ReadWrite, "This register is used to configure the clock num between the posedge of SCL and the negedge of SDA for restart mark.">,
    ], "">,
    Register<"SCL_STOP_HOLD", 0x48, 32, [
      Field<"TIME", 0, 14, ReadWrite, "This register is used to configure the clock num after the STOP bit's posedge.">,
    ], "">,
    Register<"SCL_STOP_SETUP", 0x4c, 32, [
      Field<"TIME", 0, 10, ReadWrite, "This register is used to configure the clock num between the posedge of SCL and the posedge of SDA.">,
    ], "">,
    Register<"SCL_FILTER_CFG", 0x50, 32, [
      Field<"SCL_FILTER_THRES", 0, 3, ReadWrite, "When input SCL's pulse width is smaller than this register value I2C ignores this pulse.">,
      Field<"SCL_FILTER_EN", 3, 1, ReadWrite, "This is the filter enable bit for SCL.">,
    ], "">,
    Register<"SDA_FILTER_CFG", 0x54, 32, [
      Field<"SDA_FILTER_THRES", 0, 3, ReadWrite, "When input SCL's pulse width is smaller than this register value I2C ignores this pulse.">,
      Field<"SDA_FILTER_EN", 3, 1, ReadWrite, "This is the filter enable bit for SDA.">,
    ], "">,
    RepeatingRegister<"COMD", 16, 0x58, 32, [
      Field<"COMMAND", 0, 14, ReadWrite, "This is the content of command0. It consists of three part. op_code is the command 0: RSTART 1: WRITE 2: READ 3: STOP . 4:END. Byte_num represent the number of data need to be send or data need to be received. ack_check_en ack_exp and ack value are used to control the ack bit.">,
      Field<"COMMAND_DONE", 31, 1, ReadWrite, "When command0 is done in I2C Master mode this bit changes to high level.">,
    ], "">,
    Register<"DATE", 0xf8, 32, [
      Field<"DATE", 0, 32, ReadWrite>,
    ], "">,
    Register<"FIFO_START_ADDR", 0x100, 32, [], "">,
  ];
}

class I2C0Instance<string Name, int Base> : PeripheralInstance<Name, Base, I2C0Peripheral>;
def I2C0 : I2C0Instance<"I2C0", 0x3ff53000>;
def I2C1 : I2C0Instance<"I2C1", 0x3ff67000>;

#endif // _PERIPHERALS_I2C0_TD
