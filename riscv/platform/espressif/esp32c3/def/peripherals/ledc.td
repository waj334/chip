#ifndef _PERIPHERALS_LEDC_TD
#define _PERIPHERALS_LEDC_TD

include "base.td"

def LEDCPeripheral : PeripheralType<"LEDC", "LED Control PWM (Pulse Width Modulation)"> {
  let accessWidth = 32;
  let registers = [
    RepeatingRegister<"CH_CONF0", 6, 0x0, 32, [
      Field<"TIMER_SEL", 0, 2, ReadWrite, "reg_timer_sel_lsch0.">,
      Field<"SIG_OUT_EN", 2, 1, ReadWrite, "reg_sig_out_en_lsch0.">,
      Field<"IDLE_LV", 3, 1, ReadWrite, "reg_idle_lv_lsch0.">,
      Field<"PARA_UP", 4, 1, Write, "reg_para_up_lsch0.">,
      Field<"OVF_NUM", 5, 10, ReadWrite, "reg_ovf_num_lsch0.">,
      Field<"OVF_CNT_EN", 15, 1, ReadWrite, "reg_ovf_cnt_en_lsch0.">,
      Field<"OVF_CNT_RESET", 16, 1, Write, "reg_ovf_cnt_reset_lsch0.">,
    ], "LEDC_LSCH%s_CONF%s.">,
    RepeatingRegister<"CH_HPOINT", 6, 0x4, 32, [
      Field<"HPOINT", 0, 14, ReadWrite, "reg_hpoint_lsch0.">,
    ], "LEDC_LSCH%s_HPOINT.">,
    RepeatingRegister<"CH_DUTY", 6, 0x8, 32, [
      Field<"DUTY", 0, 19, ReadWrite, "reg_duty_lsch0.">,
    ], "LEDC_LSCH%s_DUTY.">,
    RepeatingRegister<"CH_CONF1", 6, 0xc, 32, [
      Field<"DUTY_SCALE", 0, 10, ReadWrite, "reg_duty_scale_lsch0.">,
      Field<"DUTY_CYCLE", 10, 10, ReadWrite, "reg_duty_cycle_lsch0.">,
      Field<"DUTY_NUM", 20, 10, ReadWrite, "reg_duty_num_lsch0.">,
      Field<"DUTY_INC", 30, 1, ReadWrite, "reg_duty_inc_lsch0.">,
      Field<"DUTY_START", 31, 1, ReadWrite, "reg_duty_start_lsch0.">,
    ], "LEDC_LSCH%s_CONF1.">,
    RepeatingRegister<"CH_DUTY_R", 6, 0x10, 32, [
      Field<"DUTY_R", 0, 19, Read, "reg_duty_lsch0_r.">,
    ], "LEDC_LSCH%s_DUTY_R.">,
    RepeatingRegister<"TIMER_CONF", 4, 0xa0, 32, [
      Field<"DUTY_RES", 0, 4, ReadWrite, "reg_lstimer0_duty_res.">,
      Field<"CLK_DIV", 4, 18, ReadWrite, "reg_clk_div_lstimer0.">,
      Field<"PAUSE", 22, 1, ReadWrite, "reg_lstimer0_pause.">,
      Field<"RST", 23, 1, ReadWrite, "reg_lstimer0_rst.">,
      Field<"TICK_SEL", 24, 1, ReadWrite, "reg_tick_sel_lstimer0.">,
      Field<"PARA_UP", 25, 1, Write, "reg_lstimer0_para_up.">,
    ], "LEDC_LSTIMER%s_CONF.">,
    RepeatingRegister<"TIMER_VALUE", 4, 0xa4, 32, [
      Field<"CNT", 0, 14, Read, "reg_lstimer0_cnt.">,
    ], "LEDC_LSTIMER%s_VALUE.">,
    Register<"INT_RAW", 0xc0, 32, [
      Field<"LSTIMER0_OVF_INT_RAW", 0, 1, ReadWrite, "reg_lstimer0_ovf_int_raw.">,
      Field<"LSTIMER1_OVF_INT_RAW", 1, 1, ReadWrite, "reg_lstimer1_ovf_int_raw.">,
      Field<"LSTIMER2_OVF_INT_RAW", 2, 1, ReadWrite, "reg_lstimer2_ovf_int_raw.">,
      Field<"LSTIMER3_OVF_INT_RAW", 3, 1, ReadWrite, "reg_lstimer3_ovf_int_raw.">,
      Field<"DUTY_CHNG_END_LSCH0_INT_RAW", 4, 1, ReadWrite, "reg_duty_chng_end_lsch0_int_raw.">,
      Field<"DUTY_CHNG_END_LSCH1_INT_RAW", 5, 1, ReadWrite, "reg_duty_chng_end_lsch1_int_raw.">,
      Field<"DUTY_CHNG_END_LSCH2_INT_RAW", 6, 1, ReadWrite, "reg_duty_chng_end_lsch2_int_raw.">,
      Field<"DUTY_CHNG_END_LSCH3_INT_RAW", 7, 1, ReadWrite, "reg_duty_chng_end_lsch3_int_raw.">,
      Field<"DUTY_CHNG_END_LSCH4_INT_RAW", 8, 1, ReadWrite, "reg_duty_chng_end_lsch4_int_raw.">,
      Field<"DUTY_CHNG_END_LSCH5_INT_RAW", 9, 1, ReadWrite, "reg_duty_chng_end_lsch5_int_raw.">,
      Field<"OVF_CNT_LSCH0_INT_RAW", 10, 1, ReadWrite, "reg_ovf_cnt_lsch0_int_raw.">,
      Field<"OVF_CNT_LSCH1_INT_RAW", 11, 1, ReadWrite, "reg_ovf_cnt_lsch1_int_raw.">,
      Field<"OVF_CNT_LSCH2_INT_RAW", 12, 1, ReadWrite, "reg_ovf_cnt_lsch2_int_raw.">,
      Field<"OVF_CNT_LSCH3_INT_RAW", 13, 1, ReadWrite, "reg_ovf_cnt_lsch3_int_raw.">,
      Field<"OVF_CNT_LSCH4_INT_RAW", 14, 1, ReadWrite, "reg_ovf_cnt_lsch4_int_raw.">,
      Field<"OVF_CNT_LSCH5_INT_RAW", 15, 1, ReadWrite, "reg_ovf_cnt_lsch5_int_raw.">,
    ], "LEDC_INT_RAW.">,
    Register<"INT_ST", 0xc4, 32, [
      Field<"LSTIMER0_OVF_INT_ST", 0, 1, Read, "reg_lstimer0_ovf_int_st.">,
      Field<"LSTIMER1_OVF_INT_ST", 1, 1, Read, "reg_lstimer1_ovf_int_st.">,
      Field<"LSTIMER2_OVF_INT_ST", 2, 1, Read, "reg_lstimer2_ovf_int_st.">,
      Field<"LSTIMER3_OVF_INT_ST", 3, 1, Read, "reg_lstimer3_ovf_int_st.">,
      Field<"DUTY_CHNG_END_LSCH0_INT_ST", 4, 1, Read, "reg_duty_chng_end_lsch0_int_st.">,
      Field<"DUTY_CHNG_END_LSCH1_INT_ST", 5, 1, Read, "reg_duty_chng_end_lsch1_int_st.">,
      Field<"DUTY_CHNG_END_LSCH2_INT_ST", 6, 1, Read, "reg_duty_chng_end_lsch2_int_st.">,
      Field<"DUTY_CHNG_END_LSCH3_INT_ST", 7, 1, Read, "reg_duty_chng_end_lsch3_int_st.">,
      Field<"DUTY_CHNG_END_LSCH4_INT_ST", 8, 1, Read, "reg_duty_chng_end_lsch4_int_st.">,
      Field<"DUTY_CHNG_END_LSCH5_INT_ST", 9, 1, Read, "reg_duty_chng_end_lsch5_int_st.">,
      Field<"OVF_CNT_LSCH0_INT_ST", 10, 1, Read, "reg_ovf_cnt_lsch0_int_st.">,
      Field<"OVF_CNT_LSCH1_INT_ST", 11, 1, Read, "reg_ovf_cnt_lsch1_int_st.">,
      Field<"OVF_CNT_LSCH2_INT_ST", 12, 1, Read, "reg_ovf_cnt_lsch2_int_st.">,
      Field<"OVF_CNT_LSCH3_INT_ST", 13, 1, Read, "reg_ovf_cnt_lsch3_int_st.">,
      Field<"OVF_CNT_LSCH4_INT_ST", 14, 1, Read, "reg_ovf_cnt_lsch4_int_st.">,
      Field<"OVF_CNT_LSCH5_INT_ST", 15, 1, Read, "reg_ovf_cnt_lsch5_int_st.">,
    ], "LEDC_INT_ST.">,
    Register<"INT_ENA", 0xc8, 32, [
      Field<"LSTIMER0_OVF_INT_ENA", 0, 1, ReadWrite, "reg_lstimer0_ovf_int_ena.">,
      Field<"LSTIMER1_OVF_INT_ENA", 1, 1, ReadWrite, "reg_lstimer1_ovf_int_ena.">,
      Field<"LSTIMER2_OVF_INT_ENA", 2, 1, ReadWrite, "reg_lstimer2_ovf_int_ena.">,
      Field<"LSTIMER3_OVF_INT_ENA", 3, 1, ReadWrite, "reg_lstimer3_ovf_int_ena.">,
      Field<"DUTY_CHNG_END_LSCH0_INT_ENA", 4, 1, ReadWrite, "reg_duty_chng_end_lsch0_int_ena.">,
      Field<"DUTY_CHNG_END_LSCH1_INT_ENA", 5, 1, ReadWrite, "reg_duty_chng_end_lsch1_int_ena.">,
      Field<"DUTY_CHNG_END_LSCH2_INT_ENA", 6, 1, ReadWrite, "reg_duty_chng_end_lsch2_int_ena.">,
      Field<"DUTY_CHNG_END_LSCH3_INT_ENA", 7, 1, ReadWrite, "reg_duty_chng_end_lsch3_int_ena.">,
      Field<"DUTY_CHNG_END_LSCH4_INT_ENA", 8, 1, ReadWrite, "reg_duty_chng_end_lsch4_int_ena.">,
      Field<"DUTY_CHNG_END_LSCH5_INT_ENA", 9, 1, ReadWrite, "reg_duty_chng_end_lsch5_int_ena.">,
      Field<"OVF_CNT_LSCH0_INT_ENA", 10, 1, ReadWrite, "reg_ovf_cnt_lsch0_int_ena.">,
      Field<"OVF_CNT_LSCH1_INT_ENA", 11, 1, ReadWrite, "reg_ovf_cnt_lsch1_int_ena.">,
      Field<"OVF_CNT_LSCH2_INT_ENA", 12, 1, ReadWrite, "reg_ovf_cnt_lsch2_int_ena.">,
      Field<"OVF_CNT_LSCH3_INT_ENA", 13, 1, ReadWrite, "reg_ovf_cnt_lsch3_int_ena.">,
      Field<"OVF_CNT_LSCH4_INT_ENA", 14, 1, ReadWrite, "reg_ovf_cnt_lsch4_int_ena.">,
      Field<"OVF_CNT_LSCH5_INT_ENA", 15, 1, ReadWrite, "reg_ovf_cnt_lsch5_int_ena.">,
    ], "LEDC_INT_ENA.">,
    Register<"INT_CLR", 0xcc, 32, [
      Field<"LSTIMER0_OVF_INT_CLR", 0, 1, Write, "reg_lstimer0_ovf_int_clr.">,
      Field<"LSTIMER1_OVF_INT_CLR", 1, 1, Write, "reg_lstimer1_ovf_int_clr.">,
      Field<"LSTIMER2_OVF_INT_CLR", 2, 1, Write, "reg_lstimer2_ovf_int_clr.">,
      Field<"LSTIMER3_OVF_INT_CLR", 3, 1, Write, "reg_lstimer3_ovf_int_clr.">,
      Field<"DUTY_CHNG_END_LSCH0_INT_CLR", 4, 1, Write, "reg_duty_chng_end_lsch0_int_clr.">,
      Field<"DUTY_CHNG_END_LSCH1_INT_CLR", 5, 1, Write, "reg_duty_chng_end_lsch1_int_clr.">,
      Field<"DUTY_CHNG_END_LSCH2_INT_CLR", 6, 1, Write, "reg_duty_chng_end_lsch2_int_clr.">,
      Field<"DUTY_CHNG_END_LSCH3_INT_CLR", 7, 1, Write, "reg_duty_chng_end_lsch3_int_clr.">,
      Field<"DUTY_CHNG_END_LSCH4_INT_CLR", 8, 1, Write, "reg_duty_chng_end_lsch4_int_clr.">,
      Field<"DUTY_CHNG_END_LSCH5_INT_CLR", 9, 1, WriteOneToClear, "reg_duty_chng_end_lsch5_int_clr.">,
      Field<"OVF_CNT_LSCH0_INT_CLR", 10, 1, Write, "reg_ovf_cnt_lsch0_int_clr.">,
      Field<"OVF_CNT_LSCH1_INT_CLR", 11, 1, Write, "reg_ovf_cnt_lsch1_int_clr.">,
      Field<"OVF_CNT_LSCH2_INT_CLR", 12, 1, Write, "reg_ovf_cnt_lsch2_int_clr.">,
      Field<"OVF_CNT_LSCH3_INT_CLR", 13, 1, Write, "reg_ovf_cnt_lsch3_int_clr.">,
      Field<"OVF_CNT_LSCH4_INT_CLR", 14, 1, Write, "reg_ovf_cnt_lsch4_int_clr.">,
      Field<"OVF_CNT_LSCH5_INT_CLR", 15, 1, Write, "reg_ovf_cnt_lsch5_int_clr.">,
    ], "LEDC_INT_CLR.">,
    Register<"CONF", 0xd0, 32, [
      Field<"APB_CLK_SEL", 0, 2, ReadWrite, "reg_apb_clk_sel.">,
      Field<"CLK_EN", 31, 1, ReadWrite, "reg_clk_en.">,
    ], "LEDC_CONF.">,
    Register<"DATE", 0xfc, 32, [
      Field<"LEDC_DATE", 0, 32, ReadWrite, "reg_ledc_date.">,
    ], "LEDC_DATE.">,
  ];
}

class LEDCInstance<string Name, int Base> : PeripheralInstance<Name, Base, LEDCPeripheral>;
def LEDC : LEDCInstance<"LEDC", 0x60019000>;

#endif // _PERIPHERALS_LEDC_TD
