//go:build rp2350

// Package pin drives RP2350 Bank 0 GPIOs (GPIO0..GPIO47) through SIO,
// IO_BANK0 function select, and PADS_BANK0 pad control.
package pin

import (
	"unsafe"
	"volatile"

	"pkg.si-go.dev/chip/arm/cortexm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2350"
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2350/reg/io_bank0"
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2350/reg/pads_bank0"
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2350/reg/sio"
	corehal "pkg.si-go.dev/chip/core/hal"
	corepin "pkg.si-go.dev/chip/core/hal/pin"
)

// Pin is a Bank 0 GPIO number (0..47; RP2350A bonds out 0..29).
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
	GPIO22
	GPIO23
	GPIO24
	GPIO25
	GPIO26
	GPIO27
	GPIO28
	GPIO29
	GPIO30
	GPIO31
	GPIO32
	GPIO33
	GPIO34
	GPIO35
	GPIO36
	GPIO37
	GPIO38
	GPIO39
	GPIO40
	GPIO41
	GPIO42
	GPIO43
	GPIO44
	GPIO45
	GPIO46
	GPIO47

	NumPins = 48
	NoPin   = Pin(0xFF)
)

// Function is an IO_BANK0 GPIOx_CTRL.FUNCSEL value (see RP2350 datasheet 9.4).
type Function uint8

const (
	FuncHSTX    Function = 0
	FuncSPI     Function = 1
	FuncUART    Function = 2
	FuncI2C     Function = 3
	FuncPWM     Function = 4
	FuncSIO     Function = 5
	FuncPIO0    Function = 6
	FuncPIO1    Function = 7
	FuncPIO2    Function = 8
	FuncGPCK    Function = 9
	FuncUSB     Function = 10
	FuncUARTAux Function = 11
	FuncNull    Function = 0x1F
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

// Speed modes map to pad slew rate (slow/fast).
const (
	LowSpeed  corepin.SpeedMode = 0
	HighSpeed corepin.SpeedMode = 1
)

// Pad control bits (PADS_BANK0 GPIOx).
const (
	padSlewFast = pads_bank0.RegisterGpio0FieldSlewfastMask
	padSchmitt  = pads_bank0.RegisterGpio0FieldSchmittMask
	padPDE      = pads_bank0.RegisterGpio0FieldPdeMask
	padPUE      = pads_bank0.RegisterGpio0FieldPueMask
	padDrive    = pads_bank0.RegisterGpio0FieldDriveMask
	padIE       = pads_bank0.RegisterGpio0FieldIeMask
	padOD       = pads_bank0.RegisterGpio0FieldOdMask
	padISO      = pads_bank0.RegisterGpio0FieldIsoMask

	padDriveShift = pads_bank0.RegisterGpio0FieldDriveShift
)

// Drive strength for SetDriveStrength.
type Drive uint8

const (
	Drive2mA  Drive = 0
	Drive4mA  Drive = 1
	Drive8mA  Drive = 2
	Drive12mA Drive = 3
)

var (
	handlerFuncs [NumPins]corepin.InterruptHandler[Pin]
	irqEnabled   bool
)

func (p Pin) valid() bool { return p < NumPins }

// ctrl returns IO_BANK0 GPIOx_CTRL (GPIOx_STATUS at +0, CTRL at +4, 8 bytes per pin).
func (p Pin) ctrl() *uint32 {
	base := uintptr(unsafe.Pointer(&io_bank0.IoBank0.Gpio0ctrl))
	return (*uint32)(unsafe.Pointer(base + uintptr(p)*8))
}

// pad returns PADS_BANK0 GPIOx (4 bytes per pin, starting at GPIO0).
func (p Pin) pad() *uint32 {
	base := uintptr(unsafe.Pointer(&pads_bank0.PadsBank0.Gpio0))
	return (*uint32)(unsafe.Pointer(base + uintptr(p)*4))
}

func (p Pin) padUpdate(clear, set uint32) {
	pad := p.pad()
	volatile.StoreUint32(pad, (volatile.LoadUint32(pad)&^clear)|set)
}

// bank returns the SIO low (GPIO0..31) or high (GPIO32..47) register selector and bit mask.
func (p Pin) bank() (hi bool, mask uint32) {
	if p >= 32 {
		return true, uint32(1) << (p - 32)
	}
	return false, uint32(1) << p
}

// SetFunction routes the pin to peripheral fn, enabling its input buffer and
// releasing pad isolation (pads come out of reset isolated on RP2350).
func (p Pin) SetFunction(fn Function) {
	if !p.valid() {
		return
	}
	p.padUpdate(padOD, padIE)
	volatile.StoreUint32(p.ctrl(), uint32(fn))
	p.padUpdate(padISO, 0)
}

// GetFunction returns the pin's current FUNCSEL.
func (p Pin) GetFunction() Function {
	if !p.valid() {
		return FuncNull
	}
	return Function(volatile.LoadUint32(p.ctrl()) & io_bank0.RegisterGpio0ctrlFieldFuncselMask)
}

func (p Pin) High() {
	if !p.valid() {
		return
	}
	if hi, m := p.bank(); hi {
		sio.Sio.Gpiohioutset.Store(m)
	} else {
		sio.Sio.Gpiooutset.Store(m)
	}
}

func (p Pin) Low() {
	if !p.valid() {
		return
	}
	if hi, m := p.bank(); hi {
		sio.Sio.Gpiohioutclr.Store(m)
	} else {
		sio.Sio.Gpiooutclr.Store(m)
	}
}

func (p Pin) Toggle() {
	if !p.valid() {
		return
	}
	if hi, m := p.bank(); hi {
		sio.Sio.Gpiohioutxor.Store(m)
	} else {
		sio.Sio.Gpiooutxor.Store(m)
	}
}

func (p Pin) Set(on bool) {
	if on {
		p.High()
	} else {
		p.Low()
	}
}

// Get returns the pin's input level (or driven level for SIO outputs).
func (p Pin) Get() bool {
	if !p.valid() {
		return false
	}
	hi, m := p.bank()
	if hi {
		return sio.Sio.Gpiohiin.Load()&m != 0
	}
	return sio.Sio.Gpioin.Load()&m != 0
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

func (p Pin) setOutputEnable(on bool) {
	hi, m := p.bank()
	switch {
	case hi && on:
		sio.Sio.Gpiohioeset.Store(m)
	case hi:
		sio.Sio.Gpiohioeclr.Store(m)
	case on:
		sio.Sio.Gpiooeset.Store(m)
	default:
		sio.Sio.Gpiooeclr.Store(m)
	}
}

func (p Pin) SetMode(mode corepin.Mode) {
	if !p.valid() {
		return
	}
	switch mode {
	case Input:
		p.setOutputEnable(false)
		p.SetFunction(FuncSIO)
	case Output:
		p.Low()
		p.setOutputEnable(true)
		p.SetFunction(FuncSIO)
	case Analog:
		// ADC inputs (GPIO26..29 / 40..47): disconnect digital input and pulls.
		p.setOutputEnable(false)
		volatile.StoreUint32(p.ctrl(), uint32(FuncNull))
		p.padUpdate(padIE|padPUE|padPDE|padISO, padOD)
	}
}

func (p Pin) GetMode() corepin.Mode {
	if !p.valid() {
		return Input
	}
	switch p.GetFunction() {
	case FuncSIO:
		hi, m := p.bank()
		var oe uint32
		if hi {
			oe = sio.Sio.Gpiohioe.Load()
		} else {
			oe = sio.Sio.Gpiooe.Load()
		}
		if oe&m != 0 {
			return Output
		}
		return Input
	case FuncNull:
		if volatile.LoadUint32(p.pad())&padIE == 0 {
			return Analog
		}
		return Input
	default:
		return AltFunction
	}
}

// SetOutputMode selects push-pull or open-drain. Open drain is emulated by
// driving the pin low and toggling its output enable (see SetOpenDrainLevel).
func (p Pin) SetOutputMode(output corepin.OutputMode) {
	if !p.valid() {
		return
	}
	if output == OpenDrain {
		p.Low()
		p.setOutputEnable(false)
	}
}

func (p Pin) GetOutputMode() corepin.OutputMode {
	return PushPull
}

func (p Pin) SetSpeedMode(speed corepin.SpeedMode) {
	if !p.valid() {
		return
	}
	if speed == HighSpeed {
		p.padUpdate(0, padSlewFast)
	} else {
		p.padUpdate(padSlewFast, 0)
	}
}

func (p Pin) GetSpeedMode() corepin.SpeedMode {
	if p.valid() && volatile.LoadUint32(p.pad())&padSlewFast != 0 {
		return HighSpeed
	}
	return LowSpeed
}

func (p Pin) SetPullMode(mode corepin.PullMode) {
	if !p.valid() {
		return
	}
	switch mode {
	case PullUp:
		p.padUpdate(padPDE, padPUE)
	case PullDown:
		p.padUpdate(padPUE, padPDE)
	default:
		p.padUpdate(padPUE|padPDE, 0)
	}
}

func (p Pin) GetPullMode() corepin.PullMode {
	if !p.valid() {
		return NoPull
	}
	v := volatile.LoadUint32(p.pad())
	switch {
	case v&padPUE != 0:
		return PullUp
	case v&padPDE != 0:
		return PullDown
	}
	return NoPull
}

// SetDriveStrength sets the pad output drive current.
func (p Pin) SetDriveStrength(d Drive) {
	if p.valid() {
		p.padUpdate(padDrive, uint32(d)<<padDriveShift)
	}
}

// SetSchmitt enables or disables the input Schmitt trigger.
func (p Pin) SetSchmitt(on bool) {
	if !p.valid() {
		return
	}
	if on {
		p.padUpdate(0, padSchmitt)
	} else {
		p.padUpdate(padSchmitt, 0)
	}
}

// Interrupt event bits within each 4-bit GPIO field of INTRn / PROCx_INTEn.
const (
	evLevelLow  uint32 = 1 << 0
	evLevelHigh uint32 = 1 << 1
	evEdgeLow   uint32 = 1 << 2
	evEdgeHigh  uint32 = 1 << 3
)

// irqReg returns the 32-bit register holding pin p's 4-bit field within the
// 6-register bank starting at first, plus the field shift.
func (p Pin) irqReg(first unsafe.Pointer) (*uint32, uint32) {
	return (*uint32)(unsafe.Add(first, uintptr(p/8)*4)), uint32(p%8) * 4
}

func inteBase() unsafe.Pointer {
	if rp2350.HardwareCoreID() == 1 {
		return unsafe.Pointer(&io_bank0.IoBank0.Proc1inte0)
	}
	return unsafe.Pointer(&io_bank0.IoBank0.Proc0inte0)
}

func intsBase() unsafe.Pointer {
	if rp2350.HardwareCoreID() == 1 {
		return unsafe.Pointer(&io_bank0.IoBank0.Proc1ints0)
	}
	return unsafe.Pointer(&io_bank0.IoBank0.Proc0ints0)
}

// SetInterrupt registers fn for the given trigger on the calling core's
// IO_IRQ_BANK0 line. Handlers run in interrupt context.
func (p Pin) SetInterrupt(mode corepin.IRQMode, fn corepin.InterruptHandler[Pin]) {
	if !p.valid() {
		return
	}
	var events uint32
	switch mode {
	case RisingEdge:
		events = evEdgeHigh
	case FallingEdge:
		events = evEdgeLow
	case BothEdges:
		events = evEdgeHigh | evEdgeLow
	case HighLevel:
		events = evLevelHigh
	case LowLevel:
		events = evLevelLow
	}

	state := cortexm.DisableInterrupts()
	handlerFuncs[p] = fn

	// Clear stale edge latches, then program the enable field.
	intr, shift := p.irqReg(unsafe.Pointer(&io_bank0.IoBank0.Intr0))
	volatile.StoreUint32(intr, 0xF<<shift)
	inte, _ := p.irqReg(inteBase())
	volatile.StoreUint32(inte, (volatile.LoadUint32(inte)&^(0xF<<shift))|(events<<shift))

	if !irqEnabled {
		irqEnabled = true
		rp2350.IrqIoIrqBank0.SetPriority(0x80)
		rp2350.IrqIoIrqBank0.Enable()
	}
	cortexm.EnableInterrupts(state)
}

func (p Pin) ClearInterrupt() {
	if !p.valid() {
		return
	}
	state := cortexm.DisableInterrupts()
	inte, shift := p.irqReg(inteBase())
	volatile.StoreUint32(inte, volatile.LoadUint32(inte)&^(0xF<<shift))
	handlerFuncs[p] = nil
	cortexm.EnableInterrupts(state)
}

//sigo:interrupt ioIrqBank0Handler IoIrqBank0Handler
func ioIrqBank0Handler() {
	ints := intsBase()
	intr := unsafe.Pointer(&io_bank0.IoBank0.Intr0)
	for reg := uintptr(0); reg < NumPins/8; reg++ {
		pending := volatile.LoadUint32((*uint32)(unsafe.Add(ints, reg*4)))
		if pending == 0 {
			continue
		}
		// Acknowledge edge events (level events clear when the level changes).
		volatile.StoreUint32((*uint32)(unsafe.Add(intr, reg*4)), pending&0xCCCCCCCC)
		for slot := uint32(0); slot < 8; slot++ {
			if (pending>>(slot*4))&0xF == 0 {
				continue
			}
			p := Pin(uint32(reg)*8 + slot)
			if fn := handlerFuncs[p]; fn != nil {
				fn(p)
			}
		}
	}
}
