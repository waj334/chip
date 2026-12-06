//go:build rp2350 && !smp

package rp2350

import (
	"unsafe"

	"pkg.si-go.dev/chip/core/hal/ipc"
	"pkg.si-go.dev/chip/platform/raspberrypi/rp2350/reg/sio"
)

type ampBellSlot struct {
	fn  ipc.HandlerFunc
	ctx unsafe.Pointer
}

var ampBellSlots [4]ampBellSlot

// SIODoorbell implements hal/ipc.Doorbell for AMP firmware (including mixed
// Cortex-M33 + Hazard3 RISC-V configurations) using RP2350 SIO doorbells.
type SIODoorbell struct {
	Bit uint8
}

func (d *SIODoorbell) Notify() {
	sio.Sio.Doorbelloutset.Store(uint32(1) << (d.Bit & 7))
	SendEvent()
}

func (d *SIODoorbell) SetHandler(fn ipc.HandlerFunc, ctx unsafe.Pointer) {
	state := DisableInterrupts()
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
	sio.Sio.Doorbellinclr.Store(0xFF)
	IrqSioIrqBell.SetPriority(0x80)
	IrqSioIrqBell.Enable()
	EnableInterrupts(state)
}

//sigo:interrupt ampSioIrqBellHandler SioIrqBellHandler
func ampSioIrqBellHandler() {
	if sio.Sio.Doorbellinclr.Load()&0xFF != 0 {
		sio.Sio.Doorbellinclr.Store(0xFF)
		for i := range ampBellSlots {
			if ampBellSlots[i].fn != nil {
				ampBellSlots[i].fn(ampBellSlots[i].ctx)
			}
		}
	}
}
