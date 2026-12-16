#ifndef _PERIPHERALS_SNVS_TD
#define _PERIPHERALS_SNVS_TD

include "base.td"

def SNVSPeripheral : PeripheralType<"SNVS", "SNVS"> {
  let accessWidth = 32;
  let registers = [
    Register<"HPLR", 0x0, 32, [
      Field<"ZMK_WSL", 0, 1, ReadWrite, "Zeroizable Master Key Write Soft Lock When set, prevents any writes (software and hardware) to the ZMK registers and the ZMK_HWP, ZMK_VAL, and ZMK_ECC_EN fields of the LPMKCR", [
        Enum<"ZMK_WSL_0", 0, "Write access is allowed">,
        Enum<"ZMK_WSL_1", 1, "Write access is not allowed">,
      ]>,
      Field<"ZMK_RSL", 1, 1, ReadWrite, "Zeroizable Master Key Read Soft Lock When set, prevents any software reads to the ZMK Registers and ZMK_ECC_VALUE field of the LPMKCR", [
        Enum<"ZMK_RSL_0", 0, "Read access is allowed (only in software Programming mode)">,
        Enum<"ZMK_RSL_1", 1, "Read access is not allowed">,
      ]>,
      Field<"SRTC_SL", 2, 1, ReadWrite, "Secure Real Time Counter Soft Lock When set, prevents any writes to the SRTC Registers, SRTC_ENV, and SRTC_INV_EN bits", [
        Enum<"SRTC_SL_0", 0, "Write access is allowed">,
        Enum<"SRTC_SL_1", 1, "Write access is not allowed">,
      ]>,
      Field<"LPCALB_SL", 3, 1, ReadWrite, "LP Calibration Soft Lock When set, prevents any writes to the LP Calibration Value (LPCALB_VAL) and LP Calibration Enable (LPCALB_EN)", [
        Enum<"LPCALB_SL_0", 0, "Write access is allowed">,
        Enum<"LPCALB_SL_1", 1, "Write access is not allowed">,
      ]>,
      Field<"MC_SL", 4, 1, ReadWrite, "Monotonic Counter Soft Lock When set, prevents any writes (increments) to the MC Registers and MC_ENV bit", [
        Enum<"MC_SL_0", 0, "Write access (increment) is allowed">,
        Enum<"MC_SL_1", 1, "Write access (increment) is not allowed">,
      ]>,
      Field<"GPR_SL", 5, 1, ReadWrite, "General Purpose Register Soft Lock When set, prevents any writes to the GPR", [
        Enum<"GPR_SL_0", 0, "Write access is allowed">,
        Enum<"GPR_SL_1", 1, "Write access is not allowed">,
      ]>,
      Field<"LPSVCR_SL", 6, 1, ReadWrite, "LP Security Violation Control Register Soft Lock When set, prevents any writes to the LPSVCR", [
        Enum<"LPSVCR_SL_0", 0, "Write access is allowed">,
        Enum<"LPSVCR_SL_1", 1, "Write access is not allowed">,
      ]>,
      Field<"LPTDCR_SL", 8, 1, ReadWrite, "LP Tamper Detectors Configuration Register Soft Lock When set, prevents any writes to the LPTDCR", [
        Enum<"LPTDCR_SL_0", 0, "Write access is allowed">,
        Enum<"LPTDCR_SL_1", 1, "Write access is not allowed">,
      ]>,
      Field<"MKS_SL", 9, 1, ReadWrite, "Master Key Select Soft Lock When set, prevents any writes to the MASTER_KEY_SEL field of the LPMKCR", [
        Enum<"MKS_SL_0", 0, "Write access is allowed">,
        Enum<"MKS_SL_1", 1, "Write access is not allowed">,
      ]>,
      Field<"HPSVCR_L", 16, 1, ReadWrite, "HP Security Violation Control Register Lock When set, prevents any writes to the HPSVCR", [
        Enum<"HPSVCR_L_0", 0, "Write access is allowed">,
        Enum<"HPSVCR_L_1", 1, "Write access is not allowed">,
      ]>,
      Field<"HPSICR_L", 17, 1, ReadWrite, "HP Security Interrupt Control Register Lock When set, prevents any writes to the HPSICR", [
        Enum<"HPSICR_L_0", 0, "Write access is allowed">,
        Enum<"HPSICR_L_1", 1, "Write access is not allowed">,
      ]>,
      Field<"HAC_L", 18, 1, ReadWrite, "High Assurance Counter Lock When set, prevents any writes to HPHACIVR, HPHACR, and HAC_EN bit of HPCOMR", [
        Enum<"HAC_L_0", 0, "Write access is allowed">,
        Enum<"HAC_L_1", 1, "Write access is not allowed">,
      ]>,
    ], "SNVS_HP Lock Register">,
    Register<"HPCOMR", 0x4, 32, [
      Field<"SSM_ST", 0, 1, Write, "SSM State Transition Transition state of the system security monitor">,
      Field<"SSM_ST_DIS", 1, 1, ReadWrite, "SSM Secure to Trusted State Transition Disable When set, disables the SSM transition from secure to trusted state", [
        Enum<"SSM_ST_DIS_0", 0, "Secure to Trusted State transition is enabled">,
        Enum<"SSM_ST_DIS_1", 1, "Secure to Trusted State transition is disabled">,
      ]>,
      Field<"SSM_SFNS_DIS", 2, 1, ReadWrite, "SSM Soft Fail to Non-Secure State Transition Disable When set, it disables the SSM transition from soft fail to non-secure state", [
        Enum<"SSM_SFNS_DIS_0", 0, "Soft Fail to Non-Secure State transition is enabled">,
        Enum<"SSM_SFNS_DIS_1", 1, "Soft Fail to Non-Secure State transition is disabled">,
      ]>,
      Field<"LP_SWR", 4, 1, Write, "LP Software Reset When set to 1, most registers in the SNVS_LP section are reset, but the following registers are not reset by an LP software reset: Secure Real Time Counter Time Alarm Register This bit cannot be set when the LP_SWR_DIS bit is set", [
        Enum<"LP_SWR_0", 0, "No Action">,
        Enum<"LP_SWR_1", 1, "Reset LP section">,
      ]>,
      Field<"LP_SWR_DIS", 5, 1, ReadWrite, "LP Software Reset Disable When set, disables the LP software reset", [
        Enum<"LP_SWR_DIS_0", 0, "LP software reset is enabled">,
        Enum<"LP_SWR_DIS_1", 1, "LP software reset is disabled">,
      ]>,
      Field<"SW_SV", 8, 1, ReadWrite, "Software Security Violation When set, the system security monitor treats this bit as a non-fatal security violation">,
      Field<"SW_FSV", 9, 1, ReadWrite, "Software Fatal Security Violation When set, the system security monitor treats this bit as a fatal security violation">,
      Field<"SW_LPSV", 10, 1, ReadWrite, "LP Software Security Violation When set, SNVS_LP treats this bit as a security violation">,
      Field<"PROG_ZMK", 12, 1, Write, "Program Zeroizable Master Key This bit activates ZMK hardware programming mechanism", [
        Enum<"PROG_ZMK_0", 0, "No Action">,
        Enum<"PROG_ZMK_1", 1, "Activate hardware key programming mechanism">,
      ]>,
      Field<"MKS_EN", 13, 1, ReadWrite, "Master Key Select Enable When not set, the one time programmable (OTP) master key is selected by default", [
        Enum<"MKS_EN_0", 0, "OTP master key is selected as an SNVS master key">,
        Enum<"MKS_EN_1", 1, "SNVS master key is selected according to the setting of the MASTER_KEY_SEL field of LPMKCR">,
      ]>,
      Field<"HAC_EN", 16, 1, ReadWrite, "High Assurance Counter Enable This bit controls the SSM transition from the soft fail to the hard fail state", [
        Enum<"HAC_EN_0", 0, "High Assurance Counter is disabled">,
        Enum<"HAC_EN_1", 1, "High Assurance Counter is enabled">,
      ]>,
      Field<"HAC_LOAD", 17, 1, Write, "High Assurance Counter Load When set, it loads the High Assurance Counter Register with the value of the High Assurance Counter Load Register", [
        Enum<"HAC_LOAD_0", 0, "No Action">,
        Enum<"HAC_LOAD_1", 1, "Load the HAC">,
      ]>,
      Field<"HAC_CLEAR", 18, 1, Write, "High Assurance Counter Clear When set, it clears the High Assurance Counter Register", [
        Enum<"HAC_CLEAR_0", 0, "No Action">,
        Enum<"HAC_CLEAR_1", 1, "Clear the HAC">,
      ]>,
      Field<"HAC_STOP", 19, 1, ReadWrite, "High Assurance Counter Stop This bit can be set only when SSM is in soft fail state">,
      Field<"NPSWA_EN", 31, 1, ReadWrite, "Non-Privileged Software Access Enable When set, allows non-privileged software to access all SNVS registers, including those that are privileged software read/write access only">,
    ], "SNVS_HP Command Register">,
    Register<"HPCR", 0x8, 32, [
      Field<"RTC_EN", 0, 1, ReadWrite, "HP Real Time Counter Enable", [
        Enum<"RTC_EN_0", 0, "RTC is disabled">,
        Enum<"RTC_EN_1", 1, "RTC is enabled">,
      ]>,
      Field<"HPTA_EN", 1, 1, ReadWrite, "HP Time Alarm Enable When set, the time alarm interrupt is generated if the value in the HP Time Alarm Registers is equal to the value of the HP Real Time Counter", [
        Enum<"HPTA_EN_0", 0, "HP Time Alarm Interrupt is disabled">,
        Enum<"HPTA_EN_1", 1, "HP Time Alarm Interrupt is enabled">,
      ]>,
      Field<"DIS_PI", 2, 1, ReadWrite, "Disable periodic interrupt in the functional interrupt", [
        Enum<"DIS_PI_0", 0, "Periodic interrupt will trigger a functional interrupt">,
        Enum<"DIS_PI_1", 1, "Disable periodic interrupt in the function interrupt">,
      ]>,
      Field<"PI_EN", 3, 1, ReadWrite, "HP Periodic Interrupt Enable The periodic interrupt can be generated only if the HP Real Time Counter is enabled", [
        Enum<"PI_EN_0", 0, "HP Periodic Interrupt is disabled">,
        Enum<"PI_EN_1", 1, "HP Periodic Interrupt is enabled">,
      ]>,
      Field<"PI_FREQ", 4, 4, ReadWrite, "Periodic Interrupt Frequency Defines frequency of the periodic interrupt", [
        Enum<"PI_FREQ_0", 0, "- bit 0 of the HPRTCLR is selected as a source of the periodic interrupt">,
        Enum<"PI_FREQ_1", 1, "- bit 1 of the HPRTCLR is selected as a source of the periodic interrupt">,
        Enum<"PI_FREQ_2", 2, "- bit 2 of the HPRTCLR is selected as a source of the periodic interrupt">,
        Enum<"PI_FREQ_3", 3, "- bit 3 of the HPRTCLR is selected as a source of the periodic interrupt">,
        Enum<"PI_FREQ_4", 4, "- bit 4 of the HPRTCLR is selected as a source of the periodic interrupt">,
        Enum<"PI_FREQ_5", 5, "- bit 5 of the HPRTCLR is selected as a source of the periodic interrupt">,
        Enum<"PI_FREQ_6", 6, "- bit 6 of the HPRTCLR is selected as a source of the periodic interrupt">,
        Enum<"PI_FREQ_7", 7, "- bit 7 of the HPRTCLR is selected as a source of the periodic interrupt">,
        Enum<"PI_FREQ_8", 8, "- bit 8 of the HPRTCLR is selected as a source of the periodic interrupt">,
        Enum<"PI_FREQ_9", 9, "- bit 9 of the HPRTCLR is selected as a source of the periodic interrupt">,
        Enum<"PI_FREQ_10", 10, "- bit 10 of the HPRTCLR is selected as a source of the periodic interrupt">,
        Enum<"PI_FREQ_11", 11, "- bit 11 of the HPRTCLR is selected as a source of the periodic interrupt">,
        Enum<"PI_FREQ_12", 12, "- bit 12 of the HPRTCLR is selected as a source of the periodic interrupt">,
        Enum<"PI_FREQ_13", 13, "- bit 13 of the HPRTCLR is selected as a source of the periodic interrupt">,
        Enum<"PI_FREQ_14", 14, "- bit 14 of the HPRTCLR is selected as a source of the periodic interrupt">,
        Enum<"PI_FREQ_15", 15, "- bit 15 of the HPRTCLR is selected as a source of the periodic interrupt">,
      ]>,
      Field<"HPCALB_EN", 8, 1, ReadWrite, "HP Real Time Counter Calibration Enabled Indicates that the time calibration mechanism is enabled.", [
        Enum<"HPCALB_EN_0", 0, "HP Timer calibration disabled">,
        Enum<"HPCALB_EN_1", 1, "HP Timer calibration enabled">,
      ]>,
      Field<"HPCALB_VAL", 10, 5, ReadWrite, "HP Calibration Value Defines signed calibration value for the HP Real Time Counter", [
        Enum<"HPCALB_VAL_0", 0, "+0 counts per each 32768 ticks of the counter">,
        Enum<"HPCALB_VAL_1", 1, "+1 counts per each 32768 ticks of the counter">,
        Enum<"HPCALB_VAL_2", 2, "+2 counts per each 32768 ticks of the counter">,
        Enum<"HPCALB_VAL_15", 15, "+15 counts per each 32768 ticks of the counter">,
        Enum<"HPCALB_VAL_16", 16, "-16 counts per each 32768 ticks of the counter">,
        Enum<"HPCALB_VAL_17", 17, "-15 counts per each 32768 ticks of the counter">,
        Enum<"HPCALB_VAL_30", 30, "-2 counts per each 32768 ticks of the counter">,
        Enum<"HPCALB_VAL_31", 31, "-1 counts per each 32768 ticks of the counter">,
      ]>,
      Field<"HP_TS", 16, 1, ReadWrite, "HP Time Synchronize", [
        Enum<"HP_TS_0", 0, "No Action">,
        Enum<"HP_TS_1", 1, "Synchronize the HP Time Counter to the LP Time Counter">,
      ]>,
      Field<"BTN_CONFIG", 24, 3, ReadWrite, "Button Configuration">,
      Field<"BTN_MASK", 27, 1, ReadWrite, "Button interrupt mask">,
    ], "SNVS_HP Control Register">,
    Register<"HPSICR", 0xc, 32, [
      Field<"SV0_EN", 0, 1, ReadWrite, "Security Violation 0 Interrupt Enable Setting this bit to 1 enables generation of the security interrupt to the host processor upon detection of the Security Violation 0 security violation", [
        Enum<"SV0_EN_0", 0, "Security Violation 0 Interrupt is Disabled">,
        Enum<"SV0_EN_1", 1, "Security Violation 0 Interrupt is Enabled">,
      ]>,
      Field<"SV1_EN", 1, 1, ReadWrite, "Security Violation 1 Interrupt Enable Setting this bit to 1 enables generation of the security interrupt to the host processor upon detection of the Security Violation 1 security violation", [
        Enum<"SV1_EN_0", 0, "Security Violation 1 Interrupt is Disabled">,
        Enum<"SV1_EN_1", 1, "Security Violation 1 Interrupt is Enabled">,
      ]>,
      Field<"SV2_EN", 2, 1, ReadWrite, "Security Violation 2 Interrupt Enable Setting this bit to 1 enables generation of the security interrupt to the host processor upon detection of the Security Violation 2 security violation", [
        Enum<"SV2_EN_0", 0, "Security Violation 2 Interrupt is Disabled">,
        Enum<"SV2_EN_1", 1, "Security Violation 2 Interrupt is Enabled">,
      ]>,
      Field<"SV3_EN", 3, 1, ReadWrite, "Security Violation 3 Interrupt Enable Setting this bit to 1 enables generation of the security interrupt to the host processor upon detection of the Security Violation 3 security violation", [
        Enum<"SV3_EN_0", 0, "Security Violation 3 Interrupt is Disabled">,
        Enum<"SV3_EN_1", 1, "Security Violation 3 Interrupt is Enabled">,
      ]>,
      Field<"SV4_EN", 4, 1, ReadWrite, "Security Violation 4 Interrupt Enable Setting this bit to 1 enables generation of the security interrupt to the host processor upon detection of the Security Violation 4 security violation", [
        Enum<"SV4_EN_0", 0, "Security Violation 4 Interrupt is Disabled">,
        Enum<"SV4_EN_1", 1, "Security Violation 4 Interrupt is Enabled">,
      ]>,
      Field<"SV5_EN", 5, 1, ReadWrite, "Security Violation 5 Interrupt Enable Setting this bit to 1 enables generation of the security interrupt to the host processor upon detection of the Security Violation 5 security violation", [
        Enum<"SV5_EN_0", 0, "Security Violation 5 Interrupt is Disabled">,
        Enum<"SV5_EN_1", 1, "Security Violation 5 Interrupt is Enabled">,
      ]>,
      Field<"LPSVI_EN", 31, 1, ReadWrite, "LP Security Violation Interrupt Enable This bit enables generating of the security interrupt to the host processor upon security violation signal from the LP section", [
        Enum<"LPSVI_EN_0", 0, "LP Security Violation Interrupt is Disabled">,
        Enum<"LPSVI_EN_1", 1, "LP Security Violation Interrupt is Enabled">,
      ]>,
    ], "SNVS_HP Security Interrupt Control Register">,
    Register<"HPSVCR", 0x10, 32, [
      Field<"SV0_CFG", 0, 1, ReadWrite, "Security Violation 0 Security Violation Configuration This field configures the Security Violation 0 Security Violation Input", [
        Enum<"SV0_CFG_0", 0, "Security Violation 0 is a non-fatal violation">,
        Enum<"SV0_CFG_1", 1, "Security Violation 0 is a fatal violation">,
      ]>,
      Field<"SV1_CFG", 1, 1, ReadWrite, "Security Violation 1 Security Violation Configuration This field configures the Security Violation 1 Security Violation Input", [
        Enum<"SV1_CFG_0", 0, "Security Violation 1 is a non-fatal violation">,
        Enum<"SV1_CFG_1", 1, "Security Violation 1 is a fatal violation">,
      ]>,
      Field<"SV2_CFG", 2, 1, ReadWrite, "Security Violation 2 Security Violation Configuration This field configures the Security Violation 2 Security Violation Input", [
        Enum<"SV2_CFG_0", 0, "Security Violation 2 is a non-fatal violation">,
        Enum<"SV2_CFG_1", 1, "Security Violation 2 is a fatal violation">,
      ]>,
      Field<"SV3_CFG", 3, 1, ReadWrite, "Security Violation 3 Security Violation Configuration This field configures the Security Violation 3 Security Violation Input", [
        Enum<"SV3_CFG_0", 0, "Security Violation 3 is a non-fatal violation">,
        Enum<"SV3_CFG_1", 1, "Security Violation 3 is a fatal violation">,
      ]>,
      Field<"SV4_CFG", 4, 1, ReadWrite, "Security Violation 4 Security Violation Configuration This field configures the Security Violation 4 Security Violation Input", [
        Enum<"SV4_CFG_0", 0, "Security Violation 4 is a non-fatal violation">,
        Enum<"SV4_CFG_1", 1, "Security Violation 4 is a fatal violation">,
      ]>,
      Field<"SV5_CFG", 5, 2, ReadWrite, "Security Violation 5 Security Violation Configuration This field configures the Security Violation 5 Security Violation Input", [
        Enum<"SV5_CFG_0", 0, "Security Violation 5 is disabled">,
        Enum<"SV5_CFG_1", 1, "Security Violation 5 is a non-fatal violation">,
      ]>,
      Field<"LPSV_CFG", 30, 2, ReadWrite, "LP Security Violation Configuration This field configures the LP security violation source.", [
        Enum<"LPSV_CFG_0", 0, "LP security violation is disabled">,
        Enum<"LPSV_CFG_1", 1, "LP security violation is a non-fatal violation">,
      ]>,
    ], "SNVS_HP Security Violation Control Register">,
    Register<"HPSR", 0x14, 32, [
      Field<"HPTA", 0, 1, ReadWriteOneToClear, "HP Time Alarm Indicates that the HP Time Alarm has occurred since this bit was last cleared.", [
        Enum<"HPTA_0", 0, "No time alarm interrupt occurred.">,
        Enum<"HPTA_1", 1, "A time alarm interrupt occurred.">,
      ]>,
      Field<"PI", 1, 1, ReadWriteOneToClear, "Periodic Interrupt Indicates that periodic interrupt has occurred since this bit was last cleared.", [
        Enum<"PI_0", 0, "No periodic interrupt occurred.">,
        Enum<"PI_1", 1, "A periodic interrupt occurred.">,
      ]>,
      Field<"LPDIS", 4, 1, Read, "Low Power Disable If 1, the low power section has been disabled by means of an input signal to SNVS">,
      Field<"BTN", 6, 1, Read, "Button Value of the BTN input">,
      Field<"BI", 7, 1, ReadWriteOneToClear, "Button Interrupt Signal ipi_snvs_btn_int_b was asserted.">,
      Field<"SSM_STATE", 8, 4, Read, "System Security Monitor State This field contains the encoded state of the SSM's state machine", [
        Enum<"SSM_STATE_0", 0, "Init">,
        Enum<"SSM_STATE_1", 1, "Hard Fail">,
        Enum<"SSM_STATE_3", 3, "Soft Fail">,
        Enum<"SSM_STATE_8", 8, "Init Intermediate (transition state between Init and Check - SSM stays in this state only one clock cycle)">,
        Enum<"SSM_STATE_9", 9, "Check">,
        Enum<"SSM_STATE_11", 11, "Non-Secure">,
        Enum<"SSM_STATE_13", 13, "Trusted">,
        Enum<"SSM_STATE_15", 15, "Secure">,
      ]>,
      Field<"SECURITY_CONFIG", 12, 4, Read, "Security Configuration This field reflects the settings of the sys_secure_boot input and the three security configuration inputs to SNVS", [
        Enum<"FAB_CONFIG", 0, "FAB configuration">,
        Enum<"OPEN_CONFIG", 1, "OPEN configuration">,
        Enum<"OPEN_CONFIG_2", 2, "OPEN configuration">,
        Enum<"OPEN_CONFIG_3", 3, "OPEN configuration">,
        Enum<"FAB_CONFIG_8", 8, "FAB configuration">,
        Enum<"CLOSED_CONFIG", 9, "CLOSED configuration">,
        Enum<"CLOSED_CONFIG_10", 10, "CLOSED configuration">,
        Enum<"CLOSED_CONFIG_11", 11, "CLOSED configuration">,
      ]>,
      Field<"OTPMK_SYNDROME", 16, 9, Read, "One Time Programmable Master Key Syndrome In the case of a single-bit error, the eight lower bits of this value indicate the bit number of error location">,
      Field<"OTPMK_ZERO", 27, 1, Read, "One Time Programmable Master Key is Equal to Zero", [
        Enum<"OTPMK_ZERO_0", 0, "The OTPMK is not zero.">,
        Enum<"OTPMK_ZERO_1", 1, "The OTPMK is zero.">,
      ]>,
      Field<"ZMK_ZERO", 31, 1, Read, "Zeroizable Master Key is Equal to Zero", [
        Enum<"ZMK_ZERO_0", 0, "The ZMK is not zero.">,
        Enum<"ZMK_ZERO_1", 1, "The ZMK is zero.">,
      ]>,
    ], "SNVS_HP Status Register">,
    Register<"HPSVSR", 0x18, 32, [
      Field<"SV0", 0, 1, ReadWriteOneToClear, "Security Violation 0 security violation was detected.", [
        Enum<"SV0_0", 0, "No Security Violation 0 security violation was detected.">,
        Enum<"SV0_1", 1, "Security Violation 0 security violation was detected.">,
      ]>,
      Field<"SV1", 1, 1, ReadWriteOneToClear, "Security Violation 1 security violation was detected.", [
        Enum<"SV1_0", 0, "No Security Violation 1 security violation was detected.">,
        Enum<"SV1_1", 1, "Security Violation 1 security violation was detected.">,
      ]>,
      Field<"SV2", 2, 1, ReadWriteOneToClear, "Security Violation 2 security violation was detected.", [
        Enum<"SV2_0", 0, "No Security Violation 2 security violation was detected.">,
        Enum<"SV2_1", 1, "Security Violation 2 security violation was detected.">,
      ]>,
      Field<"SV3", 3, 1, ReadWriteOneToClear, "Security Violation 3 security violation was detected.", [
        Enum<"SV3_0", 0, "No Security Violation 3 security violation was detected.">,
        Enum<"SV3_1", 1, "Security Violation 3 security violation was detected.">,
      ]>,
      Field<"SV4", 4, 1, ReadWriteOneToClear, "Security Violation 4 security violation was detected.", [
        Enum<"SV4_0", 0, "No Security Violation 4 security violation was detected.">,
        Enum<"SV4_1", 1, "Security Violation 4 security violation was detected.">,
      ]>,
      Field<"SV5", 5, 1, ReadWriteOneToClear, "Security Violation 5 security violation was detected.", [
        Enum<"SV5_0", 0, "No Security Violation 5 security violation was detected.">,
        Enum<"SV5_1", 1, "Security Violation 5 security violation was detected.">,
      ]>,
      Field<"SW_SV", 13, 1, Read, "Software Security Violation This bit is a read-only copy of the SW_SV bit in the HP Command Register">,
      Field<"SW_FSV", 14, 1, Read, "Software Fatal Security Violation This bit is a read-only copy of the SW_FSV bit in the HP Command Register">,
      Field<"SW_LPSV", 15, 1, Read, "LP Software Security Violation This bit is a read-only copy of the SW_LPSV bit in the HP Command Register">,
      Field<"ZMK_SYNDROME", 16, 9, Read, "Zeroizable Master Key Syndrome The ZMK syndrome indicates the single-bit error location and parity for the ZMK register">,
      Field<"ZMK_ECC_FAIL", 27, 1, ReadWriteOneToClear, "Zeroizable Master Key Error Correcting Code Check Failure When set, this bit triggers a bad key violation to the SSM and a security violation to the SNVS_LP section, which clears security sensitive data", [
        Enum<"ZMK_ECC_FAIL_0", 0, "ZMK ECC Failure was not detected.">,
        Enum<"ZMK_ECC_FAIL_1", 1, "ZMK ECC Failure was detected.">,
      ]>,
      Field<"LP_SEC_VIO", 31, 1, Read, "LP Security Violation A security volation was detected in the SNVS low power section.">,
    ], "SNVS_HP Security Violation Status Register">,
    Register<"HPHACIVR", 0x1c, 32, [
      Field<"HAC_COUNTER_IV", 0, 32, ReadWrite, "High Assurance Counter Initial Value This register is used to set the starting count value to the high assurance counter">,
    ], "SNVS_HP High Assurance Counter IV Register">,
    Register<"HPHACR", 0x20, 32, [
      Field<"HAC_COUNTER", 0, 32, Read, "High Assurance Counter When the HAC_EN bit is set and the SSM is in the soft fail state, this counter starts to count down with the system clock">,
    ], "SNVS_HP High Assurance Counter Register">,
    Register<"HPRTCMR", 0x24, 32, [
      Field<"RTC", 0, 15, ReadWrite, "HP Real Time Counter The most-significant 15 bits of the RTC">,
    ], "SNVS_HP Real Time Counter MSB Register">,
    Register<"HPRTCLR", 0x28, 32, [
      Field<"RTC", 0, 32, ReadWrite, "HP Real Time Counter least-significant 32 bits">,
    ], "SNVS_HP Real Time Counter LSB Register">,
    Register<"HPTAMR", 0x2c, 32, [
      Field<"HPTA_MS", 0, 15, ReadWrite, "HP Time Alarm, most-significant 15 bits">,
    ], "SNVS_HP Time Alarm MSB Register">,
    Register<"HPTALR", 0x30, 32, [
      Field<"HPTA_LS", 0, 32, ReadWrite, "HP Time Alarm, 32 least-significant bits">,
    ], "SNVS_HP Time Alarm LSB Register">,
    Register<"LPLR", 0x34, 32, [
      Field<"ZMK_WHL", 0, 1, ReadWrite, "Zeroizable Master Key Write Hard Lock When set, prevents any writes (software and hardware) to the ZMK registers and ZMK_HWP, ZMK_VAL, and ZMK_ECC_EN fields of the LPMKCR", [
        Enum<"ZMK_WHL_0", 0, "Write access is allowed.">,
        Enum<"ZMK_WHL_1", 1, "Write access is not allowed.">,
      ]>,
      Field<"ZMK_RHL", 1, 1, ReadWrite, "Zeroizable Master Key Read Hard Lock When set, prevents any software reads to the ZMK registers and ZMK_ECC_VALUE field of the LPMKCR", [
        Enum<"ZMK_RHL_0", 0, "Read access is allowed (only in software programming mode).">,
        Enum<"ZMK_RHL_1", 1, "Read access is not allowed.">,
      ]>,
      Field<"SRTC_HL", 2, 1, ReadWrite, "Secure Real Time Counter Hard Lock When set, prevents any writes to the SRTC registers, SRTC_ENV, and SRTC_INV_EN bits", [
        Enum<"SRTC_HL_0", 0, "Write access is allowed.">,
        Enum<"SRTC_HL_1", 1, "Write access is not allowed.">,
      ]>,
      Field<"LPCALB_HL", 3, 1, ReadWrite, "LP Calibration Hard Lock When set, prevents any writes to the LP Calibration Value (LPCALB_VAL) and LP Calibration Enable (LPCALB_EN)", [
        Enum<"LPCALB_HL_0", 0, "Write access is allowed.">,
        Enum<"LPCALB_HL_1", 1, "Write access is not allowed.">,
      ]>,
      Field<"MC_HL", 4, 1, ReadWrite, "Monotonic Counter Hard Lock When set, prevents any writes (increments) to the MC Registers and MC_ENV bit", [
        Enum<"MC_HL_0", 0, "Write access (increment) is allowed.">,
        Enum<"MC_HL_1", 1, "Write access (increment) is not allowed.">,
      ]>,
      Field<"GPR_HL", 5, 1, ReadWrite, "General Purpose Register Hard Lock When set, prevents any writes to the GPR", [
        Enum<"GPR_HL_0", 0, "Write access is allowed.">,
        Enum<"GPR_HL_1", 1, "Write access is not allowed.">,
      ]>,
      Field<"LPSVCR_HL", 6, 1, ReadWrite, "LP Security Violation Control Register Hard Lock When set, prevents any writes to the LPSVCR", [
        Enum<"LPSVCR_HL_0", 0, "Write access is allowed.">,
        Enum<"LPSVCR_HL_1", 1, "Write access is not allowed.">,
      ]>,
      Field<"LPTDCR_HL", 8, 1, ReadWrite, "LP Tamper Detectors Configuration Register Hard Lock When set, prevents any writes to the LPTDCR", [
        Enum<"LPTDCR_HL_0", 0, "Write access is allowed.">,
        Enum<"LPTDCR_HL_1", 1, "Write access is not allowed.">,
      ]>,
      Field<"MKS_HL", 9, 1, ReadWrite, "Master Key Select Hard Lock When set, prevents any writes to the MASTER_KEY_SEL field of the LP Master Key Control Register", [
        Enum<"MKS_HL_0", 0, "Write access is allowed.">,
        Enum<"MKS_HL_1", 1, "Write access is not allowed.">,
      ]>,
    ], "SNVS_LP Lock Register">,
    Register<"LPCR", 0x38, 32, [
      Field<"SRTC_ENV", 0, 1, ReadWrite, "Secure Real Time Counter Enabled and Valid When set, the SRTC becomes operational", [
        Enum<"SRTC_ENV_0", 0, "SRTC is disabled or invalid.">,
        Enum<"SRTC_ENV_1", 1, "SRTC is enabled and valid.">,
      ]>,
      Field<"LPTA_EN", 1, 1, ReadWrite, "LP Time Alarm Enable When set, the SNVS functional interrupt is asserted if the LP Time Alarm Register is equal to the 32 MSBs of the secure real time counter", [
        Enum<"LPTA_EN_0", 0, "LP time alarm interrupt is disabled.">,
        Enum<"LPTA_EN_1", 1, "LP time alarm interrupt is enabled.">,
      ]>,
      Field<"MC_ENV", 2, 1, ReadWrite, "Monotonic Counter Enabled and Valid When set, the MC can be incremented (by write transaction to the LPSMCMR or LPSMCLR)", [
        Enum<"MC_ENV_0", 0, "MC is disabled or invalid.">,
        Enum<"MC_ENV_1", 1, "MC is enabled and valid.">,
      ]>,
      Field<"LPWUI_EN", 3, 1, ReadWrite, "LP Wake-Up Interrupt Enable This interrupt line should be connected to the external pin and is intended to inform the external chip about an SNVS_LP event (tamper event, MC rollover, SRTC rollover, or time alarm )">,
      Field<"SRTC_INV_EN", 4, 1, ReadWrite, "If this bit is 1, in the case of a security violation the SRTC stops counting and the SRTC is invalidated (SRTC_ENV bit is cleared)", [
        Enum<"SRTC_INV_EN_0", 0, "SRTC stays valid in the case of security violation.">,
        Enum<"SRTC_INV_EN_1", 1, "SRTC is invalidated in the case of security violation.">,
      ]>,
      Field<"DP_EN", 5, 1, ReadWrite, "Dumb PMIC Enabled When set, software can control the system power", [
        Enum<"DP_EN_0", 0, "Smart PMIC enabled.">,
        Enum<"DP_EN_1", 1, "Dumb PMIC enabled.">,
      ]>,
      Field<"TOP", 6, 1, ReadWrite, "Turn off System Power Asserting this bit causes a signal to be sent to the Power Management IC to turn off the system power", [
        Enum<"TOP_0", 0, "Leave system power on.">,
        Enum<"TOP_1", 1, "Turn off system power.">,
      ]>,
      Field<"PWR_GLITCH_EN", 7, 1, ReadWrite, "Power Glitch Enable By default the detection of a power glitch does not cause the pmic_en_b signal to be asserted">,
      Field<"LPCALB_EN", 8, 1, ReadWrite, "LP Calibration Enable When set, enables the SRTC calibration mechanism", [
        Enum<"LPCALB_EN_0", 0, "SRTC Time calibration is disabled.">,
        Enum<"LPCALB_EN_1", 1, "SRTC Time calibration is enabled.">,
      ]>,
      Field<"LPCALB_VAL", 10, 5, ReadWrite, "LP Calibration Value Defines signed calibration value for SRTC", [
        Enum<"LPCALB_VAL_0", 0, "+0 counts per each 32768 ticks of the counter clock">,
        Enum<"LPCALB_VAL_1", 1, "+1 counts per each 32768 ticks of the counter clock">,
        Enum<"LPCALB_VAL_2", 2, "+2 counts per each 32768 ticks of the counter clock">,
        Enum<"LPCALB_VAL_15", 15, "+15 counts per each 32768 ticks of the counter clock">,
        Enum<"LPCALB_VAL_16", 16, "-16 counts per each 32768 ticks of the counter clock">,
        Enum<"LPCALB_VAL_17", 17, "-15 counts per each 32768 ticks of the counter clock">,
        Enum<"LPCALB_VAL_30", 30, "-2 counts per each 32768 ticks of the counter clock">,
        Enum<"LPCALB_VAL_31", 31, "-1 counts per each 32768 ticks of the counter clock">,
      ]>,
      Field<"BTN_PRESS_TIME", 16, 2, ReadWrite, "This field configures the button press time out values for the PMIC Logic">,
      Field<"DEBOUNCE", 18, 2, ReadWrite, "This field configures the amount of debounce time for the BTN input signal">,
      Field<"ON_TIME", 20, 2, ReadWrite, "The ON_TIME field is used to configure the period of time after BTN is asserted before pmic_en_b is asserted to turn on the SoC power">,
      Field<"PK_EN", 22, 1, ReadWrite, "PMIC On Request Enable The value written to PK_EN will be asserted on output signal snvs_lp_pk_en">,
      Field<"PK_OVERRIDE", 23, 1, ReadWrite, "PMIC On Request Override The value written to PK_OVERRIDE will be asserted on output signal snvs_lp_pk_override">,
      Field<"GPR_Z_DIS", 24, 1, ReadWrite, "General Purpose Registers Zeroization Disable">,
    ], "SNVS_LP Control Register">,
    Register<"LPMKCR", 0x3c, 32, [
      Field<"MASTER_KEY_SEL", 0, 2, ReadWrite, "Master Key Select These bits select the SNVS Master Key output when Master Key Select bits are enabled by MKS_EN bit in the HPCOMR", [
        Enum<"MASTER_KEY_SEL_2", 2, "Select zeroizable master key when MKS_EN bit is set .">,
        Enum<"MASTER_KEY_SEL_3", 3, "Select combined master key when MKS_EN bit is set .">,
      ]>,
      Field<"ZMK_HWP", 2, 1, ReadWrite, "Zeroizable Master Key hardware Programming mode When set, only the hardware key programming mechanism can set the ZMK and software cannot read it", [
        Enum<"ZMK_HWP_0", 0, "ZMK is in the software programming mode.">,
        Enum<"ZMK_HWP_1", 1, "ZMK is in the hardware programming mode.">,
      ]>,
      Field<"ZMK_VAL", 3, 1, ReadWrite, "Zeroizable Master Key Valid When set, the ZMK value can be selected by the master key control block for use by cryptographic modules", [
        Enum<"ZMK_VAL_0", 0, "ZMK is not valid.">,
        Enum<"ZMK_VAL_1", 1, "ZMK is valid.">,
      ]>,
      Field<"ZMK_ECC_EN", 4, 1, ReadWrite, "Zeroizable Master Key Error Correcting Code Check Enable Writing one to this field automatically calculates and sets the ZMK ECC value in the ZMK_ECC_VALUE field of this register", [
        Enum<"ZMK_ECC_EN_0", 0, "ZMK ECC check is disabled.">,
        Enum<"ZMK_ECC_EN_1", 1, "ZMK ECC check is enabled.">,
      ]>,
      Field<"ZMK_ECC_VALUE", 7, 9, Read, "Zeroizable Master Key Error Correcting Code Value This field is automatically calculated and set when one is written into ZMK_ECC_EN bit of this register">,
    ], "SNVS_LP Master Key Control Register">,
    Register<"LPSVCR", 0x40, 32, [
      Field<"SV0_EN", 0, 1, ReadWrite, "Security Violation 0 Enable This bit enables Security Violation 0 Input", [
        Enum<"SV0_EN_0", 0, "Security Violation 0 is disabled in the LP domain.">,
        Enum<"SV0_EN_1", 1, "Security Violation 0 is enabled in the LP domain.">,
      ]>,
      Field<"SV1_EN", 1, 1, ReadWrite, "Security Violation 1 Enable This bit enables Security Violation 1 Input", [
        Enum<"SV1_EN_0", 0, "Security Violation 1 is disabled in the LP domain.">,
        Enum<"SV1_EN_1", 1, "Security Violation 1 is enabled in the LP domain.">,
      ]>,
      Field<"SV2_EN", 2, 1, ReadWrite, "Security Violation 2 Enable This bit enables Security Violation 2 Input", [
        Enum<"SV2_EN_0", 0, "Security Violation 2 is disabled in the LP domain.">,
        Enum<"SV2_EN_1", 1, "Security Violation 2 is enabled in the LP domain.">,
      ]>,
      Field<"SV3_EN", 3, 1, ReadWrite, "Security Violation 3 Enable This bit enables Security Violation 3 Input", [
        Enum<"SV3_EN_0", 0, "Security Violation 3 is disabled in the LP domain.">,
        Enum<"SV3_EN_1", 1, "Security Violation 3 is enabled in the LP domain.">,
      ]>,
      Field<"SV4_EN", 4, 1, ReadWrite, "Security Violation 4 Enable This bit enables Security Violation 4 Input", [
        Enum<"SV4_EN_0", 0, "Security Violation 4 is disabled in the LP domain.">,
        Enum<"SV4_EN_1", 1, "Security Violation 4 is enabled in the LP domain.">,
      ]>,
      Field<"SV5_EN", 5, 1, ReadWrite, "Security Violation 5 Enable This bit enables Security Violation 5 Input", [
        Enum<"SV5_EN_0", 0, "Security Violation 5 is disabled in the LP domain.">,
        Enum<"SV5_EN_1", 1, "Security Violation 5 is enabled in the LP domain.">,
      ]>,
    ], "SNVS_LP Security Violation Control Register">,
    Register<"LPTDCR", 0x48, 32, [
      Field<"SRTCR_EN", 1, 1, ReadWrite, "SRTC Rollover Enable When set, an SRTC rollover event generates an LP security violation.", [
        Enum<"SRTCR_EN_0", 0, "SRTC rollover is disabled.">,
        Enum<"SRTCR_EN_1", 1, "SRTC rollover is enabled.">,
      ]>,
      Field<"MCR_EN", 2, 1, ReadWrite, "MC Rollover Enable When set, an MC Rollover event generates an LP security violation.", [
        Enum<"MCR_EN_0", 0, "MC rollover is disabled.">,
        Enum<"MCR_EN_1", 1, "MC rollover is enabled.">,
      ]>,
      Field<"ET1_EN", 9, 1, ReadWrite, "External Tampering 1 Enable When set, external tampering 1 detection generates an LP security violation", [
        Enum<"ET1_EN_0", 0, "External tamper 1 is disabled.">,
        Enum<"ET1_EN_1", 1, "External tamper 1 is enabled.">,
      ]>,
      Field<"ET1P", 11, 1, ReadWrite, "External Tampering 1 Polarity This bit is used to determine the polarity of external tamper 1.", [
        Enum<"ET1P_0", 0, "External tamper 1 is active low.">,
        Enum<"ET1P_1", 1, "External tamper 1 is active high.">,
      ]>,
      Field<"PFD_OBSERV", 14, 1, ReadWrite, "System Power Fail Detector (PFD) Observability Flop The asynchronous reset input of this flop is connected directly to the inverted output of the PFD analog circuitry (external to the SNVS block)">,
      Field<"POR_OBSERV", 15, 1, ReadWrite, "Power On Reset (POR) Observability Flop The asynchronous reset input of this flop is connected directly to the output of the POR analog circuitry (external to the SNVS">,
      Field<"OSCB", 28, 1, ReadWrite, "Oscillator Bypass When OSCB=1 the osc_bypass signal is asserted", [
        Enum<"OSCB_0", 0, "Normal SRTC clock oscillator not bypassed.">,
        Enum<"OSCB_1", 1, "Normal SRTC clock oscillator bypassed. Alternate clock can drive the SRTC clock source.">,
      ]>,
    ], "SNVS_LP Tamper Detectors Configuration Register">,
    Register<"LPSR", 0x4c, 32, [
      Field<"LPTA", 0, 1, ReadWriteOneToClear, "LP Time Alarm", [
        Enum<"LPTA_0", 0, "No time alarm interrupt occurred.">,
        Enum<"LPTA_1", 1, "A time alarm interrupt occurred.">,
      ]>,
      Field<"SRTCR", 1, 1, ReadWriteOneToClear, "Secure Real Time Counter Rollover", [
        Enum<"SRTCR_0", 0, "SRTC has not reached its maximum value.">,
        Enum<"SRTCR_1", 1, "SRTC has reached its maximum value.">,
      ]>,
      Field<"MCR", 2, 1, ReadWriteOneToClear, "Monotonic Counter Rollover", [
        Enum<"MCR_0", 0, "MC has not reached its maximum value.">,
        Enum<"MCR_1", 1, "MC has reached its maximum value.">,
      ]>,
      Field<"PGD", 3, 1, ReadWriteOneToClear, "Power Supply Glitch Detected 0 No power supply glitch. 1 Power supply glitch is detected.">,
      Field<"ET1D", 9, 1, ReadWriteOneToClear, "External Tampering 1 Detected", [
        Enum<"ET1D_0", 0, "External tampering 1 not detected.">,
        Enum<"ET1D_1", 1, "External tampering 1 detected.">,
      ]>,
      Field<"ESVD", 16, 1, ReadWriteOneToClear, "External Security Violation Detected Indicates that a security violation is detected on one of the HP security violation ports", [
        Enum<"ESVD_0", 0, "No external security violation.">,
        Enum<"ESVD_1", 1, "External security violation is detected.">,
      ]>,
      Field<"EO", 17, 1, ReadWriteOneToClear, "Emergency Off This bit is set when a power off is requested.", [
        Enum<"EO_0", 0, "Emergency off was not detected.">,
        Enum<"EO_1", 1, "Emergency off was detected.">,
      ]>,
      Field<"SPO", 18, 1, ReadWriteOneToClear, "Set Power Off The SPO bit is set when the power button is pressed longer than the configured debounce time", [
        Enum<"SPO_0", 0, "Set Power Off was not detected.">,
        Enum<"SPO_1", 1, "Set Power Off was detected.">,
      ]>,
      Field<"SED", 20, 1, ReadWriteOneToClear, "Scan Exit Detected", [
        Enum<"SED_0", 0, "Scan exit was not detected.">,
        Enum<"SED_1", 1, "Scan exit was detected.">,
      ]>,
      Field<"LPNS", 30, 1, Read, "LP Section is Non-Secured Indicates that LP section was provisioned/programmed in the non-secure state", [
        Enum<"LPNS_0", 0, "LP section was not programmed in the non-secure state.">,
        Enum<"LPNS_1", 1, "LP section was programmed in the non-secure state.">,
      ]>,
      Field<"LPS", 31, 1, Read, "LP Section is Secured Indicates that the LP section is provisioned/programmed in the secure or trusted state", [
        Enum<"LPS_0", 0, "LP section was not programmed in secure or trusted state.">,
        Enum<"LPS_1", 1, "LP section was programmed in secure or trusted state.">,
      ]>,
    ], "SNVS_LP Status Register">,
    Register<"LPSRTCMR", 0x50, 32, [
      Field<"SRTC", 0, 15, ReadWrite, "LP Secure Real Time Counter The most-significant 15 bits of the SRTC">,
    ], "SNVS_LP Secure Real Time Counter MSB Register">,
    Register<"LPSRTCLR", 0x54, 32, [
      Field<"SRTC", 0, 32, ReadWrite, "LP Secure Real Time Counter least-significant 32 bits This register can be programmed only when SRTC is not active and not locked, meaning the SRTC_ENV, SRTC_SL, and SRTC_HL bits are not set">,
    ], "SNVS_LP Secure Real Time Counter LSB Register">,
    Register<"LPTAR", 0x58, 32, [
      Field<"LPTA", 0, 32, ReadWrite, "LP Time Alarm This register can be programmed only when the LP time alarm is disabled (LPTA_EN bit is not set)">,
    ], "SNVS_LP Time Alarm Register">,
    Register<"LPSMCMR", 0x5c, 32, [
      Field<"MON_COUNTER", 0, 16, Read, "Monotonic Counter most-significant 16 Bits The MC is incremented by one when: A write transaction to the LPSMCMR or LPSMCLR register is detected">,
      Field<"MC_ERA_BITS", 16, 16, Read, "Monotonic Counter Era Bits These bits are inputs to the module and typically connect to fuses">,
    ], "SNVS_LP Secure Monotonic Counter MSB Register">,
    Register<"LPSMCLR", 0x60, 32, [
      Field<"MON_COUNTER", 0, 32, Read, "Monotonic Counter bits The MC is incremented by one when: A write transaction to the LPSMCMR or LPSMCLR Register is detected">,
    ], "SNVS_LP Secure Monotonic Counter LSB Register">,
    Register<"LPPGDR", 0x64, 32, [
      Field<"PGD", 0, 32, ReadWrite, "Power Glitch Detector Value">,
    ], "SNVS_LP Power Glitch Detector Register">,
    Register<"LPGPR0_LEGACY_ALIAS", 0x68, 32, [
      Field<"GPR", 0, 32, ReadWrite, "General Purpose Register When GPR_SL or GPR_HL bit is set, the register cannot be programmed.">,
    ], "SNVS_LP General Purpose Register 0 (legacy alias)">,
    RepeatingRegister<"LPZMKR", 8, 0x6c, 32, [
      Field<"ZMK", 0, 32, ReadWrite, "Zeroizable Master Key Each of these registers contains 32 bits of the 256-bit ZMK value">,
    ], "SNVS_LP Zeroizable Master Key Register">,
    RepeatingRegister<"LPGPR_ALIAS", 4, 0x90, 32, [
      Field<"GPR", 0, 32, ReadWrite, "General Purpose Register When GPR_SL or GPR_HL bit is set, the register cannot be programmed.">,
    ], "SNVS_LP General Purpose Registers 0 .. 3">,
    RepeatingRegister<"LPGPR", 8, 0x100, 32, [
      Field<"GPR", 0, 32, ReadWrite, "General Purpose Register When GPR_SL or GPR_HL bit is set, the register cannot be programmed.">,
    ], "SNVS_LP General Purpose Registers 0 .. 7">,
    Register<"HPVIDR1", 0xbf8, 32, [
      Field<"MINOR_REV", 0, 8, Read, "SNVS block minor version number">,
      Field<"MAJOR_REV", 8, 8, Read, "SNVS block major version number">,
      Field<"IP_ID", 16, 16, Read, "SNVS block ID">,
    ], "SNVS_HP Version ID Register 1">,
    Register<"HPVIDR2", 0xbfc, 32, [
      Field<"CONFIG_OPT", 0, 8, Read, "SNVS Configuration Options">,
      Field<"ECO_REV", 8, 8, Read, "SNVS ECO Revision">,
      Field<"INTG_OPT", 16, 8, Read, "SNVS Integration Options">,
      Field<"IP_ERA", 24, 8, Read, "IP Era 00h - Era 1 or 2 03h - Era 3 04h - Era 4 05h - Era 5">,
    ], "SNVS_HP Version ID Register 2">,
  ];
}

class SNVSInstance<string Name, int Base> : PeripheralInstance<Name, Base, SNVSPeripheral>;
def SNVS : SNVSInstance<"SNVS", 0x400d4000>;

#endif // _PERIPHERALS_SNVS_TD
