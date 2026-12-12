//go:build riscv && rv32 && rv32imc && esp32c3

package ds

import (
	"unsafe"
	"volatile"
)

var (
	Ds = (*_ds)(unsafe.Pointer(uintptr(0x6003d000)))
)

type _ds struct {
	Ymem          [128]RegisterYmemType
	Mmem          [128]RegisterMmemType
	Rbmem         [128]RegisterRbmemType
	Boxmem        [12]RegisterBoxmemType
	_             [464]byte
	Xmem          [128]RegisterXmemType
	Zmem          [128]RegisterZmemType
	_             [512]byte
	Setstart      RegisterSetstartType
	Setcontinue   RegisterSetcontinueType
	Setfinish     RegisterSetfinishType
	Querybusy     RegisterQuerybusyType
	Querykeywrong RegisterQuerykeywrongType
	Querycheck    RegisterQuerycheckType
	_             [8]byte
	Date          RegisterDateType
}

// RegisterYmemType memory that stores Y
type RegisterYmemType uint32

func (r *RegisterYmemType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterYmemType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterYmemType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterYmemType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterYmemType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterMmemType memory that stores M
type RegisterMmemType uint32

func (r *RegisterMmemType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMmemType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMmemType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMmemType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMmemType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterRbmemType memory that stores Rb
type RegisterRbmemType uint32

func (r *RegisterRbmemType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRbmemType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRbmemType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRbmemType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRbmemType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterBoxmemType memory that stores BOX
type RegisterBoxmemType uint32

func (r *RegisterBoxmemType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBoxmemType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBoxmemType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBoxmemType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBoxmemType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterXmemType memory that stores X
type RegisterXmemType uint32

func (r *RegisterXmemType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterXmemType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterXmemType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterXmemType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterXmemType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterZmemType memory that stores Z
type RegisterZmemType uint32

func (r *RegisterZmemType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterZmemType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterZmemType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterZmemType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterZmemType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterSetstartType DS start control register
type RegisterSetstartType uint32

func (r *RegisterSetstartType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSetstartType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterSetstartType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterSetstartType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterSetstartType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSetstartFieldSetstartShift = 0
	RegisterSetstartFieldSetstartMask  = 0x1
)

// SetSetstart set this bit to start DS operation.
//
// SetSetstart sets the field, leaving the other action fields of the register as they are.
func (r *RegisterSetstartType) SetSetstart() {
	volatile.StoreUint32((*uint32)(r), RegisterSetstartFieldSetstartMask)
}

// RegisterSetcontinueType DS continue control register
type RegisterSetcontinueType uint32

func (r *RegisterSetcontinueType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSetcontinueType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterSetcontinueType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterSetcontinueType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterSetcontinueType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSetcontinueFieldSetcontinueShift = 0
	RegisterSetcontinueFieldSetcontinueMask  = 0x1
)

// SetSetcontinue set this bit to continue DS operation.
//
// SetSetcontinue sets the field, leaving the other action fields of the register as they are.
func (r *RegisterSetcontinueType) SetSetcontinue() {
	volatile.StoreUint32((*uint32)(r), RegisterSetcontinueFieldSetcontinueMask)
}

// RegisterSetfinishType DS finish control register
type RegisterSetfinishType uint32

func (r *RegisterSetfinishType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSetfinishType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterSetfinishType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterSetfinishType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterSetfinishType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSetfinishFieldSetfinishShift = 0
	RegisterSetfinishFieldSetfinishMask  = 0x1
)

// SetSetfinish Set this bit to finish DS process.
//
// SetSetfinish sets the field, leaving the other action fields of the register as they are.
func (r *RegisterSetfinishType) SetSetfinish() {
	volatile.StoreUint32((*uint32)(r), RegisterSetfinishFieldSetfinishMask)
}

// RegisterQuerybusyType DS query busy register
type RegisterQuerybusyType uint32

func (r *RegisterQuerybusyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterQuerybusyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterQuerybusyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterQuerybusyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterQuerybusyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterQuerybusyFieldQuerybusyShift = 0
	RegisterQuerybusyFieldQuerybusyMask  = 0x1
)

// GetQuerybusy digital signature state. 1'b0: idle, 1'b1: busy
func (r *RegisterQuerybusyType) GetQuerybusy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterQuerybusyFieldQuerybusyMask) != 0
}

// RegisterQuerykeywrongType DS query key-wrong counter register
type RegisterQuerykeywrongType uint32

func (r *RegisterQuerykeywrongType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterQuerykeywrongType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterQuerykeywrongType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterQuerykeywrongType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterQuerykeywrongType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterQuerykeywrongFieldQuerykeywrongShift = 0
	RegisterQuerykeywrongFieldQuerykeywrongMask  = 0xf
)

// GetQuerykeywrong digital signature key wrong counter
func (r *RegisterQuerykeywrongType) GetQuerykeywrong() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterQuerykeywrongFieldQuerykeywrongMask) >> RegisterQuerykeywrongFieldQuerykeywrongShift)
}

// RegisterQuerycheckType DS query check result register
type RegisterQuerycheckType uint32

func (r *RegisterQuerycheckType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterQuerycheckType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterQuerycheckType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterQuerycheckType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterQuerycheckType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterQuerycheckFieldMderrorShift = 0
	RegisterQuerycheckFieldMderrorMask  = 0x1
)

// GetMderror MD checkout result. 1'b0: MD check pass, 1'b1: MD check fail
func (r *RegisterQuerycheckType) GetMderror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterQuerycheckFieldMderrorMask) != 0
}

const (
	RegisterQuerycheckFieldPaddingbadShift = 1
	RegisterQuerycheckFieldPaddingbadMask  = 0x2
)

// GetPaddingbad padding checkout result. 1'b0: a good padding, 1'b1: a bad padding
func (r *RegisterQuerycheckType) GetPaddingbad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterQuerycheckFieldPaddingbadMask) != 0
}

// RegisterDateType DS version control register
type RegisterDateType uint32

func (r *RegisterDateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDateFieldDateShift = 0
	RegisterDateFieldDateMask  = 0x3fffffff
)

// GetDate ds version information
func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}

// SetDate ds version information
func (r *RegisterDateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldDateMask)|(uint32(value)<<RegisterDateFieldDateShift))
}
