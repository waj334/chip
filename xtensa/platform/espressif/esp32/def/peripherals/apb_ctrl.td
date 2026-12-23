#ifndef _PERIPHERALS_APB_CTRL_TD
#define _PERIPHERALS_APB_CTRL_TD

include "base.td"

def APB_CTRLPeripheral : PeripheralType<"APB_CTRL", "APB (Advanced Peripheral Bus) Controller"> {
  let accessWidth = 32;
  let registers = [
    Register<"SYSCLK_CONF", 0x0, 32, [
      Field<"PRE_DIV_CNT", 0, 10, ReadWrite>,
      Field<"CLK_320M_EN", 10, 1, ReadWrite>,
      Field<"CLK_EN", 11, 1, ReadWrite>,
      Field<"RST_TICK_CNT", 12, 1, ReadWrite>,
      Field<"QUICK_CLK_CHNG", 13, 1, ReadWrite>,
    ], "">,
    Register<"XTAL_TICK_CONF", 0x4, 32, [
      Field<"XTAL_TICK_NUM", 0, 8, ReadWrite>,
    ], "">,
    Register<"PLL_TICK_CONF", 0x8, 32, [
      Field<"PLL_TICK_NUM", 0, 8, ReadWrite>,
    ], "">,
    Register<"CK8M_TICK_CONF", 0xc, 32, [
      Field<"CK8M_TICK_NUM", 0, 8, ReadWrite>,
    ], "">,
    Register<"APB_SARADC_CTRL", 0x10, 32, [
      Field<"SARADC_START_FORCE", 0, 1, ReadWrite>,
      Field<"SARADC_START", 1, 1, ReadWrite>,
      Field<"SARADC_SAR2_MUX", 2, 1, ReadWrite, "1: SAR ADC2 is controlled by DIG ADC2 CTRL 0: SAR ADC2 is controlled by PWDET CTRL">,
      Field<"SARADC_WORK_MODE", 3, 2, ReadWrite, "0: single mode 1: double mode 2: alternate mode">,
      Field<"SARADC_SAR_SEL", 5, 1, ReadWrite, "0: SAR1 1: SAR2 only work for single SAR mode">,
      Field<"SARADC_SAR_CLK_GATED", 6, 1, ReadWrite>,
      Field<"SARADC_SAR_CLK_DIV", 7, 8, ReadWrite, "SAR clock divider">,
      Field<"SARADC_SAR1_PATT_LEN", 15, 4, ReadWrite, "0 ~ 15 means length 1 ~ 16">,
      Field<"SARADC_SAR2_PATT_LEN", 19, 4, ReadWrite, "0 ~ 15 means length 1 ~ 16">,
      Field<"SARADC_SAR1_PATT_P_CLEAR", 23, 1, ReadWrite, "clear the pointer of pattern table for DIG ADC1 CTRL">,
      Field<"SARADC_SAR2_PATT_P_CLEAR", 24, 1, ReadWrite, "clear the pointer of pattern table for DIG ADC2 CTRL">,
      Field<"SARADC_DATA_SAR_SEL", 25, 1, ReadWrite, "1: sar_sel will be coded by the MSB of the 16-bit output data in this case the resolution should not be larger than 11 bits.">,
      Field<"SARADC_DATA_TO_I2S", 26, 1, ReadWrite, "1: I2S input data is from SAR ADC (for DMA) 0: I2S input data is from GPIO matrix">,
    ], "">,
    Register<"APB_SARADC_CTRL2", 0x14, 32, [
      Field<"SARADC_MEAS_NUM_LIMIT", 0, 1, ReadWrite>,
      Field<"SARADC_MAX_MEAS_NUM", 1, 8, ReadWrite, "max conversion number">,
      Field<"SARADC_SAR1_INV", 9, 1, ReadWrite, "1: data to DIG ADC1 CTRL is inverted otherwise not">,
      Field<"SARADC_SAR2_INV", 10, 1, ReadWrite, "1: data to DIG ADC2 CTRL is inverted otherwise not">,
    ], "">,
    Register<"APB_SARADC_FSM", 0x18, 32, [
      Field<"SARADC_RSTB_WAIT", 0, 8, ReadWrite>,
      Field<"SARADC_STANDBY_WAIT", 8, 8, ReadWrite>,
      Field<"SARADC_START_WAIT", 16, 8, ReadWrite>,
      Field<"SARADC_SAMPLE_CYCLE", 24, 8, ReadWrite, "sample cycles">,
    ], "">,
    RepeatingRegister<"APB_SARADC_SAR1_PATT_TAB", 4, 0x1c, 32, [
      Field<"SARADC_SAR1_PATT_TAB1", 0, 32, ReadWrite, "item 0 ~ 3 for pattern table 1 (each item one byte)">,
    ], "">,
    RepeatingRegister<"APB_SARADC_SAR2_PATT_TAB", 4, 0x2c, 32, [
      Field<"SARADC_SAR2_PATT_TAB1", 0, 32, ReadWrite, "item 0 ~ 3 for pattern table 2 (each item one byte)">,
    ], "">,
    Register<"APLL_TICK_CONF", 0x3c, 32, [
      Field<"APLL_TICK_NUM", 0, 8, ReadWrite>,
    ], "">,
    Register<"DATE", 0x7c, 32, [
      Field<"DATE", 0, 32, ReadWrite>,
    ], "">,
  ];
}

class APB_CTRLInstance<string Name, int Base> : PeripheralInstance<Name, Base, APB_CTRLPeripheral>;
def APB_CTRL : APB_CTRLInstance<"APB_CTRL", 0x3ff66000>;

#endif // _PERIPHERALS_APB_CTRL_TD
