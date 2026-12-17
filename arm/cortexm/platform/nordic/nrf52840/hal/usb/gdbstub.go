//go:build gdbstub && nrf52840 && thumb2

package usb

import (
	"pkg.si-go.dev/chip/arm/cortexm/gdbstub"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840"
)

func init() {
	gdbstub.RegisterUSBIRQ(int16(nrf52840.IrqUsbd))
	gdbstub.RegisterDefaultUSBController(USBD)
}
