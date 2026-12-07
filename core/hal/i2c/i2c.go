// Package i2c defines the I2C host (controller) contract shared by platform
// I2C peripherals.
package i2c

// I2C is a bus controller in host (master) mode.
//
// Addresses are 7-bit (0x00..0x7F), as printed in device datasheets: a
// device at 0x6A is passed as 0x6A, without the R/W bit. Implementations
// return an error for addresses above 0x7F.
type I2C interface {
	// Tx performs one bus transaction with the device at addr:
	//
	//	START, addr+W, w..., repeated START, addr+R, r..., STOP
	//
	// The write phase is skipped when w is empty and the read phase when r
	// is empty. Read bytes are ACKed except the last, which is NACKed. When
	// both are empty Tx performs an address-only write (START, addr+W,
	// STOP), which drivers use to probe for a device or to generate bus
	// conditions such as the wake pulse of Microchip CryptoAuthentication
	// devices. A NACK of the address or of a written byte is reported as an
	// error.
	Tx(addr uint16, w, r []byte) error

	// SetFrequency changes the SCL frequency. Implementations serialize it
	// against their own transfers.
	SetFrequency(hz uint32) error

	// Frequency returns the current SCL frequency in Hz.
	Frequency() uint32
}

// MaxAddress is the highest 7-bit device address.
const MaxAddress = 0x7F
