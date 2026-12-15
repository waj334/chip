//go:build xtensa && lx7 && esp32s2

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
	Intclear    RegisterIntclearType
	Intena      RegisterIntenaType
	Date        RegisterDateType
	_           [16]byte
	Hmem        [16]RegisterHmemType
	Mmem        [32]RegisterMmemType
}

// RegisterModeType Defines the algorithm of SHA accelerator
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

// GetMode Defines the SHA algorithm.
func (r *RegisterModeType) GetMode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterModeFieldModeMask) >> RegisterModeFieldModeShift)
}

// SetMode Defines the SHA algorithm.
func (r *RegisterModeType) SetMode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterModeFieldModeMask)|(uint32(value)<<RegisterModeFieldModeShift))
}

// RegisterTstringType String content register for calculating initial Hash Value (only effective for SHA-512/t)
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

// GetTstring Defines t_string for calculating the initial Hash value for SHA-512/t.
func (r *RegisterTstringType) GetTstring() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTstringFieldTstringMask) >> RegisterTstringFieldTstringShift)
}

// SetTstring Defines t_string for calculating the initial Hash value for SHA-512/t.
func (r *RegisterTstringType) SetTstring(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTstringFieldTstringMask)|(uint32(value)<<RegisterTstringFieldTstringShift))
}

// RegisterTlengthType String length register for calculating initial Hash Value (only effective for SHA-512/t)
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

// GetTlength Defines t_length for calculating the initial Hash value for SHA-512/t.
func (r *RegisterTlengthType) GetTlength() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTlengthFieldTlengthMask) >> RegisterTlengthFieldTlengthShift)
}

// SetTlength Defines t_length for calculating the initial Hash value for SHA-512/t.
func (r *RegisterTlengthType) SetTlength(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTlengthFieldTlengthMask)|(uint32(value)<<RegisterTlengthFieldTlengthShift))
}

// RegisterDmablocknumType Block number register (only effective for DMA-SHA)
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

// GetDmablocknum Defines the DMA-SHA block number.
func (r *RegisterDmablocknumType) GetDmablocknum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmablocknumFieldDmablocknumMask) >> RegisterDmablocknumFieldDmablocknumShift)
}

// SetDmablocknum Defines the DMA-SHA block number.
func (r *RegisterDmablocknumType) SetDmablocknum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmablocknumFieldDmablocknumMask)|(uint32(value)<<RegisterDmablocknumFieldDmablocknumShift))
}

// RegisterStartType Starts the SHA accelerator for Typical SHA operation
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
	RegisterStartFieldStartShift = 0
	RegisterStartFieldStartMask  = 0x1
)

// SetStart Write 1 to start Typical SHA calculation.
func (r *RegisterStartType) SetStart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterStartFieldStartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterStartFieldStartMask)
	}
}

// RegisterContinueType Continues SHA operation (only effective in Typical SHA mode)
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
	RegisterContinueFieldContinueopShift = 0
	RegisterContinueFieldContinueopMask  = 0x1
)

// SetContinueop Write 1 to continue Typical SHA calculation.
func (r *RegisterContinueType) SetContinueop(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterContinueFieldContinueopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterContinueFieldContinueopMask)
	}
}

// RegisterBusyType Indicates if SHA Accelerator is busy or not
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

// GetState Indicates the states of SHA accelerator. 1'h0: idle 1'h1: busy
func (r *RegisterBusyType) GetState() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusyFieldStateMask) != 0
}

// RegisterDmastartType Starts the SHA accelerator for DMA-SHA operation
type RegisterDmastartType uint32

func (r *RegisterDmastartType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmastartType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmastartType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmastartType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmastartType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmastartFieldDmastartShift = 0
	RegisterDmastartFieldDmastartMask  = 0x1
)

// SetDmastart Write 1 to start DMA-SHA calculation.
func (r *RegisterDmastartType) SetDmastart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmastartFieldDmastartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmastartFieldDmastartMask)
	}
}

// RegisterDmacontinueType Continues SHA operation (only effective in DMA-SHA mode)
type RegisterDmacontinueType uint32

func (r *RegisterDmacontinueType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmacontinueType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmacontinueType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmacontinueType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmacontinueType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmacontinueFieldDmacontinueShift = 0
	RegisterDmacontinueFieldDmacontinueMask  = 0x1
)

// SetDmacontinue Write 1 to continue DMA-SHA calculation.
func (r *RegisterDmacontinueType) SetDmacontinue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmacontinueFieldDmacontinueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmacontinueFieldDmacontinueMask)
	}
}

// RegisterIntclearType DMA-SHA interrupt clear register
type RegisterIntclearType uint32

func (r *RegisterIntclearType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntclearType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntclearType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntclearType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntclearType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntclearFieldClearinterruptShift = 0
	RegisterIntclearFieldClearinterruptMask  = 0x1
)

// SetClearinterrupt Clears DMA-SHA interrupt.
func (r *RegisterIntclearType) SetClearinterrupt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclearFieldClearinterruptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclearFieldClearinterruptMask)
	}
}

// RegisterIntenaType DMA-SHA interrupt enable register
type RegisterIntenaType uint32

func (r *RegisterIntenaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntenaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntenaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntenaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntenaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntenaFieldInterruptenaShift = 0
	RegisterIntenaFieldInterruptenaMask  = 0x1
)

// GetInterruptena Enables DMA-SHA interrupt.
func (r *RegisterIntenaType) GetInterruptena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldInterruptenaMask) != 0
}

// SetInterruptena Enables DMA-SHA interrupt.
func (r *RegisterIntenaType) SetInterruptena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldInterruptenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldInterruptenaMask)
	}
}

// RegisterDateType Version control register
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

// GetDate Version control register.
func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}

// SetDate Version control register.
func (r *RegisterDateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldDateMask)|(uint32(value)<<RegisterDateFieldDateShift))
}

// RegisterHmemType Hash value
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

const (
	RegisterHmemFieldHShift = 0
	RegisterHmemFieldHMask  = 0xffffffff
)

// GetH Stores the %sth 32-bit piece of the Hash value.
func (r *RegisterHmemType) GetH() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHmemFieldHMask) >> RegisterHmemFieldHShift)
}

// SetH Stores the %sth 32-bit piece of the Hash value.
func (r *RegisterHmemType) SetH(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHmemFieldHMask)|(uint32(value)<<RegisterHmemFieldHShift))
}

// RegisterMmemType Message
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

const (
	RegisterMmemFieldMShift = 0
	RegisterMmemFieldMMask  = 0xffffffff
)

// GetM Stores the %sth 32-bit piece of the message.
func (r *RegisterMmemType) GetM() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterMmemFieldMMask) >> RegisterMmemFieldMShift)
}

// SetM Stores the %sth 32-bit piece of the message.
func (r *RegisterMmemType) SetM(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMmemFieldMMask)|(uint32(value)<<RegisterMmemFieldMShift))
}
