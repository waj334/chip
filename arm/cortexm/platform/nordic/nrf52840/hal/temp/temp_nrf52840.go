//go:build nrf52840

// Package temp drives the nRF52840 on-die temperature sensor (0.25 °C steps).
package temp

import (
	"sync"

	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840/reg/temp"
	corehal "pkg.si-go.dev/chip/core/hal"
)

var mutex sync.Mutex

// ReadQuarterCelsius performs a single on-die temperature measurement (~36 us)
// and returns the signed temperature in units of 0.25 °C.
func ReadQuarterCelsius() (int32, error) {
	mutex.Lock()
	defer mutex.Unlock()

	hw := temp.Temp
	hw.Eventsdatardy.Store(0)
	hw.Tasksstart.Store(1)

	start := nrf52840.Micros()
	for hw.Eventsdatardy.Load() == 0 {
		if nrf52840.Micros()-start > 10_000 {
			hw.Tasksstop.Store(1)
			return 0, corehal.ErrTimeout
		}
	}
	hw.Eventsdatardy.Store(0)
	raw := int32(hw.Temp.Load())
	hw.Tasksstop.Store(1)
	return raw, nil
}

// ReadMilliCelsius returns the on-die temperature in millidegrees Celsius.
func ReadMilliCelsius() (int32, error) {
	q, err := ReadQuarterCelsius()
	if err != nil {
		return 0, err
	}
	return q * 250, nil
}
