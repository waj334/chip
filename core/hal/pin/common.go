package pin

// Mode selects how a pin is used.
type Mode int

// IRQMode selects the condition that raises a pin interrupt.
type IRQMode int

// PullMode selects the internal pull resistor.
type PullMode int

// OutputMode selects the output driver.
type OutputMode int

// SpeedMode selects the output slew rate or drive strength. Its values are
// platform specific.
type SpeedMode int

// InterruptHandler is called from interrupt context when a pin interrupt
// fires.
type InterruptHandler[T base] func(T)

// Standard modes. Every platform defines its constants with these values, so
// drivers can configure pins without platform knowledge.
const (
	Input       Mode = 0 // digital input
	Output      Mode = 1 // digital output
	AltFunction Mode = 2 // routed to a peripheral
	Analog      Mode = 3 // analog input or output, digital path off
)

// Standard pull resistor settings.
const (
	PullNone PullMode = 0
	PullUp   PullMode = 1
	PullDown PullMode = 2
)

// Standard output drivers.
const (
	PushPull  OutputMode = 0
	OpenDrain OutputMode = 1
)

// Standard interrupt conditions. Platforms return an error or ignore modes
// their hardware cannot detect (level modes, for example).
const (
	NoEdge      IRQMode = 0 // interrupt disabled
	RisingEdge  IRQMode = 1
	FallingEdge IRQMode = 2
	BothEdges   IRQMode = 3
	HighLevel   IRQMode = 4
	LowLevel    IRQMode = 5
)
