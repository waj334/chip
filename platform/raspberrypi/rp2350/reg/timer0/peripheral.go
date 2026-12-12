//go:build rp2350 || rp2350_riscv

package timer0

import (
	"unsafe"
	"volatile"
)

var (
	Timer0 = (*_timer0)(unsafe.Pointer(uintptr(0x400b0000)))
	Timer1 = (*_timer0)(unsafe.Pointer(uintptr(0x400b8000)))

	Instances = [2]*_timer0{
		Timer0,
		Timer1,
	}
)

type _timer0 struct {
	Timehw   RegisterTimehwType
	Timelw   RegisterTimelwType
	Timehr   RegisterTimehrType
	Timelr   RegisterTimelrType
	Alarm0   RegisterAlarm0Type
	Alarm1   RegisterAlarm1Type
	Alarm2   RegisterAlarm2Type
	Alarm3   RegisterAlarm3Type
	Armed    RegisterArmedType
	Timerawh RegisterTimerawhType
	Timerawl RegisterTimerawlType
	Dbgpause RegisterDbgpauseType
	Pause    RegisterPauseType
	Locked   RegisterLockedType
	Source   RegisterSourceType
	Intr     RegisterIntrType
	Inte     RegisterInteType
	Intf     RegisterIntfType
	Ints     RegisterIntsType
}

// RegisterTimehwType Write to bits 63:32 of time always write timelw before timehw
type RegisterTimehwType uint32

func (r *RegisterTimehwType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimehwType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimehwType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimehwType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimehwType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimehwFieldTimehwShift = 0
	RegisterTimehwFieldTimehwMask  = 0xffffffff
)

func (r *RegisterTimehwType) SetTimehw(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimehwFieldTimehwMask)|(uint32(value)<<RegisterTimehwFieldTimehwShift))
}

// RegisterTimelwType Write to bits 31:0 of time writes do not get copied to time until timehw is written
type RegisterTimelwType uint32

func (r *RegisterTimelwType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimelwType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimelwType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimelwType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimelwType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimelwFieldTimelwShift = 0
	RegisterTimelwFieldTimelwMask  = 0xffffffff
)

func (r *RegisterTimelwType) SetTimelw(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimelwFieldTimelwMask)|(uint32(value)<<RegisterTimelwFieldTimelwShift))
}

// RegisterTimehrType Read from bits 63:32 of time always read timelr before timehr
type RegisterTimehrType uint32

func (r *RegisterTimehrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimehrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimehrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimehrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimehrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimehrFieldTimehrShift = 0
	RegisterTimehrFieldTimehrMask  = 0xffffffff
)

func (r *RegisterTimehrType) GetTimehr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTimehrFieldTimehrMask) >> RegisterTimehrFieldTimehrShift)
}

// RegisterTimelrType Read from bits 31:0 of time
type RegisterTimelrType uint32

func (r *RegisterTimelrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimelrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimelrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimelrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimelrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimelrFieldTimelrShift = 0
	RegisterTimelrFieldTimelrMask  = 0xffffffff
)

func (r *RegisterTimelrType) GetTimelr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTimelrFieldTimelrMask) >> RegisterTimelrFieldTimelrShift)
}

// RegisterAlarm0Type Arm alarm 0, and configure the time it will fire. Once armed, the alarm fires when TIMER_ALARM0 == TIMELR. The alarm will disarm itself once it fires, and can be disarmed early using the ARMED status register.
type RegisterAlarm0Type uint32

func (r *RegisterAlarm0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAlarm0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAlarm0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAlarm0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAlarm0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAlarm0FieldAlarm0Shift = 0
	RegisterAlarm0FieldAlarm0Mask  = 0xffffffff
)

func (r *RegisterAlarm0Type) GetAlarm0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAlarm0FieldAlarm0Mask) >> RegisterAlarm0FieldAlarm0Shift)
}

func (r *RegisterAlarm0Type) SetAlarm0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAlarm0FieldAlarm0Mask)|(uint32(value)<<RegisterAlarm0FieldAlarm0Shift))
}

// RegisterAlarm1Type Arm alarm 1, and configure the time it will fire. Once armed, the alarm fires when TIMER_ALARM1 == TIMELR. The alarm will disarm itself once it fires, and can be disarmed early using the ARMED status register.
type RegisterAlarm1Type uint32

func (r *RegisterAlarm1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAlarm1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAlarm1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAlarm1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAlarm1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAlarm1FieldAlarm1Shift = 0
	RegisterAlarm1FieldAlarm1Mask  = 0xffffffff
)

func (r *RegisterAlarm1Type) GetAlarm1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAlarm1FieldAlarm1Mask) >> RegisterAlarm1FieldAlarm1Shift)
}

func (r *RegisterAlarm1Type) SetAlarm1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAlarm1FieldAlarm1Mask)|(uint32(value)<<RegisterAlarm1FieldAlarm1Shift))
}

// RegisterAlarm2Type Arm alarm 2, and configure the time it will fire. Once armed, the alarm fires when TIMER_ALARM2 == TIMELR. The alarm will disarm itself once it fires, and can be disarmed early using the ARMED status register.
type RegisterAlarm2Type uint32

func (r *RegisterAlarm2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAlarm2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAlarm2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAlarm2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAlarm2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAlarm2FieldAlarm2Shift = 0
	RegisterAlarm2FieldAlarm2Mask  = 0xffffffff
)

func (r *RegisterAlarm2Type) GetAlarm2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAlarm2FieldAlarm2Mask) >> RegisterAlarm2FieldAlarm2Shift)
}

func (r *RegisterAlarm2Type) SetAlarm2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAlarm2FieldAlarm2Mask)|(uint32(value)<<RegisterAlarm2FieldAlarm2Shift))
}

// RegisterAlarm3Type Arm alarm 3, and configure the time it will fire. Once armed, the alarm fires when TIMER_ALARM3 == TIMELR. The alarm will disarm itself once it fires, and can be disarmed early using the ARMED status register.
type RegisterAlarm3Type uint32

func (r *RegisterAlarm3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAlarm3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAlarm3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAlarm3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAlarm3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAlarm3FieldAlarm3Shift = 0
	RegisterAlarm3FieldAlarm3Mask  = 0xffffffff
)

func (r *RegisterAlarm3Type) GetAlarm3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAlarm3FieldAlarm3Mask) >> RegisterAlarm3FieldAlarm3Shift)
}

func (r *RegisterAlarm3Type) SetAlarm3(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAlarm3FieldAlarm3Mask)|(uint32(value)<<RegisterAlarm3FieldAlarm3Shift))
}

// RegisterArmedType Indicates the armed/disarmed status of each alarm. A write to the corresponding ALARMx register arms the alarm. Alarms automatically disarm upon firing, but writing ones here will disarm immediately without waiting to fire.
type RegisterArmedType uint32

func (r *RegisterArmedType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterArmedType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterArmedType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterArmedType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterArmedType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterArmedFieldArmedShift = 0
	RegisterArmedFieldArmedMask  = 0xf
)

func (r *RegisterArmedType) GetArmed() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterArmedFieldArmedMask) >> RegisterArmedFieldArmedShift)
}

// ClearArmed clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterArmedType) ClearArmed(bits uint8) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterArmedFieldArmedShift) & RegisterArmedFieldArmedMask))
}

// RegisterTimerawhType Raw read from bits 63:32 of time (no side effects)
type RegisterTimerawhType uint32

func (r *RegisterTimerawhType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimerawhType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimerawhType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimerawhType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimerawhType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimerawhFieldTimerawhShift = 0
	RegisterTimerawhFieldTimerawhMask  = 0xffffffff
)

func (r *RegisterTimerawhType) GetTimerawh() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTimerawhFieldTimerawhMask) >> RegisterTimerawhFieldTimerawhShift)
}

// RegisterTimerawlType Raw read from bits 31:0 of time (no side effects)
type RegisterTimerawlType uint32

func (r *RegisterTimerawlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimerawlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimerawlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimerawlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimerawlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimerawlFieldTimerawlShift = 0
	RegisterTimerawlFieldTimerawlMask  = 0xffffffff
)

func (r *RegisterTimerawlType) GetTimerawl() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTimerawlFieldTimerawlMask) >> RegisterTimerawlFieldTimerawlShift)
}

// RegisterDbgpauseType Set bits high to enable pause when the corresponding debug ports are active
type RegisterDbgpauseType uint32

func (r *RegisterDbgpauseType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDbgpauseType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDbgpauseType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDbgpauseType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDbgpauseType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDbgpauseFieldDbg0Shift = 1
	RegisterDbgpauseFieldDbg0Mask  = 0x2
)

// GetDbg0 Pause when processor 0 is in debug mode
func (r *RegisterDbgpauseType) GetDbg0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDbgpauseFieldDbg0Mask) != 0
}

// SetDbg0 Pause when processor 0 is in debug mode
func (r *RegisterDbgpauseType) SetDbg0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDbgpauseFieldDbg0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDbgpauseFieldDbg0Mask)
	}
}

const (
	RegisterDbgpauseFieldDbg1Shift = 2
	RegisterDbgpauseFieldDbg1Mask  = 0x4
)

// GetDbg1 Pause when processor 1 is in debug mode
func (r *RegisterDbgpauseType) GetDbg1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDbgpauseFieldDbg1Mask) != 0
}

// SetDbg1 Pause when processor 1 is in debug mode
func (r *RegisterDbgpauseType) SetDbg1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDbgpauseFieldDbg1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDbgpauseFieldDbg1Mask)
	}
}

// RegisterPauseType Set high to pause the timer
type RegisterPauseType uint32

func (r *RegisterPauseType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPauseType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPauseType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPauseType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPauseType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPauseFieldPauseShift = 0
	RegisterPauseFieldPauseMask  = 0x1
)

func (r *RegisterPauseType) GetPause() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPauseFieldPauseMask) != 0
}

func (r *RegisterPauseType) SetPause(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPauseFieldPauseMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPauseFieldPauseMask)
	}
}

// RegisterLockedType Set locked bit to disable write access to timer Once set, cannot be cleared (without a reset)
type RegisterLockedType uint32

func (r *RegisterLockedType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLockedType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLockedType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLockedType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLockedType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLockedFieldLockedShift = 0
	RegisterLockedFieldLockedMask  = 0x1
)

func (r *RegisterLockedType) GetLocked() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLockedFieldLockedMask) != 0
}

func (r *RegisterLockedType) SetLocked(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLockedFieldLockedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLockedFieldLockedMask)
	}
}

// RegisterSourceType Selects the source for the timer. Defaults to the normal tick configured in the ticks block (typically configured to 1 microsecond). Writing to 1 will ignore the tick and count clk_sys cycles instead.
type RegisterSourceType uint32

func (r *RegisterSourceType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSourceType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSourceType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSourceType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSourceType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSourceFieldClk_sysEnumType bool

const (
	RegisterSourceFieldClksysEnumTick    RegisterSourceFieldClk_sysEnumType = false
	RegisterSourceFieldClksysEnumClk_sys RegisterSourceFieldClk_sysEnumType = true

	RegisterSourceFieldClksysShift = 0
	RegisterSourceFieldClksysMask  = 0x1
)

func (r *RegisterSourceType) GetClksys() RegisterSourceFieldClk_sysEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSourceFieldClksysMask) != 0
}

func (r *RegisterSourceType) SetClksys(value RegisterSourceFieldClk_sysEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSourceFieldClksysMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSourceFieldClksysMask)
	}
}

// RegisterIntrType Raw Interrupts
type RegisterIntrType uint32

func (r *RegisterIntrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterIntrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntrFieldAlarm0Shift = 0
	RegisterIntrFieldAlarm0Mask  = 0x1
)

func (r *RegisterIntrType) GetAlarm0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldAlarm0Mask) != 0
}

// ClearAlarm0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrType) ClearAlarm0() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrFieldAlarm0Mask)
}

const (
	RegisterIntrFieldAlarm1Shift = 1
	RegisterIntrFieldAlarm1Mask  = 0x2
)

func (r *RegisterIntrType) GetAlarm1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldAlarm1Mask) != 0
}

// ClearAlarm1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrType) ClearAlarm1() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrFieldAlarm1Mask)
}

const (
	RegisterIntrFieldAlarm2Shift = 2
	RegisterIntrFieldAlarm2Mask  = 0x4
)

func (r *RegisterIntrType) GetAlarm2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldAlarm2Mask) != 0
}

// ClearAlarm2 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrType) ClearAlarm2() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrFieldAlarm2Mask)
}

const (
	RegisterIntrFieldAlarm3Shift = 3
	RegisterIntrFieldAlarm3Mask  = 0x8
)

func (r *RegisterIntrType) GetAlarm3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldAlarm3Mask) != 0
}

// ClearAlarm3 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrType) ClearAlarm3() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrFieldAlarm3Mask)
}

// RegisterInteType Interrupt Enable
type RegisterInteType uint32

func (r *RegisterInteType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInteType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInteType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInteType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInteType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInteFieldAlarm0Shift = 0
	RegisterInteFieldAlarm0Mask  = 0x1
)

func (r *RegisterInteType) GetAlarm0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInteFieldAlarm0Mask) != 0
}

func (r *RegisterInteType) SetAlarm0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInteFieldAlarm0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInteFieldAlarm0Mask)
	}
}

const (
	RegisterInteFieldAlarm1Shift = 1
	RegisterInteFieldAlarm1Mask  = 0x2
)

func (r *RegisterInteType) GetAlarm1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInteFieldAlarm1Mask) != 0
}

func (r *RegisterInteType) SetAlarm1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInteFieldAlarm1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInteFieldAlarm1Mask)
	}
}

const (
	RegisterInteFieldAlarm2Shift = 2
	RegisterInteFieldAlarm2Mask  = 0x4
)

func (r *RegisterInteType) GetAlarm2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInteFieldAlarm2Mask) != 0
}

func (r *RegisterInteType) SetAlarm2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInteFieldAlarm2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInteFieldAlarm2Mask)
	}
}

const (
	RegisterInteFieldAlarm3Shift = 3
	RegisterInteFieldAlarm3Mask  = 0x8
)

func (r *RegisterInteType) GetAlarm3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInteFieldAlarm3Mask) != 0
}

func (r *RegisterInteType) SetAlarm3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInteFieldAlarm3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInteFieldAlarm3Mask)
	}
}

// RegisterIntfType Interrupt Force
type RegisterIntfType uint32

func (r *RegisterIntfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntfFieldAlarm0Shift = 0
	RegisterIntfFieldAlarm0Mask  = 0x1
)

func (r *RegisterIntfType) GetAlarm0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntfFieldAlarm0Mask) != 0
}

func (r *RegisterIntfType) SetAlarm0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntfFieldAlarm0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntfFieldAlarm0Mask)
	}
}

const (
	RegisterIntfFieldAlarm1Shift = 1
	RegisterIntfFieldAlarm1Mask  = 0x2
)

func (r *RegisterIntfType) GetAlarm1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntfFieldAlarm1Mask) != 0
}

func (r *RegisterIntfType) SetAlarm1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntfFieldAlarm1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntfFieldAlarm1Mask)
	}
}

const (
	RegisterIntfFieldAlarm2Shift = 2
	RegisterIntfFieldAlarm2Mask  = 0x4
)

func (r *RegisterIntfType) GetAlarm2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntfFieldAlarm2Mask) != 0
}

func (r *RegisterIntfType) SetAlarm2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntfFieldAlarm2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntfFieldAlarm2Mask)
	}
}

const (
	RegisterIntfFieldAlarm3Shift = 3
	RegisterIntfFieldAlarm3Mask  = 0x8
)

func (r *RegisterIntfType) GetAlarm3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntfFieldAlarm3Mask) != 0
}

func (r *RegisterIntfType) SetAlarm3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntfFieldAlarm3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntfFieldAlarm3Mask)
	}
}

// RegisterIntsType Interrupt status after masking & forcing
type RegisterIntsType uint32

func (r *RegisterIntsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntsFieldAlarm0Shift = 0
	RegisterIntsFieldAlarm0Mask  = 0x1
)

func (r *RegisterIntsType) GetAlarm0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsFieldAlarm0Mask) != 0
}

const (
	RegisterIntsFieldAlarm1Shift = 1
	RegisterIntsFieldAlarm1Mask  = 0x2
)

func (r *RegisterIntsType) GetAlarm1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsFieldAlarm1Mask) != 0
}

const (
	RegisterIntsFieldAlarm2Shift = 2
	RegisterIntsFieldAlarm2Mask  = 0x4
)

func (r *RegisterIntsType) GetAlarm2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsFieldAlarm2Mask) != 0
}

const (
	RegisterIntsFieldAlarm3Shift = 3
	RegisterIntsFieldAlarm3Mask  = 0x8
)

func (r *RegisterIntsType) GetAlarm3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsFieldAlarm3Mask) != 0
}
