//go:build arm && cortexm && cortexm0 && cortexm0plus && armv6m && thumb && (atsamd21j18a || atsamd21e15a || atsamd21e15b || atsamd21e15bu || atsamd21e15cu || atsamd21e15l || atsamd21e16a || atsamd21e16b || atsamd21e16bu || atsamd21e16cu || atsamd21e16l || atsamd21e17a || atsamd21e17d || atsamd21e17du || atsamd21e17l || atsamd21e18a || atsamd21g15a || atsamd21g15b || atsamd21g15l || atsamd21g16a || atsamd21g16b || atsamd21g16l || atsamd21g17a || atsamd21g17au || atsamd21g17d || atsamd21g17l || atsamd21g18a || atsamd21g18au || atsamd21j15a || atsamd21j15b || atsamd21j16a || atsamd21j16b || atsamd21j17a || atsamd21j17d)

package usart_int

import (
	"runtime"
	"unsafe"
	"volatile"
)

var (
	UsartInt0 = (*_usartInt)(unsafe.Pointer(uintptr(0x42000800)))
	UsartInt1 = (*_usartInt)(unsafe.Pointer(uintptr(0x42000c00)))
	UsartInt2 = (*_usartInt)(unsafe.Pointer(uintptr(0x42001000)))
	UsartInt3 = (*_usartInt)(unsafe.Pointer(uintptr(0x42001400)))
	UsartInt4 = (*_usartInt)(unsafe.Pointer(uintptr(0x42001800)))
	UsartInt5 = (*_usartInt)(unsafe.Pointer(uintptr(0x42001c00)))

	Instances = [6]*_usartInt{
		UsartInt0,
		UsartInt1,
		UsartInt2,
		UsartInt3,
		UsartInt4,
		UsartInt5,
	}
)

type _usartInt struct {
	Ctrla    RegisterCtrlaType
	Ctrlb    RegisterCtrlbType
	_        [4]byte
	Baud     RegisterBaudType
	Rxpl     RegisterRxplType
	_        [5]byte
	Intenclr RegisterIntenclrType
	_        [1]byte
	Intenset RegisterIntensetType
	_        [1]byte
	Intflag  RegisterIntflagType
	_        [1]byte
	Status   RegisterStatusType
	Syncbusy RegisterSyncbusyType
	_        [8]byte
	Data     RegisterDataType
	_        [6]byte
	Dbgctrl  RegisterDbgctrlType
}

// RegisterCtrlaType USART_INT Control A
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
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ff3e19e)|mask)
	r.WaitWrite()
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
// It waits for the write to complete.
func (r *RegisterCtrlaType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ff3e19e)&^mask)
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
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ff3e19e)|RegisterCtrlaFieldSwrstMask)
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
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ff3e19c)|RegisterCtrlaFieldEnableMask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ff3e19c)&^RegisterCtrlaFieldEnableMask)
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
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ff3e182)|(uint32(value)<<RegisterCtrlaFieldModeShift))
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
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ff3e11e)|RegisterCtrlaFieldRunstdbyMask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ff3e11e)&^RegisterCtrlaFieldRunstdbyMask)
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
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ff3e09e)|RegisterCtrlaFieldIbonMask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ff3e09e)&^RegisterCtrlaFieldIbonMask)
		r.WaitWrite()
	}
}

type RegisterCtrlaFieldSamprEnumType uint8

const (
	// RegisterCtrlaFieldSamprEnumV_16x_arithmetic 16x over-sampling using arithmetic baudrate generation
	RegisterCtrlaFieldSamprEnumV_16x_arithmetic RegisterCtrlaFieldSamprEnumType = 0x0

	// RegisterCtrlaFieldSamprEnumV_16x_fractional 16x over-sampling using fractional baudrate generation
	RegisterCtrlaFieldSamprEnumV_16x_fractional RegisterCtrlaFieldSamprEnumType = 0x1

	// RegisterCtrlaFieldSamprEnumV_8x_arithmetic 8x over-sampling using arithmetic baudrate generation
	RegisterCtrlaFieldSamprEnumV_8x_arithmetic RegisterCtrlaFieldSamprEnumType = 0x2

	// RegisterCtrlaFieldSamprEnumV_8x_fractional 8x over-sampling using fractional baudrate generation
	RegisterCtrlaFieldSamprEnumV_8x_fractional RegisterCtrlaFieldSamprEnumType = 0x3

	// RegisterCtrlaFieldSamprEnumV_3x_arithmetic 3x over-sampling using arithmetic baudrate generation
	RegisterCtrlaFieldSamprEnumV_3x_arithmetic RegisterCtrlaFieldSamprEnumType = 0x4

	RegisterCtrlaFieldSamprShift = 13
	RegisterCtrlaFieldSamprMask  = 0xe000
)

// GetSampr Sample
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetSampr() RegisterCtrlaFieldSamprEnumType {
	return RegisterCtrlaFieldSamprEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldSamprMask) >> RegisterCtrlaFieldSamprShift)
}

// SetSampr Sample
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetSampr(value RegisterCtrlaFieldSamprEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ff3019e)|(uint32(value)<<RegisterCtrlaFieldSamprShift))
	r.WaitWrite()
}

type RegisterCtrlaFieldTxpoEnumType uint8

const (
	// RegisterCtrlaFieldTxpoEnumPad0 PAD[0] = TxD; PAD[1] = XCK
	RegisterCtrlaFieldTxpoEnumPad0 RegisterCtrlaFieldTxpoEnumType = 0x0

	// RegisterCtrlaFieldTxpoEnumPad1 PAD[2] = TxD; PAD[3] = XCK
	RegisterCtrlaFieldTxpoEnumPad1 RegisterCtrlaFieldTxpoEnumType = 0x1

	// RegisterCtrlaFieldTxpoEnumPad2 PAD[0] = TxD; PAD[2] = RTS; PAD[3] = CTS
	RegisterCtrlaFieldTxpoEnumPad2 RegisterCtrlaFieldTxpoEnumType = 0x2

	RegisterCtrlaFieldTxpoShift = 16
	RegisterCtrlaFieldTxpoMask  = 0x30000
)

// GetTxpo Transmit Data Pinout
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetTxpo() RegisterCtrlaFieldTxpoEnumType {
	return RegisterCtrlaFieldTxpoEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldTxpoMask) >> RegisterCtrlaFieldTxpoShift)
}

// SetTxpo Transmit Data Pinout
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetTxpo(value RegisterCtrlaFieldTxpoEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ff0e19e)|(uint32(value)<<RegisterCtrlaFieldTxpoShift))
	r.WaitWrite()
}

type RegisterCtrlaFieldRxpoEnumType uint8

const (
	// RegisterCtrlaFieldRxpoEnumPad0 SERCOM PAD[0] is used for data reception
	RegisterCtrlaFieldRxpoEnumPad0 RegisterCtrlaFieldRxpoEnumType = 0x0

	// RegisterCtrlaFieldRxpoEnumPad1 SERCOM PAD[1] is used for data reception
	RegisterCtrlaFieldRxpoEnumPad1 RegisterCtrlaFieldRxpoEnumType = 0x1

	// RegisterCtrlaFieldRxpoEnumPad2 SERCOM PAD[2] is used for data reception
	RegisterCtrlaFieldRxpoEnumPad2 RegisterCtrlaFieldRxpoEnumType = 0x2

	// RegisterCtrlaFieldRxpoEnumPad3 SERCOM PAD[3] is used for data reception
	RegisterCtrlaFieldRxpoEnumPad3 RegisterCtrlaFieldRxpoEnumType = 0x3

	RegisterCtrlaFieldRxpoShift = 20
	RegisterCtrlaFieldRxpoMask  = 0x300000
)

// GetRxpo Receive Data Pinout
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetRxpo() RegisterCtrlaFieldRxpoEnumType {
	return RegisterCtrlaFieldRxpoEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldRxpoMask) >> RegisterCtrlaFieldRxpoShift)
}

// SetRxpo Receive Data Pinout
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetRxpo(value RegisterCtrlaFieldRxpoEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fc3e19e)|(uint32(value)<<RegisterCtrlaFieldRxpoShift))
	r.WaitWrite()
}

type RegisterCtrlaFieldSampaEnumType uint8

const (
	// RegisterCtrlaFieldSampaEnumAdj0 16x Over-sampling = 7-8-9; 8x Over-sampling = 3-4-5
	RegisterCtrlaFieldSampaEnumAdj0 RegisterCtrlaFieldSampaEnumType = 0x0

	// RegisterCtrlaFieldSampaEnumAdj1 16x Over-sampling = 9-10-11; 8x Over-sampling = 4-5-6
	RegisterCtrlaFieldSampaEnumAdj1 RegisterCtrlaFieldSampaEnumType = 0x1

	// RegisterCtrlaFieldSampaEnumAdj2 16x Over-sampling = 11-12-13; 8x Over-sampling = 5-6-7
	RegisterCtrlaFieldSampaEnumAdj2 RegisterCtrlaFieldSampaEnumType = 0x2

	// RegisterCtrlaFieldSampaEnumAdj3 16x Over-sampling = 13-14-15; 8x Over-sampling = 6-7-8
	RegisterCtrlaFieldSampaEnumAdj3 RegisterCtrlaFieldSampaEnumType = 0x3

	RegisterCtrlaFieldSampaShift = 22
	RegisterCtrlaFieldSampaMask  = 0xc00000
)

// GetSampa Sample Adjustment
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetSampa() RegisterCtrlaFieldSampaEnumType {
	return RegisterCtrlaFieldSampaEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldSampaMask) >> RegisterCtrlaFieldSampaShift)
}

// SetSampa Sample Adjustment
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetSampa(value RegisterCtrlaFieldSampaEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7f33e19e)|(uint32(value)<<RegisterCtrlaFieldSampaShift))
	r.WaitWrite()
}

type RegisterCtrlaFieldFormEnumType uint8

const (
	// RegisterCtrlaFieldFormEnumUsart_frame_no_parity USART frame
	RegisterCtrlaFieldFormEnumUsart_frame_no_parity RegisterCtrlaFieldFormEnumType = 0x0

	// RegisterCtrlaFieldFormEnumUsart_frame_with_parity USART frame with parity
	RegisterCtrlaFieldFormEnumUsart_frame_with_parity RegisterCtrlaFieldFormEnumType = 0x1

	// RegisterCtrlaFieldFormEnumUsart_frame_auto_baud_no_parity Auto-baud - break detection and auto-baud
	RegisterCtrlaFieldFormEnumUsart_frame_auto_baud_no_parity RegisterCtrlaFieldFormEnumType = 0x4

	// RegisterCtrlaFieldFormEnumUsart_frame_auto_baud_with_parity Auto-baud - break detection and auto-baud with parity
	RegisterCtrlaFieldFormEnumUsart_frame_auto_baud_with_parity RegisterCtrlaFieldFormEnumType = 0x5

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
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x70f3e19e)|(uint32(value)<<RegisterCtrlaFieldFormShift))
	r.WaitWrite()
}

type RegisterCtrlaFieldCmodeEnumType bool

const (
	// RegisterCtrlaFieldCmodeEnumAsync Asynchronous Communication
	RegisterCtrlaFieldCmodeEnumAsync RegisterCtrlaFieldCmodeEnumType = false

	// RegisterCtrlaFieldCmodeEnumSync Synchronous Communication
	RegisterCtrlaFieldCmodeEnumSync RegisterCtrlaFieldCmodeEnumType = true

	RegisterCtrlaFieldCmodeShift = 28
	RegisterCtrlaFieldCmodeMask  = 0x10000000
)

// GetCmode Communication Mode
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlaType) GetCmode() RegisterCtrlaFieldCmodeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldCmodeMask) != 0
}

// SetCmode Communication Mode
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlaType) SetCmode(value RegisterCtrlaFieldCmodeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x6ff3e19e)|RegisterCtrlaFieldCmodeMask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x6ff3e19e)&^RegisterCtrlaFieldCmodeMask)
		r.WaitWrite()
	}
}

type RegisterCtrlaFieldCpolEnumType bool

const (
	// RegisterCtrlaFieldCpolEnumIdle_low TxD Change:- Rising XCK edge, RxD Sample:- Falling XCK edge
	RegisterCtrlaFieldCpolEnumIdle_low RegisterCtrlaFieldCpolEnumType = false

	// RegisterCtrlaFieldCpolEnumIdle_high TxD Change:- Falling XCK edge, RxD Sample:- Rising XCK edge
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
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x5ff3e19e)|RegisterCtrlaFieldCpolMask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x5ff3e19e)&^RegisterCtrlaFieldCpolMask)
		r.WaitWrite()
	}
}

type RegisterCtrlaFieldDordEnumType bool

const (
	// RegisterCtrlaFieldDordEnumMsb MSB is transmitted first
	RegisterCtrlaFieldDordEnumMsb RegisterCtrlaFieldDordEnumType = false

	// RegisterCtrlaFieldDordEnumLsb LSB is transmitted first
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
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3ff3e19e)|RegisterCtrlaFieldDordMask)
		r.WaitWrite()
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3ff3e19e)&^RegisterCtrlaFieldDordMask)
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

// GetSampr returns the SAMPR field of v.
func (v RegisterCtrlaValue) GetSampr() RegisterCtrlaFieldSamprEnumType {
	return RegisterCtrlaFieldSamprEnumType((v & RegisterCtrlaFieldSamprMask) >> RegisterCtrlaFieldSamprShift)
}

// WithSampr returns v with the SAMPR field set to value.
func (v RegisterCtrlaValue) WithSampr(value RegisterCtrlaFieldSamprEnumType) RegisterCtrlaValue {
	return (v &^ RegisterCtrlaFieldSamprMask) | ((RegisterCtrlaValue(value) << RegisterCtrlaFieldSamprShift) & RegisterCtrlaFieldSamprMask)
}

// GetTxpo returns the TXPO field of v.
func (v RegisterCtrlaValue) GetTxpo() RegisterCtrlaFieldTxpoEnumType {
	return RegisterCtrlaFieldTxpoEnumType((v & RegisterCtrlaFieldTxpoMask) >> RegisterCtrlaFieldTxpoShift)
}

// WithTxpo returns v with the TXPO field set to value.
func (v RegisterCtrlaValue) WithTxpo(value RegisterCtrlaFieldTxpoEnumType) RegisterCtrlaValue {
	return (v &^ RegisterCtrlaFieldTxpoMask) | ((RegisterCtrlaValue(value) << RegisterCtrlaFieldTxpoShift) & RegisterCtrlaFieldTxpoMask)
}

// GetRxpo returns the RXPO field of v.
func (v RegisterCtrlaValue) GetRxpo() RegisterCtrlaFieldRxpoEnumType {
	return RegisterCtrlaFieldRxpoEnumType((v & RegisterCtrlaFieldRxpoMask) >> RegisterCtrlaFieldRxpoShift)
}

// WithRxpo returns v with the RXPO field set to value.
func (v RegisterCtrlaValue) WithRxpo(value RegisterCtrlaFieldRxpoEnumType) RegisterCtrlaValue {
	return (v &^ RegisterCtrlaFieldRxpoMask) | ((RegisterCtrlaValue(value) << RegisterCtrlaFieldRxpoShift) & RegisterCtrlaFieldRxpoMask)
}

// GetSampa returns the SAMPA field of v.
func (v RegisterCtrlaValue) GetSampa() RegisterCtrlaFieldSampaEnumType {
	return RegisterCtrlaFieldSampaEnumType((v & RegisterCtrlaFieldSampaMask) >> RegisterCtrlaFieldSampaShift)
}

// WithSampa returns v with the SAMPA field set to value.
func (v RegisterCtrlaValue) WithSampa(value RegisterCtrlaFieldSampaEnumType) RegisterCtrlaValue {
	return (v &^ RegisterCtrlaFieldSampaMask) | ((RegisterCtrlaValue(value) << RegisterCtrlaFieldSampaShift) & RegisterCtrlaFieldSampaMask)
}

// GetForm returns the FORM field of v.
func (v RegisterCtrlaValue) GetForm() RegisterCtrlaFieldFormEnumType {
	return RegisterCtrlaFieldFormEnumType((v & RegisterCtrlaFieldFormMask) >> RegisterCtrlaFieldFormShift)
}

// WithForm returns v with the FORM field set to value.
func (v RegisterCtrlaValue) WithForm(value RegisterCtrlaFieldFormEnumType) RegisterCtrlaValue {
	return (v &^ RegisterCtrlaFieldFormMask) | ((RegisterCtrlaValue(value) << RegisterCtrlaFieldFormShift) & RegisterCtrlaFieldFormMask)
}

// GetCmode returns the CMODE field of v.
func (v RegisterCtrlaValue) GetCmode() RegisterCtrlaFieldCmodeEnumType {
	return RegisterCtrlaFieldCmodeEnumType(v&RegisterCtrlaFieldCmodeMask != 0)
}

// WithCmode returns v with the CMODE field set to value.
func (v RegisterCtrlaValue) WithCmode(value RegisterCtrlaFieldCmodeEnumType) RegisterCtrlaValue {
	if value {
		return v | RegisterCtrlaFieldCmodeMask
	}
	return v &^ RegisterCtrlaFieldCmodeMask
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

// RegisterCtrlbType USART_INT Control B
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
	// RegisterCtrlbFieldChsizeEnumV_8_bit 8 Bits
	RegisterCtrlbFieldChsizeEnumV_8_bit RegisterCtrlbFieldChsizeEnumType = 0x0

	// RegisterCtrlbFieldChsizeEnumV_9_bit 9 Bits
	RegisterCtrlbFieldChsizeEnumV_9_bit RegisterCtrlbFieldChsizeEnumType = 0x1

	// RegisterCtrlbFieldChsizeEnumV_5_bit 5 Bits
	RegisterCtrlbFieldChsizeEnumV_5_bit RegisterCtrlbFieldChsizeEnumType = 0x5

	// RegisterCtrlbFieldChsizeEnumV_6_bit 6 Bits
	RegisterCtrlbFieldChsizeEnumV_6_bit RegisterCtrlbFieldChsizeEnumType = 0x6

	// RegisterCtrlbFieldChsizeEnumV_7_bit 7 Bits
	RegisterCtrlbFieldChsizeEnumV_7_bit RegisterCtrlbFieldChsizeEnumType = 0x7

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

type RegisterCtrlbFieldSbmodeEnumType bool

const (
	// RegisterCtrlbFieldSbmodeEnumV_1_bit One Stop Bit
	RegisterCtrlbFieldSbmodeEnumV_1_bit RegisterCtrlbFieldSbmodeEnumType = false

	// RegisterCtrlbFieldSbmodeEnumV_2_bit Two Stop Bits
	RegisterCtrlbFieldSbmodeEnumV_2_bit RegisterCtrlbFieldSbmodeEnumType = true

	RegisterCtrlbFieldSbmodeShift = 6
	RegisterCtrlbFieldSbmodeMask  = 0x40
)

// GetSbmode Stop Bit Mode
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlbType) GetSbmode() RegisterCtrlbFieldSbmodeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlbFieldSbmodeMask) != 0
}

// SetSbmode Stop Bit Mode
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlbType) SetSbmode(value RegisterCtrlbFieldSbmodeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlbFieldSbmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlbFieldSbmodeMask)
	}
	r.WaitWrite()
}

const (
	RegisterCtrlbFieldColdenShift = 8
	RegisterCtrlbFieldColdenMask  = 0x100
)

// GetColden Collision Detection Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlbType) GetColden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlbFieldColdenMask) != 0
}

// SetColden Collision Detection Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlbType) SetColden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlbFieldColdenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlbFieldColdenMask)
	}
	r.WaitWrite()
}

const (
	RegisterCtrlbFieldSfdeShift = 9
	RegisterCtrlbFieldSfdeMask  = 0x200
)

// GetSfde Start of Frame Detection Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlbType) GetSfde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlbFieldSfdeMask) != 0
}

// SetSfde Start of Frame Detection Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlbType) SetSfde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlbFieldSfdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlbFieldSfdeMask)
	}
	r.WaitWrite()
}

const (
	RegisterCtrlbFieldEncShift = 10
	RegisterCtrlbFieldEncMask  = 0x400
)

// GetEnc Encoding Format
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlbType) GetEnc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlbFieldEncMask) != 0
}

// SetEnc Encoding Format
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlbType) SetEnc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlbFieldEncMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlbFieldEncMask)
	}
	r.WaitWrite()
}

type RegisterCtrlbFieldPmodeEnumType bool

const (
	// RegisterCtrlbFieldPmodeEnumEven Even Parity
	RegisterCtrlbFieldPmodeEnumEven RegisterCtrlbFieldPmodeEnumType = false

	// RegisterCtrlbFieldPmodeEnumOdd Odd Parity
	RegisterCtrlbFieldPmodeEnumOdd RegisterCtrlbFieldPmodeEnumType = true

	RegisterCtrlbFieldPmodeShift = 13
	RegisterCtrlbFieldPmodeMask  = 0x2000
)

// GetPmode Parity Mode
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlbType) GetPmode() RegisterCtrlbFieldPmodeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlbFieldPmodeMask) != 0
}

// SetPmode Parity Mode
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlbType) SetPmode(value RegisterCtrlbFieldPmodeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlbFieldPmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlbFieldPmodeMask)
	}
	r.WaitWrite()
}

const (
	RegisterCtrlbFieldTxenShift = 16
	RegisterCtrlbFieldTxenMask  = 0x10000
)

// GetTxen Transmitter Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterCtrlbType) GetTxen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlbFieldTxenMask) != 0
}

// SetTxen Transmitter Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterCtrlbType) SetTxen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlbFieldTxenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlbFieldTxenMask)
	}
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

// GetSbmode returns the SBMODE field of v.
func (v RegisterCtrlbValue) GetSbmode() RegisterCtrlbFieldSbmodeEnumType {
	return RegisterCtrlbFieldSbmodeEnumType(v&RegisterCtrlbFieldSbmodeMask != 0)
}

// WithSbmode returns v with the SBMODE field set to value.
func (v RegisterCtrlbValue) WithSbmode(value RegisterCtrlbFieldSbmodeEnumType) RegisterCtrlbValue {
	if value {
		return v | RegisterCtrlbFieldSbmodeMask
	}
	return v &^ RegisterCtrlbFieldSbmodeMask
}

// GetColden returns the COLDEN field of v.
func (v RegisterCtrlbValue) GetColden() bool {
	return v&RegisterCtrlbFieldColdenMask != 0
}

// WithColden returns v with the COLDEN field set to value.
func (v RegisterCtrlbValue) WithColden(value bool) RegisterCtrlbValue {
	if value {
		return v | RegisterCtrlbFieldColdenMask
	}
	return v &^ RegisterCtrlbFieldColdenMask
}

// GetSfde returns the SFDE field of v.
func (v RegisterCtrlbValue) GetSfde() bool {
	return v&RegisterCtrlbFieldSfdeMask != 0
}

// WithSfde returns v with the SFDE field set to value.
func (v RegisterCtrlbValue) WithSfde(value bool) RegisterCtrlbValue {
	if value {
		return v | RegisterCtrlbFieldSfdeMask
	}
	return v &^ RegisterCtrlbFieldSfdeMask
}

// GetEnc returns the ENC field of v.
func (v RegisterCtrlbValue) GetEnc() bool {
	return v&RegisterCtrlbFieldEncMask != 0
}

// WithEnc returns v with the ENC field set to value.
func (v RegisterCtrlbValue) WithEnc(value bool) RegisterCtrlbValue {
	if value {
		return v | RegisterCtrlbFieldEncMask
	}
	return v &^ RegisterCtrlbFieldEncMask
}

// GetPmode returns the PMODE field of v.
func (v RegisterCtrlbValue) GetPmode() RegisterCtrlbFieldPmodeEnumType {
	return RegisterCtrlbFieldPmodeEnumType(v&RegisterCtrlbFieldPmodeMask != 0)
}

// WithPmode returns v with the PMODE field set to value.
func (v RegisterCtrlbValue) WithPmode(value RegisterCtrlbFieldPmodeEnumType) RegisterCtrlbValue {
	if value {
		return v | RegisterCtrlbFieldPmodeMask
	}
	return v &^ RegisterCtrlbFieldPmodeMask
}

// GetTxen returns the TXEN field of v.
func (v RegisterCtrlbValue) GetTxen() bool {
	return v&RegisterCtrlbFieldTxenMask != 0
}

// WithTxen returns v with the TXEN field set to value.
func (v RegisterCtrlbValue) WithTxen(value bool) RegisterCtrlbValue {
	if value {
		return v | RegisterCtrlbFieldTxenMask
	}
	return v &^ RegisterCtrlbFieldTxenMask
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

// RegisterBaudType USART_INT Baud Rate
type RegisterBaudType uint16

func (r *RegisterBaudType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBaudType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBaudType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBaudType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBaudType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBaudFieldFracbaudShift = 0
	RegisterBaudFieldFracbaudMask  = 0x1fff
)

// GetFracbaud Baud Rate Value
func (r *RegisterBaudType) GetFracbaud() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBaudFieldFracbaudMask) >> RegisterBaudFieldFracbaudShift)
}

// SetFracbaud Baud Rate Value
func (r *RegisterBaudType) SetFracbaud(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBaudFieldFracbaudMask)|(uint16(value)<<RegisterBaudFieldFracbaudShift))
}

const (
	RegisterBaudFieldFracfpbaudShift = 0
	RegisterBaudFieldFracfpbaudMask  = 0x1fff
)

// GetFracfpbaud Baud Rate Value
func (r *RegisterBaudType) GetFracfpbaud() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBaudFieldFracfpbaudMask) >> RegisterBaudFieldFracfpbaudShift)
}

// SetFracfpbaud Baud Rate Value
func (r *RegisterBaudType) SetFracfpbaud(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBaudFieldFracfpbaudMask)|(uint16(value)<<RegisterBaudFieldFracfpbaudShift))
}

const (
	RegisterBaudFieldDefaultbaudShift = 0
	RegisterBaudFieldDefaultbaudMask  = 0xffff
)

// GetDefaultbaud Baud Rate Value
func (r *RegisterBaudType) GetDefaultbaud() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBaudFieldDefaultbaudMask) >> RegisterBaudFieldDefaultbaudShift)
}

// SetDefaultbaud Baud Rate Value
func (r *RegisterBaudType) SetDefaultbaud(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBaudFieldDefaultbaudMask)|(uint16(value)<<RegisterBaudFieldDefaultbaudShift))
}

const (
	RegisterBaudFieldUsartfpbaudShift = 0
	RegisterBaudFieldUsartfpbaudMask  = 0xffff
)

// GetUsartfpbaud Baud Rate Value
func (r *RegisterBaudType) GetUsartfpbaud() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBaudFieldUsartfpbaudMask) >> RegisterBaudFieldUsartfpbaudShift)
}

// SetUsartfpbaud Baud Rate Value
func (r *RegisterBaudType) SetUsartfpbaud(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBaudFieldUsartfpbaudMask)|(uint16(value)<<RegisterBaudFieldUsartfpbaudShift))
}

const (
	RegisterBaudFieldFracfpShift = 13
	RegisterBaudFieldFracfpMask  = 0xe000
)

// GetFracfp Fractional Part
func (r *RegisterBaudType) GetFracfp() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterBaudFieldFracfpMask) >> RegisterBaudFieldFracfpShift)
}

// SetFracfp Fractional Part
func (r *RegisterBaudType) SetFracfp(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBaudFieldFracfpMask)|(uint16(value)<<RegisterBaudFieldFracfpShift))
}

const (
	RegisterBaudFieldFracfpfpShift = 13
	RegisterBaudFieldFracfpfpMask  = 0xe000
)

// GetFracfpfp Fractional Part
func (r *RegisterBaudType) GetFracfpfp() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterBaudFieldFracfpfpMask) >> RegisterBaudFieldFracfpfpShift)
}

// SetFracfpfp Fractional Part
func (r *RegisterBaudType) SetFracfpfp(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBaudFieldFracfpfpMask)|(uint16(value)<<RegisterBaudFieldFracfpfpShift))
}

// RegisterRxplType USART_INT Receive Pulse Length
type RegisterRxplType uint8

func (r *RegisterRxplType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterRxplType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterRxplType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterRxplType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterRxplType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterRxplFieldRxplShift = 0
	RegisterRxplFieldRxplMask  = 0xff
)

// GetRxpl Receive Pulse Length
func (r *RegisterRxplType) GetRxpl() uint8 {
	return uint8((volatile.LoadUint8((*uint8)(r)) & RegisterRxplFieldRxplMask) >> RegisterRxplFieldRxplShift)
}

// SetRxpl Receive Pulse Length
func (r *RegisterRxplType) SetRxpl(value uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterRxplFieldRxplMask)|(uint8(value)<<RegisterRxplFieldRxplShift))
}

// RegisterIntenclrType USART_INT Interrupt Enable Clear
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
	RegisterIntenclrFieldRxsShift = 3
	RegisterIntenclrFieldRxsMask  = 0x8
)

// GetRxs Receive Start Interrupt Disable
func (r *RegisterIntenclrType) GetRxs() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldRxsMask) != 0
}

// ClearRxs Receive Start Interrupt Disable
//
// ClearRxs clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearRxs() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldRxsMask)
}

const (
	RegisterIntenclrFieldCtsicShift = 4
	RegisterIntenclrFieldCtsicMask  = 0x10
)

// GetCtsic Clear To Send Input Change Interrupt Disable
func (r *RegisterIntenclrType) GetCtsic() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldCtsicMask) != 0
}

// ClearCtsic Clear To Send Input Change Interrupt Disable
//
// ClearCtsic clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearCtsic() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldCtsicMask)
}

const (
	RegisterIntenclrFieldRxbrkShift = 5
	RegisterIntenclrFieldRxbrkMask  = 0x20
)

// GetRxbrk Break Received Interrupt Disable
func (r *RegisterIntenclrType) GetRxbrk() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldRxbrkMask) != 0
}

// ClearRxbrk Break Received Interrupt Disable
//
// ClearRxbrk clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearRxbrk() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldRxbrkMask)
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

// RegisterIntensetType USART_INT Interrupt Enable Set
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
	RegisterIntensetFieldRxsShift = 3
	RegisterIntensetFieldRxsMask  = 0x8
)

// GetRxs Receive Start Interrupt Enable
func (r *RegisterIntensetType) GetRxs() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldRxsMask) != 0
}

// SetRxs Receive Start Interrupt Enable
//
// SetRxs sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetRxs() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldRxsMask)
}

const (
	RegisterIntensetFieldCtsicShift = 4
	RegisterIntensetFieldCtsicMask  = 0x10
)

// GetCtsic Clear To Send Input Change Interrupt Enable
func (r *RegisterIntensetType) GetCtsic() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldCtsicMask) != 0
}

// SetCtsic Clear To Send Input Change Interrupt Enable
//
// SetCtsic sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetCtsic() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldCtsicMask)
}

const (
	RegisterIntensetFieldRxbrkShift = 5
	RegisterIntensetFieldRxbrkMask  = 0x20
)

// GetRxbrk Break Received Interrupt Enable
func (r *RegisterIntensetType) GetRxbrk() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldRxbrkMask) != 0
}

// SetRxbrk Break Received Interrupt Enable
//
// SetRxbrk sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetRxbrk() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldRxbrkMask)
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

// RegisterIntflagType USART_INT Interrupt Flag Status and Clear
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
	RegisterIntflagFieldRxsShift = 3
	RegisterIntflagFieldRxsMask  = 0x8
)

// GetRxs Receive Start Interrupt
func (r *RegisterIntflagType) GetRxs() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldRxsMask) != 0
}

// ClearRxs Receive Start Interrupt
//
// ClearRxs clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearRxs() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldRxsMask)
}

const (
	RegisterIntflagFieldCtsicShift = 4
	RegisterIntflagFieldCtsicMask  = 0x10
)

// GetCtsic Clear To Send Input Change Interrupt
func (r *RegisterIntflagType) GetCtsic() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldCtsicMask) != 0
}

// ClearCtsic Clear To Send Input Change Interrupt
//
// ClearCtsic clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearCtsic() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldCtsicMask)
}

const (
	RegisterIntflagFieldRxbrkShift = 5
	RegisterIntflagFieldRxbrkMask  = 0x20
)

// GetRxbrk Break Received Interrupt
func (r *RegisterIntflagType) GetRxbrk() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldRxbrkMask) != 0
}

// ClearRxbrk Break Received Interrupt
//
// ClearRxbrk clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearRxbrk() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldRxbrkMask)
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

// RegisterStatusType USART_INT Status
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
	RegisterStatusFieldPerrShift = 0
	RegisterStatusFieldPerrMask  = 0x1
)

// GetPerr Parity Error
func (r *RegisterStatusType) GetPerr() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldPerrMask) != 0
}

// ClearPerr Parity Error
//
// ClearPerr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearPerr() {
	volatile.StoreUint16((*uint16)(r), RegisterStatusFieldPerrMask)
}

const (
	RegisterStatusFieldFerrShift = 1
	RegisterStatusFieldFerrMask  = 0x2
)

// GetFerr Frame Error
func (r *RegisterStatusType) GetFerr() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldFerrMask) != 0
}

// ClearFerr Frame Error
//
// ClearFerr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearFerr() {
	volatile.StoreUint16((*uint16)(r), RegisterStatusFieldFerrMask)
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
	RegisterStatusFieldCtsShift = 3
	RegisterStatusFieldCtsMask  = 0x8
)

// GetCts Clear To Send
func (r *RegisterStatusType) GetCts() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldCtsMask) != 0
}

const (
	RegisterStatusFieldIsfShift = 4
	RegisterStatusFieldIsfMask  = 0x10
)

// GetIsf Inconsistent Sync Field
func (r *RegisterStatusType) GetIsf() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldIsfMask) != 0
}

// ClearIsf Inconsistent Sync Field
//
// ClearIsf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearIsf() {
	volatile.StoreUint16((*uint16)(r), RegisterStatusFieldIsfMask)
}

const (
	RegisterStatusFieldCollShift = 5
	RegisterStatusFieldCollMask  = 0x20
)

// GetColl Collision Detected
func (r *RegisterStatusType) GetColl() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldCollMask) != 0
}

// ClearColl Collision Detected
//
// ClearColl clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearColl() {
	volatile.StoreUint16((*uint16)(r), RegisterStatusFieldCollMask)
}

const (
	RegisterStatusFieldTxeShift = 6
	RegisterStatusFieldTxeMask  = 0x40
)

// GetTxe Transmitter Empty
func (r *RegisterStatusType) GetTxe() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldTxeMask) != 0
}

// RegisterSyncbusyType USART_INT Synchronization Busy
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

// RegisterDataType USART_INT Data
type RegisterDataType uint16

func (r *RegisterDataType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterDataType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterDataType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterDataType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterDataType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterDataFieldDataShift = 0
	RegisterDataFieldDataMask  = 0x1ff
)

// GetData Data Value
func (r *RegisterDataType) GetData() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterDataFieldDataMask) >> RegisterDataFieldDataShift)
}

// SetData Data Value
func (r *RegisterDataType) SetData(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterDataFieldDataMask)|(uint16(value)<<RegisterDataFieldDataShift))
}

// RegisterDbgctrlType USART_INT Debug Control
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
