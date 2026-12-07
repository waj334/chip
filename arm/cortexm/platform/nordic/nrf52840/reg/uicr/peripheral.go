//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && nrf52840

package uicr

import (
	"unsafe"
	"volatile"
)

var (
	Uicr = (*_uicr)(unsafe.Pointer(uintptr(0x10001000)))
)

type _uicr struct {
	_         [20]byte
	Nrffw     [13]RegisterNrffwType
	_         [8]byte
	Nrfhw     [12]RegisterNrfhwType
	Customer  [32]RegisterCustomerType
	_         [256]byte
	Pselreset [2]RegisterPselresetType
	Approtect RegisterApprotectType
	Nfcpins   RegisterNfcpinsType
	Debugctrl RegisterDebugctrlType
	_         [240]byte
	Regout0   RegisterRegout0Type
}

// RegisterNrffwType Description collection: Reserved for Nordic firmware design
type RegisterNrffwType uint32

func (r *RegisterNrffwType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNrffwType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNrffwType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNrffwType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNrffwType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNrffwFieldNrffwShift = 0
	RegisterNrffwFieldNrffwMask  = 0xffffffff
)

// GetNrffw Reserved for Nordic firmware design
func (r *RegisterNrffwType) GetNrffw() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterNrffwFieldNrffwMask) >> RegisterNrffwFieldNrffwShift)
}

// SetNrffw Reserved for Nordic firmware design
func (r *RegisterNrffwType) SetNrffw(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNrffwFieldNrffwMask)|(uint32(value)<<RegisterNrffwFieldNrffwShift))
}

// RegisterNrfhwType Description collection: Reserved for Nordic hardware design
type RegisterNrfhwType uint32

func (r *RegisterNrfhwType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNrfhwType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNrfhwType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNrfhwType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNrfhwType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNrfhwFieldNrfhwShift = 0
	RegisterNrfhwFieldNrfhwMask  = 0xffffffff
)

// GetNrfhw Reserved for Nordic hardware design
func (r *RegisterNrfhwType) GetNrfhw() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterNrfhwFieldNrfhwMask) >> RegisterNrfhwFieldNrfhwShift)
}

// SetNrfhw Reserved for Nordic hardware design
func (r *RegisterNrfhwType) SetNrfhw(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNrfhwFieldNrfhwMask)|(uint32(value)<<RegisterNrfhwFieldNrfhwShift))
}

// RegisterCustomerType Description collection: Reserved for customer
type RegisterCustomerType uint32

func (r *RegisterCustomerType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCustomerType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCustomerType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCustomerType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCustomerType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCustomerFieldCustomerShift = 0
	RegisterCustomerFieldCustomerMask  = 0xffffffff
)

// GetCustomer Reserved for customer
func (r *RegisterCustomerType) GetCustomer() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCustomerFieldCustomerMask) >> RegisterCustomerFieldCustomerShift)
}

// SetCustomer Reserved for customer
func (r *RegisterCustomerType) SetCustomer(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCustomerFieldCustomerMask)|(uint32(value)<<RegisterCustomerFieldCustomerShift))
}

// RegisterPselresetType Description collection: Mapping of the nRESET function (see POWER chapter for details)
type RegisterPselresetType uint32

func (r *RegisterPselresetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPselresetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPselresetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPselresetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPselresetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPselresetFieldPinShift = 0
	RegisterPselresetFieldPinMask  = 0x1f
)

// GetPin GPIO pin number onto which nRESET is exposed
func (r *RegisterPselresetType) GetPin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPselresetFieldPinMask) >> RegisterPselresetFieldPinShift)
}

// SetPin GPIO pin number onto which nRESET is exposed
func (r *RegisterPselresetType) SetPin(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPselresetFieldPinMask)|(uint32(value)<<RegisterPselresetFieldPinShift))
}

const (
	RegisterPselresetFieldPortShift = 5
	RegisterPselresetFieldPortMask  = 0x20
)

// GetPort Port number onto which nRESET is exposed
func (r *RegisterPselresetType) GetPort() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPselresetFieldPortMask) != 0
}

// SetPort Port number onto which nRESET is exposed
func (r *RegisterPselresetType) SetPort(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPselresetFieldPortMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPselresetFieldPortMask)
	}
}

type RegisterPselresetFieldConnectEnumType bool

const (
	// RegisterPselresetFieldConnectEnumDisconnected Disconnect
	RegisterPselresetFieldConnectEnumDisconnected RegisterPselresetFieldConnectEnumType = true

	// RegisterPselresetFieldConnectEnumConnected Connect
	RegisterPselresetFieldConnectEnumConnected RegisterPselresetFieldConnectEnumType = false

	RegisterPselresetFieldConnectShift = 31
	RegisterPselresetFieldConnectMask  = 0x80000000
)

// GetConnect Connection
func (r *RegisterPselresetType) GetConnect() RegisterPselresetFieldConnectEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPselresetFieldConnectMask) != 0
}

// SetConnect Connection
func (r *RegisterPselresetType) SetConnect(value RegisterPselresetFieldConnectEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPselresetFieldConnectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPselresetFieldConnectMask)
	}
}

// RegisterApprotectType Access port protection
type RegisterApprotectType uint32

func (r *RegisterApprotectType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApprotectType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApprotectType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApprotectType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApprotectType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterApprotectFieldPallEnumType uint8

const (
	// RegisterApprotectFieldPallEnumDisabled Hardware disable of access port protection for devices where access port protection is controlled by hardware
	RegisterApprotectFieldPallEnumDisabled RegisterApprotectFieldPallEnumType = 0xff

	// RegisterApprotectFieldPallEnumHwdisabled Hardware disable of access port protection for devices where access port protection is controlled by hardware and software
	RegisterApprotectFieldPallEnumHwdisabled RegisterApprotectFieldPallEnumType = 0x5a

	// RegisterApprotectFieldPallEnumEnabled Enable
	RegisterApprotectFieldPallEnumEnabled RegisterApprotectFieldPallEnumType = 0x0

	RegisterApprotectFieldPallShift = 0
	RegisterApprotectFieldPallMask  = 0xff
)

// GetPall Enable or disable access port protection.
func (r *RegisterApprotectType) GetPall() RegisterApprotectFieldPallEnumType {
	return RegisterApprotectFieldPallEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterApprotectFieldPallMask) >> RegisterApprotectFieldPallShift)
}

// SetPall Enable or disable access port protection.
func (r *RegisterApprotectType) SetPall(value RegisterApprotectFieldPallEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterApprotectFieldPallMask)|(uint32(value)<<RegisterApprotectFieldPallShift))
}

// RegisterNfcpinsType Setting of pins dedicated to NFC functionality: NFC antenna or GPIO
type RegisterNfcpinsType uint32

func (r *RegisterNfcpinsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNfcpinsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNfcpinsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNfcpinsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNfcpinsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterNfcpinsFieldProtectEnumType bool

const (
	// RegisterNfcpinsFieldProtectEnumDisabled Operation as GPIO pins. Same protection as normal GPIO pins.
	RegisterNfcpinsFieldProtectEnumDisabled RegisterNfcpinsFieldProtectEnumType = false

	// RegisterNfcpinsFieldProtectEnumNfc Operation as NFC antenna pins. Configures the protection for NFC operation.
	RegisterNfcpinsFieldProtectEnumNfc RegisterNfcpinsFieldProtectEnumType = true

	RegisterNfcpinsFieldProtectShift = 0
	RegisterNfcpinsFieldProtectMask  = 0x1
)

// GetProtect Setting of pins dedicated to NFC functionality
func (r *RegisterNfcpinsType) GetProtect() RegisterNfcpinsFieldProtectEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNfcpinsFieldProtectMask) != 0
}

// SetProtect Setting of pins dedicated to NFC functionality
func (r *RegisterNfcpinsType) SetProtect(value RegisterNfcpinsFieldProtectEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNfcpinsFieldProtectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNfcpinsFieldProtectMask)
	}
}

// RegisterDebugctrlType Processor debug control
type RegisterDebugctrlType uint32

func (r *RegisterDebugctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDebugctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDebugctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDebugctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDebugctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterDebugctrlFieldCpunidenEnumType uint8

const (
	// RegisterDebugctrlFieldCpunidenEnumEnabled Enable CPU ITM and ETM functionality (default behavior)
	RegisterDebugctrlFieldCpunidenEnumEnabled RegisterDebugctrlFieldCpunidenEnumType = 0xff

	// RegisterDebugctrlFieldCpunidenEnumDisabled Disable CPU ITM and ETM functionality
	RegisterDebugctrlFieldCpunidenEnumDisabled RegisterDebugctrlFieldCpunidenEnumType = 0x0

	RegisterDebugctrlFieldCpunidenShift = 0
	RegisterDebugctrlFieldCpunidenMask  = 0xff
)

// GetCpuniden Configure CPU non-intrusive debug features
func (r *RegisterDebugctrlType) GetCpuniden() RegisterDebugctrlFieldCpunidenEnumType {
	return RegisterDebugctrlFieldCpunidenEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterDebugctrlFieldCpunidenMask) >> RegisterDebugctrlFieldCpunidenShift)
}

// SetCpuniden Configure CPU non-intrusive debug features
func (r *RegisterDebugctrlType) SetCpuniden(value RegisterDebugctrlFieldCpunidenEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDebugctrlFieldCpunidenMask)|(uint32(value)<<RegisterDebugctrlFieldCpunidenShift))
}

type RegisterDebugctrlFieldCpufpbenEnumType uint8

const (
	// RegisterDebugctrlFieldCpufpbenEnumEnabled Enable CPU FPB unit (default behavior)
	RegisterDebugctrlFieldCpufpbenEnumEnabled RegisterDebugctrlFieldCpufpbenEnumType = 0xff

	// RegisterDebugctrlFieldCpufpbenEnumDisabled Disable CPU FPB unit. Writes into the FPB registers will be ignored.
	RegisterDebugctrlFieldCpufpbenEnumDisabled RegisterDebugctrlFieldCpufpbenEnumType = 0x0

	RegisterDebugctrlFieldCpufpbenShift = 8
	RegisterDebugctrlFieldCpufpbenMask  = 0xff00
)

// GetCpufpben Configure CPU flash patch and breakpoint (FPB) unit behavior
func (r *RegisterDebugctrlType) GetCpufpben() RegisterDebugctrlFieldCpufpbenEnumType {
	return RegisterDebugctrlFieldCpufpbenEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterDebugctrlFieldCpufpbenMask) >> RegisterDebugctrlFieldCpufpbenShift)
}

// SetCpufpben Configure CPU flash patch and breakpoint (FPB) unit behavior
func (r *RegisterDebugctrlType) SetCpufpben(value RegisterDebugctrlFieldCpufpbenEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDebugctrlFieldCpufpbenMask)|(uint32(value)<<RegisterDebugctrlFieldCpufpbenShift))
}

// RegisterRegout0Type Output voltage from REG0 regulator stage. The maximum output voltage from this stage is given as VDDH - V_VDDH-VDD.
type RegisterRegout0Type uint32

func (r *RegisterRegout0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRegout0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRegout0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRegout0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRegout0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterRegout0FieldVoutEnumType uint8

const (
	// RegisterRegout0FieldVoutEnum1v8 1.8 V
	RegisterRegout0FieldVoutEnum1v8 RegisterRegout0FieldVoutEnumType = 0x0

	// RegisterRegout0FieldVoutEnum2v1 2.1 V
	RegisterRegout0FieldVoutEnum2v1 RegisterRegout0FieldVoutEnumType = 0x1

	// RegisterRegout0FieldVoutEnum2v4 2.4 V
	RegisterRegout0FieldVoutEnum2v4 RegisterRegout0FieldVoutEnumType = 0x2

	// RegisterRegout0FieldVoutEnum2v7 2.7 V
	RegisterRegout0FieldVoutEnum2v7 RegisterRegout0FieldVoutEnumType = 0x3

	// RegisterRegout0FieldVoutEnum3v0 3.0 V
	RegisterRegout0FieldVoutEnum3v0 RegisterRegout0FieldVoutEnumType = 0x4

	// RegisterRegout0FieldVoutEnum3v3 3.3 V
	RegisterRegout0FieldVoutEnum3v3 RegisterRegout0FieldVoutEnumType = 0x5

	// RegisterRegout0FieldVoutEnumDefault Default voltage: 1.8 V
	RegisterRegout0FieldVoutEnumDefault RegisterRegout0FieldVoutEnumType = 0x7

	RegisterRegout0FieldVoutShift = 0
	RegisterRegout0FieldVoutMask  = 0x7
)

// GetVout Output voltage from REG0 regulator stage.
func (r *RegisterRegout0Type) GetVout() RegisterRegout0FieldVoutEnumType {
	return RegisterRegout0FieldVoutEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRegout0FieldVoutMask) >> RegisterRegout0FieldVoutShift)
}

// SetVout Output voltage from REG0 regulator stage.
func (r *RegisterRegout0Type) SetVout(value RegisterRegout0FieldVoutEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegout0FieldVoutMask)|(uint32(value)<<RegisterRegout0FieldVoutShift))
}
