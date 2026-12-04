//go:build mps2an521 && !smp

package mps2an521

import (
	"unsafe"

	"pkg.si-go.dev/chip/core/hal/ipc"
)

type ampBellSlot struct {
	fn  ipc.HandlerFunc
	ctx unsafe.Pointer
}

var ampBellSlots [4]ampBellSlot

// MHUDoorbell implements hal/ipc.Doorbell for AMP firmware on QEMU mps2-an521
// using SSE-200 MHU0 (CPU0 -> CPU1, IRQ 6) and MHU1 (CPU1 -> CPU0, IRQ 7).
type MHUDoorbell struct {
	RemoteCore uint32
}

func (d *MHUDoorbell) Notify() {
	SendMHU(d.RemoteCore, 1)
}

func (d *MHUDoorbell) SetHandler(fn ipc.HandlerFunc, ctx unsafe.Pointer) {
	placed := false
	for i := range ampBellSlots {
		if ampBellSlots[i].ctx == ctx || ampBellSlots[i].fn == nil {
			ampBellSlots[i] = ampBellSlot{fn: fn, ctx: ctx}
			placed = true
			break
		}
	}
	if !placed {
		ampBellSlots[len(ampBellSlots)-1] = ampBellSlot{fn: fn, ctx: ctx}
	}
	if HardwareCoreID() == 0 {
		AckMHU(0)
		IrqMhu1.SetPriority(0x80)
		IrqMhu1.Enable()
	} else {
		AckMHU(1)
		IrqMhu0.SetPriority(0x80)
		IrqMhu0.Enable()
	}
}

//sigo:interrupt ampMhu0Handler Mhu0Handler
func ampMhu0Handler() {
	if AckMHU(1) != 0 {
		for i := range ampBellSlots {
			if ampBellSlots[i].fn != nil {
				ampBellSlots[i].fn(ampBellSlots[i].ctx)
			}
		}
	}
}

//sigo:interrupt ampMhu1Handler Mhu1Handler
func ampMhu1Handler() {
	if AckMHU(0) != 0 {
		for i := range ampBellSlots {
			if ampBellSlots[i].fn != nil {
				ampBellSlots[i].fn(ampBellSlots[i].ctx)
			}
		}
	}
}
