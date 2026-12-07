// Package can defines the Controller Area Network contract shared by platform
// CAN and CAN FD controllers (for example Bosch M_CAN on SAM E5x, FDCAN on
// STM32H7 and TWAI on ESP32-C3).
//
// Bit timing, acceptance filters and receive FIFO/queue layout are
// controller-specific and belong in each platform's Config.
package can

// MaxDataLen is the largest CAN FD payload in bytes.
const MaxDataLen = 64

// Frame is one CAN or CAN FD data or remote frame. It is a fixed-size value so
// sending and receiving never allocate.
type Frame struct {
	// ID is the 11-bit (standard) or 29-bit (extended) identifier.
	ID uint32

	// Extended selects the 29-bit identifier format.
	Extended bool

	// Remote marks a classic CAN remote transmission request. Len is the
	// requested length and Data is unused. CAN FD has no remote frames.
	Remote bool

	// FD marks a CAN FD frame.
	FD bool

	// BRS requests (on send) or reports (on receive) the CAN FD bit-rate
	// switch for the data phase. Ignored unless FD is set.
	BRS bool

	// Len is the payload length in bytes: 0..8 for classic frames, or one of
	// 0..8, 12, 16, 20, 24, 32, 48, 64 for CAN FD frames.
	Len uint8

	// Data holds the payload in Data[:Len].
	Data [MaxDataLen]byte
}

// Payload returns the valid part of Data.
func (f *Frame) Payload() []byte {
	n := int(f.Len)
	if n > MaxDataLen {
		n = MaxDataLen
	}
	return f.Data[:n]
}

// SetPayload copies p into Data and sets Len to the smallest valid frame
// length that holds it (padding with zeros for CAN FD lengths above 8). It
// returns false if p is longer than MaxDataLen, or longer than 8 bytes on a
// classic frame.
func (f *Frame) SetPayload(p []byte) bool {
	if len(p) > MaxDataLen || (!f.FD && len(p) > 8) {
		return false
	}
	n := DLCToLen(LenToDLC(len(p)))
	copy(f.Data[:], p)
	clear(f.Data[len(p):n])
	f.Len = uint8(n)
	return true
}

// CAN is a CAN or CAN FD controller.
type CAN interface {
	// Send queues f for transmission, waiting (and yielding to other
	// goroutines) while the controller's transmit queue is full.
	Send(f *Frame) error

	// Receive waits (yielding to other goroutines) until a frame has been
	// received and stores it in f.
	Receive(f *Frame) error

	// Buffered returns the number of received frames waiting to be read.
	Buffered() int
}

// LenToDLC returns the 4-bit data length code for a payload of n bytes,
// rounding up to the next valid CAN FD length. n above 64 maps to 15.
func LenToDLC(n int) uint8 {
	switch {
	case n <= 8:
		if n < 0 {
			return 0
		}
		return uint8(n)
	case n <= 12:
		return 9
	case n <= 16:
		return 10
	case n <= 20:
		return 11
	case n <= 24:
		return 12
	case n <= 32:
		return 13
	case n <= 48:
		return 14
	default:
		return 15
	}
}

// DLCToLen returns the payload length in bytes encoded by a 4-bit CAN FD data
// length code. For classic CAN frames, codes 9..15 mean 8 bytes; use
// ClassicDLCToLen for those.
func DLCToLen(dlc uint8) int {
	switch dlc & 0xF {
	case 9:
		return 12
	case 10:
		return 16
	case 11:
		return 20
	case 12:
		return 24
	case 13:
		return 32
	case 14:
		return 48
	case 15:
		return 64
	default:
		return int(dlc & 0xF)
	}
}

// ClassicDLCToLen returns the payload length in bytes encoded by a classic CAN
// data length code (codes above 8 mean 8 bytes).
func ClassicDLCToLen(dlc uint8) int {
	if dlc&0xF > 8 {
		return 8
	}
	return int(dlc & 0xF)
}
