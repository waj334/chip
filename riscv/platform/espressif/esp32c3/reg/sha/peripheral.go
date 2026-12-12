//go:build riscv && rv32 && rv32imc && esp32c3

package sha

import (
	"unsafe"
	"volatile"
)

var (
	Sha = (*_sha)(unsafe.Pointer(uintptr(0x6003b000)))
)

type _sha struct {
	Mode        RegisterModeType
	Tstring     RegisterTstringType
	Tlength     RegisterTlengthType
	Dmablocknum RegisterDmablocknumType
	Start       RegisterStartType
	Continue    RegisterContinueType
	Busy        RegisterBusyType
	Dmastart    RegisterDmastartType
	Dmacontinue RegisterDmacontinueType
	Clearirq    RegisterClearirqType
	Irqena      RegisterIrqenaType
	Date        RegisterDateType
	_           [16]byte
	Hmem        [8]RegisterHmemType
	_           [32]byte
	Mmem        [16]RegisterMmemType
}

// RegisterModeType Initial configuration register.
type RegisterModeType uint32

func (r *RegisterModeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterModeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterModeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterModeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterModeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterModeFieldModeShift = 0
	RegisterModeFieldModeMask  = 0x7
)

// GetMode Sha mode.
func (r *RegisterModeType) GetMode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterModeFieldModeMask) >> RegisterModeFieldModeShift)
}

// SetMode Sha mode.
func (r *RegisterModeType) SetMode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterModeFieldModeMask)|(uint32(value)<<RegisterModeFieldModeShift))
}

// RegisterTstringType SHA 512/t configuration register 0.
type RegisterTstringType uint32

func (r *RegisterTstringType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTstringType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTstringType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTstringType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTstringType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTstringFieldTstringShift = 0
	RegisterTstringFieldTstringMask  = 0xffffffff
)

// GetTstring Sha t_string (used if and only if mode == SHA_512/t).
func (r *RegisterTstringType) GetTstring() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTstringFieldTstringMask) >> RegisterTstringFieldTstringShift)
}

// SetTstring Sha t_string (used if and only if mode == SHA_512/t).
func (r *RegisterTstringType) SetTstring(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTstringFieldTstringMask)|(uint32(value)<<RegisterTstringFieldTstringShift))
}

// RegisterTlengthType SHA 512/t configuration register 1.
type RegisterTlengthType uint32

func (r *RegisterTlengthType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTlengthType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTlengthType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTlengthType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTlengthType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTlengthFieldTlengthShift = 0
	RegisterTlengthFieldTlengthMask  = 0x3f
)

// GetTlength Sha t_length (used if and only if mode == SHA_512/t).
func (r *RegisterTlengthType) GetTlength() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTlengthFieldTlengthMask) >> RegisterTlengthFieldTlengthShift)
}

// SetTlength Sha t_length (used if and only if mode == SHA_512/t).
func (r *RegisterTlengthType) SetTlength(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTlengthFieldTlengthMask)|(uint32(value)<<RegisterTlengthFieldTlengthShift))
}

// RegisterDmablocknumType DMA configuration register 0.
type RegisterDmablocknumType uint32

func (r *RegisterDmablocknumType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmablocknumType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmablocknumType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmablocknumType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmablocknumType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmablocknumFieldDmablocknumShift = 0
	RegisterDmablocknumFieldDmablocknumMask  = 0x3f
)

// GetDmablocknum Dma-sha block number.
func (r *RegisterDmablocknumType) GetDmablocknum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmablocknumFieldDmablocknumMask) >> RegisterDmablocknumFieldDmablocknumShift)
}

// SetDmablocknum Dma-sha block number.
func (r *RegisterDmablocknumType) SetDmablocknum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmablocknumFieldDmablocknumMask)|(uint32(value)<<RegisterDmablocknumFieldDmablocknumShift))
}

// RegisterStartType Typical SHA configuration register 0.
type RegisterStartType uint32

func (r *RegisterStartType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStartType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStartType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStartType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStartType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStartFieldStartShift = 1
	RegisterStartFieldStartMask  = 0xfffffffe
)

// SetStart Reserved.
func (r *RegisterStartType) SetStart(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStartFieldStartMask)|(uint32(value)<<RegisterStartFieldStartShift))
}

// RegisterContinueType Typical SHA configuration register 1.
type RegisterContinueType uint32

func (r *RegisterContinueType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterContinueType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterContinueType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterContinueType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterContinueType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterContinueFieldContinueShift = 1
	RegisterContinueFieldContinueMask  = 0xfffffffe
)

// SetContinue Reserved.
func (r *RegisterContinueType) SetContinue(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterContinueFieldContinueMask)|(uint32(value)<<RegisterContinueFieldContinueShift))
}

// RegisterBusyType Busy register.
type RegisterBusyType uint32

func (r *RegisterBusyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBusyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBusyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBusyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBusyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBusyFieldStateShift = 0
	RegisterBusyFieldStateMask  = 0x1
)

// GetState Sha busy state. 1'b0: idle. 1'b1: busy.
func (r *RegisterBusyType) GetState() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusyFieldStateMask) != 0
}

// RegisterDmastartType DMA configuration register 1.
type RegisterDmastartType uint32

func (r *RegisterDmastartType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmastartType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterDmastartType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterDmastartType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterDmastartType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmastartFieldDmastartShift = 0
	RegisterDmastartFieldDmastartMask  = 0x1
)

// SetDmastart Start dma-sha.
//
// SetDmastart sets the field, leaving the other action fields of the register as they are.
func (r *RegisterDmastartType) SetDmastart() {
	volatile.StoreUint32((*uint32)(r), RegisterDmastartFieldDmastartMask)
}

// RegisterDmacontinueType DMA configuration register 2.
type RegisterDmacontinueType uint32

func (r *RegisterDmacontinueType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmacontinueType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterDmacontinueType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterDmacontinueType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterDmacontinueType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmacontinueFieldDmacontinueShift = 0
	RegisterDmacontinueFieldDmacontinueMask  = 0x1
)

// SetDmacontinue Continue dma-sha.
//
// SetDmacontinue sets the field, leaving the other action fields of the register as they are.
func (r *RegisterDmacontinueType) SetDmacontinue() {
	volatile.StoreUint32((*uint32)(r), RegisterDmacontinueFieldDmacontinueMask)
}

// RegisterClearirqType Interrupt clear register.
type RegisterClearirqType uint32

func (r *RegisterClearirqType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClearirqType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterClearirqType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterClearirqType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterClearirqType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClearirqFieldClearinterruptShift = 0
	RegisterClearirqFieldClearinterruptMask  = 0x1
)

// ClearClearinterrupt Clear sha interrupt.
//
// ClearClearinterrupt clears the field, leaving the other action fields of the register as they are.
func (r *RegisterClearirqType) ClearClearinterrupt() {
	volatile.StoreUint32((*uint32)(r), RegisterClearirqFieldClearinterruptMask)
}

// RegisterIrqenaType Interrupt enable register.
type RegisterIrqenaType uint32

func (r *RegisterIrqenaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIrqenaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIrqenaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIrqenaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIrqenaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIrqenaFieldInterruptenaShift = 0
	RegisterIrqenaFieldInterruptenaMask  = 0x1
)

// GetInterruptena Sha interrupt enable register. 1'b0: disable(default). 1'b1: enable.
func (r *RegisterIrqenaType) GetInterruptena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrqenaFieldInterruptenaMask) != 0
}

// SetInterruptena Sha interrupt enable register. 1'b0: disable(default). 1'b1: enable.
func (r *RegisterIrqenaType) SetInterruptena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrqenaFieldInterruptenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrqenaFieldInterruptenaMask)
	}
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
	RegisterDateFieldDateMask  = 0x3fffffff
)

// GetDate Sha date information/ sha version information.
func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}

// SetDate Sha date information/ sha version information.
func (r *RegisterDateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldDateMask)|(uint32(value)<<RegisterDateFieldDateShift))
}

// RegisterHmemType Sha H memory which contains intermediate hash or finial hash.
type RegisterHmemType uint32

func (r *RegisterHmemType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHmemType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHmemType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHmemType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHmemType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterMmemType Sha M memory which contains message.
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
