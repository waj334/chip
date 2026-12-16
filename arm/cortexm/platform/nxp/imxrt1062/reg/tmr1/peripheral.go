//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package tmr1

import (
	"unsafe"
	"volatile"
)

var (
	Tmr1 = (*_tmr1)(unsafe.Pointer(uintptr(0x401dc000)))
	Tmr2 = (*_tmr1)(unsafe.Pointer(uintptr(0x401e0000)))
	Tmr3 = (*_tmr1)(unsafe.Pointer(uintptr(0x401e4000)))
	Tmr4 = (*_tmr1)(unsafe.Pointer(uintptr(0x401e8000)))
)

type _tmr1 struct {
	Comp10  RegisterComp10Type
	Comp20  RegisterComp20Type
	Capt0   RegisterCapt0Type
	Load0   RegisterLoad0Type
	Hold0   RegisterHold0Type
	Cntr0   RegisterCntr0Type
	Ctrl0   RegisterCtrl0Type
	Sctrl0  RegisterSctrl0Type
	Cmpld10 RegisterCmpld10Type
	Cmpld20 RegisterCmpld20Type
	Csctrl0 RegisterCsctrl0Type
	Filt0   RegisterFilt0Type
	Dma0    RegisterDma0Type
	_       [4]byte
	Enbl    RegisterEnblType
	Comp11  RegisterComp11Type
	Comp21  RegisterComp21Type
	Capt1   RegisterCapt1Type
	Load1   RegisterLoad1Type
	Hold1   RegisterHold1Type
	Cntr1   RegisterCntr1Type
	Ctrl1   RegisterCtrl1Type
	Sctrl1  RegisterSctrl1Type
	Cmpld11 RegisterCmpld11Type
	Cmpld21 RegisterCmpld21Type
	Csctrl1 RegisterCsctrl1Type
	Filt1   RegisterFilt1Type
	Dma1    RegisterDma1Type
	_       [6]byte
	Comp12  RegisterComp12Type
	Comp22  RegisterComp22Type
	Capt2   RegisterCapt2Type
	Load2   RegisterLoad2Type
	Hold2   RegisterHold2Type
	Cntr2   RegisterCntr2Type
	Ctrl2   RegisterCtrl2Type
	Sctrl2  RegisterSctrl2Type
	Cmpld12 RegisterCmpld12Type
	Cmpld22 RegisterCmpld22Type
	Csctrl2 RegisterCsctrl2Type
	Filt2   RegisterFilt2Type
	Dma2    RegisterDma2Type
	_       [6]byte
	Comp13  RegisterComp13Type
	Comp23  RegisterComp23Type
	Capt3   RegisterCapt3Type
	Load3   RegisterLoad3Type
	Hold3   RegisterHold3Type
	Cntr3   RegisterCntr3Type
	Ctrl3   RegisterCtrl3Type
	Sctrl3  RegisterSctrl3Type
	Cmpld13 RegisterCmpld13Type
	Cmpld23 RegisterCmpld23Type
	Csctrl3 RegisterCsctrl3Type
	Filt3   RegisterFilt3Type
	Dma3    RegisterDma3Type
}

// RegisterComp10Type Timer Channel Compare Register 1
type RegisterComp10Type uint16

func (r *RegisterComp10Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterComp10Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterComp10Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterComp10Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterComp10Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterComp10FieldComparison1Shift = 0
	RegisterComp10FieldComparison1Mask  = 0xffff
)

// GetComparison1 Comparison Value 1
func (r *RegisterComp10Type) GetComparison1() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterComp10FieldComparison1Mask) >> RegisterComp10FieldComparison1Shift)
}

// SetComparison1 Comparison Value 1
func (r *RegisterComp10Type) SetComparison1(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterComp10FieldComparison1Mask)|(uint16(value)<<RegisterComp10FieldComparison1Shift))
}

// RegisterComp20Type Timer Channel Compare Register 2
type RegisterComp20Type uint16

func (r *RegisterComp20Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterComp20Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterComp20Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterComp20Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterComp20Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterComp20FieldComparison2Shift = 0
	RegisterComp20FieldComparison2Mask  = 0xffff
)

// GetComparison2 Comparison Value 2
func (r *RegisterComp20Type) GetComparison2() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterComp20FieldComparison2Mask) >> RegisterComp20FieldComparison2Shift)
}

// SetComparison2 Comparison Value 2
func (r *RegisterComp20Type) SetComparison2(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterComp20FieldComparison2Mask)|(uint16(value)<<RegisterComp20FieldComparison2Shift))
}

// RegisterCapt0Type Timer Channel Capture Register
type RegisterCapt0Type uint16

func (r *RegisterCapt0Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterCapt0Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterCapt0Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterCapt0Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterCapt0Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterCapt0FieldCaptureShift = 0
	RegisterCapt0FieldCaptureMask  = 0xffff
)

// GetCapture Capture Value
func (r *RegisterCapt0Type) GetCapture() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterCapt0FieldCaptureMask) >> RegisterCapt0FieldCaptureShift)
}

// SetCapture Capture Value
func (r *RegisterCapt0Type) SetCapture(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCapt0FieldCaptureMask)|(uint16(value)<<RegisterCapt0FieldCaptureShift))
}

// RegisterLoad0Type Timer Channel Load Register
type RegisterLoad0Type uint16

func (r *RegisterLoad0Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterLoad0Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterLoad0Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterLoad0Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterLoad0Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterLoad0FieldLoadShift = 0
	RegisterLoad0FieldLoadMask  = 0xffff
)

// GetLoad Timer Load Register
func (r *RegisterLoad0Type) GetLoad() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterLoad0FieldLoadMask) >> RegisterLoad0FieldLoadShift)
}

// SetLoad Timer Load Register
func (r *RegisterLoad0Type) SetLoad(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterLoad0FieldLoadMask)|(uint16(value)<<RegisterLoad0FieldLoadShift))
}

// RegisterHold0Type Timer Channel Hold Register
type RegisterHold0Type uint16

func (r *RegisterHold0Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterHold0Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterHold0Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterHold0Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterHold0Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterHold0FieldHoldShift = 0
	RegisterHold0FieldHoldMask  = 0xffff
)

// GetHold This read/write register stores the counter's values of specific channels whenever any of the four counters within a module is read
func (r *RegisterHold0Type) GetHold() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterHold0FieldHoldMask) >> RegisterHold0FieldHoldShift)
}

// SetHold This read/write register stores the counter's values of specific channels whenever any of the four counters within a module is read
func (r *RegisterHold0Type) SetHold(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterHold0FieldHoldMask)|(uint16(value)<<RegisterHold0FieldHoldShift))
}

// RegisterCntr0Type Timer Channel Counter Register
type RegisterCntr0Type uint16

func (r *RegisterCntr0Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterCntr0Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterCntr0Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterCntr0Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterCntr0Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterCntr0FieldCounterShift = 0
	RegisterCntr0FieldCounterMask  = 0xffff
)

// GetCounter This read/write register is the counter for the corresponding channel in a timer module.
func (r *RegisterCntr0Type) GetCounter() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterCntr0FieldCounterMask) >> RegisterCntr0FieldCounterShift)
}

// SetCounter This read/write register is the counter for the corresponding channel in a timer module.
func (r *RegisterCntr0Type) SetCounter(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCntr0FieldCounterMask)|(uint16(value)<<RegisterCntr0FieldCounterShift))
}

// RegisterCtrl0Type Timer Channel Control Register
type RegisterCtrl0Type uint16

func (r *RegisterCtrl0Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterCtrl0Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterCtrl0Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterCtrl0Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterCtrl0Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterCtrl0FieldOutmodeEnumType uint8

const (
	// RegisterCtrl0FieldOutmodeEnumOutmode_0 Asserted while counter is active
	RegisterCtrl0FieldOutmodeEnumOutmode_0 RegisterCtrl0FieldOutmodeEnumType = 0x0

	// RegisterCtrl0FieldOutmodeEnumOutmode_1 Clear OFLAG output on successful compare
	RegisterCtrl0FieldOutmodeEnumOutmode_1 RegisterCtrl0FieldOutmodeEnumType = 0x1

	// RegisterCtrl0FieldOutmodeEnumOutmode_2 Set OFLAG output on successful compare
	RegisterCtrl0FieldOutmodeEnumOutmode_2 RegisterCtrl0FieldOutmodeEnumType = 0x2

	// RegisterCtrl0FieldOutmodeEnumOutmode_3 Toggle OFLAG output on successful compare
	RegisterCtrl0FieldOutmodeEnumOutmode_3 RegisterCtrl0FieldOutmodeEnumType = 0x3

	// RegisterCtrl0FieldOutmodeEnumOutmode_4 Toggle OFLAG output using alternating compare registers
	RegisterCtrl0FieldOutmodeEnumOutmode_4 RegisterCtrl0FieldOutmodeEnumType = 0x4

	// RegisterCtrl0FieldOutmodeEnumOutmode_5 Set on compare, cleared on secondary source input edge
	RegisterCtrl0FieldOutmodeEnumOutmode_5 RegisterCtrl0FieldOutmodeEnumType = 0x5

	// RegisterCtrl0FieldOutmodeEnumOutmode_6 Set on compare, cleared on counter rollover
	RegisterCtrl0FieldOutmodeEnumOutmode_6 RegisterCtrl0FieldOutmodeEnumType = 0x6

	// RegisterCtrl0FieldOutmodeEnumOutmode_7 Enable gated clock output while counter is active
	RegisterCtrl0FieldOutmodeEnumOutmode_7 RegisterCtrl0FieldOutmodeEnumType = 0x7

	RegisterCtrl0FieldOutmodeShift = 0
	RegisterCtrl0FieldOutmodeMask  = 0x7
)

// GetOutmode Output Mode
func (r *RegisterCtrl0Type) GetOutmode() RegisterCtrl0FieldOutmodeEnumType {
	return RegisterCtrl0FieldOutmodeEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCtrl0FieldOutmodeMask) >> RegisterCtrl0FieldOutmodeShift)
}

// SetOutmode Output Mode
func (r *RegisterCtrl0Type) SetOutmode(value RegisterCtrl0FieldOutmodeEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCtrl0FieldOutmodeMask)|(uint16(value)<<RegisterCtrl0FieldOutmodeShift))
}

type RegisterCtrl0FieldCoinitEnumType bool

const (
	// RegisterCtrl0FieldCoinitEnumCoinit_0 Co-channel counter/timers cannot force a re-initialization of this counter/timer
	RegisterCtrl0FieldCoinitEnumCoinit_0 RegisterCtrl0FieldCoinitEnumType = false

	// RegisterCtrl0FieldCoinitEnumCoinit_1 Co-channel counter/timers may force a re-initialization of this counter/timer
	RegisterCtrl0FieldCoinitEnumCoinit_1 RegisterCtrl0FieldCoinitEnumType = true

	RegisterCtrl0FieldCoinitShift = 3
	RegisterCtrl0FieldCoinitMask  = 0x8
)

// GetCoinit Co-Channel Initialization
func (r *RegisterCtrl0Type) GetCoinit() RegisterCtrl0FieldCoinitEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrl0FieldCoinitMask) != 0
}

// SetCoinit Co-Channel Initialization
func (r *RegisterCtrl0Type) SetCoinit(value RegisterCtrl0FieldCoinitEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrl0FieldCoinitMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrl0FieldCoinitMask)
	}
}

type RegisterCtrl0FieldDirEnumType bool

const (
	// RegisterCtrl0FieldDirEnumDir_0 Count up.
	RegisterCtrl0FieldDirEnumDir_0 RegisterCtrl0FieldDirEnumType = false

	// RegisterCtrl0FieldDirEnumDir_1 Count down.
	RegisterCtrl0FieldDirEnumDir_1 RegisterCtrl0FieldDirEnumType = true

	RegisterCtrl0FieldDirShift = 4
	RegisterCtrl0FieldDirMask  = 0x10
)

// GetDir Count Direction
func (r *RegisterCtrl0Type) GetDir() RegisterCtrl0FieldDirEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrl0FieldDirMask) != 0
}

// SetDir Count Direction
func (r *RegisterCtrl0Type) SetDir(value RegisterCtrl0FieldDirEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrl0FieldDirMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrl0FieldDirMask)
	}
}

type RegisterCtrl0FieldLengthEnumType bool

const (
	// RegisterCtrl0FieldLengthEnumLength_0 Count until roll over at $FFFF and continue from $0000.
	RegisterCtrl0FieldLengthEnumLength_0 RegisterCtrl0FieldLengthEnumType = false

	// RegisterCtrl0FieldLengthEnumLength_1 Count until compare, then re-initialize. If counting up, a successful compare occurs when the counter reaches a COMP1 value. If counting down, a successful compare occurs when the counter reaches a COMP2 value. When output mode $4 is used, alternating values of COMP1 and COMP2 are used to generate successful comparisons. For example, the counter counts until a COMP1 value is reached, re-initializes, counts until COMP2 value is reached, re-initializes, counts until COMP1 value is reached, and so on.
	RegisterCtrl0FieldLengthEnumLength_1 RegisterCtrl0FieldLengthEnumType = true

	RegisterCtrl0FieldLengthShift = 5
	RegisterCtrl0FieldLengthMask  = 0x20
)

// GetLength Count Length
func (r *RegisterCtrl0Type) GetLength() RegisterCtrl0FieldLengthEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrl0FieldLengthMask) != 0
}

// SetLength Count Length
func (r *RegisterCtrl0Type) SetLength(value RegisterCtrl0FieldLengthEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrl0FieldLengthMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrl0FieldLengthMask)
	}
}

type RegisterCtrl0FieldOnceEnumType bool

const (
	// RegisterCtrl0FieldOnceEnumOnce_0 Count repeatedly.
	RegisterCtrl0FieldOnceEnumOnce_0 RegisterCtrl0FieldOnceEnumType = false

	// RegisterCtrl0FieldOnceEnumOnce_1 Count until compare and then stop. If counting up, a successful compare occurs when the counter reaches a COMP1 value. If counting down, a successful compare occurs when the counter reaches a COMP2 value. When output mode $4 is used, the counter re-initializes after reaching the COMP1 value, continues to count to the COMP2 value, and then stops.
	RegisterCtrl0FieldOnceEnumOnce_1 RegisterCtrl0FieldOnceEnumType = true

	RegisterCtrl0FieldOnceShift = 6
	RegisterCtrl0FieldOnceMask  = 0x40
)

// GetOnce Count Once
func (r *RegisterCtrl0Type) GetOnce() RegisterCtrl0FieldOnceEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrl0FieldOnceMask) != 0
}

// SetOnce Count Once
func (r *RegisterCtrl0Type) SetOnce(value RegisterCtrl0FieldOnceEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrl0FieldOnceMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrl0FieldOnceMask)
	}
}

type RegisterCtrl0FieldScsEnumType uint8

const (
	// RegisterCtrl0FieldScsEnumScs_0 Counter 0 input pin
	RegisterCtrl0FieldScsEnumScs_0 RegisterCtrl0FieldScsEnumType = 0x0

	// RegisterCtrl0FieldScsEnumScs_1 Counter 1 input pin
	RegisterCtrl0FieldScsEnumScs_1 RegisterCtrl0FieldScsEnumType = 0x1

	// RegisterCtrl0FieldScsEnumScs_2 Counter 2 input pin
	RegisterCtrl0FieldScsEnumScs_2 RegisterCtrl0FieldScsEnumType = 0x2

	// RegisterCtrl0FieldScsEnumScs_3 Counter 3 input pin
	RegisterCtrl0FieldScsEnumScs_3 RegisterCtrl0FieldScsEnumType = 0x3

	RegisterCtrl0FieldScsShift = 7
	RegisterCtrl0FieldScsMask  = 0x180
)

// GetScs Secondary Count Source
func (r *RegisterCtrl0Type) GetScs() RegisterCtrl0FieldScsEnumType {
	return RegisterCtrl0FieldScsEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCtrl0FieldScsMask) >> RegisterCtrl0FieldScsShift)
}

// SetScs Secondary Count Source
func (r *RegisterCtrl0Type) SetScs(value RegisterCtrl0FieldScsEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCtrl0FieldScsMask)|(uint16(value)<<RegisterCtrl0FieldScsShift))
}

type RegisterCtrl0FieldPcsEnumType uint8

const (
	// RegisterCtrl0FieldPcsEnumPcs_0 Counter 0 input pin
	RegisterCtrl0FieldPcsEnumPcs_0 RegisterCtrl0FieldPcsEnumType = 0x0

	// RegisterCtrl0FieldPcsEnumPcs_1 Counter 1 input pin
	RegisterCtrl0FieldPcsEnumPcs_1 RegisterCtrl0FieldPcsEnumType = 0x1

	// RegisterCtrl0FieldPcsEnumPcs_2 Counter 2 input pin
	RegisterCtrl0FieldPcsEnumPcs_2 RegisterCtrl0FieldPcsEnumType = 0x2

	// RegisterCtrl0FieldPcsEnumPcs_3 Counter 3 input pin
	RegisterCtrl0FieldPcsEnumPcs_3 RegisterCtrl0FieldPcsEnumType = 0x3

	// RegisterCtrl0FieldPcsEnumPcs_4 Counter 0 output
	RegisterCtrl0FieldPcsEnumPcs_4 RegisterCtrl0FieldPcsEnumType = 0x4

	// RegisterCtrl0FieldPcsEnumPcs_5 Counter 1 output
	RegisterCtrl0FieldPcsEnumPcs_5 RegisterCtrl0FieldPcsEnumType = 0x5

	// RegisterCtrl0FieldPcsEnumPcs_6 Counter 2 output
	RegisterCtrl0FieldPcsEnumPcs_6 RegisterCtrl0FieldPcsEnumType = 0x6

	// RegisterCtrl0FieldPcsEnumPcs_7 Counter 3 output
	RegisterCtrl0FieldPcsEnumPcs_7 RegisterCtrl0FieldPcsEnumType = 0x7

	// RegisterCtrl0FieldPcsEnumPcs_8 IP bus clock divide by 1 prescaler
	RegisterCtrl0FieldPcsEnumPcs_8 RegisterCtrl0FieldPcsEnumType = 0x8

	// RegisterCtrl0FieldPcsEnumPcs_9 IP bus clock divide by 2 prescaler
	RegisterCtrl0FieldPcsEnumPcs_9 RegisterCtrl0FieldPcsEnumType = 0x9

	// RegisterCtrl0FieldPcsEnumPcs_10 IP bus clock divide by 4 prescaler
	RegisterCtrl0FieldPcsEnumPcs_10 RegisterCtrl0FieldPcsEnumType = 0xa

	// RegisterCtrl0FieldPcsEnumPcs_11 IP bus clock divide by 8 prescaler
	RegisterCtrl0FieldPcsEnumPcs_11 RegisterCtrl0FieldPcsEnumType = 0xb

	// RegisterCtrl0FieldPcsEnumPcs_12 IP bus clock divide by 16 prescaler
	RegisterCtrl0FieldPcsEnumPcs_12 RegisterCtrl0FieldPcsEnumType = 0xc

	// RegisterCtrl0FieldPcsEnumPcs_13 IP bus clock divide by 32 prescaler
	RegisterCtrl0FieldPcsEnumPcs_13 RegisterCtrl0FieldPcsEnumType = 0xd

	// RegisterCtrl0FieldPcsEnumPcs_14 IP bus clock divide by 64 prescaler
	RegisterCtrl0FieldPcsEnumPcs_14 RegisterCtrl0FieldPcsEnumType = 0xe

	// RegisterCtrl0FieldPcsEnumPcs_15 IP bus clock divide by 128 prescaler
	RegisterCtrl0FieldPcsEnumPcs_15 RegisterCtrl0FieldPcsEnumType = 0xf

	RegisterCtrl0FieldPcsShift = 9
	RegisterCtrl0FieldPcsMask  = 0x1e00
)

// GetPcs Primary Count Source
func (r *RegisterCtrl0Type) GetPcs() RegisterCtrl0FieldPcsEnumType {
	return RegisterCtrl0FieldPcsEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCtrl0FieldPcsMask) >> RegisterCtrl0FieldPcsShift)
}

// SetPcs Primary Count Source
func (r *RegisterCtrl0Type) SetPcs(value RegisterCtrl0FieldPcsEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCtrl0FieldPcsMask)|(uint16(value)<<RegisterCtrl0FieldPcsShift))
}

type RegisterCtrl0FieldCmEnumType uint8

const (
	// RegisterCtrl0FieldCmEnumCm_0 No operation
	RegisterCtrl0FieldCmEnumCm_0 RegisterCtrl0FieldCmEnumType = 0x0

	// RegisterCtrl0FieldCmEnumCm_1 Count rising edges of primary sourceRising edges are counted only when SCTRL[IPS] = 0. Falling edges are counted when SCTRL[IPS] = 1. If the primary count source is IP bus clock divide by 1, only rising edges are counted regardless of the value of SCTRL[IPS].
	RegisterCtrl0FieldCmEnumCm_1 RegisterCtrl0FieldCmEnumType = 0x1

	// RegisterCtrl0FieldCmEnumCm_2 Count rising and falling edges of primary sourceIP bus clock divide by 1 cannot be used as a primary count source in edge count mode.
	RegisterCtrl0FieldCmEnumCm_2 RegisterCtrl0FieldCmEnumType = 0x2

	// RegisterCtrl0FieldCmEnumCm_3 Count rising edges of primary source while secondary input high active
	RegisterCtrl0FieldCmEnumCm_3 RegisterCtrl0FieldCmEnumType = 0x3

	// RegisterCtrl0FieldCmEnumCm_4 Quadrature count mode, uses primary and secondary sources
	RegisterCtrl0FieldCmEnumCm_4 RegisterCtrl0FieldCmEnumType = 0x4

	// RegisterCtrl0FieldCmEnumCm_5 Count rising edges of primary source; secondary source specifies directionRising edges are counted only when SCTRL[IPS] = 0. Falling edges are counted when SCTRL[IPS] = 1.
	RegisterCtrl0FieldCmEnumCm_5 RegisterCtrl0FieldCmEnumType = 0x5

	// RegisterCtrl0FieldCmEnumCm_6 Edge of secondary source triggers primary count until compare
	RegisterCtrl0FieldCmEnumCm_6 RegisterCtrl0FieldCmEnumType = 0x6

	// RegisterCtrl0FieldCmEnumCm_7 Cascaded counter mode (up/down)The primary count source must be set to one of the counter outputs.
	RegisterCtrl0FieldCmEnumCm_7 RegisterCtrl0FieldCmEnumType = 0x7

	RegisterCtrl0FieldCmShift = 13
	RegisterCtrl0FieldCmMask  = 0xe000
)

// GetCm Count Mode
func (r *RegisterCtrl0Type) GetCm() RegisterCtrl0FieldCmEnumType {
	return RegisterCtrl0FieldCmEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCtrl0FieldCmMask) >> RegisterCtrl0FieldCmShift)
}

// SetCm Count Mode
func (r *RegisterCtrl0Type) SetCm(value RegisterCtrl0FieldCmEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCtrl0FieldCmMask)|(uint16(value)<<RegisterCtrl0FieldCmShift))
}

// RegisterSctrl0Type Timer Channel Status and Control Register
type RegisterSctrl0Type uint16

func (r *RegisterSctrl0Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSctrl0Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSctrl0Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSctrl0Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSctrl0Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterSctrl0FieldOenEnumType bool

const (
	// RegisterSctrl0FieldOenEnumOen_0 The external pin is configured as an input.
	RegisterSctrl0FieldOenEnumOen_0 RegisterSctrl0FieldOenEnumType = false

	// RegisterSctrl0FieldOenEnumOen_1 The OFLAG output signal is driven on the external pin. Other timer groups using this external pin as their input see the driven value. The polarity of the signal is determined by OPS.
	RegisterSctrl0FieldOenEnumOen_1 RegisterSctrl0FieldOenEnumType = true

	RegisterSctrl0FieldOenShift = 0
	RegisterSctrl0FieldOenMask  = 0x1
)

// GetOen Output Enable
func (r *RegisterSctrl0Type) GetOen() RegisterSctrl0FieldOenEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl0FieldOenMask) != 0
}

// SetOen Output Enable
func (r *RegisterSctrl0Type) SetOen(value RegisterSctrl0FieldOenEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSctrl0FieldOenMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSctrl0FieldOenMask)
	}
}

type RegisterSctrl0FieldOpsEnumType bool

const (
	// RegisterSctrl0FieldOpsEnumOps_0 True polarity.
	RegisterSctrl0FieldOpsEnumOps_0 RegisterSctrl0FieldOpsEnumType = false

	// RegisterSctrl0FieldOpsEnumOps_1 Inverted polarity.
	RegisterSctrl0FieldOpsEnumOps_1 RegisterSctrl0FieldOpsEnumType = true

	RegisterSctrl0FieldOpsShift = 1
	RegisterSctrl0FieldOpsMask  = 0x2
)

// GetOps Output Polarity Select
func (r *RegisterSctrl0Type) GetOps() RegisterSctrl0FieldOpsEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl0FieldOpsMask) != 0
}

// SetOps Output Polarity Select
func (r *RegisterSctrl0Type) SetOps(value RegisterSctrl0FieldOpsEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSctrl0FieldOpsMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSctrl0FieldOpsMask)
	}
}

const (
	RegisterSctrl0FieldForceShift = 2
	RegisterSctrl0FieldForceMask  = 0x4
)

// GetForce Force OFLAG Output
func (r *RegisterSctrl0Type) GetForce() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl0FieldForceMask) != 0
}

// SetForce Force OFLAG Output
func (r *RegisterSctrl0Type) SetForce(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSctrl0FieldForceMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSctrl0FieldForceMask)
	}
}

const (
	RegisterSctrl0FieldValShift = 3
	RegisterSctrl0FieldValMask  = 0x8
)

// GetVal Forced OFLAG Value
func (r *RegisterSctrl0Type) GetVal() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl0FieldValMask) != 0
}

// SetVal Forced OFLAG Value
func (r *RegisterSctrl0Type) SetVal(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSctrl0FieldValMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSctrl0FieldValMask)
	}
}

const (
	RegisterSctrl0FieldEeofShift = 4
	RegisterSctrl0FieldEeofMask  = 0x10
)

// GetEeof Enable External OFLAG Force
func (r *RegisterSctrl0Type) GetEeof() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl0FieldEeofMask) != 0
}

// SetEeof Enable External OFLAG Force
func (r *RegisterSctrl0Type) SetEeof(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSctrl0FieldEeofMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSctrl0FieldEeofMask)
	}
}

const (
	RegisterSctrl0FieldMstrShift = 5
	RegisterSctrl0FieldMstrMask  = 0x20
)

// GetMstr Master Mode
func (r *RegisterSctrl0Type) GetMstr() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl0FieldMstrMask) != 0
}

// SetMstr Master Mode
func (r *RegisterSctrl0Type) SetMstr(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSctrl0FieldMstrMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSctrl0FieldMstrMask)
	}
}

type RegisterSctrl0FieldCapture_modeEnumType uint8

const (
	// RegisterSctrl0FieldCapturemodeEnumCapture_mode_0 Capture function is disabled
	RegisterSctrl0FieldCapturemodeEnumCapture_mode_0 RegisterSctrl0FieldCapture_modeEnumType = 0x0

	// RegisterSctrl0FieldCapturemodeEnumCapture_mode_1 Load capture register on rising edge (when IPS=0) or falling edge (when IPS=1) of input
	RegisterSctrl0FieldCapturemodeEnumCapture_mode_1 RegisterSctrl0FieldCapture_modeEnumType = 0x1

	// RegisterSctrl0FieldCapturemodeEnumCapture_mode_2 Load capture register on falling edge (when IPS=0) or rising edge (when IPS=1) of input
	RegisterSctrl0FieldCapturemodeEnumCapture_mode_2 RegisterSctrl0FieldCapture_modeEnumType = 0x2

	// RegisterSctrl0FieldCapturemodeEnumCapture_mode_3 Load capture register on both edges of input
	RegisterSctrl0FieldCapturemodeEnumCapture_mode_3 RegisterSctrl0FieldCapture_modeEnumType = 0x3

	RegisterSctrl0FieldCapturemodeShift = 6
	RegisterSctrl0FieldCapturemodeMask  = 0xc0
)

// GetCapturemode Input Capture Mode
func (r *RegisterSctrl0Type) GetCapturemode() RegisterSctrl0FieldCapture_modeEnumType {
	return RegisterSctrl0FieldCapture_modeEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSctrl0FieldCapturemodeMask) >> RegisterSctrl0FieldCapturemodeShift)
}

// SetCapturemode Input Capture Mode
func (r *RegisterSctrl0Type) SetCapturemode(value RegisterSctrl0FieldCapture_modeEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSctrl0FieldCapturemodeMask)|(uint16(value)<<RegisterSctrl0FieldCapturemodeShift))
}

const (
	RegisterSctrl0FieldInputShift = 8
	RegisterSctrl0FieldInputMask  = 0x100
)

// GetInput External Input Signal
func (r *RegisterSctrl0Type) GetInput() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl0FieldInputMask) != 0
}

const (
	RegisterSctrl0FieldIpsShift = 9
	RegisterSctrl0FieldIpsMask  = 0x200
)

// GetIps Input Polarity Select
func (r *RegisterSctrl0Type) GetIps() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl0FieldIpsMask) != 0
}

// SetIps Input Polarity Select
func (r *RegisterSctrl0Type) SetIps(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSctrl0FieldIpsMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSctrl0FieldIpsMask)
	}
}

const (
	RegisterSctrl0FieldIefieShift = 10
	RegisterSctrl0FieldIefieMask  = 0x400
)

// GetIefie Input Edge Flag Interrupt Enable
func (r *RegisterSctrl0Type) GetIefie() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl0FieldIefieMask) != 0
}

// SetIefie Input Edge Flag Interrupt Enable
func (r *RegisterSctrl0Type) SetIefie(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSctrl0FieldIefieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSctrl0FieldIefieMask)
	}
}

const (
	RegisterSctrl0FieldIefShift = 11
	RegisterSctrl0FieldIefMask  = 0x800
)

// GetIef Input Edge Flag
func (r *RegisterSctrl0Type) GetIef() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl0FieldIefMask) != 0
}

// SetIef Input Edge Flag
func (r *RegisterSctrl0Type) SetIef(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSctrl0FieldIefMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSctrl0FieldIefMask)
	}
}

const (
	RegisterSctrl0FieldTofieShift = 12
	RegisterSctrl0FieldTofieMask  = 0x1000
)

// GetTofie Timer Overflow Flag Interrupt Enable
func (r *RegisterSctrl0Type) GetTofie() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl0FieldTofieMask) != 0
}

// SetTofie Timer Overflow Flag Interrupt Enable
func (r *RegisterSctrl0Type) SetTofie(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSctrl0FieldTofieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSctrl0FieldTofieMask)
	}
}

const (
	RegisterSctrl0FieldTofShift = 13
	RegisterSctrl0FieldTofMask  = 0x2000
)

// GetTof Timer Overflow Flag
func (r *RegisterSctrl0Type) GetTof() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl0FieldTofMask) != 0
}

// SetTof Timer Overflow Flag
func (r *RegisterSctrl0Type) SetTof(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSctrl0FieldTofMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSctrl0FieldTofMask)
	}
}

const (
	RegisterSctrl0FieldTcfieShift = 14
	RegisterSctrl0FieldTcfieMask  = 0x4000
)

// GetTcfie Timer Compare Flag Interrupt Enable
func (r *RegisterSctrl0Type) GetTcfie() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl0FieldTcfieMask) != 0
}

// SetTcfie Timer Compare Flag Interrupt Enable
func (r *RegisterSctrl0Type) SetTcfie(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSctrl0FieldTcfieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSctrl0FieldTcfieMask)
	}
}

const (
	RegisterSctrl0FieldTcfShift = 15
	RegisterSctrl0FieldTcfMask  = 0x8000
)

// GetTcf Timer Compare Flag
func (r *RegisterSctrl0Type) GetTcf() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl0FieldTcfMask) != 0
}

// SetTcf Timer Compare Flag
func (r *RegisterSctrl0Type) SetTcf(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSctrl0FieldTcfMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSctrl0FieldTcfMask)
	}
}

// RegisterCmpld10Type Timer Channel Comparator Load Register 1
type RegisterCmpld10Type uint16

func (r *RegisterCmpld10Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterCmpld10Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterCmpld10Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterCmpld10Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterCmpld10Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterCmpld10FieldComparatorload1Shift = 0
	RegisterCmpld10FieldComparatorload1Mask  = 0xffff
)

// GetComparatorload1 This read/write register is the comparator 1 preload value for the COMP1 register for the corresponding channel in a timer module
func (r *RegisterCmpld10Type) GetComparatorload1() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterCmpld10FieldComparatorload1Mask) >> RegisterCmpld10FieldComparatorload1Shift)
}

// SetComparatorload1 This read/write register is the comparator 1 preload value for the COMP1 register for the corresponding channel in a timer module
func (r *RegisterCmpld10Type) SetComparatorload1(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCmpld10FieldComparatorload1Mask)|(uint16(value)<<RegisterCmpld10FieldComparatorload1Shift))
}

// RegisterCmpld20Type Timer Channel Comparator Load Register 2
type RegisterCmpld20Type uint16

func (r *RegisterCmpld20Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterCmpld20Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterCmpld20Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterCmpld20Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterCmpld20Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterCmpld20FieldComparatorload2Shift = 0
	RegisterCmpld20FieldComparatorload2Mask  = 0xffff
)

// GetComparatorload2 This read/write register is the comparator 2 preload value for the COMP2 register for the corresponding channel in a timer module
func (r *RegisterCmpld20Type) GetComparatorload2() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterCmpld20FieldComparatorload2Mask) >> RegisterCmpld20FieldComparatorload2Shift)
}

// SetComparatorload2 This read/write register is the comparator 2 preload value for the COMP2 register for the corresponding channel in a timer module
func (r *RegisterCmpld20Type) SetComparatorload2(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCmpld20FieldComparatorload2Mask)|(uint16(value)<<RegisterCmpld20FieldComparatorload2Shift))
}

// RegisterCsctrl0Type Timer Channel Comparator Status and Control Register
type RegisterCsctrl0Type uint16

func (r *RegisterCsctrl0Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterCsctrl0Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterCsctrl0Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterCsctrl0Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterCsctrl0Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterCsctrl0FieldCl1EnumType uint8

const (
	// RegisterCsctrl0FieldCl1EnumCl1_0 Never preload
	RegisterCsctrl0FieldCl1EnumCl1_0 RegisterCsctrl0FieldCl1EnumType = 0x0

	// RegisterCsctrl0FieldCl1EnumCl1_1 Load upon successful compare with the value in COMP1
	RegisterCsctrl0FieldCl1EnumCl1_1 RegisterCsctrl0FieldCl1EnumType = 0x1

	// RegisterCsctrl0FieldCl1EnumCl1_2 Load upon successful compare with the value in COMP2
	RegisterCsctrl0FieldCl1EnumCl1_2 RegisterCsctrl0FieldCl1EnumType = 0x2

	RegisterCsctrl0FieldCl1Shift = 0
	RegisterCsctrl0FieldCl1Mask  = 0x3
)

// GetCl1 Compare Load Control 1
func (r *RegisterCsctrl0Type) GetCl1() RegisterCsctrl0FieldCl1EnumType {
	return RegisterCsctrl0FieldCl1EnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCsctrl0FieldCl1Mask) >> RegisterCsctrl0FieldCl1Shift)
}

// SetCl1 Compare Load Control 1
func (r *RegisterCsctrl0Type) SetCl1(value RegisterCsctrl0FieldCl1EnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCsctrl0FieldCl1Mask)|(uint16(value)<<RegisterCsctrl0FieldCl1Shift))
}

type RegisterCsctrl0FieldCl2EnumType uint8

const (
	// RegisterCsctrl0FieldCl2EnumCl2_0 Never preload
	RegisterCsctrl0FieldCl2EnumCl2_0 RegisterCsctrl0FieldCl2EnumType = 0x0

	// RegisterCsctrl0FieldCl2EnumCl2_1 Load upon successful compare with the value in COMP1
	RegisterCsctrl0FieldCl2EnumCl2_1 RegisterCsctrl0FieldCl2EnumType = 0x1

	// RegisterCsctrl0FieldCl2EnumCl2_2 Load upon successful compare with the value in COMP2
	RegisterCsctrl0FieldCl2EnumCl2_2 RegisterCsctrl0FieldCl2EnumType = 0x2

	RegisterCsctrl0FieldCl2Shift = 2
	RegisterCsctrl0FieldCl2Mask  = 0xc
)

// GetCl2 Compare Load Control 2
func (r *RegisterCsctrl0Type) GetCl2() RegisterCsctrl0FieldCl2EnumType {
	return RegisterCsctrl0FieldCl2EnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCsctrl0FieldCl2Mask) >> RegisterCsctrl0FieldCl2Shift)
}

// SetCl2 Compare Load Control 2
func (r *RegisterCsctrl0Type) SetCl2(value RegisterCsctrl0FieldCl2EnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCsctrl0FieldCl2Mask)|(uint16(value)<<RegisterCsctrl0FieldCl2Shift))
}

const (
	RegisterCsctrl0FieldTcf1Shift = 4
	RegisterCsctrl0FieldTcf1Mask  = 0x10
)

// GetTcf1 Timer Compare 1 Interrupt Flag
func (r *RegisterCsctrl0Type) GetTcf1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCsctrl0FieldTcf1Mask) != 0
}

// SetTcf1 Timer Compare 1 Interrupt Flag
func (r *RegisterCsctrl0Type) SetTcf1(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCsctrl0FieldTcf1Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCsctrl0FieldTcf1Mask)
	}
}

const (
	RegisterCsctrl0FieldTcf2Shift = 5
	RegisterCsctrl0FieldTcf2Mask  = 0x20
)

// GetTcf2 Timer Compare 2 Interrupt Flag
func (r *RegisterCsctrl0Type) GetTcf2() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCsctrl0FieldTcf2Mask) != 0
}

// SetTcf2 Timer Compare 2 Interrupt Flag
func (r *RegisterCsctrl0Type) SetTcf2(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCsctrl0FieldTcf2Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCsctrl0FieldTcf2Mask)
	}
}

const (
	RegisterCsctrl0FieldTcf1enShift = 6
	RegisterCsctrl0FieldTcf1enMask  = 0x40
)

// GetTcf1en Timer Compare 1 Interrupt Enable
func (r *RegisterCsctrl0Type) GetTcf1en() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCsctrl0FieldTcf1enMask) != 0
}

// SetTcf1en Timer Compare 1 Interrupt Enable
func (r *RegisterCsctrl0Type) SetTcf1en(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCsctrl0FieldTcf1enMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCsctrl0FieldTcf1enMask)
	}
}

const (
	RegisterCsctrl0FieldTcf2enShift = 7
	RegisterCsctrl0FieldTcf2enMask  = 0x80
)

// GetTcf2en Timer Compare 2 Interrupt Enable
func (r *RegisterCsctrl0Type) GetTcf2en() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCsctrl0FieldTcf2enMask) != 0
}

// SetTcf2en Timer Compare 2 Interrupt Enable
func (r *RegisterCsctrl0Type) SetTcf2en(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCsctrl0FieldTcf2enMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCsctrl0FieldTcf2enMask)
	}
}

type RegisterCsctrl0FieldUpEnumType bool

const (
	// RegisterCsctrl0FieldUpEnumUp_0 The last count was in the DOWN direction.
	RegisterCsctrl0FieldUpEnumUp_0 RegisterCsctrl0FieldUpEnumType = false

	// RegisterCsctrl0FieldUpEnumUp_1 The last count was in the UP direction.
	RegisterCsctrl0FieldUpEnumUp_1 RegisterCsctrl0FieldUpEnumType = true

	RegisterCsctrl0FieldUpShift = 9
	RegisterCsctrl0FieldUpMask  = 0x200
)

// GetUp Counting Direction Indicator
func (r *RegisterCsctrl0Type) GetUp() RegisterCsctrl0FieldUpEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCsctrl0FieldUpMask) != 0
}

type RegisterCsctrl0FieldTciEnumType bool

const (
	// RegisterCsctrl0FieldTciEnumTci_0 Stop counter upon receiving a second trigger event while still counting from the first trigger event.
	RegisterCsctrl0FieldTciEnumTci_0 RegisterCsctrl0FieldTciEnumType = false

	// RegisterCsctrl0FieldTciEnumTci_1 Reload the counter upon receiving a second trigger event while still counting from the first trigger event.
	RegisterCsctrl0FieldTciEnumTci_1 RegisterCsctrl0FieldTciEnumType = true

	RegisterCsctrl0FieldTciShift = 10
	RegisterCsctrl0FieldTciMask  = 0x400
)

// GetTci Triggered Count Initialization Control
func (r *RegisterCsctrl0Type) GetTci() RegisterCsctrl0FieldTciEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCsctrl0FieldTciMask) != 0
}

// SetTci Triggered Count Initialization Control
func (r *RegisterCsctrl0Type) SetTci(value RegisterCsctrl0FieldTciEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCsctrl0FieldTciMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCsctrl0FieldTciMask)
	}
}

type RegisterCsctrl0FieldRocEnumType bool

const (
	// RegisterCsctrl0FieldRocEnumRoc_0 Do not reload the counter on a capture event.
	RegisterCsctrl0FieldRocEnumRoc_0 RegisterCsctrl0FieldRocEnumType = false

	// RegisterCsctrl0FieldRocEnumRoc_1 Reload the counter on a capture event.
	RegisterCsctrl0FieldRocEnumRoc_1 RegisterCsctrl0FieldRocEnumType = true

	RegisterCsctrl0FieldRocShift = 11
	RegisterCsctrl0FieldRocMask  = 0x800
)

// GetRoc Reload on Capture
func (r *RegisterCsctrl0Type) GetRoc() RegisterCsctrl0FieldRocEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCsctrl0FieldRocMask) != 0
}

// SetRoc Reload on Capture
func (r *RegisterCsctrl0Type) SetRoc(value RegisterCsctrl0FieldRocEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCsctrl0FieldRocMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCsctrl0FieldRocMask)
	}
}

type RegisterCsctrl0FieldAlt_loadEnumType bool

const (
	// RegisterCsctrl0FieldAltloadEnumAlt_load_0 Counter can be re-initialized only with the LOAD register.
	RegisterCsctrl0FieldAltloadEnumAlt_load_0 RegisterCsctrl0FieldAlt_loadEnumType = false

	// RegisterCsctrl0FieldAltloadEnumAlt_load_1 Counter can be re-initialized with the LOAD or CMPLD2 registers depending on count direction.
	RegisterCsctrl0FieldAltloadEnumAlt_load_1 RegisterCsctrl0FieldAlt_loadEnumType = true

	RegisterCsctrl0FieldAltloadShift = 12
	RegisterCsctrl0FieldAltloadMask  = 0x1000
)

// GetAltload Alternative Load Enable
func (r *RegisterCsctrl0Type) GetAltload() RegisterCsctrl0FieldAlt_loadEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCsctrl0FieldAltloadMask) != 0
}

// SetAltload Alternative Load Enable
func (r *RegisterCsctrl0Type) SetAltload(value RegisterCsctrl0FieldAlt_loadEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCsctrl0FieldAltloadMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCsctrl0FieldAltloadMask)
	}
}

type RegisterCsctrl0FieldFaultEnumType bool

const (
	// RegisterCsctrl0FieldFaultEnumFault_0 Fault function disabled.
	RegisterCsctrl0FieldFaultEnumFault_0 RegisterCsctrl0FieldFaultEnumType = false

	// RegisterCsctrl0FieldFaultEnumFault_1 Fault function enabled.
	RegisterCsctrl0FieldFaultEnumFault_1 RegisterCsctrl0FieldFaultEnumType = true

	RegisterCsctrl0FieldFaultShift = 13
	RegisterCsctrl0FieldFaultMask  = 0x2000
)

// GetFault Fault Enable
func (r *RegisterCsctrl0Type) GetFault() RegisterCsctrl0FieldFaultEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCsctrl0FieldFaultMask) != 0
}

// SetFault Fault Enable
func (r *RegisterCsctrl0Type) SetFault(value RegisterCsctrl0FieldFaultEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCsctrl0FieldFaultMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCsctrl0FieldFaultMask)
	}
}

type RegisterCsctrl0FieldDbg_enEnumType uint8

const (
	// RegisterCsctrl0FieldDbgenEnumDbg_en_0 Continue with normal operation during debug mode. (default)
	RegisterCsctrl0FieldDbgenEnumDbg_en_0 RegisterCsctrl0FieldDbg_enEnumType = 0x0

	// RegisterCsctrl0FieldDbgenEnumDbg_en_1 Halt TMR counter during debug mode.
	RegisterCsctrl0FieldDbgenEnumDbg_en_1 RegisterCsctrl0FieldDbg_enEnumType = 0x1

	// RegisterCsctrl0FieldDbgenEnumDbg_en_2 Force TMR output to logic 0 (prior to consideration of SCTRL[OPS]).
	RegisterCsctrl0FieldDbgenEnumDbg_en_2 RegisterCsctrl0FieldDbg_enEnumType = 0x2

	// RegisterCsctrl0FieldDbgenEnumDbg_en_3 Both halt counter and force output to 0 during debug mode.
	RegisterCsctrl0FieldDbgenEnumDbg_en_3 RegisterCsctrl0FieldDbg_enEnumType = 0x3

	RegisterCsctrl0FieldDbgenShift = 14
	RegisterCsctrl0FieldDbgenMask  = 0xc000
)

// GetDbgen Debug Actions Enable
func (r *RegisterCsctrl0Type) GetDbgen() RegisterCsctrl0FieldDbg_enEnumType {
	return RegisterCsctrl0FieldDbg_enEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCsctrl0FieldDbgenMask) >> RegisterCsctrl0FieldDbgenShift)
}

// SetDbgen Debug Actions Enable
func (r *RegisterCsctrl0Type) SetDbgen(value RegisterCsctrl0FieldDbg_enEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCsctrl0FieldDbgenMask)|(uint16(value)<<RegisterCsctrl0FieldDbgenShift))
}

// RegisterFilt0Type Timer Channel Input Filter Register
type RegisterFilt0Type uint16

func (r *RegisterFilt0Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterFilt0Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterFilt0Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterFilt0Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterFilt0Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterFilt0FieldFiltperShift = 0
	RegisterFilt0FieldFiltperMask  = 0xff
)

// GetFiltper Input Filter Sample Period
func (r *RegisterFilt0Type) GetFiltper() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterFilt0FieldFiltperMask) >> RegisterFilt0FieldFiltperShift)
}

// SetFiltper Input Filter Sample Period
func (r *RegisterFilt0Type) SetFiltper(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterFilt0FieldFiltperMask)|(uint16(value)<<RegisterFilt0FieldFiltperShift))
}

const (
	RegisterFilt0FieldFiltcntShift = 8
	RegisterFilt0FieldFiltcntMask  = 0x700
)

// GetFiltcnt Input Filter Sample Count
func (r *RegisterFilt0Type) GetFiltcnt() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterFilt0FieldFiltcntMask) >> RegisterFilt0FieldFiltcntShift)
}

// SetFiltcnt Input Filter Sample Count
func (r *RegisterFilt0Type) SetFiltcnt(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterFilt0FieldFiltcntMask)|(uint16(value)<<RegisterFilt0FieldFiltcntShift))
}

// RegisterDma0Type Timer Channel DMA Enable Register
type RegisterDma0Type uint16

func (r *RegisterDma0Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterDma0Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterDma0Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterDma0Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterDma0Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterDma0FieldIefdeShift = 0
	RegisterDma0FieldIefdeMask  = 0x1
)

// GetIefde Input Edge Flag DMA Enable
func (r *RegisterDma0Type) GetIefde() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterDma0FieldIefdeMask) != 0
}

// SetIefde Input Edge Flag DMA Enable
func (r *RegisterDma0Type) SetIefde(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterDma0FieldIefdeMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterDma0FieldIefdeMask)
	}
}

const (
	RegisterDma0FieldCmpld1deShift = 1
	RegisterDma0FieldCmpld1deMask  = 0x2
)

// GetCmpld1de Comparator Preload Register 1 DMA Enable
func (r *RegisterDma0Type) GetCmpld1de() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterDma0FieldCmpld1deMask) != 0
}

// SetCmpld1de Comparator Preload Register 1 DMA Enable
func (r *RegisterDma0Type) SetCmpld1de(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterDma0FieldCmpld1deMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterDma0FieldCmpld1deMask)
	}
}

const (
	RegisterDma0FieldCmpld2deShift = 2
	RegisterDma0FieldCmpld2deMask  = 0x4
)

// GetCmpld2de Comparator Preload Register 2 DMA Enable
func (r *RegisterDma0Type) GetCmpld2de() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterDma0FieldCmpld2deMask) != 0
}

// SetCmpld2de Comparator Preload Register 2 DMA Enable
func (r *RegisterDma0Type) SetCmpld2de(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterDma0FieldCmpld2deMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterDma0FieldCmpld2deMask)
	}
}

// RegisterEnblType Timer Channel Enable Register
type RegisterEnblType uint16

func (r *RegisterEnblType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterEnblType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterEnblType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterEnblType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterEnblType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterEnblFieldEnblEnumType uint8

const (
	// RegisterEnblFieldEnblEnumEnbl_0 Timer channel is disabled.
	RegisterEnblFieldEnblEnumEnbl_0 RegisterEnblFieldEnblEnumType = 0x0

	// RegisterEnblFieldEnblEnumEnbl_1 Timer channel is enabled. (default)
	RegisterEnblFieldEnblEnumEnbl_1 RegisterEnblFieldEnblEnumType = 0x1

	RegisterEnblFieldEnblShift = 0
	RegisterEnblFieldEnblMask  = 0xf
)

// GetEnbl Timer Channel Enable
func (r *RegisterEnblType) GetEnbl() RegisterEnblFieldEnblEnumType {
	return RegisterEnblFieldEnblEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterEnblFieldEnblMask) >> RegisterEnblFieldEnblShift)
}

// SetEnbl Timer Channel Enable
func (r *RegisterEnblType) SetEnbl(value RegisterEnblFieldEnblEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterEnblFieldEnblMask)|(uint16(value)<<RegisterEnblFieldEnblShift))
}

// RegisterComp11Type Timer Channel Compare Register 1
type RegisterComp11Type uint16

func (r *RegisterComp11Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterComp11Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterComp11Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterComp11Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterComp11Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterComp11FieldComparison1Shift = 0
	RegisterComp11FieldComparison1Mask  = 0xffff
)

// GetComparison1 Comparison Value 1
func (r *RegisterComp11Type) GetComparison1() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterComp11FieldComparison1Mask) >> RegisterComp11FieldComparison1Shift)
}

// SetComparison1 Comparison Value 1
func (r *RegisterComp11Type) SetComparison1(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterComp11FieldComparison1Mask)|(uint16(value)<<RegisterComp11FieldComparison1Shift))
}

// RegisterComp21Type Timer Channel Compare Register 2
type RegisterComp21Type uint16

func (r *RegisterComp21Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterComp21Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterComp21Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterComp21Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterComp21Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterComp21FieldComparison2Shift = 0
	RegisterComp21FieldComparison2Mask  = 0xffff
)

// GetComparison2 Comparison Value 2
func (r *RegisterComp21Type) GetComparison2() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterComp21FieldComparison2Mask) >> RegisterComp21FieldComparison2Shift)
}

// SetComparison2 Comparison Value 2
func (r *RegisterComp21Type) SetComparison2(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterComp21FieldComparison2Mask)|(uint16(value)<<RegisterComp21FieldComparison2Shift))
}

// RegisterCapt1Type Timer Channel Capture Register
type RegisterCapt1Type uint16

func (r *RegisterCapt1Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterCapt1Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterCapt1Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterCapt1Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterCapt1Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterCapt1FieldCaptureShift = 0
	RegisterCapt1FieldCaptureMask  = 0xffff
)

// GetCapture Capture Value
func (r *RegisterCapt1Type) GetCapture() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterCapt1FieldCaptureMask) >> RegisterCapt1FieldCaptureShift)
}

// SetCapture Capture Value
func (r *RegisterCapt1Type) SetCapture(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCapt1FieldCaptureMask)|(uint16(value)<<RegisterCapt1FieldCaptureShift))
}

// RegisterLoad1Type Timer Channel Load Register
type RegisterLoad1Type uint16

func (r *RegisterLoad1Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterLoad1Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterLoad1Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterLoad1Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterLoad1Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterLoad1FieldLoadShift = 0
	RegisterLoad1FieldLoadMask  = 0xffff
)

// GetLoad Timer Load Register
func (r *RegisterLoad1Type) GetLoad() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterLoad1FieldLoadMask) >> RegisterLoad1FieldLoadShift)
}

// SetLoad Timer Load Register
func (r *RegisterLoad1Type) SetLoad(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterLoad1FieldLoadMask)|(uint16(value)<<RegisterLoad1FieldLoadShift))
}

// RegisterHold1Type Timer Channel Hold Register
type RegisterHold1Type uint16

func (r *RegisterHold1Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterHold1Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterHold1Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterHold1Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterHold1Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterHold1FieldHoldShift = 0
	RegisterHold1FieldHoldMask  = 0xffff
)

// GetHold This read/write register stores the counter's values of specific channels whenever any of the four counters within a module is read
func (r *RegisterHold1Type) GetHold() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterHold1FieldHoldMask) >> RegisterHold1FieldHoldShift)
}

// SetHold This read/write register stores the counter's values of specific channels whenever any of the four counters within a module is read
func (r *RegisterHold1Type) SetHold(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterHold1FieldHoldMask)|(uint16(value)<<RegisterHold1FieldHoldShift))
}

// RegisterCntr1Type Timer Channel Counter Register
type RegisterCntr1Type uint16

func (r *RegisterCntr1Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterCntr1Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterCntr1Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterCntr1Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterCntr1Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterCntr1FieldCounterShift = 0
	RegisterCntr1FieldCounterMask  = 0xffff
)

// GetCounter This read/write register is the counter for the corresponding channel in a timer module.
func (r *RegisterCntr1Type) GetCounter() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterCntr1FieldCounterMask) >> RegisterCntr1FieldCounterShift)
}

// SetCounter This read/write register is the counter for the corresponding channel in a timer module.
func (r *RegisterCntr1Type) SetCounter(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCntr1FieldCounterMask)|(uint16(value)<<RegisterCntr1FieldCounterShift))
}

// RegisterCtrl1Type Timer Channel Control Register
type RegisterCtrl1Type uint16

func (r *RegisterCtrl1Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterCtrl1Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterCtrl1Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterCtrl1Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterCtrl1Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterCtrl1FieldOutmodeEnumType uint8

const (
	// RegisterCtrl1FieldOutmodeEnumOutmode_0 Asserted while counter is active
	RegisterCtrl1FieldOutmodeEnumOutmode_0 RegisterCtrl1FieldOutmodeEnumType = 0x0

	// RegisterCtrl1FieldOutmodeEnumOutmode_1 Clear OFLAG output on successful compare
	RegisterCtrl1FieldOutmodeEnumOutmode_1 RegisterCtrl1FieldOutmodeEnumType = 0x1

	// RegisterCtrl1FieldOutmodeEnumOutmode_2 Set OFLAG output on successful compare
	RegisterCtrl1FieldOutmodeEnumOutmode_2 RegisterCtrl1FieldOutmodeEnumType = 0x2

	// RegisterCtrl1FieldOutmodeEnumOutmode_3 Toggle OFLAG output on successful compare
	RegisterCtrl1FieldOutmodeEnumOutmode_3 RegisterCtrl1FieldOutmodeEnumType = 0x3

	// RegisterCtrl1FieldOutmodeEnumOutmode_4 Toggle OFLAG output using alternating compare registers
	RegisterCtrl1FieldOutmodeEnumOutmode_4 RegisterCtrl1FieldOutmodeEnumType = 0x4

	// RegisterCtrl1FieldOutmodeEnumOutmode_5 Set on compare, cleared on secondary source input edge
	RegisterCtrl1FieldOutmodeEnumOutmode_5 RegisterCtrl1FieldOutmodeEnumType = 0x5

	// RegisterCtrl1FieldOutmodeEnumOutmode_6 Set on compare, cleared on counter rollover
	RegisterCtrl1FieldOutmodeEnumOutmode_6 RegisterCtrl1FieldOutmodeEnumType = 0x6

	// RegisterCtrl1FieldOutmodeEnumOutmode_7 Enable gated clock output while counter is active
	RegisterCtrl1FieldOutmodeEnumOutmode_7 RegisterCtrl1FieldOutmodeEnumType = 0x7

	RegisterCtrl1FieldOutmodeShift = 0
	RegisterCtrl1FieldOutmodeMask  = 0x7
)

// GetOutmode Output Mode
func (r *RegisterCtrl1Type) GetOutmode() RegisterCtrl1FieldOutmodeEnumType {
	return RegisterCtrl1FieldOutmodeEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCtrl1FieldOutmodeMask) >> RegisterCtrl1FieldOutmodeShift)
}

// SetOutmode Output Mode
func (r *RegisterCtrl1Type) SetOutmode(value RegisterCtrl1FieldOutmodeEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCtrl1FieldOutmodeMask)|(uint16(value)<<RegisterCtrl1FieldOutmodeShift))
}

type RegisterCtrl1FieldCoinitEnumType bool

const (
	// RegisterCtrl1FieldCoinitEnumCoinit_0 Co-channel counter/timers cannot force a re-initialization of this counter/timer
	RegisterCtrl1FieldCoinitEnumCoinit_0 RegisterCtrl1FieldCoinitEnumType = false

	// RegisterCtrl1FieldCoinitEnumCoinit_1 Co-channel counter/timers may force a re-initialization of this counter/timer
	RegisterCtrl1FieldCoinitEnumCoinit_1 RegisterCtrl1FieldCoinitEnumType = true

	RegisterCtrl1FieldCoinitShift = 3
	RegisterCtrl1FieldCoinitMask  = 0x8
)

// GetCoinit Co-Channel Initialization
func (r *RegisterCtrl1Type) GetCoinit() RegisterCtrl1FieldCoinitEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrl1FieldCoinitMask) != 0
}

// SetCoinit Co-Channel Initialization
func (r *RegisterCtrl1Type) SetCoinit(value RegisterCtrl1FieldCoinitEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrl1FieldCoinitMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrl1FieldCoinitMask)
	}
}

type RegisterCtrl1FieldDirEnumType bool

const (
	// RegisterCtrl1FieldDirEnumDir_0 Count up.
	RegisterCtrl1FieldDirEnumDir_0 RegisterCtrl1FieldDirEnumType = false

	// RegisterCtrl1FieldDirEnumDir_1 Count down.
	RegisterCtrl1FieldDirEnumDir_1 RegisterCtrl1FieldDirEnumType = true

	RegisterCtrl1FieldDirShift = 4
	RegisterCtrl1FieldDirMask  = 0x10
)

// GetDir Count Direction
func (r *RegisterCtrl1Type) GetDir() RegisterCtrl1FieldDirEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrl1FieldDirMask) != 0
}

// SetDir Count Direction
func (r *RegisterCtrl1Type) SetDir(value RegisterCtrl1FieldDirEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrl1FieldDirMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrl1FieldDirMask)
	}
}

type RegisterCtrl1FieldLengthEnumType bool

const (
	// RegisterCtrl1FieldLengthEnumLength_0 Count until roll over at $FFFF and continue from $0000.
	RegisterCtrl1FieldLengthEnumLength_0 RegisterCtrl1FieldLengthEnumType = false

	// RegisterCtrl1FieldLengthEnumLength_1 Count until compare, then re-initialize. If counting up, a successful compare occurs when the counter reaches a COMP1 value. If counting down, a successful compare occurs when the counter reaches a COMP2 value. When output mode $4 is used, alternating values of COMP1 and COMP2 are used to generate successful comparisons. For example, the counter counts until a COMP1 value is reached, re-initializes, counts until COMP2 value is reached, re-initializes, counts until COMP1 value is reached, and so on.
	RegisterCtrl1FieldLengthEnumLength_1 RegisterCtrl1FieldLengthEnumType = true

	RegisterCtrl1FieldLengthShift = 5
	RegisterCtrl1FieldLengthMask  = 0x20
)

// GetLength Count Length
func (r *RegisterCtrl1Type) GetLength() RegisterCtrl1FieldLengthEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrl1FieldLengthMask) != 0
}

// SetLength Count Length
func (r *RegisterCtrl1Type) SetLength(value RegisterCtrl1FieldLengthEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrl1FieldLengthMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrl1FieldLengthMask)
	}
}

type RegisterCtrl1FieldOnceEnumType bool

const (
	// RegisterCtrl1FieldOnceEnumOnce_0 Count repeatedly.
	RegisterCtrl1FieldOnceEnumOnce_0 RegisterCtrl1FieldOnceEnumType = false

	// RegisterCtrl1FieldOnceEnumOnce_1 Count until compare and then stop. If counting up, a successful compare occurs when the counter reaches a COMP1 value. If counting down, a successful compare occurs when the counter reaches a COMP2 value. When output mode $4 is used, the counter re-initializes after reaching the COMP1 value, continues to count to the COMP2 value, and then stops.
	RegisterCtrl1FieldOnceEnumOnce_1 RegisterCtrl1FieldOnceEnumType = true

	RegisterCtrl1FieldOnceShift = 6
	RegisterCtrl1FieldOnceMask  = 0x40
)

// GetOnce Count Once
func (r *RegisterCtrl1Type) GetOnce() RegisterCtrl1FieldOnceEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrl1FieldOnceMask) != 0
}

// SetOnce Count Once
func (r *RegisterCtrl1Type) SetOnce(value RegisterCtrl1FieldOnceEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrl1FieldOnceMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrl1FieldOnceMask)
	}
}

type RegisterCtrl1FieldScsEnumType uint8

const (
	// RegisterCtrl1FieldScsEnumScs_0 Counter 0 input pin
	RegisterCtrl1FieldScsEnumScs_0 RegisterCtrl1FieldScsEnumType = 0x0

	// RegisterCtrl1FieldScsEnumScs_1 Counter 1 input pin
	RegisterCtrl1FieldScsEnumScs_1 RegisterCtrl1FieldScsEnumType = 0x1

	// RegisterCtrl1FieldScsEnumScs_2 Counter 2 input pin
	RegisterCtrl1FieldScsEnumScs_2 RegisterCtrl1FieldScsEnumType = 0x2

	// RegisterCtrl1FieldScsEnumScs_3 Counter 3 input pin
	RegisterCtrl1FieldScsEnumScs_3 RegisterCtrl1FieldScsEnumType = 0x3

	RegisterCtrl1FieldScsShift = 7
	RegisterCtrl1FieldScsMask  = 0x180
)

// GetScs Secondary Count Source
func (r *RegisterCtrl1Type) GetScs() RegisterCtrl1FieldScsEnumType {
	return RegisterCtrl1FieldScsEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCtrl1FieldScsMask) >> RegisterCtrl1FieldScsShift)
}

// SetScs Secondary Count Source
func (r *RegisterCtrl1Type) SetScs(value RegisterCtrl1FieldScsEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCtrl1FieldScsMask)|(uint16(value)<<RegisterCtrl1FieldScsShift))
}

type RegisterCtrl1FieldPcsEnumType uint8

const (
	// RegisterCtrl1FieldPcsEnumPcs_0 Counter 0 input pin
	RegisterCtrl1FieldPcsEnumPcs_0 RegisterCtrl1FieldPcsEnumType = 0x0

	// RegisterCtrl1FieldPcsEnumPcs_1 Counter 1 input pin
	RegisterCtrl1FieldPcsEnumPcs_1 RegisterCtrl1FieldPcsEnumType = 0x1

	// RegisterCtrl1FieldPcsEnumPcs_2 Counter 2 input pin
	RegisterCtrl1FieldPcsEnumPcs_2 RegisterCtrl1FieldPcsEnumType = 0x2

	// RegisterCtrl1FieldPcsEnumPcs_3 Counter 3 input pin
	RegisterCtrl1FieldPcsEnumPcs_3 RegisterCtrl1FieldPcsEnumType = 0x3

	// RegisterCtrl1FieldPcsEnumPcs_4 Counter 0 output
	RegisterCtrl1FieldPcsEnumPcs_4 RegisterCtrl1FieldPcsEnumType = 0x4

	// RegisterCtrl1FieldPcsEnumPcs_5 Counter 1 output
	RegisterCtrl1FieldPcsEnumPcs_5 RegisterCtrl1FieldPcsEnumType = 0x5

	// RegisterCtrl1FieldPcsEnumPcs_6 Counter 2 output
	RegisterCtrl1FieldPcsEnumPcs_6 RegisterCtrl1FieldPcsEnumType = 0x6

	// RegisterCtrl1FieldPcsEnumPcs_7 Counter 3 output
	RegisterCtrl1FieldPcsEnumPcs_7 RegisterCtrl1FieldPcsEnumType = 0x7

	// RegisterCtrl1FieldPcsEnumPcs_8 IP bus clock divide by 1 prescaler
	RegisterCtrl1FieldPcsEnumPcs_8 RegisterCtrl1FieldPcsEnumType = 0x8

	// RegisterCtrl1FieldPcsEnumPcs_9 IP bus clock divide by 2 prescaler
	RegisterCtrl1FieldPcsEnumPcs_9 RegisterCtrl1FieldPcsEnumType = 0x9

	// RegisterCtrl1FieldPcsEnumPcs_10 IP bus clock divide by 4 prescaler
	RegisterCtrl1FieldPcsEnumPcs_10 RegisterCtrl1FieldPcsEnumType = 0xa

	// RegisterCtrl1FieldPcsEnumPcs_11 IP bus clock divide by 8 prescaler
	RegisterCtrl1FieldPcsEnumPcs_11 RegisterCtrl1FieldPcsEnumType = 0xb

	// RegisterCtrl1FieldPcsEnumPcs_12 IP bus clock divide by 16 prescaler
	RegisterCtrl1FieldPcsEnumPcs_12 RegisterCtrl1FieldPcsEnumType = 0xc

	// RegisterCtrl1FieldPcsEnumPcs_13 IP bus clock divide by 32 prescaler
	RegisterCtrl1FieldPcsEnumPcs_13 RegisterCtrl1FieldPcsEnumType = 0xd

	// RegisterCtrl1FieldPcsEnumPcs_14 IP bus clock divide by 64 prescaler
	RegisterCtrl1FieldPcsEnumPcs_14 RegisterCtrl1FieldPcsEnumType = 0xe

	// RegisterCtrl1FieldPcsEnumPcs_15 IP bus clock divide by 128 prescaler
	RegisterCtrl1FieldPcsEnumPcs_15 RegisterCtrl1FieldPcsEnumType = 0xf

	RegisterCtrl1FieldPcsShift = 9
	RegisterCtrl1FieldPcsMask  = 0x1e00
)

// GetPcs Primary Count Source
func (r *RegisterCtrl1Type) GetPcs() RegisterCtrl1FieldPcsEnumType {
	return RegisterCtrl1FieldPcsEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCtrl1FieldPcsMask) >> RegisterCtrl1FieldPcsShift)
}

// SetPcs Primary Count Source
func (r *RegisterCtrl1Type) SetPcs(value RegisterCtrl1FieldPcsEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCtrl1FieldPcsMask)|(uint16(value)<<RegisterCtrl1FieldPcsShift))
}

type RegisterCtrl1FieldCmEnumType uint8

const (
	// RegisterCtrl1FieldCmEnumCm_0 No operation
	RegisterCtrl1FieldCmEnumCm_0 RegisterCtrl1FieldCmEnumType = 0x0

	// RegisterCtrl1FieldCmEnumCm_1 Count rising edges of primary sourceRising edges are counted only when SCTRL[IPS] = 0. Falling edges are counted when SCTRL[IPS] = 1. If the primary count source is IP bus clock divide by 1, only rising edges are counted regardless of the value of SCTRL[IPS].
	RegisterCtrl1FieldCmEnumCm_1 RegisterCtrl1FieldCmEnumType = 0x1

	// RegisterCtrl1FieldCmEnumCm_2 Count rising and falling edges of primary sourceIP bus clock divide by 1 cannot be used as a primary count source in edge count mode.
	RegisterCtrl1FieldCmEnumCm_2 RegisterCtrl1FieldCmEnumType = 0x2

	// RegisterCtrl1FieldCmEnumCm_3 Count rising edges of primary source while secondary input high active
	RegisterCtrl1FieldCmEnumCm_3 RegisterCtrl1FieldCmEnumType = 0x3

	// RegisterCtrl1FieldCmEnumCm_4 Quadrature count mode, uses primary and secondary sources
	RegisterCtrl1FieldCmEnumCm_4 RegisterCtrl1FieldCmEnumType = 0x4

	// RegisterCtrl1FieldCmEnumCm_5 Count rising edges of primary source; secondary source specifies directionRising edges are counted only when SCTRL[IPS] = 0. Falling edges are counted when SCTRL[IPS] = 1.
	RegisterCtrl1FieldCmEnumCm_5 RegisterCtrl1FieldCmEnumType = 0x5

	// RegisterCtrl1FieldCmEnumCm_6 Edge of secondary source triggers primary count until compare
	RegisterCtrl1FieldCmEnumCm_6 RegisterCtrl1FieldCmEnumType = 0x6

	// RegisterCtrl1FieldCmEnumCm_7 Cascaded counter mode (up/down)The primary count source must be set to one of the counter outputs.
	RegisterCtrl1FieldCmEnumCm_7 RegisterCtrl1FieldCmEnumType = 0x7

	RegisterCtrl1FieldCmShift = 13
	RegisterCtrl1FieldCmMask  = 0xe000
)

// GetCm Count Mode
func (r *RegisterCtrl1Type) GetCm() RegisterCtrl1FieldCmEnumType {
	return RegisterCtrl1FieldCmEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCtrl1FieldCmMask) >> RegisterCtrl1FieldCmShift)
}

// SetCm Count Mode
func (r *RegisterCtrl1Type) SetCm(value RegisterCtrl1FieldCmEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCtrl1FieldCmMask)|(uint16(value)<<RegisterCtrl1FieldCmShift))
}

// RegisterSctrl1Type Timer Channel Status and Control Register
type RegisterSctrl1Type uint16

func (r *RegisterSctrl1Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSctrl1Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSctrl1Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSctrl1Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSctrl1Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterSctrl1FieldOenEnumType bool

const (
	// RegisterSctrl1FieldOenEnumOen_0 The external pin is configured as an input.
	RegisterSctrl1FieldOenEnumOen_0 RegisterSctrl1FieldOenEnumType = false

	// RegisterSctrl1FieldOenEnumOen_1 The OFLAG output signal is driven on the external pin. Other timer groups using this external pin as their input see the driven value. The polarity of the signal is determined by OPS.
	RegisterSctrl1FieldOenEnumOen_1 RegisterSctrl1FieldOenEnumType = true

	RegisterSctrl1FieldOenShift = 0
	RegisterSctrl1FieldOenMask  = 0x1
)

// GetOen Output Enable
func (r *RegisterSctrl1Type) GetOen() RegisterSctrl1FieldOenEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl1FieldOenMask) != 0
}

// SetOen Output Enable
func (r *RegisterSctrl1Type) SetOen(value RegisterSctrl1FieldOenEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSctrl1FieldOenMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSctrl1FieldOenMask)
	}
}

type RegisterSctrl1FieldOpsEnumType bool

const (
	// RegisterSctrl1FieldOpsEnumOps_0 True polarity.
	RegisterSctrl1FieldOpsEnumOps_0 RegisterSctrl1FieldOpsEnumType = false

	// RegisterSctrl1FieldOpsEnumOps_1 Inverted polarity.
	RegisterSctrl1FieldOpsEnumOps_1 RegisterSctrl1FieldOpsEnumType = true

	RegisterSctrl1FieldOpsShift = 1
	RegisterSctrl1FieldOpsMask  = 0x2
)

// GetOps Output Polarity Select
func (r *RegisterSctrl1Type) GetOps() RegisterSctrl1FieldOpsEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl1FieldOpsMask) != 0
}

// SetOps Output Polarity Select
func (r *RegisterSctrl1Type) SetOps(value RegisterSctrl1FieldOpsEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSctrl1FieldOpsMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSctrl1FieldOpsMask)
	}
}

const (
	RegisterSctrl1FieldForceShift = 2
	RegisterSctrl1FieldForceMask  = 0x4
)

// GetForce Force OFLAG Output
func (r *RegisterSctrl1Type) GetForce() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl1FieldForceMask) != 0
}

// SetForce Force OFLAG Output
func (r *RegisterSctrl1Type) SetForce(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSctrl1FieldForceMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSctrl1FieldForceMask)
	}
}

const (
	RegisterSctrl1FieldValShift = 3
	RegisterSctrl1FieldValMask  = 0x8
)

// GetVal Forced OFLAG Value
func (r *RegisterSctrl1Type) GetVal() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl1FieldValMask) != 0
}

// SetVal Forced OFLAG Value
func (r *RegisterSctrl1Type) SetVal(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSctrl1FieldValMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSctrl1FieldValMask)
	}
}

const (
	RegisterSctrl1FieldEeofShift = 4
	RegisterSctrl1FieldEeofMask  = 0x10
)

// GetEeof Enable External OFLAG Force
func (r *RegisterSctrl1Type) GetEeof() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl1FieldEeofMask) != 0
}

// SetEeof Enable External OFLAG Force
func (r *RegisterSctrl1Type) SetEeof(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSctrl1FieldEeofMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSctrl1FieldEeofMask)
	}
}

const (
	RegisterSctrl1FieldMstrShift = 5
	RegisterSctrl1FieldMstrMask  = 0x20
)

// GetMstr Master Mode
func (r *RegisterSctrl1Type) GetMstr() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl1FieldMstrMask) != 0
}

// SetMstr Master Mode
func (r *RegisterSctrl1Type) SetMstr(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSctrl1FieldMstrMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSctrl1FieldMstrMask)
	}
}

type RegisterSctrl1FieldCapture_modeEnumType uint8

const (
	// RegisterSctrl1FieldCapturemodeEnumCapture_mode_0 Capture function is disabled
	RegisterSctrl1FieldCapturemodeEnumCapture_mode_0 RegisterSctrl1FieldCapture_modeEnumType = 0x0

	// RegisterSctrl1FieldCapturemodeEnumCapture_mode_1 Load capture register on rising edge (when IPS=0) or falling edge (when IPS=1) of input
	RegisterSctrl1FieldCapturemodeEnumCapture_mode_1 RegisterSctrl1FieldCapture_modeEnumType = 0x1

	// RegisterSctrl1FieldCapturemodeEnumCapture_mode_2 Load capture register on falling edge (when IPS=0) or rising edge (when IPS=1) of input
	RegisterSctrl1FieldCapturemodeEnumCapture_mode_2 RegisterSctrl1FieldCapture_modeEnumType = 0x2

	// RegisterSctrl1FieldCapturemodeEnumCapture_mode_3 Load capture register on both edges of input
	RegisterSctrl1FieldCapturemodeEnumCapture_mode_3 RegisterSctrl1FieldCapture_modeEnumType = 0x3

	RegisterSctrl1FieldCapturemodeShift = 6
	RegisterSctrl1FieldCapturemodeMask  = 0xc0
)

// GetCapturemode Input Capture Mode
func (r *RegisterSctrl1Type) GetCapturemode() RegisterSctrl1FieldCapture_modeEnumType {
	return RegisterSctrl1FieldCapture_modeEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSctrl1FieldCapturemodeMask) >> RegisterSctrl1FieldCapturemodeShift)
}

// SetCapturemode Input Capture Mode
func (r *RegisterSctrl1Type) SetCapturemode(value RegisterSctrl1FieldCapture_modeEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSctrl1FieldCapturemodeMask)|(uint16(value)<<RegisterSctrl1FieldCapturemodeShift))
}

const (
	RegisterSctrl1FieldInputShift = 8
	RegisterSctrl1FieldInputMask  = 0x100
)

// GetInput External Input Signal
func (r *RegisterSctrl1Type) GetInput() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl1FieldInputMask) != 0
}

const (
	RegisterSctrl1FieldIpsShift = 9
	RegisterSctrl1FieldIpsMask  = 0x200
)

// GetIps Input Polarity Select
func (r *RegisterSctrl1Type) GetIps() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl1FieldIpsMask) != 0
}

// SetIps Input Polarity Select
func (r *RegisterSctrl1Type) SetIps(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSctrl1FieldIpsMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSctrl1FieldIpsMask)
	}
}

const (
	RegisterSctrl1FieldIefieShift = 10
	RegisterSctrl1FieldIefieMask  = 0x400
)

// GetIefie Input Edge Flag Interrupt Enable
func (r *RegisterSctrl1Type) GetIefie() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl1FieldIefieMask) != 0
}

// SetIefie Input Edge Flag Interrupt Enable
func (r *RegisterSctrl1Type) SetIefie(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSctrl1FieldIefieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSctrl1FieldIefieMask)
	}
}

const (
	RegisterSctrl1FieldIefShift = 11
	RegisterSctrl1FieldIefMask  = 0x800
)

// GetIef Input Edge Flag
func (r *RegisterSctrl1Type) GetIef() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl1FieldIefMask) != 0
}

// SetIef Input Edge Flag
func (r *RegisterSctrl1Type) SetIef(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSctrl1FieldIefMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSctrl1FieldIefMask)
	}
}

const (
	RegisterSctrl1FieldTofieShift = 12
	RegisterSctrl1FieldTofieMask  = 0x1000
)

// GetTofie Timer Overflow Flag Interrupt Enable
func (r *RegisterSctrl1Type) GetTofie() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl1FieldTofieMask) != 0
}

// SetTofie Timer Overflow Flag Interrupt Enable
func (r *RegisterSctrl1Type) SetTofie(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSctrl1FieldTofieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSctrl1FieldTofieMask)
	}
}

const (
	RegisterSctrl1FieldTofShift = 13
	RegisterSctrl1FieldTofMask  = 0x2000
)

// GetTof Timer Overflow Flag
func (r *RegisterSctrl1Type) GetTof() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl1FieldTofMask) != 0
}

// SetTof Timer Overflow Flag
func (r *RegisterSctrl1Type) SetTof(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSctrl1FieldTofMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSctrl1FieldTofMask)
	}
}

const (
	RegisterSctrl1FieldTcfieShift = 14
	RegisterSctrl1FieldTcfieMask  = 0x4000
)

// GetTcfie Timer Compare Flag Interrupt Enable
func (r *RegisterSctrl1Type) GetTcfie() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl1FieldTcfieMask) != 0
}

// SetTcfie Timer Compare Flag Interrupt Enable
func (r *RegisterSctrl1Type) SetTcfie(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSctrl1FieldTcfieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSctrl1FieldTcfieMask)
	}
}

const (
	RegisterSctrl1FieldTcfShift = 15
	RegisterSctrl1FieldTcfMask  = 0x8000
)

// GetTcf Timer Compare Flag
func (r *RegisterSctrl1Type) GetTcf() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl1FieldTcfMask) != 0
}

// SetTcf Timer Compare Flag
func (r *RegisterSctrl1Type) SetTcf(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSctrl1FieldTcfMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSctrl1FieldTcfMask)
	}
}

// RegisterCmpld11Type Timer Channel Comparator Load Register 1
type RegisterCmpld11Type uint16

func (r *RegisterCmpld11Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterCmpld11Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterCmpld11Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterCmpld11Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterCmpld11Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterCmpld11FieldComparatorload1Shift = 0
	RegisterCmpld11FieldComparatorload1Mask  = 0xffff
)

// GetComparatorload1 This read/write register is the comparator 1 preload value for the COMP1 register for the corresponding channel in a timer module
func (r *RegisterCmpld11Type) GetComparatorload1() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterCmpld11FieldComparatorload1Mask) >> RegisterCmpld11FieldComparatorload1Shift)
}

// SetComparatorload1 This read/write register is the comparator 1 preload value for the COMP1 register for the corresponding channel in a timer module
func (r *RegisterCmpld11Type) SetComparatorload1(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCmpld11FieldComparatorload1Mask)|(uint16(value)<<RegisterCmpld11FieldComparatorload1Shift))
}

// RegisterCmpld21Type Timer Channel Comparator Load Register 2
type RegisterCmpld21Type uint16

func (r *RegisterCmpld21Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterCmpld21Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterCmpld21Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterCmpld21Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterCmpld21Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterCmpld21FieldComparatorload2Shift = 0
	RegisterCmpld21FieldComparatorload2Mask  = 0xffff
)

// GetComparatorload2 This read/write register is the comparator 2 preload value for the COMP2 register for the corresponding channel in a timer module
func (r *RegisterCmpld21Type) GetComparatorload2() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterCmpld21FieldComparatorload2Mask) >> RegisterCmpld21FieldComparatorload2Shift)
}

// SetComparatorload2 This read/write register is the comparator 2 preload value for the COMP2 register for the corresponding channel in a timer module
func (r *RegisterCmpld21Type) SetComparatorload2(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCmpld21FieldComparatorload2Mask)|(uint16(value)<<RegisterCmpld21FieldComparatorload2Shift))
}

// RegisterCsctrl1Type Timer Channel Comparator Status and Control Register
type RegisterCsctrl1Type uint16

func (r *RegisterCsctrl1Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterCsctrl1Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterCsctrl1Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterCsctrl1Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterCsctrl1Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterCsctrl1FieldCl1EnumType uint8

const (
	// RegisterCsctrl1FieldCl1EnumCl1_0 Never preload
	RegisterCsctrl1FieldCl1EnumCl1_0 RegisterCsctrl1FieldCl1EnumType = 0x0

	// RegisterCsctrl1FieldCl1EnumCl1_1 Load upon successful compare with the value in COMP1
	RegisterCsctrl1FieldCl1EnumCl1_1 RegisterCsctrl1FieldCl1EnumType = 0x1

	// RegisterCsctrl1FieldCl1EnumCl1_2 Load upon successful compare with the value in COMP2
	RegisterCsctrl1FieldCl1EnumCl1_2 RegisterCsctrl1FieldCl1EnumType = 0x2

	RegisterCsctrl1FieldCl1Shift = 0
	RegisterCsctrl1FieldCl1Mask  = 0x3
)

// GetCl1 Compare Load Control 1
func (r *RegisterCsctrl1Type) GetCl1() RegisterCsctrl1FieldCl1EnumType {
	return RegisterCsctrl1FieldCl1EnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCsctrl1FieldCl1Mask) >> RegisterCsctrl1FieldCl1Shift)
}

// SetCl1 Compare Load Control 1
func (r *RegisterCsctrl1Type) SetCl1(value RegisterCsctrl1FieldCl1EnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCsctrl1FieldCl1Mask)|(uint16(value)<<RegisterCsctrl1FieldCl1Shift))
}

type RegisterCsctrl1FieldCl2EnumType uint8

const (
	// RegisterCsctrl1FieldCl2EnumCl2_0 Never preload
	RegisterCsctrl1FieldCl2EnumCl2_0 RegisterCsctrl1FieldCl2EnumType = 0x0

	// RegisterCsctrl1FieldCl2EnumCl2_1 Load upon successful compare with the value in COMP1
	RegisterCsctrl1FieldCl2EnumCl2_1 RegisterCsctrl1FieldCl2EnumType = 0x1

	// RegisterCsctrl1FieldCl2EnumCl2_2 Load upon successful compare with the value in COMP2
	RegisterCsctrl1FieldCl2EnumCl2_2 RegisterCsctrl1FieldCl2EnumType = 0x2

	RegisterCsctrl1FieldCl2Shift = 2
	RegisterCsctrl1FieldCl2Mask  = 0xc
)

// GetCl2 Compare Load Control 2
func (r *RegisterCsctrl1Type) GetCl2() RegisterCsctrl1FieldCl2EnumType {
	return RegisterCsctrl1FieldCl2EnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCsctrl1FieldCl2Mask) >> RegisterCsctrl1FieldCl2Shift)
}

// SetCl2 Compare Load Control 2
func (r *RegisterCsctrl1Type) SetCl2(value RegisterCsctrl1FieldCl2EnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCsctrl1FieldCl2Mask)|(uint16(value)<<RegisterCsctrl1FieldCl2Shift))
}

const (
	RegisterCsctrl1FieldTcf1Shift = 4
	RegisterCsctrl1FieldTcf1Mask  = 0x10
)

// GetTcf1 Timer Compare 1 Interrupt Flag
func (r *RegisterCsctrl1Type) GetTcf1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCsctrl1FieldTcf1Mask) != 0
}

// SetTcf1 Timer Compare 1 Interrupt Flag
func (r *RegisterCsctrl1Type) SetTcf1(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCsctrl1FieldTcf1Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCsctrl1FieldTcf1Mask)
	}
}

const (
	RegisterCsctrl1FieldTcf2Shift = 5
	RegisterCsctrl1FieldTcf2Mask  = 0x20
)

// GetTcf2 Timer Compare 2 Interrupt Flag
func (r *RegisterCsctrl1Type) GetTcf2() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCsctrl1FieldTcf2Mask) != 0
}

// SetTcf2 Timer Compare 2 Interrupt Flag
func (r *RegisterCsctrl1Type) SetTcf2(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCsctrl1FieldTcf2Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCsctrl1FieldTcf2Mask)
	}
}

const (
	RegisterCsctrl1FieldTcf1enShift = 6
	RegisterCsctrl1FieldTcf1enMask  = 0x40
)

// GetTcf1en Timer Compare 1 Interrupt Enable
func (r *RegisterCsctrl1Type) GetTcf1en() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCsctrl1FieldTcf1enMask) != 0
}

// SetTcf1en Timer Compare 1 Interrupt Enable
func (r *RegisterCsctrl1Type) SetTcf1en(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCsctrl1FieldTcf1enMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCsctrl1FieldTcf1enMask)
	}
}

const (
	RegisterCsctrl1FieldTcf2enShift = 7
	RegisterCsctrl1FieldTcf2enMask  = 0x80
)

// GetTcf2en Timer Compare 2 Interrupt Enable
func (r *RegisterCsctrl1Type) GetTcf2en() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCsctrl1FieldTcf2enMask) != 0
}

// SetTcf2en Timer Compare 2 Interrupt Enable
func (r *RegisterCsctrl1Type) SetTcf2en(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCsctrl1FieldTcf2enMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCsctrl1FieldTcf2enMask)
	}
}

type RegisterCsctrl1FieldUpEnumType bool

const (
	// RegisterCsctrl1FieldUpEnumUp_0 The last count was in the DOWN direction.
	RegisterCsctrl1FieldUpEnumUp_0 RegisterCsctrl1FieldUpEnumType = false

	// RegisterCsctrl1FieldUpEnumUp_1 The last count was in the UP direction.
	RegisterCsctrl1FieldUpEnumUp_1 RegisterCsctrl1FieldUpEnumType = true

	RegisterCsctrl1FieldUpShift = 9
	RegisterCsctrl1FieldUpMask  = 0x200
)

// GetUp Counting Direction Indicator
func (r *RegisterCsctrl1Type) GetUp() RegisterCsctrl1FieldUpEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCsctrl1FieldUpMask) != 0
}

type RegisterCsctrl1FieldTciEnumType bool

const (
	// RegisterCsctrl1FieldTciEnumTci_0 Stop counter upon receiving a second trigger event while still counting from the first trigger event.
	RegisterCsctrl1FieldTciEnumTci_0 RegisterCsctrl1FieldTciEnumType = false

	// RegisterCsctrl1FieldTciEnumTci_1 Reload the counter upon receiving a second trigger event while still counting from the first trigger event.
	RegisterCsctrl1FieldTciEnumTci_1 RegisterCsctrl1FieldTciEnumType = true

	RegisterCsctrl1FieldTciShift = 10
	RegisterCsctrl1FieldTciMask  = 0x400
)

// GetTci Triggered Count Initialization Control
func (r *RegisterCsctrl1Type) GetTci() RegisterCsctrl1FieldTciEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCsctrl1FieldTciMask) != 0
}

// SetTci Triggered Count Initialization Control
func (r *RegisterCsctrl1Type) SetTci(value RegisterCsctrl1FieldTciEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCsctrl1FieldTciMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCsctrl1FieldTciMask)
	}
}

type RegisterCsctrl1FieldRocEnumType bool

const (
	// RegisterCsctrl1FieldRocEnumRoc_0 Do not reload the counter on a capture event.
	RegisterCsctrl1FieldRocEnumRoc_0 RegisterCsctrl1FieldRocEnumType = false

	// RegisterCsctrl1FieldRocEnumRoc_1 Reload the counter on a capture event.
	RegisterCsctrl1FieldRocEnumRoc_1 RegisterCsctrl1FieldRocEnumType = true

	RegisterCsctrl1FieldRocShift = 11
	RegisterCsctrl1FieldRocMask  = 0x800
)

// GetRoc Reload on Capture
func (r *RegisterCsctrl1Type) GetRoc() RegisterCsctrl1FieldRocEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCsctrl1FieldRocMask) != 0
}

// SetRoc Reload on Capture
func (r *RegisterCsctrl1Type) SetRoc(value RegisterCsctrl1FieldRocEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCsctrl1FieldRocMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCsctrl1FieldRocMask)
	}
}

type RegisterCsctrl1FieldAlt_loadEnumType bool

const (
	// RegisterCsctrl1FieldAltloadEnumAlt_load_0 Counter can be re-initialized only with the LOAD register.
	RegisterCsctrl1FieldAltloadEnumAlt_load_0 RegisterCsctrl1FieldAlt_loadEnumType = false

	// RegisterCsctrl1FieldAltloadEnumAlt_load_1 Counter can be re-initialized with the LOAD or CMPLD2 registers depending on count direction.
	RegisterCsctrl1FieldAltloadEnumAlt_load_1 RegisterCsctrl1FieldAlt_loadEnumType = true

	RegisterCsctrl1FieldAltloadShift = 12
	RegisterCsctrl1FieldAltloadMask  = 0x1000
)

// GetAltload Alternative Load Enable
func (r *RegisterCsctrl1Type) GetAltload() RegisterCsctrl1FieldAlt_loadEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCsctrl1FieldAltloadMask) != 0
}

// SetAltload Alternative Load Enable
func (r *RegisterCsctrl1Type) SetAltload(value RegisterCsctrl1FieldAlt_loadEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCsctrl1FieldAltloadMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCsctrl1FieldAltloadMask)
	}
}

type RegisterCsctrl1FieldFaultEnumType bool

const (
	// RegisterCsctrl1FieldFaultEnumFault_0 Fault function disabled.
	RegisterCsctrl1FieldFaultEnumFault_0 RegisterCsctrl1FieldFaultEnumType = false

	// RegisterCsctrl1FieldFaultEnumFault_1 Fault function enabled.
	RegisterCsctrl1FieldFaultEnumFault_1 RegisterCsctrl1FieldFaultEnumType = true

	RegisterCsctrl1FieldFaultShift = 13
	RegisterCsctrl1FieldFaultMask  = 0x2000
)

// GetFault Fault Enable
func (r *RegisterCsctrl1Type) GetFault() RegisterCsctrl1FieldFaultEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCsctrl1FieldFaultMask) != 0
}

// SetFault Fault Enable
func (r *RegisterCsctrl1Type) SetFault(value RegisterCsctrl1FieldFaultEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCsctrl1FieldFaultMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCsctrl1FieldFaultMask)
	}
}

type RegisterCsctrl1FieldDbg_enEnumType uint8

const (
	// RegisterCsctrl1FieldDbgenEnumDbg_en_0 Continue with normal operation during debug mode. (default)
	RegisterCsctrl1FieldDbgenEnumDbg_en_0 RegisterCsctrl1FieldDbg_enEnumType = 0x0

	// RegisterCsctrl1FieldDbgenEnumDbg_en_1 Halt TMR counter during debug mode.
	RegisterCsctrl1FieldDbgenEnumDbg_en_1 RegisterCsctrl1FieldDbg_enEnumType = 0x1

	// RegisterCsctrl1FieldDbgenEnumDbg_en_2 Force TMR output to logic 0 (prior to consideration of SCTRL[OPS]).
	RegisterCsctrl1FieldDbgenEnumDbg_en_2 RegisterCsctrl1FieldDbg_enEnumType = 0x2

	// RegisterCsctrl1FieldDbgenEnumDbg_en_3 Both halt counter and force output to 0 during debug mode.
	RegisterCsctrl1FieldDbgenEnumDbg_en_3 RegisterCsctrl1FieldDbg_enEnumType = 0x3

	RegisterCsctrl1FieldDbgenShift = 14
	RegisterCsctrl1FieldDbgenMask  = 0xc000
)

// GetDbgen Debug Actions Enable
func (r *RegisterCsctrl1Type) GetDbgen() RegisterCsctrl1FieldDbg_enEnumType {
	return RegisterCsctrl1FieldDbg_enEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCsctrl1FieldDbgenMask) >> RegisterCsctrl1FieldDbgenShift)
}

// SetDbgen Debug Actions Enable
func (r *RegisterCsctrl1Type) SetDbgen(value RegisterCsctrl1FieldDbg_enEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCsctrl1FieldDbgenMask)|(uint16(value)<<RegisterCsctrl1FieldDbgenShift))
}

// RegisterFilt1Type Timer Channel Input Filter Register
type RegisterFilt1Type uint16

func (r *RegisterFilt1Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterFilt1Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterFilt1Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterFilt1Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterFilt1Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterFilt1FieldFiltperShift = 0
	RegisterFilt1FieldFiltperMask  = 0xff
)

// GetFiltper Input Filter Sample Period
func (r *RegisterFilt1Type) GetFiltper() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterFilt1FieldFiltperMask) >> RegisterFilt1FieldFiltperShift)
}

// SetFiltper Input Filter Sample Period
func (r *RegisterFilt1Type) SetFiltper(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterFilt1FieldFiltperMask)|(uint16(value)<<RegisterFilt1FieldFiltperShift))
}

const (
	RegisterFilt1FieldFiltcntShift = 8
	RegisterFilt1FieldFiltcntMask  = 0x700
)

// GetFiltcnt Input Filter Sample Count
func (r *RegisterFilt1Type) GetFiltcnt() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterFilt1FieldFiltcntMask) >> RegisterFilt1FieldFiltcntShift)
}

// SetFiltcnt Input Filter Sample Count
func (r *RegisterFilt1Type) SetFiltcnt(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterFilt1FieldFiltcntMask)|(uint16(value)<<RegisterFilt1FieldFiltcntShift))
}

// RegisterDma1Type Timer Channel DMA Enable Register
type RegisterDma1Type uint16

func (r *RegisterDma1Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterDma1Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterDma1Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterDma1Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterDma1Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterDma1FieldIefdeShift = 0
	RegisterDma1FieldIefdeMask  = 0x1
)

// GetIefde Input Edge Flag DMA Enable
func (r *RegisterDma1Type) GetIefde() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterDma1FieldIefdeMask) != 0
}

// SetIefde Input Edge Flag DMA Enable
func (r *RegisterDma1Type) SetIefde(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterDma1FieldIefdeMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterDma1FieldIefdeMask)
	}
}

const (
	RegisterDma1FieldCmpld1deShift = 1
	RegisterDma1FieldCmpld1deMask  = 0x2
)

// GetCmpld1de Comparator Preload Register 1 DMA Enable
func (r *RegisterDma1Type) GetCmpld1de() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterDma1FieldCmpld1deMask) != 0
}

// SetCmpld1de Comparator Preload Register 1 DMA Enable
func (r *RegisterDma1Type) SetCmpld1de(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterDma1FieldCmpld1deMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterDma1FieldCmpld1deMask)
	}
}

const (
	RegisterDma1FieldCmpld2deShift = 2
	RegisterDma1FieldCmpld2deMask  = 0x4
)

// GetCmpld2de Comparator Preload Register 2 DMA Enable
func (r *RegisterDma1Type) GetCmpld2de() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterDma1FieldCmpld2deMask) != 0
}

// SetCmpld2de Comparator Preload Register 2 DMA Enable
func (r *RegisterDma1Type) SetCmpld2de(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterDma1FieldCmpld2deMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterDma1FieldCmpld2deMask)
	}
}

// RegisterComp12Type Timer Channel Compare Register 1
type RegisterComp12Type uint16

func (r *RegisterComp12Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterComp12Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterComp12Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterComp12Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterComp12Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterComp12FieldComparison1Shift = 0
	RegisterComp12FieldComparison1Mask  = 0xffff
)

// GetComparison1 Comparison Value 1
func (r *RegisterComp12Type) GetComparison1() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterComp12FieldComparison1Mask) >> RegisterComp12FieldComparison1Shift)
}

// SetComparison1 Comparison Value 1
func (r *RegisterComp12Type) SetComparison1(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterComp12FieldComparison1Mask)|(uint16(value)<<RegisterComp12FieldComparison1Shift))
}

// RegisterComp22Type Timer Channel Compare Register 2
type RegisterComp22Type uint16

func (r *RegisterComp22Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterComp22Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterComp22Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterComp22Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterComp22Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterComp22FieldComparison2Shift = 0
	RegisterComp22FieldComparison2Mask  = 0xffff
)

// GetComparison2 Comparison Value 2
func (r *RegisterComp22Type) GetComparison2() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterComp22FieldComparison2Mask) >> RegisterComp22FieldComparison2Shift)
}

// SetComparison2 Comparison Value 2
func (r *RegisterComp22Type) SetComparison2(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterComp22FieldComparison2Mask)|(uint16(value)<<RegisterComp22FieldComparison2Shift))
}

// RegisterCapt2Type Timer Channel Capture Register
type RegisterCapt2Type uint16

func (r *RegisterCapt2Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterCapt2Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterCapt2Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterCapt2Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterCapt2Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterCapt2FieldCaptureShift = 0
	RegisterCapt2FieldCaptureMask  = 0xffff
)

// GetCapture Capture Value
func (r *RegisterCapt2Type) GetCapture() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterCapt2FieldCaptureMask) >> RegisterCapt2FieldCaptureShift)
}

// SetCapture Capture Value
func (r *RegisterCapt2Type) SetCapture(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCapt2FieldCaptureMask)|(uint16(value)<<RegisterCapt2FieldCaptureShift))
}

// RegisterLoad2Type Timer Channel Load Register
type RegisterLoad2Type uint16

func (r *RegisterLoad2Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterLoad2Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterLoad2Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterLoad2Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterLoad2Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterLoad2FieldLoadShift = 0
	RegisterLoad2FieldLoadMask  = 0xffff
)

// GetLoad Timer Load Register
func (r *RegisterLoad2Type) GetLoad() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterLoad2FieldLoadMask) >> RegisterLoad2FieldLoadShift)
}

// SetLoad Timer Load Register
func (r *RegisterLoad2Type) SetLoad(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterLoad2FieldLoadMask)|(uint16(value)<<RegisterLoad2FieldLoadShift))
}

// RegisterHold2Type Timer Channel Hold Register
type RegisterHold2Type uint16

func (r *RegisterHold2Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterHold2Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterHold2Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterHold2Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterHold2Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterHold2FieldHoldShift = 0
	RegisterHold2FieldHoldMask  = 0xffff
)

// GetHold This read/write register stores the counter's values of specific channels whenever any of the four counters within a module is read
func (r *RegisterHold2Type) GetHold() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterHold2FieldHoldMask) >> RegisterHold2FieldHoldShift)
}

// SetHold This read/write register stores the counter's values of specific channels whenever any of the four counters within a module is read
func (r *RegisterHold2Type) SetHold(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterHold2FieldHoldMask)|(uint16(value)<<RegisterHold2FieldHoldShift))
}

// RegisterCntr2Type Timer Channel Counter Register
type RegisterCntr2Type uint16

func (r *RegisterCntr2Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterCntr2Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterCntr2Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterCntr2Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterCntr2Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterCntr2FieldCounterShift = 0
	RegisterCntr2FieldCounterMask  = 0xffff
)

// GetCounter This read/write register is the counter for the corresponding channel in a timer module.
func (r *RegisterCntr2Type) GetCounter() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterCntr2FieldCounterMask) >> RegisterCntr2FieldCounterShift)
}

// SetCounter This read/write register is the counter for the corresponding channel in a timer module.
func (r *RegisterCntr2Type) SetCounter(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCntr2FieldCounterMask)|(uint16(value)<<RegisterCntr2FieldCounterShift))
}

// RegisterCtrl2Type Timer Channel Control Register
type RegisterCtrl2Type uint16

func (r *RegisterCtrl2Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterCtrl2Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterCtrl2Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterCtrl2Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterCtrl2Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterCtrl2FieldOutmodeEnumType uint8

const (
	// RegisterCtrl2FieldOutmodeEnumOutmode_0 Asserted while counter is active
	RegisterCtrl2FieldOutmodeEnumOutmode_0 RegisterCtrl2FieldOutmodeEnumType = 0x0

	// RegisterCtrl2FieldOutmodeEnumOutmode_1 Clear OFLAG output on successful compare
	RegisterCtrl2FieldOutmodeEnumOutmode_1 RegisterCtrl2FieldOutmodeEnumType = 0x1

	// RegisterCtrl2FieldOutmodeEnumOutmode_2 Set OFLAG output on successful compare
	RegisterCtrl2FieldOutmodeEnumOutmode_2 RegisterCtrl2FieldOutmodeEnumType = 0x2

	// RegisterCtrl2FieldOutmodeEnumOutmode_3 Toggle OFLAG output on successful compare
	RegisterCtrl2FieldOutmodeEnumOutmode_3 RegisterCtrl2FieldOutmodeEnumType = 0x3

	// RegisterCtrl2FieldOutmodeEnumOutmode_4 Toggle OFLAG output using alternating compare registers
	RegisterCtrl2FieldOutmodeEnumOutmode_4 RegisterCtrl2FieldOutmodeEnumType = 0x4

	// RegisterCtrl2FieldOutmodeEnumOutmode_5 Set on compare, cleared on secondary source input edge
	RegisterCtrl2FieldOutmodeEnumOutmode_5 RegisterCtrl2FieldOutmodeEnumType = 0x5

	// RegisterCtrl2FieldOutmodeEnumOutmode_6 Set on compare, cleared on counter rollover
	RegisterCtrl2FieldOutmodeEnumOutmode_6 RegisterCtrl2FieldOutmodeEnumType = 0x6

	// RegisterCtrl2FieldOutmodeEnumOutmode_7 Enable gated clock output while counter is active
	RegisterCtrl2FieldOutmodeEnumOutmode_7 RegisterCtrl2FieldOutmodeEnumType = 0x7

	RegisterCtrl2FieldOutmodeShift = 0
	RegisterCtrl2FieldOutmodeMask  = 0x7
)

// GetOutmode Output Mode
func (r *RegisterCtrl2Type) GetOutmode() RegisterCtrl2FieldOutmodeEnumType {
	return RegisterCtrl2FieldOutmodeEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCtrl2FieldOutmodeMask) >> RegisterCtrl2FieldOutmodeShift)
}

// SetOutmode Output Mode
func (r *RegisterCtrl2Type) SetOutmode(value RegisterCtrl2FieldOutmodeEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCtrl2FieldOutmodeMask)|(uint16(value)<<RegisterCtrl2FieldOutmodeShift))
}

type RegisterCtrl2FieldCoinitEnumType bool

const (
	// RegisterCtrl2FieldCoinitEnumCoinit_0 Co-channel counter/timers cannot force a re-initialization of this counter/timer
	RegisterCtrl2FieldCoinitEnumCoinit_0 RegisterCtrl2FieldCoinitEnumType = false

	// RegisterCtrl2FieldCoinitEnumCoinit_1 Co-channel counter/timers may force a re-initialization of this counter/timer
	RegisterCtrl2FieldCoinitEnumCoinit_1 RegisterCtrl2FieldCoinitEnumType = true

	RegisterCtrl2FieldCoinitShift = 3
	RegisterCtrl2FieldCoinitMask  = 0x8
)

// GetCoinit Co-Channel Initialization
func (r *RegisterCtrl2Type) GetCoinit() RegisterCtrl2FieldCoinitEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrl2FieldCoinitMask) != 0
}

// SetCoinit Co-Channel Initialization
func (r *RegisterCtrl2Type) SetCoinit(value RegisterCtrl2FieldCoinitEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrl2FieldCoinitMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrl2FieldCoinitMask)
	}
}

type RegisterCtrl2FieldDirEnumType bool

const (
	// RegisterCtrl2FieldDirEnumDir_0 Count up.
	RegisterCtrl2FieldDirEnumDir_0 RegisterCtrl2FieldDirEnumType = false

	// RegisterCtrl2FieldDirEnumDir_1 Count down.
	RegisterCtrl2FieldDirEnumDir_1 RegisterCtrl2FieldDirEnumType = true

	RegisterCtrl2FieldDirShift = 4
	RegisterCtrl2FieldDirMask  = 0x10
)

// GetDir Count Direction
func (r *RegisterCtrl2Type) GetDir() RegisterCtrl2FieldDirEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrl2FieldDirMask) != 0
}

// SetDir Count Direction
func (r *RegisterCtrl2Type) SetDir(value RegisterCtrl2FieldDirEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrl2FieldDirMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrl2FieldDirMask)
	}
}

type RegisterCtrl2FieldLengthEnumType bool

const (
	// RegisterCtrl2FieldLengthEnumLength_0 Count until roll over at $FFFF and continue from $0000.
	RegisterCtrl2FieldLengthEnumLength_0 RegisterCtrl2FieldLengthEnumType = false

	// RegisterCtrl2FieldLengthEnumLength_1 Count until compare, then re-initialize. If counting up, a successful compare occurs when the counter reaches a COMP1 value. If counting down, a successful compare occurs when the counter reaches a COMP2 value. When output mode $4 is used, alternating values of COMP1 and COMP2 are used to generate successful comparisons. For example, the counter counts until a COMP1 value is reached, re-initializes, counts until COMP2 value is reached, re-initializes, counts until COMP1 value is reached, and so on.
	RegisterCtrl2FieldLengthEnumLength_1 RegisterCtrl2FieldLengthEnumType = true

	RegisterCtrl2FieldLengthShift = 5
	RegisterCtrl2FieldLengthMask  = 0x20
)

// GetLength Count Length
func (r *RegisterCtrl2Type) GetLength() RegisterCtrl2FieldLengthEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrl2FieldLengthMask) != 0
}

// SetLength Count Length
func (r *RegisterCtrl2Type) SetLength(value RegisterCtrl2FieldLengthEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrl2FieldLengthMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrl2FieldLengthMask)
	}
}

type RegisterCtrl2FieldOnceEnumType bool

const (
	// RegisterCtrl2FieldOnceEnumOnce_0 Count repeatedly.
	RegisterCtrl2FieldOnceEnumOnce_0 RegisterCtrl2FieldOnceEnumType = false

	// RegisterCtrl2FieldOnceEnumOnce_1 Count until compare and then stop. If counting up, a successful compare occurs when the counter reaches a COMP1 value. If counting down, a successful compare occurs when the counter reaches a COMP2 value. When output mode $4 is used, the counter re-initializes after reaching the COMP1 value, continues to count to the COMP2 value, and then stops.
	RegisterCtrl2FieldOnceEnumOnce_1 RegisterCtrl2FieldOnceEnumType = true

	RegisterCtrl2FieldOnceShift = 6
	RegisterCtrl2FieldOnceMask  = 0x40
)

// GetOnce Count Once
func (r *RegisterCtrl2Type) GetOnce() RegisterCtrl2FieldOnceEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrl2FieldOnceMask) != 0
}

// SetOnce Count Once
func (r *RegisterCtrl2Type) SetOnce(value RegisterCtrl2FieldOnceEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrl2FieldOnceMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrl2FieldOnceMask)
	}
}

type RegisterCtrl2FieldScsEnumType uint8

const (
	// RegisterCtrl2FieldScsEnumScs_0 Counter 0 input pin
	RegisterCtrl2FieldScsEnumScs_0 RegisterCtrl2FieldScsEnumType = 0x0

	// RegisterCtrl2FieldScsEnumScs_1 Counter 1 input pin
	RegisterCtrl2FieldScsEnumScs_1 RegisterCtrl2FieldScsEnumType = 0x1

	// RegisterCtrl2FieldScsEnumScs_2 Counter 2 input pin
	RegisterCtrl2FieldScsEnumScs_2 RegisterCtrl2FieldScsEnumType = 0x2

	// RegisterCtrl2FieldScsEnumScs_3 Counter 3 input pin
	RegisterCtrl2FieldScsEnumScs_3 RegisterCtrl2FieldScsEnumType = 0x3

	RegisterCtrl2FieldScsShift = 7
	RegisterCtrl2FieldScsMask  = 0x180
)

// GetScs Secondary Count Source
func (r *RegisterCtrl2Type) GetScs() RegisterCtrl2FieldScsEnumType {
	return RegisterCtrl2FieldScsEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCtrl2FieldScsMask) >> RegisterCtrl2FieldScsShift)
}

// SetScs Secondary Count Source
func (r *RegisterCtrl2Type) SetScs(value RegisterCtrl2FieldScsEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCtrl2FieldScsMask)|(uint16(value)<<RegisterCtrl2FieldScsShift))
}

type RegisterCtrl2FieldPcsEnumType uint8

const (
	// RegisterCtrl2FieldPcsEnumPcs_0 Counter 0 input pin
	RegisterCtrl2FieldPcsEnumPcs_0 RegisterCtrl2FieldPcsEnumType = 0x0

	// RegisterCtrl2FieldPcsEnumPcs_1 Counter 1 input pin
	RegisterCtrl2FieldPcsEnumPcs_1 RegisterCtrl2FieldPcsEnumType = 0x1

	// RegisterCtrl2FieldPcsEnumPcs_2 Counter 2 input pin
	RegisterCtrl2FieldPcsEnumPcs_2 RegisterCtrl2FieldPcsEnumType = 0x2

	// RegisterCtrl2FieldPcsEnumPcs_3 Counter 3 input pin
	RegisterCtrl2FieldPcsEnumPcs_3 RegisterCtrl2FieldPcsEnumType = 0x3

	// RegisterCtrl2FieldPcsEnumPcs_4 Counter 0 output
	RegisterCtrl2FieldPcsEnumPcs_4 RegisterCtrl2FieldPcsEnumType = 0x4

	// RegisterCtrl2FieldPcsEnumPcs_5 Counter 1 output
	RegisterCtrl2FieldPcsEnumPcs_5 RegisterCtrl2FieldPcsEnumType = 0x5

	// RegisterCtrl2FieldPcsEnumPcs_6 Counter 2 output
	RegisterCtrl2FieldPcsEnumPcs_6 RegisterCtrl2FieldPcsEnumType = 0x6

	// RegisterCtrl2FieldPcsEnumPcs_7 Counter 3 output
	RegisterCtrl2FieldPcsEnumPcs_7 RegisterCtrl2FieldPcsEnumType = 0x7

	// RegisterCtrl2FieldPcsEnumPcs_8 IP bus clock divide by 1 prescaler
	RegisterCtrl2FieldPcsEnumPcs_8 RegisterCtrl2FieldPcsEnumType = 0x8

	// RegisterCtrl2FieldPcsEnumPcs_9 IP bus clock divide by 2 prescaler
	RegisterCtrl2FieldPcsEnumPcs_9 RegisterCtrl2FieldPcsEnumType = 0x9

	// RegisterCtrl2FieldPcsEnumPcs_10 IP bus clock divide by 4 prescaler
	RegisterCtrl2FieldPcsEnumPcs_10 RegisterCtrl2FieldPcsEnumType = 0xa

	// RegisterCtrl2FieldPcsEnumPcs_11 IP bus clock divide by 8 prescaler
	RegisterCtrl2FieldPcsEnumPcs_11 RegisterCtrl2FieldPcsEnumType = 0xb

	// RegisterCtrl2FieldPcsEnumPcs_12 IP bus clock divide by 16 prescaler
	RegisterCtrl2FieldPcsEnumPcs_12 RegisterCtrl2FieldPcsEnumType = 0xc

	// RegisterCtrl2FieldPcsEnumPcs_13 IP bus clock divide by 32 prescaler
	RegisterCtrl2FieldPcsEnumPcs_13 RegisterCtrl2FieldPcsEnumType = 0xd

	// RegisterCtrl2FieldPcsEnumPcs_14 IP bus clock divide by 64 prescaler
	RegisterCtrl2FieldPcsEnumPcs_14 RegisterCtrl2FieldPcsEnumType = 0xe

	// RegisterCtrl2FieldPcsEnumPcs_15 IP bus clock divide by 128 prescaler
	RegisterCtrl2FieldPcsEnumPcs_15 RegisterCtrl2FieldPcsEnumType = 0xf

	RegisterCtrl2FieldPcsShift = 9
	RegisterCtrl2FieldPcsMask  = 0x1e00
)

// GetPcs Primary Count Source
func (r *RegisterCtrl2Type) GetPcs() RegisterCtrl2FieldPcsEnumType {
	return RegisterCtrl2FieldPcsEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCtrl2FieldPcsMask) >> RegisterCtrl2FieldPcsShift)
}

// SetPcs Primary Count Source
func (r *RegisterCtrl2Type) SetPcs(value RegisterCtrl2FieldPcsEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCtrl2FieldPcsMask)|(uint16(value)<<RegisterCtrl2FieldPcsShift))
}

type RegisterCtrl2FieldCmEnumType uint8

const (
	// RegisterCtrl2FieldCmEnumCm_0 No operation
	RegisterCtrl2FieldCmEnumCm_0 RegisterCtrl2FieldCmEnumType = 0x0

	// RegisterCtrl2FieldCmEnumCm_1 Count rising edges of primary sourceRising edges are counted only when SCTRL[IPS] = 0. Falling edges are counted when SCTRL[IPS] = 1. If the primary count source is IP bus clock divide by 1, only rising edges are counted regardless of the value of SCTRL[IPS].
	RegisterCtrl2FieldCmEnumCm_1 RegisterCtrl2FieldCmEnumType = 0x1

	// RegisterCtrl2FieldCmEnumCm_2 Count rising and falling edges of primary sourceIP bus clock divide by 1 cannot be used as a primary count source in edge count mode.
	RegisterCtrl2FieldCmEnumCm_2 RegisterCtrl2FieldCmEnumType = 0x2

	// RegisterCtrl2FieldCmEnumCm_3 Count rising edges of primary source while secondary input high active
	RegisterCtrl2FieldCmEnumCm_3 RegisterCtrl2FieldCmEnumType = 0x3

	// RegisterCtrl2FieldCmEnumCm_4 Quadrature count mode, uses primary and secondary sources
	RegisterCtrl2FieldCmEnumCm_4 RegisterCtrl2FieldCmEnumType = 0x4

	// RegisterCtrl2FieldCmEnumCm_5 Count rising edges of primary source; secondary source specifies directionRising edges are counted only when SCTRL[IPS] = 0. Falling edges are counted when SCTRL[IPS] = 1.
	RegisterCtrl2FieldCmEnumCm_5 RegisterCtrl2FieldCmEnumType = 0x5

	// RegisterCtrl2FieldCmEnumCm_6 Edge of secondary source triggers primary count until compare
	RegisterCtrl2FieldCmEnumCm_6 RegisterCtrl2FieldCmEnumType = 0x6

	// RegisterCtrl2FieldCmEnumCm_7 Cascaded counter mode (up/down)The primary count source must be set to one of the counter outputs.
	RegisterCtrl2FieldCmEnumCm_7 RegisterCtrl2FieldCmEnumType = 0x7

	RegisterCtrl2FieldCmShift = 13
	RegisterCtrl2FieldCmMask  = 0xe000
)

// GetCm Count Mode
func (r *RegisterCtrl2Type) GetCm() RegisterCtrl2FieldCmEnumType {
	return RegisterCtrl2FieldCmEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCtrl2FieldCmMask) >> RegisterCtrl2FieldCmShift)
}

// SetCm Count Mode
func (r *RegisterCtrl2Type) SetCm(value RegisterCtrl2FieldCmEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCtrl2FieldCmMask)|(uint16(value)<<RegisterCtrl2FieldCmShift))
}

// RegisterSctrl2Type Timer Channel Status and Control Register
type RegisterSctrl2Type uint16

func (r *RegisterSctrl2Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSctrl2Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSctrl2Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSctrl2Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSctrl2Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterSctrl2FieldOenEnumType bool

const (
	// RegisterSctrl2FieldOenEnumOen_0 The external pin is configured as an input.
	RegisterSctrl2FieldOenEnumOen_0 RegisterSctrl2FieldOenEnumType = false

	// RegisterSctrl2FieldOenEnumOen_1 The OFLAG output signal is driven on the external pin. Other timer groups using this external pin as their input see the driven value. The polarity of the signal is determined by OPS.
	RegisterSctrl2FieldOenEnumOen_1 RegisterSctrl2FieldOenEnumType = true

	RegisterSctrl2FieldOenShift = 0
	RegisterSctrl2FieldOenMask  = 0x1
)

// GetOen Output Enable
func (r *RegisterSctrl2Type) GetOen() RegisterSctrl2FieldOenEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl2FieldOenMask) != 0
}

// SetOen Output Enable
func (r *RegisterSctrl2Type) SetOen(value RegisterSctrl2FieldOenEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSctrl2FieldOenMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSctrl2FieldOenMask)
	}
}

type RegisterSctrl2FieldOpsEnumType bool

const (
	// RegisterSctrl2FieldOpsEnumOps_0 True polarity.
	RegisterSctrl2FieldOpsEnumOps_0 RegisterSctrl2FieldOpsEnumType = false

	// RegisterSctrl2FieldOpsEnumOps_1 Inverted polarity.
	RegisterSctrl2FieldOpsEnumOps_1 RegisterSctrl2FieldOpsEnumType = true

	RegisterSctrl2FieldOpsShift = 1
	RegisterSctrl2FieldOpsMask  = 0x2
)

// GetOps Output Polarity Select
func (r *RegisterSctrl2Type) GetOps() RegisterSctrl2FieldOpsEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl2FieldOpsMask) != 0
}

// SetOps Output Polarity Select
func (r *RegisterSctrl2Type) SetOps(value RegisterSctrl2FieldOpsEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSctrl2FieldOpsMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSctrl2FieldOpsMask)
	}
}

const (
	RegisterSctrl2FieldForceShift = 2
	RegisterSctrl2FieldForceMask  = 0x4
)

// GetForce Force OFLAG Output
func (r *RegisterSctrl2Type) GetForce() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl2FieldForceMask) != 0
}

// SetForce Force OFLAG Output
func (r *RegisterSctrl2Type) SetForce(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSctrl2FieldForceMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSctrl2FieldForceMask)
	}
}

const (
	RegisterSctrl2FieldValShift = 3
	RegisterSctrl2FieldValMask  = 0x8
)

// GetVal Forced OFLAG Value
func (r *RegisterSctrl2Type) GetVal() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl2FieldValMask) != 0
}

// SetVal Forced OFLAG Value
func (r *RegisterSctrl2Type) SetVal(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSctrl2FieldValMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSctrl2FieldValMask)
	}
}

const (
	RegisterSctrl2FieldEeofShift = 4
	RegisterSctrl2FieldEeofMask  = 0x10
)

// GetEeof Enable External OFLAG Force
func (r *RegisterSctrl2Type) GetEeof() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl2FieldEeofMask) != 0
}

// SetEeof Enable External OFLAG Force
func (r *RegisterSctrl2Type) SetEeof(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSctrl2FieldEeofMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSctrl2FieldEeofMask)
	}
}

const (
	RegisterSctrl2FieldMstrShift = 5
	RegisterSctrl2FieldMstrMask  = 0x20
)

// GetMstr Master Mode
func (r *RegisterSctrl2Type) GetMstr() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl2FieldMstrMask) != 0
}

// SetMstr Master Mode
func (r *RegisterSctrl2Type) SetMstr(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSctrl2FieldMstrMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSctrl2FieldMstrMask)
	}
}

type RegisterSctrl2FieldCapture_modeEnumType uint8

const (
	// RegisterSctrl2FieldCapturemodeEnumCapture_mode_0 Capture function is disabled
	RegisterSctrl2FieldCapturemodeEnumCapture_mode_0 RegisterSctrl2FieldCapture_modeEnumType = 0x0

	// RegisterSctrl2FieldCapturemodeEnumCapture_mode_1 Load capture register on rising edge (when IPS=0) or falling edge (when IPS=1) of input
	RegisterSctrl2FieldCapturemodeEnumCapture_mode_1 RegisterSctrl2FieldCapture_modeEnumType = 0x1

	// RegisterSctrl2FieldCapturemodeEnumCapture_mode_2 Load capture register on falling edge (when IPS=0) or rising edge (when IPS=1) of input
	RegisterSctrl2FieldCapturemodeEnumCapture_mode_2 RegisterSctrl2FieldCapture_modeEnumType = 0x2

	// RegisterSctrl2FieldCapturemodeEnumCapture_mode_3 Load capture register on both edges of input
	RegisterSctrl2FieldCapturemodeEnumCapture_mode_3 RegisterSctrl2FieldCapture_modeEnumType = 0x3

	RegisterSctrl2FieldCapturemodeShift = 6
	RegisterSctrl2FieldCapturemodeMask  = 0xc0
)

// GetCapturemode Input Capture Mode
func (r *RegisterSctrl2Type) GetCapturemode() RegisterSctrl2FieldCapture_modeEnumType {
	return RegisterSctrl2FieldCapture_modeEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSctrl2FieldCapturemodeMask) >> RegisterSctrl2FieldCapturemodeShift)
}

// SetCapturemode Input Capture Mode
func (r *RegisterSctrl2Type) SetCapturemode(value RegisterSctrl2FieldCapture_modeEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSctrl2FieldCapturemodeMask)|(uint16(value)<<RegisterSctrl2FieldCapturemodeShift))
}

const (
	RegisterSctrl2FieldInputShift = 8
	RegisterSctrl2FieldInputMask  = 0x100
)

// GetInput External Input Signal
func (r *RegisterSctrl2Type) GetInput() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl2FieldInputMask) != 0
}

const (
	RegisterSctrl2FieldIpsShift = 9
	RegisterSctrl2FieldIpsMask  = 0x200
)

// GetIps Input Polarity Select
func (r *RegisterSctrl2Type) GetIps() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl2FieldIpsMask) != 0
}

// SetIps Input Polarity Select
func (r *RegisterSctrl2Type) SetIps(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSctrl2FieldIpsMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSctrl2FieldIpsMask)
	}
}

const (
	RegisterSctrl2FieldIefieShift = 10
	RegisterSctrl2FieldIefieMask  = 0x400
)

// GetIefie Input Edge Flag Interrupt Enable
func (r *RegisterSctrl2Type) GetIefie() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl2FieldIefieMask) != 0
}

// SetIefie Input Edge Flag Interrupt Enable
func (r *RegisterSctrl2Type) SetIefie(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSctrl2FieldIefieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSctrl2FieldIefieMask)
	}
}

const (
	RegisterSctrl2FieldIefShift = 11
	RegisterSctrl2FieldIefMask  = 0x800
)

// GetIef Input Edge Flag
func (r *RegisterSctrl2Type) GetIef() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl2FieldIefMask) != 0
}

// SetIef Input Edge Flag
func (r *RegisterSctrl2Type) SetIef(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSctrl2FieldIefMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSctrl2FieldIefMask)
	}
}

const (
	RegisterSctrl2FieldTofieShift = 12
	RegisterSctrl2FieldTofieMask  = 0x1000
)

// GetTofie Timer Overflow Flag Interrupt Enable
func (r *RegisterSctrl2Type) GetTofie() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl2FieldTofieMask) != 0
}

// SetTofie Timer Overflow Flag Interrupt Enable
func (r *RegisterSctrl2Type) SetTofie(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSctrl2FieldTofieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSctrl2FieldTofieMask)
	}
}

const (
	RegisterSctrl2FieldTofShift = 13
	RegisterSctrl2FieldTofMask  = 0x2000
)

// GetTof Timer Overflow Flag
func (r *RegisterSctrl2Type) GetTof() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl2FieldTofMask) != 0
}

// SetTof Timer Overflow Flag
func (r *RegisterSctrl2Type) SetTof(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSctrl2FieldTofMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSctrl2FieldTofMask)
	}
}

const (
	RegisterSctrl2FieldTcfieShift = 14
	RegisterSctrl2FieldTcfieMask  = 0x4000
)

// GetTcfie Timer Compare Flag Interrupt Enable
func (r *RegisterSctrl2Type) GetTcfie() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl2FieldTcfieMask) != 0
}

// SetTcfie Timer Compare Flag Interrupt Enable
func (r *RegisterSctrl2Type) SetTcfie(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSctrl2FieldTcfieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSctrl2FieldTcfieMask)
	}
}

const (
	RegisterSctrl2FieldTcfShift = 15
	RegisterSctrl2FieldTcfMask  = 0x8000
)

// GetTcf Timer Compare Flag
func (r *RegisterSctrl2Type) GetTcf() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl2FieldTcfMask) != 0
}

// SetTcf Timer Compare Flag
func (r *RegisterSctrl2Type) SetTcf(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSctrl2FieldTcfMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSctrl2FieldTcfMask)
	}
}

// RegisterCmpld12Type Timer Channel Comparator Load Register 1
type RegisterCmpld12Type uint16

func (r *RegisterCmpld12Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterCmpld12Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterCmpld12Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterCmpld12Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterCmpld12Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterCmpld12FieldComparatorload1Shift = 0
	RegisterCmpld12FieldComparatorload1Mask  = 0xffff
)

// GetComparatorload1 This read/write register is the comparator 1 preload value for the COMP1 register for the corresponding channel in a timer module
func (r *RegisterCmpld12Type) GetComparatorload1() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterCmpld12FieldComparatorload1Mask) >> RegisterCmpld12FieldComparatorload1Shift)
}

// SetComparatorload1 This read/write register is the comparator 1 preload value for the COMP1 register for the corresponding channel in a timer module
func (r *RegisterCmpld12Type) SetComparatorload1(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCmpld12FieldComparatorload1Mask)|(uint16(value)<<RegisterCmpld12FieldComparatorload1Shift))
}

// RegisterCmpld22Type Timer Channel Comparator Load Register 2
type RegisterCmpld22Type uint16

func (r *RegisterCmpld22Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterCmpld22Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterCmpld22Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterCmpld22Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterCmpld22Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterCmpld22FieldComparatorload2Shift = 0
	RegisterCmpld22FieldComparatorload2Mask  = 0xffff
)

// GetComparatorload2 This read/write register is the comparator 2 preload value for the COMP2 register for the corresponding channel in a timer module
func (r *RegisterCmpld22Type) GetComparatorload2() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterCmpld22FieldComparatorload2Mask) >> RegisterCmpld22FieldComparatorload2Shift)
}

// SetComparatorload2 This read/write register is the comparator 2 preload value for the COMP2 register for the corresponding channel in a timer module
func (r *RegisterCmpld22Type) SetComparatorload2(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCmpld22FieldComparatorload2Mask)|(uint16(value)<<RegisterCmpld22FieldComparatorload2Shift))
}

// RegisterCsctrl2Type Timer Channel Comparator Status and Control Register
type RegisterCsctrl2Type uint16

func (r *RegisterCsctrl2Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterCsctrl2Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterCsctrl2Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterCsctrl2Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterCsctrl2Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterCsctrl2FieldCl1EnumType uint8

const (
	// RegisterCsctrl2FieldCl1EnumCl1_0 Never preload
	RegisterCsctrl2FieldCl1EnumCl1_0 RegisterCsctrl2FieldCl1EnumType = 0x0

	// RegisterCsctrl2FieldCl1EnumCl1_1 Load upon successful compare with the value in COMP1
	RegisterCsctrl2FieldCl1EnumCl1_1 RegisterCsctrl2FieldCl1EnumType = 0x1

	// RegisterCsctrl2FieldCl1EnumCl1_2 Load upon successful compare with the value in COMP2
	RegisterCsctrl2FieldCl1EnumCl1_2 RegisterCsctrl2FieldCl1EnumType = 0x2

	RegisterCsctrl2FieldCl1Shift = 0
	RegisterCsctrl2FieldCl1Mask  = 0x3
)

// GetCl1 Compare Load Control 1
func (r *RegisterCsctrl2Type) GetCl1() RegisterCsctrl2FieldCl1EnumType {
	return RegisterCsctrl2FieldCl1EnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCsctrl2FieldCl1Mask) >> RegisterCsctrl2FieldCl1Shift)
}

// SetCl1 Compare Load Control 1
func (r *RegisterCsctrl2Type) SetCl1(value RegisterCsctrl2FieldCl1EnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCsctrl2FieldCl1Mask)|(uint16(value)<<RegisterCsctrl2FieldCl1Shift))
}

type RegisterCsctrl2FieldCl2EnumType uint8

const (
	// RegisterCsctrl2FieldCl2EnumCl2_0 Never preload
	RegisterCsctrl2FieldCl2EnumCl2_0 RegisterCsctrl2FieldCl2EnumType = 0x0

	// RegisterCsctrl2FieldCl2EnumCl2_1 Load upon successful compare with the value in COMP1
	RegisterCsctrl2FieldCl2EnumCl2_1 RegisterCsctrl2FieldCl2EnumType = 0x1

	// RegisterCsctrl2FieldCl2EnumCl2_2 Load upon successful compare with the value in COMP2
	RegisterCsctrl2FieldCl2EnumCl2_2 RegisterCsctrl2FieldCl2EnumType = 0x2

	RegisterCsctrl2FieldCl2Shift = 2
	RegisterCsctrl2FieldCl2Mask  = 0xc
)

// GetCl2 Compare Load Control 2
func (r *RegisterCsctrl2Type) GetCl2() RegisterCsctrl2FieldCl2EnumType {
	return RegisterCsctrl2FieldCl2EnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCsctrl2FieldCl2Mask) >> RegisterCsctrl2FieldCl2Shift)
}

// SetCl2 Compare Load Control 2
func (r *RegisterCsctrl2Type) SetCl2(value RegisterCsctrl2FieldCl2EnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCsctrl2FieldCl2Mask)|(uint16(value)<<RegisterCsctrl2FieldCl2Shift))
}

const (
	RegisterCsctrl2FieldTcf1Shift = 4
	RegisterCsctrl2FieldTcf1Mask  = 0x10
)

// GetTcf1 Timer Compare 1 Interrupt Flag
func (r *RegisterCsctrl2Type) GetTcf1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCsctrl2FieldTcf1Mask) != 0
}

// SetTcf1 Timer Compare 1 Interrupt Flag
func (r *RegisterCsctrl2Type) SetTcf1(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCsctrl2FieldTcf1Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCsctrl2FieldTcf1Mask)
	}
}

const (
	RegisterCsctrl2FieldTcf2Shift = 5
	RegisterCsctrl2FieldTcf2Mask  = 0x20
)

// GetTcf2 Timer Compare 2 Interrupt Flag
func (r *RegisterCsctrl2Type) GetTcf2() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCsctrl2FieldTcf2Mask) != 0
}

// SetTcf2 Timer Compare 2 Interrupt Flag
func (r *RegisterCsctrl2Type) SetTcf2(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCsctrl2FieldTcf2Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCsctrl2FieldTcf2Mask)
	}
}

const (
	RegisterCsctrl2FieldTcf1enShift = 6
	RegisterCsctrl2FieldTcf1enMask  = 0x40
)

// GetTcf1en Timer Compare 1 Interrupt Enable
func (r *RegisterCsctrl2Type) GetTcf1en() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCsctrl2FieldTcf1enMask) != 0
}

// SetTcf1en Timer Compare 1 Interrupt Enable
func (r *RegisterCsctrl2Type) SetTcf1en(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCsctrl2FieldTcf1enMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCsctrl2FieldTcf1enMask)
	}
}

const (
	RegisterCsctrl2FieldTcf2enShift = 7
	RegisterCsctrl2FieldTcf2enMask  = 0x80
)

// GetTcf2en Timer Compare 2 Interrupt Enable
func (r *RegisterCsctrl2Type) GetTcf2en() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCsctrl2FieldTcf2enMask) != 0
}

// SetTcf2en Timer Compare 2 Interrupt Enable
func (r *RegisterCsctrl2Type) SetTcf2en(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCsctrl2FieldTcf2enMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCsctrl2FieldTcf2enMask)
	}
}

type RegisterCsctrl2FieldUpEnumType bool

const (
	// RegisterCsctrl2FieldUpEnumUp_0 The last count was in the DOWN direction.
	RegisterCsctrl2FieldUpEnumUp_0 RegisterCsctrl2FieldUpEnumType = false

	// RegisterCsctrl2FieldUpEnumUp_1 The last count was in the UP direction.
	RegisterCsctrl2FieldUpEnumUp_1 RegisterCsctrl2FieldUpEnumType = true

	RegisterCsctrl2FieldUpShift = 9
	RegisterCsctrl2FieldUpMask  = 0x200
)

// GetUp Counting Direction Indicator
func (r *RegisterCsctrl2Type) GetUp() RegisterCsctrl2FieldUpEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCsctrl2FieldUpMask) != 0
}

type RegisterCsctrl2FieldTciEnumType bool

const (
	// RegisterCsctrl2FieldTciEnumTci_0 Stop counter upon receiving a second trigger event while still counting from the first trigger event.
	RegisterCsctrl2FieldTciEnumTci_0 RegisterCsctrl2FieldTciEnumType = false

	// RegisterCsctrl2FieldTciEnumTci_1 Reload the counter upon receiving a second trigger event while still counting from the first trigger event.
	RegisterCsctrl2FieldTciEnumTci_1 RegisterCsctrl2FieldTciEnumType = true

	RegisterCsctrl2FieldTciShift = 10
	RegisterCsctrl2FieldTciMask  = 0x400
)

// GetTci Triggered Count Initialization Control
func (r *RegisterCsctrl2Type) GetTci() RegisterCsctrl2FieldTciEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCsctrl2FieldTciMask) != 0
}

// SetTci Triggered Count Initialization Control
func (r *RegisterCsctrl2Type) SetTci(value RegisterCsctrl2FieldTciEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCsctrl2FieldTciMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCsctrl2FieldTciMask)
	}
}

type RegisterCsctrl2FieldRocEnumType bool

const (
	// RegisterCsctrl2FieldRocEnumRoc_0 Do not reload the counter on a capture event.
	RegisterCsctrl2FieldRocEnumRoc_0 RegisterCsctrl2FieldRocEnumType = false

	// RegisterCsctrl2FieldRocEnumRoc_1 Reload the counter on a capture event.
	RegisterCsctrl2FieldRocEnumRoc_1 RegisterCsctrl2FieldRocEnumType = true

	RegisterCsctrl2FieldRocShift = 11
	RegisterCsctrl2FieldRocMask  = 0x800
)

// GetRoc Reload on Capture
func (r *RegisterCsctrl2Type) GetRoc() RegisterCsctrl2FieldRocEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCsctrl2FieldRocMask) != 0
}

// SetRoc Reload on Capture
func (r *RegisterCsctrl2Type) SetRoc(value RegisterCsctrl2FieldRocEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCsctrl2FieldRocMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCsctrl2FieldRocMask)
	}
}

type RegisterCsctrl2FieldAlt_loadEnumType bool

const (
	// RegisterCsctrl2FieldAltloadEnumAlt_load_0 Counter can be re-initialized only with the LOAD register.
	RegisterCsctrl2FieldAltloadEnumAlt_load_0 RegisterCsctrl2FieldAlt_loadEnumType = false

	// RegisterCsctrl2FieldAltloadEnumAlt_load_1 Counter can be re-initialized with the LOAD or CMPLD2 registers depending on count direction.
	RegisterCsctrl2FieldAltloadEnumAlt_load_1 RegisterCsctrl2FieldAlt_loadEnumType = true

	RegisterCsctrl2FieldAltloadShift = 12
	RegisterCsctrl2FieldAltloadMask  = 0x1000
)

// GetAltload Alternative Load Enable
func (r *RegisterCsctrl2Type) GetAltload() RegisterCsctrl2FieldAlt_loadEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCsctrl2FieldAltloadMask) != 0
}

// SetAltload Alternative Load Enable
func (r *RegisterCsctrl2Type) SetAltload(value RegisterCsctrl2FieldAlt_loadEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCsctrl2FieldAltloadMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCsctrl2FieldAltloadMask)
	}
}

type RegisterCsctrl2FieldFaultEnumType bool

const (
	// RegisterCsctrl2FieldFaultEnumFault_0 Fault function disabled.
	RegisterCsctrl2FieldFaultEnumFault_0 RegisterCsctrl2FieldFaultEnumType = false

	// RegisterCsctrl2FieldFaultEnumFault_1 Fault function enabled.
	RegisterCsctrl2FieldFaultEnumFault_1 RegisterCsctrl2FieldFaultEnumType = true

	RegisterCsctrl2FieldFaultShift = 13
	RegisterCsctrl2FieldFaultMask  = 0x2000
)

// GetFault Fault Enable
func (r *RegisterCsctrl2Type) GetFault() RegisterCsctrl2FieldFaultEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCsctrl2FieldFaultMask) != 0
}

// SetFault Fault Enable
func (r *RegisterCsctrl2Type) SetFault(value RegisterCsctrl2FieldFaultEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCsctrl2FieldFaultMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCsctrl2FieldFaultMask)
	}
}

type RegisterCsctrl2FieldDbg_enEnumType uint8

const (
	// RegisterCsctrl2FieldDbgenEnumDbg_en_0 Continue with normal operation during debug mode. (default)
	RegisterCsctrl2FieldDbgenEnumDbg_en_0 RegisterCsctrl2FieldDbg_enEnumType = 0x0

	// RegisterCsctrl2FieldDbgenEnumDbg_en_1 Halt TMR counter during debug mode.
	RegisterCsctrl2FieldDbgenEnumDbg_en_1 RegisterCsctrl2FieldDbg_enEnumType = 0x1

	// RegisterCsctrl2FieldDbgenEnumDbg_en_2 Force TMR output to logic 0 (prior to consideration of SCTRL[OPS]).
	RegisterCsctrl2FieldDbgenEnumDbg_en_2 RegisterCsctrl2FieldDbg_enEnumType = 0x2

	// RegisterCsctrl2FieldDbgenEnumDbg_en_3 Both halt counter and force output to 0 during debug mode.
	RegisterCsctrl2FieldDbgenEnumDbg_en_3 RegisterCsctrl2FieldDbg_enEnumType = 0x3

	RegisterCsctrl2FieldDbgenShift = 14
	RegisterCsctrl2FieldDbgenMask  = 0xc000
)

// GetDbgen Debug Actions Enable
func (r *RegisterCsctrl2Type) GetDbgen() RegisterCsctrl2FieldDbg_enEnumType {
	return RegisterCsctrl2FieldDbg_enEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCsctrl2FieldDbgenMask) >> RegisterCsctrl2FieldDbgenShift)
}

// SetDbgen Debug Actions Enable
func (r *RegisterCsctrl2Type) SetDbgen(value RegisterCsctrl2FieldDbg_enEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCsctrl2FieldDbgenMask)|(uint16(value)<<RegisterCsctrl2FieldDbgenShift))
}

// RegisterFilt2Type Timer Channel Input Filter Register
type RegisterFilt2Type uint16

func (r *RegisterFilt2Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterFilt2Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterFilt2Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterFilt2Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterFilt2Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterFilt2FieldFiltperShift = 0
	RegisterFilt2FieldFiltperMask  = 0xff
)

// GetFiltper Input Filter Sample Period
func (r *RegisterFilt2Type) GetFiltper() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterFilt2FieldFiltperMask) >> RegisterFilt2FieldFiltperShift)
}

// SetFiltper Input Filter Sample Period
func (r *RegisterFilt2Type) SetFiltper(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterFilt2FieldFiltperMask)|(uint16(value)<<RegisterFilt2FieldFiltperShift))
}

const (
	RegisterFilt2FieldFiltcntShift = 8
	RegisterFilt2FieldFiltcntMask  = 0x700
)

// GetFiltcnt Input Filter Sample Count
func (r *RegisterFilt2Type) GetFiltcnt() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterFilt2FieldFiltcntMask) >> RegisterFilt2FieldFiltcntShift)
}

// SetFiltcnt Input Filter Sample Count
func (r *RegisterFilt2Type) SetFiltcnt(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterFilt2FieldFiltcntMask)|(uint16(value)<<RegisterFilt2FieldFiltcntShift))
}

// RegisterDma2Type Timer Channel DMA Enable Register
type RegisterDma2Type uint16

func (r *RegisterDma2Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterDma2Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterDma2Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterDma2Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterDma2Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterDma2FieldIefdeShift = 0
	RegisterDma2FieldIefdeMask  = 0x1
)

// GetIefde Input Edge Flag DMA Enable
func (r *RegisterDma2Type) GetIefde() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterDma2FieldIefdeMask) != 0
}

// SetIefde Input Edge Flag DMA Enable
func (r *RegisterDma2Type) SetIefde(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterDma2FieldIefdeMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterDma2FieldIefdeMask)
	}
}

const (
	RegisterDma2FieldCmpld1deShift = 1
	RegisterDma2FieldCmpld1deMask  = 0x2
)

// GetCmpld1de Comparator Preload Register 1 DMA Enable
func (r *RegisterDma2Type) GetCmpld1de() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterDma2FieldCmpld1deMask) != 0
}

// SetCmpld1de Comparator Preload Register 1 DMA Enable
func (r *RegisterDma2Type) SetCmpld1de(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterDma2FieldCmpld1deMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterDma2FieldCmpld1deMask)
	}
}

const (
	RegisterDma2FieldCmpld2deShift = 2
	RegisterDma2FieldCmpld2deMask  = 0x4
)

// GetCmpld2de Comparator Preload Register 2 DMA Enable
func (r *RegisterDma2Type) GetCmpld2de() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterDma2FieldCmpld2deMask) != 0
}

// SetCmpld2de Comparator Preload Register 2 DMA Enable
func (r *RegisterDma2Type) SetCmpld2de(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterDma2FieldCmpld2deMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterDma2FieldCmpld2deMask)
	}
}

// RegisterComp13Type Timer Channel Compare Register 1
type RegisterComp13Type uint16

func (r *RegisterComp13Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterComp13Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterComp13Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterComp13Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterComp13Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterComp13FieldComparison1Shift = 0
	RegisterComp13FieldComparison1Mask  = 0xffff
)

// GetComparison1 Comparison Value 1
func (r *RegisterComp13Type) GetComparison1() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterComp13FieldComparison1Mask) >> RegisterComp13FieldComparison1Shift)
}

// SetComparison1 Comparison Value 1
func (r *RegisterComp13Type) SetComparison1(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterComp13FieldComparison1Mask)|(uint16(value)<<RegisterComp13FieldComparison1Shift))
}

// RegisterComp23Type Timer Channel Compare Register 2
type RegisterComp23Type uint16

func (r *RegisterComp23Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterComp23Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterComp23Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterComp23Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterComp23Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterComp23FieldComparison2Shift = 0
	RegisterComp23FieldComparison2Mask  = 0xffff
)

// GetComparison2 Comparison Value 2
func (r *RegisterComp23Type) GetComparison2() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterComp23FieldComparison2Mask) >> RegisterComp23FieldComparison2Shift)
}

// SetComparison2 Comparison Value 2
func (r *RegisterComp23Type) SetComparison2(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterComp23FieldComparison2Mask)|(uint16(value)<<RegisterComp23FieldComparison2Shift))
}

// RegisterCapt3Type Timer Channel Capture Register
type RegisterCapt3Type uint16

func (r *RegisterCapt3Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterCapt3Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterCapt3Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterCapt3Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterCapt3Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterCapt3FieldCaptureShift = 0
	RegisterCapt3FieldCaptureMask  = 0xffff
)

// GetCapture Capture Value
func (r *RegisterCapt3Type) GetCapture() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterCapt3FieldCaptureMask) >> RegisterCapt3FieldCaptureShift)
}

// SetCapture Capture Value
func (r *RegisterCapt3Type) SetCapture(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCapt3FieldCaptureMask)|(uint16(value)<<RegisterCapt3FieldCaptureShift))
}

// RegisterLoad3Type Timer Channel Load Register
type RegisterLoad3Type uint16

func (r *RegisterLoad3Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterLoad3Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterLoad3Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterLoad3Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterLoad3Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterLoad3FieldLoadShift = 0
	RegisterLoad3FieldLoadMask  = 0xffff
)

// GetLoad Timer Load Register
func (r *RegisterLoad3Type) GetLoad() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterLoad3FieldLoadMask) >> RegisterLoad3FieldLoadShift)
}

// SetLoad Timer Load Register
func (r *RegisterLoad3Type) SetLoad(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterLoad3FieldLoadMask)|(uint16(value)<<RegisterLoad3FieldLoadShift))
}

// RegisterHold3Type Timer Channel Hold Register
type RegisterHold3Type uint16

func (r *RegisterHold3Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterHold3Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterHold3Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterHold3Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterHold3Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterHold3FieldHoldShift = 0
	RegisterHold3FieldHoldMask  = 0xffff
)

// GetHold This read/write register stores the counter's values of specific channels whenever any of the four counters within a module is read
func (r *RegisterHold3Type) GetHold() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterHold3FieldHoldMask) >> RegisterHold3FieldHoldShift)
}

// SetHold This read/write register stores the counter's values of specific channels whenever any of the four counters within a module is read
func (r *RegisterHold3Type) SetHold(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterHold3FieldHoldMask)|(uint16(value)<<RegisterHold3FieldHoldShift))
}

// RegisterCntr3Type Timer Channel Counter Register
type RegisterCntr3Type uint16

func (r *RegisterCntr3Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterCntr3Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterCntr3Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterCntr3Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterCntr3Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterCntr3FieldCounterShift = 0
	RegisterCntr3FieldCounterMask  = 0xffff
)

// GetCounter This read/write register is the counter for the corresponding channel in a timer module.
func (r *RegisterCntr3Type) GetCounter() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterCntr3FieldCounterMask) >> RegisterCntr3FieldCounterShift)
}

// SetCounter This read/write register is the counter for the corresponding channel in a timer module.
func (r *RegisterCntr3Type) SetCounter(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCntr3FieldCounterMask)|(uint16(value)<<RegisterCntr3FieldCounterShift))
}

// RegisterCtrl3Type Timer Channel Control Register
type RegisterCtrl3Type uint16

func (r *RegisterCtrl3Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterCtrl3Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterCtrl3Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterCtrl3Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterCtrl3Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterCtrl3FieldOutmodeEnumType uint8

const (
	// RegisterCtrl3FieldOutmodeEnumOutmode_0 Asserted while counter is active
	RegisterCtrl3FieldOutmodeEnumOutmode_0 RegisterCtrl3FieldOutmodeEnumType = 0x0

	// RegisterCtrl3FieldOutmodeEnumOutmode_1 Clear OFLAG output on successful compare
	RegisterCtrl3FieldOutmodeEnumOutmode_1 RegisterCtrl3FieldOutmodeEnumType = 0x1

	// RegisterCtrl3FieldOutmodeEnumOutmode_2 Set OFLAG output on successful compare
	RegisterCtrl3FieldOutmodeEnumOutmode_2 RegisterCtrl3FieldOutmodeEnumType = 0x2

	// RegisterCtrl3FieldOutmodeEnumOutmode_3 Toggle OFLAG output on successful compare
	RegisterCtrl3FieldOutmodeEnumOutmode_3 RegisterCtrl3FieldOutmodeEnumType = 0x3

	// RegisterCtrl3FieldOutmodeEnumOutmode_4 Toggle OFLAG output using alternating compare registers
	RegisterCtrl3FieldOutmodeEnumOutmode_4 RegisterCtrl3FieldOutmodeEnumType = 0x4

	// RegisterCtrl3FieldOutmodeEnumOutmode_5 Set on compare, cleared on secondary source input edge
	RegisterCtrl3FieldOutmodeEnumOutmode_5 RegisterCtrl3FieldOutmodeEnumType = 0x5

	// RegisterCtrl3FieldOutmodeEnumOutmode_6 Set on compare, cleared on counter rollover
	RegisterCtrl3FieldOutmodeEnumOutmode_6 RegisterCtrl3FieldOutmodeEnumType = 0x6

	// RegisterCtrl3FieldOutmodeEnumOutmode_7 Enable gated clock output while counter is active
	RegisterCtrl3FieldOutmodeEnumOutmode_7 RegisterCtrl3FieldOutmodeEnumType = 0x7

	RegisterCtrl3FieldOutmodeShift = 0
	RegisterCtrl3FieldOutmodeMask  = 0x7
)

// GetOutmode Output Mode
func (r *RegisterCtrl3Type) GetOutmode() RegisterCtrl3FieldOutmodeEnumType {
	return RegisterCtrl3FieldOutmodeEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCtrl3FieldOutmodeMask) >> RegisterCtrl3FieldOutmodeShift)
}

// SetOutmode Output Mode
func (r *RegisterCtrl3Type) SetOutmode(value RegisterCtrl3FieldOutmodeEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCtrl3FieldOutmodeMask)|(uint16(value)<<RegisterCtrl3FieldOutmodeShift))
}

type RegisterCtrl3FieldCoinitEnumType bool

const (
	// RegisterCtrl3FieldCoinitEnumCoinit_0 Co-channel counter/timers cannot force a re-initialization of this counter/timer
	RegisterCtrl3FieldCoinitEnumCoinit_0 RegisterCtrl3FieldCoinitEnumType = false

	// RegisterCtrl3FieldCoinitEnumCoinit_1 Co-channel counter/timers may force a re-initialization of this counter/timer
	RegisterCtrl3FieldCoinitEnumCoinit_1 RegisterCtrl3FieldCoinitEnumType = true

	RegisterCtrl3FieldCoinitShift = 3
	RegisterCtrl3FieldCoinitMask  = 0x8
)

// GetCoinit Co-Channel Initialization
func (r *RegisterCtrl3Type) GetCoinit() RegisterCtrl3FieldCoinitEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrl3FieldCoinitMask) != 0
}

// SetCoinit Co-Channel Initialization
func (r *RegisterCtrl3Type) SetCoinit(value RegisterCtrl3FieldCoinitEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrl3FieldCoinitMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrl3FieldCoinitMask)
	}
}

type RegisterCtrl3FieldDirEnumType bool

const (
	// RegisterCtrl3FieldDirEnumDir_0 Count up.
	RegisterCtrl3FieldDirEnumDir_0 RegisterCtrl3FieldDirEnumType = false

	// RegisterCtrl3FieldDirEnumDir_1 Count down.
	RegisterCtrl3FieldDirEnumDir_1 RegisterCtrl3FieldDirEnumType = true

	RegisterCtrl3FieldDirShift = 4
	RegisterCtrl3FieldDirMask  = 0x10
)

// GetDir Count Direction
func (r *RegisterCtrl3Type) GetDir() RegisterCtrl3FieldDirEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrl3FieldDirMask) != 0
}

// SetDir Count Direction
func (r *RegisterCtrl3Type) SetDir(value RegisterCtrl3FieldDirEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrl3FieldDirMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrl3FieldDirMask)
	}
}

type RegisterCtrl3FieldLengthEnumType bool

const (
	// RegisterCtrl3FieldLengthEnumLength_0 Count until roll over at $FFFF and continue from $0000.
	RegisterCtrl3FieldLengthEnumLength_0 RegisterCtrl3FieldLengthEnumType = false

	// RegisterCtrl3FieldLengthEnumLength_1 Count until compare, then re-initialize. If counting up, a successful compare occurs when the counter reaches a COMP1 value. If counting down, a successful compare occurs when the counter reaches a COMP2 value. When output mode $4 is used, alternating values of COMP1 and COMP2 are used to generate successful comparisons. For example, the counter counts until a COMP1 value is reached, re-initializes, counts until COMP2 value is reached, re-initializes, counts until COMP1 value is reached, and so on.
	RegisterCtrl3FieldLengthEnumLength_1 RegisterCtrl3FieldLengthEnumType = true

	RegisterCtrl3FieldLengthShift = 5
	RegisterCtrl3FieldLengthMask  = 0x20
)

// GetLength Count Length
func (r *RegisterCtrl3Type) GetLength() RegisterCtrl3FieldLengthEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrl3FieldLengthMask) != 0
}

// SetLength Count Length
func (r *RegisterCtrl3Type) SetLength(value RegisterCtrl3FieldLengthEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrl3FieldLengthMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrl3FieldLengthMask)
	}
}

type RegisterCtrl3FieldOnceEnumType bool

const (
	// RegisterCtrl3FieldOnceEnumOnce_0 Count repeatedly.
	RegisterCtrl3FieldOnceEnumOnce_0 RegisterCtrl3FieldOnceEnumType = false

	// RegisterCtrl3FieldOnceEnumOnce_1 Count until compare and then stop. If counting up, a successful compare occurs when the counter reaches a COMP1 value. If counting down, a successful compare occurs when the counter reaches a COMP2 value. When output mode $4 is used, the counter re-initializes after reaching the COMP1 value, continues to count to the COMP2 value, and then stops.
	RegisterCtrl3FieldOnceEnumOnce_1 RegisterCtrl3FieldOnceEnumType = true

	RegisterCtrl3FieldOnceShift = 6
	RegisterCtrl3FieldOnceMask  = 0x40
)

// GetOnce Count Once
func (r *RegisterCtrl3Type) GetOnce() RegisterCtrl3FieldOnceEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrl3FieldOnceMask) != 0
}

// SetOnce Count Once
func (r *RegisterCtrl3Type) SetOnce(value RegisterCtrl3FieldOnceEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrl3FieldOnceMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrl3FieldOnceMask)
	}
}

type RegisterCtrl3FieldScsEnumType uint8

const (
	// RegisterCtrl3FieldScsEnumScs_0 Counter 0 input pin
	RegisterCtrl3FieldScsEnumScs_0 RegisterCtrl3FieldScsEnumType = 0x0

	// RegisterCtrl3FieldScsEnumScs_1 Counter 1 input pin
	RegisterCtrl3FieldScsEnumScs_1 RegisterCtrl3FieldScsEnumType = 0x1

	// RegisterCtrl3FieldScsEnumScs_2 Counter 2 input pin
	RegisterCtrl3FieldScsEnumScs_2 RegisterCtrl3FieldScsEnumType = 0x2

	// RegisterCtrl3FieldScsEnumScs_3 Counter 3 input pin
	RegisterCtrl3FieldScsEnumScs_3 RegisterCtrl3FieldScsEnumType = 0x3

	RegisterCtrl3FieldScsShift = 7
	RegisterCtrl3FieldScsMask  = 0x180
)

// GetScs Secondary Count Source
func (r *RegisterCtrl3Type) GetScs() RegisterCtrl3FieldScsEnumType {
	return RegisterCtrl3FieldScsEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCtrl3FieldScsMask) >> RegisterCtrl3FieldScsShift)
}

// SetScs Secondary Count Source
func (r *RegisterCtrl3Type) SetScs(value RegisterCtrl3FieldScsEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCtrl3FieldScsMask)|(uint16(value)<<RegisterCtrl3FieldScsShift))
}

type RegisterCtrl3FieldPcsEnumType uint8

const (
	// RegisterCtrl3FieldPcsEnumPcs_0 Counter 0 input pin
	RegisterCtrl3FieldPcsEnumPcs_0 RegisterCtrl3FieldPcsEnumType = 0x0

	// RegisterCtrl3FieldPcsEnumPcs_1 Counter 1 input pin
	RegisterCtrl3FieldPcsEnumPcs_1 RegisterCtrl3FieldPcsEnumType = 0x1

	// RegisterCtrl3FieldPcsEnumPcs_2 Counter 2 input pin
	RegisterCtrl3FieldPcsEnumPcs_2 RegisterCtrl3FieldPcsEnumType = 0x2

	// RegisterCtrl3FieldPcsEnumPcs_3 Counter 3 input pin
	RegisterCtrl3FieldPcsEnumPcs_3 RegisterCtrl3FieldPcsEnumType = 0x3

	// RegisterCtrl3FieldPcsEnumPcs_4 Counter 0 output
	RegisterCtrl3FieldPcsEnumPcs_4 RegisterCtrl3FieldPcsEnumType = 0x4

	// RegisterCtrl3FieldPcsEnumPcs_5 Counter 1 output
	RegisterCtrl3FieldPcsEnumPcs_5 RegisterCtrl3FieldPcsEnumType = 0x5

	// RegisterCtrl3FieldPcsEnumPcs_6 Counter 2 output
	RegisterCtrl3FieldPcsEnumPcs_6 RegisterCtrl3FieldPcsEnumType = 0x6

	// RegisterCtrl3FieldPcsEnumPcs_7 Counter 3 output
	RegisterCtrl3FieldPcsEnumPcs_7 RegisterCtrl3FieldPcsEnumType = 0x7

	// RegisterCtrl3FieldPcsEnumPcs_8 IP bus clock divide by 1 prescaler
	RegisterCtrl3FieldPcsEnumPcs_8 RegisterCtrl3FieldPcsEnumType = 0x8

	// RegisterCtrl3FieldPcsEnumPcs_9 IP bus clock divide by 2 prescaler
	RegisterCtrl3FieldPcsEnumPcs_9 RegisterCtrl3FieldPcsEnumType = 0x9

	// RegisterCtrl3FieldPcsEnumPcs_10 IP bus clock divide by 4 prescaler
	RegisterCtrl3FieldPcsEnumPcs_10 RegisterCtrl3FieldPcsEnumType = 0xa

	// RegisterCtrl3FieldPcsEnumPcs_11 IP bus clock divide by 8 prescaler
	RegisterCtrl3FieldPcsEnumPcs_11 RegisterCtrl3FieldPcsEnumType = 0xb

	// RegisterCtrl3FieldPcsEnumPcs_12 IP bus clock divide by 16 prescaler
	RegisterCtrl3FieldPcsEnumPcs_12 RegisterCtrl3FieldPcsEnumType = 0xc

	// RegisterCtrl3FieldPcsEnumPcs_13 IP bus clock divide by 32 prescaler
	RegisterCtrl3FieldPcsEnumPcs_13 RegisterCtrl3FieldPcsEnumType = 0xd

	// RegisterCtrl3FieldPcsEnumPcs_14 IP bus clock divide by 64 prescaler
	RegisterCtrl3FieldPcsEnumPcs_14 RegisterCtrl3FieldPcsEnumType = 0xe

	// RegisterCtrl3FieldPcsEnumPcs_15 IP bus clock divide by 128 prescaler
	RegisterCtrl3FieldPcsEnumPcs_15 RegisterCtrl3FieldPcsEnumType = 0xf

	RegisterCtrl3FieldPcsShift = 9
	RegisterCtrl3FieldPcsMask  = 0x1e00
)

// GetPcs Primary Count Source
func (r *RegisterCtrl3Type) GetPcs() RegisterCtrl3FieldPcsEnumType {
	return RegisterCtrl3FieldPcsEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCtrl3FieldPcsMask) >> RegisterCtrl3FieldPcsShift)
}

// SetPcs Primary Count Source
func (r *RegisterCtrl3Type) SetPcs(value RegisterCtrl3FieldPcsEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCtrl3FieldPcsMask)|(uint16(value)<<RegisterCtrl3FieldPcsShift))
}

type RegisterCtrl3FieldCmEnumType uint8

const (
	// RegisterCtrl3FieldCmEnumCm_0 No operation
	RegisterCtrl3FieldCmEnumCm_0 RegisterCtrl3FieldCmEnumType = 0x0

	// RegisterCtrl3FieldCmEnumCm_1 Count rising edges of primary sourceRising edges are counted only when SCTRL[IPS] = 0. Falling edges are counted when SCTRL[IPS] = 1. If the primary count source is IP bus clock divide by 1, only rising edges are counted regardless of the value of SCTRL[IPS].
	RegisterCtrl3FieldCmEnumCm_1 RegisterCtrl3FieldCmEnumType = 0x1

	// RegisterCtrl3FieldCmEnumCm_2 Count rising and falling edges of primary sourceIP bus clock divide by 1 cannot be used as a primary count source in edge count mode.
	RegisterCtrl3FieldCmEnumCm_2 RegisterCtrl3FieldCmEnumType = 0x2

	// RegisterCtrl3FieldCmEnumCm_3 Count rising edges of primary source while secondary input high active
	RegisterCtrl3FieldCmEnumCm_3 RegisterCtrl3FieldCmEnumType = 0x3

	// RegisterCtrl3FieldCmEnumCm_4 Quadrature count mode, uses primary and secondary sources
	RegisterCtrl3FieldCmEnumCm_4 RegisterCtrl3FieldCmEnumType = 0x4

	// RegisterCtrl3FieldCmEnumCm_5 Count rising edges of primary source; secondary source specifies directionRising edges are counted only when SCTRL[IPS] = 0. Falling edges are counted when SCTRL[IPS] = 1.
	RegisterCtrl3FieldCmEnumCm_5 RegisterCtrl3FieldCmEnumType = 0x5

	// RegisterCtrl3FieldCmEnumCm_6 Edge of secondary source triggers primary count until compare
	RegisterCtrl3FieldCmEnumCm_6 RegisterCtrl3FieldCmEnumType = 0x6

	// RegisterCtrl3FieldCmEnumCm_7 Cascaded counter mode (up/down)The primary count source must be set to one of the counter outputs.
	RegisterCtrl3FieldCmEnumCm_7 RegisterCtrl3FieldCmEnumType = 0x7

	RegisterCtrl3FieldCmShift = 13
	RegisterCtrl3FieldCmMask  = 0xe000
)

// GetCm Count Mode
func (r *RegisterCtrl3Type) GetCm() RegisterCtrl3FieldCmEnumType {
	return RegisterCtrl3FieldCmEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCtrl3FieldCmMask) >> RegisterCtrl3FieldCmShift)
}

// SetCm Count Mode
func (r *RegisterCtrl3Type) SetCm(value RegisterCtrl3FieldCmEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCtrl3FieldCmMask)|(uint16(value)<<RegisterCtrl3FieldCmShift))
}

// RegisterSctrl3Type Timer Channel Status and Control Register
type RegisterSctrl3Type uint16

func (r *RegisterSctrl3Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSctrl3Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSctrl3Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSctrl3Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSctrl3Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterSctrl3FieldOenEnumType bool

const (
	// RegisterSctrl3FieldOenEnumOen_0 The external pin is configured as an input.
	RegisterSctrl3FieldOenEnumOen_0 RegisterSctrl3FieldOenEnumType = false

	// RegisterSctrl3FieldOenEnumOen_1 The OFLAG output signal is driven on the external pin. Other timer groups using this external pin as their input see the driven value. The polarity of the signal is determined by OPS.
	RegisterSctrl3FieldOenEnumOen_1 RegisterSctrl3FieldOenEnumType = true

	RegisterSctrl3FieldOenShift = 0
	RegisterSctrl3FieldOenMask  = 0x1
)

// GetOen Output Enable
func (r *RegisterSctrl3Type) GetOen() RegisterSctrl3FieldOenEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl3FieldOenMask) != 0
}

// SetOen Output Enable
func (r *RegisterSctrl3Type) SetOen(value RegisterSctrl3FieldOenEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSctrl3FieldOenMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSctrl3FieldOenMask)
	}
}

type RegisterSctrl3FieldOpsEnumType bool

const (
	// RegisterSctrl3FieldOpsEnumOps_0 True polarity.
	RegisterSctrl3FieldOpsEnumOps_0 RegisterSctrl3FieldOpsEnumType = false

	// RegisterSctrl3FieldOpsEnumOps_1 Inverted polarity.
	RegisterSctrl3FieldOpsEnumOps_1 RegisterSctrl3FieldOpsEnumType = true

	RegisterSctrl3FieldOpsShift = 1
	RegisterSctrl3FieldOpsMask  = 0x2
)

// GetOps Output Polarity Select
func (r *RegisterSctrl3Type) GetOps() RegisterSctrl3FieldOpsEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl3FieldOpsMask) != 0
}

// SetOps Output Polarity Select
func (r *RegisterSctrl3Type) SetOps(value RegisterSctrl3FieldOpsEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSctrl3FieldOpsMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSctrl3FieldOpsMask)
	}
}

const (
	RegisterSctrl3FieldForceShift = 2
	RegisterSctrl3FieldForceMask  = 0x4
)

// GetForce Force OFLAG Output
func (r *RegisterSctrl3Type) GetForce() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl3FieldForceMask) != 0
}

// SetForce Force OFLAG Output
func (r *RegisterSctrl3Type) SetForce(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSctrl3FieldForceMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSctrl3FieldForceMask)
	}
}

const (
	RegisterSctrl3FieldValShift = 3
	RegisterSctrl3FieldValMask  = 0x8
)

// GetVal Forced OFLAG Value
func (r *RegisterSctrl3Type) GetVal() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl3FieldValMask) != 0
}

// SetVal Forced OFLAG Value
func (r *RegisterSctrl3Type) SetVal(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSctrl3FieldValMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSctrl3FieldValMask)
	}
}

const (
	RegisterSctrl3FieldEeofShift = 4
	RegisterSctrl3FieldEeofMask  = 0x10
)

// GetEeof Enable External OFLAG Force
func (r *RegisterSctrl3Type) GetEeof() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl3FieldEeofMask) != 0
}

// SetEeof Enable External OFLAG Force
func (r *RegisterSctrl3Type) SetEeof(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSctrl3FieldEeofMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSctrl3FieldEeofMask)
	}
}

const (
	RegisterSctrl3FieldMstrShift = 5
	RegisterSctrl3FieldMstrMask  = 0x20
)

// GetMstr Master Mode
func (r *RegisterSctrl3Type) GetMstr() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl3FieldMstrMask) != 0
}

// SetMstr Master Mode
func (r *RegisterSctrl3Type) SetMstr(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSctrl3FieldMstrMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSctrl3FieldMstrMask)
	}
}

type RegisterSctrl3FieldCapture_modeEnumType uint8

const (
	// RegisterSctrl3FieldCapturemodeEnumCapture_mode_0 Capture function is disabled
	RegisterSctrl3FieldCapturemodeEnumCapture_mode_0 RegisterSctrl3FieldCapture_modeEnumType = 0x0

	// RegisterSctrl3FieldCapturemodeEnumCapture_mode_1 Load capture register on rising edge (when IPS=0) or falling edge (when IPS=1) of input
	RegisterSctrl3FieldCapturemodeEnumCapture_mode_1 RegisterSctrl3FieldCapture_modeEnumType = 0x1

	// RegisterSctrl3FieldCapturemodeEnumCapture_mode_2 Load capture register on falling edge (when IPS=0) or rising edge (when IPS=1) of input
	RegisterSctrl3FieldCapturemodeEnumCapture_mode_2 RegisterSctrl3FieldCapture_modeEnumType = 0x2

	// RegisterSctrl3FieldCapturemodeEnumCapture_mode_3 Load capture register on both edges of input
	RegisterSctrl3FieldCapturemodeEnumCapture_mode_3 RegisterSctrl3FieldCapture_modeEnumType = 0x3

	RegisterSctrl3FieldCapturemodeShift = 6
	RegisterSctrl3FieldCapturemodeMask  = 0xc0
)

// GetCapturemode Input Capture Mode
func (r *RegisterSctrl3Type) GetCapturemode() RegisterSctrl3FieldCapture_modeEnumType {
	return RegisterSctrl3FieldCapture_modeEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSctrl3FieldCapturemodeMask) >> RegisterSctrl3FieldCapturemodeShift)
}

// SetCapturemode Input Capture Mode
func (r *RegisterSctrl3Type) SetCapturemode(value RegisterSctrl3FieldCapture_modeEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSctrl3FieldCapturemodeMask)|(uint16(value)<<RegisterSctrl3FieldCapturemodeShift))
}

const (
	RegisterSctrl3FieldInputShift = 8
	RegisterSctrl3FieldInputMask  = 0x100
)

// GetInput External Input Signal
func (r *RegisterSctrl3Type) GetInput() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl3FieldInputMask) != 0
}

const (
	RegisterSctrl3FieldIpsShift = 9
	RegisterSctrl3FieldIpsMask  = 0x200
)

// GetIps Input Polarity Select
func (r *RegisterSctrl3Type) GetIps() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl3FieldIpsMask) != 0
}

// SetIps Input Polarity Select
func (r *RegisterSctrl3Type) SetIps(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSctrl3FieldIpsMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSctrl3FieldIpsMask)
	}
}

const (
	RegisterSctrl3FieldIefieShift = 10
	RegisterSctrl3FieldIefieMask  = 0x400
)

// GetIefie Input Edge Flag Interrupt Enable
func (r *RegisterSctrl3Type) GetIefie() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl3FieldIefieMask) != 0
}

// SetIefie Input Edge Flag Interrupt Enable
func (r *RegisterSctrl3Type) SetIefie(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSctrl3FieldIefieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSctrl3FieldIefieMask)
	}
}

const (
	RegisterSctrl3FieldIefShift = 11
	RegisterSctrl3FieldIefMask  = 0x800
)

// GetIef Input Edge Flag
func (r *RegisterSctrl3Type) GetIef() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl3FieldIefMask) != 0
}

// SetIef Input Edge Flag
func (r *RegisterSctrl3Type) SetIef(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSctrl3FieldIefMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSctrl3FieldIefMask)
	}
}

const (
	RegisterSctrl3FieldTofieShift = 12
	RegisterSctrl3FieldTofieMask  = 0x1000
)

// GetTofie Timer Overflow Flag Interrupt Enable
func (r *RegisterSctrl3Type) GetTofie() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl3FieldTofieMask) != 0
}

// SetTofie Timer Overflow Flag Interrupt Enable
func (r *RegisterSctrl3Type) SetTofie(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSctrl3FieldTofieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSctrl3FieldTofieMask)
	}
}

const (
	RegisterSctrl3FieldTofShift = 13
	RegisterSctrl3FieldTofMask  = 0x2000
)

// GetTof Timer Overflow Flag
func (r *RegisterSctrl3Type) GetTof() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl3FieldTofMask) != 0
}

// SetTof Timer Overflow Flag
func (r *RegisterSctrl3Type) SetTof(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSctrl3FieldTofMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSctrl3FieldTofMask)
	}
}

const (
	RegisterSctrl3FieldTcfieShift = 14
	RegisterSctrl3FieldTcfieMask  = 0x4000
)

// GetTcfie Timer Compare Flag Interrupt Enable
func (r *RegisterSctrl3Type) GetTcfie() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl3FieldTcfieMask) != 0
}

// SetTcfie Timer Compare Flag Interrupt Enable
func (r *RegisterSctrl3Type) SetTcfie(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSctrl3FieldTcfieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSctrl3FieldTcfieMask)
	}
}

const (
	RegisterSctrl3FieldTcfShift = 15
	RegisterSctrl3FieldTcfMask  = 0x8000
)

// GetTcf Timer Compare Flag
func (r *RegisterSctrl3Type) GetTcf() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSctrl3FieldTcfMask) != 0
}

// SetTcf Timer Compare Flag
func (r *RegisterSctrl3Type) SetTcf(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSctrl3FieldTcfMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSctrl3FieldTcfMask)
	}
}

// RegisterCmpld13Type Timer Channel Comparator Load Register 1
type RegisterCmpld13Type uint16

func (r *RegisterCmpld13Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterCmpld13Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterCmpld13Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterCmpld13Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterCmpld13Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterCmpld13FieldComparatorload1Shift = 0
	RegisterCmpld13FieldComparatorload1Mask  = 0xffff
)

// GetComparatorload1 This read/write register is the comparator 1 preload value for the COMP1 register for the corresponding channel in a timer module
func (r *RegisterCmpld13Type) GetComparatorload1() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterCmpld13FieldComparatorload1Mask) >> RegisterCmpld13FieldComparatorload1Shift)
}

// SetComparatorload1 This read/write register is the comparator 1 preload value for the COMP1 register for the corresponding channel in a timer module
func (r *RegisterCmpld13Type) SetComparatorload1(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCmpld13FieldComparatorload1Mask)|(uint16(value)<<RegisterCmpld13FieldComparatorload1Shift))
}

// RegisterCmpld23Type Timer Channel Comparator Load Register 2
type RegisterCmpld23Type uint16

func (r *RegisterCmpld23Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterCmpld23Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterCmpld23Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterCmpld23Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterCmpld23Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterCmpld23FieldComparatorload2Shift = 0
	RegisterCmpld23FieldComparatorload2Mask  = 0xffff
)

// GetComparatorload2 This read/write register is the comparator 2 preload value for the COMP2 register for the corresponding channel in a timer module
func (r *RegisterCmpld23Type) GetComparatorload2() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterCmpld23FieldComparatorload2Mask) >> RegisterCmpld23FieldComparatorload2Shift)
}

// SetComparatorload2 This read/write register is the comparator 2 preload value for the COMP2 register for the corresponding channel in a timer module
func (r *RegisterCmpld23Type) SetComparatorload2(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCmpld23FieldComparatorload2Mask)|(uint16(value)<<RegisterCmpld23FieldComparatorload2Shift))
}

// RegisterCsctrl3Type Timer Channel Comparator Status and Control Register
type RegisterCsctrl3Type uint16

func (r *RegisterCsctrl3Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterCsctrl3Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterCsctrl3Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterCsctrl3Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterCsctrl3Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterCsctrl3FieldCl1EnumType uint8

const (
	// RegisterCsctrl3FieldCl1EnumCl1_0 Never preload
	RegisterCsctrl3FieldCl1EnumCl1_0 RegisterCsctrl3FieldCl1EnumType = 0x0

	// RegisterCsctrl3FieldCl1EnumCl1_1 Load upon successful compare with the value in COMP1
	RegisterCsctrl3FieldCl1EnumCl1_1 RegisterCsctrl3FieldCl1EnumType = 0x1

	// RegisterCsctrl3FieldCl1EnumCl1_2 Load upon successful compare with the value in COMP2
	RegisterCsctrl3FieldCl1EnumCl1_2 RegisterCsctrl3FieldCl1EnumType = 0x2

	RegisterCsctrl3FieldCl1Shift = 0
	RegisterCsctrl3FieldCl1Mask  = 0x3
)

// GetCl1 Compare Load Control 1
func (r *RegisterCsctrl3Type) GetCl1() RegisterCsctrl3FieldCl1EnumType {
	return RegisterCsctrl3FieldCl1EnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCsctrl3FieldCl1Mask) >> RegisterCsctrl3FieldCl1Shift)
}

// SetCl1 Compare Load Control 1
func (r *RegisterCsctrl3Type) SetCl1(value RegisterCsctrl3FieldCl1EnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCsctrl3FieldCl1Mask)|(uint16(value)<<RegisterCsctrl3FieldCl1Shift))
}

type RegisterCsctrl3FieldCl2EnumType uint8

const (
	// RegisterCsctrl3FieldCl2EnumCl2_0 Never preload
	RegisterCsctrl3FieldCl2EnumCl2_0 RegisterCsctrl3FieldCl2EnumType = 0x0

	// RegisterCsctrl3FieldCl2EnumCl2_1 Load upon successful compare with the value in COMP1
	RegisterCsctrl3FieldCl2EnumCl2_1 RegisterCsctrl3FieldCl2EnumType = 0x1

	// RegisterCsctrl3FieldCl2EnumCl2_2 Load upon successful compare with the value in COMP2
	RegisterCsctrl3FieldCl2EnumCl2_2 RegisterCsctrl3FieldCl2EnumType = 0x2

	RegisterCsctrl3FieldCl2Shift = 2
	RegisterCsctrl3FieldCl2Mask  = 0xc
)

// GetCl2 Compare Load Control 2
func (r *RegisterCsctrl3Type) GetCl2() RegisterCsctrl3FieldCl2EnumType {
	return RegisterCsctrl3FieldCl2EnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCsctrl3FieldCl2Mask) >> RegisterCsctrl3FieldCl2Shift)
}

// SetCl2 Compare Load Control 2
func (r *RegisterCsctrl3Type) SetCl2(value RegisterCsctrl3FieldCl2EnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCsctrl3FieldCl2Mask)|(uint16(value)<<RegisterCsctrl3FieldCl2Shift))
}

const (
	RegisterCsctrl3FieldTcf1Shift = 4
	RegisterCsctrl3FieldTcf1Mask  = 0x10
)

// GetTcf1 Timer Compare 1 Interrupt Flag
func (r *RegisterCsctrl3Type) GetTcf1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCsctrl3FieldTcf1Mask) != 0
}

// SetTcf1 Timer Compare 1 Interrupt Flag
func (r *RegisterCsctrl3Type) SetTcf1(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCsctrl3FieldTcf1Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCsctrl3FieldTcf1Mask)
	}
}

const (
	RegisterCsctrl3FieldTcf2Shift = 5
	RegisterCsctrl3FieldTcf2Mask  = 0x20
)

// GetTcf2 Timer Compare 2 Interrupt Flag
func (r *RegisterCsctrl3Type) GetTcf2() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCsctrl3FieldTcf2Mask) != 0
}

// SetTcf2 Timer Compare 2 Interrupt Flag
func (r *RegisterCsctrl3Type) SetTcf2(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCsctrl3FieldTcf2Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCsctrl3FieldTcf2Mask)
	}
}

const (
	RegisterCsctrl3FieldTcf1enShift = 6
	RegisterCsctrl3FieldTcf1enMask  = 0x40
)

// GetTcf1en Timer Compare 1 Interrupt Enable
func (r *RegisterCsctrl3Type) GetTcf1en() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCsctrl3FieldTcf1enMask) != 0
}

// SetTcf1en Timer Compare 1 Interrupt Enable
func (r *RegisterCsctrl3Type) SetTcf1en(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCsctrl3FieldTcf1enMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCsctrl3FieldTcf1enMask)
	}
}

const (
	RegisterCsctrl3FieldTcf2enShift = 7
	RegisterCsctrl3FieldTcf2enMask  = 0x80
)

// GetTcf2en Timer Compare 2 Interrupt Enable
func (r *RegisterCsctrl3Type) GetTcf2en() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCsctrl3FieldTcf2enMask) != 0
}

// SetTcf2en Timer Compare 2 Interrupt Enable
func (r *RegisterCsctrl3Type) SetTcf2en(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCsctrl3FieldTcf2enMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCsctrl3FieldTcf2enMask)
	}
}

type RegisterCsctrl3FieldUpEnumType bool

const (
	// RegisterCsctrl3FieldUpEnumUp_0 The last count was in the DOWN direction.
	RegisterCsctrl3FieldUpEnumUp_0 RegisterCsctrl3FieldUpEnumType = false

	// RegisterCsctrl3FieldUpEnumUp_1 The last count was in the UP direction.
	RegisterCsctrl3FieldUpEnumUp_1 RegisterCsctrl3FieldUpEnumType = true

	RegisterCsctrl3FieldUpShift = 9
	RegisterCsctrl3FieldUpMask  = 0x200
)

// GetUp Counting Direction Indicator
func (r *RegisterCsctrl3Type) GetUp() RegisterCsctrl3FieldUpEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCsctrl3FieldUpMask) != 0
}

type RegisterCsctrl3FieldTciEnumType bool

const (
	// RegisterCsctrl3FieldTciEnumTci_0 Stop counter upon receiving a second trigger event while still counting from the first trigger event.
	RegisterCsctrl3FieldTciEnumTci_0 RegisterCsctrl3FieldTciEnumType = false

	// RegisterCsctrl3FieldTciEnumTci_1 Reload the counter upon receiving a second trigger event while still counting from the first trigger event.
	RegisterCsctrl3FieldTciEnumTci_1 RegisterCsctrl3FieldTciEnumType = true

	RegisterCsctrl3FieldTciShift = 10
	RegisterCsctrl3FieldTciMask  = 0x400
)

// GetTci Triggered Count Initialization Control
func (r *RegisterCsctrl3Type) GetTci() RegisterCsctrl3FieldTciEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCsctrl3FieldTciMask) != 0
}

// SetTci Triggered Count Initialization Control
func (r *RegisterCsctrl3Type) SetTci(value RegisterCsctrl3FieldTciEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCsctrl3FieldTciMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCsctrl3FieldTciMask)
	}
}

type RegisterCsctrl3FieldRocEnumType bool

const (
	// RegisterCsctrl3FieldRocEnumRoc_0 Do not reload the counter on a capture event.
	RegisterCsctrl3FieldRocEnumRoc_0 RegisterCsctrl3FieldRocEnumType = false

	// RegisterCsctrl3FieldRocEnumRoc_1 Reload the counter on a capture event.
	RegisterCsctrl3FieldRocEnumRoc_1 RegisterCsctrl3FieldRocEnumType = true

	RegisterCsctrl3FieldRocShift = 11
	RegisterCsctrl3FieldRocMask  = 0x800
)

// GetRoc Reload on Capture
func (r *RegisterCsctrl3Type) GetRoc() RegisterCsctrl3FieldRocEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCsctrl3FieldRocMask) != 0
}

// SetRoc Reload on Capture
func (r *RegisterCsctrl3Type) SetRoc(value RegisterCsctrl3FieldRocEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCsctrl3FieldRocMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCsctrl3FieldRocMask)
	}
}

type RegisterCsctrl3FieldAlt_loadEnumType bool

const (
	// RegisterCsctrl3FieldAltloadEnumAlt_load_0 Counter can be re-initialized only with the LOAD register.
	RegisterCsctrl3FieldAltloadEnumAlt_load_0 RegisterCsctrl3FieldAlt_loadEnumType = false

	// RegisterCsctrl3FieldAltloadEnumAlt_load_1 Counter can be re-initialized with the LOAD or CMPLD2 registers depending on count direction.
	RegisterCsctrl3FieldAltloadEnumAlt_load_1 RegisterCsctrl3FieldAlt_loadEnumType = true

	RegisterCsctrl3FieldAltloadShift = 12
	RegisterCsctrl3FieldAltloadMask  = 0x1000
)

// GetAltload Alternative Load Enable
func (r *RegisterCsctrl3Type) GetAltload() RegisterCsctrl3FieldAlt_loadEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCsctrl3FieldAltloadMask) != 0
}

// SetAltload Alternative Load Enable
func (r *RegisterCsctrl3Type) SetAltload(value RegisterCsctrl3FieldAlt_loadEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCsctrl3FieldAltloadMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCsctrl3FieldAltloadMask)
	}
}

type RegisterCsctrl3FieldFaultEnumType bool

const (
	// RegisterCsctrl3FieldFaultEnumFault_0 Fault function disabled.
	RegisterCsctrl3FieldFaultEnumFault_0 RegisterCsctrl3FieldFaultEnumType = false

	// RegisterCsctrl3FieldFaultEnumFault_1 Fault function enabled.
	RegisterCsctrl3FieldFaultEnumFault_1 RegisterCsctrl3FieldFaultEnumType = true

	RegisterCsctrl3FieldFaultShift = 13
	RegisterCsctrl3FieldFaultMask  = 0x2000
)

// GetFault Fault Enable
func (r *RegisterCsctrl3Type) GetFault() RegisterCsctrl3FieldFaultEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCsctrl3FieldFaultMask) != 0
}

// SetFault Fault Enable
func (r *RegisterCsctrl3Type) SetFault(value RegisterCsctrl3FieldFaultEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCsctrl3FieldFaultMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCsctrl3FieldFaultMask)
	}
}

type RegisterCsctrl3FieldDbg_enEnumType uint8

const (
	// RegisterCsctrl3FieldDbgenEnumDbg_en_0 Continue with normal operation during debug mode. (default)
	RegisterCsctrl3FieldDbgenEnumDbg_en_0 RegisterCsctrl3FieldDbg_enEnumType = 0x0

	// RegisterCsctrl3FieldDbgenEnumDbg_en_1 Halt TMR counter during debug mode.
	RegisterCsctrl3FieldDbgenEnumDbg_en_1 RegisterCsctrl3FieldDbg_enEnumType = 0x1

	// RegisterCsctrl3FieldDbgenEnumDbg_en_2 Force TMR output to logic 0 (prior to consideration of SCTRL[OPS]).
	RegisterCsctrl3FieldDbgenEnumDbg_en_2 RegisterCsctrl3FieldDbg_enEnumType = 0x2

	// RegisterCsctrl3FieldDbgenEnumDbg_en_3 Both halt counter and force output to 0 during debug mode.
	RegisterCsctrl3FieldDbgenEnumDbg_en_3 RegisterCsctrl3FieldDbg_enEnumType = 0x3

	RegisterCsctrl3FieldDbgenShift = 14
	RegisterCsctrl3FieldDbgenMask  = 0xc000
)

// GetDbgen Debug Actions Enable
func (r *RegisterCsctrl3Type) GetDbgen() RegisterCsctrl3FieldDbg_enEnumType {
	return RegisterCsctrl3FieldDbg_enEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCsctrl3FieldDbgenMask) >> RegisterCsctrl3FieldDbgenShift)
}

// SetDbgen Debug Actions Enable
func (r *RegisterCsctrl3Type) SetDbgen(value RegisterCsctrl3FieldDbg_enEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCsctrl3FieldDbgenMask)|(uint16(value)<<RegisterCsctrl3FieldDbgenShift))
}

// RegisterFilt3Type Timer Channel Input Filter Register
type RegisterFilt3Type uint16

func (r *RegisterFilt3Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterFilt3Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterFilt3Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterFilt3Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterFilt3Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterFilt3FieldFiltperShift = 0
	RegisterFilt3FieldFiltperMask  = 0xff
)

// GetFiltper Input Filter Sample Period
func (r *RegisterFilt3Type) GetFiltper() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterFilt3FieldFiltperMask) >> RegisterFilt3FieldFiltperShift)
}

// SetFiltper Input Filter Sample Period
func (r *RegisterFilt3Type) SetFiltper(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterFilt3FieldFiltperMask)|(uint16(value)<<RegisterFilt3FieldFiltperShift))
}

const (
	RegisterFilt3FieldFiltcntShift = 8
	RegisterFilt3FieldFiltcntMask  = 0x700
)

// GetFiltcnt Input Filter Sample Count
func (r *RegisterFilt3Type) GetFiltcnt() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterFilt3FieldFiltcntMask) >> RegisterFilt3FieldFiltcntShift)
}

// SetFiltcnt Input Filter Sample Count
func (r *RegisterFilt3Type) SetFiltcnt(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterFilt3FieldFiltcntMask)|(uint16(value)<<RegisterFilt3FieldFiltcntShift))
}

// RegisterDma3Type Timer Channel DMA Enable Register
type RegisterDma3Type uint16

func (r *RegisterDma3Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterDma3Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterDma3Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterDma3Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterDma3Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterDma3FieldIefdeShift = 0
	RegisterDma3FieldIefdeMask  = 0x1
)

// GetIefde Input Edge Flag DMA Enable
func (r *RegisterDma3Type) GetIefde() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterDma3FieldIefdeMask) != 0
}

// SetIefde Input Edge Flag DMA Enable
func (r *RegisterDma3Type) SetIefde(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterDma3FieldIefdeMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterDma3FieldIefdeMask)
	}
}

const (
	RegisterDma3FieldCmpld1deShift = 1
	RegisterDma3FieldCmpld1deMask  = 0x2
)

// GetCmpld1de Comparator Preload Register 1 DMA Enable
func (r *RegisterDma3Type) GetCmpld1de() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterDma3FieldCmpld1deMask) != 0
}

// SetCmpld1de Comparator Preload Register 1 DMA Enable
func (r *RegisterDma3Type) SetCmpld1de(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterDma3FieldCmpld1deMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterDma3FieldCmpld1deMask)
	}
}

const (
	RegisterDma3FieldCmpld2deShift = 2
	RegisterDma3FieldCmpld2deMask  = 0x4
)

// GetCmpld2de Comparator Preload Register 2 DMA Enable
func (r *RegisterDma3Type) GetCmpld2de() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterDma3FieldCmpld2deMask) != 0
}

// SetCmpld2de Comparator Preload Register 2 DMA Enable
func (r *RegisterDma3Type) SetCmpld2de(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterDma3FieldCmpld2deMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterDma3FieldCmpld2deMask)
	}
}
