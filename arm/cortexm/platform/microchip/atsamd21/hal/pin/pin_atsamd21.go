//go:build atsamd21

package pin

import (
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamd21"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamd21/reg/eic"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamd21/reg/gclk"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamd21/reg/pm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamd21/reg/port"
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
	PA08 Pin = 0x0000_0008 | PAD0 | SERCOM0 | AltPAD0 | AltSERCOM2
	PA09 Pin = 0x0000_0009 | PAD1 | SERCOM0 | AltPAD1 | AltSERCOM2
	PA10 Pin = 0x0000_000A | PAD2 | SERCOM0 | AltPAD2 | AltSERCOM2
	PA11 Pin = 0x0000_000B | PAD3 | SERCOM0 | AltPAD3 | AltSERCOM2
	PA12 Pin = 0x0000_000C | PAD0 | SERCOM2 | AltPAD0 | AltSERCOM4
	PA13 Pin = 0x0000_000D | PAD1 | SERCOM2 | AltPAD1 | AltSERCOM4
	PA14 Pin = 0x0000_000E | PAD2 | SERCOM2 | AltPAD2 | AltSERCOM4
	PA15 Pin = 0x0000_000F | PAD3 | SERCOM2 | AltPAD3 | AltSERCOM4
	PA16 Pin = 0x0000_0010 | PAD0 | SERCOM1 | AltPAD0 | AltSERCOM3
	PA17 Pin = 0x0000_0011 | PAD1 | SERCOM1 | AltPAD1 | AltSERCOM3
	PA18 Pin = 0x0000_0012 | PAD2 | SERCOM1 | AltPAD2 | AltSERCOM3
	PA19 Pin = 0x0000_0013 | PAD3 | SERCOM1 | AltPAD3 | AltSERCOM3
	PA20 Pin = 0x0000_0014 | PAD2 | SERCOM5 | AltPAD2 | AltSERCOM3
	PA21 Pin = 0x0000_0015 | PAD3 | SERCOM5 | AltPAD3 | AltSERCOM3
	PA22 Pin = 0x0000_0016 | PAD0 | SERCOM3 | AltPAD0 | AltSERCOM5
	PA23 Pin = 0x0000_0017 | PAD1 | SERCOM3 | AltPAD1 | AltSERCOM5
	PA24 Pin = 0x0000_0018 | PAD2 | SERCOM3 | AltPAD2 | AltSERCOM5
	PA25 Pin = 0x0000_0019 | PAD3 | SERCOM3 | AltPAD3 | AltSERCOM5
	PA26 Pin = 0x0000_001A | NoPAD | NoALT
	PA27 Pin = 0x0000_001B | NoPAD | NoALT
	PA28 Pin = 0x0000_001C | NoPAD | NoALT
	PA29 Pin = 0x0000_001D | NoPAD | NoALT
	PA30 Pin = 0x0000_001E | NoPAD | AltPAD2 | AltSERCOM1
	PA31 Pin = 0x0000_001F | NoPAD | AltPAD3 | AltSERCOM1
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
	PB22 Pin = 0x0000_0116 | NoPAD | AltPAD2 | AltSERCOM5
	PB23 Pin = 0x0000_0117 | NoPAD | AltPAD3 | AltSERCOM5
	PB30 Pin = 0x0000_011E | NoPAD | AltPAD0 | AltSERCOM5
	PB31 Pin = 0x0000_011F | NoPAD | AltPAD1 | AltSERCOM5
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
)

const (
	Input       = corepin.Input
	Output      = corepin.Output
	AltFunction = corepin.AltFunction
	Analog      = corepin.Analog
)

const (
	NoEdge      = corepin.NoEdge
	RisingEdge  = corepin.RisingEdge
	FallingEdge = corepin.FallingEdge
	BothEdges   = corepin.BothEdges
	HighLevel   = corepin.HighLevel
	LowLevel    = corepin.LowLevel
)

const (
	PullNone = corepin.PullNone
	PullUp   = corepin.PullUp
	PullDown = corepin.PullDown
)

const (
	PushPull  = corepin.PushPull
	OpenDrain = corepin.OpenDrain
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
	port.Port.Group[p.group()].Outclr.ClearOutclr(p.mask())
}

func (p Pin) Toggle() {
	port.Port.Group[p.group()].Outtgl.ToggleOuttgl(p.mask())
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

func (p Pin) SetMode(mode corepin.Mode) {
	portgroup := &port.Port.Group[p.group()]
	idx := p.index()
	m := p.mask()
	switch mode {
	case Input:
		portgroup.Pincfg[idx].SetPmuxen(false)
		portgroup.Dirclr.ClearDirclr(m)
		portgroup.Ctrl.StoreBits(m)
		portgroup.Pincfg[idx].SetInen(true)
	case Output:
		portgroup.Pincfg[idx].SetPmuxen(false)
		portgroup.Dirset.SetDirset(m)
		portgroup.Pincfg[idx].SetInen(true)
	case Analog:
		portgroup.Dirclr.ClearDirclr(m)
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
		return PullNone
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
		portgroup.Pmux[pmux].SetPmuxe(port.RegisterPmuxFieldPmuxeEnumType(mode))
	} else {
		portgroup.Pmux[pmux].SetPmuxo(port.RegisterPmuxFieldPmuxoEnumType(mode))
	}
	portgroup.Pincfg[idx].SetPmuxen(enabled)
}

func (p Pin) SetInterrupt(mode corepin.IRQMode, fn corepin.InterruptHandler[Pin]) {
	if mode < NoEdge || mode > LowLevel {
		panic(corehal.ErrInvalidParameter)
	}
	if mode == NoEdge {
		p.ClearInterrupt()
		return
	}
	// PA08 is NMI rather than EXTINT on SAMD21.
	if p == PA08 {
		return
	}

	// Enable EIC bus and generic clocks before touching synchronized registers.
	pm.Pm.Apbamask.SetEic(true)
	var clkctrl gclk.RegisterClkctrlType
	clkctrl.SetId(gclk.RegisterClkctrlFieldIdEnumEic)
	clkctrl.SetGen(gclk.RegisterClkctrlFieldGenEnumGclk0)
	clkctrl.SetClken(true)
	gclk.Gclk.Clkctrl = clkctrl
	for gclk.Gclk.Status.GetSyncbusy() {
	}

	// EIC.CONFIGn is enable-protected; disable EIC while updating SENSEn.
	if eic.Eic.Ctrl.GetEnable() {
		eic.Eic.Ctrl.SetEnable(false)
		for eic.Eic.Status.GetSyncbusy() {
		}
	}

	p.SetPMUX(PMUXFunctionA, true)
	port.Port.Group[p.group()].Ctrl.StoreBits(p.mask())
	port.Port.Group[p.group()].Pincfg[p.index()].SetInen(true)

	extint := int(p.index() % 16)
	handlerFuncs[extint] = fn
	handlerPins[extint] = p

	configIdx := extint / 8
	shift := uint((extint % 8) * 4)
	mask := uint32(0x7) << shift
	val := (eic.Eic.Config[configIdx].Load() &^ mask) | ((uint32(mode) & 0x7) << shift)
	eic.Eic.Config[configIdx].Store(val)

	eic.Eic.Intflag.Store(1 << extint)
	eic.Eic.Intenset.Store(1 << extint)

	eic.Eic.Ctrl.SetEnable(true)
	for eic.Eic.Status.GetSyncbusy() {
	}

	atsamd21.IrqEic.Enable()
}

func (p Pin) ClearInterrupt() {
	extint := int(p.index() % 16)
	bit := uint32(1) << extint
	if eic.Eic.Intenset.Load()&bit != 0 {
		eic.Eic.Intenclr.Store(bit)
		eic.Eic.Intflag.Store(bit)
		p.SetPMUX(PMUXFunctionA, false)
		handlerFuncs[extint] = nil
		handlerPins[extint] = NoPin
		if eic.Eic.Intenset.Load() == 0 {
			atsamd21.IrqEic.Disable()
		}
	}
}

func (p Pin) GetSERCOM() atsamd21.SERCOM {
	s := int(p>>28) & 0x0F
	if (p&NoPAD) == NoPAD && p != 0 {
		return -1
	}
	return atsamd21.SERCOM(s)
}

func (p Pin) GetAltSERCOM() atsamd21.SERCOM {
	s := int(p>>20) & 0x0F
	if (p&NoALT) == NoALT && p != 0 {
		return -1
	}
	return atsamd21.SERCOM(s)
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

//sigo:interrupt eicHandler EicHandler
func eicHandler() {
	flags := eic.Eic.Intflag.Load()
	for n := range 16 {
		bit := uint32(1) << n
		if flags&bit != 0 {
			eic.Eic.Intflag.Store(bit)
			if fn := handlerFuncs[n]; fn != nil {
				fn(handlerPins[n])
			}
		}
	}
}
