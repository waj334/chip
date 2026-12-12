#ifndef _PERIPHERALS_RMT_TD
#define _PERIPHERALS_RMT_TD

include "base.td"

def RMTPeripheral : PeripheralType<"RMT", "Remote Control"> {
  let accessWidth = 32;
  let registers = [
    RepeatingRegister<"CHDATA", 4, 0x0, 32, [
      Field<"DATA", 0, 32, ReadWrite, "Reserved.">,
    ], "RMT_CH%sDATA_REG.">,
    RepeatingRegister<"CH_TX_CONF0", 2, 0x10, 32, [
      Field<"TX_START", 0, 1, WriteOneToSet, "reg_tx_start_ch0.">,
      Field<"MEM_RD_RST", 1, 1, WriteOneToSet, "reg_mem_rd_rst_ch0.">,
      Field<"APB_MEM_RST", 2, 1, WriteOneToSet, "reg_apb_mem_rst_ch0.">,
      Field<"TX_CONTI_MODE", 3, 1, ReadWrite, "reg_tx_conti_mode_ch0.">,
      Field<"MEM_TX_WRAP_EN", 4, 1, ReadWrite, "reg_mem_tx_wrap_en_ch0.">,
      Field<"IDLE_OUT_LV", 5, 1, ReadWrite, "reg_idle_out_lv_ch0.">,
      Field<"IDLE_OUT_EN", 6, 1, ReadWrite, "reg_idle_out_en_ch0.">,
      Field<"TX_STOP", 7, 1, ReadWriteOneToSet, "reg_tx_stop_ch0.">,
      Field<"DIV_CNT", 8, 8, ReadWrite, "reg_div_cnt_ch0.">,
      Field<"MEM_SIZE", 16, 3, ReadWrite, "reg_mem_size_ch0.">,
      Field<"CARRIER_EFF_EN", 20, 1, ReadWrite, "reg_carrier_eff_en_ch0.">,
      Field<"CARRIER_EN", 21, 1, ReadWrite, "reg_carrier_en_ch0.">,
      Field<"CARRIER_OUT_LV", 22, 1, ReadWrite, "reg_carrier_out_lv_ch0.">,
      Field<"AFIFO_RST", 23, 1, WriteOneToSet, "reg_afifo_rst_ch0.">,
      Field<"CONF_UPDATE", 24, 1, WriteOneToSet, "reg_reg_conf_update_ch0.">,
    ], "RMT_CH%sCONF%s_REG.">,
    RepeatingRegister<"CH_RX_CONF0", 2, 0x18, 32, [
      Field<"DIV_CNT", 0, 8, ReadWrite, "reg_div_cnt_ch2.">,
      Field<"IDLE_THRES", 8, 15, ReadWrite, "reg_idle_thres_ch2.">,
      Field<"MEM_SIZE", 23, 3, ReadWrite, "reg_mem_size_ch2.">,
      Field<"CARRIER_EN", 28, 1, ReadWrite, "reg_carrier_en_ch2.">,
      Field<"CARRIER_OUT_LV", 29, 1, ReadWrite, "reg_carrier_out_lv_ch2.">,
    ], "RMT_CH2CONF0_REG.">,
    RepeatingRegister<"CH_RX_CONF1", 2, 0x1c, 32, [
      Field<"RX_EN", 0, 1, ReadWrite, "reg_rx_en_ch2.">,
      Field<"MEM_WR_RST", 1, 1, WriteOneToSet, "reg_mem_wr_rst_ch2.">,
      Field<"APB_MEM_RST", 2, 1, WriteOneToSet, "reg_apb_mem_rst_ch2.">,
      Field<"MEM_OWNER", 3, 1, ReadWriteOneToSet, "reg_mem_owner_ch2.">,
      Field<"RX_FILTER_EN", 4, 1, ReadWrite, "reg_rx_filter_en_ch2.">,
      Field<"RX_FILTER_THRES", 5, 8, ReadWrite, "reg_rx_filter_thres_ch2.">,
      Field<"MEM_RX_WRAP_EN", 13, 1, ReadWrite, "reg_mem_rx_wrap_en_ch2.">,
      Field<"AFIFO_RST", 14, 1, WriteOneToSet, "reg_afifo_rst_ch2.">,
      Field<"CONF_UPDATE", 15, 1, WriteOneToSet, "reg_conf_update_ch2.">,
    ], "RMT_CH2CONF1_REG.">,
    RepeatingRegister<"CH_TX_STATUS", 2, 0x28, 32, [
      Field<"MEM_RADDR_EX", 0, 9, Read, "reg_mem_raddr_ex_ch0.">,
      Field<"STATE", 9, 3, Read, "reg_state_ch0.">,
      Field<"APB_MEM_WADDR", 12, 9, Read, "reg_apb_mem_waddr_ch0.">,
      Field<"APB_MEM_RD_ERR", 21, 1, Read, "reg_apb_mem_rd_err_ch0.">,
      Field<"MEM_EMPTY", 22, 1, Read, "reg_mem_empty_ch0.">,
      Field<"APB_MEM_WR_ERR", 23, 1, Read, "reg_apb_mem_wr_err_ch0.">,
      Field<"APB_MEM_RADDR", 24, 8, Read, "reg_apb_mem_raddr_ch0.">,
    ], "RMT_CH%sSTATUS_REG.">,
    RepeatingRegister<"CH_RX_STATUS", 2, 0x30, 32, [
      Field<"MEM_WADDR_EX", 0, 9, Read, "reg_mem_waddr_ex_ch2.">,
      Field<"APB_MEM_RADDR", 12, 9, Read, "reg_apb_mem_raddr_ch2.">,
      Field<"STATE", 22, 3, Read, "reg_state_ch2.">,
      Field<"MEM_OWNER_ERR", 25, 1, Read, "reg_mem_owner_err_ch2.">,
      Field<"MEM_FULL", 26, 1, Read, "reg_mem_full_ch2.">,
      Field<"APB_MEM_RD_ERR", 27, 1, Read, "reg_apb_mem_rd_err_ch2.">,
    ], "RMT_CH2STATUS_REG.">,
    Register<"INT_RAW", 0x38, 32, [
      Field<"CH_TX_END", 0, 1, ReadWrite, "reg_ch%s_tx_end_int_raw.">,
      Field<"CH_RX_END", 2, 1, ReadWrite, "reg_ch2_rx_end_int_raw.">,
      Field<"CH_TX_ERR", 4, 1, ReadWrite, "reg_ch%s_err_int_raw.">,
      Field<"CH_RX_ERR", 6, 1, ReadWrite, "reg_ch2_err_int_raw.">,
      Field<"CH_TX_THR_EVENT", 8, 1, ReadWrite, "reg_ch%s_tx_thr_event_int_raw.">,
      Field<"CH_RX_THR_EVENT", 10, 1, ReadWrite, "reg_ch2_rx_thr_event_int_raw.">,
      Field<"CH_TX_LOOP", 12, 1, ReadWrite, "reg_ch%s_tx_loop_int_raw.">,
    ], "RMT_INT_RAW_REG.">,
    Register<"INT_ST", 0x3c, 32, [
      Field<"CH_TX_END", 0, 1, Read, "reg_ch%s_tx_end_int_st.">,
      Field<"CH_RX_END", 2, 1, Read, "reg_ch2_rx_end_int_st.">,
      Field<"CH_TX_ERR", 4, 1, Read, "reg_ch%s_err_int_st.">,
      Field<"CH_RX_ERR", 6, 1, Read, "reg_ch2_err_int_st.">,
      Field<"CH_TX_THR_EVENT", 8, 1, Read, "reg_ch%s_tx_thr_event_int_st.">,
      Field<"CH_RX_THR_EVENT", 10, 1, Read, "reg_ch2_rx_thr_event_int_st.">,
      Field<"CH_TX_LOOP", 12, 1, Read, "reg_ch%s_tx_loop_int_st.">,
    ], "RMT_INT_ST_REG.">,
    Register<"INT_ENA", 0x40, 32, [
      Field<"CH_TX_END", 0, 1, ReadWrite, "reg_ch%s_tx_end_int_ena.">,
      Field<"CH_RX_END", 2, 1, ReadWrite, "reg_ch2_rx_end_int_ena.">,
      Field<"CH_TX_ERR", 4, 1, ReadWrite, "reg_ch%s_err_int_ena.">,
      Field<"CH_RX_ERR", 6, 1, ReadWrite, "reg_ch2_err_int_ena.">,
      Field<"CH_TX_THR_EVENT", 8, 1, ReadWrite, "reg_ch%s_tx_thr_event_int_ena.">,
      Field<"CH_RX_THR_EVENT", 10, 1, ReadWrite, "reg_ch2_rx_thr_event_int_ena.">,
      Field<"CH_TX_LOOP", 12, 1, ReadWrite, "reg_ch%s_tx_loop_int_ena.">,
    ], "RMT_INT_ENA_REG.">,
    Register<"INT_CLR", 0x44, 32, [
      Field<"CH_TX_END", 0, 1, Write, "reg_ch%s_tx_end_int_clr.">,
      Field<"CH_RX_END", 2, 1, Write, "reg_ch2_rx_end_int_clr.">,
      Field<"CH_TX_ERR", 4, 1, Write, "reg_ch%s_err_int_clr.">,
      Field<"CH_RX_ERR", 6, 1, Write, "reg_ch2_err_int_clr.">,
      Field<"CH_TX_THR_EVENT", 8, 1, Write, "reg_ch%s_tx_thr_event_int_clr.">,
      Field<"CH_RX_THR_EVENT", 10, 1, Write, "reg_ch2_rx_thr_event_int_clr.">,
      Field<"CH_TX_LOOP", 12, 1, Write, "reg_ch%s_tx_loop_int_clr.">,
    ], "RMT_INT_CLR_REG.">,
    RepeatingRegister<"CHCARRIER_DUTY", 2, 0x48, 32, [
      Field<"CARRIER_LOW", 0, 16, ReadWrite, "reg_carrier_low_ch0.">,
      Field<"CARRIER_HIGH", 16, 16, ReadWrite, "reg_carrier_high_ch0.">,
    ], "RMT_CH%sCARRIER_DUTY_REG.">,
    RepeatingRegister<"CH_RX_CARRIER_RM", 2, 0x50, 32, [
      Field<"CARRIER_LOW_THRES", 0, 16, ReadWrite, "reg_carrier_low_thres_ch2.">,
      Field<"CARRIER_HIGH_THRES", 16, 16, ReadWrite, "reg_carrier_high_thres_ch2.">,
    ], "RMT_CH2_RX_CARRIER_RM_REG.">,
    RepeatingRegister<"CH_TX_LIM", 2, 0x58, 32, [
      Field<"TX_LIM", 0, 9, ReadWrite, "reg_rmt_tx_lim_ch0.">,
      Field<"TX_LOOP_NUM", 9, 10, ReadWrite, "reg_rmt_tx_loop_num_ch0.">,
      Field<"TX_LOOP_CNT_EN", 19, 1, ReadWrite, "reg_rmt_tx_loop_cnt_en_ch0.">,
      Field<"LOOP_COUNT_RESET", 20, 1, WriteOneToSet, "reg_loop_count_reset_ch0.">,
    ], "RMT_CH%s_TX_LIM_REG.">,
    RepeatingRegister<"CH_RX_LIM", 2, 0x60, 32, [
      Field<"RX_LIM", 0, 9, ReadWrite, "reg_rmt_rx_lim_ch2.">,
    ], "RMT_CH2_RX_LIM_REG.">,
    Register<"SYS_CONF", 0x68, 32, [
      Field<"APB_FIFO_MASK", 0, 1, ReadWrite, "reg_apb_fifo_mask.">,
      Field<"MEM_CLK_FORCE_ON", 1, 1, ReadWrite, "reg_mem_clk_force_on.">,
      Field<"MEM_FORCE_PD", 2, 1, ReadWrite, "reg_rmt_mem_force_pd.">,
      Field<"MEM_FORCE_PU", 3, 1, ReadWrite, "reg_rmt_mem_force_pu.">,
      Field<"SCLK_DIV_NUM", 4, 8, ReadWrite, "reg_rmt_sclk_div_num.">,
      Field<"SCLK_DIV_A", 12, 6, ReadWrite, "reg_rmt_sclk_div_a.">,
      Field<"SCLK_DIV_B", 18, 6, ReadWrite, "reg_rmt_sclk_div_b.">,
      Field<"SCLK_SEL", 24, 2, ReadWrite, "reg_rmt_sclk_sel.">,
      Field<"SCLK_ACTIVE", 26, 1, ReadWrite, "reg_rmt_sclk_active.">,
      Field<"CLK_EN", 31, 1, ReadWrite, "reg_clk_en.">,
    ], "RMT_SYS_CONF_REG.">,
    Register<"TX_SIM", 0x6c, 32, [
      Field<"TX_SIM_CH0", 0, 1, ReadWrite, "reg_rmt_tx_sim_ch0.">,
      Field<"TX_SIM_CH1", 1, 1, ReadWrite, "reg_rmt_tx_sim_ch1.">,
      Field<"TX_SIM_EN", 2, 1, ReadWrite, "reg_rmt_tx_sim_en.">,
    ], "RMT_TX_SIM_REG.">,
    Register<"REF_CNT_RST", 0x70, 32, [
      Field<"CH0", 0, 1, WriteOneToSet, "reg_ref_cnt_rst_ch0.">,
      Field<"CH1", 1, 1, WriteOneToSet, "reg_ref_cnt_rst_ch1.">,
      Field<"CH2", 2, 1, WriteOneToSet, "reg_ref_cnt_rst_ch2.">,
      Field<"CH3", 3, 1, WriteOneToSet, "reg_ref_cnt_rst_ch3.">,
    ], "RMT_REF_CNT_RST_REG.">,
    Register<"DATE", 0xcc, 32, [
      Field<"DATE", 0, 28, ReadWrite, "reg_rmt_date.">,
    ], "RMT_DATE_REG.">,
  ];
}

class RMTInstance<string Name, int Base> : PeripheralInstance<Name, Base, RMTPeripheral>;
def RMT : RMTInstance<"RMT", 0x60016000>;

#endif // _PERIPHERALS_RMT_TD
