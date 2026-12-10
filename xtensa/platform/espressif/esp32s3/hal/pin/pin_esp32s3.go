//go:build esp32s3

// Package pin drives the ESP32-S3 GPIOs (GPIO0..GPIO21, GPIO26..GPIO48):
// pad configuration in IO_MUX, input and output through the GPIO block,
// and routing of peripheral signals to any pin through the GPIO matrix.
//
// GPIO26-32 connect to the SPI flash on every module, and on chips with
// octal PSRAM (ESP32-S3R8, R8V, R16V) so do GPIO33-37: leave them alone.
// GPIO0, GPIO3, GPIO45 and GPIO46 are strapping pins; GPIO19/20 are the
// USB D-/D+; GPIO43/44 are UART0's TX/RX after reset.
package pin

import (
	"unsafe"
	"volatile"

	corepin "pkg.si-go.dev/chip/core/hal/pin"
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32s3"
)

// Pin is a GPIO number (0..48; 22..25 do not exist).
type Pin uint8

var _ corepin.Pin[Pin] = Pin(0)

const (
	GPIO0  Pin = 0
	GPIO1  Pin = 1
	GPIO2  Pin = 2
	GPIO3  Pin = 3
	GPIO4  Pin = 4
	GPIO5  Pin = 5
	GPIO6  Pin = 6
	GPIO7  Pin = 7
	GPIO8  Pin = 8
	GPIO9  Pin = 9
	GPIO10 Pin = 10
	GPIO11 Pin = 11
	GPIO12 Pin = 12
	GPIO13 Pin = 13
	GPIO14 Pin = 14
	GPIO15 Pin = 15
	GPIO16 Pin = 16
	GPIO17 Pin = 17
	GPIO18 Pin = 18
	GPIO19 Pin = 19
	GPIO20 Pin = 20
	GPIO21 Pin = 21
	GPIO26 Pin = 26
	GPIO27 Pin = 27
	GPIO28 Pin = 28
	GPIO29 Pin = 29
	GPIO30 Pin = 30
	GPIO31 Pin = 31
	GPIO32 Pin = 32
	GPIO33 Pin = 33
	GPIO34 Pin = 34
	GPIO35 Pin = 35
	GPIO36 Pin = 36
	GPIO37 Pin = 37
	GPIO38 Pin = 38
	GPIO39 Pin = 39
	GPIO40 Pin = 40
	GPIO41 Pin = 41
	GPIO42 Pin = 42
	GPIO43 Pin = 43
	GPIO44 Pin = 44
	GPIO45 Pin = 45
	GPIO46 Pin = 46
	GPIO47 Pin = 47
	GPIO48 Pin = 48

	NumPins = 49
	NoPin   = Pin(0xFF)

	// NumRTCPins is the number of pads the RTC domain also reaches
	// (GPIO0..GPIO21): the ADC, touch and RTC GPIO pads.
	NumRTCPins = 22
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
	LowLevel    = corepin.LowLevel
	HighLevel   = corepin.HighLevel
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

// Signal is a GPIO matrix peripheral signal (ESP-IDF gpio_sig_map.h).
// Inputs and outputs share numbers: U0RXD in and U0TXD out are both 12.
type Signal uint16

const (
	SigU0RXD Signal = 12 // input
	SigU0TXD Signal = 12 // output
	SigU0CTS Signal = 13 // input
	SigU0RTS Signal = 13 // output
	SigU0DSR Signal = 14 // input
	SigU0DTR Signal = 14 // output
	SigU1RXD Signal = 15
	SigU1TXD Signal = 15
	SigU1CTS Signal = 16
	SigU1RTS Signal = 16
	SigU1DSR Signal = 17
	SigU1DTR Signal = 17
	SigU2RXD Signal = 18
	SigU2TXD Signal = 18
	SigU2CTS Signal = 19
	SigU2RTS Signal = 19
	SigU2DSR Signal = 20
	SigU2DTR Signal = 20

	SigI2S1MCLK Signal = 21
	SigI2S0OBCK Signal = 22
	SigI2S0MCLK Signal = 23
	SigI2S0OWS  Signal = 24
	SigI2S0ISD  Signal = 25 // input
	SigI2S0OSD  Signal = 25 // output
	SigI2S0IBCK Signal = 26
	SigI2S0IWS  Signal = 27
	SigI2S1OBCK Signal = 28
	SigI2S1OWS  Signal = 29
	SigI2S1ISD  Signal = 30 // input
	SigI2S1OSD  Signal = 30 // output
	SigI2S1IBCK Signal = 31
	SigI2S1IWS  Signal = 32

	// Pulse counter unit u (0..3) inputs: signal and control of channels
	// 0 and 1 (see PCNTSignal).
	SigPCNTSigCh0In0  Signal = 33
	SigPCNTSigCh1In0  Signal = 34
	SigPCNTCtrlCh0In0 Signal = 35
	SigPCNTCtrlCh1In0 Signal = 36

	SigSPI3CLK Signal = 66
	SigSPI3Q   Signal = 67
	SigSPI3D   Signal = 68
	SigSPI3HD  Signal = 69
	SigSPI3WP  Signal = 70
	SigSPI3CS0 Signal = 71

	SigLEDC0 Signal = 73
	SigLEDC1 Signal = 74
	SigLEDC2 Signal = 75
	SigLEDC3 Signal = 76
	SigLEDC4 Signal = 77
	SigLEDC5 Signal = 78
	SigLEDC6 Signal = 79
	SigLEDC7 Signal = 80

	// RMT channel n's output is SigRMT0+n for the TX channels 0..3, and
	// channel 4+n's input is SigRMT0+n.
	SigRMT0 Signal = 81
	SigRMT1 Signal = 82
	SigRMT2 Signal = 83
	SigRMT3 Signal = 84

	SigI2C0SCL Signal = 89
	SigI2C0SDA Signal = 90
	SigI2C1SCL Signal = 91
	SigI2C1SDA Signal = 92

	SigFSPICLK Signal = 101
	SigFSPIQ   Signal = 102
	SigFSPID   Signal = 103
	SigFSPIHD  Signal = 104
	SigFSPIWP  Signal = 105
	SigFSPICS0 Signal = 110
	SigFSPICS1 Signal = 111
	SigFSPICS2 Signal = 112

	SigTWAIRX       Signal = 116 // input
	SigTWAITX       Signal = 116 // output
	SigTWAIBusOffOn Signal = 117
	SigTWAIClkOut   Signal = 118

	SigMCPWM0Out0A Signal = 160
	SigMCPWM0Out0B Signal = 161
	SigMCPWM0Out1A Signal = 162
	SigMCPWM0Out1B Signal = 163
	SigMCPWM0Out2A Signal = 164
	SigMCPWM0Out2B Signal = 165
	SigMCPWM1Out0A Signal = 166
	SigMCPWM1Out0B Signal = 167
	SigMCPWM1Out1A Signal = 168
	SigMCPWM1Out1B Signal = 169
	SigMCPWM1Out2A Signal = 170
	SigMCPWM1Out2B Signal = 171

	// SD/MMC host slot 1 signals; slot 2's follow each (SigSDHostCClk1+1
	// and so on). Data lines 0-3 of slot 1 are SigSDHostData10..13.
	SigSDHostCClk1   Signal = 172 // output
	SigSDHostCCmd1   Signal = 178
	SigSDHostData10  Signal = 180
	SigSDHostData11  Signal = 181
	SigSDHostData12  Signal = 182
	SigSDHostData13  Signal = 183
	SigSDHostData14  Signal = 184
	SigSDHostData15  Signal = 185
	SigSDHostData16  Signal = 186
	SigSDHostData17  Signal = 187
	SigSDHostCDetect Signal = 194 // input, slot 1, active low
	SigSDHostWP      Signal = 196 // input, slot 1

	SigGPIOOut   Signal = 256
	numInSignals        = 256
)

// PCNTSignal returns pulse-counter unit u's signal (ctrl false) or control
// (ctrl true) input of channel ch.
func PCNTSignal(unit, ch uint8, ctrl bool) Signal {
	s := SigPCNTSigCh0In0 + Signal(unit)*4 + Signal(ch)
	if ctrl {
		s += 2
	}
	return s
}

// Registers.
const (
	gpioBase       = 0x6000_4000
	gpioOut        = gpioBase + 0x04 // GPIO_OUT1 at +0x0C
	gpioOutW1TS    = gpioBase + 0x08
	gpioOutW1TC    = gpioBase + 0x0C
	gpioEnable     = gpioBase + 0x20 // GPIO_ENABLE1 at +0x0C
	gpioEnW1TS     = gpioBase + 0x24
	gpioEnW1TC     = gpioBase + 0x28
	gpioIn         = gpioBase + 0x3C // GPIO_IN1 at +0x04
	gpioStatus     = gpioBase + 0x44 // GPIO_STATUS1 at +0x0C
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
	pinIntEnaPROCPU = 1 << pinIntEnaShift

	inSel       = 1 << 7 // route the signal through the matrix
	inInv       = 1 << 6
	inConstHigh = 0x38
	inConstLow  = 0x3C

	outInv    = 1 << 9
	outOENSel = 1 << 10 // output enable from GPIO_ENABLE rather than the peripheral

	// RTC_IO pad registers of GPIO0..21 (TOUCH_PAD0..RTC_PAD21).
	rtcIOPad0     = 0x6000_8400 + 0x84
	rtcPadMuxSel  = 1 << 19 // pad belongs to the RTC domain
	rtcPadFunIE   = 1 << 13
	rtcPadRUE     = 1 << 27
	rtcPadRDE     = 1 << 28
	rtcPadFunMask = 3 << 17
)

func reg(addr uintptr) *uint32 { return (*uint32)(unsafe.Pointer(addr)) }

func update(r *uint32, clear, set uint32) {
	volatile.StoreUint32(r, volatile.LoadUint32(r)&^clear|set)
}

func (p Pin) valid() bool { return p < NumPins && (p < 22 || p > 25) }

// bank returns the offset of the pin's GPIO_x1 register from GPIO_x (0 for
// GPIO0..31, 0x0C for 32..48: OUT1, ENABLE1 and STATUS1 sit three words
// past their first-bank twins) and the pin's bit.
func (p Pin) bank() (off uintptr, mask uint32) {
	if p < 32 {
		return 0, 1 << p
	}
	return 0x0C, 1 << (p - 32)
}

func (p Pin) mux() *uint32    { return reg(ioMuxGPIO0 + uintptr(p)*4) }
func (p Pin) cfg() *uint32    { return reg(gpioPin0 + uintptr(p)*4) }
func (p Pin) out() *uint32    { return reg(gpioFuncOut0 + uintptr(p)*4) }
func (p Pin) rtcPad() *uint32 { return reg(rtcIOPad0 + uintptr(p)*4) }

func signalIn(sig Signal) *uint32 { return reg(gpioFuncIn0 + uintptr(sig)*4) }

func (p Pin) setEnable(on bool) {
	off, m := p.bank()
	if on {
		volatile.StoreUint32(reg(gpioEnW1TS+off), m)
	} else {
		volatile.StoreUint32(reg(gpioEnW1TC+off), m)
	}
}

func (p Pin) enabled() bool {
	off, m := p.bank()
	return volatile.LoadUint32(reg(gpioEnable+off))&m != 0
}

// setRTCMux hands an RTC-capable pad to the RTC domain (for the ADC and
// touch sensors) or back to the digital IO_MUX.
func (p Pin) setRTCMux(rtc bool) {
	if p >= NumRTCPins {
		return
	}
	if rtc {
		update(p.rtcPad(), rtcPadFunIE|rtcPadRUE|rtcPadRDE|rtcPadFunMask, rtcPadMuxSel)
	} else {
		update(p.rtcPad(), rtcPadMuxSel, 0)
	}
}

// rtcMuxed reports whether the pad belongs to the RTC domain, whose pad
// register then holds its pulls.
func (p Pin) rtcMuxed() bool {
	return p < NumRTCPins && volatile.LoadUint32(p.rtcPad())&rtcPadMuxSel != 0
}

// SetIOMuxFunction selects the pin's IO_MUX function directly, bypassing
// the GPIO matrix (function 1 is the matrix; see the TRM's IO MUX table).
func (p Pin) SetIOMuxFunction(fn uint8) {
	if p.valid() {
		p.setRTCMux(false)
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
	p.setEnable(true)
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
	p.setEnable(false)
	update(p.cfg(), pinPadDriver, 0)
	update(p.mux(), muxWPU|muxWPD, 0)
}

func (p Pin) High() {
	if p.valid() {
		off, m := p.bank()
		volatile.StoreUint32(reg(gpioOutW1TS+off), m)
	}
}

func (p Pin) Low() {
	if p.valid() {
		off, m := p.bank()
		volatile.StoreUint32(reg(gpioOutW1TC+off), m)
	}
}

func (p Pin) Toggle() {
	if !p.valid() {
		return
	}
	off, m := p.bank()
	if volatile.LoadUint32(reg(gpioOut+off))&m != 0 {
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
	m := uint32(1) << (p % 32)
	in := uintptr(gpioIn)
	if p >= 32 {
		in += 4
	}
	return volatile.LoadUint32(reg(in))&m != 0
}

// SetMode configures the pin. Output connects the pin to its GPIO_OUT bit;
// AltFunction leaves the matrix routing to ConnectOutput/ConnectInput;
// Analog hands the pad to the RTC domain with its digital input buffer and
// pulls off (ADC and touch pads: GPIO1..20).
func (p Pin) SetMode(mode corepin.Mode) {
	if !p.valid() {
		return
	}
	switch mode {
	case Input:
		p.SetIOMuxFunction(funcGPIO)
		volatile.StoreUint32(p.out(), uint32(SigGPIOOut)|outOENSel)
		p.setEnable(false)
		update(p.mux(), 0, muxIE)
	case Output:
		p.SetIOMuxFunction(funcGPIO)
		volatile.StoreUint32(p.out(), uint32(SigGPIOOut)|outOENSel)
		update(p.mux(), 0, muxIE) // keep input readable for Get
		p.setEnable(true)
	case AltFunction:
		p.SetIOMuxFunction(funcGPIO)
		update(p.mux(), 0, muxIE)
	case Analog:
		p.SetIOMuxFunction(funcGPIO)
		p.setEnable(false)
		update(p.mux(), muxIE|muxWPU|muxWPD, 0)
		p.setRTCMux(true)
	}
}

func (p Pin) GetMode() corepin.Mode {
	if !p.valid() {
		return Input
	}
	mux := volatile.LoadUint32(p.mux())
	if mux&muxIE == 0 && !p.enabled() {
		return Analog
	}
	if volatile.LoadUint32(p.out())&0x1FF != uint32(SigGPIOOut) {
		return AltFunction
	}
	if p.enabled() {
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
	r, up, down := p.mux(), uint32(muxWPU), uint32(muxWPD)
	if p.rtcMuxed() {
		r, up, down = p.rtcPad(), rtcPadRUE, rtcPadRDE
	}
	switch mode {
	case PullUp:
		update(r, down, up)
	case PullDown:
		update(r, up, down)
	default:
		update(r, up|down, 0)
	}
}

func (p Pin) GetPullMode() corepin.PullMode {
	if !p.valid() {
		return PullNone
	}
	r, up, down := p.mux(), uint32(muxWPU), uint32(muxWPD)
	if p.rtcMuxed() {
		r, up, down = p.rtcPad(), rtcPadRUE, rtcPadRDE
	}
	v := volatile.LoadUint32(r)
	switch {
	case v&up != 0:
		return PullUp
	case v&down != 0:
		return PullDown
	}
	return PullNone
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

// intType maps mode to the GPIO_PINn_INT_TYPE field (1 rising, 2 falling,
// 3 any edge, 4 low level, 5 high level).
func intType(mode corepin.IRQMode) uint32 {
	switch mode {
	case LowLevel:
		return 4
	case HighLevel:
		return 5
	default:
		return uint32(mode)
	}
}

// SetInterrupt calls fn from interrupt context, on core 0, when the pin
// sees mode. All pins share the GPIO interrupt source.
func (p Pin) SetInterrupt(mode corepin.IRQMode, fn corepin.InterruptHandler[Pin]) {
	if !p.valid() {
		return
	}
	state := esp32s3.Lock()
	handlers[p] = fn
	if mode == NoEdge || fn == nil {
		update(p.cfg(), pinIntTypeMask|pinIntEnaMask, 0)
	} else {
		off, m := p.bank()
		volatile.StoreUint32(reg(gpioStatusW1TC+off), m)
		update(p.cfg(), pinIntTypeMask|pinIntEnaMask, intType(mode)<<pinIntTypeShift|pinIntEnaPROCPU)
		esp32s3.IrqGpio.Enable()
	}
	esp32s3.Unlock(state)
}

func (p Pin) ClearInterrupt() {
	p.SetInterrupt(NoEdge, nil)
}

//sigo:interrupt gpioHandler GpioHandler
func gpioHandler() {
	for _, off := range [2]uintptr{0, 0x0C} {
		status := volatile.LoadUint32(reg(gpioStatus + off))
		if status == 0 {
			continue
		}
		volatile.StoreUint32(reg(gpioStatusW1TC+off), status)
		base := Pin(0)
		if off != 0 {
			base = 32
		}
		for status != 0 {
			b := Pin(0)
			for status&(1<<b) == 0 {
				b++
			}
			status &^= 1 << b
			if fn := handlers[base+b]; fn != nil {
				fn(base + b)
			}
		}
	}
}
