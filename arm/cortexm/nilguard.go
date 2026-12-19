//go:build nilguard && armv7m

package cortexm

import (
	"volatile"

	"pkg.si-go.dev/chip/arm/cortexm/reg/mpu"
	"pkg.si-go.dev/chip/arm/cortexm/reg/scb"
)

// nilGuardSize must match runtime.nilGuardSize: the compiler's nil checks
// leave accesses this close to address 0 to the MPU.
const nilGuardSize = 4096

// nilFaultResume holds runtime.panicmem's address (hardfault.S), where
// recoverNilFault resumes a faulting access.
//
//sigo:extern nilFaultResume nilFaultResume
var nilFaultResume uintptr

// initNilGuard makes every access to the first nilGuardSize bytes of the
// address space fault, with the highest-numbered MPU region so no other
// region overrides it, and enables the MemManage fault, which
// recoverNilFault turns into a nil pointer panic. Privileged code keeps the
// default memory map everywhere else.
func initNilGuard() {
	regions := (volatile.LoadUint32((*uint32)(&mpu.Mpu.Type)) >> 8) & 0xFF
	if regions == 0 {
		// No MPU: the compiler's nil checks would miss accesses near 0.
		abort()
	}
	DSB()
	volatile.StoreUint32((*uint32)(&mpu.Mpu.Rnr), regions-1)
	volatile.StoreUint32((*uint32)(&mpu.Mpu.Rbar), 0)
	// XN, AP=000 (no access), SIZE=11 (2^12 bytes), ENABLE.
	volatile.StoreUint32((*uint32)(&mpu.Mpu.Rasr), 1<<28|11<<1|1)
	ctrl := volatile.LoadUint32((*uint32)(&mpu.Mpu.Ctrl))
	volatile.StoreUint32((*uint32)(&mpu.Mpu.Ctrl), ctrl|mpu.RegisterCtrlFieldEnableMask|mpu.RegisterCtrlFieldPrivdefenaMask)
	scb.Scb.Shcsr.SetMemfaultena(true)
	DSB()
	ISB()
}

// recoverNilFault resumes a faulting access to the guard region in
// runtime.panicmem, as if the faulting instruction had called it: what the
// compiler's nil check would have done there. A MemManage fault taken with
// interrupts masked escalates to HardFault, so both reach here.
func recoverNilFault(frame *basicExceptionFrame) bool {
	const (
		mmarValid = 1 << 7
		dataViol  = 1 << 1
		mmfsrMask = 0xFF
	)
	cfsr := (*uint32)(&scb.Scb.Cfsr)
	status := volatile.LoadUint32(cfsr)
	if status&(mmarValid|dataViol) != mmarValid|dataViol {
		return false
	}
	if volatile.LoadUint32((*uint32)(&scb.Scb.Mmfar)) >= nilGuardSize {
		return false
	}

	// Clear the MemManage status, and HardFault's FORCED if it escalated.
	volatile.StoreUint32(cfsr, status&mmfsrMask)
	volatile.StoreUint32((*uint32)(&scb.Scb.Hfsr), scb.RegisterHfsrFieldForcedMask)

	frame.LR = frame.PC | 1
	frame.PC = nilFaultResume &^ 1
	// Leave any IT block: keep Thumb and the stack-alignment bit.
	frame.PSR &^= 0x0600FC00
	frame.PSR |= 0x01000000
	return true
}
