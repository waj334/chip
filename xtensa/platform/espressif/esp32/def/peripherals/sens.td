#ifndef _PERIPHERALS_SENS_TD
#define _PERIPHERALS_SENS_TD

include "base.td"

def SENSPeripheral : PeripheralType<"SENS", "SENS Peripheral"> {
  let accessWidth = 32;
  let registers = [
    Register<"SAR_READ_CTRL", 0x0, 32, [
      Field<"SAR1_CLK_DIV", 0, 8, ReadWrite, "clock divider">,
      Field<"SAR1_SAMPLE_CYCLE", 8, 8, ReadWrite, "sample cycles for SAR ADC1">,
      Field<"SAR1_SAMPLE_BIT", 16, 2, ReadWrite, "00: for 9-bit width 01: for 10-bit width 10: for 11-bit width 11: for 12-bit width">,
      Field<"SAR1_CLK_GATED", 18, 1, ReadWrite>,
      Field<"SAR1_SAMPLE_NUM", 19, 8, ReadWrite>,
      Field<"SAR1_DIG_FORCE", 27, 1, ReadWrite, "1: SAR ADC1 controlled by DIG ADC1 CTRL 0: SAR ADC1 controlled by RTC ADC1 CTRL">,
      Field<"SAR1_DATA_INV", 28, 1, ReadWrite, "Invert SAR ADC1 data">,
    ], "">,
    Register<"SAR_READ_STATUS1", 0x4, 32, [
      Field<"SAR1_READER_STATUS", 0, 32, Read>,
    ], "">,
    Register<"SAR_MEAS_WAIT1", 0x8, 32, [
      Field<"SAR_AMP_WAIT1", 0, 16, ReadWrite>,
      Field<"SAR_AMP_WAIT2", 16, 16, ReadWrite>,
    ], "">,
    Register<"SAR_MEAS_WAIT2", 0xc, 32, [
      Field<"FORCE_XPD_SAR_SW", 0, 1, ReadWrite>,
      Field<"SAR_AMP_WAIT3", 0, 16, ReadWrite>,
      Field<"FORCE_XPD_AMP", 16, 2, ReadWrite>,
      Field<"FORCE_XPD_SAR", 18, 2, ReadWrite>,
      Field<"SAR2_RSTB_WAIT", 20, 8, ReadWrite>,
    ], "">,
    Register<"SAR_MEAS_CTRL", 0x10, 32, [
      Field<"XPD_SAR_AMP_FSM", 0, 4, ReadWrite>,
      Field<"AMP_RST_FB_FSM", 4, 4, ReadWrite>,
      Field<"AMP_SHORT_REF_FSM", 8, 4, ReadWrite>,
      Field<"AMP_SHORT_REF_GND_FSM", 12, 4, ReadWrite>,
      Field<"XPD_SAR_FSM", 16, 4, ReadWrite>,
      Field<"SAR_RSTB_FSM", 20, 4, ReadWrite>,
      Field<"SAR2_XPD_WAIT", 24, 8, ReadWrite>,
    ], "">,
    Register<"SAR_READ_STATUS2", 0x14, 32, [
      Field<"SAR2_READER_STATUS", 0, 32, Read>,
    ], "">,
    Register<"ULP_CP_SLEEP_CYC0", 0x18, 32, [
      Field<"SLEEP_CYCLES_S0", 0, 32, ReadWrite, "sleep cycles for ULP-coprocessor timer">,
    ], "">,
    Register<"ULP_CP_SLEEP_CYC1", 0x1c, 32, [
      Field<"SLEEP_CYCLES_S1", 0, 32, ReadWrite>,
    ], "">,
    Register<"ULP_CP_SLEEP_CYC2", 0x20, 32, [
      Field<"SLEEP_CYCLES_S2", 0, 32, ReadWrite>,
    ], "">,
    Register<"ULP_CP_SLEEP_CYC3", 0x24, 32, [
      Field<"SLEEP_CYCLES_S3", 0, 32, ReadWrite>,
    ], "">,
    Register<"ULP_CP_SLEEP_CYC4", 0x28, 32, [
      Field<"SLEEP_CYCLES_S4", 0, 32, ReadWrite>,
    ], "">,
    Register<"SAR_START_FORCE", 0x2c, 32, [
      Field<"SAR1_BIT_WIDTH", 0, 2, ReadWrite, "00: 9 bit 01: 10 bits 10: 11bits 11: 12bits">,
      Field<"SAR2_BIT_WIDTH", 2, 2, ReadWrite, "00: 9 bit 01: 10 bits 10: 11bits 11: 12bits">,
      Field<"SAR2_EN_TEST", 4, 1, ReadWrite, "SAR2_EN_TEST only active when reg_sar2_dig_force = 0">,
      Field<"SAR2_PWDET_CCT", 5, 3, ReadWrite, "SAR2_PWDET_CCT PA power detector capacitance tuning.">,
      Field<"ULP_CP_FORCE_START_TOP", 8, 1, ReadWrite, "1: ULP-coprocessor is started by SW 0: ULP-coprocessor is started by timer">,
      Field<"ULP_CP_START_TOP", 9, 1, ReadWrite, "Write 1 to start ULP-coprocessor only active when reg_ulp_cp_force_start_top = 1">,
      Field<"SARCLK_EN", 10, 1, ReadWrite>,
      Field<"PC_INIT", 11, 11, ReadWrite, "initialized PC for ULP-coprocessor">,
      Field<"SAR2_STOP", 22, 1, ReadWrite, "stop SAR ADC2 conversion">,
      Field<"SAR1_STOP", 23, 1, ReadWrite, "stop SAR ADC1 conversion">,
      Field<"SAR2_PWDET_EN", 24, 1, ReadWrite, "N/A">,
    ], "">,
    Register<"SAR_MEM_WR_CTRL", 0x30, 32, [
      Field<"MEM_WR_ADDR_INIT", 0, 11, ReadWrite>,
      Field<"MEM_WR_ADDR_SIZE", 11, 11, ReadWrite>,
      Field<"RTC_MEM_WR_OFFST_CLR", 22, 1, Write>,
    ], "">,
    Register<"SAR_ATTEN1", 0x34, 32, [
      Field<"SAR1_ATTEN", 0, 32, ReadWrite, "2-bit attenuation for each pad 11:1dB 10:6dB 01:3dB 00:0dB">,
    ], "">,
    Register<"SAR_ATTEN2", 0x38, 32, [
      Field<"SAR2_ATTEN", 0, 32, ReadWrite, "2-bit attenuation for each pad 11:1dB 10:6dB 01:3dB 00:0dB">,
    ], "">,
    Register<"SAR_SLAVE_ADDR1", 0x3c, 32, [
      Field<"I2C_SLAVE_ADDR1", 0, 11, ReadWrite>,
      Field<"I2C_SLAVE_ADDR0", 11, 11, ReadWrite>,
      Field<"MEAS_STATUS", 22, 8, Read>,
    ], "">,
    Register<"SAR_SLAVE_ADDR2", 0x40, 32, [
      Field<"I2C_SLAVE_ADDR3", 0, 11, ReadWrite>,
      Field<"I2C_SLAVE_ADDR2", 11, 11, ReadWrite>,
    ], "">,
    Register<"SAR_SLAVE_ADDR3", 0x44, 32, [
      Field<"I2C_SLAVE_ADDR5", 0, 11, ReadWrite>,
      Field<"I2C_SLAVE_ADDR4", 11, 11, ReadWrite>,
      Field<"TSENS_OUT", 22, 8, Read, "temperature sensor data out">,
      Field<"TSENS_RDY_OUT", 30, 1, Read, "indicate temperature sensor out ready">,
    ], "">,
    Register<"SAR_SLAVE_ADDR4", 0x48, 32, [
      Field<"I2C_SLAVE_ADDR7", 0, 11, ReadWrite>,
      Field<"I2C_SLAVE_ADDR6", 11, 11, ReadWrite>,
      Field<"I2C_RDATA", 22, 8, Read, "I2C read data">,
      Field<"I2C_DONE", 30, 1, Read, "indicate I2C done">,
    ], "">,
    Register<"SAR_TSENS_CTRL", 0x4c, 32, [
      Field<"TSENS_XPD_WAIT", 0, 12, ReadWrite>,
      Field<"TSENS_XPD_FORCE", 12, 1, ReadWrite>,
      Field<"TSENS_CLK_INV", 13, 1, ReadWrite>,
      Field<"TSENS_CLK_GATED", 14, 1, ReadWrite>,
      Field<"TSENS_IN_INV", 15, 1, ReadWrite, "invert temperature sensor data">,
      Field<"TSENS_CLK_DIV", 16, 8, ReadWrite, "temperature sensor clock divider">,
      Field<"TSENS_POWER_UP", 24, 1, ReadWrite, "temperature sensor power up">,
      Field<"TSENS_POWER_UP_FORCE", 25, 1, ReadWrite, "1: dump out & power up controlled by SW 0: by FSM">,
      Field<"TSENS_DUMP_OUT", 26, 1, ReadWrite, "temperature sensor dump out only active when reg_tsens_power_up_force = 1">,
    ], "">,
    Register<"SAR_I2C_CTRL", 0x50, 32, [
      Field<"SAR_I2C_CTRL", 0, 28, ReadWrite, "I2C control data only active when reg_sar_i2c_start_force = 1">,
      Field<"SAR_I2C_START", 28, 1, ReadWrite, "start I2C only active when reg_sar_i2c_start_force = 1">,
      Field<"SAR_I2C_START_FORCE", 29, 1, ReadWrite, "1: I2C started by SW 0: I2C started by FSM">,
    ], "">,
    Register<"SAR_MEAS_START1", 0x54, 32, [
      Field<"MEAS1_DATA_SAR", 0, 16, Read, "SAR ADC1 data">,
      Field<"MEAS1_DONE_SAR", 16, 1, Read, "SAR ADC1 conversion done indication">,
      Field<"MEAS1_START_SAR", 17, 1, ReadWrite, "SAR ADC1 controller (in RTC) starts conversion only active when reg_meas1_start_force = 1">,
      Field<"MEAS1_START_FORCE", 18, 1, ReadWrite, "1: SAR ADC1 controller (in RTC) is started by SW 0: SAR ADC1 controller is started by ULP-coprocessor">,
      Field<"SAR1_EN_PAD", 19, 12, ReadWrite, "SAR ADC1 pad enable bitmap only active when reg_sar1_en_pad_force = 1">,
      Field<"SAR1_EN_PAD_FORCE", 31, 1, ReadWrite, "1: SAR ADC1 pad enable bitmap is controlled by SW 0: SAR ADC1 pad enable bitmap is controlled by ULP-coprocessor">,
    ], "">,
    Register<"SAR_TOUCH_CTRL1", 0x58, 32, [
      Field<"TOUCH_MEAS_DELAY", 0, 16, ReadWrite, "the meas length (in 8MHz)">,
      Field<"TOUCH_XPD_WAIT", 16, 8, ReadWrite, "the waiting cycles (in 8MHz) between TOUCH_START and TOUCH_XPD">,
      Field<"TOUCH_OUT_SEL", 24, 1, ReadWrite, "1: when the counter is greater then the threshold the touch pad is considered as \"touched\" 0: when the counter is less than the threshold the touch pad is considered as \"touched\"">,
      Field<"TOUCH_OUT_1EN", 25, 1, ReadWrite, "1: wakeup interrupt is generated if SET1 is \"touched\" 0: wakeup interrupt is generated only if SET1 & SET2 is both \"touched\"">,
      Field<"XPD_HALL_FORCE", 26, 1, ReadWrite, "1: XPD HALL is controlled by SW. 0: XPD HALL is controlled by FSM in ULP-coprocessor">,
      Field<"HALL_PHASE_FORCE", 27, 1, ReadWrite, "1: HALL PHASE is controlled by SW 0: HALL PHASE is controlled by FSM in ULP-coprocessor">,
    ], "">,
    Register<"SAR_TOUCH_THRES1", 0x5c, 32, [
      Field<"TOUCH_OUT_TH1", 0, 16, ReadWrite, "the threshold for touch pad 1">,
      Field<"TOUCH_OUT_TH0", 16, 16, ReadWrite, "the threshold for touch pad 0">,
    ], "">,
    Register<"SAR_TOUCH_THRES2", 0x60, 32, [
      Field<"TOUCH_OUT_TH3", 0, 16, ReadWrite, "the threshold for touch pad 3">,
      Field<"TOUCH_OUT_TH2", 16, 16, ReadWrite, "the threshold for touch pad 2">,
    ], "">,
    Register<"SAR_TOUCH_THRES3", 0x64, 32, [
      Field<"TOUCH_OUT_TH5", 0, 16, ReadWrite, "the threshold for touch pad 5">,
      Field<"TOUCH_OUT_TH4", 16, 16, ReadWrite, "the threshold for touch pad 4">,
    ], "">,
    Register<"SAR_TOUCH_THRES4", 0x68, 32, [
      Field<"TOUCH_OUT_TH7", 0, 16, ReadWrite, "the threshold for touch pad 7">,
      Field<"TOUCH_OUT_TH6", 16, 16, ReadWrite, "the threshold for touch pad 6">,
    ], "">,
    Register<"SAR_TOUCH_THRES5", 0x6c, 32, [
      Field<"TOUCH_OUT_TH9", 0, 16, ReadWrite, "the threshold for touch pad 9">,
      Field<"TOUCH_OUT_TH8", 16, 16, ReadWrite, "the threshold for touch pad 8">,
    ], "">,
    Register<"SAR_TOUCH_OUT1", 0x70, 32, [
      Field<"TOUCH_MEAS_OUT1", 0, 16, Read, "the counter for touch pad 1">,
      Field<"TOUCH_MEAS_OUT0", 16, 16, Read, "the counter for touch pad 0">,
    ], "">,
    Register<"SAR_TOUCH_OUT2", 0x74, 32, [
      Field<"TOUCH_MEAS_OUT3", 0, 16, Read, "the counter for touch pad 3">,
      Field<"TOUCH_MEAS_OUT2", 16, 16, Read, "the counter for touch pad 2">,
    ], "">,
    Register<"SAR_TOUCH_OUT3", 0x78, 32, [
      Field<"TOUCH_MEAS_OUT5", 0, 16, Read, "the counter for touch pad 5">,
      Field<"TOUCH_MEAS_OUT4", 16, 16, Read, "the counter for touch pad 4">,
    ], "">,
    Register<"SAR_TOUCH_OUT4", 0x7c, 32, [
      Field<"TOUCH_MEAS_OUT7", 0, 16, Read, "the counter for touch pad 7">,
      Field<"TOUCH_MEAS_OUT6", 16, 16, Read, "the counter for touch pad 6">,
    ], "">,
    Register<"SAR_TOUCH_OUT5", 0x80, 32, [
      Field<"TOUCH_MEAS_OUT9", 0, 16, Read, "the counter for touch pad 9">,
      Field<"TOUCH_MEAS_OUT8", 16, 16, Read, "the counter for touch pad 8">,
    ], "">,
    Register<"SAR_TOUCH_CTRL2", 0x84, 32, [
      Field<"TOUCH_MEAS_EN", 0, 10, Read, "10-bit register to indicate which pads are \"touched\"">,
      Field<"TOUCH_MEAS_DONE", 10, 1, Read, "fsm set 1 to indicate touch touch meas is done">,
      Field<"TOUCH_START_FSM_EN", 11, 1, ReadWrite, "1: TOUCH_START & TOUCH_XPD is controlled by touch fsm 0: TOUCH_START & TOUCH_XPD is controlled by registers">,
      Field<"TOUCH_START_EN", 12, 1, ReadWrite, "1: start touch fsm valid when reg_touch_start_force is set">,
      Field<"TOUCH_START_FORCE", 13, 1, ReadWrite, "1: to start touch fsm by SW 0: to start touch fsm by timer">,
      Field<"TOUCH_SLEEP_CYCLES", 14, 16, ReadWrite, "sleep cycles for timer">,
      Field<"TOUCH_MEAS_EN_CLR", 30, 1, Write, "to clear reg_touch_meas_en">,
    ], "">,
    Register<"SAR_TOUCH_ENABLE", 0x8c, 32, [
      Field<"TOUCH_PAD_WORKEN", 0, 10, ReadWrite, "Bitmap defining the working set during the measurement.">,
      Field<"TOUCH_PAD_OUTEN2", 10, 10, ReadWrite, "Bitmap defining SET2 for generating wakeup interrupt. SET2 is \"touched\" only if at least one of touch pad in SET2 is \"touched\".">,
      Field<"TOUCH_PAD_OUTEN1", 20, 10, ReadWrite, "Bitmap defining SET1 for generating wakeup interrupt. SET1 is \"touched\" only if at least one of touch pad in SET1 is \"touched\".">,
    ], "">,
    Register<"SAR_READ_CTRL2", 0x90, 32, [
      Field<"SAR2_CLK_DIV", 0, 8, ReadWrite, "clock divider">,
      Field<"SAR2_SAMPLE_CYCLE", 8, 8, ReadWrite, "sample cycles for SAR ADC2">,
      Field<"SAR2_SAMPLE_BIT", 16, 2, ReadWrite, "00: for 9-bit width 01: for 10-bit width 10: for 11-bit width 11: for 12-bit width">,
      Field<"SAR2_CLK_GATED", 18, 1, ReadWrite>,
      Field<"SAR2_SAMPLE_NUM", 19, 8, ReadWrite>,
      Field<"SAR2_PWDET_FORCE", 27, 1, ReadWrite>,
      Field<"SAR2_DIG_FORCE", 28, 1, ReadWrite, "1: SAR ADC2 controlled by DIG ADC2 CTRL or PWDET CTRL 0: SAR ADC2 controlled by RTC ADC2 CTRL">,
      Field<"SAR2_DATA_INV", 29, 1, ReadWrite, "Invert SAR ADC2 data">,
    ], "">,
    Register<"SAR_MEAS_START2", 0x94, 32, [
      Field<"MEAS2_DATA_SAR", 0, 16, Read, "SAR ADC2 data">,
      Field<"MEAS2_DONE_SAR", 16, 1, Read, "SAR ADC2 conversion done indication">,
      Field<"MEAS2_START_SAR", 17, 1, ReadWrite, "SAR ADC2 controller (in RTC) starts conversion only active when reg_meas2_start_force = 1">,
      Field<"MEAS2_START_FORCE", 18, 1, ReadWrite, "1: SAR ADC2 controller (in RTC) is started by SW 0: SAR ADC2 controller is started by ULP-coprocessor">,
      Field<"SAR2_EN_PAD", 19, 12, ReadWrite, "SAR ADC2 pad enable bitmap only active when reg_sar2_en_pad_force = 1">,
      Field<"SAR2_EN_PAD_FORCE", 31, 1, ReadWrite, "1: SAR ADC2 pad enable bitmap is controlled by SW 0: SAR ADC2 pad enable bitmap is controlled by ULP-coprocessor">,
    ], "">,
    Register<"SAR_DAC_CTRL1", 0x98, 32, [
      Field<"SW_FSTEP", 0, 16, ReadWrite, "frequency step for CW generator can be used to adjust the frequency">,
      Field<"SW_TONE_EN", 16, 1, ReadWrite, "1: enable CW generator 0: disable CW generator">,
      Field<"DEBUG_BIT_SEL", 17, 5, ReadWrite>,
      Field<"DAC_DIG_FORCE", 22, 1, ReadWrite, "1: DAC1 & DAC2 use DMA 0: DAC1 & DAC2 do not use DMA">,
      Field<"DAC_CLK_FORCE_LOW", 23, 1, ReadWrite, "1: force PDAC_CLK to low">,
      Field<"DAC_CLK_FORCE_HIGH", 24, 1, ReadWrite, "1: force PDAC_CLK to high">,
      Field<"DAC_CLK_INV", 25, 1, ReadWrite, "1: invert PDAC_CLK">,
    ], "">,
    Register<"SAR_DAC_CTRL2", 0x9c, 32, [
      Field<"DAC_DC1", 0, 8, ReadWrite, "DC offset for DAC1 CW generator">,
      Field<"DAC_DC2", 8, 8, ReadWrite, "DC offset for DAC2 CW generator">,
      Field<"DAC_SCALE1", 16, 2, ReadWrite, "00: no scale 01: scale to 1/2 10: scale to 1/4 scale to 1/8">,
      Field<"DAC_SCALE2", 18, 2, ReadWrite, "00: no scale 01: scale to 1/2 10: scale to 1/4 scale to 1/8">,
      Field<"DAC_INV1", 20, 2, ReadWrite, "00: do not invert any bits 01: invert all bits 10: invert MSB 11: invert all bits except MSB">,
      Field<"DAC_INV2", 22, 2, ReadWrite, "00: do not invert any bits 01: invert all bits 10: invert MSB 11: invert all bits except MSB">,
      Field<"DAC_CW_EN1", 24, 1, ReadWrite, "1: to select CW generator as source to PDAC1_DAC[7:0] 0: to select register reg_pdac1_dac[7:0] as source to PDAC1_DAC[7:0]">,
      Field<"DAC_CW_EN2", 25, 1, ReadWrite, "1: to select CW generator as source to PDAC2_DAC[7:0] 0: to select register reg_pdac2_dac[7:0] as source to PDAC2_DAC[7:0]">,
    ], "">,
    Register<"SAR_MEAS_CTRL2", 0xa0, 32, [
      Field<"SAR1_DAC_XPD_FSM", 0, 4, ReadWrite>,
      Field<"SAR1_DAC_XPD_FSM_IDLE", 4, 1, ReadWrite>,
      Field<"XPD_SAR_AMP_FSM_IDLE", 5, 1, ReadWrite>,
      Field<"AMP_RST_FB_FSM_IDLE", 6, 1, ReadWrite>,
      Field<"AMP_SHORT_REF_FSM_IDLE", 7, 1, ReadWrite>,
      Field<"AMP_SHORT_REF_GND_FSM_IDLE", 8, 1, ReadWrite>,
      Field<"XPD_SAR_FSM_IDLE", 9, 1, ReadWrite>,
      Field<"SAR_RSTB_FSM_IDLE", 10, 1, ReadWrite>,
      Field<"SAR2_RSTB_FORCE", 11, 2, ReadWrite>,
      Field<"AMP_RST_FB_FORCE", 13, 2, ReadWrite>,
      Field<"AMP_SHORT_REF_FORCE", 15, 2, ReadWrite>,
      Field<"AMP_SHORT_REF_GND_FORCE", 17, 2, ReadWrite>,
    ], "">,
    Register<"SAR_NOUSE", 0xf8, 32, [
      Field<"SAR_NOUSE", 0, 32, ReadWrite>,
    ], "">,
    Register<"SARDATE", 0xfc, 32, [
      Field<"SAR_DATE", 0, 28, ReadWrite>,
    ], "">,
  ];
}

class SENSInstance<string Name, int Base> : PeripheralInstance<Name, Base, SENSPeripheral>;
def SENS : SENSInstance<"SENS", 0x3ff48800>;

#endif // _PERIPHERALS_SENS_TD
