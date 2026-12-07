//go:build rp2040 && smp

package rp2040

import (
	"asm"
	"asm/register"
	"nonstandard"
	"sync/atomic"
	"unsafe"
	"volatile"

	"pkg.si-go.dev/chip/arm/cortexm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2040/reg/sio"
)

//sigo:extern __isr_vector
var __isr_vector byte

//sigo:extern rp2040ParkPeerSym rp2040_bootsel_park_peer
var rp2040ParkPeerSym byte

const (
	sioFifoStOff    uintptr = 0x050
	sioFifoWrOff    uintptr = 0x054
	sioFifoRdOff    uintptr = 0x058
	sioSpinlock0Off uintptr = 0x100

	sioFifoStVLD uint32 = 1 << 0
	sioFifoStRDY uint32 = 1 << 1

	ipiReasonXIPPark uint32 = 1 << 30
)

var (
	pendingIPIReason    [2]uint32
	secondaryCoreOnline uint32
	xipParkDoorbell     [2]uint32 // 0 = running, 1 = park requested, 2 = parked in SRAM
)

// sioReg returns the SIO register at byte offset off.
func sioReg(off uintptr) *uint32 {
	return (*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(sio.Sio)) + off))
}

//sigo:export archCoreID runtime.archCoreID
func archCoreID() uint32 {
	return volatile.LoadUint32(sioReg(0x000))
}

// archSpinLock acquires hardware spinlock SIO.SPINLOCK[id] (0..15).
// Reading SIO.SPINLOCK[id] atomically claims the lock and returns (1 << id) if
// free, or 0 if already owned by the peer core.
//
//sigo:export archSpinLock runtime.archSpinLock
func archSpinLock(id uint32) {
	lockReg := sioReg(sioSpinlock0Off + uintptr(id&31)*4)
	for volatile.LoadUint32(lockReg) == 0 {
	}
	cortexm.DMB()
}

//sigo:export archSpinUnlock runtime.archSpinUnlock
func archSpinUnlock(id uint32) {
	cortexm.DMB()
	lockReg := sioReg(sioSpinlock0Off + uintptr(id&31)*4)
	volatile.StoreUint32(lockReg, 1)
	cortexm.DSB()
	cortexm.SEV()
}

func fifoDrain() {
	for (volatile.LoadUint32(sioReg(sioFifoStOff)) & sioFifoStVLD) != 0 {
		_ = volatile.LoadUint32(sioReg(sioFifoRdOff))
	}
	volatile.StoreUint32(sioReg(sioFifoStOff), 0xFF)
}

func fifoWriteBlocking(v uint32) {
	for (volatile.LoadUint32(sioReg(sioFifoStOff)) & sioFifoStRDY) == 0 {
	}
	volatile.StoreUint32(sioReg(sioFifoWrOff), v)
	cortexm.SEV()
}

func fifoReadBlocking() uint32 {
	for (volatile.LoadUint32(sioReg(sioFifoStOff)) & sioFifoStVLD) == 0 {
		cortexm.WFE()
	}
	return volatile.LoadUint32(sioReg(sioFifoRdOff))
}

// startSecondaryCores executes the RP2040 Bootrom FIFO launch handshake to boot
// Core 1 onto SecondaryCoreMSPTop(1) at cortexm.EntrySecondary.
//
//sigo:export startSecondaryCores cortexm.startSecondaryCores
func startSecondaryCores() {
	// Release any residual hardware spinlocks before launching Core 1.
	for i := uintptr(0); i < 32; i++ {
		volatile.StoreUint32(sioReg(sioSpinlock0Off+i*4), 1)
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

	// Wait until Core 1 finishes secondaryCorePostInit and enables its SIO FIFO
	// IPI handler so BootSelPressed can never miss Core 1 during early startup.
	for atomic.LoadUint32(&secondaryCoreOnline) == 0 {
	}

	// Enable Core 0's SIO FIFO receive interrupt for cross-core IPIs.
	fifoDrain()
	IrqSioIrqProc0.SetPriority(0x80)
	IrqSioIrqProc0.Enable()
}

//sigo:export secondaryCorePostInit cortexm.secondaryCorePostInit
func secondaryCorePostInit() {
	fifoDrain()
	IrqSioIrqProc1.SetPriority(0x80)
	IrqSioIrqProc1.Enable()
	atomic.StoreUint32(&secondaryCoreOnline, 1)
}

func xipParkPeer() uint32 {
	if atomic.LoadUint32(&secondaryCoreOnline) == 0 {
		return 0xFFFFFFFF
	}
	peer := (archCoreID() ^ 1) & 1
	volatile.StoreUint32(&xipParkDoorbell[peer], 1)
	cortexm.DSB()

	for volatile.LoadUint32(&xipParkDoorbell[peer]) != 2 {
		if (volatile.LoadUint32(sioReg(sioFifoStOff)) & sioFifoStRDY) != 0 {
			volatile.StoreUint32(sioReg(sioFifoWrOff), ipiReasonXIPPark)
			cortexm.SEV()
		}
	}
	return peer
}

func xipUnparkPeer(peer uint32) {
	if peer > 1 {
		return
	}
	volatile.StoreUint32(&xipParkDoorbell[peer], 0)
	cortexm.DSB()
	cortexm.SEV()
}

func serviceXIPPark(core uint32) uint32 {
	if volatile.LoadUint32(&xipParkDoorbell[core]) != 1 {
		return 0
	}
	state := cortexm.DisableInterrupts()
	doorbellAddr := uintptr(unsafe.Pointer(&xipParkDoorbell[core]))
	fn := uintptr(unsafe.Pointer(&rp2040ParkPeerSym)) | 1
	asm.Inline(`
		mov r0, {{doorbellAddr}}
		blx {{fn}}
	`,
		asm.In(doorbellAddr),
		asm.In(fn),
		asm.Clobber(register.R0),
		asm.Clobber(register.R1),
		asm.Clobber(register.LR),
		asm.Clobber(register.CC),
		asm.Clobber(register.Memory),
	)
	// Drain any extra FIFO words queued while parked in SRAM, preserving any
	// non-park IPI bits for the caller.
	var extraBits uint32
	for (volatile.LoadUint32(sioReg(sioFifoStOff)) & sioFifoStVLD) != 0 {
		extraBits |= volatile.LoadUint32(sioReg(sioFifoRdOff))
	}
	volatile.StoreUint32(sioReg(sioFifoStOff), 0xFF)
	cortexm.EnableInterrupts(state)
	return extraBits
}

//sigo:export archWakeCore runtime.archWakeCore
func archWakeCore(core uint32, reason uint32) {
	if core > 1 || core == archCoreID() {
		return
	}
	// Atomically accumulate the IPI reason bits in SRAM using SIO.SPINLOCK[15]
	//? Wait: atomic.CompareAndSwapUint32 already uses striped SIO.SPINLOCK[8..15],
	// EXCEPT archWakeCore can be called while holding schedLock (lock 0), which is
	// completely disjoint from atomic stripe locks 8..15!
	for {
		old := atomic.LoadUint32(&pendingIPIReason[core])
		if atomic.CompareAndSwapUint32(&pendingIPIReason[core], old, old|reason) {
			break
		}
	}
	if (volatile.LoadUint32(sioReg(sioFifoStOff)) & sioFifoStRDY) != 0 {
		volatile.StoreUint32(sioReg(sioFifoWrOff), reason)
	}
	cortexm.SEV()
}

//sigo:interrupt sioIrqProc0Handler SioIrqProc0Handler
func sioIrqProc0Handler() {
	var fifoBits uint32
	for (volatile.LoadUint32(sioReg(sioFifoStOff)) & sioFifoStVLD) != 0 {
		fifoBits |= volatile.LoadUint32(sioReg(sioFifoRdOff))
	}
	volatile.StoreUint32(sioReg(sioFifoStOff), 0xFF)
	fifoBits |= serviceXIPPark(0)
	sw := atomic.SwapUint32(&pendingIPIReason[0], 0)
	if reason := (fifoBits | sw) &^ ipiReasonXIPPark; reason != 0 {
		cortexm.HandleIPI(reason)
	}
}

//sigo:interrupt sioIrqProc1Handler SioIrqProc1Handler
func sioIrqProc1Handler() {
	var fifoBits uint32
	for (volatile.LoadUint32(sioReg(sioFifoStOff)) & sioFifoStVLD) != 0 {
		fifoBits |= volatile.LoadUint32(sioReg(sioFifoRdOff))
	}
	volatile.StoreUint32(sioReg(sioFifoStOff), 0xFF)
	fifoBits |= serviceXIPPark(1)
	sw := atomic.SwapUint32(&pendingIPIReason[1], 0)
	if reason := (fifoBits | sw) &^ ipiReasonXIPPark; reason != 0 {
		cortexm.HandleIPI(reason)
	}
}
