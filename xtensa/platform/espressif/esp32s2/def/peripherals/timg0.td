#ifndef _PERIPHERALS_TIMG0_TD
#define _PERIPHERALS_TIMG0_TD

include "base.td"

def TIMG0Peripheral : PeripheralType<"TIMG0", "Timer Group 0"> {
  let accessWidth = 32;
  let registers = [
    RepeatingRegister<"TCONFIG", 2, 0x0, 32, [
      Field<"USE_XTAL", 9, 1, ReadWrite, "1: Use XTAL_CLK as the source clock of timer group. 0: Use APB_CLK as the source clock of timer group.">,
      Field<"ALARM_EN", 10, 1, ReadWrite, "When set, the alarm is enabled. This bit is automatically cleared once an alarm occurs.">,
      Field<"LEVEL_INT_EN", 11, 1, ReadWrite, "When set, an alarm will generate a level type interrupt.">,
      Field<"EDGE_INT_EN", 12, 1, ReadWrite, "When set, an alarm will generate an edge type interrupt.">,
      Field<"DIVIDER", 13, 16, ReadWrite, "Timer %s clock (T%s_clk) prescaler value.">,
      Field<"AUTORELOAD", 29, 1, ReadWrite, "When set, timer %s auto-reload at alarm is enabled.">,
      Field<"INCREASE", 30, 1, ReadWrite, "When set, the timer %s time-base counter will increment every clock tick. When cleared, the timer %s time-base counter will decrement.">,
      Field<"EN", 31, 1, ReadWrite, "When set, the timer %s time-base counter is enabled.">,
    ], "Timer %s configuration register">,
    RepeatingRegister<"TLO", 2, 0x4, 32, [
      Field<"LO", 0, 32, Read, "After writing to TIMG_T%sUPDATE_REG, the low 32 bits of the time-base counter of timer %s can be read here.">,
    ], "Timer %s current value, low 32 bits">,
    RepeatingRegister<"THI", 2, 0x8, 32, [
      Field<"HI", 0, 32, Read, "After writing to TIMG_T%sUPDATE_REG, the high 32 bits of the time-base counter of timer %s can be read here.">,
    ], "Timer %s current value, high 32 bits">,
    RepeatingRegister<"TUPDATE", 2, 0xc, 32, [
      Field<"UPDATE", 31, 1, ReadWrite, "After writing 0 or 1 to TIMG_T%sUPDATE_REG, the counter value is latched.">,
    ], "Write to copy current timer value to TIMG_T%sLO_REG or TIMGn_T%sHI_REG">,
    RepeatingRegister<"TALARMLO", 2, 0x10, 32, [
      Field<"ALARM_LO", 0, 32, ReadWrite, "Timer %s alarm trigger time-base counter value, low 32 bits.">,
    ], "Timer %s alarm value, low 32 bits">,
    RepeatingRegister<"TALARMHI", 2, 0x14, 32, [
      Field<"ALARM_HI", 0, 32, ReadWrite, "Timer %s alarm trigger time-base counter value, high 32 bits.">,
    ], "Timer %s alarm value, high bits">,
    RepeatingRegister<"TLOADLO", 2, 0x18, 32, [
      Field<"LOAD_LO", 0, 32, ReadWrite, "Low 32 bits of the value that a reload will load onto timer %s time-base counter.">,
    ], "Timer %s reload value, low 32 bits">,
    RepeatingRegister<"TLOADHI", 2, 0x1c, 32, [
      Field<"LOAD_HI", 0, 32, ReadWrite, "High 32 bits of the value that a reload will load onto timer %s time-base counter.">,
    ], "Timer %s reload value, high 32 bits">,
    RepeatingRegister<"TLOAD", 2, 0x20, 32, [
      Field<"LOAD", 0, 32, Write, "Write any value to trigger a timer %s time-base counter reload.">,
    ], "Write to reload timer from TIMG_T%sLOADLO_REG or TIMG_T%sLOADHI_REG">,
    Register<"WDTCONFIG0", 0x48, 32, [
      Field<"WDT_APPCPU_RESET_EN", 12, 1, ReadWrite, "Reserved.">,
      Field<"WDT_PROCPU_RESET_EN", 13, 1, ReadWrite, "WDT reset CPU enable.">,
      Field<"WDT_FLASHBOOT_MOD_EN", 14, 1, ReadWrite, "When set, Flash boot protection is enabled.">,
      Field<"WDT_SYS_RESET_LENGTH", 15, 3, ReadWrite, "System reset signal length selection. 0: 100 ns. 1: 200 ns. 2: 300 ns. 3: 400 ns. 4: 500 ns. 5: 800 ns. 6: 1.6 us. 7: 3.2 us.">,
      Field<"WDT_CPU_RESET_LENGTH", 18, 3, ReadWrite, "CPU reset signal length selection. 0: 100 ns. 1: 200 ns. 2: 300 ns. 3: 400 ns. 4: 500 ns. 5: 800 ns. 6: 1.6 us. 7: 3.2 us.">,
      Field<"WDT_LEVEL_INT_EN", 21, 1, ReadWrite, "When set, a level type interrupt will occur at the timeout of a stage configured to generate an interrupt.">,
      Field<"WDT_EDGE_INT_EN", 22, 1, ReadWrite, "When set, an edge type interrupt will occur at the timeout of a stage configured to generate an interrupt.">,
      Field<"WDT_STG3", 23, 2, ReadWrite, "Stage 3 configuration. 0: off. 1: interrupt. 2: reset CPU. 3: reset system.">,
      Field<"WDT_STG2", 25, 2, ReadWrite, "Stage 2 configuration. 0: off. 1: interrupt. 2: reset CPU. 3: reset system.">,
      Field<"WDT_STG1", 27, 2, ReadWrite, "Stage 1 configuration. 0: off. 1: interrupt. 2: reset CPU. 3: reset system.">,
      Field<"WDT_STG0", 29, 2, ReadWrite, "Stage 0 configuration. 0: off. 1: interrupt. 2: reset CPU. 3: reset system.">,
      Field<"WDT_EN", 31, 1, ReadWrite, "When set, MWDT is enabled.">,
    ], "Watchdog timer configuration register">,
    Register<"WDTCONFIG1", 0x4c, 32, [
      Field<"WDT_CLK_PRESCALE", 16, 16, ReadWrite, "MWDT clock prescaler value. MWDT clock period = 12.5 ns * TIMG_WDT_CLK_PRESCALE.">,
    ], "Watchdog timer prescaler register">,
    Register<"WDTCONFIG2", 0x50, 32, [
      Field<"WDT_STG0_HOLD", 0, 32, ReadWrite, "Stage 0 timeout value, in MWDT clock cycles.">,
    ], "Watchdog timer stage 0 timeout value">,
    Register<"WDTCONFIG3", 0x54, 32, [
      Field<"WDT_STG1_HOLD", 0, 32, ReadWrite, "Stage 1 timeout value, in MWDT clock cycles.">,
    ], "Watchdog timer stage 1 timeout value">,
    Register<"WDTCONFIG4", 0x58, 32, [
      Field<"WDT_STG2_HOLD", 0, 32, ReadWrite, "Stage 2 timeout value, in MWDT clock cycles.">,
    ], "Watchdog timer stage 2 timeout value">,
    Register<"WDTCONFIG5", 0x5c, 32, [
      Field<"WDT_STG3_HOLD", 0, 32, ReadWrite, "Stage 3 timeout value, in MWDT clock cycles.">,
    ], "Watchdog timer stage 3 timeout value">,
    Register<"WDTFEED", 0x60, 32, [
      Field<"WDT_FEED", 0, 32, Write, "Write any value to feed the MWDT.">,
    ], "Write to feed the watchdog timer">,
    Register<"WDTWPROTECT", 0x64, 32, [
      Field<"WDT_WKEY", 0, 32, ReadWrite, "If the register contains a different value than its reset value, write protection is enabled.">,
    ], "Watchdog write protect register">,
    Register<"RTCCALICFG", 0x68, 32, [
      Field<"RTC_CALI_START_CYCLING", 12, 1, ReadWrite, "When set, periodic calibration is enabled.">,
      Field<"RTC_CALI_CLK_SEL", 13, 2, ReadWrite, "Used to select the clock to be calibrated. 0: RTC_CLK. 1: RTC20M_D256_CLK. 2: XTAL32K_CLK.">,
      Field<"RTC_CALI_RDY", 15, 1, Read, "Set this bit to mark the completion of calibration.">,
      Field<"RTC_CALI_MAX", 16, 15, ReadWrite, "Calibration time, in cycles of the clock to be calibrated.">,
      Field<"RTC_CALI_START", 31, 1, ReadWrite, "Set this bit to starts calibration.">,
    ], "RTC calibration configuration register">,
    Register<"RTCCALICFG1", 0x6c, 32, [
      Field<"RTC_CALI_CYCLING_DATA_VLD", 0, 1, Read, "Periodic calibration valid signal.">,
      Field<"RTC_CALI_VALUE", 7, 25, Read, "Calibration value when cycles of clock to be calibrated reach TIMG_RTC_CALI_MAX, in unit of XTAL_CLK clock cycles.">,
    ], "RTC calibration configuration register 1">,
    Register<"LACTCONFIG", 0x70, 32, [
      Field<"LACT_USE_REFTICK", 6, 1, ReadWrite, "Reserved.">,
      Field<"LACT_RTC_ONLY", 7, 1, ReadWrite, "Reserved.">,
      Field<"LACT_CPST_EN", 8, 1, ReadWrite, "Reserved.">,
      Field<"LACT_LAC_EN", 9, 1, ReadWrite, "Reserved.">,
      Field<"LACT_ALARM_EN", 10, 1, ReadWrite, "Reserved.">,
      Field<"LACT_LEVEL_INT_EN", 11, 1, ReadWrite, "Reserved.">,
      Field<"LACT_EDGE_INT_EN", 12, 1, ReadWrite, "Reserved.">,
      Field<"LACT_DIVIDER", 13, 16, ReadWrite, "Reserved.">,
      Field<"LACT_AUTORELOAD", 29, 1, ReadWrite, "Reserved.">,
      Field<"LACT_INCREASE", 30, 1, ReadWrite, "Reserved.">,
      Field<"LACT_EN", 31, 1, ReadWrite, "Reserved.">,
    ], "LACT configuration register">,
    Register<"LACTRTC", 0x74, 32, [
      Field<"LACT_RTC_STEP_LEN", 6, 26, ReadWrite, "Reserved.">,
    ], "LACT RTC register">,
    Register<"LACTLO", 0x78, 32, [
      Field<"LACT_LO", 0, 32, Read, "Reserved.">,
    ], "LACT low register">,
    Register<"LACTHI", 0x7c, 32, [
      Field<"LACT_HI", 0, 32, Read, "Reserved.">,
    ], "LACT high register">,
    Register<"LACTUPDATE", 0x80, 32, [
      Field<"LACT_UPDATE", 0, 32, Write, "Reserved.">,
    ], "LACT update register">,
    Register<"LACTALARMLO", 0x84, 32, [
      Field<"LACT_ALARM_LO", 0, 32, ReadWrite, "Reserved.">,
    ], "LACT alarm low register">,
    Register<"LACTALARMHI", 0x88, 32, [
      Field<"LACT_ALARM_HI", 0, 32, ReadWrite, "Reserved.">,
    ], "LACT alarm high register">,
    Register<"LACTLOADLO", 0x8c, 32, [
      Field<"LACT_LOAD_LO", 0, 32, ReadWrite, "Reserved.">,
    ], "LACT load low register">,
    Register<"LACTLOADHI", 0x90, 32, [
      Field<"LACT_LOAD_HI", 0, 32, ReadWrite, "Reserved.">,
    ], "Timer LACT load high register">,
    Register<"LACTLOAD", 0x94, 32, [
      Field<"LACT_LOAD", 0, 32, Write, "Reserved.">,
    ], "Timer LACT load register">,
    Register<"INT_ENA_TIMERS", 0x98, 32, [
      Field<"T0_INT_ENA", 0, 1, ReadWrite, "The interrupt enable bit for the TIMG_T0_INT interrupt.">,
      Field<"T1_INT_ENA", 1, 1, ReadWrite, "The interrupt enable bit for the TIMG_T1_INT interrupt.">,
      Field<"WDT_INT_ENA", 2, 1, ReadWrite, "The interrupt enable bit for the TIMG_WDT_INT interrupt.">,
      Field<"LACT_INT_ENA", 3, 1, ReadWrite, "The interrupt enable bit for the TIMG_LACT_INT interrupt.">,
    ], "Interrupt enable bits">,
    Register<"INT_RAW_TIMERS", 0x9c, 32, [
      Field<"T0_INT_RAW", 0, 1, Read, "The raw interrupt status bit for the TIMG_T0_INT interrupt.">,
      Field<"T1_INT_RAW", 1, 1, Read, "The raw interrupt status bit for the TIMG_T1_INT interrupt.">,
      Field<"WDT_INT_RAW", 2, 1, Read, "The raw interrupt status bit for the TIMG_WDT_INT interrupt.">,
      Field<"LACT_INT_RAW", 3, 1, Read, "The raw interrupt status bit for the TIMG_LACT_INT interrupt.">,
    ], "Raw interrupt status">,
    Register<"INT_ST_TIMERS", 0xa0, 32, [
      Field<"T0_INT_ST", 0, 1, Read, "The masked interrupt status bit for the TIMG_T0_INT interrupt.">,
      Field<"T1_INT_ST", 1, 1, Read, "The masked interrupt status bit for the TIMG_T1_INT interrupt.">,
      Field<"WDT_INT_ST", 2, 1, Read, "The masked interrupt status bit for the TIMG_WDT_INT interrupt.">,
      Field<"LACT_INT_ST", 3, 1, Read, "The masked interrupt status bit for the TIMG_LACT_INT interrupt.">,
    ], "Masked interrupt status">,
    Register<"INT_CLR_TIMERS", 0xa4, 32, [
      Field<"T0_INT_CLR", 0, 1, Write, "Set this bit to clear the TIMG_T0_INT interrupt.">,
      Field<"T1_INT_CLR", 1, 1, Write, "Set this bit to clear the TIMG_T1_INT interrupt.">,
      Field<"WDT_INT_CLR", 2, 1, Write, "Set this bit to clear the TIMG_WDT_INT interrupt.">,
      Field<"LACT_INT_CLR", 3, 1, Write, "Set this bit to clear the TIMG_LACT_INT interrupt.">,
    ], "Interrupt clear bits">,
    Register<"RTCCALICFG2", 0xa8, 32, [
      Field<"RTC_CALI_TIMEOUT", 0, 1, Read, "RTC calibration timeout indicator">,
      Field<"RTC_CALI_TIMEOUT_RST_CNT", 3, 4, ReadWrite, "Cycles that release calibration timeout reset">,
      Field<"RTC_CALI_TIMEOUT_THRES", 7, 25, ReadWrite, "Threshold value for the RTC calibration timer. If the calibration timer's value exceeds this threshold, a timeout is triggered.">,
    ], "Timer group calibration register">,
    Register<"TIMERS_DATE", 0xf8, 32, [
      Field<"TIMERS_DATE", 0, 28, ReadWrite, "Version control register.">,
    ], "Version control register">,
    Register<"REGCLK", 0xfc, 32, [
      Field<"CLK_EN", 31, 1, ReadWrite, "Register clock gate signal. 1: Registers can be read and written to by software. 0: Registers can not be read or written to by software.">,
    ], "Timer group clock gate register">,
  ];
}

class TIMG0Instance<string Name, int Base> : PeripheralInstance<Name, Base, TIMG0Peripheral>;
def TIMG0 : TIMG0Instance<"TIMG0", 0x3f41f000>;
def TIMG1 : TIMG0Instance<"TIMG1", 0x3f420000>;

#endif // _PERIPHERALS_TIMG0_TD
