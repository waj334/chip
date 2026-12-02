//go:build atsamd21

package atsamd21

import (
	"unsafe"

	"pkg.si-go.dev/chip/arm/cortexm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamd21/reg/gclk"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamd21/reg/nvmctrl"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamd21/reg/pm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamd21/reg/sysctrl"
)

var (
	SercomRefFrequency uint32 = 48_000_000
	Gclk0Frequency     uint32 = 48_000_000
)

func init() {
	// Reset default on ATSAMD21 is OSC8M prescaled to 1 MHz until DefaultClocks runs.
	cortexm.SysTickFrequency = 1_000_000
	// Cortex-M0+ implements the top 2 priority bits [7:6].
	cortexm.IrqPriorityMask = 0xC0
}

func DefaultClocks() {
	state := cortexm.DisableInterrupts()

	// Set flash wait states for 48 MHz operation (1 wait state = HALF).
	nvmctrl.Nvmctrl.Ctrlb.SetRws(nvmctrl.RegisterCtrlbFieldRwsEnumHalf)

	useXosc32k := initSYSCTRL()
	initGCLK3()
	initGCLK1(useXosc32k)
	initDFLL()
	initGCLK0()
	initPM()
	initSERCOMCLK()

	Gclk0Frequency = 48_000_000
	SercomRefFrequency = 48_000_000
	cortexm.UpdateSysTickFrequency(Gclk0Frequency)

	cortexm.EnableInterrupts(state)
}

func initSYSCTRL() bool {
	// Configure OSC8M at 8 MHz (prescaler /1).
	var osc8m sysctrl.RegisterOsc8mType
	osc8m.SetPresc(sysctrl.RegisterOsc8mFieldPrescEnumV_0)
	osc8m.SetOndemand(false)
	osc8m.SetEnable(true)
	sysctrl.Sysctrl.Osc8m = osc8m
	for !sysctrl.Sysctrl.Pclksr.GetOsc8mrdy() {
	}

	// Attempt to start external 32.768 kHz crystal (XOSC32K); fall back to
	// factory-calibrated internal OSC32K if no crystal responds within timeout.
	sysctrl.Sysctrl.Xosc32k.SetEnable(false)
	var xosc32k sysctrl.RegisterXosc32kType
	xosc32k.SetStartup(sysctrl.RegisterXosc32kFieldStartupEnumCycle2048)
	xosc32k.SetOndemand(false)
	xosc32k.SetRunstdby(false)
	xosc32k.SetAampen(false)
	xosc32k.SetEn32k(true)
	xosc32k.SetXtalen(true)
	sysctrl.Sysctrl.Xosc32k = xosc32k
	sysctrl.Sysctrl.Xosc32k.SetEnable(true)

	const xosc32kMaxSpin = 500_000
	for i := 0; i < xosc32kMaxSpin; i++ {
		if sysctrl.Sysctrl.Pclksr.GetXosc32krdy() {
			return true
		}
	}

	// Fall back to internal 32.768 kHz oscillator using NVM OTP4 factory calibration.
	sysctrl.Sysctrl.Xosc32k.SetEnable(false)
	otp4Word1 := *(*uint32)(unsafe.Pointer(uintptr(0x00806024)))
	osc32kCal := uint8((otp4Word1 >> 6) & 0x7F)

	var osc32k sysctrl.RegisterOsc32kType
	osc32k.SetCalib(osc32kCal)
	osc32k.SetStartup(sysctrl.RegisterOsc32kFieldStartupEnumCycle130)
	osc32k.SetOndemand(false)
	osc32k.SetEn32k(true)
	sysctrl.Sysctrl.Osc32k = osc32k
	sysctrl.Sysctrl.Osc32k.SetEnable(true)
	for !sysctrl.Sysctrl.Pclksr.GetOsc32krdy() {
	}
	return false
}

func initGCLK0() {
	var gendiv0 gclk.RegisterGendivType
	gendiv0.SetDiv(1)
	gendiv0.SetId(0)
	gclk.Gclk.Gendiv = gendiv0

	var genctrl0 gclk.RegisterGenctrlType
	genctrl0.SetIdc(true)
	genctrl0.SetSrc(gclk.RegisterGenctrlFieldSrcEnumDfll48m)
	genctrl0.SetGenen(true)
	genctrl0.SetId(0)
	gclk.Gclk.Genctrl = genctrl0
	for gclk.Gclk.Status.GetSyncbusy() {
	}
}

func initGCLK1(useXosc32k bool) {
	var gendiv1 gclk.RegisterGendivType
	gendiv1.SetId(1)
	gendiv1.SetDiv(1)
	gclk.Gclk.Gendiv = gendiv1

	var genctrl1 gclk.RegisterGenctrlType
	genctrl1.SetId(1)
	genctrl1.SetGenen(true)
	genctrl1.SetIdc(true)
	if useXosc32k {
		genctrl1.SetSrc(gclk.RegisterGenctrlFieldSrcEnumXosc32k)
	} else {
		genctrl1.SetSrc(gclk.RegisterGenctrlFieldSrcEnumOsc32k)
	}
	gclk.Gclk.Genctrl = genctrl1
	for gclk.Gclk.Status.GetSyncbusy() {
	}
}

func initGCLK3() {
	var gendiv3 gclk.RegisterGendivType
	gendiv3.SetDiv(1)
	gendiv3.SetId(3)
	gclk.Gclk.Gendiv = gendiv3

	var genctrl3 gclk.RegisterGenctrlType
	genctrl3.SetRunstdby(false)
	genctrl3.SetDivsel(gclk.RegisterGenctrlFieldDivselEnumDiv1)
	genctrl3.SetOe(false)
	genctrl3.SetOov(false)
	genctrl3.SetIdc(true)
	genctrl3.SetSrc(gclk.RegisterGenctrlFieldSrcEnumOsc8m)
	genctrl3.SetGenen(true)
	genctrl3.SetId(3)
	gclk.Gclk.Genctrl = genctrl3
	for gclk.Gclk.Status.GetSyncbusy() {
	}
}

func initDFLL() {
	// Errata 1.2.1: clear ONDEMAND before configuring DFLL48M.
	sysctrl.Sysctrl.Dfllctrl.SetOndemand(false)
	for !sysctrl.Sysctrl.Pclksr.GetDfllrdy() {
	}

	// Load DFLL48M coarse factory calibration value from NVM OTP4.
	dfll48Calib := *(*uint32)(unsafe.Pointer(uintptr(0x00806024)))
	coarse := uint8((dfll48Calib >> 26) & 0x3F)
	if coarse == 0x3F {
		coarse = 0x1F
	}

	var dfllval sysctrl.RegisterDfllvalType
	dfllval.SetCoarse(coarse)
	dfllval.SetFine(512)
	sysctrl.Sysctrl.Dfllval = dfllval
	for !sysctrl.Sysctrl.Pclksr.GetDfllrdy() {
	}

	// Route GCLK1 (32.768 kHz) as DFLL48M reference clock.
	var clkctrl gclk.RegisterClkctrlType
	clkctrl.SetId(gclk.RegisterClkctrlFieldIdEnumDfll48)
	clkctrl.SetGen(gclk.RegisterClkctrlFieldGenEnumGclk1)
	clkctrl.SetClken(true)
	gclk.Gclk.Clkctrl = clkctrl
	for gclk.Gclk.Status.GetSyncbusy() {
	}

	// Closed-loop multiplier: 32768 Hz * 1464 ~= 47.972 MHz (or 1465 ~= 48.005 MHz).
	var dfllmul sysctrl.RegisterDfllmulType
	dfllmul.SetCstep(1)
	dfllmul.SetFstep(1)
	dfllmul.SetMul(1465)
	sysctrl.Sysctrl.Dfllmul = dfllmul
	for !sysctrl.Sysctrl.Pclksr.GetDfllrdy() {
	}

	var dfllctrl sysctrl.RegisterDfllctrlType
	dfllctrl.SetMode(true)
	dfllctrl.SetEnable(true)
	sysctrl.Sysctrl.Dfllctrl = dfllctrl
	for !sysctrl.Sysctrl.Pclksr.GetDflllckc() || !sysctrl.Sysctrl.Pclksr.GetDflllckf() {
	}
}

func initPM() {
	pm.Pm.Cpusel.SetCpudiv(pm.RegisterCpuselFieldCpudivEnumDiv1)
	pm.Pm.Apbasel.SetApbadiv(pm.RegisterApbaselFieldApbadivEnumDiv1)
	pm.Pm.Apbbsel.SetApbbdiv(pm.RegisterApbbselFieldApbbdivEnumDiv1)
	pm.Pm.Apbcsel.SetApbcdiv(pm.RegisterApbcselFieldApbcdivEnumDiv1)
}

func initSERCOMCLK() {
	var clkctrl gclk.RegisterClkctrlType
	clkctrl.SetGen(gclk.RegisterClkctrlFieldGenEnumGclk0)
	clkctrl.SetClken(true)

	ids := [6]gclk.RegisterClkctrlFieldIdEnumType{
		gclk.RegisterClkctrlFieldIdEnumSercom0_core,
		gclk.RegisterClkctrlFieldIdEnumSercom1_core,
		gclk.RegisterClkctrlFieldIdEnumSercom2_core,
		gclk.RegisterClkctrlFieldIdEnumSercom3_core,
		gclk.RegisterClkctrlFieldIdEnumSercom4_core,
		gclk.RegisterClkctrlFieldIdEnumSercom5_core,
	}
	for _, id := range ids {
		clkctrl.SetId(id)
		gclk.Gclk.Clkctrl = clkctrl
		for gclk.Gclk.Status.GetSyncbusy() {
		}
	}
}
