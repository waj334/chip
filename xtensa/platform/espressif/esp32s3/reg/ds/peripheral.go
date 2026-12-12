//go:build xtensa && lx7 && atomics && (esp32s3 || esp32s3qemu)

package ds

import (
	"unsafe"
	"volatile"
)

var (
	Ds = (*_ds)(unsafe.Pointer(uintptr(0x6003d000)))
)

type _ds struct {
	Cmem          [396]RegisterCmemType
	Iv            [4]RegisterIvType
	_             [448]byte
	Xmem          [128]RegisterXmemType
	Zmem          [128]RegisterZmemType
	_             [512]byte
	Setstart      RegisterSetstartType
	Setme         RegisterSetmeType
	Setfinish     RegisterSetfinishType
	Querybusy     RegisterQuerybusyType
	Querykeywrong RegisterQuerykeywrongType
	Querycheck    RegisterQuerycheckType
	_             [8]byte
	Date          RegisterDateType
}

// RegisterCmemType Memory C
type RegisterCmemType uint32

func (r *RegisterCmemType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCmemType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCmemType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCmemType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCmemType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterIvType IV block data
type RegisterIvType uint32

func (r *RegisterIvType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIvType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIvType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIvType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIvType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIvFieldIvShift = 0
	RegisterIvFieldIvMask  = 0xffffffff
)

// GetIv Stores IV block data
func (r *RegisterIvType) GetIv() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIvFieldIvMask) >> RegisterIvFieldIvShift)
}

// SetIv Stores IV block data
func (r *RegisterIvType) SetIv(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIvFieldIvMask)|(uint32(value)<<RegisterIvFieldIvShift))
}

// RegisterXmemType Memory X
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

// RegisterZmemType Memory Z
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

// RegisterSetstartType Activates the DS peripheral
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

// SetSetstart Write 1 to this register to active the DS peripheral
//
// SetSetstart sets the field, leaving the other action fields of the register as they are.
func (r *RegisterSetstartType) SetSetstart() {
	volatile.StoreUint32((*uint32)(r), RegisterSetstartFieldSetstartMask)
}

// RegisterSetmeType Starts DS operation
type RegisterSetmeType uint32

func (r *RegisterSetmeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSetmeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterSetmeType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterSetmeType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterSetmeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSetmeFieldSetmeShift = 0
	RegisterSetmeFieldSetmeMask  = 0x1
)

// SetSetme Write 1 to this register to start DS operation.
//
// SetSetme sets the field, leaving the other action fields of the register as they are.
func (r *RegisterSetmeType) SetSetme() {
	volatile.StoreUint32((*uint32)(r), RegisterSetmeFieldSetmeMask)
}

// RegisterSetfinishType Ends DS operation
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

// SetSetfinish Write 1 to this register to end DS operation.
//
// SetSetfinish sets the field, leaving the other action fields of the register as they are.
func (r *RegisterSetfinishType) SetSetfinish() {
	volatile.StoreUint32((*uint32)(r), RegisterSetfinishFieldSetfinishMask)
}

// RegisterQuerybusyType Status of the DS perihperal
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

// GetQuerybusy Stores the status of the DS peripheral. 1: The DS peripheral is busy. 0: The DS peripheral is idle.
func (r *RegisterQuerybusyType) GetQuerybusy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterQuerybusyFieldQuerybusyMask) != 0
}

// RegisterQuerykeywrongType Checks the reason why DS_KEY is not ready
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

// GetQuerykeywrong 1-15: HMAC was activated, but the DS peripheral did not successfully receive the DS_KEY from the HMAC peripheral. (The biggest value is 15). 0: HMAC is not activated.
func (r *RegisterQuerykeywrongType) GetQuerykeywrong() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterQuerykeywrongFieldQuerykeywrongMask) >> RegisterQuerykeywrongFieldQuerykeywrongShift)
}

// RegisterQuerycheckType Queries DS check result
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

// GetMderror MD checkout result. 1: The MD check fails. 0: The MD check passes.
func (r *RegisterQuerycheckType) GetMderror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterQuerycheckFieldMderrorMask) != 0
}

const (
	RegisterQuerycheckFieldPaddingbadShift = 1
	RegisterQuerycheckFieldPaddingbadMask  = 0x2
)

// GetPaddingbad padding checkout result. 1: The padding check fails. 0: The padding check passes.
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
