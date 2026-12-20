//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && (atsame54p20a || atsamd51g18a || atsamd51g19a || atsamd51j18a || atsamd51j19a || atsamd51j20a || atsamd51n19a || atsamd51n20a || atsamd51p19a || atsamd51p20a || atsame51g18a || atsame51g19a || atsame51j18a || atsame51j19a || atsame51j20a || atsame51n19a || atsame51n20a || atsame53j18a || atsame53j19a || atsame53j20a || atsame53n19a || atsame53n20a || atsame54n19a || atsame54n20a || atsame54p19a)

package i2cs

import (
	"runtime"
	"unsafe"
	"volatile"
)

var (
	I2cs0 = (*_i2cs)(unsafe.Pointer(uintptr(0x40003000)))
	I2cs1 = (*_i2cs)(unsafe.Pointer(uintptr(0x40003400)))
	I2cs2 = (*_i2cs)(unsafe.Pointer(uintptr(0x41012000)))
	I2cs3 = (*_i2cs)(unsafe.Pointer(uintptr(0x41014000)))
	I2cs4 = (*_i2cs)(unsafe.Pointer(uintptr(0x43000000)))
	I2cs5 = (*_i2cs)(unsafe.Pointer(uintptr(0x43000400)))
	I2cs6 = (*_i2cs)(unsafe.Pointer(uintptr(0x43000800)))
	I2cs7 = (*_i2cs)(unsafe.Pointer(uintptr(0x43000c00)))

	Instances = [8]*_i2cs{
		I2cs0,
		I2cs1,
		I2cs2,
		I2cs3,
		I2cs4,
		I2cs5,
		I2cs6,
		I2cs7,
	}
)

type _i2cs struct {
	Ctrla    RegisterCtrlaType
	Ctrlb    RegisterCtrlbType
	Ctrlc    RegisterCtrlcType
	_        [8]byte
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
}

// RegisterCtrlaType I2CS Control A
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
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x4bb1009e)|mask)
	r.WaitWrite()
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
// It waits for the write to complete.
func (r *RegisterCtrlaType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x4bb1009e)&^mask)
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
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x4bb1009e)|RegisterCtrlaFieldSwrstMask)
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
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x4bb1009c)|RegisterCtrlaFieldEnableMask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x4bb1009c)&^RegisterCtrlaFieldEnableMask)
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
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x4bb10082)|(uint32(value)<<RegisterCtrlaFieldModeShift))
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
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x4bb1001e)|RegisterCtrlaFieldRunstdbyMask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x4bb1001e)&^RegisterCtrlaFieldRunstdbyMask)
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
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x4bb0009e)|RegisterCtrlaFieldPinoutMask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x4bb0009e)&^RegisterCtrlaFieldPinoutMask)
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
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x4b81009e)|(uint32(value)<<RegisterCtrlaFieldSdaholdShift))
	r.WaitWrite()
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
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x4b31009e)|RegisterCtrlaFieldSexttoenMask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x4b31009e)&^RegisterCtrlaFieldSexttoenMask)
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
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x48b1009e)|(uint32(value)<<RegisterCtrlaFieldSpeedShift))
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
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x43b1009e)|RegisterCtrlaFieldSclsmMask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x43b1009e)&^RegisterCtrlaFieldSclsmMask)
		r.WaitWrite()
	}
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
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xbb1009e)|RegisterCtrlaFieldLowtoutenMask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xbb1009e)&^RegisterCtrlaFieldLowtoutenMask)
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

// RegisterCtrlbType I2CS Control B
type RegisterCtrlbType uint32

func (r *RegisterCtrlbType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrlbType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtrlbType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtrlbType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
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
func (r *RegisterCtrlbType) GetSmen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlbFieldSmenMask) != 0
}

// SetSmen Smart Mode Enable
func (r *RegisterCtrlbType) SetSmen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlbFieldSmenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlbFieldSmenMask)
	}
}

const (
	RegisterCtrlbFieldGcmdShift = 9
	RegisterCtrlbFieldGcmdMask  = 0x200
)

// GetGcmd PMBus Group Command
func (r *RegisterCtrlbType) GetGcmd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlbFieldGcmdMask) != 0
}

// SetGcmd PMBus Group Command
func (r *RegisterCtrlbType) SetGcmd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlbFieldGcmdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlbFieldGcmdMask)
	}
}

const (
	RegisterCtrlbFieldAackenShift = 10
	RegisterCtrlbFieldAackenMask  = 0x400
)

// GetAacken Automatic Address Acknowledge
func (r *RegisterCtrlbType) GetAacken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlbFieldAackenMask) != 0
}

// SetAacken Automatic Address Acknowledge
func (r *RegisterCtrlbType) SetAacken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlbFieldAackenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlbFieldAackenMask)
	}
}

const (
	RegisterCtrlbFieldAmodeShift = 14
	RegisterCtrlbFieldAmodeMask  = 0xc000
)

// GetAmode Address Mode
func (r *RegisterCtrlbType) GetAmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlbFieldAmodeMask) >> RegisterCtrlbFieldAmodeShift)
}

// SetAmode Address Mode
func (r *RegisterCtrlbType) SetAmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlbFieldAmodeMask)|(uint32(value)<<RegisterCtrlbFieldAmodeShift))
}

const (
	RegisterCtrlbFieldCmdShift = 16
	RegisterCtrlbFieldCmdMask  = 0x30000
)

// GetCmd Command
func (r *RegisterCtrlbType) GetCmd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlbFieldCmdMask) >> RegisterCtrlbFieldCmdShift)
}

// SetCmd Command
func (r *RegisterCtrlbType) SetCmd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlbFieldCmdMask)|(uint32(value)<<RegisterCtrlbFieldCmdShift))
}

const (
	RegisterCtrlbFieldAckactShift = 18
	RegisterCtrlbFieldAckactMask  = 0x40000
)

// GetAckact Acknowledge Action
func (r *RegisterCtrlbType) GetAckact() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlbFieldAckactMask) != 0
}

// SetAckact Acknowledge Action
func (r *RegisterCtrlbType) SetAckact(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlbFieldAckactMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlbFieldAckactMask)
	}
}

// RegisterCtrlcType I2CS Control C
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
	RegisterCtrlcFieldSdasetupShift = 0
	RegisterCtrlcFieldSdasetupMask  = 0xf
)

// GetSdasetup SDA Setup Time
func (r *RegisterCtrlcType) GetSdasetup() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlcFieldSdasetupMask) >> RegisterCtrlcFieldSdasetupShift)
}

// SetSdasetup SDA Setup Time
func (r *RegisterCtrlcType) SetSdasetup(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlcFieldSdasetupMask)|(uint32(value)<<RegisterCtrlcFieldSdasetupShift))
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

// RegisterIntenclrType I2CS Interrupt Enable Clear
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
	RegisterIntenclrFieldPrecShift = 0
	RegisterIntenclrFieldPrecMask  = 0x1
)

// GetPrec Stop Received Interrupt Disable
func (r *RegisterIntenclrType) GetPrec() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldPrecMask) != 0
}

// ClearPrec Stop Received Interrupt Disable
//
// ClearPrec clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearPrec() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldPrecMask)
}

const (
	RegisterIntenclrFieldAmatchShift = 1
	RegisterIntenclrFieldAmatchMask  = 0x2
)

// GetAmatch Address Match Interrupt Disable
func (r *RegisterIntenclrType) GetAmatch() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldAmatchMask) != 0
}

// ClearAmatch Address Match Interrupt Disable
//
// ClearAmatch clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearAmatch() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldAmatchMask)
}

const (
	RegisterIntenclrFieldDrdyShift = 2
	RegisterIntenclrFieldDrdyMask  = 0x4
)

// GetDrdy Data Interrupt Disable
func (r *RegisterIntenclrType) GetDrdy() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldDrdyMask) != 0
}

// ClearDrdy Data Interrupt Disable
//
// ClearDrdy clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearDrdy() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldDrdyMask)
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

// RegisterIntensetType I2CS Interrupt Enable Set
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
	RegisterIntensetFieldPrecShift = 0
	RegisterIntensetFieldPrecMask  = 0x1
)

// GetPrec Stop Received Interrupt Enable
func (r *RegisterIntensetType) GetPrec() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldPrecMask) != 0
}

// SetPrec Stop Received Interrupt Enable
//
// SetPrec sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetPrec() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldPrecMask)
}

const (
	RegisterIntensetFieldAmatchShift = 1
	RegisterIntensetFieldAmatchMask  = 0x2
)

// GetAmatch Address Match Interrupt Enable
func (r *RegisterIntensetType) GetAmatch() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldAmatchMask) != 0
}

// SetAmatch Address Match Interrupt Enable
//
// SetAmatch sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetAmatch() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldAmatchMask)
}

const (
	RegisterIntensetFieldDrdyShift = 2
	RegisterIntensetFieldDrdyMask  = 0x4
)

// GetDrdy Data Interrupt Enable
func (r *RegisterIntensetType) GetDrdy() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldDrdyMask) != 0
}

// SetDrdy Data Interrupt Enable
//
// SetDrdy sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetDrdy() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldDrdyMask)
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

// RegisterIntflagType I2CS Interrupt Flag Status and Clear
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
	RegisterIntflagFieldPrecShift = 0
	RegisterIntflagFieldPrecMask  = 0x1
)

// GetPrec Stop Received Interrupt
func (r *RegisterIntflagType) GetPrec() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldPrecMask) != 0
}

// ClearPrec Stop Received Interrupt
//
// ClearPrec clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearPrec() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldPrecMask)
}

const (
	RegisterIntflagFieldAmatchShift = 1
	RegisterIntflagFieldAmatchMask  = 0x2
)

// GetAmatch Address Match Interrupt
func (r *RegisterIntflagType) GetAmatch() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldAmatchMask) != 0
}

// ClearAmatch Address Match Interrupt
//
// ClearAmatch clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearAmatch() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldAmatchMask)
}

const (
	RegisterIntflagFieldDrdyShift = 2
	RegisterIntflagFieldDrdyMask  = 0x4
)

// GetDrdy Data Interrupt
func (r *RegisterIntflagType) GetDrdy() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldDrdyMask) != 0
}

// ClearDrdy Data Interrupt
//
// ClearDrdy clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearDrdy() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldDrdyMask)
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

// RegisterStatusType I2CS Status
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
	RegisterStatusFieldBuserrShift = 0
	RegisterStatusFieldBuserrMask  = 0x1
)

// GetBuserr Bus Error
func (r *RegisterStatusType) GetBuserr() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldBuserrMask) != 0
}

// ClearBuserr Bus Error
//
// ClearBuserr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearBuserr() {
	volatile.StoreUint16((*uint16)(r), RegisterStatusFieldBuserrMask)
}

const (
	RegisterStatusFieldCollShift = 1
	RegisterStatusFieldCollMask  = 0x2
)

// GetColl Transmit Collision
func (r *RegisterStatusType) GetColl() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldCollMask) != 0
}

// ClearColl Transmit Collision
//
// ClearColl clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearColl() {
	volatile.StoreUint16((*uint16)(r), RegisterStatusFieldCollMask)
}

const (
	RegisterStatusFieldRxnackShift = 2
	RegisterStatusFieldRxnackMask  = 0x4
)

// GetRxnack Received Not Acknowledge
func (r *RegisterStatusType) GetRxnack() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldRxnackMask) != 0
}

const (
	RegisterStatusFieldDirShift = 3
	RegisterStatusFieldDirMask  = 0x8
)

// GetDir Read/Write Direction
func (r *RegisterStatusType) GetDir() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldDirMask) != 0
}

const (
	RegisterStatusFieldSrShift = 4
	RegisterStatusFieldSrMask  = 0x10
)

// GetSr Repeated Start
func (r *RegisterStatusType) GetSr() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldSrMask) != 0
}

const (
	RegisterStatusFieldLowtoutShift = 6
	RegisterStatusFieldLowtoutMask  = 0x40
)

// GetLowtout SCL Low Timeout
func (r *RegisterStatusType) GetLowtout() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldLowtoutMask) != 0
}

// ClearLowtout SCL Low Timeout
//
// ClearLowtout clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearLowtout() {
	volatile.StoreUint16((*uint16)(r), RegisterStatusFieldLowtoutMask)
}

const (
	RegisterStatusFieldClkholdShift = 7
	RegisterStatusFieldClkholdMask  = 0x80
)

// GetClkhold Clock Hold
func (r *RegisterStatusType) GetClkhold() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldClkholdMask) != 0
}

const (
	RegisterStatusFieldSexttoutShift = 9
	RegisterStatusFieldSexttoutMask  = 0x200
)

// GetSexttout Slave SCL Low Extend Timeout
func (r *RegisterStatusType) GetSexttout() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldSexttoutMask) != 0
}

// ClearSexttout Slave SCL Low Extend Timeout
//
// ClearSexttout clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearSexttout() {
	volatile.StoreUint16((*uint16)(r), RegisterStatusFieldSexttoutMask)
}

const (
	RegisterStatusFieldHsShift = 10
	RegisterStatusFieldHsMask  = 0x400
)

// GetHs High Speed
func (r *RegisterStatusType) GetHs() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldHsMask) != 0
}

// ClearHs High Speed
//
// ClearHs clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearHs() {
	volatile.StoreUint16((*uint16)(r), RegisterStatusFieldHsMask)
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

// RegisterSyncbusyType I2CS Synchronization Busy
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
	RegisterSyncbusyFieldLengthShift = 4
	RegisterSyncbusyFieldLengthMask  = 0x10
)

// GetLength Length Synchronization Busy
func (r *RegisterSyncbusyType) GetLength() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldLengthMask) != 0
}

// RegisterLengthType I2CS Length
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

// RegisterAddrType I2CS Address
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
	RegisterAddrFieldGencenShift = 0
	RegisterAddrFieldGencenMask  = 0x1
)

// GetGencen General Call Address Enable
func (r *RegisterAddrType) GetGencen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAddrFieldGencenMask) != 0
}

// SetGencen General Call Address Enable
func (r *RegisterAddrType) SetGencen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAddrFieldGencenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAddrFieldGencenMask)
	}
}

const (
	RegisterAddrFieldAddrShift = 1
	RegisterAddrFieldAddrMask  = 0x7fe
)

// GetAddr Address Value
func (r *RegisterAddrType) GetAddr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterAddrFieldAddrMask) >> RegisterAddrFieldAddrShift)
}

// SetAddr Address Value
func (r *RegisterAddrType) SetAddr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddrFieldAddrMask)|(uint32(value)<<RegisterAddrFieldAddrShift))
}

const (
	RegisterAddrFieldTenbitenShift = 15
	RegisterAddrFieldTenbitenMask  = 0x8000
)

// GetTenbiten Ten Bit Addressing Enable
func (r *RegisterAddrType) GetTenbiten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAddrFieldTenbitenMask) != 0
}

// SetTenbiten Ten Bit Addressing Enable
func (r *RegisterAddrType) SetTenbiten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAddrFieldTenbitenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAddrFieldTenbitenMask)
	}
}

const (
	RegisterAddrFieldAddrmaskShift = 17
	RegisterAddrFieldAddrmaskMask  = 0x7fe0000
)

// GetAddrmask Address Mask
func (r *RegisterAddrType) GetAddrmask() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterAddrFieldAddrmaskMask) >> RegisterAddrFieldAddrmaskShift)
}

// SetAddrmask Address Mask
func (r *RegisterAddrType) SetAddrmask(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddrFieldAddrmaskMask)|(uint32(value)<<RegisterAddrFieldAddrmaskShift))
}

// RegisterDataType I2CS Data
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
