// Package adc defines the analog-to-digital converter contract shared by
// platform ADC peripherals.
package adc

// ADC is an analog-to-digital converter with one or more input channels.
//
// Results are normalized to 16 bits, left-justified: a converter with fewer
// bits shifts its code up, so full scale reads as 0xFFFF minus the unused low
// bits (0xFFF0 for a 12-bit converter) on every platform. Platforms number
// channels as their datasheet does and may expose raw codes and calibrated
// voltages through their own methods.
type ADC interface {
	// Read converts channel and returns the 16-bit left-justified result.
	Read(channel int) (uint16, error)
}

// Normalize left-justifies an n-bit conversion code to 16 bits.
func Normalize(code uint32, bits uint8) uint16 {
	if bits >= 16 {
		return uint16(code >> (bits - 16))
	}
	return uint16(code << (16 - bits))
}
