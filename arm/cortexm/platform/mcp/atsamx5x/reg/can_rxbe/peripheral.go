//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && (atsame54p20a || atsamd51g18a || atsamd51g19a || atsamd51j18a || atsamd51j19a || atsamd51j20a || atsamd51n19a || atsamd51n20a || atsamd51p19a || atsamd51p20a || atsame51g18a || atsame51g19a || atsame51j18a || atsame51j19a || atsame51j20a || atsame51n19a || atsame51n20a || atsame53j18a || atsame53j19a || atsame53j20a || atsame53n19a || atsame53n20a || atsame54n19a || atsame54n20a || atsame54p19a)

package can_rxbe

import (
	"volatile"
)

type PeripheralType = _canRxbe

type _canRxbe struct {
	Canrxbe0    RegisterCanrxbe0Type
	Canrxbe1    RegisterCanrxbe1Type
	Canrxbedata RegisterCanrxbedataType
}

// RegisterCanrxbe0Type Rx Buffer Element 0
type RegisterCanrxbe0Type uint32

func (r *RegisterCanrxbe0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCanrxbe0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCanrxbe0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCanrxbe0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCanrxbe0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCanrxbe0FieldIdShift = 0
	RegisterCanrxbe0FieldIdMask  = 0x1fffffff
)

// GetId Identifier
func (r *RegisterCanrxbe0Type) GetId() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCanrxbe0FieldIdMask) >> RegisterCanrxbe0FieldIdShift)
}

// SetId Identifier
func (r *RegisterCanrxbe0Type) SetId(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCanrxbe0FieldIdMask)|(uint32(value)<<RegisterCanrxbe0FieldIdShift))
}

const (
	RegisterCanrxbe0FieldRtrShift = 29
	RegisterCanrxbe0FieldRtrMask  = 0x20000000
)

// GetRtr Remote Transmission Request
func (r *RegisterCanrxbe0Type) GetRtr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCanrxbe0FieldRtrMask) != 0
}

// SetRtr Remote Transmission Request
func (r *RegisterCanrxbe0Type) SetRtr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCanrxbe0FieldRtrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCanrxbe0FieldRtrMask)
	}
}

const (
	RegisterCanrxbe0FieldXtdShift = 30
	RegisterCanrxbe0FieldXtdMask  = 0x40000000
)

// GetXtd Extended Identifier
func (r *RegisterCanrxbe0Type) GetXtd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCanrxbe0FieldXtdMask) != 0
}

// SetXtd Extended Identifier
func (r *RegisterCanrxbe0Type) SetXtd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCanrxbe0FieldXtdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCanrxbe0FieldXtdMask)
	}
}

const (
	RegisterCanrxbe0FieldEsiShift = 31
	RegisterCanrxbe0FieldEsiMask  = 0x80000000
)

// GetEsi Error State Indicator
func (r *RegisterCanrxbe0Type) GetEsi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCanrxbe0FieldEsiMask) != 0
}

// SetEsi Error State Indicator
func (r *RegisterCanrxbe0Type) SetEsi(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCanrxbe0FieldEsiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCanrxbe0FieldEsiMask)
	}
}

// RegisterCanrxbe1Type Rx Buffer Element 1
type RegisterCanrxbe1Type uint32

func (r *RegisterCanrxbe1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCanrxbe1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCanrxbe1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCanrxbe1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCanrxbe1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCanrxbe1FieldRxtsShift = 0
	RegisterCanrxbe1FieldRxtsMask  = 0xffff
)

// GetRxts Rx Timestamp
func (r *RegisterCanrxbe1Type) GetRxts() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCanrxbe1FieldRxtsMask) >> RegisterCanrxbe1FieldRxtsShift)
}

// SetRxts Rx Timestamp
func (r *RegisterCanrxbe1Type) SetRxts(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCanrxbe1FieldRxtsMask)|(uint32(value)<<RegisterCanrxbe1FieldRxtsShift))
}

const (
	RegisterCanrxbe1FieldDlcShift = 16
	RegisterCanrxbe1FieldDlcMask  = 0xf0000
)

// GetDlc Data Length Code
func (r *RegisterCanrxbe1Type) GetDlc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCanrxbe1FieldDlcMask) >> RegisterCanrxbe1FieldDlcShift)
}

// SetDlc Data Length Code
func (r *RegisterCanrxbe1Type) SetDlc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCanrxbe1FieldDlcMask)|(uint32(value)<<RegisterCanrxbe1FieldDlcShift))
}

const (
	RegisterCanrxbe1FieldBrsShift = 20
	RegisterCanrxbe1FieldBrsMask  = 0x100000
)

// GetBrs Bit Rate Switch
func (r *RegisterCanrxbe1Type) GetBrs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCanrxbe1FieldBrsMask) != 0
}

// SetBrs Bit Rate Switch
func (r *RegisterCanrxbe1Type) SetBrs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCanrxbe1FieldBrsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCanrxbe1FieldBrsMask)
	}
}

const (
	RegisterCanrxbe1FieldFdfShift = 21
	RegisterCanrxbe1FieldFdfMask  = 0x200000
)

// GetFdf FD Format
func (r *RegisterCanrxbe1Type) GetFdf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCanrxbe1FieldFdfMask) != 0
}

// SetFdf FD Format
func (r *RegisterCanrxbe1Type) SetFdf(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCanrxbe1FieldFdfMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCanrxbe1FieldFdfMask)
	}
}

const (
	RegisterCanrxbe1FieldFidxShift = 24
	RegisterCanrxbe1FieldFidxMask  = 0x7f000000
)

// GetFidx Filter Index
func (r *RegisterCanrxbe1Type) GetFidx() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCanrxbe1FieldFidxMask) >> RegisterCanrxbe1FieldFidxShift)
}

// SetFidx Filter Index
func (r *RegisterCanrxbe1Type) SetFidx(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCanrxbe1FieldFidxMask)|(uint32(value)<<RegisterCanrxbe1FieldFidxShift))
}

const (
	RegisterCanrxbe1FieldAnmfShift = 31
	RegisterCanrxbe1FieldAnmfMask  = 0x80000000
)

// GetAnmf Accepted Non-matching Frame
func (r *RegisterCanrxbe1Type) GetAnmf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCanrxbe1FieldAnmfMask) != 0
}

// SetAnmf Accepted Non-matching Frame
func (r *RegisterCanrxbe1Type) SetAnmf(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCanrxbe1FieldAnmfMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCanrxbe1FieldAnmfMask)
	}
}

// RegisterCanrxbedataType Rx Buffer Element Data
type RegisterCanrxbedataType uint32

func (r *RegisterCanrxbedataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCanrxbedataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCanrxbedataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCanrxbedataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCanrxbedataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCanrxbedataFieldDb0Shift = 0
	RegisterCanrxbedataFieldDb0Mask  = 0xff
)

// GetDb0 Data Byte 0
func (r *RegisterCanrxbedataType) GetDb0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCanrxbedataFieldDb0Mask) >> RegisterCanrxbedataFieldDb0Shift)
}

// SetDb0 Data Byte 0
func (r *RegisterCanrxbedataType) SetDb0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCanrxbedataFieldDb0Mask)|(uint32(value)<<RegisterCanrxbedataFieldDb0Shift))
}

const (
	RegisterCanrxbedataFieldDb1Shift = 8
	RegisterCanrxbedataFieldDb1Mask  = 0xff00
)

// GetDb1 Data Byte 1
func (r *RegisterCanrxbedataType) GetDb1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCanrxbedataFieldDb1Mask) >> RegisterCanrxbedataFieldDb1Shift)
}

// SetDb1 Data Byte 1
func (r *RegisterCanrxbedataType) SetDb1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCanrxbedataFieldDb1Mask)|(uint32(value)<<RegisterCanrxbedataFieldDb1Shift))
}

const (
	RegisterCanrxbedataFieldDb2Shift = 16
	RegisterCanrxbedataFieldDb2Mask  = 0xff0000
)

// GetDb2 Data Byte 2
func (r *RegisterCanrxbedataType) GetDb2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCanrxbedataFieldDb2Mask) >> RegisterCanrxbedataFieldDb2Shift)
}

// SetDb2 Data Byte 2
func (r *RegisterCanrxbedataType) SetDb2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCanrxbedataFieldDb2Mask)|(uint32(value)<<RegisterCanrxbedataFieldDb2Shift))
}

const (
	RegisterCanrxbedataFieldDb3Shift = 24
	RegisterCanrxbedataFieldDb3Mask  = 0xff000000
)

// GetDb3 Data Byte 3
func (r *RegisterCanrxbedataType) GetDb3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCanrxbedataFieldDb3Mask) >> RegisterCanrxbedataFieldDb3Shift)
}

// SetDb3 Data Byte 3
func (r *RegisterCanrxbedataType) SetDb3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCanrxbedataFieldDb3Mask)|(uint32(value)<<RegisterCanrxbedataFieldDb3Shift))
}
