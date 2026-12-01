//go:build arm && cortexm && cortexm0 && cortexm0plus && armv6m && thumb && (atsamd21j18a || atsamd21e15a || atsamd21e15b || atsamd21e15bu || atsamd21e15cu || atsamd21e15l || atsamd21e16a || atsamd21e16b || atsamd21e16bu || atsamd21e16cu || atsamd21e16l || atsamd21e17a || atsamd21e17d || atsamd21e17du || atsamd21e17l || atsamd21e18a || atsamd21g15a || atsamd21g15b || atsamd21g15l || atsamd21g16a || atsamd21g16b || atsamd21g16l || atsamd21g17a || atsamd21g17au || atsamd21g17d || atsamd21g17l || atsamd21g18a || atsamd21g18au || atsamd21j15a || atsamd21j15b || atsamd21j16a || atsamd21j16b || atsamd21j17a || atsamd21j17d)

package dmac_descriptor

import (
	"volatile"
)

type PeripheralType = _dmacDescriptor

type _dmacDescriptor struct {
	Btctrl   RegisterBtctrlType
	Btcnt    RegisterBtcntType
	Srcaddr  RegisterSrcaddrType
	Dstaddr  RegisterDstaddrType
	Descaddr RegisterDescaddrType
}

// RegisterBtctrlType Block Transfer Control
type RegisterBtctrlType uint16

func (r *RegisterBtctrlType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBtctrlType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBtctrlType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBtctrlType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBtctrlType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBtctrlFieldValidShift = 0
	RegisterBtctrlFieldValidMask  = 0x1
)

// GetValid Descriptor Valid
func (r *RegisterBtctrlType) GetValid() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterBtctrlFieldValidMask) != 0
}

// SetValid Descriptor Valid
func (r *RegisterBtctrlType) SetValid(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterBtctrlFieldValidMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterBtctrlFieldValidMask)
	}
}

type RegisterBtctrlFieldEvoselEnumType uint8

const (
	// RegisterBtctrlFieldEvoselEnumDisable Event generation disabled
	RegisterBtctrlFieldEvoselEnumDisable RegisterBtctrlFieldEvoselEnumType = 0x0

	// RegisterBtctrlFieldEvoselEnumBlock Event strobe when block transfer complete
	RegisterBtctrlFieldEvoselEnumBlock RegisterBtctrlFieldEvoselEnumType = 0x1

	// RegisterBtctrlFieldEvoselEnumBeat Event strobe when beat transfer complete
	RegisterBtctrlFieldEvoselEnumBeat RegisterBtctrlFieldEvoselEnumType = 0x3

	RegisterBtctrlFieldEvoselShift = 1
	RegisterBtctrlFieldEvoselMask  = 0x6
)

// GetEvosel Event Output Selection
func (r *RegisterBtctrlType) GetEvosel() RegisterBtctrlFieldEvoselEnumType {
	return RegisterBtctrlFieldEvoselEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBtctrlFieldEvoselMask) >> RegisterBtctrlFieldEvoselShift)
}

// SetEvosel Event Output Selection
func (r *RegisterBtctrlType) SetEvosel(value RegisterBtctrlFieldEvoselEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBtctrlFieldEvoselMask)|(uint16(value)<<RegisterBtctrlFieldEvoselShift))
}

type RegisterBtctrlFieldBlockactEnumType uint8

const (
	// RegisterBtctrlFieldBlockactEnumNoact Channel will be disabled if it is the last block transfer in the transaction
	RegisterBtctrlFieldBlockactEnumNoact RegisterBtctrlFieldBlockactEnumType = 0x0

	// RegisterBtctrlFieldBlockactEnumInt Channel will be disabled if it is the last block transfer in the transaction and block interrupt
	RegisterBtctrlFieldBlockactEnumInt RegisterBtctrlFieldBlockactEnumType = 0x1

	// RegisterBtctrlFieldBlockactEnumSuspend Channel suspend operation is completed
	RegisterBtctrlFieldBlockactEnumSuspend RegisterBtctrlFieldBlockactEnumType = 0x2

	// RegisterBtctrlFieldBlockactEnumBoth Both channel suspend operation and block interrupt
	RegisterBtctrlFieldBlockactEnumBoth RegisterBtctrlFieldBlockactEnumType = 0x3

	RegisterBtctrlFieldBlockactShift = 3
	RegisterBtctrlFieldBlockactMask  = 0x18
)

// GetBlockact Block Action
func (r *RegisterBtctrlType) GetBlockact() RegisterBtctrlFieldBlockactEnumType {
	return RegisterBtctrlFieldBlockactEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBtctrlFieldBlockactMask) >> RegisterBtctrlFieldBlockactShift)
}

// SetBlockact Block Action
func (r *RegisterBtctrlType) SetBlockact(value RegisterBtctrlFieldBlockactEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBtctrlFieldBlockactMask)|(uint16(value)<<RegisterBtctrlFieldBlockactShift))
}

type RegisterBtctrlFieldBeatsizeEnumType uint8

const (
	// RegisterBtctrlFieldBeatsizeEnumByte 8-bit bus transfer
	RegisterBtctrlFieldBeatsizeEnumByte RegisterBtctrlFieldBeatsizeEnumType = 0x0

	// RegisterBtctrlFieldBeatsizeEnumHword 16-bit bus transfer
	RegisterBtctrlFieldBeatsizeEnumHword RegisterBtctrlFieldBeatsizeEnumType = 0x1

	// RegisterBtctrlFieldBeatsizeEnumWord 32-bit bus transfer
	RegisterBtctrlFieldBeatsizeEnumWord RegisterBtctrlFieldBeatsizeEnumType = 0x2

	RegisterBtctrlFieldBeatsizeShift = 8
	RegisterBtctrlFieldBeatsizeMask  = 0x300
)

// GetBeatsize Beat Size
func (r *RegisterBtctrlType) GetBeatsize() RegisterBtctrlFieldBeatsizeEnumType {
	return RegisterBtctrlFieldBeatsizeEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBtctrlFieldBeatsizeMask) >> RegisterBtctrlFieldBeatsizeShift)
}

// SetBeatsize Beat Size
func (r *RegisterBtctrlType) SetBeatsize(value RegisterBtctrlFieldBeatsizeEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBtctrlFieldBeatsizeMask)|(uint16(value)<<RegisterBtctrlFieldBeatsizeShift))
}

const (
	RegisterBtctrlFieldSrcincShift = 10
	RegisterBtctrlFieldSrcincMask  = 0x400
)

// GetSrcinc Source Address Increment Enable
func (r *RegisterBtctrlType) GetSrcinc() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterBtctrlFieldSrcincMask) != 0
}

// SetSrcinc Source Address Increment Enable
func (r *RegisterBtctrlType) SetSrcinc(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterBtctrlFieldSrcincMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterBtctrlFieldSrcincMask)
	}
}

const (
	RegisterBtctrlFieldDstincShift = 11
	RegisterBtctrlFieldDstincMask  = 0x800
)

// GetDstinc Destination Address Increment Enable
func (r *RegisterBtctrlType) GetDstinc() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterBtctrlFieldDstincMask) != 0
}

// SetDstinc Destination Address Increment Enable
func (r *RegisterBtctrlType) SetDstinc(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterBtctrlFieldDstincMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterBtctrlFieldDstincMask)
	}
}

type RegisterBtctrlFieldStepselEnumType bool

const (
	// RegisterBtctrlFieldStepselEnumDst Step size settings apply to the destination address
	RegisterBtctrlFieldStepselEnumDst RegisterBtctrlFieldStepselEnumType = false

	// RegisterBtctrlFieldStepselEnumSrc Step size settings apply to the source address
	RegisterBtctrlFieldStepselEnumSrc RegisterBtctrlFieldStepselEnumType = true

	RegisterBtctrlFieldStepselShift = 12
	RegisterBtctrlFieldStepselMask  = 0x1000
)

// GetStepsel Step Selection
func (r *RegisterBtctrlType) GetStepsel() RegisterBtctrlFieldStepselEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterBtctrlFieldStepselMask) != 0
}

// SetStepsel Step Selection
func (r *RegisterBtctrlType) SetStepsel(value RegisterBtctrlFieldStepselEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterBtctrlFieldStepselMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterBtctrlFieldStepselMask)
	}
}

type RegisterBtctrlFieldStepsizeEnumType uint8

const (
	// RegisterBtctrlFieldStepsizeEnumX1 Next ADDR = ADDR + (1<<BEATSIZE) * 1
	RegisterBtctrlFieldStepsizeEnumX1 RegisterBtctrlFieldStepsizeEnumType = 0x0

	// RegisterBtctrlFieldStepsizeEnumX2 Next ADDR = ADDR + (1<<BEATSIZE) * 2
	RegisterBtctrlFieldStepsizeEnumX2 RegisterBtctrlFieldStepsizeEnumType = 0x1

	// RegisterBtctrlFieldStepsizeEnumX4 Next ADDR = ADDR + (1<<BEATSIZE) * 4
	RegisterBtctrlFieldStepsizeEnumX4 RegisterBtctrlFieldStepsizeEnumType = 0x2

	// RegisterBtctrlFieldStepsizeEnumX8 Next ADDR = ADDR + (1<<BEATSIZE) * 8
	RegisterBtctrlFieldStepsizeEnumX8 RegisterBtctrlFieldStepsizeEnumType = 0x3

	// RegisterBtctrlFieldStepsizeEnumX16 Next ADDR = ADDR + (1<<BEATSIZE) * 16
	RegisterBtctrlFieldStepsizeEnumX16 RegisterBtctrlFieldStepsizeEnumType = 0x4

	// RegisterBtctrlFieldStepsizeEnumX32 Next ADDR = ADDR + (1<<BEATSIZE) * 32
	RegisterBtctrlFieldStepsizeEnumX32 RegisterBtctrlFieldStepsizeEnumType = 0x5

	// RegisterBtctrlFieldStepsizeEnumX64 Next ADDR = ADDR + (1<<BEATSIZE) * 64
	RegisterBtctrlFieldStepsizeEnumX64 RegisterBtctrlFieldStepsizeEnumType = 0x6

	// RegisterBtctrlFieldStepsizeEnumX128 Next ADDR = ADDR + (1<<BEATSIZE) * 128
	RegisterBtctrlFieldStepsizeEnumX128 RegisterBtctrlFieldStepsizeEnumType = 0x7

	RegisterBtctrlFieldStepsizeShift = 13
	RegisterBtctrlFieldStepsizeMask  = 0xe000
)

// GetStepsize Address Increment Step Size
func (r *RegisterBtctrlType) GetStepsize() RegisterBtctrlFieldStepsizeEnumType {
	return RegisterBtctrlFieldStepsizeEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBtctrlFieldStepsizeMask) >> RegisterBtctrlFieldStepsizeShift)
}

// SetStepsize Address Increment Step Size
func (r *RegisterBtctrlType) SetStepsize(value RegisterBtctrlFieldStepsizeEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBtctrlFieldStepsizeMask)|(uint16(value)<<RegisterBtctrlFieldStepsizeShift))
}

// RegisterBtcntType Block Transfer Count
type RegisterBtcntType uint16

func (r *RegisterBtcntType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBtcntType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBtcntType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBtcntType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBtcntType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBtcntFieldBtcntShift = 0
	RegisterBtcntFieldBtcntMask  = 0xffff
)

// GetBtcnt Block Transfer Count
func (r *RegisterBtcntType) GetBtcnt() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBtcntFieldBtcntMask) >> RegisterBtcntFieldBtcntShift)
}

// SetBtcnt Block Transfer Count
func (r *RegisterBtcntType) SetBtcnt(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBtcntFieldBtcntMask)|(uint16(value)<<RegisterBtcntFieldBtcntShift))
}

// RegisterSrcaddrType Block Transfer Source Address
type RegisterSrcaddrType uint32

func (r *RegisterSrcaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSrcaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSrcaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSrcaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSrcaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSrcaddrFieldSrcaddrShift = 0
	RegisterSrcaddrFieldSrcaddrMask  = 0xffffffff
)

// GetSrcaddr Transfer Source Address
func (r *RegisterSrcaddrType) GetSrcaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSrcaddrFieldSrcaddrMask) >> RegisterSrcaddrFieldSrcaddrShift)
}

// SetSrcaddr Transfer Source Address
func (r *RegisterSrcaddrType) SetSrcaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSrcaddrFieldSrcaddrMask)|(uint32(value)<<RegisterSrcaddrFieldSrcaddrShift))
}

// RegisterDstaddrType Block Transfer Destination Address
type RegisterDstaddrType uint32

func (r *RegisterDstaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDstaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDstaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDstaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDstaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDstaddrFieldDstaddrShift = 0
	RegisterDstaddrFieldDstaddrMask  = 0xffffffff
)

// GetDstaddr Transfer Destination Address
func (r *RegisterDstaddrType) GetDstaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDstaddrFieldDstaddrMask) >> RegisterDstaddrFieldDstaddrShift)
}

// SetDstaddr Transfer Destination Address
func (r *RegisterDstaddrType) SetDstaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDstaddrFieldDstaddrMask)|(uint32(value)<<RegisterDstaddrFieldDstaddrShift))
}

// RegisterDescaddrType Next Descriptor Address
type RegisterDescaddrType uint32

func (r *RegisterDescaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDescaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDescaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDescaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDescaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDescaddrFieldDescaddrShift = 0
	RegisterDescaddrFieldDescaddrMask  = 0xffffffff
)

// GetDescaddr Next Descriptor Address
func (r *RegisterDescaddrType) GetDescaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDescaddrFieldDescaddrMask) >> RegisterDescaddrFieldDescaddrShift)
}

// SetDescaddr Next Descriptor Address
func (r *RegisterDescaddrType) SetDescaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDescaddrFieldDescaddrMask)|(uint32(value)<<RegisterDescaddrFieldDescaddrShift))
}
