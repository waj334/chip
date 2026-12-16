//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package dmamux

import (
	"unsafe"
	"volatile"
)

var (
	Dmamux = (*_dmamux)(unsafe.Pointer(uintptr(0x400ec000)))
)

type _dmamux struct {
	Chcfg [32]RegisterChcfgType
}

// RegisterChcfgType Channel 0 Configuration Register
type RegisterChcfgType uint32

func (r *RegisterChcfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterChcfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterChcfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterChcfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterChcfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterChcfgFieldSourceShift = 0
	RegisterChcfgFieldSourceMask  = 0x7f
)

// GetSource DMA Channel Source (Slot Number)
func (r *RegisterChcfgType) GetSource() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterChcfgFieldSourceMask) >> RegisterChcfgFieldSourceShift)
}

// SetSource DMA Channel Source (Slot Number)
func (r *RegisterChcfgType) SetSource(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChcfgFieldSourceMask)|(uint32(value)<<RegisterChcfgFieldSourceShift))
}

type RegisterChcfgFieldA_onEnumType bool

const (
	// RegisterChcfgFieldAonEnumA_on_0 DMA Channel Always ON function is disabled
	RegisterChcfgFieldAonEnumA_on_0 RegisterChcfgFieldA_onEnumType = false

	// RegisterChcfgFieldAonEnumA_on_1 DMA Channel Always ON function is enabled
	RegisterChcfgFieldAonEnumA_on_1 RegisterChcfgFieldA_onEnumType = true

	RegisterChcfgFieldAonShift = 29
	RegisterChcfgFieldAonMask  = 0x20000000
)

// GetAon DMA Channel Always Enable
func (r *RegisterChcfgType) GetAon() RegisterChcfgFieldA_onEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChcfgFieldAonMask) != 0
}

// SetAon DMA Channel Always Enable
func (r *RegisterChcfgType) SetAon(value RegisterChcfgFieldA_onEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChcfgFieldAonMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChcfgFieldAonMask)
	}
}

type RegisterChcfgFieldTrigEnumType bool

const (
	// RegisterChcfgFieldTrigEnumTrig_0 Triggering is disabled. If triggering is disabled and ENBL is set, the DMA Channel will simply route the specified source to the DMA channel. (Normal mode)
	RegisterChcfgFieldTrigEnumTrig_0 RegisterChcfgFieldTrigEnumType = false

	// RegisterChcfgFieldTrigEnumTrig_1 Triggering is enabled. If triggering is enabled and ENBL is set, the DMA_CH_MUX is in Periodic Trigger mode.
	RegisterChcfgFieldTrigEnumTrig_1 RegisterChcfgFieldTrigEnumType = true

	RegisterChcfgFieldTrigShift = 30
	RegisterChcfgFieldTrigMask  = 0x40000000
)

// GetTrig DMA Channel Trigger Enable
func (r *RegisterChcfgType) GetTrig() RegisterChcfgFieldTrigEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChcfgFieldTrigMask) != 0
}

// SetTrig DMA Channel Trigger Enable
func (r *RegisterChcfgType) SetTrig(value RegisterChcfgFieldTrigEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChcfgFieldTrigMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChcfgFieldTrigMask)
	}
}

type RegisterChcfgFieldEnblEnumType bool

const (
	// RegisterChcfgFieldEnblEnumEnbl_0 DMA Mux channel is disabled
	RegisterChcfgFieldEnblEnumEnbl_0 RegisterChcfgFieldEnblEnumType = false

	// RegisterChcfgFieldEnblEnumEnbl_1 DMA Mux channel is enabled
	RegisterChcfgFieldEnblEnumEnbl_1 RegisterChcfgFieldEnblEnumType = true

	RegisterChcfgFieldEnblShift = 31
	RegisterChcfgFieldEnblMask  = 0x80000000
)

// GetEnbl DMA Mux Channel Enable
func (r *RegisterChcfgType) GetEnbl() RegisterChcfgFieldEnblEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChcfgFieldEnblMask) != 0
}

// SetEnbl DMA Mux Channel Enable
func (r *RegisterChcfgType) SetEnbl(value RegisterChcfgFieldEnblEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChcfgFieldEnblMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChcfgFieldEnblMask)
	}
}
