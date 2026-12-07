package can

import "testing"

func TestDLCRoundTrip(t *testing.T) {
	for _, n := range []int{0, 1, 7, 8, 12, 16, 20, 24, 32, 48, 64} {
		if got := DLCToLen(LenToDLC(n)); got != n {
			t.Errorf("DLCToLen(LenToDLC(%d)) = %d", n, got)
		}
	}
	for n, want := range map[int]int{9: 12, 13: 16, 17: 20, 21: 24, 25: 32, 33: 48, 49: 64} {
		if got := DLCToLen(LenToDLC(n)); got != want {
			t.Errorf("rounding %d: got %d, want %d", n, got, want)
		}
	}
	if ClassicDLCToLen(12) != 8 {
		t.Error("classic DLC 12 must mean 8 bytes")
	}
}

func TestSetPayload(t *testing.T) {
	var f Frame
	if f.SetPayload(make([]byte, 9)) {
		t.Fatal("classic frame accepted 9 bytes")
	}
	f.FD = true
	f.Data[10] = 0xAA
	if !f.SetPayload([]byte{1, 2, 3, 4, 5, 6, 7, 8, 9}) || f.Len != 12 || f.Data[10] != 0 {
		t.Fatalf("FD SetPayload: len=%d data[10]=%#x", f.Len, f.Data[10])
	}
	if len(f.Payload()) != 12 {
		t.Fatal("Payload length")
	}
}
