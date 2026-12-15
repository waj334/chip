//go:build esp32s3

package esp32s3

import (
	"sync/atomic"
	"unsafe"
	"volatile"

	"pkg.si-go.dev/chip/xtensa/lx"
)

// deviceInterrupt is the core-0 line (level 1, level-triggered) every
// enabled interrupt-matrix source is routed to. HAL interrupt handlers
// therefore all run on core 0, one at a time.
const deviceInterrupt = 3

// unroutedInterrupt is where a disconnected source points: line 6 is
// CCOMPARE0's internal line, which ignores the matrix (ESP-IDF does the
// same).
const unroutedInterrupt = 6

const (
	intmatrixCore0 = 0x600C_2000
	// numSources is the number of interrupt-matrix sources.
	numSources = 99
	// intStatusOffset is PRO_INTR_STATUS_0's offset: four words of
	// pending-source bits follow the map registers.
	intStatusOffset = 0x18C
)

func reg32(addr uintptr) *uint32 {
	return (*uint32)(unsafe.Pointer(addr))
}

func mapSource(source uint32, line uint32) {
	volatile.StoreUint32(reg32(intmatrixCore0+uintptr(source)*4), line)
}

// enabledSources holds the sources routed to deviceInterrupt.
var enabledSources [4]uint32

// regLock guards read-modify-write sequences on registers both cores and
// interrupt handlers share. It holds the owning core's ID plus one; the
// owner may take it again (regLockDepth counts).
var (
	regLock      uint32
	regLockDepth [2]uint32
)

// Lock masks interrupts on the calling core and takes the lock shared by
// both cores, for read-modify-write sequences on shared registers and
// driver state an interrupt handler touches. On the ESP32-S3 masking
// interrupts alone does not exclude the other core. Locks nest; keep
// critical sections short. Pass the result to Unlock.
func Lock() uint32 {
	state := lx.DisableInterrupts()
	me := lx.CoreID() + 1
	if atomic.LoadUint32(&regLock) == me {
		regLockDepth[me-1]++
		return state
	}
	for !atomic.CompareAndSwapUint32(&regLock, 0, me) {
	}
	regLockDepth[me-1] = 1
	return state
}

// Unlock releases Lock and restores the interrupt state it returned.
func Unlock(state uint32) {
	me := lx.CoreID()
	regLockDepth[me]--
	if regLockDepth[me] == 0 {
		atomic.StoreUint32(&regLock, 0)
	}
	lx.EnableInterrupts(state)
}

type intmatrix struct{}

// Enable routes source i to core 0's device line.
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
// left routed to core 0, except the cross-core interrupts the runtime owns
// and sources a package init already enabled, and enables the device line.
// Core 0 runs it before startIPI.
func startDeviceInterrupts() {
	for s := uint32(0); s < numSources; s++ {
		if s == uint32(IrqFromCpuIntr0) || s == uint32(IrqFromCpuIntr1) {
			continue
		}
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
	for w := uintptr(0); w < 4; w++ {
		bits := volatile.LoadUint32(reg32(intmatrixCore0+intStatusOffset+w*4)) & enabledSources[w]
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
