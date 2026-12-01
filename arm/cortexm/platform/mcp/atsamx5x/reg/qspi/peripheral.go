//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && (atsame54p20a || atsamd51g18a || atsamd51g19a || atsamd51j18a || atsamd51j19a || atsamd51j20a || atsamd51n19a || atsamd51n20a || atsamd51p19a || atsamd51p20a || atsame51g18a || atsame51g19a || atsame51j18a || atsame51j19a || atsame51j20a || atsame51n19a || atsame51n20a || atsame53j18a || atsame53j19a || atsame53j20a || atsame53n19a || atsame53n20a || atsame54n19a || atsame54n20a || atsame54p19a)

package qspi

import (
	"unsafe"
	"volatile"
)

var (
	Qspi = (*_qspi)(unsafe.Pointer(uintptr(0x42003400)))
)

type _qspi struct {
	Ctrla      RegisterCtrlaType
	Ctrlb      RegisterCtrlbType
	Baud       RegisterBaudType
	Rxdata     RegisterRxdataType
	Txdata     RegisterTxdataType
	Intenclr   RegisterIntenclrType
	Intenset   RegisterIntensetType
	Intflag    RegisterIntflagType
	Status     RegisterStatusType
	_          [12]byte
	Instraddr  RegisterInstraddrType
	Instrctrl  RegisterInstrctrlType
	Instrframe RegisterInstrframeType
	_          [4]byte
	Scrambctrl RegisterScrambctrlType
	Scrambkey  RegisterScrambkeyType
}

// RegisterCtrlaType Control A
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

const (
	RegisterCtrlaFieldLastxferShift = 24
	RegisterCtrlaFieldLastxferMask  = 0x1000000
)

// GetLastxfer Last Transfer
func (r *RegisterCtrlaType) GetLastxfer() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldLastxferMask) != 0
}

// SetLastxfer Last Transfer
func (r *RegisterCtrlaType) SetLastxfer(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlaFieldLastxferMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlaFieldLastxferMask)
	}
}

// RegisterCtrlbType Control B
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

type RegisterCtrlbFieldModeEnumType bool

const (
	// RegisterCtrlbFieldModeEnumSpi SPI operating mode
	RegisterCtrlbFieldModeEnumSpi RegisterCtrlbFieldModeEnumType = false

	// RegisterCtrlbFieldModeEnumMemory Serial Memory operating mode
	RegisterCtrlbFieldModeEnumMemory RegisterCtrlbFieldModeEnumType = true

	RegisterCtrlbFieldModeShift = 0
	RegisterCtrlbFieldModeMask  = 0x1
)

// GetMode Serial Memory Mode
func (r *RegisterCtrlbType) GetMode() RegisterCtrlbFieldModeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlbFieldModeMask) != 0
}

// SetMode Serial Memory Mode
func (r *RegisterCtrlbType) SetMode(value RegisterCtrlbFieldModeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlbFieldModeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlbFieldModeMask)
	}
}

const (
	RegisterCtrlbFieldLoopenShift = 1
	RegisterCtrlbFieldLoopenMask  = 0x2
)

// GetLoopen Local Loopback Enable
func (r *RegisterCtrlbType) GetLoopen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlbFieldLoopenMask) != 0
}

// SetLoopen Local Loopback Enable
func (r *RegisterCtrlbType) SetLoopen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlbFieldLoopenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlbFieldLoopenMask)
	}
}

const (
	RegisterCtrlbFieldWdrbtShift = 2
	RegisterCtrlbFieldWdrbtMask  = 0x4
)

// GetWdrbt Wait Data Read Before Transfer
func (r *RegisterCtrlbType) GetWdrbt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlbFieldWdrbtMask) != 0
}

// SetWdrbt Wait Data Read Before Transfer
func (r *RegisterCtrlbType) SetWdrbt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlbFieldWdrbtMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlbFieldWdrbtMask)
	}
}

const (
	RegisterCtrlbFieldSmemregShift = 3
	RegisterCtrlbFieldSmemregMask  = 0x8
)

// GetSmemreg Serial Memory reg
func (r *RegisterCtrlbType) GetSmemreg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlbFieldSmemregMask) != 0
}

// SetSmemreg Serial Memory reg
func (r *RegisterCtrlbType) SetSmemreg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlbFieldSmemregMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlbFieldSmemregMask)
	}
}

type RegisterCtrlbFieldCsmodeEnumType uint8

const (
	// RegisterCtrlbFieldCsmodeEnumNoreload The chip select is deasserted if TD has not been reloaded before the end of the current transfer.
	RegisterCtrlbFieldCsmodeEnumNoreload RegisterCtrlbFieldCsmodeEnumType = 0x0

	// RegisterCtrlbFieldCsmodeEnumLastxfer The chip select is deasserted when the bit LASTXFER is written at 1 and the character written in TD has been transferred.
	RegisterCtrlbFieldCsmodeEnumLastxfer RegisterCtrlbFieldCsmodeEnumType = 0x1

	// RegisterCtrlbFieldCsmodeEnumSystematically The chip select is deasserted systematically after each transfer.
	RegisterCtrlbFieldCsmodeEnumSystematically RegisterCtrlbFieldCsmodeEnumType = 0x2

	RegisterCtrlbFieldCsmodeShift = 4
	RegisterCtrlbFieldCsmodeMask  = 0x30
)

// GetCsmode Chip Select Mode
func (r *RegisterCtrlbType) GetCsmode() RegisterCtrlbFieldCsmodeEnumType {
	return RegisterCtrlbFieldCsmodeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlbFieldCsmodeMask) >> RegisterCtrlbFieldCsmodeShift)
}

// SetCsmode Chip Select Mode
func (r *RegisterCtrlbType) SetCsmode(value RegisterCtrlbFieldCsmodeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlbFieldCsmodeMask)|(uint32(value)<<RegisterCtrlbFieldCsmodeShift))
}

type RegisterCtrlbFieldDatalenEnumType uint8

const (
	// RegisterCtrlbFieldDatalenEnumV_8bits 8-bits transfer
	RegisterCtrlbFieldDatalenEnumV_8bits RegisterCtrlbFieldDatalenEnumType = 0x0

	// RegisterCtrlbFieldDatalenEnumV_9bits 9 bits transfer
	RegisterCtrlbFieldDatalenEnumV_9bits RegisterCtrlbFieldDatalenEnumType = 0x1

	// RegisterCtrlbFieldDatalenEnumV_10bits 10-bits transfer
	RegisterCtrlbFieldDatalenEnumV_10bits RegisterCtrlbFieldDatalenEnumType = 0x2

	// RegisterCtrlbFieldDatalenEnumV_11bits 11-bits transfer
	RegisterCtrlbFieldDatalenEnumV_11bits RegisterCtrlbFieldDatalenEnumType = 0x3

	// RegisterCtrlbFieldDatalenEnumV_12bits 12-bits transfer
	RegisterCtrlbFieldDatalenEnumV_12bits RegisterCtrlbFieldDatalenEnumType = 0x4

	// RegisterCtrlbFieldDatalenEnumV_13bits 13-bits transfer
	RegisterCtrlbFieldDatalenEnumV_13bits RegisterCtrlbFieldDatalenEnumType = 0x5

	// RegisterCtrlbFieldDatalenEnumV_14bits 14-bits transfer
	RegisterCtrlbFieldDatalenEnumV_14bits RegisterCtrlbFieldDatalenEnumType = 0x6

	// RegisterCtrlbFieldDatalenEnumV_15bits 15-bits transfer
	RegisterCtrlbFieldDatalenEnumV_15bits RegisterCtrlbFieldDatalenEnumType = 0x7

	// RegisterCtrlbFieldDatalenEnumV_16bits 16-bits transfer
	RegisterCtrlbFieldDatalenEnumV_16bits RegisterCtrlbFieldDatalenEnumType = 0x8

	RegisterCtrlbFieldDatalenShift = 8
	RegisterCtrlbFieldDatalenMask  = 0xf00
)

// GetDatalen Data Length
func (r *RegisterCtrlbType) GetDatalen() RegisterCtrlbFieldDatalenEnumType {
	return RegisterCtrlbFieldDatalenEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlbFieldDatalenMask) >> RegisterCtrlbFieldDatalenShift)
}

// SetDatalen Data Length
func (r *RegisterCtrlbType) SetDatalen(value RegisterCtrlbFieldDatalenEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlbFieldDatalenMask)|(uint32(value)<<RegisterCtrlbFieldDatalenShift))
}

const (
	RegisterCtrlbFieldDlybctShift = 16
	RegisterCtrlbFieldDlybctMask  = 0xff0000
)

// GetDlybct Delay Between Consecutive Transfers
func (r *RegisterCtrlbType) GetDlybct() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlbFieldDlybctMask) >> RegisterCtrlbFieldDlybctShift)
}

// SetDlybct Delay Between Consecutive Transfers
func (r *RegisterCtrlbType) SetDlybct(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlbFieldDlybctMask)|(uint32(value)<<RegisterCtrlbFieldDlybctShift))
}

const (
	RegisterCtrlbFieldDlycsShift = 24
	RegisterCtrlbFieldDlycsMask  = 0xff000000
)

// GetDlycs Minimum Inactive CS Delay
func (r *RegisterCtrlbType) GetDlycs() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlbFieldDlycsMask) >> RegisterCtrlbFieldDlycsShift)
}

// SetDlycs Minimum Inactive CS Delay
func (r *RegisterCtrlbType) SetDlycs(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlbFieldDlycsMask)|(uint32(value)<<RegisterCtrlbFieldDlycsShift))
}

// RegisterBaudType Baud Rate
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
	RegisterBaudFieldCpolShift = 0
	RegisterBaudFieldCpolMask  = 0x1
)

// GetCpol Clock Polarity
func (r *RegisterBaudType) GetCpol() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBaudFieldCpolMask) != 0
}

// SetCpol Clock Polarity
func (r *RegisterBaudType) SetCpol(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBaudFieldCpolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBaudFieldCpolMask)
	}
}

const (
	RegisterBaudFieldCphaShift = 1
	RegisterBaudFieldCphaMask  = 0x2
)

// GetCpha Clock Phase
func (r *RegisterBaudType) GetCpha() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBaudFieldCphaMask) != 0
}

// SetCpha Clock Phase
func (r *RegisterBaudType) SetCpha(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBaudFieldCphaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBaudFieldCphaMask)
	}
}

const (
	RegisterBaudFieldBaudShift = 8
	RegisterBaudFieldBaudMask  = 0xff00
)

// GetBaud Serial Clock Baud Rate
func (r *RegisterBaudType) GetBaud() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBaudFieldBaudMask) >> RegisterBaudFieldBaudShift)
}

// SetBaud Serial Clock Baud Rate
func (r *RegisterBaudType) SetBaud(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBaudFieldBaudMask)|(uint32(value)<<RegisterBaudFieldBaudShift))
}

const (
	RegisterBaudFieldDlybsShift = 16
	RegisterBaudFieldDlybsMask  = 0xff0000
)

// GetDlybs Delay Before SCK
func (r *RegisterBaudType) GetDlybs() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBaudFieldDlybsMask) >> RegisterBaudFieldDlybsShift)
}

// SetDlybs Delay Before SCK
func (r *RegisterBaudType) SetDlybs(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBaudFieldDlybsMask)|(uint32(value)<<RegisterBaudFieldDlybsShift))
}

// RegisterRxdataType Receive Data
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
	RegisterRxdataFieldDataMask  = 0xffff
)

// GetData Receive Data
func (r *RegisterRxdataType) GetData() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRxdataFieldDataMask) >> RegisterRxdataFieldDataShift)
}

// RegisterTxdataType Transmit Data
type RegisterTxdataType uint32

func (r *RegisterTxdataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTxdataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTxdataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTxdataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTxdataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTxdataFieldDataShift = 0
	RegisterTxdataFieldDataMask  = 0xffff
)

// SetData Transmit Data
func (r *RegisterTxdataType) SetData(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxdataFieldDataMask)|(uint32(value)<<RegisterTxdataFieldDataShift))
}

// RegisterIntenclrType Interrupt Enable Clear
type RegisterIntenclrType uint32

func (r *RegisterIntenclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntenclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntenclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntenclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntenclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntenclrFieldRxcShift = 0
	RegisterIntenclrFieldRxcMask  = 0x1
)

// GetRxc Receive Data Register Full Interrupt Disable
func (r *RegisterIntenclrType) GetRxc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldRxcMask) != 0
}

// SetRxc Receive Data Register Full Interrupt Disable
func (r *RegisterIntenclrType) SetRxc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldRxcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldRxcMask)
	}
}

const (
	RegisterIntenclrFieldDreShift = 1
	RegisterIntenclrFieldDreMask  = 0x2
)

// GetDre Transmit Data Register Empty Interrupt Disable
func (r *RegisterIntenclrType) GetDre() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldDreMask) != 0
}

// SetDre Transmit Data Register Empty Interrupt Disable
func (r *RegisterIntenclrType) SetDre(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldDreMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldDreMask)
	}
}

const (
	RegisterIntenclrFieldTxcShift = 2
	RegisterIntenclrFieldTxcMask  = 0x4
)

// GetTxc Transmission Complete Interrupt Disable
func (r *RegisterIntenclrType) GetTxc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldTxcMask) != 0
}

// SetTxc Transmission Complete Interrupt Disable
func (r *RegisterIntenclrType) SetTxc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldTxcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldTxcMask)
	}
}

const (
	RegisterIntenclrFieldErrorShift = 3
	RegisterIntenclrFieldErrorMask  = 0x8
)

// GetError Overrun Error Interrupt Disable
func (r *RegisterIntenclrType) GetError() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldErrorMask) != 0
}

// SetError Overrun Error Interrupt Disable
func (r *RegisterIntenclrType) SetError(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldErrorMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldErrorMask)
	}
}

const (
	RegisterIntenclrFieldCsriseShift = 8
	RegisterIntenclrFieldCsriseMask  = 0x100
)

// GetCsrise Chip Select Rise Interrupt Disable
func (r *RegisterIntenclrType) GetCsrise() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldCsriseMask) != 0
}

// SetCsrise Chip Select Rise Interrupt Disable
func (r *RegisterIntenclrType) SetCsrise(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldCsriseMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldCsriseMask)
	}
}

const (
	RegisterIntenclrFieldInstrendShift = 10
	RegisterIntenclrFieldInstrendMask  = 0x400
)

// GetInstrend Instruction End Interrupt Disable
func (r *RegisterIntenclrType) GetInstrend() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldInstrendMask) != 0
}

// SetInstrend Instruction End Interrupt Disable
func (r *RegisterIntenclrType) SetInstrend(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldInstrendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldInstrendMask)
	}
}

// RegisterIntensetType Interrupt Enable Set
type RegisterIntensetType uint32

func (r *RegisterIntensetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntensetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntensetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntensetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntensetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntensetFieldRxcShift = 0
	RegisterIntensetFieldRxcMask  = 0x1
)

// GetRxc Receive Data Register Full Interrupt Enable
func (r *RegisterIntensetType) GetRxc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldRxcMask) != 0
}

// SetRxc Receive Data Register Full Interrupt Enable
func (r *RegisterIntensetType) SetRxc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldRxcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldRxcMask)
	}
}

const (
	RegisterIntensetFieldDreShift = 1
	RegisterIntensetFieldDreMask  = 0x2
)

// GetDre Transmit Data Register Empty Interrupt Enable
func (r *RegisterIntensetType) GetDre() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldDreMask) != 0
}

// SetDre Transmit Data Register Empty Interrupt Enable
func (r *RegisterIntensetType) SetDre(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldDreMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldDreMask)
	}
}

const (
	RegisterIntensetFieldTxcShift = 2
	RegisterIntensetFieldTxcMask  = 0x4
)

// GetTxc Transmission Complete Interrupt Enable
func (r *RegisterIntensetType) GetTxc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldTxcMask) != 0
}

// SetTxc Transmission Complete Interrupt Enable
func (r *RegisterIntensetType) SetTxc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldTxcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldTxcMask)
	}
}

const (
	RegisterIntensetFieldErrorShift = 3
	RegisterIntensetFieldErrorMask  = 0x8
)

// GetError Overrun Error Interrupt Enable
func (r *RegisterIntensetType) GetError() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldErrorMask) != 0
}

// SetError Overrun Error Interrupt Enable
func (r *RegisterIntensetType) SetError(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldErrorMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldErrorMask)
	}
}

const (
	RegisterIntensetFieldCsriseShift = 8
	RegisterIntensetFieldCsriseMask  = 0x100
)

// GetCsrise Chip Select Rise Interrupt Enable
func (r *RegisterIntensetType) GetCsrise() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldCsriseMask) != 0
}

// SetCsrise Chip Select Rise Interrupt Enable
func (r *RegisterIntensetType) SetCsrise(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldCsriseMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldCsriseMask)
	}
}

const (
	RegisterIntensetFieldInstrendShift = 10
	RegisterIntensetFieldInstrendMask  = 0x400
)

// GetInstrend Instruction End Interrupt Enable
func (r *RegisterIntensetType) GetInstrend() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldInstrendMask) != 0
}

// SetInstrend Instruction End Interrupt Enable
func (r *RegisterIntensetType) SetInstrend(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldInstrendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldInstrendMask)
	}
}

// RegisterIntflagType Interrupt Flag Status and Clear
type RegisterIntflagType uint32

func (r *RegisterIntflagType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntflagType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntflagType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntflagType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntflagType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntflagFieldRxcShift = 0
	RegisterIntflagFieldRxcMask  = 0x1
)

// GetRxc Receive Data Register Full
func (r *RegisterIntflagType) GetRxc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldRxcMask) != 0
}

// SetRxc Receive Data Register Full
func (r *RegisterIntflagType) SetRxc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntflagFieldRxcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntflagFieldRxcMask)
	}
}

const (
	RegisterIntflagFieldDreShift = 1
	RegisterIntflagFieldDreMask  = 0x2
)

// GetDre Transmit Data Register Empty
func (r *RegisterIntflagType) GetDre() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldDreMask) != 0
}

// SetDre Transmit Data Register Empty
func (r *RegisterIntflagType) SetDre(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntflagFieldDreMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntflagFieldDreMask)
	}
}

const (
	RegisterIntflagFieldTxcShift = 2
	RegisterIntflagFieldTxcMask  = 0x4
)

// GetTxc Transmission Complete
func (r *RegisterIntflagType) GetTxc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldTxcMask) != 0
}

// SetTxc Transmission Complete
func (r *RegisterIntflagType) SetTxc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntflagFieldTxcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntflagFieldTxcMask)
	}
}

const (
	RegisterIntflagFieldErrorShift = 3
	RegisterIntflagFieldErrorMask  = 0x8
)

// GetError Overrun Error
func (r *RegisterIntflagType) GetError() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldErrorMask) != 0
}

// SetError Overrun Error
func (r *RegisterIntflagType) SetError(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntflagFieldErrorMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntflagFieldErrorMask)
	}
}

const (
	RegisterIntflagFieldCsriseShift = 8
	RegisterIntflagFieldCsriseMask  = 0x100
)

// GetCsrise Chip Select Rise
func (r *RegisterIntflagType) GetCsrise() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldCsriseMask) != 0
}

// SetCsrise Chip Select Rise
func (r *RegisterIntflagType) SetCsrise(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntflagFieldCsriseMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntflagFieldCsriseMask)
	}
}

const (
	RegisterIntflagFieldInstrendShift = 10
	RegisterIntflagFieldInstrendMask  = 0x400
)

// GetInstrend Instruction End
func (r *RegisterIntflagType) GetInstrend() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldInstrendMask) != 0
}

// SetInstrend Instruction End
func (r *RegisterIntflagType) SetInstrend(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntflagFieldInstrendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntflagFieldInstrendMask)
	}
}

// RegisterStatusType Status Register
type RegisterStatusType uint32

func (r *RegisterStatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStatusFieldEnableShift = 1
	RegisterStatusFieldEnableMask  = 0x2
)

// GetEnable Enable
func (r *RegisterStatusType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldEnableMask) != 0
}

const (
	RegisterStatusFieldCsstatusShift = 9
	RegisterStatusFieldCsstatusMask  = 0x200
)

// GetCsstatus Chip Select
func (r *RegisterStatusType) GetCsstatus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldCsstatusMask) != 0
}

// RegisterInstraddrType Instruction Address
type RegisterInstraddrType uint32

func (r *RegisterInstraddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInstraddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInstraddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInstraddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInstraddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInstraddrFieldAddrShift = 0
	RegisterInstraddrFieldAddrMask  = 0xffffffff
)

// GetAddr Instruction Address
func (r *RegisterInstraddrType) GetAddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInstraddrFieldAddrMask) >> RegisterInstraddrFieldAddrShift)
}

// SetAddr Instruction Address
func (r *RegisterInstraddrType) SetAddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInstraddrFieldAddrMask)|(uint32(value)<<RegisterInstraddrFieldAddrShift))
}

// RegisterInstrctrlType Instruction Code
type RegisterInstrctrlType uint32

func (r *RegisterInstrctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInstrctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInstrctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInstrctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInstrctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInstrctrlFieldInstrShift = 0
	RegisterInstrctrlFieldInstrMask  = 0xff
)

// GetInstr Instruction Code
func (r *RegisterInstrctrlType) GetInstr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInstrctrlFieldInstrMask) >> RegisterInstrctrlFieldInstrShift)
}

// SetInstr Instruction Code
func (r *RegisterInstrctrlType) SetInstr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInstrctrlFieldInstrMask)|(uint32(value)<<RegisterInstrctrlFieldInstrShift))
}

const (
	RegisterInstrctrlFieldOptcodeShift = 16
	RegisterInstrctrlFieldOptcodeMask  = 0xff0000
)

// GetOptcode Option Code
func (r *RegisterInstrctrlType) GetOptcode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInstrctrlFieldOptcodeMask) >> RegisterInstrctrlFieldOptcodeShift)
}

// SetOptcode Option Code
func (r *RegisterInstrctrlType) SetOptcode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInstrctrlFieldOptcodeMask)|(uint32(value)<<RegisterInstrctrlFieldOptcodeShift))
}

// RegisterInstrframeType Instruction Frame
type RegisterInstrframeType uint32

func (r *RegisterInstrframeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInstrframeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInstrframeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInstrframeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInstrframeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterInstrframeFieldWidthEnumType uint8

const (
	// RegisterInstrframeFieldWidthEnumSingle_bit_spi Instruction: Single-bit SPI / Address-Option: Single-bit SPI / Data: Single-bit SPI
	RegisterInstrframeFieldWidthEnumSingle_bit_spi RegisterInstrframeFieldWidthEnumType = 0x0

	// RegisterInstrframeFieldWidthEnumDual_output Instruction: Single-bit SPI / Address-Option: Single-bit SPI / Data: Dual SPI
	RegisterInstrframeFieldWidthEnumDual_output RegisterInstrframeFieldWidthEnumType = 0x1

	// RegisterInstrframeFieldWidthEnumQuad_output Instruction: Single-bit SPI / Address-Option: Single-bit SPI / Data: Quad SPI
	RegisterInstrframeFieldWidthEnumQuad_output RegisterInstrframeFieldWidthEnumType = 0x2

	// RegisterInstrframeFieldWidthEnumDual_io Instruction: Single-bit SPI / Address-Option: Dual SPI / Data: Dual SPI
	RegisterInstrframeFieldWidthEnumDual_io RegisterInstrframeFieldWidthEnumType = 0x3

	// RegisterInstrframeFieldWidthEnumQuad_io Instruction: Single-bit SPI / Address-Option: Quad SPI / Data: Quad SPI
	RegisterInstrframeFieldWidthEnumQuad_io RegisterInstrframeFieldWidthEnumType = 0x4

	// RegisterInstrframeFieldWidthEnumDual_cmd Instruction: Dual SPI / Address-Option: Dual SPI / Data: Dual SPI
	RegisterInstrframeFieldWidthEnumDual_cmd RegisterInstrframeFieldWidthEnumType = 0x5

	// RegisterInstrframeFieldWidthEnumQuad_cmd Instruction: Quad SPI / Address-Option: Quad SPI / Data: Quad SPI
	RegisterInstrframeFieldWidthEnumQuad_cmd RegisterInstrframeFieldWidthEnumType = 0x6

	RegisterInstrframeFieldWidthShift = 0
	RegisterInstrframeFieldWidthMask  = 0x7
)

// GetWidth Instruction Code, Address, Option Code and Data Width
func (r *RegisterInstrframeType) GetWidth() RegisterInstrframeFieldWidthEnumType {
	return RegisterInstrframeFieldWidthEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterInstrframeFieldWidthMask) >> RegisterInstrframeFieldWidthShift)
}

// SetWidth Instruction Code, Address, Option Code and Data Width
func (r *RegisterInstrframeType) SetWidth(value RegisterInstrframeFieldWidthEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInstrframeFieldWidthMask)|(uint32(value)<<RegisterInstrframeFieldWidthShift))
}

const (
	RegisterInstrframeFieldInstrenShift = 4
	RegisterInstrframeFieldInstrenMask  = 0x10
)

// GetInstren Instruction Enable
func (r *RegisterInstrframeType) GetInstren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInstrframeFieldInstrenMask) != 0
}

// SetInstren Instruction Enable
func (r *RegisterInstrframeType) SetInstren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInstrframeFieldInstrenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInstrframeFieldInstrenMask)
	}
}

const (
	RegisterInstrframeFieldAddrenShift = 5
	RegisterInstrframeFieldAddrenMask  = 0x20
)

// GetAddren Address Enable
func (r *RegisterInstrframeType) GetAddren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInstrframeFieldAddrenMask) != 0
}

// SetAddren Address Enable
func (r *RegisterInstrframeType) SetAddren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInstrframeFieldAddrenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInstrframeFieldAddrenMask)
	}
}

const (
	RegisterInstrframeFieldOptcodeenShift = 6
	RegisterInstrframeFieldOptcodeenMask  = 0x40
)

// GetOptcodeen Option Enable
func (r *RegisterInstrframeType) GetOptcodeen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInstrframeFieldOptcodeenMask) != 0
}

// SetOptcodeen Option Enable
func (r *RegisterInstrframeType) SetOptcodeen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInstrframeFieldOptcodeenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInstrframeFieldOptcodeenMask)
	}
}

const (
	RegisterInstrframeFieldDataenShift = 7
	RegisterInstrframeFieldDataenMask  = 0x80
)

// GetDataen Data Enable
func (r *RegisterInstrframeType) GetDataen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInstrframeFieldDataenMask) != 0
}

// SetDataen Data Enable
func (r *RegisterInstrframeType) SetDataen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInstrframeFieldDataenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInstrframeFieldDataenMask)
	}
}

type RegisterInstrframeFieldOptcodelenEnumType uint8

const (
	// RegisterInstrframeFieldOptcodelenEnumV_1bit 1-bit length option code
	RegisterInstrframeFieldOptcodelenEnumV_1bit RegisterInstrframeFieldOptcodelenEnumType = 0x0

	// RegisterInstrframeFieldOptcodelenEnumV_2bits 2-bits length option code
	RegisterInstrframeFieldOptcodelenEnumV_2bits RegisterInstrframeFieldOptcodelenEnumType = 0x1

	// RegisterInstrframeFieldOptcodelenEnumV_4bits 4-bits length option code
	RegisterInstrframeFieldOptcodelenEnumV_4bits RegisterInstrframeFieldOptcodelenEnumType = 0x2

	// RegisterInstrframeFieldOptcodelenEnumV_8bits 8-bits length option code
	RegisterInstrframeFieldOptcodelenEnumV_8bits RegisterInstrframeFieldOptcodelenEnumType = 0x3

	RegisterInstrframeFieldOptcodelenShift = 8
	RegisterInstrframeFieldOptcodelenMask  = 0x300
)

// GetOptcodelen Option Code Length
func (r *RegisterInstrframeType) GetOptcodelen() RegisterInstrframeFieldOptcodelenEnumType {
	return RegisterInstrframeFieldOptcodelenEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterInstrframeFieldOptcodelenMask) >> RegisterInstrframeFieldOptcodelenShift)
}

// SetOptcodelen Option Code Length
func (r *RegisterInstrframeType) SetOptcodelen(value RegisterInstrframeFieldOptcodelenEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInstrframeFieldOptcodelenMask)|(uint32(value)<<RegisterInstrframeFieldOptcodelenShift))
}

type RegisterInstrframeFieldAddrlenEnumType bool

const (
	// RegisterInstrframeFieldAddrlenEnumV_24bits 24-bits address length
	RegisterInstrframeFieldAddrlenEnumV_24bits RegisterInstrframeFieldAddrlenEnumType = false

	// RegisterInstrframeFieldAddrlenEnumV_32bits 32-bits address length
	RegisterInstrframeFieldAddrlenEnumV_32bits RegisterInstrframeFieldAddrlenEnumType = true

	RegisterInstrframeFieldAddrlenShift = 10
	RegisterInstrframeFieldAddrlenMask  = 0x400
)

// GetAddrlen Address Length
func (r *RegisterInstrframeType) GetAddrlen() RegisterInstrframeFieldAddrlenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInstrframeFieldAddrlenMask) != 0
}

// SetAddrlen Address Length
func (r *RegisterInstrframeType) SetAddrlen(value RegisterInstrframeFieldAddrlenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInstrframeFieldAddrlenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInstrframeFieldAddrlenMask)
	}
}

type RegisterInstrframeFieldTfrtypeEnumType uint8

const (
	// RegisterInstrframeFieldTfrtypeEnumRead Read transfer from the serial memory.Scrambling is not performed.Read at random location (fetch) in the serial flash memory is not possible.
	RegisterInstrframeFieldTfrtypeEnumRead RegisterInstrframeFieldTfrtypeEnumType = 0x0

	// RegisterInstrframeFieldTfrtypeEnumReadmemory Read data transfer from the serial memory.If enabled, scrambling is performed.Read at random location (fetch) in the serial flash memory is possible.
	RegisterInstrframeFieldTfrtypeEnumReadmemory RegisterInstrframeFieldTfrtypeEnumType = 0x1

	// RegisterInstrframeFieldTfrtypeEnumWrite Write transfer into the serial memory.Scrambling is not performed.
	RegisterInstrframeFieldTfrtypeEnumWrite RegisterInstrframeFieldTfrtypeEnumType = 0x2

	// RegisterInstrframeFieldTfrtypeEnumWritememory Write data transfer into the serial memory.If enabled, scrambling is performed.
	RegisterInstrframeFieldTfrtypeEnumWritememory RegisterInstrframeFieldTfrtypeEnumType = 0x3

	RegisterInstrframeFieldTfrtypeShift = 12
	RegisterInstrframeFieldTfrtypeMask  = 0x3000
)

// GetTfrtype Data Transfer Type
func (r *RegisterInstrframeType) GetTfrtype() RegisterInstrframeFieldTfrtypeEnumType {
	return RegisterInstrframeFieldTfrtypeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterInstrframeFieldTfrtypeMask) >> RegisterInstrframeFieldTfrtypeShift)
}

// SetTfrtype Data Transfer Type
func (r *RegisterInstrframeType) SetTfrtype(value RegisterInstrframeFieldTfrtypeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInstrframeFieldTfrtypeMask)|(uint32(value)<<RegisterInstrframeFieldTfrtypeShift))
}

const (
	RegisterInstrframeFieldCrmodeShift = 14
	RegisterInstrframeFieldCrmodeMask  = 0x4000
)

// GetCrmode Continuous Read Mode
func (r *RegisterInstrframeType) GetCrmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInstrframeFieldCrmodeMask) != 0
}

// SetCrmode Continuous Read Mode
func (r *RegisterInstrframeType) SetCrmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInstrframeFieldCrmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInstrframeFieldCrmodeMask)
	}
}

const (
	RegisterInstrframeFieldDdrenShift = 15
	RegisterInstrframeFieldDdrenMask  = 0x8000
)

// GetDdren Double Data Rate Enable
func (r *RegisterInstrframeType) GetDdren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInstrframeFieldDdrenMask) != 0
}

// SetDdren Double Data Rate Enable
func (r *RegisterInstrframeType) SetDdren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInstrframeFieldDdrenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInstrframeFieldDdrenMask)
	}
}

const (
	RegisterInstrframeFieldDummylenShift = 16
	RegisterInstrframeFieldDummylenMask  = 0x1f0000
)

// GetDummylen Dummy Cycles Length
func (r *RegisterInstrframeType) GetDummylen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInstrframeFieldDummylenMask) >> RegisterInstrframeFieldDummylenShift)
}

// SetDummylen Dummy Cycles Length
func (r *RegisterInstrframeType) SetDummylen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInstrframeFieldDummylenMask)|(uint32(value)<<RegisterInstrframeFieldDummylenShift))
}

// RegisterScrambctrlType Scrambling Mode
type RegisterScrambctrlType uint32

func (r *RegisterScrambctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterScrambctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterScrambctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterScrambctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterScrambctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterScrambctrlFieldEnableShift = 0
	RegisterScrambctrlFieldEnableMask  = 0x1
)

// GetEnable Scrambling/Unscrambling Enable
func (r *RegisterScrambctrlType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterScrambctrlFieldEnableMask) != 0
}

// SetEnable Scrambling/Unscrambling Enable
func (r *RegisterScrambctrlType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterScrambctrlFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterScrambctrlFieldEnableMask)
	}
}

const (
	RegisterScrambctrlFieldRandomdisShift = 1
	RegisterScrambctrlFieldRandomdisMask  = 0x2
)

// GetRandomdis Scrambling/Unscrambling Random Value Disable
func (r *RegisterScrambctrlType) GetRandomdis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterScrambctrlFieldRandomdisMask) != 0
}

// SetRandomdis Scrambling/Unscrambling Random Value Disable
func (r *RegisterScrambctrlType) SetRandomdis(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterScrambctrlFieldRandomdisMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterScrambctrlFieldRandomdisMask)
	}
}

// RegisterScrambkeyType Scrambling Key
type RegisterScrambkeyType uint32

func (r *RegisterScrambkeyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterScrambkeyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterScrambkeyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterScrambkeyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterScrambkeyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterScrambkeyFieldKeyShift = 0
	RegisterScrambkeyFieldKeyMask  = 0xffffffff
)

// SetKey Scrambling User Key
func (r *RegisterScrambkeyType) SetKey(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScrambkeyFieldKeyMask)|(uint32(value)<<RegisterScrambkeyFieldKeyShift))
}
