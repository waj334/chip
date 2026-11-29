package i2c

// I2C is a bus controller in host (master) mode.
//
// Addresses are 8-bit, left aligned: the 7-bit device address occupies bits
// 7..1 and bit 0 (the R/W bit) is ignored, so a device at 7-bit address 0x60
// is passed as 0xC0. Implementations must agree on this so drivers are
// portable.
type I2C interface {
	// SetClockFrequency changes the SCL frequency at runtime. It returns false
	// if the frequency cannot be produced from the peripheral clock.
	// Implementations serialize it against their own transfers.
	SetClockFrequency(clockSpeedHz uint32) bool

	// GetClockFrequency returns the current SCL frequency in Hz.
	GetClockFrequency() uint32

	// WriteAddress performs START, address+W, the bytes of b, STOP. An empty b
	// performs an address-only transaction (START, address+W, STOP), which
	// drivers use to probe for a device or to generate bus conditions such as
	// the wake pulse of Microchip CryptoAuthentication devices. A NACK of the
	// address or of any byte is reported as an error.
	WriteAddress(addr uint16, b []byte) (n int, err error)

	// ReadAddress performs START, address+R, reads len(b) bytes (ACKing every
	// byte but the last, which is NACKed), STOP. A zero-length read returns
	// immediately without touching the bus. A NACK of the address is reported
	// as an error.
	ReadAddress(addr uint16, b []byte) (n int, err error)
}
