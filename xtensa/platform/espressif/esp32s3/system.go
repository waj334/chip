//go:build esp32s3

package esp32s3

import (
	"volatile"

	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32s3/reg/rtc_cntl"
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32s3/reg/timg0"
)

const (
	// Write-protect keys of the watchdog configuration registers.
	wdtWriteKey = 0x50D83AA1
	swdWriteKey = 0x8F1D312A
)

// disableWatchdogs stops the watchdogs the ROM and the bootloader leave
// running: the RTC watchdog, the super watchdog (which can only be fed or
// set to feed itself) and both timer groups' main watchdogs.
func disableWatchdogs() {
	rtc := rtc_cntl.RtcCntl
	rtc.Wdtwprotect.Store(wdtWriteKey)
	rtc.Wdtconfig0.Store(0)
	rtc.Wdtwprotect.Store(0)

	rtc.Swdwprotect.Store(swdWriteKey)
	rtc.Swdconf.StoreBits(rtc_cntl.RegisterSwdconfFieldSwdautofeedenMask)
	rtc.Swdwprotect.Store(0)

	timg0.Timg0.Wdtwprotect.Store(wdtWriteKey)
	timg0.Timg0.Wdtconfig0.Store(0)
	timg0.Timg0.Wdtwprotect.Store(0)

	timg0.Timg1.Wdtwprotect.Store(wdtWriteKey)
	timg0.Timg1.Wdtconfig0.Store(0)
	timg0.Timg1.Wdtwprotect.Store(0)
}

//sigo:extern ets_get_cpu_frequency
func romGetCPUFrequency() uint32

//sigo:extern ets_update_cpu_frequency
func romUpdateCPUFrequency(mhz uint32)

// cpuFrequency returns the core clock in Hz, as the ROM records it (CCOUNT
// counts at this rate).
func cpuFrequency() uint32 {
	return romGetCPUFrequency() * 1_000_000
}

const (
	systemCPUPerConf = 0x600C_0010
	systemSysclkConf = 0x600C_0060
	cpuPeriodSelMask = 3
	cpuPeriodSel160  = 1 // with either PLL frequency (320 or 480 MHz)
	cpuPeriodSel240  = 2 // requires 480 MHz BBPLL (pllFreqSelMask set)
	pllFreqSelMask   = 1 << 2
	socClkSelShift   = 10
	socClkSelMask    = 3
	socClkSelXTAL    = 0
	socClkSelPLL     = 1
	defaultCPUMHz    = 240
	bootloaderCPUMHz = 80

	// Digital & RTC LDO voltage control over the internal analog I2C bus.
	i2cDigReg           = 0x6D
	i2cDigRegHostID     = 1
	i2cDigRegExtRTCDreg = 4 // bits [4:0]
	i2cDigRegExtDigDreg = 6 // bits [4:0]

	// BBPLL analog I2C block and calibration registers (40 MHz XTAL -> 480 MHz).
	i2cBBPLL          = 0x66
	i2cBBPLLHostID    = 1
	i2cBBPLLRefDiv    = 2 // [6:4]=dchgp, [3:0]=div_ref
	i2cBBPLLDiv70     = 3 // [7:0]=div7_0
	i2cBBPLLModeHF    = 4 // full byte 0x6B for 480 MHz
	i2cBBPLLDR13      = 5 // [6:4]=dr3, [2:0]=dr1
	i2cBBPLLDCur      = 6 // [7:6]=dlref, [5:4]=dhref, [2:0]=dcur
	i2cBBPLLVcoDBias  = 9 // [1:0]=dbias
	i2cMstAnaConf0    = 0x6000_E040
	i2cMstBBPLLHigh   = 1 << 2
	i2cMstBBPLLLow    = 1 << 3
	i2cMstBBPLLCalEnd = 1 << 24
	anaConfigReg      = 0x6000_E044
	anaConfigBBPLLDis = 1 << 17

	// LDO slave power-down bits in RTC_CNTL_DATE_REG[18:13]: 0 opens all 6
	// slaves for 240 MHz operation (ESP-IDF DEFAULT_LDO_SLAVE >> (240 / 80)).
	rtcCntlDateReg  = 0x6000_81FC
	rtcSlavePDShift = 13
	rtcSlavePDMask  = 0x3F << rtcSlavePDShift

	// eFuse PVT voltage calibration registers (BLOCK1/BLOCK2).
	efuseBase              = 0x6000_7000
	efuseRdMacSpiSys3      = efuseBase + 0x50
	efuseRdMacSpiSys4      = efuseBase + 0x54
	efuseRdMacSpiSys5      = efuseBase + 0x58
	efuseRdSysPart1Data4   = efuseBase + 0x6C
	efuseDefaultDBias240M  = 28
	kRTCMidMul10000        = 198
	kDigMidMul10000        = 211
	vRTCMidMul10000        = 10181
	vDigMidMul10000        = 10841
)

func signExtend(val uint32, signBit uint) int32 {
	mask := (uint32(1) << signBit) - 1
	if val&(1<<signBit) != 0 {
		return -int32(val & mask)
	}
	return int32(val & mask)
}

// dbias240M computes the eFuse-calibrated digital and RTC LDO bias values for
// 240 MHz operation following ESP-IDF's rtc_set_stored_dbias() formula,
// falling back to the Espressif default (28) on uncalibrated chips.
func dbias240M() (digDBias, rtcDBias uint8) {
	blkMinor := (volatile.LoadUint32(reg32(efuseRdMacSpiSys3)) >> 24) & 0x7
	blkMajor := volatile.LoadUint32(reg32(efuseRdSysPart1Data4)) & 0x3
	if !(blkMajor > 1 || (blkMajor == 1 && blkMinor >= 1) || (blkMajor == 0 && blkMinor == 1)) {
		return efuseDefaultDBias240M, efuseDefaultDBias240M
	}

	w4 := volatile.LoadUint32(reg32(efuseRdMacSpiSys4))
	w5 := volatile.LoadUint32(reg32(efuseRdMacSpiSys5))
	digHVT := (w5 >> 11) & 0x1F
	if digHVT == 0 {
		return efuseDefaultDBias240M, efuseDefaultDBias240M
	}

	kRTC := signExtend((w4>>13)&0x7F, 6)
	kDig := signExtend((w4>>20)&0x7F, 6)
	vRTCBias20 := signExtend(((w5&0x7)<<5)|((w4>>27)&0x1F), 7)
	vDigBias20 := signExtend((w5>>3)&0xFF, 7)

	vRTC20 := int32(vRTCMidMul10000) + vRTCBias20*20
	vDig20 := int32(vDigMidMul10000) + vDigBias20*20
	kRTCReal := int32(kRTCMidMul10000) + kRTC
	kDigReal := int32(kDigMidMul10000) + kDig

	dig1v3 := uint32(15)
	for ; dig1v3 < 31; dig1v3++ {
		if vDig20+kDigReal*(int32(dig1v3)-20) >= 13000 {
			break
		}
	}

	dig := digHVT + 3
	if dig > dig1v3 {
		dig = dig1v3
	}
	vDigTarget := vDig20 + kDigReal*(int32(dig)-20)

	rtc := uint32(15)
	for ; rtc < 31; rtc++ {
		if vRTC20+kRTCReal*(int32(rtc)-20) >= vDigTarget-250 {
			break
		}
	}
	return uint8(dig), uint8(rtc)
}

// configureBBPLL480 switches the CPU temporarily to XTAL, locks BBPLL to
// 480 MHz (assuming the standard 40 MHz ESP32-S3 crystal), and waits for
// self-calibration to complete.
func configureBBPLL480() {
	sysclk := volatile.LoadUint32(reg32(systemSysclkConf))
	volatile.StoreUint32(reg32(systemSysclkConf), sysclk&^(socClkSelMask<<socClkSelShift)|socClkSelXTAL<<socClkSelShift)

	volatile.StoreUint32(reg32(anaConfigReg), volatile.LoadUint32(reg32(anaConfigReg))&^anaConfigBBPLLDis)
	volatile.StoreUint32(reg32(systemCPUPerConf), volatile.LoadUint32(reg32(systemCPUPerConf))|pllFreqSelMask)

	// Start BBPLL self-calibration.
	ana0 := volatile.LoadUint32(reg32(i2cMstAnaConf0))
	volatile.StoreUint32(reg32(i2cMstAnaConf0), (ana0&^i2cMstBBPLLHigh)|i2cMstBBPLLLow)

	// 40 MHz XTAL -> 480 MHz BBPLL (ESP-IDF clk_ll_bbpll_set_config).
	RegI2CWrite(i2cBBPLL, i2cBBPLLHostID, i2cBBPLLModeHF, 7, 0, 0x6B)
	RegI2CWrite(i2cBBPLL, i2cBBPLLHostID, i2cBBPLLRefDiv, 7, 0, (5<<4)|0)
	RegI2CWrite(i2cBBPLL, i2cBBPLLHostID, i2cBBPLLDiv70, 7, 0, 8)
	RegI2CWrite(i2cBBPLL, i2cBBPLLHostID, i2cBBPLLDR13, 2, 0, 0)
	RegI2CWrite(i2cBBPLL, i2cBBPLLHostID, i2cBBPLLDR13, 6, 4, 0)
	RegI2CWrite(i2cBBPLL, i2cBBPLLHostID, i2cBBPLLDCur, 7, 0, (1<<6)|(3<<4)|3)
	RegI2CWrite(i2cBBPLL, i2cBBPLLHostID, i2cBBPLLVcoDBias, 1, 0, 3)

	for volatile.LoadUint32(reg32(i2cMstAnaConf0))&i2cMstBBPLLCalEnd == 0 {
	}
	DelayMicros(10)

	// Stop BBPLL self-calibration.
	ana0 = volatile.LoadUint32(reg32(i2cMstAnaConf0))
	volatile.StoreUint32(reg32(i2cMstAnaConf0), (ana0&^i2cMstBBPLLLow)|i2cMstBBPLLHigh)
}

// raiseCPUClock moves the core from the bootloader's 80 MHz to 240 MHz using
// eFuse-calibrated digital/RTC LDO bias voltages, all 6 LDO slaves enabled,
// and the 480 MHz BBPLL. It runs before the core timer's rate is derived.
func raiseCPUClock() {
	sysclk := volatile.LoadUint32(reg32(systemSysclkConf))
	if sysclk>>socClkSelShift&socClkSelMask != socClkSelPLL || romGetCPUFrequency() != bootloaderCPUMHz {
		return
	}

	// Raise digital and RTC LDO bias voltages and open all 6 LDO slaves
	// before switching to 240 MHz (ESP-IDF rtc_clk_cpu_freq_to_pll_mhz).
	digDBias, rtcDBias := dbias240M()
	RegI2CWrite(i2cDigReg, i2cDigRegHostID, i2cDigRegExtRTCDreg, 4, 0, rtcDBias)
	RegI2CWrite(i2cDigReg, i2cDigRegHostID, i2cDigRegExtDigDreg, 4, 0, digDBias)
	DelayMicros(40)
	volatile.StoreUint32(reg32(rtcCntlDateReg), volatile.LoadUint32(reg32(rtcCntlDateReg))&^rtcSlavePDMask)

	// 240 MHz requires the 480 MHz BBPLL; reconfigure it if the bootloader
	// left the 320 MHz PLL active.
	v := volatile.LoadUint32(reg32(systemCPUPerConf))
	if v&pllFreqSelMask == 0 {
		configureBBPLL480()
		v = volatile.LoadUint32(reg32(systemCPUPerConf))
	}

	volatile.StoreUint32(reg32(systemCPUPerConf), v&^cpuPeriodSelMask|cpuPeriodSel240)
	sysclk = volatile.LoadUint32(reg32(systemSysclkConf))
	volatile.StoreUint32(reg32(systemSysclkConf), sysclk&^(socClkSelMask<<socClkSelShift)|socClkSelPLL<<socClkSelShift)
	romUpdateCPUFrequency(defaultCPUMHz)
}

// System timer: unit 0 counts at 16 MHz from boot, the same count on both
// cores, unlike each core's CCOUNT.
const (
	systimerBase      = 0x6002_3000
	systimerConf      = systimerBase + 0x00
	systimerUnit0Op   = systimerBase + 0x04
	systimerUnit0Hi   = systimerBase + 0x40
	systimerUnit0Lo   = systimerBase + 0x44
	systimerClkEn     = 1 << 31
	systimerUnit0Work = 1 << 30
	systimerUpdate    = 1 << 30
	systimerValid     = 1 << 29

	// SystimerFrequency is the system timer's count rate.
	SystimerFrequency = 16_000_000
)

// startSystimer makes sure unit 0 counts. It only writes registers, so it
// runs in _preinit.
func startSystimer() {
	if !PeriphSystimer.Enabled() {
		clk, rst, mask := PeriphSystimer.regs()
		volatile.StoreUint32(clk, volatile.LoadUint32(clk)|mask)
		volatile.StoreUint32(rst, volatile.LoadUint32(rst)&^mask)
	}
	conf := reg32(systimerConf)
	volatile.StoreUint32(conf, volatile.LoadUint32(conf)|systimerClkEn|systimerUnit0Work)
}

// Ticks returns the system timer count (16 MHz, 52 bits).
func Ticks() uint64 {
	state := Lock()
	volatile.StoreUint32(reg32(systimerUnit0Op), systimerUpdate)
	for volatile.LoadUint32(reg32(systimerUnit0Op))&systimerValid == 0 {
	}
	hi := volatile.LoadUint32(reg32(systimerUnit0Hi))
	lo := volatile.LoadUint32(reg32(systimerUnit0Lo))
	Unlock(state)
	return uint64(hi)<<32 | uint64(lo)
}

// nanotime is the runtime's clock: the system timer, so time keeps step
// with the hardware even when a core misses scheduler ticks while its
// interrupts are masked (lx's default counts ticks).
//
//sigo:export nanotime runtime.nanotime
func nanotime() uint64 {
	return Ticks() * 1000 / (SystimerFrequency / 1_000_000)
}

// Micros returns microseconds since boot from the system timer.
func Micros() uint64 {
	return Ticks() / (SystimerFrequency / 1_000_000)
}

// DelayMicros busy-waits for us microseconds.
func DelayMicros(us uint32) {
	end := Ticks() + uint64(us)*(SystimerFrequency/1_000_000)
	for Ticks() < end {
	}
}

// SystemReset resets the chip (digital system and CPUs) through the RTC
// controller; the bootloader runs again.
func SystemReset() {
	const rtcOptions0 = 0x6000_8000
	const swSysRst = 1 << 31
	volatile.StoreUint32(reg32(rtcOptions0), volatile.LoadUint32(reg32(rtcOptions0))|swSysRst)
	for {
	}
}
