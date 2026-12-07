package dac

import "testing"

func TestDenormalize(t *testing.T) {
	cases := []struct {
		value uint16
		bits  uint8
		want  uint32
	}{
		{0xFFFF, 12, 0xFFF},
		{0x8000, 12, 0x800},
		{0xFFFF, 8, 0xFF},
		{0x1234, 16, 0x1234},
	}
	for _, c := range cases {
		if got := Denormalize(c.value, c.bits); got != c.want {
			t.Errorf("Denormalize(%#x, %d) = %#x, want %#x", c.value, c.bits, got, c.want)
		}
	}
}
