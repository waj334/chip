//go:build imxrt1062

// Package pin implements core/hal/pin.Pin for the NXP i.MX RT1062 IOMUXC and
// IOMUXC_SNVS pads, driving GPIO1..4 pads through single-cycle fast GPIO6..9
// on the Cortex-M7 local bus and GPIO5 pads through SNVS GPIO5.
package pin

import (
	"unsafe"
	"volatile"

	"pkg.si-go.dev/chip/arm/cortexm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062/reg/gpio1"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062/reg/iomuxc"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062/reg/iomuxc_snvs"
	corepin "pkg.si-go.dev/chip/core/hal/pin"
)

// Re-export portable HAL pin mode types and constants.
type (
	Mode       = corepin.Mode
	PullMode   = corepin.PullMode
	OutputMode = corepin.OutputMode
	SpeedMode  = corepin.SpeedMode
	IRQMode    = corepin.IRQMode
)

const (
	Input       = corepin.Input
	Output      = corepin.Output
	AltFunction = corepin.AltFunction
	Analog      = corepin.Analog

	PullNone = corepin.PullNone
	PullUp   = corepin.PullUp
	PullDown = corepin.PullDown

	PushPull  = corepin.PushPull
	OpenDrain = corepin.OpenDrain

	NoEdge      = corepin.NoEdge
	RisingEdge  = corepin.RisingEdge
	FallingEdge = corepin.FallingEdge
	BothEdges   = corepin.BothEdges
	HighLevel   = corepin.HighLevel
	LowLevel    = corepin.LowLevel
)

// Platform-specific IOMUXC pad speed/drive presets.
const (
	SpeedLow      SpeedMode = 0 // 50 MHz, DSE=3
	SpeedMedium   SpeedMode = 1 // 100 MHz, DSE=6
	SpeedHigh     SpeedMode = 2 // 150 MHz, DSE=6
	SpeedVeryHigh SpeedMode = 3 // 200 MHz + fast slew, DSE=7
)

// IOMUXC SW_PAD_CTL_PAD bitfields.
const (
	PadSRE        uint32 = 1 << 0
	PadDSEMask    uint32 = 0x7 << 3
	PadDSEShift   uint32 = 3
	PadSpeedMask  uint32 = 0x3 << 6
	PadSpeedShift uint32 = 6
	PadODE        uint32 = 1 << 11
	PadPKE        uint32 = 1 << 12
	PadPUE        uint32 = 1 << 13
	PadPUSMask    uint32 = 0x3 << 14
	PadPUS100KDn  uint32 = 0 << 14
	PadPUS47KUp   uint32 = 1 << 14
	PadPUS100KUp  uint32 = 2 << 14
	PadPUS22KUp   uint32 = 3 << 14
	PadHYS        uint32 = 1 << 16
)

// Pin encodes an i.MX RT1062 physical pad, its GPIO port (1..5), bit (0..31),
// IOMUXC vs IOMUXC_SNVS bank, and SW_MUX_CTL_PAD / SW_PAD_CTL_PAD word offsets.
type Pin uint32

// NoPin is the zero sentinel representing an unassigned pin.
const NoPin Pin = 0

var _ corepin.Pin[Pin] = NoPin

func (p Pin) bit() uint8      { return uint8(p & 0x1F) }
func (p Pin) port() uint8     { return uint8((p >> 5) & 0xF) } // 1..5, 0 = NoPin
func (p Pin) isSNVS() bool    { return (p>>9)&1 != 0 }
func (p Pin) muxWord() uint32 { return uint32((p >> 10) & 0x3FF) }
func (p Pin) padWord() uint32 { return uint32((p >> 20) & 0x3FF) }

// Valid reports whether p names a physical pad.
func (p Pin) Valid() bool { return p.port() != 0 }

// Port returns the 1-based logical GPIO port (1..5), or 0 for NoPin.
func (p Pin) Port() uint8 { return p.port() }

// Bit returns the bit index (0..31) within Port().
func (p Pin) Bit() uint8 { return p.bit() }

// gpioIndex returns the 0-based index in gpio1.Instances:
// ports 1..4 use fast single-cycle GPIO6..9 (indices 5..8), port 5 uses GPIO5 (index 4).
func (p Pin) gpioIndex() int {
	port := p.port()
	if port >= 1 && port <= 4 {
		return int(port) + 4 // GPIO6..9
	}
	if port == 5 {
		return 4 // GPIO5
	}
	return -1
}

func (p Pin) muxReg() *uint32 {
	base := uintptr(unsafe.Pointer(iomuxc.Iomuxc))
	if p.isSNVS() {
		base = uintptr(unsafe.Pointer(iomuxc_snvs.IomuxcSnvs))
	}
	return (*uint32)(unsafe.Pointer(base + uintptr(p.muxWord())*4))
}

func (p Pin) padReg() *uint32 {
	base := uintptr(unsafe.Pointer(iomuxc.Iomuxc))
	if p.isSNVS() {
		base = uintptr(unsafe.Pointer(iomuxc_snvs.IomuxcSnvs))
	}
	return (*uint32)(unsafe.Pointer(base + uintptr(p.padWord())*4))
}

// High drives an output pin to logic 1 in a single atomic write.
func (p Pin) High() {
	idx := p.gpioIndex()
	if idx < 0 {
		return
	}
	gpio1.Instances[idx].Drset.Store(uint32(1) << p.bit())
}

// Low drives an output pin to logic 0 in a single atomic write.
func (p Pin) Low() {
	idx := p.gpioIndex()
	if idx < 0 {
		return
	}
	gpio1.Instances[idx].Drclear.Store(uint32(1) << p.bit())
}

// Toggle inverts an output pin in a single atomic write.
func (p Pin) Toggle() {
	idx := p.gpioIndex()
	if idx < 0 {
		return
	}
	gpio1.Instances[idx].Drtoggle.Store(uint32(1) << p.bit())
}

// Set drives an output pin high when on is true and low otherwise.
func (p Pin) Set(on bool) {
	if on {
		p.High()
	} else {
		p.Low()
	}
}

// Get samples the live logic level on the pad.
func (p Pin) Get() bool {
	idx := p.gpioIndex()
	if idx < 0 {
		return false
	}
	return (gpio1.Instances[idx].Psr.Load() & (uint32(1) << p.bit())) != 0
}

// SetMode configures p as a digital Input, digital Output, peripheral
// AltFunction, or high-impedance Analog input (keeper and pulls disabled).
func (p Pin) SetMode(mode Mode) {
	idx := p.gpioIndex()
	if idx < 0 {
		return
	}
	g := gpio1.Instances[idx]
	mask := uint32(1) << p.bit()

	switch mode {
	case Input:
		g.Gdir.ClearBits(mask)
		// ALT5 = GPIO, SION = 1 so PSR always reflects the pad state.
		volatile.StoreUint32(p.muxReg(), 5|0x10)
		cur := volatile.LoadUint32(p.padReg())
		volatile.StoreUint32(p.padReg(), cur|PadHYS)
	case Output:
		cur := volatile.LoadUint32(p.padReg())
		if cur&PadDSEMask == 0 {
			cur |= (6 << PadDSEShift) | (2 << PadSpeedShift)
		}
		// Disable keeper on driven outputs unless pull is explicitly enabled.
		if cur&PadPUE == 0 {
			cur &^= PadPKE
		}
		volatile.StoreUint32(p.padReg(), cur)
		volatile.StoreUint32(p.muxReg(), 5|0x10)
		g.Gdir.StoreBits(mask)
	case Analog:
		g.Gdir.ClearBits(mask)
		volatile.StoreUint32(p.muxReg(), 5) // ALT5 without SION
		// Disable digital keeper, pulls, hysteresis, and output driver so the
		// pad presents pure high-impedance to ADC1/ADC2.
		volatile.StoreUint32(p.padReg(), 0)
	case AltFunction:
		// Actual alternate mux number is selected via SetAltMux.
	}
}

// GetMode reports the current mode configured on p.
func (p Pin) GetMode() Mode {
	idx := p.gpioIndex()
	if idx < 0 {
		return Input
	}
	mux := volatile.LoadUint32(p.muxReg()) & 0xF
	if mux != 5 {
		return AltFunction
	}
	if (gpio1.Instances[idx].Gdir.Load() & (uint32(1) << p.bit())) != 0 {
		return Output
	}
	if mux := volatile.LoadUint32(p.muxReg()); mux&0x10 == 0 && volatile.LoadUint32(p.padReg()) == 0 {
		return Analog
	}
	return Input
}

// SetOutputMode selects push-pull or open-drain output drive.
func (p Pin) SetOutputMode(output OutputMode) {
	if !p.Valid() {
		return
	}
	reg := p.padReg()
	cur := volatile.LoadUint32(reg)
	if output == OpenDrain {
		cur |= PadODE
	} else {
		cur &^= PadODE
	}
	volatile.StoreUint32(reg, cur)
}

// GetOutputMode returns the pad's configured output driver mode.
func (p Pin) GetOutputMode() OutputMode {
	if !p.Valid() {
		return PushPull
	}
	if volatile.LoadUint32(p.padReg())&PadODE != 0 {
		return OpenDrain
	}
	return PushPull
}

// SetSpeedMode configures pad slew rate, speed, and drive strength.
func (p Pin) SetSpeedMode(speed SpeedMode) {
	if !p.Valid() {
		return
	}
	reg := p.padReg()
	cur := volatile.LoadUint32(reg) &^ (PadSRE | PadDSEMask | PadSpeedMask)
	switch speed {
	case SpeedLow:
		cur |= (3 << PadDSEShift) | (0 << PadSpeedShift)
	case SpeedMedium:
		cur |= (6 << PadDSEShift) | (1 << PadSpeedShift)
	case SpeedHigh:
		cur |= (6 << PadDSEShift) | (2 << PadSpeedShift)
	default: // SpeedVeryHigh
		cur |= PadSRE | (7 << PadDSEShift) | (3 << PadSpeedShift)
	}
	volatile.StoreUint32(reg, cur)
}

// GetSpeedMode returns the pad's configured speed mode.
func (p Pin) GetSpeedMode() SpeedMode {
	if !p.Valid() {
		return SpeedMedium
	}
	spd := (volatile.LoadUint32(p.padReg()) & PadSpeedMask) >> PadSpeedShift
	return SpeedMode(spd)
}

// SetPullMode configures the pad's internal pull-up, pull-down, or floating state.
func (p Pin) SetPullMode(mode PullMode) {
	if !p.Valid() {
		return
	}
	reg := p.padReg()
	cur := volatile.LoadUint32(reg) &^ (PadPKE | PadPUE | PadPUSMask)
	switch mode {
	case PullUp:
		cur |= PadPKE | PadPUE | PadPUS47KUp
	case PullDown:
		cur |= PadPKE | PadPUE | PadPUS100KDn
	case PullNone:
		// Leave PKE=0 and PUE=0 (true floating, no bus keeper).
	}
	volatile.StoreUint32(reg, cur)
}

// GetPullMode reports the pad's internal pull configuration.
func (p Pin) GetPullMode() PullMode {
	if !p.Valid() {
		return PullNone
	}
	cur := volatile.LoadUint32(p.padReg())
	if cur&(PadPKE|PadPUE) != (PadPKE | PadPUE) {
		return PullNone
	}
	if cur&PadPUSMask == PadPUS100KDn {
		return PullDown
	}
	return PullUp
}

// SetAltMux switches p to IOMUXC alternate function alt (0..9) with optional
// Software Input On (SION).
func (p Pin) SetAltMux(alt uint8, sion bool) {
	if !p.Valid() {
		return
	}
	v := uint32(alt & 0xF)
	if sion {
		v |= 0x10
	}
	volatile.StoreUint32(p.muxReg(), v)
}

// SetPadControl writes a raw IOMUXC SW_PAD_CTL_PAD value for peripheral drivers.
func (p Pin) SetPadControl(padCtl uint32) {
	if !p.Valid() {
		return
	}
	volatile.StoreUint32(p.padReg(), padCtl)
}

// SelectDaisy writes val to the IOMUXC *_SELECT_INPUT daisy register at byte
// offset daisyOffset from IOMUXC base (0x401F8000). Zero daisyOffset is a no-op.
func SelectDaisy(daisyOffset uint16, val uint8) {
	if daisyOffset == 0 {
		return
	}
	base := uintptr(unsafe.Pointer(iomuxc.Iomuxc))
	reg := (*uint32)(unsafe.Pointer(base + uintptr(daisyOffset)))
	volatile.StoreUint32(reg, uint32(val))
}

// GPIO interrupt dispatch tables (5 ports x 32 bits).
var (
	irqHandlers [5][32]corepin.InterruptHandler[Pin]
	irqPins     [5][32]Pin
)

// SetInterrupt configures and enables an edge or level interrupt on p.
func (p Pin) SetInterrupt(mode IRQMode, fn corepin.InterruptHandler[Pin]) {
	idx := p.gpioIndex()
	if idx < 0 || mode == NoEdge || fn == nil {
		p.ClearInterrupt()
		return
	}
	portIdx := p.port() - 1
	bit := p.bit()
	mask := uint32(1) << bit
	g := gpio1.Instances[idx]

	state := cortexm.DisableInterrupts()
	g.Imr.ClearBits(mask)
	irqPins[portIdx][bit] = p
	irqHandlers[portIdx][bit] = fn

	if mode == BothEdges {
		g.Edgesel.StoreBits(mask)
	} else {
		g.Edgesel.ClearBits(mask)
		var icrVal uint32
		switch mode {
		case LowLevel:
			icrVal = 0
		case HighLevel:
			icrVal = 1
		case RisingEdge:
			icrVal = 2
		case FallingEdge:
			icrVal = 3
		}
		if bit < 16 {
			shift := uint(bit) * 2
			cur := g.Icr1.Load() &^ (0x3 << shift)
			g.Icr1.Store(cur | (icrVal << shift))
		} else {
			shift := uint(bit-16) * 2
			cur := g.Icr2.Load() &^ (0x3 << shift)
			g.Icr2.Store(cur | (icrVal << shift))
		}
	}

	g.Isr.Store(mask)
	g.Imr.StoreBits(mask)
	if p.port() == 5 {
		if bit < 16 {
			imxrt1062.IrqGpio5Combined015.SetPriority(0x80)
			imxrt1062.IrqGpio5Combined015.Enable()
		} else {
			imxrt1062.IrqGpio5Combined1631.SetPriority(0x80)
			imxrt1062.IrqGpio5Combined1631.Enable()
		}
	} else {
		imxrt1062.IrqGpio6789.SetPriority(0x80)
		imxrt1062.IrqGpio6789.Enable()
	}
	cortexm.EnableInterrupts(state)
}

// ClearInterrupt disables and unregisters any interrupt handler on p.
func (p Pin) ClearInterrupt() {
	idx := p.gpioIndex()
	if idx < 0 {
		return
	}
	portIdx := p.port() - 1
	bit := p.bit()
	mask := uint32(1) << bit
	g := gpio1.Instances[idx]

	state := cortexm.DisableInterrupts()
	g.Imr.ClearBits(mask)
	g.Edgesel.ClearBits(mask)
	g.Isr.Store(mask)
	irqHandlers[portIdx][bit] = nil
	cortexm.EnableInterrupts(state)
}

func servicePortIRQ(portIdx int, gIdx int) {
	g := gpio1.Instances[gIdx]
	pending := g.Isr.Load() & g.Imr.Load()
	if pending == 0 {
		return
	}
	g.Isr.Store(pending)
	for bit := uint8(0); pending != 0 && bit < 32; bit++ {
		m := uint32(1) << bit
		if pending&m == 0 {
			continue
		}
		pending &^= m
		if fn := irqHandlers[portIdx][bit]; fn != nil {
			fn(irqPins[portIdx][bit])
		}
	}
}

//sigo:interrupt gpio6789Handler Gpio6789Handler
func gpio6789Handler() {
	servicePortIRQ(0, 5) // GPIO6 (Port 1)
	servicePortIRQ(1, 6) // GPIO7 (Port 2)
	servicePortIRQ(2, 7) // GPIO8 (Port 3)
	servicePortIRQ(3, 8) // GPIO9 (Port 4)
}

//sigo:interrupt gpio5LowHandler Gpio5Combined015Handler
func gpio5LowHandler() {
	servicePortIRQ(4, 4)
}

//sigo:interrupt gpio5HighHandler Gpio5Combined1631Handler
func gpio5HighHandler() {
	servicePortIRQ(4, 4)
}
