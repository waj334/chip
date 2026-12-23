//go:build esp32

package esp32

import (
	"asm"
	"asm/register"
	"volatile"

	"pkg.si-go.dev/chip/xtensa/lx"
)

// Core interrupt lines the runtime uses. All are level 1, which reaches
// lx through the user exception vector; deviceInterrupt (interrupts.go)
// carries every peripheral source.
const (
	// timer0Interrupt is CCOMPARE0's line: each core's scheduler tick.
	timer0Interrupt = 6
	// swInterrupt7 is Xtensa LX6 internal software interrupt 7 (level 1),
	// used by the ESP32 BTDM Bluetooth controller.
	swInterrupt7 = 7
	// ipiInterrupt is the external line the interrupt matrix routes each
	// core's FROM_CPU_INTR source to (smp.go).
	ipiInterrupt = 2

	// dportCPUIntrFromCPU2 triggers interrupt-matrix source FROM_CPU_INTR2
	// on core 0 (used to deliver software interrupt 7 from core 1 to core 0).
	dportCPUIntrFromCPU2 = dportBase + 0xE4
)

// ticksPerMillis is CCOUNT's rate in cycles per millisecond, set once core
// 0's globals are valid.
var ticksPerMillis uint32

// nextTick holds each core's next CCOMPARE0 deadline: every core has its
// own CCOUNT and timer.
var nextTick [2]uint32

// swInterrupt7Handler is the optional callback for software interrupt 7.
var swInterrupt7Handler func()

// SetSoftwareInterrupt7Handler registers fn for Xtensa level-1 software
// interrupt 7 on core 0 (used by the ESP32 BTDM Bluetooth controller).
func SetSoftwareInterrupt7Handler(fn func()) {
	state := Lock()
	swInterrupt7Handler = fn
	Unlock(state)
}

// TriggerSoftwareInterrupt7 raises software interrupt 7 on core 0. When called
// on core 0 it sets Xtensa INTSET bit 7 directly; when called on core 1 it
// raises FROM_CPU_INTR2 so core 0 services the handler via its interrupt matrix.
//
//sigo:section .iram1
func TriggerSoftwareInterrupt7() {
	if lx.CoreID() == 0 {
		asm.Inline(`
			movi a8, 1 << 7
			wsr a8, intset
			esync
		`, asm.Clobber(register.A8))
		return
	}
	lx.MemoryBarrier()
	volatile.StoreUint32(reg32(dportCPUIntrFromCPU2), 1)
}

// AckFromCPUIntr2 clears the pending FROM_CPU_INTR2 cross-core software interrupt.
//
//sigo:section .iram1
func AckFromCPUIntr2() {
	volatile.StoreUint32(reg32(dportCPUIntrFromCPU2), 0)
}

// ClearSoftwareInterrupt7 clears pending software interrupt 7 on the calling core.
//
//sigo:section .iram1
func clearSoftwareInterrupt7() {
	asm.Inline(`
		movi a8, 1 << 7
		wsr a8, intclear
		esync
	`, asm.Clobber(register.A8))
}

//sigo:export _preinit
func preinit() {
	disableWatchdogs()
	startSystimer()
	mapPSRAM()
}

//sigo:export _postinit
func postinit() {
	raiseCPUClock()
	ticksPerMillis = cpuFrequency() / 1000
}

// init sets up standard output. It runs as package initialization, after
// the heap is ready: the exit hook may allocate.
func init() {
	lx.Controller = intmatrix{}
	initConsole()
}

// startCoreTimer arms the calling core's 1 ms tick.
func startCoreTimer() {
	c := lx.CoreID()
	nextTick[c] = lx.ArmCompare0(lx.CycleCount()+ticksPerMillis, ticksPerMillis)
	lx.EnableCoreInterrupts(1 << timer0Interrupt)
}

//sigo:export _lx_start_timer
func startTimer() {
	startCoreTimer()
	lx.EnableCoreInterrupts(1 << swInterrupt7)
	startDeviceInterrupts()
	startIPI()
}

//sigo:export _lx_interrupt
func interrupt() {
	c := lx.CoreID()
	pending := lx.PendingInterrupts()
	if pending&(1<<ipiInterrupt) != 0 {
		handleIPI(c)
		pending &^= 1 << ipiInterrupt
	}
	if pending&(1<<swInterrupt7) != 0 {
		clearSoftwareInterrupt7()
		if c == 0 {
			if fn := swInterrupt7Handler; fn != nil {
				fn()
			}
		}
		pending &^= 1 << swInterrupt7
	}
	if pending&(1<<deviceInterrupt) != 0 {
		// Only core 0's matrix routes device sources.
		if c == 0 {
			dispatchDeviceInterrupts()
		}
		pending &^= 1 << deviceInterrupt
	}
	if pending&(1<<timer0Interrupt) != 0 {
		// Writing CCOMPARE0 also clears the interrupt. Ticks missed while
		// interrupts were masked are skipped.
		nextTick[c] = lx.ArmCompare0(nextTick[c]+ticksPerMillis, ticksPerMillis)
		if c == 0 {
			// Core 0 keeps time.
			lx.Tick()
		} else {
			lx.Preempt()
		}
		pending &^= 1 << timer0Interrupt
	}
	if pending != 0 {
		lx.DisableCoreInterrupts(pending)
	}
}
