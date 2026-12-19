//go:build arm && cortexm && thumb2

// Package gdbstub implements a zero-allocation ARMv7-M / ARMv8-M Mainline
// DebugMonitor GDB Remote Serial Protocol (RSP) stub over USB.
//
// Because the USB controller interrupt is assigned a higher NVIC priority
// (numerically lower) than DebugMonitorHandler, USB EP0 control requests and
// the debug Bulk endpoint remain live while user goroutines and application
// interrupts are halted inside DebugMonitorHandler.
package gdbstub

import (
	"asm"
	"sync/atomic"
	"unsafe"
	"volatile"
)

const (
	regDWTBase uintptr = 0xE0001000
	regDWTCtrl uintptr = 0xE0001000
	regDWTComp uintptr = 0xE0001020
	regDWTMask uintptr = 0xE0001024
	regDWTFunc uintptr = 0xE0001028
	regDWTLAR  uintptr = 0xE0001FB0
	regDWTLSR  uintptr = 0xE0001FB4

	regFPBCtrl  uintptr = 0xE0002000
	regFPBComp0 uintptr = 0xE0002008
	regFPBLAR   uintptr = 0xE0002FB0
	regFPBLSR   uintptr = 0xE0002FB4

	regNVICIPR0 uintptr = 0xE000E400

	regCPUID   uintptr = 0xE000ED00
	regAIRCR   uintptr = 0xE000ED0C
	regSHPR3   uintptr = 0xE000ED20 // PRI_12 (DebugMonitor) is bits [7:0]
	regDFSR    uintptr = 0xE000ED30
	regCLIDR   uintptr = 0xE000ED78
	regMPUType uintptr = 0xE000ED90
	regMPUCtrl uintptr = 0xE000ED94
	regMPURNR  uintptr = 0xE000ED98
	regMPURBAR uintptr = 0xE000ED9C
	regMPURASR uintptr = 0xE000EDA0
	regDHCSR   uintptr = 0xE000EDF0
	regDEMCR   uintptr = 0xE000EDFC
	regICIMVAU uintptr = 0xE000EF58
	regDCCMVAU uintptr = 0xE000EF64

	coreSightUnlockKey uint32 = 0xC5ACCE55

	dhcsrDebugEn uint32 = 1 << 0

	demcrMonEn   uint32 = 1 << 16
	demcrMonPend uint32 = 1 << 17
	demcrMonStep uint32 = 1 << 18
	demcrTrcEna  uint32 = 1 << 24

	dfsrHalted   uint32 = 1 << 0
	dfsrBkpt     uint32 = 1 << 1
	dfsrDwtTrap  uint32 = 1 << 2
	dfsrVCatch   uint32 = 1 << 3
	dfsrExternal uint32 = 1 << 4
	dfsrAllMask  uint32 = 0x1F

	dwtFuncMatched uint32 = 1 << 24

	bkptInsn uint16 = 0xBE00

	maxSWBreakpoints = 16
	maxHWBreakpoints = 8
	maxWatchpoints   = 4
	maxUSBIRQs       = 8
)

// debugContext matches the 128-byte layout in monitor.S.
type debugContext struct {
	r4to11    [8]uint32
	msp       uint32
	psp       uint32
	excReturn uint32
	primask   uint32
	basepri   uint32
	control   uint32
	fpActive  uint32
	pad       uint32
	s16to31   [16]uint32
}

// gdbstub_ctx holds each core's context, saved by DebugMonitorHandler
// (monitor.S reserves one per core the chip has, up to maxCores).
//
//sigo:extern gdbstub_ctx
var gdbstub_ctx [maxCores]debugContext

//sigo:extern gdbstub_probe_ok
var gdbstub_probe_ok uint32

//sigo:extern rawProbeRead8 gdbstub_probeRead8
func rawProbeRead8(addr uintptr) uint8

//sigo:extern rawProbeRead16 gdbstub_probeRead16
func rawProbeRead16(addr uintptr) uint16

//sigo:extern rawProbeRead32 gdbstub_probeRead32
func rawProbeRead32(addr uintptr) uint32

func probeRead8(addr uintptr) (uint8, bool) {
	v := rawProbeRead8(addr)
	return v, volatile.LoadUint32(&gdbstub_probe_ok) != 0
}

func probeRead16(addr uintptr) (uint16, bool) {
	v := rawProbeRead16(addr)
	return v, volatile.LoadUint32(&gdbstub_probe_ok) != 0
}

func probeRead32(addr uintptr) (uint32, bool) {
	v := rawProbeRead32(addr)
	return v, volatile.LoadUint32(&gdbstub_probe_ok) != 0
}

//sigo:extern probeWrite8 gdbstub_probeWrite8
func probeWrite8(addr uintptr, val uint8) uint32

//sigo:extern probeWrite16 gdbstub_probeWrite16
func probeWrite16(addr uintptr, val uint16) uint32

//sigo:extern probeWrite32 gdbstub_probeWrite32
func probeWrite32(addr uintptr, val uint32) uint32

type swBreakpoint struct {
	addr     uint32
	origInsn uint16
	active   bool
}

type hwBreakpoint struct {
	addr   uint32
	active bool
}

type watchKind uint8

const (
	watchNone   watchKind = 0
	watchWrite  watchKind = 2 // Z2
	watchRead   watchKind = 3 // Z3
	watchAccess watchKind = 4 // Z4
)

type hwWatchpoint struct {
	addr   uint32
	length uint32
	kind   watchKind
	active bool
}

var (
	initialized bool
	hasCaches   bool
	isARMv8MDWT bool

	prioMask    uint8
	usbPrio     uint8
	monPrio     uint8
	stepBasePri uint8

	fpbRev     uint8
	numFPBCode uint8
	numDWTComp uint8

	swBPs [maxSWBreakpoints]swBreakpoint
	hwBPs [maxHWBreakpoints]hwBreakpoint
	wps   [maxWatchpoints]hwWatchpoint

	usbIRQs    [maxUSBIRQs]int16
	numUSBIRQs uint8

	inTrap       atomic.Uint32
	attached     atomic.Uint32
	ctrlCPending atomic.Uint32
	waitBarrier  atomic.Uint32

	// Single-step state, per core: each core steps on its own DebugMonitor.
	stepping         [maxCores]bool
	savedUserBasePri [maxCores]uint32
	tempSWBypassIdx  = [maxCores]int8{-1, -1}
	tempHWBypassIdx  = [maxCores]int8{-1, -1}

	// stops holds why each core last stopped.
	stops = [maxCores]stopInfo{{signal: 5}, {signal: 5}}
)

// stopInfo is why a core stopped, for its stop reply.
type stopInfo struct {
	signal    uint8
	watchKind watchKind
	watchAddr uint32
	swBreak   bool
	hwBreak   bool
}

func mmioLoad32(addr uintptr) uint32 {
	return volatile.LoadUint32((*uint32)(unsafe.Pointer(addr)))
}

func mmioStore32(addr uintptr, val uint32) {
	volatile.StoreUint32((*uint32)(unsafe.Pointer(addr)), val)
}

func dsb() {
	asm.Inline(`dsb sy`)
}

func isb() {
	asm.Inline(`isb sy`)
}

func wfi() {
	asm.Inline(`wfi`)
}

func disableIRQs() uint32 {
	var pm uint32
	asm.Inline(`mrs {{pm}}, primask; cpsid i`, asm.Out(&pm))
	return pm
}

func restoreIRQs(pm uint32) {
	asm.Inline(`msr primask, {{pm}}; isb sy`, asm.In(pm))
}

func init() {
	Init()
}

// Init configures DebugMonitor exception priority, unlocks and resets FPB and
// DWT comparators, and enables DEMCR.TRCENA | DEMCR.MON_EN (unless an external
// SWD/JTAG halting debugger already owns DHCSR.C_DEBUGEN).
func Init() {
	if initialized {
		return
	}
	initialized = true

	// Detect L1 I/D caches via SCB->CLIDR (non-zero on Cortex-M7/M55/M85; RAZ on Cortex-M3/M4/M33).
	hasCaches = (mmioLoad32(regCLIDR) & 0x7) != 0

	// Detect ARMv8-M Mainline DWT architecture (Cortex-M33/M55/M85 have PartNo 0xD2x/0xD3x).
	cpuid := mmioLoad32(regCPUID)
	partNo := (cpuid >> 4) & 0xFFF
	isARMv8MDWT = (partNo & 0xF00) == 0xD00

	// Probe implemented NVIC priority bits via SHPR3.PRI_12 (DebugMonitor, bits [7:0]).
	shpr3 := mmioLoad32(regSHPR3)
	mmioStore32(regSHPR3, (shpr3&^0xFF)|0xFF)
	dsb()
	mask := uint8(mmioLoad32(regSHPR3) & 0xFF)
	if mask == 0 {
		mask = 0xF0
	}
	prioMask = mask
	step := mask & uint8(-int8(mask))

	// Priority hierarchy (lower numerical value = higher urgency):
	//   USB IRQ:           1 * step (e.g. 0x10 on 4-bit NVIC) -> preempts DebugMonitor
	//   DebugMonitor:      2 * step (e.g. 0x20 on 4-bit NVIC) -> preempts all app IRQs (0x80), SysTick, PendSV
	//   Single-step mask:  3 * step (e.g. 0x30 on 4-bit NVIC) -> masks app IRQs/SysTick/PendSV during 's', keeps USB & DebugMonitor live
	usbPrio = step
	monPrio = 2 * step
	stepBasePri = 3 * step

	mmioStore32(regSHPR3, (shpr3&^0xFF)|uint32(monPrio))
	dsb()
	isb()

	// Do not override an external SWD/JTAG probe (or companion bootloader IC
	// such as Teensy 4.x MKL02) that already holds DHCSR.C_DEBUGEN active;
	// DEMCR.MON_PEND async halts remain functional while keeping USB IRQ elevated.
	if (mmioLoad32(regDHCSR) & dhcsrDebugEn) != 0 {
		ElevateUSBPriorities()
		return
	}

	// Enable DWT/ITM trace block before probing DWT/FPB registers.
	demcr := mmioLoad32(regDEMCR)
	demcr |= demcrTrcEna
	demcr &^= demcrMonStep | demcrMonPend
	mmioStore32(regDEMCR, demcr)
	dsb()
	isb()

	// Unlock DWT CoreSight software lock on Cortex-M7 if implemented (FPB has no LAR).
	if (mmioLoad32(regDWTLSR) & 0x1) != 0 {
		mmioStore32(regDWTLAR, coreSightUnlockKey)
		dsb()
	}

	// Probe FPB revision and code comparator count.
	fpCtrl := mmioLoad32(regFPBCtrl)
	fpbRev = uint8((fpCtrl >> 28) & 0xF)
	nCode := uint8(((fpCtrl >> 4) & 0xF) | (((fpCtrl >> 12) & 0x7) << 4))
	if nCode > maxHWBreakpoints {
		nCode = maxHWBreakpoints
	}
	numFPBCode = nCode
	for i := uint8(0); i < numFPBCode; i++ {
		mmioStore32(regFPBComp0+uintptr(i)*4, 0)
	}
	if numFPBCode > 0 {
		mmioStore32(regFPBCtrl, 0x3) // KEY | ENABLE
	}

	// Probe DWT comparator count.
	dwtCtrl := mmioLoad32(regDWTCtrl)
	nComp := uint8((dwtCtrl >> 28) & 0xF)
	if nComp > maxWatchpoints {
		nComp = maxWatchpoints
	}
	numDWTComp = nComp
	for i := uint8(0); i < numDWTComp; i++ {
		mmioStore32(regDWTFunc+uintptr(i)*16, 0)
	}

	// Clear stale DFSR flags and activate DebugMonitor exceptions.
	mmioStore32(regDFSR, dfsrAllMask)
	mmioStore32(regDEMCR, (mmioLoad32(regDEMCR)&^(demcrMonStep|demcrMonPend))|demcrTrcEna|demcrMonEn)
	dsb()
	isb()

	ElevateUSBPriorities()
}

// RegisterUSBIRQ records a platform USB controller NVIC interrupt number so its
// priority is elevated above DebugMonitorHandler whenever USB starts.
func RegisterUSBIRQ(irq int16) {
	if irq < 0 {
		return
	}
	for i := uint8(0); i < numUSBIRQs; i++ {
		if usbIRQs[i] == irq {
			setNVICPrio(irq, usbPrio)
			return
		}
	}
	if int(numUSBIRQs) < maxUSBIRQs {
		usbIRQs[numUSBIRQs] = irq
		numUSBIRQs++
	}
	if usbPrio != 0 {
		setNVICPrio(irq, usbPrio)
	}
}

// ElevateUSBPriorities sets every registered USB controller IRQ to usbPrio
// (strictly higher urgency than DebugMonitorHandler). Call after ctrl.Start()
// because platform HAL Start() routines reset IRQ priority to 0x80.
func ElevateUSBPriorities() {
	if !initialized {
		Init()
	}
	for i := uint8(0); i < numUSBIRQs; i++ {
		setNVICPrio(usbIRQs[i], usbPrio)
	}
}

func setNVICPrio(irq int16, prio uint8) {
	if irq < 0 || prio == 0 {
		return
	}
	wordIdx := uintptr(irq) / 4
	byteShift := (uint(irq) % 4) * 8
	addr := regNVICIPR0 + wordIdx*4
	cur := mmioLoad32(addr)
	cur &^= 0xFF << byteShift
	cur |= uint32(prio&prioMask) << byteShift
	mmioStore32(addr, cur)
	dsb()
}

// Breakpoint triggers a synchronous DebugMonitor software breakpoint trap.
func Breakpoint() {
	if (mmioLoad32(regDEMCR) & demcrMonEn) == 0 {
		return
	}
	asm.Inline(`bkpt #0`)
}

// WaitForDebugger ensures a USB debug transport is active and halts execution
// in DebugMonitorHandler until a GDB host attaches and resumes the target.
func WaitForDebugger() {
	Init()
	if (mmioLoad32(regDHCSR) & dhcsrDebugEn) != 0 {
		return
	}
	EnsureStandaloneStarted()
	ElevateUSBPriorities()
	waitBarrier.Store(1)
	mmioStore32(regDEMCR, mmioLoad32(regDEMCR)|demcrMonPend)
	dsb()
	isb()
}

// RequestAsyncHalt pends DebugMonitorHandler from the USB RX ISR when an
// asynchronous Ctrl-C (0x03) byte arrives while the target is running.
func RequestAsyncHalt() {
	if inTrap.Load() != 0 {
		return
	}
	ctrlCPending.Store(1)
	mmioStore32(regDEMCR, mmioLoad32(regDEMCR)|demcrMonPend)
	dsb()
}

func syncICacheAddr(addr uint32) {
	dsb()
	if hasCaches {
		line := addr &^ 31
		mmioStore32(regDCCMVAU, line)
		dsb()
		mmioStore32(regICIMVAU, line)
	}
	dsb()
	isb()
}

func findSWBP(addr uint32) int {
	addr &^= 1
	for i := 0; i < maxSWBreakpoints; i++ {
		if swBPs[i].active && swBPs[i].addr == addr {
			return i
		}
	}
	return -1
}

func findHWBP(addr uint32) int {
	addr &^= 1
	for i := 0; i < int(numFPBCode); i++ {
		if hwBPs[i].active && hwBPs[i].addr == addr {
			return i
		}
	}
	return -1
}

func encodeFPBComp(addr uint32) (uint32, bool) {
	addr &^= 1
	if fpbRev >= 1 {
		// FPB v2 (Cortex-M7, Cortex-M33): full 32-bit address space including XIP QSPI/FlexSPI.
		return addr | 1, true
	}
	// FPB v1 (Cortex-M3, Cortex-M4): matches Code region < 0x2000_0000 only.
	if addr >= 0x2000_0000 {
		return 0, false
	}
	replace := uint32(1) << 30 // 01: BKPT on lower halfword
	if (addr & 2) != 0 {
		replace = uint32(2) << 30 // 10: BKPT on upper halfword
	}
	return replace | (addr & 0x1FFF_FFFC) | 1, true
}

func insertHWBreakpoint(addr uint32) bool {
	addr &^= 1
	if findHWBP(addr) >= 0 {
		return true
	}
	compVal, ok := encodeFPBComp(addr)
	if !ok || numFPBCode == 0 {
		return false
	}
	for i := uint8(0); i < numFPBCode; i++ {
		if !hwBPs[i].active {
			if probeWrite32(regFPBComp0+uintptr(i)*4, compVal) == 0 {
				return false
			}
			_ = probeWrite32(regFPBCtrl, 0x3)
			dsb()
			isb()
			hwBPs[i] = hwBreakpoint{addr: addr, active: true}
			debugUnitsChanged()
			return true
		}
	}
	return false
}

func removeHWBreakpoint(addr uint32) bool {
	addr &^= 1
	idx := findHWBP(addr)
	if idx < 0 {
		return false
	}
	_ = probeWrite32(regFPBComp0+uintptr(idx)*4, 0)
	dsb()
	isb()
	hwBPs[idx] = hwBreakpoint{}
	debugUnitsChanged()
	for c := range tempHWBypassIdx {
		if int8(idx) == tempHWBypassIdx[c] {
			tempHWBypassIdx[c] = -1
		}
	}
	return true
}

func insertSWBreakpoint(addr uint32) bool {
	addr &^= 1
	if findSWBP(addr) >= 0 || findHWBP(addr) >= 0 {
		return true
	}

	// Attempt to patch 0xBE00 in RAM/ITCM and verify readback; if the address
	// resides in non-writable Flash or XIP memory (including RP2350's writable
	// 16 KB XIP cache at 0x10000000..0x1FFFFFFF), promote directly to FPB.
	if isXIPOrFlashAperture(addr) || !mpuAllowsRange(addr, 2, true) {
		return insertHWBreakpoint(addr)
	}
	orig, ok := probeRead16(uintptr(addr))
	if !ok {
		return false
	}
	if probeWrite16(uintptr(addr), bkptInsn) != 0 {
		syncICacheAddr(addr)
		verify, vok := probeRead16(uintptr(addr))
		if vok && verify == bkptInsn {
			for i := 0; i < maxSWBreakpoints; i++ {
				if !swBPs[i].active {
					swBPs[i] = swBreakpoint{
						addr:     addr,
						origInsn: orig,
						active:   true,
					}
					return true
				}
			}
			// Table full: restore original halfword before falling back to FPB.
			_ = probeWrite16(uintptr(addr), orig)
			syncICacheAddr(addr)
		}
	}
	return insertHWBreakpoint(addr)
}

func isXIPOrFlashAperture(addr uint32) bool {
	// STM32 internal Flash (0x08000000..0x0FFFFFFF), RP2350 XIP QSPI cache
	// (0x10000000..0x1FFFFFFF, whose cache lines accept dirty writes and later
	// evict them), and Cortex-M7 FlexSPI/QSPI/OCTOSPI XIP (0x60000000..0x9FFFFFFF).
	return (addr >= 0x0800_0000 && addr < 0x2000_0000) ||
		(addr >= 0x6000_0000 && addr < 0xA000_0000)
}

func removeSWBreakpoint(addr uint32) bool {
	addr &^= 1
	idx := findSWBP(addr)
	if idx >= 0 {
		_ = probeWrite16(uintptr(addr), swBPs[idx].origInsn)
		syncICacheAddr(addr)
		swBPs[idx] = swBreakpoint{}
		for c := range tempSWBypassIdx {
			if int8(idx) == tempSWBypassIdx[c] {
				tempSWBypassIdx[c] = -1
			}
		}
		return true
	}
	// May have been promoted to an FPB hardware breakpoint.
	return removeHWBreakpoint(addr)
}

func encodeWatchpoint(addr, length uint32, kind watchKind) (comp, mask, fn uint32, ok bool) {
	if length == 0 {
		length = 1
	}
	if isARMv8MDWT {
		// ARMv8-M DWT supports 1, 2, or 4 byte naturally aligned data address matches.
		var sz uint32
		switch {
		case length <= 1:
			sz = 0
		case length == 2 && (addr&1) == 0:
			sz = 1
		case length <= 4 && (addr&3) == 0:
			sz = 2
		default:
			return 0, 0, 0, false
		}
		var match uint32
		switch kind {
		case watchAccess:
			match = 4
		case watchWrite:
			match = 5
		case watchRead:
			match = 6
		default:
			return 0, 0, 0, false
		}
		const actionDebugEvent = 1 << 4
		return addr, 0, (sz << 10) | actionDebugEvent | match, true
	}

	// ARMv7-M DWT uses DWT_MASKn (number of masked low address bits, 0..15).
	var maskBits uint32
	span := uint32(1)
	for span < length && maskBits < 15 {
		span <<= 1
		maskBits++
	}
	var funcCode uint32
	switch kind {
	case watchRead:
		funcCode = 5
	case watchWrite:
		funcCode = 6
	case watchAccess:
		funcCode = 7
	default:
		return 0, 0, 0, false
	}
	return addr &^ (span - 1), maskBits, funcCode, true
}

func insertWatchpoint(addr, length uint32, kind watchKind) bool {
	if numDWTComp == 0 {
		return false
	}
	for i := uint8(0); i < numDWTComp; i++ {
		if wps[i].active && wps[i].addr == addr && wps[i].length == length && wps[i].kind == kind {
			return true
		}
	}
	comp, mask, fn, ok := encodeWatchpoint(addr, length, kind)
	if !ok {
		return false
	}
	for i := uint8(0); i < numDWTComp; i++ {
		if !wps[i].active {
			base := uintptr(i) * 16
			_ = probeWrite32(regDWTFunc+base, 0)
			_ = probeWrite32(regDWTComp+base, comp)
			if !isARMv8MDWT {
				_ = probeWrite32(regDWTMask+base, mask)
			}
			_ = probeWrite32(regDWTFunc+base, fn)
			dsb()
			isb()
			wps[i] = hwWatchpoint{
				addr:   addr,
				length: length,
				kind:   kind,
				active: true,
			}
			debugUnitsChanged()
			return true
		}
	}
	return false
}

func removeWatchpoint(addr, length uint32, kind watchKind) bool {
	for i := uint8(0); i < numDWTComp; i++ {
		if wps[i].active && wps[i].addr == addr && wps[i].length == length && wps[i].kind == kind {
			_ = probeWrite32(regDWTFunc+uintptr(i)*16, 0)
			dsb()
			isb()
			wps[i] = hwWatchpoint{}
			debugUnitsChanged()
			return true
		}
	}
	return false
}

func clearAllBreakpointsAndWatchpoints() {
	for i := 0; i < maxSWBreakpoints; i++ {
		if swBPs[i].active {
			_ = probeWrite16(uintptr(swBPs[i].addr), swBPs[i].origInsn)
			syncICacheAddr(swBPs[i].addr)
			swBPs[i] = swBreakpoint{}
		}
	}
	for i := uint8(0); i < numFPBCode; i++ {
		if hwBPs[i].active {
			_ = probeWrite32(regFPBComp0+uintptr(i)*4, 0)
			hwBPs[i] = hwBreakpoint{}
		}
	}
	for i := uint8(0); i < numDWTComp; i++ {
		if wps[i].active {
			_ = probeWrite32(regDWTFunc+uintptr(i)*16, 0)
			wps[i] = hwWatchpoint{}
		}
	}
	for c := range tempSWBypassIdx {
		tempSWBypassIdx[c] = -1
		tempHWBypassIdx[c] = -1
	}
	dsb()
	isb()
	debugUnitsChanged()
}

// mpuAllowsByte checks ARMv7-M PMSAv7 MPU permissions in software before
// issuing a probe access when the MPU is active. On SoCs like NXP i.MX RT1062,
// unmapped AXI regions (e.g. unclocked SEMC 0x80000000..0xDFFFFFFF) rely on an
// MPU no-access background region to prevent AXI bus stalls, and XIP Flash is
// mapped read-only in the MPU.
func mpuAllowsByte(addr uint32, write bool) bool {
	if isARMv8MDWT {
		return true
	}
	// System Control Space / PPB (0xE0000000..0xE00FFFFF) always bypasses the MPU.
	if addr >= 0xE0000000 && addr < 0xE0100000 {
		return true
	}
	ctrl := mmioLoad32(regMPUCtrl)
	if (ctrl & 1) == 0 {
		return true
	}
	dregion := (mmioLoad32(regMPUType) >> 8) & 0xFF
	if dregion == 0 {
		return true
	}

	savedRNR := mmioLoad32(regMPURNR)
	matched := false
	var matchedRASR uint32

	for r := uint32(0); r < dregion; r++ {
		mmioStore32(regMPURNR, r)
		rasr := mmioLoad32(regMPURASR)
		if (rasr & 1) == 0 {
			continue
		}
		rbar := mmioLoad32(regMPURBAR)
		if ignoreNilGuardRegion && isNilGuardRegion(r, dregion, rbar, rasr) {
			continue
		}
		sizeField := (rasr >> 1) & 0x1F
		if sizeField < 4 {
			continue
		}
		if sizeField >= 31 {
			if (rasr & 0xFF00) != 0 {
				subIdx := (addr >> 29) & 7
				if ((rasr >> (8 + subIdx)) & 1) != 0 {
					continue
				}
			}
		} else {
			sizeLog2 := sizeField + 1
			mask := ^((uint32(1) << sizeLog2) - 1)
			base := rbar & mask
			if (addr & mask) != base {
				continue
			}
			if sizeLog2 >= 8 && (rasr&0xFF00) != 0 {
				subIdx := (addr - base) >> (sizeLog2 - 3)
				if ((rasr >> (8 + subIdx)) & 1) != 0 {
					continue
				}
			}
		}
		matched = true
		matchedRASR = rasr
	}
	mmioStore32(regMPURNR, savedRNR)

	if !matched {
		// PRIVDEFENA (bit 2) allows privileged accesses to use the default memory map.
		return (ctrl & (1 << 2)) != 0
	}
	ap := (matchedRASR >> 24) & 0x7
	if ap == 0 {
		return false
	}
	if write && ap >= 5 {
		return false
	}
	return true
}

// isNilGuardRegion reports whether MPU region r is the one
// cortexm.initNilGuard sets up: the highest region, covering the first 4 KB
// with no access.
func isNilGuardRegion(r, dregion, rbar, rasr uint32) bool {
	const guardRASR = 1<<28 | 11<<1 | 1 // XN, AP=000, 4 KB, enabled
	return r == dregion-1 && rbar&^0x1F == 0 && rasr == guardRASR
}

func mpuAllowsRange(addr uint32, length uint32, write bool) bool {
	if length == 0 {
		return true
	}
	end := addr + length - 1
	if end < addr {
		return false
	}
	if !mpuAllowsByte(addr, write) || !mpuAllowsByte(end, write) {
		return false
	}
	// Also check 32-byte boundary crossings inside the span (minimum PMSAv7 region size is 32 B).
	for cur := (addr &^ 31) + 32; cur <= end && cur >= addr; cur += 32 {
		if !mpuAllowsByte(cur, write) {
			return false
		}
	}
	return true
}

// readMemorySafe reads len(dst) bytes from target memory using fault-safe probes
// and masks any active 0xBE00 software breakpoints with their saved instructions.
func readMemorySafe(addr uint32, dst []byte) bool {
	if !mpuAllowsRange(addr, uint32(len(dst)), false) {
		return false
	}
	n := len(dst)
	off := 0
	for off < n {
		cur := addr + uint32(off)
		rem := n - off
		if (cur&3) == 0 && rem >= 4 {
			w, ok := probeRead32(uintptr(cur))
			if !ok {
				return false
			}
			dst[off+0] = byte(w)
			dst[off+1] = byte(w >> 8)
			dst[off+2] = byte(w >> 16)
			dst[off+3] = byte(w >> 24)
			off += 4
		} else if (cur&1) == 0 && rem >= 2 {
			h, ok := probeRead16(uintptr(cur))
			if !ok {
				return false
			}
			dst[off+0] = byte(h)
			dst[off+1] = byte(h >> 8)
			off += 2
		} else {
			b, ok := probeRead8(uintptr(cur))
			if !ok {
				return false
			}
			dst[off] = b
			off++
		}
	}

	// Mask active software breakpoints (0xBE00) with original instruction bytes.
	end := addr + uint32(n)
	for i := 0; i < maxSWBreakpoints; i++ {
		if !swBPs[i].active {
			continue
		}
		bpAddr := swBPs[i].addr
		if bpAddr+2 <= addr || bpAddr >= end {
			continue
		}
		if bpAddr >= addr && bpAddr < end {
			dst[bpAddr-addr] = byte(swBPs[i].origInsn)
		}
		if bpAddr+1 >= addr && bpAddr+1 < end {
			dst[bpAddr+1-addr] = byte(swBPs[i].origInsn >> 8)
		}
	}
	return true
}

// writeMemorySafe writes src to target memory using fault-safe probes, keeping
// any overlapping active software breakpoints intact.
func writeMemorySafe(addr uint32, src []byte) bool {
	if !mpuAllowsRange(addr, uint32(len(src)), true) {
		return false
	}
	n := len(src)
	off := 0
	for off < n {
		cur := addr + uint32(off)
		rem := n - off
		if (cur&3) == 0 && rem >= 4 {
			w := uint32(src[off]) | uint32(src[off+1])<<8 | uint32(src[off+2])<<16 | uint32(src[off+3])<<24
			if probeWrite32(uintptr(cur), w) == 0 {
				return false
			}
			off += 4
		} else if (cur&1) == 0 && rem >= 2 {
			h := uint16(src[off]) | uint16(src[off+1])<<8
			if probeWrite16(uintptr(cur), h) == 0 {
				return false
			}
			off += 2
		} else {
			if probeWrite8(uintptr(cur), src[off]) == 0 {
				return false
			}
			off++
		}
	}

	// Update saved original bytes and re-patch 0xBE00 if write overlapped a SW BP.
	end := addr + uint32(n)
	for i := 0; i < maxSWBreakpoints; i++ {
		if !swBPs[i].active {
			continue
		}
		bpAddr := swBPs[i].addr
		if bpAddr+2 <= addr || bpAddr >= end {
			continue
		}
		lo := byte(swBPs[i].origInsn)
		hi := byte(swBPs[i].origInsn >> 8)
		if bpAddr >= addr && bpAddr < end {
			lo = src[bpAddr-addr]
		}
		if bpAddr+1 >= addr && bpAddr+1 < end {
			hi = src[bpAddr+1-addr]
		}
		swBPs[i].origInsn = uint16(lo) | uint16(hi)<<8
		_ = probeWrite16(uintptr(bpAddr), bkptInsn)
		syncICacheAddr(bpAddr)
	}
	return true
}

func exceptionFrameBase(core uint32) uintptr {
	c := &gdbstub_ctx[core]
	if (c.excReturn & 0x4) != 0 {
		return uintptr(c.psp)
	}
	return uintptr(c.msp)
}

func exceptionFrameSize(core uint32, frameBase uintptr) uint32 {
	size := uint32(32)
	if (gdbstub_ctx[core].excReturn & 0x10) == 0 {
		size += 72
	}
	xpsr := volatile.LoadUint32((*uint32)(unsafe.Pointer(frameBase + 28)))
	if (xpsr & (1 << 9)) != 0 {
		size += 4
	}
	return size
}

// readGDBReg reads register reg of core's saved context.
func readGDBReg(core uint32, reg int) (uint32, bool) {
	frame := exceptionFrameBase(core)
	ctx := &gdbstub_ctx[core]
	switch {
	case reg >= 0 && reg <= 3:
		return volatile.LoadUint32((*uint32)(unsafe.Pointer(frame + uintptr(reg)*4))), true
	case reg >= 4 && reg <= 11:
		return ctx.r4to11[reg-4], true
	case reg == 12:
		return volatile.LoadUint32((*uint32)(unsafe.Pointer(frame + 16))), true
	case reg == 13: // sp prior to exception stacking
		return uint32(frame) + exceptionFrameSize(core, frame), true
	case reg == 14: // lr
		return volatile.LoadUint32((*uint32)(unsafe.Pointer(frame + 20))), true
	case reg == 15: // pc
		return volatile.LoadUint32((*uint32)(unsafe.Pointer(frame + 24))), true
	case reg == 16: // xpsr
		return volatile.LoadUint32((*uint32)(unsafe.Pointer(frame + 28))), true
	case hasHardwareFPU && reg >= 17 && reg <= 32: // s0..s15
		if ctx.fpActive != 0 {
			return volatile.LoadUint32((*uint32)(unsafe.Pointer(frame + 32 + uintptr(reg-17)*4))), true
		}
		return 0, true
	case hasHardwareFPU && reg >= 33 && reg <= 48: // s16..s31
		if ctx.fpActive != 0 {
			return ctx.s16to31[reg-33], true
		}
		return 0, true
	case hasHardwareFPU && reg == 49: // fpscr
		if ctx.fpActive != 0 {
			return volatile.LoadUint32((*uint32)(unsafe.Pointer(frame + 32 + 16*4))), true
		}
		return 0, true
	case reg == regMSP, reg == regPSP:
		// The interrupted code's stack pointers (org.gnu.gdb.arm.m-system),
		// read only: the one the exception frame went on is sp's value.
		onPSP := (ctx.excReturn & 0x4) != 0
		if (reg == regPSP) == onPSP {
			return uint32(frame) + exceptionFrameSize(core, frame), true
		}
		if reg == regPSP {
			return ctx.psp, true
		}
		return ctx.msp, true
	default:
		return 0, false
	}
}

// regMSP and regPSP follow the core and FPU registers in the g packet: the
// stack pointers of handler and thread mode. On a core stopped in an
// interrupt handler, psp is where the running goroutine's stack is.
const (
	regMSP = numGDBRegs
	regPSP = numGDBRegs + 1
)

// writeGDBReg writes register reg of core's saved context.
func writeGDBReg(core uint32, reg int, val uint32) bool {
	frame := exceptionFrameBase(core)
	ctx := &gdbstub_ctx[core]
	switch {
	case reg >= 0 && reg <= 3:
		volatile.StoreUint32((*uint32)(unsafe.Pointer(frame+uintptr(reg)*4)), val)
		return true
	case reg >= 4 && reg <= 11:
		ctx.r4to11[reg-4] = val
		return true
	case reg == 12:
		volatile.StoreUint32((*uint32)(unsafe.Pointer(frame+16)), val)
		return true
	case reg == 13:
		// Adjust saved PSP/MSP by relocating the hardware exception frame to val - frameSize.
		fSize := exceptionFrameSize(core, frame)
		newBase := uintptr(val - fSize)
		if newBase != frame {
			words := int(fSize / 4)
			if newBase < frame {
				for i := 0; i < words; i++ {
					w := volatile.LoadUint32((*uint32)(unsafe.Pointer(frame + uintptr(i)*4)))
					volatile.StoreUint32((*uint32)(unsafe.Pointer(newBase+uintptr(i)*4)), w)
				}
			} else {
				for i := words - 1; i >= 0; i-- {
					w := volatile.LoadUint32((*uint32)(unsafe.Pointer(frame + uintptr(i)*4)))
					volatile.StoreUint32((*uint32)(unsafe.Pointer(newBase+uintptr(i)*4)), w)
				}
			}
			// Clear STKALIGN bit if newBase is already 8-byte aligned and fSize included pad.
			if (ctx.excReturn & 0x4) != 0 {
				ctx.psp = uint32(newBase)
			} else {
				ctx.msp = uint32(newBase)
			}
		}
		return true
	case reg == 14:
		volatile.StoreUint32((*uint32)(unsafe.Pointer(frame+20)), val)
		return true
	case reg == 15:
		// Preserve Thumb state bit in xPSR; instruction address in stacked PC has bit 0 cleared.
		volatile.StoreUint32((*uint32)(unsafe.Pointer(frame+24)), val&^1)
		xpsr := volatile.LoadUint32((*uint32)(unsafe.Pointer(frame + 28)))
		volatile.StoreUint32((*uint32)(unsafe.Pointer(frame+28)), xpsr|(1<<24))
		return true
	case reg == 16:
		// Keep Thumb bit (bit 24) and original STKALIGN bit (bit 9) intact.
		orig := volatile.LoadUint32((*uint32)(unsafe.Pointer(frame + 28)))
		cleaned := (val &^ (1 << 9)) | (orig & (1 << 9)) | (1 << 24)
		volatile.StoreUint32((*uint32)(unsafe.Pointer(frame+28)), cleaned)
		return true
	case hasHardwareFPU && reg >= 17 && reg <= 32:
		if ctx.fpActive != 0 {
			volatile.StoreUint32((*uint32)(unsafe.Pointer(frame+32+uintptr(reg-17)*4)), val)
		}
		return true
	case hasHardwareFPU && reg >= 33 && reg <= 48:
		if ctx.fpActive != 0 {
			ctx.s16to31[reg-33] = val
		}
		return true
	case hasHardwareFPU && reg == 49:
		if ctx.fpActive != 0 {
			volatile.StoreUint32((*uint32)(unsafe.Pointer(frame+32+16*4)), val)
		}
		return true
	default:
		return false
	}
}

// prepareSingleStep arms a single step of core, which must be the calling
// core: DEMCR and the FPB are each core's own.
func prepareSingleStep(core uint32) {
	ctx := &gdbstub_ctx[core]
	pc, _ := readGDBReg(core, 15)
	pc &^= 1

	// Temporarily bypass an active breakpoint at the current PC for this single step.
	if swIdx := findSWBP(pc); swIdx >= 0 {
		_ = probeWrite16(uintptr(pc), swBPs[swIdx].origInsn)
		syncICacheAddr(pc)
		tempSWBypassIdx[core] = int8(swIdx)
	}
	if hwIdx := findHWBP(pc); hwIdx >= 0 {
		_ = probeWrite32(regFPBComp0+uintptr(hwIdx)*4, 0)
		dsb()
		isb()
		tempHWBypassIdx[core] = int8(hwIdx)
	}

	if !stepping[core] {
		savedUserBasePri[core] = ctx.basepri
		stepping[core] = true
	}
	// Mask app interrupts and SysTick/PendSV during single-step while keeping
	// USB (1*step) and DebugMonitor (2*step) unmasked.
	if ctx.basepri == 0 || uint8(ctx.basepri) > stepBasePri {
		ctx.basepri = uint32(stepBasePri)
	}
	mmioStore32(regDEMCR, mmioLoad32(regDEMCR)|demcrMonStep)
	dsb()
	isb()
}

// restoreAfterSingleStep undoes prepareSingleStep on core, the calling core.
func restoreAfterSingleStep(core uint32) {
	ctx := &gdbstub_ctx[core]
	mmioStore32(regDEMCR, mmioLoad32(regDEMCR)&^demcrMonStep)
	if stepping[core] {
		if ctx.basepri == uint32(stepBasePri) {
			ctx.basepri = savedUserBasePri[core]
		}
		stepping[core] = false
	}
	if tempSWBypassIdx[core] >= 0 {
		idx := int(tempSWBypassIdx[core])
		tempSWBypassIdx[core] = -1
		if idx < maxSWBreakpoints && swBPs[idx].active {
			_ = probeWrite16(uintptr(swBPs[idx].addr), bkptInsn)
			syncICacheAddr(swBPs[idx].addr)
		}
	}
	if tempHWBypassIdx[core] >= 0 {
		idx := int(tempHWBypassIdx[core])
		tempHWBypassIdx[core] = -1
		if idx < int(numFPBCode) && hwBPs[idx].active {
			if compVal, ok := encodeFPBComp(hwBPs[idx].addr); ok {
				_ = probeWrite32(regFPBComp0+uintptr(idx)*4, compVal)
			}
		}
	}
	dsb()
	isb()
}

func systemReset() {
	dsb()
	mmioStore32(regAIRCR, (0x5FA<<16)|(1<<2)) // VECTKEY | SYSRESETREQ
	dsb()
	for {
		wfi()
	}
}
