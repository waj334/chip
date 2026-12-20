//go:build arm && cortexm && cortexm0 && cortexm0plus && armv6m && thumb && (atsamd21j18a || atsamd21e15a || atsamd21e15b || atsamd21e15bu || atsamd21e15cu || atsamd21e15l || atsamd21e16a || atsamd21e16b || atsamd21e16bu || atsamd21e16cu || atsamd21e16l || atsamd21e17a || atsamd21e17d || atsamd21e17du || atsamd21e17l || atsamd21e18a || atsamd21g15a || atsamd21g15b || atsamd21g15l || atsamd21g16a || atsamd21g16b || atsamd21g16l || atsamd21g17a || atsamd21g17au || atsamd21g17d || atsamd21g17l || atsamd21g18a || atsamd21g18au || atsamd21j15a || atsamd21j15b || atsamd21j16a || atsamd21j16b || atsamd21j17a || atsamd21j17d)

package i2s

import (
	"runtime"
	"unsafe"
	"volatile"
)

var (
	I2s = (*_i2s)(unsafe.Pointer(uintptr(0x42005000)))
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
	Serctrl  [2]RegisterSerctrlType
	_        [8]byte
	Data     [2]RegisterDataType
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
	RegisterCtrlaFieldSeren0Shift = 4
	RegisterCtrlaFieldSeren0Mask  = 0x10
)

// GetSeren0 Serializer 0 Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetSeren0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlaFieldSeren0Mask) != 0
}

// SetSeren0 Serializer 0 Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetSeren0(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x2e)|RegisterCtrlaFieldSeren0Mask)
		r.WaitWrite()
	} else {
		volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x2e)&^RegisterCtrlaFieldSeren0Mask)
		r.WaitWrite()
	}
}

const (
	RegisterCtrlaFieldSeren1Shift = 5
	RegisterCtrlaFieldSeren1Mask  = 0x20
)

// GetSeren1 Serializer 1 Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetSeren1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlaFieldSeren1Mask) != 0
}

// SetSeren1 Serializer 1 Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetSeren1(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x1e)|RegisterCtrlaFieldSeren1Mask)
		r.WaitWrite()
	} else {
		volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x1e)&^RegisterCtrlaFieldSeren1Mask)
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

// GetSeren0 returns the SEREN0 field of v.
func (v RegisterCtrlaValue) GetSeren0() bool {
	return v&RegisterCtrlaFieldSeren0Mask != 0
}

// WithSeren0 returns v with the SEREN0 field set to value.
func (v RegisterCtrlaValue) WithSeren0(value bool) RegisterCtrlaValue {
	if value {
		return v | RegisterCtrlaFieldSeren0Mask
	}
	return v &^ RegisterCtrlaFieldSeren0Mask
}

// GetSeren1 returns the SEREN1 field of v.
func (v RegisterCtrlaValue) GetSeren1() bool {
	return v&RegisterCtrlaFieldSeren1Mask != 0
}

// WithSeren1 returns v with the SEREN1 field set to value.
func (v RegisterCtrlaValue) WithSeren1(value bool) RegisterCtrlaValue {
	if value {
		return v | RegisterCtrlaFieldSeren1Mask
	}
	return v &^ RegisterCtrlaFieldSeren1Mask
}

// WriteComplete reports whether the last write to the register has
// completed: SYNCBUSY.{SWRST, ENABLE, CKEN0, CKEN1, SEREN0, SEREN1} are clear. Until then the register must not be written
// again, and a read may return a stale value.
func (r *RegisterCtrlaType) WriteComplete() bool {
	return volatile.LoadUint16((*uint16)(unsafe.Add(unsafe.Pointer(r), 24)))&0x3f == 0
}

// WaitWrite waits, yielding, until the last write to the register has
// completed (SYNCBUSY.{SWRST, ENABLE, CKEN0, CKEN1, SEREN0, SEREN1} are clear). It does not time out: the peripheral's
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
	RegisterClkctrlFieldFsinvShift = 11
	RegisterClkctrlFieldFsinvMask  = 0x800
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

type RegisterClkctrlFieldSckselEnumType bool

const (
	// RegisterClkctrlFieldSckselEnumMckdiv Divided Master Clock n is used as Serial Clock n source
	RegisterClkctrlFieldSckselEnumMckdiv RegisterClkctrlFieldSckselEnumType = false

	// RegisterClkctrlFieldSckselEnumSckpin SCKn input pin is used as Serial Clock n source
	RegisterClkctrlFieldSckselEnumSckpin RegisterClkctrlFieldSckselEnumType = true

	RegisterClkctrlFieldSckselShift = 12
	RegisterClkctrlFieldSckselMask  = 0x1000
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

type RegisterClkctrlFieldMckselEnumType bool

const (
	// RegisterClkctrlFieldMckselEnumGclk GCLK_I2S_n is used as Master Clock n source
	RegisterClkctrlFieldMckselEnumGclk RegisterClkctrlFieldMckselEnumType = false

	// RegisterClkctrlFieldMckselEnumMckpin MCKn input pin is used as Master Clock n source
	RegisterClkctrlFieldMckselEnumMckpin RegisterClkctrlFieldMckselEnumType = true

	RegisterClkctrlFieldMckselShift = 16
	RegisterClkctrlFieldMckselMask  = 0x10000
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
	RegisterClkctrlFieldMckenShift = 18
	RegisterClkctrlFieldMckenMask  = 0x40000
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
	RegisterClkctrlFieldMckdivShift = 19
	RegisterClkctrlFieldMckdivMask  = 0xf80000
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
	RegisterClkctrlFieldMckoutdivMask  = 0x1f000000
)

// GetMckoutdiv Master Clock Output Division Factor
func (r *RegisterClkctrlType) GetMckoutdiv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkctrlFieldMckoutdivMask) >> RegisterClkctrlFieldMckoutdivShift)
}

// SetMckoutdiv Master Clock Output Division Factor
func (r *RegisterClkctrlType) SetMckoutdiv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkctrlFieldMckoutdivMask)|(uint32(value)<<RegisterClkctrlFieldMckoutdivShift))
}

const (
	RegisterClkctrlFieldFsoutinvShift = 29
	RegisterClkctrlFieldFsoutinvMask  = 0x20000000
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

const (
	RegisterClkctrlFieldSckoutinvShift = 30
	RegisterClkctrlFieldSckoutinvMask  = 0x40000000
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

const (
	RegisterClkctrlFieldMckoutinvShift = 31
	RegisterClkctrlFieldMckoutinvMask  = 0x80000000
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
	RegisterSyncbusyFieldSeren0Shift = 4
	RegisterSyncbusyFieldSeren0Mask  = 0x10
)

// GetSeren0 Serializer 0 Enable Synchronization Status
func (r *RegisterSyncbusyType) GetSeren0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSyncbusyFieldSeren0Mask) != 0
}

const (
	RegisterSyncbusyFieldSeren1Shift = 5
	RegisterSyncbusyFieldSeren1Mask  = 0x20
)

// GetSeren1 Serializer 1 Enable Synchronization Status
func (r *RegisterSyncbusyType) GetSeren1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSyncbusyFieldSeren1Mask) != 0
}

const (
	RegisterSyncbusyFieldData0Shift = 8
	RegisterSyncbusyFieldData0Mask  = 0x100
)

// GetData0 Data 0 Synchronization Status
func (r *RegisterSyncbusyType) GetData0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSyncbusyFieldData0Mask) != 0
}

const (
	RegisterSyncbusyFieldData1Shift = 9
	RegisterSyncbusyFieldData1Mask  = 0x200
)

// GetData1 Data 1 Synchronization Status
func (r *RegisterSyncbusyType) GetData1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSyncbusyFieldData1Mask) != 0
}

// RegisterSerctrlType Serializer n Control
type RegisterSerctrlType uint32

func (r *RegisterSerctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSerctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSerctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSerctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSerctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSerctrlFieldSermodeEnumType uint8

const (
	// RegisterSerctrlFieldSermodeEnumRx Receive
	RegisterSerctrlFieldSermodeEnumRx RegisterSerctrlFieldSermodeEnumType = 0x0

	// RegisterSerctrlFieldSermodeEnumTx Transmit
	RegisterSerctrlFieldSermodeEnumTx RegisterSerctrlFieldSermodeEnumType = 0x1

	// RegisterSerctrlFieldSermodeEnumPdm2 Receive one PDM data on each serial clock edge
	RegisterSerctrlFieldSermodeEnumPdm2 RegisterSerctrlFieldSermodeEnumType = 0x2

	RegisterSerctrlFieldSermodeShift = 0
	RegisterSerctrlFieldSermodeMask  = 0x3
)

// GetSermode Serializer Mode
func (r *RegisterSerctrlType) GetSermode() RegisterSerctrlFieldSermodeEnumType {
	return RegisterSerctrlFieldSermodeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSerctrlFieldSermodeMask) >> RegisterSerctrlFieldSermodeShift)
}

// SetSermode Serializer Mode
func (r *RegisterSerctrlType) SetSermode(value RegisterSerctrlFieldSermodeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSerctrlFieldSermodeMask)|(uint32(value)<<RegisterSerctrlFieldSermodeShift))
}

type RegisterSerctrlFieldTxdefaultEnumType uint8

const (
	// RegisterSerctrlFieldTxdefaultEnumZero Output Default Value is 0
	RegisterSerctrlFieldTxdefaultEnumZero RegisterSerctrlFieldTxdefaultEnumType = 0x0

	// RegisterSerctrlFieldTxdefaultEnumOne Output Default Value is 1
	RegisterSerctrlFieldTxdefaultEnumOne RegisterSerctrlFieldTxdefaultEnumType = 0x1

	// RegisterSerctrlFieldTxdefaultEnumHiz Output Default Value is high impedance
	RegisterSerctrlFieldTxdefaultEnumHiz RegisterSerctrlFieldTxdefaultEnumType = 0x3

	RegisterSerctrlFieldTxdefaultShift = 2
	RegisterSerctrlFieldTxdefaultMask  = 0xc
)

// GetTxdefault Line Default Line when Slot Disabled
func (r *RegisterSerctrlType) GetTxdefault() RegisterSerctrlFieldTxdefaultEnumType {
	return RegisterSerctrlFieldTxdefaultEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSerctrlFieldTxdefaultMask) >> RegisterSerctrlFieldTxdefaultShift)
}

// SetTxdefault Line Default Line when Slot Disabled
func (r *RegisterSerctrlType) SetTxdefault(value RegisterSerctrlFieldTxdefaultEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSerctrlFieldTxdefaultMask)|(uint32(value)<<RegisterSerctrlFieldTxdefaultShift))
}

type RegisterSerctrlFieldTxsameEnumType bool

const (
	// RegisterSerctrlFieldTxsameEnumZero Zero data transmitted in case of underrun
	RegisterSerctrlFieldTxsameEnumZero RegisterSerctrlFieldTxsameEnumType = false

	// RegisterSerctrlFieldTxsameEnumSame Last data transmitted in case of underrun
	RegisterSerctrlFieldTxsameEnumSame RegisterSerctrlFieldTxsameEnumType = true

	RegisterSerctrlFieldTxsameShift = 4
	RegisterSerctrlFieldTxsameMask  = 0x10
)

// GetTxsame Transmit Data when Underrun
func (r *RegisterSerctrlType) GetTxsame() RegisterSerctrlFieldTxsameEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSerctrlFieldTxsameMask) != 0
}

// SetTxsame Transmit Data when Underrun
func (r *RegisterSerctrlType) SetTxsame(value RegisterSerctrlFieldTxsameEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSerctrlFieldTxsameMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSerctrlFieldTxsameMask)
	}
}

type RegisterSerctrlFieldClkselEnumType bool

const (
	// RegisterSerctrlFieldClkselEnumClk0 Use Clock Unit 0
	RegisterSerctrlFieldClkselEnumClk0 RegisterSerctrlFieldClkselEnumType = false

	// RegisterSerctrlFieldClkselEnumClk1 Use Clock Unit 1
	RegisterSerctrlFieldClkselEnumClk1 RegisterSerctrlFieldClkselEnumType = true

	RegisterSerctrlFieldClkselShift = 5
	RegisterSerctrlFieldClkselMask  = 0x20
)

// GetClksel Clock Unit Selection
func (r *RegisterSerctrlType) GetClksel() RegisterSerctrlFieldClkselEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSerctrlFieldClkselMask) != 0
}

// SetClksel Clock Unit Selection
func (r *RegisterSerctrlType) SetClksel(value RegisterSerctrlFieldClkselEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSerctrlFieldClkselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSerctrlFieldClkselMask)
	}
}

type RegisterSerctrlFieldSlotadjEnumType bool

const (
	// RegisterSerctrlFieldSlotadjEnumRight Data is right adjusted in slot
	RegisterSerctrlFieldSlotadjEnumRight RegisterSerctrlFieldSlotadjEnumType = false

	// RegisterSerctrlFieldSlotadjEnumLeft Data is left adjusted in slot
	RegisterSerctrlFieldSlotadjEnumLeft RegisterSerctrlFieldSlotadjEnumType = true

	RegisterSerctrlFieldSlotadjShift = 7
	RegisterSerctrlFieldSlotadjMask  = 0x80
)

// GetSlotadj Data Slot Formatting Adjust
func (r *RegisterSerctrlType) GetSlotadj() RegisterSerctrlFieldSlotadjEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSerctrlFieldSlotadjMask) != 0
}

// SetSlotadj Data Slot Formatting Adjust
func (r *RegisterSerctrlType) SetSlotadj(value RegisterSerctrlFieldSlotadjEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSerctrlFieldSlotadjMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSerctrlFieldSlotadjMask)
	}
}

type RegisterSerctrlFieldDatasizeEnumType uint8

const (
	// RegisterSerctrlFieldDatasizeEnumV_32 32 bits
	RegisterSerctrlFieldDatasizeEnumV_32 RegisterSerctrlFieldDatasizeEnumType = 0x0

	// RegisterSerctrlFieldDatasizeEnumV_24 24 bits
	RegisterSerctrlFieldDatasizeEnumV_24 RegisterSerctrlFieldDatasizeEnumType = 0x1

	// RegisterSerctrlFieldDatasizeEnumV_20 20 bits
	RegisterSerctrlFieldDatasizeEnumV_20 RegisterSerctrlFieldDatasizeEnumType = 0x2

	// RegisterSerctrlFieldDatasizeEnumV_18 18 bits
	RegisterSerctrlFieldDatasizeEnumV_18 RegisterSerctrlFieldDatasizeEnumType = 0x3

	// RegisterSerctrlFieldDatasizeEnumV_16 16 bits
	RegisterSerctrlFieldDatasizeEnumV_16 RegisterSerctrlFieldDatasizeEnumType = 0x4

	// RegisterSerctrlFieldDatasizeEnumV_16c 16 bits compact stereo
	RegisterSerctrlFieldDatasizeEnumV_16c RegisterSerctrlFieldDatasizeEnumType = 0x5

	// RegisterSerctrlFieldDatasizeEnumV_8 8 bits
	RegisterSerctrlFieldDatasizeEnumV_8 RegisterSerctrlFieldDatasizeEnumType = 0x6

	// RegisterSerctrlFieldDatasizeEnumV_8c 8 bits compact stereo
	RegisterSerctrlFieldDatasizeEnumV_8c RegisterSerctrlFieldDatasizeEnumType = 0x7

	RegisterSerctrlFieldDatasizeShift = 8
	RegisterSerctrlFieldDatasizeMask  = 0x700
)

// GetDatasize Data Word Size
func (r *RegisterSerctrlType) GetDatasize() RegisterSerctrlFieldDatasizeEnumType {
	return RegisterSerctrlFieldDatasizeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSerctrlFieldDatasizeMask) >> RegisterSerctrlFieldDatasizeShift)
}

// SetDatasize Data Word Size
func (r *RegisterSerctrlType) SetDatasize(value RegisterSerctrlFieldDatasizeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSerctrlFieldDatasizeMask)|(uint32(value)<<RegisterSerctrlFieldDatasizeShift))
}

type RegisterSerctrlFieldWordadjEnumType bool

const (
	// RegisterSerctrlFieldWordadjEnumRight Data is right adjusted in word
	RegisterSerctrlFieldWordadjEnumRight RegisterSerctrlFieldWordadjEnumType = false

	// RegisterSerctrlFieldWordadjEnumLeft Data is left adjusted in word
	RegisterSerctrlFieldWordadjEnumLeft RegisterSerctrlFieldWordadjEnumType = true

	RegisterSerctrlFieldWordadjShift = 12
	RegisterSerctrlFieldWordadjMask  = 0x1000
)

// GetWordadj Data Word Formatting Adjust
func (r *RegisterSerctrlType) GetWordadj() RegisterSerctrlFieldWordadjEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSerctrlFieldWordadjMask) != 0
}

// SetWordadj Data Word Formatting Adjust
func (r *RegisterSerctrlType) SetWordadj(value RegisterSerctrlFieldWordadjEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSerctrlFieldWordadjMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSerctrlFieldWordadjMask)
	}
}

type RegisterSerctrlFieldExtendEnumType uint8

const (
	// RegisterSerctrlFieldExtendEnumZero Extend with zeroes
	RegisterSerctrlFieldExtendEnumZero RegisterSerctrlFieldExtendEnumType = 0x0

	// RegisterSerctrlFieldExtendEnumOne Extend with ones
	RegisterSerctrlFieldExtendEnumOne RegisterSerctrlFieldExtendEnumType = 0x1

	// RegisterSerctrlFieldExtendEnumMsbit Extend with Most Significant Bit
	RegisterSerctrlFieldExtendEnumMsbit RegisterSerctrlFieldExtendEnumType = 0x2

	// RegisterSerctrlFieldExtendEnumLsbit Extend with Least Significant Bit
	RegisterSerctrlFieldExtendEnumLsbit RegisterSerctrlFieldExtendEnumType = 0x3

	RegisterSerctrlFieldExtendShift = 13
	RegisterSerctrlFieldExtendMask  = 0x6000
)

// GetExtend Data Formatting Bit Extension
func (r *RegisterSerctrlType) GetExtend() RegisterSerctrlFieldExtendEnumType {
	return RegisterSerctrlFieldExtendEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSerctrlFieldExtendMask) >> RegisterSerctrlFieldExtendShift)
}

// SetExtend Data Formatting Bit Extension
func (r *RegisterSerctrlType) SetExtend(value RegisterSerctrlFieldExtendEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSerctrlFieldExtendMask)|(uint32(value)<<RegisterSerctrlFieldExtendShift))
}

type RegisterSerctrlFieldBitrevEnumType bool

const (
	// RegisterSerctrlFieldBitrevEnumMsbit Transfer Data Most Significant Bit (MSB) first (default for I2S protocol)
	RegisterSerctrlFieldBitrevEnumMsbit RegisterSerctrlFieldBitrevEnumType = false

	// RegisterSerctrlFieldBitrevEnumLsbit Transfer Data Least Significant Bit (LSB) first
	RegisterSerctrlFieldBitrevEnumLsbit RegisterSerctrlFieldBitrevEnumType = true

	RegisterSerctrlFieldBitrevShift = 15
	RegisterSerctrlFieldBitrevMask  = 0x8000
)

// GetBitrev Data Formatting Bit Reverse
func (r *RegisterSerctrlType) GetBitrev() RegisterSerctrlFieldBitrevEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSerctrlFieldBitrevMask) != 0
}

// SetBitrev Data Formatting Bit Reverse
func (r *RegisterSerctrlType) SetBitrev(value RegisterSerctrlFieldBitrevEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSerctrlFieldBitrevMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSerctrlFieldBitrevMask)
	}
}

const (
	RegisterSerctrlFieldSlotdis0Shift = 16
	RegisterSerctrlFieldSlotdis0Mask  = 0x10000
)

// GetSlotdis0 Slot 0 Disabled for this Serializer
func (r *RegisterSerctrlType) GetSlotdis0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSerctrlFieldSlotdis0Mask) != 0
}

// SetSlotdis0 Slot 0 Disabled for this Serializer
func (r *RegisterSerctrlType) SetSlotdis0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSerctrlFieldSlotdis0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSerctrlFieldSlotdis0Mask)
	}
}

const (
	RegisterSerctrlFieldSlotdis1Shift = 17
	RegisterSerctrlFieldSlotdis1Mask  = 0x20000
)

// GetSlotdis1 Slot 1 Disabled for this Serializer
func (r *RegisterSerctrlType) GetSlotdis1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSerctrlFieldSlotdis1Mask) != 0
}

// SetSlotdis1 Slot 1 Disabled for this Serializer
func (r *RegisterSerctrlType) SetSlotdis1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSerctrlFieldSlotdis1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSerctrlFieldSlotdis1Mask)
	}
}

const (
	RegisterSerctrlFieldSlotdis2Shift = 18
	RegisterSerctrlFieldSlotdis2Mask  = 0x40000
)

// GetSlotdis2 Slot 2 Disabled for this Serializer
func (r *RegisterSerctrlType) GetSlotdis2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSerctrlFieldSlotdis2Mask) != 0
}

// SetSlotdis2 Slot 2 Disabled for this Serializer
func (r *RegisterSerctrlType) SetSlotdis2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSerctrlFieldSlotdis2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSerctrlFieldSlotdis2Mask)
	}
}

const (
	RegisterSerctrlFieldSlotdis3Shift = 19
	RegisterSerctrlFieldSlotdis3Mask  = 0x80000
)

// GetSlotdis3 Slot 3 Disabled for this Serializer
func (r *RegisterSerctrlType) GetSlotdis3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSerctrlFieldSlotdis3Mask) != 0
}

// SetSlotdis3 Slot 3 Disabled for this Serializer
func (r *RegisterSerctrlType) SetSlotdis3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSerctrlFieldSlotdis3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSerctrlFieldSlotdis3Mask)
	}
}

const (
	RegisterSerctrlFieldSlotdis4Shift = 20
	RegisterSerctrlFieldSlotdis4Mask  = 0x100000
)

// GetSlotdis4 Slot 4 Disabled for this Serializer
func (r *RegisterSerctrlType) GetSlotdis4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSerctrlFieldSlotdis4Mask) != 0
}

// SetSlotdis4 Slot 4 Disabled for this Serializer
func (r *RegisterSerctrlType) SetSlotdis4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSerctrlFieldSlotdis4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSerctrlFieldSlotdis4Mask)
	}
}

const (
	RegisterSerctrlFieldSlotdis5Shift = 21
	RegisterSerctrlFieldSlotdis5Mask  = 0x200000
)

// GetSlotdis5 Slot 5 Disabled for this Serializer
func (r *RegisterSerctrlType) GetSlotdis5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSerctrlFieldSlotdis5Mask) != 0
}

// SetSlotdis5 Slot 5 Disabled for this Serializer
func (r *RegisterSerctrlType) SetSlotdis5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSerctrlFieldSlotdis5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSerctrlFieldSlotdis5Mask)
	}
}

const (
	RegisterSerctrlFieldSlotdis6Shift = 22
	RegisterSerctrlFieldSlotdis6Mask  = 0x400000
)

// GetSlotdis6 Slot 6 Disabled for this Serializer
func (r *RegisterSerctrlType) GetSlotdis6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSerctrlFieldSlotdis6Mask) != 0
}

// SetSlotdis6 Slot 6 Disabled for this Serializer
func (r *RegisterSerctrlType) SetSlotdis6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSerctrlFieldSlotdis6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSerctrlFieldSlotdis6Mask)
	}
}

const (
	RegisterSerctrlFieldSlotdis7Shift = 23
	RegisterSerctrlFieldSlotdis7Mask  = 0x800000
)

// GetSlotdis7 Slot 7 Disabled for this Serializer
func (r *RegisterSerctrlType) GetSlotdis7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSerctrlFieldSlotdis7Mask) != 0
}

// SetSlotdis7 Slot 7 Disabled for this Serializer
func (r *RegisterSerctrlType) SetSlotdis7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSerctrlFieldSlotdis7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSerctrlFieldSlotdis7Mask)
	}
}

type RegisterSerctrlFieldMonoEnumType bool

const (
	// RegisterSerctrlFieldMonoEnumStereo Normal mode
	RegisterSerctrlFieldMonoEnumStereo RegisterSerctrlFieldMonoEnumType = false

	// RegisterSerctrlFieldMonoEnumMono Left channel data is duplicated to right channel
	RegisterSerctrlFieldMonoEnumMono RegisterSerctrlFieldMonoEnumType = true

	RegisterSerctrlFieldMonoShift = 24
	RegisterSerctrlFieldMonoMask  = 0x1000000
)

// GetMono Mono Mode
func (r *RegisterSerctrlType) GetMono() RegisterSerctrlFieldMonoEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSerctrlFieldMonoMask) != 0
}

// SetMono Mono Mode
func (r *RegisterSerctrlType) SetMono(value RegisterSerctrlFieldMonoEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSerctrlFieldMonoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSerctrlFieldMonoMask)
	}
}

type RegisterSerctrlFieldDmaEnumType bool

const (
	// RegisterSerctrlFieldDmaEnumSingle Single DMA channel
	RegisterSerctrlFieldDmaEnumSingle RegisterSerctrlFieldDmaEnumType = false

	// RegisterSerctrlFieldDmaEnumMultiple One DMA channel per data channel
	RegisterSerctrlFieldDmaEnumMultiple RegisterSerctrlFieldDmaEnumType = true

	RegisterSerctrlFieldDmaShift = 25
	RegisterSerctrlFieldDmaMask  = 0x2000000
)

// GetDma Single or Multiple DMA Channels
func (r *RegisterSerctrlType) GetDma() RegisterSerctrlFieldDmaEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSerctrlFieldDmaMask) != 0
}

// SetDma Single or Multiple DMA Channels
func (r *RegisterSerctrlType) SetDma(value RegisterSerctrlFieldDmaEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSerctrlFieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSerctrlFieldDmaMask)
	}
}

const (
	RegisterSerctrlFieldRxloopShift = 26
	RegisterSerctrlFieldRxloopMask  = 0x4000000
)

// GetRxloop Loop-back Test Mode
func (r *RegisterSerctrlType) GetRxloop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSerctrlFieldRxloopMask) != 0
}

// SetRxloop Loop-back Test Mode
func (r *RegisterSerctrlType) SetRxloop(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSerctrlFieldRxloopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSerctrlFieldRxloopMask)
	}
}

// RegisterDataType Data n
type RegisterDataType uint32

func (r *RegisterDataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDataFieldDataShift = 0
	RegisterDataFieldDataMask  = 0xffffffff
)

// GetData Sample Data
func (r *RegisterDataType) GetData() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDataFieldDataMask) >> RegisterDataFieldDataShift)
}

// SetData Sample Data
func (r *RegisterDataType) SetData(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDataFieldDataMask)|(uint32(value)<<RegisterDataFieldDataShift))
}
