//go:build arm && cortexm && cortexm33 && armv8m_main && thumb && rp2350

package eppb

import (
	"unsafe"
	"volatile"
)

var (
	Eppb = (*_eppb)(unsafe.Pointer(uintptr(0xe0080000)))
)

type _eppb struct {
	Nmimask0  RegisterNmimask0Type
	Nmimask1  RegisterNmimask1Type
	Sleepctrl RegisterSleepctrlType
}

// RegisterNmimask0Type NMI mask for IRQs 0 through 31. This register is core-local, and is reset by a processor warm reset.
type RegisterNmimask0Type uint32

func (r *RegisterNmimask0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNmimask0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNmimask0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNmimask0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNmimask0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNmimask0FieldNmimask0Shift = 0
	RegisterNmimask0FieldNmimask0Mask  = 0xffffffff
)

func (r *RegisterNmimask0Type) GetNmimask0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterNmimask0FieldNmimask0Mask) >> RegisterNmimask0FieldNmimask0Shift)
}

func (r *RegisterNmimask0Type) SetNmimask0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNmimask0FieldNmimask0Mask)|(uint32(value)<<RegisterNmimask0FieldNmimask0Shift))
}

// RegisterNmimask1Type NMI mask for IRQs 32 though 51. This register is core-local, and is reset by a processor warm reset.
type RegisterNmimask1Type uint32

func (r *RegisterNmimask1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNmimask1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNmimask1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNmimask1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNmimask1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNmimask1FieldNmimask1Shift = 0
	RegisterNmimask1FieldNmimask1Mask  = 0xfffff
)

func (r *RegisterNmimask1Type) GetNmimask1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterNmimask1FieldNmimask1Mask) >> RegisterNmimask1FieldNmimask1Shift)
}

func (r *RegisterNmimask1Type) SetNmimask1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNmimask1FieldNmimask1Mask)|(uint32(value)<<RegisterNmimask1FieldNmimask1Shift))
}

// RegisterSleepctrlType Nonstandard sleep control register
type RegisterSleepctrlType uint32

func (r *RegisterSleepctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSleepctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSleepctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSleepctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSleepctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSleepctrlFieldLightsleepShift = 0
	RegisterSleepctrlFieldLightsleepMask  = 0x1
)

// GetLightsleep By default, any processor sleep will deassert the system-level clock request. Reenabling the clocks incurs 5 cycles of additional latency on wakeup. Setting LIGHT_SLEEP to 1 keeps the clock request asserted during a normal sleep (Arm SCR.SLEEPDEEP = 0), for faster wakeup. Processor deep sleep (Arm SCR.SLEEPDEEP = 1) is not affected, and will always deassert the system-level clock request.
func (r *RegisterSleepctrlType) GetLightsleep() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepctrlFieldLightsleepMask) != 0
}

// SetLightsleep By default, any processor sleep will deassert the system-level clock request. Reenabling the clocks incurs 5 cycles of additional latency on wakeup. Setting LIGHT_SLEEP to 1 keeps the clock request asserted during a normal sleep (Arm SCR.SLEEPDEEP = 0), for faster wakeup. Processor deep sleep (Arm SCR.SLEEPDEEP = 1) is not affected, and will always deassert the system-level clock request.
func (r *RegisterSleepctrlType) SetLightsleep(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepctrlFieldLightsleepMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepctrlFieldLightsleepMask)
	}
}

const (
	RegisterSleepctrlFieldWicenreqShift = 1
	RegisterSleepctrlFieldWicenreqMask  = 0x2
)

// GetWicenreq Request that the next processor deep sleep is a WIC sleep. After setting this bit, before sleeping, poll WICENACK to ensure the processor interrupt controller has acknowledged the change.
func (r *RegisterSleepctrlType) GetWicenreq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepctrlFieldWicenreqMask) != 0
}

// SetWicenreq Request that the next processor deep sleep is a WIC sleep. After setting this bit, before sleeping, poll WICENACK to ensure the processor interrupt controller has acknowledged the change.
func (r *RegisterSleepctrlType) SetWicenreq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepctrlFieldWicenreqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepctrlFieldWicenreqMask)
	}
}

const (
	RegisterSleepctrlFieldWicenackShift = 2
	RegisterSleepctrlFieldWicenackMask  = 0x4
)

// GetWicenack Status signal from the processor's interrupt controller. Changes to WICENREQ are eventually reflected in WICENACK.
func (r *RegisterSleepctrlType) GetWicenack() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepctrlFieldWicenackMask) != 0
}
