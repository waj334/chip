// Package rtc defines the hardware real-time clock contract shared by platform
// implementations.
package rtc

import "time"

// RTC is a hardware real-time clock tracking UTC wall-clock time.
type RTC interface {
	// Now reads the current UTC time from the hardware RTC.
	// It returns hal.ErrNotReady if the RTC has not been configured or its
	// calendar has not been initialized yet.
	Now() (time.Time, error)

	// Set programs the hardware RTC calendar to t (converted to UTC).
	Set(t time.Time) error

	// Ready reports whether the RTC is configured and its calendar holds a
	// valid, initialized time.
	Ready() bool
}
