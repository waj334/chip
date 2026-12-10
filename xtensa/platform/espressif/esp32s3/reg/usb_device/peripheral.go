//go:build xtensa && lx7 && atomics && (esp32s3 || esp32s3qemu)

package usb_device

import (
	"unsafe"
	"volatile"
)

var (
	UsbDevice = (*_usbDevice)(unsafe.Pointer(uintptr(0x60038000)))
)

type _usbDevice struct {
	Ep1      RegisterEp1Type
	Ep1conf  RegisterEp1confType
	Intraw   RegisterIntrawType
	Intst    RegisterIntstType
	Intena   RegisterIntenaType
	Intclr   RegisterIntclrType
	Conf0    RegisterConf0Type
	Test     RegisterTestType
	Jfifost  RegisterJfifostType
	Framnum  RegisterFramnumType
	Inep0st  RegisterInep0stType
	Inep1st  RegisterInep1stType
	Inep2st  RegisterInep2stType
	Inep3st  RegisterInep3stType
	Outep0st RegisterOutep0stType
	Outep1st RegisterOutep1stType
	Outep2st RegisterOutep2stType
	Miscconf RegisterMiscconfType
	Memconf  RegisterMemconfType
	_        [52]byte
	Date     RegisterDateType
}

// RegisterEp1Type Endpoint 1 FIFO register
type RegisterEp1Type uint32

func (r *RegisterEp1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp1FieldRdwrbyteShift = 0
	RegisterEp1FieldRdwrbyteMask  = 0xff
)

// GetRdwrbyte Write and read byte data to/from UART Tx/Rx FIFO through this field. When USB_DEVICE_SERIAL_IN_EMPTY_INT is set, then user can write data (up to 64 bytes) into UART Tx FIFO. When USB_DEVICE_SERIAL_OUT_RECV_PKT_INT is set, user can check USB_DEVICE_OUT_EP1_WR_ADDR USB_DEVICE_OUT_EP0_RD_ADDR to know how many data is received, then read data from UART Rx FIFO.
func (r *RegisterEp1Type) GetRdwrbyte() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEp1FieldRdwrbyteMask) >> RegisterEp1FieldRdwrbyteShift)
}

// SetRdwrbyte Write and read byte data to/from UART Tx/Rx FIFO through this field. When USB_DEVICE_SERIAL_IN_EMPTY_INT is set, then user can write data (up to 64 bytes) into UART Tx FIFO. When USB_DEVICE_SERIAL_OUT_RECV_PKT_INT is set, user can check USB_DEVICE_OUT_EP1_WR_ADDR USB_DEVICE_OUT_EP0_RD_ADDR to know how many data is received, then read data from UART Rx FIFO.
func (r *RegisterEp1Type) SetRdwrbyte(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEp1FieldRdwrbyteMask)|(uint32(value)<<RegisterEp1FieldRdwrbyteShift))
}

// RegisterEp1confType Endpoint 1 configure and status register
type RegisterEp1confType uint32

func (r *RegisterEp1confType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEp1confType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEp1confType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEp1confType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEp1confType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEp1confFieldWrdoneShift = 0
	RegisterEp1confFieldWrdoneMask  = 0x1
)

// SetWrdone Set this bit to indicate writing byte data to UART Tx FIFO is done.
func (r *RegisterEp1confType) SetWrdone(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEp1confFieldWrdoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEp1confFieldWrdoneMask)
	}
}

const (
	RegisterEp1confFieldSerialinepdatafreeShift = 1
	RegisterEp1confFieldSerialinepdatafreeMask  = 0x2
)

// GetSerialinepdatafree 1'b1: Indicate UART Tx FIFO is not full and can write data into in. After writing USB_DEVICE_WR_DONE, this bit would be 0 until data in UART Tx FIFO is read by USB Host.
func (r *RegisterEp1confType) GetSerialinepdatafree() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp1confFieldSerialinepdatafreeMask) != 0
}

const (
	RegisterEp1confFieldSerialoutepdataavailShift = 2
	RegisterEp1confFieldSerialoutepdataavailMask  = 0x4
)

// GetSerialoutepdataavail 1'b1: Indicate there is data in UART Rx FIFO.
func (r *RegisterEp1confType) GetSerialoutepdataavail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEp1confFieldSerialoutepdataavailMask) != 0
}

// RegisterIntrawType Raw status interrupt
type RegisterIntrawType uint32

func (r *RegisterIntrawType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntrawType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntrawType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntrawType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntrawType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntrawFieldJtaginflushintrawShift = 0
	RegisterIntrawFieldJtaginflushintrawMask  = 0x1
)

// GetJtaginflushintraw The raw interrupt bit turns to high level when flush cmd is received for IN endpoint 2 of JTAG.
func (r *RegisterIntrawType) GetJtaginflushintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldJtaginflushintrawMask) != 0
}

// SetJtaginflushintraw The raw interrupt bit turns to high level when flush cmd is received for IN endpoint 2 of JTAG.
func (r *RegisterIntrawType) SetJtaginflushintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldJtaginflushintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldJtaginflushintrawMask)
	}
}

const (
	RegisterIntrawFieldSofintrawShift = 1
	RegisterIntrawFieldSofintrawMask  = 0x2
)

// GetSofintraw The raw interrupt bit turns to high level when SOF frame is received.
func (r *RegisterIntrawType) GetSofintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldSofintrawMask) != 0
}

// SetSofintraw The raw interrupt bit turns to high level when SOF frame is received.
func (r *RegisterIntrawType) SetSofintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldSofintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldSofintrawMask)
	}
}

const (
	RegisterIntrawFieldSerialoutrecvpktintrawShift = 2
	RegisterIntrawFieldSerialoutrecvpktintrawMask  = 0x4
)

// GetSerialoutrecvpktintraw The raw interrupt bit turns to high level when Serial Port OUT Endpoint received one packet.
func (r *RegisterIntrawType) GetSerialoutrecvpktintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldSerialoutrecvpktintrawMask) != 0
}

// SetSerialoutrecvpktintraw The raw interrupt bit turns to high level when Serial Port OUT Endpoint received one packet.
func (r *RegisterIntrawType) SetSerialoutrecvpktintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldSerialoutrecvpktintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldSerialoutrecvpktintrawMask)
	}
}

const (
	RegisterIntrawFieldSerialinemptyintrawShift = 3
	RegisterIntrawFieldSerialinemptyintrawMask  = 0x8
)

// GetSerialinemptyintraw The raw interrupt bit turns to high level when Serial Port IN Endpoint is empty.
func (r *RegisterIntrawType) GetSerialinemptyintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldSerialinemptyintrawMask) != 0
}

// SetSerialinemptyintraw The raw interrupt bit turns to high level when Serial Port IN Endpoint is empty.
func (r *RegisterIntrawType) SetSerialinemptyintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldSerialinemptyintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldSerialinemptyintrawMask)
	}
}

const (
	RegisterIntrawFieldPiderrintrawShift = 4
	RegisterIntrawFieldPiderrintrawMask  = 0x10
)

// GetPiderrintraw The raw interrupt bit turns to high level when pid error is detected.
func (r *RegisterIntrawType) GetPiderrintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldPiderrintrawMask) != 0
}

// SetPiderrintraw The raw interrupt bit turns to high level when pid error is detected.
func (r *RegisterIntrawType) SetPiderrintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldPiderrintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldPiderrintrawMask)
	}
}

const (
	RegisterIntrawFieldCrc5errintrawShift = 5
	RegisterIntrawFieldCrc5errintrawMask  = 0x20
)

// GetCrc5errintraw The raw interrupt bit turns to high level when CRC5 error is detected.
func (r *RegisterIntrawType) GetCrc5errintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldCrc5errintrawMask) != 0
}

// SetCrc5errintraw The raw interrupt bit turns to high level when CRC5 error is detected.
func (r *RegisterIntrawType) SetCrc5errintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldCrc5errintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldCrc5errintrawMask)
	}
}

const (
	RegisterIntrawFieldCrc16errintrawShift = 6
	RegisterIntrawFieldCrc16errintrawMask  = 0x40
)

// GetCrc16errintraw The raw interrupt bit turns to high level when CRC16 error is detected.
func (r *RegisterIntrawType) GetCrc16errintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldCrc16errintrawMask) != 0
}

// SetCrc16errintraw The raw interrupt bit turns to high level when CRC16 error is detected.
func (r *RegisterIntrawType) SetCrc16errintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldCrc16errintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldCrc16errintrawMask)
	}
}

const (
	RegisterIntrawFieldStufferrintrawShift = 7
	RegisterIntrawFieldStufferrintrawMask  = 0x80
)

// GetStufferrintraw The raw interrupt bit turns to high level when stuff error is detected.
func (r *RegisterIntrawType) GetStufferrintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldStufferrintrawMask) != 0
}

// SetStufferrintraw The raw interrupt bit turns to high level when stuff error is detected.
func (r *RegisterIntrawType) SetStufferrintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldStufferrintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldStufferrintrawMask)
	}
}

const (
	RegisterIntrawFieldIntokenrecinep1intrawShift = 8
	RegisterIntrawFieldIntokenrecinep1intrawMask  = 0x100
)

// GetIntokenrecinep1intraw The raw interrupt bit turns to high level when IN token for IN endpoint 1 is received.
func (r *RegisterIntrawType) GetIntokenrecinep1intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldIntokenrecinep1intrawMask) != 0
}

// SetIntokenrecinep1intraw The raw interrupt bit turns to high level when IN token for IN endpoint 1 is received.
func (r *RegisterIntrawType) SetIntokenrecinep1intraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldIntokenrecinep1intrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldIntokenrecinep1intrawMask)
	}
}

const (
	RegisterIntrawFieldUsbbusresetintrawShift = 9
	RegisterIntrawFieldUsbbusresetintrawMask  = 0x200
)

// GetUsbbusresetintraw The raw interrupt bit turns to high level when usb bus reset is detected.
func (r *RegisterIntrawType) GetUsbbusresetintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldUsbbusresetintrawMask) != 0
}

// SetUsbbusresetintraw The raw interrupt bit turns to high level when usb bus reset is detected.
func (r *RegisterIntrawType) SetUsbbusresetintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldUsbbusresetintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldUsbbusresetintrawMask)
	}
}

const (
	RegisterIntrawFieldOutep1zeropayloadintrawShift = 10
	RegisterIntrawFieldOutep1zeropayloadintrawMask  = 0x400
)

// GetOutep1zeropayloadintraw The raw interrupt bit turns to high level when OUT endpoint 1 received packet with zero palyload.
func (r *RegisterIntrawType) GetOutep1zeropayloadintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldOutep1zeropayloadintrawMask) != 0
}

// SetOutep1zeropayloadintraw The raw interrupt bit turns to high level when OUT endpoint 1 received packet with zero palyload.
func (r *RegisterIntrawType) SetOutep1zeropayloadintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldOutep1zeropayloadintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldOutep1zeropayloadintrawMask)
	}
}

const (
	RegisterIntrawFieldOutep2zeropayloadintrawShift = 11
	RegisterIntrawFieldOutep2zeropayloadintrawMask  = 0x800
)

// GetOutep2zeropayloadintraw The raw interrupt bit turns to high level when OUT endpoint 2 received packet with zero palyload.
func (r *RegisterIntrawType) GetOutep2zeropayloadintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldOutep2zeropayloadintrawMask) != 0
}

// SetOutep2zeropayloadintraw The raw interrupt bit turns to high level when OUT endpoint 2 received packet with zero palyload.
func (r *RegisterIntrawType) SetOutep2zeropayloadintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldOutep2zeropayloadintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldOutep2zeropayloadintrawMask)
	}
}

// RegisterIntstType Masked interrupt
type RegisterIntstType uint32

func (r *RegisterIntstType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntstType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntstType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntstType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntstType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntstFieldJtaginflushintstShift = 0
	RegisterIntstFieldJtaginflushintstMask  = 0x1
)

// GetJtaginflushintst The raw interrupt status bit for the USB_DEVICE_JTAG_IN_FLUSH_INT interrupt.
func (r *RegisterIntstType) GetJtaginflushintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldJtaginflushintstMask) != 0
}

const (
	RegisterIntstFieldSofintstShift = 1
	RegisterIntstFieldSofintstMask  = 0x2
)

// GetSofintst The raw interrupt status bit for the USB_DEVICE_SOF_INT interrupt.
func (r *RegisterIntstType) GetSofintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldSofintstMask) != 0
}

const (
	RegisterIntstFieldSerialoutrecvpktintstShift = 2
	RegisterIntstFieldSerialoutrecvpktintstMask  = 0x4
)

// GetSerialoutrecvpktintst The raw interrupt status bit for the USB_DEVICE_SERIAL_OUT_RECV_PKT_INT interrupt.
func (r *RegisterIntstType) GetSerialoutrecvpktintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldSerialoutrecvpktintstMask) != 0
}

const (
	RegisterIntstFieldSerialinemptyintstShift = 3
	RegisterIntstFieldSerialinemptyintstMask  = 0x8
)

// GetSerialinemptyintst The raw interrupt status bit for the USB_DEVICE_SERIAL_IN_EMPTY_INT interrupt.
func (r *RegisterIntstType) GetSerialinemptyintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldSerialinemptyintstMask) != 0
}

const (
	RegisterIntstFieldPiderrintstShift = 4
	RegisterIntstFieldPiderrintstMask  = 0x10
)

// GetPiderrintst The raw interrupt status bit for the USB_DEVICE_PID_ERR_INT interrupt.
func (r *RegisterIntstType) GetPiderrintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldPiderrintstMask) != 0
}

const (
	RegisterIntstFieldCrc5errintstShift = 5
	RegisterIntstFieldCrc5errintstMask  = 0x20
)

// GetCrc5errintst The raw interrupt status bit for the USB_DEVICE_CRC5_ERR_INT interrupt.
func (r *RegisterIntstType) GetCrc5errintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldCrc5errintstMask) != 0
}

const (
	RegisterIntstFieldCrc16errintstShift = 6
	RegisterIntstFieldCrc16errintstMask  = 0x40
)

// GetCrc16errintst The raw interrupt status bit for the USB_DEVICE_CRC16_ERR_INT interrupt.
func (r *RegisterIntstType) GetCrc16errintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldCrc16errintstMask) != 0
}

const (
	RegisterIntstFieldStufferrintstShift = 7
	RegisterIntstFieldStufferrintstMask  = 0x80
)

// GetStufferrintst The raw interrupt status bit for the USB_DEVICE_STUFF_ERR_INT interrupt.
func (r *RegisterIntstType) GetStufferrintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldStufferrintstMask) != 0
}

const (
	RegisterIntstFieldIntokenrecinep1intstShift = 8
	RegisterIntstFieldIntokenrecinep1intstMask  = 0x100
)

// GetIntokenrecinep1intst The raw interrupt status bit for the USB_DEVICE_IN_TOKEN_REC_IN_EP1_INT interrupt.
func (r *RegisterIntstType) GetIntokenrecinep1intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldIntokenrecinep1intstMask) != 0
}

const (
	RegisterIntstFieldUsbbusresetintstShift = 9
	RegisterIntstFieldUsbbusresetintstMask  = 0x200
)

// GetUsbbusresetintst The raw interrupt status bit for the USB_DEVICE_USB_BUS_RESET_INT interrupt.
func (r *RegisterIntstType) GetUsbbusresetintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldUsbbusresetintstMask) != 0
}

const (
	RegisterIntstFieldOutep1zeropayloadintstShift = 10
	RegisterIntstFieldOutep1zeropayloadintstMask  = 0x400
)

// GetOutep1zeropayloadintst The raw interrupt status bit for the USB_DEVICE_OUT_EP1_ZERO_PAYLOAD_INT interrupt.
func (r *RegisterIntstType) GetOutep1zeropayloadintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldOutep1zeropayloadintstMask) != 0
}

const (
	RegisterIntstFieldOutep2zeropayloadintstShift = 11
	RegisterIntstFieldOutep2zeropayloadintstMask  = 0x800
)

// GetOutep2zeropayloadintst The raw interrupt status bit for the USB_DEVICE_OUT_EP2_ZERO_PAYLOAD_INT interrupt.
func (r *RegisterIntstType) GetOutep2zeropayloadintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldOutep2zeropayloadintstMask) != 0
}

// RegisterIntenaType Interrupt enable bits
type RegisterIntenaType uint32

func (r *RegisterIntenaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntenaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntenaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntenaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntenaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntenaFieldJtaginflushintenaShift = 0
	RegisterIntenaFieldJtaginflushintenaMask  = 0x1
)

// GetJtaginflushintena The interrupt enable bit for the USB_DEVICE_JTAG_IN_FLUSH_INT interrupt.
func (r *RegisterIntenaType) GetJtaginflushintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldJtaginflushintenaMask) != 0
}

// SetJtaginflushintena The interrupt enable bit for the USB_DEVICE_JTAG_IN_FLUSH_INT interrupt.
func (r *RegisterIntenaType) SetJtaginflushintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldJtaginflushintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldJtaginflushintenaMask)
	}
}

const (
	RegisterIntenaFieldSofintenaShift = 1
	RegisterIntenaFieldSofintenaMask  = 0x2
)

// GetSofintena The interrupt enable bit for the USB_DEVICE_SOF_INT interrupt.
func (r *RegisterIntenaType) GetSofintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldSofintenaMask) != 0
}

// SetSofintena The interrupt enable bit for the USB_DEVICE_SOF_INT interrupt.
func (r *RegisterIntenaType) SetSofintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldSofintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldSofintenaMask)
	}
}

const (
	RegisterIntenaFieldSerialoutrecvpktintenaShift = 2
	RegisterIntenaFieldSerialoutrecvpktintenaMask  = 0x4
)

// GetSerialoutrecvpktintena The interrupt enable bit for the USB_DEVICE_SERIAL_OUT_RECV_PKT_INT interrupt.
func (r *RegisterIntenaType) GetSerialoutrecvpktintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldSerialoutrecvpktintenaMask) != 0
}

// SetSerialoutrecvpktintena The interrupt enable bit for the USB_DEVICE_SERIAL_OUT_RECV_PKT_INT interrupt.
func (r *RegisterIntenaType) SetSerialoutrecvpktintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldSerialoutrecvpktintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldSerialoutrecvpktintenaMask)
	}
}

const (
	RegisterIntenaFieldSerialinemptyintenaShift = 3
	RegisterIntenaFieldSerialinemptyintenaMask  = 0x8
)

// GetSerialinemptyintena The interrupt enable bit for the USB_DEVICE_SERIAL_IN_EMPTY_INT interrupt.
func (r *RegisterIntenaType) GetSerialinemptyintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldSerialinemptyintenaMask) != 0
}

// SetSerialinemptyintena The interrupt enable bit for the USB_DEVICE_SERIAL_IN_EMPTY_INT interrupt.
func (r *RegisterIntenaType) SetSerialinemptyintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldSerialinemptyintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldSerialinemptyintenaMask)
	}
}

const (
	RegisterIntenaFieldPiderrintenaShift = 4
	RegisterIntenaFieldPiderrintenaMask  = 0x10
)

// GetPiderrintena The interrupt enable bit for the USB_DEVICE_PID_ERR_INT interrupt.
func (r *RegisterIntenaType) GetPiderrintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldPiderrintenaMask) != 0
}

// SetPiderrintena The interrupt enable bit for the USB_DEVICE_PID_ERR_INT interrupt.
func (r *RegisterIntenaType) SetPiderrintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldPiderrintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldPiderrintenaMask)
	}
}

const (
	RegisterIntenaFieldCrc5errintenaShift = 5
	RegisterIntenaFieldCrc5errintenaMask  = 0x20
)

// GetCrc5errintena The interrupt enable bit for the USB_DEVICE_CRC5_ERR_INT interrupt.
func (r *RegisterIntenaType) GetCrc5errintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldCrc5errintenaMask) != 0
}

// SetCrc5errintena The interrupt enable bit for the USB_DEVICE_CRC5_ERR_INT interrupt.
func (r *RegisterIntenaType) SetCrc5errintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldCrc5errintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldCrc5errintenaMask)
	}
}

const (
	RegisterIntenaFieldCrc16errintenaShift = 6
	RegisterIntenaFieldCrc16errintenaMask  = 0x40
)

// GetCrc16errintena The interrupt enable bit for the USB_DEVICE_CRC16_ERR_INT interrupt.
func (r *RegisterIntenaType) GetCrc16errintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldCrc16errintenaMask) != 0
}

// SetCrc16errintena The interrupt enable bit for the USB_DEVICE_CRC16_ERR_INT interrupt.
func (r *RegisterIntenaType) SetCrc16errintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldCrc16errintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldCrc16errintenaMask)
	}
}

const (
	RegisterIntenaFieldStufferrintenaShift = 7
	RegisterIntenaFieldStufferrintenaMask  = 0x80
)

// GetStufferrintena The interrupt enable bit for the USB_DEVICE_STUFF_ERR_INT interrupt.
func (r *RegisterIntenaType) GetStufferrintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldStufferrintenaMask) != 0
}

// SetStufferrintena The interrupt enable bit for the USB_DEVICE_STUFF_ERR_INT interrupt.
func (r *RegisterIntenaType) SetStufferrintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldStufferrintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldStufferrintenaMask)
	}
}

const (
	RegisterIntenaFieldIntokenrecinep1intenaShift = 8
	RegisterIntenaFieldIntokenrecinep1intenaMask  = 0x100
)

// GetIntokenrecinep1intena The interrupt enable bit for the USB_DEVICE_IN_TOKEN_REC_IN_EP1_INT interrupt.
func (r *RegisterIntenaType) GetIntokenrecinep1intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldIntokenrecinep1intenaMask) != 0
}

// SetIntokenrecinep1intena The interrupt enable bit for the USB_DEVICE_IN_TOKEN_REC_IN_EP1_INT interrupt.
func (r *RegisterIntenaType) SetIntokenrecinep1intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldIntokenrecinep1intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldIntokenrecinep1intenaMask)
	}
}

const (
	RegisterIntenaFieldUsbbusresetintenaShift = 9
	RegisterIntenaFieldUsbbusresetintenaMask  = 0x200
)

// GetUsbbusresetintena The interrupt enable bit for the USB_DEVICE_USB_BUS_RESET_INT interrupt.
func (r *RegisterIntenaType) GetUsbbusresetintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldUsbbusresetintenaMask) != 0
}

// SetUsbbusresetintena The interrupt enable bit for the USB_DEVICE_USB_BUS_RESET_INT interrupt.
func (r *RegisterIntenaType) SetUsbbusresetintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldUsbbusresetintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldUsbbusresetintenaMask)
	}
}

const (
	RegisterIntenaFieldOutep1zeropayloadintenaShift = 10
	RegisterIntenaFieldOutep1zeropayloadintenaMask  = 0x400
)

// GetOutep1zeropayloadintena The interrupt enable bit for the USB_DEVICE_OUT_EP1_ZERO_PAYLOAD_INT interrupt.
func (r *RegisterIntenaType) GetOutep1zeropayloadintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldOutep1zeropayloadintenaMask) != 0
}

// SetOutep1zeropayloadintena The interrupt enable bit for the USB_DEVICE_OUT_EP1_ZERO_PAYLOAD_INT interrupt.
func (r *RegisterIntenaType) SetOutep1zeropayloadintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldOutep1zeropayloadintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldOutep1zeropayloadintenaMask)
	}
}

const (
	RegisterIntenaFieldOutep2zeropayloadintenaShift = 11
	RegisterIntenaFieldOutep2zeropayloadintenaMask  = 0x800
)

// GetOutep2zeropayloadintena The interrupt enable bit for the USB_DEVICE_OUT_EP2_ZERO_PAYLOAD_INT interrupt.
func (r *RegisterIntenaType) GetOutep2zeropayloadintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldOutep2zeropayloadintenaMask) != 0
}

// SetOutep2zeropayloadintena The interrupt enable bit for the USB_DEVICE_OUT_EP2_ZERO_PAYLOAD_INT interrupt.
func (r *RegisterIntenaType) SetOutep2zeropayloadintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldOutep2zeropayloadintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldOutep2zeropayloadintenaMask)
	}
}

// RegisterIntclrType Interrupt clear bits
type RegisterIntclrType uint32

func (r *RegisterIntclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntclrFieldJtaginflushintclrShift = 0
	RegisterIntclrFieldJtaginflushintclrMask  = 0x1
)

// SetJtaginflushintclr Set this bit to clear the USB_DEVICE_JTAG_IN_FLUSH_INT interrupt.
func (r *RegisterIntclrType) SetJtaginflushintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldJtaginflushintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldJtaginflushintclrMask)
	}
}

const (
	RegisterIntclrFieldSofintclrShift = 1
	RegisterIntclrFieldSofintclrMask  = 0x2
)

// SetSofintclr Set this bit to clear the USB_DEVICE_JTAG_SOF_INT interrupt.
func (r *RegisterIntclrType) SetSofintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldSofintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldSofintclrMask)
	}
}

const (
	RegisterIntclrFieldSerialoutrecvpktintclrShift = 2
	RegisterIntclrFieldSerialoutrecvpktintclrMask  = 0x4
)

// SetSerialoutrecvpktintclr Set this bit to clear the USB_DEVICE_SERIAL_OUT_RECV_PKT_INT interrupt.
func (r *RegisterIntclrType) SetSerialoutrecvpktintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldSerialoutrecvpktintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldSerialoutrecvpktintclrMask)
	}
}

const (
	RegisterIntclrFieldSerialinemptyintclrShift = 3
	RegisterIntclrFieldSerialinemptyintclrMask  = 0x8
)

// SetSerialinemptyintclr Set this bit to clear the USB_DEVICE_SERIAL_IN_EMPTY_INT interrupt.
func (r *RegisterIntclrType) SetSerialinemptyintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldSerialinemptyintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldSerialinemptyintclrMask)
	}
}

const (
	RegisterIntclrFieldPiderrintclrShift = 4
	RegisterIntclrFieldPiderrintclrMask  = 0x10
)

// SetPiderrintclr Set this bit to clear the USB_DEVICE_PID_ERR_INT interrupt.
func (r *RegisterIntclrType) SetPiderrintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldPiderrintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldPiderrintclrMask)
	}
}

const (
	RegisterIntclrFieldCrc5errintclrShift = 5
	RegisterIntclrFieldCrc5errintclrMask  = 0x20
)

// SetCrc5errintclr Set this bit to clear the USB_DEVICE_CRC5_ERR_INT interrupt.
func (r *RegisterIntclrType) SetCrc5errintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldCrc5errintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldCrc5errintclrMask)
	}
}

const (
	RegisterIntclrFieldCrc16errintclrShift = 6
	RegisterIntclrFieldCrc16errintclrMask  = 0x40
)

// SetCrc16errintclr Set this bit to clear the USB_DEVICE_CRC16_ERR_INT interrupt.
func (r *RegisterIntclrType) SetCrc16errintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldCrc16errintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldCrc16errintclrMask)
	}
}

const (
	RegisterIntclrFieldStufferrintclrShift = 7
	RegisterIntclrFieldStufferrintclrMask  = 0x80
)

// SetStufferrintclr Set this bit to clear the USB_DEVICE_STUFF_ERR_INT interrupt.
func (r *RegisterIntclrType) SetStufferrintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldStufferrintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldStufferrintclrMask)
	}
}

const (
	RegisterIntclrFieldIntokenrecinep1intclrShift = 8
	RegisterIntclrFieldIntokenrecinep1intclrMask  = 0x100
)

// SetIntokenrecinep1intclr Set this bit to clear the USB_DEVICE_IN_TOKEN_IN_EP1_INT interrupt.
func (r *RegisterIntclrType) SetIntokenrecinep1intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldIntokenrecinep1intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldIntokenrecinep1intclrMask)
	}
}

const (
	RegisterIntclrFieldUsbbusresetintclrShift = 9
	RegisterIntclrFieldUsbbusresetintclrMask  = 0x200
)

// SetUsbbusresetintclr Set this bit to clear the USB_DEVICE_USB_BUS_RESET_INT interrupt.
func (r *RegisterIntclrType) SetUsbbusresetintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldUsbbusresetintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldUsbbusresetintclrMask)
	}
}

const (
	RegisterIntclrFieldOutep1zeropayloadintclrShift = 10
	RegisterIntclrFieldOutep1zeropayloadintclrMask  = 0x400
)

// SetOutep1zeropayloadintclr Set this bit to clear the USB_DEVICE_OUT_EP1_ZERO_PAYLOAD_INT interrupt.
func (r *RegisterIntclrType) SetOutep1zeropayloadintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldOutep1zeropayloadintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldOutep1zeropayloadintclrMask)
	}
}

const (
	RegisterIntclrFieldOutep2zeropayloadintclrShift = 11
	RegisterIntclrFieldOutep2zeropayloadintclrMask  = 0x800
)

// SetOutep2zeropayloadintclr Set this bit to clear the USB_DEVICE_OUT_EP2_ZERO_PAYLOAD_INT interrupt.
func (r *RegisterIntclrType) SetOutep2zeropayloadintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldOutep2zeropayloadintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldOutep2zeropayloadintclrMask)
	}
}

// RegisterConf0Type Configure 0 register
type RegisterConf0Type uint32

func (r *RegisterConf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterConf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterConf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterConf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterConf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterConf0FieldPhyselShift = 0
	RegisterConf0FieldPhyselMask  = 0x1
)

// GetPhysel Select internal/external PHY
func (r *RegisterConf0Type) GetPhysel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldPhyselMask) != 0
}

// SetPhysel Select internal/external PHY
func (r *RegisterConf0Type) SetPhysel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldPhyselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldPhyselMask)
	}
}

const (
	RegisterConf0FieldExchgpinsoverrideShift = 1
	RegisterConf0FieldExchgpinsoverrideMask  = 0x2
)

// GetExchgpinsoverride Enable software control USB D+ D- exchange
func (r *RegisterConf0Type) GetExchgpinsoverride() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldExchgpinsoverrideMask) != 0
}

// SetExchgpinsoverride Enable software control USB D+ D- exchange
func (r *RegisterConf0Type) SetExchgpinsoverride(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldExchgpinsoverrideMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldExchgpinsoverrideMask)
	}
}

const (
	RegisterConf0FieldExchgpinsShift = 2
	RegisterConf0FieldExchgpinsMask  = 0x4
)

// GetExchgpins USB D+ D- exchange
func (r *RegisterConf0Type) GetExchgpins() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldExchgpinsMask) != 0
}

// SetExchgpins USB D+ D- exchange
func (r *RegisterConf0Type) SetExchgpins(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldExchgpinsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldExchgpinsMask)
	}
}

const (
	RegisterConf0FieldVrefhShift = 3
	RegisterConf0FieldVrefhMask  = 0x18
)

// GetVrefh Control single-end input high threshold,1.76V to 2V, step 80mV
func (r *RegisterConf0Type) GetVrefh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldVrefhMask) >> RegisterConf0FieldVrefhShift)
}

// SetVrefh Control single-end input high threshold,1.76V to 2V, step 80mV
func (r *RegisterConf0Type) SetVrefh(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldVrefhMask)|(uint32(value)<<RegisterConf0FieldVrefhShift))
}

const (
	RegisterConf0FieldVreflShift = 5
	RegisterConf0FieldVreflMask  = 0x60
)

// GetVrefl Control single-end input low threshold,0.8V to 1.04V, step 80mV
func (r *RegisterConf0Type) GetVrefl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldVreflMask) >> RegisterConf0FieldVreflShift)
}

// SetVrefl Control single-end input low threshold,0.8V to 1.04V, step 80mV
func (r *RegisterConf0Type) SetVrefl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldVreflMask)|(uint32(value)<<RegisterConf0FieldVreflShift))
}

const (
	RegisterConf0FieldVrefoverrideShift = 7
	RegisterConf0FieldVrefoverrideMask  = 0x80
)

// GetVrefoverride Enable software control input threshold
func (r *RegisterConf0Type) GetVrefoverride() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldVrefoverrideMask) != 0
}

// SetVrefoverride Enable software control input threshold
func (r *RegisterConf0Type) SetVrefoverride(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldVrefoverrideMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldVrefoverrideMask)
	}
}

const (
	RegisterConf0FieldPadpulloverrideShift = 8
	RegisterConf0FieldPadpulloverrideMask  = 0x100
)

// GetPadpulloverride Enable software control USB D+ D- pullup pulldown
func (r *RegisterConf0Type) GetPadpulloverride() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldPadpulloverrideMask) != 0
}

// SetPadpulloverride Enable software control USB D+ D- pullup pulldown
func (r *RegisterConf0Type) SetPadpulloverride(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldPadpulloverrideMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldPadpulloverrideMask)
	}
}

const (
	RegisterConf0FieldDppullupShift = 9
	RegisterConf0FieldDppullupMask  = 0x200
)

// GetDppullup Control USB D+ pull up.
func (r *RegisterConf0Type) GetDppullup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldDppullupMask) != 0
}

// SetDppullup Control USB D+ pull up.
func (r *RegisterConf0Type) SetDppullup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldDppullupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldDppullupMask)
	}
}

const (
	RegisterConf0FieldDppulldownShift = 10
	RegisterConf0FieldDppulldownMask  = 0x400
)

// GetDppulldown Control USB D+ pull down.
func (r *RegisterConf0Type) GetDppulldown() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldDppulldownMask) != 0
}

// SetDppulldown Control USB D+ pull down.
func (r *RegisterConf0Type) SetDppulldown(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldDppulldownMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldDppulldownMask)
	}
}

const (
	RegisterConf0FieldDmpullupShift = 11
	RegisterConf0FieldDmpullupMask  = 0x800
)

// GetDmpullup Control USB D- pull up.
func (r *RegisterConf0Type) GetDmpullup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldDmpullupMask) != 0
}

// SetDmpullup Control USB D- pull up.
func (r *RegisterConf0Type) SetDmpullup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldDmpullupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldDmpullupMask)
	}
}

const (
	RegisterConf0FieldDmpulldownShift = 12
	RegisterConf0FieldDmpulldownMask  = 0x1000
)

// GetDmpulldown Control USB D- pull down.
func (r *RegisterConf0Type) GetDmpulldown() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldDmpulldownMask) != 0
}

// SetDmpulldown Control USB D- pull down.
func (r *RegisterConf0Type) SetDmpulldown(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldDmpulldownMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldDmpulldownMask)
	}
}

const (
	RegisterConf0FieldPullupvalueShift = 13
	RegisterConf0FieldPullupvalueMask  = 0x2000
)

// GetPullupvalue Control pull up value.
func (r *RegisterConf0Type) GetPullupvalue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldPullupvalueMask) != 0
}

// SetPullupvalue Control pull up value.
func (r *RegisterConf0Type) SetPullupvalue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldPullupvalueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldPullupvalueMask)
	}
}

const (
	RegisterConf0FieldUsbpadenableShift = 14
	RegisterConf0FieldUsbpadenableMask  = 0x4000
)

// GetUsbpadenable Enable USB pad function.
func (r *RegisterConf0Type) GetUsbpadenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldUsbpadenableMask) != 0
}

// SetUsbpadenable Enable USB pad function.
func (r *RegisterConf0Type) SetUsbpadenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldUsbpadenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldUsbpadenableMask)
	}
}

const (
	RegisterConf0FieldPhytxedgeselShift = 15
	RegisterConf0FieldPhytxedgeselMask  = 0x8000
)

// GetPhytxedgesel 0: TX output at clock negedge. 1: Tx output at clock posedge.
func (r *RegisterConf0Type) GetPhytxedgesel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldPhytxedgeselMask) != 0
}

// SetPhytxedgesel 0: TX output at clock negedge. 1: Tx output at clock posedge.
func (r *RegisterConf0Type) SetPhytxedgesel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldPhytxedgeselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldPhytxedgeselMask)
	}
}

const (
	RegisterConf0FieldUsbjtagbridgeenShift = 16
	RegisterConf0FieldUsbjtagbridgeenMask  = 0x10000
)

// GetUsbjtagbridgeen Set this bit usb_jtag, the connection between usb_jtag and internal JTAG is disconnected, and MTMS, MTDI, MTCK are output through GPIO Matrix, MTDO is input through GPIO Matrix.
func (r *RegisterConf0Type) GetUsbjtagbridgeen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldUsbjtagbridgeenMask) != 0
}

// SetUsbjtagbridgeen Set this bit usb_jtag, the connection between usb_jtag and internal JTAG is disconnected, and MTMS, MTDI, MTCK are output through GPIO Matrix, MTDO is input through GPIO Matrix.
func (r *RegisterConf0Type) SetUsbjtagbridgeen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldUsbjtagbridgeenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldUsbjtagbridgeenMask)
	}
}

// RegisterTestType USB Internal PHY test register
type RegisterTestType uint32

func (r *RegisterTestType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTestType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTestType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTestType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTestType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTestFieldEnableShift = 0
	RegisterTestFieldEnableMask  = 0x1
)

// GetEnable Enable test of the USB pad
func (r *RegisterTestType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTestFieldEnableMask) != 0
}

// SetEnable Enable test of the USB pad
func (r *RegisterTestType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTestFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTestFieldEnableMask)
	}
}

const (
	RegisterTestFieldUsboeShift = 1
	RegisterTestFieldUsboeMask  = 0x2
)

// GetUsboe USB pad oen in test
func (r *RegisterTestType) GetUsboe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTestFieldUsboeMask) != 0
}

// SetUsboe USB pad oen in test
func (r *RegisterTestType) SetUsboe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTestFieldUsboeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTestFieldUsboeMask)
	}
}

const (
	RegisterTestFieldTxdpShift = 2
	RegisterTestFieldTxdpMask  = 0x4
)

// GetTxdp USB D+ tx value in test
func (r *RegisterTestType) GetTxdp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTestFieldTxdpMask) != 0
}

// SetTxdp USB D+ tx value in test
func (r *RegisterTestType) SetTxdp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTestFieldTxdpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTestFieldTxdpMask)
	}
}

const (
	RegisterTestFieldTxdmShift = 3
	RegisterTestFieldTxdmMask  = 0x8
)

// GetTxdm USB D- tx value in test
func (r *RegisterTestType) GetTxdm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTestFieldTxdmMask) != 0
}

// SetTxdm USB D- tx value in test
func (r *RegisterTestType) SetTxdm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTestFieldTxdmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTestFieldTxdmMask)
	}
}

const (
	RegisterTestFieldRxrcvShift = 4
	RegisterTestFieldRxrcvMask  = 0x10
)

// GetRxrcv USB differential rx value in test
func (r *RegisterTestType) GetRxrcv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTestFieldRxrcvMask) != 0
}

const (
	RegisterTestFieldRxdpShift = 5
	RegisterTestFieldRxdpMask  = 0x20
)

// GetRxdp USB D+ rx value in test
func (r *RegisterTestType) GetRxdp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTestFieldRxdpMask) != 0
}

const (
	RegisterTestFieldRxdmShift = 6
	RegisterTestFieldRxdmMask  = 0x40
)

// GetRxdm USB D- rx value in test
func (r *RegisterTestType) GetRxdm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTestFieldRxdmMask) != 0
}

// RegisterJfifostType USB-JTAG FIFO status
type RegisterJfifostType uint32

func (r *RegisterJfifostType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterJfifostType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterJfifostType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterJfifostType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterJfifostType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterJfifostFieldInfifocntShift = 0
	RegisterJfifostFieldInfifocntMask  = 0x3
)

// GetInfifocnt JTAT in fifo counter.
func (r *RegisterJfifostType) GetInfifocnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterJfifostFieldInfifocntMask) >> RegisterJfifostFieldInfifocntShift)
}

const (
	RegisterJfifostFieldInfifoemptyShift = 2
	RegisterJfifostFieldInfifoemptyMask  = 0x4
)

// GetInfifoempty 1: JTAG in fifo is empty.
func (r *RegisterJfifostType) GetInfifoempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterJfifostFieldInfifoemptyMask) != 0
}

const (
	RegisterJfifostFieldInfifofullShift = 3
	RegisterJfifostFieldInfifofullMask  = 0x8
)

// GetInfifofull 1: JTAG in fifo is full.
func (r *RegisterJfifostType) GetInfifofull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterJfifostFieldInfifofullMask) != 0
}

const (
	RegisterJfifostFieldOutfifocntShift = 4
	RegisterJfifostFieldOutfifocntMask  = 0x30
)

// GetOutfifocnt JTAT out fifo counter.
func (r *RegisterJfifostType) GetOutfifocnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterJfifostFieldOutfifocntMask) >> RegisterJfifostFieldOutfifocntShift)
}

const (
	RegisterJfifostFieldOutfifoemptyShift = 6
	RegisterJfifostFieldOutfifoemptyMask  = 0x40
)

// GetOutfifoempty 1: JTAG out fifo is empty.
func (r *RegisterJfifostType) GetOutfifoempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterJfifostFieldOutfifoemptyMask) != 0
}

const (
	RegisterJfifostFieldOutfifofullShift = 7
	RegisterJfifostFieldOutfifofullMask  = 0x80
)

// GetOutfifofull 1: JTAG out fifo is full.
func (r *RegisterJfifostType) GetOutfifofull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterJfifostFieldOutfifofullMask) != 0
}

const (
	RegisterJfifostFieldInfiforesetShift = 8
	RegisterJfifostFieldInfiforesetMask  = 0x100
)

// GetInfiforeset Write 1 to reset JTAG in fifo.
func (r *RegisterJfifostType) GetInfiforeset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterJfifostFieldInfiforesetMask) != 0
}

// SetInfiforeset Write 1 to reset JTAG in fifo.
func (r *RegisterJfifostType) SetInfiforeset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterJfifostFieldInfiforesetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterJfifostFieldInfiforesetMask)
	}
}

const (
	RegisterJfifostFieldOutfiforesetShift = 9
	RegisterJfifostFieldOutfiforesetMask  = 0x200
)

// GetOutfiforeset Write 1 to reset JTAG out fifo.
func (r *RegisterJfifostType) GetOutfiforeset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterJfifostFieldOutfiforesetMask) != 0
}

// SetOutfiforeset Write 1 to reset JTAG out fifo.
func (r *RegisterJfifostType) SetOutfiforeset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterJfifostFieldOutfiforesetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterJfifostFieldOutfiforesetMask)
	}
}

// RegisterFramnumType SOF frame number
type RegisterFramnumType uint32

func (r *RegisterFramnumType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFramnumType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFramnumType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFramnumType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFramnumType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFramnumFieldSofframeindexShift = 0
	RegisterFramnumFieldSofframeindexMask  = 0x7ff
)

// GetSofframeindex Frame index of received SOF frame.
func (r *RegisterFramnumType) GetSofframeindex() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterFramnumFieldSofframeindexMask) >> RegisterFramnumFieldSofframeindexShift)
}

// RegisterInep0stType IN Endpoint 0 status
type RegisterInep0stType uint32

func (r *RegisterInep0stType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInep0stType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInep0stType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInep0stType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInep0stType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInep0stFieldInep0stateShift = 0
	RegisterInep0stFieldInep0stateMask  = 0x3
)

// GetInep0state State of IN Endpoint 0.
func (r *RegisterInep0stType) GetInep0state() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInep0stFieldInep0stateMask) >> RegisterInep0stFieldInep0stateShift)
}

const (
	RegisterInep0stFieldInep0wraddrShift = 2
	RegisterInep0stFieldInep0wraddrMask  = 0x1fc
)

// GetInep0wraddr Write data address of IN endpoint 0.
func (r *RegisterInep0stType) GetInep0wraddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInep0stFieldInep0wraddrMask) >> RegisterInep0stFieldInep0wraddrShift)
}

const (
	RegisterInep0stFieldInep0rdaddrShift = 9
	RegisterInep0stFieldInep0rdaddrMask  = 0xfe00
)

// GetInep0rdaddr Read data address of IN endpoint 0.
func (r *RegisterInep0stType) GetInep0rdaddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInep0stFieldInep0rdaddrMask) >> RegisterInep0stFieldInep0rdaddrShift)
}

// RegisterInep1stType IN Endpoint 1 status
type RegisterInep1stType uint32

func (r *RegisterInep1stType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInep1stType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInep1stType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInep1stType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInep1stType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInep1stFieldInep1stateShift = 0
	RegisterInep1stFieldInep1stateMask  = 0x3
)

// GetInep1state State of IN Endpoint 1.
func (r *RegisterInep1stType) GetInep1state() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInep1stFieldInep1stateMask) >> RegisterInep1stFieldInep1stateShift)
}

const (
	RegisterInep1stFieldInep1wraddrShift = 2
	RegisterInep1stFieldInep1wraddrMask  = 0x1fc
)

// GetInep1wraddr Write data address of IN endpoint 1.
func (r *RegisterInep1stType) GetInep1wraddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInep1stFieldInep1wraddrMask) >> RegisterInep1stFieldInep1wraddrShift)
}

const (
	RegisterInep1stFieldInep1rdaddrShift = 9
	RegisterInep1stFieldInep1rdaddrMask  = 0xfe00
)

// GetInep1rdaddr Read data address of IN endpoint 1.
func (r *RegisterInep1stType) GetInep1rdaddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInep1stFieldInep1rdaddrMask) >> RegisterInep1stFieldInep1rdaddrShift)
}

// RegisterInep2stType IN Endpoint 2 status
type RegisterInep2stType uint32

func (r *RegisterInep2stType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInep2stType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInep2stType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInep2stType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInep2stType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInep2stFieldInep2stateShift = 0
	RegisterInep2stFieldInep2stateMask  = 0x3
)

// GetInep2state State of IN Endpoint 2.
func (r *RegisterInep2stType) GetInep2state() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInep2stFieldInep2stateMask) >> RegisterInep2stFieldInep2stateShift)
}

const (
	RegisterInep2stFieldInep2wraddrShift = 2
	RegisterInep2stFieldInep2wraddrMask  = 0x1fc
)

// GetInep2wraddr Write data address of IN endpoint 2.
func (r *RegisterInep2stType) GetInep2wraddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInep2stFieldInep2wraddrMask) >> RegisterInep2stFieldInep2wraddrShift)
}

const (
	RegisterInep2stFieldInep2rdaddrShift = 9
	RegisterInep2stFieldInep2rdaddrMask  = 0xfe00
)

// GetInep2rdaddr Read data address of IN endpoint 2.
func (r *RegisterInep2stType) GetInep2rdaddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInep2stFieldInep2rdaddrMask) >> RegisterInep2stFieldInep2rdaddrShift)
}

// RegisterInep3stType IN Endpoint 3 status
type RegisterInep3stType uint32

func (r *RegisterInep3stType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInep3stType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInep3stType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInep3stType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInep3stType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInep3stFieldInep3stateShift = 0
	RegisterInep3stFieldInep3stateMask  = 0x3
)

// GetInep3state State of IN Endpoint 3.
func (r *RegisterInep3stType) GetInep3state() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInep3stFieldInep3stateMask) >> RegisterInep3stFieldInep3stateShift)
}

const (
	RegisterInep3stFieldInep3wraddrShift = 2
	RegisterInep3stFieldInep3wraddrMask  = 0x1fc
)

// GetInep3wraddr Write data address of IN endpoint 3.
func (r *RegisterInep3stType) GetInep3wraddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInep3stFieldInep3wraddrMask) >> RegisterInep3stFieldInep3wraddrShift)
}

const (
	RegisterInep3stFieldInep3rdaddrShift = 9
	RegisterInep3stFieldInep3rdaddrMask  = 0xfe00
)

// GetInep3rdaddr Read data address of IN endpoint 3.
func (r *RegisterInep3stType) GetInep3rdaddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInep3stFieldInep3rdaddrMask) >> RegisterInep3stFieldInep3rdaddrShift)
}

// RegisterOutep0stType OUT Endpoint 0 status
type RegisterOutep0stType uint32

func (r *RegisterOutep0stType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutep0stType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutep0stType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutep0stType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutep0stType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutep0stFieldOutep0stateShift = 0
	RegisterOutep0stFieldOutep0stateMask  = 0x3
)

// GetOutep0state State of OUT Endpoint 0.
func (r *RegisterOutep0stType) GetOutep0state() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutep0stFieldOutep0stateMask) >> RegisterOutep0stFieldOutep0stateShift)
}

const (
	RegisterOutep0stFieldOutep0wraddrShift = 2
	RegisterOutep0stFieldOutep0wraddrMask  = 0x1fc
)

// GetOutep0wraddr Write data address of OUT endpoint 0. When USB_DEVICE_SERIAL_OUT_RECV_PKT_INT is detected, there are USB_DEVICE_OUT_EP0_WR_ADDR-2 bytes data in OUT EP0.
func (r *RegisterOutep0stType) GetOutep0wraddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutep0stFieldOutep0wraddrMask) >> RegisterOutep0stFieldOutep0wraddrShift)
}

const (
	RegisterOutep0stFieldOutep0rdaddrShift = 9
	RegisterOutep0stFieldOutep0rdaddrMask  = 0xfe00
)

// GetOutep0rdaddr Read data address of OUT endpoint 0.
func (r *RegisterOutep0stType) GetOutep0rdaddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutep0stFieldOutep0rdaddrMask) >> RegisterOutep0stFieldOutep0rdaddrShift)
}

// RegisterOutep1stType OUT Endpoint 1 status
type RegisterOutep1stType uint32

func (r *RegisterOutep1stType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutep1stType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutep1stType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutep1stType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutep1stType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutep1stFieldOutep1stateShift = 0
	RegisterOutep1stFieldOutep1stateMask  = 0x3
)

// GetOutep1state State of OUT Endpoint 1.
func (r *RegisterOutep1stType) GetOutep1state() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutep1stFieldOutep1stateMask) >> RegisterOutep1stFieldOutep1stateShift)
}

const (
	RegisterOutep1stFieldOutep1wraddrShift = 2
	RegisterOutep1stFieldOutep1wraddrMask  = 0x1fc
)

// GetOutep1wraddr Write data address of OUT endpoint 1. When USB_DEVICE_SERIAL_OUT_RECV_PKT_INT is detected, there are USB_DEVICE_OUT_EP1_WR_ADDR-2 bytes data in OUT EP1.
func (r *RegisterOutep1stType) GetOutep1wraddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutep1stFieldOutep1wraddrMask) >> RegisterOutep1stFieldOutep1wraddrShift)
}

const (
	RegisterOutep1stFieldOutep1rdaddrShift = 9
	RegisterOutep1stFieldOutep1rdaddrMask  = 0xfe00
)

// GetOutep1rdaddr Read data address of OUT endpoint 1.
func (r *RegisterOutep1stType) GetOutep1rdaddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutep1stFieldOutep1rdaddrMask) >> RegisterOutep1stFieldOutep1rdaddrShift)
}

const (
	RegisterOutep1stFieldOutep1recdatacntShift = 16
	RegisterOutep1stFieldOutep1recdatacntMask  = 0x7f0000
)

// GetOutep1recdatacnt Data count in OUT endpoint 1 when one packet is received.
func (r *RegisterOutep1stType) GetOutep1recdatacnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutep1stFieldOutep1recdatacntMask) >> RegisterOutep1stFieldOutep1recdatacntShift)
}

// RegisterOutep2stType OUT Endpoint 2 status
type RegisterOutep2stType uint32

func (r *RegisterOutep2stType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutep2stType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutep2stType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutep2stType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutep2stType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutep2stFieldOutep2stateShift = 0
	RegisterOutep2stFieldOutep2stateMask  = 0x3
)

// GetOutep2state State of OUT Endpoint 2.
func (r *RegisterOutep2stType) GetOutep2state() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutep2stFieldOutep2stateMask) >> RegisterOutep2stFieldOutep2stateShift)
}

const (
	RegisterOutep2stFieldOutep2wraddrShift = 2
	RegisterOutep2stFieldOutep2wraddrMask  = 0x1fc
)

// GetOutep2wraddr Write data address of OUT endpoint 2. When USB_DEVICE_SERIAL_OUT_RECV_PKT_INT is detected, there are USB_DEVICE_OUT_EP2_WR_ADDR-2 bytes data in OUT EP2.
func (r *RegisterOutep2stType) GetOutep2wraddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutep2stFieldOutep2wraddrMask) >> RegisterOutep2stFieldOutep2wraddrShift)
}

const (
	RegisterOutep2stFieldOutep2rdaddrShift = 9
	RegisterOutep2stFieldOutep2rdaddrMask  = 0xfe00
)

// GetOutep2rdaddr Read data address of OUT endpoint 2.
func (r *RegisterOutep2stType) GetOutep2rdaddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutep2stFieldOutep2rdaddrMask) >> RegisterOutep2stFieldOutep2rdaddrShift)
}

// RegisterMiscconfType MISC register
type RegisterMiscconfType uint32

func (r *RegisterMiscconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMiscconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMiscconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMiscconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMiscconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMiscconfFieldClkenShift = 0
	RegisterMiscconfFieldClkenMask  = 0x1
)

// GetClken 1'h1: Force clock on for register. 1'h0: Support clock only when application writes registers.
func (r *RegisterMiscconfType) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMiscconfFieldClkenMask) != 0
}

// SetClken 1'h1: Force clock on for register. 1'h0: Support clock only when application writes registers.
func (r *RegisterMiscconfType) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMiscconfFieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMiscconfFieldClkenMask)
	}
}

// RegisterMemconfType Power control
type RegisterMemconfType uint32

func (r *RegisterMemconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMemconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMemconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMemconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMemconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMemconfFieldUsbmempdShift = 0
	RegisterMemconfFieldUsbmempdMask  = 0x1
)

// GetUsbmempd 1: power down usb memory.
func (r *RegisterMemconfType) GetUsbmempd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMemconfFieldUsbmempdMask) != 0
}

// SetUsbmempd 1: power down usb memory.
func (r *RegisterMemconfType) SetUsbmempd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMemconfFieldUsbmempdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMemconfFieldUsbmempdMask)
	}
}

const (
	RegisterMemconfFieldUsbmemclkenShift = 1
	RegisterMemconfFieldUsbmemclkenMask  = 0x2
)

// GetUsbmemclken 1: Force clock on for usb memory.
func (r *RegisterMemconfType) GetUsbmemclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMemconfFieldUsbmemclkenMask) != 0
}

// SetUsbmemclken 1: Force clock on for usb memory.
func (r *RegisterMemconfType) SetUsbmemclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMemconfFieldUsbmemclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMemconfFieldUsbmemclkenMask)
	}
}

// RegisterDateType Version control register
type RegisterDateType uint32

func (r *RegisterDateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDateFieldDateShift = 0
	RegisterDateFieldDateMask  = 0xffffffff
)

// GetDate register version.
func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}

// SetDate register version.
func (r *RegisterDateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldDateMask)|(uint32(value)<<RegisterDateFieldDateShift))
}
