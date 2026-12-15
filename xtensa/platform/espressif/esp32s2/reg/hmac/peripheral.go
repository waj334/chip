//go:build xtensa && lx7 && esp32s2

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
	Wrmessage         [16]RegisterWrmessageType
	Rdresult          [8]RegisterRdresultType
	_                 [16]byte
	Setmessagepad     RegisterSetmessagepadType
	Oneblock          RegisterOneblockType
	Date              RegisterDateType
}

// RegisterSetstartType HMAC start control register
type RegisterSetstartType uint32

func (r *RegisterSetstartType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSetstartType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSetstartType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSetstartType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSetstartType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSetstartFieldSetstartShift = 0
	RegisterSetstartFieldSetstartMask  = 0x1
)

// SetSetstart Set this bit to enable HMAC.
func (r *RegisterSetstartType) SetSetstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetstartFieldSetstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetstartFieldSetstartMask)
	}
}

// RegisterSetparapurposeType HMAC parameter configuration register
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

// SetPurposeset Set hmac purpose.
func (r *RegisterSetparapurposeType) SetPurposeset(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSetparapurposeFieldPurposesetMask)|(uint32(value)<<RegisterSetparapurposeFieldPurposesetShift))
}

// RegisterSetparakeyType HMAC key configuration register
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

// SetKeyset Select hmac key.
func (r *RegisterSetparakeyType) SetKeyset(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSetparakeyFieldKeysetMask)|(uint32(value)<<RegisterSetparakeyFieldKeysetShift))
}

// RegisterSetparafinishType HMAC configuration completion register
type RegisterSetparafinishType uint32

func (r *RegisterSetparafinishType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSetparafinishType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSetparafinishType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSetparafinishType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSetparafinishType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSetparafinishFieldSetparaendShift = 0
	RegisterSetparafinishFieldSetparaendMask  = 0x1
)

// SetSetparaend Set this bit to finish HMAC configuration.
func (r *RegisterSetparafinishType) SetSetparaend(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetparafinishFieldSetparaendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetparafinishFieldSetparaendMask)
	}
}

// RegisterSetmessageoneType HMAC one message control register
type RegisterSetmessageoneType uint32

func (r *RegisterSetmessageoneType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSetmessageoneType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSetmessageoneType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSetmessageoneType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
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
func (r *RegisterSetmessageoneType) SetSettextone(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetmessageoneFieldSettextoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetmessageoneFieldSettextoneMask)
	}
}

// RegisterSetmessageingType HMAC message continue register
type RegisterSetmessageingType uint32

func (r *RegisterSetmessageingType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSetmessageingType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSetmessageingType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSetmessageingType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSetmessageingType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSetmessageingFieldSettextingShift = 0
	RegisterSetmessageingFieldSettextingMask  = 0x1
)

// SetSettexting Set this bit to show there are still some message blocks to be processed.
func (r *RegisterSetmessageingType) SetSettexting(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetmessageingFieldSettextingMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetmessageingFieldSettextingMask)
	}
}

// RegisterSetmessageendType HMAC message end register
type RegisterSetmessageendType uint32

func (r *RegisterSetmessageendType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSetmessageendType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSetmessageendType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSetmessageendType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSetmessageendType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSetmessageendFieldSettextendShift = 0
	RegisterSetmessageendFieldSettextendMask  = 0x1
)

// SetSettextend Set this bit to start hardware padding.
func (r *RegisterSetmessageendType) SetSettextend(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetmessageendFieldSettextendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetmessageendFieldSettextendMask)
	}
}

// RegisterSetresultfinishType HMAC read result completion register
type RegisterSetresultfinishType uint32

func (r *RegisterSetresultfinishType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSetresultfinishType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSetresultfinishType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSetresultfinishType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSetresultfinishType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSetresultfinishFieldSetresultendShift = 0
	RegisterSetresultfinishFieldSetresultendMask  = 0x1
)

// SetSetresultend Set this bit to end upstream and clear the calculation result.
func (r *RegisterSetresultfinishType) SetSetresultend(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetresultfinishFieldSetresultendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetresultfinishFieldSetresultendMask)
	}
}

// RegisterSetinvalidatejtagType Invalidate JTAG result register
type RegisterSetinvalidatejtagType uint32

func (r *RegisterSetinvalidatejtagType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSetinvalidatejtagType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSetinvalidatejtagType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSetinvalidatejtagType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSetinvalidatejtagType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSetinvalidatejtagFieldSetinvalidatejtagShift = 0
	RegisterSetinvalidatejtagFieldSetinvalidatejtagMask  = 0x1
)

// SetSetinvalidatejtag Set this bit to clear calculation results in JTAG re-enable function under downstream mode.
func (r *RegisterSetinvalidatejtagType) SetSetinvalidatejtag(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetinvalidatejtagFieldSetinvalidatejtagMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetinvalidatejtagFieldSetinvalidatejtagMask)
	}
}

// RegisterSetinvalidatedsType Invalidate digital signature result register
type RegisterSetinvalidatedsType uint32

func (r *RegisterSetinvalidatedsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSetinvalidatedsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSetinvalidatedsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSetinvalidatedsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSetinvalidatedsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSetinvalidatedsFieldSetinvalidatedsShift = 0
	RegisterSetinvalidatedsFieldSetinvalidatedsMask  = 0x1
)

// SetSetinvalidateds Set this bit to clear calculation results in DS function under downstream mode.
func (r *RegisterSetinvalidatedsType) SetSetinvalidateds(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetinvalidatedsFieldSetinvalidatedsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetinvalidatedsFieldSetinvalidatedsMask)
	}
}

// RegisterQueryerrorType The matching result between key and purpose user configured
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

// GetQuerycheck Hmac error status. 0: hmac key and purpose match. 1: error.
func (r *RegisterQueryerrorType) GetQuerycheck() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterQueryerrorFieldQuerycheckMask) != 0
}

// RegisterQuerybusyType The busy state of HMAC module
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

// GetBusystate The state of Hmac. 1'b0: idle. 1'b1: busy.
func (r *RegisterQuerybusyType) GetBusystate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterQuerybusyFieldBusystateMask) != 0
}

// RegisterWrmessageType Message register %s
type RegisterWrmessageType uint32

func (r *RegisterWrmessageType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWrmessageType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWrmessageType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWrmessageType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWrmessageType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWrmessageFieldWdataShift = 0
	RegisterWrmessageFieldWdataMask  = 0xffffffff
)

// SetWdata Store the %sth 32-bit of message.
func (r *RegisterWrmessageType) SetWdata(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWrmessageFieldWdataMask)|(uint32(value)<<RegisterWrmessageFieldWdataShift))
}

// RegisterRdresultType Hash result register %s
type RegisterRdresultType uint32

func (r *RegisterRdresultType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdresultType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdresultType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdresultType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdresultType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdresultFieldRdataShift = 0
	RegisterRdresultFieldRdataMask  = 0xffffffff
)

// GetRdata Read the %sth 32-bit of hash result.
func (r *RegisterRdresultType) GetRdata() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdresultFieldRdataMask) >> RegisterRdresultFieldRdataShift)
}

// RegisterSetmessagepadType Software padding register
type RegisterSetmessagepadType uint32

func (r *RegisterSetmessagepadType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSetmessagepadType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSetmessagepadType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSetmessagepadType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSetmessagepadType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSetmessagepadFieldSettextpadShift = 0
	RegisterSetmessagepadFieldSettextpadMask  = 0x1
)

// SetSettextpad Set this bit to let software do padding job.
func (r *RegisterSetmessagepadType) SetSettextpad(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetmessagepadFieldSettextpadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetmessagepadFieldSettextpadMask)
	}
}

// RegisterOneblockType One block message register.
type RegisterOneblockType uint32

func (r *RegisterOneblockType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOneblockType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOneblockType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOneblockType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOneblockType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOneblockFieldSetoneblockShift = 0
	RegisterOneblockFieldSetoneblockMask  = 0x1
)

// SetSetoneblock Set this bit to show no padding is required.
func (r *RegisterOneblockType) SetSetoneblock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOneblockFieldSetoneblockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOneblockFieldSetoneblockMask)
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
