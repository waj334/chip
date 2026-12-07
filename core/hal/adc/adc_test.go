package adc

import "testing"

func TestNormalize(t *testing.T) {
	cases := []struct {
		code uint32
		bits uint8
		want uint16
	}{
		{0xFFF, 12, 0xFFF0},
		{0x800, 12, 0x8000},
		{0xFF, 8, 0xFF00},
		{0xFFFF, 16, 0xFFFF},
		{0x3FFFF, 18, 0xFFFF},
		{0, 10, 0},
	}
	for _, c := range cases {
		if got := Normalize(c.code, c.bits); got != c.want {
			t.Errorf("Normalize(%#x, %d) = %#x, want %#x", c.code, c.bits, got, c.want)
		}
	}
}
