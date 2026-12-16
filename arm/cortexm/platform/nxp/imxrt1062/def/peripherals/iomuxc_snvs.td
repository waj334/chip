#ifndef _PERIPHERALS_IOMUXC_SNVS_TD
#define _PERIPHERALS_IOMUXC_SNVS_TD

include "base.td"

def IOMUXC_SNVSPeripheral : PeripheralType<"IOMUXC_SNVS", "IOMUXC_SNVS"> {
  let accessWidth = 32;
  let registers = [
    Register<"SW_MUX_CTL_PAD_WAKEUP", 0x0, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO5_IO00 of instance: gpio5">,
        Enum<"ALT7", 7, "Select mux mode: ALT7 mux port: NMI_GLUE_NMI of instance: nmi_glue">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad WAKEUP">,
      ]>,
    ], "SW_MUX_CTL_PAD_WAKEUP SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_PMIC_ON_REQ", 0x4, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: SNVS_LP_PMIC_ON_REQ of instance: snvs_lp">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO5_IO01 of instance: gpio5">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad PMIC_ON_REQ">,
      ]>,
    ], "SW_MUX_CTL_PAD_PMIC_ON_REQ SW MUX Control Register">,
    Register<"SW_MUX_CTL_PAD_PMIC_STBY_REQ", 0x8, 32, [
      Field<"MUX_MODE", 0, 3, ReadWrite, "MUX Mode Select Field.", [
        Enum<"ALT0", 0, "Select mux mode: ALT0 mux port: CCM_PMIC_VSTBY_REQ of instance: ccm">,
        Enum<"ALT5", 5, "Select mux mode: ALT5 mux port: GPIO5_IO02 of instance: gpio5">,
      ]>,
      Field<"SION", 4, 1, ReadWrite, "Software Input On Field.", [
        Enum<"DISABLED", 0, "Input Path is determined by functionality">,
        Enum<"ENABLED", 1, "Force input path of pad PMIC_STBY_REQ">,
      ]>,
    ], "SW_MUX_CTL_PAD_PMIC_STBY_REQ SW MUX Control Register">,
    Register<"SW_PAD_CTL_PAD_TEST_MODE", 0xc, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_260_Ohm___3_3V__150_Ohm_1_8V__240_Ohm_for_DDR", 1, "R0(260 Ohm @ 3.3V, 150 Ohm@1.8V, 240 Ohm for DDR)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, Read, "Speed Field", [
        Enum<"SPEED", 2, "medium(100MHz)">,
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
    ], "SW_PAD_CTL_PAD_TEST_MODE SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_POR_B", 0x10, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_260_Ohm___3_3V__150_Ohm_1_8V__240_Ohm_for_DDR", 1, "R0(260 Ohm @ 3.3V, 150 Ohm@1.8V, 240 Ohm for DDR)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, Read, "Speed Field", [
        Enum<"SPEED", 2, "medium(100MHz)">,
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
    ], "SW_PAD_CTL_PAD_POR_B SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_ONOFF", 0x14, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_260_Ohm___3_3V__150_Ohm_1_8V__240_Ohm_for_DDR", 1, "R0(260 Ohm @ 3.3V, 150 Ohm@1.8V, 240 Ohm for DDR)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, Read, "Speed Field", [
        Enum<"SPEED", 2, "medium(100MHz)">,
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
    ], "SW_PAD_CTL_PAD_ONOFF SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_WAKEUP", 0x18, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_260_Ohm___3_3V__150_Ohm_1_8V__240_Ohm_for_DDR", 1, "R0(260 Ohm @ 3.3V, 150 Ohm@1.8V, 240 Ohm for DDR)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, Read, "Speed Field", [
        Enum<"SPEED", 2, "medium(100MHz)">,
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
    ], "SW_PAD_CTL_PAD_WAKEUP SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_PMIC_ON_REQ", 0x1c, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_260_Ohm___3_3V__150_Ohm_1_8V__240_Ohm_for_DDR", 1, "R0(260 Ohm @ 3.3V, 150 Ohm@1.8V, 240 Ohm for DDR)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, Read, "Speed Field", [
        Enum<"SPEED", 2, "medium(100MHz)">,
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
    ], "SW_PAD_CTL_PAD_PMIC_ON_REQ SW PAD Control Register">,
    Register<"SW_PAD_CTL_PAD_PMIC_STBY_REQ", 0x20, 32, [
      Field<"SRE", 0, 1, ReadWrite, "Slew Rate Field", [
        Enum<"SRE_0_Slow_Slew_Rate", 0, "Slow Slew Rate">,
        Enum<"SRE_1_Fast_Slew_Rate", 1, "Fast Slew Rate">,
      ]>,
      Field<"DSE", 3, 3, ReadWrite, "Drive Strength Field", [
        Enum<"DSE_0_output_driver_disabled", 0, "output driver disabled;">,
        Enum<"DSE_1_R0_260_Ohm___3_3V__150_Ohm_1_8V__240_Ohm_for_DDR", 1, "R0(260 Ohm @ 3.3V, 150 Ohm@1.8V, 240 Ohm for DDR)">,
        Enum<"DSE_2_R0_2", 2, "R0/2">,
        Enum<"DSE_3_R0_3", 3, "R0/3">,
        Enum<"DSE_4_R0_4", 4, "R0/4">,
        Enum<"DSE_5_R0_5", 5, "R0/5">,
        Enum<"DSE_6_R0_6", 6, "R0/6">,
        Enum<"DSE_7_R0_7", 7, "R0/7">,
      ]>,
      Field<"SPEED", 6, 2, Read, "Speed Field", [
        Enum<"SPEED", 2, "medium(100MHz)">,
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
    ], "SW_PAD_CTL_PAD_PMIC_STBY_REQ SW PAD Control Register">,
  ];
}

class IOMUXC_SNVSInstance<string Name, int Base> : PeripheralInstance<Name, Base, IOMUXC_SNVSPeripheral>;
def IOMUXC_SNVS : IOMUXC_SNVSInstance<"IOMUXC_SNVS", 0x400a8000>;

#endif // _PERIPHERALS_IOMUXC_SNVS_TD
