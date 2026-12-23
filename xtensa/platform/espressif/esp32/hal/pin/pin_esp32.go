//go:build esp32

// Package pin drives the ESP32 GPIOs (GPIO0..GPIO39; 24 and 28..31 do not
// exist): pad configuration in IO_MUX, input and output through the GPIO
// block, and routing of peripheral signals through the GPIO matrix.
//
// GPIO6..11 connect internally to the module's SPI flash: leave them alone.
// GPIO34..39 are input-only and have no internal pull-up or pull-down
// resistors. GPIO0, GPIO2, GPIO5, GPIO12 and GPIO15 are boot strapping pins.
package pin

import (
	"unsafe"
	"volatile"

	corepin "pkg.si-go.dev/chip/core/hal/pin"
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32"
)

// Pin is a GPIO number (0..39; 24 and 28..31 do not exist).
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
	GPIO22 Pin = 22
	GPIO23 Pin = 23
	GPIO25 Pin = 25
	GPIO26 Pin = 26
	GPIO27 Pin = 27
	GPIO32 Pin = 32
	GPIO33 Pin = 33
	GPIO34 Pin = 34
	GPIO35 Pin = 35
	GPIO36 Pin = 36
	GPIO37 Pin = 37
	GPIO38 Pin = 38
	GPIO39 Pin = 39

	NumPins = 40
	NoPin   = Pin(0xFF)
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

// Signal is a GPIO matrix peripheral signal (ESP-IDF esp32/soc/gpio_sig_map.h).
type Signal uint16

const (
	SigHSPICLK Signal = 8
	SigHSPIQ   Signal = 9
	SigHSPID   Signal = 10
	SigHSPICS0 Signal = 11

	SigU0RXD Signal = 14 // input
	SigU0TXD Signal = 14 // output
	SigU0CTS Signal = 15
	SigU0RTS Signal = 15
	SigU0DSR Signal = 16
	SigU0DTR Signal = 16
	SigU1RXD Signal = 17
	SigU1TXD Signal = 17
	SigU1CTS Signal = 18
	SigU1RTS Signal = 18

	SigI2C0SCL Signal = 29
	SigI2C0SDA Signal = 30

	SigVSPICLK Signal = 63
	SigVSPIQ   Signal = 64
	SigVSPID   Signal = 65
	SigVSPICS0 Signal = 68

	SigLEDCHS0 Signal = 71
	SigLEDCHS1 Signal = 72
	SigLEDCHS2 Signal = 73
	SigLEDCHS3 Signal = 74
	SigLEDCHS4 Signal = 75
	SigLEDCHS5 Signal = 76
	SigLEDCHS6 Signal = 77
	SigLEDCHS7 Signal = 78

	SigLEDCLS0 Signal = 79
	SigLEDCLS1 Signal = 80
	SigLEDCLS2 Signal = 81
	SigLEDCLS3 Signal = 82
	SigLEDCLS4 Signal = 83
	SigLEDCLS5 Signal = 84
	SigLEDCLS6 Signal = 85
	SigLEDCLS7 Signal = 86

	// RMT channel n's input is SigRMTIn0+n and output is SigRMTOut0+n (n = 0..7).
	SigRMTIn0  Signal = 83
	SigRMTOut0 Signal = 87

	SigI2C1SCL Signal = 95
	SigI2C1SDA Signal = 96

	SigU2RXD Signal = 198
	SigU2TXD Signal = 198
	SigU2CTS Signal = 199
	SigU2RTS Signal = 199

	SigGPIOOut   Signal = 256
	numInSignals        = 256
)

// Register addresses (ESP32 TRM).
const (
	gpioBase       = 0x3FF4_4000
	gpioOut        = gpioBase + 0x04 // OUT1 at +0x10 (stride +0x0C)
	gpioOutW1TS    = gpioBase + 0x08
	gpioOutW1TC    = gpioBase + 0x0C
	gpioEnable     = gpioBase + 0x20 // ENABLE1 at +0x2C (stride +0x0C)
	gpioEnW1TS     = gpioBase + 0x24
	gpioEnW1TC     = gpioBase + 0x28
	gpioIn         = gpioBase + 0x3C // IN1 at +0x40
	gpioStatus     = gpioBase + 0x44 // STATUS1 at +0x50 (stride +0x0C)
	gpioStatusW1TC = gpioBase + 0x4C
	gpioPin0       = gpioBase + 0x88
	gpioFuncIn0    = gpioBase + 0x130
	gpioFuncOut0   = gpioBase + 0x530

	ioMuxBase = 0x3FF4_9000

	muxMCUSelShift = 12
	muxMCUSelMask  = 7 << muxMCUSelShift
	muxDrvShift    = 10
	muxDrvMask     = 3 << muxDrvShift
	muxIE          = 1 << 9
	muxWPU         = 1 << 8
	muxWPD         = 1 << 7

	// On ESP32, IO_MUX function 2 selects the GPIO matrix on every pad.
	funcGPIO = 2

	pinPadDriver    = 1 << 2 // open drain
	pinIntTypeShift = 7
	pinIntTypeMask  = 7 << pinIntTypeShift
	pinIntEnaShift  = 13
	pinIntEnaMask   = 0x1F << pinIntEnaShift
	// On ESP32, INT_ENA bit 2 (bit 15 of GPIO_PINn) enables PRO_CPU interrupts.
	pinIntEnaPROCPU = 4 << pinIntEnaShift

	inSel       = 1 << 7 // route through GPIO matrix
	inInv       = 1 << 6
	inConstHigh = 0x38
	inConstLow  = 0x30

	outInv    = 1 << 9
	outOENSel = 1 << 10

	rtcIOBase = 0x3FF4_8400
)

// ioMuxOff maps each ESP32 GPIO number to its IO_MUX register offset from
// ioMuxBase (0 = nonexistent pin).
var ioMuxOff = [NumPins]uint8{
	0x44, // GPIO0
	0x88, // GPIO1 (U0TXD)
	0x40, // GPIO2
	0x84, // GPIO3 (U0RXD)
	0x48, // GPIO4
	0x6C, // GPIO5
	0x60, // GPIO6 (SD_CLK)
	0x64, // GPIO7 (SD_DATA0)
	0x68, // GPIO8 (SD_DATA1)
	0x54, // GPIO9 (SD_DATA2)
	0x58, // GPIO10 (SD_DATA3)
	0x5C, // GPIO11 (SD_CMD)
	0x34, // GPIO12 (MTDI)
	0x38, // GPIO13 (MTCK)
	0x30, // GPIO14 (MTMS)
	0x3C, // GPIO15 (MTDO)
	0x4C, // GPIO16
	0x50, // GPIO17
	0x70, // GPIO18
	0x74, // GPIO19
	0x78, // GPIO20
	0x7C, // GPIO21
	0x80, // GPIO22
	0x8C, // GPIO23
	0x00, // 24 (none)
	0x24, // GPIO25
	0x28, // GPIO26
	0x2C, // GPIO27
	0x00, // 28 (none)
	0x00, // 29 (none)
	0x00, // 30 (none)
	0x00, // 31 (none)
	0x1C, // GPIO32
	0x20, // GPIO33
	0x14, // GPIO34 (input-only)
	0x18, // GPIO35 (input-only)
	0x04, // GPIO36 (SENSOR_VP, input-only)
	0x08, // GPIO37 (SENSOR_CAPP, input-only)
	0x0C, // GPIO38 (SENSOR_CAPN, input-only)
	0x10, // GPIO39 (SENSOR_VN, input-only)
}

type rtcPadInfo struct {
	off    uint8 // offset from rtcIOBase (0 if not an RTC pad)
	muxBit uint8 // MUX_SEL bit (1 = RTC, 0 = digital)
	ieBit  uint8 // FUN_IE bit
	rueBit uint8 // RUE bit (0 if input-only)
	rdeBit uint8 // RDE bit (0 if input-only)
}

var rtcPads = [NumPins]rtcPadInfo{
	0:  {off: 0x98, muxBit: 19, ieBit: 13, rueBit: 27, rdeBit: 28}, // TOUCH_PAD1
	2:  {off: 0x9C, muxBit: 19, ieBit: 13, rueBit: 27, rdeBit: 28}, // TOUCH_PAD2
	4:  {off: 0x94, muxBit: 19, ieBit: 13, rueBit: 27, rdeBit: 28}, // TOUCH_PAD0
	12: {off: 0xA8, muxBit: 19, ieBit: 13, rueBit: 27, rdeBit: 28}, // TOUCH_PAD5
	13: {off: 0xA4, muxBit: 19, ieBit: 13, rueBit: 27, rdeBit: 28}, // TOUCH_PAD4
	14: {off: 0xAC, muxBit: 19, ieBit: 13, rueBit: 27, rdeBit: 28}, // TOUCH_PAD6
	15: {off: 0xA0, muxBit: 19, ieBit: 13, rueBit: 27, rdeBit: 28}, // TOUCH_PAD3
	25: {off: 0x84, muxBit: 17, ieBit: 11, rueBit: 27, rdeBit: 28}, // PAD_DAC1
	26: {off: 0x88, muxBit: 17, ieBit: 11, rueBit: 27, rdeBit: 28}, // PAD_DAC2
	27: {off: 0xB0, muxBit: 19, ieBit: 13, rueBit: 27, rdeBit: 28}, // TOUCH_PAD7
	32: {off: 0x8C, muxBit: 17, ieBit: 5, rueBit: 22, rdeBit: 23},  // XTAL_32K_PAD (X32P)
	33: {off: 0x8C, muxBit: 18, ieBit: 11, rueBit: 27, rdeBit: 28}, // XTAL_32K_PAD (X32N)
	34: {off: 0x80, muxBit: 29, ieBit: 23},                         // ADC_PAD (ADC1)
	35: {off: 0x80, muxBit: 28, ieBit: 18},                         // ADC_PAD (ADC2)
	36: {off: 0x7C, muxBit: 24, ieBit: 19},                         // SENSOR_PADS (SENSE1)
	37: {off: 0x7C, muxBit: 25, ieBit: 14},                         // SENSOR_PADS (SENSE2)
	38: {off: 0x7C, muxBit: 26, ieBit: 9},                          // SENSOR_PADS (SENSE3)
	39: {off: 0x7C, muxBit: 27, ieBit: 4},                          // SENSOR_PADS (SENSE4)
}

func reg(addr uintptr) *uint32 { return (*uint32)(unsafe.Pointer(addr)) }

func update(r *uint32, clear, set uint32) {
	volatile.StoreUint32(r, volatile.LoadUint32(r)&^clear|set)
}

func (p Pin) valid() bool     { return p < NumPins && ioMuxOff[p] != 0 }
func (p Pin) inputOnly() bool { return p >= 34 && p <= 39 }

func (p Pin) bank() (off uintptr, mask uint32) {
	if p < 32 {
		return 0, 1 << p
	}
	return 0x0C, 1 << (p - 32)
}

func (p Pin) mux() *uint32 { return reg(ioMuxBase + uintptr(ioMuxOff[p])) }
func (p Pin) cfg() *uint32 { return reg(gpioPin0 + uintptr(p)*4) }
func (p Pin) out() *uint32 { return reg(gpioFuncOut0 + uintptr(p)*4) }

func signalIn(sig Signal) *uint32 { return reg(gpioFuncIn0 + uintptr(sig)*4) }

func (p Pin) setEnable(on bool) {
	if p.inputOnly() {
		return
	}
	off, m := p.bank()
	if on {
		volatile.StoreUint32(reg(gpioEnW1TS+off), m)
	} else {
		volatile.StoreUint32(reg(gpioEnW1TC+off), m)
	}
}

func (p Pin) enabled() bool {
	if p.inputOnly() {
		return false
	}
	off, m := p.bank()
	return volatile.LoadUint32(reg(gpioEnable+off))&m != 0
}

func (p Pin) setRTCMux(rtc bool) {
	if !p.valid() {
		return
	}
	info := rtcPads[p]
	if info.off == 0 {
		return
	}
	r := reg(rtcIOBase + uintptr(info.off))
	muxMask := uint32(1) << info.muxBit
	if rtc {
		clr := uint32(1) << info.ieBit
		if info.rueBit != 0 {
			clr |= (uint32(1) << info.rueBit) | (uint32(1) << info.rdeBit)
		}
		update(r, clr, muxMask)
	} else {
		update(r, muxMask, 0)
	}
}

// SetIOMuxFunction selects the pin's IO_MUX function directly, bypassing
// the GPIO matrix (function 2 is the GPIO matrix on ESP32).
func (p Pin) SetIOMuxFunction(fn uint8) {
	if p.valid() {
		p.setRTCMux(false)
		update(p.mux(), muxMCUSelMask, uint32(fn)<<muxMCUSelShift)
	}
}

// ConnectOutput routes peripheral output sig to the pin and enables the
// pin's output driver.
func (p Pin) ConnectOutput(sig Signal, invert bool) {
	if !p.valid() || p.inputOnly() {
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
// input buffer.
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
	if !p.inputOnly() {
		volatile.StoreUint32(p.out(), uint32(SigGPIOOut)|outOENSel)
		p.setEnable(false)
		update(p.cfg(), pinPadDriver, 0)
		p.SetPullMode(PullNone)
	}
}

func (p Pin) High() {
	if p.valid() && !p.inputOnly() {
		off, m := p.bank()
		volatile.StoreUint32(reg(gpioOutW1TS+off), m)
	}
}

func (p Pin) Low() {
	if p.valid() && !p.inputOnly() {
		off, m := p.bank()
		volatile.StoreUint32(reg(gpioOutW1TC+off), m)
	}
}

func (p Pin) Toggle() {
	if !p.valid() || p.inputOnly() {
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

// SetMode configures the pin.
func (p Pin) SetMode(mode corepin.Mode) {
	if !p.valid() {
		return
	}
	switch mode {
	case Input:
		p.SetIOMuxFunction(funcGPIO)
		if !p.inputOnly() {
			volatile.StoreUint32(p.out(), uint32(SigGPIOOut)|outOENSel)
			p.setEnable(false)
		}
		update(p.mux(), 0, muxIE)
	case Output:
		if p.inputOnly() {
			return
		}
		p.SetIOMuxFunction(funcGPIO)
		volatile.StoreUint32(p.out(), uint32(SigGPIOOut)|outOENSel)
		update(p.mux(), 0, muxIE)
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
	if !p.inputOnly() && volatile.LoadUint32(p.out())&0x1FF != uint32(SigGPIOOut) {
		return AltFunction
	}
	if p.enabled() {
		return Output
	}
	return Input
}

func (p Pin) SetOutputMode(mode corepin.OutputMode) {
	if !p.valid() || p.inputOnly() {
		return
	}
	if mode == OpenDrain {
		update(p.cfg(), 0, pinPadDriver)
	} else {
		update(p.cfg(), pinPadDriver, 0)
	}
}

func (p Pin) GetOutputMode() corepin.OutputMode {
	if p.valid() && !p.inputOnly() && volatile.LoadUint32(p.cfg())&pinPadDriver != 0 {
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
	if p.valid() && !p.inputOnly() {
		update(p.mux(), muxDrvMask, uint32(d&3)<<muxDrvShift)
	}
}

func (p Pin) DriveStrength() Drive {
	if !p.valid() || p.inputOnly() {
		return 0
	}
	return Drive((volatile.LoadUint32(p.mux()) & muxDrvMask) >> muxDrvShift)
}

func (p Pin) SetPullMode(mode corepin.PullMode) {
	if !p.valid() || p.inputOnly() {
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
	// Mirror pulls on RTC pads whose pull resistors live in RTC_IO.
	if info := rtcPads[p]; info.off != 0 && info.rueBit != 0 {
		r := reg(rtcIOBase + uintptr(info.off))
		up := uint32(1) << info.rueBit
		down := uint32(1) << info.rdeBit
		switch mode {
		case PullUp:
			update(r, down, up)
		case PullDown:
			update(r, up, down)
		default:
			update(r, up|down, 0)
		}
	}
}

func (p Pin) GetPullMode() corepin.PullMode {
	if !p.valid() || p.inputOnly() {
		return PullNone
	}
	if info := rtcPads[p]; info.off != 0 && info.rueBit != 0 {
		v := volatile.LoadUint32(reg(rtcIOBase + uintptr(info.off)))
		if v&(uint32(1)<<info.rueBit) != 0 {
			return PullUp
		}
		if v&(uint32(1)<<info.rdeBit) != 0 {
			return PullDown
		}
		return PullNone
	}
	v := volatile.LoadUint32(p.mux())
	switch {
	case v&muxWPU != 0:
		return PullUp
	case v&muxWPD != 0:
		return PullDown
	}
	return PullNone
}

var handlers [NumPins]corepin.InterruptHandler[Pin]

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

// SetInterrupt calls fn from interrupt context when the pin sees mode.
func (p Pin) SetInterrupt(mode corepin.IRQMode, fn corepin.InterruptHandler[Pin]) {
	if !p.valid() {
		return
	}
	state := esp32.Lock()
	handlers[p] = fn
	if mode == NoEdge || fn == nil {
		update(p.cfg(), pinIntTypeMask|pinIntEnaMask, 0)
	} else {
		off, m := p.bank()
		volatile.StoreUint32(reg(gpioStatusW1TC+off), m)
		update(p.cfg(), pinIntTypeMask|pinIntEnaMask, intType(mode)<<pinIntTypeShift|pinIntEnaPROCPU)
		esp32.IrqGpio.Enable()
	}
	esp32.Unlock(state)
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
