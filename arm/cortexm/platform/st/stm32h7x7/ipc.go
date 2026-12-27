//go:build stm32h7x7

package stm32h7x7

import (
	"unsafe"
	"volatile"

	"pkg.si-go.dev/chip/arm/cortexm"

	// The shared STM32H7 package sets SysTick and NVIC defaults.
	_ "pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7"
)

const (
	RCCBase  uintptr = 0x58024400
	HSEMBase uintptr = 0x58026400

	rccGcrOff     uintptr = 0x000
	rccAhb4EnrOff uintptr = 0x0E0

	rccGcrBootC2Bit     uint32 = 1 << 3
	rccAhb4EnrHsemenBit uint32 = 1 << 25

	// HSEM register offsets
	hsemROff      uintptr = 0x000 // R[0..31]: 2-step write lock / write 0 unlock
	hsemRlrOff    uintptr = 0x080 // RLR[0..31]: 1-step read lock
	hsemC1IerOff  uintptr = 0x100 // Core 1 (CM7) interrupt enable
	hsemC1IcrOff  uintptr = 0x104 // Core 1 (CM7) interrupt clear
	hsemC1IsrOff  uintptr = 0x108 // Core 1 (CM7) interrupt status
	hsemC1MisrOff uintptr = 0x10C
	hsemC2IerOff  uintptr = 0x110 // Core 2 (CM4) interrupt enable
	hsemC2IcrOff  uintptr = 0x114 // Core 2 (CM4) interrupt clear
	hsemC2IsrOff  uintptr = 0x118 // Core 2 (CM4) interrupt status
	hsemC2MisrOff uintptr = 0x11C

	hsemLockBit     uint32 = 1 << 31
	hsemCoreIDShift        = 8
	hsemLockValue   uint32 = hsemLockBit | (hsemCoreID << hsemCoreIDShift)

	SharedSRAM4Addr uintptr = 0x38000000
	SharedSRAM4Size uintptr = 64 * 1024
)

func EnableHSEMClock() {
	reg := (*uint32)(unsafe.Pointer(RCCBase + rccCoreAhb4EnrOff))
	volatile.StoreUint32(reg, volatile.LoadUint32(reg)|rccAhb4EnrHsemenBit)
	_ = volatile.LoadUint32(reg)
}

// HSEMSemaphore implements hal/ipc.HardwareSemaphore using STM32H7 HSEM channel ID (0..31).
type HSEMSemaphore struct {
	ID uint8
}

func (s HSEMSemaphore) TryLock() bool {
	rlr := (*uint32)(unsafe.Pointer(HSEMBase + hsemRlrOff + uintptr(s.ID&31)*4))
	val := volatile.LoadUint32(rlr)
	if val == hsemLockValue {
		cortexm.DMB()
		return true
	}
	return false
}

func (s HSEMSemaphore) Lock() {
	for !s.TryLock() {
		cortexm.WFE()
	}
}

func (s HSEMSemaphore) Unlock() {
	cortexm.DMB()
	r := (*uint32)(unsafe.Pointer(HSEMBase + hsemROff + uintptr(s.ID&31)*4))
	volatile.StoreUint32(r, hsemCoreID<<hsemCoreIDShift)
	cortexm.DSB()
	cortexm.SEV()
}

// PulseHSEM briefly locks and unlocks HSEM channel id using the calling bus
// master's COREID, generating an HSEM release interrupt on whichever core
// enabled that bit in C1IER / C2IER.
func PulseHSEM(id uint8) {
	id &= 31
	rlr := (*uint32)(unsafe.Pointer(HSEMBase + hsemRlrOff + uintptr(id)*4))
	r := (*uint32)(unsafe.Pointer(HSEMBase + hsemROff + uintptr(id)*4))
	if volatile.LoadUint32(rlr) == hsemLockValue {
		cortexm.DMB()
		volatile.StoreUint32(r, hsemCoreID<<hsemCoreIDShift)
	}
	cortexm.DSB()
	cortexm.SEV()
}
