#ifndef _PERIPHERALS_IOMUXC_TD
#define _PERIPHERALS_IOMUXC_TD

include "base.td"

def IOMUXCPeripheral : PeripheralType<"IOMUXC", "IOMUXC"> {
  let accessWidth = 32;
  let registers = [
    Register<"SW_MUX_CTL_PAD_GPIO_EMC_00", 0x14, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: SEMC_DATA00 of instance: semc">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXPWM4_PWMA00 of instance: flexpwm4">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPSPI2_SCK of instance: lpspi2">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: XBAR1_XBAR_IN02 of instance: xbar1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXIO1_FLEXIO00 of instance: flexio1">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO4_IO00 of instance: gpio4">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_EMC_00">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_EMC_00 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_EMC_01", 0x18, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: SEMC_DATA01 of instance: semc">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXPWM4_PWMB00 of instance: flexpwm4">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPSPI2_PCS0 of instance: lpspi2">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: XBAR1_IN03 of instance: xbar1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXIO1_FLEXIO01 of instance: flexio1">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO4_IO01 of instance: gpio4">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_EMC_01">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_EMC_01 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_EMC_02", 0x1c, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: SEMC_DATA02 of instance: semc">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXPWM4_PWMA01 of instance: flexpwm4">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPSPI2_SDO of instance: lpspi2">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: XBAR1_INOUT04 of instance: xbar1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXIO1_FLEXIO02 of instance: flexio1">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO4_IO02 of instance: gpio4">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_EMC_02">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_EMC_02 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_EMC_03", 0x20, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: SEMC_DATA03 of instance: semc">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXPWM4_PWMB01 of instance: flexpwm4">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPSPI2_SDI of instance: lpspi2">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: XBAR1_INOUT05 of instance: xbar1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXIO1_FLEXIO03 of instance: flexio1">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO4_IO03 of instance: gpio4">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_EMC_03">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_EMC_03 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_EMC_04", 0x24, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: SEMC_DATA04 of instance: semc">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXPWM4_PWMA02 of instance: flexpwm4">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: SAI2_TX_DATA of instance: sai2">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: XBAR1_INOUT06 of instance: xbar1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXIO1_FLEXIO04 of instance: flexio1">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO4_IO04 of instance: gpio4">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_EMC_04">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_EMC_04 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_EMC_05", 0x28, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: SEMC_DATA05 of instance: semc">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXPWM4_PWMB02 of instance: flexpwm4">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: SAI2_TX_SYNC of instance: sai2">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: XBAR1_INOUT07 of instance: xbar1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXIO1_FLEXIO05 of instance: flexio1">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO4_IO05 of instance: gpio4">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_EMC_05">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_EMC_05 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_EMC_06", 0x2c, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: SEMC_DATA06 of instance: semc">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXPWM2_PWMA00 of instance: flexpwm2">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: SAI2_TX_BCLK of instance: sai2">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: XBAR1_INOUT08 of instance: xbar1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXIO1_FLEXIO06 of instance: flexio1">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO4_IO06 of instance: gpio4">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_EMC_06">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_EMC_06 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_EMC_07", 0x30, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: SEMC_DATA07 of instance: semc">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXPWM2_PWMB00 of instance: flexpwm2">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: SAI2_MCLK of instance: sai2">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: XBAR1_INOUT09 of instance: xbar1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXIO1_FLEXIO07 of instance: flexio1">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO4_IO07 of instance: gpio4">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_EMC_07">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_EMC_07 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_EMC_08", 0x34, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: SEMC_DM00 of instance: semc">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXPWM2_PWMA01 of instance: flexpwm2">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: SAI2_RX_DATA of instance: sai2">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: XBAR1_INOUT17 of instance: xbar1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXIO1_FLEXIO08 of instance: flexio1">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO4_IO08 of instance: gpio4">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_EMC_08">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_EMC_08 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_EMC_09", 0x38, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: SEMC_ADDR00 of instance: semc">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXPWM2_PWMB01 of instance: flexpwm2">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: SAI2_RX_SYNC of instance: sai2">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: FLEXCAN2_TX of instance: flexcan2">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXIO1_FLEXIO09 of instance: flexio1">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO4_IO09 of instance: gpio4">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: FLEXSPI2_B_SS1_B of instance: flexspi2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_EMC_09">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_EMC_09 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_EMC_10", 0x3c, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: SEMC_ADDR01 of instance: semc">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXPWM2_PWMA02 of instance: flexpwm2">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: SAI2_RX_BCLK of instance: sai2">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: FLEXCAN2_RX of instance: flexcan2">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXIO1_FLEXIO10 of instance: flexio1">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO4_IO10 of instance: gpio4">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: FLEXSPI2_B_SS0_B of instance: flexspi2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_EMC_10">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_EMC_10 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_EMC_11", 0x40, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: SEMC_ADDR02 of instance: semc">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXPWM2_PWMB02 of instance: flexpwm2">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPI2C4_SDA of instance: lpi2c4">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: USDHC2_RESET_B of instance: usdhc2">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXIO1_FLEXIO11 of instance: flexio1">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO4_IO11 of instance: gpio4">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: FLEXSPI2_B_DQS of instance: flexspi2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_EMC_11">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_EMC_11 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_EMC_12", 0x44, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: SEMC_ADDR03 of instance: semc">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: XBAR1_IN24 of instance: xbar1">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPI2C4_SCL of instance: lpi2c4">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: USDHC1_WP of instance: usdhc1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXPWM1_PWMA03 of instance: flexpwm1">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO4_IO12 of instance: gpio4">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: FLEXSPI2_B_SCLK of instance: flexspi2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_EMC_12">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_EMC_12 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_EMC_13", 0x48, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: SEMC_ADDR04 of instance: semc">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: XBAR1_IN25 of instance: xbar1">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPUART3_TX of instance: lpuart3">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: MQS_RIGHT of instance: mqs">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXPWM1_PWMB03 of instance: flexpwm1">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO4_IO13 of instance: gpio4">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: FLEXSPI2_B_DATA00 of instance: flexspi2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_EMC_13">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_EMC_13 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_EMC_14", 0x4c, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: SEMC_ADDR05 of instance: semc">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: XBAR1_INOUT19 of instance: xbar1">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPUART3_RX of instance: lpuart3">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: MQS_LEFT of instance: mqs">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: LPSPI2_PCS1 of instance: lpspi2">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO4_IO14 of instance: gpio4">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: FLEXSPI2_B_DATA01 of instance: flexspi2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_EMC_14">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_EMC_14 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_EMC_15", 0x50, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: SEMC_ADDR06 of instance: semc">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: XBAR1_IN20 of instance: xbar1">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPUART3_CTS_B of instance: lpuart3">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: SPDIF_OUT of instance: spdif">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: QTIMER3_TIMER0 of instance: qtimer3">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO4_IO15 of instance: gpio4">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: FLEXSPI2_B_DATA02 of instance: flexspi2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_EMC_15">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_EMC_15 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_EMC_16", 0x54, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: SEMC_ADDR07 of instance: semc">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: XBAR1_IN21 of instance: xbar1">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPUART3_RTS_B of instance: lpuart3">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: SPDIF_IN of instance: spdif">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: QTIMER3_TIMER1 of instance: qtimer3">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO4_IO16 of instance: gpio4">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: FLEXSPI2_B_DATA03 of instance: flexspi2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_EMC_16">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_EMC_16 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_EMC_17", 0x58, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: SEMC_ADDR08 of instance: semc">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXPWM4_PWMA03 of instance: flexpwm4">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPUART4_CTS_B of instance: lpuart4">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: FLEXCAN1_TX of instance: flexcan1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: QTIMER3_TIMER2 of instance: qtimer3">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO4_IO17 of instance: gpio4">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_EMC_17">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_EMC_17 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_EMC_18", 0x5c, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: SEMC_ADDR09 of instance: semc">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXPWM4_PWMB03 of instance: flexpwm4">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPUART4_RTS_B of instance: lpuart4">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: FLEXCAN1_RX of instance: flexcan1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: QTIMER3_TIMER3 of instance: qtimer3">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO4_IO18 of instance: gpio4">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: SNVS_VIO_5_CTL of instance: snvs_hp">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_EMC_18">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_EMC_18 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_EMC_19", 0x60, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: SEMC_ADDR11 of instance: semc">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXPWM2_PWMA03 of instance: flexpwm2">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPUART4_TX of instance: lpuart4">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: ENET_RDATA01 of instance: enet">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: QTIMER2_TIMER0 of instance: qtimer2">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO4_IO19 of instance: gpio4">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: SNVS_VIO_5 of instance: snvs_hp">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_EMC_19">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_EMC_19 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_EMC_20", 0x64, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: SEMC_ADDR12 of instance: semc">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXPWM2_PWMB03 of instance: flexpwm2">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPUART4_RX of instance: lpuart4">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: ENET_RDATA00 of instance: enet">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: QTIMER2_TIMER1 of instance: qtimer2">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO4_IO20 of instance: gpio4">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_EMC_20">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_EMC_20 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_EMC_21", 0x68, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: SEMC_BA0 of instance: semc">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXPWM3_PWMA03 of instance: flexpwm3">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPI2C3_SDA of instance: lpi2c3">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: ENET_TDATA01 of instance: enet">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: QTIMER2_TIMER2 of instance: qtimer2">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO4_IO21 of instance: gpio4">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_EMC_21">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_EMC_21 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_EMC_22", 0x6c, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: SEMC_BA1 of instance: semc">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXPWM3_PWMB03 of instance: flexpwm3">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPI2C3_SCL of instance: lpi2c3">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: ENET_TDATA00 of instance: enet">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: QTIMER2_TIMER3 of instance: qtimer2">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO4_IO22 of instance: gpio4">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: FLEXSPI2_A_SS1_B of instance: flexspi2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_EMC_22">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_EMC_22 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_EMC_23", 0x70, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: SEMC_ADDR10 of instance: semc">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXPWM1_PWMA00 of instance: flexpwm1">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPUART5_TX of instance: lpuart5">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: ENET_RX_EN of instance: enet">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: GPT1_CAPTURE2 of instance: gpt1">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO4_IO23 of instance: gpio4">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: FLEXSPI2_A_DQS of instance: flexspi2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_EMC_23">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_EMC_23 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_EMC_24", 0x74, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: SEMC_CAS of instance: semc">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXPWM1_PWMB00 of instance: flexpwm1">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPUART5_RX of instance: lpuart5">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: ENET_TX_EN of instance: enet">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: GPT1_CAPTURE1 of instance: gpt1">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO4_IO24 of instance: gpio4">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: FLEXSPI2_A_SS0_B of instance: flexspi2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_EMC_24">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_EMC_24 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_EMC_25", 0x78, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: SEMC_RAS of instance: semc">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXPWM1_PWMA01 of instance: flexpwm1">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPUART6_TX of instance: lpuart6">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: ENET_TX_CLK of instance: enet">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: ENET_REF_CLK of instance: enet">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO4_IO25 of instance: gpio4">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: FLEXSPI2_A_SCLK of instance: flexspi2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_EMC_25">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_EMC_25 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_EMC_26", 0x7c, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: SEMC_CLK of instance: semc">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXPWM1_PWMB01 of instance: flexpwm1">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPUART6_RX of instance: lpuart6">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: ENET_RX_ER of instance: enet">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXIO1_FLEXIO12 of instance: flexio1">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO4_IO26 of instance: gpio4">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: FLEXSPI2_A_DATA00 of instance: flexspi2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_EMC_26">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_EMC_26 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_EMC_27", 0x80, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: SEMC_CKE of instance: semc">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXPWM1_PWMA02 of instance: flexpwm1">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPUART5_RTS_B of instance: lpuart5">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: LPSPI1_SCK of instance: lpspi1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXIO1_FLEXIO13 of instance: flexio1">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO4_IO27 of instance: gpio4">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: FLEXSPI2_A_DATA01 of instance: flexspi2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_EMC_27">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_EMC_27 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_EMC_28", 0x84, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: SEMC_WE of instance: semc">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXPWM1_PWMB02 of instance: flexpwm1">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPUART5_CTS_B of instance: lpuart5">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: LPSPI1_SDO of instance: lpspi1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXIO1_FLEXIO14 of instance: flexio1">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO4_IO28 of instance: gpio4">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: FLEXSPI2_A_DATA02 of instance: flexspi2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_EMC_28">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_EMC_28 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_EMC_29", 0x88, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: SEMC_CS0 of instance: semc">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXPWM3_PWMA00 of instance: flexpwm3">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPUART6_RTS_B of instance: lpuart6">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: LPSPI1_SDI of instance: lpspi1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXIO1_FLEXIO15 of instance: flexio1">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO4_IO29 of instance: gpio4">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: FLEXSPI2_A_DATA03 of instance: flexspi2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_EMC_29">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_EMC_29 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_EMC_30", 0x8c, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: SEMC_DATA08 of instance: semc">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXPWM3_PWMB00 of instance: flexpwm3">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPUART6_CTS_B of instance: lpuart6">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: LPSPI1_PCS0 of instance: lpspi1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: CSI_DATA23 of instance: csi">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO4_IO30 of instance: gpio4">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: ENET2_TDATA00 of instance: enet2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_EMC_30">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_EMC_30 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_EMC_31", 0x90, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: SEMC_DATA09 of instance: semc">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXPWM3_PWMA01 of instance: flexpwm3">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPUART7_TX of instance: lpuart7">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: LPSPI1_PCS1 of instance: lpspi1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: CSI_DATA22 of instance: csi">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO4_IO31 of instance: gpio4">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: ENET2_TDATA01 of instance: enet2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_EMC_31">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_EMC_31 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_EMC_32", 0x94, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: SEMC_DATA10 of instance: semc">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXPWM3_PWMB01 of instance: flexpwm3">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPUART7_RX of instance: lpuart7">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: CCM_PMIC_RDY of instance: ccm">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: CSI_DATA21 of instance: csi">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO3_IO18 of instance: gpio3">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: ENET2_TX_EN of instance: enet2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_EMC_32">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_EMC_32 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_EMC_33", 0x98, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: SEMC_DATA11 of instance: semc">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXPWM3_PWMA02 of instance: flexpwm3">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: USDHC1_RESET_B of instance: usdhc1">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: SAI3_RX_DATA of instance: sai3">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: CSI_DATA20 of instance: csi">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO3_IO19 of instance: gpio3">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: ENET2_TX_CLK of instance: enet2">,
        Enum<"ALT9", 9, "Select mux mode: ALT9 mux port: ENET2_REF_CLK2 of instance: enet2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_EMC_33">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_EMC_33 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_EMC_34", 0x9c, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: SEMC_DATA12 of instance: semc">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXPWM3_PWMB02 of instance: flexpwm3">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: USDHC1_VSELECT of instance: usdhc1">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: SAI3_RX_SYNC of instance: sai3">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: CSI_DATA19 of instance: csi">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO3_IO20 of instance: gpio3">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: ENET2_RX_ER of instance: enet2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_EMC_34">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_EMC_34 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_EMC_35", 0xa0, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: SEMC_DATA13 of instance: semc">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: XBAR1_INOUT18 of instance: xbar1">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: GPT1_COMPARE1 of instance: gpt1">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: SAI3_RX_BCLK of instance: sai3">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: CSI_DATA18 of instance: csi">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO3_IO21 of instance: gpio3">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: USDHC1_CD_B of instance: usdhc1">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: ENET2_RDATA00 of instance: enet2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_EMC_35">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_EMC_35 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_EMC_36", 0xa4, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: SEMC_DATA14 of instance: semc">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: XBAR1_IN22 of instance: xbar1">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: GPT1_COMPARE2 of instance: gpt1">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: SAI3_TX_DATA of instance: sai3">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: CSI_DATA17 of instance: csi">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO3_IO22 of instance: gpio3">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: USDHC1_WP of instance: usdhc1">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: ENET2_RDATA01 of instance: enet2">,
        Enum<"ALT9", 9, "Select mux mode: ALT9 mux port: FLEXCAN3_TX of instance: flexcan3/canfd">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_EMC_36">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_EMC_36 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_EMC_37", 0xa8, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: SEMC_DATA15 of instance: semc">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: XBAR1_IN23 of instance: xbar1">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: GPT1_COMPARE3 of instance: gpt1">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: SAI3_MCLK of instance: sai3">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: CSI_DATA16 of instance: csi">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO3_IO23 of instance: gpio3">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: USDHC2_WP of instance: usdhc2">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: ENET2_RX_EN of instance: enet2">,
        Enum<"ALT9", 9, "Select mux mode: ALT9 mux port: FLEXCAN3_RX of instance: flexcan3/canfd">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_EMC_37">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_EMC_37 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_EMC_38", 0xac, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: SEMC_DM01 of instance: semc">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXPWM1_PWMA03 of instance: flexpwm1">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPUART8_TX of instance: lpuart8">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: SAI3_TX_BCLK of instance: sai3">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: CSI_FIELD of instance: csi">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO3_IO24 of instance: gpio3">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: USDHC2_VSELECT of instance: usdhc2">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: ENET2_MDC of instance: enet2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_EMC_38">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_EMC_38 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_EMC_39", 0xb0, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: SEMC_DQS of instance: semc">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXPWM1_PWMB03 of instance: flexpwm1">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPUART8_RX of instance: lpuart8">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: SAI3_TX_SYNC of instance: sai3">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: WDOG1_WDOG_B of instance: wdog1">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO3_IO25 of instance: gpio3">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: USDHC2_CD_B of instance: usdhc2">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: ENET2_MDIO of instance: enet2">,
        Enum<"ALT9", 9, "Select mux mode: ALT9 mux port: SEMC_DQS4 of instance: semc">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_EMC_39">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_EMC_39 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_EMC_40", 0xb4, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: SEMC_RDY of instance: semc">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: GPT2_CAPTURE2 of instance: gpt2">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPSPI1_PCS2 of instance: lpspi1">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: USB_OTG2_OC of instance: usb">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: ENET_MDC of instance: enet">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO3_IO26 of instance: gpio3">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: USDHC2_RESET_B of instance: usdhc2">,
        Enum<"ALT9", 9, "Select mux mode: ALT9 mux port: SEMC_CLK5 of instance: semc">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_EMC_40">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_EMC_40 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_EMC_41", 0xb8, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: SEMC_CSX00 of instance: semc">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: GPT2_CAPTURE1 of instance: gpt2">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPSPI1_PCS3 of instance: lpspi1">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: USB_OTG2_PWR of instance: usb">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: ENET_MDIO of instance: enet">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO3_IO27 of instance: gpio3">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: USDHC1_VSELECT of instance: usdhc1">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_EMC_41">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_EMC_41 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_AD_B0_00", 0xbc, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: FLEXPWM2_PWMA03 of instance: flexpwm2">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: XBAR1_INOUT14 of instance: xbar1">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: REF_CLK_32K of instance: xtalosc">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: USB_OTG2_ID of instance: usb">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: LPI2C1_SCLS of instance: lpi2c1">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO1_IO00 of instance: gpio1">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: USDHC1_RESET_B of instance: usdhc1">,
        Enum<"ALT7", 7, "Select mux mode: ALT7 mux port: LPSPI3_SCK of instance: lpspi3">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_AD_B0_00">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_AD_B0_00 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_AD_B0_01", 0xc0, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: FLEXPWM2_PWMB03 of instance: flexpwm2">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: XBAR1_INOUT15 of instance: xbar1">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: REF_CLK_24M of instance: anatop">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: USB_OTG1_ID of instance: anatop">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: LPI2C1_SDAS of instance: lpi2c1">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO1_IO01 of instance: gpio1">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: EWM_OUT_B of instance: ewm">,
        Enum<"ALT7", 7, "Select mux mode: ALT7 mux port: LPSPI3_SDO of instance: lpspi3">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_AD_B0_01">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_AD_B0_01 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_AD_B0_02", 0xc4, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: FLEXCAN2_TX of instance: flexcan2">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: XBAR1_INOUT16 of instance: xbar1">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPUART6_TX of instance: lpuart6">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: USB_OTG1_PWR of instance: usb">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXPWM1_PWMX00 of instance: flexpwm1">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO1_IO02 of instance: gpio1">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: LPI2C1_HREQ of instance: lpi2c1">,
        Enum<"ALT7", 7, "Select mux mode: ALT7 mux port: LPSPI3_SDI of instance: lpspi3">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_AD_B0_02">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_AD_B0_02 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_AD_B0_03", 0xc8, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: FLEXCAN2_RX of instance: flexcan2">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: XBAR1_INOUT17 of instance: xbar1">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPUART6_RX of instance: lpuart6">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: USB_OTG1_OC of instance: usb">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXPWM1_PWMX01 of instance: flexpwm1">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO1_IO03 of instance: gpio1">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: REF_CLK_24M of instance: anatop">,
        Enum<"ALT7", 7, "Select mux mode: ALT7 mux port: LPSPI3_PCS0 of instance: lpspi3">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_AD_B0_03">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_AD_B0_03 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_AD_B0_04", 0xcc, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: SRC_BOOT_MODE00 of instance: src">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: MQS_RIGHT of instance: mqs">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: ENET_TX_DATA03 of instance: enet">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: SAI2_TX_SYNC of instance: sai2">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: CSI_DATA09 of instance: csi">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO1_IO04 of instance: gpio1">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: PIT_TRIGGER00 of instance: pit">,
        Enum<"ALT7", 7, "Select mux mode: ALT7 mux port: LPSPI3_PCS1 of instance: lpspi3">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_AD_B0_04">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_AD_B0_04 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_AD_B0_05", 0xd0, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: SRC_BOOT_MODE01 of instance: src">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: MQS_LEFT of instance: mqs">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: ENET_TX_DATA02 of instance: enet">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: SAI2_TX_BCLK of instance: sai2">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: CSI_DATA08 of instance: csi">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO1_IO05 of instance: gpio1">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: XBAR1_INOUT17 of instance: xbar1">,
        Enum<"ALT7", 7, "Select mux mode: ALT7 mux port: LPSPI3_PCS2 of instance: lpspi3">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_AD_B0_05">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_AD_B0_05 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_AD_B0_06", 0xd4, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: JTAG_TMS of instance: jtag_mux">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: GPT2_COMPARE1 of instance: gpt2">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: ENET_RX_CLK of instance: enet">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: SAI2_RX_BCLK of instance: sai2">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: CSI_DATA07 of instance: csi">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO1_IO06 of instance: gpio1">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: XBAR1_INOUT18 of instance: xbar1">,
        Enum<"ALT7", 7, "Select mux mode: ALT7 mux port: LPSPI3_PCS3 of instance: lpspi3">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_AD_B0_06">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_AD_B0_06 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_AD_B0_07", 0xd8, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: JTAG_TCK of instance: jtag_mux">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: GPT2_COMPARE2 of instance: gpt2">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: ENET_TX_ER of instance: enet">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: SAI2_RX_SYNC of instance: sai2">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: CSI_DATA06 of instance: csi">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO1_IO07 of instance: gpio1">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: XBAR1_INOUT19 of instance: xbar1">,
        Enum<"ALT7", 7, "Select mux mode: ALT7 mux port: ENET_1588_EVENT3_OUT of instance: enet">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_AD_B0_07">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_AD_B0_07 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_AD_B0_08", 0xdc, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: JTAG_MOD of instance: jtag_mux">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: GPT2_COMPARE3 of instance: gpt2">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: ENET_RX_DATA03 of instance: enet">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: SAI2_RX_DATA of instance: sai2">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: CSI_DATA05 of instance: csi">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO1_IO08 of instance: gpio1">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: XBAR1_IN20 of instance: xbar1">,
        Enum<"ALT7", 7, "Select mux mode: ALT7 mux port: ENET_1588_EVENT3_IN of instance: enet">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_AD_B0_08">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_AD_B0_08 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_AD_B0_09", 0xe0, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: JTAG_TDI of instance: jtag_mux">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXPWM2_PWMA03 of instance: flexpwm2">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: ENET_RX_DATA02 of instance: enet">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: SAI2_TX_DATA of instance: sai2">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: CSI_DATA04 of instance: csi">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO1_IO09 of instance: gpio1">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: XBAR1_IN21 of instance: xbar1">,
        Enum<"ALT7", 7, "Select mux mode: ALT7 mux port: GPT2_CLK of instance: gpt2">,
        Enum<"ALT9", 9, "Select mux mode: ALT9 mux port: SEMC_DQS4 of instance: semc">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_AD_B0_09">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_AD_B0_09 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_AD_B0_10", 0xe4, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: JTAG_TDO of instance: jtag_mux">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXPWM1_PWMA03 of instance: flexpwm1">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: ENET_CRS of instance: enet">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: SAI2_MCLK of instance: sai2">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: CSI_DATA03 of instance: csi">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO1_IO10 of instance: gpio1">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: XBAR1_IN22 of instance: xbar1">,
        Enum<"ALT7", 7, "Select mux mode: ALT7 mux port: ENET_1588_EVENT0_OUT of instance: enet">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: FLEXCAN3_TX of instance: flexcan3/canfd">,
        Enum<"ALT9", 9, "Select mux mode: ALT9 mux port: ARM_TRACE_SWO of instance: cm7_mx6rt">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_AD_B0_10">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_AD_B0_10 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_AD_B0_11", 0xe8, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: JTAG_TRSTB of instance: jtag_mux">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXPWM1_PWMB03 of instance: flexpwm1">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: ENET_COL of instance: enet">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: WDOG1_WDOG_B of instance: wdog1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: CSI_DATA02 of instance: csi">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO1_IO11 of instance: gpio1">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: XBAR1_IN23 of instance: xbar1">,
        Enum<"ALT7", 7, "Select mux mode: ALT7 mux port: ENET_1588_EVENT0_IN of instance: enet">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: FLEXCAN3_RX of instance: flexcan3/canfd">,
        Enum<"ALT9", 9, "Select mux mode: ALT9 mux port: SEMC_CLK6 of instance: semc">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_AD_B0_11">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_AD_B0_11 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_AD_B0_12", 0xec, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: LPI2C4_SCL of instance: lpi2c4">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: CCM_PMIC_READY of instance: ccm">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPUART1_TX of instance: lpuart1">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: WDOG2_WDOG_B of instance: wdog2">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXPWM1_PWMX02 of instance: flexpwm1">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO1_IO12 of instance: gpio1">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: ENET_1588_EVENT1_OUT of instance: enet">,
        Enum<"ALT7", 7, "Select mux mode: ALT7 mux port: NMI_GLUE_NMI of instance: nmi_glue">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_AD_B0_12">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_AD_B0_12 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_AD_B0_13", 0xf0, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: LPI2C4_SDA of instance: lpi2c4">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: GPT1_CLK of instance: gpt1">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPUART1_RX of instance: lpuart1">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: EWM_OUT_B of instance: ewm">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXPWM1_PWMX03 of instance: flexpwm1">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO1_IO13 of instance: gpio1">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: ENET_1588_EVENT1_IN of instance: enet">,
        Enum<"ALT7", 7, "Select mux mode: ALT7 mux port: REF_CLK_24M of instance: anatop">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_AD_B0_13">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_AD_B0_13 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_AD_B0_14", 0xf4, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: USB_OTG2_OC of instance: usb">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: XBAR1_IN24 of instance: xbar1">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPUART1_CTS_B of instance: lpuart1">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: ENET_1588_EVENT0_OUT of instance: enet">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: CSI_VSYNC of instance: csi">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO1_IO14 of instance: gpio1">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: FLEXCAN2_TX of instance: flexcan2">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: FLEXCAN3_TX of instance: flexcan3/canfd">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_AD_B0_14">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_AD_B0_14 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_AD_B0_15", 0xf8, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: USB_OTG2_PWR of instance: usb">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: XBAR1_IN25 of instance: xbar1">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPUART1_RTS_B of instance: lpuart1">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: ENET_1588_EVENT0_IN of instance: enet">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: CSI_HSYNC of instance: csi">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO1_IO15 of instance: gpio1">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: FLEXCAN2_RX of instance: flexcan2">,
        Enum<"ALT7", 7, "Select mux mode: ALT7 mux port: WDOG1_WDOG_RST_B_DEB of instance: wdog1">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: FLEXCAN3_RX of instance: flexcan3/canfd">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_AD_B0_15">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_AD_B0_15 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_AD_B1_00", 0xfc, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: USB_OTG2_ID of instance: anatop">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: QTIMER3_TIMER0 of instance: qtimer3">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPUART2_CTS_B of instance: lpuart2">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: LPI2C1_SCL of instance: lpi2c1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: WDOG1_B of instance: wdog1">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO1_IO16 of instance: gpio1">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: USDHC1_WP of instance: usdhc1">,
        Enum<"ALT7", 7, "Select mux mode: ALT7 mux port: KPP_ROW07 of instance: kpp">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: ENET2_1588_EVENT0_OUT of instance: enet2">,
        Enum<"ALT9", 9, "Select mux mode: ALT9 mux port: FLEXIO3_FLEXIO00 of instance: flexio3">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_AD_B1_00">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_AD_B1_00 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_AD_B1_01", 0x100, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: USB_OTG1_PWR of instance: usb">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: QTIMER3_TIMER1 of instance: qtimer3">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPUART2_RTS_B of instance: lpuart2">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: LPI2C1_SDA of instance: lpi2c1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: CCM_PMIC_READY of instance: ccm">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO1_IO17 of instance: gpio1">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: USDHC1_VSELECT of instance: usdhc1">,
        Enum<"ALT7", 7, "Select mux mode: ALT7 mux port: KPP_COL07 of instance: kpp">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: ENET2_1588_EVENT0_IN of instance: enet2">,
        Enum<"ALT9", 9, "Select mux mode: ALT9 mux port: FLEXIO3_FLEXIO01 of instance: flexio3">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_AD_B1_01">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_AD_B1_01 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_AD_B1_02", 0x104, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: USB_OTG1_ID of instance: anatop">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: QTIMER3_TIMER2 of instance: qtimer3">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPUART2_TX of instance: lpuart2">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: SPDIF_OUT of instance: spdif">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: ENET_1588_EVENT2_OUT of instance: enet">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO1_IO18 of instance: gpio1">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: USDHC1_CD_B of instance: usdhc1">,
        Enum<"ALT7", 7, "Select mux mode: ALT7 mux port: KPP_ROW06 of instance: kpp">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: GPT2_CLK of instance: gpt2">,
        Enum<"ALT9", 9, "Select mux mode: ALT9 mux port: FLEXIO3_FLEXIO02 of instance: flexio3">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_AD_B1_02">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_AD_B1_02 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_AD_B1_03", 0x108, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: USB_OTG1_OC of instance: usb">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: QTIMER3_TIMER3 of instance: qtimer3">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPUART2_RX of instance: lpuart2">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: SPDIF_IN of instance: spdif">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: ENET_1588_EVENT2_IN of instance: enet">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO1_IO19 of instance: gpio1">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: USDHC2_CD_B of instance: usdhc2">,
        Enum<"ALT7", 7, "Select mux mode: ALT7 mux port: KPP_COL06 of instance: kpp">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: GPT2_CAPTURE1 of instance: gpt2">,
        Enum<"ALT9", 9, "Select mux mode: ALT9 mux port: FLEXIO3_FLEXIO03 of instance: flexio3">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_AD_B1_03">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_AD_B1_03 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_AD_B1_04", 0x10c, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: FLEXSPIB_DATA03 of instance: flexspi">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: ENET_MDC of instance: enet">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPUART3_CTS_B of instance: lpuart3">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: SPDIF_SR_CLK of instance: spdif">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: CSI_PIXCLK of instance: csi">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO1_IO20 of instance: gpio1">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: USDHC2_DATA0 of instance: usdhc2">,
        Enum<"ALT7", 7, "Select mux mode: ALT7 mux port: KPP_ROW05 of instance: kpp">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: GPT2_CAPTURE2 of instance: gpt2">,
        Enum<"ALT9", 9, "Select mux mode: ALT9 mux port: FLEXIO3_FLEXIO04 of instance: flexio3">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_AD_B1_04">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_AD_B1_04 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_AD_B1_05", 0x110, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: FLEXSPIB_DATA02 of instance: flexspi">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: ENET_MDIO of instance: enet">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPUART3_RTS_B of instance: lpuart3">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: SPDIF_OUT of instance: spdif">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: CSI_MCLK of instance: csi">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO1_IO21 of instance: gpio1">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: USDHC2_DATA1 of instance: usdhc2">,
        Enum<"ALT7", 7, "Select mux mode: ALT7 mux port: KPP_COL05 of instance: kpp">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: GPT2_COMPARE1 of instance: gpt2">,
        Enum<"ALT9", 9, "Select mux mode: ALT9 mux port: FLEXIO3_FLEXIO05 of instance: flexio3">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_AD_B1_05">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_AD_B1_05 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_AD_B1_06", 0x114, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: FLEXSPIB_DATA01 of instance: flexspi">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: LPI2C3_SDA of instance: lpi2c3">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPUART3_TX of instance: lpuart3">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: SPDIF_LOCK of instance: spdif">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: CSI_VSYNC of instance: csi">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO1_IO22 of instance: gpio1">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: USDHC2_DATA2 of instance: usdhc2">,
        Enum<"ALT7", 7, "Select mux mode: ALT7 mux port: KPP_ROW04 of instance: kpp">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: GPT2_COMPARE2 of instance: gpt2">,
        Enum<"ALT9", 9, "Select mux mode: ALT9 mux port: FLEXIO3_FLEXIO06 of instance: flexio3">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_AD_B1_06">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_AD_B1_06 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_AD_B1_07", 0x118, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: FLEXSPIB_DATA00 of instance: flexspi">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: LPI2C3_SCL of instance: lpi2c3">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPUART3_RX of instance: lpuart3">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: SPDIF_EXT_CLK of instance: spdif">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: CSI_HSYNC of instance: csi">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO1_IO23 of instance: gpio1">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: USDHC2_DATA3 of instance: usdhc2">,
        Enum<"ALT7", 7, "Select mux mode: ALT7 mux port: KPP_COL04 of instance: kpp">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: GPT2_COMPARE3 of instance: gpt2">,
        Enum<"ALT9", 9, "Select mux mode: ALT9 mux port: FLEXIO3_FLEXIO07 of instance: flexio3">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_AD_B1_07">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_AD_B1_07 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_AD_B1_08", 0x11c, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: FLEXSPIA_SS1_B of instance: flexspi">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXPWM4_PWMA00 of instance: flexpwm4">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: FLEXCAN1_TX of instance: flexcan1">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: CCM_PMIC_READY of instance: ccm">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: CSI_DATA09 of instance: csi">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO1_IO24 of instance: gpio1">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: USDHC2_CMD of instance: usdhc2">,
        Enum<"ALT7", 7, "Select mux mode: ALT7 mux port: KPP_ROW03 of instance: kpp">,
        Enum<"ALT9", 9, "Select mux mode: ALT9 mux port: FLEXIO3_FLEXIO08 of instance: flexio3">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_AD_B1_08">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_AD_B1_08 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_AD_B1_09", 0x120, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: FLEXSPIA_DQS of instance: flexspi">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXPWM4_PWMA01 of instance: flexpwm4">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: FLEXCAN1_RX of instance: flexcan1">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: SAI1_MCLK of instance: sai1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: CSI_DATA08 of instance: csi">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO1_IO25 of instance: gpio1">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: USDHC2_CLK of instance: usdhc2">,
        Enum<"ALT7", 7, "Select mux mode: ALT7 mux port: KPP_COL03 of instance: kpp">,
        Enum<"ALT9", 9, "Select mux mode: ALT9 mux port: FLEXIO3_FLEXIO09 of instance: flexio3">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_AD_B1_09">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_AD_B1_09 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_AD_B1_10", 0x124, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: FLEXSPIA_DATA03 of instance: flexspi">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: WDOG1_B of instance: wdog1">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPUART8_TX of instance: lpuart8">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: SAI1_RX_SYNC of instance: sai1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: CSI_DATA07 of instance: csi">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO1_IO26 of instance: gpio1">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: USDHC2_WP of instance: usdhc2">,
        Enum<"ALT7", 7, "Select mux mode: ALT7 mux port: KPP_ROW02 of instance: kpp">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: ENET2_1588_EVENT1_OUT of instance: enet2">,
        Enum<"ALT9", 9, "Select mux mode: ALT9 mux port: FLEXIO3_FLEXIO10 of instance: flexio3">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_AD_B1_10">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_AD_B1_10 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_AD_B1_11", 0x128, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: FLEXSPIA_DATA02 of instance: flexspi">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: EWM_OUT_B of instance: ewm">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPUART8_RX of instance: lpuart8">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: SAI1_RX_BCLK of instance: sai1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: CSI_DATA06 of instance: csi">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO1_IO27 of instance: gpio1">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: USDHC2_RESET_B of instance: usdhc2">,
        Enum<"ALT7", 7, "Select mux mode: ALT7 mux port: KPP_COL02 of instance: kpp">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: ENET2_1588_EVENT1_IN of instance: enet2">,
        Enum<"ALT9", 9, "Select mux mode: ALT9 mux port: FLEXIO3_FLEXIO11 of instance: flexio3">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_AD_B1_11">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_AD_B1_11 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_AD_B1_12", 0x12c, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: FLEXSPIA_DATA01 of instance: flexspi">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: ACMP_OUT00 of instance: acmp">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPSPI3_PCS0 of instance: lpspi3">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: SAI1_RX_DATA00 of instance: sai1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: CSI_DATA05 of instance: csi">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO1_IO28 of instance: gpio1">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: USDHC2_DATA4 of instance: usdhc2">,
        Enum<"ALT7", 7, "Select mux mode: ALT7 mux port: KPP_ROW01 of instance: kpp">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: ENET2_1588_EVENT2_OUT of instance: enet2">,
        Enum<"ALT9", 9, "Select mux mode: ALT9 mux port: FLEXIO3_FLEXIO12 of instance: flexio3">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_AD_B1_12">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_AD_B1_12 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_AD_B1_13", 0x130, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: FLEXSPIA_DATA00 of instance: flexspi">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: ACMP_OUT01 of instance: acmp">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPSPI3_SDI of instance: lpspi3">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: SAI1_TX_DATA00 of instance: sai1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: CSI_DATA04 of instance: csi">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO1_IO29 of instance: gpio1">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: USDHC2_DATA5 of instance: usdhc2">,
        Enum<"ALT7", 7, "Select mux mode: ALT7 mux port: KPP_COL01 of instance: kpp">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: ENET2_1588_EVENT2_IN of instance: enet2">,
        Enum<"ALT9", 9, "Select mux mode: ALT9 mux port: FLEXIO3_FLEXIO13 of instance: flexio3">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_AD_B1_13">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_AD_B1_13 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_AD_B1_14", 0x134, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: FLEXSPIA_SCLK of instance: flexspi">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: ACMP_OUT02 of instance: acmp">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPSPI3_SDO of instance: lpspi3">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: SAI1_TX_BCLK of instance: sai1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: CSI_DATA03 of instance: csi">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO1_IO30 of instance: gpio1">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: USDHC2_DATA6 of instance: usdhc2">,
        Enum<"ALT7", 7, "Select mux mode: ALT7 mux port: KPP_ROW00 of instance: kpp">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: ENET2_1588_EVENT3_OUT of instance: enet2">,
        Enum<"ALT9", 9, "Select mux mode: ALT9 mux port: FLEXIO3_FLEXIO14 of instance: flexio3">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_AD_B1_14">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_AD_B1_14 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_AD_B1_15", 0x138, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: FLEXSPIA_SS0_B of instance: flexspi">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: ACMP_OUT03 of instance: acmp">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPSPI3_SCK of instance: lpspi3">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: SAI1_TX_SYNC of instance: sai1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: CSI_DATA02 of instance: csi">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO1_IO31 of instance: gpio1">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: USDHC2_DATA7 of instance: usdhc2">,
        Enum<"ALT7", 7, "Select mux mode: ALT7 mux port: KPP_COL00 of instance: kpp">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: ENET2_1588_EVENT3_IN of instance: enet2">,
        Enum<"ALT9", 9, "Select mux mode: ALT9 mux port: FLEXIO3_FLEXIO15 of instance: flexio3">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_AD_B1_15">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_AD_B1_15 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_B0_00", 0x13c, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: LCD_CLK of instance: lcdif">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: QTIMER1_TIMER0 of instance: qtimer1">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: MQS_RIGHT of instance: mqs">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: LPSPI4_PCS0 of instance: lpspi4">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXIO2_FLEXIO00 of instance: flexio2">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO2_IO00 of instance: gpio2">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: SEMC_CSX01 of instance: semc">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: ENET2_MDC of instance: enet2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_B0_00">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_B0_00 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_B0_01", 0x140, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: LCD_ENABLE of instance: lcdif">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: QTIMER1_TIMER1 of instance: qtimer1">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: MQS_LEFT of instance: mqs">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: LPSPI4_SDI of instance: lpspi4">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXIO2_FLEXIO01 of instance: flexio2">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO2_IO01 of instance: gpio2">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: SEMC_CSX02 of instance: semc">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: ENET2_MDIO of instance: enet2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_B0_01">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_B0_01 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_B0_02", 0x144, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: LCD_HSYNC of instance: lcdif">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: QTIMER1_TIMER2 of instance: qtimer1">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: FLEXCAN1_TX of instance: flexcan1">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: LPSPI4_SDO of instance: lpspi4">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXIO2_FLEXIO02 of instance: flexio2">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO2_IO02 of instance: gpio2">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: SEMC_CSX03 of instance: semc">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: ENET2_1588_EVENT0_OUT of instance: enet2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_B0_02">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_B0_02 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_B0_03", 0x148, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: LCD_VSYNC of instance: lcdif">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: QTIMER2_TIMER0 of instance: qtimer2">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: FLEXCAN1_RX of instance: flexcan1">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: LPSPI4_SCK of instance: lpspi4">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXIO2_FLEXIO03 of instance: flexio2">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO2_IO03 of instance: gpio2">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: WDOG2_RESET_B_DEB of instance: wdog2">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: ENET2_1588_EVENT0_IN of instance: enet2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_B0_03">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_B0_03 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_B0_04", 0x14c, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: LCD_DATA00 of instance: lcdif">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: QTIMER2_TIMER1 of instance: qtimer2">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPI2C2_SCL of instance: lpi2c2">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: ARM_TRACE0 of instance: cm7_mx6rt">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXIO2_FLEXIO04 of instance: flexio2">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO2_IO04 of instance: gpio2">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: SRC_BOOT_CFG00 of instance: src">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: ENET2_TDATA03 of instance: enet2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_B0_04">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_B0_04 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_B0_05", 0x150, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: LCD_DATA01 of instance: lcdif">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: QTIMER2_TIMER2 of instance: qtimer2">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPI2C2_SDA of instance: lpi2c2">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: ARM_TRACE1 of instance: cm7_mx6rt">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXIO2_FLEXIO05 of instance: flexio2">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO2_IO05 of instance: gpio2">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: SRC_BOOT_CFG01 of instance: src">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: ENET2_TDATA02 of instance: enet2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_B0_05">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_B0_05 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_B0_06", 0x154, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: LCD_DATA02 of instance: lcdif">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: QTIMER3_TIMER0 of instance: qtimer3">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: FLEXPWM2_PWMA00 of instance: flexpwm2">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: ARM_TRACE2 of instance: cm7_mx6rt">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXIO2_FLEXIO06 of instance: flexio2">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO2_IO06 of instance: gpio2">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: SRC_BOOT_CFG02 of instance: src">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: ENET2_RX_CLK of instance: enet2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_B0_06">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_B0_06 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_B0_07", 0x158, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: LCD_DATA03 of instance: lcdif">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: QTIMER3_TIMER1 of instance: qtimer3">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: FLEXPWM2_PWMB00 of instance: flexpwm2">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: ARM_TRACE3 of instance: cm7_mx6rt">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXIO2_FLEXIO07 of instance: flexio2">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO2_IO07 of instance: gpio2">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: SRC_BOOT_CFG03 of instance: src">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: ENET2_TX_ER of instance: enet2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_B0_07">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_B0_07 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_B0_08", 0x15c, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: LCD_DATA04 of instance: lcdif">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: QTIMER3_TIMER2 of instance: qtimer3">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: FLEXPWM2_PWMA01 of instance: flexpwm2">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: LPUART3_TX of instance: lpuart3">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXIO2_FLEXIO08 of instance: flexio2">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO2_IO08 of instance: gpio2">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: SRC_BOOT_CFG04 of instance: src">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: ENET2_RDATA03 of instance: enet2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_B0_08">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_B0_08 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_B0_09", 0x160, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: LCD_DATA05 of instance: lcdif">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: QTIMER4_TIMER0 of instance: qtimer4">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: FLEXPWM2_PWMB01 of instance: flexpwm2">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: LPUART3_RX of instance: lpuart3">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXIO2_FLEXIO09 of instance: flexio2">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO2_IO09 of instance: gpio2">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: SRC_BOOT_CFG05 of instance: src">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: ENET2_RDATA02 of instance: enet2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_B0_09">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_B0_09 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_B0_10", 0x164, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: LCD_DATA06 of instance: lcdif">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: QTIMER4_TIMER1 of instance: qtimer4">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: FLEXPWM2_PWMA02 of instance: flexpwm2">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: SAI1_TX_DATA03 of instance: sai1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXIO2_FLEXIO10 of instance: flexio2">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO2_IO10 of instance: gpio2">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: SRC_BOOT_CFG06 of instance: src">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: ENET2_CRS of instance: enet2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_B0_10">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_B0_10 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_B0_11", 0x168, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: LCD_DATA07 of instance: lcdif">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: QTIMER4_TIMER2 of instance: qtimer4">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: FLEXPWM2_PWMB02 of instance: flexpwm2">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: SAI1_TX_DATA02 of instance: sai1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXIO2_FLEXIO11 of instance: flexio2">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO2_IO11 of instance: gpio2">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: SRC_BOOT_CFG07 of instance: src">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: ENET2_COL of instance: enet2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_B0_11">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_B0_11 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_B0_12", 0x16c, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: LCD_DATA08 of instance: lcdif">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: XBAR1_INOUT10 of instance: xbar1">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: ARM_TRACE_CLK of instance: cm7_mx6rt">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: SAI1_TX_DATA01 of instance: sai1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXIO2_FLEXIO12 of instance: flexio2">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO2_IO12 of instance: gpio2">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: SRC_BOOT_CFG08 of instance: src">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: ENET2_TDATA00 of instance: enet2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_B0_12">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_B0_12 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_B0_13", 0x170, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: LCD_DATA09 of instance: lcdif">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: XBAR1_INOUT11 of instance: xbar1">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: ARM_TRACE_SWO of instance: cm7_mx6rt">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: SAI1_MCLK of instance: sai1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXIO2_FLEXIO13 of instance: flexio2">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO2_IO13 of instance: gpio2">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: SRC_BOOT_CFG09 of instance: src">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: ENET2_TDATA01 of instance: enet2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_B0_13">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_B0_13 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_B0_14", 0x174, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: LCD_DATA10 of instance: lcdif">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: XBAR1_INOUT12 of instance: xbar1">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: ARM_TXEV of instance: cm7_mx6rt">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: SAI1_RX_SYNC of instance: sai1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXIO2_FLEXIO14 of instance: flexio2">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO2_IO14 of instance: gpio2">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: SRC_BOOT_CFG10 of instance: src">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: ENET2_TX_EN of instance: enet2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_B0_14">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_B0_14 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_B0_15", 0x178, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: LCD_DATA11 of instance: lcdif">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: XBAR1_INOUT13 of instance: xbar1">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: ARM_RXEV of instance: cm7_mx6rt">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: SAI1_RX_BCLK of instance: sai1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXIO2_FLEXIO15 of instance: flexio2">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO2_IO15 of instance: gpio2">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: SRC_BOOT_CFG11 of instance: src">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: ENET2_TX_CLK of instance: enet2">,
        Enum<"ALT9", 9, "Select mux mode: ALT9 mux port: ENET2_REF_CLK2 of instance: enet2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_B0_15">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_B0_15 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_B1_00", 0x17c, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: LCD_DATA12 of instance: lcdif">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: XBAR1_INOUT14 of instance: xbar1">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPUART4_TX of instance: lpuart4">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: SAI1_RX_DATA00 of instance: sai1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXIO2_FLEXIO16 of instance: flexio2">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO2_IO16 of instance: gpio2">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: FLEXPWM1_PWMA03 of instance: flexpwm1">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: ENET2_RX_ER of instance: enet2">,
        Enum<"ALT9", 9, "Select mux mode: ALT9 mux port: FLEXIO3_FLEXIO16 of instance: flexio3">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_B1_00">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_B1_00 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_B1_01", 0x180, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: LCD_DATA13 of instance: lcdif">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: XBAR1_INOUT15 of instance: xbar1">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPUART4_RX of instance: lpuart4">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: SAI1_TX_DATA00 of instance: sai1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXIO2_FLEXIO17 of instance: flexio2">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO2_IO17 of instance: gpio2">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: FLEXPWM1_PWMB03 of instance: flexpwm1">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: ENET2_RDATA00 of instance: enet2">,
        Enum<"ALT9", 9, "Select mux mode: ALT9 mux port: FLEXIO3_FLEXIO17 of instance: flexio3">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_B1_01">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_B1_01 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_B1_02", 0x184, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: LCD_DATA14 of instance: lcdif">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: XBAR1_INOUT16 of instance: xbar1">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPSPI4_PCS2 of instance: lpspi4">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: SAI1_TX_BCLK of instance: sai1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXIO2_FLEXIO18 of instance: flexio2">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO2_IO18 of instance: gpio2">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: FLEXPWM2_PWMA03 of instance: flexpwm2">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: ENET2_RDATA01 of instance: enet2">,
        Enum<"ALT9", 9, "Select mux mode: ALT9 mux port: FLEXIO3_FLEXIO18 of instance: flexio3">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_B1_02">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_B1_02 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_B1_03", 0x188, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: LCD_DATA15 of instance: lcdif">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: XBAR1_INOUT17 of instance: xbar1">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPSPI4_PCS1 of instance: lpspi4">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: SAI1_TX_SYNC of instance: sai1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXIO2_FLEXIO19 of instance: flexio2">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO2_IO19 of instance: gpio2">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: FLEXPWM2_PWMB03 of instance: flexpwm2">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: ENET2_RX_EN of instance: enet2">,
        Enum<"ALT9", 9, "Select mux mode: ALT9 mux port: FLEXIO3_FLEXIO19 of instance: flexio3">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_B1_03">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_B1_03 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_B1_04", 0x18c, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: LCD_DATA16 of instance: lcdif">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: LPSPI4_PCS0 of instance: lpspi4">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: CSI_DATA15 of instance: csi">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: ENET_RX_DATA00 of instance: enet">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXIO2_FLEXIO20 of instance: flexio2">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO2_IO20 of instance: gpio2">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: GPT1_CLK of instance: gpt1">,
        Enum<"ALT9", 9, "Select mux mode: ALT9 mux port: FLEXIO3_FLEXIO20 of instance: flexio3">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_B1_04">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_B1_04 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_B1_05", 0x190, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: LCD_DATA17 of instance: lcdif">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: LPSPI4_SDI of instance: lpspi4">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: CSI_DATA14 of instance: csi">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: ENET_RX_DATA01 of instance: enet">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXIO2_FLEXIO21 of instance: flexio2">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO2_IO21 of instance: gpio2">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: GPT1_CAPTURE1 of instance: gpt1">,
        Enum<"ALT9", 9, "Select mux mode: ALT9 mux port: FLEXIO3_FLEXIO21 of instance: flexio3">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_B1_05">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_B1_05 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_B1_06", 0x194, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: LCD_DATA18 of instance: lcdif">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: LPSPI4_SDO of instance: lpspi4">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: CSI_DATA13 of instance: csi">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: ENET_RX_EN of instance: enet">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXIO2_FLEXIO22 of instance: flexio2">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO2_IO22 of instance: gpio2">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: GPT1_CAPTURE2 of instance: gpt1">,
        Enum<"ALT9", 9, "Select mux mode: ALT9 mux port: FLEXIO3_FLEXIO22 of instance: flexio3">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_B1_06">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_B1_06 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_B1_07", 0x198, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: LCD_DATA19 of instance: lcdif">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: LPSPI4_SCK of instance: lpspi4">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: CSI_DATA12 of instance: csi">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: ENET_TX_DATA00 of instance: enet">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXIO2_FLEXIO23 of instance: flexio2">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO2_IO23 of instance: gpio2">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: GPT1_COMPARE1 of instance: gpt1">,
        Enum<"ALT9", 9, "Select mux mode: ALT9 mux port: FLEXIO3_FLEXIO23 of instance: flexio3">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_B1_07">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_B1_07 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_B1_08", 0x19c, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: LCD_DATA20 of instance: lcdif">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: QTIMER1_TIMER3 of instance: qtimer1">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: CSI_DATA11 of instance: csi">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: ENET_TX_DATA01 of instance: enet">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXIO2_FLEXIO24 of instance: flexio2">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO2_IO24 of instance: gpio2">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: FLEXCAN2_TX of instance: flexcan2">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: GPT1_COMPARE2 of instance: gpt1">,
        Enum<"ALT9", 9, "Select mux mode: ALT9 mux port: FLEXIO3_FLEXIO24 of instance: flexio3">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_B1_08">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_B1_08 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_B1_09", 0x1a0, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: LCD_DATA21 of instance: lcdif">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: QTIMER2_TIMER3 of instance: qtimer2">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: CSI_DATA10 of instance: csi">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: ENET_TX_EN of instance: enet">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXIO2_FLEXIO25 of instance: flexio2">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO2_IO25 of instance: gpio2">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: FLEXCAN2_RX of instance: flexcan2">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: GPT1_COMPARE3 of instance: gpt1">,
        Enum<"ALT9", 9, "Select mux mode: ALT9 mux port: FLEXIO3_FLEXIO25 of instance: flexio3">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_B1_09">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_B1_09 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_B1_10", 0x1a4, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: LCD_DATA22 of instance: lcdif">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: QTIMER3_TIMER3 of instance: qtimer3">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: CSI_DATA00 of instance: csi">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: ENET_TX_CLK of instance: enet">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXIO2_FLEXIO26 of instance: flexio2">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO2_IO26 of instance: gpio2">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: ENET_REF_CLK of instance: enet">,
        Enum<"ALT9", 9, "Select mux mode: ALT9 mux port: FLEXIO3_FLEXIO26 of instance: flexio3">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_B1_10">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_B1_10 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_B1_11", 0x1a8, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: LCD_DATA23 of instance: lcdif">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: QTIMER4_TIMER3 of instance: qtimer4">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: CSI_DATA01 of instance: csi">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: ENET_RX_ER of instance: enet">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXIO2_FLEXIO27 of instance: flexio2">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO2_IO27 of instance: gpio2">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: LPSPI4_PCS3 of instance: lpspi4">,
        Enum<"ALT9", 9, "Select mux mode: ALT9 mux port: FLEXIO3_FLEXIO27 of instance: flexio3">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_B1_11">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_B1_11 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_B1_12", 0x1ac, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: LPUART5_TX of instance: lpuart5">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: CSI_PIXCLK of instance: csi">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: ENET_1588_EVENT0_IN of instance: enet">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXIO2_FLEXIO28 of instance: flexio2">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO2_IO28 of instance: gpio2">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: USDHC1_CD_B of instance: usdhc1">,
        Enum<"ALT9", 9, "Select mux mode: ALT9 mux port: FLEXIO3_FLEXIO28 of instance: flexio3">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_B1_12">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_B1_12 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_B1_13", 0x1b0, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: WDOG1_B of instance: wdog1">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: LPUART5_RX of instance: lpuart5">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: CSI_VSYNC of instance: csi">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: ENET_1588_EVENT0_OUT of instance: enet">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXIO2_FLEXIO29 of instance: flexio2">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO2_IO29 of instance: gpio2">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: USDHC1_WP of instance: usdhc1">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: SEMC_DQS4 of instance: semc">,
        Enum<"ALT9", 9, "Select mux mode: ALT9 mux port: FLEXIO3_FLEXIO29 of instance: flexio3">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_B1_13">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_B1_13 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_B1_14", 0x1b4, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: ENET_MDC of instance: enet">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXPWM4_PWMA02 of instance: flexpwm4">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: CSI_HSYNC of instance: csi">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: XBAR1_IN02 of instance: xbar1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXIO2_FLEXIO30 of instance: flexio2">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO2_IO30 of instance: gpio2">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: USDHC1_VSELECT of instance: usdhc1">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: ENET2_TDATA00 of instance: enet2">,
        Enum<"ALT9", 9, "Select mux mode: ALT9 mux port: FLEXIO3_FLEXIO30 of instance: flexio3">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_B1_14">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_B1_14 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_B1_15", 0x1b8, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: ENET_MDIO of instance: enet">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXPWM4_PWMA03 of instance: flexpwm4">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: CSI_MCLK of instance: csi">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: XBAR1_IN03 of instance: xbar1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXIO2_FLEXIO31 of instance: flexio2">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO2_IO31 of instance: gpio2">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: USDHC1_RESET_B of instance: usdhc1">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: ENET2_TDATA01 of instance: enet2">,
        Enum<"ALT9", 9, "Select mux mode: ALT9 mux port: FLEXIO3_FLEXIO31 of instance: flexio3">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_B1_15">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_B1_15 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_SD_B0_00", 0x1bc, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: USDHC1_CMD of instance: usdhc1">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXPWM1_PWMA00 of instance: flexpwm1">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPI2C3_SCL of instance: lpi2c3">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: XBAR1_INOUT04 of instance: xbar1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: LPSPI1_SCK of instance: lpspi1">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO3_IO12 of instance: gpio3">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: FLEXSPIA_SS1_B of instance: flexspi">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: ENET2_TX_EN of instance: enet2">,
        Enum<"ALT9", 9, "Select mux mode: ALT9 mux port: SEMC_DQS4 of instance: semc">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_SD_B0_00">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_SD_B0_00 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_SD_B0_01", 0x1c0, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: USDHC1_CLK of instance: usdhc1">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXPWM1_PWMB00 of instance: flexpwm1">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPI2C3_SDA of instance: lpi2c3">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: XBAR1_INOUT05 of instance: xbar1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: LPSPI1_PCS0 of instance: lpspi1">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO3_IO13 of instance: gpio3">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: FLEXSPIB_SS1_B of instance: flexspi">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: ENET2_TX_CLK of instance: enet2">,
        Enum<"ALT9", 9, "Select mux mode: ALT9 mux port: ENET2_REF_CLK2 of instance: enet2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_SD_B0_01">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_SD_B0_01 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_SD_B0_02", 0x1c4, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: USDHC1_DATA0 of instance: usdhc1">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXPWM1_PWMA01 of instance: flexpwm1">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPUART8_CTS_B of instance: lpuart8">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: XBAR1_INOUT06 of instance: xbar1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: LPSPI1_SDO of instance: lpspi1">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO3_IO14 of instance: gpio3">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: ENET2_RX_ER of instance: enet2">,
        Enum<"ALT9", 9, "Select mux mode: ALT9 mux port: SEMC_CLK5 of instance: semc">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_SD_B0_02">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_SD_B0_02 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_SD_B0_03", 0x1c8, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: USDHC1_DATA1 of instance: usdhc1">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXPWM1_PWMB01 of instance: flexpwm1">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPUART8_RTS_B of instance: lpuart8">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: XBAR1_INOUT07 of instance: xbar1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: LPSPI1_SDI of instance: lpspi1">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO3_IO15 of instance: gpio3">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: ENET2_RDATA00 of instance: enet2">,
        Enum<"ALT9", 9, "Select mux mode: ALT9 mux port: SEMC_CLK6 of instance: semc">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_SD_B0_03">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_SD_B0_03 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_SD_B0_04", 0x1cc, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: USDHC1_DATA2 of instance: usdhc1">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXPWM1_PWMA02 of instance: flexpwm1">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPUART8_TX of instance: lpuart8">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: XBAR1_INOUT08 of instance: xbar1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXSPIB_SS0_B of instance: flexspi">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO3_IO16 of instance: gpio3">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: CCM_CLKO1 of instance: ccm">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: ENET2_RDATA01 of instance: enet2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_SD_B0_04">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_SD_B0_04 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_SD_B0_05", 0x1d0, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: USDHC1_DATA3 of instance: usdhc1">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXPWM1_PWMB02 of instance: flexpwm1">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPUART8_RX of instance: lpuart8">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: XBAR1_INOUT09 of instance: xbar1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXSPIB_DQS of instance: flexspi">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO3_IO17 of instance: gpio3">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: CCM_CLKO2 of instance: ccm">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: ENET2_RX_EN of instance: enet2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_SD_B0_05">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_SD_B0_05 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_SD_B1_00", 0x1d4, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: USDHC2_DATA3 of instance: usdhc2">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXSPIB_DATA03 of instance: flexspi">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: FLEXPWM1_PWMA03 of instance: flexpwm1">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: SAI1_TX_DATA03 of instance: sai1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: LPUART4_TX of instance: lpuart4">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO3_IO00 of instance: gpio3">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: SAI3_RX_DATA of instance: sai3">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_SD_B1_00">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_SD_B1_00 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_SD_B1_01", 0x1d8, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: USDHC2_DATA2 of instance: usdhc2">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXSPIB_DATA02 of instance: flexspi">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: FLEXPWM1_PWMB03 of instance: flexpwm1">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: SAI1_TX_DATA02 of instance: sai1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: LPUART4_RX of instance: lpuart4">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO3_IO01 of instance: gpio3">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: SAI3_TX_DATA of instance: sai3">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_SD_B1_01">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_SD_B1_01 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_SD_B1_02", 0x1dc, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: USDHC2_DATA1 of instance: usdhc2">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXSPIB_DATA01 of instance: flexspi">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: FLEXPWM2_PWMA03 of instance: flexpwm2">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: SAI1_TX_DATA01 of instance: sai1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXCAN1_TX of instance: flexcan1">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO3_IO02 of instance: gpio3">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: CCM_WAIT of instance: ccm">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: SAI3_TX_SYNC of instance: sai3">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_SD_B1_02">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_SD_B1_02 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_SD_B1_03", 0x1e0, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: USDHC2_DATA0 of instance: usdhc2">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXSPIB_DATA00 of instance: flexspi">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: FLEXPWM2_PWMB03 of instance: flexpwm2">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: SAI1_MCLK of instance: sai1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXCAN1_RX of instance: flexcan1">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO3_IO03 of instance: gpio3">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: CCM_PMIC_READY of instance: ccm">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: SAI3_TX_BCLK of instance: sai3">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_SD_B1_03">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_SD_B1_03 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_SD_B1_04", 0x1e4, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: USDHC2_CLK of instance: usdhc2">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXSPIB_SCLK of instance: flexspi">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPI2C1_SCL of instance: lpi2c1">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: SAI1_RX_SYNC of instance: sai1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXSPIA_SS1_B of instance: flexspi">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO3_IO04 of instance: gpio3">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: CCM_STOP of instance: ccm">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: SAI3_MCLK of instance: sai3">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_SD_B1_04">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_SD_B1_04 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_SD_B1_05", 0x1e8, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: USDHC2_CMD of instance: usdhc2">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXSPIA_DQS of instance: flexspi">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPI2C1_SDA of instance: lpi2c1">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: SAI1_RX_BCLK of instance: sai1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: FLEXSPIB_SS0_B of instance: flexspi">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO3_IO05 of instance: gpio3">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: SAI3_RX_SYNC of instance: sai3">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_SD_B1_05">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_SD_B1_05 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_SD_B1_06", 0x1ec, 32, [
      Field<"MUX_MODE", 0, 4, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: USDHC2_RESET_B of instance: usdhc2">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXSPIA_SS0_B of instance: flexspi">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPUART7_CTS_B of instance: lpuart7">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: SAI1_RX_DATA00 of instance: sai1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: LPSPI2_PCS0 of instance: lpspi2">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO3_IO06 of instance: gpio3">,
        Enum<"ALT8", 8, "Select mux mode: ALT8 mux port: SAI3_RX_BCLK of instance: sai3">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_SD_B1_06">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_SD_B1_06 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_SD_B1_07", 0x1f0, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: SEMC_CSX01 of instance: semc">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXSPIA_SCLK of instance: flexspi">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPUART7_RTS_B of instance: lpuart7">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: SAI1_TX_DATA00 of instance: sai1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: LPSPI2_SCK of instance: lpspi2">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO3_IO07 of instance: gpio3">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_SD_B1_07">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_SD_B1_07 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_SD_B1_08", 0x1f4, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: USDHC2_DATA4 of instance: usdhc2">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXSPIA_DATA00 of instance: flexspi">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPUART7_TX of instance: lpuart7">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: SAI1_TX_BCLK of instance: sai1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: LPSPI2_SD0 of instance: lpspi2">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO3_IO08 of instance: gpio3">,
        Enum<"ALT6", 6, "Select mux mode: ALT6 mux port: SEMC_CSX02 of instance: semc">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_SD_B1_08">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_SD_B1_08 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_SD_B1_09", 0x1f8, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: USDHC2_DATA5 of instance: usdhc2">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXSPIA_DATA01 of instance: flexspi">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPUART7_RX of instance: lpuart7">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: SAI1_TX_SYNC of instance: sai1">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: LPSPI2_SDI of instance: lpspi2">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO3_IO09 of instance: gpio3">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_SD_B1_09">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_SD_B1_09 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_SD_B1_10", 0x1fc, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: USDHC2_DATA6 of instance: usdhc2">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXSPIA_DATA02 of instance: flexspi">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPUART2_RX of instance: lpuart2">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: LPI2C2_SDA of instance: lpi2c2">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: LPSPI2_PCS2 of instance: lpspi2">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO3_IO10 of instance: gpio3">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_SD_B1_10">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_SD_B1_10 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_SD_B1_11", 0x200, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: USDHC2_DATA7 of instance: usdhc2">,
        Enum<"ALT1", 1, "Select mux mode: ALT1 mux port: FLEXSPIA_DATA03 of instance: flexspi">,
        Enum<"ALT2", 2, "Select mux mode: ALT2 mux port: LPUART2_TX of instance: lpuart2">,
        Enum<"ALT3", 3, "Select mux mode: ALT3 mux port: LPI2C2_SCL of instance: lpi2c2">,
        Enum<"ALT4", 4, "Select mux mode: ALT4 mux port: LPSPI2_PCS3 of instance: lpspi2">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO3_IO11 of instance: gpio3">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_SD_B1_11">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_SD_B1_11 SW MUX Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_EMC_00", 0x204, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_EMC_00 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_EMC_01", 0x208, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_EMC_01 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_EMC_02", 0x20c, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_EMC_02 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_EMC_03", 0x210, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_EMC_03 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_EMC_04", 0x214, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_EMC_04 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_EMC_05", 0x218, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_EMC_05 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_EMC_06", 0x21c, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_EMC_06 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_EMC_07", 0x220, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_EMC_07 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_EMC_08", 0x224, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_EMC_08 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_EMC_09", 0x228, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_EMC_09 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_EMC_10", 0x22c, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_EMC_10 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_EMC_11", 0x230, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_EMC_11 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_EMC_12", 0x234, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_EMC_12 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_EMC_13", 0x238, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_EMC_13 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_EMC_14", 0x23c, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_EMC_14 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_EMC_15", 0x240, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_EMC_15 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_EMC_16", 0x244, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_EMC_16 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_EMC_17", 0x248, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_EMC_17 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_EMC_18", 0x24c, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_EMC_18 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_EMC_19", 0x250, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_EMC_19 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_EMC_20", 0x254, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_EMC_20 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_EMC_21", 0x258, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_EMC_21 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_EMC_22", 0x25c, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_EMC_22 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_EMC_23", 0x260, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_EMC_23 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_EMC_24", 0x264, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_EMC_24 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_EMC_25", 0x268, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_EMC_25 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_EMC_26", 0x26c, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_EMC_26 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_EMC_27", 0x270, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_EMC_27 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_EMC_28", 0x274, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_EMC_28 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_EMC_29", 0x278, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_EMC_29 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_EMC_30", 0x27c, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_EMC_30 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_EMC_31", 0x280, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_EMC_31 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_EMC_32", 0x284, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_EMC_32 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_EMC_33", 0x288, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_EMC_33 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_EMC_34", 0x28c, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_EMC_34 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_EMC_35", 0x290, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_EMC_35 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_EMC_36", 0x294, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_EMC_36 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_EMC_37", 0x298, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_EMC_37 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_EMC_38", 0x29c, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_EMC_38 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_EMC_39", 0x2a0, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_EMC_39 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_EMC_40", 0x2a4, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_EMC_40 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_EMC_41", 0x2a8, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_EMC_41 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_AD_B0_00", 0x2ac, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_AD_B0_00 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_AD_B0_01", 0x2b0, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_AD_B0_01 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_AD_B0_02", 0x2b4, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_AD_B0_02 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_AD_B0_03", 0x2b8, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_AD_B0_03 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_AD_B0_04", 0x2bc, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_AD_B0_04 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_AD_B0_05", 0x2c0, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_AD_B0_05 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_AD_B0_06", 0x2c4, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_AD_B0_06 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_AD_B0_07", 0x2c8, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_AD_B0_07 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_AD_B0_08", 0x2cc, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_AD_B0_08 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_AD_B0_09", 0x2d0, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_AD_B0_09 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_AD_B0_10", 0x2d4, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_AD_B0_10 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_AD_B0_11", 0x2d8, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_AD_B0_11 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_AD_B0_12", 0x2dc, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_AD_B0_12 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_AD_B0_13", 0x2e0, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_AD_B0_13 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_AD_B0_14", 0x2e4, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_AD_B0_14 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_AD_B0_15", 0x2e8, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_AD_B0_15 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_AD_B1_00", 0x2ec, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_AD_B1_00 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_AD_B1_01", 0x2f0, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_AD_B1_01 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_AD_B1_02", 0x2f4, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_AD_B1_02 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_AD_B1_03", 0x2f8, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_AD_B1_03 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_AD_B1_04", 0x2fc, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_AD_B1_04 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_AD_B1_05", 0x300, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_AD_B1_05 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_AD_B1_06", 0x304, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_AD_B1_06 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_AD_B1_07", 0x308, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_AD_B1_07 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_AD_B1_08", 0x30c, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_AD_B1_08 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_AD_B1_09", 0x310, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_AD_B1_09 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_AD_B1_10", 0x314, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_AD_B1_10 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_AD_B1_11", 0x318, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_AD_B1_11 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_AD_B1_12", 0x31c, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_AD_B1_12 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_AD_B1_13", 0x320, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_AD_B1_13 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_AD_B1_14", 0x324, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_AD_B1_14 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_AD_B1_15", 0x328, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_AD_B1_15 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_B0_00", 0x32c, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_B0_00 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_B0_01", 0x330, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_B0_01 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_B0_02", 0x334, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_B0_02 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_B0_03", 0x338, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_B0_03 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_B0_04", 0x33c, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_B0_04 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_B0_05", 0x340, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_B0_05 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_B0_06", 0x344, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_B0_06 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_B0_07", 0x348, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_B0_07 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_B0_08", 0x34c, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_B0_08 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_B0_09", 0x350, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_B0_09 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_B0_10", 0x354, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_B0_10 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_B0_11", 0x358, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_B0_11 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_B0_12", 0x35c, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_B0_12 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_B0_13", 0x360, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_B0_13 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_B0_14", 0x364, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_B0_14 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_B0_15", 0x368, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_B0_15 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_B1_00", 0x36c, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_B1_00 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_B1_01", 0x370, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_B1_01 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_B1_02", 0x374, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_B1_02 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_B1_03", 0x378, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_B1_03 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_B1_04", 0x37c, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_B1_04 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_B1_05", 0x380, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_B1_05 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_B1_06", 0x384, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_B1_06 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_B1_07", 0x388, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_B1_07 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_B1_08", 0x38c, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_B1_08 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_B1_09", 0x390, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_B1_09 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_B1_10", 0x394, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_B1_10 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_B1_11", 0x398, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_B1_11 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_B1_12", 0x39c, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_B1_12 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_B1_13", 0x3a0, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_B1_13 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_B1_14", 0x3a4, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_B1_14 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_B1_15", 0x3a8, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_B1_15 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_SD_B0_00", 0x3ac, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_SD_B0_00 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_SD_B0_01", 0x3b0, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_SD_B0_01 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_SD_B0_02", 0x3b4, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_SD_B0_02 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_SD_B0_03", 0x3b8, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_SD_B0_03 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_SD_B0_04", 0x3bc, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_SD_B0_04 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_SD_B0_05", 0x3c0, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_SD_B0_05 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_SD_B1_00", 0x3c4, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_SD_B1_00 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_SD_B1_01", 0x3c8, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_SD_B1_01 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_SD_B1_02", 0x3cc, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_SD_B1_02 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_SD_B1_03", 0x3d0, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_SD_B1_03 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_SD_B1_04", 0x3d4, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_SD_B1_04 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_SD_B1_05", 0x3d8, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_SD_B1_05 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_SD_B1_06", 0x3dc, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_SD_B1_06 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_SD_B1_07", 0x3e0, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_SD_B1_07 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_SD_B1_08", 0x3e4, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_SD_B1_08 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_SD_B1_09", 0x3e8, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_SD_B1_09 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_SD_B1_10", 0x3ec, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_SD_B1_10 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_SD_B1_11", 0x3f0, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm_3_3V_260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_SD_B1_11 SW PAD Control Register">,
    Register<"ANATOP_USB_OTG1_ID_SELECT_INPUT", 0x3f4, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_AD_B0_01_ALT3", 0, "Selecting Pad: GPIO_AD_B0_01 for Mode: ALT3">,
        Enum<"GPIO_AD_B1_02_ALT0", 1, "Selecting Pad: GPIO_AD_B1_02 for Mode: ALT0">,
      ]>,
    ], "ANATOP_USB_OTG1_ID_SELECT_INPUT DAISY Register">,
    Register<"ANATOP_USB_OTG2_ID_SELECT_INPUT", 0x3f8, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_AD_B0_00_ALT3", 0, "Selecting Pad: GPIO_AD_B0_00 for Mode: ALT3">,
        Enum<"GPIO_AD_B1_00_ALT0", 1, "Selecting Pad: GPIO_AD_B1_00 for Mode: ALT0">,
      ]>,
    ], "ANATOP_USB_OTG2_ID_SELECT_INPUT DAISY Register">,
    Register<"CCM_PMIC_READY_SELECT_INPUT", 0x3fc, 32, [
      Field<"DAISY", 0, 3, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B1_03_ALT6", 0, "Selecting Pad: GPIO_SD_B1_03 for Mode: ALT6">,
        Enum<"GPIO_AD_B0_12_ALT1", 1, "Selecting Pad: GPIO_AD_B0_12 for Mode: ALT1">,
        Enum<"GPIO_AD_B1_01_ALT4", 2, "Selecting Pad: GPIO_AD_B1_01 for Mode: ALT4">,
        Enum<"GPIO_AD_B1_08_ALT3", 3, "Selecting Pad: GPIO_AD_B1_08 for Mode: ALT3">,
        Enum<"GPIO_EMC_32_ALT3", 4, "Selecting Pad: GPIO_EMC_32 for Mode: ALT3">,
      ]>,
    ], "CCM_PMIC_READY_SELECT_INPUT DAISY Register">,
    Register<"CSI_DATA02_SELECT_INPUT", 0x400, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_AD_B1_15_ALT4", 0, "Selecting Pad: GPIO_AD_B1_15 for Mode: ALT4">,
        Enum<"GPIO_AD_B0_11_ALT4", 1, "Selecting Pad: GPIO_AD_B0_11 for Mode: ALT4">,
      ]>,
    ], "CSI_DATA02_SELECT_INPUT DAISY Register">,
    Register<"CSI_DATA03_SELECT_INPUT", 0x404, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_AD_B1_14_ALT4", 0, "Selecting Pad: GPIO_AD_B1_14 for Mode: ALT4">,
        Enum<"GPIO_AD_B0_10_ALT4", 1, "Selecting Pad: GPIO_AD_B0_10 for Mode: ALT4">,
      ]>,
    ], "CSI_DATA03_SELECT_INPUT DAISY Register">,
    Register<"CSI_DATA04_SELECT_INPUT", 0x408, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_AD_B1_13_ALT4", 0, "Selecting Pad: GPIO_AD_B1_13 for Mode: ALT4">,
        Enum<"GPIO_AD_B0_09_ALT4", 1, "Selecting Pad: GPIO_AD_B0_09 for Mode: ALT4">,
      ]>,
    ], "CSI_DATA04_SELECT_INPUT DAISY Register">,
    Register<"CSI_DATA05_SELECT_INPUT", 0x40c, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_AD_B1_12_ALT4", 0, "Selecting Pad: GPIO_AD_B1_12 for Mode: ALT4">,
        Enum<"GPIO_AD_B0_08_ALT4", 1, "Selecting Pad: GPIO_AD_B0_08 for Mode: ALT4">,
      ]>,
    ], "CSI_DATA05_SELECT_INPUT DAISY Register">,
    Register<"CSI_DATA06_SELECT_INPUT", 0x410, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_AD_B1_11_ALT4", 0, "Selecting Pad: GPIO_AD_B1_11 for Mode: ALT4">,
        Enum<"GPIO_AD_B0_07_ALT4", 1, "Selecting Pad: GPIO_AD_B0_07 for Mode: ALT4">,
      ]>,
    ], "CSI_DATA06_SELECT_INPUT DAISY Register">,
    Register<"CSI_DATA07_SELECT_INPUT", 0x414, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_AD_B1_10_ALT4", 0, "Selecting Pad: GPIO_AD_B1_10 for Mode: ALT4">,
        Enum<"GPIO_AD_B0_06_ALT4", 1, "Selecting Pad: GPIO_AD_B0_06 for Mode: ALT4">,
      ]>,
    ], "CSI_DATA07_SELECT_INPUT DAISY Register">,
    Register<"CSI_DATA08_SELECT_INPUT", 0x418, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_AD_B1_09_ALT4", 0, "Selecting Pad: GPIO_AD_B1_09 for Mode: ALT4">,
        Enum<"GPIO_AD_B0_05_ALT4", 1, "Selecting Pad: GPIO_AD_B0_05 for Mode: ALT4">,
      ]>,
    ], "CSI_DATA08_SELECT_INPUT DAISY Register">,
    Register<"CSI_DATA09_SELECT_INPUT", 0x41c, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_AD_B1_08_ALT4", 0, "Selecting Pad: GPIO_AD_B1_08 for Mode: ALT4">,
        Enum<"GPIO_AD_B0_04_ALT4", 1, "Selecting Pad: GPIO_AD_B0_04 for Mode: ALT4">,
      ]>,
    ], "CSI_DATA09_SELECT_INPUT DAISY Register">,
    Register<"CSI_HSYNC_SELECT_INPUT", 0x420, 32, [
      Field<"DAISY", 0, 2, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_AD_B0_15_ALT4", 0, "Selecting Pad: GPIO_AD_B0_15 for Mode: ALT4">,
        Enum<"GPIO_AD_B1_07_ALT4", 1, "Selecting Pad: GPIO_AD_B1_07 for Mode: ALT4">,
        Enum<"GPIO_B1_14_ALT2", 2, "Selecting Pad: GPIO_B1_14 for Mode: ALT2">,
      ]>,
    ], "CSI_HSYNC_SELECT_INPUT DAISY Register">,
    Register<"CSI_PIXCLK_SELECT_INPUT", 0x424, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_AD_B1_04_ALT4", 0, "Selecting Pad: GPIO_AD_B1_04 for Mode: ALT4">,
        Enum<"GPIO_B1_12_ALT2", 1, "Selecting Pad: GPIO_B1_12 for Mode: ALT2">,
      ]>,
    ], "CSI_PIXCLK_SELECT_INPUT DAISY Register">,
    Register<"CSI_VSYNC_SELECT_INPUT", 0x428, 32, [
      Field<"DAISY", 0, 2, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_AD_B0_14_ALT4", 0, "Selecting Pad: GPIO_AD_B0_14 for Mode: ALT4">,
        Enum<"GPIO_AD_B1_06_ALT4", 1, "Selecting Pad: GPIO_AD_B1_06 for Mode: ALT4">,
        Enum<"GPIO_B1_13_ALT2", 2, "Selecting Pad: GPIO_B1_13 for Mode: ALT2">,
      ]>,
    ], "CSI_VSYNC_SELECT_INPUT DAISY Register">,
    Register<"ENET_IPG_CLK_RMII_SELECT_INPUT", 0x42c, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_25_ALT4", 0, "Selecting Pad: GPIO_EMC_25 for Mode: ALT4">,
        Enum<"GPIO_B1_10_ALT6", 1, "Selecting Pad: GPIO_B1_10 for Mode: ALT6">,
      ]>,
    ], "ENET_IPG_CLK_RMII_SELECT_INPUT DAISY Register">,
    Register<"ENET_MDIO_SELECT_INPUT", 0x430, 32, [
      Field<"DAISY", 0, 2, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_AD_B1_05_ALT1", 0, "Selecting Pad: GPIO_AD_B1_05 for Mode: ALT1">,
        Enum<"GPIO_EMC_41_ALT4", 1, "Selecting Pad: GPIO_EMC_41 for Mode: ALT4">,
        Enum<"GPIO_B1_15_ALT0", 2, "Selecting Pad: GPIO_B1_15 for Mode: ALT0">,
      ]>,
    ], "ENET_MDIO_SELECT_INPUT DAISY Register">,
    Register<"ENET0_RXDATA_SELECT_INPUT", 0x434, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_20_ALT3", 0, "Selecting Pad: GPIO_EMC_20 for Mode: ALT3">,
        Enum<"GPIO_B1_04_ALT3", 1, "Selecting Pad: GPIO_B1_04 for Mode: ALT3">,
      ]>,
    ], "ENET0_RXDATA_SELECT_INPUT DAISY Register">,
    Register<"ENET1_RXDATA_SELECT_INPUT", 0x438, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_19_ALT3", 0, "Selecting Pad: GPIO_EMC_19 for Mode: ALT3">,
        Enum<"GPIO_B1_05_ALT3", 1, "Selecting Pad: GPIO_B1_05 for Mode: ALT3">,
      ]>,
    ], "ENET1_RXDATA_SELECT_INPUT DAISY Register">,
    Register<"ENET_RXEN_SELECT_INPUT", 0x43c, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_23_ALT3", 0, "Selecting Pad: GPIO_EMC_23 for Mode: ALT3">,
        Enum<"GPIO_B1_06_ALT3", 1, "Selecting Pad: GPIO_B1_06 for Mode: ALT3">,
      ]>,
    ], "ENET_RXEN_SELECT_INPUT DAISY Register">,
    Register<"ENET_RXERR_SELECT_INPUT", 0x440, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_26_ALT3", 0, "Selecting Pad: GPIO_EMC_26 for Mode: ALT3">,
        Enum<"GPIO_B1_11_ALT3", 1, "Selecting Pad: GPIO_B1_11 for Mode: ALT3">,
      ]>,
    ], "ENET_RXERR_SELECT_INPUT DAISY Register">,
    Register<"ENET0_TIMER_SELECT_INPUT", 0x444, 32, [
      Field<"DAISY", 0, 2, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_AD_B0_15_ALT3", 0, "Selecting Pad: GPIO_AD_B0_15 for Mode: ALT3">,
        Enum<"GPIO_AD_B0_11_ALT7", 1, "Selecting Pad: GPIO_AD_B0_11 for Mode: ALT7">,
        Enum<"GPIO_B1_12_ALT3", 2, "Selecting Pad: GPIO_B1_12 for Mode: ALT3">,
      ]>,
    ], "ENET0_TIMER_SELECT_INPUT DAISY Register">,
    Register<"ENET_TXCLK_SELECT_INPUT", 0x448, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_25_ALT3", 0, "Selecting Pad: GPIO_EMC_25 for Mode: ALT3">,
        Enum<"GPIO_B1_10_ALT3", 1, "Selecting Pad: GPIO_B1_10 for Mode: ALT3">,
      ]>,
    ], "ENET_TXCLK_SELECT_INPUT DAISY Register">,
    Register<"FLEXCAN1_RX_SELECT_INPUT", 0x44c, 32, [
      Field<"DAISY", 0, 2, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B1_03_ALT4", 0, "Selecting Pad: GPIO_SD_B1_03 for Mode: ALT4">,
        Enum<"GPIO_EMC_18_ALT3", 1, "Selecting Pad: GPIO_EMC_18 for Mode: ALT3">,
        Enum<"GPIO_AD_B1_09_ALT2", 2, "Selecting Pad: GPIO_AD_B1_09 for Mode: ALT2">,
        Enum<"GPIO_B0_03_ALT2", 3, "Selecting Pad: GPIO_B0_03 for Mode: ALT2">,
      ]>,
    ], "FLEXCAN1_RX_SELECT_INPUT DAISY Register">,
    Register<"FLEXCAN2_RX_SELECT_INPUT", 0x450, 32, [
      Field<"DAISY", 0, 2, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_10_ALT3", 0, "Selecting Pad: GPIO_EMC_10 for Mode: ALT3">,
        Enum<"GPIO_AD_B0_03_ALT0", 1, "Selecting Pad: GPIO_AD_B0_03 for Mode: ALT0">,
        Enum<"GPIO_AD_B0_15_ALT6", 2, "Selecting Pad: GPIO_AD_B0_15 for Mode: ALT6">,
        Enum<"GPIO_B1_09_ALT6", 3, "Selecting Pad: GPIO_B1_09 for Mode: ALT6">,
      ]>,
    ], "FLEXCAN2_RX_SELECT_INPUT DAISY Register">,
    Register<"FLEXPWM1_PWMA3_SELECT_INPUT", 0x454, 32, [
      Field<"DAISY", 0, 3, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B1_00_ALT2", 0, "Selecting Pad: GPIO_SD_B1_00 for Mode: ALT2">,
        Enum<"GPIO_EMC_12_ALT4", 1, "Selecting Pad: GPIO_EMC_12 for Mode: ALT4">,
        Enum<"GPIO_EMC_38_ALT1", 2, "Selecting Pad: GPIO_EMC_38 for Mode: ALT1">,
        Enum<"GPIO_AD_B0_10_ALT1", 3, "Selecting Pad: GPIO_AD_B0_10 for Mode: ALT1">,
        Enum<"GPIO_B1_00_ALT6", 4, "Selecting Pad: GPIO_B1_00 for Mode: ALT6">,
      ]>,
    ], "FLEXPWM1_PWMA3_SELECT_INPUT DAISY Register">,
    Register<"FLEXPWM1_PWMA0_SELECT_INPUT", 0x458, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_23_ALT1", 0, "Selecting Pad: GPIO_EMC_23 for Mode: ALT1">,
        Enum<"GPIO_SD_B0_00_ALT1", 1, "Selecting Pad: GPIO_SD_B0_00 for Mode: ALT1">,
      ]>,
    ], "FLEXPWM1_PWMA0_SELECT_INPUT DAISY Register">,
    Register<"FLEXPWM1_PWMA1_SELECT_INPUT", 0x45c, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_25_ALT1", 0, "Selecting Pad: GPIO_EMC_25 for Mode: ALT1">,
        Enum<"GPIO_SD_B0_02_ALT1", 1, "Selecting Pad: GPIO_SD_B0_02 for Mode: ALT1">,
      ]>,
    ], "FLEXPWM1_PWMA1_SELECT_INPUT DAISY Register">,
    Register<"FLEXPWM1_PWMA2_SELECT_INPUT", 0x460, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_27_ALT1", 0, "Selecting Pad: GPIO_EMC_27 for Mode: ALT1">,
        Enum<"GPIO_SD_B0_04_ALT1", 1, "Selecting Pad: GPIO_SD_B0_04 for Mode: ALT1">,
      ]>,
    ], "FLEXPWM1_PWMA2_SELECT_INPUT DAISY Register">,
    Register<"FLEXPWM1_PWMB3_SELECT_INPUT", 0x464, 32, [
      Field<"DAISY", 0, 3, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B1_01_ALT2", 0, "Selecting Pad: GPIO_SD_B1_01 for Mode: ALT2">,
        Enum<"GPIO_EMC_13_ALT4", 1, "Selecting Pad: GPIO_EMC_13 for Mode: ALT4">,
        Enum<"GPIO_EMC_39_ALT1", 2, "Selecting Pad: GPIO_EMC_39 for Mode: ALT1">,
        Enum<"GPIO_AD_B0_11_ALT1", 3, "Selecting Pad: GPIO_AD_B0_11 for Mode: ALT1">,
        Enum<"GPIO_B1_01_ALT6", 4, "Selecting Pad: GPIO_B1_01 for Mode: ALT6">,
      ]>,
    ], "FLEXPWM1_PWMB3_SELECT_INPUT DAISY Register">,
    Register<"FLEXPWM1_PWMB0_SELECT_INPUT", 0x468, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_24_ALT1", 0, "Selecting Pad: GPIO_EMC_24 for Mode: ALT1">,
        Enum<"GPIO_SD_B0_01_ALT1", 1, "Selecting Pad: GPIO_SD_B0_01 for Mode: ALT1">,
      ]>,
    ], "FLEXPWM1_PWMB0_SELECT_INPUT DAISY Register">,
    Register<"FLEXPWM1_PWMB1_SELECT_INPUT", 0x46c, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_26_ALT1", 0, "Selecting Pad: GPIO_EMC_26 for Mode: ALT1">,
        Enum<"GPIO_SD_B0_03_ALT1", 1, "Selecting Pad: GPIO_SD_B0_03 for Mode: ALT1">,
      ]>,
    ], "FLEXPWM1_PWMB1_SELECT_INPUT DAISY Register">,
    Register<"FLEXPWM1_PWMB2_SELECT_INPUT", 0x470, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_28_ALT1", 0, "Selecting Pad: GPIO_EMC_28 for Mode: ALT1">,
        Enum<"GPIO_SD_B0_05_ALT1", 1, "Selecting Pad: GPIO_SD_B0_05 for Mode: ALT1">,
      ]>,
    ], "FLEXPWM1_PWMB2_SELECT_INPUT DAISY Register">,
    Register<"FLEXPWM2_PWMA3_SELECT_INPUT", 0x474, 32, [
      Field<"DAISY", 0, 3, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B1_02_ALT2", 0, "Selecting Pad: GPIO_SD_B1_02 for Mode: ALT2">,
        Enum<"GPIO_EMC_19_ALT1", 1, "Selecting Pad: GPIO_EMC_19 for Mode: ALT1">,
        Enum<"GPIO_AD_B0_00_ALT0", 2, "Selecting Pad: GPIO_AD_B0_00 for Mode: ALT0">,
        Enum<"GPIO_AD_B0_09_ALT1", 3, "Selecting Pad: GPIO_AD_B0_09 for Mode: ALT1">,
        Enum<"GPIO_B1_02_ALT6", 4, "Selecting Pad: GPIO_B1_02 for Mode: ALT6">,
      ]>,
    ], "FLEXPWM2_PWMA3_SELECT_INPUT DAISY Register">,
    Register<"FLEXPWM2_PWMA0_SELECT_INPUT", 0x478, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_06_ALT1", 0, "Selecting Pad: GPIO_EMC_06 for Mode: ALT1">,
        Enum<"GPIO_B0_06_ALT2", 1, "Selecting Pad: GPIO_B0_06 for Mode: ALT2">,
      ]>,
    ], "FLEXPWM2_PWMA0_SELECT_INPUT DAISY Register">,
    Register<"FLEXPWM2_PWMA1_SELECT_INPUT", 0x47c, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_08_ALT1", 0, "Selecting Pad: GPIO_EMC_08 for Mode: ALT1">,
        Enum<"GPIO_B0_08_ALT2", 1, "Selecting Pad: GPIO_B0_08 for Mode: ALT2">,
      ]>,
    ], "FLEXPWM2_PWMA1_SELECT_INPUT DAISY Register">,
    Register<"FLEXPWM2_PWMA2_SELECT_INPUT", 0x480, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_10_ALT1", 0, "Selecting Pad: GPIO_EMC_10 for Mode: ALT1">,
        Enum<"GPIO_B0_10_ALT2", 1, "Selecting Pad: GPIO_B0_10 for Mode: ALT2">,
      ]>,
    ], "FLEXPWM2_PWMA2_SELECT_INPUT DAISY Register">,
    Register<"FLEXPWM2_PWMB3_SELECT_INPUT", 0x484, 32, [
      Field<"DAISY", 0, 2, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B1_03_ALT2", 0, "Selecting Pad: GPIO_SD_B1_03 for Mode: ALT2">,
        Enum<"GPIO_EMC_20_ALT1", 1, "Selecting Pad: GPIO_EMC_20 for Mode: ALT1">,
        Enum<"GPIO_AD_B0_01_ALT0", 2, "Selecting Pad: GPIO_AD_B0_01 for Mode: ALT0">,
        Enum<"GPIO_B1_03_ALT6", 3, "Selecting Pad: GPIO_B1_03 for Mode: ALT6">,
      ]>,
    ], "FLEXPWM2_PWMB3_SELECT_INPUT DAISY Register">,
    Register<"FLEXPWM2_PWMB0_SELECT_INPUT", 0x488, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_07_ALT1", 0, "Selecting Pad: GPIO_EMC_07 for Mode: ALT1">,
        Enum<"GPIO_B0_07_ALT2", 1, "Selecting Pad: GPIO_B0_07 for Mode: ALT2">,
      ]>,
    ], "FLEXPWM2_PWMB0_SELECT_INPUT DAISY Register">,
    Register<"FLEXPWM2_PWMB1_SELECT_INPUT", 0x48c, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_09_ALT1", 0, "Selecting Pad: GPIO_EMC_09 for Mode: ALT1">,
        Enum<"GPIO_B0_09_ALT2", 1, "Selecting Pad: GPIO_B0_09 for Mode: ALT2">,
      ]>,
    ], "FLEXPWM2_PWMB1_SELECT_INPUT DAISY Register">,
    Register<"FLEXPWM2_PWMB2_SELECT_INPUT", 0x490, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_11_ALT1", 0, "Selecting Pad: GPIO_EMC_11 for Mode: ALT1">,
        Enum<"GPIO_B0_11_ALT2", 1, "Selecting Pad: GPIO_B0_11 for Mode: ALT2">,
      ]>,
    ], "FLEXPWM2_PWMB2_SELECT_INPUT DAISY Register">,
    Register<"FLEXPWM4_PWMA0_SELECT_INPUT", 0x494, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_00_ALT1", 0, "Selecting Pad: GPIO_EMC_00 for Mode: ALT1">,
        Enum<"GPIO_AD_B1_08_ALT1", 1, "Selecting Pad: GPIO_AD_B1_08 for Mode: ALT1">,
      ]>,
    ], "FLEXPWM4_PWMA0_SELECT_INPUT DAISY Register">,
    Register<"FLEXPWM4_PWMA1_SELECT_INPUT", 0x498, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_02_ALT1", 0, "Selecting Pad: GPIO_EMC_02 for Mode: ALT1">,
        Enum<"GPIO_AD_B1_09_ALT1", 1, "Selecting Pad: GPIO_AD_B1_09 for Mode: ALT1">,
      ]>,
    ], "FLEXPWM4_PWMA1_SELECT_INPUT DAISY Register">,
    Register<"FLEXPWM4_PWMA2_SELECT_INPUT", 0x49c, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_04_ALT1", 0, "Selecting Pad: GPIO_EMC_04 for Mode: ALT1">,
        Enum<"GPIO_B1_14_ALT1", 1, "Selecting Pad: GPIO_B1_14 for Mode: ALT1">,
      ]>,
    ], "FLEXPWM4_PWMA2_SELECT_INPUT DAISY Register">,
    Register<"FLEXPWM4_PWMA3_SELECT_INPUT", 0x4a0, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_17_ALT1", 0, "Selecting Pad: GPIO_EMC_17 for Mode: ALT1">,
        Enum<"GPIO_B1_15_ALT1", 1, "Selecting Pad: GPIO_B1_15 for Mode: ALT1">,
      ]>,
    ], "FLEXPWM4_PWMA3_SELECT_INPUT DAISY Register">,
    Register<"FLEXSPIA_DQS_SELECT_INPUT", 0x4a4, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B1_05_ALT1", 0, "Selecting Pad: GPIO_SD_B1_05 for Mode: ALT1">,
        Enum<"GPIO_AD_B1_09_ALT0", 1, "Selecting Pad: GPIO_AD_B1_09 for Mode: ALT0">,
      ]>,
    ], "FLEXSPIA_DQS_SELECT_INPUT DAISY Register">,
    Register<"FLEXSPIA_DATA0_SELECT_INPUT", 0x4a8, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B1_08_ALT1", 0, "Selecting Pad: GPIO_SD_B1_08 for Mode: ALT1">,
        Enum<"GPIO_AD_B1_13_ALT0", 1, "Selecting Pad: GPIO_AD_B1_13 for Mode: ALT0">,
      ]>,
    ], "FLEXSPIA_DATA0_SELECT_INPUT DAISY Register">,
    Register<"FLEXSPIA_DATA1_SELECT_INPUT", 0x4ac, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B1_09_ALT1", 0, "Selecting Pad: GPIO_SD_B1_09 for Mode: ALT1">,
        Enum<"GPIO_AD_B1_12_ALT0", 1, "Selecting Pad: GPIO_AD_B1_12 for Mode: ALT0">,
      ]>,
    ], "FLEXSPIA_DATA1_SELECT_INPUT DAISY Register">,
    Register<"FLEXSPIA_DATA2_SELECT_INPUT", 0x4b0, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B1_10_ALT1", 0, "Selecting Pad: GPIO_SD_B1_10 for Mode: ALT1">,
        Enum<"GPIO_AD_B1_11_ALT0", 1, "Selecting Pad: GPIO_AD_B1_11 for Mode: ALT0">,
      ]>,
    ], "FLEXSPIA_DATA2_SELECT_INPUT DAISY Register">,
    Register<"FLEXSPIA_DATA3_SELECT_INPUT", 0x4b4, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B1_11_ALT1", 0, "Selecting Pad: GPIO_SD_B1_11 for Mode: ALT1">,
        Enum<"GPIO_AD_B1_10_ALT0", 1, "Selecting Pad: GPIO_AD_B1_10 for Mode: ALT0">,
      ]>,
    ], "FLEXSPIA_DATA3_SELECT_INPUT DAISY Register">,
    Register<"FLEXSPIB_DATA0_SELECT_INPUT", 0x4b8, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B1_03_ALT1", 0, "Selecting Pad: GPIO_SD_B1_03 for Mode: ALT1">,
        Enum<"GPIO_AD_B1_07_ALT0", 1, "Selecting Pad: GPIO_AD_B1_07 for Mode: ALT0">,
      ]>,
    ], "FLEXSPIB_DATA0_SELECT_INPUT DAISY Register">,
    Register<"FLEXSPIB_DATA1_SELECT_INPUT", 0x4bc, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B1_02_ALT1", 0, "Selecting Pad: GPIO_SD_B1_02 for Mode: ALT1">,
        Enum<"GPIO_AD_B1_06_ALT0", 1, "Selecting Pad: GPIO_AD_B1_06 for Mode: ALT0">,
      ]>,
    ], "FLEXSPIB_DATA1_SELECT_INPUT DAISY Register">,
    Register<"FLEXSPIB_DATA2_SELECT_INPUT", 0x4c0, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B1_01_ALT1", 0, "Selecting Pad: GPIO_SD_B1_01 for Mode: ALT1">,
        Enum<"GPIO_AD_B1_05_ALT0", 1, "Selecting Pad: GPIO_AD_B1_05 for Mode: ALT0">,
      ]>,
    ], "FLEXSPIB_DATA2_SELECT_INPUT DAISY Register">,
    Register<"FLEXSPIB_DATA3_SELECT_INPUT", 0x4c4, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B1_00_ALT1", 0, "Selecting Pad: GPIO_SD_B1_00 for Mode: ALT1">,
        Enum<"GPIO_AD_B1_04_ALT0", 1, "Selecting Pad: GPIO_AD_B1_04 for Mode: ALT0">,
      ]>,
    ], "FLEXSPIB_DATA3_SELECT_INPUT DAISY Register">,
    Register<"FLEXSPIA_SCK_SELECT_INPUT", 0x4c8, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B1_07_ALT1", 0, "Selecting Pad: GPIO_SD_B1_07 for Mode: ALT1">,
        Enum<"GPIO_AD_B1_14_ALT0", 1, "Selecting Pad: GPIO_AD_B1_14 for Mode: ALT0">,
      ]>,
    ], "FLEXSPIA_SCK_SELECT_INPUT DAISY Register">,
    Register<"LPI2C1_SCL_SELECT_INPUT", 0x4cc, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B1_04_ALT2", 0, "Selecting Pad: GPIO_SD_B1_04 for Mode: ALT2">,
        Enum<"GPIO_AD_B1_00_ALT3", 1, "Selecting Pad: GPIO_AD_B1_00 for Mode: ALT3">,
      ]>,
    ], "LPI2C1_SCL_SELECT_INPUT DAISY Register">,
    Register<"LPI2C1_SDA_SELECT_INPUT", 0x4d0, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B1_05_ALT2", 0, "Selecting Pad: GPIO_SD_B1_05 for Mode: ALT2">,
        Enum<"GPIO_AD_B1_01_ALT3", 1, "Selecting Pad: GPIO_AD_B1_01 for Mode: ALT3">,
      ]>,
    ], "LPI2C1_SDA_SELECT_INPUT DAISY Register">,
    Register<"LPI2C2_SCL_SELECT_INPUT", 0x4d4, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B1_11_ALT3", 0, "Selecting Pad: GPIO_SD_B1_11 for Mode: ALT3">,
        Enum<"GPIO_B0_04_ALT2", 1, "Selecting Pad: GPIO_B0_04 for Mode: ALT2">,
      ]>,
    ], "LPI2C2_SCL_SELECT_INPUT DAISY Register">,
    Register<"LPI2C2_SDA_SELECT_INPUT", 0x4d8, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B1_10_ALT3", 0, "Selecting Pad: GPIO_SD_B1_10 for Mode: ALT3">,
        Enum<"GPIO_B0_05_ALT2", 1, "Selecting Pad: GPIO_B0_05 for Mode: ALT2">,
      ]>,
    ], "LPI2C2_SDA_SELECT_INPUT DAISY Register">,
    Register<"LPI2C3_SCL_SELECT_INPUT", 0x4dc, 32, [
      Field<"DAISY", 0, 2, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_22_ALT2", 0, "Selecting Pad: GPIO_EMC_22 for Mode: ALT2">,
        Enum<"GPIO_SD_B0_00_ALT2", 1, "Selecting Pad: GPIO_SD_B0_00 for Mode: ALT2">,
        Enum<"GPIO_AD_B1_07_ALT1", 2, "Selecting Pad: GPIO_AD_B1_07 for Mode: ALT1">,
      ]>,
    ], "LPI2C3_SCL_SELECT_INPUT DAISY Register">,
    Register<"LPI2C3_SDA_SELECT_INPUT", 0x4e0, 32, [
      Field<"DAISY", 0, 2, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_21_ALT2", 0, "Selecting Pad: GPIO_EMC_21 for Mode: ALT2">,
        Enum<"GPIO_SD_B0_01_ALT2", 1, "Selecting Pad: GPIO_SD_B0_01 for Mode: ALT2">,
        Enum<"GPIO_AD_B1_06_ALT1", 2, "Selecting Pad: GPIO_AD_B1_06 for Mode: ALT1">,
      ]>,
    ], "LPI2C3_SDA_SELECT_INPUT DAISY Register">,
    Register<"LPI2C4_SCL_SELECT_INPUT", 0x4e4, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_12_ALT2", 0, "Selecting Pad: GPIO_EMC_12 for Mode: ALT2">,
        Enum<"GPIO_AD_B0_12_ALT0", 1, "Selecting Pad: GPIO_AD_B0_12 for Mode: ALT0">,
      ]>,
    ], "LPI2C4_SCL_SELECT_INPUT DAISY Register">,
    Register<"LPI2C4_SDA_SELECT_INPUT", 0x4e8, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_11_ALT2", 0, "Selecting Pad: GPIO_EMC_11 for Mode: ALT2">,
        Enum<"GPIO_AD_B0_13_ALT0", 1, "Selecting Pad: GPIO_AD_B0_13 for Mode: ALT0">,
      ]>,
    ], "LPI2C4_SDA_SELECT_INPUT DAISY Register">,
    Register<"LPSPI1_PCS0_SELECT_INPUT", 0x4ec, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B0_01_ALT4", 0, "Selecting Pad: GPIO_SD_B0_01 for Mode: ALT4">,
        Enum<"GPIO_EMC_30_ALT3", 1, "Selecting Pad: GPIO_EMC_30 for Mode: ALT3">,
      ]>,
    ], "LPSPI1_PCS0_SELECT_INPUT DAISY Register">,
    Register<"LPSPI1_SCK_SELECT_INPUT", 0x4f0, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_27_ALT3", 0, "Selecting Pad: GPIO_EMC_27 for Mode: ALT3">,
        Enum<"GPIO_SD_B0_00_ALT4", 1, "Selecting Pad: GPIO_SD_B0_00 for Mode: ALT4">,
      ]>,
    ], "LPSPI1_SCK_SELECT_INPUT DAISY Register">,
    Register<"LPSPI1_SDI_SELECT_INPUT", 0x4f4, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_29_ALT3", 0, "Selecting Pad: GPIO_EMC_29 for Mode: ALT3">,
        Enum<"GPIO_SD_B0_03_ALT4", 1, "Selecting Pad: GPIO_AD_B0_03 for Mode: ALT4">,
      ]>,
    ], "LPSPI1_SDI_SELECT_INPUT DAISY Register">,
    Register<"LPSPI1_SDO_SELECT_INPUT", 0x4f8, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_28_ALT3", 0, "Selecting Pad: GPIO_EMC_28 for Mode: ALT3">,
        Enum<"GPIO_SD_B0_02_ALT4", 1, "Selecting Pad: GPIO_SD_B0_02 for Mode: ALT4">,
      ]>,
    ], "LPSPI1_SDO_SELECT_INPUT DAISY Register">,
    Register<"LPSPI2_PCS0_SELECT_INPUT", 0x4fc, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B1_06_ALT4", 0, "Selecting Pad: GPIO_SD_B1_06 for Mode: ALT4">,
        Enum<"GPIO_EMC_01_ALT2", 1, "Selecting Pad: GPIO_EMC_01 for Mode: ALT2">,
      ]>,
    ], "LPSPI2_PCS0_SELECT_INPUT DAISY Register">,
    Register<"LPSPI2_SCK_SELECT_INPUT", 0x500, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B1_07_ALT4", 0, "Selecting Pad: GPIO_SD_B1_07 for Mode: ALT4">,
        Enum<"GPIO_EMC_00_ALT2", 1, "Selecting Pad: GPIO_EMC_00 for Mode: ALT2">,
      ]>,
    ], "LPSPI2_SCK_SELECT_INPUT DAISY Register">,
    Register<"LPSPI2_SDI_SELECT_INPUT", 0x504, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B1_09_ALT4", 0, "Selecting Pad: GPIO_SD_B1_09 for Mode: ALT4">,
        Enum<"GPIO_EMC_03_ALT2", 1, "Selecting Pad: GPIO_EMC_03 for Mode: ALT2">,
      ]>,
    ], "LPSPI2_SDI_SELECT_INPUT DAISY Register">,
    Register<"LPSPI2_SDO_SELECT_INPUT", 0x508, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B1_08_ALT4", 0, "Selecting Pad: GPIO_SD_B1_08 for Mode: ALT4">,
        Enum<"GPIO_EMC_02_ALT2", 1, "Selecting Pad: GPIO_EMC_02 for Mode: ALT2">,
      ]>,
    ], "LPSPI2_SDO_SELECT_INPUT DAISY Register">,
    Register<"LPSPI3_PCS0_SELECT_INPUT", 0x50c, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_AD_B0_03_ALT7", 0, "Selecting Pad: GPIO_AD_B0_03 for Mode: ALT7">,
        Enum<"GPIO_AD_B1_12_ALT2", 1, "Selecting Pad: GPIO_AD_B1_12 for Mode: ALT2">,
      ]>,
    ], "LPSPI3_PCS0_SELECT_INPUT DAISY Register">,
    Register<"LPSPI3_SCK_SELECT_INPUT", 0x510, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_AD_B0_00_ALT7", 0, "Selecting Pad: GPIO_AD_B0_00 for Mode: ALT7">,
        Enum<"GPIO_AD_B1_15", 1, "Selecting Pad: GPIO_AD_B1_15 for Mode: ALT2">,
      ]>,
    ], "LPSPI3_SCK_SELECT_INPUT DAISY Register">,
    Register<"LPSPI3_SDI_SELECT_INPUT", 0x514, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_AD_B0_02_ALT7", 0, "Selecting Pad: GPIO_AD_B0_02 for Mode: ALT7">,
        Enum<"GPIO_AD_B1_13_ALT2", 1, "Selecting Pad: GPIO_AD_B1_13 for Mode: ALT2">,
      ]>,
    ], "LPSPI3_SDI_SELECT_INPUT DAISY Register">,
    Register<"LPSPI3_SDO_SELECT_INPUT", 0x518, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_AD_B0_01_ALT7", 0, "Selecting Pad: GPIO_AD_B0_01 for Mode: ALT7">,
        Enum<"GPIO_AD_B1_14_ALT2", 1, "Selecting Pad: GPIO_AD_B1_14 for Mode: ALT2">,
      ]>,
    ], "LPSPI3_SDO_SELECT_INPUT DAISY Register">,
    Register<"LPSPI4_PCS0_SELECT_INPUT", 0x51c, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_B0_00_ALT3", 0, "Selecting Pad: GPIO_B0_00 for Mode: ALT3">,
        Enum<"GPIO_B1_04_ALT1", 1, "Selecting Pad:GPIO_B1_04 for Mode: ALT1">,
      ]>,
    ], "LPSPI4_PCS0_SELECT_INPUT DAISY Register">,
    Register<"LPSPI4_SCK_SELECT_INPUT", 0x520, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_B0_03_ALT3", 0, "Selecting Pad: GPIO_B0_03 for Mode: ALT3">,
        Enum<"GPIO_B1_07_ALT1", 1, "Selecting Pad: GPIO_B1_07 for Mode: ALT1">,
      ]>,
    ], "LPSPI4_SCK_SELECT_INPUT DAISY Register">,
    Register<"LPSPI4_SDI_SELECT_INPUT", 0x524, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_B0_01_ALT3", 0, "Selecting Pad: GPIO_B0_01 for Mode: ALT3">,
        Enum<"GPIO_B1_05_ALT1", 1, "Selecting Pad: GPIO_B1_05 for Mode: ALT1">,
      ]>,
    ], "LPSPI4_SDI_SELECT_INPUT DAISY Register">,
    Register<"LPSPI4_SDO_SELECT_INPUT", 0x528, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_B0_02_ALT3", 0, "Selecting Pad: GPIO_B0_02 for Mode: ALT3">,
        Enum<"GPIO_B1_06_ALT1", 1, "Selecting Pad: GPIO_B1_06 for Mode: ALT1">,
      ]>,
    ], "LPSPI4_SDO_SELECT_INPUT DAISY Register">,
    Register<"LPUART2_RX_SELECT_INPUT", 0x52c, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B1_10_ALT2", 0, "Selecting Pad: GPIO_SD_B1_10 for Mode: ALT2">,
        Enum<"GPIO_AD_B1_03_ALT2", 1, "Selecting Pad: GPIO_AD_B1_03 for Mode: ALT2">,
      ]>,
    ], "LPUART2_RX_SELECT_INPUT DAISY Register">,
    Register<"LPUART2_TX_SELECT_INPUT", 0x530, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B1_11_ALT2", 0, "Selecting Pad: GPIO_SD_B1_11 for Mode: ALT2">,
        Enum<"GPIO_AD_B1_02_ALT2", 1, "Selecting Pad: GPIO_AD_B1_02 for Mode: ALT2">,
      ]>,
    ], "LPUART2_TX_SELECT_INPUT DAISY Register">,
    Register<"LPUART3_CTS_B_SELECT_INPUT", 0x534, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_15_ALT2", 0, "Selecting Pad: GPIO_EMC_15 for Mode: ALT2">,
        Enum<"GPIO_AD_B1_04_ALT2", 1, "Selecting Pad: GPIO_AD_B1_04 for Mode: ALT2">,
      ]>,
    ], "LPUART3_CTS_B_SELECT_INPUT DAISY Register">,
    Register<"LPUART3_RX_SELECT_INPUT", 0x538, 32, [
      Field<"DAISY", 0, 2, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_AD_B1_07_ALT2", 0, "Selecting Pad: GPIO_AD_B1_07 for Mode: ALT2">,
        Enum<"GPIO_EMC_14_ALT2", 1, "Selecting Pad: GPIO_EMC_14 for Mode: ALT2">,
        Enum<"GPIO_B0_09_ALT3", 2, "Selecting Pad: GPIO_B0_09 for Mode: ALT3">,
      ]>,
    ], "LPUART3_RX_SELECT_INPUT DAISY Register">,
    Register<"LPUART3_TX_SELECT_INPUT", 0x53c, 32, [
      Field<"DAISY", 0, 2, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_AD_B1_06_ALT2", 0, "Selecting Pad: GPIO_AD_B1_06 for Mode: ALT2">,
        Enum<"GPIO_EMC_13_ALT2", 1, "Selecting Pad: GPIO_EMC_13 for Mode: ALT2">,
        Enum<"GPIO_B0_08_ALT3", 2, "Selecting Pad: GPIO_B0_08 for Mode: ALT3">,
      ]>,
    ], "LPUART3_TX_SELECT_INPUT DAISY Register">,
    Register<"LPUART4_RX_SELECT_INPUT", 0x540, 32, [
      Field<"DAISY", 0, 2, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B1_01_ALT4", 0, "Selecting Pad: GPIO_SD_B1_01 for Mode: ALT4">,
        Enum<"GPIO_EMC_20_ALT2", 1, "Selecting Pad: GPIO_EMC_20 for Mode: ALT2">,
        Enum<"GPIO_B1_01_ALT2", 2, "Selecting Pad: GPIO_B1_01 for Mode: ALT2">,
      ]>,
    ], "LPUART4_RX_SELECT_INPUT DAISY Register">,
    Register<"LPUART4_TX_SELECT_INPUT", 0x544, 32, [
      Field<"DAISY", 0, 2, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B1_00_ALT4", 0, "Selecting Pad: GPIO_SD_B1_00 for Mode: ALT4">,
        Enum<"GPIO_EMC_19_ALT2", 1, "Selecting Pad: GPIO_EMC_19 for Mode: ALT2">,
        Enum<"GPIO_B1_00_ALT2", 2, "Selecting Pad: GPIO_B1_00 for Mode: ALT2">,
      ]>,
    ], "LPUART4_TX_SELECT_INPUT DAISY Register">,
    Register<"LPUART5_RX_SELECT_INPUT", 0x548, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_24_ALT2", 0, "Selecting Pad: GPIO_EMC_24 for Mode: ALT2">,
        Enum<"GPIO_B1_13_ALT1", 1, "Selecting Pad: GPIO_B1_13 for Mode: ALT1">,
      ]>,
    ], "LPUART5_RX_SELECT_INPUT DAISY Register">,
    Register<"LPUART5_TX_SELECT_INPUT", 0x54c, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_23_ALT2", 0, "Selecting Pad: GPIO_EMC_23 for Mode: ALT2">,
        Enum<"GPIO_B1_12_ALT1", 1, "Selecting Pad: GPIO_B1_12 for Mode: ALT1">,
      ]>,
    ], "LPUART5_TX_SELECT_INPUT DAISY Register">,
    Register<"LPUART6_RX_SELECT_INPUT", 0x550, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_26_ALT2", 0, "Selecting Pad: GPIO_EMC_26 for Mode: ALT2">,
        Enum<"GPIO_AD_B0_03_ALT2", 1, "Selecting Pad: GPIO_AD_B0_03 for Mode: ALT2">,
      ]>,
    ], "LPUART6_RX_SELECT_INPUT DAISY Register">,
    Register<"LPUART6_TX_SELECT_INPUT", 0x554, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_25_ALT2", 0, "Selecting Pad: GPIO_EMC_25 for Mode: ALT2">,
        Enum<"GPIO_AD_B0_02_ALT2", 1, "Selecting Pad: GPIO_AD_B0_02 for Mode: ALT2">,
      ]>,
    ], "LPUART6_TX_SELECT_INPUT DAISY Register">,
    Register<"LPUART7_RX_SELECT_INPUT", 0x558, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B1_09_ALT2", 0, "Selecting Pad: GPIO_SD_B1_09 for Mode: ALT2">,
        Enum<"GPIO_EMC_32_ALT2", 1, "Selecting Pad: GPIO_EMC_32 for Mode: ALT2">,
      ]>,
    ], "LPUART7_RX_SELECT_INPUT DAISY Register">,
    Register<"LPUART7_TX_SELECT_INPUT", 0x55c, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B1_08_ALT2", 0, "Selecting Pad: GPIO_SD_B1_08 for Mode: ALT2">,
        Enum<"GPIO_EMC_31_ALT2", 1, "Selecting Pad:GPIO_EMC_31 for Mode: ALT2">,
      ]>,
    ], "LPUART7_TX_SELECT_INPUT DAISY Register">,
    Register<"LPUART8_RX_SELECT_INPUT", 0x560, 32, [
      Field<"DAISY", 0, 2, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B0_05_ALT2", 0, "Selecting Pad: GPIO_SD_B0_05 for Mode: ALT2">,
        Enum<"GPIO_AD_B1_11_ALT2", 1, "Selecting Pad: GPIO_AD_B1_11 for Mode: ALT2">,
        Enum<"GPIO_EMC_39_ALT2", 2, "Selecting Pad: GPIO_EMC_39 for Mode: ALT2">,
      ]>,
    ], "LPUART8_RX_SELECT_INPUT DAISY Register">,
    Register<"LPUART8_TX_SELECT_INPUT", 0x564, 32, [
      Field<"DAISY", 0, 2, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B0_04_ALT2", 0, "Selecting Pad: GPIO_SD_B0_04 for Mode: ALT2">,
        Enum<"GPIO_AD_B1_10_ALT2", 1, "Selecting Pad: GPIO_AD_B1_10 for Mode: ALT2">,
        Enum<"GPIO_EMC_38_ALT2", 2, "Selecting Pad: GPIO_EMC_38 for Mode: ALT2">,
      ]>,
    ], "LPUART8_TX_SELECT_INPUT DAISY Register">,
    Register<"NMI_SELECT_INPUT", 0x568, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_AD_B0_12_ALT7", 0, "Selecting Pad: GPIO_AD_B0_12 for Mode: ALT7">,
        Enum<"WAKEUP_ALT7", 1, "Selecting Pad: WAKEUP for Mode: ALT7">,
      ]>,
    ], "NMI_GLUE_NMI_SELECT_INPUT DAISY Register">,
    Register<"QTIMER2_TIMER0_SELECT_INPUT", 0x56c, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_19_ALT4", 0, "Selecting Pad: GPIO_EMC_19 for Mode: ALT4">,
        Enum<"GPIO_B0_03_ALT1", 1, "Selecting Pad: GPIO_B0_03 for Mode: ALT1">,
      ]>,
    ], "QTIMER2_TIMER0_SELECT_INPUT DAISY Register">,
    Register<"QTIMER2_TIMER1_SELECT_INPUT", 0x570, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_20_ALT4", 0, "Selecting Pad: GPIO_EMC_20 for Mode: ALT4">,
        Enum<"GPIO_B0_04_ALT1", 1, "Selecting Pad: GPIO_B0_04 for Mode: ALT1">,
      ]>,
    ], "QTIMER2_TIMER1_SELECT_INPUT DAISY Register">,
    Register<"QTIMER2_TIMER2_SELECT_INPUT", 0x574, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_21_ALT4", 0, "Selecting Pad: GPIO_EMC_21 for Mode: ALT4">,
        Enum<"GPIO_B0_05_ALT1", 1, "Selecting Pad: GPIO_B0_05 for Mode: ALT1">,
      ]>,
    ], "QTIMER2_TIMER2_SELECT_INPUT DAISY Register">,
    Register<"QTIMER2_TIMER3_SELECT_INPUT", 0x578, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_22_ALT4", 0, "Selecting Pad: GPIO_EMC_22 for Mode: ALT4">,
        Enum<"GPIO_B1_09_ALT1", 1, "Selecting Pad: GPIO_B1_09 for Mode: ALT1">,
      ]>,
    ], "QTIMER2_TIMER3_SELECT_INPUT DAISY Register">,
    Register<"QTIMER3_TIMER0_SELECT_INPUT", 0x57c, 32, [
      Field<"DAISY", 0, 2, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_15_ALT4", 0, "Selecting Pad: GPIO_EMC_15 for Mode: ALT4">,
        Enum<"GPIO_AD_B1_00_ALT1", 1, "Selecting Pad: GPIO_AD_B1_00 for Mode: ALT1">,
        Enum<"GPIO_B0_06_ALT1", 2, "Selecting Pad: GPIO_B0_06 for Mode: ALT1">,
      ]>,
    ], "QTIMER3_TIMER0_SELECT_INPUT DAISY Register">,
    Register<"QTIMER3_TIMER1_SELECT_INPUT", 0x580, 32, [
      Field<"DAISY", 0, 2, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_AD_B1_01_ALT1", 0, "Selecting Pad: GPIO_AD_B1_01 for Mode: ALT1">,
        Enum<"GPIO_EMC_16_ALT4", 1, "Selecting Pad: GPIO_EMC_16 for Mode: ALT4">,
        Enum<"GPIO_B0_07_ALT1", 2, "Selecting Pad: GPIO_B0_07 for Mode: ALT1">,
      ]>,
    ], "QTIMER3_TIMER1_SELECT_INPUT DAISY Register">,
    Register<"QTIMER3_TIMER2_SELECT_INPUT", 0x584, 32, [
      Field<"DAISY", 0, 2, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_17_ALT4", 0, "Selecting Pad: GPIO_EMC_17 for Mode: ALT4">,
        Enum<"GPIO_AD_B1_02_ALT1", 1, "Selecting Pad: GPIO_AD_B1_02 for Mode: ALT1">,
        Enum<"GPIO_B0_08_ALT1", 2, "Selecting Pad: GPIO_B0_08 for Mode: ALT1">,
      ]>,
    ], "QTIMER3_TIMER2_SELECT_INPUT DAISY Register">,
    Register<"QTIMER3_TIMER3_SELECT_INPUT", 0x588, 32, [
      Field<"DAISY", 0, 2, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_18_ALT4", 0, "Selecting Pad: GPIO_EMC_18 for Mode: ALT4">,
        Enum<"GPIO_AD_B1_03_ALT1", 1, "Selecting Pad: GPIO_AD_B1_03 for Mode: ALT1">,
        Enum<"GPIO_B1_10_ALT1", 2, "Selecting Pad: GPIO_B1_10 for Mode: ALT1">,
      ]>,
    ], "QTIMER3_TIMER3_SELECT_INPUT DAISY Register">,
    Register<"SAI1_MCLK2_SELECT_INPUT", 0x58c, 32, [
      Field<"DAISY", 0, 2, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B1_03_ALT3", 0, "Selecting Pad: GPIO_SD_B1_03 for Mode: ALT3">,
        Enum<"GPIO_AD_B1_09_ALT3", 1, "Selecting Pad: GPIO_AD_B1_09 for Mode: ALT3">,
        Enum<"GPIO_B0_13_ALT3", 2, "Selecting Pad: GPIO_B0_13 for Mode: ALT3">,
      ]>,
    ], "SAI1_MCLK2_SELECT_INPUT DAISY Register">,
    Register<"SAI1_RX_BCLK_SELECT_INPUT", 0x590, 32, [
      Field<"DAISY", 0, 2, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B1_05_ALT3", 0, "Selecting Pad: GPIO_SD_B1_05 for Mode: ALT3">,
        Enum<"GPIO_AD_B1_11_ALT3", 1, "Selecting Pad: GPIO_AD_B1_11 for Mode: ALT3">,
        Enum<"GPIO_B0_15_ALT3", 2, "Selecting Pad: GPIO_B0_15 for Mode: ALT3">,
      ]>,
    ], "SAI1_RX_BCLK_SELECT_INPUT DAISY Register">,
    Register<"SAI1_RX_DATA0_SELECT_INPUT", 0x594, 32, [
      Field<"DAISY", 0, 2, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B1_06_ALT3", 0, "Selecting Pad: GPIO_SD_B1_06 for Mode: ALT3">,
        Enum<"GPIO_AD_B1_12_ALT3", 1, "Selecting Pad: GPIO_AD_B1_12 for Mode: ALT3">,
        Enum<"GPIO_B1_00_ALT3", 2, "Selecting Pad: GPIO_B1_00 for Mode: ALT3">,
      ]>,
    ], "SAI1_RX_DATA0_SELECT_INPUT DAISY Register">,
    Register<"SAI1_RX_DATA1_SELECT_INPUT", 0x598, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B1_00_ALT3", 0, "Selecting Pad: GPIO_SD_B1_00 for Mode: ALT3">,
        Enum<"GPIO_B0_10_ALT3", 1, "Selecting Pad: GPIO_B0_10 for Mode: ALT3">,
      ]>,
    ], "SAI1_RX_DATA1_SELECT_INPUT DAISY Register">,
    Register<"SAI1_RX_DATA2_SELECT_INPUT", 0x59c, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B1_01_ALT3", 0, "Selecting Pad: GPIO_SD_B1_01 for Mode: ALT3">,
        Enum<"GPIO_B0_11_ALT3", 1, "Selecting Pad: GPIO_B0_11 for Mode: ALT3">,
      ]>,
    ], "SAI1_RX_DATA2_SELECT_INPUT DAISY Register">,
    Register<"SAI1_RX_DATA3_SELECT_INPUT", 0x5a0, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B1_02_ALT3", 0, "Selecting Pad: GPIO_SD_B1_02 for Mode: ALT3">,
        Enum<"GPIO_B0_12_ALT3", 1, "Selecting Pad: GPIO_B0_12 for Mode: ALT3">,
      ]>,
    ], "SAI1_RX_DATA3_SELECT_INPUT DAISY Register">,
    Register<"SAI1_RX_SYNC_SELECT_INPUT", 0x5a4, 32, [
      Field<"DAISY", 0, 2, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B1_04_ALT3", 0, "Selecting Pad: GPIO_SD_B1_04 for Mode: ALT3">,
        Enum<"GPIO_AD_B1_10_ALT3", 1, "Selecting Pad: GPIO_AD_B1_10 for Mode: ALT3">,
        Enum<"GPIO_B0_14_ALT3", 2, "Selecting Pad: GPIO_B0_14 for Mode: ALT3">,
      ]>,
    ], "SAI1_RX_SYNC_SELECT_INPUT DAISY Register">,
    Register<"SAI1_TX_BCLK_SELECT_INPUT", 0x5a8, 32, [
      Field<"DAISY", 0, 2, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B1_08_ALT3", 0, "Selecting Pad: GPIO_SD_B1_08 for Mode: ALT3">,
        Enum<"GPIO_AD_B1_14_ALT3", 1, "Selecting Pad: GPIO_AD_B1_14 for Mode: ALT3">,
        Enum<"GPIO_B1_02_ALT3", 2, "Selecting Pad: GPIO_B1_02 for Mode: ALT3">,
      ]>,
    ], "SAI1_TX_BCLK_SELECT_INPUT DAISY Register">,
    Register<"SAI1_TX_SYNC_SELECT_INPUT", 0x5ac, 32, [
      Field<"DAISY", 0, 2, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B1_09_ALT3", 0, "Selecting Pad: GPIO_SD_B1_09 for Mode: ALT3">,
        Enum<"GPIO_AD_B1_15_ALT3", 1, "Selecting Pad: GPIO_AD_B1_15 for Mode: ALT3">,
        Enum<"GPIO_B1_03_ALT3", 2, "Selecting Pad: GPIO_B1_03 for Mode: ALT3">,
      ]>,
    ], "SAI1_TX_SYNC_SELECT_INPUT DAISY Register">,
    Register<"SAI2_MCLK2_SELECT_INPUT", 0x5b0, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_07_ALT2", 0, "Selecting Pad: GPIO_EMC_07 for Mode: ALT2">,
        Enum<"GPIO_AD_B0_10_ALT3", 1, "Selecting Pad: GPIO_AD_B0_10 for Mode: ALT3">,
      ]>,
    ], "SAI2_MCLK2_SELECT_INPUT DAISY Register">,
    Register<"SAI2_RX_BCLK_SELECT_INPUT", 0x5b4, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_10_ALT2", 0, "Selecting Pad: GPIO_EMC_10 for Mode: ALT2">,
        Enum<"GPIO_AD_B0_06_ALT3", 1, "Selecting Pad: GPIO_AD_B0_06 for Mode: ALT3">,
      ]>,
    ], "SAI2_RX_BCLK_SELECT_INPUT DAISY Register">,
    Register<"SAI2_RX_DATA0_SELECT_INPUT", 0x5b8, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_08_ALT2", 0, "Selecting Pad: GPIO_EMC_08 for Mode: ALT2">,
        Enum<"GPIO_AD_B0_08_ALT3", 1, "Selecting Pad: GPIO_AD_B0_08 for Mode: ALT3">,
      ]>,
    ], "SAI2_RX_DATA0_SELECT_INPUT DAISY Register">,
    Register<"SAI2_RX_SYNC_SELECT_INPUT", 0x5bc, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_09_ALT2", 0, "Selecting Pad: GPIO_EMC_09 for Mode: ALT2">,
        Enum<"GPIO_AD_B0_07_ALT3", 1, "Selecting Pad: GPIO_AD_B0_07 for Mode: ALT3">,
      ]>,
    ], "SAI2_RX_SYNC_SELECT_INPUT DAISY Register">,
    Register<"SAI2_TX_BCLK_SELECT_INPUT", 0x5c0, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_06_ALT2", 0, "Selecting Pad: GPIO_EMC_06 for Mode: ALT2">,
        Enum<"GPIO_AD_B0_05_ALT3", 1, "Selecting Pad: GPIO_AD_B0_05 for Mode: ALT3">,
      ]>,
    ], "SAI2_TX_BCLK_SELECT_INPUT DAISY Register">,
    Register<"SAI2_TX_SYNC_SELECT_INPUT", 0x5c4, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_05_ALT2", 0, "Selecting Pad: GPIO_EMC_05 for Mode: ALT2">,
        Enum<"GPIO_AD_B0_04_ALT3", 1, "Selecting Pad: GPIO_AD_B0_04 for Mode: ALT3">,
      ]>,
    ], "SAI2_TX_SYNC_SELECT_INPUT DAISY Register">,
    Register<"SPDIF_IN_SELECT_INPUT", 0x5c8, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_AD_B1_03_ALT3", 0, "Selecting Pad: GPIO_AD_B1_03 for Mode: ALT3">,
        Enum<"GPIO_EMC_16_ALT3", 1, "Selecting Pad: GPIO_EMC_16 for Mode: ALT3">,
      ]>,
    ], "SPDIF_IN_SELECT_INPUT DAISY Register">,
    Register<"USB_OTG2_OC_SELECT_INPUT", 0x5cc, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_AD_B0_14_ALT0", 0, "Selecting Pad: GPIO_AD_B0_14 for Mode: ALT0">,
        Enum<"GPIO_EMC_40_ALT3", 1, "Selecting Pad: GPIO_EMC_40 for Mode: ALT3">,
      ]>,
    ], "USB_OTG2_OC_SELECT_INPUT DAISY Register">,
    Register<"USB_OTG1_OC_SELECT_INPUT", 0x5d0, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_AD_B0_03_ALT3", 0, "Selecting Pad: GPIO_AD_B0_03 for Mode: ALT3">,
        Enum<"GPIO_AD_B1_03_ALT0", 1, "Selecting Pad: GPIO_AD_B1_03 for Mode: ALT0">,
      ]>,
    ], "USB_OTG1_OC_SELECT_INPUT DAISY Register">,
    Register<"USDHC1_CD_B_SELECT_INPUT", 0x5d4, 32, [
      Field<"DAISY", 0, 2, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_35_ALT6", 0, "Selecting Pad: GPIO_EMC_35 for Mode: ALT6">,
        Enum<"GPIO_AD_B1_02_ALT6", 1, "Selecting Pad: GPIO_AD_B1_02 for Mode: ALT6">,
        Enum<"GPIO_B1_12_ALT6", 2, "Selecting Pad: GPIO_B1_12 for Mode: ALT6">,
      ]>,
    ], "USDHC1_CD_B_SELECT_INPUT DAISY Register">,
    Register<"USDHC1_WP_SELECT_INPUT", 0x5d8, 32, [
      Field<"DAISY", 0, 2, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_12_ALT3", 0, "Selecting Pad: GPIO_EMC_12 for Mode: ALT3">,
        Enum<"GPIO_EMC_36_ALT6", 1, "Selecting Pad: GPIO_EMC_36for Mode: ALT6">,
        Enum<"GPIO_AD_B1_00_ALT6", 2, "Selecting Pad:GPIO_AD_B1_00 for Mode: ALT6">,
        Enum<"GPIO_B1_13_ALT6", 3, "Selecting Pad: GPIO_B1_13 for Mode: ALT6">,
      ]>,
    ], "USDHC1_WP_SELECT_INPUT DAISY Register">,
    Register<"USDHC2_CLK_SELECT_INPUT", 0x5dc, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B1_04_ALT0", 0, "Selecting Pad: GPIO_SD_B1_04 for Mode: ALT0">,
        Enum<"GPIO_AD_B1_09_ALT6", 1, "Selecting Pad: GPIO_AD_B1_09 for Mode: ALT6">,
      ]>,
    ], "USDHC2_CLK_SELECT_INPUT DAISY Register">,
    Register<"USDHC2_CD_B_SELECT_INPUT", 0x5e0, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_AD_B1_03_ALT6", 0, "Selecting Pad:GPIO_AD_B1_03 for Mode: ALT6">,
        Enum<"GPIO_EMC_39_ALT6", 1, "Selecting Pad: GPIO_EMC_39 for Mode: ALT6">,
      ]>,
    ], "USDHC2_CD_B_SELECT_INPUT DAISY Register">,
    Register<"USDHC2_CMD_SELECT_INPUT", 0x5e4, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B1_05_ALT0", 0, "Selecting Pad: GPIO_SD_B1_05 for Mode: ALT0">,
        Enum<"GPIO_AD_B1_08_ALT6", 1, "Selecting Pad: GPIO_AD_B1_08 for Mode: ALT6">,
      ]>,
    ], "USDHC2_CMD_SELECT_INPUT DAISY Register">,
    Register<"USDHC2_DATA0_SELECT_INPUT", 0x5e8, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B1_03_ALT0", 0, "Selecting Pad: GPIO_SD_B1_03 for Mode: ALT0">,
        Enum<"GPIO_AD_B1_04_ALT6", 1, "Selecting Pad:GPIO_AD_B1_04 for Mode: ALT6">,
      ]>,
    ], "USDHC2_DATA0_SELECT_INPUT DAISY Register">,
    Register<"USDHC2_DATA1_SELECT_INPUT", 0x5ec, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B1_02_ALT0", 0, "Selecting Pad: GPIO_SD_B1_02 for Mode: ALT0">,
        Enum<"GPIO_AD_B1_05_ALT6", 1, "Selecting Pad: GPIO_AD_B1_05 for Mode: ALT6">,
      ]>,
    ], "USDHC2_DATA1_SELECT_INPUT DAISY Register">,
    Register<"USDHC2_DATA2_SELECT_INPUT", 0x5f0, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B1_01_ALT0", 0, "Selecting Pad: GPIO_SD_B1_01 for Mode: ALT0">,
        Enum<"GPIO_AD_B1_06_ALT6", 1, "Selecting Pad: GPIO_AD_B1_06 for Mode: ALT6">,
      ]>,
    ], "USDHC2_DATA2_SELECT_INPUT DAISY Register">,
    Register<"USDHC2_DATA3_SELECT_INPUT", 0x5f4, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B1_00_ALT0", 0, "Selecting Pad: GPIO_SD_B1_00 for Mode: ALT0">,
        Enum<"GPIO_AD_B1_07_ALT6", 1, "Selecting Pad: GPIO_AD_B1_07 for Mode: ALT6">,
      ]>,
    ], "USDHC2_DATA3_SELECT_INPUT DAISY Register">,
    Register<"USDHC2_DATA4_SELECT_INPUT", 0x5f8, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B1_08_ALT0", 0, "Selecting Pad: GPIO_SD_B1_08 for Mode: ALT0">,
        Enum<"GPIO_AD_B1_12_ALT6", 1, "Selecting Pad: GPIO_AD_B1_12 for Mode: ALT6">,
      ]>,
    ], "USDHC2_DATA4_SELECT_INPUT DAISY Register">,
    Register<"USDHC2_DATA5_SELECT_INPUT", 0x5fc, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B1_09_ALT0", 0, "Selecting Pad: GPIO_SD_B1_09 for Mode: ALT0">,
        Enum<"GPIO_AD_B1_13_ALT6", 1, "Selecting Pad: GPIO_AD_B1_13 for Mode: ALT6">,
      ]>,
    ], "USDHC2_DATA5_SELECT_INPUT DAISY Register">,
    Register<"USDHC2_DATA6_SELECT_INPUT", 0x600, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B1_10_ALT0", 0, "Selecting Pad: GPIO_SD_B1_10 for Mode: ALT0">,
        Enum<"GPIO_AD_B1_14_ALT6", 1, "Selecting Pad: GPIO_AD_B1_14 for Mode: ALT6">,
      ]>,
    ], "USDHC2_DATA6_SELECT_INPUT DAISY Register">,
    Register<"USDHC2_DATA7_SELECT_INPUT", 0x604, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B1_11_ALT0", 0, "Selecting Pad: GPIO_SD_B1_11 for Mode: ALT0">,
        Enum<"GPIO_AD_B1_15_ALT6", 1, "Selecting Pad: GPIO_AD_B1_15 for Mode: ALT6">,
      ]>,
    ], "USDHC2_DATA7_SELECT_INPUT DAISY Register">,
    Register<"USDHC2_WP_SELECT_INPUT", 0x608, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_37_ALT6", 0, "Selecting Pad: GPIO_EMC_37 for Mode: ALT6">,
        Enum<"GPIO_AD_B1_10_ALT6", 1, "Selecting Pad: GPIO_AD_B1_10 for Mode: ALT6">,
      ]>,
    ], "USDHC2_WP_SELECT_INPUT DAISY Register">,
    Register<"XBAR1_IN02_SELECT_INPUT", 0x60c, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_00_ALT3", 0, "Selecting Pad: GPIO_EMC_00 for Mode: ALT3">,
        Enum<"GPIO_B1_14_ALT3", 1, "Selecting Pad: GPIO_B1_14 for Mode: ALT3">,
      ]>,
    ], "XBAR1_IN02_SELECT_INPUT DAISY Register">,
    Register<"XBAR1_IN03_SELECT_INPUT", 0x610, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_01_ALT3", 0, "Selecting Pad: GPIO_EMC_01 for Mode: ALT3">,
        Enum<"GPIO_B1_15_ALT3", 1, "Selecting Pad: GPIO_B1_15 for Mode: ALT3">,
      ]>,
    ], "XBAR1_IN03_SELECT_INPUT DAISY Register">,
    Register<"XBAR1_IN04_SELECT_INPUT", 0x614, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_02_ALT3", 0, "Selecting Pad: GPIO_EMC_02 for Mode: ALT3">,
        Enum<"GPIO_SD_B0_00_ALT3", 1, "Selecting Pad: GPIO_SD_B0_00 for Mode: ALT3">,
      ]>,
    ], "XBAR1_IN04_SELECT_INPUT DAISY Register">,
    Register<"XBAR1_IN05_SELECT_INPUT", 0x618, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_03_ALT3", 0, "Selecting Pad: GPIO_EMC_03 for Mode: ALT3">,
        Enum<"GPIO_SD_B0_01_ALT3", 1, "Selecting Pad: GPIO_SD_B0_01 for Mode: ALT3">,
      ]>,
    ], "XBAR1_IN05_SELECT_INPUT DAISY Register">,
    Register<"XBAR1_IN06_SELECT_INPUT", 0x61c, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_04_ALT3", 0, "Selecting Pad: GPIO_EMC_04 for Mode: ALT3">,
        Enum<"GPIO_SD_B0_02_ALT3", 1, "Selecting Pad: GPIO_SD_B0_02 for Mode: ALT3">,
      ]>,
    ], "XBAR1_IN06_SELECT_INPUT DAISY Register">,
    Register<"XBAR1_IN07_SELECT_INPUT", 0x620, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_05_ALT3", 0, "Selecting Pad: GPIO_EMC_05 for Mode: ALT3">,
        Enum<"GPIO_SD_B0_03_ALT3", 1, "Selecting Pad: GPIO_SD_B0_03 for Mode: ALT3">,
      ]>,
    ], "XBAR1_IN07_SELECT_INPUT DAISY Register">,
    Register<"XBAR1_IN08_SELECT_INPUT", 0x624, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_06_ALT3", 0, "Selecting Pad: GPIO_EMC_06 for Mode: ALT3">,
        Enum<"GPIO_SD_B0_04_ALT3", 1, "Selecting Pad: GPIO_SD_B0_04 for Mode: ALT3">,
      ]>,
    ], "XBAR1_IN08_SELECT_INPUT DAISY Register">,
    Register<"XBAR1_IN09_SELECT_INPUT", 0x628, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_07_ALT3", 0, "Selecting Pad: GPIO_EMC_07 for Mode: ALT3">,
        Enum<"GPIO_SD_B0_05_ALT3", 1, "Selecting Pad: GPIO_SD_B0_05 for Mode: ALT3">,
      ]>,
    ], "XBAR1_IN09_SELECT_INPUT DAISY Register">,
    Register<"XBAR1_IN17_SELECT_INPUT", 0x62c, 32, [
      Field<"DAISY", 0, 2, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_08_ALT3", 0, "Selecting Pad: GPIO_EMC_08 for Mode: ALT3">,
        Enum<"GPIO_AD_B0_03_ALT1", 1, "Selecting Pad: GPIO_AD_B0_03 for Mode: ALT1">,
        Enum<"GPIO_AD_B0_05_ALT6", 2, "Selecting Pad: GPIO_AD_B0_05 for Mode: ALT6">,
        Enum<"GPIO_B1_03_ALT1", 3, "Selecting Pad: GPIO_B1_03 for Mode: ALT1">,
      ]>,
    ], "XBAR1_IN17_SELECT_INPUT DAISY Register">,
    Register<"XBAR1_IN18_SELECT_INPUT", 0x630, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_35_ALT1", 0, "Selecting Pad: GPIO_EMC_35 for Mode: ALT1">,
        Enum<"GPIO_AD_B0_06_ALT6", 1, "Selecting Pad: GPIO_AD_B0_06 for Mode: ALT6">,
      ]>,
    ], "XBAR1_IN18_SELECT_INPUT DAISY Register">,
    Register<"XBAR1_IN20_SELECT_INPUT", 0x634, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_15_ALT1", 0, "Selecting Pad: GPIO_EMC_15 for Mode: ALT1">,
        Enum<"GPIO_AD_B0_08_ALT6", 1, "Selecting Pad: GPIO_AD_B0_08 for Mode: ALT6">,
      ]>,
    ], "XBAR1_IN20_SELECT_INPUT DAISY Register">,
    Register<"XBAR1_IN22_SELECT_INPUT", 0x638, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_36_ALT1", 0, "Selecting Pad: GPIO_EMC_36 for Mode: ALT1">,
        Enum<"GPIO_AD_B0_10_ALT6", 1, "Selecting Pad: GPIO_AD_B0_10 for Mode: ALT6">,
      ]>,
    ], "XBAR1_IN22_SELECT_INPUT DAISY Register">,
    Register<"XBAR1_IN23_SELECT_INPUT", 0x63c, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_37_ALT1", 0, "Selecting Pad: GPIO_EMC_37 for Mode: ALT1">,
        Enum<"GPIO_AD_B0_11_ALT6", 1, "Selecting Pad: GPIO_AD_B0_11 for Mode: ALT6">,
      ]>,
    ], "XBAR1_IN23_SELECT_INPUT DAISY Register">,
    Register<"XBAR1_IN24_SELECT_INPUT", 0x640, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_12_ALT1", 0, "Selecting Pad: GPIO_EMC_12 for Mode: ALT1">,
        Enum<"GPIO_AD_B0_14_ALT1", 1, "Selecting Pad: GPIO_AD_B0_14 for Mode: ALT1">,
      ]>,
    ], "XBAR1_IN24_SELECT_INPUT DAISY Register">,
    Register<"XBAR1_IN14_SELECT_INPUT", 0x644, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_AD_B0_00_ALT1", 0, "Selecting Pad: GPIO_AD_B0_00 for Mode: ALT1">,
        Enum<"GPIO_B1_00_ALT1", 1, "Selecting Pad:GPIO_B1_00 for Mode: ALT1">,
      ]>,
    ], "XBAR1_IN14_SELECT_INPUT DAISY Register">,
    Register<"XBAR1_IN15_SELECT_INPUT", 0x648, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_AD_B0_01_ALT1", 0, "Selecting Pad: GPIO_AD_B0_01 for Mode: ALT1">,
        Enum<"GPIO_B1_01_ALT1", 1, "Selecting Pad: GPIO_B1_01 for Mode: ALT1">,
      ]>,
    ], "XBAR1_IN15_SELECT_INPUT DAISY Register">,
    Register<"XBAR1_IN16_SELECT_INPUT", 0x64c, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_AD_B0_02_ALT1", 0, "Selecting Pad: GPIO_AD_B0_02 for Mode: ALT1">,
        Enum<"GPIO_B1_02_ALT1", 1, "Selecting Pad: GPIO_B1_02 for Mode: ALT1">,
      ]>,
    ], "XBAR1_IN16_SELECT_INPUT DAISY Register">,
    Register<"XBAR1_IN25_SELECT_INPUT", 0x650, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_AD_B0_15_ALT1", 0, "Selecting Pad: GPIO_AD_B0_15 for Mode: ALT1">,
        Enum<"GPIO_EMC_13_ALT1", 1, "Selecting Pad: GPIO_EMC_13 for Mode: ALT1">,
      ]>,
    ], "XBAR1_IN25_SELECT_INPUT DAISY Register">,
    Register<"XBAR1_IN19_SELECT_INPUT", 0x654, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_14_ALT1", 0, "Selecting Pad: GPIO_EMC_14 for Mode: ALT1">,
        Enum<"GPIO_AD_B0_07_ALT6", 1, "Selecting Pad: GPIO_AD_B0_07 for Mode: ALT6">,
      ]>,
    ], "XBAR1_IN19_SELECT_INPUT DAISY Register">,
    Register<"XBAR1_IN21_SELECT_INPUT", 0x658, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_16_ALT1", 0, "Selecting Pad: GPIO_EMC_16 for Mode: ALT1">,
        Enum<"GPIO_AD_B0_09_ALT6", 1, "Selecting Pad: GPIO_AD_B0_09 for Mode: ALT6">,
      ]>,
    ], "XBAR1_IN23_SELECT_INPUT DAISY Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_SPI_B0_00", 0x65c, 32, [
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_SPI_B0_00">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_SPI_B0_00 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_SPI_B0_01", 0x660, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: FLEXSPI2_B_SCLK of instance: flexspi2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_SPI_B0_01">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_SPI_B0_01 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_SPI_B0_02", 0x664, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: FLEXSPI2_A_DATA00 of instance: flexspi2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_SPI_B0_02">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_SPI_B0_02 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_SPI_B0_03", 0x668, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: FLEXSPI2_B_DATA02 of instance: flexspi2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_SPI_B0_03">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_SPI_B0_03 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_SPI_B0_04", 0x66c, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: FLEXSPI2_B_DATA03 of instance: flexspi2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_SPI_B0_04">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_SPI_B0_04 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_SPI_B0_05", 0x670, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: FLEXSPI2_A_SS0_B of instance: flexspi2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_SPI_B0_05">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_SPI_B0_05 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_SPI_B0_06", 0x674, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: FLEXSPI2_A_DATA02 of instance: flexspi2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_SPI_B0_06">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_SPI_B0_06 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_SPI_B0_07", 0x678, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: FLEXSPI2_B_DATA01 of instance: flexspi2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_SPI_B0_07">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_SPI_B0_07 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_SPI_B0_08", 0x67c, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: FLEXSPI2_A_SCLK of instance: flexspi2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_SPI_B0_08">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_SPI_B0_08 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_SPI_B0_09", 0x680, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: FLEXSPI2_A_DQS of instance: flexspi2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_SPI_B0_09">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_SPI_B0_09 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_SPI_B0_10", 0x684, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: FLEXSPI2_A_DATA03 of instance: flexspi2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_SPI_B0_10">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_SPI_B0_10 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_SPI_B0_11", 0x688, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: FLEXSPI2_B_DATA00 of instance: flexspi2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_SPI_B0_11">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_SPI_B0_11 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_SPI_B0_12", 0x68c, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: FLEXSPI2_A_DATA01 of instance: flexspi2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_SPI_B0_12">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_SPI_B0_12 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_SPI_B0_13", 0x690, 32, [
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_SPI_B0_13">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_SPI_B0_13 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_SPI_B1_00", 0x694, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: FLEXSPI2_A_DQS of instance: flexspi2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_SPI_B1_00">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_SPI_B1_00 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_SPI_B1_01", 0x698, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: FLEXSPI2_A_DATA03 of instance: flexspi2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_SPI_B1_01">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_SPI_B1_01 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_SPI_B1_02", 0x69c, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: FLEXSPI2_A_DATA02 of instance: flexspi2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_SPI_B1_02">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_SPI_B1_02 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_SPI_B1_03", 0x6a0, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: FLEXSPI2_A_DATA01 of instance: flexspi2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_SPI_B1_03">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_SPI_B1_03 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_SPI_B1_04", 0x6a4, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: FLEXSPI2_A_DATA00 of instance: flexspi2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_SPI_B1_04">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_SPI_B1_04 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_SPI_B1_05", 0x6a8, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: FLEXSPI2_A_SCLK of instance: flexspi2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_SPI_B1_05">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_SPI_B1_05 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_SPI_B1_06", 0x6ac, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: FLEXSPI2_A_SS0_B of instance: flexspi2">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_SPI_B1_06">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_SPI_B1_06 SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_GPIO_SPI_B1_07", 0x6b0, 32, [
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad GPIO_SPI_B1_07">,
      ]>,
    ], "SW_MUX_CTL_PAD_GPIO_SPI_B1_07 SW MUX Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_SPI_B0_00", 0x6b4, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm___3_3V__260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_SPI_B0_00 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_SPI_B0_01", 0x6b8, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm___3_3V__260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_SPI_B0_01 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_SPI_B0_02", 0x6bc, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm___3_3V__260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_SPI_B0_02 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_SPI_B0_03", 0x6c0, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm___3_3V__260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_SPI_B0_03 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_SPI_B0_04", 0x6c4, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm___3_3V__260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_SPI_B0_04 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_SPI_B0_05", 0x6c8, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm___3_3V__260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_SPI_B0_05 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_SPI_B0_06", 0x6cc, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm___3_3V__260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_SPI_B0_06 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_SPI_B0_07", 0x6d0, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm___3_3V__260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_SPI_B0_07 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_SPI_B0_08", 0x6d4, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm___3_3V__260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_SPI_B0_08 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_SPI_B0_09", 0x6d8, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm___3_3V__260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_SPI_B0_09 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_SPI_B0_10", 0x6dc, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm___3_3V__260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_SPI_B0_10 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_SPI_B0_11", 0x6e0, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm___3_3V__260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_SPI_B0_11 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_SPI_B0_12", 0x6e4, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm___3_3V__260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_SPI_B0_12 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_SPI_B0_13", 0x6e8, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm___3_3V__260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_SPI_B0_13 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_SPI_B1_00", 0x6ec, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm___3_3V__260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_SPI_B1_00 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_SPI_B1_01", 0x6f0, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm___3_3V__260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_SPI_B1_01 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_SPI_B1_02", 0x6f4, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm___3_3V__260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_SPI_B1_02 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_SPI_B1_03", 0x6f8, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm___3_3V__260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_SPI_B1_03 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_SPI_B1_04", 0x6fc, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm___3_3V__260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_SPI_B1_04 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_SPI_B1_05", 0x700, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm___3_3V__260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_SPI_B1_05 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_SPI_B1_06", 0x704, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm___3_3V__260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_SPI_B1_06 SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_GPIO_SPI_B1_07", 0x708, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_150_Ohm___3_3V__260_Ohm_1_8V", 1, "R0(150 Ohm @ 3.3V, 260 Ohm@1.8V)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, ReadWrite, "Speed Field", [
        Enum<"SPEED_0_low_50MHz", 0, "low(50MHz)">,
        Enum<"SPEED_1_medium_100MHz", 1, "medium(100MHz)">,
        Enum<"SPEED_2_medium_100MHz", 2, "medium(100MHz)">,
        Enum<"SPEED_3_max_200MHz", 3, "max(200MHz)">,
      ]>,
      Field<"ODE", 11, 1, ReadWrite, "Open Drain Enable Field", [
        Enum<"ODE_0_Open_Drain_Disabled", 0, "Open Drain Disabled">,
        Enum<"ODE_1_Open_Drain_Enabled", 1, "Open Drain Enabled">,
      ]>,
      Field<"PKE", 12, 1, ReadWrite, "Pull / Keep Enable Field", [
        Enum<"PKE_0_Pull_Keeper_Disabled", 0, "Pull/Keeper Disabled">,
        Enum<"PKE_1_Pull_Keeper_Enabled", 1, "Pull/Keeper Enabled">,
      ]>,
      Field<"PUE", 13, 1, ReadWrite, "Pull / Keep Select Field", [
        Enum<"PUE_0_Keeper", 0, "Keeper">,
        Enum<"PUE_1_Pull", 1, "Pull">,
      ]>,
      Field<"PUS", 14, 2, ReadWrite, "Pull Up / Down Config. Field", [
        Enum<"PUS_0_100K_Ohm_Pull_Down", 0, "100K Ohm Pull Down">,
        Enum<"PUS_1_47K_Ohm_Pull_Up", 1, "47K Ohm Pull Up">,
        Enum<"PUS_2_100K_Ohm_Pull_Up", 2, "100K Ohm Pull Up">,
        Enum<"PUS_3_22K_Ohm_Pull_Up", 3, "22K Ohm Pull Up">,
      ]>,
      Field<"HYS", 16, 1, ReadWrite, "Hyst. Enable Field", [
        Enum<"HYS_0_Hysteresis_Disabled", 0, "Hysteresis Disabled">,
        Enum<"HYS_1_Hysteresis_Enabled", 1, "Hysteresis Enabled">,
      ]>,
    ], "SW_PAD_CTL_PAD_GPIO_SPI_B1_07 SW PAD Control Register">,
    Register<"ENET2_IPG_CLK_RMII_SELECT_INPUT", 0x70c, 32, [
      Field<"DAISY", 0, 2, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_33_ALT9", 0, "Selecting Pad: GPIO_EMC_33 for Mode: ALT9">,
        Enum<"GPIO_SD_B0_01_ALT9", 1, "Selecting Pad: GPIO_SD_B0_01 for Mode: ALT9">,
        Enum<"GPIO_B0_15_ALT9", 2, "Selecting Pad: GPIO_B0_15 for Mode: ALT9">,
      ]>,
    ], "ENET2_IPG_CLK_RMII_SELECT_INPUT DAISY Register">,
    Register<"ENET2_IPP_IND_MAC0_MDIO_SELECT_INPUT", 0x710, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_39_ALT8", 0, "Selecting Pad: GPIO_EMC_39 for Mode: ALT8">,
        Enum<"GPIO_B0_01_ALT8", 1, "Selecting Pad: GPIO_B0_01 for Mode: ALT8">,
      ]>,
    ], "ENET2_IPP_IND_MAC0_MDIO_SELECT_INPUT DAISY Register">,
    Register<"ENET2_IPP_IND_MAC0_RXDATA_SELECT_INPUT_0", 0x714, 32, [
      Field<"DAISY", 0, 2, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_35_ALT8", 0, "Selecting Pad: GPIO_EMC_35 for Mode: ALT8">,
        Enum<"GPIO_SD_B0_03_ALT8", 1, "Selecting Pad: GPIO_SD_B0_03 for Mode: ALT8">,
        Enum<"GPIO_B1_01_ALT8", 2, "Selecting Pad: GPIO_B1_01 for Mode: ALT8">,
      ]>,
    ], "ENET2_IPP_IND_MAC0_RXDATA_SELECT_INPUT_0 DAISY Register">,
    Register<"ENET2_IPP_IND_MAC0_RXDATA_SELECT_INPUT_1", 0x718, 32, [
      Field<"DAISY", 0, 2, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_36_ALT8", 0, "Selecting Pad: GPIO_EMC_36 for Mode: ALT8">,
        Enum<"GPIO_SD_B0_04_ALT8", 1, "Selecting Pad: GPIO_SD_B0_04 for Mode: ALT8">,
        Enum<"GPIO_B1_02_ALT8", 2, "Selecting Pad: GPIO_B1_02 for Mode: ALT8">,
      ]>,
    ], "ENET2_IPP_IND_MAC0_RXDATA_SELECT_INPUT_1 DAISY Register">,
    Register<"ENET2_IPP_IND_MAC0_RXEN_SELECT_INPUT", 0x71c, 32, [
      Field<"DAISY", 0, 2, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_37_ALT8", 0, "Selecting Pad: GPIO_EMC_37 for Mode: ALT8">,
        Enum<"GPIO_SD_B0_05_ALT8", 1, "Selecting Pad: GPIO_SD_B0_05 for Mode: ALT8">,
        Enum<"GPIO_B1_03_ALT8", 2, "Selecting Pad: GPIO_B1_03 for Mode: ALT8">,
      ]>,
    ], "ENET2_IPP_IND_MAC0_RXEN_SELECT_INPUT DAISY Register">,
    Register<"ENET2_IPP_IND_MAC0_RXERR_SELECT_INPUT", 0x720, 32, [
      Field<"DAISY", 0, 2, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_34_ALT8", 0, "Selecting Pad: GPIO_EMC_34 for Mode: ALT8">,
        Enum<"GPIO_SD_B0_02_ALT8", 1, "Selecting Pad: GPIO_SD_B0_02 for Mode: ALT8">,
        Enum<"GPIO_B1_00_ALT8", 2, "Selecting Pad: GPIO_B1_00 for Mode: ALT8">,
      ]>,
    ], "ENET2_IPP_IND_MAC0_RXERR_SELECT_INPUT DAISY Register">,
    Register<"ENET2_IPP_IND_MAC0_TIMER_SELECT_INPUT_0", 0x724, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_AD_B1_01_ALT8", 0, "Selecting Pad: GPIO_AD_B1_01 for Mode: ALT8">,
        Enum<"GPIO_B0_03_ALT8", 1, "Selecting Pad: GPIO_B0_03 for Mode: ALT8">,
      ]>,
    ], "ENET2_IPP_IND_MAC0_TIMER_SELECT_INPUT_0 DAISY Register">,
    Register<"ENET2_IPP_IND_MAC0_TXCLK_SELECT_INPUT", 0x728, 32, [
      Field<"DAISY", 0, 2, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_33_ALT8", 0, "Selecting Pad: GPIO_EMC_33 for Mode: ALT8">,
        Enum<"GPIO_SD_B0_01_ALT8", 1, "Selecting Pad: GPIO_SD_B0_01 for Mode: ALT8">,
        Enum<"GPIO_B0_15_ALT8", 2, "Selecting Pad: GPIO_B0_15 for Mode: ALT8">,
      ]>,
    ], "ENET2_IPP_IND_MAC0_TXCLK_SELECT_INPUT DAISY Register">,
    Register<"FLEXSPI2_IPP_IND_DQS_FA_SELECT_INPUT", 0x72c, 32, [
      Field<"DAISY", 0, 2, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SPI_B1_00_ALT0", 0, "Selecting Pad: GPIO_SPI_B1_00 for Mode: ALT0">,
        Enum<"GPIO_EMC_23_ALT8", 1, "Selecting Pad: GPIO_EMC_23 for Mode: ALT8">,
        Enum<"GPIO_SPI_B0_09_ALT0", 2, "Selecting Pad: GPIO_SPI_B0_09 for Mode: ALT0">,
      ]>,
    ], "FLEXSPI2_IPP_IND_DQS_FA_SELECT_INPUT DAISY Register">,
    Register<"FLEXSPI2_IPP_IND_IO_FA_BIT0_SELECT_INPUT", 0x730, 32, [
      Field<"DAISY", 0, 2, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SPI_B1_04_ALT0", 0, "Selecting Pad: GPIO_SPI_B1_04 for Mode: ALT0">,
        Enum<"GPIO_EMC_26_ALT8", 1, "Selecting Pad: GPIO_EMC_26 for Mode: ALT8">,
        Enum<"GPIO_SPI_B0_02_ALT0", 2, "Selecting Pad: GPIO_SPI_B0_02 for Mode: ALT0">,
      ]>,
    ], "FLEXSPI2_IPP_IND_IO_FA_BIT0_SELECT_INPUT DAISY Register">,
    Register<"FLEXSPI2_IPP_IND_IO_FA_BIT1_SELECT_INPUT", 0x734, 32, [
      Field<"DAISY", 0, 2, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SPI_B1_03_ALT0", 0, "Selecting Pad: GPIO_SPI_B1_03 for Mode: ALT0">,
        Enum<"GPIO_EMC_27_ALT8", 1, "Selecting Pad: GPIO_EMC_27 for Mode: ALT8">,
        Enum<"GPIO_SPI_B0_12_ALT0", 2, "Selecting Pad: GPIO_SPI_B0_12 for Mode: ALT0">,
      ]>,
    ], "FLEXSPI2_IPP_IND_IO_FA_BIT1_SELECT_INPUT DAISY Register">,
    Register<"FLEXSPI2_IPP_IND_IO_FA_BIT2_SELECT_INPUT", 0x738, 32, [
      Field<"DAISY", 0, 2, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SPI_B1_02_ALT0", 0, "Selecting Pad: GPIO_SPI_B1_02 for Mode: ALT0">,
        Enum<"GPIO_EMC_28_ALT8", 1, "Selecting Pad: GPIO_EMC_28 for Mode: ALT8">,
        Enum<"GPIO_SPI_B0_06_ALT0", 2, "Selecting Pad: GPIO_SPI_B0_06 for Mode: ALT0">,
      ]>,
    ], "FLEXSPI2_IPP_IND_IO_FA_BIT2_SELECT_INPUT DAISY Register">,
    Register<"FLEXSPI2_IPP_IND_IO_FA_BIT3_SELECT_INPUT", 0x73c, 32, [
      Field<"DAISY", 0, 2, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SPI_B1_01_ALT0", 0, "Selecting Pad: GPIO_SPI_B1_01 for Mode: ALT0">,
        Enum<"GPIO_EMC_29_ALT8", 1, "Selecting Pad: GPIO_EMC_29 for Mode: ALT8">,
        Enum<"GPIO_SPI_B0_10_ALT0", 2, "Selecting Pad: GPIO_SPI_B0_10 for Mode: ALT0">,
      ]>,
    ], "FLEXSPI2_IPP_IND_IO_FA_BIT3_SELECT_INPUT DAISY Register">,
    Register<"FLEXSPI2_IPP_IND_IO_FB_BIT0_SELECT_INPUT", 0x740, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_13_ALT8", 0, "Selecting Pad: GPIO_EMC_13 for Mode: ALT8">,
        Enum<"GPIO_SPI_B0_11_ALT0", 1, "Selecting Pad: GPIO_SPI_B0_11 for Mode: ALT0">,
      ]>,
    ], "FLEXSPI2_IPP_IND_IO_FB_BIT0_SELECT_INPUT DAISY Register">,
    Register<"FLEXSPI2_IPP_IND_IO_FB_BIT1_SELECT_INPUT", 0x744, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_14_ALT8", 0, "Selecting Pad: GPIO_EMC_14 for Mode: ALT8">,
        Enum<"GPIO_SPI_B0_07_ALT0", 1, "Selecting Pad: GPIO_SPI_B0_07 for Mode: ALT0">,
      ]>,
    ], "FLEXSPI2_IPP_IND_IO_FB_BIT1_SELECT_INPUT DAISY Register">,
    Register<"FLEXSPI2_IPP_IND_IO_FB_BIT2_SELECT_INPUT", 0x748, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_15_ALT8", 0, "Selecting Pad: GPIO_EMC_15 for Mode: ALT8">,
        Enum<"GPIO_SPI_B0_03_ALT0", 1, "Selecting Pad: GPIO_SPI_B0_03 for Mode: ALT0">,
      ]>,
    ], "FLEXSPI2_IPP_IND_IO_FB_BIT2_SELECT_INPUT DAISY Register">,
    Register<"FLEXSPI2_IPP_IND_IO_FB_BIT3_SELECT_INPUT", 0x74c, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_16_ALT8", 0, "Selecting Pad: GPIO_EMC_16 for Mode: ALT8">,
        Enum<"GPIO_SPI_B0_04_ALT0", 1, "Selecting Pad: GPIO_SPI_B0_04 for Mode: ALT0">,
      ]>,
    ], "FLEXSPI2_IPP_IND_IO_FB_BIT3_SELECT_INPUT DAISY Register">,
    Register<"FLEXSPI2_IPP_IND_SCK_FA_SELECT_INPUT", 0x750, 32, [
      Field<"DAISY", 0, 2, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SPI_B1_05_ALT0", 0, "Selecting Pad: GPIO_SPI_B1_05 for Mode: ALT0">,
        Enum<"GPIO_EMC_25_ALT8", 1, "Selecting Pad: GPIO_EMC_25 for Mode: ALT8">,
        Enum<"GPIO_SPI_B0_08_ALT0", 2, "Selecting Pad: GPIO_SPI_B0_08 for Mode: ALT0">,
      ]>,
    ], "FLEXSPI2_IPP_IND_SCK_FA_SELECT_INPUT DAISY Register">,
    Register<"FLEXSPI2_IPP_IND_SCK_FB_SELECT_INPUT", 0x754, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_12_ALT8", 0, "Selecting Pad: GPIO_EMC_12 for Mode: ALT8">,
        Enum<"GPIO_SPI_B0_01_ALT0", 1, "Selecting Pad: GPIO_SPI_B0_01 for Mode: ALT0">,
      ]>,
    ], "FLEXSPI2_IPP_IND_SCK_FB_SELECT_INPUT DAISY Register">,
    Register<"GPT1_IPP_IND_CAPIN1_SELECT_INPUT", 0x758, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_24_ALT4", 0, "Selecting Pad: GPIO_EMC_24 for Mode: ALT4">,
        Enum<"GPIO_B1_05_ALT8", 1, "Selecting Pad: GPIO_B1_05 for Mode: ALT8">,
      ]>,
    ], "GPT1_IPP_IND_CAPIN1_SELECT_INPUT DAISY Register">,
    Register<"GPT1_IPP_IND_CAPIN2_SELECT_INPUT", 0x75c, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_23_ALT4", 0, "Selecting Pad: GPIO_EMC_23 for Mode: ALT4">,
        Enum<"GPIO_B1_06_ALT8", 1, "Selecting Pad: GPIO_B1_06 for Mode: ALT8">,
      ]>,
    ], "GPT1_IPP_IND_CAPIN2_SELECT_INPUT DAISY Register">,
    Register<"GPT1_IPP_IND_CLKIN_SELECT_INPUT", 0x760, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_AD_B0_13_ALT1", 0, "Selecting Pad: GPIO_AD_B0_13 for Mode: ALT1">,
        Enum<"GPIO_B1_04_ALT8", 1, "Selecting Pad: GPIO_B1_04 for Mode: ALT8">,
      ]>,
    ], "GPT1_IPP_IND_CLKIN_SELECT_INPUT DAISY Register">,
    Register<"GPT2_IPP_IND_CAPIN1_SELECT_INPUT", 0x764, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_41_ALT1", 0, "Selecting Pad: GPIO_EMC_41 for Mode: ALT1">,
        Enum<"GPIO_AD_B1_03_ALT8", 1, "Selecting Pad: GPIO_AD_B1_03 for Mode: ALT8">,
      ]>,
    ], "GPT2_IPP_IND_CAPIN1_SELECT_INPUT DAISY Register">,
    Register<"GPT2_IPP_IND_CAPIN2_SELECT_INPUT", 0x768, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_40_ALT1", 0, "Selecting Pad: GPIO_EMC_40 for Mode: ALT1">,
        Enum<"GPIO_AD_B1_04_ALT8", 1, "Selecting Pad: GPIO_AD_B1_04 for Mode: ALT8">,
      ]>,
    ], "GPT2_IPP_IND_CAPIN2_SELECT_INPUT DAISY Register">,
    Register<"GPT2_IPP_IND_CLKIN_SELECT_INPUT", 0x76c, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_AD_B0_09_ALT7", 0, "Selecting Pad: GPIO_AD_B0_09 for Mode: ALT7">,
        Enum<"GPIO_AD_B1_02_ALT8", 1, "Selecting Pad: GPIO_AD_B1_02 for Mode: ALT8">,
      ]>,
    ], "GPT2_IPP_IND_CLKIN_SELECT_INPUT DAISY Register">,
    Register<"SAI3_IPG_CLK_SAI_MCLK_SELECT_INPUT_2", 0x770, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_37_ALT3", 0, "Selecting Pad: GPIO_EMC_37 for Mode: ALT3">,
        Enum<"GPIO_SD_B1_04_ALT8", 1, "Selecting Pad: GPIO_SD_B1_04 for Mode: ALT8">,
      ]>,
    ], "SAI3_IPG_CLK_SAI_MCLK_SELECT_INPUT_2 DAISY Register">,
    Register<"SAI3_IPP_IND_SAI_RXBCLK_SELECT_INPUT", 0x774, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_35_ALT3", 0, "Selecting Pad: GPIO_EMC_35 for Mode: ALT3">,
        Enum<"GPIO_SD_B1_06_ALT8", 1, "Selecting Pad: GPIO_SD_B1_06 for Mode: ALT8">,
      ]>,
    ], "SAI3_IPP_IND_SAI_RXBCLK_SELECT_INPUT DAISY Register">,
    Register<"SAI3_IPP_IND_SAI_RXDATA_SELECT_INPUT_0", 0x778, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_33_ALT3", 0, "Selecting Pad: GPIO_EMC_33 for Mode: ALT3">,
        Enum<"GPIO_SD_B1_00_ALT8", 1, "Selecting Pad: GPIO_SD_B1_00 for Mode: ALT8">,
      ]>,
    ], "SAI3_IPP_IND_SAI_RXDATA_SELECT_INPUT_0 DAISY Register">,
    Register<"SAI3_IPP_IND_SAI_RXSYNC_SELECT_INPUT", 0x77c, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_34_ALT3", 0, "Selecting Pad: GPIO_EMC_34 for Mode: ALT3">,
        Enum<"GPIO_SD_B1_05_ALT8", 1, "Selecting Pad: GPIO_SD_B1_05 for Mode: ALT8">,
      ]>,
    ], "SAI3_IPP_IND_SAI_RXSYNC_SELECT_INPUT DAISY Register">,
    Register<"SAI3_IPP_IND_SAI_TXBCLK_SELECT_INPUT", 0x780, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_38_ALT3", 0, "Selecting Pad: GPIO_EMC_38 for Mode: ALT3">,
        Enum<"GPIO_SD_B1_03_ALT8", 1, "Selecting Pad: GPIO_SD_B1_03 for Mode: ALT8">,
      ]>,
    ], "SAI3_IPP_IND_SAI_TXBCLK_SELECT_INPUT DAISY Register">,
    Register<"SAI3_IPP_IND_SAI_TXSYNC_SELECT_INPUT", 0x784, 32, [
      Field<"DAISY", 0, 1, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_39_ALT3", 0, "Selecting Pad: GPIO_EMC_39 for Mode: ALT3">,
        Enum<"GPIO_SD_B1_02_ALT8", 1, "Selecting Pad: GPIO_SD_B1_02 for Mode: ALT8">,
      ]>,
    ], "SAI3_IPP_IND_SAI_TXSYNC_SELECT_INPUT DAISY Register">,
    Register<"SEMC_I_IPP_IND_DQS4_SELECT_INPUT", 0x788, 32, [
      Field<"DAISY", 0, 2, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_SD_B0_00_ALT9", 0, "Selecting Pad: GPIO_SD_B0_00 for Mode: ALT9">,
        Enum<"GPIO_EMC_39_ALT9", 1, "Selecting Pad: GPIO_EMC_39 for Mode: ALT9">,
        Enum<"GPIO_AD_B0_09_ALT9", 2, "Selecting Pad: GPIO_AD_B0_09 for Mode: ALT9">,
        Enum<"GPIO_B1_13_ALT8", 3, "Selecting Pad: GPIO_B1_13 for Mode: ALT8">,
      ]>,
    ], "SEMC_I_IPP_IND_DQS4_SELECT_INPUT DAISY Register">,
    Register<"CANFD_IPP_IND_CANRX_SELECT_INPUT", 0x78c, 32, [
      Field<"DAISY", 0, 2, ReadWrite, "Selecting Pads Involved in Daisy Chain.", [
        Enum<"GPIO_EMC_37_ALT9", 0, "Selecting Pad: GPIO_EMC_37 for Mode: ALT9">,
        Enum<"GPIO_AD_B0_15_ALT8", 1, "Selecting Pad: GPIO_AD_B0_15 for Mode: ALT8">,
        Enum<"GPIO_AD_B0_11_ALT8", 2, "Selecting Pad: GPIO_AD_B0_11 for Mode: ALT8">,
      ]>,
    ], "CANFD_IPP_IND_CANRX_SELECT_INPUT DAISY Register">,
  ];
}

class IOMUXCInstance<string Name, int Base> : PeripheralInstance<Name, Base, IOMUXCPeripheral>;
def IOMUXC : IOMUXCInstance<"IOMUXC", 0x401f8000>;

#endif // _PERIPHERALS_IOMUXC_TD
