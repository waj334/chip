//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && (atsame54p20a || atsamd51g18a || atsamd51g19a || atsamd51j18a || atsamd51j19a || atsamd51j20a || atsamd51n19a || atsamd51n20a || atsamd51p19a || atsamd51p20a || atsame51g18a || atsame51g19a || atsame51j18a || atsame51j19a || atsame51j20a || atsame51n19a || atsame51n20a || atsame53j18a || atsame53j19a || atsame53j20a || atsame53n19a || atsame53n20a || atsame54n19a || atsame54n20a || atsame54p19a)

package can_txbe

import (
	"volatile"
)

type PeripheralType = _canTxbe

type _canTxbe struct {
	Cantxbe0    RegisterCantxbe0Type
	Cantxbe1    RegisterCantxbe1Type
	Cantxbedata RegisterCantxbedataType
}

// RegisterCantxbe0Type Tx Buffer Element 0
type RegisterCantxbe0Type uint32

func (r *RegisterCantxbe0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCantxbe0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCantxbe0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCantxbe0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCantxbe0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCantxbe0FieldIdShift = 0
	RegisterCantxbe0FieldIdMask  = 0x1fffffff
)

// GetId Identifier
func (r *RegisterCantxbe0Type) GetId() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCantxbe0FieldIdMask) >> RegisterCantxbe0FieldIdShift)
}

// SetId Identifier
func (r *RegisterCantxbe0Type) SetId(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCantxbe0FieldIdMask)|(uint32(value)<<RegisterCantxbe0FieldIdShift))
}

const (
	RegisterCantxbe0FieldRtrShift = 29
	RegisterCantxbe0FieldRtrMask  = 0x20000000
)

// GetRtr Remote Transmission Request
func (r *RegisterCantxbe0Type) GetRtr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCantxbe0FieldRtrMask) != 0
}

// SetRtr Remote Transmission Request
func (r *RegisterCantxbe0Type) SetRtr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCantxbe0FieldRtrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCantxbe0FieldRtrMask)
	}
}

const (
	RegisterCantxbe0FieldXtdShift = 30
	RegisterCantxbe0FieldXtdMask  = 0x40000000
)

// GetXtd Extended Identifier
func (r *RegisterCantxbe0Type) GetXtd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCantxbe0FieldXtdMask) != 0
}

// SetXtd Extended Identifier
func (r *RegisterCantxbe0Type) SetXtd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCantxbe0FieldXtdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCantxbe0FieldXtdMask)
	}
}

const (
	RegisterCantxbe0FieldEsiShift = 31
	RegisterCantxbe0FieldEsiMask  = 0x80000000
)

// GetEsi Error State Indicator
func (r *RegisterCantxbe0Type) GetEsi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCantxbe0FieldEsiMask) != 0
}

// SetEsi Error State Indicator
func (r *RegisterCantxbe0Type) SetEsi(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCantxbe0FieldEsiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCantxbe0FieldEsiMask)
	}
}

// RegisterCantxbe1Type Tx Buffer Element 1
type RegisterCantxbe1Type uint32

func (r *RegisterCantxbe1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCantxbe1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCantxbe1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCantxbe1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCantxbe1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCantxbe1FieldDlcShift = 16
	RegisterCantxbe1FieldDlcMask  = 0xf0000
)

// GetDlc Data Length Code
func (r *RegisterCantxbe1Type) GetDlc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCantxbe1FieldDlcMask) >> RegisterCantxbe1FieldDlcShift)
}

// SetDlc Data Length Code
func (r *RegisterCantxbe1Type) SetDlc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCantxbe1FieldDlcMask)|(uint32(value)<<RegisterCantxbe1FieldDlcShift))
}

const (
	RegisterCantxbe1FieldBrsShift = 20
	RegisterCantxbe1FieldBrsMask  = 0x100000
)

// GetBrs Bit Rate Switch
func (r *RegisterCantxbe1Type) GetBrs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCantxbe1FieldBrsMask) != 0
}

// SetBrs Bit Rate Switch
func (r *RegisterCantxbe1Type) SetBrs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCantxbe1FieldBrsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCantxbe1FieldBrsMask)
	}
}

const (
	RegisterCantxbe1FieldFdfShift = 21
	RegisterCantxbe1FieldFdfMask  = 0x200000
)

// GetFdf FD Format
func (r *RegisterCantxbe1Type) GetFdf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCantxbe1FieldFdfMask) != 0
}

// SetFdf FD Format
func (r *RegisterCantxbe1Type) SetFdf(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCantxbe1FieldFdfMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCantxbe1FieldFdfMask)
	}
}

const (
	RegisterCantxbe1FieldEfcShift = 23
	RegisterCantxbe1FieldEfcMask  = 0x800000
)

// GetEfc Event FIFO Control
func (r *RegisterCantxbe1Type) GetEfc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCantxbe1FieldEfcMask) != 0
}

// SetEfc Event FIFO Control
func (r *RegisterCantxbe1Type) SetEfc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCantxbe1FieldEfcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCantxbe1FieldEfcMask)
	}
}

const (
	RegisterCantxbe1FieldMmShift = 24
	RegisterCantxbe1FieldMmMask  = 0xff000000
)

// GetMm Message Marker
func (r *RegisterCantxbe1Type) GetMm() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCantxbe1FieldMmMask) >> RegisterCantxbe1FieldMmShift)
}

// SetMm Message Marker
func (r *RegisterCantxbe1Type) SetMm(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCantxbe1FieldMmMask)|(uint32(value)<<RegisterCantxbe1FieldMmShift))
}

// RegisterCantxbedataType Tx Buffer Element Data
type RegisterCantxbedataType uint32

func (r *RegisterCantxbedataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCantxbedataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCantxbedataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCantxbedataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCantxbedataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCantxbedataFieldDb0Shift = 0
	RegisterCantxbedataFieldDb0Mask  = 0xff
)

// GetDb0 Data Byte 0
func (r *RegisterCantxbedataType) GetDb0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCantxbedataFieldDb0Mask) >> RegisterCantxbedataFieldDb0Shift)
}

// SetDb0 Data Byte 0
func (r *RegisterCantxbedataType) SetDb0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCantxbedataFieldDb0Mask)|(uint32(value)<<RegisterCantxbedataFieldDb0Shift))
}

const (
	RegisterCantxbedataFieldDb1Shift = 8
	RegisterCantxbedataFieldDb1Mask  = 0xff00
)

// GetDb1 Data Byte 1
func (r *RegisterCantxbedataType) GetDb1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCantxbedataFieldDb1Mask) >> RegisterCantxbedataFieldDb1Shift)
}

// SetDb1 Data Byte 1
func (r *RegisterCantxbedataType) SetDb1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCantxbedataFieldDb1Mask)|(uint32(value)<<RegisterCantxbedataFieldDb1Shift))
}

const (
	RegisterCantxbedataFieldDb2Shift = 16
	RegisterCantxbedataFieldDb2Mask  = 0xff0000
)

// GetDb2 Data Byte 2
func (r *RegisterCantxbedataType) GetDb2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCantxbedataFieldDb2Mask) >> RegisterCantxbedataFieldDb2Shift)
}

// SetDb2 Data Byte 2
func (r *RegisterCantxbedataType) SetDb2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCantxbedataFieldDb2Mask)|(uint32(value)<<RegisterCantxbedataFieldDb2Shift))
}

const (
	RegisterCantxbedataFieldDb3Shift = 24
	RegisterCantxbedataFieldDb3Mask  = 0xff000000
)

// GetDb3 Data Byte 3
func (r *RegisterCantxbedataType) GetDb3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCantxbedataFieldDb3Mask) >> RegisterCantxbedataFieldDb3Shift)
}

// SetDb3 Data Byte 3
func (r *RegisterCantxbedataType) SetDb3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCantxbedataFieldDb3Mask)|(uint32(value)<<RegisterCantxbedataFieldDb3Shift))
}
