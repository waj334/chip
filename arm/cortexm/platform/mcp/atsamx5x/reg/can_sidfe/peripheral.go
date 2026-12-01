//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && (atsame54p20a || atsamd51g18a || atsamd51g19a || atsamd51j18a || atsamd51j19a || atsamd51j20a || atsamd51n19a || atsamd51n20a || atsamd51p19a || atsamd51p20a || atsame51g18a || atsame51g19a || atsame51j18a || atsame51j19a || atsame51j20a || atsame51n19a || atsame51n20a || atsame53j18a || atsame53j19a || atsame53j20a || atsame53n19a || atsame53n20a || atsame54n19a || atsame54n20a || atsame54p19a)

package can_sidfe

import (
	"volatile"
)

type PeripheralType = _canSidfe

type _canSidfe struct {
	Cansidfe0 RegisterCansidfe0Type
}

// RegisterCansidfe0Type Standard Message ID Filter Element 0
type RegisterCansidfe0Type uint32

func (r *RegisterCansidfe0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCansidfe0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCansidfe0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCansidfe0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCansidfe0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCansidfe0FieldSfid2Shift = 0
	RegisterCansidfe0FieldSfid2Mask  = 0x7ff
)

// GetSfid2 Standard Filter ID 2
func (r *RegisterCansidfe0Type) GetSfid2() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCansidfe0FieldSfid2Mask) >> RegisterCansidfe0FieldSfid2Shift)
}

// SetSfid2 Standard Filter ID 2
func (r *RegisterCansidfe0Type) SetSfid2(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCansidfe0FieldSfid2Mask)|(uint32(value)<<RegisterCansidfe0FieldSfid2Shift))
}

const (
	RegisterCansidfe0FieldSfid1Shift = 16
	RegisterCansidfe0FieldSfid1Mask  = 0x7ff0000
)

// GetSfid1 Standard Filter ID 1
func (r *RegisterCansidfe0Type) GetSfid1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCansidfe0FieldSfid1Mask) >> RegisterCansidfe0FieldSfid1Shift)
}

// SetSfid1 Standard Filter ID 1
func (r *RegisterCansidfe0Type) SetSfid1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCansidfe0FieldSfid1Mask)|(uint32(value)<<RegisterCansidfe0FieldSfid1Shift))
}

type RegisterCansidfe0FieldSfecEnumType uint8

const (
	// RegisterCansidfe0FieldSfecEnumDisable Disable filter element
	RegisterCansidfe0FieldSfecEnumDisable RegisterCansidfe0FieldSfecEnumType = 0x0

	// RegisterCansidfe0FieldSfecEnumStf0m Store in Rx FIFO 0 if filter match
	RegisterCansidfe0FieldSfecEnumStf0m RegisterCansidfe0FieldSfecEnumType = 0x1

	// RegisterCansidfe0FieldSfecEnumStf1m Store in Rx FIFO 1 if filter match
	RegisterCansidfe0FieldSfecEnumStf1m RegisterCansidfe0FieldSfecEnumType = 0x2

	// RegisterCansidfe0FieldSfecEnumReject Reject ID if filter match
	RegisterCansidfe0FieldSfecEnumReject RegisterCansidfe0FieldSfecEnumType = 0x3

	// RegisterCansidfe0FieldSfecEnumPriority Set priority if filter match
	RegisterCansidfe0FieldSfecEnumPriority RegisterCansidfe0FieldSfecEnumType = 0x4

	// RegisterCansidfe0FieldSfecEnumPrif0m Set priority and store in FIFO 0 if filter match
	RegisterCansidfe0FieldSfecEnumPrif0m RegisterCansidfe0FieldSfecEnumType = 0x5

	// RegisterCansidfe0FieldSfecEnumPrif1m Set priority and store in FIFO 1 if filter match
	RegisterCansidfe0FieldSfecEnumPrif1m RegisterCansidfe0FieldSfecEnumType = 0x6

	// RegisterCansidfe0FieldSfecEnumStrxbuf Store into Rx Buffer
	RegisterCansidfe0FieldSfecEnumStrxbuf RegisterCansidfe0FieldSfecEnumType = 0x7

	RegisterCansidfe0FieldSfecShift = 27
	RegisterCansidfe0FieldSfecMask  = 0x38000000
)

// GetSfec Standard Filter Element Configuration
func (r *RegisterCansidfe0Type) GetSfec() RegisterCansidfe0FieldSfecEnumType {
	return RegisterCansidfe0FieldSfecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCansidfe0FieldSfecMask) >> RegisterCansidfe0FieldSfecShift)
}

// SetSfec Standard Filter Element Configuration
func (r *RegisterCansidfe0Type) SetSfec(value RegisterCansidfe0FieldSfecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCansidfe0FieldSfecMask)|(uint32(value)<<RegisterCansidfe0FieldSfecShift))
}

type RegisterCansidfe0FieldSftEnumType uint8

const (
	// RegisterCansidfe0FieldSftEnumRange Range filter from SFID1 to SFID2
	RegisterCansidfe0FieldSftEnumRange RegisterCansidfe0FieldSftEnumType = 0x0

	// RegisterCansidfe0FieldSftEnumDual Dual ID filter for SFID1 or SFID2
	RegisterCansidfe0FieldSftEnumDual RegisterCansidfe0FieldSftEnumType = 0x1

	// RegisterCansidfe0FieldSftEnumClassic Classic filter
	RegisterCansidfe0FieldSftEnumClassic RegisterCansidfe0FieldSftEnumType = 0x2

	RegisterCansidfe0FieldSftShift = 30
	RegisterCansidfe0FieldSftMask  = 0xc0000000
)

// GetSft Standard Filter Type
func (r *RegisterCansidfe0Type) GetSft() RegisterCansidfe0FieldSftEnumType {
	return RegisterCansidfe0FieldSftEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCansidfe0FieldSftMask) >> RegisterCansidfe0FieldSftShift)
}

// SetSft Standard Filter Type
func (r *RegisterCansidfe0Type) SetSft(value RegisterCansidfe0FieldSftEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCansidfe0FieldSftMask)|(uint32(value)<<RegisterCansidfe0FieldSftShift))
}
