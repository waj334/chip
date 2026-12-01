//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && (atsame54p20a || atsamd51g18a || atsamd51g19a || atsamd51j18a || atsamd51j19a || atsamd51j20a || atsamd51n19a || atsamd51n20a || atsamd51p19a || atsamd51p20a || atsame51g18a || atsame51g19a || atsame51j18a || atsame51j19a || atsame51j20a || atsame51n19a || atsame51n20a || atsame53j18a || atsame53j19a || atsame53j20a || atsame53n19a || atsame53n20a || atsame54n19a || atsame54n20a || atsame54p19a)

package can_rxf0e

import (
	"volatile"
)

type PeripheralType = _canRxf0e

type _canRxf0e struct {
	Canrxf0e0    RegisterCanrxf0e0Type
	Canrxf0e1    RegisterCanrxf0e1Type
	Canrxf0edata RegisterCanrxf0edataType
}

// RegisterCanrxf0e0Type Rx FIFO 0 Element 0
type RegisterCanrxf0e0Type uint32

func (r *RegisterCanrxf0e0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCanrxf0e0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCanrxf0e0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCanrxf0e0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCanrxf0e0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCanrxf0e0FieldIdShift = 0
	RegisterCanrxf0e0FieldIdMask  = 0x1fffffff
)

// GetId Identifier
func (r *RegisterCanrxf0e0Type) GetId() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCanrxf0e0FieldIdMask) >> RegisterCanrxf0e0FieldIdShift)
}

// SetId Identifier
func (r *RegisterCanrxf0e0Type) SetId(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCanrxf0e0FieldIdMask)|(uint32(value)<<RegisterCanrxf0e0FieldIdShift))
}

const (
	RegisterCanrxf0e0FieldRtrShift = 29
	RegisterCanrxf0e0FieldRtrMask  = 0x20000000
)

// GetRtr Remote Transmission Request
func (r *RegisterCanrxf0e0Type) GetRtr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCanrxf0e0FieldRtrMask) != 0
}

// SetRtr Remote Transmission Request
func (r *RegisterCanrxf0e0Type) SetRtr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCanrxf0e0FieldRtrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCanrxf0e0FieldRtrMask)
	}
}

const (
	RegisterCanrxf0e0FieldXtdShift = 30
	RegisterCanrxf0e0FieldXtdMask  = 0x40000000
)

// GetXtd Extended Identifier
func (r *RegisterCanrxf0e0Type) GetXtd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCanrxf0e0FieldXtdMask) != 0
}

// SetXtd Extended Identifier
func (r *RegisterCanrxf0e0Type) SetXtd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCanrxf0e0FieldXtdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCanrxf0e0FieldXtdMask)
	}
}

const (
	RegisterCanrxf0e0FieldEsiShift = 31
	RegisterCanrxf0e0FieldEsiMask  = 0x80000000
)

// GetEsi Error State Indicator
func (r *RegisterCanrxf0e0Type) GetEsi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCanrxf0e0FieldEsiMask) != 0
}

// SetEsi Error State Indicator
func (r *RegisterCanrxf0e0Type) SetEsi(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCanrxf0e0FieldEsiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCanrxf0e0FieldEsiMask)
	}
}

// RegisterCanrxf0e1Type Rx FIFO 0 Element 1
type RegisterCanrxf0e1Type uint32

func (r *RegisterCanrxf0e1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCanrxf0e1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCanrxf0e1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCanrxf0e1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCanrxf0e1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCanrxf0e1FieldRxtsShift = 0
	RegisterCanrxf0e1FieldRxtsMask  = 0xffff
)

// GetRxts Rx Timestamp
func (r *RegisterCanrxf0e1Type) GetRxts() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCanrxf0e1FieldRxtsMask) >> RegisterCanrxf0e1FieldRxtsShift)
}

// SetRxts Rx Timestamp
func (r *RegisterCanrxf0e1Type) SetRxts(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCanrxf0e1FieldRxtsMask)|(uint32(value)<<RegisterCanrxf0e1FieldRxtsShift))
}

const (
	RegisterCanrxf0e1FieldDlcShift = 16
	RegisterCanrxf0e1FieldDlcMask  = 0xf0000
)

// GetDlc Data Length Code
func (r *RegisterCanrxf0e1Type) GetDlc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCanrxf0e1FieldDlcMask) >> RegisterCanrxf0e1FieldDlcShift)
}

// SetDlc Data Length Code
func (r *RegisterCanrxf0e1Type) SetDlc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCanrxf0e1FieldDlcMask)|(uint32(value)<<RegisterCanrxf0e1FieldDlcShift))
}

const (
	RegisterCanrxf0e1FieldBrsShift = 20
	RegisterCanrxf0e1FieldBrsMask  = 0x100000
)

// GetBrs Bit Rate Switch
func (r *RegisterCanrxf0e1Type) GetBrs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCanrxf0e1FieldBrsMask) != 0
}

// SetBrs Bit Rate Switch
func (r *RegisterCanrxf0e1Type) SetBrs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCanrxf0e1FieldBrsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCanrxf0e1FieldBrsMask)
	}
}

const (
	RegisterCanrxf0e1FieldFdfShift = 21
	RegisterCanrxf0e1FieldFdfMask  = 0x200000
)

// GetFdf FD Format
func (r *RegisterCanrxf0e1Type) GetFdf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCanrxf0e1FieldFdfMask) != 0
}

// SetFdf FD Format
func (r *RegisterCanrxf0e1Type) SetFdf(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCanrxf0e1FieldFdfMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCanrxf0e1FieldFdfMask)
	}
}

const (
	RegisterCanrxf0e1FieldFidxShift = 24
	RegisterCanrxf0e1FieldFidxMask  = 0x7f000000
)

// GetFidx Filter Index
func (r *RegisterCanrxf0e1Type) GetFidx() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCanrxf0e1FieldFidxMask) >> RegisterCanrxf0e1FieldFidxShift)
}

// SetFidx Filter Index
func (r *RegisterCanrxf0e1Type) SetFidx(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCanrxf0e1FieldFidxMask)|(uint32(value)<<RegisterCanrxf0e1FieldFidxShift))
}

const (
	RegisterCanrxf0e1FieldAnmfShift = 31
	RegisterCanrxf0e1FieldAnmfMask  = 0x80000000
)

// GetAnmf Accepted Non-matching Frame
func (r *RegisterCanrxf0e1Type) GetAnmf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCanrxf0e1FieldAnmfMask) != 0
}

// SetAnmf Accepted Non-matching Frame
func (r *RegisterCanrxf0e1Type) SetAnmf(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCanrxf0e1FieldAnmfMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCanrxf0e1FieldAnmfMask)
	}
}

// RegisterCanrxf0edataType Rx FIFO 0 Element Data
type RegisterCanrxf0edataType uint32

func (r *RegisterCanrxf0edataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCanrxf0edataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCanrxf0edataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCanrxf0edataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCanrxf0edataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCanrxf0edataFieldDb0Shift = 0
	RegisterCanrxf0edataFieldDb0Mask  = 0xff
)

// GetDb0 Data Byte 0
func (r *RegisterCanrxf0edataType) GetDb0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCanrxf0edataFieldDb0Mask) >> RegisterCanrxf0edataFieldDb0Shift)
}

// SetDb0 Data Byte 0
func (r *RegisterCanrxf0edataType) SetDb0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCanrxf0edataFieldDb0Mask)|(uint32(value)<<RegisterCanrxf0edataFieldDb0Shift))
}

const (
	RegisterCanrxf0edataFieldDb1Shift = 8
	RegisterCanrxf0edataFieldDb1Mask  = 0xff00
)

// GetDb1 Data Byte 1
func (r *RegisterCanrxf0edataType) GetDb1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCanrxf0edataFieldDb1Mask) >> RegisterCanrxf0edataFieldDb1Shift)
}

// SetDb1 Data Byte 1
func (r *RegisterCanrxf0edataType) SetDb1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCanrxf0edataFieldDb1Mask)|(uint32(value)<<RegisterCanrxf0edataFieldDb1Shift))
}

const (
	RegisterCanrxf0edataFieldDb2Shift = 16
	RegisterCanrxf0edataFieldDb2Mask  = 0xff0000
)

// GetDb2 Data Byte 2
func (r *RegisterCanrxf0edataType) GetDb2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCanrxf0edataFieldDb2Mask) >> RegisterCanrxf0edataFieldDb2Shift)
}

// SetDb2 Data Byte 2
func (r *RegisterCanrxf0edataType) SetDb2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCanrxf0edataFieldDb2Mask)|(uint32(value)<<RegisterCanrxf0edataFieldDb2Shift))
}

const (
	RegisterCanrxf0edataFieldDb3Shift = 24
	RegisterCanrxf0edataFieldDb3Mask  = 0xff000000
)

// GetDb3 Data Byte 3
func (r *RegisterCanrxf0edataType) GetDb3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCanrxf0edataFieldDb3Mask) >> RegisterCanrxf0edataFieldDb3Shift)
}

// SetDb3 Data Byte 3
func (r *RegisterCanrxf0edataType) SetDb3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCanrxf0edataFieldDb3Mask)|(uint32(value)<<RegisterCanrxf0edataFieldDb3Shift))
}
