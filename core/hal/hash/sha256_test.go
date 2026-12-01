package hash

import (
	"crypto/sha256"
	"testing"
)

func TestMatchesStdlib(t *testing.T) {
	for _, n := range []int{0, 1, 55, 56, 63, 64, 65, 200, 4097} {
		data := make([]byte, n)
		for i := range data {
			data[i] = byte(i*13 + n)
		}
		want := sha256.Sum256(data)
		if got, _ := (Software{}).Sum256(data); got != want {
			t.Fatalf("len %d mismatch", n)
		}
		// Multi-part input hashes the concatenation.
		h := n / 3
		if got, _ := (Software{}).Sum256(data[:h], data[h:]); got != want {
			t.Fatalf("len %d split mismatch", n)
		}
		// Streaming write in varied chunk sizes + non-destructive Sum().
		var s Stream
		s.Reset()
		for off := 0; off < len(data); {
			step := (off%17 + 1)
			if off+step > len(data) {
				step = len(data) - off
			}
			_, _ = s.Write(data[off : off+step])
			off += step
		}
		if got := s.Sum(); got != want {
			t.Fatalf("len %d stream mismatch", n)
		}
		if got := s.Sum(); got != want {
			t.Fatalf("len %d repeated Sum mismatch", n)
		}
	}
}
