package rv32

// Interrupt is a platform interrupt line: an index into the platform's
// __irq_table (a PLIC source on QEMU virt, an interrupt-matrix source on
// ESP32).
type Interrupt int16

// InterruptController enables, disables and prioritizes interrupt lines. The
// platform sets it.
type InterruptController interface {
	Enable(i Interrupt)
	Disable(i Interrupt)
	SetPriority(i Interrupt, priority uint8)
}

// Controller is the platform's interrupt controller, or nil.
var Controller InterruptController

func (i Interrupt) Enable() {
	if Controller != nil {
		Controller.Enable(i)
	}
}

func (i Interrupt) Disable() {
	if Controller != nil {
		Controller.Disable(i)
	}
}

func (i Interrupt) SetPriority(priority uint8) {
	if Controller != nil {
		Controller.SetPriority(i, priority)
	}
}
