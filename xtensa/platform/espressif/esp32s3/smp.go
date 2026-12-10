//go:build esp32s3 && smp

package esp32s3

import (
	"sync/atomic"
	"unsafe"

	"pkg.si-go.dev/chip/xtensa/lx"
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32s3/reg/interrupt_core0"
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32s3/reg/interrupt_core1"
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32s3/reg/rtc_cntl"
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32s3/reg/system"
)

// Cross-core interrupts. Writing 1 to SYSTEM's CPU_INTR_FROM_CPU_n raises
// interrupt-matrix source FROM_CPU_INTRn until it is written 0; source n
// is routed to core n's ipiInterrupt line, so archWakeCore interrupts the
// target core at once. pendingIPI carries the reasons: several wakes may
// merge into one interrupt.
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
		system.System.Cpuintrfromcpu0.Store(1)
	} else {
		system.System.Cpuintrfromcpu1.Store(1)
	}
}

// startIPI routes the calling core's FROM_CPU_INTR source to its
// ipiInterrupt line and enables the line.
func startIPI() {
	if lx.CoreID() == 0 {
		system.System.Cpuintrfromcpu0.Store(0)
		interrupt_core0.InterruptCore0.Cpuintrfromcpu0map.Store(ipiInterrupt)
	} else {
		system.System.Cpuintrfromcpu1.Store(0)
		interrupt_core1.InterruptCore1.Cpuintrfromcpu1map.Store(ipiInterrupt)
	}
	lx.EnableCoreInterrupts(1 << ipiInterrupt)
}

// handleIPI acknowledges the calling core's cross-core interrupt, then runs
// the reasons posted for it. Acknowledging first means a wake posted while
// the handler runs raises the interrupt again.
func handleIPI(core uint32) {
	if core == 0 {
		system.System.Cpuintrfromcpu0.Store(0)
	} else {
		system.System.Cpuintrfromcpu1.Store(0)
	}
	lx.MemoryBarrier()
	if reason := atomic.SwapUint32(&pendingIPI[core], 0); reason != 0 {
		lx.HandleIPI(reason)
	}
}

//sigo:extern ets_set_appcpu_boot_addr
func romSetAppCPUBootAddr(addr uint32)

// _esp32s3_start_cpu1 is core 1's entry (appcpu.S).
//
//sigo:extern _esp32s3_start_cpu1
var _esp32s3_start_cpu1 byte

const (
	core1RunStall  = 1 << 0
	core1ClkGateEn = 1 << 1
	core1Resetting = 1 << 2
)

// startSecondaryCores starts core 1 as ESP-IDF does: lift any software
// stall, enable its clock and pulse its reset (unless a debugger has
// already started it), then give the ROM, which holds core 1 in a loop
// waiting for one, the entry point.
//
//sigo:export startSecondaryCores lx.startSecondaryCores
func startSecondaryCores() {
	rtc := rtc_cntl.RtcCntl
	rtc.Options0.ClearBits(rtc_cntl.RegisterOptions0FieldSwstallappcpuc0Mask)
	rtc.Swcpustall.ClearBits(rtc_cntl.RegisterSwcpustallFieldSwstallappcpuc1Mask)

	ctrl := &system.System.Core1control0
	if ctrl.Load()&core1ClkGateEn == 0 {
		ctrl.StoreBits(core1ClkGateEn)
		ctrl.ClearBits(core1RunStall)
		ctrl.StoreBits(core1Resetting)
		ctrl.ClearBits(core1Resetting)
	}
	romSetAppCPUBootAddr(uint32(uintptr(unsafe.Pointer(&_esp32s3_start_cpu1))))
}

//sigo:export secondaryCoreStartTimer lx.secondaryCoreStartTimer
func secondaryCoreStartTimer() {
	romSetAppCPUBootAddr(0)
	startCoreTimer()
	startIPI()
}
