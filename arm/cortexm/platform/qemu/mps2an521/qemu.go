//go:build mps2an521

package mps2an521

import (
	"os"
	"unsafe"
	"volatile"

	"pkg.si-go.dev/chip/arm/cortexm"
)

const (
	// SSE-200 System Control & Identity registers (Secure alias).
	CPUIdentityAddr uintptr = 0x5001F000
	SysCtrlBase     uintptr = 0x50021000
	InitSVTOR0Off   uintptr = 0x110
	InitSVTOR1Off   uintptr = 0x114
	CPUWaitOff      uintptr = 0x118

	// SSE-200 Message Handling Units (Secure alias).
	// MHU0 signals CPU0 -> CPU1 (IRQ 6 on CPU1); MHU1 signals CPU1 -> CPU0 (IRQ 7 on CPU0).
	MHU0Base uintptr = 0x50003000
	MHU1Base uintptr = 0x50004000

	mhuCPU0StatOff uintptr = 0x00
	mhuCPU0SetOff  uintptr = 0x04
	mhuCPU0ClrOff  uintptr = 0x08
	mhuCPU1StatOff uintptr = 0x10
	mhuCPU1SetOff  uintptr = 0x14
	mhuCPU1ClrOff  uintptr = 0x18
)

func init() {
	// MPS2+ AN521 clocks both Cortex-M33 cores (and SysTick) at 25 MHz.
	cortexm.SysTickFrequency = 25_000_000

	os.Stdout = &cortexm.Semihosting
	os.Stderr = &cortexm.Semihosting
	cortexm.ExitHook = cortexm.Semihosting.Exit
}

// HardwareCoreID returns 0 on SSE-200 CPU0 and 1 on SSE-200 CPU1.
func HardwareCoreID() uint32 {
	return volatile.LoadUint32((*uint32)(unsafe.Pointer(CPUIdentityAddr))) & 0xF
}

// ReleaseCPU1 configures CPU1's initial Secure vector table address (when
// non-zero) and clears CPUWAIT bit 1 in the SSE-200 System Control Element.
func ReleaseCPU1(vtor uint32) {
	if vtor != 0 {
		volatile.StoreUint32((*uint32)(unsafe.Pointer(SysCtrlBase+InitSVTOR1Off)), vtor)
	}
	cur := volatile.LoadUint32((*uint32)(unsafe.Pointer(SysCtrlBase + CPUWaitOff)))
	volatile.StoreUint32((*uint32)(unsafe.Pointer(SysCtrlBase+CPUWaitOff)), cur&^uint32(1<<1))
	cortexm.DSB()
	cortexm.SEV()
}

// SendMHU sets bits in the hardware MHU channel directed to dstCore (0 or 1).
func SendMHU(dstCore uint32, mask uint32) {
	if mask == 0 {
		mask = 1
	}
	if dstCore == 1 {
		volatile.StoreUint32((*uint32)(unsafe.Pointer(MHU0Base+mhuCPU1SetOff)), mask)
	} else if dstCore == 0 {
		volatile.StoreUint32((*uint32)(unsafe.Pointer(MHU1Base+mhuCPU0SetOff)), mask)
	}
}

// AckMHU reads and clears pending MHU status bits for the receiving core (0 or 1).
func AckMHU(rxCore uint32) uint32 {
	if rxCore == 1 {
		st := volatile.LoadUint32((*uint32)(unsafe.Pointer(MHU0Base + mhuCPU1StatOff)))
		if st != 0 {
			volatile.StoreUint32((*uint32)(unsafe.Pointer(MHU0Base+mhuCPU1ClrOff)), st)
		}
		return st
	}
	st := volatile.LoadUint32((*uint32)(unsafe.Pointer(MHU1Base + mhuCPU0StatOff)))
	if st != 0 {
		volatile.StoreUint32((*uint32)(unsafe.Pointer(MHU1Base+mhuCPU0ClrOff)), st)
	}
	return st
}
