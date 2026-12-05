//go:build arm && cortexm && cortexm33 && armv8m_main && thumb && rp2350

package usb

import (
	"unsafe"
	"volatile"
)

var (
	Usb = (*_usb)(unsafe.Pointer(uintptr(0x50110000)))
)

type _usb struct {
	Addrendp             RegisterAddrendpType
	Addrendp1            RegisterAddrendp1Type
	Addrendp2            RegisterAddrendp2Type
	Addrendp3            RegisterAddrendp3Type
	Addrendp4            RegisterAddrendp4Type
	Addrendp5            RegisterAddrendp5Type
	Addrendp6            RegisterAddrendp6Type
	Addrendp7            RegisterAddrendp7Type
	Addrendp8            RegisterAddrendp8Type
	Addrendp9            RegisterAddrendp9Type
	Addrendp10           RegisterAddrendp10Type
	Addrendp11           RegisterAddrendp11Type
	Addrendp12           RegisterAddrendp12Type
	Addrendp13           RegisterAddrendp13Type
	Addrendp14           RegisterAddrendp14Type
	Addrendp15           RegisterAddrendp15Type
	Mainctrl             RegisterMainctrlType
	Sofwr                RegisterSofwrType
	Sofrd                RegisterSofrdType
	Siectrl              RegisterSiectrlType
	Siestatus            RegisterSiestatusType
	Intepctrl            RegisterIntepctrlType
	Buffstatus           RegisterBuffstatusType
	Buffcpushouldhandle  RegisterBuffcpushouldhandleType
	Epabort              RegisterEpabortType
	Epabortdone          RegisterEpabortdoneType
	Epstallarm           RegisterEpstallarmType
	Nakpoll              RegisterNakpollType
	Epstatusstallnak     RegisterEpstatusstallnakType
	Usbmuxing            RegisterUsbmuxingType
	Usbpwr               RegisterUsbpwrType
	Usbphydirect         RegisterUsbphydirectType
	Usbphydirectoverride RegisterUsbphydirectoverrideType
	Usbphytrim           RegisterUsbphytrimType
	Linestatetuning      RegisterLinestatetuningType
	Intr                 RegisterIntrType
	Inte                 RegisterInteType
	Intf                 RegisterIntfType
	Ints                 RegisterIntsType
	_                    [100]byte
	Softimestampraw      RegisterSoftimestamprawType
	Softimestamplast     RegisterSoftimestamplastType
	Smstate              RegisterSmstateType
	Eptxerror            RegisterEptxerrorType
	Eprxerror            RegisterEprxerrorType
	Devsmwatchdog        RegisterDevsmwatchdogType
}

// RegisterAddrendpType Device address and endpoint control
type RegisterAddrendpType uint32

func (r *RegisterAddrendpType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAddrendpType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAddrendpType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAddrendpType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAddrendpType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAddrendpFieldAddressShift = 0
	RegisterAddrendpFieldAddressMask  = 0x7f
)

// GetAddress In device mode, the address that the device should respond to. Set in response to a SET_ADDR setup packet from the host. In host mode set to the address of the device to communicate with.
func (r *RegisterAddrendpType) GetAddress() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAddrendpFieldAddressMask) >> RegisterAddrendpFieldAddressShift)
}

// SetAddress In device mode, the address that the device should respond to. Set in response to a SET_ADDR setup packet from the host. In host mode set to the address of the device to communicate with.
func (r *RegisterAddrendpType) SetAddress(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddrendpFieldAddressMask)|(uint32(value)<<RegisterAddrendpFieldAddressShift))
}

const (
	RegisterAddrendpFieldEndpointShift = 16
	RegisterAddrendpFieldEndpointMask  = 0xf0000
)

// GetEndpoint Device endpoint to send data to. Only valid for HOST mode.
func (r *RegisterAddrendpType) GetEndpoint() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAddrendpFieldEndpointMask) >> RegisterAddrendpFieldEndpointShift)
}

// SetEndpoint Device endpoint to send data to. Only valid for HOST mode.
func (r *RegisterAddrendpType) SetEndpoint(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddrendpFieldEndpointMask)|(uint32(value)<<RegisterAddrendpFieldEndpointShift))
}

// RegisterAddrendp1Type Interrupt endpoint 1. Only valid for HOST mode.
type RegisterAddrendp1Type uint32

func (r *RegisterAddrendp1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAddrendp1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAddrendp1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAddrendp1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAddrendp1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAddrendp1FieldAddressShift = 0
	RegisterAddrendp1FieldAddressMask  = 0x7f
)

// GetAddress Device address
func (r *RegisterAddrendp1Type) GetAddress() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp1FieldAddressMask) >> RegisterAddrendp1FieldAddressShift)
}

// SetAddress Device address
func (r *RegisterAddrendp1Type) SetAddress(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp1FieldAddressMask)|(uint32(value)<<RegisterAddrendp1FieldAddressShift))
}

const (
	RegisterAddrendp1FieldEndpointShift = 16
	RegisterAddrendp1FieldEndpointMask  = 0xf0000
)

// GetEndpoint Endpoint number of the interrupt endpoint
func (r *RegisterAddrendp1Type) GetEndpoint() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp1FieldEndpointMask) >> RegisterAddrendp1FieldEndpointShift)
}

// SetEndpoint Endpoint number of the interrupt endpoint
func (r *RegisterAddrendp1Type) SetEndpoint(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp1FieldEndpointMask)|(uint32(value)<<RegisterAddrendp1FieldEndpointShift))
}

const (
	RegisterAddrendp1FieldIntepdirShift = 25
	RegisterAddrendp1FieldIntepdirMask  = 0x2000000
)

// GetIntepdir Direction of the interrupt endpoint. In=0, Out=1
func (r *RegisterAddrendp1Type) GetIntepdir() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp1FieldIntepdirMask) != 0
}

// SetIntepdir Direction of the interrupt endpoint. In=0, Out=1
func (r *RegisterAddrendp1Type) SetIntepdir(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAddrendp1FieldIntepdirMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp1FieldIntepdirMask)
	}
}

const (
	RegisterAddrendp1FieldInteppreambleShift = 26
	RegisterAddrendp1FieldInteppreambleMask  = 0x4000000
)

// GetInteppreamble Interrupt EP requires preamble (is a low speed device on a full speed hub)
func (r *RegisterAddrendp1Type) GetInteppreamble() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp1FieldInteppreambleMask) != 0
}

// SetInteppreamble Interrupt EP requires preamble (is a low speed device on a full speed hub)
func (r *RegisterAddrendp1Type) SetInteppreamble(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAddrendp1FieldInteppreambleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp1FieldInteppreambleMask)
	}
}

// RegisterAddrendp2Type Interrupt endpoint 2. Only valid for HOST mode.
type RegisterAddrendp2Type uint32

func (r *RegisterAddrendp2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAddrendp2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAddrendp2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAddrendp2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAddrendp2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAddrendp2FieldAddressShift = 0
	RegisterAddrendp2FieldAddressMask  = 0x7f
)

// GetAddress Device address
func (r *RegisterAddrendp2Type) GetAddress() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp2FieldAddressMask) >> RegisterAddrendp2FieldAddressShift)
}

// SetAddress Device address
func (r *RegisterAddrendp2Type) SetAddress(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp2FieldAddressMask)|(uint32(value)<<RegisterAddrendp2FieldAddressShift))
}

const (
	RegisterAddrendp2FieldEndpointShift = 16
	RegisterAddrendp2FieldEndpointMask  = 0xf0000
)

// GetEndpoint Endpoint number of the interrupt endpoint
func (r *RegisterAddrendp2Type) GetEndpoint() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp2FieldEndpointMask) >> RegisterAddrendp2FieldEndpointShift)
}

// SetEndpoint Endpoint number of the interrupt endpoint
func (r *RegisterAddrendp2Type) SetEndpoint(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp2FieldEndpointMask)|(uint32(value)<<RegisterAddrendp2FieldEndpointShift))
}

const (
	RegisterAddrendp2FieldIntepdirShift = 25
	RegisterAddrendp2FieldIntepdirMask  = 0x2000000
)

// GetIntepdir Direction of the interrupt endpoint. In=0, Out=1
func (r *RegisterAddrendp2Type) GetIntepdir() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp2FieldIntepdirMask) != 0
}

// SetIntepdir Direction of the interrupt endpoint. In=0, Out=1
func (r *RegisterAddrendp2Type) SetIntepdir(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAddrendp2FieldIntepdirMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp2FieldIntepdirMask)
	}
}

const (
	RegisterAddrendp2FieldInteppreambleShift = 26
	RegisterAddrendp2FieldInteppreambleMask  = 0x4000000
)

// GetInteppreamble Interrupt EP requires preamble (is a low speed device on a full speed hub)
func (r *RegisterAddrendp2Type) GetInteppreamble() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp2FieldInteppreambleMask) != 0
}

// SetInteppreamble Interrupt EP requires preamble (is a low speed device on a full speed hub)
func (r *RegisterAddrendp2Type) SetInteppreamble(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAddrendp2FieldInteppreambleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp2FieldInteppreambleMask)
	}
}

// RegisterAddrendp3Type Interrupt endpoint 3. Only valid for HOST mode.
type RegisterAddrendp3Type uint32

func (r *RegisterAddrendp3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAddrendp3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAddrendp3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAddrendp3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAddrendp3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAddrendp3FieldAddressShift = 0
	RegisterAddrendp3FieldAddressMask  = 0x7f
)

// GetAddress Device address
func (r *RegisterAddrendp3Type) GetAddress() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp3FieldAddressMask) >> RegisterAddrendp3FieldAddressShift)
}

// SetAddress Device address
func (r *RegisterAddrendp3Type) SetAddress(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp3FieldAddressMask)|(uint32(value)<<RegisterAddrendp3FieldAddressShift))
}

const (
	RegisterAddrendp3FieldEndpointShift = 16
	RegisterAddrendp3FieldEndpointMask  = 0xf0000
)

// GetEndpoint Endpoint number of the interrupt endpoint
func (r *RegisterAddrendp3Type) GetEndpoint() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp3FieldEndpointMask) >> RegisterAddrendp3FieldEndpointShift)
}

// SetEndpoint Endpoint number of the interrupt endpoint
func (r *RegisterAddrendp3Type) SetEndpoint(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp3FieldEndpointMask)|(uint32(value)<<RegisterAddrendp3FieldEndpointShift))
}

const (
	RegisterAddrendp3FieldIntepdirShift = 25
	RegisterAddrendp3FieldIntepdirMask  = 0x2000000
)

// GetIntepdir Direction of the interrupt endpoint. In=0, Out=1
func (r *RegisterAddrendp3Type) GetIntepdir() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp3FieldIntepdirMask) != 0
}

// SetIntepdir Direction of the interrupt endpoint. In=0, Out=1
func (r *RegisterAddrendp3Type) SetIntepdir(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAddrendp3FieldIntepdirMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp3FieldIntepdirMask)
	}
}

const (
	RegisterAddrendp3FieldInteppreambleShift = 26
	RegisterAddrendp3FieldInteppreambleMask  = 0x4000000
)

// GetInteppreamble Interrupt EP requires preamble (is a low speed device on a full speed hub)
func (r *RegisterAddrendp3Type) GetInteppreamble() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp3FieldInteppreambleMask) != 0
}

// SetInteppreamble Interrupt EP requires preamble (is a low speed device on a full speed hub)
func (r *RegisterAddrendp3Type) SetInteppreamble(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAddrendp3FieldInteppreambleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp3FieldInteppreambleMask)
	}
}

// RegisterAddrendp4Type Interrupt endpoint 4. Only valid for HOST mode.
type RegisterAddrendp4Type uint32

func (r *RegisterAddrendp4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAddrendp4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAddrendp4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAddrendp4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAddrendp4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAddrendp4FieldAddressShift = 0
	RegisterAddrendp4FieldAddressMask  = 0x7f
)

// GetAddress Device address
func (r *RegisterAddrendp4Type) GetAddress() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp4FieldAddressMask) >> RegisterAddrendp4FieldAddressShift)
}

// SetAddress Device address
func (r *RegisterAddrendp4Type) SetAddress(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp4FieldAddressMask)|(uint32(value)<<RegisterAddrendp4FieldAddressShift))
}

const (
	RegisterAddrendp4FieldEndpointShift = 16
	RegisterAddrendp4FieldEndpointMask  = 0xf0000
)

// GetEndpoint Endpoint number of the interrupt endpoint
func (r *RegisterAddrendp4Type) GetEndpoint() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp4FieldEndpointMask) >> RegisterAddrendp4FieldEndpointShift)
}

// SetEndpoint Endpoint number of the interrupt endpoint
func (r *RegisterAddrendp4Type) SetEndpoint(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp4FieldEndpointMask)|(uint32(value)<<RegisterAddrendp4FieldEndpointShift))
}

const (
	RegisterAddrendp4FieldIntepdirShift = 25
	RegisterAddrendp4FieldIntepdirMask  = 0x2000000
)

// GetIntepdir Direction of the interrupt endpoint. In=0, Out=1
func (r *RegisterAddrendp4Type) GetIntepdir() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp4FieldIntepdirMask) != 0
}

// SetIntepdir Direction of the interrupt endpoint. In=0, Out=1
func (r *RegisterAddrendp4Type) SetIntepdir(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAddrendp4FieldIntepdirMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp4FieldIntepdirMask)
	}
}

const (
	RegisterAddrendp4FieldInteppreambleShift = 26
	RegisterAddrendp4FieldInteppreambleMask  = 0x4000000
)

// GetInteppreamble Interrupt EP requires preamble (is a low speed device on a full speed hub)
func (r *RegisterAddrendp4Type) GetInteppreamble() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp4FieldInteppreambleMask) != 0
}

// SetInteppreamble Interrupt EP requires preamble (is a low speed device on a full speed hub)
func (r *RegisterAddrendp4Type) SetInteppreamble(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAddrendp4FieldInteppreambleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp4FieldInteppreambleMask)
	}
}

// RegisterAddrendp5Type Interrupt endpoint 5. Only valid for HOST mode.
type RegisterAddrendp5Type uint32

func (r *RegisterAddrendp5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAddrendp5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAddrendp5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAddrendp5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAddrendp5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAddrendp5FieldAddressShift = 0
	RegisterAddrendp5FieldAddressMask  = 0x7f
)

// GetAddress Device address
func (r *RegisterAddrendp5Type) GetAddress() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp5FieldAddressMask) >> RegisterAddrendp5FieldAddressShift)
}

// SetAddress Device address
func (r *RegisterAddrendp5Type) SetAddress(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp5FieldAddressMask)|(uint32(value)<<RegisterAddrendp5FieldAddressShift))
}

const (
	RegisterAddrendp5FieldEndpointShift = 16
	RegisterAddrendp5FieldEndpointMask  = 0xf0000
)

// GetEndpoint Endpoint number of the interrupt endpoint
func (r *RegisterAddrendp5Type) GetEndpoint() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp5FieldEndpointMask) >> RegisterAddrendp5FieldEndpointShift)
}

// SetEndpoint Endpoint number of the interrupt endpoint
func (r *RegisterAddrendp5Type) SetEndpoint(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp5FieldEndpointMask)|(uint32(value)<<RegisterAddrendp5FieldEndpointShift))
}

const (
	RegisterAddrendp5FieldIntepdirShift = 25
	RegisterAddrendp5FieldIntepdirMask  = 0x2000000
)

// GetIntepdir Direction of the interrupt endpoint. In=0, Out=1
func (r *RegisterAddrendp5Type) GetIntepdir() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp5FieldIntepdirMask) != 0
}

// SetIntepdir Direction of the interrupt endpoint. In=0, Out=1
func (r *RegisterAddrendp5Type) SetIntepdir(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAddrendp5FieldIntepdirMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp5FieldIntepdirMask)
	}
}

const (
	RegisterAddrendp5FieldInteppreambleShift = 26
	RegisterAddrendp5FieldInteppreambleMask  = 0x4000000
)

// GetInteppreamble Interrupt EP requires preamble (is a low speed device on a full speed hub)
func (r *RegisterAddrendp5Type) GetInteppreamble() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp5FieldInteppreambleMask) != 0
}

// SetInteppreamble Interrupt EP requires preamble (is a low speed device on a full speed hub)
func (r *RegisterAddrendp5Type) SetInteppreamble(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAddrendp5FieldInteppreambleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp5FieldInteppreambleMask)
	}
}

// RegisterAddrendp6Type Interrupt endpoint 6. Only valid for HOST mode.
type RegisterAddrendp6Type uint32

func (r *RegisterAddrendp6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAddrendp6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAddrendp6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAddrendp6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAddrendp6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAddrendp6FieldAddressShift = 0
	RegisterAddrendp6FieldAddressMask  = 0x7f
)

// GetAddress Device address
func (r *RegisterAddrendp6Type) GetAddress() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp6FieldAddressMask) >> RegisterAddrendp6FieldAddressShift)
}

// SetAddress Device address
func (r *RegisterAddrendp6Type) SetAddress(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp6FieldAddressMask)|(uint32(value)<<RegisterAddrendp6FieldAddressShift))
}

const (
	RegisterAddrendp6FieldEndpointShift = 16
	RegisterAddrendp6FieldEndpointMask  = 0xf0000
)

// GetEndpoint Endpoint number of the interrupt endpoint
func (r *RegisterAddrendp6Type) GetEndpoint() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp6FieldEndpointMask) >> RegisterAddrendp6FieldEndpointShift)
}

// SetEndpoint Endpoint number of the interrupt endpoint
func (r *RegisterAddrendp6Type) SetEndpoint(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp6FieldEndpointMask)|(uint32(value)<<RegisterAddrendp6FieldEndpointShift))
}

const (
	RegisterAddrendp6FieldIntepdirShift = 25
	RegisterAddrendp6FieldIntepdirMask  = 0x2000000
)

// GetIntepdir Direction of the interrupt endpoint. In=0, Out=1
func (r *RegisterAddrendp6Type) GetIntepdir() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp6FieldIntepdirMask) != 0
}

// SetIntepdir Direction of the interrupt endpoint. In=0, Out=1
func (r *RegisterAddrendp6Type) SetIntepdir(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAddrendp6FieldIntepdirMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp6FieldIntepdirMask)
	}
}

const (
	RegisterAddrendp6FieldInteppreambleShift = 26
	RegisterAddrendp6FieldInteppreambleMask  = 0x4000000
)

// GetInteppreamble Interrupt EP requires preamble (is a low speed device on a full speed hub)
func (r *RegisterAddrendp6Type) GetInteppreamble() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp6FieldInteppreambleMask) != 0
}

// SetInteppreamble Interrupt EP requires preamble (is a low speed device on a full speed hub)
func (r *RegisterAddrendp6Type) SetInteppreamble(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAddrendp6FieldInteppreambleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp6FieldInteppreambleMask)
	}
}

// RegisterAddrendp7Type Interrupt endpoint 7. Only valid for HOST mode.
type RegisterAddrendp7Type uint32

func (r *RegisterAddrendp7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAddrendp7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAddrendp7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAddrendp7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAddrendp7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAddrendp7FieldAddressShift = 0
	RegisterAddrendp7FieldAddressMask  = 0x7f
)

// GetAddress Device address
func (r *RegisterAddrendp7Type) GetAddress() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp7FieldAddressMask) >> RegisterAddrendp7FieldAddressShift)
}

// SetAddress Device address
func (r *RegisterAddrendp7Type) SetAddress(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp7FieldAddressMask)|(uint32(value)<<RegisterAddrendp7FieldAddressShift))
}

const (
	RegisterAddrendp7FieldEndpointShift = 16
	RegisterAddrendp7FieldEndpointMask  = 0xf0000
)

// GetEndpoint Endpoint number of the interrupt endpoint
func (r *RegisterAddrendp7Type) GetEndpoint() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp7FieldEndpointMask) >> RegisterAddrendp7FieldEndpointShift)
}

// SetEndpoint Endpoint number of the interrupt endpoint
func (r *RegisterAddrendp7Type) SetEndpoint(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp7FieldEndpointMask)|(uint32(value)<<RegisterAddrendp7FieldEndpointShift))
}

const (
	RegisterAddrendp7FieldIntepdirShift = 25
	RegisterAddrendp7FieldIntepdirMask  = 0x2000000
)

// GetIntepdir Direction of the interrupt endpoint. In=0, Out=1
func (r *RegisterAddrendp7Type) GetIntepdir() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp7FieldIntepdirMask) != 0
}

// SetIntepdir Direction of the interrupt endpoint. In=0, Out=1
func (r *RegisterAddrendp7Type) SetIntepdir(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAddrendp7FieldIntepdirMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp7FieldIntepdirMask)
	}
}

const (
	RegisterAddrendp7FieldInteppreambleShift = 26
	RegisterAddrendp7FieldInteppreambleMask  = 0x4000000
)

// GetInteppreamble Interrupt EP requires preamble (is a low speed device on a full speed hub)
func (r *RegisterAddrendp7Type) GetInteppreamble() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp7FieldInteppreambleMask) != 0
}

// SetInteppreamble Interrupt EP requires preamble (is a low speed device on a full speed hub)
func (r *RegisterAddrendp7Type) SetInteppreamble(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAddrendp7FieldInteppreambleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp7FieldInteppreambleMask)
	}
}

// RegisterAddrendp8Type Interrupt endpoint 8. Only valid for HOST mode.
type RegisterAddrendp8Type uint32

func (r *RegisterAddrendp8Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAddrendp8Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAddrendp8Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAddrendp8Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAddrendp8Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAddrendp8FieldAddressShift = 0
	RegisterAddrendp8FieldAddressMask  = 0x7f
)

// GetAddress Device address
func (r *RegisterAddrendp8Type) GetAddress() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp8FieldAddressMask) >> RegisterAddrendp8FieldAddressShift)
}

// SetAddress Device address
func (r *RegisterAddrendp8Type) SetAddress(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp8FieldAddressMask)|(uint32(value)<<RegisterAddrendp8FieldAddressShift))
}

const (
	RegisterAddrendp8FieldEndpointShift = 16
	RegisterAddrendp8FieldEndpointMask  = 0xf0000
)

// GetEndpoint Endpoint number of the interrupt endpoint
func (r *RegisterAddrendp8Type) GetEndpoint() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp8FieldEndpointMask) >> RegisterAddrendp8FieldEndpointShift)
}

// SetEndpoint Endpoint number of the interrupt endpoint
func (r *RegisterAddrendp8Type) SetEndpoint(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp8FieldEndpointMask)|(uint32(value)<<RegisterAddrendp8FieldEndpointShift))
}

const (
	RegisterAddrendp8FieldIntepdirShift = 25
	RegisterAddrendp8FieldIntepdirMask  = 0x2000000
)

// GetIntepdir Direction of the interrupt endpoint. In=0, Out=1
func (r *RegisterAddrendp8Type) GetIntepdir() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp8FieldIntepdirMask) != 0
}

// SetIntepdir Direction of the interrupt endpoint. In=0, Out=1
func (r *RegisterAddrendp8Type) SetIntepdir(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAddrendp8FieldIntepdirMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp8FieldIntepdirMask)
	}
}

const (
	RegisterAddrendp8FieldInteppreambleShift = 26
	RegisterAddrendp8FieldInteppreambleMask  = 0x4000000
)

// GetInteppreamble Interrupt EP requires preamble (is a low speed device on a full speed hub)
func (r *RegisterAddrendp8Type) GetInteppreamble() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp8FieldInteppreambleMask) != 0
}

// SetInteppreamble Interrupt EP requires preamble (is a low speed device on a full speed hub)
func (r *RegisterAddrendp8Type) SetInteppreamble(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAddrendp8FieldInteppreambleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp8FieldInteppreambleMask)
	}
}

// RegisterAddrendp9Type Interrupt endpoint 9. Only valid for HOST mode.
type RegisterAddrendp9Type uint32

func (r *RegisterAddrendp9Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAddrendp9Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAddrendp9Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAddrendp9Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAddrendp9Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAddrendp9FieldAddressShift = 0
	RegisterAddrendp9FieldAddressMask  = 0x7f
)

// GetAddress Device address
func (r *RegisterAddrendp9Type) GetAddress() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp9FieldAddressMask) >> RegisterAddrendp9FieldAddressShift)
}

// SetAddress Device address
func (r *RegisterAddrendp9Type) SetAddress(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp9FieldAddressMask)|(uint32(value)<<RegisterAddrendp9FieldAddressShift))
}

const (
	RegisterAddrendp9FieldEndpointShift = 16
	RegisterAddrendp9FieldEndpointMask  = 0xf0000
)

// GetEndpoint Endpoint number of the interrupt endpoint
func (r *RegisterAddrendp9Type) GetEndpoint() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp9FieldEndpointMask) >> RegisterAddrendp9FieldEndpointShift)
}

// SetEndpoint Endpoint number of the interrupt endpoint
func (r *RegisterAddrendp9Type) SetEndpoint(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp9FieldEndpointMask)|(uint32(value)<<RegisterAddrendp9FieldEndpointShift))
}

const (
	RegisterAddrendp9FieldIntepdirShift = 25
	RegisterAddrendp9FieldIntepdirMask  = 0x2000000
)

// GetIntepdir Direction of the interrupt endpoint. In=0, Out=1
func (r *RegisterAddrendp9Type) GetIntepdir() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp9FieldIntepdirMask) != 0
}

// SetIntepdir Direction of the interrupt endpoint. In=0, Out=1
func (r *RegisterAddrendp9Type) SetIntepdir(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAddrendp9FieldIntepdirMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp9FieldIntepdirMask)
	}
}

const (
	RegisterAddrendp9FieldInteppreambleShift = 26
	RegisterAddrendp9FieldInteppreambleMask  = 0x4000000
)

// GetInteppreamble Interrupt EP requires preamble (is a low speed device on a full speed hub)
func (r *RegisterAddrendp9Type) GetInteppreamble() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp9FieldInteppreambleMask) != 0
}

// SetInteppreamble Interrupt EP requires preamble (is a low speed device on a full speed hub)
func (r *RegisterAddrendp9Type) SetInteppreamble(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAddrendp9FieldInteppreambleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp9FieldInteppreambleMask)
	}
}

// RegisterAddrendp10Type Interrupt endpoint 10. Only valid for HOST mode.
type RegisterAddrendp10Type uint32

func (r *RegisterAddrendp10Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAddrendp10Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAddrendp10Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAddrendp10Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAddrendp10Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAddrendp10FieldAddressShift = 0
	RegisterAddrendp10FieldAddressMask  = 0x7f
)

// GetAddress Device address
func (r *RegisterAddrendp10Type) GetAddress() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp10FieldAddressMask) >> RegisterAddrendp10FieldAddressShift)
}

// SetAddress Device address
func (r *RegisterAddrendp10Type) SetAddress(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp10FieldAddressMask)|(uint32(value)<<RegisterAddrendp10FieldAddressShift))
}

const (
	RegisterAddrendp10FieldEndpointShift = 16
	RegisterAddrendp10FieldEndpointMask  = 0xf0000
)

// GetEndpoint Endpoint number of the interrupt endpoint
func (r *RegisterAddrendp10Type) GetEndpoint() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp10FieldEndpointMask) >> RegisterAddrendp10FieldEndpointShift)
}

// SetEndpoint Endpoint number of the interrupt endpoint
func (r *RegisterAddrendp10Type) SetEndpoint(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp10FieldEndpointMask)|(uint32(value)<<RegisterAddrendp10FieldEndpointShift))
}

const (
	RegisterAddrendp10FieldIntepdirShift = 25
	RegisterAddrendp10FieldIntepdirMask  = 0x2000000
)

// GetIntepdir Direction of the interrupt endpoint. In=0, Out=1
func (r *RegisterAddrendp10Type) GetIntepdir() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp10FieldIntepdirMask) != 0
}

// SetIntepdir Direction of the interrupt endpoint. In=0, Out=1
func (r *RegisterAddrendp10Type) SetIntepdir(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAddrendp10FieldIntepdirMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp10FieldIntepdirMask)
	}
}

const (
	RegisterAddrendp10FieldInteppreambleShift = 26
	RegisterAddrendp10FieldInteppreambleMask  = 0x4000000
)

// GetInteppreamble Interrupt EP requires preamble (is a low speed device on a full speed hub)
func (r *RegisterAddrendp10Type) GetInteppreamble() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp10FieldInteppreambleMask) != 0
}

// SetInteppreamble Interrupt EP requires preamble (is a low speed device on a full speed hub)
func (r *RegisterAddrendp10Type) SetInteppreamble(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAddrendp10FieldInteppreambleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp10FieldInteppreambleMask)
	}
}

// RegisterAddrendp11Type Interrupt endpoint 11. Only valid for HOST mode.
type RegisterAddrendp11Type uint32

func (r *RegisterAddrendp11Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAddrendp11Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAddrendp11Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAddrendp11Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAddrendp11Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAddrendp11FieldAddressShift = 0
	RegisterAddrendp11FieldAddressMask  = 0x7f
)

// GetAddress Device address
func (r *RegisterAddrendp11Type) GetAddress() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp11FieldAddressMask) >> RegisterAddrendp11FieldAddressShift)
}

// SetAddress Device address
func (r *RegisterAddrendp11Type) SetAddress(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp11FieldAddressMask)|(uint32(value)<<RegisterAddrendp11FieldAddressShift))
}

const (
	RegisterAddrendp11FieldEndpointShift = 16
	RegisterAddrendp11FieldEndpointMask  = 0xf0000
)

// GetEndpoint Endpoint number of the interrupt endpoint
func (r *RegisterAddrendp11Type) GetEndpoint() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp11FieldEndpointMask) >> RegisterAddrendp11FieldEndpointShift)
}

// SetEndpoint Endpoint number of the interrupt endpoint
func (r *RegisterAddrendp11Type) SetEndpoint(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp11FieldEndpointMask)|(uint32(value)<<RegisterAddrendp11FieldEndpointShift))
}

const (
	RegisterAddrendp11FieldIntepdirShift = 25
	RegisterAddrendp11FieldIntepdirMask  = 0x2000000
)

// GetIntepdir Direction of the interrupt endpoint. In=0, Out=1
func (r *RegisterAddrendp11Type) GetIntepdir() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp11FieldIntepdirMask) != 0
}

// SetIntepdir Direction of the interrupt endpoint. In=0, Out=1
func (r *RegisterAddrendp11Type) SetIntepdir(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAddrendp11FieldIntepdirMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp11FieldIntepdirMask)
	}
}

const (
	RegisterAddrendp11FieldInteppreambleShift = 26
	RegisterAddrendp11FieldInteppreambleMask  = 0x4000000
)

// GetInteppreamble Interrupt EP requires preamble (is a low speed device on a full speed hub)
func (r *RegisterAddrendp11Type) GetInteppreamble() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp11FieldInteppreambleMask) != 0
}

// SetInteppreamble Interrupt EP requires preamble (is a low speed device on a full speed hub)
func (r *RegisterAddrendp11Type) SetInteppreamble(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAddrendp11FieldInteppreambleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp11FieldInteppreambleMask)
	}
}

// RegisterAddrendp12Type Interrupt endpoint 12. Only valid for HOST mode.
type RegisterAddrendp12Type uint32

func (r *RegisterAddrendp12Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAddrendp12Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAddrendp12Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAddrendp12Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAddrendp12Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAddrendp12FieldAddressShift = 0
	RegisterAddrendp12FieldAddressMask  = 0x7f
)

// GetAddress Device address
func (r *RegisterAddrendp12Type) GetAddress() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp12FieldAddressMask) >> RegisterAddrendp12FieldAddressShift)
}

// SetAddress Device address
func (r *RegisterAddrendp12Type) SetAddress(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp12FieldAddressMask)|(uint32(value)<<RegisterAddrendp12FieldAddressShift))
}

const (
	RegisterAddrendp12FieldEndpointShift = 16
	RegisterAddrendp12FieldEndpointMask  = 0xf0000
)

// GetEndpoint Endpoint number of the interrupt endpoint
func (r *RegisterAddrendp12Type) GetEndpoint() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp12FieldEndpointMask) >> RegisterAddrendp12FieldEndpointShift)
}

// SetEndpoint Endpoint number of the interrupt endpoint
func (r *RegisterAddrendp12Type) SetEndpoint(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp12FieldEndpointMask)|(uint32(value)<<RegisterAddrendp12FieldEndpointShift))
}

const (
	RegisterAddrendp12FieldIntepdirShift = 25
	RegisterAddrendp12FieldIntepdirMask  = 0x2000000
)

// GetIntepdir Direction of the interrupt endpoint. In=0, Out=1
func (r *RegisterAddrendp12Type) GetIntepdir() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp12FieldIntepdirMask) != 0
}

// SetIntepdir Direction of the interrupt endpoint. In=0, Out=1
func (r *RegisterAddrendp12Type) SetIntepdir(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAddrendp12FieldIntepdirMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp12FieldIntepdirMask)
	}
}

const (
	RegisterAddrendp12FieldInteppreambleShift = 26
	RegisterAddrendp12FieldInteppreambleMask  = 0x4000000
)

// GetInteppreamble Interrupt EP requires preamble (is a low speed device on a full speed hub)
func (r *RegisterAddrendp12Type) GetInteppreamble() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp12FieldInteppreambleMask) != 0
}

// SetInteppreamble Interrupt EP requires preamble (is a low speed device on a full speed hub)
func (r *RegisterAddrendp12Type) SetInteppreamble(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAddrendp12FieldInteppreambleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp12FieldInteppreambleMask)
	}
}

// RegisterAddrendp13Type Interrupt endpoint 13. Only valid for HOST mode.
type RegisterAddrendp13Type uint32

func (r *RegisterAddrendp13Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAddrendp13Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAddrendp13Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAddrendp13Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAddrendp13Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAddrendp13FieldAddressShift = 0
	RegisterAddrendp13FieldAddressMask  = 0x7f
)

// GetAddress Device address
func (r *RegisterAddrendp13Type) GetAddress() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp13FieldAddressMask) >> RegisterAddrendp13FieldAddressShift)
}

// SetAddress Device address
func (r *RegisterAddrendp13Type) SetAddress(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp13FieldAddressMask)|(uint32(value)<<RegisterAddrendp13FieldAddressShift))
}

const (
	RegisterAddrendp13FieldEndpointShift = 16
	RegisterAddrendp13FieldEndpointMask  = 0xf0000
)

// GetEndpoint Endpoint number of the interrupt endpoint
func (r *RegisterAddrendp13Type) GetEndpoint() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp13FieldEndpointMask) >> RegisterAddrendp13FieldEndpointShift)
}

// SetEndpoint Endpoint number of the interrupt endpoint
func (r *RegisterAddrendp13Type) SetEndpoint(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp13FieldEndpointMask)|(uint32(value)<<RegisterAddrendp13FieldEndpointShift))
}

const (
	RegisterAddrendp13FieldIntepdirShift = 25
	RegisterAddrendp13FieldIntepdirMask  = 0x2000000
)

// GetIntepdir Direction of the interrupt endpoint. In=0, Out=1
func (r *RegisterAddrendp13Type) GetIntepdir() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp13FieldIntepdirMask) != 0
}

// SetIntepdir Direction of the interrupt endpoint. In=0, Out=1
func (r *RegisterAddrendp13Type) SetIntepdir(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAddrendp13FieldIntepdirMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp13FieldIntepdirMask)
	}
}

const (
	RegisterAddrendp13FieldInteppreambleShift = 26
	RegisterAddrendp13FieldInteppreambleMask  = 0x4000000
)

// GetInteppreamble Interrupt EP requires preamble (is a low speed device on a full speed hub)
func (r *RegisterAddrendp13Type) GetInteppreamble() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp13FieldInteppreambleMask) != 0
}

// SetInteppreamble Interrupt EP requires preamble (is a low speed device on a full speed hub)
func (r *RegisterAddrendp13Type) SetInteppreamble(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAddrendp13FieldInteppreambleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp13FieldInteppreambleMask)
	}
}

// RegisterAddrendp14Type Interrupt endpoint 14. Only valid for HOST mode.
type RegisterAddrendp14Type uint32

func (r *RegisterAddrendp14Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAddrendp14Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAddrendp14Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAddrendp14Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAddrendp14Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAddrendp14FieldAddressShift = 0
	RegisterAddrendp14FieldAddressMask  = 0x7f
)

// GetAddress Device address
func (r *RegisterAddrendp14Type) GetAddress() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp14FieldAddressMask) >> RegisterAddrendp14FieldAddressShift)
}

// SetAddress Device address
func (r *RegisterAddrendp14Type) SetAddress(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp14FieldAddressMask)|(uint32(value)<<RegisterAddrendp14FieldAddressShift))
}

const (
	RegisterAddrendp14FieldEndpointShift = 16
	RegisterAddrendp14FieldEndpointMask  = 0xf0000
)

// GetEndpoint Endpoint number of the interrupt endpoint
func (r *RegisterAddrendp14Type) GetEndpoint() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp14FieldEndpointMask) >> RegisterAddrendp14FieldEndpointShift)
}

// SetEndpoint Endpoint number of the interrupt endpoint
func (r *RegisterAddrendp14Type) SetEndpoint(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp14FieldEndpointMask)|(uint32(value)<<RegisterAddrendp14FieldEndpointShift))
}

const (
	RegisterAddrendp14FieldIntepdirShift = 25
	RegisterAddrendp14FieldIntepdirMask  = 0x2000000
)

// GetIntepdir Direction of the interrupt endpoint. In=0, Out=1
func (r *RegisterAddrendp14Type) GetIntepdir() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp14FieldIntepdirMask) != 0
}

// SetIntepdir Direction of the interrupt endpoint. In=0, Out=1
func (r *RegisterAddrendp14Type) SetIntepdir(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAddrendp14FieldIntepdirMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp14FieldIntepdirMask)
	}
}

const (
	RegisterAddrendp14FieldInteppreambleShift = 26
	RegisterAddrendp14FieldInteppreambleMask  = 0x4000000
)

// GetInteppreamble Interrupt EP requires preamble (is a low speed device on a full speed hub)
func (r *RegisterAddrendp14Type) GetInteppreamble() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp14FieldInteppreambleMask) != 0
}

// SetInteppreamble Interrupt EP requires preamble (is a low speed device on a full speed hub)
func (r *RegisterAddrendp14Type) SetInteppreamble(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAddrendp14FieldInteppreambleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp14FieldInteppreambleMask)
	}
}

// RegisterAddrendp15Type Interrupt endpoint 15. Only valid for HOST mode.
type RegisterAddrendp15Type uint32

func (r *RegisterAddrendp15Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAddrendp15Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAddrendp15Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAddrendp15Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAddrendp15Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAddrendp15FieldAddressShift = 0
	RegisterAddrendp15FieldAddressMask  = 0x7f
)

// GetAddress Device address
func (r *RegisterAddrendp15Type) GetAddress() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp15FieldAddressMask) >> RegisterAddrendp15FieldAddressShift)
}

// SetAddress Device address
func (r *RegisterAddrendp15Type) SetAddress(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp15FieldAddressMask)|(uint32(value)<<RegisterAddrendp15FieldAddressShift))
}

const (
	RegisterAddrendp15FieldEndpointShift = 16
	RegisterAddrendp15FieldEndpointMask  = 0xf0000
)

// GetEndpoint Endpoint number of the interrupt endpoint
func (r *RegisterAddrendp15Type) GetEndpoint() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp15FieldEndpointMask) >> RegisterAddrendp15FieldEndpointShift)
}

// SetEndpoint Endpoint number of the interrupt endpoint
func (r *RegisterAddrendp15Type) SetEndpoint(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp15FieldEndpointMask)|(uint32(value)<<RegisterAddrendp15FieldEndpointShift))
}

const (
	RegisterAddrendp15FieldIntepdirShift = 25
	RegisterAddrendp15FieldIntepdirMask  = 0x2000000
)

// GetIntepdir Direction of the interrupt endpoint. In=0, Out=1
func (r *RegisterAddrendp15Type) GetIntepdir() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp15FieldIntepdirMask) != 0
}

// SetIntepdir Direction of the interrupt endpoint. In=0, Out=1
func (r *RegisterAddrendp15Type) SetIntepdir(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAddrendp15FieldIntepdirMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp15FieldIntepdirMask)
	}
}

const (
	RegisterAddrendp15FieldInteppreambleShift = 26
	RegisterAddrendp15FieldInteppreambleMask  = 0x4000000
)

// GetInteppreamble Interrupt EP requires preamble (is a low speed device on a full speed hub)
func (r *RegisterAddrendp15Type) GetInteppreamble() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAddrendp15FieldInteppreambleMask) != 0
}

// SetInteppreamble Interrupt EP requires preamble (is a low speed device on a full speed hub)
func (r *RegisterAddrendp15Type) SetInteppreamble(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAddrendp15FieldInteppreambleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAddrendp15FieldInteppreambleMask)
	}
}

// RegisterMainctrlType Main control register
type RegisterMainctrlType uint32

func (r *RegisterMainctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMainctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMainctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMainctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMainctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMainctrlFieldControllerenShift = 0
	RegisterMainctrlFieldControllerenMask  = 0x1
)

// GetControlleren Enable controller
func (r *RegisterMainctrlType) GetControlleren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMainctrlFieldControllerenMask) != 0
}

// SetControlleren Enable controller
func (r *RegisterMainctrlType) SetControlleren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMainctrlFieldControllerenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMainctrlFieldControllerenMask)
	}
}

const (
	RegisterMainctrlFieldHostndeviceShift = 1
	RegisterMainctrlFieldHostndeviceMask  = 0x2
)

// GetHostndevice Device mode = 0, Host mode = 1
func (r *RegisterMainctrlType) GetHostndevice() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMainctrlFieldHostndeviceMask) != 0
}

// SetHostndevice Device mode = 0, Host mode = 1
func (r *RegisterMainctrlType) SetHostndevice(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMainctrlFieldHostndeviceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMainctrlFieldHostndeviceMask)
	}
}

const (
	RegisterMainctrlFieldPhyisoShift = 2
	RegisterMainctrlFieldPhyisoMask  = 0x4
)

// GetPhyiso Isolates USB phy after controller power-up Remove isolation once software has configured the controller Not isolated = 0, Isolated = 1
func (r *RegisterMainctrlType) GetPhyiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMainctrlFieldPhyisoMask) != 0
}

// SetPhyiso Isolates USB phy after controller power-up Remove isolation once software has configured the controller Not isolated = 0, Isolated = 1
func (r *RegisterMainctrlType) SetPhyiso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMainctrlFieldPhyisoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMainctrlFieldPhyisoMask)
	}
}

const (
	RegisterMainctrlFieldSimtimingShift = 31
	RegisterMainctrlFieldSimtimingMask  = 0x80000000
)

// GetSimtiming Reduced timings for simulation
func (r *RegisterMainctrlType) GetSimtiming() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMainctrlFieldSimtimingMask) != 0
}

// SetSimtiming Reduced timings for simulation
func (r *RegisterMainctrlType) SetSimtiming(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMainctrlFieldSimtimingMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMainctrlFieldSimtimingMask)
	}
}

// RegisterSofwrType Set the SOF (Start of Frame) frame number in the host controller. The SOF packet is sent every 1ms and the host will increment the frame number by 1 each time.
type RegisterSofwrType uint32

func (r *RegisterSofwrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSofwrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSofwrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSofwrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSofwrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSofwrFieldCountShift = 0
	RegisterSofwrFieldCountMask  = 0x7ff
)

func (r *RegisterSofwrType) SetCount(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSofwrFieldCountMask)|(uint32(value)<<RegisterSofwrFieldCountShift))
}

// RegisterSofrdType Read the last SOF (Start of Frame) frame number seen. In device mode the last SOF received from the host. In host mode the last SOF sent by the host.
type RegisterSofrdType uint32

func (r *RegisterSofrdType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSofrdType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSofrdType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSofrdType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSofrdType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSofrdFieldCountShift = 0
	RegisterSofrdFieldCountMask  = 0x7ff
)

func (r *RegisterSofrdType) GetCount() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSofrdFieldCountMask) >> RegisterSofrdFieldCountShift)
}

// RegisterSiectrlType SIE control register
type RegisterSiectrlType uint32

func (r *RegisterSiectrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSiectrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSiectrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSiectrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSiectrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSiectrlFieldStarttransShift = 0
	RegisterSiectrlFieldStarttransMask  = 0x1
)

// GetStarttrans Host: Start transaction
func (r *RegisterSiectrlType) GetStarttrans() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSiectrlFieldStarttransMask) != 0
}

// SetStarttrans Host: Start transaction
func (r *RegisterSiectrlType) SetStarttrans(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSiectrlFieldStarttransMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSiectrlFieldStarttransMask)
	}
}

const (
	RegisterSiectrlFieldSendsetupShift = 1
	RegisterSiectrlFieldSendsetupMask  = 0x2
)

// GetSendsetup Host: Send Setup packet
func (r *RegisterSiectrlType) GetSendsetup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSiectrlFieldSendsetupMask) != 0
}

// SetSendsetup Host: Send Setup packet
func (r *RegisterSiectrlType) SetSendsetup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSiectrlFieldSendsetupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSiectrlFieldSendsetupMask)
	}
}

const (
	RegisterSiectrlFieldSenddataShift = 2
	RegisterSiectrlFieldSenddataMask  = 0x4
)

// GetSenddata Host: Send transaction (OUT from host)
func (r *RegisterSiectrlType) GetSenddata() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSiectrlFieldSenddataMask) != 0
}

// SetSenddata Host: Send transaction (OUT from host)
func (r *RegisterSiectrlType) SetSenddata(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSiectrlFieldSenddataMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSiectrlFieldSenddataMask)
	}
}

const (
	RegisterSiectrlFieldReceivedataShift = 3
	RegisterSiectrlFieldReceivedataMask  = 0x8
)

// GetReceivedata Host: Receive transaction (IN to host)
func (r *RegisterSiectrlType) GetReceivedata() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSiectrlFieldReceivedataMask) != 0
}

// SetReceivedata Host: Receive transaction (IN to host)
func (r *RegisterSiectrlType) SetReceivedata(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSiectrlFieldReceivedataMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSiectrlFieldReceivedataMask)
	}
}

const (
	RegisterSiectrlFieldStoptransShift = 4
	RegisterSiectrlFieldStoptransMask  = 0x10
)

// GetStoptrans Host: Stop transaction
func (r *RegisterSiectrlType) GetStoptrans() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSiectrlFieldStoptransMask) != 0
}

// SetStoptrans Host: Stop transaction
func (r *RegisterSiectrlType) SetStoptrans(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSiectrlFieldStoptransMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSiectrlFieldStoptransMask)
	}
}

const (
	RegisterSiectrlFieldPreambleenShift = 6
	RegisterSiectrlFieldPreambleenMask  = 0x40
)

// GetPreambleen Host: Preable enable for LS device on FS hub
func (r *RegisterSiectrlType) GetPreambleen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSiectrlFieldPreambleenMask) != 0
}

// SetPreambleen Host: Preable enable for LS device on FS hub
func (r *RegisterSiectrlType) SetPreambleen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSiectrlFieldPreambleenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSiectrlFieldPreambleenMask)
	}
}

const (
	RegisterSiectrlFieldSofsyncShift = 8
	RegisterSiectrlFieldSofsyncMask  = 0x100
)

// GetSofsync Host: Delay packet(s) until after SOF
func (r *RegisterSiectrlType) GetSofsync() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSiectrlFieldSofsyncMask) != 0
}

// SetSofsync Host: Delay packet(s) until after SOF
func (r *RegisterSiectrlType) SetSofsync(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSiectrlFieldSofsyncMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSiectrlFieldSofsyncMask)
	}
}

const (
	RegisterSiectrlFieldSofenShift = 9
	RegisterSiectrlFieldSofenMask  = 0x200
)

// GetSofen Host: Enable SOF generation (for full speed bus)
func (r *RegisterSiectrlType) GetSofen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSiectrlFieldSofenMask) != 0
}

// SetSofen Host: Enable SOF generation (for full speed bus)
func (r *RegisterSiectrlType) SetSofen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSiectrlFieldSofenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSiectrlFieldSofenMask)
	}
}

const (
	RegisterSiectrlFieldKeepaliveenShift = 10
	RegisterSiectrlFieldKeepaliveenMask  = 0x400
)

// GetKeepaliveen Host: Enable keep alive packet (for low speed bus)
func (r *RegisterSiectrlType) GetKeepaliveen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSiectrlFieldKeepaliveenMask) != 0
}

// SetKeepaliveen Host: Enable keep alive packet (for low speed bus)
func (r *RegisterSiectrlType) SetKeepaliveen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSiectrlFieldKeepaliveenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSiectrlFieldKeepaliveenMask)
	}
}

const (
	RegisterSiectrlFieldVbusenShift = 11
	RegisterSiectrlFieldVbusenMask  = 0x800
)

// GetVbusen Host: Enable VBUS
func (r *RegisterSiectrlType) GetVbusen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSiectrlFieldVbusenMask) != 0
}

// SetVbusen Host: Enable VBUS
func (r *RegisterSiectrlType) SetVbusen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSiectrlFieldVbusenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSiectrlFieldVbusenMask)
	}
}

const (
	RegisterSiectrlFieldResumeShift = 12
	RegisterSiectrlFieldResumeMask  = 0x1000
)

// GetResume Device: Remote wakeup. Device can initiate its own resume after suspend.
func (r *RegisterSiectrlType) GetResume() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSiectrlFieldResumeMask) != 0
}

// SetResume Device: Remote wakeup. Device can initiate its own resume after suspend.
func (r *RegisterSiectrlType) SetResume(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSiectrlFieldResumeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSiectrlFieldResumeMask)
	}
}

const (
	RegisterSiectrlFieldResetbusShift = 13
	RegisterSiectrlFieldResetbusMask  = 0x2000
)

// GetResetbus Host: Reset bus
func (r *RegisterSiectrlType) GetResetbus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSiectrlFieldResetbusMask) != 0
}

// SetResetbus Host: Reset bus
func (r *RegisterSiectrlType) SetResetbus(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSiectrlFieldResetbusMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSiectrlFieldResetbusMask)
	}
}

const (
	RegisterSiectrlFieldPulldownenShift = 15
	RegisterSiectrlFieldPulldownenMask  = 0x8000
)

// GetPulldownen Host: Enable pull down resistors
func (r *RegisterSiectrlType) GetPulldownen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSiectrlFieldPulldownenMask) != 0
}

// SetPulldownen Host: Enable pull down resistors
func (r *RegisterSiectrlType) SetPulldownen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSiectrlFieldPulldownenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSiectrlFieldPulldownenMask)
	}
}

const (
	RegisterSiectrlFieldPullupenShift = 16
	RegisterSiectrlFieldPullupenMask  = 0x10000
)

// GetPullupen Device: Enable pull up resistor
func (r *RegisterSiectrlType) GetPullupen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSiectrlFieldPullupenMask) != 0
}

// SetPullupen Device: Enable pull up resistor
func (r *RegisterSiectrlType) SetPullupen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSiectrlFieldPullupenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSiectrlFieldPullupenMask)
	}
}

const (
	RegisterSiectrlFieldRpuoptShift = 17
	RegisterSiectrlFieldRpuoptMask  = 0x20000
)

// GetRpuopt Device: Pull-up strength (0=1K2, 1=2k3)
func (r *RegisterSiectrlType) GetRpuopt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSiectrlFieldRpuoptMask) != 0
}

// SetRpuopt Device: Pull-up strength (0=1K2, 1=2k3)
func (r *RegisterSiectrlType) SetRpuopt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSiectrlFieldRpuoptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSiectrlFieldRpuoptMask)
	}
}

const (
	RegisterSiectrlFieldTransceiverpdShift = 18
	RegisterSiectrlFieldTransceiverpdMask  = 0x40000
)

// GetTransceiverpd Power down bus transceiver
func (r *RegisterSiectrlType) GetTransceiverpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSiectrlFieldTransceiverpdMask) != 0
}

// SetTransceiverpd Power down bus transceiver
func (r *RegisterSiectrlType) SetTransceiverpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSiectrlFieldTransceiverpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSiectrlFieldTransceiverpdMask)
	}
}

const (
	RegisterSiectrlFieldEp0stoponshortpacketShift = 19
	RegisterSiectrlFieldEp0stoponshortpacketMask  = 0x80000
)

// GetEp0stoponshortpacket Device: Stop EP0 on a short packet.
func (r *RegisterSiectrlType) GetEp0stoponshortpacket() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSiectrlFieldEp0stoponshortpacketMask) != 0
}

// SetEp0stoponshortpacket Device: Stop EP0 on a short packet.
func (r *RegisterSiectrlType) SetEp0stoponshortpacket(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSiectrlFieldEp0stoponshortpacketMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSiectrlFieldEp0stoponshortpacketMask)
	}
}

const (
	RegisterSiectrlFieldDirectdmShift = 24
	RegisterSiectrlFieldDirectdmMask  = 0x1000000
)

// GetDirectdm Direct control of DM
func (r *RegisterSiectrlType) GetDirectdm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSiectrlFieldDirectdmMask) != 0
}

// SetDirectdm Direct control of DM
func (r *RegisterSiectrlType) SetDirectdm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSiectrlFieldDirectdmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSiectrlFieldDirectdmMask)
	}
}

const (
	RegisterSiectrlFieldDirectdpShift = 25
	RegisterSiectrlFieldDirectdpMask  = 0x2000000
)

// GetDirectdp Direct control of DP
func (r *RegisterSiectrlType) GetDirectdp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSiectrlFieldDirectdpMask) != 0
}

// SetDirectdp Direct control of DP
func (r *RegisterSiectrlType) SetDirectdp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSiectrlFieldDirectdpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSiectrlFieldDirectdpMask)
	}
}

const (
	RegisterSiectrlFieldDirectenShift = 26
	RegisterSiectrlFieldDirectenMask  = 0x4000000
)

// GetDirecten Direct bus drive enable
func (r *RegisterSiectrlType) GetDirecten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSiectrlFieldDirectenMask) != 0
}

// SetDirecten Direct bus drive enable
func (r *RegisterSiectrlType) SetDirecten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSiectrlFieldDirectenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSiectrlFieldDirectenMask)
	}
}

const (
	RegisterSiectrlFieldEp0intnakShift = 27
	RegisterSiectrlFieldEp0intnakMask  = 0x8000000
)

// GetEp0intnak Device: Set bit in EP_STATUS_STALL_NAK when EP0 sends a NAK
func (r *RegisterSiectrlType) GetEp0intnak() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSiectrlFieldEp0intnakMask) != 0
}

// SetEp0intnak Device: Set bit in EP_STATUS_STALL_NAK when EP0 sends a NAK
func (r *RegisterSiectrlType) SetEp0intnak(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSiectrlFieldEp0intnakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSiectrlFieldEp0intnakMask)
	}
}

const (
	RegisterSiectrlFieldEp0int2bufShift = 28
	RegisterSiectrlFieldEp0int2bufMask  = 0x10000000
)

// GetEp0int2buf Device: Set bit in BUFF_STATUS for every 2 buffers completed on EP0
func (r *RegisterSiectrlType) GetEp0int2buf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSiectrlFieldEp0int2bufMask) != 0
}

// SetEp0int2buf Device: Set bit in BUFF_STATUS for every 2 buffers completed on EP0
func (r *RegisterSiectrlType) SetEp0int2buf(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSiectrlFieldEp0int2bufMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSiectrlFieldEp0int2bufMask)
	}
}

const (
	RegisterSiectrlFieldEp0int1bufShift = 29
	RegisterSiectrlFieldEp0int1bufMask  = 0x20000000
)

// GetEp0int1buf Device: Set bit in BUFF_STATUS for every buffer completed on EP0
func (r *RegisterSiectrlType) GetEp0int1buf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSiectrlFieldEp0int1bufMask) != 0
}

// SetEp0int1buf Device: Set bit in BUFF_STATUS for every buffer completed on EP0
func (r *RegisterSiectrlType) SetEp0int1buf(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSiectrlFieldEp0int1bufMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSiectrlFieldEp0int1bufMask)
	}
}

const (
	RegisterSiectrlFieldEp0doublebufShift = 30
	RegisterSiectrlFieldEp0doublebufMask  = 0x40000000
)

// GetEp0doublebuf Device: EP0 single buffered = 0, double buffered = 1
func (r *RegisterSiectrlType) GetEp0doublebuf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSiectrlFieldEp0doublebufMask) != 0
}

// SetEp0doublebuf Device: EP0 single buffered = 0, double buffered = 1
func (r *RegisterSiectrlType) SetEp0doublebuf(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSiectrlFieldEp0doublebufMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSiectrlFieldEp0doublebufMask)
	}
}

const (
	RegisterSiectrlFieldEp0intstallShift = 31
	RegisterSiectrlFieldEp0intstallMask  = 0x80000000
)

// GetEp0intstall Device: Set bit in EP_STATUS_STALL_NAK when EP0 sends a STALL
func (r *RegisterSiectrlType) GetEp0intstall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSiectrlFieldEp0intstallMask) != 0
}

// SetEp0intstall Device: Set bit in EP_STATUS_STALL_NAK when EP0 sends a STALL
func (r *RegisterSiectrlType) SetEp0intstall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSiectrlFieldEp0intstallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSiectrlFieldEp0intstallMask)
	}
}

// RegisterSiestatusType SIE status register
type RegisterSiestatusType uint32

func (r *RegisterSiestatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSiestatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSiestatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSiestatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSiestatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSiestatusFieldVbusdetectedShift = 0
	RegisterSiestatusFieldVbusdetectedMask  = 0x1
)

// GetVbusdetected Device: VBUS Detected
func (r *RegisterSiestatusType) GetVbusdetected() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSiestatusFieldVbusdetectedMask) != 0
}

const (
	RegisterSiestatusFieldLinestateShift = 2
	RegisterSiestatusFieldLinestateMask  = 0xc
)

// GetLinestate USB bus line state
func (r *RegisterSiestatusType) GetLinestate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSiestatusFieldLinestateMask) >> RegisterSiestatusFieldLinestateShift)
}

const (
	RegisterSiestatusFieldSuspendedShift = 4
	RegisterSiestatusFieldSuspendedMask  = 0x10
)

// GetSuspended Bus in suspended state. Valid for device and host. Host and device will go into suspend if neither Keep Alive / SOF frames are enabled.
func (r *RegisterSiestatusType) GetSuspended() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSiestatusFieldSuspendedMask) != 0
}

const (
	RegisterSiestatusFieldSpeedShift = 8
	RegisterSiestatusFieldSpeedMask  = 0x300
)

// GetSpeed Host: device speed. Disconnected = 00, LS = 01, FS = 10
func (r *RegisterSiestatusType) GetSpeed() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSiestatusFieldSpeedMask) >> RegisterSiestatusFieldSpeedShift)
}

const (
	RegisterSiestatusFieldVbusovercurrShift = 10
	RegisterSiestatusFieldVbusovercurrMask  = 0x400
)

// GetVbusovercurr VBUS over current detected
func (r *RegisterSiestatusType) GetVbusovercurr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSiestatusFieldVbusovercurrMask) != 0
}

const (
	RegisterSiestatusFieldResumeShift = 11
	RegisterSiestatusFieldResumeMask  = 0x800
)

// GetResume Host: Device has initiated a remote resume. Device: host has initiated a resume.
func (r *RegisterSiestatusType) GetResume() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSiestatusFieldResumeMask) != 0
}

// SetResume Host: Device has initiated a remote resume. Device: host has initiated a resume.
func (r *RegisterSiestatusType) SetResume(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSiestatusFieldResumeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSiestatusFieldResumeMask)
	}
}

const (
	RegisterSiestatusFieldRxshortpacketShift = 12
	RegisterSiestatusFieldRxshortpacketMask  = 0x1000
)

// GetRxshortpacket Device or Host has received a short packet. This is when the data received is less than configured in the buffer control register. Device: If using double buffered mode on device the buffer select will not be toggled after writing status back to the buffer control register. This is to prevent any further transactions on that endpoint until the user has reset the buffer control registers. Host: the current transfer will be stopped early.
func (r *RegisterSiestatusType) GetRxshortpacket() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSiestatusFieldRxshortpacketMask) != 0
}

// SetRxshortpacket Device or Host has received a short packet. This is when the data received is less than configured in the buffer control register. Device: If using double buffered mode on device the buffer select will not be toggled after writing status back to the buffer control register. This is to prevent any further transactions on that endpoint until the user has reset the buffer control registers. Host: the current transfer will be stopped early.
func (r *RegisterSiestatusType) SetRxshortpacket(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSiestatusFieldRxshortpacketMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSiestatusFieldRxshortpacketMask)
	}
}

const (
	RegisterSiestatusFieldConnectedShift = 16
	RegisterSiestatusFieldConnectedMask  = 0x10000
)

// GetConnected Device: connected
func (r *RegisterSiestatusType) GetConnected() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSiestatusFieldConnectedMask) != 0
}

const (
	RegisterSiestatusFieldSetuprecShift = 17
	RegisterSiestatusFieldSetuprecMask  = 0x20000
)

// GetSetuprec Device: Setup packet received
func (r *RegisterSiestatusType) GetSetuprec() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSiestatusFieldSetuprecMask) != 0
}

// SetSetuprec Device: Setup packet received
func (r *RegisterSiestatusType) SetSetuprec(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSiestatusFieldSetuprecMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSiestatusFieldSetuprecMask)
	}
}

const (
	RegisterSiestatusFieldTranscompleteShift = 18
	RegisterSiestatusFieldTranscompleteMask  = 0x40000
)

// GetTranscomplete Transaction complete. Raised by device if: * An IN or OUT packet is sent with the `LAST_BUFF` bit set in the buffer control register Raised by host if: * A setup packet is sent when no data in or data out transaction follows * An IN packet is received and the `LAST_BUFF` bit is set in the buffer control register * An IN packet is received with zero length * An OUT packet is sent and the `LAST_BUFF` bit is set
func (r *RegisterSiestatusType) GetTranscomplete() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSiestatusFieldTranscompleteMask) != 0
}

// SetTranscomplete Transaction complete. Raised by device if: * An IN or OUT packet is sent with the `LAST_BUFF` bit set in the buffer control register Raised by host if: * A setup packet is sent when no data in or data out transaction follows * An IN packet is received and the `LAST_BUFF` bit is set in the buffer control register * An IN packet is received with zero length * An OUT packet is sent and the `LAST_BUFF` bit is set
func (r *RegisterSiestatusType) SetTranscomplete(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSiestatusFieldTranscompleteMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSiestatusFieldTranscompleteMask)
	}
}

const (
	RegisterSiestatusFieldBusresetShift = 19
	RegisterSiestatusFieldBusresetMask  = 0x80000
)

// GetBusreset Device: bus reset received
func (r *RegisterSiestatusType) GetBusreset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSiestatusFieldBusresetMask) != 0
}

// SetBusreset Device: bus reset received
func (r *RegisterSiestatusType) SetBusreset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSiestatusFieldBusresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSiestatusFieldBusresetMask)
	}
}

const (
	RegisterSiestatusFieldEndpointerrorShift = 23
	RegisterSiestatusFieldEndpointerrorMask  = 0x800000
)

// GetEndpointerror An endpoint has encountered an error. Read the ep_rx_error and ep_tx_error registers to find out which endpoint had an error.
func (r *RegisterSiestatusType) GetEndpointerror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSiestatusFieldEndpointerrorMask) != 0
}

// SetEndpointerror An endpoint has encountered an error. Read the ep_rx_error and ep_tx_error registers to find out which endpoint had an error.
func (r *RegisterSiestatusType) SetEndpointerror(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSiestatusFieldEndpointerrorMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSiestatusFieldEndpointerrorMask)
	}
}

const (
	RegisterSiestatusFieldCrcerrorShift = 24
	RegisterSiestatusFieldCrcerrorMask  = 0x1000000
)

// GetCrcerror CRC Error. Raised by the Serial RX engine.
func (r *RegisterSiestatusType) GetCrcerror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSiestatusFieldCrcerrorMask) != 0
}

// SetCrcerror CRC Error. Raised by the Serial RX engine.
func (r *RegisterSiestatusType) SetCrcerror(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSiestatusFieldCrcerrorMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSiestatusFieldCrcerrorMask)
	}
}

const (
	RegisterSiestatusFieldBitstufferrorShift = 25
	RegisterSiestatusFieldBitstufferrorMask  = 0x2000000
)

// GetBitstufferror Bit Stuff Error. Raised by the Serial RX engine.
func (r *RegisterSiestatusType) GetBitstufferror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSiestatusFieldBitstufferrorMask) != 0
}

// SetBitstufferror Bit Stuff Error. Raised by the Serial RX engine.
func (r *RegisterSiestatusType) SetBitstufferror(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSiestatusFieldBitstufferrorMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSiestatusFieldBitstufferrorMask)
	}
}

const (
	RegisterSiestatusFieldRxoverflowShift = 26
	RegisterSiestatusFieldRxoverflowMask  = 0x4000000
)

// GetRxoverflow RX overflow is raised by the Serial RX engine if the incoming data is too fast.
func (r *RegisterSiestatusType) GetRxoverflow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSiestatusFieldRxoverflowMask) != 0
}

// SetRxoverflow RX overflow is raised by the Serial RX engine if the incoming data is too fast.
func (r *RegisterSiestatusType) SetRxoverflow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSiestatusFieldRxoverflowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSiestatusFieldRxoverflowMask)
	}
}

const (
	RegisterSiestatusFieldRxtimeoutShift = 27
	RegisterSiestatusFieldRxtimeoutMask  = 0x8000000
)

// GetRxtimeout RX timeout is raised by both the host and device if an ACK is not received in the maximum time specified by the USB spec.
func (r *RegisterSiestatusType) GetRxtimeout() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSiestatusFieldRxtimeoutMask) != 0
}

// SetRxtimeout RX timeout is raised by both the host and device if an ACK is not received in the maximum time specified by the USB spec.
func (r *RegisterSiestatusType) SetRxtimeout(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSiestatusFieldRxtimeoutMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSiestatusFieldRxtimeoutMask)
	}
}

const (
	RegisterSiestatusFieldNakrecShift = 28
	RegisterSiestatusFieldNakrecMask  = 0x10000000
)

// GetNakrec Host: NAK received
func (r *RegisterSiestatusType) GetNakrec() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSiestatusFieldNakrecMask) != 0
}

// SetNakrec Host: NAK received
func (r *RegisterSiestatusType) SetNakrec(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSiestatusFieldNakrecMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSiestatusFieldNakrecMask)
	}
}

const (
	RegisterSiestatusFieldStallrecShift = 29
	RegisterSiestatusFieldStallrecMask  = 0x20000000
)

// GetStallrec Host: STALL received
func (r *RegisterSiestatusType) GetStallrec() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSiestatusFieldStallrecMask) != 0
}

// SetStallrec Host: STALL received
func (r *RegisterSiestatusType) SetStallrec(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSiestatusFieldStallrecMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSiestatusFieldStallrecMask)
	}
}

const (
	RegisterSiestatusFieldAckrecShift = 30
	RegisterSiestatusFieldAckrecMask  = 0x40000000
)

// GetAckrec ACK received. Raised by both host and device.
func (r *RegisterSiestatusType) GetAckrec() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSiestatusFieldAckrecMask) != 0
}

// SetAckrec ACK received. Raised by both host and device.
func (r *RegisterSiestatusType) SetAckrec(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSiestatusFieldAckrecMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSiestatusFieldAckrecMask)
	}
}

const (
	RegisterSiestatusFieldDataseqerrorShift = 31
	RegisterSiestatusFieldDataseqerrorMask  = 0x80000000
)

// GetDataseqerror Data Sequence Error. The device can raise a sequence error in the following conditions: * A SETUP packet is received followed by a DATA1 packet (data phase should always be DATA0) * An OUT packet is received from the host but doesn't match the data pid in the buffer control register read from DPSRAM The host can raise a data sequence error in the following conditions: * An IN packet from the device has the wrong data PID
func (r *RegisterSiestatusType) GetDataseqerror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSiestatusFieldDataseqerrorMask) != 0
}

// SetDataseqerror Data Sequence Error. The device can raise a sequence error in the following conditions: * A SETUP packet is received followed by a DATA1 packet (data phase should always be DATA0) * An OUT packet is received from the host but doesn't match the data pid in the buffer control register read from DPSRAM The host can raise a data sequence error in the following conditions: * An IN packet from the device has the wrong data PID
func (r *RegisterSiestatusType) SetDataseqerror(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSiestatusFieldDataseqerrorMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSiestatusFieldDataseqerrorMask)
	}
}

// RegisterIntepctrlType interrupt endpoint control register
type RegisterIntepctrlType uint32

func (r *RegisterIntepctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntepctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntepctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntepctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntepctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntepctrlFieldIntepactiveShift = 1
	RegisterIntepctrlFieldIntepactiveMask  = 0xfffe
)

// GetIntepactive Host: Enable interrupt endpoint 1 -> 15
func (r *RegisterIntepctrlType) GetIntepactive() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIntepctrlFieldIntepactiveMask) >> RegisterIntepctrlFieldIntepactiveShift)
}

// SetIntepactive Host: Enable interrupt endpoint 1 -> 15
func (r *RegisterIntepctrlType) SetIntepactive(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIntepctrlFieldIntepactiveMask)|(uint32(value)<<RegisterIntepctrlFieldIntepactiveShift))
}

// RegisterBuffstatusType Buffer status register. A bit set here indicates that a buffer has completed on the endpoint (if the buffer interrupt is enabled). It is possible for 2 buffers to be completed, so clearing the buffer status bit may instantly re set it on the next clock cycle.
type RegisterBuffstatusType uint32

func (r *RegisterBuffstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBuffstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBuffstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBuffstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBuffstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBuffstatusFieldEp0inShift = 0
	RegisterBuffstatusFieldEp0inMask  = 0x1
)

func (r *RegisterBuffstatusType) GetEp0in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffstatusFieldEp0inMask) != 0
}

func (r *RegisterBuffstatusType) SetEp0in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBuffstatusFieldEp0inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBuffstatusFieldEp0inMask)
	}
}

const (
	RegisterBuffstatusFieldEp0outShift = 1
	RegisterBuffstatusFieldEp0outMask  = 0x2
)

func (r *RegisterBuffstatusType) GetEp0out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffstatusFieldEp0outMask) != 0
}

func (r *RegisterBuffstatusType) SetEp0out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBuffstatusFieldEp0outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBuffstatusFieldEp0outMask)
	}
}

const (
	RegisterBuffstatusFieldEp1inShift = 2
	RegisterBuffstatusFieldEp1inMask  = 0x4
)

func (r *RegisterBuffstatusType) GetEp1in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffstatusFieldEp1inMask) != 0
}

func (r *RegisterBuffstatusType) SetEp1in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBuffstatusFieldEp1inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBuffstatusFieldEp1inMask)
	}
}

const (
	RegisterBuffstatusFieldEp1outShift = 3
	RegisterBuffstatusFieldEp1outMask  = 0x8
)

func (r *RegisterBuffstatusType) GetEp1out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffstatusFieldEp1outMask) != 0
}

func (r *RegisterBuffstatusType) SetEp1out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBuffstatusFieldEp1outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBuffstatusFieldEp1outMask)
	}
}

const (
	RegisterBuffstatusFieldEp2inShift = 4
	RegisterBuffstatusFieldEp2inMask  = 0x10
)

func (r *RegisterBuffstatusType) GetEp2in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffstatusFieldEp2inMask) != 0
}

func (r *RegisterBuffstatusType) SetEp2in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBuffstatusFieldEp2inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBuffstatusFieldEp2inMask)
	}
}

const (
	RegisterBuffstatusFieldEp2outShift = 5
	RegisterBuffstatusFieldEp2outMask  = 0x20
)

func (r *RegisterBuffstatusType) GetEp2out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffstatusFieldEp2outMask) != 0
}

func (r *RegisterBuffstatusType) SetEp2out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBuffstatusFieldEp2outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBuffstatusFieldEp2outMask)
	}
}

const (
	RegisterBuffstatusFieldEp3inShift = 6
	RegisterBuffstatusFieldEp3inMask  = 0x40
)

func (r *RegisterBuffstatusType) GetEp3in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffstatusFieldEp3inMask) != 0
}

func (r *RegisterBuffstatusType) SetEp3in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBuffstatusFieldEp3inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBuffstatusFieldEp3inMask)
	}
}

const (
	RegisterBuffstatusFieldEp3outShift = 7
	RegisterBuffstatusFieldEp3outMask  = 0x80
)

func (r *RegisterBuffstatusType) GetEp3out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffstatusFieldEp3outMask) != 0
}

func (r *RegisterBuffstatusType) SetEp3out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBuffstatusFieldEp3outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBuffstatusFieldEp3outMask)
	}
}

const (
	RegisterBuffstatusFieldEp4inShift = 8
	RegisterBuffstatusFieldEp4inMask  = 0x100
)

func (r *RegisterBuffstatusType) GetEp4in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffstatusFieldEp4inMask) != 0
}

func (r *RegisterBuffstatusType) SetEp4in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBuffstatusFieldEp4inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBuffstatusFieldEp4inMask)
	}
}

const (
	RegisterBuffstatusFieldEp4outShift = 9
	RegisterBuffstatusFieldEp4outMask  = 0x200
)

func (r *RegisterBuffstatusType) GetEp4out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffstatusFieldEp4outMask) != 0
}

func (r *RegisterBuffstatusType) SetEp4out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBuffstatusFieldEp4outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBuffstatusFieldEp4outMask)
	}
}

const (
	RegisterBuffstatusFieldEp5inShift = 10
	RegisterBuffstatusFieldEp5inMask  = 0x400
)

func (r *RegisterBuffstatusType) GetEp5in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffstatusFieldEp5inMask) != 0
}

func (r *RegisterBuffstatusType) SetEp5in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBuffstatusFieldEp5inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBuffstatusFieldEp5inMask)
	}
}

const (
	RegisterBuffstatusFieldEp5outShift = 11
	RegisterBuffstatusFieldEp5outMask  = 0x800
)

func (r *RegisterBuffstatusType) GetEp5out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffstatusFieldEp5outMask) != 0
}

func (r *RegisterBuffstatusType) SetEp5out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBuffstatusFieldEp5outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBuffstatusFieldEp5outMask)
	}
}

const (
	RegisterBuffstatusFieldEp6inShift = 12
	RegisterBuffstatusFieldEp6inMask  = 0x1000
)

func (r *RegisterBuffstatusType) GetEp6in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffstatusFieldEp6inMask) != 0
}

func (r *RegisterBuffstatusType) SetEp6in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBuffstatusFieldEp6inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBuffstatusFieldEp6inMask)
	}
}

const (
	RegisterBuffstatusFieldEp6outShift = 13
	RegisterBuffstatusFieldEp6outMask  = 0x2000
)

func (r *RegisterBuffstatusType) GetEp6out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffstatusFieldEp6outMask) != 0
}

func (r *RegisterBuffstatusType) SetEp6out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBuffstatusFieldEp6outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBuffstatusFieldEp6outMask)
	}
}

const (
	RegisterBuffstatusFieldEp7inShift = 14
	RegisterBuffstatusFieldEp7inMask  = 0x4000
)

func (r *RegisterBuffstatusType) GetEp7in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffstatusFieldEp7inMask) != 0
}

func (r *RegisterBuffstatusType) SetEp7in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBuffstatusFieldEp7inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBuffstatusFieldEp7inMask)
	}
}

const (
	RegisterBuffstatusFieldEp7outShift = 15
	RegisterBuffstatusFieldEp7outMask  = 0x8000
)

func (r *RegisterBuffstatusType) GetEp7out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffstatusFieldEp7outMask) != 0
}

func (r *RegisterBuffstatusType) SetEp7out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBuffstatusFieldEp7outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBuffstatusFieldEp7outMask)
	}
}

const (
	RegisterBuffstatusFieldEp8inShift = 16
	RegisterBuffstatusFieldEp8inMask  = 0x10000
)

func (r *RegisterBuffstatusType) GetEp8in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffstatusFieldEp8inMask) != 0
}

func (r *RegisterBuffstatusType) SetEp8in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBuffstatusFieldEp8inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBuffstatusFieldEp8inMask)
	}
}

const (
	RegisterBuffstatusFieldEp8outShift = 17
	RegisterBuffstatusFieldEp8outMask  = 0x20000
)

func (r *RegisterBuffstatusType) GetEp8out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffstatusFieldEp8outMask) != 0
}

func (r *RegisterBuffstatusType) SetEp8out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBuffstatusFieldEp8outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBuffstatusFieldEp8outMask)
	}
}

const (
	RegisterBuffstatusFieldEp9inShift = 18
	RegisterBuffstatusFieldEp9inMask  = 0x40000
)

func (r *RegisterBuffstatusType) GetEp9in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffstatusFieldEp9inMask) != 0
}

func (r *RegisterBuffstatusType) SetEp9in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBuffstatusFieldEp9inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBuffstatusFieldEp9inMask)
	}
}

const (
	RegisterBuffstatusFieldEp9outShift = 19
	RegisterBuffstatusFieldEp9outMask  = 0x80000
)

func (r *RegisterBuffstatusType) GetEp9out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffstatusFieldEp9outMask) != 0
}

func (r *RegisterBuffstatusType) SetEp9out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBuffstatusFieldEp9outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBuffstatusFieldEp9outMask)
	}
}

const (
	RegisterBuffstatusFieldEp10inShift = 20
	RegisterBuffstatusFieldEp10inMask  = 0x100000
)

func (r *RegisterBuffstatusType) GetEp10in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffstatusFieldEp10inMask) != 0
}

func (r *RegisterBuffstatusType) SetEp10in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBuffstatusFieldEp10inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBuffstatusFieldEp10inMask)
	}
}

const (
	RegisterBuffstatusFieldEp10outShift = 21
	RegisterBuffstatusFieldEp10outMask  = 0x200000
)

func (r *RegisterBuffstatusType) GetEp10out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffstatusFieldEp10outMask) != 0
}

func (r *RegisterBuffstatusType) SetEp10out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBuffstatusFieldEp10outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBuffstatusFieldEp10outMask)
	}
}

const (
	RegisterBuffstatusFieldEp11inShift = 22
	RegisterBuffstatusFieldEp11inMask  = 0x400000
)

func (r *RegisterBuffstatusType) GetEp11in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffstatusFieldEp11inMask) != 0
}

func (r *RegisterBuffstatusType) SetEp11in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBuffstatusFieldEp11inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBuffstatusFieldEp11inMask)
	}
}

const (
	RegisterBuffstatusFieldEp11outShift = 23
	RegisterBuffstatusFieldEp11outMask  = 0x800000
)

func (r *RegisterBuffstatusType) GetEp11out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffstatusFieldEp11outMask) != 0
}

func (r *RegisterBuffstatusType) SetEp11out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBuffstatusFieldEp11outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBuffstatusFieldEp11outMask)
	}
}

const (
	RegisterBuffstatusFieldEp12inShift = 24
	RegisterBuffstatusFieldEp12inMask  = 0x1000000
)

func (r *RegisterBuffstatusType) GetEp12in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffstatusFieldEp12inMask) != 0
}

func (r *RegisterBuffstatusType) SetEp12in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBuffstatusFieldEp12inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBuffstatusFieldEp12inMask)
	}
}

const (
	RegisterBuffstatusFieldEp12outShift = 25
	RegisterBuffstatusFieldEp12outMask  = 0x2000000
)

func (r *RegisterBuffstatusType) GetEp12out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffstatusFieldEp12outMask) != 0
}

func (r *RegisterBuffstatusType) SetEp12out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBuffstatusFieldEp12outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBuffstatusFieldEp12outMask)
	}
}

const (
	RegisterBuffstatusFieldEp13inShift = 26
	RegisterBuffstatusFieldEp13inMask  = 0x4000000
)

func (r *RegisterBuffstatusType) GetEp13in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffstatusFieldEp13inMask) != 0
}

func (r *RegisterBuffstatusType) SetEp13in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBuffstatusFieldEp13inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBuffstatusFieldEp13inMask)
	}
}

const (
	RegisterBuffstatusFieldEp13outShift = 27
	RegisterBuffstatusFieldEp13outMask  = 0x8000000
)

func (r *RegisterBuffstatusType) GetEp13out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffstatusFieldEp13outMask) != 0
}

func (r *RegisterBuffstatusType) SetEp13out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBuffstatusFieldEp13outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBuffstatusFieldEp13outMask)
	}
}

const (
	RegisterBuffstatusFieldEp14inShift = 28
	RegisterBuffstatusFieldEp14inMask  = 0x10000000
)

func (r *RegisterBuffstatusType) GetEp14in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffstatusFieldEp14inMask) != 0
}

func (r *RegisterBuffstatusType) SetEp14in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBuffstatusFieldEp14inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBuffstatusFieldEp14inMask)
	}
}

const (
	RegisterBuffstatusFieldEp14outShift = 29
	RegisterBuffstatusFieldEp14outMask  = 0x20000000
)

func (r *RegisterBuffstatusType) GetEp14out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffstatusFieldEp14outMask) != 0
}

func (r *RegisterBuffstatusType) SetEp14out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBuffstatusFieldEp14outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBuffstatusFieldEp14outMask)
	}
}

const (
	RegisterBuffstatusFieldEp15inShift = 30
	RegisterBuffstatusFieldEp15inMask  = 0x40000000
)

func (r *RegisterBuffstatusType) GetEp15in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffstatusFieldEp15inMask) != 0
}

func (r *RegisterBuffstatusType) SetEp15in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBuffstatusFieldEp15inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBuffstatusFieldEp15inMask)
	}
}

const (
	RegisterBuffstatusFieldEp15outShift = 31
	RegisterBuffstatusFieldEp15outMask  = 0x80000000
)

func (r *RegisterBuffstatusType) GetEp15out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffstatusFieldEp15outMask) != 0
}

func (r *RegisterBuffstatusType) SetEp15out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBuffstatusFieldEp15outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBuffstatusFieldEp15outMask)
	}
}

// RegisterBuffcpushouldhandleType Which of the double buffers should be handled. Only valid if using an interrupt per buffer (i.e. not per 2 buffers). Not valid for host interrupt endpoint polling because they are only single buffered.
type RegisterBuffcpushouldhandleType uint32

func (r *RegisterBuffcpushouldhandleType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBuffcpushouldhandleType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBuffcpushouldhandleType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBuffcpushouldhandleType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBuffcpushouldhandleType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBuffcpushouldhandleFieldEp0inShift = 0
	RegisterBuffcpushouldhandleFieldEp0inMask  = 0x1
)

func (r *RegisterBuffcpushouldhandleType) GetEp0in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffcpushouldhandleFieldEp0inMask) != 0
}

const (
	RegisterBuffcpushouldhandleFieldEp0outShift = 1
	RegisterBuffcpushouldhandleFieldEp0outMask  = 0x2
)

func (r *RegisterBuffcpushouldhandleType) GetEp0out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffcpushouldhandleFieldEp0outMask) != 0
}

const (
	RegisterBuffcpushouldhandleFieldEp1inShift = 2
	RegisterBuffcpushouldhandleFieldEp1inMask  = 0x4
)

func (r *RegisterBuffcpushouldhandleType) GetEp1in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffcpushouldhandleFieldEp1inMask) != 0
}

const (
	RegisterBuffcpushouldhandleFieldEp1outShift = 3
	RegisterBuffcpushouldhandleFieldEp1outMask  = 0x8
)

func (r *RegisterBuffcpushouldhandleType) GetEp1out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffcpushouldhandleFieldEp1outMask) != 0
}

const (
	RegisterBuffcpushouldhandleFieldEp2inShift = 4
	RegisterBuffcpushouldhandleFieldEp2inMask  = 0x10
)

func (r *RegisterBuffcpushouldhandleType) GetEp2in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffcpushouldhandleFieldEp2inMask) != 0
}

const (
	RegisterBuffcpushouldhandleFieldEp2outShift = 5
	RegisterBuffcpushouldhandleFieldEp2outMask  = 0x20
)

func (r *RegisterBuffcpushouldhandleType) GetEp2out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffcpushouldhandleFieldEp2outMask) != 0
}

const (
	RegisterBuffcpushouldhandleFieldEp3inShift = 6
	RegisterBuffcpushouldhandleFieldEp3inMask  = 0x40
)

func (r *RegisterBuffcpushouldhandleType) GetEp3in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffcpushouldhandleFieldEp3inMask) != 0
}

const (
	RegisterBuffcpushouldhandleFieldEp3outShift = 7
	RegisterBuffcpushouldhandleFieldEp3outMask  = 0x80
)

func (r *RegisterBuffcpushouldhandleType) GetEp3out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffcpushouldhandleFieldEp3outMask) != 0
}

const (
	RegisterBuffcpushouldhandleFieldEp4inShift = 8
	RegisterBuffcpushouldhandleFieldEp4inMask  = 0x100
)

func (r *RegisterBuffcpushouldhandleType) GetEp4in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffcpushouldhandleFieldEp4inMask) != 0
}

const (
	RegisterBuffcpushouldhandleFieldEp4outShift = 9
	RegisterBuffcpushouldhandleFieldEp4outMask  = 0x200
)

func (r *RegisterBuffcpushouldhandleType) GetEp4out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffcpushouldhandleFieldEp4outMask) != 0
}

const (
	RegisterBuffcpushouldhandleFieldEp5inShift = 10
	RegisterBuffcpushouldhandleFieldEp5inMask  = 0x400
)

func (r *RegisterBuffcpushouldhandleType) GetEp5in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffcpushouldhandleFieldEp5inMask) != 0
}

const (
	RegisterBuffcpushouldhandleFieldEp5outShift = 11
	RegisterBuffcpushouldhandleFieldEp5outMask  = 0x800
)

func (r *RegisterBuffcpushouldhandleType) GetEp5out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffcpushouldhandleFieldEp5outMask) != 0
}

const (
	RegisterBuffcpushouldhandleFieldEp6inShift = 12
	RegisterBuffcpushouldhandleFieldEp6inMask  = 0x1000
)

func (r *RegisterBuffcpushouldhandleType) GetEp6in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffcpushouldhandleFieldEp6inMask) != 0
}

const (
	RegisterBuffcpushouldhandleFieldEp6outShift = 13
	RegisterBuffcpushouldhandleFieldEp6outMask  = 0x2000
)

func (r *RegisterBuffcpushouldhandleType) GetEp6out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffcpushouldhandleFieldEp6outMask) != 0
}

const (
	RegisterBuffcpushouldhandleFieldEp7inShift = 14
	RegisterBuffcpushouldhandleFieldEp7inMask  = 0x4000
)

func (r *RegisterBuffcpushouldhandleType) GetEp7in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffcpushouldhandleFieldEp7inMask) != 0
}

const (
	RegisterBuffcpushouldhandleFieldEp7outShift = 15
	RegisterBuffcpushouldhandleFieldEp7outMask  = 0x8000
)

func (r *RegisterBuffcpushouldhandleType) GetEp7out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffcpushouldhandleFieldEp7outMask) != 0
}

const (
	RegisterBuffcpushouldhandleFieldEp8inShift = 16
	RegisterBuffcpushouldhandleFieldEp8inMask  = 0x10000
)

func (r *RegisterBuffcpushouldhandleType) GetEp8in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffcpushouldhandleFieldEp8inMask) != 0
}

const (
	RegisterBuffcpushouldhandleFieldEp8outShift = 17
	RegisterBuffcpushouldhandleFieldEp8outMask  = 0x20000
)

func (r *RegisterBuffcpushouldhandleType) GetEp8out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffcpushouldhandleFieldEp8outMask) != 0
}

const (
	RegisterBuffcpushouldhandleFieldEp9inShift = 18
	RegisterBuffcpushouldhandleFieldEp9inMask  = 0x40000
)

func (r *RegisterBuffcpushouldhandleType) GetEp9in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffcpushouldhandleFieldEp9inMask) != 0
}

const (
	RegisterBuffcpushouldhandleFieldEp9outShift = 19
	RegisterBuffcpushouldhandleFieldEp9outMask  = 0x80000
)

func (r *RegisterBuffcpushouldhandleType) GetEp9out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffcpushouldhandleFieldEp9outMask) != 0
}

const (
	RegisterBuffcpushouldhandleFieldEp10inShift = 20
	RegisterBuffcpushouldhandleFieldEp10inMask  = 0x100000
)

func (r *RegisterBuffcpushouldhandleType) GetEp10in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffcpushouldhandleFieldEp10inMask) != 0
}

const (
	RegisterBuffcpushouldhandleFieldEp10outShift = 21
	RegisterBuffcpushouldhandleFieldEp10outMask  = 0x200000
)

func (r *RegisterBuffcpushouldhandleType) GetEp10out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffcpushouldhandleFieldEp10outMask) != 0
}

const (
	RegisterBuffcpushouldhandleFieldEp11inShift = 22
	RegisterBuffcpushouldhandleFieldEp11inMask  = 0x400000
)

func (r *RegisterBuffcpushouldhandleType) GetEp11in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffcpushouldhandleFieldEp11inMask) != 0
}

const (
	RegisterBuffcpushouldhandleFieldEp11outShift = 23
	RegisterBuffcpushouldhandleFieldEp11outMask  = 0x800000
)

func (r *RegisterBuffcpushouldhandleType) GetEp11out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffcpushouldhandleFieldEp11outMask) != 0
}

const (
	RegisterBuffcpushouldhandleFieldEp12inShift = 24
	RegisterBuffcpushouldhandleFieldEp12inMask  = 0x1000000
)

func (r *RegisterBuffcpushouldhandleType) GetEp12in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffcpushouldhandleFieldEp12inMask) != 0
}

const (
	RegisterBuffcpushouldhandleFieldEp12outShift = 25
	RegisterBuffcpushouldhandleFieldEp12outMask  = 0x2000000
)

func (r *RegisterBuffcpushouldhandleType) GetEp12out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffcpushouldhandleFieldEp12outMask) != 0
}

const (
	RegisterBuffcpushouldhandleFieldEp13inShift = 26
	RegisterBuffcpushouldhandleFieldEp13inMask  = 0x4000000
)

func (r *RegisterBuffcpushouldhandleType) GetEp13in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffcpushouldhandleFieldEp13inMask) != 0
}

const (
	RegisterBuffcpushouldhandleFieldEp13outShift = 27
	RegisterBuffcpushouldhandleFieldEp13outMask  = 0x8000000
)

func (r *RegisterBuffcpushouldhandleType) GetEp13out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffcpushouldhandleFieldEp13outMask) != 0
}

const (
	RegisterBuffcpushouldhandleFieldEp14inShift = 28
	RegisterBuffcpushouldhandleFieldEp14inMask  = 0x10000000
)

func (r *RegisterBuffcpushouldhandleType) GetEp14in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffcpushouldhandleFieldEp14inMask) != 0
}

const (
	RegisterBuffcpushouldhandleFieldEp14outShift = 29
	RegisterBuffcpushouldhandleFieldEp14outMask  = 0x20000000
)

func (r *RegisterBuffcpushouldhandleType) GetEp14out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffcpushouldhandleFieldEp14outMask) != 0
}

const (
	RegisterBuffcpushouldhandleFieldEp15inShift = 30
	RegisterBuffcpushouldhandleFieldEp15inMask  = 0x40000000
)

func (r *RegisterBuffcpushouldhandleType) GetEp15in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffcpushouldhandleFieldEp15inMask) != 0
}

const (
	RegisterBuffcpushouldhandleFieldEp15outShift = 31
	RegisterBuffcpushouldhandleFieldEp15outMask  = 0x80000000
)

func (r *RegisterBuffcpushouldhandleType) GetEp15out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBuffcpushouldhandleFieldEp15outMask) != 0
}

// RegisterEpabortType Device only: Can be set to ignore the buffer control register for this endpoint in case you would like to revoke a buffer. A NAK will be sent for every access to the endpoint until this bit is cleared. A corresponding bit in `EP_ABORT_DONE` is set when it is safe to modify the buffer control register.
type RegisterEpabortType uint32

func (r *RegisterEpabortType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEpabortType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEpabortType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEpabortType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEpabortType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEpabortFieldEp0inShift = 0
	RegisterEpabortFieldEp0inMask  = 0x1
)

func (r *RegisterEpabortType) GetEp0in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortFieldEp0inMask) != 0
}

func (r *RegisterEpabortType) SetEp0in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortFieldEp0inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortFieldEp0inMask)
	}
}

const (
	RegisterEpabortFieldEp0outShift = 1
	RegisterEpabortFieldEp0outMask  = 0x2
)

func (r *RegisterEpabortType) GetEp0out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortFieldEp0outMask) != 0
}

func (r *RegisterEpabortType) SetEp0out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortFieldEp0outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortFieldEp0outMask)
	}
}

const (
	RegisterEpabortFieldEp1inShift = 2
	RegisterEpabortFieldEp1inMask  = 0x4
)

func (r *RegisterEpabortType) GetEp1in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortFieldEp1inMask) != 0
}

func (r *RegisterEpabortType) SetEp1in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortFieldEp1inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortFieldEp1inMask)
	}
}

const (
	RegisterEpabortFieldEp1outShift = 3
	RegisterEpabortFieldEp1outMask  = 0x8
)

func (r *RegisterEpabortType) GetEp1out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortFieldEp1outMask) != 0
}

func (r *RegisterEpabortType) SetEp1out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortFieldEp1outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortFieldEp1outMask)
	}
}

const (
	RegisterEpabortFieldEp2inShift = 4
	RegisterEpabortFieldEp2inMask  = 0x10
)

func (r *RegisterEpabortType) GetEp2in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortFieldEp2inMask) != 0
}

func (r *RegisterEpabortType) SetEp2in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortFieldEp2inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortFieldEp2inMask)
	}
}

const (
	RegisterEpabortFieldEp2outShift = 5
	RegisterEpabortFieldEp2outMask  = 0x20
)

func (r *RegisterEpabortType) GetEp2out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortFieldEp2outMask) != 0
}

func (r *RegisterEpabortType) SetEp2out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortFieldEp2outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortFieldEp2outMask)
	}
}

const (
	RegisterEpabortFieldEp3inShift = 6
	RegisterEpabortFieldEp3inMask  = 0x40
)

func (r *RegisterEpabortType) GetEp3in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortFieldEp3inMask) != 0
}

func (r *RegisterEpabortType) SetEp3in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortFieldEp3inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortFieldEp3inMask)
	}
}

const (
	RegisterEpabortFieldEp3outShift = 7
	RegisterEpabortFieldEp3outMask  = 0x80
)

func (r *RegisterEpabortType) GetEp3out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortFieldEp3outMask) != 0
}

func (r *RegisterEpabortType) SetEp3out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortFieldEp3outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortFieldEp3outMask)
	}
}

const (
	RegisterEpabortFieldEp4inShift = 8
	RegisterEpabortFieldEp4inMask  = 0x100
)

func (r *RegisterEpabortType) GetEp4in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortFieldEp4inMask) != 0
}

func (r *RegisterEpabortType) SetEp4in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortFieldEp4inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortFieldEp4inMask)
	}
}

const (
	RegisterEpabortFieldEp4outShift = 9
	RegisterEpabortFieldEp4outMask  = 0x200
)

func (r *RegisterEpabortType) GetEp4out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortFieldEp4outMask) != 0
}

func (r *RegisterEpabortType) SetEp4out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortFieldEp4outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortFieldEp4outMask)
	}
}

const (
	RegisterEpabortFieldEp5inShift = 10
	RegisterEpabortFieldEp5inMask  = 0x400
)

func (r *RegisterEpabortType) GetEp5in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortFieldEp5inMask) != 0
}

func (r *RegisterEpabortType) SetEp5in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortFieldEp5inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortFieldEp5inMask)
	}
}

const (
	RegisterEpabortFieldEp5outShift = 11
	RegisterEpabortFieldEp5outMask  = 0x800
)

func (r *RegisterEpabortType) GetEp5out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortFieldEp5outMask) != 0
}

func (r *RegisterEpabortType) SetEp5out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortFieldEp5outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortFieldEp5outMask)
	}
}

const (
	RegisterEpabortFieldEp6inShift = 12
	RegisterEpabortFieldEp6inMask  = 0x1000
)

func (r *RegisterEpabortType) GetEp6in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortFieldEp6inMask) != 0
}

func (r *RegisterEpabortType) SetEp6in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortFieldEp6inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortFieldEp6inMask)
	}
}

const (
	RegisterEpabortFieldEp6outShift = 13
	RegisterEpabortFieldEp6outMask  = 0x2000
)

func (r *RegisterEpabortType) GetEp6out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortFieldEp6outMask) != 0
}

func (r *RegisterEpabortType) SetEp6out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortFieldEp6outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortFieldEp6outMask)
	}
}

const (
	RegisterEpabortFieldEp7inShift = 14
	RegisterEpabortFieldEp7inMask  = 0x4000
)

func (r *RegisterEpabortType) GetEp7in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortFieldEp7inMask) != 0
}

func (r *RegisterEpabortType) SetEp7in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortFieldEp7inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortFieldEp7inMask)
	}
}

const (
	RegisterEpabortFieldEp7outShift = 15
	RegisterEpabortFieldEp7outMask  = 0x8000
)

func (r *RegisterEpabortType) GetEp7out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortFieldEp7outMask) != 0
}

func (r *RegisterEpabortType) SetEp7out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortFieldEp7outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortFieldEp7outMask)
	}
}

const (
	RegisterEpabortFieldEp8inShift = 16
	RegisterEpabortFieldEp8inMask  = 0x10000
)

func (r *RegisterEpabortType) GetEp8in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortFieldEp8inMask) != 0
}

func (r *RegisterEpabortType) SetEp8in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortFieldEp8inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortFieldEp8inMask)
	}
}

const (
	RegisterEpabortFieldEp8outShift = 17
	RegisterEpabortFieldEp8outMask  = 0x20000
)

func (r *RegisterEpabortType) GetEp8out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortFieldEp8outMask) != 0
}

func (r *RegisterEpabortType) SetEp8out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortFieldEp8outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortFieldEp8outMask)
	}
}

const (
	RegisterEpabortFieldEp9inShift = 18
	RegisterEpabortFieldEp9inMask  = 0x40000
)

func (r *RegisterEpabortType) GetEp9in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortFieldEp9inMask) != 0
}

func (r *RegisterEpabortType) SetEp9in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortFieldEp9inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortFieldEp9inMask)
	}
}

const (
	RegisterEpabortFieldEp9outShift = 19
	RegisterEpabortFieldEp9outMask  = 0x80000
)

func (r *RegisterEpabortType) GetEp9out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortFieldEp9outMask) != 0
}

func (r *RegisterEpabortType) SetEp9out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortFieldEp9outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortFieldEp9outMask)
	}
}

const (
	RegisterEpabortFieldEp10inShift = 20
	RegisterEpabortFieldEp10inMask  = 0x100000
)

func (r *RegisterEpabortType) GetEp10in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortFieldEp10inMask) != 0
}

func (r *RegisterEpabortType) SetEp10in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortFieldEp10inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortFieldEp10inMask)
	}
}

const (
	RegisterEpabortFieldEp10outShift = 21
	RegisterEpabortFieldEp10outMask  = 0x200000
)

func (r *RegisterEpabortType) GetEp10out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortFieldEp10outMask) != 0
}

func (r *RegisterEpabortType) SetEp10out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortFieldEp10outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortFieldEp10outMask)
	}
}

const (
	RegisterEpabortFieldEp11inShift = 22
	RegisterEpabortFieldEp11inMask  = 0x400000
)

func (r *RegisterEpabortType) GetEp11in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortFieldEp11inMask) != 0
}

func (r *RegisterEpabortType) SetEp11in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortFieldEp11inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortFieldEp11inMask)
	}
}

const (
	RegisterEpabortFieldEp11outShift = 23
	RegisterEpabortFieldEp11outMask  = 0x800000
)

func (r *RegisterEpabortType) GetEp11out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortFieldEp11outMask) != 0
}

func (r *RegisterEpabortType) SetEp11out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortFieldEp11outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortFieldEp11outMask)
	}
}

const (
	RegisterEpabortFieldEp12inShift = 24
	RegisterEpabortFieldEp12inMask  = 0x1000000
)

func (r *RegisterEpabortType) GetEp12in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortFieldEp12inMask) != 0
}

func (r *RegisterEpabortType) SetEp12in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortFieldEp12inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortFieldEp12inMask)
	}
}

const (
	RegisterEpabortFieldEp12outShift = 25
	RegisterEpabortFieldEp12outMask  = 0x2000000
)

func (r *RegisterEpabortType) GetEp12out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortFieldEp12outMask) != 0
}

func (r *RegisterEpabortType) SetEp12out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortFieldEp12outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortFieldEp12outMask)
	}
}

const (
	RegisterEpabortFieldEp13inShift = 26
	RegisterEpabortFieldEp13inMask  = 0x4000000
)

func (r *RegisterEpabortType) GetEp13in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortFieldEp13inMask) != 0
}

func (r *RegisterEpabortType) SetEp13in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortFieldEp13inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortFieldEp13inMask)
	}
}

const (
	RegisterEpabortFieldEp13outShift = 27
	RegisterEpabortFieldEp13outMask  = 0x8000000
)

func (r *RegisterEpabortType) GetEp13out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortFieldEp13outMask) != 0
}

func (r *RegisterEpabortType) SetEp13out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortFieldEp13outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortFieldEp13outMask)
	}
}

const (
	RegisterEpabortFieldEp14inShift = 28
	RegisterEpabortFieldEp14inMask  = 0x10000000
)

func (r *RegisterEpabortType) GetEp14in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortFieldEp14inMask) != 0
}

func (r *RegisterEpabortType) SetEp14in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortFieldEp14inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortFieldEp14inMask)
	}
}

const (
	RegisterEpabortFieldEp14outShift = 29
	RegisterEpabortFieldEp14outMask  = 0x20000000
)

func (r *RegisterEpabortType) GetEp14out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortFieldEp14outMask) != 0
}

func (r *RegisterEpabortType) SetEp14out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortFieldEp14outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortFieldEp14outMask)
	}
}

const (
	RegisterEpabortFieldEp15inShift = 30
	RegisterEpabortFieldEp15inMask  = 0x40000000
)

func (r *RegisterEpabortType) GetEp15in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortFieldEp15inMask) != 0
}

func (r *RegisterEpabortType) SetEp15in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortFieldEp15inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortFieldEp15inMask)
	}
}

const (
	RegisterEpabortFieldEp15outShift = 31
	RegisterEpabortFieldEp15outMask  = 0x80000000
)

func (r *RegisterEpabortType) GetEp15out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortFieldEp15outMask) != 0
}

func (r *RegisterEpabortType) SetEp15out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortFieldEp15outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortFieldEp15outMask)
	}
}

// RegisterEpabortdoneType Device only: Used in conjunction with `EP_ABORT`. Set once an endpoint is idle so the programmer knows it is safe to modify the buffer control register.
type RegisterEpabortdoneType uint32

func (r *RegisterEpabortdoneType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEpabortdoneType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEpabortdoneType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEpabortdoneType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEpabortdoneType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEpabortdoneFieldEp0inShift = 0
	RegisterEpabortdoneFieldEp0inMask  = 0x1
)

func (r *RegisterEpabortdoneType) GetEp0in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortdoneFieldEp0inMask) != 0
}

func (r *RegisterEpabortdoneType) SetEp0in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortdoneFieldEp0inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortdoneFieldEp0inMask)
	}
}

const (
	RegisterEpabortdoneFieldEp0outShift = 1
	RegisterEpabortdoneFieldEp0outMask  = 0x2
)

func (r *RegisterEpabortdoneType) GetEp0out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortdoneFieldEp0outMask) != 0
}

func (r *RegisterEpabortdoneType) SetEp0out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortdoneFieldEp0outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortdoneFieldEp0outMask)
	}
}

const (
	RegisterEpabortdoneFieldEp1inShift = 2
	RegisterEpabortdoneFieldEp1inMask  = 0x4
)

func (r *RegisterEpabortdoneType) GetEp1in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortdoneFieldEp1inMask) != 0
}

func (r *RegisterEpabortdoneType) SetEp1in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortdoneFieldEp1inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortdoneFieldEp1inMask)
	}
}

const (
	RegisterEpabortdoneFieldEp1outShift = 3
	RegisterEpabortdoneFieldEp1outMask  = 0x8
)

func (r *RegisterEpabortdoneType) GetEp1out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortdoneFieldEp1outMask) != 0
}

func (r *RegisterEpabortdoneType) SetEp1out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortdoneFieldEp1outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortdoneFieldEp1outMask)
	}
}

const (
	RegisterEpabortdoneFieldEp2inShift = 4
	RegisterEpabortdoneFieldEp2inMask  = 0x10
)

func (r *RegisterEpabortdoneType) GetEp2in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortdoneFieldEp2inMask) != 0
}

func (r *RegisterEpabortdoneType) SetEp2in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortdoneFieldEp2inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortdoneFieldEp2inMask)
	}
}

const (
	RegisterEpabortdoneFieldEp2outShift = 5
	RegisterEpabortdoneFieldEp2outMask  = 0x20
)

func (r *RegisterEpabortdoneType) GetEp2out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortdoneFieldEp2outMask) != 0
}

func (r *RegisterEpabortdoneType) SetEp2out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortdoneFieldEp2outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortdoneFieldEp2outMask)
	}
}

const (
	RegisterEpabortdoneFieldEp3inShift = 6
	RegisterEpabortdoneFieldEp3inMask  = 0x40
)

func (r *RegisterEpabortdoneType) GetEp3in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortdoneFieldEp3inMask) != 0
}

func (r *RegisterEpabortdoneType) SetEp3in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortdoneFieldEp3inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortdoneFieldEp3inMask)
	}
}

const (
	RegisterEpabortdoneFieldEp3outShift = 7
	RegisterEpabortdoneFieldEp3outMask  = 0x80
)

func (r *RegisterEpabortdoneType) GetEp3out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortdoneFieldEp3outMask) != 0
}

func (r *RegisterEpabortdoneType) SetEp3out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortdoneFieldEp3outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortdoneFieldEp3outMask)
	}
}

const (
	RegisterEpabortdoneFieldEp4inShift = 8
	RegisterEpabortdoneFieldEp4inMask  = 0x100
)

func (r *RegisterEpabortdoneType) GetEp4in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortdoneFieldEp4inMask) != 0
}

func (r *RegisterEpabortdoneType) SetEp4in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortdoneFieldEp4inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortdoneFieldEp4inMask)
	}
}

const (
	RegisterEpabortdoneFieldEp4outShift = 9
	RegisterEpabortdoneFieldEp4outMask  = 0x200
)

func (r *RegisterEpabortdoneType) GetEp4out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortdoneFieldEp4outMask) != 0
}

func (r *RegisterEpabortdoneType) SetEp4out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortdoneFieldEp4outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortdoneFieldEp4outMask)
	}
}

const (
	RegisterEpabortdoneFieldEp5inShift = 10
	RegisterEpabortdoneFieldEp5inMask  = 0x400
)

func (r *RegisterEpabortdoneType) GetEp5in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortdoneFieldEp5inMask) != 0
}

func (r *RegisterEpabortdoneType) SetEp5in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortdoneFieldEp5inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortdoneFieldEp5inMask)
	}
}

const (
	RegisterEpabortdoneFieldEp5outShift = 11
	RegisterEpabortdoneFieldEp5outMask  = 0x800
)

func (r *RegisterEpabortdoneType) GetEp5out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortdoneFieldEp5outMask) != 0
}

func (r *RegisterEpabortdoneType) SetEp5out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortdoneFieldEp5outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortdoneFieldEp5outMask)
	}
}

const (
	RegisterEpabortdoneFieldEp6inShift = 12
	RegisterEpabortdoneFieldEp6inMask  = 0x1000
)

func (r *RegisterEpabortdoneType) GetEp6in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortdoneFieldEp6inMask) != 0
}

func (r *RegisterEpabortdoneType) SetEp6in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortdoneFieldEp6inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortdoneFieldEp6inMask)
	}
}

const (
	RegisterEpabortdoneFieldEp6outShift = 13
	RegisterEpabortdoneFieldEp6outMask  = 0x2000
)

func (r *RegisterEpabortdoneType) GetEp6out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortdoneFieldEp6outMask) != 0
}

func (r *RegisterEpabortdoneType) SetEp6out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortdoneFieldEp6outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortdoneFieldEp6outMask)
	}
}

const (
	RegisterEpabortdoneFieldEp7inShift = 14
	RegisterEpabortdoneFieldEp7inMask  = 0x4000
)

func (r *RegisterEpabortdoneType) GetEp7in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortdoneFieldEp7inMask) != 0
}

func (r *RegisterEpabortdoneType) SetEp7in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortdoneFieldEp7inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortdoneFieldEp7inMask)
	}
}

const (
	RegisterEpabortdoneFieldEp7outShift = 15
	RegisterEpabortdoneFieldEp7outMask  = 0x8000
)

func (r *RegisterEpabortdoneType) GetEp7out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortdoneFieldEp7outMask) != 0
}

func (r *RegisterEpabortdoneType) SetEp7out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortdoneFieldEp7outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortdoneFieldEp7outMask)
	}
}

const (
	RegisterEpabortdoneFieldEp8inShift = 16
	RegisterEpabortdoneFieldEp8inMask  = 0x10000
)

func (r *RegisterEpabortdoneType) GetEp8in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortdoneFieldEp8inMask) != 0
}

func (r *RegisterEpabortdoneType) SetEp8in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortdoneFieldEp8inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortdoneFieldEp8inMask)
	}
}

const (
	RegisterEpabortdoneFieldEp8outShift = 17
	RegisterEpabortdoneFieldEp8outMask  = 0x20000
)

func (r *RegisterEpabortdoneType) GetEp8out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortdoneFieldEp8outMask) != 0
}

func (r *RegisterEpabortdoneType) SetEp8out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortdoneFieldEp8outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortdoneFieldEp8outMask)
	}
}

const (
	RegisterEpabortdoneFieldEp9inShift = 18
	RegisterEpabortdoneFieldEp9inMask  = 0x40000
)

func (r *RegisterEpabortdoneType) GetEp9in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortdoneFieldEp9inMask) != 0
}

func (r *RegisterEpabortdoneType) SetEp9in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortdoneFieldEp9inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortdoneFieldEp9inMask)
	}
}

const (
	RegisterEpabortdoneFieldEp9outShift = 19
	RegisterEpabortdoneFieldEp9outMask  = 0x80000
)

func (r *RegisterEpabortdoneType) GetEp9out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortdoneFieldEp9outMask) != 0
}

func (r *RegisterEpabortdoneType) SetEp9out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortdoneFieldEp9outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortdoneFieldEp9outMask)
	}
}

const (
	RegisterEpabortdoneFieldEp10inShift = 20
	RegisterEpabortdoneFieldEp10inMask  = 0x100000
)

func (r *RegisterEpabortdoneType) GetEp10in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortdoneFieldEp10inMask) != 0
}

func (r *RegisterEpabortdoneType) SetEp10in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortdoneFieldEp10inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortdoneFieldEp10inMask)
	}
}

const (
	RegisterEpabortdoneFieldEp10outShift = 21
	RegisterEpabortdoneFieldEp10outMask  = 0x200000
)

func (r *RegisterEpabortdoneType) GetEp10out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortdoneFieldEp10outMask) != 0
}

func (r *RegisterEpabortdoneType) SetEp10out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortdoneFieldEp10outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortdoneFieldEp10outMask)
	}
}

const (
	RegisterEpabortdoneFieldEp11inShift = 22
	RegisterEpabortdoneFieldEp11inMask  = 0x400000
)

func (r *RegisterEpabortdoneType) GetEp11in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortdoneFieldEp11inMask) != 0
}

func (r *RegisterEpabortdoneType) SetEp11in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortdoneFieldEp11inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortdoneFieldEp11inMask)
	}
}

const (
	RegisterEpabortdoneFieldEp11outShift = 23
	RegisterEpabortdoneFieldEp11outMask  = 0x800000
)

func (r *RegisterEpabortdoneType) GetEp11out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortdoneFieldEp11outMask) != 0
}

func (r *RegisterEpabortdoneType) SetEp11out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortdoneFieldEp11outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortdoneFieldEp11outMask)
	}
}

const (
	RegisterEpabortdoneFieldEp12inShift = 24
	RegisterEpabortdoneFieldEp12inMask  = 0x1000000
)

func (r *RegisterEpabortdoneType) GetEp12in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortdoneFieldEp12inMask) != 0
}

func (r *RegisterEpabortdoneType) SetEp12in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortdoneFieldEp12inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortdoneFieldEp12inMask)
	}
}

const (
	RegisterEpabortdoneFieldEp12outShift = 25
	RegisterEpabortdoneFieldEp12outMask  = 0x2000000
)

func (r *RegisterEpabortdoneType) GetEp12out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortdoneFieldEp12outMask) != 0
}

func (r *RegisterEpabortdoneType) SetEp12out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortdoneFieldEp12outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortdoneFieldEp12outMask)
	}
}

const (
	RegisterEpabortdoneFieldEp13inShift = 26
	RegisterEpabortdoneFieldEp13inMask  = 0x4000000
)

func (r *RegisterEpabortdoneType) GetEp13in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortdoneFieldEp13inMask) != 0
}

func (r *RegisterEpabortdoneType) SetEp13in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortdoneFieldEp13inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortdoneFieldEp13inMask)
	}
}

const (
	RegisterEpabortdoneFieldEp13outShift = 27
	RegisterEpabortdoneFieldEp13outMask  = 0x8000000
)

func (r *RegisterEpabortdoneType) GetEp13out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortdoneFieldEp13outMask) != 0
}

func (r *RegisterEpabortdoneType) SetEp13out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortdoneFieldEp13outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortdoneFieldEp13outMask)
	}
}

const (
	RegisterEpabortdoneFieldEp14inShift = 28
	RegisterEpabortdoneFieldEp14inMask  = 0x10000000
)

func (r *RegisterEpabortdoneType) GetEp14in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortdoneFieldEp14inMask) != 0
}

func (r *RegisterEpabortdoneType) SetEp14in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortdoneFieldEp14inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortdoneFieldEp14inMask)
	}
}

const (
	RegisterEpabortdoneFieldEp14outShift = 29
	RegisterEpabortdoneFieldEp14outMask  = 0x20000000
)

func (r *RegisterEpabortdoneType) GetEp14out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortdoneFieldEp14outMask) != 0
}

func (r *RegisterEpabortdoneType) SetEp14out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortdoneFieldEp14outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortdoneFieldEp14outMask)
	}
}

const (
	RegisterEpabortdoneFieldEp15inShift = 30
	RegisterEpabortdoneFieldEp15inMask  = 0x40000000
)

func (r *RegisterEpabortdoneType) GetEp15in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortdoneFieldEp15inMask) != 0
}

func (r *RegisterEpabortdoneType) SetEp15in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortdoneFieldEp15inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortdoneFieldEp15inMask)
	}
}

const (
	RegisterEpabortdoneFieldEp15outShift = 31
	RegisterEpabortdoneFieldEp15outMask  = 0x80000000
)

func (r *RegisterEpabortdoneType) GetEp15out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpabortdoneFieldEp15outMask) != 0
}

func (r *RegisterEpabortdoneType) SetEp15out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpabortdoneFieldEp15outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpabortdoneFieldEp15outMask)
	}
}

// RegisterEpstallarmType Device: this bit must be set in conjunction with the `STALL` bit in the buffer control register to send a STALL on EP0. The device controller clears these bits when a SETUP packet is received because the USB spec requires that a STALL condition is cleared when a SETUP packet is received.
type RegisterEpstallarmType uint32

func (r *RegisterEpstallarmType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEpstallarmType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEpstallarmType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEpstallarmType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEpstallarmType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEpstallarmFieldEp0inShift = 0
	RegisterEpstallarmFieldEp0inMask  = 0x1
)

func (r *RegisterEpstallarmType) GetEp0in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpstallarmFieldEp0inMask) != 0
}

func (r *RegisterEpstallarmType) SetEp0in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstallarmFieldEp0inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstallarmFieldEp0inMask)
	}
}

const (
	RegisterEpstallarmFieldEp0outShift = 1
	RegisterEpstallarmFieldEp0outMask  = 0x2
)

func (r *RegisterEpstallarmType) GetEp0out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpstallarmFieldEp0outMask) != 0
}

func (r *RegisterEpstallarmType) SetEp0out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstallarmFieldEp0outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstallarmFieldEp0outMask)
	}
}

// RegisterNakpollType Used by the host controller. Sets the wait time in microseconds before trying again if the device replies with a NAK.
type RegisterNakpollType uint32

func (r *RegisterNakpollType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNakpollType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNakpollType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNakpollType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNakpollType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNakpollFieldDelaylsShift = 0
	RegisterNakpollFieldDelaylsMask  = 0x3ff
)

// GetDelayls NAK polling interval for a low speed device
func (r *RegisterNakpollType) GetDelayls() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterNakpollFieldDelaylsMask) >> RegisterNakpollFieldDelaylsShift)
}

// SetDelayls NAK polling interval for a low speed device
func (r *RegisterNakpollType) SetDelayls(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNakpollFieldDelaylsMask)|(uint32(value)<<RegisterNakpollFieldDelaylsShift))
}

const (
	RegisterNakpollFieldRetrycountloShift = 10
	RegisterNakpollFieldRetrycountloMask  = 0xfc00
)

// GetRetrycountlo Bits 5:0 of nak_retry_count
func (r *RegisterNakpollType) GetRetrycountlo() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNakpollFieldRetrycountloMask) >> RegisterNakpollFieldRetrycountloShift)
}

const (
	RegisterNakpollFieldDelayfsShift = 16
	RegisterNakpollFieldDelayfsMask  = 0x3ff0000
)

// GetDelayfs NAK polling interval for a full speed device
func (r *RegisterNakpollType) GetDelayfs() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterNakpollFieldDelayfsMask) >> RegisterNakpollFieldDelayfsShift)
}

// SetDelayfs NAK polling interval for a full speed device
func (r *RegisterNakpollType) SetDelayfs(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNakpollFieldDelayfsMask)|(uint32(value)<<RegisterNakpollFieldDelayfsShift))
}

const (
	RegisterNakpollFieldStopepxonnakShift = 26
	RegisterNakpollFieldStopepxonnakMask  = 0x4000000
)

// GetStopepxonnak Stop polling epx when a nak is received
func (r *RegisterNakpollType) GetStopepxonnak() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNakpollFieldStopepxonnakMask) != 0
}

// SetStopepxonnak Stop polling epx when a nak is received
func (r *RegisterNakpollType) SetStopepxonnak(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNakpollFieldStopepxonnakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNakpollFieldStopepxonnakMask)
	}
}

const (
	RegisterNakpollFieldEpxstoppedonnakShift = 27
	RegisterNakpollFieldEpxstoppedonnakMask  = 0x8000000
)

// GetEpxstoppedonnak EPX polling has stopped because a nak was received
func (r *RegisterNakpollType) GetEpxstoppedonnak() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNakpollFieldEpxstoppedonnakMask) != 0
}

// SetEpxstoppedonnak EPX polling has stopped because a nak was received
func (r *RegisterNakpollType) SetEpxstoppedonnak(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNakpollFieldEpxstoppedonnakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNakpollFieldEpxstoppedonnakMask)
	}
}

const (
	RegisterNakpollFieldRetrycounthiShift = 28
	RegisterNakpollFieldRetrycounthiMask  = 0xf0000000
)

// GetRetrycounthi Bits 9:6 of nak_retry count
func (r *RegisterNakpollType) GetRetrycounthi() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNakpollFieldRetrycounthiMask) >> RegisterNakpollFieldRetrycounthiShift)
}

// RegisterEpstatusstallnakType Device: bits are set when the `IRQ_ON_NAK` or `IRQ_ON_STALL` bits are set. For EP0 this comes from `SIE_CTRL`. For all other endpoints it comes from the endpoint control register.
type RegisterEpstatusstallnakType uint32

func (r *RegisterEpstatusstallnakType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEpstatusstallnakType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEpstatusstallnakType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEpstatusstallnakType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEpstatusstallnakType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEpstatusstallnakFieldEp0inShift = 0
	RegisterEpstatusstallnakFieldEp0inMask  = 0x1
)

func (r *RegisterEpstatusstallnakType) GetEp0in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpstatusstallnakFieldEp0inMask) != 0
}

func (r *RegisterEpstatusstallnakType) SetEp0in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstatusstallnakFieldEp0inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstatusstallnakFieldEp0inMask)
	}
}

const (
	RegisterEpstatusstallnakFieldEp0outShift = 1
	RegisterEpstatusstallnakFieldEp0outMask  = 0x2
)

func (r *RegisterEpstatusstallnakType) GetEp0out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpstatusstallnakFieldEp0outMask) != 0
}

func (r *RegisterEpstatusstallnakType) SetEp0out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstatusstallnakFieldEp0outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstatusstallnakFieldEp0outMask)
	}
}

const (
	RegisterEpstatusstallnakFieldEp1inShift = 2
	RegisterEpstatusstallnakFieldEp1inMask  = 0x4
)

func (r *RegisterEpstatusstallnakType) GetEp1in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpstatusstallnakFieldEp1inMask) != 0
}

func (r *RegisterEpstatusstallnakType) SetEp1in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstatusstallnakFieldEp1inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstatusstallnakFieldEp1inMask)
	}
}

const (
	RegisterEpstatusstallnakFieldEp1outShift = 3
	RegisterEpstatusstallnakFieldEp1outMask  = 0x8
)

func (r *RegisterEpstatusstallnakType) GetEp1out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpstatusstallnakFieldEp1outMask) != 0
}

func (r *RegisterEpstatusstallnakType) SetEp1out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstatusstallnakFieldEp1outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstatusstallnakFieldEp1outMask)
	}
}

const (
	RegisterEpstatusstallnakFieldEp2inShift = 4
	RegisterEpstatusstallnakFieldEp2inMask  = 0x10
)

func (r *RegisterEpstatusstallnakType) GetEp2in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpstatusstallnakFieldEp2inMask) != 0
}

func (r *RegisterEpstatusstallnakType) SetEp2in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstatusstallnakFieldEp2inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstatusstallnakFieldEp2inMask)
	}
}

const (
	RegisterEpstatusstallnakFieldEp2outShift = 5
	RegisterEpstatusstallnakFieldEp2outMask  = 0x20
)

func (r *RegisterEpstatusstallnakType) GetEp2out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpstatusstallnakFieldEp2outMask) != 0
}

func (r *RegisterEpstatusstallnakType) SetEp2out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstatusstallnakFieldEp2outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstatusstallnakFieldEp2outMask)
	}
}

const (
	RegisterEpstatusstallnakFieldEp3inShift = 6
	RegisterEpstatusstallnakFieldEp3inMask  = 0x40
)

func (r *RegisterEpstatusstallnakType) GetEp3in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpstatusstallnakFieldEp3inMask) != 0
}

func (r *RegisterEpstatusstallnakType) SetEp3in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstatusstallnakFieldEp3inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstatusstallnakFieldEp3inMask)
	}
}

const (
	RegisterEpstatusstallnakFieldEp3outShift = 7
	RegisterEpstatusstallnakFieldEp3outMask  = 0x80
)

func (r *RegisterEpstatusstallnakType) GetEp3out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpstatusstallnakFieldEp3outMask) != 0
}

func (r *RegisterEpstatusstallnakType) SetEp3out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstatusstallnakFieldEp3outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstatusstallnakFieldEp3outMask)
	}
}

const (
	RegisterEpstatusstallnakFieldEp4inShift = 8
	RegisterEpstatusstallnakFieldEp4inMask  = 0x100
)

func (r *RegisterEpstatusstallnakType) GetEp4in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpstatusstallnakFieldEp4inMask) != 0
}

func (r *RegisterEpstatusstallnakType) SetEp4in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstatusstallnakFieldEp4inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstatusstallnakFieldEp4inMask)
	}
}

const (
	RegisterEpstatusstallnakFieldEp4outShift = 9
	RegisterEpstatusstallnakFieldEp4outMask  = 0x200
)

func (r *RegisterEpstatusstallnakType) GetEp4out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpstatusstallnakFieldEp4outMask) != 0
}

func (r *RegisterEpstatusstallnakType) SetEp4out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstatusstallnakFieldEp4outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstatusstallnakFieldEp4outMask)
	}
}

const (
	RegisterEpstatusstallnakFieldEp5inShift = 10
	RegisterEpstatusstallnakFieldEp5inMask  = 0x400
)

func (r *RegisterEpstatusstallnakType) GetEp5in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpstatusstallnakFieldEp5inMask) != 0
}

func (r *RegisterEpstatusstallnakType) SetEp5in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstatusstallnakFieldEp5inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstatusstallnakFieldEp5inMask)
	}
}

const (
	RegisterEpstatusstallnakFieldEp5outShift = 11
	RegisterEpstatusstallnakFieldEp5outMask  = 0x800
)

func (r *RegisterEpstatusstallnakType) GetEp5out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpstatusstallnakFieldEp5outMask) != 0
}

func (r *RegisterEpstatusstallnakType) SetEp5out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstatusstallnakFieldEp5outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstatusstallnakFieldEp5outMask)
	}
}

const (
	RegisterEpstatusstallnakFieldEp6inShift = 12
	RegisterEpstatusstallnakFieldEp6inMask  = 0x1000
)

func (r *RegisterEpstatusstallnakType) GetEp6in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpstatusstallnakFieldEp6inMask) != 0
}

func (r *RegisterEpstatusstallnakType) SetEp6in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstatusstallnakFieldEp6inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstatusstallnakFieldEp6inMask)
	}
}

const (
	RegisterEpstatusstallnakFieldEp6outShift = 13
	RegisterEpstatusstallnakFieldEp6outMask  = 0x2000
)

func (r *RegisterEpstatusstallnakType) GetEp6out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpstatusstallnakFieldEp6outMask) != 0
}

func (r *RegisterEpstatusstallnakType) SetEp6out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstatusstallnakFieldEp6outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstatusstallnakFieldEp6outMask)
	}
}

const (
	RegisterEpstatusstallnakFieldEp7inShift = 14
	RegisterEpstatusstallnakFieldEp7inMask  = 0x4000
)

func (r *RegisterEpstatusstallnakType) GetEp7in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpstatusstallnakFieldEp7inMask) != 0
}

func (r *RegisterEpstatusstallnakType) SetEp7in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstatusstallnakFieldEp7inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstatusstallnakFieldEp7inMask)
	}
}

const (
	RegisterEpstatusstallnakFieldEp7outShift = 15
	RegisterEpstatusstallnakFieldEp7outMask  = 0x8000
)

func (r *RegisterEpstatusstallnakType) GetEp7out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpstatusstallnakFieldEp7outMask) != 0
}

func (r *RegisterEpstatusstallnakType) SetEp7out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstatusstallnakFieldEp7outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstatusstallnakFieldEp7outMask)
	}
}

const (
	RegisterEpstatusstallnakFieldEp8inShift = 16
	RegisterEpstatusstallnakFieldEp8inMask  = 0x10000
)

func (r *RegisterEpstatusstallnakType) GetEp8in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpstatusstallnakFieldEp8inMask) != 0
}

func (r *RegisterEpstatusstallnakType) SetEp8in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstatusstallnakFieldEp8inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstatusstallnakFieldEp8inMask)
	}
}

const (
	RegisterEpstatusstallnakFieldEp8outShift = 17
	RegisterEpstatusstallnakFieldEp8outMask  = 0x20000
)

func (r *RegisterEpstatusstallnakType) GetEp8out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpstatusstallnakFieldEp8outMask) != 0
}

func (r *RegisterEpstatusstallnakType) SetEp8out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstatusstallnakFieldEp8outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstatusstallnakFieldEp8outMask)
	}
}

const (
	RegisterEpstatusstallnakFieldEp9inShift = 18
	RegisterEpstatusstallnakFieldEp9inMask  = 0x40000
)

func (r *RegisterEpstatusstallnakType) GetEp9in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpstatusstallnakFieldEp9inMask) != 0
}

func (r *RegisterEpstatusstallnakType) SetEp9in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstatusstallnakFieldEp9inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstatusstallnakFieldEp9inMask)
	}
}

const (
	RegisterEpstatusstallnakFieldEp9outShift = 19
	RegisterEpstatusstallnakFieldEp9outMask  = 0x80000
)

func (r *RegisterEpstatusstallnakType) GetEp9out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpstatusstallnakFieldEp9outMask) != 0
}

func (r *RegisterEpstatusstallnakType) SetEp9out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstatusstallnakFieldEp9outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstatusstallnakFieldEp9outMask)
	}
}

const (
	RegisterEpstatusstallnakFieldEp10inShift = 20
	RegisterEpstatusstallnakFieldEp10inMask  = 0x100000
)

func (r *RegisterEpstatusstallnakType) GetEp10in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpstatusstallnakFieldEp10inMask) != 0
}

func (r *RegisterEpstatusstallnakType) SetEp10in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstatusstallnakFieldEp10inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstatusstallnakFieldEp10inMask)
	}
}

const (
	RegisterEpstatusstallnakFieldEp10outShift = 21
	RegisterEpstatusstallnakFieldEp10outMask  = 0x200000
)

func (r *RegisterEpstatusstallnakType) GetEp10out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpstatusstallnakFieldEp10outMask) != 0
}

func (r *RegisterEpstatusstallnakType) SetEp10out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstatusstallnakFieldEp10outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstatusstallnakFieldEp10outMask)
	}
}

const (
	RegisterEpstatusstallnakFieldEp11inShift = 22
	RegisterEpstatusstallnakFieldEp11inMask  = 0x400000
)

func (r *RegisterEpstatusstallnakType) GetEp11in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpstatusstallnakFieldEp11inMask) != 0
}

func (r *RegisterEpstatusstallnakType) SetEp11in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstatusstallnakFieldEp11inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstatusstallnakFieldEp11inMask)
	}
}

const (
	RegisterEpstatusstallnakFieldEp11outShift = 23
	RegisterEpstatusstallnakFieldEp11outMask  = 0x800000
)

func (r *RegisterEpstatusstallnakType) GetEp11out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpstatusstallnakFieldEp11outMask) != 0
}

func (r *RegisterEpstatusstallnakType) SetEp11out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstatusstallnakFieldEp11outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstatusstallnakFieldEp11outMask)
	}
}

const (
	RegisterEpstatusstallnakFieldEp12inShift = 24
	RegisterEpstatusstallnakFieldEp12inMask  = 0x1000000
)

func (r *RegisterEpstatusstallnakType) GetEp12in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpstatusstallnakFieldEp12inMask) != 0
}

func (r *RegisterEpstatusstallnakType) SetEp12in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstatusstallnakFieldEp12inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstatusstallnakFieldEp12inMask)
	}
}

const (
	RegisterEpstatusstallnakFieldEp12outShift = 25
	RegisterEpstatusstallnakFieldEp12outMask  = 0x2000000
)

func (r *RegisterEpstatusstallnakType) GetEp12out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpstatusstallnakFieldEp12outMask) != 0
}

func (r *RegisterEpstatusstallnakType) SetEp12out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstatusstallnakFieldEp12outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstatusstallnakFieldEp12outMask)
	}
}

const (
	RegisterEpstatusstallnakFieldEp13inShift = 26
	RegisterEpstatusstallnakFieldEp13inMask  = 0x4000000
)

func (r *RegisterEpstatusstallnakType) GetEp13in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpstatusstallnakFieldEp13inMask) != 0
}

func (r *RegisterEpstatusstallnakType) SetEp13in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstatusstallnakFieldEp13inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstatusstallnakFieldEp13inMask)
	}
}

const (
	RegisterEpstatusstallnakFieldEp13outShift = 27
	RegisterEpstatusstallnakFieldEp13outMask  = 0x8000000
)

func (r *RegisterEpstatusstallnakType) GetEp13out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpstatusstallnakFieldEp13outMask) != 0
}

func (r *RegisterEpstatusstallnakType) SetEp13out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstatusstallnakFieldEp13outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstatusstallnakFieldEp13outMask)
	}
}

const (
	RegisterEpstatusstallnakFieldEp14inShift = 28
	RegisterEpstatusstallnakFieldEp14inMask  = 0x10000000
)

func (r *RegisterEpstatusstallnakType) GetEp14in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpstatusstallnakFieldEp14inMask) != 0
}

func (r *RegisterEpstatusstallnakType) SetEp14in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstatusstallnakFieldEp14inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstatusstallnakFieldEp14inMask)
	}
}

const (
	RegisterEpstatusstallnakFieldEp14outShift = 29
	RegisterEpstatusstallnakFieldEp14outMask  = 0x20000000
)

func (r *RegisterEpstatusstallnakType) GetEp14out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpstatusstallnakFieldEp14outMask) != 0
}

func (r *RegisterEpstatusstallnakType) SetEp14out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstatusstallnakFieldEp14outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstatusstallnakFieldEp14outMask)
	}
}

const (
	RegisterEpstatusstallnakFieldEp15inShift = 30
	RegisterEpstatusstallnakFieldEp15inMask  = 0x40000000
)

func (r *RegisterEpstatusstallnakType) GetEp15in() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpstatusstallnakFieldEp15inMask) != 0
}

func (r *RegisterEpstatusstallnakType) SetEp15in(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstatusstallnakFieldEp15inMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstatusstallnakFieldEp15inMask)
	}
}

const (
	RegisterEpstatusstallnakFieldEp15outShift = 31
	RegisterEpstatusstallnakFieldEp15outMask  = 0x80000000
)

func (r *RegisterEpstatusstallnakType) GetEp15out() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpstatusstallnakFieldEp15outMask) != 0
}

func (r *RegisterEpstatusstallnakType) SetEp15out(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstatusstallnakFieldEp15outMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstatusstallnakFieldEp15outMask)
	}
}

// RegisterUsbmuxingType Where to connect the USB controller. Should be to_phy by default.
type RegisterUsbmuxingType uint32

func (r *RegisterUsbmuxingType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsbmuxingType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsbmuxingType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsbmuxingType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsbmuxingType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUsbmuxingFieldTophyShift = 0
	RegisterUsbmuxingFieldTophyMask  = 0x1
)

func (r *RegisterUsbmuxingType) GetTophy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbmuxingFieldTophyMask) != 0
}

func (r *RegisterUsbmuxingType) SetTophy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbmuxingFieldTophyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbmuxingFieldTophyMask)
	}
}

const (
	RegisterUsbmuxingFieldToextphyShift = 1
	RegisterUsbmuxingFieldToextphyMask  = 0x2
)

func (r *RegisterUsbmuxingType) GetToextphy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbmuxingFieldToextphyMask) != 0
}

func (r *RegisterUsbmuxingType) SetToextphy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbmuxingFieldToextphyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbmuxingFieldToextphyMask)
	}
}

const (
	RegisterUsbmuxingFieldTodigitalpadShift = 2
	RegisterUsbmuxingFieldTodigitalpadMask  = 0x4
)

func (r *RegisterUsbmuxingType) GetTodigitalpad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbmuxingFieldTodigitalpadMask) != 0
}

func (r *RegisterUsbmuxingType) SetTodigitalpad(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbmuxingFieldTodigitalpadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbmuxingFieldTodigitalpadMask)
	}
}

const (
	RegisterUsbmuxingFieldSoftconShift = 3
	RegisterUsbmuxingFieldSoftconMask  = 0x8
)

func (r *RegisterUsbmuxingType) GetSoftcon() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbmuxingFieldSoftconMask) != 0
}

func (r *RegisterUsbmuxingType) SetSoftcon(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbmuxingFieldSoftconMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbmuxingFieldSoftconMask)
	}
}

const (
	RegisterUsbmuxingFieldUsbphyasgpioShift = 4
	RegisterUsbmuxingFieldUsbphyasgpioMask  = 0x10
)

// GetUsbphyasgpio Use the usb DP and DM pins as GPIO pins instead of connecting them to the USB controller.
func (r *RegisterUsbmuxingType) GetUsbphyasgpio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbmuxingFieldUsbphyasgpioMask) != 0
}

// SetUsbphyasgpio Use the usb DP and DM pins as GPIO pins instead of connecting them to the USB controller.
func (r *RegisterUsbmuxingType) SetUsbphyasgpio(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbmuxingFieldUsbphyasgpioMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbmuxingFieldUsbphyasgpioMask)
	}
}

const (
	RegisterUsbmuxingFieldSwapdpdmShift = 31
	RegisterUsbmuxingFieldSwapdpdmMask  = 0x80000000
)

// GetSwapdpdm Swap the USB PHY DP and DM pins and all related controls and flip receive differential data. Can be used to switch USB DP/DP on the PCB. This is done at a low level so overrides all other controls.
func (r *RegisterUsbmuxingType) GetSwapdpdm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbmuxingFieldSwapdpdmMask) != 0
}

// SetSwapdpdm Swap the USB PHY DP and DM pins and all related controls and flip receive differential data. Can be used to switch USB DP/DP on the PCB. This is done at a low level so overrides all other controls.
func (r *RegisterUsbmuxingType) SetSwapdpdm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbmuxingFieldSwapdpdmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbmuxingFieldSwapdpdmMask)
	}
}

// RegisterUsbpwrType Overrides for the power signals in the event that the VBUS signals are not hooked up to GPIO. Set the value of the override and then the override enable to switch over to the override value.
type RegisterUsbpwrType uint32

func (r *RegisterUsbpwrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsbpwrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsbpwrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsbpwrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsbpwrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUsbpwrFieldVbusenShift = 0
	RegisterUsbpwrFieldVbusenMask  = 0x1
)

func (r *RegisterUsbpwrType) GetVbusen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbpwrFieldVbusenMask) != 0
}

func (r *RegisterUsbpwrType) SetVbusen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbpwrFieldVbusenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbpwrFieldVbusenMask)
	}
}

const (
	RegisterUsbpwrFieldVbusenoverrideenShift = 1
	RegisterUsbpwrFieldVbusenoverrideenMask  = 0x2
)

func (r *RegisterUsbpwrType) GetVbusenoverrideen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbpwrFieldVbusenoverrideenMask) != 0
}

func (r *RegisterUsbpwrType) SetVbusenoverrideen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbpwrFieldVbusenoverrideenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbpwrFieldVbusenoverrideenMask)
	}
}

const (
	RegisterUsbpwrFieldVbusdetectShift = 2
	RegisterUsbpwrFieldVbusdetectMask  = 0x4
)

func (r *RegisterUsbpwrType) GetVbusdetect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbpwrFieldVbusdetectMask) != 0
}

func (r *RegisterUsbpwrType) SetVbusdetect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbpwrFieldVbusdetectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbpwrFieldVbusdetectMask)
	}
}

const (
	RegisterUsbpwrFieldVbusdetectoverrideenShift = 3
	RegisterUsbpwrFieldVbusdetectoverrideenMask  = 0x8
)

func (r *RegisterUsbpwrType) GetVbusdetectoverrideen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbpwrFieldVbusdetectoverrideenMask) != 0
}

func (r *RegisterUsbpwrType) SetVbusdetectoverrideen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbpwrFieldVbusdetectoverrideenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbpwrFieldVbusdetectoverrideenMask)
	}
}

const (
	RegisterUsbpwrFieldOvercurrdetectShift = 4
	RegisterUsbpwrFieldOvercurrdetectMask  = 0x10
)

func (r *RegisterUsbpwrType) GetOvercurrdetect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbpwrFieldOvercurrdetectMask) != 0
}

func (r *RegisterUsbpwrType) SetOvercurrdetect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbpwrFieldOvercurrdetectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbpwrFieldOvercurrdetectMask)
	}
}

const (
	RegisterUsbpwrFieldOvercurrdetectenShift = 5
	RegisterUsbpwrFieldOvercurrdetectenMask  = 0x20
)

func (r *RegisterUsbpwrType) GetOvercurrdetecten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbpwrFieldOvercurrdetectenMask) != 0
}

func (r *RegisterUsbpwrType) SetOvercurrdetecten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbpwrFieldOvercurrdetectenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbpwrFieldOvercurrdetectenMask)
	}
}

// RegisterUsbphydirectType This register allows for direct control of the USB phy. Use in conjunction with usbphy_direct_override register to enable each override bit.
type RegisterUsbphydirectType uint32

func (r *RegisterUsbphydirectType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsbphydirectType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsbphydirectType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsbphydirectType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsbphydirectType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUsbphydirectFieldDppulluphiselShift = 0
	RegisterUsbphydirectFieldDppulluphiselMask  = 0x1
)

// GetDppulluphisel Enable the second DP pull up resistor. 0 - Pull = Rpu2; 1 - Pull = Rpu1 + Rpu2
func (r *RegisterUsbphydirectType) GetDppulluphisel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbphydirectFieldDppulluphiselMask) != 0
}

// SetDppulluphisel Enable the second DP pull up resistor. 0 - Pull = Rpu2; 1 - Pull = Rpu1 + Rpu2
func (r *RegisterUsbphydirectType) SetDppulluphisel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbphydirectFieldDppulluphiselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbphydirectFieldDppulluphiselMask)
	}
}

const (
	RegisterUsbphydirectFieldDppullupenShift = 1
	RegisterUsbphydirectFieldDppullupenMask  = 0x2
)

// GetDppullupen DP pull up enable
func (r *RegisterUsbphydirectType) GetDppullupen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbphydirectFieldDppullupenMask) != 0
}

// SetDppullupen DP pull up enable
func (r *RegisterUsbphydirectType) SetDppullupen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbphydirectFieldDppullupenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbphydirectFieldDppullupenMask)
	}
}

const (
	RegisterUsbphydirectFieldDppulldnenShift = 2
	RegisterUsbphydirectFieldDppulldnenMask  = 0x4
)

// GetDppulldnen DP pull down enable
func (r *RegisterUsbphydirectType) GetDppulldnen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbphydirectFieldDppulldnenMask) != 0
}

// SetDppulldnen DP pull down enable
func (r *RegisterUsbphydirectType) SetDppulldnen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbphydirectFieldDppulldnenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbphydirectFieldDppulldnenMask)
	}
}

const (
	RegisterUsbphydirectFieldDmpulluphiselShift = 4
	RegisterUsbphydirectFieldDmpulluphiselMask  = 0x10
)

// GetDmpulluphisel Enable the second DM pull up resistor. 0 - Pull = Rpu2; 1 - Pull = Rpu1 + Rpu2
func (r *RegisterUsbphydirectType) GetDmpulluphisel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbphydirectFieldDmpulluphiselMask) != 0
}

// SetDmpulluphisel Enable the second DM pull up resistor. 0 - Pull = Rpu2; 1 - Pull = Rpu1 + Rpu2
func (r *RegisterUsbphydirectType) SetDmpulluphisel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbphydirectFieldDmpulluphiselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbphydirectFieldDmpulluphiselMask)
	}
}

const (
	RegisterUsbphydirectFieldDmpullupenShift = 5
	RegisterUsbphydirectFieldDmpullupenMask  = 0x20
)

// GetDmpullupen DM pull up enable
func (r *RegisterUsbphydirectType) GetDmpullupen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbphydirectFieldDmpullupenMask) != 0
}

// SetDmpullupen DM pull up enable
func (r *RegisterUsbphydirectType) SetDmpullupen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbphydirectFieldDmpullupenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbphydirectFieldDmpullupenMask)
	}
}

const (
	RegisterUsbphydirectFieldDmpulldnenShift = 6
	RegisterUsbphydirectFieldDmpulldnenMask  = 0x40
)

// GetDmpulldnen DM pull down enable
func (r *RegisterUsbphydirectType) GetDmpulldnen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbphydirectFieldDmpulldnenMask) != 0
}

// SetDmpulldnen DM pull down enable
func (r *RegisterUsbphydirectType) SetDmpulldnen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbphydirectFieldDmpulldnenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbphydirectFieldDmpulldnenMask)
	}
}

const (
	RegisterUsbphydirectFieldTxdpoeShift = 8
	RegisterUsbphydirectFieldTxdpoeMask  = 0x100
)

// GetTxdpoe Output enable. If TX_DIFFMODE=1, OE for DPP/DPM diff pair. 0 - DPP/DPM in Hi-Z state; 1 - DPP/DPM driving If TX_DIFFMODE=0, OE for DPP only. 0 - DPP in Hi-Z state; 1 - DPP driving
func (r *RegisterUsbphydirectType) GetTxdpoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbphydirectFieldTxdpoeMask) != 0
}

// SetTxdpoe Output enable. If TX_DIFFMODE=1, OE for DPP/DPM diff pair. 0 - DPP/DPM in Hi-Z state; 1 - DPP/DPM driving If TX_DIFFMODE=0, OE for DPP only. 0 - DPP in Hi-Z state; 1 - DPP driving
func (r *RegisterUsbphydirectType) SetTxdpoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbphydirectFieldTxdpoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbphydirectFieldTxdpoeMask)
	}
}

const (
	RegisterUsbphydirectFieldTxdmoeShift = 9
	RegisterUsbphydirectFieldTxdmoeMask  = 0x200
)

// GetTxdmoe Output enable. If TX_DIFFMODE=1, Ignored. If TX_DIFFMODE=0, OE for DPM only. 0 - DPM in Hi-Z state; 1 - DPM driving
func (r *RegisterUsbphydirectType) GetTxdmoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbphydirectFieldTxdmoeMask) != 0
}

// SetTxdmoe Output enable. If TX_DIFFMODE=1, Ignored. If TX_DIFFMODE=0, OE for DPM only. 0 - DPM in Hi-Z state; 1 - DPM driving
func (r *RegisterUsbphydirectType) SetTxdmoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbphydirectFieldTxdmoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbphydirectFieldTxdmoeMask)
	}
}

const (
	RegisterUsbphydirectFieldTxdpShift = 10
	RegisterUsbphydirectFieldTxdpMask  = 0x400
)

// GetTxdp Output data. If TX_DIFFMODE=1, Drives DPP/DPM diff pair. TX_DP_OE=1 to enable drive. DPP=TX_DP, DPM=~TX_DP If TX_DIFFMODE=0, Drives DPP only. TX_DP_OE=1 to enable drive. DPP=TX_DP
func (r *RegisterUsbphydirectType) GetTxdp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbphydirectFieldTxdpMask) != 0
}

// SetTxdp Output data. If TX_DIFFMODE=1, Drives DPP/DPM diff pair. TX_DP_OE=1 to enable drive. DPP=TX_DP, DPM=~TX_DP If TX_DIFFMODE=0, Drives DPP only. TX_DP_OE=1 to enable drive. DPP=TX_DP
func (r *RegisterUsbphydirectType) SetTxdp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbphydirectFieldTxdpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbphydirectFieldTxdpMask)
	}
}

const (
	RegisterUsbphydirectFieldTxdmShift = 11
	RegisterUsbphydirectFieldTxdmMask  = 0x800
)

// GetTxdm Output data. TX_DIFFMODE=1, Ignored TX_DIFFMODE=0, Drives DPM only. TX_DM_OE=1 to enable drive. DPM=TX_DM
func (r *RegisterUsbphydirectType) GetTxdm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbphydirectFieldTxdmMask) != 0
}

// SetTxdm Output data. TX_DIFFMODE=1, Ignored TX_DIFFMODE=0, Drives DPM only. TX_DM_OE=1 to enable drive. DPM=TX_DM
func (r *RegisterUsbphydirectType) SetTxdm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbphydirectFieldTxdmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbphydirectFieldTxdmMask)
	}
}

const (
	RegisterUsbphydirectFieldRxpdShift = 12
	RegisterUsbphydirectFieldRxpdMask  = 0x1000
)

// GetRxpd RX power down override (if override enable is set). 1 = powered down.
func (r *RegisterUsbphydirectType) GetRxpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbphydirectFieldRxpdMask) != 0
}

// SetRxpd RX power down override (if override enable is set). 1 = powered down.
func (r *RegisterUsbphydirectType) SetRxpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbphydirectFieldRxpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbphydirectFieldRxpdMask)
	}
}

const (
	RegisterUsbphydirectFieldTxpdShift = 13
	RegisterUsbphydirectFieldTxpdMask  = 0x2000
)

// GetTxpd TX power down override (if override enable is set). 1 = powered down.
func (r *RegisterUsbphydirectType) GetTxpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbphydirectFieldTxpdMask) != 0
}

// SetTxpd TX power down override (if override enable is set). 1 = powered down.
func (r *RegisterUsbphydirectType) SetTxpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbphydirectFieldTxpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbphydirectFieldTxpdMask)
	}
}

const (
	RegisterUsbphydirectFieldTxfsslewShift = 14
	RegisterUsbphydirectFieldTxfsslewMask  = 0x4000
)

// GetTxfsslew TX_FSSLEW=0: Low speed slew rate TX_FSSLEW=1: Full speed slew rate
func (r *RegisterUsbphydirectType) GetTxfsslew() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbphydirectFieldTxfsslewMask) != 0
}

// SetTxfsslew TX_FSSLEW=0: Low speed slew rate TX_FSSLEW=1: Full speed slew rate
func (r *RegisterUsbphydirectType) SetTxfsslew(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbphydirectFieldTxfsslewMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbphydirectFieldTxfsslewMask)
	}
}

const (
	RegisterUsbphydirectFieldTxdiffmodeShift = 15
	RegisterUsbphydirectFieldTxdiffmodeMask  = 0x8000
)

// GetTxdiffmode TX_DIFFMODE=0: Single ended mode TX_DIFFMODE=1: Differential drive mode (TX_DM, TX_DM_OE ignored)
func (r *RegisterUsbphydirectType) GetTxdiffmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbphydirectFieldTxdiffmodeMask) != 0
}

// SetTxdiffmode TX_DIFFMODE=0: Single ended mode TX_DIFFMODE=1: Differential drive mode (TX_DM, TX_DM_OE ignored)
func (r *RegisterUsbphydirectType) SetTxdiffmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbphydirectFieldTxdiffmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbphydirectFieldTxdiffmodeMask)
	}
}

const (
	RegisterUsbphydirectFieldRxddShift = 16
	RegisterUsbphydirectFieldRxddMask  = 0x10000
)

// GetRxdd Differential RX
func (r *RegisterUsbphydirectType) GetRxdd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbphydirectFieldRxddMask) != 0
}

const (
	RegisterUsbphydirectFieldRxdpShift = 17
	RegisterUsbphydirectFieldRxdpMask  = 0x20000
)

// GetRxdp DPP pin state
func (r *RegisterUsbphydirectType) GetRxdp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbphydirectFieldRxdpMask) != 0
}

const (
	RegisterUsbphydirectFieldRxdmShift = 18
	RegisterUsbphydirectFieldRxdmMask  = 0x40000
)

// GetRxdm DPM pin state
func (r *RegisterUsbphydirectType) GetRxdm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbphydirectFieldRxdmMask) != 0
}

const (
	RegisterUsbphydirectFieldDpovcnShift = 19
	RegisterUsbphydirectFieldDpovcnMask  = 0x80000
)

// GetDpovcn DP overcurrent
func (r *RegisterUsbphydirectType) GetDpovcn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbphydirectFieldDpovcnMask) != 0
}

const (
	RegisterUsbphydirectFieldDmovcnShift = 20
	RegisterUsbphydirectFieldDmovcnMask  = 0x100000
)

// GetDmovcn DM overcurrent
func (r *RegisterUsbphydirectType) GetDmovcn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbphydirectFieldDmovcnMask) != 0
}

const (
	RegisterUsbphydirectFieldDpovvShift = 21
	RegisterUsbphydirectFieldDpovvMask  = 0x200000
)

// GetDpovv DP over voltage
func (r *RegisterUsbphydirectType) GetDpovv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbphydirectFieldDpovvMask) != 0
}

const (
	RegisterUsbphydirectFieldDmovvShift = 22
	RegisterUsbphydirectFieldDmovvMask  = 0x400000
)

// GetDmovv DM over voltage
func (r *RegisterUsbphydirectType) GetDmovv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbphydirectFieldDmovvMask) != 0
}

const (
	RegisterUsbphydirectFieldRxddoverrideShift = 23
	RegisterUsbphydirectFieldRxddoverrideMask  = 0x800000
)

// GetRxddoverride Override rx_dd value into controller
func (r *RegisterUsbphydirectType) GetRxddoverride() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbphydirectFieldRxddoverrideMask) != 0
}

// SetRxddoverride Override rx_dd value into controller
func (r *RegisterUsbphydirectType) SetRxddoverride(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbphydirectFieldRxddoverrideMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbphydirectFieldRxddoverrideMask)
	}
}

const (
	RegisterUsbphydirectFieldRxdpoverrideShift = 24
	RegisterUsbphydirectFieldRxdpoverrideMask  = 0x1000000
)

// GetRxdpoverride Override rx_dp value into controller
func (r *RegisterUsbphydirectType) GetRxdpoverride() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbphydirectFieldRxdpoverrideMask) != 0
}

// SetRxdpoverride Override rx_dp value into controller
func (r *RegisterUsbphydirectType) SetRxdpoverride(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbphydirectFieldRxdpoverrideMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbphydirectFieldRxdpoverrideMask)
	}
}

const (
	RegisterUsbphydirectFieldRxdmoverrideShift = 25
	RegisterUsbphydirectFieldRxdmoverrideMask  = 0x2000000
)

// GetRxdmoverride Override rx_dm value into controller
func (r *RegisterUsbphydirectType) GetRxdmoverride() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbphydirectFieldRxdmoverrideMask) != 0
}

// SetRxdmoverride Override rx_dm value into controller
func (r *RegisterUsbphydirectType) SetRxdmoverride(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbphydirectFieldRxdmoverrideMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbphydirectFieldRxdmoverrideMask)
	}
}

// RegisterUsbphydirectoverrideType Override enable for each control in usbphy_direct
type RegisterUsbphydirectoverrideType uint32

func (r *RegisterUsbphydirectoverrideType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsbphydirectoverrideType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsbphydirectoverrideType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsbphydirectoverrideType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsbphydirectoverrideType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUsbphydirectoverrideFieldDppulluphiseloverrideenShift = 0
	RegisterUsbphydirectoverrideFieldDppulluphiseloverrideenMask  = 0x1
)

func (r *RegisterUsbphydirectoverrideType) GetDppulluphiseloverrideen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbphydirectoverrideFieldDppulluphiseloverrideenMask) != 0
}

func (r *RegisterUsbphydirectoverrideType) SetDppulluphiseloverrideen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbphydirectoverrideFieldDppulluphiseloverrideenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbphydirectoverrideFieldDppulluphiseloverrideenMask)
	}
}

const (
	RegisterUsbphydirectoverrideFieldDmpulluphiseloverrideenShift = 1
	RegisterUsbphydirectoverrideFieldDmpulluphiseloverrideenMask  = 0x2
)

func (r *RegisterUsbphydirectoverrideType) GetDmpulluphiseloverrideen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbphydirectoverrideFieldDmpulluphiseloverrideenMask) != 0
}

func (r *RegisterUsbphydirectoverrideType) SetDmpulluphiseloverrideen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbphydirectoverrideFieldDmpulluphiseloverrideenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbphydirectoverrideFieldDmpulluphiseloverrideenMask)
	}
}

const (
	RegisterUsbphydirectoverrideFieldDppullupenoverrideenShift = 2
	RegisterUsbphydirectoverrideFieldDppullupenoverrideenMask  = 0x4
)

func (r *RegisterUsbphydirectoverrideType) GetDppullupenoverrideen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbphydirectoverrideFieldDppullupenoverrideenMask) != 0
}

func (r *RegisterUsbphydirectoverrideType) SetDppullupenoverrideen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbphydirectoverrideFieldDppullupenoverrideenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbphydirectoverrideFieldDppullupenoverrideenMask)
	}
}

const (
	RegisterUsbphydirectoverrideFieldDppulldnenoverrideenShift = 3
	RegisterUsbphydirectoverrideFieldDppulldnenoverrideenMask  = 0x8
)

func (r *RegisterUsbphydirectoverrideType) GetDppulldnenoverrideen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbphydirectoverrideFieldDppulldnenoverrideenMask) != 0
}

func (r *RegisterUsbphydirectoverrideType) SetDppulldnenoverrideen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbphydirectoverrideFieldDppulldnenoverrideenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbphydirectoverrideFieldDppulldnenoverrideenMask)
	}
}

const (
	RegisterUsbphydirectoverrideFieldDmpulldnenoverrideenShift = 4
	RegisterUsbphydirectoverrideFieldDmpulldnenoverrideenMask  = 0x10
)

func (r *RegisterUsbphydirectoverrideType) GetDmpulldnenoverrideen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbphydirectoverrideFieldDmpulldnenoverrideenMask) != 0
}

func (r *RegisterUsbphydirectoverrideType) SetDmpulldnenoverrideen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbphydirectoverrideFieldDmpulldnenoverrideenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbphydirectoverrideFieldDmpulldnenoverrideenMask)
	}
}

const (
	RegisterUsbphydirectoverrideFieldTxdpoeoverrideenShift = 5
	RegisterUsbphydirectoverrideFieldTxdpoeoverrideenMask  = 0x20
)

func (r *RegisterUsbphydirectoverrideType) GetTxdpoeoverrideen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbphydirectoverrideFieldTxdpoeoverrideenMask) != 0
}

func (r *RegisterUsbphydirectoverrideType) SetTxdpoeoverrideen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbphydirectoverrideFieldTxdpoeoverrideenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbphydirectoverrideFieldTxdpoeoverrideenMask)
	}
}

const (
	RegisterUsbphydirectoverrideFieldTxdmoeoverrideenShift = 6
	RegisterUsbphydirectoverrideFieldTxdmoeoverrideenMask  = 0x40
)

func (r *RegisterUsbphydirectoverrideType) GetTxdmoeoverrideen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbphydirectoverrideFieldTxdmoeoverrideenMask) != 0
}

func (r *RegisterUsbphydirectoverrideType) SetTxdmoeoverrideen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbphydirectoverrideFieldTxdmoeoverrideenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbphydirectoverrideFieldTxdmoeoverrideenMask)
	}
}

const (
	RegisterUsbphydirectoverrideFieldTxdpoverrideenShift = 7
	RegisterUsbphydirectoverrideFieldTxdpoverrideenMask  = 0x80
)

func (r *RegisterUsbphydirectoverrideType) GetTxdpoverrideen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbphydirectoverrideFieldTxdpoverrideenMask) != 0
}

func (r *RegisterUsbphydirectoverrideType) SetTxdpoverrideen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbphydirectoverrideFieldTxdpoverrideenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbphydirectoverrideFieldTxdpoverrideenMask)
	}
}

const (
	RegisterUsbphydirectoverrideFieldTxdmoverrideenShift = 8
	RegisterUsbphydirectoverrideFieldTxdmoverrideenMask  = 0x100
)

func (r *RegisterUsbphydirectoverrideType) GetTxdmoverrideen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbphydirectoverrideFieldTxdmoverrideenMask) != 0
}

func (r *RegisterUsbphydirectoverrideType) SetTxdmoverrideen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbphydirectoverrideFieldTxdmoverrideenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbphydirectoverrideFieldTxdmoverrideenMask)
	}
}

const (
	RegisterUsbphydirectoverrideFieldRxpdoverrideenShift = 9
	RegisterUsbphydirectoverrideFieldRxpdoverrideenMask  = 0x200
)

func (r *RegisterUsbphydirectoverrideType) GetRxpdoverrideen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbphydirectoverrideFieldRxpdoverrideenMask) != 0
}

func (r *RegisterUsbphydirectoverrideType) SetRxpdoverrideen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbphydirectoverrideFieldRxpdoverrideenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbphydirectoverrideFieldRxpdoverrideenMask)
	}
}

const (
	RegisterUsbphydirectoverrideFieldTxpdoverrideenShift = 10
	RegisterUsbphydirectoverrideFieldTxpdoverrideenMask  = 0x400
)

func (r *RegisterUsbphydirectoverrideType) GetTxpdoverrideen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbphydirectoverrideFieldTxpdoverrideenMask) != 0
}

func (r *RegisterUsbphydirectoverrideType) SetTxpdoverrideen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbphydirectoverrideFieldTxpdoverrideenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbphydirectoverrideFieldTxpdoverrideenMask)
	}
}

const (
	RegisterUsbphydirectoverrideFieldTxfsslewoverrideenShift = 11
	RegisterUsbphydirectoverrideFieldTxfsslewoverrideenMask  = 0x800
)

func (r *RegisterUsbphydirectoverrideType) GetTxfsslewoverrideen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbphydirectoverrideFieldTxfsslewoverrideenMask) != 0
}

func (r *RegisterUsbphydirectoverrideType) SetTxfsslewoverrideen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbphydirectoverrideFieldTxfsslewoverrideenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbphydirectoverrideFieldTxfsslewoverrideenMask)
	}
}

const (
	RegisterUsbphydirectoverrideFieldDmpullupoverrideenShift = 12
	RegisterUsbphydirectoverrideFieldDmpullupoverrideenMask  = 0x1000
)

func (r *RegisterUsbphydirectoverrideType) GetDmpullupoverrideen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbphydirectoverrideFieldDmpullupoverrideenMask) != 0
}

func (r *RegisterUsbphydirectoverrideType) SetDmpullupoverrideen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbphydirectoverrideFieldDmpullupoverrideenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbphydirectoverrideFieldDmpullupoverrideenMask)
	}
}

const (
	RegisterUsbphydirectoverrideFieldTxdiffmodeoverrideenShift = 15
	RegisterUsbphydirectoverrideFieldTxdiffmodeoverrideenMask  = 0x8000
)

func (r *RegisterUsbphydirectoverrideType) GetTxdiffmodeoverrideen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbphydirectoverrideFieldTxdiffmodeoverrideenMask) != 0
}

func (r *RegisterUsbphydirectoverrideType) SetTxdiffmodeoverrideen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbphydirectoverrideFieldTxdiffmodeoverrideenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbphydirectoverrideFieldTxdiffmodeoverrideenMask)
	}
}

const (
	RegisterUsbphydirectoverrideFieldRxddoverrideenShift = 16
	RegisterUsbphydirectoverrideFieldRxddoverrideenMask  = 0x10000
)

func (r *RegisterUsbphydirectoverrideType) GetRxddoverrideen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbphydirectoverrideFieldRxddoverrideenMask) != 0
}

func (r *RegisterUsbphydirectoverrideType) SetRxddoverrideen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbphydirectoverrideFieldRxddoverrideenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbphydirectoverrideFieldRxddoverrideenMask)
	}
}

const (
	RegisterUsbphydirectoverrideFieldRxdpoverrideenShift = 17
	RegisterUsbphydirectoverrideFieldRxdpoverrideenMask  = 0x20000
)

func (r *RegisterUsbphydirectoverrideType) GetRxdpoverrideen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbphydirectoverrideFieldRxdpoverrideenMask) != 0
}

func (r *RegisterUsbphydirectoverrideType) SetRxdpoverrideen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbphydirectoverrideFieldRxdpoverrideenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbphydirectoverrideFieldRxdpoverrideenMask)
	}
}

const (
	RegisterUsbphydirectoverrideFieldRxdmoverrideenShift = 18
	RegisterUsbphydirectoverrideFieldRxdmoverrideenMask  = 0x40000
)

func (r *RegisterUsbphydirectoverrideType) GetRxdmoverrideen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbphydirectoverrideFieldRxdmoverrideenMask) != 0
}

func (r *RegisterUsbphydirectoverrideType) SetRxdmoverrideen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbphydirectoverrideFieldRxdmoverrideenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbphydirectoverrideFieldRxdmoverrideenMask)
	}
}

// RegisterUsbphytrimType Used to adjust trim values of USB phy pull down resistors.
type RegisterUsbphytrimType uint32

func (r *RegisterUsbphytrimType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsbphytrimType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsbphytrimType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsbphytrimType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsbphytrimType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUsbphytrimFieldDppulldntrimShift = 0
	RegisterUsbphytrimFieldDppulldntrimMask  = 0x1f
)

// GetDppulldntrim Value to drive to USB PHY DP pulldown resistor trim control Experimental data suggests that the reset value will work, but this register allows adjustment if required
func (r *RegisterUsbphytrimType) GetDppulldntrim() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUsbphytrimFieldDppulldntrimMask) >> RegisterUsbphytrimFieldDppulldntrimShift)
}

// SetDppulldntrim Value to drive to USB PHY DP pulldown resistor trim control Experimental data suggests that the reset value will work, but this register allows adjustment if required
func (r *RegisterUsbphytrimType) SetDppulldntrim(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUsbphytrimFieldDppulldntrimMask)|(uint32(value)<<RegisterUsbphytrimFieldDppulldntrimShift))
}

const (
	RegisterUsbphytrimFieldDmpulldntrimShift = 8
	RegisterUsbphytrimFieldDmpulldntrimMask  = 0x1f00
)

// GetDmpulldntrim Value to drive to USB PHY DM pulldown resistor trim control Experimental data suggests that the reset value will work, but this register allows adjustment if required
func (r *RegisterUsbphytrimType) GetDmpulldntrim() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUsbphytrimFieldDmpulldntrimMask) >> RegisterUsbphytrimFieldDmpulldntrimShift)
}

// SetDmpulldntrim Value to drive to USB PHY DM pulldown resistor trim control Experimental data suggests that the reset value will work, but this register allows adjustment if required
func (r *RegisterUsbphytrimType) SetDmpulldntrim(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUsbphytrimFieldDmpulldntrimMask)|(uint32(value)<<RegisterUsbphytrimFieldDmpulldntrimShift))
}

// RegisterLinestatetuningType Used for debug only.
type RegisterLinestatetuningType uint32

func (r *RegisterLinestatetuningType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLinestatetuningType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLinestatetuningType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLinestatetuningType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLinestatetuningType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLinestatetuningFieldRcvdelayShift = 0
	RegisterLinestatetuningFieldRcvdelayMask  = 0x1
)

// GetRcvdelay Device - register the received data to account for hub bit dribble before EOP. Only affects certain hubs.
func (r *RegisterLinestatetuningType) GetRcvdelay() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLinestatetuningFieldRcvdelayMask) != 0
}

// SetRcvdelay Device - register the received data to account for hub bit dribble before EOP. Only affects certain hubs.
func (r *RegisterLinestatetuningType) SetRcvdelay(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLinestatetuningFieldRcvdelayMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLinestatetuningFieldRcvdelayMask)
	}
}

const (
	RegisterLinestatetuningFieldLinestatedelayShift = 1
	RegisterLinestatetuningFieldLinestatedelayMask  = 0x2
)

// GetLinestatedelay Device/Host - add an extra 1-bit debounce of linestate sampling.
func (r *RegisterLinestatetuningType) GetLinestatedelay() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLinestatetuningFieldLinestatedelayMask) != 0
}

// SetLinestatedelay Device/Host - add an extra 1-bit debounce of linestate sampling.
func (r *RegisterLinestatetuningType) SetLinestatedelay(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLinestatetuningFieldLinestatedelayMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLinestatetuningFieldLinestatedelayMask)
	}
}

const (
	RegisterLinestatetuningFieldMultihubfixShift = 2
	RegisterLinestatetuningFieldMultihubfixMask  = 0x4
)

// GetMultihubfix Host - increase inter-packet and turnaround timeouts to accommodate worst-case hub delays.
func (r *RegisterLinestatetuningType) GetMultihubfix() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLinestatetuningFieldMultihubfixMask) != 0
}

// SetMultihubfix Host - increase inter-packet and turnaround timeouts to accommodate worst-case hub delays.
func (r *RegisterLinestatetuningType) SetMultihubfix(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLinestatetuningFieldMultihubfixMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLinestatetuningFieldMultihubfixMask)
	}
}

const (
	RegisterLinestatetuningFieldDevbuffcontroldoublereadfixShift = 3
	RegisterLinestatetuningFieldDevbuffcontroldoublereadfixMask  = 0x8
)

// GetDevbuffcontroldoublereadfix Device - the controller FSM performs two reads of the buffer status memory address to avoid sampling metastable data. An enabled buffer is only used if both reads match.
func (r *RegisterLinestatetuningType) GetDevbuffcontroldoublereadfix() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLinestatetuningFieldDevbuffcontroldoublereadfixMask) != 0
}

// SetDevbuffcontroldoublereadfix Device - the controller FSM performs two reads of the buffer status memory address to avoid sampling metastable data. An enabled buffer is only used if both reads match.
func (r *RegisterLinestatetuningType) SetDevbuffcontroldoublereadfix(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLinestatetuningFieldDevbuffcontroldoublereadfixMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLinestatetuningFieldDevbuffcontroldoublereadfixMask)
	}
}

const (
	RegisterLinestatetuningFieldSierxbitstufffixShift = 4
	RegisterLinestatetuningFieldSierxbitstufffixMask  = 0x10
)

// GetSierxbitstufffix RX - when a bitstuff error is signalled by rx_dasm, unconditionally terminate RX decode to avoid a hang during certain packet phases.
func (r *RegisterLinestatetuningType) GetSierxbitstufffix() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLinestatetuningFieldSierxbitstufffixMask) != 0
}

// SetSierxbitstufffix RX - when a bitstuff error is signalled by rx_dasm, unconditionally terminate RX decode to avoid a hang during certain packet phases.
func (r *RegisterLinestatetuningType) SetSierxbitstufffix(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLinestatetuningFieldSierxbitstufffixMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLinestatetuningFieldSierxbitstufffixMask)
	}
}

const (
	RegisterLinestatetuningFieldSierxchatterse0fixShift = 5
	RegisterLinestatetuningFieldSierxchatterse0fixMask  = 0x20
)

// GetSierxchatterse0fix RX - when recovering from line chatter or bitstuff errors, treat SE0 as the end of chatter as well as 8 consecutive idle bits.
func (r *RegisterLinestatetuningType) GetSierxchatterse0fix() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLinestatetuningFieldSierxchatterse0fixMask) != 0
}

// SetSierxchatterse0fix RX - when recovering from line chatter or bitstuff errors, treat SE0 as the end of chatter as well as 8 consecutive idle bits.
func (r *RegisterLinestatetuningType) SetSierxchatterse0fix(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLinestatetuningFieldSierxchatterse0fixMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLinestatetuningFieldSierxchatterse0fixMask)
	}
}

const (
	RegisterLinestatetuningFieldDevrxerrquiesceShift = 6
	RegisterLinestatetuningFieldDevrxerrquiesceMask  = 0x40
)

// GetDevrxerrquiesce Device - suppress repeated errors until the device FSM is next in the process of decoding an inbound packet.
func (r *RegisterLinestatetuningType) GetDevrxerrquiesce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLinestatetuningFieldDevrxerrquiesceMask) != 0
}

// SetDevrxerrquiesce Device - suppress repeated errors until the device FSM is next in the process of decoding an inbound packet.
func (r *RegisterLinestatetuningType) SetDevrxerrquiesce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLinestatetuningFieldDevrxerrquiesceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLinestatetuningFieldDevrxerrquiesceMask)
	}
}

const (
	RegisterLinestatetuningFieldDevlswakefixShift = 7
	RegisterLinestatetuningFieldDevlswakefixMask  = 0x80
)

// GetDevlswakefix Device - exit suspend on any non-idle signalling, not qualified with a 1ms timer
func (r *RegisterLinestatetuningType) GetDevlswakefix() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLinestatetuningFieldDevlswakefixMask) != 0
}

// SetDevlswakefix Device - exit suspend on any non-idle signalling, not qualified with a 1ms timer
func (r *RegisterLinestatetuningType) SetDevlswakefix(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLinestatetuningFieldDevlswakefixMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLinestatetuningFieldDevlswakefixMask)
	}
}

const (
	RegisterLinestatetuningFieldSparefixShift = 8
	RegisterLinestatetuningFieldSparefixMask  = 0xf00
)

func (r *RegisterLinestatetuningType) GetSparefix() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLinestatetuningFieldSparefixMask) >> RegisterLinestatetuningFieldSparefixShift)
}

func (r *RegisterLinestatetuningType) SetSparefix(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLinestatetuningFieldSparefixMask)|(uint32(value)<<RegisterLinestatetuningFieldSparefixShift))
}

// RegisterIntrType Raw Interrupts
type RegisterIntrType uint32

func (r *RegisterIntrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntrFieldHostconndisShift = 0
	RegisterIntrFieldHostconndisMask  = 0x1
)

// GetHostconndis Host: raised when a device is connected or disconnected (i.e. when SIE_STATUS.SPEED changes). Cleared by writing to SIE_STATUS.SPEED
func (r *RegisterIntrType) GetHostconndis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldHostconndisMask) != 0
}

const (
	RegisterIntrFieldHostresumeShift = 1
	RegisterIntrFieldHostresumeMask  = 0x2
)

// GetHostresume Host: raised when a device wakes up the host. Cleared by writing to SIE_STATUS.RESUME
func (r *RegisterIntrType) GetHostresume() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldHostresumeMask) != 0
}

const (
	RegisterIntrFieldHostsofShift = 2
	RegisterIntrFieldHostsofMask  = 0x4
)

// GetHostsof Host: raised every time the host sends a SOF (Start of Frame). Cleared by reading SOF_RD
func (r *RegisterIntrType) GetHostsof() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldHostsofMask) != 0
}

const (
	RegisterIntrFieldTranscompleteShift = 3
	RegisterIntrFieldTranscompleteMask  = 0x8
)

// GetTranscomplete Raised every time SIE_STATUS.TRANS_COMPLETE is set. Clear by writing to this bit.
func (r *RegisterIntrType) GetTranscomplete() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldTranscompleteMask) != 0
}

const (
	RegisterIntrFieldBuffstatusShift = 4
	RegisterIntrFieldBuffstatusMask  = 0x10
)

// GetBuffstatus Raised when any bit in BUFF_STATUS is set. Clear by clearing all bits in BUFF_STATUS.
func (r *RegisterIntrType) GetBuffstatus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldBuffstatusMask) != 0
}

const (
	RegisterIntrFieldErrordataseqShift = 5
	RegisterIntrFieldErrordataseqMask  = 0x20
)

// GetErrordataseq Source: SIE_STATUS.DATA_SEQ_ERROR
func (r *RegisterIntrType) GetErrordataseq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldErrordataseqMask) != 0
}

const (
	RegisterIntrFieldErrorrxtimeoutShift = 6
	RegisterIntrFieldErrorrxtimeoutMask  = 0x40
)

// GetErrorrxtimeout Source: SIE_STATUS.RX_TIMEOUT
func (r *RegisterIntrType) GetErrorrxtimeout() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldErrorrxtimeoutMask) != 0
}

const (
	RegisterIntrFieldErrorrxoverflowShift = 7
	RegisterIntrFieldErrorrxoverflowMask  = 0x80
)

// GetErrorrxoverflow Source: SIE_STATUS.RX_OVERFLOW
func (r *RegisterIntrType) GetErrorrxoverflow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldErrorrxoverflowMask) != 0
}

const (
	RegisterIntrFieldErrorbitstuffShift = 8
	RegisterIntrFieldErrorbitstuffMask  = 0x100
)

// GetErrorbitstuff Source: SIE_STATUS.BIT_STUFF_ERROR
func (r *RegisterIntrType) GetErrorbitstuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldErrorbitstuffMask) != 0
}

const (
	RegisterIntrFieldErrorcrcShift = 9
	RegisterIntrFieldErrorcrcMask  = 0x200
)

// GetErrorcrc Source: SIE_STATUS.CRC_ERROR
func (r *RegisterIntrType) GetErrorcrc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldErrorcrcMask) != 0
}

const (
	RegisterIntrFieldStallShift = 10
	RegisterIntrFieldStallMask  = 0x400
)

// GetStall Source: SIE_STATUS.STALL_REC
func (r *RegisterIntrType) GetStall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldStallMask) != 0
}

const (
	RegisterIntrFieldVbusdetectShift = 11
	RegisterIntrFieldVbusdetectMask  = 0x800
)

// GetVbusdetect Source: SIE_STATUS.VBUS_DETECTED
func (r *RegisterIntrType) GetVbusdetect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldVbusdetectMask) != 0
}

const (
	RegisterIntrFieldBusresetShift = 12
	RegisterIntrFieldBusresetMask  = 0x1000
)

// GetBusreset Source: SIE_STATUS.BUS_RESET
func (r *RegisterIntrType) GetBusreset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldBusresetMask) != 0
}

const (
	RegisterIntrFieldDevconndisShift = 13
	RegisterIntrFieldDevconndisMask  = 0x2000
)

// GetDevconndis Set when the device connection state changes. Cleared by writing to SIE_STATUS.CONNECTED
func (r *RegisterIntrType) GetDevconndis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldDevconndisMask) != 0
}

const (
	RegisterIntrFieldDevsuspendShift = 14
	RegisterIntrFieldDevsuspendMask  = 0x4000
)

// GetDevsuspend Set when the device suspend state changes. Cleared by writing to SIE_STATUS.SUSPENDED
func (r *RegisterIntrType) GetDevsuspend() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldDevsuspendMask) != 0
}

const (
	RegisterIntrFieldDevresumefromhostShift = 15
	RegisterIntrFieldDevresumefromhostMask  = 0x8000
)

// GetDevresumefromhost Set when the device receives a resume from the host. Cleared by writing to SIE_STATUS.RESUME
func (r *RegisterIntrType) GetDevresumefromhost() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldDevresumefromhostMask) != 0
}

const (
	RegisterIntrFieldSetupreqShift = 16
	RegisterIntrFieldSetupreqMask  = 0x10000
)

// GetSetupreq Device. Source: SIE_STATUS.SETUP_REC
func (r *RegisterIntrType) GetSetupreq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldSetupreqMask) != 0
}

const (
	RegisterIntrFieldDevsofShift = 17
	RegisterIntrFieldDevsofMask  = 0x20000
)

// GetDevsof Set every time the device receives a SOF (Start of Frame) packet. Cleared by reading SOF_RD
func (r *RegisterIntrType) GetDevsof() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldDevsofMask) != 0
}

const (
	RegisterIntrFieldAbortdoneShift = 18
	RegisterIntrFieldAbortdoneMask  = 0x40000
)

// GetAbortdone Raised when any bit in ABORT_DONE is set. Clear by clearing all bits in ABORT_DONE.
func (r *RegisterIntrType) GetAbortdone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldAbortdoneMask) != 0
}

const (
	RegisterIntrFieldEpstallnakShift = 19
	RegisterIntrFieldEpstallnakMask  = 0x80000
)

// GetEpstallnak Raised when any bit in EP_STATUS_STALL_NAK is set. Clear by clearing all bits in EP_STATUS_STALL_NAK.
func (r *RegisterIntrType) GetEpstallnak() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldEpstallnakMask) != 0
}

const (
	RegisterIntrFieldRxshortpacketShift = 20
	RegisterIntrFieldRxshortpacketMask  = 0x100000
)

// GetRxshortpacket Source: SIE_STATUS.RX_SHORT_PACKET
func (r *RegisterIntrType) GetRxshortpacket() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldRxshortpacketMask) != 0
}

const (
	RegisterIntrFieldEndpointerrorShift = 21
	RegisterIntrFieldEndpointerrorMask  = 0x200000
)

// GetEndpointerror Source: SIE_STATUS.ENDPOINT_ERROR
func (r *RegisterIntrType) GetEndpointerror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldEndpointerrorMask) != 0
}

const (
	RegisterIntrFieldDevsmwatchdogfiredShift = 22
	RegisterIntrFieldDevsmwatchdogfiredMask  = 0x400000
)

// GetDevsmwatchdogfired Source: DEV_SM_WATCHDOG.FIRED
func (r *RegisterIntrType) GetDevsmwatchdogfired() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldDevsmwatchdogfiredMask) != 0
}

const (
	RegisterIntrFieldEpxstoppedonnakShift = 23
	RegisterIntrFieldEpxstoppedonnakMask  = 0x800000
)

// GetEpxstoppedonnak Source: NAK_POLL.EPX_STOPPED_ON_NAK
func (r *RegisterIntrType) GetEpxstoppedonnak() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldEpxstoppedonnakMask) != 0
}

// RegisterInteType Interrupt Enable
type RegisterInteType uint32

func (r *RegisterInteType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInteType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInteType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInteType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInteType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInteFieldHostconndisShift = 0
	RegisterInteFieldHostconndisMask  = 0x1
)

// GetHostconndis Host: raised when a device is connected or disconnected (i.e. when SIE_STATUS.SPEED changes). Cleared by writing to SIE_STATUS.SPEED
func (r *RegisterInteType) GetHostconndis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInteFieldHostconndisMask) != 0
}

// SetHostconndis Host: raised when a device is connected or disconnected (i.e. when SIE_STATUS.SPEED changes). Cleared by writing to SIE_STATUS.SPEED
func (r *RegisterInteType) SetHostconndis(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInteFieldHostconndisMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInteFieldHostconndisMask)
	}
}

const (
	RegisterInteFieldHostresumeShift = 1
	RegisterInteFieldHostresumeMask  = 0x2
)

// GetHostresume Host: raised when a device wakes up the host. Cleared by writing to SIE_STATUS.RESUME
func (r *RegisterInteType) GetHostresume() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInteFieldHostresumeMask) != 0
}

// SetHostresume Host: raised when a device wakes up the host. Cleared by writing to SIE_STATUS.RESUME
func (r *RegisterInteType) SetHostresume(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInteFieldHostresumeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInteFieldHostresumeMask)
	}
}

const (
	RegisterInteFieldHostsofShift = 2
	RegisterInteFieldHostsofMask  = 0x4
)

// GetHostsof Host: raised every time the host sends a SOF (Start of Frame). Cleared by reading SOF_RD
func (r *RegisterInteType) GetHostsof() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInteFieldHostsofMask) != 0
}

// SetHostsof Host: raised every time the host sends a SOF (Start of Frame). Cleared by reading SOF_RD
func (r *RegisterInteType) SetHostsof(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInteFieldHostsofMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInteFieldHostsofMask)
	}
}

const (
	RegisterInteFieldTranscompleteShift = 3
	RegisterInteFieldTranscompleteMask  = 0x8
)

// GetTranscomplete Raised every time SIE_STATUS.TRANS_COMPLETE is set. Clear by writing to this bit.
func (r *RegisterInteType) GetTranscomplete() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInteFieldTranscompleteMask) != 0
}

// SetTranscomplete Raised every time SIE_STATUS.TRANS_COMPLETE is set. Clear by writing to this bit.
func (r *RegisterInteType) SetTranscomplete(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInteFieldTranscompleteMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInteFieldTranscompleteMask)
	}
}

const (
	RegisterInteFieldBuffstatusShift = 4
	RegisterInteFieldBuffstatusMask  = 0x10
)

// GetBuffstatus Raised when any bit in BUFF_STATUS is set. Clear by clearing all bits in BUFF_STATUS.
func (r *RegisterInteType) GetBuffstatus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInteFieldBuffstatusMask) != 0
}

// SetBuffstatus Raised when any bit in BUFF_STATUS is set. Clear by clearing all bits in BUFF_STATUS.
func (r *RegisterInteType) SetBuffstatus(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInteFieldBuffstatusMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInteFieldBuffstatusMask)
	}
}

const (
	RegisterInteFieldErrordataseqShift = 5
	RegisterInteFieldErrordataseqMask  = 0x20
)

// GetErrordataseq Source: SIE_STATUS.DATA_SEQ_ERROR
func (r *RegisterInteType) GetErrordataseq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInteFieldErrordataseqMask) != 0
}

// SetErrordataseq Source: SIE_STATUS.DATA_SEQ_ERROR
func (r *RegisterInteType) SetErrordataseq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInteFieldErrordataseqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInteFieldErrordataseqMask)
	}
}

const (
	RegisterInteFieldErrorrxtimeoutShift = 6
	RegisterInteFieldErrorrxtimeoutMask  = 0x40
)

// GetErrorrxtimeout Source: SIE_STATUS.RX_TIMEOUT
func (r *RegisterInteType) GetErrorrxtimeout() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInteFieldErrorrxtimeoutMask) != 0
}

// SetErrorrxtimeout Source: SIE_STATUS.RX_TIMEOUT
func (r *RegisterInteType) SetErrorrxtimeout(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInteFieldErrorrxtimeoutMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInteFieldErrorrxtimeoutMask)
	}
}

const (
	RegisterInteFieldErrorrxoverflowShift = 7
	RegisterInteFieldErrorrxoverflowMask  = 0x80
)

// GetErrorrxoverflow Source: SIE_STATUS.RX_OVERFLOW
func (r *RegisterInteType) GetErrorrxoverflow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInteFieldErrorrxoverflowMask) != 0
}

// SetErrorrxoverflow Source: SIE_STATUS.RX_OVERFLOW
func (r *RegisterInteType) SetErrorrxoverflow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInteFieldErrorrxoverflowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInteFieldErrorrxoverflowMask)
	}
}

const (
	RegisterInteFieldErrorbitstuffShift = 8
	RegisterInteFieldErrorbitstuffMask  = 0x100
)

// GetErrorbitstuff Source: SIE_STATUS.BIT_STUFF_ERROR
func (r *RegisterInteType) GetErrorbitstuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInteFieldErrorbitstuffMask) != 0
}

// SetErrorbitstuff Source: SIE_STATUS.BIT_STUFF_ERROR
func (r *RegisterInteType) SetErrorbitstuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInteFieldErrorbitstuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInteFieldErrorbitstuffMask)
	}
}

const (
	RegisterInteFieldErrorcrcShift = 9
	RegisterInteFieldErrorcrcMask  = 0x200
)

// GetErrorcrc Source: SIE_STATUS.CRC_ERROR
func (r *RegisterInteType) GetErrorcrc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInteFieldErrorcrcMask) != 0
}

// SetErrorcrc Source: SIE_STATUS.CRC_ERROR
func (r *RegisterInteType) SetErrorcrc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInteFieldErrorcrcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInteFieldErrorcrcMask)
	}
}

const (
	RegisterInteFieldStallShift = 10
	RegisterInteFieldStallMask  = 0x400
)

// GetStall Source: SIE_STATUS.STALL_REC
func (r *RegisterInteType) GetStall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInteFieldStallMask) != 0
}

// SetStall Source: SIE_STATUS.STALL_REC
func (r *RegisterInteType) SetStall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInteFieldStallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInteFieldStallMask)
	}
}

const (
	RegisterInteFieldVbusdetectShift = 11
	RegisterInteFieldVbusdetectMask  = 0x800
)

// GetVbusdetect Source: SIE_STATUS.VBUS_DETECTED
func (r *RegisterInteType) GetVbusdetect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInteFieldVbusdetectMask) != 0
}

// SetVbusdetect Source: SIE_STATUS.VBUS_DETECTED
func (r *RegisterInteType) SetVbusdetect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInteFieldVbusdetectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInteFieldVbusdetectMask)
	}
}

const (
	RegisterInteFieldBusresetShift = 12
	RegisterInteFieldBusresetMask  = 0x1000
)

// GetBusreset Source: SIE_STATUS.BUS_RESET
func (r *RegisterInteType) GetBusreset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInteFieldBusresetMask) != 0
}

// SetBusreset Source: SIE_STATUS.BUS_RESET
func (r *RegisterInteType) SetBusreset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInteFieldBusresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInteFieldBusresetMask)
	}
}

const (
	RegisterInteFieldDevconndisShift = 13
	RegisterInteFieldDevconndisMask  = 0x2000
)

// GetDevconndis Set when the device connection state changes. Cleared by writing to SIE_STATUS.CONNECTED
func (r *RegisterInteType) GetDevconndis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInteFieldDevconndisMask) != 0
}

// SetDevconndis Set when the device connection state changes. Cleared by writing to SIE_STATUS.CONNECTED
func (r *RegisterInteType) SetDevconndis(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInteFieldDevconndisMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInteFieldDevconndisMask)
	}
}

const (
	RegisterInteFieldDevsuspendShift = 14
	RegisterInteFieldDevsuspendMask  = 0x4000
)

// GetDevsuspend Set when the device suspend state changes. Cleared by writing to SIE_STATUS.SUSPENDED
func (r *RegisterInteType) GetDevsuspend() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInteFieldDevsuspendMask) != 0
}

// SetDevsuspend Set when the device suspend state changes. Cleared by writing to SIE_STATUS.SUSPENDED
func (r *RegisterInteType) SetDevsuspend(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInteFieldDevsuspendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInteFieldDevsuspendMask)
	}
}

const (
	RegisterInteFieldDevresumefromhostShift = 15
	RegisterInteFieldDevresumefromhostMask  = 0x8000
)

// GetDevresumefromhost Set when the device receives a resume from the host. Cleared by writing to SIE_STATUS.RESUME
func (r *RegisterInteType) GetDevresumefromhost() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInteFieldDevresumefromhostMask) != 0
}

// SetDevresumefromhost Set when the device receives a resume from the host. Cleared by writing to SIE_STATUS.RESUME
func (r *RegisterInteType) SetDevresumefromhost(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInteFieldDevresumefromhostMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInteFieldDevresumefromhostMask)
	}
}

const (
	RegisterInteFieldSetupreqShift = 16
	RegisterInteFieldSetupreqMask  = 0x10000
)

// GetSetupreq Device. Source: SIE_STATUS.SETUP_REC
func (r *RegisterInteType) GetSetupreq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInteFieldSetupreqMask) != 0
}

// SetSetupreq Device. Source: SIE_STATUS.SETUP_REC
func (r *RegisterInteType) SetSetupreq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInteFieldSetupreqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInteFieldSetupreqMask)
	}
}

const (
	RegisterInteFieldDevsofShift = 17
	RegisterInteFieldDevsofMask  = 0x20000
)

// GetDevsof Set every time the device receives a SOF (Start of Frame) packet. Cleared by reading SOF_RD
func (r *RegisterInteType) GetDevsof() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInteFieldDevsofMask) != 0
}

// SetDevsof Set every time the device receives a SOF (Start of Frame) packet. Cleared by reading SOF_RD
func (r *RegisterInteType) SetDevsof(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInteFieldDevsofMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInteFieldDevsofMask)
	}
}

const (
	RegisterInteFieldAbortdoneShift = 18
	RegisterInteFieldAbortdoneMask  = 0x40000
)

// GetAbortdone Raised when any bit in ABORT_DONE is set. Clear by clearing all bits in ABORT_DONE.
func (r *RegisterInteType) GetAbortdone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInteFieldAbortdoneMask) != 0
}

// SetAbortdone Raised when any bit in ABORT_DONE is set. Clear by clearing all bits in ABORT_DONE.
func (r *RegisterInteType) SetAbortdone(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInteFieldAbortdoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInteFieldAbortdoneMask)
	}
}

const (
	RegisterInteFieldEpstallnakShift = 19
	RegisterInteFieldEpstallnakMask  = 0x80000
)

// GetEpstallnak Raised when any bit in EP_STATUS_STALL_NAK is set. Clear by clearing all bits in EP_STATUS_STALL_NAK.
func (r *RegisterInteType) GetEpstallnak() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInteFieldEpstallnakMask) != 0
}

// SetEpstallnak Raised when any bit in EP_STATUS_STALL_NAK is set. Clear by clearing all bits in EP_STATUS_STALL_NAK.
func (r *RegisterInteType) SetEpstallnak(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInteFieldEpstallnakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInteFieldEpstallnakMask)
	}
}

const (
	RegisterInteFieldRxshortpacketShift = 20
	RegisterInteFieldRxshortpacketMask  = 0x100000
)

// GetRxshortpacket Source: SIE_STATUS.RX_SHORT_PACKET
func (r *RegisterInteType) GetRxshortpacket() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInteFieldRxshortpacketMask) != 0
}

// SetRxshortpacket Source: SIE_STATUS.RX_SHORT_PACKET
func (r *RegisterInteType) SetRxshortpacket(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInteFieldRxshortpacketMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInteFieldRxshortpacketMask)
	}
}

const (
	RegisterInteFieldEndpointerrorShift = 21
	RegisterInteFieldEndpointerrorMask  = 0x200000
)

// GetEndpointerror Source: SIE_STATUS.ENDPOINT_ERROR
func (r *RegisterInteType) GetEndpointerror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInteFieldEndpointerrorMask) != 0
}

// SetEndpointerror Source: SIE_STATUS.ENDPOINT_ERROR
func (r *RegisterInteType) SetEndpointerror(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInteFieldEndpointerrorMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInteFieldEndpointerrorMask)
	}
}

const (
	RegisterInteFieldDevsmwatchdogfiredShift = 22
	RegisterInteFieldDevsmwatchdogfiredMask  = 0x400000
)

// GetDevsmwatchdogfired Source: DEV_SM_WATCHDOG.FIRED
func (r *RegisterInteType) GetDevsmwatchdogfired() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInteFieldDevsmwatchdogfiredMask) != 0
}

// SetDevsmwatchdogfired Source: DEV_SM_WATCHDOG.FIRED
func (r *RegisterInteType) SetDevsmwatchdogfired(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInteFieldDevsmwatchdogfiredMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInteFieldDevsmwatchdogfiredMask)
	}
}

const (
	RegisterInteFieldEpxstoppedonnakShift = 23
	RegisterInteFieldEpxstoppedonnakMask  = 0x800000
)

// GetEpxstoppedonnak Source: NAK_POLL.EPX_STOPPED_ON_NAK
func (r *RegisterInteType) GetEpxstoppedonnak() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInteFieldEpxstoppedonnakMask) != 0
}

// SetEpxstoppedonnak Source: NAK_POLL.EPX_STOPPED_ON_NAK
func (r *RegisterInteType) SetEpxstoppedonnak(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInteFieldEpxstoppedonnakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInteFieldEpxstoppedonnakMask)
	}
}

// RegisterIntfType Interrupt Force
type RegisterIntfType uint32

func (r *RegisterIntfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntfFieldHostconndisShift = 0
	RegisterIntfFieldHostconndisMask  = 0x1
)

// GetHostconndis Host: raised when a device is connected or disconnected (i.e. when SIE_STATUS.SPEED changes). Cleared by writing to SIE_STATUS.SPEED
func (r *RegisterIntfType) GetHostconndis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntfFieldHostconndisMask) != 0
}

// SetHostconndis Host: raised when a device is connected or disconnected (i.e. when SIE_STATUS.SPEED changes). Cleared by writing to SIE_STATUS.SPEED
func (r *RegisterIntfType) SetHostconndis(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntfFieldHostconndisMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntfFieldHostconndisMask)
	}
}

const (
	RegisterIntfFieldHostresumeShift = 1
	RegisterIntfFieldHostresumeMask  = 0x2
)

// GetHostresume Host: raised when a device wakes up the host. Cleared by writing to SIE_STATUS.RESUME
func (r *RegisterIntfType) GetHostresume() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntfFieldHostresumeMask) != 0
}

// SetHostresume Host: raised when a device wakes up the host. Cleared by writing to SIE_STATUS.RESUME
func (r *RegisterIntfType) SetHostresume(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntfFieldHostresumeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntfFieldHostresumeMask)
	}
}

const (
	RegisterIntfFieldHostsofShift = 2
	RegisterIntfFieldHostsofMask  = 0x4
)

// GetHostsof Host: raised every time the host sends a SOF (Start of Frame). Cleared by reading SOF_RD
func (r *RegisterIntfType) GetHostsof() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntfFieldHostsofMask) != 0
}

// SetHostsof Host: raised every time the host sends a SOF (Start of Frame). Cleared by reading SOF_RD
func (r *RegisterIntfType) SetHostsof(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntfFieldHostsofMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntfFieldHostsofMask)
	}
}

const (
	RegisterIntfFieldTranscompleteShift = 3
	RegisterIntfFieldTranscompleteMask  = 0x8
)

// GetTranscomplete Raised every time SIE_STATUS.TRANS_COMPLETE is set. Clear by writing to this bit.
func (r *RegisterIntfType) GetTranscomplete() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntfFieldTranscompleteMask) != 0
}

// SetTranscomplete Raised every time SIE_STATUS.TRANS_COMPLETE is set. Clear by writing to this bit.
func (r *RegisterIntfType) SetTranscomplete(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntfFieldTranscompleteMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntfFieldTranscompleteMask)
	}
}

const (
	RegisterIntfFieldBuffstatusShift = 4
	RegisterIntfFieldBuffstatusMask  = 0x10
)

// GetBuffstatus Raised when any bit in BUFF_STATUS is set. Clear by clearing all bits in BUFF_STATUS.
func (r *RegisterIntfType) GetBuffstatus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntfFieldBuffstatusMask) != 0
}

// SetBuffstatus Raised when any bit in BUFF_STATUS is set. Clear by clearing all bits in BUFF_STATUS.
func (r *RegisterIntfType) SetBuffstatus(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntfFieldBuffstatusMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntfFieldBuffstatusMask)
	}
}

const (
	RegisterIntfFieldErrordataseqShift = 5
	RegisterIntfFieldErrordataseqMask  = 0x20
)

// GetErrordataseq Source: SIE_STATUS.DATA_SEQ_ERROR
func (r *RegisterIntfType) GetErrordataseq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntfFieldErrordataseqMask) != 0
}

// SetErrordataseq Source: SIE_STATUS.DATA_SEQ_ERROR
func (r *RegisterIntfType) SetErrordataseq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntfFieldErrordataseqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntfFieldErrordataseqMask)
	}
}

const (
	RegisterIntfFieldErrorrxtimeoutShift = 6
	RegisterIntfFieldErrorrxtimeoutMask  = 0x40
)

// GetErrorrxtimeout Source: SIE_STATUS.RX_TIMEOUT
func (r *RegisterIntfType) GetErrorrxtimeout() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntfFieldErrorrxtimeoutMask) != 0
}

// SetErrorrxtimeout Source: SIE_STATUS.RX_TIMEOUT
func (r *RegisterIntfType) SetErrorrxtimeout(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntfFieldErrorrxtimeoutMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntfFieldErrorrxtimeoutMask)
	}
}

const (
	RegisterIntfFieldErrorrxoverflowShift = 7
	RegisterIntfFieldErrorrxoverflowMask  = 0x80
)

// GetErrorrxoverflow Source: SIE_STATUS.RX_OVERFLOW
func (r *RegisterIntfType) GetErrorrxoverflow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntfFieldErrorrxoverflowMask) != 0
}

// SetErrorrxoverflow Source: SIE_STATUS.RX_OVERFLOW
func (r *RegisterIntfType) SetErrorrxoverflow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntfFieldErrorrxoverflowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntfFieldErrorrxoverflowMask)
	}
}

const (
	RegisterIntfFieldErrorbitstuffShift = 8
	RegisterIntfFieldErrorbitstuffMask  = 0x100
)

// GetErrorbitstuff Source: SIE_STATUS.BIT_STUFF_ERROR
func (r *RegisterIntfType) GetErrorbitstuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntfFieldErrorbitstuffMask) != 0
}

// SetErrorbitstuff Source: SIE_STATUS.BIT_STUFF_ERROR
func (r *RegisterIntfType) SetErrorbitstuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntfFieldErrorbitstuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntfFieldErrorbitstuffMask)
	}
}

const (
	RegisterIntfFieldErrorcrcShift = 9
	RegisterIntfFieldErrorcrcMask  = 0x200
)

// GetErrorcrc Source: SIE_STATUS.CRC_ERROR
func (r *RegisterIntfType) GetErrorcrc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntfFieldErrorcrcMask) != 0
}

// SetErrorcrc Source: SIE_STATUS.CRC_ERROR
func (r *RegisterIntfType) SetErrorcrc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntfFieldErrorcrcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntfFieldErrorcrcMask)
	}
}

const (
	RegisterIntfFieldStallShift = 10
	RegisterIntfFieldStallMask  = 0x400
)

// GetStall Source: SIE_STATUS.STALL_REC
func (r *RegisterIntfType) GetStall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntfFieldStallMask) != 0
}

// SetStall Source: SIE_STATUS.STALL_REC
func (r *RegisterIntfType) SetStall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntfFieldStallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntfFieldStallMask)
	}
}

const (
	RegisterIntfFieldVbusdetectShift = 11
	RegisterIntfFieldVbusdetectMask  = 0x800
)

// GetVbusdetect Source: SIE_STATUS.VBUS_DETECTED
func (r *RegisterIntfType) GetVbusdetect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntfFieldVbusdetectMask) != 0
}

// SetVbusdetect Source: SIE_STATUS.VBUS_DETECTED
func (r *RegisterIntfType) SetVbusdetect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntfFieldVbusdetectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntfFieldVbusdetectMask)
	}
}

const (
	RegisterIntfFieldBusresetShift = 12
	RegisterIntfFieldBusresetMask  = 0x1000
)

// GetBusreset Source: SIE_STATUS.BUS_RESET
func (r *RegisterIntfType) GetBusreset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntfFieldBusresetMask) != 0
}

// SetBusreset Source: SIE_STATUS.BUS_RESET
func (r *RegisterIntfType) SetBusreset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntfFieldBusresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntfFieldBusresetMask)
	}
}

const (
	RegisterIntfFieldDevconndisShift = 13
	RegisterIntfFieldDevconndisMask  = 0x2000
)

// GetDevconndis Set when the device connection state changes. Cleared by writing to SIE_STATUS.CONNECTED
func (r *RegisterIntfType) GetDevconndis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntfFieldDevconndisMask) != 0
}

// SetDevconndis Set when the device connection state changes. Cleared by writing to SIE_STATUS.CONNECTED
func (r *RegisterIntfType) SetDevconndis(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntfFieldDevconndisMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntfFieldDevconndisMask)
	}
}

const (
	RegisterIntfFieldDevsuspendShift = 14
	RegisterIntfFieldDevsuspendMask  = 0x4000
)

// GetDevsuspend Set when the device suspend state changes. Cleared by writing to SIE_STATUS.SUSPENDED
func (r *RegisterIntfType) GetDevsuspend() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntfFieldDevsuspendMask) != 0
}

// SetDevsuspend Set when the device suspend state changes. Cleared by writing to SIE_STATUS.SUSPENDED
func (r *RegisterIntfType) SetDevsuspend(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntfFieldDevsuspendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntfFieldDevsuspendMask)
	}
}

const (
	RegisterIntfFieldDevresumefromhostShift = 15
	RegisterIntfFieldDevresumefromhostMask  = 0x8000
)

// GetDevresumefromhost Set when the device receives a resume from the host. Cleared by writing to SIE_STATUS.RESUME
func (r *RegisterIntfType) GetDevresumefromhost() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntfFieldDevresumefromhostMask) != 0
}

// SetDevresumefromhost Set when the device receives a resume from the host. Cleared by writing to SIE_STATUS.RESUME
func (r *RegisterIntfType) SetDevresumefromhost(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntfFieldDevresumefromhostMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntfFieldDevresumefromhostMask)
	}
}

const (
	RegisterIntfFieldSetupreqShift = 16
	RegisterIntfFieldSetupreqMask  = 0x10000
)

// GetSetupreq Device. Source: SIE_STATUS.SETUP_REC
func (r *RegisterIntfType) GetSetupreq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntfFieldSetupreqMask) != 0
}

// SetSetupreq Device. Source: SIE_STATUS.SETUP_REC
func (r *RegisterIntfType) SetSetupreq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntfFieldSetupreqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntfFieldSetupreqMask)
	}
}

const (
	RegisterIntfFieldDevsofShift = 17
	RegisterIntfFieldDevsofMask  = 0x20000
)

// GetDevsof Set every time the device receives a SOF (Start of Frame) packet. Cleared by reading SOF_RD
func (r *RegisterIntfType) GetDevsof() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntfFieldDevsofMask) != 0
}

// SetDevsof Set every time the device receives a SOF (Start of Frame) packet. Cleared by reading SOF_RD
func (r *RegisterIntfType) SetDevsof(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntfFieldDevsofMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntfFieldDevsofMask)
	}
}

const (
	RegisterIntfFieldAbortdoneShift = 18
	RegisterIntfFieldAbortdoneMask  = 0x40000
)

// GetAbortdone Raised when any bit in ABORT_DONE is set. Clear by clearing all bits in ABORT_DONE.
func (r *RegisterIntfType) GetAbortdone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntfFieldAbortdoneMask) != 0
}

// SetAbortdone Raised when any bit in ABORT_DONE is set. Clear by clearing all bits in ABORT_DONE.
func (r *RegisterIntfType) SetAbortdone(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntfFieldAbortdoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntfFieldAbortdoneMask)
	}
}

const (
	RegisterIntfFieldEpstallnakShift = 19
	RegisterIntfFieldEpstallnakMask  = 0x80000
)

// GetEpstallnak Raised when any bit in EP_STATUS_STALL_NAK is set. Clear by clearing all bits in EP_STATUS_STALL_NAK.
func (r *RegisterIntfType) GetEpstallnak() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntfFieldEpstallnakMask) != 0
}

// SetEpstallnak Raised when any bit in EP_STATUS_STALL_NAK is set. Clear by clearing all bits in EP_STATUS_STALL_NAK.
func (r *RegisterIntfType) SetEpstallnak(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntfFieldEpstallnakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntfFieldEpstallnakMask)
	}
}

const (
	RegisterIntfFieldRxshortpacketShift = 20
	RegisterIntfFieldRxshortpacketMask  = 0x100000
)

// GetRxshortpacket Source: SIE_STATUS.RX_SHORT_PACKET
func (r *RegisterIntfType) GetRxshortpacket() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntfFieldRxshortpacketMask) != 0
}

// SetRxshortpacket Source: SIE_STATUS.RX_SHORT_PACKET
func (r *RegisterIntfType) SetRxshortpacket(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntfFieldRxshortpacketMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntfFieldRxshortpacketMask)
	}
}

const (
	RegisterIntfFieldEndpointerrorShift = 21
	RegisterIntfFieldEndpointerrorMask  = 0x200000
)

// GetEndpointerror Source: SIE_STATUS.ENDPOINT_ERROR
func (r *RegisterIntfType) GetEndpointerror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntfFieldEndpointerrorMask) != 0
}

// SetEndpointerror Source: SIE_STATUS.ENDPOINT_ERROR
func (r *RegisterIntfType) SetEndpointerror(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntfFieldEndpointerrorMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntfFieldEndpointerrorMask)
	}
}

const (
	RegisterIntfFieldDevsmwatchdogfiredShift = 22
	RegisterIntfFieldDevsmwatchdogfiredMask  = 0x400000
)

// GetDevsmwatchdogfired Source: DEV_SM_WATCHDOG.FIRED
func (r *RegisterIntfType) GetDevsmwatchdogfired() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntfFieldDevsmwatchdogfiredMask) != 0
}

// SetDevsmwatchdogfired Source: DEV_SM_WATCHDOG.FIRED
func (r *RegisterIntfType) SetDevsmwatchdogfired(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntfFieldDevsmwatchdogfiredMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntfFieldDevsmwatchdogfiredMask)
	}
}

const (
	RegisterIntfFieldEpxstoppedonnakShift = 23
	RegisterIntfFieldEpxstoppedonnakMask  = 0x800000
)

// GetEpxstoppedonnak Source: NAK_POLL.EPX_STOPPED_ON_NAK
func (r *RegisterIntfType) GetEpxstoppedonnak() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntfFieldEpxstoppedonnakMask) != 0
}

// SetEpxstoppedonnak Source: NAK_POLL.EPX_STOPPED_ON_NAK
func (r *RegisterIntfType) SetEpxstoppedonnak(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntfFieldEpxstoppedonnakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntfFieldEpxstoppedonnakMask)
	}
}

// RegisterIntsType Interrupt status after masking & forcing
type RegisterIntsType uint32

func (r *RegisterIntsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntsFieldHostconndisShift = 0
	RegisterIntsFieldHostconndisMask  = 0x1
)

// GetHostconndis Host: raised when a device is connected or disconnected (i.e. when SIE_STATUS.SPEED changes). Cleared by writing to SIE_STATUS.SPEED
func (r *RegisterIntsType) GetHostconndis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsFieldHostconndisMask) != 0
}

const (
	RegisterIntsFieldHostresumeShift = 1
	RegisterIntsFieldHostresumeMask  = 0x2
)

// GetHostresume Host: raised when a device wakes up the host. Cleared by writing to SIE_STATUS.RESUME
func (r *RegisterIntsType) GetHostresume() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsFieldHostresumeMask) != 0
}

const (
	RegisterIntsFieldHostsofShift = 2
	RegisterIntsFieldHostsofMask  = 0x4
)

// GetHostsof Host: raised every time the host sends a SOF (Start of Frame). Cleared by reading SOF_RD
func (r *RegisterIntsType) GetHostsof() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsFieldHostsofMask) != 0
}

const (
	RegisterIntsFieldTranscompleteShift = 3
	RegisterIntsFieldTranscompleteMask  = 0x8
)

// GetTranscomplete Raised every time SIE_STATUS.TRANS_COMPLETE is set. Clear by writing to this bit.
func (r *RegisterIntsType) GetTranscomplete() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsFieldTranscompleteMask) != 0
}

const (
	RegisterIntsFieldBuffstatusShift = 4
	RegisterIntsFieldBuffstatusMask  = 0x10
)

// GetBuffstatus Raised when any bit in BUFF_STATUS is set. Clear by clearing all bits in BUFF_STATUS.
func (r *RegisterIntsType) GetBuffstatus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsFieldBuffstatusMask) != 0
}

const (
	RegisterIntsFieldErrordataseqShift = 5
	RegisterIntsFieldErrordataseqMask  = 0x20
)

// GetErrordataseq Source: SIE_STATUS.DATA_SEQ_ERROR
func (r *RegisterIntsType) GetErrordataseq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsFieldErrordataseqMask) != 0
}

const (
	RegisterIntsFieldErrorrxtimeoutShift = 6
	RegisterIntsFieldErrorrxtimeoutMask  = 0x40
)

// GetErrorrxtimeout Source: SIE_STATUS.RX_TIMEOUT
func (r *RegisterIntsType) GetErrorrxtimeout() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsFieldErrorrxtimeoutMask) != 0
}

const (
	RegisterIntsFieldErrorrxoverflowShift = 7
	RegisterIntsFieldErrorrxoverflowMask  = 0x80
)

// GetErrorrxoverflow Source: SIE_STATUS.RX_OVERFLOW
func (r *RegisterIntsType) GetErrorrxoverflow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsFieldErrorrxoverflowMask) != 0
}

const (
	RegisterIntsFieldErrorbitstuffShift = 8
	RegisterIntsFieldErrorbitstuffMask  = 0x100
)

// GetErrorbitstuff Source: SIE_STATUS.BIT_STUFF_ERROR
func (r *RegisterIntsType) GetErrorbitstuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsFieldErrorbitstuffMask) != 0
}

const (
	RegisterIntsFieldErrorcrcShift = 9
	RegisterIntsFieldErrorcrcMask  = 0x200
)

// GetErrorcrc Source: SIE_STATUS.CRC_ERROR
func (r *RegisterIntsType) GetErrorcrc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsFieldErrorcrcMask) != 0
}

const (
	RegisterIntsFieldStallShift = 10
	RegisterIntsFieldStallMask  = 0x400
)

// GetStall Source: SIE_STATUS.STALL_REC
func (r *RegisterIntsType) GetStall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsFieldStallMask) != 0
}

const (
	RegisterIntsFieldVbusdetectShift = 11
	RegisterIntsFieldVbusdetectMask  = 0x800
)

// GetVbusdetect Source: SIE_STATUS.VBUS_DETECTED
func (r *RegisterIntsType) GetVbusdetect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsFieldVbusdetectMask) != 0
}

const (
	RegisterIntsFieldBusresetShift = 12
	RegisterIntsFieldBusresetMask  = 0x1000
)

// GetBusreset Source: SIE_STATUS.BUS_RESET
func (r *RegisterIntsType) GetBusreset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsFieldBusresetMask) != 0
}

const (
	RegisterIntsFieldDevconndisShift = 13
	RegisterIntsFieldDevconndisMask  = 0x2000
)

// GetDevconndis Set when the device connection state changes. Cleared by writing to SIE_STATUS.CONNECTED
func (r *RegisterIntsType) GetDevconndis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsFieldDevconndisMask) != 0
}

const (
	RegisterIntsFieldDevsuspendShift = 14
	RegisterIntsFieldDevsuspendMask  = 0x4000
)

// GetDevsuspend Set when the device suspend state changes. Cleared by writing to SIE_STATUS.SUSPENDED
func (r *RegisterIntsType) GetDevsuspend() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsFieldDevsuspendMask) != 0
}

const (
	RegisterIntsFieldDevresumefromhostShift = 15
	RegisterIntsFieldDevresumefromhostMask  = 0x8000
)

// GetDevresumefromhost Set when the device receives a resume from the host. Cleared by writing to SIE_STATUS.RESUME
func (r *RegisterIntsType) GetDevresumefromhost() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsFieldDevresumefromhostMask) != 0
}

const (
	RegisterIntsFieldSetupreqShift = 16
	RegisterIntsFieldSetupreqMask  = 0x10000
)

// GetSetupreq Device. Source: SIE_STATUS.SETUP_REC
func (r *RegisterIntsType) GetSetupreq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsFieldSetupreqMask) != 0
}

const (
	RegisterIntsFieldDevsofShift = 17
	RegisterIntsFieldDevsofMask  = 0x20000
)

// GetDevsof Set every time the device receives a SOF (Start of Frame) packet. Cleared by reading SOF_RD
func (r *RegisterIntsType) GetDevsof() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsFieldDevsofMask) != 0
}

const (
	RegisterIntsFieldAbortdoneShift = 18
	RegisterIntsFieldAbortdoneMask  = 0x40000
)

// GetAbortdone Raised when any bit in ABORT_DONE is set. Clear by clearing all bits in ABORT_DONE.
func (r *RegisterIntsType) GetAbortdone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsFieldAbortdoneMask) != 0
}

const (
	RegisterIntsFieldEpstallnakShift = 19
	RegisterIntsFieldEpstallnakMask  = 0x80000
)

// GetEpstallnak Raised when any bit in EP_STATUS_STALL_NAK is set. Clear by clearing all bits in EP_STATUS_STALL_NAK.
func (r *RegisterIntsType) GetEpstallnak() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsFieldEpstallnakMask) != 0
}

const (
	RegisterIntsFieldRxshortpacketShift = 20
	RegisterIntsFieldRxshortpacketMask  = 0x100000
)

// GetRxshortpacket Source: SIE_STATUS.RX_SHORT_PACKET
func (r *RegisterIntsType) GetRxshortpacket() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsFieldRxshortpacketMask) != 0
}

const (
	RegisterIntsFieldEndpointerrorShift = 21
	RegisterIntsFieldEndpointerrorMask  = 0x200000
)

// GetEndpointerror Source: SIE_STATUS.ENDPOINT_ERROR
func (r *RegisterIntsType) GetEndpointerror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsFieldEndpointerrorMask) != 0
}

const (
	RegisterIntsFieldDevsmwatchdogfiredShift = 22
	RegisterIntsFieldDevsmwatchdogfiredMask  = 0x400000
)

// GetDevsmwatchdogfired Source: DEV_SM_WATCHDOG.FIRED
func (r *RegisterIntsType) GetDevsmwatchdogfired() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsFieldDevsmwatchdogfiredMask) != 0
}

const (
	RegisterIntsFieldEpxstoppedonnakShift = 23
	RegisterIntsFieldEpxstoppedonnakMask  = 0x800000
)

// GetEpxstoppedonnak Source: NAK_POLL.EPX_STOPPED_ON_NAK
func (r *RegisterIntsType) GetEpxstoppedonnak() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsFieldEpxstoppedonnakMask) != 0
}

// RegisterSoftimestamprawType Device only. Raw value of free-running PHY clock counter @48MHz. Used to calculate time between SOF events.
type RegisterSoftimestamprawType uint32

func (r *RegisterSoftimestamprawType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSoftimestamprawType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSoftimestamprawType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSoftimestamprawType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSoftimestamprawType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSoftimestamprawFieldSoftimestamprawShift = 0
	RegisterSoftimestamprawFieldSoftimestamprawMask  = 0x1fffff
)

func (r *RegisterSoftimestamprawType) GetSoftimestampraw() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSoftimestamprawFieldSoftimestamprawMask) >> RegisterSoftimestamprawFieldSoftimestamprawShift)
}

// RegisterSoftimestamplastType Device only. Value of free-running PHY clock counter @48MHz when last SOF event occurred.
type RegisterSoftimestamplastType uint32

func (r *RegisterSoftimestamplastType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSoftimestamplastType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSoftimestamplastType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSoftimestamplastType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSoftimestamplastType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSoftimestamplastFieldSoftimestamplastShift = 0
	RegisterSoftimestamplastFieldSoftimestamplastMask  = 0x1fffff
)

func (r *RegisterSoftimestamplastType) GetSoftimestamplast() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSoftimestamplastFieldSoftimestamplastMask) >> RegisterSoftimestamplastFieldSoftimestamplastShift)
}

type RegisterSmstateType uint32

func (r *RegisterSmstateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSmstateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSmstateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSmstateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSmstateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSmstateFieldStateShift = 0
	RegisterSmstateFieldStateMask  = 0x1f
)

func (r *RegisterSmstateType) GetState() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSmstateFieldStateMask) >> RegisterSmstateFieldStateShift)
}

const (
	RegisterSmstateFieldBcstateShift = 5
	RegisterSmstateFieldBcstateMask  = 0xe0
)

func (r *RegisterSmstateType) GetBcstate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSmstateFieldBcstateMask) >> RegisterSmstateFieldBcstateShift)
}

const (
	RegisterSmstateFieldRxdasmShift = 8
	RegisterSmstateFieldRxdasmMask  = 0xf00
)

func (r *RegisterSmstateType) GetRxdasm() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSmstateFieldRxdasmMask) >> RegisterSmstateFieldRxdasmShift)
}

// RegisterEptxerrorType TX error count for each endpoint. Write to each field to reset the counter to 0.
type RegisterEptxerrorType uint32

func (r *RegisterEptxerrorType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEptxerrorType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEptxerrorType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEptxerrorType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEptxerrorType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEptxerrorFieldEp0Shift = 0
	RegisterEptxerrorFieldEp0Mask  = 0x3
)

func (r *RegisterEptxerrorType) GetEp0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEptxerrorFieldEp0Mask) >> RegisterEptxerrorFieldEp0Shift)
}

func (r *RegisterEptxerrorType) SetEp0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEptxerrorFieldEp0Mask)|(uint32(value)<<RegisterEptxerrorFieldEp0Shift))
}

const (
	RegisterEptxerrorFieldEp1Shift = 2
	RegisterEptxerrorFieldEp1Mask  = 0xc
)

func (r *RegisterEptxerrorType) GetEp1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEptxerrorFieldEp1Mask) >> RegisterEptxerrorFieldEp1Shift)
}

func (r *RegisterEptxerrorType) SetEp1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEptxerrorFieldEp1Mask)|(uint32(value)<<RegisterEptxerrorFieldEp1Shift))
}

const (
	RegisterEptxerrorFieldEp2Shift = 4
	RegisterEptxerrorFieldEp2Mask  = 0x30
)

func (r *RegisterEptxerrorType) GetEp2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEptxerrorFieldEp2Mask) >> RegisterEptxerrorFieldEp2Shift)
}

func (r *RegisterEptxerrorType) SetEp2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEptxerrorFieldEp2Mask)|(uint32(value)<<RegisterEptxerrorFieldEp2Shift))
}

const (
	RegisterEptxerrorFieldEp3Shift = 6
	RegisterEptxerrorFieldEp3Mask  = 0xc0
)

func (r *RegisterEptxerrorType) GetEp3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEptxerrorFieldEp3Mask) >> RegisterEptxerrorFieldEp3Shift)
}

func (r *RegisterEptxerrorType) SetEp3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEptxerrorFieldEp3Mask)|(uint32(value)<<RegisterEptxerrorFieldEp3Shift))
}

const (
	RegisterEptxerrorFieldEp4Shift = 8
	RegisterEptxerrorFieldEp4Mask  = 0x300
)

func (r *RegisterEptxerrorType) GetEp4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEptxerrorFieldEp4Mask) >> RegisterEptxerrorFieldEp4Shift)
}

func (r *RegisterEptxerrorType) SetEp4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEptxerrorFieldEp4Mask)|(uint32(value)<<RegisterEptxerrorFieldEp4Shift))
}

const (
	RegisterEptxerrorFieldEp5Shift = 10
	RegisterEptxerrorFieldEp5Mask  = 0xc00
)

func (r *RegisterEptxerrorType) GetEp5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEptxerrorFieldEp5Mask) >> RegisterEptxerrorFieldEp5Shift)
}

func (r *RegisterEptxerrorType) SetEp5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEptxerrorFieldEp5Mask)|(uint32(value)<<RegisterEptxerrorFieldEp5Shift))
}

const (
	RegisterEptxerrorFieldEp6Shift = 12
	RegisterEptxerrorFieldEp6Mask  = 0x3000
)

func (r *RegisterEptxerrorType) GetEp6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEptxerrorFieldEp6Mask) >> RegisterEptxerrorFieldEp6Shift)
}

func (r *RegisterEptxerrorType) SetEp6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEptxerrorFieldEp6Mask)|(uint32(value)<<RegisterEptxerrorFieldEp6Shift))
}

const (
	RegisterEptxerrorFieldEp7Shift = 14
	RegisterEptxerrorFieldEp7Mask  = 0xc000
)

func (r *RegisterEptxerrorType) GetEp7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEptxerrorFieldEp7Mask) >> RegisterEptxerrorFieldEp7Shift)
}

func (r *RegisterEptxerrorType) SetEp7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEptxerrorFieldEp7Mask)|(uint32(value)<<RegisterEptxerrorFieldEp7Shift))
}

const (
	RegisterEptxerrorFieldEp8Shift = 16
	RegisterEptxerrorFieldEp8Mask  = 0x30000
)

func (r *RegisterEptxerrorType) GetEp8() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEptxerrorFieldEp8Mask) >> RegisterEptxerrorFieldEp8Shift)
}

func (r *RegisterEptxerrorType) SetEp8(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEptxerrorFieldEp8Mask)|(uint32(value)<<RegisterEptxerrorFieldEp8Shift))
}

const (
	RegisterEptxerrorFieldEp9Shift = 18
	RegisterEptxerrorFieldEp9Mask  = 0xc0000
)

func (r *RegisterEptxerrorType) GetEp9() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEptxerrorFieldEp9Mask) >> RegisterEptxerrorFieldEp9Shift)
}

func (r *RegisterEptxerrorType) SetEp9(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEptxerrorFieldEp9Mask)|(uint32(value)<<RegisterEptxerrorFieldEp9Shift))
}

const (
	RegisterEptxerrorFieldEp10Shift = 20
	RegisterEptxerrorFieldEp10Mask  = 0x300000
)

func (r *RegisterEptxerrorType) GetEp10() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEptxerrorFieldEp10Mask) >> RegisterEptxerrorFieldEp10Shift)
}

func (r *RegisterEptxerrorType) SetEp10(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEptxerrorFieldEp10Mask)|(uint32(value)<<RegisterEptxerrorFieldEp10Shift))
}

const (
	RegisterEptxerrorFieldEp11Shift = 22
	RegisterEptxerrorFieldEp11Mask  = 0xc00000
)

func (r *RegisterEptxerrorType) GetEp11() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEptxerrorFieldEp11Mask) >> RegisterEptxerrorFieldEp11Shift)
}

func (r *RegisterEptxerrorType) SetEp11(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEptxerrorFieldEp11Mask)|(uint32(value)<<RegisterEptxerrorFieldEp11Shift))
}

const (
	RegisterEptxerrorFieldEp12Shift = 24
	RegisterEptxerrorFieldEp12Mask  = 0x3000000
)

func (r *RegisterEptxerrorType) GetEp12() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEptxerrorFieldEp12Mask) >> RegisterEptxerrorFieldEp12Shift)
}

func (r *RegisterEptxerrorType) SetEp12(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEptxerrorFieldEp12Mask)|(uint32(value)<<RegisterEptxerrorFieldEp12Shift))
}

const (
	RegisterEptxerrorFieldEp13Shift = 26
	RegisterEptxerrorFieldEp13Mask  = 0xc000000
)

func (r *RegisterEptxerrorType) GetEp13() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEptxerrorFieldEp13Mask) >> RegisterEptxerrorFieldEp13Shift)
}

func (r *RegisterEptxerrorType) SetEp13(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEptxerrorFieldEp13Mask)|(uint32(value)<<RegisterEptxerrorFieldEp13Shift))
}

const (
	RegisterEptxerrorFieldEp14Shift = 28
	RegisterEptxerrorFieldEp14Mask  = 0x30000000
)

func (r *RegisterEptxerrorType) GetEp14() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEptxerrorFieldEp14Mask) >> RegisterEptxerrorFieldEp14Shift)
}

func (r *RegisterEptxerrorType) SetEp14(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEptxerrorFieldEp14Mask)|(uint32(value)<<RegisterEptxerrorFieldEp14Shift))
}

const (
	RegisterEptxerrorFieldEp15Shift = 30
	RegisterEptxerrorFieldEp15Mask  = 0xc0000000
)

func (r *RegisterEptxerrorType) GetEp15() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEptxerrorFieldEp15Mask) >> RegisterEptxerrorFieldEp15Shift)
}

func (r *RegisterEptxerrorType) SetEp15(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEptxerrorFieldEp15Mask)|(uint32(value)<<RegisterEptxerrorFieldEp15Shift))
}

// RegisterEprxerrorType RX error count for each endpoint. Write to each field to reset the counter to 0.
type RegisterEprxerrorType uint32

func (r *RegisterEprxerrorType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEprxerrorType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEprxerrorType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEprxerrorType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEprxerrorType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEprxerrorFieldEp0transactionShift = 0
	RegisterEprxerrorFieldEp0transactionMask  = 0x1
)

func (r *RegisterEprxerrorType) GetEp0transaction() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEprxerrorFieldEp0transactionMask) != 0
}

func (r *RegisterEprxerrorType) SetEp0transaction(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEprxerrorFieldEp0transactionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEprxerrorFieldEp0transactionMask)
	}
}

const (
	RegisterEprxerrorFieldEp0seqShift = 1
	RegisterEprxerrorFieldEp0seqMask  = 0x2
)

func (r *RegisterEprxerrorType) GetEp0seq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEprxerrorFieldEp0seqMask) != 0
}

func (r *RegisterEprxerrorType) SetEp0seq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEprxerrorFieldEp0seqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEprxerrorFieldEp0seqMask)
	}
}

const (
	RegisterEprxerrorFieldEp1transactionShift = 2
	RegisterEprxerrorFieldEp1transactionMask  = 0x4
)

func (r *RegisterEprxerrorType) GetEp1transaction() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEprxerrorFieldEp1transactionMask) != 0
}

func (r *RegisterEprxerrorType) SetEp1transaction(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEprxerrorFieldEp1transactionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEprxerrorFieldEp1transactionMask)
	}
}

const (
	RegisterEprxerrorFieldEp1seqShift = 3
	RegisterEprxerrorFieldEp1seqMask  = 0x8
)

func (r *RegisterEprxerrorType) GetEp1seq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEprxerrorFieldEp1seqMask) != 0
}

func (r *RegisterEprxerrorType) SetEp1seq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEprxerrorFieldEp1seqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEprxerrorFieldEp1seqMask)
	}
}

const (
	RegisterEprxerrorFieldEp2transactionShift = 4
	RegisterEprxerrorFieldEp2transactionMask  = 0x10
)

func (r *RegisterEprxerrorType) GetEp2transaction() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEprxerrorFieldEp2transactionMask) != 0
}

func (r *RegisterEprxerrorType) SetEp2transaction(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEprxerrorFieldEp2transactionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEprxerrorFieldEp2transactionMask)
	}
}

const (
	RegisterEprxerrorFieldEp2seqShift = 5
	RegisterEprxerrorFieldEp2seqMask  = 0x20
)

func (r *RegisterEprxerrorType) GetEp2seq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEprxerrorFieldEp2seqMask) != 0
}

func (r *RegisterEprxerrorType) SetEp2seq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEprxerrorFieldEp2seqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEprxerrorFieldEp2seqMask)
	}
}

const (
	RegisterEprxerrorFieldEp3transactionShift = 6
	RegisterEprxerrorFieldEp3transactionMask  = 0x40
)

func (r *RegisterEprxerrorType) GetEp3transaction() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEprxerrorFieldEp3transactionMask) != 0
}

func (r *RegisterEprxerrorType) SetEp3transaction(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEprxerrorFieldEp3transactionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEprxerrorFieldEp3transactionMask)
	}
}

const (
	RegisterEprxerrorFieldEp3seqShift = 7
	RegisterEprxerrorFieldEp3seqMask  = 0x80
)

func (r *RegisterEprxerrorType) GetEp3seq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEprxerrorFieldEp3seqMask) != 0
}

func (r *RegisterEprxerrorType) SetEp3seq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEprxerrorFieldEp3seqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEprxerrorFieldEp3seqMask)
	}
}

const (
	RegisterEprxerrorFieldEp4transactionShift = 8
	RegisterEprxerrorFieldEp4transactionMask  = 0x100
)

func (r *RegisterEprxerrorType) GetEp4transaction() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEprxerrorFieldEp4transactionMask) != 0
}

func (r *RegisterEprxerrorType) SetEp4transaction(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEprxerrorFieldEp4transactionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEprxerrorFieldEp4transactionMask)
	}
}

const (
	RegisterEprxerrorFieldEp4seqShift = 9
	RegisterEprxerrorFieldEp4seqMask  = 0x200
)

func (r *RegisterEprxerrorType) GetEp4seq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEprxerrorFieldEp4seqMask) != 0
}

func (r *RegisterEprxerrorType) SetEp4seq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEprxerrorFieldEp4seqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEprxerrorFieldEp4seqMask)
	}
}

const (
	RegisterEprxerrorFieldEp5transactionShift = 10
	RegisterEprxerrorFieldEp5transactionMask  = 0x400
)

func (r *RegisterEprxerrorType) GetEp5transaction() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEprxerrorFieldEp5transactionMask) != 0
}

func (r *RegisterEprxerrorType) SetEp5transaction(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEprxerrorFieldEp5transactionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEprxerrorFieldEp5transactionMask)
	}
}

const (
	RegisterEprxerrorFieldEp5seqShift = 11
	RegisterEprxerrorFieldEp5seqMask  = 0x800
)

func (r *RegisterEprxerrorType) GetEp5seq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEprxerrorFieldEp5seqMask) != 0
}

func (r *RegisterEprxerrorType) SetEp5seq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEprxerrorFieldEp5seqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEprxerrorFieldEp5seqMask)
	}
}

const (
	RegisterEprxerrorFieldEp6transactionShift = 12
	RegisterEprxerrorFieldEp6transactionMask  = 0x1000
)

func (r *RegisterEprxerrorType) GetEp6transaction() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEprxerrorFieldEp6transactionMask) != 0
}

func (r *RegisterEprxerrorType) SetEp6transaction(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEprxerrorFieldEp6transactionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEprxerrorFieldEp6transactionMask)
	}
}

const (
	RegisterEprxerrorFieldEp6seqShift = 13
	RegisterEprxerrorFieldEp6seqMask  = 0x2000
)

func (r *RegisterEprxerrorType) GetEp6seq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEprxerrorFieldEp6seqMask) != 0
}

func (r *RegisterEprxerrorType) SetEp6seq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEprxerrorFieldEp6seqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEprxerrorFieldEp6seqMask)
	}
}

const (
	RegisterEprxerrorFieldEp7transactionShift = 14
	RegisterEprxerrorFieldEp7transactionMask  = 0x4000
)

func (r *RegisterEprxerrorType) GetEp7transaction() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEprxerrorFieldEp7transactionMask) != 0
}

func (r *RegisterEprxerrorType) SetEp7transaction(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEprxerrorFieldEp7transactionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEprxerrorFieldEp7transactionMask)
	}
}

const (
	RegisterEprxerrorFieldEp7seqShift = 15
	RegisterEprxerrorFieldEp7seqMask  = 0x8000
)

func (r *RegisterEprxerrorType) GetEp7seq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEprxerrorFieldEp7seqMask) != 0
}

func (r *RegisterEprxerrorType) SetEp7seq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEprxerrorFieldEp7seqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEprxerrorFieldEp7seqMask)
	}
}

const (
	RegisterEprxerrorFieldEp8transactionShift = 16
	RegisterEprxerrorFieldEp8transactionMask  = 0x10000
)

func (r *RegisterEprxerrorType) GetEp8transaction() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEprxerrorFieldEp8transactionMask) != 0
}

func (r *RegisterEprxerrorType) SetEp8transaction(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEprxerrorFieldEp8transactionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEprxerrorFieldEp8transactionMask)
	}
}

const (
	RegisterEprxerrorFieldEp8seqShift = 17
	RegisterEprxerrorFieldEp8seqMask  = 0x20000
)

func (r *RegisterEprxerrorType) GetEp8seq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEprxerrorFieldEp8seqMask) != 0
}

func (r *RegisterEprxerrorType) SetEp8seq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEprxerrorFieldEp8seqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEprxerrorFieldEp8seqMask)
	}
}

const (
	RegisterEprxerrorFieldEp9transactionShift = 18
	RegisterEprxerrorFieldEp9transactionMask  = 0x40000
)

func (r *RegisterEprxerrorType) GetEp9transaction() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEprxerrorFieldEp9transactionMask) != 0
}

func (r *RegisterEprxerrorType) SetEp9transaction(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEprxerrorFieldEp9transactionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEprxerrorFieldEp9transactionMask)
	}
}

const (
	RegisterEprxerrorFieldEp9seqShift = 19
	RegisterEprxerrorFieldEp9seqMask  = 0x80000
)

func (r *RegisterEprxerrorType) GetEp9seq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEprxerrorFieldEp9seqMask) != 0
}

func (r *RegisterEprxerrorType) SetEp9seq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEprxerrorFieldEp9seqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEprxerrorFieldEp9seqMask)
	}
}

const (
	RegisterEprxerrorFieldEp10transactionShift = 20
	RegisterEprxerrorFieldEp10transactionMask  = 0x100000
)

func (r *RegisterEprxerrorType) GetEp10transaction() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEprxerrorFieldEp10transactionMask) != 0
}

func (r *RegisterEprxerrorType) SetEp10transaction(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEprxerrorFieldEp10transactionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEprxerrorFieldEp10transactionMask)
	}
}

const (
	RegisterEprxerrorFieldEp10seqShift = 21
	RegisterEprxerrorFieldEp10seqMask  = 0x200000
)

func (r *RegisterEprxerrorType) GetEp10seq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEprxerrorFieldEp10seqMask) != 0
}

func (r *RegisterEprxerrorType) SetEp10seq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEprxerrorFieldEp10seqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEprxerrorFieldEp10seqMask)
	}
}

const (
	RegisterEprxerrorFieldEp11transactionShift = 22
	RegisterEprxerrorFieldEp11transactionMask  = 0x400000
)

func (r *RegisterEprxerrorType) GetEp11transaction() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEprxerrorFieldEp11transactionMask) != 0
}

func (r *RegisterEprxerrorType) SetEp11transaction(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEprxerrorFieldEp11transactionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEprxerrorFieldEp11transactionMask)
	}
}

const (
	RegisterEprxerrorFieldEp11seqShift = 23
	RegisterEprxerrorFieldEp11seqMask  = 0x800000
)

func (r *RegisterEprxerrorType) GetEp11seq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEprxerrorFieldEp11seqMask) != 0
}

func (r *RegisterEprxerrorType) SetEp11seq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEprxerrorFieldEp11seqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEprxerrorFieldEp11seqMask)
	}
}

const (
	RegisterEprxerrorFieldEp12transactionShift = 24
	RegisterEprxerrorFieldEp12transactionMask  = 0x1000000
)

func (r *RegisterEprxerrorType) GetEp12transaction() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEprxerrorFieldEp12transactionMask) != 0
}

func (r *RegisterEprxerrorType) SetEp12transaction(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEprxerrorFieldEp12transactionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEprxerrorFieldEp12transactionMask)
	}
}

const (
	RegisterEprxerrorFieldEp12seqShift = 25
	RegisterEprxerrorFieldEp12seqMask  = 0x2000000
)

func (r *RegisterEprxerrorType) GetEp12seq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEprxerrorFieldEp12seqMask) != 0
}

func (r *RegisterEprxerrorType) SetEp12seq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEprxerrorFieldEp12seqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEprxerrorFieldEp12seqMask)
	}
}

const (
	RegisterEprxerrorFieldEp13transactionShift = 26
	RegisterEprxerrorFieldEp13transactionMask  = 0x4000000
)

func (r *RegisterEprxerrorType) GetEp13transaction() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEprxerrorFieldEp13transactionMask) != 0
}

func (r *RegisterEprxerrorType) SetEp13transaction(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEprxerrorFieldEp13transactionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEprxerrorFieldEp13transactionMask)
	}
}

const (
	RegisterEprxerrorFieldEp13seqShift = 27
	RegisterEprxerrorFieldEp13seqMask  = 0x8000000
)

func (r *RegisterEprxerrorType) GetEp13seq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEprxerrorFieldEp13seqMask) != 0
}

func (r *RegisterEprxerrorType) SetEp13seq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEprxerrorFieldEp13seqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEprxerrorFieldEp13seqMask)
	}
}

const (
	RegisterEprxerrorFieldEp14transactionShift = 28
	RegisterEprxerrorFieldEp14transactionMask  = 0x10000000
)

func (r *RegisterEprxerrorType) GetEp14transaction() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEprxerrorFieldEp14transactionMask) != 0
}

func (r *RegisterEprxerrorType) SetEp14transaction(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEprxerrorFieldEp14transactionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEprxerrorFieldEp14transactionMask)
	}
}

const (
	RegisterEprxerrorFieldEp14seqShift = 29
	RegisterEprxerrorFieldEp14seqMask  = 0x20000000
)

func (r *RegisterEprxerrorType) GetEp14seq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEprxerrorFieldEp14seqMask) != 0
}

func (r *RegisterEprxerrorType) SetEp14seq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEprxerrorFieldEp14seqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEprxerrorFieldEp14seqMask)
	}
}

const (
	RegisterEprxerrorFieldEp15transactionShift = 30
	RegisterEprxerrorFieldEp15transactionMask  = 0x40000000
)

func (r *RegisterEprxerrorType) GetEp15transaction() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEprxerrorFieldEp15transactionMask) != 0
}

func (r *RegisterEprxerrorType) SetEp15transaction(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEprxerrorFieldEp15transactionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEprxerrorFieldEp15transactionMask)
	}
}

const (
	RegisterEprxerrorFieldEp15seqShift = 31
	RegisterEprxerrorFieldEp15seqMask  = 0x80000000
)

func (r *RegisterEprxerrorType) GetEp15seq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEprxerrorFieldEp15seqMask) != 0
}

func (r *RegisterEprxerrorType) SetEp15seq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEprxerrorFieldEp15seqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEprxerrorFieldEp15seqMask)
	}
}

// RegisterDevsmwatchdogType Watchdog that forces the device state machine to idle and raises an interrupt if the device stays in a state that isn't idle for the configured limit. The counter is reset on every state transition. Set limit while enable is low and then set the enable.
type RegisterDevsmwatchdogType uint32

func (r *RegisterDevsmwatchdogType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDevsmwatchdogType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDevsmwatchdogType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDevsmwatchdogType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDevsmwatchdogType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDevsmwatchdogFieldLimitShift = 0
	RegisterDevsmwatchdogFieldLimitMask  = 0x3ffff
)

func (r *RegisterDevsmwatchdogType) GetLimit() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDevsmwatchdogFieldLimitMask) >> RegisterDevsmwatchdogFieldLimitShift)
}

func (r *RegisterDevsmwatchdogType) SetLimit(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDevsmwatchdogFieldLimitMask)|(uint32(value)<<RegisterDevsmwatchdogFieldLimitShift))
}

const (
	RegisterDevsmwatchdogFieldEnableShift = 18
	RegisterDevsmwatchdogFieldEnableMask  = 0x40000
)

func (r *RegisterDevsmwatchdogType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDevsmwatchdogFieldEnableMask) != 0
}

func (r *RegisterDevsmwatchdogType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDevsmwatchdogFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDevsmwatchdogFieldEnableMask)
	}
}

const (
	RegisterDevsmwatchdogFieldResetShift = 19
	RegisterDevsmwatchdogFieldResetMask  = 0x80000
)

// GetReset Set to 1 to forcibly reset the device state machine on watchdog expiry
func (r *RegisterDevsmwatchdogType) GetReset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDevsmwatchdogFieldResetMask) != 0
}

// SetReset Set to 1 to forcibly reset the device state machine on watchdog expiry
func (r *RegisterDevsmwatchdogType) SetReset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDevsmwatchdogFieldResetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDevsmwatchdogFieldResetMask)
	}
}

const (
	RegisterDevsmwatchdogFieldFiredShift = 20
	RegisterDevsmwatchdogFieldFiredMask  = 0x100000
)

func (r *RegisterDevsmwatchdogType) GetFired() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDevsmwatchdogFieldFiredMask) != 0
}

func (r *RegisterDevsmwatchdogType) SetFired(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDevsmwatchdogFieldFiredMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDevsmwatchdogFieldFiredMask)
	}
}
