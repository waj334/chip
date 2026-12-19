//go:build arm && cortexm && thumb2

package gdbstub

import (
	"asm"
	"sync/atomic"
)

// Multi-core chips (the RP2350's two Cortex-M33s under SMP): every core has
// its own DebugMonitor, FPB, DWT and DEMCR, and enters DebugMonitorHandler
// on its own. Core 0, whose NVIC takes the USB interrupt the RSP stream
// arrives on, leads: it runs the RSP loop. When it stops it halts the other
// cores, each of which parks in its own DebugMonitor until core 0 resumes it.
// A core that stops by itself (a breakpoint, a watchpoint or a step) parks
// and brings core 0 in. GDB sees each core as a thread (core n is thread
// n+1), selects one with Hg and Hc, and steps one at a time while the others
// stay parked. The breakpoint and watchpoint tables are shared: a parked
// core reprograms its own FPB and DWT from them when they change.

// maxCores is how many cores the stub keeps state for; monitor.S reserves a
// context and a debug stack for each core the chip has, up to this.
const maxCores = 2

// leaderCore runs the RSP loop.
const leaderCore = 0

// haltSpins bounds how long the leader waits for the other cores to park:
// one that has interrupts masked (or runs an interrupt handler of higher
// priority than the IPI) for longer stays running, and GDB can't read its
// registers until the next stop.
const haltSpins = 2_000_000

//sigo:extern coreIndex gdbstub_core_index
func coreIndex() uint32

var (
	// numCores is how many cores run, as ConfigureCores set it.
	numCores uint32 = 1
	// signalCore interrupts a core, which then calls OnDebugIPI.
	signalCore func(core uint32)

	// parked is set while a core (other than the leader) waits in its
	// DebugMonitor, its context saved.
	parked [maxCores]atomic.Uint32
	// haltReq asks a core, interrupted by signalCore, to park.
	haltReq [maxCores]atomic.Uint32
	// stepReq asks a parked core to single-step.
	stepReq [maxCores]atomic.Uint32
	// resumeGen counts the leader's resumes: parked cores run on when it
	// changes.
	resumeGen atomic.Uint32
	// unitsGen counts changes to the breakpoint and watchpoint tables;
	// appliedUnits is what each core's FPB and DWT were programmed from.
	unitsGen     atomic.Uint32
	appliedUnits [maxCores]uint32
	// secondaryStop is 1 + the core that stopped by itself, for the
	// leader to report; 0 for none.
	secondaryStop atomic.Uint32
	// leaderActive is set while the leader is in its DebugMonitor.
	leaderActive atomic.Uint32

	// The leader's RSP state: the core whose stop it reports, the core
	// whose registers g, G, p and P use (Hg), and the core c and s resume
	// (Hc). stepCore is the core a step command picked.
	stopCore uint32
	selCore  uint32
	contCore uint32
	stepCore uint32
)

// ConfigureCores tells the stub how many cores run and how to interrupt
// one, which must make that core call OnDebugIPI. A multi-core platform
// calls it during init, before starting the other cores.
func ConfigureCores(n uint32, signal func(core uint32)) {
	if n < 1 {
		n = 1
	}
	if n > maxCores {
		n = maxCores
	}
	numCores = n
	signalCore = signal
}

// InitCore sets up debugging on a core other than core 0, which Init set
// up: its DebugMonitor priority, FPB and DWT, and DEMCR.MON_EN. Each core
// calls it on itself as it starts.
func InitCore() {
	c := coreIndex() & (maxCores - 1)
	if !initialized || c == leaderCore || c >= numCores {
		return
	}
	shpr3 := mmioLoad32(regSHPR3)
	mmioStore32(regSHPR3, (shpr3&^0xFF)|uint32(monPrio))
	dsb()
	if haltingDebugEnabled() {
		return
	}
	mmioStore32(regDEMCR, (mmioLoad32(regDEMCR)|demcrTrcEna)&^(demcrMonStep|demcrMonPend))
	dsb()
	isb()
	if (mmioLoad32(regDWTLSR) & 0x1) != 0 {
		mmioStore32(regDWTLAR, coreSightUnlockKey)
		dsb()
	}
	appliedUnits[c] = unitsGen.Load()
	applyDebugUnits()
	mmioStore32(regDFSR, dfsrAllMask)
	mmioStore32(regDEMCR, mmioLoad32(regDEMCR)|demcrTrcEna|demcrMonEn)
	dsb()
	isb()
}

// OnDebugIPI handles signalCore's interrupt: it pends the calling core's
// DebugMonitor if the stub asked it to stop. The platform's IPI handler
// calls it.
func OnDebugIPI() {
	c := coreIndex() & (maxCores - 1)
	if c == leaderCore {
		// Another core stopped by itself; a late interrupt, after the
		// leader already handled that stop, is dropped.
		if secondaryStop.Load() == 0 {
			return
		}
	} else if haltReq[c].Swap(0) == 0 {
		return
	}
	mmioStore32(regDEMCR, mmioLoad32(regDEMCR)|demcrMonPend)
	dsb()
	isb()
}

// debugUnitsChanged tells parked cores to reprogram their FPB and DWT
// after the leader changed the breakpoint or watchpoint tables.
func debugUnitsChanged() {
	if numCores > 1 {
		unitsGen.Add(1)
		sev()
	}
}

// applyDebugUnits programs the calling core's FPB and DWT comparators from
// the breakpoint and watchpoint tables.
func applyDebugUnits() {
	for i := uint8(0); i < numFPBCode; i++ {
		v := uint32(0)
		if hwBPs[i].active {
			if comp, ok := encodeFPBComp(hwBPs[i].addr); ok {
				v = comp
			}
		}
		_ = probeWrite32(regFPBComp0+uintptr(i)*4, v)
	}
	if numFPBCode > 0 {
		_ = probeWrite32(regFPBCtrl, 0x3) // KEY | ENABLE
	}
	for i := uint8(0); i < numDWTComp; i++ {
		base := uintptr(i) * 16
		_ = probeWrite32(regDWTFunc+base, 0)
		if !wps[i].active {
			continue
		}
		comp, mask, fn, ok := encodeWatchpoint(wps[i].addr, wps[i].length, wps[i].kind)
		if !ok {
			continue
		}
		_ = probeWrite32(regDWTComp+base, comp)
		if !isARMv8MDWT {
			_ = probeWrite32(regDWTMask+base, mask)
		}
		_ = probeWrite32(regDWTFunc+base, fn)
	}
	dsb()
	isb()
}

func sev() {
	asm.Inline(`dsb sy; sev`)
}

func wfe() {
	asm.Inline(`wfe`)
}

// coreAvailable reports whether core's saved context can be read: the
// leader's always, another core's while it is parked.
func coreAvailable(core uint32) bool {
	return core == leaderCore || (core < numCores && parked[core].Load() != 0)
}

// onTrap is invoked on core's dedicated debug stack by DebugMonitorHandler in
// monitor.S.
//
//sigo:export onTrap gdbstub_onTrap
//sigo:required onTrap
func onTrap(core uint32) {
	if core >= numCores {
		core = leaderCore
	}
	dfsr := mmioLoad32(regDFSR)
	mmioStore32(regDFSR, dfsr&dfsrAllMask)
	mmioStore32(regDEMCR, mmioLoad32(regDEMCR)&^(demcrMonStep|demcrMonPend))
	restoreAfterSingleStep(core)

	if core != leaderCore {
		parkTrap(core, dfsr)
		return
	}
	leaderTrap(dfsr)
}

// classifyStop records why core, the calling core, stopped, from its DFSR;
// it reports whether a debug event (a breakpoint, a watchpoint or a step)
// stopped it, rather than a halt request.
func classifyStop(core uint32, dfsr uint32, interrupted bool) bool {
	st := &stops[core]
	*st = stopInfo{signal: 5} // SIGTRAP
	pc, _ := readGDBReg(core, 15)
	pcAligned := pc &^ 1

	switch {
	case (dfsr & dfsrDwtTrap) != 0:
		for i := uint8(0); i < numDWTComp; i++ {
			fn, ok := probeRead32(regDWTFunc + uintptr(i)*16)
			if ok && (fn&dwtFuncMatched) != 0 && wps[i].active {
				st.watchKind = wps[i].kind
				st.watchAddr = wps[i].addr
				break
			}
		}
		return true
	case (dfsr & dfsrBkpt) != 0:
		if findSWBP(pcAligned) >= 0 {
			st.swBreak = true
		} else if findHWBP(pcAligned) >= 0 {
			st.hwBreak = true
		} else {
			// Hardcoded BKPT instruction in user code (e.g. gdbstub.Breakpoint()):
			// advance stacked PC past the 16-bit BKPT so 'continue' proceeds cleanly.
			insn, ok := probeRead16(uintptr(pcAligned))
			if ok && (insn&0xFF00) == 0xBE00 {
				_ = writeGDBReg(core, 15, pcAligned+2)
			}
		}
		return true
	case (dfsr & dfsrHalted) != 0:
		return true // a single step finished
	}
	if interrupted {
		st.signal = 2 // SIGINT
	}
	return false
}

// leaderTrap runs on the leader: it stops the other cores, reports the stop
// and serves GDB until it resumes.
func leaderTrap(dfsr uint32) {
	inTrap.Store(1)
	leaderActive.Store(1)

	// Ensure USB IRQ remains higher urgency than DebugMonitorHandler.
	ElevateUSBPriorities()

	// Freeze non-debug application USB functions while halted.
	transportSetFrozen(true)

	wasCtrlC := ctrlCPending.Swap(0) != 0
	wasWaitBarrier := waitBarrier.Swap(0) != 0
	own := classifyStop(leaderCore, dfsr, wasCtrlC && !wasWaitBarrier)

	stopCore = leaderCore
	if numCores > 1 {
		haltOthers()
		if s := secondaryStop.Swap(0); s != 0 && !own {
			stopCore = s - 1
		}
	}
	selCore, contCore = stopCore, stopCore

	// If a GDB session is already attached, immediately send the asynchronous stop reply.
	if attached.Load() != 0 {
		sendStopReply()
	}

	// Run synchronous RSP command loop until GDB resumes ('c', 's', 'D', 'k').
	for {
		action := rspCommandLoop()
		if action == rspActionStep && stepCore != leaderCore {
			stepParked(stepCore)
			continue
		}
		if action == rspActionStep {
			prepareSingleStep(leaderCore)
		}
		if action == rspActionContinue || action == rspActionDetach {
			pm := disableIRQs()
			transportSetFrozen(false)
			restoreIRQs(pm)
			if numCores > 1 {
				resumeGen.Add(1)
				sev()
			}
		}
		break
	}

	leaderActive.Store(0)
	inTrap.Store(0)
}

// haltOthers asks every running core to park and waits, a while, until they
// have.
func haltOthers() {
	for c := uint32(0); c < numCores; c++ {
		if c == leaderCore || parked[c].Load() != 0 || signalCore == nil {
			continue
		}
		haltReq[c].Store(1)
		signalCore(c)
	}
	for spin := 0; spin < haltSpins; spin++ {
		all := true
		for c := uint32(0); c < numCores; c++ {
			if c != leaderCore && parked[c].Load() == 0 {
				all = false
			}
		}
		if all {
			return
		}
	}
}

// stepParked single-steps parked core c and reports its stop.
func stepParked(c uint32) {
	if !coreAvailable(c) {
		sendReplyStr("E01")
		return
	}
	secondaryStop.Store(0)
	stepReq[c].Store(1)
	sev()
	for secondaryStop.Load() != c+1 {
		wfe()
	}
	secondaryStop.Store(0)
	stopCore, selCore, contCore = c, c, c
	sendStopReply()
}

// parkTrap runs on a core other than the leader: it parks the core until the
// leader resumes it or asks it to step.
func parkTrap(c uint32, dfsr uint32) {
	event := classifyStop(c, dfsr, false)
	if !event && leaderActive.Load() == 0 {
		// A halt request that arrived after the leader resumed.
		return
	}
	gen := resumeGen.Load()
	parked[c].Store(1)
	if event {
		secondaryStop.CompareAndSwap(0, c+1)
		if leaderActive.Load() == 0 && signalCore != nil {
			signalCore(leaderCore)
		}
	}
	sev()
	for {
		if u := unitsGen.Load(); u != appliedUnits[c] {
			appliedUnits[c] = u
			applyDebugUnits()
		}
		if stepReq[c].Swap(0) != 0 {
			parked[c].Store(0)
			prepareSingleStep(c)
			return
		}
		if resumeGen.Load() != gen {
			break
		}
		wfe()
	}
	parked[c].Store(0)
}
