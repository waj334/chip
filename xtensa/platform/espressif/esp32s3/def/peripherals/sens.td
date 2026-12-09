#ifndef _PERIPHERALS_SENS_TD
#define _PERIPHERALS_SENS_TD

include "base.td"

def SENSPeripheral : PeripheralType<"SENS", "SENS Peripheral"> {
  let accessWidth = 32;
  let registers = [
    Register<"SAR_READER1_CTRL", 0x0, 32, [
      Field<"SAR_SAR1_CLK_DIV", 0, 8, ReadWrite, "clock divider">,
      Field<"SAR_SAR1_CLK_GATED", 18, 1, ReadWrite, "no public">,
      Field<"SAR_SAR1_SAMPLE_NUM", 19, 8, ReadWrite, "no public">,
      Field<"SAR_SAR1_DATA_INV", 28, 1, ReadWrite, "Invert SAR ADC1 data">,
      Field<"SAR_SAR1_INT_EN", 29, 1, ReadWrite, "enable saradc1 to send out interrupt">,
    ], "configure saradc1 reader">,
    Register<"SAR_READER1_STATUS", 0x4, 32, [
      Field<"SAR_SAR1_READER_STATUS", 0, 32, Read, "get saradc1 reader controller status">,
    ], "get saradc1 reader controller status">,
    Register<"SAR_MEAS1_CTRL1", 0x8, 32, [
      Field<"FORCE_XPD_AMP", 24, 2, ReadWrite, "no public">,
      Field<"AMP_RST_FB_FORCE", 26, 2, ReadWrite, "no public">,
      Field<"AMP_SHORT_REF_FORCE", 28, 2, ReadWrite, "no public">,
      Field<"AMP_SHORT_REF_GND_FORCE", 30, 2, ReadWrite, "no public">,
    ], "no public">,
    Register<"SAR_MEAS1_CTRL2", 0xc, 32, [
      Field<"MEAS1_DATA_SAR", 0, 16, Read, "SAR ADC1 data">,
      Field<"MEAS1_DONE_SAR", 16, 1, Read, "SAR ADC1 conversion done indication">,
      Field<"MEAS1_START_SAR", 17, 1, ReadWrite, "SAR ADC1 controller (in RTC) starts conversion">,
      Field<"MEAS1_START_FORCE", 18, 1, ReadWrite, "1: SAR ADC1 controller (in RTC) is started by SW">,
      Field<"SAR1_EN_PAD", 19, 12, ReadWrite, "SAR ADC1 pad enable bitmap">,
      Field<"SAR1_EN_PAD_FORCE", 31, 1, ReadWrite, "1: SAR ADC1 pad enable bitmap is controlled by SW">,
    ], "configure saradc1 controller">,
    Register<"SAR_MEAS1_MUX", 0x10, 32, [
      Field<"SAR1_DIG_FORCE", 31, 1, ReadWrite, "1: SAR ADC1 controlled by DIG ADC1 CTRL">,
    ], "configure saradc1 controller">,
    Register<"SAR_ATTEN1", 0x14, 32, [
      Field<"SAR1_ATTEN", 0, 32, ReadWrite, "2-bit attenuation for each pad">,
    ], "configure saradc1 controller">,
    Register<"SAR_AMP_CTRL1", 0x18, 32, [
      Field<"SAR_AMP_WAIT1", 0, 16, ReadWrite, "no public">,
      Field<"SAR_AMP_WAIT2", 16, 16, ReadWrite, "no public">,
    ], "no public">,
    Register<"SAR_AMP_CTRL2", 0x1c, 32, [
      Field<"SAR_SAR1_DAC_XPD_FSM_IDLE", 0, 1, ReadWrite, "no public">,
      Field<"SAR_XPD_SAR_AMP_FSM_IDLE", 1, 1, ReadWrite, "no public">,
      Field<"SAR_AMP_RST_FB_FSM_IDLE", 2, 1, ReadWrite, "no public">,
      Field<"SAR_AMP_SHORT_REF_FSM_IDLE", 3, 1, ReadWrite, "no public">,
      Field<"SAR_AMP_SHORT_REF_GND_FSM_IDLE", 4, 1, ReadWrite, "no public">,
      Field<"SAR_XPD_SAR_FSM_IDLE", 5, 1, ReadWrite, "no public">,
      Field<"SAR_RSTB_FSM_IDLE", 6, 1, ReadWrite, "no public">,
      Field<"SAR_AMP_WAIT3", 16, 16, ReadWrite, "no public">,
    ], "no public">,
    Register<"SAR_AMP_CTRL3", 0x20, 32, [
      Field<"SAR1_DAC_XPD_FSM", 0, 4, ReadWrite, "no public">,
      Field<"XPD_SAR_AMP_FSM", 4, 4, ReadWrite, "no public">,
      Field<"AMP_RST_FB_FSM", 8, 4, ReadWrite, "no public">,
      Field<"AMP_SHORT_REF_FSM", 12, 4, ReadWrite, "no public">,
      Field<"AMP_SHORT_REF_GND_FSM", 16, 4, ReadWrite, "no public">,
      Field<"XPD_SAR_FSM", 20, 4, ReadWrite, "no public">,
      Field<"RSTB_FSM", 24, 4, ReadWrite, "no public">,
    ], "no public">,
    Register<"SAR_READER2_CTRL", 0x24, 32, [
      Field<"SAR_SAR2_CLK_DIV", 0, 8, ReadWrite, "clock divider">,
      Field<"SAR_SAR2_WAIT_ARB_CYCLE", 16, 2, ReadWrite, "wait arbit stable after sar_done">,
      Field<"SAR_SAR2_CLK_GATED", 18, 1, ReadWrite, "******* Description ***********">,
      Field<"SAR_SAR2_SAMPLE_NUM", 19, 8, ReadWrite, "******* Description ***********">,
      Field<"SAR_SAR2_DATA_INV", 29, 1, ReadWrite, "Invert SAR ADC2 data">,
      Field<"SAR_SAR2_INT_EN", 30, 1, ReadWrite, "enable saradc2 to send out interrupt">,
    ], "configure saradc2 reader">,
    Register<"SAR_READER2_STATUS", 0x28, 32, [
      Field<"SAR_SAR2_READER_STATUS", 0, 32, Read, "get saradc1 reader controller status">,
    ], "get saradc1 reader controller status">,
    Register<"SAR_MEAS2_CTRL1", 0x2c, 32, [
      Field<"SAR_SAR2_CNTL_STATE", 0, 3, Read, "saradc2_cntl_fsm">,
      Field<"SAR_SAR2_PWDET_CAL_EN", 3, 1, ReadWrite, "rtc control pwdet enable">,
      Field<"SAR_SAR2_PKDET_CAL_EN", 4, 1, ReadWrite, "rtc control pkdet enable">,
      Field<"SAR_SAR2_EN_TEST", 5, 1, ReadWrite, "SAR2_EN_TEST">,
      Field<"SAR_SAR2_RSTB_FORCE", 6, 2, ReadWrite, "no public">,
      Field<"SAR_SAR2_STANDBY_WAIT", 8, 8, ReadWrite, "no public">,
      Field<"SAR_SAR2_RSTB_WAIT", 16, 8, ReadWrite, "no public">,
      Field<"SAR_SAR2_XPD_WAIT", 24, 8, ReadWrite, "no public">,
    ], "configure saradc2 controller">,
    Register<"SAR_MEAS2_CTRL2", 0x30, 32, [
      Field<"MEAS2_DATA_SAR", 0, 16, Read, "SAR ADC2 data">,
      Field<"MEAS2_DONE_SAR", 16, 1, Read, "SAR ADC2 conversion done indication">,
      Field<"MEAS2_START_SAR", 17, 1, ReadWrite, "SAR ADC2 controller (in RTC) starts conversion">,
      Field<"MEAS2_START_FORCE", 18, 1, ReadWrite, "1: SAR ADC2 controller (in RTC) is started by SW">,
      Field<"SAR2_EN_PAD", 19, 12, ReadWrite, "SAR ADC2 pad enable bitmap">,
      Field<"SAR2_EN_PAD_FORCE", 31, 1, ReadWrite, "1: SAR ADC2 pad enable bitmap is controlled by SW">,
    ], "configure saradc2 controller">,
    Register<"SAR_MEAS2_MUX", 0x34, 32, [
      Field<"SAR2_PWDET_CCT", 28, 3, ReadWrite, "SAR2_PWDET_CCT">,
      Field<"SAR2_RTC_FORCE", 31, 1, ReadWrite, "in sleep, force to use rtc to control ADC">,
    ], "configure saradc2 controller">,
    Register<"SAR_ATTEN2", 0x38, 32, [
      Field<"SAR2_ATTEN", 0, 32, ReadWrite, "2-bit attenuation for each pad">,
    ], "configure saradc2 controller">,
    Register<"SAR_POWER_XPD_SAR", 0x3c, 32, [
      Field<"FORCE_XPD_SAR", 29, 2, ReadWrite, "force power on/off saradc">,
      Field<"SARCLK_EN", 31, 1, ReadWrite, "no public">,
    ], "configure power of saradc">,
    Register<"SAR_SLAVE_ADDR1", 0x40, 32, [
      Field<"SAR_I2C_SLAVE_ADDR1", 0, 11, ReadWrite, "configure i2c slave address1">,
      Field<"SAR_I2C_SLAVE_ADDR0", 11, 11, ReadWrite, "configure i2c slave address0">,
      Field<"SAR_SARADC_MEAS_STATUS", 22, 8, Read, "no public">,
    ], "configure i2c slave address">,
    Register<"SAR_SLAVE_ADDR2", 0x44, 32, [
      Field<"SAR_I2C_SLAVE_ADDR3", 0, 11, ReadWrite, "configure i2c slave address3">,
      Field<"SAR_I2C_SLAVE_ADDR2", 11, 11, ReadWrite, "configure i2c slave address2">,
    ], "configure i2c slave address">,
    Register<"SAR_SLAVE_ADDR3", 0x48, 32, [
      Field<"SAR_I2C_SLAVE_ADDR5", 0, 11, ReadWrite, "configure i2c slave address5">,
      Field<"SAR_I2C_SLAVE_ADDR4", 11, 11, ReadWrite, "configure i2c slave address4">,
    ], "configure i2c slave address">,
    Register<"SAR_SLAVE_ADDR4", 0x4c, 32, [
      Field<"SAR_I2C_SLAVE_ADDR7", 0, 11, ReadWrite, "configure i2c slave address7">,
      Field<"SAR_I2C_SLAVE_ADDR6", 11, 11, ReadWrite, "configure i2c slave address6">,
    ], "configure i2c slave address">,
    Register<"SAR_TSENS_CTRL", 0x50, 32, [
      Field<"SAR_TSENS_OUT", 0, 8, Read, "temperature sensor data out">,
      Field<"SAR_TSENS_READY", 8, 1, Read, "indicate temperature sensor out ready">,
      Field<"SAR_TSENS_INT_EN", 12, 1, ReadWrite, "enable temperature sensor to send out interrupt">,
      Field<"SAR_TSENS_IN_INV", 13, 1, ReadWrite, "invert temperature sensor data">,
      Field<"SAR_TSENS_CLK_DIV", 14, 8, ReadWrite, "temperature sensor clock divider">,
      Field<"SAR_TSENS_POWER_UP", 22, 1, ReadWrite, "temperature sensor power up">,
      Field<"SAR_TSENS_POWER_UP_FORCE", 23, 1, ReadWrite, "1: dump out & power up controlled by SW 0: by FSM">,
      Field<"SAR_TSENS_DUMP_OUT", 24, 1, ReadWrite, "temperature sensor dump out only active when reg_tsens_power_up_force = 1">,
    ], "configure tsens controller">,
    Register<"SAR_TSENS_CTRL2", 0x54, 32, [
      Field<"SAR_TSENS_XPD_WAIT", 0, 12, ReadWrite, "no public">,
      Field<"SAR_TSENS_XPD_FORCE", 12, 2, ReadWrite, "no public">,
      Field<"SAR_TSENS_CLK_INV", 14, 1, ReadWrite, "no public">,
    ], "configure tsens controller">,
    Register<"SAR_I2C_CTRL", 0x58, 32, [
      Field<"SAR_I2C_CTRL", 0, 28, ReadWrite, "I2C control data only active when reg_sar_i2c_start_force = 1">,
      Field<"SAR_I2C_START", 28, 1, ReadWrite, "start I2C only active when reg_sar_i2c_start_force = 1">,
      Field<"SAR_I2C_START_FORCE", 29, 1, ReadWrite, "1: I2C started by SW 0: I2C started by FSM">,
    ], "configure rtc i2c controller by sw">,
    Register<"SAR_TOUCH_CONF", 0x5c, 32, [
      Field<"SAR_TOUCH_OUTEN", 0, 15, ReadWrite, "touch controller output enable">,
      Field<"SAR_TOUCH_STATUS_CLR", 15, 1, Write, "clear all touch active status">,
      Field<"SAR_TOUCH_DATA_SEL", 16, 2, ReadWrite, "3: smooth data 2: baseline 1,0: raw_data">,
      Field<"SAR_TOUCH_DENOISE_END", 18, 1, Read, "touch_denoise_done">,
      Field<"SAR_TOUCH_UNIT_END", 19, 1, Read, "touch_unit_done">,
      Field<"SAR_TOUCH_APPROACH_PAD2", 20, 4, ReadWrite, "indicate which pad is approach pad2">,
      Field<"SAR_TOUCH_APPROACH_PAD1", 24, 4, ReadWrite, "indicate which pad is approach pad1">,
      Field<"SAR_TOUCH_APPROACH_PAD0", 28, 4, ReadWrite, "indicate which pad is approach pad0">,
    ], "configure touch controller">,
    Register<"SAR_TOUCH_DENOISE", 0x60, 32, [
      Field<"DATA", 0, 22, Read, "configure touch controller">,
    ], "configure touch controller">,
    Register<"SAR_TOUCH_THRES1", 0x64, 32, [
      Field<"SAR_TOUCH_OUT_TH1", 0, 22, ReadWrite, "Finger threshold for touch pad 1">,
    ], "configure touch thres of touch pad">,
    Register<"SAR_TOUCH_THRES2", 0x68, 32, [
      Field<"SAR_TOUCH_OUT_TH2", 0, 22, ReadWrite, "Finger threshold for touch pad 2">,
    ], "configure touch thres of touch pad">,
    Register<"SAR_TOUCH_THRES3", 0x6c, 32, [
      Field<"SAR_TOUCH_OUT_TH3", 0, 22, ReadWrite, "Finger threshold for touch pad 3">,
    ], "configure touch thres of touch pad">,
    Register<"SAR_TOUCH_THRES4", 0x70, 32, [
      Field<"SAR_TOUCH_OUT_TH4", 0, 22, ReadWrite, "Finger threshold for touch pad 4">,
    ], "configure touch thres of touch pad">,
    Register<"SAR_TOUCH_THRES5", 0x74, 32, [
      Field<"SAR_TOUCH_OUT_TH5", 0, 22, ReadWrite, "Finger threshold for touch pad 5">,
    ], "configure touch thres of touch pad">,
    Register<"SAR_TOUCH_THRES6", 0x78, 32, [
      Field<"SAR_TOUCH_OUT_TH6", 0, 22, ReadWrite, "Finger threshold for touch pad 6">,
    ], "configure touch thres of touch pad">,
    Register<"SAR_TOUCH_THRES7", 0x7c, 32, [
      Field<"SAR_TOUCH_OUT_TH7", 0, 22, ReadWrite, "Finger threshold for touch pad 7">,
    ], "configure touch thres of touch pad">,
    Register<"SAR_TOUCH_THRES8", 0x80, 32, [
      Field<"SAR_TOUCH_OUT_TH8", 0, 22, ReadWrite, "Finger threshold for touch pad 8">,
    ], "configure touch thres of touch pad">,
    Register<"SAR_TOUCH_THRES9", 0x84, 32, [
      Field<"SAR_TOUCH_OUT_TH9", 0, 22, ReadWrite, "Finger threshold for touch pad 9">,
    ], "configure touch thres of touch pad">,
    Register<"SAR_TOUCH_THRES10", 0x88, 32, [
      Field<"SAR_TOUCH_OUT_TH10", 0, 22, ReadWrite, "Finger threshold for touch pad 10">,
    ], "configure touch thres of touch pad">,
    Register<"SAR_TOUCH_THRES11", 0x8c, 32, [
      Field<"SAR_TOUCH_OUT_TH11", 0, 22, ReadWrite, "Finger threshold for touch pad 11">,
    ], "configure touch thres of touch pad">,
    Register<"SAR_TOUCH_THRES12", 0x90, 32, [
      Field<"SAR_TOUCH_OUT_TH12", 0, 22, ReadWrite, "Finger threshold for touch pad 12">,
    ], "configure touch thres of touch pad">,
    Register<"SAR_TOUCH_THRES13", 0x94, 32, [
      Field<"SAR_TOUCH_OUT_TH13", 0, 22, ReadWrite, "Finger threshold for touch pad 13">,
    ], "configure touch thres of touch pad">,
    Register<"SAR_TOUCH_THRES14", 0x98, 32, [
      Field<"SAR_TOUCH_OUT_TH14", 0, 22, ReadWrite, "Finger threshold for touch pad 14">,
    ], "configure touch thres of touch pad">,
    Register<"SAR_TOUCH_CHN_ST", 0x9c, 32, [
      Field<"SAR_TOUCH_PAD_ACTIVE", 0, 15, Read, "touch active status">,
      Field<"SAR_TOUCH_CHANNEL_CLR", 15, 15, Write, "Clear touch channel">,
      Field<"SAR_TOUCH_MEAS_DONE", 31, 1, Read, "get touch meas done">,
    ], "Get touch channel status">,
    Register<"SAR_TOUCH_STATUS0", 0xa0, 32, [
      Field<"SAR_TOUCH_SCAN_CURR", 22, 4, Read, "current sample channel">,
    ], "get touch scan status">,
    Register<"SAR_TOUCH_STATUS1", 0xa4, 32, [
      Field<"SAR_TOUCH_PAD1_DATA", 0, 22, Read, "touch data debounce of touch pad 1">,
      Field<"SAR_TOUCH_PAD1_DEBOUNCE", 29, 3, Read, "touch current debounce of touch pad 1">,
    ], "touch channel status of touch pad 1">,
    Register<"SAR_TOUCH_STATUS2", 0xa8, 32, [
      Field<"SAR_TOUCH_PAD2_DATA", 0, 22, Read, "touch data debounce of touch pad 2">,
      Field<"SAR_TOUCH_PAD2_DEBOUNCE", 29, 3, Read, "touch current debounce of touch pad 2">,
    ], "touch channel status of touch pad 2">,
    Register<"SAR_TOUCH_STATUS3", 0xac, 32, [
      Field<"SAR_TOUCH_PAD3_DATA", 0, 22, Read, "touch data debounce of touch pad 3">,
      Field<"SAR_TOUCH_PAD3_DEBOUNCE", 29, 3, Read, "touch current debounce of touch pad 3">,
    ], "touch channel status of touch pad 3">,
    Register<"SAR_TOUCH_STATUS4", 0xb0, 32, [
      Field<"SAR_TOUCH_PAD4_DATA", 0, 22, Read, "touch data debounce of touch pad 4">,
      Field<"SAR_TOUCH_PAD4_DEBOUNCE", 29, 3, Read, "touch current debounce of touch pad 4">,
    ], "touch channel status of touch pad 4">,
    Register<"SAR_TOUCH_STATUS5", 0xb4, 32, [
      Field<"SAR_TOUCH_PAD5_DATA", 0, 22, Read, "touch data debounce of touch pad 5">,
      Field<"SAR_TOUCH_PAD5_DEBOUNCE", 29, 3, Read, "touch current debounce of touch pad 5">,
    ], "touch channel status of touch pad 5">,
    Register<"SAR_TOUCH_STATUS6", 0xb8, 32, [
      Field<"SAR_TOUCH_PAD6_DATA", 0, 22, Read, "touch data debounce of touch pad 6">,
      Field<"SAR_TOUCH_PAD6_DEBOUNCE", 29, 3, Read, "touch current debounce of touch pad 6">,
    ], "touch channel status of touch pad 6">,
    Register<"SAR_TOUCH_STATUS7", 0xbc, 32, [
      Field<"SAR_TOUCH_PAD7_DATA", 0, 22, Read, "touch data debounce of touch pad 7">,
      Field<"SAR_TOUCH_PAD7_DEBOUNCE", 29, 3, Read, "touch current debounce of touch pad 7">,
    ], "touch channel status of touch pad 7">,
    Register<"SAR_TOUCH_STATUS8", 0xc0, 32, [
      Field<"SAR_TOUCH_PAD8_DATA", 0, 22, Read, "touch data debounce of touch pad 8">,
      Field<"SAR_TOUCH_PAD8_DEBOUNCE", 29, 3, Read, "touch current debounce of touch pad 8">,
    ], "touch channel status of touch pad 8">,
    Register<"SAR_TOUCH_STATUS9", 0xc4, 32, [
      Field<"SAR_TOUCH_PAD9_DATA", 0, 22, Read, "touch data debounce of touch pad 9">,
      Field<"SAR_TOUCH_PAD9_DEBOUNCE", 29, 3, Read, "touch current debounce of touch pad 9">,
    ], "touch channel status of touch pad 9">,
    Register<"SAR_TOUCH_STATUS10", 0xc8, 32, [
      Field<"SAR_TOUCH_PAD10_DATA", 0, 22, Read, "touch data debounce of touch pad 10">,
      Field<"SAR_TOUCH_PAD10_DEBOUNCE", 29, 3, Read, "touch current debounce of touch pad 10">,
    ], "touch channel status of touch pad 10">,
    Register<"SAR_TOUCH_STATUS11", 0xcc, 32, [
      Field<"SAR_TOUCH_PAD11_DATA", 0, 22, Read, "touch data debounce of touch pad 11">,
      Field<"SAR_TOUCH_PAD11_DEBOUNCE", 29, 3, Read, "touch current debounce of touch pad 11">,
    ], "touch channel status of touch pad 11">,
    Register<"SAR_TOUCH_STATUS12", 0xd0, 32, [
      Field<"SAR_TOUCH_PAD12_DATA", 0, 22, Read, "touch data debounce of touch pad 12">,
      Field<"SAR_TOUCH_PAD12_DEBOUNCE", 29, 3, Read, "touch current debounce of touch pad 12">,
    ], "touch channel status of touch pad 12">,
    Register<"SAR_TOUCH_STATUS13", 0xd4, 32, [
      Field<"SAR_TOUCH_PAD13_DATA", 0, 22, Read, "touch data debounce of touch pad 13">,
      Field<"SAR_TOUCH_PAD13_DEBOUNCE", 29, 3, Read, "touch current debounce of touch pad 13">,
    ], "touch channel status of touch pad 13">,
    Register<"SAR_TOUCH_STATUS14", 0xd8, 32, [
      Field<"SAR_TOUCH_PAD14_DATA", 0, 22, Read, "touch data debounce of touch pad 14">,
      Field<"SAR_TOUCH_PAD14_DEBOUNCE", 29, 3, Read, "touch current debounce of touch pad 14">,
    ], "touch channel status of touch pad 14">,
    Register<"SAR_TOUCH_STATUS15", 0xdc, 32, [
      Field<"SAR_TOUCH_SLP_DATA", 0, 22, Read, "touch data debounce of sleep pad">,
      Field<"SAR_TOUCH_SLP_DEBOUNCE", 29, 3, Read, "touch current debounce of sleep pad">,
    ], "touch channel status of sleep pad">,
    Register<"SAR_TOUCH_STATUS16", 0xe0, 32, [
      Field<"SAR_TOUCH_APPROACH_PAD2_CNT", 0, 8, Read, "touch current approach count of approach pad2">,
      Field<"SAR_TOUCH_APPROACH_PAD1_CNT", 8, 8, Read, "touch current approach count of approach pad1">,
      Field<"SAR_TOUCH_APPROACH_PAD0_CNT", 16, 8, Read, "touch current approach count of approach pad0">,
      Field<"SAR_TOUCH_SLP_APPROACH_CNT", 24, 8, Read, "touch current approach count of slp pad">,
    ], "touch channel status of approach mode">,
    Register<"SAR_COCPU_STATE", 0xe4, 32, [
      Field<"SAR_COCPU_DBG_TRIGGER", 25, 1, Write, "trigger cocpu debug registers">,
      Field<"SAR_COCPU_CLK_EN_ST", 26, 1, Read, "check cocpu whether clk on">,
      Field<"SAR_COCPU_RESET_N", 27, 1, Read, "check cocpu whether in reset state">,
      Field<"SAR_COCPU_EOI", 28, 1, Read, "check cocpu whether in interrupt state">,
      Field<"SAR_COCPU_TRAP", 29, 1, Read, "check cocpu whether in trap state">,
      Field<"SAR_COCPU_EBREAK", 30, 1, Read, "check cocpu whether in ebreak">,
    ], "get cocpu status">,
    Register<"SAR_COCPU_INT_RAW", 0xe8, 32, [
      Field<"SAR_COCPU_TOUCH_DONE_INT_RAW", 0, 1, Read, "int from touch done">,
      Field<"SAR_COCPU_TOUCH_INACTIVE_INT_RAW", 1, 1, Read, "int from touch inactive">,
      Field<"SAR_COCPU_TOUCH_ACTIVE_INT_RAW", 2, 1, Read, "int from touch active">,
      Field<"SAR_COCPU_SARADC1_INT_RAW", 3, 1, Read, "int from saradc1">,
      Field<"SAR_COCPU_SARADC2_INT_RAW", 4, 1, Read, "int from saradc2">,
      Field<"SAR_COCPU_TSENS_INT_RAW", 5, 1, Read, "int from tsens">,
      Field<"SAR_COCPU_START_INT_RAW", 6, 1, Read, "int from start">,
      Field<"SAR_COCPU_SW_INT_RAW", 7, 1, Read, "int from software">,
      Field<"SAR_COCPU_SWD_INT_RAW", 8, 1, Read, "int from super watch dog">,
      Field<"SAR_COCPU_TOUCH_TIMEOUT_INT_RAW", 9, 1, Read, "int from timeout done">,
      Field<"SAR_COCPU_TOUCH_APPROACH_LOOP_DONE_INT_RAW", 10, 1, Read, "int from approach loop done">,
      Field<"SAR_COCPU_TOUCH_SCAN_DONE_INT_RAW", 11, 1, Read, "int from touch scan done">,
    ], "the interrupt raw of ulp">,
    Register<"SAR_COCPU_INT_ENA", 0xec, 32, [
      Field<"SAR_COCPU_TOUCH_DONE_INT_ENA", 0, 1, ReadWrite, "int enable of touch done">,
      Field<"SAR_COCPU_TOUCH_INACTIVE_INT_ENA", 1, 1, ReadWrite, "int enable of from touch inactive">,
      Field<"SAR_COCPU_TOUCH_ACTIVE_INT_ENA", 2, 1, ReadWrite, "int enable of touch active">,
      Field<"SAR_COCPU_SARADC1_INT_ENA", 3, 1, ReadWrite, "int enable of from saradc1">,
      Field<"SAR_COCPU_SARADC2_INT_ENA", 4, 1, ReadWrite, "int enable of from saradc2">,
      Field<"SAR_COCPU_TSENS_INT_ENA", 5, 1, ReadWrite, "int enable of tsens">,
      Field<"SAR_COCPU_START_INT_ENA", 6, 1, ReadWrite, "int enable of start">,
      Field<"SAR_COCPU_SW_INT_ENA", 7, 1, ReadWrite, "int enable of software">,
      Field<"SAR_COCPU_SWD_INT_ENA", 8, 1, ReadWrite, "int enable of super watch dog">,
      Field<"SAR_COCPU_TOUCH_TIMEOUT_INT_ENA", 9, 1, ReadWrite, "int enable of timeout done">,
      Field<"SAR_COCPU_TOUCH_APPROACH_LOOP_DONE_INT_ENA", 10, 1, ReadWrite, "int enable of approach loop done">,
      Field<"SAR_COCPU_TOUCH_SCAN_DONE_INT_ENA", 11, 1, ReadWrite, "int enable of touch scan done">,
    ], "the interrupt enable of ulp">,
    Register<"SAR_COCPU_INT_ST", 0xf0, 32, [
      Field<"SAR_COCPU_TOUCH_DONE_INT_ST", 0, 1, Read, "int state of touch done">,
      Field<"SAR_COCPU_TOUCH_INACTIVE_INT_ST", 1, 1, Read, "int state of from touch inactive">,
      Field<"SAR_COCPU_TOUCH_ACTIVE_INT_ST", 2, 1, Read, "int state of touch active">,
      Field<"SAR_COCPU_SARADC1_INT_ST", 3, 1, Read, "int state of from saradc1">,
      Field<"SAR_COCPU_SARADC2_INT_ST", 4, 1, Read, "int state of from saradc2">,
      Field<"SAR_COCPU_TSENS_INT_ST", 5, 1, Read, "int state of tsens">,
      Field<"SAR_COCPU_START_INT_ST", 6, 1, Read, "int state of start">,
      Field<"SAR_COCPU_SW_INT_ST", 7, 1, Read, "int state of software">,
      Field<"SAR_COCPU_SWD_INT_ST", 8, 1, Read, "int state of super watch dog">,
      Field<"SAR_COCPU_TOUCH_TIMEOUT_INT_ST", 9, 1, Read, "int state of timeout done">,
      Field<"SAR_COCPU_TOUCH_APPROACH_LOOP_DONE_INT_ST", 10, 1, Read, "int state of approach loop done">,
      Field<"SAR_COCPU_TOUCH_SCAN_DONE_INT_ST", 11, 1, Read, "int state of touch scan done">,
    ], "the interrupt state of ulp">,
    Register<"SAR_COCPU_INT_CLR", 0xf4, 32, [
      Field<"SAR_COCPU_TOUCH_DONE_INT_CLR", 0, 1, Write, "int clear of touch done">,
      Field<"SAR_COCPU_TOUCH_INACTIVE_INT_CLR", 1, 1, Write, "int clear of from touch inactive">,
      Field<"SAR_COCPU_TOUCH_ACTIVE_INT_CLR", 2, 1, Write, "int clear of touch active">,
      Field<"SAR_COCPU_SARADC1_INT_CLR", 3, 1, Write, "int clear of from saradc1">,
      Field<"SAR_COCPU_SARADC2_INT_CLR", 4, 1, Write, "int clear of from saradc2">,
      Field<"SAR_COCPU_TSENS_INT_CLR", 5, 1, Write, "int clear of tsens">,
      Field<"SAR_COCPU_START_INT_CLR", 6, 1, Write, "int clear of start">,
      Field<"SAR_COCPU_SW_INT_CLR", 7, 1, Write, "int clear of software">,
      Field<"SAR_COCPU_SWD_INT_CLR", 8, 1, Write, "int clear of super watch dog">,
      Field<"SAR_COCPU_TOUCH_TIMEOUT_INT_CLR", 9, 1, Write, "int clear of timeout done">,
      Field<"SAR_COCPU_TOUCH_APPROACH_LOOP_DONE_INT_CLR", 10, 1, Write, "int clear of approach loop done">,
      Field<"SAR_COCPU_TOUCH_SCAN_DONE_INT_CLR", 11, 1, Write, "int clear of touch scan done">,
    ], "the interrupt clear of ulp">,
    Register<"SAR_COCPU_DEBUG", 0xf8, 32, [
      Field<"SAR_COCPU_PC", 0, 13, Read, "cocpu Program counter">,
      Field<"SAR_COCPU_MEM_VLD", 13, 1, Read, "cocpu mem valid output">,
      Field<"SAR_COCPU_MEM_RDY", 14, 1, Read, "cocpu mem ready input">,
      Field<"SAR_COCPU_MEM_WEN", 15, 4, Read, "cocpu mem write enable output">,
      Field<"SAR_COCPU_MEM_ADDR", 19, 13, Read, "cocpu mem address output">,
    ], "Ulp-riscv debug signal">,
    Register<"SAR_HALL_CTRL", 0xfc, 32, [
      Field<"XPD_HALL", 28, 1, ReadWrite, "Power on hall sensor and connect to VP and VN">,
      Field<"XPD_HALL_FORCE", 29, 1, ReadWrite, "1: XPD HALL is controlled by SW. 0: XPD HALL is controlled by FSM in ULP-coprocessor">,
      Field<"HALL_PHASE", 30, 1, ReadWrite, "Reverse phase of hall sensor">,
      Field<"HALL_PHASE_FORCE", 31, 1, ReadWrite, "1: HALL PHASE is controlled by SW 0: HALL PHASE is controlled by FSM in ULP-coprocessor">,
    ], "no public">,
    Register<"SAR_NOUSE", 0x100, 32, [
      Field<"SAR_NOUSE", 0, 32, ReadWrite, "no public">,
    ], "no public">,
    Register<"SAR_PERI_CLK_GATE_CONF", 0x104, 32, [
      Field<"RTC_I2C_CLK_EN", 27, 1, ReadWrite, "enable rtc i2c clock">,
      Field<"TSENS_CLK_EN", 29, 1, ReadWrite, "enable tsens clock">,
      Field<"SARADC_CLK_EN", 30, 1, ReadWrite, "enbale saradc clock">,
      Field<"IOMUX_CLK_EN", 31, 1, ReadWrite, "enable io_mux clock">,
    ], "the peri clock gate of rtc peri">,
    Register<"SAR_PERI_RESET_CONF", 0x108, 32, [
      Field<"SAR_COCPU_RESET", 25, 1, ReadWrite, "enable ulp-riscv reset">,
      Field<"SAR_RTC_I2C_RESET", 27, 1, ReadWrite, "Reserved.">,
      Field<"SAR_TSENS_RESET", 29, 1, ReadWrite, "enbale saradc reset">,
      Field<"SAR_SARADC_RESET", 30, 1, ReadWrite, "enable io_mux reset">,
    ], "the peri reset of rtc peri">,
    Register<"SAR_COCPU_INT_ENA_W1TS", 0x10c, 32, [
      Field<"SAR_COCPU_TOUCH_DONE_INT_ENA_W1TS", 0, 1, Write, "int enable of touch done">,
      Field<"SAR_COCPU_TOUCH_INACTIVE_INT_ENA_W1TS", 1, 1, Write, "int enable of from touch inactive">,
      Field<"SAR_COCPU_TOUCH_ACTIVE_INT_ENA_W1TS", 2, 1, Write, "int enable of touch active">,
      Field<"SAR_COCPU_SARADC1_INT_ENA_W1TS", 3, 1, Write, "int enable of from saradc1">,
      Field<"SAR_COCPU_SARADC2_INT_ENA_W1TS", 4, 1, Write, "int enable of from saradc2">,
      Field<"SAR_COCPU_TSENS_INT_ENA_W1TS", 5, 1, Write, "int enable of tsens">,
      Field<"SAR_COCPU_START_INT_ENA_W1TS", 6, 1, Write, "int enable of start">,
      Field<"SAR_COCPU_SW_INT_ENA_W1TS", 7, 1, Write, "int enable of software">,
      Field<"SAR_COCPU_SWD_INT_ENA_W1TS", 8, 1, Write, "int enable of super watch dog">,
      Field<"SAR_COCPU_TOUCH_TIMEOUT_INT_ENA_W1TS", 9, 1, Write, "int enable of timeout done">,
      Field<"SAR_COCPU_TOUCH_APPROACH_LOOP_DONE_INT_ENA_W1TS", 10, 1, Write, "int enable of approach loop done">,
      Field<"SAR_COCPU_TOUCH_SCAN_DONE_INT_ENA_W1TS", 11, 1, Write, "int enable of touch scan done">,
    ], "the interrupt enable of ulp">,
    Register<"SAR_COCPU_INT_ENA_W1TC", 0x110, 32, [
      Field<"SAR_COCPU_TOUCH_DONE_INT_ENA_W1TC", 0, 1, Write, "Clear int enable of touch done">,
      Field<"SAR_COCPU_TOUCH_INACTIVE_INT_ENA_W1TC", 1, 1, Write, "Clear int enable of from touch inactive">,
      Field<"SAR_COCPU_TOUCH_ACTIVE_INT_ENA_W1TC", 2, 1, Write, "Clear int enable of touch active">,
      Field<"SAR_COCPU_SARADC1_INT_ENA_W1TC", 3, 1, Write, "Clear int enable of from saradc1">,
      Field<"SAR_COCPU_SARADC2_INT_ENA_W1TC", 4, 1, Write, "Clear int enable of from saradc2">,
      Field<"SAR_COCPU_TSENS_INT_ENA_W1TC", 5, 1, Write, "Clear int enable of tsens">,
      Field<"SAR_COCPU_START_INT_ENA_W1TC", 6, 1, Write, "Clear int enable of start">,
      Field<"SAR_COCPU_SW_INT_ENA_W1TC", 7, 1, Write, "Clear int enable of software">,
      Field<"SAR_COCPU_SWD_INT_ENA_W1TC", 8, 1, Write, "Clear int enable of super watch dog">,
      Field<"SAR_COCPU_TOUCH_TIMEOUT_INT_ENA_W1TC", 9, 1, Write, "Clear int enable of timeout done">,
      Field<"SAR_COCPU_TOUCH_APPROACH_LOOP_DONE_INT_ENA_W1TC", 10, 1, Write, "Clear int enable of approach loop done">,
      Field<"SAR_COCPU_TOUCH_SCAN_DONE_INT_ENA_W1TC", 11, 1, Write, "Clear int enable of touch scan done">,
    ], "the interrupt enable clear of ulp">,
    Register<"SAR_DEBUG_CONF", 0x114, 32, [
      Field<"SAR_DEBUG_BIT_SEL", 0, 5, ReadWrite, "no public">,
    ], "rtc peri debug configure">,
    Register<"SAR_SARDATE", 0x1fc, 32, [
      Field<"SAR_DATE", 0, 28, ReadWrite, "version">,
    ], "version">,
  ];
}

class SENSInstance<string Name, int Base> : PeripheralInstance<Name, Base, SENSPeripheral>;
def SENS : SENSInstance<"SENS", 0x60008800>;

#endif // _PERIPHERALS_SENS_TD
