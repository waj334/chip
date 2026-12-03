package ringbuffer

import (
	"bytes"
	"sync"
	"testing"
)

func TestRingBufferBasicAndWraparound(t *testing.T) {
	rb := New(6) // rounds up to 8
	if rb.Cap() != 8 {
		t.Fatalf("Cap() = %d, want 8", rb.Cap())
	}

	if n := rb.WriteString("hello"); n != 5 {
		t.Fatalf("WriteString = %d, want 5", n)
	}
	if rb.Len() != 5 || rb.Free() != 3 {
		t.Fatalf("Len/Free = %d/%d, want 5/3", rb.Len(), rb.Free())
	}

	out := make([]byte, 3)
	if n := rb.Read(out); n != 3 || string(out) != "hel" {
		t.Fatalf("Read = (%d, %q), want (3, \"hel\")", n, out)
	}

	// Write across wrap-around boundary (6 more bytes fit in 6 free slots).
	if n := rb.Write([]byte("world!")); n != 6 {
		t.Fatalf("Write = %d, want 6", n)
	}
	if rb.WriteByte('X') {
		t.Fatalf("expected full buffer to reject WriteByte")
	}

	rest := make([]byte, 16)
	n := rb.Read(rest)
	if string(rest[:n]) != "loworld!" {
		t.Fatalf("Read wrap = %q, want \"loworld!\"", rest[:n])
	}
	if _, ok := rb.ReadByte(); ok {
		t.Fatalf("expected empty buffer")
	}
}

func TestRingBufferUint32Wraparound(t *testing.T) {
	rb := New(8)
	// Position head and tail just below uint32 wraparound.
	rb.head = ^uint32(0) - 2
	rb.tail = ^uint32(0) - 2

	if n := rb.Write([]byte("abcdef")); n != 6 {
		t.Fatalf("Write across uint32 overflow = %d, want 6", n)
	}
	if rb.Len() != 6 {
		t.Fatalf("Len() across uint32 overflow = %d, want 6", rb.Len())
	}

	got := make([]byte, 6)
	if n := rb.Read(got); n != 6 || string(got) != "abcdef" {
		t.Fatalf("Read across uint32 overflow = (%d, %q), want (6, \"abcdef\")", n, got)
	}
}

func TestRingBufferSPSCConcurrent(t *testing.T) {
	const totalBytes = 64 * 1024
	want := make([]byte, totalBytes)
	for i := range want {
		want[i] = byte(i*31 + 7)
	}

	rb := New(64)
	got := make([]byte, 0, totalBytes)

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		written := 0
		for written < len(want) {
			if written%17 == 0 {
				if rb.WriteByte(want[written]) {
					written++
				}
			} else {
				end := written + 13
				if end > len(want) {
					end = len(want)
				}
				written += rb.Write(want[written:end])
			}
		}
	}()

	go func() {
		defer wg.Done()
		tmp := make([]byte, 11)
		for len(got) < totalBytes {
			if len(got)%19 == 0 {
				if b, ok := rb.ReadByte(); ok {
					got = append(got, b)
				}
			} else {
				n := rb.Read(tmp)
				got = append(got, tmp[:n]...)
			}
		}
	}()

	wg.Wait()
	if !bytes.Equal(got, want) {
		t.Fatalf("concurrent SPSC mismatch (len %d vs %d)", len(got), len(want))
	}
}

func TestRingBufferFromBytesNoAlloc(t *testing.T) {
	var backing [300]byte
	rb := FromBytes(backing[:])
	if rb.Cap() != 256 {
		t.Fatalf("FromBytes([300]byte).Cap() = %d, want 256", rb.Cap())
	}
	allocs := testing.AllocsPerRun(100, func() {
		r := FromBytes(backing[:256])
		r.WriteString("hello")
		var out [5]byte
		r.Read(out[:])
	})
	if allocs != 0 {
		t.Fatalf("expected 0 allocations with FromBytes, got %v", allocs)
	}
}
