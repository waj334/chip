//go:build xtensa && lx6 && atomics && (esp32 || esp32qemu)

package hinf

import (
	"unsafe"
	"volatile"
)

var (
	Hinf = (*_hinf)(unsafe.Pointer(uintptr(0x3ff4b000)))
)

type _hinf struct {
	Cfgdata0  RegisterCfgdata0Type
	Cfgdata1  RegisterCfgdata1Type
	_         [20]byte
	Cfgdata7  RegisterCfgdata7Type
	Cisconf0  RegisterCisconf0Type
	Cisconf1  RegisterCisconf1Type
	Cisconf2  RegisterCisconf2Type
	Cisconf3  RegisterCisconf3Type
	Cisconf4  RegisterCisconf4Type
	Cisconf5  RegisterCisconf5Type
	Cisconf6  RegisterCisconf6Type
	Cisconf7  RegisterCisconf7Type
	Cfgdata16 RegisterCfgdata16Type
	_         [184]byte
	Date      RegisterDateType
}

type RegisterCfgdata0Type uint32

func (r *RegisterCfgdata0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCfgdata0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCfgdata0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCfgdata0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCfgdata0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCfgdata0FieldUseridfn1Shift = 0
	RegisterCfgdata0FieldUseridfn1Mask  = 0xffff
)

func (r *RegisterCfgdata0Type) GetUseridfn1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCfgdata0FieldUseridfn1Mask) >> RegisterCfgdata0FieldUseridfn1Shift)
}

func (r *RegisterCfgdata0Type) SetUseridfn1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCfgdata0FieldUseridfn1Mask)|(uint32(value)<<RegisterCfgdata0FieldUseridfn1Shift))
}

const (
	RegisterCfgdata0FieldDeviceidfn1Shift = 16
	RegisterCfgdata0FieldDeviceidfn1Mask  = 0xffff0000
)

func (r *RegisterCfgdata0Type) GetDeviceidfn1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCfgdata0FieldDeviceidfn1Mask) >> RegisterCfgdata0FieldDeviceidfn1Shift)
}

func (r *RegisterCfgdata0Type) SetDeviceidfn1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCfgdata0FieldDeviceidfn1Mask)|(uint32(value)<<RegisterCfgdata0FieldDeviceidfn1Shift))
}

type RegisterCfgdata1Type uint32

func (r *RegisterCfgdata1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCfgdata1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCfgdata1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCfgdata1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCfgdata1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCfgdata1FieldSdioenableShift = 0
	RegisterCfgdata1FieldSdioenableMask  = 0x1
)

func (r *RegisterCfgdata1Type) GetSdioenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfgdata1FieldSdioenableMask) != 0
}

func (r *RegisterCfgdata1Type) SetSdioenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCfgdata1FieldSdioenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCfgdata1FieldSdioenableMask)
	}
}

const (
	RegisterCfgdata1FieldSdioioready1Shift = 1
	RegisterCfgdata1FieldSdioioready1Mask  = 0x2
)

func (r *RegisterCfgdata1Type) GetSdioioready1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfgdata1FieldSdioioready1Mask) != 0
}

func (r *RegisterCfgdata1Type) SetSdioioready1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCfgdata1FieldSdioioready1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCfgdata1FieldSdioioready1Mask)
	}
}

const (
	RegisterCfgdata1FieldHighspeedenableShift = 2
	RegisterCfgdata1FieldHighspeedenableMask  = 0x4
)

func (r *RegisterCfgdata1Type) GetHighspeedenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfgdata1FieldHighspeedenableMask) != 0
}

func (r *RegisterCfgdata1Type) SetHighspeedenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCfgdata1FieldHighspeedenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCfgdata1FieldHighspeedenableMask)
	}
}

const (
	RegisterCfgdata1FieldHighspeedmodeShift = 3
	RegisterCfgdata1FieldHighspeedmodeMask  = 0x8
)

func (r *RegisterCfgdata1Type) GetHighspeedmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfgdata1FieldHighspeedmodeMask) != 0
}

const (
	RegisterCfgdata1FieldSdiocdenableShift = 4
	RegisterCfgdata1FieldSdiocdenableMask  = 0x10
)

func (r *RegisterCfgdata1Type) GetSdiocdenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfgdata1FieldSdiocdenableMask) != 0
}

func (r *RegisterCfgdata1Type) SetSdiocdenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCfgdata1FieldSdiocdenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCfgdata1FieldSdiocdenableMask)
	}
}

const (
	RegisterCfgdata1FieldSdioioready2Shift = 5
	RegisterCfgdata1FieldSdioioready2Mask  = 0x20
)

func (r *RegisterCfgdata1Type) GetSdioioready2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfgdata1FieldSdioioready2Mask) != 0
}

func (r *RegisterCfgdata1Type) SetSdioioready2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCfgdata1FieldSdioioready2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCfgdata1FieldSdioioready2Mask)
	}
}

const (
	RegisterCfgdata1FieldSdiointmaskShift = 6
	RegisterCfgdata1FieldSdiointmaskMask  = 0x40
)

func (r *RegisterCfgdata1Type) GetSdiointmask() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfgdata1FieldSdiointmaskMask) != 0
}

func (r *RegisterCfgdata1Type) SetSdiointmask(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCfgdata1FieldSdiointmaskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCfgdata1FieldSdiointmaskMask)
	}
}

const (
	RegisterCfgdata1FieldIoenable2Shift = 7
	RegisterCfgdata1FieldIoenable2Mask  = 0x80
)

func (r *RegisterCfgdata1Type) GetIoenable2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfgdata1FieldIoenable2Mask) != 0
}

const (
	RegisterCfgdata1FieldCddisableShift = 8
	RegisterCfgdata1FieldCddisableMask  = 0x100
)

func (r *RegisterCfgdata1Type) GetCddisable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfgdata1FieldCddisableMask) != 0
}

const (
	RegisterCfgdata1FieldFunc1epsShift = 9
	RegisterCfgdata1FieldFunc1epsMask  = 0x200
)

func (r *RegisterCfgdata1Type) GetFunc1eps() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfgdata1FieldFunc1epsMask) != 0
}

const (
	RegisterCfgdata1FieldEmpShift = 10
	RegisterCfgdata1FieldEmpMask  = 0x400
)

func (r *RegisterCfgdata1Type) GetEmp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfgdata1FieldEmpMask) != 0
}

const (
	RegisterCfgdata1FieldIoenable1Shift = 11
	RegisterCfgdata1FieldIoenable1Mask  = 0x800
)

func (r *RegisterCfgdata1Type) GetIoenable1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfgdata1FieldIoenable1Mask) != 0
}

const (
	RegisterCfgdata1FieldSdio20conf0Shift = 12
	RegisterCfgdata1FieldSdio20conf0Mask  = 0xf000
)

func (r *RegisterCfgdata1Type) GetSdio20conf0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCfgdata1FieldSdio20conf0Mask) >> RegisterCfgdata1FieldSdio20conf0Shift)
}

func (r *RegisterCfgdata1Type) SetSdio20conf0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCfgdata1FieldSdio20conf0Mask)|(uint32(value)<<RegisterCfgdata1FieldSdio20conf0Shift))
}

const (
	RegisterCfgdata1FieldSdioverShift = 16
	RegisterCfgdata1FieldSdioverMask  = 0xfff0000
)

func (r *RegisterCfgdata1Type) GetSdiover() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCfgdata1FieldSdioverMask) >> RegisterCfgdata1FieldSdioverShift)
}

func (r *RegisterCfgdata1Type) SetSdiover(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCfgdata1FieldSdioverMask)|(uint32(value)<<RegisterCfgdata1FieldSdioverShift))
}

const (
	RegisterCfgdata1FieldFunc2epsShift = 28
	RegisterCfgdata1FieldFunc2epsMask  = 0x10000000
)

func (r *RegisterCfgdata1Type) GetFunc2eps() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfgdata1FieldFunc2epsMask) != 0
}

const (
	RegisterCfgdata1FieldSdio20conf1Shift = 29
	RegisterCfgdata1FieldSdio20conf1Mask  = 0xe0000000
)

func (r *RegisterCfgdata1Type) GetSdio20conf1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCfgdata1FieldSdio20conf1Mask) >> RegisterCfgdata1FieldSdio20conf1Shift)
}

func (r *RegisterCfgdata1Type) SetSdio20conf1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCfgdata1FieldSdio20conf1Mask)|(uint32(value)<<RegisterCfgdata1FieldSdio20conf1Shift))
}

type RegisterCfgdata7Type uint32

func (r *RegisterCfgdata7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCfgdata7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCfgdata7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCfgdata7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCfgdata7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCfgdata7FieldPinstateShift = 0
	RegisterCfgdata7FieldPinstateMask  = 0xff
)

func (r *RegisterCfgdata7Type) GetPinstate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCfgdata7FieldPinstateMask) >> RegisterCfgdata7FieldPinstateShift)
}

func (r *RegisterCfgdata7Type) SetPinstate(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCfgdata7FieldPinstateMask)|(uint32(value)<<RegisterCfgdata7FieldPinstateShift))
}

const (
	RegisterCfgdata7FieldChipstateShift = 8
	RegisterCfgdata7FieldChipstateMask  = 0xff00
)

func (r *RegisterCfgdata7Type) GetChipstate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCfgdata7FieldChipstateMask) >> RegisterCfgdata7FieldChipstateShift)
}

func (r *RegisterCfgdata7Type) SetChipstate(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCfgdata7FieldChipstateMask)|(uint32(value)<<RegisterCfgdata7FieldChipstateShift))
}

const (
	RegisterCfgdata7FieldSdiorstShift = 16
	RegisterCfgdata7FieldSdiorstMask  = 0x10000
)

func (r *RegisterCfgdata7Type) GetSdiorst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfgdata7FieldSdiorstMask) != 0
}

func (r *RegisterCfgdata7Type) SetSdiorst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCfgdata7FieldSdiorstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCfgdata7FieldSdiorstMask)
	}
}

const (
	RegisterCfgdata7FieldSdioioready0Shift = 17
	RegisterCfgdata7FieldSdioioready0Mask  = 0x20000
)

func (r *RegisterCfgdata7Type) GetSdioioready0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfgdata7FieldSdioioready0Mask) != 0
}

func (r *RegisterCfgdata7Type) SetSdioioready0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCfgdata7FieldSdioioready0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCfgdata7FieldSdioioready0Mask)
	}
}

type RegisterCisconf0Type uint32

func (r *RegisterCisconf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCisconf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCisconf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCisconf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCisconf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCisconf0FieldCisconfw0Shift = 0
	RegisterCisconf0FieldCisconfw0Mask  = 0xffffffff
)

func (r *RegisterCisconf0Type) GetCisconfw0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCisconf0FieldCisconfw0Mask) >> RegisterCisconf0FieldCisconfw0Shift)
}

func (r *RegisterCisconf0Type) SetCisconfw0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCisconf0FieldCisconfw0Mask)|(uint32(value)<<RegisterCisconf0FieldCisconfw0Shift))
}

type RegisterCisconf1Type uint32

func (r *RegisterCisconf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCisconf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCisconf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCisconf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCisconf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCisconf1FieldCisconfw1Shift = 0
	RegisterCisconf1FieldCisconfw1Mask  = 0xffffffff
)

func (r *RegisterCisconf1Type) GetCisconfw1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCisconf1FieldCisconfw1Mask) >> RegisterCisconf1FieldCisconfw1Shift)
}

func (r *RegisterCisconf1Type) SetCisconfw1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCisconf1FieldCisconfw1Mask)|(uint32(value)<<RegisterCisconf1FieldCisconfw1Shift))
}

type RegisterCisconf2Type uint32

func (r *RegisterCisconf2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCisconf2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCisconf2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCisconf2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCisconf2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCisconf2FieldCisconfw2Shift = 0
	RegisterCisconf2FieldCisconfw2Mask  = 0xffffffff
)

func (r *RegisterCisconf2Type) GetCisconfw2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCisconf2FieldCisconfw2Mask) >> RegisterCisconf2FieldCisconfw2Shift)
}

func (r *RegisterCisconf2Type) SetCisconfw2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCisconf2FieldCisconfw2Mask)|(uint32(value)<<RegisterCisconf2FieldCisconfw2Shift))
}

type RegisterCisconf3Type uint32

func (r *RegisterCisconf3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCisconf3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCisconf3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCisconf3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCisconf3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCisconf3FieldCisconfw3Shift = 0
	RegisterCisconf3FieldCisconfw3Mask  = 0xffffffff
)

func (r *RegisterCisconf3Type) GetCisconfw3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCisconf3FieldCisconfw3Mask) >> RegisterCisconf3FieldCisconfw3Shift)
}

func (r *RegisterCisconf3Type) SetCisconfw3(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCisconf3FieldCisconfw3Mask)|(uint32(value)<<RegisterCisconf3FieldCisconfw3Shift))
}

type RegisterCisconf4Type uint32

func (r *RegisterCisconf4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCisconf4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCisconf4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCisconf4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCisconf4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCisconf4FieldCisconfw4Shift = 0
	RegisterCisconf4FieldCisconfw4Mask  = 0xffffffff
)

func (r *RegisterCisconf4Type) GetCisconfw4() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCisconf4FieldCisconfw4Mask) >> RegisterCisconf4FieldCisconfw4Shift)
}

func (r *RegisterCisconf4Type) SetCisconfw4(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCisconf4FieldCisconfw4Mask)|(uint32(value)<<RegisterCisconf4FieldCisconfw4Shift))
}

type RegisterCisconf5Type uint32

func (r *RegisterCisconf5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCisconf5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCisconf5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCisconf5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCisconf5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCisconf5FieldCisconfw5Shift = 0
	RegisterCisconf5FieldCisconfw5Mask  = 0xffffffff
)

func (r *RegisterCisconf5Type) GetCisconfw5() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCisconf5FieldCisconfw5Mask) >> RegisterCisconf5FieldCisconfw5Shift)
}

func (r *RegisterCisconf5Type) SetCisconfw5(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCisconf5FieldCisconfw5Mask)|(uint32(value)<<RegisterCisconf5FieldCisconfw5Shift))
}

type RegisterCisconf6Type uint32

func (r *RegisterCisconf6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCisconf6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCisconf6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCisconf6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCisconf6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCisconf6FieldCisconfw6Shift = 0
	RegisterCisconf6FieldCisconfw6Mask  = 0xffffffff
)

func (r *RegisterCisconf6Type) GetCisconfw6() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCisconf6FieldCisconfw6Mask) >> RegisterCisconf6FieldCisconfw6Shift)
}

func (r *RegisterCisconf6Type) SetCisconfw6(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCisconf6FieldCisconfw6Mask)|(uint32(value)<<RegisterCisconf6FieldCisconfw6Shift))
}

type RegisterCisconf7Type uint32

func (r *RegisterCisconf7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCisconf7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCisconf7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCisconf7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCisconf7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCisconf7FieldCisconfw7Shift = 0
	RegisterCisconf7FieldCisconfw7Mask  = 0xffffffff
)

func (r *RegisterCisconf7Type) GetCisconfw7() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCisconf7FieldCisconfw7Mask) >> RegisterCisconf7FieldCisconfw7Shift)
}

func (r *RegisterCisconf7Type) SetCisconfw7(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCisconf7FieldCisconfw7Mask)|(uint32(value)<<RegisterCisconf7FieldCisconfw7Shift))
}

type RegisterCfgdata16Type uint32

func (r *RegisterCfgdata16Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCfgdata16Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCfgdata16Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCfgdata16Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCfgdata16Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCfgdata16FieldUseridfn2Shift = 0
	RegisterCfgdata16FieldUseridfn2Mask  = 0xffff
)

func (r *RegisterCfgdata16Type) GetUseridfn2() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCfgdata16FieldUseridfn2Mask) >> RegisterCfgdata16FieldUseridfn2Shift)
}

func (r *RegisterCfgdata16Type) SetUseridfn2(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCfgdata16FieldUseridfn2Mask)|(uint32(value)<<RegisterCfgdata16FieldUseridfn2Shift))
}

const (
	RegisterCfgdata16FieldDeviceidfn2Shift = 16
	RegisterCfgdata16FieldDeviceidfn2Mask  = 0xffff0000
)

func (r *RegisterCfgdata16Type) GetDeviceidfn2() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCfgdata16FieldDeviceidfn2Mask) >> RegisterCfgdata16FieldDeviceidfn2Shift)
}

func (r *RegisterCfgdata16Type) SetDeviceidfn2(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCfgdata16FieldDeviceidfn2Mask)|(uint32(value)<<RegisterCfgdata16FieldDeviceidfn2Shift))
}

type RegisterDateType uint32

func (r *RegisterDateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDateFieldSdiodateShift = 0
	RegisterDateFieldSdiodateMask  = 0xffffffff
)

func (r *RegisterDateType) GetSdiodate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldSdiodateMask) >> RegisterDateFieldSdiodateShift)
}

func (r *RegisterDateType) SetSdiodate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldSdiodateMask)|(uint32(value)<<RegisterDateFieldSdiodateShift))
}
