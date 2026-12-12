//go:build rp2350 || rp2350_riscv

package coresight_trace

import (
	"unsafe"
	"volatile"
)

var (
	CoresightTrace = (*_coresightTrace)(unsafe.Pointer(uintptr(0x50700000)))
)

type _coresightTrace struct {
	Ctrlstatus       RegisterCtrlstatusType
	Tracecapturefifo RegisterTracecapturefifoType
}

// RegisterCtrlstatusType Control and status register
type RegisterCtrlstatusType uint32

func (r *RegisterCtrlstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrlstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtrlstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtrlstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtrlstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtrlstatusFieldTracecapturefifoflushShift = 0
	RegisterCtrlstatusFieldTracecapturefifoflushMask  = 0x1
)

// GetTracecapturefifoflush Set to 1 to continuously hold the trace FIFO in a flushed state and prevent overflow. Before clearing this flag, configure and start a DMA channel with the correct DREQ for the TRACE_CAPTURE_FIFO register. Clear this flag to begin sampling trace data, and set once again once the trace capture buffer is full. You must configure the TPIU in order to generate trace packets to be captured, as well as components like the ETM further upstream to generate the event stream propagated to the TPIU.
func (r *RegisterCtrlstatusType) GetTracecapturefifoflush() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlstatusFieldTracecapturefifoflushMask) != 0
}

// SetTracecapturefifoflush Set to 1 to continuously hold the trace FIFO in a flushed state and prevent overflow. Before clearing this flag, configure and start a DMA channel with the correct DREQ for the TRACE_CAPTURE_FIFO register. Clear this flag to begin sampling trace data, and set once again once the trace capture buffer is full. You must configure the TPIU in order to generate trace packets to be captured, as well as components like the ETM further upstream to generate the event stream propagated to the TPIU.
func (r *RegisterCtrlstatusType) SetTracecapturefifoflush(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlstatusFieldTracecapturefifoflushMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlstatusFieldTracecapturefifoflushMask)
	}
}

const (
	RegisterCtrlstatusFieldTracecapturefifooverflowShift = 1
	RegisterCtrlstatusFieldTracecapturefifooverflowMask  = 0x2
)

// GetTracecapturefifooverflow This status flag is set high when trace data has been dropped due to the FIFO being full at the point trace data was sampled. Write 1 to acknowledge and clear the bit.
func (r *RegisterCtrlstatusType) GetTracecapturefifooverflow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlstatusFieldTracecapturefifooverflowMask) != 0
}

// SetTracecapturefifooverflow This status flag is set high when trace data has been dropped due to the FIFO being full at the point trace data was sampled. Write 1 to acknowledge and clear the bit.
func (r *RegisterCtrlstatusType) SetTracecapturefifooverflow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlstatusFieldTracecapturefifooverflowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlstatusFieldTracecapturefifooverflowMask)
	}
}

// RegisterTracecapturefifoType FIFO for trace data captured from the TPIU
type RegisterTracecapturefifoType uint32

func (r *RegisterTracecapturefifoType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTracecapturefifoType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTracecapturefifoType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTracecapturefifoType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTracecapturefifoType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTracecapturefifoFieldRdataShift = 0
	RegisterTracecapturefifoFieldRdataMask  = 0xffffffff
)

// GetRdata Read from an 8 x 32-bit FIFO containing trace data captured from the TPIU. Hardware pushes to the FIFO on rising edges of clk_sys, when either of the following is true: * TPIU TRACECTL output is low (normal trace data) * TPIU TRACETCL output is high, and TPIU TRACEDATA0 and TRACEDATA1 are both low (trigger packet) These conditions are in accordance with Arm Coresight Architecture Spec v3.0 section D3.3.3: Decoding requirements for Trace Capture Devices The data captured into the FIFO is the full 32-bit TRACEDATA bus output by the TPIU. Note that the TPIU is a DDR output at half of clk_sys, therefore this interface can capture the full 32-bit TPIU DDR output bandwidth as it samples once per active edge of the TPIU output clock.
//
// Reading the register clears Rdata.
func (r *RegisterTracecapturefifoType) GetRdata() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTracecapturefifoFieldRdataMask) >> RegisterTracecapturefifoFieldRdataShift)
}
