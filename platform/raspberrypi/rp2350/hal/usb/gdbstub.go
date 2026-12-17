//go:build gdbstub && rp2350 && arm && thumb2

package usb

import (
	"pkg.si-go.dev/chip/arm/cortexm/gdbstub"
	"pkg.si-go.dev/chip/platform/raspberrypi/rp2350"
)

func init() {
	gdbstub.RegisterUSBIRQ(int16(rp2350.IrqUsbctrlIrq))
	gdbstub.RegisterDefaultUSBController(&USBCTRL)
}
