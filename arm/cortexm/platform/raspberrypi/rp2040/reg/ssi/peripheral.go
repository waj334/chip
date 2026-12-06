//go:build arm && cortexm && cortexm0 && cortexm0plus && armv6m && thumb && rp2040

package ssi

import (
	"unsafe"
	"volatile"
)

var (
	Ssi = (*_ssi)(unsafe.Pointer(uintptr(0x18000000)))
)

type _ssi struct {
	Ctrlr0       RegisterCtrlr0Type
	Ctrlr1       RegisterCtrlr1Type
	Ssienr       RegisterSsienrType
	Mwcr         RegisterMwcrType
	Ser          RegisterSerType
	Baudr        RegisterBaudrType
	Txftlr       RegisterTxftlrType
	Rxftlr       RegisterRxftlrType
	Txflr        RegisterTxflrType
	Rxflr        RegisterRxflrType
	Sr           RegisterSrType
	Imr          RegisterImrType
	Isr          RegisterIsrType
	Risr         RegisterRisrType
	Txoicr       RegisterTxoicrType
	Rxoicr       RegisterRxoicrType
	Rxuicr       RegisterRxuicrType
	Msticr       RegisterMsticrType
	Icr          RegisterIcrType
	Dmacr        RegisterDmacrType
	Dmatdlr      RegisterDmatdlrType
	Dmardlr      RegisterDmardlrType
	Idr          RegisterIdrType
	Ssiversionid RegisterSsiversionidType
	Dr0          RegisterDr0Type
	_            [140]byte
	Rxsampledly  RegisterRxsampledlyType
	Spictrlr0    RegisterSpictrlr0Type
	Txddriveedge RegisterTxddriveedgeType
}

// RegisterCtrlr0Type Control register 0
type RegisterCtrlr0Type uint32

func (r *RegisterCtrlr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrlr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtrlr0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtrlr0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtrlr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtrlr0FieldDfsShift = 0
	RegisterCtrlr0FieldDfsMask  = 0xf
)

// GetDfs Data frame size
func (r *RegisterCtrlr0Type) GetDfs() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlr0FieldDfsMask) >> RegisterCtrlr0FieldDfsShift)
}

// SetDfs Data frame size
func (r *RegisterCtrlr0Type) SetDfs(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlr0FieldDfsMask)|(uint32(value)<<RegisterCtrlr0FieldDfsShift))
}

const (
	RegisterCtrlr0FieldFrfShift = 4
	RegisterCtrlr0FieldFrfMask  = 0x30
)

// GetFrf Frame format
func (r *RegisterCtrlr0Type) GetFrf() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlr0FieldFrfMask) >> RegisterCtrlr0FieldFrfShift)
}

// SetFrf Frame format
func (r *RegisterCtrlr0Type) SetFrf(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlr0FieldFrfMask)|(uint32(value)<<RegisterCtrlr0FieldFrfShift))
}

const (
	RegisterCtrlr0FieldScphShift = 6
	RegisterCtrlr0FieldScphMask  = 0x40
)

// GetScph Serial clock phase
func (r *RegisterCtrlr0Type) GetScph() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlr0FieldScphMask) != 0
}

// SetScph Serial clock phase
func (r *RegisterCtrlr0Type) SetScph(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlr0FieldScphMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlr0FieldScphMask)
	}
}

const (
	RegisterCtrlr0FieldScpolShift = 7
	RegisterCtrlr0FieldScpolMask  = 0x80
)

// GetScpol Serial clock polarity
func (r *RegisterCtrlr0Type) GetScpol() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlr0FieldScpolMask) != 0
}

// SetScpol Serial clock polarity
func (r *RegisterCtrlr0Type) SetScpol(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlr0FieldScpolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlr0FieldScpolMask)
	}
}

type RegisterCtrlr0FieldTmodEnumType uint8

const (
	// RegisterCtrlr0FieldTmodEnumTx_and_rx Both transmit and receive
	RegisterCtrlr0FieldTmodEnumTx_and_rx RegisterCtrlr0FieldTmodEnumType = 0x0

	// RegisterCtrlr0FieldTmodEnumTx_only Transmit only (not for FRF == 0, standard SPI mode)
	RegisterCtrlr0FieldTmodEnumTx_only RegisterCtrlr0FieldTmodEnumType = 0x1

	// RegisterCtrlr0FieldTmodEnumRx_only Receive only (not for FRF == 0, standard SPI mode)
	RegisterCtrlr0FieldTmodEnumRx_only RegisterCtrlr0FieldTmodEnumType = 0x2

	// RegisterCtrlr0FieldTmodEnumEeprom_read EEPROM read mode (TX then RX; RX starts after control data TX'd)
	RegisterCtrlr0FieldTmodEnumEeprom_read RegisterCtrlr0FieldTmodEnumType = 0x3

	RegisterCtrlr0FieldTmodShift = 8
	RegisterCtrlr0FieldTmodMask  = 0x300
)

// GetTmod Transfer mode
func (r *RegisterCtrlr0Type) GetTmod() RegisterCtrlr0FieldTmodEnumType {
	return RegisterCtrlr0FieldTmodEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlr0FieldTmodMask) >> RegisterCtrlr0FieldTmodShift)
}

// SetTmod Transfer mode
func (r *RegisterCtrlr0Type) SetTmod(value RegisterCtrlr0FieldTmodEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlr0FieldTmodMask)|(uint32(value)<<RegisterCtrlr0FieldTmodShift))
}

const (
	RegisterCtrlr0FieldSlvoeShift = 10
	RegisterCtrlr0FieldSlvoeMask  = 0x400
)

// GetSlvoe Slave output enable
func (r *RegisterCtrlr0Type) GetSlvoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlr0FieldSlvoeMask) != 0
}

// SetSlvoe Slave output enable
func (r *RegisterCtrlr0Type) SetSlvoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlr0FieldSlvoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlr0FieldSlvoeMask)
	}
}

const (
	RegisterCtrlr0FieldSrlShift = 11
	RegisterCtrlr0FieldSrlMask  = 0x800
)

// GetSrl Shift register loop (test mode)
func (r *RegisterCtrlr0Type) GetSrl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlr0FieldSrlMask) != 0
}

// SetSrl Shift register loop (test mode)
func (r *RegisterCtrlr0Type) SetSrl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlr0FieldSrlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlr0FieldSrlMask)
	}
}

const (
	RegisterCtrlr0FieldCfsShift = 12
	RegisterCtrlr0FieldCfsMask  = 0xf000
)

// GetCfs Control frame size Value of n -> n+1 clocks per frame.
func (r *RegisterCtrlr0Type) GetCfs() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlr0FieldCfsMask) >> RegisterCtrlr0FieldCfsShift)
}

// SetCfs Control frame size Value of n -> n+1 clocks per frame.
func (r *RegisterCtrlr0Type) SetCfs(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlr0FieldCfsMask)|(uint32(value)<<RegisterCtrlr0FieldCfsShift))
}

const (
	RegisterCtrlr0FieldDfs32Shift = 16
	RegisterCtrlr0FieldDfs32Mask  = 0x1f0000
)

// GetDfs32 Data frame size in 32b transfer mode Value of n -> n+1 clocks per frame.
func (r *RegisterCtrlr0Type) GetDfs32() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlr0FieldDfs32Mask) >> RegisterCtrlr0FieldDfs32Shift)
}

// SetDfs32 Data frame size in 32b transfer mode Value of n -> n+1 clocks per frame.
func (r *RegisterCtrlr0Type) SetDfs32(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlr0FieldDfs32Mask)|(uint32(value)<<RegisterCtrlr0FieldDfs32Shift))
}

type RegisterCtrlr0FieldSpi_frfEnumType uint8

const (
	// RegisterCtrlr0FieldSpifrfEnumStd Standard 1-bit SPI frame format; 1 bit per SCK, full-duplex
	RegisterCtrlr0FieldSpifrfEnumStd RegisterCtrlr0FieldSpi_frfEnumType = 0x0

	// RegisterCtrlr0FieldSpifrfEnumDual Dual-SPI frame format; two bits per SCK, half-duplex
	RegisterCtrlr0FieldSpifrfEnumDual RegisterCtrlr0FieldSpi_frfEnumType = 0x1

	// RegisterCtrlr0FieldSpifrfEnumQuad Quad-SPI frame format; four bits per SCK, half-duplex
	RegisterCtrlr0FieldSpifrfEnumQuad RegisterCtrlr0FieldSpi_frfEnumType = 0x2

	RegisterCtrlr0FieldSpifrfShift = 21
	RegisterCtrlr0FieldSpifrfMask  = 0x600000
)

// GetSpifrf SPI frame format
func (r *RegisterCtrlr0Type) GetSpifrf() RegisterCtrlr0FieldSpi_frfEnumType {
	return RegisterCtrlr0FieldSpi_frfEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlr0FieldSpifrfMask) >> RegisterCtrlr0FieldSpifrfShift)
}

// SetSpifrf SPI frame format
func (r *RegisterCtrlr0Type) SetSpifrf(value RegisterCtrlr0FieldSpi_frfEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlr0FieldSpifrfMask)|(uint32(value)<<RegisterCtrlr0FieldSpifrfShift))
}

const (
	RegisterCtrlr0FieldSsteShift = 24
	RegisterCtrlr0FieldSsteMask  = 0x1000000
)

// GetSste Slave select toggle enable
func (r *RegisterCtrlr0Type) GetSste() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlr0FieldSsteMask) != 0
}

// SetSste Slave select toggle enable
func (r *RegisterCtrlr0Type) SetSste(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlr0FieldSsteMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlr0FieldSsteMask)
	}
}

// RegisterCtrlr1Type Master Control register 1
type RegisterCtrlr1Type uint32

func (r *RegisterCtrlr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrlr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtrlr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtrlr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtrlr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtrlr1FieldNdfShift = 0
	RegisterCtrlr1FieldNdfMask  = 0xffff
)

// GetNdf Number of data frames
func (r *RegisterCtrlr1Type) GetNdf() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlr1FieldNdfMask) >> RegisterCtrlr1FieldNdfShift)
}

// SetNdf Number of data frames
func (r *RegisterCtrlr1Type) SetNdf(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlr1FieldNdfMask)|(uint32(value)<<RegisterCtrlr1FieldNdfShift))
}

// RegisterSsienrType SSI Enable
type RegisterSsienrType uint32

func (r *RegisterSsienrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSsienrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSsienrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSsienrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSsienrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSsienrFieldSsienShift = 0
	RegisterSsienrFieldSsienMask  = 0x1
)

// GetSsien SSI enable
func (r *RegisterSsienrType) GetSsien() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSsienrFieldSsienMask) != 0
}

// SetSsien SSI enable
func (r *RegisterSsienrType) SetSsien(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSsienrFieldSsienMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSsienrFieldSsienMask)
	}
}

// RegisterMwcrType Microwire Control
type RegisterMwcrType uint32

func (r *RegisterMwcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMwcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMwcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMwcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMwcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMwcrFieldMwmodShift = 0
	RegisterMwcrFieldMwmodMask  = 0x1
)

// GetMwmod Microwire transfer mode
func (r *RegisterMwcrType) GetMwmod() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMwcrFieldMwmodMask) != 0
}

// SetMwmod Microwire transfer mode
func (r *RegisterMwcrType) SetMwmod(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMwcrFieldMwmodMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMwcrFieldMwmodMask)
	}
}

const (
	RegisterMwcrFieldMddShift = 1
	RegisterMwcrFieldMddMask  = 0x2
)

// GetMdd Microwire control
func (r *RegisterMwcrType) GetMdd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMwcrFieldMddMask) != 0
}

// SetMdd Microwire control
func (r *RegisterMwcrType) SetMdd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMwcrFieldMddMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMwcrFieldMddMask)
	}
}

const (
	RegisterMwcrFieldMhsShift = 2
	RegisterMwcrFieldMhsMask  = 0x4
)

// GetMhs Microwire handshaking
func (r *RegisterMwcrType) GetMhs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMwcrFieldMhsMask) != 0
}

// SetMhs Microwire handshaking
func (r *RegisterMwcrType) SetMhs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMwcrFieldMhsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMwcrFieldMhsMask)
	}
}

// RegisterSerType Slave enable
type RegisterSerType uint32

func (r *RegisterSerType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSerType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSerType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSerType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSerType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSerFieldSerShift = 0
	RegisterSerFieldSerMask  = 0x1
)

// GetSer For each bit: 0 -> slave not selected 1 -> slave selected
func (r *RegisterSerType) GetSer() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSerFieldSerMask) != 0
}

// SetSer For each bit: 0 -> slave not selected 1 -> slave selected
func (r *RegisterSerType) SetSer(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSerFieldSerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSerFieldSerMask)
	}
}

// RegisterBaudrType Baud rate
type RegisterBaudrType uint32

func (r *RegisterBaudrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBaudrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBaudrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBaudrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBaudrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBaudrFieldSckdvShift = 0
	RegisterBaudrFieldSckdvMask  = 0xffff
)

// GetSckdv SSI clock divider
func (r *RegisterBaudrType) GetSckdv() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBaudrFieldSckdvMask) >> RegisterBaudrFieldSckdvShift)
}

// SetSckdv SSI clock divider
func (r *RegisterBaudrType) SetSckdv(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBaudrFieldSckdvMask)|(uint32(value)<<RegisterBaudrFieldSckdvShift))
}

// RegisterTxftlrType TX FIFO threshold level
type RegisterTxftlrType uint32

func (r *RegisterTxftlrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTxftlrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTxftlrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTxftlrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTxftlrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTxftlrFieldTftShift = 0
	RegisterTxftlrFieldTftMask  = 0xff
)

// GetTft Transmit FIFO threshold
func (r *RegisterTxftlrType) GetTft() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxftlrFieldTftMask) >> RegisterTxftlrFieldTftShift)
}

// SetTft Transmit FIFO threshold
func (r *RegisterTxftlrType) SetTft(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxftlrFieldTftMask)|(uint32(value)<<RegisterTxftlrFieldTftShift))
}

// RegisterRxftlrType RX FIFO threshold level
type RegisterRxftlrType uint32

func (r *RegisterRxftlrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxftlrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxftlrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxftlrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxftlrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxftlrFieldRftShift = 0
	RegisterRxftlrFieldRftMask  = 0xff
)

// GetRft Receive FIFO threshold
func (r *RegisterRxftlrType) GetRft() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxftlrFieldRftMask) >> RegisterRxftlrFieldRftShift)
}

// SetRft Receive FIFO threshold
func (r *RegisterRxftlrType) SetRft(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxftlrFieldRftMask)|(uint32(value)<<RegisterRxftlrFieldRftShift))
}

// RegisterTxflrType TX FIFO level
type RegisterTxflrType uint32

func (r *RegisterTxflrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTxflrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTxflrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTxflrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTxflrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTxflrFieldTftflShift = 0
	RegisterTxflrFieldTftflMask  = 0xff
)

// GetTftfl Transmit FIFO level
func (r *RegisterTxflrType) GetTftfl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxflrFieldTftflMask) >> RegisterTxflrFieldTftflShift)
}

// RegisterRxflrType RX FIFO level
type RegisterRxflrType uint32

func (r *RegisterRxflrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxflrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxflrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxflrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxflrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxflrFieldRxtflShift = 0
	RegisterRxflrFieldRxtflMask  = 0xff
)

// GetRxtfl Receive FIFO level
func (r *RegisterRxflrType) GetRxtfl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxflrFieldRxtflMask) >> RegisterRxflrFieldRxtflShift)
}

// RegisterSrType Status register
type RegisterSrType uint32

func (r *RegisterSrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSrFieldBusyShift = 0
	RegisterSrFieldBusyMask  = 0x1
)

// GetBusy SSI busy flag
func (r *RegisterSrType) GetBusy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldBusyMask) != 0
}

const (
	RegisterSrFieldTfnfShift = 1
	RegisterSrFieldTfnfMask  = 0x2
)

// GetTfnf Transmit FIFO not full
func (r *RegisterSrType) GetTfnf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldTfnfMask) != 0
}

const (
	RegisterSrFieldTfeShift = 2
	RegisterSrFieldTfeMask  = 0x4
)

// GetTfe Transmit FIFO empty
func (r *RegisterSrType) GetTfe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldTfeMask) != 0
}

const (
	RegisterSrFieldRfneShift = 3
	RegisterSrFieldRfneMask  = 0x8
)

// GetRfne Receive FIFO not empty
func (r *RegisterSrType) GetRfne() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldRfneMask) != 0
}

const (
	RegisterSrFieldRffShift = 4
	RegisterSrFieldRffMask  = 0x10
)

// GetRff Receive FIFO full
func (r *RegisterSrType) GetRff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldRffMask) != 0
}

const (
	RegisterSrFieldTxeShift = 5
	RegisterSrFieldTxeMask  = 0x20
)

// GetTxe Transmission error
func (r *RegisterSrType) GetTxe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldTxeMask) != 0
}

const (
	RegisterSrFieldDcolShift = 6
	RegisterSrFieldDcolMask  = 0x40
)

// GetDcol Data collision error
func (r *RegisterSrType) GetDcol() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldDcolMask) != 0
}

// RegisterImrType Interrupt mask
type RegisterImrType uint32

func (r *RegisterImrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterImrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterImrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterImrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterImrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterImrFieldTxeimShift = 0
	RegisterImrFieldTxeimMask  = 0x1
)

// GetTxeim Transmit FIFO empty interrupt mask
func (r *RegisterImrType) GetTxeim() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterImrFieldTxeimMask) != 0
}

// SetTxeim Transmit FIFO empty interrupt mask
func (r *RegisterImrType) SetTxeim(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterImrFieldTxeimMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterImrFieldTxeimMask)
	}
}

const (
	RegisterImrFieldTxoimShift = 1
	RegisterImrFieldTxoimMask  = 0x2
)

// GetTxoim Transmit FIFO overflow interrupt mask
func (r *RegisterImrType) GetTxoim() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterImrFieldTxoimMask) != 0
}

// SetTxoim Transmit FIFO overflow interrupt mask
func (r *RegisterImrType) SetTxoim(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterImrFieldTxoimMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterImrFieldTxoimMask)
	}
}

const (
	RegisterImrFieldRxuimShift = 2
	RegisterImrFieldRxuimMask  = 0x4
)

// GetRxuim Receive FIFO underflow interrupt mask
func (r *RegisterImrType) GetRxuim() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterImrFieldRxuimMask) != 0
}

// SetRxuim Receive FIFO underflow interrupt mask
func (r *RegisterImrType) SetRxuim(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterImrFieldRxuimMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterImrFieldRxuimMask)
	}
}

const (
	RegisterImrFieldRxoimShift = 3
	RegisterImrFieldRxoimMask  = 0x8
)

// GetRxoim Receive FIFO overflow interrupt mask
func (r *RegisterImrType) GetRxoim() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterImrFieldRxoimMask) != 0
}

// SetRxoim Receive FIFO overflow interrupt mask
func (r *RegisterImrType) SetRxoim(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterImrFieldRxoimMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterImrFieldRxoimMask)
	}
}

const (
	RegisterImrFieldRxfimShift = 4
	RegisterImrFieldRxfimMask  = 0x10
)

// GetRxfim Receive FIFO full interrupt mask
func (r *RegisterImrType) GetRxfim() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterImrFieldRxfimMask) != 0
}

// SetRxfim Receive FIFO full interrupt mask
func (r *RegisterImrType) SetRxfim(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterImrFieldRxfimMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterImrFieldRxfimMask)
	}
}

const (
	RegisterImrFieldMstimShift = 5
	RegisterImrFieldMstimMask  = 0x20
)

// GetMstim Multi-master contention interrupt mask
func (r *RegisterImrType) GetMstim() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterImrFieldMstimMask) != 0
}

// SetMstim Multi-master contention interrupt mask
func (r *RegisterImrType) SetMstim(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterImrFieldMstimMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterImrFieldMstimMask)
	}
}

// RegisterIsrType Interrupt status
type RegisterIsrType uint32

func (r *RegisterIsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIsrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIsrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIsrFieldTxeisShift = 0
	RegisterIsrFieldTxeisMask  = 0x1
)

// GetTxeis Transmit FIFO empty interrupt status
func (r *RegisterIsrType) GetTxeis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIsrFieldTxeisMask) != 0
}

const (
	RegisterIsrFieldTxoisShift = 1
	RegisterIsrFieldTxoisMask  = 0x2
)

// GetTxois Transmit FIFO overflow interrupt status
func (r *RegisterIsrType) GetTxois() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIsrFieldTxoisMask) != 0
}

const (
	RegisterIsrFieldRxuisShift = 2
	RegisterIsrFieldRxuisMask  = 0x4
)

// GetRxuis Receive FIFO underflow interrupt status
func (r *RegisterIsrType) GetRxuis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIsrFieldRxuisMask) != 0
}

const (
	RegisterIsrFieldRxoisShift = 3
	RegisterIsrFieldRxoisMask  = 0x8
)

// GetRxois Receive FIFO overflow interrupt status
func (r *RegisterIsrType) GetRxois() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIsrFieldRxoisMask) != 0
}

const (
	RegisterIsrFieldRxfisShift = 4
	RegisterIsrFieldRxfisMask  = 0x10
)

// GetRxfis Receive FIFO full interrupt status
func (r *RegisterIsrType) GetRxfis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIsrFieldRxfisMask) != 0
}

const (
	RegisterIsrFieldMstisShift = 5
	RegisterIsrFieldMstisMask  = 0x20
)

// GetMstis Multi-master contention interrupt status
func (r *RegisterIsrType) GetMstis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIsrFieldMstisMask) != 0
}

// RegisterRisrType Raw interrupt status
type RegisterRisrType uint32

func (r *RegisterRisrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRisrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRisrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRisrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRisrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRisrFieldTxeirShift = 0
	RegisterRisrFieldTxeirMask  = 0x1
)

// GetTxeir Transmit FIFO empty raw interrupt status
func (r *RegisterRisrType) GetTxeir() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRisrFieldTxeirMask) != 0
}

const (
	RegisterRisrFieldTxoirShift = 1
	RegisterRisrFieldTxoirMask  = 0x2
)

// GetTxoir Transmit FIFO overflow raw interrupt status
func (r *RegisterRisrType) GetTxoir() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRisrFieldTxoirMask) != 0
}

const (
	RegisterRisrFieldRxuirShift = 2
	RegisterRisrFieldRxuirMask  = 0x4
)

// GetRxuir Receive FIFO underflow raw interrupt status
func (r *RegisterRisrType) GetRxuir() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRisrFieldRxuirMask) != 0
}

const (
	RegisterRisrFieldRxoirShift = 3
	RegisterRisrFieldRxoirMask  = 0x8
)

// GetRxoir Receive FIFO overflow raw interrupt status
func (r *RegisterRisrType) GetRxoir() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRisrFieldRxoirMask) != 0
}

const (
	RegisterRisrFieldRxfirShift = 4
	RegisterRisrFieldRxfirMask  = 0x10
)

// GetRxfir Receive FIFO full raw interrupt status
func (r *RegisterRisrType) GetRxfir() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRisrFieldRxfirMask) != 0
}

const (
	RegisterRisrFieldMstirShift = 5
	RegisterRisrFieldMstirMask  = 0x20
)

// GetMstir Multi-master contention raw interrupt status
func (r *RegisterRisrType) GetMstir() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRisrFieldMstirMask) != 0
}

// RegisterTxoicrType TX FIFO overflow interrupt clear
type RegisterTxoicrType uint32

func (r *RegisterTxoicrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTxoicrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTxoicrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTxoicrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTxoicrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTxoicrFieldTxoicrShift = 0
	RegisterTxoicrFieldTxoicrMask  = 0x1
)

// GetTxoicr Clear-on-read transmit FIFO overflow interrupt
func (r *RegisterTxoicrType) GetTxoicr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxoicrFieldTxoicrMask) != 0
}

// RegisterRxoicrType RX FIFO overflow interrupt clear
type RegisterRxoicrType uint32

func (r *RegisterRxoicrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxoicrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxoicrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxoicrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxoicrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxoicrFieldRxoicrShift = 0
	RegisterRxoicrFieldRxoicrMask  = 0x1
)

// GetRxoicr Clear-on-read receive FIFO overflow interrupt
func (r *RegisterRxoicrType) GetRxoicr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxoicrFieldRxoicrMask) != 0
}

// RegisterRxuicrType RX FIFO underflow interrupt clear
type RegisterRxuicrType uint32

func (r *RegisterRxuicrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxuicrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxuicrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxuicrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxuicrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxuicrFieldRxuicrShift = 0
	RegisterRxuicrFieldRxuicrMask  = 0x1
)

// GetRxuicr Clear-on-read receive FIFO underflow interrupt
func (r *RegisterRxuicrType) GetRxuicr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxuicrFieldRxuicrMask) != 0
}

// RegisterMsticrType Multi-master interrupt clear
type RegisterMsticrType uint32

func (r *RegisterMsticrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMsticrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMsticrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMsticrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMsticrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMsticrFieldMsticrShift = 0
	RegisterMsticrFieldMsticrMask  = 0x1
)

// GetMsticr Clear-on-read multi-master contention interrupt
func (r *RegisterMsticrType) GetMsticr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMsticrFieldMsticrMask) != 0
}

// RegisterIcrType Interrupt clear
type RegisterIcrType uint32

func (r *RegisterIcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcrFieldIcrShift = 0
	RegisterIcrFieldIcrMask  = 0x1
)

// GetIcr Clear-on-read all active interrupts
func (r *RegisterIcrType) GetIcr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcrFieldIcrMask) != 0
}

// RegisterDmacrType DMA control
type RegisterDmacrType uint32

func (r *RegisterDmacrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmacrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmacrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmacrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmacrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmacrFieldRdmaeShift = 0
	RegisterDmacrFieldRdmaeMask  = 0x1
)

// GetRdmae Receive DMA enable
func (r *RegisterDmacrType) GetRdmae() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmacrFieldRdmaeMask) != 0
}

// SetRdmae Receive DMA enable
func (r *RegisterDmacrType) SetRdmae(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmacrFieldRdmaeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmacrFieldRdmaeMask)
	}
}

const (
	RegisterDmacrFieldTdmaeShift = 1
	RegisterDmacrFieldTdmaeMask  = 0x2
)

// GetTdmae Transmit DMA enable
func (r *RegisterDmacrType) GetTdmae() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmacrFieldTdmaeMask) != 0
}

// SetTdmae Transmit DMA enable
func (r *RegisterDmacrType) SetTdmae(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmacrFieldTdmaeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmacrFieldTdmaeMask)
	}
}

// RegisterDmatdlrType DMA TX data level
type RegisterDmatdlrType uint32

func (r *RegisterDmatdlrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmatdlrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmatdlrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmatdlrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmatdlrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmatdlrFieldDmatdlShift = 0
	RegisterDmatdlrFieldDmatdlMask  = 0xff
)

// GetDmatdl Transmit data watermark level
func (r *RegisterDmatdlrType) GetDmatdl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmatdlrFieldDmatdlMask) >> RegisterDmatdlrFieldDmatdlShift)
}

// SetDmatdl Transmit data watermark level
func (r *RegisterDmatdlrType) SetDmatdl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmatdlrFieldDmatdlMask)|(uint32(value)<<RegisterDmatdlrFieldDmatdlShift))
}

// RegisterDmardlrType DMA RX data level
type RegisterDmardlrType uint32

func (r *RegisterDmardlrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmardlrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmardlrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmardlrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmardlrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmardlrFieldDmardlShift = 0
	RegisterDmardlrFieldDmardlMask  = 0xff
)

// GetDmardl Receive data watermark level (DMARDLR+1)
func (r *RegisterDmardlrType) GetDmardl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmardlrFieldDmardlMask) >> RegisterDmardlrFieldDmardlShift)
}

// SetDmardl Receive data watermark level (DMARDLR+1)
func (r *RegisterDmardlrType) SetDmardl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmardlrFieldDmardlMask)|(uint32(value)<<RegisterDmardlrFieldDmardlShift))
}

// RegisterIdrType Identification register
type RegisterIdrType uint32

func (r *RegisterIdrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIdrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIdrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIdrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIdrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIdrFieldIdcodeShift = 0
	RegisterIdrFieldIdcodeMask  = 0xffffffff
)

// GetIdcode Peripheral dentification code
func (r *RegisterIdrType) GetIdcode() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIdrFieldIdcodeMask) >> RegisterIdrFieldIdcodeShift)
}

// RegisterSsiversionidType Version ID
type RegisterSsiversionidType uint32

func (r *RegisterSsiversionidType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSsiversionidType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSsiversionidType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSsiversionidType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSsiversionidType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSsiversionidFieldSsicompversionShift = 0
	RegisterSsiversionidFieldSsicompversionMask  = 0xffffffff
)

// GetSsicompversion SNPS component version (format X.YY)
func (r *RegisterSsiversionidType) GetSsicompversion() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSsiversionidFieldSsicompversionMask) >> RegisterSsiversionidFieldSsicompversionShift)
}

// RegisterDr0Type Data Register 0 (of 36)
type RegisterDr0Type uint32

func (r *RegisterDr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDr0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDr0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDr0FieldDrShift = 0
	RegisterDr0FieldDrMask  = 0xffffffff
)

// GetDr First data register of 36
func (r *RegisterDr0Type) GetDr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDr0FieldDrMask) >> RegisterDr0FieldDrShift)
}

// SetDr First data register of 36
func (r *RegisterDr0Type) SetDr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDr0FieldDrMask)|(uint32(value)<<RegisterDr0FieldDrShift))
}

// RegisterRxsampledlyType RX sample delay
type RegisterRxsampledlyType uint32

func (r *RegisterRxsampledlyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxsampledlyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxsampledlyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxsampledlyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxsampledlyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxsampledlyFieldRsdShift = 0
	RegisterRxsampledlyFieldRsdMask  = 0xff
)

// GetRsd RXD sample delay (in SCLK cycles)
func (r *RegisterRxsampledlyType) GetRsd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxsampledlyFieldRsdMask) >> RegisterRxsampledlyFieldRsdShift)
}

// SetRsd RXD sample delay (in SCLK cycles)
func (r *RegisterRxsampledlyType) SetRsd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxsampledlyFieldRsdMask)|(uint32(value)<<RegisterRxsampledlyFieldRsdShift))
}

// RegisterSpictrlr0Type SPI control
type RegisterSpictrlr0Type uint32

func (r *RegisterSpictrlr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpictrlr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpictrlr0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpictrlr0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpictrlr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSpictrlr0FieldTrans_typeEnumType uint8

const (
	// RegisterSpictrlr0FieldTranstypeEnum1c1a Command and address both in standard SPI frame format
	RegisterSpictrlr0FieldTranstypeEnum1c1a RegisterSpictrlr0FieldTrans_typeEnumType = 0x0

	// RegisterSpictrlr0FieldTranstypeEnum1c2a Command in standard SPI format, address in format specified by FRF
	RegisterSpictrlr0FieldTranstypeEnum1c2a RegisterSpictrlr0FieldTrans_typeEnumType = 0x1

	// RegisterSpictrlr0FieldTranstypeEnum2c2a Command and address both in format specified by FRF (e.g. Dual-SPI)
	RegisterSpictrlr0FieldTranstypeEnum2c2a RegisterSpictrlr0FieldTrans_typeEnumType = 0x2

	RegisterSpictrlr0FieldTranstypeShift = 0
	RegisterSpictrlr0FieldTranstypeMask  = 0x3
)

// GetTranstype Address and instruction transfer format
func (r *RegisterSpictrlr0Type) GetTranstype() RegisterSpictrlr0FieldTrans_typeEnumType {
	return RegisterSpictrlr0FieldTrans_typeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSpictrlr0FieldTranstypeMask) >> RegisterSpictrlr0FieldTranstypeShift)
}

// SetTranstype Address and instruction transfer format
func (r *RegisterSpictrlr0Type) SetTranstype(value RegisterSpictrlr0FieldTrans_typeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpictrlr0FieldTranstypeMask)|(uint32(value)<<RegisterSpictrlr0FieldTranstypeShift))
}

const (
	RegisterSpictrlr0FieldAddrlShift = 2
	RegisterSpictrlr0FieldAddrlMask  = 0x3c
)

// GetAddrl Address length (0b-60b in 4b increments)
func (r *RegisterSpictrlr0Type) GetAddrl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSpictrlr0FieldAddrlMask) >> RegisterSpictrlr0FieldAddrlShift)
}

// SetAddrl Address length (0b-60b in 4b increments)
func (r *RegisterSpictrlr0Type) SetAddrl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpictrlr0FieldAddrlMask)|(uint32(value)<<RegisterSpictrlr0FieldAddrlShift))
}

type RegisterSpictrlr0FieldInst_lEnumType uint8

const (
	// RegisterSpictrlr0FieldInstlEnumNone No instruction
	RegisterSpictrlr0FieldInstlEnumNone RegisterSpictrlr0FieldInst_lEnumType = 0x0

	// RegisterSpictrlr0FieldInstlEnum4b 4-bit instruction
	RegisterSpictrlr0FieldInstlEnum4b RegisterSpictrlr0FieldInst_lEnumType = 0x1

	// RegisterSpictrlr0FieldInstlEnum8b 8-bit instruction
	RegisterSpictrlr0FieldInstlEnum8b RegisterSpictrlr0FieldInst_lEnumType = 0x2

	// RegisterSpictrlr0FieldInstlEnum16b 16-bit instruction
	RegisterSpictrlr0FieldInstlEnum16b RegisterSpictrlr0FieldInst_lEnumType = 0x3

	RegisterSpictrlr0FieldInstlShift = 8
	RegisterSpictrlr0FieldInstlMask  = 0x300
)

// GetInstl Instruction length (0/4/8/16b)
func (r *RegisterSpictrlr0Type) GetInstl() RegisterSpictrlr0FieldInst_lEnumType {
	return RegisterSpictrlr0FieldInst_lEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSpictrlr0FieldInstlMask) >> RegisterSpictrlr0FieldInstlShift)
}

// SetInstl Instruction length (0/4/8/16b)
func (r *RegisterSpictrlr0Type) SetInstl(value RegisterSpictrlr0FieldInst_lEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpictrlr0FieldInstlMask)|(uint32(value)<<RegisterSpictrlr0FieldInstlShift))
}

const (
	RegisterSpictrlr0FieldWaitcyclesShift = 11
	RegisterSpictrlr0FieldWaitcyclesMask  = 0xf800
)

// GetWaitcycles Wait cycles between control frame transmit and data reception (in SCLK cycles)
func (r *RegisterSpictrlr0Type) GetWaitcycles() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSpictrlr0FieldWaitcyclesMask) >> RegisterSpictrlr0FieldWaitcyclesShift)
}

// SetWaitcycles Wait cycles between control frame transmit and data reception (in SCLK cycles)
func (r *RegisterSpictrlr0Type) SetWaitcycles(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpictrlr0FieldWaitcyclesMask)|(uint32(value)<<RegisterSpictrlr0FieldWaitcyclesShift))
}

const (
	RegisterSpictrlr0FieldSpiddrenShift = 16
	RegisterSpictrlr0FieldSpiddrenMask  = 0x10000
)

// GetSpiddren SPI DDR transfer enable
func (r *RegisterSpictrlr0Type) GetSpiddren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpictrlr0FieldSpiddrenMask) != 0
}

// SetSpiddren SPI DDR transfer enable
func (r *RegisterSpictrlr0Type) SetSpiddren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSpictrlr0FieldSpiddrenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSpictrlr0FieldSpiddrenMask)
	}
}

const (
	RegisterSpictrlr0FieldInstddrenShift = 17
	RegisterSpictrlr0FieldInstddrenMask  = 0x20000
)

// GetInstddren Instruction DDR transfer enable
func (r *RegisterSpictrlr0Type) GetInstddren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpictrlr0FieldInstddrenMask) != 0
}

// SetInstddren Instruction DDR transfer enable
func (r *RegisterSpictrlr0Type) SetInstddren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSpictrlr0FieldInstddrenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSpictrlr0FieldInstddrenMask)
	}
}

const (
	RegisterSpictrlr0FieldSpirxdsenShift = 18
	RegisterSpictrlr0FieldSpirxdsenMask  = 0x40000
)

// GetSpirxdsen Read data strobe enable
func (r *RegisterSpictrlr0Type) GetSpirxdsen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpictrlr0FieldSpirxdsenMask) != 0
}

// SetSpirxdsen Read data strobe enable
func (r *RegisterSpictrlr0Type) SetSpirxdsen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSpictrlr0FieldSpirxdsenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSpictrlr0FieldSpirxdsenMask)
	}
}

const (
	RegisterSpictrlr0FieldXipcmdShift = 24
	RegisterSpictrlr0FieldXipcmdMask  = 0xff000000
)

// GetXipcmd SPI Command to send in XIP mode (INST_L = 8-bit) or to append to Address (INST_L = 0-bit)
func (r *RegisterSpictrlr0Type) GetXipcmd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSpictrlr0FieldXipcmdMask) >> RegisterSpictrlr0FieldXipcmdShift)
}

// SetXipcmd SPI Command to send in XIP mode (INST_L = 8-bit) or to append to Address (INST_L = 0-bit)
func (r *RegisterSpictrlr0Type) SetXipcmd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpictrlr0FieldXipcmdMask)|(uint32(value)<<RegisterSpictrlr0FieldXipcmdShift))
}

// RegisterTxddriveedgeType TX drive edge
type RegisterTxddriveedgeType uint32

func (r *RegisterTxddriveedgeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTxddriveedgeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTxddriveedgeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTxddriveedgeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTxddriveedgeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTxddriveedgeFieldTdeShift = 0
	RegisterTxddriveedgeFieldTdeMask  = 0xff
)

// GetTde TXD drive edge
func (r *RegisterTxddriveedgeType) GetTde() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxddriveedgeFieldTdeMask) >> RegisterTxddriveedgeFieldTdeShift)
}

// SetTde TXD drive edge
func (r *RegisterTxddriveedgeType) SetTde(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxddriveedgeFieldTdeMask)|(uint32(value)<<RegisterTxddriveedgeFieldTdeShift))
}
