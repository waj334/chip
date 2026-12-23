//go:build xtensa && lx6 && atomics && (esp32 || esp32qemu)

package slchost

import (
	"unsafe"
	"volatile"
)

var (
	Slchost = (*_slchost)(unsafe.Pointer(uintptr(0x3ff55000)))
)

type _slchost struct {
	_                       [16]byte
	Hostslchostfunc20       RegisterHostslchostfunc20Type
	Hostslchostfunc21       RegisterHostslchostfunc21Type
	_                       [8]byte
	Hostslchostfunc22       RegisterHostslchostfunc22Type
	_                       [16]byte
	Hostslchostgpiostatus0  RegisterHostslchostgpiostatus0Type
	Hostslchostgpiostatus1  RegisterHostslchostgpiostatus1Type
	Hostslchostgpioin0      RegisterHostslchostgpioin0Type
	Hostslchostgpioin1      RegisterHostslchostgpioin1Type
	Hostslc0hosttokenrdata  RegisterHostslc0hosttokenrdataType
	Hostslc0hostpf          RegisterHostslc0hostpfType
	Hostslc1hostpf          RegisterHostslc1hostpfType
	Hostslc0hostintraw      RegisterHostslc0hostintrawType
	Hostslc1hostintraw      RegisterHostslc1hostintrawType
	Hostslc0hostintst       RegisterHostslc0hostintstType
	Hostslc1hostintst       RegisterHostslc1hostintstType
	Hostslchostpktlen       RegisterHostslchostpktlenType
	Hostslchoststatew0      RegisterHostslchoststatew0Type
	Hostslchoststatew1      RegisterHostslchoststatew1Type
	Hostslchostconfw0       RegisterHostslchostconfw0Type
	Hostslchostconfw1       RegisterHostslchostconfw1Type
	Hostslchostconfw2       RegisterHostslchostconfw2Type
	Hostslchostconfw3       RegisterHostslchostconfw3Type
	Hostslchostconfw4       RegisterHostslchostconfw4Type
	Hostslchostconfw5       RegisterHostslchostconfw5Type
	Hostslchostwincmd       RegisterHostslchostwincmdType
	Hostslchostconfw6       RegisterHostslchostconfw6Type
	Hostslchostconfw7       RegisterHostslchostconfw7Type
	Hostslchostpktlen0      RegisterHostslchostpktlen0Type
	Hostslchostpktlen1      RegisterHostslchostpktlen1Type
	Hostslchostpktlen2      RegisterHostslchostpktlen2Type
	Hostslchostconfw8       RegisterHostslchostconfw8Type
	Hostslchostconfw9       RegisterHostslchostconfw9Type
	Hostslchostconfw10      RegisterHostslchostconfw10Type
	Hostslchostconfw11      RegisterHostslchostconfw11Type
	Hostslchostconfw12      RegisterHostslchostconfw12Type
	Hostslchostconfw13      RegisterHostslchostconfw13Type
	Hostslchostconfw14      RegisterHostslchostconfw14Type
	Hostslchostconfw15      RegisterHostslchostconfw15Type
	Hostslchostchecksum0    RegisterHostslchostchecksum0Type
	Hostslchostchecksum1    RegisterHostslchostchecksum1Type
	Hostslc1hosttokenrdata  RegisterHostslc1hosttokenrdataType
	Hostslc0hosttokenwdata  RegisterHostslc0hosttokenwdataType
	Hostslc1hosttokenwdata  RegisterHostslc1hosttokenwdataType
	Hostslchosttokencon     RegisterHostslchosttokenconType
	Hostslc0hostintclr      RegisterHostslc0hostintclrType
	Hostslc1hostintclr      RegisterHostslc1hostintclrType
	Hostslc0hostfunc1intena RegisterHostslc0hostfunc1intenaType
	Hostslc1hostfunc1intena RegisterHostslc1hostfunc1intenaType
	Hostslc0hostfunc2intena RegisterHostslc0hostfunc2intenaType
	Hostslc1hostfunc2intena RegisterHostslc1hostfunc2intenaType
	Hostslc0hostintena      RegisterHostslc0hostintenaType
	Hostslc1hostintena      RegisterHostslc1hostintenaType
	Hostslc0hostrxinfor     RegisterHostslc0hostrxinforType
	Hostslc1hostrxinfor     RegisterHostslc1hostrxinforType
	Hostslc0hostlenwd       RegisterHostslc0hostlenwdType
	Hostslcapbwinwdata      RegisterHostslcapbwinwdataType
	Hostslcapbwinconf       RegisterHostslcapbwinconfType
	Hostslcapbwinrdata      RegisterHostslcapbwinrdataType
	Hostslchostrdclr0       RegisterHostslchostrdclr0Type
	Hostslchostrdclr1       RegisterHostslchostrdclr1Type
	Hostslc0hostintena1     RegisterHostslc0hostintena1Type
	Hostslc1hostintena1     RegisterHostslc1hostintena1Type
	_                       [92]byte
	Hostslchostdate         RegisterHostslchostdateType
	Hostslchostid           RegisterHostslchostidType
	_                       [112]byte
	Hostslchostconf         RegisterHostslchostconfType
	Hostslchostinfst        RegisterHostslchostinfstType
}

type RegisterHostslchostfunc20Type uint32

func (r *RegisterHostslchostfunc20Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslchostfunc20Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslchostfunc20Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslchostfunc20Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslchostfunc20Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslchostfunc20FieldHostslcfunc2intShift = 24
	RegisterHostslchostfunc20FieldHostslcfunc2intMask  = 0x1000000
)

func (r *RegisterHostslchostfunc20Type) GetHostslcfunc2int() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostfunc20FieldHostslcfunc2intMask) != 0
}

func (r *RegisterHostslchostfunc20Type) SetHostslcfunc2int(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslchostfunc20FieldHostslcfunc2intMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostfunc20FieldHostslcfunc2intMask)
	}
}

type RegisterHostslchostfunc21Type uint32

func (r *RegisterHostslchostfunc21Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslchostfunc21Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslchostfunc21Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslchostfunc21Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslchostfunc21Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslchostfunc21FieldHostslcfunc2intenShift = 0
	RegisterHostslchostfunc21FieldHostslcfunc2intenMask  = 0x1
)

func (r *RegisterHostslchostfunc21Type) GetHostslcfunc2inten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostfunc21FieldHostslcfunc2intenMask) != 0
}

func (r *RegisterHostslchostfunc21Type) SetHostslcfunc2inten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslchostfunc21FieldHostslcfunc2intenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostfunc21FieldHostslcfunc2intenMask)
	}
}

type RegisterHostslchostfunc22Type uint32

func (r *RegisterHostslchostfunc22Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslchostfunc22Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslchostfunc22Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslchostfunc22Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslchostfunc22Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslchostfunc22FieldHostslcfunc1mdstatShift = 0
	RegisterHostslchostfunc22FieldHostslcfunc1mdstatMask  = 0x1
)

func (r *RegisterHostslchostfunc22Type) GetHostslcfunc1mdstat() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostfunc22FieldHostslcfunc1mdstatMask) != 0
}

func (r *RegisterHostslchostfunc22Type) SetHostslcfunc1mdstat(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslchostfunc22FieldHostslcfunc1mdstatMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostfunc22FieldHostslcfunc1mdstatMask)
	}
}

type RegisterHostslchostgpiostatus0Type uint32

func (r *RegisterHostslchostgpiostatus0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslchostgpiostatus0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslchostgpiostatus0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslchostgpiostatus0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslchostgpiostatus0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslchostgpiostatus0FieldHostgpiosdioint0Shift = 0
	RegisterHostslchostgpiostatus0FieldHostgpiosdioint0Mask  = 0xffffffff
)

func (r *RegisterHostslchostgpiostatus0Type) GetHostgpiosdioint0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostgpiostatus0FieldHostgpiosdioint0Mask) >> RegisterHostslchostgpiostatus0FieldHostgpiosdioint0Shift)
}

type RegisterHostslchostgpiostatus1Type uint32

func (r *RegisterHostslchostgpiostatus1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslchostgpiostatus1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslchostgpiostatus1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslchostgpiostatus1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslchostgpiostatus1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslchostgpiostatus1FieldHostgpiosdioint1Shift = 0
	RegisterHostslchostgpiostatus1FieldHostgpiosdioint1Mask  = 0xff
)

func (r *RegisterHostslchostgpiostatus1Type) GetHostgpiosdioint1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostgpiostatus1FieldHostgpiosdioint1Mask) >> RegisterHostslchostgpiostatus1FieldHostgpiosdioint1Shift)
}

type RegisterHostslchostgpioin0Type uint32

func (r *RegisterHostslchostgpioin0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslchostgpioin0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslchostgpioin0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslchostgpioin0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslchostgpioin0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslchostgpioin0FieldHostgpiosdioin0Shift = 0
	RegisterHostslchostgpioin0FieldHostgpiosdioin0Mask  = 0xffffffff
)

func (r *RegisterHostslchostgpioin0Type) GetHostgpiosdioin0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostgpioin0FieldHostgpiosdioin0Mask) >> RegisterHostslchostgpioin0FieldHostgpiosdioin0Shift)
}

type RegisterHostslchostgpioin1Type uint32

func (r *RegisterHostslchostgpioin1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslchostgpioin1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslchostgpioin1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslchostgpioin1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslchostgpioin1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslchostgpioin1FieldHostgpiosdioin1Shift = 0
	RegisterHostslchostgpioin1FieldHostgpiosdioin1Mask  = 0xff
)

func (r *RegisterHostslchostgpioin1Type) GetHostgpiosdioin1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostgpioin1FieldHostgpiosdioin1Mask) >> RegisterHostslchostgpioin1FieldHostgpiosdioin1Shift)
}

type RegisterHostslc0hosttokenrdataType uint32

func (r *RegisterHostslc0hosttokenrdataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslc0hosttokenrdataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslc0hosttokenrdataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslc0hosttokenrdataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslc0hosttokenrdataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslc0hosttokenrdataFieldHostslc0token0Shift = 0
	RegisterHostslc0hosttokenrdataFieldHostslc0token0Mask  = 0xfff
)

func (r *RegisterHostslc0hosttokenrdataType) GetHostslc0token0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hosttokenrdataFieldHostslc0token0Mask) >> RegisterHostslc0hosttokenrdataFieldHostslc0token0Shift)
}

const (
	RegisterHostslc0hosttokenrdataFieldHostslc0rxpfvalidShift = 12
	RegisterHostslc0hosttokenrdataFieldHostslc0rxpfvalidMask  = 0x1000
)

func (r *RegisterHostslc0hosttokenrdataType) GetHostslc0rxpfvalid() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hosttokenrdataFieldHostslc0rxpfvalidMask) != 0
}

const (
	RegisterHostslc0hosttokenrdataFieldHosthostslc0token1Shift = 16
	RegisterHostslc0hosttokenrdataFieldHosthostslc0token1Mask  = 0xfff0000
)

func (r *RegisterHostslc0hosttokenrdataType) GetHosthostslc0token1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hosttokenrdataFieldHosthostslc0token1Mask) >> RegisterHostslc0hosttokenrdataFieldHosthostslc0token1Shift)
}

const (
	RegisterHostslc0hosttokenrdataFieldHostslc0rxpfeofShift = 28
	RegisterHostslc0hosttokenrdataFieldHostslc0rxpfeofMask  = 0xf0000000
)

func (r *RegisterHostslc0hosttokenrdataType) GetHostslc0rxpfeof() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hosttokenrdataFieldHostslc0rxpfeofMask) >> RegisterHostslc0hosttokenrdataFieldHostslc0rxpfeofShift)
}

type RegisterHostslc0hostpfType uint32

func (r *RegisterHostslc0hostpfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslc0hostpfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslc0hostpfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslc0hostpfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslc0hostpfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslc0hostpfFieldHostslc0pfdataShift = 0
	RegisterHostslc0hostpfFieldHostslc0pfdataMask  = 0xffffffff
)

func (r *RegisterHostslc0hostpfType) GetHostslc0pfdata() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostpfFieldHostslc0pfdataMask) >> RegisterHostslc0hostpfFieldHostslc0pfdataShift)
}

type RegisterHostslc1hostpfType uint32

func (r *RegisterHostslc1hostpfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslc1hostpfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslc1hostpfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslc1hostpfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslc1hostpfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslc1hostpfFieldHostslc1pfdataShift = 0
	RegisterHostslc1hostpfFieldHostslc1pfdataMask  = 0xffffffff
)

func (r *RegisterHostslc1hostpfType) GetHostslc1pfdata() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostpfFieldHostslc1pfdataMask) >> RegisterHostslc1hostpfFieldHostslc1pfdataShift)
}

type RegisterHostslc0hostintrawType uint32

func (r *RegisterHostslc0hostintrawType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslc0hostintrawType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslc0hostintrawType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslc0hostintrawType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslc0hostintrawType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslc0hostintrawFieldHostslc0tohostbit0intrawShift = 0
	RegisterHostslc0hostintrawFieldHostslc0tohostbit0intrawMask  = 0x1
)

func (r *RegisterHostslc0hostintrawType) GetHostslc0tohostbit0intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintrawFieldHostslc0tohostbit0intrawMask) != 0
}

const (
	RegisterHostslc0hostintrawFieldHostslc0tohostbit1intrawShift = 1
	RegisterHostslc0hostintrawFieldHostslc0tohostbit1intrawMask  = 0x2
)

func (r *RegisterHostslc0hostintrawType) GetHostslc0tohostbit1intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintrawFieldHostslc0tohostbit1intrawMask) != 0
}

const (
	RegisterHostslc0hostintrawFieldHostslc0tohostbit2intrawShift = 2
	RegisterHostslc0hostintrawFieldHostslc0tohostbit2intrawMask  = 0x4
)

func (r *RegisterHostslc0hostintrawType) GetHostslc0tohostbit2intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintrawFieldHostslc0tohostbit2intrawMask) != 0
}

const (
	RegisterHostslc0hostintrawFieldHostslc0tohostbit3intrawShift = 3
	RegisterHostslc0hostintrawFieldHostslc0tohostbit3intrawMask  = 0x8
)

func (r *RegisterHostslc0hostintrawType) GetHostslc0tohostbit3intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintrawFieldHostslc0tohostbit3intrawMask) != 0
}

const (
	RegisterHostslc0hostintrawFieldHostslc0tohostbit4intrawShift = 4
	RegisterHostslc0hostintrawFieldHostslc0tohostbit4intrawMask  = 0x10
)

func (r *RegisterHostslc0hostintrawType) GetHostslc0tohostbit4intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintrawFieldHostslc0tohostbit4intrawMask) != 0
}

const (
	RegisterHostslc0hostintrawFieldHostslc0tohostbit5intrawShift = 5
	RegisterHostslc0hostintrawFieldHostslc0tohostbit5intrawMask  = 0x20
)

func (r *RegisterHostslc0hostintrawType) GetHostslc0tohostbit5intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintrawFieldHostslc0tohostbit5intrawMask) != 0
}

const (
	RegisterHostslc0hostintrawFieldHostslc0tohostbit6intrawShift = 6
	RegisterHostslc0hostintrawFieldHostslc0tohostbit6intrawMask  = 0x40
)

func (r *RegisterHostslc0hostintrawType) GetHostslc0tohostbit6intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintrawFieldHostslc0tohostbit6intrawMask) != 0
}

const (
	RegisterHostslc0hostintrawFieldHostslc0tohostbit7intrawShift = 7
	RegisterHostslc0hostintrawFieldHostslc0tohostbit7intrawMask  = 0x80
)

func (r *RegisterHostslc0hostintrawType) GetHostslc0tohostbit7intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintrawFieldHostslc0tohostbit7intrawMask) != 0
}

const (
	RegisterHostslc0hostintrawFieldHostslc0token01to0intrawShift = 8
	RegisterHostslc0hostintrawFieldHostslc0token01to0intrawMask  = 0x100
)

func (r *RegisterHostslc0hostintrawType) GetHostslc0token01to0intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintrawFieldHostslc0token01to0intrawMask) != 0
}

const (
	RegisterHostslc0hostintrawFieldHostslc0token11to0intrawShift = 9
	RegisterHostslc0hostintrawFieldHostslc0token11to0intrawMask  = 0x200
)

func (r *RegisterHostslc0hostintrawType) GetHostslc0token11to0intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintrawFieldHostslc0token11to0intrawMask) != 0
}

const (
	RegisterHostslc0hostintrawFieldHostslc0token00to1intrawShift = 10
	RegisterHostslc0hostintrawFieldHostslc0token00to1intrawMask  = 0x400
)

func (r *RegisterHostslc0hostintrawType) GetHostslc0token00to1intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintrawFieldHostslc0token00to1intrawMask) != 0
}

const (
	RegisterHostslc0hostintrawFieldHostslc0token10to1intrawShift = 11
	RegisterHostslc0hostintrawFieldHostslc0token10to1intrawMask  = 0x800
)

func (r *RegisterHostslc0hostintrawType) GetHostslc0token10to1intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintrawFieldHostslc0token10to1intrawMask) != 0
}

const (
	RegisterHostslc0hostintrawFieldHostslc0hostrxsofintrawShift = 12
	RegisterHostslc0hostintrawFieldHostslc0hostrxsofintrawMask  = 0x1000
)

func (r *RegisterHostslc0hostintrawType) GetHostslc0hostrxsofintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintrawFieldHostslc0hostrxsofintrawMask) != 0
}

const (
	RegisterHostslc0hostintrawFieldHostslc0hostrxeofintrawShift = 13
	RegisterHostslc0hostintrawFieldHostslc0hostrxeofintrawMask  = 0x2000
)

func (r *RegisterHostslc0hostintrawType) GetHostslc0hostrxeofintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintrawFieldHostslc0hostrxeofintrawMask) != 0
}

const (
	RegisterHostslc0hostintrawFieldHostslc0hostrxstartintrawShift = 14
	RegisterHostslc0hostintrawFieldHostslc0hostrxstartintrawMask  = 0x4000
)

func (r *RegisterHostslc0hostintrawType) GetHostslc0hostrxstartintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintrawFieldHostslc0hostrxstartintrawMask) != 0
}

const (
	RegisterHostslc0hostintrawFieldHostslc0hosttxstartintrawShift = 15
	RegisterHostslc0hostintrawFieldHostslc0hosttxstartintrawMask  = 0x8000
)

func (r *RegisterHostslc0hostintrawType) GetHostslc0hosttxstartintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintrawFieldHostslc0hosttxstartintrawMask) != 0
}

const (
	RegisterHostslc0hostintrawFieldHostslc0rxudfintrawShift = 16
	RegisterHostslc0hostintrawFieldHostslc0rxudfintrawMask  = 0x10000
)

func (r *RegisterHostslc0hostintrawType) GetHostslc0rxudfintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintrawFieldHostslc0rxudfintrawMask) != 0
}

const (
	RegisterHostslc0hostintrawFieldHostslc0txovfintrawShift = 17
	RegisterHostslc0hostintrawFieldHostslc0txovfintrawMask  = 0x20000
)

func (r *RegisterHostslc0hostintrawType) GetHostslc0txovfintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintrawFieldHostslc0txovfintrawMask) != 0
}

const (
	RegisterHostslc0hostintrawFieldHostslc0rxpfvalidintrawShift = 18
	RegisterHostslc0hostintrawFieldHostslc0rxpfvalidintrawMask  = 0x40000
)

func (r *RegisterHostslc0hostintrawType) GetHostslc0rxpfvalidintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintrawFieldHostslc0rxpfvalidintrawMask) != 0
}

const (
	RegisterHostslc0hostintrawFieldHostslc0extbit0intrawShift = 19
	RegisterHostslc0hostintrawFieldHostslc0extbit0intrawMask  = 0x80000
)

func (r *RegisterHostslc0hostintrawType) GetHostslc0extbit0intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintrawFieldHostslc0extbit0intrawMask) != 0
}

const (
	RegisterHostslc0hostintrawFieldHostslc0extbit1intrawShift = 20
	RegisterHostslc0hostintrawFieldHostslc0extbit1intrawMask  = 0x100000
)

func (r *RegisterHostslc0hostintrawType) GetHostslc0extbit1intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintrawFieldHostslc0extbit1intrawMask) != 0
}

const (
	RegisterHostslc0hostintrawFieldHostslc0extbit2intrawShift = 21
	RegisterHostslc0hostintrawFieldHostslc0extbit2intrawMask  = 0x200000
)

func (r *RegisterHostslc0hostintrawType) GetHostslc0extbit2intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintrawFieldHostslc0extbit2intrawMask) != 0
}

const (
	RegisterHostslc0hostintrawFieldHostslc0extbit3intrawShift = 22
	RegisterHostslc0hostintrawFieldHostslc0extbit3intrawMask  = 0x400000
)

func (r *RegisterHostslc0hostintrawType) GetHostslc0extbit3intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintrawFieldHostslc0extbit3intrawMask) != 0
}

const (
	RegisterHostslc0hostintrawFieldHostslc0rxnewpacketintrawShift = 23
	RegisterHostslc0hostintrawFieldHostslc0rxnewpacketintrawMask  = 0x800000
)

func (r *RegisterHostslc0hostintrawType) GetHostslc0rxnewpacketintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintrawFieldHostslc0rxnewpacketintrawMask) != 0
}

const (
	RegisterHostslc0hostintrawFieldHostslc0hostrdretryintrawShift = 24
	RegisterHostslc0hostintrawFieldHostslc0hostrdretryintrawMask  = 0x1000000
)

func (r *RegisterHostslc0hostintrawType) GetHostslc0hostrdretryintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintrawFieldHostslc0hostrdretryintrawMask) != 0
}

const (
	RegisterHostslc0hostintrawFieldHostgpiosdiointrawShift = 25
	RegisterHostslc0hostintrawFieldHostgpiosdiointrawMask  = 0x2000000
)

func (r *RegisterHostslc0hostintrawType) GetHostgpiosdiointraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintrawFieldHostgpiosdiointrawMask) != 0
}

type RegisterHostslc1hostintrawType uint32

func (r *RegisterHostslc1hostintrawType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslc1hostintrawType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslc1hostintrawType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslc1hostintrawType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslc1hostintrawType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslc1hostintrawFieldHostslc1tohostbit0intrawShift = 0
	RegisterHostslc1hostintrawFieldHostslc1tohostbit0intrawMask  = 0x1
)

func (r *RegisterHostslc1hostintrawType) GetHostslc1tohostbit0intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintrawFieldHostslc1tohostbit0intrawMask) != 0
}

const (
	RegisterHostslc1hostintrawFieldHostslc1tohostbit1intrawShift = 1
	RegisterHostslc1hostintrawFieldHostslc1tohostbit1intrawMask  = 0x2
)

func (r *RegisterHostslc1hostintrawType) GetHostslc1tohostbit1intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintrawFieldHostslc1tohostbit1intrawMask) != 0
}

const (
	RegisterHostslc1hostintrawFieldHostslc1tohostbit2intrawShift = 2
	RegisterHostslc1hostintrawFieldHostslc1tohostbit2intrawMask  = 0x4
)

func (r *RegisterHostslc1hostintrawType) GetHostslc1tohostbit2intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintrawFieldHostslc1tohostbit2intrawMask) != 0
}

const (
	RegisterHostslc1hostintrawFieldHostslc1tohostbit3intrawShift = 3
	RegisterHostslc1hostintrawFieldHostslc1tohostbit3intrawMask  = 0x8
)

func (r *RegisterHostslc1hostintrawType) GetHostslc1tohostbit3intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintrawFieldHostslc1tohostbit3intrawMask) != 0
}

const (
	RegisterHostslc1hostintrawFieldHostslc1tohostbit4intrawShift = 4
	RegisterHostslc1hostintrawFieldHostslc1tohostbit4intrawMask  = 0x10
)

func (r *RegisterHostslc1hostintrawType) GetHostslc1tohostbit4intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintrawFieldHostslc1tohostbit4intrawMask) != 0
}

const (
	RegisterHostslc1hostintrawFieldHostslc1tohostbit5intrawShift = 5
	RegisterHostslc1hostintrawFieldHostslc1tohostbit5intrawMask  = 0x20
)

func (r *RegisterHostslc1hostintrawType) GetHostslc1tohostbit5intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintrawFieldHostslc1tohostbit5intrawMask) != 0
}

const (
	RegisterHostslc1hostintrawFieldHostslc1tohostbit6intrawShift = 6
	RegisterHostslc1hostintrawFieldHostslc1tohostbit6intrawMask  = 0x40
)

func (r *RegisterHostslc1hostintrawType) GetHostslc1tohostbit6intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintrawFieldHostslc1tohostbit6intrawMask) != 0
}

const (
	RegisterHostslc1hostintrawFieldHostslc1tohostbit7intrawShift = 7
	RegisterHostslc1hostintrawFieldHostslc1tohostbit7intrawMask  = 0x80
)

func (r *RegisterHostslc1hostintrawType) GetHostslc1tohostbit7intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintrawFieldHostslc1tohostbit7intrawMask) != 0
}

const (
	RegisterHostslc1hostintrawFieldHostslc1token01to0intrawShift = 8
	RegisterHostslc1hostintrawFieldHostslc1token01to0intrawMask  = 0x100
)

func (r *RegisterHostslc1hostintrawType) GetHostslc1token01to0intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintrawFieldHostslc1token01to0intrawMask) != 0
}

const (
	RegisterHostslc1hostintrawFieldHostslc1token11to0intrawShift = 9
	RegisterHostslc1hostintrawFieldHostslc1token11to0intrawMask  = 0x200
)

func (r *RegisterHostslc1hostintrawType) GetHostslc1token11to0intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintrawFieldHostslc1token11to0intrawMask) != 0
}

const (
	RegisterHostslc1hostintrawFieldHostslc1token00to1intrawShift = 10
	RegisterHostslc1hostintrawFieldHostslc1token00to1intrawMask  = 0x400
)

func (r *RegisterHostslc1hostintrawType) GetHostslc1token00to1intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintrawFieldHostslc1token00to1intrawMask) != 0
}

const (
	RegisterHostslc1hostintrawFieldHostslc1token10to1intrawShift = 11
	RegisterHostslc1hostintrawFieldHostslc1token10to1intrawMask  = 0x800
)

func (r *RegisterHostslc1hostintrawType) GetHostslc1token10to1intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintrawFieldHostslc1token10to1intrawMask) != 0
}

const (
	RegisterHostslc1hostintrawFieldHostslc1hostrxsofintrawShift = 12
	RegisterHostslc1hostintrawFieldHostslc1hostrxsofintrawMask  = 0x1000
)

func (r *RegisterHostslc1hostintrawType) GetHostslc1hostrxsofintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintrawFieldHostslc1hostrxsofintrawMask) != 0
}

const (
	RegisterHostslc1hostintrawFieldHostslc1hostrxeofintrawShift = 13
	RegisterHostslc1hostintrawFieldHostslc1hostrxeofintrawMask  = 0x2000
)

func (r *RegisterHostslc1hostintrawType) GetHostslc1hostrxeofintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintrawFieldHostslc1hostrxeofintrawMask) != 0
}

const (
	RegisterHostslc1hostintrawFieldHostslc1hostrxstartintrawShift = 14
	RegisterHostslc1hostintrawFieldHostslc1hostrxstartintrawMask  = 0x4000
)

func (r *RegisterHostslc1hostintrawType) GetHostslc1hostrxstartintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintrawFieldHostslc1hostrxstartintrawMask) != 0
}

const (
	RegisterHostslc1hostintrawFieldHostslc1hosttxstartintrawShift = 15
	RegisterHostslc1hostintrawFieldHostslc1hosttxstartintrawMask  = 0x8000
)

func (r *RegisterHostslc1hostintrawType) GetHostslc1hosttxstartintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintrawFieldHostslc1hosttxstartintrawMask) != 0
}

const (
	RegisterHostslc1hostintrawFieldHostslc1rxudfintrawShift = 16
	RegisterHostslc1hostintrawFieldHostslc1rxudfintrawMask  = 0x10000
)

func (r *RegisterHostslc1hostintrawType) GetHostslc1rxudfintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintrawFieldHostslc1rxudfintrawMask) != 0
}

const (
	RegisterHostslc1hostintrawFieldHostslc1txovfintrawShift = 17
	RegisterHostslc1hostintrawFieldHostslc1txovfintrawMask  = 0x20000
)

func (r *RegisterHostslc1hostintrawType) GetHostslc1txovfintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintrawFieldHostslc1txovfintrawMask) != 0
}

const (
	RegisterHostslc1hostintrawFieldHostslc1rxpfvalidintrawShift = 18
	RegisterHostslc1hostintrawFieldHostslc1rxpfvalidintrawMask  = 0x40000
)

func (r *RegisterHostslc1hostintrawType) GetHostslc1rxpfvalidintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintrawFieldHostslc1rxpfvalidintrawMask) != 0
}

const (
	RegisterHostslc1hostintrawFieldHostslc1extbit0intrawShift = 19
	RegisterHostslc1hostintrawFieldHostslc1extbit0intrawMask  = 0x80000
)

func (r *RegisterHostslc1hostintrawType) GetHostslc1extbit0intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintrawFieldHostslc1extbit0intrawMask) != 0
}

const (
	RegisterHostslc1hostintrawFieldHostslc1extbit1intrawShift = 20
	RegisterHostslc1hostintrawFieldHostslc1extbit1intrawMask  = 0x100000
)

func (r *RegisterHostslc1hostintrawType) GetHostslc1extbit1intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintrawFieldHostslc1extbit1intrawMask) != 0
}

const (
	RegisterHostslc1hostintrawFieldHostslc1extbit2intrawShift = 21
	RegisterHostslc1hostintrawFieldHostslc1extbit2intrawMask  = 0x200000
)

func (r *RegisterHostslc1hostintrawType) GetHostslc1extbit2intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintrawFieldHostslc1extbit2intrawMask) != 0
}

const (
	RegisterHostslc1hostintrawFieldHostslc1extbit3intrawShift = 22
	RegisterHostslc1hostintrawFieldHostslc1extbit3intrawMask  = 0x400000
)

func (r *RegisterHostslc1hostintrawType) GetHostslc1extbit3intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintrawFieldHostslc1extbit3intrawMask) != 0
}

const (
	RegisterHostslc1hostintrawFieldHostslc1wifirxnewpacketintrawShift = 23
	RegisterHostslc1hostintrawFieldHostslc1wifirxnewpacketintrawMask  = 0x800000
)

func (r *RegisterHostslc1hostintrawType) GetHostslc1wifirxnewpacketintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintrawFieldHostslc1wifirxnewpacketintrawMask) != 0
}

const (
	RegisterHostslc1hostintrawFieldHostslc1hostrdretryintrawShift = 24
	RegisterHostslc1hostintrawFieldHostslc1hostrdretryintrawMask  = 0x1000000
)

func (r *RegisterHostslc1hostintrawType) GetHostslc1hostrdretryintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintrawFieldHostslc1hostrdretryintrawMask) != 0
}

const (
	RegisterHostslc1hostintrawFieldHostslc1btrxnewpacketintrawShift = 25
	RegisterHostslc1hostintrawFieldHostslc1btrxnewpacketintrawMask  = 0x2000000
)

func (r *RegisterHostslc1hostintrawType) GetHostslc1btrxnewpacketintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintrawFieldHostslc1btrxnewpacketintrawMask) != 0
}

type RegisterHostslc0hostintstType uint32

func (r *RegisterHostslc0hostintstType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslc0hostintstType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslc0hostintstType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslc0hostintstType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslc0hostintstType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslc0hostintstFieldHostslc0tohostbit0intstShift = 0
	RegisterHostslc0hostintstFieldHostslc0tohostbit0intstMask  = 0x1
)

func (r *RegisterHostslc0hostintstType) GetHostslc0tohostbit0intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintstFieldHostslc0tohostbit0intstMask) != 0
}

const (
	RegisterHostslc0hostintstFieldHostslc0tohostbit1intstShift = 1
	RegisterHostslc0hostintstFieldHostslc0tohostbit1intstMask  = 0x2
)

func (r *RegisterHostslc0hostintstType) GetHostslc0tohostbit1intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintstFieldHostslc0tohostbit1intstMask) != 0
}

const (
	RegisterHostslc0hostintstFieldHostslc0tohostbit2intstShift = 2
	RegisterHostslc0hostintstFieldHostslc0tohostbit2intstMask  = 0x4
)

func (r *RegisterHostslc0hostintstType) GetHostslc0tohostbit2intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintstFieldHostslc0tohostbit2intstMask) != 0
}

const (
	RegisterHostslc0hostintstFieldHostslc0tohostbit3intstShift = 3
	RegisterHostslc0hostintstFieldHostslc0tohostbit3intstMask  = 0x8
)

func (r *RegisterHostslc0hostintstType) GetHostslc0tohostbit3intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintstFieldHostslc0tohostbit3intstMask) != 0
}

const (
	RegisterHostslc0hostintstFieldHostslc0tohostbit4intstShift = 4
	RegisterHostslc0hostintstFieldHostslc0tohostbit4intstMask  = 0x10
)

func (r *RegisterHostslc0hostintstType) GetHostslc0tohostbit4intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintstFieldHostslc0tohostbit4intstMask) != 0
}

const (
	RegisterHostslc0hostintstFieldHostslc0tohostbit5intstShift = 5
	RegisterHostslc0hostintstFieldHostslc0tohostbit5intstMask  = 0x20
)

func (r *RegisterHostslc0hostintstType) GetHostslc0tohostbit5intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintstFieldHostslc0tohostbit5intstMask) != 0
}

const (
	RegisterHostslc0hostintstFieldHostslc0tohostbit6intstShift = 6
	RegisterHostslc0hostintstFieldHostslc0tohostbit6intstMask  = 0x40
)

func (r *RegisterHostslc0hostintstType) GetHostslc0tohostbit6intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintstFieldHostslc0tohostbit6intstMask) != 0
}

const (
	RegisterHostslc0hostintstFieldHostslc0tohostbit7intstShift = 7
	RegisterHostslc0hostintstFieldHostslc0tohostbit7intstMask  = 0x80
)

func (r *RegisterHostslc0hostintstType) GetHostslc0tohostbit7intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintstFieldHostslc0tohostbit7intstMask) != 0
}

const (
	RegisterHostslc0hostintstFieldHostslc0token01to0intstShift = 8
	RegisterHostslc0hostintstFieldHostslc0token01to0intstMask  = 0x100
)

func (r *RegisterHostslc0hostintstType) GetHostslc0token01to0intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintstFieldHostslc0token01to0intstMask) != 0
}

const (
	RegisterHostslc0hostintstFieldHostslc0token11to0intstShift = 9
	RegisterHostslc0hostintstFieldHostslc0token11to0intstMask  = 0x200
)

func (r *RegisterHostslc0hostintstType) GetHostslc0token11to0intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintstFieldHostslc0token11to0intstMask) != 0
}

const (
	RegisterHostslc0hostintstFieldHostslc0token00to1intstShift = 10
	RegisterHostslc0hostintstFieldHostslc0token00to1intstMask  = 0x400
)

func (r *RegisterHostslc0hostintstType) GetHostslc0token00to1intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintstFieldHostslc0token00to1intstMask) != 0
}

const (
	RegisterHostslc0hostintstFieldHostslc0token10to1intstShift = 11
	RegisterHostslc0hostintstFieldHostslc0token10to1intstMask  = 0x800
)

func (r *RegisterHostslc0hostintstType) GetHostslc0token10to1intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintstFieldHostslc0token10to1intstMask) != 0
}

const (
	RegisterHostslc0hostintstFieldHostslc0hostrxsofintstShift = 12
	RegisterHostslc0hostintstFieldHostslc0hostrxsofintstMask  = 0x1000
)

func (r *RegisterHostslc0hostintstType) GetHostslc0hostrxsofintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintstFieldHostslc0hostrxsofintstMask) != 0
}

const (
	RegisterHostslc0hostintstFieldHostslc0hostrxeofintstShift = 13
	RegisterHostslc0hostintstFieldHostslc0hostrxeofintstMask  = 0x2000
)

func (r *RegisterHostslc0hostintstType) GetHostslc0hostrxeofintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintstFieldHostslc0hostrxeofintstMask) != 0
}

const (
	RegisterHostslc0hostintstFieldHostslc0hostrxstartintstShift = 14
	RegisterHostslc0hostintstFieldHostslc0hostrxstartintstMask  = 0x4000
)

func (r *RegisterHostslc0hostintstType) GetHostslc0hostrxstartintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintstFieldHostslc0hostrxstartintstMask) != 0
}

const (
	RegisterHostslc0hostintstFieldHostslc0hosttxstartintstShift = 15
	RegisterHostslc0hostintstFieldHostslc0hosttxstartintstMask  = 0x8000
)

func (r *RegisterHostslc0hostintstType) GetHostslc0hosttxstartintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintstFieldHostslc0hosttxstartintstMask) != 0
}

const (
	RegisterHostslc0hostintstFieldHostslc0rxudfintstShift = 16
	RegisterHostslc0hostintstFieldHostslc0rxudfintstMask  = 0x10000
)

func (r *RegisterHostslc0hostintstType) GetHostslc0rxudfintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintstFieldHostslc0rxudfintstMask) != 0
}

const (
	RegisterHostslc0hostintstFieldHostslc0txovfintstShift = 17
	RegisterHostslc0hostintstFieldHostslc0txovfintstMask  = 0x20000
)

func (r *RegisterHostslc0hostintstType) GetHostslc0txovfintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintstFieldHostslc0txovfintstMask) != 0
}

const (
	RegisterHostslc0hostintstFieldHostslc0rxpfvalidintstShift = 18
	RegisterHostslc0hostintstFieldHostslc0rxpfvalidintstMask  = 0x40000
)

func (r *RegisterHostslc0hostintstType) GetHostslc0rxpfvalidintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintstFieldHostslc0rxpfvalidintstMask) != 0
}

const (
	RegisterHostslc0hostintstFieldHostslc0extbit0intstShift = 19
	RegisterHostslc0hostintstFieldHostslc0extbit0intstMask  = 0x80000
)

func (r *RegisterHostslc0hostintstType) GetHostslc0extbit0intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintstFieldHostslc0extbit0intstMask) != 0
}

const (
	RegisterHostslc0hostintstFieldHostslc0extbit1intstShift = 20
	RegisterHostslc0hostintstFieldHostslc0extbit1intstMask  = 0x100000
)

func (r *RegisterHostslc0hostintstType) GetHostslc0extbit1intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintstFieldHostslc0extbit1intstMask) != 0
}

const (
	RegisterHostslc0hostintstFieldHostslc0extbit2intstShift = 21
	RegisterHostslc0hostintstFieldHostslc0extbit2intstMask  = 0x200000
)

func (r *RegisterHostslc0hostintstType) GetHostslc0extbit2intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintstFieldHostslc0extbit2intstMask) != 0
}

const (
	RegisterHostslc0hostintstFieldHostslc0extbit3intstShift = 22
	RegisterHostslc0hostintstFieldHostslc0extbit3intstMask  = 0x400000
)

func (r *RegisterHostslc0hostintstType) GetHostslc0extbit3intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintstFieldHostslc0extbit3intstMask) != 0
}

const (
	RegisterHostslc0hostintstFieldHostslc0rxnewpacketintstShift = 23
	RegisterHostslc0hostintstFieldHostslc0rxnewpacketintstMask  = 0x800000
)

func (r *RegisterHostslc0hostintstType) GetHostslc0rxnewpacketintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintstFieldHostslc0rxnewpacketintstMask) != 0
}

const (
	RegisterHostslc0hostintstFieldHostslc0hostrdretryintstShift = 24
	RegisterHostslc0hostintstFieldHostslc0hostrdretryintstMask  = 0x1000000
)

func (r *RegisterHostslc0hostintstType) GetHostslc0hostrdretryintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintstFieldHostslc0hostrdretryintstMask) != 0
}

const (
	RegisterHostslc0hostintstFieldHostgpiosdiointstShift = 25
	RegisterHostslc0hostintstFieldHostgpiosdiointstMask  = 0x2000000
)

func (r *RegisterHostslc0hostintstType) GetHostgpiosdiointst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintstFieldHostgpiosdiointstMask) != 0
}

type RegisterHostslc1hostintstType uint32

func (r *RegisterHostslc1hostintstType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslc1hostintstType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslc1hostintstType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslc1hostintstType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslc1hostintstType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslc1hostintstFieldHostslc1tohostbit0intstShift = 0
	RegisterHostslc1hostintstFieldHostslc1tohostbit0intstMask  = 0x1
)

func (r *RegisterHostslc1hostintstType) GetHostslc1tohostbit0intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintstFieldHostslc1tohostbit0intstMask) != 0
}

const (
	RegisterHostslc1hostintstFieldHostslc1tohostbit1intstShift = 1
	RegisterHostslc1hostintstFieldHostslc1tohostbit1intstMask  = 0x2
)

func (r *RegisterHostslc1hostintstType) GetHostslc1tohostbit1intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintstFieldHostslc1tohostbit1intstMask) != 0
}

const (
	RegisterHostslc1hostintstFieldHostslc1tohostbit2intstShift = 2
	RegisterHostslc1hostintstFieldHostslc1tohostbit2intstMask  = 0x4
)

func (r *RegisterHostslc1hostintstType) GetHostslc1tohostbit2intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintstFieldHostslc1tohostbit2intstMask) != 0
}

const (
	RegisterHostslc1hostintstFieldHostslc1tohostbit3intstShift = 3
	RegisterHostslc1hostintstFieldHostslc1tohostbit3intstMask  = 0x8
)

func (r *RegisterHostslc1hostintstType) GetHostslc1tohostbit3intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintstFieldHostslc1tohostbit3intstMask) != 0
}

const (
	RegisterHostslc1hostintstFieldHostslc1tohostbit4intstShift = 4
	RegisterHostslc1hostintstFieldHostslc1tohostbit4intstMask  = 0x10
)

func (r *RegisterHostslc1hostintstType) GetHostslc1tohostbit4intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintstFieldHostslc1tohostbit4intstMask) != 0
}

const (
	RegisterHostslc1hostintstFieldHostslc1tohostbit5intstShift = 5
	RegisterHostslc1hostintstFieldHostslc1tohostbit5intstMask  = 0x20
)

func (r *RegisterHostslc1hostintstType) GetHostslc1tohostbit5intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintstFieldHostslc1tohostbit5intstMask) != 0
}

const (
	RegisterHostslc1hostintstFieldHostslc1tohostbit6intstShift = 6
	RegisterHostslc1hostintstFieldHostslc1tohostbit6intstMask  = 0x40
)

func (r *RegisterHostslc1hostintstType) GetHostslc1tohostbit6intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintstFieldHostslc1tohostbit6intstMask) != 0
}

const (
	RegisterHostslc1hostintstFieldHostslc1tohostbit7intstShift = 7
	RegisterHostslc1hostintstFieldHostslc1tohostbit7intstMask  = 0x80
)

func (r *RegisterHostslc1hostintstType) GetHostslc1tohostbit7intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintstFieldHostslc1tohostbit7intstMask) != 0
}

const (
	RegisterHostslc1hostintstFieldHostslc1token01to0intstShift = 8
	RegisterHostslc1hostintstFieldHostslc1token01to0intstMask  = 0x100
)

func (r *RegisterHostslc1hostintstType) GetHostslc1token01to0intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintstFieldHostslc1token01to0intstMask) != 0
}

const (
	RegisterHostslc1hostintstFieldHostslc1token11to0intstShift = 9
	RegisterHostslc1hostintstFieldHostslc1token11to0intstMask  = 0x200
)

func (r *RegisterHostslc1hostintstType) GetHostslc1token11to0intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintstFieldHostslc1token11to0intstMask) != 0
}

const (
	RegisterHostslc1hostintstFieldHostslc1token00to1intstShift = 10
	RegisterHostslc1hostintstFieldHostslc1token00to1intstMask  = 0x400
)

func (r *RegisterHostslc1hostintstType) GetHostslc1token00to1intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintstFieldHostslc1token00to1intstMask) != 0
}

const (
	RegisterHostslc1hostintstFieldHostslc1token10to1intstShift = 11
	RegisterHostslc1hostintstFieldHostslc1token10to1intstMask  = 0x800
)

func (r *RegisterHostslc1hostintstType) GetHostslc1token10to1intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintstFieldHostslc1token10to1intstMask) != 0
}

const (
	RegisterHostslc1hostintstFieldHostslc1hostrxsofintstShift = 12
	RegisterHostslc1hostintstFieldHostslc1hostrxsofintstMask  = 0x1000
)

func (r *RegisterHostslc1hostintstType) GetHostslc1hostrxsofintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintstFieldHostslc1hostrxsofintstMask) != 0
}

const (
	RegisterHostslc1hostintstFieldHostslc1hostrxeofintstShift = 13
	RegisterHostslc1hostintstFieldHostslc1hostrxeofintstMask  = 0x2000
)

func (r *RegisterHostslc1hostintstType) GetHostslc1hostrxeofintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintstFieldHostslc1hostrxeofintstMask) != 0
}

const (
	RegisterHostslc1hostintstFieldHostslc1hostrxstartintstShift = 14
	RegisterHostslc1hostintstFieldHostslc1hostrxstartintstMask  = 0x4000
)

func (r *RegisterHostslc1hostintstType) GetHostslc1hostrxstartintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintstFieldHostslc1hostrxstartintstMask) != 0
}

const (
	RegisterHostslc1hostintstFieldHostslc1hosttxstartintstShift = 15
	RegisterHostslc1hostintstFieldHostslc1hosttxstartintstMask  = 0x8000
)

func (r *RegisterHostslc1hostintstType) GetHostslc1hosttxstartintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintstFieldHostslc1hosttxstartintstMask) != 0
}

const (
	RegisterHostslc1hostintstFieldHostslc1rxudfintstShift = 16
	RegisterHostslc1hostintstFieldHostslc1rxudfintstMask  = 0x10000
)

func (r *RegisterHostslc1hostintstType) GetHostslc1rxudfintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintstFieldHostslc1rxudfintstMask) != 0
}

const (
	RegisterHostslc1hostintstFieldHostslc1txovfintstShift = 17
	RegisterHostslc1hostintstFieldHostslc1txovfintstMask  = 0x20000
)

func (r *RegisterHostslc1hostintstType) GetHostslc1txovfintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintstFieldHostslc1txovfintstMask) != 0
}

const (
	RegisterHostslc1hostintstFieldHostslc1rxpfvalidintstShift = 18
	RegisterHostslc1hostintstFieldHostslc1rxpfvalidintstMask  = 0x40000
)

func (r *RegisterHostslc1hostintstType) GetHostslc1rxpfvalidintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintstFieldHostslc1rxpfvalidintstMask) != 0
}

const (
	RegisterHostslc1hostintstFieldHostslc1extbit0intstShift = 19
	RegisterHostslc1hostintstFieldHostslc1extbit0intstMask  = 0x80000
)

func (r *RegisterHostslc1hostintstType) GetHostslc1extbit0intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintstFieldHostslc1extbit0intstMask) != 0
}

const (
	RegisterHostslc1hostintstFieldHostslc1extbit1intstShift = 20
	RegisterHostslc1hostintstFieldHostslc1extbit1intstMask  = 0x100000
)

func (r *RegisterHostslc1hostintstType) GetHostslc1extbit1intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintstFieldHostslc1extbit1intstMask) != 0
}

const (
	RegisterHostslc1hostintstFieldHostslc1extbit2intstShift = 21
	RegisterHostslc1hostintstFieldHostslc1extbit2intstMask  = 0x200000
)

func (r *RegisterHostslc1hostintstType) GetHostslc1extbit2intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintstFieldHostslc1extbit2intstMask) != 0
}

const (
	RegisterHostslc1hostintstFieldHostslc1extbit3intstShift = 22
	RegisterHostslc1hostintstFieldHostslc1extbit3intstMask  = 0x400000
)

func (r *RegisterHostslc1hostintstType) GetHostslc1extbit3intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintstFieldHostslc1extbit3intstMask) != 0
}

const (
	RegisterHostslc1hostintstFieldHostslc1wifirxnewpacketintstShift = 23
	RegisterHostslc1hostintstFieldHostslc1wifirxnewpacketintstMask  = 0x800000
)

func (r *RegisterHostslc1hostintstType) GetHostslc1wifirxnewpacketintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintstFieldHostslc1wifirxnewpacketintstMask) != 0
}

const (
	RegisterHostslc1hostintstFieldHostslc1hostrdretryintstShift = 24
	RegisterHostslc1hostintstFieldHostslc1hostrdretryintstMask  = 0x1000000
)

func (r *RegisterHostslc1hostintstType) GetHostslc1hostrdretryintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintstFieldHostslc1hostrdretryintstMask) != 0
}

const (
	RegisterHostslc1hostintstFieldHostslc1btrxnewpacketintstShift = 25
	RegisterHostslc1hostintstFieldHostslc1btrxnewpacketintstMask  = 0x2000000
)

func (r *RegisterHostslc1hostintstType) GetHostslc1btrxnewpacketintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintstFieldHostslc1btrxnewpacketintstMask) != 0
}

type RegisterHostslchostpktlenType uint32

func (r *RegisterHostslchostpktlenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslchostpktlenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslchostpktlenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslchostpktlenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslchostpktlenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslchostpktlenFieldHosthostslc0lenShift = 0
	RegisterHostslchostpktlenFieldHosthostslc0lenMask  = 0xfffff
)

func (r *RegisterHostslchostpktlenType) GetHosthostslc0len() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostpktlenFieldHosthostslc0lenMask) >> RegisterHostslchostpktlenFieldHosthostslc0lenShift)
}

const (
	RegisterHostslchostpktlenFieldHosthostslc0lencheckShift = 20
	RegisterHostslchostpktlenFieldHosthostslc0lencheckMask  = 0xfff00000
)

func (r *RegisterHostslchostpktlenType) GetHosthostslc0lencheck() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostpktlenFieldHosthostslc0lencheckMask) >> RegisterHostslchostpktlenFieldHosthostslc0lencheckShift)
}

type RegisterHostslchoststatew0Type uint32

func (r *RegisterHostslchoststatew0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslchoststatew0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslchoststatew0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslchoststatew0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslchoststatew0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslchoststatew0FieldHostslchoststate0Shift = 0
	RegisterHostslchoststatew0FieldHostslchoststate0Mask  = 0xff
)

func (r *RegisterHostslchoststatew0Type) GetHostslchoststate0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchoststatew0FieldHostslchoststate0Mask) >> RegisterHostslchoststatew0FieldHostslchoststate0Shift)
}

const (
	RegisterHostslchoststatew0FieldHostslchoststate1Shift = 8
	RegisterHostslchoststatew0FieldHostslchoststate1Mask  = 0xff00
)

func (r *RegisterHostslchoststatew0Type) GetHostslchoststate1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchoststatew0FieldHostslchoststate1Mask) >> RegisterHostslchoststatew0FieldHostslchoststate1Shift)
}

const (
	RegisterHostslchoststatew0FieldHostslchoststate2Shift = 16
	RegisterHostslchoststatew0FieldHostslchoststate2Mask  = 0xff0000
)

func (r *RegisterHostslchoststatew0Type) GetHostslchoststate2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchoststatew0FieldHostslchoststate2Mask) >> RegisterHostslchoststatew0FieldHostslchoststate2Shift)
}

const (
	RegisterHostslchoststatew0FieldHostslchoststate3Shift = 24
	RegisterHostslchoststatew0FieldHostslchoststate3Mask  = 0xff000000
)

func (r *RegisterHostslchoststatew0Type) GetHostslchoststate3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchoststatew0FieldHostslchoststate3Mask) >> RegisterHostslchoststatew0FieldHostslchoststate3Shift)
}

type RegisterHostslchoststatew1Type uint32

func (r *RegisterHostslchoststatew1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslchoststatew1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslchoststatew1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslchoststatew1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslchoststatew1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslchoststatew1FieldHostslchoststate4Shift = 0
	RegisterHostslchoststatew1FieldHostslchoststate4Mask  = 0xff
)

func (r *RegisterHostslchoststatew1Type) GetHostslchoststate4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchoststatew1FieldHostslchoststate4Mask) >> RegisterHostslchoststatew1FieldHostslchoststate4Shift)
}

const (
	RegisterHostslchoststatew1FieldHostslchoststate5Shift = 8
	RegisterHostslchoststatew1FieldHostslchoststate5Mask  = 0xff00
)

func (r *RegisterHostslchoststatew1Type) GetHostslchoststate5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchoststatew1FieldHostslchoststate5Mask) >> RegisterHostslchoststatew1FieldHostslchoststate5Shift)
}

const (
	RegisterHostslchoststatew1FieldHostslchoststate6Shift = 16
	RegisterHostslchoststatew1FieldHostslchoststate6Mask  = 0xff0000
)

func (r *RegisterHostslchoststatew1Type) GetHostslchoststate6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchoststatew1FieldHostslchoststate6Mask) >> RegisterHostslchoststatew1FieldHostslchoststate6Shift)
}

const (
	RegisterHostslchoststatew1FieldHostslchoststate7Shift = 24
	RegisterHostslchoststatew1FieldHostslchoststate7Mask  = 0xff000000
)

func (r *RegisterHostslchoststatew1Type) GetHostslchoststate7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchoststatew1FieldHostslchoststate7Mask) >> RegisterHostslchoststatew1FieldHostslchoststate7Shift)
}

type RegisterHostslchostconfw0Type uint32

func (r *RegisterHostslchostconfw0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslchostconfw0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslchostconfw0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslchostconfw0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslchostconfw0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslchostconfw0FieldHostslchostconf0Shift = 0
	RegisterHostslchostconfw0FieldHostslchostconf0Mask  = 0xff
)

func (r *RegisterHostslchostconfw0Type) GetHostslchostconf0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw0FieldHostslchostconf0Mask) >> RegisterHostslchostconfw0FieldHostslchostconf0Shift)
}

func (r *RegisterHostslchostconfw0Type) SetHostslchostconf0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw0FieldHostslchostconf0Mask)|(uint32(value)<<RegisterHostslchostconfw0FieldHostslchostconf0Shift))
}

const (
	RegisterHostslchostconfw0FieldHostslchostconf1Shift = 8
	RegisterHostslchostconfw0FieldHostslchostconf1Mask  = 0xff00
)

func (r *RegisterHostslchostconfw0Type) GetHostslchostconf1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw0FieldHostslchostconf1Mask) >> RegisterHostslchostconfw0FieldHostslchostconf1Shift)
}

func (r *RegisterHostslchostconfw0Type) SetHostslchostconf1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw0FieldHostslchostconf1Mask)|(uint32(value)<<RegisterHostslchostconfw0FieldHostslchostconf1Shift))
}

const (
	RegisterHostslchostconfw0FieldHostslchostconf2Shift = 16
	RegisterHostslchostconfw0FieldHostslchostconf2Mask  = 0xff0000
)

func (r *RegisterHostslchostconfw0Type) GetHostslchostconf2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw0FieldHostslchostconf2Mask) >> RegisterHostslchostconfw0FieldHostslchostconf2Shift)
}

func (r *RegisterHostslchostconfw0Type) SetHostslchostconf2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw0FieldHostslchostconf2Mask)|(uint32(value)<<RegisterHostslchostconfw0FieldHostslchostconf2Shift))
}

const (
	RegisterHostslchostconfw0FieldHostslchostconf3Shift = 24
	RegisterHostslchostconfw0FieldHostslchostconf3Mask  = 0xff000000
)

func (r *RegisterHostslchostconfw0Type) GetHostslchostconf3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw0FieldHostslchostconf3Mask) >> RegisterHostslchostconfw0FieldHostslchostconf3Shift)
}

func (r *RegisterHostslchostconfw0Type) SetHostslchostconf3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw0FieldHostslchostconf3Mask)|(uint32(value)<<RegisterHostslchostconfw0FieldHostslchostconf3Shift))
}

type RegisterHostslchostconfw1Type uint32

func (r *RegisterHostslchostconfw1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslchostconfw1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslchostconfw1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslchostconfw1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslchostconfw1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslchostconfw1FieldHostslchostconf4Shift = 0
	RegisterHostslchostconfw1FieldHostslchostconf4Mask  = 0xff
)

func (r *RegisterHostslchostconfw1Type) GetHostslchostconf4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw1FieldHostslchostconf4Mask) >> RegisterHostslchostconfw1FieldHostslchostconf4Shift)
}

func (r *RegisterHostslchostconfw1Type) SetHostslchostconf4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw1FieldHostslchostconf4Mask)|(uint32(value)<<RegisterHostslchostconfw1FieldHostslchostconf4Shift))
}

const (
	RegisterHostslchostconfw1FieldHostslchostconf5Shift = 8
	RegisterHostslchostconfw1FieldHostslchostconf5Mask  = 0xff00
)

func (r *RegisterHostslchostconfw1Type) GetHostslchostconf5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw1FieldHostslchostconf5Mask) >> RegisterHostslchostconfw1FieldHostslchostconf5Shift)
}

func (r *RegisterHostslchostconfw1Type) SetHostslchostconf5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw1FieldHostslchostconf5Mask)|(uint32(value)<<RegisterHostslchostconfw1FieldHostslchostconf5Shift))
}

const (
	RegisterHostslchostconfw1FieldHostslchostconf6Shift = 16
	RegisterHostslchostconfw1FieldHostslchostconf6Mask  = 0xff0000
)

func (r *RegisterHostslchostconfw1Type) GetHostslchostconf6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw1FieldHostslchostconf6Mask) >> RegisterHostslchostconfw1FieldHostslchostconf6Shift)
}

func (r *RegisterHostslchostconfw1Type) SetHostslchostconf6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw1FieldHostslchostconf6Mask)|(uint32(value)<<RegisterHostslchostconfw1FieldHostslchostconf6Shift))
}

const (
	RegisterHostslchostconfw1FieldHostslchostconf7Shift = 24
	RegisterHostslchostconfw1FieldHostslchostconf7Mask  = 0xff000000
)

func (r *RegisterHostslchostconfw1Type) GetHostslchostconf7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw1FieldHostslchostconf7Mask) >> RegisterHostslchostconfw1FieldHostslchostconf7Shift)
}

func (r *RegisterHostslchostconfw1Type) SetHostslchostconf7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw1FieldHostslchostconf7Mask)|(uint32(value)<<RegisterHostslchostconfw1FieldHostslchostconf7Shift))
}

type RegisterHostslchostconfw2Type uint32

func (r *RegisterHostslchostconfw2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslchostconfw2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslchostconfw2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslchostconfw2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslchostconfw2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslchostconfw2FieldHostslchostconf8Shift = 0
	RegisterHostslchostconfw2FieldHostslchostconf8Mask  = 0xff
)

func (r *RegisterHostslchostconfw2Type) GetHostslchostconf8() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw2FieldHostslchostconf8Mask) >> RegisterHostslchostconfw2FieldHostslchostconf8Shift)
}

func (r *RegisterHostslchostconfw2Type) SetHostslchostconf8(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw2FieldHostslchostconf8Mask)|(uint32(value)<<RegisterHostslchostconfw2FieldHostslchostconf8Shift))
}

const (
	RegisterHostslchostconfw2FieldHostslchostconf9Shift = 8
	RegisterHostslchostconfw2FieldHostslchostconf9Mask  = 0xff00
)

func (r *RegisterHostslchostconfw2Type) GetHostslchostconf9() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw2FieldHostslchostconf9Mask) >> RegisterHostslchostconfw2FieldHostslchostconf9Shift)
}

func (r *RegisterHostslchostconfw2Type) SetHostslchostconf9(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw2FieldHostslchostconf9Mask)|(uint32(value)<<RegisterHostslchostconfw2FieldHostslchostconf9Shift))
}

const (
	RegisterHostslchostconfw2FieldHostslchostconf10Shift = 16
	RegisterHostslchostconfw2FieldHostslchostconf10Mask  = 0xff0000
)

func (r *RegisterHostslchostconfw2Type) GetHostslchostconf10() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw2FieldHostslchostconf10Mask) >> RegisterHostslchostconfw2FieldHostslchostconf10Shift)
}

func (r *RegisterHostslchostconfw2Type) SetHostslchostconf10(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw2FieldHostslchostconf10Mask)|(uint32(value)<<RegisterHostslchostconfw2FieldHostslchostconf10Shift))
}

const (
	RegisterHostslchostconfw2FieldHostslchostconf11Shift = 24
	RegisterHostslchostconfw2FieldHostslchostconf11Mask  = 0xff000000
)

func (r *RegisterHostslchostconfw2Type) GetHostslchostconf11() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw2FieldHostslchostconf11Mask) >> RegisterHostslchostconfw2FieldHostslchostconf11Shift)
}

func (r *RegisterHostslchostconfw2Type) SetHostslchostconf11(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw2FieldHostslchostconf11Mask)|(uint32(value)<<RegisterHostslchostconfw2FieldHostslchostconf11Shift))
}

type RegisterHostslchostconfw3Type uint32

func (r *RegisterHostslchostconfw3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslchostconfw3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslchostconfw3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslchostconfw3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslchostconfw3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslchostconfw3FieldHostslchostconf12Shift = 0
	RegisterHostslchostconfw3FieldHostslchostconf12Mask  = 0xff
)

func (r *RegisterHostslchostconfw3Type) GetHostslchostconf12() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw3FieldHostslchostconf12Mask) >> RegisterHostslchostconfw3FieldHostslchostconf12Shift)
}

func (r *RegisterHostslchostconfw3Type) SetHostslchostconf12(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw3FieldHostslchostconf12Mask)|(uint32(value)<<RegisterHostslchostconfw3FieldHostslchostconf12Shift))
}

const (
	RegisterHostslchostconfw3FieldHostslchostconf13Shift = 8
	RegisterHostslchostconfw3FieldHostslchostconf13Mask  = 0xff00
)

func (r *RegisterHostslchostconfw3Type) GetHostslchostconf13() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw3FieldHostslchostconf13Mask) >> RegisterHostslchostconfw3FieldHostslchostconf13Shift)
}

func (r *RegisterHostslchostconfw3Type) SetHostslchostconf13(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw3FieldHostslchostconf13Mask)|(uint32(value)<<RegisterHostslchostconfw3FieldHostslchostconf13Shift))
}

const (
	RegisterHostslchostconfw3FieldHostslchostconf14Shift = 16
	RegisterHostslchostconfw3FieldHostslchostconf14Mask  = 0xff0000
)

func (r *RegisterHostslchostconfw3Type) GetHostslchostconf14() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw3FieldHostslchostconf14Mask) >> RegisterHostslchostconfw3FieldHostslchostconf14Shift)
}

func (r *RegisterHostslchostconfw3Type) SetHostslchostconf14(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw3FieldHostslchostconf14Mask)|(uint32(value)<<RegisterHostslchostconfw3FieldHostslchostconf14Shift))
}

const (
	RegisterHostslchostconfw3FieldHostslchostconf15Shift = 24
	RegisterHostslchostconfw3FieldHostslchostconf15Mask  = 0xff000000
)

func (r *RegisterHostslchostconfw3Type) GetHostslchostconf15() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw3FieldHostslchostconf15Mask) >> RegisterHostslchostconfw3FieldHostslchostconf15Shift)
}

func (r *RegisterHostslchostconfw3Type) SetHostslchostconf15(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw3FieldHostslchostconf15Mask)|(uint32(value)<<RegisterHostslchostconfw3FieldHostslchostconf15Shift))
}

type RegisterHostslchostconfw4Type uint32

func (r *RegisterHostslchostconfw4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslchostconfw4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslchostconfw4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslchostconfw4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslchostconfw4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslchostconfw4FieldHostslchostconf16Shift = 0
	RegisterHostslchostconfw4FieldHostslchostconf16Mask  = 0xff
)

// GetHostslchostconf16 SLC timeout value
func (r *RegisterHostslchostconfw4Type) GetHostslchostconf16() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw4FieldHostslchostconf16Mask) >> RegisterHostslchostconfw4FieldHostslchostconf16Shift)
}

// SetHostslchostconf16 SLC timeout value
func (r *RegisterHostslchostconfw4Type) SetHostslchostconf16(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw4FieldHostslchostconf16Mask)|(uint32(value)<<RegisterHostslchostconfw4FieldHostslchostconf16Shift))
}

const (
	RegisterHostslchostconfw4FieldHostslchostconf17Shift = 8
	RegisterHostslchostconfw4FieldHostslchostconf17Mask  = 0xff00
)

// GetHostslchostconf17 SLC timeout enable
func (r *RegisterHostslchostconfw4Type) GetHostslchostconf17() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw4FieldHostslchostconf17Mask) >> RegisterHostslchostconfw4FieldHostslchostconf17Shift)
}

// SetHostslchostconf17 SLC timeout enable
func (r *RegisterHostslchostconfw4Type) SetHostslchostconf17(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw4FieldHostslchostconf17Mask)|(uint32(value)<<RegisterHostslchostconfw4FieldHostslchostconf17Shift))
}

const (
	RegisterHostslchostconfw4FieldHostslchostconf18Shift = 16
	RegisterHostslchostconfw4FieldHostslchostconf18Mask  = 0xff0000
)

func (r *RegisterHostslchostconfw4Type) GetHostslchostconf18() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw4FieldHostslchostconf18Mask) >> RegisterHostslchostconfw4FieldHostslchostconf18Shift)
}

func (r *RegisterHostslchostconfw4Type) SetHostslchostconf18(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw4FieldHostslchostconf18Mask)|(uint32(value)<<RegisterHostslchostconfw4FieldHostslchostconf18Shift))
}

const (
	RegisterHostslchostconfw4FieldHostslchostconf19Shift = 24
	RegisterHostslchostconfw4FieldHostslchostconf19Mask  = 0xff000000
)

// GetHostslchostconf19 Interrupt to target CPU
func (r *RegisterHostslchostconfw4Type) GetHostslchostconf19() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw4FieldHostslchostconf19Mask) >> RegisterHostslchostconfw4FieldHostslchostconf19Shift)
}

// SetHostslchostconf19 Interrupt to target CPU
func (r *RegisterHostslchostconfw4Type) SetHostslchostconf19(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw4FieldHostslchostconf19Mask)|(uint32(value)<<RegisterHostslchostconfw4FieldHostslchostconf19Shift))
}

type RegisterHostslchostconfw5Type uint32

func (r *RegisterHostslchostconfw5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslchostconfw5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslchostconfw5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslchostconfw5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslchostconfw5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslchostconfw5FieldHostslchostconf20Shift = 0
	RegisterHostslchostconfw5FieldHostslchostconf20Mask  = 0xff
)

func (r *RegisterHostslchostconfw5Type) GetHostslchostconf20() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw5FieldHostslchostconf20Mask) >> RegisterHostslchostconfw5FieldHostslchostconf20Shift)
}

func (r *RegisterHostslchostconfw5Type) SetHostslchostconf20(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw5FieldHostslchostconf20Mask)|(uint32(value)<<RegisterHostslchostconfw5FieldHostslchostconf20Shift))
}

const (
	RegisterHostslchostconfw5FieldHostslchostconf21Shift = 8
	RegisterHostslchostconfw5FieldHostslchostconf21Mask  = 0xff00
)

func (r *RegisterHostslchostconfw5Type) GetHostslchostconf21() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw5FieldHostslchostconf21Mask) >> RegisterHostslchostconfw5FieldHostslchostconf21Shift)
}

func (r *RegisterHostslchostconfw5Type) SetHostslchostconf21(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw5FieldHostslchostconf21Mask)|(uint32(value)<<RegisterHostslchostconfw5FieldHostslchostconf21Shift))
}

const (
	RegisterHostslchostconfw5FieldHostslchostconf22Shift = 16
	RegisterHostslchostconfw5FieldHostslchostconf22Mask  = 0xff0000
)

func (r *RegisterHostslchostconfw5Type) GetHostslchostconf22() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw5FieldHostslchostconf22Mask) >> RegisterHostslchostconfw5FieldHostslchostconf22Shift)
}

func (r *RegisterHostslchostconfw5Type) SetHostslchostconf22(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw5FieldHostslchostconf22Mask)|(uint32(value)<<RegisterHostslchostconfw5FieldHostslchostconf22Shift))
}

const (
	RegisterHostslchostconfw5FieldHostslchostconf23Shift = 24
	RegisterHostslchostconfw5FieldHostslchostconf23Mask  = 0xff000000
)

func (r *RegisterHostslchostconfw5Type) GetHostslchostconf23() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw5FieldHostslchostconf23Mask) >> RegisterHostslchostconfw5FieldHostslchostconf23Shift)
}

func (r *RegisterHostslchostconfw5Type) SetHostslchostconf23(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw5FieldHostslchostconf23Mask)|(uint32(value)<<RegisterHostslchostconfw5FieldHostslchostconf23Shift))
}

type RegisterHostslchostwincmdType uint32

func (r *RegisterHostslchostwincmdType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslchostwincmdType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslchostwincmdType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslchostwincmdType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslchostwincmdType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterHostslchostconfw6Type uint32

func (r *RegisterHostslchostconfw6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslchostconfw6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslchostconfw6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslchostconfw6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslchostconfw6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslchostconfw6FieldHostslchostconf24Shift = 0
	RegisterHostslchostconfw6FieldHostslchostconf24Mask  = 0xff
)

func (r *RegisterHostslchostconfw6Type) GetHostslchostconf24() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw6FieldHostslchostconf24Mask) >> RegisterHostslchostconfw6FieldHostslchostconf24Shift)
}

func (r *RegisterHostslchostconfw6Type) SetHostslchostconf24(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw6FieldHostslchostconf24Mask)|(uint32(value)<<RegisterHostslchostconfw6FieldHostslchostconf24Shift))
}

const (
	RegisterHostslchostconfw6FieldHostslchostconf25Shift = 8
	RegisterHostslchostconfw6FieldHostslchostconf25Mask  = 0xff00
)

func (r *RegisterHostslchostconfw6Type) GetHostslchostconf25() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw6FieldHostslchostconf25Mask) >> RegisterHostslchostconfw6FieldHostslchostconf25Shift)
}

func (r *RegisterHostslchostconfw6Type) SetHostslchostconf25(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw6FieldHostslchostconf25Mask)|(uint32(value)<<RegisterHostslchostconfw6FieldHostslchostconf25Shift))
}

const (
	RegisterHostslchostconfw6FieldHostslchostconf26Shift = 16
	RegisterHostslchostconfw6FieldHostslchostconf26Mask  = 0xff0000
)

func (r *RegisterHostslchostconfw6Type) GetHostslchostconf26() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw6FieldHostslchostconf26Mask) >> RegisterHostslchostconfw6FieldHostslchostconf26Shift)
}

func (r *RegisterHostslchostconfw6Type) SetHostslchostconf26(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw6FieldHostslchostconf26Mask)|(uint32(value)<<RegisterHostslchostconfw6FieldHostslchostconf26Shift))
}

const (
	RegisterHostslchostconfw6FieldHostslchostconf27Shift = 24
	RegisterHostslchostconfw6FieldHostslchostconf27Mask  = 0xff000000
)

func (r *RegisterHostslchostconfw6Type) GetHostslchostconf27() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw6FieldHostslchostconf27Mask) >> RegisterHostslchostconfw6FieldHostslchostconf27Shift)
}

func (r *RegisterHostslchostconfw6Type) SetHostslchostconf27(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw6FieldHostslchostconf27Mask)|(uint32(value)<<RegisterHostslchostconfw6FieldHostslchostconf27Shift))
}

type RegisterHostslchostconfw7Type uint32

func (r *RegisterHostslchostconfw7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslchostconfw7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslchostconfw7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslchostconfw7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslchostconfw7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslchostconfw7FieldHostslchostconf28Shift = 0
	RegisterHostslchostconfw7FieldHostslchostconf28Mask  = 0xff
)

func (r *RegisterHostslchostconfw7Type) GetHostslchostconf28() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw7FieldHostslchostconf28Mask) >> RegisterHostslchostconfw7FieldHostslchostconf28Shift)
}

func (r *RegisterHostslchostconfw7Type) SetHostslchostconf28(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw7FieldHostslchostconf28Mask)|(uint32(value)<<RegisterHostslchostconfw7FieldHostslchostconf28Shift))
}

const (
	RegisterHostslchostconfw7FieldHostslchostconf29Shift = 8
	RegisterHostslchostconfw7FieldHostslchostconf29Mask  = 0xff00
)

func (r *RegisterHostslchostconfw7Type) GetHostslchostconf29() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw7FieldHostslchostconf29Mask) >> RegisterHostslchostconfw7FieldHostslchostconf29Shift)
}

func (r *RegisterHostslchostconfw7Type) SetHostslchostconf29(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw7FieldHostslchostconf29Mask)|(uint32(value)<<RegisterHostslchostconfw7FieldHostslchostconf29Shift))
}

const (
	RegisterHostslchostconfw7FieldHostslchostconf30Shift = 16
	RegisterHostslchostconfw7FieldHostslchostconf30Mask  = 0xff0000
)

func (r *RegisterHostslchostconfw7Type) GetHostslchostconf30() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw7FieldHostslchostconf30Mask) >> RegisterHostslchostconfw7FieldHostslchostconf30Shift)
}

func (r *RegisterHostslchostconfw7Type) SetHostslchostconf30(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw7FieldHostslchostconf30Mask)|(uint32(value)<<RegisterHostslchostconfw7FieldHostslchostconf30Shift))
}

const (
	RegisterHostslchostconfw7FieldHostslchostconf31Shift = 24
	RegisterHostslchostconfw7FieldHostslchostconf31Mask  = 0xff000000
)

func (r *RegisterHostslchostconfw7Type) GetHostslchostconf31() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw7FieldHostslchostconf31Mask) >> RegisterHostslchostconfw7FieldHostslchostconf31Shift)
}

func (r *RegisterHostslchostconfw7Type) SetHostslchostconf31(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw7FieldHostslchostconf31Mask)|(uint32(value)<<RegisterHostslchostconfw7FieldHostslchostconf31Shift))
}

type RegisterHostslchostpktlen0Type uint32

func (r *RegisterHostslchostpktlen0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslchostpktlen0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslchostpktlen0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslchostpktlen0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslchostpktlen0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslchostpktlen0FieldHosthostslc0len0Shift = 0
	RegisterHostslchostpktlen0FieldHosthostslc0len0Mask  = 0xfffff
)

func (r *RegisterHostslchostpktlen0Type) GetHosthostslc0len0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostpktlen0FieldHosthostslc0len0Mask) >> RegisterHostslchostpktlen0FieldHosthostslc0len0Shift)
}

type RegisterHostslchostpktlen1Type uint32

func (r *RegisterHostslchostpktlen1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslchostpktlen1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslchostpktlen1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslchostpktlen1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslchostpktlen1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslchostpktlen1FieldHosthostslc0len1Shift = 0
	RegisterHostslchostpktlen1FieldHosthostslc0len1Mask  = 0xfffff
)

func (r *RegisterHostslchostpktlen1Type) GetHosthostslc0len1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostpktlen1FieldHosthostslc0len1Mask) >> RegisterHostslchostpktlen1FieldHosthostslc0len1Shift)
}

type RegisterHostslchostpktlen2Type uint32

func (r *RegisterHostslchostpktlen2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslchostpktlen2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslchostpktlen2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslchostpktlen2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslchostpktlen2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslchostpktlen2FieldHosthostslc0len2Shift = 0
	RegisterHostslchostpktlen2FieldHosthostslc0len2Mask  = 0xfffff
)

func (r *RegisterHostslchostpktlen2Type) GetHosthostslc0len2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostpktlen2FieldHosthostslc0len2Mask) >> RegisterHostslchostpktlen2FieldHosthostslc0len2Shift)
}

type RegisterHostslchostconfw8Type uint32

func (r *RegisterHostslchostconfw8Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslchostconfw8Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslchostconfw8Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslchostconfw8Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslchostconfw8Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslchostconfw8FieldHostslchostconf32Shift = 0
	RegisterHostslchostconfw8FieldHostslchostconf32Mask  = 0xff
)

func (r *RegisterHostslchostconfw8Type) GetHostslchostconf32() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw8FieldHostslchostconf32Mask) >> RegisterHostslchostconfw8FieldHostslchostconf32Shift)
}

func (r *RegisterHostslchostconfw8Type) SetHostslchostconf32(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw8FieldHostslchostconf32Mask)|(uint32(value)<<RegisterHostslchostconfw8FieldHostslchostconf32Shift))
}

const (
	RegisterHostslchostconfw8FieldHostslchostconf33Shift = 8
	RegisterHostslchostconfw8FieldHostslchostconf33Mask  = 0xff00
)

func (r *RegisterHostslchostconfw8Type) GetHostslchostconf33() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw8FieldHostslchostconf33Mask) >> RegisterHostslchostconfw8FieldHostslchostconf33Shift)
}

func (r *RegisterHostslchostconfw8Type) SetHostslchostconf33(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw8FieldHostslchostconf33Mask)|(uint32(value)<<RegisterHostslchostconfw8FieldHostslchostconf33Shift))
}

const (
	RegisterHostslchostconfw8FieldHostslchostconf34Shift = 16
	RegisterHostslchostconfw8FieldHostslchostconf34Mask  = 0xff0000
)

func (r *RegisterHostslchostconfw8Type) GetHostslchostconf34() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw8FieldHostslchostconf34Mask) >> RegisterHostslchostconfw8FieldHostslchostconf34Shift)
}

func (r *RegisterHostslchostconfw8Type) SetHostslchostconf34(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw8FieldHostslchostconf34Mask)|(uint32(value)<<RegisterHostslchostconfw8FieldHostslchostconf34Shift))
}

const (
	RegisterHostslchostconfw8FieldHostslchostconf35Shift = 24
	RegisterHostslchostconfw8FieldHostslchostconf35Mask  = 0xff000000
)

func (r *RegisterHostslchostconfw8Type) GetHostslchostconf35() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw8FieldHostslchostconf35Mask) >> RegisterHostslchostconfw8FieldHostslchostconf35Shift)
}

func (r *RegisterHostslchostconfw8Type) SetHostslchostconf35(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw8FieldHostslchostconf35Mask)|(uint32(value)<<RegisterHostslchostconfw8FieldHostslchostconf35Shift))
}

type RegisterHostslchostconfw9Type uint32

func (r *RegisterHostslchostconfw9Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslchostconfw9Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslchostconfw9Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslchostconfw9Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslchostconfw9Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslchostconfw9FieldHostslchostconf36Shift = 0
	RegisterHostslchostconfw9FieldHostslchostconf36Mask  = 0xff
)

func (r *RegisterHostslchostconfw9Type) GetHostslchostconf36() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw9FieldHostslchostconf36Mask) >> RegisterHostslchostconfw9FieldHostslchostconf36Shift)
}

func (r *RegisterHostslchostconfw9Type) SetHostslchostconf36(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw9FieldHostslchostconf36Mask)|(uint32(value)<<RegisterHostslchostconfw9FieldHostslchostconf36Shift))
}

const (
	RegisterHostslchostconfw9FieldHostslchostconf37Shift = 8
	RegisterHostslchostconfw9FieldHostslchostconf37Mask  = 0xff00
)

func (r *RegisterHostslchostconfw9Type) GetHostslchostconf37() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw9FieldHostslchostconf37Mask) >> RegisterHostslchostconfw9FieldHostslchostconf37Shift)
}

func (r *RegisterHostslchostconfw9Type) SetHostslchostconf37(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw9FieldHostslchostconf37Mask)|(uint32(value)<<RegisterHostslchostconfw9FieldHostslchostconf37Shift))
}

const (
	RegisterHostslchostconfw9FieldHostslchostconf38Shift = 16
	RegisterHostslchostconfw9FieldHostslchostconf38Mask  = 0xff0000
)

func (r *RegisterHostslchostconfw9Type) GetHostslchostconf38() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw9FieldHostslchostconf38Mask) >> RegisterHostslchostconfw9FieldHostslchostconf38Shift)
}

func (r *RegisterHostslchostconfw9Type) SetHostslchostconf38(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw9FieldHostslchostconf38Mask)|(uint32(value)<<RegisterHostslchostconfw9FieldHostslchostconf38Shift))
}

const (
	RegisterHostslchostconfw9FieldHostslchostconf39Shift = 24
	RegisterHostslchostconfw9FieldHostslchostconf39Mask  = 0xff000000
)

func (r *RegisterHostslchostconfw9Type) GetHostslchostconf39() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw9FieldHostslchostconf39Mask) >> RegisterHostslchostconfw9FieldHostslchostconf39Shift)
}

func (r *RegisterHostslchostconfw9Type) SetHostslchostconf39(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw9FieldHostslchostconf39Mask)|(uint32(value)<<RegisterHostslchostconfw9FieldHostslchostconf39Shift))
}

type RegisterHostslchostconfw10Type uint32

func (r *RegisterHostslchostconfw10Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslchostconfw10Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslchostconfw10Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslchostconfw10Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslchostconfw10Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslchostconfw10FieldHostslchostconf40Shift = 0
	RegisterHostslchostconfw10FieldHostslchostconf40Mask  = 0xff
)

func (r *RegisterHostslchostconfw10Type) GetHostslchostconf40() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw10FieldHostslchostconf40Mask) >> RegisterHostslchostconfw10FieldHostslchostconf40Shift)
}

func (r *RegisterHostslchostconfw10Type) SetHostslchostconf40(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw10FieldHostslchostconf40Mask)|(uint32(value)<<RegisterHostslchostconfw10FieldHostslchostconf40Shift))
}

const (
	RegisterHostslchostconfw10FieldHostslchostconf41Shift = 8
	RegisterHostslchostconfw10FieldHostslchostconf41Mask  = 0xff00
)

func (r *RegisterHostslchostconfw10Type) GetHostslchostconf41() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw10FieldHostslchostconf41Mask) >> RegisterHostslchostconfw10FieldHostslchostconf41Shift)
}

func (r *RegisterHostslchostconfw10Type) SetHostslchostconf41(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw10FieldHostslchostconf41Mask)|(uint32(value)<<RegisterHostslchostconfw10FieldHostslchostconf41Shift))
}

const (
	RegisterHostslchostconfw10FieldHostslchostconf42Shift = 16
	RegisterHostslchostconfw10FieldHostslchostconf42Mask  = 0xff0000
)

func (r *RegisterHostslchostconfw10Type) GetHostslchostconf42() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw10FieldHostslchostconf42Mask) >> RegisterHostslchostconfw10FieldHostslchostconf42Shift)
}

func (r *RegisterHostslchostconfw10Type) SetHostslchostconf42(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw10FieldHostslchostconf42Mask)|(uint32(value)<<RegisterHostslchostconfw10FieldHostslchostconf42Shift))
}

const (
	RegisterHostslchostconfw10FieldHostslchostconf43Shift = 24
	RegisterHostslchostconfw10FieldHostslchostconf43Mask  = 0xff000000
)

func (r *RegisterHostslchostconfw10Type) GetHostslchostconf43() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw10FieldHostslchostconf43Mask) >> RegisterHostslchostconfw10FieldHostslchostconf43Shift)
}

func (r *RegisterHostslchostconfw10Type) SetHostslchostconf43(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw10FieldHostslchostconf43Mask)|(uint32(value)<<RegisterHostslchostconfw10FieldHostslchostconf43Shift))
}

type RegisterHostslchostconfw11Type uint32

func (r *RegisterHostslchostconfw11Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslchostconfw11Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslchostconfw11Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslchostconfw11Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslchostconfw11Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslchostconfw11FieldHostslchostconf44Shift = 0
	RegisterHostslchostconfw11FieldHostslchostconf44Mask  = 0xff
)

func (r *RegisterHostslchostconfw11Type) GetHostslchostconf44() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw11FieldHostslchostconf44Mask) >> RegisterHostslchostconfw11FieldHostslchostconf44Shift)
}

func (r *RegisterHostslchostconfw11Type) SetHostslchostconf44(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw11FieldHostslchostconf44Mask)|(uint32(value)<<RegisterHostslchostconfw11FieldHostslchostconf44Shift))
}

const (
	RegisterHostslchostconfw11FieldHostslchostconf45Shift = 8
	RegisterHostslchostconfw11FieldHostslchostconf45Mask  = 0xff00
)

func (r *RegisterHostslchostconfw11Type) GetHostslchostconf45() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw11FieldHostslchostconf45Mask) >> RegisterHostslchostconfw11FieldHostslchostconf45Shift)
}

func (r *RegisterHostslchostconfw11Type) SetHostslchostconf45(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw11FieldHostslchostconf45Mask)|(uint32(value)<<RegisterHostslchostconfw11FieldHostslchostconf45Shift))
}

const (
	RegisterHostslchostconfw11FieldHostslchostconf46Shift = 16
	RegisterHostslchostconfw11FieldHostslchostconf46Mask  = 0xff0000
)

func (r *RegisterHostslchostconfw11Type) GetHostslchostconf46() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw11FieldHostslchostconf46Mask) >> RegisterHostslchostconfw11FieldHostslchostconf46Shift)
}

func (r *RegisterHostslchostconfw11Type) SetHostslchostconf46(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw11FieldHostslchostconf46Mask)|(uint32(value)<<RegisterHostslchostconfw11FieldHostslchostconf46Shift))
}

const (
	RegisterHostslchostconfw11FieldHostslchostconf47Shift = 24
	RegisterHostslchostconfw11FieldHostslchostconf47Mask  = 0xff000000
)

func (r *RegisterHostslchostconfw11Type) GetHostslchostconf47() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw11FieldHostslchostconf47Mask) >> RegisterHostslchostconfw11FieldHostslchostconf47Shift)
}

func (r *RegisterHostslchostconfw11Type) SetHostslchostconf47(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw11FieldHostslchostconf47Mask)|(uint32(value)<<RegisterHostslchostconfw11FieldHostslchostconf47Shift))
}

type RegisterHostslchostconfw12Type uint32

func (r *RegisterHostslchostconfw12Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslchostconfw12Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslchostconfw12Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslchostconfw12Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslchostconfw12Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslchostconfw12FieldHostslchostconf48Shift = 0
	RegisterHostslchostconfw12FieldHostslchostconf48Mask  = 0xff
)

func (r *RegisterHostslchostconfw12Type) GetHostslchostconf48() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw12FieldHostslchostconf48Mask) >> RegisterHostslchostconfw12FieldHostslchostconf48Shift)
}

func (r *RegisterHostslchostconfw12Type) SetHostslchostconf48(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw12FieldHostslchostconf48Mask)|(uint32(value)<<RegisterHostslchostconfw12FieldHostslchostconf48Shift))
}

const (
	RegisterHostslchostconfw12FieldHostslchostconf49Shift = 8
	RegisterHostslchostconfw12FieldHostslchostconf49Mask  = 0xff00
)

func (r *RegisterHostslchostconfw12Type) GetHostslchostconf49() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw12FieldHostslchostconf49Mask) >> RegisterHostslchostconfw12FieldHostslchostconf49Shift)
}

func (r *RegisterHostslchostconfw12Type) SetHostslchostconf49(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw12FieldHostslchostconf49Mask)|(uint32(value)<<RegisterHostslchostconfw12FieldHostslchostconf49Shift))
}

const (
	RegisterHostslchostconfw12FieldHostslchostconf50Shift = 16
	RegisterHostslchostconfw12FieldHostslchostconf50Mask  = 0xff0000
)

func (r *RegisterHostslchostconfw12Type) GetHostslchostconf50() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw12FieldHostslchostconf50Mask) >> RegisterHostslchostconfw12FieldHostslchostconf50Shift)
}

func (r *RegisterHostslchostconfw12Type) SetHostslchostconf50(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw12FieldHostslchostconf50Mask)|(uint32(value)<<RegisterHostslchostconfw12FieldHostslchostconf50Shift))
}

const (
	RegisterHostslchostconfw12FieldHostslchostconf51Shift = 24
	RegisterHostslchostconfw12FieldHostslchostconf51Mask  = 0xff000000
)

func (r *RegisterHostslchostconfw12Type) GetHostslchostconf51() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw12FieldHostslchostconf51Mask) >> RegisterHostslchostconfw12FieldHostslchostconf51Shift)
}

func (r *RegisterHostslchostconfw12Type) SetHostslchostconf51(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw12FieldHostslchostconf51Mask)|(uint32(value)<<RegisterHostslchostconfw12FieldHostslchostconf51Shift))
}

type RegisterHostslchostconfw13Type uint32

func (r *RegisterHostslchostconfw13Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslchostconfw13Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslchostconfw13Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslchostconfw13Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslchostconfw13Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslchostconfw13FieldHostslchostconf52Shift = 0
	RegisterHostslchostconfw13FieldHostslchostconf52Mask  = 0xff
)

func (r *RegisterHostslchostconfw13Type) GetHostslchostconf52() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw13FieldHostslchostconf52Mask) >> RegisterHostslchostconfw13FieldHostslchostconf52Shift)
}

func (r *RegisterHostslchostconfw13Type) SetHostslchostconf52(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw13FieldHostslchostconf52Mask)|(uint32(value)<<RegisterHostslchostconfw13FieldHostslchostconf52Shift))
}

const (
	RegisterHostslchostconfw13FieldHostslchostconf53Shift = 8
	RegisterHostslchostconfw13FieldHostslchostconf53Mask  = 0xff00
)

func (r *RegisterHostslchostconfw13Type) GetHostslchostconf53() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw13FieldHostslchostconf53Mask) >> RegisterHostslchostconfw13FieldHostslchostconf53Shift)
}

func (r *RegisterHostslchostconfw13Type) SetHostslchostconf53(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw13FieldHostslchostconf53Mask)|(uint32(value)<<RegisterHostslchostconfw13FieldHostslchostconf53Shift))
}

const (
	RegisterHostslchostconfw13FieldHostslchostconf54Shift = 16
	RegisterHostslchostconfw13FieldHostslchostconf54Mask  = 0xff0000
)

func (r *RegisterHostslchostconfw13Type) GetHostslchostconf54() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw13FieldHostslchostconf54Mask) >> RegisterHostslchostconfw13FieldHostslchostconf54Shift)
}

func (r *RegisterHostslchostconfw13Type) SetHostslchostconf54(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw13FieldHostslchostconf54Mask)|(uint32(value)<<RegisterHostslchostconfw13FieldHostslchostconf54Shift))
}

const (
	RegisterHostslchostconfw13FieldHostslchostconf55Shift = 24
	RegisterHostslchostconfw13FieldHostslchostconf55Mask  = 0xff000000
)

func (r *RegisterHostslchostconfw13Type) GetHostslchostconf55() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw13FieldHostslchostconf55Mask) >> RegisterHostslchostconfw13FieldHostslchostconf55Shift)
}

func (r *RegisterHostslchostconfw13Type) SetHostslchostconf55(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw13FieldHostslchostconf55Mask)|(uint32(value)<<RegisterHostslchostconfw13FieldHostslchostconf55Shift))
}

type RegisterHostslchostconfw14Type uint32

func (r *RegisterHostslchostconfw14Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslchostconfw14Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslchostconfw14Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslchostconfw14Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslchostconfw14Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslchostconfw14FieldHostslchostconf56Shift = 0
	RegisterHostslchostconfw14FieldHostslchostconf56Mask  = 0xff
)

func (r *RegisterHostslchostconfw14Type) GetHostslchostconf56() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw14FieldHostslchostconf56Mask) >> RegisterHostslchostconfw14FieldHostslchostconf56Shift)
}

func (r *RegisterHostslchostconfw14Type) SetHostslchostconf56(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw14FieldHostslchostconf56Mask)|(uint32(value)<<RegisterHostslchostconfw14FieldHostslchostconf56Shift))
}

const (
	RegisterHostslchostconfw14FieldHostslchostconf57Shift = 8
	RegisterHostslchostconfw14FieldHostslchostconf57Mask  = 0xff00
)

func (r *RegisterHostslchostconfw14Type) GetHostslchostconf57() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw14FieldHostslchostconf57Mask) >> RegisterHostslchostconfw14FieldHostslchostconf57Shift)
}

func (r *RegisterHostslchostconfw14Type) SetHostslchostconf57(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw14FieldHostslchostconf57Mask)|(uint32(value)<<RegisterHostslchostconfw14FieldHostslchostconf57Shift))
}

const (
	RegisterHostslchostconfw14FieldHostslchostconf58Shift = 16
	RegisterHostslchostconfw14FieldHostslchostconf58Mask  = 0xff0000
)

func (r *RegisterHostslchostconfw14Type) GetHostslchostconf58() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw14FieldHostslchostconf58Mask) >> RegisterHostslchostconfw14FieldHostslchostconf58Shift)
}

func (r *RegisterHostslchostconfw14Type) SetHostslchostconf58(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw14FieldHostslchostconf58Mask)|(uint32(value)<<RegisterHostslchostconfw14FieldHostslchostconf58Shift))
}

const (
	RegisterHostslchostconfw14FieldHostslchostconf59Shift = 24
	RegisterHostslchostconfw14FieldHostslchostconf59Mask  = 0xff000000
)

func (r *RegisterHostslchostconfw14Type) GetHostslchostconf59() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw14FieldHostslchostconf59Mask) >> RegisterHostslchostconfw14FieldHostslchostconf59Shift)
}

func (r *RegisterHostslchostconfw14Type) SetHostslchostconf59(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw14FieldHostslchostconf59Mask)|(uint32(value)<<RegisterHostslchostconfw14FieldHostslchostconf59Shift))
}

type RegisterHostslchostconfw15Type uint32

func (r *RegisterHostslchostconfw15Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslchostconfw15Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslchostconfw15Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslchostconfw15Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslchostconfw15Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslchostconfw15FieldHostslchostconf60Shift = 0
	RegisterHostslchostconfw15FieldHostslchostconf60Mask  = 0xff
)

func (r *RegisterHostslchostconfw15Type) GetHostslchostconf60() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw15FieldHostslchostconf60Mask) >> RegisterHostslchostconfw15FieldHostslchostconf60Shift)
}

func (r *RegisterHostslchostconfw15Type) SetHostslchostconf60(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw15FieldHostslchostconf60Mask)|(uint32(value)<<RegisterHostslchostconfw15FieldHostslchostconf60Shift))
}

const (
	RegisterHostslchostconfw15FieldHostslchostconf61Shift = 8
	RegisterHostslchostconfw15FieldHostslchostconf61Mask  = 0xff00
)

func (r *RegisterHostslchostconfw15Type) GetHostslchostconf61() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw15FieldHostslchostconf61Mask) >> RegisterHostslchostconfw15FieldHostslchostconf61Shift)
}

func (r *RegisterHostslchostconfw15Type) SetHostslchostconf61(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw15FieldHostslchostconf61Mask)|(uint32(value)<<RegisterHostslchostconfw15FieldHostslchostconf61Shift))
}

const (
	RegisterHostslchostconfw15FieldHostslchostconf62Shift = 16
	RegisterHostslchostconfw15FieldHostslchostconf62Mask  = 0xff0000
)

func (r *RegisterHostslchostconfw15Type) GetHostslchostconf62() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw15FieldHostslchostconf62Mask) >> RegisterHostslchostconfw15FieldHostslchostconf62Shift)
}

func (r *RegisterHostslchostconfw15Type) SetHostslchostconf62(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw15FieldHostslchostconf62Mask)|(uint32(value)<<RegisterHostslchostconfw15FieldHostslchostconf62Shift))
}

const (
	RegisterHostslchostconfw15FieldHostslchostconf63Shift = 24
	RegisterHostslchostconfw15FieldHostslchostconf63Mask  = 0xff000000
)

func (r *RegisterHostslchostconfw15Type) GetHostslchostconf63() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfw15FieldHostslchostconf63Mask) >> RegisterHostslchostconfw15FieldHostslchostconf63Shift)
}

func (r *RegisterHostslchostconfw15Type) SetHostslchostconf63(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfw15FieldHostslchostconf63Mask)|(uint32(value)<<RegisterHostslchostconfw15FieldHostslchostconf63Shift))
}

type RegisterHostslchostchecksum0Type uint32

func (r *RegisterHostslchostchecksum0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslchostchecksum0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslchostchecksum0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslchostchecksum0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslchostchecksum0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslchostchecksum0FieldHostslchostchecksum0Shift = 0
	RegisterHostslchostchecksum0FieldHostslchostchecksum0Mask  = 0xffffffff
)

func (r *RegisterHostslchostchecksum0Type) GetHostslchostchecksum0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostchecksum0FieldHostslchostchecksum0Mask) >> RegisterHostslchostchecksum0FieldHostslchostchecksum0Shift)
}

type RegisterHostslchostchecksum1Type uint32

func (r *RegisterHostslchostchecksum1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslchostchecksum1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslchostchecksum1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslchostchecksum1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslchostchecksum1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslchostchecksum1FieldHostslchostchecksum1Shift = 0
	RegisterHostslchostchecksum1FieldHostslchostchecksum1Mask  = 0xffffffff
)

func (r *RegisterHostslchostchecksum1Type) GetHostslchostchecksum1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostchecksum1FieldHostslchostchecksum1Mask) >> RegisterHostslchostchecksum1FieldHostslchostchecksum1Shift)
}

type RegisterHostslc1hosttokenrdataType uint32

func (r *RegisterHostslc1hosttokenrdataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslc1hosttokenrdataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslc1hosttokenrdataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslc1hosttokenrdataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslc1hosttokenrdataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslc1hosttokenrdataFieldHostslc1token0Shift = 0
	RegisterHostslc1hosttokenrdataFieldHostslc1token0Mask  = 0xfff
)

func (r *RegisterHostslc1hosttokenrdataType) GetHostslc1token0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hosttokenrdataFieldHostslc1token0Mask) >> RegisterHostslc1hosttokenrdataFieldHostslc1token0Shift)
}

const (
	RegisterHostslc1hosttokenrdataFieldHostslc1rxpfvalidShift = 12
	RegisterHostslc1hosttokenrdataFieldHostslc1rxpfvalidMask  = 0x1000
)

func (r *RegisterHostslc1hosttokenrdataType) GetHostslc1rxpfvalid() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hosttokenrdataFieldHostslc1rxpfvalidMask) != 0
}

const (
	RegisterHostslc1hosttokenrdataFieldHosthostslc1token1Shift = 16
	RegisterHostslc1hosttokenrdataFieldHosthostslc1token1Mask  = 0xfff0000
)

func (r *RegisterHostslc1hosttokenrdataType) GetHosthostslc1token1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hosttokenrdataFieldHosthostslc1token1Mask) >> RegisterHostslc1hosttokenrdataFieldHosthostslc1token1Shift)
}

const (
	RegisterHostslc1hosttokenrdataFieldHostslc1rxpfeofShift = 28
	RegisterHostslc1hosttokenrdataFieldHostslc1rxpfeofMask  = 0xf0000000
)

func (r *RegisterHostslc1hosttokenrdataType) GetHostslc1rxpfeof() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hosttokenrdataFieldHostslc1rxpfeofMask) >> RegisterHostslc1hosttokenrdataFieldHostslc1rxpfeofShift)
}

type RegisterHostslc0hosttokenwdataType uint32

func (r *RegisterHostslc0hosttokenwdataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslc0hosttokenwdataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslc0hosttokenwdataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslc0hosttokenwdataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslc0hosttokenwdataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslc0hosttokenwdataFieldHostslc0hosttoken0wdShift = 0
	RegisterHostslc0hosttokenwdataFieldHostslc0hosttoken0wdMask  = 0xfff
)

func (r *RegisterHostslc0hosttokenwdataType) GetHostslc0hosttoken0wd() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hosttokenwdataFieldHostslc0hosttoken0wdMask) >> RegisterHostslc0hosttokenwdataFieldHostslc0hosttoken0wdShift)
}

func (r *RegisterHostslc0hosttokenwdataType) SetHostslc0hosttoken0wd(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hosttokenwdataFieldHostslc0hosttoken0wdMask)|(uint32(value)<<RegisterHostslc0hosttokenwdataFieldHostslc0hosttoken0wdShift))
}

const (
	RegisterHostslc0hosttokenwdataFieldHostslc0hosttoken1wdShift = 16
	RegisterHostslc0hosttokenwdataFieldHostslc0hosttoken1wdMask  = 0xfff0000
)

func (r *RegisterHostslc0hosttokenwdataType) GetHostslc0hosttoken1wd() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hosttokenwdataFieldHostslc0hosttoken1wdMask) >> RegisterHostslc0hosttokenwdataFieldHostslc0hosttoken1wdShift)
}

func (r *RegisterHostslc0hosttokenwdataType) SetHostslc0hosttoken1wd(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hosttokenwdataFieldHostslc0hosttoken1wdMask)|(uint32(value)<<RegisterHostslc0hosttokenwdataFieldHostslc0hosttoken1wdShift))
}

type RegisterHostslc1hosttokenwdataType uint32

func (r *RegisterHostslc1hosttokenwdataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslc1hosttokenwdataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslc1hosttokenwdataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslc1hosttokenwdataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslc1hosttokenwdataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslc1hosttokenwdataFieldHostslc1hosttoken0wdShift = 0
	RegisterHostslc1hosttokenwdataFieldHostslc1hosttoken0wdMask  = 0xfff
)

func (r *RegisterHostslc1hosttokenwdataType) GetHostslc1hosttoken0wd() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hosttokenwdataFieldHostslc1hosttoken0wdMask) >> RegisterHostslc1hosttokenwdataFieldHostslc1hosttoken0wdShift)
}

func (r *RegisterHostslc1hosttokenwdataType) SetHostslc1hosttoken0wd(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hosttokenwdataFieldHostslc1hosttoken0wdMask)|(uint32(value)<<RegisterHostslc1hosttokenwdataFieldHostslc1hosttoken0wdShift))
}

const (
	RegisterHostslc1hosttokenwdataFieldHostslc1hosttoken1wdShift = 16
	RegisterHostslc1hosttokenwdataFieldHostslc1hosttoken1wdMask  = 0xfff0000
)

func (r *RegisterHostslc1hosttokenwdataType) GetHostslc1hosttoken1wd() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hosttokenwdataFieldHostslc1hosttoken1wdMask) >> RegisterHostslc1hosttokenwdataFieldHostslc1hosttoken1wdShift)
}

func (r *RegisterHostslc1hosttokenwdataType) SetHostslc1hosttoken1wd(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hosttokenwdataFieldHostslc1hosttoken1wdMask)|(uint32(value)<<RegisterHostslc1hosttokenwdataFieldHostslc1hosttoken1wdShift))
}

type RegisterHostslchosttokenconType uint32

func (r *RegisterHostslchosttokenconType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslchosttokenconType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslchosttokenconType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslchosttokenconType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslchosttokenconType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslchosttokenconFieldHostslc0hosttoken0decShift = 0
	RegisterHostslchosttokenconFieldHostslc0hosttoken0decMask  = 0x1
)

func (r *RegisterHostslchosttokenconType) SetHostslc0hosttoken0dec(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslchosttokenconFieldHostslc0hosttoken0decMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslchosttokenconFieldHostslc0hosttoken0decMask)
	}
}

const (
	RegisterHostslchosttokenconFieldHostslc0hosttoken1decShift = 1
	RegisterHostslchosttokenconFieldHostslc0hosttoken1decMask  = 0x2
)

func (r *RegisterHostslchosttokenconType) SetHostslc0hosttoken1dec(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslchosttokenconFieldHostslc0hosttoken1decMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslchosttokenconFieldHostslc0hosttoken1decMask)
	}
}

const (
	RegisterHostslchosttokenconFieldHostslc0hosttoken0wrShift = 2
	RegisterHostslchosttokenconFieldHostslc0hosttoken0wrMask  = 0x4
)

func (r *RegisterHostslchosttokenconType) SetHostslc0hosttoken0wr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslchosttokenconFieldHostslc0hosttoken0wrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslchosttokenconFieldHostslc0hosttoken0wrMask)
	}
}

const (
	RegisterHostslchosttokenconFieldHostslc0hosttoken1wrShift = 3
	RegisterHostslchosttokenconFieldHostslc0hosttoken1wrMask  = 0x8
)

func (r *RegisterHostslchosttokenconType) SetHostslc0hosttoken1wr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslchosttokenconFieldHostslc0hosttoken1wrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslchosttokenconFieldHostslc0hosttoken1wrMask)
	}
}

const (
	RegisterHostslchosttokenconFieldHostslc1hosttoken0decShift = 4
	RegisterHostslchosttokenconFieldHostslc1hosttoken0decMask  = 0x10
)

func (r *RegisterHostslchosttokenconType) SetHostslc1hosttoken0dec(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslchosttokenconFieldHostslc1hosttoken0decMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslchosttokenconFieldHostslc1hosttoken0decMask)
	}
}

const (
	RegisterHostslchosttokenconFieldHostslc1hosttoken1decShift = 5
	RegisterHostslchosttokenconFieldHostslc1hosttoken1decMask  = 0x20
)

func (r *RegisterHostslchosttokenconType) SetHostslc1hosttoken1dec(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslchosttokenconFieldHostslc1hosttoken1decMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslchosttokenconFieldHostslc1hosttoken1decMask)
	}
}

const (
	RegisterHostslchosttokenconFieldHostslc1hosttoken0wrShift = 6
	RegisterHostslchosttokenconFieldHostslc1hosttoken0wrMask  = 0x40
)

func (r *RegisterHostslchosttokenconType) SetHostslc1hosttoken0wr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslchosttokenconFieldHostslc1hosttoken0wrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslchosttokenconFieldHostslc1hosttoken0wrMask)
	}
}

const (
	RegisterHostslchosttokenconFieldHostslc1hosttoken1wrShift = 7
	RegisterHostslchosttokenconFieldHostslc1hosttoken1wrMask  = 0x80
)

func (r *RegisterHostslchosttokenconType) SetHostslc1hosttoken1wr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslchosttokenconFieldHostslc1hosttoken1wrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslchosttokenconFieldHostslc1hosttoken1wrMask)
	}
}

const (
	RegisterHostslchosttokenconFieldHostslc0hostlenwrShift = 8
	RegisterHostslchosttokenconFieldHostslc0hostlenwrMask  = 0x100
)

func (r *RegisterHostslchosttokenconType) SetHostslc0hostlenwr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslchosttokenconFieldHostslc0hostlenwrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslchosttokenconFieldHostslc0hostlenwrMask)
	}
}

type RegisterHostslc0hostintclrType uint32

func (r *RegisterHostslc0hostintclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslc0hostintclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslc0hostintclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslc0hostintclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslc0hostintclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslc0hostintclrFieldHostslc0tohostbit0intclrShift = 0
	RegisterHostslc0hostintclrFieldHostslc0tohostbit0intclrMask  = 0x1
)

func (r *RegisterHostslc0hostintclrType) SetHostslc0tohostbit0intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintclrFieldHostslc0tohostbit0intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintclrFieldHostslc0tohostbit0intclrMask)
	}
}

const (
	RegisterHostslc0hostintclrFieldHostslc0tohostbit1intclrShift = 1
	RegisterHostslc0hostintclrFieldHostslc0tohostbit1intclrMask  = 0x2
)

func (r *RegisterHostslc0hostintclrType) SetHostslc0tohostbit1intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintclrFieldHostslc0tohostbit1intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintclrFieldHostslc0tohostbit1intclrMask)
	}
}

const (
	RegisterHostslc0hostintclrFieldHostslc0tohostbit2intclrShift = 2
	RegisterHostslc0hostintclrFieldHostslc0tohostbit2intclrMask  = 0x4
)

func (r *RegisterHostslc0hostintclrType) SetHostslc0tohostbit2intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintclrFieldHostslc0tohostbit2intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintclrFieldHostslc0tohostbit2intclrMask)
	}
}

const (
	RegisterHostslc0hostintclrFieldHostslc0tohostbit3intclrShift = 3
	RegisterHostslc0hostintclrFieldHostslc0tohostbit3intclrMask  = 0x8
)

func (r *RegisterHostslc0hostintclrType) SetHostslc0tohostbit3intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintclrFieldHostslc0tohostbit3intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintclrFieldHostslc0tohostbit3intclrMask)
	}
}

const (
	RegisterHostslc0hostintclrFieldHostslc0tohostbit4intclrShift = 4
	RegisterHostslc0hostintclrFieldHostslc0tohostbit4intclrMask  = 0x10
)

func (r *RegisterHostslc0hostintclrType) SetHostslc0tohostbit4intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintclrFieldHostslc0tohostbit4intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintclrFieldHostslc0tohostbit4intclrMask)
	}
}

const (
	RegisterHostslc0hostintclrFieldHostslc0tohostbit5intclrShift = 5
	RegisterHostslc0hostintclrFieldHostslc0tohostbit5intclrMask  = 0x20
)

func (r *RegisterHostslc0hostintclrType) SetHostslc0tohostbit5intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintclrFieldHostslc0tohostbit5intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintclrFieldHostslc0tohostbit5intclrMask)
	}
}

const (
	RegisterHostslc0hostintclrFieldHostslc0tohostbit6intclrShift = 6
	RegisterHostslc0hostintclrFieldHostslc0tohostbit6intclrMask  = 0x40
)

func (r *RegisterHostslc0hostintclrType) SetHostslc0tohostbit6intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintclrFieldHostslc0tohostbit6intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintclrFieldHostslc0tohostbit6intclrMask)
	}
}

const (
	RegisterHostslc0hostintclrFieldHostslc0tohostbit7intclrShift = 7
	RegisterHostslc0hostintclrFieldHostslc0tohostbit7intclrMask  = 0x80
)

func (r *RegisterHostslc0hostintclrType) SetHostslc0tohostbit7intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintclrFieldHostslc0tohostbit7intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintclrFieldHostslc0tohostbit7intclrMask)
	}
}

const (
	RegisterHostslc0hostintclrFieldHostslc0token01to0intclrShift = 8
	RegisterHostslc0hostintclrFieldHostslc0token01to0intclrMask  = 0x100
)

func (r *RegisterHostslc0hostintclrType) SetHostslc0token01to0intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintclrFieldHostslc0token01to0intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintclrFieldHostslc0token01to0intclrMask)
	}
}

const (
	RegisterHostslc0hostintclrFieldHostslc0token11to0intclrShift = 9
	RegisterHostslc0hostintclrFieldHostslc0token11to0intclrMask  = 0x200
)

func (r *RegisterHostslc0hostintclrType) SetHostslc0token11to0intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintclrFieldHostslc0token11to0intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintclrFieldHostslc0token11to0intclrMask)
	}
}

const (
	RegisterHostslc0hostintclrFieldHostslc0token00to1intclrShift = 10
	RegisterHostslc0hostintclrFieldHostslc0token00to1intclrMask  = 0x400
)

func (r *RegisterHostslc0hostintclrType) SetHostslc0token00to1intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintclrFieldHostslc0token00to1intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintclrFieldHostslc0token00to1intclrMask)
	}
}

const (
	RegisterHostslc0hostintclrFieldHostslc0token10to1intclrShift = 11
	RegisterHostslc0hostintclrFieldHostslc0token10to1intclrMask  = 0x800
)

func (r *RegisterHostslc0hostintclrType) SetHostslc0token10to1intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintclrFieldHostslc0token10to1intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintclrFieldHostslc0token10to1intclrMask)
	}
}

const (
	RegisterHostslc0hostintclrFieldHostslc0hostrxsofintclrShift = 12
	RegisterHostslc0hostintclrFieldHostslc0hostrxsofintclrMask  = 0x1000
)

func (r *RegisterHostslc0hostintclrType) SetHostslc0hostrxsofintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintclrFieldHostslc0hostrxsofintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintclrFieldHostslc0hostrxsofintclrMask)
	}
}

const (
	RegisterHostslc0hostintclrFieldHostslc0hostrxeofintclrShift = 13
	RegisterHostslc0hostintclrFieldHostslc0hostrxeofintclrMask  = 0x2000
)

func (r *RegisterHostslc0hostintclrType) SetHostslc0hostrxeofintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintclrFieldHostslc0hostrxeofintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintclrFieldHostslc0hostrxeofintclrMask)
	}
}

const (
	RegisterHostslc0hostintclrFieldHostslc0hostrxstartintclrShift = 14
	RegisterHostslc0hostintclrFieldHostslc0hostrxstartintclrMask  = 0x4000
)

func (r *RegisterHostslc0hostintclrType) SetHostslc0hostrxstartintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintclrFieldHostslc0hostrxstartintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintclrFieldHostslc0hostrxstartintclrMask)
	}
}

const (
	RegisterHostslc0hostintclrFieldHostslc0hosttxstartintclrShift = 15
	RegisterHostslc0hostintclrFieldHostslc0hosttxstartintclrMask  = 0x8000
)

func (r *RegisterHostslc0hostintclrType) SetHostslc0hosttxstartintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintclrFieldHostslc0hosttxstartintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintclrFieldHostslc0hosttxstartintclrMask)
	}
}

const (
	RegisterHostslc0hostintclrFieldHostslc0rxudfintclrShift = 16
	RegisterHostslc0hostintclrFieldHostslc0rxudfintclrMask  = 0x10000
)

func (r *RegisterHostslc0hostintclrType) SetHostslc0rxudfintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintclrFieldHostslc0rxudfintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintclrFieldHostslc0rxudfintclrMask)
	}
}

const (
	RegisterHostslc0hostintclrFieldHostslc0txovfintclrShift = 17
	RegisterHostslc0hostintclrFieldHostslc0txovfintclrMask  = 0x20000
)

func (r *RegisterHostslc0hostintclrType) SetHostslc0txovfintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintclrFieldHostslc0txovfintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintclrFieldHostslc0txovfintclrMask)
	}
}

const (
	RegisterHostslc0hostintclrFieldHostslc0rxpfvalidintclrShift = 18
	RegisterHostslc0hostintclrFieldHostslc0rxpfvalidintclrMask  = 0x40000
)

func (r *RegisterHostslc0hostintclrType) SetHostslc0rxpfvalidintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintclrFieldHostslc0rxpfvalidintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintclrFieldHostslc0rxpfvalidintclrMask)
	}
}

const (
	RegisterHostslc0hostintclrFieldHostslc0extbit0intclrShift = 19
	RegisterHostslc0hostintclrFieldHostslc0extbit0intclrMask  = 0x80000
)

func (r *RegisterHostslc0hostintclrType) SetHostslc0extbit0intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintclrFieldHostslc0extbit0intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintclrFieldHostslc0extbit0intclrMask)
	}
}

const (
	RegisterHostslc0hostintclrFieldHostslc0extbit1intclrShift = 20
	RegisterHostslc0hostintclrFieldHostslc0extbit1intclrMask  = 0x100000
)

func (r *RegisterHostslc0hostintclrType) SetHostslc0extbit1intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintclrFieldHostslc0extbit1intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintclrFieldHostslc0extbit1intclrMask)
	}
}

const (
	RegisterHostslc0hostintclrFieldHostslc0extbit2intclrShift = 21
	RegisterHostslc0hostintclrFieldHostslc0extbit2intclrMask  = 0x200000
)

func (r *RegisterHostslc0hostintclrType) SetHostslc0extbit2intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintclrFieldHostslc0extbit2intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintclrFieldHostslc0extbit2intclrMask)
	}
}

const (
	RegisterHostslc0hostintclrFieldHostslc0extbit3intclrShift = 22
	RegisterHostslc0hostintclrFieldHostslc0extbit3intclrMask  = 0x400000
)

func (r *RegisterHostslc0hostintclrType) SetHostslc0extbit3intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintclrFieldHostslc0extbit3intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintclrFieldHostslc0extbit3intclrMask)
	}
}

const (
	RegisterHostslc0hostintclrFieldHostslc0rxnewpacketintclrShift = 23
	RegisterHostslc0hostintclrFieldHostslc0rxnewpacketintclrMask  = 0x800000
)

func (r *RegisterHostslc0hostintclrType) SetHostslc0rxnewpacketintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintclrFieldHostslc0rxnewpacketintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintclrFieldHostslc0rxnewpacketintclrMask)
	}
}

const (
	RegisterHostslc0hostintclrFieldHostslc0hostrdretryintclrShift = 24
	RegisterHostslc0hostintclrFieldHostslc0hostrdretryintclrMask  = 0x1000000
)

func (r *RegisterHostslc0hostintclrType) SetHostslc0hostrdretryintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintclrFieldHostslc0hostrdretryintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintclrFieldHostslc0hostrdretryintclrMask)
	}
}

const (
	RegisterHostslc0hostintclrFieldHostgpiosdiointclrShift = 25
	RegisterHostslc0hostintclrFieldHostgpiosdiointclrMask  = 0x2000000
)

func (r *RegisterHostslc0hostintclrType) SetHostgpiosdiointclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintclrFieldHostgpiosdiointclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintclrFieldHostgpiosdiointclrMask)
	}
}

type RegisterHostslc1hostintclrType uint32

func (r *RegisterHostslc1hostintclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslc1hostintclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslc1hostintclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslc1hostintclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslc1hostintclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslc1hostintclrFieldHostslc1tohostbit0intclrShift = 0
	RegisterHostslc1hostintclrFieldHostslc1tohostbit0intclrMask  = 0x1
)

func (r *RegisterHostslc1hostintclrType) SetHostslc1tohostbit0intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintclrFieldHostslc1tohostbit0intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintclrFieldHostslc1tohostbit0intclrMask)
	}
}

const (
	RegisterHostslc1hostintclrFieldHostslc1tohostbit1intclrShift = 1
	RegisterHostslc1hostintclrFieldHostslc1tohostbit1intclrMask  = 0x2
)

func (r *RegisterHostslc1hostintclrType) SetHostslc1tohostbit1intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintclrFieldHostslc1tohostbit1intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintclrFieldHostslc1tohostbit1intclrMask)
	}
}

const (
	RegisterHostslc1hostintclrFieldHostslc1tohostbit2intclrShift = 2
	RegisterHostslc1hostintclrFieldHostslc1tohostbit2intclrMask  = 0x4
)

func (r *RegisterHostslc1hostintclrType) SetHostslc1tohostbit2intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintclrFieldHostslc1tohostbit2intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintclrFieldHostslc1tohostbit2intclrMask)
	}
}

const (
	RegisterHostslc1hostintclrFieldHostslc1tohostbit3intclrShift = 3
	RegisterHostslc1hostintclrFieldHostslc1tohostbit3intclrMask  = 0x8
)

func (r *RegisterHostslc1hostintclrType) SetHostslc1tohostbit3intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintclrFieldHostslc1tohostbit3intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintclrFieldHostslc1tohostbit3intclrMask)
	}
}

const (
	RegisterHostslc1hostintclrFieldHostslc1tohostbit4intclrShift = 4
	RegisterHostslc1hostintclrFieldHostslc1tohostbit4intclrMask  = 0x10
)

func (r *RegisterHostslc1hostintclrType) SetHostslc1tohostbit4intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintclrFieldHostslc1tohostbit4intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintclrFieldHostslc1tohostbit4intclrMask)
	}
}

const (
	RegisterHostslc1hostintclrFieldHostslc1tohostbit5intclrShift = 5
	RegisterHostslc1hostintclrFieldHostslc1tohostbit5intclrMask  = 0x20
)

func (r *RegisterHostslc1hostintclrType) SetHostslc1tohostbit5intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintclrFieldHostslc1tohostbit5intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintclrFieldHostslc1tohostbit5intclrMask)
	}
}

const (
	RegisterHostslc1hostintclrFieldHostslc1tohostbit6intclrShift = 6
	RegisterHostslc1hostintclrFieldHostslc1tohostbit6intclrMask  = 0x40
)

func (r *RegisterHostslc1hostintclrType) SetHostslc1tohostbit6intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintclrFieldHostslc1tohostbit6intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintclrFieldHostslc1tohostbit6intclrMask)
	}
}

const (
	RegisterHostslc1hostintclrFieldHostslc1tohostbit7intclrShift = 7
	RegisterHostslc1hostintclrFieldHostslc1tohostbit7intclrMask  = 0x80
)

func (r *RegisterHostslc1hostintclrType) SetHostslc1tohostbit7intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintclrFieldHostslc1tohostbit7intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintclrFieldHostslc1tohostbit7intclrMask)
	}
}

const (
	RegisterHostslc1hostintclrFieldHostslc1token01to0intclrShift = 8
	RegisterHostslc1hostintclrFieldHostslc1token01to0intclrMask  = 0x100
)

func (r *RegisterHostslc1hostintclrType) SetHostslc1token01to0intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintclrFieldHostslc1token01to0intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintclrFieldHostslc1token01to0intclrMask)
	}
}

const (
	RegisterHostslc1hostintclrFieldHostslc1token11to0intclrShift = 9
	RegisterHostslc1hostintclrFieldHostslc1token11to0intclrMask  = 0x200
)

func (r *RegisterHostslc1hostintclrType) SetHostslc1token11to0intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintclrFieldHostslc1token11to0intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintclrFieldHostslc1token11to0intclrMask)
	}
}

const (
	RegisterHostslc1hostintclrFieldHostslc1token00to1intclrShift = 10
	RegisterHostslc1hostintclrFieldHostslc1token00to1intclrMask  = 0x400
)

func (r *RegisterHostslc1hostintclrType) SetHostslc1token00to1intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintclrFieldHostslc1token00to1intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintclrFieldHostslc1token00to1intclrMask)
	}
}

const (
	RegisterHostslc1hostintclrFieldHostslc1token10to1intclrShift = 11
	RegisterHostslc1hostintclrFieldHostslc1token10to1intclrMask  = 0x800
)

func (r *RegisterHostslc1hostintclrType) SetHostslc1token10to1intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintclrFieldHostslc1token10to1intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintclrFieldHostslc1token10to1intclrMask)
	}
}

const (
	RegisterHostslc1hostintclrFieldHostslc1hostrxsofintclrShift = 12
	RegisterHostslc1hostintclrFieldHostslc1hostrxsofintclrMask  = 0x1000
)

func (r *RegisterHostslc1hostintclrType) SetHostslc1hostrxsofintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintclrFieldHostslc1hostrxsofintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintclrFieldHostslc1hostrxsofintclrMask)
	}
}

const (
	RegisterHostslc1hostintclrFieldHostslc1hostrxeofintclrShift = 13
	RegisterHostslc1hostintclrFieldHostslc1hostrxeofintclrMask  = 0x2000
)

func (r *RegisterHostslc1hostintclrType) SetHostslc1hostrxeofintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintclrFieldHostslc1hostrxeofintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintclrFieldHostslc1hostrxeofintclrMask)
	}
}

const (
	RegisterHostslc1hostintclrFieldHostslc1hostrxstartintclrShift = 14
	RegisterHostslc1hostintclrFieldHostslc1hostrxstartintclrMask  = 0x4000
)

func (r *RegisterHostslc1hostintclrType) SetHostslc1hostrxstartintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintclrFieldHostslc1hostrxstartintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintclrFieldHostslc1hostrxstartintclrMask)
	}
}

const (
	RegisterHostslc1hostintclrFieldHostslc1hosttxstartintclrShift = 15
	RegisterHostslc1hostintclrFieldHostslc1hosttxstartintclrMask  = 0x8000
)

func (r *RegisterHostslc1hostintclrType) SetHostslc1hosttxstartintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintclrFieldHostslc1hosttxstartintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintclrFieldHostslc1hosttxstartintclrMask)
	}
}

const (
	RegisterHostslc1hostintclrFieldHostslc1rxudfintclrShift = 16
	RegisterHostslc1hostintclrFieldHostslc1rxudfintclrMask  = 0x10000
)

func (r *RegisterHostslc1hostintclrType) SetHostslc1rxudfintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintclrFieldHostslc1rxudfintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintclrFieldHostslc1rxudfintclrMask)
	}
}

const (
	RegisterHostslc1hostintclrFieldHostslc1txovfintclrShift = 17
	RegisterHostslc1hostintclrFieldHostslc1txovfintclrMask  = 0x20000
)

func (r *RegisterHostslc1hostintclrType) SetHostslc1txovfintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintclrFieldHostslc1txovfintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintclrFieldHostslc1txovfintclrMask)
	}
}

const (
	RegisterHostslc1hostintclrFieldHostslc1rxpfvalidintclrShift = 18
	RegisterHostslc1hostintclrFieldHostslc1rxpfvalidintclrMask  = 0x40000
)

func (r *RegisterHostslc1hostintclrType) SetHostslc1rxpfvalidintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintclrFieldHostslc1rxpfvalidintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintclrFieldHostslc1rxpfvalidintclrMask)
	}
}

const (
	RegisterHostslc1hostintclrFieldHostslc1extbit0intclrShift = 19
	RegisterHostslc1hostintclrFieldHostslc1extbit0intclrMask  = 0x80000
)

func (r *RegisterHostslc1hostintclrType) SetHostslc1extbit0intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintclrFieldHostslc1extbit0intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintclrFieldHostslc1extbit0intclrMask)
	}
}

const (
	RegisterHostslc1hostintclrFieldHostslc1extbit1intclrShift = 20
	RegisterHostslc1hostintclrFieldHostslc1extbit1intclrMask  = 0x100000
)

func (r *RegisterHostslc1hostintclrType) SetHostslc1extbit1intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintclrFieldHostslc1extbit1intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintclrFieldHostslc1extbit1intclrMask)
	}
}

const (
	RegisterHostslc1hostintclrFieldHostslc1extbit2intclrShift = 21
	RegisterHostslc1hostintclrFieldHostslc1extbit2intclrMask  = 0x200000
)

func (r *RegisterHostslc1hostintclrType) SetHostslc1extbit2intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintclrFieldHostslc1extbit2intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintclrFieldHostslc1extbit2intclrMask)
	}
}

const (
	RegisterHostslc1hostintclrFieldHostslc1extbit3intclrShift = 22
	RegisterHostslc1hostintclrFieldHostslc1extbit3intclrMask  = 0x400000
)

func (r *RegisterHostslc1hostintclrType) SetHostslc1extbit3intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintclrFieldHostslc1extbit3intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintclrFieldHostslc1extbit3intclrMask)
	}
}

const (
	RegisterHostslc1hostintclrFieldHostslc1wifirxnewpacketintclrShift = 23
	RegisterHostslc1hostintclrFieldHostslc1wifirxnewpacketintclrMask  = 0x800000
)

func (r *RegisterHostslc1hostintclrType) SetHostslc1wifirxnewpacketintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintclrFieldHostslc1wifirxnewpacketintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintclrFieldHostslc1wifirxnewpacketintclrMask)
	}
}

const (
	RegisterHostslc1hostintclrFieldHostslc1hostrdretryintclrShift = 24
	RegisterHostslc1hostintclrFieldHostslc1hostrdretryintclrMask  = 0x1000000
)

func (r *RegisterHostslc1hostintclrType) SetHostslc1hostrdretryintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintclrFieldHostslc1hostrdretryintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintclrFieldHostslc1hostrdretryintclrMask)
	}
}

const (
	RegisterHostslc1hostintclrFieldHostslc1btrxnewpacketintclrShift = 25
	RegisterHostslc1hostintclrFieldHostslc1btrxnewpacketintclrMask  = 0x2000000
)

func (r *RegisterHostslc1hostintclrType) SetHostslc1btrxnewpacketintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintclrFieldHostslc1btrxnewpacketintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintclrFieldHostslc1btrxnewpacketintclrMask)
	}
}

type RegisterHostslc0hostfunc1intenaType uint32

func (r *RegisterHostslc0hostfunc1intenaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslc0hostfunc1intenaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslc0hostfunc1intenaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslc0hostfunc1intenaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslc0hostfunc1intenaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslc0hostfunc1intenaFieldHostfn1slc0tohostbit0intenaShift = 0
	RegisterHostslc0hostfunc1intenaFieldHostfn1slc0tohostbit0intenaMask  = 0x1
)

func (r *RegisterHostslc0hostfunc1intenaType) GetHostfn1slc0tohostbit0intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostfunc1intenaFieldHostfn1slc0tohostbit0intenaMask) != 0
}

func (r *RegisterHostslc0hostfunc1intenaType) SetHostfn1slc0tohostbit0intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostfunc1intenaFieldHostfn1slc0tohostbit0intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostfunc1intenaFieldHostfn1slc0tohostbit0intenaMask)
	}
}

const (
	RegisterHostslc0hostfunc1intenaFieldHostfn1slc0tohostbit1intenaShift = 1
	RegisterHostslc0hostfunc1intenaFieldHostfn1slc0tohostbit1intenaMask  = 0x2
)

func (r *RegisterHostslc0hostfunc1intenaType) GetHostfn1slc0tohostbit1intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostfunc1intenaFieldHostfn1slc0tohostbit1intenaMask) != 0
}

func (r *RegisterHostslc0hostfunc1intenaType) SetHostfn1slc0tohostbit1intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostfunc1intenaFieldHostfn1slc0tohostbit1intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostfunc1intenaFieldHostfn1slc0tohostbit1intenaMask)
	}
}

const (
	RegisterHostslc0hostfunc1intenaFieldHostfn1slc0tohostbit2intenaShift = 2
	RegisterHostslc0hostfunc1intenaFieldHostfn1slc0tohostbit2intenaMask  = 0x4
)

func (r *RegisterHostslc0hostfunc1intenaType) GetHostfn1slc0tohostbit2intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostfunc1intenaFieldHostfn1slc0tohostbit2intenaMask) != 0
}

func (r *RegisterHostslc0hostfunc1intenaType) SetHostfn1slc0tohostbit2intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostfunc1intenaFieldHostfn1slc0tohostbit2intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostfunc1intenaFieldHostfn1slc0tohostbit2intenaMask)
	}
}

const (
	RegisterHostslc0hostfunc1intenaFieldHostfn1slc0tohostbit3intenaShift = 3
	RegisterHostslc0hostfunc1intenaFieldHostfn1slc0tohostbit3intenaMask  = 0x8
)

func (r *RegisterHostslc0hostfunc1intenaType) GetHostfn1slc0tohostbit3intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostfunc1intenaFieldHostfn1slc0tohostbit3intenaMask) != 0
}

func (r *RegisterHostslc0hostfunc1intenaType) SetHostfn1slc0tohostbit3intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostfunc1intenaFieldHostfn1slc0tohostbit3intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostfunc1intenaFieldHostfn1slc0tohostbit3intenaMask)
	}
}

const (
	RegisterHostslc0hostfunc1intenaFieldHostfn1slc0tohostbit4intenaShift = 4
	RegisterHostslc0hostfunc1intenaFieldHostfn1slc0tohostbit4intenaMask  = 0x10
)

func (r *RegisterHostslc0hostfunc1intenaType) GetHostfn1slc0tohostbit4intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostfunc1intenaFieldHostfn1slc0tohostbit4intenaMask) != 0
}

func (r *RegisterHostslc0hostfunc1intenaType) SetHostfn1slc0tohostbit4intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostfunc1intenaFieldHostfn1slc0tohostbit4intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostfunc1intenaFieldHostfn1slc0tohostbit4intenaMask)
	}
}

const (
	RegisterHostslc0hostfunc1intenaFieldHostfn1slc0tohostbit5intenaShift = 5
	RegisterHostslc0hostfunc1intenaFieldHostfn1slc0tohostbit5intenaMask  = 0x20
)

func (r *RegisterHostslc0hostfunc1intenaType) GetHostfn1slc0tohostbit5intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostfunc1intenaFieldHostfn1slc0tohostbit5intenaMask) != 0
}

func (r *RegisterHostslc0hostfunc1intenaType) SetHostfn1slc0tohostbit5intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostfunc1intenaFieldHostfn1slc0tohostbit5intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostfunc1intenaFieldHostfn1slc0tohostbit5intenaMask)
	}
}

const (
	RegisterHostslc0hostfunc1intenaFieldHostfn1slc0tohostbit6intenaShift = 6
	RegisterHostslc0hostfunc1intenaFieldHostfn1slc0tohostbit6intenaMask  = 0x40
)

func (r *RegisterHostslc0hostfunc1intenaType) GetHostfn1slc0tohostbit6intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostfunc1intenaFieldHostfn1slc0tohostbit6intenaMask) != 0
}

func (r *RegisterHostslc0hostfunc1intenaType) SetHostfn1slc0tohostbit6intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostfunc1intenaFieldHostfn1slc0tohostbit6intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostfunc1intenaFieldHostfn1slc0tohostbit6intenaMask)
	}
}

const (
	RegisterHostslc0hostfunc1intenaFieldHostfn1slc0tohostbit7intenaShift = 7
	RegisterHostslc0hostfunc1intenaFieldHostfn1slc0tohostbit7intenaMask  = 0x80
)

func (r *RegisterHostslc0hostfunc1intenaType) GetHostfn1slc0tohostbit7intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostfunc1intenaFieldHostfn1slc0tohostbit7intenaMask) != 0
}

func (r *RegisterHostslc0hostfunc1intenaType) SetHostfn1slc0tohostbit7intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostfunc1intenaFieldHostfn1slc0tohostbit7intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostfunc1intenaFieldHostfn1slc0tohostbit7intenaMask)
	}
}

const (
	RegisterHostslc0hostfunc1intenaFieldHostfn1slc0token01to0intenaShift = 8
	RegisterHostslc0hostfunc1intenaFieldHostfn1slc0token01to0intenaMask  = 0x100
)

func (r *RegisterHostslc0hostfunc1intenaType) GetHostfn1slc0token01to0intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostfunc1intenaFieldHostfn1slc0token01to0intenaMask) != 0
}

func (r *RegisterHostslc0hostfunc1intenaType) SetHostfn1slc0token01to0intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostfunc1intenaFieldHostfn1slc0token01to0intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostfunc1intenaFieldHostfn1slc0token01to0intenaMask)
	}
}

const (
	RegisterHostslc0hostfunc1intenaFieldHostfn1slc0token11to0intenaShift = 9
	RegisterHostslc0hostfunc1intenaFieldHostfn1slc0token11to0intenaMask  = 0x200
)

func (r *RegisterHostslc0hostfunc1intenaType) GetHostfn1slc0token11to0intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostfunc1intenaFieldHostfn1slc0token11to0intenaMask) != 0
}

func (r *RegisterHostslc0hostfunc1intenaType) SetHostfn1slc0token11to0intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostfunc1intenaFieldHostfn1slc0token11to0intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostfunc1intenaFieldHostfn1slc0token11to0intenaMask)
	}
}

const (
	RegisterHostslc0hostfunc1intenaFieldHostfn1slc0token00to1intenaShift = 10
	RegisterHostslc0hostfunc1intenaFieldHostfn1slc0token00to1intenaMask  = 0x400
)

func (r *RegisterHostslc0hostfunc1intenaType) GetHostfn1slc0token00to1intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostfunc1intenaFieldHostfn1slc0token00to1intenaMask) != 0
}

func (r *RegisterHostslc0hostfunc1intenaType) SetHostfn1slc0token00to1intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostfunc1intenaFieldHostfn1slc0token00to1intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostfunc1intenaFieldHostfn1slc0token00to1intenaMask)
	}
}

const (
	RegisterHostslc0hostfunc1intenaFieldHostfn1slc0token10to1intenaShift = 11
	RegisterHostslc0hostfunc1intenaFieldHostfn1slc0token10to1intenaMask  = 0x800
)

func (r *RegisterHostslc0hostfunc1intenaType) GetHostfn1slc0token10to1intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostfunc1intenaFieldHostfn1slc0token10to1intenaMask) != 0
}

func (r *RegisterHostslc0hostfunc1intenaType) SetHostfn1slc0token10to1intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostfunc1intenaFieldHostfn1slc0token10to1intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostfunc1intenaFieldHostfn1slc0token10to1intenaMask)
	}
}

const (
	RegisterHostslc0hostfunc1intenaFieldHostfn1slc0hostrxsofintenaShift = 12
	RegisterHostslc0hostfunc1intenaFieldHostfn1slc0hostrxsofintenaMask  = 0x1000
)

func (r *RegisterHostslc0hostfunc1intenaType) GetHostfn1slc0hostrxsofintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostfunc1intenaFieldHostfn1slc0hostrxsofintenaMask) != 0
}

func (r *RegisterHostslc0hostfunc1intenaType) SetHostfn1slc0hostrxsofintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostfunc1intenaFieldHostfn1slc0hostrxsofintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostfunc1intenaFieldHostfn1slc0hostrxsofintenaMask)
	}
}

const (
	RegisterHostslc0hostfunc1intenaFieldHostfn1slc0hostrxeofintenaShift = 13
	RegisterHostslc0hostfunc1intenaFieldHostfn1slc0hostrxeofintenaMask  = 0x2000
)

func (r *RegisterHostslc0hostfunc1intenaType) GetHostfn1slc0hostrxeofintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostfunc1intenaFieldHostfn1slc0hostrxeofintenaMask) != 0
}

func (r *RegisterHostslc0hostfunc1intenaType) SetHostfn1slc0hostrxeofintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostfunc1intenaFieldHostfn1slc0hostrxeofintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostfunc1intenaFieldHostfn1slc0hostrxeofintenaMask)
	}
}

const (
	RegisterHostslc0hostfunc1intenaFieldHostfn1slc0hostrxstartintenaShift = 14
	RegisterHostslc0hostfunc1intenaFieldHostfn1slc0hostrxstartintenaMask  = 0x4000
)

func (r *RegisterHostslc0hostfunc1intenaType) GetHostfn1slc0hostrxstartintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostfunc1intenaFieldHostfn1slc0hostrxstartintenaMask) != 0
}

func (r *RegisterHostslc0hostfunc1intenaType) SetHostfn1slc0hostrxstartintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostfunc1intenaFieldHostfn1slc0hostrxstartintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostfunc1intenaFieldHostfn1slc0hostrxstartintenaMask)
	}
}

const (
	RegisterHostslc0hostfunc1intenaFieldHostfn1slc0hosttxstartintenaShift = 15
	RegisterHostslc0hostfunc1intenaFieldHostfn1slc0hosttxstartintenaMask  = 0x8000
)

func (r *RegisterHostslc0hostfunc1intenaType) GetHostfn1slc0hosttxstartintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostfunc1intenaFieldHostfn1slc0hosttxstartintenaMask) != 0
}

func (r *RegisterHostslc0hostfunc1intenaType) SetHostfn1slc0hosttxstartintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostfunc1intenaFieldHostfn1slc0hosttxstartintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostfunc1intenaFieldHostfn1slc0hosttxstartintenaMask)
	}
}

const (
	RegisterHostslc0hostfunc1intenaFieldHostfn1slc0rxudfintenaShift = 16
	RegisterHostslc0hostfunc1intenaFieldHostfn1slc0rxudfintenaMask  = 0x10000
)

func (r *RegisterHostslc0hostfunc1intenaType) GetHostfn1slc0rxudfintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostfunc1intenaFieldHostfn1slc0rxudfintenaMask) != 0
}

func (r *RegisterHostslc0hostfunc1intenaType) SetHostfn1slc0rxudfintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostfunc1intenaFieldHostfn1slc0rxudfintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostfunc1intenaFieldHostfn1slc0rxudfintenaMask)
	}
}

const (
	RegisterHostslc0hostfunc1intenaFieldHostfn1slc0txovfintenaShift = 17
	RegisterHostslc0hostfunc1intenaFieldHostfn1slc0txovfintenaMask  = 0x20000
)

func (r *RegisterHostslc0hostfunc1intenaType) GetHostfn1slc0txovfintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostfunc1intenaFieldHostfn1slc0txovfintenaMask) != 0
}

func (r *RegisterHostslc0hostfunc1intenaType) SetHostfn1slc0txovfintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostfunc1intenaFieldHostfn1slc0txovfintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostfunc1intenaFieldHostfn1slc0txovfintenaMask)
	}
}

const (
	RegisterHostslc0hostfunc1intenaFieldHostfn1slc0rxpfvalidintenaShift = 18
	RegisterHostslc0hostfunc1intenaFieldHostfn1slc0rxpfvalidintenaMask  = 0x40000
)

func (r *RegisterHostslc0hostfunc1intenaType) GetHostfn1slc0rxpfvalidintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostfunc1intenaFieldHostfn1slc0rxpfvalidintenaMask) != 0
}

func (r *RegisterHostslc0hostfunc1intenaType) SetHostfn1slc0rxpfvalidintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostfunc1intenaFieldHostfn1slc0rxpfvalidintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostfunc1intenaFieldHostfn1slc0rxpfvalidintenaMask)
	}
}

const (
	RegisterHostslc0hostfunc1intenaFieldHostfn1slc0extbit0intenaShift = 19
	RegisterHostslc0hostfunc1intenaFieldHostfn1slc0extbit0intenaMask  = 0x80000
)

func (r *RegisterHostslc0hostfunc1intenaType) GetHostfn1slc0extbit0intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostfunc1intenaFieldHostfn1slc0extbit0intenaMask) != 0
}

func (r *RegisterHostslc0hostfunc1intenaType) SetHostfn1slc0extbit0intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostfunc1intenaFieldHostfn1slc0extbit0intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostfunc1intenaFieldHostfn1slc0extbit0intenaMask)
	}
}

const (
	RegisterHostslc0hostfunc1intenaFieldHostfn1slc0extbit1intenaShift = 20
	RegisterHostslc0hostfunc1intenaFieldHostfn1slc0extbit1intenaMask  = 0x100000
)

func (r *RegisterHostslc0hostfunc1intenaType) GetHostfn1slc0extbit1intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostfunc1intenaFieldHostfn1slc0extbit1intenaMask) != 0
}

func (r *RegisterHostslc0hostfunc1intenaType) SetHostfn1slc0extbit1intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostfunc1intenaFieldHostfn1slc0extbit1intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostfunc1intenaFieldHostfn1slc0extbit1intenaMask)
	}
}

const (
	RegisterHostslc0hostfunc1intenaFieldHostfn1slc0extbit2intenaShift = 21
	RegisterHostslc0hostfunc1intenaFieldHostfn1slc0extbit2intenaMask  = 0x200000
)

func (r *RegisterHostslc0hostfunc1intenaType) GetHostfn1slc0extbit2intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostfunc1intenaFieldHostfn1slc0extbit2intenaMask) != 0
}

func (r *RegisterHostslc0hostfunc1intenaType) SetHostfn1slc0extbit2intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostfunc1intenaFieldHostfn1slc0extbit2intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostfunc1intenaFieldHostfn1slc0extbit2intenaMask)
	}
}

const (
	RegisterHostslc0hostfunc1intenaFieldHostfn1slc0extbit3intenaShift = 22
	RegisterHostslc0hostfunc1intenaFieldHostfn1slc0extbit3intenaMask  = 0x400000
)

func (r *RegisterHostslc0hostfunc1intenaType) GetHostfn1slc0extbit3intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostfunc1intenaFieldHostfn1slc0extbit3intenaMask) != 0
}

func (r *RegisterHostslc0hostfunc1intenaType) SetHostfn1slc0extbit3intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostfunc1intenaFieldHostfn1slc0extbit3intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostfunc1intenaFieldHostfn1slc0extbit3intenaMask)
	}
}

const (
	RegisterHostslc0hostfunc1intenaFieldHostfn1slc0rxnewpacketintenaShift = 23
	RegisterHostslc0hostfunc1intenaFieldHostfn1slc0rxnewpacketintenaMask  = 0x800000
)

func (r *RegisterHostslc0hostfunc1intenaType) GetHostfn1slc0rxnewpacketintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostfunc1intenaFieldHostfn1slc0rxnewpacketintenaMask) != 0
}

func (r *RegisterHostslc0hostfunc1intenaType) SetHostfn1slc0rxnewpacketintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostfunc1intenaFieldHostfn1slc0rxnewpacketintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostfunc1intenaFieldHostfn1slc0rxnewpacketintenaMask)
	}
}

const (
	RegisterHostslc0hostfunc1intenaFieldHostfn1slc0hostrdretryintenaShift = 24
	RegisterHostslc0hostfunc1intenaFieldHostfn1slc0hostrdretryintenaMask  = 0x1000000
)

func (r *RegisterHostslc0hostfunc1intenaType) GetHostfn1slc0hostrdretryintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostfunc1intenaFieldHostfn1slc0hostrdretryintenaMask) != 0
}

func (r *RegisterHostslc0hostfunc1intenaType) SetHostfn1slc0hostrdretryintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostfunc1intenaFieldHostfn1slc0hostrdretryintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostfunc1intenaFieldHostfn1slc0hostrdretryintenaMask)
	}
}

const (
	RegisterHostslc0hostfunc1intenaFieldHostfn1gpiosdiointenaShift = 25
	RegisterHostslc0hostfunc1intenaFieldHostfn1gpiosdiointenaMask  = 0x2000000
)

func (r *RegisterHostslc0hostfunc1intenaType) GetHostfn1gpiosdiointena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostfunc1intenaFieldHostfn1gpiosdiointenaMask) != 0
}

func (r *RegisterHostslc0hostfunc1intenaType) SetHostfn1gpiosdiointena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostfunc1intenaFieldHostfn1gpiosdiointenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostfunc1intenaFieldHostfn1gpiosdiointenaMask)
	}
}

type RegisterHostslc1hostfunc1intenaType uint32

func (r *RegisterHostslc1hostfunc1intenaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslc1hostfunc1intenaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslc1hostfunc1intenaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslc1hostfunc1intenaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslc1hostfunc1intenaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslc1hostfunc1intenaFieldHostfn1slc1tohostbit0intenaShift = 0
	RegisterHostslc1hostfunc1intenaFieldHostfn1slc1tohostbit0intenaMask  = 0x1
)

func (r *RegisterHostslc1hostfunc1intenaType) GetHostfn1slc1tohostbit0intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostfunc1intenaFieldHostfn1slc1tohostbit0intenaMask) != 0
}

func (r *RegisterHostslc1hostfunc1intenaType) SetHostfn1slc1tohostbit0intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostfunc1intenaFieldHostfn1slc1tohostbit0intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostfunc1intenaFieldHostfn1slc1tohostbit0intenaMask)
	}
}

const (
	RegisterHostslc1hostfunc1intenaFieldHostfn1slc1tohostbit1intenaShift = 1
	RegisterHostslc1hostfunc1intenaFieldHostfn1slc1tohostbit1intenaMask  = 0x2
)

func (r *RegisterHostslc1hostfunc1intenaType) GetHostfn1slc1tohostbit1intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostfunc1intenaFieldHostfn1slc1tohostbit1intenaMask) != 0
}

func (r *RegisterHostslc1hostfunc1intenaType) SetHostfn1slc1tohostbit1intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostfunc1intenaFieldHostfn1slc1tohostbit1intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostfunc1intenaFieldHostfn1slc1tohostbit1intenaMask)
	}
}

const (
	RegisterHostslc1hostfunc1intenaFieldHostfn1slc1tohostbit2intenaShift = 2
	RegisterHostslc1hostfunc1intenaFieldHostfn1slc1tohostbit2intenaMask  = 0x4
)

func (r *RegisterHostslc1hostfunc1intenaType) GetHostfn1slc1tohostbit2intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostfunc1intenaFieldHostfn1slc1tohostbit2intenaMask) != 0
}

func (r *RegisterHostslc1hostfunc1intenaType) SetHostfn1slc1tohostbit2intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostfunc1intenaFieldHostfn1slc1tohostbit2intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostfunc1intenaFieldHostfn1slc1tohostbit2intenaMask)
	}
}

const (
	RegisterHostslc1hostfunc1intenaFieldHostfn1slc1tohostbit3intenaShift = 3
	RegisterHostslc1hostfunc1intenaFieldHostfn1slc1tohostbit3intenaMask  = 0x8
)

func (r *RegisterHostslc1hostfunc1intenaType) GetHostfn1slc1tohostbit3intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostfunc1intenaFieldHostfn1slc1tohostbit3intenaMask) != 0
}

func (r *RegisterHostslc1hostfunc1intenaType) SetHostfn1slc1tohostbit3intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostfunc1intenaFieldHostfn1slc1tohostbit3intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostfunc1intenaFieldHostfn1slc1tohostbit3intenaMask)
	}
}

const (
	RegisterHostslc1hostfunc1intenaFieldHostfn1slc1tohostbit4intenaShift = 4
	RegisterHostslc1hostfunc1intenaFieldHostfn1slc1tohostbit4intenaMask  = 0x10
)

func (r *RegisterHostslc1hostfunc1intenaType) GetHostfn1slc1tohostbit4intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostfunc1intenaFieldHostfn1slc1tohostbit4intenaMask) != 0
}

func (r *RegisterHostslc1hostfunc1intenaType) SetHostfn1slc1tohostbit4intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostfunc1intenaFieldHostfn1slc1tohostbit4intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostfunc1intenaFieldHostfn1slc1tohostbit4intenaMask)
	}
}

const (
	RegisterHostslc1hostfunc1intenaFieldHostfn1slc1tohostbit5intenaShift = 5
	RegisterHostslc1hostfunc1intenaFieldHostfn1slc1tohostbit5intenaMask  = 0x20
)

func (r *RegisterHostslc1hostfunc1intenaType) GetHostfn1slc1tohostbit5intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostfunc1intenaFieldHostfn1slc1tohostbit5intenaMask) != 0
}

func (r *RegisterHostslc1hostfunc1intenaType) SetHostfn1slc1tohostbit5intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostfunc1intenaFieldHostfn1slc1tohostbit5intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostfunc1intenaFieldHostfn1slc1tohostbit5intenaMask)
	}
}

const (
	RegisterHostslc1hostfunc1intenaFieldHostfn1slc1tohostbit6intenaShift = 6
	RegisterHostslc1hostfunc1intenaFieldHostfn1slc1tohostbit6intenaMask  = 0x40
)

func (r *RegisterHostslc1hostfunc1intenaType) GetHostfn1slc1tohostbit6intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostfunc1intenaFieldHostfn1slc1tohostbit6intenaMask) != 0
}

func (r *RegisterHostslc1hostfunc1intenaType) SetHostfn1slc1tohostbit6intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostfunc1intenaFieldHostfn1slc1tohostbit6intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostfunc1intenaFieldHostfn1slc1tohostbit6intenaMask)
	}
}

const (
	RegisterHostslc1hostfunc1intenaFieldHostfn1slc1tohostbit7intenaShift = 7
	RegisterHostslc1hostfunc1intenaFieldHostfn1slc1tohostbit7intenaMask  = 0x80
)

func (r *RegisterHostslc1hostfunc1intenaType) GetHostfn1slc1tohostbit7intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostfunc1intenaFieldHostfn1slc1tohostbit7intenaMask) != 0
}

func (r *RegisterHostslc1hostfunc1intenaType) SetHostfn1slc1tohostbit7intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostfunc1intenaFieldHostfn1slc1tohostbit7intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostfunc1intenaFieldHostfn1slc1tohostbit7intenaMask)
	}
}

const (
	RegisterHostslc1hostfunc1intenaFieldHostfn1slc1token01to0intenaShift = 8
	RegisterHostslc1hostfunc1intenaFieldHostfn1slc1token01to0intenaMask  = 0x100
)

func (r *RegisterHostslc1hostfunc1intenaType) GetHostfn1slc1token01to0intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostfunc1intenaFieldHostfn1slc1token01to0intenaMask) != 0
}

func (r *RegisterHostslc1hostfunc1intenaType) SetHostfn1slc1token01to0intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostfunc1intenaFieldHostfn1slc1token01to0intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostfunc1intenaFieldHostfn1slc1token01to0intenaMask)
	}
}

const (
	RegisterHostslc1hostfunc1intenaFieldHostfn1slc1token11to0intenaShift = 9
	RegisterHostslc1hostfunc1intenaFieldHostfn1slc1token11to0intenaMask  = 0x200
)

func (r *RegisterHostslc1hostfunc1intenaType) GetHostfn1slc1token11to0intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostfunc1intenaFieldHostfn1slc1token11to0intenaMask) != 0
}

func (r *RegisterHostslc1hostfunc1intenaType) SetHostfn1slc1token11to0intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostfunc1intenaFieldHostfn1slc1token11to0intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostfunc1intenaFieldHostfn1slc1token11to0intenaMask)
	}
}

const (
	RegisterHostslc1hostfunc1intenaFieldHostfn1slc1token00to1intenaShift = 10
	RegisterHostslc1hostfunc1intenaFieldHostfn1slc1token00to1intenaMask  = 0x400
)

func (r *RegisterHostslc1hostfunc1intenaType) GetHostfn1slc1token00to1intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostfunc1intenaFieldHostfn1slc1token00to1intenaMask) != 0
}

func (r *RegisterHostslc1hostfunc1intenaType) SetHostfn1slc1token00to1intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostfunc1intenaFieldHostfn1slc1token00to1intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostfunc1intenaFieldHostfn1slc1token00to1intenaMask)
	}
}

const (
	RegisterHostslc1hostfunc1intenaFieldHostfn1slc1token10to1intenaShift = 11
	RegisterHostslc1hostfunc1intenaFieldHostfn1slc1token10to1intenaMask  = 0x800
)

func (r *RegisterHostslc1hostfunc1intenaType) GetHostfn1slc1token10to1intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostfunc1intenaFieldHostfn1slc1token10to1intenaMask) != 0
}

func (r *RegisterHostslc1hostfunc1intenaType) SetHostfn1slc1token10to1intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostfunc1intenaFieldHostfn1slc1token10to1intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostfunc1intenaFieldHostfn1slc1token10to1intenaMask)
	}
}

const (
	RegisterHostslc1hostfunc1intenaFieldHostfn1slc1hostrxsofintenaShift = 12
	RegisterHostslc1hostfunc1intenaFieldHostfn1slc1hostrxsofintenaMask  = 0x1000
)

func (r *RegisterHostslc1hostfunc1intenaType) GetHostfn1slc1hostrxsofintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostfunc1intenaFieldHostfn1slc1hostrxsofintenaMask) != 0
}

func (r *RegisterHostslc1hostfunc1intenaType) SetHostfn1slc1hostrxsofintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostfunc1intenaFieldHostfn1slc1hostrxsofintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostfunc1intenaFieldHostfn1slc1hostrxsofintenaMask)
	}
}

const (
	RegisterHostslc1hostfunc1intenaFieldHostfn1slc1hostrxeofintenaShift = 13
	RegisterHostslc1hostfunc1intenaFieldHostfn1slc1hostrxeofintenaMask  = 0x2000
)

func (r *RegisterHostslc1hostfunc1intenaType) GetHostfn1slc1hostrxeofintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostfunc1intenaFieldHostfn1slc1hostrxeofintenaMask) != 0
}

func (r *RegisterHostslc1hostfunc1intenaType) SetHostfn1slc1hostrxeofintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostfunc1intenaFieldHostfn1slc1hostrxeofintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostfunc1intenaFieldHostfn1slc1hostrxeofintenaMask)
	}
}

const (
	RegisterHostslc1hostfunc1intenaFieldHostfn1slc1hostrxstartintenaShift = 14
	RegisterHostslc1hostfunc1intenaFieldHostfn1slc1hostrxstartintenaMask  = 0x4000
)

func (r *RegisterHostslc1hostfunc1intenaType) GetHostfn1slc1hostrxstartintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostfunc1intenaFieldHostfn1slc1hostrxstartintenaMask) != 0
}

func (r *RegisterHostslc1hostfunc1intenaType) SetHostfn1slc1hostrxstartintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostfunc1intenaFieldHostfn1slc1hostrxstartintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostfunc1intenaFieldHostfn1slc1hostrxstartintenaMask)
	}
}

const (
	RegisterHostslc1hostfunc1intenaFieldHostfn1slc1hosttxstartintenaShift = 15
	RegisterHostslc1hostfunc1intenaFieldHostfn1slc1hosttxstartintenaMask  = 0x8000
)

func (r *RegisterHostslc1hostfunc1intenaType) GetHostfn1slc1hosttxstartintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostfunc1intenaFieldHostfn1slc1hosttxstartintenaMask) != 0
}

func (r *RegisterHostslc1hostfunc1intenaType) SetHostfn1slc1hosttxstartintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostfunc1intenaFieldHostfn1slc1hosttxstartintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostfunc1intenaFieldHostfn1slc1hosttxstartintenaMask)
	}
}

const (
	RegisterHostslc1hostfunc1intenaFieldHostfn1slc1rxudfintenaShift = 16
	RegisterHostslc1hostfunc1intenaFieldHostfn1slc1rxudfintenaMask  = 0x10000
)

func (r *RegisterHostslc1hostfunc1intenaType) GetHostfn1slc1rxudfintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostfunc1intenaFieldHostfn1slc1rxudfintenaMask) != 0
}

func (r *RegisterHostslc1hostfunc1intenaType) SetHostfn1slc1rxudfintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostfunc1intenaFieldHostfn1slc1rxudfintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostfunc1intenaFieldHostfn1slc1rxudfintenaMask)
	}
}

const (
	RegisterHostslc1hostfunc1intenaFieldHostfn1slc1txovfintenaShift = 17
	RegisterHostslc1hostfunc1intenaFieldHostfn1slc1txovfintenaMask  = 0x20000
)

func (r *RegisterHostslc1hostfunc1intenaType) GetHostfn1slc1txovfintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostfunc1intenaFieldHostfn1slc1txovfintenaMask) != 0
}

func (r *RegisterHostslc1hostfunc1intenaType) SetHostfn1slc1txovfintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostfunc1intenaFieldHostfn1slc1txovfintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostfunc1intenaFieldHostfn1slc1txovfintenaMask)
	}
}

const (
	RegisterHostslc1hostfunc1intenaFieldHostfn1slc1rxpfvalidintenaShift = 18
	RegisterHostslc1hostfunc1intenaFieldHostfn1slc1rxpfvalidintenaMask  = 0x40000
)

func (r *RegisterHostslc1hostfunc1intenaType) GetHostfn1slc1rxpfvalidintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostfunc1intenaFieldHostfn1slc1rxpfvalidintenaMask) != 0
}

func (r *RegisterHostslc1hostfunc1intenaType) SetHostfn1slc1rxpfvalidintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostfunc1intenaFieldHostfn1slc1rxpfvalidintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostfunc1intenaFieldHostfn1slc1rxpfvalidintenaMask)
	}
}

const (
	RegisterHostslc1hostfunc1intenaFieldHostfn1slc1extbit0intenaShift = 19
	RegisterHostslc1hostfunc1intenaFieldHostfn1slc1extbit0intenaMask  = 0x80000
)

func (r *RegisterHostslc1hostfunc1intenaType) GetHostfn1slc1extbit0intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostfunc1intenaFieldHostfn1slc1extbit0intenaMask) != 0
}

func (r *RegisterHostslc1hostfunc1intenaType) SetHostfn1slc1extbit0intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostfunc1intenaFieldHostfn1slc1extbit0intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostfunc1intenaFieldHostfn1slc1extbit0intenaMask)
	}
}

const (
	RegisterHostslc1hostfunc1intenaFieldHostfn1slc1extbit1intenaShift = 20
	RegisterHostslc1hostfunc1intenaFieldHostfn1slc1extbit1intenaMask  = 0x100000
)

func (r *RegisterHostslc1hostfunc1intenaType) GetHostfn1slc1extbit1intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostfunc1intenaFieldHostfn1slc1extbit1intenaMask) != 0
}

func (r *RegisterHostslc1hostfunc1intenaType) SetHostfn1slc1extbit1intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostfunc1intenaFieldHostfn1slc1extbit1intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostfunc1intenaFieldHostfn1slc1extbit1intenaMask)
	}
}

const (
	RegisterHostslc1hostfunc1intenaFieldHostfn1slc1extbit2intenaShift = 21
	RegisterHostslc1hostfunc1intenaFieldHostfn1slc1extbit2intenaMask  = 0x200000
)

func (r *RegisterHostslc1hostfunc1intenaType) GetHostfn1slc1extbit2intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostfunc1intenaFieldHostfn1slc1extbit2intenaMask) != 0
}

func (r *RegisterHostslc1hostfunc1intenaType) SetHostfn1slc1extbit2intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostfunc1intenaFieldHostfn1slc1extbit2intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostfunc1intenaFieldHostfn1slc1extbit2intenaMask)
	}
}

const (
	RegisterHostslc1hostfunc1intenaFieldHostfn1slc1extbit3intenaShift = 22
	RegisterHostslc1hostfunc1intenaFieldHostfn1slc1extbit3intenaMask  = 0x400000
)

func (r *RegisterHostslc1hostfunc1intenaType) GetHostfn1slc1extbit3intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostfunc1intenaFieldHostfn1slc1extbit3intenaMask) != 0
}

func (r *RegisterHostslc1hostfunc1intenaType) SetHostfn1slc1extbit3intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostfunc1intenaFieldHostfn1slc1extbit3intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostfunc1intenaFieldHostfn1slc1extbit3intenaMask)
	}
}

const (
	RegisterHostslc1hostfunc1intenaFieldHostfn1slc1wifirxnewpacketintenaShift = 23
	RegisterHostslc1hostfunc1intenaFieldHostfn1slc1wifirxnewpacketintenaMask  = 0x800000
)

func (r *RegisterHostslc1hostfunc1intenaType) GetHostfn1slc1wifirxnewpacketintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostfunc1intenaFieldHostfn1slc1wifirxnewpacketintenaMask) != 0
}

func (r *RegisterHostslc1hostfunc1intenaType) SetHostfn1slc1wifirxnewpacketintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostfunc1intenaFieldHostfn1slc1wifirxnewpacketintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostfunc1intenaFieldHostfn1slc1wifirxnewpacketintenaMask)
	}
}

const (
	RegisterHostslc1hostfunc1intenaFieldHostfn1slc1hostrdretryintenaShift = 24
	RegisterHostslc1hostfunc1intenaFieldHostfn1slc1hostrdretryintenaMask  = 0x1000000
)

func (r *RegisterHostslc1hostfunc1intenaType) GetHostfn1slc1hostrdretryintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostfunc1intenaFieldHostfn1slc1hostrdretryintenaMask) != 0
}

func (r *RegisterHostslc1hostfunc1intenaType) SetHostfn1slc1hostrdretryintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostfunc1intenaFieldHostfn1slc1hostrdretryintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostfunc1intenaFieldHostfn1slc1hostrdretryintenaMask)
	}
}

const (
	RegisterHostslc1hostfunc1intenaFieldHostfn1slc1btrxnewpacketintenaShift = 25
	RegisterHostslc1hostfunc1intenaFieldHostfn1slc1btrxnewpacketintenaMask  = 0x2000000
)

func (r *RegisterHostslc1hostfunc1intenaType) GetHostfn1slc1btrxnewpacketintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostfunc1intenaFieldHostfn1slc1btrxnewpacketintenaMask) != 0
}

func (r *RegisterHostslc1hostfunc1intenaType) SetHostfn1slc1btrxnewpacketintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostfunc1intenaFieldHostfn1slc1btrxnewpacketintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostfunc1intenaFieldHostfn1slc1btrxnewpacketintenaMask)
	}
}

type RegisterHostslc0hostfunc2intenaType uint32

func (r *RegisterHostslc0hostfunc2intenaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslc0hostfunc2intenaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslc0hostfunc2intenaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslc0hostfunc2intenaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslc0hostfunc2intenaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslc0hostfunc2intenaFieldHostfn2slc0tohostbit0intenaShift = 0
	RegisterHostslc0hostfunc2intenaFieldHostfn2slc0tohostbit0intenaMask  = 0x1
)

func (r *RegisterHostslc0hostfunc2intenaType) GetHostfn2slc0tohostbit0intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostfunc2intenaFieldHostfn2slc0tohostbit0intenaMask) != 0
}

func (r *RegisterHostslc0hostfunc2intenaType) SetHostfn2slc0tohostbit0intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostfunc2intenaFieldHostfn2slc0tohostbit0intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostfunc2intenaFieldHostfn2slc0tohostbit0intenaMask)
	}
}

const (
	RegisterHostslc0hostfunc2intenaFieldHostfn2slc0tohostbit1intenaShift = 1
	RegisterHostslc0hostfunc2intenaFieldHostfn2slc0tohostbit1intenaMask  = 0x2
)

func (r *RegisterHostslc0hostfunc2intenaType) GetHostfn2slc0tohostbit1intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostfunc2intenaFieldHostfn2slc0tohostbit1intenaMask) != 0
}

func (r *RegisterHostslc0hostfunc2intenaType) SetHostfn2slc0tohostbit1intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostfunc2intenaFieldHostfn2slc0tohostbit1intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostfunc2intenaFieldHostfn2slc0tohostbit1intenaMask)
	}
}

const (
	RegisterHostslc0hostfunc2intenaFieldHostfn2slc0tohostbit2intenaShift = 2
	RegisterHostslc0hostfunc2intenaFieldHostfn2slc0tohostbit2intenaMask  = 0x4
)

func (r *RegisterHostslc0hostfunc2intenaType) GetHostfn2slc0tohostbit2intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostfunc2intenaFieldHostfn2slc0tohostbit2intenaMask) != 0
}

func (r *RegisterHostslc0hostfunc2intenaType) SetHostfn2slc0tohostbit2intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostfunc2intenaFieldHostfn2slc0tohostbit2intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostfunc2intenaFieldHostfn2slc0tohostbit2intenaMask)
	}
}

const (
	RegisterHostslc0hostfunc2intenaFieldHostfn2slc0tohostbit3intenaShift = 3
	RegisterHostslc0hostfunc2intenaFieldHostfn2slc0tohostbit3intenaMask  = 0x8
)

func (r *RegisterHostslc0hostfunc2intenaType) GetHostfn2slc0tohostbit3intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostfunc2intenaFieldHostfn2slc0tohostbit3intenaMask) != 0
}

func (r *RegisterHostslc0hostfunc2intenaType) SetHostfn2slc0tohostbit3intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostfunc2intenaFieldHostfn2slc0tohostbit3intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostfunc2intenaFieldHostfn2slc0tohostbit3intenaMask)
	}
}

const (
	RegisterHostslc0hostfunc2intenaFieldHostfn2slc0tohostbit4intenaShift = 4
	RegisterHostslc0hostfunc2intenaFieldHostfn2slc0tohostbit4intenaMask  = 0x10
)

func (r *RegisterHostslc0hostfunc2intenaType) GetHostfn2slc0tohostbit4intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostfunc2intenaFieldHostfn2slc0tohostbit4intenaMask) != 0
}

func (r *RegisterHostslc0hostfunc2intenaType) SetHostfn2slc0tohostbit4intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostfunc2intenaFieldHostfn2slc0tohostbit4intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostfunc2intenaFieldHostfn2slc0tohostbit4intenaMask)
	}
}

const (
	RegisterHostslc0hostfunc2intenaFieldHostfn2slc0tohostbit5intenaShift = 5
	RegisterHostslc0hostfunc2intenaFieldHostfn2slc0tohostbit5intenaMask  = 0x20
)

func (r *RegisterHostslc0hostfunc2intenaType) GetHostfn2slc0tohostbit5intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostfunc2intenaFieldHostfn2slc0tohostbit5intenaMask) != 0
}

func (r *RegisterHostslc0hostfunc2intenaType) SetHostfn2slc0tohostbit5intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostfunc2intenaFieldHostfn2slc0tohostbit5intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostfunc2intenaFieldHostfn2slc0tohostbit5intenaMask)
	}
}

const (
	RegisterHostslc0hostfunc2intenaFieldHostfn2slc0tohostbit6intenaShift = 6
	RegisterHostslc0hostfunc2intenaFieldHostfn2slc0tohostbit6intenaMask  = 0x40
)

func (r *RegisterHostslc0hostfunc2intenaType) GetHostfn2slc0tohostbit6intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostfunc2intenaFieldHostfn2slc0tohostbit6intenaMask) != 0
}

func (r *RegisterHostslc0hostfunc2intenaType) SetHostfn2slc0tohostbit6intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostfunc2intenaFieldHostfn2slc0tohostbit6intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostfunc2intenaFieldHostfn2slc0tohostbit6intenaMask)
	}
}

const (
	RegisterHostslc0hostfunc2intenaFieldHostfn2slc0tohostbit7intenaShift = 7
	RegisterHostslc0hostfunc2intenaFieldHostfn2slc0tohostbit7intenaMask  = 0x80
)

func (r *RegisterHostslc0hostfunc2intenaType) GetHostfn2slc0tohostbit7intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostfunc2intenaFieldHostfn2slc0tohostbit7intenaMask) != 0
}

func (r *RegisterHostslc0hostfunc2intenaType) SetHostfn2slc0tohostbit7intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostfunc2intenaFieldHostfn2slc0tohostbit7intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostfunc2intenaFieldHostfn2slc0tohostbit7intenaMask)
	}
}

const (
	RegisterHostslc0hostfunc2intenaFieldHostfn2slc0token01to0intenaShift = 8
	RegisterHostslc0hostfunc2intenaFieldHostfn2slc0token01to0intenaMask  = 0x100
)

func (r *RegisterHostslc0hostfunc2intenaType) GetHostfn2slc0token01to0intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostfunc2intenaFieldHostfn2slc0token01to0intenaMask) != 0
}

func (r *RegisterHostslc0hostfunc2intenaType) SetHostfn2slc0token01to0intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostfunc2intenaFieldHostfn2slc0token01to0intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostfunc2intenaFieldHostfn2slc0token01to0intenaMask)
	}
}

const (
	RegisterHostslc0hostfunc2intenaFieldHostfn2slc0token11to0intenaShift = 9
	RegisterHostslc0hostfunc2intenaFieldHostfn2slc0token11to0intenaMask  = 0x200
)

func (r *RegisterHostslc0hostfunc2intenaType) GetHostfn2slc0token11to0intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostfunc2intenaFieldHostfn2slc0token11to0intenaMask) != 0
}

func (r *RegisterHostslc0hostfunc2intenaType) SetHostfn2slc0token11to0intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostfunc2intenaFieldHostfn2slc0token11to0intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostfunc2intenaFieldHostfn2slc0token11to0intenaMask)
	}
}

const (
	RegisterHostslc0hostfunc2intenaFieldHostfn2slc0token00to1intenaShift = 10
	RegisterHostslc0hostfunc2intenaFieldHostfn2slc0token00to1intenaMask  = 0x400
)

func (r *RegisterHostslc0hostfunc2intenaType) GetHostfn2slc0token00to1intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostfunc2intenaFieldHostfn2slc0token00to1intenaMask) != 0
}

func (r *RegisterHostslc0hostfunc2intenaType) SetHostfn2slc0token00to1intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostfunc2intenaFieldHostfn2slc0token00to1intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostfunc2intenaFieldHostfn2slc0token00to1intenaMask)
	}
}

const (
	RegisterHostslc0hostfunc2intenaFieldHostfn2slc0token10to1intenaShift = 11
	RegisterHostslc0hostfunc2intenaFieldHostfn2slc0token10to1intenaMask  = 0x800
)

func (r *RegisterHostslc0hostfunc2intenaType) GetHostfn2slc0token10to1intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostfunc2intenaFieldHostfn2slc0token10to1intenaMask) != 0
}

func (r *RegisterHostslc0hostfunc2intenaType) SetHostfn2slc0token10to1intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostfunc2intenaFieldHostfn2slc0token10to1intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostfunc2intenaFieldHostfn2slc0token10to1intenaMask)
	}
}

const (
	RegisterHostslc0hostfunc2intenaFieldHostfn2slc0hostrxsofintenaShift = 12
	RegisterHostslc0hostfunc2intenaFieldHostfn2slc0hostrxsofintenaMask  = 0x1000
)

func (r *RegisterHostslc0hostfunc2intenaType) GetHostfn2slc0hostrxsofintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostfunc2intenaFieldHostfn2slc0hostrxsofintenaMask) != 0
}

func (r *RegisterHostslc0hostfunc2intenaType) SetHostfn2slc0hostrxsofintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostfunc2intenaFieldHostfn2slc0hostrxsofintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostfunc2intenaFieldHostfn2slc0hostrxsofintenaMask)
	}
}

const (
	RegisterHostslc0hostfunc2intenaFieldHostfn2slc0hostrxeofintenaShift = 13
	RegisterHostslc0hostfunc2intenaFieldHostfn2slc0hostrxeofintenaMask  = 0x2000
)

func (r *RegisterHostslc0hostfunc2intenaType) GetHostfn2slc0hostrxeofintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostfunc2intenaFieldHostfn2slc0hostrxeofintenaMask) != 0
}

func (r *RegisterHostslc0hostfunc2intenaType) SetHostfn2slc0hostrxeofintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostfunc2intenaFieldHostfn2slc0hostrxeofintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostfunc2intenaFieldHostfn2slc0hostrxeofintenaMask)
	}
}

const (
	RegisterHostslc0hostfunc2intenaFieldHostfn2slc0hostrxstartintenaShift = 14
	RegisterHostslc0hostfunc2intenaFieldHostfn2slc0hostrxstartintenaMask  = 0x4000
)

func (r *RegisterHostslc0hostfunc2intenaType) GetHostfn2slc0hostrxstartintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostfunc2intenaFieldHostfn2slc0hostrxstartintenaMask) != 0
}

func (r *RegisterHostslc0hostfunc2intenaType) SetHostfn2slc0hostrxstartintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostfunc2intenaFieldHostfn2slc0hostrxstartintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostfunc2intenaFieldHostfn2slc0hostrxstartintenaMask)
	}
}

const (
	RegisterHostslc0hostfunc2intenaFieldHostfn2slc0hosttxstartintenaShift = 15
	RegisterHostslc0hostfunc2intenaFieldHostfn2slc0hosttxstartintenaMask  = 0x8000
)

func (r *RegisterHostslc0hostfunc2intenaType) GetHostfn2slc0hosttxstartintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostfunc2intenaFieldHostfn2slc0hosttxstartintenaMask) != 0
}

func (r *RegisterHostslc0hostfunc2intenaType) SetHostfn2slc0hosttxstartintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostfunc2intenaFieldHostfn2slc0hosttxstartintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostfunc2intenaFieldHostfn2slc0hosttxstartintenaMask)
	}
}

const (
	RegisterHostslc0hostfunc2intenaFieldHostfn2slc0rxudfintenaShift = 16
	RegisterHostslc0hostfunc2intenaFieldHostfn2slc0rxudfintenaMask  = 0x10000
)

func (r *RegisterHostslc0hostfunc2intenaType) GetHostfn2slc0rxudfintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostfunc2intenaFieldHostfn2slc0rxudfintenaMask) != 0
}

func (r *RegisterHostslc0hostfunc2intenaType) SetHostfn2slc0rxudfintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostfunc2intenaFieldHostfn2slc0rxudfintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostfunc2intenaFieldHostfn2slc0rxudfintenaMask)
	}
}

const (
	RegisterHostslc0hostfunc2intenaFieldHostfn2slc0txovfintenaShift = 17
	RegisterHostslc0hostfunc2intenaFieldHostfn2slc0txovfintenaMask  = 0x20000
)

func (r *RegisterHostslc0hostfunc2intenaType) GetHostfn2slc0txovfintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostfunc2intenaFieldHostfn2slc0txovfintenaMask) != 0
}

func (r *RegisterHostslc0hostfunc2intenaType) SetHostfn2slc0txovfintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostfunc2intenaFieldHostfn2slc0txovfintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostfunc2intenaFieldHostfn2slc0txovfintenaMask)
	}
}

const (
	RegisterHostslc0hostfunc2intenaFieldHostfn2slc0rxpfvalidintenaShift = 18
	RegisterHostslc0hostfunc2intenaFieldHostfn2slc0rxpfvalidintenaMask  = 0x40000
)

func (r *RegisterHostslc0hostfunc2intenaType) GetHostfn2slc0rxpfvalidintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostfunc2intenaFieldHostfn2slc0rxpfvalidintenaMask) != 0
}

func (r *RegisterHostslc0hostfunc2intenaType) SetHostfn2slc0rxpfvalidintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostfunc2intenaFieldHostfn2slc0rxpfvalidintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostfunc2intenaFieldHostfn2slc0rxpfvalidintenaMask)
	}
}

const (
	RegisterHostslc0hostfunc2intenaFieldHostfn2slc0extbit0intenaShift = 19
	RegisterHostslc0hostfunc2intenaFieldHostfn2slc0extbit0intenaMask  = 0x80000
)

func (r *RegisterHostslc0hostfunc2intenaType) GetHostfn2slc0extbit0intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostfunc2intenaFieldHostfn2slc0extbit0intenaMask) != 0
}

func (r *RegisterHostslc0hostfunc2intenaType) SetHostfn2slc0extbit0intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostfunc2intenaFieldHostfn2slc0extbit0intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostfunc2intenaFieldHostfn2slc0extbit0intenaMask)
	}
}

const (
	RegisterHostslc0hostfunc2intenaFieldHostfn2slc0extbit1intenaShift = 20
	RegisterHostslc0hostfunc2intenaFieldHostfn2slc0extbit1intenaMask  = 0x100000
)

func (r *RegisterHostslc0hostfunc2intenaType) GetHostfn2slc0extbit1intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostfunc2intenaFieldHostfn2slc0extbit1intenaMask) != 0
}

func (r *RegisterHostslc0hostfunc2intenaType) SetHostfn2slc0extbit1intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostfunc2intenaFieldHostfn2slc0extbit1intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostfunc2intenaFieldHostfn2slc0extbit1intenaMask)
	}
}

const (
	RegisterHostslc0hostfunc2intenaFieldHostfn2slc0extbit2intenaShift = 21
	RegisterHostslc0hostfunc2intenaFieldHostfn2slc0extbit2intenaMask  = 0x200000
)

func (r *RegisterHostslc0hostfunc2intenaType) GetHostfn2slc0extbit2intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostfunc2intenaFieldHostfn2slc0extbit2intenaMask) != 0
}

func (r *RegisterHostslc0hostfunc2intenaType) SetHostfn2slc0extbit2intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostfunc2intenaFieldHostfn2slc0extbit2intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostfunc2intenaFieldHostfn2slc0extbit2intenaMask)
	}
}

const (
	RegisterHostslc0hostfunc2intenaFieldHostfn2slc0extbit3intenaShift = 22
	RegisterHostslc0hostfunc2intenaFieldHostfn2slc0extbit3intenaMask  = 0x400000
)

func (r *RegisterHostslc0hostfunc2intenaType) GetHostfn2slc0extbit3intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostfunc2intenaFieldHostfn2slc0extbit3intenaMask) != 0
}

func (r *RegisterHostslc0hostfunc2intenaType) SetHostfn2slc0extbit3intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostfunc2intenaFieldHostfn2slc0extbit3intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostfunc2intenaFieldHostfn2slc0extbit3intenaMask)
	}
}

const (
	RegisterHostslc0hostfunc2intenaFieldHostfn2slc0rxnewpacketintenaShift = 23
	RegisterHostslc0hostfunc2intenaFieldHostfn2slc0rxnewpacketintenaMask  = 0x800000
)

func (r *RegisterHostslc0hostfunc2intenaType) GetHostfn2slc0rxnewpacketintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostfunc2intenaFieldHostfn2slc0rxnewpacketintenaMask) != 0
}

func (r *RegisterHostslc0hostfunc2intenaType) SetHostfn2slc0rxnewpacketintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostfunc2intenaFieldHostfn2slc0rxnewpacketintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostfunc2intenaFieldHostfn2slc0rxnewpacketintenaMask)
	}
}

const (
	RegisterHostslc0hostfunc2intenaFieldHostfn2slc0hostrdretryintenaShift = 24
	RegisterHostslc0hostfunc2intenaFieldHostfn2slc0hostrdretryintenaMask  = 0x1000000
)

func (r *RegisterHostslc0hostfunc2intenaType) GetHostfn2slc0hostrdretryintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostfunc2intenaFieldHostfn2slc0hostrdretryintenaMask) != 0
}

func (r *RegisterHostslc0hostfunc2intenaType) SetHostfn2slc0hostrdretryintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostfunc2intenaFieldHostfn2slc0hostrdretryintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostfunc2intenaFieldHostfn2slc0hostrdretryintenaMask)
	}
}

const (
	RegisterHostslc0hostfunc2intenaFieldHostfn2gpiosdiointenaShift = 25
	RegisterHostslc0hostfunc2intenaFieldHostfn2gpiosdiointenaMask  = 0x2000000
)

func (r *RegisterHostslc0hostfunc2intenaType) GetHostfn2gpiosdiointena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostfunc2intenaFieldHostfn2gpiosdiointenaMask) != 0
}

func (r *RegisterHostslc0hostfunc2intenaType) SetHostfn2gpiosdiointena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostfunc2intenaFieldHostfn2gpiosdiointenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostfunc2intenaFieldHostfn2gpiosdiointenaMask)
	}
}

type RegisterHostslc1hostfunc2intenaType uint32

func (r *RegisterHostslc1hostfunc2intenaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslc1hostfunc2intenaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslc1hostfunc2intenaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslc1hostfunc2intenaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslc1hostfunc2intenaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslc1hostfunc2intenaFieldHostfn2slc1tohostbit0intenaShift = 0
	RegisterHostslc1hostfunc2intenaFieldHostfn2slc1tohostbit0intenaMask  = 0x1
)

func (r *RegisterHostslc1hostfunc2intenaType) GetHostfn2slc1tohostbit0intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostfunc2intenaFieldHostfn2slc1tohostbit0intenaMask) != 0
}

func (r *RegisterHostslc1hostfunc2intenaType) SetHostfn2slc1tohostbit0intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostfunc2intenaFieldHostfn2slc1tohostbit0intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostfunc2intenaFieldHostfn2slc1tohostbit0intenaMask)
	}
}

const (
	RegisterHostslc1hostfunc2intenaFieldHostfn2slc1tohostbit1intenaShift = 1
	RegisterHostslc1hostfunc2intenaFieldHostfn2slc1tohostbit1intenaMask  = 0x2
)

func (r *RegisterHostslc1hostfunc2intenaType) GetHostfn2slc1tohostbit1intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostfunc2intenaFieldHostfn2slc1tohostbit1intenaMask) != 0
}

func (r *RegisterHostslc1hostfunc2intenaType) SetHostfn2slc1tohostbit1intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostfunc2intenaFieldHostfn2slc1tohostbit1intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostfunc2intenaFieldHostfn2slc1tohostbit1intenaMask)
	}
}

const (
	RegisterHostslc1hostfunc2intenaFieldHostfn2slc1tohostbit2intenaShift = 2
	RegisterHostslc1hostfunc2intenaFieldHostfn2slc1tohostbit2intenaMask  = 0x4
)

func (r *RegisterHostslc1hostfunc2intenaType) GetHostfn2slc1tohostbit2intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostfunc2intenaFieldHostfn2slc1tohostbit2intenaMask) != 0
}

func (r *RegisterHostslc1hostfunc2intenaType) SetHostfn2slc1tohostbit2intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostfunc2intenaFieldHostfn2slc1tohostbit2intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostfunc2intenaFieldHostfn2slc1tohostbit2intenaMask)
	}
}

const (
	RegisterHostslc1hostfunc2intenaFieldHostfn2slc1tohostbit3intenaShift = 3
	RegisterHostslc1hostfunc2intenaFieldHostfn2slc1tohostbit3intenaMask  = 0x8
)

func (r *RegisterHostslc1hostfunc2intenaType) GetHostfn2slc1tohostbit3intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostfunc2intenaFieldHostfn2slc1tohostbit3intenaMask) != 0
}

func (r *RegisterHostslc1hostfunc2intenaType) SetHostfn2slc1tohostbit3intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostfunc2intenaFieldHostfn2slc1tohostbit3intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostfunc2intenaFieldHostfn2slc1tohostbit3intenaMask)
	}
}

const (
	RegisterHostslc1hostfunc2intenaFieldHostfn2slc1tohostbit4intenaShift = 4
	RegisterHostslc1hostfunc2intenaFieldHostfn2slc1tohostbit4intenaMask  = 0x10
)

func (r *RegisterHostslc1hostfunc2intenaType) GetHostfn2slc1tohostbit4intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostfunc2intenaFieldHostfn2slc1tohostbit4intenaMask) != 0
}

func (r *RegisterHostslc1hostfunc2intenaType) SetHostfn2slc1tohostbit4intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostfunc2intenaFieldHostfn2slc1tohostbit4intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostfunc2intenaFieldHostfn2slc1tohostbit4intenaMask)
	}
}

const (
	RegisterHostslc1hostfunc2intenaFieldHostfn2slc1tohostbit5intenaShift = 5
	RegisterHostslc1hostfunc2intenaFieldHostfn2slc1tohostbit5intenaMask  = 0x20
)

func (r *RegisterHostslc1hostfunc2intenaType) GetHostfn2slc1tohostbit5intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostfunc2intenaFieldHostfn2slc1tohostbit5intenaMask) != 0
}

func (r *RegisterHostslc1hostfunc2intenaType) SetHostfn2slc1tohostbit5intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostfunc2intenaFieldHostfn2slc1tohostbit5intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostfunc2intenaFieldHostfn2slc1tohostbit5intenaMask)
	}
}

const (
	RegisterHostslc1hostfunc2intenaFieldHostfn2slc1tohostbit6intenaShift = 6
	RegisterHostslc1hostfunc2intenaFieldHostfn2slc1tohostbit6intenaMask  = 0x40
)

func (r *RegisterHostslc1hostfunc2intenaType) GetHostfn2slc1tohostbit6intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostfunc2intenaFieldHostfn2slc1tohostbit6intenaMask) != 0
}

func (r *RegisterHostslc1hostfunc2intenaType) SetHostfn2slc1tohostbit6intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostfunc2intenaFieldHostfn2slc1tohostbit6intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostfunc2intenaFieldHostfn2slc1tohostbit6intenaMask)
	}
}

const (
	RegisterHostslc1hostfunc2intenaFieldHostfn2slc1tohostbit7intenaShift = 7
	RegisterHostslc1hostfunc2intenaFieldHostfn2slc1tohostbit7intenaMask  = 0x80
)

func (r *RegisterHostslc1hostfunc2intenaType) GetHostfn2slc1tohostbit7intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostfunc2intenaFieldHostfn2slc1tohostbit7intenaMask) != 0
}

func (r *RegisterHostslc1hostfunc2intenaType) SetHostfn2slc1tohostbit7intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostfunc2intenaFieldHostfn2slc1tohostbit7intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostfunc2intenaFieldHostfn2slc1tohostbit7intenaMask)
	}
}

const (
	RegisterHostslc1hostfunc2intenaFieldHostfn2slc1token01to0intenaShift = 8
	RegisterHostslc1hostfunc2intenaFieldHostfn2slc1token01to0intenaMask  = 0x100
)

func (r *RegisterHostslc1hostfunc2intenaType) GetHostfn2slc1token01to0intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostfunc2intenaFieldHostfn2slc1token01to0intenaMask) != 0
}

func (r *RegisterHostslc1hostfunc2intenaType) SetHostfn2slc1token01to0intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostfunc2intenaFieldHostfn2slc1token01to0intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostfunc2intenaFieldHostfn2slc1token01to0intenaMask)
	}
}

const (
	RegisterHostslc1hostfunc2intenaFieldHostfn2slc1token11to0intenaShift = 9
	RegisterHostslc1hostfunc2intenaFieldHostfn2slc1token11to0intenaMask  = 0x200
)

func (r *RegisterHostslc1hostfunc2intenaType) GetHostfn2slc1token11to0intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostfunc2intenaFieldHostfn2slc1token11to0intenaMask) != 0
}

func (r *RegisterHostslc1hostfunc2intenaType) SetHostfn2slc1token11to0intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostfunc2intenaFieldHostfn2slc1token11to0intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostfunc2intenaFieldHostfn2slc1token11to0intenaMask)
	}
}

const (
	RegisterHostslc1hostfunc2intenaFieldHostfn2slc1token00to1intenaShift = 10
	RegisterHostslc1hostfunc2intenaFieldHostfn2slc1token00to1intenaMask  = 0x400
)

func (r *RegisterHostslc1hostfunc2intenaType) GetHostfn2slc1token00to1intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostfunc2intenaFieldHostfn2slc1token00to1intenaMask) != 0
}

func (r *RegisterHostslc1hostfunc2intenaType) SetHostfn2slc1token00to1intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostfunc2intenaFieldHostfn2slc1token00to1intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostfunc2intenaFieldHostfn2slc1token00to1intenaMask)
	}
}

const (
	RegisterHostslc1hostfunc2intenaFieldHostfn2slc1token10to1intenaShift = 11
	RegisterHostslc1hostfunc2intenaFieldHostfn2slc1token10to1intenaMask  = 0x800
)

func (r *RegisterHostslc1hostfunc2intenaType) GetHostfn2slc1token10to1intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostfunc2intenaFieldHostfn2slc1token10to1intenaMask) != 0
}

func (r *RegisterHostslc1hostfunc2intenaType) SetHostfn2slc1token10to1intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostfunc2intenaFieldHostfn2slc1token10to1intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostfunc2intenaFieldHostfn2slc1token10to1intenaMask)
	}
}

const (
	RegisterHostslc1hostfunc2intenaFieldHostfn2slc1hostrxsofintenaShift = 12
	RegisterHostslc1hostfunc2intenaFieldHostfn2slc1hostrxsofintenaMask  = 0x1000
)

func (r *RegisterHostslc1hostfunc2intenaType) GetHostfn2slc1hostrxsofintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostfunc2intenaFieldHostfn2slc1hostrxsofintenaMask) != 0
}

func (r *RegisterHostslc1hostfunc2intenaType) SetHostfn2slc1hostrxsofintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostfunc2intenaFieldHostfn2slc1hostrxsofintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostfunc2intenaFieldHostfn2slc1hostrxsofintenaMask)
	}
}

const (
	RegisterHostslc1hostfunc2intenaFieldHostfn2slc1hostrxeofintenaShift = 13
	RegisterHostslc1hostfunc2intenaFieldHostfn2slc1hostrxeofintenaMask  = 0x2000
)

func (r *RegisterHostslc1hostfunc2intenaType) GetHostfn2slc1hostrxeofintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostfunc2intenaFieldHostfn2slc1hostrxeofintenaMask) != 0
}

func (r *RegisterHostslc1hostfunc2intenaType) SetHostfn2slc1hostrxeofintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostfunc2intenaFieldHostfn2slc1hostrxeofintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostfunc2intenaFieldHostfn2slc1hostrxeofintenaMask)
	}
}

const (
	RegisterHostslc1hostfunc2intenaFieldHostfn2slc1hostrxstartintenaShift = 14
	RegisterHostslc1hostfunc2intenaFieldHostfn2slc1hostrxstartintenaMask  = 0x4000
)

func (r *RegisterHostslc1hostfunc2intenaType) GetHostfn2slc1hostrxstartintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostfunc2intenaFieldHostfn2slc1hostrxstartintenaMask) != 0
}

func (r *RegisterHostslc1hostfunc2intenaType) SetHostfn2slc1hostrxstartintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostfunc2intenaFieldHostfn2slc1hostrxstartintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostfunc2intenaFieldHostfn2slc1hostrxstartintenaMask)
	}
}

const (
	RegisterHostslc1hostfunc2intenaFieldHostfn2slc1hosttxstartintenaShift = 15
	RegisterHostslc1hostfunc2intenaFieldHostfn2slc1hosttxstartintenaMask  = 0x8000
)

func (r *RegisterHostslc1hostfunc2intenaType) GetHostfn2slc1hosttxstartintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostfunc2intenaFieldHostfn2slc1hosttxstartintenaMask) != 0
}

func (r *RegisterHostslc1hostfunc2intenaType) SetHostfn2slc1hosttxstartintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostfunc2intenaFieldHostfn2slc1hosttxstartintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostfunc2intenaFieldHostfn2slc1hosttxstartintenaMask)
	}
}

const (
	RegisterHostslc1hostfunc2intenaFieldHostfn2slc1rxudfintenaShift = 16
	RegisterHostslc1hostfunc2intenaFieldHostfn2slc1rxudfintenaMask  = 0x10000
)

func (r *RegisterHostslc1hostfunc2intenaType) GetHostfn2slc1rxudfintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostfunc2intenaFieldHostfn2slc1rxudfintenaMask) != 0
}

func (r *RegisterHostslc1hostfunc2intenaType) SetHostfn2slc1rxudfintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostfunc2intenaFieldHostfn2slc1rxudfintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostfunc2intenaFieldHostfn2slc1rxudfintenaMask)
	}
}

const (
	RegisterHostslc1hostfunc2intenaFieldHostfn2slc1txovfintenaShift = 17
	RegisterHostslc1hostfunc2intenaFieldHostfn2slc1txovfintenaMask  = 0x20000
)

func (r *RegisterHostslc1hostfunc2intenaType) GetHostfn2slc1txovfintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostfunc2intenaFieldHostfn2slc1txovfintenaMask) != 0
}

func (r *RegisterHostslc1hostfunc2intenaType) SetHostfn2slc1txovfintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostfunc2intenaFieldHostfn2slc1txovfintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostfunc2intenaFieldHostfn2slc1txovfintenaMask)
	}
}

const (
	RegisterHostslc1hostfunc2intenaFieldHostfn2slc1rxpfvalidintenaShift = 18
	RegisterHostslc1hostfunc2intenaFieldHostfn2slc1rxpfvalidintenaMask  = 0x40000
)

func (r *RegisterHostslc1hostfunc2intenaType) GetHostfn2slc1rxpfvalidintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostfunc2intenaFieldHostfn2slc1rxpfvalidintenaMask) != 0
}

func (r *RegisterHostslc1hostfunc2intenaType) SetHostfn2slc1rxpfvalidintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostfunc2intenaFieldHostfn2slc1rxpfvalidintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostfunc2intenaFieldHostfn2slc1rxpfvalidintenaMask)
	}
}

const (
	RegisterHostslc1hostfunc2intenaFieldHostfn2slc1extbit0intenaShift = 19
	RegisterHostslc1hostfunc2intenaFieldHostfn2slc1extbit0intenaMask  = 0x80000
)

func (r *RegisterHostslc1hostfunc2intenaType) GetHostfn2slc1extbit0intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostfunc2intenaFieldHostfn2slc1extbit0intenaMask) != 0
}

func (r *RegisterHostslc1hostfunc2intenaType) SetHostfn2slc1extbit0intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostfunc2intenaFieldHostfn2slc1extbit0intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostfunc2intenaFieldHostfn2slc1extbit0intenaMask)
	}
}

const (
	RegisterHostslc1hostfunc2intenaFieldHostfn2slc1extbit1intenaShift = 20
	RegisterHostslc1hostfunc2intenaFieldHostfn2slc1extbit1intenaMask  = 0x100000
)

func (r *RegisterHostslc1hostfunc2intenaType) GetHostfn2slc1extbit1intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostfunc2intenaFieldHostfn2slc1extbit1intenaMask) != 0
}

func (r *RegisterHostslc1hostfunc2intenaType) SetHostfn2slc1extbit1intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostfunc2intenaFieldHostfn2slc1extbit1intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostfunc2intenaFieldHostfn2slc1extbit1intenaMask)
	}
}

const (
	RegisterHostslc1hostfunc2intenaFieldHostfn2slc1extbit2intenaShift = 21
	RegisterHostslc1hostfunc2intenaFieldHostfn2slc1extbit2intenaMask  = 0x200000
)

func (r *RegisterHostslc1hostfunc2intenaType) GetHostfn2slc1extbit2intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostfunc2intenaFieldHostfn2slc1extbit2intenaMask) != 0
}

func (r *RegisterHostslc1hostfunc2intenaType) SetHostfn2slc1extbit2intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostfunc2intenaFieldHostfn2slc1extbit2intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostfunc2intenaFieldHostfn2slc1extbit2intenaMask)
	}
}

const (
	RegisterHostslc1hostfunc2intenaFieldHostfn2slc1extbit3intenaShift = 22
	RegisterHostslc1hostfunc2intenaFieldHostfn2slc1extbit3intenaMask  = 0x400000
)

func (r *RegisterHostslc1hostfunc2intenaType) GetHostfn2slc1extbit3intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostfunc2intenaFieldHostfn2slc1extbit3intenaMask) != 0
}

func (r *RegisterHostslc1hostfunc2intenaType) SetHostfn2slc1extbit3intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostfunc2intenaFieldHostfn2slc1extbit3intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostfunc2intenaFieldHostfn2slc1extbit3intenaMask)
	}
}

const (
	RegisterHostslc1hostfunc2intenaFieldHostfn2slc1wifirxnewpacketintenaShift = 23
	RegisterHostslc1hostfunc2intenaFieldHostfn2slc1wifirxnewpacketintenaMask  = 0x800000
)

func (r *RegisterHostslc1hostfunc2intenaType) GetHostfn2slc1wifirxnewpacketintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostfunc2intenaFieldHostfn2slc1wifirxnewpacketintenaMask) != 0
}

func (r *RegisterHostslc1hostfunc2intenaType) SetHostfn2slc1wifirxnewpacketintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostfunc2intenaFieldHostfn2slc1wifirxnewpacketintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostfunc2intenaFieldHostfn2slc1wifirxnewpacketintenaMask)
	}
}

const (
	RegisterHostslc1hostfunc2intenaFieldHostfn2slc1hostrdretryintenaShift = 24
	RegisterHostslc1hostfunc2intenaFieldHostfn2slc1hostrdretryintenaMask  = 0x1000000
)

func (r *RegisterHostslc1hostfunc2intenaType) GetHostfn2slc1hostrdretryintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostfunc2intenaFieldHostfn2slc1hostrdretryintenaMask) != 0
}

func (r *RegisterHostslc1hostfunc2intenaType) SetHostfn2slc1hostrdretryintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostfunc2intenaFieldHostfn2slc1hostrdretryintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostfunc2intenaFieldHostfn2slc1hostrdretryintenaMask)
	}
}

const (
	RegisterHostslc1hostfunc2intenaFieldHostfn2slc1btrxnewpacketintenaShift = 25
	RegisterHostslc1hostfunc2intenaFieldHostfn2slc1btrxnewpacketintenaMask  = 0x2000000
)

func (r *RegisterHostslc1hostfunc2intenaType) GetHostfn2slc1btrxnewpacketintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostfunc2intenaFieldHostfn2slc1btrxnewpacketintenaMask) != 0
}

func (r *RegisterHostslc1hostfunc2intenaType) SetHostfn2slc1btrxnewpacketintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostfunc2intenaFieldHostfn2slc1btrxnewpacketintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostfunc2intenaFieldHostfn2slc1btrxnewpacketintenaMask)
	}
}

type RegisterHostslc0hostintenaType uint32

func (r *RegisterHostslc0hostintenaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslc0hostintenaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslc0hostintenaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslc0hostintenaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslc0hostintenaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslc0hostintenaFieldHostslc0tohostbit0intenaShift = 0
	RegisterHostslc0hostintenaFieldHostslc0tohostbit0intenaMask  = 0x1
)

func (r *RegisterHostslc0hostintenaType) GetHostslc0tohostbit0intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintenaFieldHostslc0tohostbit0intenaMask) != 0
}

func (r *RegisterHostslc0hostintenaType) SetHostslc0tohostbit0intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintenaFieldHostslc0tohostbit0intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintenaFieldHostslc0tohostbit0intenaMask)
	}
}

const (
	RegisterHostslc0hostintenaFieldHostslc0tohostbit1intenaShift = 1
	RegisterHostslc0hostintenaFieldHostslc0tohostbit1intenaMask  = 0x2
)

func (r *RegisterHostslc0hostintenaType) GetHostslc0tohostbit1intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintenaFieldHostslc0tohostbit1intenaMask) != 0
}

func (r *RegisterHostslc0hostintenaType) SetHostslc0tohostbit1intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintenaFieldHostslc0tohostbit1intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintenaFieldHostslc0tohostbit1intenaMask)
	}
}

const (
	RegisterHostslc0hostintenaFieldHostslc0tohostbit2intenaShift = 2
	RegisterHostslc0hostintenaFieldHostslc0tohostbit2intenaMask  = 0x4
)

func (r *RegisterHostslc0hostintenaType) GetHostslc0tohostbit2intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintenaFieldHostslc0tohostbit2intenaMask) != 0
}

func (r *RegisterHostslc0hostintenaType) SetHostslc0tohostbit2intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintenaFieldHostslc0tohostbit2intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintenaFieldHostslc0tohostbit2intenaMask)
	}
}

const (
	RegisterHostslc0hostintenaFieldHostslc0tohostbit3intenaShift = 3
	RegisterHostslc0hostintenaFieldHostslc0tohostbit3intenaMask  = 0x8
)

func (r *RegisterHostslc0hostintenaType) GetHostslc0tohostbit3intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintenaFieldHostslc0tohostbit3intenaMask) != 0
}

func (r *RegisterHostslc0hostintenaType) SetHostslc0tohostbit3intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintenaFieldHostslc0tohostbit3intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintenaFieldHostslc0tohostbit3intenaMask)
	}
}

const (
	RegisterHostslc0hostintenaFieldHostslc0tohostbit4intenaShift = 4
	RegisterHostslc0hostintenaFieldHostslc0tohostbit4intenaMask  = 0x10
)

func (r *RegisterHostslc0hostintenaType) GetHostslc0tohostbit4intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintenaFieldHostslc0tohostbit4intenaMask) != 0
}

func (r *RegisterHostslc0hostintenaType) SetHostslc0tohostbit4intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintenaFieldHostslc0tohostbit4intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintenaFieldHostslc0tohostbit4intenaMask)
	}
}

const (
	RegisterHostslc0hostintenaFieldHostslc0tohostbit5intenaShift = 5
	RegisterHostslc0hostintenaFieldHostslc0tohostbit5intenaMask  = 0x20
)

func (r *RegisterHostslc0hostintenaType) GetHostslc0tohostbit5intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintenaFieldHostslc0tohostbit5intenaMask) != 0
}

func (r *RegisterHostslc0hostintenaType) SetHostslc0tohostbit5intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintenaFieldHostslc0tohostbit5intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintenaFieldHostslc0tohostbit5intenaMask)
	}
}

const (
	RegisterHostslc0hostintenaFieldHostslc0tohostbit6intenaShift = 6
	RegisterHostslc0hostintenaFieldHostslc0tohostbit6intenaMask  = 0x40
)

func (r *RegisterHostslc0hostintenaType) GetHostslc0tohostbit6intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintenaFieldHostslc0tohostbit6intenaMask) != 0
}

func (r *RegisterHostslc0hostintenaType) SetHostslc0tohostbit6intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintenaFieldHostslc0tohostbit6intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintenaFieldHostslc0tohostbit6intenaMask)
	}
}

const (
	RegisterHostslc0hostintenaFieldHostslc0tohostbit7intenaShift = 7
	RegisterHostslc0hostintenaFieldHostslc0tohostbit7intenaMask  = 0x80
)

func (r *RegisterHostslc0hostintenaType) GetHostslc0tohostbit7intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintenaFieldHostslc0tohostbit7intenaMask) != 0
}

func (r *RegisterHostslc0hostintenaType) SetHostslc0tohostbit7intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintenaFieldHostslc0tohostbit7intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintenaFieldHostslc0tohostbit7intenaMask)
	}
}

const (
	RegisterHostslc0hostintenaFieldHostslc0token01to0intenaShift = 8
	RegisterHostslc0hostintenaFieldHostslc0token01to0intenaMask  = 0x100
)

func (r *RegisterHostslc0hostintenaType) GetHostslc0token01to0intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintenaFieldHostslc0token01to0intenaMask) != 0
}

func (r *RegisterHostslc0hostintenaType) SetHostslc0token01to0intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintenaFieldHostslc0token01to0intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintenaFieldHostslc0token01to0intenaMask)
	}
}

const (
	RegisterHostslc0hostintenaFieldHostslc0token11to0intenaShift = 9
	RegisterHostslc0hostintenaFieldHostslc0token11to0intenaMask  = 0x200
)

func (r *RegisterHostslc0hostintenaType) GetHostslc0token11to0intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintenaFieldHostslc0token11to0intenaMask) != 0
}

func (r *RegisterHostslc0hostintenaType) SetHostslc0token11to0intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintenaFieldHostslc0token11to0intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintenaFieldHostslc0token11to0intenaMask)
	}
}

const (
	RegisterHostslc0hostintenaFieldHostslc0token00to1intenaShift = 10
	RegisterHostslc0hostintenaFieldHostslc0token00to1intenaMask  = 0x400
)

func (r *RegisterHostslc0hostintenaType) GetHostslc0token00to1intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintenaFieldHostslc0token00to1intenaMask) != 0
}

func (r *RegisterHostslc0hostintenaType) SetHostslc0token00to1intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintenaFieldHostslc0token00to1intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintenaFieldHostslc0token00to1intenaMask)
	}
}

const (
	RegisterHostslc0hostintenaFieldHostslc0token10to1intenaShift = 11
	RegisterHostslc0hostintenaFieldHostslc0token10to1intenaMask  = 0x800
)

func (r *RegisterHostslc0hostintenaType) GetHostslc0token10to1intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintenaFieldHostslc0token10to1intenaMask) != 0
}

func (r *RegisterHostslc0hostintenaType) SetHostslc0token10to1intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintenaFieldHostslc0token10to1intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintenaFieldHostslc0token10to1intenaMask)
	}
}

const (
	RegisterHostslc0hostintenaFieldHostslc0hostrxsofintenaShift = 12
	RegisterHostslc0hostintenaFieldHostslc0hostrxsofintenaMask  = 0x1000
)

func (r *RegisterHostslc0hostintenaType) GetHostslc0hostrxsofintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintenaFieldHostslc0hostrxsofintenaMask) != 0
}

func (r *RegisterHostslc0hostintenaType) SetHostslc0hostrxsofintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintenaFieldHostslc0hostrxsofintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintenaFieldHostslc0hostrxsofintenaMask)
	}
}

const (
	RegisterHostslc0hostintenaFieldHostslc0hostrxeofintenaShift = 13
	RegisterHostslc0hostintenaFieldHostslc0hostrxeofintenaMask  = 0x2000
)

func (r *RegisterHostslc0hostintenaType) GetHostslc0hostrxeofintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintenaFieldHostslc0hostrxeofintenaMask) != 0
}

func (r *RegisterHostslc0hostintenaType) SetHostslc0hostrxeofintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintenaFieldHostslc0hostrxeofintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintenaFieldHostslc0hostrxeofintenaMask)
	}
}

const (
	RegisterHostslc0hostintenaFieldHostslc0hostrxstartintenaShift = 14
	RegisterHostslc0hostintenaFieldHostslc0hostrxstartintenaMask  = 0x4000
)

func (r *RegisterHostslc0hostintenaType) GetHostslc0hostrxstartintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintenaFieldHostslc0hostrxstartintenaMask) != 0
}

func (r *RegisterHostslc0hostintenaType) SetHostslc0hostrxstartintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintenaFieldHostslc0hostrxstartintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintenaFieldHostslc0hostrxstartintenaMask)
	}
}

const (
	RegisterHostslc0hostintenaFieldHostslc0hosttxstartintenaShift = 15
	RegisterHostslc0hostintenaFieldHostslc0hosttxstartintenaMask  = 0x8000
)

func (r *RegisterHostslc0hostintenaType) GetHostslc0hosttxstartintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintenaFieldHostslc0hosttxstartintenaMask) != 0
}

func (r *RegisterHostslc0hostintenaType) SetHostslc0hosttxstartintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintenaFieldHostslc0hosttxstartintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintenaFieldHostslc0hosttxstartintenaMask)
	}
}

const (
	RegisterHostslc0hostintenaFieldHostslc0rxudfintenaShift = 16
	RegisterHostslc0hostintenaFieldHostslc0rxudfintenaMask  = 0x10000
)

func (r *RegisterHostslc0hostintenaType) GetHostslc0rxudfintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintenaFieldHostslc0rxudfintenaMask) != 0
}

func (r *RegisterHostslc0hostintenaType) SetHostslc0rxudfintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintenaFieldHostslc0rxudfintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintenaFieldHostslc0rxudfintenaMask)
	}
}

const (
	RegisterHostslc0hostintenaFieldHostslc0txovfintenaShift = 17
	RegisterHostslc0hostintenaFieldHostslc0txovfintenaMask  = 0x20000
)

func (r *RegisterHostslc0hostintenaType) GetHostslc0txovfintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintenaFieldHostslc0txovfintenaMask) != 0
}

func (r *RegisterHostslc0hostintenaType) SetHostslc0txovfintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintenaFieldHostslc0txovfintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintenaFieldHostslc0txovfintenaMask)
	}
}

const (
	RegisterHostslc0hostintenaFieldHostslc0rxpfvalidintenaShift = 18
	RegisterHostslc0hostintenaFieldHostslc0rxpfvalidintenaMask  = 0x40000
)

func (r *RegisterHostslc0hostintenaType) GetHostslc0rxpfvalidintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintenaFieldHostslc0rxpfvalidintenaMask) != 0
}

func (r *RegisterHostslc0hostintenaType) SetHostslc0rxpfvalidintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintenaFieldHostslc0rxpfvalidintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintenaFieldHostslc0rxpfvalidintenaMask)
	}
}

const (
	RegisterHostslc0hostintenaFieldHostslc0extbit0intenaShift = 19
	RegisterHostslc0hostintenaFieldHostslc0extbit0intenaMask  = 0x80000
)

func (r *RegisterHostslc0hostintenaType) GetHostslc0extbit0intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintenaFieldHostslc0extbit0intenaMask) != 0
}

func (r *RegisterHostslc0hostintenaType) SetHostslc0extbit0intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintenaFieldHostslc0extbit0intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintenaFieldHostslc0extbit0intenaMask)
	}
}

const (
	RegisterHostslc0hostintenaFieldHostslc0extbit1intenaShift = 20
	RegisterHostslc0hostintenaFieldHostslc0extbit1intenaMask  = 0x100000
)

func (r *RegisterHostslc0hostintenaType) GetHostslc0extbit1intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintenaFieldHostslc0extbit1intenaMask) != 0
}

func (r *RegisterHostslc0hostintenaType) SetHostslc0extbit1intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintenaFieldHostslc0extbit1intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintenaFieldHostslc0extbit1intenaMask)
	}
}

const (
	RegisterHostslc0hostintenaFieldHostslc0extbit2intenaShift = 21
	RegisterHostslc0hostintenaFieldHostslc0extbit2intenaMask  = 0x200000
)

func (r *RegisterHostslc0hostintenaType) GetHostslc0extbit2intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintenaFieldHostslc0extbit2intenaMask) != 0
}

func (r *RegisterHostslc0hostintenaType) SetHostslc0extbit2intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintenaFieldHostslc0extbit2intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintenaFieldHostslc0extbit2intenaMask)
	}
}

const (
	RegisterHostslc0hostintenaFieldHostslc0extbit3intenaShift = 22
	RegisterHostslc0hostintenaFieldHostslc0extbit3intenaMask  = 0x400000
)

func (r *RegisterHostslc0hostintenaType) GetHostslc0extbit3intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintenaFieldHostslc0extbit3intenaMask) != 0
}

func (r *RegisterHostslc0hostintenaType) SetHostslc0extbit3intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintenaFieldHostslc0extbit3intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintenaFieldHostslc0extbit3intenaMask)
	}
}

const (
	RegisterHostslc0hostintenaFieldHostslc0rxnewpacketintenaShift = 23
	RegisterHostslc0hostintenaFieldHostslc0rxnewpacketintenaMask  = 0x800000
)

func (r *RegisterHostslc0hostintenaType) GetHostslc0rxnewpacketintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintenaFieldHostslc0rxnewpacketintenaMask) != 0
}

func (r *RegisterHostslc0hostintenaType) SetHostslc0rxnewpacketintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintenaFieldHostslc0rxnewpacketintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintenaFieldHostslc0rxnewpacketintenaMask)
	}
}

const (
	RegisterHostslc0hostintenaFieldHostslc0hostrdretryintenaShift = 24
	RegisterHostslc0hostintenaFieldHostslc0hostrdretryintenaMask  = 0x1000000
)

func (r *RegisterHostslc0hostintenaType) GetHostslc0hostrdretryintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintenaFieldHostslc0hostrdretryintenaMask) != 0
}

func (r *RegisterHostslc0hostintenaType) SetHostslc0hostrdretryintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintenaFieldHostslc0hostrdretryintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintenaFieldHostslc0hostrdretryintenaMask)
	}
}

const (
	RegisterHostslc0hostintenaFieldHostgpiosdiointenaShift = 25
	RegisterHostslc0hostintenaFieldHostgpiosdiointenaMask  = 0x2000000
)

func (r *RegisterHostslc0hostintenaType) GetHostgpiosdiointena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintenaFieldHostgpiosdiointenaMask) != 0
}

func (r *RegisterHostslc0hostintenaType) SetHostgpiosdiointena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintenaFieldHostgpiosdiointenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintenaFieldHostgpiosdiointenaMask)
	}
}

type RegisterHostslc1hostintenaType uint32

func (r *RegisterHostslc1hostintenaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslc1hostintenaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslc1hostintenaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslc1hostintenaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslc1hostintenaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslc1hostintenaFieldHostslc1tohostbit0intenaShift = 0
	RegisterHostslc1hostintenaFieldHostslc1tohostbit0intenaMask  = 0x1
)

func (r *RegisterHostslc1hostintenaType) GetHostslc1tohostbit0intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintenaFieldHostslc1tohostbit0intenaMask) != 0
}

func (r *RegisterHostslc1hostintenaType) SetHostslc1tohostbit0intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintenaFieldHostslc1tohostbit0intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintenaFieldHostslc1tohostbit0intenaMask)
	}
}

const (
	RegisterHostslc1hostintenaFieldHostslc1tohostbit1intenaShift = 1
	RegisterHostslc1hostintenaFieldHostslc1tohostbit1intenaMask  = 0x2
)

func (r *RegisterHostslc1hostintenaType) GetHostslc1tohostbit1intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintenaFieldHostslc1tohostbit1intenaMask) != 0
}

func (r *RegisterHostslc1hostintenaType) SetHostslc1tohostbit1intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintenaFieldHostslc1tohostbit1intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintenaFieldHostslc1tohostbit1intenaMask)
	}
}

const (
	RegisterHostslc1hostintenaFieldHostslc1tohostbit2intenaShift = 2
	RegisterHostslc1hostintenaFieldHostslc1tohostbit2intenaMask  = 0x4
)

func (r *RegisterHostslc1hostintenaType) GetHostslc1tohostbit2intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintenaFieldHostslc1tohostbit2intenaMask) != 0
}

func (r *RegisterHostslc1hostintenaType) SetHostslc1tohostbit2intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintenaFieldHostslc1tohostbit2intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintenaFieldHostslc1tohostbit2intenaMask)
	}
}

const (
	RegisterHostslc1hostintenaFieldHostslc1tohostbit3intenaShift = 3
	RegisterHostslc1hostintenaFieldHostslc1tohostbit3intenaMask  = 0x8
)

func (r *RegisterHostslc1hostintenaType) GetHostslc1tohostbit3intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintenaFieldHostslc1tohostbit3intenaMask) != 0
}

func (r *RegisterHostslc1hostintenaType) SetHostslc1tohostbit3intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintenaFieldHostslc1tohostbit3intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintenaFieldHostslc1tohostbit3intenaMask)
	}
}

const (
	RegisterHostslc1hostintenaFieldHostslc1tohostbit4intenaShift = 4
	RegisterHostslc1hostintenaFieldHostslc1tohostbit4intenaMask  = 0x10
)

func (r *RegisterHostslc1hostintenaType) GetHostslc1tohostbit4intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintenaFieldHostslc1tohostbit4intenaMask) != 0
}

func (r *RegisterHostslc1hostintenaType) SetHostslc1tohostbit4intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintenaFieldHostslc1tohostbit4intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintenaFieldHostslc1tohostbit4intenaMask)
	}
}

const (
	RegisterHostslc1hostintenaFieldHostslc1tohostbit5intenaShift = 5
	RegisterHostslc1hostintenaFieldHostslc1tohostbit5intenaMask  = 0x20
)

func (r *RegisterHostslc1hostintenaType) GetHostslc1tohostbit5intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintenaFieldHostslc1tohostbit5intenaMask) != 0
}

func (r *RegisterHostslc1hostintenaType) SetHostslc1tohostbit5intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintenaFieldHostslc1tohostbit5intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintenaFieldHostslc1tohostbit5intenaMask)
	}
}

const (
	RegisterHostslc1hostintenaFieldHostslc1tohostbit6intenaShift = 6
	RegisterHostslc1hostintenaFieldHostslc1tohostbit6intenaMask  = 0x40
)

func (r *RegisterHostslc1hostintenaType) GetHostslc1tohostbit6intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintenaFieldHostslc1tohostbit6intenaMask) != 0
}

func (r *RegisterHostslc1hostintenaType) SetHostslc1tohostbit6intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintenaFieldHostslc1tohostbit6intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintenaFieldHostslc1tohostbit6intenaMask)
	}
}

const (
	RegisterHostslc1hostintenaFieldHostslc1tohostbit7intenaShift = 7
	RegisterHostslc1hostintenaFieldHostslc1tohostbit7intenaMask  = 0x80
)

func (r *RegisterHostslc1hostintenaType) GetHostslc1tohostbit7intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintenaFieldHostslc1tohostbit7intenaMask) != 0
}

func (r *RegisterHostslc1hostintenaType) SetHostslc1tohostbit7intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintenaFieldHostslc1tohostbit7intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintenaFieldHostslc1tohostbit7intenaMask)
	}
}

const (
	RegisterHostslc1hostintenaFieldHostslc1token01to0intenaShift = 8
	RegisterHostslc1hostintenaFieldHostslc1token01to0intenaMask  = 0x100
)

func (r *RegisterHostslc1hostintenaType) GetHostslc1token01to0intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintenaFieldHostslc1token01to0intenaMask) != 0
}

func (r *RegisterHostslc1hostintenaType) SetHostslc1token01to0intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintenaFieldHostslc1token01to0intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintenaFieldHostslc1token01to0intenaMask)
	}
}

const (
	RegisterHostslc1hostintenaFieldHostslc1token11to0intenaShift = 9
	RegisterHostslc1hostintenaFieldHostslc1token11to0intenaMask  = 0x200
)

func (r *RegisterHostslc1hostintenaType) GetHostslc1token11to0intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintenaFieldHostslc1token11to0intenaMask) != 0
}

func (r *RegisterHostslc1hostintenaType) SetHostslc1token11to0intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintenaFieldHostslc1token11to0intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintenaFieldHostslc1token11to0intenaMask)
	}
}

const (
	RegisterHostslc1hostintenaFieldHostslc1token00to1intenaShift = 10
	RegisterHostslc1hostintenaFieldHostslc1token00to1intenaMask  = 0x400
)

func (r *RegisterHostslc1hostintenaType) GetHostslc1token00to1intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintenaFieldHostslc1token00to1intenaMask) != 0
}

func (r *RegisterHostslc1hostintenaType) SetHostslc1token00to1intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintenaFieldHostslc1token00to1intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintenaFieldHostslc1token00to1intenaMask)
	}
}

const (
	RegisterHostslc1hostintenaFieldHostslc1token10to1intenaShift = 11
	RegisterHostslc1hostintenaFieldHostslc1token10to1intenaMask  = 0x800
)

func (r *RegisterHostslc1hostintenaType) GetHostslc1token10to1intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintenaFieldHostslc1token10to1intenaMask) != 0
}

func (r *RegisterHostslc1hostintenaType) SetHostslc1token10to1intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintenaFieldHostslc1token10to1intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintenaFieldHostslc1token10to1intenaMask)
	}
}

const (
	RegisterHostslc1hostintenaFieldHostslc1hostrxsofintenaShift = 12
	RegisterHostslc1hostintenaFieldHostslc1hostrxsofintenaMask  = 0x1000
)

func (r *RegisterHostslc1hostintenaType) GetHostslc1hostrxsofintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintenaFieldHostslc1hostrxsofintenaMask) != 0
}

func (r *RegisterHostslc1hostintenaType) SetHostslc1hostrxsofintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintenaFieldHostslc1hostrxsofintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintenaFieldHostslc1hostrxsofintenaMask)
	}
}

const (
	RegisterHostslc1hostintenaFieldHostslc1hostrxeofintenaShift = 13
	RegisterHostslc1hostintenaFieldHostslc1hostrxeofintenaMask  = 0x2000
)

func (r *RegisterHostslc1hostintenaType) GetHostslc1hostrxeofintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintenaFieldHostslc1hostrxeofintenaMask) != 0
}

func (r *RegisterHostslc1hostintenaType) SetHostslc1hostrxeofintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintenaFieldHostslc1hostrxeofintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintenaFieldHostslc1hostrxeofintenaMask)
	}
}

const (
	RegisterHostslc1hostintenaFieldHostslc1hostrxstartintenaShift = 14
	RegisterHostslc1hostintenaFieldHostslc1hostrxstartintenaMask  = 0x4000
)

func (r *RegisterHostslc1hostintenaType) GetHostslc1hostrxstartintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintenaFieldHostslc1hostrxstartintenaMask) != 0
}

func (r *RegisterHostslc1hostintenaType) SetHostslc1hostrxstartintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintenaFieldHostslc1hostrxstartintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintenaFieldHostslc1hostrxstartintenaMask)
	}
}

const (
	RegisterHostslc1hostintenaFieldHostslc1hosttxstartintenaShift = 15
	RegisterHostslc1hostintenaFieldHostslc1hosttxstartintenaMask  = 0x8000
)

func (r *RegisterHostslc1hostintenaType) GetHostslc1hosttxstartintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintenaFieldHostslc1hosttxstartintenaMask) != 0
}

func (r *RegisterHostslc1hostintenaType) SetHostslc1hosttxstartintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintenaFieldHostslc1hosttxstartintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintenaFieldHostslc1hosttxstartintenaMask)
	}
}

const (
	RegisterHostslc1hostintenaFieldHostslc1rxudfintenaShift = 16
	RegisterHostslc1hostintenaFieldHostslc1rxudfintenaMask  = 0x10000
)

func (r *RegisterHostslc1hostintenaType) GetHostslc1rxudfintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintenaFieldHostslc1rxudfintenaMask) != 0
}

func (r *RegisterHostslc1hostintenaType) SetHostslc1rxudfintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintenaFieldHostslc1rxudfintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintenaFieldHostslc1rxudfintenaMask)
	}
}

const (
	RegisterHostslc1hostintenaFieldHostslc1txovfintenaShift = 17
	RegisterHostslc1hostintenaFieldHostslc1txovfintenaMask  = 0x20000
)

func (r *RegisterHostslc1hostintenaType) GetHostslc1txovfintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintenaFieldHostslc1txovfintenaMask) != 0
}

func (r *RegisterHostslc1hostintenaType) SetHostslc1txovfintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintenaFieldHostslc1txovfintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintenaFieldHostslc1txovfintenaMask)
	}
}

const (
	RegisterHostslc1hostintenaFieldHostslc1rxpfvalidintenaShift = 18
	RegisterHostslc1hostintenaFieldHostslc1rxpfvalidintenaMask  = 0x40000
)

func (r *RegisterHostslc1hostintenaType) GetHostslc1rxpfvalidintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintenaFieldHostslc1rxpfvalidintenaMask) != 0
}

func (r *RegisterHostslc1hostintenaType) SetHostslc1rxpfvalidintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintenaFieldHostslc1rxpfvalidintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintenaFieldHostslc1rxpfvalidintenaMask)
	}
}

const (
	RegisterHostslc1hostintenaFieldHostslc1extbit0intenaShift = 19
	RegisterHostslc1hostintenaFieldHostslc1extbit0intenaMask  = 0x80000
)

func (r *RegisterHostslc1hostintenaType) GetHostslc1extbit0intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintenaFieldHostslc1extbit0intenaMask) != 0
}

func (r *RegisterHostslc1hostintenaType) SetHostslc1extbit0intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintenaFieldHostslc1extbit0intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintenaFieldHostslc1extbit0intenaMask)
	}
}

const (
	RegisterHostslc1hostintenaFieldHostslc1extbit1intenaShift = 20
	RegisterHostslc1hostintenaFieldHostslc1extbit1intenaMask  = 0x100000
)

func (r *RegisterHostslc1hostintenaType) GetHostslc1extbit1intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintenaFieldHostslc1extbit1intenaMask) != 0
}

func (r *RegisterHostslc1hostintenaType) SetHostslc1extbit1intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintenaFieldHostslc1extbit1intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintenaFieldHostslc1extbit1intenaMask)
	}
}

const (
	RegisterHostslc1hostintenaFieldHostslc1extbit2intenaShift = 21
	RegisterHostslc1hostintenaFieldHostslc1extbit2intenaMask  = 0x200000
)

func (r *RegisterHostslc1hostintenaType) GetHostslc1extbit2intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintenaFieldHostslc1extbit2intenaMask) != 0
}

func (r *RegisterHostslc1hostintenaType) SetHostslc1extbit2intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintenaFieldHostslc1extbit2intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintenaFieldHostslc1extbit2intenaMask)
	}
}

const (
	RegisterHostslc1hostintenaFieldHostslc1extbit3intenaShift = 22
	RegisterHostslc1hostintenaFieldHostslc1extbit3intenaMask  = 0x400000
)

func (r *RegisterHostslc1hostintenaType) GetHostslc1extbit3intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintenaFieldHostslc1extbit3intenaMask) != 0
}

func (r *RegisterHostslc1hostintenaType) SetHostslc1extbit3intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintenaFieldHostslc1extbit3intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintenaFieldHostslc1extbit3intenaMask)
	}
}

const (
	RegisterHostslc1hostintenaFieldHostslc1wifirxnewpacketintenaShift = 23
	RegisterHostslc1hostintenaFieldHostslc1wifirxnewpacketintenaMask  = 0x800000
)

func (r *RegisterHostslc1hostintenaType) GetHostslc1wifirxnewpacketintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintenaFieldHostslc1wifirxnewpacketintenaMask) != 0
}

func (r *RegisterHostslc1hostintenaType) SetHostslc1wifirxnewpacketintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintenaFieldHostslc1wifirxnewpacketintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintenaFieldHostslc1wifirxnewpacketintenaMask)
	}
}

const (
	RegisterHostslc1hostintenaFieldHostslc1hostrdretryintenaShift = 24
	RegisterHostslc1hostintenaFieldHostslc1hostrdretryintenaMask  = 0x1000000
)

func (r *RegisterHostslc1hostintenaType) GetHostslc1hostrdretryintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintenaFieldHostslc1hostrdretryintenaMask) != 0
}

func (r *RegisterHostslc1hostintenaType) SetHostslc1hostrdretryintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintenaFieldHostslc1hostrdretryintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintenaFieldHostslc1hostrdretryintenaMask)
	}
}

const (
	RegisterHostslc1hostintenaFieldHostslc1btrxnewpacketintenaShift = 25
	RegisterHostslc1hostintenaFieldHostslc1btrxnewpacketintenaMask  = 0x2000000
)

func (r *RegisterHostslc1hostintenaType) GetHostslc1btrxnewpacketintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintenaFieldHostslc1btrxnewpacketintenaMask) != 0
}

func (r *RegisterHostslc1hostintenaType) SetHostslc1btrxnewpacketintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintenaFieldHostslc1btrxnewpacketintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintenaFieldHostslc1btrxnewpacketintenaMask)
	}
}

type RegisterHostslc0hostrxinforType uint32

func (r *RegisterHostslc0hostrxinforType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslc0hostrxinforType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslc0hostrxinforType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslc0hostrxinforType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslc0hostrxinforType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslc0hostrxinforFieldHostslc0hostrxinforShift = 0
	RegisterHostslc0hostrxinforFieldHostslc0hostrxinforMask  = 0xfffff
)

func (r *RegisterHostslc0hostrxinforType) GetHostslc0hostrxinfor() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostrxinforFieldHostslc0hostrxinforMask) >> RegisterHostslc0hostrxinforFieldHostslc0hostrxinforShift)
}

func (r *RegisterHostslc0hostrxinforType) SetHostslc0hostrxinfor(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostrxinforFieldHostslc0hostrxinforMask)|(uint32(value)<<RegisterHostslc0hostrxinforFieldHostslc0hostrxinforShift))
}

type RegisterHostslc1hostrxinforType uint32

func (r *RegisterHostslc1hostrxinforType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslc1hostrxinforType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslc1hostrxinforType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslc1hostrxinforType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslc1hostrxinforType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslc1hostrxinforFieldHostslc1hostrxinforShift = 0
	RegisterHostslc1hostrxinforFieldHostslc1hostrxinforMask  = 0xfffff
)

func (r *RegisterHostslc1hostrxinforType) GetHostslc1hostrxinfor() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostrxinforFieldHostslc1hostrxinforMask) >> RegisterHostslc1hostrxinforFieldHostslc1hostrxinforShift)
}

func (r *RegisterHostslc1hostrxinforType) SetHostslc1hostrxinfor(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostrxinforFieldHostslc1hostrxinforMask)|(uint32(value)<<RegisterHostslc1hostrxinforFieldHostslc1hostrxinforShift))
}

type RegisterHostslc0hostlenwdType uint32

func (r *RegisterHostslc0hostlenwdType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslc0hostlenwdType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslc0hostlenwdType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslc0hostlenwdType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslc0hostlenwdType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslc0hostlenwdFieldHostslc0hostlenwdShift = 0
	RegisterHostslc0hostlenwdFieldHostslc0hostlenwdMask  = 0xffffffff
)

func (r *RegisterHostslc0hostlenwdType) GetHostslc0hostlenwd() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostlenwdFieldHostslc0hostlenwdMask) >> RegisterHostslc0hostlenwdFieldHostslc0hostlenwdShift)
}

func (r *RegisterHostslc0hostlenwdType) SetHostslc0hostlenwd(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostlenwdFieldHostslc0hostlenwdMask)|(uint32(value)<<RegisterHostslc0hostlenwdFieldHostslc0hostlenwdShift))
}

type RegisterHostslcapbwinwdataType uint32

func (r *RegisterHostslcapbwinwdataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslcapbwinwdataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslcapbwinwdataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslcapbwinwdataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslcapbwinwdataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslcapbwinwdataFieldHostslcapbwinwdataShift = 0
	RegisterHostslcapbwinwdataFieldHostslcapbwinwdataMask  = 0xffffffff
)

func (r *RegisterHostslcapbwinwdataType) GetHostslcapbwinwdata() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHostslcapbwinwdataFieldHostslcapbwinwdataMask) >> RegisterHostslcapbwinwdataFieldHostslcapbwinwdataShift)
}

func (r *RegisterHostslcapbwinwdataType) SetHostslcapbwinwdata(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslcapbwinwdataFieldHostslcapbwinwdataMask)|(uint32(value)<<RegisterHostslcapbwinwdataFieldHostslcapbwinwdataShift))
}

type RegisterHostslcapbwinconfType uint32

func (r *RegisterHostslcapbwinconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslcapbwinconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslcapbwinconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslcapbwinconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslcapbwinconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslcapbwinconfFieldHostslcapbwinaddrShift = 0
	RegisterHostslcapbwinconfFieldHostslcapbwinaddrMask  = 0xfffffff
)

func (r *RegisterHostslcapbwinconfType) GetHostslcapbwinaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHostslcapbwinconfFieldHostslcapbwinaddrMask) >> RegisterHostslcapbwinconfFieldHostslcapbwinaddrShift)
}

func (r *RegisterHostslcapbwinconfType) SetHostslcapbwinaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslcapbwinconfFieldHostslcapbwinaddrMask)|(uint32(value)<<RegisterHostslcapbwinconfFieldHostslcapbwinaddrShift))
}

const (
	RegisterHostslcapbwinconfFieldHostslcapbwinwrShift = 28
	RegisterHostslcapbwinconfFieldHostslcapbwinwrMask  = 0x10000000
)

func (r *RegisterHostslcapbwinconfType) GetHostslcapbwinwr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslcapbwinconfFieldHostslcapbwinwrMask) != 0
}

func (r *RegisterHostslcapbwinconfType) SetHostslcapbwinwr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslcapbwinconfFieldHostslcapbwinwrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslcapbwinconfFieldHostslcapbwinwrMask)
	}
}

const (
	RegisterHostslcapbwinconfFieldHostslcapbwinstartShift = 29
	RegisterHostslcapbwinconfFieldHostslcapbwinstartMask  = 0x20000000
)

func (r *RegisterHostslcapbwinconfType) GetHostslcapbwinstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslcapbwinconfFieldHostslcapbwinstartMask) != 0
}

func (r *RegisterHostslcapbwinconfType) SetHostslcapbwinstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslcapbwinconfFieldHostslcapbwinstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslcapbwinconfFieldHostslcapbwinstartMask)
	}
}

type RegisterHostslcapbwinrdataType uint32

func (r *RegisterHostslcapbwinrdataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslcapbwinrdataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslcapbwinrdataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslcapbwinrdataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslcapbwinrdataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslcapbwinrdataFieldHostslcapbwinrdataShift = 0
	RegisterHostslcapbwinrdataFieldHostslcapbwinrdataMask  = 0xffffffff
)

func (r *RegisterHostslcapbwinrdataType) GetHostslcapbwinrdata() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHostslcapbwinrdataFieldHostslcapbwinrdataMask) >> RegisterHostslcapbwinrdataFieldHostslcapbwinrdataShift)
}

type RegisterHostslchostrdclr0Type uint32

func (r *RegisterHostslchostrdclr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslchostrdclr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslchostrdclr0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslchostrdclr0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslchostrdclr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslchostrdclr0FieldHostslchostslc0bit7clraddrShift = 0
	RegisterHostslchostrdclr0FieldHostslchostslc0bit7clraddrMask  = 0x1ff
)

func (r *RegisterHostslchostrdclr0Type) GetHostslchostslc0bit7clraddr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostrdclr0FieldHostslchostslc0bit7clraddrMask) >> RegisterHostslchostrdclr0FieldHostslchostslc0bit7clraddrShift)
}

func (r *RegisterHostslchostrdclr0Type) SetHostslchostslc0bit7clraddr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostrdclr0FieldHostslchostslc0bit7clraddrMask)|(uint32(value)<<RegisterHostslchostrdclr0FieldHostslchostslc0bit7clraddrShift))
}

const (
	RegisterHostslchostrdclr0FieldHostslchostslc0bit6clraddrShift = 9
	RegisterHostslchostrdclr0FieldHostslchostslc0bit6clraddrMask  = 0x3fe00
)

func (r *RegisterHostslchostrdclr0Type) GetHostslchostslc0bit6clraddr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostrdclr0FieldHostslchostslc0bit6clraddrMask) >> RegisterHostslchostrdclr0FieldHostslchostslc0bit6clraddrShift)
}

func (r *RegisterHostslchostrdclr0Type) SetHostslchostslc0bit6clraddr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostrdclr0FieldHostslchostslc0bit6clraddrMask)|(uint32(value)<<RegisterHostslchostrdclr0FieldHostslchostslc0bit6clraddrShift))
}

type RegisterHostslchostrdclr1Type uint32

func (r *RegisterHostslchostrdclr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslchostrdclr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslchostrdclr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslchostrdclr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslchostrdclr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslchostrdclr1FieldHostslchostslc1bit7clraddrShift = 0
	RegisterHostslchostrdclr1FieldHostslchostslc1bit7clraddrMask  = 0x1ff
)

func (r *RegisterHostslchostrdclr1Type) GetHostslchostslc1bit7clraddr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostrdclr1FieldHostslchostslc1bit7clraddrMask) >> RegisterHostslchostrdclr1FieldHostslchostslc1bit7clraddrShift)
}

func (r *RegisterHostslchostrdclr1Type) SetHostslchostslc1bit7clraddr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostrdclr1FieldHostslchostslc1bit7clraddrMask)|(uint32(value)<<RegisterHostslchostrdclr1FieldHostslchostslc1bit7clraddrShift))
}

const (
	RegisterHostslchostrdclr1FieldHostslchostslc1bit6clraddrShift = 9
	RegisterHostslchostrdclr1FieldHostslchostslc1bit6clraddrMask  = 0x3fe00
)

func (r *RegisterHostslchostrdclr1Type) GetHostslchostslc1bit6clraddr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostrdclr1FieldHostslchostslc1bit6clraddrMask) >> RegisterHostslchostrdclr1FieldHostslchostslc1bit6clraddrShift)
}

func (r *RegisterHostslchostrdclr1Type) SetHostslchostslc1bit6clraddr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostrdclr1FieldHostslchostslc1bit6clraddrMask)|(uint32(value)<<RegisterHostslchostrdclr1FieldHostslchostslc1bit6clraddrShift))
}

type RegisterHostslc0hostintena1Type uint32

func (r *RegisterHostslc0hostintena1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslc0hostintena1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslc0hostintena1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslc0hostintena1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslc0hostintena1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslc0hostintena1FieldHostslc0tohostbit0intena1Shift = 0
	RegisterHostslc0hostintena1FieldHostslc0tohostbit0intena1Mask  = 0x1
)

func (r *RegisterHostslc0hostintena1Type) GetHostslc0tohostbit0intena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintena1FieldHostslc0tohostbit0intena1Mask) != 0
}

func (r *RegisterHostslc0hostintena1Type) SetHostslc0tohostbit0intena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintena1FieldHostslc0tohostbit0intena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintena1FieldHostslc0tohostbit0intena1Mask)
	}
}

const (
	RegisterHostslc0hostintena1FieldHostslc0tohostbit1intena1Shift = 1
	RegisterHostslc0hostintena1FieldHostslc0tohostbit1intena1Mask  = 0x2
)

func (r *RegisterHostslc0hostintena1Type) GetHostslc0tohostbit1intena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintena1FieldHostslc0tohostbit1intena1Mask) != 0
}

func (r *RegisterHostslc0hostintena1Type) SetHostslc0tohostbit1intena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintena1FieldHostslc0tohostbit1intena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintena1FieldHostslc0tohostbit1intena1Mask)
	}
}

const (
	RegisterHostslc0hostintena1FieldHostslc0tohostbit2intena1Shift = 2
	RegisterHostslc0hostintena1FieldHostslc0tohostbit2intena1Mask  = 0x4
)

func (r *RegisterHostslc0hostintena1Type) GetHostslc0tohostbit2intena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintena1FieldHostslc0tohostbit2intena1Mask) != 0
}

func (r *RegisterHostslc0hostintena1Type) SetHostslc0tohostbit2intena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintena1FieldHostslc0tohostbit2intena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintena1FieldHostslc0tohostbit2intena1Mask)
	}
}

const (
	RegisterHostslc0hostintena1FieldHostslc0tohostbit3intena1Shift = 3
	RegisterHostslc0hostintena1FieldHostslc0tohostbit3intena1Mask  = 0x8
)

func (r *RegisterHostslc0hostintena1Type) GetHostslc0tohostbit3intena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintena1FieldHostslc0tohostbit3intena1Mask) != 0
}

func (r *RegisterHostslc0hostintena1Type) SetHostslc0tohostbit3intena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintena1FieldHostslc0tohostbit3intena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintena1FieldHostslc0tohostbit3intena1Mask)
	}
}

const (
	RegisterHostslc0hostintena1FieldHostslc0tohostbit4intena1Shift = 4
	RegisterHostslc0hostintena1FieldHostslc0tohostbit4intena1Mask  = 0x10
)

func (r *RegisterHostslc0hostintena1Type) GetHostslc0tohostbit4intena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintena1FieldHostslc0tohostbit4intena1Mask) != 0
}

func (r *RegisterHostslc0hostintena1Type) SetHostslc0tohostbit4intena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintena1FieldHostslc0tohostbit4intena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintena1FieldHostslc0tohostbit4intena1Mask)
	}
}

const (
	RegisterHostslc0hostintena1FieldHostslc0tohostbit5intena1Shift = 5
	RegisterHostslc0hostintena1FieldHostslc0tohostbit5intena1Mask  = 0x20
)

func (r *RegisterHostslc0hostintena1Type) GetHostslc0tohostbit5intena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintena1FieldHostslc0tohostbit5intena1Mask) != 0
}

func (r *RegisterHostslc0hostintena1Type) SetHostslc0tohostbit5intena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintena1FieldHostslc0tohostbit5intena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintena1FieldHostslc0tohostbit5intena1Mask)
	}
}

const (
	RegisterHostslc0hostintena1FieldHostslc0tohostbit6intena1Shift = 6
	RegisterHostslc0hostintena1FieldHostslc0tohostbit6intena1Mask  = 0x40
)

func (r *RegisterHostslc0hostintena1Type) GetHostslc0tohostbit6intena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintena1FieldHostslc0tohostbit6intena1Mask) != 0
}

func (r *RegisterHostslc0hostintena1Type) SetHostslc0tohostbit6intena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintena1FieldHostslc0tohostbit6intena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintena1FieldHostslc0tohostbit6intena1Mask)
	}
}

const (
	RegisterHostslc0hostintena1FieldHostslc0tohostbit7intena1Shift = 7
	RegisterHostslc0hostintena1FieldHostslc0tohostbit7intena1Mask  = 0x80
)

func (r *RegisterHostslc0hostintena1Type) GetHostslc0tohostbit7intena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintena1FieldHostslc0tohostbit7intena1Mask) != 0
}

func (r *RegisterHostslc0hostintena1Type) SetHostslc0tohostbit7intena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintena1FieldHostslc0tohostbit7intena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintena1FieldHostslc0tohostbit7intena1Mask)
	}
}

const (
	RegisterHostslc0hostintena1FieldHostslc0token01to0intena1Shift = 8
	RegisterHostslc0hostintena1FieldHostslc0token01to0intena1Mask  = 0x100
)

func (r *RegisterHostslc0hostintena1Type) GetHostslc0token01to0intena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintena1FieldHostslc0token01to0intena1Mask) != 0
}

func (r *RegisterHostslc0hostintena1Type) SetHostslc0token01to0intena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintena1FieldHostslc0token01to0intena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintena1FieldHostslc0token01to0intena1Mask)
	}
}

const (
	RegisterHostslc0hostintena1FieldHostslc0token11to0intena1Shift = 9
	RegisterHostslc0hostintena1FieldHostslc0token11to0intena1Mask  = 0x200
)

func (r *RegisterHostslc0hostintena1Type) GetHostslc0token11to0intena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintena1FieldHostslc0token11to0intena1Mask) != 0
}

func (r *RegisterHostslc0hostintena1Type) SetHostslc0token11to0intena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintena1FieldHostslc0token11to0intena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintena1FieldHostslc0token11to0intena1Mask)
	}
}

const (
	RegisterHostslc0hostintena1FieldHostslc0token00to1intena1Shift = 10
	RegisterHostslc0hostintena1FieldHostslc0token00to1intena1Mask  = 0x400
)

func (r *RegisterHostslc0hostintena1Type) GetHostslc0token00to1intena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintena1FieldHostslc0token00to1intena1Mask) != 0
}

func (r *RegisterHostslc0hostintena1Type) SetHostslc0token00to1intena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintena1FieldHostslc0token00to1intena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintena1FieldHostslc0token00to1intena1Mask)
	}
}

const (
	RegisterHostslc0hostintena1FieldHostslc0token10to1intena1Shift = 11
	RegisterHostslc0hostintena1FieldHostslc0token10to1intena1Mask  = 0x800
)

func (r *RegisterHostslc0hostintena1Type) GetHostslc0token10to1intena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintena1FieldHostslc0token10to1intena1Mask) != 0
}

func (r *RegisterHostslc0hostintena1Type) SetHostslc0token10to1intena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintena1FieldHostslc0token10to1intena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintena1FieldHostslc0token10to1intena1Mask)
	}
}

const (
	RegisterHostslc0hostintena1FieldHostslc0hostrxsofintena1Shift = 12
	RegisterHostslc0hostintena1FieldHostslc0hostrxsofintena1Mask  = 0x1000
)

func (r *RegisterHostslc0hostintena1Type) GetHostslc0hostrxsofintena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintena1FieldHostslc0hostrxsofintena1Mask) != 0
}

func (r *RegisterHostslc0hostintena1Type) SetHostslc0hostrxsofintena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintena1FieldHostslc0hostrxsofintena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintena1FieldHostslc0hostrxsofintena1Mask)
	}
}

const (
	RegisterHostslc0hostintena1FieldHostslc0hostrxeofintena1Shift = 13
	RegisterHostslc0hostintena1FieldHostslc0hostrxeofintena1Mask  = 0x2000
)

func (r *RegisterHostslc0hostintena1Type) GetHostslc0hostrxeofintena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintena1FieldHostslc0hostrxeofintena1Mask) != 0
}

func (r *RegisterHostslc0hostintena1Type) SetHostslc0hostrxeofintena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintena1FieldHostslc0hostrxeofintena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintena1FieldHostslc0hostrxeofintena1Mask)
	}
}

const (
	RegisterHostslc0hostintena1FieldHostslc0hostrxstartintena1Shift = 14
	RegisterHostslc0hostintena1FieldHostslc0hostrxstartintena1Mask  = 0x4000
)

func (r *RegisterHostslc0hostintena1Type) GetHostslc0hostrxstartintena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintena1FieldHostslc0hostrxstartintena1Mask) != 0
}

func (r *RegisterHostslc0hostintena1Type) SetHostslc0hostrxstartintena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintena1FieldHostslc0hostrxstartintena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintena1FieldHostslc0hostrxstartintena1Mask)
	}
}

const (
	RegisterHostslc0hostintena1FieldHostslc0hosttxstartintena1Shift = 15
	RegisterHostslc0hostintena1FieldHostslc0hosttxstartintena1Mask  = 0x8000
)

func (r *RegisterHostslc0hostintena1Type) GetHostslc0hosttxstartintena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintena1FieldHostslc0hosttxstartintena1Mask) != 0
}

func (r *RegisterHostslc0hostintena1Type) SetHostslc0hosttxstartintena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintena1FieldHostslc0hosttxstartintena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintena1FieldHostslc0hosttxstartintena1Mask)
	}
}

const (
	RegisterHostslc0hostintena1FieldHostslc0rxudfintena1Shift = 16
	RegisterHostslc0hostintena1FieldHostslc0rxudfintena1Mask  = 0x10000
)

func (r *RegisterHostslc0hostintena1Type) GetHostslc0rxudfintena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintena1FieldHostslc0rxudfintena1Mask) != 0
}

func (r *RegisterHostslc0hostintena1Type) SetHostslc0rxudfintena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintena1FieldHostslc0rxudfintena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintena1FieldHostslc0rxudfintena1Mask)
	}
}

const (
	RegisterHostslc0hostintena1FieldHostslc0txovfintena1Shift = 17
	RegisterHostslc0hostintena1FieldHostslc0txovfintena1Mask  = 0x20000
)

func (r *RegisterHostslc0hostintena1Type) GetHostslc0txovfintena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintena1FieldHostslc0txovfintena1Mask) != 0
}

func (r *RegisterHostslc0hostintena1Type) SetHostslc0txovfintena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintena1FieldHostslc0txovfintena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintena1FieldHostslc0txovfintena1Mask)
	}
}

const (
	RegisterHostslc0hostintena1FieldHostslc0rxpfvalidintena1Shift = 18
	RegisterHostslc0hostintena1FieldHostslc0rxpfvalidintena1Mask  = 0x40000
)

func (r *RegisterHostslc0hostintena1Type) GetHostslc0rxpfvalidintena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintena1FieldHostslc0rxpfvalidintena1Mask) != 0
}

func (r *RegisterHostslc0hostintena1Type) SetHostslc0rxpfvalidintena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintena1FieldHostslc0rxpfvalidintena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintena1FieldHostslc0rxpfvalidintena1Mask)
	}
}

const (
	RegisterHostslc0hostintena1FieldHostslc0extbit0intena1Shift = 19
	RegisterHostslc0hostintena1FieldHostslc0extbit0intena1Mask  = 0x80000
)

func (r *RegisterHostslc0hostintena1Type) GetHostslc0extbit0intena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintena1FieldHostslc0extbit0intena1Mask) != 0
}

func (r *RegisterHostslc0hostintena1Type) SetHostslc0extbit0intena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintena1FieldHostslc0extbit0intena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintena1FieldHostslc0extbit0intena1Mask)
	}
}

const (
	RegisterHostslc0hostintena1FieldHostslc0extbit1intena1Shift = 20
	RegisterHostslc0hostintena1FieldHostslc0extbit1intena1Mask  = 0x100000
)

func (r *RegisterHostslc0hostintena1Type) GetHostslc0extbit1intena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintena1FieldHostslc0extbit1intena1Mask) != 0
}

func (r *RegisterHostslc0hostintena1Type) SetHostslc0extbit1intena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintena1FieldHostslc0extbit1intena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintena1FieldHostslc0extbit1intena1Mask)
	}
}

const (
	RegisterHostslc0hostintena1FieldHostslc0extbit2intena1Shift = 21
	RegisterHostslc0hostintena1FieldHostslc0extbit2intena1Mask  = 0x200000
)

func (r *RegisterHostslc0hostintena1Type) GetHostslc0extbit2intena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintena1FieldHostslc0extbit2intena1Mask) != 0
}

func (r *RegisterHostslc0hostintena1Type) SetHostslc0extbit2intena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintena1FieldHostslc0extbit2intena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintena1FieldHostslc0extbit2intena1Mask)
	}
}

const (
	RegisterHostslc0hostintena1FieldHostslc0extbit3intena1Shift = 22
	RegisterHostslc0hostintena1FieldHostslc0extbit3intena1Mask  = 0x400000
)

func (r *RegisterHostslc0hostintena1Type) GetHostslc0extbit3intena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintena1FieldHostslc0extbit3intena1Mask) != 0
}

func (r *RegisterHostslc0hostintena1Type) SetHostslc0extbit3intena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintena1FieldHostslc0extbit3intena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintena1FieldHostslc0extbit3intena1Mask)
	}
}

const (
	RegisterHostslc0hostintena1FieldHostslc0rxnewpacketintena1Shift = 23
	RegisterHostslc0hostintena1FieldHostslc0rxnewpacketintena1Mask  = 0x800000
)

func (r *RegisterHostslc0hostintena1Type) GetHostslc0rxnewpacketintena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintena1FieldHostslc0rxnewpacketintena1Mask) != 0
}

func (r *RegisterHostslc0hostintena1Type) SetHostslc0rxnewpacketintena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintena1FieldHostslc0rxnewpacketintena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintena1FieldHostslc0rxnewpacketintena1Mask)
	}
}

const (
	RegisterHostslc0hostintena1FieldHostslc0hostrdretryintena1Shift = 24
	RegisterHostslc0hostintena1FieldHostslc0hostrdretryintena1Mask  = 0x1000000
)

func (r *RegisterHostslc0hostintena1Type) GetHostslc0hostrdretryintena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintena1FieldHostslc0hostrdretryintena1Mask) != 0
}

func (r *RegisterHostslc0hostintena1Type) SetHostslc0hostrdretryintena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintena1FieldHostslc0hostrdretryintena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintena1FieldHostslc0hostrdretryintena1Mask)
	}
}

const (
	RegisterHostslc0hostintena1FieldHostgpiosdiointena1Shift = 25
	RegisterHostslc0hostintena1FieldHostgpiosdiointena1Mask  = 0x2000000
)

func (r *RegisterHostslc0hostintena1Type) GetHostgpiosdiointena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc0hostintena1FieldHostgpiosdiointena1Mask) != 0
}

func (r *RegisterHostslc0hostintena1Type) SetHostgpiosdiointena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc0hostintena1FieldHostgpiosdiointena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc0hostintena1FieldHostgpiosdiointena1Mask)
	}
}

type RegisterHostslc1hostintena1Type uint32

func (r *RegisterHostslc1hostintena1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslc1hostintena1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslc1hostintena1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslc1hostintena1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslc1hostintena1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslc1hostintena1FieldHostslc1tohostbit0intena1Shift = 0
	RegisterHostslc1hostintena1FieldHostslc1tohostbit0intena1Mask  = 0x1
)

func (r *RegisterHostslc1hostintena1Type) GetHostslc1tohostbit0intena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintena1FieldHostslc1tohostbit0intena1Mask) != 0
}

func (r *RegisterHostslc1hostintena1Type) SetHostslc1tohostbit0intena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintena1FieldHostslc1tohostbit0intena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintena1FieldHostslc1tohostbit0intena1Mask)
	}
}

const (
	RegisterHostslc1hostintena1FieldHostslc1tohostbit1intena1Shift = 1
	RegisterHostslc1hostintena1FieldHostslc1tohostbit1intena1Mask  = 0x2
)

func (r *RegisterHostslc1hostintena1Type) GetHostslc1tohostbit1intena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintena1FieldHostslc1tohostbit1intena1Mask) != 0
}

func (r *RegisterHostslc1hostintena1Type) SetHostslc1tohostbit1intena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintena1FieldHostslc1tohostbit1intena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintena1FieldHostslc1tohostbit1intena1Mask)
	}
}

const (
	RegisterHostslc1hostintena1FieldHostslc1tohostbit2intena1Shift = 2
	RegisterHostslc1hostintena1FieldHostslc1tohostbit2intena1Mask  = 0x4
)

func (r *RegisterHostslc1hostintena1Type) GetHostslc1tohostbit2intena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintena1FieldHostslc1tohostbit2intena1Mask) != 0
}

func (r *RegisterHostslc1hostintena1Type) SetHostslc1tohostbit2intena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintena1FieldHostslc1tohostbit2intena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintena1FieldHostslc1tohostbit2intena1Mask)
	}
}

const (
	RegisterHostslc1hostintena1FieldHostslc1tohostbit3intena1Shift = 3
	RegisterHostslc1hostintena1FieldHostslc1tohostbit3intena1Mask  = 0x8
)

func (r *RegisterHostslc1hostintena1Type) GetHostslc1tohostbit3intena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintena1FieldHostslc1tohostbit3intena1Mask) != 0
}

func (r *RegisterHostslc1hostintena1Type) SetHostslc1tohostbit3intena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintena1FieldHostslc1tohostbit3intena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintena1FieldHostslc1tohostbit3intena1Mask)
	}
}

const (
	RegisterHostslc1hostintena1FieldHostslc1tohostbit4intena1Shift = 4
	RegisterHostslc1hostintena1FieldHostslc1tohostbit4intena1Mask  = 0x10
)

func (r *RegisterHostslc1hostintena1Type) GetHostslc1tohostbit4intena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintena1FieldHostslc1tohostbit4intena1Mask) != 0
}

func (r *RegisterHostslc1hostintena1Type) SetHostslc1tohostbit4intena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintena1FieldHostslc1tohostbit4intena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintena1FieldHostslc1tohostbit4intena1Mask)
	}
}

const (
	RegisterHostslc1hostintena1FieldHostslc1tohostbit5intena1Shift = 5
	RegisterHostslc1hostintena1FieldHostslc1tohostbit5intena1Mask  = 0x20
)

func (r *RegisterHostslc1hostintena1Type) GetHostslc1tohostbit5intena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintena1FieldHostslc1tohostbit5intena1Mask) != 0
}

func (r *RegisterHostslc1hostintena1Type) SetHostslc1tohostbit5intena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintena1FieldHostslc1tohostbit5intena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintena1FieldHostslc1tohostbit5intena1Mask)
	}
}

const (
	RegisterHostslc1hostintena1FieldHostslc1tohostbit6intena1Shift = 6
	RegisterHostslc1hostintena1FieldHostslc1tohostbit6intena1Mask  = 0x40
)

func (r *RegisterHostslc1hostintena1Type) GetHostslc1tohostbit6intena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintena1FieldHostslc1tohostbit6intena1Mask) != 0
}

func (r *RegisterHostslc1hostintena1Type) SetHostslc1tohostbit6intena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintena1FieldHostslc1tohostbit6intena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintena1FieldHostslc1tohostbit6intena1Mask)
	}
}

const (
	RegisterHostslc1hostintena1FieldHostslc1tohostbit7intena1Shift = 7
	RegisterHostslc1hostintena1FieldHostslc1tohostbit7intena1Mask  = 0x80
)

func (r *RegisterHostslc1hostintena1Type) GetHostslc1tohostbit7intena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintena1FieldHostslc1tohostbit7intena1Mask) != 0
}

func (r *RegisterHostslc1hostintena1Type) SetHostslc1tohostbit7intena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintena1FieldHostslc1tohostbit7intena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintena1FieldHostslc1tohostbit7intena1Mask)
	}
}

const (
	RegisterHostslc1hostintena1FieldHostslc1token01to0intena1Shift = 8
	RegisterHostslc1hostintena1FieldHostslc1token01to0intena1Mask  = 0x100
)

func (r *RegisterHostslc1hostintena1Type) GetHostslc1token01to0intena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintena1FieldHostslc1token01to0intena1Mask) != 0
}

func (r *RegisterHostslc1hostintena1Type) SetHostslc1token01to0intena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintena1FieldHostslc1token01to0intena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintena1FieldHostslc1token01to0intena1Mask)
	}
}

const (
	RegisterHostslc1hostintena1FieldHostslc1token11to0intena1Shift = 9
	RegisterHostslc1hostintena1FieldHostslc1token11to0intena1Mask  = 0x200
)

func (r *RegisterHostslc1hostintena1Type) GetHostslc1token11to0intena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintena1FieldHostslc1token11to0intena1Mask) != 0
}

func (r *RegisterHostslc1hostintena1Type) SetHostslc1token11to0intena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintena1FieldHostslc1token11to0intena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintena1FieldHostslc1token11to0intena1Mask)
	}
}

const (
	RegisterHostslc1hostintena1FieldHostslc1token00to1intena1Shift = 10
	RegisterHostslc1hostintena1FieldHostslc1token00to1intena1Mask  = 0x400
)

func (r *RegisterHostslc1hostintena1Type) GetHostslc1token00to1intena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintena1FieldHostslc1token00to1intena1Mask) != 0
}

func (r *RegisterHostslc1hostintena1Type) SetHostslc1token00to1intena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintena1FieldHostslc1token00to1intena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintena1FieldHostslc1token00to1intena1Mask)
	}
}

const (
	RegisterHostslc1hostintena1FieldHostslc1token10to1intena1Shift = 11
	RegisterHostslc1hostintena1FieldHostslc1token10to1intena1Mask  = 0x800
)

func (r *RegisterHostslc1hostintena1Type) GetHostslc1token10to1intena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintena1FieldHostslc1token10to1intena1Mask) != 0
}

func (r *RegisterHostslc1hostintena1Type) SetHostslc1token10to1intena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintena1FieldHostslc1token10to1intena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintena1FieldHostslc1token10to1intena1Mask)
	}
}

const (
	RegisterHostslc1hostintena1FieldHostslc1hostrxsofintena1Shift = 12
	RegisterHostslc1hostintena1FieldHostslc1hostrxsofintena1Mask  = 0x1000
)

func (r *RegisterHostslc1hostintena1Type) GetHostslc1hostrxsofintena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintena1FieldHostslc1hostrxsofintena1Mask) != 0
}

func (r *RegisterHostslc1hostintena1Type) SetHostslc1hostrxsofintena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintena1FieldHostslc1hostrxsofintena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintena1FieldHostslc1hostrxsofintena1Mask)
	}
}

const (
	RegisterHostslc1hostintena1FieldHostslc1hostrxeofintena1Shift = 13
	RegisterHostslc1hostintena1FieldHostslc1hostrxeofintena1Mask  = 0x2000
)

func (r *RegisterHostslc1hostintena1Type) GetHostslc1hostrxeofintena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintena1FieldHostslc1hostrxeofintena1Mask) != 0
}

func (r *RegisterHostslc1hostintena1Type) SetHostslc1hostrxeofintena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintena1FieldHostslc1hostrxeofintena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintena1FieldHostslc1hostrxeofintena1Mask)
	}
}

const (
	RegisterHostslc1hostintena1FieldHostslc1hostrxstartintena1Shift = 14
	RegisterHostslc1hostintena1FieldHostslc1hostrxstartintena1Mask  = 0x4000
)

func (r *RegisterHostslc1hostintena1Type) GetHostslc1hostrxstartintena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintena1FieldHostslc1hostrxstartintena1Mask) != 0
}

func (r *RegisterHostslc1hostintena1Type) SetHostslc1hostrxstartintena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintena1FieldHostslc1hostrxstartintena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintena1FieldHostslc1hostrxstartintena1Mask)
	}
}

const (
	RegisterHostslc1hostintena1FieldHostslc1hosttxstartintena1Shift = 15
	RegisterHostslc1hostintena1FieldHostslc1hosttxstartintena1Mask  = 0x8000
)

func (r *RegisterHostslc1hostintena1Type) GetHostslc1hosttxstartintena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintena1FieldHostslc1hosttxstartintena1Mask) != 0
}

func (r *RegisterHostslc1hostintena1Type) SetHostslc1hosttxstartintena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintena1FieldHostslc1hosttxstartintena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintena1FieldHostslc1hosttxstartintena1Mask)
	}
}

const (
	RegisterHostslc1hostintena1FieldHostslc1rxudfintena1Shift = 16
	RegisterHostslc1hostintena1FieldHostslc1rxudfintena1Mask  = 0x10000
)

func (r *RegisterHostslc1hostintena1Type) GetHostslc1rxudfintena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintena1FieldHostslc1rxudfintena1Mask) != 0
}

func (r *RegisterHostslc1hostintena1Type) SetHostslc1rxudfintena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintena1FieldHostslc1rxudfintena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintena1FieldHostslc1rxudfintena1Mask)
	}
}

const (
	RegisterHostslc1hostintena1FieldHostslc1txovfintena1Shift = 17
	RegisterHostslc1hostintena1FieldHostslc1txovfintena1Mask  = 0x20000
)

func (r *RegisterHostslc1hostintena1Type) GetHostslc1txovfintena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintena1FieldHostslc1txovfintena1Mask) != 0
}

func (r *RegisterHostslc1hostintena1Type) SetHostslc1txovfintena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintena1FieldHostslc1txovfintena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintena1FieldHostslc1txovfintena1Mask)
	}
}

const (
	RegisterHostslc1hostintena1FieldHostslc1rxpfvalidintena1Shift = 18
	RegisterHostslc1hostintena1FieldHostslc1rxpfvalidintena1Mask  = 0x40000
)

func (r *RegisterHostslc1hostintena1Type) GetHostslc1rxpfvalidintena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintena1FieldHostslc1rxpfvalidintena1Mask) != 0
}

func (r *RegisterHostslc1hostintena1Type) SetHostslc1rxpfvalidintena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintena1FieldHostslc1rxpfvalidintena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintena1FieldHostslc1rxpfvalidintena1Mask)
	}
}

const (
	RegisterHostslc1hostintena1FieldHostslc1extbit0intena1Shift = 19
	RegisterHostslc1hostintena1FieldHostslc1extbit0intena1Mask  = 0x80000
)

func (r *RegisterHostslc1hostintena1Type) GetHostslc1extbit0intena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintena1FieldHostslc1extbit0intena1Mask) != 0
}

func (r *RegisterHostslc1hostintena1Type) SetHostslc1extbit0intena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintena1FieldHostslc1extbit0intena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintena1FieldHostslc1extbit0intena1Mask)
	}
}

const (
	RegisterHostslc1hostintena1FieldHostslc1extbit1intena1Shift = 20
	RegisterHostslc1hostintena1FieldHostslc1extbit1intena1Mask  = 0x100000
)

func (r *RegisterHostslc1hostintena1Type) GetHostslc1extbit1intena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintena1FieldHostslc1extbit1intena1Mask) != 0
}

func (r *RegisterHostslc1hostintena1Type) SetHostslc1extbit1intena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintena1FieldHostslc1extbit1intena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintena1FieldHostslc1extbit1intena1Mask)
	}
}

const (
	RegisterHostslc1hostintena1FieldHostslc1extbit2intena1Shift = 21
	RegisterHostslc1hostintena1FieldHostslc1extbit2intena1Mask  = 0x200000
)

func (r *RegisterHostslc1hostintena1Type) GetHostslc1extbit2intena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintena1FieldHostslc1extbit2intena1Mask) != 0
}

func (r *RegisterHostslc1hostintena1Type) SetHostslc1extbit2intena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintena1FieldHostslc1extbit2intena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintena1FieldHostslc1extbit2intena1Mask)
	}
}

const (
	RegisterHostslc1hostintena1FieldHostslc1extbit3intena1Shift = 22
	RegisterHostslc1hostintena1FieldHostslc1extbit3intena1Mask  = 0x400000
)

func (r *RegisterHostslc1hostintena1Type) GetHostslc1extbit3intena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintena1FieldHostslc1extbit3intena1Mask) != 0
}

func (r *RegisterHostslc1hostintena1Type) SetHostslc1extbit3intena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintena1FieldHostslc1extbit3intena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintena1FieldHostslc1extbit3intena1Mask)
	}
}

const (
	RegisterHostslc1hostintena1FieldHostslc1wifirxnewpacketintena1Shift = 23
	RegisterHostslc1hostintena1FieldHostslc1wifirxnewpacketintena1Mask  = 0x800000
)

func (r *RegisterHostslc1hostintena1Type) GetHostslc1wifirxnewpacketintena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintena1FieldHostslc1wifirxnewpacketintena1Mask) != 0
}

func (r *RegisterHostslc1hostintena1Type) SetHostslc1wifirxnewpacketintena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintena1FieldHostslc1wifirxnewpacketintena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintena1FieldHostslc1wifirxnewpacketintena1Mask)
	}
}

const (
	RegisterHostslc1hostintena1FieldHostslc1hostrdretryintena1Shift = 24
	RegisterHostslc1hostintena1FieldHostslc1hostrdretryintena1Mask  = 0x1000000
)

func (r *RegisterHostslc1hostintena1Type) GetHostslc1hostrdretryintena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintena1FieldHostslc1hostrdretryintena1Mask) != 0
}

func (r *RegisterHostslc1hostintena1Type) SetHostslc1hostrdretryintena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintena1FieldHostslc1hostrdretryintena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintena1FieldHostslc1hostrdretryintena1Mask)
	}
}

const (
	RegisterHostslc1hostintena1FieldHostslc1btrxnewpacketintena1Shift = 25
	RegisterHostslc1hostintena1FieldHostslc1btrxnewpacketintena1Mask  = 0x2000000
)

func (r *RegisterHostslc1hostintena1Type) GetHostslc1btrxnewpacketintena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslc1hostintena1FieldHostslc1btrxnewpacketintena1Mask) != 0
}

func (r *RegisterHostslc1hostintena1Type) SetHostslc1btrxnewpacketintena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslc1hostintena1FieldHostslc1btrxnewpacketintena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslc1hostintena1FieldHostslc1btrxnewpacketintena1Mask)
	}
}

type RegisterHostslchostdateType uint32

func (r *RegisterHostslchostdateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslchostdateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslchostdateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslchostdateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslchostdateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslchostdateFieldHostslchostdateShift = 0
	RegisterHostslchostdateFieldHostslchostdateMask  = 0xffffffff
)

func (r *RegisterHostslchostdateType) GetHostslchostdate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostdateFieldHostslchostdateMask) >> RegisterHostslchostdateFieldHostslchostdateShift)
}

func (r *RegisterHostslchostdateType) SetHostslchostdate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostdateFieldHostslchostdateMask)|(uint32(value)<<RegisterHostslchostdateFieldHostslchostdateShift))
}

type RegisterHostslchostidType uint32

func (r *RegisterHostslchostidType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslchostidType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslchostidType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslchostidType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslchostidType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslchostidFieldHostslchostidShift = 0
	RegisterHostslchostidFieldHostslchostidMask  = 0xffffffff
)

func (r *RegisterHostslchostidType) GetHostslchostid() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostidFieldHostslchostidMask) >> RegisterHostslchostidFieldHostslchostidShift)
}

func (r *RegisterHostslchostidType) SetHostslchostid(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostidFieldHostslchostidMask)|(uint32(value)<<RegisterHostslchostidFieldHostslchostidShift))
}

type RegisterHostslchostconfType uint32

func (r *RegisterHostslchostconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslchostconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslchostconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslchostconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslchostconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslchostconfFieldHostfrcsdio11Shift = 0
	RegisterHostslchostconfFieldHostfrcsdio11Mask  = 0x1f
)

func (r *RegisterHostslchostconfType) GetHostfrcsdio11() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfFieldHostfrcsdio11Mask) >> RegisterHostslchostconfFieldHostfrcsdio11Shift)
}

func (r *RegisterHostslchostconfType) SetHostfrcsdio11(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfFieldHostfrcsdio11Mask)|(uint32(value)<<RegisterHostslchostconfFieldHostfrcsdio11Shift))
}

const (
	RegisterHostslchostconfFieldHostfrcsdio20Shift = 5
	RegisterHostslchostconfFieldHostfrcsdio20Mask  = 0x3e0
)

func (r *RegisterHostslchostconfType) GetHostfrcsdio20() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfFieldHostfrcsdio20Mask) >> RegisterHostslchostconfFieldHostfrcsdio20Shift)
}

func (r *RegisterHostslchostconfType) SetHostfrcsdio20(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfFieldHostfrcsdio20Mask)|(uint32(value)<<RegisterHostslchostconfFieldHostfrcsdio20Shift))
}

const (
	RegisterHostslchostconfFieldHostfrcnegsampShift = 10
	RegisterHostslchostconfFieldHostfrcnegsampMask  = 0x7c00
)

func (r *RegisterHostslchostconfType) GetHostfrcnegsamp() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfFieldHostfrcnegsampMask) >> RegisterHostslchostconfFieldHostfrcnegsampShift)
}

func (r *RegisterHostslchostconfType) SetHostfrcnegsamp(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfFieldHostfrcnegsampMask)|(uint32(value)<<RegisterHostslchostconfFieldHostfrcnegsampShift))
}

const (
	RegisterHostslchostconfFieldHostfrcpossampShift = 15
	RegisterHostslchostconfFieldHostfrcpossampMask  = 0xf8000
)

func (r *RegisterHostslchostconfType) GetHostfrcpossamp() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfFieldHostfrcpossampMask) >> RegisterHostslchostconfFieldHostfrcpossampShift)
}

func (r *RegisterHostslchostconfType) SetHostfrcpossamp(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfFieldHostfrcpossampMask)|(uint32(value)<<RegisterHostslchostconfFieldHostfrcpossampShift))
}

const (
	RegisterHostslchostconfFieldHostfrcquickinShift = 20
	RegisterHostslchostconfFieldHostfrcquickinMask  = 0x1f00000
)

func (r *RegisterHostslchostconfType) GetHostfrcquickin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfFieldHostfrcquickinMask) >> RegisterHostslchostconfFieldHostfrcquickinShift)
}

func (r *RegisterHostslchostconfType) SetHostfrcquickin(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfFieldHostfrcquickinMask)|(uint32(value)<<RegisterHostslchostconfFieldHostfrcquickinShift))
}

const (
	RegisterHostslchostconfFieldHostsdio20intdelayShift = 25
	RegisterHostslchostconfFieldHostsdio20intdelayMask  = 0x2000000
)

func (r *RegisterHostslchostconfType) GetHostsdio20intdelay() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfFieldHostsdio20intdelayMask) != 0
}

func (r *RegisterHostslchostconfType) SetHostsdio20intdelay(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslchostconfFieldHostsdio20intdelayMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfFieldHostsdio20intdelayMask)
	}
}

const (
	RegisterHostslchostconfFieldHostsdiopadpullupShift = 26
	RegisterHostslchostconfFieldHostsdiopadpullupMask  = 0x4000000
)

func (r *RegisterHostslchostconfType) GetHostsdiopadpullup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfFieldHostsdiopadpullupMask) != 0
}

func (r *RegisterHostslchostconfType) SetHostsdiopadpullup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslchostconfFieldHostsdiopadpullupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfFieldHostsdiopadpullupMask)
	}
}

const (
	RegisterHostslchostconfFieldHosthspeedconenShift = 27
	RegisterHostslchostconfFieldHosthspeedconenMask  = 0x8000000
)

func (r *RegisterHostslchostconfType) GetHosthspeedconen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostconfFieldHosthspeedconenMask) != 0
}

func (r *RegisterHostslchostconfType) SetHosthspeedconen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostslchostconfFieldHosthspeedconenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostslchostconfFieldHosthspeedconenMask)
	}
}

type RegisterHostslchostinfstType uint32

func (r *RegisterHostslchostinfstType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostslchostinfstType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostslchostinfstType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostslchostinfstType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostslchostinfstType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostslchostinfstFieldHostsdio20modeShift = 0
	RegisterHostslchostinfstFieldHostsdio20modeMask  = 0x1f
)

func (r *RegisterHostslchostinfstType) GetHostsdio20mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostinfstFieldHostsdio20modeMask) >> RegisterHostslchostinfstFieldHostsdio20modeShift)
}

const (
	RegisterHostslchostinfstFieldHostsdionegsampShift = 5
	RegisterHostslchostinfstFieldHostsdionegsampMask  = 0x3e0
)

func (r *RegisterHostslchostinfstType) GetHostsdionegsamp() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostinfstFieldHostsdionegsampMask) >> RegisterHostslchostinfstFieldHostsdionegsampShift)
}

const (
	RegisterHostslchostinfstFieldHostsdioquickinShift = 10
	RegisterHostslchostinfstFieldHostsdioquickinMask  = 0x7c00
)

func (r *RegisterHostslchostinfstType) GetHostsdioquickin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostslchostinfstFieldHostsdioquickinMask) >> RegisterHostslchostinfstFieldHostsdioquickinShift)
}
