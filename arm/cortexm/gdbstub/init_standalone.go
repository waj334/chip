//go:build arm && cortexm && thumb2

package gdbstub

import (
	"sync/atomic"

	"pkg.si-go.dev/chip/core/hal/usb"
)

var (
	defaultUSBCtrl      usb.DeviceController
	standaloneAttempted atomic.Uint32
)

// RegisterDefaultUSBController records a platform's primary USB device
// controller so programs that do not configure USB themselves still enumerate
// the standalone "SiGo GDB" interface automatically under `-tags gdbstub`.
func RegisterDefaultUSBController(ctrl usb.DeviceController) {
	if ctrl != nil {
		defaultUSBCtrl = ctrl
	}
}

// EnsureStandaloneStarted starts the registered default USB controller once if
// no composite or standalone USB transport has bound yet.
func EnsureStandaloneStarted() {
	if TransportBound() || defaultUSBCtrl == nil {
		return
	}
	if !standaloneAttempted.CompareAndSwap(0, 1) {
		return
	}
	if !TransportBound() {
		startStandaloneController(defaultUSBCtrl)
	}
}
