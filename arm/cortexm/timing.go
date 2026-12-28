package cortexm

import (
	"sync/atomic"
	"volatile"

	"pkg.si-go.dev/chip/arm/cortexm/reg/scb"
	"pkg.si-go.dev/chip/arm/cortexm/reg/systick"
)

var _tickCount uint32
var SysTickFrequency uint32 = 100_000_000

// UseExternalTick disables Cortex-M SysTick initialization when set by a
// platform's _postinit hook (for example on nRF52840, where SysTick halts
// during WFE CPU sleep and an always-on hardware timer drives AdvanceTick).
var UseExternalTick bool

//sigo:extern runtime.checksleep
func checksleep(uint64)

//sigo:extern runtime.gctick
func gctick()

type SysTickSource struct{}

func (s SysTickSource) Now() uint64 {
	return nanotime()
}

//sigo:export nanotime runtime.nanotime
//sigo:linkage nanotime weak
func nanotime() uint64 {
	if UseExternalTick || CoreID() != 0 {
		return uint64(atomic.LoadUint32(&_tickCount)) * 1_000_000
	}
	state := DisableInterrupts()
	ticks := volatile.LoadUint32(&_tickCount)
	var reload, cvr uint32
	if systick.Systick.Csr.GetEnable() {
		reload = systick.Systick.Rvr.GetReload()
		if reload != 0 {
			cvr = systick.Systick.Cvr.GetCurrent()
			if scb.Scb.Icsr.GetPendstset() {
				// SysTick rolled over and its ISR has not yet run; re-read
				// CVR in case the wrap occurred between the CVR and ICSR loads.
				cvr = systick.Systick.Cvr.GetCurrent()
				ticks++
			}
		}
	}
	EnableInterrupts(state)
	var sub uint64
	if reload != 0 && cvr <= reload {
		sub = (uint64(reload-cvr) * 1_000_000) / uint64(reload+1)
	}
	return uint64(ticks)*1_000_000 + sub
}

func initSysTick() {
	systick.Systick.Csr.SetEnable(false)

	// Probe implemented priority bits via RAZ/WI behavior of SHPR3.PRI_14:
	// writing 0xFF sets PendSV to the lowest implemented priority, and reading
	// it back yields the exact implemented priority bitmask (e.g. 0xC0 for 2
	// bits on Cortex-M0+, 0xE0 for 3 bits on SAMx5x, 0xF0 for 4 bits on STM32H7).
	scb.Scb.Shpr3.SetPri14(0xFF)
	prioMask := scb.Scb.Shpr3.GetPri14()
	if prioMask == 0 {
		prioMask = 0xF0
	}
	scb.Scb.Shpr3.SetPri14(prioMask)

	if UseExternalTick {
		return
	}

	// One hardware priority level above PendSV.
	scb.Scb.Shpr3.SetPri15(prioMask & (prioMask << 1))

	UpdateSysTickFrequency(SysTickFrequency)

	systick.Systick.Csr.SetTickint(true)
	systick.Systick.Csr.SetClksource(true)
	systick.Systick.Csr.SetEnable(true)

	for !systick.Systick.Csr.GetEnable() {
	}
}

func UpdateSysTickFrequency(value uint32) {
	SysTickFrequency = value
	reload := SysTickFrequency/1000 - 1
	systick.Systick.Rvr.SetReload(reload)
}

// AdvanceTick advances the 1 ms runtime tick counter, wakes due sleeping
// goroutines, and pends PendSV to run the scheduler. Platforms that set
// UseExternalTick call AdvanceTick from an always-on 1 kHz timer ISR.
func AdvanceTick() {
	if CoreID() == 0 {
		ticks := atomic.AddUint32(&_tickCount, 1)
		now := uint64(ticks) * 1_000_000

		checksleep(now)
		gctick()
	}

	// Trigger PendSV to run the scheduler.
	gosched()
}

//sigo:interrupt sysTickHandler SysTickHandler
//sigo:interrupt sysTickHandler SysTickHandler
func sysTickHandler() {
	AdvanceTick()
}

//go:export gosched runtime.gosched
func gosched() {
	// Set the PendSV flag with a plain store. ICSR's pend bits are
	// write-one-to-set and writing zero to them does nothing, but a
	// read-modify-write would write back a PENDSTSET bit read as 1 just
	// before SysTick was taken and pend a second tick for the same
	// millisecond, making the runtime clock run fast.
	scb.Scb.Icsr.Store(scb.RegisterIcsrFieldPendsvsetMask)

	// Take PendSV here, as ARM recommends after setting PENDSVSET: without
	// the barriers the store lands a few instructions later, in the
	// epilogue, where LLVM's ARM CFI is stale (it emits none for epilogues)
	// and debuggers unwind a parked goroutine into garbage. In a handler,
	// or with interrupts masked, PendSV stays pending as before.
	DSB()
	ISB()
}
