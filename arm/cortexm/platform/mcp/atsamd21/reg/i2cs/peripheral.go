//go:build arm && cortexm && cortexm0 && cortexm0plus && armv6m && thumb && (atsamd21j18a || atsamd21e15a || atsamd21e15b || atsamd21e15bu || atsamd21e15cu || atsamd21e15l || atsamd21e16a || atsamd21e16b || atsamd21e16bu || atsamd21e16cu || atsamd21e16l || atsamd21e17a || atsamd21e17d || atsamd21e17du || atsamd21e17l || atsamd21e18a || atsamd21g15a || atsamd21g15b || atsamd21g15l || atsamd21g16a || atsamd21g16b || atsamd21g16l || atsamd21g17a || atsamd21g17au || atsamd21g17d || atsamd21g17l || atsamd21g18a || atsamd21g18au || atsamd21j15a || atsamd21j15b || atsamd21j16a || atsamd21j16b || atsamd21j17a || atsamd21j17d)

package i2cs

import (
	"unsafe"
	"volatile"
)

var (
	I2cs0 = (*_i2cs)(unsafe.Pointer(uintptr(0x42000800)))
	I2cs1 = (*_i2cs)(unsafe.Pointer(uintptr(0x42000c00)))
	I2cs2 = (*_i2cs)(unsafe.Pointer(uintptr(0x42001000)))
	I2cs3 = (*_i2cs)(unsafe.Pointer(uintptr(0x42001400)))
	I2cs4 = (*_i2cs)(unsafe.Pointer(uintptr(0x42001800)))
	I2cs5 = (*_i2cs)(unsafe.Pointer(uintptr(0x42001c00)))

	Instances = [6]*_i2cs{
		I2cs0,
		I2cs1,
		I2cs2,
		I2cs3,
		I2cs4,
		I2cs5,
	}
)

type _i2cs struct {
	Ctrla    RegisterCtrlaType
	Ctrlb    RegisterCtrlbType
	_        [12]byte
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
}

// RegisterCtrlaType I2CS Control A
type RegisterCtrlaType uint32

func (r *RegisterCtrlaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrlaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtrlaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtrlaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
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
func (r *RegisterCtrlaType) GetSwrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldSwrstMask) != 0
}

// SetSwrst Software Reset
func (r *RegisterCtrlaType) SetSwrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlaFieldSwrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlaFieldSwrstMask)
	}
}

const (
	RegisterCtrlaFieldEnableShift = 1
	RegisterCtrlaFieldEnableMask  = 0x2
)

// GetEnable Enable
func (r *RegisterCtrlaType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldEnableMask) != 0
}

// SetEnable Enable
func (r *RegisterCtrlaType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlaFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlaFieldEnableMask)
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
func (r *RegisterCtrlaType) GetMode() RegisterCtrlaFieldModeEnumType {
	return RegisterCtrlaFieldModeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldModeMask) >> RegisterCtrlaFieldModeShift)
}

// SetMode Operating Mode
func (r *RegisterCtrlaType) SetMode(value RegisterCtrlaFieldModeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlaFieldModeMask)|(uint32(value)<<RegisterCtrlaFieldModeShift))
}

const (
	RegisterCtrlaFieldRunstdbyShift = 7
	RegisterCtrlaFieldRunstdbyMask  = 0x80
)

// GetRunstdby Run during Standby
func (r *RegisterCtrlaType) GetRunstdby() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldRunstdbyMask) != 0
}

// SetRunstdby Run during Standby
func (r *RegisterCtrlaType) SetRunstdby(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlaFieldRunstdbyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlaFieldRunstdbyMask)
	}
}

const (
	RegisterCtrlaFieldPinoutShift = 16
	RegisterCtrlaFieldPinoutMask  = 0x10000
)

// GetPinout Pin Usage
func (r *RegisterCtrlaType) GetPinout() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldPinoutMask) != 0
}

// SetPinout Pin Usage
func (r *RegisterCtrlaType) SetPinout(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlaFieldPinoutMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlaFieldPinoutMask)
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
func (r *RegisterCtrlaType) GetSdahold() RegisterCtrlaFieldSdaholdEnumType {
	return RegisterCtrlaFieldSdaholdEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldSdaholdMask) >> RegisterCtrlaFieldSdaholdShift)
}

// SetSdahold SDA Hold Time
func (r *RegisterCtrlaType) SetSdahold(value RegisterCtrlaFieldSdaholdEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlaFieldSdaholdMask)|(uint32(value)<<RegisterCtrlaFieldSdaholdShift))
}

const (
	RegisterCtrlaFieldSexttoenShift = 23
	RegisterCtrlaFieldSexttoenMask  = 0x800000
)

// GetSexttoen Slave SCL Low Extend Timeout
func (r *RegisterCtrlaType) GetSexttoen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldSexttoenMask) != 0
}

// SetSexttoen Slave SCL Low Extend Timeout
func (r *RegisterCtrlaType) SetSexttoen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlaFieldSexttoenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlaFieldSexttoenMask)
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
func (r *RegisterCtrlaType) GetSpeed() RegisterCtrlaFieldSpeedEnumType {
	return RegisterCtrlaFieldSpeedEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldSpeedMask) >> RegisterCtrlaFieldSpeedShift)
}

// SetSpeed Transfer Speed
func (r *RegisterCtrlaType) SetSpeed(value RegisterCtrlaFieldSpeedEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlaFieldSpeedMask)|(uint32(value)<<RegisterCtrlaFieldSpeedShift))
}

const (
	RegisterCtrlaFieldSclsmShift = 27
	RegisterCtrlaFieldSclsmMask  = 0x8000000
)

// GetSclsm SCL Clock Stretch Mode
func (r *RegisterCtrlaType) GetSclsm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldSclsmMask) != 0
}

// SetSclsm SCL Clock Stretch Mode
func (r *RegisterCtrlaType) SetSclsm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlaFieldSclsmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlaFieldSclsmMask)
	}
}

const (
	RegisterCtrlaFieldLowtoutenShift = 30
	RegisterCtrlaFieldLowtoutenMask  = 0x40000000
)

// GetLowtouten SCL Low Timeout Enable
func (r *RegisterCtrlaType) GetLowtouten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldLowtoutenMask) != 0
}

// SetLowtouten SCL Low Timeout Enable
func (r *RegisterCtrlaType) SetLowtouten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlaFieldLowtoutenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlaFieldLowtoutenMask)
	}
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

// RegisterIntenclrType I2CS Interrupt Enable Clear
type RegisterIntenclrType uint8

func (r *RegisterIntenclrType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterIntenclrType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterIntenclrType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterIntenclrType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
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

// SetPrec Stop Received Interrupt Disable
func (r *RegisterIntenclrType) SetPrec(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntenclrFieldPrecMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntenclrFieldPrecMask)
	}
}

const (
	RegisterIntenclrFieldAmatchShift = 1
	RegisterIntenclrFieldAmatchMask  = 0x2
)

// GetAmatch Address Match Interrupt Disable
func (r *RegisterIntenclrType) GetAmatch() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldAmatchMask) != 0
}

// SetAmatch Address Match Interrupt Disable
func (r *RegisterIntenclrType) SetAmatch(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntenclrFieldAmatchMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntenclrFieldAmatchMask)
	}
}

const (
	RegisterIntenclrFieldDrdyShift = 2
	RegisterIntenclrFieldDrdyMask  = 0x4
)

// GetDrdy Data Interrupt Disable
func (r *RegisterIntenclrType) GetDrdy() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldDrdyMask) != 0
}

// SetDrdy Data Interrupt Disable
func (r *RegisterIntenclrType) SetDrdy(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntenclrFieldDrdyMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntenclrFieldDrdyMask)
	}
}

const (
	RegisterIntenclrFieldErrorShift = 7
	RegisterIntenclrFieldErrorMask  = 0x80
)

// GetError Combined Error Interrupt Disable
func (r *RegisterIntenclrType) GetError() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldErrorMask) != 0
}

// SetError Combined Error Interrupt Disable
func (r *RegisterIntenclrType) SetError(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntenclrFieldErrorMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntenclrFieldErrorMask)
	}
}

// RegisterIntensetType I2CS Interrupt Enable Set
type RegisterIntensetType uint8

func (r *RegisterIntensetType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterIntensetType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterIntensetType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterIntensetType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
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
func (r *RegisterIntensetType) SetPrec(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntensetFieldPrecMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntensetFieldPrecMask)
	}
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
func (r *RegisterIntensetType) SetAmatch(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntensetFieldAmatchMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntensetFieldAmatchMask)
	}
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
func (r *RegisterIntensetType) SetDrdy(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntensetFieldDrdyMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntensetFieldDrdyMask)
	}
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
func (r *RegisterIntensetType) SetError(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntensetFieldErrorMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntensetFieldErrorMask)
	}
}

// RegisterIntflagType I2CS Interrupt Flag Status and Clear
type RegisterIntflagType uint8

func (r *RegisterIntflagType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterIntflagType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterIntflagType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterIntflagType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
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

// SetPrec Stop Received Interrupt
func (r *RegisterIntflagType) SetPrec(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntflagFieldPrecMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntflagFieldPrecMask)
	}
}

const (
	RegisterIntflagFieldAmatchShift = 1
	RegisterIntflagFieldAmatchMask  = 0x2
)

// GetAmatch Address Match Interrupt
func (r *RegisterIntflagType) GetAmatch() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldAmatchMask) != 0
}

// SetAmatch Address Match Interrupt
func (r *RegisterIntflagType) SetAmatch(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntflagFieldAmatchMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntflagFieldAmatchMask)
	}
}

const (
	RegisterIntflagFieldDrdyShift = 2
	RegisterIntflagFieldDrdyMask  = 0x4
)

// GetDrdy Data Interrupt
func (r *RegisterIntflagType) GetDrdy() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldDrdyMask) != 0
}

// SetDrdy Data Interrupt
func (r *RegisterIntflagType) SetDrdy(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntflagFieldDrdyMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntflagFieldDrdyMask)
	}
}

const (
	RegisterIntflagFieldErrorShift = 7
	RegisterIntflagFieldErrorMask  = 0x80
)

// GetError Combined Error Interrupt
func (r *RegisterIntflagType) GetError() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldErrorMask) != 0
}

// SetError Combined Error Interrupt
func (r *RegisterIntflagType) SetError(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntflagFieldErrorMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntflagFieldErrorMask)
	}
}

// RegisterStatusType I2CS Status
type RegisterStatusType uint16

func (r *RegisterStatusType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterStatusType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterStatusType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterStatusType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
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

// SetBuserr Bus Error
func (r *RegisterStatusType) SetBuserr(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterStatusFieldBuserrMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterStatusFieldBuserrMask)
	}
}

const (
	RegisterStatusFieldCollShift = 1
	RegisterStatusFieldCollMask  = 0x2
)

// GetColl Transmit Collision
func (r *RegisterStatusType) GetColl() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldCollMask) != 0
}

// SetColl Transmit Collision
func (r *RegisterStatusType) SetColl(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterStatusFieldCollMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterStatusFieldCollMask)
	}
}

const (
	RegisterStatusFieldRxnackShift = 2
	RegisterStatusFieldRxnackMask  = 0x4
)

// GetRxnack Received Not Acknowledge
func (r *RegisterStatusType) GetRxnack() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldRxnackMask) != 0
}

// SetRxnack Received Not Acknowledge
func (r *RegisterStatusType) SetRxnack(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterStatusFieldRxnackMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterStatusFieldRxnackMask)
	}
}

const (
	RegisterStatusFieldDirShift = 3
	RegisterStatusFieldDirMask  = 0x8
)

// GetDir Read/Write Direction
func (r *RegisterStatusType) GetDir() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldDirMask) != 0
}

// SetDir Read/Write Direction
func (r *RegisterStatusType) SetDir(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterStatusFieldDirMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterStatusFieldDirMask)
	}
}

const (
	RegisterStatusFieldSrShift = 4
	RegisterStatusFieldSrMask  = 0x10
)

// GetSr Repeated Start
func (r *RegisterStatusType) GetSr() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldSrMask) != 0
}

// SetSr Repeated Start
func (r *RegisterStatusType) SetSr(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterStatusFieldSrMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterStatusFieldSrMask)
	}
}

const (
	RegisterStatusFieldLowtoutShift = 6
	RegisterStatusFieldLowtoutMask  = 0x40
)

// GetLowtout SCL Low Timeout
func (r *RegisterStatusType) GetLowtout() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldLowtoutMask) != 0
}

// SetLowtout SCL Low Timeout
func (r *RegisterStatusType) SetLowtout(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterStatusFieldLowtoutMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterStatusFieldLowtoutMask)
	}
}

const (
	RegisterStatusFieldClkholdShift = 7
	RegisterStatusFieldClkholdMask  = 0x80
)

// GetClkhold Clock Hold
func (r *RegisterStatusType) GetClkhold() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldClkholdMask) != 0
}

// SetClkhold Clock Hold
func (r *RegisterStatusType) SetClkhold(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterStatusFieldClkholdMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterStatusFieldClkholdMask)
	}
}

const (
	RegisterStatusFieldSexttoutShift = 9
	RegisterStatusFieldSexttoutMask  = 0x200
)

// GetSexttout Slave SCL Low Extend Timeout
func (r *RegisterStatusType) GetSexttout() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldSexttoutMask) != 0
}

// SetSexttout Slave SCL Low Extend Timeout
func (r *RegisterStatusType) SetSexttout(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterStatusFieldSexttoutMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterStatusFieldSexttoutMask)
	}
}

const (
	RegisterStatusFieldHsShift = 10
	RegisterStatusFieldHsMask  = 0x400
)

// GetHs High Speed
func (r *RegisterStatusType) GetHs() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldHsMask) != 0
}

// SetHs High Speed
func (r *RegisterStatusType) SetHs(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterStatusFieldHsMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterStatusFieldHsMask)
	}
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
type RegisterDataType uint8

func (r *RegisterDataType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterDataType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterDataType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterDataType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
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
func (r *RegisterDataType) GetData() uint8 {
	return uint8((volatile.LoadUint8((*uint8)(r)) & RegisterDataFieldDataMask) >> RegisterDataFieldDataShift)
}

// SetData Data Value
func (r *RegisterDataType) SetData(value uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterDataFieldDataMask)|(uint8(value)<<RegisterDataFieldDataShift))
}
