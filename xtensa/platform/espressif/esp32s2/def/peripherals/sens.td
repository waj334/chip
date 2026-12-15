#ifndef _PERIPHERALS_SENS_TD
#define _PERIPHERALS_SENS_TD

include "base.td"

def SENSPeripheral : PeripheralType<"SENS", "SENS Peripheral"> {
  let accessWidth = 32;
  let registers = [
    Register<"SAR_READER1_CTRL", 0x0, 32, [
      Field<"SAR1_CLK_DIV", 0, 8, ReadWrite, "Clock divider.">,
      Field<"SAR1_CLK_GATED", 18, 1, ReadWrite>,
      Field<"SAR1_SAMPLE_NUM", 19, 8, ReadWrite>,
      Field<"SAR1_DATA_INV", 28, 1, ReadWrite, "Invert SAR ADC1 data.">,
      Field<"SAR1_INT_EN", 29, 1, ReadWrite, "Enable SAR ADC1 to send out interrupt.">,
    ], "RTC ADC1 data and sampling control">,
    Register<"SAR_READER1_STATUS", 0x4, 32, [
      Field<"SAR1_READER_STATUS", 0, 32, Read>,
    ], "saradc1 status for debug">,
    Register<"SAR_MEAS1_CTRL1", 0x8, 32, [
      Field<"RTC_SARADC_RESET", 22, 1, ReadWrite, "SAR ADC software reset.">,
      Field<"RTC_SARADC_CLKGATE_EN", 23, 1, ReadWrite, "Enable bit of SAR ADC clock gate.">,
      Field<"FORCE_XPD_AMP", 24, 2, ReadWrite>,
      Field<"AMP_RST_FB_FORCE", 26, 2, ReadWrite>,
      Field<"AMP_SHORT_REF_FORCE", 28, 2, ReadWrite>,
      Field<"AMP_SHORT_REF_GND_FORCE", 30, 2, ReadWrite>,
    ], "Configure RTC ADC1 controller">,
    Register<"SAR_MEAS1_CTRL2", 0xc, 32, [
      Field<"MEAS1_DATA_SAR", 0, 16, Read, "SAR ADC1 data">,
      Field<"MEAS1_DONE_SAR", 16, 1, Read, "Indicate SAR ADC1 conversion is done.">,
      Field<"MEAS1_START_SAR", 17, 1, ReadWrite, "SAR ADC1 controller (in RTC) starts conversion, active only when SENS_MEAS1_START_FORCE = 1.">,
      Field<"MEAS1_START_FORCE", 18, 1, ReadWrite, "1: SAR ADC1 controller (in RTC) is started by software. 0: SAR ADC1 controller is started by ULP coprocessor.">,
      Field<"SAR1_EN_PAD", 19, 12, ReadWrite, "SAR ADC1 pad enable bitmap, active only when SENS_SAR1_EN_PAD_FORCE = 1.">,
      Field<"SAR1_EN_PAD_FORCE", 31, 1, ReadWrite, "1: SAR ADC1 pad enable bitmap is controlled by software. 0: SAR ADC1 pad enable bitmap is controlled by ULP coprocessor.">,
    ], "Control RTC ADC1 conversion and status">,
    Register<"SAR_MEAS1_MUX", 0x10, 32, [
      Field<"SAR1_DIG_FORCE", 31, 1, ReadWrite, "1: SAR ADC1 controlled by DIG ADC1 CTRL">,
    ], "Select the controller for SAR ADC1">,
    Register<"SAR_ATTEN1", 0x14, 32, [
      Field<"SAR1_ATTEN", 0, 32, ReadWrite, "2-bit attenuation for each pad. [1:0] is used for channel 0, [3:2] is used for channel 1, etc.">,
    ], "Configure SAR ADC1 attenuation">,
    Register<"SAR_AMP_CTRL1", 0x18, 32, [
      Field<"SAR_AMP_WAIT1", 0, 16, ReadWrite>,
      Field<"SAR_AMP_WAIT2", 16, 16, ReadWrite>,
    ], "AMP control">,
    Register<"SAR_AMP_CTRL2", 0x1c, 32, [
      Field<"SAR1_DAC_XPD_FSM_IDLE", 0, 1, ReadWrite>,
      Field<"XPD_SAR_AMP_FSM_IDLE", 1, 1, ReadWrite>,
      Field<"AMP_RST_FB_FSM_IDLE", 2, 1, ReadWrite>,
      Field<"AMP_SHORT_REF_FSM_IDLE", 3, 1, ReadWrite>,
      Field<"AMP_SHORT_REF_GND_FSM_IDLE", 4, 1, ReadWrite>,
      Field<"XPD_SAR_FSM_IDLE", 5, 1, ReadWrite>,
      Field<"SAR_RSTB_FSM_IDLE", 6, 1, ReadWrite>,
      Field<"SAR_AMP_WAIT3", 16, 16, ReadWrite>,
    ], "AMP control">,
    Register<"SAR_AMP_CTRL3", 0x20, 32, [
      Field<"SAR1_DAC_XPD_FSM", 0, 4, ReadWrite, "Control of DAC. 4’b0010: disable DAC. 4’b0000: power up DAC by FSM. 4’b0011: power up DAC by software.">,
      Field<"XPD_SAR_AMP_FSM", 4, 4, ReadWrite>,
      Field<"AMP_RST_FB_FSM", 8, 4, ReadWrite>,
      Field<"AMP_SHORT_REF_FSM", 12, 4, ReadWrite>,
      Field<"AMP_SHORT_REF_GND_FSM", 16, 4, ReadWrite>,
      Field<"XPD_SAR_FSM", 20, 4, ReadWrite>,
      Field<"SAR_RSTB_FSM", 24, 4, ReadWrite>,
    ], "AMP control register">,
    Register<"SAR_READER2_CTRL", 0x24, 32, [
      Field<"SAR2_CLK_DIV", 0, 8, ReadWrite, "clock divider">,
      Field<"SAR2_WAIT_ARB_CYCLE", 16, 2, ReadWrite, "wait arbit stable after sar_done">,
      Field<"SAR2_CLK_GATED", 18, 1, ReadWrite>,
      Field<"SAR2_SAMPLE_NUM", 19, 8, ReadWrite>,
      Field<"SAR2_DATA_INV", 29, 1, ReadWrite, "Invert SAR ADC2 data">,
      Field<"SAR2_INT_EN", 30, 1, ReadWrite, "enable saradc2 to send out interrupt">,
    ], "RTC ADC2 data and sampling control">,
    Register<"SAR_READER2_STATUS", 0x28, 32, [
      Field<"SAR2_READER_STATUS", 0, 32, Read>,
    ], "saradc2 status for debug">,
    Register<"SAR_MEAS2_CTRL1", 0x2c, 32, [
      Field<"SAR2_CNTL_STATE", 0, 3, Read, "saradc2_cntl_fsm">,
      Field<"SAR2_PWDET_CAL_EN", 3, 1, ReadWrite, "rtc control pwdet enable">,
      Field<"SAR2_PKDET_CAL_EN", 4, 1, ReadWrite, "rtc control pkdet enable">,
      Field<"SAR2_EN_TEST", 5, 1, ReadWrite, "SAR2_EN_TEST">,
      Field<"SAR2_RSTB_FORCE", 6, 2, ReadWrite>,
      Field<"SAR2_STANDBY_WAIT", 8, 8, ReadWrite>,
      Field<"SAR2_RSTB_WAIT", 16, 8, ReadWrite>,
      Field<"SAR2_XPD_WAIT", 24, 8, ReadWrite>,
    ], "configure rtc saradc2">,
    Register<"SAR_MEAS2_CTRL2", 0x30, 32, [
      Field<"MEAS2_DATA_SAR", 0, 16, Read, "SAR ADC2 data.">,
      Field<"MEAS2_DONE_SAR", 16, 1, Read, "Indicate SAR ADC2 conversion is done.">,
      Field<"MEAS2_START_SAR", 17, 1, ReadWrite, "SAR ADC2 controller (in RTC) starts conversion, active only when SENS_MEAS2_START_FORCE = 1.">,
      Field<"MEAS2_START_FORCE", 18, 1, ReadWrite, "1: SAR ADC2 controller (in RTC) is started by software. 0: SAR ADC2 controller is started by ULP coprocessor.">,
      Field<"SAR2_EN_PAD", 19, 12, ReadWrite, "SAR ADC2 pad enable bitmap, active only whenSENS_SAR2_EN_PAD_FORCE = 1.">,
      Field<"SAR2_EN_PAD_FORCE", 31, 1, ReadWrite, "1: SAR ADC2 pad enable bitmap is controlled by software. 0: SAR ADC2 pad enable bitmap is controlled by ULP coprocessor.">,
    ], "Control RTC ADC2 conversion and status">,
    Register<"SAR_MEAS2_MUX", 0x34, 32, [
      Field<"SAR2_PWDET_CCT", 28, 3, ReadWrite, "SAR2_PWDET_CCT, PA power detector capacitance tuning.">,
      Field<"SAR2_RTC_FORCE", 31, 1, ReadWrite, "In sleep, force to use RTC to control ADC.">,
    ], "Select the controller for SAR ADC2">,
    Register<"SAR_ATTEN2", 0x38, 32, [
      Field<"SAR2_ATTEN", 0, 32, ReadWrite, "2-bit attenuation for each pad. [1:0] is used for channel 0, [3:2] is used for channel 1, etc.">,
    ], "Configure SAR ADC2 attenuation">,
    Register<"SAR_POWER_XPD_SAR", 0x3c, 32, [
      Field<"FORCE_XPD_SAR", 29, 2, ReadWrite>,
      Field<"SARCLK_EN", 31, 1, ReadWrite>,
    ], "configure saradc’s power by sw">,
    Register<"SAR_SLAVE_ADDR1", 0x40, 32, [
      Field<"I2C_SLAVE_ADDR1", 0, 11, ReadWrite, "RTC I2C slave address 1">,
      Field<"I2C_SLAVE_ADDR0", 11, 11, ReadWrite, "RTC I2C slave address 0">,
      Field<"MEAS_STATUS", 22, 8, Read>,
    ], "Configure slave addresses 0-1 of RTC I2C">,
    Register<"SAR_SLAVE_ADDR2", 0x44, 32, [
      Field<"I2C_SLAVE_ADDR3", 0, 11, ReadWrite, "RTC I2C slave address 3">,
      Field<"I2C_SLAVE_ADDR2", 11, 11, ReadWrite, "RTC I2C slave address 2">,
    ], "Configure slave addresses 2-3 of RTC I2C">,
    Register<"SAR_SLAVE_ADDR3", 0x48, 32, [
      Field<"I2C_SLAVE_ADDR5", 0, 11, ReadWrite, "RTC I2C slave address 5">,
      Field<"I2C_SLAVE_ADDR4", 11, 11, ReadWrite, "RTC I2C slave address 4">,
    ], "Configure slave addresses 4-5 of RTC I2C">,
    Register<"SAR_SLAVE_ADDR4", 0x4c, 32, [
      Field<"I2C_SLAVE_ADDR7", 0, 11, ReadWrite, "RTC I2C slave address 7">,
      Field<"I2C_SLAVE_ADDR6", 11, 11, ReadWrite, "RTC I2C slave address 6">,
    ], "Configure slave addresses 6-7 of RTC I2C">,
    Register<"SAR_TSENS_CTRL", 0x50, 32, [
      Field<"TSENS_OUT", 0, 8, Read, "Temperature sensor data out.">,
      Field<"TSENS_READY", 8, 1, Read, "Indicate temperature sensor out ready.">,
      Field<"TSENS_INT_EN", 12, 1, ReadWrite, "Enable temperature sensor to send out interrupt.">,
      Field<"TSENS_IN_INV", 13, 1, ReadWrite, "Invert temperature sensor data.">,
      Field<"TSENS_CLK_DIV", 14, 8, ReadWrite, "Temperature sensor clock divider.">,
      Field<"TSENS_POWER_UP", 22, 1, ReadWrite, "Temperature sensor power up.">,
      Field<"TSENS_POWER_UP_FORCE", 23, 1, ReadWrite, "1: dump out and power up controlled by software. 0: by FSM.">,
      Field<"TSENS_DUMP_OUT", 24, 1, ReadWrite, "Temperature sensor dump out only active when SENS_TSENS_POWER_UP_FORCE = 1.">,
    ], "Temperature sensor data control">,
    Register<"SAR_TSENS_CTRL2", 0x54, 32, [
      Field<"TSENS_XPD_WAIT", 0, 12, ReadWrite>,
      Field<"TSENS_XPD_FORCE", 12, 2, ReadWrite>,
      Field<"TSENS_CLK_INV", 14, 1, ReadWrite>,
      Field<"TSENS_CLKGATE_EN", 15, 1, ReadWrite, "Enable temperature sensor clock.">,
      Field<"TSENS_RESET", 16, 1, ReadWrite, "Reset temperature sensor.">,
    ], "Temperature sensor control">,
    Register<"SAR_I2C_CTRL", 0x58, 32, [
      Field<"SAR_I2C_CTRL", 0, 28, ReadWrite, "RTC I2C control data. Active only when SENS_SAR_I2C_START_FORCE = 1.">,
      Field<"SAR_I2C_START", 28, 1, ReadWrite, "Start RTC I2C. Active only when SENS_SAR_I2C_START_FORCE = 1">,
      Field<"SAR_I2C_START_FORCE", 29, 1, ReadWrite, "0: RTC I2C started by FSM. 1: RTC I2C started by software.">,
    ], "Configure RTC I2C transmission">,
    Register<"SAR_TOUCH_CONF", 0x5c, 32, [
      Field<"TOUCH_OUTEN", 0, 15, ReadWrite, "Enable touch controller output.">,
      Field<"TOUCH_STATUS_CLR", 15, 1, Write, "Clear all touch active status.">,
      Field<"TOUCH_DATA_SEL", 16, 2, ReadWrite, "0 and 1: touch_raw_data; 2: base_line; 3: touch_smooth_data.">,
      Field<"TOUCH_DENOISE_END", 18, 1, Read, "Touch denoise done.">,
      Field<"TOUCH_UNIT_END", 19, 1, Read, "Indicate the completion of sampling.">,
      Field<"TOUCH_APPROACH_PAD2", 20, 4, ReadWrite, "Indicate which pad is selected as proximity pad2">,
      Field<"TOUCH_APPROACH_PAD1", 24, 4, ReadWrite, "Indicate which pad is selected as proximity pad1">,
      Field<"TOUCH_APPROACH_PAD0", 28, 4, ReadWrite, "Indicate which pad is selected as proximity pad0">,
    ], "Touch sensor configuration register">,
    Register<"SAR_TOUCH_THRES1", 0x60, 32, [
      Field<"TOUCH_OUT_TH1", 0, 22, ReadWrite, "Finger threshold for touch pad 1">,
    ], "Finger threshold for touch pad 1">,
    Register<"SAR_TOUCH_THRES2", 0x64, 32, [
      Field<"TOUCH_OUT_TH2", 0, 22, ReadWrite, "Finger threshold for touch pad 2">,
    ], "Finger threshold for touch pad 2">,
    Register<"SAR_TOUCH_THRES3", 0x68, 32, [
      Field<"TOUCH_OUT_TH3", 0, 22, ReadWrite, "Finger threshold for touch pad 3">,
    ], "Finger threshold for touch pad 3">,
    Register<"SAR_TOUCH_THRES4", 0x6c, 32, [
      Field<"TOUCH_OUT_TH4", 0, 22, ReadWrite, "Finger threshold for touch pad 4">,
    ], "Finger threshold for touch pad 4">,
    Register<"SAR_TOUCH_THRES5", 0x70, 32, [
      Field<"TOUCH_OUT_TH5", 0, 22, ReadWrite, "Finger threshold for touch pad 5">,
    ], "Finger threshold for touch pad 5">,
    Register<"SAR_TOUCH_THRES6", 0x74, 32, [
      Field<"TOUCH_OUT_TH6", 0, 22, ReadWrite, "Finger threshold for touch pad 6">,
    ], "Finger threshold for touch pad 6">,
    Register<"SAR_TOUCH_THRES7", 0x78, 32, [
      Field<"TOUCH_OUT_TH7", 0, 22, ReadWrite, "Finger threshold for touch pad 7">,
    ], "Finger threshold for touch pad 7">,
    Register<"SAR_TOUCH_THRES8", 0x7c, 32, [
      Field<"TOUCH_OUT_TH8", 0, 22, ReadWrite, "Finger threshold for touch pad 8">,
    ], "Finger threshold for touch pad 8">,
    Register<"SAR_TOUCH_THRES9", 0x80, 32, [
      Field<"TOUCH_OUT_TH9", 0, 22, ReadWrite, "Finger threshold for touch pad 9">,
    ], "Finger threshold for touch pad 9">,
    Register<"SAR_TOUCH_THRES10", 0x84, 32, [
      Field<"TOUCH_OUT_TH10", 0, 22, ReadWrite, "Finger threshold for touch pad 10">,
    ], "Finger threshold for touch pad 10">,
    Register<"SAR_TOUCH_THRES11", 0x88, 32, [
      Field<"TOUCH_OUT_TH11", 0, 22, ReadWrite, "Finger threshold for touch pad 11">,
    ], "Finger threshold for touch pad 11">,
    Register<"SAR_TOUCH_THRES12", 0x8c, 32, [
      Field<"TOUCH_OUT_TH12", 0, 22, ReadWrite, "Finger threshold for touch pad 12">,
    ], "Finger threshold for touch pad 12">,
    Register<"SAR_TOUCH_THRES13", 0x90, 32, [
      Field<"TOUCH_OUT_TH13", 0, 22, ReadWrite, "Finger threshold for touch pad 13">,
    ], "Finger threshold for touch pad 13">,
    Register<"SAR_TOUCH_THRES14", 0x94, 32, [
      Field<"TOUCH_OUT_TH14", 0, 22, ReadWrite, "Finger threshold for touch pad 14">,
    ], "Finger threshold for touch pad 14">,
    Register<"SAR_TOUCH_CHN_ST", 0xd4, 32, [
      Field<"TOUCH_PAD_ACTIVE", 0, 15, Read, "Touch active status">,
      Field<"TOUCH_CHANNEL_CLR", 15, 15, Write, "Clear touch channel">,
      Field<"TOUCH_MEAS_DONE", 31, 1, Read, "Signal flag that indicates one touch pad is done.">,
    ], "Touch channel status register">,
    Register<"SAR_TOUCH_STATUS0", 0xd8, 32, [
      Field<"TOUCH_DENOISE_DATA", 0, 22, Read, "Denoise measure value from touch sensor 0.">,
      Field<"TOUCH_SCAN_CURR", 22, 4, Read, "Current pad in scan status">,
    ], "Status of touch controller">,
    Register<"SAR_TOUCH_STATUS1", 0xdc, 32, [
      Field<"TOUCH_PAD1_DATA", 0, 22, Read, "The data of touch pad 1, depending on the setting of SENS_TOUCH_DATA_SEL.">,
      Field<"TOUCH_PAD1_DEBOUNCE", 29, 3, Read, "Touch pad 1 debounce value.">,
    ], "Touch pad 1 status">,
    Register<"SAR_TOUCH_STATUS2", 0xe0, 32, [
      Field<"TOUCH_PAD2_DATA", 0, 22, Read, "The data of touch pad 2, depending on the setting of SENS_TOUCH_DATA_SEL.">,
      Field<"TOUCH_PAD2_DEBOUNCE", 29, 3, Read, "Touch pad 2 debounce value.">,
    ], "Touch pad 2 status">,
    Register<"SAR_TOUCH_STATUS3", 0xe4, 32, [
      Field<"TOUCH_PAD3_DATA", 0, 22, Read, "The data of touch pad 3, depending on the setting of SENS_TOUCH_DATA_SEL.">,
      Field<"TOUCH_PAD3_DEBOUNCE", 29, 3, Read, "Touch pad 3 debounce value.">,
    ], "Touch pad 3 status">,
    Register<"SAR_TOUCH_STATUS4", 0xe8, 32, [
      Field<"TOUCH_PAD4_DATA", 0, 22, Read, "The data of touch pad 4, depending on the setting of SENS_TOUCH_DATA_SEL.">,
      Field<"TOUCH_PAD4_DEBOUNCE", 29, 3, Read, "Touch pad 4 debounce value.">,
    ], "Touch pad 4 status">,
    Register<"SAR_TOUCH_STATUS5", 0xec, 32, [
      Field<"TOUCH_PAD5_DATA", 0, 22, Read, "The data of touch pad 5, depending on the setting of SENS_TOUCH_DATA_SEL.">,
      Field<"TOUCH_PAD5_DEBOUNCE", 29, 3, Read, "Touch pad 5 debounce value.">,
    ], "Touch pad 5 status">,
    Register<"SAR_TOUCH_STATUS6", 0xf0, 32, [
      Field<"TOUCH_PAD6_DATA", 0, 22, Read, "The data of touch pad 6, depending on the setting of SENS_TOUCH_DATA_SEL.">,
      Field<"TOUCH_PAD6_DEBOUNCE", 29, 3, Read, "Touch pad 6 debounce value.">,
    ], "Touch pad 6 status">,
    Register<"SAR_TOUCH_STATUS7", 0xf4, 32, [
      Field<"TOUCH_PAD7_DATA", 0, 22, Read, "The data of touch pad 7, depending on the setting of SENS_TOUCH_DATA_SEL.">,
      Field<"TOUCH_PAD7_DEBOUNCE", 29, 3, Read, "Touch pad 7 debounce value.">,
    ], "Touch pad 7 status">,
    Register<"SAR_TOUCH_STATUS8", 0xf8, 32, [
      Field<"TOUCH_PAD8_DATA", 0, 22, Read, "The data of touch pad 8, depending on the setting of SENS_TOUCH_DATA_SEL.">,
      Field<"TOUCH_PAD8_DEBOUNCE", 29, 3, Read, "Touch pad 8 debounce value.">,
    ], "Touch pad 8 status">,
    Register<"SAR_TOUCH_STATUS9", 0xfc, 32, [
      Field<"TOUCH_PAD9_DATA", 0, 22, Read, "The data of touch pad 9, depending on the setting of SENS_TOUCH_DATA_SEL.">,
      Field<"TOUCH_PAD9_DEBOUNCE", 29, 3, Read, "Touch pad 9 debounce value.">,
    ], "Touch pad 9 status">,
    Register<"SAR_TOUCH_STATUS10", 0x100, 32, [
      Field<"TOUCH_PAD10_DATA", 0, 22, Read, "The data of touch pad 10, depending on the setting of SENS_TOUCH_DATA_SEL.">,
      Field<"TOUCH_PAD10_DEBOUNCE", 29, 3, Read, "Touch pad 10 debounce value.">,
    ], "Touch pad 10 status">,
    Register<"SAR_TOUCH_STATUS11", 0x104, 32, [
      Field<"TOUCH_PAD11_DATA", 0, 22, Read, "The data of touch pad 11, depending on the setting of SENS_TOUCH_DATA_SEL.">,
      Field<"TOUCH_PAD11_DEBOUNCE", 29, 3, Read, "Touch pad 11 debounce value.">,
    ], "Touch pad 11 status">,
    Register<"SAR_TOUCH_STATUS12", 0x108, 32, [
      Field<"TOUCH_PAD12_DATA", 0, 22, Read, "The data of touch pad 12, depending on the setting of SENS_TOUCH_DATA_SEL.">,
      Field<"TOUCH_PAD12_DEBOUNCE", 29, 3, Read, "Touch pad 12 debounce value.">,
    ], "Touch pad 12 status">,
    Register<"SAR_TOUCH_STATUS13", 0x10c, 32, [
      Field<"TOUCH_PAD13_DATA", 0, 22, Read, "The data of touch pad 13, depending on the setting of SENS_TOUCH_DATA_SEL.">,
      Field<"TOUCH_PAD13_DEBOUNCE", 29, 3, Read, "Touch pad 13 debounce value.">,
    ], "Touch pad 13 status">,
    Register<"SAR_TOUCH_STATUS14", 0x110, 32, [
      Field<"TOUCH_PAD14_DATA", 0, 22, Read, "The data of touch pad 14, depending on the setting of SENS_TOUCH_DATA_SEL.">,
      Field<"TOUCH_PAD14_DEBOUNCE", 29, 3, Read, "Touch pad 14 debounce value.">,
    ], "Touch pad 14 status">,
    Register<"SAR_TOUCH_STATUS15", 0x114, 32, [
      Field<"TOUCH_SLP_DATA", 0, 22, Read, "The data of touch sleep pad, depending on the setting of SENS_TOUCH_DATA_SEL.">,
      Field<"TOUCH_SLP_DEBOUNCE", 29, 3, Read, "Touch sleep pad debouce value.">,
    ], "Touch sleep pad status">,
    Register<"SAR_TOUCH_STATUS16", 0x118, 32, [
      Field<"TOUCH_APPROACH_PAD2_CNT", 0, 8, Read, "Count status of proximity pad 2.">,
      Field<"TOUCH_APPROACH_PAD1_CNT", 8, 8, Read, "Count status of proximity pad 1.">,
      Field<"TOUCH_APPROACH_PAD0_CNT", 16, 8, Read, "Count status of proximity pad 0.">,
      Field<"TOUCH_SLP_APPROACH_CNT", 24, 8, Read, "Count status of sleep pad in proximity mode.">,
    ], "Touch approach count status">,
    Register<"SAR_DAC_CTRL1", 0x11c, 32, [
      Field<"SW_FSTEP", 0, 16, ReadWrite, "Frequency step for CW generator can be used to adjust the frequency.">,
      Field<"SW_TONE_EN", 16, 1, ReadWrite, "0: disable CW generator. 1: enable CW generator.">,
      Field<"DEBUG_BIT_SEL", 17, 5, ReadWrite>,
      Field<"DAC_DIG_FORCE", 22, 1, ReadWrite, "0: DAC1 and DAC2 do not use DMA. 1: DAC1 and DAC2 use DMA.">,
      Field<"DAC_CLK_FORCE_LOW", 23, 1, ReadWrite, "1: force PDAC_CLK to low">,
      Field<"DAC_CLK_FORCE_HIGH", 24, 1, ReadWrite, "1: force PDAC_CLK to high">,
      Field<"DAC_CLK_INV", 25, 1, ReadWrite, "1: invert PDAC_CLK.">,
      Field<"DAC_RESET", 26, 1, ReadWrite, "Reset DAC by software.">,
      Field<"DAC_CLKGATE_EN", 27, 1, ReadWrite, "DAC clock gate enable bit.">,
    ], "DAC control">,
    Register<"SAR_DAC_CTRL2", 0x120, 32, [
      Field<"DAC_DC1", 0, 8, ReadWrite, "DC offset for DAC1 CW generator.">,
      Field<"DAC_DC2", 8, 8, ReadWrite, "DC offset for DAC2 CW generator.">,
      Field<"DAC_SCALE1", 16, 2, ReadWrite, "DAC1 scaling. 00: no scale. 01: scale to 1/2. 10: scale to 1/4. 11: scale to 1/8.">,
      Field<"DAC_SCALE2", 18, 2, ReadWrite, "DAC2 scaling. 00: no scale. 01: scale to 1/2. 10: scale to 1/4. 11: scale to 1/8.">,
      Field<"DAC_INV1", 20, 2, ReadWrite, "Invert DAC1. 00: do not invert any bits. 01: invert all bits. 10: invert MSB. 11: invert all bits except MSB.">,
      Field<"DAC_INV2", 22, 2, ReadWrite, "Invert DAC2. 00: do not invert any bits. 01: invert all bits. 10: invert MSB. 11: invert all bits except MSB.">,
      Field<"DAC_CW_EN1", 24, 1, ReadWrite, "1: select CW generator as source for PDAC1_DAC. 0: select register RT- CIO_PDAC1_DAC as source for PDAC1_DAC.">,
      Field<"DAC_CW_EN2", 25, 1, ReadWrite, "1: select CW generator as source for PDAC2_DAC. 0: select register RT- CIO_PDAC2_DAC as source for PDAC2_DAC.">,
    ], "DAC output control">,
    Register<"SAR_COCPU_STATE", 0x124, 32, [
      Field<"COCPU_DBG_TRIGGER", 25, 1, Write, "Trigger ULP-RISCV debug registers">,
      Field<"COCPU_CLK_EN", 26, 1, Read, "Check ULP-RISCV whether clk on">,
      Field<"COCPU_RESET_N", 27, 1, Read, "Check ULP-RISCV whether in reset state">,
      Field<"COCPU_EOI", 28, 1, Read, "Check ULP-RISCV whether in interrupt state">,
      Field<"COCPU_TRAP", 29, 1, Read, "Check ULP-RISCV whether in trap state">,
      Field<"COCPU_EBREAK", 30, 1, Read, "Check ULP-RISCV whether in ebreak">,
    ], "ULP-RISCV status">,
    Register<"SAR_COCPU_INT_RAW", 0x128, 32, [
      Field<"COCPU_TOUCH_DONE_INT_RAW", 0, 1, Read, "TOUCH_DONE_INT interrupt raw bit">,
      Field<"COCPU_TOUCH_INACTIVE_INT_RAW", 1, 1, Read, "TOUCH_INACTIVE_INT interrupt raw bit">,
      Field<"COCPU_TOUCH_ACTIVE_INT_RAW", 2, 1, Read, "TOUCH_ACTIVE_INT interrupt raw bit">,
      Field<"COCPU_SARADC1_INT_RAW", 3, 1, Read, "SARADC1_DONE_INT interrupt raw bit">,
      Field<"COCPU_SARADC2_INT_RAW", 4, 1, Read, "SARADC2_DONE_INT interrupt raw bit">,
      Field<"COCPU_TSENS_INT_RAW", 5, 1, Read, "TSENS_DONE_INT interrupt raw bit">,
      Field<"COCPU_START_INT_RAW", 6, 1, Read, "RISCV_START_INT interrupt raw bit">,
      Field<"COCPU_SW_INT_RAW", 7, 1, Read, "SW_INT interrupt raw bit">,
      Field<"COCPU_SWD_INT_RAW", 8, 1, Read, "SWD_INT interrupt raw bit">,
    ], "Interrupt raw bit of ULP-RISCV">,
    Register<"SAR_COCPU_INT_ENA", 0x12c, 32, [
      Field<"COCPU_TOUCH_DONE_INT_ENA", 0, 1, ReadWrite, "TOUCH_DONE_INT interrupt enable bit">,
      Field<"COCPU_TOUCH_INACTIVE_INT_ENA", 1, 1, ReadWrite, "TOUCH_INACTIVE_INT interrupt enable bit">,
      Field<"COCPU_TOUCH_ACTIVE_INT_ENA", 2, 1, ReadWrite, "TOUCH_ACTIVE_INT interrupt enable bit">,
      Field<"COCPU_SARADC1_INT_ENA", 3, 1, ReadWrite, "SARADC1_DONE_INT interrupt enable bit">,
      Field<"COCPU_SARADC2_INT_ENA", 4, 1, ReadWrite, "SARADC2_DONE_INT interrupt enable bit">,
      Field<"COCPU_TSENS_INT_ENA", 5, 1, ReadWrite, "TSENS_DONE_INT interrupt enable bit">,
      Field<"COCPU_START_INT_ENA", 6, 1, ReadWrite, "RISCV_START_INT interrupt enable bit">,
      Field<"COCPU_SW_INT_ENA", 7, 1, ReadWrite, "SW_INT interrupt enable bit">,
      Field<"COCPU_SWD_INT_ENA", 8, 1, ReadWrite, "SWD_INT interrupt enable bit">,
    ], "Interrupt enable bit of ULP-RISCV">,
    Register<"SAR_COCPU_INT_ST", 0x130, 32, [
      Field<"COCPU_TOUCH_DONE_INT_ST", 0, 1, Read, "TOUCH_DONE_INT interrupt status bit">,
      Field<"COCPU_TOUCH_INACTIVE_INT_ST", 1, 1, Read, "TOUCH_INACTIVE_INT interrupt status bit">,
      Field<"COCPU_TOUCH_ACTIVE_INT_ST", 2, 1, Read, "TOUCH_ACTIVE_INT interrupt status bit">,
      Field<"COCPU_SARADC1_INT_ST", 3, 1, Read, "SARADC1_DONE_INT interrupt status bit">,
      Field<"COCPU_SARADC2_INT_ST", 4, 1, Read, "SARADC2_DONE_INT interrupt status bit">,
      Field<"COCPU_TSENS_INT_ST", 5, 1, Read, "TSENS_DONE_INT interrupt status bit">,
      Field<"COCPU_START_INT_ST", 6, 1, Read, "RISCV_START_INT interrupt status bit">,
      Field<"COCPU_SW_INT_ST", 7, 1, Read, "SW_INT interrupt status bit">,
      Field<"COCPU_SWD_INT_ST", 8, 1, Read, "SWD_INT interrupt status bit">,
    ], "Interrupt status bit of ULP-RISCV">,
    Register<"SAR_COCPU_INT_CLR", 0x134, 32, [
      Field<"COCPU_TOUCH_DONE_INT_CLR", 0, 1, Write, "TOUCH_DONE_INT interrupt clear bit">,
      Field<"COCPU_TOUCH_INACTIVE_INT_CLR", 1, 1, Write, "TOUCH_INACTIVE_INT interrupt clear bit">,
      Field<"COCPU_TOUCH_ACTIVE_INT_CLR", 2, 1, Write, "TOUCH_ACTIVE_INT interrupt clear bit">,
      Field<"COCPU_SARADC1_INT_CLR", 3, 1, Write, "SARADC1_DONE_INT interrupt clear bit">,
      Field<"COCPU_SARADC2_INT_CLR", 4, 1, Write, "SARADC2_DONE_INT interrupt clear bit">,
      Field<"COCPU_TSENS_INT_CLR", 5, 1, Write, "TSENS_DONE_INT interrupt clear bit">,
      Field<"COCPU_START_INT_CLR", 6, 1, Write, "RISCV_START_INT interrupt clear bit">,
      Field<"COCPU_SW_INT_CLR", 7, 1, Write, "SW_INT interrupt clear bit">,
      Field<"COCPU_SWD_INT_CLR", 8, 1, Write, "SWD_INT interrupt clear bit">,
    ], "Interrupt clear bit of ULP-RISCV">,
    Register<"SAR_COCPU_DEBUG", 0x138, 32, [
      Field<"COCPU_PC", 0, 13, Read, "ULP-RISCV Program counter">,
      Field<"COCPU_MEM_VLD", 13, 1, Read, "ULP-RISCV memory valid output">,
      Field<"COCPU_MEM_RDY", 14, 1, Read, "ULP-RISCV memory ready input">,
      Field<"COCPU_MEM_WEN", 15, 4, Read, "ULP-RISCV memory write enable output">,
      Field<"COCPU_MEM_ADDR", 19, 13, Read, "ULP-RISCV memory address output">,
    ], "ULP-RISCV debug register">,
    Register<"SAR_HALL_CTRL", 0x13c, 32, [
      Field<"XPD_HALL", 28, 1, ReadWrite, "Power on hall sensor and connect to VP and VN">,
      Field<"XPD_HALL_FORCE", 29, 1, ReadWrite, "1: XPD HALL is controlled by SW. 0: XPD HALL is controlled by FSM in ULP-coprocessor">,
      Field<"HALL_PHASE", 30, 1, ReadWrite, "Reverse phase of hall sensor">,
      Field<"HALL_PHASE_FORCE", 31, 1, ReadWrite, "1: HALL PHASE is controlled by SW 0: HALL PHASE is controlled by FSM in ULP-coprocessor">,
    ], "hall control">,
    Register<"SAR_NOUSE", 0x140, 32, [
      Field<"SAR_NOUSE", 0, 32, ReadWrite, "sar nouse">,
    ], "sar nouse">,
    Register<"SAR_IO_MUX_CONF", 0x144, 32, [
      Field<"IOMUX_RESET", 30, 1, ReadWrite, "Reset IO MUX by software">,
      Field<"IOMUX_CLK_GATE_EN", 31, 1, ReadWrite, "IO MUX clock gate enable bit">,
    ], "Configure and reset IO MUX">,
    Register<"SARDATE", 0x148, 32, [
      Field<"SAR_DATE", 0, 28, ReadWrite, "Version Control Register">,
    ], "Version Control Register">,
  ];
}

class SENSInstance<string Name, int Base> : PeripheralInstance<Name, Base, SENSPeripheral>;
def SENS : SENSInstance<"SENS", 0x3f408800>;

#endif // _PERIPHERALS_SENS_TD
