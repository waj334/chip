//go:build esp32s3

// Package dma drives the ESP32-S3 general DMA controller (GDMA): five
// channels, each with a transmit (memory to peripheral) and a receive
// (peripheral to memory) half that walk linked lists of descriptors.
//
// Copy runs a memory-to-memory transfer. Peripheral drivers attach a
// channel to their peripheral with Attach and hand it descriptor chains.
// Buffers and descriptors must be in internal RAM (not flash).
package dma

import (
	"sync"
	"unsafe"
	"volatile"

	corehal "pkg.si-go.dev/chip/core/hal"
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32s3"
)

// Descriptor is a GDMA linked-list entry. Keep descriptors word aligned in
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
	descErrEOF   = 1 << 28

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

// Peripheral selects which peripheral a channel serves.
type Peripheral uint8

const (
	PeriphSPI2   Peripheral = 0
	PeriphSPI3   Peripheral = 1
	PeriphUHCI0  Peripheral = 2
	PeriphI2S0   Peripheral = 3
	PeriphI2S1   Peripheral = 4
	PeriphLCDCAM Peripheral = 5
	PeriphAES    Peripheral = 6
	PeriphSHA    Peripheral = 7
	PeriphADC    Peripheral = 8
	PeriphRMT    Peripheral = 9
	PeriphMemory Peripheral = 63 // memory-to-memory: selects a free peripheral ID

	periphInvalid = 0x3F
	// Valid GDMA peripheral IDs on the ESP32-S3 (0-9). Even in
	// memory-to-memory mode, IN_PERI_SEL and OUT_PERI_SEL must hold a valid
	// ID rather than 0x3F (disconnected), otherwise both halves raise
	// descriptor errors immediately.
	m2mPeriphMask = 1<<10 - 1
)

const (
	base = 0x6003_F000

	// Each channel's registers are 0xC0 apart: the receive (in) half
	// first, the transmit (out) half at +0x60.
	regInConf0   = 0x00
	regInConf1   = 0x04
	regInIntRaw  = 0x08
	regInIntEna  = 0x10
	regInIntClr  = 0x14
	regInLink    = 0x20
	regInPeri    = 0x48
	regOutConf0  = 0x60
	regOutConf1  = 0x64
	regOutIntRaw = 0x68
	regOutIntEna = 0x70
	regOutIntClr = 0x74
	regOutLink   = 0x80
	regOutPeri   = 0xA8
	regMisc      = 0x3C8

	intInSucEOF    = 1 << 1
	intInErrEOF    = 1 << 2
	intInDscrErr   = 1 << 3
	intInAll       = 0x3FF
	intOutEOF      = 1 << 1
	intOutDscrErr  = 1 << 2
	intOutTotalEOF = 1 << 3
	intOutAll      = 0xFF

	inRst        = 1 << 0
	inDscrBurst  = 1 << 2
	inDataBurst  = 1 << 3
	inMemTrans   = 1 << 4
	outRst       = 1 << 0
	outAutoWB    = 1 << 2
	outEOFMode   = 1 << 3
	outDscrBurst = 1 << 4
	outDataBurst = 1 << 5

	linkAddrMask = 0xFFFFF
	inLinkStart  = 1 << 22
	outLinkStart = 1 << 21
	inLinkStop   = 1 << 21
	outLinkStop  = 1 << 20

	miscClkEn = 1 << 4
)

func reg(off uintptr) *uint32     { return (*uint32)(unsafe.Pointer(uintptr(base) + off)) }
func load(off uintptr) uint32     { return volatile.LoadUint32(reg(off)) }
func store(off uintptr, v uint32) { volatile.StoreUint32(reg(off), v) }

// Channel is a GDMA channel.
type Channel struct {
	index  uint8
	periph uint8
	busy   bool

	// Copy's descriptor chains.
	tx, rx [copyDescriptors]Descriptor
}

const (
	copyDescriptors = 8
	copyChunkBytes  = MaxDescriptorBytes &^ 3 // 4092: keeps chained buffers word aligned
)

var (
	channels = [5]Channel{
		{index: 0, periph: periphInvalid},
		{index: 1, periph: periphInvalid},
		{index: 2, periph: periphInvalid},
		{index: 3, periph: periphInvalid},
		{index: 4, periph: periphInvalid},
	}
	CH0 = &channels[0]
	CH1 = &channels[1]
	CH2 = &channels[2]
	CH3 = &channels[3]
	CH4 = &channels[4]

	mutex       sync.Mutex
	initialized bool
)

func initPeripheral() {
	if !initialized {
		esp32s3.PeriphDMA.Reset()
		store(regMisc, miscClkEn)
		for i := range channels {
			o := channels[i].off()
			store(regInPeri+o, periphInvalid)
			store(regOutPeri+o, periphInvalid)
			channels[i].periph = periphInvalid
		}
		initialized = true
	}
}

// Acquire claims a free channel, or returns nil if all are in use.
func Acquire() *Channel {
	mutex.Lock()
	defer mutex.Unlock()
	initPeripheral()
	for i := range channels {
		if !channels[i].busy {
			channels[i].busy = true
			return &channels[i]
		}
	}
	return nil
}

// Release returns the channel to the pool.
func (c *Channel) Release() {
	c.Stop()
	mutex.Lock()
	o := c.off()
	store(regInConf0+o, 0)
	store(regInPeri+o, periphInvalid)
	store(regOutPeri+o, periphInvalid)
	c.periph = periphInvalid
	c.busy = false
	mutex.Unlock()
}

func (c *Channel) off() uintptr { return uintptr(c.index) * 0xC0 }

func pickM2MPeriph(self *Channel) uint8 {
	used := uint32(0)
	for i := range channels {
		if &channels[i] != self && channels[i].periph < 32 {
			used |= 1 << channels[i].periph
		}
	}
	free := uint32(m2mPeriphMask) &^ used
	for id := uint8(0); id < 32; id++ {
		if free&(1<<id) != 0 {
			return id
		}
	}
	return uint8(PeriphSPI2)
}

// Attach resets the channel and connects both halves to p.
func (c *Channel) Attach(p Peripheral) {
	mutex.Lock()
	initPeripheral()
	sel := uint8(p)
	if p == PeriphMemory {
		sel = pickM2MPeriph(c)
	}
	c.periph = sel
	mutex.Unlock()

	o := c.off()
	store(regInConf0+o, inRst)
	store(regInConf0+o, 0)
	store(regOutConf0+o, outRst)
	store(regOutConf0+o, 0)
	store(regInConf1+o, 0)
	store(regOutConf1+o, 0)
	store(regInPeri+o, uint32(sel))
	store(regOutPeri+o, uint32(sel))
	inConf := uint32(inDscrBurst)
	if p == PeriphMemory {
		inConf |= inMemTrans
	}
	store(regInConf0+o, inConf)
	store(regOutConf0+o, outAutoWB|outDscrBurst|outDataBurst)
	store(regInIntEna+o, 0)
	store(regOutIntEna+o, 0)
	c.ClearStatus()
}

func linkAddr(d *Descriptor) uint32 {
	return uint32(uintptr(unsafe.Pointer(d))) & linkAddrMask
}

// StartTx starts the transmit half on the chain at d.
func (c *Channel) StartTx(d *Descriptor) {
	o := c.off()
	addr := linkAddr(d)
	store(regOutConf0+o, load(regOutConf0+o)|outEOFMode)
	store(regOutLink+o, addr)
	store(regOutLink+o, addr|outLinkStart)
}

// StartRx starts the receive half on the chain at d.
func (c *Channel) StartRx(d *Descriptor) {
	o := c.off()
	addr := linkAddr(d)
	store(regInLink+o, addr)
	store(regInLink+o, addr|inLinkStart)
}

// TxDone reports whether the transmit chain has been fully read.
func (c *Channel) TxDone() bool { return load(regOutIntRaw+c.off())&intOutTotalEOF != 0 }

// RxDone reports whether the receive half has seen an EOF.
func (c *Channel) RxDone() bool {
	return load(regInIntRaw+c.off())&(intInSucEOF|intInErrEOF) != 0
}

// Err reports a descriptor error on either half.
func (c *Channel) Err() bool {
	o := c.off()
	return load(regInIntRaw+o)&(intInDscrErr|intInErrEOF) != 0 || load(regOutIntRaw+o)&intOutDscrErr != 0
}

// ClearStatus clears the channel's status flags.
func (c *Channel) ClearStatus() {
	o := c.off()
	store(regInIntClr+o, intInAll)
	store(regOutIntClr+o, intOutAll)
}

// Stop stops both halves.
func (c *Channel) Stop() {
	o := c.off()
	store(regOutLink+o, outLinkStop)
	store(regInLink+o, inLinkStop)
}

func inSRAM(p unsafe.Pointer, size int) bool {
	a := uintptr(p)
	return a >= 0x3FC8_8000 && a+uintptr(size) <= 0x3FD0_0000
}

// Copy copies src into dst (the shorter length) with a memory-to-memory
// transfer on this channel and waits for it to finish.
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
	c.Attach(PeriphMemory)
	if (uintptr(unsafe.Pointer(&dst[0]))|uintptr(n))&3 == 0 {
		o := c.off()
		store(regInConf0+o, load(regInConf0+o)|inDataBurst)
	}
	c.StartRx(&rx[0])
	c.StartTx(&tx[0])
	start := esp32s3.Micros()
	for !c.RxDone() {
		if c.Err() {
			c.Stop()
			return 0, corehal.ErrInvalidState
		}
		if esp32s3.Micros()-start > 100_000 {
			c.Stop()
			return 0, corehal.ErrTimeout
		}
	}
	c.ClearStatus()
	return n, nil
}
