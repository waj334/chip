//go:build arm && cortexm && cortexm0 && cortexm0plus && armv6m && thumb && rp2040

package usb_device_dpram

import (
	"unsafe"
	"volatile"
)

var (
	UsbDeviceDpram = (*_usbDeviceDpram)(unsafe.Pointer(uintptr(0x50100000)))
)

type _usbDeviceDpram struct {
	Setuppacketlow       RegisterSetuppacketlowType
	Setuppackethigh      RegisterSetuppackethighType
	Ep1incontrol         RegisterEp1incontrolType
	Ep1outcontrol        RegisterEp1outcontrolType
	Ep2incontrol         RegisterEp2incontrolType
	Ep2outcontrol        RegisterEp2outcontrolType
	Ep3incontrol         RegisterEp3incontrolType
	Ep3outcontrol        RegisterEp3outcontrolType
	Ep4incontrol         RegisterEp4incontrolType
	Ep4outcontrol        RegisterEp4outcontrolType
	Ep5incontrol         RegisterEp5incontrolType
	Ep5outcontrol        RegisterEp5outcontrolType
	Ep6incontrol         RegisterEp6incontrolType
	Ep6outcontrol        RegisterEp6outcontrolType
	Ep7incontrol         RegisterEp7incontrolType
	Ep7outcontrol        RegisterEp7outcontrolType
	Ep8incontrol         RegisterEp8incontrolType
	Ep8outcontrol        RegisterEp8outcontrolType
	Ep9incontrol         RegisterEp9incontrolType
	Ep9outcontrol        RegisterEp9outcontrolType
	Ep10incontrol        RegisterEp10incontrolType
	Ep10outcontrol       RegisterEp10outcontrolType
	Ep11incontrol        RegisterEp11incontrolType
	Ep11outcontrol       RegisterEp11outcontrolType
	Ep12incontrol        RegisterEp12incontrolType
	Ep12outcontrol       RegisterEp12outcontrolType
	Ep13incontrol        RegisterEp13incontrolType
	Ep13outcontrol       RegisterEp13outcontrolType
	Ep14incontrol        RegisterEp14incontrolType
	Ep14outcontrol       RegisterEp14outcontrolType
	Ep15incontrol        RegisterEp15incontrolType
	Ep15outcontrol       RegisterEp15outcontrolType
	Ep0inbuffercontrol   RegisterEp0inbuffercontrolType
	Ep0outbuffercontrol  RegisterEp0outbuffercontrolType
	Ep1inbuffercontrol   RegisterEp1inbuffercontrolType
	Ep1outbuffercontrol  RegisterEp1outbuffercontrolType
	Ep2inbuffercontrol   RegisterEp2inbuffercontrolType
	Ep2outbuffercontrol  RegisterEp2outbuffercontrolType
	Ep3inbuffercontrol   RegisterEp3inbuffercontrolType
	Ep3outbuffercontrol  RegisterEp3outbuffercontrolType
	Ep4inbuffercontrol   RegisterEp4inbuffercontrolType
	Ep4outbuffercontrol  RegisterEp4outbuffercontrolType
	Ep5inbuffercontrol   RegisterEp5inbuffercontrolType
	Ep5outbuffercontrol  RegisterEp5outbuffercontrolType
	Ep6inbuffercontrol   RegisterEp6inbuffercontrolType
	Ep6outbuffercontrol  RegisterEp6outbuffercontrolType
	Ep7inbuffercontrol   RegisterEp7inbuffercontrolType
	Ep7outbuffercontrol  RegisterEp7outbuffercontrolType
	Ep8inbuffercontrol   RegisterEp8inbuffercontrolType
	Ep8outbuffercontrol  RegisterEp8outbuffercontrolType
	Ep9inbuffercontrol   RegisterEp9inbuffercontrolType
	Ep9outbuffercontrol  RegisterEp9outbuffercontrolType
	Ep10inbuffercontrol  RegisterEp10inbuffercontrolType
	Ep10outbuffercontrol RegisterEp10outbuffercontrolType
	Ep11inbuffercontrol  RegisterEp11inbuffercontrolType
	Ep11outbuffercontrol RegisterEp11outbuffercontrolType
	Ep12inbuffercontrol  RegisterEp12inbuffercontrolType
	Ep12outbuffercontrol RegisterEp12outbuffercontrolType
	Ep13inbuffercontrol  RegisterEp13inbuffercontrolType
	Ep13outbuffercontrol RegisterEp13outbuffercontrolType
	Ep14inbuffercontrol  RegisterEp14inbuffercontrolType
	Ep14outbuffercontrol RegisterEp14outbuffercontrolType
	Ep15inbuffercontrol  RegisterEp15inbuffercontrolType
	Ep15outbuffercontrol RegisterEp15outbuffercontrolType
}

// RegisterSetuppacketlowType Bytes 0-3 of the SETUP packet from the host.
type RegisterSetuppacketlowType uint32

func (r *RegisterSetuppacketlowType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSetuppacketlowType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSetuppacketlowType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSetuppacketlowType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSetuppacketlowType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSetuppacketlowFieldBmrequesttypeShift = 0
	RegisterSetuppacketlowFieldBmrequesttypeMask  = 0xff
)

func (r *RegisterSetuppacketlowType) GetBmrequesttype() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSetuppacketlowFieldBmrequesttypeMask) >> RegisterSetuppacketlowFieldBmrequesttypeShift)
}

func (r *RegisterSetuppacketlowType) SetBmrequesttype(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSetuppacketlowFieldBmrequesttypeMask)|(uint32(value)<<RegisterSetuppacketlowFieldBmrequesttypeShift))
}

const (
	RegisterSetuppacketlowFieldBrequestShift = 8
	RegisterSetuppacketlowFieldBrequestMask  = 0xff00
)

func (r *RegisterSetuppacketlowType) GetBrequest() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSetuppacketlowFieldBrequestMask) >> RegisterSetuppacketlowFieldBrequestShift)
}

func (r *RegisterSetuppacketlowType) SetBrequest(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSetuppacketlowFieldBrequestMask)|(uint32(value)<<RegisterSetuppacketlowFieldBrequestShift))
}

const (
	RegisterSetuppacketlowFieldWvalueShift = 16
	RegisterSetuppacketlowFieldWvalueMask  = 0xffff0000
)

func (r *RegisterSetuppacketlowType) GetWvalue() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSetuppacketlowFieldWvalueMask) >> RegisterSetuppacketlowFieldWvalueShift)
}

func (r *RegisterSetuppacketlowType) SetWvalue(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSetuppacketlowFieldWvalueMask)|(uint32(value)<<RegisterSetuppacketlowFieldWvalueShift))
}

// RegisterSetuppackethighType Bytes 4-7 of the setup packet from the host.
type RegisterSetuppackethighType uint32

func (r *RegisterSetuppackethighType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSetuppackethighType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSetuppackethighType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSetuppackethighType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSetuppackethighType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSetuppackethighFieldWindexShift = 0
	RegisterSetuppackethighFieldWindexMask  = 0xffff
)

func (r *RegisterSetuppackethighType) GetWindex() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSetuppackethighFieldWindexMask) >> RegisterSetuppackethighFieldWindexShift)
}

func (r *RegisterSetuppackethighType) SetWindex(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSetuppackethighFieldWindexMask)|(uint32(value)<<RegisterSetuppackethighFieldWindexShift))
}

const (
	RegisterSetuppackethighFieldWlengthShift = 16
	RegisterSetuppackethighFieldWlengthMask  = 0xffff0000
)

func (r *RegisterSetuppackethighType) GetWlength() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSetuppackethighFieldWlengthMask) >> RegisterSetuppackethighFieldWlengthShift)
}

func (r *RegisterSetuppackethighType) SetWlength(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSetuppackethighFieldWlengthMask)|(uint32(value)<<RegisterSetuppackethighFieldWlengthShift))
}

type RegisterEp1incontrolType uint32

func (r *RegisterEp1incontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp1incontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp1incontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp1incontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp1incontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp1incontrolFieldBufferaddressShift = 0
	RegisterEp1incontrolFieldBufferaddressMask  = 0xffff
)

// GetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp1incontrolType) GetBufferaddress() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp1incontrolFieldBufferaddressMask) >> RegisterEp1incontrolFieldBufferaddressShift)
}

// SetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp1incontrolType) SetBufferaddress(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp1incontrolFieldBufferaddressMask)|(uint32(value)<<RegisterEp1incontrolFieldBufferaddressShift))
}

const (
	RegisterEp1incontrolFieldInterruptonnakShift = 16
	RegisterEp1incontrolFieldInterruptonnakMask  = 0x10000
)

// GetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp1incontrolType) GetInterruptonnak() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp1incontrolFieldInterruptonnakMask) != 0
}

// SetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp1incontrolType) SetInterruptonnak(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp1incontrolFieldInterruptonnakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp1incontrolFieldInterruptonnakMask)
	}
}

const (
	RegisterEp1incontrolFieldInterruptonstallShift = 17
	RegisterEp1incontrolFieldInterruptonstallMask  = 0x20000
)

// GetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp1incontrolType) GetInterruptonstall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp1incontrolFieldInterruptonstallMask) != 0
}

// SetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp1incontrolType) SetInterruptonstall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp1incontrolFieldInterruptonstallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp1incontrolFieldInterruptonstallMask)
	}
}

type RegisterEp1incontrolFieldEndpoint_typeEnumType uint8

const (
	RegisterEp1incontrolFieldEndpointtypeEnumControl     RegisterEp1incontrolFieldEndpoint_typeEnumType = 0x0
	RegisterEp1incontrolFieldEndpointtypeEnumIsochronous RegisterEp1incontrolFieldEndpoint_typeEnumType = 0x1
	RegisterEp1incontrolFieldEndpointtypeEnumBulk        RegisterEp1incontrolFieldEndpoint_typeEnumType = 0x2
	RegisterEp1incontrolFieldEndpointtypeEnumInterrupt   RegisterEp1incontrolFieldEndpoint_typeEnumType = 0x3

	RegisterEp1incontrolFieldEndpointtypeShift = 26
	RegisterEp1incontrolFieldEndpointtypeMask  = 0xc000000
)

func (r *RegisterEp1incontrolType) GetEndpointtype() RegisterEp1incontrolFieldEndpoint_typeEnumType {
	return RegisterEp1incontrolFieldEndpoint_typeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp1incontrolFieldEndpointtypeMask) >> RegisterEp1incontrolFieldEndpointtypeShift)
}

func (r *RegisterEp1incontrolType) SetEndpointtype(value RegisterEp1incontrolFieldEndpoint_typeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp1incontrolFieldEndpointtypeMask)|(uint32(value)<<RegisterEp1incontrolFieldEndpointtypeShift))
}

const (
	RegisterEp1incontrolFieldInterruptperdoublebuffShift = 28
	RegisterEp1incontrolFieldInterruptperdoublebuffMask  = 0x10000000
)

// GetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp1incontrolType) GetInterruptperdoublebuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp1incontrolFieldInterruptperdoublebuffMask) != 0
}

// SetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp1incontrolType) SetInterruptperdoublebuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp1incontrolFieldInterruptperdoublebuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp1incontrolFieldInterruptperdoublebuffMask)
	}
}

const (
	RegisterEp1incontrolFieldInterruptperbuffShift = 29
	RegisterEp1incontrolFieldInterruptperbuffMask  = 0x20000000
)

// GetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp1incontrolType) GetInterruptperbuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp1incontrolFieldInterruptperbuffMask) != 0
}

// SetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp1incontrolType) SetInterruptperbuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp1incontrolFieldInterruptperbuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp1incontrolFieldInterruptperbuffMask)
	}
}

const (
	RegisterEp1incontrolFieldDoublebufferedShift = 30
	RegisterEp1incontrolFieldDoublebufferedMask  = 0x40000000
)

// GetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp1incontrolType) GetDoublebuffered() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp1incontrolFieldDoublebufferedMask) != 0
}

// SetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp1incontrolType) SetDoublebuffered(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp1incontrolFieldDoublebufferedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp1incontrolFieldDoublebufferedMask)
	}
}

const (
	RegisterEp1incontrolFieldEnableShift = 31
	RegisterEp1incontrolFieldEnableMask  = 0x80000000
)

// GetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp1incontrolType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp1incontrolFieldEnableMask) != 0
}

// SetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp1incontrolType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp1incontrolFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp1incontrolFieldEnableMask)
	}
}

type RegisterEp1outcontrolType uint32

func (r *RegisterEp1outcontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp1outcontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp1outcontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp1outcontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp1outcontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp1outcontrolFieldBufferaddressShift = 0
	RegisterEp1outcontrolFieldBufferaddressMask  = 0xffff
)

// GetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp1outcontrolType) GetBufferaddress() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp1outcontrolFieldBufferaddressMask) >> RegisterEp1outcontrolFieldBufferaddressShift)
}

// SetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp1outcontrolType) SetBufferaddress(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp1outcontrolFieldBufferaddressMask)|(uint32(value)<<RegisterEp1outcontrolFieldBufferaddressShift))
}

const (
	RegisterEp1outcontrolFieldInterruptonnakShift = 16
	RegisterEp1outcontrolFieldInterruptonnakMask  = 0x10000
)

// GetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp1outcontrolType) GetInterruptonnak() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp1outcontrolFieldInterruptonnakMask) != 0
}

// SetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp1outcontrolType) SetInterruptonnak(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp1outcontrolFieldInterruptonnakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp1outcontrolFieldInterruptonnakMask)
	}
}

const (
	RegisterEp1outcontrolFieldInterruptonstallShift = 17
	RegisterEp1outcontrolFieldInterruptonstallMask  = 0x20000
)

// GetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp1outcontrolType) GetInterruptonstall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp1outcontrolFieldInterruptonstallMask) != 0
}

// SetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp1outcontrolType) SetInterruptonstall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp1outcontrolFieldInterruptonstallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp1outcontrolFieldInterruptonstallMask)
	}
}

type RegisterEp1outcontrolFieldEndpoint_typeEnumType uint8

const (
	RegisterEp1outcontrolFieldEndpointtypeEnumControl     RegisterEp1outcontrolFieldEndpoint_typeEnumType = 0x0
	RegisterEp1outcontrolFieldEndpointtypeEnumIsochronous RegisterEp1outcontrolFieldEndpoint_typeEnumType = 0x1
	RegisterEp1outcontrolFieldEndpointtypeEnumBulk        RegisterEp1outcontrolFieldEndpoint_typeEnumType = 0x2
	RegisterEp1outcontrolFieldEndpointtypeEnumInterrupt   RegisterEp1outcontrolFieldEndpoint_typeEnumType = 0x3

	RegisterEp1outcontrolFieldEndpointtypeShift = 26
	RegisterEp1outcontrolFieldEndpointtypeMask  = 0xc000000
)

func (r *RegisterEp1outcontrolType) GetEndpointtype() RegisterEp1outcontrolFieldEndpoint_typeEnumType {
	return RegisterEp1outcontrolFieldEndpoint_typeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp1outcontrolFieldEndpointtypeMask) >> RegisterEp1outcontrolFieldEndpointtypeShift)
}

func (r *RegisterEp1outcontrolType) SetEndpointtype(value RegisterEp1outcontrolFieldEndpoint_typeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp1outcontrolFieldEndpointtypeMask)|(uint32(value)<<RegisterEp1outcontrolFieldEndpointtypeShift))
}

const (
	RegisterEp1outcontrolFieldInterruptperdoublebuffShift = 28
	RegisterEp1outcontrolFieldInterruptperdoublebuffMask  = 0x10000000
)

// GetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp1outcontrolType) GetInterruptperdoublebuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp1outcontrolFieldInterruptperdoublebuffMask) != 0
}

// SetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp1outcontrolType) SetInterruptperdoublebuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp1outcontrolFieldInterruptperdoublebuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp1outcontrolFieldInterruptperdoublebuffMask)
	}
}

const (
	RegisterEp1outcontrolFieldInterruptperbuffShift = 29
	RegisterEp1outcontrolFieldInterruptperbuffMask  = 0x20000000
)

// GetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp1outcontrolType) GetInterruptperbuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp1outcontrolFieldInterruptperbuffMask) != 0
}

// SetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp1outcontrolType) SetInterruptperbuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp1outcontrolFieldInterruptperbuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp1outcontrolFieldInterruptperbuffMask)
	}
}

const (
	RegisterEp1outcontrolFieldDoublebufferedShift = 30
	RegisterEp1outcontrolFieldDoublebufferedMask  = 0x40000000
)

// GetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp1outcontrolType) GetDoublebuffered() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp1outcontrolFieldDoublebufferedMask) != 0
}

// SetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp1outcontrolType) SetDoublebuffered(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp1outcontrolFieldDoublebufferedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp1outcontrolFieldDoublebufferedMask)
	}
}

const (
	RegisterEp1outcontrolFieldEnableShift = 31
	RegisterEp1outcontrolFieldEnableMask  = 0x80000000
)

// GetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp1outcontrolType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp1outcontrolFieldEnableMask) != 0
}

// SetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp1outcontrolType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp1outcontrolFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp1outcontrolFieldEnableMask)
	}
}

type RegisterEp2incontrolType uint32

func (r *RegisterEp2incontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp2incontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp2incontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp2incontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp2incontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp2incontrolFieldBufferaddressShift = 0
	RegisterEp2incontrolFieldBufferaddressMask  = 0xffff
)

// GetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp2incontrolType) GetBufferaddress() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp2incontrolFieldBufferaddressMask) >> RegisterEp2incontrolFieldBufferaddressShift)
}

// SetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp2incontrolType) SetBufferaddress(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp2incontrolFieldBufferaddressMask)|(uint32(value)<<RegisterEp2incontrolFieldBufferaddressShift))
}

const (
	RegisterEp2incontrolFieldInterruptonnakShift = 16
	RegisterEp2incontrolFieldInterruptonnakMask  = 0x10000
)

// GetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp2incontrolType) GetInterruptonnak() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp2incontrolFieldInterruptonnakMask) != 0
}

// SetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp2incontrolType) SetInterruptonnak(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp2incontrolFieldInterruptonnakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp2incontrolFieldInterruptonnakMask)
	}
}

const (
	RegisterEp2incontrolFieldInterruptonstallShift = 17
	RegisterEp2incontrolFieldInterruptonstallMask  = 0x20000
)

// GetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp2incontrolType) GetInterruptonstall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp2incontrolFieldInterruptonstallMask) != 0
}

// SetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp2incontrolType) SetInterruptonstall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp2incontrolFieldInterruptonstallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp2incontrolFieldInterruptonstallMask)
	}
}

type RegisterEp2incontrolFieldEndpoint_typeEnumType uint8

const (
	RegisterEp2incontrolFieldEndpointtypeEnumControl     RegisterEp2incontrolFieldEndpoint_typeEnumType = 0x0
	RegisterEp2incontrolFieldEndpointtypeEnumIsochronous RegisterEp2incontrolFieldEndpoint_typeEnumType = 0x1
	RegisterEp2incontrolFieldEndpointtypeEnumBulk        RegisterEp2incontrolFieldEndpoint_typeEnumType = 0x2
	RegisterEp2incontrolFieldEndpointtypeEnumInterrupt   RegisterEp2incontrolFieldEndpoint_typeEnumType = 0x3

	RegisterEp2incontrolFieldEndpointtypeShift = 26
	RegisterEp2incontrolFieldEndpointtypeMask  = 0xc000000
)

func (r *RegisterEp2incontrolType) GetEndpointtype() RegisterEp2incontrolFieldEndpoint_typeEnumType {
	return RegisterEp2incontrolFieldEndpoint_typeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp2incontrolFieldEndpointtypeMask) >> RegisterEp2incontrolFieldEndpointtypeShift)
}

func (r *RegisterEp2incontrolType) SetEndpointtype(value RegisterEp2incontrolFieldEndpoint_typeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp2incontrolFieldEndpointtypeMask)|(uint32(value)<<RegisterEp2incontrolFieldEndpointtypeShift))
}

const (
	RegisterEp2incontrolFieldInterruptperdoublebuffShift = 28
	RegisterEp2incontrolFieldInterruptperdoublebuffMask  = 0x10000000
)

// GetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp2incontrolType) GetInterruptperdoublebuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp2incontrolFieldInterruptperdoublebuffMask) != 0
}

// SetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp2incontrolType) SetInterruptperdoublebuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp2incontrolFieldInterruptperdoublebuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp2incontrolFieldInterruptperdoublebuffMask)
	}
}

const (
	RegisterEp2incontrolFieldInterruptperbuffShift = 29
	RegisterEp2incontrolFieldInterruptperbuffMask  = 0x20000000
)

// GetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp2incontrolType) GetInterruptperbuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp2incontrolFieldInterruptperbuffMask) != 0
}

// SetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp2incontrolType) SetInterruptperbuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp2incontrolFieldInterruptperbuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp2incontrolFieldInterruptperbuffMask)
	}
}

const (
	RegisterEp2incontrolFieldDoublebufferedShift = 30
	RegisterEp2incontrolFieldDoublebufferedMask  = 0x40000000
)

// GetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp2incontrolType) GetDoublebuffered() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp2incontrolFieldDoublebufferedMask) != 0
}

// SetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp2incontrolType) SetDoublebuffered(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp2incontrolFieldDoublebufferedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp2incontrolFieldDoublebufferedMask)
	}
}

const (
	RegisterEp2incontrolFieldEnableShift = 31
	RegisterEp2incontrolFieldEnableMask  = 0x80000000
)

// GetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp2incontrolType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp2incontrolFieldEnableMask) != 0
}

// SetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp2incontrolType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp2incontrolFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp2incontrolFieldEnableMask)
	}
}

type RegisterEp2outcontrolType uint32

func (r *RegisterEp2outcontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp2outcontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp2outcontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp2outcontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp2outcontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp2outcontrolFieldBufferaddressShift = 0
	RegisterEp2outcontrolFieldBufferaddressMask  = 0xffff
)

// GetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp2outcontrolType) GetBufferaddress() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp2outcontrolFieldBufferaddressMask) >> RegisterEp2outcontrolFieldBufferaddressShift)
}

// SetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp2outcontrolType) SetBufferaddress(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp2outcontrolFieldBufferaddressMask)|(uint32(value)<<RegisterEp2outcontrolFieldBufferaddressShift))
}

const (
	RegisterEp2outcontrolFieldInterruptonnakShift = 16
	RegisterEp2outcontrolFieldInterruptonnakMask  = 0x10000
)

// GetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp2outcontrolType) GetInterruptonnak() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp2outcontrolFieldInterruptonnakMask) != 0
}

// SetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp2outcontrolType) SetInterruptonnak(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp2outcontrolFieldInterruptonnakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp2outcontrolFieldInterruptonnakMask)
	}
}

const (
	RegisterEp2outcontrolFieldInterruptonstallShift = 17
	RegisterEp2outcontrolFieldInterruptonstallMask  = 0x20000
)

// GetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp2outcontrolType) GetInterruptonstall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp2outcontrolFieldInterruptonstallMask) != 0
}

// SetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp2outcontrolType) SetInterruptonstall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp2outcontrolFieldInterruptonstallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp2outcontrolFieldInterruptonstallMask)
	}
}

type RegisterEp2outcontrolFieldEndpoint_typeEnumType uint8

const (
	RegisterEp2outcontrolFieldEndpointtypeEnumControl     RegisterEp2outcontrolFieldEndpoint_typeEnumType = 0x0
	RegisterEp2outcontrolFieldEndpointtypeEnumIsochronous RegisterEp2outcontrolFieldEndpoint_typeEnumType = 0x1
	RegisterEp2outcontrolFieldEndpointtypeEnumBulk        RegisterEp2outcontrolFieldEndpoint_typeEnumType = 0x2
	RegisterEp2outcontrolFieldEndpointtypeEnumInterrupt   RegisterEp2outcontrolFieldEndpoint_typeEnumType = 0x3

	RegisterEp2outcontrolFieldEndpointtypeShift = 26
	RegisterEp2outcontrolFieldEndpointtypeMask  = 0xc000000
)

func (r *RegisterEp2outcontrolType) GetEndpointtype() RegisterEp2outcontrolFieldEndpoint_typeEnumType {
	return RegisterEp2outcontrolFieldEndpoint_typeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp2outcontrolFieldEndpointtypeMask) >> RegisterEp2outcontrolFieldEndpointtypeShift)
}

func (r *RegisterEp2outcontrolType) SetEndpointtype(value RegisterEp2outcontrolFieldEndpoint_typeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp2outcontrolFieldEndpointtypeMask)|(uint32(value)<<RegisterEp2outcontrolFieldEndpointtypeShift))
}

const (
	RegisterEp2outcontrolFieldInterruptperdoublebuffShift = 28
	RegisterEp2outcontrolFieldInterruptperdoublebuffMask  = 0x10000000
)

// GetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp2outcontrolType) GetInterruptperdoublebuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp2outcontrolFieldInterruptperdoublebuffMask) != 0
}

// SetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp2outcontrolType) SetInterruptperdoublebuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp2outcontrolFieldInterruptperdoublebuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp2outcontrolFieldInterruptperdoublebuffMask)
	}
}

const (
	RegisterEp2outcontrolFieldInterruptperbuffShift = 29
	RegisterEp2outcontrolFieldInterruptperbuffMask  = 0x20000000
)

// GetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp2outcontrolType) GetInterruptperbuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp2outcontrolFieldInterruptperbuffMask) != 0
}

// SetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp2outcontrolType) SetInterruptperbuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp2outcontrolFieldInterruptperbuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp2outcontrolFieldInterruptperbuffMask)
	}
}

const (
	RegisterEp2outcontrolFieldDoublebufferedShift = 30
	RegisterEp2outcontrolFieldDoublebufferedMask  = 0x40000000
)

// GetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp2outcontrolType) GetDoublebuffered() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp2outcontrolFieldDoublebufferedMask) != 0
}

// SetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp2outcontrolType) SetDoublebuffered(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp2outcontrolFieldDoublebufferedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp2outcontrolFieldDoublebufferedMask)
	}
}

const (
	RegisterEp2outcontrolFieldEnableShift = 31
	RegisterEp2outcontrolFieldEnableMask  = 0x80000000
)

// GetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp2outcontrolType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp2outcontrolFieldEnableMask) != 0
}

// SetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp2outcontrolType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp2outcontrolFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp2outcontrolFieldEnableMask)
	}
}

type RegisterEp3incontrolType uint32

func (r *RegisterEp3incontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp3incontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp3incontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp3incontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp3incontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp3incontrolFieldBufferaddressShift = 0
	RegisterEp3incontrolFieldBufferaddressMask  = 0xffff
)

// GetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp3incontrolType) GetBufferaddress() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp3incontrolFieldBufferaddressMask) >> RegisterEp3incontrolFieldBufferaddressShift)
}

// SetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp3incontrolType) SetBufferaddress(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp3incontrolFieldBufferaddressMask)|(uint32(value)<<RegisterEp3incontrolFieldBufferaddressShift))
}

const (
	RegisterEp3incontrolFieldInterruptonnakShift = 16
	RegisterEp3incontrolFieldInterruptonnakMask  = 0x10000
)

// GetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp3incontrolType) GetInterruptonnak() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp3incontrolFieldInterruptonnakMask) != 0
}

// SetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp3incontrolType) SetInterruptonnak(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp3incontrolFieldInterruptonnakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp3incontrolFieldInterruptonnakMask)
	}
}

const (
	RegisterEp3incontrolFieldInterruptonstallShift = 17
	RegisterEp3incontrolFieldInterruptonstallMask  = 0x20000
)

// GetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp3incontrolType) GetInterruptonstall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp3incontrolFieldInterruptonstallMask) != 0
}

// SetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp3incontrolType) SetInterruptonstall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp3incontrolFieldInterruptonstallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp3incontrolFieldInterruptonstallMask)
	}
}

type RegisterEp3incontrolFieldEndpoint_typeEnumType uint8

const (
	RegisterEp3incontrolFieldEndpointtypeEnumControl     RegisterEp3incontrolFieldEndpoint_typeEnumType = 0x0
	RegisterEp3incontrolFieldEndpointtypeEnumIsochronous RegisterEp3incontrolFieldEndpoint_typeEnumType = 0x1
	RegisterEp3incontrolFieldEndpointtypeEnumBulk        RegisterEp3incontrolFieldEndpoint_typeEnumType = 0x2
	RegisterEp3incontrolFieldEndpointtypeEnumInterrupt   RegisterEp3incontrolFieldEndpoint_typeEnumType = 0x3

	RegisterEp3incontrolFieldEndpointtypeShift = 26
	RegisterEp3incontrolFieldEndpointtypeMask  = 0xc000000
)

func (r *RegisterEp3incontrolType) GetEndpointtype() RegisterEp3incontrolFieldEndpoint_typeEnumType {
	return RegisterEp3incontrolFieldEndpoint_typeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp3incontrolFieldEndpointtypeMask) >> RegisterEp3incontrolFieldEndpointtypeShift)
}

func (r *RegisterEp3incontrolType) SetEndpointtype(value RegisterEp3incontrolFieldEndpoint_typeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp3incontrolFieldEndpointtypeMask)|(uint32(value)<<RegisterEp3incontrolFieldEndpointtypeShift))
}

const (
	RegisterEp3incontrolFieldInterruptperdoublebuffShift = 28
	RegisterEp3incontrolFieldInterruptperdoublebuffMask  = 0x10000000
)

// GetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp3incontrolType) GetInterruptperdoublebuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp3incontrolFieldInterruptperdoublebuffMask) != 0
}

// SetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp3incontrolType) SetInterruptperdoublebuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp3incontrolFieldInterruptperdoublebuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp3incontrolFieldInterruptperdoublebuffMask)
	}
}

const (
	RegisterEp3incontrolFieldInterruptperbuffShift = 29
	RegisterEp3incontrolFieldInterruptperbuffMask  = 0x20000000
)

// GetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp3incontrolType) GetInterruptperbuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp3incontrolFieldInterruptperbuffMask) != 0
}

// SetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp3incontrolType) SetInterruptperbuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp3incontrolFieldInterruptperbuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp3incontrolFieldInterruptperbuffMask)
	}
}

const (
	RegisterEp3incontrolFieldDoublebufferedShift = 30
	RegisterEp3incontrolFieldDoublebufferedMask  = 0x40000000
)

// GetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp3incontrolType) GetDoublebuffered() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp3incontrolFieldDoublebufferedMask) != 0
}

// SetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp3incontrolType) SetDoublebuffered(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp3incontrolFieldDoublebufferedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp3incontrolFieldDoublebufferedMask)
	}
}

const (
	RegisterEp3incontrolFieldEnableShift = 31
	RegisterEp3incontrolFieldEnableMask  = 0x80000000
)

// GetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp3incontrolType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp3incontrolFieldEnableMask) != 0
}

// SetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp3incontrolType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp3incontrolFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp3incontrolFieldEnableMask)
	}
}

type RegisterEp3outcontrolType uint32

func (r *RegisterEp3outcontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp3outcontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp3outcontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp3outcontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp3outcontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp3outcontrolFieldBufferaddressShift = 0
	RegisterEp3outcontrolFieldBufferaddressMask  = 0xffff
)

// GetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp3outcontrolType) GetBufferaddress() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp3outcontrolFieldBufferaddressMask) >> RegisterEp3outcontrolFieldBufferaddressShift)
}

// SetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp3outcontrolType) SetBufferaddress(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp3outcontrolFieldBufferaddressMask)|(uint32(value)<<RegisterEp3outcontrolFieldBufferaddressShift))
}

const (
	RegisterEp3outcontrolFieldInterruptonnakShift = 16
	RegisterEp3outcontrolFieldInterruptonnakMask  = 0x10000
)

// GetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp3outcontrolType) GetInterruptonnak() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp3outcontrolFieldInterruptonnakMask) != 0
}

// SetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp3outcontrolType) SetInterruptonnak(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp3outcontrolFieldInterruptonnakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp3outcontrolFieldInterruptonnakMask)
	}
}

const (
	RegisterEp3outcontrolFieldInterruptonstallShift = 17
	RegisterEp3outcontrolFieldInterruptonstallMask  = 0x20000
)

// GetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp3outcontrolType) GetInterruptonstall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp3outcontrolFieldInterruptonstallMask) != 0
}

// SetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp3outcontrolType) SetInterruptonstall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp3outcontrolFieldInterruptonstallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp3outcontrolFieldInterruptonstallMask)
	}
}

type RegisterEp3outcontrolFieldEndpoint_typeEnumType uint8

const (
	RegisterEp3outcontrolFieldEndpointtypeEnumControl     RegisterEp3outcontrolFieldEndpoint_typeEnumType = 0x0
	RegisterEp3outcontrolFieldEndpointtypeEnumIsochronous RegisterEp3outcontrolFieldEndpoint_typeEnumType = 0x1
	RegisterEp3outcontrolFieldEndpointtypeEnumBulk        RegisterEp3outcontrolFieldEndpoint_typeEnumType = 0x2
	RegisterEp3outcontrolFieldEndpointtypeEnumInterrupt   RegisterEp3outcontrolFieldEndpoint_typeEnumType = 0x3

	RegisterEp3outcontrolFieldEndpointtypeShift = 26
	RegisterEp3outcontrolFieldEndpointtypeMask  = 0xc000000
)

func (r *RegisterEp3outcontrolType) GetEndpointtype() RegisterEp3outcontrolFieldEndpoint_typeEnumType {
	return RegisterEp3outcontrolFieldEndpoint_typeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp3outcontrolFieldEndpointtypeMask) >> RegisterEp3outcontrolFieldEndpointtypeShift)
}

func (r *RegisterEp3outcontrolType) SetEndpointtype(value RegisterEp3outcontrolFieldEndpoint_typeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp3outcontrolFieldEndpointtypeMask)|(uint32(value)<<RegisterEp3outcontrolFieldEndpointtypeShift))
}

const (
	RegisterEp3outcontrolFieldInterruptperdoublebuffShift = 28
	RegisterEp3outcontrolFieldInterruptperdoublebuffMask  = 0x10000000
)

// GetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp3outcontrolType) GetInterruptperdoublebuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp3outcontrolFieldInterruptperdoublebuffMask) != 0
}

// SetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp3outcontrolType) SetInterruptperdoublebuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp3outcontrolFieldInterruptperdoublebuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp3outcontrolFieldInterruptperdoublebuffMask)
	}
}

const (
	RegisterEp3outcontrolFieldInterruptperbuffShift = 29
	RegisterEp3outcontrolFieldInterruptperbuffMask  = 0x20000000
)

// GetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp3outcontrolType) GetInterruptperbuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp3outcontrolFieldInterruptperbuffMask) != 0
}

// SetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp3outcontrolType) SetInterruptperbuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp3outcontrolFieldInterruptperbuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp3outcontrolFieldInterruptperbuffMask)
	}
}

const (
	RegisterEp3outcontrolFieldDoublebufferedShift = 30
	RegisterEp3outcontrolFieldDoublebufferedMask  = 0x40000000
)

// GetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp3outcontrolType) GetDoublebuffered() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp3outcontrolFieldDoublebufferedMask) != 0
}

// SetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp3outcontrolType) SetDoublebuffered(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp3outcontrolFieldDoublebufferedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp3outcontrolFieldDoublebufferedMask)
	}
}

const (
	RegisterEp3outcontrolFieldEnableShift = 31
	RegisterEp3outcontrolFieldEnableMask  = 0x80000000
)

// GetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp3outcontrolType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp3outcontrolFieldEnableMask) != 0
}

// SetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp3outcontrolType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp3outcontrolFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp3outcontrolFieldEnableMask)
	}
}

type RegisterEp4incontrolType uint32

func (r *RegisterEp4incontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp4incontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp4incontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp4incontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp4incontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp4incontrolFieldBufferaddressShift = 0
	RegisterEp4incontrolFieldBufferaddressMask  = 0xffff
)

// GetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp4incontrolType) GetBufferaddress() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp4incontrolFieldBufferaddressMask) >> RegisterEp4incontrolFieldBufferaddressShift)
}

// SetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp4incontrolType) SetBufferaddress(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp4incontrolFieldBufferaddressMask)|(uint32(value)<<RegisterEp4incontrolFieldBufferaddressShift))
}

const (
	RegisterEp4incontrolFieldInterruptonnakShift = 16
	RegisterEp4incontrolFieldInterruptonnakMask  = 0x10000
)

// GetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp4incontrolType) GetInterruptonnak() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp4incontrolFieldInterruptonnakMask) != 0
}

// SetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp4incontrolType) SetInterruptonnak(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp4incontrolFieldInterruptonnakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp4incontrolFieldInterruptonnakMask)
	}
}

const (
	RegisterEp4incontrolFieldInterruptonstallShift = 17
	RegisterEp4incontrolFieldInterruptonstallMask  = 0x20000
)

// GetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp4incontrolType) GetInterruptonstall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp4incontrolFieldInterruptonstallMask) != 0
}

// SetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp4incontrolType) SetInterruptonstall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp4incontrolFieldInterruptonstallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp4incontrolFieldInterruptonstallMask)
	}
}

type RegisterEp4incontrolFieldEndpoint_typeEnumType uint8

const (
	RegisterEp4incontrolFieldEndpointtypeEnumControl     RegisterEp4incontrolFieldEndpoint_typeEnumType = 0x0
	RegisterEp4incontrolFieldEndpointtypeEnumIsochronous RegisterEp4incontrolFieldEndpoint_typeEnumType = 0x1
	RegisterEp4incontrolFieldEndpointtypeEnumBulk        RegisterEp4incontrolFieldEndpoint_typeEnumType = 0x2
	RegisterEp4incontrolFieldEndpointtypeEnumInterrupt   RegisterEp4incontrolFieldEndpoint_typeEnumType = 0x3

	RegisterEp4incontrolFieldEndpointtypeShift = 26
	RegisterEp4incontrolFieldEndpointtypeMask  = 0xc000000
)

func (r *RegisterEp4incontrolType) GetEndpointtype() RegisterEp4incontrolFieldEndpoint_typeEnumType {
	return RegisterEp4incontrolFieldEndpoint_typeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp4incontrolFieldEndpointtypeMask) >> RegisterEp4incontrolFieldEndpointtypeShift)
}

func (r *RegisterEp4incontrolType) SetEndpointtype(value RegisterEp4incontrolFieldEndpoint_typeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp4incontrolFieldEndpointtypeMask)|(uint32(value)<<RegisterEp4incontrolFieldEndpointtypeShift))
}

const (
	RegisterEp4incontrolFieldInterruptperdoublebuffShift = 28
	RegisterEp4incontrolFieldInterruptperdoublebuffMask  = 0x10000000
)

// GetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp4incontrolType) GetInterruptperdoublebuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp4incontrolFieldInterruptperdoublebuffMask) != 0
}

// SetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp4incontrolType) SetInterruptperdoublebuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp4incontrolFieldInterruptperdoublebuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp4incontrolFieldInterruptperdoublebuffMask)
	}
}

const (
	RegisterEp4incontrolFieldInterruptperbuffShift = 29
	RegisterEp4incontrolFieldInterruptperbuffMask  = 0x20000000
)

// GetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp4incontrolType) GetInterruptperbuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp4incontrolFieldInterruptperbuffMask) != 0
}

// SetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp4incontrolType) SetInterruptperbuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp4incontrolFieldInterruptperbuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp4incontrolFieldInterruptperbuffMask)
	}
}

const (
	RegisterEp4incontrolFieldDoublebufferedShift = 30
	RegisterEp4incontrolFieldDoublebufferedMask  = 0x40000000
)

// GetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp4incontrolType) GetDoublebuffered() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp4incontrolFieldDoublebufferedMask) != 0
}

// SetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp4incontrolType) SetDoublebuffered(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp4incontrolFieldDoublebufferedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp4incontrolFieldDoublebufferedMask)
	}
}

const (
	RegisterEp4incontrolFieldEnableShift = 31
	RegisterEp4incontrolFieldEnableMask  = 0x80000000
)

// GetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp4incontrolType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp4incontrolFieldEnableMask) != 0
}

// SetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp4incontrolType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp4incontrolFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp4incontrolFieldEnableMask)
	}
}

type RegisterEp4outcontrolType uint32

func (r *RegisterEp4outcontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp4outcontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp4outcontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp4outcontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp4outcontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp4outcontrolFieldBufferaddressShift = 0
	RegisterEp4outcontrolFieldBufferaddressMask  = 0xffff
)

// GetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp4outcontrolType) GetBufferaddress() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp4outcontrolFieldBufferaddressMask) >> RegisterEp4outcontrolFieldBufferaddressShift)
}

// SetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp4outcontrolType) SetBufferaddress(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp4outcontrolFieldBufferaddressMask)|(uint32(value)<<RegisterEp4outcontrolFieldBufferaddressShift))
}

const (
	RegisterEp4outcontrolFieldInterruptonnakShift = 16
	RegisterEp4outcontrolFieldInterruptonnakMask  = 0x10000
)

// GetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp4outcontrolType) GetInterruptonnak() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp4outcontrolFieldInterruptonnakMask) != 0
}

// SetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp4outcontrolType) SetInterruptonnak(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp4outcontrolFieldInterruptonnakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp4outcontrolFieldInterruptonnakMask)
	}
}

const (
	RegisterEp4outcontrolFieldInterruptonstallShift = 17
	RegisterEp4outcontrolFieldInterruptonstallMask  = 0x20000
)

// GetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp4outcontrolType) GetInterruptonstall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp4outcontrolFieldInterruptonstallMask) != 0
}

// SetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp4outcontrolType) SetInterruptonstall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp4outcontrolFieldInterruptonstallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp4outcontrolFieldInterruptonstallMask)
	}
}

type RegisterEp4outcontrolFieldEndpoint_typeEnumType uint8

const (
	RegisterEp4outcontrolFieldEndpointtypeEnumControl     RegisterEp4outcontrolFieldEndpoint_typeEnumType = 0x0
	RegisterEp4outcontrolFieldEndpointtypeEnumIsochronous RegisterEp4outcontrolFieldEndpoint_typeEnumType = 0x1
	RegisterEp4outcontrolFieldEndpointtypeEnumBulk        RegisterEp4outcontrolFieldEndpoint_typeEnumType = 0x2
	RegisterEp4outcontrolFieldEndpointtypeEnumInterrupt   RegisterEp4outcontrolFieldEndpoint_typeEnumType = 0x3

	RegisterEp4outcontrolFieldEndpointtypeShift = 26
	RegisterEp4outcontrolFieldEndpointtypeMask  = 0xc000000
)

func (r *RegisterEp4outcontrolType) GetEndpointtype() RegisterEp4outcontrolFieldEndpoint_typeEnumType {
	return RegisterEp4outcontrolFieldEndpoint_typeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp4outcontrolFieldEndpointtypeMask) >> RegisterEp4outcontrolFieldEndpointtypeShift)
}

func (r *RegisterEp4outcontrolType) SetEndpointtype(value RegisterEp4outcontrolFieldEndpoint_typeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp4outcontrolFieldEndpointtypeMask)|(uint32(value)<<RegisterEp4outcontrolFieldEndpointtypeShift))
}

const (
	RegisterEp4outcontrolFieldInterruptperdoublebuffShift = 28
	RegisterEp4outcontrolFieldInterruptperdoublebuffMask  = 0x10000000
)

// GetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp4outcontrolType) GetInterruptperdoublebuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp4outcontrolFieldInterruptperdoublebuffMask) != 0
}

// SetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp4outcontrolType) SetInterruptperdoublebuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp4outcontrolFieldInterruptperdoublebuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp4outcontrolFieldInterruptperdoublebuffMask)
	}
}

const (
	RegisterEp4outcontrolFieldInterruptperbuffShift = 29
	RegisterEp4outcontrolFieldInterruptperbuffMask  = 0x20000000
)

// GetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp4outcontrolType) GetInterruptperbuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp4outcontrolFieldInterruptperbuffMask) != 0
}

// SetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp4outcontrolType) SetInterruptperbuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp4outcontrolFieldInterruptperbuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp4outcontrolFieldInterruptperbuffMask)
	}
}

const (
	RegisterEp4outcontrolFieldDoublebufferedShift = 30
	RegisterEp4outcontrolFieldDoublebufferedMask  = 0x40000000
)

// GetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp4outcontrolType) GetDoublebuffered() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp4outcontrolFieldDoublebufferedMask) != 0
}

// SetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp4outcontrolType) SetDoublebuffered(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp4outcontrolFieldDoublebufferedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp4outcontrolFieldDoublebufferedMask)
	}
}

const (
	RegisterEp4outcontrolFieldEnableShift = 31
	RegisterEp4outcontrolFieldEnableMask  = 0x80000000
)

// GetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp4outcontrolType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp4outcontrolFieldEnableMask) != 0
}

// SetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp4outcontrolType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp4outcontrolFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp4outcontrolFieldEnableMask)
	}
}

type RegisterEp5incontrolType uint32

func (r *RegisterEp5incontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp5incontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp5incontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp5incontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp5incontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp5incontrolFieldBufferaddressShift = 0
	RegisterEp5incontrolFieldBufferaddressMask  = 0xffff
)

// GetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp5incontrolType) GetBufferaddress() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp5incontrolFieldBufferaddressMask) >> RegisterEp5incontrolFieldBufferaddressShift)
}

// SetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp5incontrolType) SetBufferaddress(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp5incontrolFieldBufferaddressMask)|(uint32(value)<<RegisterEp5incontrolFieldBufferaddressShift))
}

const (
	RegisterEp5incontrolFieldInterruptonnakShift = 16
	RegisterEp5incontrolFieldInterruptonnakMask  = 0x10000
)

// GetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp5incontrolType) GetInterruptonnak() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp5incontrolFieldInterruptonnakMask) != 0
}

// SetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp5incontrolType) SetInterruptonnak(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp5incontrolFieldInterruptonnakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp5incontrolFieldInterruptonnakMask)
	}
}

const (
	RegisterEp5incontrolFieldInterruptonstallShift = 17
	RegisterEp5incontrolFieldInterruptonstallMask  = 0x20000
)

// GetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp5incontrolType) GetInterruptonstall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp5incontrolFieldInterruptonstallMask) != 0
}

// SetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp5incontrolType) SetInterruptonstall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp5incontrolFieldInterruptonstallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp5incontrolFieldInterruptonstallMask)
	}
}

type RegisterEp5incontrolFieldEndpoint_typeEnumType uint8

const (
	RegisterEp5incontrolFieldEndpointtypeEnumControl     RegisterEp5incontrolFieldEndpoint_typeEnumType = 0x0
	RegisterEp5incontrolFieldEndpointtypeEnumIsochronous RegisterEp5incontrolFieldEndpoint_typeEnumType = 0x1
	RegisterEp5incontrolFieldEndpointtypeEnumBulk        RegisterEp5incontrolFieldEndpoint_typeEnumType = 0x2
	RegisterEp5incontrolFieldEndpointtypeEnumInterrupt   RegisterEp5incontrolFieldEndpoint_typeEnumType = 0x3

	RegisterEp5incontrolFieldEndpointtypeShift = 26
	RegisterEp5incontrolFieldEndpointtypeMask  = 0xc000000
)

func (r *RegisterEp5incontrolType) GetEndpointtype() RegisterEp5incontrolFieldEndpoint_typeEnumType {
	return RegisterEp5incontrolFieldEndpoint_typeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp5incontrolFieldEndpointtypeMask) >> RegisterEp5incontrolFieldEndpointtypeShift)
}

func (r *RegisterEp5incontrolType) SetEndpointtype(value RegisterEp5incontrolFieldEndpoint_typeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp5incontrolFieldEndpointtypeMask)|(uint32(value)<<RegisterEp5incontrolFieldEndpointtypeShift))
}

const (
	RegisterEp5incontrolFieldInterruptperdoublebuffShift = 28
	RegisterEp5incontrolFieldInterruptperdoublebuffMask  = 0x10000000
)

// GetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp5incontrolType) GetInterruptperdoublebuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp5incontrolFieldInterruptperdoublebuffMask) != 0
}

// SetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp5incontrolType) SetInterruptperdoublebuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp5incontrolFieldInterruptperdoublebuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp5incontrolFieldInterruptperdoublebuffMask)
	}
}

const (
	RegisterEp5incontrolFieldInterruptperbuffShift = 29
	RegisterEp5incontrolFieldInterruptperbuffMask  = 0x20000000
)

// GetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp5incontrolType) GetInterruptperbuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp5incontrolFieldInterruptperbuffMask) != 0
}

// SetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp5incontrolType) SetInterruptperbuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp5incontrolFieldInterruptperbuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp5incontrolFieldInterruptperbuffMask)
	}
}

const (
	RegisterEp5incontrolFieldDoublebufferedShift = 30
	RegisterEp5incontrolFieldDoublebufferedMask  = 0x40000000
)

// GetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp5incontrolType) GetDoublebuffered() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp5incontrolFieldDoublebufferedMask) != 0
}

// SetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp5incontrolType) SetDoublebuffered(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp5incontrolFieldDoublebufferedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp5incontrolFieldDoublebufferedMask)
	}
}

const (
	RegisterEp5incontrolFieldEnableShift = 31
	RegisterEp5incontrolFieldEnableMask  = 0x80000000
)

// GetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp5incontrolType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp5incontrolFieldEnableMask) != 0
}

// SetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp5incontrolType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp5incontrolFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp5incontrolFieldEnableMask)
	}
}

type RegisterEp5outcontrolType uint32

func (r *RegisterEp5outcontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp5outcontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp5outcontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp5outcontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp5outcontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp5outcontrolFieldBufferaddressShift = 0
	RegisterEp5outcontrolFieldBufferaddressMask  = 0xffff
)

// GetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp5outcontrolType) GetBufferaddress() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp5outcontrolFieldBufferaddressMask) >> RegisterEp5outcontrolFieldBufferaddressShift)
}

// SetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp5outcontrolType) SetBufferaddress(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp5outcontrolFieldBufferaddressMask)|(uint32(value)<<RegisterEp5outcontrolFieldBufferaddressShift))
}

const (
	RegisterEp5outcontrolFieldInterruptonnakShift = 16
	RegisterEp5outcontrolFieldInterruptonnakMask  = 0x10000
)

// GetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp5outcontrolType) GetInterruptonnak() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp5outcontrolFieldInterruptonnakMask) != 0
}

// SetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp5outcontrolType) SetInterruptonnak(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp5outcontrolFieldInterruptonnakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp5outcontrolFieldInterruptonnakMask)
	}
}

const (
	RegisterEp5outcontrolFieldInterruptonstallShift = 17
	RegisterEp5outcontrolFieldInterruptonstallMask  = 0x20000
)

// GetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp5outcontrolType) GetInterruptonstall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp5outcontrolFieldInterruptonstallMask) != 0
}

// SetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp5outcontrolType) SetInterruptonstall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp5outcontrolFieldInterruptonstallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp5outcontrolFieldInterruptonstallMask)
	}
}

type RegisterEp5outcontrolFieldEndpoint_typeEnumType uint8

const (
	RegisterEp5outcontrolFieldEndpointtypeEnumControl     RegisterEp5outcontrolFieldEndpoint_typeEnumType = 0x0
	RegisterEp5outcontrolFieldEndpointtypeEnumIsochronous RegisterEp5outcontrolFieldEndpoint_typeEnumType = 0x1
	RegisterEp5outcontrolFieldEndpointtypeEnumBulk        RegisterEp5outcontrolFieldEndpoint_typeEnumType = 0x2
	RegisterEp5outcontrolFieldEndpointtypeEnumInterrupt   RegisterEp5outcontrolFieldEndpoint_typeEnumType = 0x3

	RegisterEp5outcontrolFieldEndpointtypeShift = 26
	RegisterEp5outcontrolFieldEndpointtypeMask  = 0xc000000
)

func (r *RegisterEp5outcontrolType) GetEndpointtype() RegisterEp5outcontrolFieldEndpoint_typeEnumType {
	return RegisterEp5outcontrolFieldEndpoint_typeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp5outcontrolFieldEndpointtypeMask) >> RegisterEp5outcontrolFieldEndpointtypeShift)
}

func (r *RegisterEp5outcontrolType) SetEndpointtype(value RegisterEp5outcontrolFieldEndpoint_typeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp5outcontrolFieldEndpointtypeMask)|(uint32(value)<<RegisterEp5outcontrolFieldEndpointtypeShift))
}

const (
	RegisterEp5outcontrolFieldInterruptperdoublebuffShift = 28
	RegisterEp5outcontrolFieldInterruptperdoublebuffMask  = 0x10000000
)

// GetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp5outcontrolType) GetInterruptperdoublebuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp5outcontrolFieldInterruptperdoublebuffMask) != 0
}

// SetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp5outcontrolType) SetInterruptperdoublebuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp5outcontrolFieldInterruptperdoublebuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp5outcontrolFieldInterruptperdoublebuffMask)
	}
}

const (
	RegisterEp5outcontrolFieldInterruptperbuffShift = 29
	RegisterEp5outcontrolFieldInterruptperbuffMask  = 0x20000000
)

// GetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp5outcontrolType) GetInterruptperbuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp5outcontrolFieldInterruptperbuffMask) != 0
}

// SetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp5outcontrolType) SetInterruptperbuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp5outcontrolFieldInterruptperbuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp5outcontrolFieldInterruptperbuffMask)
	}
}

const (
	RegisterEp5outcontrolFieldDoublebufferedShift = 30
	RegisterEp5outcontrolFieldDoublebufferedMask  = 0x40000000
)

// GetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp5outcontrolType) GetDoublebuffered() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp5outcontrolFieldDoublebufferedMask) != 0
}

// SetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp5outcontrolType) SetDoublebuffered(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp5outcontrolFieldDoublebufferedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp5outcontrolFieldDoublebufferedMask)
	}
}

const (
	RegisterEp5outcontrolFieldEnableShift = 31
	RegisterEp5outcontrolFieldEnableMask  = 0x80000000
)

// GetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp5outcontrolType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp5outcontrolFieldEnableMask) != 0
}

// SetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp5outcontrolType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp5outcontrolFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp5outcontrolFieldEnableMask)
	}
}

type RegisterEp6incontrolType uint32

func (r *RegisterEp6incontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp6incontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp6incontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp6incontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp6incontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp6incontrolFieldBufferaddressShift = 0
	RegisterEp6incontrolFieldBufferaddressMask  = 0xffff
)

// GetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp6incontrolType) GetBufferaddress() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp6incontrolFieldBufferaddressMask) >> RegisterEp6incontrolFieldBufferaddressShift)
}

// SetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp6incontrolType) SetBufferaddress(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp6incontrolFieldBufferaddressMask)|(uint32(value)<<RegisterEp6incontrolFieldBufferaddressShift))
}

const (
	RegisterEp6incontrolFieldInterruptonnakShift = 16
	RegisterEp6incontrolFieldInterruptonnakMask  = 0x10000
)

// GetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp6incontrolType) GetInterruptonnak() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp6incontrolFieldInterruptonnakMask) != 0
}

// SetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp6incontrolType) SetInterruptonnak(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp6incontrolFieldInterruptonnakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp6incontrolFieldInterruptonnakMask)
	}
}

const (
	RegisterEp6incontrolFieldInterruptonstallShift = 17
	RegisterEp6incontrolFieldInterruptonstallMask  = 0x20000
)

// GetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp6incontrolType) GetInterruptonstall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp6incontrolFieldInterruptonstallMask) != 0
}

// SetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp6incontrolType) SetInterruptonstall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp6incontrolFieldInterruptonstallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp6incontrolFieldInterruptonstallMask)
	}
}

type RegisterEp6incontrolFieldEndpoint_typeEnumType uint8

const (
	RegisterEp6incontrolFieldEndpointtypeEnumControl     RegisterEp6incontrolFieldEndpoint_typeEnumType = 0x0
	RegisterEp6incontrolFieldEndpointtypeEnumIsochronous RegisterEp6incontrolFieldEndpoint_typeEnumType = 0x1
	RegisterEp6incontrolFieldEndpointtypeEnumBulk        RegisterEp6incontrolFieldEndpoint_typeEnumType = 0x2
	RegisterEp6incontrolFieldEndpointtypeEnumInterrupt   RegisterEp6incontrolFieldEndpoint_typeEnumType = 0x3

	RegisterEp6incontrolFieldEndpointtypeShift = 26
	RegisterEp6incontrolFieldEndpointtypeMask  = 0xc000000
)

func (r *RegisterEp6incontrolType) GetEndpointtype() RegisterEp6incontrolFieldEndpoint_typeEnumType {
	return RegisterEp6incontrolFieldEndpoint_typeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp6incontrolFieldEndpointtypeMask) >> RegisterEp6incontrolFieldEndpointtypeShift)
}

func (r *RegisterEp6incontrolType) SetEndpointtype(value RegisterEp6incontrolFieldEndpoint_typeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp6incontrolFieldEndpointtypeMask)|(uint32(value)<<RegisterEp6incontrolFieldEndpointtypeShift))
}

const (
	RegisterEp6incontrolFieldInterruptperdoublebuffShift = 28
	RegisterEp6incontrolFieldInterruptperdoublebuffMask  = 0x10000000
)

// GetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp6incontrolType) GetInterruptperdoublebuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp6incontrolFieldInterruptperdoublebuffMask) != 0
}

// SetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp6incontrolType) SetInterruptperdoublebuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp6incontrolFieldInterruptperdoublebuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp6incontrolFieldInterruptperdoublebuffMask)
	}
}

const (
	RegisterEp6incontrolFieldInterruptperbuffShift = 29
	RegisterEp6incontrolFieldInterruptperbuffMask  = 0x20000000
)

// GetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp6incontrolType) GetInterruptperbuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp6incontrolFieldInterruptperbuffMask) != 0
}

// SetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp6incontrolType) SetInterruptperbuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp6incontrolFieldInterruptperbuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp6incontrolFieldInterruptperbuffMask)
	}
}

const (
	RegisterEp6incontrolFieldDoublebufferedShift = 30
	RegisterEp6incontrolFieldDoublebufferedMask  = 0x40000000
)

// GetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp6incontrolType) GetDoublebuffered() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp6incontrolFieldDoublebufferedMask) != 0
}

// SetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp6incontrolType) SetDoublebuffered(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp6incontrolFieldDoublebufferedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp6incontrolFieldDoublebufferedMask)
	}
}

const (
	RegisterEp6incontrolFieldEnableShift = 31
	RegisterEp6incontrolFieldEnableMask  = 0x80000000
)

// GetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp6incontrolType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp6incontrolFieldEnableMask) != 0
}

// SetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp6incontrolType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp6incontrolFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp6incontrolFieldEnableMask)
	}
}

type RegisterEp6outcontrolType uint32

func (r *RegisterEp6outcontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp6outcontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp6outcontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp6outcontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp6outcontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp6outcontrolFieldBufferaddressShift = 0
	RegisterEp6outcontrolFieldBufferaddressMask  = 0xffff
)

// GetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp6outcontrolType) GetBufferaddress() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp6outcontrolFieldBufferaddressMask) >> RegisterEp6outcontrolFieldBufferaddressShift)
}

// SetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp6outcontrolType) SetBufferaddress(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp6outcontrolFieldBufferaddressMask)|(uint32(value)<<RegisterEp6outcontrolFieldBufferaddressShift))
}

const (
	RegisterEp6outcontrolFieldInterruptonnakShift = 16
	RegisterEp6outcontrolFieldInterruptonnakMask  = 0x10000
)

// GetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp6outcontrolType) GetInterruptonnak() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp6outcontrolFieldInterruptonnakMask) != 0
}

// SetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp6outcontrolType) SetInterruptonnak(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp6outcontrolFieldInterruptonnakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp6outcontrolFieldInterruptonnakMask)
	}
}

const (
	RegisterEp6outcontrolFieldInterruptonstallShift = 17
	RegisterEp6outcontrolFieldInterruptonstallMask  = 0x20000
)

// GetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp6outcontrolType) GetInterruptonstall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp6outcontrolFieldInterruptonstallMask) != 0
}

// SetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp6outcontrolType) SetInterruptonstall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp6outcontrolFieldInterruptonstallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp6outcontrolFieldInterruptonstallMask)
	}
}

type RegisterEp6outcontrolFieldEndpoint_typeEnumType uint8

const (
	RegisterEp6outcontrolFieldEndpointtypeEnumControl     RegisterEp6outcontrolFieldEndpoint_typeEnumType = 0x0
	RegisterEp6outcontrolFieldEndpointtypeEnumIsochronous RegisterEp6outcontrolFieldEndpoint_typeEnumType = 0x1
	RegisterEp6outcontrolFieldEndpointtypeEnumBulk        RegisterEp6outcontrolFieldEndpoint_typeEnumType = 0x2
	RegisterEp6outcontrolFieldEndpointtypeEnumInterrupt   RegisterEp6outcontrolFieldEndpoint_typeEnumType = 0x3

	RegisterEp6outcontrolFieldEndpointtypeShift = 26
	RegisterEp6outcontrolFieldEndpointtypeMask  = 0xc000000
)

func (r *RegisterEp6outcontrolType) GetEndpointtype() RegisterEp6outcontrolFieldEndpoint_typeEnumType {
	return RegisterEp6outcontrolFieldEndpoint_typeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp6outcontrolFieldEndpointtypeMask) >> RegisterEp6outcontrolFieldEndpointtypeShift)
}

func (r *RegisterEp6outcontrolType) SetEndpointtype(value RegisterEp6outcontrolFieldEndpoint_typeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp6outcontrolFieldEndpointtypeMask)|(uint32(value)<<RegisterEp6outcontrolFieldEndpointtypeShift))
}

const (
	RegisterEp6outcontrolFieldInterruptperdoublebuffShift = 28
	RegisterEp6outcontrolFieldInterruptperdoublebuffMask  = 0x10000000
)

// GetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp6outcontrolType) GetInterruptperdoublebuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp6outcontrolFieldInterruptperdoublebuffMask) != 0
}

// SetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp6outcontrolType) SetInterruptperdoublebuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp6outcontrolFieldInterruptperdoublebuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp6outcontrolFieldInterruptperdoublebuffMask)
	}
}

const (
	RegisterEp6outcontrolFieldInterruptperbuffShift = 29
	RegisterEp6outcontrolFieldInterruptperbuffMask  = 0x20000000
)

// GetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp6outcontrolType) GetInterruptperbuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp6outcontrolFieldInterruptperbuffMask) != 0
}

// SetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp6outcontrolType) SetInterruptperbuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp6outcontrolFieldInterruptperbuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp6outcontrolFieldInterruptperbuffMask)
	}
}

const (
	RegisterEp6outcontrolFieldDoublebufferedShift = 30
	RegisterEp6outcontrolFieldDoublebufferedMask  = 0x40000000
)

// GetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp6outcontrolType) GetDoublebuffered() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp6outcontrolFieldDoublebufferedMask) != 0
}

// SetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp6outcontrolType) SetDoublebuffered(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp6outcontrolFieldDoublebufferedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp6outcontrolFieldDoublebufferedMask)
	}
}

const (
	RegisterEp6outcontrolFieldEnableShift = 31
	RegisterEp6outcontrolFieldEnableMask  = 0x80000000
)

// GetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp6outcontrolType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp6outcontrolFieldEnableMask) != 0
}

// SetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp6outcontrolType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp6outcontrolFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp6outcontrolFieldEnableMask)
	}
}

type RegisterEp7incontrolType uint32

func (r *RegisterEp7incontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp7incontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp7incontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp7incontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp7incontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp7incontrolFieldBufferaddressShift = 0
	RegisterEp7incontrolFieldBufferaddressMask  = 0xffff
)

// GetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp7incontrolType) GetBufferaddress() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp7incontrolFieldBufferaddressMask) >> RegisterEp7incontrolFieldBufferaddressShift)
}

// SetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp7incontrolType) SetBufferaddress(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp7incontrolFieldBufferaddressMask)|(uint32(value)<<RegisterEp7incontrolFieldBufferaddressShift))
}

const (
	RegisterEp7incontrolFieldInterruptonnakShift = 16
	RegisterEp7incontrolFieldInterruptonnakMask  = 0x10000
)

// GetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp7incontrolType) GetInterruptonnak() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp7incontrolFieldInterruptonnakMask) != 0
}

// SetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp7incontrolType) SetInterruptonnak(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp7incontrolFieldInterruptonnakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp7incontrolFieldInterruptonnakMask)
	}
}

const (
	RegisterEp7incontrolFieldInterruptonstallShift = 17
	RegisterEp7incontrolFieldInterruptonstallMask  = 0x20000
)

// GetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp7incontrolType) GetInterruptonstall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp7incontrolFieldInterruptonstallMask) != 0
}

// SetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp7incontrolType) SetInterruptonstall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp7incontrolFieldInterruptonstallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp7incontrolFieldInterruptonstallMask)
	}
}

type RegisterEp7incontrolFieldEndpoint_typeEnumType uint8

const (
	RegisterEp7incontrolFieldEndpointtypeEnumControl     RegisterEp7incontrolFieldEndpoint_typeEnumType = 0x0
	RegisterEp7incontrolFieldEndpointtypeEnumIsochronous RegisterEp7incontrolFieldEndpoint_typeEnumType = 0x1
	RegisterEp7incontrolFieldEndpointtypeEnumBulk        RegisterEp7incontrolFieldEndpoint_typeEnumType = 0x2
	RegisterEp7incontrolFieldEndpointtypeEnumInterrupt   RegisterEp7incontrolFieldEndpoint_typeEnumType = 0x3

	RegisterEp7incontrolFieldEndpointtypeShift = 26
	RegisterEp7incontrolFieldEndpointtypeMask  = 0xc000000
)

func (r *RegisterEp7incontrolType) GetEndpointtype() RegisterEp7incontrolFieldEndpoint_typeEnumType {
	return RegisterEp7incontrolFieldEndpoint_typeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp7incontrolFieldEndpointtypeMask) >> RegisterEp7incontrolFieldEndpointtypeShift)
}

func (r *RegisterEp7incontrolType) SetEndpointtype(value RegisterEp7incontrolFieldEndpoint_typeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp7incontrolFieldEndpointtypeMask)|(uint32(value)<<RegisterEp7incontrolFieldEndpointtypeShift))
}

const (
	RegisterEp7incontrolFieldInterruptperdoublebuffShift = 28
	RegisterEp7incontrolFieldInterruptperdoublebuffMask  = 0x10000000
)

// GetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp7incontrolType) GetInterruptperdoublebuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp7incontrolFieldInterruptperdoublebuffMask) != 0
}

// SetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp7incontrolType) SetInterruptperdoublebuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp7incontrolFieldInterruptperdoublebuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp7incontrolFieldInterruptperdoublebuffMask)
	}
}

const (
	RegisterEp7incontrolFieldInterruptperbuffShift = 29
	RegisterEp7incontrolFieldInterruptperbuffMask  = 0x20000000
)

// GetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp7incontrolType) GetInterruptperbuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp7incontrolFieldInterruptperbuffMask) != 0
}

// SetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp7incontrolType) SetInterruptperbuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp7incontrolFieldInterruptperbuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp7incontrolFieldInterruptperbuffMask)
	}
}

const (
	RegisterEp7incontrolFieldDoublebufferedShift = 30
	RegisterEp7incontrolFieldDoublebufferedMask  = 0x40000000
)

// GetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp7incontrolType) GetDoublebuffered() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp7incontrolFieldDoublebufferedMask) != 0
}

// SetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp7incontrolType) SetDoublebuffered(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp7incontrolFieldDoublebufferedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp7incontrolFieldDoublebufferedMask)
	}
}

const (
	RegisterEp7incontrolFieldEnableShift = 31
	RegisterEp7incontrolFieldEnableMask  = 0x80000000
)

// GetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp7incontrolType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp7incontrolFieldEnableMask) != 0
}

// SetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp7incontrolType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp7incontrolFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp7incontrolFieldEnableMask)
	}
}

type RegisterEp7outcontrolType uint32

func (r *RegisterEp7outcontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp7outcontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp7outcontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp7outcontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp7outcontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp7outcontrolFieldBufferaddressShift = 0
	RegisterEp7outcontrolFieldBufferaddressMask  = 0xffff
)

// GetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp7outcontrolType) GetBufferaddress() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp7outcontrolFieldBufferaddressMask) >> RegisterEp7outcontrolFieldBufferaddressShift)
}

// SetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp7outcontrolType) SetBufferaddress(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp7outcontrolFieldBufferaddressMask)|(uint32(value)<<RegisterEp7outcontrolFieldBufferaddressShift))
}

const (
	RegisterEp7outcontrolFieldInterruptonnakShift = 16
	RegisterEp7outcontrolFieldInterruptonnakMask  = 0x10000
)

// GetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp7outcontrolType) GetInterruptonnak() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp7outcontrolFieldInterruptonnakMask) != 0
}

// SetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp7outcontrolType) SetInterruptonnak(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp7outcontrolFieldInterruptonnakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp7outcontrolFieldInterruptonnakMask)
	}
}

const (
	RegisterEp7outcontrolFieldInterruptonstallShift = 17
	RegisterEp7outcontrolFieldInterruptonstallMask  = 0x20000
)

// GetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp7outcontrolType) GetInterruptonstall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp7outcontrolFieldInterruptonstallMask) != 0
}

// SetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp7outcontrolType) SetInterruptonstall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp7outcontrolFieldInterruptonstallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp7outcontrolFieldInterruptonstallMask)
	}
}

type RegisterEp7outcontrolFieldEndpoint_typeEnumType uint8

const (
	RegisterEp7outcontrolFieldEndpointtypeEnumControl     RegisterEp7outcontrolFieldEndpoint_typeEnumType = 0x0
	RegisterEp7outcontrolFieldEndpointtypeEnumIsochronous RegisterEp7outcontrolFieldEndpoint_typeEnumType = 0x1
	RegisterEp7outcontrolFieldEndpointtypeEnumBulk        RegisterEp7outcontrolFieldEndpoint_typeEnumType = 0x2
	RegisterEp7outcontrolFieldEndpointtypeEnumInterrupt   RegisterEp7outcontrolFieldEndpoint_typeEnumType = 0x3

	RegisterEp7outcontrolFieldEndpointtypeShift = 26
	RegisterEp7outcontrolFieldEndpointtypeMask  = 0xc000000
)

func (r *RegisterEp7outcontrolType) GetEndpointtype() RegisterEp7outcontrolFieldEndpoint_typeEnumType {
	return RegisterEp7outcontrolFieldEndpoint_typeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp7outcontrolFieldEndpointtypeMask) >> RegisterEp7outcontrolFieldEndpointtypeShift)
}

func (r *RegisterEp7outcontrolType) SetEndpointtype(value RegisterEp7outcontrolFieldEndpoint_typeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp7outcontrolFieldEndpointtypeMask)|(uint32(value)<<RegisterEp7outcontrolFieldEndpointtypeShift))
}

const (
	RegisterEp7outcontrolFieldInterruptperdoublebuffShift = 28
	RegisterEp7outcontrolFieldInterruptperdoublebuffMask  = 0x10000000
)

// GetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp7outcontrolType) GetInterruptperdoublebuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp7outcontrolFieldInterruptperdoublebuffMask) != 0
}

// SetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp7outcontrolType) SetInterruptperdoublebuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp7outcontrolFieldInterruptperdoublebuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp7outcontrolFieldInterruptperdoublebuffMask)
	}
}

const (
	RegisterEp7outcontrolFieldInterruptperbuffShift = 29
	RegisterEp7outcontrolFieldInterruptperbuffMask  = 0x20000000
)

// GetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp7outcontrolType) GetInterruptperbuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp7outcontrolFieldInterruptperbuffMask) != 0
}

// SetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp7outcontrolType) SetInterruptperbuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp7outcontrolFieldInterruptperbuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp7outcontrolFieldInterruptperbuffMask)
	}
}

const (
	RegisterEp7outcontrolFieldDoublebufferedShift = 30
	RegisterEp7outcontrolFieldDoublebufferedMask  = 0x40000000
)

// GetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp7outcontrolType) GetDoublebuffered() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp7outcontrolFieldDoublebufferedMask) != 0
}

// SetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp7outcontrolType) SetDoublebuffered(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp7outcontrolFieldDoublebufferedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp7outcontrolFieldDoublebufferedMask)
	}
}

const (
	RegisterEp7outcontrolFieldEnableShift = 31
	RegisterEp7outcontrolFieldEnableMask  = 0x80000000
)

// GetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp7outcontrolType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp7outcontrolFieldEnableMask) != 0
}

// SetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp7outcontrolType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp7outcontrolFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp7outcontrolFieldEnableMask)
	}
}

type RegisterEp8incontrolType uint32

func (r *RegisterEp8incontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp8incontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp8incontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp8incontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp8incontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp8incontrolFieldBufferaddressShift = 0
	RegisterEp8incontrolFieldBufferaddressMask  = 0xffff
)

// GetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp8incontrolType) GetBufferaddress() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp8incontrolFieldBufferaddressMask) >> RegisterEp8incontrolFieldBufferaddressShift)
}

// SetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp8incontrolType) SetBufferaddress(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp8incontrolFieldBufferaddressMask)|(uint32(value)<<RegisterEp8incontrolFieldBufferaddressShift))
}

const (
	RegisterEp8incontrolFieldInterruptonnakShift = 16
	RegisterEp8incontrolFieldInterruptonnakMask  = 0x10000
)

// GetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp8incontrolType) GetInterruptonnak() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp8incontrolFieldInterruptonnakMask) != 0
}

// SetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp8incontrolType) SetInterruptonnak(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp8incontrolFieldInterruptonnakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp8incontrolFieldInterruptonnakMask)
	}
}

const (
	RegisterEp8incontrolFieldInterruptonstallShift = 17
	RegisterEp8incontrolFieldInterruptonstallMask  = 0x20000
)

// GetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp8incontrolType) GetInterruptonstall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp8incontrolFieldInterruptonstallMask) != 0
}

// SetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp8incontrolType) SetInterruptonstall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp8incontrolFieldInterruptonstallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp8incontrolFieldInterruptonstallMask)
	}
}

type RegisterEp8incontrolFieldEndpoint_typeEnumType uint8

const (
	RegisterEp8incontrolFieldEndpointtypeEnumControl     RegisterEp8incontrolFieldEndpoint_typeEnumType = 0x0
	RegisterEp8incontrolFieldEndpointtypeEnumIsochronous RegisterEp8incontrolFieldEndpoint_typeEnumType = 0x1
	RegisterEp8incontrolFieldEndpointtypeEnumBulk        RegisterEp8incontrolFieldEndpoint_typeEnumType = 0x2
	RegisterEp8incontrolFieldEndpointtypeEnumInterrupt   RegisterEp8incontrolFieldEndpoint_typeEnumType = 0x3

	RegisterEp8incontrolFieldEndpointtypeShift = 26
	RegisterEp8incontrolFieldEndpointtypeMask  = 0xc000000
)

func (r *RegisterEp8incontrolType) GetEndpointtype() RegisterEp8incontrolFieldEndpoint_typeEnumType {
	return RegisterEp8incontrolFieldEndpoint_typeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp8incontrolFieldEndpointtypeMask) >> RegisterEp8incontrolFieldEndpointtypeShift)
}

func (r *RegisterEp8incontrolType) SetEndpointtype(value RegisterEp8incontrolFieldEndpoint_typeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp8incontrolFieldEndpointtypeMask)|(uint32(value)<<RegisterEp8incontrolFieldEndpointtypeShift))
}

const (
	RegisterEp8incontrolFieldInterruptperdoublebuffShift = 28
	RegisterEp8incontrolFieldInterruptperdoublebuffMask  = 0x10000000
)

// GetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp8incontrolType) GetInterruptperdoublebuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp8incontrolFieldInterruptperdoublebuffMask) != 0
}

// SetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp8incontrolType) SetInterruptperdoublebuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp8incontrolFieldInterruptperdoublebuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp8incontrolFieldInterruptperdoublebuffMask)
	}
}

const (
	RegisterEp8incontrolFieldInterruptperbuffShift = 29
	RegisterEp8incontrolFieldInterruptperbuffMask  = 0x20000000
)

// GetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp8incontrolType) GetInterruptperbuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp8incontrolFieldInterruptperbuffMask) != 0
}

// SetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp8incontrolType) SetInterruptperbuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp8incontrolFieldInterruptperbuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp8incontrolFieldInterruptperbuffMask)
	}
}

const (
	RegisterEp8incontrolFieldDoublebufferedShift = 30
	RegisterEp8incontrolFieldDoublebufferedMask  = 0x40000000
)

// GetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp8incontrolType) GetDoublebuffered() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp8incontrolFieldDoublebufferedMask) != 0
}

// SetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp8incontrolType) SetDoublebuffered(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp8incontrolFieldDoublebufferedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp8incontrolFieldDoublebufferedMask)
	}
}

const (
	RegisterEp8incontrolFieldEnableShift = 31
	RegisterEp8incontrolFieldEnableMask  = 0x80000000
)

// GetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp8incontrolType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp8incontrolFieldEnableMask) != 0
}

// SetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp8incontrolType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp8incontrolFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp8incontrolFieldEnableMask)
	}
}

type RegisterEp8outcontrolType uint32

func (r *RegisterEp8outcontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp8outcontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp8outcontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp8outcontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp8outcontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp8outcontrolFieldBufferaddressShift = 0
	RegisterEp8outcontrolFieldBufferaddressMask  = 0xffff
)

// GetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp8outcontrolType) GetBufferaddress() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp8outcontrolFieldBufferaddressMask) >> RegisterEp8outcontrolFieldBufferaddressShift)
}

// SetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp8outcontrolType) SetBufferaddress(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp8outcontrolFieldBufferaddressMask)|(uint32(value)<<RegisterEp8outcontrolFieldBufferaddressShift))
}

const (
	RegisterEp8outcontrolFieldInterruptonnakShift = 16
	RegisterEp8outcontrolFieldInterruptonnakMask  = 0x10000
)

// GetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp8outcontrolType) GetInterruptonnak() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp8outcontrolFieldInterruptonnakMask) != 0
}

// SetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp8outcontrolType) SetInterruptonnak(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp8outcontrolFieldInterruptonnakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp8outcontrolFieldInterruptonnakMask)
	}
}

const (
	RegisterEp8outcontrolFieldInterruptonstallShift = 17
	RegisterEp8outcontrolFieldInterruptonstallMask  = 0x20000
)

// GetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp8outcontrolType) GetInterruptonstall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp8outcontrolFieldInterruptonstallMask) != 0
}

// SetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp8outcontrolType) SetInterruptonstall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp8outcontrolFieldInterruptonstallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp8outcontrolFieldInterruptonstallMask)
	}
}

type RegisterEp8outcontrolFieldEndpoint_typeEnumType uint8

const (
	RegisterEp8outcontrolFieldEndpointtypeEnumControl     RegisterEp8outcontrolFieldEndpoint_typeEnumType = 0x0
	RegisterEp8outcontrolFieldEndpointtypeEnumIsochronous RegisterEp8outcontrolFieldEndpoint_typeEnumType = 0x1
	RegisterEp8outcontrolFieldEndpointtypeEnumBulk        RegisterEp8outcontrolFieldEndpoint_typeEnumType = 0x2
	RegisterEp8outcontrolFieldEndpointtypeEnumInterrupt   RegisterEp8outcontrolFieldEndpoint_typeEnumType = 0x3

	RegisterEp8outcontrolFieldEndpointtypeShift = 26
	RegisterEp8outcontrolFieldEndpointtypeMask  = 0xc000000
)

func (r *RegisterEp8outcontrolType) GetEndpointtype() RegisterEp8outcontrolFieldEndpoint_typeEnumType {
	return RegisterEp8outcontrolFieldEndpoint_typeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp8outcontrolFieldEndpointtypeMask) >> RegisterEp8outcontrolFieldEndpointtypeShift)
}

func (r *RegisterEp8outcontrolType) SetEndpointtype(value RegisterEp8outcontrolFieldEndpoint_typeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp8outcontrolFieldEndpointtypeMask)|(uint32(value)<<RegisterEp8outcontrolFieldEndpointtypeShift))
}

const (
	RegisterEp8outcontrolFieldInterruptperdoublebuffShift = 28
	RegisterEp8outcontrolFieldInterruptperdoublebuffMask  = 0x10000000
)

// GetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp8outcontrolType) GetInterruptperdoublebuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp8outcontrolFieldInterruptperdoublebuffMask) != 0
}

// SetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp8outcontrolType) SetInterruptperdoublebuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp8outcontrolFieldInterruptperdoublebuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp8outcontrolFieldInterruptperdoublebuffMask)
	}
}

const (
	RegisterEp8outcontrolFieldInterruptperbuffShift = 29
	RegisterEp8outcontrolFieldInterruptperbuffMask  = 0x20000000
)

// GetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp8outcontrolType) GetInterruptperbuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp8outcontrolFieldInterruptperbuffMask) != 0
}

// SetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp8outcontrolType) SetInterruptperbuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp8outcontrolFieldInterruptperbuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp8outcontrolFieldInterruptperbuffMask)
	}
}

const (
	RegisterEp8outcontrolFieldDoublebufferedShift = 30
	RegisterEp8outcontrolFieldDoublebufferedMask  = 0x40000000
)

// GetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp8outcontrolType) GetDoublebuffered() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp8outcontrolFieldDoublebufferedMask) != 0
}

// SetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp8outcontrolType) SetDoublebuffered(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp8outcontrolFieldDoublebufferedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp8outcontrolFieldDoublebufferedMask)
	}
}

const (
	RegisterEp8outcontrolFieldEnableShift = 31
	RegisterEp8outcontrolFieldEnableMask  = 0x80000000
)

// GetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp8outcontrolType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp8outcontrolFieldEnableMask) != 0
}

// SetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp8outcontrolType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp8outcontrolFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp8outcontrolFieldEnableMask)
	}
}

type RegisterEp9incontrolType uint32

func (r *RegisterEp9incontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp9incontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp9incontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp9incontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp9incontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp9incontrolFieldBufferaddressShift = 0
	RegisterEp9incontrolFieldBufferaddressMask  = 0xffff
)

// GetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp9incontrolType) GetBufferaddress() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp9incontrolFieldBufferaddressMask) >> RegisterEp9incontrolFieldBufferaddressShift)
}

// SetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp9incontrolType) SetBufferaddress(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp9incontrolFieldBufferaddressMask)|(uint32(value)<<RegisterEp9incontrolFieldBufferaddressShift))
}

const (
	RegisterEp9incontrolFieldInterruptonnakShift = 16
	RegisterEp9incontrolFieldInterruptonnakMask  = 0x10000
)

// GetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp9incontrolType) GetInterruptonnak() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp9incontrolFieldInterruptonnakMask) != 0
}

// SetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp9incontrolType) SetInterruptonnak(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp9incontrolFieldInterruptonnakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp9incontrolFieldInterruptonnakMask)
	}
}

const (
	RegisterEp9incontrolFieldInterruptonstallShift = 17
	RegisterEp9incontrolFieldInterruptonstallMask  = 0x20000
)

// GetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp9incontrolType) GetInterruptonstall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp9incontrolFieldInterruptonstallMask) != 0
}

// SetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp9incontrolType) SetInterruptonstall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp9incontrolFieldInterruptonstallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp9incontrolFieldInterruptonstallMask)
	}
}

type RegisterEp9incontrolFieldEndpoint_typeEnumType uint8

const (
	RegisterEp9incontrolFieldEndpointtypeEnumControl     RegisterEp9incontrolFieldEndpoint_typeEnumType = 0x0
	RegisterEp9incontrolFieldEndpointtypeEnumIsochronous RegisterEp9incontrolFieldEndpoint_typeEnumType = 0x1
	RegisterEp9incontrolFieldEndpointtypeEnumBulk        RegisterEp9incontrolFieldEndpoint_typeEnumType = 0x2
	RegisterEp9incontrolFieldEndpointtypeEnumInterrupt   RegisterEp9incontrolFieldEndpoint_typeEnumType = 0x3

	RegisterEp9incontrolFieldEndpointtypeShift = 26
	RegisterEp9incontrolFieldEndpointtypeMask  = 0xc000000
)

func (r *RegisterEp9incontrolType) GetEndpointtype() RegisterEp9incontrolFieldEndpoint_typeEnumType {
	return RegisterEp9incontrolFieldEndpoint_typeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp9incontrolFieldEndpointtypeMask) >> RegisterEp9incontrolFieldEndpointtypeShift)
}

func (r *RegisterEp9incontrolType) SetEndpointtype(value RegisterEp9incontrolFieldEndpoint_typeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp9incontrolFieldEndpointtypeMask)|(uint32(value)<<RegisterEp9incontrolFieldEndpointtypeShift))
}

const (
	RegisterEp9incontrolFieldInterruptperdoublebuffShift = 28
	RegisterEp9incontrolFieldInterruptperdoublebuffMask  = 0x10000000
)

// GetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp9incontrolType) GetInterruptperdoublebuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp9incontrolFieldInterruptperdoublebuffMask) != 0
}

// SetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp9incontrolType) SetInterruptperdoublebuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp9incontrolFieldInterruptperdoublebuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp9incontrolFieldInterruptperdoublebuffMask)
	}
}

const (
	RegisterEp9incontrolFieldInterruptperbuffShift = 29
	RegisterEp9incontrolFieldInterruptperbuffMask  = 0x20000000
)

// GetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp9incontrolType) GetInterruptperbuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp9incontrolFieldInterruptperbuffMask) != 0
}

// SetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp9incontrolType) SetInterruptperbuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp9incontrolFieldInterruptperbuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp9incontrolFieldInterruptperbuffMask)
	}
}

const (
	RegisterEp9incontrolFieldDoublebufferedShift = 30
	RegisterEp9incontrolFieldDoublebufferedMask  = 0x40000000
)

// GetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp9incontrolType) GetDoublebuffered() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp9incontrolFieldDoublebufferedMask) != 0
}

// SetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp9incontrolType) SetDoublebuffered(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp9incontrolFieldDoublebufferedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp9incontrolFieldDoublebufferedMask)
	}
}

const (
	RegisterEp9incontrolFieldEnableShift = 31
	RegisterEp9incontrolFieldEnableMask  = 0x80000000
)

// GetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp9incontrolType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp9incontrolFieldEnableMask) != 0
}

// SetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp9incontrolType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp9incontrolFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp9incontrolFieldEnableMask)
	}
}

type RegisterEp9outcontrolType uint32

func (r *RegisterEp9outcontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp9outcontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp9outcontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp9outcontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp9outcontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp9outcontrolFieldBufferaddressShift = 0
	RegisterEp9outcontrolFieldBufferaddressMask  = 0xffff
)

// GetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp9outcontrolType) GetBufferaddress() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp9outcontrolFieldBufferaddressMask) >> RegisterEp9outcontrolFieldBufferaddressShift)
}

// SetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp9outcontrolType) SetBufferaddress(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp9outcontrolFieldBufferaddressMask)|(uint32(value)<<RegisterEp9outcontrolFieldBufferaddressShift))
}

const (
	RegisterEp9outcontrolFieldInterruptonnakShift = 16
	RegisterEp9outcontrolFieldInterruptonnakMask  = 0x10000
)

// GetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp9outcontrolType) GetInterruptonnak() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp9outcontrolFieldInterruptonnakMask) != 0
}

// SetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp9outcontrolType) SetInterruptonnak(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp9outcontrolFieldInterruptonnakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp9outcontrolFieldInterruptonnakMask)
	}
}

const (
	RegisterEp9outcontrolFieldInterruptonstallShift = 17
	RegisterEp9outcontrolFieldInterruptonstallMask  = 0x20000
)

// GetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp9outcontrolType) GetInterruptonstall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp9outcontrolFieldInterruptonstallMask) != 0
}

// SetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp9outcontrolType) SetInterruptonstall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp9outcontrolFieldInterruptonstallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp9outcontrolFieldInterruptonstallMask)
	}
}

type RegisterEp9outcontrolFieldEndpoint_typeEnumType uint8

const (
	RegisterEp9outcontrolFieldEndpointtypeEnumControl     RegisterEp9outcontrolFieldEndpoint_typeEnumType = 0x0
	RegisterEp9outcontrolFieldEndpointtypeEnumIsochronous RegisterEp9outcontrolFieldEndpoint_typeEnumType = 0x1
	RegisterEp9outcontrolFieldEndpointtypeEnumBulk        RegisterEp9outcontrolFieldEndpoint_typeEnumType = 0x2
	RegisterEp9outcontrolFieldEndpointtypeEnumInterrupt   RegisterEp9outcontrolFieldEndpoint_typeEnumType = 0x3

	RegisterEp9outcontrolFieldEndpointtypeShift = 26
	RegisterEp9outcontrolFieldEndpointtypeMask  = 0xc000000
)

func (r *RegisterEp9outcontrolType) GetEndpointtype() RegisterEp9outcontrolFieldEndpoint_typeEnumType {
	return RegisterEp9outcontrolFieldEndpoint_typeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp9outcontrolFieldEndpointtypeMask) >> RegisterEp9outcontrolFieldEndpointtypeShift)
}

func (r *RegisterEp9outcontrolType) SetEndpointtype(value RegisterEp9outcontrolFieldEndpoint_typeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp9outcontrolFieldEndpointtypeMask)|(uint32(value)<<RegisterEp9outcontrolFieldEndpointtypeShift))
}

const (
	RegisterEp9outcontrolFieldInterruptperdoublebuffShift = 28
	RegisterEp9outcontrolFieldInterruptperdoublebuffMask  = 0x10000000
)

// GetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp9outcontrolType) GetInterruptperdoublebuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp9outcontrolFieldInterruptperdoublebuffMask) != 0
}

// SetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp9outcontrolType) SetInterruptperdoublebuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp9outcontrolFieldInterruptperdoublebuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp9outcontrolFieldInterruptperdoublebuffMask)
	}
}

const (
	RegisterEp9outcontrolFieldInterruptperbuffShift = 29
	RegisterEp9outcontrolFieldInterruptperbuffMask  = 0x20000000
)

// GetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp9outcontrolType) GetInterruptperbuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp9outcontrolFieldInterruptperbuffMask) != 0
}

// SetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp9outcontrolType) SetInterruptperbuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp9outcontrolFieldInterruptperbuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp9outcontrolFieldInterruptperbuffMask)
	}
}

const (
	RegisterEp9outcontrolFieldDoublebufferedShift = 30
	RegisterEp9outcontrolFieldDoublebufferedMask  = 0x40000000
)

// GetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp9outcontrolType) GetDoublebuffered() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp9outcontrolFieldDoublebufferedMask) != 0
}

// SetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp9outcontrolType) SetDoublebuffered(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp9outcontrolFieldDoublebufferedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp9outcontrolFieldDoublebufferedMask)
	}
}

const (
	RegisterEp9outcontrolFieldEnableShift = 31
	RegisterEp9outcontrolFieldEnableMask  = 0x80000000
)

// GetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp9outcontrolType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp9outcontrolFieldEnableMask) != 0
}

// SetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp9outcontrolType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp9outcontrolFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp9outcontrolFieldEnableMask)
	}
}

type RegisterEp10incontrolType uint32

func (r *RegisterEp10incontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp10incontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp10incontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp10incontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp10incontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp10incontrolFieldBufferaddressShift = 0
	RegisterEp10incontrolFieldBufferaddressMask  = 0xffff
)

// GetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp10incontrolType) GetBufferaddress() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp10incontrolFieldBufferaddressMask) >> RegisterEp10incontrolFieldBufferaddressShift)
}

// SetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp10incontrolType) SetBufferaddress(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp10incontrolFieldBufferaddressMask)|(uint32(value)<<RegisterEp10incontrolFieldBufferaddressShift))
}

const (
	RegisterEp10incontrolFieldInterruptonnakShift = 16
	RegisterEp10incontrolFieldInterruptonnakMask  = 0x10000
)

// GetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp10incontrolType) GetInterruptonnak() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp10incontrolFieldInterruptonnakMask) != 0
}

// SetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp10incontrolType) SetInterruptonnak(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp10incontrolFieldInterruptonnakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp10incontrolFieldInterruptonnakMask)
	}
}

const (
	RegisterEp10incontrolFieldInterruptonstallShift = 17
	RegisterEp10incontrolFieldInterruptonstallMask  = 0x20000
)

// GetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp10incontrolType) GetInterruptonstall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp10incontrolFieldInterruptonstallMask) != 0
}

// SetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp10incontrolType) SetInterruptonstall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp10incontrolFieldInterruptonstallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp10incontrolFieldInterruptonstallMask)
	}
}

type RegisterEp10incontrolFieldEndpoint_typeEnumType uint8

const (
	RegisterEp10incontrolFieldEndpointtypeEnumControl     RegisterEp10incontrolFieldEndpoint_typeEnumType = 0x0
	RegisterEp10incontrolFieldEndpointtypeEnumIsochronous RegisterEp10incontrolFieldEndpoint_typeEnumType = 0x1
	RegisterEp10incontrolFieldEndpointtypeEnumBulk        RegisterEp10incontrolFieldEndpoint_typeEnumType = 0x2
	RegisterEp10incontrolFieldEndpointtypeEnumInterrupt   RegisterEp10incontrolFieldEndpoint_typeEnumType = 0x3

	RegisterEp10incontrolFieldEndpointtypeShift = 26
	RegisterEp10incontrolFieldEndpointtypeMask  = 0xc000000
)

func (r *RegisterEp10incontrolType) GetEndpointtype() RegisterEp10incontrolFieldEndpoint_typeEnumType {
	return RegisterEp10incontrolFieldEndpoint_typeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp10incontrolFieldEndpointtypeMask) >> RegisterEp10incontrolFieldEndpointtypeShift)
}

func (r *RegisterEp10incontrolType) SetEndpointtype(value RegisterEp10incontrolFieldEndpoint_typeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp10incontrolFieldEndpointtypeMask)|(uint32(value)<<RegisterEp10incontrolFieldEndpointtypeShift))
}

const (
	RegisterEp10incontrolFieldInterruptperdoublebuffShift = 28
	RegisterEp10incontrolFieldInterruptperdoublebuffMask  = 0x10000000
)

// GetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp10incontrolType) GetInterruptperdoublebuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp10incontrolFieldInterruptperdoublebuffMask) != 0
}

// SetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp10incontrolType) SetInterruptperdoublebuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp10incontrolFieldInterruptperdoublebuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp10incontrolFieldInterruptperdoublebuffMask)
	}
}

const (
	RegisterEp10incontrolFieldInterruptperbuffShift = 29
	RegisterEp10incontrolFieldInterruptperbuffMask  = 0x20000000
)

// GetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp10incontrolType) GetInterruptperbuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp10incontrolFieldInterruptperbuffMask) != 0
}

// SetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp10incontrolType) SetInterruptperbuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp10incontrolFieldInterruptperbuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp10incontrolFieldInterruptperbuffMask)
	}
}

const (
	RegisterEp10incontrolFieldDoublebufferedShift = 30
	RegisterEp10incontrolFieldDoublebufferedMask  = 0x40000000
)

// GetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp10incontrolType) GetDoublebuffered() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp10incontrolFieldDoublebufferedMask) != 0
}

// SetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp10incontrolType) SetDoublebuffered(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp10incontrolFieldDoublebufferedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp10incontrolFieldDoublebufferedMask)
	}
}

const (
	RegisterEp10incontrolFieldEnableShift = 31
	RegisterEp10incontrolFieldEnableMask  = 0x80000000
)

// GetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp10incontrolType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp10incontrolFieldEnableMask) != 0
}

// SetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp10incontrolType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp10incontrolFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp10incontrolFieldEnableMask)
	}
}

type RegisterEp10outcontrolType uint32

func (r *RegisterEp10outcontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp10outcontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp10outcontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp10outcontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp10outcontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp10outcontrolFieldBufferaddressShift = 0
	RegisterEp10outcontrolFieldBufferaddressMask  = 0xffff
)

// GetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp10outcontrolType) GetBufferaddress() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp10outcontrolFieldBufferaddressMask) >> RegisterEp10outcontrolFieldBufferaddressShift)
}

// SetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp10outcontrolType) SetBufferaddress(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp10outcontrolFieldBufferaddressMask)|(uint32(value)<<RegisterEp10outcontrolFieldBufferaddressShift))
}

const (
	RegisterEp10outcontrolFieldInterruptonnakShift = 16
	RegisterEp10outcontrolFieldInterruptonnakMask  = 0x10000
)

// GetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp10outcontrolType) GetInterruptonnak() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp10outcontrolFieldInterruptonnakMask) != 0
}

// SetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp10outcontrolType) SetInterruptonnak(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp10outcontrolFieldInterruptonnakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp10outcontrolFieldInterruptonnakMask)
	}
}

const (
	RegisterEp10outcontrolFieldInterruptonstallShift = 17
	RegisterEp10outcontrolFieldInterruptonstallMask  = 0x20000
)

// GetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp10outcontrolType) GetInterruptonstall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp10outcontrolFieldInterruptonstallMask) != 0
}

// SetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp10outcontrolType) SetInterruptonstall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp10outcontrolFieldInterruptonstallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp10outcontrolFieldInterruptonstallMask)
	}
}

type RegisterEp10outcontrolFieldEndpoint_typeEnumType uint8

const (
	RegisterEp10outcontrolFieldEndpointtypeEnumControl     RegisterEp10outcontrolFieldEndpoint_typeEnumType = 0x0
	RegisterEp10outcontrolFieldEndpointtypeEnumIsochronous RegisterEp10outcontrolFieldEndpoint_typeEnumType = 0x1
	RegisterEp10outcontrolFieldEndpointtypeEnumBulk        RegisterEp10outcontrolFieldEndpoint_typeEnumType = 0x2
	RegisterEp10outcontrolFieldEndpointtypeEnumInterrupt   RegisterEp10outcontrolFieldEndpoint_typeEnumType = 0x3

	RegisterEp10outcontrolFieldEndpointtypeShift = 26
	RegisterEp10outcontrolFieldEndpointtypeMask  = 0xc000000
)

func (r *RegisterEp10outcontrolType) GetEndpointtype() RegisterEp10outcontrolFieldEndpoint_typeEnumType {
	return RegisterEp10outcontrolFieldEndpoint_typeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp10outcontrolFieldEndpointtypeMask) >> RegisterEp10outcontrolFieldEndpointtypeShift)
}

func (r *RegisterEp10outcontrolType) SetEndpointtype(value RegisterEp10outcontrolFieldEndpoint_typeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp10outcontrolFieldEndpointtypeMask)|(uint32(value)<<RegisterEp10outcontrolFieldEndpointtypeShift))
}

const (
	RegisterEp10outcontrolFieldInterruptperdoublebuffShift = 28
	RegisterEp10outcontrolFieldInterruptperdoublebuffMask  = 0x10000000
)

// GetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp10outcontrolType) GetInterruptperdoublebuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp10outcontrolFieldInterruptperdoublebuffMask) != 0
}

// SetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp10outcontrolType) SetInterruptperdoublebuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp10outcontrolFieldInterruptperdoublebuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp10outcontrolFieldInterruptperdoublebuffMask)
	}
}

const (
	RegisterEp10outcontrolFieldInterruptperbuffShift = 29
	RegisterEp10outcontrolFieldInterruptperbuffMask  = 0x20000000
)

// GetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp10outcontrolType) GetInterruptperbuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp10outcontrolFieldInterruptperbuffMask) != 0
}

// SetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp10outcontrolType) SetInterruptperbuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp10outcontrolFieldInterruptperbuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp10outcontrolFieldInterruptperbuffMask)
	}
}

const (
	RegisterEp10outcontrolFieldDoublebufferedShift = 30
	RegisterEp10outcontrolFieldDoublebufferedMask  = 0x40000000
)

// GetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp10outcontrolType) GetDoublebuffered() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp10outcontrolFieldDoublebufferedMask) != 0
}

// SetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp10outcontrolType) SetDoublebuffered(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp10outcontrolFieldDoublebufferedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp10outcontrolFieldDoublebufferedMask)
	}
}

const (
	RegisterEp10outcontrolFieldEnableShift = 31
	RegisterEp10outcontrolFieldEnableMask  = 0x80000000
)

// GetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp10outcontrolType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp10outcontrolFieldEnableMask) != 0
}

// SetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp10outcontrolType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp10outcontrolFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp10outcontrolFieldEnableMask)
	}
}

type RegisterEp11incontrolType uint32

func (r *RegisterEp11incontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp11incontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp11incontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp11incontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp11incontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp11incontrolFieldBufferaddressShift = 0
	RegisterEp11incontrolFieldBufferaddressMask  = 0xffff
)

// GetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp11incontrolType) GetBufferaddress() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp11incontrolFieldBufferaddressMask) >> RegisterEp11incontrolFieldBufferaddressShift)
}

// SetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp11incontrolType) SetBufferaddress(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp11incontrolFieldBufferaddressMask)|(uint32(value)<<RegisterEp11incontrolFieldBufferaddressShift))
}

const (
	RegisterEp11incontrolFieldInterruptonnakShift = 16
	RegisterEp11incontrolFieldInterruptonnakMask  = 0x10000
)

// GetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp11incontrolType) GetInterruptonnak() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp11incontrolFieldInterruptonnakMask) != 0
}

// SetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp11incontrolType) SetInterruptonnak(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp11incontrolFieldInterruptonnakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp11incontrolFieldInterruptonnakMask)
	}
}

const (
	RegisterEp11incontrolFieldInterruptonstallShift = 17
	RegisterEp11incontrolFieldInterruptonstallMask  = 0x20000
)

// GetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp11incontrolType) GetInterruptonstall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp11incontrolFieldInterruptonstallMask) != 0
}

// SetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp11incontrolType) SetInterruptonstall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp11incontrolFieldInterruptonstallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp11incontrolFieldInterruptonstallMask)
	}
}

type RegisterEp11incontrolFieldEndpoint_typeEnumType uint8

const (
	RegisterEp11incontrolFieldEndpointtypeEnumControl     RegisterEp11incontrolFieldEndpoint_typeEnumType = 0x0
	RegisterEp11incontrolFieldEndpointtypeEnumIsochronous RegisterEp11incontrolFieldEndpoint_typeEnumType = 0x1
	RegisterEp11incontrolFieldEndpointtypeEnumBulk        RegisterEp11incontrolFieldEndpoint_typeEnumType = 0x2
	RegisterEp11incontrolFieldEndpointtypeEnumInterrupt   RegisterEp11incontrolFieldEndpoint_typeEnumType = 0x3

	RegisterEp11incontrolFieldEndpointtypeShift = 26
	RegisterEp11incontrolFieldEndpointtypeMask  = 0xc000000
)

func (r *RegisterEp11incontrolType) GetEndpointtype() RegisterEp11incontrolFieldEndpoint_typeEnumType {
	return RegisterEp11incontrolFieldEndpoint_typeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp11incontrolFieldEndpointtypeMask) >> RegisterEp11incontrolFieldEndpointtypeShift)
}

func (r *RegisterEp11incontrolType) SetEndpointtype(value RegisterEp11incontrolFieldEndpoint_typeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp11incontrolFieldEndpointtypeMask)|(uint32(value)<<RegisterEp11incontrolFieldEndpointtypeShift))
}

const (
	RegisterEp11incontrolFieldInterruptperdoublebuffShift = 28
	RegisterEp11incontrolFieldInterruptperdoublebuffMask  = 0x10000000
)

// GetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp11incontrolType) GetInterruptperdoublebuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp11incontrolFieldInterruptperdoublebuffMask) != 0
}

// SetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp11incontrolType) SetInterruptperdoublebuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp11incontrolFieldInterruptperdoublebuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp11incontrolFieldInterruptperdoublebuffMask)
	}
}

const (
	RegisterEp11incontrolFieldInterruptperbuffShift = 29
	RegisterEp11incontrolFieldInterruptperbuffMask  = 0x20000000
)

// GetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp11incontrolType) GetInterruptperbuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp11incontrolFieldInterruptperbuffMask) != 0
}

// SetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp11incontrolType) SetInterruptperbuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp11incontrolFieldInterruptperbuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp11incontrolFieldInterruptperbuffMask)
	}
}

const (
	RegisterEp11incontrolFieldDoublebufferedShift = 30
	RegisterEp11incontrolFieldDoublebufferedMask  = 0x40000000
)

// GetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp11incontrolType) GetDoublebuffered() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp11incontrolFieldDoublebufferedMask) != 0
}

// SetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp11incontrolType) SetDoublebuffered(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp11incontrolFieldDoublebufferedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp11incontrolFieldDoublebufferedMask)
	}
}

const (
	RegisterEp11incontrolFieldEnableShift = 31
	RegisterEp11incontrolFieldEnableMask  = 0x80000000
)

// GetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp11incontrolType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp11incontrolFieldEnableMask) != 0
}

// SetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp11incontrolType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp11incontrolFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp11incontrolFieldEnableMask)
	}
}

type RegisterEp11outcontrolType uint32

func (r *RegisterEp11outcontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp11outcontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp11outcontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp11outcontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp11outcontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp11outcontrolFieldBufferaddressShift = 0
	RegisterEp11outcontrolFieldBufferaddressMask  = 0xffff
)

// GetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp11outcontrolType) GetBufferaddress() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp11outcontrolFieldBufferaddressMask) >> RegisterEp11outcontrolFieldBufferaddressShift)
}

// SetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp11outcontrolType) SetBufferaddress(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp11outcontrolFieldBufferaddressMask)|(uint32(value)<<RegisterEp11outcontrolFieldBufferaddressShift))
}

const (
	RegisterEp11outcontrolFieldInterruptonnakShift = 16
	RegisterEp11outcontrolFieldInterruptonnakMask  = 0x10000
)

// GetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp11outcontrolType) GetInterruptonnak() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp11outcontrolFieldInterruptonnakMask) != 0
}

// SetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp11outcontrolType) SetInterruptonnak(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp11outcontrolFieldInterruptonnakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp11outcontrolFieldInterruptonnakMask)
	}
}

const (
	RegisterEp11outcontrolFieldInterruptonstallShift = 17
	RegisterEp11outcontrolFieldInterruptonstallMask  = 0x20000
)

// GetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp11outcontrolType) GetInterruptonstall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp11outcontrolFieldInterruptonstallMask) != 0
}

// SetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp11outcontrolType) SetInterruptonstall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp11outcontrolFieldInterruptonstallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp11outcontrolFieldInterruptonstallMask)
	}
}

type RegisterEp11outcontrolFieldEndpoint_typeEnumType uint8

const (
	RegisterEp11outcontrolFieldEndpointtypeEnumControl     RegisterEp11outcontrolFieldEndpoint_typeEnumType = 0x0
	RegisterEp11outcontrolFieldEndpointtypeEnumIsochronous RegisterEp11outcontrolFieldEndpoint_typeEnumType = 0x1
	RegisterEp11outcontrolFieldEndpointtypeEnumBulk        RegisterEp11outcontrolFieldEndpoint_typeEnumType = 0x2
	RegisterEp11outcontrolFieldEndpointtypeEnumInterrupt   RegisterEp11outcontrolFieldEndpoint_typeEnumType = 0x3

	RegisterEp11outcontrolFieldEndpointtypeShift = 26
	RegisterEp11outcontrolFieldEndpointtypeMask  = 0xc000000
)

func (r *RegisterEp11outcontrolType) GetEndpointtype() RegisterEp11outcontrolFieldEndpoint_typeEnumType {
	return RegisterEp11outcontrolFieldEndpoint_typeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp11outcontrolFieldEndpointtypeMask) >> RegisterEp11outcontrolFieldEndpointtypeShift)
}

func (r *RegisterEp11outcontrolType) SetEndpointtype(value RegisterEp11outcontrolFieldEndpoint_typeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp11outcontrolFieldEndpointtypeMask)|(uint32(value)<<RegisterEp11outcontrolFieldEndpointtypeShift))
}

const (
	RegisterEp11outcontrolFieldInterruptperdoublebuffShift = 28
	RegisterEp11outcontrolFieldInterruptperdoublebuffMask  = 0x10000000
)

// GetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp11outcontrolType) GetInterruptperdoublebuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp11outcontrolFieldInterruptperdoublebuffMask) != 0
}

// SetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp11outcontrolType) SetInterruptperdoublebuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp11outcontrolFieldInterruptperdoublebuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp11outcontrolFieldInterruptperdoublebuffMask)
	}
}

const (
	RegisterEp11outcontrolFieldInterruptperbuffShift = 29
	RegisterEp11outcontrolFieldInterruptperbuffMask  = 0x20000000
)

// GetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp11outcontrolType) GetInterruptperbuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp11outcontrolFieldInterruptperbuffMask) != 0
}

// SetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp11outcontrolType) SetInterruptperbuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp11outcontrolFieldInterruptperbuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp11outcontrolFieldInterruptperbuffMask)
	}
}

const (
	RegisterEp11outcontrolFieldDoublebufferedShift = 30
	RegisterEp11outcontrolFieldDoublebufferedMask  = 0x40000000
)

// GetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp11outcontrolType) GetDoublebuffered() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp11outcontrolFieldDoublebufferedMask) != 0
}

// SetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp11outcontrolType) SetDoublebuffered(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp11outcontrolFieldDoublebufferedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp11outcontrolFieldDoublebufferedMask)
	}
}

const (
	RegisterEp11outcontrolFieldEnableShift = 31
	RegisterEp11outcontrolFieldEnableMask  = 0x80000000
)

// GetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp11outcontrolType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp11outcontrolFieldEnableMask) != 0
}

// SetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp11outcontrolType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp11outcontrolFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp11outcontrolFieldEnableMask)
	}
}

type RegisterEp12incontrolType uint32

func (r *RegisterEp12incontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp12incontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp12incontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp12incontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp12incontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp12incontrolFieldBufferaddressShift = 0
	RegisterEp12incontrolFieldBufferaddressMask  = 0xffff
)

// GetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp12incontrolType) GetBufferaddress() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp12incontrolFieldBufferaddressMask) >> RegisterEp12incontrolFieldBufferaddressShift)
}

// SetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp12incontrolType) SetBufferaddress(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp12incontrolFieldBufferaddressMask)|(uint32(value)<<RegisterEp12incontrolFieldBufferaddressShift))
}

const (
	RegisterEp12incontrolFieldInterruptonnakShift = 16
	RegisterEp12incontrolFieldInterruptonnakMask  = 0x10000
)

// GetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp12incontrolType) GetInterruptonnak() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp12incontrolFieldInterruptonnakMask) != 0
}

// SetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp12incontrolType) SetInterruptonnak(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp12incontrolFieldInterruptonnakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp12incontrolFieldInterruptonnakMask)
	}
}

const (
	RegisterEp12incontrolFieldInterruptonstallShift = 17
	RegisterEp12incontrolFieldInterruptonstallMask  = 0x20000
)

// GetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp12incontrolType) GetInterruptonstall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp12incontrolFieldInterruptonstallMask) != 0
}

// SetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp12incontrolType) SetInterruptonstall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp12incontrolFieldInterruptonstallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp12incontrolFieldInterruptonstallMask)
	}
}

type RegisterEp12incontrolFieldEndpoint_typeEnumType uint8

const (
	RegisterEp12incontrolFieldEndpointtypeEnumControl     RegisterEp12incontrolFieldEndpoint_typeEnumType = 0x0
	RegisterEp12incontrolFieldEndpointtypeEnumIsochronous RegisterEp12incontrolFieldEndpoint_typeEnumType = 0x1
	RegisterEp12incontrolFieldEndpointtypeEnumBulk        RegisterEp12incontrolFieldEndpoint_typeEnumType = 0x2
	RegisterEp12incontrolFieldEndpointtypeEnumInterrupt   RegisterEp12incontrolFieldEndpoint_typeEnumType = 0x3

	RegisterEp12incontrolFieldEndpointtypeShift = 26
	RegisterEp12incontrolFieldEndpointtypeMask  = 0xc000000
)

func (r *RegisterEp12incontrolType) GetEndpointtype() RegisterEp12incontrolFieldEndpoint_typeEnumType {
	return RegisterEp12incontrolFieldEndpoint_typeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp12incontrolFieldEndpointtypeMask) >> RegisterEp12incontrolFieldEndpointtypeShift)
}

func (r *RegisterEp12incontrolType) SetEndpointtype(value RegisterEp12incontrolFieldEndpoint_typeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp12incontrolFieldEndpointtypeMask)|(uint32(value)<<RegisterEp12incontrolFieldEndpointtypeShift))
}

const (
	RegisterEp12incontrolFieldInterruptperdoublebuffShift = 28
	RegisterEp12incontrolFieldInterruptperdoublebuffMask  = 0x10000000
)

// GetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp12incontrolType) GetInterruptperdoublebuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp12incontrolFieldInterruptperdoublebuffMask) != 0
}

// SetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp12incontrolType) SetInterruptperdoublebuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp12incontrolFieldInterruptperdoublebuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp12incontrolFieldInterruptperdoublebuffMask)
	}
}

const (
	RegisterEp12incontrolFieldInterruptperbuffShift = 29
	RegisterEp12incontrolFieldInterruptperbuffMask  = 0x20000000
)

// GetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp12incontrolType) GetInterruptperbuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp12incontrolFieldInterruptperbuffMask) != 0
}

// SetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp12incontrolType) SetInterruptperbuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp12incontrolFieldInterruptperbuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp12incontrolFieldInterruptperbuffMask)
	}
}

const (
	RegisterEp12incontrolFieldDoublebufferedShift = 30
	RegisterEp12incontrolFieldDoublebufferedMask  = 0x40000000
)

// GetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp12incontrolType) GetDoublebuffered() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp12incontrolFieldDoublebufferedMask) != 0
}

// SetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp12incontrolType) SetDoublebuffered(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp12incontrolFieldDoublebufferedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp12incontrolFieldDoublebufferedMask)
	}
}

const (
	RegisterEp12incontrolFieldEnableShift = 31
	RegisterEp12incontrolFieldEnableMask  = 0x80000000
)

// GetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp12incontrolType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp12incontrolFieldEnableMask) != 0
}

// SetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp12incontrolType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp12incontrolFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp12incontrolFieldEnableMask)
	}
}

type RegisterEp12outcontrolType uint32

func (r *RegisterEp12outcontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp12outcontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp12outcontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp12outcontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp12outcontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp12outcontrolFieldBufferaddressShift = 0
	RegisterEp12outcontrolFieldBufferaddressMask  = 0xffff
)

// GetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp12outcontrolType) GetBufferaddress() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp12outcontrolFieldBufferaddressMask) >> RegisterEp12outcontrolFieldBufferaddressShift)
}

// SetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp12outcontrolType) SetBufferaddress(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp12outcontrolFieldBufferaddressMask)|(uint32(value)<<RegisterEp12outcontrolFieldBufferaddressShift))
}

const (
	RegisterEp12outcontrolFieldInterruptonnakShift = 16
	RegisterEp12outcontrolFieldInterruptonnakMask  = 0x10000
)

// GetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp12outcontrolType) GetInterruptonnak() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp12outcontrolFieldInterruptonnakMask) != 0
}

// SetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp12outcontrolType) SetInterruptonnak(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp12outcontrolFieldInterruptonnakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp12outcontrolFieldInterruptonnakMask)
	}
}

const (
	RegisterEp12outcontrolFieldInterruptonstallShift = 17
	RegisterEp12outcontrolFieldInterruptonstallMask  = 0x20000
)

// GetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp12outcontrolType) GetInterruptonstall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp12outcontrolFieldInterruptonstallMask) != 0
}

// SetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp12outcontrolType) SetInterruptonstall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp12outcontrolFieldInterruptonstallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp12outcontrolFieldInterruptonstallMask)
	}
}

type RegisterEp12outcontrolFieldEndpoint_typeEnumType uint8

const (
	RegisterEp12outcontrolFieldEndpointtypeEnumControl     RegisterEp12outcontrolFieldEndpoint_typeEnumType = 0x0
	RegisterEp12outcontrolFieldEndpointtypeEnumIsochronous RegisterEp12outcontrolFieldEndpoint_typeEnumType = 0x1
	RegisterEp12outcontrolFieldEndpointtypeEnumBulk        RegisterEp12outcontrolFieldEndpoint_typeEnumType = 0x2
	RegisterEp12outcontrolFieldEndpointtypeEnumInterrupt   RegisterEp12outcontrolFieldEndpoint_typeEnumType = 0x3

	RegisterEp12outcontrolFieldEndpointtypeShift = 26
	RegisterEp12outcontrolFieldEndpointtypeMask  = 0xc000000
)

func (r *RegisterEp12outcontrolType) GetEndpointtype() RegisterEp12outcontrolFieldEndpoint_typeEnumType {
	return RegisterEp12outcontrolFieldEndpoint_typeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp12outcontrolFieldEndpointtypeMask) >> RegisterEp12outcontrolFieldEndpointtypeShift)
}

func (r *RegisterEp12outcontrolType) SetEndpointtype(value RegisterEp12outcontrolFieldEndpoint_typeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp12outcontrolFieldEndpointtypeMask)|(uint32(value)<<RegisterEp12outcontrolFieldEndpointtypeShift))
}

const (
	RegisterEp12outcontrolFieldInterruptperdoublebuffShift = 28
	RegisterEp12outcontrolFieldInterruptperdoublebuffMask  = 0x10000000
)

// GetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp12outcontrolType) GetInterruptperdoublebuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp12outcontrolFieldInterruptperdoublebuffMask) != 0
}

// SetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp12outcontrolType) SetInterruptperdoublebuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp12outcontrolFieldInterruptperdoublebuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp12outcontrolFieldInterruptperdoublebuffMask)
	}
}

const (
	RegisterEp12outcontrolFieldInterruptperbuffShift = 29
	RegisterEp12outcontrolFieldInterruptperbuffMask  = 0x20000000
)

// GetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp12outcontrolType) GetInterruptperbuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp12outcontrolFieldInterruptperbuffMask) != 0
}

// SetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp12outcontrolType) SetInterruptperbuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp12outcontrolFieldInterruptperbuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp12outcontrolFieldInterruptperbuffMask)
	}
}

const (
	RegisterEp12outcontrolFieldDoublebufferedShift = 30
	RegisterEp12outcontrolFieldDoublebufferedMask  = 0x40000000
)

// GetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp12outcontrolType) GetDoublebuffered() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp12outcontrolFieldDoublebufferedMask) != 0
}

// SetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp12outcontrolType) SetDoublebuffered(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp12outcontrolFieldDoublebufferedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp12outcontrolFieldDoublebufferedMask)
	}
}

const (
	RegisterEp12outcontrolFieldEnableShift = 31
	RegisterEp12outcontrolFieldEnableMask  = 0x80000000
)

// GetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp12outcontrolType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp12outcontrolFieldEnableMask) != 0
}

// SetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp12outcontrolType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp12outcontrolFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp12outcontrolFieldEnableMask)
	}
}

type RegisterEp13incontrolType uint32

func (r *RegisterEp13incontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp13incontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp13incontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp13incontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp13incontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp13incontrolFieldBufferaddressShift = 0
	RegisterEp13incontrolFieldBufferaddressMask  = 0xffff
)

// GetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp13incontrolType) GetBufferaddress() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp13incontrolFieldBufferaddressMask) >> RegisterEp13incontrolFieldBufferaddressShift)
}

// SetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp13incontrolType) SetBufferaddress(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp13incontrolFieldBufferaddressMask)|(uint32(value)<<RegisterEp13incontrolFieldBufferaddressShift))
}

const (
	RegisterEp13incontrolFieldInterruptonnakShift = 16
	RegisterEp13incontrolFieldInterruptonnakMask  = 0x10000
)

// GetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp13incontrolType) GetInterruptonnak() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp13incontrolFieldInterruptonnakMask) != 0
}

// SetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp13incontrolType) SetInterruptonnak(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp13incontrolFieldInterruptonnakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp13incontrolFieldInterruptonnakMask)
	}
}

const (
	RegisterEp13incontrolFieldInterruptonstallShift = 17
	RegisterEp13incontrolFieldInterruptonstallMask  = 0x20000
)

// GetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp13incontrolType) GetInterruptonstall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp13incontrolFieldInterruptonstallMask) != 0
}

// SetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp13incontrolType) SetInterruptonstall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp13incontrolFieldInterruptonstallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp13incontrolFieldInterruptonstallMask)
	}
}

type RegisterEp13incontrolFieldEndpoint_typeEnumType uint8

const (
	RegisterEp13incontrolFieldEndpointtypeEnumControl     RegisterEp13incontrolFieldEndpoint_typeEnumType = 0x0
	RegisterEp13incontrolFieldEndpointtypeEnumIsochronous RegisterEp13incontrolFieldEndpoint_typeEnumType = 0x1
	RegisterEp13incontrolFieldEndpointtypeEnumBulk        RegisterEp13incontrolFieldEndpoint_typeEnumType = 0x2
	RegisterEp13incontrolFieldEndpointtypeEnumInterrupt   RegisterEp13incontrolFieldEndpoint_typeEnumType = 0x3

	RegisterEp13incontrolFieldEndpointtypeShift = 26
	RegisterEp13incontrolFieldEndpointtypeMask  = 0xc000000
)

func (r *RegisterEp13incontrolType) GetEndpointtype() RegisterEp13incontrolFieldEndpoint_typeEnumType {
	return RegisterEp13incontrolFieldEndpoint_typeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp13incontrolFieldEndpointtypeMask) >> RegisterEp13incontrolFieldEndpointtypeShift)
}

func (r *RegisterEp13incontrolType) SetEndpointtype(value RegisterEp13incontrolFieldEndpoint_typeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp13incontrolFieldEndpointtypeMask)|(uint32(value)<<RegisterEp13incontrolFieldEndpointtypeShift))
}

const (
	RegisterEp13incontrolFieldInterruptperdoublebuffShift = 28
	RegisterEp13incontrolFieldInterruptperdoublebuffMask  = 0x10000000
)

// GetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp13incontrolType) GetInterruptperdoublebuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp13incontrolFieldInterruptperdoublebuffMask) != 0
}

// SetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp13incontrolType) SetInterruptperdoublebuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp13incontrolFieldInterruptperdoublebuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp13incontrolFieldInterruptperdoublebuffMask)
	}
}

const (
	RegisterEp13incontrolFieldInterruptperbuffShift = 29
	RegisterEp13incontrolFieldInterruptperbuffMask  = 0x20000000
)

// GetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp13incontrolType) GetInterruptperbuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp13incontrolFieldInterruptperbuffMask) != 0
}

// SetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp13incontrolType) SetInterruptperbuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp13incontrolFieldInterruptperbuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp13incontrolFieldInterruptperbuffMask)
	}
}

const (
	RegisterEp13incontrolFieldDoublebufferedShift = 30
	RegisterEp13incontrolFieldDoublebufferedMask  = 0x40000000
)

// GetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp13incontrolType) GetDoublebuffered() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp13incontrolFieldDoublebufferedMask) != 0
}

// SetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp13incontrolType) SetDoublebuffered(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp13incontrolFieldDoublebufferedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp13incontrolFieldDoublebufferedMask)
	}
}

const (
	RegisterEp13incontrolFieldEnableShift = 31
	RegisterEp13incontrolFieldEnableMask  = 0x80000000
)

// GetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp13incontrolType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp13incontrolFieldEnableMask) != 0
}

// SetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp13incontrolType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp13incontrolFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp13incontrolFieldEnableMask)
	}
}

type RegisterEp13outcontrolType uint32

func (r *RegisterEp13outcontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp13outcontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp13outcontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp13outcontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp13outcontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp13outcontrolFieldBufferaddressShift = 0
	RegisterEp13outcontrolFieldBufferaddressMask  = 0xffff
)

// GetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp13outcontrolType) GetBufferaddress() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp13outcontrolFieldBufferaddressMask) >> RegisterEp13outcontrolFieldBufferaddressShift)
}

// SetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp13outcontrolType) SetBufferaddress(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp13outcontrolFieldBufferaddressMask)|(uint32(value)<<RegisterEp13outcontrolFieldBufferaddressShift))
}

const (
	RegisterEp13outcontrolFieldInterruptonnakShift = 16
	RegisterEp13outcontrolFieldInterruptonnakMask  = 0x10000
)

// GetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp13outcontrolType) GetInterruptonnak() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp13outcontrolFieldInterruptonnakMask) != 0
}

// SetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp13outcontrolType) SetInterruptonnak(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp13outcontrolFieldInterruptonnakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp13outcontrolFieldInterruptonnakMask)
	}
}

const (
	RegisterEp13outcontrolFieldInterruptonstallShift = 17
	RegisterEp13outcontrolFieldInterruptonstallMask  = 0x20000
)

// GetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp13outcontrolType) GetInterruptonstall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp13outcontrolFieldInterruptonstallMask) != 0
}

// SetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp13outcontrolType) SetInterruptonstall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp13outcontrolFieldInterruptonstallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp13outcontrolFieldInterruptonstallMask)
	}
}

type RegisterEp13outcontrolFieldEndpoint_typeEnumType uint8

const (
	RegisterEp13outcontrolFieldEndpointtypeEnumControl     RegisterEp13outcontrolFieldEndpoint_typeEnumType = 0x0
	RegisterEp13outcontrolFieldEndpointtypeEnumIsochronous RegisterEp13outcontrolFieldEndpoint_typeEnumType = 0x1
	RegisterEp13outcontrolFieldEndpointtypeEnumBulk        RegisterEp13outcontrolFieldEndpoint_typeEnumType = 0x2
	RegisterEp13outcontrolFieldEndpointtypeEnumInterrupt   RegisterEp13outcontrolFieldEndpoint_typeEnumType = 0x3

	RegisterEp13outcontrolFieldEndpointtypeShift = 26
	RegisterEp13outcontrolFieldEndpointtypeMask  = 0xc000000
)

func (r *RegisterEp13outcontrolType) GetEndpointtype() RegisterEp13outcontrolFieldEndpoint_typeEnumType {
	return RegisterEp13outcontrolFieldEndpoint_typeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp13outcontrolFieldEndpointtypeMask) >> RegisterEp13outcontrolFieldEndpointtypeShift)
}

func (r *RegisterEp13outcontrolType) SetEndpointtype(value RegisterEp13outcontrolFieldEndpoint_typeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp13outcontrolFieldEndpointtypeMask)|(uint32(value)<<RegisterEp13outcontrolFieldEndpointtypeShift))
}

const (
	RegisterEp13outcontrolFieldInterruptperdoublebuffShift = 28
	RegisterEp13outcontrolFieldInterruptperdoublebuffMask  = 0x10000000
)

// GetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp13outcontrolType) GetInterruptperdoublebuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp13outcontrolFieldInterruptperdoublebuffMask) != 0
}

// SetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp13outcontrolType) SetInterruptperdoublebuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp13outcontrolFieldInterruptperdoublebuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp13outcontrolFieldInterruptperdoublebuffMask)
	}
}

const (
	RegisterEp13outcontrolFieldInterruptperbuffShift = 29
	RegisterEp13outcontrolFieldInterruptperbuffMask  = 0x20000000
)

// GetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp13outcontrolType) GetInterruptperbuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp13outcontrolFieldInterruptperbuffMask) != 0
}

// SetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp13outcontrolType) SetInterruptperbuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp13outcontrolFieldInterruptperbuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp13outcontrolFieldInterruptperbuffMask)
	}
}

const (
	RegisterEp13outcontrolFieldDoublebufferedShift = 30
	RegisterEp13outcontrolFieldDoublebufferedMask  = 0x40000000
)

// GetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp13outcontrolType) GetDoublebuffered() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp13outcontrolFieldDoublebufferedMask) != 0
}

// SetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp13outcontrolType) SetDoublebuffered(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp13outcontrolFieldDoublebufferedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp13outcontrolFieldDoublebufferedMask)
	}
}

const (
	RegisterEp13outcontrolFieldEnableShift = 31
	RegisterEp13outcontrolFieldEnableMask  = 0x80000000
)

// GetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp13outcontrolType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp13outcontrolFieldEnableMask) != 0
}

// SetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp13outcontrolType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp13outcontrolFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp13outcontrolFieldEnableMask)
	}
}

type RegisterEp14incontrolType uint32

func (r *RegisterEp14incontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp14incontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp14incontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp14incontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp14incontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp14incontrolFieldBufferaddressShift = 0
	RegisterEp14incontrolFieldBufferaddressMask  = 0xffff
)

// GetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp14incontrolType) GetBufferaddress() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp14incontrolFieldBufferaddressMask) >> RegisterEp14incontrolFieldBufferaddressShift)
}

// SetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp14incontrolType) SetBufferaddress(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp14incontrolFieldBufferaddressMask)|(uint32(value)<<RegisterEp14incontrolFieldBufferaddressShift))
}

const (
	RegisterEp14incontrolFieldInterruptonnakShift = 16
	RegisterEp14incontrolFieldInterruptonnakMask  = 0x10000
)

// GetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp14incontrolType) GetInterruptonnak() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp14incontrolFieldInterruptonnakMask) != 0
}

// SetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp14incontrolType) SetInterruptonnak(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp14incontrolFieldInterruptonnakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp14incontrolFieldInterruptonnakMask)
	}
}

const (
	RegisterEp14incontrolFieldInterruptonstallShift = 17
	RegisterEp14incontrolFieldInterruptonstallMask  = 0x20000
)

// GetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp14incontrolType) GetInterruptonstall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp14incontrolFieldInterruptonstallMask) != 0
}

// SetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp14incontrolType) SetInterruptonstall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp14incontrolFieldInterruptonstallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp14incontrolFieldInterruptonstallMask)
	}
}

type RegisterEp14incontrolFieldEndpoint_typeEnumType uint8

const (
	RegisterEp14incontrolFieldEndpointtypeEnumControl     RegisterEp14incontrolFieldEndpoint_typeEnumType = 0x0
	RegisterEp14incontrolFieldEndpointtypeEnumIsochronous RegisterEp14incontrolFieldEndpoint_typeEnumType = 0x1
	RegisterEp14incontrolFieldEndpointtypeEnumBulk        RegisterEp14incontrolFieldEndpoint_typeEnumType = 0x2
	RegisterEp14incontrolFieldEndpointtypeEnumInterrupt   RegisterEp14incontrolFieldEndpoint_typeEnumType = 0x3

	RegisterEp14incontrolFieldEndpointtypeShift = 26
	RegisterEp14incontrolFieldEndpointtypeMask  = 0xc000000
)

func (r *RegisterEp14incontrolType) GetEndpointtype() RegisterEp14incontrolFieldEndpoint_typeEnumType {
	return RegisterEp14incontrolFieldEndpoint_typeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp14incontrolFieldEndpointtypeMask) >> RegisterEp14incontrolFieldEndpointtypeShift)
}

func (r *RegisterEp14incontrolType) SetEndpointtype(value RegisterEp14incontrolFieldEndpoint_typeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp14incontrolFieldEndpointtypeMask)|(uint32(value)<<RegisterEp14incontrolFieldEndpointtypeShift))
}

const (
	RegisterEp14incontrolFieldInterruptperdoublebuffShift = 28
	RegisterEp14incontrolFieldInterruptperdoublebuffMask  = 0x10000000
)

// GetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp14incontrolType) GetInterruptperdoublebuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp14incontrolFieldInterruptperdoublebuffMask) != 0
}

// SetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp14incontrolType) SetInterruptperdoublebuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp14incontrolFieldInterruptperdoublebuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp14incontrolFieldInterruptperdoublebuffMask)
	}
}

const (
	RegisterEp14incontrolFieldInterruptperbuffShift = 29
	RegisterEp14incontrolFieldInterruptperbuffMask  = 0x20000000
)

// GetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp14incontrolType) GetInterruptperbuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp14incontrolFieldInterruptperbuffMask) != 0
}

// SetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp14incontrolType) SetInterruptperbuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp14incontrolFieldInterruptperbuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp14incontrolFieldInterruptperbuffMask)
	}
}

const (
	RegisterEp14incontrolFieldDoublebufferedShift = 30
	RegisterEp14incontrolFieldDoublebufferedMask  = 0x40000000
)

// GetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp14incontrolType) GetDoublebuffered() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp14incontrolFieldDoublebufferedMask) != 0
}

// SetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp14incontrolType) SetDoublebuffered(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp14incontrolFieldDoublebufferedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp14incontrolFieldDoublebufferedMask)
	}
}

const (
	RegisterEp14incontrolFieldEnableShift = 31
	RegisterEp14incontrolFieldEnableMask  = 0x80000000
)

// GetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp14incontrolType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp14incontrolFieldEnableMask) != 0
}

// SetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp14incontrolType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp14incontrolFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp14incontrolFieldEnableMask)
	}
}

type RegisterEp14outcontrolType uint32

func (r *RegisterEp14outcontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp14outcontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp14outcontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp14outcontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp14outcontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp14outcontrolFieldBufferaddressShift = 0
	RegisterEp14outcontrolFieldBufferaddressMask  = 0xffff
)

// GetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp14outcontrolType) GetBufferaddress() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp14outcontrolFieldBufferaddressMask) >> RegisterEp14outcontrolFieldBufferaddressShift)
}

// SetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp14outcontrolType) SetBufferaddress(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp14outcontrolFieldBufferaddressMask)|(uint32(value)<<RegisterEp14outcontrolFieldBufferaddressShift))
}

const (
	RegisterEp14outcontrolFieldInterruptonnakShift = 16
	RegisterEp14outcontrolFieldInterruptonnakMask  = 0x10000
)

// GetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp14outcontrolType) GetInterruptonnak() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp14outcontrolFieldInterruptonnakMask) != 0
}

// SetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp14outcontrolType) SetInterruptonnak(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp14outcontrolFieldInterruptonnakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp14outcontrolFieldInterruptonnakMask)
	}
}

const (
	RegisterEp14outcontrolFieldInterruptonstallShift = 17
	RegisterEp14outcontrolFieldInterruptonstallMask  = 0x20000
)

// GetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp14outcontrolType) GetInterruptonstall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp14outcontrolFieldInterruptonstallMask) != 0
}

// SetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp14outcontrolType) SetInterruptonstall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp14outcontrolFieldInterruptonstallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp14outcontrolFieldInterruptonstallMask)
	}
}

type RegisterEp14outcontrolFieldEndpoint_typeEnumType uint8

const (
	RegisterEp14outcontrolFieldEndpointtypeEnumControl     RegisterEp14outcontrolFieldEndpoint_typeEnumType = 0x0
	RegisterEp14outcontrolFieldEndpointtypeEnumIsochronous RegisterEp14outcontrolFieldEndpoint_typeEnumType = 0x1
	RegisterEp14outcontrolFieldEndpointtypeEnumBulk        RegisterEp14outcontrolFieldEndpoint_typeEnumType = 0x2
	RegisterEp14outcontrolFieldEndpointtypeEnumInterrupt   RegisterEp14outcontrolFieldEndpoint_typeEnumType = 0x3

	RegisterEp14outcontrolFieldEndpointtypeShift = 26
	RegisterEp14outcontrolFieldEndpointtypeMask  = 0xc000000
)

func (r *RegisterEp14outcontrolType) GetEndpointtype() RegisterEp14outcontrolFieldEndpoint_typeEnumType {
	return RegisterEp14outcontrolFieldEndpoint_typeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp14outcontrolFieldEndpointtypeMask) >> RegisterEp14outcontrolFieldEndpointtypeShift)
}

func (r *RegisterEp14outcontrolType) SetEndpointtype(value RegisterEp14outcontrolFieldEndpoint_typeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp14outcontrolFieldEndpointtypeMask)|(uint32(value)<<RegisterEp14outcontrolFieldEndpointtypeShift))
}

const (
	RegisterEp14outcontrolFieldInterruptperdoublebuffShift = 28
	RegisterEp14outcontrolFieldInterruptperdoublebuffMask  = 0x10000000
)

// GetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp14outcontrolType) GetInterruptperdoublebuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp14outcontrolFieldInterruptperdoublebuffMask) != 0
}

// SetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp14outcontrolType) SetInterruptperdoublebuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp14outcontrolFieldInterruptperdoublebuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp14outcontrolFieldInterruptperdoublebuffMask)
	}
}

const (
	RegisterEp14outcontrolFieldInterruptperbuffShift = 29
	RegisterEp14outcontrolFieldInterruptperbuffMask  = 0x20000000
)

// GetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp14outcontrolType) GetInterruptperbuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp14outcontrolFieldInterruptperbuffMask) != 0
}

// SetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp14outcontrolType) SetInterruptperbuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp14outcontrolFieldInterruptperbuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp14outcontrolFieldInterruptperbuffMask)
	}
}

const (
	RegisterEp14outcontrolFieldDoublebufferedShift = 30
	RegisterEp14outcontrolFieldDoublebufferedMask  = 0x40000000
)

// GetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp14outcontrolType) GetDoublebuffered() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp14outcontrolFieldDoublebufferedMask) != 0
}

// SetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp14outcontrolType) SetDoublebuffered(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp14outcontrolFieldDoublebufferedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp14outcontrolFieldDoublebufferedMask)
	}
}

const (
	RegisterEp14outcontrolFieldEnableShift = 31
	RegisterEp14outcontrolFieldEnableMask  = 0x80000000
)

// GetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp14outcontrolType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp14outcontrolFieldEnableMask) != 0
}

// SetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp14outcontrolType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp14outcontrolFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp14outcontrolFieldEnableMask)
	}
}

type RegisterEp15incontrolType uint32

func (r *RegisterEp15incontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp15incontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp15incontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp15incontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp15incontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp15incontrolFieldBufferaddressShift = 0
	RegisterEp15incontrolFieldBufferaddressMask  = 0xffff
)

// GetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp15incontrolType) GetBufferaddress() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp15incontrolFieldBufferaddressMask) >> RegisterEp15incontrolFieldBufferaddressShift)
}

// SetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp15incontrolType) SetBufferaddress(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp15incontrolFieldBufferaddressMask)|(uint32(value)<<RegisterEp15incontrolFieldBufferaddressShift))
}

const (
	RegisterEp15incontrolFieldInterruptonnakShift = 16
	RegisterEp15incontrolFieldInterruptonnakMask  = 0x10000
)

// GetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp15incontrolType) GetInterruptonnak() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp15incontrolFieldInterruptonnakMask) != 0
}

// SetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp15incontrolType) SetInterruptonnak(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp15incontrolFieldInterruptonnakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp15incontrolFieldInterruptonnakMask)
	}
}

const (
	RegisterEp15incontrolFieldInterruptonstallShift = 17
	RegisterEp15incontrolFieldInterruptonstallMask  = 0x20000
)

// GetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp15incontrolType) GetInterruptonstall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp15incontrolFieldInterruptonstallMask) != 0
}

// SetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp15incontrolType) SetInterruptonstall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp15incontrolFieldInterruptonstallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp15incontrolFieldInterruptonstallMask)
	}
}

type RegisterEp15incontrolFieldEndpoint_typeEnumType uint8

const (
	RegisterEp15incontrolFieldEndpointtypeEnumControl     RegisterEp15incontrolFieldEndpoint_typeEnumType = 0x0
	RegisterEp15incontrolFieldEndpointtypeEnumIsochronous RegisterEp15incontrolFieldEndpoint_typeEnumType = 0x1
	RegisterEp15incontrolFieldEndpointtypeEnumBulk        RegisterEp15incontrolFieldEndpoint_typeEnumType = 0x2
	RegisterEp15incontrolFieldEndpointtypeEnumInterrupt   RegisterEp15incontrolFieldEndpoint_typeEnumType = 0x3

	RegisterEp15incontrolFieldEndpointtypeShift = 26
	RegisterEp15incontrolFieldEndpointtypeMask  = 0xc000000
)

func (r *RegisterEp15incontrolType) GetEndpointtype() RegisterEp15incontrolFieldEndpoint_typeEnumType {
	return RegisterEp15incontrolFieldEndpoint_typeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp15incontrolFieldEndpointtypeMask) >> RegisterEp15incontrolFieldEndpointtypeShift)
}

func (r *RegisterEp15incontrolType) SetEndpointtype(value RegisterEp15incontrolFieldEndpoint_typeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp15incontrolFieldEndpointtypeMask)|(uint32(value)<<RegisterEp15incontrolFieldEndpointtypeShift))
}

const (
	RegisterEp15incontrolFieldInterruptperdoublebuffShift = 28
	RegisterEp15incontrolFieldInterruptperdoublebuffMask  = 0x10000000
)

// GetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp15incontrolType) GetInterruptperdoublebuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp15incontrolFieldInterruptperdoublebuffMask) != 0
}

// SetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp15incontrolType) SetInterruptperdoublebuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp15incontrolFieldInterruptperdoublebuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp15incontrolFieldInterruptperdoublebuffMask)
	}
}

const (
	RegisterEp15incontrolFieldInterruptperbuffShift = 29
	RegisterEp15incontrolFieldInterruptperbuffMask  = 0x20000000
)

// GetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp15incontrolType) GetInterruptperbuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp15incontrolFieldInterruptperbuffMask) != 0
}

// SetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp15incontrolType) SetInterruptperbuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp15incontrolFieldInterruptperbuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp15incontrolFieldInterruptperbuffMask)
	}
}

const (
	RegisterEp15incontrolFieldDoublebufferedShift = 30
	RegisterEp15incontrolFieldDoublebufferedMask  = 0x40000000
)

// GetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp15incontrolType) GetDoublebuffered() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp15incontrolFieldDoublebufferedMask) != 0
}

// SetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp15incontrolType) SetDoublebuffered(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp15incontrolFieldDoublebufferedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp15incontrolFieldDoublebufferedMask)
	}
}

const (
	RegisterEp15incontrolFieldEnableShift = 31
	RegisterEp15incontrolFieldEnableMask  = 0x80000000
)

// GetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp15incontrolType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp15incontrolFieldEnableMask) != 0
}

// SetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp15incontrolType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp15incontrolFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp15incontrolFieldEnableMask)
	}
}

type RegisterEp15outcontrolType uint32

func (r *RegisterEp15outcontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp15outcontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp15outcontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp15outcontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp15outcontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp15outcontrolFieldBufferaddressShift = 0
	RegisterEp15outcontrolFieldBufferaddressMask  = 0xffff
)

// GetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp15outcontrolType) GetBufferaddress() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp15outcontrolFieldBufferaddressMask) >> RegisterEp15outcontrolFieldBufferaddressShift)
}

// SetBufferaddress 64 byte aligned buffer address for this EP (bits 0-5 are ignored). Relative to the start of the DPRAM.
func (r *RegisterEp15outcontrolType) SetBufferaddress(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp15outcontrolFieldBufferaddressMask)|(uint32(value)<<RegisterEp15outcontrolFieldBufferaddressShift))
}

const (
	RegisterEp15outcontrolFieldInterruptonnakShift = 16
	RegisterEp15outcontrolFieldInterruptonnakMask  = 0x10000
)

// GetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp15outcontrolType) GetInterruptonnak() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp15outcontrolFieldInterruptonnakMask) != 0
}

// SetInterruptonnak Trigger an interrupt if a NAK is sent. Intended for debug only.
func (r *RegisterEp15outcontrolType) SetInterruptonnak(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp15outcontrolFieldInterruptonnakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp15outcontrolFieldInterruptonnakMask)
	}
}

const (
	RegisterEp15outcontrolFieldInterruptonstallShift = 17
	RegisterEp15outcontrolFieldInterruptonstallMask  = 0x20000
)

// GetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp15outcontrolType) GetInterruptonstall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp15outcontrolFieldInterruptonstallMask) != 0
}

// SetInterruptonstall Trigger an interrupt if a STALL is sent. Intended for debug only.
func (r *RegisterEp15outcontrolType) SetInterruptonstall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp15outcontrolFieldInterruptonstallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp15outcontrolFieldInterruptonstallMask)
	}
}

type RegisterEp15outcontrolFieldEndpoint_typeEnumType uint8

const (
	RegisterEp15outcontrolFieldEndpointtypeEnumControl     RegisterEp15outcontrolFieldEndpoint_typeEnumType = 0x0
	RegisterEp15outcontrolFieldEndpointtypeEnumIsochronous RegisterEp15outcontrolFieldEndpoint_typeEnumType = 0x1
	RegisterEp15outcontrolFieldEndpointtypeEnumBulk        RegisterEp15outcontrolFieldEndpoint_typeEnumType = 0x2
	RegisterEp15outcontrolFieldEndpointtypeEnumInterrupt   RegisterEp15outcontrolFieldEndpoint_typeEnumType = 0x3

	RegisterEp15outcontrolFieldEndpointtypeShift = 26
	RegisterEp15outcontrolFieldEndpointtypeMask  = 0xc000000
)

func (r *RegisterEp15outcontrolType) GetEndpointtype() RegisterEp15outcontrolFieldEndpoint_typeEnumType {
	return RegisterEp15outcontrolFieldEndpoint_typeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp15outcontrolFieldEndpointtypeMask) >> RegisterEp15outcontrolFieldEndpointtypeShift)
}

func (r *RegisterEp15outcontrolType) SetEndpointtype(value RegisterEp15outcontrolFieldEndpoint_typeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp15outcontrolFieldEndpointtypeMask)|(uint32(value)<<RegisterEp15outcontrolFieldEndpointtypeShift))
}

const (
	RegisterEp15outcontrolFieldInterruptperdoublebuffShift = 28
	RegisterEp15outcontrolFieldInterruptperdoublebuffMask  = 0x10000000
)

// GetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp15outcontrolType) GetInterruptperdoublebuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp15outcontrolFieldInterruptperdoublebuffMask) != 0
}

// SetInterruptperdoublebuff Trigger an interrupt each time both buffers are done. Only valid in double buffered mode.
func (r *RegisterEp15outcontrolType) SetInterruptperdoublebuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp15outcontrolFieldInterruptperdoublebuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp15outcontrolFieldInterruptperdoublebuffMask)
	}
}

const (
	RegisterEp15outcontrolFieldInterruptperbuffShift = 29
	RegisterEp15outcontrolFieldInterruptperbuffMask  = 0x20000000
)

// GetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp15outcontrolType) GetInterruptperbuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp15outcontrolFieldInterruptperbuffMask) != 0
}

// SetInterruptperbuff Trigger an interrupt each time a buffer is done.
func (r *RegisterEp15outcontrolType) SetInterruptperbuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp15outcontrolFieldInterruptperbuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp15outcontrolFieldInterruptperbuffMask)
	}
}

const (
	RegisterEp15outcontrolFieldDoublebufferedShift = 30
	RegisterEp15outcontrolFieldDoublebufferedMask  = 0x40000000
)

// GetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp15outcontrolType) GetDoublebuffered() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp15outcontrolFieldDoublebufferedMask) != 0
}

// SetDoublebuffered This endpoint is double buffered.
func (r *RegisterEp15outcontrolType) SetDoublebuffered(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp15outcontrolFieldDoublebufferedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp15outcontrolFieldDoublebufferedMask)
	}
}

const (
	RegisterEp15outcontrolFieldEnableShift = 31
	RegisterEp15outcontrolFieldEnableMask  = 0x80000000
)

// GetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp15outcontrolType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp15outcontrolFieldEnableMask) != 0
}

// SetEnable Enable this endpoint. The device will not reply to any packets for this endpoint if this bit is not set.
func (r *RegisterEp15outcontrolType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp15outcontrolFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp15outcontrolFieldEnableMask)
	}
}

// RegisterEp0inbuffercontrolType Buffer control for both buffers of an endpoint. Fields ending in a _1 are for buffer 1. Fields ending in a _0 are for buffer 0. Buffer 1 controls are only valid if the endpoint is in double buffered mode.
type RegisterEp0inbuffercontrolType uint32

func (r *RegisterEp0inbuffercontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp0inbuffercontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp0inbuffercontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp0inbuffercontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp0inbuffercontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp0inbuffercontrolFieldLength0Shift = 0
	RegisterEp0inbuffercontrolFieldLength0Mask  = 0x3ff
)

// GetLength0 The length of the data in buffer 0.
func (r *RegisterEp0inbuffercontrolType) GetLength0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp0inbuffercontrolFieldLength0Mask) >> RegisterEp0inbuffercontrolFieldLength0Shift)
}

// SetLength0 The length of the data in buffer 0.
func (r *RegisterEp0inbuffercontrolType) SetLength0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp0inbuffercontrolFieldLength0Mask)|(uint32(value)<<RegisterEp0inbuffercontrolFieldLength0Shift))
}

const (
	RegisterEp0inbuffercontrolFieldAvailable0Shift = 10
	RegisterEp0inbuffercontrolFieldAvailable0Mask  = 0x400
)

// GetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp0inbuffercontrolType) GetAvailable0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp0inbuffercontrolFieldAvailable0Mask) != 0
}

// SetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp0inbuffercontrolType) SetAvailable0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp0inbuffercontrolFieldAvailable0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp0inbuffercontrolFieldAvailable0Mask)
	}
}

const (
	RegisterEp0inbuffercontrolFieldStallShift = 11
	RegisterEp0inbuffercontrolFieldStallMask  = 0x800
)

// GetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp0inbuffercontrolType) GetStall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp0inbuffercontrolFieldStallMask) != 0
}

// SetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp0inbuffercontrolType) SetStall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp0inbuffercontrolFieldStallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp0inbuffercontrolFieldStallMask)
	}
}

const (
	RegisterEp0inbuffercontrolFieldResetShift = 12
	RegisterEp0inbuffercontrolFieldResetMask  = 0x1000
)

// GetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp0inbuffercontrolType) GetReset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp0inbuffercontrolFieldResetMask) != 0
}

// SetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp0inbuffercontrolType) SetReset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp0inbuffercontrolFieldResetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp0inbuffercontrolFieldResetMask)
	}
}

const (
	RegisterEp0inbuffercontrolFieldPid0Shift = 13
	RegisterEp0inbuffercontrolFieldPid0Mask  = 0x2000
)

// GetPid0 The data pid of buffer 0.
func (r *RegisterEp0inbuffercontrolType) GetPid0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp0inbuffercontrolFieldPid0Mask) != 0
}

// SetPid0 The data pid of buffer 0.
func (r *RegisterEp0inbuffercontrolType) SetPid0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp0inbuffercontrolFieldPid0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp0inbuffercontrolFieldPid0Mask)
	}
}

const (
	RegisterEp0inbuffercontrolFieldLast0Shift = 14
	RegisterEp0inbuffercontrolFieldLast0Mask  = 0x4000
)

// GetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp0inbuffercontrolType) GetLast0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp0inbuffercontrolFieldLast0Mask) != 0
}

// SetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp0inbuffercontrolType) SetLast0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp0inbuffercontrolFieldLast0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp0inbuffercontrolFieldLast0Mask)
	}
}

const (
	RegisterEp0inbuffercontrolFieldFull0Shift = 15
	RegisterEp0inbuffercontrolFieldFull0Mask  = 0x8000
)

// GetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp0inbuffercontrolType) GetFull0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp0inbuffercontrolFieldFull0Mask) != 0
}

// SetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp0inbuffercontrolType) SetFull0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp0inbuffercontrolFieldFull0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp0inbuffercontrolFieldFull0Mask)
	}
}

const (
	RegisterEp0inbuffercontrolFieldLength1Shift = 16
	RegisterEp0inbuffercontrolFieldLength1Mask  = 0x3ff0000
)

// GetLength1 The length of the data in buffer 1.
func (r *RegisterEp0inbuffercontrolType) GetLength1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp0inbuffercontrolFieldLength1Mask) >> RegisterEp0inbuffercontrolFieldLength1Shift)
}

// SetLength1 The length of the data in buffer 1.
func (r *RegisterEp0inbuffercontrolType) SetLength1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp0inbuffercontrolFieldLength1Mask)|(uint32(value)<<RegisterEp0inbuffercontrolFieldLength1Shift))
}

const (
	RegisterEp0inbuffercontrolFieldAvailable1Shift = 26
	RegisterEp0inbuffercontrolFieldAvailable1Mask  = 0x4000000
)

// GetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp0inbuffercontrolType) GetAvailable1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp0inbuffercontrolFieldAvailable1Mask) != 0
}

// SetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp0inbuffercontrolType) SetAvailable1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp0inbuffercontrolFieldAvailable1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp0inbuffercontrolFieldAvailable1Mask)
	}
}

type RegisterEp0inbuffercontrolFieldDouble_buffer_iso_offsetEnumType uint8

const (
	RegisterEp0inbuffercontrolFieldDoublebufferisooffsetEnum128  RegisterEp0inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x0
	RegisterEp0inbuffercontrolFieldDoublebufferisooffsetEnum256  RegisterEp0inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x1
	RegisterEp0inbuffercontrolFieldDoublebufferisooffsetEnum512  RegisterEp0inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x2
	RegisterEp0inbuffercontrolFieldDoublebufferisooffsetEnum1024 RegisterEp0inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x3

	RegisterEp0inbuffercontrolFieldDoublebufferisooffsetShift = 27
	RegisterEp0inbuffercontrolFieldDoublebufferisooffsetMask  = 0x18000000
)

// GetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp0inbuffercontrolType) GetDoublebufferisooffset() RegisterEp0inbuffercontrolFieldDouble_buffer_iso_offsetEnumType {
	return RegisterEp0inbuffercontrolFieldDouble_buffer_iso_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp0inbuffercontrolFieldDoublebufferisooffsetMask) >> RegisterEp0inbuffercontrolFieldDoublebufferisooffsetShift)
}

// SetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp0inbuffercontrolType) SetDoublebufferisooffset(value RegisterEp0inbuffercontrolFieldDouble_buffer_iso_offsetEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp0inbuffercontrolFieldDoublebufferisooffsetMask)|(uint32(value)<<RegisterEp0inbuffercontrolFieldDoublebufferisooffsetShift))
}

const (
	RegisterEp0inbuffercontrolFieldPid1Shift = 29
	RegisterEp0inbuffercontrolFieldPid1Mask  = 0x20000000
)

// GetPid1 The data pid of buffer 1.
func (r *RegisterEp0inbuffercontrolType) GetPid1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp0inbuffercontrolFieldPid1Mask) != 0
}

// SetPid1 The data pid of buffer 1.
func (r *RegisterEp0inbuffercontrolType) SetPid1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp0inbuffercontrolFieldPid1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp0inbuffercontrolFieldPid1Mask)
	}
}

const (
	RegisterEp0inbuffercontrolFieldLast1Shift = 30
	RegisterEp0inbuffercontrolFieldLast1Mask  = 0x40000000
)

// GetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp0inbuffercontrolType) GetLast1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp0inbuffercontrolFieldLast1Mask) != 0
}

// SetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp0inbuffercontrolType) SetLast1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp0inbuffercontrolFieldLast1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp0inbuffercontrolFieldLast1Mask)
	}
}

const (
	RegisterEp0inbuffercontrolFieldFull1Shift = 31
	RegisterEp0inbuffercontrolFieldFull1Mask  = 0x80000000
)

// GetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp0inbuffercontrolType) GetFull1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp0inbuffercontrolFieldFull1Mask) != 0
}

// SetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp0inbuffercontrolType) SetFull1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp0inbuffercontrolFieldFull1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp0inbuffercontrolFieldFull1Mask)
	}
}

// RegisterEp0outbuffercontrolType Buffer control for both buffers of an endpoint. Fields ending in a _1 are for buffer 1. Fields ending in a _0 are for buffer 0. Buffer 1 controls are only valid if the endpoint is in double buffered mode.
type RegisterEp0outbuffercontrolType uint32

func (r *RegisterEp0outbuffercontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp0outbuffercontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp0outbuffercontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp0outbuffercontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp0outbuffercontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp0outbuffercontrolFieldLength0Shift = 0
	RegisterEp0outbuffercontrolFieldLength0Mask  = 0x3ff
)

// GetLength0 The length of the data in buffer 0.
func (r *RegisterEp0outbuffercontrolType) GetLength0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp0outbuffercontrolFieldLength0Mask) >> RegisterEp0outbuffercontrolFieldLength0Shift)
}

// SetLength0 The length of the data in buffer 0.
func (r *RegisterEp0outbuffercontrolType) SetLength0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp0outbuffercontrolFieldLength0Mask)|(uint32(value)<<RegisterEp0outbuffercontrolFieldLength0Shift))
}

const (
	RegisterEp0outbuffercontrolFieldAvailable0Shift = 10
	RegisterEp0outbuffercontrolFieldAvailable0Mask  = 0x400
)

// GetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp0outbuffercontrolType) GetAvailable0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp0outbuffercontrolFieldAvailable0Mask) != 0
}

// SetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp0outbuffercontrolType) SetAvailable0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp0outbuffercontrolFieldAvailable0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp0outbuffercontrolFieldAvailable0Mask)
	}
}

const (
	RegisterEp0outbuffercontrolFieldStallShift = 11
	RegisterEp0outbuffercontrolFieldStallMask  = 0x800
)

// GetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp0outbuffercontrolType) GetStall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp0outbuffercontrolFieldStallMask) != 0
}

// SetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp0outbuffercontrolType) SetStall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp0outbuffercontrolFieldStallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp0outbuffercontrolFieldStallMask)
	}
}

const (
	RegisterEp0outbuffercontrolFieldResetShift = 12
	RegisterEp0outbuffercontrolFieldResetMask  = 0x1000
)

// GetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp0outbuffercontrolType) GetReset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp0outbuffercontrolFieldResetMask) != 0
}

// SetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp0outbuffercontrolType) SetReset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp0outbuffercontrolFieldResetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp0outbuffercontrolFieldResetMask)
	}
}

const (
	RegisterEp0outbuffercontrolFieldPid0Shift = 13
	RegisterEp0outbuffercontrolFieldPid0Mask  = 0x2000
)

// GetPid0 The data pid of buffer 0.
func (r *RegisterEp0outbuffercontrolType) GetPid0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp0outbuffercontrolFieldPid0Mask) != 0
}

// SetPid0 The data pid of buffer 0.
func (r *RegisterEp0outbuffercontrolType) SetPid0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp0outbuffercontrolFieldPid0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp0outbuffercontrolFieldPid0Mask)
	}
}

const (
	RegisterEp0outbuffercontrolFieldLast0Shift = 14
	RegisterEp0outbuffercontrolFieldLast0Mask  = 0x4000
)

// GetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp0outbuffercontrolType) GetLast0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp0outbuffercontrolFieldLast0Mask) != 0
}

// SetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp0outbuffercontrolType) SetLast0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp0outbuffercontrolFieldLast0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp0outbuffercontrolFieldLast0Mask)
	}
}

const (
	RegisterEp0outbuffercontrolFieldFull0Shift = 15
	RegisterEp0outbuffercontrolFieldFull0Mask  = 0x8000
)

// GetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp0outbuffercontrolType) GetFull0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp0outbuffercontrolFieldFull0Mask) != 0
}

// SetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp0outbuffercontrolType) SetFull0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp0outbuffercontrolFieldFull0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp0outbuffercontrolFieldFull0Mask)
	}
}

const (
	RegisterEp0outbuffercontrolFieldLength1Shift = 16
	RegisterEp0outbuffercontrolFieldLength1Mask  = 0x3ff0000
)

// GetLength1 The length of the data in buffer 1.
func (r *RegisterEp0outbuffercontrolType) GetLength1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp0outbuffercontrolFieldLength1Mask) >> RegisterEp0outbuffercontrolFieldLength1Shift)
}

// SetLength1 The length of the data in buffer 1.
func (r *RegisterEp0outbuffercontrolType) SetLength1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp0outbuffercontrolFieldLength1Mask)|(uint32(value)<<RegisterEp0outbuffercontrolFieldLength1Shift))
}

const (
	RegisterEp0outbuffercontrolFieldAvailable1Shift = 26
	RegisterEp0outbuffercontrolFieldAvailable1Mask  = 0x4000000
)

// GetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp0outbuffercontrolType) GetAvailable1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp0outbuffercontrolFieldAvailable1Mask) != 0
}

// SetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp0outbuffercontrolType) SetAvailable1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp0outbuffercontrolFieldAvailable1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp0outbuffercontrolFieldAvailable1Mask)
	}
}

type RegisterEp0outbuffercontrolFieldDouble_buffer_iso_offsetEnumType uint8

const (
	RegisterEp0outbuffercontrolFieldDoublebufferisooffsetEnum128  RegisterEp0outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x0
	RegisterEp0outbuffercontrolFieldDoublebufferisooffsetEnum256  RegisterEp0outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x1
	RegisterEp0outbuffercontrolFieldDoublebufferisooffsetEnum512  RegisterEp0outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x2
	RegisterEp0outbuffercontrolFieldDoublebufferisooffsetEnum1024 RegisterEp0outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x3

	RegisterEp0outbuffercontrolFieldDoublebufferisooffsetShift = 27
	RegisterEp0outbuffercontrolFieldDoublebufferisooffsetMask  = 0x18000000
)

// GetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp0outbuffercontrolType) GetDoublebufferisooffset() RegisterEp0outbuffercontrolFieldDouble_buffer_iso_offsetEnumType {
	return RegisterEp0outbuffercontrolFieldDouble_buffer_iso_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp0outbuffercontrolFieldDoublebufferisooffsetMask) >> RegisterEp0outbuffercontrolFieldDoublebufferisooffsetShift)
}

// SetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp0outbuffercontrolType) SetDoublebufferisooffset(value RegisterEp0outbuffercontrolFieldDouble_buffer_iso_offsetEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp0outbuffercontrolFieldDoublebufferisooffsetMask)|(uint32(value)<<RegisterEp0outbuffercontrolFieldDoublebufferisooffsetShift))
}

const (
	RegisterEp0outbuffercontrolFieldPid1Shift = 29
	RegisterEp0outbuffercontrolFieldPid1Mask  = 0x20000000
)

// GetPid1 The data pid of buffer 1.
func (r *RegisterEp0outbuffercontrolType) GetPid1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp0outbuffercontrolFieldPid1Mask) != 0
}

// SetPid1 The data pid of buffer 1.
func (r *RegisterEp0outbuffercontrolType) SetPid1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp0outbuffercontrolFieldPid1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp0outbuffercontrolFieldPid1Mask)
	}
}

const (
	RegisterEp0outbuffercontrolFieldLast1Shift = 30
	RegisterEp0outbuffercontrolFieldLast1Mask  = 0x40000000
)

// GetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp0outbuffercontrolType) GetLast1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp0outbuffercontrolFieldLast1Mask) != 0
}

// SetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp0outbuffercontrolType) SetLast1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp0outbuffercontrolFieldLast1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp0outbuffercontrolFieldLast1Mask)
	}
}

const (
	RegisterEp0outbuffercontrolFieldFull1Shift = 31
	RegisterEp0outbuffercontrolFieldFull1Mask  = 0x80000000
)

// GetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp0outbuffercontrolType) GetFull1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp0outbuffercontrolFieldFull1Mask) != 0
}

// SetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp0outbuffercontrolType) SetFull1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp0outbuffercontrolFieldFull1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp0outbuffercontrolFieldFull1Mask)
	}
}

// RegisterEp1inbuffercontrolType Buffer control for both buffers of an endpoint. Fields ending in a _1 are for buffer 1. Fields ending in a _0 are for buffer 0. Buffer 1 controls are only valid if the endpoint is in double buffered mode.
type RegisterEp1inbuffercontrolType uint32

func (r *RegisterEp1inbuffercontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp1inbuffercontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp1inbuffercontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp1inbuffercontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp1inbuffercontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp1inbuffercontrolFieldLength0Shift = 0
	RegisterEp1inbuffercontrolFieldLength0Mask  = 0x3ff
)

// GetLength0 The length of the data in buffer 0.
func (r *RegisterEp1inbuffercontrolType) GetLength0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp1inbuffercontrolFieldLength0Mask) >> RegisterEp1inbuffercontrolFieldLength0Shift)
}

// SetLength0 The length of the data in buffer 0.
func (r *RegisterEp1inbuffercontrolType) SetLength0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp1inbuffercontrolFieldLength0Mask)|(uint32(value)<<RegisterEp1inbuffercontrolFieldLength0Shift))
}

const (
	RegisterEp1inbuffercontrolFieldAvailable0Shift = 10
	RegisterEp1inbuffercontrolFieldAvailable0Mask  = 0x400
)

// GetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp1inbuffercontrolType) GetAvailable0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp1inbuffercontrolFieldAvailable0Mask) != 0
}

// SetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp1inbuffercontrolType) SetAvailable0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp1inbuffercontrolFieldAvailable0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp1inbuffercontrolFieldAvailable0Mask)
	}
}

const (
	RegisterEp1inbuffercontrolFieldStallShift = 11
	RegisterEp1inbuffercontrolFieldStallMask  = 0x800
)

// GetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp1inbuffercontrolType) GetStall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp1inbuffercontrolFieldStallMask) != 0
}

// SetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp1inbuffercontrolType) SetStall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp1inbuffercontrolFieldStallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp1inbuffercontrolFieldStallMask)
	}
}

const (
	RegisterEp1inbuffercontrolFieldResetShift = 12
	RegisterEp1inbuffercontrolFieldResetMask  = 0x1000
)

// GetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp1inbuffercontrolType) GetReset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp1inbuffercontrolFieldResetMask) != 0
}

// SetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp1inbuffercontrolType) SetReset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp1inbuffercontrolFieldResetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp1inbuffercontrolFieldResetMask)
	}
}

const (
	RegisterEp1inbuffercontrolFieldPid0Shift = 13
	RegisterEp1inbuffercontrolFieldPid0Mask  = 0x2000
)

// GetPid0 The data pid of buffer 0.
func (r *RegisterEp1inbuffercontrolType) GetPid0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp1inbuffercontrolFieldPid0Mask) != 0
}

// SetPid0 The data pid of buffer 0.
func (r *RegisterEp1inbuffercontrolType) SetPid0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp1inbuffercontrolFieldPid0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp1inbuffercontrolFieldPid0Mask)
	}
}

const (
	RegisterEp1inbuffercontrolFieldLast0Shift = 14
	RegisterEp1inbuffercontrolFieldLast0Mask  = 0x4000
)

// GetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp1inbuffercontrolType) GetLast0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp1inbuffercontrolFieldLast0Mask) != 0
}

// SetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp1inbuffercontrolType) SetLast0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp1inbuffercontrolFieldLast0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp1inbuffercontrolFieldLast0Mask)
	}
}

const (
	RegisterEp1inbuffercontrolFieldFull0Shift = 15
	RegisterEp1inbuffercontrolFieldFull0Mask  = 0x8000
)

// GetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp1inbuffercontrolType) GetFull0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp1inbuffercontrolFieldFull0Mask) != 0
}

// SetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp1inbuffercontrolType) SetFull0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp1inbuffercontrolFieldFull0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp1inbuffercontrolFieldFull0Mask)
	}
}

const (
	RegisterEp1inbuffercontrolFieldLength1Shift = 16
	RegisterEp1inbuffercontrolFieldLength1Mask  = 0x3ff0000
)

// GetLength1 The length of the data in buffer 1.
func (r *RegisterEp1inbuffercontrolType) GetLength1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp1inbuffercontrolFieldLength1Mask) >> RegisterEp1inbuffercontrolFieldLength1Shift)
}

// SetLength1 The length of the data in buffer 1.
func (r *RegisterEp1inbuffercontrolType) SetLength1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp1inbuffercontrolFieldLength1Mask)|(uint32(value)<<RegisterEp1inbuffercontrolFieldLength1Shift))
}

const (
	RegisterEp1inbuffercontrolFieldAvailable1Shift = 26
	RegisterEp1inbuffercontrolFieldAvailable1Mask  = 0x4000000
)

// GetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp1inbuffercontrolType) GetAvailable1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp1inbuffercontrolFieldAvailable1Mask) != 0
}

// SetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp1inbuffercontrolType) SetAvailable1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp1inbuffercontrolFieldAvailable1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp1inbuffercontrolFieldAvailable1Mask)
	}
}

type RegisterEp1inbuffercontrolFieldDouble_buffer_iso_offsetEnumType uint8

const (
	RegisterEp1inbuffercontrolFieldDoublebufferisooffsetEnum128  RegisterEp1inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x0
	RegisterEp1inbuffercontrolFieldDoublebufferisooffsetEnum256  RegisterEp1inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x1
	RegisterEp1inbuffercontrolFieldDoublebufferisooffsetEnum512  RegisterEp1inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x2
	RegisterEp1inbuffercontrolFieldDoublebufferisooffsetEnum1024 RegisterEp1inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x3

	RegisterEp1inbuffercontrolFieldDoublebufferisooffsetShift = 27
	RegisterEp1inbuffercontrolFieldDoublebufferisooffsetMask  = 0x18000000
)

// GetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp1inbuffercontrolType) GetDoublebufferisooffset() RegisterEp1inbuffercontrolFieldDouble_buffer_iso_offsetEnumType {
	return RegisterEp1inbuffercontrolFieldDouble_buffer_iso_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp1inbuffercontrolFieldDoublebufferisooffsetMask) >> RegisterEp1inbuffercontrolFieldDoublebufferisooffsetShift)
}

// SetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp1inbuffercontrolType) SetDoublebufferisooffset(value RegisterEp1inbuffercontrolFieldDouble_buffer_iso_offsetEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp1inbuffercontrolFieldDoublebufferisooffsetMask)|(uint32(value)<<RegisterEp1inbuffercontrolFieldDoublebufferisooffsetShift))
}

const (
	RegisterEp1inbuffercontrolFieldPid1Shift = 29
	RegisterEp1inbuffercontrolFieldPid1Mask  = 0x20000000
)

// GetPid1 The data pid of buffer 1.
func (r *RegisterEp1inbuffercontrolType) GetPid1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp1inbuffercontrolFieldPid1Mask) != 0
}

// SetPid1 The data pid of buffer 1.
func (r *RegisterEp1inbuffercontrolType) SetPid1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp1inbuffercontrolFieldPid1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp1inbuffercontrolFieldPid1Mask)
	}
}

const (
	RegisterEp1inbuffercontrolFieldLast1Shift = 30
	RegisterEp1inbuffercontrolFieldLast1Mask  = 0x40000000
)

// GetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp1inbuffercontrolType) GetLast1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp1inbuffercontrolFieldLast1Mask) != 0
}

// SetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp1inbuffercontrolType) SetLast1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp1inbuffercontrolFieldLast1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp1inbuffercontrolFieldLast1Mask)
	}
}

const (
	RegisterEp1inbuffercontrolFieldFull1Shift = 31
	RegisterEp1inbuffercontrolFieldFull1Mask  = 0x80000000
)

// GetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp1inbuffercontrolType) GetFull1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp1inbuffercontrolFieldFull1Mask) != 0
}

// SetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp1inbuffercontrolType) SetFull1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp1inbuffercontrolFieldFull1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp1inbuffercontrolFieldFull1Mask)
	}
}

// RegisterEp1outbuffercontrolType Buffer control for both buffers of an endpoint. Fields ending in a _1 are for buffer 1. Fields ending in a _0 are for buffer 0. Buffer 1 controls are only valid if the endpoint is in double buffered mode.
type RegisterEp1outbuffercontrolType uint32

func (r *RegisterEp1outbuffercontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp1outbuffercontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp1outbuffercontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp1outbuffercontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp1outbuffercontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp1outbuffercontrolFieldLength0Shift = 0
	RegisterEp1outbuffercontrolFieldLength0Mask  = 0x3ff
)

// GetLength0 The length of the data in buffer 0.
func (r *RegisterEp1outbuffercontrolType) GetLength0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp1outbuffercontrolFieldLength0Mask) >> RegisterEp1outbuffercontrolFieldLength0Shift)
}

// SetLength0 The length of the data in buffer 0.
func (r *RegisterEp1outbuffercontrolType) SetLength0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp1outbuffercontrolFieldLength0Mask)|(uint32(value)<<RegisterEp1outbuffercontrolFieldLength0Shift))
}

const (
	RegisterEp1outbuffercontrolFieldAvailable0Shift = 10
	RegisterEp1outbuffercontrolFieldAvailable0Mask  = 0x400
)

// GetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp1outbuffercontrolType) GetAvailable0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp1outbuffercontrolFieldAvailable0Mask) != 0
}

// SetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp1outbuffercontrolType) SetAvailable0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp1outbuffercontrolFieldAvailable0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp1outbuffercontrolFieldAvailable0Mask)
	}
}

const (
	RegisterEp1outbuffercontrolFieldStallShift = 11
	RegisterEp1outbuffercontrolFieldStallMask  = 0x800
)

// GetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp1outbuffercontrolType) GetStall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp1outbuffercontrolFieldStallMask) != 0
}

// SetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp1outbuffercontrolType) SetStall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp1outbuffercontrolFieldStallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp1outbuffercontrolFieldStallMask)
	}
}

const (
	RegisterEp1outbuffercontrolFieldResetShift = 12
	RegisterEp1outbuffercontrolFieldResetMask  = 0x1000
)

// GetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp1outbuffercontrolType) GetReset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp1outbuffercontrolFieldResetMask) != 0
}

// SetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp1outbuffercontrolType) SetReset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp1outbuffercontrolFieldResetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp1outbuffercontrolFieldResetMask)
	}
}

const (
	RegisterEp1outbuffercontrolFieldPid0Shift = 13
	RegisterEp1outbuffercontrolFieldPid0Mask  = 0x2000
)

// GetPid0 The data pid of buffer 0.
func (r *RegisterEp1outbuffercontrolType) GetPid0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp1outbuffercontrolFieldPid0Mask) != 0
}

// SetPid0 The data pid of buffer 0.
func (r *RegisterEp1outbuffercontrolType) SetPid0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp1outbuffercontrolFieldPid0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp1outbuffercontrolFieldPid0Mask)
	}
}

const (
	RegisterEp1outbuffercontrolFieldLast0Shift = 14
	RegisterEp1outbuffercontrolFieldLast0Mask  = 0x4000
)

// GetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp1outbuffercontrolType) GetLast0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp1outbuffercontrolFieldLast0Mask) != 0
}

// SetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp1outbuffercontrolType) SetLast0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp1outbuffercontrolFieldLast0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp1outbuffercontrolFieldLast0Mask)
	}
}

const (
	RegisterEp1outbuffercontrolFieldFull0Shift = 15
	RegisterEp1outbuffercontrolFieldFull0Mask  = 0x8000
)

// GetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp1outbuffercontrolType) GetFull0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp1outbuffercontrolFieldFull0Mask) != 0
}

// SetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp1outbuffercontrolType) SetFull0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp1outbuffercontrolFieldFull0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp1outbuffercontrolFieldFull0Mask)
	}
}

const (
	RegisterEp1outbuffercontrolFieldLength1Shift = 16
	RegisterEp1outbuffercontrolFieldLength1Mask  = 0x3ff0000
)

// GetLength1 The length of the data in buffer 1.
func (r *RegisterEp1outbuffercontrolType) GetLength1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp1outbuffercontrolFieldLength1Mask) >> RegisterEp1outbuffercontrolFieldLength1Shift)
}

// SetLength1 The length of the data in buffer 1.
func (r *RegisterEp1outbuffercontrolType) SetLength1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp1outbuffercontrolFieldLength1Mask)|(uint32(value)<<RegisterEp1outbuffercontrolFieldLength1Shift))
}

const (
	RegisterEp1outbuffercontrolFieldAvailable1Shift = 26
	RegisterEp1outbuffercontrolFieldAvailable1Mask  = 0x4000000
)

// GetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp1outbuffercontrolType) GetAvailable1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp1outbuffercontrolFieldAvailable1Mask) != 0
}

// SetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp1outbuffercontrolType) SetAvailable1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp1outbuffercontrolFieldAvailable1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp1outbuffercontrolFieldAvailable1Mask)
	}
}

type RegisterEp1outbuffercontrolFieldDouble_buffer_iso_offsetEnumType uint8

const (
	RegisterEp1outbuffercontrolFieldDoublebufferisooffsetEnum128  RegisterEp1outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x0
	RegisterEp1outbuffercontrolFieldDoublebufferisooffsetEnum256  RegisterEp1outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x1
	RegisterEp1outbuffercontrolFieldDoublebufferisooffsetEnum512  RegisterEp1outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x2
	RegisterEp1outbuffercontrolFieldDoublebufferisooffsetEnum1024 RegisterEp1outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x3

	RegisterEp1outbuffercontrolFieldDoublebufferisooffsetShift = 27
	RegisterEp1outbuffercontrolFieldDoublebufferisooffsetMask  = 0x18000000
)

// GetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp1outbuffercontrolType) GetDoublebufferisooffset() RegisterEp1outbuffercontrolFieldDouble_buffer_iso_offsetEnumType {
	return RegisterEp1outbuffercontrolFieldDouble_buffer_iso_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp1outbuffercontrolFieldDoublebufferisooffsetMask) >> RegisterEp1outbuffercontrolFieldDoublebufferisooffsetShift)
}

// SetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp1outbuffercontrolType) SetDoublebufferisooffset(value RegisterEp1outbuffercontrolFieldDouble_buffer_iso_offsetEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp1outbuffercontrolFieldDoublebufferisooffsetMask)|(uint32(value)<<RegisterEp1outbuffercontrolFieldDoublebufferisooffsetShift))
}

const (
	RegisterEp1outbuffercontrolFieldPid1Shift = 29
	RegisterEp1outbuffercontrolFieldPid1Mask  = 0x20000000
)

// GetPid1 The data pid of buffer 1.
func (r *RegisterEp1outbuffercontrolType) GetPid1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp1outbuffercontrolFieldPid1Mask) != 0
}

// SetPid1 The data pid of buffer 1.
func (r *RegisterEp1outbuffercontrolType) SetPid1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp1outbuffercontrolFieldPid1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp1outbuffercontrolFieldPid1Mask)
	}
}

const (
	RegisterEp1outbuffercontrolFieldLast1Shift = 30
	RegisterEp1outbuffercontrolFieldLast1Mask  = 0x40000000
)

// GetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp1outbuffercontrolType) GetLast1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp1outbuffercontrolFieldLast1Mask) != 0
}

// SetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp1outbuffercontrolType) SetLast1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp1outbuffercontrolFieldLast1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp1outbuffercontrolFieldLast1Mask)
	}
}

const (
	RegisterEp1outbuffercontrolFieldFull1Shift = 31
	RegisterEp1outbuffercontrolFieldFull1Mask  = 0x80000000
)

// GetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp1outbuffercontrolType) GetFull1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp1outbuffercontrolFieldFull1Mask) != 0
}

// SetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp1outbuffercontrolType) SetFull1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp1outbuffercontrolFieldFull1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp1outbuffercontrolFieldFull1Mask)
	}
}

// RegisterEp2inbuffercontrolType Buffer control for both buffers of an endpoint. Fields ending in a _1 are for buffer 1. Fields ending in a _0 are for buffer 0. Buffer 1 controls are only valid if the endpoint is in double buffered mode.
type RegisterEp2inbuffercontrolType uint32

func (r *RegisterEp2inbuffercontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp2inbuffercontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp2inbuffercontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp2inbuffercontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp2inbuffercontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp2inbuffercontrolFieldLength0Shift = 0
	RegisterEp2inbuffercontrolFieldLength0Mask  = 0x3ff
)

// GetLength0 The length of the data in buffer 0.
func (r *RegisterEp2inbuffercontrolType) GetLength0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp2inbuffercontrolFieldLength0Mask) >> RegisterEp2inbuffercontrolFieldLength0Shift)
}

// SetLength0 The length of the data in buffer 0.
func (r *RegisterEp2inbuffercontrolType) SetLength0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp2inbuffercontrolFieldLength0Mask)|(uint32(value)<<RegisterEp2inbuffercontrolFieldLength0Shift))
}

const (
	RegisterEp2inbuffercontrolFieldAvailable0Shift = 10
	RegisterEp2inbuffercontrolFieldAvailable0Mask  = 0x400
)

// GetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp2inbuffercontrolType) GetAvailable0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp2inbuffercontrolFieldAvailable0Mask) != 0
}

// SetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp2inbuffercontrolType) SetAvailable0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp2inbuffercontrolFieldAvailable0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp2inbuffercontrolFieldAvailable0Mask)
	}
}

const (
	RegisterEp2inbuffercontrolFieldStallShift = 11
	RegisterEp2inbuffercontrolFieldStallMask  = 0x800
)

// GetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp2inbuffercontrolType) GetStall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp2inbuffercontrolFieldStallMask) != 0
}

// SetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp2inbuffercontrolType) SetStall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp2inbuffercontrolFieldStallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp2inbuffercontrolFieldStallMask)
	}
}

const (
	RegisterEp2inbuffercontrolFieldResetShift = 12
	RegisterEp2inbuffercontrolFieldResetMask  = 0x1000
)

// GetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp2inbuffercontrolType) GetReset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp2inbuffercontrolFieldResetMask) != 0
}

// SetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp2inbuffercontrolType) SetReset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp2inbuffercontrolFieldResetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp2inbuffercontrolFieldResetMask)
	}
}

const (
	RegisterEp2inbuffercontrolFieldPid0Shift = 13
	RegisterEp2inbuffercontrolFieldPid0Mask  = 0x2000
)

// GetPid0 The data pid of buffer 0.
func (r *RegisterEp2inbuffercontrolType) GetPid0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp2inbuffercontrolFieldPid0Mask) != 0
}

// SetPid0 The data pid of buffer 0.
func (r *RegisterEp2inbuffercontrolType) SetPid0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp2inbuffercontrolFieldPid0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp2inbuffercontrolFieldPid0Mask)
	}
}

const (
	RegisterEp2inbuffercontrolFieldLast0Shift = 14
	RegisterEp2inbuffercontrolFieldLast0Mask  = 0x4000
)

// GetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp2inbuffercontrolType) GetLast0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp2inbuffercontrolFieldLast0Mask) != 0
}

// SetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp2inbuffercontrolType) SetLast0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp2inbuffercontrolFieldLast0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp2inbuffercontrolFieldLast0Mask)
	}
}

const (
	RegisterEp2inbuffercontrolFieldFull0Shift = 15
	RegisterEp2inbuffercontrolFieldFull0Mask  = 0x8000
)

// GetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp2inbuffercontrolType) GetFull0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp2inbuffercontrolFieldFull0Mask) != 0
}

// SetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp2inbuffercontrolType) SetFull0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp2inbuffercontrolFieldFull0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp2inbuffercontrolFieldFull0Mask)
	}
}

const (
	RegisterEp2inbuffercontrolFieldLength1Shift = 16
	RegisterEp2inbuffercontrolFieldLength1Mask  = 0x3ff0000
)

// GetLength1 The length of the data in buffer 1.
func (r *RegisterEp2inbuffercontrolType) GetLength1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp2inbuffercontrolFieldLength1Mask) >> RegisterEp2inbuffercontrolFieldLength1Shift)
}

// SetLength1 The length of the data in buffer 1.
func (r *RegisterEp2inbuffercontrolType) SetLength1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp2inbuffercontrolFieldLength1Mask)|(uint32(value)<<RegisterEp2inbuffercontrolFieldLength1Shift))
}

const (
	RegisterEp2inbuffercontrolFieldAvailable1Shift = 26
	RegisterEp2inbuffercontrolFieldAvailable1Mask  = 0x4000000
)

// GetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp2inbuffercontrolType) GetAvailable1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp2inbuffercontrolFieldAvailable1Mask) != 0
}

// SetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp2inbuffercontrolType) SetAvailable1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp2inbuffercontrolFieldAvailable1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp2inbuffercontrolFieldAvailable1Mask)
	}
}

type RegisterEp2inbuffercontrolFieldDouble_buffer_iso_offsetEnumType uint8

const (
	RegisterEp2inbuffercontrolFieldDoublebufferisooffsetEnum128  RegisterEp2inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x0
	RegisterEp2inbuffercontrolFieldDoublebufferisooffsetEnum256  RegisterEp2inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x1
	RegisterEp2inbuffercontrolFieldDoublebufferisooffsetEnum512  RegisterEp2inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x2
	RegisterEp2inbuffercontrolFieldDoublebufferisooffsetEnum1024 RegisterEp2inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x3

	RegisterEp2inbuffercontrolFieldDoublebufferisooffsetShift = 27
	RegisterEp2inbuffercontrolFieldDoublebufferisooffsetMask  = 0x18000000
)

// GetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp2inbuffercontrolType) GetDoublebufferisooffset() RegisterEp2inbuffercontrolFieldDouble_buffer_iso_offsetEnumType {
	return RegisterEp2inbuffercontrolFieldDouble_buffer_iso_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp2inbuffercontrolFieldDoublebufferisooffsetMask) >> RegisterEp2inbuffercontrolFieldDoublebufferisooffsetShift)
}

// SetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp2inbuffercontrolType) SetDoublebufferisooffset(value RegisterEp2inbuffercontrolFieldDouble_buffer_iso_offsetEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp2inbuffercontrolFieldDoublebufferisooffsetMask)|(uint32(value)<<RegisterEp2inbuffercontrolFieldDoublebufferisooffsetShift))
}

const (
	RegisterEp2inbuffercontrolFieldPid1Shift = 29
	RegisterEp2inbuffercontrolFieldPid1Mask  = 0x20000000
)

// GetPid1 The data pid of buffer 1.
func (r *RegisterEp2inbuffercontrolType) GetPid1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp2inbuffercontrolFieldPid1Mask) != 0
}

// SetPid1 The data pid of buffer 1.
func (r *RegisterEp2inbuffercontrolType) SetPid1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp2inbuffercontrolFieldPid1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp2inbuffercontrolFieldPid1Mask)
	}
}

const (
	RegisterEp2inbuffercontrolFieldLast1Shift = 30
	RegisterEp2inbuffercontrolFieldLast1Mask  = 0x40000000
)

// GetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp2inbuffercontrolType) GetLast1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp2inbuffercontrolFieldLast1Mask) != 0
}

// SetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp2inbuffercontrolType) SetLast1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp2inbuffercontrolFieldLast1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp2inbuffercontrolFieldLast1Mask)
	}
}

const (
	RegisterEp2inbuffercontrolFieldFull1Shift = 31
	RegisterEp2inbuffercontrolFieldFull1Mask  = 0x80000000
)

// GetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp2inbuffercontrolType) GetFull1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp2inbuffercontrolFieldFull1Mask) != 0
}

// SetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp2inbuffercontrolType) SetFull1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp2inbuffercontrolFieldFull1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp2inbuffercontrolFieldFull1Mask)
	}
}

// RegisterEp2outbuffercontrolType Buffer control for both buffers of an endpoint. Fields ending in a _1 are for buffer 1. Fields ending in a _0 are for buffer 0. Buffer 1 controls are only valid if the endpoint is in double buffered mode.
type RegisterEp2outbuffercontrolType uint32

func (r *RegisterEp2outbuffercontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp2outbuffercontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp2outbuffercontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp2outbuffercontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp2outbuffercontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp2outbuffercontrolFieldLength0Shift = 0
	RegisterEp2outbuffercontrolFieldLength0Mask  = 0x3ff
)

// GetLength0 The length of the data in buffer 0.
func (r *RegisterEp2outbuffercontrolType) GetLength0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp2outbuffercontrolFieldLength0Mask) >> RegisterEp2outbuffercontrolFieldLength0Shift)
}

// SetLength0 The length of the data in buffer 0.
func (r *RegisterEp2outbuffercontrolType) SetLength0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp2outbuffercontrolFieldLength0Mask)|(uint32(value)<<RegisterEp2outbuffercontrolFieldLength0Shift))
}

const (
	RegisterEp2outbuffercontrolFieldAvailable0Shift = 10
	RegisterEp2outbuffercontrolFieldAvailable0Mask  = 0x400
)

// GetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp2outbuffercontrolType) GetAvailable0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp2outbuffercontrolFieldAvailable0Mask) != 0
}

// SetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp2outbuffercontrolType) SetAvailable0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp2outbuffercontrolFieldAvailable0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp2outbuffercontrolFieldAvailable0Mask)
	}
}

const (
	RegisterEp2outbuffercontrolFieldStallShift = 11
	RegisterEp2outbuffercontrolFieldStallMask  = 0x800
)

// GetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp2outbuffercontrolType) GetStall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp2outbuffercontrolFieldStallMask) != 0
}

// SetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp2outbuffercontrolType) SetStall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp2outbuffercontrolFieldStallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp2outbuffercontrolFieldStallMask)
	}
}

const (
	RegisterEp2outbuffercontrolFieldResetShift = 12
	RegisterEp2outbuffercontrolFieldResetMask  = 0x1000
)

// GetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp2outbuffercontrolType) GetReset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp2outbuffercontrolFieldResetMask) != 0
}

// SetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp2outbuffercontrolType) SetReset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp2outbuffercontrolFieldResetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp2outbuffercontrolFieldResetMask)
	}
}

const (
	RegisterEp2outbuffercontrolFieldPid0Shift = 13
	RegisterEp2outbuffercontrolFieldPid0Mask  = 0x2000
)

// GetPid0 The data pid of buffer 0.
func (r *RegisterEp2outbuffercontrolType) GetPid0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp2outbuffercontrolFieldPid0Mask) != 0
}

// SetPid0 The data pid of buffer 0.
func (r *RegisterEp2outbuffercontrolType) SetPid0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp2outbuffercontrolFieldPid0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp2outbuffercontrolFieldPid0Mask)
	}
}

const (
	RegisterEp2outbuffercontrolFieldLast0Shift = 14
	RegisterEp2outbuffercontrolFieldLast0Mask  = 0x4000
)

// GetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp2outbuffercontrolType) GetLast0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp2outbuffercontrolFieldLast0Mask) != 0
}

// SetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp2outbuffercontrolType) SetLast0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp2outbuffercontrolFieldLast0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp2outbuffercontrolFieldLast0Mask)
	}
}

const (
	RegisterEp2outbuffercontrolFieldFull0Shift = 15
	RegisterEp2outbuffercontrolFieldFull0Mask  = 0x8000
)

// GetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp2outbuffercontrolType) GetFull0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp2outbuffercontrolFieldFull0Mask) != 0
}

// SetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp2outbuffercontrolType) SetFull0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp2outbuffercontrolFieldFull0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp2outbuffercontrolFieldFull0Mask)
	}
}

const (
	RegisterEp2outbuffercontrolFieldLength1Shift = 16
	RegisterEp2outbuffercontrolFieldLength1Mask  = 0x3ff0000
)

// GetLength1 The length of the data in buffer 1.
func (r *RegisterEp2outbuffercontrolType) GetLength1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp2outbuffercontrolFieldLength1Mask) >> RegisterEp2outbuffercontrolFieldLength1Shift)
}

// SetLength1 The length of the data in buffer 1.
func (r *RegisterEp2outbuffercontrolType) SetLength1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp2outbuffercontrolFieldLength1Mask)|(uint32(value)<<RegisterEp2outbuffercontrolFieldLength1Shift))
}

const (
	RegisterEp2outbuffercontrolFieldAvailable1Shift = 26
	RegisterEp2outbuffercontrolFieldAvailable1Mask  = 0x4000000
)

// GetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp2outbuffercontrolType) GetAvailable1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp2outbuffercontrolFieldAvailable1Mask) != 0
}

// SetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp2outbuffercontrolType) SetAvailable1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp2outbuffercontrolFieldAvailable1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp2outbuffercontrolFieldAvailable1Mask)
	}
}

type RegisterEp2outbuffercontrolFieldDouble_buffer_iso_offsetEnumType uint8

const (
	RegisterEp2outbuffercontrolFieldDoublebufferisooffsetEnum128  RegisterEp2outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x0
	RegisterEp2outbuffercontrolFieldDoublebufferisooffsetEnum256  RegisterEp2outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x1
	RegisterEp2outbuffercontrolFieldDoublebufferisooffsetEnum512  RegisterEp2outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x2
	RegisterEp2outbuffercontrolFieldDoublebufferisooffsetEnum1024 RegisterEp2outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x3

	RegisterEp2outbuffercontrolFieldDoublebufferisooffsetShift = 27
	RegisterEp2outbuffercontrolFieldDoublebufferisooffsetMask  = 0x18000000
)

// GetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp2outbuffercontrolType) GetDoublebufferisooffset() RegisterEp2outbuffercontrolFieldDouble_buffer_iso_offsetEnumType {
	return RegisterEp2outbuffercontrolFieldDouble_buffer_iso_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp2outbuffercontrolFieldDoublebufferisooffsetMask) >> RegisterEp2outbuffercontrolFieldDoublebufferisooffsetShift)
}

// SetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp2outbuffercontrolType) SetDoublebufferisooffset(value RegisterEp2outbuffercontrolFieldDouble_buffer_iso_offsetEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp2outbuffercontrolFieldDoublebufferisooffsetMask)|(uint32(value)<<RegisterEp2outbuffercontrolFieldDoublebufferisooffsetShift))
}

const (
	RegisterEp2outbuffercontrolFieldPid1Shift = 29
	RegisterEp2outbuffercontrolFieldPid1Mask  = 0x20000000
)

// GetPid1 The data pid of buffer 1.
func (r *RegisterEp2outbuffercontrolType) GetPid1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp2outbuffercontrolFieldPid1Mask) != 0
}

// SetPid1 The data pid of buffer 1.
func (r *RegisterEp2outbuffercontrolType) SetPid1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp2outbuffercontrolFieldPid1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp2outbuffercontrolFieldPid1Mask)
	}
}

const (
	RegisterEp2outbuffercontrolFieldLast1Shift = 30
	RegisterEp2outbuffercontrolFieldLast1Mask  = 0x40000000
)

// GetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp2outbuffercontrolType) GetLast1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp2outbuffercontrolFieldLast1Mask) != 0
}

// SetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp2outbuffercontrolType) SetLast1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp2outbuffercontrolFieldLast1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp2outbuffercontrolFieldLast1Mask)
	}
}

const (
	RegisterEp2outbuffercontrolFieldFull1Shift = 31
	RegisterEp2outbuffercontrolFieldFull1Mask  = 0x80000000
)

// GetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp2outbuffercontrolType) GetFull1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp2outbuffercontrolFieldFull1Mask) != 0
}

// SetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp2outbuffercontrolType) SetFull1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp2outbuffercontrolFieldFull1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp2outbuffercontrolFieldFull1Mask)
	}
}

// RegisterEp3inbuffercontrolType Buffer control for both buffers of an endpoint. Fields ending in a _1 are for buffer 1. Fields ending in a _0 are for buffer 0. Buffer 1 controls are only valid if the endpoint is in double buffered mode.
type RegisterEp3inbuffercontrolType uint32

func (r *RegisterEp3inbuffercontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp3inbuffercontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp3inbuffercontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp3inbuffercontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp3inbuffercontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp3inbuffercontrolFieldLength0Shift = 0
	RegisterEp3inbuffercontrolFieldLength0Mask  = 0x3ff
)

// GetLength0 The length of the data in buffer 0.
func (r *RegisterEp3inbuffercontrolType) GetLength0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp3inbuffercontrolFieldLength0Mask) >> RegisterEp3inbuffercontrolFieldLength0Shift)
}

// SetLength0 The length of the data in buffer 0.
func (r *RegisterEp3inbuffercontrolType) SetLength0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp3inbuffercontrolFieldLength0Mask)|(uint32(value)<<RegisterEp3inbuffercontrolFieldLength0Shift))
}

const (
	RegisterEp3inbuffercontrolFieldAvailable0Shift = 10
	RegisterEp3inbuffercontrolFieldAvailable0Mask  = 0x400
)

// GetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp3inbuffercontrolType) GetAvailable0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp3inbuffercontrolFieldAvailable0Mask) != 0
}

// SetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp3inbuffercontrolType) SetAvailable0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp3inbuffercontrolFieldAvailable0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp3inbuffercontrolFieldAvailable0Mask)
	}
}

const (
	RegisterEp3inbuffercontrolFieldStallShift = 11
	RegisterEp3inbuffercontrolFieldStallMask  = 0x800
)

// GetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp3inbuffercontrolType) GetStall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp3inbuffercontrolFieldStallMask) != 0
}

// SetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp3inbuffercontrolType) SetStall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp3inbuffercontrolFieldStallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp3inbuffercontrolFieldStallMask)
	}
}

const (
	RegisterEp3inbuffercontrolFieldResetShift = 12
	RegisterEp3inbuffercontrolFieldResetMask  = 0x1000
)

// GetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp3inbuffercontrolType) GetReset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp3inbuffercontrolFieldResetMask) != 0
}

// SetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp3inbuffercontrolType) SetReset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp3inbuffercontrolFieldResetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp3inbuffercontrolFieldResetMask)
	}
}

const (
	RegisterEp3inbuffercontrolFieldPid0Shift = 13
	RegisterEp3inbuffercontrolFieldPid0Mask  = 0x2000
)

// GetPid0 The data pid of buffer 0.
func (r *RegisterEp3inbuffercontrolType) GetPid0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp3inbuffercontrolFieldPid0Mask) != 0
}

// SetPid0 The data pid of buffer 0.
func (r *RegisterEp3inbuffercontrolType) SetPid0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp3inbuffercontrolFieldPid0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp3inbuffercontrolFieldPid0Mask)
	}
}

const (
	RegisterEp3inbuffercontrolFieldLast0Shift = 14
	RegisterEp3inbuffercontrolFieldLast0Mask  = 0x4000
)

// GetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp3inbuffercontrolType) GetLast0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp3inbuffercontrolFieldLast0Mask) != 0
}

// SetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp3inbuffercontrolType) SetLast0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp3inbuffercontrolFieldLast0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp3inbuffercontrolFieldLast0Mask)
	}
}

const (
	RegisterEp3inbuffercontrolFieldFull0Shift = 15
	RegisterEp3inbuffercontrolFieldFull0Mask  = 0x8000
)

// GetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp3inbuffercontrolType) GetFull0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp3inbuffercontrolFieldFull0Mask) != 0
}

// SetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp3inbuffercontrolType) SetFull0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp3inbuffercontrolFieldFull0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp3inbuffercontrolFieldFull0Mask)
	}
}

const (
	RegisterEp3inbuffercontrolFieldLength1Shift = 16
	RegisterEp3inbuffercontrolFieldLength1Mask  = 0x3ff0000
)

// GetLength1 The length of the data in buffer 1.
func (r *RegisterEp3inbuffercontrolType) GetLength1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp3inbuffercontrolFieldLength1Mask) >> RegisterEp3inbuffercontrolFieldLength1Shift)
}

// SetLength1 The length of the data in buffer 1.
func (r *RegisterEp3inbuffercontrolType) SetLength1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp3inbuffercontrolFieldLength1Mask)|(uint32(value)<<RegisterEp3inbuffercontrolFieldLength1Shift))
}

const (
	RegisterEp3inbuffercontrolFieldAvailable1Shift = 26
	RegisterEp3inbuffercontrolFieldAvailable1Mask  = 0x4000000
)

// GetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp3inbuffercontrolType) GetAvailable1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp3inbuffercontrolFieldAvailable1Mask) != 0
}

// SetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp3inbuffercontrolType) SetAvailable1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp3inbuffercontrolFieldAvailable1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp3inbuffercontrolFieldAvailable1Mask)
	}
}

type RegisterEp3inbuffercontrolFieldDouble_buffer_iso_offsetEnumType uint8

const (
	RegisterEp3inbuffercontrolFieldDoublebufferisooffsetEnum128  RegisterEp3inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x0
	RegisterEp3inbuffercontrolFieldDoublebufferisooffsetEnum256  RegisterEp3inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x1
	RegisterEp3inbuffercontrolFieldDoublebufferisooffsetEnum512  RegisterEp3inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x2
	RegisterEp3inbuffercontrolFieldDoublebufferisooffsetEnum1024 RegisterEp3inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x3

	RegisterEp3inbuffercontrolFieldDoublebufferisooffsetShift = 27
	RegisterEp3inbuffercontrolFieldDoublebufferisooffsetMask  = 0x18000000
)

// GetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp3inbuffercontrolType) GetDoublebufferisooffset() RegisterEp3inbuffercontrolFieldDouble_buffer_iso_offsetEnumType {
	return RegisterEp3inbuffercontrolFieldDouble_buffer_iso_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp3inbuffercontrolFieldDoublebufferisooffsetMask) >> RegisterEp3inbuffercontrolFieldDoublebufferisooffsetShift)
}

// SetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp3inbuffercontrolType) SetDoublebufferisooffset(value RegisterEp3inbuffercontrolFieldDouble_buffer_iso_offsetEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp3inbuffercontrolFieldDoublebufferisooffsetMask)|(uint32(value)<<RegisterEp3inbuffercontrolFieldDoublebufferisooffsetShift))
}

const (
	RegisterEp3inbuffercontrolFieldPid1Shift = 29
	RegisterEp3inbuffercontrolFieldPid1Mask  = 0x20000000
)

// GetPid1 The data pid of buffer 1.
func (r *RegisterEp3inbuffercontrolType) GetPid1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp3inbuffercontrolFieldPid1Mask) != 0
}

// SetPid1 The data pid of buffer 1.
func (r *RegisterEp3inbuffercontrolType) SetPid1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp3inbuffercontrolFieldPid1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp3inbuffercontrolFieldPid1Mask)
	}
}

const (
	RegisterEp3inbuffercontrolFieldLast1Shift = 30
	RegisterEp3inbuffercontrolFieldLast1Mask  = 0x40000000
)

// GetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp3inbuffercontrolType) GetLast1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp3inbuffercontrolFieldLast1Mask) != 0
}

// SetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp3inbuffercontrolType) SetLast1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp3inbuffercontrolFieldLast1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp3inbuffercontrolFieldLast1Mask)
	}
}

const (
	RegisterEp3inbuffercontrolFieldFull1Shift = 31
	RegisterEp3inbuffercontrolFieldFull1Mask  = 0x80000000
)

// GetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp3inbuffercontrolType) GetFull1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp3inbuffercontrolFieldFull1Mask) != 0
}

// SetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp3inbuffercontrolType) SetFull1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp3inbuffercontrolFieldFull1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp3inbuffercontrolFieldFull1Mask)
	}
}

// RegisterEp3outbuffercontrolType Buffer control for both buffers of an endpoint. Fields ending in a _1 are for buffer 1. Fields ending in a _0 are for buffer 0. Buffer 1 controls are only valid if the endpoint is in double buffered mode.
type RegisterEp3outbuffercontrolType uint32

func (r *RegisterEp3outbuffercontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp3outbuffercontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp3outbuffercontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp3outbuffercontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp3outbuffercontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp3outbuffercontrolFieldLength0Shift = 0
	RegisterEp3outbuffercontrolFieldLength0Mask  = 0x3ff
)

// GetLength0 The length of the data in buffer 0.
func (r *RegisterEp3outbuffercontrolType) GetLength0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp3outbuffercontrolFieldLength0Mask) >> RegisterEp3outbuffercontrolFieldLength0Shift)
}

// SetLength0 The length of the data in buffer 0.
func (r *RegisterEp3outbuffercontrolType) SetLength0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp3outbuffercontrolFieldLength0Mask)|(uint32(value)<<RegisterEp3outbuffercontrolFieldLength0Shift))
}

const (
	RegisterEp3outbuffercontrolFieldAvailable0Shift = 10
	RegisterEp3outbuffercontrolFieldAvailable0Mask  = 0x400
)

// GetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp3outbuffercontrolType) GetAvailable0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp3outbuffercontrolFieldAvailable0Mask) != 0
}

// SetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp3outbuffercontrolType) SetAvailable0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp3outbuffercontrolFieldAvailable0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp3outbuffercontrolFieldAvailable0Mask)
	}
}

const (
	RegisterEp3outbuffercontrolFieldStallShift = 11
	RegisterEp3outbuffercontrolFieldStallMask  = 0x800
)

// GetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp3outbuffercontrolType) GetStall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp3outbuffercontrolFieldStallMask) != 0
}

// SetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp3outbuffercontrolType) SetStall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp3outbuffercontrolFieldStallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp3outbuffercontrolFieldStallMask)
	}
}

const (
	RegisterEp3outbuffercontrolFieldResetShift = 12
	RegisterEp3outbuffercontrolFieldResetMask  = 0x1000
)

// GetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp3outbuffercontrolType) GetReset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp3outbuffercontrolFieldResetMask) != 0
}

// SetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp3outbuffercontrolType) SetReset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp3outbuffercontrolFieldResetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp3outbuffercontrolFieldResetMask)
	}
}

const (
	RegisterEp3outbuffercontrolFieldPid0Shift = 13
	RegisterEp3outbuffercontrolFieldPid0Mask  = 0x2000
)

// GetPid0 The data pid of buffer 0.
func (r *RegisterEp3outbuffercontrolType) GetPid0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp3outbuffercontrolFieldPid0Mask) != 0
}

// SetPid0 The data pid of buffer 0.
func (r *RegisterEp3outbuffercontrolType) SetPid0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp3outbuffercontrolFieldPid0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp3outbuffercontrolFieldPid0Mask)
	}
}

const (
	RegisterEp3outbuffercontrolFieldLast0Shift = 14
	RegisterEp3outbuffercontrolFieldLast0Mask  = 0x4000
)

// GetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp3outbuffercontrolType) GetLast0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp3outbuffercontrolFieldLast0Mask) != 0
}

// SetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp3outbuffercontrolType) SetLast0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp3outbuffercontrolFieldLast0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp3outbuffercontrolFieldLast0Mask)
	}
}

const (
	RegisterEp3outbuffercontrolFieldFull0Shift = 15
	RegisterEp3outbuffercontrolFieldFull0Mask  = 0x8000
)

// GetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp3outbuffercontrolType) GetFull0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp3outbuffercontrolFieldFull0Mask) != 0
}

// SetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp3outbuffercontrolType) SetFull0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp3outbuffercontrolFieldFull0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp3outbuffercontrolFieldFull0Mask)
	}
}

const (
	RegisterEp3outbuffercontrolFieldLength1Shift = 16
	RegisterEp3outbuffercontrolFieldLength1Mask  = 0x3ff0000
)

// GetLength1 The length of the data in buffer 1.
func (r *RegisterEp3outbuffercontrolType) GetLength1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp3outbuffercontrolFieldLength1Mask) >> RegisterEp3outbuffercontrolFieldLength1Shift)
}

// SetLength1 The length of the data in buffer 1.
func (r *RegisterEp3outbuffercontrolType) SetLength1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp3outbuffercontrolFieldLength1Mask)|(uint32(value)<<RegisterEp3outbuffercontrolFieldLength1Shift))
}

const (
	RegisterEp3outbuffercontrolFieldAvailable1Shift = 26
	RegisterEp3outbuffercontrolFieldAvailable1Mask  = 0x4000000
)

// GetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp3outbuffercontrolType) GetAvailable1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp3outbuffercontrolFieldAvailable1Mask) != 0
}

// SetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp3outbuffercontrolType) SetAvailable1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp3outbuffercontrolFieldAvailable1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp3outbuffercontrolFieldAvailable1Mask)
	}
}

type RegisterEp3outbuffercontrolFieldDouble_buffer_iso_offsetEnumType uint8

const (
	RegisterEp3outbuffercontrolFieldDoublebufferisooffsetEnum128  RegisterEp3outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x0
	RegisterEp3outbuffercontrolFieldDoublebufferisooffsetEnum256  RegisterEp3outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x1
	RegisterEp3outbuffercontrolFieldDoublebufferisooffsetEnum512  RegisterEp3outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x2
	RegisterEp3outbuffercontrolFieldDoublebufferisooffsetEnum1024 RegisterEp3outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x3

	RegisterEp3outbuffercontrolFieldDoublebufferisooffsetShift = 27
	RegisterEp3outbuffercontrolFieldDoublebufferisooffsetMask  = 0x18000000
)

// GetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp3outbuffercontrolType) GetDoublebufferisooffset() RegisterEp3outbuffercontrolFieldDouble_buffer_iso_offsetEnumType {
	return RegisterEp3outbuffercontrolFieldDouble_buffer_iso_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp3outbuffercontrolFieldDoublebufferisooffsetMask) >> RegisterEp3outbuffercontrolFieldDoublebufferisooffsetShift)
}

// SetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp3outbuffercontrolType) SetDoublebufferisooffset(value RegisterEp3outbuffercontrolFieldDouble_buffer_iso_offsetEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp3outbuffercontrolFieldDoublebufferisooffsetMask)|(uint32(value)<<RegisterEp3outbuffercontrolFieldDoublebufferisooffsetShift))
}

const (
	RegisterEp3outbuffercontrolFieldPid1Shift = 29
	RegisterEp3outbuffercontrolFieldPid1Mask  = 0x20000000
)

// GetPid1 The data pid of buffer 1.
func (r *RegisterEp3outbuffercontrolType) GetPid1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp3outbuffercontrolFieldPid1Mask) != 0
}

// SetPid1 The data pid of buffer 1.
func (r *RegisterEp3outbuffercontrolType) SetPid1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp3outbuffercontrolFieldPid1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp3outbuffercontrolFieldPid1Mask)
	}
}

const (
	RegisterEp3outbuffercontrolFieldLast1Shift = 30
	RegisterEp3outbuffercontrolFieldLast1Mask  = 0x40000000
)

// GetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp3outbuffercontrolType) GetLast1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp3outbuffercontrolFieldLast1Mask) != 0
}

// SetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp3outbuffercontrolType) SetLast1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp3outbuffercontrolFieldLast1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp3outbuffercontrolFieldLast1Mask)
	}
}

const (
	RegisterEp3outbuffercontrolFieldFull1Shift = 31
	RegisterEp3outbuffercontrolFieldFull1Mask  = 0x80000000
)

// GetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp3outbuffercontrolType) GetFull1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp3outbuffercontrolFieldFull1Mask) != 0
}

// SetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp3outbuffercontrolType) SetFull1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp3outbuffercontrolFieldFull1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp3outbuffercontrolFieldFull1Mask)
	}
}

// RegisterEp4inbuffercontrolType Buffer control for both buffers of an endpoint. Fields ending in a _1 are for buffer 1. Fields ending in a _0 are for buffer 0. Buffer 1 controls are only valid if the endpoint is in double buffered mode.
type RegisterEp4inbuffercontrolType uint32

func (r *RegisterEp4inbuffercontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp4inbuffercontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp4inbuffercontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp4inbuffercontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp4inbuffercontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp4inbuffercontrolFieldLength0Shift = 0
	RegisterEp4inbuffercontrolFieldLength0Mask  = 0x3ff
)

// GetLength0 The length of the data in buffer 0.
func (r *RegisterEp4inbuffercontrolType) GetLength0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp4inbuffercontrolFieldLength0Mask) >> RegisterEp4inbuffercontrolFieldLength0Shift)
}

// SetLength0 The length of the data in buffer 0.
func (r *RegisterEp4inbuffercontrolType) SetLength0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp4inbuffercontrolFieldLength0Mask)|(uint32(value)<<RegisterEp4inbuffercontrolFieldLength0Shift))
}

const (
	RegisterEp4inbuffercontrolFieldAvailable0Shift = 10
	RegisterEp4inbuffercontrolFieldAvailable0Mask  = 0x400
)

// GetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp4inbuffercontrolType) GetAvailable0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp4inbuffercontrolFieldAvailable0Mask) != 0
}

// SetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp4inbuffercontrolType) SetAvailable0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp4inbuffercontrolFieldAvailable0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp4inbuffercontrolFieldAvailable0Mask)
	}
}

const (
	RegisterEp4inbuffercontrolFieldStallShift = 11
	RegisterEp4inbuffercontrolFieldStallMask  = 0x800
)

// GetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp4inbuffercontrolType) GetStall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp4inbuffercontrolFieldStallMask) != 0
}

// SetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp4inbuffercontrolType) SetStall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp4inbuffercontrolFieldStallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp4inbuffercontrolFieldStallMask)
	}
}

const (
	RegisterEp4inbuffercontrolFieldResetShift = 12
	RegisterEp4inbuffercontrolFieldResetMask  = 0x1000
)

// GetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp4inbuffercontrolType) GetReset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp4inbuffercontrolFieldResetMask) != 0
}

// SetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp4inbuffercontrolType) SetReset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp4inbuffercontrolFieldResetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp4inbuffercontrolFieldResetMask)
	}
}

const (
	RegisterEp4inbuffercontrolFieldPid0Shift = 13
	RegisterEp4inbuffercontrolFieldPid0Mask  = 0x2000
)

// GetPid0 The data pid of buffer 0.
func (r *RegisterEp4inbuffercontrolType) GetPid0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp4inbuffercontrolFieldPid0Mask) != 0
}

// SetPid0 The data pid of buffer 0.
func (r *RegisterEp4inbuffercontrolType) SetPid0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp4inbuffercontrolFieldPid0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp4inbuffercontrolFieldPid0Mask)
	}
}

const (
	RegisterEp4inbuffercontrolFieldLast0Shift = 14
	RegisterEp4inbuffercontrolFieldLast0Mask  = 0x4000
)

// GetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp4inbuffercontrolType) GetLast0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp4inbuffercontrolFieldLast0Mask) != 0
}

// SetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp4inbuffercontrolType) SetLast0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp4inbuffercontrolFieldLast0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp4inbuffercontrolFieldLast0Mask)
	}
}

const (
	RegisterEp4inbuffercontrolFieldFull0Shift = 15
	RegisterEp4inbuffercontrolFieldFull0Mask  = 0x8000
)

// GetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp4inbuffercontrolType) GetFull0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp4inbuffercontrolFieldFull0Mask) != 0
}

// SetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp4inbuffercontrolType) SetFull0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp4inbuffercontrolFieldFull0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp4inbuffercontrolFieldFull0Mask)
	}
}

const (
	RegisterEp4inbuffercontrolFieldLength1Shift = 16
	RegisterEp4inbuffercontrolFieldLength1Mask  = 0x3ff0000
)

// GetLength1 The length of the data in buffer 1.
func (r *RegisterEp4inbuffercontrolType) GetLength1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp4inbuffercontrolFieldLength1Mask) >> RegisterEp4inbuffercontrolFieldLength1Shift)
}

// SetLength1 The length of the data in buffer 1.
func (r *RegisterEp4inbuffercontrolType) SetLength1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp4inbuffercontrolFieldLength1Mask)|(uint32(value)<<RegisterEp4inbuffercontrolFieldLength1Shift))
}

const (
	RegisterEp4inbuffercontrolFieldAvailable1Shift = 26
	RegisterEp4inbuffercontrolFieldAvailable1Mask  = 0x4000000
)

// GetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp4inbuffercontrolType) GetAvailable1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp4inbuffercontrolFieldAvailable1Mask) != 0
}

// SetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp4inbuffercontrolType) SetAvailable1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp4inbuffercontrolFieldAvailable1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp4inbuffercontrolFieldAvailable1Mask)
	}
}

type RegisterEp4inbuffercontrolFieldDouble_buffer_iso_offsetEnumType uint8

const (
	RegisterEp4inbuffercontrolFieldDoublebufferisooffsetEnum128  RegisterEp4inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x0
	RegisterEp4inbuffercontrolFieldDoublebufferisooffsetEnum256  RegisterEp4inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x1
	RegisterEp4inbuffercontrolFieldDoublebufferisooffsetEnum512  RegisterEp4inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x2
	RegisterEp4inbuffercontrolFieldDoublebufferisooffsetEnum1024 RegisterEp4inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x3

	RegisterEp4inbuffercontrolFieldDoublebufferisooffsetShift = 27
	RegisterEp4inbuffercontrolFieldDoublebufferisooffsetMask  = 0x18000000
)

// GetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp4inbuffercontrolType) GetDoublebufferisooffset() RegisterEp4inbuffercontrolFieldDouble_buffer_iso_offsetEnumType {
	return RegisterEp4inbuffercontrolFieldDouble_buffer_iso_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp4inbuffercontrolFieldDoublebufferisooffsetMask) >> RegisterEp4inbuffercontrolFieldDoublebufferisooffsetShift)
}

// SetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp4inbuffercontrolType) SetDoublebufferisooffset(value RegisterEp4inbuffercontrolFieldDouble_buffer_iso_offsetEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp4inbuffercontrolFieldDoublebufferisooffsetMask)|(uint32(value)<<RegisterEp4inbuffercontrolFieldDoublebufferisooffsetShift))
}

const (
	RegisterEp4inbuffercontrolFieldPid1Shift = 29
	RegisterEp4inbuffercontrolFieldPid1Mask  = 0x20000000
)

// GetPid1 The data pid of buffer 1.
func (r *RegisterEp4inbuffercontrolType) GetPid1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp4inbuffercontrolFieldPid1Mask) != 0
}

// SetPid1 The data pid of buffer 1.
func (r *RegisterEp4inbuffercontrolType) SetPid1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp4inbuffercontrolFieldPid1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp4inbuffercontrolFieldPid1Mask)
	}
}

const (
	RegisterEp4inbuffercontrolFieldLast1Shift = 30
	RegisterEp4inbuffercontrolFieldLast1Mask  = 0x40000000
)

// GetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp4inbuffercontrolType) GetLast1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp4inbuffercontrolFieldLast1Mask) != 0
}

// SetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp4inbuffercontrolType) SetLast1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp4inbuffercontrolFieldLast1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp4inbuffercontrolFieldLast1Mask)
	}
}

const (
	RegisterEp4inbuffercontrolFieldFull1Shift = 31
	RegisterEp4inbuffercontrolFieldFull1Mask  = 0x80000000
)

// GetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp4inbuffercontrolType) GetFull1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp4inbuffercontrolFieldFull1Mask) != 0
}

// SetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp4inbuffercontrolType) SetFull1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp4inbuffercontrolFieldFull1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp4inbuffercontrolFieldFull1Mask)
	}
}

// RegisterEp4outbuffercontrolType Buffer control for both buffers of an endpoint. Fields ending in a _1 are for buffer 1. Fields ending in a _0 are for buffer 0. Buffer 1 controls are only valid if the endpoint is in double buffered mode.
type RegisterEp4outbuffercontrolType uint32

func (r *RegisterEp4outbuffercontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp4outbuffercontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp4outbuffercontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp4outbuffercontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp4outbuffercontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp4outbuffercontrolFieldLength0Shift = 0
	RegisterEp4outbuffercontrolFieldLength0Mask  = 0x3ff
)

// GetLength0 The length of the data in buffer 0.
func (r *RegisterEp4outbuffercontrolType) GetLength0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp4outbuffercontrolFieldLength0Mask) >> RegisterEp4outbuffercontrolFieldLength0Shift)
}

// SetLength0 The length of the data in buffer 0.
func (r *RegisterEp4outbuffercontrolType) SetLength0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp4outbuffercontrolFieldLength0Mask)|(uint32(value)<<RegisterEp4outbuffercontrolFieldLength0Shift))
}

const (
	RegisterEp4outbuffercontrolFieldAvailable0Shift = 10
	RegisterEp4outbuffercontrolFieldAvailable0Mask  = 0x400
)

// GetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp4outbuffercontrolType) GetAvailable0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp4outbuffercontrolFieldAvailable0Mask) != 0
}

// SetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp4outbuffercontrolType) SetAvailable0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp4outbuffercontrolFieldAvailable0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp4outbuffercontrolFieldAvailable0Mask)
	}
}

const (
	RegisterEp4outbuffercontrolFieldStallShift = 11
	RegisterEp4outbuffercontrolFieldStallMask  = 0x800
)

// GetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp4outbuffercontrolType) GetStall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp4outbuffercontrolFieldStallMask) != 0
}

// SetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp4outbuffercontrolType) SetStall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp4outbuffercontrolFieldStallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp4outbuffercontrolFieldStallMask)
	}
}

const (
	RegisterEp4outbuffercontrolFieldResetShift = 12
	RegisterEp4outbuffercontrolFieldResetMask  = 0x1000
)

// GetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp4outbuffercontrolType) GetReset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp4outbuffercontrolFieldResetMask) != 0
}

// SetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp4outbuffercontrolType) SetReset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp4outbuffercontrolFieldResetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp4outbuffercontrolFieldResetMask)
	}
}

const (
	RegisterEp4outbuffercontrolFieldPid0Shift = 13
	RegisterEp4outbuffercontrolFieldPid0Mask  = 0x2000
)

// GetPid0 The data pid of buffer 0.
func (r *RegisterEp4outbuffercontrolType) GetPid0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp4outbuffercontrolFieldPid0Mask) != 0
}

// SetPid0 The data pid of buffer 0.
func (r *RegisterEp4outbuffercontrolType) SetPid0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp4outbuffercontrolFieldPid0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp4outbuffercontrolFieldPid0Mask)
	}
}

const (
	RegisterEp4outbuffercontrolFieldLast0Shift = 14
	RegisterEp4outbuffercontrolFieldLast0Mask  = 0x4000
)

// GetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp4outbuffercontrolType) GetLast0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp4outbuffercontrolFieldLast0Mask) != 0
}

// SetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp4outbuffercontrolType) SetLast0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp4outbuffercontrolFieldLast0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp4outbuffercontrolFieldLast0Mask)
	}
}

const (
	RegisterEp4outbuffercontrolFieldFull0Shift = 15
	RegisterEp4outbuffercontrolFieldFull0Mask  = 0x8000
)

// GetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp4outbuffercontrolType) GetFull0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp4outbuffercontrolFieldFull0Mask) != 0
}

// SetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp4outbuffercontrolType) SetFull0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp4outbuffercontrolFieldFull0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp4outbuffercontrolFieldFull0Mask)
	}
}

const (
	RegisterEp4outbuffercontrolFieldLength1Shift = 16
	RegisterEp4outbuffercontrolFieldLength1Mask  = 0x3ff0000
)

// GetLength1 The length of the data in buffer 1.
func (r *RegisterEp4outbuffercontrolType) GetLength1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp4outbuffercontrolFieldLength1Mask) >> RegisterEp4outbuffercontrolFieldLength1Shift)
}

// SetLength1 The length of the data in buffer 1.
func (r *RegisterEp4outbuffercontrolType) SetLength1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp4outbuffercontrolFieldLength1Mask)|(uint32(value)<<RegisterEp4outbuffercontrolFieldLength1Shift))
}

const (
	RegisterEp4outbuffercontrolFieldAvailable1Shift = 26
	RegisterEp4outbuffercontrolFieldAvailable1Mask  = 0x4000000
)

// GetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp4outbuffercontrolType) GetAvailable1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp4outbuffercontrolFieldAvailable1Mask) != 0
}

// SetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp4outbuffercontrolType) SetAvailable1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp4outbuffercontrolFieldAvailable1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp4outbuffercontrolFieldAvailable1Mask)
	}
}

type RegisterEp4outbuffercontrolFieldDouble_buffer_iso_offsetEnumType uint8

const (
	RegisterEp4outbuffercontrolFieldDoublebufferisooffsetEnum128  RegisterEp4outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x0
	RegisterEp4outbuffercontrolFieldDoublebufferisooffsetEnum256  RegisterEp4outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x1
	RegisterEp4outbuffercontrolFieldDoublebufferisooffsetEnum512  RegisterEp4outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x2
	RegisterEp4outbuffercontrolFieldDoublebufferisooffsetEnum1024 RegisterEp4outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x3

	RegisterEp4outbuffercontrolFieldDoublebufferisooffsetShift = 27
	RegisterEp4outbuffercontrolFieldDoublebufferisooffsetMask  = 0x18000000
)

// GetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp4outbuffercontrolType) GetDoublebufferisooffset() RegisterEp4outbuffercontrolFieldDouble_buffer_iso_offsetEnumType {
	return RegisterEp4outbuffercontrolFieldDouble_buffer_iso_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp4outbuffercontrolFieldDoublebufferisooffsetMask) >> RegisterEp4outbuffercontrolFieldDoublebufferisooffsetShift)
}

// SetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp4outbuffercontrolType) SetDoublebufferisooffset(value RegisterEp4outbuffercontrolFieldDouble_buffer_iso_offsetEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp4outbuffercontrolFieldDoublebufferisooffsetMask)|(uint32(value)<<RegisterEp4outbuffercontrolFieldDoublebufferisooffsetShift))
}

const (
	RegisterEp4outbuffercontrolFieldPid1Shift = 29
	RegisterEp4outbuffercontrolFieldPid1Mask  = 0x20000000
)

// GetPid1 The data pid of buffer 1.
func (r *RegisterEp4outbuffercontrolType) GetPid1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp4outbuffercontrolFieldPid1Mask) != 0
}

// SetPid1 The data pid of buffer 1.
func (r *RegisterEp4outbuffercontrolType) SetPid1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp4outbuffercontrolFieldPid1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp4outbuffercontrolFieldPid1Mask)
	}
}

const (
	RegisterEp4outbuffercontrolFieldLast1Shift = 30
	RegisterEp4outbuffercontrolFieldLast1Mask  = 0x40000000
)

// GetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp4outbuffercontrolType) GetLast1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp4outbuffercontrolFieldLast1Mask) != 0
}

// SetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp4outbuffercontrolType) SetLast1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp4outbuffercontrolFieldLast1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp4outbuffercontrolFieldLast1Mask)
	}
}

const (
	RegisterEp4outbuffercontrolFieldFull1Shift = 31
	RegisterEp4outbuffercontrolFieldFull1Mask  = 0x80000000
)

// GetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp4outbuffercontrolType) GetFull1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp4outbuffercontrolFieldFull1Mask) != 0
}

// SetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp4outbuffercontrolType) SetFull1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp4outbuffercontrolFieldFull1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp4outbuffercontrolFieldFull1Mask)
	}
}

// RegisterEp5inbuffercontrolType Buffer control for both buffers of an endpoint. Fields ending in a _1 are for buffer 1. Fields ending in a _0 are for buffer 0. Buffer 1 controls are only valid if the endpoint is in double buffered mode.
type RegisterEp5inbuffercontrolType uint32

func (r *RegisterEp5inbuffercontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp5inbuffercontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp5inbuffercontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp5inbuffercontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp5inbuffercontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp5inbuffercontrolFieldLength0Shift = 0
	RegisterEp5inbuffercontrolFieldLength0Mask  = 0x3ff
)

// GetLength0 The length of the data in buffer 0.
func (r *RegisterEp5inbuffercontrolType) GetLength0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp5inbuffercontrolFieldLength0Mask) >> RegisterEp5inbuffercontrolFieldLength0Shift)
}

// SetLength0 The length of the data in buffer 0.
func (r *RegisterEp5inbuffercontrolType) SetLength0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp5inbuffercontrolFieldLength0Mask)|(uint32(value)<<RegisterEp5inbuffercontrolFieldLength0Shift))
}

const (
	RegisterEp5inbuffercontrolFieldAvailable0Shift = 10
	RegisterEp5inbuffercontrolFieldAvailable0Mask  = 0x400
)

// GetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp5inbuffercontrolType) GetAvailable0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp5inbuffercontrolFieldAvailable0Mask) != 0
}

// SetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp5inbuffercontrolType) SetAvailable0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp5inbuffercontrolFieldAvailable0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp5inbuffercontrolFieldAvailable0Mask)
	}
}

const (
	RegisterEp5inbuffercontrolFieldStallShift = 11
	RegisterEp5inbuffercontrolFieldStallMask  = 0x800
)

// GetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp5inbuffercontrolType) GetStall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp5inbuffercontrolFieldStallMask) != 0
}

// SetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp5inbuffercontrolType) SetStall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp5inbuffercontrolFieldStallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp5inbuffercontrolFieldStallMask)
	}
}

const (
	RegisterEp5inbuffercontrolFieldResetShift = 12
	RegisterEp5inbuffercontrolFieldResetMask  = 0x1000
)

// GetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp5inbuffercontrolType) GetReset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp5inbuffercontrolFieldResetMask) != 0
}

// SetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp5inbuffercontrolType) SetReset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp5inbuffercontrolFieldResetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp5inbuffercontrolFieldResetMask)
	}
}

const (
	RegisterEp5inbuffercontrolFieldPid0Shift = 13
	RegisterEp5inbuffercontrolFieldPid0Mask  = 0x2000
)

// GetPid0 The data pid of buffer 0.
func (r *RegisterEp5inbuffercontrolType) GetPid0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp5inbuffercontrolFieldPid0Mask) != 0
}

// SetPid0 The data pid of buffer 0.
func (r *RegisterEp5inbuffercontrolType) SetPid0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp5inbuffercontrolFieldPid0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp5inbuffercontrolFieldPid0Mask)
	}
}

const (
	RegisterEp5inbuffercontrolFieldLast0Shift = 14
	RegisterEp5inbuffercontrolFieldLast0Mask  = 0x4000
)

// GetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp5inbuffercontrolType) GetLast0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp5inbuffercontrolFieldLast0Mask) != 0
}

// SetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp5inbuffercontrolType) SetLast0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp5inbuffercontrolFieldLast0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp5inbuffercontrolFieldLast0Mask)
	}
}

const (
	RegisterEp5inbuffercontrolFieldFull0Shift = 15
	RegisterEp5inbuffercontrolFieldFull0Mask  = 0x8000
)

// GetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp5inbuffercontrolType) GetFull0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp5inbuffercontrolFieldFull0Mask) != 0
}

// SetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp5inbuffercontrolType) SetFull0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp5inbuffercontrolFieldFull0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp5inbuffercontrolFieldFull0Mask)
	}
}

const (
	RegisterEp5inbuffercontrolFieldLength1Shift = 16
	RegisterEp5inbuffercontrolFieldLength1Mask  = 0x3ff0000
)

// GetLength1 The length of the data in buffer 1.
func (r *RegisterEp5inbuffercontrolType) GetLength1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp5inbuffercontrolFieldLength1Mask) >> RegisterEp5inbuffercontrolFieldLength1Shift)
}

// SetLength1 The length of the data in buffer 1.
func (r *RegisterEp5inbuffercontrolType) SetLength1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp5inbuffercontrolFieldLength1Mask)|(uint32(value)<<RegisterEp5inbuffercontrolFieldLength1Shift))
}

const (
	RegisterEp5inbuffercontrolFieldAvailable1Shift = 26
	RegisterEp5inbuffercontrolFieldAvailable1Mask  = 0x4000000
)

// GetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp5inbuffercontrolType) GetAvailable1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp5inbuffercontrolFieldAvailable1Mask) != 0
}

// SetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp5inbuffercontrolType) SetAvailable1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp5inbuffercontrolFieldAvailable1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp5inbuffercontrolFieldAvailable1Mask)
	}
}

type RegisterEp5inbuffercontrolFieldDouble_buffer_iso_offsetEnumType uint8

const (
	RegisterEp5inbuffercontrolFieldDoublebufferisooffsetEnum128  RegisterEp5inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x0
	RegisterEp5inbuffercontrolFieldDoublebufferisooffsetEnum256  RegisterEp5inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x1
	RegisterEp5inbuffercontrolFieldDoublebufferisooffsetEnum512  RegisterEp5inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x2
	RegisterEp5inbuffercontrolFieldDoublebufferisooffsetEnum1024 RegisterEp5inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x3

	RegisterEp5inbuffercontrolFieldDoublebufferisooffsetShift = 27
	RegisterEp5inbuffercontrolFieldDoublebufferisooffsetMask  = 0x18000000
)

// GetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp5inbuffercontrolType) GetDoublebufferisooffset() RegisterEp5inbuffercontrolFieldDouble_buffer_iso_offsetEnumType {
	return RegisterEp5inbuffercontrolFieldDouble_buffer_iso_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp5inbuffercontrolFieldDoublebufferisooffsetMask) >> RegisterEp5inbuffercontrolFieldDoublebufferisooffsetShift)
}

// SetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp5inbuffercontrolType) SetDoublebufferisooffset(value RegisterEp5inbuffercontrolFieldDouble_buffer_iso_offsetEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp5inbuffercontrolFieldDoublebufferisooffsetMask)|(uint32(value)<<RegisterEp5inbuffercontrolFieldDoublebufferisooffsetShift))
}

const (
	RegisterEp5inbuffercontrolFieldPid1Shift = 29
	RegisterEp5inbuffercontrolFieldPid1Mask  = 0x20000000
)

// GetPid1 The data pid of buffer 1.
func (r *RegisterEp5inbuffercontrolType) GetPid1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp5inbuffercontrolFieldPid1Mask) != 0
}

// SetPid1 The data pid of buffer 1.
func (r *RegisterEp5inbuffercontrolType) SetPid1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp5inbuffercontrolFieldPid1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp5inbuffercontrolFieldPid1Mask)
	}
}

const (
	RegisterEp5inbuffercontrolFieldLast1Shift = 30
	RegisterEp5inbuffercontrolFieldLast1Mask  = 0x40000000
)

// GetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp5inbuffercontrolType) GetLast1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp5inbuffercontrolFieldLast1Mask) != 0
}

// SetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp5inbuffercontrolType) SetLast1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp5inbuffercontrolFieldLast1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp5inbuffercontrolFieldLast1Mask)
	}
}

const (
	RegisterEp5inbuffercontrolFieldFull1Shift = 31
	RegisterEp5inbuffercontrolFieldFull1Mask  = 0x80000000
)

// GetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp5inbuffercontrolType) GetFull1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp5inbuffercontrolFieldFull1Mask) != 0
}

// SetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp5inbuffercontrolType) SetFull1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp5inbuffercontrolFieldFull1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp5inbuffercontrolFieldFull1Mask)
	}
}

// RegisterEp5outbuffercontrolType Buffer control for both buffers of an endpoint. Fields ending in a _1 are for buffer 1. Fields ending in a _0 are for buffer 0. Buffer 1 controls are only valid if the endpoint is in double buffered mode.
type RegisterEp5outbuffercontrolType uint32

func (r *RegisterEp5outbuffercontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp5outbuffercontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp5outbuffercontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp5outbuffercontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp5outbuffercontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp5outbuffercontrolFieldLength0Shift = 0
	RegisterEp5outbuffercontrolFieldLength0Mask  = 0x3ff
)

// GetLength0 The length of the data in buffer 0.
func (r *RegisterEp5outbuffercontrolType) GetLength0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp5outbuffercontrolFieldLength0Mask) >> RegisterEp5outbuffercontrolFieldLength0Shift)
}

// SetLength0 The length of the data in buffer 0.
func (r *RegisterEp5outbuffercontrolType) SetLength0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp5outbuffercontrolFieldLength0Mask)|(uint32(value)<<RegisterEp5outbuffercontrolFieldLength0Shift))
}

const (
	RegisterEp5outbuffercontrolFieldAvailable0Shift = 10
	RegisterEp5outbuffercontrolFieldAvailable0Mask  = 0x400
)

// GetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp5outbuffercontrolType) GetAvailable0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp5outbuffercontrolFieldAvailable0Mask) != 0
}

// SetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp5outbuffercontrolType) SetAvailable0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp5outbuffercontrolFieldAvailable0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp5outbuffercontrolFieldAvailable0Mask)
	}
}

const (
	RegisterEp5outbuffercontrolFieldStallShift = 11
	RegisterEp5outbuffercontrolFieldStallMask  = 0x800
)

// GetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp5outbuffercontrolType) GetStall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp5outbuffercontrolFieldStallMask) != 0
}

// SetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp5outbuffercontrolType) SetStall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp5outbuffercontrolFieldStallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp5outbuffercontrolFieldStallMask)
	}
}

const (
	RegisterEp5outbuffercontrolFieldResetShift = 12
	RegisterEp5outbuffercontrolFieldResetMask  = 0x1000
)

// GetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp5outbuffercontrolType) GetReset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp5outbuffercontrolFieldResetMask) != 0
}

// SetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp5outbuffercontrolType) SetReset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp5outbuffercontrolFieldResetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp5outbuffercontrolFieldResetMask)
	}
}

const (
	RegisterEp5outbuffercontrolFieldPid0Shift = 13
	RegisterEp5outbuffercontrolFieldPid0Mask  = 0x2000
)

// GetPid0 The data pid of buffer 0.
func (r *RegisterEp5outbuffercontrolType) GetPid0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp5outbuffercontrolFieldPid0Mask) != 0
}

// SetPid0 The data pid of buffer 0.
func (r *RegisterEp5outbuffercontrolType) SetPid0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp5outbuffercontrolFieldPid0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp5outbuffercontrolFieldPid0Mask)
	}
}

const (
	RegisterEp5outbuffercontrolFieldLast0Shift = 14
	RegisterEp5outbuffercontrolFieldLast0Mask  = 0x4000
)

// GetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp5outbuffercontrolType) GetLast0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp5outbuffercontrolFieldLast0Mask) != 0
}

// SetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp5outbuffercontrolType) SetLast0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp5outbuffercontrolFieldLast0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp5outbuffercontrolFieldLast0Mask)
	}
}

const (
	RegisterEp5outbuffercontrolFieldFull0Shift = 15
	RegisterEp5outbuffercontrolFieldFull0Mask  = 0x8000
)

// GetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp5outbuffercontrolType) GetFull0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp5outbuffercontrolFieldFull0Mask) != 0
}

// SetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp5outbuffercontrolType) SetFull0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp5outbuffercontrolFieldFull0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp5outbuffercontrolFieldFull0Mask)
	}
}

const (
	RegisterEp5outbuffercontrolFieldLength1Shift = 16
	RegisterEp5outbuffercontrolFieldLength1Mask  = 0x3ff0000
)

// GetLength1 The length of the data in buffer 1.
func (r *RegisterEp5outbuffercontrolType) GetLength1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp5outbuffercontrolFieldLength1Mask) >> RegisterEp5outbuffercontrolFieldLength1Shift)
}

// SetLength1 The length of the data in buffer 1.
func (r *RegisterEp5outbuffercontrolType) SetLength1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp5outbuffercontrolFieldLength1Mask)|(uint32(value)<<RegisterEp5outbuffercontrolFieldLength1Shift))
}

const (
	RegisterEp5outbuffercontrolFieldAvailable1Shift = 26
	RegisterEp5outbuffercontrolFieldAvailable1Mask  = 0x4000000
)

// GetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp5outbuffercontrolType) GetAvailable1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp5outbuffercontrolFieldAvailable1Mask) != 0
}

// SetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp5outbuffercontrolType) SetAvailable1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp5outbuffercontrolFieldAvailable1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp5outbuffercontrolFieldAvailable1Mask)
	}
}

type RegisterEp5outbuffercontrolFieldDouble_buffer_iso_offsetEnumType uint8

const (
	RegisterEp5outbuffercontrolFieldDoublebufferisooffsetEnum128  RegisterEp5outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x0
	RegisterEp5outbuffercontrolFieldDoublebufferisooffsetEnum256  RegisterEp5outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x1
	RegisterEp5outbuffercontrolFieldDoublebufferisooffsetEnum512  RegisterEp5outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x2
	RegisterEp5outbuffercontrolFieldDoublebufferisooffsetEnum1024 RegisterEp5outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x3

	RegisterEp5outbuffercontrolFieldDoublebufferisooffsetShift = 27
	RegisterEp5outbuffercontrolFieldDoublebufferisooffsetMask  = 0x18000000
)

// GetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp5outbuffercontrolType) GetDoublebufferisooffset() RegisterEp5outbuffercontrolFieldDouble_buffer_iso_offsetEnumType {
	return RegisterEp5outbuffercontrolFieldDouble_buffer_iso_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp5outbuffercontrolFieldDoublebufferisooffsetMask) >> RegisterEp5outbuffercontrolFieldDoublebufferisooffsetShift)
}

// SetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp5outbuffercontrolType) SetDoublebufferisooffset(value RegisterEp5outbuffercontrolFieldDouble_buffer_iso_offsetEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp5outbuffercontrolFieldDoublebufferisooffsetMask)|(uint32(value)<<RegisterEp5outbuffercontrolFieldDoublebufferisooffsetShift))
}

const (
	RegisterEp5outbuffercontrolFieldPid1Shift = 29
	RegisterEp5outbuffercontrolFieldPid1Mask  = 0x20000000
)

// GetPid1 The data pid of buffer 1.
func (r *RegisterEp5outbuffercontrolType) GetPid1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp5outbuffercontrolFieldPid1Mask) != 0
}

// SetPid1 The data pid of buffer 1.
func (r *RegisterEp5outbuffercontrolType) SetPid1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp5outbuffercontrolFieldPid1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp5outbuffercontrolFieldPid1Mask)
	}
}

const (
	RegisterEp5outbuffercontrolFieldLast1Shift = 30
	RegisterEp5outbuffercontrolFieldLast1Mask  = 0x40000000
)

// GetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp5outbuffercontrolType) GetLast1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp5outbuffercontrolFieldLast1Mask) != 0
}

// SetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp5outbuffercontrolType) SetLast1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp5outbuffercontrolFieldLast1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp5outbuffercontrolFieldLast1Mask)
	}
}

const (
	RegisterEp5outbuffercontrolFieldFull1Shift = 31
	RegisterEp5outbuffercontrolFieldFull1Mask  = 0x80000000
)

// GetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp5outbuffercontrolType) GetFull1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp5outbuffercontrolFieldFull1Mask) != 0
}

// SetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp5outbuffercontrolType) SetFull1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp5outbuffercontrolFieldFull1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp5outbuffercontrolFieldFull1Mask)
	}
}

// RegisterEp6inbuffercontrolType Buffer control for both buffers of an endpoint. Fields ending in a _1 are for buffer 1. Fields ending in a _0 are for buffer 0. Buffer 1 controls are only valid if the endpoint is in double buffered mode.
type RegisterEp6inbuffercontrolType uint32

func (r *RegisterEp6inbuffercontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp6inbuffercontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp6inbuffercontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp6inbuffercontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp6inbuffercontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp6inbuffercontrolFieldLength0Shift = 0
	RegisterEp6inbuffercontrolFieldLength0Mask  = 0x3ff
)

// GetLength0 The length of the data in buffer 0.
func (r *RegisterEp6inbuffercontrolType) GetLength0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp6inbuffercontrolFieldLength0Mask) >> RegisterEp6inbuffercontrolFieldLength0Shift)
}

// SetLength0 The length of the data in buffer 0.
func (r *RegisterEp6inbuffercontrolType) SetLength0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp6inbuffercontrolFieldLength0Mask)|(uint32(value)<<RegisterEp6inbuffercontrolFieldLength0Shift))
}

const (
	RegisterEp6inbuffercontrolFieldAvailable0Shift = 10
	RegisterEp6inbuffercontrolFieldAvailable0Mask  = 0x400
)

// GetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp6inbuffercontrolType) GetAvailable0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp6inbuffercontrolFieldAvailable0Mask) != 0
}

// SetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp6inbuffercontrolType) SetAvailable0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp6inbuffercontrolFieldAvailable0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp6inbuffercontrolFieldAvailable0Mask)
	}
}

const (
	RegisterEp6inbuffercontrolFieldStallShift = 11
	RegisterEp6inbuffercontrolFieldStallMask  = 0x800
)

// GetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp6inbuffercontrolType) GetStall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp6inbuffercontrolFieldStallMask) != 0
}

// SetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp6inbuffercontrolType) SetStall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp6inbuffercontrolFieldStallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp6inbuffercontrolFieldStallMask)
	}
}

const (
	RegisterEp6inbuffercontrolFieldResetShift = 12
	RegisterEp6inbuffercontrolFieldResetMask  = 0x1000
)

// GetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp6inbuffercontrolType) GetReset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp6inbuffercontrolFieldResetMask) != 0
}

// SetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp6inbuffercontrolType) SetReset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp6inbuffercontrolFieldResetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp6inbuffercontrolFieldResetMask)
	}
}

const (
	RegisterEp6inbuffercontrolFieldPid0Shift = 13
	RegisterEp6inbuffercontrolFieldPid0Mask  = 0x2000
)

// GetPid0 The data pid of buffer 0.
func (r *RegisterEp6inbuffercontrolType) GetPid0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp6inbuffercontrolFieldPid0Mask) != 0
}

// SetPid0 The data pid of buffer 0.
func (r *RegisterEp6inbuffercontrolType) SetPid0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp6inbuffercontrolFieldPid0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp6inbuffercontrolFieldPid0Mask)
	}
}

const (
	RegisterEp6inbuffercontrolFieldLast0Shift = 14
	RegisterEp6inbuffercontrolFieldLast0Mask  = 0x4000
)

// GetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp6inbuffercontrolType) GetLast0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp6inbuffercontrolFieldLast0Mask) != 0
}

// SetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp6inbuffercontrolType) SetLast0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp6inbuffercontrolFieldLast0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp6inbuffercontrolFieldLast0Mask)
	}
}

const (
	RegisterEp6inbuffercontrolFieldFull0Shift = 15
	RegisterEp6inbuffercontrolFieldFull0Mask  = 0x8000
)

// GetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp6inbuffercontrolType) GetFull0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp6inbuffercontrolFieldFull0Mask) != 0
}

// SetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp6inbuffercontrolType) SetFull0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp6inbuffercontrolFieldFull0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp6inbuffercontrolFieldFull0Mask)
	}
}

const (
	RegisterEp6inbuffercontrolFieldLength1Shift = 16
	RegisterEp6inbuffercontrolFieldLength1Mask  = 0x3ff0000
)

// GetLength1 The length of the data in buffer 1.
func (r *RegisterEp6inbuffercontrolType) GetLength1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp6inbuffercontrolFieldLength1Mask) >> RegisterEp6inbuffercontrolFieldLength1Shift)
}

// SetLength1 The length of the data in buffer 1.
func (r *RegisterEp6inbuffercontrolType) SetLength1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp6inbuffercontrolFieldLength1Mask)|(uint32(value)<<RegisterEp6inbuffercontrolFieldLength1Shift))
}

const (
	RegisterEp6inbuffercontrolFieldAvailable1Shift = 26
	RegisterEp6inbuffercontrolFieldAvailable1Mask  = 0x4000000
)

// GetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp6inbuffercontrolType) GetAvailable1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp6inbuffercontrolFieldAvailable1Mask) != 0
}

// SetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp6inbuffercontrolType) SetAvailable1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp6inbuffercontrolFieldAvailable1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp6inbuffercontrolFieldAvailable1Mask)
	}
}

type RegisterEp6inbuffercontrolFieldDouble_buffer_iso_offsetEnumType uint8

const (
	RegisterEp6inbuffercontrolFieldDoublebufferisooffsetEnum128  RegisterEp6inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x0
	RegisterEp6inbuffercontrolFieldDoublebufferisooffsetEnum256  RegisterEp6inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x1
	RegisterEp6inbuffercontrolFieldDoublebufferisooffsetEnum512  RegisterEp6inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x2
	RegisterEp6inbuffercontrolFieldDoublebufferisooffsetEnum1024 RegisterEp6inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x3

	RegisterEp6inbuffercontrolFieldDoublebufferisooffsetShift = 27
	RegisterEp6inbuffercontrolFieldDoublebufferisooffsetMask  = 0x18000000
)

// GetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp6inbuffercontrolType) GetDoublebufferisooffset() RegisterEp6inbuffercontrolFieldDouble_buffer_iso_offsetEnumType {
	return RegisterEp6inbuffercontrolFieldDouble_buffer_iso_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp6inbuffercontrolFieldDoublebufferisooffsetMask) >> RegisterEp6inbuffercontrolFieldDoublebufferisooffsetShift)
}

// SetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp6inbuffercontrolType) SetDoublebufferisooffset(value RegisterEp6inbuffercontrolFieldDouble_buffer_iso_offsetEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp6inbuffercontrolFieldDoublebufferisooffsetMask)|(uint32(value)<<RegisterEp6inbuffercontrolFieldDoublebufferisooffsetShift))
}

const (
	RegisterEp6inbuffercontrolFieldPid1Shift = 29
	RegisterEp6inbuffercontrolFieldPid1Mask  = 0x20000000
)

// GetPid1 The data pid of buffer 1.
func (r *RegisterEp6inbuffercontrolType) GetPid1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp6inbuffercontrolFieldPid1Mask) != 0
}

// SetPid1 The data pid of buffer 1.
func (r *RegisterEp6inbuffercontrolType) SetPid1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp6inbuffercontrolFieldPid1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp6inbuffercontrolFieldPid1Mask)
	}
}

const (
	RegisterEp6inbuffercontrolFieldLast1Shift = 30
	RegisterEp6inbuffercontrolFieldLast1Mask  = 0x40000000
)

// GetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp6inbuffercontrolType) GetLast1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp6inbuffercontrolFieldLast1Mask) != 0
}

// SetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp6inbuffercontrolType) SetLast1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp6inbuffercontrolFieldLast1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp6inbuffercontrolFieldLast1Mask)
	}
}

const (
	RegisterEp6inbuffercontrolFieldFull1Shift = 31
	RegisterEp6inbuffercontrolFieldFull1Mask  = 0x80000000
)

// GetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp6inbuffercontrolType) GetFull1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp6inbuffercontrolFieldFull1Mask) != 0
}

// SetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp6inbuffercontrolType) SetFull1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp6inbuffercontrolFieldFull1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp6inbuffercontrolFieldFull1Mask)
	}
}

// RegisterEp6outbuffercontrolType Buffer control for both buffers of an endpoint. Fields ending in a _1 are for buffer 1. Fields ending in a _0 are for buffer 0. Buffer 1 controls are only valid if the endpoint is in double buffered mode.
type RegisterEp6outbuffercontrolType uint32

func (r *RegisterEp6outbuffercontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp6outbuffercontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp6outbuffercontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp6outbuffercontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp6outbuffercontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp6outbuffercontrolFieldLength0Shift = 0
	RegisterEp6outbuffercontrolFieldLength0Mask  = 0x3ff
)

// GetLength0 The length of the data in buffer 0.
func (r *RegisterEp6outbuffercontrolType) GetLength0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp6outbuffercontrolFieldLength0Mask) >> RegisterEp6outbuffercontrolFieldLength0Shift)
}

// SetLength0 The length of the data in buffer 0.
func (r *RegisterEp6outbuffercontrolType) SetLength0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp6outbuffercontrolFieldLength0Mask)|(uint32(value)<<RegisterEp6outbuffercontrolFieldLength0Shift))
}

const (
	RegisterEp6outbuffercontrolFieldAvailable0Shift = 10
	RegisterEp6outbuffercontrolFieldAvailable0Mask  = 0x400
)

// GetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp6outbuffercontrolType) GetAvailable0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp6outbuffercontrolFieldAvailable0Mask) != 0
}

// SetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp6outbuffercontrolType) SetAvailable0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp6outbuffercontrolFieldAvailable0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp6outbuffercontrolFieldAvailable0Mask)
	}
}

const (
	RegisterEp6outbuffercontrolFieldStallShift = 11
	RegisterEp6outbuffercontrolFieldStallMask  = 0x800
)

// GetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp6outbuffercontrolType) GetStall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp6outbuffercontrolFieldStallMask) != 0
}

// SetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp6outbuffercontrolType) SetStall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp6outbuffercontrolFieldStallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp6outbuffercontrolFieldStallMask)
	}
}

const (
	RegisterEp6outbuffercontrolFieldResetShift = 12
	RegisterEp6outbuffercontrolFieldResetMask  = 0x1000
)

// GetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp6outbuffercontrolType) GetReset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp6outbuffercontrolFieldResetMask) != 0
}

// SetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp6outbuffercontrolType) SetReset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp6outbuffercontrolFieldResetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp6outbuffercontrolFieldResetMask)
	}
}

const (
	RegisterEp6outbuffercontrolFieldPid0Shift = 13
	RegisterEp6outbuffercontrolFieldPid0Mask  = 0x2000
)

// GetPid0 The data pid of buffer 0.
func (r *RegisterEp6outbuffercontrolType) GetPid0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp6outbuffercontrolFieldPid0Mask) != 0
}

// SetPid0 The data pid of buffer 0.
func (r *RegisterEp6outbuffercontrolType) SetPid0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp6outbuffercontrolFieldPid0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp6outbuffercontrolFieldPid0Mask)
	}
}

const (
	RegisterEp6outbuffercontrolFieldLast0Shift = 14
	RegisterEp6outbuffercontrolFieldLast0Mask  = 0x4000
)

// GetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp6outbuffercontrolType) GetLast0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp6outbuffercontrolFieldLast0Mask) != 0
}

// SetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp6outbuffercontrolType) SetLast0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp6outbuffercontrolFieldLast0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp6outbuffercontrolFieldLast0Mask)
	}
}

const (
	RegisterEp6outbuffercontrolFieldFull0Shift = 15
	RegisterEp6outbuffercontrolFieldFull0Mask  = 0x8000
)

// GetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp6outbuffercontrolType) GetFull0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp6outbuffercontrolFieldFull0Mask) != 0
}

// SetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp6outbuffercontrolType) SetFull0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp6outbuffercontrolFieldFull0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp6outbuffercontrolFieldFull0Mask)
	}
}

const (
	RegisterEp6outbuffercontrolFieldLength1Shift = 16
	RegisterEp6outbuffercontrolFieldLength1Mask  = 0x3ff0000
)

// GetLength1 The length of the data in buffer 1.
func (r *RegisterEp6outbuffercontrolType) GetLength1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp6outbuffercontrolFieldLength1Mask) >> RegisterEp6outbuffercontrolFieldLength1Shift)
}

// SetLength1 The length of the data in buffer 1.
func (r *RegisterEp6outbuffercontrolType) SetLength1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp6outbuffercontrolFieldLength1Mask)|(uint32(value)<<RegisterEp6outbuffercontrolFieldLength1Shift))
}

const (
	RegisterEp6outbuffercontrolFieldAvailable1Shift = 26
	RegisterEp6outbuffercontrolFieldAvailable1Mask  = 0x4000000
)

// GetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp6outbuffercontrolType) GetAvailable1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp6outbuffercontrolFieldAvailable1Mask) != 0
}

// SetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp6outbuffercontrolType) SetAvailable1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp6outbuffercontrolFieldAvailable1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp6outbuffercontrolFieldAvailable1Mask)
	}
}

type RegisterEp6outbuffercontrolFieldDouble_buffer_iso_offsetEnumType uint8

const (
	RegisterEp6outbuffercontrolFieldDoublebufferisooffsetEnum128  RegisterEp6outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x0
	RegisterEp6outbuffercontrolFieldDoublebufferisooffsetEnum256  RegisterEp6outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x1
	RegisterEp6outbuffercontrolFieldDoublebufferisooffsetEnum512  RegisterEp6outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x2
	RegisterEp6outbuffercontrolFieldDoublebufferisooffsetEnum1024 RegisterEp6outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x3

	RegisterEp6outbuffercontrolFieldDoublebufferisooffsetShift = 27
	RegisterEp6outbuffercontrolFieldDoublebufferisooffsetMask  = 0x18000000
)

// GetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp6outbuffercontrolType) GetDoublebufferisooffset() RegisterEp6outbuffercontrolFieldDouble_buffer_iso_offsetEnumType {
	return RegisterEp6outbuffercontrolFieldDouble_buffer_iso_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp6outbuffercontrolFieldDoublebufferisooffsetMask) >> RegisterEp6outbuffercontrolFieldDoublebufferisooffsetShift)
}

// SetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp6outbuffercontrolType) SetDoublebufferisooffset(value RegisterEp6outbuffercontrolFieldDouble_buffer_iso_offsetEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp6outbuffercontrolFieldDoublebufferisooffsetMask)|(uint32(value)<<RegisterEp6outbuffercontrolFieldDoublebufferisooffsetShift))
}

const (
	RegisterEp6outbuffercontrolFieldPid1Shift = 29
	RegisterEp6outbuffercontrolFieldPid1Mask  = 0x20000000
)

// GetPid1 The data pid of buffer 1.
func (r *RegisterEp6outbuffercontrolType) GetPid1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp6outbuffercontrolFieldPid1Mask) != 0
}

// SetPid1 The data pid of buffer 1.
func (r *RegisterEp6outbuffercontrolType) SetPid1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp6outbuffercontrolFieldPid1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp6outbuffercontrolFieldPid1Mask)
	}
}

const (
	RegisterEp6outbuffercontrolFieldLast1Shift = 30
	RegisterEp6outbuffercontrolFieldLast1Mask  = 0x40000000
)

// GetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp6outbuffercontrolType) GetLast1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp6outbuffercontrolFieldLast1Mask) != 0
}

// SetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp6outbuffercontrolType) SetLast1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp6outbuffercontrolFieldLast1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp6outbuffercontrolFieldLast1Mask)
	}
}

const (
	RegisterEp6outbuffercontrolFieldFull1Shift = 31
	RegisterEp6outbuffercontrolFieldFull1Mask  = 0x80000000
)

// GetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp6outbuffercontrolType) GetFull1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp6outbuffercontrolFieldFull1Mask) != 0
}

// SetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp6outbuffercontrolType) SetFull1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp6outbuffercontrolFieldFull1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp6outbuffercontrolFieldFull1Mask)
	}
}

// RegisterEp7inbuffercontrolType Buffer control for both buffers of an endpoint. Fields ending in a _1 are for buffer 1. Fields ending in a _0 are for buffer 0. Buffer 1 controls are only valid if the endpoint is in double buffered mode.
type RegisterEp7inbuffercontrolType uint32

func (r *RegisterEp7inbuffercontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp7inbuffercontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp7inbuffercontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp7inbuffercontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp7inbuffercontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp7inbuffercontrolFieldLength0Shift = 0
	RegisterEp7inbuffercontrolFieldLength0Mask  = 0x3ff
)

// GetLength0 The length of the data in buffer 0.
func (r *RegisterEp7inbuffercontrolType) GetLength0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp7inbuffercontrolFieldLength0Mask) >> RegisterEp7inbuffercontrolFieldLength0Shift)
}

// SetLength0 The length of the data in buffer 0.
func (r *RegisterEp7inbuffercontrolType) SetLength0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp7inbuffercontrolFieldLength0Mask)|(uint32(value)<<RegisterEp7inbuffercontrolFieldLength0Shift))
}

const (
	RegisterEp7inbuffercontrolFieldAvailable0Shift = 10
	RegisterEp7inbuffercontrolFieldAvailable0Mask  = 0x400
)

// GetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp7inbuffercontrolType) GetAvailable0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp7inbuffercontrolFieldAvailable0Mask) != 0
}

// SetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp7inbuffercontrolType) SetAvailable0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp7inbuffercontrolFieldAvailable0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp7inbuffercontrolFieldAvailable0Mask)
	}
}

const (
	RegisterEp7inbuffercontrolFieldStallShift = 11
	RegisterEp7inbuffercontrolFieldStallMask  = 0x800
)

// GetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp7inbuffercontrolType) GetStall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp7inbuffercontrolFieldStallMask) != 0
}

// SetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp7inbuffercontrolType) SetStall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp7inbuffercontrolFieldStallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp7inbuffercontrolFieldStallMask)
	}
}

const (
	RegisterEp7inbuffercontrolFieldResetShift = 12
	RegisterEp7inbuffercontrolFieldResetMask  = 0x1000
)

// GetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp7inbuffercontrolType) GetReset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp7inbuffercontrolFieldResetMask) != 0
}

// SetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp7inbuffercontrolType) SetReset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp7inbuffercontrolFieldResetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp7inbuffercontrolFieldResetMask)
	}
}

const (
	RegisterEp7inbuffercontrolFieldPid0Shift = 13
	RegisterEp7inbuffercontrolFieldPid0Mask  = 0x2000
)

// GetPid0 The data pid of buffer 0.
func (r *RegisterEp7inbuffercontrolType) GetPid0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp7inbuffercontrolFieldPid0Mask) != 0
}

// SetPid0 The data pid of buffer 0.
func (r *RegisterEp7inbuffercontrolType) SetPid0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp7inbuffercontrolFieldPid0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp7inbuffercontrolFieldPid0Mask)
	}
}

const (
	RegisterEp7inbuffercontrolFieldLast0Shift = 14
	RegisterEp7inbuffercontrolFieldLast0Mask  = 0x4000
)

// GetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp7inbuffercontrolType) GetLast0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp7inbuffercontrolFieldLast0Mask) != 0
}

// SetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp7inbuffercontrolType) SetLast0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp7inbuffercontrolFieldLast0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp7inbuffercontrolFieldLast0Mask)
	}
}

const (
	RegisterEp7inbuffercontrolFieldFull0Shift = 15
	RegisterEp7inbuffercontrolFieldFull0Mask  = 0x8000
)

// GetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp7inbuffercontrolType) GetFull0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp7inbuffercontrolFieldFull0Mask) != 0
}

// SetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp7inbuffercontrolType) SetFull0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp7inbuffercontrolFieldFull0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp7inbuffercontrolFieldFull0Mask)
	}
}

const (
	RegisterEp7inbuffercontrolFieldLength1Shift = 16
	RegisterEp7inbuffercontrolFieldLength1Mask  = 0x3ff0000
)

// GetLength1 The length of the data in buffer 1.
func (r *RegisterEp7inbuffercontrolType) GetLength1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp7inbuffercontrolFieldLength1Mask) >> RegisterEp7inbuffercontrolFieldLength1Shift)
}

// SetLength1 The length of the data in buffer 1.
func (r *RegisterEp7inbuffercontrolType) SetLength1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp7inbuffercontrolFieldLength1Mask)|(uint32(value)<<RegisterEp7inbuffercontrolFieldLength1Shift))
}

const (
	RegisterEp7inbuffercontrolFieldAvailable1Shift = 26
	RegisterEp7inbuffercontrolFieldAvailable1Mask  = 0x4000000
)

// GetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp7inbuffercontrolType) GetAvailable1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp7inbuffercontrolFieldAvailable1Mask) != 0
}

// SetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp7inbuffercontrolType) SetAvailable1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp7inbuffercontrolFieldAvailable1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp7inbuffercontrolFieldAvailable1Mask)
	}
}

type RegisterEp7inbuffercontrolFieldDouble_buffer_iso_offsetEnumType uint8

const (
	RegisterEp7inbuffercontrolFieldDoublebufferisooffsetEnum128  RegisterEp7inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x0
	RegisterEp7inbuffercontrolFieldDoublebufferisooffsetEnum256  RegisterEp7inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x1
	RegisterEp7inbuffercontrolFieldDoublebufferisooffsetEnum512  RegisterEp7inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x2
	RegisterEp7inbuffercontrolFieldDoublebufferisooffsetEnum1024 RegisterEp7inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x3

	RegisterEp7inbuffercontrolFieldDoublebufferisooffsetShift = 27
	RegisterEp7inbuffercontrolFieldDoublebufferisooffsetMask  = 0x18000000
)

// GetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp7inbuffercontrolType) GetDoublebufferisooffset() RegisterEp7inbuffercontrolFieldDouble_buffer_iso_offsetEnumType {
	return RegisterEp7inbuffercontrolFieldDouble_buffer_iso_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp7inbuffercontrolFieldDoublebufferisooffsetMask) >> RegisterEp7inbuffercontrolFieldDoublebufferisooffsetShift)
}

// SetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp7inbuffercontrolType) SetDoublebufferisooffset(value RegisterEp7inbuffercontrolFieldDouble_buffer_iso_offsetEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp7inbuffercontrolFieldDoublebufferisooffsetMask)|(uint32(value)<<RegisterEp7inbuffercontrolFieldDoublebufferisooffsetShift))
}

const (
	RegisterEp7inbuffercontrolFieldPid1Shift = 29
	RegisterEp7inbuffercontrolFieldPid1Mask  = 0x20000000
)

// GetPid1 The data pid of buffer 1.
func (r *RegisterEp7inbuffercontrolType) GetPid1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp7inbuffercontrolFieldPid1Mask) != 0
}

// SetPid1 The data pid of buffer 1.
func (r *RegisterEp7inbuffercontrolType) SetPid1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp7inbuffercontrolFieldPid1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp7inbuffercontrolFieldPid1Mask)
	}
}

const (
	RegisterEp7inbuffercontrolFieldLast1Shift = 30
	RegisterEp7inbuffercontrolFieldLast1Mask  = 0x40000000
)

// GetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp7inbuffercontrolType) GetLast1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp7inbuffercontrolFieldLast1Mask) != 0
}

// SetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp7inbuffercontrolType) SetLast1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp7inbuffercontrolFieldLast1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp7inbuffercontrolFieldLast1Mask)
	}
}

const (
	RegisterEp7inbuffercontrolFieldFull1Shift = 31
	RegisterEp7inbuffercontrolFieldFull1Mask  = 0x80000000
)

// GetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp7inbuffercontrolType) GetFull1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp7inbuffercontrolFieldFull1Mask) != 0
}

// SetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp7inbuffercontrolType) SetFull1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp7inbuffercontrolFieldFull1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp7inbuffercontrolFieldFull1Mask)
	}
}

// RegisterEp7outbuffercontrolType Buffer control for both buffers of an endpoint. Fields ending in a _1 are for buffer 1. Fields ending in a _0 are for buffer 0. Buffer 1 controls are only valid if the endpoint is in double buffered mode.
type RegisterEp7outbuffercontrolType uint32

func (r *RegisterEp7outbuffercontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp7outbuffercontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp7outbuffercontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp7outbuffercontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp7outbuffercontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp7outbuffercontrolFieldLength0Shift = 0
	RegisterEp7outbuffercontrolFieldLength0Mask  = 0x3ff
)

// GetLength0 The length of the data in buffer 0.
func (r *RegisterEp7outbuffercontrolType) GetLength0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp7outbuffercontrolFieldLength0Mask) >> RegisterEp7outbuffercontrolFieldLength0Shift)
}

// SetLength0 The length of the data in buffer 0.
func (r *RegisterEp7outbuffercontrolType) SetLength0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp7outbuffercontrolFieldLength0Mask)|(uint32(value)<<RegisterEp7outbuffercontrolFieldLength0Shift))
}

const (
	RegisterEp7outbuffercontrolFieldAvailable0Shift = 10
	RegisterEp7outbuffercontrolFieldAvailable0Mask  = 0x400
)

// GetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp7outbuffercontrolType) GetAvailable0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp7outbuffercontrolFieldAvailable0Mask) != 0
}

// SetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp7outbuffercontrolType) SetAvailable0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp7outbuffercontrolFieldAvailable0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp7outbuffercontrolFieldAvailable0Mask)
	}
}

const (
	RegisterEp7outbuffercontrolFieldStallShift = 11
	RegisterEp7outbuffercontrolFieldStallMask  = 0x800
)

// GetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp7outbuffercontrolType) GetStall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp7outbuffercontrolFieldStallMask) != 0
}

// SetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp7outbuffercontrolType) SetStall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp7outbuffercontrolFieldStallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp7outbuffercontrolFieldStallMask)
	}
}

const (
	RegisterEp7outbuffercontrolFieldResetShift = 12
	RegisterEp7outbuffercontrolFieldResetMask  = 0x1000
)

// GetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp7outbuffercontrolType) GetReset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp7outbuffercontrolFieldResetMask) != 0
}

// SetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp7outbuffercontrolType) SetReset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp7outbuffercontrolFieldResetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp7outbuffercontrolFieldResetMask)
	}
}

const (
	RegisterEp7outbuffercontrolFieldPid0Shift = 13
	RegisterEp7outbuffercontrolFieldPid0Mask  = 0x2000
)

// GetPid0 The data pid of buffer 0.
func (r *RegisterEp7outbuffercontrolType) GetPid0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp7outbuffercontrolFieldPid0Mask) != 0
}

// SetPid0 The data pid of buffer 0.
func (r *RegisterEp7outbuffercontrolType) SetPid0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp7outbuffercontrolFieldPid0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp7outbuffercontrolFieldPid0Mask)
	}
}

const (
	RegisterEp7outbuffercontrolFieldLast0Shift = 14
	RegisterEp7outbuffercontrolFieldLast0Mask  = 0x4000
)

// GetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp7outbuffercontrolType) GetLast0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp7outbuffercontrolFieldLast0Mask) != 0
}

// SetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp7outbuffercontrolType) SetLast0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp7outbuffercontrolFieldLast0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp7outbuffercontrolFieldLast0Mask)
	}
}

const (
	RegisterEp7outbuffercontrolFieldFull0Shift = 15
	RegisterEp7outbuffercontrolFieldFull0Mask  = 0x8000
)

// GetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp7outbuffercontrolType) GetFull0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp7outbuffercontrolFieldFull0Mask) != 0
}

// SetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp7outbuffercontrolType) SetFull0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp7outbuffercontrolFieldFull0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp7outbuffercontrolFieldFull0Mask)
	}
}

const (
	RegisterEp7outbuffercontrolFieldLength1Shift = 16
	RegisterEp7outbuffercontrolFieldLength1Mask  = 0x3ff0000
)

// GetLength1 The length of the data in buffer 1.
func (r *RegisterEp7outbuffercontrolType) GetLength1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp7outbuffercontrolFieldLength1Mask) >> RegisterEp7outbuffercontrolFieldLength1Shift)
}

// SetLength1 The length of the data in buffer 1.
func (r *RegisterEp7outbuffercontrolType) SetLength1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp7outbuffercontrolFieldLength1Mask)|(uint32(value)<<RegisterEp7outbuffercontrolFieldLength1Shift))
}

const (
	RegisterEp7outbuffercontrolFieldAvailable1Shift = 26
	RegisterEp7outbuffercontrolFieldAvailable1Mask  = 0x4000000
)

// GetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp7outbuffercontrolType) GetAvailable1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp7outbuffercontrolFieldAvailable1Mask) != 0
}

// SetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp7outbuffercontrolType) SetAvailable1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp7outbuffercontrolFieldAvailable1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp7outbuffercontrolFieldAvailable1Mask)
	}
}

type RegisterEp7outbuffercontrolFieldDouble_buffer_iso_offsetEnumType uint8

const (
	RegisterEp7outbuffercontrolFieldDoublebufferisooffsetEnum128  RegisterEp7outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x0
	RegisterEp7outbuffercontrolFieldDoublebufferisooffsetEnum256  RegisterEp7outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x1
	RegisterEp7outbuffercontrolFieldDoublebufferisooffsetEnum512  RegisterEp7outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x2
	RegisterEp7outbuffercontrolFieldDoublebufferisooffsetEnum1024 RegisterEp7outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x3

	RegisterEp7outbuffercontrolFieldDoublebufferisooffsetShift = 27
	RegisterEp7outbuffercontrolFieldDoublebufferisooffsetMask  = 0x18000000
)

// GetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp7outbuffercontrolType) GetDoublebufferisooffset() RegisterEp7outbuffercontrolFieldDouble_buffer_iso_offsetEnumType {
	return RegisterEp7outbuffercontrolFieldDouble_buffer_iso_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp7outbuffercontrolFieldDoublebufferisooffsetMask) >> RegisterEp7outbuffercontrolFieldDoublebufferisooffsetShift)
}

// SetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp7outbuffercontrolType) SetDoublebufferisooffset(value RegisterEp7outbuffercontrolFieldDouble_buffer_iso_offsetEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp7outbuffercontrolFieldDoublebufferisooffsetMask)|(uint32(value)<<RegisterEp7outbuffercontrolFieldDoublebufferisooffsetShift))
}

const (
	RegisterEp7outbuffercontrolFieldPid1Shift = 29
	RegisterEp7outbuffercontrolFieldPid1Mask  = 0x20000000
)

// GetPid1 The data pid of buffer 1.
func (r *RegisterEp7outbuffercontrolType) GetPid1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp7outbuffercontrolFieldPid1Mask) != 0
}

// SetPid1 The data pid of buffer 1.
func (r *RegisterEp7outbuffercontrolType) SetPid1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp7outbuffercontrolFieldPid1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp7outbuffercontrolFieldPid1Mask)
	}
}

const (
	RegisterEp7outbuffercontrolFieldLast1Shift = 30
	RegisterEp7outbuffercontrolFieldLast1Mask  = 0x40000000
)

// GetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp7outbuffercontrolType) GetLast1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp7outbuffercontrolFieldLast1Mask) != 0
}

// SetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp7outbuffercontrolType) SetLast1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp7outbuffercontrolFieldLast1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp7outbuffercontrolFieldLast1Mask)
	}
}

const (
	RegisterEp7outbuffercontrolFieldFull1Shift = 31
	RegisterEp7outbuffercontrolFieldFull1Mask  = 0x80000000
)

// GetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp7outbuffercontrolType) GetFull1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp7outbuffercontrolFieldFull1Mask) != 0
}

// SetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp7outbuffercontrolType) SetFull1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp7outbuffercontrolFieldFull1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp7outbuffercontrolFieldFull1Mask)
	}
}

// RegisterEp8inbuffercontrolType Buffer control for both buffers of an endpoint. Fields ending in a _1 are for buffer 1. Fields ending in a _0 are for buffer 0. Buffer 1 controls are only valid if the endpoint is in double buffered mode.
type RegisterEp8inbuffercontrolType uint32

func (r *RegisterEp8inbuffercontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp8inbuffercontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp8inbuffercontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp8inbuffercontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp8inbuffercontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp8inbuffercontrolFieldLength0Shift = 0
	RegisterEp8inbuffercontrolFieldLength0Mask  = 0x3ff
)

// GetLength0 The length of the data in buffer 0.
func (r *RegisterEp8inbuffercontrolType) GetLength0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp8inbuffercontrolFieldLength0Mask) >> RegisterEp8inbuffercontrolFieldLength0Shift)
}

// SetLength0 The length of the data in buffer 0.
func (r *RegisterEp8inbuffercontrolType) SetLength0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp8inbuffercontrolFieldLength0Mask)|(uint32(value)<<RegisterEp8inbuffercontrolFieldLength0Shift))
}

const (
	RegisterEp8inbuffercontrolFieldAvailable0Shift = 10
	RegisterEp8inbuffercontrolFieldAvailable0Mask  = 0x400
)

// GetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp8inbuffercontrolType) GetAvailable0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp8inbuffercontrolFieldAvailable0Mask) != 0
}

// SetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp8inbuffercontrolType) SetAvailable0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp8inbuffercontrolFieldAvailable0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp8inbuffercontrolFieldAvailable0Mask)
	}
}

const (
	RegisterEp8inbuffercontrolFieldStallShift = 11
	RegisterEp8inbuffercontrolFieldStallMask  = 0x800
)

// GetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp8inbuffercontrolType) GetStall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp8inbuffercontrolFieldStallMask) != 0
}

// SetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp8inbuffercontrolType) SetStall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp8inbuffercontrolFieldStallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp8inbuffercontrolFieldStallMask)
	}
}

const (
	RegisterEp8inbuffercontrolFieldResetShift = 12
	RegisterEp8inbuffercontrolFieldResetMask  = 0x1000
)

// GetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp8inbuffercontrolType) GetReset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp8inbuffercontrolFieldResetMask) != 0
}

// SetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp8inbuffercontrolType) SetReset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp8inbuffercontrolFieldResetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp8inbuffercontrolFieldResetMask)
	}
}

const (
	RegisterEp8inbuffercontrolFieldPid0Shift = 13
	RegisterEp8inbuffercontrolFieldPid0Mask  = 0x2000
)

// GetPid0 The data pid of buffer 0.
func (r *RegisterEp8inbuffercontrolType) GetPid0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp8inbuffercontrolFieldPid0Mask) != 0
}

// SetPid0 The data pid of buffer 0.
func (r *RegisterEp8inbuffercontrolType) SetPid0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp8inbuffercontrolFieldPid0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp8inbuffercontrolFieldPid0Mask)
	}
}

const (
	RegisterEp8inbuffercontrolFieldLast0Shift = 14
	RegisterEp8inbuffercontrolFieldLast0Mask  = 0x4000
)

// GetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp8inbuffercontrolType) GetLast0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp8inbuffercontrolFieldLast0Mask) != 0
}

// SetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp8inbuffercontrolType) SetLast0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp8inbuffercontrolFieldLast0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp8inbuffercontrolFieldLast0Mask)
	}
}

const (
	RegisterEp8inbuffercontrolFieldFull0Shift = 15
	RegisterEp8inbuffercontrolFieldFull0Mask  = 0x8000
)

// GetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp8inbuffercontrolType) GetFull0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp8inbuffercontrolFieldFull0Mask) != 0
}

// SetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp8inbuffercontrolType) SetFull0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp8inbuffercontrolFieldFull0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp8inbuffercontrolFieldFull0Mask)
	}
}

const (
	RegisterEp8inbuffercontrolFieldLength1Shift = 16
	RegisterEp8inbuffercontrolFieldLength1Mask  = 0x3ff0000
)

// GetLength1 The length of the data in buffer 1.
func (r *RegisterEp8inbuffercontrolType) GetLength1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp8inbuffercontrolFieldLength1Mask) >> RegisterEp8inbuffercontrolFieldLength1Shift)
}

// SetLength1 The length of the data in buffer 1.
func (r *RegisterEp8inbuffercontrolType) SetLength1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp8inbuffercontrolFieldLength1Mask)|(uint32(value)<<RegisterEp8inbuffercontrolFieldLength1Shift))
}

const (
	RegisterEp8inbuffercontrolFieldAvailable1Shift = 26
	RegisterEp8inbuffercontrolFieldAvailable1Mask  = 0x4000000
)

// GetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp8inbuffercontrolType) GetAvailable1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp8inbuffercontrolFieldAvailable1Mask) != 0
}

// SetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp8inbuffercontrolType) SetAvailable1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp8inbuffercontrolFieldAvailable1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp8inbuffercontrolFieldAvailable1Mask)
	}
}

type RegisterEp8inbuffercontrolFieldDouble_buffer_iso_offsetEnumType uint8

const (
	RegisterEp8inbuffercontrolFieldDoublebufferisooffsetEnum128  RegisterEp8inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x0
	RegisterEp8inbuffercontrolFieldDoublebufferisooffsetEnum256  RegisterEp8inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x1
	RegisterEp8inbuffercontrolFieldDoublebufferisooffsetEnum512  RegisterEp8inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x2
	RegisterEp8inbuffercontrolFieldDoublebufferisooffsetEnum1024 RegisterEp8inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x3

	RegisterEp8inbuffercontrolFieldDoublebufferisooffsetShift = 27
	RegisterEp8inbuffercontrolFieldDoublebufferisooffsetMask  = 0x18000000
)

// GetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp8inbuffercontrolType) GetDoublebufferisooffset() RegisterEp8inbuffercontrolFieldDouble_buffer_iso_offsetEnumType {
	return RegisterEp8inbuffercontrolFieldDouble_buffer_iso_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp8inbuffercontrolFieldDoublebufferisooffsetMask) >> RegisterEp8inbuffercontrolFieldDoublebufferisooffsetShift)
}

// SetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp8inbuffercontrolType) SetDoublebufferisooffset(value RegisterEp8inbuffercontrolFieldDouble_buffer_iso_offsetEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp8inbuffercontrolFieldDoublebufferisooffsetMask)|(uint32(value)<<RegisterEp8inbuffercontrolFieldDoublebufferisooffsetShift))
}

const (
	RegisterEp8inbuffercontrolFieldPid1Shift = 29
	RegisterEp8inbuffercontrolFieldPid1Mask  = 0x20000000
)

// GetPid1 The data pid of buffer 1.
func (r *RegisterEp8inbuffercontrolType) GetPid1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp8inbuffercontrolFieldPid1Mask) != 0
}

// SetPid1 The data pid of buffer 1.
func (r *RegisterEp8inbuffercontrolType) SetPid1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp8inbuffercontrolFieldPid1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp8inbuffercontrolFieldPid1Mask)
	}
}

const (
	RegisterEp8inbuffercontrolFieldLast1Shift = 30
	RegisterEp8inbuffercontrolFieldLast1Mask  = 0x40000000
)

// GetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp8inbuffercontrolType) GetLast1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp8inbuffercontrolFieldLast1Mask) != 0
}

// SetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp8inbuffercontrolType) SetLast1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp8inbuffercontrolFieldLast1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp8inbuffercontrolFieldLast1Mask)
	}
}

const (
	RegisterEp8inbuffercontrolFieldFull1Shift = 31
	RegisterEp8inbuffercontrolFieldFull1Mask  = 0x80000000
)

// GetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp8inbuffercontrolType) GetFull1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp8inbuffercontrolFieldFull1Mask) != 0
}

// SetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp8inbuffercontrolType) SetFull1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp8inbuffercontrolFieldFull1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp8inbuffercontrolFieldFull1Mask)
	}
}

// RegisterEp8outbuffercontrolType Buffer control for both buffers of an endpoint. Fields ending in a _1 are for buffer 1. Fields ending in a _0 are for buffer 0. Buffer 1 controls are only valid if the endpoint is in double buffered mode.
type RegisterEp8outbuffercontrolType uint32

func (r *RegisterEp8outbuffercontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp8outbuffercontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp8outbuffercontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp8outbuffercontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp8outbuffercontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp8outbuffercontrolFieldLength0Shift = 0
	RegisterEp8outbuffercontrolFieldLength0Mask  = 0x3ff
)

// GetLength0 The length of the data in buffer 0.
func (r *RegisterEp8outbuffercontrolType) GetLength0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp8outbuffercontrolFieldLength0Mask) >> RegisterEp8outbuffercontrolFieldLength0Shift)
}

// SetLength0 The length of the data in buffer 0.
func (r *RegisterEp8outbuffercontrolType) SetLength0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp8outbuffercontrolFieldLength0Mask)|(uint32(value)<<RegisterEp8outbuffercontrolFieldLength0Shift))
}

const (
	RegisterEp8outbuffercontrolFieldAvailable0Shift = 10
	RegisterEp8outbuffercontrolFieldAvailable0Mask  = 0x400
)

// GetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp8outbuffercontrolType) GetAvailable0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp8outbuffercontrolFieldAvailable0Mask) != 0
}

// SetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp8outbuffercontrolType) SetAvailable0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp8outbuffercontrolFieldAvailable0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp8outbuffercontrolFieldAvailable0Mask)
	}
}

const (
	RegisterEp8outbuffercontrolFieldStallShift = 11
	RegisterEp8outbuffercontrolFieldStallMask  = 0x800
)

// GetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp8outbuffercontrolType) GetStall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp8outbuffercontrolFieldStallMask) != 0
}

// SetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp8outbuffercontrolType) SetStall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp8outbuffercontrolFieldStallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp8outbuffercontrolFieldStallMask)
	}
}

const (
	RegisterEp8outbuffercontrolFieldResetShift = 12
	RegisterEp8outbuffercontrolFieldResetMask  = 0x1000
)

// GetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp8outbuffercontrolType) GetReset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp8outbuffercontrolFieldResetMask) != 0
}

// SetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp8outbuffercontrolType) SetReset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp8outbuffercontrolFieldResetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp8outbuffercontrolFieldResetMask)
	}
}

const (
	RegisterEp8outbuffercontrolFieldPid0Shift = 13
	RegisterEp8outbuffercontrolFieldPid0Mask  = 0x2000
)

// GetPid0 The data pid of buffer 0.
func (r *RegisterEp8outbuffercontrolType) GetPid0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp8outbuffercontrolFieldPid0Mask) != 0
}

// SetPid0 The data pid of buffer 0.
func (r *RegisterEp8outbuffercontrolType) SetPid0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp8outbuffercontrolFieldPid0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp8outbuffercontrolFieldPid0Mask)
	}
}

const (
	RegisterEp8outbuffercontrolFieldLast0Shift = 14
	RegisterEp8outbuffercontrolFieldLast0Mask  = 0x4000
)

// GetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp8outbuffercontrolType) GetLast0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp8outbuffercontrolFieldLast0Mask) != 0
}

// SetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp8outbuffercontrolType) SetLast0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp8outbuffercontrolFieldLast0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp8outbuffercontrolFieldLast0Mask)
	}
}

const (
	RegisterEp8outbuffercontrolFieldFull0Shift = 15
	RegisterEp8outbuffercontrolFieldFull0Mask  = 0x8000
)

// GetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp8outbuffercontrolType) GetFull0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp8outbuffercontrolFieldFull0Mask) != 0
}

// SetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp8outbuffercontrolType) SetFull0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp8outbuffercontrolFieldFull0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp8outbuffercontrolFieldFull0Mask)
	}
}

const (
	RegisterEp8outbuffercontrolFieldLength1Shift = 16
	RegisterEp8outbuffercontrolFieldLength1Mask  = 0x3ff0000
)

// GetLength1 The length of the data in buffer 1.
func (r *RegisterEp8outbuffercontrolType) GetLength1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp8outbuffercontrolFieldLength1Mask) >> RegisterEp8outbuffercontrolFieldLength1Shift)
}

// SetLength1 The length of the data in buffer 1.
func (r *RegisterEp8outbuffercontrolType) SetLength1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp8outbuffercontrolFieldLength1Mask)|(uint32(value)<<RegisterEp8outbuffercontrolFieldLength1Shift))
}

const (
	RegisterEp8outbuffercontrolFieldAvailable1Shift = 26
	RegisterEp8outbuffercontrolFieldAvailable1Mask  = 0x4000000
)

// GetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp8outbuffercontrolType) GetAvailable1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp8outbuffercontrolFieldAvailable1Mask) != 0
}

// SetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp8outbuffercontrolType) SetAvailable1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp8outbuffercontrolFieldAvailable1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp8outbuffercontrolFieldAvailable1Mask)
	}
}

type RegisterEp8outbuffercontrolFieldDouble_buffer_iso_offsetEnumType uint8

const (
	RegisterEp8outbuffercontrolFieldDoublebufferisooffsetEnum128  RegisterEp8outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x0
	RegisterEp8outbuffercontrolFieldDoublebufferisooffsetEnum256  RegisterEp8outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x1
	RegisterEp8outbuffercontrolFieldDoublebufferisooffsetEnum512  RegisterEp8outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x2
	RegisterEp8outbuffercontrolFieldDoublebufferisooffsetEnum1024 RegisterEp8outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x3

	RegisterEp8outbuffercontrolFieldDoublebufferisooffsetShift = 27
	RegisterEp8outbuffercontrolFieldDoublebufferisooffsetMask  = 0x18000000
)

// GetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp8outbuffercontrolType) GetDoublebufferisooffset() RegisterEp8outbuffercontrolFieldDouble_buffer_iso_offsetEnumType {
	return RegisterEp8outbuffercontrolFieldDouble_buffer_iso_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp8outbuffercontrolFieldDoublebufferisooffsetMask) >> RegisterEp8outbuffercontrolFieldDoublebufferisooffsetShift)
}

// SetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp8outbuffercontrolType) SetDoublebufferisooffset(value RegisterEp8outbuffercontrolFieldDouble_buffer_iso_offsetEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp8outbuffercontrolFieldDoublebufferisooffsetMask)|(uint32(value)<<RegisterEp8outbuffercontrolFieldDoublebufferisooffsetShift))
}

const (
	RegisterEp8outbuffercontrolFieldPid1Shift = 29
	RegisterEp8outbuffercontrolFieldPid1Mask  = 0x20000000
)

// GetPid1 The data pid of buffer 1.
func (r *RegisterEp8outbuffercontrolType) GetPid1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp8outbuffercontrolFieldPid1Mask) != 0
}

// SetPid1 The data pid of buffer 1.
func (r *RegisterEp8outbuffercontrolType) SetPid1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp8outbuffercontrolFieldPid1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp8outbuffercontrolFieldPid1Mask)
	}
}

const (
	RegisterEp8outbuffercontrolFieldLast1Shift = 30
	RegisterEp8outbuffercontrolFieldLast1Mask  = 0x40000000
)

// GetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp8outbuffercontrolType) GetLast1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp8outbuffercontrolFieldLast1Mask) != 0
}

// SetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp8outbuffercontrolType) SetLast1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp8outbuffercontrolFieldLast1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp8outbuffercontrolFieldLast1Mask)
	}
}

const (
	RegisterEp8outbuffercontrolFieldFull1Shift = 31
	RegisterEp8outbuffercontrolFieldFull1Mask  = 0x80000000
)

// GetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp8outbuffercontrolType) GetFull1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp8outbuffercontrolFieldFull1Mask) != 0
}

// SetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp8outbuffercontrolType) SetFull1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp8outbuffercontrolFieldFull1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp8outbuffercontrolFieldFull1Mask)
	}
}

// RegisterEp9inbuffercontrolType Buffer control for both buffers of an endpoint. Fields ending in a _1 are for buffer 1. Fields ending in a _0 are for buffer 0. Buffer 1 controls are only valid if the endpoint is in double buffered mode.
type RegisterEp9inbuffercontrolType uint32

func (r *RegisterEp9inbuffercontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp9inbuffercontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp9inbuffercontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp9inbuffercontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp9inbuffercontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp9inbuffercontrolFieldLength0Shift = 0
	RegisterEp9inbuffercontrolFieldLength0Mask  = 0x3ff
)

// GetLength0 The length of the data in buffer 0.
func (r *RegisterEp9inbuffercontrolType) GetLength0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp9inbuffercontrolFieldLength0Mask) >> RegisterEp9inbuffercontrolFieldLength0Shift)
}

// SetLength0 The length of the data in buffer 0.
func (r *RegisterEp9inbuffercontrolType) SetLength0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp9inbuffercontrolFieldLength0Mask)|(uint32(value)<<RegisterEp9inbuffercontrolFieldLength0Shift))
}

const (
	RegisterEp9inbuffercontrolFieldAvailable0Shift = 10
	RegisterEp9inbuffercontrolFieldAvailable0Mask  = 0x400
)

// GetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp9inbuffercontrolType) GetAvailable0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp9inbuffercontrolFieldAvailable0Mask) != 0
}

// SetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp9inbuffercontrolType) SetAvailable0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp9inbuffercontrolFieldAvailable0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp9inbuffercontrolFieldAvailable0Mask)
	}
}

const (
	RegisterEp9inbuffercontrolFieldStallShift = 11
	RegisterEp9inbuffercontrolFieldStallMask  = 0x800
)

// GetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp9inbuffercontrolType) GetStall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp9inbuffercontrolFieldStallMask) != 0
}

// SetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp9inbuffercontrolType) SetStall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp9inbuffercontrolFieldStallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp9inbuffercontrolFieldStallMask)
	}
}

const (
	RegisterEp9inbuffercontrolFieldResetShift = 12
	RegisterEp9inbuffercontrolFieldResetMask  = 0x1000
)

// GetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp9inbuffercontrolType) GetReset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp9inbuffercontrolFieldResetMask) != 0
}

// SetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp9inbuffercontrolType) SetReset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp9inbuffercontrolFieldResetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp9inbuffercontrolFieldResetMask)
	}
}

const (
	RegisterEp9inbuffercontrolFieldPid0Shift = 13
	RegisterEp9inbuffercontrolFieldPid0Mask  = 0x2000
)

// GetPid0 The data pid of buffer 0.
func (r *RegisterEp9inbuffercontrolType) GetPid0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp9inbuffercontrolFieldPid0Mask) != 0
}

// SetPid0 The data pid of buffer 0.
func (r *RegisterEp9inbuffercontrolType) SetPid0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp9inbuffercontrolFieldPid0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp9inbuffercontrolFieldPid0Mask)
	}
}

const (
	RegisterEp9inbuffercontrolFieldLast0Shift = 14
	RegisterEp9inbuffercontrolFieldLast0Mask  = 0x4000
)

// GetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp9inbuffercontrolType) GetLast0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp9inbuffercontrolFieldLast0Mask) != 0
}

// SetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp9inbuffercontrolType) SetLast0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp9inbuffercontrolFieldLast0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp9inbuffercontrolFieldLast0Mask)
	}
}

const (
	RegisterEp9inbuffercontrolFieldFull0Shift = 15
	RegisterEp9inbuffercontrolFieldFull0Mask  = 0x8000
)

// GetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp9inbuffercontrolType) GetFull0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp9inbuffercontrolFieldFull0Mask) != 0
}

// SetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp9inbuffercontrolType) SetFull0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp9inbuffercontrolFieldFull0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp9inbuffercontrolFieldFull0Mask)
	}
}

const (
	RegisterEp9inbuffercontrolFieldLength1Shift = 16
	RegisterEp9inbuffercontrolFieldLength1Mask  = 0x3ff0000
)

// GetLength1 The length of the data in buffer 1.
func (r *RegisterEp9inbuffercontrolType) GetLength1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp9inbuffercontrolFieldLength1Mask) >> RegisterEp9inbuffercontrolFieldLength1Shift)
}

// SetLength1 The length of the data in buffer 1.
func (r *RegisterEp9inbuffercontrolType) SetLength1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp9inbuffercontrolFieldLength1Mask)|(uint32(value)<<RegisterEp9inbuffercontrolFieldLength1Shift))
}

const (
	RegisterEp9inbuffercontrolFieldAvailable1Shift = 26
	RegisterEp9inbuffercontrolFieldAvailable1Mask  = 0x4000000
)

// GetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp9inbuffercontrolType) GetAvailable1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp9inbuffercontrolFieldAvailable1Mask) != 0
}

// SetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp9inbuffercontrolType) SetAvailable1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp9inbuffercontrolFieldAvailable1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp9inbuffercontrolFieldAvailable1Mask)
	}
}

type RegisterEp9inbuffercontrolFieldDouble_buffer_iso_offsetEnumType uint8

const (
	RegisterEp9inbuffercontrolFieldDoublebufferisooffsetEnum128  RegisterEp9inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x0
	RegisterEp9inbuffercontrolFieldDoublebufferisooffsetEnum256  RegisterEp9inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x1
	RegisterEp9inbuffercontrolFieldDoublebufferisooffsetEnum512  RegisterEp9inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x2
	RegisterEp9inbuffercontrolFieldDoublebufferisooffsetEnum1024 RegisterEp9inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x3

	RegisterEp9inbuffercontrolFieldDoublebufferisooffsetShift = 27
	RegisterEp9inbuffercontrolFieldDoublebufferisooffsetMask  = 0x18000000
)

// GetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp9inbuffercontrolType) GetDoublebufferisooffset() RegisterEp9inbuffercontrolFieldDouble_buffer_iso_offsetEnumType {
	return RegisterEp9inbuffercontrolFieldDouble_buffer_iso_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp9inbuffercontrolFieldDoublebufferisooffsetMask) >> RegisterEp9inbuffercontrolFieldDoublebufferisooffsetShift)
}

// SetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp9inbuffercontrolType) SetDoublebufferisooffset(value RegisterEp9inbuffercontrolFieldDouble_buffer_iso_offsetEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp9inbuffercontrolFieldDoublebufferisooffsetMask)|(uint32(value)<<RegisterEp9inbuffercontrolFieldDoublebufferisooffsetShift))
}

const (
	RegisterEp9inbuffercontrolFieldPid1Shift = 29
	RegisterEp9inbuffercontrolFieldPid1Mask  = 0x20000000
)

// GetPid1 The data pid of buffer 1.
func (r *RegisterEp9inbuffercontrolType) GetPid1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp9inbuffercontrolFieldPid1Mask) != 0
}

// SetPid1 The data pid of buffer 1.
func (r *RegisterEp9inbuffercontrolType) SetPid1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp9inbuffercontrolFieldPid1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp9inbuffercontrolFieldPid1Mask)
	}
}

const (
	RegisterEp9inbuffercontrolFieldLast1Shift = 30
	RegisterEp9inbuffercontrolFieldLast1Mask  = 0x40000000
)

// GetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp9inbuffercontrolType) GetLast1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp9inbuffercontrolFieldLast1Mask) != 0
}

// SetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp9inbuffercontrolType) SetLast1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp9inbuffercontrolFieldLast1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp9inbuffercontrolFieldLast1Mask)
	}
}

const (
	RegisterEp9inbuffercontrolFieldFull1Shift = 31
	RegisterEp9inbuffercontrolFieldFull1Mask  = 0x80000000
)

// GetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp9inbuffercontrolType) GetFull1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp9inbuffercontrolFieldFull1Mask) != 0
}

// SetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp9inbuffercontrolType) SetFull1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp9inbuffercontrolFieldFull1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp9inbuffercontrolFieldFull1Mask)
	}
}

// RegisterEp9outbuffercontrolType Buffer control for both buffers of an endpoint. Fields ending in a _1 are for buffer 1. Fields ending in a _0 are for buffer 0. Buffer 1 controls are only valid if the endpoint is in double buffered mode.
type RegisterEp9outbuffercontrolType uint32

func (r *RegisterEp9outbuffercontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp9outbuffercontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp9outbuffercontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp9outbuffercontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp9outbuffercontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp9outbuffercontrolFieldLength0Shift = 0
	RegisterEp9outbuffercontrolFieldLength0Mask  = 0x3ff
)

// GetLength0 The length of the data in buffer 0.
func (r *RegisterEp9outbuffercontrolType) GetLength0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp9outbuffercontrolFieldLength0Mask) >> RegisterEp9outbuffercontrolFieldLength0Shift)
}

// SetLength0 The length of the data in buffer 0.
func (r *RegisterEp9outbuffercontrolType) SetLength0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp9outbuffercontrolFieldLength0Mask)|(uint32(value)<<RegisterEp9outbuffercontrolFieldLength0Shift))
}

const (
	RegisterEp9outbuffercontrolFieldAvailable0Shift = 10
	RegisterEp9outbuffercontrolFieldAvailable0Mask  = 0x400
)

// GetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp9outbuffercontrolType) GetAvailable0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp9outbuffercontrolFieldAvailable0Mask) != 0
}

// SetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp9outbuffercontrolType) SetAvailable0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp9outbuffercontrolFieldAvailable0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp9outbuffercontrolFieldAvailable0Mask)
	}
}

const (
	RegisterEp9outbuffercontrolFieldStallShift = 11
	RegisterEp9outbuffercontrolFieldStallMask  = 0x800
)

// GetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp9outbuffercontrolType) GetStall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp9outbuffercontrolFieldStallMask) != 0
}

// SetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp9outbuffercontrolType) SetStall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp9outbuffercontrolFieldStallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp9outbuffercontrolFieldStallMask)
	}
}

const (
	RegisterEp9outbuffercontrolFieldResetShift = 12
	RegisterEp9outbuffercontrolFieldResetMask  = 0x1000
)

// GetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp9outbuffercontrolType) GetReset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp9outbuffercontrolFieldResetMask) != 0
}

// SetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp9outbuffercontrolType) SetReset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp9outbuffercontrolFieldResetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp9outbuffercontrolFieldResetMask)
	}
}

const (
	RegisterEp9outbuffercontrolFieldPid0Shift = 13
	RegisterEp9outbuffercontrolFieldPid0Mask  = 0x2000
)

// GetPid0 The data pid of buffer 0.
func (r *RegisterEp9outbuffercontrolType) GetPid0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp9outbuffercontrolFieldPid0Mask) != 0
}

// SetPid0 The data pid of buffer 0.
func (r *RegisterEp9outbuffercontrolType) SetPid0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp9outbuffercontrolFieldPid0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp9outbuffercontrolFieldPid0Mask)
	}
}

const (
	RegisterEp9outbuffercontrolFieldLast0Shift = 14
	RegisterEp9outbuffercontrolFieldLast0Mask  = 0x4000
)

// GetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp9outbuffercontrolType) GetLast0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp9outbuffercontrolFieldLast0Mask) != 0
}

// SetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp9outbuffercontrolType) SetLast0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp9outbuffercontrolFieldLast0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp9outbuffercontrolFieldLast0Mask)
	}
}

const (
	RegisterEp9outbuffercontrolFieldFull0Shift = 15
	RegisterEp9outbuffercontrolFieldFull0Mask  = 0x8000
)

// GetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp9outbuffercontrolType) GetFull0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp9outbuffercontrolFieldFull0Mask) != 0
}

// SetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp9outbuffercontrolType) SetFull0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp9outbuffercontrolFieldFull0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp9outbuffercontrolFieldFull0Mask)
	}
}

const (
	RegisterEp9outbuffercontrolFieldLength1Shift = 16
	RegisterEp9outbuffercontrolFieldLength1Mask  = 0x3ff0000
)

// GetLength1 The length of the data in buffer 1.
func (r *RegisterEp9outbuffercontrolType) GetLength1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp9outbuffercontrolFieldLength1Mask) >> RegisterEp9outbuffercontrolFieldLength1Shift)
}

// SetLength1 The length of the data in buffer 1.
func (r *RegisterEp9outbuffercontrolType) SetLength1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp9outbuffercontrolFieldLength1Mask)|(uint32(value)<<RegisterEp9outbuffercontrolFieldLength1Shift))
}

const (
	RegisterEp9outbuffercontrolFieldAvailable1Shift = 26
	RegisterEp9outbuffercontrolFieldAvailable1Mask  = 0x4000000
)

// GetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp9outbuffercontrolType) GetAvailable1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp9outbuffercontrolFieldAvailable1Mask) != 0
}

// SetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp9outbuffercontrolType) SetAvailable1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp9outbuffercontrolFieldAvailable1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp9outbuffercontrolFieldAvailable1Mask)
	}
}

type RegisterEp9outbuffercontrolFieldDouble_buffer_iso_offsetEnumType uint8

const (
	RegisterEp9outbuffercontrolFieldDoublebufferisooffsetEnum128  RegisterEp9outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x0
	RegisterEp9outbuffercontrolFieldDoublebufferisooffsetEnum256  RegisterEp9outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x1
	RegisterEp9outbuffercontrolFieldDoublebufferisooffsetEnum512  RegisterEp9outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x2
	RegisterEp9outbuffercontrolFieldDoublebufferisooffsetEnum1024 RegisterEp9outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x3

	RegisterEp9outbuffercontrolFieldDoublebufferisooffsetShift = 27
	RegisterEp9outbuffercontrolFieldDoublebufferisooffsetMask  = 0x18000000
)

// GetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp9outbuffercontrolType) GetDoublebufferisooffset() RegisterEp9outbuffercontrolFieldDouble_buffer_iso_offsetEnumType {
	return RegisterEp9outbuffercontrolFieldDouble_buffer_iso_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp9outbuffercontrolFieldDoublebufferisooffsetMask) >> RegisterEp9outbuffercontrolFieldDoublebufferisooffsetShift)
}

// SetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp9outbuffercontrolType) SetDoublebufferisooffset(value RegisterEp9outbuffercontrolFieldDouble_buffer_iso_offsetEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp9outbuffercontrolFieldDoublebufferisooffsetMask)|(uint32(value)<<RegisterEp9outbuffercontrolFieldDoublebufferisooffsetShift))
}

const (
	RegisterEp9outbuffercontrolFieldPid1Shift = 29
	RegisterEp9outbuffercontrolFieldPid1Mask  = 0x20000000
)

// GetPid1 The data pid of buffer 1.
func (r *RegisterEp9outbuffercontrolType) GetPid1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp9outbuffercontrolFieldPid1Mask) != 0
}

// SetPid1 The data pid of buffer 1.
func (r *RegisterEp9outbuffercontrolType) SetPid1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp9outbuffercontrolFieldPid1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp9outbuffercontrolFieldPid1Mask)
	}
}

const (
	RegisterEp9outbuffercontrolFieldLast1Shift = 30
	RegisterEp9outbuffercontrolFieldLast1Mask  = 0x40000000
)

// GetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp9outbuffercontrolType) GetLast1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp9outbuffercontrolFieldLast1Mask) != 0
}

// SetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp9outbuffercontrolType) SetLast1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp9outbuffercontrolFieldLast1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp9outbuffercontrolFieldLast1Mask)
	}
}

const (
	RegisterEp9outbuffercontrolFieldFull1Shift = 31
	RegisterEp9outbuffercontrolFieldFull1Mask  = 0x80000000
)

// GetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp9outbuffercontrolType) GetFull1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp9outbuffercontrolFieldFull1Mask) != 0
}

// SetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp9outbuffercontrolType) SetFull1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp9outbuffercontrolFieldFull1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp9outbuffercontrolFieldFull1Mask)
	}
}

// RegisterEp10inbuffercontrolType Buffer control for both buffers of an endpoint. Fields ending in a _1 are for buffer 1. Fields ending in a _0 are for buffer 0. Buffer 1 controls are only valid if the endpoint is in double buffered mode.
type RegisterEp10inbuffercontrolType uint32

func (r *RegisterEp10inbuffercontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp10inbuffercontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp10inbuffercontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp10inbuffercontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp10inbuffercontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp10inbuffercontrolFieldLength0Shift = 0
	RegisterEp10inbuffercontrolFieldLength0Mask  = 0x3ff
)

// GetLength0 The length of the data in buffer 0.
func (r *RegisterEp10inbuffercontrolType) GetLength0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp10inbuffercontrolFieldLength0Mask) >> RegisterEp10inbuffercontrolFieldLength0Shift)
}

// SetLength0 The length of the data in buffer 0.
func (r *RegisterEp10inbuffercontrolType) SetLength0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp10inbuffercontrolFieldLength0Mask)|(uint32(value)<<RegisterEp10inbuffercontrolFieldLength0Shift))
}

const (
	RegisterEp10inbuffercontrolFieldAvailable0Shift = 10
	RegisterEp10inbuffercontrolFieldAvailable0Mask  = 0x400
)

// GetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp10inbuffercontrolType) GetAvailable0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp10inbuffercontrolFieldAvailable0Mask) != 0
}

// SetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp10inbuffercontrolType) SetAvailable0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp10inbuffercontrolFieldAvailable0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp10inbuffercontrolFieldAvailable0Mask)
	}
}

const (
	RegisterEp10inbuffercontrolFieldStallShift = 11
	RegisterEp10inbuffercontrolFieldStallMask  = 0x800
)

// GetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp10inbuffercontrolType) GetStall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp10inbuffercontrolFieldStallMask) != 0
}

// SetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp10inbuffercontrolType) SetStall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp10inbuffercontrolFieldStallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp10inbuffercontrolFieldStallMask)
	}
}

const (
	RegisterEp10inbuffercontrolFieldResetShift = 12
	RegisterEp10inbuffercontrolFieldResetMask  = 0x1000
)

// GetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp10inbuffercontrolType) GetReset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp10inbuffercontrolFieldResetMask) != 0
}

// SetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp10inbuffercontrolType) SetReset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp10inbuffercontrolFieldResetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp10inbuffercontrolFieldResetMask)
	}
}

const (
	RegisterEp10inbuffercontrolFieldPid0Shift = 13
	RegisterEp10inbuffercontrolFieldPid0Mask  = 0x2000
)

// GetPid0 The data pid of buffer 0.
func (r *RegisterEp10inbuffercontrolType) GetPid0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp10inbuffercontrolFieldPid0Mask) != 0
}

// SetPid0 The data pid of buffer 0.
func (r *RegisterEp10inbuffercontrolType) SetPid0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp10inbuffercontrolFieldPid0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp10inbuffercontrolFieldPid0Mask)
	}
}

const (
	RegisterEp10inbuffercontrolFieldLast0Shift = 14
	RegisterEp10inbuffercontrolFieldLast0Mask  = 0x4000
)

// GetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp10inbuffercontrolType) GetLast0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp10inbuffercontrolFieldLast0Mask) != 0
}

// SetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp10inbuffercontrolType) SetLast0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp10inbuffercontrolFieldLast0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp10inbuffercontrolFieldLast0Mask)
	}
}

const (
	RegisterEp10inbuffercontrolFieldFull0Shift = 15
	RegisterEp10inbuffercontrolFieldFull0Mask  = 0x8000
)

// GetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp10inbuffercontrolType) GetFull0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp10inbuffercontrolFieldFull0Mask) != 0
}

// SetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp10inbuffercontrolType) SetFull0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp10inbuffercontrolFieldFull0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp10inbuffercontrolFieldFull0Mask)
	}
}

const (
	RegisterEp10inbuffercontrolFieldLength1Shift = 16
	RegisterEp10inbuffercontrolFieldLength1Mask  = 0x3ff0000
)

// GetLength1 The length of the data in buffer 1.
func (r *RegisterEp10inbuffercontrolType) GetLength1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp10inbuffercontrolFieldLength1Mask) >> RegisterEp10inbuffercontrolFieldLength1Shift)
}

// SetLength1 The length of the data in buffer 1.
func (r *RegisterEp10inbuffercontrolType) SetLength1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp10inbuffercontrolFieldLength1Mask)|(uint32(value)<<RegisterEp10inbuffercontrolFieldLength1Shift))
}

const (
	RegisterEp10inbuffercontrolFieldAvailable1Shift = 26
	RegisterEp10inbuffercontrolFieldAvailable1Mask  = 0x4000000
)

// GetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp10inbuffercontrolType) GetAvailable1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp10inbuffercontrolFieldAvailable1Mask) != 0
}

// SetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp10inbuffercontrolType) SetAvailable1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp10inbuffercontrolFieldAvailable1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp10inbuffercontrolFieldAvailable1Mask)
	}
}

type RegisterEp10inbuffercontrolFieldDouble_buffer_iso_offsetEnumType uint8

const (
	RegisterEp10inbuffercontrolFieldDoublebufferisooffsetEnum128  RegisterEp10inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x0
	RegisterEp10inbuffercontrolFieldDoublebufferisooffsetEnum256  RegisterEp10inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x1
	RegisterEp10inbuffercontrolFieldDoublebufferisooffsetEnum512  RegisterEp10inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x2
	RegisterEp10inbuffercontrolFieldDoublebufferisooffsetEnum1024 RegisterEp10inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x3

	RegisterEp10inbuffercontrolFieldDoublebufferisooffsetShift = 27
	RegisterEp10inbuffercontrolFieldDoublebufferisooffsetMask  = 0x18000000
)

// GetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp10inbuffercontrolType) GetDoublebufferisooffset() RegisterEp10inbuffercontrolFieldDouble_buffer_iso_offsetEnumType {
	return RegisterEp10inbuffercontrolFieldDouble_buffer_iso_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp10inbuffercontrolFieldDoublebufferisooffsetMask) >> RegisterEp10inbuffercontrolFieldDoublebufferisooffsetShift)
}

// SetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp10inbuffercontrolType) SetDoublebufferisooffset(value RegisterEp10inbuffercontrolFieldDouble_buffer_iso_offsetEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp10inbuffercontrolFieldDoublebufferisooffsetMask)|(uint32(value)<<RegisterEp10inbuffercontrolFieldDoublebufferisooffsetShift))
}

const (
	RegisterEp10inbuffercontrolFieldPid1Shift = 29
	RegisterEp10inbuffercontrolFieldPid1Mask  = 0x20000000
)

// GetPid1 The data pid of buffer 1.
func (r *RegisterEp10inbuffercontrolType) GetPid1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp10inbuffercontrolFieldPid1Mask) != 0
}

// SetPid1 The data pid of buffer 1.
func (r *RegisterEp10inbuffercontrolType) SetPid1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp10inbuffercontrolFieldPid1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp10inbuffercontrolFieldPid1Mask)
	}
}

const (
	RegisterEp10inbuffercontrolFieldLast1Shift = 30
	RegisterEp10inbuffercontrolFieldLast1Mask  = 0x40000000
)

// GetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp10inbuffercontrolType) GetLast1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp10inbuffercontrolFieldLast1Mask) != 0
}

// SetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp10inbuffercontrolType) SetLast1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp10inbuffercontrolFieldLast1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp10inbuffercontrolFieldLast1Mask)
	}
}

const (
	RegisterEp10inbuffercontrolFieldFull1Shift = 31
	RegisterEp10inbuffercontrolFieldFull1Mask  = 0x80000000
)

// GetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp10inbuffercontrolType) GetFull1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp10inbuffercontrolFieldFull1Mask) != 0
}

// SetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp10inbuffercontrolType) SetFull1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp10inbuffercontrolFieldFull1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp10inbuffercontrolFieldFull1Mask)
	}
}

// RegisterEp10outbuffercontrolType Buffer control for both buffers of an endpoint. Fields ending in a _1 are for buffer 1. Fields ending in a _0 are for buffer 0. Buffer 1 controls are only valid if the endpoint is in double buffered mode.
type RegisterEp10outbuffercontrolType uint32

func (r *RegisterEp10outbuffercontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp10outbuffercontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp10outbuffercontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp10outbuffercontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp10outbuffercontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp10outbuffercontrolFieldLength0Shift = 0
	RegisterEp10outbuffercontrolFieldLength0Mask  = 0x3ff
)

// GetLength0 The length of the data in buffer 0.
func (r *RegisterEp10outbuffercontrolType) GetLength0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp10outbuffercontrolFieldLength0Mask) >> RegisterEp10outbuffercontrolFieldLength0Shift)
}

// SetLength0 The length of the data in buffer 0.
func (r *RegisterEp10outbuffercontrolType) SetLength0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp10outbuffercontrolFieldLength0Mask)|(uint32(value)<<RegisterEp10outbuffercontrolFieldLength0Shift))
}

const (
	RegisterEp10outbuffercontrolFieldAvailable0Shift = 10
	RegisterEp10outbuffercontrolFieldAvailable0Mask  = 0x400
)

// GetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp10outbuffercontrolType) GetAvailable0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp10outbuffercontrolFieldAvailable0Mask) != 0
}

// SetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp10outbuffercontrolType) SetAvailable0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp10outbuffercontrolFieldAvailable0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp10outbuffercontrolFieldAvailable0Mask)
	}
}

const (
	RegisterEp10outbuffercontrolFieldStallShift = 11
	RegisterEp10outbuffercontrolFieldStallMask  = 0x800
)

// GetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp10outbuffercontrolType) GetStall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp10outbuffercontrolFieldStallMask) != 0
}

// SetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp10outbuffercontrolType) SetStall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp10outbuffercontrolFieldStallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp10outbuffercontrolFieldStallMask)
	}
}

const (
	RegisterEp10outbuffercontrolFieldResetShift = 12
	RegisterEp10outbuffercontrolFieldResetMask  = 0x1000
)

// GetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp10outbuffercontrolType) GetReset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp10outbuffercontrolFieldResetMask) != 0
}

// SetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp10outbuffercontrolType) SetReset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp10outbuffercontrolFieldResetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp10outbuffercontrolFieldResetMask)
	}
}

const (
	RegisterEp10outbuffercontrolFieldPid0Shift = 13
	RegisterEp10outbuffercontrolFieldPid0Mask  = 0x2000
)

// GetPid0 The data pid of buffer 0.
func (r *RegisterEp10outbuffercontrolType) GetPid0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp10outbuffercontrolFieldPid0Mask) != 0
}

// SetPid0 The data pid of buffer 0.
func (r *RegisterEp10outbuffercontrolType) SetPid0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp10outbuffercontrolFieldPid0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp10outbuffercontrolFieldPid0Mask)
	}
}

const (
	RegisterEp10outbuffercontrolFieldLast0Shift = 14
	RegisterEp10outbuffercontrolFieldLast0Mask  = 0x4000
)

// GetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp10outbuffercontrolType) GetLast0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp10outbuffercontrolFieldLast0Mask) != 0
}

// SetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp10outbuffercontrolType) SetLast0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp10outbuffercontrolFieldLast0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp10outbuffercontrolFieldLast0Mask)
	}
}

const (
	RegisterEp10outbuffercontrolFieldFull0Shift = 15
	RegisterEp10outbuffercontrolFieldFull0Mask  = 0x8000
)

// GetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp10outbuffercontrolType) GetFull0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp10outbuffercontrolFieldFull0Mask) != 0
}

// SetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp10outbuffercontrolType) SetFull0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp10outbuffercontrolFieldFull0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp10outbuffercontrolFieldFull0Mask)
	}
}

const (
	RegisterEp10outbuffercontrolFieldLength1Shift = 16
	RegisterEp10outbuffercontrolFieldLength1Mask  = 0x3ff0000
)

// GetLength1 The length of the data in buffer 1.
func (r *RegisterEp10outbuffercontrolType) GetLength1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp10outbuffercontrolFieldLength1Mask) >> RegisterEp10outbuffercontrolFieldLength1Shift)
}

// SetLength1 The length of the data in buffer 1.
func (r *RegisterEp10outbuffercontrolType) SetLength1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp10outbuffercontrolFieldLength1Mask)|(uint32(value)<<RegisterEp10outbuffercontrolFieldLength1Shift))
}

const (
	RegisterEp10outbuffercontrolFieldAvailable1Shift = 26
	RegisterEp10outbuffercontrolFieldAvailable1Mask  = 0x4000000
)

// GetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp10outbuffercontrolType) GetAvailable1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp10outbuffercontrolFieldAvailable1Mask) != 0
}

// SetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp10outbuffercontrolType) SetAvailable1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp10outbuffercontrolFieldAvailable1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp10outbuffercontrolFieldAvailable1Mask)
	}
}

type RegisterEp10outbuffercontrolFieldDouble_buffer_iso_offsetEnumType uint8

const (
	RegisterEp10outbuffercontrolFieldDoublebufferisooffsetEnum128  RegisterEp10outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x0
	RegisterEp10outbuffercontrolFieldDoublebufferisooffsetEnum256  RegisterEp10outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x1
	RegisterEp10outbuffercontrolFieldDoublebufferisooffsetEnum512  RegisterEp10outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x2
	RegisterEp10outbuffercontrolFieldDoublebufferisooffsetEnum1024 RegisterEp10outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x3

	RegisterEp10outbuffercontrolFieldDoublebufferisooffsetShift = 27
	RegisterEp10outbuffercontrolFieldDoublebufferisooffsetMask  = 0x18000000
)

// GetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp10outbuffercontrolType) GetDoublebufferisooffset() RegisterEp10outbuffercontrolFieldDouble_buffer_iso_offsetEnumType {
	return RegisterEp10outbuffercontrolFieldDouble_buffer_iso_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp10outbuffercontrolFieldDoublebufferisooffsetMask) >> RegisterEp10outbuffercontrolFieldDoublebufferisooffsetShift)
}

// SetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp10outbuffercontrolType) SetDoublebufferisooffset(value RegisterEp10outbuffercontrolFieldDouble_buffer_iso_offsetEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp10outbuffercontrolFieldDoublebufferisooffsetMask)|(uint32(value)<<RegisterEp10outbuffercontrolFieldDoublebufferisooffsetShift))
}

const (
	RegisterEp10outbuffercontrolFieldPid1Shift = 29
	RegisterEp10outbuffercontrolFieldPid1Mask  = 0x20000000
)

// GetPid1 The data pid of buffer 1.
func (r *RegisterEp10outbuffercontrolType) GetPid1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp10outbuffercontrolFieldPid1Mask) != 0
}

// SetPid1 The data pid of buffer 1.
func (r *RegisterEp10outbuffercontrolType) SetPid1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp10outbuffercontrolFieldPid1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp10outbuffercontrolFieldPid1Mask)
	}
}

const (
	RegisterEp10outbuffercontrolFieldLast1Shift = 30
	RegisterEp10outbuffercontrolFieldLast1Mask  = 0x40000000
)

// GetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp10outbuffercontrolType) GetLast1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp10outbuffercontrolFieldLast1Mask) != 0
}

// SetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp10outbuffercontrolType) SetLast1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp10outbuffercontrolFieldLast1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp10outbuffercontrolFieldLast1Mask)
	}
}

const (
	RegisterEp10outbuffercontrolFieldFull1Shift = 31
	RegisterEp10outbuffercontrolFieldFull1Mask  = 0x80000000
)

// GetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp10outbuffercontrolType) GetFull1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp10outbuffercontrolFieldFull1Mask) != 0
}

// SetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp10outbuffercontrolType) SetFull1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp10outbuffercontrolFieldFull1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp10outbuffercontrolFieldFull1Mask)
	}
}

// RegisterEp11inbuffercontrolType Buffer control for both buffers of an endpoint. Fields ending in a _1 are for buffer 1. Fields ending in a _0 are for buffer 0. Buffer 1 controls are only valid if the endpoint is in double buffered mode.
type RegisterEp11inbuffercontrolType uint32

func (r *RegisterEp11inbuffercontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp11inbuffercontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp11inbuffercontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp11inbuffercontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp11inbuffercontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp11inbuffercontrolFieldLength0Shift = 0
	RegisterEp11inbuffercontrolFieldLength0Mask  = 0x3ff
)

// GetLength0 The length of the data in buffer 0.
func (r *RegisterEp11inbuffercontrolType) GetLength0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp11inbuffercontrolFieldLength0Mask) >> RegisterEp11inbuffercontrolFieldLength0Shift)
}

// SetLength0 The length of the data in buffer 0.
func (r *RegisterEp11inbuffercontrolType) SetLength0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp11inbuffercontrolFieldLength0Mask)|(uint32(value)<<RegisterEp11inbuffercontrolFieldLength0Shift))
}

const (
	RegisterEp11inbuffercontrolFieldAvailable0Shift = 10
	RegisterEp11inbuffercontrolFieldAvailable0Mask  = 0x400
)

// GetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp11inbuffercontrolType) GetAvailable0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp11inbuffercontrolFieldAvailable0Mask) != 0
}

// SetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp11inbuffercontrolType) SetAvailable0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp11inbuffercontrolFieldAvailable0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp11inbuffercontrolFieldAvailable0Mask)
	}
}

const (
	RegisterEp11inbuffercontrolFieldStallShift = 11
	RegisterEp11inbuffercontrolFieldStallMask  = 0x800
)

// GetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp11inbuffercontrolType) GetStall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp11inbuffercontrolFieldStallMask) != 0
}

// SetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp11inbuffercontrolType) SetStall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp11inbuffercontrolFieldStallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp11inbuffercontrolFieldStallMask)
	}
}

const (
	RegisterEp11inbuffercontrolFieldResetShift = 12
	RegisterEp11inbuffercontrolFieldResetMask  = 0x1000
)

// GetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp11inbuffercontrolType) GetReset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp11inbuffercontrolFieldResetMask) != 0
}

// SetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp11inbuffercontrolType) SetReset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp11inbuffercontrolFieldResetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp11inbuffercontrolFieldResetMask)
	}
}

const (
	RegisterEp11inbuffercontrolFieldPid0Shift = 13
	RegisterEp11inbuffercontrolFieldPid0Mask  = 0x2000
)

// GetPid0 The data pid of buffer 0.
func (r *RegisterEp11inbuffercontrolType) GetPid0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp11inbuffercontrolFieldPid0Mask) != 0
}

// SetPid0 The data pid of buffer 0.
func (r *RegisterEp11inbuffercontrolType) SetPid0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp11inbuffercontrolFieldPid0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp11inbuffercontrolFieldPid0Mask)
	}
}

const (
	RegisterEp11inbuffercontrolFieldLast0Shift = 14
	RegisterEp11inbuffercontrolFieldLast0Mask  = 0x4000
)

// GetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp11inbuffercontrolType) GetLast0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp11inbuffercontrolFieldLast0Mask) != 0
}

// SetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp11inbuffercontrolType) SetLast0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp11inbuffercontrolFieldLast0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp11inbuffercontrolFieldLast0Mask)
	}
}

const (
	RegisterEp11inbuffercontrolFieldFull0Shift = 15
	RegisterEp11inbuffercontrolFieldFull0Mask  = 0x8000
)

// GetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp11inbuffercontrolType) GetFull0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp11inbuffercontrolFieldFull0Mask) != 0
}

// SetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp11inbuffercontrolType) SetFull0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp11inbuffercontrolFieldFull0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp11inbuffercontrolFieldFull0Mask)
	}
}

const (
	RegisterEp11inbuffercontrolFieldLength1Shift = 16
	RegisterEp11inbuffercontrolFieldLength1Mask  = 0x3ff0000
)

// GetLength1 The length of the data in buffer 1.
func (r *RegisterEp11inbuffercontrolType) GetLength1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp11inbuffercontrolFieldLength1Mask) >> RegisterEp11inbuffercontrolFieldLength1Shift)
}

// SetLength1 The length of the data in buffer 1.
func (r *RegisterEp11inbuffercontrolType) SetLength1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp11inbuffercontrolFieldLength1Mask)|(uint32(value)<<RegisterEp11inbuffercontrolFieldLength1Shift))
}

const (
	RegisterEp11inbuffercontrolFieldAvailable1Shift = 26
	RegisterEp11inbuffercontrolFieldAvailable1Mask  = 0x4000000
)

// GetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp11inbuffercontrolType) GetAvailable1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp11inbuffercontrolFieldAvailable1Mask) != 0
}

// SetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp11inbuffercontrolType) SetAvailable1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp11inbuffercontrolFieldAvailable1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp11inbuffercontrolFieldAvailable1Mask)
	}
}

type RegisterEp11inbuffercontrolFieldDouble_buffer_iso_offsetEnumType uint8

const (
	RegisterEp11inbuffercontrolFieldDoublebufferisooffsetEnum128  RegisterEp11inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x0
	RegisterEp11inbuffercontrolFieldDoublebufferisooffsetEnum256  RegisterEp11inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x1
	RegisterEp11inbuffercontrolFieldDoublebufferisooffsetEnum512  RegisterEp11inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x2
	RegisterEp11inbuffercontrolFieldDoublebufferisooffsetEnum1024 RegisterEp11inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x3

	RegisterEp11inbuffercontrolFieldDoublebufferisooffsetShift = 27
	RegisterEp11inbuffercontrolFieldDoublebufferisooffsetMask  = 0x18000000
)

// GetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp11inbuffercontrolType) GetDoublebufferisooffset() RegisterEp11inbuffercontrolFieldDouble_buffer_iso_offsetEnumType {
	return RegisterEp11inbuffercontrolFieldDouble_buffer_iso_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp11inbuffercontrolFieldDoublebufferisooffsetMask) >> RegisterEp11inbuffercontrolFieldDoublebufferisooffsetShift)
}

// SetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp11inbuffercontrolType) SetDoublebufferisooffset(value RegisterEp11inbuffercontrolFieldDouble_buffer_iso_offsetEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp11inbuffercontrolFieldDoublebufferisooffsetMask)|(uint32(value)<<RegisterEp11inbuffercontrolFieldDoublebufferisooffsetShift))
}

const (
	RegisterEp11inbuffercontrolFieldPid1Shift = 29
	RegisterEp11inbuffercontrolFieldPid1Mask  = 0x20000000
)

// GetPid1 The data pid of buffer 1.
func (r *RegisterEp11inbuffercontrolType) GetPid1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp11inbuffercontrolFieldPid1Mask) != 0
}

// SetPid1 The data pid of buffer 1.
func (r *RegisterEp11inbuffercontrolType) SetPid1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp11inbuffercontrolFieldPid1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp11inbuffercontrolFieldPid1Mask)
	}
}

const (
	RegisterEp11inbuffercontrolFieldLast1Shift = 30
	RegisterEp11inbuffercontrolFieldLast1Mask  = 0x40000000
)

// GetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp11inbuffercontrolType) GetLast1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp11inbuffercontrolFieldLast1Mask) != 0
}

// SetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp11inbuffercontrolType) SetLast1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp11inbuffercontrolFieldLast1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp11inbuffercontrolFieldLast1Mask)
	}
}

const (
	RegisterEp11inbuffercontrolFieldFull1Shift = 31
	RegisterEp11inbuffercontrolFieldFull1Mask  = 0x80000000
)

// GetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp11inbuffercontrolType) GetFull1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp11inbuffercontrolFieldFull1Mask) != 0
}

// SetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp11inbuffercontrolType) SetFull1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp11inbuffercontrolFieldFull1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp11inbuffercontrolFieldFull1Mask)
	}
}

// RegisterEp11outbuffercontrolType Buffer control for both buffers of an endpoint. Fields ending in a _1 are for buffer 1. Fields ending in a _0 are for buffer 0. Buffer 1 controls are only valid if the endpoint is in double buffered mode.
type RegisterEp11outbuffercontrolType uint32

func (r *RegisterEp11outbuffercontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp11outbuffercontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp11outbuffercontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp11outbuffercontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp11outbuffercontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp11outbuffercontrolFieldLength0Shift = 0
	RegisterEp11outbuffercontrolFieldLength0Mask  = 0x3ff
)

// GetLength0 The length of the data in buffer 0.
func (r *RegisterEp11outbuffercontrolType) GetLength0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp11outbuffercontrolFieldLength0Mask) >> RegisterEp11outbuffercontrolFieldLength0Shift)
}

// SetLength0 The length of the data in buffer 0.
func (r *RegisterEp11outbuffercontrolType) SetLength0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp11outbuffercontrolFieldLength0Mask)|(uint32(value)<<RegisterEp11outbuffercontrolFieldLength0Shift))
}

const (
	RegisterEp11outbuffercontrolFieldAvailable0Shift = 10
	RegisterEp11outbuffercontrolFieldAvailable0Mask  = 0x400
)

// GetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp11outbuffercontrolType) GetAvailable0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp11outbuffercontrolFieldAvailable0Mask) != 0
}

// SetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp11outbuffercontrolType) SetAvailable0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp11outbuffercontrolFieldAvailable0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp11outbuffercontrolFieldAvailable0Mask)
	}
}

const (
	RegisterEp11outbuffercontrolFieldStallShift = 11
	RegisterEp11outbuffercontrolFieldStallMask  = 0x800
)

// GetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp11outbuffercontrolType) GetStall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp11outbuffercontrolFieldStallMask) != 0
}

// SetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp11outbuffercontrolType) SetStall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp11outbuffercontrolFieldStallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp11outbuffercontrolFieldStallMask)
	}
}

const (
	RegisterEp11outbuffercontrolFieldResetShift = 12
	RegisterEp11outbuffercontrolFieldResetMask  = 0x1000
)

// GetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp11outbuffercontrolType) GetReset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp11outbuffercontrolFieldResetMask) != 0
}

// SetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp11outbuffercontrolType) SetReset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp11outbuffercontrolFieldResetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp11outbuffercontrolFieldResetMask)
	}
}

const (
	RegisterEp11outbuffercontrolFieldPid0Shift = 13
	RegisterEp11outbuffercontrolFieldPid0Mask  = 0x2000
)

// GetPid0 The data pid of buffer 0.
func (r *RegisterEp11outbuffercontrolType) GetPid0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp11outbuffercontrolFieldPid0Mask) != 0
}

// SetPid0 The data pid of buffer 0.
func (r *RegisterEp11outbuffercontrolType) SetPid0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp11outbuffercontrolFieldPid0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp11outbuffercontrolFieldPid0Mask)
	}
}

const (
	RegisterEp11outbuffercontrolFieldLast0Shift = 14
	RegisterEp11outbuffercontrolFieldLast0Mask  = 0x4000
)

// GetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp11outbuffercontrolType) GetLast0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp11outbuffercontrolFieldLast0Mask) != 0
}

// SetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp11outbuffercontrolType) SetLast0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp11outbuffercontrolFieldLast0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp11outbuffercontrolFieldLast0Mask)
	}
}

const (
	RegisterEp11outbuffercontrolFieldFull0Shift = 15
	RegisterEp11outbuffercontrolFieldFull0Mask  = 0x8000
)

// GetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp11outbuffercontrolType) GetFull0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp11outbuffercontrolFieldFull0Mask) != 0
}

// SetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp11outbuffercontrolType) SetFull0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp11outbuffercontrolFieldFull0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp11outbuffercontrolFieldFull0Mask)
	}
}

const (
	RegisterEp11outbuffercontrolFieldLength1Shift = 16
	RegisterEp11outbuffercontrolFieldLength1Mask  = 0x3ff0000
)

// GetLength1 The length of the data in buffer 1.
func (r *RegisterEp11outbuffercontrolType) GetLength1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp11outbuffercontrolFieldLength1Mask) >> RegisterEp11outbuffercontrolFieldLength1Shift)
}

// SetLength1 The length of the data in buffer 1.
func (r *RegisterEp11outbuffercontrolType) SetLength1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp11outbuffercontrolFieldLength1Mask)|(uint32(value)<<RegisterEp11outbuffercontrolFieldLength1Shift))
}

const (
	RegisterEp11outbuffercontrolFieldAvailable1Shift = 26
	RegisterEp11outbuffercontrolFieldAvailable1Mask  = 0x4000000
)

// GetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp11outbuffercontrolType) GetAvailable1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp11outbuffercontrolFieldAvailable1Mask) != 0
}

// SetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp11outbuffercontrolType) SetAvailable1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp11outbuffercontrolFieldAvailable1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp11outbuffercontrolFieldAvailable1Mask)
	}
}

type RegisterEp11outbuffercontrolFieldDouble_buffer_iso_offsetEnumType uint8

const (
	RegisterEp11outbuffercontrolFieldDoublebufferisooffsetEnum128  RegisterEp11outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x0
	RegisterEp11outbuffercontrolFieldDoublebufferisooffsetEnum256  RegisterEp11outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x1
	RegisterEp11outbuffercontrolFieldDoublebufferisooffsetEnum512  RegisterEp11outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x2
	RegisterEp11outbuffercontrolFieldDoublebufferisooffsetEnum1024 RegisterEp11outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x3

	RegisterEp11outbuffercontrolFieldDoublebufferisooffsetShift = 27
	RegisterEp11outbuffercontrolFieldDoublebufferisooffsetMask  = 0x18000000
)

// GetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp11outbuffercontrolType) GetDoublebufferisooffset() RegisterEp11outbuffercontrolFieldDouble_buffer_iso_offsetEnumType {
	return RegisterEp11outbuffercontrolFieldDouble_buffer_iso_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp11outbuffercontrolFieldDoublebufferisooffsetMask) >> RegisterEp11outbuffercontrolFieldDoublebufferisooffsetShift)
}

// SetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp11outbuffercontrolType) SetDoublebufferisooffset(value RegisterEp11outbuffercontrolFieldDouble_buffer_iso_offsetEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp11outbuffercontrolFieldDoublebufferisooffsetMask)|(uint32(value)<<RegisterEp11outbuffercontrolFieldDoublebufferisooffsetShift))
}

const (
	RegisterEp11outbuffercontrolFieldPid1Shift = 29
	RegisterEp11outbuffercontrolFieldPid1Mask  = 0x20000000
)

// GetPid1 The data pid of buffer 1.
func (r *RegisterEp11outbuffercontrolType) GetPid1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp11outbuffercontrolFieldPid1Mask) != 0
}

// SetPid1 The data pid of buffer 1.
func (r *RegisterEp11outbuffercontrolType) SetPid1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp11outbuffercontrolFieldPid1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp11outbuffercontrolFieldPid1Mask)
	}
}

const (
	RegisterEp11outbuffercontrolFieldLast1Shift = 30
	RegisterEp11outbuffercontrolFieldLast1Mask  = 0x40000000
)

// GetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp11outbuffercontrolType) GetLast1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp11outbuffercontrolFieldLast1Mask) != 0
}

// SetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp11outbuffercontrolType) SetLast1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp11outbuffercontrolFieldLast1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp11outbuffercontrolFieldLast1Mask)
	}
}

const (
	RegisterEp11outbuffercontrolFieldFull1Shift = 31
	RegisterEp11outbuffercontrolFieldFull1Mask  = 0x80000000
)

// GetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp11outbuffercontrolType) GetFull1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp11outbuffercontrolFieldFull1Mask) != 0
}

// SetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp11outbuffercontrolType) SetFull1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp11outbuffercontrolFieldFull1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp11outbuffercontrolFieldFull1Mask)
	}
}

// RegisterEp12inbuffercontrolType Buffer control for both buffers of an endpoint. Fields ending in a _1 are for buffer 1. Fields ending in a _0 are for buffer 0. Buffer 1 controls are only valid if the endpoint is in double buffered mode.
type RegisterEp12inbuffercontrolType uint32

func (r *RegisterEp12inbuffercontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp12inbuffercontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp12inbuffercontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp12inbuffercontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp12inbuffercontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp12inbuffercontrolFieldLength0Shift = 0
	RegisterEp12inbuffercontrolFieldLength0Mask  = 0x3ff
)

// GetLength0 The length of the data in buffer 0.
func (r *RegisterEp12inbuffercontrolType) GetLength0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp12inbuffercontrolFieldLength0Mask) >> RegisterEp12inbuffercontrolFieldLength0Shift)
}

// SetLength0 The length of the data in buffer 0.
func (r *RegisterEp12inbuffercontrolType) SetLength0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp12inbuffercontrolFieldLength0Mask)|(uint32(value)<<RegisterEp12inbuffercontrolFieldLength0Shift))
}

const (
	RegisterEp12inbuffercontrolFieldAvailable0Shift = 10
	RegisterEp12inbuffercontrolFieldAvailable0Mask  = 0x400
)

// GetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp12inbuffercontrolType) GetAvailable0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp12inbuffercontrolFieldAvailable0Mask) != 0
}

// SetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp12inbuffercontrolType) SetAvailable0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp12inbuffercontrolFieldAvailable0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp12inbuffercontrolFieldAvailable0Mask)
	}
}

const (
	RegisterEp12inbuffercontrolFieldStallShift = 11
	RegisterEp12inbuffercontrolFieldStallMask  = 0x800
)

// GetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp12inbuffercontrolType) GetStall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp12inbuffercontrolFieldStallMask) != 0
}

// SetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp12inbuffercontrolType) SetStall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp12inbuffercontrolFieldStallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp12inbuffercontrolFieldStallMask)
	}
}

const (
	RegisterEp12inbuffercontrolFieldResetShift = 12
	RegisterEp12inbuffercontrolFieldResetMask  = 0x1000
)

// GetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp12inbuffercontrolType) GetReset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp12inbuffercontrolFieldResetMask) != 0
}

// SetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp12inbuffercontrolType) SetReset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp12inbuffercontrolFieldResetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp12inbuffercontrolFieldResetMask)
	}
}

const (
	RegisterEp12inbuffercontrolFieldPid0Shift = 13
	RegisterEp12inbuffercontrolFieldPid0Mask  = 0x2000
)

// GetPid0 The data pid of buffer 0.
func (r *RegisterEp12inbuffercontrolType) GetPid0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp12inbuffercontrolFieldPid0Mask) != 0
}

// SetPid0 The data pid of buffer 0.
func (r *RegisterEp12inbuffercontrolType) SetPid0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp12inbuffercontrolFieldPid0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp12inbuffercontrolFieldPid0Mask)
	}
}

const (
	RegisterEp12inbuffercontrolFieldLast0Shift = 14
	RegisterEp12inbuffercontrolFieldLast0Mask  = 0x4000
)

// GetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp12inbuffercontrolType) GetLast0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp12inbuffercontrolFieldLast0Mask) != 0
}

// SetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp12inbuffercontrolType) SetLast0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp12inbuffercontrolFieldLast0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp12inbuffercontrolFieldLast0Mask)
	}
}

const (
	RegisterEp12inbuffercontrolFieldFull0Shift = 15
	RegisterEp12inbuffercontrolFieldFull0Mask  = 0x8000
)

// GetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp12inbuffercontrolType) GetFull0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp12inbuffercontrolFieldFull0Mask) != 0
}

// SetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp12inbuffercontrolType) SetFull0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp12inbuffercontrolFieldFull0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp12inbuffercontrolFieldFull0Mask)
	}
}

const (
	RegisterEp12inbuffercontrolFieldLength1Shift = 16
	RegisterEp12inbuffercontrolFieldLength1Mask  = 0x3ff0000
)

// GetLength1 The length of the data in buffer 1.
func (r *RegisterEp12inbuffercontrolType) GetLength1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp12inbuffercontrolFieldLength1Mask) >> RegisterEp12inbuffercontrolFieldLength1Shift)
}

// SetLength1 The length of the data in buffer 1.
func (r *RegisterEp12inbuffercontrolType) SetLength1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp12inbuffercontrolFieldLength1Mask)|(uint32(value)<<RegisterEp12inbuffercontrolFieldLength1Shift))
}

const (
	RegisterEp12inbuffercontrolFieldAvailable1Shift = 26
	RegisterEp12inbuffercontrolFieldAvailable1Mask  = 0x4000000
)

// GetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp12inbuffercontrolType) GetAvailable1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp12inbuffercontrolFieldAvailable1Mask) != 0
}

// SetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp12inbuffercontrolType) SetAvailable1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp12inbuffercontrolFieldAvailable1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp12inbuffercontrolFieldAvailable1Mask)
	}
}

type RegisterEp12inbuffercontrolFieldDouble_buffer_iso_offsetEnumType uint8

const (
	RegisterEp12inbuffercontrolFieldDoublebufferisooffsetEnum128  RegisterEp12inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x0
	RegisterEp12inbuffercontrolFieldDoublebufferisooffsetEnum256  RegisterEp12inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x1
	RegisterEp12inbuffercontrolFieldDoublebufferisooffsetEnum512  RegisterEp12inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x2
	RegisterEp12inbuffercontrolFieldDoublebufferisooffsetEnum1024 RegisterEp12inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x3

	RegisterEp12inbuffercontrolFieldDoublebufferisooffsetShift = 27
	RegisterEp12inbuffercontrolFieldDoublebufferisooffsetMask  = 0x18000000
)

// GetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp12inbuffercontrolType) GetDoublebufferisooffset() RegisterEp12inbuffercontrolFieldDouble_buffer_iso_offsetEnumType {
	return RegisterEp12inbuffercontrolFieldDouble_buffer_iso_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp12inbuffercontrolFieldDoublebufferisooffsetMask) >> RegisterEp12inbuffercontrolFieldDoublebufferisooffsetShift)
}

// SetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp12inbuffercontrolType) SetDoublebufferisooffset(value RegisterEp12inbuffercontrolFieldDouble_buffer_iso_offsetEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp12inbuffercontrolFieldDoublebufferisooffsetMask)|(uint32(value)<<RegisterEp12inbuffercontrolFieldDoublebufferisooffsetShift))
}

const (
	RegisterEp12inbuffercontrolFieldPid1Shift = 29
	RegisterEp12inbuffercontrolFieldPid1Mask  = 0x20000000
)

// GetPid1 The data pid of buffer 1.
func (r *RegisterEp12inbuffercontrolType) GetPid1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp12inbuffercontrolFieldPid1Mask) != 0
}

// SetPid1 The data pid of buffer 1.
func (r *RegisterEp12inbuffercontrolType) SetPid1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp12inbuffercontrolFieldPid1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp12inbuffercontrolFieldPid1Mask)
	}
}

const (
	RegisterEp12inbuffercontrolFieldLast1Shift = 30
	RegisterEp12inbuffercontrolFieldLast1Mask  = 0x40000000
)

// GetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp12inbuffercontrolType) GetLast1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp12inbuffercontrolFieldLast1Mask) != 0
}

// SetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp12inbuffercontrolType) SetLast1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp12inbuffercontrolFieldLast1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp12inbuffercontrolFieldLast1Mask)
	}
}

const (
	RegisterEp12inbuffercontrolFieldFull1Shift = 31
	RegisterEp12inbuffercontrolFieldFull1Mask  = 0x80000000
)

// GetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp12inbuffercontrolType) GetFull1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp12inbuffercontrolFieldFull1Mask) != 0
}

// SetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp12inbuffercontrolType) SetFull1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp12inbuffercontrolFieldFull1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp12inbuffercontrolFieldFull1Mask)
	}
}

// RegisterEp12outbuffercontrolType Buffer control for both buffers of an endpoint. Fields ending in a _1 are for buffer 1. Fields ending in a _0 are for buffer 0. Buffer 1 controls are only valid if the endpoint is in double buffered mode.
type RegisterEp12outbuffercontrolType uint32

func (r *RegisterEp12outbuffercontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp12outbuffercontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp12outbuffercontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp12outbuffercontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp12outbuffercontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp12outbuffercontrolFieldLength0Shift = 0
	RegisterEp12outbuffercontrolFieldLength0Mask  = 0x3ff
)

// GetLength0 The length of the data in buffer 0.
func (r *RegisterEp12outbuffercontrolType) GetLength0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp12outbuffercontrolFieldLength0Mask) >> RegisterEp12outbuffercontrolFieldLength0Shift)
}

// SetLength0 The length of the data in buffer 0.
func (r *RegisterEp12outbuffercontrolType) SetLength0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp12outbuffercontrolFieldLength0Mask)|(uint32(value)<<RegisterEp12outbuffercontrolFieldLength0Shift))
}

const (
	RegisterEp12outbuffercontrolFieldAvailable0Shift = 10
	RegisterEp12outbuffercontrolFieldAvailable0Mask  = 0x400
)

// GetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp12outbuffercontrolType) GetAvailable0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp12outbuffercontrolFieldAvailable0Mask) != 0
}

// SetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp12outbuffercontrolType) SetAvailable0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp12outbuffercontrolFieldAvailable0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp12outbuffercontrolFieldAvailable0Mask)
	}
}

const (
	RegisterEp12outbuffercontrolFieldStallShift = 11
	RegisterEp12outbuffercontrolFieldStallMask  = 0x800
)

// GetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp12outbuffercontrolType) GetStall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp12outbuffercontrolFieldStallMask) != 0
}

// SetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp12outbuffercontrolType) SetStall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp12outbuffercontrolFieldStallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp12outbuffercontrolFieldStallMask)
	}
}

const (
	RegisterEp12outbuffercontrolFieldResetShift = 12
	RegisterEp12outbuffercontrolFieldResetMask  = 0x1000
)

// GetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp12outbuffercontrolType) GetReset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp12outbuffercontrolFieldResetMask) != 0
}

// SetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp12outbuffercontrolType) SetReset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp12outbuffercontrolFieldResetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp12outbuffercontrolFieldResetMask)
	}
}

const (
	RegisterEp12outbuffercontrolFieldPid0Shift = 13
	RegisterEp12outbuffercontrolFieldPid0Mask  = 0x2000
)

// GetPid0 The data pid of buffer 0.
func (r *RegisterEp12outbuffercontrolType) GetPid0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp12outbuffercontrolFieldPid0Mask) != 0
}

// SetPid0 The data pid of buffer 0.
func (r *RegisterEp12outbuffercontrolType) SetPid0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp12outbuffercontrolFieldPid0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp12outbuffercontrolFieldPid0Mask)
	}
}

const (
	RegisterEp12outbuffercontrolFieldLast0Shift = 14
	RegisterEp12outbuffercontrolFieldLast0Mask  = 0x4000
)

// GetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp12outbuffercontrolType) GetLast0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp12outbuffercontrolFieldLast0Mask) != 0
}

// SetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp12outbuffercontrolType) SetLast0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp12outbuffercontrolFieldLast0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp12outbuffercontrolFieldLast0Mask)
	}
}

const (
	RegisterEp12outbuffercontrolFieldFull0Shift = 15
	RegisterEp12outbuffercontrolFieldFull0Mask  = 0x8000
)

// GetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp12outbuffercontrolType) GetFull0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp12outbuffercontrolFieldFull0Mask) != 0
}

// SetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp12outbuffercontrolType) SetFull0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp12outbuffercontrolFieldFull0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp12outbuffercontrolFieldFull0Mask)
	}
}

const (
	RegisterEp12outbuffercontrolFieldLength1Shift = 16
	RegisterEp12outbuffercontrolFieldLength1Mask  = 0x3ff0000
)

// GetLength1 The length of the data in buffer 1.
func (r *RegisterEp12outbuffercontrolType) GetLength1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp12outbuffercontrolFieldLength1Mask) >> RegisterEp12outbuffercontrolFieldLength1Shift)
}

// SetLength1 The length of the data in buffer 1.
func (r *RegisterEp12outbuffercontrolType) SetLength1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp12outbuffercontrolFieldLength1Mask)|(uint32(value)<<RegisterEp12outbuffercontrolFieldLength1Shift))
}

const (
	RegisterEp12outbuffercontrolFieldAvailable1Shift = 26
	RegisterEp12outbuffercontrolFieldAvailable1Mask  = 0x4000000
)

// GetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp12outbuffercontrolType) GetAvailable1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp12outbuffercontrolFieldAvailable1Mask) != 0
}

// SetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp12outbuffercontrolType) SetAvailable1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp12outbuffercontrolFieldAvailable1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp12outbuffercontrolFieldAvailable1Mask)
	}
}

type RegisterEp12outbuffercontrolFieldDouble_buffer_iso_offsetEnumType uint8

const (
	RegisterEp12outbuffercontrolFieldDoublebufferisooffsetEnum128  RegisterEp12outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x0
	RegisterEp12outbuffercontrolFieldDoublebufferisooffsetEnum256  RegisterEp12outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x1
	RegisterEp12outbuffercontrolFieldDoublebufferisooffsetEnum512  RegisterEp12outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x2
	RegisterEp12outbuffercontrolFieldDoublebufferisooffsetEnum1024 RegisterEp12outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x3

	RegisterEp12outbuffercontrolFieldDoublebufferisooffsetShift = 27
	RegisterEp12outbuffercontrolFieldDoublebufferisooffsetMask  = 0x18000000
)

// GetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp12outbuffercontrolType) GetDoublebufferisooffset() RegisterEp12outbuffercontrolFieldDouble_buffer_iso_offsetEnumType {
	return RegisterEp12outbuffercontrolFieldDouble_buffer_iso_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp12outbuffercontrolFieldDoublebufferisooffsetMask) >> RegisterEp12outbuffercontrolFieldDoublebufferisooffsetShift)
}

// SetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp12outbuffercontrolType) SetDoublebufferisooffset(value RegisterEp12outbuffercontrolFieldDouble_buffer_iso_offsetEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp12outbuffercontrolFieldDoublebufferisooffsetMask)|(uint32(value)<<RegisterEp12outbuffercontrolFieldDoublebufferisooffsetShift))
}

const (
	RegisterEp12outbuffercontrolFieldPid1Shift = 29
	RegisterEp12outbuffercontrolFieldPid1Mask  = 0x20000000
)

// GetPid1 The data pid of buffer 1.
func (r *RegisterEp12outbuffercontrolType) GetPid1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp12outbuffercontrolFieldPid1Mask) != 0
}

// SetPid1 The data pid of buffer 1.
func (r *RegisterEp12outbuffercontrolType) SetPid1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp12outbuffercontrolFieldPid1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp12outbuffercontrolFieldPid1Mask)
	}
}

const (
	RegisterEp12outbuffercontrolFieldLast1Shift = 30
	RegisterEp12outbuffercontrolFieldLast1Mask  = 0x40000000
)

// GetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp12outbuffercontrolType) GetLast1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp12outbuffercontrolFieldLast1Mask) != 0
}

// SetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp12outbuffercontrolType) SetLast1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp12outbuffercontrolFieldLast1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp12outbuffercontrolFieldLast1Mask)
	}
}

const (
	RegisterEp12outbuffercontrolFieldFull1Shift = 31
	RegisterEp12outbuffercontrolFieldFull1Mask  = 0x80000000
)

// GetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp12outbuffercontrolType) GetFull1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp12outbuffercontrolFieldFull1Mask) != 0
}

// SetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp12outbuffercontrolType) SetFull1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp12outbuffercontrolFieldFull1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp12outbuffercontrolFieldFull1Mask)
	}
}

// RegisterEp13inbuffercontrolType Buffer control for both buffers of an endpoint. Fields ending in a _1 are for buffer 1. Fields ending in a _0 are for buffer 0. Buffer 1 controls are only valid if the endpoint is in double buffered mode.
type RegisterEp13inbuffercontrolType uint32

func (r *RegisterEp13inbuffercontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp13inbuffercontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp13inbuffercontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp13inbuffercontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp13inbuffercontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp13inbuffercontrolFieldLength0Shift = 0
	RegisterEp13inbuffercontrolFieldLength0Mask  = 0x3ff
)

// GetLength0 The length of the data in buffer 0.
func (r *RegisterEp13inbuffercontrolType) GetLength0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp13inbuffercontrolFieldLength0Mask) >> RegisterEp13inbuffercontrolFieldLength0Shift)
}

// SetLength0 The length of the data in buffer 0.
func (r *RegisterEp13inbuffercontrolType) SetLength0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp13inbuffercontrolFieldLength0Mask)|(uint32(value)<<RegisterEp13inbuffercontrolFieldLength0Shift))
}

const (
	RegisterEp13inbuffercontrolFieldAvailable0Shift = 10
	RegisterEp13inbuffercontrolFieldAvailable0Mask  = 0x400
)

// GetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp13inbuffercontrolType) GetAvailable0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp13inbuffercontrolFieldAvailable0Mask) != 0
}

// SetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp13inbuffercontrolType) SetAvailable0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp13inbuffercontrolFieldAvailable0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp13inbuffercontrolFieldAvailable0Mask)
	}
}

const (
	RegisterEp13inbuffercontrolFieldStallShift = 11
	RegisterEp13inbuffercontrolFieldStallMask  = 0x800
)

// GetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp13inbuffercontrolType) GetStall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp13inbuffercontrolFieldStallMask) != 0
}

// SetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp13inbuffercontrolType) SetStall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp13inbuffercontrolFieldStallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp13inbuffercontrolFieldStallMask)
	}
}

const (
	RegisterEp13inbuffercontrolFieldResetShift = 12
	RegisterEp13inbuffercontrolFieldResetMask  = 0x1000
)

// GetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp13inbuffercontrolType) GetReset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp13inbuffercontrolFieldResetMask) != 0
}

// SetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp13inbuffercontrolType) SetReset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp13inbuffercontrolFieldResetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp13inbuffercontrolFieldResetMask)
	}
}

const (
	RegisterEp13inbuffercontrolFieldPid0Shift = 13
	RegisterEp13inbuffercontrolFieldPid0Mask  = 0x2000
)

// GetPid0 The data pid of buffer 0.
func (r *RegisterEp13inbuffercontrolType) GetPid0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp13inbuffercontrolFieldPid0Mask) != 0
}

// SetPid0 The data pid of buffer 0.
func (r *RegisterEp13inbuffercontrolType) SetPid0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp13inbuffercontrolFieldPid0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp13inbuffercontrolFieldPid0Mask)
	}
}

const (
	RegisterEp13inbuffercontrolFieldLast0Shift = 14
	RegisterEp13inbuffercontrolFieldLast0Mask  = 0x4000
)

// GetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp13inbuffercontrolType) GetLast0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp13inbuffercontrolFieldLast0Mask) != 0
}

// SetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp13inbuffercontrolType) SetLast0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp13inbuffercontrolFieldLast0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp13inbuffercontrolFieldLast0Mask)
	}
}

const (
	RegisterEp13inbuffercontrolFieldFull0Shift = 15
	RegisterEp13inbuffercontrolFieldFull0Mask  = 0x8000
)

// GetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp13inbuffercontrolType) GetFull0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp13inbuffercontrolFieldFull0Mask) != 0
}

// SetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp13inbuffercontrolType) SetFull0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp13inbuffercontrolFieldFull0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp13inbuffercontrolFieldFull0Mask)
	}
}

const (
	RegisterEp13inbuffercontrolFieldLength1Shift = 16
	RegisterEp13inbuffercontrolFieldLength1Mask  = 0x3ff0000
)

// GetLength1 The length of the data in buffer 1.
func (r *RegisterEp13inbuffercontrolType) GetLength1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp13inbuffercontrolFieldLength1Mask) >> RegisterEp13inbuffercontrolFieldLength1Shift)
}

// SetLength1 The length of the data in buffer 1.
func (r *RegisterEp13inbuffercontrolType) SetLength1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp13inbuffercontrolFieldLength1Mask)|(uint32(value)<<RegisterEp13inbuffercontrolFieldLength1Shift))
}

const (
	RegisterEp13inbuffercontrolFieldAvailable1Shift = 26
	RegisterEp13inbuffercontrolFieldAvailable1Mask  = 0x4000000
)

// GetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp13inbuffercontrolType) GetAvailable1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp13inbuffercontrolFieldAvailable1Mask) != 0
}

// SetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp13inbuffercontrolType) SetAvailable1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp13inbuffercontrolFieldAvailable1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp13inbuffercontrolFieldAvailable1Mask)
	}
}

type RegisterEp13inbuffercontrolFieldDouble_buffer_iso_offsetEnumType uint8

const (
	RegisterEp13inbuffercontrolFieldDoublebufferisooffsetEnum128  RegisterEp13inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x0
	RegisterEp13inbuffercontrolFieldDoublebufferisooffsetEnum256  RegisterEp13inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x1
	RegisterEp13inbuffercontrolFieldDoublebufferisooffsetEnum512  RegisterEp13inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x2
	RegisterEp13inbuffercontrolFieldDoublebufferisooffsetEnum1024 RegisterEp13inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x3

	RegisterEp13inbuffercontrolFieldDoublebufferisooffsetShift = 27
	RegisterEp13inbuffercontrolFieldDoublebufferisooffsetMask  = 0x18000000
)

// GetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp13inbuffercontrolType) GetDoublebufferisooffset() RegisterEp13inbuffercontrolFieldDouble_buffer_iso_offsetEnumType {
	return RegisterEp13inbuffercontrolFieldDouble_buffer_iso_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp13inbuffercontrolFieldDoublebufferisooffsetMask) >> RegisterEp13inbuffercontrolFieldDoublebufferisooffsetShift)
}

// SetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp13inbuffercontrolType) SetDoublebufferisooffset(value RegisterEp13inbuffercontrolFieldDouble_buffer_iso_offsetEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp13inbuffercontrolFieldDoublebufferisooffsetMask)|(uint32(value)<<RegisterEp13inbuffercontrolFieldDoublebufferisooffsetShift))
}

const (
	RegisterEp13inbuffercontrolFieldPid1Shift = 29
	RegisterEp13inbuffercontrolFieldPid1Mask  = 0x20000000
)

// GetPid1 The data pid of buffer 1.
func (r *RegisterEp13inbuffercontrolType) GetPid1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp13inbuffercontrolFieldPid1Mask) != 0
}

// SetPid1 The data pid of buffer 1.
func (r *RegisterEp13inbuffercontrolType) SetPid1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp13inbuffercontrolFieldPid1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp13inbuffercontrolFieldPid1Mask)
	}
}

const (
	RegisterEp13inbuffercontrolFieldLast1Shift = 30
	RegisterEp13inbuffercontrolFieldLast1Mask  = 0x40000000
)

// GetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp13inbuffercontrolType) GetLast1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp13inbuffercontrolFieldLast1Mask) != 0
}

// SetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp13inbuffercontrolType) SetLast1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp13inbuffercontrolFieldLast1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp13inbuffercontrolFieldLast1Mask)
	}
}

const (
	RegisterEp13inbuffercontrolFieldFull1Shift = 31
	RegisterEp13inbuffercontrolFieldFull1Mask  = 0x80000000
)

// GetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp13inbuffercontrolType) GetFull1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp13inbuffercontrolFieldFull1Mask) != 0
}

// SetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp13inbuffercontrolType) SetFull1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp13inbuffercontrolFieldFull1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp13inbuffercontrolFieldFull1Mask)
	}
}

// RegisterEp13outbuffercontrolType Buffer control for both buffers of an endpoint. Fields ending in a _1 are for buffer 1. Fields ending in a _0 are for buffer 0. Buffer 1 controls are only valid if the endpoint is in double buffered mode.
type RegisterEp13outbuffercontrolType uint32

func (r *RegisterEp13outbuffercontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp13outbuffercontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp13outbuffercontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp13outbuffercontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp13outbuffercontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp13outbuffercontrolFieldLength0Shift = 0
	RegisterEp13outbuffercontrolFieldLength0Mask  = 0x3ff
)

// GetLength0 The length of the data in buffer 0.
func (r *RegisterEp13outbuffercontrolType) GetLength0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp13outbuffercontrolFieldLength0Mask) >> RegisterEp13outbuffercontrolFieldLength0Shift)
}

// SetLength0 The length of the data in buffer 0.
func (r *RegisterEp13outbuffercontrolType) SetLength0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp13outbuffercontrolFieldLength0Mask)|(uint32(value)<<RegisterEp13outbuffercontrolFieldLength0Shift))
}

const (
	RegisterEp13outbuffercontrolFieldAvailable0Shift = 10
	RegisterEp13outbuffercontrolFieldAvailable0Mask  = 0x400
)

// GetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp13outbuffercontrolType) GetAvailable0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp13outbuffercontrolFieldAvailable0Mask) != 0
}

// SetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp13outbuffercontrolType) SetAvailable0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp13outbuffercontrolFieldAvailable0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp13outbuffercontrolFieldAvailable0Mask)
	}
}

const (
	RegisterEp13outbuffercontrolFieldStallShift = 11
	RegisterEp13outbuffercontrolFieldStallMask  = 0x800
)

// GetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp13outbuffercontrolType) GetStall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp13outbuffercontrolFieldStallMask) != 0
}

// SetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp13outbuffercontrolType) SetStall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp13outbuffercontrolFieldStallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp13outbuffercontrolFieldStallMask)
	}
}

const (
	RegisterEp13outbuffercontrolFieldResetShift = 12
	RegisterEp13outbuffercontrolFieldResetMask  = 0x1000
)

// GetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp13outbuffercontrolType) GetReset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp13outbuffercontrolFieldResetMask) != 0
}

// SetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp13outbuffercontrolType) SetReset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp13outbuffercontrolFieldResetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp13outbuffercontrolFieldResetMask)
	}
}

const (
	RegisterEp13outbuffercontrolFieldPid0Shift = 13
	RegisterEp13outbuffercontrolFieldPid0Mask  = 0x2000
)

// GetPid0 The data pid of buffer 0.
func (r *RegisterEp13outbuffercontrolType) GetPid0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp13outbuffercontrolFieldPid0Mask) != 0
}

// SetPid0 The data pid of buffer 0.
func (r *RegisterEp13outbuffercontrolType) SetPid0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp13outbuffercontrolFieldPid0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp13outbuffercontrolFieldPid0Mask)
	}
}

const (
	RegisterEp13outbuffercontrolFieldLast0Shift = 14
	RegisterEp13outbuffercontrolFieldLast0Mask  = 0x4000
)

// GetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp13outbuffercontrolType) GetLast0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp13outbuffercontrolFieldLast0Mask) != 0
}

// SetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp13outbuffercontrolType) SetLast0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp13outbuffercontrolFieldLast0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp13outbuffercontrolFieldLast0Mask)
	}
}

const (
	RegisterEp13outbuffercontrolFieldFull0Shift = 15
	RegisterEp13outbuffercontrolFieldFull0Mask  = 0x8000
)

// GetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp13outbuffercontrolType) GetFull0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp13outbuffercontrolFieldFull0Mask) != 0
}

// SetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp13outbuffercontrolType) SetFull0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp13outbuffercontrolFieldFull0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp13outbuffercontrolFieldFull0Mask)
	}
}

const (
	RegisterEp13outbuffercontrolFieldLength1Shift = 16
	RegisterEp13outbuffercontrolFieldLength1Mask  = 0x3ff0000
)

// GetLength1 The length of the data in buffer 1.
func (r *RegisterEp13outbuffercontrolType) GetLength1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp13outbuffercontrolFieldLength1Mask) >> RegisterEp13outbuffercontrolFieldLength1Shift)
}

// SetLength1 The length of the data in buffer 1.
func (r *RegisterEp13outbuffercontrolType) SetLength1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp13outbuffercontrolFieldLength1Mask)|(uint32(value)<<RegisterEp13outbuffercontrolFieldLength1Shift))
}

const (
	RegisterEp13outbuffercontrolFieldAvailable1Shift = 26
	RegisterEp13outbuffercontrolFieldAvailable1Mask  = 0x4000000
)

// GetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp13outbuffercontrolType) GetAvailable1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp13outbuffercontrolFieldAvailable1Mask) != 0
}

// SetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp13outbuffercontrolType) SetAvailable1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp13outbuffercontrolFieldAvailable1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp13outbuffercontrolFieldAvailable1Mask)
	}
}

type RegisterEp13outbuffercontrolFieldDouble_buffer_iso_offsetEnumType uint8

const (
	RegisterEp13outbuffercontrolFieldDoublebufferisooffsetEnum128  RegisterEp13outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x0
	RegisterEp13outbuffercontrolFieldDoublebufferisooffsetEnum256  RegisterEp13outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x1
	RegisterEp13outbuffercontrolFieldDoublebufferisooffsetEnum512  RegisterEp13outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x2
	RegisterEp13outbuffercontrolFieldDoublebufferisooffsetEnum1024 RegisterEp13outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x3

	RegisterEp13outbuffercontrolFieldDoublebufferisooffsetShift = 27
	RegisterEp13outbuffercontrolFieldDoublebufferisooffsetMask  = 0x18000000
)

// GetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp13outbuffercontrolType) GetDoublebufferisooffset() RegisterEp13outbuffercontrolFieldDouble_buffer_iso_offsetEnumType {
	return RegisterEp13outbuffercontrolFieldDouble_buffer_iso_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp13outbuffercontrolFieldDoublebufferisooffsetMask) >> RegisterEp13outbuffercontrolFieldDoublebufferisooffsetShift)
}

// SetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp13outbuffercontrolType) SetDoublebufferisooffset(value RegisterEp13outbuffercontrolFieldDouble_buffer_iso_offsetEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp13outbuffercontrolFieldDoublebufferisooffsetMask)|(uint32(value)<<RegisterEp13outbuffercontrolFieldDoublebufferisooffsetShift))
}

const (
	RegisterEp13outbuffercontrolFieldPid1Shift = 29
	RegisterEp13outbuffercontrolFieldPid1Mask  = 0x20000000
)

// GetPid1 The data pid of buffer 1.
func (r *RegisterEp13outbuffercontrolType) GetPid1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp13outbuffercontrolFieldPid1Mask) != 0
}

// SetPid1 The data pid of buffer 1.
func (r *RegisterEp13outbuffercontrolType) SetPid1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp13outbuffercontrolFieldPid1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp13outbuffercontrolFieldPid1Mask)
	}
}

const (
	RegisterEp13outbuffercontrolFieldLast1Shift = 30
	RegisterEp13outbuffercontrolFieldLast1Mask  = 0x40000000
)

// GetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp13outbuffercontrolType) GetLast1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp13outbuffercontrolFieldLast1Mask) != 0
}

// SetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp13outbuffercontrolType) SetLast1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp13outbuffercontrolFieldLast1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp13outbuffercontrolFieldLast1Mask)
	}
}

const (
	RegisterEp13outbuffercontrolFieldFull1Shift = 31
	RegisterEp13outbuffercontrolFieldFull1Mask  = 0x80000000
)

// GetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp13outbuffercontrolType) GetFull1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp13outbuffercontrolFieldFull1Mask) != 0
}

// SetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp13outbuffercontrolType) SetFull1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp13outbuffercontrolFieldFull1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp13outbuffercontrolFieldFull1Mask)
	}
}

// RegisterEp14inbuffercontrolType Buffer control for both buffers of an endpoint. Fields ending in a _1 are for buffer 1. Fields ending in a _0 are for buffer 0. Buffer 1 controls are only valid if the endpoint is in double buffered mode.
type RegisterEp14inbuffercontrolType uint32

func (r *RegisterEp14inbuffercontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp14inbuffercontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp14inbuffercontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp14inbuffercontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp14inbuffercontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp14inbuffercontrolFieldLength0Shift = 0
	RegisterEp14inbuffercontrolFieldLength0Mask  = 0x3ff
)

// GetLength0 The length of the data in buffer 0.
func (r *RegisterEp14inbuffercontrolType) GetLength0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp14inbuffercontrolFieldLength0Mask) >> RegisterEp14inbuffercontrolFieldLength0Shift)
}

// SetLength0 The length of the data in buffer 0.
func (r *RegisterEp14inbuffercontrolType) SetLength0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp14inbuffercontrolFieldLength0Mask)|(uint32(value)<<RegisterEp14inbuffercontrolFieldLength0Shift))
}

const (
	RegisterEp14inbuffercontrolFieldAvailable0Shift = 10
	RegisterEp14inbuffercontrolFieldAvailable0Mask  = 0x400
)

// GetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp14inbuffercontrolType) GetAvailable0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp14inbuffercontrolFieldAvailable0Mask) != 0
}

// SetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp14inbuffercontrolType) SetAvailable0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp14inbuffercontrolFieldAvailable0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp14inbuffercontrolFieldAvailable0Mask)
	}
}

const (
	RegisterEp14inbuffercontrolFieldStallShift = 11
	RegisterEp14inbuffercontrolFieldStallMask  = 0x800
)

// GetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp14inbuffercontrolType) GetStall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp14inbuffercontrolFieldStallMask) != 0
}

// SetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp14inbuffercontrolType) SetStall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp14inbuffercontrolFieldStallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp14inbuffercontrolFieldStallMask)
	}
}

const (
	RegisterEp14inbuffercontrolFieldResetShift = 12
	RegisterEp14inbuffercontrolFieldResetMask  = 0x1000
)

// GetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp14inbuffercontrolType) GetReset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp14inbuffercontrolFieldResetMask) != 0
}

// SetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp14inbuffercontrolType) SetReset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp14inbuffercontrolFieldResetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp14inbuffercontrolFieldResetMask)
	}
}

const (
	RegisterEp14inbuffercontrolFieldPid0Shift = 13
	RegisterEp14inbuffercontrolFieldPid0Mask  = 0x2000
)

// GetPid0 The data pid of buffer 0.
func (r *RegisterEp14inbuffercontrolType) GetPid0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp14inbuffercontrolFieldPid0Mask) != 0
}

// SetPid0 The data pid of buffer 0.
func (r *RegisterEp14inbuffercontrolType) SetPid0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp14inbuffercontrolFieldPid0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp14inbuffercontrolFieldPid0Mask)
	}
}

const (
	RegisterEp14inbuffercontrolFieldLast0Shift = 14
	RegisterEp14inbuffercontrolFieldLast0Mask  = 0x4000
)

// GetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp14inbuffercontrolType) GetLast0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp14inbuffercontrolFieldLast0Mask) != 0
}

// SetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp14inbuffercontrolType) SetLast0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp14inbuffercontrolFieldLast0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp14inbuffercontrolFieldLast0Mask)
	}
}

const (
	RegisterEp14inbuffercontrolFieldFull0Shift = 15
	RegisterEp14inbuffercontrolFieldFull0Mask  = 0x8000
)

// GetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp14inbuffercontrolType) GetFull0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp14inbuffercontrolFieldFull0Mask) != 0
}

// SetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp14inbuffercontrolType) SetFull0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp14inbuffercontrolFieldFull0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp14inbuffercontrolFieldFull0Mask)
	}
}

const (
	RegisterEp14inbuffercontrolFieldLength1Shift = 16
	RegisterEp14inbuffercontrolFieldLength1Mask  = 0x3ff0000
)

// GetLength1 The length of the data in buffer 1.
func (r *RegisterEp14inbuffercontrolType) GetLength1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp14inbuffercontrolFieldLength1Mask) >> RegisterEp14inbuffercontrolFieldLength1Shift)
}

// SetLength1 The length of the data in buffer 1.
func (r *RegisterEp14inbuffercontrolType) SetLength1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp14inbuffercontrolFieldLength1Mask)|(uint32(value)<<RegisterEp14inbuffercontrolFieldLength1Shift))
}

const (
	RegisterEp14inbuffercontrolFieldAvailable1Shift = 26
	RegisterEp14inbuffercontrolFieldAvailable1Mask  = 0x4000000
)

// GetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp14inbuffercontrolType) GetAvailable1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp14inbuffercontrolFieldAvailable1Mask) != 0
}

// SetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp14inbuffercontrolType) SetAvailable1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp14inbuffercontrolFieldAvailable1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp14inbuffercontrolFieldAvailable1Mask)
	}
}

type RegisterEp14inbuffercontrolFieldDouble_buffer_iso_offsetEnumType uint8

const (
	RegisterEp14inbuffercontrolFieldDoublebufferisooffsetEnum128  RegisterEp14inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x0
	RegisterEp14inbuffercontrolFieldDoublebufferisooffsetEnum256  RegisterEp14inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x1
	RegisterEp14inbuffercontrolFieldDoublebufferisooffsetEnum512  RegisterEp14inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x2
	RegisterEp14inbuffercontrolFieldDoublebufferisooffsetEnum1024 RegisterEp14inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x3

	RegisterEp14inbuffercontrolFieldDoublebufferisooffsetShift = 27
	RegisterEp14inbuffercontrolFieldDoublebufferisooffsetMask  = 0x18000000
)

// GetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp14inbuffercontrolType) GetDoublebufferisooffset() RegisterEp14inbuffercontrolFieldDouble_buffer_iso_offsetEnumType {
	return RegisterEp14inbuffercontrolFieldDouble_buffer_iso_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp14inbuffercontrolFieldDoublebufferisooffsetMask) >> RegisterEp14inbuffercontrolFieldDoublebufferisooffsetShift)
}

// SetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp14inbuffercontrolType) SetDoublebufferisooffset(value RegisterEp14inbuffercontrolFieldDouble_buffer_iso_offsetEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp14inbuffercontrolFieldDoublebufferisooffsetMask)|(uint32(value)<<RegisterEp14inbuffercontrolFieldDoublebufferisooffsetShift))
}

const (
	RegisterEp14inbuffercontrolFieldPid1Shift = 29
	RegisterEp14inbuffercontrolFieldPid1Mask  = 0x20000000
)

// GetPid1 The data pid of buffer 1.
func (r *RegisterEp14inbuffercontrolType) GetPid1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp14inbuffercontrolFieldPid1Mask) != 0
}

// SetPid1 The data pid of buffer 1.
func (r *RegisterEp14inbuffercontrolType) SetPid1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp14inbuffercontrolFieldPid1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp14inbuffercontrolFieldPid1Mask)
	}
}

const (
	RegisterEp14inbuffercontrolFieldLast1Shift = 30
	RegisterEp14inbuffercontrolFieldLast1Mask  = 0x40000000
)

// GetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp14inbuffercontrolType) GetLast1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp14inbuffercontrolFieldLast1Mask) != 0
}

// SetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp14inbuffercontrolType) SetLast1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp14inbuffercontrolFieldLast1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp14inbuffercontrolFieldLast1Mask)
	}
}

const (
	RegisterEp14inbuffercontrolFieldFull1Shift = 31
	RegisterEp14inbuffercontrolFieldFull1Mask  = 0x80000000
)

// GetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp14inbuffercontrolType) GetFull1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp14inbuffercontrolFieldFull1Mask) != 0
}

// SetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp14inbuffercontrolType) SetFull1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp14inbuffercontrolFieldFull1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp14inbuffercontrolFieldFull1Mask)
	}
}

// RegisterEp14outbuffercontrolType Buffer control for both buffers of an endpoint. Fields ending in a _1 are for buffer 1. Fields ending in a _0 are for buffer 0. Buffer 1 controls are only valid if the endpoint is in double buffered mode.
type RegisterEp14outbuffercontrolType uint32

func (r *RegisterEp14outbuffercontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp14outbuffercontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp14outbuffercontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp14outbuffercontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp14outbuffercontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp14outbuffercontrolFieldLength0Shift = 0
	RegisterEp14outbuffercontrolFieldLength0Mask  = 0x3ff
)

// GetLength0 The length of the data in buffer 0.
func (r *RegisterEp14outbuffercontrolType) GetLength0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp14outbuffercontrolFieldLength0Mask) >> RegisterEp14outbuffercontrolFieldLength0Shift)
}

// SetLength0 The length of the data in buffer 0.
func (r *RegisterEp14outbuffercontrolType) SetLength0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp14outbuffercontrolFieldLength0Mask)|(uint32(value)<<RegisterEp14outbuffercontrolFieldLength0Shift))
}

const (
	RegisterEp14outbuffercontrolFieldAvailable0Shift = 10
	RegisterEp14outbuffercontrolFieldAvailable0Mask  = 0x400
)

// GetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp14outbuffercontrolType) GetAvailable0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp14outbuffercontrolFieldAvailable0Mask) != 0
}

// SetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp14outbuffercontrolType) SetAvailable0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp14outbuffercontrolFieldAvailable0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp14outbuffercontrolFieldAvailable0Mask)
	}
}

const (
	RegisterEp14outbuffercontrolFieldStallShift = 11
	RegisterEp14outbuffercontrolFieldStallMask  = 0x800
)

// GetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp14outbuffercontrolType) GetStall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp14outbuffercontrolFieldStallMask) != 0
}

// SetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp14outbuffercontrolType) SetStall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp14outbuffercontrolFieldStallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp14outbuffercontrolFieldStallMask)
	}
}

const (
	RegisterEp14outbuffercontrolFieldResetShift = 12
	RegisterEp14outbuffercontrolFieldResetMask  = 0x1000
)

// GetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp14outbuffercontrolType) GetReset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp14outbuffercontrolFieldResetMask) != 0
}

// SetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp14outbuffercontrolType) SetReset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp14outbuffercontrolFieldResetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp14outbuffercontrolFieldResetMask)
	}
}

const (
	RegisterEp14outbuffercontrolFieldPid0Shift = 13
	RegisterEp14outbuffercontrolFieldPid0Mask  = 0x2000
)

// GetPid0 The data pid of buffer 0.
func (r *RegisterEp14outbuffercontrolType) GetPid0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp14outbuffercontrolFieldPid0Mask) != 0
}

// SetPid0 The data pid of buffer 0.
func (r *RegisterEp14outbuffercontrolType) SetPid0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp14outbuffercontrolFieldPid0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp14outbuffercontrolFieldPid0Mask)
	}
}

const (
	RegisterEp14outbuffercontrolFieldLast0Shift = 14
	RegisterEp14outbuffercontrolFieldLast0Mask  = 0x4000
)

// GetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp14outbuffercontrolType) GetLast0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp14outbuffercontrolFieldLast0Mask) != 0
}

// SetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp14outbuffercontrolType) SetLast0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp14outbuffercontrolFieldLast0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp14outbuffercontrolFieldLast0Mask)
	}
}

const (
	RegisterEp14outbuffercontrolFieldFull0Shift = 15
	RegisterEp14outbuffercontrolFieldFull0Mask  = 0x8000
)

// GetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp14outbuffercontrolType) GetFull0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp14outbuffercontrolFieldFull0Mask) != 0
}

// SetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp14outbuffercontrolType) SetFull0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp14outbuffercontrolFieldFull0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp14outbuffercontrolFieldFull0Mask)
	}
}

const (
	RegisterEp14outbuffercontrolFieldLength1Shift = 16
	RegisterEp14outbuffercontrolFieldLength1Mask  = 0x3ff0000
)

// GetLength1 The length of the data in buffer 1.
func (r *RegisterEp14outbuffercontrolType) GetLength1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp14outbuffercontrolFieldLength1Mask) >> RegisterEp14outbuffercontrolFieldLength1Shift)
}

// SetLength1 The length of the data in buffer 1.
func (r *RegisterEp14outbuffercontrolType) SetLength1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp14outbuffercontrolFieldLength1Mask)|(uint32(value)<<RegisterEp14outbuffercontrolFieldLength1Shift))
}

const (
	RegisterEp14outbuffercontrolFieldAvailable1Shift = 26
	RegisterEp14outbuffercontrolFieldAvailable1Mask  = 0x4000000
)

// GetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp14outbuffercontrolType) GetAvailable1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp14outbuffercontrolFieldAvailable1Mask) != 0
}

// SetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp14outbuffercontrolType) SetAvailable1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp14outbuffercontrolFieldAvailable1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp14outbuffercontrolFieldAvailable1Mask)
	}
}

type RegisterEp14outbuffercontrolFieldDouble_buffer_iso_offsetEnumType uint8

const (
	RegisterEp14outbuffercontrolFieldDoublebufferisooffsetEnum128  RegisterEp14outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x0
	RegisterEp14outbuffercontrolFieldDoublebufferisooffsetEnum256  RegisterEp14outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x1
	RegisterEp14outbuffercontrolFieldDoublebufferisooffsetEnum512  RegisterEp14outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x2
	RegisterEp14outbuffercontrolFieldDoublebufferisooffsetEnum1024 RegisterEp14outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x3

	RegisterEp14outbuffercontrolFieldDoublebufferisooffsetShift = 27
	RegisterEp14outbuffercontrolFieldDoublebufferisooffsetMask  = 0x18000000
)

// GetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp14outbuffercontrolType) GetDoublebufferisooffset() RegisterEp14outbuffercontrolFieldDouble_buffer_iso_offsetEnumType {
	return RegisterEp14outbuffercontrolFieldDouble_buffer_iso_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp14outbuffercontrolFieldDoublebufferisooffsetMask) >> RegisterEp14outbuffercontrolFieldDoublebufferisooffsetShift)
}

// SetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp14outbuffercontrolType) SetDoublebufferisooffset(value RegisterEp14outbuffercontrolFieldDouble_buffer_iso_offsetEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp14outbuffercontrolFieldDoublebufferisooffsetMask)|(uint32(value)<<RegisterEp14outbuffercontrolFieldDoublebufferisooffsetShift))
}

const (
	RegisterEp14outbuffercontrolFieldPid1Shift = 29
	RegisterEp14outbuffercontrolFieldPid1Mask  = 0x20000000
)

// GetPid1 The data pid of buffer 1.
func (r *RegisterEp14outbuffercontrolType) GetPid1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp14outbuffercontrolFieldPid1Mask) != 0
}

// SetPid1 The data pid of buffer 1.
func (r *RegisterEp14outbuffercontrolType) SetPid1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp14outbuffercontrolFieldPid1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp14outbuffercontrolFieldPid1Mask)
	}
}

const (
	RegisterEp14outbuffercontrolFieldLast1Shift = 30
	RegisterEp14outbuffercontrolFieldLast1Mask  = 0x40000000
)

// GetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp14outbuffercontrolType) GetLast1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp14outbuffercontrolFieldLast1Mask) != 0
}

// SetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp14outbuffercontrolType) SetLast1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp14outbuffercontrolFieldLast1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp14outbuffercontrolFieldLast1Mask)
	}
}

const (
	RegisterEp14outbuffercontrolFieldFull1Shift = 31
	RegisterEp14outbuffercontrolFieldFull1Mask  = 0x80000000
)

// GetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp14outbuffercontrolType) GetFull1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp14outbuffercontrolFieldFull1Mask) != 0
}

// SetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp14outbuffercontrolType) SetFull1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp14outbuffercontrolFieldFull1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp14outbuffercontrolFieldFull1Mask)
	}
}

// RegisterEp15inbuffercontrolType Buffer control for both buffers of an endpoint. Fields ending in a _1 are for buffer 1. Fields ending in a _0 are for buffer 0. Buffer 1 controls are only valid if the endpoint is in double buffered mode.
type RegisterEp15inbuffercontrolType uint32

func (r *RegisterEp15inbuffercontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp15inbuffercontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp15inbuffercontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp15inbuffercontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp15inbuffercontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp15inbuffercontrolFieldLength0Shift = 0
	RegisterEp15inbuffercontrolFieldLength0Mask  = 0x3ff
)

// GetLength0 The length of the data in buffer 0.
func (r *RegisterEp15inbuffercontrolType) GetLength0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp15inbuffercontrolFieldLength0Mask) >> RegisterEp15inbuffercontrolFieldLength0Shift)
}

// SetLength0 The length of the data in buffer 0.
func (r *RegisterEp15inbuffercontrolType) SetLength0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp15inbuffercontrolFieldLength0Mask)|(uint32(value)<<RegisterEp15inbuffercontrolFieldLength0Shift))
}

const (
	RegisterEp15inbuffercontrolFieldAvailable0Shift = 10
	RegisterEp15inbuffercontrolFieldAvailable0Mask  = 0x400
)

// GetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp15inbuffercontrolType) GetAvailable0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp15inbuffercontrolFieldAvailable0Mask) != 0
}

// SetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp15inbuffercontrolType) SetAvailable0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp15inbuffercontrolFieldAvailable0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp15inbuffercontrolFieldAvailable0Mask)
	}
}

const (
	RegisterEp15inbuffercontrolFieldStallShift = 11
	RegisterEp15inbuffercontrolFieldStallMask  = 0x800
)

// GetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp15inbuffercontrolType) GetStall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp15inbuffercontrolFieldStallMask) != 0
}

// SetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp15inbuffercontrolType) SetStall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp15inbuffercontrolFieldStallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp15inbuffercontrolFieldStallMask)
	}
}

const (
	RegisterEp15inbuffercontrolFieldResetShift = 12
	RegisterEp15inbuffercontrolFieldResetMask  = 0x1000
)

// GetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp15inbuffercontrolType) GetReset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp15inbuffercontrolFieldResetMask) != 0
}

// SetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp15inbuffercontrolType) SetReset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp15inbuffercontrolFieldResetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp15inbuffercontrolFieldResetMask)
	}
}

const (
	RegisterEp15inbuffercontrolFieldPid0Shift = 13
	RegisterEp15inbuffercontrolFieldPid0Mask  = 0x2000
)

// GetPid0 The data pid of buffer 0.
func (r *RegisterEp15inbuffercontrolType) GetPid0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp15inbuffercontrolFieldPid0Mask) != 0
}

// SetPid0 The data pid of buffer 0.
func (r *RegisterEp15inbuffercontrolType) SetPid0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp15inbuffercontrolFieldPid0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp15inbuffercontrolFieldPid0Mask)
	}
}

const (
	RegisterEp15inbuffercontrolFieldLast0Shift = 14
	RegisterEp15inbuffercontrolFieldLast0Mask  = 0x4000
)

// GetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp15inbuffercontrolType) GetLast0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp15inbuffercontrolFieldLast0Mask) != 0
}

// SetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp15inbuffercontrolType) SetLast0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp15inbuffercontrolFieldLast0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp15inbuffercontrolFieldLast0Mask)
	}
}

const (
	RegisterEp15inbuffercontrolFieldFull0Shift = 15
	RegisterEp15inbuffercontrolFieldFull0Mask  = 0x8000
)

// GetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp15inbuffercontrolType) GetFull0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp15inbuffercontrolFieldFull0Mask) != 0
}

// SetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp15inbuffercontrolType) SetFull0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp15inbuffercontrolFieldFull0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp15inbuffercontrolFieldFull0Mask)
	}
}

const (
	RegisterEp15inbuffercontrolFieldLength1Shift = 16
	RegisterEp15inbuffercontrolFieldLength1Mask  = 0x3ff0000
)

// GetLength1 The length of the data in buffer 1.
func (r *RegisterEp15inbuffercontrolType) GetLength1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp15inbuffercontrolFieldLength1Mask) >> RegisterEp15inbuffercontrolFieldLength1Shift)
}

// SetLength1 The length of the data in buffer 1.
func (r *RegisterEp15inbuffercontrolType) SetLength1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp15inbuffercontrolFieldLength1Mask)|(uint32(value)<<RegisterEp15inbuffercontrolFieldLength1Shift))
}

const (
	RegisterEp15inbuffercontrolFieldAvailable1Shift = 26
	RegisterEp15inbuffercontrolFieldAvailable1Mask  = 0x4000000
)

// GetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp15inbuffercontrolType) GetAvailable1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp15inbuffercontrolFieldAvailable1Mask) != 0
}

// SetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp15inbuffercontrolType) SetAvailable1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp15inbuffercontrolFieldAvailable1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp15inbuffercontrolFieldAvailable1Mask)
	}
}

type RegisterEp15inbuffercontrolFieldDouble_buffer_iso_offsetEnumType uint8

const (
	RegisterEp15inbuffercontrolFieldDoublebufferisooffsetEnum128  RegisterEp15inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x0
	RegisterEp15inbuffercontrolFieldDoublebufferisooffsetEnum256  RegisterEp15inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x1
	RegisterEp15inbuffercontrolFieldDoublebufferisooffsetEnum512  RegisterEp15inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x2
	RegisterEp15inbuffercontrolFieldDoublebufferisooffsetEnum1024 RegisterEp15inbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x3

	RegisterEp15inbuffercontrolFieldDoublebufferisooffsetShift = 27
	RegisterEp15inbuffercontrolFieldDoublebufferisooffsetMask  = 0x18000000
)

// GetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp15inbuffercontrolType) GetDoublebufferisooffset() RegisterEp15inbuffercontrolFieldDouble_buffer_iso_offsetEnumType {
	return RegisterEp15inbuffercontrolFieldDouble_buffer_iso_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp15inbuffercontrolFieldDoublebufferisooffsetMask) >> RegisterEp15inbuffercontrolFieldDoublebufferisooffsetShift)
}

// SetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp15inbuffercontrolType) SetDoublebufferisooffset(value RegisterEp15inbuffercontrolFieldDouble_buffer_iso_offsetEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp15inbuffercontrolFieldDoublebufferisooffsetMask)|(uint32(value)<<RegisterEp15inbuffercontrolFieldDoublebufferisooffsetShift))
}

const (
	RegisterEp15inbuffercontrolFieldPid1Shift = 29
	RegisterEp15inbuffercontrolFieldPid1Mask  = 0x20000000
)

// GetPid1 The data pid of buffer 1.
func (r *RegisterEp15inbuffercontrolType) GetPid1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp15inbuffercontrolFieldPid1Mask) != 0
}

// SetPid1 The data pid of buffer 1.
func (r *RegisterEp15inbuffercontrolType) SetPid1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp15inbuffercontrolFieldPid1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp15inbuffercontrolFieldPid1Mask)
	}
}

const (
	RegisterEp15inbuffercontrolFieldLast1Shift = 30
	RegisterEp15inbuffercontrolFieldLast1Mask  = 0x40000000
)

// GetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp15inbuffercontrolType) GetLast1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp15inbuffercontrolFieldLast1Mask) != 0
}

// SetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp15inbuffercontrolType) SetLast1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp15inbuffercontrolFieldLast1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp15inbuffercontrolFieldLast1Mask)
	}
}

const (
	RegisterEp15inbuffercontrolFieldFull1Shift = 31
	RegisterEp15inbuffercontrolFieldFull1Mask  = 0x80000000
)

// GetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp15inbuffercontrolType) GetFull1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp15inbuffercontrolFieldFull1Mask) != 0
}

// SetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp15inbuffercontrolType) SetFull1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp15inbuffercontrolFieldFull1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp15inbuffercontrolFieldFull1Mask)
	}
}

// RegisterEp15outbuffercontrolType Buffer control for both buffers of an endpoint. Fields ending in a _1 are for buffer 1. Fields ending in a _0 are for buffer 0. Buffer 1 controls are only valid if the endpoint is in double buffered mode.
type RegisterEp15outbuffercontrolType uint32

func (r *RegisterEp15outbuffercontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp15outbuffercontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp15outbuffercontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp15outbuffercontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp15outbuffercontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp15outbuffercontrolFieldLength0Shift = 0
	RegisterEp15outbuffercontrolFieldLength0Mask  = 0x3ff
)

// GetLength0 The length of the data in buffer 0.
func (r *RegisterEp15outbuffercontrolType) GetLength0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp15outbuffercontrolFieldLength0Mask) >> RegisterEp15outbuffercontrolFieldLength0Shift)
}

// SetLength0 The length of the data in buffer 0.
func (r *RegisterEp15outbuffercontrolType) SetLength0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp15outbuffercontrolFieldLength0Mask)|(uint32(value)<<RegisterEp15outbuffercontrolFieldLength0Shift))
}

const (
	RegisterEp15outbuffercontrolFieldAvailable0Shift = 10
	RegisterEp15outbuffercontrolFieldAvailable0Mask  = 0x400
)

// GetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp15outbuffercontrolType) GetAvailable0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp15outbuffercontrolFieldAvailable0Mask) != 0
}

// SetAvailable0 Buffer 0 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp15outbuffercontrolType) SetAvailable0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp15outbuffercontrolFieldAvailable0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp15outbuffercontrolFieldAvailable0Mask)
	}
}

const (
	RegisterEp15outbuffercontrolFieldStallShift = 11
	RegisterEp15outbuffercontrolFieldStallMask  = 0x800
)

// GetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp15outbuffercontrolType) GetStall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp15outbuffercontrolFieldStallMask) != 0
}

// SetStall Reply with a stall (valid for both buffers).
func (r *RegisterEp15outbuffercontrolType) SetStall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp15outbuffercontrolFieldStallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp15outbuffercontrolFieldStallMask)
	}
}

const (
	RegisterEp15outbuffercontrolFieldResetShift = 12
	RegisterEp15outbuffercontrolFieldResetMask  = 0x1000
)

// GetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp15outbuffercontrolType) GetReset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp15outbuffercontrolFieldResetMask) != 0
}

// SetReset Reset the buffer selector to buffer 0.
func (r *RegisterEp15outbuffercontrolType) SetReset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp15outbuffercontrolFieldResetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp15outbuffercontrolFieldResetMask)
	}
}

const (
	RegisterEp15outbuffercontrolFieldPid0Shift = 13
	RegisterEp15outbuffercontrolFieldPid0Mask  = 0x2000
)

// GetPid0 The data pid of buffer 0.
func (r *RegisterEp15outbuffercontrolType) GetPid0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp15outbuffercontrolFieldPid0Mask) != 0
}

// SetPid0 The data pid of buffer 0.
func (r *RegisterEp15outbuffercontrolType) SetPid0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp15outbuffercontrolFieldPid0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp15outbuffercontrolFieldPid0Mask)
	}
}

const (
	RegisterEp15outbuffercontrolFieldLast0Shift = 14
	RegisterEp15outbuffercontrolFieldLast0Mask  = 0x4000
)

// GetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp15outbuffercontrolType) GetLast0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp15outbuffercontrolFieldLast0Mask) != 0
}

// SetLast0 Buffer 0 is the last buffer of the transfer.
func (r *RegisterEp15outbuffercontrolType) SetLast0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp15outbuffercontrolFieldLast0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp15outbuffercontrolFieldLast0Mask)
	}
}

const (
	RegisterEp15outbuffercontrolFieldFull0Shift = 15
	RegisterEp15outbuffercontrolFieldFull0Mask  = 0x8000
)

// GetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp15outbuffercontrolType) GetFull0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp15outbuffercontrolFieldFull0Mask) != 0
}

// SetFull0 Buffer 0 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp15outbuffercontrolType) SetFull0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp15outbuffercontrolFieldFull0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp15outbuffercontrolFieldFull0Mask)
	}
}

const (
	RegisterEp15outbuffercontrolFieldLength1Shift = 16
	RegisterEp15outbuffercontrolFieldLength1Mask  = 0x3ff0000
)

// GetLength1 The length of the data in buffer 1.
func (r *RegisterEp15outbuffercontrolType) GetLength1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEp15outbuffercontrolFieldLength1Mask) >> RegisterEp15outbuffercontrolFieldLength1Shift)
}

// SetLength1 The length of the data in buffer 1.
func (r *RegisterEp15outbuffercontrolType) SetLength1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp15outbuffercontrolFieldLength1Mask)|(uint32(value)<<RegisterEp15outbuffercontrolFieldLength1Shift))
}

const (
	RegisterEp15outbuffercontrolFieldAvailable1Shift = 26
	RegisterEp15outbuffercontrolFieldAvailable1Mask  = 0x4000000
)

// GetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp15outbuffercontrolType) GetAvailable1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp15outbuffercontrolFieldAvailable1Mask) != 0
}

// SetAvailable1 Buffer 1 is available. This bit is set to indicate the buffer can be used by the controller. The controller clears the available bit when writing the status back.
func (r *RegisterEp15outbuffercontrolType) SetAvailable1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp15outbuffercontrolFieldAvailable1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp15outbuffercontrolFieldAvailable1Mask)
	}
}

type RegisterEp15outbuffercontrolFieldDouble_buffer_iso_offsetEnumType uint8

const (
	RegisterEp15outbuffercontrolFieldDoublebufferisooffsetEnum128  RegisterEp15outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x0
	RegisterEp15outbuffercontrolFieldDoublebufferisooffsetEnum256  RegisterEp15outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x1
	RegisterEp15outbuffercontrolFieldDoublebufferisooffsetEnum512  RegisterEp15outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x2
	RegisterEp15outbuffercontrolFieldDoublebufferisooffsetEnum1024 RegisterEp15outbuffercontrolFieldDouble_buffer_iso_offsetEnumType = 0x3

	RegisterEp15outbuffercontrolFieldDoublebufferisooffsetShift = 27
	RegisterEp15outbuffercontrolFieldDoublebufferisooffsetMask  = 0x18000000
)

// GetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp15outbuffercontrolType) GetDoublebufferisooffset() RegisterEp15outbuffercontrolFieldDouble_buffer_iso_offsetEnumType {
	return RegisterEp15outbuffercontrolFieldDouble_buffer_iso_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEp15outbuffercontrolFieldDoublebufferisooffsetMask) >> RegisterEp15outbuffercontrolFieldDoublebufferisooffsetShift)
}

// SetDoublebufferisooffset The number of bytes buffer 1 is offset from buffer 0 in Isochronous mode. Only valid in double buffered mode for an Isochronous endpoint. For a non Isochronous endpoint the offset is always 64 bytes.
func (r *RegisterEp15outbuffercontrolType) SetDoublebufferisooffset(value RegisterEp15outbuffercontrolFieldDouble_buffer_iso_offsetEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp15outbuffercontrolFieldDoublebufferisooffsetMask)|(uint32(value)<<RegisterEp15outbuffercontrolFieldDoublebufferisooffsetShift))
}

const (
	RegisterEp15outbuffercontrolFieldPid1Shift = 29
	RegisterEp15outbuffercontrolFieldPid1Mask  = 0x20000000
)

// GetPid1 The data pid of buffer 1.
func (r *RegisterEp15outbuffercontrolType) GetPid1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp15outbuffercontrolFieldPid1Mask) != 0
}

// SetPid1 The data pid of buffer 1.
func (r *RegisterEp15outbuffercontrolType) SetPid1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp15outbuffercontrolFieldPid1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp15outbuffercontrolFieldPid1Mask)
	}
}

const (
	RegisterEp15outbuffercontrolFieldLast1Shift = 30
	RegisterEp15outbuffercontrolFieldLast1Mask  = 0x40000000
)

// GetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp15outbuffercontrolType) GetLast1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp15outbuffercontrolFieldLast1Mask) != 0
}

// SetLast1 Buffer 1 is the last buffer of the transfer.
func (r *RegisterEp15outbuffercontrolType) SetLast1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp15outbuffercontrolFieldLast1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp15outbuffercontrolFieldLast1Mask)
	}
}

const (
	RegisterEp15outbuffercontrolFieldFull1Shift = 31
	RegisterEp15outbuffercontrolFieldFull1Mask  = 0x80000000
)

// GetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp15outbuffercontrolType) GetFull1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp15outbuffercontrolFieldFull1Mask) != 0
}

// SetFull1 Buffer 1 is full. For an IN transfer (TX to the host) the bit is set to indicate the data is valid. For an OUT transfer (RX from the host) this bit should be left as a 0. The host will set it when it has filled the buffer with data.
func (r *RegisterEp15outbuffercontrolType) SetFull1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp15outbuffercontrolFieldFull1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp15outbuffercontrolFieldFull1Mask)
	}
}
