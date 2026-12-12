//go:build rp2350 || rp2350_riscv

package busctrl

import (
	"unsafe"
	"volatile"
)

var (
	Busctrl = (*_busctrl)(unsafe.Pointer(uintptr(0x40068000)))
)

type _busctrl struct {
	Buspriority    RegisterBuspriorityType
	Buspriorityack RegisterBuspriorityackType
	Perfctren      RegisterPerfctrenType
	Perfctr0       RegisterPerfctr0Type
	Perfsel0       RegisterPerfsel0Type
	Perfctr1       RegisterPerfctr1Type
	Perfsel1       RegisterPerfsel1Type
	Perfctr2       RegisterPerfctr2Type
	Perfsel2       RegisterPerfsel2Type
	Perfctr3       RegisterPerfctr3Type
	Perfsel3       RegisterPerfsel3Type
}

// RegisterBuspriorityType Set the priority of each master for bus arbitration.
type RegisterBuspriorityType uint32

func (r *RegisterBuspriorityType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBuspriorityType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBuspriorityType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBuspriorityType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBuspriorityType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBuspriorityFieldProc0Shift = 0
	RegisterBuspriorityFieldProc0Mask  = 0x1
)

// GetProc0 0 - low priority, 1 - high priority
func (r *RegisterBuspriorityType) GetProc0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuspriorityFieldProc0Mask) != 0
}

// SetProc0 0 - low priority, 1 - high priority
func (r *RegisterBuspriorityType) SetProc0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBuspriorityFieldProc0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBuspriorityFieldProc0Mask)
	}
}

const (
	RegisterBuspriorityFieldProc1Shift = 4
	RegisterBuspriorityFieldProc1Mask  = 0x10
)

// GetProc1 0 - low priority, 1 - high priority
func (r *RegisterBuspriorityType) GetProc1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuspriorityFieldProc1Mask) != 0
}

// SetProc1 0 - low priority, 1 - high priority
func (r *RegisterBuspriorityType) SetProc1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBuspriorityFieldProc1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBuspriorityFieldProc1Mask)
	}
}

const (
	RegisterBuspriorityFieldDmarShift = 8
	RegisterBuspriorityFieldDmarMask  = 0x100
)

// GetDmar 0 - low priority, 1 - high priority
func (r *RegisterBuspriorityType) GetDmar() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuspriorityFieldDmarMask) != 0
}

// SetDmar 0 - low priority, 1 - high priority
func (r *RegisterBuspriorityType) SetDmar(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBuspriorityFieldDmarMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBuspriorityFieldDmarMask)
	}
}

const (
	RegisterBuspriorityFieldDmawShift = 12
	RegisterBuspriorityFieldDmawMask  = 0x1000
)

// GetDmaw 0 - low priority, 1 - high priority
func (r *RegisterBuspriorityType) GetDmaw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuspriorityFieldDmawMask) != 0
}

// SetDmaw 0 - low priority, 1 - high priority
func (r *RegisterBuspriorityType) SetDmaw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBuspriorityFieldDmawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBuspriorityFieldDmawMask)
	}
}

// RegisterBuspriorityackType Bus priority acknowledge
type RegisterBuspriorityackType uint32

func (r *RegisterBuspriorityackType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBuspriorityackType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBuspriorityackType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBuspriorityackType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBuspriorityackType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBuspriorityackFieldBuspriorityackShift = 0
	RegisterBuspriorityackFieldBuspriorityackMask  = 0x1
)

// GetBuspriorityack Goes to 1 once all arbiters have registered the new global priority levels. Arbiters update their local priority when servicing a new nonsequential access. In normal circumstances this will happen almost immediately.
func (r *RegisterBuspriorityackType) GetBuspriorityack() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuspriorityackFieldBuspriorityackMask) != 0
}

// RegisterPerfctrenType Enable the performance counters. If 0, the performance counters do not increment. This can be used to precisely start/stop event sampling around the profiled section of code. The performance counters are initially disabled, to save energy.
type RegisterPerfctrenType uint32

func (r *RegisterPerfctrenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPerfctrenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPerfctrenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPerfctrenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPerfctrenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPerfctrenFieldPerfctrenShift = 0
	RegisterPerfctrenFieldPerfctrenMask  = 0x1
)

func (r *RegisterPerfctrenType) GetPerfctren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPerfctrenFieldPerfctrenMask) != 0
}

func (r *RegisterPerfctrenType) SetPerfctren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPerfctrenFieldPerfctrenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPerfctrenFieldPerfctrenMask)
	}
}

// RegisterPerfctr0Type Bus fabric performance counter 0
type RegisterPerfctr0Type uint32

func (r *RegisterPerfctr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPerfctr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterPerfctr0Type) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterPerfctr0Type) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterPerfctr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPerfctr0FieldPerfctr0Shift = 0
	RegisterPerfctr0FieldPerfctr0Mask  = 0xffffff
)

// GetPerfctr0 Busfabric saturating performance counter 0 Count some event signal from the busfabric arbiters, if PERFCTR_EN is set. Write any value to clear. Select an event to count using PERFSEL0
func (r *RegisterPerfctr0Type) GetPerfctr0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPerfctr0FieldPerfctr0Mask) >> RegisterPerfctr0FieldPerfctr0Shift)
}

// ClearPerfctr0 Busfabric saturating performance counter 0 Count some event signal from the busfabric arbiters, if PERFCTR_EN is set. Write any value to clear. Select an event to count using PERFSEL0
//
// ClearPerfctr0 clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterPerfctr0Type) ClearPerfctr0(bits uint32) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterPerfctr0FieldPerfctr0Shift) & RegisterPerfctr0FieldPerfctr0Mask))
}

// RegisterPerfsel0Type Bus fabric performance event select for PERFCTR0
type RegisterPerfsel0Type uint32

func (r *RegisterPerfsel0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPerfsel0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPerfsel0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPerfsel0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPerfsel0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPerfsel0FieldPerfsel0EnumType uint8

const (
	RegisterPerfsel0FieldPerfsel0EnumSio_proc1_stall_upstream   RegisterPerfsel0FieldPerfsel0EnumType = 0x0
	RegisterPerfsel0FieldPerfsel0EnumSio_proc1_stall_downstream RegisterPerfsel0FieldPerfsel0EnumType = 0x1
	RegisterPerfsel0FieldPerfsel0EnumSio_proc1_access_contested RegisterPerfsel0FieldPerfsel0EnumType = 0x2
	RegisterPerfsel0FieldPerfsel0EnumSio_proc1_access           RegisterPerfsel0FieldPerfsel0EnumType = 0x3
	RegisterPerfsel0FieldPerfsel0EnumSio_proc0_stall_upstream   RegisterPerfsel0FieldPerfsel0EnumType = 0x4
	RegisterPerfsel0FieldPerfsel0EnumSio_proc0_stall_downstream RegisterPerfsel0FieldPerfsel0EnumType = 0x5
	RegisterPerfsel0FieldPerfsel0EnumSio_proc0_access_contested RegisterPerfsel0FieldPerfsel0EnumType = 0x6
	RegisterPerfsel0FieldPerfsel0EnumSio_proc0_access           RegisterPerfsel0FieldPerfsel0EnumType = 0x7
	RegisterPerfsel0FieldPerfsel0EnumApb_stall_upstream         RegisterPerfsel0FieldPerfsel0EnumType = 0x8
	RegisterPerfsel0FieldPerfsel0EnumApb_stall_downstream       RegisterPerfsel0FieldPerfsel0EnumType = 0x9
	RegisterPerfsel0FieldPerfsel0EnumApb_access_contested       RegisterPerfsel0FieldPerfsel0EnumType = 0xa
	RegisterPerfsel0FieldPerfsel0EnumApb_access                 RegisterPerfsel0FieldPerfsel0EnumType = 0xb
	RegisterPerfsel0FieldPerfsel0EnumFastperi_stall_upstream    RegisterPerfsel0FieldPerfsel0EnumType = 0xc
	RegisterPerfsel0FieldPerfsel0EnumFastperi_stall_downstream  RegisterPerfsel0FieldPerfsel0EnumType = 0xd
	RegisterPerfsel0FieldPerfsel0EnumFastperi_access_contested  RegisterPerfsel0FieldPerfsel0EnumType = 0xe
	RegisterPerfsel0FieldPerfsel0EnumFastperi_access            RegisterPerfsel0FieldPerfsel0EnumType = 0xf
	RegisterPerfsel0FieldPerfsel0EnumSram9_stall_upstream       RegisterPerfsel0FieldPerfsel0EnumType = 0x10
	RegisterPerfsel0FieldPerfsel0EnumSram9_stall_downstream     RegisterPerfsel0FieldPerfsel0EnumType = 0x11
	RegisterPerfsel0FieldPerfsel0EnumSram9_access_contested     RegisterPerfsel0FieldPerfsel0EnumType = 0x12
	RegisterPerfsel0FieldPerfsel0EnumSram9_access               RegisterPerfsel0FieldPerfsel0EnumType = 0x13
	RegisterPerfsel0FieldPerfsel0EnumSram8_stall_upstream       RegisterPerfsel0FieldPerfsel0EnumType = 0x14
	RegisterPerfsel0FieldPerfsel0EnumSram8_stall_downstream     RegisterPerfsel0FieldPerfsel0EnumType = 0x15
	RegisterPerfsel0FieldPerfsel0EnumSram8_access_contested     RegisterPerfsel0FieldPerfsel0EnumType = 0x16
	RegisterPerfsel0FieldPerfsel0EnumSram8_access               RegisterPerfsel0FieldPerfsel0EnumType = 0x17
	RegisterPerfsel0FieldPerfsel0EnumSram7_stall_upstream       RegisterPerfsel0FieldPerfsel0EnumType = 0x18
	RegisterPerfsel0FieldPerfsel0EnumSram7_stall_downstream     RegisterPerfsel0FieldPerfsel0EnumType = 0x19
	RegisterPerfsel0FieldPerfsel0EnumSram7_access_contested     RegisterPerfsel0FieldPerfsel0EnumType = 0x1a
	RegisterPerfsel0FieldPerfsel0EnumSram7_access               RegisterPerfsel0FieldPerfsel0EnumType = 0x1b
	RegisterPerfsel0FieldPerfsel0EnumSram6_stall_upstream       RegisterPerfsel0FieldPerfsel0EnumType = 0x1c
	RegisterPerfsel0FieldPerfsel0EnumSram6_stall_downstream     RegisterPerfsel0FieldPerfsel0EnumType = 0x1d
	RegisterPerfsel0FieldPerfsel0EnumSram6_access_contested     RegisterPerfsel0FieldPerfsel0EnumType = 0x1e
	RegisterPerfsel0FieldPerfsel0EnumSram6_access               RegisterPerfsel0FieldPerfsel0EnumType = 0x1f
	RegisterPerfsel0FieldPerfsel0EnumSram5_stall_upstream       RegisterPerfsel0FieldPerfsel0EnumType = 0x20
	RegisterPerfsel0FieldPerfsel0EnumSram5_stall_downstream     RegisterPerfsel0FieldPerfsel0EnumType = 0x21
	RegisterPerfsel0FieldPerfsel0EnumSram5_access_contested     RegisterPerfsel0FieldPerfsel0EnumType = 0x22
	RegisterPerfsel0FieldPerfsel0EnumSram5_access               RegisterPerfsel0FieldPerfsel0EnumType = 0x23
	RegisterPerfsel0FieldPerfsel0EnumSram4_stall_upstream       RegisterPerfsel0FieldPerfsel0EnumType = 0x24
	RegisterPerfsel0FieldPerfsel0EnumSram4_stall_downstream     RegisterPerfsel0FieldPerfsel0EnumType = 0x25
	RegisterPerfsel0FieldPerfsel0EnumSram4_access_contested     RegisterPerfsel0FieldPerfsel0EnumType = 0x26
	RegisterPerfsel0FieldPerfsel0EnumSram4_access               RegisterPerfsel0FieldPerfsel0EnumType = 0x27
	RegisterPerfsel0FieldPerfsel0EnumSram3_stall_upstream       RegisterPerfsel0FieldPerfsel0EnumType = 0x28
	RegisterPerfsel0FieldPerfsel0EnumSram3_stall_downstream     RegisterPerfsel0FieldPerfsel0EnumType = 0x29
	RegisterPerfsel0FieldPerfsel0EnumSram3_access_contested     RegisterPerfsel0FieldPerfsel0EnumType = 0x2a
	RegisterPerfsel0FieldPerfsel0EnumSram3_access               RegisterPerfsel0FieldPerfsel0EnumType = 0x2b
	RegisterPerfsel0FieldPerfsel0EnumSram2_stall_upstream       RegisterPerfsel0FieldPerfsel0EnumType = 0x2c
	RegisterPerfsel0FieldPerfsel0EnumSram2_stall_downstream     RegisterPerfsel0FieldPerfsel0EnumType = 0x2d
	RegisterPerfsel0FieldPerfsel0EnumSram2_access_contested     RegisterPerfsel0FieldPerfsel0EnumType = 0x2e
	RegisterPerfsel0FieldPerfsel0EnumSram2_access               RegisterPerfsel0FieldPerfsel0EnumType = 0x2f
	RegisterPerfsel0FieldPerfsel0EnumSram1_stall_upstream       RegisterPerfsel0FieldPerfsel0EnumType = 0x30
	RegisterPerfsel0FieldPerfsel0EnumSram1_stall_downstream     RegisterPerfsel0FieldPerfsel0EnumType = 0x31
	RegisterPerfsel0FieldPerfsel0EnumSram1_access_contested     RegisterPerfsel0FieldPerfsel0EnumType = 0x32
	RegisterPerfsel0FieldPerfsel0EnumSram1_access               RegisterPerfsel0FieldPerfsel0EnumType = 0x33
	RegisterPerfsel0FieldPerfsel0EnumSram0_stall_upstream       RegisterPerfsel0FieldPerfsel0EnumType = 0x34
	RegisterPerfsel0FieldPerfsel0EnumSram0_stall_downstream     RegisterPerfsel0FieldPerfsel0EnumType = 0x35
	RegisterPerfsel0FieldPerfsel0EnumSram0_access_contested     RegisterPerfsel0FieldPerfsel0EnumType = 0x36
	RegisterPerfsel0FieldPerfsel0EnumSram0_access               RegisterPerfsel0FieldPerfsel0EnumType = 0x37
	RegisterPerfsel0FieldPerfsel0EnumXip_main1_stall_upstream   RegisterPerfsel0FieldPerfsel0EnumType = 0x38
	RegisterPerfsel0FieldPerfsel0EnumXip_main1_stall_downstream RegisterPerfsel0FieldPerfsel0EnumType = 0x39
	RegisterPerfsel0FieldPerfsel0EnumXip_main1_access_contested RegisterPerfsel0FieldPerfsel0EnumType = 0x3a
	RegisterPerfsel0FieldPerfsel0EnumXip_main1_access           RegisterPerfsel0FieldPerfsel0EnumType = 0x3b
	RegisterPerfsel0FieldPerfsel0EnumXip_main0_stall_upstream   RegisterPerfsel0FieldPerfsel0EnumType = 0x3c
	RegisterPerfsel0FieldPerfsel0EnumXip_main0_stall_downstream RegisterPerfsel0FieldPerfsel0EnumType = 0x3d
	RegisterPerfsel0FieldPerfsel0EnumXip_main0_access_contested RegisterPerfsel0FieldPerfsel0EnumType = 0x3e
	RegisterPerfsel0FieldPerfsel0EnumXip_main0_access           RegisterPerfsel0FieldPerfsel0EnumType = 0x3f
	RegisterPerfsel0FieldPerfsel0EnumRom_stall_upstream         RegisterPerfsel0FieldPerfsel0EnumType = 0x40
	RegisterPerfsel0FieldPerfsel0EnumRom_stall_downstream       RegisterPerfsel0FieldPerfsel0EnumType = 0x41
	RegisterPerfsel0FieldPerfsel0EnumRom_access_contested       RegisterPerfsel0FieldPerfsel0EnumType = 0x42
	RegisterPerfsel0FieldPerfsel0EnumRom_access                 RegisterPerfsel0FieldPerfsel0EnumType = 0x43

	RegisterPerfsel0FieldPerfsel0Shift = 0
	RegisterPerfsel0FieldPerfsel0Mask  = 0x7f
)

// GetPerfsel0 Select an event for PERFCTR0. For each downstream port of the main crossbar, four events are available: ACCESS, an access took place; ACCESS_CONTESTED, an access took place that previously stalled due to contention from other masters; STALL_DOWNSTREAM, count cycles where any master stalled due to a stall on the downstream bus; STALL_UPSTREAM, count cycles where any master stalled for any reason, including contention from other masters.
func (r *RegisterPerfsel0Type) GetPerfsel0() RegisterPerfsel0FieldPerfsel0EnumType {
	return RegisterPerfsel0FieldPerfsel0EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPerfsel0FieldPerfsel0Mask) >> RegisterPerfsel0FieldPerfsel0Shift)
}

// SetPerfsel0 Select an event for PERFCTR0. For each downstream port of the main crossbar, four events are available: ACCESS, an access took place; ACCESS_CONTESTED, an access took place that previously stalled due to contention from other masters; STALL_DOWNSTREAM, count cycles where any master stalled due to a stall on the downstream bus; STALL_UPSTREAM, count cycles where any master stalled for any reason, including contention from other masters.
func (r *RegisterPerfsel0Type) SetPerfsel0(value RegisterPerfsel0FieldPerfsel0EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPerfsel0FieldPerfsel0Mask)|(uint32(value)<<RegisterPerfsel0FieldPerfsel0Shift))
}

// RegisterPerfctr1Type Bus fabric performance counter 1
type RegisterPerfctr1Type uint32

func (r *RegisterPerfctr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPerfctr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterPerfctr1Type) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterPerfctr1Type) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterPerfctr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPerfctr1FieldPerfctr1Shift = 0
	RegisterPerfctr1FieldPerfctr1Mask  = 0xffffff
)

// GetPerfctr1 Busfabric saturating performance counter 1 Count some event signal from the busfabric arbiters, if PERFCTR_EN is set. Write any value to clear. Select an event to count using PERFSEL1
func (r *RegisterPerfctr1Type) GetPerfctr1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPerfctr1FieldPerfctr1Mask) >> RegisterPerfctr1FieldPerfctr1Shift)
}

// ClearPerfctr1 Busfabric saturating performance counter 1 Count some event signal from the busfabric arbiters, if PERFCTR_EN is set. Write any value to clear. Select an event to count using PERFSEL1
//
// ClearPerfctr1 clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterPerfctr1Type) ClearPerfctr1(bits uint32) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterPerfctr1FieldPerfctr1Shift) & RegisterPerfctr1FieldPerfctr1Mask))
}

// RegisterPerfsel1Type Bus fabric performance event select for PERFCTR1
type RegisterPerfsel1Type uint32

func (r *RegisterPerfsel1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPerfsel1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPerfsel1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPerfsel1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPerfsel1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPerfsel1FieldPerfsel1EnumType uint8

const (
	RegisterPerfsel1FieldPerfsel1EnumSio_proc1_stall_upstream   RegisterPerfsel1FieldPerfsel1EnumType = 0x0
	RegisterPerfsel1FieldPerfsel1EnumSio_proc1_stall_downstream RegisterPerfsel1FieldPerfsel1EnumType = 0x1
	RegisterPerfsel1FieldPerfsel1EnumSio_proc1_access_contested RegisterPerfsel1FieldPerfsel1EnumType = 0x2
	RegisterPerfsel1FieldPerfsel1EnumSio_proc1_access           RegisterPerfsel1FieldPerfsel1EnumType = 0x3
	RegisterPerfsel1FieldPerfsel1EnumSio_proc0_stall_upstream   RegisterPerfsel1FieldPerfsel1EnumType = 0x4
	RegisterPerfsel1FieldPerfsel1EnumSio_proc0_stall_downstream RegisterPerfsel1FieldPerfsel1EnumType = 0x5
	RegisterPerfsel1FieldPerfsel1EnumSio_proc0_access_contested RegisterPerfsel1FieldPerfsel1EnumType = 0x6
	RegisterPerfsel1FieldPerfsel1EnumSio_proc0_access           RegisterPerfsel1FieldPerfsel1EnumType = 0x7
	RegisterPerfsel1FieldPerfsel1EnumApb_stall_upstream         RegisterPerfsel1FieldPerfsel1EnumType = 0x8
	RegisterPerfsel1FieldPerfsel1EnumApb_stall_downstream       RegisterPerfsel1FieldPerfsel1EnumType = 0x9
	RegisterPerfsel1FieldPerfsel1EnumApb_access_contested       RegisterPerfsel1FieldPerfsel1EnumType = 0xa
	RegisterPerfsel1FieldPerfsel1EnumApb_access                 RegisterPerfsel1FieldPerfsel1EnumType = 0xb
	RegisterPerfsel1FieldPerfsel1EnumFastperi_stall_upstream    RegisterPerfsel1FieldPerfsel1EnumType = 0xc
	RegisterPerfsel1FieldPerfsel1EnumFastperi_stall_downstream  RegisterPerfsel1FieldPerfsel1EnumType = 0xd
	RegisterPerfsel1FieldPerfsel1EnumFastperi_access_contested  RegisterPerfsel1FieldPerfsel1EnumType = 0xe
	RegisterPerfsel1FieldPerfsel1EnumFastperi_access            RegisterPerfsel1FieldPerfsel1EnumType = 0xf
	RegisterPerfsel1FieldPerfsel1EnumSram9_stall_upstream       RegisterPerfsel1FieldPerfsel1EnumType = 0x10
	RegisterPerfsel1FieldPerfsel1EnumSram9_stall_downstream     RegisterPerfsel1FieldPerfsel1EnumType = 0x11
	RegisterPerfsel1FieldPerfsel1EnumSram9_access_contested     RegisterPerfsel1FieldPerfsel1EnumType = 0x12
	RegisterPerfsel1FieldPerfsel1EnumSram9_access               RegisterPerfsel1FieldPerfsel1EnumType = 0x13
	RegisterPerfsel1FieldPerfsel1EnumSram8_stall_upstream       RegisterPerfsel1FieldPerfsel1EnumType = 0x14
	RegisterPerfsel1FieldPerfsel1EnumSram8_stall_downstream     RegisterPerfsel1FieldPerfsel1EnumType = 0x15
	RegisterPerfsel1FieldPerfsel1EnumSram8_access_contested     RegisterPerfsel1FieldPerfsel1EnumType = 0x16
	RegisterPerfsel1FieldPerfsel1EnumSram8_access               RegisterPerfsel1FieldPerfsel1EnumType = 0x17
	RegisterPerfsel1FieldPerfsel1EnumSram7_stall_upstream       RegisterPerfsel1FieldPerfsel1EnumType = 0x18
	RegisterPerfsel1FieldPerfsel1EnumSram7_stall_downstream     RegisterPerfsel1FieldPerfsel1EnumType = 0x19
	RegisterPerfsel1FieldPerfsel1EnumSram7_access_contested     RegisterPerfsel1FieldPerfsel1EnumType = 0x1a
	RegisterPerfsel1FieldPerfsel1EnumSram7_access               RegisterPerfsel1FieldPerfsel1EnumType = 0x1b
	RegisterPerfsel1FieldPerfsel1EnumSram6_stall_upstream       RegisterPerfsel1FieldPerfsel1EnumType = 0x1c
	RegisterPerfsel1FieldPerfsel1EnumSram6_stall_downstream     RegisterPerfsel1FieldPerfsel1EnumType = 0x1d
	RegisterPerfsel1FieldPerfsel1EnumSram6_access_contested     RegisterPerfsel1FieldPerfsel1EnumType = 0x1e
	RegisterPerfsel1FieldPerfsel1EnumSram6_access               RegisterPerfsel1FieldPerfsel1EnumType = 0x1f
	RegisterPerfsel1FieldPerfsel1EnumSram5_stall_upstream       RegisterPerfsel1FieldPerfsel1EnumType = 0x20
	RegisterPerfsel1FieldPerfsel1EnumSram5_stall_downstream     RegisterPerfsel1FieldPerfsel1EnumType = 0x21
	RegisterPerfsel1FieldPerfsel1EnumSram5_access_contested     RegisterPerfsel1FieldPerfsel1EnumType = 0x22
	RegisterPerfsel1FieldPerfsel1EnumSram5_access               RegisterPerfsel1FieldPerfsel1EnumType = 0x23
	RegisterPerfsel1FieldPerfsel1EnumSram4_stall_upstream       RegisterPerfsel1FieldPerfsel1EnumType = 0x24
	RegisterPerfsel1FieldPerfsel1EnumSram4_stall_downstream     RegisterPerfsel1FieldPerfsel1EnumType = 0x25
	RegisterPerfsel1FieldPerfsel1EnumSram4_access_contested     RegisterPerfsel1FieldPerfsel1EnumType = 0x26
	RegisterPerfsel1FieldPerfsel1EnumSram4_access               RegisterPerfsel1FieldPerfsel1EnumType = 0x27
	RegisterPerfsel1FieldPerfsel1EnumSram3_stall_upstream       RegisterPerfsel1FieldPerfsel1EnumType = 0x28
	RegisterPerfsel1FieldPerfsel1EnumSram3_stall_downstream     RegisterPerfsel1FieldPerfsel1EnumType = 0x29
	RegisterPerfsel1FieldPerfsel1EnumSram3_access_contested     RegisterPerfsel1FieldPerfsel1EnumType = 0x2a
	RegisterPerfsel1FieldPerfsel1EnumSram3_access               RegisterPerfsel1FieldPerfsel1EnumType = 0x2b
	RegisterPerfsel1FieldPerfsel1EnumSram2_stall_upstream       RegisterPerfsel1FieldPerfsel1EnumType = 0x2c
	RegisterPerfsel1FieldPerfsel1EnumSram2_stall_downstream     RegisterPerfsel1FieldPerfsel1EnumType = 0x2d
	RegisterPerfsel1FieldPerfsel1EnumSram2_access_contested     RegisterPerfsel1FieldPerfsel1EnumType = 0x2e
	RegisterPerfsel1FieldPerfsel1EnumSram2_access               RegisterPerfsel1FieldPerfsel1EnumType = 0x2f
	RegisterPerfsel1FieldPerfsel1EnumSram1_stall_upstream       RegisterPerfsel1FieldPerfsel1EnumType = 0x30
	RegisterPerfsel1FieldPerfsel1EnumSram1_stall_downstream     RegisterPerfsel1FieldPerfsel1EnumType = 0x31
	RegisterPerfsel1FieldPerfsel1EnumSram1_access_contested     RegisterPerfsel1FieldPerfsel1EnumType = 0x32
	RegisterPerfsel1FieldPerfsel1EnumSram1_access               RegisterPerfsel1FieldPerfsel1EnumType = 0x33
	RegisterPerfsel1FieldPerfsel1EnumSram0_stall_upstream       RegisterPerfsel1FieldPerfsel1EnumType = 0x34
	RegisterPerfsel1FieldPerfsel1EnumSram0_stall_downstream     RegisterPerfsel1FieldPerfsel1EnumType = 0x35
	RegisterPerfsel1FieldPerfsel1EnumSram0_access_contested     RegisterPerfsel1FieldPerfsel1EnumType = 0x36
	RegisterPerfsel1FieldPerfsel1EnumSram0_access               RegisterPerfsel1FieldPerfsel1EnumType = 0x37
	RegisterPerfsel1FieldPerfsel1EnumXip_main1_stall_upstream   RegisterPerfsel1FieldPerfsel1EnumType = 0x38
	RegisterPerfsel1FieldPerfsel1EnumXip_main1_stall_downstream RegisterPerfsel1FieldPerfsel1EnumType = 0x39
	RegisterPerfsel1FieldPerfsel1EnumXip_main1_access_contested RegisterPerfsel1FieldPerfsel1EnumType = 0x3a
	RegisterPerfsel1FieldPerfsel1EnumXip_main1_access           RegisterPerfsel1FieldPerfsel1EnumType = 0x3b
	RegisterPerfsel1FieldPerfsel1EnumXip_main0_stall_upstream   RegisterPerfsel1FieldPerfsel1EnumType = 0x3c
	RegisterPerfsel1FieldPerfsel1EnumXip_main0_stall_downstream RegisterPerfsel1FieldPerfsel1EnumType = 0x3d
	RegisterPerfsel1FieldPerfsel1EnumXip_main0_access_contested RegisterPerfsel1FieldPerfsel1EnumType = 0x3e
	RegisterPerfsel1FieldPerfsel1EnumXip_main0_access           RegisterPerfsel1FieldPerfsel1EnumType = 0x3f
	RegisterPerfsel1FieldPerfsel1EnumRom_stall_upstream         RegisterPerfsel1FieldPerfsel1EnumType = 0x40
	RegisterPerfsel1FieldPerfsel1EnumRom_stall_downstream       RegisterPerfsel1FieldPerfsel1EnumType = 0x41
	RegisterPerfsel1FieldPerfsel1EnumRom_access_contested       RegisterPerfsel1FieldPerfsel1EnumType = 0x42
	RegisterPerfsel1FieldPerfsel1EnumRom_access                 RegisterPerfsel1FieldPerfsel1EnumType = 0x43

	RegisterPerfsel1FieldPerfsel1Shift = 0
	RegisterPerfsel1FieldPerfsel1Mask  = 0x7f
)

// GetPerfsel1 Select an event for PERFCTR1. For each downstream port of the main crossbar, four events are available: ACCESS, an access took place; ACCESS_CONTESTED, an access took place that previously stalled due to contention from other masters; STALL_DOWNSTREAM, count cycles where any master stalled due to a stall on the downstream bus; STALL_UPSTREAM, count cycles where any master stalled for any reason, including contention from other masters.
func (r *RegisterPerfsel1Type) GetPerfsel1() RegisterPerfsel1FieldPerfsel1EnumType {
	return RegisterPerfsel1FieldPerfsel1EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPerfsel1FieldPerfsel1Mask) >> RegisterPerfsel1FieldPerfsel1Shift)
}

// SetPerfsel1 Select an event for PERFCTR1. For each downstream port of the main crossbar, four events are available: ACCESS, an access took place; ACCESS_CONTESTED, an access took place that previously stalled due to contention from other masters; STALL_DOWNSTREAM, count cycles where any master stalled due to a stall on the downstream bus; STALL_UPSTREAM, count cycles where any master stalled for any reason, including contention from other masters.
func (r *RegisterPerfsel1Type) SetPerfsel1(value RegisterPerfsel1FieldPerfsel1EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPerfsel1FieldPerfsel1Mask)|(uint32(value)<<RegisterPerfsel1FieldPerfsel1Shift))
}

// RegisterPerfctr2Type Bus fabric performance counter 2
type RegisterPerfctr2Type uint32

func (r *RegisterPerfctr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPerfctr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterPerfctr2Type) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterPerfctr2Type) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterPerfctr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPerfctr2FieldPerfctr2Shift = 0
	RegisterPerfctr2FieldPerfctr2Mask  = 0xffffff
)

// GetPerfctr2 Busfabric saturating performance counter 2 Count some event signal from the busfabric arbiters, if PERFCTR_EN is set. Write any value to clear. Select an event to count using PERFSEL2
func (r *RegisterPerfctr2Type) GetPerfctr2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPerfctr2FieldPerfctr2Mask) >> RegisterPerfctr2FieldPerfctr2Shift)
}

// ClearPerfctr2 Busfabric saturating performance counter 2 Count some event signal from the busfabric arbiters, if PERFCTR_EN is set. Write any value to clear. Select an event to count using PERFSEL2
//
// ClearPerfctr2 clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterPerfctr2Type) ClearPerfctr2(bits uint32) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterPerfctr2FieldPerfctr2Shift) & RegisterPerfctr2FieldPerfctr2Mask))
}

// RegisterPerfsel2Type Bus fabric performance event select for PERFCTR2
type RegisterPerfsel2Type uint32

func (r *RegisterPerfsel2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPerfsel2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPerfsel2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPerfsel2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPerfsel2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPerfsel2FieldPerfsel2EnumType uint8

const (
	RegisterPerfsel2FieldPerfsel2EnumSio_proc1_stall_upstream   RegisterPerfsel2FieldPerfsel2EnumType = 0x0
	RegisterPerfsel2FieldPerfsel2EnumSio_proc1_stall_downstream RegisterPerfsel2FieldPerfsel2EnumType = 0x1
	RegisterPerfsel2FieldPerfsel2EnumSio_proc1_access_contested RegisterPerfsel2FieldPerfsel2EnumType = 0x2
	RegisterPerfsel2FieldPerfsel2EnumSio_proc1_access           RegisterPerfsel2FieldPerfsel2EnumType = 0x3
	RegisterPerfsel2FieldPerfsel2EnumSio_proc0_stall_upstream   RegisterPerfsel2FieldPerfsel2EnumType = 0x4
	RegisterPerfsel2FieldPerfsel2EnumSio_proc0_stall_downstream RegisterPerfsel2FieldPerfsel2EnumType = 0x5
	RegisterPerfsel2FieldPerfsel2EnumSio_proc0_access_contested RegisterPerfsel2FieldPerfsel2EnumType = 0x6
	RegisterPerfsel2FieldPerfsel2EnumSio_proc0_access           RegisterPerfsel2FieldPerfsel2EnumType = 0x7
	RegisterPerfsel2FieldPerfsel2EnumApb_stall_upstream         RegisterPerfsel2FieldPerfsel2EnumType = 0x8
	RegisterPerfsel2FieldPerfsel2EnumApb_stall_downstream       RegisterPerfsel2FieldPerfsel2EnumType = 0x9
	RegisterPerfsel2FieldPerfsel2EnumApb_access_contested       RegisterPerfsel2FieldPerfsel2EnumType = 0xa
	RegisterPerfsel2FieldPerfsel2EnumApb_access                 RegisterPerfsel2FieldPerfsel2EnumType = 0xb
	RegisterPerfsel2FieldPerfsel2EnumFastperi_stall_upstream    RegisterPerfsel2FieldPerfsel2EnumType = 0xc
	RegisterPerfsel2FieldPerfsel2EnumFastperi_stall_downstream  RegisterPerfsel2FieldPerfsel2EnumType = 0xd
	RegisterPerfsel2FieldPerfsel2EnumFastperi_access_contested  RegisterPerfsel2FieldPerfsel2EnumType = 0xe
	RegisterPerfsel2FieldPerfsel2EnumFastperi_access            RegisterPerfsel2FieldPerfsel2EnumType = 0xf
	RegisterPerfsel2FieldPerfsel2EnumSram9_stall_upstream       RegisterPerfsel2FieldPerfsel2EnumType = 0x10
	RegisterPerfsel2FieldPerfsel2EnumSram9_stall_downstream     RegisterPerfsel2FieldPerfsel2EnumType = 0x11
	RegisterPerfsel2FieldPerfsel2EnumSram9_access_contested     RegisterPerfsel2FieldPerfsel2EnumType = 0x12
	RegisterPerfsel2FieldPerfsel2EnumSram9_access               RegisterPerfsel2FieldPerfsel2EnumType = 0x13
	RegisterPerfsel2FieldPerfsel2EnumSram8_stall_upstream       RegisterPerfsel2FieldPerfsel2EnumType = 0x14
	RegisterPerfsel2FieldPerfsel2EnumSram8_stall_downstream     RegisterPerfsel2FieldPerfsel2EnumType = 0x15
	RegisterPerfsel2FieldPerfsel2EnumSram8_access_contested     RegisterPerfsel2FieldPerfsel2EnumType = 0x16
	RegisterPerfsel2FieldPerfsel2EnumSram8_access               RegisterPerfsel2FieldPerfsel2EnumType = 0x17
	RegisterPerfsel2FieldPerfsel2EnumSram7_stall_upstream       RegisterPerfsel2FieldPerfsel2EnumType = 0x18
	RegisterPerfsel2FieldPerfsel2EnumSram7_stall_downstream     RegisterPerfsel2FieldPerfsel2EnumType = 0x19
	RegisterPerfsel2FieldPerfsel2EnumSram7_access_contested     RegisterPerfsel2FieldPerfsel2EnumType = 0x1a
	RegisterPerfsel2FieldPerfsel2EnumSram7_access               RegisterPerfsel2FieldPerfsel2EnumType = 0x1b
	RegisterPerfsel2FieldPerfsel2EnumSram6_stall_upstream       RegisterPerfsel2FieldPerfsel2EnumType = 0x1c
	RegisterPerfsel2FieldPerfsel2EnumSram6_stall_downstream     RegisterPerfsel2FieldPerfsel2EnumType = 0x1d
	RegisterPerfsel2FieldPerfsel2EnumSram6_access_contested     RegisterPerfsel2FieldPerfsel2EnumType = 0x1e
	RegisterPerfsel2FieldPerfsel2EnumSram6_access               RegisterPerfsel2FieldPerfsel2EnumType = 0x1f
	RegisterPerfsel2FieldPerfsel2EnumSram5_stall_upstream       RegisterPerfsel2FieldPerfsel2EnumType = 0x20
	RegisterPerfsel2FieldPerfsel2EnumSram5_stall_downstream     RegisterPerfsel2FieldPerfsel2EnumType = 0x21
	RegisterPerfsel2FieldPerfsel2EnumSram5_access_contested     RegisterPerfsel2FieldPerfsel2EnumType = 0x22
	RegisterPerfsel2FieldPerfsel2EnumSram5_access               RegisterPerfsel2FieldPerfsel2EnumType = 0x23
	RegisterPerfsel2FieldPerfsel2EnumSram4_stall_upstream       RegisterPerfsel2FieldPerfsel2EnumType = 0x24
	RegisterPerfsel2FieldPerfsel2EnumSram4_stall_downstream     RegisterPerfsel2FieldPerfsel2EnumType = 0x25
	RegisterPerfsel2FieldPerfsel2EnumSram4_access_contested     RegisterPerfsel2FieldPerfsel2EnumType = 0x26
	RegisterPerfsel2FieldPerfsel2EnumSram4_access               RegisterPerfsel2FieldPerfsel2EnumType = 0x27
	RegisterPerfsel2FieldPerfsel2EnumSram3_stall_upstream       RegisterPerfsel2FieldPerfsel2EnumType = 0x28
	RegisterPerfsel2FieldPerfsel2EnumSram3_stall_downstream     RegisterPerfsel2FieldPerfsel2EnumType = 0x29
	RegisterPerfsel2FieldPerfsel2EnumSram3_access_contested     RegisterPerfsel2FieldPerfsel2EnumType = 0x2a
	RegisterPerfsel2FieldPerfsel2EnumSram3_access               RegisterPerfsel2FieldPerfsel2EnumType = 0x2b
	RegisterPerfsel2FieldPerfsel2EnumSram2_stall_upstream       RegisterPerfsel2FieldPerfsel2EnumType = 0x2c
	RegisterPerfsel2FieldPerfsel2EnumSram2_stall_downstream     RegisterPerfsel2FieldPerfsel2EnumType = 0x2d
	RegisterPerfsel2FieldPerfsel2EnumSram2_access_contested     RegisterPerfsel2FieldPerfsel2EnumType = 0x2e
	RegisterPerfsel2FieldPerfsel2EnumSram2_access               RegisterPerfsel2FieldPerfsel2EnumType = 0x2f
	RegisterPerfsel2FieldPerfsel2EnumSram1_stall_upstream       RegisterPerfsel2FieldPerfsel2EnumType = 0x30
	RegisterPerfsel2FieldPerfsel2EnumSram1_stall_downstream     RegisterPerfsel2FieldPerfsel2EnumType = 0x31
	RegisterPerfsel2FieldPerfsel2EnumSram1_access_contested     RegisterPerfsel2FieldPerfsel2EnumType = 0x32
	RegisterPerfsel2FieldPerfsel2EnumSram1_access               RegisterPerfsel2FieldPerfsel2EnumType = 0x33
	RegisterPerfsel2FieldPerfsel2EnumSram0_stall_upstream       RegisterPerfsel2FieldPerfsel2EnumType = 0x34
	RegisterPerfsel2FieldPerfsel2EnumSram0_stall_downstream     RegisterPerfsel2FieldPerfsel2EnumType = 0x35
	RegisterPerfsel2FieldPerfsel2EnumSram0_access_contested     RegisterPerfsel2FieldPerfsel2EnumType = 0x36
	RegisterPerfsel2FieldPerfsel2EnumSram0_access               RegisterPerfsel2FieldPerfsel2EnumType = 0x37
	RegisterPerfsel2FieldPerfsel2EnumXip_main1_stall_upstream   RegisterPerfsel2FieldPerfsel2EnumType = 0x38
	RegisterPerfsel2FieldPerfsel2EnumXip_main1_stall_downstream RegisterPerfsel2FieldPerfsel2EnumType = 0x39
	RegisterPerfsel2FieldPerfsel2EnumXip_main1_access_contested RegisterPerfsel2FieldPerfsel2EnumType = 0x3a
	RegisterPerfsel2FieldPerfsel2EnumXip_main1_access           RegisterPerfsel2FieldPerfsel2EnumType = 0x3b
	RegisterPerfsel2FieldPerfsel2EnumXip_main0_stall_upstream   RegisterPerfsel2FieldPerfsel2EnumType = 0x3c
	RegisterPerfsel2FieldPerfsel2EnumXip_main0_stall_downstream RegisterPerfsel2FieldPerfsel2EnumType = 0x3d
	RegisterPerfsel2FieldPerfsel2EnumXip_main0_access_contested RegisterPerfsel2FieldPerfsel2EnumType = 0x3e
	RegisterPerfsel2FieldPerfsel2EnumXip_main0_access           RegisterPerfsel2FieldPerfsel2EnumType = 0x3f
	RegisterPerfsel2FieldPerfsel2EnumRom_stall_upstream         RegisterPerfsel2FieldPerfsel2EnumType = 0x40
	RegisterPerfsel2FieldPerfsel2EnumRom_stall_downstream       RegisterPerfsel2FieldPerfsel2EnumType = 0x41
	RegisterPerfsel2FieldPerfsel2EnumRom_access_contested       RegisterPerfsel2FieldPerfsel2EnumType = 0x42
	RegisterPerfsel2FieldPerfsel2EnumRom_access                 RegisterPerfsel2FieldPerfsel2EnumType = 0x43

	RegisterPerfsel2FieldPerfsel2Shift = 0
	RegisterPerfsel2FieldPerfsel2Mask  = 0x7f
)

// GetPerfsel2 Select an event for PERFCTR2. For each downstream port of the main crossbar, four events are available: ACCESS, an access took place; ACCESS_CONTESTED, an access took place that previously stalled due to contention from other masters; STALL_DOWNSTREAM, count cycles where any master stalled due to a stall on the downstream bus; STALL_UPSTREAM, count cycles where any master stalled for any reason, including contention from other masters.
func (r *RegisterPerfsel2Type) GetPerfsel2() RegisterPerfsel2FieldPerfsel2EnumType {
	return RegisterPerfsel2FieldPerfsel2EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPerfsel2FieldPerfsel2Mask) >> RegisterPerfsel2FieldPerfsel2Shift)
}

// SetPerfsel2 Select an event for PERFCTR2. For each downstream port of the main crossbar, four events are available: ACCESS, an access took place; ACCESS_CONTESTED, an access took place that previously stalled due to contention from other masters; STALL_DOWNSTREAM, count cycles where any master stalled due to a stall on the downstream bus; STALL_UPSTREAM, count cycles where any master stalled for any reason, including contention from other masters.
func (r *RegisterPerfsel2Type) SetPerfsel2(value RegisterPerfsel2FieldPerfsel2EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPerfsel2FieldPerfsel2Mask)|(uint32(value)<<RegisterPerfsel2FieldPerfsel2Shift))
}

// RegisterPerfctr3Type Bus fabric performance counter 3
type RegisterPerfctr3Type uint32

func (r *RegisterPerfctr3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPerfctr3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterPerfctr3Type) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterPerfctr3Type) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterPerfctr3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPerfctr3FieldPerfctr3Shift = 0
	RegisterPerfctr3FieldPerfctr3Mask  = 0xffffff
)

// GetPerfctr3 Busfabric saturating performance counter 3 Count some event signal from the busfabric arbiters, if PERFCTR_EN is set. Write any value to clear. Select an event to count using PERFSEL3
func (r *RegisterPerfctr3Type) GetPerfctr3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPerfctr3FieldPerfctr3Mask) >> RegisterPerfctr3FieldPerfctr3Shift)
}

// ClearPerfctr3 Busfabric saturating performance counter 3 Count some event signal from the busfabric arbiters, if PERFCTR_EN is set. Write any value to clear. Select an event to count using PERFSEL3
//
// ClearPerfctr3 clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterPerfctr3Type) ClearPerfctr3(bits uint32) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterPerfctr3FieldPerfctr3Shift) & RegisterPerfctr3FieldPerfctr3Mask))
}

// RegisterPerfsel3Type Bus fabric performance event select for PERFCTR3
type RegisterPerfsel3Type uint32

func (r *RegisterPerfsel3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPerfsel3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPerfsel3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPerfsel3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPerfsel3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPerfsel3FieldPerfsel3EnumType uint8

const (
	RegisterPerfsel3FieldPerfsel3EnumSio_proc1_stall_upstream   RegisterPerfsel3FieldPerfsel3EnumType = 0x0
	RegisterPerfsel3FieldPerfsel3EnumSio_proc1_stall_downstream RegisterPerfsel3FieldPerfsel3EnumType = 0x1
	RegisterPerfsel3FieldPerfsel3EnumSio_proc1_access_contested RegisterPerfsel3FieldPerfsel3EnumType = 0x2
	RegisterPerfsel3FieldPerfsel3EnumSio_proc1_access           RegisterPerfsel3FieldPerfsel3EnumType = 0x3
	RegisterPerfsel3FieldPerfsel3EnumSio_proc0_stall_upstream   RegisterPerfsel3FieldPerfsel3EnumType = 0x4
	RegisterPerfsel3FieldPerfsel3EnumSio_proc0_stall_downstream RegisterPerfsel3FieldPerfsel3EnumType = 0x5
	RegisterPerfsel3FieldPerfsel3EnumSio_proc0_access_contested RegisterPerfsel3FieldPerfsel3EnumType = 0x6
	RegisterPerfsel3FieldPerfsel3EnumSio_proc0_access           RegisterPerfsel3FieldPerfsel3EnumType = 0x7
	RegisterPerfsel3FieldPerfsel3EnumApb_stall_upstream         RegisterPerfsel3FieldPerfsel3EnumType = 0x8
	RegisterPerfsel3FieldPerfsel3EnumApb_stall_downstream       RegisterPerfsel3FieldPerfsel3EnumType = 0x9
	RegisterPerfsel3FieldPerfsel3EnumApb_access_contested       RegisterPerfsel3FieldPerfsel3EnumType = 0xa
	RegisterPerfsel3FieldPerfsel3EnumApb_access                 RegisterPerfsel3FieldPerfsel3EnumType = 0xb
	RegisterPerfsel3FieldPerfsel3EnumFastperi_stall_upstream    RegisterPerfsel3FieldPerfsel3EnumType = 0xc
	RegisterPerfsel3FieldPerfsel3EnumFastperi_stall_downstream  RegisterPerfsel3FieldPerfsel3EnumType = 0xd
	RegisterPerfsel3FieldPerfsel3EnumFastperi_access_contested  RegisterPerfsel3FieldPerfsel3EnumType = 0xe
	RegisterPerfsel3FieldPerfsel3EnumFastperi_access            RegisterPerfsel3FieldPerfsel3EnumType = 0xf
	RegisterPerfsel3FieldPerfsel3EnumSram9_stall_upstream       RegisterPerfsel3FieldPerfsel3EnumType = 0x10
	RegisterPerfsel3FieldPerfsel3EnumSram9_stall_downstream     RegisterPerfsel3FieldPerfsel3EnumType = 0x11
	RegisterPerfsel3FieldPerfsel3EnumSram9_access_contested     RegisterPerfsel3FieldPerfsel3EnumType = 0x12
	RegisterPerfsel3FieldPerfsel3EnumSram9_access               RegisterPerfsel3FieldPerfsel3EnumType = 0x13
	RegisterPerfsel3FieldPerfsel3EnumSram8_stall_upstream       RegisterPerfsel3FieldPerfsel3EnumType = 0x14
	RegisterPerfsel3FieldPerfsel3EnumSram8_stall_downstream     RegisterPerfsel3FieldPerfsel3EnumType = 0x15
	RegisterPerfsel3FieldPerfsel3EnumSram8_access_contested     RegisterPerfsel3FieldPerfsel3EnumType = 0x16
	RegisterPerfsel3FieldPerfsel3EnumSram8_access               RegisterPerfsel3FieldPerfsel3EnumType = 0x17
	RegisterPerfsel3FieldPerfsel3EnumSram7_stall_upstream       RegisterPerfsel3FieldPerfsel3EnumType = 0x18
	RegisterPerfsel3FieldPerfsel3EnumSram7_stall_downstream     RegisterPerfsel3FieldPerfsel3EnumType = 0x19
	RegisterPerfsel3FieldPerfsel3EnumSram7_access_contested     RegisterPerfsel3FieldPerfsel3EnumType = 0x1a
	RegisterPerfsel3FieldPerfsel3EnumSram7_access               RegisterPerfsel3FieldPerfsel3EnumType = 0x1b
	RegisterPerfsel3FieldPerfsel3EnumSram6_stall_upstream       RegisterPerfsel3FieldPerfsel3EnumType = 0x1c
	RegisterPerfsel3FieldPerfsel3EnumSram6_stall_downstream     RegisterPerfsel3FieldPerfsel3EnumType = 0x1d
	RegisterPerfsel3FieldPerfsel3EnumSram6_access_contested     RegisterPerfsel3FieldPerfsel3EnumType = 0x1e
	RegisterPerfsel3FieldPerfsel3EnumSram6_access               RegisterPerfsel3FieldPerfsel3EnumType = 0x1f
	RegisterPerfsel3FieldPerfsel3EnumSram5_stall_upstream       RegisterPerfsel3FieldPerfsel3EnumType = 0x20
	RegisterPerfsel3FieldPerfsel3EnumSram5_stall_downstream     RegisterPerfsel3FieldPerfsel3EnumType = 0x21
	RegisterPerfsel3FieldPerfsel3EnumSram5_access_contested     RegisterPerfsel3FieldPerfsel3EnumType = 0x22
	RegisterPerfsel3FieldPerfsel3EnumSram5_access               RegisterPerfsel3FieldPerfsel3EnumType = 0x23
	RegisterPerfsel3FieldPerfsel3EnumSram4_stall_upstream       RegisterPerfsel3FieldPerfsel3EnumType = 0x24
	RegisterPerfsel3FieldPerfsel3EnumSram4_stall_downstream     RegisterPerfsel3FieldPerfsel3EnumType = 0x25
	RegisterPerfsel3FieldPerfsel3EnumSram4_access_contested     RegisterPerfsel3FieldPerfsel3EnumType = 0x26
	RegisterPerfsel3FieldPerfsel3EnumSram4_access               RegisterPerfsel3FieldPerfsel3EnumType = 0x27
	RegisterPerfsel3FieldPerfsel3EnumSram3_stall_upstream       RegisterPerfsel3FieldPerfsel3EnumType = 0x28
	RegisterPerfsel3FieldPerfsel3EnumSram3_stall_downstream     RegisterPerfsel3FieldPerfsel3EnumType = 0x29
	RegisterPerfsel3FieldPerfsel3EnumSram3_access_contested     RegisterPerfsel3FieldPerfsel3EnumType = 0x2a
	RegisterPerfsel3FieldPerfsel3EnumSram3_access               RegisterPerfsel3FieldPerfsel3EnumType = 0x2b
	RegisterPerfsel3FieldPerfsel3EnumSram2_stall_upstream       RegisterPerfsel3FieldPerfsel3EnumType = 0x2c
	RegisterPerfsel3FieldPerfsel3EnumSram2_stall_downstream     RegisterPerfsel3FieldPerfsel3EnumType = 0x2d
	RegisterPerfsel3FieldPerfsel3EnumSram2_access_contested     RegisterPerfsel3FieldPerfsel3EnumType = 0x2e
	RegisterPerfsel3FieldPerfsel3EnumSram2_access               RegisterPerfsel3FieldPerfsel3EnumType = 0x2f
	RegisterPerfsel3FieldPerfsel3EnumSram1_stall_upstream       RegisterPerfsel3FieldPerfsel3EnumType = 0x30
	RegisterPerfsel3FieldPerfsel3EnumSram1_stall_downstream     RegisterPerfsel3FieldPerfsel3EnumType = 0x31
	RegisterPerfsel3FieldPerfsel3EnumSram1_access_contested     RegisterPerfsel3FieldPerfsel3EnumType = 0x32
	RegisterPerfsel3FieldPerfsel3EnumSram1_access               RegisterPerfsel3FieldPerfsel3EnumType = 0x33
	RegisterPerfsel3FieldPerfsel3EnumSram0_stall_upstream       RegisterPerfsel3FieldPerfsel3EnumType = 0x34
	RegisterPerfsel3FieldPerfsel3EnumSram0_stall_downstream     RegisterPerfsel3FieldPerfsel3EnumType = 0x35
	RegisterPerfsel3FieldPerfsel3EnumSram0_access_contested     RegisterPerfsel3FieldPerfsel3EnumType = 0x36
	RegisterPerfsel3FieldPerfsel3EnumSram0_access               RegisterPerfsel3FieldPerfsel3EnumType = 0x37
	RegisterPerfsel3FieldPerfsel3EnumXip_main1_stall_upstream   RegisterPerfsel3FieldPerfsel3EnumType = 0x38
	RegisterPerfsel3FieldPerfsel3EnumXip_main1_stall_downstream RegisterPerfsel3FieldPerfsel3EnumType = 0x39
	RegisterPerfsel3FieldPerfsel3EnumXip_main1_access_contested RegisterPerfsel3FieldPerfsel3EnumType = 0x3a
	RegisterPerfsel3FieldPerfsel3EnumXip_main1_access           RegisterPerfsel3FieldPerfsel3EnumType = 0x3b
	RegisterPerfsel3FieldPerfsel3EnumXip_main0_stall_upstream   RegisterPerfsel3FieldPerfsel3EnumType = 0x3c
	RegisterPerfsel3FieldPerfsel3EnumXip_main0_stall_downstream RegisterPerfsel3FieldPerfsel3EnumType = 0x3d
	RegisterPerfsel3FieldPerfsel3EnumXip_main0_access_contested RegisterPerfsel3FieldPerfsel3EnumType = 0x3e
	RegisterPerfsel3FieldPerfsel3EnumXip_main0_access           RegisterPerfsel3FieldPerfsel3EnumType = 0x3f
	RegisterPerfsel3FieldPerfsel3EnumRom_stall_upstream         RegisterPerfsel3FieldPerfsel3EnumType = 0x40
	RegisterPerfsel3FieldPerfsel3EnumRom_stall_downstream       RegisterPerfsel3FieldPerfsel3EnumType = 0x41
	RegisterPerfsel3FieldPerfsel3EnumRom_access_contested       RegisterPerfsel3FieldPerfsel3EnumType = 0x42
	RegisterPerfsel3FieldPerfsel3EnumRom_access                 RegisterPerfsel3FieldPerfsel3EnumType = 0x43

	RegisterPerfsel3FieldPerfsel3Shift = 0
	RegisterPerfsel3FieldPerfsel3Mask  = 0x7f
)

// GetPerfsel3 Select an event for PERFCTR3. For each downstream port of the main crossbar, four events are available: ACCESS, an access took place; ACCESS_CONTESTED, an access took place that previously stalled due to contention from other masters; STALL_DOWNSTREAM, count cycles where any master stalled due to a stall on the downstream bus; STALL_UPSTREAM, count cycles where any master stalled for any reason, including contention from other masters.
func (r *RegisterPerfsel3Type) GetPerfsel3() RegisterPerfsel3FieldPerfsel3EnumType {
	return RegisterPerfsel3FieldPerfsel3EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPerfsel3FieldPerfsel3Mask) >> RegisterPerfsel3FieldPerfsel3Shift)
}

// SetPerfsel3 Select an event for PERFCTR3. For each downstream port of the main crossbar, four events are available: ACCESS, an access took place; ACCESS_CONTESTED, an access took place that previously stalled due to contention from other masters; STALL_DOWNSTREAM, count cycles where any master stalled due to a stall on the downstream bus; STALL_UPSTREAM, count cycles where any master stalled for any reason, including contention from other masters.
func (r *RegisterPerfsel3Type) SetPerfsel3(value RegisterPerfsel3FieldPerfsel3EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPerfsel3FieldPerfsel3Mask)|(uint32(value)<<RegisterPerfsel3FieldPerfsel3Shift))
}
