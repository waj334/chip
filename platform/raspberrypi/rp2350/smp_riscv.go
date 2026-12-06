//go:build riscv && rp2350 && smp

package rp2350

import (
	"sync/atomic"
	"unsafe"

	"pkg.si-go.dev/chip/platform/raspberrypi/rp2350/reg/sio"
	"pkg.si-go.dev/chip/riscv/rv32"
)

// Cross-core locking uses package rv32's amoswap.w.aq/rl SRAM spinlocks rather
// than SIO.SPINLOCKn (erratum RP2350-E2).

//sigo:extern __trap_vectors
var __trap_vectors byte

//sigo:extern _rv32_start_secondary
var _rv32_start_secondary byte

const (
	sioFifoStVLD = sio.RegisterFifostFieldVldMask
	sioFifoStRDY = sio.RegisterFifostFieldRdyMask
)

var pendingIPIReason [2]uint32

func h3Block() {
	WaitForEvent()
}

func h3Unblock() {
	SendEvent()
}

//sigo:export archCoreID runtime.archCoreID
func archCoreID() uint32 {
	return sio.Sio.Cpuid.Load()
}

//sigo:export archWaitForEvent runtime.archWaitForEvent
func archWaitForEvent() {
	h3Block()
}

//sigo:export archSendEvent runtime.archSendEvent
func archSendEvent() {
	h3Unblock()
}

func fifoDrain() {
	for sio.Sio.Fifost.Load()&sioFifoStVLD != 0 {
		_ = sio.Sio.Fiford.Load()
	}
	sio.Sio.Fifost.Store(0xFF)
}

func fifoWriteBlocking(v uint32) {
	for sio.Sio.Fifost.Load()&sioFifoStRDY == 0 {
	}
	sio.Sio.Fifowr.Store(v)
	h3Unblock()
}

func fifoReadBlocking() uint32 {
	for sio.Sio.Fifost.Load()&sioFifoStVLD == 0 {
		h3Block()
	}
	return sio.Sio.Fiford.Load()
}

func enableDoorbellIRQ() {
	sio.Sio.Doorbellinclr.Store(0xFF)
	IrqSioIrqBell.SetPriority(0x80)
	IrqSioIrqBell.Enable()
}

// startSecondaryCores runs the RP2350 bootrom FIFO launch handshake that boots
// Hazard3 Core 1 at _rv32_start_secondary on its dedicated boot stack.
//
//sigo:export startSecondaryCores rv32.startSecondaryCores
func startSecondaryCores() {
	mtvec := uint32(uintptr(unsafe.Pointer(&__trap_vectors))) | 1
	sp := uint32(rv32.SecondaryCoreStackTop(1))
	entry := uint32(uintptr(unsafe.Pointer(&_rv32_start_secondary)))

	cmds := [6]uint32{0, 0, 1, mtvec, sp, entry}
	seq := 0
	for seq < len(cmds) {
		cmd := cmds[seq]
		if cmd == 0 {
			fifoDrain()
			h3Unblock()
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

//sigo:export secondaryCorePostInit rv32.secondaryCorePostInit
func secondaryCorePostInit() {
	initHazard3IRQOnCurrentCore()
	enableDoorbellIRQ()
}

//sigo:export secondaryCoreStartTimer rv32.secondaryCoreStartTimer
func secondaryCoreStartTimer() {
	armCoreSchedulerTick()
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
	h3Unblock()
}

//sigo:interrupt sioIrqBellHandler SioIrqBellHandler
func sioIrqBellHandler() {
	c := archCoreID() & 1
	bell := sio.Sio.Doorbellinclr.Load() & 0xFF
	sio.Sio.Doorbellinclr.Store(0xFF)
	sw := atomic.SwapUint32(&pendingIPIReason[c], 0)
	rv32.HandleIPI(bell | sw)
}
