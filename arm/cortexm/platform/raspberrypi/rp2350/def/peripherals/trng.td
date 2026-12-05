#ifndef _PERIPHERALS_TRNG_TD
#define _PERIPHERALS_TRNG_TD

include "base.td"

def TRNGPeripheral : PeripheralType<"TRNG", "Arm TrustZone RNG register block"> {
  let accessWidth = 32;
  let registers = [
    Register<"RNG_IMR", 0x100, 32, [
      Field<"EHR_VALID_INT_MASK", 0, 1, ReadWrite, "Set to 1 to mask (disable) this interrupt: no interrupt will be generated. See RNG_ISR for an explanation on this interrupt.">,
      Field<"AUTOCORR_ERR_INT_MASK", 1, 1, ReadWrite, "Set to 1 to mask (disable) this interrupt: no interrupt will be generated. See RNG_ISR for an explanation on this interrupt.">,
      Field<"CRNGT_ERR_INT_MASK", 2, 1, ReadWrite, "Set to 1 to mask (disable) this interrupt: no interrupt will be generated. See RNG_ISR for an explanation on this interrupt.">,
      Field<"VN_ERR_INT_MASK", 3, 1, ReadWrite, "Set to 1 to mask (disable) this interrupt: no interrupt will be generated. See RNG_ISR for an explanation on this interrupt.">,
    ], "Interrupt masking.">,
    Register<"RNG_ISR", 0x104, 32, [
      Field<"EHR_VALID", 0, 1, Read, "1 indicates that 192 bits have been collected in the RNG, and are ready to be read.">,
      Field<"AUTOCORR_ERR", 1, 1, Read, "1 indicates Autocorrelation test failed four times in a row. When set, RNG ceases functioning until next reset.">,
      Field<"CRNGT_ERR", 2, 1, Read, "1 indicates CRNGT in the RNG test failed. Failure occurs when two consecutive blocks of 16 collected bits are equal.">,
      Field<"VN_ERR", 3, 1, Read, "1 indicates von Neumann error. Error in von Neumann occurs if 32 consecutive collected bits are identical, ZERO or ONE.">,
    ], "RNG status register. If corresponding RNG_IMR bit is unmasked, an interrupt will be generated.">,
    Register<"RNG_ICR", 0x108, 32, [
      Field<"EHR_VALID", 0, 1, ReadWrite, "Write 1 - clear corresponding bit in RNG_ISR.">,
      Field<"AUTOCORR_ERR", 1, 1, ReadWrite, "Cannot be cleared by SW! Only RNG reset clears this bit.">,
      Field<"CRNGT_ERR", 2, 1, ReadWrite, "Write 1 to clear corresponding bit in RNG_ISR.">,
      Field<"VN_ERR", 3, 1, ReadWrite, "Write 1 to clear corresponding bit in RNG_ISR.">,
    ], "Interrupt/status bit clear Register.">,
    Register<"TRNG_CONFIG", 0x10c, 32, [
      Field<"RND_SRC_SEL", 0, 2, ReadWrite, "Selects the number of inverters (out of four possible selections) in the ring oscillator (the entropy source). Higher values select longer inverter chain lengths.">,
    ], "Selecting the inverter-chain length.">,
    Register<"TRNG_VALID", 0x110, 32, [
      Field<"EHR_VALID", 0, 1, Read, "1 indicates that collection of bits in the RNG is completed, and data can be read from EHR_DATA register.">,
    ], "192 bit collection indication.">,
    Register<"EHR_DATA0", 0x114, 32, [
      Field<"EHR_DATA0", 0, 32, Read, "Bits [31:0] of Entropy Holding Register (EHR) - RNG output register">,
    ], "RNG collected bits.">,
    Register<"EHR_DATA1", 0x118, 32, [
      Field<"EHR_DATA1", 0, 32, Read, "Bits [63:32] of Entropy Holding Register (EHR) - RNG output register">,
    ], "RNG collected bits.">,
    Register<"EHR_DATA2", 0x11c, 32, [
      Field<"EHR_DATA2", 0, 32, Read, "Bits [95:64] of Entropy Holding Register (EHR) - RNG output register">,
    ], "RNG collected bits.">,
    Register<"EHR_DATA3", 0x120, 32, [
      Field<"EHR_DATA3", 0, 32, Read, "Bits [127:96] of Entropy Holding Register (EHR) - RNG output register">,
    ], "RNG collected bits.">,
    Register<"EHR_DATA4", 0x124, 32, [
      Field<"EHR_DATA4", 0, 32, Read, "Bits [159:128] of Entropy Holding Register (EHR) - RNG output register">,
    ], "RNG collected bits.">,
    Register<"EHR_DATA5", 0x128, 32, [
      Field<"EHR_DATA5", 0, 32, Read, "Bits [191:160] of Entropy Holding Register (EHR) - RNG output register">,
    ], "RNG collected bits.">,
    Register<"RND_SOURCE_ENABLE", 0x12c, 32, [
      Field<"RND_SRC_EN", 0, 1, ReadWrite, "* 1 - entropy source is enabled. * 0 - entropy source is disabled">,
    ], "Enable signal for the random source.">,
    Register<"SAMPLE_CNT1", 0x130, 32, [
      Field<"SAMPLE_CNTR1", 0, 32, ReadWrite, "Sets the number of rng_clk cycles between two consecutive ring oscillator samples. Note: If the von Neumann decorrelator is bypassed, the minimum value for sample counter must not be less than seventeen">,
    ], "Counts clocks between sampling of random bit.">,
    Register<"AUTOCORR_STATISTIC", 0x134, 32, [
      Field<"AUTOCORR_TRYS", 0, 14, ReadWrite, "Count each time an autocorrelation test starts. Any write to the register reset the counter. Stop collecting statistic if one of the counters reached the limit.">,
      Field<"AUTOCORR_FAILS", 14, 8, ReadWrite, "Count each time an autocorrelation test fails. Any write to the register reset the counter. Stop collecting statistic if one of the counters reached the limit.">,
    ], "Statistics about autocorrelation test activations.">,
    Register<"TRNG_DEBUG_CONTROL", 0x138, 32, [
      Field<"VNC_BYPASS", 1, 1, ReadWrite, "When set, the Von-Neuman balancer is bypassed (including the 32 consecutive bits test). N/A">,
      Field<"TRNG_CRNGT_BYPASS", 2, 1, ReadWrite, "When set, the CRNGT test in the RNG is bypassed.">,
      Field<"AUTO_CORRELATE_BYPASS", 3, 1, ReadWrite, "When set, the autocorrelation test in the TRNG module is bypassed.">,
    ], "Debug register.">,
    Register<"TRNG_SW_RESET", 0x140, 32, [
      Field<"TRNG_SW_RESET", 0, 1, ReadWrite, "Writing 1 to this register causes an internal RNG reset.">,
    ], "Generate internal SW reset within the RNG block.">,
    Register<"RNG_DEBUG_EN_INPUT", 0x1b4, 32, [
      Field<"RNG_DEBUG_EN", 0, 1, ReadWrite, "* 1 - debug mode is enabled. * 0 - debug mode is disabled">,
    ], "Enable the RNG debug mode">,
    Register<"TRNG_BUSY", 0x1b8, 32, [
      Field<"TRNG_BUSY", 0, 1, Read, "Reflects rng_busy status.">,
    ], "RNG Busy indication.">,
    Register<"RST_BITS_COUNTER", 0x1bc, 32, [
      Field<"RST_BITS_COUNTER", 0, 1, ReadWrite, "Writing any value to this address will reset the bits counter and RNG valid registers. RND_SORCE_ENABLE register must be unset in order for the reset to take place.">,
    ], "Reset the counter of collected bits in the RNG.">,
    Register<"RNG_VERSION", 0x1c0, 32, [
      Field<"EHR_WIDTH_192", 0, 1, Read, "* 1 - 192-bit EHR. * 0 - 128-bit EHR">,
      Field<"CRNGT_EXISTS", 1, 1, Read, "* 1 - Exists. * 0 - Does not exist">,
      Field<"AUTOCORR_EXISTS", 2, 1, Read, "* 1 - Exists. * 0 - Does not exist">,
      Field<"TRNG_TESTS_BYPASS_EN", 3, 1, Read, "* 1 - Exists. * 0 - Does not exist">,
      Field<"PRNG_EXISTS", 4, 1, Read, "* 1 - Exists. * 0 - Does not exist">,
      Field<"KAT_EXISTS", 5, 1, Read, "* 1 - Exists. * 0 - Does not exist">,
      Field<"RESEEDING_EXISTS", 6, 1, Read, "* 1 - Exists. * 0 - Does not exist">,
      Field<"RNG_USE_5_SBOXES", 7, 1, Read, "* 1 - 5 SBOX AES. * 0 - 20 SBOX AES">,
    ], "Displays the version settings of the TRNG.">,
    Register<"RNG_BIST_CNTR_0", 0x1e0, 32, [
      Field<"ROSC_CNTR_VAL", 0, 22, Read, "Reflects the results of RNG BIST counter.">,
    ], "Collected BIST results.">,
    Register<"RNG_BIST_CNTR_1", 0x1e4, 32, [
      Field<"ROSC_CNTR_VAL", 0, 22, Read, "Reflects the results of RNG BIST counter.">,
    ], "Collected BIST results.">,
    Register<"RNG_BIST_CNTR_2", 0x1e8, 32, [
      Field<"ROSC_CNTR_VAL", 0, 22, Read, "Reflects the results of RNG BIST counter.">,
    ], "Collected BIST results.">,
  ];
}

class TRNGInstance<string Name, int Base> : PeripheralInstance<Name, Base, TRNGPeripheral>;
def TRNG : TRNGInstance<"TRNG", 0x400f0000>;

#endif // _PERIPHERALS_TRNG_TD
