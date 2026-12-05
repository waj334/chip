//go:build arm && cortexm && cortexm33 && armv8m_main && thumb && rp2350

package xip_aux

import (
	"unsafe"
	"volatile"
)

var (
	XipAux = (*_xipAux)(unsafe.Pointer(uintptr(0x50500000)))
)

type _xipAux struct {
	Stream      RegisterStreamType
	Qmidirecttx RegisterQmidirecttxType
	Qmidirectrx RegisterQmidirectrxType
}

// RegisterStreamType Read the XIP stream FIFO (fast bus access to XIP_CTRL_STREAM_FIFO)
type RegisterStreamType uint32

func (r *RegisterStreamType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStreamType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStreamType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStreamType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStreamType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStreamFieldStreamShift = 0
	RegisterStreamFieldStreamMask  = 0xffffffff
)

func (r *RegisterStreamType) GetStream() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStreamFieldStreamMask) >> RegisterStreamFieldStreamShift)
}

// RegisterQmidirecttxType Write to the QMI direct-mode TX FIFO (fast bus access to QMI_DIRECT_TX)
type RegisterQmidirecttxType uint32

func (r *RegisterQmidirecttxType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterQmidirecttxType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterQmidirecttxType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterQmidirecttxType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterQmidirecttxType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterQmidirecttxFieldDataShift = 0
	RegisterQmidirecttxFieldDataMask  = 0xffff
)

// SetData Data pushed here will be clocked out falling edges of SCK (or before the very first rising edge of SCK, if this is the first pulse). For each byte clocked out, the interface will simultaneously sample one byte, on rising edges of SCK, and push this to the DIRECT_RX FIFO. For 16-bit data, the least-significant byte is transmitted first.
func (r *RegisterQmidirecttxType) SetData(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterQmidirecttxFieldDataMask)|(uint32(value)<<RegisterQmidirecttxFieldDataShift))
}

type RegisterQmidirecttxFieldIwidthEnumType uint8

const (
	// RegisterQmidirecttxFieldIwidthEnumS Single width
	RegisterQmidirecttxFieldIwidthEnumS RegisterQmidirecttxFieldIwidthEnumType = 0x0

	// RegisterQmidirecttxFieldIwidthEnumD Dual width
	RegisterQmidirecttxFieldIwidthEnumD RegisterQmidirecttxFieldIwidthEnumType = 0x1

	// RegisterQmidirecttxFieldIwidthEnumQ Quad width
	RegisterQmidirecttxFieldIwidthEnumQ RegisterQmidirecttxFieldIwidthEnumType = 0x2

	RegisterQmidirecttxFieldIwidthShift = 16
	RegisterQmidirecttxFieldIwidthMask  = 0x30000
)

// SetIwidth Configure whether this FIFO record is transferred with single/dual/quad interface width (0/1/2). Different widths can be mixed freely.
func (r *RegisterQmidirecttxType) SetIwidth(value RegisterQmidirecttxFieldIwidthEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterQmidirecttxFieldIwidthMask)|(uint32(value)<<RegisterQmidirecttxFieldIwidthShift))
}

const (
	RegisterQmidirecttxFieldDwidthShift = 18
	RegisterQmidirecttxFieldDwidthMask  = 0x40000
)

// SetDwidth Data width. If 0, hardware will transmit the 8 LSBs of the DIRECT_TX DATA field, and return an 8-bit value in the 8 LSBs of DIRECT_RX. If 1, the full 16-bit width is used. 8-bit and 16-bit transfers can be mixed freely.
func (r *RegisterQmidirecttxType) SetDwidth(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterQmidirecttxFieldDwidthMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterQmidirecttxFieldDwidthMask)
	}
}

const (
	RegisterQmidirecttxFieldOeShift = 19
	RegisterQmidirecttxFieldOeMask  = 0x80000
)

// SetOe Output enable (active-high). For single width (SPI), this field is ignored, and SD0 is always set to output, with SD1 always set to input. For dual and quad width (DSPI/QSPI), this sets whether the relevant SDx pads are set to output whilst transferring this FIFO record. In this case the command/address should have OE set, and the data transfer should have OE set or clear depending on the direction of the transfer.
func (r *RegisterQmidirecttxType) SetOe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterQmidirecttxFieldOeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterQmidirecttxFieldOeMask)
	}
}

const (
	RegisterQmidirecttxFieldNopushShift = 20
	RegisterQmidirecttxFieldNopushMask  = 0x100000
)

// SetNopush Inhibit the RX FIFO push that would correspond to this TX FIFO entry. Useful to avoid garbage appearing in the RX FIFO when pushing the command at the beginning of a SPI transfer.
func (r *RegisterQmidirecttxType) SetNopush(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterQmidirecttxFieldNopushMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterQmidirecttxFieldNopushMask)
	}
}

// RegisterQmidirectrxType Read from the QMI direct-mode RX FIFO (fast bus access to QMI_DIRECT_RX)
type RegisterQmidirectrxType uint32

func (r *RegisterQmidirectrxType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterQmidirectrxType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterQmidirectrxType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterQmidirectrxType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterQmidirectrxType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterQmidirectrxFieldQmidirectrxShift = 0
	RegisterQmidirectrxFieldQmidirectrxMask  = 0xffff
)

// GetQmidirectrx With each byte clocked out on the serial interface, one byte will simultaneously be clocked in, and will appear in this FIFO. The serial interface will stall when this FIFO is full, to avoid dropping data. When 16-bit data is pushed into the TX FIFO, the corresponding RX FIFO push will also contain 16 bits of data. The least-significant byte is the first one received.
func (r *RegisterQmidirectrxType) GetQmidirectrx() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterQmidirectrxFieldQmidirectrxMask) >> RegisterQmidirectrxFieldQmidirectrxShift)
}
