package usb

import "unsafe"

// EndpointType identifies the transfer type of a USB device endpoint.
type EndpointType uint8

const (
	EndpointDisabled EndpointType = iota
	EndpointControl
	EndpointIsochronous
	EndpointBulk
	EndpointInterrupt
)

// Speed is the bus speed a device controller attached at.
type Speed uint8

const (
	// FullSpeed is 12 Mbit/s: 64-byte bulk packets, 1 ms frames.
	FullSpeed Speed = iota
	// HighSpeed is 480 Mbit/s: 512-byte bulk packets, 125 us microframes.
	HighSpeed
)

// SetupPacket represents an 8-byte USB 2.0 control SETUP packet.
type SetupPacket struct {
	RequestType uint8
	Request     uint8
	Value       uint16
	Index       uint16
	Length      uint16
}

// ParseSetupPacket decodes a raw 8-byte little-endian USB SETUP packet.
func ParseSetupPacket(raw [8]byte) SetupPacket {
	return SetupPacket{
		RequestType: raw[0],
		Request:     raw[1],
		Value:       uint16(raw[2]) | uint16(raw[3])<<8,
		Index:       uint16(raw[4]) | uint16(raw[5])<<8,
		Length:      uint16(raw[6]) | uint16(raw[7])<<8,
	}
}

// DeviceCallbacks receives interrupt-level USB device events from a DeviceController.
// Passing Context explicitly allows callers to register stateless function pointers
// without heap-allocating bound method closures.
type DeviceCallbacks struct {
	Context            unsafe.Pointer
	OnBusReset         func(ctx unsafe.Pointer)
	OnSOF              func(ctx unsafe.Pointer)
	OnSetup            func(ctx unsafe.Pointer, setup SetupPacket)
	OnTransferComplete func(ctx unsafe.Pointer, ep uint8, dirIn bool, data []byte)
}

// DeviceController abstracts a Full-Speed or High-Speed USB device peripheral.
type DeviceController interface {
	// SetCallbacks registers the USB protocol stack's event handlers.
	SetCallbacks(cb DeviceCallbacks)

	// Start initializes clocks/pins, enables the USB peripheral, and attaches to the bus.
	Start() error

	// Stop detaches from the USB bus and disables the USB peripheral.
	Stop()

	// SetAddress applies a newly assigned 7-bit USB device address.
	SetAddress(addr uint8)

	// ConfigureEndpoint configures endpoint ep (0..N) for IN and/or OUT transfers.
	ConfigureEndpoint(ep uint8, epType EndpointType, inEnabled, outEnabled bool, maxPacketSize uint16)

	// EnableSOF enables or disables Start-of-Frame (1 ms / 125 us) callbacks.
	EnableSOF(enabled bool)

	// ArmOut prepares endpoint ep's OUT buffer to receive the next packet from the host.
	ArmOut(ep uint8)

	// Send queues data for transmission to the host on endpoint ep IN.
	// If zlpIfExactMultiple is true and len(data) is a non-zero multiple of the
	// endpoint max packet size, a terminating zero-length packet is also sent.
	Send(ep uint8, data []byte, zlpIfExactMultiple bool)

	// SendZLP transmits a zero-length packet on endpoint ep IN.
	SendZLP(ep uint8)

	// Stall stalls endpoint ep.
	Stall(ep uint8)

	// Speed reports the speed negotiated at the last bus reset. A
	// controller that only supports full speed always returns FullSpeed.
	Speed() Speed

	// SerialNumber writes an ASCII chip-unique serial string into dst and returns its length.
	SerialNumber(dst []byte) int
}
