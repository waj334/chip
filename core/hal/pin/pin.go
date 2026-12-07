package pin

type base interface {
	High()
	Low()
	Toggle()
	Set(on bool)
	Get() bool
	SetMode(mode Mode)
	GetMode() Mode
	SetOutputMode(output OutputMode)
	GetOutputMode() OutputMode
	SetSpeedMode(speed SpeedMode)
	GetSpeedMode() SpeedMode
	SetPullMode(mode PullMode)
	GetPullMode() PullMode
}

// Pin is a digital GPIO pin. Drivers take it as a type parameter
// (PinT pin.Pin[PinT]) and configure it with the standard Mode, PullMode,
// OutputMode and IRQMode constants of this package.
type Pin[BaseT base] interface {
	base
	SetInterrupt(mode IRQMode, fn InterruptHandler[BaseT])
	ClearInterrupt()
}
