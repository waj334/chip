#ifndef _PERIPHERALS_APB_SARADC_TD
#define _PERIPHERALS_APB_SARADC_TD

include "base.td"

def APB_SARADCPeripheral : PeripheralType<"APB_SARADC", "SAR (Successive Approximation Register) Analog-to-Digital Converter"> {
  let accessWidth = 32;
  let registers = [
    Register<"CTRL", 0x0, 32, [
      Field<"SARADC_START_FORCE", 0, 1, ReadWrite, "enable start saradc by sw">,
      Field<"SARADC_START", 1, 1, ReadWrite, "start saradc by sw">,
      Field<"SARADC_WORK_MODE", 3, 2, ReadWrite, "0: single mode, 1: double mode, 2: alternate mode">,
      Field<"SARADC_SAR_SEL", 5, 1, ReadWrite, "0: SAR1, 1: SAR2, only work for single SAR mode">,
      Field<"SARADC_SAR_CLK_GATED", 6, 1, ReadWrite, "enable SAR CLK gate when saradc idle">,
      Field<"SARADC_SAR_CLK_DIV", 7, 8, ReadWrite, "SAR clock divider">,
      Field<"SARADC_SAR1_PATT_LEN", 15, 4, ReadWrite, "0 ~ 15 means length 1 ~ 16">,
      Field<"SARADC_SAR2_PATT_LEN", 19, 4, ReadWrite, "0 ~ 15 means length 1 ~ 16">,
      Field<"SARADC_SAR1_PATT_P_CLEAR", 23, 1, ReadWrite, "clear the pointer of pattern table for DIG ADC1 CTRL">,
      Field<"SARADC_SAR2_PATT_P_CLEAR", 24, 1, ReadWrite, "clear the pointer of pattern table for DIG ADC2 CTRL">,
      Field<"SARADC_DATA_SAR_SEL", 25, 1, ReadWrite, "1: sar_sel will be coded by the MSB of the 16-bit output data, in this case the resolution should not be larger than 11 bits.">,
      Field<"SARADC_DATA_TO_I2S", 26, 1, ReadWrite, "1: I2S input data is from SAR ADC (for DMA), 0: I2S input data is from GPIO matrix">,
      Field<"SARADC_XPD_SAR_FORCE", 27, 2, ReadWrite, "force option to xpd sar blocks">,
      Field<"SARADC_WAIT_ARB_CYCLE", 30, 2, ReadWrite, "wait arbit signal stable after sar_done">,
    ], "configure apb saradc controller">,
    Register<"CTRL2", 0x4, 32, [
      Field<"SARADC_MEAS_NUM_LIMIT", 0, 1, ReadWrite, "enable apb saradc limit the sample num">,
      Field<"SARADC_MAX_MEAS_NUM", 1, 8, ReadWrite, "max conversion number">,
      Field<"SARADC_SAR1_INV", 9, 1, ReadWrite, "1: data to DIG ADC1 CTRL is inverted, otherwise not">,
      Field<"SARADC_SAR2_INV", 10, 1, ReadWrite, "1: data to DIG ADC2 CTRL is inverted, otherwise not">,
      Field<"SARADC_TIMER_SEL", 11, 1, ReadWrite, "1: select saradc timer 0: i2s_ws trigger">,
      Field<"SARADC_TIMER_TARGET", 12, 12, ReadWrite, "to set saradc timer target">,
      Field<"SARADC_TIMER_EN", 24, 1, ReadWrite, "to enable saradc timer trigger">,
    ], "configure apb saradc controller">,
    Register<"FILTER_CTRL1", 0x8, 32, [
      Field<"FILTER_FACTOR1", 26, 3, ReadWrite, "apb saradc factor1">,
      Field<"FILTER_FACTOR0", 29, 3, ReadWrite, "apb saradc factor0">,
    ], "configure saradc filter">,
    Register<"FSM_WAIT", 0xc, 32, [
      Field<"SARADC_XPD_WAIT", 0, 8, ReadWrite, "the cycle which saradc controller in xpd state">,
      Field<"SARADC_RSTB_WAIT", 8, 8, ReadWrite, "the cycle which saradc controller in rst state">,
      Field<"SARADC_STANDBY_WAIT", 16, 8, ReadWrite, "the cycle which saradc controller in standby state">,
    ], "configure apb saradc fsm">,
    Register<"SAR1_STATUS", 0x10, 32, [
      Field<"SARADC_SAR1_STATUS", 0, 32, Read, "saradc1 status">,
    ], "saradc1 status for debug">,
    Register<"SAR2_STATUS", 0x14, 32, [
      Field<"SARADC_SAR2_STATUS", 0, 32, Read, "saradc2 status">,
    ], "saradc2 status for debug">,
    Register<"SAR1_PATT_TAB1", 0x18, 32, [
      Field<"SARADC_SAR1_PATT_TAB1", 0, 24, ReadWrite, "item 0 ~ 3 for pattern table 1 (each item 6bit)">,
    ], "configure apb saradc pattern table">,
    Register<"SAR1_PATT_TAB2", 0x1c, 32, [
      Field<"SARADC_SAR1_PATT_TAB2", 0, 24, ReadWrite, "Item 4 ~ 7 for pattern table 1 (each item 6bit)">,
    ], "configure apb saradc pattern table">,
    Register<"SAR1_PATT_TAB3", 0x20, 32, [
      Field<"SARADC_SAR1_PATT_TAB3", 0, 24, ReadWrite, "Item 8 ~ 11 for pattern table 1 (each item 6bit)">,
    ], "configure apb saradc pattern table">,
    Register<"SAR1_PATT_TAB4", 0x24, 32, [
      Field<"SARADC_SAR1_PATT_TAB4", 0, 24, ReadWrite, "Item 12 ~ 15 for pattern table 1 (each item 6bit)">,
    ], "configure apb saradc pattern table">,
    Register<"SAR2_PATT_TAB1", 0x28, 32, [
      Field<"SARADC_SAR2_PATT_TAB1", 0, 24, ReadWrite, "item 0 ~ 3 for pattern table 2 (each item 6bit)">,
    ], "configure apb saradc pattern table">,
    Register<"SAR2_PATT_TAB2", 0x2c, 32, [
      Field<"SARADC_SAR2_PATT_TAB2", 0, 24, ReadWrite, "Item 4 ~ 7 for pattern table 2 (each item 6bit)">,
    ], "configure apb saradc pattern table">,
    Register<"SAR2_PATT_TAB3", 0x30, 32, [
      Field<"SARADC_SAR2_PATT_TAB3", 0, 24, ReadWrite, "Item 8 ~ 11 for pattern table 2 (each item 6bit)">,
    ], "configure apb saradc pattern table">,
    Register<"SAR2_PATT_TAB4", 0x34, 32, [
      Field<"SARADC_SAR2_PATT_TAB4", 0, 24, ReadWrite, "Item 12 ~ 15 for pattern table 2 (each item 6bit)">,
    ], "configure apb saradc pattern table">,
    Register<"ARB_CTRL", 0x38, 32, [
      Field<"ADC_ARB_APB_FORCE", 2, 1, ReadWrite, "adc2 arbiter force to enableapb controller">,
      Field<"ADC_ARB_RTC_FORCE", 3, 1, ReadWrite, "adc2 arbiter force to enable rtc controller">,
      Field<"ADC_ARB_WIFI_FORCE", 4, 1, ReadWrite, "adc2 arbiter force to enable wifi controller">,
      Field<"ADC_ARB_GRANT_FORCE", 5, 1, ReadWrite, "adc2 arbiter force grant">,
      Field<"ADC_ARB_APB_PRIORITY", 6, 2, ReadWrite, "Set adc2 arbiterapb priority">,
      Field<"ADC_ARB_RTC_PRIORITY", 8, 2, ReadWrite, "Set adc2 arbiter rtc priority">,
      Field<"ADC_ARB_WIFI_PRIORITY", 10, 2, ReadWrite, "Set adc2 arbiter wifi priority">,
      Field<"ADC_ARB_FIX_PRIORITY", 12, 1, ReadWrite, "adc2 arbiter uses fixed priority">,
    ], "configure apb saradc arbit">,
    Register<"FILTER_CTRL0", 0x3c, 32, [
      Field<"FILTER_CHANNEL1", 14, 5, ReadWrite, "configure the filter1 channel">,
      Field<"FILTER_CHANNEL0", 19, 5, ReadWrite, "configure the filter0 channel">,
      Field<"FILTER_RESET", 31, 1, ReadWrite, "enable apb_adc1_filter">,
    ], "configure apb saradc arbit">,
    Register<"APB_SARADC1_DATA_STATUS", 0x40, 32, [
      Field<"APB_SARADC1_DATA", 0, 17, Read, "apbsaradc sample data">,
    ], "get apb saradc sample data">,
    Register<"THRES0_CTRL", 0x44, 32, [
      Field<"THRES0_CHANNEL", 0, 5, ReadWrite, "configure which channel thres0 monitor">,
      Field<"THRES0_HIGH", 5, 13, ReadWrite, "thres0 monitor high thres">,
      Field<"THRES0_LOW", 18, 13, ReadWrite, "thres0 monitor low thres">,
    ], "configure apb saradc thres monitor">,
    Register<"THRES1_CTRL", 0x48, 32, [
      Field<"THRES1_CHANNEL", 0, 5, ReadWrite, "configure which channel thres0 monitor">,
      Field<"THRES1_HIGH", 5, 13, ReadWrite, "thres1 monitor high thres">,
      Field<"THRES1_LOW", 18, 13, ReadWrite, "thres1 monitor low thres">,
    ], "configure apb saradc thres monitor">,
    Register<"THRES_CTRL", 0x58, 32, [
      Field<"THRES_ALL_EN", 27, 1, ReadWrite, "enable thres0 to monitor all channel">,
      Field<"THRES3_EN", 28, 1, ReadWrite, "no public">,
      Field<"THRES2_EN", 29, 1, ReadWrite, "no public">,
      Field<"THRES1_EN", 30, 1, ReadWrite, "enable thres1">,
      Field<"THRES0_EN", 31, 1, ReadWrite, "enable thres0">,
    ], "configure thres monitor enable">,
    Register<"INT_ENA", 0x5c, 32, [
      Field<"THRES1_LOW_INT_ENA", 26, 1, ReadWrite, "interrupt of thres1 low">,
      Field<"THRES0_LOW_INT_ENA", 27, 1, ReadWrite, "interrupt of thres0 low">,
      Field<"THRES1_HIGH_INT_ENA", 28, 1, ReadWrite, "interrupt of thres1 high">,
      Field<"THRES0_HIGH_INT_ENA", 29, 1, ReadWrite, "interrupt of thres0 high">,
      Field<"APB_SARADC2_DONE_INT_ENA", 30, 1, ReadWrite, "interrupt of sar2 done">,
      Field<"APB_SARADC1_DONE_INT_ENA", 31, 1, ReadWrite, "interrupt of sar1 done">,
    ], "enable interrupt">,
    Register<"INT_RAW", 0x60, 32, [
      Field<"THRES1_LOW_INT_RAW", 26, 1, Read, "interrupt of thres1 low">,
      Field<"THRES0_LOW_INT_RAW", 27, 1, Read, "interrupt of thres0 low">,
      Field<"THRES1_HIGH_INT_RAW", 28, 1, Read, "interrupt of thres1 high">,
      Field<"THRES0_HIGH_INT_RAW", 29, 1, Read, "interrupt of thres0 high">,
      Field<"APB_SARADC2_DONE_INT_RAW", 30, 1, Read, "interrupt of sar2 done">,
      Field<"APB_SARADC1_DONE_INT_RAW", 31, 1, Read, "interrupt of sar1 done">,
    ], "raw of interrupt">,
    Register<"INT_ST", 0x64, 32, [
      Field<"THRES1_LOW_INT_ST", 26, 1, Read, "interrupt of thres1 low">,
      Field<"THRES0_LOW_INT_ST", 27, 1, Read, "interrupt of thres0 low">,
      Field<"THRES1_HIGH_INT_ST", 28, 1, Read, "interrupt of thres1 high">,
      Field<"THRES0_HIGH_INT_ST", 29, 1, Read, "interrupt of thres0 high">,
      Field<"APB_SARADC2_DONE_INT_ST", 30, 1, Read, "interrupt of sar2 done">,
      Field<"APB_SARADC1_DONE_INT_ST", 31, 1, Read, "interrupt of sar1 done">,
    ], "state of interrupt">,
    Register<"INT_CLR", 0x68, 32, [
      Field<"THRES1_LOW_INT_CLR", 26, 1, Write, "interrupt of thres1 low">,
      Field<"THRES0_LOW_INT_CLR", 27, 1, Write, "interrupt of thres0 low">,
      Field<"THRES1_HIGH_INT_CLR", 28, 1, Write, "interrupt of thres1 high">,
      Field<"THRES0_HIGH_INT_CLR", 29, 1, Write, "interrupt of thres0 high">,
      Field<"APB_SARADC2_DONE_INT_CLR", 30, 1, Write, "interrupt of sar2 done">,
      Field<"APB_SARADC1_DONE_INT_CLR", 31, 1, Write, "interrupt of sar1 done">,
    ], "clear interrupt">,
    Register<"DMA_CONF", 0x6c, 32, [
      Field<"APB_ADC_EOF_NUM", 0, 16, ReadWrite, "the dma_in_suc_eof gen when sample cnt = spi_eof_num">,
      Field<"APB_ADC_RESET_FSM", 30, 1, ReadWrite, "reset_apb_adc_state">,
      Field<"APB_ADC_TRANS", 31, 1, ReadWrite, "enable apb_adc use spi_dma">,
    ], "configure apb saradc dma">,
    Register<"CLKM_CONF", 0x70, 32, [
      Field<"CLKM_DIV_NUM", 0, 8, ReadWrite, "Integral clock divider value">,
      Field<"CLKM_DIV_B", 8, 6, ReadWrite, "Fractional clock divider numerator value">,
      Field<"CLKM_DIV_A", 14, 6, ReadWrite, "Fractional clock divider denominator value">,
      Field<"CLK_EN", 20, 1, ReadWrite, "no public">,
      Field<"CLK_SEL", 21, 2, ReadWrite, "Set this bit to enable clk_apll">,
    ], "configure apb saradc clock">,
    Register<"APB_SARADC2_DATA_STATUS", 0x78, 32, [
      Field<"APB_SARADC2_DATA", 0, 17, Read, "apb saradc2 sample data">,
    ], "get apb saradc2 sample data">,
    Register<"APB_CTRL_DATE", 0x3fc, 32, [
      Field<"APB_CTRL_DATE", 0, 32, ReadWrite, "version">,
    ], "version">,
  ];
}

class APB_SARADCInstance<string Name, int Base> : PeripheralInstance<Name, Base, APB_SARADCPeripheral>;
def APB_SARADC : APB_SARADCInstance<"APB_SARADC", 0x60040000>;

#endif // _PERIPHERALS_APB_SARADC_TD
