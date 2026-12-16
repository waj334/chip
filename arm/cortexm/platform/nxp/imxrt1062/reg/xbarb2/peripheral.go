//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package xbarb2

import (
	"unsafe"
	"volatile"
)

var (
	Xbarb2 = (*_xbarb2)(unsafe.Pointer(uintptr(0x403c0000)))
	Xbarb3 = (*_xbarb2)(unsafe.Pointer(uintptr(0x403c4000)))
)

type _xbarb2 struct {
	Sel0 RegisterSel0Type
	Sel1 RegisterSel1Type
	Sel2 RegisterSel2Type
	Sel3 RegisterSel3Type
	Sel4 RegisterSel4Type
	Sel5 RegisterSel5Type
	Sel6 RegisterSel6Type
	Sel7 RegisterSel7Type
}

// RegisterSel0Type Crossbar B Select Register 0
type RegisterSel0Type uint16

func (r *RegisterSel0Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel0Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel0Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel0Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel0Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel0FieldSel0Shift = 0
	RegisterSel0FieldSel0Mask  = 0x3f
)

// GetSel0 Input (XBARB_INn) to be muxed to XBARB_OUT0 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel0Type) GetSel0() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel0FieldSel0Mask) >> RegisterSel0FieldSel0Shift)
}

// SetSel0 Input (XBARB_INn) to be muxed to XBARB_OUT0 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel0Type) SetSel0(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel0FieldSel0Mask)|(uint16(value)<<RegisterSel0FieldSel0Shift))
}

const (
	RegisterSel0FieldSel1Shift = 8
	RegisterSel0FieldSel1Mask  = 0x3f00
)

// GetSel1 Input (XBARB_INn) to be muxed to XBARB_OUT1 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel0Type) GetSel1() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel0FieldSel1Mask) >> RegisterSel0FieldSel1Shift)
}

// SetSel1 Input (XBARB_INn) to be muxed to XBARB_OUT1 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel0Type) SetSel1(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel0FieldSel1Mask)|(uint16(value)<<RegisterSel0FieldSel1Shift))
}

// RegisterSel1Type Crossbar B Select Register 1
type RegisterSel1Type uint16

func (r *RegisterSel1Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel1Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel1Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel1Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel1Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel1FieldSel2Shift = 0
	RegisterSel1FieldSel2Mask  = 0x3f
)

// GetSel2 Input (XBARB_INn) to be muxed to XBARB_OUT2 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel1Type) GetSel2() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel1FieldSel2Mask) >> RegisterSel1FieldSel2Shift)
}

// SetSel2 Input (XBARB_INn) to be muxed to XBARB_OUT2 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel1Type) SetSel2(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel1FieldSel2Mask)|(uint16(value)<<RegisterSel1FieldSel2Shift))
}

const (
	RegisterSel1FieldSel3Shift = 8
	RegisterSel1FieldSel3Mask  = 0x3f00
)

// GetSel3 Input (XBARB_INn) to be muxed to XBARB_OUT3 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel1Type) GetSel3() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel1FieldSel3Mask) >> RegisterSel1FieldSel3Shift)
}

// SetSel3 Input (XBARB_INn) to be muxed to XBARB_OUT3 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel1Type) SetSel3(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel1FieldSel3Mask)|(uint16(value)<<RegisterSel1FieldSel3Shift))
}

// RegisterSel2Type Crossbar B Select Register 2
type RegisterSel2Type uint16

func (r *RegisterSel2Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel2Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel2Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel2Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel2Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel2FieldSel4Shift = 0
	RegisterSel2FieldSel4Mask  = 0x3f
)

// GetSel4 Input (XBARB_INn) to be muxed to XBARB_OUT4 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel2Type) GetSel4() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel2FieldSel4Mask) >> RegisterSel2FieldSel4Shift)
}

// SetSel4 Input (XBARB_INn) to be muxed to XBARB_OUT4 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel2Type) SetSel4(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel2FieldSel4Mask)|(uint16(value)<<RegisterSel2FieldSel4Shift))
}

const (
	RegisterSel2FieldSel5Shift = 8
	RegisterSel2FieldSel5Mask  = 0x3f00
)

// GetSel5 Input (XBARB_INn) to be muxed to XBARB_OUT5 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel2Type) GetSel5() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel2FieldSel5Mask) >> RegisterSel2FieldSel5Shift)
}

// SetSel5 Input (XBARB_INn) to be muxed to XBARB_OUT5 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel2Type) SetSel5(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel2FieldSel5Mask)|(uint16(value)<<RegisterSel2FieldSel5Shift))
}

// RegisterSel3Type Crossbar B Select Register 3
type RegisterSel3Type uint16

func (r *RegisterSel3Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel3Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel3Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel3Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel3Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel3FieldSel6Shift = 0
	RegisterSel3FieldSel6Mask  = 0x3f
)

// GetSel6 Input (XBARB_INn) to be muxed to XBARB_OUT6 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel3Type) GetSel6() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel3FieldSel6Mask) >> RegisterSel3FieldSel6Shift)
}

// SetSel6 Input (XBARB_INn) to be muxed to XBARB_OUT6 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel3Type) SetSel6(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel3FieldSel6Mask)|(uint16(value)<<RegisterSel3FieldSel6Shift))
}

const (
	RegisterSel3FieldSel7Shift = 8
	RegisterSel3FieldSel7Mask  = 0x3f00
)

// GetSel7 Input (XBARB_INn) to be muxed to XBARB_OUT7 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel3Type) GetSel7() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel3FieldSel7Mask) >> RegisterSel3FieldSel7Shift)
}

// SetSel7 Input (XBARB_INn) to be muxed to XBARB_OUT7 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel3Type) SetSel7(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel3FieldSel7Mask)|(uint16(value)<<RegisterSel3FieldSel7Shift))
}

// RegisterSel4Type Crossbar B Select Register 4
type RegisterSel4Type uint16

func (r *RegisterSel4Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel4Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel4Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel4Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel4Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel4FieldSel8Shift = 0
	RegisterSel4FieldSel8Mask  = 0x3f
)

// GetSel8 Input (XBARB_INn) to be muxed to XBARB_OUT8 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel4Type) GetSel8() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel4FieldSel8Mask) >> RegisterSel4FieldSel8Shift)
}

// SetSel8 Input (XBARB_INn) to be muxed to XBARB_OUT8 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel4Type) SetSel8(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel4FieldSel8Mask)|(uint16(value)<<RegisterSel4FieldSel8Shift))
}

const (
	RegisterSel4FieldSel9Shift = 8
	RegisterSel4FieldSel9Mask  = 0x3f00
)

// GetSel9 Input (XBARB_INn) to be muxed to XBARB_OUT9 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel4Type) GetSel9() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel4FieldSel9Mask) >> RegisterSel4FieldSel9Shift)
}

// SetSel9 Input (XBARB_INn) to be muxed to XBARB_OUT9 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel4Type) SetSel9(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel4FieldSel9Mask)|(uint16(value)<<RegisterSel4FieldSel9Shift))
}

// RegisterSel5Type Crossbar B Select Register 5
type RegisterSel5Type uint16

func (r *RegisterSel5Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel5Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel5Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel5Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel5Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel5FieldSel10Shift = 0
	RegisterSel5FieldSel10Mask  = 0x3f
)

// GetSel10 Input (XBARB_INn) to be muxed to XBARB_OUT10 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel5Type) GetSel10() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel5FieldSel10Mask) >> RegisterSel5FieldSel10Shift)
}

// SetSel10 Input (XBARB_INn) to be muxed to XBARB_OUT10 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel5Type) SetSel10(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel5FieldSel10Mask)|(uint16(value)<<RegisterSel5FieldSel10Shift))
}

const (
	RegisterSel5FieldSel11Shift = 8
	RegisterSel5FieldSel11Mask  = 0x3f00
)

// GetSel11 Input (XBARB_INn) to be muxed to XBARB_OUT11 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel5Type) GetSel11() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel5FieldSel11Mask) >> RegisterSel5FieldSel11Shift)
}

// SetSel11 Input (XBARB_INn) to be muxed to XBARB_OUT11 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel5Type) SetSel11(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel5FieldSel11Mask)|(uint16(value)<<RegisterSel5FieldSel11Shift))
}

// RegisterSel6Type Crossbar B Select Register 6
type RegisterSel6Type uint16

func (r *RegisterSel6Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel6Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel6Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel6Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel6Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel6FieldSel12Shift = 0
	RegisterSel6FieldSel12Mask  = 0x3f
)

// GetSel12 Input (XBARB_INn) to be muxed to XBARB_OUT12 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel6Type) GetSel12() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel6FieldSel12Mask) >> RegisterSel6FieldSel12Shift)
}

// SetSel12 Input (XBARB_INn) to be muxed to XBARB_OUT12 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel6Type) SetSel12(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel6FieldSel12Mask)|(uint16(value)<<RegisterSel6FieldSel12Shift))
}

const (
	RegisterSel6FieldSel13Shift = 8
	RegisterSel6FieldSel13Mask  = 0x3f00
)

// GetSel13 Input (XBARB_INn) to be muxed to XBARB_OUT13 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel6Type) GetSel13() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel6FieldSel13Mask) >> RegisterSel6FieldSel13Shift)
}

// SetSel13 Input (XBARB_INn) to be muxed to XBARB_OUT13 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel6Type) SetSel13(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel6FieldSel13Mask)|(uint16(value)<<RegisterSel6FieldSel13Shift))
}

// RegisterSel7Type Crossbar B Select Register 7
type RegisterSel7Type uint16

func (r *RegisterSel7Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel7Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel7Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel7Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel7Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel7FieldSel14Shift = 0
	RegisterSel7FieldSel14Mask  = 0x3f
)

// GetSel14 Input (XBARB_INn) to be muxed to XBARB_OUT14 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel7Type) GetSel14() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel7FieldSel14Mask) >> RegisterSel7FieldSel14Shift)
}

// SetSel14 Input (XBARB_INn) to be muxed to XBARB_OUT14 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel7Type) SetSel14(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel7FieldSel14Mask)|(uint16(value)<<RegisterSel7FieldSel14Shift))
}

const (
	RegisterSel7FieldSel15Shift = 8
	RegisterSel7FieldSel15Mask  = 0x3f00
)

// GetSel15 Input (XBARB_INn) to be muxed to XBARB_OUT15 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel7Type) GetSel15() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel7FieldSel15Mask) >> RegisterSel7FieldSel15Shift)
}

// SetSel15 Input (XBARB_INn) to be muxed to XBARB_OUT15 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel7Type) SetSel15(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel7FieldSel15Mask)|(uint16(value)<<RegisterSel7FieldSel15Shift))
}
