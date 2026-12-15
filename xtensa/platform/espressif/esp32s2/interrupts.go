//go:build esp32s2

package esp32s2

import (
	"unsafe"
	"volatile"

	"pkg.si-go.dev/chip/xtensa/lx"
)

// deviceInterrupt is the CPU line (level 1, level-triggered) every enabled
// interrupt-matrix source is routed to. HAL interrupt handlers therefore
// run one at a time.
const deviceInterrupt = 3

// unroutedInterrupt is where a disconnected source points: line 6 is
// CCOMPARE0's internal line, which ignores the matrix (ESP-IDF does the
// same).
const unroutedInterrupt = 6

const (
	intmatrixBase = 0x3F4C_2000

	// numSources is the number of interrupt-matrix sources.
	numSources = 95

	// intStatusOffset is PRO_INTR_STATUS_0's offset: three words of
	// pending-source bits follow the map registers.
	intStatusOffset = 0x17C
)

func reg32(addr uintptr) *uint32 {
	return (*uint32)(unsafe.Pointer(addr))
}

func mapSource(source uint32, line uint32) {
	volatile.StoreUint32(reg32(intmatrixBase+uintptr(source)*4), line)
}

// enabledSources holds the sources routed to deviceInterrupt.
var enabledSources [3]uint32

// Lock masks interrupts, for read-modify-write sequences on shared
// registers and driver state an interrupt handler touches. The ESP32-S2
// has one core, so that is all exclusion needs. Locks nest; keep critical
// sections short. Pass the result to Unlock.
func Lock() uint32 {
	return lx.DisableInterrupts()
}

// Unlock restores the interrupt state Lock returned.
func Unlock(state uint32) {
	lx.EnableInterrupts(state)
}

type intmatrix struct{}

// Enable routes source i to the device line.
func (intmatrix) Enable(i lx.Interrupt) {
	if i < 0 || i >= numSources {
		return
	}
	state := Lock()
	enabledSources[i/32] |= 1 << (i % 32)
	mapSource(uint32(i), deviceInterrupt)
	Unlock(state)
}

// Disable disconnects source i.
func (intmatrix) Disable(i lx.Interrupt) {
	if i < 0 || i >= numSources {
		return
	}
	state := Lock()
	mapSource(uint32(i), unroutedInterrupt)
	enabledSources[i/32] &^= 1 << (i % 32)
	Unlock(state)
}

// SetPriority is a no-op: priorities belong to CPU lines, and every source
// shares one.
func (intmatrix) SetPriority(lx.Interrupt, uint8) {}

// startDeviceInterrupts disconnects every source the ROM or the bootloader
// left routed (preserving sources a package init already enabled) and
// enables the device line.
func startDeviceInterrupts() {
	for s := uint32(0); s < numSources; s++ {
		if enabledSources[s/32]&(1<<(s%32)) != 0 {
			mapSource(s, deviceInterrupt)
			continue
		}
		mapSource(s, unroutedInterrupt)
	}
	lx.EnableCoreInterrupts(1 << deviceInterrupt)
}

// dispatchDeviceInterrupts runs the handler of every enabled source that is
// pending. Sources are level-triggered: each handler must clear its
// peripheral's interrupt, or it runs again.
func dispatchDeviceInterrupts() {
	for w := uintptr(0); w < 3; w++ {
		bits := volatile.LoadUint32(reg32(intmatrixBase+intStatusOffset+w*4)) & enabledSources[w]
		for bits != 0 {
			b := uint32(0)
			for bits&(1<<b) == 0 {
				b++
			}
			bits &^= 1 << b
			dispatchInterrupt(uint32(w)*32 + b)
		}
	}
}

//sigo:extern lx_dispatch_interrupt
func dispatchInterrupt(source uint32)
