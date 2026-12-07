//go:build nrf52840

// Package pin drives the nRF52840 GPIO ports P0 (pins 0..31) and P1 (pins 0..15)
// and dispatches edge/level pin interrupts through GPIOTE.
package pin

import (
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840/reg/gpiote"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840/reg/p0"
	corepin "pkg.si-go.dev/chip/core/hal/pin"
)

// Pin identifies one of the 48 nRF52840 GPIOs: 0..31 on Port 0, 32..47 on Port 1.
type Pin uint8

var _ corepin.Pin[Pin] = Pin(0)

const (
	P0_00 Pin = iota
	P0_01
	P0_02
	P0_03
	P0_04
	P0_05
	P0_06
	P0_07
	P0_08
	P0_09
	P0_10
	P0_11
	P0_12
	P0_13
	P0_14
	P0_15
	P0_16
	P0_17
	P0_18
	P0_19
	P0_20
	P0_21
	P0_22
	P0_23
	P0_24
	P0_25
	P0_26
	P0_27
	P0_28
	P0_29
	P0_30
	P0_31
	P1_00
	P1_01
	P1_02
	P1_03
	P1_04
	P1_05
	P1_06
	P1_07
	P1_08
	P1_09
	P1_10
	P1_11
	P1_12
	P1_13
	P1_14
	P1_15

	NumPins = 48
	NoPin   = Pin(0xFF)

	// Portable GPIO0..GPIO47 aliases.
	GPIO0  = P0_00
	GPIO1  = P0_01
	GPIO2  = P0_02
	GPIO3  = P0_03
	GPIO4  = P0_04
	GPIO5  = P0_05
	GPIO6  = P0_06
	GPIO7  = P0_07
	GPIO8  = P0_08
	GPIO9  = P0_09
	GPIO10 = P0_10
	GPIO11 = P0_11
	GPIO12 = P0_12
	GPIO13 = P0_13
	GPIO14 = P0_14
	GPIO15 = P0_15
	GPIO16 = P0_16
	GPIO17 = P0_17
	GPIO18 = P0_18
	GPIO19 = P0_19
	GPIO20 = P0_20
	GPIO21 = P0_21
	GPIO22 = P0_22
	GPIO23 = P0_23
	GPIO24 = P0_24
	GPIO25 = P0_25
	GPIO26 = P0_26
	GPIO27 = P0_27
	GPIO28 = P0_28
	GPIO29 = P0_29
	GPIO30 = P0_30
	GPIO31 = P0_31
	GPIO32 = P1_00
	GPIO33 = P1_01
	GPIO34 = P1_02
	GPIO35 = P1_03
	GPIO36 = P1_04
	GPIO37 = P1_05
	GPIO38 = P1_06
	GPIO39 = P1_07
	GPIO40 = P1_08
	GPIO41 = P1_09
	GPIO42 = P1_10
	GPIO43 = P1_11
	GPIO44 = P1_12
	GPIO45 = P1_13
	GPIO46 = P1_14
	GPIO47 = P1_15
)

const (
	Input       = corepin.Input
	Output      = corepin.Output
	AltFunction = corepin.AltFunction
	Analog      = corepin.Analog

	PushPull  = corepin.PushPull  // S0S1 / H0H1
	OpenDrain = corepin.OpenDrain // S0D1 / H0D1

	PullNone = corepin.PullNone
	PullUp   = corepin.PullUp
	PullDown = corepin.PullDown

	SpeedLow  corepin.SpeedMode = 0 // Standard drive (S0S1 / S0D1)
	SpeedHigh corepin.SpeedMode = 1 // High drive (H0H1 / H0D1)

	RisingEdge  = corepin.RisingEdge
	FallingEdge = corepin.FallingEdge
	BothEdges   = corepin.BothEdges
	LowLevel    = corepin.LowLevel
	HighLevel   = corepin.HighLevel
)

// PIN_CNF register bit layout.
const (
	cnfDirMask    uint32 = 1 << 0
	cnfInputDisc  uint32 = 1 << 1
	cnfPullShift  uint32 = 2
	cnfPullMask   uint32 = 3 << 2
	cnfDriveShift uint32 = 8
	cnfDriveMask  uint32 = 7 << 8
	cnfSenseShift uint32 = 16
	cnfSenseMask  uint32 = 3 << 16

	driveS0S1 uint32 = 0
	driveH0H1 uint32 = 3
	driveS0D1 uint32 = 6
	driveH0D1 uint32 = 7

	pselDisconnected uint32 = 0xFFFF_FFFF
)

// Valid reports whether p names an existing GPIO on P0 or P1.
func (p Pin) Valid() bool {
	return p < NumPins
}

// Port returns 0 for P0 pins and 1 for P1 pins.
func (p Pin) Port() uint8 {
	return uint8(p >> 5)
}

// Index returns the bit index (0..31) within the pin's GPIO port.
func (p Pin) Index() uint8 {
	return uint8(p & 0x1F)
}

// PSEL encodes p into the standard nRF52840 peripheral PSEL register format
// (bits 4..0 = pin, bit 5 = port, bit 31 = 0 connected; 0xFFFFFFFF for NoPin).
func (p Pin) PSEL() uint32 {
	if !p.Valid() {
		return pselDisconnected
	}
	return uint32(p&0x1F) | (uint32(p>>5) << 5)
}

func (p Pin) High() {
	if !p.Valid() {
		return
	}
	p0.Instances[p>>5].Outset.Store(uint32(1) << (p & 0x1F))
}

func (p Pin) Low() {
	if !p.Valid() {
		return
	}
	p0.Instances[p>>5].Outclr.Store(uint32(1) << (p & 0x1F))
}

func (p Pin) Toggle() {
	if !p.Valid() {
		return
	}
	port := p0.Instances[p>>5]
	mask := uint32(1) << (p & 0x1F)
	if port.Out.Load()&mask != 0 {
		port.Outclr.Store(mask)
	} else {
		port.Outset.Store(mask)
	}
}

func (p Pin) Set(on bool) {
	if on {
		p.High()
	} else {
		p.Low()
	}
}

func (p Pin) Get() bool {
	if !p.Valid() {
		return false
	}
	return p0.Instances[p>>5].In.Load()&(uint32(1)<<(p&0x1F)) != 0
}

func (p Pin) SetMode(dir corepin.Mode) {
	if !p.Valid() {
		return
	}
	port := p0.Instances[p>>5]
	idx := uint8(p & 0x1F)
	mask := uint32(1) << idx
	state := irqLock.Lock()
	cnf := port.Pincnf[idx].Load()
	switch dir {
	case Output:
		// Keep input buffer connected (INPUT=0) so Get() reads the live pad level.
		cnf = (cnf | cnfDirMask) &^ cnfInputDisc
		port.Pincnf[idx].Store(cnf)
		port.Dirset.Store(mask)
	case Analog:
		// Analog input: disconnect digital input buffer and pulls.
		cnf &^= cnfDirMask | cnfPullMask | cnfSenseMask
		cnf |= cnfInputDisc
		port.Dirclr.Store(mask)
		port.Pincnf[idx].Store(cnf)
	default: // Input / AltFunction
		cnf &^= cnfDirMask | cnfInputDisc
		port.Dirclr.Store(mask)
		port.Pincnf[idx].Store(cnf)
	}
	irqLock.Unlock(state)
}

func (p Pin) GetMode() corepin.Mode {
	if !p.Valid() {
		return Input
	}
	cnf := p0.Instances[p>>5].Pincnf[p&0x1F].Load()
	if cnf&cnfDirMask != 0 {
		return Output
	}
	if cnf&cnfInputDisc != 0 {
		return Analog
	}
	return Input
}

func (p Pin) SetOutputMode(mode corepin.OutputMode) {
	if !p.Valid() {
		return
	}
	port := p0.Instances[p>>5]
	idx := uint8(p & 0x1F)
	state := irqLock.Lock()
	cnf := port.Pincnf[idx].Load()
	highDrive := p.GetSpeedMode() == SpeedHigh
	var drive uint32
	if mode == OpenDrain {
		if highDrive {
			drive = driveH0D1
		} else {
			drive = driveS0D1
		}
	} else {
		if highDrive {
			drive = driveH0H1
		} else {
			drive = driveS0S1
		}
	}
	cnf = (cnf &^ cnfDriveMask) | (drive << cnfDriveShift)
	port.Pincnf[idx].Store(cnf)
	irqLock.Unlock(state)
}

func (p Pin) GetOutputMode() corepin.OutputMode {
	if !p.Valid() {
		return PushPull
	}
	drive := (p0.Instances[p>>5].Pincnf[p&0x1F].Load() & cnfDriveMask) >> cnfDriveShift
	if drive == driveS0D1 || drive == driveH0D1 {
		return OpenDrain
	}
	return PushPull
}

func (p Pin) SetSpeedMode(speed corepin.SpeedMode) {
	if !p.Valid() {
		return
	}
	port := p0.Instances[p>>5]
	idx := uint8(p & 0x1F)
	state := irqLock.Lock()
	cnf := port.Pincnf[idx].Load()
	openDrain := p.GetOutputMode() == OpenDrain
	var drive uint32
	if speed == SpeedHigh {
		if openDrain {
			drive = driveH0D1
		} else {
			drive = driveH0H1
		}
	} else {
		if openDrain {
			drive = driveS0D1
		} else {
			drive = driveS0S1
		}
	}
	cnf = (cnf &^ cnfDriveMask) | (drive << cnfDriveShift)
	port.Pincnf[idx].Store(cnf)
	irqLock.Unlock(state)
}

func (p Pin) GetSpeedMode() corepin.SpeedMode {
	if !p.Valid() {
		return SpeedLow
	}
	drive := (p0.Instances[p>>5].Pincnf[p&0x1F].Load() & cnfDriveMask) >> cnfDriveShift
	if drive == driveH0H1 || drive == driveH0D1 {
		return SpeedHigh
	}
	return SpeedLow
}

func (p Pin) SetPullMode(mode corepin.PullMode) {
	if !p.Valid() {
		return
	}
	port := p0.Instances[p>>5]
	idx := uint8(p & 0x1F)
	var pull uint32
	switch mode {
	case PullDown:
		pull = 1
	case PullUp:
		pull = 3
	default:
		pull = 0
	}
	state := irqLock.Lock()
	cnf := (port.Pincnf[idx].Load() &^ cnfPullMask) | (pull << cnfPullShift)
	port.Pincnf[idx].Store(cnf)
	irqLock.Unlock(state)
}

func (p Pin) GetPullMode() corepin.PullMode {
	if !p.Valid() {
		return PullNone
	}
	switch (p0.Instances[p>>5].Pincnf[p&0x1F].Load() & cnfPullMask) >> cnfPullShift {
	case 1:
		return PullDown
	case 3:
		return PullUp
	default:
		return PullNone
	}
}

// Disconnect returns p to its low-power reset state (input buffer disconnected,
// no pull resistors, standard drive, interrupts cleared).
func (p Pin) Disconnect() {
	if !p.Valid() {
		return
	}
	p.ClearInterrupt()
	port := p0.Instances[p>>5]
	idx := uint8(p & 0x1F)
	port.Dirclr.Store(uint32(1) << idx)
	port.Pincnf[idx].Store(cnfInputDisc)
}

// --- GPIOTE Interrupt Dispatch (8 hardware event channels) ---

const numGPIOTEChannels = 8

type gpioteSlot struct {
	pin  Pin
	used bool
	fn   corepin.InterruptHandler[Pin]
}

var (
	irqLock     nrf52840.IRQLock
	gpioteSlots [numGPIOTEChannels]gpioteSlot
)

func (p Pin) SetInterrupt(mode corepin.IRQMode, fn corepin.InterruptHandler[Pin]) {
	if !p.Valid() {
		return
	}
	if fn == nil || mode == 0 {
		p.ClearInterrupt()
		return
	}

	// GPIOTE detects edges only; level modes fire on the edge into the level.
	var polarity uint32
	switch mode {
	case RisingEdge, HighLevel:
		polarity = 1 // LoToHi
	case FallingEdge, LowLevel:
		polarity = 2 // HiToLo
	default:
		polarity = 3 // Toggle
	}

	state := irqLock.Lock()
	ch := -1
	for i := 0; i < numGPIOTEChannels; i++ {
		if gpioteSlots[i].used && gpioteSlots[i].pin == p {
			ch = i
			break
		}
		if !gpioteSlots[i].used && ch < 0 {
			ch = i
		}
	}
	if ch >= 0 {
		g := gpiote.Gpiote
		g.Intenclr.Store(1 << uint(ch))
		gpioteSlots[ch] = gpioteSlot{pin: p, used: true, fn: fn}
		// CONFIG[ch]: MODE=1 (Event), PSEL=pin (bits 12..8), PORT=port (bit 13), POLARITY (bits 17..16).
		cfg := uint32(1) |
			(uint32(p&0x1F) << 8) |
			(uint32(p>>5) << 13) |
			(polarity << 16)
		g.Config[ch].Store(cfg)
		g.Eventsin[ch].Store(0)
		g.Intenset.Store(1 << uint(ch))
		nrf52840.IrqGpiote.Enable()
	}
	irqLock.Unlock(state)
}

func (p Pin) ClearInterrupt() {
	if !p.Valid() {
		return
	}
	state := irqLock.Lock()
	g := gpiote.Gpiote
	anyLeft := false
	for i := 0; i < numGPIOTEChannels; i++ {
		if gpioteSlots[i].used && gpioteSlots[i].pin == p {
			g.Intenclr.Store(1 << uint(i))
			g.Config[i].Store(0)
			g.Eventsin[i].Store(0)
			gpioteSlots[i] = gpioteSlot{pin: NoPin}
		} else if gpioteSlots[i].used {
			anyLeft = true
		}
	}
	if !anyLeft {
		nrf52840.IrqGpiote.Disable()
	}
	irqLock.Unlock(state)
}

//sigo:interrupt gpioteHandler GpioteHandler
func gpioteHandler() {
	g := gpiote.Gpiote
	for i := 0; i < numGPIOTEChannels; i++ {
		if g.Eventsin[i].Load() != 0 {
			g.Eventsin[i].Store(0)
			if gpioteSlots[i].used && gpioteSlots[i].fn != nil {
				gpioteSlots[i].fn(gpioteSlots[i].pin)
			}
		}
	}
}
