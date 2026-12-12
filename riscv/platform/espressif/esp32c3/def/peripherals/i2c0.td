#ifndef _PERIPHERALS_I2C0_TD
#define _PERIPHERALS_I2C0_TD

include "base.td"

def I2C0Peripheral : PeripheralType<"I2C0", "I2C (Inter-Integrated Circuit) Controller 0"> {
  let accessWidth = 32;
  let registers = [
    Register<"SCL_LOW_PERIOD", 0x0, 32, [
      Field<"SCL_LOW_PERIOD", 0, 9, ReadWrite, "reg_scl_low_period">,
    ], "I2C_SCL_LOW_PERIOD_REG">,
    Register<"CTR", 0x4, 32, [
      Field<"SDA_FORCE_OUT", 0, 1, ReadWrite, "reg_sda_force_out">,
      Field<"SCL_FORCE_OUT", 1, 1, ReadWrite, "reg_scl_force_out">,
      Field<"SAMPLE_SCL_LEVEL", 2, 1, ReadWrite, "reg_sample_scl_level">,
      Field<"RX_FULL_ACK_LEVEL", 3, 1, ReadWrite, "reg_rx_full_ack_level">,
      Field<"MS_MODE", 4, 1, ReadWrite, "reg_ms_mode">,
      Field<"TRANS_START", 5, 1, WriteOneToSet, "reg_trans_start">,
      Field<"TX_LSB_FIRST", 6, 1, ReadWrite, "reg_tx_lsb_first">,
      Field<"RX_LSB_FIRST", 7, 1, ReadWrite, "reg_rx_lsb_first">,
      Field<"CLK_EN", 8, 1, ReadWrite, "reg_clk_en">,
      Field<"ARBITRATION_EN", 9, 1, ReadWrite, "reg_arbitration_en">,
      Field<"FSM_RST", 10, 1, WriteOneToSet, "reg_fsm_rst">,
      Field<"CONF_UPGATE", 11, 1, WriteOneToSet, "reg_conf_upgate">,
      Field<"SLV_TX_AUTO_START_EN", 12, 1, ReadWrite, "reg_slv_tx_auto_start_en">,
      Field<"ADDR_10BIT_RW_CHECK_EN", 13, 1, ReadWrite, "reg_addr_10bit_rw_check_en">,
      Field<"ADDR_BROADCASTING_EN", 14, 1, ReadWrite, "reg_addr_broadcasting_en">,
    ], "I2C_CTR_REG">,
    Register<"SR", 0x8, 32, [
      Field<"RESP_REC", 0, 1, Read, "reg_resp_rec">,
      Field<"SLAVE_RW", 1, 1, Read, "reg_slave_rw">,
      Field<"ARB_LOST", 3, 1, Read, "reg_arb_lost">,
      Field<"BUS_BUSY", 4, 1, Read, "reg_bus_busy">,
      Field<"SLAVE_ADDRESSED", 5, 1, Read, "reg_slave_addressed">,
      Field<"RXFIFO_CNT", 8, 6, Read, "reg_rxfifo_cnt">,
      Field<"STRETCH_CAUSE", 14, 2, Read, "reg_stretch_cause">,
      Field<"TXFIFO_CNT", 18, 6, Read, "reg_txfifo_cnt">,
      Field<"SCL_MAIN_STATE_LAST", 24, 3, Read, "reg_scl_main_state_last">,
      Field<"SCL_STATE_LAST", 28, 3, Read, "reg_scl_state_last">,
    ], "I2C_SR_REG">,
    Register<"TO", 0xc, 32, [
      Field<"TIME_OUT_VALUE", 0, 5, ReadWrite, "reg_time_out_value">,
      Field<"TIME_OUT_EN", 5, 1, ReadWrite, "reg_time_out_en">,
    ], "I2C_TO_REG">,
    Register<"SLAVE_ADDR", 0x10, 32, [
      Field<"SLAVE_ADDR", 0, 15, ReadWrite, "reg_slave_addr">,
      Field<"ADDR_10BIT_EN", 31, 1, ReadWrite, "reg_addr_10bit_en">,
    ], "I2C_SLAVE_ADDR_REG">,
    Register<"FIFO_ST", 0x14, 32, [
      Field<"RXFIFO_RADDR", 0, 5, Read, "reg_rxfifo_raddr">,
      Field<"RXFIFO_WADDR", 5, 5, Read, "reg_rxfifo_waddr">,
      Field<"TXFIFO_RADDR", 10, 5, Read, "reg_txfifo_raddr">,
      Field<"TXFIFO_WADDR", 15, 5, Read, "reg_txfifo_waddr">,
      Field<"SLAVE_RW_POINT", 22, 8, Read, "reg_slave_rw_point">,
    ], "I2C_FIFO_ST_REG">,
    Register<"FIFO_CONF", 0x18, 32, [
      Field<"RXFIFO_WM_THRHD", 0, 5, ReadWrite, "reg_rxfifo_wm_thrhd">,
      Field<"TXFIFO_WM_THRHD", 5, 5, ReadWrite, "reg_txfifo_wm_thrhd">,
      Field<"NONFIFO_EN", 10, 1, ReadWrite, "reg_nonfifo_en">,
      Field<"FIFO_ADDR_CFG_EN", 11, 1, ReadWrite, "reg_fifo_addr_cfg_en">,
      Field<"RX_FIFO_RST", 12, 1, ReadWrite, "reg_rx_fifo_rst">,
      Field<"TX_FIFO_RST", 13, 1, ReadWrite, "reg_tx_fifo_rst">,
      Field<"FIFO_PRT_EN", 14, 1, ReadWrite, "reg_fifo_prt_en">,
    ], "I2C_FIFO_CONF_REG">,
    Register<"DATA", 0x1c, 32, [
      Field<"FIFO_RDATA", 0, 8, ReadWrite, "reg_fifo_rdata">,
    ], "I2C_FIFO_DATA_REG">,
    Register<"INT_RAW", 0x20, 32, [
      Field<"RXFIFO_WM_INT_RAW", 0, 1, ReadWriteOneToClear, "reg_rxfifo_wm_int_raw">,
      Field<"TXFIFO_WM_INT_RAW", 1, 1, ReadWriteOneToClear, "reg_txfifo_wm_int_raw">,
      Field<"RXFIFO_OVF_INT_RAW", 2, 1, ReadWriteOneToClear, "reg_rxfifo_ovf_int_raw">,
      Field<"END_DETECT_INT_RAW", 3, 1, ReadWriteOneToClear, "reg_end_detect_int_raw">,
      Field<"BYTE_TRANS_DONE_INT_RAW", 4, 1, ReadWriteOneToClear, "reg_byte_trans_done_int_raw">,
      Field<"ARBITRATION_LOST_INT_RAW", 5, 1, ReadWriteOneToClear, "reg_arbitration_lost_int_raw">,
      Field<"MST_TXFIFO_UDF_INT_RAW", 6, 1, ReadWriteOneToClear, "reg_mst_txfifo_udf_int_raw">,
      Field<"TRANS_COMPLETE_INT_RAW", 7, 1, ReadWriteOneToClear, "reg_trans_complete_int_raw">,
      Field<"TIME_OUT_INT_RAW", 8, 1, ReadWriteOneToClear, "reg_time_out_int_raw">,
      Field<"TRANS_START_INT_RAW", 9, 1, ReadWriteOneToClear, "reg_trans_start_int_raw">,
      Field<"NACK_INT_RAW", 10, 1, ReadWriteOneToClear, "reg_nack_int_raw">,
      Field<"TXFIFO_OVF_INT_RAW", 11, 1, ReadWriteOneToClear, "reg_txfifo_ovf_int_raw">,
      Field<"RXFIFO_UDF_INT_RAW", 12, 1, ReadWriteOneToClear, "reg_rxfifo_udf_int_raw">,
      Field<"SCL_ST_TO_INT_RAW", 13, 1, ReadWriteOneToClear, "reg_scl_st_to_int_raw">,
      Field<"SCL_MAIN_ST_TO_INT_RAW", 14, 1, ReadWriteOneToClear, "reg_scl_main_st_to_int_raw">,
      Field<"DET_START_INT_RAW", 15, 1, ReadWriteOneToClear, "reg_det_start_int_raw">,
      Field<"SLAVE_STRETCH_INT_RAW", 16, 1, ReadWriteOneToClear, "reg_slave_stretch_int_raw">,
      Field<"GENERAL_CALL_INT_RAW", 17, 1, ReadWriteOneToClear, "reg_general_call_int_raw">,
    ], "I2C_INT_RAW_REG">,
    Register<"INT_CLR", 0x24, 32, [
      Field<"RXFIFO_WM_INT_CLR", 0, 1, WriteOneToClear, "reg_rxfifo_wm_int_clr">,
      Field<"TXFIFO_WM_INT_CLR", 1, 1, WriteOneToClear, "reg_txfifo_wm_int_clr">,
      Field<"RXFIFO_OVF_INT_CLR", 2, 1, WriteOneToClear, "reg_rxfifo_ovf_int_clr">,
      Field<"END_DETECT_INT_CLR", 3, 1, WriteOneToClear, "reg_end_detect_int_clr">,
      Field<"BYTE_TRANS_DONE_INT_CLR", 4, 1, WriteOneToClear, "reg_byte_trans_done_int_clr">,
      Field<"ARBITRATION_LOST_INT_CLR", 5, 1, WriteOneToClear, "reg_arbitration_lost_int_clr">,
      Field<"MST_TXFIFO_UDF_INT_CLR", 6, 1, WriteOneToClear, "reg_mst_txfifo_udf_int_clr">,
      Field<"TRANS_COMPLETE_INT_CLR", 7, 1, WriteOneToClear, "reg_trans_complete_int_clr">,
      Field<"TIME_OUT_INT_CLR", 8, 1, WriteOneToClear, "reg_time_out_int_clr">,
      Field<"TRANS_START_INT_CLR", 9, 1, WriteOneToClear, "reg_trans_start_int_clr">,
      Field<"NACK_INT_CLR", 10, 1, WriteOneToClear, "reg_nack_int_clr">,
      Field<"TXFIFO_OVF_INT_CLR", 11, 1, WriteOneToClear, "reg_txfifo_ovf_int_clr">,
      Field<"RXFIFO_UDF_INT_CLR", 12, 1, WriteOneToClear, "reg_rxfifo_udf_int_clr">,
      Field<"SCL_ST_TO_INT_CLR", 13, 1, WriteOneToClear, "reg_scl_st_to_int_clr">,
      Field<"SCL_MAIN_ST_TO_INT_CLR", 14, 1, WriteOneToClear, "reg_scl_main_st_to_int_clr">,
      Field<"DET_START_INT_CLR", 15, 1, WriteOneToClear, "reg_det_start_int_clr">,
      Field<"SLAVE_STRETCH_INT_CLR", 16, 1, WriteOneToClear, "reg_slave_stretch_int_clr">,
      Field<"GENERAL_CALL_INT_CLR", 17, 1, WriteOneToClear, "reg_general_call_int_clr">,
    ], "I2C_INT_CLR_REG">,
    Register<"INT_ENA", 0x28, 32, [
      Field<"RXFIFO_WM_INT_ENA", 0, 1, ReadWrite, "reg_rxfifo_wm_int_ena">,
      Field<"TXFIFO_WM_INT_ENA", 1, 1, ReadWrite, "reg_txfifo_wm_int_ena">,
      Field<"RXFIFO_OVF_INT_ENA", 2, 1, ReadWrite, "reg_rxfifo_ovf_int_ena">,
      Field<"END_DETECT_INT_ENA", 3, 1, ReadWrite, "reg_end_detect_int_ena">,
      Field<"BYTE_TRANS_DONE_INT_ENA", 4, 1, ReadWrite, "reg_byte_trans_done_int_ena">,
      Field<"ARBITRATION_LOST_INT_ENA", 5, 1, ReadWrite, "reg_arbitration_lost_int_ena">,
      Field<"MST_TXFIFO_UDF_INT_ENA", 6, 1, ReadWrite, "reg_mst_txfifo_udf_int_ena">,
      Field<"TRANS_COMPLETE_INT_ENA", 7, 1, ReadWrite, "reg_trans_complete_int_ena">,
      Field<"TIME_OUT_INT_ENA", 8, 1, ReadWrite, "reg_time_out_int_ena">,
      Field<"TRANS_START_INT_ENA", 9, 1, ReadWrite, "reg_trans_start_int_ena">,
      Field<"NACK_INT_ENA", 10, 1, ReadWrite, "reg_nack_int_ena">,
      Field<"TXFIFO_OVF_INT_ENA", 11, 1, ReadWrite, "reg_txfifo_ovf_int_ena">,
      Field<"RXFIFO_UDF_INT_ENA", 12, 1, ReadWrite, "reg_rxfifo_udf_int_ena">,
      Field<"SCL_ST_TO_INT_ENA", 13, 1, ReadWrite, "reg_scl_st_to_int_ena">,
      Field<"SCL_MAIN_ST_TO_INT_ENA", 14, 1, ReadWrite, "reg_scl_main_st_to_int_ena">,
      Field<"DET_START_INT_ENA", 15, 1, ReadWrite, "reg_det_start_int_ena">,
      Field<"SLAVE_STRETCH_INT_ENA", 16, 1, ReadWrite, "reg_slave_stretch_int_ena">,
      Field<"GENERAL_CALL_INT_ENA", 17, 1, ReadWrite, "reg_general_call_int_ena">,
    ], "I2C_INT_ENA_REG">,
    Register<"INT_STATUS", 0x2c, 32, [
      Field<"RXFIFO_WM_INT_ST", 0, 1, Read, "reg_rxfifo_wm_int_st">,
      Field<"TXFIFO_WM_INT_ST", 1, 1, Read, "reg_txfifo_wm_int_st">,
      Field<"RXFIFO_OVF_INT_ST", 2, 1, Read, "reg_rxfifo_ovf_int_st">,
      Field<"END_DETECT_INT_ST", 3, 1, Read, "reg_end_detect_int_st">,
      Field<"BYTE_TRANS_DONE_INT_ST", 4, 1, Read, "reg_byte_trans_done_int_st">,
      Field<"ARBITRATION_LOST_INT_ST", 5, 1, Read, "reg_arbitration_lost_int_st">,
      Field<"MST_TXFIFO_UDF_INT_ST", 6, 1, Read, "reg_mst_txfifo_udf_int_st">,
      Field<"TRANS_COMPLETE_INT_ST", 7, 1, Read, "reg_trans_complete_int_st">,
      Field<"TIME_OUT_INT_ST", 8, 1, Read, "reg_time_out_int_st">,
      Field<"TRANS_START_INT_ST", 9, 1, Read, "reg_trans_start_int_st">,
      Field<"NACK_INT_ST", 10, 1, Read, "reg_nack_int_st">,
      Field<"TXFIFO_OVF_INT_ST", 11, 1, Read, "reg_txfifo_ovf_int_st">,
      Field<"RXFIFO_UDF_INT_ST", 12, 1, Read, "reg_rxfifo_udf_int_st">,
      Field<"SCL_ST_TO_INT_ST", 13, 1, Read, "reg_scl_st_to_int_st">,
      Field<"SCL_MAIN_ST_TO_INT_ST", 14, 1, Read, "reg_scl_main_st_to_int_st">,
      Field<"DET_START_INT_ST", 15, 1, Read, "reg_det_start_int_st">,
      Field<"SLAVE_STRETCH_INT_ST", 16, 1, Read, "reg_slave_stretch_int_st">,
      Field<"GENERAL_CALL_INT_ST", 17, 1, Read, "reg_general_call_int_st">,
    ], "I2C_INT_STATUS_REG">,
    Register<"SDA_HOLD", 0x30, 32, [
      Field<"TIME", 0, 9, ReadWrite, "reg_sda_hold_time">,
    ], "I2C_SDA_HOLD_REG">,
    Register<"SDA_SAMPLE", 0x34, 32, [
      Field<"TIME", 0, 9, ReadWrite, "reg_sda_sample_time">,
    ], "I2C_SDA_SAMPLE_REG">,
    Register<"SCL_HIGH_PERIOD", 0x38, 32, [
      Field<"SCL_HIGH_PERIOD", 0, 9, ReadWrite, "reg_scl_high_period">,
      Field<"SCL_WAIT_HIGH_PERIOD", 9, 7, ReadWrite, "reg_scl_wait_high_period">,
    ], "I2C_SCL_HIGH_PERIOD_REG">,
    Register<"SCL_START_HOLD", 0x40, 32, [
      Field<"TIME", 0, 9, ReadWrite, "reg_scl_start_hold_time">,
    ], "I2C_SCL_START_HOLD_REG">,
    Register<"SCL_RSTART_SETUP", 0x44, 32, [
      Field<"TIME", 0, 9, ReadWrite, "reg_scl_rstart_setup_time">,
    ], "I2C_SCL_RSTART_SETUP_REG">,
    Register<"SCL_STOP_HOLD", 0x48, 32, [
      Field<"TIME", 0, 9, ReadWrite, "reg_scl_stop_hold_time">,
    ], "I2C_SCL_STOP_HOLD_REG">,
    Register<"SCL_STOP_SETUP", 0x4c, 32, [
      Field<"TIME", 0, 9, ReadWrite, "reg_scl_stop_setup_time">,
    ], "I2C_SCL_STOP_SETUP_REG">,
    Register<"FILTER_CFG", 0x50, 32, [
      Field<"SCL_FILTER_THRES", 0, 4, ReadWrite, "reg_scl_filter_thres">,
      Field<"SDA_FILTER_THRES", 4, 4, ReadWrite, "reg_sda_filter_thres">,
      Field<"SCL_FILTER_EN", 8, 1, ReadWrite, "reg_scl_filter_en">,
      Field<"SDA_FILTER_EN", 9, 1, ReadWrite, "reg_sda_filter_en">,
    ], "I2C_FILTER_CFG_REG">,
    Register<"CLK_CONF", 0x54, 32, [
      Field<"SCLK_DIV_NUM", 0, 8, ReadWrite, "reg_sclk_div_num">,
      Field<"SCLK_DIV_A", 8, 6, ReadWrite, "reg_sclk_div_a">,
      Field<"SCLK_DIV_B", 14, 6, ReadWrite, "reg_sclk_div_b">,
      Field<"SCLK_SEL", 20, 1, ReadWrite, "reg_sclk_sel">,
      Field<"SCLK_ACTIVE", 21, 1, ReadWrite, "reg_sclk_active">,
    ], "I2C_CLK_CONF_REG">,
    RepeatingRegister<"COMD", 8, 0x58, 32, [
      Field<"COMMAND", 0, 14, ReadWrite, "reg_command">,
      Field<"COMMAND_DONE", 31, 1, ReadWrite, "reg_command_done">,
    ], "I2C_COMD%s_REG">,
    Register<"SCL_ST_TIME_OUT", 0x78, 32, [
      Field<"SCL_ST_TO_I2C", 0, 5, ReadWrite, "reg_scl_st_to_regno more than 23">,
    ], "I2C_SCL_ST_TIME_OUT_REG">,
    Register<"SCL_MAIN_ST_TIME_OUT", 0x7c, 32, [
      Field<"SCL_MAIN_ST_TO_I2C", 0, 5, ReadWrite, "reg_scl_main_st_to_regno more than 23">,
    ], "I2C_SCL_MAIN_ST_TIME_OUT_REG">,
    Register<"SCL_SP_CONF", 0x80, 32, [
      Field<"SCL_RST_SLV_EN", 0, 1, ReadWriteOneToSet, "reg_scl_rst_slv_en">,
      Field<"SCL_RST_SLV_NUM", 1, 5, ReadWrite, "reg_scl_rst_slv_num">,
      Field<"SCL_PD_EN", 6, 1, ReadWrite, "reg_scl_pd_en">,
      Field<"SDA_PD_EN", 7, 1, ReadWrite, "reg_sda_pd_en">,
    ], "I2C_SCL_SP_CONF_REG">,
    Register<"SCL_STRETCH_CONF", 0x84, 32, [
      Field<"STRETCH_PROTECT_NUM", 0, 10, ReadWrite, "reg_stretch_protect_num">,
      Field<"SLAVE_SCL_STRETCH_EN", 10, 1, ReadWrite, "reg_slave_scl_stretch_en">,
      Field<"SLAVE_SCL_STRETCH_CLR", 11, 1, WriteOneToClear, "reg_slave_scl_stretch_clr">,
      Field<"SLAVE_BYTE_ACK_CTL_EN", 12, 1, ReadWrite, "reg_slave_byte_ack_ctl_en">,
      Field<"SLAVE_BYTE_ACK_LVL", 13, 1, ReadWrite, "reg_slave_byte_ack_lvl">,
    ], "I2C_SCL_STRETCH_CONF_REG">,
    Register<"DATE", 0xf8, 32, [
      Field<"DATE", 0, 32, ReadWrite, "reg_date">,
    ], "I2C_DATE_REG">,
    Register<"TXFIFO_START_ADDR", 0x100, 32, [
      Field<"TXFIFO_START_ADDR", 0, 32, Read, "reg_txfifo_start_addr.">,
    ], "I2C_TXFIFO_START_ADDR_REG">,
    Register<"RXFIFO_START_ADDR", 0x180, 32, [
      Field<"RXFIFO_START_ADDR", 0, 32, Read, "reg_rxfifo_start_addr.">,
    ], "I2C_RXFIFO_START_ADDR_REG">,
  ];
}

class I2C0Instance<string Name, int Base> : PeripheralInstance<Name, Base, I2C0Peripheral>;
def I2C0 : I2C0Instance<"I2C0", 0x60013000>;

#endif // _PERIPHERALS_I2C0_TD
