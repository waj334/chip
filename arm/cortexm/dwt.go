//go:build !armv6m

package cortexm

import (
	"unsafe"
	"volatile"

	"pkg.si-go.dev/chip/core/hal"
	"pkg.si-go.dev/chip/core/hal/cycles"
)

// Dwt is the Data Watchpoint and Trace unit's cycle counter (DWT_CYCCNT),
// which counts core clock cycles. ARMv6-M has none, and on ARMv7-M and
// ARMv8-M it is optional: Start reports whether the core has one.
type Dwt struct{}

// DWT is the core's DWT cycle counter.
var DWT Dwt

var _ cycles.Counter = Dwt{}

// Debug and DWT registers (ARMv7-M and ARMv8-M).
const (
	demcrAddr     = 0xE000EDFC
	dwtCtrlAddr   = 0xE0001000
	dwtCyccntAddr = 0xE0001004
	dwtLarAddr    = 0xE0001FB0 // CoreSight lock access; RAZ/WI where absent

	demcrTrcena     = 1 << 24
	dwtCtrlCycEna   = 1 << 0
	dwtCtrlNoCycCnt = 1 << 25
	coreSightUnlock = 0xC5ACCE55
)

func dwtReg(addr uintptr) *uint32 {
	return (*uint32)(unsafe.Pointer(addr))
}

// Start enables trace (DEMCR.TRCENA), which the DWT needs, and the cycle
// counter. A debug probe disconnecting can clear TRCENA and stop the count,
// so call it again before measuring if a probe may have been attached. It
// returns hal.ErrNotSupported if the core has no cycle counter.
func (Dwt) Start() error {
	volatile.StoreUint32(dwtReg(demcrAddr), volatile.LoadUint32(dwtReg(demcrAddr))|demcrTrcena)
	if volatile.LoadUint32(dwtReg(dwtCtrlAddr))&dwtCtrlNoCycCnt != 0 {
		return hal.ErrNotSupported
	}
	// The Cortex-M7 DWT ignores writes until its lock is open.
	volatile.StoreUint32(dwtReg(dwtLarAddr), coreSightUnlock)
	volatile.StoreUint32(dwtReg(dwtCtrlAddr), volatile.LoadUint32(dwtReg(dwtCtrlAddr))|dwtCtrlCycEna)
	return nil
}

// Cycles returns DWT_CYCCNT.
func (Dwt) Cycles() uint32 {
	return volatile.LoadUint32(dwtReg(dwtCyccntAddr))
}
