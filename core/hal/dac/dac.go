// Package dac defines the digital-to-analog converter contract shared by
// platform DAC peripherals.
package dac

// DAC is a digital-to-analog converter with one or more output channels.
//
// Values are 16 bits, left-justified: a converter with fewer bits uses the
// high bits and ignores the rest, so 0xFFFF is full scale and 0x8000 mid
// scale on every platform. Platforms number channels as their datasheet does.
type DAC interface {
	// Write sets the output of channel to value.
	Write(channel int, value uint16) error
}

// DualDAC is a DAC that can update channels 1 and 2 together from 16-bit
// left-justified values.
type DualDAC interface {
	DAC

	// WriteDual updates channels 1 and 2 simultaneously.
	WriteDual(ch1, ch2 uint16) error
}

// Denormalize converts a 16-bit left-justified value to an n-bit code.
func Denormalize(value uint16, bits uint8) uint32 {
	if bits >= 16 {
		return uint32(value) << (bits - 16)
	}
	return uint32(value >> (16 - bits))
}
