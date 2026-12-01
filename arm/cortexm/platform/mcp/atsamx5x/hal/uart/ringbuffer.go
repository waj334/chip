//go:build atsamx5x

package uart

import (
	"pkg.si-go.dev/chip/arm/cortexm"
)

const defaultRingBufferSize = 128

type ringBuffer struct {
	buf  []byte
	head int
	tail int
	used int
}

func newRingBuffer(size uintptr) ringBuffer {
	if size == 0 {
		size = defaultRingBufferSize
	}
	return ringBuffer{
		buf: make([]byte, int(size)),
	}
}

func (rb *ringBuffer) Len() int {
	state := cortexm.DisableInterrupts()
	n := rb.used
	cortexm.EnableInterrupts(state)
	return n
}

func (rb *ringBuffer) WriteByte(b byte) bool {
	state := cortexm.DisableInterrupts()
	if len(rb.buf) == 0 || rb.used >= len(rb.buf) {
		cortexm.EnableInterrupts(state)
		return false
	}
	rb.buf[rb.head] = b
	rb.head++
	if rb.head >= len(rb.buf) {
		rb.head = 0
	}
	rb.used++
	cortexm.EnableInterrupts(state)
	return true
}

func (rb *ringBuffer) ReadByte() (byte, bool) {
	state := cortexm.DisableInterrupts()
	if rb.used == 0 {
		cortexm.EnableInterrupts(state)
		return 0, false
	}
	b := rb.buf[rb.tail]
	rb.tail++
	if rb.tail >= len(rb.buf) {
		rb.tail = 0
	}
	rb.used--
	cortexm.EnableInterrupts(state)
	return b, true
}

func (rb *ringBuffer) Read(p []byte) int {
	n := 0
	for n < len(p) {
		b, ok := rb.ReadByte()
		if !ok {
			break
		}
		p[n] = b
		n++
	}
	return n
}
