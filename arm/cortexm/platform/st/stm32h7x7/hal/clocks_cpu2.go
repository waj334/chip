//go:build stm32h7x7 && cortexm4

package hal

// ConfigureClocks does nothing on the Cortex-M4. The Cortex-M7 image owns the
// clock tree and programs it before releasing the Cortex-M4 (BootCM4), so a
// Cortex-M4 image only publishes the frequencies, with SetDefaultFrequencies
// or its own equivalent.
func ConfigureClocks() {}

// CoreFrequencyHz returns the clock of the core running this image. The
// Cortex-M4 runs on rcc_c2_ck, which is HCLK (the HPRE output), not CPU1's
// sys_d1cpre_ck.
func CoreFrequencyHz() uint64 { return HpreFrequencyHz }
