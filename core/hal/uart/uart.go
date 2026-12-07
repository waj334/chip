// Package uart defines the serial port contract shared by platform UARTs and
// UART-like byte streams (for example USB CDC-ACM consoles).
package uart

import "io"

// UART is a full-duplex asynchronous serial port.
type UART interface {
	// Read waits (yielding to other goroutines) until at least one byte has
	// been received, then returns up to len(p) buffered bytes, following the
	// io.Reader contract. Use Buffered to poll without waiting.
	io.Reader

	// Write queues p for transmission, waiting while the transmit buffer is
	// full. It may return before the last byte has left the wire; use Flush
	// to wait for that.
	io.Writer
	io.StringWriter

	// Buffered returns the number of received bytes that Read can return
	// without waiting.
	Buffered() int

	// Flush waits until every byte written so far has been transmitted.
	Flush() error

	// SetBaudRate changes the line rate, draining the transmitter first.
	SetBaudRate(hz uint32) error
}
