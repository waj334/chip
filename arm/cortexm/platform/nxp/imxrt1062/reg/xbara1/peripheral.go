//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package xbara1

import (
	"unsafe"
	"volatile"
)

var (
	Xbara1 = (*_xbara1)(unsafe.Pointer(uintptr(0x403bc000)))
)

type _xbara1 struct {
	Sel0  RegisterSel0Type
	Sel1  RegisterSel1Type
	Sel2  RegisterSel2Type
	Sel3  RegisterSel3Type
	Sel4  RegisterSel4Type
	Sel5  RegisterSel5Type
	Sel6  RegisterSel6Type
	Sel7  RegisterSel7Type
	Sel8  RegisterSel8Type
	Sel9  RegisterSel9Type
	Sel10 RegisterSel10Type
	Sel11 RegisterSel11Type
	Sel12 RegisterSel12Type
	Sel13 RegisterSel13Type
	Sel14 RegisterSel14Type
	Sel15 RegisterSel15Type
	Sel16 RegisterSel16Type
	Sel17 RegisterSel17Type
	Sel18 RegisterSel18Type
	Sel19 RegisterSel19Type
	Sel20 RegisterSel20Type
	Sel21 RegisterSel21Type
	Sel22 RegisterSel22Type
	Sel23 RegisterSel23Type
	Sel24 RegisterSel24Type
	Sel25 RegisterSel25Type
	Sel26 RegisterSel26Type
	Sel27 RegisterSel27Type
	Sel28 RegisterSel28Type
	Sel29 RegisterSel29Type
	Sel30 RegisterSel30Type
	Sel31 RegisterSel31Type
	Sel32 RegisterSel32Type
	Sel33 RegisterSel33Type
	Sel34 RegisterSel34Type
	Sel35 RegisterSel35Type
	Sel36 RegisterSel36Type
	Sel37 RegisterSel37Type
	Sel38 RegisterSel38Type
	Sel39 RegisterSel39Type
	Sel40 RegisterSel40Type
	Sel41 RegisterSel41Type
	Sel42 RegisterSel42Type
	Sel43 RegisterSel43Type
	Sel44 RegisterSel44Type
	Sel45 RegisterSel45Type
	Sel46 RegisterSel46Type
	Sel47 RegisterSel47Type
	Sel48 RegisterSel48Type
	Sel49 RegisterSel49Type
	Sel50 RegisterSel50Type
	Sel51 RegisterSel51Type
	Sel52 RegisterSel52Type
	Sel53 RegisterSel53Type
	Sel54 RegisterSel54Type
	Sel55 RegisterSel55Type
	Sel56 RegisterSel56Type
	Sel57 RegisterSel57Type
	Sel58 RegisterSel58Type
	Sel59 RegisterSel59Type
	Sel60 RegisterSel60Type
	Sel61 RegisterSel61Type
	Sel62 RegisterSel62Type
	Sel63 RegisterSel63Type
	Sel64 RegisterSel64Type
	Sel65 RegisterSel65Type
	Ctrl0 RegisterCtrl0Type
	Ctrl1 RegisterCtrl1Type
}

// RegisterSel0Type Crossbar A Select Register 0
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
	RegisterSel0FieldSel0Mask  = 0x7f
)

// GetSel0 Input (XBARA_INn) to be muxed to XBARA_OUT0 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel0Type) GetSel0() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel0FieldSel0Mask) >> RegisterSel0FieldSel0Shift)
}

// SetSel0 Input (XBARA_INn) to be muxed to XBARA_OUT0 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel0Type) SetSel0(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel0FieldSel0Mask)|(uint16(value)<<RegisterSel0FieldSel0Shift))
}

const (
	RegisterSel0FieldSel1Shift = 8
	RegisterSel0FieldSel1Mask  = 0x7f00
)

// GetSel1 Input (XBARA_INn) to be muxed to XBARA_OUT1 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel0Type) GetSel1() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel0FieldSel1Mask) >> RegisterSel0FieldSel1Shift)
}

// SetSel1 Input (XBARA_INn) to be muxed to XBARA_OUT1 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel0Type) SetSel1(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel0FieldSel1Mask)|(uint16(value)<<RegisterSel0FieldSel1Shift))
}

// RegisterSel1Type Crossbar A Select Register 1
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
	RegisterSel1FieldSel2Mask  = 0x7f
)

// GetSel2 Input (XBARA_INn) to be muxed to XBARA_OUT2 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel1Type) GetSel2() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel1FieldSel2Mask) >> RegisterSel1FieldSel2Shift)
}

// SetSel2 Input (XBARA_INn) to be muxed to XBARA_OUT2 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel1Type) SetSel2(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel1FieldSel2Mask)|(uint16(value)<<RegisterSel1FieldSel2Shift))
}

const (
	RegisterSel1FieldSel3Shift = 8
	RegisterSel1FieldSel3Mask  = 0x7f00
)

// GetSel3 Input (XBARA_INn) to be muxed to XBARA_OUT3 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel1Type) GetSel3() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel1FieldSel3Mask) >> RegisterSel1FieldSel3Shift)
}

// SetSel3 Input (XBARA_INn) to be muxed to XBARA_OUT3 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel1Type) SetSel3(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel1FieldSel3Mask)|(uint16(value)<<RegisterSel1FieldSel3Shift))
}

// RegisterSel2Type Crossbar A Select Register 2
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
	RegisterSel2FieldSel4Mask  = 0x7f
)

// GetSel4 Input (XBARA_INn) to be muxed to XBARA_OUT4 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel2Type) GetSel4() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel2FieldSel4Mask) >> RegisterSel2FieldSel4Shift)
}

// SetSel4 Input (XBARA_INn) to be muxed to XBARA_OUT4 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel2Type) SetSel4(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel2FieldSel4Mask)|(uint16(value)<<RegisterSel2FieldSel4Shift))
}

const (
	RegisterSel2FieldSel5Shift = 8
	RegisterSel2FieldSel5Mask  = 0x7f00
)

// GetSel5 Input (XBARA_INn) to be muxed to XBARA_OUT5 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel2Type) GetSel5() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel2FieldSel5Mask) >> RegisterSel2FieldSel5Shift)
}

// SetSel5 Input (XBARA_INn) to be muxed to XBARA_OUT5 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel2Type) SetSel5(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel2FieldSel5Mask)|(uint16(value)<<RegisterSel2FieldSel5Shift))
}

// RegisterSel3Type Crossbar A Select Register 3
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
	RegisterSel3FieldSel6Mask  = 0x7f
)

// GetSel6 Input (XBARA_INn) to be muxed to XBARA_OUT6 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel3Type) GetSel6() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel3FieldSel6Mask) >> RegisterSel3FieldSel6Shift)
}

// SetSel6 Input (XBARA_INn) to be muxed to XBARA_OUT6 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel3Type) SetSel6(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel3FieldSel6Mask)|(uint16(value)<<RegisterSel3FieldSel6Shift))
}

const (
	RegisterSel3FieldSel7Shift = 8
	RegisterSel3FieldSel7Mask  = 0x7f00
)

// GetSel7 Input (XBARA_INn) to be muxed to XBARA_OUT7 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel3Type) GetSel7() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel3FieldSel7Mask) >> RegisterSel3FieldSel7Shift)
}

// SetSel7 Input (XBARA_INn) to be muxed to XBARA_OUT7 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel3Type) SetSel7(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel3FieldSel7Mask)|(uint16(value)<<RegisterSel3FieldSel7Shift))
}

// RegisterSel4Type Crossbar A Select Register 4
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
	RegisterSel4FieldSel8Mask  = 0x7f
)

// GetSel8 Input (XBARA_INn) to be muxed to XBARA_OUT8 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel4Type) GetSel8() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel4FieldSel8Mask) >> RegisterSel4FieldSel8Shift)
}

// SetSel8 Input (XBARA_INn) to be muxed to XBARA_OUT8 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel4Type) SetSel8(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel4FieldSel8Mask)|(uint16(value)<<RegisterSel4FieldSel8Shift))
}

const (
	RegisterSel4FieldSel9Shift = 8
	RegisterSel4FieldSel9Mask  = 0x7f00
)

// GetSel9 Input (XBARA_INn) to be muxed to XBARA_OUT9 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel4Type) GetSel9() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel4FieldSel9Mask) >> RegisterSel4FieldSel9Shift)
}

// SetSel9 Input (XBARA_INn) to be muxed to XBARA_OUT9 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel4Type) SetSel9(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel4FieldSel9Mask)|(uint16(value)<<RegisterSel4FieldSel9Shift))
}

// RegisterSel5Type Crossbar A Select Register 5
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
	RegisterSel5FieldSel10Mask  = 0x7f
)

// GetSel10 Input (XBARA_INn) to be muxed to XBARA_OUT10 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel5Type) GetSel10() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel5FieldSel10Mask) >> RegisterSel5FieldSel10Shift)
}

// SetSel10 Input (XBARA_INn) to be muxed to XBARA_OUT10 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel5Type) SetSel10(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel5FieldSel10Mask)|(uint16(value)<<RegisterSel5FieldSel10Shift))
}

const (
	RegisterSel5FieldSel11Shift = 8
	RegisterSel5FieldSel11Mask  = 0x7f00
)

// GetSel11 Input (XBARA_INn) to be muxed to XBARA_OUT11 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel5Type) GetSel11() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel5FieldSel11Mask) >> RegisterSel5FieldSel11Shift)
}

// SetSel11 Input (XBARA_INn) to be muxed to XBARA_OUT11 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel5Type) SetSel11(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel5FieldSel11Mask)|(uint16(value)<<RegisterSel5FieldSel11Shift))
}

// RegisterSel6Type Crossbar A Select Register 6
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
	RegisterSel6FieldSel12Mask  = 0x7f
)

// GetSel12 Input (XBARA_INn) to be muxed to XBARA_OUT12 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel6Type) GetSel12() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel6FieldSel12Mask) >> RegisterSel6FieldSel12Shift)
}

// SetSel12 Input (XBARA_INn) to be muxed to XBARA_OUT12 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel6Type) SetSel12(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel6FieldSel12Mask)|(uint16(value)<<RegisterSel6FieldSel12Shift))
}

const (
	RegisterSel6FieldSel13Shift = 8
	RegisterSel6FieldSel13Mask  = 0x7f00
)

// GetSel13 Input (XBARA_INn) to be muxed to XBARA_OUT13 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel6Type) GetSel13() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel6FieldSel13Mask) >> RegisterSel6FieldSel13Shift)
}

// SetSel13 Input (XBARA_INn) to be muxed to XBARA_OUT13 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel6Type) SetSel13(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel6FieldSel13Mask)|(uint16(value)<<RegisterSel6FieldSel13Shift))
}

// RegisterSel7Type Crossbar A Select Register 7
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
	RegisterSel7FieldSel14Mask  = 0x7f
)

// GetSel14 Input (XBARA_INn) to be muxed to XBARA_OUT14 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel7Type) GetSel14() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel7FieldSel14Mask) >> RegisterSel7FieldSel14Shift)
}

// SetSel14 Input (XBARA_INn) to be muxed to XBARA_OUT14 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel7Type) SetSel14(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel7FieldSel14Mask)|(uint16(value)<<RegisterSel7FieldSel14Shift))
}

const (
	RegisterSel7FieldSel15Shift = 8
	RegisterSel7FieldSel15Mask  = 0x7f00
)

// GetSel15 Input (XBARA_INn) to be muxed to XBARA_OUT15 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel7Type) GetSel15() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel7FieldSel15Mask) >> RegisterSel7FieldSel15Shift)
}

// SetSel15 Input (XBARA_INn) to be muxed to XBARA_OUT15 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel7Type) SetSel15(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel7FieldSel15Mask)|(uint16(value)<<RegisterSel7FieldSel15Shift))
}

// RegisterSel8Type Crossbar A Select Register 8
type RegisterSel8Type uint16

func (r *RegisterSel8Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel8Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel8Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel8Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel8Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel8FieldSel16Shift = 0
	RegisterSel8FieldSel16Mask  = 0x7f
)

// GetSel16 Input (XBARA_INn) to be muxed to XBARA_OUT16 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel8Type) GetSel16() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel8FieldSel16Mask) >> RegisterSel8FieldSel16Shift)
}

// SetSel16 Input (XBARA_INn) to be muxed to XBARA_OUT16 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel8Type) SetSel16(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel8FieldSel16Mask)|(uint16(value)<<RegisterSel8FieldSel16Shift))
}

const (
	RegisterSel8FieldSel17Shift = 8
	RegisterSel8FieldSel17Mask  = 0x7f00
)

// GetSel17 Input (XBARA_INn) to be muxed to XBARA_OUT17 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel8Type) GetSel17() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel8FieldSel17Mask) >> RegisterSel8FieldSel17Shift)
}

// SetSel17 Input (XBARA_INn) to be muxed to XBARA_OUT17 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel8Type) SetSel17(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel8FieldSel17Mask)|(uint16(value)<<RegisterSel8FieldSel17Shift))
}

// RegisterSel9Type Crossbar A Select Register 9
type RegisterSel9Type uint16

func (r *RegisterSel9Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel9Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel9Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel9Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel9Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel9FieldSel18Shift = 0
	RegisterSel9FieldSel18Mask  = 0x7f
)

// GetSel18 Input (XBARA_INn) to be muxed to XBARA_OUT18 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel9Type) GetSel18() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel9FieldSel18Mask) >> RegisterSel9FieldSel18Shift)
}

// SetSel18 Input (XBARA_INn) to be muxed to XBARA_OUT18 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel9Type) SetSel18(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel9FieldSel18Mask)|(uint16(value)<<RegisterSel9FieldSel18Shift))
}

const (
	RegisterSel9FieldSel19Shift = 8
	RegisterSel9FieldSel19Mask  = 0x7f00
)

// GetSel19 Input (XBARA_INn) to be muxed to XBARA_OUT19 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel9Type) GetSel19() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel9FieldSel19Mask) >> RegisterSel9FieldSel19Shift)
}

// SetSel19 Input (XBARA_INn) to be muxed to XBARA_OUT19 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel9Type) SetSel19(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel9FieldSel19Mask)|(uint16(value)<<RegisterSel9FieldSel19Shift))
}

// RegisterSel10Type Crossbar A Select Register 10
type RegisterSel10Type uint16

func (r *RegisterSel10Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel10Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel10Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel10Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel10Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel10FieldSel20Shift = 0
	RegisterSel10FieldSel20Mask  = 0x7f
)

// GetSel20 Input (XBARA_INn) to be muxed to XBARA_OUT20 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel10Type) GetSel20() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel10FieldSel20Mask) >> RegisterSel10FieldSel20Shift)
}

// SetSel20 Input (XBARA_INn) to be muxed to XBARA_OUT20 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel10Type) SetSel20(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel10FieldSel20Mask)|(uint16(value)<<RegisterSel10FieldSel20Shift))
}

const (
	RegisterSel10FieldSel21Shift = 8
	RegisterSel10FieldSel21Mask  = 0x7f00
)

// GetSel21 Input (XBARA_INn) to be muxed to XBARA_OUT21 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel10Type) GetSel21() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel10FieldSel21Mask) >> RegisterSel10FieldSel21Shift)
}

// SetSel21 Input (XBARA_INn) to be muxed to XBARA_OUT21 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel10Type) SetSel21(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel10FieldSel21Mask)|(uint16(value)<<RegisterSel10FieldSel21Shift))
}

// RegisterSel11Type Crossbar A Select Register 11
type RegisterSel11Type uint16

func (r *RegisterSel11Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel11Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel11Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel11Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel11Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel11FieldSel22Shift = 0
	RegisterSel11FieldSel22Mask  = 0x7f
)

// GetSel22 Input (XBARA_INn) to be muxed to XBARA_OUT22 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel11Type) GetSel22() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel11FieldSel22Mask) >> RegisterSel11FieldSel22Shift)
}

// SetSel22 Input (XBARA_INn) to be muxed to XBARA_OUT22 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel11Type) SetSel22(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel11FieldSel22Mask)|(uint16(value)<<RegisterSel11FieldSel22Shift))
}

const (
	RegisterSel11FieldSel23Shift = 8
	RegisterSel11FieldSel23Mask  = 0x7f00
)

// GetSel23 Input (XBARA_INn) to be muxed to XBARA_OUT23 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel11Type) GetSel23() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel11FieldSel23Mask) >> RegisterSel11FieldSel23Shift)
}

// SetSel23 Input (XBARA_INn) to be muxed to XBARA_OUT23 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel11Type) SetSel23(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel11FieldSel23Mask)|(uint16(value)<<RegisterSel11FieldSel23Shift))
}

// RegisterSel12Type Crossbar A Select Register 12
type RegisterSel12Type uint16

func (r *RegisterSel12Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel12Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel12Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel12Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel12Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel12FieldSel24Shift = 0
	RegisterSel12FieldSel24Mask  = 0x7f
)

// GetSel24 Input (XBARA_INn) to be muxed to XBARA_OUT24 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel12Type) GetSel24() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel12FieldSel24Mask) >> RegisterSel12FieldSel24Shift)
}

// SetSel24 Input (XBARA_INn) to be muxed to XBARA_OUT24 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel12Type) SetSel24(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel12FieldSel24Mask)|(uint16(value)<<RegisterSel12FieldSel24Shift))
}

const (
	RegisterSel12FieldSel25Shift = 8
	RegisterSel12FieldSel25Mask  = 0x7f00
)

// GetSel25 Input (XBARA_INn) to be muxed to XBARA_OUT25 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel12Type) GetSel25() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel12FieldSel25Mask) >> RegisterSel12FieldSel25Shift)
}

// SetSel25 Input (XBARA_INn) to be muxed to XBARA_OUT25 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel12Type) SetSel25(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel12FieldSel25Mask)|(uint16(value)<<RegisterSel12FieldSel25Shift))
}

// RegisterSel13Type Crossbar A Select Register 13
type RegisterSel13Type uint16

func (r *RegisterSel13Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel13Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel13Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel13Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel13Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel13FieldSel26Shift = 0
	RegisterSel13FieldSel26Mask  = 0x7f
)

// GetSel26 Input (XBARA_INn) to be muxed to XBARA_OUT26 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel13Type) GetSel26() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel13FieldSel26Mask) >> RegisterSel13FieldSel26Shift)
}

// SetSel26 Input (XBARA_INn) to be muxed to XBARA_OUT26 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel13Type) SetSel26(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel13FieldSel26Mask)|(uint16(value)<<RegisterSel13FieldSel26Shift))
}

const (
	RegisterSel13FieldSel27Shift = 8
	RegisterSel13FieldSel27Mask  = 0x7f00
)

// GetSel27 Input (XBARA_INn) to be muxed to XBARA_OUT27 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel13Type) GetSel27() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel13FieldSel27Mask) >> RegisterSel13FieldSel27Shift)
}

// SetSel27 Input (XBARA_INn) to be muxed to XBARA_OUT27 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel13Type) SetSel27(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel13FieldSel27Mask)|(uint16(value)<<RegisterSel13FieldSel27Shift))
}

// RegisterSel14Type Crossbar A Select Register 14
type RegisterSel14Type uint16

func (r *RegisterSel14Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel14Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel14Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel14Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel14Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel14FieldSel28Shift = 0
	RegisterSel14FieldSel28Mask  = 0x7f
)

// GetSel28 Input (XBARA_INn) to be muxed to XBARA_OUT28 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel14Type) GetSel28() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel14FieldSel28Mask) >> RegisterSel14FieldSel28Shift)
}

// SetSel28 Input (XBARA_INn) to be muxed to XBARA_OUT28 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel14Type) SetSel28(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel14FieldSel28Mask)|(uint16(value)<<RegisterSel14FieldSel28Shift))
}

const (
	RegisterSel14FieldSel29Shift = 8
	RegisterSel14FieldSel29Mask  = 0x7f00
)

// GetSel29 Input (XBARA_INn) to be muxed to XBARA_OUT29 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel14Type) GetSel29() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel14FieldSel29Mask) >> RegisterSel14FieldSel29Shift)
}

// SetSel29 Input (XBARA_INn) to be muxed to XBARA_OUT29 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel14Type) SetSel29(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel14FieldSel29Mask)|(uint16(value)<<RegisterSel14FieldSel29Shift))
}

// RegisterSel15Type Crossbar A Select Register 15
type RegisterSel15Type uint16

func (r *RegisterSel15Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel15Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel15Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel15Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel15Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel15FieldSel30Shift = 0
	RegisterSel15FieldSel30Mask  = 0x7f
)

// GetSel30 Input (XBARA_INn) to be muxed to XBARA_OUT30 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel15Type) GetSel30() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel15FieldSel30Mask) >> RegisterSel15FieldSel30Shift)
}

// SetSel30 Input (XBARA_INn) to be muxed to XBARA_OUT30 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel15Type) SetSel30(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel15FieldSel30Mask)|(uint16(value)<<RegisterSel15FieldSel30Shift))
}

const (
	RegisterSel15FieldSel31Shift = 8
	RegisterSel15FieldSel31Mask  = 0x7f00
)

// GetSel31 Input (XBARA_INn) to be muxed to XBARA_OUT31 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel15Type) GetSel31() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel15FieldSel31Mask) >> RegisterSel15FieldSel31Shift)
}

// SetSel31 Input (XBARA_INn) to be muxed to XBARA_OUT31 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel15Type) SetSel31(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel15FieldSel31Mask)|(uint16(value)<<RegisterSel15FieldSel31Shift))
}

// RegisterSel16Type Crossbar A Select Register 16
type RegisterSel16Type uint16

func (r *RegisterSel16Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel16Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel16Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel16Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel16Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel16FieldSel32Shift = 0
	RegisterSel16FieldSel32Mask  = 0x7f
)

// GetSel32 Input (XBARA_INn) to be muxed to XBARA_OUT32 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel16Type) GetSel32() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel16FieldSel32Mask) >> RegisterSel16FieldSel32Shift)
}

// SetSel32 Input (XBARA_INn) to be muxed to XBARA_OUT32 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel16Type) SetSel32(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel16FieldSel32Mask)|(uint16(value)<<RegisterSel16FieldSel32Shift))
}

const (
	RegisterSel16FieldSel33Shift = 8
	RegisterSel16FieldSel33Mask  = 0x7f00
)

// GetSel33 Input (XBARA_INn) to be muxed to XBARA_OUT33 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel16Type) GetSel33() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel16FieldSel33Mask) >> RegisterSel16FieldSel33Shift)
}

// SetSel33 Input (XBARA_INn) to be muxed to XBARA_OUT33 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel16Type) SetSel33(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel16FieldSel33Mask)|(uint16(value)<<RegisterSel16FieldSel33Shift))
}

// RegisterSel17Type Crossbar A Select Register 17
type RegisterSel17Type uint16

func (r *RegisterSel17Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel17Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel17Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel17Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel17Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel17FieldSel34Shift = 0
	RegisterSel17FieldSel34Mask  = 0x7f
)

// GetSel34 Input (XBARA_INn) to be muxed to XBARA_OUT34 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel17Type) GetSel34() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel17FieldSel34Mask) >> RegisterSel17FieldSel34Shift)
}

// SetSel34 Input (XBARA_INn) to be muxed to XBARA_OUT34 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel17Type) SetSel34(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel17FieldSel34Mask)|(uint16(value)<<RegisterSel17FieldSel34Shift))
}

const (
	RegisterSel17FieldSel35Shift = 8
	RegisterSel17FieldSel35Mask  = 0x7f00
)

// GetSel35 Input (XBARA_INn) to be muxed to XBARA_OUT35 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel17Type) GetSel35() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel17FieldSel35Mask) >> RegisterSel17FieldSel35Shift)
}

// SetSel35 Input (XBARA_INn) to be muxed to XBARA_OUT35 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel17Type) SetSel35(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel17FieldSel35Mask)|(uint16(value)<<RegisterSel17FieldSel35Shift))
}

// RegisterSel18Type Crossbar A Select Register 18
type RegisterSel18Type uint16

func (r *RegisterSel18Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel18Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel18Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel18Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel18Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel18FieldSel36Shift = 0
	RegisterSel18FieldSel36Mask  = 0x7f
)

// GetSel36 Input (XBARA_INn) to be muxed to XBARA_OUT36 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel18Type) GetSel36() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel18FieldSel36Mask) >> RegisterSel18FieldSel36Shift)
}

// SetSel36 Input (XBARA_INn) to be muxed to XBARA_OUT36 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel18Type) SetSel36(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel18FieldSel36Mask)|(uint16(value)<<RegisterSel18FieldSel36Shift))
}

const (
	RegisterSel18FieldSel37Shift = 8
	RegisterSel18FieldSel37Mask  = 0x7f00
)

// GetSel37 Input (XBARA_INn) to be muxed to XBARA_OUT37 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel18Type) GetSel37() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel18FieldSel37Mask) >> RegisterSel18FieldSel37Shift)
}

// SetSel37 Input (XBARA_INn) to be muxed to XBARA_OUT37 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel18Type) SetSel37(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel18FieldSel37Mask)|(uint16(value)<<RegisterSel18FieldSel37Shift))
}

// RegisterSel19Type Crossbar A Select Register 19
type RegisterSel19Type uint16

func (r *RegisterSel19Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel19Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel19Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel19Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel19Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel19FieldSel38Shift = 0
	RegisterSel19FieldSel38Mask  = 0x7f
)

// GetSel38 Input (XBARA_INn) to be muxed to XBARA_OUT38 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel19Type) GetSel38() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel19FieldSel38Mask) >> RegisterSel19FieldSel38Shift)
}

// SetSel38 Input (XBARA_INn) to be muxed to XBARA_OUT38 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel19Type) SetSel38(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel19FieldSel38Mask)|(uint16(value)<<RegisterSel19FieldSel38Shift))
}

const (
	RegisterSel19FieldSel39Shift = 8
	RegisterSel19FieldSel39Mask  = 0x7f00
)

// GetSel39 Input (XBARA_INn) to be muxed to XBARA_OUT39 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel19Type) GetSel39() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel19FieldSel39Mask) >> RegisterSel19FieldSel39Shift)
}

// SetSel39 Input (XBARA_INn) to be muxed to XBARA_OUT39 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel19Type) SetSel39(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel19FieldSel39Mask)|(uint16(value)<<RegisterSel19FieldSel39Shift))
}

// RegisterSel20Type Crossbar A Select Register 20
type RegisterSel20Type uint16

func (r *RegisterSel20Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel20Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel20Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel20Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel20Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel20FieldSel40Shift = 0
	RegisterSel20FieldSel40Mask  = 0x7f
)

// GetSel40 Input (XBARA_INn) to be muxed to XBARA_OUT40 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel20Type) GetSel40() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel20FieldSel40Mask) >> RegisterSel20FieldSel40Shift)
}

// SetSel40 Input (XBARA_INn) to be muxed to XBARA_OUT40 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel20Type) SetSel40(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel20FieldSel40Mask)|(uint16(value)<<RegisterSel20FieldSel40Shift))
}

const (
	RegisterSel20FieldSel41Shift = 8
	RegisterSel20FieldSel41Mask  = 0x7f00
)

// GetSel41 Input (XBARA_INn) to be muxed to XBARA_OUT41 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel20Type) GetSel41() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel20FieldSel41Mask) >> RegisterSel20FieldSel41Shift)
}

// SetSel41 Input (XBARA_INn) to be muxed to XBARA_OUT41 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel20Type) SetSel41(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel20FieldSel41Mask)|(uint16(value)<<RegisterSel20FieldSel41Shift))
}

// RegisterSel21Type Crossbar A Select Register 21
type RegisterSel21Type uint16

func (r *RegisterSel21Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel21Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel21Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel21Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel21Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel21FieldSel42Shift = 0
	RegisterSel21FieldSel42Mask  = 0x7f
)

// GetSel42 Input (XBARA_INn) to be muxed to XBARA_OUT42 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel21Type) GetSel42() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel21FieldSel42Mask) >> RegisterSel21FieldSel42Shift)
}

// SetSel42 Input (XBARA_INn) to be muxed to XBARA_OUT42 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel21Type) SetSel42(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel21FieldSel42Mask)|(uint16(value)<<RegisterSel21FieldSel42Shift))
}

const (
	RegisterSel21FieldSel43Shift = 8
	RegisterSel21FieldSel43Mask  = 0x7f00
)

// GetSel43 Input (XBARA_INn) to be muxed to XBARA_OUT43 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel21Type) GetSel43() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel21FieldSel43Mask) >> RegisterSel21FieldSel43Shift)
}

// SetSel43 Input (XBARA_INn) to be muxed to XBARA_OUT43 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel21Type) SetSel43(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel21FieldSel43Mask)|(uint16(value)<<RegisterSel21FieldSel43Shift))
}

// RegisterSel22Type Crossbar A Select Register 22
type RegisterSel22Type uint16

func (r *RegisterSel22Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel22Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel22Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel22Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel22Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel22FieldSel44Shift = 0
	RegisterSel22FieldSel44Mask  = 0x7f
)

// GetSel44 Input (XBARA_INn) to be muxed to XBARA_OUT44 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel22Type) GetSel44() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel22FieldSel44Mask) >> RegisterSel22FieldSel44Shift)
}

// SetSel44 Input (XBARA_INn) to be muxed to XBARA_OUT44 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel22Type) SetSel44(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel22FieldSel44Mask)|(uint16(value)<<RegisterSel22FieldSel44Shift))
}

const (
	RegisterSel22FieldSel45Shift = 8
	RegisterSel22FieldSel45Mask  = 0x7f00
)

// GetSel45 Input (XBARA_INn) to be muxed to XBARA_OUT45 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel22Type) GetSel45() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel22FieldSel45Mask) >> RegisterSel22FieldSel45Shift)
}

// SetSel45 Input (XBARA_INn) to be muxed to XBARA_OUT45 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel22Type) SetSel45(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel22FieldSel45Mask)|(uint16(value)<<RegisterSel22FieldSel45Shift))
}

// RegisterSel23Type Crossbar A Select Register 23
type RegisterSel23Type uint16

func (r *RegisterSel23Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel23Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel23Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel23Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel23Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel23FieldSel46Shift = 0
	RegisterSel23FieldSel46Mask  = 0x7f
)

// GetSel46 Input (XBARA_INn) to be muxed to XBARA_OUT46 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel23Type) GetSel46() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel23FieldSel46Mask) >> RegisterSel23FieldSel46Shift)
}

// SetSel46 Input (XBARA_INn) to be muxed to XBARA_OUT46 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel23Type) SetSel46(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel23FieldSel46Mask)|(uint16(value)<<RegisterSel23FieldSel46Shift))
}

const (
	RegisterSel23FieldSel47Shift = 8
	RegisterSel23FieldSel47Mask  = 0x7f00
)

// GetSel47 Input (XBARA_INn) to be muxed to XBARA_OUT47 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel23Type) GetSel47() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel23FieldSel47Mask) >> RegisterSel23FieldSel47Shift)
}

// SetSel47 Input (XBARA_INn) to be muxed to XBARA_OUT47 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel23Type) SetSel47(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel23FieldSel47Mask)|(uint16(value)<<RegisterSel23FieldSel47Shift))
}

// RegisterSel24Type Crossbar A Select Register 24
type RegisterSel24Type uint16

func (r *RegisterSel24Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel24Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel24Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel24Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel24Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel24FieldSel48Shift = 0
	RegisterSel24FieldSel48Mask  = 0x7f
)

// GetSel48 Input (XBARA_INn) to be muxed to XBARA_OUT48 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel24Type) GetSel48() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel24FieldSel48Mask) >> RegisterSel24FieldSel48Shift)
}

// SetSel48 Input (XBARA_INn) to be muxed to XBARA_OUT48 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel24Type) SetSel48(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel24FieldSel48Mask)|(uint16(value)<<RegisterSel24FieldSel48Shift))
}

const (
	RegisterSel24FieldSel49Shift = 8
	RegisterSel24FieldSel49Mask  = 0x7f00
)

// GetSel49 Input (XBARA_INn) to be muxed to XBARA_OUT49 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel24Type) GetSel49() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel24FieldSel49Mask) >> RegisterSel24FieldSel49Shift)
}

// SetSel49 Input (XBARA_INn) to be muxed to XBARA_OUT49 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel24Type) SetSel49(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel24FieldSel49Mask)|(uint16(value)<<RegisterSel24FieldSel49Shift))
}

// RegisterSel25Type Crossbar A Select Register 25
type RegisterSel25Type uint16

func (r *RegisterSel25Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel25Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel25Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel25Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel25Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel25FieldSel50Shift = 0
	RegisterSel25FieldSel50Mask  = 0x7f
)

// GetSel50 Input (XBARA_INn) to be muxed to XBARA_OUT50 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel25Type) GetSel50() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel25FieldSel50Mask) >> RegisterSel25FieldSel50Shift)
}

// SetSel50 Input (XBARA_INn) to be muxed to XBARA_OUT50 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel25Type) SetSel50(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel25FieldSel50Mask)|(uint16(value)<<RegisterSel25FieldSel50Shift))
}

const (
	RegisterSel25FieldSel51Shift = 8
	RegisterSel25FieldSel51Mask  = 0x7f00
)

// GetSel51 Input (XBARA_INn) to be muxed to XBARA_OUT51 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel25Type) GetSel51() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel25FieldSel51Mask) >> RegisterSel25FieldSel51Shift)
}

// SetSel51 Input (XBARA_INn) to be muxed to XBARA_OUT51 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel25Type) SetSel51(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel25FieldSel51Mask)|(uint16(value)<<RegisterSel25FieldSel51Shift))
}

// RegisterSel26Type Crossbar A Select Register 26
type RegisterSel26Type uint16

func (r *RegisterSel26Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel26Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel26Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel26Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel26Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel26FieldSel52Shift = 0
	RegisterSel26FieldSel52Mask  = 0x7f
)

// GetSel52 Input (XBARA_INn) to be muxed to XBARA_OUT52 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel26Type) GetSel52() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel26FieldSel52Mask) >> RegisterSel26FieldSel52Shift)
}

// SetSel52 Input (XBARA_INn) to be muxed to XBARA_OUT52 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel26Type) SetSel52(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel26FieldSel52Mask)|(uint16(value)<<RegisterSel26FieldSel52Shift))
}

const (
	RegisterSel26FieldSel53Shift = 8
	RegisterSel26FieldSel53Mask  = 0x7f00
)

// GetSel53 Input (XBARA_INn) to be muxed to XBARA_OUT53 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel26Type) GetSel53() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel26FieldSel53Mask) >> RegisterSel26FieldSel53Shift)
}

// SetSel53 Input (XBARA_INn) to be muxed to XBARA_OUT53 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel26Type) SetSel53(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel26FieldSel53Mask)|(uint16(value)<<RegisterSel26FieldSel53Shift))
}

// RegisterSel27Type Crossbar A Select Register 27
type RegisterSel27Type uint16

func (r *RegisterSel27Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel27Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel27Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel27Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel27Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel27FieldSel54Shift = 0
	RegisterSel27FieldSel54Mask  = 0x7f
)

// GetSel54 Input (XBARA_INn) to be muxed to XBARA_OUT54 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel27Type) GetSel54() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel27FieldSel54Mask) >> RegisterSel27FieldSel54Shift)
}

// SetSel54 Input (XBARA_INn) to be muxed to XBARA_OUT54 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel27Type) SetSel54(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel27FieldSel54Mask)|(uint16(value)<<RegisterSel27FieldSel54Shift))
}

const (
	RegisterSel27FieldSel55Shift = 8
	RegisterSel27FieldSel55Mask  = 0x7f00
)

// GetSel55 Input (XBARA_INn) to be muxed to XBARA_OUT55 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel27Type) GetSel55() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel27FieldSel55Mask) >> RegisterSel27FieldSel55Shift)
}

// SetSel55 Input (XBARA_INn) to be muxed to XBARA_OUT55 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel27Type) SetSel55(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel27FieldSel55Mask)|(uint16(value)<<RegisterSel27FieldSel55Shift))
}

// RegisterSel28Type Crossbar A Select Register 28
type RegisterSel28Type uint16

func (r *RegisterSel28Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel28Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel28Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel28Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel28Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel28FieldSel56Shift = 0
	RegisterSel28FieldSel56Mask  = 0x7f
)

// GetSel56 Input (XBARA_INn) to be muxed to XBARA_OUT56 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel28Type) GetSel56() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel28FieldSel56Mask) >> RegisterSel28FieldSel56Shift)
}

// SetSel56 Input (XBARA_INn) to be muxed to XBARA_OUT56 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel28Type) SetSel56(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel28FieldSel56Mask)|(uint16(value)<<RegisterSel28FieldSel56Shift))
}

const (
	RegisterSel28FieldSel57Shift = 8
	RegisterSel28FieldSel57Mask  = 0x7f00
)

// GetSel57 Input (XBARA_INn) to be muxed to XBARA_OUT57 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel28Type) GetSel57() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel28FieldSel57Mask) >> RegisterSel28FieldSel57Shift)
}

// SetSel57 Input (XBARA_INn) to be muxed to XBARA_OUT57 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel28Type) SetSel57(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel28FieldSel57Mask)|(uint16(value)<<RegisterSel28FieldSel57Shift))
}

// RegisterSel29Type Crossbar A Select Register 29
type RegisterSel29Type uint16

func (r *RegisterSel29Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel29Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel29Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel29Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel29Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel29FieldSel58Shift = 0
	RegisterSel29FieldSel58Mask  = 0x7f
)

// GetSel58 Input (XBARA_INn) to be muxed to XBARA_OUT58 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel29Type) GetSel58() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel29FieldSel58Mask) >> RegisterSel29FieldSel58Shift)
}

// SetSel58 Input (XBARA_INn) to be muxed to XBARA_OUT58 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel29Type) SetSel58(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel29FieldSel58Mask)|(uint16(value)<<RegisterSel29FieldSel58Shift))
}

const (
	RegisterSel29FieldSel59Shift = 8
	RegisterSel29FieldSel59Mask  = 0x7f00
)

// GetSel59 Input (XBARA_INn) to be muxed to XBARA_OUT59 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel29Type) GetSel59() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel29FieldSel59Mask) >> RegisterSel29FieldSel59Shift)
}

// SetSel59 Input (XBARA_INn) to be muxed to XBARA_OUT59 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel29Type) SetSel59(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel29FieldSel59Mask)|(uint16(value)<<RegisterSel29FieldSel59Shift))
}

// RegisterSel30Type Crossbar A Select Register 30
type RegisterSel30Type uint16

func (r *RegisterSel30Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel30Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel30Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel30Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel30Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel30FieldSel60Shift = 0
	RegisterSel30FieldSel60Mask  = 0x7f
)

// GetSel60 Input (XBARA_INn) to be muxed to XBARA_OUT60 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel30Type) GetSel60() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel30FieldSel60Mask) >> RegisterSel30FieldSel60Shift)
}

// SetSel60 Input (XBARA_INn) to be muxed to XBARA_OUT60 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel30Type) SetSel60(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel30FieldSel60Mask)|(uint16(value)<<RegisterSel30FieldSel60Shift))
}

const (
	RegisterSel30FieldSel61Shift = 8
	RegisterSel30FieldSel61Mask  = 0x7f00
)

// GetSel61 Input (XBARA_INn) to be muxed to XBARA_OUT61 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel30Type) GetSel61() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel30FieldSel61Mask) >> RegisterSel30FieldSel61Shift)
}

// SetSel61 Input (XBARA_INn) to be muxed to XBARA_OUT61 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel30Type) SetSel61(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel30FieldSel61Mask)|(uint16(value)<<RegisterSel30FieldSel61Shift))
}

// RegisterSel31Type Crossbar A Select Register 31
type RegisterSel31Type uint16

func (r *RegisterSel31Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel31Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel31Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel31Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel31Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel31FieldSel62Shift = 0
	RegisterSel31FieldSel62Mask  = 0x7f
)

// GetSel62 Input (XBARA_INn) to be muxed to XBARA_OUT62 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel31Type) GetSel62() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel31FieldSel62Mask) >> RegisterSel31FieldSel62Shift)
}

// SetSel62 Input (XBARA_INn) to be muxed to XBARA_OUT62 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel31Type) SetSel62(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel31FieldSel62Mask)|(uint16(value)<<RegisterSel31FieldSel62Shift))
}

const (
	RegisterSel31FieldSel63Shift = 8
	RegisterSel31FieldSel63Mask  = 0x7f00
)

// GetSel63 Input (XBARA_INn) to be muxed to XBARA_OUT63 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel31Type) GetSel63() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel31FieldSel63Mask) >> RegisterSel31FieldSel63Shift)
}

// SetSel63 Input (XBARA_INn) to be muxed to XBARA_OUT63 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel31Type) SetSel63(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel31FieldSel63Mask)|(uint16(value)<<RegisterSel31FieldSel63Shift))
}

// RegisterSel32Type Crossbar A Select Register 32
type RegisterSel32Type uint16

func (r *RegisterSel32Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel32Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel32Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel32Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel32Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel32FieldSel64Shift = 0
	RegisterSel32FieldSel64Mask  = 0x7f
)

// GetSel64 Input (XBARA_INn) to be muxed to XBARA_OUT64 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel32Type) GetSel64() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel32FieldSel64Mask) >> RegisterSel32FieldSel64Shift)
}

// SetSel64 Input (XBARA_INn) to be muxed to XBARA_OUT64 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel32Type) SetSel64(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel32FieldSel64Mask)|(uint16(value)<<RegisterSel32FieldSel64Shift))
}

const (
	RegisterSel32FieldSel65Shift = 8
	RegisterSel32FieldSel65Mask  = 0x7f00
)

// GetSel65 Input (XBARA_INn) to be muxed to XBARA_OUT65 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel32Type) GetSel65() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel32FieldSel65Mask) >> RegisterSel32FieldSel65Shift)
}

// SetSel65 Input (XBARA_INn) to be muxed to XBARA_OUT65 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel32Type) SetSel65(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel32FieldSel65Mask)|(uint16(value)<<RegisterSel32FieldSel65Shift))
}

// RegisterSel33Type Crossbar A Select Register 33
type RegisterSel33Type uint16

func (r *RegisterSel33Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel33Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel33Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel33Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel33Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel33FieldSel66Shift = 0
	RegisterSel33FieldSel66Mask  = 0x7f
)

// GetSel66 Input (XBARA_INn) to be muxed to XBARA_OUT66 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel33Type) GetSel66() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel33FieldSel66Mask) >> RegisterSel33FieldSel66Shift)
}

// SetSel66 Input (XBARA_INn) to be muxed to XBARA_OUT66 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel33Type) SetSel66(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel33FieldSel66Mask)|(uint16(value)<<RegisterSel33FieldSel66Shift))
}

const (
	RegisterSel33FieldSel67Shift = 8
	RegisterSel33FieldSel67Mask  = 0x7f00
)

// GetSel67 Input (XBARA_INn) to be muxed to XBARA_OUT67 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel33Type) GetSel67() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel33FieldSel67Mask) >> RegisterSel33FieldSel67Shift)
}

// SetSel67 Input (XBARA_INn) to be muxed to XBARA_OUT67 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel33Type) SetSel67(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel33FieldSel67Mask)|(uint16(value)<<RegisterSel33FieldSel67Shift))
}

// RegisterSel34Type Crossbar A Select Register 34
type RegisterSel34Type uint16

func (r *RegisterSel34Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel34Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel34Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel34Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel34Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel34FieldSel68Shift = 0
	RegisterSel34FieldSel68Mask  = 0x7f
)

// GetSel68 Input (XBARA_INn) to be muxed to XBARA_OUT68 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel34Type) GetSel68() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel34FieldSel68Mask) >> RegisterSel34FieldSel68Shift)
}

// SetSel68 Input (XBARA_INn) to be muxed to XBARA_OUT68 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel34Type) SetSel68(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel34FieldSel68Mask)|(uint16(value)<<RegisterSel34FieldSel68Shift))
}

const (
	RegisterSel34FieldSel69Shift = 8
	RegisterSel34FieldSel69Mask  = 0x7f00
)

// GetSel69 Input (XBARA_INn) to be muxed to XBARA_OUT69 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel34Type) GetSel69() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel34FieldSel69Mask) >> RegisterSel34FieldSel69Shift)
}

// SetSel69 Input (XBARA_INn) to be muxed to XBARA_OUT69 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel34Type) SetSel69(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel34FieldSel69Mask)|(uint16(value)<<RegisterSel34FieldSel69Shift))
}

// RegisterSel35Type Crossbar A Select Register 35
type RegisterSel35Type uint16

func (r *RegisterSel35Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel35Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel35Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel35Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel35Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel35FieldSel70Shift = 0
	RegisterSel35FieldSel70Mask  = 0x7f
)

// GetSel70 Input (XBARA_INn) to be muxed to XBARA_OUT70 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel35Type) GetSel70() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel35FieldSel70Mask) >> RegisterSel35FieldSel70Shift)
}

// SetSel70 Input (XBARA_INn) to be muxed to XBARA_OUT70 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel35Type) SetSel70(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel35FieldSel70Mask)|(uint16(value)<<RegisterSel35FieldSel70Shift))
}

const (
	RegisterSel35FieldSel71Shift = 8
	RegisterSel35FieldSel71Mask  = 0x7f00
)

// GetSel71 Input (XBARA_INn) to be muxed to XBARA_OUT71 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel35Type) GetSel71() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel35FieldSel71Mask) >> RegisterSel35FieldSel71Shift)
}

// SetSel71 Input (XBARA_INn) to be muxed to XBARA_OUT71 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel35Type) SetSel71(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel35FieldSel71Mask)|(uint16(value)<<RegisterSel35FieldSel71Shift))
}

// RegisterSel36Type Crossbar A Select Register 36
type RegisterSel36Type uint16

func (r *RegisterSel36Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel36Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel36Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel36Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel36Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel36FieldSel72Shift = 0
	RegisterSel36FieldSel72Mask  = 0x7f
)

// GetSel72 Input (XBARA_INn) to be muxed to XBARA_OUT72 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel36Type) GetSel72() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel36FieldSel72Mask) >> RegisterSel36FieldSel72Shift)
}

// SetSel72 Input (XBARA_INn) to be muxed to XBARA_OUT72 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel36Type) SetSel72(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel36FieldSel72Mask)|(uint16(value)<<RegisterSel36FieldSel72Shift))
}

const (
	RegisterSel36FieldSel73Shift = 8
	RegisterSel36FieldSel73Mask  = 0x7f00
)

// GetSel73 Input (XBARA_INn) to be muxed to XBARA_OUT73 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel36Type) GetSel73() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel36FieldSel73Mask) >> RegisterSel36FieldSel73Shift)
}

// SetSel73 Input (XBARA_INn) to be muxed to XBARA_OUT73 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel36Type) SetSel73(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel36FieldSel73Mask)|(uint16(value)<<RegisterSel36FieldSel73Shift))
}

// RegisterSel37Type Crossbar A Select Register 37
type RegisterSel37Type uint16

func (r *RegisterSel37Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel37Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel37Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel37Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel37Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel37FieldSel74Shift = 0
	RegisterSel37FieldSel74Mask  = 0x7f
)

// GetSel74 Input (XBARA_INn) to be muxed to XBARA_OUT74 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel37Type) GetSel74() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel37FieldSel74Mask) >> RegisterSel37FieldSel74Shift)
}

// SetSel74 Input (XBARA_INn) to be muxed to XBARA_OUT74 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel37Type) SetSel74(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel37FieldSel74Mask)|(uint16(value)<<RegisterSel37FieldSel74Shift))
}

const (
	RegisterSel37FieldSel75Shift = 8
	RegisterSel37FieldSel75Mask  = 0x7f00
)

// GetSel75 Input (XBARA_INn) to be muxed to XBARA_OUT75 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel37Type) GetSel75() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel37FieldSel75Mask) >> RegisterSel37FieldSel75Shift)
}

// SetSel75 Input (XBARA_INn) to be muxed to XBARA_OUT75 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel37Type) SetSel75(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel37FieldSel75Mask)|(uint16(value)<<RegisterSel37FieldSel75Shift))
}

// RegisterSel38Type Crossbar A Select Register 38
type RegisterSel38Type uint16

func (r *RegisterSel38Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel38Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel38Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel38Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel38Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel38FieldSel76Shift = 0
	RegisterSel38FieldSel76Mask  = 0x7f
)

// GetSel76 Input (XBARA_INn) to be muxed to XBARA_OUT76 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel38Type) GetSel76() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel38FieldSel76Mask) >> RegisterSel38FieldSel76Shift)
}

// SetSel76 Input (XBARA_INn) to be muxed to XBARA_OUT76 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel38Type) SetSel76(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel38FieldSel76Mask)|(uint16(value)<<RegisterSel38FieldSel76Shift))
}

const (
	RegisterSel38FieldSel77Shift = 8
	RegisterSel38FieldSel77Mask  = 0x7f00
)

// GetSel77 Input (XBARA_INn) to be muxed to XBARA_OUT77 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel38Type) GetSel77() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel38FieldSel77Mask) >> RegisterSel38FieldSel77Shift)
}

// SetSel77 Input (XBARA_INn) to be muxed to XBARA_OUT77 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel38Type) SetSel77(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel38FieldSel77Mask)|(uint16(value)<<RegisterSel38FieldSel77Shift))
}

// RegisterSel39Type Crossbar A Select Register 39
type RegisterSel39Type uint16

func (r *RegisterSel39Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel39Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel39Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel39Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel39Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel39FieldSel78Shift = 0
	RegisterSel39FieldSel78Mask  = 0x7f
)

// GetSel78 Input (XBARA_INn) to be muxed to XBARA_OUT78 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel39Type) GetSel78() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel39FieldSel78Mask) >> RegisterSel39FieldSel78Shift)
}

// SetSel78 Input (XBARA_INn) to be muxed to XBARA_OUT78 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel39Type) SetSel78(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel39FieldSel78Mask)|(uint16(value)<<RegisterSel39FieldSel78Shift))
}

const (
	RegisterSel39FieldSel79Shift = 8
	RegisterSel39FieldSel79Mask  = 0x7f00
)

// GetSel79 Input (XBARA_INn) to be muxed to XBARA_OUT79 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel39Type) GetSel79() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel39FieldSel79Mask) >> RegisterSel39FieldSel79Shift)
}

// SetSel79 Input (XBARA_INn) to be muxed to XBARA_OUT79 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel39Type) SetSel79(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel39FieldSel79Mask)|(uint16(value)<<RegisterSel39FieldSel79Shift))
}

// RegisterSel40Type Crossbar A Select Register 40
type RegisterSel40Type uint16

func (r *RegisterSel40Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel40Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel40Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel40Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel40Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel40FieldSel80Shift = 0
	RegisterSel40FieldSel80Mask  = 0x7f
)

// GetSel80 Input (XBARA_INn) to be muxed to XBARA_OUT80 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel40Type) GetSel80() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel40FieldSel80Mask) >> RegisterSel40FieldSel80Shift)
}

// SetSel80 Input (XBARA_INn) to be muxed to XBARA_OUT80 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel40Type) SetSel80(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel40FieldSel80Mask)|(uint16(value)<<RegisterSel40FieldSel80Shift))
}

const (
	RegisterSel40FieldSel81Shift = 8
	RegisterSel40FieldSel81Mask  = 0x7f00
)

// GetSel81 Input (XBARA_INn) to be muxed to XBARA_OUT81 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel40Type) GetSel81() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel40FieldSel81Mask) >> RegisterSel40FieldSel81Shift)
}

// SetSel81 Input (XBARA_INn) to be muxed to XBARA_OUT81 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel40Type) SetSel81(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel40FieldSel81Mask)|(uint16(value)<<RegisterSel40FieldSel81Shift))
}

// RegisterSel41Type Crossbar A Select Register 41
type RegisterSel41Type uint16

func (r *RegisterSel41Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel41Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel41Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel41Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel41Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel41FieldSel82Shift = 0
	RegisterSel41FieldSel82Mask  = 0x7f
)

// GetSel82 Input (XBARA_INn) to be muxed to XBARA_OUT82 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel41Type) GetSel82() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel41FieldSel82Mask) >> RegisterSel41FieldSel82Shift)
}

// SetSel82 Input (XBARA_INn) to be muxed to XBARA_OUT82 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel41Type) SetSel82(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel41FieldSel82Mask)|(uint16(value)<<RegisterSel41FieldSel82Shift))
}

const (
	RegisterSel41FieldSel83Shift = 8
	RegisterSel41FieldSel83Mask  = 0x7f00
)

// GetSel83 Input (XBARA_INn) to be muxed to XBARA_OUT83 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel41Type) GetSel83() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel41FieldSel83Mask) >> RegisterSel41FieldSel83Shift)
}

// SetSel83 Input (XBARA_INn) to be muxed to XBARA_OUT83 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel41Type) SetSel83(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel41FieldSel83Mask)|(uint16(value)<<RegisterSel41FieldSel83Shift))
}

// RegisterSel42Type Crossbar A Select Register 42
type RegisterSel42Type uint16

func (r *RegisterSel42Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel42Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel42Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel42Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel42Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel42FieldSel84Shift = 0
	RegisterSel42FieldSel84Mask  = 0x7f
)

// GetSel84 Input (XBARA_INn) to be muxed to XBARA_OUT84 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel42Type) GetSel84() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel42FieldSel84Mask) >> RegisterSel42FieldSel84Shift)
}

// SetSel84 Input (XBARA_INn) to be muxed to XBARA_OUT84 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel42Type) SetSel84(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel42FieldSel84Mask)|(uint16(value)<<RegisterSel42FieldSel84Shift))
}

const (
	RegisterSel42FieldSel85Shift = 8
	RegisterSel42FieldSel85Mask  = 0x7f00
)

// GetSel85 Input (XBARA_INn) to be muxed to XBARA_OUT85 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel42Type) GetSel85() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel42FieldSel85Mask) >> RegisterSel42FieldSel85Shift)
}

// SetSel85 Input (XBARA_INn) to be muxed to XBARA_OUT85 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel42Type) SetSel85(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel42FieldSel85Mask)|(uint16(value)<<RegisterSel42FieldSel85Shift))
}

// RegisterSel43Type Crossbar A Select Register 43
type RegisterSel43Type uint16

func (r *RegisterSel43Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel43Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel43Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel43Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel43Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel43FieldSel86Shift = 0
	RegisterSel43FieldSel86Mask  = 0x7f
)

// GetSel86 Input (XBARA_INn) to be muxed to XBARA_OUT86 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel43Type) GetSel86() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel43FieldSel86Mask) >> RegisterSel43FieldSel86Shift)
}

// SetSel86 Input (XBARA_INn) to be muxed to XBARA_OUT86 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel43Type) SetSel86(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel43FieldSel86Mask)|(uint16(value)<<RegisterSel43FieldSel86Shift))
}

const (
	RegisterSel43FieldSel87Shift = 8
	RegisterSel43FieldSel87Mask  = 0x7f00
)

// GetSel87 Input (XBARA_INn) to be muxed to XBARA_OUT87 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel43Type) GetSel87() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel43FieldSel87Mask) >> RegisterSel43FieldSel87Shift)
}

// SetSel87 Input (XBARA_INn) to be muxed to XBARA_OUT87 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel43Type) SetSel87(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel43FieldSel87Mask)|(uint16(value)<<RegisterSel43FieldSel87Shift))
}

// RegisterSel44Type Crossbar A Select Register 44
type RegisterSel44Type uint16

func (r *RegisterSel44Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel44Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel44Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel44Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel44Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel44FieldSel88Shift = 0
	RegisterSel44FieldSel88Mask  = 0x7f
)

// GetSel88 Input (XBARA_INn) to be muxed to XBARA_OUT88 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel44Type) GetSel88() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel44FieldSel88Mask) >> RegisterSel44FieldSel88Shift)
}

// SetSel88 Input (XBARA_INn) to be muxed to XBARA_OUT88 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel44Type) SetSel88(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel44FieldSel88Mask)|(uint16(value)<<RegisterSel44FieldSel88Shift))
}

const (
	RegisterSel44FieldSel89Shift = 8
	RegisterSel44FieldSel89Mask  = 0x7f00
)

// GetSel89 Input (XBARA_INn) to be muxed to XBARA_OUT89 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel44Type) GetSel89() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel44FieldSel89Mask) >> RegisterSel44FieldSel89Shift)
}

// SetSel89 Input (XBARA_INn) to be muxed to XBARA_OUT89 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel44Type) SetSel89(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel44FieldSel89Mask)|(uint16(value)<<RegisterSel44FieldSel89Shift))
}

// RegisterSel45Type Crossbar A Select Register 45
type RegisterSel45Type uint16

func (r *RegisterSel45Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel45Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel45Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel45Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel45Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel45FieldSel90Shift = 0
	RegisterSel45FieldSel90Mask  = 0x7f
)

// GetSel90 Input (XBARA_INn) to be muxed to XBARA_OUT90 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel45Type) GetSel90() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel45FieldSel90Mask) >> RegisterSel45FieldSel90Shift)
}

// SetSel90 Input (XBARA_INn) to be muxed to XBARA_OUT90 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel45Type) SetSel90(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel45FieldSel90Mask)|(uint16(value)<<RegisterSel45FieldSel90Shift))
}

const (
	RegisterSel45FieldSel91Shift = 8
	RegisterSel45FieldSel91Mask  = 0x7f00
)

// GetSel91 Input (XBARA_INn) to be muxed to XBARA_OUT91 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel45Type) GetSel91() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel45FieldSel91Mask) >> RegisterSel45FieldSel91Shift)
}

// SetSel91 Input (XBARA_INn) to be muxed to XBARA_OUT91 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel45Type) SetSel91(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel45FieldSel91Mask)|(uint16(value)<<RegisterSel45FieldSel91Shift))
}

// RegisterSel46Type Crossbar A Select Register 46
type RegisterSel46Type uint16

func (r *RegisterSel46Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel46Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel46Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel46Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel46Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel46FieldSel92Shift = 0
	RegisterSel46FieldSel92Mask  = 0x7f
)

// GetSel92 Input (XBARA_INn) to be muxed to XBARA_OUT92 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel46Type) GetSel92() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel46FieldSel92Mask) >> RegisterSel46FieldSel92Shift)
}

// SetSel92 Input (XBARA_INn) to be muxed to XBARA_OUT92 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel46Type) SetSel92(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel46FieldSel92Mask)|(uint16(value)<<RegisterSel46FieldSel92Shift))
}

const (
	RegisterSel46FieldSel93Shift = 8
	RegisterSel46FieldSel93Mask  = 0x7f00
)

// GetSel93 Input (XBARA_INn) to be muxed to XBARA_OUT93 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel46Type) GetSel93() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel46FieldSel93Mask) >> RegisterSel46FieldSel93Shift)
}

// SetSel93 Input (XBARA_INn) to be muxed to XBARA_OUT93 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel46Type) SetSel93(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel46FieldSel93Mask)|(uint16(value)<<RegisterSel46FieldSel93Shift))
}

// RegisterSel47Type Crossbar A Select Register 47
type RegisterSel47Type uint16

func (r *RegisterSel47Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel47Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel47Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel47Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel47Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel47FieldSel94Shift = 0
	RegisterSel47FieldSel94Mask  = 0x7f
)

// GetSel94 Input (XBARA_INn) to be muxed to XBARA_OUT94 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel47Type) GetSel94() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel47FieldSel94Mask) >> RegisterSel47FieldSel94Shift)
}

// SetSel94 Input (XBARA_INn) to be muxed to XBARA_OUT94 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel47Type) SetSel94(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel47FieldSel94Mask)|(uint16(value)<<RegisterSel47FieldSel94Shift))
}

const (
	RegisterSel47FieldSel95Shift = 8
	RegisterSel47FieldSel95Mask  = 0x7f00
)

// GetSel95 Input (XBARA_INn) to be muxed to XBARA_OUT95 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel47Type) GetSel95() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel47FieldSel95Mask) >> RegisterSel47FieldSel95Shift)
}

// SetSel95 Input (XBARA_INn) to be muxed to XBARA_OUT95 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel47Type) SetSel95(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel47FieldSel95Mask)|(uint16(value)<<RegisterSel47FieldSel95Shift))
}

// RegisterSel48Type Crossbar A Select Register 48
type RegisterSel48Type uint16

func (r *RegisterSel48Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel48Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel48Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel48Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel48Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel48FieldSel96Shift = 0
	RegisterSel48FieldSel96Mask  = 0x7f
)

// GetSel96 Input (XBARA_INn) to be muxed to XBARA_OUT96 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel48Type) GetSel96() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel48FieldSel96Mask) >> RegisterSel48FieldSel96Shift)
}

// SetSel96 Input (XBARA_INn) to be muxed to XBARA_OUT96 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel48Type) SetSel96(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel48FieldSel96Mask)|(uint16(value)<<RegisterSel48FieldSel96Shift))
}

const (
	RegisterSel48FieldSel97Shift = 8
	RegisterSel48FieldSel97Mask  = 0x7f00
)

// GetSel97 Input (XBARA_INn) to be muxed to XBARA_OUT97 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel48Type) GetSel97() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel48FieldSel97Mask) >> RegisterSel48FieldSel97Shift)
}

// SetSel97 Input (XBARA_INn) to be muxed to XBARA_OUT97 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel48Type) SetSel97(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel48FieldSel97Mask)|(uint16(value)<<RegisterSel48FieldSel97Shift))
}

// RegisterSel49Type Crossbar A Select Register 49
type RegisterSel49Type uint16

func (r *RegisterSel49Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel49Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel49Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel49Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel49Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel49FieldSel98Shift = 0
	RegisterSel49FieldSel98Mask  = 0x7f
)

// GetSel98 Input (XBARA_INn) to be muxed to XBARA_OUT98 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel49Type) GetSel98() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel49FieldSel98Mask) >> RegisterSel49FieldSel98Shift)
}

// SetSel98 Input (XBARA_INn) to be muxed to XBARA_OUT98 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel49Type) SetSel98(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel49FieldSel98Mask)|(uint16(value)<<RegisterSel49FieldSel98Shift))
}

const (
	RegisterSel49FieldSel99Shift = 8
	RegisterSel49FieldSel99Mask  = 0x7f00
)

// GetSel99 Input (XBARA_INn) to be muxed to XBARA_OUT99 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel49Type) GetSel99() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel49FieldSel99Mask) >> RegisterSel49FieldSel99Shift)
}

// SetSel99 Input (XBARA_INn) to be muxed to XBARA_OUT99 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel49Type) SetSel99(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel49FieldSel99Mask)|(uint16(value)<<RegisterSel49FieldSel99Shift))
}

// RegisterSel50Type Crossbar A Select Register 50
type RegisterSel50Type uint16

func (r *RegisterSel50Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel50Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel50Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel50Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel50Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel50FieldSel100Shift = 0
	RegisterSel50FieldSel100Mask  = 0x7f
)

// GetSel100 Input (XBARA_INn) to be muxed to XBARA_OUT100 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel50Type) GetSel100() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel50FieldSel100Mask) >> RegisterSel50FieldSel100Shift)
}

// SetSel100 Input (XBARA_INn) to be muxed to XBARA_OUT100 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel50Type) SetSel100(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel50FieldSel100Mask)|(uint16(value)<<RegisterSel50FieldSel100Shift))
}

const (
	RegisterSel50FieldSel101Shift = 8
	RegisterSel50FieldSel101Mask  = 0x7f00
)

// GetSel101 Input (XBARA_INn) to be muxed to XBARA_OUT101 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel50Type) GetSel101() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel50FieldSel101Mask) >> RegisterSel50FieldSel101Shift)
}

// SetSel101 Input (XBARA_INn) to be muxed to XBARA_OUT101 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel50Type) SetSel101(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel50FieldSel101Mask)|(uint16(value)<<RegisterSel50FieldSel101Shift))
}

// RegisterSel51Type Crossbar A Select Register 51
type RegisterSel51Type uint16

func (r *RegisterSel51Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel51Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel51Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel51Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel51Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel51FieldSel102Shift = 0
	RegisterSel51FieldSel102Mask  = 0x7f
)

// GetSel102 Input (XBARA_INn) to be muxed to XBARA_OUT102 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel51Type) GetSel102() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel51FieldSel102Mask) >> RegisterSel51FieldSel102Shift)
}

// SetSel102 Input (XBARA_INn) to be muxed to XBARA_OUT102 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel51Type) SetSel102(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel51FieldSel102Mask)|(uint16(value)<<RegisterSel51FieldSel102Shift))
}

const (
	RegisterSel51FieldSel103Shift = 8
	RegisterSel51FieldSel103Mask  = 0x7f00
)

// GetSel103 Input (XBARA_INn) to be muxed to XBARA_OUT103 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel51Type) GetSel103() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel51FieldSel103Mask) >> RegisterSel51FieldSel103Shift)
}

// SetSel103 Input (XBARA_INn) to be muxed to XBARA_OUT103 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel51Type) SetSel103(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel51FieldSel103Mask)|(uint16(value)<<RegisterSel51FieldSel103Shift))
}

// RegisterSel52Type Crossbar A Select Register 52
type RegisterSel52Type uint16

func (r *RegisterSel52Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel52Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel52Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel52Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel52Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel52FieldSel104Shift = 0
	RegisterSel52FieldSel104Mask  = 0x7f
)

// GetSel104 Input (XBARA_INn) to be muxed to XBARA_OUT104 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel52Type) GetSel104() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel52FieldSel104Mask) >> RegisterSel52FieldSel104Shift)
}

// SetSel104 Input (XBARA_INn) to be muxed to XBARA_OUT104 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel52Type) SetSel104(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel52FieldSel104Mask)|(uint16(value)<<RegisterSel52FieldSel104Shift))
}

const (
	RegisterSel52FieldSel105Shift = 8
	RegisterSel52FieldSel105Mask  = 0x7f00
)

// GetSel105 Input (XBARA_INn) to be muxed to XBARA_OUT105 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel52Type) GetSel105() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel52FieldSel105Mask) >> RegisterSel52FieldSel105Shift)
}

// SetSel105 Input (XBARA_INn) to be muxed to XBARA_OUT105 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel52Type) SetSel105(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel52FieldSel105Mask)|(uint16(value)<<RegisterSel52FieldSel105Shift))
}

// RegisterSel53Type Crossbar A Select Register 53
type RegisterSel53Type uint16

func (r *RegisterSel53Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel53Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel53Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel53Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel53Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel53FieldSel106Shift = 0
	RegisterSel53FieldSel106Mask  = 0x7f
)

// GetSel106 Input (XBARA_INn) to be muxed to XBARA_OUT106 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel53Type) GetSel106() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel53FieldSel106Mask) >> RegisterSel53FieldSel106Shift)
}

// SetSel106 Input (XBARA_INn) to be muxed to XBARA_OUT106 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel53Type) SetSel106(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel53FieldSel106Mask)|(uint16(value)<<RegisterSel53FieldSel106Shift))
}

const (
	RegisterSel53FieldSel107Shift = 8
	RegisterSel53FieldSel107Mask  = 0x7f00
)

// GetSel107 Input (XBARA_INn) to be muxed to XBARA_OUT107 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel53Type) GetSel107() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel53FieldSel107Mask) >> RegisterSel53FieldSel107Shift)
}

// SetSel107 Input (XBARA_INn) to be muxed to XBARA_OUT107 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel53Type) SetSel107(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel53FieldSel107Mask)|(uint16(value)<<RegisterSel53FieldSel107Shift))
}

// RegisterSel54Type Crossbar A Select Register 54
type RegisterSel54Type uint16

func (r *RegisterSel54Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel54Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel54Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel54Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel54Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel54FieldSel108Shift = 0
	RegisterSel54FieldSel108Mask  = 0x7f
)

// GetSel108 Input (XBARA_INn) to be muxed to XBARA_OUT108 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel54Type) GetSel108() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel54FieldSel108Mask) >> RegisterSel54FieldSel108Shift)
}

// SetSel108 Input (XBARA_INn) to be muxed to XBARA_OUT108 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel54Type) SetSel108(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel54FieldSel108Mask)|(uint16(value)<<RegisterSel54FieldSel108Shift))
}

const (
	RegisterSel54FieldSel109Shift = 8
	RegisterSel54FieldSel109Mask  = 0x7f00
)

// GetSel109 Input (XBARA_INn) to be muxed to XBARA_OUT109 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel54Type) GetSel109() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel54FieldSel109Mask) >> RegisterSel54FieldSel109Shift)
}

// SetSel109 Input (XBARA_INn) to be muxed to XBARA_OUT109 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel54Type) SetSel109(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel54FieldSel109Mask)|(uint16(value)<<RegisterSel54FieldSel109Shift))
}

// RegisterSel55Type Crossbar A Select Register 55
type RegisterSel55Type uint16

func (r *RegisterSel55Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel55Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel55Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel55Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel55Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel55FieldSel110Shift = 0
	RegisterSel55FieldSel110Mask  = 0x7f
)

// GetSel110 Input (XBARA_INn) to be muxed to XBARA_OUT110 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel55Type) GetSel110() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel55FieldSel110Mask) >> RegisterSel55FieldSel110Shift)
}

// SetSel110 Input (XBARA_INn) to be muxed to XBARA_OUT110 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel55Type) SetSel110(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel55FieldSel110Mask)|(uint16(value)<<RegisterSel55FieldSel110Shift))
}

const (
	RegisterSel55FieldSel111Shift = 8
	RegisterSel55FieldSel111Mask  = 0x7f00
)

// GetSel111 Input (XBARA_INn) to be muxed to XBARA_OUT111 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel55Type) GetSel111() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel55FieldSel111Mask) >> RegisterSel55FieldSel111Shift)
}

// SetSel111 Input (XBARA_INn) to be muxed to XBARA_OUT111 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel55Type) SetSel111(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel55FieldSel111Mask)|(uint16(value)<<RegisterSel55FieldSel111Shift))
}

// RegisterSel56Type Crossbar A Select Register 56
type RegisterSel56Type uint16

func (r *RegisterSel56Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel56Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel56Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel56Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel56Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel56FieldSel112Shift = 0
	RegisterSel56FieldSel112Mask  = 0x7f
)

// GetSel112 Input (XBARA_INn) to be muxed to XBARA_OUT112 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel56Type) GetSel112() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel56FieldSel112Mask) >> RegisterSel56FieldSel112Shift)
}

// SetSel112 Input (XBARA_INn) to be muxed to XBARA_OUT112 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel56Type) SetSel112(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel56FieldSel112Mask)|(uint16(value)<<RegisterSel56FieldSel112Shift))
}

const (
	RegisterSel56FieldSel113Shift = 8
	RegisterSel56FieldSel113Mask  = 0x7f00
)

// GetSel113 Input (XBARA_INn) to be muxed to XBARA_OUT113 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel56Type) GetSel113() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel56FieldSel113Mask) >> RegisterSel56FieldSel113Shift)
}

// SetSel113 Input (XBARA_INn) to be muxed to XBARA_OUT113 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel56Type) SetSel113(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel56FieldSel113Mask)|(uint16(value)<<RegisterSel56FieldSel113Shift))
}

// RegisterSel57Type Crossbar A Select Register 57
type RegisterSel57Type uint16

func (r *RegisterSel57Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel57Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel57Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel57Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel57Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel57FieldSel114Shift = 0
	RegisterSel57FieldSel114Mask  = 0x7f
)

// GetSel114 Input (XBARA_INn) to be muxed to XBARA_OUT114 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel57Type) GetSel114() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel57FieldSel114Mask) >> RegisterSel57FieldSel114Shift)
}

// SetSel114 Input (XBARA_INn) to be muxed to XBARA_OUT114 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel57Type) SetSel114(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel57FieldSel114Mask)|(uint16(value)<<RegisterSel57FieldSel114Shift))
}

const (
	RegisterSel57FieldSel115Shift = 8
	RegisterSel57FieldSel115Mask  = 0x7f00
)

// GetSel115 Input (XBARA_INn) to be muxed to XBARA_OUT115 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel57Type) GetSel115() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel57FieldSel115Mask) >> RegisterSel57FieldSel115Shift)
}

// SetSel115 Input (XBARA_INn) to be muxed to XBARA_OUT115 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel57Type) SetSel115(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel57FieldSel115Mask)|(uint16(value)<<RegisterSel57FieldSel115Shift))
}

// RegisterSel58Type Crossbar A Select Register 58
type RegisterSel58Type uint16

func (r *RegisterSel58Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel58Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel58Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel58Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel58Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel58FieldSel116Shift = 0
	RegisterSel58FieldSel116Mask  = 0x7f
)

// GetSel116 Input (XBARA_INn) to be muxed to XBARA_OUT116 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel58Type) GetSel116() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel58FieldSel116Mask) >> RegisterSel58FieldSel116Shift)
}

// SetSel116 Input (XBARA_INn) to be muxed to XBARA_OUT116 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel58Type) SetSel116(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel58FieldSel116Mask)|(uint16(value)<<RegisterSel58FieldSel116Shift))
}

const (
	RegisterSel58FieldSel117Shift = 8
	RegisterSel58FieldSel117Mask  = 0x7f00
)

// GetSel117 Input (XBARA_INn) to be muxed to XBARA_OUT117 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel58Type) GetSel117() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel58FieldSel117Mask) >> RegisterSel58FieldSel117Shift)
}

// SetSel117 Input (XBARA_INn) to be muxed to XBARA_OUT117 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel58Type) SetSel117(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel58FieldSel117Mask)|(uint16(value)<<RegisterSel58FieldSel117Shift))
}

// RegisterSel59Type Crossbar A Select Register 59
type RegisterSel59Type uint16

func (r *RegisterSel59Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel59Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel59Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel59Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel59Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel59FieldSel118Shift = 0
	RegisterSel59FieldSel118Mask  = 0x7f
)

// GetSel118 Input (XBARA_INn) to be muxed to XBARA_OUT118 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel59Type) GetSel118() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel59FieldSel118Mask) >> RegisterSel59FieldSel118Shift)
}

// SetSel118 Input (XBARA_INn) to be muxed to XBARA_OUT118 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel59Type) SetSel118(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel59FieldSel118Mask)|(uint16(value)<<RegisterSel59FieldSel118Shift))
}

const (
	RegisterSel59FieldSel119Shift = 8
	RegisterSel59FieldSel119Mask  = 0x7f00
)

// GetSel119 Input (XBARA_INn) to be muxed to XBARA_OUT119 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel59Type) GetSel119() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel59FieldSel119Mask) >> RegisterSel59FieldSel119Shift)
}

// SetSel119 Input (XBARA_INn) to be muxed to XBARA_OUT119 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel59Type) SetSel119(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel59FieldSel119Mask)|(uint16(value)<<RegisterSel59FieldSel119Shift))
}

// RegisterSel60Type Crossbar A Select Register 60
type RegisterSel60Type uint16

func (r *RegisterSel60Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel60Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel60Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel60Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel60Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel60FieldSel120Shift = 0
	RegisterSel60FieldSel120Mask  = 0x7f
)

// GetSel120 Input (XBARA_INn) to be muxed to XBARA_OUT120 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel60Type) GetSel120() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel60FieldSel120Mask) >> RegisterSel60FieldSel120Shift)
}

// SetSel120 Input (XBARA_INn) to be muxed to XBARA_OUT120 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel60Type) SetSel120(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel60FieldSel120Mask)|(uint16(value)<<RegisterSel60FieldSel120Shift))
}

const (
	RegisterSel60FieldSel121Shift = 8
	RegisterSel60FieldSel121Mask  = 0x7f00
)

// GetSel121 Input (XBARA_INn) to be muxed to XBARA_OUT121 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel60Type) GetSel121() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel60FieldSel121Mask) >> RegisterSel60FieldSel121Shift)
}

// SetSel121 Input (XBARA_INn) to be muxed to XBARA_OUT121 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel60Type) SetSel121(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel60FieldSel121Mask)|(uint16(value)<<RegisterSel60FieldSel121Shift))
}

// RegisterSel61Type Crossbar A Select Register 61
type RegisterSel61Type uint16

func (r *RegisterSel61Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel61Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel61Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel61Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel61Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel61FieldSel122Shift = 0
	RegisterSel61FieldSel122Mask  = 0x7f
)

// GetSel122 Input (XBARA_INn) to be muxed to XBARA_OUT122 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel61Type) GetSel122() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel61FieldSel122Mask) >> RegisterSel61FieldSel122Shift)
}

// SetSel122 Input (XBARA_INn) to be muxed to XBARA_OUT122 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel61Type) SetSel122(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel61FieldSel122Mask)|(uint16(value)<<RegisterSel61FieldSel122Shift))
}

const (
	RegisterSel61FieldSel123Shift = 8
	RegisterSel61FieldSel123Mask  = 0x7f00
)

// GetSel123 Input (XBARA_INn) to be muxed to XBARA_OUT123 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel61Type) GetSel123() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel61FieldSel123Mask) >> RegisterSel61FieldSel123Shift)
}

// SetSel123 Input (XBARA_INn) to be muxed to XBARA_OUT123 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel61Type) SetSel123(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel61FieldSel123Mask)|(uint16(value)<<RegisterSel61FieldSel123Shift))
}

// RegisterSel62Type Crossbar A Select Register 62
type RegisterSel62Type uint16

func (r *RegisterSel62Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel62Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel62Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel62Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel62Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel62FieldSel124Shift = 0
	RegisterSel62FieldSel124Mask  = 0x7f
)

// GetSel124 Input (XBARA_INn) to be muxed to XBARA_OUT124 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel62Type) GetSel124() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel62FieldSel124Mask) >> RegisterSel62FieldSel124Shift)
}

// SetSel124 Input (XBARA_INn) to be muxed to XBARA_OUT124 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel62Type) SetSel124(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel62FieldSel124Mask)|(uint16(value)<<RegisterSel62FieldSel124Shift))
}

const (
	RegisterSel62FieldSel125Shift = 8
	RegisterSel62FieldSel125Mask  = 0x7f00
)

// GetSel125 Input (XBARA_INn) to be muxed to XBARA_OUT125 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel62Type) GetSel125() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel62FieldSel125Mask) >> RegisterSel62FieldSel125Shift)
}

// SetSel125 Input (XBARA_INn) to be muxed to XBARA_OUT125 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel62Type) SetSel125(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel62FieldSel125Mask)|(uint16(value)<<RegisterSel62FieldSel125Shift))
}

// RegisterSel63Type Crossbar A Select Register 63
type RegisterSel63Type uint16

func (r *RegisterSel63Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel63Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel63Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel63Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel63Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel63FieldSel126Shift = 0
	RegisterSel63FieldSel126Mask  = 0x7f
)

// GetSel126 Input (XBARA_INn) to be muxed to XBARA_OUT126 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel63Type) GetSel126() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel63FieldSel126Mask) >> RegisterSel63FieldSel126Shift)
}

// SetSel126 Input (XBARA_INn) to be muxed to XBARA_OUT126 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel63Type) SetSel126(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel63FieldSel126Mask)|(uint16(value)<<RegisterSel63FieldSel126Shift))
}

const (
	RegisterSel63FieldSel127Shift = 8
	RegisterSel63FieldSel127Mask  = 0x7f00
)

// GetSel127 Input (XBARA_INn) to be muxed to XBARA_OUT127 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel63Type) GetSel127() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel63FieldSel127Mask) >> RegisterSel63FieldSel127Shift)
}

// SetSel127 Input (XBARA_INn) to be muxed to XBARA_OUT127 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel63Type) SetSel127(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel63FieldSel127Mask)|(uint16(value)<<RegisterSel63FieldSel127Shift))
}

// RegisterSel64Type Crossbar A Select Register 64
type RegisterSel64Type uint16

func (r *RegisterSel64Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel64Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel64Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel64Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel64Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel64FieldSel128Shift = 0
	RegisterSel64FieldSel128Mask  = 0x7f
)

// GetSel128 Input (XBARA_INn) to be muxed to XBARA_OUT128 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel64Type) GetSel128() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel64FieldSel128Mask) >> RegisterSel64FieldSel128Shift)
}

// SetSel128 Input (XBARA_INn) to be muxed to XBARA_OUT128 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel64Type) SetSel128(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel64FieldSel128Mask)|(uint16(value)<<RegisterSel64FieldSel128Shift))
}

const (
	RegisterSel64FieldSel129Shift = 8
	RegisterSel64FieldSel129Mask  = 0x7f00
)

// GetSel129 Input (XBARA_INn) to be muxed to XBARA_OUT129 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel64Type) GetSel129() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel64FieldSel129Mask) >> RegisterSel64FieldSel129Shift)
}

// SetSel129 Input (XBARA_INn) to be muxed to XBARA_OUT129 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel64Type) SetSel129(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel64FieldSel129Mask)|(uint16(value)<<RegisterSel64FieldSel129Shift))
}

// RegisterSel65Type Crossbar A Select Register 65
type RegisterSel65Type uint16

func (r *RegisterSel65Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSel65Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSel65Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSel65Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSel65Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSel65FieldSel130Shift = 0
	RegisterSel65FieldSel130Mask  = 0x7f
)

// GetSel130 Input (XBARA_INn) to be muxed to XBARA_OUT130 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel65Type) GetSel130() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel65FieldSel130Mask) >> RegisterSel65FieldSel130Shift)
}

// SetSel130 Input (XBARA_INn) to be muxed to XBARA_OUT130 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel65Type) SetSel130(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel65FieldSel130Mask)|(uint16(value)<<RegisterSel65FieldSel130Shift))
}

const (
	RegisterSel65FieldSel131Shift = 8
	RegisterSel65FieldSel131Mask  = 0x7f00
)

// GetSel131 Input (XBARA_INn) to be muxed to XBARA_OUT131 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel65Type) GetSel131() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSel65FieldSel131Mask) >> RegisterSel65FieldSel131Shift)
}

// SetSel131 Input (XBARA_INn) to be muxed to XBARA_OUT131 (refer to Functional Description section for input/output assignment)
func (r *RegisterSel65Type) SetSel131(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSel65FieldSel131Mask)|(uint16(value)<<RegisterSel65FieldSel131Shift))
}

// RegisterCtrl0Type Crossbar A Control Register 0
type RegisterCtrl0Type uint16

func (r *RegisterCtrl0Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterCtrl0Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCtrl0Type) StoreBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xf0f)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCtrl0Type) ClearBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xf0f)&^mask)
}

func (r *RegisterCtrl0Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterCtrl0FieldDen0EnumType bool

const (
	// RegisterCtrl0FieldDen0EnumDen0_0 DMA disabled
	RegisterCtrl0FieldDen0EnumDen0_0 RegisterCtrl0FieldDen0EnumType = false

	// RegisterCtrl0FieldDen0EnumDen0_1 DMA enabled
	RegisterCtrl0FieldDen0EnumDen0_1 RegisterCtrl0FieldDen0EnumType = true

	RegisterCtrl0FieldDen0Shift = 0
	RegisterCtrl0FieldDen0Mask  = 0x1
)

// GetDen0 DMA Enable for XBAR_OUT0
func (r *RegisterCtrl0Type) GetDen0() RegisterCtrl0FieldDen0EnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrl0FieldDen0Mask) != 0
}

// SetDen0 DMA Enable for XBAR_OUT0
func (r *RegisterCtrl0Type) SetDen0(value RegisterCtrl0FieldDen0EnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xf0e)|RegisterCtrl0FieldDen0Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xf0e)&^RegisterCtrl0FieldDen0Mask)
	}
}

type RegisterCtrl0FieldIen0EnumType bool

const (
	// RegisterCtrl0FieldIen0EnumIen0_0 Interrupt disabled
	RegisterCtrl0FieldIen0EnumIen0_0 RegisterCtrl0FieldIen0EnumType = false

	// RegisterCtrl0FieldIen0EnumIen0_1 Interrupt enabled
	RegisterCtrl0FieldIen0EnumIen0_1 RegisterCtrl0FieldIen0EnumType = true

	RegisterCtrl0FieldIen0Shift = 1
	RegisterCtrl0FieldIen0Mask  = 0x2
)

// GetIen0 Interrupt Enable for XBAR_OUT0
func (r *RegisterCtrl0Type) GetIen0() RegisterCtrl0FieldIen0EnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrl0FieldIen0Mask) != 0
}

// SetIen0 Interrupt Enable for XBAR_OUT0
func (r *RegisterCtrl0Type) SetIen0(value RegisterCtrl0FieldIen0EnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xf0d)|RegisterCtrl0FieldIen0Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xf0d)&^RegisterCtrl0FieldIen0Mask)
	}
}

type RegisterCtrl0FieldEdge0EnumType uint8

const (
	// RegisterCtrl0FieldEdge0EnumEdge0_0 STS0 never asserts
	RegisterCtrl0FieldEdge0EnumEdge0_0 RegisterCtrl0FieldEdge0EnumType = 0x0

	// RegisterCtrl0FieldEdge0EnumEdge0_1 STS0 asserts on rising edges of XBAR_OUT0
	RegisterCtrl0FieldEdge0EnumEdge0_1 RegisterCtrl0FieldEdge0EnumType = 0x1

	// RegisterCtrl0FieldEdge0EnumEdge0_2 STS0 asserts on falling edges of XBAR_OUT0
	RegisterCtrl0FieldEdge0EnumEdge0_2 RegisterCtrl0FieldEdge0EnumType = 0x2

	// RegisterCtrl0FieldEdge0EnumEdge0_3 STS0 asserts on rising and falling edges of XBAR_OUT0
	RegisterCtrl0FieldEdge0EnumEdge0_3 RegisterCtrl0FieldEdge0EnumType = 0x3

	RegisterCtrl0FieldEdge0Shift = 2
	RegisterCtrl0FieldEdge0Mask  = 0xc
)

// GetEdge0 Active edge for edge detection on XBAR_OUT0
func (r *RegisterCtrl0Type) GetEdge0() RegisterCtrl0FieldEdge0EnumType {
	return RegisterCtrl0FieldEdge0EnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCtrl0FieldEdge0Mask) >> RegisterCtrl0FieldEdge0Shift)
}

// SetEdge0 Active edge for edge detection on XBAR_OUT0
func (r *RegisterCtrl0Type) SetEdge0(value RegisterCtrl0FieldEdge0EnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xf03)|(uint16(value)<<RegisterCtrl0FieldEdge0Shift))
}

type RegisterCtrl0FieldSts0EnumType bool

const (
	// RegisterCtrl0FieldSts0EnumSts0_0 Active edge not yet detected on XBAR_OUT0
	RegisterCtrl0FieldSts0EnumSts0_0 RegisterCtrl0FieldSts0EnumType = false

	// RegisterCtrl0FieldSts0EnumSts0_1 Active edge detected on XBAR_OUT0
	RegisterCtrl0FieldSts0EnumSts0_1 RegisterCtrl0FieldSts0EnumType = true

	RegisterCtrl0FieldSts0Shift = 4
	RegisterCtrl0FieldSts0Mask  = 0x10
)

// GetSts0 Edge detection status for XBAR_OUT0
func (r *RegisterCtrl0Type) GetSts0() RegisterCtrl0FieldSts0EnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrl0FieldSts0Mask) != 0
}

// ClearSts0 Edge detection status for XBAR_OUT0
//
// ClearSts0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrl0Type) ClearSts0() {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xf0f)|RegisterCtrl0FieldSts0Mask)
}

type RegisterCtrl0FieldDen1EnumType bool

const (
	// RegisterCtrl0FieldDen1EnumDen1_0 DMA disabled
	RegisterCtrl0FieldDen1EnumDen1_0 RegisterCtrl0FieldDen1EnumType = false

	// RegisterCtrl0FieldDen1EnumDen1_1 DMA enabled
	RegisterCtrl0FieldDen1EnumDen1_1 RegisterCtrl0FieldDen1EnumType = true

	RegisterCtrl0FieldDen1Shift = 8
	RegisterCtrl0FieldDen1Mask  = 0x100
)

// GetDen1 DMA Enable for XBAR_OUT1
func (r *RegisterCtrl0Type) GetDen1() RegisterCtrl0FieldDen1EnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrl0FieldDen1Mask) != 0
}

// SetDen1 DMA Enable for XBAR_OUT1
func (r *RegisterCtrl0Type) SetDen1(value RegisterCtrl0FieldDen1EnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xe0f)|RegisterCtrl0FieldDen1Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xe0f)&^RegisterCtrl0FieldDen1Mask)
	}
}

type RegisterCtrl0FieldIen1EnumType bool

const (
	// RegisterCtrl0FieldIen1EnumIen1_0 Interrupt disabled
	RegisterCtrl0FieldIen1EnumIen1_0 RegisterCtrl0FieldIen1EnumType = false

	// RegisterCtrl0FieldIen1EnumIen1_1 Interrupt enabled
	RegisterCtrl0FieldIen1EnumIen1_1 RegisterCtrl0FieldIen1EnumType = true

	RegisterCtrl0FieldIen1Shift = 9
	RegisterCtrl0FieldIen1Mask  = 0x200
)

// GetIen1 Interrupt Enable for XBAR_OUT1
func (r *RegisterCtrl0Type) GetIen1() RegisterCtrl0FieldIen1EnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrl0FieldIen1Mask) != 0
}

// SetIen1 Interrupt Enable for XBAR_OUT1
func (r *RegisterCtrl0Type) SetIen1(value RegisterCtrl0FieldIen1EnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xd0f)|RegisterCtrl0FieldIen1Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xd0f)&^RegisterCtrl0FieldIen1Mask)
	}
}

type RegisterCtrl0FieldEdge1EnumType uint8

const (
	// RegisterCtrl0FieldEdge1EnumEdge1_0 STS1 never asserts
	RegisterCtrl0FieldEdge1EnumEdge1_0 RegisterCtrl0FieldEdge1EnumType = 0x0

	// RegisterCtrl0FieldEdge1EnumEdge1_1 STS1 asserts on rising edges of XBAR_OUT1
	RegisterCtrl0FieldEdge1EnumEdge1_1 RegisterCtrl0FieldEdge1EnumType = 0x1

	// RegisterCtrl0FieldEdge1EnumEdge1_2 STS1 asserts on falling edges of XBAR_OUT1
	RegisterCtrl0FieldEdge1EnumEdge1_2 RegisterCtrl0FieldEdge1EnumType = 0x2

	// RegisterCtrl0FieldEdge1EnumEdge1_3 STS1 asserts on rising and falling edges of XBAR_OUT1
	RegisterCtrl0FieldEdge1EnumEdge1_3 RegisterCtrl0FieldEdge1EnumType = 0x3

	RegisterCtrl0FieldEdge1Shift = 10
	RegisterCtrl0FieldEdge1Mask  = 0xc00
)

// GetEdge1 Active edge for edge detection on XBAR_OUT1
func (r *RegisterCtrl0Type) GetEdge1() RegisterCtrl0FieldEdge1EnumType {
	return RegisterCtrl0FieldEdge1EnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCtrl0FieldEdge1Mask) >> RegisterCtrl0FieldEdge1Shift)
}

// SetEdge1 Active edge for edge detection on XBAR_OUT1
func (r *RegisterCtrl0Type) SetEdge1(value RegisterCtrl0FieldEdge1EnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x30f)|(uint16(value)<<RegisterCtrl0FieldEdge1Shift))
}

type RegisterCtrl0FieldSts1EnumType bool

const (
	// RegisterCtrl0FieldSts1EnumSts1_0 Active edge not yet detected on XBAR_OUT1
	RegisterCtrl0FieldSts1EnumSts1_0 RegisterCtrl0FieldSts1EnumType = false

	// RegisterCtrl0FieldSts1EnumSts1_1 Active edge detected on XBAR_OUT1
	RegisterCtrl0FieldSts1EnumSts1_1 RegisterCtrl0FieldSts1EnumType = true

	RegisterCtrl0FieldSts1Shift = 12
	RegisterCtrl0FieldSts1Mask  = 0x1000
)

// GetSts1 Edge detection status for XBAR_OUT1
func (r *RegisterCtrl0Type) GetSts1() RegisterCtrl0FieldSts1EnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrl0FieldSts1Mask) != 0
}

// ClearSts1 Edge detection status for XBAR_OUT1
//
// ClearSts1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrl0Type) ClearSts1() {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xf0f)|RegisterCtrl0FieldSts1Mask)
}

// RegisterCtrl1Type Crossbar A Control Register 1
type RegisterCtrl1Type uint16

func (r *RegisterCtrl1Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterCtrl1Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCtrl1Type) StoreBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xf0f)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCtrl1Type) ClearBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xf0f)&^mask)
}

func (r *RegisterCtrl1Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterCtrl1FieldDen2EnumType bool

const (
	// RegisterCtrl1FieldDen2EnumDen2_0 DMA disabled
	RegisterCtrl1FieldDen2EnumDen2_0 RegisterCtrl1FieldDen2EnumType = false

	// RegisterCtrl1FieldDen2EnumDen2_1 DMA enabled
	RegisterCtrl1FieldDen2EnumDen2_1 RegisterCtrl1FieldDen2EnumType = true

	RegisterCtrl1FieldDen2Shift = 0
	RegisterCtrl1FieldDen2Mask  = 0x1
)

// GetDen2 DMA Enable for XBAR_OUT2
func (r *RegisterCtrl1Type) GetDen2() RegisterCtrl1FieldDen2EnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrl1FieldDen2Mask) != 0
}

// SetDen2 DMA Enable for XBAR_OUT2
func (r *RegisterCtrl1Type) SetDen2(value RegisterCtrl1FieldDen2EnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xf0e)|RegisterCtrl1FieldDen2Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xf0e)&^RegisterCtrl1FieldDen2Mask)
	}
}

type RegisterCtrl1FieldIen2EnumType bool

const (
	// RegisterCtrl1FieldIen2EnumIen2_0 Interrupt disabled
	RegisterCtrl1FieldIen2EnumIen2_0 RegisterCtrl1FieldIen2EnumType = false

	// RegisterCtrl1FieldIen2EnumIen2_1 Interrupt enabled
	RegisterCtrl1FieldIen2EnumIen2_1 RegisterCtrl1FieldIen2EnumType = true

	RegisterCtrl1FieldIen2Shift = 1
	RegisterCtrl1FieldIen2Mask  = 0x2
)

// GetIen2 Interrupt Enable for XBAR_OUT2
func (r *RegisterCtrl1Type) GetIen2() RegisterCtrl1FieldIen2EnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrl1FieldIen2Mask) != 0
}

// SetIen2 Interrupt Enable for XBAR_OUT2
func (r *RegisterCtrl1Type) SetIen2(value RegisterCtrl1FieldIen2EnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xf0d)|RegisterCtrl1FieldIen2Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xf0d)&^RegisterCtrl1FieldIen2Mask)
	}
}

type RegisterCtrl1FieldEdge2EnumType uint8

const (
	// RegisterCtrl1FieldEdge2EnumEdge2_0 STS2 never asserts
	RegisterCtrl1FieldEdge2EnumEdge2_0 RegisterCtrl1FieldEdge2EnumType = 0x0

	// RegisterCtrl1FieldEdge2EnumEdge2_1 STS2 asserts on rising edges of XBAR_OUT2
	RegisterCtrl1FieldEdge2EnumEdge2_1 RegisterCtrl1FieldEdge2EnumType = 0x1

	// RegisterCtrl1FieldEdge2EnumEdge2_2 STS2 asserts on falling edges of XBAR_OUT2
	RegisterCtrl1FieldEdge2EnumEdge2_2 RegisterCtrl1FieldEdge2EnumType = 0x2

	// RegisterCtrl1FieldEdge2EnumEdge2_3 STS2 asserts on rising and falling edges of XBAR_OUT2
	RegisterCtrl1FieldEdge2EnumEdge2_3 RegisterCtrl1FieldEdge2EnumType = 0x3

	RegisterCtrl1FieldEdge2Shift = 2
	RegisterCtrl1FieldEdge2Mask  = 0xc
)

// GetEdge2 Active edge for edge detection on XBAR_OUT2
func (r *RegisterCtrl1Type) GetEdge2() RegisterCtrl1FieldEdge2EnumType {
	return RegisterCtrl1FieldEdge2EnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCtrl1FieldEdge2Mask) >> RegisterCtrl1FieldEdge2Shift)
}

// SetEdge2 Active edge for edge detection on XBAR_OUT2
func (r *RegisterCtrl1Type) SetEdge2(value RegisterCtrl1FieldEdge2EnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xf03)|(uint16(value)<<RegisterCtrl1FieldEdge2Shift))
}

type RegisterCtrl1FieldSts2EnumType bool

const (
	// RegisterCtrl1FieldSts2EnumSts2_0 Active edge not yet detected on XBAR_OUT2
	RegisterCtrl1FieldSts2EnumSts2_0 RegisterCtrl1FieldSts2EnumType = false

	// RegisterCtrl1FieldSts2EnumSts2_1 Active edge detected on XBAR_OUT2
	RegisterCtrl1FieldSts2EnumSts2_1 RegisterCtrl1FieldSts2EnumType = true

	RegisterCtrl1FieldSts2Shift = 4
	RegisterCtrl1FieldSts2Mask  = 0x10
)

// GetSts2 Edge detection status for XBAR_OUT2
func (r *RegisterCtrl1Type) GetSts2() RegisterCtrl1FieldSts2EnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrl1FieldSts2Mask) != 0
}

// ClearSts2 Edge detection status for XBAR_OUT2
//
// ClearSts2 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrl1Type) ClearSts2() {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xf0f)|RegisterCtrl1FieldSts2Mask)
}

type RegisterCtrl1FieldDen3EnumType bool

const (
	// RegisterCtrl1FieldDen3EnumDen3_0 DMA disabled
	RegisterCtrl1FieldDen3EnumDen3_0 RegisterCtrl1FieldDen3EnumType = false

	// RegisterCtrl1FieldDen3EnumDen3_1 DMA enabled
	RegisterCtrl1FieldDen3EnumDen3_1 RegisterCtrl1FieldDen3EnumType = true

	RegisterCtrl1FieldDen3Shift = 8
	RegisterCtrl1FieldDen3Mask  = 0x100
)

// GetDen3 DMA Enable for XBAR_OUT3
func (r *RegisterCtrl1Type) GetDen3() RegisterCtrl1FieldDen3EnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrl1FieldDen3Mask) != 0
}

// SetDen3 DMA Enable for XBAR_OUT3
func (r *RegisterCtrl1Type) SetDen3(value RegisterCtrl1FieldDen3EnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xe0f)|RegisterCtrl1FieldDen3Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xe0f)&^RegisterCtrl1FieldDen3Mask)
	}
}

type RegisterCtrl1FieldIen3EnumType bool

const (
	// RegisterCtrl1FieldIen3EnumIen3_0 Interrupt disabled
	RegisterCtrl1FieldIen3EnumIen3_0 RegisterCtrl1FieldIen3EnumType = false

	// RegisterCtrl1FieldIen3EnumIen3_1 Interrupt enabled
	RegisterCtrl1FieldIen3EnumIen3_1 RegisterCtrl1FieldIen3EnumType = true

	RegisterCtrl1FieldIen3Shift = 9
	RegisterCtrl1FieldIen3Mask  = 0x200
)

// GetIen3 Interrupt Enable for XBAR_OUT3
func (r *RegisterCtrl1Type) GetIen3() RegisterCtrl1FieldIen3EnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrl1FieldIen3Mask) != 0
}

// SetIen3 Interrupt Enable for XBAR_OUT3
func (r *RegisterCtrl1Type) SetIen3(value RegisterCtrl1FieldIen3EnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xd0f)|RegisterCtrl1FieldIen3Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xd0f)&^RegisterCtrl1FieldIen3Mask)
	}
}

type RegisterCtrl1FieldEdge3EnumType uint8

const (
	// RegisterCtrl1FieldEdge3EnumEdge3_0 STS3 never asserts
	RegisterCtrl1FieldEdge3EnumEdge3_0 RegisterCtrl1FieldEdge3EnumType = 0x0

	// RegisterCtrl1FieldEdge3EnumEdge3_1 STS3 asserts on rising edges of XBAR_OUT3
	RegisterCtrl1FieldEdge3EnumEdge3_1 RegisterCtrl1FieldEdge3EnumType = 0x1

	// RegisterCtrl1FieldEdge3EnumEdge3_2 STS3 asserts on falling edges of XBAR_OUT3
	RegisterCtrl1FieldEdge3EnumEdge3_2 RegisterCtrl1FieldEdge3EnumType = 0x2

	// RegisterCtrl1FieldEdge3EnumEdge3_3 STS3 asserts on rising and falling edges of XBAR_OUT3
	RegisterCtrl1FieldEdge3EnumEdge3_3 RegisterCtrl1FieldEdge3EnumType = 0x3

	RegisterCtrl1FieldEdge3Shift = 10
	RegisterCtrl1FieldEdge3Mask  = 0xc00
)

// GetEdge3 Active edge for edge detection on XBAR_OUT3
func (r *RegisterCtrl1Type) GetEdge3() RegisterCtrl1FieldEdge3EnumType {
	return RegisterCtrl1FieldEdge3EnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCtrl1FieldEdge3Mask) >> RegisterCtrl1FieldEdge3Shift)
}

// SetEdge3 Active edge for edge detection on XBAR_OUT3
func (r *RegisterCtrl1Type) SetEdge3(value RegisterCtrl1FieldEdge3EnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x30f)|(uint16(value)<<RegisterCtrl1FieldEdge3Shift))
}

type RegisterCtrl1FieldSts3EnumType bool

const (
	// RegisterCtrl1FieldSts3EnumSts3_0 Active edge not yet detected on XBAR_OUT3
	RegisterCtrl1FieldSts3EnumSts3_0 RegisterCtrl1FieldSts3EnumType = false

	// RegisterCtrl1FieldSts3EnumSts3_1 Active edge detected on XBAR_OUT3
	RegisterCtrl1FieldSts3EnumSts3_1 RegisterCtrl1FieldSts3EnumType = true

	RegisterCtrl1FieldSts3Shift = 12
	RegisterCtrl1FieldSts3Mask  = 0x1000
)

// GetSts3 Edge detection status for XBAR_OUT3
func (r *RegisterCtrl1Type) GetSts3() RegisterCtrl1FieldSts3EnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrl1FieldSts3Mask) != 0
}

// ClearSts3 Edge detection status for XBAR_OUT3
//
// ClearSts3 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrl1Type) ClearSts3() {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xf0f)|RegisterCtrl1FieldSts3Mask)
}
