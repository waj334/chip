#ifndef _PERIPHERALS_IOMUXC_GPR_TD
#define _PERIPHERALS_IOMUXC_GPR_TD

include "base.td"

def IOMUXC_GPRPeripheral : PeripheralType<"IOMUXC_GPR", "IOMUXC_GPR"> {
  let accessWidth = 32;
  let registers = [
    Register<"GPR0", 0x0, 32, [
    ], "GPR0 General Purpose Register">,
    Register<"GPR1", 0x4, 32, [
      Field<"SAI1_MCLK1_SEL", 0, 3, ReadWrite, "SAI1 MCLK1 source select", [
        Enum<"SAI1_MCLK1_SEL_0", 0, "ccm.ssi1_clk_root">,
        Enum<"SAI1_MCLK1_SEL_1", 1, "ccm.ssi2_clk_root">,
        Enum<"SAI1_MCLK1_SEL_2", 2, "ccm.ssi3_clk_root">,
        Enum<"SAI1_MCLK1_SEL_3", 3, "iomux.sai1_ipg_clk_sai_mclk">,
        Enum<"SAI1_MCLK1_SEL_4", 4, "iomux.sai2_ipg_clk_sai_mclk">,
        Enum<"SAI1_MCLK1_SEL_5", 5, "iomux.sai3_ipg_clk_sai_mclk">,
      ]>,
      Field<"SAI1_MCLK2_SEL", 3, 3, ReadWrite, "SAI1 MCLK2 source select", [
        Enum<"SAI1_MCLK2_SEL_0", 0, "ccm.ssi1_clk_root">,
        Enum<"SAI1_MCLK2_SEL_1", 1, "ccm.ssi2_clk_root">,
        Enum<"SAI1_MCLK2_SEL_2", 2, "ccm.ssi3_clk_root">,
        Enum<"SAI1_MCLK2_SEL_3", 3, "iomux.sai1_ipg_clk_sai_mclk">,
        Enum<"SAI1_MCLK2_SEL_4", 4, "iomux.sai2_ipg_clk_sai_mclk">,
        Enum<"SAI1_MCLK2_SEL_5", 5, "iomux.sai3_ipg_clk_sai_mclk">,
      ]>,
      Field<"SAI1_MCLK3_SEL", 6, 2, ReadWrite, "SAI1 MCLK3 source select", [
        Enum<"SAI1_MCLK3_SEL_0", 0, "ccm.spdif0_clk_root">,
        Enum<"SAI1_MCLK3_SEL_1", 1, "iomux.spdif_tx_clk2">,
        Enum<"SAI1_MCLK3_SEL_2", 2, "spdif.spdif_srclk">,
        Enum<"SAI1_MCLK3_SEL_3", 3, "spdif.spdif_outclock">,
      ]>,
      Field<"SAI2_MCLK3_SEL", 8, 2, ReadWrite, "SAI2 MCLK3 source select", [
        Enum<"SAI2_MCLK3_SEL_0", 0, "ccm.spdif0_clk_root">,
        Enum<"SAI2_MCLK3_SEL_1", 1, "iomux.spdif_tx_clk2">,
        Enum<"SAI2_MCLK3_SEL_2", 2, "spdif.spdif_srclk">,
        Enum<"SAI2_MCLK3_SEL_3", 3, "spdif.spdif_outclock">,
      ]>,
      Field<"SAI3_MCLK3_SEL", 10, 2, ReadWrite, "SAI3 MCLK3 source select", [
        Enum<"SAI3_MCLK3_SEL_0", 0, "ccm.spdif0_clk_root">,
        Enum<"SAI3_MCLK3_SEL_1", 1, "iomux.spdif_tx_clk2">,
        Enum<"SAI3_MCLK3_SEL_2", 2, "spdif.spdif_srclk">,
        Enum<"SAI3_MCLK3_SEL_3", 3, "spdif.spdif_outclock">,
      ]>,
      Field<"GINT", 12, 1, ReadWrite, "Global interrupt \"0\" bit (connected to ARM M7 IRQ#0 and GPC)", [
        Enum<"GINT_0", 0, "Global interrupt request is not asserted.">,
        Enum<"GINT_1", 1, "Global interrupt request is asserted.">,
      ]>,
      Field<"ENET1_CLK_SEL", 13, 1, ReadWrite, "ENET1 reference clock mode select.", [
        Enum<"ENET1_CLK_SEL_0", 0, "ENET1 TX reference clock driven by ref_enetpll. This clock is also output to pins via the IOMUX. ENET_REF_CLK1 function.">,
        Enum<"ENET1_CLK_SEL_1", 1, "Gets ENET1 TX reference clock from the ENET1_TX_CLK pin. In this use case, an external OSC provides the clock for both the external PHY and the internal controller.">,
      ]>,
      Field<"ENET2_CLK_SEL", 14, 1, ReadWrite, "ENET2 reference clock mode select.", [
        Enum<"ENET2_CLK_SEL_0", 0, "ENET2 TX reference clock driven by ref_enetpll. This clock is also output to pins via the IOMUX. ENET2_REF_CLK function.">,
        Enum<"ENET2_CLK_SEL_1", 1, "Gets ENET2 TX reference clock from the ENET2_TX_CLK pin. In this use case, an external OSC provides the clock for both the external PHY and the internal controller.">,
      ]>,
      Field<"USB_EXP_MODE", 15, 1, ReadWrite, "USB Exposure mode", [
        Enum<"USB_EXP_MODE_0", 0, "Exposure mode is disabled.">,
        Enum<"USB_EXP_MODE_1", 1, "Exposure mode is enabled.">,
      ]>,
      Field<"ENET1_TX_CLK_DIR", 17, 1, ReadWrite, "ENET1_TX_CLK data direction control", [
        Enum<"ENET1_TX_CLK_DIR_0", 0, "ENET1_TX_CLK output driver is disabled">,
        Enum<"ENET1_TX_CLK_DIR_1", 1, "ENET1_TX_CLK output driver is enabled">,
      ]>,
      Field<"ENET2_TX_CLK_DIR", 18, 1, ReadWrite, "ENET2_TX_CLK data direction control", [
        Enum<"ENET2_TX_CLK_DIR_0", 0, "ENET2_TX_CLK output driver is disabled">,
        Enum<"ENET2_TX_CLK_DIR_1", 1, "ENET2_TX_CLK output driver is enabled">,
      ]>,
      Field<"SAI1_MCLK_DIR", 19, 1, ReadWrite, "sai1.MCLK signal direction control", [
        Enum<"SAI1_MCLK_DIR_0", 0, "sai1.MCLK is input signal">,
        Enum<"SAI1_MCLK_DIR_1", 1, "sai1.MCLK is output signal">,
      ]>,
      Field<"SAI2_MCLK_DIR", 20, 1, ReadWrite, "sai2.MCLK signal direction control", [
        Enum<"SAI2_MCLK_DIR_0", 0, "sai2.MCLK is input signal">,
        Enum<"SAI2_MCLK_DIR_1", 1, "sai2.MCLK is output signal">,
      ]>,
      Field<"SAI3_MCLK_DIR", 21, 1, ReadWrite, "sai3.MCLK signal direction control", [
        Enum<"SAI3_MCLK_DIR_0", 0, "sai3.MCLK is input signal">,
        Enum<"SAI3_MCLK_DIR_1", 1, "sai3.MCLK is output signal">,
      ]>,
      Field<"EXC_MON", 22, 1, ReadWrite, "Exclusive monitor response select of illegal command", [
        Enum<"EXC_MON_0", 0, "OKAY response">,
        Enum<"EXC_MON_1", 1, "SLVError response (default)">,
      ]>,
      Field<"ENET_IPG_CLK_S_EN", 23, 1, ReadWrite, "ENET and ENET2 ipg_clk_s clock gating enable", [
        Enum<"ENET_IPG_CLK_S_EN_0", 0, "ipg_clk_s is gated when there is no IPS access">,
        Enum<"ENET_IPG_CLK_S_EN_1", 1, "ipg_clk_s is always on">,
      ]>,
      Field<"CM7_FORCE_HCLK_EN", 31, 1, ReadWrite, "ARM CM7 platform AHB clock enable", [
        Enum<"CM7_FORCE_HCLK_EN_0", 0, "AHB clock is not running (gated)">,
        Enum<"CM7_FORCE_HCLK_EN_1", 1, "AHB clock is running (enabled)">,
      ]>,
    ], "GPR1 General Purpose Register">,
    Register<"GPR2", 0x8, 32, [
      Field<"AXBS_L_AHBXL_HIGH_PRIORITY", 0, 1, ReadWrite, "AXBS_L AHBXL master has higher priority.Do not set both DMA and AHBXL to high priority.", [
        Enum<"AXBS_L_AHBXL_HIGH_PRIORITY_0", 0, "AXBS_L AHBXL master does not have high priority">,
        Enum<"AXBS_L_AHBXL_HIGH_PRIORITY_1", 1, "AXBS_P AHBXL master has high priority">,
      ]>,
      Field<"AXBS_L_DMA_HIGH_PRIORITY", 1, 1, ReadWrite, "AXBS_L DMA master has higher priority.Do not set both DMA and AHBXL to high priority.", [
        Enum<"AXBS_L_DMA_HIGH_PRIORITY_0", 0, "AXBS_L DMA master does not have high priority">,
        Enum<"AXBS_L_DMA_HIGH_PRIORITY_1", 1, "AXBS_L DMA master has high priority">,
      ]>,
      Field<"AXBS_L_FORCE_ROUND_ROBIN", 2, 1, ReadWrite, "Force Round Robin in AXBS_L", [
        Enum<"AXBS_L_FORCE_ROUND_ROBIN_0", 0, "AXBS_L masters are not arbitored in round robin, depending on DMA and AHBXL master priority settings.">,
        Enum<"AXBS_L_FORCE_ROUND_ROBIN_1", 1, "AXBS_L masters are arbitored in round robin">,
      ]>,
      Field<"AXBS_P_M0_HIGH_PRIORITY", 3, 1, ReadWrite, "AXBS_P M0 master has higher priority.Do not set both M1 and M0 to high priority.", [
        Enum<"AXBS_P_M0_HIGH_PRIORITY_0", 0, "AXBS_P M0 master doesn't have high priority">,
        Enum<"AXBS_P_M0_HIGH_PRIORITY_1", 1, "AXBS_P M0 master has high priority">,
      ]>,
      Field<"AXBS_P_M1_HIGH_PRIORITY", 4, 1, ReadWrite, "AXBS_P M1 master has higher priority.Do not set both M1 and M0 to high priority.", [
        Enum<"AXBS_P_M1_HIGH_PRIORITY_0", 0, "AXBS_P M1 master does not have high priority">,
        Enum<"AXBS_P_M1_HIGH_PRIORITY_1", 1, "AXBS_P M1 master has high priority">,
      ]>,
      Field<"AXBS_P_FORCE_ROUND_ROBIN", 5, 1, ReadWrite, "Force Round Robin in AXBS_P. This bit can override master M0 M1 high priority configuration.", [
        Enum<"AXBS_P_FORCE_ROUND_ROBIN_0", 0, "AXBS_P masters are not arbitored in round robin, depending on M0/M1 master priority settings.">,
        Enum<"AXBS_P_FORCE_ROUND_ROBIN_1", 1, "AXBS_P masters are arbitored in round robin">,
      ]>,
      Field<"CANFD_FILTER_BYPASS", 6, 1, ReadWrite, "Disable CANFD filter", [
        Enum<"CANFD_FILTER_BYPASS_0", 0, "enable CANFD filter">,
        Enum<"CANFD_FILTER_BYPASS_1", 1, "disable CANFD filter">,
      ]>,
      Field<"L2_MEM_EN_POWERSAVING", 12, 1, ReadWrite, "enable power saving features on L2 memory", [
        Enum<"L2_MEM_EN_POWERSAVING_0", 0, "none memory power saving features enabled, SHUTDOWN/DEEPSLEEP/LIGHTSLEEP will have no effect">,
        Enum<"L2_MEM_EN_POWERSAVING_1", 1, "memory power saving features enabled, set SHUTDOWN/DEEPSLEEP/LIGHTSLEEP (priority high to low) to enable power saving levels">,
      ]>,
      Field<"RAM_AUTO_CLK_GATING_EN", 13, 1, ReadWrite, "Automatically gate off RAM clock when RAM is not accessed.", [
        Enum<"RAM_AUTO_CLK_GATING_EN_0", 0, "disable automatically gate off RAM clock">,
        Enum<"RAM_AUTO_CLK_GATING_EN_1", 1, "enable automatically gate off RAM clock">,
      ]>,
      Field<"L2_MEM_DEEPSLEEP", 14, 1, ReadWrite, "control how memory enter Deep Sleep mode (shutdown periphery power, but maintain memory contents, outputs of memory are pulled low)", [
        Enum<"L2_MEM_DEEPSLEEP_0", 0, "no force sleep control supported, memory deep sleep mode only entered when whole system in stop mode">,
        Enum<"L2_MEM_DEEPSLEEP_1", 1, "force memory into deep sleep mode">,
      ]>,
      Field<"MQS_CLK_DIV", 16, 8, ReadWrite, "Divider ratio control for mclk from hmclk. mclk frequency = 1/(n+1) * hmclk frequency.", [
        Enum<"DIVIDE_1", 0, "mclk frequency = 1/1 * hmclk frequency">,
        Enum<"DIVIDE_2", 1, "mclk frequency = 1/2 * hmclk frequency">,
        Enum<"DIVIDE_3", 2, "mclk frequency = 1/3 * hmclk frequency">,
        Enum<"DIVIDE_4", 3, "mclk frequency = 1/4 * hmclk frequency">,
        Enum<"DIVIDE_5", 4, "mclk frequency = 1/5 * hmclk frequency">,
        Enum<"DIVIDE_6", 5, "mclk frequency = 1/6 * hmclk frequency">,
        Enum<"DIVIDE_7", 6, "mclk frequency = 1/7 * hmclk frequency">,
        Enum<"DIVIDE_8", 7, "mclk frequency = 1/8 * hmclk frequency">,
        Enum<"DIVIDE_9", 8, "mclk frequency = 1/9 * hmclk frequency">,
        Enum<"DIVIDE_10", 9, "mclk frequency = 1/10 * hmclk frequency">,
        Enum<"DIVIDE_11", 10, "mclk frequency = 1/11 * hmclk frequency">,
        Enum<"DIVIDE_12", 11, "mclk frequency = 1/12 * hmclk frequency">,
        Enum<"DIVIDE_13", 12, "mclk frequency = 1/13 * hmclk frequency">,
        Enum<"DIVIDE_14", 13, "mclk frequency = 1/14 * hmclk frequency">,
        Enum<"DIVIDE_15", 14, "mclk frequency = 1/15 * hmclk frequency">,
        Enum<"DIVIDE_16", 15, "mclk frequency = 1/16 * hmclk frequency">,
        Enum<"DIVIDE_17", 16, "mclk frequency = 1/17 * hmclk frequency">,
        Enum<"DIVIDE_18", 17, "mclk frequency = 1/18 * hmclk frequency">,
        Enum<"DIVIDE_19", 18, "mclk frequency = 1/19 * hmclk frequency">,
        Enum<"DIVIDE_20", 19, "mclk frequency = 1/20 * hmclk frequency">,
        Enum<"DIVIDE_21", 20, "mclk frequency = 1/21 * hmclk frequency">,
        Enum<"DIVIDE_22", 21, "mclk frequency = 1/22 * hmclk frequency">,
        Enum<"DIVIDE_23", 22, "mclk frequency = 1/23 * hmclk frequency">,
        Enum<"DIVIDE_24", 23, "mclk frequency = 1/24 * hmclk frequency">,
        Enum<"DIVIDE_25", 24, "mclk frequency = 1/25 * hmclk frequency">,
        Enum<"DIVIDE_26", 25, "mclk frequency = 1/26 * hmclk frequency">,
        Enum<"DIVIDE_27", 26, "mclk frequency = 1/27 * hmclk frequency">,
        Enum<"DIVIDE_28", 27, "mclk frequency = 1/28 * hmclk frequency">,
        Enum<"DIVIDE_29", 28, "mclk frequency = 1/29 * hmclk frequency">,
        Enum<"DIVIDE_30", 29, "mclk frequency = 1/30 * hmclk frequency">,
        Enum<"DIVIDE_31", 30, "mclk frequency = 1/31 * hmclk frequency">,
        Enum<"DIVIDE_32", 31, "mclk frequency = 1/32 * hmclk frequency">,
        Enum<"DIVIDE_33", 32, "mclk frequency = 1/33 * hmclk frequency">,
        Enum<"DIVIDE_34", 33, "mclk frequency = 1/34 * hmclk frequency">,
        Enum<"DIVIDE_35", 34, "mclk frequency = 1/35 * hmclk frequency">,
        Enum<"DIVIDE_36", 35, "mclk frequency = 1/36 * hmclk frequency">,
        Enum<"DIVIDE_37", 36, "mclk frequency = 1/37 * hmclk frequency">,
        Enum<"DIVIDE_38", 37, "mclk frequency = 1/38 * hmclk frequency">,
        Enum<"DIVIDE_39", 38, "mclk frequency = 1/39 * hmclk frequency">,
        Enum<"DIVIDE_40", 39, "mclk frequency = 1/40 * hmclk frequency">,
        Enum<"DIVIDE_41", 40, "mclk frequency = 1/41 * hmclk frequency">,
        Enum<"DIVIDE_42", 41, "mclk frequency = 1/42 * hmclk frequency">,
        Enum<"DIVIDE_43", 42, "mclk frequency = 1/43 * hmclk frequency">,
        Enum<"DIVIDE_44", 43, "mclk frequency = 1/44 * hmclk frequency">,
        Enum<"DIVIDE_45", 44, "mclk frequency = 1/45 * hmclk frequency">,
        Enum<"DIVIDE_46", 45, "mclk frequency = 1/46 * hmclk frequency">,
        Enum<"DIVIDE_47", 46, "mclk frequency = 1/47 * hmclk frequency">,
        Enum<"DIVIDE_48", 47, "mclk frequency = 1/48 * hmclk frequency">,
        Enum<"DIVIDE_49", 48, "mclk frequency = 1/49 * hmclk frequency">,
        Enum<"DIVIDE_50", 49, "mclk frequency = 1/50 * hmclk frequency">,
        Enum<"DIVIDE_51", 50, "mclk frequency = 1/51 * hmclk frequency">,
        Enum<"DIVIDE_52", 51, "mclk frequency = 1/52 * hmclk frequency">,
        Enum<"DIVIDE_53", 52, "mclk frequency = 1/53 * hmclk frequency">,
        Enum<"DIVIDE_54", 53, "mclk frequency = 1/54 * hmclk frequency">,
        Enum<"DIVIDE_55", 54, "mclk frequency = 1/55 * hmclk frequency">,
        Enum<"DIVIDE_56", 55, "mclk frequency = 1/56 * hmclk frequency">,
        Enum<"DIVIDE_57", 56, "mclk frequency = 1/57 * hmclk frequency">,
        Enum<"DIVIDE_58", 57, "mclk frequency = 1/58 * hmclk frequency">,
        Enum<"DIVIDE_59", 58, "mclk frequency = 1/59 * hmclk frequency">,
        Enum<"DIVIDE_60", 59, "mclk frequency = 1/60 * hmclk frequency">,
        Enum<"DIVIDE_61", 60, "mclk frequency = 1/61 * hmclk frequency">,
        Enum<"DIVIDE_62", 61, "mclk frequency = 1/62 * hmclk frequency">,
        Enum<"DIVIDE_63", 62, "mclk frequency = 1/63 * hmclk frequency">,
        Enum<"DIVIDE_64", 63, "mclk frequency = 1/64 * hmclk frequency">,
        Enum<"DIVIDE_65", 64, "mclk frequency = 1/65 * hmclk frequency">,
        Enum<"DIVIDE_66", 65, "mclk frequency = 1/66 * hmclk frequency">,
        Enum<"DIVIDE_67", 66, "mclk frequency = 1/67 * hmclk frequency">,
        Enum<"DIVIDE_68", 67, "mclk frequency = 1/68 * hmclk frequency">,
        Enum<"DIVIDE_69", 68, "mclk frequency = 1/69 * hmclk frequency">,
        Enum<"DIVIDE_70", 69, "mclk frequency = 1/70 * hmclk frequency">,
        Enum<"DIVIDE_71", 70, "mclk frequency = 1/71 * hmclk frequency">,
        Enum<"DIVIDE_72", 71, "mclk frequency = 1/72 * hmclk frequency">,
        Enum<"DIVIDE_73", 72, "mclk frequency = 1/73 * hmclk frequency">,
        Enum<"DIVIDE_74", 73, "mclk frequency = 1/74 * hmclk frequency">,
        Enum<"DIVIDE_75", 74, "mclk frequency = 1/75 * hmclk frequency">,
        Enum<"DIVIDE_76", 75, "mclk frequency = 1/76 * hmclk frequency">,
        Enum<"DIVIDE_77", 76, "mclk frequency = 1/77 * hmclk frequency">,
        Enum<"DIVIDE_78", 77, "mclk frequency = 1/78 * hmclk frequency">,
        Enum<"DIVIDE_79", 78, "mclk frequency = 1/79 * hmclk frequency">,
        Enum<"DIVIDE_80", 79, "mclk frequency = 1/80 * hmclk frequency">,
        Enum<"DIVIDE_81", 80, "mclk frequency = 1/81 * hmclk frequency">,
        Enum<"DIVIDE_82", 81, "mclk frequency = 1/82 * hmclk frequency">,
        Enum<"DIVIDE_83", 82, "mclk frequency = 1/83 * hmclk frequency">,
        Enum<"DIVIDE_84", 83, "mclk frequency = 1/84 * hmclk frequency">,
        Enum<"DIVIDE_85", 84, "mclk frequency = 1/85 * hmclk frequency">,
        Enum<"DIVIDE_86", 85, "mclk frequency = 1/86 * hmclk frequency">,
        Enum<"DIVIDE_87", 86, "mclk frequency = 1/87 * hmclk frequency">,
        Enum<"DIVIDE_88", 87, "mclk frequency = 1/88 * hmclk frequency">,
        Enum<"DIVIDE_89", 88, "mclk frequency = 1/89 * hmclk frequency">,
        Enum<"DIVIDE_90", 89, "mclk frequency = 1/90 * hmclk frequency">,
        Enum<"DIVIDE_91", 90, "mclk frequency = 1/91 * hmclk frequency">,
        Enum<"DIVIDE_92", 91, "mclk frequency = 1/92 * hmclk frequency">,
        Enum<"DIVIDE_93", 92, "mclk frequency = 1/93 * hmclk frequency">,
        Enum<"DIVIDE_94", 93, "mclk frequency = 1/94 * hmclk frequency">,
        Enum<"DIVIDE_95", 94, "mclk frequency = 1/95 * hmclk frequency">,
        Enum<"DIVIDE_96", 95, "mclk frequency = 1/96 * hmclk frequency">,
        Enum<"DIVIDE_97", 96, "mclk frequency = 1/97 * hmclk frequency">,
        Enum<"DIVIDE_98", 97, "mclk frequency = 1/98 * hmclk frequency">,
        Enum<"DIVIDE_99", 98, "mclk frequency = 1/99 * hmclk frequency">,
        Enum<"DIVIDE_100", 99, "mclk frequency = 1/100 * hmclk frequency">,
        Enum<"DIVIDE_101", 100, "mclk frequency = 1/101 * hmclk frequency">,
        Enum<"DIVIDE_102", 101, "mclk frequency = 1/102 * hmclk frequency">,
        Enum<"DIVIDE_103", 102, "mclk frequency = 1/103 * hmclk frequency">,
        Enum<"DIVIDE_104", 103, "mclk frequency = 1/104 * hmclk frequency">,
        Enum<"DIVIDE_105", 104, "mclk frequency = 1/105 * hmclk frequency">,
        Enum<"DIVIDE_106", 105, "mclk frequency = 1/106 * hmclk frequency">,
        Enum<"DIVIDE_107", 106, "mclk frequency = 1/107 * hmclk frequency">,
        Enum<"DIVIDE_108", 107, "mclk frequency = 1/108 * hmclk frequency">,
        Enum<"DIVIDE_109", 108, "mclk frequency = 1/109 * hmclk frequency">,
        Enum<"DIVIDE_110", 109, "mclk frequency = 1/110 * hmclk frequency">,
        Enum<"DIVIDE_111", 110, "mclk frequency = 1/111 * hmclk frequency">,
        Enum<"DIVIDE_112", 111, "mclk frequency = 1/112 * hmclk frequency">,
        Enum<"DIVIDE_113", 112, "mclk frequency = 1/113 * hmclk frequency">,
        Enum<"DIVIDE_114", 113, "mclk frequency = 1/114 * hmclk frequency">,
        Enum<"DIVIDE_115", 114, "mclk frequency = 1/115 * hmclk frequency">,
        Enum<"DIVIDE_116", 115, "mclk frequency = 1/116 * hmclk frequency">,
        Enum<"DIVIDE_117", 116, "mclk frequency = 1/117 * hmclk frequency">,
        Enum<"DIVIDE_118", 117, "mclk frequency = 1/118 * hmclk frequency">,
        Enum<"DIVIDE_119", 118, "mclk frequency = 1/119 * hmclk frequency">,
        Enum<"DIVIDE_120", 119, "mclk frequency = 1/120 * hmclk frequency">,
        Enum<"DIVIDE_121", 120, "mclk frequency = 1/121 * hmclk frequency">,
        Enum<"DIVIDE_122", 121, "mclk frequency = 1/122 * hmclk frequency">,
        Enum<"DIVIDE_123", 122, "mclk frequency = 1/123 * hmclk frequency">,
        Enum<"DIVIDE_124", 123, "mclk frequency = 1/124 * hmclk frequency">,
        Enum<"DIVIDE_125", 124, "mclk frequency = 1/125 * hmclk frequency">,
        Enum<"DIVIDE_126", 125, "mclk frequency = 1/126 * hmclk frequency">,
        Enum<"DIVIDE_127", 126, "mclk frequency = 1/127 * hmclk frequency">,
        Enum<"DIVIDE_128", 127, "mclk frequency = 1/128 * hmclk frequency">,
        Enum<"DIVIDE_129", 128, "mclk frequency = 1/129 * hmclk frequency">,
        Enum<"DIVIDE_130", 129, "mclk frequency = 1/130 * hmclk frequency">,
        Enum<"DIVIDE_131", 130, "mclk frequency = 1/131 * hmclk frequency">,
        Enum<"DIVIDE_132", 131, "mclk frequency = 1/132 * hmclk frequency">,
        Enum<"DIVIDE_133", 132, "mclk frequency = 1/133 * hmclk frequency">,
        Enum<"DIVIDE_134", 133, "mclk frequency = 1/134 * hmclk frequency">,
        Enum<"DIVIDE_135", 134, "mclk frequency = 1/135 * hmclk frequency">,
        Enum<"DIVIDE_136", 135, "mclk frequency = 1/136 * hmclk frequency">,
        Enum<"DIVIDE_137", 136, "mclk frequency = 1/137 * hmclk frequency">,
        Enum<"DIVIDE_138", 137, "mclk frequency = 1/138 * hmclk frequency">,
        Enum<"DIVIDE_139", 138, "mclk frequency = 1/139 * hmclk frequency">,
        Enum<"DIVIDE_140", 139, "mclk frequency = 1/140 * hmclk frequency">,
        Enum<"DIVIDE_141", 140, "mclk frequency = 1/141 * hmclk frequency">,
        Enum<"DIVIDE_142", 141, "mclk frequency = 1/142 * hmclk frequency">,
        Enum<"DIVIDE_143", 142, "mclk frequency = 1/143 * hmclk frequency">,
        Enum<"DIVIDE_144", 143, "mclk frequency = 1/144 * hmclk frequency">,
        Enum<"DIVIDE_145", 144, "mclk frequency = 1/145 * hmclk frequency">,
        Enum<"DIVIDE_146", 145, "mclk frequency = 1/146 * hmclk frequency">,
        Enum<"DIVIDE_147", 146, "mclk frequency = 1/147 * hmclk frequency">,
        Enum<"DIVIDE_148", 147, "mclk frequency = 1/148 * hmclk frequency">,
        Enum<"DIVIDE_149", 148, "mclk frequency = 1/149 * hmclk frequency">,
        Enum<"DIVIDE_150", 149, "mclk frequency = 1/150 * hmclk frequency">,
        Enum<"DIVIDE_151", 150, "mclk frequency = 1/151 * hmclk frequency">,
        Enum<"DIVIDE_152", 151, "mclk frequency = 1/152 * hmclk frequency">,
        Enum<"DIVIDE_153", 152, "mclk frequency = 1/153 * hmclk frequency">,
        Enum<"DIVIDE_154", 153, "mclk frequency = 1/154 * hmclk frequency">,
        Enum<"DIVIDE_155", 154, "mclk frequency = 1/155 * hmclk frequency">,
        Enum<"DIVIDE_156", 155, "mclk frequency = 1/156 * hmclk frequency">,
        Enum<"DIVIDE_157", 156, "mclk frequency = 1/157 * hmclk frequency">,
        Enum<"DIVIDE_158", 157, "mclk frequency = 1/158 * hmclk frequency">,
        Enum<"DIVIDE_159", 158, "mclk frequency = 1/159 * hmclk frequency">,
        Enum<"DIVIDE_160", 159, "mclk frequency = 1/160 * hmclk frequency">,
        Enum<"DIVIDE_161", 160, "mclk frequency = 1/161 * hmclk frequency">,
        Enum<"DIVIDE_162", 161, "mclk frequency = 1/162 * hmclk frequency">,
        Enum<"DIVIDE_163", 162, "mclk frequency = 1/163 * hmclk frequency">,
        Enum<"DIVIDE_164", 163, "mclk frequency = 1/164 * hmclk frequency">,
        Enum<"DIVIDE_165", 164, "mclk frequency = 1/165 * hmclk frequency">,
        Enum<"DIVIDE_166", 165, "mclk frequency = 1/166 * hmclk frequency">,
        Enum<"DIVIDE_167", 166, "mclk frequency = 1/167 * hmclk frequency">,
        Enum<"DIVIDE_168", 167, "mclk frequency = 1/168 * hmclk frequency">,
        Enum<"DIVIDE_169", 168, "mclk frequency = 1/169 * hmclk frequency">,
        Enum<"DIVIDE_170", 169, "mclk frequency = 1/170 * hmclk frequency">,
        Enum<"DIVIDE_171", 170, "mclk frequency = 1/171 * hmclk frequency">,
        Enum<"DIVIDE_172", 171, "mclk frequency = 1/172 * hmclk frequency">,
        Enum<"DIVIDE_173", 172, "mclk frequency = 1/173 * hmclk frequency">,
        Enum<"DIVIDE_174", 173, "mclk frequency = 1/174 * hmclk frequency">,
        Enum<"DIVIDE_175", 174, "mclk frequency = 1/175 * hmclk frequency">,
        Enum<"DIVIDE_176", 175, "mclk frequency = 1/176 * hmclk frequency">,
        Enum<"DIVIDE_177", 176, "mclk frequency = 1/177 * hmclk frequency">,
        Enum<"DIVIDE_178", 177, "mclk frequency = 1/178 * hmclk frequency">,
        Enum<"DIVIDE_179", 178, "mclk frequency = 1/179 * hmclk frequency">,
        Enum<"DIVIDE_180", 179, "mclk frequency = 1/180 * hmclk frequency">,
        Enum<"DIVIDE_181", 180, "mclk frequency = 1/181 * hmclk frequency">,
        Enum<"DIVIDE_182", 181, "mclk frequency = 1/182 * hmclk frequency">,
        Enum<"DIVIDE_183", 182, "mclk frequency = 1/183 * hmclk frequency">,
        Enum<"DIVIDE_184", 183, "mclk frequency = 1/184 * hmclk frequency">,
        Enum<"DIVIDE_185", 184, "mclk frequency = 1/185 * hmclk frequency">,
        Enum<"DIVIDE_186", 185, "mclk frequency = 1/186 * hmclk frequency">,
        Enum<"DIVIDE_187", 186, "mclk frequency = 1/187 * hmclk frequency">,
        Enum<"DIVIDE_188", 187, "mclk frequency = 1/188 * hmclk frequency">,
        Enum<"DIVIDE_189", 188, "mclk frequency = 1/189 * hmclk frequency">,
        Enum<"DIVIDE_190", 189, "mclk frequency = 1/190 * hmclk frequency">,
        Enum<"DIVIDE_191", 190, "mclk frequency = 1/191 * hmclk frequency">,
        Enum<"DIVIDE_192", 191, "mclk frequency = 1/192 * hmclk frequency">,
        Enum<"DIVIDE_193", 192, "mclk frequency = 1/193 * hmclk frequency">,
        Enum<"DIVIDE_194", 193, "mclk frequency = 1/194 * hmclk frequency">,
        Enum<"DIVIDE_195", 194, "mclk frequency = 1/195 * hmclk frequency">,
        Enum<"DIVIDE_196", 195, "mclk frequency = 1/196 * hmclk frequency">,
        Enum<"DIVIDE_197", 196, "mclk frequency = 1/197 * hmclk frequency">,
        Enum<"DIVIDE_198", 197, "mclk frequency = 1/198 * hmclk frequency">,
        Enum<"DIVIDE_199", 198, "mclk frequency = 1/199 * hmclk frequency">,
        Enum<"DIVIDE_200", 199, "mclk frequency = 1/200 * hmclk frequency">,
        Enum<"DIVIDE_201", 200, "mclk frequency = 1/201 * hmclk frequency">,
        Enum<"DIVIDE_202", 201, "mclk frequency = 1/202 * hmclk frequency">,
        Enum<"DIVIDE_203", 202, "mclk frequency = 1/203 * hmclk frequency">,
        Enum<"DIVIDE_204", 203, "mclk frequency = 1/204 * hmclk frequency">,
        Enum<"DIVIDE_205", 204, "mclk frequency = 1/205 * hmclk frequency">,
        Enum<"DIVIDE_206", 205, "mclk frequency = 1/206 * hmclk frequency">,
        Enum<"DIVIDE_207", 206, "mclk frequency = 1/207 * hmclk frequency">,
        Enum<"DIVIDE_208", 207, "mclk frequency = 1/208 * hmclk frequency">,
        Enum<"DIVIDE_209", 208, "mclk frequency = 1/209 * hmclk frequency">,
        Enum<"DIVIDE_210", 209, "mclk frequency = 1/210 * hmclk frequency">,
        Enum<"DIVIDE_211", 210, "mclk frequency = 1/211 * hmclk frequency">,
        Enum<"DIVIDE_212", 211, "mclk frequency = 1/212 * hmclk frequency">,
        Enum<"DIVIDE_213", 212, "mclk frequency = 1/213 * hmclk frequency">,
        Enum<"DIVIDE_214", 213, "mclk frequency = 1/214 * hmclk frequency">,
        Enum<"DIVIDE_215", 214, "mclk frequency = 1/215 * hmclk frequency">,
        Enum<"DIVIDE_216", 215, "mclk frequency = 1/216 * hmclk frequency">,
        Enum<"DIVIDE_217", 216, "mclk frequency = 1/217 * hmclk frequency">,
        Enum<"DIVIDE_218", 217, "mclk frequency = 1/218 * hmclk frequency">,
        Enum<"DIVIDE_219", 218, "mclk frequency = 1/219 * hmclk frequency">,
        Enum<"DIVIDE_220", 219, "mclk frequency = 1/220 * hmclk frequency">,
        Enum<"DIVIDE_221", 220, "mclk frequency = 1/221 * hmclk frequency">,
        Enum<"DIVIDE_222", 221, "mclk frequency = 1/222 * hmclk frequency">,
        Enum<"DIVIDE_223", 222, "mclk frequency = 1/223 * hmclk frequency">,
        Enum<"DIVIDE_224", 223, "mclk frequency = 1/224 * hmclk frequency">,
        Enum<"DIVIDE_225", 224, "mclk frequency = 1/225 * hmclk frequency">,
        Enum<"DIVIDE_226", 225, "mclk frequency = 1/226 * hmclk frequency">,
        Enum<"DIVIDE_227", 226, "mclk frequency = 1/227 * hmclk frequency">,
        Enum<"DIVIDE_228", 227, "mclk frequency = 1/228 * hmclk frequency">,
        Enum<"DIVIDE_229", 228, "mclk frequency = 1/229 * hmclk frequency">,
        Enum<"DIVIDE_230", 229, "mclk frequency = 1/230 * hmclk frequency">,
        Enum<"DIVIDE_231", 230, "mclk frequency = 1/231 * hmclk frequency">,
        Enum<"DIVIDE_232", 231, "mclk frequency = 1/232 * hmclk frequency">,
        Enum<"DIVIDE_233", 232, "mclk frequency = 1/233 * hmclk frequency">,
        Enum<"DIVIDE_234", 233, "mclk frequency = 1/234 * hmclk frequency">,
        Enum<"DIVIDE_235", 234, "mclk frequency = 1/235 * hmclk frequency">,
        Enum<"DIVIDE_236", 235, "mclk frequency = 1/236 * hmclk frequency">,
        Enum<"DIVIDE_237", 236, "mclk frequency = 1/237 * hmclk frequency">,
        Enum<"DIVIDE_238", 237, "mclk frequency = 1/238 * hmclk frequency">,
        Enum<"DIVIDE_239", 238, "mclk frequency = 1/239 * hmclk frequency">,
        Enum<"DIVIDE_240", 239, "mclk frequency = 1/240 * hmclk frequency">,
        Enum<"DIVIDE_241", 240, "mclk frequency = 1/241 * hmclk frequency">,
        Enum<"DIVIDE_242", 241, "mclk frequency = 1/242 * hmclk frequency">,
        Enum<"DIVIDE_243", 242, "mclk frequency = 1/243 * hmclk frequency">,
        Enum<"DIVIDE_244", 243, "mclk frequency = 1/244 * hmclk frequency">,
        Enum<"DIVIDE_245", 244, "mclk frequency = 1/245 * hmclk frequency">,
        Enum<"DIVIDE_246", 245, "mclk frequency = 1/246 * hmclk frequency">,
        Enum<"DIVIDE_247", 246, "mclk frequency = 1/247 * hmclk frequency">,
        Enum<"DIVIDE_248", 247, "mclk frequency = 1/248 * hmclk frequency">,
        Enum<"DIVIDE_249", 248, "mclk frequency = 1/249 * hmclk frequency">,
        Enum<"DIVIDE_250", 249, "mclk frequency = 1/250 * hmclk frequency">,
        Enum<"DIVIDE_251", 250, "mclk frequency = 1/251 * hmclk frequency">,
        Enum<"DIVIDE_252", 251, "mclk frequency = 1/252 * hmclk frequency">,
        Enum<"DIVIDE_253", 252, "mclk frequency = 1/253 * hmclk frequency">,
        Enum<"DIVIDE_254", 253, "mclk frequency = 1/254 * hmclk frequency">,
        Enum<"DIVIDE_255", 254, "mclk frequency = 1/255 * hmclk frequency">,
        Enum<"DIVIDE_256", 255, "mclk frequency = 1/256 * hmclk frequency">,
      ]>,
      Field<"MQS_SW_RST", 24, 1, ReadWrite, "MQS software reset", [
        Enum<"MQS_SW_RST_0", 0, "Exit software reset for MQS">,
        Enum<"MQS_SW_RST_1", 1, "Enable software reset for MQS">,
      ]>,
      Field<"MQS_EN", 25, 1, ReadWrite, "MQS enable.", [
        Enum<"MQS_EN_0", 0, "Disable MQS">,
        Enum<"MQS_EN_1", 1, "Enable MQS">,
      ]>,
      Field<"MQS_OVERSAMPLE", 26, 1, ReadWrite, "Used to control the PWM oversampling rate compared with mclk.", [
        Enum<"MQS_OVERSAMPLE_0", 0, "32">,
        Enum<"MQS_OVERSAMPLE_1", 1, "64">,
      ]>,
      Field<"QTIMER1_TMR_CNTS_FREEZE", 28, 1, ReadWrite, "QTIMER1 timer counter freeze", [
        Enum<"QTIMER1_TMR_CNTS_FREEZE_0", 0, "timer counter work normally">,
        Enum<"QTIMER1_TMR_CNTS_FREEZE_1", 1, "reset counter and ouput flags">,
      ]>,
      Field<"QTIMER2_TMR_CNTS_FREEZE", 29, 1, ReadWrite, "QTIMER2 timer counter freeze", [
        Enum<"QTIMER2_TMR_CNTS_FREEZE_0", 0, "timer counter work normally">,
        Enum<"QTIMER2_TMR_CNTS_FREEZE_1", 1, "reset counter and ouput flags">,
      ]>,
      Field<"QTIMER3_TMR_CNTS_FREEZE", 30, 1, ReadWrite, "QTIMER3 timer counter freeze", [
        Enum<"QTIMER3_TMR_CNTS_FREEZE_0", 0, "timer counter work normally">,
        Enum<"QTIMER3_TMR_CNTS_FREEZE_1", 1, "reset counter and ouput flags">,
      ]>,
      Field<"QTIMER4_TMR_CNTS_FREEZE", 31, 1, ReadWrite, "QTIMER4 timer counter freeze", [
        Enum<"QTIMER4_TMR_CNTS_FREEZE_0", 0, "timer counter work normally">,
        Enum<"QTIMER4_TMR_CNTS_FREEZE_1", 1, "reset counter and ouput flags">,
      ]>,
    ], "GPR2 General Purpose Register">,
    Register<"GPR3", 0xc, 32, [
      Field<"OCRAM_CTL", 0, 4, ReadWrite, "OCRAM_CTL[3] - write address pipeline control bit">,
      Field<"DCP_KEY_SEL", 4, 1, ReadWrite, "Select 128-bit dcp key from 256-bit key from snvs/ocotp", [
        Enum<"DCP_KEY_SEL_0", 0, "Select [127:0] from snvs/ocotp key as dcp key">,
        Enum<"DCP_KEY_SEL_1", 1, "Select [255:128] from snvs/ocotp key as dcp key">,
      ]>,
      Field<"OCRAM2_CTL", 8, 4, ReadWrite, "OCRAM2_CTL[3] - write address pipeline control bit">,
      Field<"AXBS_L_HALT_REQ", 15, 1, ReadWrite, "Request to halt axbs_l", [
        Enum<"AXBS_L_HALT_REQ_0", 0, "axbs_l normal run">,
        Enum<"AXBS_L_HALT_REQ_1", 1, "request to halt axbs_l">,
      ]>,
      Field<"OCRAM_STATUS", 16, 4, Read, "This field shows the OCRAM pipeline settings status, controlled by OCRAM_CTL bits respectively">,
      Field<"OCRAM2_STATUS", 24, 4, Read, "This field shows the OCRAM2 pipeline settings status, controlled by OCRAM2_CTL bits respectively">,
      Field<"AXBS_L_HALTED", 31, 1, ReadWrite, "This bit shows the status of axbs_l", [
        Enum<"AXBS_L_HALTED_0", 0, "axbs_l is not halted">,
        Enum<"AXBS_L_HALTED_1", 1, "axbs_l is in halted status">,
      ]>,
    ], "GPR3 General Purpose Register">,
    Register<"GPR4", 0x10, 32, [
      Field<"EDMA_STOP_REQ", 0, 1, ReadWrite, "EDMA stop request.", [
        Enum<"EDMA_STOP_REQ_0", 0, "stop request off">,
        Enum<"EDMA_STOP_REQ_1", 1, "stop request on">,
      ]>,
      Field<"CAN1_STOP_REQ", 1, 1, ReadWrite, "CAN1 stop request.", [
        Enum<"CAN1_STOP_REQ_0", 0, "stop request off">,
        Enum<"CAN1_STOP_REQ_1", 1, "stop request on">,
      ]>,
      Field<"CAN2_STOP_REQ", 2, 1, ReadWrite, "CAN2 stop request.", [
        Enum<"CAN2_STOP_REQ_0", 0, "stop request off">,
        Enum<"CAN2_STOP_REQ_1", 1, "stop request on">,
      ]>,
      Field<"TRNG_STOP_REQ", 3, 1, ReadWrite, "TRNG stop request.", [
        Enum<"TRNG_STOP_REQ_0", 0, "stop request off">,
        Enum<"TRNG_STOP_REQ_1", 1, "stop request on">,
      ]>,
      Field<"ENET_STOP_REQ", 4, 1, ReadWrite, "ENET stop request.", [
        Enum<"ENET_STOP_REQ_0", 0, "stop request off">,
        Enum<"ENET_STOP_REQ_1", 1, "stop request on">,
      ]>,
      Field<"SAI1_STOP_REQ", 5, 1, ReadWrite, "SAI1 stop request.", [
        Enum<"SAI1_STOP_REQ_0", 0, "stop request off">,
        Enum<"SAI1_STOP_REQ_1", 1, "stop request on">,
      ]>,
      Field<"SAI2_STOP_REQ", 6, 1, ReadWrite, "SAI2 stop request.", [
        Enum<"SAI2_STOP_REQ_0", 0, "stop request off">,
        Enum<"SAI2_STOP_REQ_1", 1, "stop request on">,
      ]>,
      Field<"SAI3_STOP_REQ", 7, 1, ReadWrite, "SAI3 stop request.", [
        Enum<"SAI3_STOP_REQ_0", 0, "stop request off">,
        Enum<"SAI3_STOP_REQ_1", 1, "stop request on">,
      ]>,
      Field<"ENET2_STOP_REQ", 8, 1, ReadWrite, "ENET2 stop request.", [
        Enum<"ENET2_STOP_REQ_0", 0, "stop request off">,
        Enum<"ENET2_STOP_REQ_1", 1, "stop request on">,
      ]>,
      Field<"SEMC_STOP_REQ", 9, 1, ReadWrite, "SEMC stop request.", [
        Enum<"SEMC_STOP_REQ_0", 0, "stop request off">,
        Enum<"SEMC_STOP_REQ_1", 1, "stop request on">,
      ]>,
      Field<"PIT_STOP_REQ", 10, 1, ReadWrite, "PIT stop request.", [
        Enum<"PIT_STOP_REQ_0", 0, "stop request off">,
        Enum<"PIT_STOP_REQ_1", 1, "stop request on">,
      ]>,
      Field<"FLEXSPI_STOP_REQ", 11, 1, ReadWrite, "FlexSPI stop request.", [
        Enum<"FLEXSPI_STOP_REQ_0", 0, "stop request off">,
        Enum<"FLEXSPI_STOP_REQ_1", 1, "stop request on">,
      ]>,
      Field<"FLEXIO1_STOP_REQ", 12, 1, ReadWrite, "FlexIO1 stop request.", [
        Enum<"FLEXIO1_STOP_REQ_0", 0, "stop request off">,
        Enum<"FLEXIO1_STOP_REQ_1", 1, "stop request on">,
      ]>,
      Field<"FLEXIO2_STOP_REQ", 13, 1, ReadWrite, "FlexIO2 stop request.", [
        Enum<"FLEXIO2_STOP_REQ_0", 0, "stop request off">,
        Enum<"FLEXIO2_STOP_REQ_1", 1, "stop request on">,
      ]>,
      Field<"FLEXIO3_STOP_REQ", 14, 1, ReadWrite, "On-platform flexio3 stop request.", [
        Enum<"FLEXIO3_STOP_REQ_0", 0, "stop request off">,
        Enum<"FLEXIO3_STOP_REQ_1", 1, "stop request on">,
      ]>,
      Field<"FLEXSPI2_STOP_REQ", 15, 1, ReadWrite, "FlexSPI2 stop request.", [
        Enum<"FLEXSPI2_STOP_REQ_0", 0, "stop request off">,
        Enum<"FLEXSPI2_STOP_REQ_1", 1, "stop request on">,
      ]>,
      Field<"EDMA_STOP_ACK", 16, 1, Read, "EDMA stop acknowledge. This is a status (read-only) bit", [
        Enum<"EDMA_STOP_ACK_0", 0, "EDMA stop acknowledge is not asserted">,
        Enum<"EDMA_STOP_ACK_1", 1, "EDMA stop acknowledge is asserted (EDMA is in STOP mode).">,
      ]>,
      Field<"CAN1_STOP_ACK", 17, 1, Read, "CAN1 stop acknowledge.", [
        Enum<"CAN1_STOP_ACK_0", 0, "CAN1 stop acknowledge is not asserted">,
        Enum<"CAN1_STOP_ACK_1", 1, "CAN1 stop acknowledge is asserted">,
      ]>,
      Field<"CAN2_STOP_ACK", 18, 1, Read, "CAN2 stop acknowledge.", [
        Enum<"CAN2_STOP_ACK_0", 0, "CAN2 stop acknowledge is not asserted">,
        Enum<"CAN2_STOP_ACK_1", 1, "CAN2 stop acknowledge is asserted">,
      ]>,
      Field<"TRNG_STOP_ACK", 19, 1, Read, "TRNG stop acknowledge", [
        Enum<"TRNG_STOP_ACK_0", 0, "TRNG stop acknowledge is not asserted">,
        Enum<"TRNG_STOP_ACK_1", 1, "TRNG stop acknowledge is asserted">,
      ]>,
      Field<"ENET_STOP_ACK", 20, 1, Read, "ENET stop acknowledge.", [
        Enum<"ENET_STOP_ACK_0", 0, "ENET1 stop acknowledge is not asserted">,
        Enum<"ENET_STOP_ACK_1", 1, "ENET1 stop acknowledge is asserted">,
      ]>,
      Field<"SAI1_STOP_ACK", 21, 1, Read, "SAI1 stop acknowledge", [
        Enum<"SAI1_STOP_ACK_0", 0, "SAI1 stop acknowledge is not asserted">,
        Enum<"SAI1_STOP_ACK_1", 1, "SAI1 stop acknowledge is asserted">,
      ]>,
      Field<"SAI2_STOP_ACK", 22, 1, Read, "SAI2 stop acknowledge", [
        Enum<"SAI2_STOP_ACK_0", 0, "SAI2 stop acknowledge is not asserted">,
        Enum<"SAI2_STOP_ACK_1", 1, "SAI2 stop acknowledge is asserted">,
      ]>,
      Field<"SAI3_STOP_ACK", 23, 1, Read, "SAI3 stop acknowledge", [
        Enum<"SAI3_STOP_ACK_0", 0, "SAI3 stop acknowledge is not asserted">,
        Enum<"SAI3_STOP_ACK_1", 1, "SAI3 stop acknowledge is asserted">,
      ]>,
      Field<"ENET2_STOP_ACK", 24, 1, Read, "ENET2 stop acknowledge.", [
        Enum<"ENET2_STOP_ACK_0", 0, "ENET2 stop acknowledge is not asserted">,
        Enum<"ENET2_STOP_ACK_1", 1, "ENET2 stop acknowledge is asserted">,
      ]>,
      Field<"SEMC_STOP_ACK", 25, 1, Read, "SEMC stop acknowledge", [
        Enum<"SEMC_STOP_ACK_0", 0, "SEMC stop acknowledge is not asserted">,
        Enum<"SEMC_STOP_ACK_1", 1, "SEMC stop acknowledge is asserted">,
      ]>,
      Field<"PIT_STOP_ACK", 26, 1, Read, "PIT stop acknowledge", [
        Enum<"PIT_STOP_ACK_0", 0, "PIT stop acknowledge is not asserted">,
        Enum<"PIT_STOP_ACK_1", 1, "PIT stop acknowledge is asserted">,
      ]>,
      Field<"FLEXSPI_STOP_ACK", 27, 1, Read, "FLEXSPI stop acknowledge", [
        Enum<"FLEXSPI_STOP_ACK_0", 0, "FLEXSPI stop acknowledge is not asserted">,
        Enum<"FLEXSPI_STOP_ACK_1", 1, "FLEXSPI stop acknowledge is asserted">,
      ]>,
      Field<"FLEXIO1_STOP_ACK", 28, 1, Read, "FLEXIO1 stop acknowledge", [
        Enum<"FLEXIO1_STOP_ACK_0", 0, "FLEXIO1 stop acknowledge is not asserted">,
        Enum<"FLEXIO1_STOP_ACK_1", 1, "FLEXIO1 stop acknowledge is asserted">,
      ]>,
      Field<"FLEXIO2_STOP_ACK", 29, 1, Read, "FLEXIO2 stop acknowledge", [
        Enum<"FLEXIO2_STOP_ACK_0", 0, "FLEXIO2 stop acknowledge is not asserted">,
        Enum<"FLEXIO2_STOP_ACK_1", 1, "FLEXIO2 stop acknowledge is asserted (FLEXIO2 is in STOP mode)">,
      ]>,
      Field<"FLEXIO3_STOP_ACK", 30, 1, Read, "On-platform FLEXIO3 stop acknowledge", [
        Enum<"FLEXIO3_STOP_ACK_0", 0, "FLEXIO3 stop acknowledge is not asserted">,
        Enum<"FLEXIO3_STOP_ACK_1", 1, "FLEXIO3 stop acknowledge is asserted">,
      ]>,
      Field<"FLEXSPI2_STOP_ACK", 31, 1, Read, "FLEXSPI2 stop acknowledge", [
        Enum<"FLEXSPI2_STOP_ACK_0", 0, "FLEXSPI2 stop acknowledge is not asserted">,
        Enum<"FLEXSPI2_STOP_ACK_1", 1, "FLEXSPI2 stop acknowledge is asserted">,
      ]>,
    ], "GPR4 General Purpose Register">,
    Register<"GPR5", 0x14, 32, [
      Field<"WDOG1_MASK", 6, 1, ReadWrite, "WDOG1 Timeout Mask", [
        Enum<"WDOG1_MASK_0", 0, "WDOG1 Timeout behaves normally">,
        Enum<"WDOG1_MASK_1", 1, "WDOG1 Timeout is masked">,
      ]>,
      Field<"WDOG2_MASK", 7, 1, ReadWrite, "WDOG2 Timeout Mask", [
        Enum<"WDOG2_MASK_0", 0, "WDOG2 Timeout behaves normally">,
        Enum<"WDOG2_MASK_1", 1, "WDOG2 Timeout is masked">,
      ]>,
      Field<"GPT2_CAPIN1_SEL", 23, 1, ReadWrite, "GPT2 input capture channel 1 source select", [
        Enum<"GPT2_CAPIN1_SEL_0", 0, "source from GPT2_CAPTURE1">,
        Enum<"GPT2_CAPIN1_SEL_1", 1, "source from ENET_1588_EVENT3_OUT (chnnal 3 of IEEE 1588 timer)">,
      ]>,
      Field<"GPT2_CAPIN2_SEL", 24, 1, ReadWrite, "GPT2 input capture channel 2 source select", [
        Enum<"GPT2_CAPIN2_SEL_0", 0, "source from GPT2_CAPTURE2">,
        Enum<"GPT2_CAPIN2_SEL_1", 1, "source from ENET2_1588_EVENT3_OUT (chnnal 3 of IEEE 1588 timer)">,
      ]>,
      Field<"ENET_EVENT3IN_SEL", 25, 1, ReadWrite, "ENET input timer event3 source select", [
        Enum<"ENET_EVENT3IN_SEL_0", 0, "event3 source input from ENET_1588_EVENT3_IN">,
        Enum<"ENET_EVENT3IN_SEL_1", 1, "event3 source input from GPT2.GPT_COMPARE1">,
      ]>,
      Field<"ENET2_EVENT3IN_SEL", 26, 1, ReadWrite, "ENET2 input timer event3 source select", [
        Enum<"ENET2_EVENT3IN_SEL_0", 0, "event3 source input from ENET2_1588_EVENT3_IN">,
        Enum<"ENET2_EVENT3IN_SEL_1", 1, "event3 source input from GPT2.GPT_COMPARE2">,
      ]>,
      Field<"VREF_1M_CLK_GPT1", 28, 1, ReadWrite, "GPT1 1 MHz clock source select", [
        Enum<"VREF_1M_CLK_GPT1_0", 0, "GPT1 ipg_clk_highfreq driven by IPG_PERCLK">,
        Enum<"VREF_1M_CLK_GPT1_1", 1, "GPT1 ipg_clk_highfreq driven by anatop 1 MHz clock">,
      ]>,
      Field<"VREF_1M_CLK_GPT2", 29, 1, ReadWrite, "GPT2 1 MHz clock source select", [
        Enum<"VREF_1M_CLK_GPT2_0", 0, "GPT2 ipg_clk_highfreq driven by IPG_PERCLK">,
        Enum<"VREF_1M_CLK_GPT2_1", 1, "GPT2 ipg_clk_highfreq driven by anatop 1 MHz clock">,
      ]>,
    ], "GPR5 General Purpose Register">,
    Register<"GPR6", 0x18, 32, [
      Field<"QTIMER1_TRM0_INPUT_SEL", 0, 1, ReadWrite, "QTIMER1 TMR0 input select", [
        Enum<"QTIMER1_TRM0_INPUT_SEL_0", 0, "input from IOMUX">,
        Enum<"QTIMER1_TRM0_INPUT_SEL_1", 1, "input from XBAR">,
      ]>,
      Field<"QTIMER1_TRM1_INPUT_SEL", 1, 1, ReadWrite, "QTIMER1 TMR1 input select", [
        Enum<"QTIMER1_TRM1_INPUT_SEL_0", 0, "input from IOMUX">,
        Enum<"QTIMER1_TRM1_INPUT_SEL_1", 1, "input from XBAR">,
      ]>,
      Field<"QTIMER1_TRM2_INPUT_SEL", 2, 1, ReadWrite, "QTIMER1 TMR2 input select", [
        Enum<"QTIMER1_TRM2_INPUT_SEL_0", 0, "input from IOMUX">,
        Enum<"QTIMER1_TRM2_INPUT_SEL_1", 1, "input from XBAR">,
      ]>,
      Field<"QTIMER1_TRM3_INPUT_SEL", 3, 1, ReadWrite, "QTIMER1 TMR3 input select", [
        Enum<"QTIMER1_TRM3_INPUT_SEL_0", 0, "input from IOMUX">,
        Enum<"QTIMER1_TRM3_INPUT_SEL_1", 1, "input from XBAR">,
      ]>,
      Field<"QTIMER2_TRM0_INPUT_SEL", 4, 1, ReadWrite, "QTIMER2 TMR0 input select", [
        Enum<"QTIMER2_TRM0_INPUT_SEL_0", 0, "input from IOMUX">,
        Enum<"QTIMER2_TRM0_INPUT_SEL_1", 1, "input from XBAR">,
      ]>,
      Field<"QTIMER2_TRM1_INPUT_SEL", 5, 1, ReadWrite, "QTIMER2 TMR1 input select", [
        Enum<"QTIMER2_TRM1_INPUT_SEL_0", 0, "input from IOMUX">,
        Enum<"QTIMER2_TRM1_INPUT_SEL_1", 1, "input from XBAR">,
      ]>,
      Field<"QTIMER2_TRM2_INPUT_SEL", 6, 1, ReadWrite, "QTIMER2 TMR2 input select", [
        Enum<"QTIMER2_TRM2_INPUT_SEL_0", 0, "input from IOMUX">,
        Enum<"QTIMER2_TRM2_INPUT_SEL_1", 1, "input from XBAR">,
      ]>,
      Field<"QTIMER2_TRM3_INPUT_SEL", 7, 1, ReadWrite, "QTIMER2 TMR3 input select", [
        Enum<"QTIMER2_TRM3_INPUT_SEL_0", 0, "input from IOMUX">,
        Enum<"QTIMER2_TRM3_INPUT_SEL_1", 1, "input from XBAR">,
      ]>,
      Field<"QTIMER3_TRM0_INPUT_SEL", 8, 1, ReadWrite, "QTIMER3 TMR0 input select", [
        Enum<"QTIMER3_TRM0_INPUT_SEL_0", 0, "input from IOMUX">,
        Enum<"QTIMER3_TRM0_INPUT_SEL_1", 1, "input from XBAR">,
      ]>,
      Field<"QTIMER3_TRM1_INPUT_SEL", 9, 1, ReadWrite, "QTIMER3 TMR1 input select", [
        Enum<"QTIMER3_TRM1_INPUT_SEL_0", 0, "input from IOMUX">,
        Enum<"QTIMER3_TRM1_INPUT_SEL_1", 1, "input from XBAR">,
      ]>,
      Field<"QTIMER3_TRM2_INPUT_SEL", 10, 1, ReadWrite, "QTIMER3 TMR2 input select", [
        Enum<"QTIMER3_TRM2_INPUT_SEL_0", 0, "input from IOMUX">,
        Enum<"QTIMER3_TRM2_INPUT_SEL_1", 1, "input from XBAR">,
      ]>,
      Field<"QTIMER3_TRM3_INPUT_SEL", 11, 1, ReadWrite, "QTIMER3 TMR3 input select", [
        Enum<"QTIMER3_TRM3_INPUT_SEL_0", 0, "input from IOMUX">,
        Enum<"QTIMER3_TRM3_INPUT_SEL_1", 1, "input from XBAR">,
      ]>,
      Field<"QTIMER4_TRM0_INPUT_SEL", 12, 1, ReadWrite, "QTIMER4 TMR0 input select", [
        Enum<"QTIMER4_TRM0_INPUT_SEL_0", 0, "input from IOMUX">,
        Enum<"QTIMER4_TRM0_INPUT_SEL_1", 1, "input from XBAR">,
      ]>,
      Field<"QTIMER4_TRM1_INPUT_SEL", 13, 1, ReadWrite, "QTIMER4 TMR1 input select", [
        Enum<"QTIMER4_TRM1_INPUT_SEL_0", 0, "input from IOMUX">,
        Enum<"QTIMER4_TRM1_INPUT_SEL_1", 1, "input from XBAR">,
      ]>,
      Field<"QTIMER4_TRM2_INPUT_SEL", 14, 1, ReadWrite, "QTIMER4 TMR2 input select", [
        Enum<"QTIMER4_TRM2_INPUT_SEL_0", 0, "input from IOMUX">,
        Enum<"QTIMER4_TRM2_INPUT_SEL_1", 1, "input from XBAR">,
      ]>,
      Field<"QTIMER4_TRM3_INPUT_SEL", 15, 1, ReadWrite, "QTIMER4 TMR3 input select", [
        Enum<"QTIMER4_TRM3_INPUT_SEL_0", 0, "input from IOMUX">,
        Enum<"QTIMER4_TRM3_INPUT_SEL_1", 1, "input from XBAR">,
      ]>,
      Field<"IOMUXC_XBAR_DIR_SEL_4", 16, 1, ReadWrite, "IOMUXC XBAR_INOUT4 function direction select", [
        Enum<"IOMUXC_XBAR_DIR_SEL_4_0", 0, "XBAR_INOUT as input">,
        Enum<"IOMUXC_XBAR_DIR_SEL_4_1", 1, "XBAR_INOUT as output">,
      ]>,
      Field<"IOMUXC_XBAR_DIR_SEL_5", 17, 1, ReadWrite, "IOMUXC XBAR_INOUT5 function direction select", [
        Enum<"IOMUXC_XBAR_DIR_SEL_5_0", 0, "XBAR_INOUT as input">,
        Enum<"IOMUXC_XBAR_DIR_SEL_5_1", 1, "XBAR_INOUT as output">,
      ]>,
      Field<"IOMUXC_XBAR_DIR_SEL_6", 18, 1, ReadWrite, "IOMUXC XBAR_INOUT6 function direction select", [
        Enum<"IOMUXC_XBAR_DIR_SEL_6_0", 0, "XBAR_INOUT as input">,
        Enum<"IOMUXC_XBAR_DIR_SEL_6_1", 1, "XBAR_INOUT as output">,
      ]>,
      Field<"IOMUXC_XBAR_DIR_SEL_7", 19, 1, ReadWrite, "IOMUXC XBAR_INOUT7 function direction select", [
        Enum<"IOMUXC_XBAR_DIR_SEL_7_0", 0, "XBAR_INOUT as input">,
        Enum<"IOMUXC_XBAR_DIR_SEL_7_1", 1, "XBAR_INOUT as output">,
      ]>,
      Field<"IOMUXC_XBAR_DIR_SEL_8", 20, 1, ReadWrite, "IOMUXC XBAR_INOUT8 function direction select", [
        Enum<"IOMUXC_XBAR_DIR_SEL_8_0", 0, "XBAR_INOUT as input">,
        Enum<"IOMUXC_XBAR_DIR_SEL_8_1", 1, "XBAR_INOUT as output">,
      ]>,
      Field<"IOMUXC_XBAR_DIR_SEL_9", 21, 1, ReadWrite, "IOMUXC XBAR_INOUT9 function direction select", [
        Enum<"IOMUXC_XBAR_DIR_SEL_9_0", 0, "XBAR_INOUT as input">,
        Enum<"IOMUXC_XBAR_DIR_SEL_9_1", 1, "XBAR_INOUT as output">,
      ]>,
      Field<"IOMUXC_XBAR_DIR_SEL_10", 22, 1, ReadWrite, "IOMUXC XBAR_INOUT10 function direction select", [
        Enum<"IOMUXC_XBAR_DIR_SEL_10_0", 0, "XBAR_INOUT as input">,
        Enum<"IOMUXC_XBAR_DIR_SEL_10_1", 1, "XBAR_INOUT as output">,
      ]>,
      Field<"IOMUXC_XBAR_DIR_SEL_11", 23, 1, ReadWrite, "IOMUXC XBAR_INOUT11 function direction select", [
        Enum<"IOMUXC_XBAR_DIR_SEL_11_0", 0, "XBAR_INOUT as input">,
        Enum<"IOMUXC_XBAR_DIR_SEL_11_1", 1, "XBAR_INOUT as output">,
      ]>,
      Field<"IOMUXC_XBAR_DIR_SEL_12", 24, 1, ReadWrite, "IOMUXC XBAR_INOUT12 function direction select", [
        Enum<"IOMUXC_XBAR_DIR_SEL_12_0", 0, "XBAR_INOUT as input">,
        Enum<"IOMUXC_XBAR_DIR_SEL_12_1", 1, "XBAR_INOUT as output">,
      ]>,
      Field<"IOMUXC_XBAR_DIR_SEL_13", 25, 1, ReadWrite, "IOMUXC XBAR_INOUT13 function direction select", [
        Enum<"IOMUXC_XBAR_DIR_SEL_13_0", 0, "XBAR_INOUT as input">,
        Enum<"IOMUXC_XBAR_DIR_SEL_13_1", 1, "XBAR_INOUT as output">,
      ]>,
      Field<"IOMUXC_XBAR_DIR_SEL_14", 26, 1, ReadWrite, "IOMUXC XBAR_INOUT14 function direction select", [
        Enum<"IOMUXC_XBAR_DIR_SEL_14_0", 0, "XBAR_INOUT as input">,
        Enum<"IOMUXC_XBAR_DIR_SEL_14_1", 1, "XBAR_INOUT as output">,
      ]>,
      Field<"IOMUXC_XBAR_DIR_SEL_15", 27, 1, ReadWrite, "IOMUXC XBAR_INOUT15 function direction select", [
        Enum<"IOMUXC_XBAR_DIR_SEL_15_0", 0, "XBAR_INOUT as input">,
        Enum<"IOMUXC_XBAR_DIR_SEL_15_1", 1, "XBAR_INOUT as output">,
      ]>,
      Field<"IOMUXC_XBAR_DIR_SEL_16", 28, 1, ReadWrite, "IOMUXC XBAR_INOUT16 function direction select", [
        Enum<"IOMUXC_XBAR_DIR_SEL_16_0", 0, "XBAR_INOUT as input">,
        Enum<"IOMUXC_XBAR_DIR_SEL_16_1", 1, "XBAR_INOUT as output">,
      ]>,
      Field<"IOMUXC_XBAR_DIR_SEL_17", 29, 1, ReadWrite, "IOMUXC XBAR_INOUT17 function direction select", [
        Enum<"IOMUXC_XBAR_DIR_SEL_17_0", 0, "XBAR_INOUT as input">,
        Enum<"IOMUXC_XBAR_DIR_SEL_17_1", 1, "XBAR_INOUT as output">,
      ]>,
      Field<"IOMUXC_XBAR_DIR_SEL_18", 30, 1, ReadWrite, "IOMUXC XBAR_INOUT18 function direction select", [
        Enum<"IOMUXC_XBAR_DIR_SEL_18_0", 0, "XBAR_INOUT as input">,
        Enum<"IOMUXC_XBAR_DIR_SEL_18_1", 1, "XBAR_INOUT as output">,
      ]>,
      Field<"IOMUXC_XBAR_DIR_SEL_19", 31, 1, ReadWrite, "IOMUXC XBAR_INOUT19 function direction select", [
        Enum<"IOMUXC_XBAR_DIR_SEL_19_0", 0, "XBAR_INOUT as input">,
        Enum<"IOMUXC_XBAR_DIR_SEL_19_1", 1, "XBAR_INOUT as output">,
      ]>,
    ], "GPR6 General Purpose Register">,
    Register<"GPR7", 0x1c, 32, [
      Field<"LPI2C1_STOP_REQ", 0, 1, ReadWrite, "LPI2C1 stop request", [
        Enum<"LPI2C1_STOP_REQ_0", 0, "stop request off">,
        Enum<"LPI2C1_STOP_REQ_1", 1, "stop request on">,
      ]>,
      Field<"LPI2C2_STOP_REQ", 1, 1, ReadWrite, "LPI2C2 stop request", [
        Enum<"LPI2C2_STOP_REQ_0", 0, "stop request off">,
        Enum<"LPI2C2_STOP_REQ_1", 1, "stop request on">,
      ]>,
      Field<"LPI2C3_STOP_REQ", 2, 1, ReadWrite, "LPI2C3 stop request", [
        Enum<"LPI2C3_STOP_REQ_0", 0, "stop request off">,
        Enum<"LPI2C3_STOP_REQ_1", 1, "stop request on">,
      ]>,
      Field<"LPI2C4_STOP_REQ", 3, 1, ReadWrite, "LPI2C4 stop request", [
        Enum<"LPI2C4_STOP_REQ_0", 0, "stop request off">,
        Enum<"LPI2C4_STOP_REQ_1", 1, "stop request on">,
      ]>,
      Field<"LPSPI1_STOP_REQ", 4, 1, ReadWrite, "LPSPI1 stop request", [
        Enum<"LPSPI1_STOP_REQ_0", 0, "stop request off">,
        Enum<"LPSPI1_STOP_REQ_1", 1, "stop request on">,
      ]>,
      Field<"LPSPI2_STOP_REQ", 5, 1, ReadWrite, "LPSPI2 stop request", [
        Enum<"LPSPI2_STOP_REQ_0", 0, "stop request off">,
        Enum<"LPSPI2_STOP_REQ_1", 1, "stop request on">,
      ]>,
      Field<"LPSPI3_STOP_REQ", 6, 1, ReadWrite, "LPSPI3 stop request", [
        Enum<"LPSPI3_STOP_REQ_0", 0, "stop request off">,
        Enum<"LPSPI3_STOP_REQ_1", 1, "stop request on">,
      ]>,
      Field<"LPSPI4_STOP_REQ", 7, 1, ReadWrite, "LPSPI4 stop request", [
        Enum<"LPSPI4_STOP_REQ_0", 0, "stop request off">,
        Enum<"LPSPI4_STOP_REQ_1", 1, "stop request on">,
      ]>,
      Field<"LPUART1_STOP_REQ", 8, 1, ReadWrite, "LPUART1 stop request", [
        Enum<"LPUART1_STOP_REQ_0", 0, "stop request off">,
        Enum<"LPUART1_STOP_REQ_1", 1, "stop request on">,
      ]>,
      Field<"LPUART2_STOP_REQ", 9, 1, ReadWrite, "LPUART1 stop request", [
        Enum<"LPUART2_STOP_REQ_0", 0, "stop request off">,
        Enum<"LPUART2_STOP_REQ_1", 1, "stop request on">,
      ]>,
      Field<"LPUART3_STOP_REQ", 10, 1, ReadWrite, "LPUART3 stop request", [
        Enum<"LPUART3_STOP_REQ_0", 0, "stop request off">,
        Enum<"LPUART3_STOP_REQ_1", 1, "stop request on">,
      ]>,
      Field<"LPUART4_STOP_REQ", 11, 1, ReadWrite, "LPUART4 stop request", [
        Enum<"LPUART4_STOP_REQ_0", 0, "stop request off">,
        Enum<"LPUART4_STOP_REQ_1", 1, "stop request on">,
      ]>,
      Field<"LPUART5_STOP_REQ", 12, 1, ReadWrite, "LPUART5 stop request", [
        Enum<"LPUART5_STOP_REQ_0", 0, "stop request off">,
        Enum<"LPUART5_STOP_REQ_1", 1, "stop request on">,
      ]>,
      Field<"LPUART6_STOP_REQ", 13, 1, ReadWrite, "LPUART6 stop request", [
        Enum<"LPUART6_STOP_REQ_0", 0, "stop request off">,
        Enum<"LPUART6_STOP_REQ_1", 1, "stop request on">,
      ]>,
      Field<"LPUART7_STOP_REQ", 14, 1, ReadWrite, "LPUART7 stop request", [
        Enum<"LPUART7_STOP_REQ_0", 0, "stop request off">,
        Enum<"LPUART7_STOP_REQ_1", 1, "stop request on">,
      ]>,
      Field<"LPUART8_STOP_REQ", 15, 1, ReadWrite, "LPUART8 stop request", [
        Enum<"LPUART8_STOP_REQ_0", 0, "stop request off">,
        Enum<"LPUART8_STOP_REQ_1", 1, "stop request on">,
      ]>,
      Field<"LPI2C1_STOP_ACK", 16, 1, Read, "LPI2C1 stop acknowledge", [
        Enum<"LPI2C1_STOP_ACK_0", 0, "stop acknowledge is not asserted">,
        Enum<"LPI2C1_STOP_ACK_1", 1, "stop acknowledge is asserted (the module is in Stop mode)">,
      ]>,
      Field<"LPI2C2_STOP_ACK", 17, 1, Read, "LPI2C2 stop acknowledge", [
        Enum<"LPI2C2_STOP_ACK_0", 0, "stop acknowledge is not asserted">,
        Enum<"LPI2C2_STOP_ACK_1", 1, "stop acknowledge is asserted">,
      ]>,
      Field<"LPI2C3_STOP_ACK", 18, 1, Read, "LPI2C3 stop acknowledge", [
        Enum<"LPI2C3_STOP_ACK_0", 0, "stop acknowledge is not asserted">,
        Enum<"LPI2C3_STOP_ACK_1", 1, "stop acknowledge is asserted">,
      ]>,
      Field<"LPI2C4_STOP_ACK", 19, 1, Read, "LPI2C4 stop acknowledge", [
        Enum<"LPI2C4_STOP_ACK_0", 0, "stop acknowledge is not asserted">,
        Enum<"LPI2C4_STOP_ACK_1", 1, "stop acknowledge is asserted">,
      ]>,
      Field<"LPSPI1_STOP_ACK", 20, 1, Read, "LPSPI1 stop acknowledge", [
        Enum<"LPSPI1_STOP_ACK_0", 0, "stop acknowledge is not asserted">,
        Enum<"LPSPI1_STOP_ACK_1", 1, "stop acknowledge is asserted">,
      ]>,
      Field<"LPSPI2_STOP_ACK", 21, 1, Read, "LPSPI2 stop acknowledge", [
        Enum<"LPSPI2_STOP_ACK_0", 0, "stop acknowledge is not asserted">,
        Enum<"LPSPI2_STOP_ACK_1", 1, "stop acknowledge is asserted">,
      ]>,
      Field<"LPSPI3_STOP_ACK", 22, 1, Read, "LPSPI3 stop acknowledge", [
        Enum<"LPSPI3_STOP_ACK_0", 0, "stop acknowledge is not asserted">,
        Enum<"LPSPI3_STOP_ACK_1", 1, "stop acknowledge is asserted">,
      ]>,
      Field<"LPSPI4_STOP_ACK", 23, 1, Read, "LPSPI4 stop acknowledge", [
        Enum<"LPSPI4_STOP_ACK_0", 0, "stop acknowledge is not asserted">,
        Enum<"LPSPI4_STOP_ACK_1", 1, "stop acknowledge is asserted">,
      ]>,
      Field<"LPUART1_STOP_ACK", 24, 1, Read, "LPUART1 stop acknowledge", [
        Enum<"LPUART1_STOP_ACK_0", 0, "stop acknowledge is not asserted">,
        Enum<"LPUART1_STOP_ACK_1", 1, "stop acknowledge is asserted">,
      ]>,
      Field<"LPUART2_STOP_ACK", 25, 1, Read, "LPUART1 stop acknowledge", [
        Enum<"LPUART2_STOP_ACK_0", 0, "stop acknowledge is not asserted">,
        Enum<"LPUART2_STOP_ACK_1", 1, "stop acknowledge is asserted">,
      ]>,
      Field<"LPUART3_STOP_ACK", 26, 1, Read, "LPUART3 stop acknowledge", [
        Enum<"LPUART3_STOP_ACK_0", 0, "stop acknowledge is not asserted">,
        Enum<"LPUART3_STOP_ACK_1", 1, "stop acknowledge is asserted">,
      ]>,
      Field<"LPUART4_STOP_ACK", 27, 1, Read, "LPUART4 stop acknowledge", [
        Enum<"LPUART4_STOP_ACK_0", 0, "stop acknowledge is not asserted">,
        Enum<"LPUART4_STOP_ACK_1", 1, "stop acknowledge is asserted">,
      ]>,
      Field<"LPUART5_STOP_ACK", 28, 1, Read, "LPUART5 stop acknowledge", [
        Enum<"LPUART5_STOP_ACK_0", 0, "stop acknowledge is not asserted">,
        Enum<"LPUART5_STOP_ACK_1", 1, "stop acknowledge is asserted">,
      ]>,
      Field<"LPUART6_STOP_ACK", 29, 1, Read, "LPUART6 stop acknowledge", [
        Enum<"LPUART6_STOP_ACK_0", 0, "stop acknowledge is not asserted">,
        Enum<"LPUART6_STOP_ACK_1", 1, "stop acknowledge is asserted">,
      ]>,
      Field<"LPUART7_STOP_ACK", 30, 1, Read, "LPUART7 stop acknowledge", [
        Enum<"LPUART7_STOP_ACK_0", 0, "stop acknowledge is not asserted">,
        Enum<"LPUART7_STOP_ACK_1", 1, "stop acknowledge is asserted">,
      ]>,
      Field<"LPUART8_STOP_ACK", 31, 1, Read, "LPUART8 stop acknowledge", [
        Enum<"LPUART8_STOP_ACK_0", 0, "stop acknowledge is not asserted">,
        Enum<"LPUART8_STOP_ACK_1", 1, "stop acknowledge is asserted (the module is in Stop mode)">,
      ]>,
    ], "GPR7 General Purpose Register">,
    Register<"GPR8", 0x20, 32, [
      Field<"LPI2C1_IPG_STOP_MODE", 0, 1, ReadWrite, "LPI2C1 stop mode selection, cannot change when ipg_stop is asserted.", [
        Enum<"LPI2C1_IPG_STOP_MODE_0", 0, "the module is functional in Stop mode">,
        Enum<"LPI2C1_IPG_STOP_MODE_1", 1, "the module is NOT functional in Stop mode, when this bit is equal to 1 and ipg_stop is asserted">,
      ]>,
      Field<"LPI2C1_IPG_DOZE", 1, 1, ReadWrite, "LPI2C1 ipg_doze mode", [
        Enum<"LPI2C1_IPG_DOZE_0", 0, "not in doze mode">,
        Enum<"LPI2C1_IPG_DOZE_1", 1, "in doze mode">,
      ]>,
      Field<"LPI2C2_IPG_STOP_MODE", 2, 1, ReadWrite, "LPI2C2 stop mode selection, cannot change when ipg_stop is asserted.", [
        Enum<"LPI2C2_IPG_STOP_MODE_0", 0, "the module is functional in Stop mode">,
        Enum<"LPI2C2_IPG_STOP_MODE_1", 1, "the module is NOT functional in Stop mode, when this bit is equal to 1 and ipg_stop is asserted">,
      ]>,
      Field<"LPI2C2_IPG_DOZE", 3, 1, ReadWrite, "LPI2C2 ipg_doze mode", [
        Enum<"LPI2C2_IPG_DOZE_0", 0, "not in doze mode">,
        Enum<"LPI2C2_IPG_DOZE_1", 1, "in doze mode">,
      ]>,
      Field<"LPI2C3_IPG_STOP_MODE", 4, 1, ReadWrite, "LPI2C3 stop mode selection, cannot change when ipg_stop is asserted.", [
        Enum<"LPI2C3_IPG_STOP_MODE_0", 0, "the module is functional in Stop mode">,
        Enum<"LPI2C3_IPG_STOP_MODE_1", 1, "the module is NOT functional in Stop mode, when this bit is equal to 1 and ipg_stop is asserted">,
      ]>,
      Field<"LPI2C3_IPG_DOZE", 5, 1, ReadWrite, "LPI2C3 ipg_doze mode", [
        Enum<"LPI2C3_IPG_DOZE_0", 0, "not in doze mode">,
        Enum<"LPI2C3_IPG_DOZE_1", 1, "in doze mode">,
      ]>,
      Field<"LPI2C4_IPG_STOP_MODE", 6, 1, ReadWrite, "LPI2C4 stop mode selection, cannot change when ipg_stop is asserted.", [
        Enum<"LPI2C4_IPG_STOP_MODE_0", 0, "the module is functional in Stop mode">,
        Enum<"LPI2C4_IPG_STOP_MODE_1", 1, "the module is NOT functional in Stop mode, when this bit is equal to 1 and ipg_stop is asserted">,
      ]>,
      Field<"LPI2C4_IPG_DOZE", 7, 1, ReadWrite, "LPI2C4 ipg_doze mode", [
        Enum<"LPI2C4_IPG_DOZE_0", 0, "not in doze mode">,
        Enum<"LPI2C4_IPG_DOZE_1", 1, "in doze mode">,
      ]>,
      Field<"LPSPI1_IPG_STOP_MODE", 8, 1, ReadWrite, "LPSPI1 stop mode selection, cannot change when ipg_stop is asserted.", [
        Enum<"LPSPI1_IPG_STOP_MODE_0", 0, "the module is functional in Stop mode">,
        Enum<"LPSPI1_IPG_STOP_MODE_1", 1, "the module is NOT functional in Stop mode, when this bit is equal to 1 and ipg_stop is asserted">,
      ]>,
      Field<"LPSPI1_IPG_DOZE", 9, 1, ReadWrite, "LPSPI1 ipg_doze mode", [
        Enum<"LPSPI1_IPG_DOZE_0", 0, "not in doze mode">,
        Enum<"LPSPI1_IPG_DOZE_1", 1, "in doze mode">,
      ]>,
      Field<"LPSPI2_IPG_STOP_MODE", 10, 1, ReadWrite, "LPSPI2 stop mode selection, cannot change when ipg_stop is asserted.", [
        Enum<"LPSPI2_IPG_STOP_MODE_0", 0, "the module is functional in Stop mode">,
        Enum<"LPSPI2_IPG_STOP_MODE_1", 1, "the module is NOT functional in Stop mode, when this bit is equal to 1 and ipg_stop is asserted">,
      ]>,
      Field<"LPSPI2_IPG_DOZE", 11, 1, ReadWrite, "LPSPI2 ipg_doze mode", [
        Enum<"LPSPI2_IPG_DOZE_0", 0, "not in doze mode">,
        Enum<"LPSPI2_IPG_DOZE_1", 1, "in doze mode">,
      ]>,
      Field<"LPSPI3_IPG_STOP_MODE", 12, 1, ReadWrite, "LPSPI3 stop mode selection, cannot change when ipg_stop is asserted.", [
        Enum<"LPSPI3_IPG_STOP_MODE_0", 0, "the module is functional in Stop mode">,
        Enum<"LPSPI3_IPG_STOP_MODE_1", 1, "the module is NOT functional in Stop mode, when this bit is equal to 1 and ipg_stop is asserted">,
      ]>,
      Field<"LPSPI3_IPG_DOZE", 13, 1, ReadWrite, "LPSPI3 ipg_doze mode", [
        Enum<"LPSPI3_IPG_DOZE_0", 0, "not in doze mode">,
        Enum<"LPSPI3_IPG_DOZE_1", 1, "in doze mode">,
      ]>,
      Field<"LPSPI4_IPG_STOP_MODE", 14, 1, ReadWrite, "LPSPI4 stop mode selection, cannot change when ipg_stop is asserted.", [
        Enum<"LPSPI4_IPG_STOP_MODE_0", 0, "the module is functional in Stop mode">,
        Enum<"LPSPI4_IPG_STOP_MODE_1", 1, "the module is NOT functional in Stop mode, when this bit is equal to 1 and ipg_stop is asserted">,
      ]>,
      Field<"LPSPI4_IPG_DOZE", 15, 1, ReadWrite, "LPSPI4 ipg_doze mode", [
        Enum<"LPSPI4_IPG_DOZE_0", 0, "not in doze mode">,
        Enum<"LPSPI4_IPG_DOZE_1", 1, "in doze mode">,
      ]>,
      Field<"LPUART1_IPG_STOP_MODE", 16, 1, ReadWrite, "LPUART1 stop mode selection, cannot change when ipg_stop is asserted.", [
        Enum<"LPUART1_IPG_STOP_MODE_0", 0, "the module is functional in Stop mode">,
        Enum<"LPUART1_IPG_STOP_MODE_1", 1, "the module is NOT functional in Stop mode, when this bit is equal to 1 and ipg_stop is asserted">,
      ]>,
      Field<"LPUART1_IPG_DOZE", 17, 1, ReadWrite, "LPUART1 ipg_doze mode", [
        Enum<"LPUART1_IPG_DOZE_0", 0, "not in doze mode">,
        Enum<"LPUART1_IPG_DOZE_1", 1, "in doze mode">,
      ]>,
      Field<"LPUART2_IPG_STOP_MODE", 18, 1, ReadWrite, "LPUART2 stop mode selection, cannot change when ipg_stop is asserted.", [
        Enum<"LPUART2_IPG_STOP_MODE_0", 0, "the module is functional in Stop mode">,
        Enum<"LPUART2_IPG_STOP_MODE_1", 1, "the module is NOT functional in Stop mode, when this bit is equal to 1 and ipg_stop is asserted">,
      ]>,
      Field<"LPUART2_IPG_DOZE", 19, 1, ReadWrite, "LPUART2 ipg_doze mode", [
        Enum<"LPUART2_IPG_DOZE_0", 0, "not in doze mode">,
        Enum<"LPUART2_IPG_DOZE_1", 1, "in doze mode">,
      ]>,
      Field<"LPUART3_IPG_STOP_MODE", 20, 1, ReadWrite, "LPUART3 stop mode selection, cannot change when ipg_stop is asserted.", [
        Enum<"LPUART3_IPG_STOP_MODE_0", 0, "the module is functional in Stop mode">,
        Enum<"LPUART3_IPG_STOP_MODE_1", 1, "the module is NOT functional in Stop mode, when this bit is equal to 1 and ipg_stop is asserted">,
      ]>,
      Field<"LPUART3_IPG_DOZE", 21, 1, ReadWrite, "LPUART3 ipg_doze mode", [
        Enum<"LPUART3_IPG_DOZE_0", 0, "not in doze mode">,
        Enum<"LPUART3_IPG_DOZE_1", 1, "in doze mode">,
      ]>,
      Field<"LPUART4_IPG_STOP_MODE", 22, 1, ReadWrite, "LPUART4 stop mode selection, cannot change when ipg_stop is asserted.", [
        Enum<"LPUART4_IPG_STOP_MODE_0", 0, "the module is functional in Stop mode">,
        Enum<"LPUART4_IPG_STOP_MODE_1", 1, "the module is NOT functional in Stop mode, when this bit is equal to 1 and ipg_stop is asserted">,
      ]>,
      Field<"LPUART4_IPG_DOZE", 23, 1, ReadWrite, "LPUART4 ipg_doze mode", [
        Enum<"LPUART4_IPG_DOZE_0", 0, "not in doze mode">,
        Enum<"LPUART4_IPG_DOZE_1", 1, "in doze mode">,
      ]>,
      Field<"LPUART5_IPG_STOP_MODE", 24, 1, ReadWrite, "LPUART5 stop mode selection, cannot change when ipg_stop is asserted.", [
        Enum<"LPUART5_IPG_STOP_MODE_0", 0, "the module is functional in Stop mode">,
        Enum<"LPUART5_IPG_STOP_MODE_1", 1, "the module is NOT functional in Stop mode, when this bit is equal to 1 and ipg_stop is asserted">,
      ]>,
      Field<"LPUART5_IPG_DOZE", 25, 1, ReadWrite, "LPUART5 ipg_doze mode", [
        Enum<"LPUART5_IPG_DOZE_0", 0, "not in doze mode">,
        Enum<"LPUART5_IPG_DOZE_1", 1, "in doze mode">,
      ]>,
      Field<"LPUART6_IPG_STOP_MODE", 26, 1, ReadWrite, "LPUART6 stop mode selection, cannot change when ipg_stop is asserted.", [
        Enum<"LPUART6_IPG_STOP_MODE_0", 0, "the module is functional in Stop mode">,
        Enum<"LPUART6_IPG_STOP_MODE_1", 1, "the module is NOT functional in Stop mode, when this bit is equal to 1 and ipg_stop is asserted">,
      ]>,
      Field<"LPUART6_IPG_DOZE", 27, 1, ReadWrite, "LPUART6 ipg_doze mode", [
        Enum<"LPUART6_IPG_DOZE_0", 0, "not in doze mode">,
        Enum<"LPUART6_IPG_DOZE_1", 1, "in doze mode">,
      ]>,
      Field<"LPUART7_IPG_STOP_MODE", 28, 1, ReadWrite, "LPUART7 stop mode selection, cannot change when ipg_stop is asserted.", [
        Enum<"LPUART7_IPG_STOP_MODE_0", 0, "the module is functional in Stop mode">,
        Enum<"LPUART7_IPG_STOP_MODE_1", 1, "the module is NOT functional in Stop mode, when this bit is equal to 1 and ipg_stop is asserted">,
      ]>,
      Field<"LPUART7_IPG_DOZE", 29, 1, ReadWrite, "LPUART7 ipg_doze mode", [
        Enum<"LPUART7_IPG_DOZE_0", 0, "not in doze mode">,
        Enum<"LPUART7_IPG_DOZE_1", 1, "in doze mode">,
      ]>,
      Field<"LPUART8_IPG_STOP_MODE", 30, 1, ReadWrite, "LPUART8 stop mode selection, cannot change when ipg_stop is asserted.", [
        Enum<"LPUART8_IPG_STOP_MODE_0", 0, "the module is functional in Stop mode">,
        Enum<"LPUART8_IPG_STOP_MODE_1", 1, "the module is NOT functional in Stop mode, when this bit is equal to 1 and ipg_stop is asserted">,
      ]>,
      Field<"LPUART8_IPG_DOZE", 31, 1, ReadWrite, "LPUART8 ipg_doze mode", [
        Enum<"LPUART8_IPG_DOZE_0", 0, "not in doze mode">,
        Enum<"LPUART8_IPG_DOZE_1", 1, "in doze mode">,
      ]>,
    ], "GPR8 General Purpose Register">,
    Register<"GPR9", 0x24, 32, [
    ], "GPR9 General Purpose Register">,
    Register<"GPR10", 0x28, 32, [
      Field<"NIDEN", 0, 1, ReadWrite, "ARM non-secure (non-invasive) debug enable", [
        Enum<"NIDEN_0", 0, "Debug turned off.">,
        Enum<"NIDEN_1", 1, "Debug enabled (default).">,
      ]>,
      Field<"DBG_EN", 1, 1, ReadWrite, "ARM invasive debug enable", [
        Enum<"DBG_EN_0", 0, "Debug turned off.">,
        Enum<"DBG_EN_1", 1, "Debug enabled (default).">,
      ]>,
      Field<"SEC_ERR_RESP", 2, 1, ReadWrite, "Security error response enable for all security gaskets (on both AHB and AXI buses)", [
        Enum<"SEC_ERR_RESP_0", 0, "OKEY response">,
        Enum<"SEC_ERR_RESP_1", 1, "SLVError (default)">,
      ]>,
      Field<"DCPKEY_OCOTP_OR_KEYMUX", 4, 1, ReadWrite, "DCP Key selection bit.", [
        Enum<"DCPKEY_OCOTP_OR_KEYMUX_0", 0, "Select key from Key MUX (SNVS/OTPMK).">,
        Enum<"DCPKEY_OCOTP_OR_KEYMUX_1", 1, "Select key from OCOTP (SW_GP2).">,
      ]>,
      Field<"OCRAM_TZ_EN", 8, 1, ReadWrite, "OCRAM TrustZone (TZ) enable.", [
        Enum<"OCRAM_TZ_EN_0", 0, "The TrustZone feature is disabled. Entire OCRAM space is available for all access types (secure/non-secure/user/supervisor).">,
        Enum<"OCRAM_TZ_EN_1", 1, "The TrustZone feature is enabled. Access to address in the range specified by [ENDADDR:STARTADDR] follows the execution mode access policy described in CSU chapter.">,
      ]>,
      Field<"OCRAM_TZ_ADDR", 9, 7, ReadWrite, "OCRAM TrustZone (TZ) start address">,
      Field<"LOCK_NIDEN", 16, 1, ReadWrite, "Lock NIDEN field for changes", [
        Enum<"LOCK_NIDEN_0", 0, "Field is not locked">,
        Enum<"LOCK_NIDEN_1", 1, "Field is locked (read access only)">,
      ]>,
      Field<"LOCK_DBG_EN", 17, 1, ReadWrite, "Lock DBG_EN field for changes", [
        Enum<"LOCK_DBG_EN_0", 0, "Field is not locked">,
        Enum<"LOCK_DBG_EN_1", 1, "Field is locked (read access only)">,
      ]>,
      Field<"LOCK_SEC_ERR_RESP", 18, 1, ReadWrite, "Lock SEC_ERR_RESP field for changes", [
        Enum<"LOCK_SEC_ERR_RESP_0", 0, "Field is not locked">,
        Enum<"LOCK_SEC_ERR_RESP_1", 1, "Field is locked (read access only)">,
      ]>,
      Field<"LOCK_DCPKEY_OCOTP_OR_KEYMUX", 20, 1, ReadWrite, "Lock DCP Key OCOTP/Key MUX selection bit", [
        Enum<"LOCK_DCPKEY_OCOTP_OR_KEYMUX_0", 0, "Field is not locked">,
        Enum<"LOCK_DCPKEY_OCOTP_OR_KEYMUX_1", 1, "Field is locked (read access only)">,
      ]>,
      Field<"LOCK_OCRAM_TZ_EN", 24, 1, ReadWrite, "Lock OCRAM_TZ_EN field for changes", [
        Enum<"LOCK_OCRAM_TZ_EN_0", 0, "Field is not locked">,
        Enum<"LOCK_OCRAM_TZ_EN_1", 1, "Field is locked (read access only)">,
      ]>,
      Field<"LOCK_OCRAM_TZ_ADDR", 25, 7, ReadWrite, "Lock OCRAM_TZ_ADDR field for changes", [
        Enum<"LOCK_OCRAM_TZ_ADDR_0", 0, "Field is not locked">,
        Enum<"LOCK_OCRAM_TZ_ADDR_1", 1, "Field is locked (read access only)">,
      ]>,
    ], "GPR10 General Purpose Register">,
    Register<"GPR11", 0x2c, 32, [
      Field<"M7_APC_AC_R0_CTRL", 0, 2, ReadWrite, "Access control of memory region-0", [
        Enum<"M7_APC_AC_R0_CTRL_0", 0, "No access protection">,
        Enum<"M7_APC_AC_R0_CTRL_1", 1, "M7 debug protection enabled">,
        Enum<"M7_APC_AC_R0_CTRL_2", 2, "FlexSPI access protection">,
        Enum<"M7_APC_AC_R0_CTRL_3", 3, "Both M7 debug and FlexSPI access are protected">,
      ]>,
      Field<"M7_APC_AC_R1_CTRL", 2, 2, ReadWrite, "Access control of memory region-1", [
        Enum<"M7_APC_AC_R1_CTRL_0", 0, "No access protection">,
        Enum<"M7_APC_AC_R1_CTRL_1", 1, "M7 debug protection enabled">,
        Enum<"M7_APC_AC_R1_CTRL_2", 2, "FlexSPI access protection">,
        Enum<"M7_APC_AC_R1_CTRL_3", 3, "Both M7 debug and FlexSPI access are protected">,
      ]>,
      Field<"M7_APC_AC_R2_CTRL", 4, 2, ReadWrite, "Access control of memory region-2", [
        Enum<"M7_APC_AC_R2_CTRL_0", 0, "No access protection">,
        Enum<"M7_APC_AC_R2_CTRL_1", 1, "M7 debug protection enabled">,
        Enum<"M7_APC_AC_R2_CTRL_2", 2, "FlexSPI access protection">,
        Enum<"M7_APC_AC_R2_CTRL_3", 3, "Both M7 debug and FlexSPI access are protected">,
      ]>,
      Field<"M7_APC_AC_R3_CTRL", 6, 2, ReadWrite, "Access control of memory region-3", [
        Enum<"M7_APC_AC_R3_CTRL_0", 0, "No access protection">,
        Enum<"M7_APC_AC_R3_CTRL_1", 1, "M7 debug protection enabled">,
        Enum<"M7_APC_AC_R3_CTRL_2", 2, "FlexSPI access protection">,
        Enum<"M7_APC_AC_R3_CTRL_3", 3, "Both M7 debug and FlexSPI access are protected">,
      ]>,
      Field<"BEE_DE_RX_EN", 8, 4, ReadWrite, "BEE data decryption of memory region-n (n = 3 to 0)">,
    ], "GPR11 General Purpose Register">,
    Register<"GPR12", 0x30, 32, [
      Field<"FLEXIO1_IPG_STOP_MODE", 0, 1, ReadWrite, "FlexIO1 stop mode selection. Cannot change when ipg_stop is asserted.", [
        Enum<"FLEXIO1_IPG_STOP_MODE_0", 0, "FlexIO1 is functional in Stop mode.">,
        Enum<"FLEXIO1_IPG_STOP_MODE_1", 1, "When this bit is equal to 1'b1 and ipg_stop is asserted, FlexIO1 is not functional in Stop mode.">,
      ]>,
      Field<"FLEXIO1_IPG_DOZE", 1, 1, ReadWrite, "FLEXIO1 ipg_doze mode", [
        Enum<"FLEXIO1_IPG_DOZE_0", 0, "FLEXIO1 is not in doze mode">,
        Enum<"FLEXIO1_IPG_DOZE_1", 1, "FLEXIO1 is in doze mode">,
      ]>,
      Field<"FLEXIO2_IPG_STOP_MODE", 2, 1, ReadWrite, "FlexIO2 stop mode selection. Cannot change when ipg_stop is asserted.", [
        Enum<"FLEXIO2_IPG_STOP_MODE_0", 0, "FlexIO2 is functional in Stop mode.">,
        Enum<"FLEXIO2_IPG_STOP_MODE_1", 1, "When this bit is equal to 1'b1 and ipg_stop is asserted, FlexIO2 is not functional in Stop mode.">,
      ]>,
      Field<"FLEXIO2_IPG_DOZE", 3, 1, ReadWrite, "FLEXIO2 ipg_doze mode", [
        Enum<"FLEXIO2_IPG_DOZE_0", 0, "FLEXIO2 is not in doze mode">,
        Enum<"FLEXIO2_IPG_DOZE_1", 1, "FLEXIO2 is in doze mode">,
      ]>,
      Field<"ACMP_IPG_STOP_MODE", 4, 1, ReadWrite, "ACMP stop mode selection. Cannot change when ipg_stop is asserted.", [
        Enum<"ACMP_IPG_STOP_MODE_0", 0, "ACMP is functional in Stop mode.">,
        Enum<"ACMP_IPG_STOP_MODE_1", 1, "When this bit is equal to 1'b1 and ipg_stop is asserted, ACMP is not functional in Stop mode.">,
      ]>,
      Field<"FLEXIO3_IPG_STOP_MODE", 5, 1, ReadWrite, "FlexIO3 stop mode selection. Cannot change when ipg_stop is asserted.", [
        Enum<"FLEXIO3_IPG_STOP_MODE_0", 0, "FlexIO3 is functional in Stop mode.">,
        Enum<"FLEXIO3_IPG_STOP_MODE_1", 1, "When this bit is equal to 1'b1 and ipg_stop is asserted, FlexIO3 is not functional in Stop mode.">,
      ]>,
      Field<"FLEXIO3_IPG_DOZE", 6, 1, ReadWrite, "FLEXIO3 ipg_doze mode", [
        Enum<"FLEXIO3_IPG_DOZE_0", 0, "FLEXIO3 is not in doze mode">,
        Enum<"FLEXIO3_IPG_DOZE_1", 1, "FLEXIO3 is in doze mode">,
      ]>,
    ], "GPR12 General Purpose Register">,
    Register<"GPR13", 0x34, 32, [
      Field<"ARCACHE_USDHC", 0, 1, ReadWrite, "uSDHC block cacheable attribute value of AXI read transactions", [
        Enum<"ARCACHE_USDHC_0", 0, "Cacheable attribute is off for read transactions.">,
        Enum<"ARCACHE_USDHC_1", 1, "Cacheable attribute is on for read transactions.">,
      ]>,
      Field<"AWCACHE_USDHC", 1, 1, ReadWrite, "uSDHC block cacheable attribute value of AXI write transactions", [
        Enum<"AWCACHE_USDHC_0", 0, "Cacheable attribute is off for write transactions.">,
        Enum<"AWCACHE_USDHC_1", 1, "Cacheable attribute is on for write transactions.">,
      ]>,
      Field<"CANFD_STOP_REQ", 4, 1, ReadWrite, "CANFD stop request.", [
        Enum<"CANFD_STOP_REQ_0", 0, "stop request off">,
        Enum<"CANFD_STOP_REQ_1", 1, "stop request on">,
      ]>,
      Field<"CACHE_ENET", 7, 1, ReadWrite, "ENET block cacheable attribute value of AXI transactions", [
        Enum<"CACHE_ENET_0", 0, "Cacheable attribute is off for read/write transactions.">,
        Enum<"CACHE_ENET_1", 1, "Cacheable attribute is on for read/write transactions.">,
      ]>,
      Field<"CACHE_USB", 13, 1, ReadWrite, "USB block cacheable attribute value of AXI transactions", [
        Enum<"CACHE_USB_0", 0, "Cacheable attribute is off for read/write transactions.">,
        Enum<"CACHE_USB_1", 1, "Cacheable attribute is on for read/write transactions.">,
      ]>,
      Field<"CANFD_STOP_ACK", 20, 1, Read, "CANFD stop acknowledge.", [
        Enum<"CANFD_STOP_ACK_0", 0, "CANFD stop acknowledge is not asserted">,
        Enum<"CANFD_STOP_ACK_1", 1, "CANFD stop acknowledge is asserted">,
      ]>,
    ], "GPR13 General Purpose Register">,
    Register<"GPR14", 0x38, 32, [
      Field<"ACMP1_CMP_IGEN_TRIM_DN", 0, 1, ReadWrite, "reduces ACMP1 internal bias current by 30%", [
        Enum<"ACMP1_CMP_IGEN_TRIM_DN_0", 0, "no reduce">,
        Enum<"ACMP1_CMP_IGEN_TRIM_DN_1", 1, "reduces">,
      ]>,
      Field<"ACMP2_CMP_IGEN_TRIM_DN", 1, 1, ReadWrite, "reduces ACMP2 internal bias current by 30%", [
        Enum<"ACMP2_CMP_IGEN_TRIM_DN_0", 0, "no reduce">,
        Enum<"ACMP2_CMP_IGEN_TRIM_DN_1", 1, "reduces">,
      ]>,
      Field<"ACMP3_CMP_IGEN_TRIM_DN", 2, 1, ReadWrite, "reduces ACMP3 internal bias current by 30%", [
        Enum<"ACMP3_CMP_IGEN_TRIM_DN_0", 0, "no reduce">,
        Enum<"ACMP3_CMP_IGEN_TRIM_DN_1", 1, "reduces">,
      ]>,
      Field<"ACMP4_CMP_IGEN_TRIM_DN", 3, 1, ReadWrite, "reduces ACMP4 internal bias current by 30%", [
        Enum<"ACMP4_CMP_IGEN_TRIM_DN_0", 0, "no reduce">,
        Enum<"ACMP4_CMP_IGEN_TRIM_DN_1", 1, "reduces">,
      ]>,
      Field<"ACMP1_CMP_IGEN_TRIM_UP", 4, 1, ReadWrite, "increases ACMP1 internal bias current by 30%", [
        Enum<"ACMP1_CMP_IGEN_TRIM_UP_0", 0, "no increase">,
        Enum<"ACMP1_CMP_IGEN_TRIM_UP_1", 1, "increases">,
      ]>,
      Field<"ACMP2_CMP_IGEN_TRIM_UP", 5, 1, ReadWrite, "increases ACMP2 internal bias current by 30%", [
        Enum<"ACMP2_CMP_IGEN_TRIM_UP_0", 0, "no increase">,
        Enum<"ACMP2_CMP_IGEN_TRIM_UP_1", 1, "increases">,
      ]>,
      Field<"ACMP3_CMP_IGEN_TRIM_UP", 6, 1, ReadWrite, "increases ACMP3 internal bias current by 30%", [
        Enum<"ACMP3_CMP_IGEN_TRIM_UP_0", 0, "no increase">,
        Enum<"ACMP3_CMP_IGEN_TRIM_UP_1", 1, "increases">,
      ]>,
      Field<"ACMP4_CMP_IGEN_TRIM_UP", 7, 1, ReadWrite, "increases ACMP4 internal bias current by 30%", [
        Enum<"ACMP4_CMP_IGEN_TRIM_UP_0", 0, "no increase">,
        Enum<"ACMP4_CMP_IGEN_TRIM_UP_1", 1, "increases">,
      ]>,
      Field<"ACMP1_SAMPLE_SYNC_EN", 8, 1, ReadWrite, "ACMP1 sample_lv source select", [
        Enum<"ACMP1_SAMPLE_SYNC_EN_0", 0, "select XBAR output">,
        Enum<"ACMP1_SAMPLE_SYNC_EN_1", 1, "select synced sample_lv">,
      ]>,
      Field<"ACMP2_SAMPLE_SYNC_EN", 9, 1, ReadWrite, "ACMP2 sample_lv source select", [
        Enum<"ACMP2_SAMPLE_SYNC_EN_0", 0, "select XBAR output">,
        Enum<"ACMP2_SAMPLE_SYNC_EN_1", 1, "select synced sample_lv">,
      ]>,
      Field<"ACMP3_SAMPLE_SYNC_EN", 10, 1, ReadWrite, "ACMP3 sample_lv source select", [
        Enum<"ACMP3_SAMPLE_SYNC_EN_0", 0, "select XBAR output">,
        Enum<"ACMP3_SAMPLE_SYNC_EN_1", 1, "select synced sample_lv">,
      ]>,
      Field<"ACMP4_SAMPLE_SYNC_EN", 11, 1, ReadWrite, "ACMP4 sample_lv source select", [
        Enum<"ACMP4_SAMPLE_SYNC_EN_0", 0, "select XBAR output">,
        Enum<"ACMP4_SAMPLE_SYNC_EN_1", 1, "select synced sample_lv">,
      ]>,
      Field<"CM7_CFGITCMSZ", 16, 4, ReadWrite, "ITCM total size configuration", [
        Enum<"CM7_CFGITCMSZ_0", 0, "0 KB (No ITCM)">,
        Enum<"CM7_CFGITCMSZ_3", 3, "4 KB">,
        Enum<"CM7_CFGITCMSZ_4", 4, "8 KB">,
        Enum<"CM7_CFGITCMSZ_5", 5, "16 KB">,
        Enum<"CM7_CFGITCMSZ_6", 6, "32 KB">,
        Enum<"CM7_CFGITCMSZ_7", 7, "64 KB">,
        Enum<"CM7_CFGITCMSZ_8", 8, "128 KB">,
        Enum<"CM7_CFGITCMSZ_9", 9, "256 KB">,
        Enum<"CM7_CFGITCMSZ_10", 10, "512 KB">,
      ]>,
      Field<"CM7_CFGDTCMSZ", 20, 4, ReadWrite, "DTCM total size configuration", [
        Enum<"CM7_CFGDTCMSZ_0", 0, "0 KB (No DTCM)">,
        Enum<"CM7_CFGDTCMSZ_3", 3, "4 KB">,
        Enum<"CM7_CFGDTCMSZ_4", 4, "8 KB">,
        Enum<"CM7_CFGDTCMSZ_5", 5, "16 KB">,
        Enum<"CM7_CFGDTCMSZ_6", 6, "32 KB">,
        Enum<"CM7_CFGDTCMSZ_7", 7, "64 KB">,
        Enum<"CM7_CFGDTCMSZ_8", 8, "128 KB">,
        Enum<"CM7_CFGDTCMSZ_9", 9, "256 KB">,
        Enum<"CM7_CFGDTCMSZ_10", 10, "512 KB">,
      ]>,
    ], "GPR14 General Purpose Register">,
    Register<"GPR15", 0x3c, 32, [
    ], "GPR15 General Purpose Register">,
    Register<"GPR16", 0x40, 32, [
      Field<"INIT_ITCM_EN", 0, 1, ReadWrite, "ITCM enable initialization out of reset", [
        Enum<"INIT_ITCM_EN_0", 0, "ITCM is disabled">,
        Enum<"INIT_ITCM_EN_1", 1, "ITCM is enabled">,
      ]>,
      Field<"INIT_DTCM_EN", 1, 1, ReadWrite, "DTCM enable initialization out of reset", [
        Enum<"INIT_DTCM_EN_0", 0, "DTCM is disabled">,
        Enum<"INIT_DTCM_EN_1", 1, "DTCM is enabled">,
      ]>,
      Field<"FLEXRAM_BANK_CFG_SEL", 2, 1, ReadWrite, "FlexRAM bank config source select", [
        Enum<"FLEXRAM_BANK_CFG_SEL_0", 0, "use fuse value to config">,
        Enum<"FLEXRAM_BANK_CFG_SEL_1", 1, "use FLEXRAM_BANK_CFG to config">,
      ]>,
    ], "GPR16 General Purpose Register">,
    Register<"GPR17", 0x44, 32, [
      Field<"FLEXRAM_BANK_CFG", 0, 32, ReadWrite, "FlexRAM bank config value">,
    ], "GPR17 General Purpose Register">,
    Register<"GPR18", 0x48, 32, [
      Field<"LOCK_M7_APC_AC_R0_BOT", 0, 1, ReadWrite, "lock M7_APC_AC_R0_BOT field for changes", [
        Enum<"LOCK_M7_APC_AC_R0_BOT_0", 0, "Register field [31:1] is not locked">,
        Enum<"LOCK_M7_APC_AC_R0_BOT_1", 1, "Register field [31:1] is locked (read access only)">,
      ]>,
      Field<"M7_APC_AC_R0_BOT", 3, 29, ReadWrite, "APC end address of memory region-0">,
    ], "GPR18 General Purpose Register">,
    Register<"GPR19", 0x4c, 32, [
      Field<"LOCK_M7_APC_AC_R0_TOP", 0, 1, ReadWrite, "lock M7_APC_AC_R0_TOP field for changes", [
        Enum<"LOCK_M7_APC_AC_R0_TOP_0", 0, "Register field [31:1] is not locked">,
        Enum<"LOCK_M7_APC_AC_R0_TOP_1", 1, "Register field [31:1] is locked (read access only)">,
      ]>,
      Field<"M7_APC_AC_R0_TOP", 3, 29, ReadWrite, "APC start address of memory region-0">,
    ], "GPR19 General Purpose Register">,
    Register<"GPR20", 0x50, 32, [
      Field<"LOCK_M7_APC_AC_R1_BOT", 0, 1, ReadWrite, "lock M7_APC_AC_R1_BOT field for changes", [
        Enum<"LOCK_M7_APC_AC_R1_BOT_0", 0, "Register field [31:1] is not locked">,
        Enum<"LOCK_M7_APC_AC_R1_BOT_1", 1, "Register field [31:1] is locked (read access only)">,
      ]>,
      Field<"M7_APC_AC_R1_BOT", 3, 29, ReadWrite, "APC end address of memory region-1">,
    ], "GPR20 General Purpose Register">,
    Register<"GPR21", 0x54, 32, [
      Field<"LOCK_M7_APC_AC_R1_TOP", 0, 1, ReadWrite, "lock M7_APC_AC_R1_TOP field for changes", [
        Enum<"LOCK_M7_APC_AC_R1_TOP_0", 0, "Register field [31:1] is not locked">,
        Enum<"LOCK_M7_APC_AC_R1_TOP_1", 1, "Register field [31:1] is locked (read access only)">,
      ]>,
      Field<"M7_APC_AC_R1_TOP", 3, 29, ReadWrite, "APC start address of memory region-1">,
    ], "GPR21 General Purpose Register">,
    Register<"GPR22", 0x58, 32, [
      Field<"LOCK_M7_APC_AC_R2_BOT", 0, 1, ReadWrite, "lock M7_APC_AC_R2_BOT field for changes", [
        Enum<"LOCK_M7_APC_AC_R2_BOT_0", 0, "Register field [31:1] is not locked">,
        Enum<"LOCK_M7_APC_AC_R2_BOT_1", 1, "Register field [31:1] is locked (read access only)">,
      ]>,
      Field<"M7_APC_AC_R2_BOT", 3, 29, ReadWrite, "APC end address of memory region-2">,
    ], "GPR22 General Purpose Register">,
    Register<"GPR23", 0x5c, 32, [
      Field<"LOCK_M7_APC_AC_R2_TOP", 0, 1, ReadWrite, "lock M7_APC_AC_R2_TOP field for changes", [
        Enum<"LOCK_M7_APC_AC_R2_TOP_0", 0, "Register field [31:1] is not locked">,
        Enum<"LOCK_M7_APC_AC_R2_TOP_1", 1, "Register field [31:1] is locked (read access only)">,
      ]>,
      Field<"M7_APC_AC_R2_TOP", 3, 29, ReadWrite, "APC start address of memory region-2">,
    ], "GPR23 General Purpose Register">,
    Register<"GPR24", 0x60, 32, [
      Field<"LOCK_M7_APC_AC_R3_BOT", 0, 1, ReadWrite, "lock M7_APC_AC_R3_BOT field for changes", [
        Enum<"LOCK_M7_APC_AC_R3_BOT_0", 0, "Register field [31:1] is not locked">,
        Enum<"LOCK_M7_APC_AC_R3_BOT_1", 1, "Register field [31:1] is locked (read access only)">,
      ]>,
      Field<"M7_APC_AC_R3_BOT", 3, 29, ReadWrite, "APC end address of memory region-3">,
    ], "GPR24 General Purpose Register">,
    Register<"GPR25", 0x64, 32, [
      Field<"LOCK_M7_APC_AC_R3_TOP", 0, 1, ReadWrite, "lock M7_APC_AC_R3_TOP field for changes", [
        Enum<"LOCK_M7_APC_AC_R3_TOP_0", 0, "Register field [31:1] is not locked">,
        Enum<"LOCK_M7_APC_AC_R3_TOP_1", 1, "Register field [31:1] is locked (read access only)">,
      ]>,
      Field<"M7_APC_AC_R3_TOP", 3, 29, ReadWrite, "APC start address of memory region-3">,
    ], "GPR25 General Purpose Register">,
    Register<"GPR26", 0x68, 32, [
      Field<"GPIO_MUX1_GPIO_SEL", 0, 32, ReadWrite, "GPIO1 and GPIO6 share same IO MUX function, GPIO_MUX1 selects one GPIO function.">,
    ], "GPR26 General Purpose Register">,
    Register<"GPR27", 0x6c, 32, [
      Field<"GPIO_MUX2_GPIO_SEL", 0, 32, ReadWrite, "GPIO2 and GPIO7 share same IO MUX function, GPIO_MUX2 selects one GPIO function.">,
    ], "GPR27 General Purpose Register">,
    Register<"GPR28", 0x70, 32, [
      Field<"GPIO_MUX3_GPIO_SEL", 0, 32, ReadWrite, "GPIO3 and GPIO8 share same IO MUX function, GPIO_MUX3 selects one GPIO function.">,
    ], "GPR28 General Purpose Register">,
    Register<"GPR29", 0x74, 32, [
      Field<"GPIO_MUX4_GPIO_SEL", 0, 32, ReadWrite, "GPIO4 and GPIO9 share same IO MUX function, GPIO_MUX4 selects one GPIO function.">,
    ], "GPR29 General Purpose Register">,
    Register<"GPR30", 0x78, 32, [
      Field<"FLEXSPI_REMAP_ADDR_START", 12, 20, ReadWrite, "Start address of flexspi1 and flexspi2">,
    ], "GPR30 General Purpose Register">,
    Register<"GPR31", 0x7c, 32, [
      Field<"FLEXSPI_REMAP_ADDR_END", 12, 20, ReadWrite, "End address of flexspi1 and flexspi2">,
    ], "GPR31 General Purpose Register">,
    Register<"GPR32", 0x80, 32, [
      Field<"FLEXSPI_REMAP_ADDR_OFFSET", 12, 20, ReadWrite, "Offset address of flexspi1 and flexspi2">,
    ], "GPR32 General Purpose Register">,
    Register<"GPR33", 0x84, 32, [
      Field<"OCRAM2_TZ_EN", 0, 1, ReadWrite, "OCRAM2 TrustZone (TZ) enable.", [
        Enum<"OCRAM2_TZ_EN_0", 0, "The TrustZone feature is disabled. Entire OCRAM2 space is available for all access types (secure/non-secure/user/supervisor).">,
        Enum<"OCRAM2_TZ_EN_1", 1, "The TrustZone feature is enabled. Access to address in the range specified by [ENDADDR:STARTADDR] follows the execution mode access policy described in CSU chapter.">,
      ]>,
      Field<"OCRAM2_TZ_ADDR", 1, 7, ReadWrite, "OCRAM2 TrustZone (TZ) start address">,
      Field<"LOCK_OCRAM2_TZ_EN", 16, 1, ReadWrite, "Lock OCRAM2_TZ_EN field for changes", [
        Enum<"LOCK_OCRAM2_TZ_EN_0", 0, "Field is not locked">,
        Enum<"LOCK_OCRAM2_TZ_EN_1", 1, "Field is locked (read access only)">,
      ]>,
      Field<"LOCK_OCRAM2_TZ_ADDR", 17, 7, ReadWrite, "Lock OCRAM2_TZ_ADDR field for changes", [
        Enum<"LOCK_OCRAM2_TZ_ADDR_0", 0, "Field is not locked">,
        Enum<"LOCK_OCRAM2_TZ_ADDR_1", 1, "Field is locked (read access only)">,
      ]>,
    ], "GPR33 General Purpose Register">,
    Register<"GPR34", 0x88, 32, [
      Field<"SIP_TEST_MUX_BOOT_PIN_SEL", 0, 8, ReadWrite, "Boot Pin select in SIP_TEST_MUX">,
      Field<"SIP_TEST_MUX_QSPI_SIP_EN", 8, 1, ReadWrite, "Enable SIP_TEST_MUX", [
        Enum<"SIP_TEST_MUX_QSPI_SIP_EN_0", 0, "SIP_TEST_MUX is disabled">,
        Enum<"SIP_TEST_MUX_QSPI_SIP_EN_1", 1, "SIP_TEST_MUX is enabled">,
      ]>,
    ], "GPR34 General Purpose Register">,
  ];
}

class IOMUXC_GPRInstance<string Name, int Base> : PeripheralInstance<Name, Base, IOMUXC_GPRPeripheral>;
def IOMUXC_GPR : IOMUXC_GPRInstance<"IOMUXC_GPR", 0x400ac000>;

#endif // _PERIPHERALS_IOMUXC_GPR_TD
