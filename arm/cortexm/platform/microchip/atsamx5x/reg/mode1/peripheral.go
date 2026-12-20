//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && (atsame54p20a || atsamd51g18a || atsamd51g19a || atsamd51j18a || atsamd51j19a || atsamd51j20a || atsamd51n19a || atsamd51n20a || atsamd51p19a || atsamd51p20a || atsame51g18a || atsame51g19a || atsame51j18a || atsame51j19a || atsame51j20a || atsame51n19a || atsame51n20a || atsame53j18a || atsame53j19a || atsame53j20a || atsame53n19a || atsame53n20a || atsame54n19a || atsame54n20a || atsame54p19a)

package mode1

import (
	"runtime"
	"unsafe"
	"volatile"
)

var (
	Mode1 = (*_mode1)(unsafe.Pointer(uintptr(0x40002400)))
)

type _mode1 struct {
	Ctrla     RegisterCtrlaType
	Ctrlb     RegisterCtrlbType
	Evctrl    RegisterEvctrlType
	Intenclr  RegisterIntenclrType
	Intenset  RegisterIntensetType
	Intflag   RegisterIntflagType
	Dbgctrl   RegisterDbgctrlType
	_         [1]byte
	Syncbusy  RegisterSyncbusyType
	Freqcorr  RegisterFreqcorrType
	_         [3]byte
	Count     RegisterCountType
	_         [2]byte
	Per       RegisterPerType
	_         [2]byte
	Comp      [4]RegisterCompType
	_         [24]byte
	Gp        [4]RegisterGpType
	_         [16]byte
	Tampctrl  RegisterTampctrlType
	Timestamp RegisterTimestampType
	Tampid    RegisterTampidType
	_         [20]byte
	Bkup      [8]RegisterBkupType
}

// RegisterCtrlaType MODE1 Control A
type RegisterCtrlaType uint16

// Load reads the register. A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

// Store writes value without waiting for the write to complete: see
// StoreAndWait.
func (r *RegisterCtrlaType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
// It waits for the write to complete.
func (r *RegisterCtrlaType) StoreBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xef0e)|mask)
	r.WaitWrite()
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
// It waits for the write to complete.
func (r *RegisterCtrlaType) ClearBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xef0e)&^mask)
	r.WaitWrite()
}

func (r *RegisterCtrlaType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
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
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlaFieldSwrstMask) != 0
}

// SetSwrst Software Reset
//
// The setter waits for the write to complete (see WaitWrite).
//
// SetSwrst sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrlaType) SetSwrst() {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xef0e)|RegisterCtrlaFieldSwrstMask)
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
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlaFieldEnableMask) != 0
}

// SetEnable Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetEnable(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xef0c)|RegisterCtrlaFieldEnableMask)
		r.WaitWrite()
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xef0c)&^RegisterCtrlaFieldEnableMask)
		r.WaitWrite()
	}
}

type RegisterCtrlaFieldModeEnumType uint8

const (
	// RegisterCtrlaFieldModeEnumCount32 Mode 0: 32-bit Counter
	RegisterCtrlaFieldModeEnumCount32 RegisterCtrlaFieldModeEnumType = 0x0

	// RegisterCtrlaFieldModeEnumCount16 Mode 1: 16-bit Counter
	RegisterCtrlaFieldModeEnumCount16 RegisterCtrlaFieldModeEnumType = 0x1

	// RegisterCtrlaFieldModeEnumClock Mode 2: Clock/Calendar
	RegisterCtrlaFieldModeEnumClock RegisterCtrlaFieldModeEnumType = 0x2

	RegisterCtrlaFieldModeShift = 2
	RegisterCtrlaFieldModeMask  = 0xc
)

// GetMode Operating Mode
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetMode() RegisterCtrlaFieldModeEnumType {
	return RegisterCtrlaFieldModeEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCtrlaFieldModeMask) >> RegisterCtrlaFieldModeShift)
}

// SetMode Operating Mode
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetMode(value RegisterCtrlaFieldModeEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xef02)|(uint16(value)<<RegisterCtrlaFieldModeShift))
	r.WaitWrite()
}

type RegisterCtrlaFieldPrescalerEnumType uint8

const (
	// RegisterCtrlaFieldPrescalerEnumOff CLK_RTC_CNT = GCLK_RTC/1
	RegisterCtrlaFieldPrescalerEnumOff RegisterCtrlaFieldPrescalerEnumType = 0x0

	// RegisterCtrlaFieldPrescalerEnumDiv1 CLK_RTC_CNT = GCLK_RTC/1
	RegisterCtrlaFieldPrescalerEnumDiv1 RegisterCtrlaFieldPrescalerEnumType = 0x1

	// RegisterCtrlaFieldPrescalerEnumDiv2 CLK_RTC_CNT = GCLK_RTC/2
	RegisterCtrlaFieldPrescalerEnumDiv2 RegisterCtrlaFieldPrescalerEnumType = 0x2

	// RegisterCtrlaFieldPrescalerEnumDiv4 CLK_RTC_CNT = GCLK_RTC/4
	RegisterCtrlaFieldPrescalerEnumDiv4 RegisterCtrlaFieldPrescalerEnumType = 0x3

	// RegisterCtrlaFieldPrescalerEnumDiv8 CLK_RTC_CNT = GCLK_RTC/8
	RegisterCtrlaFieldPrescalerEnumDiv8 RegisterCtrlaFieldPrescalerEnumType = 0x4

	// RegisterCtrlaFieldPrescalerEnumDiv16 CLK_RTC_CNT = GCLK_RTC/16
	RegisterCtrlaFieldPrescalerEnumDiv16 RegisterCtrlaFieldPrescalerEnumType = 0x5

	// RegisterCtrlaFieldPrescalerEnumDiv32 CLK_RTC_CNT = GCLK_RTC/32
	RegisterCtrlaFieldPrescalerEnumDiv32 RegisterCtrlaFieldPrescalerEnumType = 0x6

	// RegisterCtrlaFieldPrescalerEnumDiv64 CLK_RTC_CNT = GCLK_RTC/64
	RegisterCtrlaFieldPrescalerEnumDiv64 RegisterCtrlaFieldPrescalerEnumType = 0x7

	// RegisterCtrlaFieldPrescalerEnumDiv128 CLK_RTC_CNT = GCLK_RTC/128
	RegisterCtrlaFieldPrescalerEnumDiv128 RegisterCtrlaFieldPrescalerEnumType = 0x8

	// RegisterCtrlaFieldPrescalerEnumDiv256 CLK_RTC_CNT = GCLK_RTC/256
	RegisterCtrlaFieldPrescalerEnumDiv256 RegisterCtrlaFieldPrescalerEnumType = 0x9

	// RegisterCtrlaFieldPrescalerEnumDiv512 CLK_RTC_CNT = GCLK_RTC/512
	RegisterCtrlaFieldPrescalerEnumDiv512 RegisterCtrlaFieldPrescalerEnumType = 0xa

	// RegisterCtrlaFieldPrescalerEnumDiv1024 CLK_RTC_CNT = GCLK_RTC/1024
	RegisterCtrlaFieldPrescalerEnumDiv1024 RegisterCtrlaFieldPrescalerEnumType = 0xb

	RegisterCtrlaFieldPrescalerShift = 8
	RegisterCtrlaFieldPrescalerMask  = 0xf00
)

// GetPrescaler Prescaler
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetPrescaler() RegisterCtrlaFieldPrescalerEnumType {
	return RegisterCtrlaFieldPrescalerEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCtrlaFieldPrescalerMask) >> RegisterCtrlaFieldPrescalerShift)
}

// SetPrescaler Prescaler
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetPrescaler(value RegisterCtrlaFieldPrescalerEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xe00e)|(uint16(value)<<RegisterCtrlaFieldPrescalerShift))
	r.WaitWrite()
}

const (
	RegisterCtrlaFieldBktrstShift = 13
	RegisterCtrlaFieldBktrstMask  = 0x2000
)

// GetBktrst BKUP Registers Reset On Tamper Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetBktrst() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlaFieldBktrstMask) != 0
}

// SetBktrst BKUP Registers Reset On Tamper Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetBktrst(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xcf0e)|RegisterCtrlaFieldBktrstMask)
		r.WaitWrite()
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xcf0e)&^RegisterCtrlaFieldBktrstMask)
		r.WaitWrite()
	}
}

const (
	RegisterCtrlaFieldGptrstShift = 14
	RegisterCtrlaFieldGptrstMask  = 0x4000
)

// GetGptrst GP Registers Reset On Tamper Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetGptrst() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlaFieldGptrstMask) != 0
}

// SetGptrst GP Registers Reset On Tamper Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetGptrst(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xaf0e)|RegisterCtrlaFieldGptrstMask)
		r.WaitWrite()
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xaf0e)&^RegisterCtrlaFieldGptrstMask)
		r.WaitWrite()
	}
}

const (
	RegisterCtrlaFieldCountsyncShift = 15
	RegisterCtrlaFieldCountsyncMask  = 0x8000
)

// GetCountsync Count Read Synchronization Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetCountsync() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlaFieldCountsyncMask) != 0
}

// SetCountsync Count Read Synchronization Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetCountsync(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x6f0e)|RegisterCtrlaFieldCountsyncMask)
		r.WaitWrite()
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x6f0e)&^RegisterCtrlaFieldCountsyncMask)
		r.WaitWrite()
	}
}

// RegisterCtrlaValue is a whole value of the CTRLA register, built with the With
// methods and written with StoreValue. Build values in it rather than
// in a variable of the register type: the register's setters wait on its
// write-synchronization flag, which only the register itself has.
type RegisterCtrlaValue uint16

// LoadValue reads the register. A read may be stale while a write is in
// progress (see WriteComplete).
func (r *RegisterCtrlaType) LoadValue() RegisterCtrlaValue {
	return RegisterCtrlaValue(volatile.LoadUint16((*uint16)(r)))
}

// StoreValue writes v to the register in one store and waits for the
// write to complete (see WaitWrite).
func (r *RegisterCtrlaType) StoreValue(v RegisterCtrlaValue) {
	volatile.StoreUint16((*uint16)(r), uint16(v))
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

// GetMode returns the MODE field of v.
func (v RegisterCtrlaValue) GetMode() RegisterCtrlaFieldModeEnumType {
	return RegisterCtrlaFieldModeEnumType((v & RegisterCtrlaFieldModeMask) >> RegisterCtrlaFieldModeShift)
}

// WithMode returns v with the MODE field set to value.
func (v RegisterCtrlaValue) WithMode(value RegisterCtrlaFieldModeEnumType) RegisterCtrlaValue {
	return (v &^ RegisterCtrlaFieldModeMask) | ((RegisterCtrlaValue(value) << RegisterCtrlaFieldModeShift) & RegisterCtrlaFieldModeMask)
}

// GetPrescaler returns the PRESCALER field of v.
func (v RegisterCtrlaValue) GetPrescaler() RegisterCtrlaFieldPrescalerEnumType {
	return RegisterCtrlaFieldPrescalerEnumType((v & RegisterCtrlaFieldPrescalerMask) >> RegisterCtrlaFieldPrescalerShift)
}

// WithPrescaler returns v with the PRESCALER field set to value.
func (v RegisterCtrlaValue) WithPrescaler(value RegisterCtrlaFieldPrescalerEnumType) RegisterCtrlaValue {
	return (v &^ RegisterCtrlaFieldPrescalerMask) | ((RegisterCtrlaValue(value) << RegisterCtrlaFieldPrescalerShift) & RegisterCtrlaFieldPrescalerMask)
}

// GetBktrst returns the BKTRST field of v.
func (v RegisterCtrlaValue) GetBktrst() bool {
	return v&RegisterCtrlaFieldBktrstMask != 0
}

// WithBktrst returns v with the BKTRST field set to value.
func (v RegisterCtrlaValue) WithBktrst(value bool) RegisterCtrlaValue {
	if value {
		return v | RegisterCtrlaFieldBktrstMask
	}
	return v &^ RegisterCtrlaFieldBktrstMask
}

// GetGptrst returns the GPTRST field of v.
func (v RegisterCtrlaValue) GetGptrst() bool {
	return v&RegisterCtrlaFieldGptrstMask != 0
}

// WithGptrst returns v with the GPTRST field set to value.
func (v RegisterCtrlaValue) WithGptrst(value bool) RegisterCtrlaValue {
	if value {
		return v | RegisterCtrlaFieldGptrstMask
	}
	return v &^ RegisterCtrlaFieldGptrstMask
}

// GetCountsync returns the COUNTSYNC field of v.
func (v RegisterCtrlaValue) GetCountsync() bool {
	return v&RegisterCtrlaFieldCountsyncMask != 0
}

// WithCountsync returns v with the COUNTSYNC field set to value.
func (v RegisterCtrlaValue) WithCountsync(value bool) RegisterCtrlaValue {
	if value {
		return v | RegisterCtrlaFieldCountsyncMask
	}
	return v &^ RegisterCtrlaFieldCountsyncMask
}

// WriteComplete reports whether the last write to the register has
// completed: SYNCBUSY.{SWRST, ENABLE, COUNTSYNC} are clear. Until then the register must not be written
// again, and a read may return a stale value.
func (r *RegisterCtrlaType) WriteComplete() bool {
	return volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), 16)))&0x8003 == 0
}

// WaitWrite waits, yielding, until the last write to the register has
// completed (SYNCBUSY.{SWRST, ENABLE, COUNTSYNC} are clear). It does not time out: the peripheral's
// clock must be running.
func (r *RegisterCtrlaType) WaitWrite() {
	for !(volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), 16)))&0x8003 == 0) {
		runtime.Gosched()
	}
}

// StoreAndWait stores value, then waits for the write to complete (see
// WaitWrite).
func (r *RegisterCtrlaType) StoreAndWait(value uint16) {
	r.Store(value)
	r.WaitWrite()
}

// RegisterCtrlbType MODE1 Control B
type RegisterCtrlbType uint16

func (r *RegisterCtrlbType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterCtrlbType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterCtrlbType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterCtrlbType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterCtrlbType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterCtrlbFieldGp0enShift = 0
	RegisterCtrlbFieldGp0enMask  = 0x1
)

// GetGp0en General Purpose 0 Enable
func (r *RegisterCtrlbType) GetGp0en() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlbFieldGp0enMask) != 0
}

// SetGp0en General Purpose 0 Enable
func (r *RegisterCtrlbType) SetGp0en(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrlbFieldGp0enMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrlbFieldGp0enMask)
	}
}

const (
	RegisterCtrlbFieldGp2enShift = 1
	RegisterCtrlbFieldGp2enMask  = 0x2
)

// GetGp2en General Purpose 2 Enable
func (r *RegisterCtrlbType) GetGp2en() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlbFieldGp2enMask) != 0
}

// SetGp2en General Purpose 2 Enable
func (r *RegisterCtrlbType) SetGp2en(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrlbFieldGp2enMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrlbFieldGp2enMask)
	}
}

const (
	RegisterCtrlbFieldDebmajShift = 4
	RegisterCtrlbFieldDebmajMask  = 0x10
)

// GetDebmaj Debouncer Majority Enable
func (r *RegisterCtrlbType) GetDebmaj() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlbFieldDebmajMask) != 0
}

// SetDebmaj Debouncer Majority Enable
func (r *RegisterCtrlbType) SetDebmaj(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrlbFieldDebmajMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrlbFieldDebmajMask)
	}
}

const (
	RegisterCtrlbFieldDebasyncShift = 5
	RegisterCtrlbFieldDebasyncMask  = 0x20
)

// GetDebasync Debouncer Asynchronous Enable
func (r *RegisterCtrlbType) GetDebasync() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlbFieldDebasyncMask) != 0
}

// SetDebasync Debouncer Asynchronous Enable
func (r *RegisterCtrlbType) SetDebasync(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrlbFieldDebasyncMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrlbFieldDebasyncMask)
	}
}

const (
	RegisterCtrlbFieldRtcoutShift = 6
	RegisterCtrlbFieldRtcoutMask  = 0x40
)

// GetRtcout RTC Output Enable
func (r *RegisterCtrlbType) GetRtcout() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlbFieldRtcoutMask) != 0
}

// SetRtcout RTC Output Enable
func (r *RegisterCtrlbType) SetRtcout(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrlbFieldRtcoutMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrlbFieldRtcoutMask)
	}
}

const (
	RegisterCtrlbFieldDmaenShift = 7
	RegisterCtrlbFieldDmaenMask  = 0x80
)

// GetDmaen DMA Enable
func (r *RegisterCtrlbType) GetDmaen() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlbFieldDmaenMask) != 0
}

// SetDmaen DMA Enable
func (r *RegisterCtrlbType) SetDmaen(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrlbFieldDmaenMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrlbFieldDmaenMask)
	}
}

type RegisterCtrlbFieldDebfEnumType uint8

const (
	// RegisterCtrlbFieldDebfEnumDiv2 CLK_RTC_DEB = CLK_RTC/2
	RegisterCtrlbFieldDebfEnumDiv2 RegisterCtrlbFieldDebfEnumType = 0x0

	// RegisterCtrlbFieldDebfEnumDiv4 CLK_RTC_DEB = CLK_RTC/4
	RegisterCtrlbFieldDebfEnumDiv4 RegisterCtrlbFieldDebfEnumType = 0x1

	// RegisterCtrlbFieldDebfEnumDiv8 CLK_RTC_DEB = CLK_RTC/8
	RegisterCtrlbFieldDebfEnumDiv8 RegisterCtrlbFieldDebfEnumType = 0x2

	// RegisterCtrlbFieldDebfEnumDiv16 CLK_RTC_DEB = CLK_RTC/16
	RegisterCtrlbFieldDebfEnumDiv16 RegisterCtrlbFieldDebfEnumType = 0x3

	// RegisterCtrlbFieldDebfEnumDiv32 CLK_RTC_DEB = CLK_RTC/32
	RegisterCtrlbFieldDebfEnumDiv32 RegisterCtrlbFieldDebfEnumType = 0x4

	// RegisterCtrlbFieldDebfEnumDiv64 CLK_RTC_DEB = CLK_RTC/64
	RegisterCtrlbFieldDebfEnumDiv64 RegisterCtrlbFieldDebfEnumType = 0x5

	// RegisterCtrlbFieldDebfEnumDiv128 CLK_RTC_DEB = CLK_RTC/128
	RegisterCtrlbFieldDebfEnumDiv128 RegisterCtrlbFieldDebfEnumType = 0x6

	// RegisterCtrlbFieldDebfEnumDiv256 CLK_RTC_DEB = CLK_RTC/256
	RegisterCtrlbFieldDebfEnumDiv256 RegisterCtrlbFieldDebfEnumType = 0x7

	RegisterCtrlbFieldDebfShift = 8
	RegisterCtrlbFieldDebfMask  = 0x700
)

// GetDebf Debounce Freqnuency
func (r *RegisterCtrlbType) GetDebf() RegisterCtrlbFieldDebfEnumType {
	return RegisterCtrlbFieldDebfEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCtrlbFieldDebfMask) >> RegisterCtrlbFieldDebfShift)
}

// SetDebf Debounce Freqnuency
func (r *RegisterCtrlbType) SetDebf(value RegisterCtrlbFieldDebfEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCtrlbFieldDebfMask)|(uint16(value)<<RegisterCtrlbFieldDebfShift))
}

type RegisterCtrlbFieldActfEnumType uint8

const (
	// RegisterCtrlbFieldActfEnumDiv2 CLK_RTC_OUT = CLK_RTC/2
	RegisterCtrlbFieldActfEnumDiv2 RegisterCtrlbFieldActfEnumType = 0x0

	// RegisterCtrlbFieldActfEnumDiv4 CLK_RTC_OUT = CLK_RTC/4
	RegisterCtrlbFieldActfEnumDiv4 RegisterCtrlbFieldActfEnumType = 0x1

	// RegisterCtrlbFieldActfEnumDiv8 CLK_RTC_OUT = CLK_RTC/8
	RegisterCtrlbFieldActfEnumDiv8 RegisterCtrlbFieldActfEnumType = 0x2

	// RegisterCtrlbFieldActfEnumDiv16 CLK_RTC_OUT = CLK_RTC/16
	RegisterCtrlbFieldActfEnumDiv16 RegisterCtrlbFieldActfEnumType = 0x3

	// RegisterCtrlbFieldActfEnumDiv32 CLK_RTC_OUT = CLK_RTC/32
	RegisterCtrlbFieldActfEnumDiv32 RegisterCtrlbFieldActfEnumType = 0x4

	// RegisterCtrlbFieldActfEnumDiv64 CLK_RTC_OUT = CLK_RTC/64
	RegisterCtrlbFieldActfEnumDiv64 RegisterCtrlbFieldActfEnumType = 0x5

	// RegisterCtrlbFieldActfEnumDiv128 CLK_RTC_OUT = CLK_RTC/128
	RegisterCtrlbFieldActfEnumDiv128 RegisterCtrlbFieldActfEnumType = 0x6

	// RegisterCtrlbFieldActfEnumDiv256 CLK_RTC_OUT = CLK_RTC/256
	RegisterCtrlbFieldActfEnumDiv256 RegisterCtrlbFieldActfEnumType = 0x7

	RegisterCtrlbFieldActfShift = 12
	RegisterCtrlbFieldActfMask  = 0x7000
)

// GetActf Active Layer Freqnuency
func (r *RegisterCtrlbType) GetActf() RegisterCtrlbFieldActfEnumType {
	return RegisterCtrlbFieldActfEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCtrlbFieldActfMask) >> RegisterCtrlbFieldActfShift)
}

// SetActf Active Layer Freqnuency
func (r *RegisterCtrlbType) SetActf(value RegisterCtrlbFieldActfEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCtrlbFieldActfMask)|(uint16(value)<<RegisterCtrlbFieldActfShift))
}

// RegisterEvctrlType MODE1 Event Control
type RegisterEvctrlType uint32

func (r *RegisterEvctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEvctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEvctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEvctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEvctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEvctrlFieldPereo0Shift = 0
	RegisterEvctrlFieldPereo0Mask  = 0x1
)

// GetPereo0 Periodic Interval 0 Event Output Enable
func (r *RegisterEvctrlType) GetPereo0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldPereo0Mask) != 0
}

// SetPereo0 Periodic Interval 0 Event Output Enable
func (r *RegisterEvctrlType) SetPereo0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldPereo0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldPereo0Mask)
	}
}

const (
	RegisterEvctrlFieldPereo1Shift = 1
	RegisterEvctrlFieldPereo1Mask  = 0x2
)

// GetPereo1 Periodic Interval 1 Event Output Enable
func (r *RegisterEvctrlType) GetPereo1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldPereo1Mask) != 0
}

// SetPereo1 Periodic Interval 1 Event Output Enable
func (r *RegisterEvctrlType) SetPereo1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldPereo1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldPereo1Mask)
	}
}

const (
	RegisterEvctrlFieldPereo2Shift = 2
	RegisterEvctrlFieldPereo2Mask  = 0x4
)

// GetPereo2 Periodic Interval 2 Event Output Enable
func (r *RegisterEvctrlType) GetPereo2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldPereo2Mask) != 0
}

// SetPereo2 Periodic Interval 2 Event Output Enable
func (r *RegisterEvctrlType) SetPereo2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldPereo2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldPereo2Mask)
	}
}

const (
	RegisterEvctrlFieldPereo3Shift = 3
	RegisterEvctrlFieldPereo3Mask  = 0x8
)

// GetPereo3 Periodic Interval 3 Event Output Enable
func (r *RegisterEvctrlType) GetPereo3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldPereo3Mask) != 0
}

// SetPereo3 Periodic Interval 3 Event Output Enable
func (r *RegisterEvctrlType) SetPereo3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldPereo3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldPereo3Mask)
	}
}

const (
	RegisterEvctrlFieldPereo4Shift = 4
	RegisterEvctrlFieldPereo4Mask  = 0x10
)

// GetPereo4 Periodic Interval 4 Event Output Enable
func (r *RegisterEvctrlType) GetPereo4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldPereo4Mask) != 0
}

// SetPereo4 Periodic Interval 4 Event Output Enable
func (r *RegisterEvctrlType) SetPereo4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldPereo4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldPereo4Mask)
	}
}

const (
	RegisterEvctrlFieldPereo5Shift = 5
	RegisterEvctrlFieldPereo5Mask  = 0x20
)

// GetPereo5 Periodic Interval 5 Event Output Enable
func (r *RegisterEvctrlType) GetPereo5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldPereo5Mask) != 0
}

// SetPereo5 Periodic Interval 5 Event Output Enable
func (r *RegisterEvctrlType) SetPereo5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldPereo5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldPereo5Mask)
	}
}

const (
	RegisterEvctrlFieldPereo6Shift = 6
	RegisterEvctrlFieldPereo6Mask  = 0x40
)

// GetPereo6 Periodic Interval 6 Event Output Enable
func (r *RegisterEvctrlType) GetPereo6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldPereo6Mask) != 0
}

// SetPereo6 Periodic Interval 6 Event Output Enable
func (r *RegisterEvctrlType) SetPereo6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldPereo6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldPereo6Mask)
	}
}

const (
	RegisterEvctrlFieldPereo7Shift = 7
	RegisterEvctrlFieldPereo7Mask  = 0x80
)

// GetPereo7 Periodic Interval 7 Event Output Enable
func (r *RegisterEvctrlType) GetPereo7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldPereo7Mask) != 0
}

// SetPereo7 Periodic Interval 7 Event Output Enable
func (r *RegisterEvctrlType) SetPereo7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldPereo7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldPereo7Mask)
	}
}

const (
	RegisterEvctrlFieldCmpeo0Shift = 8
	RegisterEvctrlFieldCmpeo0Mask  = 0x100
)

// GetCmpeo0 Compare 0 Event Output Enable
func (r *RegisterEvctrlType) GetCmpeo0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldCmpeo0Mask) != 0
}

// SetCmpeo0 Compare 0 Event Output Enable
func (r *RegisterEvctrlType) SetCmpeo0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldCmpeo0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldCmpeo0Mask)
	}
}

const (
	RegisterEvctrlFieldCmpeo1Shift = 9
	RegisterEvctrlFieldCmpeo1Mask  = 0x200
)

// GetCmpeo1 Compare 1 Event Output Enable
func (r *RegisterEvctrlType) GetCmpeo1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldCmpeo1Mask) != 0
}

// SetCmpeo1 Compare 1 Event Output Enable
func (r *RegisterEvctrlType) SetCmpeo1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldCmpeo1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldCmpeo1Mask)
	}
}

const (
	RegisterEvctrlFieldCmpeo2Shift = 10
	RegisterEvctrlFieldCmpeo2Mask  = 0x400
)

// GetCmpeo2 Compare 2 Event Output Enable
func (r *RegisterEvctrlType) GetCmpeo2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldCmpeo2Mask) != 0
}

// SetCmpeo2 Compare 2 Event Output Enable
func (r *RegisterEvctrlType) SetCmpeo2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldCmpeo2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldCmpeo2Mask)
	}
}

const (
	RegisterEvctrlFieldCmpeo3Shift = 11
	RegisterEvctrlFieldCmpeo3Mask  = 0x800
)

// GetCmpeo3 Compare 3 Event Output Enable
func (r *RegisterEvctrlType) GetCmpeo3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldCmpeo3Mask) != 0
}

// SetCmpeo3 Compare 3 Event Output Enable
func (r *RegisterEvctrlType) SetCmpeo3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldCmpeo3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldCmpeo3Mask)
	}
}

const (
	RegisterEvctrlFieldTampereoShift = 14
	RegisterEvctrlFieldTampereoMask  = 0x4000
)

// GetTampereo Tamper Event Output Enable
func (r *RegisterEvctrlType) GetTampereo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldTampereoMask) != 0
}

// SetTampereo Tamper Event Output Enable
func (r *RegisterEvctrlType) SetTampereo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldTampereoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldTampereoMask)
	}
}

const (
	RegisterEvctrlFieldOvfeoShift = 15
	RegisterEvctrlFieldOvfeoMask  = 0x8000
)

// GetOvfeo Overflow Event Output Enable
func (r *RegisterEvctrlType) GetOvfeo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldOvfeoMask) != 0
}

// SetOvfeo Overflow Event Output Enable
func (r *RegisterEvctrlType) SetOvfeo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldOvfeoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldOvfeoMask)
	}
}

const (
	RegisterEvctrlFieldTampeveiShift = 16
	RegisterEvctrlFieldTampeveiMask  = 0x10000
)

// GetTampevei Tamper Event Input Enable
func (r *RegisterEvctrlType) GetTampevei() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldTampeveiMask) != 0
}

// SetTampevei Tamper Event Input Enable
func (r *RegisterEvctrlType) SetTampevei(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldTampeveiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldTampeveiMask)
	}
}

// RegisterIntenclrType MODE1 Interrupt Enable Clear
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
	RegisterIntenclrFieldPer0Shift = 0
	RegisterIntenclrFieldPer0Mask  = 0x1
)

// GetPer0 Periodic Interval 0 Interrupt Enable
func (r *RegisterIntenclrType) GetPer0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldPer0Mask) != 0
}

// ClearPer0 Periodic Interval 0 Interrupt Enable
//
// ClearPer0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearPer0() {
	volatile.StoreUint16((*uint16)(r), RegisterIntenclrFieldPer0Mask)
}

const (
	RegisterIntenclrFieldPer1Shift = 1
	RegisterIntenclrFieldPer1Mask  = 0x2
)

// GetPer1 Periodic Interval 1 Interrupt Enable
func (r *RegisterIntenclrType) GetPer1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldPer1Mask) != 0
}

// ClearPer1 Periodic Interval 1 Interrupt Enable
//
// ClearPer1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearPer1() {
	volatile.StoreUint16((*uint16)(r), RegisterIntenclrFieldPer1Mask)
}

const (
	RegisterIntenclrFieldPer2Shift = 2
	RegisterIntenclrFieldPer2Mask  = 0x4
)

// GetPer2 Periodic Interval 2 Interrupt Enable
func (r *RegisterIntenclrType) GetPer2() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldPer2Mask) != 0
}

// ClearPer2 Periodic Interval 2 Interrupt Enable
//
// ClearPer2 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearPer2() {
	volatile.StoreUint16((*uint16)(r), RegisterIntenclrFieldPer2Mask)
}

const (
	RegisterIntenclrFieldPer3Shift = 3
	RegisterIntenclrFieldPer3Mask  = 0x8
)

// GetPer3 Periodic Interval 3 Interrupt Enable
func (r *RegisterIntenclrType) GetPer3() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldPer3Mask) != 0
}

// ClearPer3 Periodic Interval 3 Interrupt Enable
//
// ClearPer3 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearPer3() {
	volatile.StoreUint16((*uint16)(r), RegisterIntenclrFieldPer3Mask)
}

const (
	RegisterIntenclrFieldPer4Shift = 4
	RegisterIntenclrFieldPer4Mask  = 0x10
)

// GetPer4 Periodic Interval 4 Interrupt Enable
func (r *RegisterIntenclrType) GetPer4() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldPer4Mask) != 0
}

// ClearPer4 Periodic Interval 4 Interrupt Enable
//
// ClearPer4 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearPer4() {
	volatile.StoreUint16((*uint16)(r), RegisterIntenclrFieldPer4Mask)
}

const (
	RegisterIntenclrFieldPer5Shift = 5
	RegisterIntenclrFieldPer5Mask  = 0x20
)

// GetPer5 Periodic Interval 5 Interrupt Enable
func (r *RegisterIntenclrType) GetPer5() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldPer5Mask) != 0
}

// ClearPer5 Periodic Interval 5 Interrupt Enable
//
// ClearPer5 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearPer5() {
	volatile.StoreUint16((*uint16)(r), RegisterIntenclrFieldPer5Mask)
}

const (
	RegisterIntenclrFieldPer6Shift = 6
	RegisterIntenclrFieldPer6Mask  = 0x40
)

// GetPer6 Periodic Interval 6 Interrupt Enable
func (r *RegisterIntenclrType) GetPer6() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldPer6Mask) != 0
}

// ClearPer6 Periodic Interval 6 Interrupt Enable
//
// ClearPer6 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearPer6() {
	volatile.StoreUint16((*uint16)(r), RegisterIntenclrFieldPer6Mask)
}

const (
	RegisterIntenclrFieldPer7Shift = 7
	RegisterIntenclrFieldPer7Mask  = 0x80
)

// GetPer7 Periodic Interval 7 Interrupt Enable
func (r *RegisterIntenclrType) GetPer7() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldPer7Mask) != 0
}

// ClearPer7 Periodic Interval 7 Interrupt Enable
//
// ClearPer7 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearPer7() {
	volatile.StoreUint16((*uint16)(r), RegisterIntenclrFieldPer7Mask)
}

const (
	RegisterIntenclrFieldCmp0Shift = 8
	RegisterIntenclrFieldCmp0Mask  = 0x100
)

// GetCmp0 Compare 0 Interrupt Enable
func (r *RegisterIntenclrType) GetCmp0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldCmp0Mask) != 0
}

// ClearCmp0 Compare 0 Interrupt Enable
//
// ClearCmp0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearCmp0() {
	volatile.StoreUint16((*uint16)(r), RegisterIntenclrFieldCmp0Mask)
}

const (
	RegisterIntenclrFieldCmp1Shift = 9
	RegisterIntenclrFieldCmp1Mask  = 0x200
)

// GetCmp1 Compare 1 Interrupt Enable
func (r *RegisterIntenclrType) GetCmp1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldCmp1Mask) != 0
}

// ClearCmp1 Compare 1 Interrupt Enable
//
// ClearCmp1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearCmp1() {
	volatile.StoreUint16((*uint16)(r), RegisterIntenclrFieldCmp1Mask)
}

const (
	RegisterIntenclrFieldCmp2Shift = 10
	RegisterIntenclrFieldCmp2Mask  = 0x400
)

// GetCmp2 Compare 2 Interrupt Enable
func (r *RegisterIntenclrType) GetCmp2() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldCmp2Mask) != 0
}

// ClearCmp2 Compare 2 Interrupt Enable
//
// ClearCmp2 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearCmp2() {
	volatile.StoreUint16((*uint16)(r), RegisterIntenclrFieldCmp2Mask)
}

const (
	RegisterIntenclrFieldCmp3Shift = 11
	RegisterIntenclrFieldCmp3Mask  = 0x800
)

// GetCmp3 Compare 3 Interrupt Enable
func (r *RegisterIntenclrType) GetCmp3() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldCmp3Mask) != 0
}

// ClearCmp3 Compare 3 Interrupt Enable
//
// ClearCmp3 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearCmp3() {
	volatile.StoreUint16((*uint16)(r), RegisterIntenclrFieldCmp3Mask)
}

const (
	RegisterIntenclrFieldTamperShift = 14
	RegisterIntenclrFieldTamperMask  = 0x4000
)

// GetTamper Tamper Enable
func (r *RegisterIntenclrType) GetTamper() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldTamperMask) != 0
}

// ClearTamper Tamper Enable
//
// ClearTamper clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearTamper() {
	volatile.StoreUint16((*uint16)(r), RegisterIntenclrFieldTamperMask)
}

const (
	RegisterIntenclrFieldOvfShift = 15
	RegisterIntenclrFieldOvfMask  = 0x8000
)

// GetOvf Overflow Interrupt Enable
func (r *RegisterIntenclrType) GetOvf() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldOvfMask) != 0
}

// ClearOvf Overflow Interrupt Enable
//
// ClearOvf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearOvf() {
	volatile.StoreUint16((*uint16)(r), RegisterIntenclrFieldOvfMask)
}

// RegisterIntensetType MODE1 Interrupt Enable Set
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
	RegisterIntensetFieldPer0Shift = 0
	RegisterIntensetFieldPer0Mask  = 0x1
)

// GetPer0 Periodic Interval 0 Interrupt Enable
func (r *RegisterIntensetType) GetPer0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldPer0Mask) != 0
}

// SetPer0 Periodic Interval 0 Interrupt Enable
//
// SetPer0 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetPer0() {
	volatile.StoreUint16((*uint16)(r), RegisterIntensetFieldPer0Mask)
}

const (
	RegisterIntensetFieldPer1Shift = 1
	RegisterIntensetFieldPer1Mask  = 0x2
)

// GetPer1 Periodic Interval 1 Interrupt Enable
func (r *RegisterIntensetType) GetPer1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldPer1Mask) != 0
}

// SetPer1 Periodic Interval 1 Interrupt Enable
//
// SetPer1 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetPer1() {
	volatile.StoreUint16((*uint16)(r), RegisterIntensetFieldPer1Mask)
}

const (
	RegisterIntensetFieldPer2Shift = 2
	RegisterIntensetFieldPer2Mask  = 0x4
)

// GetPer2 Periodic Interval 2 Interrupt Enable
func (r *RegisterIntensetType) GetPer2() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldPer2Mask) != 0
}

// SetPer2 Periodic Interval 2 Interrupt Enable
//
// SetPer2 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetPer2() {
	volatile.StoreUint16((*uint16)(r), RegisterIntensetFieldPer2Mask)
}

const (
	RegisterIntensetFieldPer3Shift = 3
	RegisterIntensetFieldPer3Mask  = 0x8
)

// GetPer3 Periodic Interval 3 Interrupt Enable
func (r *RegisterIntensetType) GetPer3() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldPer3Mask) != 0
}

// SetPer3 Periodic Interval 3 Interrupt Enable
//
// SetPer3 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetPer3() {
	volatile.StoreUint16((*uint16)(r), RegisterIntensetFieldPer3Mask)
}

const (
	RegisterIntensetFieldPer4Shift = 4
	RegisterIntensetFieldPer4Mask  = 0x10
)

// GetPer4 Periodic Interval 4 Interrupt Enable
func (r *RegisterIntensetType) GetPer4() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldPer4Mask) != 0
}

// SetPer4 Periodic Interval 4 Interrupt Enable
//
// SetPer4 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetPer4() {
	volatile.StoreUint16((*uint16)(r), RegisterIntensetFieldPer4Mask)
}

const (
	RegisterIntensetFieldPer5Shift = 5
	RegisterIntensetFieldPer5Mask  = 0x20
)

// GetPer5 Periodic Interval 5 Interrupt Enable
func (r *RegisterIntensetType) GetPer5() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldPer5Mask) != 0
}

// SetPer5 Periodic Interval 5 Interrupt Enable
//
// SetPer5 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetPer5() {
	volatile.StoreUint16((*uint16)(r), RegisterIntensetFieldPer5Mask)
}

const (
	RegisterIntensetFieldPer6Shift = 6
	RegisterIntensetFieldPer6Mask  = 0x40
)

// GetPer6 Periodic Interval 6 Interrupt Enable
func (r *RegisterIntensetType) GetPer6() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldPer6Mask) != 0
}

// SetPer6 Periodic Interval 6 Interrupt Enable
//
// SetPer6 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetPer6() {
	volatile.StoreUint16((*uint16)(r), RegisterIntensetFieldPer6Mask)
}

const (
	RegisterIntensetFieldPer7Shift = 7
	RegisterIntensetFieldPer7Mask  = 0x80
)

// GetPer7 Periodic Interval 7 Interrupt Enable
func (r *RegisterIntensetType) GetPer7() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldPer7Mask) != 0
}

// SetPer7 Periodic Interval 7 Interrupt Enable
//
// SetPer7 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetPer7() {
	volatile.StoreUint16((*uint16)(r), RegisterIntensetFieldPer7Mask)
}

const (
	RegisterIntensetFieldCmp0Shift = 8
	RegisterIntensetFieldCmp0Mask  = 0x100
)

// GetCmp0 Compare 0 Interrupt Enable
func (r *RegisterIntensetType) GetCmp0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldCmp0Mask) != 0
}

// SetCmp0 Compare 0 Interrupt Enable
//
// SetCmp0 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetCmp0() {
	volatile.StoreUint16((*uint16)(r), RegisterIntensetFieldCmp0Mask)
}

const (
	RegisterIntensetFieldCmp1Shift = 9
	RegisterIntensetFieldCmp1Mask  = 0x200
)

// GetCmp1 Compare 1 Interrupt Enable
func (r *RegisterIntensetType) GetCmp1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldCmp1Mask) != 0
}

// SetCmp1 Compare 1 Interrupt Enable
//
// SetCmp1 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetCmp1() {
	volatile.StoreUint16((*uint16)(r), RegisterIntensetFieldCmp1Mask)
}

const (
	RegisterIntensetFieldCmp2Shift = 10
	RegisterIntensetFieldCmp2Mask  = 0x400
)

// GetCmp2 Compare 2 Interrupt Enable
func (r *RegisterIntensetType) GetCmp2() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldCmp2Mask) != 0
}

// SetCmp2 Compare 2 Interrupt Enable
//
// SetCmp2 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetCmp2() {
	volatile.StoreUint16((*uint16)(r), RegisterIntensetFieldCmp2Mask)
}

const (
	RegisterIntensetFieldCmp3Shift = 11
	RegisterIntensetFieldCmp3Mask  = 0x800
)

// GetCmp3 Compare 3 Interrupt Enable
func (r *RegisterIntensetType) GetCmp3() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldCmp3Mask) != 0
}

// SetCmp3 Compare 3 Interrupt Enable
//
// SetCmp3 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetCmp3() {
	volatile.StoreUint16((*uint16)(r), RegisterIntensetFieldCmp3Mask)
}

const (
	RegisterIntensetFieldTamperShift = 14
	RegisterIntensetFieldTamperMask  = 0x4000
)

// GetTamper Tamper Enable
func (r *RegisterIntensetType) GetTamper() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldTamperMask) != 0
}

// SetTamper Tamper Enable
//
// SetTamper sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetTamper() {
	volatile.StoreUint16((*uint16)(r), RegisterIntensetFieldTamperMask)
}

const (
	RegisterIntensetFieldOvfShift = 15
	RegisterIntensetFieldOvfMask  = 0x8000
)

// GetOvf Overflow Interrupt Enable
func (r *RegisterIntensetType) GetOvf() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldOvfMask) != 0
}

// SetOvf Overflow Interrupt Enable
//
// SetOvf sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetOvf() {
	volatile.StoreUint16((*uint16)(r), RegisterIntensetFieldOvfMask)
}

// RegisterIntflagType MODE1 Interrupt Flag Status and Clear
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
	RegisterIntflagFieldPer0Shift = 0
	RegisterIntflagFieldPer0Mask  = 0x1
)

// GetPer0 Periodic Interval 0
func (r *RegisterIntflagType) GetPer0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldPer0Mask) != 0
}

// ClearPer0 Periodic Interval 0
//
// ClearPer0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearPer0() {
	volatile.StoreUint16((*uint16)(r), RegisterIntflagFieldPer0Mask)
}

const (
	RegisterIntflagFieldPer1Shift = 1
	RegisterIntflagFieldPer1Mask  = 0x2
)

// GetPer1 Periodic Interval 1
func (r *RegisterIntflagType) GetPer1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldPer1Mask) != 0
}

// ClearPer1 Periodic Interval 1
//
// ClearPer1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearPer1() {
	volatile.StoreUint16((*uint16)(r), RegisterIntflagFieldPer1Mask)
}

const (
	RegisterIntflagFieldPer2Shift = 2
	RegisterIntflagFieldPer2Mask  = 0x4
)

// GetPer2 Periodic Interval 2
func (r *RegisterIntflagType) GetPer2() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldPer2Mask) != 0
}

// ClearPer2 Periodic Interval 2
//
// ClearPer2 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearPer2() {
	volatile.StoreUint16((*uint16)(r), RegisterIntflagFieldPer2Mask)
}

const (
	RegisterIntflagFieldPer3Shift = 3
	RegisterIntflagFieldPer3Mask  = 0x8
)

// GetPer3 Periodic Interval 3
func (r *RegisterIntflagType) GetPer3() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldPer3Mask) != 0
}

// ClearPer3 Periodic Interval 3
//
// ClearPer3 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearPer3() {
	volatile.StoreUint16((*uint16)(r), RegisterIntflagFieldPer3Mask)
}

const (
	RegisterIntflagFieldPer4Shift = 4
	RegisterIntflagFieldPer4Mask  = 0x10
)

// GetPer4 Periodic Interval 4
func (r *RegisterIntflagType) GetPer4() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldPer4Mask) != 0
}

// ClearPer4 Periodic Interval 4
//
// ClearPer4 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearPer4() {
	volatile.StoreUint16((*uint16)(r), RegisterIntflagFieldPer4Mask)
}

const (
	RegisterIntflagFieldPer5Shift = 5
	RegisterIntflagFieldPer5Mask  = 0x20
)

// GetPer5 Periodic Interval 5
func (r *RegisterIntflagType) GetPer5() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldPer5Mask) != 0
}

// ClearPer5 Periodic Interval 5
//
// ClearPer5 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearPer5() {
	volatile.StoreUint16((*uint16)(r), RegisterIntflagFieldPer5Mask)
}

const (
	RegisterIntflagFieldPer6Shift = 6
	RegisterIntflagFieldPer6Mask  = 0x40
)

// GetPer6 Periodic Interval 6
func (r *RegisterIntflagType) GetPer6() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldPer6Mask) != 0
}

// ClearPer6 Periodic Interval 6
//
// ClearPer6 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearPer6() {
	volatile.StoreUint16((*uint16)(r), RegisterIntflagFieldPer6Mask)
}

const (
	RegisterIntflagFieldPer7Shift = 7
	RegisterIntflagFieldPer7Mask  = 0x80
)

// GetPer7 Periodic Interval 7
func (r *RegisterIntflagType) GetPer7() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldPer7Mask) != 0
}

// ClearPer7 Periodic Interval 7
//
// ClearPer7 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearPer7() {
	volatile.StoreUint16((*uint16)(r), RegisterIntflagFieldPer7Mask)
}

const (
	RegisterIntflagFieldCmp0Shift = 8
	RegisterIntflagFieldCmp0Mask  = 0x100
)

// GetCmp0 Compare 0
func (r *RegisterIntflagType) GetCmp0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldCmp0Mask) != 0
}

// ClearCmp0 Compare 0
//
// ClearCmp0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearCmp0() {
	volatile.StoreUint16((*uint16)(r), RegisterIntflagFieldCmp0Mask)
}

const (
	RegisterIntflagFieldCmp1Shift = 9
	RegisterIntflagFieldCmp1Mask  = 0x200
)

// GetCmp1 Compare 1
func (r *RegisterIntflagType) GetCmp1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldCmp1Mask) != 0
}

// ClearCmp1 Compare 1
//
// ClearCmp1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearCmp1() {
	volatile.StoreUint16((*uint16)(r), RegisterIntflagFieldCmp1Mask)
}

const (
	RegisterIntflagFieldCmp2Shift = 10
	RegisterIntflagFieldCmp2Mask  = 0x400
)

// GetCmp2 Compare 2
func (r *RegisterIntflagType) GetCmp2() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldCmp2Mask) != 0
}

// ClearCmp2 Compare 2
//
// ClearCmp2 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearCmp2() {
	volatile.StoreUint16((*uint16)(r), RegisterIntflagFieldCmp2Mask)
}

const (
	RegisterIntflagFieldCmp3Shift = 11
	RegisterIntflagFieldCmp3Mask  = 0x800
)

// GetCmp3 Compare 3
func (r *RegisterIntflagType) GetCmp3() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldCmp3Mask) != 0
}

// ClearCmp3 Compare 3
//
// ClearCmp3 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearCmp3() {
	volatile.StoreUint16((*uint16)(r), RegisterIntflagFieldCmp3Mask)
}

const (
	RegisterIntflagFieldTamperShift = 14
	RegisterIntflagFieldTamperMask  = 0x4000
)

// GetTamper Tamper
func (r *RegisterIntflagType) GetTamper() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldTamperMask) != 0
}

// ClearTamper Tamper
//
// ClearTamper clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearTamper() {
	volatile.StoreUint16((*uint16)(r), RegisterIntflagFieldTamperMask)
}

const (
	RegisterIntflagFieldOvfShift = 15
	RegisterIntflagFieldOvfMask  = 0x8000
)

// GetOvf Overflow
func (r *RegisterIntflagType) GetOvf() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldOvfMask) != 0
}

// ClearOvf Overflow
//
// ClearOvf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearOvf() {
	volatile.StoreUint16((*uint16)(r), RegisterIntflagFieldOvfMask)
}

// RegisterDbgctrlType Debug Control
type RegisterDbgctrlType uint8

func (r *RegisterDbgctrlType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterDbgctrlType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterDbgctrlType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterDbgctrlType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterDbgctrlType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterDbgctrlFieldDbgrunShift = 0
	RegisterDbgctrlFieldDbgrunMask  = 0x1
)

// GetDbgrun Run During Debug
func (r *RegisterDbgctrlType) GetDbgrun() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterDbgctrlFieldDbgrunMask) != 0
}

// SetDbgrun Run During Debug
func (r *RegisterDbgctrlType) SetDbgrun(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterDbgctrlFieldDbgrunMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterDbgctrlFieldDbgrunMask)
	}
}

// RegisterSyncbusyType MODE1 Synchronization Busy Status
type RegisterSyncbusyType uint32

func (r *RegisterSyncbusyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSyncbusyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSyncbusyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSyncbusyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSyncbusyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSyncbusyFieldSwrstShift = 0
	RegisterSyncbusyFieldSwrstMask  = 0x1
)

// GetSwrst Software Reset Bit Busy
func (r *RegisterSyncbusyType) GetSwrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldSwrstMask) != 0
}

const (
	RegisterSyncbusyFieldEnableShift = 1
	RegisterSyncbusyFieldEnableMask  = 0x2
)

// GetEnable Enable Bit Busy
func (r *RegisterSyncbusyType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldEnableMask) != 0
}

const (
	RegisterSyncbusyFieldFreqcorrShift = 2
	RegisterSyncbusyFieldFreqcorrMask  = 0x4
)

// GetFreqcorr FREQCORR Register Busy
func (r *RegisterSyncbusyType) GetFreqcorr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldFreqcorrMask) != 0
}

const (
	RegisterSyncbusyFieldCountShift = 3
	RegisterSyncbusyFieldCountMask  = 0x8
)

// GetCount COUNT Register Busy
func (r *RegisterSyncbusyType) GetCount() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldCountMask) != 0
}

const (
	RegisterSyncbusyFieldPerShift = 4
	RegisterSyncbusyFieldPerMask  = 0x10
)

// GetPer PER Register Busy
func (r *RegisterSyncbusyType) GetPer() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldPerMask) != 0
}

const (
	RegisterSyncbusyFieldComp0Shift = 5
	RegisterSyncbusyFieldComp0Mask  = 0x20
)

// GetComp0 COMP 0 Register Busy
func (r *RegisterSyncbusyType) GetComp0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldComp0Mask) != 0
}

const (
	RegisterSyncbusyFieldComp1Shift = 6
	RegisterSyncbusyFieldComp1Mask  = 0x40
)

// GetComp1 COMP 1 Register Busy
func (r *RegisterSyncbusyType) GetComp1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldComp1Mask) != 0
}

const (
	RegisterSyncbusyFieldComp2Shift = 7
	RegisterSyncbusyFieldComp2Mask  = 0x80
)

// GetComp2 COMP 2 Register Busy
func (r *RegisterSyncbusyType) GetComp2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldComp2Mask) != 0
}

const (
	RegisterSyncbusyFieldComp3Shift = 8
	RegisterSyncbusyFieldComp3Mask  = 0x100
)

// GetComp3 COMP 3 Register Busy
func (r *RegisterSyncbusyType) GetComp3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldComp3Mask) != 0
}

const (
	RegisterSyncbusyFieldCountsyncShift = 15
	RegisterSyncbusyFieldCountsyncMask  = 0x8000
)

// GetCountsync Count Synchronization Enable Bit Busy
func (r *RegisterSyncbusyType) GetCountsync() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldCountsyncMask) != 0
}

const (
	RegisterSyncbusyFieldGp0Shift = 16
	RegisterSyncbusyFieldGp0Mask  = 0x10000
)

// GetGp0 General Purpose 0 Register Busy
func (r *RegisterSyncbusyType) GetGp0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldGp0Mask) != 0
}

const (
	RegisterSyncbusyFieldGp1Shift = 17
	RegisterSyncbusyFieldGp1Mask  = 0x20000
)

// GetGp1 General Purpose 1 Register Busy
func (r *RegisterSyncbusyType) GetGp1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldGp1Mask) != 0
}

const (
	RegisterSyncbusyFieldGp2Shift = 18
	RegisterSyncbusyFieldGp2Mask  = 0x40000
)

// GetGp2 General Purpose 2 Register Busy
func (r *RegisterSyncbusyType) GetGp2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldGp2Mask) != 0
}

const (
	RegisterSyncbusyFieldGp3Shift = 19
	RegisterSyncbusyFieldGp3Mask  = 0x80000
)

// GetGp3 General Purpose 3 Register Busy
func (r *RegisterSyncbusyType) GetGp3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldGp3Mask) != 0
}

// RegisterFreqcorrType Frequency Correction
type RegisterFreqcorrType uint8

// Load reads the register. A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterFreqcorrType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

// Store writes value without waiting for the write to complete: see
// StoreAndWait.
func (r *RegisterFreqcorrType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits sets the bits in mask and waits for the write to complete.
func (r *RegisterFreqcorrType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
	r.WaitWrite()
}

// ClearBits clears the bits in mask and waits for the write to complete.
func (r *RegisterFreqcorrType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
	r.WaitWrite()
}

func (r *RegisterFreqcorrType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterFreqcorrFieldValueShift = 0
	RegisterFreqcorrFieldValueMask  = 0x7f
)

// GetValue Correction Value
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterFreqcorrType) GetValue() uint8 {
	return uint8((volatile.LoadUint8((*uint8)(r)) & RegisterFreqcorrFieldValueMask) >> RegisterFreqcorrFieldValueShift)
}

// SetValue Correction Value
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterFreqcorrType) SetValue(value uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterFreqcorrFieldValueMask)|(uint8(value)<<RegisterFreqcorrFieldValueShift))
	r.WaitWrite()
}

const (
	RegisterFreqcorrFieldSignShift = 7
	RegisterFreqcorrFieldSignMask  = 0x80
)

// GetSign Correction Sign
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterFreqcorrType) GetSign() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterFreqcorrFieldSignMask) != 0
}

// SetSign Correction Sign
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterFreqcorrType) SetSign(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterFreqcorrFieldSignMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterFreqcorrFieldSignMask)
	}
	r.WaitWrite()
}

// RegisterFreqcorrValue is a whole value of the FREQCORR register, built with the With
// methods and written with StoreValue. Build values in it rather than
// in a variable of the register type: the register's setters wait on its
// write-synchronization flag, which only the register itself has.
type RegisterFreqcorrValue uint8

// LoadValue reads the register. A read may be stale while a write is in
// progress (see WriteComplete).
func (r *RegisterFreqcorrType) LoadValue() RegisterFreqcorrValue {
	return RegisterFreqcorrValue(volatile.LoadUint8((*uint8)(r)))
}

// StoreValue writes v to the register in one store and waits for the
// write to complete (see WaitWrite).
func (r *RegisterFreqcorrType) StoreValue(v RegisterFreqcorrValue) {
	volatile.StoreUint8((*uint8)(r), uint8(v))
	r.WaitWrite()
}

// GetValue returns the VALUE field of v.
func (v RegisterFreqcorrValue) GetValue() uint8 {
	return uint8((v & RegisterFreqcorrFieldValueMask) >> RegisterFreqcorrFieldValueShift)
}

// WithValue returns v with the VALUE field set to value.
func (v RegisterFreqcorrValue) WithValue(value uint8) RegisterFreqcorrValue {
	return (v &^ RegisterFreqcorrFieldValueMask) | ((RegisterFreqcorrValue(value) << RegisterFreqcorrFieldValueShift) & RegisterFreqcorrFieldValueMask)
}

// GetSign returns the SIGN field of v.
func (v RegisterFreqcorrValue) GetSign() bool {
	return v&RegisterFreqcorrFieldSignMask != 0
}

// WithSign returns v with the SIGN field set to value.
func (v RegisterFreqcorrValue) WithSign(value bool) RegisterFreqcorrValue {
	if value {
		return v | RegisterFreqcorrFieldSignMask
	}
	return v &^ RegisterFreqcorrFieldSignMask
}

// WriteComplete reports whether the last write to the register has
// completed: SYNCBUSY.FREQCORR is clear. Until then the register must not be written
// again, and a read may return a stale value.
func (r *RegisterFreqcorrType) WriteComplete() bool {
	return volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), -4)))&0x4 == 0
}

// WaitWrite waits, yielding, until the last write to the register has
// completed (SYNCBUSY.FREQCORR is clear). It does not time out: the peripheral's
// clock must be running.
func (r *RegisterFreqcorrType) WaitWrite() {
	for !(volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), -4)))&0x4 == 0) {
		runtime.Gosched()
	}
}

// StoreAndWait stores value, then waits for the write to complete (see
// WaitWrite).
func (r *RegisterFreqcorrType) StoreAndWait(value uint8) {
	r.Store(value)
	r.WaitWrite()
}

// RegisterCountType MODE1 Counter Value
type RegisterCountType uint16

// Load reads the register. A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCountType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

// Store writes value without waiting for the write to complete: see
// StoreAndWait.
func (r *RegisterCountType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

// StoreBits sets the bits in mask and waits for the write to complete.
func (r *RegisterCountType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
	r.WaitWrite()
}

// ClearBits clears the bits in mask and waits for the write to complete.
func (r *RegisterCountType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
	r.WaitWrite()
}

func (r *RegisterCountType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterCountFieldCountShift = 0
	RegisterCountFieldCountMask  = 0xffff
)

// GetCount Counter Value
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCountType) GetCount() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterCountFieldCountMask) >> RegisterCountFieldCountShift)
}

// SetCount Counter Value
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCountType) SetCount(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCountFieldCountMask)|(uint16(value)<<RegisterCountFieldCountShift))
	r.WaitWrite()
}

// RegisterCountValue is a whole value of the COUNT register, built with the With
// methods and written with StoreValue. Build values in it rather than
// in a variable of the register type: the register's setters wait on its
// write-synchronization flag, which only the register itself has.
type RegisterCountValue uint16

// LoadValue reads the register. A read may be stale while a write is in
// progress (see WriteComplete).
func (r *RegisterCountType) LoadValue() RegisterCountValue {
	return RegisterCountValue(volatile.LoadUint16((*uint16)(r)))
}

// StoreValue writes v to the register in one store and waits for the
// write to complete (see WaitWrite).
func (r *RegisterCountType) StoreValue(v RegisterCountValue) {
	volatile.StoreUint16((*uint16)(r), uint16(v))
	r.WaitWrite()
}

// GetCount returns the COUNT field of v.
func (v RegisterCountValue) GetCount() uint16 {
	return uint16((v & RegisterCountFieldCountMask) >> RegisterCountFieldCountShift)
}

// WithCount returns v with the COUNT field set to value.
func (v RegisterCountValue) WithCount(value uint16) RegisterCountValue {
	return (v &^ RegisterCountFieldCountMask) | ((RegisterCountValue(value) << RegisterCountFieldCountShift) & RegisterCountFieldCountMask)
}

// WriteComplete reports whether the last write to the register has
// completed: SYNCBUSY.COUNT is clear. Until then the register must not be written
// again, and a read may return a stale value.
func (r *RegisterCountType) WriteComplete() bool {
	return volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), -8)))&0x8 == 0
}

// WaitWrite waits, yielding, until the last write to the register has
// completed (SYNCBUSY.COUNT is clear). It does not time out: the peripheral's
// clock must be running.
func (r *RegisterCountType) WaitWrite() {
	for !(volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), -8)))&0x8 == 0) {
		runtime.Gosched()
	}
}

// StoreAndWait stores value, then waits for the write to complete (see
// WaitWrite).
func (r *RegisterCountType) StoreAndWait(value uint16) {
	r.Store(value)
	r.WaitWrite()
}

// RegisterPerType MODE1 Counter Period
type RegisterPerType uint16

// Load reads the register. A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPerType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

// Store writes value without waiting for the write to complete: see
// StoreAndWait.
func (r *RegisterPerType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

// StoreBits sets the bits in mask and waits for the write to complete.
func (r *RegisterPerType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
	r.WaitWrite()
}

// ClearBits clears the bits in mask and waits for the write to complete.
func (r *RegisterPerType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
	r.WaitWrite()
}

func (r *RegisterPerType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterPerFieldPerShift = 0
	RegisterPerFieldPerMask  = 0xffff
)

// GetPer Counter Period
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterPerType) GetPer() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterPerFieldPerMask) >> RegisterPerFieldPerShift)
}

// SetPer Counter Period
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterPerType) SetPer(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterPerFieldPerMask)|(uint16(value)<<RegisterPerFieldPerShift))
	r.WaitWrite()
}

// RegisterPerValue is a whole value of the PER register, built with the With
// methods and written with StoreValue. Build values in it rather than
// in a variable of the register type: the register's setters wait on its
// write-synchronization flag, which only the register itself has.
type RegisterPerValue uint16

// LoadValue reads the register. A read may be stale while a write is in
// progress (see WriteComplete).
func (r *RegisterPerType) LoadValue() RegisterPerValue {
	return RegisterPerValue(volatile.LoadUint16((*uint16)(r)))
}

// StoreValue writes v to the register in one store and waits for the
// write to complete (see WaitWrite).
func (r *RegisterPerType) StoreValue(v RegisterPerValue) {
	volatile.StoreUint16((*uint16)(r), uint16(v))
	r.WaitWrite()
}

// GetPer returns the PER field of v.
func (v RegisterPerValue) GetPer() uint16 {
	return uint16((v & RegisterPerFieldPerMask) >> RegisterPerFieldPerShift)
}

// WithPer returns v with the PER field set to value.
func (v RegisterPerValue) WithPer(value uint16) RegisterPerValue {
	return (v &^ RegisterPerFieldPerMask) | ((RegisterPerValue(value) << RegisterPerFieldPerShift) & RegisterPerFieldPerMask)
}

// WriteComplete reports whether the last write to the register has
// completed: SYNCBUSY.PER is clear. Until then the register must not be written
// again, and a read may return a stale value.
func (r *RegisterPerType) WriteComplete() bool {
	return volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), -12)))&0x10 == 0
}

// WaitWrite waits, yielding, until the last write to the register has
// completed (SYNCBUSY.PER is clear). It does not time out: the peripheral's
// clock must be running.
func (r *RegisterPerType) WaitWrite() {
	for !(volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), -12)))&0x10 == 0) {
		runtime.Gosched()
	}
}

// StoreAndWait stores value, then waits for the write to complete (see
// WaitWrite).
func (r *RegisterPerType) StoreAndWait(value uint16) {
	r.Store(value)
	r.WaitWrite()
}

// RegisterCompType MODE1 Compare n Value
type RegisterCompType uint16

func (r *RegisterCompType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterCompType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterCompType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterCompType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterCompType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterCompFieldCompShift = 0
	RegisterCompFieldCompMask  = 0xffff
)

// GetComp Compare Value
func (r *RegisterCompType) GetComp() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterCompFieldCompMask) >> RegisterCompFieldCompShift)
}

// SetComp Compare Value
func (r *RegisterCompType) SetComp(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCompFieldCompMask)|(uint16(value)<<RegisterCompFieldCompShift))
}

// RegisterGpType General Purpose
type RegisterGpType uint32

func (r *RegisterGpType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpFieldGpShift = 0
	RegisterGpFieldGpMask  = 0xffffffff
)

// GetGp General Purpose
func (r *RegisterGpType) GetGp() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterGpFieldGpMask) >> RegisterGpFieldGpShift)
}

// SetGp General Purpose
func (r *RegisterGpType) SetGp(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpFieldGpMask)|(uint32(value)<<RegisterGpFieldGpShift))
}

// RegisterTampctrlType Tamper Control
type RegisterTampctrlType uint32

func (r *RegisterTampctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTampctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTampctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTampctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTampctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTampctrlFieldIn0actEnumType uint8

const (
	// RegisterTampctrlFieldIn0actEnumOff Off (Disabled)
	RegisterTampctrlFieldIn0actEnumOff RegisterTampctrlFieldIn0actEnumType = 0x0

	// RegisterTampctrlFieldIn0actEnumWake Wake without timestamp
	RegisterTampctrlFieldIn0actEnumWake RegisterTampctrlFieldIn0actEnumType = 0x1

	// RegisterTampctrlFieldIn0actEnumCapture Capture timestamp
	RegisterTampctrlFieldIn0actEnumCapture RegisterTampctrlFieldIn0actEnumType = 0x2

	// RegisterTampctrlFieldIn0actEnumActl Compare IN0 to OUT
	RegisterTampctrlFieldIn0actEnumActl RegisterTampctrlFieldIn0actEnumType = 0x3

	RegisterTampctrlFieldIn0actShift = 0
	RegisterTampctrlFieldIn0actMask  = 0x3
)

// GetIn0act Tamper Input 0 Action
func (r *RegisterTampctrlType) GetIn0act() RegisterTampctrlFieldIn0actEnumType {
	return RegisterTampctrlFieldIn0actEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterTampctrlFieldIn0actMask) >> RegisterTampctrlFieldIn0actShift)
}

// SetIn0act Tamper Input 0 Action
func (r *RegisterTampctrlType) SetIn0act(value RegisterTampctrlFieldIn0actEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTampctrlFieldIn0actMask)|(uint32(value)<<RegisterTampctrlFieldIn0actShift))
}

type RegisterTampctrlFieldIn1actEnumType uint8

const (
	// RegisterTampctrlFieldIn1actEnumOff Off (Disabled)
	RegisterTampctrlFieldIn1actEnumOff RegisterTampctrlFieldIn1actEnumType = 0x0

	// RegisterTampctrlFieldIn1actEnumWake Wake without timestamp
	RegisterTampctrlFieldIn1actEnumWake RegisterTampctrlFieldIn1actEnumType = 0x1

	// RegisterTampctrlFieldIn1actEnumCapture Capture timestamp
	RegisterTampctrlFieldIn1actEnumCapture RegisterTampctrlFieldIn1actEnumType = 0x2

	// RegisterTampctrlFieldIn1actEnumActl Compare IN1 to OUT
	RegisterTampctrlFieldIn1actEnumActl RegisterTampctrlFieldIn1actEnumType = 0x3

	RegisterTampctrlFieldIn1actShift = 2
	RegisterTampctrlFieldIn1actMask  = 0xc
)

// GetIn1act Tamper Input 1 Action
func (r *RegisterTampctrlType) GetIn1act() RegisterTampctrlFieldIn1actEnumType {
	return RegisterTampctrlFieldIn1actEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterTampctrlFieldIn1actMask) >> RegisterTampctrlFieldIn1actShift)
}

// SetIn1act Tamper Input 1 Action
func (r *RegisterTampctrlType) SetIn1act(value RegisterTampctrlFieldIn1actEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTampctrlFieldIn1actMask)|(uint32(value)<<RegisterTampctrlFieldIn1actShift))
}

type RegisterTampctrlFieldIn2actEnumType uint8

const (
	// RegisterTampctrlFieldIn2actEnumOff Off (Disabled)
	RegisterTampctrlFieldIn2actEnumOff RegisterTampctrlFieldIn2actEnumType = 0x0

	// RegisterTampctrlFieldIn2actEnumWake Wake without timestamp
	RegisterTampctrlFieldIn2actEnumWake RegisterTampctrlFieldIn2actEnumType = 0x1

	// RegisterTampctrlFieldIn2actEnumCapture Capture timestamp
	RegisterTampctrlFieldIn2actEnumCapture RegisterTampctrlFieldIn2actEnumType = 0x2

	// RegisterTampctrlFieldIn2actEnumActl Compare IN2 to OUT
	RegisterTampctrlFieldIn2actEnumActl RegisterTampctrlFieldIn2actEnumType = 0x3

	RegisterTampctrlFieldIn2actShift = 4
	RegisterTampctrlFieldIn2actMask  = 0x30
)

// GetIn2act Tamper Input 2 Action
func (r *RegisterTampctrlType) GetIn2act() RegisterTampctrlFieldIn2actEnumType {
	return RegisterTampctrlFieldIn2actEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterTampctrlFieldIn2actMask) >> RegisterTampctrlFieldIn2actShift)
}

// SetIn2act Tamper Input 2 Action
func (r *RegisterTampctrlType) SetIn2act(value RegisterTampctrlFieldIn2actEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTampctrlFieldIn2actMask)|(uint32(value)<<RegisterTampctrlFieldIn2actShift))
}

type RegisterTampctrlFieldIn3actEnumType uint8

const (
	// RegisterTampctrlFieldIn3actEnumOff Off (Disabled)
	RegisterTampctrlFieldIn3actEnumOff RegisterTampctrlFieldIn3actEnumType = 0x0

	// RegisterTampctrlFieldIn3actEnumWake Wake without timestamp
	RegisterTampctrlFieldIn3actEnumWake RegisterTampctrlFieldIn3actEnumType = 0x1

	// RegisterTampctrlFieldIn3actEnumCapture Capture timestamp
	RegisterTampctrlFieldIn3actEnumCapture RegisterTampctrlFieldIn3actEnumType = 0x2

	// RegisterTampctrlFieldIn3actEnumActl Compare IN3 to OUT
	RegisterTampctrlFieldIn3actEnumActl RegisterTampctrlFieldIn3actEnumType = 0x3

	RegisterTampctrlFieldIn3actShift = 6
	RegisterTampctrlFieldIn3actMask  = 0xc0
)

// GetIn3act Tamper Input 3 Action
func (r *RegisterTampctrlType) GetIn3act() RegisterTampctrlFieldIn3actEnumType {
	return RegisterTampctrlFieldIn3actEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterTampctrlFieldIn3actMask) >> RegisterTampctrlFieldIn3actShift)
}

// SetIn3act Tamper Input 3 Action
func (r *RegisterTampctrlType) SetIn3act(value RegisterTampctrlFieldIn3actEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTampctrlFieldIn3actMask)|(uint32(value)<<RegisterTampctrlFieldIn3actShift))
}

type RegisterTampctrlFieldIn4actEnumType uint8

const (
	// RegisterTampctrlFieldIn4actEnumOff Off (Disabled)
	RegisterTampctrlFieldIn4actEnumOff RegisterTampctrlFieldIn4actEnumType = 0x0

	// RegisterTampctrlFieldIn4actEnumWake Wake without timestamp
	RegisterTampctrlFieldIn4actEnumWake RegisterTampctrlFieldIn4actEnumType = 0x1

	// RegisterTampctrlFieldIn4actEnumCapture Capture timestamp
	RegisterTampctrlFieldIn4actEnumCapture RegisterTampctrlFieldIn4actEnumType = 0x2

	// RegisterTampctrlFieldIn4actEnumActl Compare IN4 to OUT
	RegisterTampctrlFieldIn4actEnumActl RegisterTampctrlFieldIn4actEnumType = 0x3

	RegisterTampctrlFieldIn4actShift = 8
	RegisterTampctrlFieldIn4actMask  = 0x300
)

// GetIn4act Tamper Input 4 Action
func (r *RegisterTampctrlType) GetIn4act() RegisterTampctrlFieldIn4actEnumType {
	return RegisterTampctrlFieldIn4actEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterTampctrlFieldIn4actMask) >> RegisterTampctrlFieldIn4actShift)
}

// SetIn4act Tamper Input 4 Action
func (r *RegisterTampctrlType) SetIn4act(value RegisterTampctrlFieldIn4actEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTampctrlFieldIn4actMask)|(uint32(value)<<RegisterTampctrlFieldIn4actShift))
}

const (
	RegisterTampctrlFieldTamlvl0Shift = 16
	RegisterTampctrlFieldTamlvl0Mask  = 0x10000
)

// GetTamlvl0 Tamper Level Select 0
func (r *RegisterTampctrlType) GetTamlvl0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTampctrlFieldTamlvl0Mask) != 0
}

// SetTamlvl0 Tamper Level Select 0
func (r *RegisterTampctrlType) SetTamlvl0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTampctrlFieldTamlvl0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTampctrlFieldTamlvl0Mask)
	}
}

const (
	RegisterTampctrlFieldTamlvl1Shift = 17
	RegisterTampctrlFieldTamlvl1Mask  = 0x20000
)

// GetTamlvl1 Tamper Level Select 1
func (r *RegisterTampctrlType) GetTamlvl1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTampctrlFieldTamlvl1Mask) != 0
}

// SetTamlvl1 Tamper Level Select 1
func (r *RegisterTampctrlType) SetTamlvl1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTampctrlFieldTamlvl1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTampctrlFieldTamlvl1Mask)
	}
}

const (
	RegisterTampctrlFieldTamlvl2Shift = 18
	RegisterTampctrlFieldTamlvl2Mask  = 0x40000
)

// GetTamlvl2 Tamper Level Select 2
func (r *RegisterTampctrlType) GetTamlvl2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTampctrlFieldTamlvl2Mask) != 0
}

// SetTamlvl2 Tamper Level Select 2
func (r *RegisterTampctrlType) SetTamlvl2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTampctrlFieldTamlvl2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTampctrlFieldTamlvl2Mask)
	}
}

const (
	RegisterTampctrlFieldTamlvl3Shift = 19
	RegisterTampctrlFieldTamlvl3Mask  = 0x80000
)

// GetTamlvl3 Tamper Level Select 3
func (r *RegisterTampctrlType) GetTamlvl3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTampctrlFieldTamlvl3Mask) != 0
}

// SetTamlvl3 Tamper Level Select 3
func (r *RegisterTampctrlType) SetTamlvl3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTampctrlFieldTamlvl3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTampctrlFieldTamlvl3Mask)
	}
}

const (
	RegisterTampctrlFieldTamlvl4Shift = 20
	RegisterTampctrlFieldTamlvl4Mask  = 0x100000
)

// GetTamlvl4 Tamper Level Select 4
func (r *RegisterTampctrlType) GetTamlvl4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTampctrlFieldTamlvl4Mask) != 0
}

// SetTamlvl4 Tamper Level Select 4
func (r *RegisterTampctrlType) SetTamlvl4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTampctrlFieldTamlvl4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTampctrlFieldTamlvl4Mask)
	}
}

const (
	RegisterTampctrlFieldDebnc0Shift = 24
	RegisterTampctrlFieldDebnc0Mask  = 0x1000000
)

// GetDebnc0 Debouncer Enable 0
func (r *RegisterTampctrlType) GetDebnc0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTampctrlFieldDebnc0Mask) != 0
}

// SetDebnc0 Debouncer Enable 0
func (r *RegisterTampctrlType) SetDebnc0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTampctrlFieldDebnc0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTampctrlFieldDebnc0Mask)
	}
}

const (
	RegisterTampctrlFieldDebnc1Shift = 25
	RegisterTampctrlFieldDebnc1Mask  = 0x2000000
)

// GetDebnc1 Debouncer Enable 1
func (r *RegisterTampctrlType) GetDebnc1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTampctrlFieldDebnc1Mask) != 0
}

// SetDebnc1 Debouncer Enable 1
func (r *RegisterTampctrlType) SetDebnc1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTampctrlFieldDebnc1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTampctrlFieldDebnc1Mask)
	}
}

const (
	RegisterTampctrlFieldDebnc2Shift = 26
	RegisterTampctrlFieldDebnc2Mask  = 0x4000000
)

// GetDebnc2 Debouncer Enable 2
func (r *RegisterTampctrlType) GetDebnc2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTampctrlFieldDebnc2Mask) != 0
}

// SetDebnc2 Debouncer Enable 2
func (r *RegisterTampctrlType) SetDebnc2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTampctrlFieldDebnc2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTampctrlFieldDebnc2Mask)
	}
}

const (
	RegisterTampctrlFieldDebnc3Shift = 27
	RegisterTampctrlFieldDebnc3Mask  = 0x8000000
)

// GetDebnc3 Debouncer Enable 3
func (r *RegisterTampctrlType) GetDebnc3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTampctrlFieldDebnc3Mask) != 0
}

// SetDebnc3 Debouncer Enable 3
func (r *RegisterTampctrlType) SetDebnc3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTampctrlFieldDebnc3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTampctrlFieldDebnc3Mask)
	}
}

const (
	RegisterTampctrlFieldDebnc4Shift = 28
	RegisterTampctrlFieldDebnc4Mask  = 0x10000000
)

// GetDebnc4 Debouncer Enable 4
func (r *RegisterTampctrlType) GetDebnc4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTampctrlFieldDebnc4Mask) != 0
}

// SetDebnc4 Debouncer Enable 4
func (r *RegisterTampctrlType) SetDebnc4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTampctrlFieldDebnc4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTampctrlFieldDebnc4Mask)
	}
}

// RegisterTimestampType MODE1 Timestamp
type RegisterTimestampType uint32

func (r *RegisterTimestampType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimestampType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimestampType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimestampType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimestampType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimestampFieldCountShift = 0
	RegisterTimestampFieldCountMask  = 0xffff
)

// GetCount Count Timestamp Value
func (r *RegisterTimestampType) GetCount() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimestampFieldCountMask) >> RegisterTimestampFieldCountShift)
}

// RegisterTampidType Tamper ID
type RegisterTampidType uint32

func (r *RegisterTampidType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTampidType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTampidType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTampidType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTampidType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTampidFieldTampid0Shift = 0
	RegisterTampidFieldTampid0Mask  = 0x1
)

// GetTampid0 Tamper Input 0 Detected
func (r *RegisterTampidType) GetTampid0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTampidFieldTampid0Mask) != 0
}

// SetTampid0 Tamper Input 0 Detected
func (r *RegisterTampidType) SetTampid0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTampidFieldTampid0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTampidFieldTampid0Mask)
	}
}

const (
	RegisterTampidFieldTampid1Shift = 1
	RegisterTampidFieldTampid1Mask  = 0x2
)

// GetTampid1 Tamper Input 1 Detected
func (r *RegisterTampidType) GetTampid1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTampidFieldTampid1Mask) != 0
}

// SetTampid1 Tamper Input 1 Detected
func (r *RegisterTampidType) SetTampid1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTampidFieldTampid1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTampidFieldTampid1Mask)
	}
}

const (
	RegisterTampidFieldTampid2Shift = 2
	RegisterTampidFieldTampid2Mask  = 0x4
)

// GetTampid2 Tamper Input 2 Detected
func (r *RegisterTampidType) GetTampid2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTampidFieldTampid2Mask) != 0
}

// SetTampid2 Tamper Input 2 Detected
func (r *RegisterTampidType) SetTampid2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTampidFieldTampid2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTampidFieldTampid2Mask)
	}
}

const (
	RegisterTampidFieldTampid3Shift = 3
	RegisterTampidFieldTampid3Mask  = 0x8
)

// GetTampid3 Tamper Input 3 Detected
func (r *RegisterTampidType) GetTampid3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTampidFieldTampid3Mask) != 0
}

// SetTampid3 Tamper Input 3 Detected
func (r *RegisterTampidType) SetTampid3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTampidFieldTampid3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTampidFieldTampid3Mask)
	}
}

const (
	RegisterTampidFieldTampid4Shift = 4
	RegisterTampidFieldTampid4Mask  = 0x10
)

// GetTampid4 Tamper Input 4 Detected
func (r *RegisterTampidType) GetTampid4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTampidFieldTampid4Mask) != 0
}

// SetTampid4 Tamper Input 4 Detected
func (r *RegisterTampidType) SetTampid4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTampidFieldTampid4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTampidFieldTampid4Mask)
	}
}

const (
	RegisterTampidFieldTampevtShift = 31
	RegisterTampidFieldTampevtMask  = 0x80000000
)

// GetTampevt Tamper Event Detected
func (r *RegisterTampidType) GetTampevt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTampidFieldTampevtMask) != 0
}

// SetTampevt Tamper Event Detected
func (r *RegisterTampidType) SetTampevt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTampidFieldTampevtMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTampidFieldTampevtMask)
	}
}

// RegisterBkupType Backup
type RegisterBkupType uint32

func (r *RegisterBkupType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBkupType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBkupType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBkupType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBkupType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBkupFieldBkupShift = 0
	RegisterBkupFieldBkupMask  = 0xffffffff
)

// GetBkup Backup
func (r *RegisterBkupType) GetBkup() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBkupFieldBkupMask) >> RegisterBkupFieldBkupShift)
}

// SetBkup Backup
func (r *RegisterBkupType) SetBkup(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBkupFieldBkupMask)|(uint32(value)<<RegisterBkupFieldBkupShift))
}
