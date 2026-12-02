//go:build atsamx5x

package pin

import (
	"pkg.si-go.dev/chip/arm/cortexm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamx5x"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamx5x/reg/eic"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamx5x/reg/gclk"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamx5x/reg/mclk"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamx5x/reg/port"
	corehal "pkg.si-go.dev/chip/core/hal"
	corepin "pkg.si-go.dev/chip/core/hal/pin"
)

type Pin uint32

var _ corepin.Pin[Pin] = Pin(0)

const (
	SERCOM0 Pin = 0x0000_0000
	SERCOM1 Pin = 0x1000_0000
	SERCOM2 Pin = 0x2000_0000
	SERCOM3 Pin = 0x3000_0000
	SERCOM4 Pin = 0x4000_0000
	SERCOM5 Pin = 0x5000_0000
	SERCOM6 Pin = 0x6000_0000
	SERCOM7 Pin = 0x7000_0000

	PAD0 Pin = 0x0000_0000
	PAD1 Pin = 0x0100_0000
	PAD2 Pin = 0x0200_0000
	PAD3 Pin = 0x0300_0000

	AltSERCOM0 Pin = 0x0000_0000
	AltSERCOM1 Pin = 0x0010_0000
	AltSERCOM2 Pin = 0x0020_0000
	AltSERCOM3 Pin = 0x0030_0000
	AltSERCOM4 Pin = 0x0040_0000
	AltSERCOM5 Pin = 0x0050_0000
	AltSERCOM6 Pin = 0x0060_0000
	AltSERCOM7 Pin = 0x0070_0000

	AltPAD0 Pin = 0x0000_0000
	AltPAD1 Pin = 0x0001_0000
	AltPAD2 Pin = 0x0002_0000
	AltPAD3 Pin = 0x0003_0000

	NoPAD Pin = 0xFF00_0000
	NoALT Pin = 0x00FF_0000
	NoPin Pin = 0
)

// Pin group 0 (PA)
const (
	PA00 Pin = 0x0000_0000 | NoPAD | AltPAD0 | AltSERCOM1
	PA01 Pin = 0x0000_0001 | NoPAD | AltPAD1 | AltSERCOM1
	PA02 Pin = 0x0000_0002 | NoPAD | NoALT
	PA03 Pin = 0x0000_0003 | NoPAD | NoALT
	PA04 Pin = 0x0000_0004 | AltPAD0 | AltSERCOM0 | NoPAD
	PA05 Pin = 0x0000_0005 | AltPAD1 | AltSERCOM0 | NoPAD
	PA06 Pin = 0x0000_0006 | AltPAD2 | AltSERCOM0 | NoPAD
	PA07 Pin = 0x0000_0007 | AltPAD3 | AltSERCOM0 | NoPAD
	PA08 Pin = 0x0000_0008 | PAD0 | SERCOM0 | AltPAD1 | AltSERCOM2
	PA09 Pin = 0x0000_0009 | PAD1 | SERCOM0 | AltPAD0 | AltSERCOM2
	PA10 Pin = 0x0000_000A | PAD2 | SERCOM0 | AltPAD2 | AltSERCOM2
	PA11 Pin = 0x0000_000B | PAD3 | SERCOM0 | AltPAD3 | AltSERCOM2
	PA12 Pin = 0x0000_000C | PAD0 | SERCOM2 | AltPAD1 | AltSERCOM4
	PA13 Pin = 0x0000_000D | PAD1 | SERCOM2 | AltPAD0 | AltSERCOM4
	PA14 Pin = 0x0000_000E | PAD2 | SERCOM2 | AltPAD2 | AltSERCOM4
	PA15 Pin = 0x0000_000F | PAD3 | SERCOM2 | AltPAD3 | AltSERCOM4
	PA16 Pin = 0x0000_0010 | PAD0 | SERCOM1 | AltPAD1 | AltSERCOM3
	PA17 Pin = 0x0000_0011 | PAD1 | SERCOM1 | AltPAD0 | AltSERCOM3
	PA18 Pin = 0x0000_0012 | PAD2 | SERCOM1 | AltPAD2 | AltSERCOM3
	PA19 Pin = 0x0000_0013 | PAD3 | SERCOM1 | AltPAD3 | AltSERCOM3
	PA20 Pin = 0x0000_0014 | PAD2 | SERCOM5 | AltPAD2 | AltSERCOM3
	PA21 Pin = 0x0000_0015 | PAD3 | SERCOM5 | AltPAD3 | AltSERCOM3
	PA22 Pin = 0x0000_0016 | PAD0 | SERCOM3 | AltPAD1 | AltSERCOM5
	PA23 Pin = 0x0000_0017 | PAD1 | SERCOM3 | AltPAD0 | AltSERCOM5
	PA24 Pin = 0x0000_0018 | PAD2 | SERCOM3 | AltPAD2 | AltSERCOM5
	PA25 Pin = 0x0000_0019 | PAD3 | SERCOM3 | AltPAD3 | AltSERCOM5
	PA26 Pin = 0x0000_001A | NoPAD | NoALT
	PA27 Pin = 0x0000_001B | NoPAD | NoALT
	PA28 Pin = 0x0000_001C | NoPAD | NoALT
	PA29 Pin = 0x0000_001D | NoPAD | NoALT
	PA30 Pin = 0x0000_001E | PAD2 | SERCOM7 | AltPAD2 | AltSERCOM1
	PA31 Pin = 0x0000_001F | PAD3 | SERCOM7 | AltPAD3 | AltSERCOM1
)

// Pin group 1 (PB)
const (
	PB00 Pin = 0x0000_0100 | AltPAD2 | AltSERCOM5 | NoPAD
	PB01 Pin = 0x0000_0101 | AltPAD3 | AltSERCOM5 | NoPAD
	PB02 Pin = 0x0000_0102 | AltPAD0 | AltSERCOM5 | NoPAD
	PB03 Pin = 0x0000_0103 | AltPAD1 | AltSERCOM5 | NoPAD
	PB04 Pin = 0x0000_0104 | NoPAD | NoALT
	PB05 Pin = 0x0000_0105 | NoPAD | NoALT
	PB06 Pin = 0x0000_0106 | NoPAD | NoALT
	PB07 Pin = 0x0000_0107 | NoPAD | NoALT
	PB08 Pin = 0x0000_0108 | AltPAD0 | AltSERCOM4 | NoPAD
	PB09 Pin = 0x0000_0109 | AltPAD1 | AltSERCOM4 | NoPAD
	PB10 Pin = 0x0000_010A | AltPAD2 | AltSERCOM4 | NoPAD
	PB11 Pin = 0x0000_010B | AltPAD3 | AltSERCOM4 | NoPAD
	PB12 Pin = 0x0000_010C | PAD0 | SERCOM4 | NoALT
	PB13 Pin = 0x0000_010D | PAD1 | SERCOM4 | NoALT
	PB14 Pin = 0x0000_010E | PAD2 | SERCOM4 | NoALT
	PB15 Pin = 0x0000_010F | PAD3 | SERCOM4 | NoALT
	PB16 Pin = 0x0000_0110 | PAD0 | SERCOM5 | NoALT
	PB17 Pin = 0x0000_0111 | PAD1 | SERCOM5 | NoALT
	PB18 Pin = 0x0000_0112 | PAD2 | SERCOM5 | AltPAD2 | AltSERCOM7
	PB19 Pin = 0x0000_0113 | PAD3 | SERCOM5 | AltPAD3 | AltSERCOM7
	PB20 Pin = 0x0000_0114 | PAD0 | SERCOM3 | AltPAD1 | AltSERCOM7
	PB21 Pin = 0x0000_0115 | PAD1 | SERCOM3 | AltPAD0 | AltSERCOM7
	PB22 Pin = 0x0000_0116 | PAD2 | SERCOM1 | AltPAD2 | AltSERCOM5
	PB23 Pin = 0x0000_0117 | PAD3 | SERCOM1 | AltPAD3 | AltSERCOM5
	PB24 Pin = 0x0000_0118 | PAD0 | SERCOM0 | AltPAD1 | AltSERCOM2
	PB25 Pin = 0x0000_0119 | PAD1 | SERCOM0 | AltPAD0 | AltSERCOM2
	PB26 Pin = 0x0000_011A | PAD2 | SERCOM2 | AltPAD2 | AltSERCOM4
	PB27 Pin = 0x0000_011B | PAD3 | SERCOM2 | AltPAD3 | AltSERCOM4
	PB28 Pin = 0x0000_011C | PAD0 | SERCOM2 | AltPAD1 | AltSERCOM4
	PB29 Pin = 0x0000_011D | PAD1 | SERCOM2 | AltPAD0 | AltSERCOM4
	PB30 Pin = 0x0000_011E | PAD0 | SERCOM7 | AltPAD1 | AltSERCOM5
	PB31 Pin = 0x0000_011F | PAD1 | SERCOM7 | AltPAD0 | AltSERCOM5
)

// Pin group 2 (PC)
const (
	PC00 Pin = 0x0000_0200 | NoPAD | NoALT
	PC01 Pin = 0x0000_0201 | NoPAD | NoALT
	PC02 Pin = 0x0000_0202 | NoPAD | NoALT
	PC03 Pin = 0x0000_0203 | NoPAD | NoALT
	PC04 Pin = 0x0000_0204 | PAD0 | SERCOM6 | NoALT
	PC05 Pin = 0x0000_0205 | PAD1 | SERCOM6 | NoALT
	PC06 Pin = 0x0000_0206 | PAD2 | SERCOM6 | NoALT
	PC07 Pin = 0x0000_0207 | PAD3 | SERCOM6 | NoALT
	PC08 Pin = 0x0000_0208 | NoPAD | NoALT
	PC09 Pin = 0x0000_0209 | NoPAD | NoALT
	PC10 Pin = 0x0000_020A | PAD2 | SERCOM6 | AltPAD2 | AltSERCOM7
	PC11 Pin = 0x0000_020B | PAD3 | SERCOM6 | AltPAD3 | AltSERCOM7
	PC12 Pin = 0x0000_020C | PAD0 | SERCOM7 | AltPAD1 | AltSERCOM6
	PC13 Pin = 0x0000_020D | PAD1 | SERCOM7 | AltPAD0 | AltSERCOM6
	PC14 Pin = 0x0000_020E | PAD2 | SERCOM7 | AltPAD2 | AltSERCOM6
	PC15 Pin = 0x0000_020F | PAD3 | SERCOM7 | AltPAD3 | AltSERCOM6
	PC16 Pin = 0x0000_0210 | PAD0 | SERCOM6 | AltPAD1 | AltSERCOM0
	PC17 Pin = 0x0000_0211 | PAD1 | SERCOM6 | AltPAD0 | AltSERCOM0
	PC18 Pin = 0x0000_0212 | PAD2 | SERCOM6 | AltPAD2 | AltSERCOM0
	PC19 Pin = 0x0000_0213 | PAD3 | SERCOM6 | AltPAD3 | AltSERCOM0
	PC20 Pin = 0x0000_0214 | NoPAD | NoALT
	PC21 Pin = 0x0000_0215 | NoPAD | NoALT
	PC22 Pin = 0x0000_0216 | PAD0 | SERCOM1 | AltPAD1 | AltSERCOM3
	PC23 Pin = 0x0000_0217 | PAD1 | SERCOM1 | AltPAD0 | AltSERCOM3
	PC24 Pin = 0x0000_0218 | PAD2 | SERCOM0 | AltPAD2 | AltSERCOM2
	PC25 Pin = 0x0000_0219 | PAD3 | SERCOM0 | AltPAD3 | AltSERCOM2
	PC26 Pin = 0x0000_021A | NoPAD | NoALT
	PC27 Pin = 0x0000_021B | PAD0 | SERCOM1 | NoALT
	PC28 Pin = 0x0000_021C | PAD1 | SERCOM1 | NoALT
	PC29 Pin = 0x0000_021D | NoPAD | NoALT
	PC30 Pin = 0x0000_021E | NoPAD | NoALT
	PC31 Pin = 0x0000_021F | NoPAD | NoALT
)

// Pin group 3 (PD)
const (
	PD00 Pin = 0x0000_0300 | NoPAD | NoALT
	PD01 Pin = 0x0000_0301 | NoPAD | NoALT
	PD02 Pin = 0x0000_0302 | NoPAD | NoALT
	PD03 Pin = 0x0000_0303 | NoPAD | NoALT
	PD04 Pin = 0x0000_0304 | NoPAD | NoALT
	PD05 Pin = 0x0000_0305 | NoPAD | NoALT
	PD06 Pin = 0x0000_0306 | NoPAD | NoALT
	PD07 Pin = 0x0000_0307 | NoPAD | NoALT
	PD08 Pin = 0x0000_0308 | PAD0 | SERCOM7 | AltPAD1 | AltSERCOM6
	PD09 Pin = 0x0000_0309 | PAD1 | SERCOM7 | AltPAD0 | AltSERCOM6
	PD10 Pin = 0x0000_030A | PAD2 | SERCOM7 | AltPAD2 | AltSERCOM6
	PD11 Pin = 0x0000_030B | PAD3 | SERCOM7 | AltPAD3 | AltSERCOM6
	PD12 Pin = 0x0000_030C | NoPAD | NoALT
	PD13 Pin = 0x0000_030D | NoPAD | NoALT
	PD14 Pin = 0x0000_030E | NoPAD | NoALT
	PD15 Pin = 0x0000_030F | NoPAD | NoALT
	PD16 Pin = 0x0000_0310 | NoPAD | NoALT
	PD17 Pin = 0x0000_0311 | NoPAD | NoALT
	PD18 Pin = 0x0000_0312 | NoPAD | NoALT
	PD19 Pin = 0x0000_0313 | NoPAD | NoALT
	PD20 Pin = 0x0000_0314 | PAD2 | SERCOM1 | AltPAD2 | AltSERCOM3
	PD21 Pin = 0x0000_0315 | PAD3 | SERCOM1 | AltPAD3 | AltSERCOM3
	PD22 Pin = 0x0000_0316 | NoPAD | NoALT
	PD23 Pin = 0x0000_0317 | NoPAD | NoALT
	PD24 Pin = 0x0000_0318 | NoPAD | NoALT
	PD25 Pin = 0x0000_0319 | NoPAD | NoALT
	PD26 Pin = 0x0000_031A | NoPAD | NoALT
	PD27 Pin = 0x0000_031B | NoPAD | NoALT
	PD28 Pin = 0x0000_031C | NoPAD | NoALT
	PD29 Pin = 0x0000_031D | NoPAD | NoALT
	PD30 Pin = 0x0000_031E | NoPAD | NoALT
	PD31 Pin = 0x0000_031F | NoPAD | NoALT
)

type PMUXFunction uint8

const (
	PMUXFunctionA PMUXFunction = iota
	PMUXFunctionB
	PMUXFunctionC
	PMUXFunctionD
	PMUXFunctionE
	PMUXFunctionF
	PMUXFunctionG
	PMUXFunctionH
	PMUXFunctionI
	PMUXFunctionJ
	PMUXFunctionK
	PMUXFunctionL
	PMUXFunctionM
	PMUXFunctionN
)

const (
	Input       corepin.Mode = 0
	Output      corepin.Mode = 1
	AltFunction corepin.Mode = 2
	Analog      corepin.Mode = 3
)

const (
	NoEdge      corepin.IRQMode = 0
	RisingEdge  corepin.IRQMode = 1
	FallingEdge corepin.IRQMode = 2
	BothEdges   corepin.IRQMode = 3
	HighLevel   corepin.IRQMode = 4
	LowLevel    corepin.IRQMode = 5
)

const (
	NoPull   corepin.PullMode = 0
	PullUp   corepin.PullMode = 1
	PullDown corepin.PullMode = 2
)

const (
	PushPull  corepin.OutputMode = 0
	OpenDrain corepin.OutputMode = 1
)

const (
	LowSpeed  corepin.SpeedMode = 0
	HighSpeed corepin.SpeedMode = 1
)

var (
	handlerFuncs [16]corepin.InterruptHandler[Pin]
	handlerPins  [16]Pin
)

func (p Pin) group() int {
	return int((p >> 8) & 0xFF)
}

func (p Pin) index() uint8 {
	return uint8(p & 0x1F)
}

func (p Pin) mask() uint32 {
	return uint32(1) << p.index()
}

func (p Pin) High() {
	port.Port.Group[p.group()].Outset.SetOutset(p.mask())
}

func (p Pin) Low() {
	port.Port.Group[p.group()].Outclr.SetOutclr(p.mask())
}

func (p Pin) Toggle() {
	port.Port.Group[p.group()].Outtgl.SetOuttgl(p.mask())
}

func (p Pin) Set(on bool) {
	if on {
		p.High()
	} else {
		p.Low()
	}
}

func (p Pin) Get() bool {
	portgroup := &port.Port.Group[p.group()]
	m := p.mask()
	if portgroup.Dir.GetDir()&m == 0 {
		return portgroup.In.GetIn()&m != 0
	}
	return portgroup.Out.GetOut()&m != 0
}

func (p Pin) SetValue(value uint) error {
	p.Set(value != 0)
	return nil
}

func (p Pin) Value() (uint, error) {
	if p.Get() {
		return 1, nil
	}
	return 0, nil
}

func (p Pin) SetMode(mode corepin.Mode) {
	portgroup := &port.Port.Group[p.group()]
	idx := p.index()
	m := p.mask()
	switch mode {
	case Input:
		portgroup.Pincfg[idx].SetPmuxen(false)
		portgroup.Dirclr.SetDirclr(m)
		portgroup.Ctrl.StoreBits(m)
		portgroup.Pincfg[idx].SetInen(true)
	case Output:
		portgroup.Pincfg[idx].SetPmuxen(false)
		portgroup.Dirset.SetDirset(m)
		portgroup.Pincfg[idx].SetInen(true)
	case Analog:
		portgroup.Dirclr.SetDirclr(m)
		portgroup.Pincfg[idx].SetInen(false)
		p.SetPMUX(PMUXFunctionB, true)
	default:
		portgroup.Pincfg[idx].SetInen(true)
	}
}

// SetDirection is an alias for SetMode kept for compatibility with existing examples.
func (p Pin) SetDirection(dir corepin.Mode) {
	p.SetMode(dir)
}

func (p Pin) GetMode() corepin.Mode {
	portgroup := &port.Port.Group[p.group()]
	idx := p.index()
	if portgroup.Pincfg[idx].GetPmuxen() {
		return AltFunction
	}
	if portgroup.Dir.GetDir()&p.mask() != 0 {
		return Output
	}
	return Input
}

func (p Pin) SetOutputMode(output corepin.OutputMode) {
	_ = output
}

func (p Pin) GetOutputMode() corepin.OutputMode {
	return PushPull
}

func (p Pin) SetSpeedMode(speed corepin.SpeedMode) {
	portgroup := &port.Port.Group[p.group()]
	portgroup.Pincfg[p.index()].SetDrvstr(speed != LowSpeed)
}

func (p Pin) GetSpeedMode() corepin.SpeedMode {
	portgroup := &port.Port.Group[p.group()]
	if portgroup.Pincfg[p.index()].GetDrvstr() {
		return HighSpeed
	}
	return LowSpeed
}

func (p Pin) SetPullMode(mode corepin.PullMode) {
	portgroup := &port.Port.Group[p.group()]
	idx := p.index()
	if portgroup.Dir.GetDir()&p.mask() == 0 {
		switch mode {
		case PullDown:
			p.Low()
			portgroup.Pincfg[idx].SetPullen(true)
		case PullUp:
			p.High()
			portgroup.Pincfg[idx].SetPullen(true)
		default:
			portgroup.Pincfg[idx].SetPullen(false)
		}
	}
}

func (p Pin) GetPullMode() corepin.PullMode {
	portgroup := &port.Port.Group[p.group()]
	idx := p.index()
	if !portgroup.Pincfg[idx].GetPullen() {
		return NoPull
	}
	if portgroup.Out.GetOut()&p.mask() != 0 {
		return PullUp
	}
	return PullDown
}

func (p Pin) SetPMUX(mode PMUXFunction, enabled bool) {
	portgroup := &port.Port.Group[p.group()]
	idx := p.index()
	pmux := idx / 2
	if idx%2 == 0 {
		portgroup.Pmux[pmux].SetPmuxe(uint8(mode))
	} else {
		portgroup.Pmux[pmux].SetPmuxo(uint8(mode))
	}
	portgroup.Pincfg[idx].SetPmuxen(enabled)
}

func (p Pin) SetInterrupt(mode corepin.IRQMode, fn corepin.InterruptHandler[Pin]) {
	if mode < NoEdge || mode > LowLevel {
		panic(corehal.ErrInvalidParameter)
	}
	// PA08 is NMI rather than EXTINT on SAMD5x/E5x.
	if p == PA08 {
		return
	}

	mclk.Mclk.Apbamask.SetEic(true)
	if !gclk.Gclk.Pchctrl[atsamx5x.GCLK_EIC].GetChen() {
		gclk.Gclk.Pchctrl[atsamx5x.GCLK_EIC].SetGen(gclk.RegisterPchctrlFieldGenEnumGclk0)
		gclk.Gclk.Pchctrl[atsamx5x.GCLK_EIC].SetChen(true)
		for !gclk.Gclk.Pchctrl[atsamx5x.GCLK_EIC].GetChen() {
		}
	}

	// EIC must be disabled while updating CONFIG registers on SAMD5x/E5x.
	wasEnabled := eic.Eic.Ctrla.GetEnable()
	if wasEnabled {
		eic.Eic.Ctrla.SetEnable(false)
		for eic.Eic.Syncbusy.GetEnable() {
		}
	}

	p.SetPMUX(PMUXFunctionA, true)
	port.Port.Group[p.group()].Pincfg[p.index()].SetInen(true)

	extint := int(p.index() % 16)
	handlerFuncs[extint] = fn
	handlerPins[extint] = p

	configIdx := extint / 8
	shift := uint((extint % 8) * 4)
	mask := uint32(0x7) << shift
	val := (eic.Eic.Config[configIdx].Load() &^ mask) | ((uint32(mode) & 0x7) << shift)
	eic.Eic.Config[configIdx].Store(val)

	bit := uint32(1) << extint
	eic.Eic.Intflag.Store(bit)
	eic.Eic.Intenset.Store(bit)

	eic.Eic.Ctrla.SetEnable(true)
	for eic.Eic.Syncbusy.GetEnable() {
	}

	irq := atsamx5x.IrqEicExtint0 + cortexm.Interrupt(extint)
	irq.Enable()
}

func (p Pin) ClearInterrupt() {
	extint := int(p.index() % 16)
	bit := uint32(1) << extint
	if eic.Eic.Intenset.Load()&bit != 0 {
		eic.Eic.Intenclr.Store(bit)
		eic.Eic.Intflag.Store(bit)
		p.SetPMUX(PMUXFunctionA, false)
		irq := atsamx5x.IrqEicExtint0 + cortexm.Interrupt(extint)
		irq.Disable()
		handlerFuncs[extint] = nil
		handlerPins[extint] = NoPin
	}
}

func (p Pin) GetSERCOM() atsamx5x.SERCOM {
	if (p&NoPAD) == NoPAD && p != 0 {
		return -1
	}
	return atsamx5x.SERCOM((p >> 28) & 0x0F)
}

func (p Pin) GetAltSERCOM() atsamx5x.SERCOM {
	if (p&NoALT) == NoALT && p != 0 {
		return -1
	}
	return atsamx5x.SERCOM((p >> 20) & 0x0F)
}

func (p Pin) GetPAD() int {
	if (p&NoPAD) == NoPAD && p != 0 {
		return -1
	}
	return int(p>>24) & 0x0F
}

func (p Pin) GetAltPAD() int {
	if (p&NoALT) == NoALT && p != 0 {
		return -1
	}
	return int(p>>16) & 0x0F
}

func eicHandler(n int) {
	eic.Eic.Intflag.Store(uint32(1) << n)
	if fn := handlerFuncs[n]; fn != nil {
		fn(handlerPins[n])
	}
}

//sigo:interrupt eicExtint0Handler EicExtint0Handler
func eicExtint0Handler() { eicHandler(0) }

//sigo:interrupt eicExtint1Handler EicExtint1Handler
func eicExtint1Handler() { eicHandler(1) }

//sigo:interrupt eicExtint2Handler EicExtint2Handler
func eicExtint2Handler() { eicHandler(2) }

//sigo:interrupt eicExtint3Handler EicExtint3Handler
func eicExtint3Handler() { eicHandler(3) }

//sigo:interrupt eicExtint4Handler EicExtint4Handler
func eicExtint4Handler() { eicHandler(4) }

//sigo:interrupt eicExtint5Handler EicExtint5Handler
func eicExtint5Handler() { eicHandler(5) }

//sigo:interrupt eicExtint6Handler EicExtint6Handler
func eicExtint6Handler() { eicHandler(6) }

//sigo:interrupt eicExtint7Handler EicExtint7Handler
func eicExtint7Handler() { eicHandler(7) }

//sigo:interrupt eicExtint8Handler EicExtint8Handler
func eicExtint8Handler() { eicHandler(8) }

//sigo:interrupt eicExtint9Handler EicExtint9Handler
func eicExtint9Handler() { eicHandler(9) }

//sigo:interrupt eicExtint10Handler EicExtint10Handler
func eicExtint10Handler() { eicHandler(10) }

//sigo:interrupt eicExtint11Handler EicExtint11Handler
func eicExtint11Handler() { eicHandler(11) }

//sigo:interrupt eicExtint12Handler EicExtint12Handler
func eicExtint12Handler() { eicHandler(12) }

//sigo:interrupt eicExtint13Handler EicExtint13Handler
func eicExtint13Handler() { eicHandler(13) }

//sigo:interrupt eicExtint14Handler EicExtint14Handler
func eicExtint14Handler() { eicHandler(14) }

//sigo:interrupt eicExtint15Handler EicExtint15Handler
func eicExtint15Handler() { eicHandler(15) }
