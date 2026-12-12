//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && (atsame54p20a || atsamd51g18a || atsamd51g19a || atsamd51j18a || atsamd51j19a || atsamd51j20a || atsamd51n19a || atsamd51n20a || atsamd51p19a || atsamd51p20a || atsame51g18a || atsame51g19a || atsame51j18a || atsame51j19a || atsame51j20a || atsame51n19a || atsame51n20a || atsame53j18a || atsame53j19a || atsame53j20a || atsame53n19a || atsame53n20a || atsame54n19a || atsame54n20a || atsame54p19a)

package ccl

import (
	"unsafe"
	"volatile"
)

var (
	Ccl = (*_ccl)(unsafe.Pointer(uintptr(0x42003800)))
)

type _ccl struct {
	Ctrl    RegisterCtrlType
	_       [3]byte
	Seqctrl [2]RegisterSeqctrlType
	_       [2]byte
	Lutctrl [4]RegisterLutctrlType
}

// RegisterCtrlType Control
type RegisterCtrlType uint8

func (r *RegisterCtrlType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterCtrlType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCtrlType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x42)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCtrlType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x42)&^mask)
}

func (r *RegisterCtrlType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterCtrlFieldSwrstShift = 0
	RegisterCtrlFieldSwrstMask  = 0x1
)

// GetSwrst Software Reset
func (r *RegisterCtrlType) GetSwrst() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlFieldSwrstMask) != 0
}

// SetSwrst Software Reset
//
// SetSwrst sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrlType) SetSwrst() {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x42)|RegisterCtrlFieldSwrstMask)
}

const (
	RegisterCtrlFieldEnableShift = 1
	RegisterCtrlFieldEnableMask  = 0x2
)

// GetEnable Enable
func (r *RegisterCtrlType) GetEnable() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlFieldEnableMask) != 0
}

// SetEnable Enable
func (r *RegisterCtrlType) SetEnable(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x40)|RegisterCtrlFieldEnableMask)
	} else {
		volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x40)&^RegisterCtrlFieldEnableMask)
	}
}

const (
	RegisterCtrlFieldRunstdbyShift = 6
	RegisterCtrlFieldRunstdbyMask  = 0x40
)

// GetRunstdby Run in Standby
func (r *RegisterCtrlType) GetRunstdby() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlFieldRunstdbyMask) != 0
}

// SetRunstdby Run in Standby
func (r *RegisterCtrlType) SetRunstdby(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x2)|RegisterCtrlFieldRunstdbyMask)
	} else {
		volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x2)&^RegisterCtrlFieldRunstdbyMask)
	}
}

// RegisterSeqctrlType SEQ Control x
type RegisterSeqctrlType uint8

func (r *RegisterSeqctrlType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterSeqctrlType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterSeqctrlType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterSeqctrlType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterSeqctrlType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

type RegisterSeqctrlFieldSeqselEnumType uint8

const (
	// RegisterSeqctrlFieldSeqselEnumDisable Sequential logic is disabled
	RegisterSeqctrlFieldSeqselEnumDisable RegisterSeqctrlFieldSeqselEnumType = 0x0

	// RegisterSeqctrlFieldSeqselEnumDff D flip flop
	RegisterSeqctrlFieldSeqselEnumDff RegisterSeqctrlFieldSeqselEnumType = 0x1

	// RegisterSeqctrlFieldSeqselEnumJk JK flip flop
	RegisterSeqctrlFieldSeqselEnumJk RegisterSeqctrlFieldSeqselEnumType = 0x2

	// RegisterSeqctrlFieldSeqselEnumLatch D latch
	RegisterSeqctrlFieldSeqselEnumLatch RegisterSeqctrlFieldSeqselEnumType = 0x3

	// RegisterSeqctrlFieldSeqselEnumRs RS latch
	RegisterSeqctrlFieldSeqselEnumRs RegisterSeqctrlFieldSeqselEnumType = 0x4

	RegisterSeqctrlFieldSeqselShift = 0
	RegisterSeqctrlFieldSeqselMask  = 0xf
)

// GetSeqsel Sequential Selection
func (r *RegisterSeqctrlType) GetSeqsel() RegisterSeqctrlFieldSeqselEnumType {
	return RegisterSeqctrlFieldSeqselEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterSeqctrlFieldSeqselMask) >> RegisterSeqctrlFieldSeqselShift)
}

// SetSeqsel Sequential Selection
func (r *RegisterSeqctrlType) SetSeqsel(value RegisterSeqctrlFieldSeqselEnumType) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterSeqctrlFieldSeqselMask)|(uint8(value)<<RegisterSeqctrlFieldSeqselShift))
}

// RegisterLutctrlType LUT Control x
type RegisterLutctrlType uint32

func (r *RegisterLutctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLutctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLutctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLutctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLutctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLutctrlFieldEnableShift = 1
	RegisterLutctrlFieldEnableMask  = 0x2
)

// GetEnable LUT Enable
func (r *RegisterLutctrlType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLutctrlFieldEnableMask) != 0
}

// SetEnable LUT Enable
func (r *RegisterLutctrlType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLutctrlFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLutctrlFieldEnableMask)
	}
}

type RegisterLutctrlFieldFiltselEnumType uint8

const (
	// RegisterLutctrlFieldFiltselEnumDisable Filter disabled
	RegisterLutctrlFieldFiltselEnumDisable RegisterLutctrlFieldFiltselEnumType = 0x0

	// RegisterLutctrlFieldFiltselEnumSynch Synchronizer enabled
	RegisterLutctrlFieldFiltselEnumSynch RegisterLutctrlFieldFiltselEnumType = 0x1

	// RegisterLutctrlFieldFiltselEnumFilter Filter enabled
	RegisterLutctrlFieldFiltselEnumFilter RegisterLutctrlFieldFiltselEnumType = 0x2

	RegisterLutctrlFieldFiltselShift = 4
	RegisterLutctrlFieldFiltselMask  = 0x30
)

// GetFiltsel Filter Selection
func (r *RegisterLutctrlType) GetFiltsel() RegisterLutctrlFieldFiltselEnumType {
	return RegisterLutctrlFieldFiltselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterLutctrlFieldFiltselMask) >> RegisterLutctrlFieldFiltselShift)
}

// SetFiltsel Filter Selection
func (r *RegisterLutctrlType) SetFiltsel(value RegisterLutctrlFieldFiltselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLutctrlFieldFiltselMask)|(uint32(value)<<RegisterLutctrlFieldFiltselShift))
}

const (
	RegisterLutctrlFieldEdgeselShift = 7
	RegisterLutctrlFieldEdgeselMask  = 0x80
)

// GetEdgesel Edge Selection
func (r *RegisterLutctrlType) GetEdgesel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLutctrlFieldEdgeselMask) != 0
}

// SetEdgesel Edge Selection
func (r *RegisterLutctrlType) SetEdgesel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLutctrlFieldEdgeselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLutctrlFieldEdgeselMask)
	}
}

type RegisterLutctrlFieldInsel0EnumType uint8

const (
	// RegisterLutctrlFieldInsel0EnumMask Masked input
	RegisterLutctrlFieldInsel0EnumMask RegisterLutctrlFieldInsel0EnumType = 0x0

	// RegisterLutctrlFieldInsel0EnumFeedback Feedback input source
	RegisterLutctrlFieldInsel0EnumFeedback RegisterLutctrlFieldInsel0EnumType = 0x1

	// RegisterLutctrlFieldInsel0EnumLink Linked LUT input source
	RegisterLutctrlFieldInsel0EnumLink RegisterLutctrlFieldInsel0EnumType = 0x2

	// RegisterLutctrlFieldInsel0EnumEvent Event input source
	RegisterLutctrlFieldInsel0EnumEvent RegisterLutctrlFieldInsel0EnumType = 0x3

	// RegisterLutctrlFieldInsel0EnumIo I/O pin input source
	RegisterLutctrlFieldInsel0EnumIo RegisterLutctrlFieldInsel0EnumType = 0x4

	// RegisterLutctrlFieldInsel0EnumAc AC input source
	RegisterLutctrlFieldInsel0EnumAc RegisterLutctrlFieldInsel0EnumType = 0x5

	// RegisterLutctrlFieldInsel0EnumTc TC input source
	RegisterLutctrlFieldInsel0EnumTc RegisterLutctrlFieldInsel0EnumType = 0x6

	// RegisterLutctrlFieldInsel0EnumAlttc Alternate TC input source
	RegisterLutctrlFieldInsel0EnumAlttc RegisterLutctrlFieldInsel0EnumType = 0x7

	// RegisterLutctrlFieldInsel0EnumTcc TCC input source
	RegisterLutctrlFieldInsel0EnumTcc RegisterLutctrlFieldInsel0EnumType = 0x8

	// RegisterLutctrlFieldInsel0EnumSercom SERCOM input source
	RegisterLutctrlFieldInsel0EnumSercom RegisterLutctrlFieldInsel0EnumType = 0x9

	RegisterLutctrlFieldInsel0Shift = 8
	RegisterLutctrlFieldInsel0Mask  = 0xf00
)

// GetInsel0 Input Selection 0
func (r *RegisterLutctrlType) GetInsel0() RegisterLutctrlFieldInsel0EnumType {
	return RegisterLutctrlFieldInsel0EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterLutctrlFieldInsel0Mask) >> RegisterLutctrlFieldInsel0Shift)
}

// SetInsel0 Input Selection 0
func (r *RegisterLutctrlType) SetInsel0(value RegisterLutctrlFieldInsel0EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLutctrlFieldInsel0Mask)|(uint32(value)<<RegisterLutctrlFieldInsel0Shift))
}

type RegisterLutctrlFieldInsel1EnumType uint8

const (
	// RegisterLutctrlFieldInsel1EnumMask Masked input
	RegisterLutctrlFieldInsel1EnumMask RegisterLutctrlFieldInsel1EnumType = 0x0

	// RegisterLutctrlFieldInsel1EnumFeedback Feedback input source
	RegisterLutctrlFieldInsel1EnumFeedback RegisterLutctrlFieldInsel1EnumType = 0x1

	// RegisterLutctrlFieldInsel1EnumLink Linked LUT input source
	RegisterLutctrlFieldInsel1EnumLink RegisterLutctrlFieldInsel1EnumType = 0x2

	// RegisterLutctrlFieldInsel1EnumEvent Event input source
	RegisterLutctrlFieldInsel1EnumEvent RegisterLutctrlFieldInsel1EnumType = 0x3

	// RegisterLutctrlFieldInsel1EnumIo I/O pin input source
	RegisterLutctrlFieldInsel1EnumIo RegisterLutctrlFieldInsel1EnumType = 0x4

	// RegisterLutctrlFieldInsel1EnumAc AC input source
	RegisterLutctrlFieldInsel1EnumAc RegisterLutctrlFieldInsel1EnumType = 0x5

	// RegisterLutctrlFieldInsel1EnumTc TC input source
	RegisterLutctrlFieldInsel1EnumTc RegisterLutctrlFieldInsel1EnumType = 0x6

	// RegisterLutctrlFieldInsel1EnumAlttc Alternate TC input source
	RegisterLutctrlFieldInsel1EnumAlttc RegisterLutctrlFieldInsel1EnumType = 0x7

	// RegisterLutctrlFieldInsel1EnumTcc TCC input source
	RegisterLutctrlFieldInsel1EnumTcc RegisterLutctrlFieldInsel1EnumType = 0x8

	// RegisterLutctrlFieldInsel1EnumSercom SERCOM input source
	RegisterLutctrlFieldInsel1EnumSercom RegisterLutctrlFieldInsel1EnumType = 0x9

	RegisterLutctrlFieldInsel1Shift = 12
	RegisterLutctrlFieldInsel1Mask  = 0xf000
)

// GetInsel1 Input Selection 1
func (r *RegisterLutctrlType) GetInsel1() RegisterLutctrlFieldInsel1EnumType {
	return RegisterLutctrlFieldInsel1EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterLutctrlFieldInsel1Mask) >> RegisterLutctrlFieldInsel1Shift)
}

// SetInsel1 Input Selection 1
func (r *RegisterLutctrlType) SetInsel1(value RegisterLutctrlFieldInsel1EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLutctrlFieldInsel1Mask)|(uint32(value)<<RegisterLutctrlFieldInsel1Shift))
}

type RegisterLutctrlFieldInsel2EnumType uint8

const (
	// RegisterLutctrlFieldInsel2EnumMask Masked input
	RegisterLutctrlFieldInsel2EnumMask RegisterLutctrlFieldInsel2EnumType = 0x0

	// RegisterLutctrlFieldInsel2EnumFeedback Feedback input source
	RegisterLutctrlFieldInsel2EnumFeedback RegisterLutctrlFieldInsel2EnumType = 0x1

	// RegisterLutctrlFieldInsel2EnumLink Linked LUT input source
	RegisterLutctrlFieldInsel2EnumLink RegisterLutctrlFieldInsel2EnumType = 0x2

	// RegisterLutctrlFieldInsel2EnumEvent Event input source
	RegisterLutctrlFieldInsel2EnumEvent RegisterLutctrlFieldInsel2EnumType = 0x3

	// RegisterLutctrlFieldInsel2EnumIo I/O pin input source
	RegisterLutctrlFieldInsel2EnumIo RegisterLutctrlFieldInsel2EnumType = 0x4

	// RegisterLutctrlFieldInsel2EnumAc AC input source
	RegisterLutctrlFieldInsel2EnumAc RegisterLutctrlFieldInsel2EnumType = 0x5

	// RegisterLutctrlFieldInsel2EnumTc TC input source
	RegisterLutctrlFieldInsel2EnumTc RegisterLutctrlFieldInsel2EnumType = 0x6

	// RegisterLutctrlFieldInsel2EnumAlttc Alternate TC input source
	RegisterLutctrlFieldInsel2EnumAlttc RegisterLutctrlFieldInsel2EnumType = 0x7

	// RegisterLutctrlFieldInsel2EnumTcc TCC input source
	RegisterLutctrlFieldInsel2EnumTcc RegisterLutctrlFieldInsel2EnumType = 0x8

	// RegisterLutctrlFieldInsel2EnumSercom SERCOM input source
	RegisterLutctrlFieldInsel2EnumSercom RegisterLutctrlFieldInsel2EnumType = 0x9

	RegisterLutctrlFieldInsel2Shift = 16
	RegisterLutctrlFieldInsel2Mask  = 0xf0000
)

// GetInsel2 Input Selection 2
func (r *RegisterLutctrlType) GetInsel2() RegisterLutctrlFieldInsel2EnumType {
	return RegisterLutctrlFieldInsel2EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterLutctrlFieldInsel2Mask) >> RegisterLutctrlFieldInsel2Shift)
}

// SetInsel2 Input Selection 2
func (r *RegisterLutctrlType) SetInsel2(value RegisterLutctrlFieldInsel2EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLutctrlFieldInsel2Mask)|(uint32(value)<<RegisterLutctrlFieldInsel2Shift))
}

const (
	RegisterLutctrlFieldInveiShift = 20
	RegisterLutctrlFieldInveiMask  = 0x100000
)

// GetInvei Inverted Event Input Enable
func (r *RegisterLutctrlType) GetInvei() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLutctrlFieldInveiMask) != 0
}

// SetInvei Inverted Event Input Enable
func (r *RegisterLutctrlType) SetInvei(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLutctrlFieldInveiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLutctrlFieldInveiMask)
	}
}

const (
	RegisterLutctrlFieldLuteiShift = 21
	RegisterLutctrlFieldLuteiMask  = 0x200000
)

// GetLutei LUT Event Input Enable
func (r *RegisterLutctrlType) GetLutei() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLutctrlFieldLuteiMask) != 0
}

// SetLutei LUT Event Input Enable
func (r *RegisterLutctrlType) SetLutei(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLutctrlFieldLuteiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLutctrlFieldLuteiMask)
	}
}

const (
	RegisterLutctrlFieldLuteoShift = 22
	RegisterLutctrlFieldLuteoMask  = 0x400000
)

// GetLuteo LUT Event Output Enable
func (r *RegisterLutctrlType) GetLuteo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLutctrlFieldLuteoMask) != 0
}

// SetLuteo LUT Event Output Enable
func (r *RegisterLutctrlType) SetLuteo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLutctrlFieldLuteoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLutctrlFieldLuteoMask)
	}
}

const (
	RegisterLutctrlFieldTruthShift = 24
	RegisterLutctrlFieldTruthMask  = 0xff000000
)

// GetTruth Truth Value
func (r *RegisterLutctrlType) GetTruth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLutctrlFieldTruthMask) >> RegisterLutctrlFieldTruthShift)
}

// SetTruth Truth Value
func (r *RegisterLutctrlType) SetTruth(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLutctrlFieldTruthMask)|(uint32(value)<<RegisterLutctrlFieldTruthShift))
}
