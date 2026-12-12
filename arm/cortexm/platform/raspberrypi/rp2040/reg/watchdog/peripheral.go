//go:build arm && cortexm && cortexm0 && cortexm0plus && armv6m && thumb && rp2040

package watchdog

import (
	"unsafe"
	"volatile"
)

var (
	Watchdog = (*_watchdog)(unsafe.Pointer(uintptr(0x40058000)))
)

type _watchdog struct {
	Ctrl     RegisterCtrlType
	Load     RegisterLoadType
	Reason   RegisterReasonType
	Scratch0 RegisterScratch0Type
	Scratch1 RegisterScratch1Type
	Scratch2 RegisterScratch2Type
	Scratch3 RegisterScratch3Type
	Scratch4 RegisterScratch4Type
	Scratch5 RegisterScratch5Type
	Scratch6 RegisterScratch6Type
	Scratch7 RegisterScratch7Type
	Tick     RegisterTickType
}

// RegisterCtrlType Watchdog control The rst_wdsel register determines which subsystems are reset when the watchdog is triggered. The watchdog can be triggered in software.
type RegisterCtrlType uint32

func (r *RegisterCtrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCtrlType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x47000000)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCtrlType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x47000000)&^mask)
}

func (r *RegisterCtrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtrlFieldTimeShift = 0
	RegisterCtrlFieldTimeMask  = 0xffffff
)

// GetTime Indicates the number of ticks / 2 (see errata RP2040-E1) before a watchdog reset will be triggered
func (r *RegisterCtrlType) GetTime() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldTimeMask) >> RegisterCtrlFieldTimeShift)
}

const (
	RegisterCtrlFieldPausejtagShift = 24
	RegisterCtrlFieldPausejtagMask  = 0x1000000
)

// GetPausejtag Pause the watchdog timer when JTAG is accessing the bus fabric
func (r *RegisterCtrlType) GetPausejtag() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldPausejtagMask) != 0
}

// SetPausejtag Pause the watchdog timer when JTAG is accessing the bus fabric
func (r *RegisterCtrlType) SetPausejtag(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x46000000)|RegisterCtrlFieldPausejtagMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x46000000)&^RegisterCtrlFieldPausejtagMask)
	}
}

const (
	RegisterCtrlFieldPausedbg0Shift = 25
	RegisterCtrlFieldPausedbg0Mask  = 0x2000000
)

// GetPausedbg0 Pause the watchdog timer when processor 0 is in debug mode
func (r *RegisterCtrlType) GetPausedbg0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldPausedbg0Mask) != 0
}

// SetPausedbg0 Pause the watchdog timer when processor 0 is in debug mode
func (r *RegisterCtrlType) SetPausedbg0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x45000000)|RegisterCtrlFieldPausedbg0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x45000000)&^RegisterCtrlFieldPausedbg0Mask)
	}
}

const (
	RegisterCtrlFieldPausedbg1Shift = 26
	RegisterCtrlFieldPausedbg1Mask  = 0x4000000
)

// GetPausedbg1 Pause the watchdog timer when processor 1 is in debug mode
func (r *RegisterCtrlType) GetPausedbg1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldPausedbg1Mask) != 0
}

// SetPausedbg1 Pause the watchdog timer when processor 1 is in debug mode
func (r *RegisterCtrlType) SetPausedbg1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x43000000)|RegisterCtrlFieldPausedbg1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x43000000)&^RegisterCtrlFieldPausedbg1Mask)
	}
}

const (
	RegisterCtrlFieldEnableShift = 30
	RegisterCtrlFieldEnableMask  = 0x40000000
)

// GetEnable When not enabled the watchdog timer is paused
func (r *RegisterCtrlType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldEnableMask) != 0
}

// SetEnable When not enabled the watchdog timer is paused
func (r *RegisterCtrlType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7000000)|RegisterCtrlFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7000000)&^RegisterCtrlFieldEnableMask)
	}
}

const (
	RegisterCtrlFieldTriggerShift = 31
	RegisterCtrlFieldTriggerMask  = 0x80000000
)

// GetTrigger Trigger a watchdog reset
func (r *RegisterCtrlType) GetTrigger() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldTriggerMask) != 0
}

// SetTrigger Trigger a watchdog reset
//
// SetTrigger sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrlType) SetTrigger() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x47000000)|RegisterCtrlFieldTriggerMask)
}

// RegisterLoadType Load the watchdog timer. The maximum setting is 0xffffff which corresponds to 0xffffff / 2 ticks before triggering a watchdog reset (see errata RP2040-E1).
type RegisterLoadType uint32

func (r *RegisterLoadType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLoadType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLoadType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLoadType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLoadType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLoadFieldLoadShift = 0
	RegisterLoadFieldLoadMask  = 0xffffff
)

func (r *RegisterLoadType) SetLoad(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLoadFieldLoadMask)|(uint32(value)<<RegisterLoadFieldLoadShift))
}

// RegisterReasonType Logs the reason for the last reset. Both bits are zero for the case of a hardware reset.
type RegisterReasonType uint32

func (r *RegisterReasonType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterReasonType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterReasonType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterReasonType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterReasonType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterReasonFieldTimerShift = 0
	RegisterReasonFieldTimerMask  = 0x1
)

func (r *RegisterReasonType) GetTimer() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReasonFieldTimerMask) != 0
}

const (
	RegisterReasonFieldForceShift = 1
	RegisterReasonFieldForceMask  = 0x2
)

func (r *RegisterReasonType) GetForce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReasonFieldForceMask) != 0
}

// RegisterScratch0Type Scratch register. Information persists through soft reset of the chip.
type RegisterScratch0Type uint32

func (r *RegisterScratch0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterScratch0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterScratch0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterScratch0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterScratch0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterScratch0FieldScratch0Shift = 0
	RegisterScratch0FieldScratch0Mask  = 0xffffffff
)

func (r *RegisterScratch0Type) GetScratch0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterScratch0FieldScratch0Mask) >> RegisterScratch0FieldScratch0Shift)
}

func (r *RegisterScratch0Type) SetScratch0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScratch0FieldScratch0Mask)|(uint32(value)<<RegisterScratch0FieldScratch0Shift))
}

// RegisterScratch1Type Scratch register. Information persists through soft reset of the chip.
type RegisterScratch1Type uint32

func (r *RegisterScratch1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterScratch1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterScratch1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterScratch1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterScratch1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterScratch1FieldScratch1Shift = 0
	RegisterScratch1FieldScratch1Mask  = 0xffffffff
)

func (r *RegisterScratch1Type) GetScratch1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterScratch1FieldScratch1Mask) >> RegisterScratch1FieldScratch1Shift)
}

func (r *RegisterScratch1Type) SetScratch1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScratch1FieldScratch1Mask)|(uint32(value)<<RegisterScratch1FieldScratch1Shift))
}

// RegisterScratch2Type Scratch register. Information persists through soft reset of the chip.
type RegisterScratch2Type uint32

func (r *RegisterScratch2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterScratch2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterScratch2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterScratch2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterScratch2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterScratch2FieldScratch2Shift = 0
	RegisterScratch2FieldScratch2Mask  = 0xffffffff
)

func (r *RegisterScratch2Type) GetScratch2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterScratch2FieldScratch2Mask) >> RegisterScratch2FieldScratch2Shift)
}

func (r *RegisterScratch2Type) SetScratch2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScratch2FieldScratch2Mask)|(uint32(value)<<RegisterScratch2FieldScratch2Shift))
}

// RegisterScratch3Type Scratch register. Information persists through soft reset of the chip.
type RegisterScratch3Type uint32

func (r *RegisterScratch3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterScratch3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterScratch3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterScratch3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterScratch3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterScratch3FieldScratch3Shift = 0
	RegisterScratch3FieldScratch3Mask  = 0xffffffff
)

func (r *RegisterScratch3Type) GetScratch3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterScratch3FieldScratch3Mask) >> RegisterScratch3FieldScratch3Shift)
}

func (r *RegisterScratch3Type) SetScratch3(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScratch3FieldScratch3Mask)|(uint32(value)<<RegisterScratch3FieldScratch3Shift))
}

// RegisterScratch4Type Scratch register. Information persists through soft reset of the chip.
type RegisterScratch4Type uint32

func (r *RegisterScratch4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterScratch4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterScratch4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterScratch4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterScratch4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterScratch4FieldScratch4Shift = 0
	RegisterScratch4FieldScratch4Mask  = 0xffffffff
)

func (r *RegisterScratch4Type) GetScratch4() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterScratch4FieldScratch4Mask) >> RegisterScratch4FieldScratch4Shift)
}

func (r *RegisterScratch4Type) SetScratch4(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScratch4FieldScratch4Mask)|(uint32(value)<<RegisterScratch4FieldScratch4Shift))
}

// RegisterScratch5Type Scratch register. Information persists through soft reset of the chip.
type RegisterScratch5Type uint32

func (r *RegisterScratch5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterScratch5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterScratch5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterScratch5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterScratch5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterScratch5FieldScratch5Shift = 0
	RegisterScratch5FieldScratch5Mask  = 0xffffffff
)

func (r *RegisterScratch5Type) GetScratch5() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterScratch5FieldScratch5Mask) >> RegisterScratch5FieldScratch5Shift)
}

func (r *RegisterScratch5Type) SetScratch5(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScratch5FieldScratch5Mask)|(uint32(value)<<RegisterScratch5FieldScratch5Shift))
}

// RegisterScratch6Type Scratch register. Information persists through soft reset of the chip.
type RegisterScratch6Type uint32

func (r *RegisterScratch6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterScratch6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterScratch6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterScratch6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterScratch6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterScratch6FieldScratch6Shift = 0
	RegisterScratch6FieldScratch6Mask  = 0xffffffff
)

func (r *RegisterScratch6Type) GetScratch6() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterScratch6FieldScratch6Mask) >> RegisterScratch6FieldScratch6Shift)
}

func (r *RegisterScratch6Type) SetScratch6(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScratch6FieldScratch6Mask)|(uint32(value)<<RegisterScratch6FieldScratch6Shift))
}

// RegisterScratch7Type Scratch register. Information persists through soft reset of the chip.
type RegisterScratch7Type uint32

func (r *RegisterScratch7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterScratch7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterScratch7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterScratch7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterScratch7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterScratch7FieldScratch7Shift = 0
	RegisterScratch7FieldScratch7Mask  = 0xffffffff
)

func (r *RegisterScratch7Type) GetScratch7() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterScratch7FieldScratch7Mask) >> RegisterScratch7FieldScratch7Shift)
}

func (r *RegisterScratch7Type) SetScratch7(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScratch7FieldScratch7Mask)|(uint32(value)<<RegisterScratch7FieldScratch7Shift))
}

// RegisterTickType Controls the tick generator
type RegisterTickType uint32

func (r *RegisterTickType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTickType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTickType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTickType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTickType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTickFieldCyclesShift = 0
	RegisterTickFieldCyclesMask  = 0x1ff
)

// GetCycles Total number of clk_tick cycles before the next tick.
func (r *RegisterTickType) GetCycles() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTickFieldCyclesMask) >> RegisterTickFieldCyclesShift)
}

// SetCycles Total number of clk_tick cycles before the next tick.
func (r *RegisterTickType) SetCycles(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTickFieldCyclesMask)|(uint32(value)<<RegisterTickFieldCyclesShift))
}

const (
	RegisterTickFieldEnableShift = 9
	RegisterTickFieldEnableMask  = 0x200
)

// GetEnable start / stop tick generation
func (r *RegisterTickType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTickFieldEnableMask) != 0
}

// SetEnable start / stop tick generation
func (r *RegisterTickType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTickFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTickFieldEnableMask)
	}
}

const (
	RegisterTickFieldRunningShift = 10
	RegisterTickFieldRunningMask  = 0x400
)

// GetRunning Is the tick generator running?
func (r *RegisterTickType) GetRunning() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTickFieldRunningMask) != 0
}

const (
	RegisterTickFieldCountShift = 11
	RegisterTickFieldCountMask  = 0xff800
)

// GetCount Count down timer: the remaining number clk_tick cycles before the next tick is generated.
func (r *RegisterTickType) GetCount() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTickFieldCountMask) >> RegisterTickFieldCountShift)
}
