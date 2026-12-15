//go:build esp32s2

// Package dma drives the ESP32-S2 copy DMA controller (CP_DMA): one
// memory-to-memory channel whose transmit (read) and receive (write)
// halves walk linked lists of descriptors.
//
// The S2 has no general DMA controller to share between peripherals, as
// the S3's GDMA is: SPI, I2S and UHCI have DMA engines of their own, and
// this package only copies memory. Buffers and descriptors must be in
// internal data RAM (0x3FFB_0000 up), not flash or PSRAM.
package dma

import (
	"sync"
	"unsafe"
	"volatile"

	corehal "pkg.si-go.dev/chip/core/hal"
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32s2"
)

// Descriptor is a DMA linked-list entry. Keep descriptors word aligned in
// internal RAM.
type Descriptor struct {
	// Flags holds the buffer size [0:12], the valid length [12:24],
	// SUC_EOF (bit 30) and the owner bit (bit 31, set: the DMA owns it).
	Flags  uint32
	Buffer unsafe.Pointer
	Next   *Descriptor
}

const (
	descOwnerDMA = 1 << 31
	descEOF      = 1 << 30

	// MaxDescriptorBytes is the largest buffer one descriptor holds.
	MaxDescriptorBytes = 4095
)

// Set points d at buf with the given valid length; eof marks the last
// descriptor of a transmit chain.
func (d *Descriptor) Set(buf []byte, length int, eof bool) {
	f := uint32(len(buf)&0xFFF) | uint32(length&0xFFF)<<12 | descOwnerDMA
	if eof {
		f |= descEOF
	}
	d.Flags = f
	if len(buf) > 0 {
		d.Buffer = unsafe.Pointer(&buf[0])
	} else {
		d.Buffer = nil
	}
	d.Next = nil
}

// Length is the number of valid bytes (filled in by the DMA on receive).
func (d *Descriptor) Length() int { return int(volatile.LoadUint32(&d.Flags)>>12) & 0xFFF }

// Owned reports whether the DMA still owns d.
func (d *Descriptor) Owned() bool { return volatile.LoadUint32(&d.Flags)&descOwnerDMA != 0 }

const (
	base = 0x3F4C_3000

	regIntRaw = 0x00
	regIntEna = 0x08
	regIntClr = 0x0C
	regOutLnk = 0x10
	regInLink = 0x14
	regConf   = 0x3C

	intInSucEOF    = 1 << 1
	intInDscrErr   = 1 << 4
	intOutDscrErr  = 1 << 5
	intOutTotalEOF = 1 << 7
	intAll         = 0x1FF

	confInRst      = 1 << 0
	confOutRst     = 1 << 1
	confCmdFIFORst = 1 << 2
	confFIFORst    = 1 << 3
	confOutAutoWB  = 1 << 6
	confClkEn      = 1 << 31
	confResets     = confInRst | confOutRst | confCmdFIFORst | confFIFORst

	linkAddrMask = 0xFFFFF
	linkStop     = 1 << 28
	linkStart    = 1 << 29
)

func reg(off uintptr) *uint32     { return (*uint32)(unsafe.Pointer(uintptr(base) + off)) }
func load(off uintptr) uint32     { return volatile.LoadUint32(reg(off)) }
func store(off uintptr, v uint32) { volatile.StoreUint32(reg(off), v) }

// Channel is the copy DMA channel.
type Channel struct {
	busy bool

	// Copy's descriptor chains.
	tx, rx [copyDescriptors]Descriptor
}

const (
	copyDescriptors = 8
	copyChunkBytes  = MaxDescriptorBytes &^ 3 // 4092: keeps chained buffers word aligned
)

var (
	channel Channel

	// CH0 is the copy DMA channel.
	CH0 = &channel

	mutex sync.Mutex
)

// Acquire claims the channel, or returns nil if it is in use.
func Acquire() *Channel {
	mutex.Lock()
	defer mutex.Unlock()
	if channel.busy {
		return nil
	}
	channel.busy = true
	return &channel
}

// Release returns the channel.
func (c *Channel) Release() {
	c.Stop()
	mutex.Lock()
	c.busy = false
	mutex.Unlock()
}

// Reset resets both halves and the FIFOs and clears the status flags.
func (c *Channel) Reset() {
	store(regConf, confClkEn|confResets)
	store(regConf, confClkEn|confOutAutoWB)
	store(regIntEna, 0)
	c.ClearStatus()
}

func linkAddr(d *Descriptor) uint32 {
	return uint32(uintptr(unsafe.Pointer(d))) & linkAddrMask
}

// StartTx starts the transmit (read) half on the chain at d.
func (c *Channel) StartTx(d *Descriptor) {
	addr := linkAddr(d)
	store(regOutLnk, addr)
	store(regOutLnk, addr|linkStart)
}

// StartRx starts the receive (write) half on the chain at d.
func (c *Channel) StartRx(d *Descriptor) {
	addr := linkAddr(d)
	store(regInLink, addr)
	store(regInLink, addr|linkStart)
}

// TxDone reports whether the transmit chain has been fully read.
func (c *Channel) TxDone() bool { return load(regIntRaw)&intOutTotalEOF != 0 }

// RxDone reports whether the receive half has seen an EOF.
func (c *Channel) RxDone() bool { return load(regIntRaw)&intInSucEOF != 0 }

// Err reports a descriptor error on either half.
func (c *Channel) Err() bool { return load(regIntRaw)&(intInDscrErr|intOutDscrErr) != 0 }

// ClearStatus clears the channel's status flags.
func (c *Channel) ClearStatus() { store(regIntClr, intAll) }

// Stop stops both halves.
func (c *Channel) Stop() {
	store(regOutLnk, linkStop)
	store(regInLink, linkStop)
}

func inSRAM(p unsafe.Pointer, size int) bool {
	a := uintptr(p)
	return a >= 0x3FFB_0000 && a+uintptr(size) <= 0x4000_0000
}

// Copy copies src into dst (the shorter length) and waits for the
// transfer to finish.
func (c *Channel) Copy(dst, src []byte) (int, error) {
	n := len(src)
	if len(dst) < n {
		n = len(dst)
	}
	if n == 0 {
		return 0, nil
	}
	if n > copyDescriptors*copyChunkBytes {
		return 0, corehal.ErrInvalidBuffer
	}
	if !inSRAM(unsafe.Pointer(&src[0]), n) || !inSRAM(unsafe.Pointer(&dst[0]), n) {
		return 0, corehal.ErrInvalidBuffer
	}
	tx, rx := &c.tx, &c.rx
	k := 0
	for off := 0; off < n; off += copyChunkBytes {
		m := n - off
		if m > copyChunkBytes {
			m = copyChunkBytes
		}
		tx[k].Set(src[off:off+m], m, off+m == n)
		rx[k].Set(dst[off:off+m], 0, false)
		if k > 0 {
			tx[k-1].Next = &tx[k]
			rx[k-1].Next = &rx[k]
		}
		k++
	}
	c.Reset()
	c.StartRx(&rx[0])
	c.StartTx(&tx[0])
	start := esp32s2.Micros()
	for !c.RxDone() {
		if c.Err() {
			c.Stop()
			return 0, corehal.ErrInvalidState
		}
		if esp32s2.Micros()-start > 100_000 {
			c.Stop()
			return 0, corehal.ErrTimeout
		}
	}
	c.ClearStatus()
	return n, nil
}
