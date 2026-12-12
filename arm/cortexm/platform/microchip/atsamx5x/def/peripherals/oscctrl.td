#ifndef _PERIPHERALS_ATSAMX5X_OSCCTRL_TD
#define _PERIPHERALS_ATSAMX5X_OSCCTRL_TD

include "base.td"

def OSCCTRL_DPLLPeripheral : PeripheralType<"DPLL", ""> {
  let size = 20;
  let registers = [
    Register<"DPLLCTRLA", 0x0, 8, [
      Field<"ENABLE", 1, 1, ReadWrite, "DPLL Enable">,
      Field<"RUNSTDBY", 6, 1, ReadWrite, "Run in Standby">,
      Field<"ONDEMAND", 7, 1, ReadWrite, "On Demand Control">,
    ], "DPLL Control A">,
    Register<"DPLLRATIO", 0x4, 32, [
      Field<"LDR", 0, 13, ReadWrite, "Loop Divider Ratio">,
      Field<"LDRFRAC", 16, 5, ReadWrite, "Loop Divider Ratio Fractional Part">,
    ], "DPLL Ratio Control">,
    Register<"DPLLCTRLB", 0x8, 32, [
      Field<"FILTER", 0, 4, ReadWrite, "Proportional Integral Filter Selection", [ Enum<"FILTER1", 0, "Bandwidth = 92.7Khz and Damping Factor = 0.76">, Enum<"FILTER2", 1, "Bandwidth = 131Khz and Damping Factor = 1.08">, Enum<"FILTER3", 2, "Bandwidth = 46.4Khz and Damping Factor = 0.38">, Enum<"FILTER4", 3, "Bandwidth = 65.6Khz and Damping Factor = 0.54">, Enum<"FILTER5", 4, "Bandwidth = 131Khz and Damping Factor = 0.56">, Enum<"FILTER6", 5, "Bandwidth = 185Khz and Damping Factor = 0.79">, Enum<"FILTER7", 6, "Bandwidth = 65.6Khz and Damping Factor = 0.28">, Enum<"FILTER8", 7, "Bandwidth = 92.7Khz and Damping Factor = 0.39">, Enum<"FILTER9", 8, "Bandwidth = 46.4Khz and Damping Factor = 1.49">, Enum<"FILTER10", 9, "Bandwidth = 65.6Khz and Damping Factor = 2.11">, Enum<"FILTER11", 10, "Bandwidth = 23.2Khz and Damping Factor = 0.75">, Enum<"FILTER12", 11, "Bandwidth = 32.8Khz and Damping Factor = 1.06">, Enum<"FILTER13", 12, "Bandwidth = 65.6Khz and Damping Factor = 1.07">, Enum<"FILTER14", 13, "Bandwidth = 92.7Khz and Damping Factor = 1.51">, Enum<"FILTER15", 14, "Bandwidth = 32.8Khz and Damping Factor = 0.53">, Enum<"FILTER16", 15, "Bandwidth = 46.4Khz and Damping Factor = 0.75"> ]>,
      Field<"WUF", 4, 1, ReadWrite, "Wake Up Fast">,
      Field<"REFCLK", 5, 3, ReadWrite, "Reference Clock Selection", [ Enum<"GCLK", 0, "Dedicated GCLK clock reference">, Enum<"XOSC32", 1, "XOSC32K clock reference">, Enum<"XOSC0", 2, "XOSC0 clock reference">, Enum<"XOSC1", 3, "XOSC1 clock reference"> ]>,
      Field<"LTIME", 8, 3, ReadWrite, "Lock Time", [ Enum<"DEFAULT", 0, "No time-out. Automatic lock">, Enum<"V_800US", 4, "Time-out if no lock within 800us">, Enum<"V_900US", 5, "Time-out if no lock within 900us">, Enum<"V_1MS", 6, "Time-out if no lock within 1ms">, Enum<"V_1P1MS", 7, "Time-out if no lock within 1.1ms"> ]>,
      Field<"LBYPASS", 11, 1, ReadWrite, "Lock Bypass">,
      Field<"DCOFILTER", 12, 3, ReadWrite, "Sigma-Delta DCO Filter Selection", [ Enum<"FILTER1", 0, "Capacitor(pF) = 0.5 and Bandwidth Fn (MHz) = 3.21">, Enum<"FILTER2", 1, "Capacitor(pF) = 1 and Bandwidth Fn (MHz) = 1.6">, Enum<"FILTER3", 2, "Capacitor(pF) = 1.5 and Bandwidth Fn (MHz) = 1.1">, Enum<"FILTER4", 3, "Capacitor(pF) = 2 and Bandwidth Fn (MHz) = 0.8">, Enum<"FILTER5", 4, "Capacitor(pF) = 2.5 and Bandwidth Fn (MHz) = 0.64">, Enum<"FILTER6", 5, "Capacitor(pF) = 3 and Bandwidth Fn (MHz) = 0.55">, Enum<"FILTER7", 6, "Capacitor(pF) = 3.5 and Bandwidth Fn (MHz) = 0.45">, Enum<"FILTER8", 7, "Capacitor(pF) = 4 and Bandwidth Fn (MHz) = 0.4"> ]>,
      Field<"DCOEN", 15, 1, ReadWrite, "DCO Filter Enable">,
      Field<"DIV", 16, 11, ReadWrite, "Clock Divider">,
    ], "DPLL Control B">,
    Register<"DPLLSYNCBUSY", 0xc, 32, [
      Field<"ENABLE", 1, 1, ReadOnly, "DPLL Enable Synchronization Status">,
      Field<"DPLLRATIO", 2, 1, ReadOnly, "DPLL Loop Divider Ratio Synchronization Status">,
    ], "DPLL Synchronization Busy">,
    Register<"DPLLSTATUS", 0x10, 32, [
      Field<"LOCK", 0, 1, ReadOnly, "DPLL Lock Status">,
      Field<"CLKRDY", 1, 1, ReadOnly, "DPLL Clock Ready">,
    ], "DPLL Status">,
  ];
}

def OSCCTRLPeripheral : PeripheralType<"OSCCTRL", "Oscillators Control"> {
  let subgroups = [
    PeripheralSubgroup<"DPLL", 0x30, 2, OSCCTRL_DPLLPeripheral, 20>,
  ];
  let registers = [
    Register<"EVCTRL", 0x0, 8, [
      Field<"CFDEO0", 0, 1, ReadWrite, "Clock 0 Failure Detector Event Output Enable">,
      Field<"CFDEO1", 1, 1, ReadWrite, "Clock 1 Failure Detector Event Output Enable">,
    ], "Event Control">,
    Register<"INTENCLR", 0x4, 32, [
      Field<"XOSCRDY0", 0, 1, ReadWriteOneToClear, "XOSC 0 Ready Interrupt Enable">,
      Field<"XOSCRDY1", 1, 1, ReadWriteOneToClear, "XOSC 1 Ready Interrupt Enable">,
      Field<"XOSCFAIL0", 2, 1, ReadWriteOneToClear, "XOSC 0 Clock Failure Detector Interrupt Enable">,
      Field<"XOSCFAIL1", 3, 1, ReadWriteOneToClear, "XOSC 1 Clock Failure Detector Interrupt Enable">,
      Field<"DFLLRDY", 8, 1, ReadWriteOneToClear, "DFLL Ready Interrupt Enable">,
      Field<"DFLLOOB", 9, 1, ReadWriteOneToClear, "DFLL Out Of Bounds Interrupt Enable">,
      Field<"DFLLLCKF", 10, 1, ReadWriteOneToClear, "DFLL Lock Fine Interrupt Enable">,
      Field<"DFLLLCKC", 11, 1, ReadWriteOneToClear, "DFLL Lock Coarse Interrupt Enable">,
      Field<"DFLLRCS", 12, 1, ReadWriteOneToClear, "DFLL Reference Clock Stopped Interrupt Enable">,
      Field<"DPLL0LCKR", 16, 1, ReadWriteOneToClear, "DPLL0 Lock Rise Interrupt Enable">,
      Field<"DPLL0LCKF", 17, 1, ReadWriteOneToClear, "DPLL0 Lock Fall Interrupt Enable">,
      Field<"DPLL0LTO", 18, 1, ReadWriteOneToClear, "DPLL0 Lock Timeout Interrupt Enable">,
      Field<"DPLL0LDRTO", 19, 1, ReadWriteOneToClear, "DPLL0 Loop Divider Ratio Update Complete Interrupt Enable">,
      Field<"DPLL1LCKR", 24, 1, ReadWriteOneToClear, "DPLL1 Lock Rise Interrupt Enable">,
      Field<"DPLL1LCKF", 25, 1, ReadWriteOneToClear, "DPLL1 Lock Fall Interrupt Enable">,
      Field<"DPLL1LTO", 26, 1, ReadWriteOneToClear, "DPLL1 Lock Timeout Interrupt Enable">,
      Field<"DPLL1LDRTO", 27, 1, ReadWriteOneToClear, "DPLL1 Loop Divider Ratio Update Complete Interrupt Enable">,
    ], "Interrupt Enable Clear">,
    Register<"INTENSET", 0x8, 32, [
      Field<"XOSCRDY0", 0, 1, ReadWriteOneToSet, "XOSC 0 Ready Interrupt Enable">,
      Field<"XOSCRDY1", 1, 1, ReadWriteOneToSet, "XOSC 1 Ready Interrupt Enable">,
      Field<"XOSCFAIL0", 2, 1, ReadWriteOneToSet, "XOSC 0 Clock Failure Detector Interrupt Enable">,
      Field<"XOSCFAIL1", 3, 1, ReadWriteOneToSet, "XOSC 1 Clock Failure Detector Interrupt Enable">,
      Field<"DFLLRDY", 8, 1, ReadWriteOneToSet, "DFLL Ready Interrupt Enable">,
      Field<"DFLLOOB", 9, 1, ReadWriteOneToSet, "DFLL Out Of Bounds Interrupt Enable">,
      Field<"DFLLLCKF", 10, 1, ReadWriteOneToSet, "DFLL Lock Fine Interrupt Enable">,
      Field<"DFLLLCKC", 11, 1, ReadWriteOneToSet, "DFLL Lock Coarse Interrupt Enable">,
      Field<"DFLLRCS", 12, 1, ReadWriteOneToSet, "DFLL Reference Clock Stopped Interrupt Enable">,
      Field<"DPLL0LCKR", 16, 1, ReadWriteOneToSet, "DPLL0 Lock Rise Interrupt Enable">,
      Field<"DPLL0LCKF", 17, 1, ReadWriteOneToSet, "DPLL0 Lock Fall Interrupt Enable">,
      Field<"DPLL0LTO", 18, 1, ReadWriteOneToSet, "DPLL0 Lock Timeout Interrupt Enable">,
      Field<"DPLL0LDRTO", 19, 1, ReadWriteOneToSet, "DPLL0 Loop Divider Ratio Update Complete Interrupt Enable">,
      Field<"DPLL1LCKR", 24, 1, ReadWriteOneToSet, "DPLL1 Lock Rise Interrupt Enable">,
      Field<"DPLL1LCKF", 25, 1, ReadWriteOneToSet, "DPLL1 Lock Fall Interrupt Enable">,
      Field<"DPLL1LTO", 26, 1, ReadWriteOneToSet, "DPLL1 Lock Timeout Interrupt Enable">,
      Field<"DPLL1LDRTO", 27, 1, ReadWriteOneToSet, "DPLL1 Loop Divider Ratio Update Complete Interrupt Enable">,
    ], "Interrupt Enable Set">,
    Register<"INTFLAG", 0xc, 32, [
      Field<"XOSCRDY0", 0, 1, ReadWriteOneToClear, "XOSC 0 Ready">,
      Field<"XOSCRDY1", 1, 1, ReadWriteOneToClear, "XOSC 1 Ready">,
      Field<"XOSCFAIL0", 2, 1, ReadWriteOneToClear, "XOSC 0 Clock Failure Detector">,
      Field<"XOSCFAIL1", 3, 1, ReadWriteOneToClear, "XOSC 1 Clock Failure Detector">,
      Field<"DFLLRDY", 8, 1, ReadWriteOneToClear, "DFLL Ready">,
      Field<"DFLLOOB", 9, 1, ReadWriteOneToClear, "DFLL Out Of Bounds">,
      Field<"DFLLLCKF", 10, 1, ReadWriteOneToClear, "DFLL Lock Fine">,
      Field<"DFLLLCKC", 11, 1, ReadWriteOneToClear, "DFLL Lock Coarse">,
      Field<"DFLLRCS", 12, 1, ReadWriteOneToClear, "DFLL Reference Clock Stopped">,
      Field<"DPLL0LCKR", 16, 1, ReadWriteOneToClear, "DPLL0 Lock Rise">,
      Field<"DPLL0LCKF", 17, 1, ReadWriteOneToClear, "DPLL0 Lock Fall">,
      Field<"DPLL0LTO", 18, 1, ReadWriteOneToClear, "DPLL0 Lock Timeout">,
      Field<"DPLL0LDRTO", 19, 1, ReadWriteOneToClear, "DPLL0 Loop Divider Ratio Update Complete">,
      Field<"DPLL1LCKR", 24, 1, ReadWriteOneToClear, "DPLL1 Lock Rise">,
      Field<"DPLL1LCKF", 25, 1, ReadWriteOneToClear, "DPLL1 Lock Fall">,
      Field<"DPLL1LTO", 26, 1, ReadWriteOneToClear, "DPLL1 Lock Timeout">,
      Field<"DPLL1LDRTO", 27, 1, ReadWriteOneToClear, "DPLL1 Loop Divider Ratio Update Complete">,
    ], "Interrupt Flag Status and Clear">,
    Register<"STATUS", 0x10, 32, [
      Field<"XOSCRDY0", 0, 1, ReadOnly, "XOSC 0 Ready">,
      Field<"XOSCRDY1", 1, 1, ReadOnly, "XOSC 1 Ready">,
      Field<"XOSCFAIL0", 2, 1, ReadOnly, "XOSC 0 Clock Failure Detector">,
      Field<"XOSCFAIL1", 3, 1, ReadOnly, "XOSC 1 Clock Failure Detector">,
      Field<"XOSCCKSW0", 4, 1, ReadOnly, "XOSC 0 Clock Switch">,
      Field<"XOSCCKSW1", 5, 1, ReadOnly, "XOSC 1 Clock Switch">,
      Field<"DFLLRDY", 8, 1, ReadOnly, "DFLL Ready">,
      Field<"DFLLOOB", 9, 1, ReadOnly, "DFLL Out Of Bounds">,
      Field<"DFLLLCKF", 10, 1, ReadOnly, "DFLL Lock Fine">,
      Field<"DFLLLCKC", 11, 1, ReadOnly, "DFLL Lock Coarse">,
      Field<"DFLLRCS", 12, 1, ReadOnly, "DFLL Reference Clock Stopped">,
      Field<"DPLL0LCKR", 16, 1, ReadOnly, "DPLL0 Lock Rise">,
      Field<"DPLL0LCKF", 17, 1, ReadOnly, "DPLL0 Lock Fall">,
      Field<"DPLL0TO", 18, 1, ReadOnly, "DPLL0 Timeout">,
      Field<"DPLL0LDRTO", 19, 1, ReadOnly, "DPLL0 Loop Divider Ratio Update Complete">,
      Field<"DPLL1LCKR", 24, 1, ReadOnly, "DPLL1 Lock Rise">,
      Field<"DPLL1LCKF", 25, 1, ReadOnly, "DPLL1 Lock Fall">,
      Field<"DPLL1TO", 26, 1, ReadOnly, "DPLL1 Timeout">,
      Field<"DPLL1LDRTO", 27, 1, ReadOnly, "DPLL1 Loop Divider Ratio Update Complete">,
    ], "Status">,
    RepeatingRegister<"XOSCCTRL", 2, 0x14, 32, [
      Field<"ENABLE", 1, 1, ReadWrite, "Oscillator Enable">,
      Field<"XTALEN", 2, 1, ReadWrite, "Crystal Oscillator Enable">,
      Field<"RUNSTDBY", 6, 1, ReadWrite, "Run in Standby">,
      Field<"ONDEMAND", 7, 1, ReadWrite, "On Demand Control">,
      Field<"LOWBUFGAIN", 8, 1, ReadWrite, "Low Buffer Gain Enable">,
      Field<"IPTAT", 9, 2, ReadWrite, "Oscillator Current Reference">,
      Field<"IMULT", 11, 4, ReadWrite, "Oscillator Current Multiplier">,
      Field<"ENALC", 15, 1, ReadWrite, "Automatic Loop Control Enable">,
      Field<"CFDEN", 16, 1, ReadWrite, "Clock Failure Detector Enable">,
      Field<"SWBEN", 17, 1, ReadWrite, "Xosc Clock Switch Enable">,
      Field<"STARTUP", 20, 4, ReadWrite, "Start-Up Time", [ Enum<"CYCLE1", 0, "31 us">, Enum<"CYCLE2", 1, "61 us">, Enum<"CYCLE4", 2, "122 us">, Enum<"CYCLE8", 3, "244 us">, Enum<"CYCLE16", 4, "488 us">, Enum<"CYCLE32", 5, "977 us">, Enum<"CYCLE64", 6, "1953 us">, Enum<"CYCLE128", 7, "3906 us">, Enum<"CYCLE256", 8, "7813 us">, Enum<"CYCLE512", 9, "15625 us">, Enum<"CYCLE1024", 10, "31250 us">, Enum<"CYCLE2048", 11, "62500 us">, Enum<"CYCLE4096", 12, "125000 us">, Enum<"CYCLE8192", 13, "250000 us">, Enum<"CYCLE16384", 14, "500000 us">, Enum<"CYCLE32768", 15, "1000000 us"> ]>,
      Field<"CFDPRESC", 24, 4, ReadWrite, "Clock Failure Detector Prescaler", [ Enum<"DIV1", 0, "48 MHz">, Enum<"DIV2", 1, "24 MHz">, Enum<"DIV4", 2, "12 MHz">, Enum<"DIV8", 3, "6 MHz">, Enum<"DIV16", 4, "3 MHz">, Enum<"DIV32", 5, "1.5 MHz">, Enum<"DIV64", 6, "0.75 MHz">, Enum<"DIV128", 7, "0.3125 MHz"> ]>,
    ], "External Multipurpose Crystal Oscillator Control">,
    Register<"DFLLCTRLA", 0x1c, 8, [
      Field<"ENABLE", 1, 1, ReadWrite, "DFLL Enable">,
      Field<"RUNSTDBY", 6, 1, ReadWrite, "Run in Standby">,
      Field<"ONDEMAND", 7, 1, ReadWrite, "On Demand Control">,
    ], "DFLL48M Control A">,
    Register<"DFLLCTRLB", 0x20, 8, [
      Field<"MODE", 0, 1, ReadWrite, "Operating Mode Selection">,
      Field<"STABLE", 1, 1, ReadWrite, "Stable DFLL Frequency">,
      Field<"LLAW", 2, 1, ReadWrite, "Lose Lock After Wake">,
      Field<"USBCRM", 3, 1, ReadWrite, "USB Clock Recovery Mode">,
      Field<"CCDIS", 4, 1, ReadWrite, "Chill Cycle Disable">,
      Field<"QLDIS", 5, 1, ReadWrite, "Quick Lock Disable">,
      Field<"BPLCKC", 6, 1, ReadWrite, "Bypass Coarse Lock">,
      Field<"WAITLOCK", 7, 1, ReadWrite, "Wait Lock">,
    ], "DFLL48M Control B">,
    Register<"DFLLVAL", 0x24, 32, [
      Field<"FINE", 0, 8, ReadWrite, "Fine Value">,
      Field<"COARSE", 10, 6, ReadWrite, "Coarse Value">,
      Field<"DIFF", 16, 16, ReadWrite, "Multiplication Ratio Difference">,
    ], "DFLL48M Value">,
    Register<"DFLLMUL", 0x28, 32, [
      Field<"MUL", 0, 16, ReadWrite, "DFLL Multiply Factor">,
      Field<"FSTEP", 16, 8, ReadWrite, "Fine Maximum Step">,
      Field<"CSTEP", 26, 6, ReadWrite, "Coarse Maximum Step">,
    ], "DFLL48M Multiplier">,
    Register<"DFLLSYNC", 0x2c, 8, [
      Field<"ENABLE", 1, 1, ReadWrite, "ENABLE Synchronization Busy">,
      Field<"DFLLCTRLB", 2, 1, ReadWrite, "DFLLCTRLB Synchronization Busy">,
      Field<"DFLLVAL", 3, 1, ReadWrite, "DFLLVAL Synchronization Busy">,
      Field<"DFLLMUL", 4, 1, ReadWrite, "DFLLMUL Synchronization Busy">,
    ], "DFLL48M Synchronization">,
  ];
}

def OSCCTRL : PeripheralInstance<"OSCCTRL", 0x40001000, OSCCTRLPeripheral>;

#endif // _PERIPHERALS_ATSAMX5X_OSCCTRL_TD
