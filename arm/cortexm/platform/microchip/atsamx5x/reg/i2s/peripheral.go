//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && (atsame54p20a || atsamd51g18a || atsamd51g19a || atsamd51j18a || atsamd51j19a || atsamd51j20a || atsamd51n19a || atsamd51n20a || atsamd51p19a || atsamd51p20a || atsame51g18a || atsame51g19a || atsame51j18a || atsame51j19a || atsame51j20a || atsame51n19a || atsame51n20a || atsame53j18a || atsame53j19a || atsame53j20a || atsame53n19a || atsame53n20a || atsame54n19a || atsame54n20a || atsame54p19a)

package i2s

import (
	"runtime"
	"unsafe"
	"volatile"
)

var (
	I2s = (*_i2s)(unsafe.Pointer(uintptr(0x43002800)))
)

type _i2s struct {
	Ctrla    RegisterCtrlaType
	_        [3]byte
	Clkctrl  [2]RegisterClkctrlType
	Intenclr RegisterIntenclrType
	_        [2]byte
	Intenset RegisterIntensetType
	_        [2]byte
	Intflag  RegisterIntflagType
	_        [2]byte
	Syncbusy RegisterSyncbusyType
	_        [6]byte
	Txctrl   RegisterTxctrlType
	Rxctrl   RegisterRxctrlType
	_        [8]byte
	Txdata   RegisterTxdataType
	Rxdata   RegisterRxdataType
}

// RegisterCtrlaType Control A
type RegisterCtrlaType uint8

// Load reads the register. A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

// Store writes value without waiting for the write to complete: see
// StoreAndWait.
func (r *RegisterCtrlaType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
// It waits for the write to complete.
func (r *RegisterCtrlaType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x3e)|mask)
	r.WaitWrite()
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
// It waits for the write to complete.
func (r *RegisterCtrlaType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x3e)&^mask)
	r.WaitWrite()
}

func (r *RegisterCtrlaType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterCtrlaFieldSwrstShift = 0
	RegisterCtrlaFieldSwrstMask  = 0x1
)

// GetSwrst Software Reset
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetSwrst() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlaFieldSwrstMask) != 0
}

// SetSwrst Software Reset
//
// The setter waits for the write to complete (see WaitWrite).
//
// SetSwrst sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrlaType) SetSwrst() {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x3e)|RegisterCtrlaFieldSwrstMask)
	r.WaitWrite()
}

const (
	RegisterCtrlaFieldEnableShift = 1
	RegisterCtrlaFieldEnableMask  = 0x2
)

// GetEnable Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetEnable() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlaFieldEnableMask) != 0
}

// SetEnable Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetEnable(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x3c)|RegisterCtrlaFieldEnableMask)
		r.WaitWrite()
	} else {
		volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x3c)&^RegisterCtrlaFieldEnableMask)
		r.WaitWrite()
	}
}

const (
	RegisterCtrlaFieldCken0Shift = 2
	RegisterCtrlaFieldCken0Mask  = 0x4
)

// GetCken0 Clock Unit 0 Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetCken0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlaFieldCken0Mask) != 0
}

// SetCken0 Clock Unit 0 Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetCken0(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x3a)|RegisterCtrlaFieldCken0Mask)
		r.WaitWrite()
	} else {
		volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x3a)&^RegisterCtrlaFieldCken0Mask)
		r.WaitWrite()
	}
}

const (
	RegisterCtrlaFieldCken1Shift = 3
	RegisterCtrlaFieldCken1Mask  = 0x8
)

// GetCken1 Clock Unit 1 Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetCken1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlaFieldCken1Mask) != 0
}

// SetCken1 Clock Unit 1 Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetCken1(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x36)|RegisterCtrlaFieldCken1Mask)
		r.WaitWrite()
	} else {
		volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x36)&^RegisterCtrlaFieldCken1Mask)
		r.WaitWrite()
	}
}

const (
	RegisterCtrlaFieldTxenShift = 4
	RegisterCtrlaFieldTxenMask  = 0x10
)

// GetTxen Tx Serializer Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetTxen() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlaFieldTxenMask) != 0
}

// SetTxen Tx Serializer Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetTxen(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x2e)|RegisterCtrlaFieldTxenMask)
		r.WaitWrite()
	} else {
		volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x2e)&^RegisterCtrlaFieldTxenMask)
		r.WaitWrite()
	}
}

const (
	RegisterCtrlaFieldRxenShift = 5
	RegisterCtrlaFieldRxenMask  = 0x20
)

// GetRxen Rx Serializer Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetRxen() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlaFieldRxenMask) != 0
}

// SetRxen Rx Serializer Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetRxen(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x1e)|RegisterCtrlaFieldRxenMask)
		r.WaitWrite()
	} else {
		volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x1e)&^RegisterCtrlaFieldRxenMask)
		r.WaitWrite()
	}
}

// RegisterCtrlaValue is a whole value of the CTRLA register, built with the With
// methods and written with StoreValue. Build values in it rather than
// in a variable of the register type: the register's setters wait on its
// write-synchronization flag, which only the register itself has.
type RegisterCtrlaValue uint8

// LoadValue reads the register. A read may be stale while a write is in
// progress (see WriteComplete).
func (r *RegisterCtrlaType) LoadValue() RegisterCtrlaValue {
	return RegisterCtrlaValue(volatile.LoadUint8((*uint8)(r)))
}

// StoreValue writes v to the register in one store and waits for the
// write to complete (see WaitWrite).
func (r *RegisterCtrlaType) StoreValue(v RegisterCtrlaValue) {
	volatile.StoreUint8((*uint8)(r), uint8(v))
	r.WaitWrite()
}

// GetSwrst returns the SWRST field of v.
func (v RegisterCtrlaValue) GetSwrst() bool {
	return v&RegisterCtrlaFieldSwrstMask != 0
}

// WithSwrst returns v with the SWRST field set to value.
func (v RegisterCtrlaValue) WithSwrst(value bool) RegisterCtrlaValue {
	if value {
		return v | RegisterCtrlaFieldSwrstMask
	}
	return v &^ RegisterCtrlaFieldSwrstMask
}

// GetEnable returns the ENABLE field of v.
func (v RegisterCtrlaValue) GetEnable() bool {
	return v&RegisterCtrlaFieldEnableMask != 0
}

// WithEnable returns v with the ENABLE field set to value.
func (v RegisterCtrlaValue) WithEnable(value bool) RegisterCtrlaValue {
	if value {
		return v | RegisterCtrlaFieldEnableMask
	}
	return v &^ RegisterCtrlaFieldEnableMask
}

// GetCken0 returns the CKEN0 field of v.
func (v RegisterCtrlaValue) GetCken0() bool {
	return v&RegisterCtrlaFieldCken0Mask != 0
}

// WithCken0 returns v with the CKEN0 field set to value.
func (v RegisterCtrlaValue) WithCken0(value bool) RegisterCtrlaValue {
	if value {
		return v | RegisterCtrlaFieldCken0Mask
	}
	return v &^ RegisterCtrlaFieldCken0Mask
}

// GetCken1 returns the CKEN1 field of v.
func (v RegisterCtrlaValue) GetCken1() bool {
	return v&RegisterCtrlaFieldCken1Mask != 0
}

// WithCken1 returns v with the CKEN1 field set to value.
func (v RegisterCtrlaValue) WithCken1(value bool) RegisterCtrlaValue {
	if value {
		return v | RegisterCtrlaFieldCken1Mask
	}
	return v &^ RegisterCtrlaFieldCken1Mask
}

// GetTxen returns the TXEN field of v.
func (v RegisterCtrlaValue) GetTxen() bool {
	return v&RegisterCtrlaFieldTxenMask != 0
}

// WithTxen returns v with the TXEN field set to value.
func (v RegisterCtrlaValue) WithTxen(value bool) RegisterCtrlaValue {
	if value {
		return v | RegisterCtrlaFieldTxenMask
	}
	return v &^ RegisterCtrlaFieldTxenMask
}

// GetRxen returns the RXEN field of v.
func (v RegisterCtrlaValue) GetRxen() bool {
	return v&RegisterCtrlaFieldRxenMask != 0
}

// WithRxen returns v with the RXEN field set to value.
func (v RegisterCtrlaValue) WithRxen(value bool) RegisterCtrlaValue {
	if value {
		return v | RegisterCtrlaFieldRxenMask
	}
	return v &^ RegisterCtrlaFieldRxenMask
}

// WriteComplete reports whether the last write to the register has
// completed: SYNCBUSY.{SWRST, ENABLE, CKEN0, CKEN1, TXEN, RXEN} are clear. Until then the register must not be written
// again, and a read may return a stale value.
func (r *RegisterCtrlaType) WriteComplete() bool {
	return volatile.LoadUint16((*uint16)(unsafe.Add(unsafe.Pointer(r), 24)))&0x3f == 0
}

// WaitWrite waits, yielding, until the last write to the register has
// completed (SYNCBUSY.{SWRST, ENABLE, CKEN0, CKEN1, TXEN, RXEN} are clear). It does not time out: the peripheral's
// clock must be running.
func (r *RegisterCtrlaType) WaitWrite() {
	for !(volatile.LoadUint16((*uint16)(unsafe.Add(unsafe.Pointer(r), 24)))&0x3f == 0) {
		runtime.Gosched()
	}
}

// StoreAndWait stores value, then waits for the write to complete (see
// WaitWrite).
func (r *RegisterCtrlaType) StoreAndWait(value uint8) {
	r.Store(value)
	r.WaitWrite()
}

// RegisterClkctrlType Clock Unit n Control
type RegisterClkctrlType uint32

func (r *RegisterClkctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClkctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClkctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClkctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClkctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterClkctrlFieldSlotsizeEnumType uint8

const (
	// RegisterClkctrlFieldSlotsizeEnumV_8 8-bit Slot for Clock Unit n
	RegisterClkctrlFieldSlotsizeEnumV_8 RegisterClkctrlFieldSlotsizeEnumType = 0x0

	// RegisterClkctrlFieldSlotsizeEnumV_16 16-bit Slot for Clock Unit n
	RegisterClkctrlFieldSlotsizeEnumV_16 RegisterClkctrlFieldSlotsizeEnumType = 0x1

	// RegisterClkctrlFieldSlotsizeEnumV_24 24-bit Slot for Clock Unit n
	RegisterClkctrlFieldSlotsizeEnumV_24 RegisterClkctrlFieldSlotsizeEnumType = 0x2

	// RegisterClkctrlFieldSlotsizeEnumV_32 32-bit Slot for Clock Unit n
	RegisterClkctrlFieldSlotsizeEnumV_32 RegisterClkctrlFieldSlotsizeEnumType = 0x3

	RegisterClkctrlFieldSlotsizeShift = 0
	RegisterClkctrlFieldSlotsizeMask  = 0x3
)

// GetSlotsize Slot Size
func (r *RegisterClkctrlType) GetSlotsize() RegisterClkctrlFieldSlotsizeEnumType {
	return RegisterClkctrlFieldSlotsizeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterClkctrlFieldSlotsizeMask) >> RegisterClkctrlFieldSlotsizeShift)
}

// SetSlotsize Slot Size
func (r *RegisterClkctrlType) SetSlotsize(value RegisterClkctrlFieldSlotsizeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkctrlFieldSlotsizeMask)|(uint32(value)<<RegisterClkctrlFieldSlotsizeShift))
}

const (
	RegisterClkctrlFieldNbslotsShift = 2
	RegisterClkctrlFieldNbslotsMask  = 0x1c
)

// GetNbslots Number of Slots in Frame
func (r *RegisterClkctrlType) GetNbslots() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkctrlFieldNbslotsMask) >> RegisterClkctrlFieldNbslotsShift)
}

// SetNbslots Number of Slots in Frame
func (r *RegisterClkctrlType) SetNbslots(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkctrlFieldNbslotsMask)|(uint32(value)<<RegisterClkctrlFieldNbslotsShift))
}

type RegisterClkctrlFieldFswidthEnumType uint8

const (
	// RegisterClkctrlFieldFswidthEnumSlot Frame Sync Pulse is 1 Slot wide (default for I2S protocol)
	RegisterClkctrlFieldFswidthEnumSlot RegisterClkctrlFieldFswidthEnumType = 0x0

	// RegisterClkctrlFieldFswidthEnumHalf Frame Sync Pulse is half a Frame wide
	RegisterClkctrlFieldFswidthEnumHalf RegisterClkctrlFieldFswidthEnumType = 0x1

	// RegisterClkctrlFieldFswidthEnumBit Frame Sync Pulse is 1 Bit wide
	RegisterClkctrlFieldFswidthEnumBit RegisterClkctrlFieldFswidthEnumType = 0x2

	// RegisterClkctrlFieldFswidthEnumBurst Clock Unit n operates in Burst mode, with a 1-bit wide Frame Sync pulse per Data sample, only when Data transfer is requested
	RegisterClkctrlFieldFswidthEnumBurst RegisterClkctrlFieldFswidthEnumType = 0x3

	RegisterClkctrlFieldFswidthShift = 5
	RegisterClkctrlFieldFswidthMask  = 0x60
)

// GetFswidth Frame Sync Width
func (r *RegisterClkctrlType) GetFswidth() RegisterClkctrlFieldFswidthEnumType {
	return RegisterClkctrlFieldFswidthEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterClkctrlFieldFswidthMask) >> RegisterClkctrlFieldFswidthShift)
}

// SetFswidth Frame Sync Width
func (r *RegisterClkctrlType) SetFswidth(value RegisterClkctrlFieldFswidthEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkctrlFieldFswidthMask)|(uint32(value)<<RegisterClkctrlFieldFswidthShift))
}

type RegisterClkctrlFieldBitdelayEnumType bool

const (
	// RegisterClkctrlFieldBitdelayEnumLj Left Justified (0 Bit Delay)
	RegisterClkctrlFieldBitdelayEnumLj RegisterClkctrlFieldBitdelayEnumType = false

	// RegisterClkctrlFieldBitdelayEnumI2s I2S (1 Bit Delay)
	RegisterClkctrlFieldBitdelayEnumI2s RegisterClkctrlFieldBitdelayEnumType = true

	RegisterClkctrlFieldBitdelayShift = 7
	RegisterClkctrlFieldBitdelayMask  = 0x80
)

// GetBitdelay Data Delay from Frame Sync
func (r *RegisterClkctrlType) GetBitdelay() RegisterClkctrlFieldBitdelayEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkctrlFieldBitdelayMask) != 0
}

// SetBitdelay Data Delay from Frame Sync
func (r *RegisterClkctrlType) SetBitdelay(value RegisterClkctrlFieldBitdelayEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkctrlFieldBitdelayMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkctrlFieldBitdelayMask)
	}
}

type RegisterClkctrlFieldFsselEnumType bool

const (
	// RegisterClkctrlFieldFsselEnumSckdiv Divided Serial Clock n is used as Frame Sync n source
	RegisterClkctrlFieldFsselEnumSckdiv RegisterClkctrlFieldFsselEnumType = false

	// RegisterClkctrlFieldFsselEnumFspin FSn input pin is used as Frame Sync n source
	RegisterClkctrlFieldFsselEnumFspin RegisterClkctrlFieldFsselEnumType = true

	RegisterClkctrlFieldFsselShift = 8
	RegisterClkctrlFieldFsselMask  = 0x100
)

// GetFssel Frame Sync Select
func (r *RegisterClkctrlType) GetFssel() RegisterClkctrlFieldFsselEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkctrlFieldFsselMask) != 0
}

// SetFssel Frame Sync Select
func (r *RegisterClkctrlType) SetFssel(value RegisterClkctrlFieldFsselEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkctrlFieldFsselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkctrlFieldFsselMask)
	}
}

const (
	RegisterClkctrlFieldFsinvShift = 9
	RegisterClkctrlFieldFsinvMask  = 0x200
)

// GetFsinv Frame Sync Invert
func (r *RegisterClkctrlType) GetFsinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkctrlFieldFsinvMask) != 0
}

// SetFsinv Frame Sync Invert
func (r *RegisterClkctrlType) SetFsinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkctrlFieldFsinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkctrlFieldFsinvMask)
	}
}

const (
	RegisterClkctrlFieldFsoutinvShift = 10
	RegisterClkctrlFieldFsoutinvMask  = 0x400
)

// GetFsoutinv Frame Sync Output Invert
func (r *RegisterClkctrlType) GetFsoutinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkctrlFieldFsoutinvMask) != 0
}

// SetFsoutinv Frame Sync Output Invert
func (r *RegisterClkctrlType) SetFsoutinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkctrlFieldFsoutinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkctrlFieldFsoutinvMask)
	}
}

type RegisterClkctrlFieldSckselEnumType bool

const (
	// RegisterClkctrlFieldSckselEnumMckdiv Divided Master Clock n is used as Serial Clock n source
	RegisterClkctrlFieldSckselEnumMckdiv RegisterClkctrlFieldSckselEnumType = false

	// RegisterClkctrlFieldSckselEnumSckpin SCKn input pin is used as Serial Clock n source
	RegisterClkctrlFieldSckselEnumSckpin RegisterClkctrlFieldSckselEnumType = true

	RegisterClkctrlFieldSckselShift = 11
	RegisterClkctrlFieldSckselMask  = 0x800
)

// GetScksel Serial Clock Select
func (r *RegisterClkctrlType) GetScksel() RegisterClkctrlFieldSckselEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkctrlFieldSckselMask) != 0
}

// SetScksel Serial Clock Select
func (r *RegisterClkctrlType) SetScksel(value RegisterClkctrlFieldSckselEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkctrlFieldSckselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkctrlFieldSckselMask)
	}
}

const (
	RegisterClkctrlFieldSckoutinvShift = 12
	RegisterClkctrlFieldSckoutinvMask  = 0x1000
)

// GetSckoutinv Serial Clock Output Invert
func (r *RegisterClkctrlType) GetSckoutinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkctrlFieldSckoutinvMask) != 0
}

// SetSckoutinv Serial Clock Output Invert
func (r *RegisterClkctrlType) SetSckoutinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkctrlFieldSckoutinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkctrlFieldSckoutinvMask)
	}
}

type RegisterClkctrlFieldMckselEnumType bool

const (
	// RegisterClkctrlFieldMckselEnumGclk GCLK_I2S_n is used as Master Clock n source
	RegisterClkctrlFieldMckselEnumGclk RegisterClkctrlFieldMckselEnumType = false

	// RegisterClkctrlFieldMckselEnumMckpin MCKn input pin is used as Master Clock n source
	RegisterClkctrlFieldMckselEnumMckpin RegisterClkctrlFieldMckselEnumType = true

	RegisterClkctrlFieldMckselShift = 13
	RegisterClkctrlFieldMckselMask  = 0x2000
)

// GetMcksel Master Clock Select
func (r *RegisterClkctrlType) GetMcksel() RegisterClkctrlFieldMckselEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkctrlFieldMckselMask) != 0
}

// SetMcksel Master Clock Select
func (r *RegisterClkctrlType) SetMcksel(value RegisterClkctrlFieldMckselEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkctrlFieldMckselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkctrlFieldMckselMask)
	}
}

const (
	RegisterClkctrlFieldMckenShift = 14
	RegisterClkctrlFieldMckenMask  = 0x4000
)

// GetMcken Master Clock Enable
func (r *RegisterClkctrlType) GetMcken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkctrlFieldMckenMask) != 0
}

// SetMcken Master Clock Enable
func (r *RegisterClkctrlType) SetMcken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkctrlFieldMckenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkctrlFieldMckenMask)
	}
}

const (
	RegisterClkctrlFieldMckoutinvShift = 15
	RegisterClkctrlFieldMckoutinvMask  = 0x8000
)

// GetMckoutinv Master Clock Output Invert
func (r *RegisterClkctrlType) GetMckoutinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkctrlFieldMckoutinvMask) != 0
}

// SetMckoutinv Master Clock Output Invert
func (r *RegisterClkctrlType) SetMckoutinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkctrlFieldMckoutinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkctrlFieldMckoutinvMask)
	}
}

const (
	RegisterClkctrlFieldMckdivShift = 16
	RegisterClkctrlFieldMckdivMask  = 0x3f0000
)

// GetMckdiv Master Clock Division Factor
func (r *RegisterClkctrlType) GetMckdiv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkctrlFieldMckdivMask) >> RegisterClkctrlFieldMckdivShift)
}

// SetMckdiv Master Clock Division Factor
func (r *RegisterClkctrlType) SetMckdiv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkctrlFieldMckdivMask)|(uint32(value)<<RegisterClkctrlFieldMckdivShift))
}

const (
	RegisterClkctrlFieldMckoutdivShift = 24
	RegisterClkctrlFieldMckoutdivMask  = 0x3f000000
)

// GetMckoutdiv Master Clock Output Division Factor
func (r *RegisterClkctrlType) GetMckoutdiv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkctrlFieldMckoutdivMask) >> RegisterClkctrlFieldMckoutdivShift)
}

// SetMckoutdiv Master Clock Output Division Factor
func (r *RegisterClkctrlType) SetMckoutdiv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkctrlFieldMckoutdivMask)|(uint32(value)<<RegisterClkctrlFieldMckoutdivShift))
}

// RegisterIntenclrType Interrupt Enable Clear
type RegisterIntenclrType uint16

func (r *RegisterIntenclrType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterIntenclrType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntenclrType) StoreBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntenclrType) ClearBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), 0)
}

func (r *RegisterIntenclrType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterIntenclrFieldRxrdy0Shift = 0
	RegisterIntenclrFieldRxrdy0Mask  = 0x1
)

// GetRxrdy0 Receive Ready 0 Interrupt Enable
func (r *RegisterIntenclrType) GetRxrdy0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldRxrdy0Mask) != 0
}

// ClearRxrdy0 Receive Ready 0 Interrupt Enable
//
// ClearRxrdy0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearRxrdy0() {
	volatile.StoreUint16((*uint16)(r), RegisterIntenclrFieldRxrdy0Mask)
}

const (
	RegisterIntenclrFieldRxrdy1Shift = 1
	RegisterIntenclrFieldRxrdy1Mask  = 0x2
)

// GetRxrdy1 Receive Ready 1 Interrupt Enable
func (r *RegisterIntenclrType) GetRxrdy1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldRxrdy1Mask) != 0
}

// ClearRxrdy1 Receive Ready 1 Interrupt Enable
//
// ClearRxrdy1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearRxrdy1() {
	volatile.StoreUint16((*uint16)(r), RegisterIntenclrFieldRxrdy1Mask)
}

const (
	RegisterIntenclrFieldRxor0Shift = 4
	RegisterIntenclrFieldRxor0Mask  = 0x10
)

// GetRxor0 Receive Overrun 0 Interrupt Enable
func (r *RegisterIntenclrType) GetRxor0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldRxor0Mask) != 0
}

// ClearRxor0 Receive Overrun 0 Interrupt Enable
//
// ClearRxor0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearRxor0() {
	volatile.StoreUint16((*uint16)(r), RegisterIntenclrFieldRxor0Mask)
}

const (
	RegisterIntenclrFieldRxor1Shift = 5
	RegisterIntenclrFieldRxor1Mask  = 0x20
)

// GetRxor1 Receive Overrun 1 Interrupt Enable
func (r *RegisterIntenclrType) GetRxor1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldRxor1Mask) != 0
}

// ClearRxor1 Receive Overrun 1 Interrupt Enable
//
// ClearRxor1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearRxor1() {
	volatile.StoreUint16((*uint16)(r), RegisterIntenclrFieldRxor1Mask)
}

const (
	RegisterIntenclrFieldTxrdy0Shift = 8
	RegisterIntenclrFieldTxrdy0Mask  = 0x100
)

// GetTxrdy0 Transmit Ready 0 Interrupt Enable
func (r *RegisterIntenclrType) GetTxrdy0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldTxrdy0Mask) != 0
}

// ClearTxrdy0 Transmit Ready 0 Interrupt Enable
//
// ClearTxrdy0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearTxrdy0() {
	volatile.StoreUint16((*uint16)(r), RegisterIntenclrFieldTxrdy0Mask)
}

const (
	RegisterIntenclrFieldTxrdy1Shift = 9
	RegisterIntenclrFieldTxrdy1Mask  = 0x200
)

// GetTxrdy1 Transmit Ready 1 Interrupt Enable
func (r *RegisterIntenclrType) GetTxrdy1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldTxrdy1Mask) != 0
}

// ClearTxrdy1 Transmit Ready 1 Interrupt Enable
//
// ClearTxrdy1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearTxrdy1() {
	volatile.StoreUint16((*uint16)(r), RegisterIntenclrFieldTxrdy1Mask)
}

const (
	RegisterIntenclrFieldTxur0Shift = 12
	RegisterIntenclrFieldTxur0Mask  = 0x1000
)

// GetTxur0 Transmit Underrun 0 Interrupt Enable
func (r *RegisterIntenclrType) GetTxur0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldTxur0Mask) != 0
}

// ClearTxur0 Transmit Underrun 0 Interrupt Enable
//
// ClearTxur0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearTxur0() {
	volatile.StoreUint16((*uint16)(r), RegisterIntenclrFieldTxur0Mask)
}

const (
	RegisterIntenclrFieldTxur1Shift = 13
	RegisterIntenclrFieldTxur1Mask  = 0x2000
)

// GetTxur1 Transmit Underrun 1 Interrupt Enable
func (r *RegisterIntenclrType) GetTxur1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldTxur1Mask) != 0
}

// ClearTxur1 Transmit Underrun 1 Interrupt Enable
//
// ClearTxur1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearTxur1() {
	volatile.StoreUint16((*uint16)(r), RegisterIntenclrFieldTxur1Mask)
}

// RegisterIntensetType Interrupt Enable Set
type RegisterIntensetType uint16

func (r *RegisterIntensetType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterIntensetType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntensetType) StoreBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntensetType) ClearBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), 0)
}

func (r *RegisterIntensetType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterIntensetFieldRxrdy0Shift = 0
	RegisterIntensetFieldRxrdy0Mask  = 0x1
)

// GetRxrdy0 Receive Ready 0 Interrupt Enable
func (r *RegisterIntensetType) GetRxrdy0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldRxrdy0Mask) != 0
}

// SetRxrdy0 Receive Ready 0 Interrupt Enable
//
// SetRxrdy0 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetRxrdy0() {
	volatile.StoreUint16((*uint16)(r), RegisterIntensetFieldRxrdy0Mask)
}

const (
	RegisterIntensetFieldRxrdy1Shift = 1
	RegisterIntensetFieldRxrdy1Mask  = 0x2
)

// GetRxrdy1 Receive Ready 1 Interrupt Enable
func (r *RegisterIntensetType) GetRxrdy1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldRxrdy1Mask) != 0
}

// SetRxrdy1 Receive Ready 1 Interrupt Enable
//
// SetRxrdy1 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetRxrdy1() {
	volatile.StoreUint16((*uint16)(r), RegisterIntensetFieldRxrdy1Mask)
}

const (
	RegisterIntensetFieldRxor0Shift = 4
	RegisterIntensetFieldRxor0Mask  = 0x10
)

// GetRxor0 Receive Overrun 0 Interrupt Enable
func (r *RegisterIntensetType) GetRxor0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldRxor0Mask) != 0
}

// SetRxor0 Receive Overrun 0 Interrupt Enable
//
// SetRxor0 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetRxor0() {
	volatile.StoreUint16((*uint16)(r), RegisterIntensetFieldRxor0Mask)
}

const (
	RegisterIntensetFieldRxor1Shift = 5
	RegisterIntensetFieldRxor1Mask  = 0x20
)

// GetRxor1 Receive Overrun 1 Interrupt Enable
func (r *RegisterIntensetType) GetRxor1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldRxor1Mask) != 0
}

// SetRxor1 Receive Overrun 1 Interrupt Enable
//
// SetRxor1 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetRxor1() {
	volatile.StoreUint16((*uint16)(r), RegisterIntensetFieldRxor1Mask)
}

const (
	RegisterIntensetFieldTxrdy0Shift = 8
	RegisterIntensetFieldTxrdy0Mask  = 0x100
)

// GetTxrdy0 Transmit Ready 0 Interrupt Enable
func (r *RegisterIntensetType) GetTxrdy0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldTxrdy0Mask) != 0
}

// SetTxrdy0 Transmit Ready 0 Interrupt Enable
//
// SetTxrdy0 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetTxrdy0() {
	volatile.StoreUint16((*uint16)(r), RegisterIntensetFieldTxrdy0Mask)
}

const (
	RegisterIntensetFieldTxrdy1Shift = 9
	RegisterIntensetFieldTxrdy1Mask  = 0x200
)

// GetTxrdy1 Transmit Ready 1 Interrupt Enable
func (r *RegisterIntensetType) GetTxrdy1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldTxrdy1Mask) != 0
}

// SetTxrdy1 Transmit Ready 1 Interrupt Enable
//
// SetTxrdy1 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetTxrdy1() {
	volatile.StoreUint16((*uint16)(r), RegisterIntensetFieldTxrdy1Mask)
}

const (
	RegisterIntensetFieldTxur0Shift = 12
	RegisterIntensetFieldTxur0Mask  = 0x1000
)

// GetTxur0 Transmit Underrun 0 Interrupt Enable
func (r *RegisterIntensetType) GetTxur0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldTxur0Mask) != 0
}

// SetTxur0 Transmit Underrun 0 Interrupt Enable
//
// SetTxur0 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetTxur0() {
	volatile.StoreUint16((*uint16)(r), RegisterIntensetFieldTxur0Mask)
}

const (
	RegisterIntensetFieldTxur1Shift = 13
	RegisterIntensetFieldTxur1Mask  = 0x2000
)

// GetTxur1 Transmit Underrun 1 Interrupt Enable
func (r *RegisterIntensetType) GetTxur1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldTxur1Mask) != 0
}

// SetTxur1 Transmit Underrun 1 Interrupt Enable
//
// SetTxur1 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetTxur1() {
	volatile.StoreUint16((*uint16)(r), RegisterIntensetFieldTxur1Mask)
}

// RegisterIntflagType Interrupt Flag Status and Clear
type RegisterIntflagType uint16

func (r *RegisterIntflagType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterIntflagType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntflagType) StoreBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntflagType) ClearBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), 0)
}

func (r *RegisterIntflagType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterIntflagFieldRxrdy0Shift = 0
	RegisterIntflagFieldRxrdy0Mask  = 0x1
)

// GetRxrdy0 Receive Ready 0
func (r *RegisterIntflagType) GetRxrdy0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldRxrdy0Mask) != 0
}

// ClearRxrdy0 Receive Ready 0
//
// ClearRxrdy0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearRxrdy0() {
	volatile.StoreUint16((*uint16)(r), RegisterIntflagFieldRxrdy0Mask)
}

const (
	RegisterIntflagFieldRxrdy1Shift = 1
	RegisterIntflagFieldRxrdy1Mask  = 0x2
)

// GetRxrdy1 Receive Ready 1
func (r *RegisterIntflagType) GetRxrdy1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldRxrdy1Mask) != 0
}

// ClearRxrdy1 Receive Ready 1
//
// ClearRxrdy1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearRxrdy1() {
	volatile.StoreUint16((*uint16)(r), RegisterIntflagFieldRxrdy1Mask)
}

const (
	RegisterIntflagFieldRxor0Shift = 4
	RegisterIntflagFieldRxor0Mask  = 0x10
)

// GetRxor0 Receive Overrun 0
func (r *RegisterIntflagType) GetRxor0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldRxor0Mask) != 0
}

// ClearRxor0 Receive Overrun 0
//
// ClearRxor0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearRxor0() {
	volatile.StoreUint16((*uint16)(r), RegisterIntflagFieldRxor0Mask)
}

const (
	RegisterIntflagFieldRxor1Shift = 5
	RegisterIntflagFieldRxor1Mask  = 0x20
)

// GetRxor1 Receive Overrun 1
func (r *RegisterIntflagType) GetRxor1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldRxor1Mask) != 0
}

// ClearRxor1 Receive Overrun 1
//
// ClearRxor1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearRxor1() {
	volatile.StoreUint16((*uint16)(r), RegisterIntflagFieldRxor1Mask)
}

const (
	RegisterIntflagFieldTxrdy0Shift = 8
	RegisterIntflagFieldTxrdy0Mask  = 0x100
)

// GetTxrdy0 Transmit Ready 0
func (r *RegisterIntflagType) GetTxrdy0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldTxrdy0Mask) != 0
}

// ClearTxrdy0 Transmit Ready 0
//
// ClearTxrdy0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearTxrdy0() {
	volatile.StoreUint16((*uint16)(r), RegisterIntflagFieldTxrdy0Mask)
}

const (
	RegisterIntflagFieldTxrdy1Shift = 9
	RegisterIntflagFieldTxrdy1Mask  = 0x200
)

// GetTxrdy1 Transmit Ready 1
func (r *RegisterIntflagType) GetTxrdy1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldTxrdy1Mask) != 0
}

// ClearTxrdy1 Transmit Ready 1
//
// ClearTxrdy1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearTxrdy1() {
	volatile.StoreUint16((*uint16)(r), RegisterIntflagFieldTxrdy1Mask)
}

const (
	RegisterIntflagFieldTxur0Shift = 12
	RegisterIntflagFieldTxur0Mask  = 0x1000
)

// GetTxur0 Transmit Underrun 0
func (r *RegisterIntflagType) GetTxur0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldTxur0Mask) != 0
}

// ClearTxur0 Transmit Underrun 0
//
// ClearTxur0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearTxur0() {
	volatile.StoreUint16((*uint16)(r), RegisterIntflagFieldTxur0Mask)
}

const (
	RegisterIntflagFieldTxur1Shift = 13
	RegisterIntflagFieldTxur1Mask  = 0x2000
)

// GetTxur1 Transmit Underrun 1
func (r *RegisterIntflagType) GetTxur1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldTxur1Mask) != 0
}

// ClearTxur1 Transmit Underrun 1
//
// ClearTxur1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearTxur1() {
	volatile.StoreUint16((*uint16)(r), RegisterIntflagFieldTxur1Mask)
}

// RegisterSyncbusyType Synchronization Status
type RegisterSyncbusyType uint16

func (r *RegisterSyncbusyType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSyncbusyType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSyncbusyType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSyncbusyType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSyncbusyType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSyncbusyFieldSwrstShift = 0
	RegisterSyncbusyFieldSwrstMask  = 0x1
)

// GetSwrst Software Reset Synchronization Status
func (r *RegisterSyncbusyType) GetSwrst() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSyncbusyFieldSwrstMask) != 0
}

const (
	RegisterSyncbusyFieldEnableShift = 1
	RegisterSyncbusyFieldEnableMask  = 0x2
)

// GetEnable Enable Synchronization Status
func (r *RegisterSyncbusyType) GetEnable() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSyncbusyFieldEnableMask) != 0
}

const (
	RegisterSyncbusyFieldCken0Shift = 2
	RegisterSyncbusyFieldCken0Mask  = 0x4
)

// GetCken0 Clock Unit 0 Enable Synchronization Status
func (r *RegisterSyncbusyType) GetCken0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSyncbusyFieldCken0Mask) != 0
}

const (
	RegisterSyncbusyFieldCken1Shift = 3
	RegisterSyncbusyFieldCken1Mask  = 0x8
)

// GetCken1 Clock Unit 1 Enable Synchronization Status
func (r *RegisterSyncbusyType) GetCken1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSyncbusyFieldCken1Mask) != 0
}

const (
	RegisterSyncbusyFieldTxenShift = 4
	RegisterSyncbusyFieldTxenMask  = 0x10
)

// GetTxen Tx Serializer Enable Synchronization Status
func (r *RegisterSyncbusyType) GetTxen() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSyncbusyFieldTxenMask) != 0
}

const (
	RegisterSyncbusyFieldRxenShift = 5
	RegisterSyncbusyFieldRxenMask  = 0x20
)

// GetRxen Rx Serializer Enable Synchronization Status
func (r *RegisterSyncbusyType) GetRxen() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSyncbusyFieldRxenMask) != 0
}

const (
	RegisterSyncbusyFieldTxdataShift = 8
	RegisterSyncbusyFieldTxdataMask  = 0x100
)

// GetTxdata Tx Data Synchronization Status
func (r *RegisterSyncbusyType) GetTxdata() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSyncbusyFieldTxdataMask) != 0
}

const (
	RegisterSyncbusyFieldRxdataShift = 9
	RegisterSyncbusyFieldRxdataMask  = 0x200
)

// GetRxdata Rx Data Synchronization Status
func (r *RegisterSyncbusyType) GetRxdata() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSyncbusyFieldRxdataMask) != 0
}

// RegisterTxctrlType Tx Serializer Control
type RegisterTxctrlType uint32

func (r *RegisterTxctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTxctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTxctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTxctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTxctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTxctrlFieldSermodeEnumType uint8

const (
	// RegisterTxctrlFieldSermodeEnumRx Receive
	RegisterTxctrlFieldSermodeEnumRx RegisterTxctrlFieldSermodeEnumType = 0x0

	// RegisterTxctrlFieldSermodeEnumTx Transmit
	RegisterTxctrlFieldSermodeEnumTx RegisterTxctrlFieldSermodeEnumType = 0x1

	// RegisterTxctrlFieldSermodeEnumPdm2 Receive one PDM data on each serial clock edge
	RegisterTxctrlFieldSermodeEnumPdm2 RegisterTxctrlFieldSermodeEnumType = 0x2

	RegisterTxctrlFieldSermodeShift = 0
	RegisterTxctrlFieldSermodeMask  = 0x3
)

// GetSermode Serializer Mode
func (r *RegisterTxctrlType) GetSermode() RegisterTxctrlFieldSermodeEnumType {
	return RegisterTxctrlFieldSermodeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterTxctrlFieldSermodeMask) >> RegisterTxctrlFieldSermodeShift)
}

// SetSermode Serializer Mode
func (r *RegisterTxctrlType) SetSermode(value RegisterTxctrlFieldSermodeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxctrlFieldSermodeMask)|(uint32(value)<<RegisterTxctrlFieldSermodeShift))
}

type RegisterTxctrlFieldTxdefaultEnumType uint8

const (
	// RegisterTxctrlFieldTxdefaultEnumZero Output Default Value is 0
	RegisterTxctrlFieldTxdefaultEnumZero RegisterTxctrlFieldTxdefaultEnumType = 0x0

	// RegisterTxctrlFieldTxdefaultEnumOne Output Default Value is 1
	RegisterTxctrlFieldTxdefaultEnumOne RegisterTxctrlFieldTxdefaultEnumType = 0x1

	// RegisterTxctrlFieldTxdefaultEnumHiz Output Default Value is high impedance
	RegisterTxctrlFieldTxdefaultEnumHiz RegisterTxctrlFieldTxdefaultEnumType = 0x3

	RegisterTxctrlFieldTxdefaultShift = 2
	RegisterTxctrlFieldTxdefaultMask  = 0xc
)

// GetTxdefault Line Default Line when Slot Disabled
func (r *RegisterTxctrlType) GetTxdefault() RegisterTxctrlFieldTxdefaultEnumType {
	return RegisterTxctrlFieldTxdefaultEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterTxctrlFieldTxdefaultMask) >> RegisterTxctrlFieldTxdefaultShift)
}

// SetTxdefault Line Default Line when Slot Disabled
func (r *RegisterTxctrlType) SetTxdefault(value RegisterTxctrlFieldTxdefaultEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxctrlFieldTxdefaultMask)|(uint32(value)<<RegisterTxctrlFieldTxdefaultShift))
}

type RegisterTxctrlFieldTxsameEnumType bool

const (
	// RegisterTxctrlFieldTxsameEnumZero Zero data transmitted in case of underrun
	RegisterTxctrlFieldTxsameEnumZero RegisterTxctrlFieldTxsameEnumType = false

	// RegisterTxctrlFieldTxsameEnumSame Last data transmitted in case of underrun
	RegisterTxctrlFieldTxsameEnumSame RegisterTxctrlFieldTxsameEnumType = true

	RegisterTxctrlFieldTxsameShift = 4
	RegisterTxctrlFieldTxsameMask  = 0x10
)

// GetTxsame Transmit Data when Underrun
func (r *RegisterTxctrlType) GetTxsame() RegisterTxctrlFieldTxsameEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxctrlFieldTxsameMask) != 0
}

// SetTxsame Transmit Data when Underrun
func (r *RegisterTxctrlType) SetTxsame(value RegisterTxctrlFieldTxsameEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxctrlFieldTxsameMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxctrlFieldTxsameMask)
	}
}

type RegisterTxctrlFieldClkselEnumType bool

const (
	// RegisterTxctrlFieldClkselEnumClk0 Use Clock Unit 0
	RegisterTxctrlFieldClkselEnumClk0 RegisterTxctrlFieldClkselEnumType = false

	// RegisterTxctrlFieldClkselEnumClk1 Use Clock Unit 1
	RegisterTxctrlFieldClkselEnumClk1 RegisterTxctrlFieldClkselEnumType = true

	RegisterTxctrlFieldClkselShift = 5
	RegisterTxctrlFieldClkselMask  = 0x20
)

// GetClksel Clock Unit Selection
func (r *RegisterTxctrlType) GetClksel() RegisterTxctrlFieldClkselEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxctrlFieldClkselMask) != 0
}

// SetClksel Clock Unit Selection
func (r *RegisterTxctrlType) SetClksel(value RegisterTxctrlFieldClkselEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxctrlFieldClkselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxctrlFieldClkselMask)
	}
}

type RegisterTxctrlFieldSlotadjEnumType bool

const (
	// RegisterTxctrlFieldSlotadjEnumRight Data is right adjusted in slot
	RegisterTxctrlFieldSlotadjEnumRight RegisterTxctrlFieldSlotadjEnumType = false

	// RegisterTxctrlFieldSlotadjEnumLeft Data is left adjusted in slot
	RegisterTxctrlFieldSlotadjEnumLeft RegisterTxctrlFieldSlotadjEnumType = true

	RegisterTxctrlFieldSlotadjShift = 7
	RegisterTxctrlFieldSlotadjMask  = 0x80
)

// GetSlotadj Data Slot Formatting Adjust
func (r *RegisterTxctrlType) GetSlotadj() RegisterTxctrlFieldSlotadjEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxctrlFieldSlotadjMask) != 0
}

// SetSlotadj Data Slot Formatting Adjust
func (r *RegisterTxctrlType) SetSlotadj(value RegisterTxctrlFieldSlotadjEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxctrlFieldSlotadjMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxctrlFieldSlotadjMask)
	}
}

type RegisterTxctrlFieldDatasizeEnumType uint8

const (
	// RegisterTxctrlFieldDatasizeEnumV_32 32 bits
	RegisterTxctrlFieldDatasizeEnumV_32 RegisterTxctrlFieldDatasizeEnumType = 0x0

	// RegisterTxctrlFieldDatasizeEnumV_24 24 bits
	RegisterTxctrlFieldDatasizeEnumV_24 RegisterTxctrlFieldDatasizeEnumType = 0x1

	// RegisterTxctrlFieldDatasizeEnumV_20 20 bits
	RegisterTxctrlFieldDatasizeEnumV_20 RegisterTxctrlFieldDatasizeEnumType = 0x2

	// RegisterTxctrlFieldDatasizeEnumV_18 18 bits
	RegisterTxctrlFieldDatasizeEnumV_18 RegisterTxctrlFieldDatasizeEnumType = 0x3

	// RegisterTxctrlFieldDatasizeEnumV_16 16 bits
	RegisterTxctrlFieldDatasizeEnumV_16 RegisterTxctrlFieldDatasizeEnumType = 0x4

	// RegisterTxctrlFieldDatasizeEnumV_16c 16 bits compact stereo
	RegisterTxctrlFieldDatasizeEnumV_16c RegisterTxctrlFieldDatasizeEnumType = 0x5

	// RegisterTxctrlFieldDatasizeEnumV_8 8 bits
	RegisterTxctrlFieldDatasizeEnumV_8 RegisterTxctrlFieldDatasizeEnumType = 0x6

	// RegisterTxctrlFieldDatasizeEnumV_8c 8 bits compact stereo
	RegisterTxctrlFieldDatasizeEnumV_8c RegisterTxctrlFieldDatasizeEnumType = 0x7

	RegisterTxctrlFieldDatasizeShift = 8
	RegisterTxctrlFieldDatasizeMask  = 0x700
)

// GetDatasize Data Word Size
func (r *RegisterTxctrlType) GetDatasize() RegisterTxctrlFieldDatasizeEnumType {
	return RegisterTxctrlFieldDatasizeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterTxctrlFieldDatasizeMask) >> RegisterTxctrlFieldDatasizeShift)
}

// SetDatasize Data Word Size
func (r *RegisterTxctrlType) SetDatasize(value RegisterTxctrlFieldDatasizeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxctrlFieldDatasizeMask)|(uint32(value)<<RegisterTxctrlFieldDatasizeShift))
}

type RegisterTxctrlFieldWordadjEnumType bool

const (
	// RegisterTxctrlFieldWordadjEnumRight Data is right adjusted in word
	RegisterTxctrlFieldWordadjEnumRight RegisterTxctrlFieldWordadjEnumType = false

	// RegisterTxctrlFieldWordadjEnumLeft Data is left adjusted in word
	RegisterTxctrlFieldWordadjEnumLeft RegisterTxctrlFieldWordadjEnumType = true

	RegisterTxctrlFieldWordadjShift = 12
	RegisterTxctrlFieldWordadjMask  = 0x1000
)

// GetWordadj Data Word Formatting Adjust
func (r *RegisterTxctrlType) GetWordadj() RegisterTxctrlFieldWordadjEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxctrlFieldWordadjMask) != 0
}

// SetWordadj Data Word Formatting Adjust
func (r *RegisterTxctrlType) SetWordadj(value RegisterTxctrlFieldWordadjEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxctrlFieldWordadjMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxctrlFieldWordadjMask)
	}
}

type RegisterTxctrlFieldExtendEnumType uint8

const (
	// RegisterTxctrlFieldExtendEnumZero Extend with zeroes
	RegisterTxctrlFieldExtendEnumZero RegisterTxctrlFieldExtendEnumType = 0x0

	// RegisterTxctrlFieldExtendEnumOne Extend with ones
	RegisterTxctrlFieldExtendEnumOne RegisterTxctrlFieldExtendEnumType = 0x1

	// RegisterTxctrlFieldExtendEnumMsbit Extend with Most Significant Bit
	RegisterTxctrlFieldExtendEnumMsbit RegisterTxctrlFieldExtendEnumType = 0x2

	// RegisterTxctrlFieldExtendEnumLsbit Extend with Least Significant Bit
	RegisterTxctrlFieldExtendEnumLsbit RegisterTxctrlFieldExtendEnumType = 0x3

	RegisterTxctrlFieldExtendShift = 13
	RegisterTxctrlFieldExtendMask  = 0x6000
)

// GetExtend Data Formatting Bit Extension
func (r *RegisterTxctrlType) GetExtend() RegisterTxctrlFieldExtendEnumType {
	return RegisterTxctrlFieldExtendEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterTxctrlFieldExtendMask) >> RegisterTxctrlFieldExtendShift)
}

// SetExtend Data Formatting Bit Extension
func (r *RegisterTxctrlType) SetExtend(value RegisterTxctrlFieldExtendEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxctrlFieldExtendMask)|(uint32(value)<<RegisterTxctrlFieldExtendShift))
}

type RegisterTxctrlFieldBitrevEnumType bool

const (
	// RegisterTxctrlFieldBitrevEnumMsbit Transfer Data Most Significant Bit (MSB) first (default for I2S protocol)
	RegisterTxctrlFieldBitrevEnumMsbit RegisterTxctrlFieldBitrevEnumType = false

	// RegisterTxctrlFieldBitrevEnumLsbit Transfer Data Least Significant Bit (LSB) first
	RegisterTxctrlFieldBitrevEnumLsbit RegisterTxctrlFieldBitrevEnumType = true

	RegisterTxctrlFieldBitrevShift = 15
	RegisterTxctrlFieldBitrevMask  = 0x8000
)

// GetBitrev Data Formatting Bit Reverse
func (r *RegisterTxctrlType) GetBitrev() RegisterTxctrlFieldBitrevEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxctrlFieldBitrevMask) != 0
}

// SetBitrev Data Formatting Bit Reverse
func (r *RegisterTxctrlType) SetBitrev(value RegisterTxctrlFieldBitrevEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxctrlFieldBitrevMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxctrlFieldBitrevMask)
	}
}

const (
	RegisterTxctrlFieldSlotdis0Shift = 16
	RegisterTxctrlFieldSlotdis0Mask  = 0x10000
)

// GetSlotdis0 Slot 0 Disabled for this Serializer
func (r *RegisterTxctrlType) GetSlotdis0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxctrlFieldSlotdis0Mask) != 0
}

// SetSlotdis0 Slot 0 Disabled for this Serializer
func (r *RegisterTxctrlType) SetSlotdis0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxctrlFieldSlotdis0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxctrlFieldSlotdis0Mask)
	}
}

const (
	RegisterTxctrlFieldSlotdis1Shift = 17
	RegisterTxctrlFieldSlotdis1Mask  = 0x20000
)

// GetSlotdis1 Slot 1 Disabled for this Serializer
func (r *RegisterTxctrlType) GetSlotdis1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxctrlFieldSlotdis1Mask) != 0
}

// SetSlotdis1 Slot 1 Disabled for this Serializer
func (r *RegisterTxctrlType) SetSlotdis1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxctrlFieldSlotdis1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxctrlFieldSlotdis1Mask)
	}
}

const (
	RegisterTxctrlFieldSlotdis2Shift = 18
	RegisterTxctrlFieldSlotdis2Mask  = 0x40000
)

// GetSlotdis2 Slot 2 Disabled for this Serializer
func (r *RegisterTxctrlType) GetSlotdis2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxctrlFieldSlotdis2Mask) != 0
}

// SetSlotdis2 Slot 2 Disabled for this Serializer
func (r *RegisterTxctrlType) SetSlotdis2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxctrlFieldSlotdis2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxctrlFieldSlotdis2Mask)
	}
}

const (
	RegisterTxctrlFieldSlotdis3Shift = 19
	RegisterTxctrlFieldSlotdis3Mask  = 0x80000
)

// GetSlotdis3 Slot 3 Disabled for this Serializer
func (r *RegisterTxctrlType) GetSlotdis3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxctrlFieldSlotdis3Mask) != 0
}

// SetSlotdis3 Slot 3 Disabled for this Serializer
func (r *RegisterTxctrlType) SetSlotdis3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxctrlFieldSlotdis3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxctrlFieldSlotdis3Mask)
	}
}

const (
	RegisterTxctrlFieldSlotdis4Shift = 20
	RegisterTxctrlFieldSlotdis4Mask  = 0x100000
)

// GetSlotdis4 Slot 4 Disabled for this Serializer
func (r *RegisterTxctrlType) GetSlotdis4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxctrlFieldSlotdis4Mask) != 0
}

// SetSlotdis4 Slot 4 Disabled for this Serializer
func (r *RegisterTxctrlType) SetSlotdis4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxctrlFieldSlotdis4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxctrlFieldSlotdis4Mask)
	}
}

const (
	RegisterTxctrlFieldSlotdis5Shift = 21
	RegisterTxctrlFieldSlotdis5Mask  = 0x200000
)

// GetSlotdis5 Slot 5 Disabled for this Serializer
func (r *RegisterTxctrlType) GetSlotdis5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxctrlFieldSlotdis5Mask) != 0
}

// SetSlotdis5 Slot 5 Disabled for this Serializer
func (r *RegisterTxctrlType) SetSlotdis5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxctrlFieldSlotdis5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxctrlFieldSlotdis5Mask)
	}
}

const (
	RegisterTxctrlFieldSlotdis6Shift = 22
	RegisterTxctrlFieldSlotdis6Mask  = 0x400000
)

// GetSlotdis6 Slot 6 Disabled for this Serializer
func (r *RegisterTxctrlType) GetSlotdis6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxctrlFieldSlotdis6Mask) != 0
}

// SetSlotdis6 Slot 6 Disabled for this Serializer
func (r *RegisterTxctrlType) SetSlotdis6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxctrlFieldSlotdis6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxctrlFieldSlotdis6Mask)
	}
}

const (
	RegisterTxctrlFieldSlotdis7Shift = 23
	RegisterTxctrlFieldSlotdis7Mask  = 0x800000
)

// GetSlotdis7 Slot 7 Disabled for this Serializer
func (r *RegisterTxctrlType) GetSlotdis7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxctrlFieldSlotdis7Mask) != 0
}

// SetSlotdis7 Slot 7 Disabled for this Serializer
func (r *RegisterTxctrlType) SetSlotdis7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxctrlFieldSlotdis7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxctrlFieldSlotdis7Mask)
	}
}

type RegisterTxctrlFieldMonoEnumType bool

const (
	// RegisterTxctrlFieldMonoEnumStereo Normal mode
	RegisterTxctrlFieldMonoEnumStereo RegisterTxctrlFieldMonoEnumType = false

	// RegisterTxctrlFieldMonoEnumMono Left channel data is duplicated to right channel
	RegisterTxctrlFieldMonoEnumMono RegisterTxctrlFieldMonoEnumType = true

	RegisterTxctrlFieldMonoShift = 24
	RegisterTxctrlFieldMonoMask  = 0x1000000
)

// GetMono Mono Mode
func (r *RegisterTxctrlType) GetMono() RegisterTxctrlFieldMonoEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxctrlFieldMonoMask) != 0
}

// SetMono Mono Mode
func (r *RegisterTxctrlType) SetMono(value RegisterTxctrlFieldMonoEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxctrlFieldMonoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxctrlFieldMonoMask)
	}
}

type RegisterTxctrlFieldDmaEnumType bool

const (
	// RegisterTxctrlFieldDmaEnumSingle Single DMA channel
	RegisterTxctrlFieldDmaEnumSingle RegisterTxctrlFieldDmaEnumType = false

	// RegisterTxctrlFieldDmaEnumMultiple One DMA channel per data channel
	RegisterTxctrlFieldDmaEnumMultiple RegisterTxctrlFieldDmaEnumType = true

	RegisterTxctrlFieldDmaShift = 25
	RegisterTxctrlFieldDmaMask  = 0x2000000
)

// GetDma Single or Multiple DMA Channels
func (r *RegisterTxctrlType) GetDma() RegisterTxctrlFieldDmaEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxctrlFieldDmaMask) != 0
}

// SetDma Single or Multiple DMA Channels
func (r *RegisterTxctrlType) SetDma(value RegisterTxctrlFieldDmaEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxctrlFieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxctrlFieldDmaMask)
	}
}

// RegisterRxctrlType Rx Serializer Control
type RegisterRxctrlType uint32

func (r *RegisterRxctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterRxctrlFieldSermodeEnumType uint8

const (
	// RegisterRxctrlFieldSermodeEnumRx Receive
	RegisterRxctrlFieldSermodeEnumRx RegisterRxctrlFieldSermodeEnumType = 0x0

	// RegisterRxctrlFieldSermodeEnumPdm2 Receive one PDM data on each serial clock edge
	RegisterRxctrlFieldSermodeEnumPdm2 RegisterRxctrlFieldSermodeEnumType = 0x2

	RegisterRxctrlFieldSermodeShift = 0
	RegisterRxctrlFieldSermodeMask  = 0x3
)

// GetSermode Serializer Mode
func (r *RegisterRxctrlType) GetSermode() RegisterRxctrlFieldSermodeEnumType {
	return RegisterRxctrlFieldSermodeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRxctrlFieldSermodeMask) >> RegisterRxctrlFieldSermodeShift)
}

// SetSermode Serializer Mode
func (r *RegisterRxctrlType) SetSermode(value RegisterRxctrlFieldSermodeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxctrlFieldSermodeMask)|(uint32(value)<<RegisterRxctrlFieldSermodeShift))
}

type RegisterRxctrlFieldClkselEnumType bool

const (
	// RegisterRxctrlFieldClkselEnumClk0 Use Clock Unit 0
	RegisterRxctrlFieldClkselEnumClk0 RegisterRxctrlFieldClkselEnumType = false

	// RegisterRxctrlFieldClkselEnumClk1 Use Clock Unit 1
	RegisterRxctrlFieldClkselEnumClk1 RegisterRxctrlFieldClkselEnumType = true

	RegisterRxctrlFieldClkselShift = 5
	RegisterRxctrlFieldClkselMask  = 0x20
)

// GetClksel Clock Unit Selection
func (r *RegisterRxctrlType) GetClksel() RegisterRxctrlFieldClkselEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxctrlFieldClkselMask) != 0
}

// SetClksel Clock Unit Selection
func (r *RegisterRxctrlType) SetClksel(value RegisterRxctrlFieldClkselEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxctrlFieldClkselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxctrlFieldClkselMask)
	}
}

type RegisterRxctrlFieldSlotadjEnumType bool

const (
	// RegisterRxctrlFieldSlotadjEnumRight Data is right adjusted in slot
	RegisterRxctrlFieldSlotadjEnumRight RegisterRxctrlFieldSlotadjEnumType = false

	// RegisterRxctrlFieldSlotadjEnumLeft Data is left adjusted in slot
	RegisterRxctrlFieldSlotadjEnumLeft RegisterRxctrlFieldSlotadjEnumType = true

	RegisterRxctrlFieldSlotadjShift = 7
	RegisterRxctrlFieldSlotadjMask  = 0x80
)

// GetSlotadj Data Slot Formatting Adjust
func (r *RegisterRxctrlType) GetSlotadj() RegisterRxctrlFieldSlotadjEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxctrlFieldSlotadjMask) != 0
}

// SetSlotadj Data Slot Formatting Adjust
func (r *RegisterRxctrlType) SetSlotadj(value RegisterRxctrlFieldSlotadjEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxctrlFieldSlotadjMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxctrlFieldSlotadjMask)
	}
}

type RegisterRxctrlFieldDatasizeEnumType uint8

const (
	// RegisterRxctrlFieldDatasizeEnumV_32 32 bits
	RegisterRxctrlFieldDatasizeEnumV_32 RegisterRxctrlFieldDatasizeEnumType = 0x0

	// RegisterRxctrlFieldDatasizeEnumV_24 24 bits
	RegisterRxctrlFieldDatasizeEnumV_24 RegisterRxctrlFieldDatasizeEnumType = 0x1

	// RegisterRxctrlFieldDatasizeEnumV_20 20 bits
	RegisterRxctrlFieldDatasizeEnumV_20 RegisterRxctrlFieldDatasizeEnumType = 0x2

	// RegisterRxctrlFieldDatasizeEnumV_18 18 bits
	RegisterRxctrlFieldDatasizeEnumV_18 RegisterRxctrlFieldDatasizeEnumType = 0x3

	// RegisterRxctrlFieldDatasizeEnumV_16 16 bits
	RegisterRxctrlFieldDatasizeEnumV_16 RegisterRxctrlFieldDatasizeEnumType = 0x4

	// RegisterRxctrlFieldDatasizeEnumV_16c 16 bits compact stereo
	RegisterRxctrlFieldDatasizeEnumV_16c RegisterRxctrlFieldDatasizeEnumType = 0x5

	// RegisterRxctrlFieldDatasizeEnumV_8 8 bits
	RegisterRxctrlFieldDatasizeEnumV_8 RegisterRxctrlFieldDatasizeEnumType = 0x6

	// RegisterRxctrlFieldDatasizeEnumV_8c 8 bits compact stereo
	RegisterRxctrlFieldDatasizeEnumV_8c RegisterRxctrlFieldDatasizeEnumType = 0x7

	RegisterRxctrlFieldDatasizeShift = 8
	RegisterRxctrlFieldDatasizeMask  = 0x700
)

// GetDatasize Data Word Size
func (r *RegisterRxctrlType) GetDatasize() RegisterRxctrlFieldDatasizeEnumType {
	return RegisterRxctrlFieldDatasizeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRxctrlFieldDatasizeMask) >> RegisterRxctrlFieldDatasizeShift)
}

// SetDatasize Data Word Size
func (r *RegisterRxctrlType) SetDatasize(value RegisterRxctrlFieldDatasizeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxctrlFieldDatasizeMask)|(uint32(value)<<RegisterRxctrlFieldDatasizeShift))
}

type RegisterRxctrlFieldWordadjEnumType bool

const (
	// RegisterRxctrlFieldWordadjEnumRight Data is right adjusted in word
	RegisterRxctrlFieldWordadjEnumRight RegisterRxctrlFieldWordadjEnumType = false

	// RegisterRxctrlFieldWordadjEnumLeft Data is left adjusted in word
	RegisterRxctrlFieldWordadjEnumLeft RegisterRxctrlFieldWordadjEnumType = true

	RegisterRxctrlFieldWordadjShift = 12
	RegisterRxctrlFieldWordadjMask  = 0x1000
)

// GetWordadj Data Word Formatting Adjust
func (r *RegisterRxctrlType) GetWordadj() RegisterRxctrlFieldWordadjEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxctrlFieldWordadjMask) != 0
}

// SetWordadj Data Word Formatting Adjust
func (r *RegisterRxctrlType) SetWordadj(value RegisterRxctrlFieldWordadjEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxctrlFieldWordadjMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxctrlFieldWordadjMask)
	}
}

type RegisterRxctrlFieldExtendEnumType uint8

const (
	// RegisterRxctrlFieldExtendEnumZero Extend with zeroes
	RegisterRxctrlFieldExtendEnumZero RegisterRxctrlFieldExtendEnumType = 0x0

	// RegisterRxctrlFieldExtendEnumOne Extend with ones
	RegisterRxctrlFieldExtendEnumOne RegisterRxctrlFieldExtendEnumType = 0x1

	// RegisterRxctrlFieldExtendEnumMsbit Extend with Most Significant Bit
	RegisterRxctrlFieldExtendEnumMsbit RegisterRxctrlFieldExtendEnumType = 0x2

	// RegisterRxctrlFieldExtendEnumLsbit Extend with Least Significant Bit
	RegisterRxctrlFieldExtendEnumLsbit RegisterRxctrlFieldExtendEnumType = 0x3

	RegisterRxctrlFieldExtendShift = 13
	RegisterRxctrlFieldExtendMask  = 0x6000
)

// GetExtend Data Formatting Bit Extension
func (r *RegisterRxctrlType) GetExtend() RegisterRxctrlFieldExtendEnumType {
	return RegisterRxctrlFieldExtendEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRxctrlFieldExtendMask) >> RegisterRxctrlFieldExtendShift)
}

// SetExtend Data Formatting Bit Extension
func (r *RegisterRxctrlType) SetExtend(value RegisterRxctrlFieldExtendEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxctrlFieldExtendMask)|(uint32(value)<<RegisterRxctrlFieldExtendShift))
}

type RegisterRxctrlFieldBitrevEnumType bool

const (
	// RegisterRxctrlFieldBitrevEnumMsbit Transfer Data Most Significant Bit (MSB) first (default for I2S protocol)
	RegisterRxctrlFieldBitrevEnumMsbit RegisterRxctrlFieldBitrevEnumType = false

	// RegisterRxctrlFieldBitrevEnumLsbit Transfer Data Least Significant Bit (LSB) first
	RegisterRxctrlFieldBitrevEnumLsbit RegisterRxctrlFieldBitrevEnumType = true

	RegisterRxctrlFieldBitrevShift = 15
	RegisterRxctrlFieldBitrevMask  = 0x8000
)

// GetBitrev Data Formatting Bit Reverse
func (r *RegisterRxctrlType) GetBitrev() RegisterRxctrlFieldBitrevEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxctrlFieldBitrevMask) != 0
}

// SetBitrev Data Formatting Bit Reverse
func (r *RegisterRxctrlType) SetBitrev(value RegisterRxctrlFieldBitrevEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxctrlFieldBitrevMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxctrlFieldBitrevMask)
	}
}

const (
	RegisterRxctrlFieldSlotdis0Shift = 16
	RegisterRxctrlFieldSlotdis0Mask  = 0x10000
)

// GetSlotdis0 Slot 0 Disabled for this Serializer
func (r *RegisterRxctrlType) GetSlotdis0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxctrlFieldSlotdis0Mask) != 0
}

// SetSlotdis0 Slot 0 Disabled for this Serializer
func (r *RegisterRxctrlType) SetSlotdis0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxctrlFieldSlotdis0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxctrlFieldSlotdis0Mask)
	}
}

const (
	RegisterRxctrlFieldSlotdis1Shift = 17
	RegisterRxctrlFieldSlotdis1Mask  = 0x20000
)

// GetSlotdis1 Slot 1 Disabled for this Serializer
func (r *RegisterRxctrlType) GetSlotdis1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxctrlFieldSlotdis1Mask) != 0
}

// SetSlotdis1 Slot 1 Disabled for this Serializer
func (r *RegisterRxctrlType) SetSlotdis1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxctrlFieldSlotdis1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxctrlFieldSlotdis1Mask)
	}
}

const (
	RegisterRxctrlFieldSlotdis2Shift = 18
	RegisterRxctrlFieldSlotdis2Mask  = 0x40000
)

// GetSlotdis2 Slot 2 Disabled for this Serializer
func (r *RegisterRxctrlType) GetSlotdis2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxctrlFieldSlotdis2Mask) != 0
}

// SetSlotdis2 Slot 2 Disabled for this Serializer
func (r *RegisterRxctrlType) SetSlotdis2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxctrlFieldSlotdis2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxctrlFieldSlotdis2Mask)
	}
}

const (
	RegisterRxctrlFieldSlotdis3Shift = 19
	RegisterRxctrlFieldSlotdis3Mask  = 0x80000
)

// GetSlotdis3 Slot 3 Disabled for this Serializer
func (r *RegisterRxctrlType) GetSlotdis3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxctrlFieldSlotdis3Mask) != 0
}

// SetSlotdis3 Slot 3 Disabled for this Serializer
func (r *RegisterRxctrlType) SetSlotdis3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxctrlFieldSlotdis3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxctrlFieldSlotdis3Mask)
	}
}

const (
	RegisterRxctrlFieldSlotdis4Shift = 20
	RegisterRxctrlFieldSlotdis4Mask  = 0x100000
)

// GetSlotdis4 Slot 4 Disabled for this Serializer
func (r *RegisterRxctrlType) GetSlotdis4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxctrlFieldSlotdis4Mask) != 0
}

// SetSlotdis4 Slot 4 Disabled for this Serializer
func (r *RegisterRxctrlType) SetSlotdis4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxctrlFieldSlotdis4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxctrlFieldSlotdis4Mask)
	}
}

const (
	RegisterRxctrlFieldSlotdis5Shift = 21
	RegisterRxctrlFieldSlotdis5Mask  = 0x200000
)

// GetSlotdis5 Slot 5 Disabled for this Serializer
func (r *RegisterRxctrlType) GetSlotdis5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxctrlFieldSlotdis5Mask) != 0
}

// SetSlotdis5 Slot 5 Disabled for this Serializer
func (r *RegisterRxctrlType) SetSlotdis5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxctrlFieldSlotdis5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxctrlFieldSlotdis5Mask)
	}
}

const (
	RegisterRxctrlFieldSlotdis6Shift = 22
	RegisterRxctrlFieldSlotdis6Mask  = 0x400000
)

// GetSlotdis6 Slot 6 Disabled for this Serializer
func (r *RegisterRxctrlType) GetSlotdis6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxctrlFieldSlotdis6Mask) != 0
}

// SetSlotdis6 Slot 6 Disabled for this Serializer
func (r *RegisterRxctrlType) SetSlotdis6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxctrlFieldSlotdis6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxctrlFieldSlotdis6Mask)
	}
}

const (
	RegisterRxctrlFieldSlotdis7Shift = 23
	RegisterRxctrlFieldSlotdis7Mask  = 0x800000
)

// GetSlotdis7 Slot 7 Disabled for this Serializer
func (r *RegisterRxctrlType) GetSlotdis7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxctrlFieldSlotdis7Mask) != 0
}

// SetSlotdis7 Slot 7 Disabled for this Serializer
func (r *RegisterRxctrlType) SetSlotdis7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxctrlFieldSlotdis7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxctrlFieldSlotdis7Mask)
	}
}

type RegisterRxctrlFieldMonoEnumType bool

const (
	// RegisterRxctrlFieldMonoEnumStereo Normal mode
	RegisterRxctrlFieldMonoEnumStereo RegisterRxctrlFieldMonoEnumType = false

	// RegisterRxctrlFieldMonoEnumMono Left channel data is duplicated to right channel
	RegisterRxctrlFieldMonoEnumMono RegisterRxctrlFieldMonoEnumType = true

	RegisterRxctrlFieldMonoShift = 24
	RegisterRxctrlFieldMonoMask  = 0x1000000
)

// GetMono Mono Mode
func (r *RegisterRxctrlType) GetMono() RegisterRxctrlFieldMonoEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxctrlFieldMonoMask) != 0
}

// SetMono Mono Mode
func (r *RegisterRxctrlType) SetMono(value RegisterRxctrlFieldMonoEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxctrlFieldMonoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxctrlFieldMonoMask)
	}
}

type RegisterRxctrlFieldDmaEnumType bool

const (
	// RegisterRxctrlFieldDmaEnumSingle Single DMA channel
	RegisterRxctrlFieldDmaEnumSingle RegisterRxctrlFieldDmaEnumType = false

	// RegisterRxctrlFieldDmaEnumMultiple One DMA channel per data channel
	RegisterRxctrlFieldDmaEnumMultiple RegisterRxctrlFieldDmaEnumType = true

	RegisterRxctrlFieldDmaShift = 25
	RegisterRxctrlFieldDmaMask  = 0x2000000
)

// GetDma Single or Multiple DMA Channels
func (r *RegisterRxctrlType) GetDma() RegisterRxctrlFieldDmaEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxctrlFieldDmaMask) != 0
}

// SetDma Single or Multiple DMA Channels
func (r *RegisterRxctrlType) SetDma(value RegisterRxctrlFieldDmaEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxctrlFieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxctrlFieldDmaMask)
	}
}

const (
	RegisterRxctrlFieldRxloopShift = 26
	RegisterRxctrlFieldRxloopMask  = 0x4000000
)

// GetRxloop Loop-back Test Mode
func (r *RegisterRxctrlType) GetRxloop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxctrlFieldRxloopMask) != 0
}

// SetRxloop Loop-back Test Mode
func (r *RegisterRxctrlType) SetRxloop(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxctrlFieldRxloopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxctrlFieldRxloopMask)
	}
}

// RegisterTxdataType Tx Data
type RegisterTxdataType uint32

// Load reads the register. A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterTxdataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

// Store writes value without waiting for the write to complete: see
// StoreAndWait.
func (r *RegisterTxdataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits sets the bits in mask and waits for the write to complete.
func (r *RegisterTxdataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
	r.WaitWrite()
}

// ClearBits clears the bits in mask and waits for the write to complete.
func (r *RegisterTxdataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
	r.WaitWrite()
}

func (r *RegisterTxdataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTxdataFieldDataShift = 0
	RegisterTxdataFieldDataMask  = 0xffffffff
)

// SetData Sample Data
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterTxdataType) SetData(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxdataFieldDataMask)|(uint32(value)<<RegisterTxdataFieldDataShift))
	r.WaitWrite()
}

// RegisterTxdataValue is a whole value of the TXDATA register, built with the With
// methods and written with StoreValue. Build values in it rather than
// in a variable of the register type: the register's setters wait on its
// write-synchronization flag, which only the register itself has.
type RegisterTxdataValue uint32

// LoadValue reads the register. A read may be stale while a write is in
// progress (see WriteComplete).
func (r *RegisterTxdataType) LoadValue() RegisterTxdataValue {
	return RegisterTxdataValue(volatile.LoadUint32((*uint32)(r)))
}

// StoreValue writes v to the register in one store and waits for the
// write to complete (see WaitWrite).
func (r *RegisterTxdataType) StoreValue(v RegisterTxdataValue) {
	volatile.StoreUint32((*uint32)(r), uint32(v))
	r.WaitWrite()
}

// GetData returns the DATA field of v.
func (v RegisterTxdataValue) GetData() uint32 {
	return uint32((v & RegisterTxdataFieldDataMask) >> RegisterTxdataFieldDataShift)
}

// WithData returns v with the DATA field set to value.
func (v RegisterTxdataValue) WithData(value uint32) RegisterTxdataValue {
	return (v &^ RegisterTxdataFieldDataMask) | ((RegisterTxdataValue(value) << RegisterTxdataFieldDataShift) & RegisterTxdataFieldDataMask)
}

// WriteComplete reports whether the last write to the register has
// completed: SYNCBUSY.TXDATA is clear. Until then the register must not be written
// again, and a read may return a stale value.
func (r *RegisterTxdataType) WriteComplete() bool {
	return volatile.LoadUint16((*uint16)(unsafe.Add(unsafe.Pointer(r), -24)))&0x100 == 0
}

// WaitWrite waits, yielding, until the last write to the register has
// completed (SYNCBUSY.TXDATA is clear). It does not time out: the peripheral's
// clock must be running.
func (r *RegisterTxdataType) WaitWrite() {
	for !(volatile.LoadUint16((*uint16)(unsafe.Add(unsafe.Pointer(r), -24)))&0x100 == 0) {
		runtime.Gosched()
	}
}

// StoreAndWait stores value, then waits for the write to complete (see
// WaitWrite).
func (r *RegisterTxdataType) StoreAndWait(value uint32) {
	r.Store(value)
	r.WaitWrite()
}

// RegisterRxdataType Rx Data
type RegisterRxdataType uint32

func (r *RegisterRxdataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxdataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxdataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxdataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxdataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxdataFieldDataShift = 0
	RegisterRxdataFieldDataMask  = 0xffffffff
)

// GetData Sample Data
func (r *RegisterRxdataType) GetData() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRxdataFieldDataMask) >> RegisterRxdataFieldDataShift)
}
