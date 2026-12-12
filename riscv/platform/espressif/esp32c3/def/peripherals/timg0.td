#ifndef _PERIPHERALS_TIMG0_TD
#define _PERIPHERALS_TIMG0_TD

include "base.td"

def TIMG0Peripheral : PeripheralType<"TIMG0", "Timer Group 0"> {
  let accessWidth = 32;
  let registers = [
    Register<"T0CONFIG", 0x0, 32, [
      Field<"USE_XTAL", 9, 1, ReadWrite, "reg_t0_use_xtal.">,
      Field<"ALARM_EN", 10, 1, ReadWriteOneToSet, "reg_t0_alarm_en.">,
      Field<"DIVCNT_RST", 12, 1, WriteOneToSet, "reg_t0_divcnt_rst.">,
      Field<"DIVIDER", 13, 16, ReadWrite, "reg_t0_divider.">,
      Field<"AUTORELOAD", 29, 1, ReadWrite, "reg_t0_autoreload.">,
      Field<"INCREASE", 30, 1, ReadWrite, "reg_t0_increase.">,
      Field<"EN", 31, 1, ReadWrite, "reg_t0_en.">,
    ], "TIMG_T0CONFIG_REG.">,
    Register<"T0LO", 0x4, 32, [
      Field<"LO", 0, 32, Read, "t0_lo">,
    ], "TIMG_T0LO_REG.">,
    Register<"T0HI", 0x8, 32, [
      Field<"HI", 0, 22, Read, "t0_hi">,
    ], "TIMG_T0HI_REG.">,
    Register<"T0UPDATE", 0xc, 32, [
      Field<"UPDATE", 31, 1, ReadWriteOneToSet, "t0_update">,
    ], "TIMG_T0UPDATE_REG.">,
    Register<"T0ALARMLO", 0x10, 32, [
      Field<"ALARM_LO", 0, 32, ReadWrite, "reg_t0_alarm_lo.">,
    ], "TIMG_T0ALARMLO_REG.">,
    Register<"T0ALARMHI", 0x14, 32, [
      Field<"ALARM_HI", 0, 22, ReadWrite, "reg_t0_alarm_hi.">,
    ], "TIMG_T0ALARMHI_REG.">,
    Register<"T0LOADLO", 0x18, 32, [
      Field<"LOAD_LO", 0, 32, ReadWrite, "reg_t0_load_lo.">,
    ], "TIMG_T0LOADLO_REG.">,
    Register<"T0LOADHI", 0x1c, 32, [
      Field<"LOAD_HI", 0, 22, ReadWrite, "reg_t0_load_hi.">,
    ], "TIMG_T0LOADHI_REG.">,
    Register<"T0LOAD", 0x20, 32, [
      Field<"LOAD", 0, 32, WriteOneToSet, "t0_load">,
    ], "TIMG_T0LOAD_REG.">,
    Register<"WDTCONFIG0", 0x48, 32, [
      Field<"WDT_APPCPU_RESET_EN", 12, 1, ReadWrite, "reg_wdt_appcpu_reset_en.">,
      Field<"WDT_PROCPU_RESET_EN", 13, 1, ReadWrite, "reg_wdt_procpu_reset_en.">,
      Field<"WDT_FLASHBOOT_MOD_EN", 14, 1, ReadWrite, "reg_wdt_flashboot_mod_en.">,
      Field<"WDT_SYS_RESET_LENGTH", 15, 3, ReadWrite, "reg_wdt_sys_reset_length.">,
      Field<"WDT_CPU_RESET_LENGTH", 18, 3, ReadWrite, "reg_wdt_cpu_reset_length.">,
      Field<"WDT_USE_XTAL", 21, 1, ReadWrite, "reg_wdt_use_xtal.">,
      Field<"WDT_CONF_UPDATE_EN", 22, 1, WriteOneToSet, "reg_wdt_conf_update_en.">,
      Field<"WDT_STG3", 23, 2, ReadWrite, "reg_wdt_stg3.">,
      Field<"WDT_STG2", 25, 2, ReadWrite, "reg_wdt_stg2.">,
      Field<"WDT_STG1", 27, 2, ReadWrite, "reg_wdt_stg1.">,
      Field<"WDT_STG0", 29, 2, ReadWrite, "reg_wdt_stg0.">,
      Field<"WDT_EN", 31, 1, ReadWrite, "reg_wdt_en.">,
    ], "TIMG_WDTCONFIG0_REG.">,
    Register<"WDTCONFIG1", 0x4c, 32, [
      Field<"WDT_DIVCNT_RST", 0, 1, WriteOneToSet, "reg_wdt_divcnt_rst.">,
      Field<"WDT_CLK_PRESCALE", 16, 16, ReadWrite, "reg_wdt_clk_prescale.">,
    ], "TIMG_WDTCONFIG1_REG.">,
    Register<"WDTCONFIG2", 0x50, 32, [
      Field<"WDT_STG0_HOLD", 0, 32, ReadWrite, "reg_wdt_stg0_hold.">,
    ], "TIMG_WDTCONFIG2_REG.">,
    Register<"WDTCONFIG3", 0x54, 32, [
      Field<"WDT_STG1_HOLD", 0, 32, ReadWrite, "reg_wdt_stg1_hold.">,
    ], "TIMG_WDTCONFIG3_REG.">,
    Register<"WDTCONFIG4", 0x58, 32, [
      Field<"WDT_STG2_HOLD", 0, 32, ReadWrite, "reg_wdt_stg2_hold.">,
    ], "TIMG_WDTCONFIG4_REG.">,
    Register<"WDTCONFIG5", 0x5c, 32, [
      Field<"WDT_STG3_HOLD", 0, 32, ReadWrite, "reg_wdt_stg3_hold.">,
    ], "TIMG_WDTCONFIG5_REG.">,
    Register<"WDTFEED", 0x60, 32, [
      Field<"WDT_FEED", 0, 32, WriteOneToSet, "wdt_feed">,
    ], "TIMG_WDTFEED_REG.">,
    Register<"WDTWPROTECT", 0x64, 32, [
      Field<"WDT_WKEY", 0, 32, ReadWrite, "reg_wdt_wkey.">,
    ], "TIMG_WDTWPROTECT_REG.">,
    Register<"RTCCALICFG", 0x68, 32, [
      Field<"RTC_CALI_START_CYCLING", 12, 1, ReadWrite, "reg_rtc_cali_start_cycling.">,
      Field<"RTC_CALI_CLK_SEL", 13, 2, ReadWrite, "reg_rtc_cali_clk_sel.0:rtcslowclock.1:clk_80m.2:xtal_32k">,
      Field<"RTC_CALI_RDY", 15, 1, Read, "rtc_cali_rdy">,
      Field<"RTC_CALI_MAX", 16, 15, ReadWrite, "reg_rtc_cali_max.">,
      Field<"RTC_CALI_START", 31, 1, ReadWrite, "reg_rtc_cali_start.">,
    ], "TIMG_RTCCALICFG_REG.">,
    Register<"RTCCALICFG1", 0x6c, 32, [
      Field<"RTC_CALI_CYCLING_DATA_VLD", 0, 1, Read, "rtc_cali_cycling_data_vld">,
      Field<"RTC_CALI_VALUE", 7, 25, Read, "rtc_cali_value">,
    ], "TIMG_RTCCALICFG1_REG.">,
    Register<"INT_ENA_TIMERS", 0x70, 32, [
      Field<"T0_INT_ENA", 0, 1, ReadWrite, "t0_int_ena">,
      Field<"WDT_INT_ENA", 1, 1, ReadWrite, "wdt_int_ena">,
    ], "INT_ENA_TIMG_REG">,
    Register<"INT_RAW_TIMERS", 0x74, 32, [
      Field<"T0_INT_RAW", 0, 1, ReadWriteOneToClear, "t0_int_raw">,
      Field<"WDT_INT_RAW", 1, 1, ReadWriteOneToClear, "wdt_int_raw">,
    ], "INT_RAW_TIMG_REG">,
    Register<"INT_ST_TIMERS", 0x78, 32, [
      Field<"T0_INT_ST", 0, 1, Read, "t0_int_st">,
      Field<"WDT_INT_ST", 1, 1, Read, "wdt_int_st">,
    ], "INT_ST_TIMG_REG">,
    Register<"INT_CLR_TIMERS", 0x7c, 32, [
      Field<"T0_INT_CLR", 0, 1, WriteOneToClear, "t0_int_clr">,
      Field<"WDT_INT_CLR", 1, 1, WriteOneToClear, "wdt_int_clr">,
    ], "INT_CLR_TIMG_REG">,
    Register<"RTCCALICFG2", 0x80, 32, [
      Field<"RTC_CALI_TIMEOUT", 0, 1, Read, "timeoutindicator">,
      Field<"RTC_CALI_TIMEOUT_RST_CNT", 3, 4, ReadWrite, "reg_rtc_cali_timeout_rst_cnt.Cyclesthatreleasecalibrationtimeoutreset">,
      Field<"RTC_CALI_TIMEOUT_THRES", 7, 25, ReadWrite, "reg_rtc_cali_timeout_thres.timeoutifcalivaluecountsoverthreshold">,
    ], "TIMG_RTCCALICFG2_REG.">,
    Register<"NTIMG_DATE", 0xf8, 32, [
      Field<"NTIMGS_DATE", 0, 28, ReadWrite, "reg_ntimers_date.">,
    ], "TIMG_NTIMG_DATE_REG.">,
    Register<"REGCLK", 0xfc, 32, [
      Field<"WDT_CLK_IS_ACTIVE", 29, 1, ReadWrite, "reg_wdt_clk_is_active.">,
      Field<"TIMER_CLK_IS_ACTIVE", 30, 1, ReadWrite, "reg_timer_clk_is_active.">,
      Field<"CLK_EN", 31, 1, ReadWrite, "reg_clk_en.">,
    ], "TIMG_REGCLK_REG.">,
  ];
}

class TIMG0Instance<string Name, int Base> : PeripheralInstance<Name, Base, TIMG0Peripheral>;
def TIMG0 : TIMG0Instance<"TIMG0", 0x6001f000>;
def TIMG1 : TIMG0Instance<"TIMG1", 0x60020000>;

#endif // _PERIPHERALS_TIMG0_TD
