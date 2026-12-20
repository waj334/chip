//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && (atsame54p20a || atsamd51g18a || atsamd51g19a || atsamd51j18a || atsamd51j19a || atsamd51j20a || atsamd51n19a || atsamd51n20a || atsamd51p19a || atsamd51p20a || atsame51g18a || atsame51g19a || atsame51j18a || atsame51j19a || atsame51j20a || atsame51n19a || atsame51n20a || atsame53j18a || atsame53j19a || atsame53j20a || atsame53n19a || atsame53n20a || atsame54n19a || atsame54n20a || atsame54p19a)

package spis

import (
	"runtime"
	"unsafe"
	"volatile"
)

var (
	Spis0 = (*_spis)(unsafe.Pointer(uintptr(0x40003000)))
	Spis1 = (*_spis)(unsafe.Pointer(uintptr(0x40003400)))
	Spis2 = (*_spis)(unsafe.Pointer(uintptr(0x41012000)))
	Spis3 = (*_spis)(unsafe.Pointer(uintptr(0x41014000)))
	Spis4 = (*_spis)(unsafe.Pointer(uintptr(0x43000000)))
	Spis5 = (*_spis)(unsafe.Pointer(uintptr(0x43000400)))
	Spis6 = (*_spis)(unsafe.Pointer(uintptr(0x43000800)))
	Spis7 = (*_spis)(unsafe.Pointer(uintptr(0x43000c00)))

	Instances = [8]*_spis{
		Spis0,
		Spis1,
		Spis2,
		Spis3,
		Spis4,
		Spis5,
		Spis6,
		Spis7,
	}
)

type _spis struct {
	Ctrla    RegisterCtrlaType
	Ctrlb    RegisterCtrlbType
	Ctrlc    RegisterCtrlcType
	Baud     RegisterBaudType
	_        [7]byte
	Intenclr RegisterIntenclrType
	_        [1]byte
	Intenset RegisterIntensetType
	_        [1]byte
	Intflag  RegisterIntflagType
	_        [1]byte
	Status   RegisterStatusType
	Syncbusy RegisterSyncbusyType
	_        [2]byte
	Length   RegisterLengthType
	Addr     RegisterAddrType
	Data     RegisterDataType
	_        [4]byte
	Dbgctrl  RegisterDbgctrlType
}

// RegisterCtrlaType SPIS Control A
type RegisterCtrlaType uint32

// Load reads the register. A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

// Store writes value without waiting for the write to complete: see
// StoreAndWait.
func (r *RegisterCtrlaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
// It waits for the write to complete.
func (r *RegisterCtrlaType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7f33019e)|mask)
	r.WaitWrite()
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
// It waits for the write to complete.
func (r *RegisterCtrlaType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7f33019e)&^mask)
	r.WaitWrite()
}

func (r *RegisterCtrlaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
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
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldSwrstMask) != 0
}

// SetSwrst Software Reset
//
// The setter waits for the write to complete (see WaitWrite).
//
// SetSwrst sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrlaType) SetSwrst() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7f33019e)|RegisterCtrlaFieldSwrstMask)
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
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldEnableMask) != 0
}

// SetEnable Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7f33019c)|RegisterCtrlaFieldEnableMask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7f33019c)&^RegisterCtrlaFieldEnableMask)
		r.WaitWrite()
	}
}

type RegisterCtrlaFieldModeEnumType uint8

const (
	// RegisterCtrlaFieldModeEnumUsart_ext_clk USART with external clock
	RegisterCtrlaFieldModeEnumUsart_ext_clk RegisterCtrlaFieldModeEnumType = 0x0

	// RegisterCtrlaFieldModeEnumUsart_int_clk USART with internal clock
	RegisterCtrlaFieldModeEnumUsart_int_clk RegisterCtrlaFieldModeEnumType = 0x1

	// RegisterCtrlaFieldModeEnumSpi_slave SPI in slave operation
	RegisterCtrlaFieldModeEnumSpi_slave RegisterCtrlaFieldModeEnumType = 0x2

	// RegisterCtrlaFieldModeEnumSpi_master SPI in master operation
	RegisterCtrlaFieldModeEnumSpi_master RegisterCtrlaFieldModeEnumType = 0x3

	// RegisterCtrlaFieldModeEnumI2c_slave I2C slave operation
	RegisterCtrlaFieldModeEnumI2c_slave RegisterCtrlaFieldModeEnumType = 0x4

	// RegisterCtrlaFieldModeEnumI2c_master I2C master operation
	RegisterCtrlaFieldModeEnumI2c_master RegisterCtrlaFieldModeEnumType = 0x5

	RegisterCtrlaFieldModeShift = 2
	RegisterCtrlaFieldModeMask  = 0x1c
)

// GetMode Operating Mode
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetMode() RegisterCtrlaFieldModeEnumType {
	return RegisterCtrlaFieldModeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldModeMask) >> RegisterCtrlaFieldModeShift)
}

// SetMode Operating Mode
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetMode(value RegisterCtrlaFieldModeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7f330182)|(uint32(value)<<RegisterCtrlaFieldModeShift))
	r.WaitWrite()
}

const (
	RegisterCtrlaFieldRunstdbyShift = 7
	RegisterCtrlaFieldRunstdbyMask  = 0x80
)

// GetRunstdby Run during Standby
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetRunstdby() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldRunstdbyMask) != 0
}

// SetRunstdby Run during Standby
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetRunstdby(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7f33011e)|RegisterCtrlaFieldRunstdbyMask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7f33011e)&^RegisterCtrlaFieldRunstdbyMask)
		r.WaitWrite()
	}
}

const (
	RegisterCtrlaFieldIbonShift = 8
	RegisterCtrlaFieldIbonMask  = 0x100
)

// GetIbon Immediate Buffer Overflow Notification
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetIbon() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldIbonMask) != 0
}

// SetIbon Immediate Buffer Overflow Notification
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetIbon(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7f33009e)|RegisterCtrlaFieldIbonMask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7f33009e)&^RegisterCtrlaFieldIbonMask)
		r.WaitWrite()
	}
}

type RegisterCtrlaFieldDopoEnumType uint8

const (
	// RegisterCtrlaFieldDopoEnumPad0 DO on PAD[0], SCK on PAD[1] and SS on PAD[2]
	RegisterCtrlaFieldDopoEnumPad0 RegisterCtrlaFieldDopoEnumType = 0x0

	// RegisterCtrlaFieldDopoEnumPad2 DO on PAD[3], SCK on PAD[1] and SS on PAD[2]
	RegisterCtrlaFieldDopoEnumPad2 RegisterCtrlaFieldDopoEnumType = 0x2

	RegisterCtrlaFieldDopoShift = 16
	RegisterCtrlaFieldDopoMask  = 0x30000
)

// GetDopo Data Out Pinout
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetDopo() RegisterCtrlaFieldDopoEnumType {
	return RegisterCtrlaFieldDopoEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldDopoMask) >> RegisterCtrlaFieldDopoShift)
}

// SetDopo Data Out Pinout
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetDopo(value RegisterCtrlaFieldDopoEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7f30019e)|(uint32(value)<<RegisterCtrlaFieldDopoShift))
	r.WaitWrite()
}

type RegisterCtrlaFieldDipoEnumType uint8

const (
	// RegisterCtrlaFieldDipoEnumPad0 SERCOM PAD[0] is used as data input
	RegisterCtrlaFieldDipoEnumPad0 RegisterCtrlaFieldDipoEnumType = 0x0

	// RegisterCtrlaFieldDipoEnumPad1 SERCOM PAD[1] is used as data input
	RegisterCtrlaFieldDipoEnumPad1 RegisterCtrlaFieldDipoEnumType = 0x1

	// RegisterCtrlaFieldDipoEnumPad2 SERCOM PAD[2] is used as data input
	RegisterCtrlaFieldDipoEnumPad2 RegisterCtrlaFieldDipoEnumType = 0x2

	// RegisterCtrlaFieldDipoEnumPad3 SERCOM PAD[3] is used as data input
	RegisterCtrlaFieldDipoEnumPad3 RegisterCtrlaFieldDipoEnumType = 0x3

	RegisterCtrlaFieldDipoShift = 20
	RegisterCtrlaFieldDipoMask  = 0x300000
)

// GetDipo Data In Pinout
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetDipo() RegisterCtrlaFieldDipoEnumType {
	return RegisterCtrlaFieldDipoEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldDipoMask) >> RegisterCtrlaFieldDipoShift)
}

// SetDipo Data In Pinout
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetDipo(value RegisterCtrlaFieldDipoEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7f03019e)|(uint32(value)<<RegisterCtrlaFieldDipoShift))
	r.WaitWrite()
}

type RegisterCtrlaFieldFormEnumType uint8

const (
	// RegisterCtrlaFieldFormEnumSpi_frame SPI Frame
	RegisterCtrlaFieldFormEnumSpi_frame RegisterCtrlaFieldFormEnumType = 0x0

	// RegisterCtrlaFieldFormEnumSpi_frame_with_addr SPI Frame with Addr
	RegisterCtrlaFieldFormEnumSpi_frame_with_addr RegisterCtrlaFieldFormEnumType = 0x2

	RegisterCtrlaFieldFormShift = 24
	RegisterCtrlaFieldFormMask  = 0xf000000
)

// GetForm Frame Format
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetForm() RegisterCtrlaFieldFormEnumType {
	return RegisterCtrlaFieldFormEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldFormMask) >> RegisterCtrlaFieldFormShift)
}

// SetForm Frame Format
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetForm(value RegisterCtrlaFieldFormEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7033019e)|(uint32(value)<<RegisterCtrlaFieldFormShift))
	r.WaitWrite()
}

type RegisterCtrlaFieldCphaEnumType bool

const (
	// RegisterCtrlaFieldCphaEnumLeading_edge The data is sampled on a leading SCK edge and changed on a trailing SCK edge
	RegisterCtrlaFieldCphaEnumLeading_edge RegisterCtrlaFieldCphaEnumType = false

	// RegisterCtrlaFieldCphaEnumTrailing_edge The data is sampled on a trailing SCK edge and changed on a leading SCK edge
	RegisterCtrlaFieldCphaEnumTrailing_edge RegisterCtrlaFieldCphaEnumType = true

	RegisterCtrlaFieldCphaShift = 28
	RegisterCtrlaFieldCphaMask  = 0x10000000
)

// GetCpha Clock Phase
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetCpha() RegisterCtrlaFieldCphaEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldCphaMask) != 0
}

// SetCpha Clock Phase
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetCpha(value RegisterCtrlaFieldCphaEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x6f33019e)|RegisterCtrlaFieldCphaMask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x6f33019e)&^RegisterCtrlaFieldCphaMask)
		r.WaitWrite()
	}
}

type RegisterCtrlaFieldCpolEnumType bool

const (
	// RegisterCtrlaFieldCpolEnumIdle_low SCK is low when idle
	RegisterCtrlaFieldCpolEnumIdle_low RegisterCtrlaFieldCpolEnumType = false

	// RegisterCtrlaFieldCpolEnumIdle_high SCK is high when idle
	RegisterCtrlaFieldCpolEnumIdle_high RegisterCtrlaFieldCpolEnumType = true

	RegisterCtrlaFieldCpolShift = 29
	RegisterCtrlaFieldCpolMask  = 0x20000000
)

// GetCpol Clock Polarity
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetCpol() RegisterCtrlaFieldCpolEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldCpolMask) != 0
}

// SetCpol Clock Polarity
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetCpol(value RegisterCtrlaFieldCpolEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x5f33019e)|RegisterCtrlaFieldCpolMask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x5f33019e)&^RegisterCtrlaFieldCpolMask)
		r.WaitWrite()
	}
}

type RegisterCtrlaFieldDordEnumType bool

const (
	// RegisterCtrlaFieldDordEnumMsb MSB is transferred first
	RegisterCtrlaFieldDordEnumMsb RegisterCtrlaFieldDordEnumType = false

	// RegisterCtrlaFieldDordEnumLsb LSB is transferred first
	RegisterCtrlaFieldDordEnumLsb RegisterCtrlaFieldDordEnumType = true

	RegisterCtrlaFieldDordShift = 30
	RegisterCtrlaFieldDordMask  = 0x40000000
)

// GetDord Data Order
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetDord() RegisterCtrlaFieldDordEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldDordMask) != 0
}

// SetDord Data Order
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetDord(value RegisterCtrlaFieldDordEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f33019e)|RegisterCtrlaFieldDordMask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f33019e)&^RegisterCtrlaFieldDordMask)
		r.WaitWrite()
	}
}

// RegisterCtrlaValue is a whole value of the CTRLA register, built with the With
// methods and written with StoreValue. Build values in it rather than
// in a variable of the register type: the register's setters wait on its
// write-synchronization flag, which only the register itself has.
type RegisterCtrlaValue uint32

// LoadValue reads the register. A read may be stale while a write is in
// progress (see WriteComplete).
func (r *RegisterCtrlaType) LoadValue() RegisterCtrlaValue {
	return RegisterCtrlaValue(volatile.LoadUint32((*uint32)(r)))
}

// StoreValue writes v to the register in one store and waits for the
// write to complete (see WaitWrite).
func (r *RegisterCtrlaType) StoreValue(v RegisterCtrlaValue) {
	volatile.StoreUint32((*uint32)(r), uint32(v))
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

// GetRunstdby returns the RUNSTDBY field of v.
func (v RegisterCtrlaValue) GetRunstdby() bool {
	return v&RegisterCtrlaFieldRunstdbyMask != 0
}

// WithRunstdby returns v with the RUNSTDBY field set to value.
func (v RegisterCtrlaValue) WithRunstdby(value bool) RegisterCtrlaValue {
	if value {
		return v | RegisterCtrlaFieldRunstdbyMask
	}
	return v &^ RegisterCtrlaFieldRunstdbyMask
}

// GetIbon returns the IBON field of v.
func (v RegisterCtrlaValue) GetIbon() bool {
	return v&RegisterCtrlaFieldIbonMask != 0
}

// WithIbon returns v with the IBON field set to value.
func (v RegisterCtrlaValue) WithIbon(value bool) RegisterCtrlaValue {
	if value {
		return v | RegisterCtrlaFieldIbonMask
	}
	return v &^ RegisterCtrlaFieldIbonMask
}

// GetDopo returns the DOPO field of v.
func (v RegisterCtrlaValue) GetDopo() RegisterCtrlaFieldDopoEnumType {
	return RegisterCtrlaFieldDopoEnumType((v & RegisterCtrlaFieldDopoMask) >> RegisterCtrlaFieldDopoShift)
}

// WithDopo returns v with the DOPO field set to value.
func (v RegisterCtrlaValue) WithDopo(value RegisterCtrlaFieldDopoEnumType) RegisterCtrlaValue {
	return (v &^ RegisterCtrlaFieldDopoMask) | ((RegisterCtrlaValue(value) << RegisterCtrlaFieldDopoShift) & RegisterCtrlaFieldDopoMask)
}

// GetDipo returns the DIPO field of v.
func (v RegisterCtrlaValue) GetDipo() RegisterCtrlaFieldDipoEnumType {
	return RegisterCtrlaFieldDipoEnumType((v & RegisterCtrlaFieldDipoMask) >> RegisterCtrlaFieldDipoShift)
}

// WithDipo returns v with the DIPO field set to value.
func (v RegisterCtrlaValue) WithDipo(value RegisterCtrlaFieldDipoEnumType) RegisterCtrlaValue {
	return (v &^ RegisterCtrlaFieldDipoMask) | ((RegisterCtrlaValue(value) << RegisterCtrlaFieldDipoShift) & RegisterCtrlaFieldDipoMask)
}

// GetForm returns the FORM field of v.
func (v RegisterCtrlaValue) GetForm() RegisterCtrlaFieldFormEnumType {
	return RegisterCtrlaFieldFormEnumType((v & RegisterCtrlaFieldFormMask) >> RegisterCtrlaFieldFormShift)
}

// WithForm returns v with the FORM field set to value.
func (v RegisterCtrlaValue) WithForm(value RegisterCtrlaFieldFormEnumType) RegisterCtrlaValue {
	return (v &^ RegisterCtrlaFieldFormMask) | ((RegisterCtrlaValue(value) << RegisterCtrlaFieldFormShift) & RegisterCtrlaFieldFormMask)
}

// GetCpha returns the CPHA field of v.
func (v RegisterCtrlaValue) GetCpha() RegisterCtrlaFieldCphaEnumType {
	return RegisterCtrlaFieldCphaEnumType(v&RegisterCtrlaFieldCphaMask != 0)
}

// WithCpha returns v with the CPHA field set to value.
func (v RegisterCtrlaValue) WithCpha(value RegisterCtrlaFieldCphaEnumType) RegisterCtrlaValue {
	if value {
		return v | RegisterCtrlaFieldCphaMask
	}
	return v &^ RegisterCtrlaFieldCphaMask
}

// GetCpol returns the CPOL field of v.
func (v RegisterCtrlaValue) GetCpol() RegisterCtrlaFieldCpolEnumType {
	return RegisterCtrlaFieldCpolEnumType(v&RegisterCtrlaFieldCpolMask != 0)
}

// WithCpol returns v with the CPOL field set to value.
func (v RegisterCtrlaValue) WithCpol(value RegisterCtrlaFieldCpolEnumType) RegisterCtrlaValue {
	if value {
		return v | RegisterCtrlaFieldCpolMask
	}
	return v &^ RegisterCtrlaFieldCpolMask
}

// GetDord returns the DORD field of v.
func (v RegisterCtrlaValue) GetDord() RegisterCtrlaFieldDordEnumType {
	return RegisterCtrlaFieldDordEnumType(v&RegisterCtrlaFieldDordMask != 0)
}

// WithDord returns v with the DORD field set to value.
func (v RegisterCtrlaValue) WithDord(value RegisterCtrlaFieldDordEnumType) RegisterCtrlaValue {
	if value {
		return v | RegisterCtrlaFieldDordMask
	}
	return v &^ RegisterCtrlaFieldDordMask
}

// WriteComplete reports whether the last write to the register has
// completed: SYNCBUSY.{SWRST, ENABLE} are clear. Until then the register must not be written
// again, and a read may return a stale value.
func (r *RegisterCtrlaType) WriteComplete() bool {
	return volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), 28)))&0x3 == 0
}

// WaitWrite waits, yielding, until the last write to the register has
// completed (SYNCBUSY.{SWRST, ENABLE} are clear). It does not time out: the peripheral's
// clock must be running.
func (r *RegisterCtrlaType) WaitWrite() {
	for !(volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), 28)))&0x3 == 0) {
		runtime.Gosched()
	}
}

// StoreAndWait stores value, then waits for the write to complete (see
// WaitWrite).
func (r *RegisterCtrlaType) StoreAndWait(value uint32) {
	r.Store(value)
	r.WaitWrite()
}

// RegisterCtrlbType SPIS Control B
type RegisterCtrlbType uint32

// Load reads the register. A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlbType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

// Store writes value without waiting for the write to complete: see
// StoreAndWait.
func (r *RegisterCtrlbType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits sets the bits in mask and waits for the write to complete.
func (r *RegisterCtrlbType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
	r.WaitWrite()
}

// ClearBits clears the bits in mask and waits for the write to complete.
func (r *RegisterCtrlbType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
	r.WaitWrite()
}

func (r *RegisterCtrlbType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCtrlbFieldChsizeEnumType uint8

const (
	// RegisterCtrlbFieldChsizeEnumV_8_bit 8 bits
	RegisterCtrlbFieldChsizeEnumV_8_bit RegisterCtrlbFieldChsizeEnumType = 0x0

	// RegisterCtrlbFieldChsizeEnumV_9_bit 9 bits
	RegisterCtrlbFieldChsizeEnumV_9_bit RegisterCtrlbFieldChsizeEnumType = 0x1

	RegisterCtrlbFieldChsizeShift = 0
	RegisterCtrlbFieldChsizeMask  = 0x7
)

// GetChsize Character Size
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlbType) GetChsize() RegisterCtrlbFieldChsizeEnumType {
	return RegisterCtrlbFieldChsizeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlbFieldChsizeMask) >> RegisterCtrlbFieldChsizeShift)
}

// SetChsize Character Size
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlbType) SetChsize(value RegisterCtrlbFieldChsizeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlbFieldChsizeMask)|(uint32(value)<<RegisterCtrlbFieldChsizeShift))
	r.WaitWrite()
}

const (
	RegisterCtrlbFieldPloadenShift = 6
	RegisterCtrlbFieldPloadenMask  = 0x40
)

// GetPloaden Data Preload Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlbType) GetPloaden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlbFieldPloadenMask) != 0
}

// SetPloaden Data Preload Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlbType) SetPloaden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlbFieldPloadenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlbFieldPloadenMask)
	}
	r.WaitWrite()
}

const (
	RegisterCtrlbFieldSsdeShift = 9
	RegisterCtrlbFieldSsdeMask  = 0x200
)

// GetSsde Slave Select Low Detect Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlbType) GetSsde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlbFieldSsdeMask) != 0
}

// SetSsde Slave Select Low Detect Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlbType) SetSsde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlbFieldSsdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlbFieldSsdeMask)
	}
	r.WaitWrite()
}

const (
	RegisterCtrlbFieldMssenShift = 13
	RegisterCtrlbFieldMssenMask  = 0x2000
)

// GetMssen Master Slave Select Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlbType) GetMssen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlbFieldMssenMask) != 0
}

// SetMssen Master Slave Select Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlbType) SetMssen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlbFieldMssenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlbFieldMssenMask)
	}
	r.WaitWrite()
}

type RegisterCtrlbFieldAmodeEnumType uint8

const (
	// RegisterCtrlbFieldAmodeEnumMask SPI Address mask
	RegisterCtrlbFieldAmodeEnumMask RegisterCtrlbFieldAmodeEnumType = 0x0

	// RegisterCtrlbFieldAmodeEnumV_2_addresses Two unique Addressess
	RegisterCtrlbFieldAmodeEnumV_2_addresses RegisterCtrlbFieldAmodeEnumType = 0x1

	// RegisterCtrlbFieldAmodeEnumRange Address Range
	RegisterCtrlbFieldAmodeEnumRange RegisterCtrlbFieldAmodeEnumType = 0x2

	RegisterCtrlbFieldAmodeShift = 14
	RegisterCtrlbFieldAmodeMask  = 0xc000
)

// GetAmode Address Mode
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlbType) GetAmode() RegisterCtrlbFieldAmodeEnumType {
	return RegisterCtrlbFieldAmodeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlbFieldAmodeMask) >> RegisterCtrlbFieldAmodeShift)
}

// SetAmode Address Mode
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlbType) SetAmode(value RegisterCtrlbFieldAmodeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlbFieldAmodeMask)|(uint32(value)<<RegisterCtrlbFieldAmodeShift))
	r.WaitWrite()
}

const (
	RegisterCtrlbFieldRxenShift = 17
	RegisterCtrlbFieldRxenMask  = 0x20000
)

// GetRxen Receiver Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlbType) GetRxen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlbFieldRxenMask) != 0
}

// SetRxen Receiver Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlbType) SetRxen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlbFieldRxenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlbFieldRxenMask)
	}
	r.WaitWrite()
}

// RegisterCtrlbValue is a whole value of the CTRLB register, built with the With
// methods and written with StoreValue. Build values in it rather than
// in a variable of the register type: the register's setters wait on its
// write-synchronization flag, which only the register itself has.
type RegisterCtrlbValue uint32

// LoadValue reads the register. A read may be stale while a write is in
// progress (see WriteComplete).
func (r *RegisterCtrlbType) LoadValue() RegisterCtrlbValue {
	return RegisterCtrlbValue(volatile.LoadUint32((*uint32)(r)))
}

// StoreValue writes v to the register in one store and waits for the
// write to complete (see WaitWrite).
func (r *RegisterCtrlbType) StoreValue(v RegisterCtrlbValue) {
	volatile.StoreUint32((*uint32)(r), uint32(v))
	r.WaitWrite()
}

// GetChsize returns the CHSIZE field of v.
func (v RegisterCtrlbValue) GetChsize() RegisterCtrlbFieldChsizeEnumType {
	return RegisterCtrlbFieldChsizeEnumType((v & RegisterCtrlbFieldChsizeMask) >> RegisterCtrlbFieldChsizeShift)
}

// WithChsize returns v with the CHSIZE field set to value.
func (v RegisterCtrlbValue) WithChsize(value RegisterCtrlbFieldChsizeEnumType) RegisterCtrlbValue {
	return (v &^ RegisterCtrlbFieldChsizeMask) | ((RegisterCtrlbValue(value) << RegisterCtrlbFieldChsizeShift) & RegisterCtrlbFieldChsizeMask)
}

// GetPloaden returns the PLOADEN field of v.
func (v RegisterCtrlbValue) GetPloaden() bool {
	return v&RegisterCtrlbFieldPloadenMask != 0
}

// WithPloaden returns v with the PLOADEN field set to value.
func (v RegisterCtrlbValue) WithPloaden(value bool) RegisterCtrlbValue {
	if value {
		return v | RegisterCtrlbFieldPloadenMask
	}
	return v &^ RegisterCtrlbFieldPloadenMask
}

// GetSsde returns the SSDE field of v.
func (v RegisterCtrlbValue) GetSsde() bool {
	return v&RegisterCtrlbFieldSsdeMask != 0
}

// WithSsde returns v with the SSDE field set to value.
func (v RegisterCtrlbValue) WithSsde(value bool) RegisterCtrlbValue {
	if value {
		return v | RegisterCtrlbFieldSsdeMask
	}
	return v &^ RegisterCtrlbFieldSsdeMask
}

// GetMssen returns the MSSEN field of v.
func (v RegisterCtrlbValue) GetMssen() bool {
	return v&RegisterCtrlbFieldMssenMask != 0
}

// WithMssen returns v with the MSSEN field set to value.
func (v RegisterCtrlbValue) WithMssen(value bool) RegisterCtrlbValue {
	if value {
		return v | RegisterCtrlbFieldMssenMask
	}
	return v &^ RegisterCtrlbFieldMssenMask
}

// GetAmode returns the AMODE field of v.
func (v RegisterCtrlbValue) GetAmode() RegisterCtrlbFieldAmodeEnumType {
	return RegisterCtrlbFieldAmodeEnumType((v & RegisterCtrlbFieldAmodeMask) >> RegisterCtrlbFieldAmodeShift)
}

// WithAmode returns v with the AMODE field set to value.
func (v RegisterCtrlbValue) WithAmode(value RegisterCtrlbFieldAmodeEnumType) RegisterCtrlbValue {
	return (v &^ RegisterCtrlbFieldAmodeMask) | ((RegisterCtrlbValue(value) << RegisterCtrlbFieldAmodeShift) & RegisterCtrlbFieldAmodeMask)
}

// GetRxen returns the RXEN field of v.
func (v RegisterCtrlbValue) GetRxen() bool {
	return v&RegisterCtrlbFieldRxenMask != 0
}

// WithRxen returns v with the RXEN field set to value.
func (v RegisterCtrlbValue) WithRxen(value bool) RegisterCtrlbValue {
	if value {
		return v | RegisterCtrlbFieldRxenMask
	}
	return v &^ RegisterCtrlbFieldRxenMask
}

// WriteComplete reports whether the last write to the register has
// completed: SYNCBUSY.CTRLB is clear. Until then the register must not be written
// again, and a read may return a stale value.
func (r *RegisterCtrlbType) WriteComplete() bool {
	return volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), 24)))&0x4 == 0
}

// WaitWrite waits, yielding, until the last write to the register has
// completed (SYNCBUSY.CTRLB is clear). It does not time out: the peripheral's
// clock must be running.
func (r *RegisterCtrlbType) WaitWrite() {
	for !(volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), 24)))&0x4 == 0) {
		runtime.Gosched()
	}
}

// StoreAndWait stores value, then waits for the write to complete (see
// WaitWrite).
func (r *RegisterCtrlbType) StoreAndWait(value uint32) {
	r.Store(value)
	r.WaitWrite()
}

// RegisterCtrlcType SPIS Control C
type RegisterCtrlcType uint32

func (r *RegisterCtrlcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrlcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtrlcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtrlcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtrlcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtrlcFieldIcspaceShift = 0
	RegisterCtrlcFieldIcspaceMask  = 0x3f
)

// GetIcspace Inter-Character Spacing
func (r *RegisterCtrlcType) GetIcspace() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlcFieldIcspaceMask) >> RegisterCtrlcFieldIcspaceShift)
}

// SetIcspace Inter-Character Spacing
func (r *RegisterCtrlcType) SetIcspace(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlcFieldIcspaceMask)|(uint32(value)<<RegisterCtrlcFieldIcspaceShift))
}

type RegisterCtrlcFieldData32bEnumType bool

const (
	// RegisterCtrlcFieldData32bEnumData_trans_8bit Transaction from and to DATA register are 8-bit
	RegisterCtrlcFieldData32bEnumData_trans_8bit RegisterCtrlcFieldData32bEnumType = false

	// RegisterCtrlcFieldData32bEnumData_trans_32bit Transaction from and to DATA register are 32-bit
	RegisterCtrlcFieldData32bEnumData_trans_32bit RegisterCtrlcFieldData32bEnumType = true

	RegisterCtrlcFieldData32bShift = 24
	RegisterCtrlcFieldData32bMask  = 0x1000000
)

// GetData32b Data 32 Bit
func (r *RegisterCtrlcType) GetData32b() RegisterCtrlcFieldData32bEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlcFieldData32bMask) != 0
}

// SetData32b Data 32 Bit
func (r *RegisterCtrlcType) SetData32b(value RegisterCtrlcFieldData32bEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlcFieldData32bMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlcFieldData32bMask)
	}
}

// RegisterBaudType SPIS Baud Rate
type RegisterBaudType uint8

func (r *RegisterBaudType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterBaudType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterBaudType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterBaudType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterBaudType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterBaudFieldBaudShift = 0
	RegisterBaudFieldBaudMask  = 0xff
)

// GetBaud Baud Rate Value
func (r *RegisterBaudType) GetBaud() uint8 {
	return uint8((volatile.LoadUint8((*uint8)(r)) & RegisterBaudFieldBaudMask) >> RegisterBaudFieldBaudShift)
}

// SetBaud Baud Rate Value
func (r *RegisterBaudType) SetBaud(value uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterBaudFieldBaudMask)|(uint8(value)<<RegisterBaudFieldBaudShift))
}

// RegisterIntenclrType SPIS Interrupt Enable Clear
type RegisterIntenclrType uint8

func (r *RegisterIntenclrType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterIntenclrType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntenclrType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntenclrType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), 0)
}

func (r *RegisterIntenclrType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterIntenclrFieldDreShift = 0
	RegisterIntenclrFieldDreMask  = 0x1
)

// GetDre Data Register Empty Interrupt Disable
func (r *RegisterIntenclrType) GetDre() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldDreMask) != 0
}

// ClearDre Data Register Empty Interrupt Disable
//
// ClearDre clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearDre() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldDreMask)
}

const (
	RegisterIntenclrFieldTxcShift = 1
	RegisterIntenclrFieldTxcMask  = 0x2
)

// GetTxc Transmit Complete Interrupt Disable
func (r *RegisterIntenclrType) GetTxc() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldTxcMask) != 0
}

// ClearTxc Transmit Complete Interrupt Disable
//
// ClearTxc clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearTxc() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldTxcMask)
}

const (
	RegisterIntenclrFieldRxcShift = 2
	RegisterIntenclrFieldRxcMask  = 0x4
)

// GetRxc Receive Complete Interrupt Disable
func (r *RegisterIntenclrType) GetRxc() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldRxcMask) != 0
}

// ClearRxc Receive Complete Interrupt Disable
//
// ClearRxc clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearRxc() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldRxcMask)
}

const (
	RegisterIntenclrFieldSslShift = 3
	RegisterIntenclrFieldSslMask  = 0x8
)

// GetSsl Slave Select Low Interrupt Disable
func (r *RegisterIntenclrType) GetSsl() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldSslMask) != 0
}

// ClearSsl Slave Select Low Interrupt Disable
//
// ClearSsl clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearSsl() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldSslMask)
}

const (
	RegisterIntenclrFieldErrorShift = 7
	RegisterIntenclrFieldErrorMask  = 0x80
)

// GetError Combined Error Interrupt Disable
func (r *RegisterIntenclrType) GetError() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldErrorMask) != 0
}

// ClearError Combined Error Interrupt Disable
//
// ClearError clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearError() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldErrorMask)
}

// RegisterIntensetType SPIS Interrupt Enable Set
type RegisterIntensetType uint8

func (r *RegisterIntensetType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterIntensetType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntensetType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntensetType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), 0)
}

func (r *RegisterIntensetType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterIntensetFieldDreShift = 0
	RegisterIntensetFieldDreMask  = 0x1
)

// GetDre Data Register Empty Interrupt Enable
func (r *RegisterIntensetType) GetDre() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldDreMask) != 0
}

// SetDre Data Register Empty Interrupt Enable
//
// SetDre sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetDre() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldDreMask)
}

const (
	RegisterIntensetFieldTxcShift = 1
	RegisterIntensetFieldTxcMask  = 0x2
)

// GetTxc Transmit Complete Interrupt Enable
func (r *RegisterIntensetType) GetTxc() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldTxcMask) != 0
}

// SetTxc Transmit Complete Interrupt Enable
//
// SetTxc sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetTxc() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldTxcMask)
}

const (
	RegisterIntensetFieldRxcShift = 2
	RegisterIntensetFieldRxcMask  = 0x4
)

// GetRxc Receive Complete Interrupt Enable
func (r *RegisterIntensetType) GetRxc() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldRxcMask) != 0
}

// SetRxc Receive Complete Interrupt Enable
//
// SetRxc sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetRxc() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldRxcMask)
}

const (
	RegisterIntensetFieldSslShift = 3
	RegisterIntensetFieldSslMask  = 0x8
)

// GetSsl Slave Select Low Interrupt Enable
func (r *RegisterIntensetType) GetSsl() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldSslMask) != 0
}

// SetSsl Slave Select Low Interrupt Enable
//
// SetSsl sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetSsl() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldSslMask)
}

const (
	RegisterIntensetFieldErrorShift = 7
	RegisterIntensetFieldErrorMask  = 0x80
)

// GetError Combined Error Interrupt Enable
func (r *RegisterIntensetType) GetError() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldErrorMask) != 0
}

// SetError Combined Error Interrupt Enable
//
// SetError sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetError() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldErrorMask)
}

// RegisterIntflagType SPIS Interrupt Flag Status and Clear
type RegisterIntflagType uint8

func (r *RegisterIntflagType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterIntflagType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntflagType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntflagType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), 0)
}

func (r *RegisterIntflagType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterIntflagFieldDreShift = 0
	RegisterIntflagFieldDreMask  = 0x1
)

// GetDre Data Register Empty Interrupt
func (r *RegisterIntflagType) GetDre() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldDreMask) != 0
}

// ClearDre Data Register Empty Interrupt
//
// ClearDre clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearDre() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldDreMask)
}

const (
	RegisterIntflagFieldTxcShift = 1
	RegisterIntflagFieldTxcMask  = 0x2
)

// GetTxc Transmit Complete Interrupt
func (r *RegisterIntflagType) GetTxc() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldTxcMask) != 0
}

// ClearTxc Transmit Complete Interrupt
//
// ClearTxc clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearTxc() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldTxcMask)
}

const (
	RegisterIntflagFieldRxcShift = 2
	RegisterIntflagFieldRxcMask  = 0x4
)

// GetRxc Receive Complete Interrupt
func (r *RegisterIntflagType) GetRxc() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldRxcMask) != 0
}

// ClearRxc Receive Complete Interrupt
//
// ClearRxc clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearRxc() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldRxcMask)
}

const (
	RegisterIntflagFieldSslShift = 3
	RegisterIntflagFieldSslMask  = 0x8
)

// GetSsl Slave Select Low Interrupt Flag
func (r *RegisterIntflagType) GetSsl() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldSslMask) != 0
}

// ClearSsl Slave Select Low Interrupt Flag
//
// ClearSsl clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearSsl() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldSslMask)
}

const (
	RegisterIntflagFieldErrorShift = 7
	RegisterIntflagFieldErrorMask  = 0x80
)

// GetError Combined Error Interrupt
func (r *RegisterIntflagType) GetError() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldErrorMask) != 0
}

// ClearError Combined Error Interrupt
//
// ClearError clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearError() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldErrorMask)
}

// RegisterStatusType SPIS Status
type RegisterStatusType uint16

func (r *RegisterStatusType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterStatusType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterStatusType) StoreBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterStatusType) ClearBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), 0)
}

func (r *RegisterStatusType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterStatusFieldBufovfShift = 2
	RegisterStatusFieldBufovfMask  = 0x4
)

// GetBufovf Buffer Overflow
func (r *RegisterStatusType) GetBufovf() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldBufovfMask) != 0
}

// ClearBufovf Buffer Overflow
//
// ClearBufovf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearBufovf() {
	volatile.StoreUint16((*uint16)(r), RegisterStatusFieldBufovfMask)
}

const (
	RegisterStatusFieldLenerrShift = 11
	RegisterStatusFieldLenerrMask  = 0x800
)

// GetLenerr Transaction Length Error
func (r *RegisterStatusType) GetLenerr() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldLenerrMask) != 0
}

// ClearLenerr Transaction Length Error
//
// ClearLenerr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearLenerr() {
	volatile.StoreUint16((*uint16)(r), RegisterStatusFieldLenerrMask)
}

// RegisterSyncbusyType SPIS Synchronization Busy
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

// GetSwrst Software Reset Synchronization Busy
func (r *RegisterSyncbusyType) GetSwrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldSwrstMask) != 0
}

const (
	RegisterSyncbusyFieldEnableShift = 1
	RegisterSyncbusyFieldEnableMask  = 0x2
)

// GetEnable SERCOM Enable Synchronization Busy
func (r *RegisterSyncbusyType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldEnableMask) != 0
}

const (
	RegisterSyncbusyFieldCtrlbShift = 2
	RegisterSyncbusyFieldCtrlbMask  = 0x4
)

// GetCtrlb CTRLB Synchronization Busy
func (r *RegisterSyncbusyType) GetCtrlb() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldCtrlbMask) != 0
}

const (
	RegisterSyncbusyFieldLengthShift = 4
	RegisterSyncbusyFieldLengthMask  = 0x10
)

// GetLength LENGTH Synchronization Busy
func (r *RegisterSyncbusyType) GetLength() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldLengthMask) != 0
}

// RegisterLengthType SPIS Length
type RegisterLengthType uint16

// Load reads the register. A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterLengthType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

// Store writes value without waiting for the write to complete: see
// StoreAndWait.
func (r *RegisterLengthType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

// StoreBits sets the bits in mask and waits for the write to complete.
func (r *RegisterLengthType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
	r.WaitWrite()
}

// ClearBits clears the bits in mask and waits for the write to complete.
func (r *RegisterLengthType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
	r.WaitWrite()
}

func (r *RegisterLengthType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterLengthFieldLenShift = 0
	RegisterLengthFieldLenMask  = 0xff
)

// GetLen Data Length
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterLengthType) GetLen() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterLengthFieldLenMask) >> RegisterLengthFieldLenShift)
}

// SetLen Data Length
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterLengthType) SetLen(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterLengthFieldLenMask)|(uint16(value)<<RegisterLengthFieldLenShift))
	r.WaitWrite()
}

const (
	RegisterLengthFieldLenenShift = 8
	RegisterLengthFieldLenenMask  = 0x100
)

// GetLenen Data Length Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterLengthType) GetLenen() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterLengthFieldLenenMask) != 0
}

// SetLenen Data Length Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterLengthType) SetLenen(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterLengthFieldLenenMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterLengthFieldLenenMask)
	}
	r.WaitWrite()
}

// RegisterLengthValue is a whole value of the LENGTH register, built with the With
// methods and written with StoreValue. Build values in it rather than
// in a variable of the register type: the register's setters wait on its
// write-synchronization flag, which only the register itself has.
type RegisterLengthValue uint16

// LoadValue reads the register. A read may be stale while a write is in
// progress (see WriteComplete).
func (r *RegisterLengthType) LoadValue() RegisterLengthValue {
	return RegisterLengthValue(volatile.LoadUint16((*uint16)(r)))
}

// StoreValue writes v to the register in one store and waits for the
// write to complete (see WaitWrite).
func (r *RegisterLengthType) StoreValue(v RegisterLengthValue) {
	volatile.StoreUint16((*uint16)(r), uint16(v))
	r.WaitWrite()
}

// GetLen returns the LEN field of v.
func (v RegisterLengthValue) GetLen() uint8 {
	return uint8((v & RegisterLengthFieldLenMask) >> RegisterLengthFieldLenShift)
}

// WithLen returns v with the LEN field set to value.
func (v RegisterLengthValue) WithLen(value uint8) RegisterLengthValue {
	return (v &^ RegisterLengthFieldLenMask) | ((RegisterLengthValue(value) << RegisterLengthFieldLenShift) & RegisterLengthFieldLenMask)
}

// GetLenen returns the LENEN field of v.
func (v RegisterLengthValue) GetLenen() bool {
	return v&RegisterLengthFieldLenenMask != 0
}

// WithLenen returns v with the LENEN field set to value.
func (v RegisterLengthValue) WithLenen(value bool) RegisterLengthValue {
	if value {
		return v | RegisterLengthFieldLenenMask
	}
	return v &^ RegisterLengthFieldLenenMask
}

// WriteComplete reports whether the last write to the register has
// completed: SYNCBUSY.LENGTH is clear. Until then the register must not be written
// again, and a read may return a stale value.
func (r *RegisterLengthType) WriteComplete() bool {
	return volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), -6)))&0x10 == 0
}

// WaitWrite waits, yielding, until the last write to the register has
// completed (SYNCBUSY.LENGTH is clear). It does not time out: the peripheral's
// clock must be running.
func (r *RegisterLengthType) WaitWrite() {
	for !(volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), -6)))&0x10 == 0) {
		runtime.Gosched()
	}
}

// StoreAndWait stores value, then waits for the write to complete (see
// WaitWrite).
func (r *RegisterLengthType) StoreAndWait(value uint16) {
	r.Store(value)
	r.WaitWrite()
}

// RegisterAddrType SPIS Address
type RegisterAddrType uint32

func (r *RegisterAddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAddrFieldAddrShift = 0
	RegisterAddrFieldAddrMask  = 0xff
)

// GetAddr Address Value
func (r *RegisterAddrType) GetAddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAddrFieldAddrMask) >> RegisterAddrFieldAddrShift)
}

// SetAddr Address Value
func (r *RegisterAddrType) SetAddr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddrFieldAddrMask)|(uint32(value)<<RegisterAddrFieldAddrShift))
}

const (
	RegisterAddrFieldAddrmaskShift = 16
	RegisterAddrFieldAddrmaskMask  = 0xff0000
)

// GetAddrmask Address Mask
func (r *RegisterAddrType) GetAddrmask() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAddrFieldAddrmaskMask) >> RegisterAddrFieldAddrmaskShift)
}

// SetAddrmask Address Mask
func (r *RegisterAddrType) SetAddrmask(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddrFieldAddrmaskMask)|(uint32(value)<<RegisterAddrFieldAddrmaskShift))
}

// RegisterDataType SPIS Data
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

// GetData Data Value
func (r *RegisterDataType) GetData() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDataFieldDataMask) >> RegisterDataFieldDataShift)
}

// SetData Data Value
func (r *RegisterDataType) SetData(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDataFieldDataMask)|(uint32(value)<<RegisterDataFieldDataShift))
}

// RegisterDbgctrlType SPIS Debug Control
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
	RegisterDbgctrlFieldDbgstopShift = 0
	RegisterDbgctrlFieldDbgstopMask  = 0x1
)

// GetDbgstop Debug Mode
func (r *RegisterDbgctrlType) GetDbgstop() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterDbgctrlFieldDbgstopMask) != 0
}

// SetDbgstop Debug Mode
func (r *RegisterDbgctrlType) SetDbgstop(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterDbgctrlFieldDbgstopMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterDbgctrlFieldDbgstopMask)
	}
}
