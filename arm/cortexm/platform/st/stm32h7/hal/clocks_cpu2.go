//go:build stm32h7 && cortexm4

package hal

import "pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7/reg/rcc"

// ConfigureClocks does nothing on the Cortex-M4. The Cortex-M7 image owns the
// clock tree and programs it before releasing the Cortex-M4 (BootCM4), so a
// Cortex-M4 image only publishes the frequencies, with SetDefaultFrequencies
// or PublishClockConfig.
func ConfigureClocks() {}

// ApplyClockConfig does nothing on the Cortex-M4; Cortex-M7 owns the clock tree.
func ApplyClockConfig(ClockConfig) {}

// CoreFrequencyHz returns the clock of the core running this image. The
// Cortex-M4 runs on rcc_c2_ck, which is HCLK (the HPRE output), not CPU1's
// sys_d1cpre_ck.
func CoreFrequencyHz() uint64 { return HpreFrequencyHz }

// EnableAHB1Clock enables peripheral clocks in RCC_C2_AHB1ENR for CPU2.
func EnableAHB1Clock(mask uint32) {
	rcc.Rcc.C2ahb1enr.StoreBits(mask)
	_ = rcc.Rcc.C2ahb1enr.Load()
}

// DisableAHB1Clock disables peripheral clocks in RCC_C2_AHB1ENR for CPU2.
func DisableAHB1Clock(mask uint32) {
	rcc.Rcc.C2ahb1enr.ClearBits(mask)
	_ = rcc.Rcc.C2ahb1enr.Load()
}

// EnableAHB4Clock enables peripheral clocks in RCC_C2_AHB4ENR for CPU2.
func EnableAHB4Clock(mask uint32) {
	rcc.Rcc.C2ahb4enr.StoreBits(mask)
	_ = rcc.Rcc.C2ahb4enr.Load()
}

// DisableAHB4Clock disables peripheral clocks in RCC_C2_AHB4ENR for CPU2.
func DisableAHB4Clock(mask uint32) {
	rcc.Rcc.C2ahb4enr.ClearBits(mask)
	_ = rcc.Rcc.C2ahb4enr.Load()
}

// EnableAPB1LClock enables peripheral clocks in RCC_C2_APB1LENR for CPU2.
func EnableAPB1LClock(mask uint32) {
	rcc.Rcc.C2apb1lenr.StoreBits(mask)
	_ = rcc.Rcc.C2apb1lenr.Load()
}

// DisableAPB1LClock disables peripheral clocks in RCC_C2_APB1LENR for CPU2.
func DisableAPB1LClock(mask uint32) {
	rcc.Rcc.C2apb1lenr.ClearBits(mask)
	_ = rcc.Rcc.C2apb1lenr.Load()
}
