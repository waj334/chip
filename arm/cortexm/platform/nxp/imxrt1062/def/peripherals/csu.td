#ifndef _PERIPHERALS_CSU_TD
#define _PERIPHERALS_CSU_TD

include "base.td"

def CSUPeripheral : PeripheralType<"CSU", "CSU registers"> {
  let accessWidth = 32;
  let registers = [
    RepeatingRegister<"CSL", 32, 0x0, 32, [
      Field<"SUR_S2", 0, 1, ReadWrite, "Secure user read access control for the second slave", [
        Enum<"SUR_S2_0", 0, "The secure user read access is disabled for the second slave.">,
        Enum<"SUR_S2_1", 1, "The secure user read access is enabled for the second slave.">,
      ]>,
      Field<"SSR_S2", 1, 1, ReadWrite, "Secure supervisor read access control for the second slave", [
        Enum<"SSR_S2_0", 0, "The secure supervisor read access is disabled for the second slave.">,
        Enum<"SSR_S2_1", 1, "The secure supervisor read access is enabled for the second slave.">,
      ]>,
      Field<"NUR_S2", 2, 1, ReadWrite, "Non-secure user read access control for the second slave", [
        Enum<"NUR_S2_0", 0, "The non-secure user read access is disabled for the second slave.">,
        Enum<"NUR_S2_1", 1, "The non-secure user read access is enabled for the second slave.">,
      ]>,
      Field<"NSR_S2", 3, 1, ReadWrite, "Non-secure supervisor read access control for the second slave", [
        Enum<"NSR_S2_0", 0, "The non-secure supervisor read access is disabled for the second slave.">,
        Enum<"NSR_S2_1", 1, "The non-secure supervisor read access is enabled for the second slave.">,
      ]>,
      Field<"SUW_S2", 4, 1, ReadWrite, "Secure user write access control for the second slave", [
        Enum<"SUW_S2_0", 0, "The secure user write access is disabled for the second slave.">,
        Enum<"SUW_S2_1", 1, "The secure user write access is enabled for the second slave.">,
      ]>,
      Field<"SSW_S2", 5, 1, ReadWrite, "Secure supervisor write access control for the second slave", [
        Enum<"SSW_S2_0", 0, "The secure supervisor write access is disabled for the second slave.">,
        Enum<"SSW_S2_1", 1, "The secure supervisor write access is enabled for the second slave.">,
      ]>,
      Field<"NUW_S2", 6, 1, ReadWrite, "Non-secure user write access control for the second slave", [
        Enum<"NUW_S2_0", 0, "The non-secure user write access is disabled for the second slave.">,
        Enum<"NUW_S2_1", 1, "The non-secure user write access is enabled for the second slave.">,
      ]>,
      Field<"NSW_S2", 7, 1, ReadWrite, "Non-secure supervisor write access control for the second slave", [
        Enum<"NSW_S2_0", 0, "The non-secure supervisor write access is disabled for the second slave.">,
        Enum<"NSW_S2_1", 1, "The non-secure supervisor write access is enabled for the second slave.">,
      ]>,
      Field<"LOCK_S2", 8, 1, ReadWrite, "The lock bit corresponding to the second slave. It is written by the secure software.", [
        Enum<"LOCK_S2_0", 0, "Not locked. Bits 7-0 can be written by the software.">,
        Enum<"LOCK_S2_1", 1, "Bits 7-0 are locked and cannot be written by the software">,
      ]>,
      Field<"SUR_S1", 16, 1, ReadWrite, "Secure user read access control for the first slave", [
        Enum<"SUR_S1_0", 0, "The secure user read access is disabled for the first slave.">,
        Enum<"SUR_S1_1", 1, "The secure user read access is enabled for the first slave.">,
      ]>,
      Field<"SSR_S1", 17, 1, ReadWrite, "Secure supervisor read access control for the first slave", [
        Enum<"SSR_S1_0", 0, "The secure supervisor read access is disabled for the first slave.">,
        Enum<"SSR_S1_1", 1, "The secure supervisor read access is enabled for the first slave.">,
      ]>,
      Field<"NUR_S1", 18, 1, ReadWrite, "Non-secure user read access control for the first slave", [
        Enum<"NUR_S1_0", 0, "The non-secure user read access is disabled for the first slave.">,
        Enum<"NUR_S1_1", 1, "The non-secure user read access is enabled for the first slave.">,
      ]>,
      Field<"NSR_S1", 19, 1, ReadWrite, "Non-secure supervisor read access control for the first slave", [
        Enum<"NSR_S1_0", 0, "The non-secure supervisor read access is disabled for the first slave.">,
        Enum<"NSR_S1_1", 1, "The non-secure supervisor read access is enabled for the first slave.">,
      ]>,
      Field<"SUW_S1", 20, 1, ReadWrite, "Secure user write access control for the first slave", [
        Enum<"SUW_S1_0", 0, "The secure user write access is disabled for the first slave.">,
        Enum<"SUW_S1_1", 1, "The secure user write access is enabled for the first slave.">,
      ]>,
      Field<"SSW_S1", 21, 1, ReadWrite, "Secure supervisor write access control for the first slave", [
        Enum<"SSW_S1_0", 0, "The secure supervisor write access is disabled for the first slave.">,
        Enum<"SSW_S1_1", 1, "The secure supervisor write access is enabled for the first slave.">,
      ]>,
      Field<"NUW_S1", 22, 1, ReadWrite, "Non-secure user write access control for the first slave", [
        Enum<"NUW_S1_0", 0, "The non-secure user write access is disabled for the first slave.">,
        Enum<"NUW_S1_1", 1, "The non-secure user write access is enabled for the first slave.">,
      ]>,
      Field<"NSW_S1", 23, 1, ReadWrite, "Non-secure supervisor write access control for the first slave", [
        Enum<"NSW_S1_0", 0, "The non-secure supervisor write access is disabled for the first slave.">,
        Enum<"NSW_S1_1", 1, "The non-secure supervisor write access is enabled for the first slave">,
      ]>,
      Field<"LOCK_S1", 24, 1, ReadWrite, "The lock bit corresponding to the first slave. It is written by the secure software.", [
        Enum<"LOCK_S1_0", 0, "Not locked. The bits 16-23 can be written by the software.">,
        Enum<"LOCK_S1_1", 1, "The bits 16-23 are locked and can't be written by the software.">,
      ]>,
    ], "Config security level register">,
    Register<"HP0", 0x200, 32, [
      Field<"HP_DMA", 2, 1, ReadWrite, "Determines whether the register value of the corresponding HP field is passed as the hprot[1] of the eDMA", [
        Enum<"HP_DMA_0", 0, "The hprot1 input signal value is routed to the csu_hprot1 output for the corresponding master.">,
        Enum<"HP_DMA_1", 1, "The HP register bit is routed to the csu_hprot1 output for the corresponding master.">,
      ]>,
      Field<"L_DMA", 3, 1, ReadWrite, "Lock bit set by the TZ software for the eDMA", [
        Enum<"L_DMA_0", 0, "No lock-the adjacent (next lower) bit can be written by the software.">,
        Enum<"L_DMA_1", 1, "Lock-the adjacent (next lower) bit can't be written by the software.">,
      ]>,
      Field<"HP_LCDIF", 4, 1, ReadWrite, "Determines whether the register value of the corresponding HP field is passed as the hprot[1] of the LCDIF", [
        Enum<"HP_LCDIF_0", 0, "The hprot1 input signal value is routed to the csu_hprot1 output for the corresponding master.">,
        Enum<"HP_LCDIF_1", 1, "The HP register bit is routed to the csu_hprot1 output for the corresponding master.">,
      ]>,
      Field<"L_LCDIF", 5, 1, ReadWrite, "Lock bit set by the TZ software for the LCDIF", [
        Enum<"L_LCDIF_0", 0, "No lock-the adjacent (next lower) bit can be written by the software.">,
        Enum<"L_LCDIF_1", 1, "Lock-the adjacent (next lower) bit can't be written by the software.">,
      ]>,
      Field<"HP_CSI", 6, 1, ReadWrite, "Determines whether the register value of the corresponding HP field is passed as the hprot[1] of the CSI", [
        Enum<"HP_CSI_0", 0, "The hprot1 input signal value is routed to the csu_hprot1 output for the corresponding master.">,
        Enum<"HP_CSI_1", 1, "The HP register bit is routed to the csu_hprot1 output for the corresponding master.">,
      ]>,
      Field<"L_CSI", 7, 1, ReadWrite, "Lock bit set by the TZ software for the CSI", [
        Enum<"L_CSI_0", 0, "No lock-the adjacent (next lower) bit can be written by the software.">,
        Enum<"L_CSI_1", 1, "Lock-the adjacent (next lower) bit can't be written by the software.">,
      ]>,
      Field<"HP_PXP", 8, 1, ReadWrite, "Determines whether the register value of the corresponding HP field is passed as the hprot[1] of the PXP", [
        Enum<"HP_PXP_0", 0, "The hprot1 input signal value is routed to the csu_hprot1 output for the corresponding master.">,
        Enum<"HP_PXP_1", 1, "The HP register bit is routed to the csu_hprot1 output for the corresponding master.">,
      ]>,
      Field<"L_PXP", 9, 1, ReadWrite, "Lock bit set by the TZ software for the PXP", [
        Enum<"L_PXP_0", 0, "No lock-the adjacent (next lower) bit can be written by the software.">,
        Enum<"L_PXP_1", 1, "Lock-the adjacent (next lower) bit can't be written by the software.">,
      ]>,
      Field<"HP_DCP", 10, 1, ReadWrite, "Determines whether the register value of the corresponding HP field is passed as the hprot[1] of the DCP", [
        Enum<"HP_DCP_0", 0, "The hprot1 input signal value is routed to the csu_hprot1 output for the corresponding master.">,
        Enum<"HP_DCP_1", 1, "The HP register bit is routed to the csu_hprot1 output for the corresponding master.">,
      ]>,
      Field<"L_DCP", 11, 1, ReadWrite, "Lock bit set by the TZ software for the DCP", [
        Enum<"L_DCP_0", 0, "No lock-the adjacent (next lower) bit can be written by the software.">,
        Enum<"L_DCP_1", 1, "Lock-the adjacent (next lower) bit cannot be written by the software.">,
      ]>,
      Field<"HP_ENET", 14, 1, ReadWrite, "Determines whether the register value of the corresponding HP field is passed as the hprot[1] of the ENET", [
        Enum<"HP_ENET_0", 0, "The hprot1 input signal value is routed to the csu_hprot1 output for the corresponding master.">,
        Enum<"HP_ENET_1", 1, "The HP register bit is routed to the csu_hprot1 output for the corresponding master.">,
      ]>,
      Field<"L_ENET", 15, 1, ReadWrite, "Lock bit set by the TZ software for the ENET", [
        Enum<"L_ENET_0", 0, "No lock-the adjacent (next lower) bit can be written by the software.">,
        Enum<"L_ENET_1", 1, "Lock-the adjacent (next lower) bit can't be written by the software.">,
      ]>,
      Field<"HP_USDHC1", 16, 1, ReadWrite, "Determines whether the register value of the corresponding HP field is passed as the hprot[1] of the USDHC1", [
        Enum<"HP_USDHC1_0", 0, "The hprot1 input signal value is routed to the csu_hprot1 output for the corresponding master.">,
        Enum<"HP_USDHC1_1", 1, "The HP register bit is routed to the csu_hprot1 output for the corresponding master.">,
      ]>,
      Field<"L_USDHC1", 17, 1, ReadWrite, "Lock bit set by the TZ software for the USDHC1", [
        Enum<"L_USDHC1_0", 0, "No lock-the adjacent (next lower) bit can be written by the software.">,
        Enum<"L_USDHC1_1", 1, "Lock-the adjacent (next lower) bit can't be written by the software.">,
      ]>,
      Field<"HP_USDHC2", 18, 1, ReadWrite, "Determines whether the register value of the corresponding HP field is passed as the hprot[1] of the USDHC2", [
        Enum<"HP_USDHC2_0", 0, "The hprot1 input signal value is routed to the csu_hprot1 output for the corresponding master.">,
        Enum<"HP_USDHC2_1", 1, "The HP register bit is routed to the csu_hprot1 output for the corresponding master.">,
      ]>,
      Field<"L_USDHC2", 19, 1, ReadWrite, "Lock bit set by the TZ software for the USDHC2", [
        Enum<"L_USDHC2_0", 0, "No lock-the adjacent (next lower) bit can be written by the software.">,
        Enum<"L_USDHC2_1", 1, "Lock-the adjacent (next lower) bit can't be written by the software.">,
      ]>,
      Field<"HP_TPSMP", 20, 1, ReadWrite, "Determines whether the register value of the corresponding HP field is passed as the hprot[1] of the TPSMP", [
        Enum<"HP_TPSMP_0", 0, "The hprot1 input signal value is routed to the csu_hprot1 output for the corresponding master.">,
        Enum<"HP_TPSMP_1", 1, "The HP register bit is routed to the csu_hprot1 output for the corresponding master.">,
      ]>,
      Field<"L_TPSMP", 21, 1, ReadWrite, "Lock bit set by the TZ software for the TPSMP", [
        Enum<"L_TPSMP_0", 0, "No lock-the adjacent (next lower) bit can be written by the software.">,
        Enum<"L_TPSMP_1", 1, "Lock-the adjacent (next lower) bit can't be written by the software.">,
      ]>,
      Field<"HP_USB", 22, 1, ReadWrite, "Determines whether the register value of the corresponding HP field is passed as the hprot[1] of the USB", [
        Enum<"HP_USB_0", 0, "The hprot1 input signal value is routed to the csu_hprot1 output for the corresponding master.">,
        Enum<"HP_USB_1", 1, "The HP register bit is routed to the csu_hprot1 output for the corresponding master.">,
      ]>,
      Field<"L_USB", 23, 1, ReadWrite, "Lock bit set by the TZ software for the USB", [
        Enum<"L_USB_0", 0, "No lock-the adjacent (next lower) bit can be written by the software.">,
        Enum<"L_USB_1", 1, "Lock-the adjacent (next lower) bit can't be written by the software.">,
      ]>,
    ], "HP0 register">,
    Register<"SA", 0x218, 32, [
      Field<"NSA_DMA", 2, 1, ReadWrite, "Non-secure access policy indicator bit", [
        Enum<"NSA_DMA_0", 0, "Secure access for the corresponding type-1 master">,
        Enum<"NSA_DMA_1", 1, "Non-secure access for the corresponding type-1 master">,
      ]>,
      Field<"L_DMA", 3, 1, ReadWrite, "Lock bit set by the TZ software for the eDMA", [
        Enum<"L_DMA_0", 0, "No lock-the adjacent (next lower) bit can be written by the software.">,
        Enum<"L_DMA_1", 1, "Lock-the adjacent (next lower) bit can't be written by the software.">,
      ]>,
      Field<"NSA_LCDIF", 4, 1, ReadWrite, "Non-secure access policy indicator bit", [
        Enum<"NSA_LCDIF_0", 0, "Secure access for the corresponding type-1 master">,
        Enum<"NSA_LCDIF_1", 1, "Non-secure access for the corresponding type-1 master">,
      ]>,
      Field<"L_LCDIF", 5, 1, ReadWrite, "Lock bit set by the TZ software for the LCDIF", [
        Enum<"L_LCDIF_0", 0, "No lock-the adjacent (next lower) bit can be written by the software.">,
        Enum<"L_LCDIF_1", 1, "Lock-the adjacent (next lower) bit can't be written by the software.">,
      ]>,
      Field<"NSA_CSI", 6, 1, ReadWrite, "Non-secure access policy indicator bit", [
        Enum<"NSA_CSI_0", 0, "Secure access for the corresponding type-1 master">,
        Enum<"NSA_CSI_1", 1, "Non-secure access for the corresponding type-1 master">,
      ]>,
      Field<"L_CSI", 7, 1, ReadWrite, "Lock bit set by the TZ software for the CSI", [
        Enum<"L_CSI_0", 0, "No lock-the adjacent (next lower) bit can be written by the software.">,
        Enum<"L_CSI_1", 1, "Lock-the adjacent (next lower) bit can't be written by the software.">,
      ]>,
      Field<"NSA_PXP", 8, 1, ReadWrite, "Non-Secure Access Policy indicator bit", [
        Enum<"NSA_PXP_0", 0, "Secure access for the corresponding type-1 master">,
        Enum<"NSA_PXP_1", 1, "Non-secure access for the corresponding type-1 master">,
      ]>,
      Field<"L_PXP", 9, 1, ReadWrite, "Lock bit set by the TZ software for the PXP", [
        Enum<"L_PXP_0", 0, "No lock-the adjacent (next lower) bit can be written by the software.">,
        Enum<"L_PXP_1", 1, "Lock-the adjacent (next lower) bit can't be written by the software.">,
      ]>,
      Field<"NSA_DCP", 10, 1, ReadWrite, "Non-secure access policy indicator bit", [
        Enum<"NSA_DCP_0", 0, "Secure access for the corresponding type-1 master">,
        Enum<"NSA_DCP_1", 1, "Non-secure access for the corresponding type-1 master">,
      ]>,
      Field<"L_DCP", 11, 1, ReadWrite, "Lock bit set by the TZ software for the DCP", [
        Enum<"L_DCP_0", 0, "No lock-the adjacent (next lower) bit can be written by the software.">,
        Enum<"L_DCP_1", 1, "Lock-the adjacent (next lower) bit can't be written by the software.">,
      ]>,
      Field<"NSA_ENET", 14, 1, ReadWrite, "Non-secure access policy indicator bit", [
        Enum<"NSA_ENET_0", 0, "Secure access for the corresponding type-1 master">,
        Enum<"NSA_ENET_1", 1, "Non-secure access for the corresponding type-1 master">,
      ]>,
      Field<"L_ENET", 15, 1, ReadWrite, "Lock bit set by the TZ software for the ENET1 and ENET2", [
        Enum<"L_ENET_0", 0, "No lock-the adjacent (next lower) bit can be written by the software.">,
        Enum<"L_ENET_1", 1, "Lock-the adjacent (next lower) bit can't be written by the software.">,
      ]>,
      Field<"NSA_USDHC1", 16, 1, ReadWrite, "Non-secure access policy indicator bit", [
        Enum<"NSA_USDHC1_0", 0, "Secure access for the corresponding type-1 master">,
        Enum<"NSA_USDHC1_1", 1, "Non-secure access for the corresponding type-1 master">,
      ]>,
      Field<"L_USDHC1", 17, 1, ReadWrite, "Lock bit set by the TZ software for the USDHC1", [
        Enum<"L_USDHC1_0", 0, "No lock-the adjacent (next lower) bit can be written by the software.">,
        Enum<"L_USDHC1_1", 1, "Lock-the adjacent (next lower) bit can't be written by the software.">,
      ]>,
      Field<"NSA_USDHC2", 18, 1, ReadWrite, "Non-secure access policy indicator bit", [
        Enum<"NSA_USDHC2_0", 0, "Secure access for the corresponding type-1 master">,
        Enum<"NSA_USDHC2_1", 1, "Non-secure access for the corresponding type-1 master">,
      ]>,
      Field<"L_USDHC2", 19, 1, ReadWrite, "Lock bit set by the TZ software for the USDHC2", [
        Enum<"L_USDHC2_0", 0, "No lock-the adjacent (next lower) bit can be written by the software.">,
        Enum<"L_USDHC2_1", 1, "Lock-the adjacent (next lower) bit can't be written by the software.">,
      ]>,
      Field<"NSA_TPSMP", 20, 1, ReadWrite, "Non-secure access policy indicator bit", [
        Enum<"NSA_TPSMP_0", 0, "Secure access for the corresponding type-1 master">,
        Enum<"NSA_TPSMP_1", 1, "Non-secure access for the corresponding type-1 master">,
      ]>,
      Field<"L_TPSMP", 21, 1, ReadWrite, "Lock bit set by the TZ software for the TPSMP", [
        Enum<"L_TPSMP_0", 0, "No lock-the adjacent (next lower) bit can be written by the software.">,
        Enum<"L_TPSMP_1", 1, "Lock-the adjacent (next lower) bit can't be written by the software.">,
      ]>,
      Field<"NSA_USB", 22, 1, ReadWrite, "Non-secure access policy indicator bit", [
        Enum<"NSA_USB_0", 0, "Secure access for the corresponding type-1 master">,
        Enum<"NSA_USB_1", 1, "Non-secure access for the corresponding type-1 master">,
      ]>,
      Field<"L_USB", 23, 1, ReadWrite, "Lock bit set by the TZ software for the USB", [
        Enum<"L_USB_0", 0, "No lock-the adjacent (next lower) bit can be written by the software.">,
        Enum<"L_USB_1", 1, "Lock-the adjacent (next lower) bit can't be written by the software.">,
      ]>,
    ], "Secure access register">,
    Register<"HPCONTROL0", 0x358, 32, [
      Field<"HPC_DMA", 2, 1, ReadWrite, "Indicates the privilege/user mode for the eDMA", [
        Enum<"HPC_DMA_0", 0, "User mode for the corresponding master">,
        Enum<"HPC_DMA_1", 1, "Supervisor mode for the corresponding master">,
      ]>,
      Field<"L_DMA", 3, 1, ReadWrite, "Lock bit set by the TZ software for the eDMA", [
        Enum<"L_DMA_0", 0, "No lock-the adjacent (next lower) bit can be written by the software.">,
        Enum<"L_DMA_1", 1, "Lock-the adjacent (next lower) bit can't be written by the software.">,
      ]>,
      Field<"HPC_LCDIF", 4, 1, ReadWrite, "Indicates the privilege/user mode for the LCDIF", [
        Enum<"HPC_LCDIF_0", 0, "User mode for the corresponding master">,
        Enum<"HPC_LCDIF_1", 1, "Supervisor mode for the corresponding master">,
      ]>,
      Field<"L_LCDIF", 5, 1, ReadWrite, "Lock bit set by the TZ software for the LCDIF", [
        Enum<"L_LCDIF_0", 0, "No lock-the adjacent (next lower) bit can be written by the software.">,
        Enum<"L_LCDIF_1", 1, "Lock-the adjacent (next lower) bit can't be written by the software.">,
      ]>,
      Field<"HPC_CSI", 6, 1, ReadWrite, "Indicates the privilege/user mode for the CSI", [
        Enum<"HPC_CSI_0", 0, "User mode for the corresponding master">,
        Enum<"HPC_CSI_1", 1, "Supervisor mode for the corresponding master">,
      ]>,
      Field<"L_CSI", 7, 1, ReadWrite, "Lock bit set by the TZ software for the CSI", [
        Enum<"L_CSI_0", 0, "No lock-the adjacent (next lower) bit can be written by the software.">,
        Enum<"L_CSI_1", 1, "Lock-the adjacent (next lower) bit can't be written by the software.">,
      ]>,
      Field<"HPC_PXP", 8, 1, ReadWrite, "Indicates the privilege/user mode for the PXP", [
        Enum<"HPC_PXP_0", 0, "User mode for the corresponding master">,
        Enum<"HPC_PXP_1", 1, "Supervisor mode for the corresponding master">,
      ]>,
      Field<"L_PXP", 9, 1, ReadWrite, "Lock bit set by the TZ software for the PXP", [
        Enum<"L_PXP_0", 0, "No lock-the adjacent (next lower) bit can be written by the software.">,
        Enum<"L_PXP_1", 1, "Lock-the adjacent (next lower) bit can't be written by the software.">,
      ]>,
      Field<"HPC_DCP", 10, 1, ReadWrite, "Indicates the privilege/user mode for the DCP", [
        Enum<"HPC_DCP_0", 0, "User mode for the corresponding master">,
        Enum<"HPC_DCP_1", 1, "Supervisor mode for the corresponding master">,
      ]>,
      Field<"L_DCP", 11, 1, ReadWrite, "Lock bit set by the TZ software for the DCP", [
        Enum<"L_DCP_0", 0, "No lock-the adjacent (next lower) bit can be written by the software.">,
        Enum<"L_DCP_1", 1, "Lock-the adjacent (next lower) bit can't be written by the software.">,
      ]>,
      Field<"HPC_ENET", 14, 1, ReadWrite, "Indicates the privilege/user mode for the ENET", [
        Enum<"HPC_ENET_0", 0, "User mode for the corresponding master">,
        Enum<"HPC_ENET_1", 1, "Supervisor mode for the corresponding master">,
      ]>,
      Field<"L_ENET", 15, 1, ReadWrite, "Lock bit set by the TZ software for the ENET", [
        Enum<"L_ENET_0", 0, "No lock-the adjacent (next lower) bit can be written by the software.">,
        Enum<"L_ENET_1", 1, "Lock-the adjacent (next lower) bit can't be written by the software.">,
      ]>,
      Field<"HPC_USDHC1", 16, 1, ReadWrite, "Indicates the privilege/user mode for the USDHC1", [
        Enum<"HPC_USDHC1_0", 0, "User mode for the corresponding master">,
        Enum<"HPC_USDHC1_1", 1, "Supervisor mode for the corresponding master">,
      ]>,
      Field<"L_USDHC1", 17, 1, ReadWrite, "Lock bit set by the TZ software for the USDHC1", [
        Enum<"L_USDHC1_0", 0, "No lock-the adjacent (next lower) bit can be written by the software.">,
        Enum<"L_USDHC1_1", 1, "Lock-the adjacent (next lower) bit can't be written by the software.">,
      ]>,
      Field<"HPC_USDHC2", 18, 1, ReadWrite, "Indicates the privilege/user mode for the USDHC2", [
        Enum<"HPC_USDHC2_0", 0, "User mode for the corresponding master">,
        Enum<"HPC_USDHC2_1", 1, "Supervisor mode for the corresponding master">,
      ]>,
      Field<"L_USDHC2", 19, 1, ReadWrite, "Lock bit set by the TZ software for the USDHC2.", [
        Enum<"L_USDHC2_0", 0, "No lock-the adjacent (next lower) bit can be written by the software.">,
        Enum<"L_USDHC2_1", 1, "Lock-the adjacent (next lower) bit can't be written by the software.">,
      ]>,
      Field<"HPC_TPSMP", 20, 1, ReadWrite, "Indicates the privilege/user mode for the TPSMP", [
        Enum<"HPC_TPSMP_0", 0, "User mode for the corresponding master">,
        Enum<"HPC_TPSMP_1", 1, "Supervisor mode for the corresponding master">,
      ]>,
      Field<"L_TPSMP", 21, 1, ReadWrite, "Lock bit set by the TZ software for the TPSMP.", [
        Enum<"L_TPSMP_0", 0, "No lock-the adjacent (next lower) bit can be written by the software.">,
        Enum<"L_TPSMP_1", 1, "Lock-the adjacent (next lower) bit can't be written by the software.">,
      ]>,
      Field<"HPC_USB", 22, 1, ReadWrite, "Indicates the privilege/user mode for the USB", [
        Enum<"HPC_USB_0", 0, "User mode for the corresponding master">,
        Enum<"HPC_USB_1", 1, "Supervisor mode for the corresponding master">,
      ]>,
      Field<"L_USB", 23, 1, ReadWrite, "Lock bit set by the TZ software for the USB.", [
        Enum<"L_USB_0", 0, "No lock-the adjacent (next lower) bit can be written by the software.">,
        Enum<"L_USB_1", 1, "Lock-the adjacent (next lower) bit can't be written by the software.">,
      ]>,
    ], "HPCONTROL0 register">,
  ];
}

class CSUInstance<string Name, int Base> : PeripheralInstance<Name, Base, CSUPeripheral>;
def CSU : CSUInstance<"CSU", 0x400dc000>;

#endif // _PERIPHERALS_CSU_TD
