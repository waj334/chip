//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package usb_analog

import (
	"unsafe"
	"volatile"
)

var (
	UsbAnalog = (*_usbAnalog)(unsafe.Pointer(uintptr(0x400d8000)))
)

type _usbAnalog struct {
	_                  [416]byte
	Usb1vbusdetect     RegisterUsb1vbusdetectType
	Usb1vbusdetectset  RegisterUsb1vbusdetectsetType
	Usb1vbusdetectclr  RegisterUsb1vbusdetectclrType
	Usb1vbusdetecttog  RegisterUsb1vbusdetecttogType
	Usb1chrgdetect     RegisterUsb1chrgdetectType
	Usb1chrgdetectset  RegisterUsb1chrgdetectsetType
	Usb1chrgdetectclr  RegisterUsb1chrgdetectclrType
	Usb1chrgdetecttog  RegisterUsb1chrgdetecttogType
	Usb1vbusdetectstat RegisterUsb1vbusdetectstatType
	_                  [12]byte
	Usb1chrgdetectstat RegisterUsb1chrgdetectstatType
	_                  [12]byte
	Usb1loopback       RegisterUsb1loopbackType
	Usb1loopbackset    RegisterUsb1loopbacksetType
	Usb1loopbackclr    RegisterUsb1loopbackclrType
	Usb1loopbacktog    RegisterUsb1loopbacktogType
	Usb1misc           RegisterUsb1miscType
	Usb1miscset        RegisterUsb1miscsetType
	Usb1miscclr        RegisterUsb1miscclrType
	Usb1misctog        RegisterUsb1misctogType
	Usb2vbusdetect     RegisterUsb2vbusdetectType
	Usb2vbusdetectset  RegisterUsb2vbusdetectsetType
	Usb2vbusdetectclr  RegisterUsb2vbusdetectclrType
	Usb2vbusdetecttog  RegisterUsb2vbusdetecttogType
	Usb2chrgdetect     RegisterUsb2chrgdetectType
	Usb2chrgdetectset  RegisterUsb2chrgdetectsetType
	Usb2chrgdetectclr  RegisterUsb2chrgdetectclrType
	Usb2chrgdetecttog  RegisterUsb2chrgdetecttogType
	Usb2vbusdetectstat RegisterUsb2vbusdetectstatType
	_                  [12]byte
	Usb2chrgdetectstat RegisterUsb2chrgdetectstatType
	_                  [12]byte
	Usb2loopback       RegisterUsb2loopbackType
	Usb2loopbackset    RegisterUsb2loopbacksetType
	Usb2loopbackclr    RegisterUsb2loopbackclrType
	Usb2loopbacktog    RegisterUsb2loopbacktogType
	Usb2misc           RegisterUsb2miscType
	Usb2miscset        RegisterUsb2miscsetType
	Usb2miscclr        RegisterUsb2miscclrType
	Usb2misctog        RegisterUsb2misctogType
	Digprog            RegisterDigprogType
}

// RegisterUsb1vbusdetectType USB VBUS Detect Register
type RegisterUsb1vbusdetectType uint32

func (r *RegisterUsb1vbusdetectType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsb1vbusdetectType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsb1vbusdetectType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsb1vbusdetectType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsb1vbusdetectType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterUsb1vbusdetectFieldVbusvalid_threshEnumType uint8

const (
	// RegisterUsb1vbusdetectFieldVbusvalidthreshEnum4v0 4.0V
	RegisterUsb1vbusdetectFieldVbusvalidthreshEnum4v0 RegisterUsb1vbusdetectFieldVbusvalid_threshEnumType = 0x0

	// RegisterUsb1vbusdetectFieldVbusvalidthreshEnum4v1 4.1V
	RegisterUsb1vbusdetectFieldVbusvalidthreshEnum4v1 RegisterUsb1vbusdetectFieldVbusvalid_threshEnumType = 0x1

	// RegisterUsb1vbusdetectFieldVbusvalidthreshEnum4v2 4.2V
	RegisterUsb1vbusdetectFieldVbusvalidthreshEnum4v2 RegisterUsb1vbusdetectFieldVbusvalid_threshEnumType = 0x2

	// RegisterUsb1vbusdetectFieldVbusvalidthreshEnum4v3 4.3V
	RegisterUsb1vbusdetectFieldVbusvalidthreshEnum4v3 RegisterUsb1vbusdetectFieldVbusvalid_threshEnumType = 0x3

	// RegisterUsb1vbusdetectFieldVbusvalidthreshEnum4v4 4.4V (default)
	RegisterUsb1vbusdetectFieldVbusvalidthreshEnum4v4 RegisterUsb1vbusdetectFieldVbusvalid_threshEnumType = 0x4

	// RegisterUsb1vbusdetectFieldVbusvalidthreshEnum4v5 4.5V
	RegisterUsb1vbusdetectFieldVbusvalidthreshEnum4v5 RegisterUsb1vbusdetectFieldVbusvalid_threshEnumType = 0x5

	// RegisterUsb1vbusdetectFieldVbusvalidthreshEnum4v6 4.6V
	RegisterUsb1vbusdetectFieldVbusvalidthreshEnum4v6 RegisterUsb1vbusdetectFieldVbusvalid_threshEnumType = 0x6

	// RegisterUsb1vbusdetectFieldVbusvalidthreshEnum4v7 4.7V
	RegisterUsb1vbusdetectFieldVbusvalidthreshEnum4v7 RegisterUsb1vbusdetectFieldVbusvalid_threshEnumType = 0x7

	RegisterUsb1vbusdetectFieldVbusvalidthreshShift = 0
	RegisterUsb1vbusdetectFieldVbusvalidthreshMask  = 0x7
)

// GetVbusvalidthresh Set the threshold for the VBUSVALID comparator
func (r *RegisterUsb1vbusdetectType) GetVbusvalidthresh() RegisterUsb1vbusdetectFieldVbusvalid_threshEnumType {
	return RegisterUsb1vbusdetectFieldVbusvalid_threshEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterUsb1vbusdetectFieldVbusvalidthreshMask) >> RegisterUsb1vbusdetectFieldVbusvalidthreshShift)
}

// SetVbusvalidthresh Set the threshold for the VBUSVALID comparator
func (r *RegisterUsb1vbusdetectType) SetVbusvalidthresh(value RegisterUsb1vbusdetectFieldVbusvalid_threshEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUsb1vbusdetectFieldVbusvalidthreshMask)|(uint32(value)<<RegisterUsb1vbusdetectFieldVbusvalidthreshShift))
}

const (
	RegisterUsb1vbusdetectFieldVbusvalidpwrupcmpsShift = 20
	RegisterUsb1vbusdetectFieldVbusvalidpwrupcmpsMask  = 0x100000
)

// GetVbusvalidpwrupcmps Powers up comparators for vbus_valid detector.
func (r *RegisterUsb1vbusdetectType) GetVbusvalidpwrupcmps() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb1vbusdetectFieldVbusvalidpwrupcmpsMask) != 0
}

// SetVbusvalidpwrupcmps Powers up comparators for vbus_valid detector.
func (r *RegisterUsb1vbusdetectType) SetVbusvalidpwrupcmps(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb1vbusdetectFieldVbusvalidpwrupcmpsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb1vbusdetectFieldVbusvalidpwrupcmpsMask)
	}
}

const (
	RegisterUsb1vbusdetectFieldDischargevbusShift = 26
	RegisterUsb1vbusdetectFieldDischargevbusMask  = 0x4000000
)

// GetDischargevbus USB OTG discharge VBUS.
func (r *RegisterUsb1vbusdetectType) GetDischargevbus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb1vbusdetectFieldDischargevbusMask) != 0
}

// SetDischargevbus USB OTG discharge VBUS.
func (r *RegisterUsb1vbusdetectType) SetDischargevbus(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb1vbusdetectFieldDischargevbusMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb1vbusdetectFieldDischargevbusMask)
	}
}

const (
	RegisterUsb1vbusdetectFieldChargevbusShift = 27
	RegisterUsb1vbusdetectFieldChargevbusMask  = 0x8000000
)

// GetChargevbus USB OTG charge VBUS.
func (r *RegisterUsb1vbusdetectType) GetChargevbus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb1vbusdetectFieldChargevbusMask) != 0
}

// SetChargevbus USB OTG charge VBUS.
func (r *RegisterUsb1vbusdetectType) SetChargevbus(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb1vbusdetectFieldChargevbusMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb1vbusdetectFieldChargevbusMask)
	}
}

// RegisterUsb1vbusdetectsetType USB VBUS Detect Register
type RegisterUsb1vbusdetectsetType uint32

func (r *RegisterUsb1vbusdetectsetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsb1vbusdetectsetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsb1vbusdetectsetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsb1vbusdetectsetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsb1vbusdetectsetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterUsb1vbusdetectsetFieldVbusvalid_threshEnumType uint8

const (
	// RegisterUsb1vbusdetectsetFieldVbusvalidthreshEnum4v0 4.0V
	RegisterUsb1vbusdetectsetFieldVbusvalidthreshEnum4v0 RegisterUsb1vbusdetectsetFieldVbusvalid_threshEnumType = 0x0

	// RegisterUsb1vbusdetectsetFieldVbusvalidthreshEnum4v1 4.1V
	RegisterUsb1vbusdetectsetFieldVbusvalidthreshEnum4v1 RegisterUsb1vbusdetectsetFieldVbusvalid_threshEnumType = 0x1

	// RegisterUsb1vbusdetectsetFieldVbusvalidthreshEnum4v2 4.2V
	RegisterUsb1vbusdetectsetFieldVbusvalidthreshEnum4v2 RegisterUsb1vbusdetectsetFieldVbusvalid_threshEnumType = 0x2

	// RegisterUsb1vbusdetectsetFieldVbusvalidthreshEnum4v3 4.3V
	RegisterUsb1vbusdetectsetFieldVbusvalidthreshEnum4v3 RegisterUsb1vbusdetectsetFieldVbusvalid_threshEnumType = 0x3

	// RegisterUsb1vbusdetectsetFieldVbusvalidthreshEnum4v4 4.4V (default)
	RegisterUsb1vbusdetectsetFieldVbusvalidthreshEnum4v4 RegisterUsb1vbusdetectsetFieldVbusvalid_threshEnumType = 0x4

	// RegisterUsb1vbusdetectsetFieldVbusvalidthreshEnum4v5 4.5V
	RegisterUsb1vbusdetectsetFieldVbusvalidthreshEnum4v5 RegisterUsb1vbusdetectsetFieldVbusvalid_threshEnumType = 0x5

	// RegisterUsb1vbusdetectsetFieldVbusvalidthreshEnum4v6 4.6V
	RegisterUsb1vbusdetectsetFieldVbusvalidthreshEnum4v6 RegisterUsb1vbusdetectsetFieldVbusvalid_threshEnumType = 0x6

	// RegisterUsb1vbusdetectsetFieldVbusvalidthreshEnum4v7 4.7V
	RegisterUsb1vbusdetectsetFieldVbusvalidthreshEnum4v7 RegisterUsb1vbusdetectsetFieldVbusvalid_threshEnumType = 0x7

	RegisterUsb1vbusdetectsetFieldVbusvalidthreshShift = 0
	RegisterUsb1vbusdetectsetFieldVbusvalidthreshMask  = 0x7
)

// GetVbusvalidthresh Set the threshold for the VBUSVALID comparator
func (r *RegisterUsb1vbusdetectsetType) GetVbusvalidthresh() RegisterUsb1vbusdetectsetFieldVbusvalid_threshEnumType {
	return RegisterUsb1vbusdetectsetFieldVbusvalid_threshEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterUsb1vbusdetectsetFieldVbusvalidthreshMask) >> RegisterUsb1vbusdetectsetFieldVbusvalidthreshShift)
}

// SetVbusvalidthresh Set the threshold for the VBUSVALID comparator
func (r *RegisterUsb1vbusdetectsetType) SetVbusvalidthresh(value RegisterUsb1vbusdetectsetFieldVbusvalid_threshEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUsb1vbusdetectsetFieldVbusvalidthreshMask)|(uint32(value)<<RegisterUsb1vbusdetectsetFieldVbusvalidthreshShift))
}

const (
	RegisterUsb1vbusdetectsetFieldVbusvalidpwrupcmpsShift = 20
	RegisterUsb1vbusdetectsetFieldVbusvalidpwrupcmpsMask  = 0x100000
)

// GetVbusvalidpwrupcmps Powers up comparators for vbus_valid detector.
func (r *RegisterUsb1vbusdetectsetType) GetVbusvalidpwrupcmps() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb1vbusdetectsetFieldVbusvalidpwrupcmpsMask) != 0
}

// SetVbusvalidpwrupcmps Powers up comparators for vbus_valid detector.
func (r *RegisterUsb1vbusdetectsetType) SetVbusvalidpwrupcmps(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb1vbusdetectsetFieldVbusvalidpwrupcmpsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb1vbusdetectsetFieldVbusvalidpwrupcmpsMask)
	}
}

const (
	RegisterUsb1vbusdetectsetFieldDischargevbusShift = 26
	RegisterUsb1vbusdetectsetFieldDischargevbusMask  = 0x4000000
)

// GetDischargevbus USB OTG discharge VBUS.
func (r *RegisterUsb1vbusdetectsetType) GetDischargevbus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb1vbusdetectsetFieldDischargevbusMask) != 0
}

// SetDischargevbus USB OTG discharge VBUS.
func (r *RegisterUsb1vbusdetectsetType) SetDischargevbus(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb1vbusdetectsetFieldDischargevbusMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb1vbusdetectsetFieldDischargevbusMask)
	}
}

const (
	RegisterUsb1vbusdetectsetFieldChargevbusShift = 27
	RegisterUsb1vbusdetectsetFieldChargevbusMask  = 0x8000000
)

// GetChargevbus USB OTG charge VBUS.
func (r *RegisterUsb1vbusdetectsetType) GetChargevbus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb1vbusdetectsetFieldChargevbusMask) != 0
}

// SetChargevbus USB OTG charge VBUS.
func (r *RegisterUsb1vbusdetectsetType) SetChargevbus(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb1vbusdetectsetFieldChargevbusMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb1vbusdetectsetFieldChargevbusMask)
	}
}

// RegisterUsb1vbusdetectclrType USB VBUS Detect Register
type RegisterUsb1vbusdetectclrType uint32

func (r *RegisterUsb1vbusdetectclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsb1vbusdetectclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsb1vbusdetectclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsb1vbusdetectclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsb1vbusdetectclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterUsb1vbusdetectclrFieldVbusvalid_threshEnumType uint8

const (
	// RegisterUsb1vbusdetectclrFieldVbusvalidthreshEnum4v0 4.0V
	RegisterUsb1vbusdetectclrFieldVbusvalidthreshEnum4v0 RegisterUsb1vbusdetectclrFieldVbusvalid_threshEnumType = 0x0

	// RegisterUsb1vbusdetectclrFieldVbusvalidthreshEnum4v1 4.1V
	RegisterUsb1vbusdetectclrFieldVbusvalidthreshEnum4v1 RegisterUsb1vbusdetectclrFieldVbusvalid_threshEnumType = 0x1

	// RegisterUsb1vbusdetectclrFieldVbusvalidthreshEnum4v2 4.2V
	RegisterUsb1vbusdetectclrFieldVbusvalidthreshEnum4v2 RegisterUsb1vbusdetectclrFieldVbusvalid_threshEnumType = 0x2

	// RegisterUsb1vbusdetectclrFieldVbusvalidthreshEnum4v3 4.3V
	RegisterUsb1vbusdetectclrFieldVbusvalidthreshEnum4v3 RegisterUsb1vbusdetectclrFieldVbusvalid_threshEnumType = 0x3

	// RegisterUsb1vbusdetectclrFieldVbusvalidthreshEnum4v4 4.4V (default)
	RegisterUsb1vbusdetectclrFieldVbusvalidthreshEnum4v4 RegisterUsb1vbusdetectclrFieldVbusvalid_threshEnumType = 0x4

	// RegisterUsb1vbusdetectclrFieldVbusvalidthreshEnum4v5 4.5V
	RegisterUsb1vbusdetectclrFieldVbusvalidthreshEnum4v5 RegisterUsb1vbusdetectclrFieldVbusvalid_threshEnumType = 0x5

	// RegisterUsb1vbusdetectclrFieldVbusvalidthreshEnum4v6 4.6V
	RegisterUsb1vbusdetectclrFieldVbusvalidthreshEnum4v6 RegisterUsb1vbusdetectclrFieldVbusvalid_threshEnumType = 0x6

	// RegisterUsb1vbusdetectclrFieldVbusvalidthreshEnum4v7 4.7V
	RegisterUsb1vbusdetectclrFieldVbusvalidthreshEnum4v7 RegisterUsb1vbusdetectclrFieldVbusvalid_threshEnumType = 0x7

	RegisterUsb1vbusdetectclrFieldVbusvalidthreshShift = 0
	RegisterUsb1vbusdetectclrFieldVbusvalidthreshMask  = 0x7
)

// GetVbusvalidthresh Set the threshold for the VBUSVALID comparator
func (r *RegisterUsb1vbusdetectclrType) GetVbusvalidthresh() RegisterUsb1vbusdetectclrFieldVbusvalid_threshEnumType {
	return RegisterUsb1vbusdetectclrFieldVbusvalid_threshEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterUsb1vbusdetectclrFieldVbusvalidthreshMask) >> RegisterUsb1vbusdetectclrFieldVbusvalidthreshShift)
}

// SetVbusvalidthresh Set the threshold for the VBUSVALID comparator
func (r *RegisterUsb1vbusdetectclrType) SetVbusvalidthresh(value RegisterUsb1vbusdetectclrFieldVbusvalid_threshEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUsb1vbusdetectclrFieldVbusvalidthreshMask)|(uint32(value)<<RegisterUsb1vbusdetectclrFieldVbusvalidthreshShift))
}

const (
	RegisterUsb1vbusdetectclrFieldVbusvalidpwrupcmpsShift = 20
	RegisterUsb1vbusdetectclrFieldVbusvalidpwrupcmpsMask  = 0x100000
)

// GetVbusvalidpwrupcmps Powers up comparators for vbus_valid detector.
func (r *RegisterUsb1vbusdetectclrType) GetVbusvalidpwrupcmps() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb1vbusdetectclrFieldVbusvalidpwrupcmpsMask) != 0
}

// SetVbusvalidpwrupcmps Powers up comparators for vbus_valid detector.
func (r *RegisterUsb1vbusdetectclrType) SetVbusvalidpwrupcmps(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb1vbusdetectclrFieldVbusvalidpwrupcmpsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb1vbusdetectclrFieldVbusvalidpwrupcmpsMask)
	}
}

const (
	RegisterUsb1vbusdetectclrFieldDischargevbusShift = 26
	RegisterUsb1vbusdetectclrFieldDischargevbusMask  = 0x4000000
)

// GetDischargevbus USB OTG discharge VBUS.
func (r *RegisterUsb1vbusdetectclrType) GetDischargevbus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb1vbusdetectclrFieldDischargevbusMask) != 0
}

// SetDischargevbus USB OTG discharge VBUS.
func (r *RegisterUsb1vbusdetectclrType) SetDischargevbus(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb1vbusdetectclrFieldDischargevbusMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb1vbusdetectclrFieldDischargevbusMask)
	}
}

const (
	RegisterUsb1vbusdetectclrFieldChargevbusShift = 27
	RegisterUsb1vbusdetectclrFieldChargevbusMask  = 0x8000000
)

// GetChargevbus USB OTG charge VBUS.
func (r *RegisterUsb1vbusdetectclrType) GetChargevbus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb1vbusdetectclrFieldChargevbusMask) != 0
}

// SetChargevbus USB OTG charge VBUS.
func (r *RegisterUsb1vbusdetectclrType) SetChargevbus(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb1vbusdetectclrFieldChargevbusMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb1vbusdetectclrFieldChargevbusMask)
	}
}

// RegisterUsb1vbusdetecttogType USB VBUS Detect Register
type RegisterUsb1vbusdetecttogType uint32

func (r *RegisterUsb1vbusdetecttogType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsb1vbusdetecttogType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsb1vbusdetecttogType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsb1vbusdetecttogType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsb1vbusdetecttogType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterUsb1vbusdetecttogFieldVbusvalid_threshEnumType uint8

const (
	// RegisterUsb1vbusdetecttogFieldVbusvalidthreshEnum4v0 4.0V
	RegisterUsb1vbusdetecttogFieldVbusvalidthreshEnum4v0 RegisterUsb1vbusdetecttogFieldVbusvalid_threshEnumType = 0x0

	// RegisterUsb1vbusdetecttogFieldVbusvalidthreshEnum4v1 4.1V
	RegisterUsb1vbusdetecttogFieldVbusvalidthreshEnum4v1 RegisterUsb1vbusdetecttogFieldVbusvalid_threshEnumType = 0x1

	// RegisterUsb1vbusdetecttogFieldVbusvalidthreshEnum4v2 4.2V
	RegisterUsb1vbusdetecttogFieldVbusvalidthreshEnum4v2 RegisterUsb1vbusdetecttogFieldVbusvalid_threshEnumType = 0x2

	// RegisterUsb1vbusdetecttogFieldVbusvalidthreshEnum4v3 4.3V
	RegisterUsb1vbusdetecttogFieldVbusvalidthreshEnum4v3 RegisterUsb1vbusdetecttogFieldVbusvalid_threshEnumType = 0x3

	// RegisterUsb1vbusdetecttogFieldVbusvalidthreshEnum4v4 4.4V (default)
	RegisterUsb1vbusdetecttogFieldVbusvalidthreshEnum4v4 RegisterUsb1vbusdetecttogFieldVbusvalid_threshEnumType = 0x4

	// RegisterUsb1vbusdetecttogFieldVbusvalidthreshEnum4v5 4.5V
	RegisterUsb1vbusdetecttogFieldVbusvalidthreshEnum4v5 RegisterUsb1vbusdetecttogFieldVbusvalid_threshEnumType = 0x5

	// RegisterUsb1vbusdetecttogFieldVbusvalidthreshEnum4v6 4.6V
	RegisterUsb1vbusdetecttogFieldVbusvalidthreshEnum4v6 RegisterUsb1vbusdetecttogFieldVbusvalid_threshEnumType = 0x6

	// RegisterUsb1vbusdetecttogFieldVbusvalidthreshEnum4v7 4.7V
	RegisterUsb1vbusdetecttogFieldVbusvalidthreshEnum4v7 RegisterUsb1vbusdetecttogFieldVbusvalid_threshEnumType = 0x7

	RegisterUsb1vbusdetecttogFieldVbusvalidthreshShift = 0
	RegisterUsb1vbusdetecttogFieldVbusvalidthreshMask  = 0x7
)

// GetVbusvalidthresh Set the threshold for the VBUSVALID comparator
func (r *RegisterUsb1vbusdetecttogType) GetVbusvalidthresh() RegisterUsb1vbusdetecttogFieldVbusvalid_threshEnumType {
	return RegisterUsb1vbusdetecttogFieldVbusvalid_threshEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterUsb1vbusdetecttogFieldVbusvalidthreshMask) >> RegisterUsb1vbusdetecttogFieldVbusvalidthreshShift)
}

// SetVbusvalidthresh Set the threshold for the VBUSVALID comparator
func (r *RegisterUsb1vbusdetecttogType) SetVbusvalidthresh(value RegisterUsb1vbusdetecttogFieldVbusvalid_threshEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUsb1vbusdetecttogFieldVbusvalidthreshMask)|(uint32(value)<<RegisterUsb1vbusdetecttogFieldVbusvalidthreshShift))
}

const (
	RegisterUsb1vbusdetecttogFieldVbusvalidpwrupcmpsShift = 20
	RegisterUsb1vbusdetecttogFieldVbusvalidpwrupcmpsMask  = 0x100000
)

// GetVbusvalidpwrupcmps Powers up comparators for vbus_valid detector.
func (r *RegisterUsb1vbusdetecttogType) GetVbusvalidpwrupcmps() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb1vbusdetecttogFieldVbusvalidpwrupcmpsMask) != 0
}

// SetVbusvalidpwrupcmps Powers up comparators for vbus_valid detector.
func (r *RegisterUsb1vbusdetecttogType) SetVbusvalidpwrupcmps(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb1vbusdetecttogFieldVbusvalidpwrupcmpsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb1vbusdetecttogFieldVbusvalidpwrupcmpsMask)
	}
}

const (
	RegisterUsb1vbusdetecttogFieldDischargevbusShift = 26
	RegisterUsb1vbusdetecttogFieldDischargevbusMask  = 0x4000000
)

// GetDischargevbus USB OTG discharge VBUS.
func (r *RegisterUsb1vbusdetecttogType) GetDischargevbus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb1vbusdetecttogFieldDischargevbusMask) != 0
}

// SetDischargevbus USB OTG discharge VBUS.
func (r *RegisterUsb1vbusdetecttogType) SetDischargevbus(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb1vbusdetecttogFieldDischargevbusMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb1vbusdetecttogFieldDischargevbusMask)
	}
}

const (
	RegisterUsb1vbusdetecttogFieldChargevbusShift = 27
	RegisterUsb1vbusdetecttogFieldChargevbusMask  = 0x8000000
)

// GetChargevbus USB OTG charge VBUS.
func (r *RegisterUsb1vbusdetecttogType) GetChargevbus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb1vbusdetecttogFieldChargevbusMask) != 0
}

// SetChargevbus USB OTG charge VBUS.
func (r *RegisterUsb1vbusdetecttogType) SetChargevbus(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb1vbusdetecttogFieldChargevbusMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb1vbusdetecttogFieldChargevbusMask)
	}
}

// RegisterUsb1chrgdetectType USB Charger Detect Register
type RegisterUsb1chrgdetectType uint32

func (r *RegisterUsb1chrgdetectType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsb1chrgdetectType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsb1chrgdetectType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsb1chrgdetectType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsb1chrgdetectType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterUsb1chrgdetectFieldChk_contactEnumType bool

const (
	// RegisterUsb1chrgdetectFieldChkcontactEnumNo_check Do not check the contact of USB plug.
	RegisterUsb1chrgdetectFieldChkcontactEnumNo_check RegisterUsb1chrgdetectFieldChk_contactEnumType = false

	// RegisterUsb1chrgdetectFieldChkcontactEnumCheck Check whether the USB plug has been in contact with each other
	RegisterUsb1chrgdetectFieldChkcontactEnumCheck RegisterUsb1chrgdetectFieldChk_contactEnumType = true

	RegisterUsb1chrgdetectFieldChkcontactShift = 18
	RegisterUsb1chrgdetectFieldChkcontactMask  = 0x40000
)

// GetChkcontact Check the contact of USB plug
func (r *RegisterUsb1chrgdetectType) GetChkcontact() RegisterUsb1chrgdetectFieldChk_contactEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb1chrgdetectFieldChkcontactMask) != 0
}

// SetChkcontact Check the contact of USB plug
func (r *RegisterUsb1chrgdetectType) SetChkcontact(value RegisterUsb1chrgdetectFieldChk_contactEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb1chrgdetectFieldChkcontactMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb1chrgdetectFieldChkcontactMask)
	}
}

type RegisterUsb1chrgdetectFieldChk_chrg_bEnumType bool

const (
	// RegisterUsb1chrgdetectFieldChkchrgbEnumCheck Check whether a charger (either a dedicated charger or a host charger) is connected to USB port.
	RegisterUsb1chrgdetectFieldChkchrgbEnumCheck RegisterUsb1chrgdetectFieldChk_chrg_bEnumType = false

	// RegisterUsb1chrgdetectFieldChkchrgbEnumNo_check Do not check whether a charger is connected to the USB port.
	RegisterUsb1chrgdetectFieldChkchrgbEnumNo_check RegisterUsb1chrgdetectFieldChk_chrg_bEnumType = true

	RegisterUsb1chrgdetectFieldChkchrgbShift = 19
	RegisterUsb1chrgdetectFieldChkchrgbMask  = 0x80000
)

// GetChkchrgb Check the charger connection
func (r *RegisterUsb1chrgdetectType) GetChkchrgb() RegisterUsb1chrgdetectFieldChk_chrg_bEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb1chrgdetectFieldChkchrgbMask) != 0
}

// SetChkchrgb Check the charger connection
func (r *RegisterUsb1chrgdetectType) SetChkchrgb(value RegisterUsb1chrgdetectFieldChk_chrg_bEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb1chrgdetectFieldChkchrgbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb1chrgdetectFieldChkchrgbMask)
	}
}

type RegisterUsb1chrgdetectFieldEn_bEnumType bool

const (
	// RegisterUsb1chrgdetectFieldEnbEnumEnable Enable the charger detector.
	RegisterUsb1chrgdetectFieldEnbEnumEnable RegisterUsb1chrgdetectFieldEn_bEnumType = false

	// RegisterUsb1chrgdetectFieldEnbEnumDisable Disable the charger detector.
	RegisterUsb1chrgdetectFieldEnbEnumDisable RegisterUsb1chrgdetectFieldEn_bEnumType = true

	RegisterUsb1chrgdetectFieldEnbShift = 20
	RegisterUsb1chrgdetectFieldEnbMask  = 0x100000
)

// GetEnb Control the charger detector.
func (r *RegisterUsb1chrgdetectType) GetEnb() RegisterUsb1chrgdetectFieldEn_bEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb1chrgdetectFieldEnbMask) != 0
}

// SetEnb Control the charger detector.
func (r *RegisterUsb1chrgdetectType) SetEnb(value RegisterUsb1chrgdetectFieldEn_bEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb1chrgdetectFieldEnbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb1chrgdetectFieldEnbMask)
	}
}

// RegisterUsb1chrgdetectsetType USB Charger Detect Register
type RegisterUsb1chrgdetectsetType uint32

func (r *RegisterUsb1chrgdetectsetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsb1chrgdetectsetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsb1chrgdetectsetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsb1chrgdetectsetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsb1chrgdetectsetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterUsb1chrgdetectsetFieldChk_contactEnumType bool

const (
	// RegisterUsb1chrgdetectsetFieldChkcontactEnumNo_check Do not check the contact of USB plug.
	RegisterUsb1chrgdetectsetFieldChkcontactEnumNo_check RegisterUsb1chrgdetectsetFieldChk_contactEnumType = false

	// RegisterUsb1chrgdetectsetFieldChkcontactEnumCheck Check whether the USB plug has been in contact with each other
	RegisterUsb1chrgdetectsetFieldChkcontactEnumCheck RegisterUsb1chrgdetectsetFieldChk_contactEnumType = true

	RegisterUsb1chrgdetectsetFieldChkcontactShift = 18
	RegisterUsb1chrgdetectsetFieldChkcontactMask  = 0x40000
)

// GetChkcontact Check the contact of USB plug
func (r *RegisterUsb1chrgdetectsetType) GetChkcontact() RegisterUsb1chrgdetectsetFieldChk_contactEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb1chrgdetectsetFieldChkcontactMask) != 0
}

// SetChkcontact Check the contact of USB plug
func (r *RegisterUsb1chrgdetectsetType) SetChkcontact(value RegisterUsb1chrgdetectsetFieldChk_contactEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb1chrgdetectsetFieldChkcontactMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb1chrgdetectsetFieldChkcontactMask)
	}
}

type RegisterUsb1chrgdetectsetFieldChk_chrg_bEnumType bool

const (
	// RegisterUsb1chrgdetectsetFieldChkchrgbEnumCheck Check whether a charger (either a dedicated charger or a host charger) is connected to USB port.
	RegisterUsb1chrgdetectsetFieldChkchrgbEnumCheck RegisterUsb1chrgdetectsetFieldChk_chrg_bEnumType = false

	// RegisterUsb1chrgdetectsetFieldChkchrgbEnumNo_check Do not check whether a charger is connected to the USB port.
	RegisterUsb1chrgdetectsetFieldChkchrgbEnumNo_check RegisterUsb1chrgdetectsetFieldChk_chrg_bEnumType = true

	RegisterUsb1chrgdetectsetFieldChkchrgbShift = 19
	RegisterUsb1chrgdetectsetFieldChkchrgbMask  = 0x80000
)

// GetChkchrgb Check the charger connection
func (r *RegisterUsb1chrgdetectsetType) GetChkchrgb() RegisterUsb1chrgdetectsetFieldChk_chrg_bEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb1chrgdetectsetFieldChkchrgbMask) != 0
}

// SetChkchrgb Check the charger connection
func (r *RegisterUsb1chrgdetectsetType) SetChkchrgb(value RegisterUsb1chrgdetectsetFieldChk_chrg_bEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb1chrgdetectsetFieldChkchrgbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb1chrgdetectsetFieldChkchrgbMask)
	}
}

type RegisterUsb1chrgdetectsetFieldEn_bEnumType bool

const (
	// RegisterUsb1chrgdetectsetFieldEnbEnumEnable Enable the charger detector.
	RegisterUsb1chrgdetectsetFieldEnbEnumEnable RegisterUsb1chrgdetectsetFieldEn_bEnumType = false

	// RegisterUsb1chrgdetectsetFieldEnbEnumDisable Disable the charger detector.
	RegisterUsb1chrgdetectsetFieldEnbEnumDisable RegisterUsb1chrgdetectsetFieldEn_bEnumType = true

	RegisterUsb1chrgdetectsetFieldEnbShift = 20
	RegisterUsb1chrgdetectsetFieldEnbMask  = 0x100000
)

// GetEnb Control the charger detector.
func (r *RegisterUsb1chrgdetectsetType) GetEnb() RegisterUsb1chrgdetectsetFieldEn_bEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb1chrgdetectsetFieldEnbMask) != 0
}

// SetEnb Control the charger detector.
func (r *RegisterUsb1chrgdetectsetType) SetEnb(value RegisterUsb1chrgdetectsetFieldEn_bEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb1chrgdetectsetFieldEnbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb1chrgdetectsetFieldEnbMask)
	}
}

// RegisterUsb1chrgdetectclrType USB Charger Detect Register
type RegisterUsb1chrgdetectclrType uint32

func (r *RegisterUsb1chrgdetectclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsb1chrgdetectclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsb1chrgdetectclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsb1chrgdetectclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsb1chrgdetectclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterUsb1chrgdetectclrFieldChk_contactEnumType bool

const (
	// RegisterUsb1chrgdetectclrFieldChkcontactEnumNo_check Do not check the contact of USB plug.
	RegisterUsb1chrgdetectclrFieldChkcontactEnumNo_check RegisterUsb1chrgdetectclrFieldChk_contactEnumType = false

	// RegisterUsb1chrgdetectclrFieldChkcontactEnumCheck Check whether the USB plug has been in contact with each other
	RegisterUsb1chrgdetectclrFieldChkcontactEnumCheck RegisterUsb1chrgdetectclrFieldChk_contactEnumType = true

	RegisterUsb1chrgdetectclrFieldChkcontactShift = 18
	RegisterUsb1chrgdetectclrFieldChkcontactMask  = 0x40000
)

// GetChkcontact Check the contact of USB plug
func (r *RegisterUsb1chrgdetectclrType) GetChkcontact() RegisterUsb1chrgdetectclrFieldChk_contactEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb1chrgdetectclrFieldChkcontactMask) != 0
}

// SetChkcontact Check the contact of USB plug
func (r *RegisterUsb1chrgdetectclrType) SetChkcontact(value RegisterUsb1chrgdetectclrFieldChk_contactEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb1chrgdetectclrFieldChkcontactMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb1chrgdetectclrFieldChkcontactMask)
	}
}

type RegisterUsb1chrgdetectclrFieldChk_chrg_bEnumType bool

const (
	// RegisterUsb1chrgdetectclrFieldChkchrgbEnumCheck Check whether a charger (either a dedicated charger or a host charger) is connected to USB port.
	RegisterUsb1chrgdetectclrFieldChkchrgbEnumCheck RegisterUsb1chrgdetectclrFieldChk_chrg_bEnumType = false

	// RegisterUsb1chrgdetectclrFieldChkchrgbEnumNo_check Do not check whether a charger is connected to the USB port.
	RegisterUsb1chrgdetectclrFieldChkchrgbEnumNo_check RegisterUsb1chrgdetectclrFieldChk_chrg_bEnumType = true

	RegisterUsb1chrgdetectclrFieldChkchrgbShift = 19
	RegisterUsb1chrgdetectclrFieldChkchrgbMask  = 0x80000
)

// GetChkchrgb Check the charger connection
func (r *RegisterUsb1chrgdetectclrType) GetChkchrgb() RegisterUsb1chrgdetectclrFieldChk_chrg_bEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb1chrgdetectclrFieldChkchrgbMask) != 0
}

// SetChkchrgb Check the charger connection
func (r *RegisterUsb1chrgdetectclrType) SetChkchrgb(value RegisterUsb1chrgdetectclrFieldChk_chrg_bEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb1chrgdetectclrFieldChkchrgbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb1chrgdetectclrFieldChkchrgbMask)
	}
}

type RegisterUsb1chrgdetectclrFieldEn_bEnumType bool

const (
	// RegisterUsb1chrgdetectclrFieldEnbEnumEnable Enable the charger detector.
	RegisterUsb1chrgdetectclrFieldEnbEnumEnable RegisterUsb1chrgdetectclrFieldEn_bEnumType = false

	// RegisterUsb1chrgdetectclrFieldEnbEnumDisable Disable the charger detector.
	RegisterUsb1chrgdetectclrFieldEnbEnumDisable RegisterUsb1chrgdetectclrFieldEn_bEnumType = true

	RegisterUsb1chrgdetectclrFieldEnbShift = 20
	RegisterUsb1chrgdetectclrFieldEnbMask  = 0x100000
)

// GetEnb Control the charger detector.
func (r *RegisterUsb1chrgdetectclrType) GetEnb() RegisterUsb1chrgdetectclrFieldEn_bEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb1chrgdetectclrFieldEnbMask) != 0
}

// SetEnb Control the charger detector.
func (r *RegisterUsb1chrgdetectclrType) SetEnb(value RegisterUsb1chrgdetectclrFieldEn_bEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb1chrgdetectclrFieldEnbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb1chrgdetectclrFieldEnbMask)
	}
}

// RegisterUsb1chrgdetecttogType USB Charger Detect Register
type RegisterUsb1chrgdetecttogType uint32

func (r *RegisterUsb1chrgdetecttogType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsb1chrgdetecttogType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsb1chrgdetecttogType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsb1chrgdetecttogType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsb1chrgdetecttogType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterUsb1chrgdetecttogFieldChk_contactEnumType bool

const (
	// RegisterUsb1chrgdetecttogFieldChkcontactEnumNo_check Do not check the contact of USB plug.
	RegisterUsb1chrgdetecttogFieldChkcontactEnumNo_check RegisterUsb1chrgdetecttogFieldChk_contactEnumType = false

	// RegisterUsb1chrgdetecttogFieldChkcontactEnumCheck Check whether the USB plug has been in contact with each other
	RegisterUsb1chrgdetecttogFieldChkcontactEnumCheck RegisterUsb1chrgdetecttogFieldChk_contactEnumType = true

	RegisterUsb1chrgdetecttogFieldChkcontactShift = 18
	RegisterUsb1chrgdetecttogFieldChkcontactMask  = 0x40000
)

// GetChkcontact Check the contact of USB plug
func (r *RegisterUsb1chrgdetecttogType) GetChkcontact() RegisterUsb1chrgdetecttogFieldChk_contactEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb1chrgdetecttogFieldChkcontactMask) != 0
}

// SetChkcontact Check the contact of USB plug
func (r *RegisterUsb1chrgdetecttogType) SetChkcontact(value RegisterUsb1chrgdetecttogFieldChk_contactEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb1chrgdetecttogFieldChkcontactMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb1chrgdetecttogFieldChkcontactMask)
	}
}

type RegisterUsb1chrgdetecttogFieldChk_chrg_bEnumType bool

const (
	// RegisterUsb1chrgdetecttogFieldChkchrgbEnumCheck Check whether a charger (either a dedicated charger or a host charger) is connected to USB port.
	RegisterUsb1chrgdetecttogFieldChkchrgbEnumCheck RegisterUsb1chrgdetecttogFieldChk_chrg_bEnumType = false

	// RegisterUsb1chrgdetecttogFieldChkchrgbEnumNo_check Do not check whether a charger is connected to the USB port.
	RegisterUsb1chrgdetecttogFieldChkchrgbEnumNo_check RegisterUsb1chrgdetecttogFieldChk_chrg_bEnumType = true

	RegisterUsb1chrgdetecttogFieldChkchrgbShift = 19
	RegisterUsb1chrgdetecttogFieldChkchrgbMask  = 0x80000
)

// GetChkchrgb Check the charger connection
func (r *RegisterUsb1chrgdetecttogType) GetChkchrgb() RegisterUsb1chrgdetecttogFieldChk_chrg_bEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb1chrgdetecttogFieldChkchrgbMask) != 0
}

// SetChkchrgb Check the charger connection
func (r *RegisterUsb1chrgdetecttogType) SetChkchrgb(value RegisterUsb1chrgdetecttogFieldChk_chrg_bEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb1chrgdetecttogFieldChkchrgbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb1chrgdetecttogFieldChkchrgbMask)
	}
}

type RegisterUsb1chrgdetecttogFieldEn_bEnumType bool

const (
	// RegisterUsb1chrgdetecttogFieldEnbEnumEnable Enable the charger detector.
	RegisterUsb1chrgdetecttogFieldEnbEnumEnable RegisterUsb1chrgdetecttogFieldEn_bEnumType = false

	// RegisterUsb1chrgdetecttogFieldEnbEnumDisable Disable the charger detector.
	RegisterUsb1chrgdetecttogFieldEnbEnumDisable RegisterUsb1chrgdetecttogFieldEn_bEnumType = true

	RegisterUsb1chrgdetecttogFieldEnbShift = 20
	RegisterUsb1chrgdetecttogFieldEnbMask  = 0x100000
)

// GetEnb Control the charger detector.
func (r *RegisterUsb1chrgdetecttogType) GetEnb() RegisterUsb1chrgdetecttogFieldEn_bEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb1chrgdetecttogFieldEnbMask) != 0
}

// SetEnb Control the charger detector.
func (r *RegisterUsb1chrgdetecttogType) SetEnb(value RegisterUsb1chrgdetecttogFieldEn_bEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb1chrgdetecttogFieldEnbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb1chrgdetecttogFieldEnbMask)
	}
}

// RegisterUsb1vbusdetectstatType USB VBUS Detect Status Register
type RegisterUsb1vbusdetectstatType uint32

func (r *RegisterUsb1vbusdetectstatType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsb1vbusdetectstatType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsb1vbusdetectstatType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsb1vbusdetectstatType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsb1vbusdetectstatType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUsb1vbusdetectstatFieldSessendShift = 0
	RegisterUsb1vbusdetectstatFieldSessendMask  = 0x1
)

// GetSessend Session End for USB OTG
func (r *RegisterUsb1vbusdetectstatType) GetSessend() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb1vbusdetectstatFieldSessendMask) != 0
}

const (
	RegisterUsb1vbusdetectstatFieldBvalidShift = 1
	RegisterUsb1vbusdetectstatFieldBvalidMask  = 0x2
)

// GetBvalid Indicates VBus is valid for a B-peripheral
func (r *RegisterUsb1vbusdetectstatType) GetBvalid() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb1vbusdetectstatFieldBvalidMask) != 0
}

const (
	RegisterUsb1vbusdetectstatFieldAvalidShift = 2
	RegisterUsb1vbusdetectstatFieldAvalidMask  = 0x4
)

// GetAvalid Indicates VBus is valid for a A-peripheral
func (r *RegisterUsb1vbusdetectstatType) GetAvalid() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb1vbusdetectstatFieldAvalidMask) != 0
}

const (
	RegisterUsb1vbusdetectstatFieldVbusvalidShift = 3
	RegisterUsb1vbusdetectstatFieldVbusvalidMask  = 0x8
)

// GetVbusvalid VBus valid for USB OTG
func (r *RegisterUsb1vbusdetectstatType) GetVbusvalid() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb1vbusdetectstatFieldVbusvalidMask) != 0
}

// RegisterUsb1chrgdetectstatType USB Charger Detect Status Register
type RegisterUsb1chrgdetectstatType uint32

func (r *RegisterUsb1chrgdetectstatType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsb1chrgdetectstatType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsb1chrgdetectstatType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsb1chrgdetectstatType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsb1chrgdetectstatType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterUsb1chrgdetectstatFieldPlug_contactEnumType bool

const (
	// RegisterUsb1chrgdetectstatFieldPlugcontactEnumNo_contact The USB plug has not made contact.
	RegisterUsb1chrgdetectstatFieldPlugcontactEnumNo_contact RegisterUsb1chrgdetectstatFieldPlug_contactEnumType = false

	// RegisterUsb1chrgdetectstatFieldPlugcontactEnumGood_contact The USB plug has made good contact.
	RegisterUsb1chrgdetectstatFieldPlugcontactEnumGood_contact RegisterUsb1chrgdetectstatFieldPlug_contactEnumType = true

	RegisterUsb1chrgdetectstatFieldPlugcontactShift = 0
	RegisterUsb1chrgdetectstatFieldPlugcontactMask  = 0x1
)

// GetPlugcontact State of the USB plug contact detector.
func (r *RegisterUsb1chrgdetectstatType) GetPlugcontact() RegisterUsb1chrgdetectstatFieldPlug_contactEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb1chrgdetectstatFieldPlugcontactMask) != 0
}

type RegisterUsb1chrgdetectstatFieldChrg_detectedEnumType bool

const (
	// RegisterUsb1chrgdetectstatFieldChrgdetectedEnumCharger_not_present The USB port is not connected to a charger.
	RegisterUsb1chrgdetectstatFieldChrgdetectedEnumCharger_not_present RegisterUsb1chrgdetectstatFieldChrg_detectedEnumType = false

	// RegisterUsb1chrgdetectstatFieldChrgdetectedEnumCharger_present A charger (either a dedicated charger or a host charger) is connected to the USB port.
	RegisterUsb1chrgdetectstatFieldChrgdetectedEnumCharger_present RegisterUsb1chrgdetectstatFieldChrg_detectedEnumType = true

	RegisterUsb1chrgdetectstatFieldChrgdetectedShift = 1
	RegisterUsb1chrgdetectstatFieldChrgdetectedMask  = 0x2
)

// GetChrgdetected State of charger detection. This bit is a read only version of the state of the analog signal.
func (r *RegisterUsb1chrgdetectstatType) GetChrgdetected() RegisterUsb1chrgdetectstatFieldChrg_detectedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb1chrgdetectstatFieldChrgdetectedMask) != 0
}

const (
	RegisterUsb1chrgdetectstatFieldDmstateShift = 2
	RegisterUsb1chrgdetectstatFieldDmstateMask  = 0x4
)

// GetDmstate DM line state output of the charger detector.
func (r *RegisterUsb1chrgdetectstatType) GetDmstate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb1chrgdetectstatFieldDmstateMask) != 0
}

const (
	RegisterUsb1chrgdetectstatFieldDpstateShift = 3
	RegisterUsb1chrgdetectstatFieldDpstateMask  = 0x8
)

// GetDpstate DP line state output of the charger detector.
func (r *RegisterUsb1chrgdetectstatType) GetDpstate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb1chrgdetectstatFieldDpstateMask) != 0
}

// RegisterUsb1loopbackType USB Loopback Test Register
type RegisterUsb1loopbackType uint32

func (r *RegisterUsb1loopbackType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsb1loopbackType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsb1loopbackType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsb1loopbackType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsb1loopbackType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUsb1loopbackFieldUtmiteststartShift = 0
	RegisterUsb1loopbackFieldUtmiteststartMask  = 0x1
)

// GetUtmiteststart Setting this bit can enable 1
func (r *RegisterUsb1loopbackType) GetUtmiteststart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb1loopbackFieldUtmiteststartMask) != 0
}

// SetUtmiteststart Setting this bit can enable 1
func (r *RegisterUsb1loopbackType) SetUtmiteststart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb1loopbackFieldUtmiteststartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb1loopbackFieldUtmiteststartMask)
	}
}

// RegisterUsb1loopbacksetType USB Loopback Test Register
type RegisterUsb1loopbacksetType uint32

func (r *RegisterUsb1loopbacksetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsb1loopbacksetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsb1loopbacksetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsb1loopbacksetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsb1loopbacksetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUsb1loopbacksetFieldUtmiteststartShift = 0
	RegisterUsb1loopbacksetFieldUtmiteststartMask  = 0x1
)

// GetUtmiteststart Setting this bit can enable 1
func (r *RegisterUsb1loopbacksetType) GetUtmiteststart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb1loopbacksetFieldUtmiteststartMask) != 0
}

// SetUtmiteststart Setting this bit can enable 1
func (r *RegisterUsb1loopbacksetType) SetUtmiteststart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb1loopbacksetFieldUtmiteststartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb1loopbacksetFieldUtmiteststartMask)
	}
}

// RegisterUsb1loopbackclrType USB Loopback Test Register
type RegisterUsb1loopbackclrType uint32

func (r *RegisterUsb1loopbackclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsb1loopbackclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsb1loopbackclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsb1loopbackclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsb1loopbackclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUsb1loopbackclrFieldUtmiteststartShift = 0
	RegisterUsb1loopbackclrFieldUtmiteststartMask  = 0x1
)

// GetUtmiteststart Setting this bit can enable 1
func (r *RegisterUsb1loopbackclrType) GetUtmiteststart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb1loopbackclrFieldUtmiteststartMask) != 0
}

// SetUtmiteststart Setting this bit can enable 1
func (r *RegisterUsb1loopbackclrType) SetUtmiteststart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb1loopbackclrFieldUtmiteststartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb1loopbackclrFieldUtmiteststartMask)
	}
}

// RegisterUsb1loopbacktogType USB Loopback Test Register
type RegisterUsb1loopbacktogType uint32

func (r *RegisterUsb1loopbacktogType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsb1loopbacktogType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsb1loopbacktogType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsb1loopbacktogType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsb1loopbacktogType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUsb1loopbacktogFieldUtmiteststartShift = 0
	RegisterUsb1loopbacktogFieldUtmiteststartMask  = 0x1
)

// GetUtmiteststart Setting this bit can enable 1
func (r *RegisterUsb1loopbacktogType) GetUtmiteststart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb1loopbacktogFieldUtmiteststartMask) != 0
}

// SetUtmiteststart Setting this bit can enable 1
func (r *RegisterUsb1loopbacktogType) SetUtmiteststart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb1loopbacktogFieldUtmiteststartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb1loopbacktogFieldUtmiteststartMask)
	}
}

// RegisterUsb1miscType USB Misc Register
type RegisterUsb1miscType uint32

func (r *RegisterUsb1miscType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsb1miscType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsb1miscType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsb1miscType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsb1miscType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUsb1miscFieldHsuseexternalrShift = 0
	RegisterUsb1miscFieldHsuseexternalrMask  = 0x1
)

// GetHsuseexternalr Use external resistor to generate the current bias for the high speed transmitter
func (r *RegisterUsb1miscType) GetHsuseexternalr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb1miscFieldHsuseexternalrMask) != 0
}

// SetHsuseexternalr Use external resistor to generate the current bias for the high speed transmitter
func (r *RegisterUsb1miscType) SetHsuseexternalr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb1miscFieldHsuseexternalrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb1miscFieldHsuseexternalrMask)
	}
}

const (
	RegisterUsb1miscFieldEndeglitchShift = 1
	RegisterUsb1miscFieldEndeglitchMask  = 0x2
)

// GetEndeglitch Enable the deglitching circuit of the USB PLL output.
func (r *RegisterUsb1miscType) GetEndeglitch() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb1miscFieldEndeglitchMask) != 0
}

// SetEndeglitch Enable the deglitching circuit of the USB PLL output.
func (r *RegisterUsb1miscType) SetEndeglitch(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb1miscFieldEndeglitchMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb1miscFieldEndeglitchMask)
	}
}

const (
	RegisterUsb1miscFieldEnclkutmiShift = 30
	RegisterUsb1miscFieldEnclkutmiMask  = 0x40000000
)

// GetEnclkutmi Enables the clk to the UTMI block.
func (r *RegisterUsb1miscType) GetEnclkutmi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb1miscFieldEnclkutmiMask) != 0
}

// SetEnclkutmi Enables the clk to the UTMI block.
func (r *RegisterUsb1miscType) SetEnclkutmi(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb1miscFieldEnclkutmiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb1miscFieldEnclkutmiMask)
	}
}

// RegisterUsb1miscsetType USB Misc Register
type RegisterUsb1miscsetType uint32

func (r *RegisterUsb1miscsetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsb1miscsetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsb1miscsetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsb1miscsetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsb1miscsetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUsb1miscsetFieldHsuseexternalrShift = 0
	RegisterUsb1miscsetFieldHsuseexternalrMask  = 0x1
)

// GetHsuseexternalr Use external resistor to generate the current bias for the high speed transmitter
func (r *RegisterUsb1miscsetType) GetHsuseexternalr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb1miscsetFieldHsuseexternalrMask) != 0
}

// SetHsuseexternalr Use external resistor to generate the current bias for the high speed transmitter
func (r *RegisterUsb1miscsetType) SetHsuseexternalr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb1miscsetFieldHsuseexternalrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb1miscsetFieldHsuseexternalrMask)
	}
}

const (
	RegisterUsb1miscsetFieldEndeglitchShift = 1
	RegisterUsb1miscsetFieldEndeglitchMask  = 0x2
)

// GetEndeglitch Enable the deglitching circuit of the USB PLL output.
func (r *RegisterUsb1miscsetType) GetEndeglitch() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb1miscsetFieldEndeglitchMask) != 0
}

// SetEndeglitch Enable the deglitching circuit of the USB PLL output.
func (r *RegisterUsb1miscsetType) SetEndeglitch(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb1miscsetFieldEndeglitchMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb1miscsetFieldEndeglitchMask)
	}
}

const (
	RegisterUsb1miscsetFieldEnclkutmiShift = 30
	RegisterUsb1miscsetFieldEnclkutmiMask  = 0x40000000
)

// GetEnclkutmi Enables the clk to the UTMI block.
func (r *RegisterUsb1miscsetType) GetEnclkutmi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb1miscsetFieldEnclkutmiMask) != 0
}

// SetEnclkutmi Enables the clk to the UTMI block.
func (r *RegisterUsb1miscsetType) SetEnclkutmi(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb1miscsetFieldEnclkutmiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb1miscsetFieldEnclkutmiMask)
	}
}

// RegisterUsb1miscclrType USB Misc Register
type RegisterUsb1miscclrType uint32

func (r *RegisterUsb1miscclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsb1miscclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsb1miscclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsb1miscclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsb1miscclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUsb1miscclrFieldHsuseexternalrShift = 0
	RegisterUsb1miscclrFieldHsuseexternalrMask  = 0x1
)

// GetHsuseexternalr Use external resistor to generate the current bias for the high speed transmitter
func (r *RegisterUsb1miscclrType) GetHsuseexternalr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb1miscclrFieldHsuseexternalrMask) != 0
}

// SetHsuseexternalr Use external resistor to generate the current bias for the high speed transmitter
func (r *RegisterUsb1miscclrType) SetHsuseexternalr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb1miscclrFieldHsuseexternalrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb1miscclrFieldHsuseexternalrMask)
	}
}

const (
	RegisterUsb1miscclrFieldEndeglitchShift = 1
	RegisterUsb1miscclrFieldEndeglitchMask  = 0x2
)

// GetEndeglitch Enable the deglitching circuit of the USB PLL output.
func (r *RegisterUsb1miscclrType) GetEndeglitch() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb1miscclrFieldEndeglitchMask) != 0
}

// SetEndeglitch Enable the deglitching circuit of the USB PLL output.
func (r *RegisterUsb1miscclrType) SetEndeglitch(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb1miscclrFieldEndeglitchMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb1miscclrFieldEndeglitchMask)
	}
}

const (
	RegisterUsb1miscclrFieldEnclkutmiShift = 30
	RegisterUsb1miscclrFieldEnclkutmiMask  = 0x40000000
)

// GetEnclkutmi Enables the clk to the UTMI block.
func (r *RegisterUsb1miscclrType) GetEnclkutmi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb1miscclrFieldEnclkutmiMask) != 0
}

// SetEnclkutmi Enables the clk to the UTMI block.
func (r *RegisterUsb1miscclrType) SetEnclkutmi(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb1miscclrFieldEnclkutmiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb1miscclrFieldEnclkutmiMask)
	}
}

// RegisterUsb1misctogType USB Misc Register
type RegisterUsb1misctogType uint32

func (r *RegisterUsb1misctogType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsb1misctogType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsb1misctogType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsb1misctogType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsb1misctogType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUsb1misctogFieldHsuseexternalrShift = 0
	RegisterUsb1misctogFieldHsuseexternalrMask  = 0x1
)

// GetHsuseexternalr Use external resistor to generate the current bias for the high speed transmitter
func (r *RegisterUsb1misctogType) GetHsuseexternalr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb1misctogFieldHsuseexternalrMask) != 0
}

// SetHsuseexternalr Use external resistor to generate the current bias for the high speed transmitter
func (r *RegisterUsb1misctogType) SetHsuseexternalr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb1misctogFieldHsuseexternalrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb1misctogFieldHsuseexternalrMask)
	}
}

const (
	RegisterUsb1misctogFieldEndeglitchShift = 1
	RegisterUsb1misctogFieldEndeglitchMask  = 0x2
)

// GetEndeglitch Enable the deglitching circuit of the USB PLL output.
func (r *RegisterUsb1misctogType) GetEndeglitch() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb1misctogFieldEndeglitchMask) != 0
}

// SetEndeglitch Enable the deglitching circuit of the USB PLL output.
func (r *RegisterUsb1misctogType) SetEndeglitch(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb1misctogFieldEndeglitchMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb1misctogFieldEndeglitchMask)
	}
}

const (
	RegisterUsb1misctogFieldEnclkutmiShift = 30
	RegisterUsb1misctogFieldEnclkutmiMask  = 0x40000000
)

// GetEnclkutmi Enables the clk to the UTMI block.
func (r *RegisterUsb1misctogType) GetEnclkutmi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb1misctogFieldEnclkutmiMask) != 0
}

// SetEnclkutmi Enables the clk to the UTMI block.
func (r *RegisterUsb1misctogType) SetEnclkutmi(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb1misctogFieldEnclkutmiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb1misctogFieldEnclkutmiMask)
	}
}

// RegisterUsb2vbusdetectType USB VBUS Detect Register
type RegisterUsb2vbusdetectType uint32

func (r *RegisterUsb2vbusdetectType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsb2vbusdetectType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsb2vbusdetectType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsb2vbusdetectType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsb2vbusdetectType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterUsb2vbusdetectFieldVbusvalid_threshEnumType uint8

const (
	// RegisterUsb2vbusdetectFieldVbusvalidthreshEnum4v0 4.0V
	RegisterUsb2vbusdetectFieldVbusvalidthreshEnum4v0 RegisterUsb2vbusdetectFieldVbusvalid_threshEnumType = 0x0

	// RegisterUsb2vbusdetectFieldVbusvalidthreshEnum4v1 4.1V
	RegisterUsb2vbusdetectFieldVbusvalidthreshEnum4v1 RegisterUsb2vbusdetectFieldVbusvalid_threshEnumType = 0x1

	// RegisterUsb2vbusdetectFieldVbusvalidthreshEnum4v2 4.2V
	RegisterUsb2vbusdetectFieldVbusvalidthreshEnum4v2 RegisterUsb2vbusdetectFieldVbusvalid_threshEnumType = 0x2

	// RegisterUsb2vbusdetectFieldVbusvalidthreshEnum4v3 4.3V
	RegisterUsb2vbusdetectFieldVbusvalidthreshEnum4v3 RegisterUsb2vbusdetectFieldVbusvalid_threshEnumType = 0x3

	// RegisterUsb2vbusdetectFieldVbusvalidthreshEnum4v4 4.4V (default)
	RegisterUsb2vbusdetectFieldVbusvalidthreshEnum4v4 RegisterUsb2vbusdetectFieldVbusvalid_threshEnumType = 0x4

	// RegisterUsb2vbusdetectFieldVbusvalidthreshEnum4v5 4.5V
	RegisterUsb2vbusdetectFieldVbusvalidthreshEnum4v5 RegisterUsb2vbusdetectFieldVbusvalid_threshEnumType = 0x5

	// RegisterUsb2vbusdetectFieldVbusvalidthreshEnum4v6 4.6V
	RegisterUsb2vbusdetectFieldVbusvalidthreshEnum4v6 RegisterUsb2vbusdetectFieldVbusvalid_threshEnumType = 0x6

	// RegisterUsb2vbusdetectFieldVbusvalidthreshEnum4v7 4.7V
	RegisterUsb2vbusdetectFieldVbusvalidthreshEnum4v7 RegisterUsb2vbusdetectFieldVbusvalid_threshEnumType = 0x7

	RegisterUsb2vbusdetectFieldVbusvalidthreshShift = 0
	RegisterUsb2vbusdetectFieldVbusvalidthreshMask  = 0x7
)

// GetVbusvalidthresh Set the threshold for the VBUSVALID comparator
func (r *RegisterUsb2vbusdetectType) GetVbusvalidthresh() RegisterUsb2vbusdetectFieldVbusvalid_threshEnumType {
	return RegisterUsb2vbusdetectFieldVbusvalid_threshEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterUsb2vbusdetectFieldVbusvalidthreshMask) >> RegisterUsb2vbusdetectFieldVbusvalidthreshShift)
}

// SetVbusvalidthresh Set the threshold for the VBUSVALID comparator
func (r *RegisterUsb2vbusdetectType) SetVbusvalidthresh(value RegisterUsb2vbusdetectFieldVbusvalid_threshEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUsb2vbusdetectFieldVbusvalidthreshMask)|(uint32(value)<<RegisterUsb2vbusdetectFieldVbusvalidthreshShift))
}

const (
	RegisterUsb2vbusdetectFieldVbusvalidpwrupcmpsShift = 20
	RegisterUsb2vbusdetectFieldVbusvalidpwrupcmpsMask  = 0x100000
)

// GetVbusvalidpwrupcmps Powers up comparators for vbus_valid detector.
func (r *RegisterUsb2vbusdetectType) GetVbusvalidpwrupcmps() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb2vbusdetectFieldVbusvalidpwrupcmpsMask) != 0
}

// SetVbusvalidpwrupcmps Powers up comparators for vbus_valid detector.
func (r *RegisterUsb2vbusdetectType) SetVbusvalidpwrupcmps(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb2vbusdetectFieldVbusvalidpwrupcmpsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb2vbusdetectFieldVbusvalidpwrupcmpsMask)
	}
}

const (
	RegisterUsb2vbusdetectFieldDischargevbusShift = 26
	RegisterUsb2vbusdetectFieldDischargevbusMask  = 0x4000000
)

// GetDischargevbus USB OTG discharge VBUS.
func (r *RegisterUsb2vbusdetectType) GetDischargevbus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb2vbusdetectFieldDischargevbusMask) != 0
}

// SetDischargevbus USB OTG discharge VBUS.
func (r *RegisterUsb2vbusdetectType) SetDischargevbus(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb2vbusdetectFieldDischargevbusMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb2vbusdetectFieldDischargevbusMask)
	}
}

const (
	RegisterUsb2vbusdetectFieldChargevbusShift = 27
	RegisterUsb2vbusdetectFieldChargevbusMask  = 0x8000000
)

// GetChargevbus USB OTG charge VBUS.
func (r *RegisterUsb2vbusdetectType) GetChargevbus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb2vbusdetectFieldChargevbusMask) != 0
}

// SetChargevbus USB OTG charge VBUS.
func (r *RegisterUsb2vbusdetectType) SetChargevbus(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb2vbusdetectFieldChargevbusMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb2vbusdetectFieldChargevbusMask)
	}
}

// RegisterUsb2vbusdetectsetType USB VBUS Detect Register
type RegisterUsb2vbusdetectsetType uint32

func (r *RegisterUsb2vbusdetectsetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsb2vbusdetectsetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsb2vbusdetectsetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsb2vbusdetectsetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsb2vbusdetectsetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterUsb2vbusdetectsetFieldVbusvalid_threshEnumType uint8

const (
	// RegisterUsb2vbusdetectsetFieldVbusvalidthreshEnum4v0 4.0V
	RegisterUsb2vbusdetectsetFieldVbusvalidthreshEnum4v0 RegisterUsb2vbusdetectsetFieldVbusvalid_threshEnumType = 0x0

	// RegisterUsb2vbusdetectsetFieldVbusvalidthreshEnum4v1 4.1V
	RegisterUsb2vbusdetectsetFieldVbusvalidthreshEnum4v1 RegisterUsb2vbusdetectsetFieldVbusvalid_threshEnumType = 0x1

	// RegisterUsb2vbusdetectsetFieldVbusvalidthreshEnum4v2 4.2V
	RegisterUsb2vbusdetectsetFieldVbusvalidthreshEnum4v2 RegisterUsb2vbusdetectsetFieldVbusvalid_threshEnumType = 0x2

	// RegisterUsb2vbusdetectsetFieldVbusvalidthreshEnum4v3 4.3V
	RegisterUsb2vbusdetectsetFieldVbusvalidthreshEnum4v3 RegisterUsb2vbusdetectsetFieldVbusvalid_threshEnumType = 0x3

	// RegisterUsb2vbusdetectsetFieldVbusvalidthreshEnum4v4 4.4V (default)
	RegisterUsb2vbusdetectsetFieldVbusvalidthreshEnum4v4 RegisterUsb2vbusdetectsetFieldVbusvalid_threshEnumType = 0x4

	// RegisterUsb2vbusdetectsetFieldVbusvalidthreshEnum4v5 4.5V
	RegisterUsb2vbusdetectsetFieldVbusvalidthreshEnum4v5 RegisterUsb2vbusdetectsetFieldVbusvalid_threshEnumType = 0x5

	// RegisterUsb2vbusdetectsetFieldVbusvalidthreshEnum4v6 4.6V
	RegisterUsb2vbusdetectsetFieldVbusvalidthreshEnum4v6 RegisterUsb2vbusdetectsetFieldVbusvalid_threshEnumType = 0x6

	// RegisterUsb2vbusdetectsetFieldVbusvalidthreshEnum4v7 4.7V
	RegisterUsb2vbusdetectsetFieldVbusvalidthreshEnum4v7 RegisterUsb2vbusdetectsetFieldVbusvalid_threshEnumType = 0x7

	RegisterUsb2vbusdetectsetFieldVbusvalidthreshShift = 0
	RegisterUsb2vbusdetectsetFieldVbusvalidthreshMask  = 0x7
)

// GetVbusvalidthresh Set the threshold for the VBUSVALID comparator
func (r *RegisterUsb2vbusdetectsetType) GetVbusvalidthresh() RegisterUsb2vbusdetectsetFieldVbusvalid_threshEnumType {
	return RegisterUsb2vbusdetectsetFieldVbusvalid_threshEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterUsb2vbusdetectsetFieldVbusvalidthreshMask) >> RegisterUsb2vbusdetectsetFieldVbusvalidthreshShift)
}

// SetVbusvalidthresh Set the threshold for the VBUSVALID comparator
func (r *RegisterUsb2vbusdetectsetType) SetVbusvalidthresh(value RegisterUsb2vbusdetectsetFieldVbusvalid_threshEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUsb2vbusdetectsetFieldVbusvalidthreshMask)|(uint32(value)<<RegisterUsb2vbusdetectsetFieldVbusvalidthreshShift))
}

const (
	RegisterUsb2vbusdetectsetFieldVbusvalidpwrupcmpsShift = 20
	RegisterUsb2vbusdetectsetFieldVbusvalidpwrupcmpsMask  = 0x100000
)

// GetVbusvalidpwrupcmps Powers up comparators for vbus_valid detector.
func (r *RegisterUsb2vbusdetectsetType) GetVbusvalidpwrupcmps() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb2vbusdetectsetFieldVbusvalidpwrupcmpsMask) != 0
}

// SetVbusvalidpwrupcmps Powers up comparators for vbus_valid detector.
func (r *RegisterUsb2vbusdetectsetType) SetVbusvalidpwrupcmps(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb2vbusdetectsetFieldVbusvalidpwrupcmpsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb2vbusdetectsetFieldVbusvalidpwrupcmpsMask)
	}
}

const (
	RegisterUsb2vbusdetectsetFieldDischargevbusShift = 26
	RegisterUsb2vbusdetectsetFieldDischargevbusMask  = 0x4000000
)

// GetDischargevbus USB OTG discharge VBUS.
func (r *RegisterUsb2vbusdetectsetType) GetDischargevbus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb2vbusdetectsetFieldDischargevbusMask) != 0
}

// SetDischargevbus USB OTG discharge VBUS.
func (r *RegisterUsb2vbusdetectsetType) SetDischargevbus(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb2vbusdetectsetFieldDischargevbusMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb2vbusdetectsetFieldDischargevbusMask)
	}
}

const (
	RegisterUsb2vbusdetectsetFieldChargevbusShift = 27
	RegisterUsb2vbusdetectsetFieldChargevbusMask  = 0x8000000
)

// GetChargevbus USB OTG charge VBUS.
func (r *RegisterUsb2vbusdetectsetType) GetChargevbus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb2vbusdetectsetFieldChargevbusMask) != 0
}

// SetChargevbus USB OTG charge VBUS.
func (r *RegisterUsb2vbusdetectsetType) SetChargevbus(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb2vbusdetectsetFieldChargevbusMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb2vbusdetectsetFieldChargevbusMask)
	}
}

// RegisterUsb2vbusdetectclrType USB VBUS Detect Register
type RegisterUsb2vbusdetectclrType uint32

func (r *RegisterUsb2vbusdetectclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsb2vbusdetectclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsb2vbusdetectclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsb2vbusdetectclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsb2vbusdetectclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterUsb2vbusdetectclrFieldVbusvalid_threshEnumType uint8

const (
	// RegisterUsb2vbusdetectclrFieldVbusvalidthreshEnum4v0 4.0V
	RegisterUsb2vbusdetectclrFieldVbusvalidthreshEnum4v0 RegisterUsb2vbusdetectclrFieldVbusvalid_threshEnumType = 0x0

	// RegisterUsb2vbusdetectclrFieldVbusvalidthreshEnum4v1 4.1V
	RegisterUsb2vbusdetectclrFieldVbusvalidthreshEnum4v1 RegisterUsb2vbusdetectclrFieldVbusvalid_threshEnumType = 0x1

	// RegisterUsb2vbusdetectclrFieldVbusvalidthreshEnum4v2 4.2V
	RegisterUsb2vbusdetectclrFieldVbusvalidthreshEnum4v2 RegisterUsb2vbusdetectclrFieldVbusvalid_threshEnumType = 0x2

	// RegisterUsb2vbusdetectclrFieldVbusvalidthreshEnum4v3 4.3V
	RegisterUsb2vbusdetectclrFieldVbusvalidthreshEnum4v3 RegisterUsb2vbusdetectclrFieldVbusvalid_threshEnumType = 0x3

	// RegisterUsb2vbusdetectclrFieldVbusvalidthreshEnum4v4 4.4V (default)
	RegisterUsb2vbusdetectclrFieldVbusvalidthreshEnum4v4 RegisterUsb2vbusdetectclrFieldVbusvalid_threshEnumType = 0x4

	// RegisterUsb2vbusdetectclrFieldVbusvalidthreshEnum4v5 4.5V
	RegisterUsb2vbusdetectclrFieldVbusvalidthreshEnum4v5 RegisterUsb2vbusdetectclrFieldVbusvalid_threshEnumType = 0x5

	// RegisterUsb2vbusdetectclrFieldVbusvalidthreshEnum4v6 4.6V
	RegisterUsb2vbusdetectclrFieldVbusvalidthreshEnum4v6 RegisterUsb2vbusdetectclrFieldVbusvalid_threshEnumType = 0x6

	// RegisterUsb2vbusdetectclrFieldVbusvalidthreshEnum4v7 4.7V
	RegisterUsb2vbusdetectclrFieldVbusvalidthreshEnum4v7 RegisterUsb2vbusdetectclrFieldVbusvalid_threshEnumType = 0x7

	RegisterUsb2vbusdetectclrFieldVbusvalidthreshShift = 0
	RegisterUsb2vbusdetectclrFieldVbusvalidthreshMask  = 0x7
)

// GetVbusvalidthresh Set the threshold for the VBUSVALID comparator
func (r *RegisterUsb2vbusdetectclrType) GetVbusvalidthresh() RegisterUsb2vbusdetectclrFieldVbusvalid_threshEnumType {
	return RegisterUsb2vbusdetectclrFieldVbusvalid_threshEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterUsb2vbusdetectclrFieldVbusvalidthreshMask) >> RegisterUsb2vbusdetectclrFieldVbusvalidthreshShift)
}

// SetVbusvalidthresh Set the threshold for the VBUSVALID comparator
func (r *RegisterUsb2vbusdetectclrType) SetVbusvalidthresh(value RegisterUsb2vbusdetectclrFieldVbusvalid_threshEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUsb2vbusdetectclrFieldVbusvalidthreshMask)|(uint32(value)<<RegisterUsb2vbusdetectclrFieldVbusvalidthreshShift))
}

const (
	RegisterUsb2vbusdetectclrFieldVbusvalidpwrupcmpsShift = 20
	RegisterUsb2vbusdetectclrFieldVbusvalidpwrupcmpsMask  = 0x100000
)

// GetVbusvalidpwrupcmps Powers up comparators for vbus_valid detector.
func (r *RegisterUsb2vbusdetectclrType) GetVbusvalidpwrupcmps() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb2vbusdetectclrFieldVbusvalidpwrupcmpsMask) != 0
}

// SetVbusvalidpwrupcmps Powers up comparators for vbus_valid detector.
func (r *RegisterUsb2vbusdetectclrType) SetVbusvalidpwrupcmps(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb2vbusdetectclrFieldVbusvalidpwrupcmpsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb2vbusdetectclrFieldVbusvalidpwrupcmpsMask)
	}
}

const (
	RegisterUsb2vbusdetectclrFieldDischargevbusShift = 26
	RegisterUsb2vbusdetectclrFieldDischargevbusMask  = 0x4000000
)

// GetDischargevbus USB OTG discharge VBUS.
func (r *RegisterUsb2vbusdetectclrType) GetDischargevbus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb2vbusdetectclrFieldDischargevbusMask) != 0
}

// SetDischargevbus USB OTG discharge VBUS.
func (r *RegisterUsb2vbusdetectclrType) SetDischargevbus(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb2vbusdetectclrFieldDischargevbusMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb2vbusdetectclrFieldDischargevbusMask)
	}
}

const (
	RegisterUsb2vbusdetectclrFieldChargevbusShift = 27
	RegisterUsb2vbusdetectclrFieldChargevbusMask  = 0x8000000
)

// GetChargevbus USB OTG charge VBUS.
func (r *RegisterUsb2vbusdetectclrType) GetChargevbus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb2vbusdetectclrFieldChargevbusMask) != 0
}

// SetChargevbus USB OTG charge VBUS.
func (r *RegisterUsb2vbusdetectclrType) SetChargevbus(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb2vbusdetectclrFieldChargevbusMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb2vbusdetectclrFieldChargevbusMask)
	}
}

// RegisterUsb2vbusdetecttogType USB VBUS Detect Register
type RegisterUsb2vbusdetecttogType uint32

func (r *RegisterUsb2vbusdetecttogType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsb2vbusdetecttogType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsb2vbusdetecttogType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsb2vbusdetecttogType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsb2vbusdetecttogType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterUsb2vbusdetecttogFieldVbusvalid_threshEnumType uint8

const (
	// RegisterUsb2vbusdetecttogFieldVbusvalidthreshEnum4v0 4.0V
	RegisterUsb2vbusdetecttogFieldVbusvalidthreshEnum4v0 RegisterUsb2vbusdetecttogFieldVbusvalid_threshEnumType = 0x0

	// RegisterUsb2vbusdetecttogFieldVbusvalidthreshEnum4v1 4.1V
	RegisterUsb2vbusdetecttogFieldVbusvalidthreshEnum4v1 RegisterUsb2vbusdetecttogFieldVbusvalid_threshEnumType = 0x1

	// RegisterUsb2vbusdetecttogFieldVbusvalidthreshEnum4v2 4.2V
	RegisterUsb2vbusdetecttogFieldVbusvalidthreshEnum4v2 RegisterUsb2vbusdetecttogFieldVbusvalid_threshEnumType = 0x2

	// RegisterUsb2vbusdetecttogFieldVbusvalidthreshEnum4v3 4.3V
	RegisterUsb2vbusdetecttogFieldVbusvalidthreshEnum4v3 RegisterUsb2vbusdetecttogFieldVbusvalid_threshEnumType = 0x3

	// RegisterUsb2vbusdetecttogFieldVbusvalidthreshEnum4v4 4.4V (default)
	RegisterUsb2vbusdetecttogFieldVbusvalidthreshEnum4v4 RegisterUsb2vbusdetecttogFieldVbusvalid_threshEnumType = 0x4

	// RegisterUsb2vbusdetecttogFieldVbusvalidthreshEnum4v5 4.5V
	RegisterUsb2vbusdetecttogFieldVbusvalidthreshEnum4v5 RegisterUsb2vbusdetecttogFieldVbusvalid_threshEnumType = 0x5

	// RegisterUsb2vbusdetecttogFieldVbusvalidthreshEnum4v6 4.6V
	RegisterUsb2vbusdetecttogFieldVbusvalidthreshEnum4v6 RegisterUsb2vbusdetecttogFieldVbusvalid_threshEnumType = 0x6

	// RegisterUsb2vbusdetecttogFieldVbusvalidthreshEnum4v7 4.7V
	RegisterUsb2vbusdetecttogFieldVbusvalidthreshEnum4v7 RegisterUsb2vbusdetecttogFieldVbusvalid_threshEnumType = 0x7

	RegisterUsb2vbusdetecttogFieldVbusvalidthreshShift = 0
	RegisterUsb2vbusdetecttogFieldVbusvalidthreshMask  = 0x7
)

// GetVbusvalidthresh Set the threshold for the VBUSVALID comparator
func (r *RegisterUsb2vbusdetecttogType) GetVbusvalidthresh() RegisterUsb2vbusdetecttogFieldVbusvalid_threshEnumType {
	return RegisterUsb2vbusdetecttogFieldVbusvalid_threshEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterUsb2vbusdetecttogFieldVbusvalidthreshMask) >> RegisterUsb2vbusdetecttogFieldVbusvalidthreshShift)
}

// SetVbusvalidthresh Set the threshold for the VBUSVALID comparator
func (r *RegisterUsb2vbusdetecttogType) SetVbusvalidthresh(value RegisterUsb2vbusdetecttogFieldVbusvalid_threshEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUsb2vbusdetecttogFieldVbusvalidthreshMask)|(uint32(value)<<RegisterUsb2vbusdetecttogFieldVbusvalidthreshShift))
}

const (
	RegisterUsb2vbusdetecttogFieldVbusvalidpwrupcmpsShift = 20
	RegisterUsb2vbusdetecttogFieldVbusvalidpwrupcmpsMask  = 0x100000
)

// GetVbusvalidpwrupcmps Powers up comparators for vbus_valid detector.
func (r *RegisterUsb2vbusdetecttogType) GetVbusvalidpwrupcmps() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb2vbusdetecttogFieldVbusvalidpwrupcmpsMask) != 0
}

// SetVbusvalidpwrupcmps Powers up comparators for vbus_valid detector.
func (r *RegisterUsb2vbusdetecttogType) SetVbusvalidpwrupcmps(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb2vbusdetecttogFieldVbusvalidpwrupcmpsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb2vbusdetecttogFieldVbusvalidpwrupcmpsMask)
	}
}

const (
	RegisterUsb2vbusdetecttogFieldDischargevbusShift = 26
	RegisterUsb2vbusdetecttogFieldDischargevbusMask  = 0x4000000
)

// GetDischargevbus USB OTG discharge VBUS.
func (r *RegisterUsb2vbusdetecttogType) GetDischargevbus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb2vbusdetecttogFieldDischargevbusMask) != 0
}

// SetDischargevbus USB OTG discharge VBUS.
func (r *RegisterUsb2vbusdetecttogType) SetDischargevbus(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb2vbusdetecttogFieldDischargevbusMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb2vbusdetecttogFieldDischargevbusMask)
	}
}

const (
	RegisterUsb2vbusdetecttogFieldChargevbusShift = 27
	RegisterUsb2vbusdetecttogFieldChargevbusMask  = 0x8000000
)

// GetChargevbus USB OTG charge VBUS.
func (r *RegisterUsb2vbusdetecttogType) GetChargevbus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb2vbusdetecttogFieldChargevbusMask) != 0
}

// SetChargevbus USB OTG charge VBUS.
func (r *RegisterUsb2vbusdetecttogType) SetChargevbus(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb2vbusdetecttogFieldChargevbusMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb2vbusdetecttogFieldChargevbusMask)
	}
}

// RegisterUsb2chrgdetectType USB Charger Detect Register
type RegisterUsb2chrgdetectType uint32

func (r *RegisterUsb2chrgdetectType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsb2chrgdetectType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsb2chrgdetectType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsb2chrgdetectType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsb2chrgdetectType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterUsb2chrgdetectFieldChk_contactEnumType bool

const (
	// RegisterUsb2chrgdetectFieldChkcontactEnumNo_check Do not check the contact of USB plug.
	RegisterUsb2chrgdetectFieldChkcontactEnumNo_check RegisterUsb2chrgdetectFieldChk_contactEnumType = false

	// RegisterUsb2chrgdetectFieldChkcontactEnumCheck Check whether the USB plug has been in contact with each other
	RegisterUsb2chrgdetectFieldChkcontactEnumCheck RegisterUsb2chrgdetectFieldChk_contactEnumType = true

	RegisterUsb2chrgdetectFieldChkcontactShift = 18
	RegisterUsb2chrgdetectFieldChkcontactMask  = 0x40000
)

// GetChkcontact Check the contact of USB plug
func (r *RegisterUsb2chrgdetectType) GetChkcontact() RegisterUsb2chrgdetectFieldChk_contactEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb2chrgdetectFieldChkcontactMask) != 0
}

// SetChkcontact Check the contact of USB plug
func (r *RegisterUsb2chrgdetectType) SetChkcontact(value RegisterUsb2chrgdetectFieldChk_contactEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb2chrgdetectFieldChkcontactMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb2chrgdetectFieldChkcontactMask)
	}
}

type RegisterUsb2chrgdetectFieldChk_chrg_bEnumType bool

const (
	// RegisterUsb2chrgdetectFieldChkchrgbEnumCheck Check whether a charger (either a dedicated charger or a host charger) is connected to USB port.
	RegisterUsb2chrgdetectFieldChkchrgbEnumCheck RegisterUsb2chrgdetectFieldChk_chrg_bEnumType = false

	// RegisterUsb2chrgdetectFieldChkchrgbEnumNo_check Do not check whether a charger is connected to the USB port.
	RegisterUsb2chrgdetectFieldChkchrgbEnumNo_check RegisterUsb2chrgdetectFieldChk_chrg_bEnumType = true

	RegisterUsb2chrgdetectFieldChkchrgbShift = 19
	RegisterUsb2chrgdetectFieldChkchrgbMask  = 0x80000
)

// GetChkchrgb Check the charger connection
func (r *RegisterUsb2chrgdetectType) GetChkchrgb() RegisterUsb2chrgdetectFieldChk_chrg_bEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb2chrgdetectFieldChkchrgbMask) != 0
}

// SetChkchrgb Check the charger connection
func (r *RegisterUsb2chrgdetectType) SetChkchrgb(value RegisterUsb2chrgdetectFieldChk_chrg_bEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb2chrgdetectFieldChkchrgbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb2chrgdetectFieldChkchrgbMask)
	}
}

type RegisterUsb2chrgdetectFieldEn_bEnumType bool

const (
	// RegisterUsb2chrgdetectFieldEnbEnumEnable Enable the charger detector.
	RegisterUsb2chrgdetectFieldEnbEnumEnable RegisterUsb2chrgdetectFieldEn_bEnumType = false

	// RegisterUsb2chrgdetectFieldEnbEnumDisable Disable the charger detector.
	RegisterUsb2chrgdetectFieldEnbEnumDisable RegisterUsb2chrgdetectFieldEn_bEnumType = true

	RegisterUsb2chrgdetectFieldEnbShift = 20
	RegisterUsb2chrgdetectFieldEnbMask  = 0x100000
)

// GetEnb Control the charger detector.
func (r *RegisterUsb2chrgdetectType) GetEnb() RegisterUsb2chrgdetectFieldEn_bEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb2chrgdetectFieldEnbMask) != 0
}

// SetEnb Control the charger detector.
func (r *RegisterUsb2chrgdetectType) SetEnb(value RegisterUsb2chrgdetectFieldEn_bEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb2chrgdetectFieldEnbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb2chrgdetectFieldEnbMask)
	}
}

// RegisterUsb2chrgdetectsetType USB Charger Detect Register
type RegisterUsb2chrgdetectsetType uint32

func (r *RegisterUsb2chrgdetectsetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsb2chrgdetectsetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsb2chrgdetectsetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsb2chrgdetectsetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsb2chrgdetectsetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterUsb2chrgdetectsetFieldChk_contactEnumType bool

const (
	// RegisterUsb2chrgdetectsetFieldChkcontactEnumNo_check Do not check the contact of USB plug.
	RegisterUsb2chrgdetectsetFieldChkcontactEnumNo_check RegisterUsb2chrgdetectsetFieldChk_contactEnumType = false

	// RegisterUsb2chrgdetectsetFieldChkcontactEnumCheck Check whether the USB plug has been in contact with each other
	RegisterUsb2chrgdetectsetFieldChkcontactEnumCheck RegisterUsb2chrgdetectsetFieldChk_contactEnumType = true

	RegisterUsb2chrgdetectsetFieldChkcontactShift = 18
	RegisterUsb2chrgdetectsetFieldChkcontactMask  = 0x40000
)

// GetChkcontact Check the contact of USB plug
func (r *RegisterUsb2chrgdetectsetType) GetChkcontact() RegisterUsb2chrgdetectsetFieldChk_contactEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb2chrgdetectsetFieldChkcontactMask) != 0
}

// SetChkcontact Check the contact of USB plug
func (r *RegisterUsb2chrgdetectsetType) SetChkcontact(value RegisterUsb2chrgdetectsetFieldChk_contactEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb2chrgdetectsetFieldChkcontactMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb2chrgdetectsetFieldChkcontactMask)
	}
}

type RegisterUsb2chrgdetectsetFieldChk_chrg_bEnumType bool

const (
	// RegisterUsb2chrgdetectsetFieldChkchrgbEnumCheck Check whether a charger (either a dedicated charger or a host charger) is connected to USB port.
	RegisterUsb2chrgdetectsetFieldChkchrgbEnumCheck RegisterUsb2chrgdetectsetFieldChk_chrg_bEnumType = false

	// RegisterUsb2chrgdetectsetFieldChkchrgbEnumNo_check Do not check whether a charger is connected to the USB port.
	RegisterUsb2chrgdetectsetFieldChkchrgbEnumNo_check RegisterUsb2chrgdetectsetFieldChk_chrg_bEnumType = true

	RegisterUsb2chrgdetectsetFieldChkchrgbShift = 19
	RegisterUsb2chrgdetectsetFieldChkchrgbMask  = 0x80000
)

// GetChkchrgb Check the charger connection
func (r *RegisterUsb2chrgdetectsetType) GetChkchrgb() RegisterUsb2chrgdetectsetFieldChk_chrg_bEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb2chrgdetectsetFieldChkchrgbMask) != 0
}

// SetChkchrgb Check the charger connection
func (r *RegisterUsb2chrgdetectsetType) SetChkchrgb(value RegisterUsb2chrgdetectsetFieldChk_chrg_bEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb2chrgdetectsetFieldChkchrgbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb2chrgdetectsetFieldChkchrgbMask)
	}
}

type RegisterUsb2chrgdetectsetFieldEn_bEnumType bool

const (
	// RegisterUsb2chrgdetectsetFieldEnbEnumEnable Enable the charger detector.
	RegisterUsb2chrgdetectsetFieldEnbEnumEnable RegisterUsb2chrgdetectsetFieldEn_bEnumType = false

	// RegisterUsb2chrgdetectsetFieldEnbEnumDisable Disable the charger detector.
	RegisterUsb2chrgdetectsetFieldEnbEnumDisable RegisterUsb2chrgdetectsetFieldEn_bEnumType = true

	RegisterUsb2chrgdetectsetFieldEnbShift = 20
	RegisterUsb2chrgdetectsetFieldEnbMask  = 0x100000
)

// GetEnb Control the charger detector.
func (r *RegisterUsb2chrgdetectsetType) GetEnb() RegisterUsb2chrgdetectsetFieldEn_bEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb2chrgdetectsetFieldEnbMask) != 0
}

// SetEnb Control the charger detector.
func (r *RegisterUsb2chrgdetectsetType) SetEnb(value RegisterUsb2chrgdetectsetFieldEn_bEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb2chrgdetectsetFieldEnbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb2chrgdetectsetFieldEnbMask)
	}
}

// RegisterUsb2chrgdetectclrType USB Charger Detect Register
type RegisterUsb2chrgdetectclrType uint32

func (r *RegisterUsb2chrgdetectclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsb2chrgdetectclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsb2chrgdetectclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsb2chrgdetectclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsb2chrgdetectclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterUsb2chrgdetectclrFieldChk_contactEnumType bool

const (
	// RegisterUsb2chrgdetectclrFieldChkcontactEnumNo_check Do not check the contact of USB plug.
	RegisterUsb2chrgdetectclrFieldChkcontactEnumNo_check RegisterUsb2chrgdetectclrFieldChk_contactEnumType = false

	// RegisterUsb2chrgdetectclrFieldChkcontactEnumCheck Check whether the USB plug has been in contact with each other
	RegisterUsb2chrgdetectclrFieldChkcontactEnumCheck RegisterUsb2chrgdetectclrFieldChk_contactEnumType = true

	RegisterUsb2chrgdetectclrFieldChkcontactShift = 18
	RegisterUsb2chrgdetectclrFieldChkcontactMask  = 0x40000
)

// GetChkcontact Check the contact of USB plug
func (r *RegisterUsb2chrgdetectclrType) GetChkcontact() RegisterUsb2chrgdetectclrFieldChk_contactEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb2chrgdetectclrFieldChkcontactMask) != 0
}

// SetChkcontact Check the contact of USB plug
func (r *RegisterUsb2chrgdetectclrType) SetChkcontact(value RegisterUsb2chrgdetectclrFieldChk_contactEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb2chrgdetectclrFieldChkcontactMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb2chrgdetectclrFieldChkcontactMask)
	}
}

type RegisterUsb2chrgdetectclrFieldChk_chrg_bEnumType bool

const (
	// RegisterUsb2chrgdetectclrFieldChkchrgbEnumCheck Check whether a charger (either a dedicated charger or a host charger) is connected to USB port.
	RegisterUsb2chrgdetectclrFieldChkchrgbEnumCheck RegisterUsb2chrgdetectclrFieldChk_chrg_bEnumType = false

	// RegisterUsb2chrgdetectclrFieldChkchrgbEnumNo_check Do not check whether a charger is connected to the USB port.
	RegisterUsb2chrgdetectclrFieldChkchrgbEnumNo_check RegisterUsb2chrgdetectclrFieldChk_chrg_bEnumType = true

	RegisterUsb2chrgdetectclrFieldChkchrgbShift = 19
	RegisterUsb2chrgdetectclrFieldChkchrgbMask  = 0x80000
)

// GetChkchrgb Check the charger connection
func (r *RegisterUsb2chrgdetectclrType) GetChkchrgb() RegisterUsb2chrgdetectclrFieldChk_chrg_bEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb2chrgdetectclrFieldChkchrgbMask) != 0
}

// SetChkchrgb Check the charger connection
func (r *RegisterUsb2chrgdetectclrType) SetChkchrgb(value RegisterUsb2chrgdetectclrFieldChk_chrg_bEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb2chrgdetectclrFieldChkchrgbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb2chrgdetectclrFieldChkchrgbMask)
	}
}

type RegisterUsb2chrgdetectclrFieldEn_bEnumType bool

const (
	// RegisterUsb2chrgdetectclrFieldEnbEnumEnable Enable the charger detector.
	RegisterUsb2chrgdetectclrFieldEnbEnumEnable RegisterUsb2chrgdetectclrFieldEn_bEnumType = false

	// RegisterUsb2chrgdetectclrFieldEnbEnumDisable Disable the charger detector.
	RegisterUsb2chrgdetectclrFieldEnbEnumDisable RegisterUsb2chrgdetectclrFieldEn_bEnumType = true

	RegisterUsb2chrgdetectclrFieldEnbShift = 20
	RegisterUsb2chrgdetectclrFieldEnbMask  = 0x100000
)

// GetEnb Control the charger detector.
func (r *RegisterUsb2chrgdetectclrType) GetEnb() RegisterUsb2chrgdetectclrFieldEn_bEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb2chrgdetectclrFieldEnbMask) != 0
}

// SetEnb Control the charger detector.
func (r *RegisterUsb2chrgdetectclrType) SetEnb(value RegisterUsb2chrgdetectclrFieldEn_bEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb2chrgdetectclrFieldEnbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb2chrgdetectclrFieldEnbMask)
	}
}

// RegisterUsb2chrgdetecttogType USB Charger Detect Register
type RegisterUsb2chrgdetecttogType uint32

func (r *RegisterUsb2chrgdetecttogType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsb2chrgdetecttogType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsb2chrgdetecttogType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsb2chrgdetecttogType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsb2chrgdetecttogType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterUsb2chrgdetecttogFieldChk_contactEnumType bool

const (
	// RegisterUsb2chrgdetecttogFieldChkcontactEnumNo_check Do not check the contact of USB plug.
	RegisterUsb2chrgdetecttogFieldChkcontactEnumNo_check RegisterUsb2chrgdetecttogFieldChk_contactEnumType = false

	// RegisterUsb2chrgdetecttogFieldChkcontactEnumCheck Check whether the USB plug has been in contact with each other
	RegisterUsb2chrgdetecttogFieldChkcontactEnumCheck RegisterUsb2chrgdetecttogFieldChk_contactEnumType = true

	RegisterUsb2chrgdetecttogFieldChkcontactShift = 18
	RegisterUsb2chrgdetecttogFieldChkcontactMask  = 0x40000
)

// GetChkcontact Check the contact of USB plug
func (r *RegisterUsb2chrgdetecttogType) GetChkcontact() RegisterUsb2chrgdetecttogFieldChk_contactEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb2chrgdetecttogFieldChkcontactMask) != 0
}

// SetChkcontact Check the contact of USB plug
func (r *RegisterUsb2chrgdetecttogType) SetChkcontact(value RegisterUsb2chrgdetecttogFieldChk_contactEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb2chrgdetecttogFieldChkcontactMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb2chrgdetecttogFieldChkcontactMask)
	}
}

type RegisterUsb2chrgdetecttogFieldChk_chrg_bEnumType bool

const (
	// RegisterUsb2chrgdetecttogFieldChkchrgbEnumCheck Check whether a charger (either a dedicated charger or a host charger) is connected to USB port.
	RegisterUsb2chrgdetecttogFieldChkchrgbEnumCheck RegisterUsb2chrgdetecttogFieldChk_chrg_bEnumType = false

	// RegisterUsb2chrgdetecttogFieldChkchrgbEnumNo_check Do not check whether a charger is connected to the USB port.
	RegisterUsb2chrgdetecttogFieldChkchrgbEnumNo_check RegisterUsb2chrgdetecttogFieldChk_chrg_bEnumType = true

	RegisterUsb2chrgdetecttogFieldChkchrgbShift = 19
	RegisterUsb2chrgdetecttogFieldChkchrgbMask  = 0x80000
)

// GetChkchrgb Check the charger connection
func (r *RegisterUsb2chrgdetecttogType) GetChkchrgb() RegisterUsb2chrgdetecttogFieldChk_chrg_bEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb2chrgdetecttogFieldChkchrgbMask) != 0
}

// SetChkchrgb Check the charger connection
func (r *RegisterUsb2chrgdetecttogType) SetChkchrgb(value RegisterUsb2chrgdetecttogFieldChk_chrg_bEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb2chrgdetecttogFieldChkchrgbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb2chrgdetecttogFieldChkchrgbMask)
	}
}

type RegisterUsb2chrgdetecttogFieldEn_bEnumType bool

const (
	// RegisterUsb2chrgdetecttogFieldEnbEnumEnable Enable the charger detector.
	RegisterUsb2chrgdetecttogFieldEnbEnumEnable RegisterUsb2chrgdetecttogFieldEn_bEnumType = false

	// RegisterUsb2chrgdetecttogFieldEnbEnumDisable Disable the charger detector.
	RegisterUsb2chrgdetecttogFieldEnbEnumDisable RegisterUsb2chrgdetecttogFieldEn_bEnumType = true

	RegisterUsb2chrgdetecttogFieldEnbShift = 20
	RegisterUsb2chrgdetecttogFieldEnbMask  = 0x100000
)

// GetEnb Control the charger detector.
func (r *RegisterUsb2chrgdetecttogType) GetEnb() RegisterUsb2chrgdetecttogFieldEn_bEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb2chrgdetecttogFieldEnbMask) != 0
}

// SetEnb Control the charger detector.
func (r *RegisterUsb2chrgdetecttogType) SetEnb(value RegisterUsb2chrgdetecttogFieldEn_bEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb2chrgdetecttogFieldEnbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb2chrgdetecttogFieldEnbMask)
	}
}

// RegisterUsb2vbusdetectstatType USB VBUS Detect Status Register
type RegisterUsb2vbusdetectstatType uint32

func (r *RegisterUsb2vbusdetectstatType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsb2vbusdetectstatType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsb2vbusdetectstatType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsb2vbusdetectstatType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsb2vbusdetectstatType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUsb2vbusdetectstatFieldSessendShift = 0
	RegisterUsb2vbusdetectstatFieldSessendMask  = 0x1
)

// GetSessend Session End for USB OTG
func (r *RegisterUsb2vbusdetectstatType) GetSessend() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb2vbusdetectstatFieldSessendMask) != 0
}

const (
	RegisterUsb2vbusdetectstatFieldBvalidShift = 1
	RegisterUsb2vbusdetectstatFieldBvalidMask  = 0x2
)

// GetBvalid Indicates VBus is valid for a B-peripheral
func (r *RegisterUsb2vbusdetectstatType) GetBvalid() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb2vbusdetectstatFieldBvalidMask) != 0
}

const (
	RegisterUsb2vbusdetectstatFieldAvalidShift = 2
	RegisterUsb2vbusdetectstatFieldAvalidMask  = 0x4
)

// GetAvalid Indicates VBus is valid for a A-peripheral
func (r *RegisterUsb2vbusdetectstatType) GetAvalid() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb2vbusdetectstatFieldAvalidMask) != 0
}

const (
	RegisterUsb2vbusdetectstatFieldVbusvalidShift = 3
	RegisterUsb2vbusdetectstatFieldVbusvalidMask  = 0x8
)

// GetVbusvalid VBus valid for USB OTG
func (r *RegisterUsb2vbusdetectstatType) GetVbusvalid() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb2vbusdetectstatFieldVbusvalidMask) != 0
}

// RegisterUsb2chrgdetectstatType USB Charger Detect Status Register
type RegisterUsb2chrgdetectstatType uint32

func (r *RegisterUsb2chrgdetectstatType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsb2chrgdetectstatType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsb2chrgdetectstatType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsb2chrgdetectstatType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsb2chrgdetectstatType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterUsb2chrgdetectstatFieldPlug_contactEnumType bool

const (
	// RegisterUsb2chrgdetectstatFieldPlugcontactEnumNo_contact The USB plug has not made contact.
	RegisterUsb2chrgdetectstatFieldPlugcontactEnumNo_contact RegisterUsb2chrgdetectstatFieldPlug_contactEnumType = false

	// RegisterUsb2chrgdetectstatFieldPlugcontactEnumGood_contact The USB plug has made good contact.
	RegisterUsb2chrgdetectstatFieldPlugcontactEnumGood_contact RegisterUsb2chrgdetectstatFieldPlug_contactEnumType = true

	RegisterUsb2chrgdetectstatFieldPlugcontactShift = 0
	RegisterUsb2chrgdetectstatFieldPlugcontactMask  = 0x1
)

// GetPlugcontact State of the USB plug contact detector.
func (r *RegisterUsb2chrgdetectstatType) GetPlugcontact() RegisterUsb2chrgdetectstatFieldPlug_contactEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb2chrgdetectstatFieldPlugcontactMask) != 0
}

type RegisterUsb2chrgdetectstatFieldChrg_detectedEnumType bool

const (
	// RegisterUsb2chrgdetectstatFieldChrgdetectedEnumCharger_not_present The USB port is not connected to a charger.
	RegisterUsb2chrgdetectstatFieldChrgdetectedEnumCharger_not_present RegisterUsb2chrgdetectstatFieldChrg_detectedEnumType = false

	// RegisterUsb2chrgdetectstatFieldChrgdetectedEnumCharger_present A charger (either a dedicated charger or a host charger) is connected to the USB port.
	RegisterUsb2chrgdetectstatFieldChrgdetectedEnumCharger_present RegisterUsb2chrgdetectstatFieldChrg_detectedEnumType = true

	RegisterUsb2chrgdetectstatFieldChrgdetectedShift = 1
	RegisterUsb2chrgdetectstatFieldChrgdetectedMask  = 0x2
)

// GetChrgdetected State of charger detection. This bit is a read only version of the state of the analog signal.
func (r *RegisterUsb2chrgdetectstatType) GetChrgdetected() RegisterUsb2chrgdetectstatFieldChrg_detectedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb2chrgdetectstatFieldChrgdetectedMask) != 0
}

const (
	RegisterUsb2chrgdetectstatFieldDmstateShift = 2
	RegisterUsb2chrgdetectstatFieldDmstateMask  = 0x4
)

// GetDmstate DM line state output of the charger detector.
func (r *RegisterUsb2chrgdetectstatType) GetDmstate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb2chrgdetectstatFieldDmstateMask) != 0
}

const (
	RegisterUsb2chrgdetectstatFieldDpstateShift = 3
	RegisterUsb2chrgdetectstatFieldDpstateMask  = 0x8
)

// GetDpstate DP line state output of the charger detector.
func (r *RegisterUsb2chrgdetectstatType) GetDpstate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb2chrgdetectstatFieldDpstateMask) != 0
}

// RegisterUsb2loopbackType USB Loopback Test Register
type RegisterUsb2loopbackType uint32

func (r *RegisterUsb2loopbackType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsb2loopbackType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsb2loopbackType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsb2loopbackType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsb2loopbackType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUsb2loopbackFieldUtmiteststartShift = 0
	RegisterUsb2loopbackFieldUtmiteststartMask  = 0x1
)

// GetUtmiteststart Setting this bit can enable 1
func (r *RegisterUsb2loopbackType) GetUtmiteststart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb2loopbackFieldUtmiteststartMask) != 0
}

// SetUtmiteststart Setting this bit can enable 1
func (r *RegisterUsb2loopbackType) SetUtmiteststart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb2loopbackFieldUtmiteststartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb2loopbackFieldUtmiteststartMask)
	}
}

// RegisterUsb2loopbacksetType USB Loopback Test Register
type RegisterUsb2loopbacksetType uint32

func (r *RegisterUsb2loopbacksetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsb2loopbacksetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsb2loopbacksetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsb2loopbacksetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsb2loopbacksetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUsb2loopbacksetFieldUtmiteststartShift = 0
	RegisterUsb2loopbacksetFieldUtmiteststartMask  = 0x1
)

// GetUtmiteststart Setting this bit can enable 1
func (r *RegisterUsb2loopbacksetType) GetUtmiteststart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb2loopbacksetFieldUtmiteststartMask) != 0
}

// SetUtmiteststart Setting this bit can enable 1
func (r *RegisterUsb2loopbacksetType) SetUtmiteststart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb2loopbacksetFieldUtmiteststartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb2loopbacksetFieldUtmiteststartMask)
	}
}

// RegisterUsb2loopbackclrType USB Loopback Test Register
type RegisterUsb2loopbackclrType uint32

func (r *RegisterUsb2loopbackclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsb2loopbackclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsb2loopbackclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsb2loopbackclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsb2loopbackclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUsb2loopbackclrFieldUtmiteststartShift = 0
	RegisterUsb2loopbackclrFieldUtmiteststartMask  = 0x1
)

// GetUtmiteststart Setting this bit can enable 1
func (r *RegisterUsb2loopbackclrType) GetUtmiteststart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb2loopbackclrFieldUtmiteststartMask) != 0
}

// SetUtmiteststart Setting this bit can enable 1
func (r *RegisterUsb2loopbackclrType) SetUtmiteststart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb2loopbackclrFieldUtmiteststartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb2loopbackclrFieldUtmiteststartMask)
	}
}

// RegisterUsb2loopbacktogType USB Loopback Test Register
type RegisterUsb2loopbacktogType uint32

func (r *RegisterUsb2loopbacktogType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsb2loopbacktogType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsb2loopbacktogType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsb2loopbacktogType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsb2loopbacktogType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUsb2loopbacktogFieldUtmiteststartShift = 0
	RegisterUsb2loopbacktogFieldUtmiteststartMask  = 0x1
)

// GetUtmiteststart Setting this bit can enable 1
func (r *RegisterUsb2loopbacktogType) GetUtmiteststart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb2loopbacktogFieldUtmiteststartMask) != 0
}

// SetUtmiteststart Setting this bit can enable 1
func (r *RegisterUsb2loopbacktogType) SetUtmiteststart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb2loopbacktogFieldUtmiteststartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb2loopbacktogFieldUtmiteststartMask)
	}
}

// RegisterUsb2miscType USB Misc Register
type RegisterUsb2miscType uint32

func (r *RegisterUsb2miscType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsb2miscType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsb2miscType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsb2miscType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsb2miscType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUsb2miscFieldHsuseexternalrShift = 0
	RegisterUsb2miscFieldHsuseexternalrMask  = 0x1
)

// GetHsuseexternalr Use external resistor to generate the current bias for the high speed transmitter
func (r *RegisterUsb2miscType) GetHsuseexternalr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb2miscFieldHsuseexternalrMask) != 0
}

// SetHsuseexternalr Use external resistor to generate the current bias for the high speed transmitter
func (r *RegisterUsb2miscType) SetHsuseexternalr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb2miscFieldHsuseexternalrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb2miscFieldHsuseexternalrMask)
	}
}

const (
	RegisterUsb2miscFieldEndeglitchShift = 1
	RegisterUsb2miscFieldEndeglitchMask  = 0x2
)

// GetEndeglitch Enable the deglitching circuit of the USB PLL output.
func (r *RegisterUsb2miscType) GetEndeglitch() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb2miscFieldEndeglitchMask) != 0
}

// SetEndeglitch Enable the deglitching circuit of the USB PLL output.
func (r *RegisterUsb2miscType) SetEndeglitch(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb2miscFieldEndeglitchMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb2miscFieldEndeglitchMask)
	}
}

const (
	RegisterUsb2miscFieldEnclkutmiShift = 30
	RegisterUsb2miscFieldEnclkutmiMask  = 0x40000000
)

// GetEnclkutmi Enables the clk to the UTMI block.
func (r *RegisterUsb2miscType) GetEnclkutmi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb2miscFieldEnclkutmiMask) != 0
}

// SetEnclkutmi Enables the clk to the UTMI block.
func (r *RegisterUsb2miscType) SetEnclkutmi(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb2miscFieldEnclkutmiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb2miscFieldEnclkutmiMask)
	}
}

// RegisterUsb2miscsetType USB Misc Register
type RegisterUsb2miscsetType uint32

func (r *RegisterUsb2miscsetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsb2miscsetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsb2miscsetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsb2miscsetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsb2miscsetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUsb2miscsetFieldHsuseexternalrShift = 0
	RegisterUsb2miscsetFieldHsuseexternalrMask  = 0x1
)

// GetHsuseexternalr Use external resistor to generate the current bias for the high speed transmitter
func (r *RegisterUsb2miscsetType) GetHsuseexternalr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb2miscsetFieldHsuseexternalrMask) != 0
}

// SetHsuseexternalr Use external resistor to generate the current bias for the high speed transmitter
func (r *RegisterUsb2miscsetType) SetHsuseexternalr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb2miscsetFieldHsuseexternalrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb2miscsetFieldHsuseexternalrMask)
	}
}

const (
	RegisterUsb2miscsetFieldEndeglitchShift = 1
	RegisterUsb2miscsetFieldEndeglitchMask  = 0x2
)

// GetEndeglitch Enable the deglitching circuit of the USB PLL output.
func (r *RegisterUsb2miscsetType) GetEndeglitch() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb2miscsetFieldEndeglitchMask) != 0
}

// SetEndeglitch Enable the deglitching circuit of the USB PLL output.
func (r *RegisterUsb2miscsetType) SetEndeglitch(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb2miscsetFieldEndeglitchMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb2miscsetFieldEndeglitchMask)
	}
}

const (
	RegisterUsb2miscsetFieldEnclkutmiShift = 30
	RegisterUsb2miscsetFieldEnclkutmiMask  = 0x40000000
)

// GetEnclkutmi Enables the clk to the UTMI block.
func (r *RegisterUsb2miscsetType) GetEnclkutmi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb2miscsetFieldEnclkutmiMask) != 0
}

// SetEnclkutmi Enables the clk to the UTMI block.
func (r *RegisterUsb2miscsetType) SetEnclkutmi(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb2miscsetFieldEnclkutmiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb2miscsetFieldEnclkutmiMask)
	}
}

// RegisterUsb2miscclrType USB Misc Register
type RegisterUsb2miscclrType uint32

func (r *RegisterUsb2miscclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsb2miscclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsb2miscclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsb2miscclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsb2miscclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUsb2miscclrFieldHsuseexternalrShift = 0
	RegisterUsb2miscclrFieldHsuseexternalrMask  = 0x1
)

// GetHsuseexternalr Use external resistor to generate the current bias for the high speed transmitter
func (r *RegisterUsb2miscclrType) GetHsuseexternalr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb2miscclrFieldHsuseexternalrMask) != 0
}

// SetHsuseexternalr Use external resistor to generate the current bias for the high speed transmitter
func (r *RegisterUsb2miscclrType) SetHsuseexternalr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb2miscclrFieldHsuseexternalrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb2miscclrFieldHsuseexternalrMask)
	}
}

const (
	RegisterUsb2miscclrFieldEndeglitchShift = 1
	RegisterUsb2miscclrFieldEndeglitchMask  = 0x2
)

// GetEndeglitch Enable the deglitching circuit of the USB PLL output.
func (r *RegisterUsb2miscclrType) GetEndeglitch() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb2miscclrFieldEndeglitchMask) != 0
}

// SetEndeglitch Enable the deglitching circuit of the USB PLL output.
func (r *RegisterUsb2miscclrType) SetEndeglitch(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb2miscclrFieldEndeglitchMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb2miscclrFieldEndeglitchMask)
	}
}

const (
	RegisterUsb2miscclrFieldEnclkutmiShift = 30
	RegisterUsb2miscclrFieldEnclkutmiMask  = 0x40000000
)

// GetEnclkutmi Enables the clk to the UTMI block.
func (r *RegisterUsb2miscclrType) GetEnclkutmi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb2miscclrFieldEnclkutmiMask) != 0
}

// SetEnclkutmi Enables the clk to the UTMI block.
func (r *RegisterUsb2miscclrType) SetEnclkutmi(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb2miscclrFieldEnclkutmiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb2miscclrFieldEnclkutmiMask)
	}
}

// RegisterUsb2misctogType USB Misc Register
type RegisterUsb2misctogType uint32

func (r *RegisterUsb2misctogType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsb2misctogType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsb2misctogType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsb2misctogType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsb2misctogType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUsb2misctogFieldHsuseexternalrShift = 0
	RegisterUsb2misctogFieldHsuseexternalrMask  = 0x1
)

// GetHsuseexternalr Use external resistor to generate the current bias for the high speed transmitter
func (r *RegisterUsb2misctogType) GetHsuseexternalr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb2misctogFieldHsuseexternalrMask) != 0
}

// SetHsuseexternalr Use external resistor to generate the current bias for the high speed transmitter
func (r *RegisterUsb2misctogType) SetHsuseexternalr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb2misctogFieldHsuseexternalrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb2misctogFieldHsuseexternalrMask)
	}
}

const (
	RegisterUsb2misctogFieldEndeglitchShift = 1
	RegisterUsb2misctogFieldEndeglitchMask  = 0x2
)

// GetEndeglitch Enable the deglitching circuit of the USB PLL output.
func (r *RegisterUsb2misctogType) GetEndeglitch() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb2misctogFieldEndeglitchMask) != 0
}

// SetEndeglitch Enable the deglitching circuit of the USB PLL output.
func (r *RegisterUsb2misctogType) SetEndeglitch(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb2misctogFieldEndeglitchMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb2misctogFieldEndeglitchMask)
	}
}

const (
	RegisterUsb2misctogFieldEnclkutmiShift = 30
	RegisterUsb2misctogFieldEnclkutmiMask  = 0x40000000
)

// GetEnclkutmi Enables the clk to the UTMI block.
func (r *RegisterUsb2misctogType) GetEnclkutmi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsb2misctogFieldEnclkutmiMask) != 0
}

// SetEnclkutmi Enables the clk to the UTMI block.
func (r *RegisterUsb2misctogType) SetEnclkutmi(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsb2misctogFieldEnclkutmiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsb2misctogFieldEnclkutmiMask)
	}
}

// RegisterDigprogType Chip Silicon Version
type RegisterDigprogType uint32

func (r *RegisterDigprogType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDigprogType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDigprogType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDigprogType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDigprogType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterDigprogFieldSilicon_revisionEnumType uint32

const (
	// RegisterDigprogFieldSiliconrevisionEnumSilicon_revision_7077888 Silicon revision 1.0
	RegisterDigprogFieldSiliconrevisionEnumSilicon_revision_7077888 RegisterDigprogFieldSilicon_revisionEnumType = 0x6c0000

	RegisterDigprogFieldSiliconrevisionShift = 0
	RegisterDigprogFieldSiliconrevisionMask  = 0xffffffff
)

// GetSiliconrevision Chip silicon revision
func (r *RegisterDigprogType) GetSiliconrevision() RegisterDigprogFieldSilicon_revisionEnumType {
	return RegisterDigprogFieldSilicon_revisionEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterDigprogFieldSiliconrevisionMask) >> RegisterDigprogFieldSiliconrevisionShift)
}
