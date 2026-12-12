//go:build xtensa && lx7 && atomics && (esp32s3 || esp32s3qemu)

package hmac

import (
	"unsafe"
	"volatile"
)

var (
	Hmac = (*_hmac)(unsafe.Pointer(uintptr(0x6003e000)))
)

type _hmac struct {
	_                 [64]byte
	Setstart          RegisterSetstartType
	Setparapurpose    RegisterSetparapurposeType
	Setparakey        RegisterSetparakeyType
	Setparafinish     RegisterSetparafinishType
	Setmessageone     RegisterSetmessageoneType
	Setmessageing     RegisterSetmessageingType
	Setmessageend     RegisterSetmessageendType
	Setresultfinish   RegisterSetresultfinishType
	Setinvalidatejtag RegisterSetinvalidatejtagType
	Setinvalidateds   RegisterSetinvalidatedsType
	Queryerror        RegisterQueryerrorType
	Querybusy         RegisterQuerybusyType
	_                 [16]byte
	Wrmessagemem      [16]RegisterWrmessagememType
	Rdresultmem       [8]RegisterRdresultmemType
	_                 [16]byte
	Setmessagepad     RegisterSetmessagepadType
	Oneblock          RegisterOneblockType
	Softjtagctrl      RegisterSoftjtagctrlType
	Wrjtag            RegisterWrjtagType
	_                 [252]byte
	Date              RegisterDateType
}

// RegisterSetstartType Process control register 0.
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

// SetSetstart Start hmac operation.
//
// SetSetstart sets the field, leaving the other action fields of the register as they are.
func (r *RegisterSetstartType) SetSetstart() {
	volatile.StoreUint32((*uint32)(r), RegisterSetstartFieldSetstartMask)
}

// RegisterSetparapurposeType Configure purpose.
type RegisterSetparapurposeType uint32

func (r *RegisterSetparapurposeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSetparapurposeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSetparapurposeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSetparapurposeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSetparapurposeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSetparapurposeFieldPurposesetShift = 0
	RegisterSetparapurposeFieldPurposesetMask  = 0xf
)

// SetPurposeset Set hmac parameter purpose.
func (r *RegisterSetparapurposeType) SetPurposeset(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSetparapurposeFieldPurposesetMask)|(uint32(value)<<RegisterSetparapurposeFieldPurposesetShift))
}

// RegisterSetparakeyType Configure key.
type RegisterSetparakeyType uint32

func (r *RegisterSetparakeyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSetparakeyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSetparakeyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSetparakeyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSetparakeyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSetparakeyFieldKeysetShift = 0
	RegisterSetparakeyFieldKeysetMask  = 0x7
)

// SetKeyset Set hmac parameter key.
func (r *RegisterSetparakeyType) SetKeyset(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSetparakeyFieldKeysetMask)|(uint32(value)<<RegisterSetparakeyFieldKeysetShift))
}

// RegisterSetparafinishType Finish initial configuration.
type RegisterSetparafinishType uint32

func (r *RegisterSetparafinishType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSetparafinishType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterSetparafinishType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterSetparafinishType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterSetparafinishType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSetparafinishFieldSetparaendShift = 0
	RegisterSetparafinishFieldSetparaendMask  = 0x1
)

// SetSetparaend Finish hmac configuration.
//
// SetSetparaend sets the field, leaving the other action fields of the register as they are.
func (r *RegisterSetparafinishType) SetSetparaend() {
	volatile.StoreUint32((*uint32)(r), RegisterSetparafinishFieldSetparaendMask)
}

// RegisterSetmessageoneType Process control register 1.
type RegisterSetmessageoneType uint32

func (r *RegisterSetmessageoneType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSetmessageoneType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterSetmessageoneType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterSetmessageoneType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterSetmessageoneType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSetmessageoneFieldSettextoneShift = 0
	RegisterSetmessageoneFieldSettextoneMask  = 0x1
)

// SetSettextone Call SHA to calculate one message block.
//
// SetSettextone sets the field, leaving the other action fields of the register as they are.
func (r *RegisterSetmessageoneType) SetSettextone() {
	volatile.StoreUint32((*uint32)(r), RegisterSetmessageoneFieldSettextoneMask)
}

// RegisterSetmessageingType Process control register 2.
type RegisterSetmessageingType uint32

func (r *RegisterSetmessageingType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSetmessageingType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterSetmessageingType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterSetmessageingType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterSetmessageingType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSetmessageingFieldSettextingShift = 0
	RegisterSetmessageingFieldSettextingMask  = 0x1
)

// SetSettexting Continue typical hmac.
//
// SetSettexting sets the field, leaving the other action fields of the register as they are.
func (r *RegisterSetmessageingType) SetSettexting() {
	volatile.StoreUint32((*uint32)(r), RegisterSetmessageingFieldSettextingMask)
}

// RegisterSetmessageendType Process control register 3.
type RegisterSetmessageendType uint32

func (r *RegisterSetmessageendType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSetmessageendType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterSetmessageendType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterSetmessageendType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterSetmessageendType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSetmessageendFieldSettextendShift = 0
	RegisterSetmessageendFieldSettextendMask  = 0x1
)

// SetSettextend Start hardware padding.
//
// SetSettextend sets the field, leaving the other action fields of the register as they are.
func (r *RegisterSetmessageendType) SetSettextend() {
	volatile.StoreUint32((*uint32)(r), RegisterSetmessageendFieldSettextendMask)
}

// RegisterSetresultfinishType Process control register 4.
type RegisterSetresultfinishType uint32

func (r *RegisterSetresultfinishType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSetresultfinishType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterSetresultfinishType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterSetresultfinishType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterSetresultfinishType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSetresultfinishFieldSetresultendShift = 0
	RegisterSetresultfinishFieldSetresultendMask  = 0x1
)

// SetSetresultend After read result from upstream, then let hmac back to idle.
//
// SetSetresultend sets the field, leaving the other action fields of the register as they are.
func (r *RegisterSetresultfinishType) SetSetresultend() {
	volatile.StoreUint32((*uint32)(r), RegisterSetresultfinishFieldSetresultendMask)
}

// RegisterSetinvalidatejtagType Invalidate register 0.
type RegisterSetinvalidatejtagType uint32

func (r *RegisterSetinvalidatejtagType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSetinvalidatejtagType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterSetinvalidatejtagType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterSetinvalidatejtagType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterSetinvalidatejtagType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSetinvalidatejtagFieldSetinvalidatejtagShift = 0
	RegisterSetinvalidatejtagFieldSetinvalidatejtagMask  = 0x1
)

// SetSetinvalidatejtag Clear result from hmac downstream JTAG.
//
// SetSetinvalidatejtag sets the field, leaving the other action fields of the register as they are.
func (r *RegisterSetinvalidatejtagType) SetSetinvalidatejtag() {
	volatile.StoreUint32((*uint32)(r), RegisterSetinvalidatejtagFieldSetinvalidatejtagMask)
}

// RegisterSetinvalidatedsType Invalidate register 1.
type RegisterSetinvalidatedsType uint32

func (r *RegisterSetinvalidatedsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSetinvalidatedsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterSetinvalidatedsType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterSetinvalidatedsType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterSetinvalidatedsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSetinvalidatedsFieldSetinvalidatedsShift = 0
	RegisterSetinvalidatedsFieldSetinvalidatedsMask  = 0x1
)

// SetSetinvalidateds Clear result from hmac downstream DS.
//
// SetSetinvalidateds sets the field, leaving the other action fields of the register as they are.
func (r *RegisterSetinvalidatedsType) SetSetinvalidateds() {
	volatile.StoreUint32((*uint32)(r), RegisterSetinvalidatedsFieldSetinvalidatedsMask)
}

// RegisterQueryerrorType Error register.
type RegisterQueryerrorType uint32

func (r *RegisterQueryerrorType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterQueryerrorType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterQueryerrorType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterQueryerrorType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterQueryerrorType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterQueryerrorFieldQuerycheckShift = 0
	RegisterQueryerrorFieldQuerycheckMask  = 0x1
)

// GetQuerycheck Hmac configuration state. 0: key are agree with purpose. 1: error
func (r *RegisterQueryerrorType) GetQuerycheck() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterQueryerrorFieldQuerycheckMask) != 0
}

// RegisterQuerybusyType Busy register.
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
	RegisterQuerybusyFieldBusystateShift = 0
	RegisterQuerybusyFieldBusystateMask  = 0x1
)

// GetBusystate Hmac state. 1'b0: idle. 1'b1: busy
func (r *RegisterQuerybusyType) GetBusystate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterQuerybusyFieldBusystateMask) != 0
}

// RegisterWrmessagememType Message block memory.
type RegisterWrmessagememType uint32

func (r *RegisterWrmessagememType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWrmessagememType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWrmessagememType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWrmessagememType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWrmessagememType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterRdresultmemType Result from upstream.
type RegisterRdresultmemType uint32

func (r *RegisterRdresultmemType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdresultmemType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdresultmemType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdresultmemType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdresultmemType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterSetmessagepadType Process control register 5.
type RegisterSetmessagepadType uint32

func (r *RegisterSetmessagepadType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSetmessagepadType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterSetmessagepadType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterSetmessagepadType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterSetmessagepadType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSetmessagepadFieldSettextpadShift = 0
	RegisterSetmessagepadFieldSettextpadMask  = 0x1
)

// SetSettextpad Start software padding.
//
// SetSettextpad sets the field, leaving the other action fields of the register as they are.
func (r *RegisterSetmessagepadType) SetSettextpad() {
	volatile.StoreUint32((*uint32)(r), RegisterSetmessagepadFieldSettextpadMask)
}

// RegisterOneblockType Process control register 6.
type RegisterOneblockType uint32

func (r *RegisterOneblockType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOneblockType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterOneblockType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterOneblockType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterOneblockType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOneblockFieldSetoneblockShift = 0
	RegisterOneblockFieldSetoneblockMask  = 0x1
)

// SetSetoneblock Don't have to do padding.
//
// SetSetoneblock sets the field, leaving the other action fields of the register as they are.
func (r *RegisterOneblockType) SetSetoneblock() {
	volatile.StoreUint32((*uint32)(r), RegisterOneblockFieldSetoneblockMask)
}

// RegisterSoftjtagctrlType Jtag register 0.
type RegisterSoftjtagctrlType uint32

func (r *RegisterSoftjtagctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSoftjtagctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSoftjtagctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSoftjtagctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSoftjtagctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSoftjtagctrlFieldSoftjtagctrlShift = 0
	RegisterSoftjtagctrlFieldSoftjtagctrlMask  = 0x1
)

// SetSoftjtagctrl Turn on JTAG verification.
func (r *RegisterSoftjtagctrlType) SetSoftjtagctrl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSoftjtagctrlFieldSoftjtagctrlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSoftjtagctrlFieldSoftjtagctrlMask)
	}
}

// RegisterWrjtagType Jtag register 1.
type RegisterWrjtagType uint32

func (r *RegisterWrjtagType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWrjtagType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWrjtagType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWrjtagType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWrjtagType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWrjtagFieldWrjtagShift = 0
	RegisterWrjtagFieldWrjtagMask  = 0xffffffff
)

// SetWrjtag 32-bit of key to be compared.
func (r *RegisterWrjtagType) SetWrjtag(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWrjtagFieldWrjtagMask)|(uint32(value)<<RegisterWrjtagFieldWrjtagShift))
}

// RegisterDateType Date register.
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
	RegisterDateFieldDateMask  = 0xfffffff
)

// GetDate Hmac date information/ hmac version information.
func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}

// SetDate Hmac date information/ hmac version information.
func (r *RegisterDateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldDateMask)|(uint32(value)<<RegisterDateFieldDateShift))
}
