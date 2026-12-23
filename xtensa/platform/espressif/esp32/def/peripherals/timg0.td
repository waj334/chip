#ifndef _PERIPHERALS_TIMG0_TD
#define _PERIPHERALS_TIMG0_TD

include "base.td"

def TIMG0Peripheral : PeripheralType<"TIMG0", "Timer Group 0"> {
  let accessWidth = 32;
  let registers = [
    Register<"T0CONFIG", 0x0, 32, [
      Field<"ALARM_EN", 10, 1, ReadWrite, "When set alarm is enabled">,
      Field<"LEVEL_INT_EN", 11, 1, ReadWrite, "When set level type interrupt will be generated during alarm">,
      Field<"EDGE_INT_EN", 12, 1, ReadWrite, "When set edge type interrupt will be generated during alarm">,
      Field<"DIVIDER", 13, 16, ReadWrite, "Timer 0 clock (T0_clk) prescale value.">,
      Field<"AUTORELOAD", 29, 1, ReadWrite, "When set timer 0 auto-reload at alarming is enabled">,
      Field<"INCREASE", 30, 1, ReadWrite, "When set timer 0 time-base counter increment. When cleared timer 0 time-base counter decrement.">,
      Field<"EN", 31, 1, ReadWrite, "When set timer 0 time-base counter is enabled">,
    ], "">,
    Register<"T0LO", 0x4, 32, [
      Field<"LO", 0, 32, Read, "Register to store timer 0 time-base counter current value lower 32 bits.">,
    ], "">,
    Register<"T0HI", 0x8, 32, [
      Field<"HI", 0, 32, Read, "Register to store timer 0 time-base counter current value higher 32 bits.">,
    ], "">,
    Register<"T0UPDATE", 0xc, 32, [
      Field<"UPDATE", 0, 32, Write, "Write any value will trigger a timer 0 time-base counter value update (timer 0 current value will be stored in registers above)">,
    ], "">,
    Register<"T0ALARMLO", 0x10, 32, [
      Field<"ALARM_LO", 0, 32, ReadWrite, "Timer 0 time-base counter value lower 32 bits that will trigger the alarm">,
    ], "">,
    Register<"T0ALARMHI", 0x14, 32, [
      Field<"ALARM_HI", 0, 32, ReadWrite, "Timer 0 time-base counter value higher 32 bits that will trigger the alarm">,
    ], "">,
    Register<"T0LOADLO", 0x18, 32, [
      Field<"LOAD_LO", 0, 32, ReadWrite, "Lower 32 bits of the value that will load into timer 0 time-base counter">,
    ], "">,
    Register<"T0LOADHI", 0x1c, 32, [
      Field<"LOAD_HI", 0, 32, ReadWrite, "higher 32 bits of the value that will load into timer 0 time-base counter">,
    ], "">,
    Register<"T0LOAD", 0x20, 32, [
      Field<"LOAD", 0, 32, Write, "Write any value will trigger timer 0 time-base counter reload">,
    ], "">,
    Register<"T1CONFIG", 0x24, 32, [
      Field<"ALARM_EN", 10, 1, ReadWrite, "When set alarm is enabled">,
      Field<"LEVEL_INT_EN", 11, 1, ReadWrite, "When set level type interrupt will be generated during alarm">,
      Field<"EDGE_INT_EN", 12, 1, ReadWrite, "When set edge type interrupt will be generated during alarm">,
      Field<"DIVIDER", 13, 16, ReadWrite, "Timer 1 clock (T1_clk) prescale value.">,
      Field<"AUTORELOAD", 29, 1, ReadWrite, "When set timer 1 auto-reload at alarming is enabled">,
      Field<"INCREASE", 30, 1, ReadWrite, "When set timer 1 time-base counter increment. When cleared timer 1 time-base counter decrement.">,
      Field<"EN", 31, 1, ReadWrite, "When set timer 1 time-base counter is enabled">,
    ], "">,
    Register<"T1LO", 0x28, 32, [
      Field<"LO", 0, 32, Read, "Register to store timer 1 time-base counter current value lower 32 bits.">,
    ], "">,
    Register<"T1HI", 0x2c, 32, [
      Field<"HI", 0, 32, Read, "Register to store timer 1 time-base counter current value higher 32 bits.">,
    ], "">,
    Register<"T1UPDATE", 0x30, 32, [
      Field<"UPDATE", 0, 32, Write, "Write any value will trigger a timer 1 time-base counter value update (timer 1 current value will be stored in registers above)">,
    ], "">,
    Register<"T1ALARMLO", 0x34, 32, [
      Field<"ALARM_LO", 0, 32, ReadWrite, "Timer 1 time-base counter value lower 32 bits that will trigger the alarm">,
    ], "">,
    Register<"T1ALARMHI", 0x38, 32, [
      Field<"ALARM_HI", 0, 32, ReadWrite, "Timer 1 time-base counter value higher 32 bits that will trigger the alarm">,
    ], "">,
    Register<"T1LOADLO", 0x3c, 32, [
      Field<"LOAD_LO", 0, 32, ReadWrite, "Lower 32 bits of the value that will load into timer 1 time-base counter">,
    ], "">,
    Register<"T1LOADHI", 0x40, 32, [
      Field<"LOAD_HI", 0, 32, ReadWrite, "higher 32 bits of the value that will load into timer 1 time-base counter">,
    ], "">,
    Register<"T1LOAD", 0x44, 32, [
      Field<"LOAD", 0, 32, Write, "Write any value will trigger timer 1 time-base counter reload">,
    ], "">,
    Register<"WDTCONFIG0", 0x48, 32, [
      Field<"WDT_FLASHBOOT_MOD_EN", 14, 1, ReadWrite, "When set flash boot protection is enabled">,
      Field<"WDT_SYS_RESET_LENGTH", 15, 3, ReadWrite, "length of system reset selection. 0: 100ns 1: 200ns 2: 300ns 3: 400ns 4: 500ns 5: 800ns 6: 1.6us 7: 3.2us", [
        Enum<"NS100", 0, "100ns">,
        Enum<"NS200", 1, "200ns">,
        Enum<"NS300", 2, "300ns">,
        Enum<"NS400", 3, "400ns">,
        Enum<"NS500", 4, "500ns">,
        Enum<"NS800", 5, "800ns">,
        Enum<"NS1600", 6, "1.6us">,
        Enum<"NS3200", 7, "3.2us">,
      ]>,
      Field<"WDT_CPU_RESET_LENGTH", 18, 3, ReadWrite, "length of CPU reset selection. 0: 100ns 1: 200ns 2: 300ns 3: 400ns 4: 500ns 5: 800ns 6: 1.6us 7: 3.2us", [
        Enum<"NS100", 0, "100ns">,
        Enum<"NS200", 1, "200ns">,
        Enum<"NS300", 2, "300ns">,
        Enum<"NS400", 3, "400ns">,
        Enum<"NS500", 4, "500ns">,
        Enum<"NS800", 5, "800ns">,
        Enum<"NS1600", 6, "1.6us">,
        Enum<"NS3200", 7, "3.2us">,
      ]>,
      Field<"WDT_LEVEL_INT_EN", 21, 1, ReadWrite, "When set level type interrupt generation is enabled">,
      Field<"WDT_EDGE_INT_EN", 22, 1, ReadWrite, "When set edge type interrupt generation is enabled">,
      Field<"WDT_STG3", 23, 2, ReadWrite, "Stage 3 configuration. 0: off 1: interrupt 2: reset CPU 3: reset system", [
        Enum<"OFF", 0, "Off">,
        Enum<"INTERRUPT", 1, "Interrupt">,
        Enum<"RESET", 2, "Reset CPU">,
        Enum<"RESET_SYS", 3, "Reset system">,
      ]>,
      Field<"WDT_STG2", 25, 2, ReadWrite, "Stage 2 configuration. 0: off 1: interrupt 2: reset CPU 3: reset system">,
      Field<"WDT_STG1", 27, 2, ReadWrite, "Stage 1 configuration. 0: off 1: interrupt 2: reset CPU 3: reset system">,
      Field<"WDT_STG0", 29, 2, ReadWrite, "Stage 0 configuration. 0: off 1: interrupt 2: reset CPU 3: reset system">,
      Field<"WDT_EN", 31, 1, ReadWrite, "When set SWDT is enabled">,
    ], "">,
    Register<"WDTCONFIG1", 0x4c, 32, [
      Field<"WDT_CLK_PRESCALE", 16, 16, ReadWrite, "SWDT clock prescale value. Period = 12.5ns * value stored in this register">,
    ], "">,
    Register<"WDTCONFIG2", 0x50, 32, [
      Field<"WDT_STG0_HOLD", 0, 32, ReadWrite, "Stage 0 timeout value in SWDT clock cycles">,
    ], "">,
    Register<"WDTCONFIG3", 0x54, 32, [
      Field<"WDT_STG1_HOLD", 0, 32, ReadWrite, "Stage 1 timeout value in SWDT clock cycles">,
    ], "">,
    Register<"WDTCONFIG4", 0x58, 32, [
      Field<"WDT_STG2_HOLD", 0, 32, ReadWrite, "Stage 2 timeout value in SWDT clock cycles">,
    ], "">,
    Register<"WDTCONFIG5", 0x5c, 32, [
      Field<"WDT_STG3_HOLD", 0, 32, ReadWrite, "Stage 3 timeout value in SWDT clock cycles">,
    ], "">,
    Register<"WDTFEED", 0x60, 32, [
      Field<"WDT_FEED", 0, 32, Write, "Write any value will feed SWDT">,
    ], "">,
    Register<"WDTWPROTECT", 0x64, 32, [
      Field<"WDT_WKEY", 0, 32, ReadWrite, "If change its value from default then write protection is on.">,
    ], "">,
    Register<"RTCCALICFG", 0x68, 32, [
      Field<"RTC_CALI_START_CYCLING", 12, 1, ReadWrite>,
      Field<"RTC_CALI_CLK_SEL", 13, 2, ReadWrite>,
      Field<"RTC_CALI_RDY", 15, 1, Read>,
      Field<"RTC_CALI_MAX", 16, 15, ReadWrite>,
      Field<"RTC_CALI_START", 31, 1, ReadWrite>,
    ], "">,
    Register<"RTCCALICFG1", 0x6c, 32, [
      Field<"RTC_CALI_VALUE", 7, 25, Read>,
    ], "">,
    Register<"LACTCONFIG", 0x70, 32, [
      Field<"LACT_RTC_ONLY", 7, 1, ReadWrite>,
      Field<"LACT_CPST_EN", 8, 1, ReadWrite>,
      Field<"LACT_LAC_EN", 9, 1, ReadWrite>,
      Field<"LACT_ALARM_EN", 10, 1, ReadWrite>,
      Field<"LACT_LEVEL_INT_EN", 11, 1, ReadWrite>,
      Field<"LACT_EDGE_INT_EN", 12, 1, ReadWrite>,
      Field<"LACT_DIVIDER", 13, 16, ReadWrite>,
      Field<"LACT_AUTORELOAD", 29, 1, ReadWrite>,
      Field<"LACT_INCREASE", 30, 1, ReadWrite>,
      Field<"LACT_EN", 31, 1, ReadWrite>,
    ], "">,
    Register<"LACTRTC", 0x74, 32, [
      Field<"LACT_RTC_STEP_LEN", 6, 26, ReadWrite>,
    ], "">,
    Register<"LACTLO", 0x78, 32, [
      Field<"LACT_LO", 0, 32, Read>,
    ], "">,
    Register<"LACTHI", 0x7c, 32, [
      Field<"LACT_HI", 0, 32, Read>,
    ], "">,
    Register<"LACTUPDATE", 0x80, 32, [
      Field<"LACT_UPDATE", 0, 32, Write>,
    ], "">,
    Register<"LACTALARMLO", 0x84, 32, [
      Field<"LACT_ALARM_LO", 0, 32, ReadWrite>,
    ], "">,
    Register<"LACTALARMHI", 0x88, 32, [
      Field<"LACT_ALARM_HI", 0, 32, ReadWrite>,
    ], "">,
    Register<"LACTLOADLO", 0x8c, 32, [
      Field<"LACT_LOAD_LO", 0, 32, ReadWrite>,
    ], "">,
    Register<"LACTLOADHI", 0x90, 32, [
      Field<"LACT_LOAD_HI", 0, 32, ReadWrite>,
    ], "">,
    Register<"LACTLOAD", 0x94, 32, [
      Field<"LACT_LOAD", 0, 32, Write>,
    ], "">,
    Register<"INT_ENA_TIMERS", 0x98, 32, [
      Field<"T0_INT_ENA", 0, 1, ReadWrite, "interrupt when timer0 alarm">,
      Field<"T1_INT_ENA", 1, 1, ReadWrite, "interrupt when timer1 alarm">,
      Field<"WDT_INT_ENA", 2, 1, ReadWrite, "Interrupt when an interrupt stage timeout">,
      Field<"LACT_INT_ENA", 3, 1, ReadWrite>,
    ], "">,
    Register<"INT_RAW_TIMERS", 0x9c, 32, [
      Field<"T0_INT_RAW", 0, 1, Read, "interrupt when timer0 alarm">,
      Field<"T1_INT_RAW", 1, 1, Read, "interrupt when timer1 alarm">,
      Field<"WDT_INT_RAW", 2, 1, Read, "Interrupt when an interrupt stage timeout">,
      Field<"LACT_INT_RAW", 3, 1, Read>,
    ], "">,
    Register<"INT_ST_TIMERS", 0xa0, 32, [
      Field<"T0_INT_ST", 0, 1, Read, "interrupt when timer0 alarm">,
      Field<"T1_INT_ST", 1, 1, Read, "interrupt when timer1 alarm">,
      Field<"WDT_INT_ST", 2, 1, Read, "Interrupt when an interrupt stage timeout">,
      Field<"LACT_INT_ST", 3, 1, Read>,
    ], "">,
    Register<"INT_CLR_TIMERS", 0xa4, 32, [
      Field<"T0_INT_CLR", 0, 1, Write, "interrupt when timer0 alarm">,
      Field<"T1_INT_CLR", 1, 1, Write, "interrupt when timer1 alarm">,
      Field<"WDT_INT_CLR", 2, 1, Write, "Interrupt when an interrupt stage timeout">,
      Field<"LACT_INT_CLR", 3, 1, Write>,
    ], "">,
    Register<"NTIMERS_DATE", 0xf8, 32, [
      Field<"NTIMERS_DATE", 0, 28, ReadWrite, "Version of this regfile">,
    ], "">,
    Register<"TIMGCLK", 0xfc, 32, [
      Field<"CLK_EN", 31, 1, ReadWrite, "Force clock enable for this regfile">,
    ], "">,
  ];
}

class TIMG0Instance<string Name, int Base> : PeripheralInstance<Name, Base, TIMG0Peripheral>;
def TIMG0 : TIMG0Instance<"TIMG0", 0x3ff5f000>;
def TIMG1 : TIMG0Instance<"TIMG1", 0x3ff60000>;

#endif // _PERIPHERALS_TIMG0_TD
