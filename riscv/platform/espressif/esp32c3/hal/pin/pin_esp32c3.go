//go:build esp32c3

// Package pin drives the ESP32-C3 GPIOs (GPIO0..GPIO21): pad configuration
// in IO_MUX, input and output through the GPIO block, and routing of
// peripheral signals to any pin through the GPIO matrix.
//
// On modules with in-package flash (ESP32-C3-MINI-1 and the FH4 chips)
// GPIO11-17 connect to the flash and are not usable. GPIO2, GPIO8 and GPIO9
// are strapping pins; GPIO18/19 are the USB serial/JTAG D-/D+.
package pin

import (
	"unsafe"
	"volatile"

	corehal "pkg.si-go.dev/chip/core/hal"
	corepin "pkg.si-go.dev/chip/core/hal/pin"
	"pkg.si-go.dev/chip/riscv/platform/espressif/esp32c3"
	"pkg.si-go.dev/chip/riscv/rv32"
)

// Pin is a GPIO number (0..21).
type Pin uint8

var _ corepin.Pin[Pin] = Pin(0)

const (
	GPIO0 Pin = iota
	GPIO1
	GPIO2
	GPIO3
	GPIO4
	GPIO5
	GPIO6
	GPIO7
	GPIO8
	GPIO9
	GPIO10
	GPIO11
	GPIO12
	GPIO13
	GPIO14
	GPIO15
	GPIO16
	GPIO17
	GPIO18
	GPIO19
	GPIO20
	GPIO21

	NumPins = 22
	NoPin   = Pin(0xFF)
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
	LowLevel    corepin.IRQMode = 4
	HighLevel   corepin.IRQMode = 5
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

// Speed modes map to pad drive strength (5 mA and 40 mA).
const (
	LowSpeed  corepin.SpeedMode = 0
	HighSpeed corepin.SpeedMode = 1
)

// Drive is the pad drive strength for SetDriveStrength.
type Drive uint8

const (
	Drive5mA  Drive = 0
	Drive10mA Drive = 1
	Drive20mA Drive = 2 // reset default
	Drive40mA Drive = 3
)

// Signal is a GPIO matrix peripheral signal (gpio_sig_map.h). Inputs and
// outputs share numbers: U0RXD in and U0TXD out are both 6.
type Signal uint8

const (
	SigSPIQ      Signal = 0
	SigSPID      Signal = 1
	SigSPIHD     Signal = 2
	SigSPIWP     Signal = 3
	SigU0RXD     Signal = 6 // input
	SigU0TXD     Signal = 6 // output
	SigU0CTS     Signal = 7 // input
	SigU0RTS     Signal = 7 // output
	SigU1RXD     Signal = 9
	SigU1TXD     Signal = 9
	SigU1CTS     Signal = 10
	SigU1RTS     Signal = 10
	SigI2SMCLK   Signal = 12
	SigI2SOBCK   Signal = 13
	SigI2SOWS    Signal = 14
	SigI2SISD    Signal = 15 // input
	SigI2SOSD    Signal = 15 // output
	SigI2SIBCK   Signal = 16
	SigI2SIWS    Signal = 17
	SigLEDC0     Signal = 45
	SigLEDC1     Signal = 46
	SigLEDC2     Signal = 47
	SigLEDC3     Signal = 48
	SigLEDC4     Signal = 49
	SigLEDC5     Signal = 50
	SigRMT0      Signal = 51 // RMT channel 0 out, channel 2 in
	SigRMT1      Signal = 52 // RMT channel 1 out, channel 3 in
	SigI2C0SCL   Signal = 53
	SigI2C0SDA   Signal = 54
	SigFSPICLK   Signal = 63
	SigFSPIQ     Signal = 64
	SigFSPID     Signal = 65
	SigFSPIHD    Signal = 66
	SigFSPIWP    Signal = 67
	SigFSPICS0   Signal = 68
	SigFSPICS1   Signal = 69
	SigFSPICS2   Signal = 70
	SigTWAITX    Signal = 74 // output
	SigTWAIRX    Signal = 74 // input
	SigGPIOOut   Signal = 128
	numInSignals        = 128
)

// Registers.
const (
	gpioBase       = 0x6000_4000
	gpioOutW1TS    = gpioBase + 0x08
	gpioOutW1TC    = gpioBase + 0x0C
	gpioOut        = gpioBase + 0x04
	gpioEnable     = gpioBase + 0x20
	gpioEnW1TS     = gpioBase + 0x24
	gpioEnW1TC     = gpioBase + 0x28
	gpioIn         = gpioBase + 0x3C
	gpioStatus     = gpioBase + 0x44
	gpioStatusW1TC = gpioBase + 0x4C
	gpioPin0       = gpioBase + 0x74
	gpioFuncIn0    = gpioBase + 0x154
	gpioFuncOut0   = gpioBase + 0x554

	ioMuxGPIO0 = 0x6000_9004

	muxMCUSelShift = 12
	muxMCUSelMask  = 7 << muxMCUSelShift
	muxDrvShift    = 10
	muxDrvMask     = 3 << muxDrvShift
	muxIE          = 1 << 9
	muxWPU         = 1 << 8
	muxWPD         = 1 << 7
	muxFilterEn    = 1 << 15

	funcGPIO = 1 // IO_MUX MCU_SEL for the GPIO matrix, on every pin

	pinPadDriver    = 1 << 2 // open drain
	pinIntTypeShift = 7
	pinIntTypeMask  = 7 << pinIntTypeShift
	pinIntEnaShift  = 13
	pinIntEnaMask   = 0x1F << pinIntEnaShift
	pinIntEnaCPU    = 1 << pinIntEnaShift

	inSel       = 1 << 6 // route the signal through the matrix
	inInv       = 1 << 5
	inConstHigh = 0x1F
	inConstLow  = 0x1E

	outInv    = 1 << 8
	outOENSel = 1 << 9 // output enable from GPIO_ENABLE rather than the peripheral
)

func reg(addr uintptr) *uint32 { return (*uint32)(unsafe.Pointer(addr)) }

func update(r *uint32, clear, set uint32) {
	volatile.StoreUint32(r, volatile.LoadUint32(r)&^clear|set)
}

func (p Pin) valid() bool  { return p < NumPins }
func (p Pin) mask() uint32 { return 1 << p }
func (p Pin) mux() *uint32 { return reg(ioMuxGPIO0 + uintptr(p)*4) }
func (p Pin) cfg() *uint32 { return reg(gpioPin0 + uintptr(p)*4) }
func (p Pin) out() *uint32 { return reg(gpioFuncOut0 + uintptr(p)*4) }

func signalIn(sig Signal) *uint32 { return reg(gpioFuncIn0 + uintptr(sig)*4) }

// SetIOMuxFunction selects the pin's IO_MUX function directly, bypassing
// the GPIO matrix (function 1 is the matrix; see the TRM's IO MUX table).
func (p Pin) SetIOMuxFunction(fn uint8) {
	if p.valid() {
		update(p.mux(), muxMCUSelMask, uint32(fn)<<muxMCUSelShift)
	}
}

// ConnectOutput routes peripheral output sig to the pin and enables the
// pin's output driver. The input buffer stays on, so Get reads the level
// the peripheral drives. invert inverts the signal.
func (p Pin) ConnectOutput(sig Signal, invert bool) {
	if !p.valid() {
		return
	}
	v := uint32(sig) | outOENSel
	if invert {
		v |= outInv
	}
	p.SetIOMuxFunction(funcGPIO)
	update(p.mux(), 0, muxIE)
	volatile.StoreUint32(p.out(), v)
	volatile.StoreUint32(reg(gpioEnW1TS), p.mask())
}

// ConnectInput routes the pin to peripheral input sig and enables the pin's
// input buffer. invert inverts the signal.
func (p Pin) ConnectInput(sig Signal, invert bool) {
	if !p.valid() || sig >= numInSignals {
		return
	}
	p.SetIOMuxFunction(funcGPIO)
	update(p.mux(), 0, muxIE)
	v := uint32(p) | inSel
	if invert {
		v |= inInv
	}
	volatile.StoreUint32(signalIn(sig), v)
}

// ConnectInputConstant drives peripheral input sig with a constant level.
func ConnectInputConstant(sig Signal, high bool) {
	if sig >= numInSignals {
		return
	}
	v := uint32(inConstLow) | inSel
	if high {
		v = inConstHigh | inSel
	}
	volatile.StoreUint32(signalIn(sig), v)
}

// Disconnect returns the pin to plain GPIO input with no peripheral output,
// clearing open-drain and pull settings.
func (p Pin) Disconnect() {
	if !p.valid() {
		return
	}
	volatile.StoreUint32(p.out(), uint32(SigGPIOOut)|outOENSel)
	volatile.StoreUint32(reg(gpioEnW1TC), p.mask())
	update(p.cfg(), pinPadDriver, 0)
	update(p.mux(), muxWPU|muxWPD, 0)
}

func (p Pin) High() {
	if p.valid() {
		volatile.StoreUint32(reg(gpioOutW1TS), p.mask())
	}
}

func (p Pin) Low() {
	if p.valid() {
		volatile.StoreUint32(reg(gpioOutW1TC), p.mask())
	}
}

func (p Pin) Toggle() {
	if !p.valid() {
		return
	}
	if volatile.LoadUint32(reg(gpioOut))&p.mask() != 0 {
		p.Low()
	} else {
		p.High()
	}
}

func (p Pin) Set(on bool) {
	if on {
		p.High()
	} else {
		p.Low()
	}
}

// Get returns the pin's input level.
func (p Pin) Get() bool {
	if !p.valid() {
		return false
	}
	return volatile.LoadUint32(reg(gpioIn))&p.mask() != 0
}

func (p Pin) SetValue(value uint) error {
	if !p.valid() {
		return corehal.ErrInvalidPinout
	}
	p.Set(value != 0)
	return nil
}

func (p Pin) Value() (uint, error) {
	if !p.valid() {
		return 0, corehal.ErrInvalidPinout
	}
	if p.Get() {
		return 1, nil
	}
	return 0, nil
}

// SetMode configures the pin. Output connects the pin to its GPIO_OUT bit;
// AltFunction leaves the matrix routing to ConnectOutput/ConnectInput;
// Analog disables the digital input buffer and pulls (ADC pins: GPIO0-4).
func (p Pin) SetMode(mode corepin.Mode) {
	if !p.valid() {
		return
	}
	switch mode {
	case Input:
		p.SetIOMuxFunction(funcGPIO)
		volatile.StoreUint32(p.out(), uint32(SigGPIOOut)|outOENSel)
		volatile.StoreUint32(reg(gpioEnW1TC), p.mask())
		update(p.mux(), 0, muxIE)
	case Output:
		p.SetIOMuxFunction(funcGPIO)
		volatile.StoreUint32(p.out(), uint32(SigGPIOOut)|outOENSel)
		update(p.mux(), 0, muxIE) // keep input readable for Get
		volatile.StoreUint32(reg(gpioEnW1TS), p.mask())
	case AltFunction:
		p.SetIOMuxFunction(funcGPIO)
		update(p.mux(), 0, muxIE)
	case Analog:
		p.SetIOMuxFunction(funcGPIO)
		volatile.StoreUint32(reg(gpioEnW1TC), p.mask())
		update(p.mux(), muxIE|muxWPU|muxWPD, 0)
	}
}

func (p Pin) GetMode() corepin.Mode {
	if !p.valid() {
		return Input
	}
	mux := volatile.LoadUint32(p.mux())
	if mux&muxIE == 0 && volatile.LoadUint32(reg(gpioEnable))&p.mask() == 0 {
		return Analog
	}
	if volatile.LoadUint32(p.out())&0xFF != uint32(SigGPIOOut) {
		return AltFunction
	}
	if volatile.LoadUint32(reg(gpioEnable))&p.mask() != 0 {
		return Output
	}
	return Input
}

func (p Pin) SetOutputMode(mode corepin.OutputMode) {
	if !p.valid() {
		return
	}
	if mode == OpenDrain {
		update(p.cfg(), 0, pinPadDriver)
	} else {
		update(p.cfg(), pinPadDriver, 0)
	}
}

func (p Pin) GetOutputMode() corepin.OutputMode {
	if p.valid() && volatile.LoadUint32(p.cfg())&pinPadDriver != 0 {
		return OpenDrain
	}
	return PushPull
}

func (p Pin) SetSpeedMode(speed corepin.SpeedMode) {
	if speed == HighSpeed {
		p.SetDriveStrength(Drive40mA)
	} else {
		p.SetDriveStrength(Drive5mA)
	}
}

func (p Pin) GetSpeedMode() corepin.SpeedMode {
	if p.DriveStrength() >= Drive20mA {
		return HighSpeed
	}
	return LowSpeed
}

func (p Pin) SetDriveStrength(d Drive) {
	if p.valid() {
		update(p.mux(), muxDrvMask, uint32(d&3)<<muxDrvShift)
	}
}

func (p Pin) DriveStrength() Drive {
	if !p.valid() {
		return 0
	}
	return Drive((volatile.LoadUint32(p.mux()) & muxDrvMask) >> muxDrvShift)
}

func (p Pin) SetPullMode(mode corepin.PullMode) {
	if !p.valid() {
		return
	}
	switch mode {
	case PullUp:
		update(p.mux(), muxWPD, muxWPU)
	case PullDown:
		update(p.mux(), muxWPU, muxWPD)
	default:
		update(p.mux(), muxWPU|muxWPD, 0)
	}
}

func (p Pin) GetPullMode() corepin.PullMode {
	if !p.valid() {
		return NoPull
	}
	mux := volatile.LoadUint32(p.mux())
	switch {
	case mux&muxWPU != 0:
		return PullUp
	case mux&muxWPD != 0:
		return PullDown
	}
	return NoPull
}

// SetGlitchFilter enables the pad's input glitch filter (ignores pulses
// shorter than two APB cycles).
func (p Pin) SetGlitchFilter(on bool) {
	if !p.valid() {
		return
	}
	if on {
		update(p.mux(), 0, muxFilterEn)
	} else {
		update(p.mux(), muxFilterEn, 0)
	}
}

var handlers [NumPins]corepin.InterruptHandler[Pin]

// SetInterrupt calls fn from interrupt context when the pin sees mode. All
// pins share the GPIO interrupt source.
func (p Pin) SetInterrupt(mode corepin.IRQMode, fn corepin.InterruptHandler[Pin]) {
	if !p.valid() {
		return
	}
	state := rv32.DisableInterrupts()
	handlers[p] = fn
	if mode == NoEdge || fn == nil {
		update(p.cfg(), pinIntTypeMask|pinIntEnaMask, 0)
	} else {
		volatile.StoreUint32(reg(gpioStatusW1TC), p.mask())
		update(p.cfg(), pinIntTypeMask|pinIntEnaMask, uint32(mode)<<pinIntTypeShift|pinIntEnaCPU)
		esp32c3.IrqGpio.Enable()
	}
	rv32.EnableInterrupts(state)
}

func (p Pin) ClearInterrupt() {
	p.SetInterrupt(NoEdge, nil)
}

//sigo:interrupt gpioHandler GpioHandler
func gpioHandler() {
	status := volatile.LoadUint32(reg(gpioStatus))
	volatile.StoreUint32(reg(gpioStatusW1TC), status)
	for p := Pin(0); p < NumPins; p++ {
		if status&p.mask() != 0 {
			if fn := handlers[p]; fn != nil {
				fn(p)
			}
		}
	}
}
