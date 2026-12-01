//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && (atsame54p20a || atsamd51g18a || atsamd51g19a || atsamd51j18a || atsamd51j19a || atsamd51j20a || atsamd51n19a || atsamd51n20a || atsamd51p19a || atsamd51p20a || atsame51g18a || atsame51g19a || atsame51j18a || atsame51j19a || atsame51j20a || atsame51n19a || atsame51n20a || atsame53j18a || atsame53j19a || atsame53j20a || atsame53n19a || atsame53n20a || atsame54n19a || atsame54n20a || atsame54p19a)

package usart_ext

import (
	"unsafe"
	"volatile"
)

var (
	UsartExt0 = (*_usartExt)(unsafe.Pointer(uintptr(0x40003000)))
	UsartExt1 = (*_usartExt)(unsafe.Pointer(uintptr(0x40003400)))
	UsartExt2 = (*_usartExt)(unsafe.Pointer(uintptr(0x41012000)))
	UsartExt3 = (*_usartExt)(unsafe.Pointer(uintptr(0x41014000)))
	UsartExt4 = (*_usartExt)(unsafe.Pointer(uintptr(0x43000000)))
	UsartExt5 = (*_usartExt)(unsafe.Pointer(uintptr(0x43000400)))
	UsartExt6 = (*_usartExt)(unsafe.Pointer(uintptr(0x43000800)))
	UsartExt7 = (*_usartExt)(unsafe.Pointer(uintptr(0x43000c00)))

	Instances = [8]*_usartExt{
		UsartExt0,
		UsartExt1,
		UsartExt2,
		UsartExt3,
		UsartExt4,
		UsartExt5,
		UsartExt6,
		UsartExt7,
	}
)

type _usartExt struct {
	Ctrla    RegisterCtrlaType
	Ctrlb    RegisterCtrlbType
	Ctrlc    RegisterCtrlcType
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
	Rxerrcnt RegisterRxerrcntType
	_        [1]byte
	Length   RegisterLengthType
	_        [4]byte
	Data     RegisterDataType
	_        [4]byte
	Dbgctrl  RegisterDbgctrlType
}

// RegisterCtrlaType USART_EXT Control A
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
	RegisterCtrlaFieldIbonShift = 8
	RegisterCtrlaFieldIbonMask  = 0x100
)

// GetIbon Immediate Buffer Overflow Notification
func (r *RegisterCtrlaType) GetIbon() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldIbonMask) != 0
}

// SetIbon Immediate Buffer Overflow Notification
func (r *RegisterCtrlaType) SetIbon(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlaFieldIbonMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlaFieldIbonMask)
	}
}

const (
	RegisterCtrlaFieldTxinvShift = 9
	RegisterCtrlaFieldTxinvMask  = 0x200
)

// GetTxinv Transmit Data Invert
func (r *RegisterCtrlaType) GetTxinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldTxinvMask) != 0
}

// SetTxinv Transmit Data Invert
func (r *RegisterCtrlaType) SetTxinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlaFieldTxinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlaFieldTxinvMask)
	}
}

const (
	RegisterCtrlaFieldRxinvShift = 10
	RegisterCtrlaFieldRxinvMask  = 0x400
)

// GetRxinv Receive Data Invert
func (r *RegisterCtrlaType) GetRxinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldRxinvMask) != 0
}

// SetRxinv Receive Data Invert
func (r *RegisterCtrlaType) SetRxinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlaFieldRxinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlaFieldRxinvMask)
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
func (r *RegisterCtrlaType) GetSampr() RegisterCtrlaFieldSamprEnumType {
	return RegisterCtrlaFieldSamprEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldSamprMask) >> RegisterCtrlaFieldSamprShift)
}

// SetSampr Sample
func (r *RegisterCtrlaType) SetSampr(value RegisterCtrlaFieldSamprEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlaFieldSamprMask)|(uint32(value)<<RegisterCtrlaFieldSamprShift))
}

type RegisterCtrlaFieldTxpoEnumType uint8

const (
	// RegisterCtrlaFieldTxpoEnumPad0 SERCOM PAD[0] is used for data transmission
	RegisterCtrlaFieldTxpoEnumPad0 RegisterCtrlaFieldTxpoEnumType = 0x0

	// RegisterCtrlaFieldTxpoEnumPad3 SERCOM_PAD[0] is used for data transmission
	RegisterCtrlaFieldTxpoEnumPad3 RegisterCtrlaFieldTxpoEnumType = 0x3

	RegisterCtrlaFieldTxpoShift = 16
	RegisterCtrlaFieldTxpoMask  = 0x30000
)

// GetTxpo Transmit Data Pinout
func (r *RegisterCtrlaType) GetTxpo() RegisterCtrlaFieldTxpoEnumType {
	return RegisterCtrlaFieldTxpoEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldTxpoMask) >> RegisterCtrlaFieldTxpoShift)
}

// SetTxpo Transmit Data Pinout
func (r *RegisterCtrlaType) SetTxpo(value RegisterCtrlaFieldTxpoEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlaFieldTxpoMask)|(uint32(value)<<RegisterCtrlaFieldTxpoShift))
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
func (r *RegisterCtrlaType) GetRxpo() RegisterCtrlaFieldRxpoEnumType {
	return RegisterCtrlaFieldRxpoEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldRxpoMask) >> RegisterCtrlaFieldRxpoShift)
}

// SetRxpo Receive Data Pinout
func (r *RegisterCtrlaType) SetRxpo(value RegisterCtrlaFieldRxpoEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlaFieldRxpoMask)|(uint32(value)<<RegisterCtrlaFieldRxpoShift))
}

const (
	RegisterCtrlaFieldSampaShift = 22
	RegisterCtrlaFieldSampaMask  = 0xc00000
)

// GetSampa Sample Adjustment
func (r *RegisterCtrlaType) GetSampa() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldSampaMask) >> RegisterCtrlaFieldSampaShift)
}

// SetSampa Sample Adjustment
func (r *RegisterCtrlaType) SetSampa(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlaFieldSampaMask)|(uint32(value)<<RegisterCtrlaFieldSampaShift))
}

type RegisterCtrlaFieldFormEnumType uint8

const (
	// RegisterCtrlaFieldFormEnumUsart_frame_no_parity USART frame
	RegisterCtrlaFieldFormEnumUsart_frame_no_parity RegisterCtrlaFieldFormEnumType = 0x0

	// RegisterCtrlaFieldFormEnumUsart_frame_with_parity USART frame with parity
	RegisterCtrlaFieldFormEnumUsart_frame_with_parity RegisterCtrlaFieldFormEnumType = 0x1

	// RegisterCtrlaFieldFormEnumUsart_frame_lin_master_mode LIN Master - Break and sync generation
	RegisterCtrlaFieldFormEnumUsart_frame_lin_master_mode RegisterCtrlaFieldFormEnumType = 0x2

	// RegisterCtrlaFieldFormEnumUsart_frame_auto_baud_no_parity Auto-baud - break detection and auto-baud
	RegisterCtrlaFieldFormEnumUsart_frame_auto_baud_no_parity RegisterCtrlaFieldFormEnumType = 0x4

	// RegisterCtrlaFieldFormEnumUsart_frame_auto_baud_with_parity Auto-baud - break detection and auto-baud with parity
	RegisterCtrlaFieldFormEnumUsart_frame_auto_baud_with_parity RegisterCtrlaFieldFormEnumType = 0x5

	// RegisterCtrlaFieldFormEnumUsart_frame_iso_7816 ISO 7816
	RegisterCtrlaFieldFormEnumUsart_frame_iso_7816 RegisterCtrlaFieldFormEnumType = 0x7

	RegisterCtrlaFieldFormShift = 24
	RegisterCtrlaFieldFormMask  = 0xf000000
)

// GetForm Frame Format
func (r *RegisterCtrlaType) GetForm() RegisterCtrlaFieldFormEnumType {
	return RegisterCtrlaFieldFormEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldFormMask) >> RegisterCtrlaFieldFormShift)
}

// SetForm Frame Format
func (r *RegisterCtrlaType) SetForm(value RegisterCtrlaFieldFormEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlaFieldFormMask)|(uint32(value)<<RegisterCtrlaFieldFormShift))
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
func (r *RegisterCtrlaType) GetCmode() RegisterCtrlaFieldCmodeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldCmodeMask) != 0
}

// SetCmode Communication Mode
func (r *RegisterCtrlaType) SetCmode(value RegisterCtrlaFieldCmodeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlaFieldCmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlaFieldCmodeMask)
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
func (r *RegisterCtrlaType) GetCpol() RegisterCtrlaFieldCpolEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldCpolMask) != 0
}

// SetCpol Clock Polarity
func (r *RegisterCtrlaType) SetCpol(value RegisterCtrlaFieldCpolEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlaFieldCpolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlaFieldCpolMask)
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
func (r *RegisterCtrlaType) GetDord() RegisterCtrlaFieldDordEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldDordMask) != 0
}

// SetDord Data Order
func (r *RegisterCtrlaType) SetDord(value RegisterCtrlaFieldDordEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlaFieldDordMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlaFieldDordMask)
	}
}

// RegisterCtrlbType USART_EXT Control B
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
func (r *RegisterCtrlbType) GetChsize() RegisterCtrlbFieldChsizeEnumType {
	return RegisterCtrlbFieldChsizeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlbFieldChsizeMask) >> RegisterCtrlbFieldChsizeShift)
}

// SetChsize Character Size
func (r *RegisterCtrlbType) SetChsize(value RegisterCtrlbFieldChsizeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlbFieldChsizeMask)|(uint32(value)<<RegisterCtrlbFieldChsizeShift))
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
func (r *RegisterCtrlbType) GetSbmode() RegisterCtrlbFieldSbmodeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlbFieldSbmodeMask) != 0
}

// SetSbmode Stop Bit Mode
func (r *RegisterCtrlbType) SetSbmode(value RegisterCtrlbFieldSbmodeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlbFieldSbmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlbFieldSbmodeMask)
	}
}

const (
	RegisterCtrlbFieldColdenShift = 8
	RegisterCtrlbFieldColdenMask  = 0x100
)

// GetColden Collision Detection Enable
func (r *RegisterCtrlbType) GetColden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlbFieldColdenMask) != 0
}

// SetColden Collision Detection Enable
func (r *RegisterCtrlbType) SetColden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlbFieldColdenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlbFieldColdenMask)
	}
}

const (
	RegisterCtrlbFieldSfdeShift = 9
	RegisterCtrlbFieldSfdeMask  = 0x200
)

// GetSfde Start of Frame Detection Enable
func (r *RegisterCtrlbType) GetSfde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlbFieldSfdeMask) != 0
}

// SetSfde Start of Frame Detection Enable
func (r *RegisterCtrlbType) SetSfde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlbFieldSfdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlbFieldSfdeMask)
	}
}

const (
	RegisterCtrlbFieldEncShift = 10
	RegisterCtrlbFieldEncMask  = 0x400
)

// GetEnc Encoding Format
func (r *RegisterCtrlbType) GetEnc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlbFieldEncMask) != 0
}

// SetEnc Encoding Format
func (r *RegisterCtrlbType) SetEnc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlbFieldEncMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlbFieldEncMask)
	}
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
func (r *RegisterCtrlbType) GetPmode() RegisterCtrlbFieldPmodeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlbFieldPmodeMask) != 0
}

// SetPmode Parity Mode
func (r *RegisterCtrlbType) SetPmode(value RegisterCtrlbFieldPmodeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlbFieldPmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlbFieldPmodeMask)
	}
}

const (
	RegisterCtrlbFieldTxenShift = 16
	RegisterCtrlbFieldTxenMask  = 0x10000
)

// GetTxen Transmitter Enable
func (r *RegisterCtrlbType) GetTxen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlbFieldTxenMask) != 0
}

// SetTxen Transmitter Enable
func (r *RegisterCtrlbType) SetTxen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlbFieldTxenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlbFieldTxenMask)
	}
}

const (
	RegisterCtrlbFieldRxenShift = 17
	RegisterCtrlbFieldRxenMask  = 0x20000
)

// GetRxen Receiver Enable
func (r *RegisterCtrlbType) GetRxen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlbFieldRxenMask) != 0
}

// SetRxen Receiver Enable
func (r *RegisterCtrlbType) SetRxen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlbFieldRxenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlbFieldRxenMask)
	}
}

const (
	RegisterCtrlbFieldLincmdShift = 24
	RegisterCtrlbFieldLincmdMask  = 0x3000000
)

// GetLincmd LIN Command
func (r *RegisterCtrlbType) GetLincmd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlbFieldLincmdMask) >> RegisterCtrlbFieldLincmdShift)
}

// SetLincmd LIN Command
func (r *RegisterCtrlbType) SetLincmd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlbFieldLincmdMask)|(uint32(value)<<RegisterCtrlbFieldLincmdShift))
}

// RegisterCtrlcType USART_EXT Control C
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
	RegisterCtrlcFieldGtimeShift = 0
	RegisterCtrlcFieldGtimeMask  = 0x7
)

// GetGtime Guard Time
func (r *RegisterCtrlcType) GetGtime() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlcFieldGtimeMask) >> RegisterCtrlcFieldGtimeShift)
}

// SetGtime Guard Time
func (r *RegisterCtrlcType) SetGtime(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlcFieldGtimeMask)|(uint32(value)<<RegisterCtrlcFieldGtimeShift))
}

const (
	RegisterCtrlcFieldBrklenShift = 8
	RegisterCtrlcFieldBrklenMask  = 0x300
)

// GetBrklen LIN Master Break Length
func (r *RegisterCtrlcType) GetBrklen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlcFieldBrklenMask) >> RegisterCtrlcFieldBrklenShift)
}

// SetBrklen LIN Master Break Length
func (r *RegisterCtrlcType) SetBrklen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlcFieldBrklenMask)|(uint32(value)<<RegisterCtrlcFieldBrklenShift))
}

const (
	RegisterCtrlcFieldHdrdlyShift = 10
	RegisterCtrlcFieldHdrdlyMask  = 0xc00
)

// GetHdrdly LIN Master Header Delay
func (r *RegisterCtrlcType) GetHdrdly() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlcFieldHdrdlyMask) >> RegisterCtrlcFieldHdrdlyShift)
}

// SetHdrdly LIN Master Header Delay
func (r *RegisterCtrlcType) SetHdrdly(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlcFieldHdrdlyMask)|(uint32(value)<<RegisterCtrlcFieldHdrdlyShift))
}

const (
	RegisterCtrlcFieldInackShift = 16
	RegisterCtrlcFieldInackMask  = 0x10000
)

// GetInack Inhibit Not Acknowledge
func (r *RegisterCtrlcType) GetInack() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlcFieldInackMask) != 0
}

// SetInack Inhibit Not Acknowledge
func (r *RegisterCtrlcType) SetInack(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlcFieldInackMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlcFieldInackMask)
	}
}

const (
	RegisterCtrlcFieldDsnackShift = 17
	RegisterCtrlcFieldDsnackMask  = 0x20000
)

// GetDsnack Disable Successive NACK
func (r *RegisterCtrlcType) GetDsnack() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlcFieldDsnackMask) != 0
}

// SetDsnack Disable Successive NACK
func (r *RegisterCtrlcType) SetDsnack(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlcFieldDsnackMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlcFieldDsnackMask)
	}
}

const (
	RegisterCtrlcFieldMaxiterShift = 20
	RegisterCtrlcFieldMaxiterMask  = 0x700000
)

// GetMaxiter Maximum Iterations
func (r *RegisterCtrlcType) GetMaxiter() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlcFieldMaxiterMask) >> RegisterCtrlcFieldMaxiterShift)
}

// SetMaxiter Maximum Iterations
func (r *RegisterCtrlcType) SetMaxiter(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlcFieldMaxiterMask)|(uint32(value)<<RegisterCtrlcFieldMaxiterShift))
}

type RegisterCtrlcFieldData32bEnumType uint8

const (
	// RegisterCtrlcFieldData32bEnumData_read_write_chsize Data reads and writes according CTRLB.CHSIZE
	RegisterCtrlcFieldData32bEnumData_read_write_chsize RegisterCtrlcFieldData32bEnumType = 0x0

	// RegisterCtrlcFieldData32bEnumData_read_chsize_write_32bit Data reads according CTRLB.CHSIZE and writes according 32-bit extension
	RegisterCtrlcFieldData32bEnumData_read_chsize_write_32bit RegisterCtrlcFieldData32bEnumType = 0x1

	// RegisterCtrlcFieldData32bEnumData_read_32bit_write_chsize Data reads according 32-bit extension and writes according CTRLB.CHSIZE
	RegisterCtrlcFieldData32bEnumData_read_32bit_write_chsize RegisterCtrlcFieldData32bEnumType = 0x2

	// RegisterCtrlcFieldData32bEnumData_read_write_32bit Data reads and writes according 32-bit extension
	RegisterCtrlcFieldData32bEnumData_read_write_32bit RegisterCtrlcFieldData32bEnumType = 0x3

	RegisterCtrlcFieldData32bShift = 24
	RegisterCtrlcFieldData32bMask  = 0x3000000
)

// GetData32b Data 32 Bit
func (r *RegisterCtrlcType) GetData32b() RegisterCtrlcFieldData32bEnumType {
	return RegisterCtrlcFieldData32bEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlcFieldData32bMask) >> RegisterCtrlcFieldData32bShift)
}

// SetData32b Data 32 Bit
func (r *RegisterCtrlcType) SetData32b(value RegisterCtrlcFieldData32bEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlcFieldData32bMask)|(uint32(value)<<RegisterCtrlcFieldData32bShift))
}

// RegisterBaudType USART_EXT Baud Rate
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

// RegisterRxplType USART_EXT Receive Pulse Length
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

// RegisterIntenclrType USART_EXT Interrupt Enable Clear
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
	RegisterIntenclrFieldDreShift = 0
	RegisterIntenclrFieldDreMask  = 0x1
)

// GetDre Data Register Empty Interrupt Disable
func (r *RegisterIntenclrType) GetDre() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldDreMask) != 0
}

// SetDre Data Register Empty Interrupt Disable
func (r *RegisterIntenclrType) SetDre(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntenclrFieldDreMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntenclrFieldDreMask)
	}
}

const (
	RegisterIntenclrFieldTxcShift = 1
	RegisterIntenclrFieldTxcMask  = 0x2
)

// GetTxc Transmit Complete Interrupt Disable
func (r *RegisterIntenclrType) GetTxc() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldTxcMask) != 0
}

// SetTxc Transmit Complete Interrupt Disable
func (r *RegisterIntenclrType) SetTxc(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntenclrFieldTxcMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntenclrFieldTxcMask)
	}
}

const (
	RegisterIntenclrFieldRxcShift = 2
	RegisterIntenclrFieldRxcMask  = 0x4
)

// GetRxc Receive Complete Interrupt Disable
func (r *RegisterIntenclrType) GetRxc() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldRxcMask) != 0
}

// SetRxc Receive Complete Interrupt Disable
func (r *RegisterIntenclrType) SetRxc(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntenclrFieldRxcMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntenclrFieldRxcMask)
	}
}

const (
	RegisterIntenclrFieldRxsShift = 3
	RegisterIntenclrFieldRxsMask  = 0x8
)

// GetRxs Receive Start Interrupt Disable
func (r *RegisterIntenclrType) GetRxs() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldRxsMask) != 0
}

// SetRxs Receive Start Interrupt Disable
func (r *RegisterIntenclrType) SetRxs(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntenclrFieldRxsMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntenclrFieldRxsMask)
	}
}

const (
	RegisterIntenclrFieldCtsicShift = 4
	RegisterIntenclrFieldCtsicMask  = 0x10
)

// GetCtsic Clear To Send Input Change Interrupt Disable
func (r *RegisterIntenclrType) GetCtsic() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldCtsicMask) != 0
}

// SetCtsic Clear To Send Input Change Interrupt Disable
func (r *RegisterIntenclrType) SetCtsic(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntenclrFieldCtsicMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntenclrFieldCtsicMask)
	}
}

const (
	RegisterIntenclrFieldRxbrkShift = 5
	RegisterIntenclrFieldRxbrkMask  = 0x20
)

// GetRxbrk Break Received Interrupt Disable
func (r *RegisterIntenclrType) GetRxbrk() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldRxbrkMask) != 0
}

// SetRxbrk Break Received Interrupt Disable
func (r *RegisterIntenclrType) SetRxbrk(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntenclrFieldRxbrkMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntenclrFieldRxbrkMask)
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

// RegisterIntensetType USART_EXT Interrupt Enable Set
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
	RegisterIntensetFieldDreShift = 0
	RegisterIntensetFieldDreMask  = 0x1
)

// GetDre Data Register Empty Interrupt Enable
func (r *RegisterIntensetType) GetDre() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldDreMask) != 0
}

// SetDre Data Register Empty Interrupt Enable
func (r *RegisterIntensetType) SetDre(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntensetFieldDreMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntensetFieldDreMask)
	}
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
func (r *RegisterIntensetType) SetTxc(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntensetFieldTxcMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntensetFieldTxcMask)
	}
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
func (r *RegisterIntensetType) SetRxc(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntensetFieldRxcMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntensetFieldRxcMask)
	}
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
func (r *RegisterIntensetType) SetRxs(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntensetFieldRxsMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntensetFieldRxsMask)
	}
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
func (r *RegisterIntensetType) SetCtsic(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntensetFieldCtsicMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntensetFieldCtsicMask)
	}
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
func (r *RegisterIntensetType) SetRxbrk(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntensetFieldRxbrkMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntensetFieldRxbrkMask)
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

// RegisterIntflagType USART_EXT Interrupt Flag Status and Clear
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
	RegisterIntflagFieldDreShift = 0
	RegisterIntflagFieldDreMask  = 0x1
)

// GetDre Data Register Empty Interrupt
func (r *RegisterIntflagType) GetDre() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldDreMask) != 0
}

// SetDre Data Register Empty Interrupt
func (r *RegisterIntflagType) SetDre(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntflagFieldDreMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntflagFieldDreMask)
	}
}

const (
	RegisterIntflagFieldTxcShift = 1
	RegisterIntflagFieldTxcMask  = 0x2
)

// GetTxc Transmit Complete Interrupt
func (r *RegisterIntflagType) GetTxc() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldTxcMask) != 0
}

// SetTxc Transmit Complete Interrupt
func (r *RegisterIntflagType) SetTxc(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntflagFieldTxcMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntflagFieldTxcMask)
	}
}

const (
	RegisterIntflagFieldRxcShift = 2
	RegisterIntflagFieldRxcMask  = 0x4
)

// GetRxc Receive Complete Interrupt
func (r *RegisterIntflagType) GetRxc() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldRxcMask) != 0
}

// SetRxc Receive Complete Interrupt
func (r *RegisterIntflagType) SetRxc(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntflagFieldRxcMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntflagFieldRxcMask)
	}
}

const (
	RegisterIntflagFieldRxsShift = 3
	RegisterIntflagFieldRxsMask  = 0x8
)

// GetRxs Receive Start Interrupt
func (r *RegisterIntflagType) GetRxs() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldRxsMask) != 0
}

// SetRxs Receive Start Interrupt
func (r *RegisterIntflagType) SetRxs(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntflagFieldRxsMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntflagFieldRxsMask)
	}
}

const (
	RegisterIntflagFieldCtsicShift = 4
	RegisterIntflagFieldCtsicMask  = 0x10
)

// GetCtsic Clear To Send Input Change Interrupt
func (r *RegisterIntflagType) GetCtsic() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldCtsicMask) != 0
}

// SetCtsic Clear To Send Input Change Interrupt
func (r *RegisterIntflagType) SetCtsic(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntflagFieldCtsicMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntflagFieldCtsicMask)
	}
}

const (
	RegisterIntflagFieldRxbrkShift = 5
	RegisterIntflagFieldRxbrkMask  = 0x20
)

// GetRxbrk Break Received Interrupt
func (r *RegisterIntflagType) GetRxbrk() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldRxbrkMask) != 0
}

// SetRxbrk Break Received Interrupt
func (r *RegisterIntflagType) SetRxbrk(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntflagFieldRxbrkMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntflagFieldRxbrkMask)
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

// RegisterStatusType USART_EXT Status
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
	RegisterStatusFieldPerrShift = 0
	RegisterStatusFieldPerrMask  = 0x1
)

// GetPerr Parity Error
func (r *RegisterStatusType) GetPerr() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldPerrMask) != 0
}

// SetPerr Parity Error
func (r *RegisterStatusType) SetPerr(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterStatusFieldPerrMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterStatusFieldPerrMask)
	}
}

const (
	RegisterStatusFieldFerrShift = 1
	RegisterStatusFieldFerrMask  = 0x2
)

// GetFerr Frame Error
func (r *RegisterStatusType) GetFerr() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldFerrMask) != 0
}

// SetFerr Frame Error
func (r *RegisterStatusType) SetFerr(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterStatusFieldFerrMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterStatusFieldFerrMask)
	}
}

const (
	RegisterStatusFieldBufovfShift = 2
	RegisterStatusFieldBufovfMask  = 0x4
)

// GetBufovf Buffer Overflow
func (r *RegisterStatusType) GetBufovf() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldBufovfMask) != 0
}

// SetBufovf Buffer Overflow
func (r *RegisterStatusType) SetBufovf(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterStatusFieldBufovfMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterStatusFieldBufovfMask)
	}
}

const (
	RegisterStatusFieldCtsShift = 3
	RegisterStatusFieldCtsMask  = 0x8
)

// GetCts Clear To Send
func (r *RegisterStatusType) GetCts() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldCtsMask) != 0
}

// SetCts Clear To Send
func (r *RegisterStatusType) SetCts(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterStatusFieldCtsMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterStatusFieldCtsMask)
	}
}

const (
	RegisterStatusFieldIsfShift = 4
	RegisterStatusFieldIsfMask  = 0x10
)

// GetIsf Inconsistent Sync Field
func (r *RegisterStatusType) GetIsf() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldIsfMask) != 0
}

// SetIsf Inconsistent Sync Field
func (r *RegisterStatusType) SetIsf(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterStatusFieldIsfMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterStatusFieldIsfMask)
	}
}

const (
	RegisterStatusFieldCollShift = 5
	RegisterStatusFieldCollMask  = 0x20
)

// GetColl Collision Detected
func (r *RegisterStatusType) GetColl() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldCollMask) != 0
}

// SetColl Collision Detected
func (r *RegisterStatusType) SetColl(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterStatusFieldCollMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterStatusFieldCollMask)
	}
}

const (
	RegisterStatusFieldTxeShift = 6
	RegisterStatusFieldTxeMask  = 0x40
)

// GetTxe Transmitter Empty
func (r *RegisterStatusType) GetTxe() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldTxeMask) != 0
}

// SetTxe Transmitter Empty
func (r *RegisterStatusType) SetTxe(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterStatusFieldTxeMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterStatusFieldTxeMask)
	}
}

const (
	RegisterStatusFieldIterShift = 7
	RegisterStatusFieldIterMask  = 0x80
)

// GetIter Maximum Number of Repetitions Reached
func (r *RegisterStatusType) GetIter() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldIterMask) != 0
}

// SetIter Maximum Number of Repetitions Reached
func (r *RegisterStatusType) SetIter(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterStatusFieldIterMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterStatusFieldIterMask)
	}
}

// RegisterSyncbusyType USART_EXT Synchronization Busy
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
	RegisterSyncbusyFieldRxerrcntShift = 3
	RegisterSyncbusyFieldRxerrcntMask  = 0x8
)

// GetRxerrcnt RXERRCNT Synchronization Busy
func (r *RegisterSyncbusyType) GetRxerrcnt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldRxerrcntMask) != 0
}

const (
	RegisterSyncbusyFieldLengthShift = 4
	RegisterSyncbusyFieldLengthMask  = 0x10
)

// GetLength LENGTH Synchronization Busy
func (r *RegisterSyncbusyType) GetLength() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldLengthMask) != 0
}

// RegisterRxerrcntType USART_EXT Receive Error Count
type RegisterRxerrcntType uint8

func (r *RegisterRxerrcntType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterRxerrcntType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterRxerrcntType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterRxerrcntType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterRxerrcntType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

// RegisterLengthType USART_EXT Length
type RegisterLengthType uint16

func (r *RegisterLengthType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterLengthType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterLengthType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterLengthType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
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
func (r *RegisterLengthType) GetLen() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterLengthFieldLenMask) >> RegisterLengthFieldLenShift)
}

// SetLen Data Length
func (r *RegisterLengthType) SetLen(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterLengthFieldLenMask)|(uint16(value)<<RegisterLengthFieldLenShift))
}

const (
	RegisterLengthFieldLenenShift = 8
	RegisterLengthFieldLenenMask  = 0x300
)

// GetLenen Data Length Enable
func (r *RegisterLengthType) GetLenen() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterLengthFieldLenenMask) >> RegisterLengthFieldLenenShift)
}

// SetLenen Data Length Enable
func (r *RegisterLengthType) SetLenen(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterLengthFieldLenenMask)|(uint16(value)<<RegisterLengthFieldLenenShift))
}

// RegisterDataType USART_EXT Data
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

// RegisterDbgctrlType USART_EXT Debug Control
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
