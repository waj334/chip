//go:build arm && !riscv && rp2350 && smp

package rp2350

import (
	"nonstandard"
	"sync/atomic"
	"unsafe"

	"pkg.si-go.dev/chip/arm/cortexm"
	"pkg.si-go.dev/chip/platform/raspberrypi/rp2350/reg/sio"
)

// Cross-core locking uses the default Thumb-2 LDREX/STREX SRAM spinlocks from
// package cortexm rather than SIO.SPINLOCKn: erratum RP2350-E2 lets writes to
// other SIO registers spuriously release hardware spinlocks.

//sigo:extern __isr_vector
var __isr_vector byte

const (
	sioFifoStVLD = sio.RegisterFifostFieldVldMask
	sioFifoStRDY = sio.RegisterFifostFieldRdyMask
)

var pendingIPIReason [2]uint32

//sigo:export archCoreID runtime.archCoreID
func archCoreID() uint32 {
	return sio.Sio.Cpuid.Load()
}

func fifoDrain() {
	for sio.Sio.Fifost.Load()&sioFifoStVLD != 0 {
		_ = sio.Sio.Fiford.Load()
	}
	// Clear the sticky ROE/WOF error flags.
	sio.Sio.Fifost.Store(0xFF)
}

func fifoWriteBlocking(v uint32) {
	for sio.Sio.Fifost.Load()&sioFifoStRDY == 0 {
	}
	sio.Sio.Fifowr.Store(v)
	cortexm.SEV()
}

func fifoReadBlocking() uint32 {
	for sio.Sio.Fifost.Load()&sioFifoStVLD == 0 {
		cortexm.WFE()
	}
	return sio.Sio.Fiford.Load()
}

func enableDoorbellIRQ() {
	sio.Sio.Doorbellinclr.Store(0xFF)
	IrqSioIrqBell.SetPriority(0x80)
	IrqSioIrqBell.Enable()
}

// startSecondaryCores runs the bootrom FIFO launch handshake that boots
// Core 1 at cortexm.EntrySecondary on its own MSP stack.
//
//sigo:export startSecondaryCores cortexm.startSecondaryCores
func startSecondaryCores() {
	vtor := uint32(uintptr(unsafe.Pointer(&__isr_vector)))
	sp := uint32(cortexm.SecondaryCoreMSPTop(1))
	entry := uint32(uintptr(nonstandard.PointerOf(cortexm.EntrySecondary))) | 1

	cmds := [6]uint32{0, 0, 1, vtor, sp, entry}
	seq := 0
	for seq < len(cmds) {
		cmd := cmds[seq]
		if cmd == 0 {
			fifoDrain()
			cortexm.SEV()
		}
		fifoWriteBlocking(cmd)
		if fifoReadBlocking() == cmd {
			seq++
		} else {
			seq = 0
		}
	}

	enableDoorbellIRQ()
}

//sigo:export secondaryCorePostInit cortexm.secondaryCorePostInit
func secondaryCorePostInit() {
	enableExternalExclusives()
	enableDoorbellIRQ()
}

//sigo:export archWakeCore runtime.archWakeCore
func archWakeCore(core uint32, reason uint32) {
	if core > 1 || core == archCoreID() {
		return
	}
	for {
		old := atomic.LoadUint32(&pendingIPIReason[core])
		if atomic.CompareAndSwapUint32(&pendingIPIReason[core], old, old|reason) {
			break
		}
	}
	sio.Sio.Doorbelloutset.Store((reason & 0xFF) | 1)
	cortexm.SEV()
}

//sigo:interrupt sioIrqBellHandler SioIrqBellHandler
func sioIrqBellHandler() {
	c := archCoreID() & 1
	bell := sio.Sio.Doorbellinclr.Load() & 0xFF
	sio.Sio.Doorbellinclr.Store(0xFF)
	sw := atomic.SwapUint32(&pendingIPIReason[c], 0)
	cortexm.HandleIPI(bell | sw)
}
