//go:build gdbstub && stm32h7 && thumb2

package usb

import (
	"pkg.si-go.dev/chip/arm/cortexm/gdbstub"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7"
)

func init() {
	gdbstub.RegisterUSBIRQ(int16(stm32h7.IrqOtgFs))
	gdbstub.RegisterUSBIRQ(int16(stm32h7.IrqOtgHs))
	gdbstub.RegisterDefaultUSBController(OTG2_FS)
}
