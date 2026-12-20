#ifndef _PERIPHERALS_ATSAMX5X_MCLK_TD
#define _PERIPHERALS_ATSAMX5X_MCLK_TD

include "base.td"

def MCLKPeripheral : PeripheralType<"MCLK", "Main Clock"> {
  let registers = [
    Register<"INTENCLR", 0x1, 8, [
      Field<"CKRDY", 0, 1, ReadWriteOneToClear, "Clock Ready Interrupt Enable">,
    ], "Interrupt Enable Clear">,
    Register<"INTENSET", 0x2, 8, [
      Field<"CKRDY", 0, 1, ReadWriteOneToSet, "Clock Ready Interrupt Enable">,
    ], "Interrupt Enable Set">,
    Register<"INTFLAG", 0x3, 8, [
      Field<"CKRDY", 0, 1, ReadWriteOneToClear, "Clock Ready">,
    ], "Interrupt Flag Status and Clear">,
    Register<"HSDIV", 0x4, 8, [
      Field<"DIV", 0, 8, ReadOnly, "CPU Clock Division Factor", [
        Enum<"DIV1", 1, "Divide by 1">,
      ]>,
    ], "HS Clock Division">,
    Register<"CPUDIV", 0x5, 8, [
      Field<"DIV", 0, 8, ReadWrite, "Low-Power Clock Division Factor", [
        Enum<"DIV1", 1, "Divide by 1">,
        Enum<"DIV2", 2, "Divide by 2">,
        Enum<"DIV4", 4, "Divide by 4">,
        Enum<"DIV8", 8, "Divide by 8">,
        Enum<"DIV16", 16, "Divide by 16">,
        Enum<"DIV32", 32, "Divide by 32">,
        Enum<"DIV64", 64, "Divide by 64">,
        Enum<"DIV128", 128, "Divide by 128">,
      ]>,
    ], "CPU Clock Division">,
    Register<"AHBMASK", 0x10, 32, [
      Field<"HPB0", 0, 1, ReadWrite, "HPB0 AHB Clock Mask">,
      Field<"HPB1", 1, 1, ReadWrite, "HPB1 AHB Clock Mask">,
      Field<"HPB2", 2, 1, ReadWrite, "HPB2 AHB Clock Mask">,
      Field<"HPB3", 3, 1, ReadWrite, "HPB3 AHB Clock Mask">,
      Field<"DSU", 4, 1, ReadWrite, "DSU AHB Clock Mask">,
      Field<"HMATRIX", 5, 1, ReadWrite, "HMATRIX AHB Clock Mask">,
      Field<"NVMCTRL", 6, 1, ReadWrite, "NVMCTRL AHB Clock Mask">,
      Field<"HSRAM", 7, 1, ReadWrite, "HSRAM AHB Clock Mask">,
      Field<"CMCC", 8, 1, ReadWrite, "CMCC AHB Clock Mask">,
      Field<"DMAC", 9, 1, ReadWrite, "DMAC AHB Clock Mask">,
      Field<"USB", 10, 1, ReadWrite, "USB AHB Clock Mask">,
      Field<"BKUPRAM", 11, 1, ReadWrite, "BKUPRAM AHB Clock Mask">,
      Field<"PAC", 12, 1, ReadWrite, "PAC AHB Clock Mask">,
      Field<"QSPI", 13, 1, ReadWrite, "QSPI AHB Clock Mask">,
      Field<"GMAC", 14, 1, ReadWrite, "GMAC AHB Clock Mask">,
      Field<"SDHC0", 15, 1, ReadWrite, "SDHC0 AHB Clock Mask">,
      Field<"SDHC1", 16, 1, ReadWrite, "SDHC1 AHB Clock Mask">,
      Field<"CAN0", 17, 1, ReadWrite, "CAN0 AHB Clock Mask">,
      Field<"CAN1", 18, 1, ReadWrite, "CAN1 AHB Clock Mask">,
      Field<"ICM", 19, 1, ReadWrite, "ICM AHB Clock Mask">,
      Field<"PUKCC", 20, 1, ReadWrite, "PUKCC AHB Clock Mask">,
      Field<"QSPI_2X", 21, 1, ReadWrite, "QSPI_2X AHB Clock Mask">,
      Field<"NVMCTRL_SMEEPROM", 22, 1, ReadWrite, "NVMCTRL_SMEEPROM AHB Clock Mask">,
      Field<"NVMCTRL_CACHE", 23, 1, ReadWrite, "NVMCTRL_CACHE AHB Clock Mask">,
    ], "AHB Mask">,
    Register<"APBAMASK", 0x14, 32, [
      Field<"PAC", 0, 1, ReadWrite, "PAC APB Clock Enable">,
      Field<"PM", 1, 1, ReadWrite, "PM APB Clock Enable">,
      Field<"MCLK", 2, 1, ReadWrite, "MCLK APB Clock Enable">,
      Field<"RSTC", 3, 1, ReadWrite, "RSTC APB Clock Enable">,
      Field<"OSCCTRL", 4, 1, ReadWrite, "OSCCTRL APB Clock Enable">,
      Field<"OSC32KCTRL", 5, 1, ReadWrite, "OSC32KCTRL APB Clock Enable">,
      Field<"SUPC", 6, 1, ReadWrite, "SUPC APB Clock Enable">,
      Field<"GCLK", 7, 1, ReadWrite, "GCLK APB Clock Enable">,
      Field<"WDT", 8, 1, ReadWrite, "WDT APB Clock Enable">,
      Field<"RTC", 9, 1, ReadWrite, "RTC APB Clock Enable">,
      Field<"EIC", 10, 1, ReadWrite, "EIC APB Clock Enable">,
      Field<"FREQM", 11, 1, ReadWrite, "FREQM APB Clock Enable">,
      Field<"SERCOM0", 12, 1, ReadWrite, "SERCOM0 APB Clock Enable">,
      Field<"SERCOM1", 13, 1, ReadWrite, "SERCOM1 APB Clock Enable">,
      Field<"TC0", 14, 1, ReadWrite, "TC0 APB Clock Enable">,
      Field<"TC1", 15, 1, ReadWrite, "TC1 APB Clock Enable">,
    ], "APBA Mask">,
    Register<"APBBMASK", 0x18, 32, [
      Field<"USB", 0, 1, ReadWrite, "USB APB Clock Enable">,
      Field<"DSU", 1, 1, ReadWrite, "DSU APB Clock Enable">,
      Field<"NVMCTRL", 2, 1, ReadWrite, "NVMCTRL APB Clock Enable">,
      Field<"PORT", 4, 1, ReadWrite, "PORT APB Clock Enable">,
      Field<"HMATRIX", 6, 1, ReadWrite, "HMATRIX APB Clock Enable">,
      Field<"EVSYS", 7, 1, ReadWrite, "EVSYS APB Clock Enable">,
      Field<"SERCOM2", 9, 1, ReadWrite, "SERCOM2 APB Clock Enable">,
      Field<"SERCOM3", 10, 1, ReadWrite, "SERCOM3 APB Clock Enable">,
      Field<"TCC0", 11, 1, ReadWrite, "TCC0 APB Clock Enable">,
      Field<"TCC1", 12, 1, ReadWrite, "TCC1 APB Clock Enable">,
      Field<"TC2", 13, 1, ReadWrite, "TC2 APB Clock Enable">,
      Field<"TC3", 14, 1, ReadWrite, "TC3 APB Clock Enable">,
      Field<"RAMECC", 16, 1, ReadWrite, "RAMECC APB Clock Enable">,
    ], "APBB Mask">,
    Register<"APBCMASK", 0x1c, 32, [
      Field<"GMAC", 2, 1, ReadWrite, "GMAC APB Clock Enable">,
      Field<"TCC2", 3, 1, ReadWrite, "TCC2 APB Clock Enable">,
      Field<"TCC3", 4, 1, ReadWrite, "TCC3 APB Clock Enable">,
      Field<"TC4", 5, 1, ReadWrite, "TC4 APB Clock Enable">,
      Field<"TC5", 6, 1, ReadWrite, "TC5 APB Clock Enable">,
      Field<"PDEC", 7, 1, ReadWrite, "PDEC APB Clock Enable">,
      Field<"AC", 8, 1, ReadWrite, "AC APB Clock Enable">,
      Field<"AES", 9, 1, ReadWrite, "AES APB Clock Enable">,
      Field<"TRNG", 10, 1, ReadWrite, "TRNG APB Clock Enable">,
      Field<"ICM", 11, 1, ReadWrite, "ICM APB Clock Enable">,
      Field<"QSPI", 13, 1, ReadWrite, "QSPI APB Clock Enable">,
      Field<"CCL", 14, 1, ReadWrite, "CCL APB Clock Enable">,
    ], "APBC Mask">,
    Register<"APBDMASK", 0x20, 32, [
      Field<"SERCOM4", 0, 1, ReadWrite, "SERCOM4 APB Clock Enable">,
      Field<"SERCOM5", 1, 1, ReadWrite, "SERCOM5 APB Clock Enable">,
      Field<"SERCOM6", 2, 1, ReadWrite, "SERCOM6 APB Clock Enable">,
      Field<"SERCOM7", 3, 1, ReadWrite, "SERCOM7 APB Clock Enable">,
      Field<"TCC4", 4, 1, ReadWrite, "TCC4 APB Clock Enable">,
      Field<"TC6", 5, 1, ReadWrite, "TC6 APB Clock Enable">,
      Field<"TC7", 6, 1, ReadWrite, "TC7 APB Clock Enable">,
      Field<"ADC0", 7, 1, ReadWrite, "ADC0 APB Clock Enable">,
      Field<"ADC1", 8, 1, ReadWrite, "ADC1 APB Clock Enable">,
      Field<"DAC", 9, 1, ReadWrite, "DAC APB Clock Enable">,
      Field<"I2S", 10, 1, ReadWrite, "I2S APB Clock Enable">,
      Field<"PCC", 11, 1, ReadWrite, "PCC APB Clock Enable">,
    ], "APBD Mask">,
  ];
}

def MCLK : PeripheralInstance<"MCLK", 0x40000800, MCLKPeripheral>;

#endif // _PERIPHERALS_ATSAMX5X_MCLK_TD
