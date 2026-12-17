//go:build gdbstub && imxrt1062 && thumb2

package usb

import (
	"pkg.si-go.dev/chip/arm/cortexm/gdbstub"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062"
)

func init() {
	gdbstub.RegisterUSBIRQ(int16(imxrt1062.IrqUsbOtg1))
	gdbstub.RegisterUSBIRQ(int16(imxrt1062.IrqUsbOtg2))
	gdbstub.RegisterDefaultUSBController(USB1)
}
