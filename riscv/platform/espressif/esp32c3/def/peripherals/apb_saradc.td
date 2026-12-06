#ifndef _PERIPHERALS_APB_SARADC_TD
#define _PERIPHERALS_APB_SARADC_TD

include "base.td"

def APB_SARADCPeripheral : PeripheralType<"APB_SARADC", "SAR (Successive Approximation Register) Analog-to-Digital Converter"> {
  let accessWidth = 32;
  let registers = [
    Register<"CTRL", 0x0, 32, [
      Field<"SARADC_START_FORCE", 0, 1, ReadWrite, "select software enable saradc sample">,
      Field<"SARADC_START", 1, 1, ReadWrite, "software enable saradc sample">,
      Field<"SARADC_SAR_CLK_GATED", 6, 1, ReadWrite, "SAR clock gated">,
      Field<"SARADC_SAR_CLK_DIV", 7, 8, ReadWrite, "SAR clock divider">,
      Field<"SARADC_SAR_PATT_LEN", 15, 3, ReadWrite, "0 ~ 15 means length 1 ~ 16">,
      Field<"SARADC_SAR_PATT_P_CLEAR", 23, 1, ReadWrite, "clear the pointer of pattern table for DIG ADC1 CTRL">,
      Field<"SARADC_XPD_SAR_FORCE", 27, 2, ReadWrite, "force option to xpd sar blocks">,
      Field<"SARADC_WAIT_ARB_CYCLE", 30, 2, ReadWrite, "wait arbit signal stable after sar_done">,
    ], "digital saradc configure register">,
    Register<"CTRL2", 0x4, 32, [
      Field<"SARADC_MEAS_NUM_LIMIT", 0, 1, ReadWrite, "enable max meas num">,
      Field<"SARADC_MAX_MEAS_NUM", 1, 8, ReadWrite, "max conversion number">,
      Field<"SARADC_SAR1_INV", 9, 1, ReadWrite, "1: data to DIG ADC1 CTRL is inverted, otherwise not">,
      Field<"SARADC_SAR2_INV", 10, 1, ReadWrite, "1: data to DIG ADC2 CTRL is inverted, otherwise not">,
      Field<"SARADC_TIMER_TARGET", 12, 12, ReadWrite, "to set saradc timer target">,
      Field<"SARADC_TIMER_EN", 24, 1, ReadWrite, "to enable saradc timer trigger">,
    ], "digital saradc configure register">,
    Register<"FILTER_CTRL1", 0x8, 32, [
      Field<"APB_SARADC_FILTER_FACTOR1", 26, 3, ReadWrite, "Factor of saradc filter1">,
      Field<"APB_SARADC_FILTER_FACTOR0", 29, 3, ReadWrite, "Factor of saradc filter0">,
    ], "digital saradc configure register">,
    Register<"FSM_WAIT", 0xc, 32, [
      Field<"SARADC_XPD_WAIT", 0, 8, ReadWrite, "saradc_xpd_wait">,
      Field<"SARADC_RSTB_WAIT", 8, 8, ReadWrite, "saradc_rstb_wait">,
      Field<"SARADC_STANDBY_WAIT", 16, 8, ReadWrite, "saradc_standby_wait">,
    ], "digital saradc configure register">,
    Register<"SAR1_STATUS", 0x10, 32, [
      Field<"SARADC_SAR1_STATUS", 0, 32, Read, "saradc1 status about data and channel">,
    ], "digital saradc configure register">,
    Register<"SAR2_STATUS", 0x14, 32, [
      Field<"SARADC_SAR2_STATUS", 0, 32, Read, "saradc2 status about data and channel">,
    ], "digital saradc configure register">,
    Register<"SAR_PATT_TAB1", 0x18, 32, [
      Field<"SARADC_SAR_PATT_TAB1", 0, 24, ReadWrite, "item 0 ~ 3 for pattern table 1 (each item one byte)">,
    ], "digital saradc configure register">,
    Register<"SAR_PATT_TAB2", 0x1c, 32, [
      Field<"SARADC_SAR_PATT_TAB2", 0, 24, ReadWrite, "Item 4 ~ 7 for pattern table 1 (each item one byte)">,
    ], "digital saradc configure register">,
    Register<"ONETIME_SAMPLE", 0x20, 32, [
      Field<"SARADC_ONETIME_ATTEN", 23, 2, ReadWrite, "configure onetime atten">,
      Field<"SARADC_ONETIME_CHANNEL", 25, 4, ReadWrite, "configure onetime channel">,
      Field<"SARADC_ONETIME_START", 29, 1, ReadWrite, "trigger adc onetime sample">,
      Field<"SARADC2_ONETIME_SAMPLE", 30, 1, ReadWrite, "enable adc2 onetime sample">,
      Field<"SARADC1_ONETIME_SAMPLE", 31, 1, ReadWrite, "enable adc1 onetime sample">,
    ], "digital saradc configure register">,
    Register<"ARB_CTRL", 0x24, 32, [
      Field<"ADC_ARB_APB_FORCE", 2, 1, ReadWrite, "adc2 arbiter force to enableapb controller">,
      Field<"ADC_ARB_RTC_FORCE", 3, 1, ReadWrite, "adc2 arbiter force to enable rtc controller">,
      Field<"ADC_ARB_WIFI_FORCE", 4, 1, ReadWrite, "adc2 arbiter force to enable wifi controller">,
      Field<"ADC_ARB_GRANT_FORCE", 5, 1, ReadWrite, "adc2 arbiter force grant">,
      Field<"ADC_ARB_APB_PRIORITY", 6, 2, ReadWrite, "Set adc2 arbiterapb priority">,
      Field<"ADC_ARB_RTC_PRIORITY", 8, 2, ReadWrite, "Set adc2 arbiter rtc priority">,
      Field<"ADC_ARB_WIFI_PRIORITY", 10, 2, ReadWrite, "Set adc2 arbiter wifi priority">,
      Field<"ADC_ARB_FIX_PRIORITY", 12, 1, ReadWrite, "adc2 arbiter uses fixed priority">,
    ], "digital saradc configure register">,
    Register<"FILTER_CTRL0", 0x28, 32, [
      Field<"APB_SARADC_FILTER_CHANNEL1", 18, 4, ReadWrite, "configure filter1 to adc channel">,
      Field<"APB_SARADC_FILTER_CHANNEL0", 22, 4, ReadWrite, "configure filter0 to adc channel">,
      Field<"APB_SARADC_FILTER_RESET", 31, 1, ReadWrite, "enable apb_adc1_filter">,
    ], "digital saradc configure register">,
    Register<"SAR1DATA_STATUS", 0x2c, 32, [
      Field<"APB_SARADC1_DATA", 0, 17, Read, "saradc1 data">,
    ], "digital saradc configure register">,
    Register<"SAR2DATA_STATUS", 0x30, 32, [
      Field<"APB_SARADC2_DATA", 0, 17, Read, "saradc2 data">,
    ], "digital saradc configure register">,
    Register<"THRES0_CTRL", 0x34, 32, [
      Field<"APB_SARADC_THRES0_CHANNEL", 0, 4, ReadWrite, "configure thres0 to adc channel">,
      Field<"APB_SARADC_THRES0_HIGH", 5, 13, ReadWrite, "saradc thres0 monitor thres">,
      Field<"APB_SARADC_THRES0_LOW", 18, 13, ReadWrite, "saradc thres0 monitor thres">,
    ], "digital saradc configure register">,
    Register<"THRES1_CTRL", 0x38, 32, [
      Field<"APB_SARADC_THRES1_CHANNEL", 0, 4, ReadWrite, "configure thres1 to adc channel">,
      Field<"APB_SARADC_THRES1_HIGH", 5, 13, ReadWrite, "saradc thres1 monitor thres">,
      Field<"APB_SARADC_THRES1_LOW", 18, 13, ReadWrite, "saradc thres1 monitor thres">,
    ], "digital saradc configure register">,
    Register<"THRES_CTRL", 0x3c, 32, [
      Field<"APB_SARADC_THRES_ALL_EN", 27, 1, ReadWrite, "enable thres to all channel">,
      Field<"APB_SARADC_THRES1_EN", 30, 1, ReadWrite, "enable thres1">,
      Field<"APB_SARADC_THRES0_EN", 31, 1, ReadWrite, "enable thres0">,
    ], "digital saradc configure register">,
    Register<"INT_ENA", 0x40, 32, [
      Field<"APB_SARADC_THRES1_LOW_INT_ENA", 26, 1, ReadWrite, "saradc thres1 low interrupt enable">,
      Field<"APB_SARADC_THRES0_LOW_INT_ENA", 27, 1, ReadWrite, "saradc thres0 low interrupt enable">,
      Field<"APB_SARADC_THRES1_HIGH_INT_ENA", 28, 1, ReadWrite, "saradc thres1 high interrupt enable">,
      Field<"APB_SARADC_THRES0_HIGH_INT_ENA", 29, 1, ReadWrite, "saradc thres0 high interrupt enable">,
      Field<"APB_SARADC2_DONE_INT_ENA", 30, 1, ReadWrite, "saradc2 done interrupt enable">,
      Field<"APB_SARADC1_DONE_INT_ENA", 31, 1, ReadWrite, "saradc1 done interrupt enable">,
    ], "digital saradc int register">,
    Register<"INT_RAW", 0x44, 32, [
      Field<"APB_SARADC_THRES1_LOW_INT_RAW", 26, 1, Read, "saradc thres1 low interrupt raw">,
      Field<"APB_SARADC_THRES0_LOW_INT_RAW", 27, 1, Read, "saradc thres0 low interrupt raw">,
      Field<"APB_SARADC_THRES1_HIGH_INT_RAW", 28, 1, Read, "saradc thres1 high interrupt raw">,
      Field<"APB_SARADC_THRES0_HIGH_INT_RAW", 29, 1, Read, "saradc thres0 high interrupt raw">,
      Field<"APB_SARADC2_DONE_INT_RAW", 30, 1, Read, "saradc2 done interrupt raw">,
      Field<"APB_SARADC1_DONE_INT_RAW", 31, 1, Read, "saradc1 done interrupt raw">,
    ], "digital saradc int register">,
    Register<"INT_ST", 0x48, 32, [
      Field<"APB_SARADC_THRES1_LOW_INT_ST", 26, 1, Read, "saradc thres1 low interrupt state">,
      Field<"APB_SARADC_THRES0_LOW_INT_ST", 27, 1, Read, "saradc thres0 low interrupt state">,
      Field<"APB_SARADC_THRES1_HIGH_INT_ST", 28, 1, Read, "saradc thres1 high interrupt state">,
      Field<"APB_SARADC_THRES0_HIGH_INT_ST", 29, 1, Read, "saradc thres0 high interrupt state">,
      Field<"APB_SARADC2_DONE_INT_ST", 30, 1, Read, "saradc2 done interrupt state">,
      Field<"APB_SARADC1_DONE_INT_ST", 31, 1, Read, "saradc1 done interrupt state">,
    ], "digital saradc int register">,
    Register<"INT_CLR", 0x4c, 32, [
      Field<"APB_SARADC_THRES1_LOW_INT_CLR", 26, 1, Write, "saradc thres1 low interrupt clear">,
      Field<"APB_SARADC_THRES0_LOW_INT_CLR", 27, 1, Write, "saradc thres0 low interrupt clear">,
      Field<"APB_SARADC_THRES1_HIGH_INT_CLR", 28, 1, Write, "saradc thres1 high interrupt clear">,
      Field<"APB_SARADC_THRES0_HIGH_INT_CLR", 29, 1, Write, "saradc thres0 high interrupt clear">,
      Field<"APB_SARADC2_DONE_INT_CLR", 30, 1, Write, "saradc2 done interrupt clear">,
      Field<"APB_SARADC1_DONE_INT_CLR", 31, 1, Write, "saradc1 done interrupt clear">,
    ], "digital saradc int register">,
    Register<"DMA_CONF", 0x50, 32, [
      Field<"APB_ADC_EOF_NUM", 0, 16, ReadWrite, "the dma_in_suc_eof gen when sample cnt = spi_eof_num">,
      Field<"APB_ADC_RESET_FSM", 30, 1, ReadWrite, "reset_apb_adc_state">,
      Field<"APB_ADC_TRANS", 31, 1, ReadWrite, "enable apb_adc use spi_dma">,
    ], "digital saradc configure register">,
    Register<"CLKM_CONF", 0x54, 32, [
      Field<"CLKM_DIV_NUM", 0, 8, ReadWrite, "Integral I2S clock divider value">,
      Field<"CLKM_DIV_B", 8, 6, ReadWrite, "Fractional clock divider numerator value">,
      Field<"CLKM_DIV_A", 14, 6, ReadWrite, "Fractional clock divider denominator value">,
      Field<"CLK_EN", 20, 1, ReadWrite, "reg clk en">,
      Field<"CLK_SEL", 21, 2, ReadWrite, "Set this bit to enable clk_apll">,
    ], "digital saradc configure register">,
    Register<"APB_TSENS_CTRL", 0x58, 32, [
      Field<"TSENS_OUT", 0, 8, Read, "temperature sensor data out">,
      Field<"TSENS_IN_INV", 13, 1, ReadWrite, "invert temperature sensor data">,
      Field<"TSENS_CLK_DIV", 14, 8, ReadWrite, "temperature sensor clock divider">,
      Field<"TSENS_PU", 22, 1, ReadWrite, "temperature sensor power up">,
    ], "digital tsens configure register">,
    Register<"TSENS_CTRL2", 0x5c, 32, [
      Field<"TSENS_XPD_WAIT", 0, 12, ReadWrite, "the time that power up tsens need wait">,
      Field<"TSENS_XPD_FORCE", 12, 2, ReadWrite, "force power up tsens">,
      Field<"TSENS_CLK_INV", 14, 1, ReadWrite, "inv tsens clk">,
      Field<"TSENS_CLK_SEL", 15, 1, ReadWrite, "tsens clk select">,
    ], "digital tsens configure register">,
    Register<"CALI", 0x60, 32, [
      Field<"APB_SARADC_CALI_CFG", 0, 17, ReadWrite, "saradc cali factor">,
    ], "digital saradc configure register">,
    Register<"CTRL_DATE", 0x3fc, 32, [
      Field<"DATE", 0, 32, ReadWrite, "version">,
    ], "version">,
  ];
}

class APB_SARADCInstance<string Name, int Base> : PeripheralInstance<Name, Base, APB_SARADCPeripheral>;
def APB_SARADC : APB_SARADCInstance<"APB_SARADC", 0x60040000>;

#endif // _PERIPHERALS_APB_SARADC_TD
