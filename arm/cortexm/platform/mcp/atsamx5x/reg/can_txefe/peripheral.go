//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && (atsame54p20a || atsamd51g18a || atsamd51g19a || atsamd51j18a || atsamd51j19a || atsamd51j20a || atsamd51n19a || atsamd51n20a || atsamd51p19a || atsamd51p20a || atsame51g18a || atsame51g19a || atsame51j18a || atsame51j19a || atsame51j20a || atsame51n19a || atsame51n20a || atsame53j18a || atsame53j19a || atsame53j20a || atsame53n19a || atsame53n20a || atsame54n19a || atsame54n20a || atsame54p19a)

package can_txefe

import (
	"volatile"
)

type PeripheralType = _canTxefe

type _canTxefe struct {
	Cantxefe0 RegisterCantxefe0Type
	Cantxefe1 RegisterCantxefe1Type
}

// RegisterCantxefe0Type Tx Event FIFO Element 0
type RegisterCantxefe0Type uint32

func (r *RegisterCantxefe0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCantxefe0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCantxefe0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCantxefe0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCantxefe0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCantxefe0FieldIdShift = 0
	RegisterCantxefe0FieldIdMask  = 0x1fffffff
)

// GetId Identifier
func (r *RegisterCantxefe0Type) GetId() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCantxefe0FieldIdMask) >> RegisterCantxefe0FieldIdShift)
}

// SetId Identifier
func (r *RegisterCantxefe0Type) SetId(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCantxefe0FieldIdMask)|(uint32(value)<<RegisterCantxefe0FieldIdShift))
}

const (
	RegisterCantxefe0FieldRtrShift = 29
	RegisterCantxefe0FieldRtrMask  = 0x20000000
)

// GetRtr Remote Transmission Request
func (r *RegisterCantxefe0Type) GetRtr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCantxefe0FieldRtrMask) != 0
}

// SetRtr Remote Transmission Request
func (r *RegisterCantxefe0Type) SetRtr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCantxefe0FieldRtrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCantxefe0FieldRtrMask)
	}
}

const (
	RegisterCantxefe0FieldXtdShift = 30
	RegisterCantxefe0FieldXtdMask  = 0x40000000
)

// GetXtd Extended Identifier
func (r *RegisterCantxefe0Type) GetXtd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCantxefe0FieldXtdMask) != 0
}

// SetXtd Extended Identifier
func (r *RegisterCantxefe0Type) SetXtd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCantxefe0FieldXtdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCantxefe0FieldXtdMask)
	}
}

const (
	RegisterCantxefe0FieldEsiShift = 31
	RegisterCantxefe0FieldEsiMask  = 0x80000000
)

// GetEsi Error State Indicator
func (r *RegisterCantxefe0Type) GetEsi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCantxefe0FieldEsiMask) != 0
}

// SetEsi Error State Indicator
func (r *RegisterCantxefe0Type) SetEsi(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCantxefe0FieldEsiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCantxefe0FieldEsiMask)
	}
}

// RegisterCantxefe1Type Tx Event FIFO Element 1
type RegisterCantxefe1Type uint32

func (r *RegisterCantxefe1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCantxefe1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCantxefe1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCantxefe1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCantxefe1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCantxefe1FieldTxtsShift = 0
	RegisterCantxefe1FieldTxtsMask  = 0xffff
)

// GetTxts Tx Timestamp
func (r *RegisterCantxefe1Type) GetTxts() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCantxefe1FieldTxtsMask) >> RegisterCantxefe1FieldTxtsShift)
}

// SetTxts Tx Timestamp
func (r *RegisterCantxefe1Type) SetTxts(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCantxefe1FieldTxtsMask)|(uint32(value)<<RegisterCantxefe1FieldTxtsShift))
}

const (
	RegisterCantxefe1FieldDlcShift = 16
	RegisterCantxefe1FieldDlcMask  = 0xf0000
)

// GetDlc Data Length Code
func (r *RegisterCantxefe1Type) GetDlc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCantxefe1FieldDlcMask) >> RegisterCantxefe1FieldDlcShift)
}

// SetDlc Data Length Code
func (r *RegisterCantxefe1Type) SetDlc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCantxefe1FieldDlcMask)|(uint32(value)<<RegisterCantxefe1FieldDlcShift))
}

const (
	RegisterCantxefe1FieldBrsShift = 20
	RegisterCantxefe1FieldBrsMask  = 0x100000
)

// GetBrs Bit Rate Switch
func (r *RegisterCantxefe1Type) GetBrs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCantxefe1FieldBrsMask) != 0
}

// SetBrs Bit Rate Switch
func (r *RegisterCantxefe1Type) SetBrs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCantxefe1FieldBrsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCantxefe1FieldBrsMask)
	}
}

const (
	RegisterCantxefe1FieldFdfShift = 21
	RegisterCantxefe1FieldFdfMask  = 0x200000
)

// GetFdf FD Format
func (r *RegisterCantxefe1Type) GetFdf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCantxefe1FieldFdfMask) != 0
}

// SetFdf FD Format
func (r *RegisterCantxefe1Type) SetFdf(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCantxefe1FieldFdfMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCantxefe1FieldFdfMask)
	}
}

type RegisterCantxefe1FieldEtEnumType uint8

const (
	// RegisterCantxefe1FieldEtEnumTxe Tx event
	RegisterCantxefe1FieldEtEnumTxe RegisterCantxefe1FieldEtEnumType = 0x1

	// RegisterCantxefe1FieldEtEnumTxc Transmission in spite of cancellation
	RegisterCantxefe1FieldEtEnumTxc RegisterCantxefe1FieldEtEnumType = 0x2

	RegisterCantxefe1FieldEtShift = 22
	RegisterCantxefe1FieldEtMask  = 0xc00000
)

// GetEt Event Type
func (r *RegisterCantxefe1Type) GetEt() RegisterCantxefe1FieldEtEnumType {
	return RegisterCantxefe1FieldEtEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCantxefe1FieldEtMask) >> RegisterCantxefe1FieldEtShift)
}

// SetEt Event Type
func (r *RegisterCantxefe1Type) SetEt(value RegisterCantxefe1FieldEtEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCantxefe1FieldEtMask)|(uint32(value)<<RegisterCantxefe1FieldEtShift))
}

const (
	RegisterCantxefe1FieldMmShift = 24
	RegisterCantxefe1FieldMmMask  = 0xff000000
)

// GetMm Message Marker
func (r *RegisterCantxefe1Type) GetMm() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCantxefe1FieldMmMask) >> RegisterCantxefe1FieldMmShift)
}

// SetMm Message Marker
func (r *RegisterCantxefe1Type) SetMm(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCantxefe1FieldMmMask)|(uint32(value)<<RegisterCantxefe1FieldMmShift))
}
