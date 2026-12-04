//go:build rp2350 && smp

package rp2350

import (
	"nonstandard"
	"sync/atomic"
	"unsafe"
	"volatile"

	"pkg.si-go.dev/chip/arm/cortexm"
)

//sigo:extern __isr_vector
var __isr_vector byte

const (
	sioFifoStOff      uintptr = 0x050
	sioFifoWrOff      uintptr = 0x054
	sioFifoRdOff      uintptr = 0x058
	sioSpinlock0Off   uintptr = 0x100
	sioDoorbellOutSet uintptr = 0x180
	sioDoorbellInClr  uintptr = 0x18C

	sioFifoStVLD uint32 = 1 << 0
	sioFifoStRDY uint32 = 1 << 1
)

var pendingIPIReason [2]uint32

//sigo:export archCoreID runtime.archCoreID
func archCoreID() uint32 {
	return volatile.LoadUint32(regPtr(SIOBase, 0x000))
}

//sigo:export archSpinLock runtime.archSpinLock
func archSpinLock(id uint32) {
	lockReg := regPtr(SIOBase, sioSpinlock0Off+uintptr(id&31)*4)
	for volatile.LoadUint32(lockReg) == 0 {
	}
	cortexm.DMB()
}

//sigo:export archSpinUnlock runtime.archSpinUnlock
func archSpinUnlock(id uint32) {
	cortexm.DMB()
	lockReg := regPtr(SIOBase, sioSpinlock0Off+uintptr(id&31)*4)
	volatile.StoreUint32(lockReg, 1)
	cortexm.DSB()
	cortexm.SEV()
}

func fifoDrain() {
	for (volatile.LoadUint32(regPtr(SIOBase, sioFifoStOff)) & sioFifoStVLD) != 0 {
		_ = volatile.LoadUint32(regPtr(SIOBase, sioFifoRdOff))
	}
	volatile.StoreUint32(regPtr(SIOBase, sioFifoStOff), 0xFF)
}

func fifoWriteBlocking(v uint32) {
	for (volatile.LoadUint32(regPtr(SIOBase, sioFifoStOff)) & sioFifoStRDY) == 0 {
	}
	volatile.StoreUint32(regPtr(SIOBase, sioFifoWrOff), v)
	cortexm.SEV()
}

func fifoReadBlocking() uint32 {
	for (volatile.LoadUint32(regPtr(SIOBase, sioFifoStOff)) & sioFifoStVLD) == 0 {
		cortexm.WFE()
	}
	return volatile.LoadUint32(regPtr(SIOBase, sioFifoRdOff))
}

//sigo:export startSecondaryCores cortexm.startSecondaryCores
func startSecondaryCores() {
	for i := uintptr(0); i < 32; i++ {
		volatile.StoreUint32(regPtr(SIOBase, sioSpinlock0Off+i*4), 1)
	}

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
		resp := fifoReadBlocking()
		if resp == cmd {
			seq++
		} else {
			seq = 0
		}
	}

	volatile.StoreUint32(regPtr(SIOBase, sioDoorbellInClr), 0xFF)
	IrqSioBell.SetPriority(0x80)
	IrqSioBell.Enable()
}

//sigo:export secondaryCorePostInit cortexm.secondaryCorePostInit
func secondaryCorePostInit() {
	volatile.StoreUint32(regPtr(SIOBase, sioDoorbellInClr), 0xFF)
	IrqSioBell.SetPriority(0x80)
	IrqSioBell.Enable()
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
	volatile.StoreUint32(regPtr(SIOBase, sioDoorbellOutSet), (reason&0xFF)|1)
	cortexm.SEV()
}

//sigo:interrupt sioIrqBellHandler SioIrqBellHandler
func sioIrqBellHandler() {
	c := archCoreID() & 1
	bell := volatile.LoadUint32(regPtr(SIOBase, sioDoorbellInClr)) & 0xFF
	volatile.StoreUint32(regPtr(SIOBase, sioDoorbellInClr), 0xFF)
	sw := atomic.SwapUint32(&pendingIPIReason[c], 0)
	cortexm.HandleIPI(bell | sw)
}
