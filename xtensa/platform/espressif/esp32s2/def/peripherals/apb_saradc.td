#ifndef _PERIPHERALS_APB_SARADC_TD
#define _PERIPHERALS_APB_SARADC_TD

include "base.td"

def APB_SARADCPeripheral : PeripheralType<"APB_SARADC", "SAR (Successive Approximation Register) Analog-to-Digital Converter"> {
  let accessWidth = 32;
  let registers = [
    Register<"CTRL", 0x0, 32, [
      Field<"START_FORCE", 0, 1, ReadWrite, "0: select FSM to start SAR ADC. 1: select software to start SAR ADC.">,
      Field<"START", 1, 1, ReadWrite, "Start SAR ADC by software.">,
      Field<"WORK_MODE", 3, 2, ReadWrite, "0: single-channel scan mode. 1: double-channel scan mode. 2: alternate-channel scan mode.">,
      Field<"SAR_SEL", 5, 1, ReadWrite, "0: select SAR ADC1. 1: select SAR ADC2, only work for single-channel scan mode.">,
      Field<"SAR_CLK_GATED", 6, 1, ReadWrite, "SAR clock gate enable bit.">,
      Field<"SAR_CLK_DIV", 7, 8, ReadWrite, "SAR clock divider">,
      Field<"SAR1_PATT_LEN", 15, 4, ReadWrite, "0 ~ 15 means length 1 ~ 16">,
      Field<"SAR2_PATT_LEN", 19, 4, ReadWrite, "0 ~ 15 means length 1 ~ 16">,
      Field<"SAR1_PATT_P_CLEAR", 23, 1, ReadWrite, "Clear the pointer of pattern table for DIG ADC1 CTRL.">,
      Field<"SAR2_PATT_P_CLEAR", 24, 1, ReadWrite, "Clear the pointer of pattern table for DIG ADC2 CTRL.">,
      Field<"DATA_SAR_SEL", 25, 1, ReadWrite, "1: sar_sel will be coded to the MSB of the 16-bit output data, in this case the resolution should not be larger than 11 bits.">,
      Field<"DATA_TO_I2S", 26, 1, ReadWrite, "1: I2S input data is from SAR ADC (for DMA), 0: I2S input data is from GPIO matrix">,
      Field<"XPD_SAR_FORCE", 27, 2, ReadWrite, "Force option to xpd sar blocks.">,
      Field<"WAIT_ARB_CYCLE", 30, 2, ReadWrite, "Wait arbit signal stable after sar_done.">,
    ], "DIG ADC common configuration">,
    Register<"CTRL2", 0x4, 32, [
      Field<"MEAS_NUM_LIMIT", 0, 1, ReadWrite, "Enable limit times of SAR ADC sample.">,
      Field<"MAX_MEAS_NUM", 1, 8, ReadWrite, "Set maximum conversion number.">,
      Field<"SAR1_INV", 9, 1, ReadWrite, "1: data to DIG ADC1 CTRL is inverted, otherwise not.">,
      Field<"SAR2_INV", 10, 1, ReadWrite, "1: data to DIG ADC2 CTRL is inverted, otherwise not.">,
      Field<"TIMER_SEL", 11, 1, ReadWrite, "1: select saradc timer 0: i2s_ws trigger">,
      Field<"TIMER_TARGET", 12, 12, ReadWrite, "Set SAR ADC timer target.">,
      Field<"TIMER_EN", 24, 1, ReadWrite, "Enable SAR ADC timer trigger.">,
    ], "DIG ADC common configuration">,
    Register<"FSM", 0x8, 32, [
      Field<"SAMPLE_NUM", 16, 8, ReadWrite, "sample number">,
      Field<"SAMPLE_CYCLE", 24, 8, ReadWrite, "sample cycles">,
    ], "digital adc control register">,
    Register<"FSM_WAIT", 0xc, 32, [
      Field<"XPD_WAIT", 0, 8, ReadWrite, "xpd wait">,
      Field<"RSTB_WAIT", 8, 8, ReadWrite, "reset time">,
      Field<"STANDBY_WAIT", 16, 8, ReadWrite, "standby wait">,
    ], "configure saradc fsm internal parameter base on test">,
    Register<"SAR1_STATUS", 0x10, 32, [
      Field<"SAR1_STATUS", 0, 32, Read, "digital adc1 status">,
    ], "digital adc1 status">,
    Register<"SAR2_STATUS", 0x14, 32, [
      Field<"SAR2_STATUS", 0, 32, Read, "digital adc2 status">,
    ], "digital adc2 status">,
    Register<"SAR1_PATT_TAB1", 0x18, 32, [
      Field<"SAR1_PATT_TAB1", 0, 32, ReadWrite, "item 0 ~ 3 for pattern table 1 (each item one byte)">,
    ], "item 0 ~ 3 for pattern table 1 (each item one byte)">,
    Register<"SAR1_PATT_TAB2", 0x1c, 32, [
      Field<"SAR1_PATT_TAB2", 0, 32, ReadWrite, "Item 4 ~ 7 for pattern table 1 (each item one byte)">,
    ], "Item 4 ~ 7 for pattern table 1 (each item one byte)">,
    Register<"SAR1_PATT_TAB3", 0x20, 32, [
      Field<"SAR1_PATT_TAB3", 0, 32, ReadWrite, "Item 8 ~ 11 for pattern table 1 (each item one byte)">,
    ], "Item 8 ~ 11 for pattern table 1 (each item one byte)">,
    Register<"SAR1_PATT_TAB4", 0x24, 32, [
      Field<"SAR1_PATT_TAB4", 0, 32, ReadWrite, "Item 12 ~ 15 for pattern table 1 (each item one byte)">,
    ], "Item 12 ~ 15 for pattern table 1 (each item one byte)">,
    Register<"SAR2_PATT_TAB1", 0x28, 32, [
      Field<"SAR2_PATT_TAB1", 0, 32, ReadWrite, "item 0 ~ 3 for pattern table 2 (each item one byte)">,
    ], "item 0 ~ 3 for pattern table 2 (each item one byte)">,
    Register<"SAR2_PATT_TAB2", 0x2c, 32, [
      Field<"SAR2_PATT_TAB2", 0, 32, ReadWrite, "Item 4 ~ 7 for pattern table 2 (each item one byte)">,
    ], "Item 4 ~ 7 for pattern table 2 (each item one byte)">,
    Register<"SAR2_PATT_TAB3", 0x30, 32, [
      Field<"SAR2_PATT_TAB3", 0, 32, ReadWrite, "Item 8 ~ 11 for pattern table 2 (each item one byte)">,
    ], "Item 8 ~ 11 for pattern table 2 (each item one byte)">,
    Register<"SAR2_PATT_TAB4", 0x34, 32, [
      Field<"SAR2_PATT_TAB4", 0, 32, ReadWrite, "Item 12 ~ 15 for pattern table 2 (each item one byte)">,
    ], "Item 12 ~ 15 for pattern table 2 (each item one byte)">,
    Register<"ARB_CTRL", 0x38, 32, [
      Field<"ADC_ARB_APB_FORCE", 2, 1, ReadWrite, "ADC2 arbiter forces to enable DIG ADC2 CTRL.">,
      Field<"ADC_ARB_RTC_FORCE", 3, 1, ReadWrite, "ADC2 arbiter forces to enable RTC ADC2 CTRL.">,
      Field<"ADC_ARB_WIFI_FORCE", 4, 1, ReadWrite, "ADC2 arbiter forces to enable PWDET/PKDET CTRL.">,
      Field<"ADC_ARB_GRANT_FORCE", 5, 1, ReadWrite, "ADC2 arbiter force grant.">,
      Field<"ADC_ARB_APB_PRIORITY", 6, 2, ReadWrite, "Set DIG ADC2 CTRL priority.">,
      Field<"ADC_ARB_RTC_PRIORITY", 8, 2, ReadWrite, "Set RTC ADC2 CTRL priority.">,
      Field<"ADC_ARB_WIFI_PRIORITY", 10, 2, ReadWrite, "Set PWDET/PKDET CTRL priority.">,
      Field<"ADC_ARB_FIX_PRIORITY", 12, 1, ReadWrite, "ADC2 arbiter uses fixed priority.">,
    ], "Configure the settings of DIG ADC2 arbiter">,
    Register<"FILTER_CTRL", 0x3c, 32, [
      Field<"ADC2_FILTER_RESET", 0, 1, ReadWrite, "Reset ADC2 filter.">,
      Field<"ADC1_FILTER_RESET", 1, 1, ReadWrite, "Reset ADC1 filter.">,
      Field<"ADC2_FILTER_FACTOR", 16, 7, ReadWrite, "Set filter factor for DIG ADC2 CRTL.">,
      Field<"ADC1_FILTER_FACTOR", 23, 7, ReadWrite, "Set filter factor for DIG ADC1 CRTL.">,
      Field<"ADC2_FILTER_EN", 30, 1, ReadWrite, "Enable DIG ADC2 CRTL filter.">,
      Field<"ADC1_FILTER_EN", 31, 1, ReadWrite, "Enable DIG ADC1 CRTL filter.">,
    ], "Configure the settings of DIG ADC2 filter">,
    Register<"FILTER_STATUS", 0x40, 32, [
      Field<"ADC2_FILTER_DATA", 0, 16, Read, "ADC2 filter data.">,
      Field<"ADC1_FILTER_DATA", 16, 16, Read, "ADC1 filter data.">,
    ], "Data status of DIG ADC2 filter">,
    Register<"THRES_CTRL", 0x44, 32, [
      Field<"CLK_EN", 0, 1, ReadWrite, "Clock gate enable.">,
      Field<"ADC2_THRES_MODE", 2, 1, ReadWrite, "1: ADC_DATA > = threshold, generate interrupt. 0: ADC_DATA < threshold, generate interrupt.">,
      Field<"ADC1_THRES_MODE", 3, 1, ReadWrite, "1: ADC_DATA > = threshold, generate interrupt. 0: ADC_DATA < threshold, generate interrupt.">,
      Field<"ADC2_THRES", 4, 13, ReadWrite, "ADC2 threshold.">,
      Field<"ADC1_THRES", 17, 13, ReadWrite, "ADC1 threshold.">,
      Field<"ADC2_THRES_EN", 30, 1, ReadWrite, "Enable ADC2 threshold monitor.">,
      Field<"ADC1_THRES_EN", 31, 1, ReadWrite, "Enable ADC1 threshold monitor.">,
    ], "Configure monitor threshold for DIG ADC2">,
    Register<"INT_ENA", 0x48, 32, [
      Field<"ADC2_THRES_INT_ENA", 28, 1, ReadWrite, "Enable bit of APB_SARADC_ADC2_THRES_INT interrupt.">,
      Field<"ADC1_THRES_INT_ENA", 29, 1, ReadWrite, "Enable bit of APB_SARADC_ADC1_THRES_INT interrupt.">,
      Field<"ADC2_DONE_INT_ENA", 30, 1, ReadWrite, "Enable bit of APB_SARADC_ADC2_DONE_INT interrupt.">,
      Field<"ADC1_DONE_INT_ENA", 31, 1, ReadWrite, "Enable bit of APB_SARADC_ADC1_DONE_INT interrupt.">,
    ], "Enable DIG ADC interrupts">,
    Register<"INT_RAW", 0x4c, 32, [
      Field<"ADC2_THRES_INT_RAW", 28, 1, Read, "Raw bit of APB_SARADC_ADC2_THRES_INT interrupt.">,
      Field<"ADC1_THRES_INT_RAW", 29, 1, Read, "Raw bit of APB_SARADC_ADC1_THRES_INT interrupt.">,
      Field<"ADC2_DONE_INT_RAW", 30, 1, Read, "Raw bit of APB_SARADC_ADC2_DONE_INT interrupt.">,
      Field<"ADC1_DONE_INT_RAW", 31, 1, Read, "Raw bit of APB_SARADC_ADC1_DONE_INT interrupt.">,
    ], "DIG ADC interrupt raw bits">,
    Register<"INT_ST", 0x50, 32, [
      Field<"ADC2_THRES_INT_ST", 28, 1, Read, "Status of APB_SARADC_ADC2_THRES_INT interrupt.">,
      Field<"ADC1_THRES_INT_ST", 29, 1, Read, "Status of APB_SARADC_ADC1_THRES_INT interrupt.">,
      Field<"ADC2_DONE_INT_ST", 30, 1, Read, "Status of APB_SARADC_ADC2_DONE_INT interrupt.">,
      Field<"ADC1_DONE_INT_ST", 31, 1, Read, "Status of APB_SARADC_ADC1_DONE_INT interrupt.">,
    ], "DIG ADC interrupt status">,
    Register<"INT_CLR", 0x54, 32, [
      Field<"ADC2_THRES_INT_CLR", 28, 1, Write, "Clear bit of APB_SARADC_ADC2_THRES_INT interrupt.">,
      Field<"ADC1_THRES_INT_CLR", 29, 1, Write, "Clear bit of APB_SARADC_ADC1_THRES_INT interrupt.">,
      Field<"ADC2_DONE_INT_CLR", 30, 1, Write, "Clear bit of APB_SARADC_ADC2_DONE_INT interrupt.">,
      Field<"ADC1_DONE_INT_CLR", 31, 1, Write, "Clear bit of APB_SARADC_ADC1_DONE_INT interrupt.">,
    ], "Clear DIG ADC interrupts">,
    Register<"DMA_CONF", 0x58, 32, [
      Field<"APB_ADC_EOF_NUM", 0, 16, ReadWrite, "Generate dma_in_suc_eof when sample cnt = spi_eof_num.">,
      Field<"APB_ADC_RESET_FSM", 30, 1, ReadWrite, "Reset DIG ADC CTRL status.">,
      Field<"APB_ADC_TRANS", 31, 1, ReadWrite, "Set this bit, DIG ADC CTRL uses SPI DMA.">,
    ], "Configure digital ADC DMA path">,
    Register<"CLKM_CONF", 0x5c, 32, [
      Field<"CLKM_DIV_NUM", 0, 8, ReadWrite, "Integral DIG_ADC clock divider value">,
      Field<"CLKM_DIV_B", 8, 6, ReadWrite, "Fractional clock divider numerator value">,
      Field<"CLKM_DIV_A", 14, 6, ReadWrite, "Fractional clock divider denominator value">,
      Field<"CLK_SEL", 21, 2, ReadWrite, "1: select APLL. 2: select APB_CLK. Other values: disable clock.">,
    ], "Configure DIG ADC clock">,
    Register<"APB_DAC_CTRL", 0x60, 32, [
      Field<"DAC_TIMER_TARGET", 0, 12, ReadWrite, "Set DAC timer target.">,
      Field<"DAC_TIMER_EN", 12, 1, ReadWrite, "Enable read dac data.">,
      Field<"APB_DAC_ALTER_MODE", 13, 1, ReadWrite, "Enable DAC alter mode.">,
      Field<"APB_DAC_TRANS", 14, 1, ReadWrite, "Enable DMA_DAC.">,
      Field<"DAC_RESET_FIFO", 15, 1, ReadWrite, "Reset DIG DAC FIFO.">,
      Field<"APB_DAC_RST", 16, 1, ReadWrite, "Reset DIG DAC by software.">,
    ], "Configure DAC settings">,
    Register<"APB_CTRL_DATE", 0x3fc, 32, [
      Field<"APB_CTRL_DATE", 0, 32, ReadWrite, "Version control register">,
    ], "Version control register">,
  ];
}

class APB_SARADCInstance<string Name, int Base> : PeripheralInstance<Name, Base, APB_SARADCPeripheral>;
def APB_SARADC : APB_SARADCInstance<"APB_SARADC", 0x3f440000>;

#endif // _PERIPHERALS_APB_SARADC_TD
