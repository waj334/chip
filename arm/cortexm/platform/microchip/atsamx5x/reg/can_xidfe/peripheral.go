//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && (atsame54p20a || atsamd51g18a || atsamd51g19a || atsamd51j18a || atsamd51j19a || atsamd51j20a || atsamd51n19a || atsamd51n20a || atsamd51p19a || atsamd51p20a || atsame51g18a || atsame51g19a || atsame51j18a || atsame51j19a || atsame51j20a || atsame51n19a || atsame51n20a || atsame53j18a || atsame53j19a || atsame53j20a || atsame53n19a || atsame53n20a || atsame54n19a || atsame54n20a || atsame54p19a)

package can_xidfe

import (
	"volatile"
)

type PeripheralType = _canXidfe

type _canXidfe struct {
	Canxidfe0 RegisterCanxidfe0Type
	Canxidfe1 RegisterCanxidfe1Type
}

// RegisterCanxidfe0Type Extended Message ID Filter Element 0
type RegisterCanxidfe0Type uint32

func (r *RegisterCanxidfe0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCanxidfe0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCanxidfe0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCanxidfe0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCanxidfe0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCanxidfe0FieldEfid1Shift = 0
	RegisterCanxidfe0FieldEfid1Mask  = 0x1fffffff
)

// GetEfid1 Extended Filter ID 1
func (r *RegisterCanxidfe0Type) GetEfid1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCanxidfe0FieldEfid1Mask) >> RegisterCanxidfe0FieldEfid1Shift)
}

// SetEfid1 Extended Filter ID 1
func (r *RegisterCanxidfe0Type) SetEfid1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCanxidfe0FieldEfid1Mask)|(uint32(value)<<RegisterCanxidfe0FieldEfid1Shift))
}

type RegisterCanxidfe0FieldEfecEnumType uint8

const (
	// RegisterCanxidfe0FieldEfecEnumDisable Disable filter element
	RegisterCanxidfe0FieldEfecEnumDisable RegisterCanxidfe0FieldEfecEnumType = 0x0

	// RegisterCanxidfe0FieldEfecEnumStf0m Store in Rx FIFO 0 if filter match
	RegisterCanxidfe0FieldEfecEnumStf0m RegisterCanxidfe0FieldEfecEnumType = 0x1

	// RegisterCanxidfe0FieldEfecEnumStf1m Store in Rx FIFO 1 if filter match
	RegisterCanxidfe0FieldEfecEnumStf1m RegisterCanxidfe0FieldEfecEnumType = 0x2

	// RegisterCanxidfe0FieldEfecEnumReject Reject ID if filter match
	RegisterCanxidfe0FieldEfecEnumReject RegisterCanxidfe0FieldEfecEnumType = 0x3

	// RegisterCanxidfe0FieldEfecEnumPriority Set priority if filter match
	RegisterCanxidfe0FieldEfecEnumPriority RegisterCanxidfe0FieldEfecEnumType = 0x4

	// RegisterCanxidfe0FieldEfecEnumPrif0m Set priority and store in FIFO 0 if filter match
	RegisterCanxidfe0FieldEfecEnumPrif0m RegisterCanxidfe0FieldEfecEnumType = 0x5

	// RegisterCanxidfe0FieldEfecEnumPrif1m Set priority and store in FIFO 1 if filter match
	RegisterCanxidfe0FieldEfecEnumPrif1m RegisterCanxidfe0FieldEfecEnumType = 0x6

	// RegisterCanxidfe0FieldEfecEnumStrxbuf Store into Rx Buffer
	RegisterCanxidfe0FieldEfecEnumStrxbuf RegisterCanxidfe0FieldEfecEnumType = 0x7

	RegisterCanxidfe0FieldEfecShift = 29
	RegisterCanxidfe0FieldEfecMask  = 0xe0000000
)

// GetEfec Extended Filter Element Configuration
func (r *RegisterCanxidfe0Type) GetEfec() RegisterCanxidfe0FieldEfecEnumType {
	return RegisterCanxidfe0FieldEfecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCanxidfe0FieldEfecMask) >> RegisterCanxidfe0FieldEfecShift)
}

// SetEfec Extended Filter Element Configuration
func (r *RegisterCanxidfe0Type) SetEfec(value RegisterCanxidfe0FieldEfecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCanxidfe0FieldEfecMask)|(uint32(value)<<RegisterCanxidfe0FieldEfecShift))
}

// RegisterCanxidfe1Type Extended Message ID Filter Element 1
type RegisterCanxidfe1Type uint32

func (r *RegisterCanxidfe1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCanxidfe1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCanxidfe1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCanxidfe1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCanxidfe1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCanxidfe1FieldEfid2Shift = 0
	RegisterCanxidfe1FieldEfid2Mask  = 0x1fffffff
)

// GetEfid2 Extended Filter ID 2
func (r *RegisterCanxidfe1Type) GetEfid2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCanxidfe1FieldEfid2Mask) >> RegisterCanxidfe1FieldEfid2Shift)
}

// SetEfid2 Extended Filter ID 2
func (r *RegisterCanxidfe1Type) SetEfid2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCanxidfe1FieldEfid2Mask)|(uint32(value)<<RegisterCanxidfe1FieldEfid2Shift))
}

type RegisterCanxidfe1FieldEftEnumType uint8

const (
	// RegisterCanxidfe1FieldEftEnumRangem Range filter from EFID1 to EFID2
	RegisterCanxidfe1FieldEftEnumRangem RegisterCanxidfe1FieldEftEnumType = 0x0

	// RegisterCanxidfe1FieldEftEnumDual Dual ID filter for EFID1 or EFID2
	RegisterCanxidfe1FieldEftEnumDual RegisterCanxidfe1FieldEftEnumType = 0x1

	// RegisterCanxidfe1FieldEftEnumClassic Classic filter
	RegisterCanxidfe1FieldEftEnumClassic RegisterCanxidfe1FieldEftEnumType = 0x2

	// RegisterCanxidfe1FieldEftEnumRange Range filter from EFID1 to EFID2 with no XIDAM mask
	RegisterCanxidfe1FieldEftEnumRange RegisterCanxidfe1FieldEftEnumType = 0x3

	RegisterCanxidfe1FieldEftShift = 30
	RegisterCanxidfe1FieldEftMask  = 0xc0000000
)

// GetEft Extended Filter Type
func (r *RegisterCanxidfe1Type) GetEft() RegisterCanxidfe1FieldEftEnumType {
	return RegisterCanxidfe1FieldEftEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCanxidfe1FieldEftMask) >> RegisterCanxidfe1FieldEftShift)
}

// SetEft Extended Filter Type
func (r *RegisterCanxidfe1Type) SetEft(value RegisterCanxidfe1FieldEftEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCanxidfe1FieldEftMask)|(uint32(value)<<RegisterCanxidfe1FieldEftShift))
}
