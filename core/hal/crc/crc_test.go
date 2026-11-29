package crc

import (
	"hash/crc32"
	"testing"
)

var check = []byte("123456789")

func TestCheckValues(t *testing.T) {
	cases := []struct {
		name string
		p    Params
		want uint32
	}{
		{"CRC32IEEE", CRC32IEEE, 0xCBF43926},
		{"CRC32C", CRC32C, 0xE3069283},
		{"CRC32MPEG2", CRC32MPEG2, 0x0376E6E7},
		{"CRC16CryptoAuth", CRC16CryptoAuth, 0xBCDD},
	}
	for _, c := range cases {
		if got := NewSoftware(c.p).Checksum(check); got != c.want {
			t.Errorf("%s = %#08x, want %#08x", c.name, got, c.want)
		}
	}
}

func TestCryptoAuthWakeToken(t *testing.T) {
	// The CryptoAuth wake token 04 11 33 43 carries CRC 0x4333 (LE 33 43).
	if got := NewSoftware(CRC16CryptoAuth).Checksum([]byte{0x04, 0x11}); got != 0x4333 {
		t.Fatalf("wake token CRC = %#04x", got)
	}
}

func TestMatchesStdlib(t *testing.T) {
	data := make([]byte, 1000)
	for i := range data {
		data[i] = byte(i*31 + 7)
	}
	for n := 0; n <= len(data); n += 37 {
		if got, want := NewSoftware(CRC32IEEE).Checksum(data[:n]), crc32.ChecksumIEEE(data[:n]); got != want {
			t.Fatalf("IEEE len %d = %#08x, want %#08x", n, got, want)
		}
		if got, want := NewSoftware(CRC32C).Checksum(data[:n]), crc32.Checksum(data[:n], crc32.MakeTable(crc32.Castagnoli)); got != want {
			t.Fatalf("Castagnoli len %d = %#08x, want %#08x", n, got, want)
		}
	}
}
