//go:build esp32 && smp

package esp32

import (
	"sync/atomic"
	"unsafe"
	"volatile"

	"pkg.si-go.dev/chip/xtensa/lx"
)

const (
	dportAppCPUCtrlA = dportBase + 0x2C // APPCPU_RESETTING (bit 0)
	dportAppCPUCtrlB = dportBase + 0x30 // APPCPU_CLKGATE_EN (bit 0)
	dportAppCPUCtrlC = dportBase + 0x34 // APPCPU_RUNSTALL (bit 0)
	dportAppCPUCtrlD = dportBase + 0x38 // APPCPU_BOOT_ADDR

	dportProCacheCtrl1 = dportBase + 0x44
	dportAppCacheCtrl1 = dportBase + 0x5C
	cacheMMUIAClr      = 1 << 13
	cacheBusMaskBits   = 0x3F

	dportCPUIntrFromCPU0 = dportBase + 0xDC
	dportCPUIntrFromCPU1 = dportBase + 0xE0

	flashMMUTablePro = 0x3FF1_0000
	flashMMUTableApp = 0x3FF1_2000
	flashMMUWords    = 2048 // 8 KB: Flash MMU + Ext-SRAM MMU

	swStallAppCPUC0Mask = 3 << 0     // RTC_CNTL_OPTIONS0[1:0]
	swStallAppCPUC1Mask = 0x3F << 20 // RTC_CNTL_SW_CPU_STALL[25:20]
)

// Cross-core interrupts. Writing 1 to DPORT_CPU_INTR_FROM_CPU_n raises
// interrupt-matrix source FROM_CPU_INTRn until it is written 0; source n
// is routed to core n's ipiInterrupt line, so archWakeCore interrupts the
// target core at once.
var pendingIPI [2]uint32

//sigo:export archWakeCore runtime.archWakeCore
func archWakeCore(core uint32, reason uint32) {
	if core > 1 {
		return
	}
	for {
		old := atomic.LoadUint32(&pendingIPI[core])
		if atomic.CompareAndSwapUint32(&pendingIPI[core], old, old|reason) {
			break
		}
	}
	lx.MemoryBarrier()
	if core == 0 {
		volatile.StoreUint32(reg32(dportCPUIntrFromCPU0), 1)
	} else {
		volatile.StoreUint32(reg32(dportCPUIntrFromCPU1), 1)
	}
}

// startIPI routes the calling core's FROM_CPU_INTR source to its
// ipiInterrupt line and enables the line.
func startIPI() {
	if lx.CoreID() == 0 {
		volatile.StoreUint32(reg32(dportCPUIntrFromCPU0), 0)
		volatile.StoreUint32(reg32(intmatrixCore0+uintptr(IrqFromCpuIntr0)*4), ipiInterrupt)
	} else {
		volatile.StoreUint32(reg32(dportCPUIntrFromCPU1), 0)
		volatile.StoreUint32(reg32(intmatrixCore1+uintptr(IrqFromCpuIntr1)*4), ipiInterrupt)
	}
	lx.EnableCoreInterrupts(1 << ipiInterrupt)
}

// handleIPI acknowledges the calling core's cross-core interrupt, then runs
// the reasons posted for it.
func handleIPI(core uint32) {
	if core == 0 {
		volatile.StoreUint32(reg32(dportCPUIntrFromCPU0), 0)
	} else {
		volatile.StoreUint32(reg32(dportCPUIntrFromCPU1), 0)
	}
	lx.MemoryBarrier()
	if reason := atomic.SwapUint32(&pendingIPI[core], 0); reason != 0 {
		lx.HandleIPI(reason)
	}
}

//sigo:extern ets_set_appcpu_boot_addr
func romSetAppCPUBootAddr(addr uint32)

//sigo:extern Cache_Read_Disable_rom
func romCacheReadDisable(cpu uint32)

//sigo:extern Cache_Read_Enable_rom
func romCacheReadEnable(cpu uint32)

//sigo:extern Cache_Flush_rom
func romCacheFlush(cpu uint32)

//sigo:extern mmu_init
func romMMUInit(cpu uint32)

// _esp32_start_cpu1 is core 1's entry (appcpu.S).
//
//sigo:extern _esp32_start_cpu1
var _esp32_start_cpu1 byte

// enableAppCacheAndMMU copies core 0's Flash/PSRAM MMU table and enabled
// cache bus mask to core 1, then flushes and enables core 1's 32 KB cache.
// Runs from IRAM because it touches DPORT cache/MMU registers.
//
//sigo:section .iram1
func enableAppCacheAndMMU() {
	romCacheReadDisable(1)
	romCacheFlush(1)

	appCtrl1 := reg32(dportAppCacheCtrl1)
	volatile.StoreUint32(appCtrl1, volatile.LoadUint32(appCtrl1)|cacheMMUIAClr)
	romMMUInit(1)
	volatile.StoreUint32(appCtrl1, volatile.LoadUint32(appCtrl1)&^cacheMMUIAClr)

	for i := uintptr(0); i < flashMMUWords; i++ {
		v := volatile.LoadUint32(reg32(flashMMUTablePro + i*4))
		volatile.StoreUint32(reg32(flashMMUTableApp+i*4), v)
	}

	proMask := volatile.LoadUint32(reg32(dportProCacheCtrl1)) & cacheBusMaskBits
	volatile.StoreUint32(appCtrl1, (volatile.LoadUint32(appCtrl1)&^cacheBusMaskBits)|proMask)

	romCacheFlush(1)
	romCacheReadEnable(1)
}

// startSecondaryCores starts core 1 (APP_CPU) as ESP-IDF does: configure
// core 1's separate cache and MMU table, lift any software stall, enable
// its clock and pulse its reset (unless a debugger has already started it),
// then hand the ROM core 1's entry point.
//
//sigo:export startSecondaryCores lx.startSecondaryCores
func startSecondaryCores() {
	enableAppCacheAndMMU()

	// Unstall APP_CPU in RTC_CNTL.
	opt0 := reg32(rtcOptions0)
	volatile.StoreUint32(opt0, volatile.LoadUint32(opt0)&^swStallAppCPUC0Mask)
	stall := reg32(rtcSwCPUStall)
	volatile.StoreUint32(stall, volatile.LoadUint32(stall)&^swStallAppCPUC1Mask)

	// Enable clock, release runstall, and pulse reset if APP_CPU is still gated.
	ctrlB := reg32(dportAppCPUCtrlB)
	if volatile.LoadUint32(ctrlB)&1 == 0 {
		volatile.StoreUint32(ctrlB, volatile.LoadUint32(ctrlB)|1)
		ctrlC := reg32(dportAppCPUCtrlC)
		volatile.StoreUint32(ctrlC, volatile.LoadUint32(ctrlC)&^uint32(1))
		ctrlA := reg32(dportAppCPUCtrlA)
		volatile.StoreUint32(ctrlA, volatile.LoadUint32(ctrlA)|1)
		volatile.StoreUint32(ctrlA, volatile.LoadUint32(ctrlA)&^uint32(1))
	}
	romSetAppCPUBootAddr(uint32(uintptr(unsafe.Pointer(&_esp32_start_cpu1))))
}

//sigo:export secondaryCoreStartTimer lx.secondaryCoreStartTimer
func secondaryCoreStartTimer() {
	romSetAppCPUBootAddr(0)
	// Clear any interrupt matrix sources left routed to core 1 by the ROM.
	for s := uint32(0); s < numSources; s++ {
		if s == uint32(IrqFromCpuIntr1) {
			continue
		}
		volatile.StoreUint32(reg32(intmatrixCore1+uintptr(s)*4), unroutedInterrupt)
	}
	startCoreTimer()
	startIPI()
}
