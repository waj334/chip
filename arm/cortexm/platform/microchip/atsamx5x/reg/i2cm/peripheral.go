//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && (atsame54p20a || atsamd51g18a || atsamd51g19a || atsamd51j18a || atsamd51j19a || atsamd51j20a || atsamd51n19a || atsamd51n20a || atsamd51p19a || atsamd51p20a || atsame51g18a || atsame51g19a || atsame51j18a || atsame51j19a || atsame51j20a || atsame51n19a || atsame51n20a || atsame53j18a || atsame53j19a || atsame53j20a || atsame53n19a || atsame53n20a || atsame54n19a || atsame54n20a || atsame54p19a)

package i2cm

import (
	"runtime"
	"unsafe"
	"volatile"
)

var (
	I2cm0 = (*_i2cm)(unsafe.Pointer(uintptr(0x40003000)))
	I2cm1 = (*_i2cm)(unsafe.Pointer(uintptr(0x40003400)))
	I2cm2 = (*_i2cm)(unsafe.Pointer(uintptr(0x41012000)))
	I2cm3 = (*_i2cm)(unsafe.Pointer(uintptr(0x41014000)))
	I2cm4 = (*_i2cm)(unsafe.Pointer(uintptr(0x43000000)))
	I2cm5 = (*_i2cm)(unsafe.Pointer(uintptr(0x43000400)))
	I2cm6 = (*_i2cm)(unsafe.Pointer(uintptr(0x43000800)))
	I2cm7 = (*_i2cm)(unsafe.Pointer(uintptr(0x43000c00)))

	Instances = [8]*_i2cm{
		I2cm0,
		I2cm1,
		I2cm2,
		I2cm3,
		I2cm4,
		I2cm5,
		I2cm6,
		I2cm7,
	}
)

type _i2cm struct {
	Ctrla    RegisterCtrlaType
	Ctrlb    RegisterCtrlbType
	Ctrlc    RegisterCtrlcType
	Baud     RegisterBaudType
	_        [4]byte
	Intenclr RegisterIntenclrType
	_        [1]byte
	Intenset RegisterIntensetType
	_        [1]byte
	Intflag  RegisterIntflagType
	_        [1]byte
	Status   RegisterStatusType
	Syncbusy RegisterSyncbusyType
	_        [4]byte
	Addr     RegisterAddrType
	Data     RegisterDataType
	_        [7]byte
	Dbgctrl  RegisterDbgctrlType
}

// RegisterCtrlaType I2CM Control A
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
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7bf1009e)|mask)
	r.WaitWrite()
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
// It waits for the write to complete.
func (r *RegisterCtrlaType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7bf1009e)&^mask)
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
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7bf1009e)|RegisterCtrlaFieldSwrstMask)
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
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7bf1009c)|RegisterCtrlaFieldEnableMask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7bf1009c)&^RegisterCtrlaFieldEnableMask)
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
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7bf10082)|(uint32(value)<<RegisterCtrlaFieldModeShift))
	r.WaitWrite()
}

const (
	RegisterCtrlaFieldRunstdbyShift = 7
	RegisterCtrlaFieldRunstdbyMask  = 0x80
)

// GetRunstdby Run in Standby
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetRunstdby() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldRunstdbyMask) != 0
}

// SetRunstdby Run in Standby
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetRunstdby(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7bf1001e)|RegisterCtrlaFieldRunstdbyMask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7bf1001e)&^RegisterCtrlaFieldRunstdbyMask)
		r.WaitWrite()
	}
}

const (
	RegisterCtrlaFieldPinoutShift = 16
	RegisterCtrlaFieldPinoutMask  = 0x10000
)

// GetPinout Pin Usage
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetPinout() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldPinoutMask) != 0
}

// SetPinout Pin Usage
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetPinout(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7bf0009e)|RegisterCtrlaFieldPinoutMask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7bf0009e)&^RegisterCtrlaFieldPinoutMask)
		r.WaitWrite()
	}
}

type RegisterCtrlaFieldSdaholdEnumType uint8

const (
	// RegisterCtrlaFieldSdaholdEnumDisable Disabled
	RegisterCtrlaFieldSdaholdEnumDisable RegisterCtrlaFieldSdaholdEnumType = 0x0

	// RegisterCtrlaFieldSdaholdEnumV_75ns 50-100ns hold time
	RegisterCtrlaFieldSdaholdEnumV_75ns RegisterCtrlaFieldSdaholdEnumType = 0x1

	// RegisterCtrlaFieldSdaholdEnumV_450ns 300-600ns hold time
	RegisterCtrlaFieldSdaholdEnumV_450ns RegisterCtrlaFieldSdaholdEnumType = 0x2

	// RegisterCtrlaFieldSdaholdEnumV_600ns 400-800ns hold time
	RegisterCtrlaFieldSdaholdEnumV_600ns RegisterCtrlaFieldSdaholdEnumType = 0x3

	RegisterCtrlaFieldSdaholdShift = 20
	RegisterCtrlaFieldSdaholdMask  = 0x300000
)

// GetSdahold SDA Hold Time
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetSdahold() RegisterCtrlaFieldSdaholdEnumType {
	return RegisterCtrlaFieldSdaholdEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldSdaholdMask) >> RegisterCtrlaFieldSdaholdShift)
}

// SetSdahold SDA Hold Time
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetSdahold(value RegisterCtrlaFieldSdaholdEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7bc1009e)|(uint32(value)<<RegisterCtrlaFieldSdaholdShift))
	r.WaitWrite()
}

const (
	RegisterCtrlaFieldMexttoenShift = 22
	RegisterCtrlaFieldMexttoenMask  = 0x400000
)

// GetMexttoen Master SCL Low Extend Timeout
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetMexttoen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldMexttoenMask) != 0
}

// SetMexttoen Master SCL Low Extend Timeout
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetMexttoen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7bb1009e)|RegisterCtrlaFieldMexttoenMask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7bb1009e)&^RegisterCtrlaFieldMexttoenMask)
		r.WaitWrite()
	}
}

const (
	RegisterCtrlaFieldSexttoenShift = 23
	RegisterCtrlaFieldSexttoenMask  = 0x800000
)

// GetSexttoen Slave SCL Low Extend Timeout
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetSexttoen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldSexttoenMask) != 0
}

// SetSexttoen Slave SCL Low Extend Timeout
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetSexttoen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7b71009e)|RegisterCtrlaFieldSexttoenMask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7b71009e)&^RegisterCtrlaFieldSexttoenMask)
		r.WaitWrite()
	}
}

type RegisterCtrlaFieldSpeedEnumType uint8

const (
	// RegisterCtrlaFieldSpeedEnumStandard_and_fast_mode Standard Mode(Sm) Upto 100kHz and Fast Mode(Fm) Upto 400kHz
	RegisterCtrlaFieldSpeedEnumStandard_and_fast_mode RegisterCtrlaFieldSpeedEnumType = 0x0

	// RegisterCtrlaFieldSpeedEnumFastplus_mode Fast-mode Plus Upto 1MHz
	RegisterCtrlaFieldSpeedEnumFastplus_mode RegisterCtrlaFieldSpeedEnumType = 0x1

	// RegisterCtrlaFieldSpeedEnumHigh_speed_mode High-speed mode Upto 3.4MHz
	RegisterCtrlaFieldSpeedEnumHigh_speed_mode RegisterCtrlaFieldSpeedEnumType = 0x2

	RegisterCtrlaFieldSpeedShift = 24
	RegisterCtrlaFieldSpeedMask  = 0x3000000
)

// GetSpeed Transfer Speed
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetSpeed() RegisterCtrlaFieldSpeedEnumType {
	return RegisterCtrlaFieldSpeedEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldSpeedMask) >> RegisterCtrlaFieldSpeedShift)
}

// SetSpeed Transfer Speed
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetSpeed(value RegisterCtrlaFieldSpeedEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x78f1009e)|(uint32(value)<<RegisterCtrlaFieldSpeedShift))
	r.WaitWrite()
}

const (
	RegisterCtrlaFieldSclsmShift = 27
	RegisterCtrlaFieldSclsmMask  = 0x8000000
)

// GetSclsm SCL Clock Stretch Mode
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetSclsm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldSclsmMask) != 0
}

// SetSclsm SCL Clock Stretch Mode
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetSclsm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x73f1009e)|RegisterCtrlaFieldSclsmMask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x73f1009e)&^RegisterCtrlaFieldSclsmMask)
		r.WaitWrite()
	}
}

type RegisterCtrlaFieldInactoutEnumType uint8

const (
	// RegisterCtrlaFieldInactoutEnumDisable Disabled
	RegisterCtrlaFieldInactoutEnumDisable RegisterCtrlaFieldInactoutEnumType = 0x0

	// RegisterCtrlaFieldInactoutEnumV_55us 5-6 SCL Time-Out(50-60us)
	RegisterCtrlaFieldInactoutEnumV_55us RegisterCtrlaFieldInactoutEnumType = 0x1

	// RegisterCtrlaFieldInactoutEnumV_105us 10-11 SCL Time-Out(100-110us)
	RegisterCtrlaFieldInactoutEnumV_105us RegisterCtrlaFieldInactoutEnumType = 0x2

	// RegisterCtrlaFieldInactoutEnumV_205us 20-21 SCL Time-Out(200-210us)
	RegisterCtrlaFieldInactoutEnumV_205us RegisterCtrlaFieldInactoutEnumType = 0x3

	RegisterCtrlaFieldInactoutShift = 28
	RegisterCtrlaFieldInactoutMask  = 0x30000000
)

// GetInactout Inactive Time-Out
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetInactout() RegisterCtrlaFieldInactoutEnumType {
	return RegisterCtrlaFieldInactoutEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldInactoutMask) >> RegisterCtrlaFieldInactoutShift)
}

// SetInactout Inactive Time-Out
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetInactout(value RegisterCtrlaFieldInactoutEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x4bf1009e)|(uint32(value)<<RegisterCtrlaFieldInactoutShift))
	r.WaitWrite()
}

const (
	RegisterCtrlaFieldLowtoutenShift = 30
	RegisterCtrlaFieldLowtoutenMask  = 0x40000000
)

// GetLowtouten SCL Low Timeout Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetLowtouten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldLowtoutenMask) != 0
}

// SetLowtouten SCL Low Timeout Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetLowtouten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3bf1009e)|RegisterCtrlaFieldLowtoutenMask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3bf1009e)&^RegisterCtrlaFieldLowtoutenMask)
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

// GetPinout returns the PINOUT field of v.
func (v RegisterCtrlaValue) GetPinout() bool {
	return v&RegisterCtrlaFieldPinoutMask != 0
}

// WithPinout returns v with the PINOUT field set to value.
func (v RegisterCtrlaValue) WithPinout(value bool) RegisterCtrlaValue {
	if value {
		return v | RegisterCtrlaFieldPinoutMask
	}
	return v &^ RegisterCtrlaFieldPinoutMask
}

// GetSdahold returns the SDAHOLD field of v.
func (v RegisterCtrlaValue) GetSdahold() RegisterCtrlaFieldSdaholdEnumType {
	return RegisterCtrlaFieldSdaholdEnumType((v & RegisterCtrlaFieldSdaholdMask) >> RegisterCtrlaFieldSdaholdShift)
}

// WithSdahold returns v with the SDAHOLD field set to value.
func (v RegisterCtrlaValue) WithSdahold(value RegisterCtrlaFieldSdaholdEnumType) RegisterCtrlaValue {
	return (v &^ RegisterCtrlaFieldSdaholdMask) | ((RegisterCtrlaValue(value) << RegisterCtrlaFieldSdaholdShift) & RegisterCtrlaFieldSdaholdMask)
}

// GetMexttoen returns the MEXTTOEN field of v.
func (v RegisterCtrlaValue) GetMexttoen() bool {
	return v&RegisterCtrlaFieldMexttoenMask != 0
}

// WithMexttoen returns v with the MEXTTOEN field set to value.
func (v RegisterCtrlaValue) WithMexttoen(value bool) RegisterCtrlaValue {
	if value {
		return v | RegisterCtrlaFieldMexttoenMask
	}
	return v &^ RegisterCtrlaFieldMexttoenMask
}

// GetSexttoen returns the SEXTTOEN field of v.
func (v RegisterCtrlaValue) GetSexttoen() bool {
	return v&RegisterCtrlaFieldSexttoenMask != 0
}

// WithSexttoen returns v with the SEXTTOEN field set to value.
func (v RegisterCtrlaValue) WithSexttoen(value bool) RegisterCtrlaValue {
	if value {
		return v | RegisterCtrlaFieldSexttoenMask
	}
	return v &^ RegisterCtrlaFieldSexttoenMask
}

// GetSpeed returns the SPEED field of v.
func (v RegisterCtrlaValue) GetSpeed() RegisterCtrlaFieldSpeedEnumType {
	return RegisterCtrlaFieldSpeedEnumType((v & RegisterCtrlaFieldSpeedMask) >> RegisterCtrlaFieldSpeedShift)
}

// WithSpeed returns v with the SPEED field set to value.
func (v RegisterCtrlaValue) WithSpeed(value RegisterCtrlaFieldSpeedEnumType) RegisterCtrlaValue {
	return (v &^ RegisterCtrlaFieldSpeedMask) | ((RegisterCtrlaValue(value) << RegisterCtrlaFieldSpeedShift) & RegisterCtrlaFieldSpeedMask)
}

// GetSclsm returns the SCLSM field of v.
func (v RegisterCtrlaValue) GetSclsm() bool {
	return v&RegisterCtrlaFieldSclsmMask != 0
}

// WithSclsm returns v with the SCLSM field set to value.
func (v RegisterCtrlaValue) WithSclsm(value bool) RegisterCtrlaValue {
	if value {
		return v | RegisterCtrlaFieldSclsmMask
	}
	return v &^ RegisterCtrlaFieldSclsmMask
}

// GetInactout returns the INACTOUT field of v.
func (v RegisterCtrlaValue) GetInactout() RegisterCtrlaFieldInactoutEnumType {
	return RegisterCtrlaFieldInactoutEnumType((v & RegisterCtrlaFieldInactoutMask) >> RegisterCtrlaFieldInactoutShift)
}

// WithInactout returns v with the INACTOUT field set to value.
func (v RegisterCtrlaValue) WithInactout(value RegisterCtrlaFieldInactoutEnumType) RegisterCtrlaValue {
	return (v &^ RegisterCtrlaFieldInactoutMask) | ((RegisterCtrlaValue(value) << RegisterCtrlaFieldInactoutShift) & RegisterCtrlaFieldInactoutMask)
}

// GetLowtouten returns the LOWTOUTEN field of v.
func (v RegisterCtrlaValue) GetLowtouten() bool {
	return v&RegisterCtrlaFieldLowtoutenMask != 0
}

// WithLowtouten returns v with the LOWTOUTEN field set to value.
func (v RegisterCtrlaValue) WithLowtouten(value bool) RegisterCtrlaValue {
	if value {
		return v | RegisterCtrlaFieldLowtoutenMask
	}
	return v &^ RegisterCtrlaFieldLowtoutenMask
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

// RegisterCtrlbType I2CM Control B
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

const (
	RegisterCtrlbFieldSmenShift = 8
	RegisterCtrlbFieldSmenMask  = 0x100
)

// GetSmen Smart Mode Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlbType) GetSmen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlbFieldSmenMask) != 0
}

// SetSmen Smart Mode Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlbType) SetSmen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlbFieldSmenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlbFieldSmenMask)
	}
	r.WaitWrite()
}

const (
	RegisterCtrlbFieldQcenShift = 9
	RegisterCtrlbFieldQcenMask  = 0x200
)

// GetQcen Quick Command Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlbType) GetQcen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlbFieldQcenMask) != 0
}

// SetQcen Quick Command Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlbType) SetQcen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlbFieldQcenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlbFieldQcenMask)
	}
	r.WaitWrite()
}

const (
	RegisterCtrlbFieldCmdShift = 16
	RegisterCtrlbFieldCmdMask  = 0x30000
)

// GetCmd Command
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlbType) GetCmd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlbFieldCmdMask) >> RegisterCtrlbFieldCmdShift)
}

// SetCmd Command
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlbType) SetCmd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlbFieldCmdMask)|(uint32(value)<<RegisterCtrlbFieldCmdShift))
	r.WaitWrite()
}

const (
	RegisterCtrlbFieldAckactShift = 18
	RegisterCtrlbFieldAckactMask  = 0x40000
)

// GetAckact Acknowledge Action
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlbType) GetAckact() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlbFieldAckactMask) != 0
}

// SetAckact Acknowledge Action
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlbType) SetAckact(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlbFieldAckactMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlbFieldAckactMask)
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

// GetSmen returns the SMEN field of v.
func (v RegisterCtrlbValue) GetSmen() bool {
	return v&RegisterCtrlbFieldSmenMask != 0
}

// WithSmen returns v with the SMEN field set to value.
func (v RegisterCtrlbValue) WithSmen(value bool) RegisterCtrlbValue {
	if value {
		return v | RegisterCtrlbFieldSmenMask
	}
	return v &^ RegisterCtrlbFieldSmenMask
}

// GetQcen returns the QCEN field of v.
func (v RegisterCtrlbValue) GetQcen() bool {
	return v&RegisterCtrlbFieldQcenMask != 0
}

// WithQcen returns v with the QCEN field set to value.
func (v RegisterCtrlbValue) WithQcen(value bool) RegisterCtrlbValue {
	if value {
		return v | RegisterCtrlbFieldQcenMask
	}
	return v &^ RegisterCtrlbFieldQcenMask
}

// GetCmd returns the CMD field of v.
func (v RegisterCtrlbValue) GetCmd() uint8 {
	return uint8((v & RegisterCtrlbFieldCmdMask) >> RegisterCtrlbFieldCmdShift)
}

// WithCmd returns v with the CMD field set to value.
func (v RegisterCtrlbValue) WithCmd(value uint8) RegisterCtrlbValue {
	return (v &^ RegisterCtrlbFieldCmdMask) | ((RegisterCtrlbValue(value) << RegisterCtrlbFieldCmdShift) & RegisterCtrlbFieldCmdMask)
}

// GetAckact returns the ACKACT field of v.
func (v RegisterCtrlbValue) GetAckact() bool {
	return v&RegisterCtrlbFieldAckactMask != 0
}

// WithAckact returns v with the ACKACT field set to value.
func (v RegisterCtrlbValue) WithAckact(value bool) RegisterCtrlbValue {
	if value {
		return v | RegisterCtrlbFieldAckactMask
	}
	return v &^ RegisterCtrlbFieldAckactMask
}

// WriteComplete reports whether the last write to the register has
// completed: SYNCBUSY.SYSOP is clear. Until then the register must not be written
// again, and a read may return a stale value.
func (r *RegisterCtrlbType) WriteComplete() bool {
	return volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), 24)))&0x4 == 0
}

// WaitWrite waits, yielding, until the last write to the register has
// completed (SYNCBUSY.SYSOP is clear). It does not time out: the peripheral's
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

// RegisterCtrlcType I2CM Control C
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

type RegisterCtrlcFieldData32bEnumType bool

const (
	// RegisterCtrlcFieldData32bEnumData_trans_8bit Data transaction from/to DATA register are 8-bit
	RegisterCtrlcFieldData32bEnumData_trans_8bit RegisterCtrlcFieldData32bEnumType = false

	// RegisterCtrlcFieldData32bEnumData_trans_32bit Data transaction from/to DATA register are 32-bit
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

// RegisterBaudType I2CM Baud Rate
type RegisterBaudType uint32

func (r *RegisterBaudType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBaudType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBaudType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBaudType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBaudType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBaudFieldBaudShift = 0
	RegisterBaudFieldBaudMask  = 0xff
)

// GetBaud Baud Rate Value
func (r *RegisterBaudType) GetBaud() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBaudFieldBaudMask) >> RegisterBaudFieldBaudShift)
}

// SetBaud Baud Rate Value
func (r *RegisterBaudType) SetBaud(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBaudFieldBaudMask)|(uint32(value)<<RegisterBaudFieldBaudShift))
}

const (
	RegisterBaudFieldBaudlowShift = 8
	RegisterBaudFieldBaudlowMask  = 0xff00
)

// GetBaudlow Baud Rate Value Low
func (r *RegisterBaudType) GetBaudlow() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBaudFieldBaudlowMask) >> RegisterBaudFieldBaudlowShift)
}

// SetBaudlow Baud Rate Value Low
func (r *RegisterBaudType) SetBaudlow(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBaudFieldBaudlowMask)|(uint32(value)<<RegisterBaudFieldBaudlowShift))
}

const (
	RegisterBaudFieldHsbaudShift = 16
	RegisterBaudFieldHsbaudMask  = 0xff0000
)

// GetHsbaud High Speed Baud Rate Value
func (r *RegisterBaudType) GetHsbaud() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBaudFieldHsbaudMask) >> RegisterBaudFieldHsbaudShift)
}

// SetHsbaud High Speed Baud Rate Value
func (r *RegisterBaudType) SetHsbaud(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBaudFieldHsbaudMask)|(uint32(value)<<RegisterBaudFieldHsbaudShift))
}

const (
	RegisterBaudFieldHsbaudlowShift = 24
	RegisterBaudFieldHsbaudlowMask  = 0xff000000
)

// GetHsbaudlow High Speed Baud Rate Value Low
func (r *RegisterBaudType) GetHsbaudlow() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBaudFieldHsbaudlowMask) >> RegisterBaudFieldHsbaudlowShift)
}

// SetHsbaudlow High Speed Baud Rate Value Low
func (r *RegisterBaudType) SetHsbaudlow(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBaudFieldHsbaudlowMask)|(uint32(value)<<RegisterBaudFieldHsbaudlowShift))
}

// RegisterIntenclrType I2CM Interrupt Enable Clear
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
	RegisterIntenclrFieldMbShift = 0
	RegisterIntenclrFieldMbMask  = 0x1
)

// GetMb Master On Bus Interrupt Disable
func (r *RegisterIntenclrType) GetMb() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldMbMask) != 0
}

// ClearMb Master On Bus Interrupt Disable
//
// ClearMb clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearMb() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldMbMask)
}

const (
	RegisterIntenclrFieldSbShift = 1
	RegisterIntenclrFieldSbMask  = 0x2
)

// GetSb Slave On Bus Interrupt Disable
func (r *RegisterIntenclrType) GetSb() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldSbMask) != 0
}

// ClearSb Slave On Bus Interrupt Disable
//
// ClearSb clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearSb() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldSbMask)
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

// RegisterIntensetType I2CM Interrupt Enable Set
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
	RegisterIntensetFieldMbShift = 0
	RegisterIntensetFieldMbMask  = 0x1
)

// GetMb Master On Bus Interrupt Enable
func (r *RegisterIntensetType) GetMb() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldMbMask) != 0
}

// SetMb Master On Bus Interrupt Enable
//
// SetMb sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetMb() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldMbMask)
}

const (
	RegisterIntensetFieldSbShift = 1
	RegisterIntensetFieldSbMask  = 0x2
)

// GetSb Slave On Bus Interrupt Enable
func (r *RegisterIntensetType) GetSb() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldSbMask) != 0
}

// SetSb Slave On Bus Interrupt Enable
//
// SetSb sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetSb() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldSbMask)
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

// RegisterIntflagType I2CM Interrupt Flag Status and Clear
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
	RegisterIntflagFieldMbShift = 0
	RegisterIntflagFieldMbMask  = 0x1
)

// GetMb Master On Bus Interrupt
func (r *RegisterIntflagType) GetMb() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldMbMask) != 0
}

// ClearMb Master On Bus Interrupt
//
// ClearMb clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearMb() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldMbMask)
}

const (
	RegisterIntflagFieldSbShift = 1
	RegisterIntflagFieldSbMask  = 0x2
)

// GetSb Slave On Bus Interrupt
func (r *RegisterIntflagType) GetSb() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldSbMask) != 0
}

// ClearSb Slave On Bus Interrupt
//
// ClearSb clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearSb() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldSbMask)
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

// RegisterStatusType I2CM Status
type RegisterStatusType uint16

// Load reads the register. A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

// Store writes value without waiting for the write to complete: see
// StoreAndWait.
func (r *RegisterStatusType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
// It waits for the write to complete.
func (r *RegisterStatusType) StoreBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x30)|mask)
	r.WaitWrite()
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
// It waits for the write to complete.
func (r *RegisterStatusType) ClearBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x30)&^mask)
	r.WaitWrite()
}

func (r *RegisterStatusType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterStatusFieldBuserrShift = 0
	RegisterStatusFieldBuserrMask  = 0x1
)

// GetBuserr Bus Error
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetBuserr() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldBuserrMask) != 0
}

// ClearBuserr Bus Error
//
// The setter waits for the write to complete (see WaitWrite).
//
// ClearBuserr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearBuserr() {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x30)|RegisterStatusFieldBuserrMask)
	r.WaitWrite()
}

const (
	RegisterStatusFieldArblostShift = 1
	RegisterStatusFieldArblostMask  = 0x2
)

// GetArblost Arbitration Lost
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetArblost() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldArblostMask) != 0
}

// ClearArblost Arbitration Lost
//
// The setter waits for the write to complete (see WaitWrite).
//
// ClearArblost clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearArblost() {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x30)|RegisterStatusFieldArblostMask)
	r.WaitWrite()
}

const (
	RegisterStatusFieldRxnackShift = 2
	RegisterStatusFieldRxnackMask  = 0x4
)

// GetRxnack Received Not Acknowledge
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetRxnack() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldRxnackMask) != 0
}

const (
	RegisterStatusFieldBusstateShift = 4
	RegisterStatusFieldBusstateMask  = 0x30
)

// GetBusstate Bus State
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetBusstate() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldBusstateMask) >> RegisterStatusFieldBusstateShift)
}

// SetBusstate Bus State
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterStatusType) SetBusstate(value uint8) {
	volatile.StoreUint16((*uint16)(r), (uint16(value) << RegisterStatusFieldBusstateShift))
	r.WaitWrite()
}

const (
	RegisterStatusFieldLowtoutShift = 6
	RegisterStatusFieldLowtoutMask  = 0x40
)

// GetLowtout SCL Low Timeout
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetLowtout() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldLowtoutMask) != 0
}

// ClearLowtout SCL Low Timeout
//
// The setter waits for the write to complete (see WaitWrite).
//
// ClearLowtout clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearLowtout() {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x30)|RegisterStatusFieldLowtoutMask)
	r.WaitWrite()
}

const (
	RegisterStatusFieldClkholdShift = 7
	RegisterStatusFieldClkholdMask  = 0x80
)

// GetClkhold Clock Hold
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetClkhold() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldClkholdMask) != 0
}

const (
	RegisterStatusFieldMexttoutShift = 8
	RegisterStatusFieldMexttoutMask  = 0x100
)

// GetMexttout Master SCL Low Extend Timeout
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetMexttout() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldMexttoutMask) != 0
}

// ClearMexttout Master SCL Low Extend Timeout
//
// The setter waits for the write to complete (see WaitWrite).
//
// ClearMexttout clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearMexttout() {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x30)|RegisterStatusFieldMexttoutMask)
	r.WaitWrite()
}

const (
	RegisterStatusFieldSexttoutShift = 9
	RegisterStatusFieldSexttoutMask  = 0x200
)

// GetSexttout Slave SCL Low Extend Timeout
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetSexttout() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldSexttoutMask) != 0
}

// ClearSexttout Slave SCL Low Extend Timeout
//
// The setter waits for the write to complete (see WaitWrite).
//
// ClearSexttout clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearSexttout() {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x30)|RegisterStatusFieldSexttoutMask)
	r.WaitWrite()
}

const (
	RegisterStatusFieldLenerrShift = 10
	RegisterStatusFieldLenerrMask  = 0x400
)

// GetLenerr Length Error
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterStatusType) GetLenerr() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldLenerrMask) != 0
}

// ClearLenerr Length Error
//
// The setter waits for the write to complete (see WaitWrite).
//
// ClearLenerr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearLenerr() {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x30)|RegisterStatusFieldLenerrMask)
	r.WaitWrite()
}

// RegisterStatusValue is a whole value of the STATUS register, built with the With
// methods and written with StoreValue. Build values in it rather than
// in a variable of the register type: the register's setters wait on its
// write-synchronization flag, which only the register itself has.
type RegisterStatusValue uint16

// LoadValue reads the register. A read may be stale while a write is in
// progress (see WriteComplete).
func (r *RegisterStatusType) LoadValue() RegisterStatusValue {
	return RegisterStatusValue(volatile.LoadUint16((*uint16)(r)))
}

// StoreValue writes v to the register in one store and waits for the
// write to complete (see WaitWrite).
func (r *RegisterStatusType) StoreValue(v RegisterStatusValue) {
	volatile.StoreUint16((*uint16)(r), uint16(v))
	r.WaitWrite()
}

// GetBuserr returns the BUSERR field of v.
func (v RegisterStatusValue) GetBuserr() bool {
	return v&RegisterStatusFieldBuserrMask != 0
}

// WithBuserr returns v with the BUSERR field set to value.
func (v RegisterStatusValue) WithBuserr(value bool) RegisterStatusValue {
	if value {
		return v | RegisterStatusFieldBuserrMask
	}
	return v &^ RegisterStatusFieldBuserrMask
}

// GetArblost returns the ARBLOST field of v.
func (v RegisterStatusValue) GetArblost() bool {
	return v&RegisterStatusFieldArblostMask != 0
}

// WithArblost returns v with the ARBLOST field set to value.
func (v RegisterStatusValue) WithArblost(value bool) RegisterStatusValue {
	if value {
		return v | RegisterStatusFieldArblostMask
	}
	return v &^ RegisterStatusFieldArblostMask
}

// GetRxnack returns the RXNACK field of v.
func (v RegisterStatusValue) GetRxnack() bool {
	return v&RegisterStatusFieldRxnackMask != 0
}

// GetBusstate returns the BUSSTATE field of v.
func (v RegisterStatusValue) GetBusstate() uint8 {
	return uint8((v & RegisterStatusFieldBusstateMask) >> RegisterStatusFieldBusstateShift)
}

// WithBusstate returns v with the BUSSTATE field set to value.
func (v RegisterStatusValue) WithBusstate(value uint8) RegisterStatusValue {
	return (v &^ RegisterStatusFieldBusstateMask) | ((RegisterStatusValue(value) << RegisterStatusFieldBusstateShift) & RegisterStatusFieldBusstateMask)
}

// GetLowtout returns the LOWTOUT field of v.
func (v RegisterStatusValue) GetLowtout() bool {
	return v&RegisterStatusFieldLowtoutMask != 0
}

// WithLowtout returns v with the LOWTOUT field set to value.
func (v RegisterStatusValue) WithLowtout(value bool) RegisterStatusValue {
	if value {
		return v | RegisterStatusFieldLowtoutMask
	}
	return v &^ RegisterStatusFieldLowtoutMask
}

// GetClkhold returns the CLKHOLD field of v.
func (v RegisterStatusValue) GetClkhold() bool {
	return v&RegisterStatusFieldClkholdMask != 0
}

// GetMexttout returns the MEXTTOUT field of v.
func (v RegisterStatusValue) GetMexttout() bool {
	return v&RegisterStatusFieldMexttoutMask != 0
}

// WithMexttout returns v with the MEXTTOUT field set to value.
func (v RegisterStatusValue) WithMexttout(value bool) RegisterStatusValue {
	if value {
		return v | RegisterStatusFieldMexttoutMask
	}
	return v &^ RegisterStatusFieldMexttoutMask
}

// GetSexttout returns the SEXTTOUT field of v.
func (v RegisterStatusValue) GetSexttout() bool {
	return v&RegisterStatusFieldSexttoutMask != 0
}

// WithSexttout returns v with the SEXTTOUT field set to value.
func (v RegisterStatusValue) WithSexttout(value bool) RegisterStatusValue {
	if value {
		return v | RegisterStatusFieldSexttoutMask
	}
	return v &^ RegisterStatusFieldSexttoutMask
}

// GetLenerr returns the LENERR field of v.
func (v RegisterStatusValue) GetLenerr() bool {
	return v&RegisterStatusFieldLenerrMask != 0
}

// WithLenerr returns v with the LENERR field set to value.
func (v RegisterStatusValue) WithLenerr(value bool) RegisterStatusValue {
	if value {
		return v | RegisterStatusFieldLenerrMask
	}
	return v &^ RegisterStatusFieldLenerrMask
}

// WriteComplete reports whether the last write to the register has
// completed: SYNCBUSY.SYSOP is clear. Until then the register must not be written
// again, and a read may return a stale value.
func (r *RegisterStatusType) WriteComplete() bool {
	return volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), 2)))&0x4 == 0
}

// WaitWrite waits, yielding, until the last write to the register has
// completed (SYNCBUSY.SYSOP is clear). It does not time out: the peripheral's
// clock must be running.
func (r *RegisterStatusType) WaitWrite() {
	for !(volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), 2)))&0x4 == 0) {
		runtime.Gosched()
	}
}

// StoreAndWait stores value, then waits for the write to complete (see
// WaitWrite).
func (r *RegisterStatusType) StoreAndWait(value uint16) {
	r.Store(value)
	r.WaitWrite()
}

// RegisterSyncbusyType I2CM Synchronization Busy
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
	RegisterSyncbusyFieldSysopShift = 2
	RegisterSyncbusyFieldSysopMask  = 0x4
)

// GetSysop System Operation Synchronization Busy
func (r *RegisterSyncbusyType) GetSysop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldSysopMask) != 0
}

const (
	RegisterSyncbusyFieldLengthShift = 4
	RegisterSyncbusyFieldLengthMask  = 0x10
)

// GetLength Length Synchronization Busy
func (r *RegisterSyncbusyType) GetLength() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldLengthMask) != 0
}

// RegisterAddrType I2CM Address
type RegisterAddrType uint32

// Load reads the register. A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterAddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

// Store writes value without waiting for the write to complete: see
// StoreAndWait.
func (r *RegisterAddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits sets the bits in mask and waits for the write to complete.
func (r *RegisterAddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
	r.WaitWrite()
}

// ClearBits clears the bits in mask and waits for the write to complete.
func (r *RegisterAddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
	r.WaitWrite()
}

func (r *RegisterAddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAddrFieldAddrShift = 0
	RegisterAddrFieldAddrMask  = 0x7ff
)

// GetAddr Address Value
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterAddrType) GetAddr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterAddrFieldAddrMask) >> RegisterAddrFieldAddrShift)
}

// SetAddr Address Value
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterAddrType) SetAddr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddrFieldAddrMask)|(uint32(value)<<RegisterAddrFieldAddrShift))
	r.WaitWrite()
}

const (
	RegisterAddrFieldLenenShift = 13
	RegisterAddrFieldLenenMask  = 0x2000
)

// GetLenen Length Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterAddrType) GetLenen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAddrFieldLenenMask) != 0
}

// SetLenen Length Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterAddrType) SetLenen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAddrFieldLenenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAddrFieldLenenMask)
	}
	r.WaitWrite()
}

const (
	RegisterAddrFieldHsShift = 14
	RegisterAddrFieldHsMask  = 0x4000
)

// GetHs High Speed Mode
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterAddrType) GetHs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAddrFieldHsMask) != 0
}

// SetHs High Speed Mode
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterAddrType) SetHs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAddrFieldHsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAddrFieldHsMask)
	}
	r.WaitWrite()
}

const (
	RegisterAddrFieldTenbitenShift = 15
	RegisterAddrFieldTenbitenMask  = 0x8000
)

// GetTenbiten Ten Bit Addressing Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterAddrType) GetTenbiten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAddrFieldTenbitenMask) != 0
}

// SetTenbiten Ten Bit Addressing Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterAddrType) SetTenbiten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAddrFieldTenbitenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAddrFieldTenbitenMask)
	}
	r.WaitWrite()
}

const (
	RegisterAddrFieldLenShift = 16
	RegisterAddrFieldLenMask  = 0xff0000
)

// GetLen Length
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterAddrType) GetLen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAddrFieldLenMask) >> RegisterAddrFieldLenShift)
}

// SetLen Length
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterAddrType) SetLen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddrFieldLenMask)|(uint32(value)<<RegisterAddrFieldLenShift))
	r.WaitWrite()
}

// RegisterAddrValue is a whole value of the ADDR register, built with the With
// methods and written with StoreValue. Build values in it rather than
// in a variable of the register type: the register's setters wait on its
// write-synchronization flag, which only the register itself has.
type RegisterAddrValue uint32

// LoadValue reads the register. A read may be stale while a write is in
// progress (see WriteComplete).
func (r *RegisterAddrType) LoadValue() RegisterAddrValue {
	return RegisterAddrValue(volatile.LoadUint32((*uint32)(r)))
}

// StoreValue writes v to the register in one store and waits for the
// write to complete (see WaitWrite).
func (r *RegisterAddrType) StoreValue(v RegisterAddrValue) {
	volatile.StoreUint32((*uint32)(r), uint32(v))
	r.WaitWrite()
}

// GetAddr returns the ADDR field of v.
func (v RegisterAddrValue) GetAddr() uint16 {
	return uint16((v & RegisterAddrFieldAddrMask) >> RegisterAddrFieldAddrShift)
}

// WithAddr returns v with the ADDR field set to value.
func (v RegisterAddrValue) WithAddr(value uint16) RegisterAddrValue {
	return (v &^ RegisterAddrFieldAddrMask) | ((RegisterAddrValue(value) << RegisterAddrFieldAddrShift) & RegisterAddrFieldAddrMask)
}

// GetLenen returns the LENEN field of v.
func (v RegisterAddrValue) GetLenen() bool {
	return v&RegisterAddrFieldLenenMask != 0
}

// WithLenen returns v with the LENEN field set to value.
func (v RegisterAddrValue) WithLenen(value bool) RegisterAddrValue {
	if value {
		return v | RegisterAddrFieldLenenMask
	}
	return v &^ RegisterAddrFieldLenenMask
}

// GetHs returns the HS field of v.
func (v RegisterAddrValue) GetHs() bool {
	return v&RegisterAddrFieldHsMask != 0
}

// WithHs returns v with the HS field set to value.
func (v RegisterAddrValue) WithHs(value bool) RegisterAddrValue {
	if value {
		return v | RegisterAddrFieldHsMask
	}
	return v &^ RegisterAddrFieldHsMask
}

// GetTenbiten returns the TENBITEN field of v.
func (v RegisterAddrValue) GetTenbiten() bool {
	return v&RegisterAddrFieldTenbitenMask != 0
}

// WithTenbiten returns v with the TENBITEN field set to value.
func (v RegisterAddrValue) WithTenbiten(value bool) RegisterAddrValue {
	if value {
		return v | RegisterAddrFieldTenbitenMask
	}
	return v &^ RegisterAddrFieldTenbitenMask
}

// GetLen returns the LEN field of v.
func (v RegisterAddrValue) GetLen() uint8 {
	return uint8((v & RegisterAddrFieldLenMask) >> RegisterAddrFieldLenShift)
}

// WithLen returns v with the LEN field set to value.
func (v RegisterAddrValue) WithLen(value uint8) RegisterAddrValue {
	return (v &^ RegisterAddrFieldLenMask) | ((RegisterAddrValue(value) << RegisterAddrFieldLenShift) & RegisterAddrFieldLenMask)
}

// WriteComplete reports whether the last write to the register has
// completed: SYNCBUSY.SYSOP is clear. Until then the register must not be written
// again, and a read may return a stale value.
func (r *RegisterAddrType) WriteComplete() bool {
	return volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), -8)))&0x4 == 0
}

// WaitWrite waits, yielding, until the last write to the register has
// completed (SYNCBUSY.SYSOP is clear). It does not time out: the peripheral's
// clock must be running.
func (r *RegisterAddrType) WaitWrite() {
	for !(volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), -8)))&0x4 == 0) {
		runtime.Gosched()
	}
}

// StoreAndWait stores value, then waits for the write to complete (see
// WaitWrite).
func (r *RegisterAddrType) StoreAndWait(value uint32) {
	r.Store(value)
	r.WaitWrite()
}

// RegisterDataType I2CM Data
type RegisterDataType uint8

// Load reads the register. A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterDataType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

// Store writes value without waiting for the write to complete: see
// StoreAndWait.
func (r *RegisterDataType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits sets the bits in mask and waits for the write to complete.
func (r *RegisterDataType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
	r.WaitWrite()
}

// ClearBits clears the bits in mask and waits for the write to complete.
func (r *RegisterDataType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
	r.WaitWrite()
}

func (r *RegisterDataType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterDataFieldDataShift = 0
	RegisterDataFieldDataMask  = 0xff
)

// GetData Data Value
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterDataType) GetData() uint8 {
	return uint8((volatile.LoadUint8((*uint8)(r)) & RegisterDataFieldDataMask) >> RegisterDataFieldDataShift)
}

// SetData Data Value
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterDataType) SetData(value uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterDataFieldDataMask)|(uint8(value)<<RegisterDataFieldDataShift))
	r.WaitWrite()
}

// RegisterDataValue is a whole value of the DATA register, built with the With
// methods and written with StoreValue. Build values in it rather than
// in a variable of the register type: the register's setters wait on its
// write-synchronization flag, which only the register itself has.
type RegisterDataValue uint8

// LoadValue reads the register. A read may be stale while a write is in
// progress (see WriteComplete).
func (r *RegisterDataType) LoadValue() RegisterDataValue {
	return RegisterDataValue(volatile.LoadUint8((*uint8)(r)))
}

// StoreValue writes v to the register in one store and waits for the
// write to complete (see WaitWrite).
func (r *RegisterDataType) StoreValue(v RegisterDataValue) {
	volatile.StoreUint8((*uint8)(r), uint8(v))
	r.WaitWrite()
}

// GetData returns the DATA field of v.
func (v RegisterDataValue) GetData() uint8 {
	return uint8((v & RegisterDataFieldDataMask) >> RegisterDataFieldDataShift)
}

// WithData returns v with the DATA field set to value.
func (v RegisterDataValue) WithData(value uint8) RegisterDataValue {
	return (v &^ RegisterDataFieldDataMask) | ((RegisterDataValue(value) << RegisterDataFieldDataShift) & RegisterDataFieldDataMask)
}

// WriteComplete reports whether the last write to the register has
// completed: SYNCBUSY.SYSOP is clear. Until then the register must not be written
// again, and a read may return a stale value.
func (r *RegisterDataType) WriteComplete() bool {
	return volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), -12)))&0x4 == 0
}

// WaitWrite waits, yielding, until the last write to the register has
// completed (SYNCBUSY.SYSOP is clear). It does not time out: the peripheral's
// clock must be running.
func (r *RegisterDataType) WaitWrite() {
	for !(volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), -12)))&0x4 == 0) {
		runtime.Gosched()
	}
}

// StoreAndWait stores value, then waits for the write to complete (see
// WaitWrite).
func (r *RegisterDataType) StoreAndWait(value uint8) {
	r.Store(value)
	r.WaitWrite()
}

// RegisterDbgctrlType I2CM Debug Control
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
