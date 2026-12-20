#ifndef _PERIPHERALS_ATSAMD21_PM_TD
#define _PERIPHERALS_ATSAMD21_PM_TD

include "base.td"

def PMPeripheral : PeripheralType<"PM", "Power Manager"> {
  let registers = [
    Register<"CTRL", 0x0, 8, [], "Control">,
    Register<"SLEEP", 0x1, 8, [
      Field<"IDLE", 0, 2, ReadWrite, "Idle Mode Configuration", [
        Enum<"CPU", 0, "The CPU clock domain is stopped">,
        Enum<"AHB", 1, "The CPU and AHB clock domains are stopped">,
        Enum<"APB", 2, "The CPU, AHB and APB clock domains are stopped">,
      ]>,
    ], "Sleep Mode">,
    Register<"CPUSEL", 0x8, 8, [
      Field<"CPUDIV", 0, 3, ReadWrite, "CPU Prescaler Selection", [
        Enum<"DIV1", 0, "Divide by 1">,
        Enum<"DIV2", 1, "Divide by 2">,
        Enum<"DIV4", 2, "Divide by 4">,
        Enum<"DIV8", 3, "Divide by 8">,
        Enum<"DIV16", 4, "Divide by 16">,
        Enum<"DIV32", 5, "Divide by 32">,
        Enum<"DIV64", 6, "Divide by 64">,
        Enum<"DIV128", 7, "Divide by 128">,
      ]>,
    ], "CPU Clock Select">,
    Register<"APBASEL", 0x9, 8, [
      Field<"APBADIV", 0, 3, ReadWrite, "APBA Prescaler Selection", [
        Enum<"DIV1", 0, "Divide by 1">,
        Enum<"DIV2", 1, "Divide by 2">,
        Enum<"DIV4", 2, "Divide by 4">,
        Enum<"DIV8", 3, "Divide by 8">,
        Enum<"DIV16", 4, "Divide by 16">,
        Enum<"DIV32", 5, "Divide by 32">,
        Enum<"DIV64", 6, "Divide by 64">,
        Enum<"DIV128", 7, "Divide by 128">,
      ]>,
    ], "APBA Clock Select">,
    Register<"APBBSEL", 0xa, 8, [
      Field<"APBBDIV", 0, 3, ReadWrite, "APBB Prescaler Selection", [
        Enum<"DIV1", 0, "Divide by 1">,
        Enum<"DIV2", 1, "Divide by 2">,
        Enum<"DIV4", 2, "Divide by 4">,
        Enum<"DIV8", 3, "Divide by 8">,
        Enum<"DIV16", 4, "Divide by 16">,
        Enum<"DIV32", 5, "Divide by 32">,
        Enum<"DIV64", 6, "Divide by 64">,
        Enum<"DIV128", 7, "Divide by 128">,
      ]>,
    ], "APBB Clock Select">,
    Register<"APBCSEL", 0xb, 8, [
      Field<"APBCDIV", 0, 3, ReadWrite, "APBC Prescaler Selection", [
        Enum<"DIV1", 0, "Divide by 1">,
        Enum<"DIV2", 1, "Divide by 2">,
        Enum<"DIV4", 2, "Divide by 4">,
        Enum<"DIV8", 3, "Divide by 8">,
        Enum<"DIV16", 4, "Divide by 16">,
        Enum<"DIV32", 5, "Divide by 32">,
        Enum<"DIV64", 6, "Divide by 64">,
        Enum<"DIV128", 7, "Divide by 128">,
      ]>,
    ], "APBC Clock Select">,
    Register<"AHBMASK", 0x14, 32, [
      Field<"HPB0", 0, 1, ReadWrite, "HPB0 AHB Clock Mask">,
      Field<"HPB1", 1, 1, ReadWrite, "HPB1 AHB Clock Mask">,
      Field<"HPB2", 2, 1, ReadWrite, "HPB2 AHB Clock Mask">,
      Field<"DSU", 3, 1, ReadWrite, "DSU AHB Clock Mask">,
      Field<"NVMCTRL", 4, 1, ReadWrite, "NVMCTRL AHB Clock Mask">,
      Field<"DMAC", 5, 1, ReadWrite, "DMAC AHB Clock Mask">,
      Field<"USB", 6, 1, ReadWrite, "USB AHB Clock Mask">,
    ], "AHB Mask">,
    Register<"APBAMASK", 0x18, 32, [
      Field<"PAC0", 0, 1, ReadWrite, "PAC0 APB Clock Enable">,
      Field<"PM", 1, 1, ReadWrite, "PM APB Clock Enable">,
      Field<"SYSCTRL", 2, 1, ReadWrite, "SYSCTRL APB Clock Enable">,
      Field<"GCLK", 3, 1, ReadWrite, "GCLK APB Clock Enable">,
      Field<"WDT", 4, 1, ReadWrite, "WDT APB Clock Enable">,
      Field<"RTC", 5, 1, ReadWrite, "RTC APB Clock Enable">,
      Field<"EIC", 6, 1, ReadWrite, "EIC APB Clock Enable">,
    ], "APBA Mask">,
    Register<"APBBMASK", 0x1c, 32, [
      Field<"PAC1", 0, 1, ReadWrite, "PAC1 APB Clock Enable">,
      Field<"DSU", 1, 1, ReadWrite, "DSU APB Clock Enable">,
      Field<"NVMCTRL", 2, 1, ReadWrite, "NVMCTRL APB Clock Enable">,
      Field<"PORT", 3, 1, ReadWrite, "PORT APB Clock Enable">,
      Field<"DMAC", 4, 1, ReadWrite, "DMAC APB Clock Enable">,
      Field<"USB", 5, 1, ReadWrite, "USB APB Clock Enable">,
      Field<"HMATRIX", 6, 1, ReadWrite, "HMATRIX APB Clock Enable">,
    ], "APBB Mask">,
    Register<"APBCMASK", 0x20, 32, [
      Field<"PAC2", 0, 1, ReadWrite, "PAC2 APB Clock Enable">,
      Field<"EVSYS", 1, 1, ReadWrite, "EVSYS APB Clock Enable">,
      Field<"SERCOM0", 2, 1, ReadWrite, "SERCOM0 APB Clock Enable">,
      Field<"SERCOM1", 3, 1, ReadWrite, "SERCOM1 APB Clock Enable">,
      Field<"SERCOM2", 4, 1, ReadWrite, "SERCOM2 APB Clock Enable">,
      Field<"SERCOM3", 5, 1, ReadWrite, "SERCOM3 APB Clock Enable">,
      Field<"SERCOM4", 6, 1, ReadWrite, "SERCOM4 APB Clock Enable">,
      Field<"SERCOM5", 7, 1, ReadWrite, "SERCOM5 APB Clock Enable">,
      Field<"TCC0", 8, 1, ReadWrite, "TCC0 APB Clock Enable">,
      Field<"TCC1", 9, 1, ReadWrite, "TCC1 APB Clock Enable">,
      Field<"TCC2", 10, 1, ReadWrite, "TCC2 APB Clock Enable">,
      Field<"TC3", 11, 1, ReadWrite, "TC3 APB Clock Enable">,
      Field<"TC4", 12, 1, ReadWrite, "TC4 APB Clock Enable">,
      Field<"TC5", 13, 1, ReadWrite, "TC5 APB Clock Enable">,
      Field<"TC6", 14, 1, ReadWrite, "TC6 APB Clock Enable">,
      Field<"TC7", 15, 1, ReadWrite, "TC7 APB Clock Enable">,
      Field<"ADC", 16, 1, ReadWrite, "ADC APB Clock Enable">,
      Field<"AC", 17, 1, ReadWrite, "AC APB Clock Enable">,
      Field<"DAC", 18, 1, ReadWrite, "DAC APB Clock Enable">,
      Field<"PTC", 19, 1, ReadWrite, "PTC APB Clock Enable">,
      Field<"I2S", 20, 1, ReadWrite, "I2S APB Clock Enable">,
    ], "APBC Mask">,
    Register<"INTENCLR", 0x34, 8, [
      Field<"CKRDY", 0, 1, ReadWriteOneToClear, "Clock Ready Interrupt Enable">,
    ], "Interrupt Enable Clear">,
    Register<"INTENSET", 0x35, 8, [
      Field<"CKRDY", 0, 1, ReadWriteOneToSet, "Clock Ready Interrupt Enable">,
    ], "Interrupt Enable Set">,
    Register<"INTFLAG", 0x36, 8, [
      Field<"CKRDY", 0, 1, ReadWriteOneToClear, "Clock Ready">,
    ], "Interrupt Flag Status and Clear">,
    Register<"RCAUSE", 0x38, 8, [
      Field<"POR", 0, 1, ReadOnly, "Power On Reset">,
      Field<"BOD12", 1, 1, ReadOnly, "Brown Out 12 Detector Reset">,
      Field<"BOD33", 2, 1, ReadOnly, "Brown Out 33 Detector Reset">,
      Field<"EXT", 4, 1, ReadOnly, "External Reset">,
      Field<"WDT", 5, 1, ReadOnly, "Watchdog Reset">,
      Field<"SYST", 6, 1, ReadOnly, "System Reset Request">,
    ], "Reset Cause">,
  ];
}

def PM : PeripheralInstance<"PM", 0x40000400, PMPeripheral>;

#endif // _PERIPHERALS_ATSAMD21_PM_TD
