//go:build atsamx5x

package atsamx5x

import (
	"pkg.si-go.dev/chip/arm/cortexm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamx5x/reg/gclk"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamx5x/reg/mclk"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamx5x/reg/nvmctrl"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamx5x/reg/osc32kctrl"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamx5x/reg/oscctrl"
)

const (
	GCLK0 = iota
	GCLK1
	GCLK2
	GCLK3
	GCLK4
	GCLK5
	GCLK6
	GCLK7
	GCLK8
	GCLK9
	GCLK10
	GCLK11
)

// GCLK peripheral channel indices (SAM D5x/E5x Table 14-9).
const (
	GCLK_OSCCTRL_DFLL48     = 0
	GCLK_OSCCTRL_FDPLL0     = 1
	GCLK_OSCCTRL_FDPLL1     = 2
	GCLK_OSCCTRL_FDPLL0_32K = 3
	GCLK_OSCCTRL_FDPLL1_32K = 3
	GCLK_SDHC0_SLOW         = 3
	GCLK_SDHC1_SLOW         = 3
	GCLK_SERCOM0_SLOW       = 3
	GCLK_SERCOM1_SLOW       = 3
	GCLK_SERCOM2_SLOW       = 3
	GCLK_SERCOM3_SLOW       = 3
	GCLK_SERCOM4_SLOW       = 3
	GCLK_SERCOM5_SLOW       = 3
	GCLK_SERCOM6_SLOW       = 3
	GCLK_SERCOM7_SLOW       = 3
	GCLK_EIC                = 4
	GCLK_FREQM_MSR          = 5
	GCLK_FREQM_REF          = 6
	GCLK_SERCOM0_CORE       = 7
	GCLK_SERCOM1_CORE       = 8
	GCLK_TC0                = 9
	GCLK_TC1                = 9
	GCLK_USB                = 10
	GCLK_EVSYS0             = 11
	GCLK_EVSYS1             = 12
	GCLK_EVSYS2             = 13
	GCLK_EVSYS3             = 14
	GCLK_EVSYS4             = 15
	GCLK_EVSYS5             = 16
	GCLK_EVSYS6             = 17
	GCLK_EVSYS7             = 18
	GCLK_EVSYS8             = 19
	GCLK_EVSYS9             = 20
	GCLK_EVSYS10            = 21
	GCLK_EVSYS11            = 22
	GCLK_SERCOM2_CORE       = 23
	GCLK_SERCOM3_CORE       = 24
	GCLK_TCC0               = 25
	GCLK_TCC1               = 25
	GCLK_TC2                = 26
	GCLK_TC3                = 26
	GCLK_CAN0               = 27
	GCLK_CAN1               = 28
	GCLK_TCC2               = 29
	GCLK_TCC3               = 29
	GCLK_TC4                = 30
	GCLK_TC5                = 30
	GCLK_PDEC               = 31
	GCLK_AC                 = 32
	GCLK_CCL                = 33
	GCLK_SERCOM4_CORE       = 34
	GCLK_SERCOM5_CORE       = 35
	GCLK_SERCOM6_CORE       = 36
	GCLK_SERCOM7_CORE       = 37
	GCLK_TCC4               = 38
	GCLK_TC6                = 39
	GCLK_TC7                = 39
	GCLK_ADC0               = 40
	GCLK_ADC1               = 41
	GCLK_DAC                = 42
	GCLK_I2S0               = 43
	GCLK_I2S1               = 44
	GCLK_SDHC0              = 45
	GCLK_SDHC1              = 46
	GCLK_CM4_TRACE          = 47
)

var (
	SercomRefFrequency uint32 = 60_000_000
	Gclk0Frequency     uint32 = 120_000_000
)

func init() {
	// Reset default on SAMD5x/E5x is 48 MHz open-loop DFLL48M until DefaultClocks runs.
	cortexm.SysTickFrequency = 48_000_000
	// SAMD5x/E5x implements the top 3 priority bits [7:5].
	cortexm.IrqPriorityMask = 0xE0
}

func DefaultClocks() {
	state := cortexm.DisableInterrupts()

	// Ensure automatic NVM wait states are enabled before raising GCLK0 to 120 MHz.
	nvmctrl.Nvmctrl.Ctrla.SetAutows(true)

	// Enable core APB clocks.
	mclk.Mclk.Apbamask.SetOscctrl(true)
	mclk.Mclk.Apbamask.SetGclk(true)
	mclk.Mclk.Apbamask.SetOsc32kctrl(true)
	mclk.Mclk.Apbbmask.SetPort(true)
	mclk.Mclk.Apbamask.SetEic(true)

	// Attempt to start external 32.768 kHz crystal (XOSC32K); fall back to OSCULP32K
	// if no external crystal is populated.
	osc32kctrl.Osc32kctrl.Xosc32k.SetEnable(false)
	osc32kctrl.Osc32kctrl.Xosc32k.SetCgm(osc32kctrl.RegisterXosc32kFieldCgmEnumXt)
	osc32kctrl.Osc32kctrl.Xosc32k.SetXtalen(true)
	osc32kctrl.Osc32kctrl.Xosc32k.SetEn32k(true)
	osc32kctrl.Osc32kctrl.Xosc32k.SetOndemand(false)
	osc32kctrl.Osc32kctrl.Xosc32k.SetRunstdby(true)
	osc32kctrl.Osc32kctrl.Xosc32k.SetStartup(osc32kctrl.RegisterXosc32kFieldStartupEnumCycle2048)
	osc32kctrl.Osc32kctrl.Xosc32k.SetEnable(true)

	xosc32kReady := false
	const xosc32kMaxSpin = 1_000_000
	for i := 0; i < xosc32kMaxSpin; i++ {
		if osc32kctrl.Osc32kctrl.Status.GetXosc32krdy() {
			xosc32kReady = true
			break
		}
	}
	if xosc32kReady {
		osc32kctrl.Osc32kctrl.Rtcctrl.SetRtcsel(osc32kctrl.RegisterRtcctrlFieldRtcselEnumXosc32k)
	} else {
		osc32kctrl.Osc32kctrl.Xosc32k.SetEnable(false)
		osc32kctrl.Osc32kctrl.Rtcctrl.SetRtcsel(osc32kctrl.RegisterRtcctrlFieldRtcselEnumUlp32k)
	}

	// Ensure DFLL48M is enabled and running continuously (48 MHz).
	oscctrl.Oscctrl.Dfllctrla.SetOndemand(false)
	for oscctrl.Oscctrl.Dfllsync.GetEnable() {
	}
	oscctrl.Oscctrl.Dfllctrla.SetEnable(true)
	for oscctrl.Oscctrl.Dfllsync.GetEnable() {
	}
	for !oscctrl.Oscctrl.Status.GetDfllrdy() {
	}

	// Set up GCLK2 = 1 MHz (DFLL48M / 48) as FDPLL0 reference.
	gclk.Gclk.Genctrl[GCLK2].SetDiv(48)
	for gclk.Gclk.Syncbusy.GetGenctrl()&gclk.RegisterSyncbusyFieldGenctrlEnumGclk2 != 0 {
	}
	gclk.Gclk.Genctrl[GCLK2].SetSrc(gclk.RegisterGenctrlFieldSrcEnumDfll)
	for gclk.Gclk.Syncbusy.GetGenctrl()&gclk.RegisterSyncbusyFieldGenctrlEnumGclk2 != 0 {
	}
	gclk.Gclk.Genctrl[GCLK2].SetGenen(true)
	for gclk.Gclk.Syncbusy.GetGenctrl()&gclk.RegisterSyncbusyFieldGenctrlEnumGclk2 != 0 {
	}

	// Route GCLK2 (1 MHz) into FDPLL0 and lock FDPLL0 at 120 MHz (LDR = 119 -> 1 MHz * 120).
	gclk.Gclk.Pchctrl[GCLK_OSCCTRL_FDPLL0].SetChen(false)
	for gclk.Gclk.Pchctrl[GCLK_OSCCTRL_FDPLL0].GetChen() {
	}
	gclk.Gclk.Pchctrl[GCLK_OSCCTRL_FDPLL0].SetGen(gclk.RegisterPchctrlFieldGenEnumGclk2)
	gclk.Gclk.Pchctrl[GCLK_OSCCTRL_FDPLL0].SetChen(true)
	for !gclk.Gclk.Pchctrl[GCLK_OSCCTRL_FDPLL0].GetChen() {
	}

	dpll0 := &oscctrl.Oscctrl.Dpll[0]
	dpll0.Dpllctrla.SetEnable(false)
	for dpll0.Dpllsyncbusy.GetEnable() {
	}
	dpll0.Dpllctrlb.SetRefclk(oscctrl.RegisterDpllctrlbFieldRefclkEnumGclk)
	dpll0.Dpllctrlb.SetLtime(oscctrl.RegisterDpllctrlbFieldLtimeEnumDefault)
	dpll0.Dpllctrlb.SetFilter(oscctrl.RegisterDpllctrlbFieldFilterEnumFilter1)
	dpll0.Dpllratio.SetLdrfrac(0)
	dpll0.Dpllratio.SetLdr(119)
	for dpll0.Dpllsyncbusy.GetDpllratio() {
	}
	dpll0.Dpllctrla.SetOndemand(false)
	dpll0.Dpllctrla.SetRunstdby(true)
	dpll0.Dpllctrla.SetEnable(true)
	for dpll0.Dpllsyncbusy.GetEnable() {
	}
	for !dpll0.Dpllstatus.GetClkrdy() || !dpll0.Dpllstatus.GetLock() {
	}

	mclk.Mclk.Cpudiv.SetDiv(mclk.RegisterCpudivFieldDivEnumDiv1)
	for !mclk.Mclk.Intflag.GetCkrdy() {
	}

	// GCLK0 = 120 MHz (FDPLL0 / 1).
	gclk.Gclk.Genctrl[GCLK0].SetRunstdby(true)
	for gclk.Gclk.Syncbusy.GetGenctrl()&gclk.RegisterSyncbusyFieldGenctrlEnumGclk0 != 0 {
	}
	gclk.Gclk.Genctrl[GCLK0].SetSrc(gclk.RegisterGenctrlFieldSrcEnumDpll0)
	for gclk.Gclk.Syncbusy.GetGenctrl()&gclk.RegisterSyncbusyFieldGenctrlEnumGclk0 != 0 {
	}
	gclk.Gclk.Genctrl[GCLK0].SetDiv(1)
	for gclk.Gclk.Syncbusy.GetGenctrl()&gclk.RegisterSyncbusyFieldGenctrlEnumGclk0 != 0 {
	}
	gclk.Gclk.Genctrl[GCLK0].SetDivsel(gclk.RegisterGenctrlFieldDivselEnumDiv1)
	for gclk.Gclk.Syncbusy.GetGenctrl()&gclk.RegisterSyncbusyFieldGenctrlEnumGclk0 != 0 {
	}
	gclk.Gclk.Genctrl[GCLK0].SetGenen(true)
	for gclk.Gclk.Syncbusy.GetGenctrl()&gclk.RegisterSyncbusyFieldGenctrlEnumGclk0 != 0 {
	}

	// GCLK1 = 60 MHz (FDPLL0 / 2).
	gclk.Gclk.Genctrl[GCLK1].SetRunstdby(true)
	for gclk.Gclk.Syncbusy.GetGenctrl()&gclk.RegisterSyncbusyFieldGenctrlEnumGclk1 != 0 {
	}
	gclk.Gclk.Genctrl[GCLK1].SetSrc(gclk.RegisterGenctrlFieldSrcEnumDpll0)
	for gclk.Gclk.Syncbusy.GetGenctrl()&gclk.RegisterSyncbusyFieldGenctrlEnumGclk1 != 0 {
	}
	gclk.Gclk.Genctrl[GCLK1].SetDiv(2)
	for gclk.Gclk.Syncbusy.GetGenctrl()&gclk.RegisterSyncbusyFieldGenctrlEnumGclk1 != 0 {
	}
	gclk.Gclk.Genctrl[GCLK1].SetDivsel(gclk.RegisterGenctrlFieldDivselEnumDiv1)
	for gclk.Gclk.Syncbusy.GetGenctrl()&gclk.RegisterSyncbusyFieldGenctrlEnumGclk1 != 0 {
	}
	gclk.Gclk.Genctrl[GCLK1].SetGenen(true)
	for gclk.Gclk.Syncbusy.GetGenctrl()&gclk.RegisterSyncbusyFieldGenctrlEnumGclk1 != 0 {
	}

	// Route GCLK0 to EIC.
	enablePchClock(GCLK_EIC, gclk.RegisterPchctrlFieldGenEnumGclk0)

	// Route GCLK1 (60 MHz) to SERCOM0..SERCOM7 and CAN0..CAN1 peripheral clocks.
	gclk1Channels := [10]int{
		GCLK_SERCOM0_CORE,
		GCLK_SERCOM1_CORE,
		GCLK_SERCOM2_CORE,
		GCLK_SERCOM3_CORE,
		GCLK_SERCOM4_CORE,
		GCLK_SERCOM5_CORE,
		GCLK_SERCOM6_CORE,
		GCLK_SERCOM7_CORE,
		GCLK_CAN0,
		GCLK_CAN1,
	}
	for _, ch := range gclk1Channels {
		enablePchClock(ch, gclk.RegisterPchctrlFieldGenEnumGclk1)
	}

	Gclk0Frequency = 120_000_000
	SercomRefFrequency = 60_000_000
	cortexm.UpdateSysTickFrequency(Gclk0Frequency)

	cortexm.EnableInterrupts(state)
}

func enablePchClock(channel int, gen gclk.RegisterPchctrlFieldGenEnumType) {
	gclk.Gclk.Pchctrl[channel].SetChen(false)
	for gclk.Gclk.Pchctrl[channel].GetChen() {
	}
	gclk.Gclk.Pchctrl[channel].SetGen(gen)
	gclk.Gclk.Pchctrl[channel].SetChen(true)
	for !gclk.Gclk.Pchctrl[channel].GetChen() {
	}
}
