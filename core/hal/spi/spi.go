// Package spi defines the SPI host (controller) contract shared by platform
// SPI peripherals.
//
// Chip select is not part of the contract. Device drivers own their CS line
// as a pin.Pin type parameter and assert it around each transaction, which
// lets several devices share one bus and works with every controller.
package spi

import "io"

// Mode selects the clock polarity (CPOL) and phase (CPHA).
type Mode uint8

const (
	Mode0 Mode = 0 // CPOL=0, CPHA=0: idle low, sample on the rising edge
	Mode1 Mode = 1 // CPOL=0, CPHA=1: idle low, sample on the falling edge
	Mode2 Mode = 2 // CPOL=1, CPHA=0: idle high, sample on the falling edge
	Mode3 Mode = 3 // CPOL=1, CPHA=1: idle high, sample on the rising edge
)

// CPOL reports the clock polarity: true when SCK idles high.
func (m Mode) CPOL() bool { return m&2 != 0 }

// CPHA reports the clock phase: true when data is sampled on the trailing edge.
func (m Mode) CPHA() bool { return m&1 != 0 }

// SPI is an SPI bus in host mode with 8-bit frames.
type SPI interface {
	// Transfer clocks max(len(tx), len(rx)) bytes full duplex. Bytes past the
	// end of tx are sent as 0x00, and bytes received past the end of rx are
	// discarded. Either slice may be nil.
	Transfer(tx, rx []byte) error

	// Write sends p and discards what is received.
	io.Writer

	// Read clocks out 0x00 bytes and stores what is received in p.
	io.Reader

	// SetMode changes the clock polarity and phase for later transfers.
	SetMode(mode Mode) error

	// SetFrequency sets the SCK frequency to the highest rate the controller
	// supports that does not exceed hz, and returns that rate.
	SetFrequency(hz uint32) (actual uint32, err error)
}
