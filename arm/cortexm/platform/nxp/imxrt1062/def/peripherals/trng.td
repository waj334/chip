#ifndef _PERIPHERALS_TRNG_TD
#define _PERIPHERALS_TRNG_TD

include "base.td"

def TRNGPeripheral : PeripheralType<"TRNG", "TRNG"> {
  let accessWidth = 32;
  let registers = [
    Register<"MCTL", 0x0, 32, [
      Field<"SAMP_MODE", 0, 2, ReadWrite, "Sample Mode", [
        Enum<"SAMP_MODE_0", 0, "use Von Neumann data into both Entropy shifter and Statistical Checker">,
        Enum<"SAMP_MODE_1", 1, "use raw data into both Entropy shifter and Statistical Checker">,
        Enum<"SAMP_MODE_2", 2, "use Von Neumann data into Entropy shifter. Use raw data into Statistical Checker">,
        Enum<"SAMP_MODE_3", 3, "undefined/reserved.">,
      ]>,
      Field<"OSC_DIV", 2, 2, ReadWrite, "Oscillator Divide", [
        Enum<"OSC_DIV_0", 0, "use ring oscillator with no divide">,
        Enum<"OSC_DIV_1", 1, "use ring oscillator divided-by-2">,
        Enum<"OSC_DIV_2", 2, "use ring oscillator divided-by-4">,
        Enum<"OSC_DIV_3", 3, "use ring oscillator divided-by-8">,
      ]>,
      Field<"UNUSED4", 4, 1, Read, "This bit is unused. Always reads zero.">,
      Field<"UNUSED5", 5, 1, Read, "This bit is unused. Always reads zero.">,
      Field<"RST_DEF", 6, 1, Write, "Reset Defaults">,
      Field<"FOR_SCLK", 7, 1, ReadWrite, "Force System Clock">,
      Field<"FCT_FAIL", 8, 1, Read, "Read only: Frequency Count Fail">,
      Field<"FCT_VAL", 9, 1, Read, "Read only: Frequency Count Valid. Indicates that a valid frequency count may be read from FRQCNT.">,
      Field<"ENT_VAL", 10, 1, Read, "Read only: Entropy Valid">,
      Field<"TST_OUT", 11, 1, Read, "Read only: Test point inside ring oscillator.">,
      Field<"ERR", 12, 1, ReadWriteOneToClear, "Read: Error status">,
      Field<"TSTOP_OK", 13, 1, Read, "TRNG_OK_TO_STOP">,
      Field<"LRUN_CONT", 14, 1, ReadWrite, "Long run count continues between entropy generations">,
      Field<"PRGM", 16, 1, ReadWrite, "Programming Mode Select">,
    ], "Miscellaneous Control Register">,
    Register<"SCMISC", 0x4, 32, [
      Field<"LRUN_MAX", 0, 8, ReadWrite, "LONG RUN MAX LIMIT">,
      Field<"RTY_CT", 16, 4, ReadWrite, "RETRY COUNT">,
    ], "Statistical Check Miscellaneous Register">,
    Register<"PKRRNG", 0x8, 32, [
      Field<"PKR_RNG", 0, 16, ReadWrite, "Poker Range">,
    ], "Poker Range Register">,
    Register<"PKRMAX", 0xc, 32, [
      Field<"PKR_MAX", 0, 24, ReadWrite, "Poker Maximum Limit.">,
    ], "Poker Maximum Limit Register">,
    Register<"PKRSQ", 0xc, 32, [
      Field<"PKR_SQ", 0, 24, Read, "Poker Square Calculation Result.">,
    ], "Poker Square Calculation Result Register">,
    Register<"SDCTL", 0x10, 32, [
      Field<"SAMP_SIZE", 0, 16, ReadWrite, "Sample Size">,
      Field<"ENT_DLY", 16, 16, ReadWrite, "Entropy Delay">,
    ], "Seed Control Register">,
    Register<"SBLIM", 0x14, 32, [
      Field<"SB_LIM", 0, 10, ReadWrite, "Sparse Bit Limit">,
    ], "Sparse Bit Limit Register">,
    Register<"TOTSAM", 0x14, 32, [
      Field<"TOT_SAM", 0, 20, Read, "Total Samples">,
    ], "Total Samples Register">,
    Register<"FRQMIN", 0x18, 32, [
      Field<"FRQ_MIN", 0, 22, ReadWrite, "Frequency Count Minimum Limit">,
    ], "Frequency Count Minimum Limit Register">,
    Register<"FRQCNT", 0x1c, 32, [
      Field<"FRQ_CT", 0, 22, Read, "Frequency Count">,
    ], "Frequency Count Register">,
    Register<"FRQMAX", 0x1c, 32, [
      Field<"FRQ_MAX", 0, 22, ReadWrite, "Frequency Counter Maximum Limit">,
    ], "Frequency Count Maximum Limit Register">,
    Register<"SCMC", 0x20, 32, [
      Field<"MONO_CT", 0, 16, Read, "Monobit Count">,
    ], "Statistical Check Monobit Count Register">,
    Register<"SCML", 0x20, 32, [
      Field<"MONO_MAX", 0, 16, ReadWrite, "Monobit Maximum Limit">,
      Field<"MONO_RNG", 16, 16, ReadWrite, "Monobit Range">,
    ], "Statistical Check Monobit Limit Register">,
    Register<"SCR1C", 0x24, 32, [
      Field<"R1_0_CT", 0, 15, Read, "Runs of Zero, Length 1 Count">,
      Field<"R1_1_CT", 16, 15, Read, "Runs of One, Length 1 Count">,
    ], "Statistical Check Run Length 1 Count Register">,
    Register<"SCR1L", 0x24, 32, [
      Field<"RUN1_MAX", 0, 15, ReadWrite, "Run Length 1 Maximum Limit">,
      Field<"RUN1_RNG", 16, 15, ReadWrite, "Run Length 1 Range">,
    ], "Statistical Check Run Length 1 Limit Register">,
    Register<"SCR2C", 0x28, 32, [
      Field<"R2_0_CT", 0, 14, Read, "Runs of Zero, Length 2 Count">,
      Field<"R2_1_CT", 16, 14, Read, "Runs of One, Length 2 Count">,
    ], "Statistical Check Run Length 2 Count Register">,
    Register<"SCR2L", 0x28, 32, [
      Field<"RUN2_MAX", 0, 14, ReadWrite, "Run Length 2 Maximum Limit">,
      Field<"RUN2_RNG", 16, 14, ReadWrite, "Run Length 2 Range">,
    ], "Statistical Check Run Length 2 Limit Register">,
    Register<"SCR3C", 0x2c, 32, [
      Field<"R3_0_CT", 0, 13, Read, "Runs of Zeroes, Length 3 Count">,
      Field<"R3_1_CT", 16, 13, Read, "Runs of Ones, Length 3 Count">,
    ], "Statistical Check Run Length 3 Count Register">,
    Register<"SCR3L", 0x2c, 32, [
      Field<"RUN3_MAX", 0, 13, ReadWrite, "Run Length 3 Maximum Limit">,
      Field<"RUN3_RNG", 16, 13, ReadWrite, "Run Length 3 Range">,
    ], "Statistical Check Run Length 3 Limit Register">,
    Register<"SCR4C", 0x30, 32, [
      Field<"R4_0_CT", 0, 12, Read, "Runs of Zero, Length 4 Count">,
      Field<"R4_1_CT", 16, 12, Read, "Runs of One, Length 4 Count">,
    ], "Statistical Check Run Length 4 Count Register">,
    Register<"SCR4L", 0x30, 32, [
      Field<"RUN4_MAX", 0, 12, ReadWrite, "Run Length 4 Maximum Limit">,
      Field<"RUN4_RNG", 16, 12, ReadWrite, "Run Length 4 Range">,
    ], "Statistical Check Run Length 4 Limit Register">,
    Register<"SCR5C", 0x34, 32, [
      Field<"R5_0_CT", 0, 11, Read, "Runs of Zero, Length 5 Count">,
      Field<"R5_1_CT", 16, 11, Read, "Runs of One, Length 5 Count">,
    ], "Statistical Check Run Length 5 Count Register">,
    Register<"SCR5L", 0x34, 32, [
      Field<"RUN5_MAX", 0, 11, ReadWrite, "Run Length 5 Maximum Limit">,
      Field<"RUN5_RNG", 16, 11, ReadWrite, "Run Length 5 Range">,
    ], "Statistical Check Run Length 5 Limit Register">,
    Register<"SCR6PC", 0x38, 32, [
      Field<"R6P_0_CT", 0, 11, Read, "Runs of Zero, Length 6+ Count">,
      Field<"R6P_1_CT", 16, 11, Read, "Runs of One, Length 6+ Count">,
    ], "Statistical Check Run Length 6+ Count Register">,
    Register<"SCR6PL", 0x38, 32, [
      Field<"RUN6P_MAX", 0, 11, ReadWrite, "Run Length 6+ Maximum Limit">,
      Field<"RUN6P_RNG", 16, 11, ReadWrite, "Run Length 6+ Range">,
    ], "Statistical Check Run Length 6+ Limit Register">,
    Register<"STATUS", 0x3c, 32, [
      Field<"TF1BR0", 0, 1, Read, "Test Fail, 1-Bit Run, Sampling 0s. If TF1BR0=1, the 1-Bit Run, Sampling 0s Test has failed.">,
      Field<"TF1BR1", 1, 1, Read, "Test Fail, 1-Bit Run, Sampling 1s. If TF1BR1=1, the 1-Bit Run, Sampling 1s Test has failed.">,
      Field<"TF2BR0", 2, 1, Read, "Test Fail, 2-Bit Run, Sampling 0s. If TF2BR0=1, the 2-Bit Run, Sampling 0s Test has failed.">,
      Field<"TF2BR1", 3, 1, Read, "Test Fail, 2-Bit Run, Sampling 1s. If TF2BR1=1, the 2-Bit Run, Sampling 1s Test has failed.">,
      Field<"TF3BR0", 4, 1, Read, "Test Fail, 3-Bit Run, Sampling 0s. If TF3BR0=1, the 3-Bit Run, Sampling 0s Test has failed.">,
      Field<"TF3BR1", 5, 1, Read, "Test Fail, 3-Bit Run, Sampling 1s. If TF3BR1=1, the 3-Bit Run, Sampling 1s Test has failed.">,
      Field<"TF4BR0", 6, 1, Read, "Test Fail, 4-Bit Run, Sampling 0s. If TF4BR0=1, the 4-Bit Run, Sampling 0s Test has failed.">,
      Field<"TF4BR1", 7, 1, Read, "Test Fail, 4-Bit Run, Sampling 1s. If TF4BR1=1, the 4-Bit Run, Sampling 1s Test has failed.">,
      Field<"TF5BR0", 8, 1, Read, "Test Fail, 5-Bit Run, Sampling 0s. If TF5BR0=1, the 5-Bit Run, Sampling 0s Test has failed.">,
      Field<"TF5BR1", 9, 1, Read, "Test Fail, 5-Bit Run, Sampling 1s. If TF5BR1=1, the 5-Bit Run, Sampling 1s Test has failed.">,
      Field<"TF6PBR0", 10, 1, Read, "Test Fail, 6 Plus Bit Run, Sampling 0s">,
      Field<"TF6PBR1", 11, 1, Read, "Test Fail, 6 Plus Bit Run, Sampling 1s">,
      Field<"TFSB", 12, 1, Read, "Test Fail, Sparse Bit. If TFSB=1, the Sparse Bit Test has failed.">,
      Field<"TFLR", 13, 1, Read, "Test Fail, Long Run. If TFLR=1, the Long Run Test has failed.">,
      Field<"TFP", 14, 1, Read, "Test Fail, Poker. If TFP=1, the Poker Test has failed.">,
      Field<"TFMB", 15, 1, Read, "Test Fail, Mono Bit. If TFMB=1, the Mono Bit Test has failed.">,
      Field<"RETRY_CT", 16, 4, Read, "RETRY COUNT">,
    ], "Status Register">,
    RepeatingRegister<"ENT", 16, 0x40, 32, [
      Field<"ENT", 0, 32, Read, "Entropy Value">,
    ], "Entropy Read Register">,
    Register<"PKRCNT10", 0x80, 32, [
      Field<"PKR_0_CT", 0, 16, Read, "Poker 0h Count">,
      Field<"PKR_1_CT", 16, 16, Read, "Poker 1h Count">,
    ], "Statistical Check Poker Count 1 and 0 Register">,
    Register<"PKRCNT32", 0x84, 32, [
      Field<"PKR_2_CT", 0, 16, Read, "Poker 2h Count">,
      Field<"PKR_3_CT", 16, 16, Read, "Poker 3h Count">,
    ], "Statistical Check Poker Count 3 and 2 Register">,
    Register<"PKRCNT54", 0x88, 32, [
      Field<"PKR_4_CT", 0, 16, Read, "Poker 4h Count">,
      Field<"PKR_5_CT", 16, 16, Read, "Poker 5h Count">,
    ], "Statistical Check Poker Count 5 and 4 Register">,
    Register<"PKRCNT76", 0x8c, 32, [
      Field<"PKR_6_CT", 0, 16, Read, "Poker 6h Count">,
      Field<"PKR_7_CT", 16, 16, Read, "Poker 7h Count">,
    ], "Statistical Check Poker Count 7 and 6 Register">,
    Register<"PKRCNT98", 0x90, 32, [
      Field<"PKR_8_CT", 0, 16, Read, "Poker 8h Count">,
      Field<"PKR_9_CT", 16, 16, Read, "Poker 9h Count">,
    ], "Statistical Check Poker Count 9 and 8 Register">,
    Register<"PKRCNTBA", 0x94, 32, [
      Field<"PKR_A_CT", 0, 16, Read, "Poker Ah Count">,
      Field<"PKR_B_CT", 16, 16, Read, "Poker Bh Count">,
    ], "Statistical Check Poker Count B and A Register">,
    Register<"PKRCNTDC", 0x98, 32, [
      Field<"PKR_C_CT", 0, 16, Read, "Poker Ch Count">,
      Field<"PKR_D_CT", 16, 16, Read, "Poker Dh Count">,
    ], "Statistical Check Poker Count D and C Register">,
    Register<"PKRCNTFE", 0x9c, 32, [
      Field<"PKR_E_CT", 0, 16, Read, "Poker Eh Count">,
      Field<"PKR_F_CT", 16, 16, Read, "Poker Fh Count">,
    ], "Statistical Check Poker Count F and E Register">,
    Register<"SEC_CFG", 0xa0, 32, [
      Field<"UNUSED0", 0, 1, ReadWrite, "This bit is unused. Ignore.">,
      Field<"NO_PRGM", 1, 1, ReadWrite, "If set, the TRNG registers cannot be programmed", [
        Enum<"NO_PRGM_0", 0, "Programability of registers controlled only by the Miscellaneous Control Register's access mode bit.">,
        Enum<"NO_PRGM_1", 1, "Overides Miscellaneous Control Register access mode and prevents TRNG register programming.">,
      ]>,
      Field<"UNUSED2", 2, 1, ReadWrite, "This bit is unused. Ignore.">,
    ], "Security Configuration Register">,
    Register<"INT_CTRL", 0xa4, 32, [
      Field<"HW_ERR", 0, 1, ReadWrite, "Bit position that can be cleared if corresponding bit of INT_STATUS register has been asserted.", [
        Enum<"HW_ERR_0", 0, "Corresponding bit of INT_STATUS register cleared.">,
        Enum<"HW_ERR_1", 1, "Corresponding bit of INT_STATUS register active.">,
      ]>,
      Field<"ENT_VAL", 1, 1, ReadWrite, "Same behavior as bit 0 of this register.", [
        Enum<"ENT_VAL_0", 0, "Same behavior as bit 0 of this register.">,
        Enum<"ENT_VAL_1", 1, "Same behavior as bit 0 of this register.">,
      ]>,
      Field<"FRQ_CT_FAIL", 2, 1, ReadWrite, "Same behavior as bit 0 of this register.", [
        Enum<"FRQ_CT_FAIL_0", 0, "Same behavior as bit 0 of this register.">,
        Enum<"FRQ_CT_FAIL_1", 1, "Same behavior as bit 0 of this register.">,
      ]>,
    ], "Interrupt Control Register">,
    Register<"INT_MASK", 0xa8, 32, [
      Field<"HW_ERR", 0, 1, ReadWrite, "Bit position that can be cleared if corresponding bit of INT_STATUS has been asserted.", [
        Enum<"HW_ERR_0", 0, "Corresponding interrupt of INT_STATUS is masked.">,
        Enum<"HW_ERR_1", 1, "Corresponding bit of INT_STATUS is active.">,
      ]>,
      Field<"ENT_VAL", 1, 1, ReadWrite, "Same behavior as bit 0 of this register.", [
        Enum<"ENT_VAL_0", 0, "Same behavior as bit 0 of this register.">,
        Enum<"ENT_VAL_1", 1, "Same behavior as bit 0 of this register.">,
      ]>,
      Field<"FRQ_CT_FAIL", 2, 1, ReadWrite, "Same behavior as bit 0 of this register.", [
        Enum<"FRQ_CT_FAIL_0", 0, "Same behavior as bit 0 of this register.">,
        Enum<"FRQ_CT_FAIL_1", 1, "Same behavior as bit 0 of this register.">,
      ]>,
    ], "Mask Register">,
    Register<"INT_STATUS", 0xac, 32, [
      Field<"HW_ERR", 0, 1, Read, "Read: Error status", [
        Enum<"HW_ERR_0", 0, "no error">,
        Enum<"HW_ERR_1", 1, "error detected.">,
      ]>,
      Field<"ENT_VAL", 1, 1, Read, "Read only: Entropy Valid", [
        Enum<"ENT_VAL_0", 0, "Busy generation entropy. Any value read is invalid.">,
        Enum<"ENT_VAL_1", 1, "TRNG can be stopped and entropy is valid if read.">,
      ]>,
      Field<"FRQ_CT_FAIL", 2, 1, Read, "Read only: Frequency Count Fail", [
        Enum<"FRQ_CT_FAIL_0", 0, "No hardware nor self test frequency errors.">,
        Enum<"FRQ_CT_FAIL_1", 1, "The frequency counter has detected a failure.">,
      ]>,
    ], "Interrupt Status Register">,
    Register<"VID1", 0xf0, 32, [
      Field<"MIN_REV", 0, 8, Read, "Shows the IP's Minor revision of the TRNG.", [
        Enum<"MIN_REV_0", 0, "Minor revision number for TRNG.">,
      ]>,
      Field<"MAJ_REV", 8, 8, Read, "Shows the IP's Major revision of the TRNG.", [
        Enum<"MAJ_REV_1", 1, "Major revision number for TRNG.">,
      ]>,
      Field<"IP_ID", 16, 16, Read, "Shows the IP ID.", [
        Enum<"IP_ID_48", 48, "ID for TRNG.">,
      ]>,
    ], "Version ID Register (MS)">,
    Register<"VID2", 0xf4, 32, [
      Field<"CONFIG_OPT", 0, 8, Read, "Shows the IP's Configuaration options for the TRNG.", [
        Enum<"CONFIG_OPT_0", 0, "TRNG_CONFIG_OPT for TRNG.">,
      ]>,
      Field<"ECO_REV", 8, 8, Read, "Shows the IP's ECO revision of the TRNG.", [
        Enum<"ECO_REV_0", 0, "TRNG_ECO_REV for TRNG.">,
      ]>,
      Field<"INTG_OPT", 16, 8, Read, "Shows the integration options for the TRNG.", [
        Enum<"INTG_OPT_0", 0, "INTG_OPT for TRNG.">,
      ]>,
      Field<"ERA", 24, 8, Read, "Shows the compile options for the TRNG.", [
        Enum<"ERA_0", 0, "COMPILE_OPT for TRNG.">,
      ]>,
    ], "Version ID Register (LS)">,
  ];
}

class TRNGInstance<string Name, int Base> : PeripheralInstance<Name, Base, TRNGPeripheral>;
def TRNG : TRNGInstance<"TRNG", 0x400cc000>;

#endif // _PERIPHERALS_TRNG_TD
