//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && nrf52840

package spi0

import (
	"unsafe"
	"volatile"
)

var (
	Spi0 = (*_spi0)(unsafe.Pointer(uintptr(0x40003000)))
	Spi1 = (*_spi0)(unsafe.Pointer(uintptr(0x40004000)))
	Spi2 = (*_spi0)(unsafe.Pointer(uintptr(0x40023000)))

	Instances = [3]*_spi0{
		Spi0,
		Spi1,
		Spi2,
	}
)

type _spi0 struct {
	_           [264]byte
	Eventsready RegisterEventsreadyType
	_           [504]byte
	Intenset    RegisterIntensetType
	Intenclr    RegisterIntenclrType
	_           [500]byte
	Enable      RegisterEnableType
	_           [4]byte
	Psel        _subPsel
	_           [4]byte
	Rxd         RegisterRxdType
	Txd         RegisterTxdType
	_           [4]byte
	Frequency   RegisterFrequencyType
	_           [44]byte
	Config      RegisterConfigType
}

type _subPsel struct {
	Sck  RegisterSckType
	Mosi RegisterMosiType
	Miso RegisterMisoType
}

// RegisterEventsreadyType TXD byte sent and RXD byte received
type RegisterEventsreadyType uint32

func (r *RegisterEventsreadyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsreadyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsreadyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsreadyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsreadyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsreadyFieldEvents_readyEnumType bool

const (
	// RegisterEventsreadyFieldEventsreadyEnumNotgenerated Event not generated
	RegisterEventsreadyFieldEventsreadyEnumNotgenerated RegisterEventsreadyFieldEvents_readyEnumType = false

	// RegisterEventsreadyFieldEventsreadyEnumGenerated Event generated
	RegisterEventsreadyFieldEventsreadyEnumGenerated RegisterEventsreadyFieldEvents_readyEnumType = true

	RegisterEventsreadyFieldEventsreadyShift = 0
	RegisterEventsreadyFieldEventsreadyMask  = 0x1
)

// GetEventsready TXD byte sent and RXD byte received
func (r *RegisterEventsreadyType) GetEventsready() RegisterEventsreadyFieldEvents_readyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsreadyFieldEventsreadyMask) != 0
}

// SetEventsready TXD byte sent and RXD byte received
func (r *RegisterEventsreadyType) SetEventsready(value RegisterEventsreadyFieldEvents_readyEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsreadyFieldEventsreadyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsreadyFieldEventsreadyMask)
	}
}

// RegisterIntensetType Enable interrupt
type RegisterIntensetType uint32

func (r *RegisterIntensetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntensetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntensetType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntensetType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterIntensetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterIntensetFieldReadyEnumType bool

const (
	// RegisterIntensetFieldReadyEnumDisabled Read: Disabled
	RegisterIntensetFieldReadyEnumDisabled RegisterIntensetFieldReadyEnumType = false

	// RegisterIntensetFieldReadyEnumEnabled Read: Enabled
	RegisterIntensetFieldReadyEnumEnabled RegisterIntensetFieldReadyEnumType = true

	// RegisterIntensetFieldReadyEnumSet Enable
	RegisterIntensetFieldReadyEnumSet RegisterIntensetFieldReadyEnumType = true

	RegisterIntensetFieldReadyShift = 2
	RegisterIntensetFieldReadyMask  = 0x4
)

// GetReady Write '1' to enable interrupt for event READY
func (r *RegisterIntensetType) GetReady() RegisterIntensetFieldReadyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldReadyMask) != 0
}

// SetReady Write '1' to enable interrupt for event READY
//
// SetReady sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetReady() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldReadyMask)
}

// RegisterIntenclrType Disable interrupt
type RegisterIntenclrType uint32

func (r *RegisterIntenclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntenclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntenclrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntenclrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterIntenclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterIntenclrFieldReadyEnumType bool

const (
	// RegisterIntenclrFieldReadyEnumDisabled Read: Disabled
	RegisterIntenclrFieldReadyEnumDisabled RegisterIntenclrFieldReadyEnumType = false

	// RegisterIntenclrFieldReadyEnumEnabled Read: Enabled
	RegisterIntenclrFieldReadyEnumEnabled RegisterIntenclrFieldReadyEnumType = true

	// RegisterIntenclrFieldReadyEnumClear Disable
	RegisterIntenclrFieldReadyEnumClear RegisterIntenclrFieldReadyEnumType = true

	RegisterIntenclrFieldReadyShift = 2
	RegisterIntenclrFieldReadyMask  = 0x4
)

// GetReady Write '1' to disable interrupt for event READY
func (r *RegisterIntenclrType) GetReady() RegisterIntenclrFieldReadyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldReadyMask) != 0
}

// ClearReady Write '1' to disable interrupt for event READY
//
// ClearReady clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearReady() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldReadyMask)
}

// RegisterEnableType Enable SPI
type RegisterEnableType uint32

func (r *RegisterEnableType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEnableType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEnableType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEnableType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEnableType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEnableFieldEnableEnumType uint8

const (
	// RegisterEnableFieldEnableEnumDisabled Disable SPI
	RegisterEnableFieldEnableEnumDisabled RegisterEnableFieldEnableEnumType = 0x0

	// RegisterEnableFieldEnableEnumEnabled Enable SPI
	RegisterEnableFieldEnableEnumEnabled RegisterEnableFieldEnableEnumType = 0x1

	RegisterEnableFieldEnableShift = 0
	RegisterEnableFieldEnableMask  = 0xf
)

// GetEnable Enable or disable SPI
func (r *RegisterEnableType) GetEnable() RegisterEnableFieldEnableEnumType {
	return RegisterEnableFieldEnableEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEnableFieldEnableMask) >> RegisterEnableFieldEnableShift)
}

// SetEnable Enable or disable SPI
func (r *RegisterEnableType) SetEnable(value RegisterEnableFieldEnableEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEnableFieldEnableMask)|(uint32(value)<<RegisterEnableFieldEnableShift))
}

// RegisterRxdType RXD register
type RegisterRxdType uint32

func (r *RegisterRxdType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxdType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxdType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxdType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxdType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxdFieldRxdShift = 0
	RegisterRxdFieldRxdMask  = 0xff
)

// GetRxd RX data received. Double buffered
func (r *RegisterRxdType) GetRxd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxdFieldRxdMask) >> RegisterRxdFieldRxdShift)
}

// RegisterTxdType TXD register
type RegisterTxdType uint32

func (r *RegisterTxdType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTxdType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTxdType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTxdType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTxdType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTxdFieldTxdShift = 0
	RegisterTxdFieldTxdMask  = 0xff
)

// GetTxd TX data to send. Double buffered.
func (r *RegisterTxdType) GetTxd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxdFieldTxdMask) >> RegisterTxdFieldTxdShift)
}

// SetTxd TX data to send. Double buffered.
func (r *RegisterTxdType) SetTxd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxdFieldTxdMask)|(uint32(value)<<RegisterTxdFieldTxdShift))
}

// RegisterFrequencyType SPI frequency. Accuracy depends on the HFCLK source selected.
type RegisterFrequencyType uint32

func (r *RegisterFrequencyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFrequencyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFrequencyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFrequencyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFrequencyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterFrequencyFieldFrequencyEnumType uint32

const (
	// RegisterFrequencyFieldFrequencyEnumK125 125 kbps
	RegisterFrequencyFieldFrequencyEnumK125 RegisterFrequencyFieldFrequencyEnumType = 0x2000000

	// RegisterFrequencyFieldFrequencyEnumK250 250 kbps
	RegisterFrequencyFieldFrequencyEnumK250 RegisterFrequencyFieldFrequencyEnumType = 0x4000000

	// RegisterFrequencyFieldFrequencyEnumK500 500 kbps
	RegisterFrequencyFieldFrequencyEnumK500 RegisterFrequencyFieldFrequencyEnumType = 0x8000000

	// RegisterFrequencyFieldFrequencyEnumM1 1 Mbps
	RegisterFrequencyFieldFrequencyEnumM1 RegisterFrequencyFieldFrequencyEnumType = 0x10000000

	// RegisterFrequencyFieldFrequencyEnumM2 2 Mbps
	RegisterFrequencyFieldFrequencyEnumM2 RegisterFrequencyFieldFrequencyEnumType = 0x20000000

	// RegisterFrequencyFieldFrequencyEnumM4 4 Mbps
	RegisterFrequencyFieldFrequencyEnumM4 RegisterFrequencyFieldFrequencyEnumType = 0x40000000

	// RegisterFrequencyFieldFrequencyEnumM8 8 Mbps
	RegisterFrequencyFieldFrequencyEnumM8 RegisterFrequencyFieldFrequencyEnumType = 0x80000000

	RegisterFrequencyFieldFrequencyShift = 0
	RegisterFrequencyFieldFrequencyMask  = 0xffffffff
)

// GetFrequency SPI master data rate
func (r *RegisterFrequencyType) GetFrequency() RegisterFrequencyFieldFrequencyEnumType {
	return RegisterFrequencyFieldFrequencyEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterFrequencyFieldFrequencyMask) >> RegisterFrequencyFieldFrequencyShift)
}

// SetFrequency SPI master data rate
func (r *RegisterFrequencyType) SetFrequency(value RegisterFrequencyFieldFrequencyEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFrequencyFieldFrequencyMask)|(uint32(value)<<RegisterFrequencyFieldFrequencyShift))
}

// RegisterConfigType Configuration register
type RegisterConfigType uint32

func (r *RegisterConfigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterConfigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterConfigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterConfigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterConfigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterConfigFieldOrderEnumType bool

const (
	// RegisterConfigFieldOrderEnumMsbfirst Most significant bit shifted out first
	RegisterConfigFieldOrderEnumMsbfirst RegisterConfigFieldOrderEnumType = false

	// RegisterConfigFieldOrderEnumLsbfirst Least significant bit shifted out first
	RegisterConfigFieldOrderEnumLsbfirst RegisterConfigFieldOrderEnumType = true

	RegisterConfigFieldOrderShift = 0
	RegisterConfigFieldOrderMask  = 0x1
)

// GetOrder Bit order
func (r *RegisterConfigType) GetOrder() RegisterConfigFieldOrderEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldOrderMask) != 0
}

// SetOrder Bit order
func (r *RegisterConfigType) SetOrder(value RegisterConfigFieldOrderEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfigFieldOrderMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfigFieldOrderMask)
	}
}

type RegisterConfigFieldCphaEnumType bool

const (
	// RegisterConfigFieldCphaEnumLeading Sample on leading edge of clock, shift serial data on trailing edge
	RegisterConfigFieldCphaEnumLeading RegisterConfigFieldCphaEnumType = false

	// RegisterConfigFieldCphaEnumTrailing Sample on trailing edge of clock, shift serial data on leading edge
	RegisterConfigFieldCphaEnumTrailing RegisterConfigFieldCphaEnumType = true

	RegisterConfigFieldCphaShift = 1
	RegisterConfigFieldCphaMask  = 0x2
)

// GetCpha Serial clock (SCK) phase
func (r *RegisterConfigType) GetCpha() RegisterConfigFieldCphaEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldCphaMask) != 0
}

// SetCpha Serial clock (SCK) phase
func (r *RegisterConfigType) SetCpha(value RegisterConfigFieldCphaEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfigFieldCphaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfigFieldCphaMask)
	}
}

type RegisterConfigFieldCpolEnumType bool

const (
	// RegisterConfigFieldCpolEnumActivehigh Active high
	RegisterConfigFieldCpolEnumActivehigh RegisterConfigFieldCpolEnumType = false

	// RegisterConfigFieldCpolEnumActivelow Active low
	RegisterConfigFieldCpolEnumActivelow RegisterConfigFieldCpolEnumType = true

	RegisterConfigFieldCpolShift = 2
	RegisterConfigFieldCpolMask  = 0x4
)

// GetCpol Serial clock (SCK) polarity
func (r *RegisterConfigType) GetCpol() RegisterConfigFieldCpolEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldCpolMask) != 0
}

// SetCpol Serial clock (SCK) polarity
func (r *RegisterConfigType) SetCpol(value RegisterConfigFieldCpolEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfigFieldCpolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfigFieldCpolMask)
	}
}

// RegisterSckType Pin select for SCK
type RegisterSckType uint32

func (r *RegisterSckType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSckType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSckType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSckType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSckType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSckFieldPinShift = 0
	RegisterSckFieldPinMask  = 0x1f
)

// GetPin Pin number
func (r *RegisterSckType) GetPin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSckFieldPinMask) >> RegisterSckFieldPinShift)
}

// SetPin Pin number
func (r *RegisterSckType) SetPin(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSckFieldPinMask)|(uint32(value)<<RegisterSckFieldPinShift))
}

const (
	RegisterSckFieldPortShift = 5
	RegisterSckFieldPortMask  = 0x20
)

// GetPort Port number
func (r *RegisterSckType) GetPort() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSckFieldPortMask) != 0
}

// SetPort Port number
func (r *RegisterSckType) SetPort(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSckFieldPortMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSckFieldPortMask)
	}
}

type RegisterSckFieldConnectEnumType bool

const (
	// RegisterSckFieldConnectEnumDisconnected Disconnect
	RegisterSckFieldConnectEnumDisconnected RegisterSckFieldConnectEnumType = true

	// RegisterSckFieldConnectEnumConnected Connect
	RegisterSckFieldConnectEnumConnected RegisterSckFieldConnectEnumType = false

	RegisterSckFieldConnectShift = 31
	RegisterSckFieldConnectMask  = 0x80000000
)

// GetConnect Connection
func (r *RegisterSckType) GetConnect() RegisterSckFieldConnectEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSckFieldConnectMask) != 0
}

// SetConnect Connection
func (r *RegisterSckType) SetConnect(value RegisterSckFieldConnectEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSckFieldConnectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSckFieldConnectMask)
	}
}

// RegisterMosiType Pin select for MOSI signal
type RegisterMosiType uint32

func (r *RegisterMosiType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMosiType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMosiType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMosiType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMosiType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMosiFieldPinShift = 0
	RegisterMosiFieldPinMask  = 0x1f
)

// GetPin Pin number
func (r *RegisterMosiType) GetPin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMosiFieldPinMask) >> RegisterMosiFieldPinShift)
}

// SetPin Pin number
func (r *RegisterMosiType) SetPin(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMosiFieldPinMask)|(uint32(value)<<RegisterMosiFieldPinShift))
}

const (
	RegisterMosiFieldPortShift = 5
	RegisterMosiFieldPortMask  = 0x20
)

// GetPort Port number
func (r *RegisterMosiType) GetPort() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMosiFieldPortMask) != 0
}

// SetPort Port number
func (r *RegisterMosiType) SetPort(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMosiFieldPortMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMosiFieldPortMask)
	}
}

type RegisterMosiFieldConnectEnumType bool

const (
	// RegisterMosiFieldConnectEnumDisconnected Disconnect
	RegisterMosiFieldConnectEnumDisconnected RegisterMosiFieldConnectEnumType = true

	// RegisterMosiFieldConnectEnumConnected Connect
	RegisterMosiFieldConnectEnumConnected RegisterMosiFieldConnectEnumType = false

	RegisterMosiFieldConnectShift = 31
	RegisterMosiFieldConnectMask  = 0x80000000
)

// GetConnect Connection
func (r *RegisterMosiType) GetConnect() RegisterMosiFieldConnectEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMosiFieldConnectMask) != 0
}

// SetConnect Connection
func (r *RegisterMosiType) SetConnect(value RegisterMosiFieldConnectEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMosiFieldConnectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMosiFieldConnectMask)
	}
}

// RegisterMisoType Pin select for MISO signal
type RegisterMisoType uint32

func (r *RegisterMisoType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMisoType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMisoType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMisoType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMisoType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMisoFieldPinShift = 0
	RegisterMisoFieldPinMask  = 0x1f
)

// GetPin Pin number
func (r *RegisterMisoType) GetPin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMisoFieldPinMask) >> RegisterMisoFieldPinShift)
}

// SetPin Pin number
func (r *RegisterMisoType) SetPin(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisoFieldPinMask)|(uint32(value)<<RegisterMisoFieldPinShift))
}

const (
	RegisterMisoFieldPortShift = 5
	RegisterMisoFieldPortMask  = 0x20
)

// GetPort Port number
func (r *RegisterMisoType) GetPort() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisoFieldPortMask) != 0
}

// SetPort Port number
func (r *RegisterMisoType) SetPort(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisoFieldPortMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisoFieldPortMask)
	}
}

type RegisterMisoFieldConnectEnumType bool

const (
	// RegisterMisoFieldConnectEnumDisconnected Disconnect
	RegisterMisoFieldConnectEnumDisconnected RegisterMisoFieldConnectEnumType = true

	// RegisterMisoFieldConnectEnumConnected Connect
	RegisterMisoFieldConnectEnumConnected RegisterMisoFieldConnectEnumType = false

	RegisterMisoFieldConnectShift = 31
	RegisterMisoFieldConnectMask  = 0x80000000
)

// GetConnect Connection
func (r *RegisterMisoType) GetConnect() RegisterMisoFieldConnectEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisoFieldConnectMask) != 0
}

// SetConnect Connection
func (r *RegisterMisoType) SetConnect(value RegisterMisoFieldConnectEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisoFieldConnectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisoFieldConnectMask)
	}
}
