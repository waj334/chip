//go:build arm && cortexm && cortexm0 && cortexm0plus && armv6m && thumb && rp2040

package xip_ctrl

import (
	"unsafe"
	"volatile"
)

var (
	XipCtrl = (*_xipCtrl)(unsafe.Pointer(uintptr(0x14000000)))
)

type _xipCtrl struct {
	Ctrl       RegisterCtrlType
	Flush      RegisterFlushType
	Stat       RegisterStatType
	Ctrhit     RegisterCtrhitType
	Ctracc     RegisterCtraccType
	Streamaddr RegisterStreamaddrType
	Streamctr  RegisterStreamctrType
	Streamfifo RegisterStreamfifoType
}

// RegisterCtrlType Cache control
type RegisterCtrlType uint32

func (r *RegisterCtrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtrlFieldEnShift = 0
	RegisterCtrlFieldEnMask  = 0x1
)

// GetEn When 1, enable the cache. When the cache is disabled, all XIP accesses will go straight to the flash, without querying the cache. When enabled, cacheable XIP accesses will query the cache, and the flash will not be accessed if the tag matches and the valid bit is set. If the cache is enabled, cache-as-SRAM accesses have no effect on the cache data RAM, and will produce a bus error response.
func (r *RegisterCtrlType) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldEnMask) != 0
}

// SetEn When 1, enable the cache. When the cache is disabled, all XIP accesses will go straight to the flash, without querying the cache. When enabled, cacheable XIP accesses will query the cache, and the flash will not be accessed if the tag matches and the valid bit is set. If the cache is enabled, cache-as-SRAM accesses have no effect on the cache data RAM, and will produce a bus error response.
func (r *RegisterCtrlType) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldEnMask)
	}
}

const (
	RegisterCtrlFieldErrbadwriteShift = 1
	RegisterCtrlFieldErrbadwriteMask  = 0x2
)

// GetErrbadwrite When 1, writes to any alias other than 0x0 (caching, allocating) will produce a bus fault. When 0, these writes are silently ignored. In either case, writes to the 0x0 alias will deallocate on tag match, as usual.
func (r *RegisterCtrlType) GetErrbadwrite() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldErrbadwriteMask) != 0
}

// SetErrbadwrite When 1, writes to any alias other than 0x0 (caching, allocating) will produce a bus fault. When 0, these writes are silently ignored. In either case, writes to the 0x0 alias will deallocate on tag match, as usual.
func (r *RegisterCtrlType) SetErrbadwrite(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldErrbadwriteMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldErrbadwriteMask)
	}
}

const (
	RegisterCtrlFieldPowerdownShift = 3
	RegisterCtrlFieldPowerdownMask  = 0x8
)

// GetPowerdown When 1, the cache memories are powered down. They retain state, but can not be accessed. This reduces static power dissipation. Writing 1 to this bit forces CTRL_EN to 0, i.e. the cache cannot be enabled when powered down. Cache-as-SRAM accesses will produce a bus error response when the cache is powered down.
func (r *RegisterCtrlType) GetPowerdown() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldPowerdownMask) != 0
}

// SetPowerdown When 1, the cache memories are powered down. They retain state, but can not be accessed. This reduces static power dissipation. Writing 1 to this bit forces CTRL_EN to 0, i.e. the cache cannot be enabled when powered down. Cache-as-SRAM accesses will produce a bus error response when the cache is powered down.
func (r *RegisterCtrlType) SetPowerdown(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldPowerdownMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldPowerdownMask)
	}
}

// RegisterFlushType Cache Flush control
type RegisterFlushType uint32

func (r *RegisterFlushType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFlushType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterFlushType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterFlushType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterFlushType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFlushFieldFlushShift = 0
	RegisterFlushFieldFlushMask  = 0x1
)

// GetFlush Write 1 to flush the cache. This clears the tag memory, but the data memory retains its contents. (This means cache-as-SRAM contents is not affected by flush or reset.) Reading will hold the bus (stall the processor) until the flush completes. Alternatively STAT can be polled until completion.
func (r *RegisterFlushType) GetFlush() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFlushFieldFlushMask) != 0
}

// ClearFlush Write 1 to flush the cache. This clears the tag memory, but the data memory retains its contents. (This means cache-as-SRAM contents is not affected by flush or reset.) Reading will hold the bus (stall the processor) until the flush completes. Alternatively STAT can be polled until completion.
//
// ClearFlush clears the field, leaving the other action fields of the register as they are.
func (r *RegisterFlushType) ClearFlush() {
	volatile.StoreUint32((*uint32)(r), RegisterFlushFieldFlushMask)
}

// RegisterStatType Cache Status
type RegisterStatType uint32

func (r *RegisterStatType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStatType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStatType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStatType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStatType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStatFieldFlushreadyShift = 0
	RegisterStatFieldFlushreadyMask  = 0x1
)

// GetFlushready Reads as 0 while a cache flush is in progress, and 1 otherwise. The cache is flushed whenever the XIP block is reset, and also when requested via the FLUSH register.
func (r *RegisterStatType) GetFlushready() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatFieldFlushreadyMask) != 0
}

const (
	RegisterStatFieldFifoemptyShift = 1
	RegisterStatFieldFifoemptyMask  = 0x2
)

// GetFifoempty When 1, indicates the XIP streaming FIFO is completely empty.
func (r *RegisterStatType) GetFifoempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatFieldFifoemptyMask) != 0
}

const (
	RegisterStatFieldFifofullShift = 2
	RegisterStatFieldFifofullMask  = 0x4
)

// GetFifofull When 1, indicates the XIP streaming FIFO is completely full. The streaming FIFO is 2 entries deep, so the full and empty flag allow its level to be ascertained.
func (r *RegisterStatType) GetFifofull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatFieldFifofullMask) != 0
}

// RegisterCtrhitType Cache Hit counter
type RegisterCtrhitType uint32

func (r *RegisterCtrhitType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrhitType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCtrhitType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCtrhitType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterCtrhitType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtrhitFieldCtrhitShift = 0
	RegisterCtrhitFieldCtrhitMask  = 0xffffffff
)

// GetCtrhit A 32 bit saturating counter that increments upon each cache hit, i.e. when an XIP access is serviced directly from cached data. Write any value to clear.
func (r *RegisterCtrhitType) GetCtrhit() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCtrhitFieldCtrhitMask) >> RegisterCtrhitFieldCtrhitShift)
}

// ClearCtrhit A 32 bit saturating counter that increments upon each cache hit, i.e. when an XIP access is serviced directly from cached data. Write any value to clear.
//
// ClearCtrhit clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterCtrhitType) ClearCtrhit(bits uint32) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterCtrhitFieldCtrhitShift) & RegisterCtrhitFieldCtrhitMask))
}

// RegisterCtraccType Cache Access counter
type RegisterCtraccType uint32

func (r *RegisterCtraccType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtraccType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCtraccType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCtraccType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterCtraccType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtraccFieldCtraccShift = 0
	RegisterCtraccFieldCtraccMask  = 0xffffffff
)

// GetCtracc A 32 bit saturating counter that increments upon each XIP access, whether the cache is hit or not. This includes noncacheable accesses. Write any value to clear.
func (r *RegisterCtraccType) GetCtracc() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCtraccFieldCtraccMask) >> RegisterCtraccFieldCtraccShift)
}

// ClearCtracc A 32 bit saturating counter that increments upon each XIP access, whether the cache is hit or not. This includes noncacheable accesses. Write any value to clear.
//
// ClearCtracc clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterCtraccType) ClearCtracc(bits uint32) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterCtraccFieldCtraccShift) & RegisterCtraccFieldCtraccMask))
}

// RegisterStreamaddrType FIFO stream address
type RegisterStreamaddrType uint32

func (r *RegisterStreamaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStreamaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStreamaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStreamaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStreamaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStreamaddrFieldStreamaddrShift = 2
	RegisterStreamaddrFieldStreamaddrMask  = 0xfffffffc
)

// GetStreamaddr The address of the next word to be streamed from flash to the streaming FIFO. Increments automatically after each flash access. Write the initial access address here before starting a streaming read.
func (r *RegisterStreamaddrType) GetStreamaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStreamaddrFieldStreamaddrMask) >> RegisterStreamaddrFieldStreamaddrShift)
}

// SetStreamaddr The address of the next word to be streamed from flash to the streaming FIFO. Increments automatically after each flash access. Write the initial access address here before starting a streaming read.
func (r *RegisterStreamaddrType) SetStreamaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStreamaddrFieldStreamaddrMask)|(uint32(value)<<RegisterStreamaddrFieldStreamaddrShift))
}

// RegisterStreamctrType FIFO stream control
type RegisterStreamctrType uint32

func (r *RegisterStreamctrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStreamctrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStreamctrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStreamctrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStreamctrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStreamctrFieldStreamctrShift = 0
	RegisterStreamctrFieldStreamctrMask  = 0x3fffff
)

// GetStreamctr Write a nonzero value to start a streaming read. This will then progress in the background, using flash idle cycles to transfer a linear data block from flash to the streaming FIFO. Decrements automatically (1 at a time) as the stream progresses, and halts on reaching 0. Write 0 to halt an in-progress stream, and discard any in-flight read, so that a new stream can immediately be started (after draining the FIFO and reinitialising STREAM_ADDR)
func (r *RegisterStreamctrType) GetStreamctr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStreamctrFieldStreamctrMask) >> RegisterStreamctrFieldStreamctrShift)
}

// SetStreamctr Write a nonzero value to start a streaming read. This will then progress in the background, using flash idle cycles to transfer a linear data block from flash to the streaming FIFO. Decrements automatically (1 at a time) as the stream progresses, and halts on reaching 0. Write 0 to halt an in-progress stream, and discard any in-flight read, so that a new stream can immediately be started (after draining the FIFO and reinitialising STREAM_ADDR)
func (r *RegisterStreamctrType) SetStreamctr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStreamctrFieldStreamctrMask)|(uint32(value)<<RegisterStreamctrFieldStreamctrShift))
}

// RegisterStreamfifoType FIFO stream data
type RegisterStreamfifoType uint32

func (r *RegisterStreamfifoType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStreamfifoType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStreamfifoType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStreamfifoType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStreamfifoType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStreamfifoFieldStreamfifoShift = 0
	RegisterStreamfifoFieldStreamfifoMask  = 0xffffffff
)

// GetStreamfifo Streamed data is buffered here, for retrieval by the system DMA. This FIFO can also be accessed via the XIP_AUX slave, to avoid exposing the DMA to bus stalls caused by other XIP traffic.
func (r *RegisterStreamfifoType) GetStreamfifo() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStreamfifoFieldStreamfifoMask) >> RegisterStreamfifoFieldStreamfifoShift)
}
