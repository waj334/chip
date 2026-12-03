// Package ringbuffer provides a lock-free single-producer, single-consumer
// (SPSC) byte ring buffer suitable for interrupt-driven peripheral drivers.
package ringbuffer

import "sync/atomic"

// DefaultSize is the buffer capacity used when New is called with size 0.
const DefaultSize = 128

const maxPowerOfTwo = 1 << 30

// RingBuffer is a lock-free SPSC byte ring buffer.
//
// Concurrency contract: at most one producer may call Write, WriteString, or
// WriteByte concurrently, and at most one consumer may call Read or ReadByte
// concurrently (for example, an interrupt handler paired with a mutex-guarded
// goroutine).
type RingBuffer struct {
	buf  []byte
	mask uint32
	head uint32
	tail uint32
}

func nextPowerOfTwo(n uintptr) int {
	if n <= 1 {
		return 2
	}
	if n > maxPowerOfTwo {
		return maxPowerOfTwo
	}
	v := uint64(n - 1)
	v |= v >> 1
	v |= v >> 2
	v |= v >> 4
	v |= v >> 8
	v |= v >> 16
	v |= v >> 32
	return int(v + 1)
}

func prevPowerOfTwo(n int) int {
	if n < 2 {
		return 0
	}
	if n > maxPowerOfTwo {
		return maxPowerOfTwo
	}
	v := uint64(n)
	v |= v >> 1
	v |= v >> 2
	v |= v >> 4
	v |= v >> 8
	v |= v >> 16
	v |= v >> 32
	return int(v - (v >> 1))
}

// FromBytes wraps an existing caller-supplied byte slice (such as a slice of a
// global fixed-size array) without performing any heap allocation.
// Since RingBuffer indexing requires a power-of-two capacity (>= 2), FromBytes
// uses the largest power-of-two prefix of buf (e.g. all 256 bytes of a [256]byte).
func FromBytes(buf []byte) RingBuffer {
	capPow2 := prevPowerOfTwo(len(buf))
	if capPow2 < 2 {
		return RingBuffer{}
	}
	return RingBuffer{
		buf:  buf[:capPow2],
		mask: uint32(capPow2 - 1),
	}
}

// New allocates a RingBuffer with capacity at least size bytes (rounded up to a
// power of two). If size is 0, DefaultSize is used.
func New(size uintptr) RingBuffer {
	if size == 0 {
		size = DefaultSize
	}
	capPow2 := nextPowerOfTwo(size)
	return RingBuffer{
		buf:  make([]byte, capPow2),
		mask: uint32(capPow2 - 1),
	}
}

// Cap returns the usable byte capacity of the ring buffer.
func (rb *RingBuffer) Cap() int {
	return len(rb.buf)
}

// Len returns the number of buffered bytes currently available to read.
func (rb *RingBuffer) Len() int {
	head := atomic.LoadUint32(&rb.head)
	tail := atomic.LoadUint32(&rb.tail)
	return int(head - tail)
}

// Free returns the number of unused bytes currently available to write.
func (rb *RingBuffer) Free() int {
	return len(rb.buf) - rb.Len()
}

// Reset discards all buffered bytes. Callers must synchronize Reset with any
// concurrent producer and consumer.
func (rb *RingBuffer) Reset() {
	atomic.StoreUint32(&rb.head, 0)
	atomic.StoreUint32(&rb.tail, 0)
}

// WriteByte enqueues a single byte, returning false if the buffer is full or
// uninitialized.
func (rb *RingBuffer) WriteByte(b byte) bool {
	capBytes := uint32(len(rb.buf))
	if capBytes == 0 {
		return false
	}
	head := atomic.LoadUint32(&rb.head)
	tail := atomic.LoadUint32(&rb.tail)
	if head-tail >= capBytes {
		return false
	}
	rb.buf[head&rb.mask] = b
	atomic.StoreUint32(&rb.head, head+1)
	return true
}

// Write enqueues as many bytes from p as currently fit in the buffer and
// returns the number of bytes written.
func (rb *RingBuffer) Write(p []byte) int {
	capBytes := uint32(len(rb.buf))
	if capBytes == 0 || len(p) == 0 {
		return 0
	}
	head := atomic.LoadUint32(&rb.head)
	tail := atomic.LoadUint32(&rb.tail)
	free := int(capBytes - (head - tail))
	if free <= 0 {
		return 0
	}
	n := len(p)
	if n > free {
		n = free
	}
	idx := int(head & rb.mask)
	first := copy(rb.buf[idx:], p[:n])
	if first < n {
		copy(rb.buf, p[first:n])
	}
	atomic.StoreUint32(&rb.head, head+uint32(n))
	return n
}

// WriteString enqueues as many bytes from s as currently fit in the buffer and
// returns the number of bytes written.
func (rb *RingBuffer) WriteString(s string) int {
	capBytes := uint32(len(rb.buf))
	if capBytes == 0 || len(s) == 0 {
		return 0
	}
	head := atomic.LoadUint32(&rb.head)
	tail := atomic.LoadUint32(&rb.tail)
	free := int(capBytes - (head - tail))
	if free <= 0 {
		return 0
	}
	n := len(s)
	if n > free {
		n = free
	}
	idx := int(head & rb.mask)
	first := copy(rb.buf[idx:], s[:n])
	if first < n {
		copy(rb.buf, s[first:n])
	}
	atomic.StoreUint32(&rb.head, head+uint32(n))
	return n
}

// ReadByte dequeues a single byte, returning false if the buffer is empty.
func (rb *RingBuffer) ReadByte() (byte, bool) {
	if len(rb.buf) == 0 {
		return 0, false
	}
	tail := atomic.LoadUint32(&rb.tail)
	head := atomic.LoadUint32(&rb.head)
	if head == tail {
		return 0, false
	}
	b := rb.buf[tail&rb.mask]
	atomic.StoreUint32(&rb.tail, tail+1)
	return b, true
}

// Read dequeues up to len(p) bytes into p and returns the number of bytes read.
func (rb *RingBuffer) Read(p []byte) int {
	if len(rb.buf) == 0 || len(p) == 0 {
		return 0
	}
	tail := atomic.LoadUint32(&rb.tail)
	head := atomic.LoadUint32(&rb.head)
	avail := int(head - tail)
	if avail <= 0 {
		return 0
	}
	n := len(p)
	if n > avail {
		n = avail
	}
	idx := int(tail & rb.mask)
	first := copy(p[:n], rb.buf[idx:])
	if first < n {
		copy(p[first:n], rb.buf)
	}
	atomic.StoreUint32(&rb.tail, tail+uint32(n))
	return n
}
