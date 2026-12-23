//go:build xtensa && lx6 && atomics && (esp32 || esp32qemu)

package efuse

import (
	"unsafe"
	"volatile"
)

var (
	Efuse = (*_efuse)(unsafe.Pointer(uintptr(0x3ff5a000)))
)

type _efuse struct {
	Blk0rdata0 RegisterBlk0rdata0Type
	Blk0rdata1 RegisterBlk0rdata1Type
	Blk0rdata2 RegisterBlk0rdata2Type
	Blk0rdata3 RegisterBlk0rdata3Type
	Blk0rdata4 RegisterBlk0rdata4Type
	Blk0rdata5 RegisterBlk0rdata5Type
	Blk0rdata6 RegisterBlk0rdata6Type
	Blk0wdata0 RegisterBlk0wdata0Type
	Blk0wdata1 RegisterBlk0wdata1Type
	Blk0wdata2 RegisterBlk0wdata2Type
	Blk0wdata3 RegisterBlk0wdata3Type
	Blk0wdata4 RegisterBlk0wdata4Type
	Blk0wdata5 RegisterBlk0wdata5Type
	Blk0wdata6 RegisterBlk0wdata6Type
	Blk1rdata0 RegisterBlk1rdata0Type
	Blk1rdata1 RegisterBlk1rdata1Type
	Blk1rdata2 RegisterBlk1rdata2Type
	Blk1rdata3 RegisterBlk1rdata3Type
	Blk1rdata4 RegisterBlk1rdata4Type
	Blk1rdata5 RegisterBlk1rdata5Type
	Blk1rdata6 RegisterBlk1rdata6Type
	Blk1rdata7 RegisterBlk1rdata7Type
	Blk2rdata0 RegisterBlk2rdata0Type
	Blk2rdata1 RegisterBlk2rdata1Type
	Blk2rdata2 RegisterBlk2rdata2Type
	Blk2rdata3 RegisterBlk2rdata3Type
	Blk2rdata4 RegisterBlk2rdata4Type
	Blk2rdata5 RegisterBlk2rdata5Type
	Blk2rdata6 RegisterBlk2rdata6Type
	Blk2rdata7 RegisterBlk2rdata7Type
	Blk3rdata0 RegisterBlk3rdata0Type
	Blk3rdata1 RegisterBlk3rdata1Type
	Blk3rdata2 RegisterBlk3rdata2Type
	Blk3rdata3 RegisterBlk3rdata3Type
	Blk3rdata4 RegisterBlk3rdata4Type
	Blk3rdata5 RegisterBlk3rdata5Type
	Blk3rdata6 RegisterBlk3rdata6Type
	Blk3rdata7 RegisterBlk3rdata7Type
	Blk1wdata0 RegisterBlk1wdata0Type
	Blk1wdata1 RegisterBlk1wdata1Type
	Blk1wdata2 RegisterBlk1wdata2Type
	Blk1wdata3 RegisterBlk1wdata3Type
	Blk1wdata4 RegisterBlk1wdata4Type
	Blk1wdata5 RegisterBlk1wdata5Type
	Blk1wdata6 RegisterBlk1wdata6Type
	Blk1wdata7 RegisterBlk1wdata7Type
	Blk2wdata0 RegisterBlk2wdata0Type
	Blk2wdata1 RegisterBlk2wdata1Type
	Blk2wdata2 RegisterBlk2wdata2Type
	Blk2wdata3 RegisterBlk2wdata3Type
	Blk2wdata4 RegisterBlk2wdata4Type
	Blk2wdata5 RegisterBlk2wdata5Type
	Blk2wdata6 RegisterBlk2wdata6Type
	Blk2wdata7 RegisterBlk2wdata7Type
	Blk3wdata0 RegisterBlk3wdata0Type
	Blk3wdata1 RegisterBlk3wdata1Type
	Blk3wdata2 RegisterBlk3wdata2Type
	Blk3wdata3 RegisterBlk3wdata3Type
	Blk3wdata4 RegisterBlk3wdata4Type
	Blk3wdata5 RegisterBlk3wdata5Type
	Blk3wdata6 RegisterBlk3wdata6Type
	Blk3wdata7 RegisterBlk3wdata7Type
	Clk        RegisterClkType
	Conf       RegisterConfType
	Status     RegisterStatusType
	Cmd        RegisterCmdType
	Intraw     RegisterIntrawType
	Intst      RegisterIntstType
	Intena     RegisterIntenaType
	Intclr     RegisterIntclrType
	Dacconf    RegisterDacconfType
	Decstatus  RegisterDecstatusType
	_          [220]byte
	Date       RegisterDateType
}

type RegisterBlk0rdata0Type uint32

func (r *RegisterBlk0rdata0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk0rdata0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk0rdata0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk0rdata0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk0rdata0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk0rdata0FieldRdefusewrdisShift = 0
	RegisterBlk0rdata0FieldRdefusewrdisMask  = 0xffff
)

func (r *RegisterBlk0rdata0Type) GetRdefusewrdis() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBlk0rdata0FieldRdefusewrdisMask) >> RegisterBlk0rdata0FieldRdefusewrdisShift)
}

const (
	RegisterBlk0rdata0FieldRdefuserddisShift = 16
	RegisterBlk0rdata0FieldRdefuserddisMask  = 0xf0000
)

func (r *RegisterBlk0rdata0Type) GetRdefuserddis() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBlk0rdata0FieldRdefuserddisMask) >> RegisterBlk0rdata0FieldRdefuserddisShift)
}

const (
	RegisterBlk0rdata0FieldRdflashcryptcntShift = 20
	RegisterBlk0rdata0FieldRdflashcryptcntMask  = 0x7f00000
)

func (r *RegisterBlk0rdata0Type) GetRdflashcryptcnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBlk0rdata0FieldRdflashcryptcntMask) >> RegisterBlk0rdata0FieldRdflashcryptcntShift)
}

const (
	RegisterBlk0rdata0FieldRduartdownloaddisShift = 27
	RegisterBlk0rdata0FieldRduartdownloaddisMask  = 0x8000000
)

func (r *RegisterBlk0rdata0Type) GetRduartdownloaddis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBlk0rdata0FieldRduartdownloaddisMask) != 0
}

const (
	RegisterBlk0rdata0FieldReserved028Shift = 28
	RegisterBlk0rdata0FieldReserved028Mask  = 0xf0000000
)

func (r *RegisterBlk0rdata0Type) GetReserved028() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBlk0rdata0FieldReserved028Mask) >> RegisterBlk0rdata0FieldReserved028Shift)
}

type RegisterBlk0rdata1Type uint32

func (r *RegisterBlk0rdata1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk0rdata1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk0rdata1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk0rdata1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk0rdata1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk0rdata1FieldRdmacShift = 0
	RegisterBlk0rdata1FieldRdmacMask  = 0xffffffff
)

func (r *RegisterBlk0rdata1Type) GetRdmac() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlk0rdata1FieldRdmacMask) >> RegisterBlk0rdata1FieldRdmacShift)
}

type RegisterBlk0rdata2Type uint32

func (r *RegisterBlk0rdata2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk0rdata2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk0rdata2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk0rdata2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk0rdata2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk0rdata2FieldRdmac1Shift = 0
	RegisterBlk0rdata2FieldRdmac1Mask  = 0xffff
)

func (r *RegisterBlk0rdata2Type) GetRdmac1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBlk0rdata2FieldRdmac1Mask) >> RegisterBlk0rdata2FieldRdmac1Shift)
}

const (
	RegisterBlk0rdata2FieldRdmaccrcShift = 16
	RegisterBlk0rdata2FieldRdmaccrcMask  = 0xff0000
)

func (r *RegisterBlk0rdata2Type) GetRdmaccrc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBlk0rdata2FieldRdmaccrcMask) >> RegisterBlk0rdata2FieldRdmaccrcShift)
}

const (
	RegisterBlk0rdata2FieldRdreserve088Shift = 24
	RegisterBlk0rdata2FieldRdreserve088Mask  = 0xff000000
)

func (r *RegisterBlk0rdata2Type) GetRdreserve088() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBlk0rdata2FieldRdreserve088Mask) >> RegisterBlk0rdata2FieldRdreserve088Shift)
}

func (r *RegisterBlk0rdata2Type) SetRdreserve088(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlk0rdata2FieldRdreserve088Mask)|(uint32(value)<<RegisterBlk0rdata2FieldRdreserve088Shift))
}

type RegisterBlk0rdata3Type uint32

func (r *RegisterBlk0rdata3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk0rdata3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk0rdata3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk0rdata3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk0rdata3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk0rdata3FieldRddisableappcpuShift = 0
	RegisterBlk0rdata3FieldRddisableappcpuMask  = 0x1
)

func (r *RegisterBlk0rdata3Type) GetRddisableappcpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBlk0rdata3FieldRddisableappcpuMask) != 0
}

const (
	RegisterBlk0rdata3FieldRddisablebtShift = 1
	RegisterBlk0rdata3FieldRddisablebtMask  = 0x2
)

func (r *RegisterBlk0rdata3Type) GetRddisablebt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBlk0rdata3FieldRddisablebtMask) != 0
}

const (
	RegisterBlk0rdata3FieldRdchippackage4bitShift = 2
	RegisterBlk0rdata3FieldRdchippackage4bitMask  = 0x4
)

func (r *RegisterBlk0rdata3Type) GetRdchippackage4bit() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBlk0rdata3FieldRdchippackage4bitMask) != 0
}

const (
	RegisterBlk0rdata3FieldRddiscacheShift = 3
	RegisterBlk0rdata3FieldRddiscacheMask  = 0x8
)

func (r *RegisterBlk0rdata3Type) GetRddiscache() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBlk0rdata3FieldRddiscacheMask) != 0
}

const (
	RegisterBlk0rdata3FieldRdspipadconfighdShift = 4
	RegisterBlk0rdata3FieldRdspipadconfighdMask  = 0x1f0
)

func (r *RegisterBlk0rdata3Type) GetRdspipadconfighd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBlk0rdata3FieldRdspipadconfighdMask) >> RegisterBlk0rdata3FieldRdspipadconfighdShift)
}

const (
	RegisterBlk0rdata3FieldRdchippackageShift = 9
	RegisterBlk0rdata3FieldRdchippackageMask  = 0xe00
)

func (r *RegisterBlk0rdata3Type) GetRdchippackage() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBlk0rdata3FieldRdchippackageMask) >> RegisterBlk0rdata3FieldRdchippackageShift)
}

func (r *RegisterBlk0rdata3Type) SetRdchippackage(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlk0rdata3FieldRdchippackageMask)|(uint32(value)<<RegisterBlk0rdata3FieldRdchippackageShift))
}

const (
	RegisterBlk0rdata3FieldRdchipcpufreqlowShift = 12
	RegisterBlk0rdata3FieldRdchipcpufreqlowMask  = 0x1000
)

func (r *RegisterBlk0rdata3Type) GetRdchipcpufreqlow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBlk0rdata3FieldRdchipcpufreqlowMask) != 0
}

func (r *RegisterBlk0rdata3Type) SetRdchipcpufreqlow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBlk0rdata3FieldRdchipcpufreqlowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBlk0rdata3FieldRdchipcpufreqlowMask)
	}
}

const (
	RegisterBlk0rdata3FieldRdchipcpufreqratedShift = 13
	RegisterBlk0rdata3FieldRdchipcpufreqratedMask  = 0x2000
)

func (r *RegisterBlk0rdata3Type) GetRdchipcpufreqrated() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBlk0rdata3FieldRdchipcpufreqratedMask) != 0
}

func (r *RegisterBlk0rdata3Type) SetRdchipcpufreqrated(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBlk0rdata3FieldRdchipcpufreqratedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBlk0rdata3FieldRdchipcpufreqratedMask)
	}
}

const (
	RegisterBlk0rdata3FieldRdblk3partreserveShift = 14
	RegisterBlk0rdata3FieldRdblk3partreserveMask  = 0x4000
)

func (r *RegisterBlk0rdata3Type) GetRdblk3partreserve() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBlk0rdata3FieldRdblk3partreserveMask) != 0
}

func (r *RegisterBlk0rdata3Type) SetRdblk3partreserve(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBlk0rdata3FieldRdblk3partreserveMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBlk0rdata3FieldRdblk3partreserveMask)
	}
}

const (
	RegisterBlk0rdata3FieldRdchipverrev1Shift = 15
	RegisterBlk0rdata3FieldRdchipverrev1Mask  = 0x8000
)

func (r *RegisterBlk0rdata3Type) GetRdchipverrev1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBlk0rdata3FieldRdchipverrev1Mask) != 0
}

func (r *RegisterBlk0rdata3Type) SetRdchipverrev1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBlk0rdata3FieldRdchipverrev1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBlk0rdata3FieldRdchipverrev1Mask)
	}
}

const (
	RegisterBlk0rdata3FieldRdreserve0112Shift = 16
	RegisterBlk0rdata3FieldRdreserve0112Mask  = 0xffff0000
)

func (r *RegisterBlk0rdata3Type) GetRdreserve0112() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBlk0rdata3FieldRdreserve0112Mask) >> RegisterBlk0rdata3FieldRdreserve0112Shift)
}

func (r *RegisterBlk0rdata3Type) SetRdreserve0112(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlk0rdata3FieldRdreserve0112Mask)|(uint32(value)<<RegisterBlk0rdata3FieldRdreserve0112Shift))
}

type RegisterBlk0rdata4Type uint32

func (r *RegisterBlk0rdata4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk0rdata4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk0rdata4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk0rdata4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk0rdata4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk0rdata4FieldRdclk8mfreqShift = 0
	RegisterBlk0rdata4FieldRdclk8mfreqMask  = 0xff
)

func (r *RegisterBlk0rdata4Type) GetRdclk8mfreq() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBlk0rdata4FieldRdclk8mfreqMask) >> RegisterBlk0rdata4FieldRdclk8mfreqShift)
}

const (
	RegisterBlk0rdata4FieldRdadcvrefShift = 8
	RegisterBlk0rdata4FieldRdadcvrefMask  = 0x1f00
)

func (r *RegisterBlk0rdata4Type) GetRdadcvref() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBlk0rdata4FieldRdadcvrefMask) >> RegisterBlk0rdata4FieldRdadcvrefShift)
}

func (r *RegisterBlk0rdata4Type) SetRdadcvref(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlk0rdata4FieldRdadcvrefMask)|(uint32(value)<<RegisterBlk0rdata4FieldRdadcvrefShift))
}

const (
	RegisterBlk0rdata4FieldRdreserve0141Shift = 13
	RegisterBlk0rdata4FieldRdreserve0141Mask  = 0x2000
)

func (r *RegisterBlk0rdata4Type) GetRdreserve0141() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBlk0rdata4FieldRdreserve0141Mask) != 0
}

func (r *RegisterBlk0rdata4Type) SetRdreserve0141(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBlk0rdata4FieldRdreserve0141Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBlk0rdata4FieldRdreserve0141Mask)
	}
}

const (
	RegisterBlk0rdata4FieldRdxpdsdioShift = 14
	RegisterBlk0rdata4FieldRdxpdsdioMask  = 0x4000
)

func (r *RegisterBlk0rdata4Type) GetRdxpdsdio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBlk0rdata4FieldRdxpdsdioMask) != 0
}

const (
	RegisterBlk0rdata4FieldRdxpdsdiotiehShift = 15
	RegisterBlk0rdata4FieldRdxpdsdiotiehMask  = 0x8000
)

func (r *RegisterBlk0rdata4Type) GetRdxpdsdiotieh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBlk0rdata4FieldRdxpdsdiotiehMask) != 0
}

const (
	RegisterBlk0rdata4FieldRdxpdsdioforceShift = 16
	RegisterBlk0rdata4FieldRdxpdsdioforceMask  = 0x10000
)

func (r *RegisterBlk0rdata4Type) GetRdxpdsdioforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBlk0rdata4FieldRdxpdsdioforceMask) != 0
}

const (
	RegisterBlk0rdata4FieldRdreserve0145Shift = 17
	RegisterBlk0rdata4FieldRdreserve0145Mask  = 0xfffe0000
)

func (r *RegisterBlk0rdata4Type) GetRdreserve0145() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBlk0rdata4FieldRdreserve0145Mask) >> RegisterBlk0rdata4FieldRdreserve0145Shift)
}

func (r *RegisterBlk0rdata4Type) SetRdreserve0145(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlk0rdata4FieldRdreserve0145Mask)|(uint32(value)<<RegisterBlk0rdata4FieldRdreserve0145Shift))
}

type RegisterBlk0rdata5Type uint32

func (r *RegisterBlk0rdata5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk0rdata5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk0rdata5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk0rdata5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk0rdata5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk0rdata5FieldRdspipadconfigclkShift = 0
	RegisterBlk0rdata5FieldRdspipadconfigclkMask  = 0x1f
)

func (r *RegisterBlk0rdata5Type) GetRdspipadconfigclk() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBlk0rdata5FieldRdspipadconfigclkMask) >> RegisterBlk0rdata5FieldRdspipadconfigclkShift)
}

const (
	RegisterBlk0rdata5FieldRdspipadconfigqShift = 5
	RegisterBlk0rdata5FieldRdspipadconfigqMask  = 0x3e0
)

func (r *RegisterBlk0rdata5Type) GetRdspipadconfigq() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBlk0rdata5FieldRdspipadconfigqMask) >> RegisterBlk0rdata5FieldRdspipadconfigqShift)
}

const (
	RegisterBlk0rdata5FieldRdspipadconfigdShift = 10
	RegisterBlk0rdata5FieldRdspipadconfigdMask  = 0x7c00
)

func (r *RegisterBlk0rdata5Type) GetRdspipadconfigd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBlk0rdata5FieldRdspipadconfigdMask) >> RegisterBlk0rdata5FieldRdspipadconfigdShift)
}

const (
	RegisterBlk0rdata5FieldRdspipadconfigcs0Shift = 15
	RegisterBlk0rdata5FieldRdspipadconfigcs0Mask  = 0xf8000
)

func (r *RegisterBlk0rdata5Type) GetRdspipadconfigcs0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBlk0rdata5FieldRdspipadconfigcs0Mask) >> RegisterBlk0rdata5FieldRdspipadconfigcs0Shift)
}

const (
	RegisterBlk0rdata5FieldRdchipverrev2Shift = 20
	RegisterBlk0rdata5FieldRdchipverrev2Mask  = 0x100000
)

func (r *RegisterBlk0rdata5Type) GetRdchipverrev2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBlk0rdata5FieldRdchipverrev2Mask) != 0
}

const (
	RegisterBlk0rdata5FieldRdreserve0181Shift = 21
	RegisterBlk0rdata5FieldRdreserve0181Mask  = 0x200000
)

func (r *RegisterBlk0rdata5Type) GetRdreserve0181() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBlk0rdata5FieldRdreserve0181Mask) != 0
}

func (r *RegisterBlk0rdata5Type) SetRdreserve0181(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBlk0rdata5FieldRdreserve0181Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBlk0rdata5FieldRdreserve0181Mask)
	}
}

const (
	RegisterBlk0rdata5FieldRdvollevelhpinvShift = 22
	RegisterBlk0rdata5FieldRdvollevelhpinvMask  = 0xc00000
)

func (r *RegisterBlk0rdata5Type) GetRdvollevelhpinv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBlk0rdata5FieldRdvollevelhpinvMask) >> RegisterBlk0rdata5FieldRdvollevelhpinvShift)
}

const (
	RegisterBlk0rdata5FieldRdwaferversionminorShift = 24
	RegisterBlk0rdata5FieldRdwaferversionminorMask  = 0x3000000
)

func (r *RegisterBlk0rdata5Type) GetRdwaferversionminor() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBlk0rdata5FieldRdwaferversionminorMask) >> RegisterBlk0rdata5FieldRdwaferversionminorShift)
}

const (
	RegisterBlk0rdata5FieldRdreserve0186Shift = 26
	RegisterBlk0rdata5FieldRdreserve0186Mask  = 0xc000000
)

func (r *RegisterBlk0rdata5Type) GetRdreserve0186() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBlk0rdata5FieldRdreserve0186Mask) >> RegisterBlk0rdata5FieldRdreserve0186Shift)
}

func (r *RegisterBlk0rdata5Type) SetRdreserve0186(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlk0rdata5FieldRdreserve0186Mask)|(uint32(value)<<RegisterBlk0rdata5FieldRdreserve0186Shift))
}

const (
	RegisterBlk0rdata5FieldRdflashcryptconfigShift = 28
	RegisterBlk0rdata5FieldRdflashcryptconfigMask  = 0xf0000000
)

func (r *RegisterBlk0rdata5Type) GetRdflashcryptconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBlk0rdata5FieldRdflashcryptconfigMask) >> RegisterBlk0rdata5FieldRdflashcryptconfigShift)
}

type RegisterBlk0rdata6Type uint32

func (r *RegisterBlk0rdata6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk0rdata6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk0rdata6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk0rdata6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk0rdata6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk0rdata6FieldRdcodingschemeShift = 0
	RegisterBlk0rdata6FieldRdcodingschemeMask  = 0x3
)

func (r *RegisterBlk0rdata6Type) GetRdcodingscheme() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBlk0rdata6FieldRdcodingschemeMask) >> RegisterBlk0rdata6FieldRdcodingschemeShift)
}

const (
	RegisterBlk0rdata6FieldRdconsoledebugdisableShift = 2
	RegisterBlk0rdata6FieldRdconsoledebugdisableMask  = 0x4
)

func (r *RegisterBlk0rdata6Type) GetRdconsoledebugdisable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBlk0rdata6FieldRdconsoledebugdisableMask) != 0
}

const (
	RegisterBlk0rdata6FieldRddisablesdiohostShift = 3
	RegisterBlk0rdata6FieldRddisablesdiohostMask  = 0x8
)

func (r *RegisterBlk0rdata6Type) GetRddisablesdiohost() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBlk0rdata6FieldRddisablesdiohostMask) != 0
}

const (
	RegisterBlk0rdata6FieldRdabsdone0Shift = 4
	RegisterBlk0rdata6FieldRdabsdone0Mask  = 0x10
)

func (r *RegisterBlk0rdata6Type) GetRdabsdone0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBlk0rdata6FieldRdabsdone0Mask) != 0
}

const (
	RegisterBlk0rdata6FieldRdabsdone1Shift = 5
	RegisterBlk0rdata6FieldRdabsdone1Mask  = 0x20
)

func (r *RegisterBlk0rdata6Type) GetRdabsdone1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBlk0rdata6FieldRdabsdone1Mask) != 0
}

const (
	RegisterBlk0rdata6FieldRdjtagdisableShift = 6
	RegisterBlk0rdata6FieldRdjtagdisableMask  = 0x40
)

func (r *RegisterBlk0rdata6Type) GetRdjtagdisable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBlk0rdata6FieldRdjtagdisableMask) != 0
}

const (
	RegisterBlk0rdata6FieldRddisabledlencryptShift = 7
	RegisterBlk0rdata6FieldRddisabledlencryptMask  = 0x80
)

func (r *RegisterBlk0rdata6Type) GetRddisabledlencrypt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBlk0rdata6FieldRddisabledlencryptMask) != 0
}

const (
	RegisterBlk0rdata6FieldRddisabledldecryptShift = 8
	RegisterBlk0rdata6FieldRddisabledldecryptMask  = 0x100
)

func (r *RegisterBlk0rdata6Type) GetRddisabledldecrypt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBlk0rdata6FieldRddisabledldecryptMask) != 0
}

const (
	RegisterBlk0rdata6FieldRddisabledlcacheShift = 9
	RegisterBlk0rdata6FieldRddisabledlcacheMask  = 0x200
)

func (r *RegisterBlk0rdata6Type) GetRddisabledlcache() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBlk0rdata6FieldRddisabledlcacheMask) != 0
}

const (
	RegisterBlk0rdata6FieldRdkeystatusShift = 10
	RegisterBlk0rdata6FieldRdkeystatusMask  = 0x400
)

func (r *RegisterBlk0rdata6Type) GetRdkeystatus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBlk0rdata6FieldRdkeystatusMask) != 0
}

const (
	RegisterBlk0rdata6FieldRdreserve0203Shift = 11
	RegisterBlk0rdata6FieldRdreserve0203Mask  = 0xfffff800
)

func (r *RegisterBlk0rdata6Type) GetRdreserve0203() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlk0rdata6FieldRdreserve0203Mask) >> RegisterBlk0rdata6FieldRdreserve0203Shift)
}

func (r *RegisterBlk0rdata6Type) SetRdreserve0203(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlk0rdata6FieldRdreserve0203Mask)|(uint32(value)<<RegisterBlk0rdata6FieldRdreserve0203Shift))
}

type RegisterBlk0wdata0Type uint32

func (r *RegisterBlk0wdata0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk0wdata0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk0wdata0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk0wdata0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk0wdata0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk0wdata0FieldWrdisShift = 0
	RegisterBlk0wdata0FieldWrdisMask  = 0xffff
)

func (r *RegisterBlk0wdata0Type) GetWrdis() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBlk0wdata0FieldWrdisMask) >> RegisterBlk0wdata0FieldWrdisShift)
}

func (r *RegisterBlk0wdata0Type) SetWrdis(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlk0wdata0FieldWrdisMask)|(uint32(value)<<RegisterBlk0wdata0FieldWrdisShift))
}

const (
	RegisterBlk0wdata0FieldRddisShift = 16
	RegisterBlk0wdata0FieldRddisMask  = 0xf0000
)

func (r *RegisterBlk0wdata0Type) GetRddis() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBlk0wdata0FieldRddisMask) >> RegisterBlk0wdata0FieldRddisShift)
}

func (r *RegisterBlk0wdata0Type) SetRddis(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlk0wdata0FieldRddisMask)|(uint32(value)<<RegisterBlk0wdata0FieldRddisShift))
}

const (
	RegisterBlk0wdata0FieldFlashcryptcntShift = 20
	RegisterBlk0wdata0FieldFlashcryptcntMask  = 0x7f00000
)

func (r *RegisterBlk0wdata0Type) GetFlashcryptcnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBlk0wdata0FieldFlashcryptcntMask) >> RegisterBlk0wdata0FieldFlashcryptcntShift)
}

func (r *RegisterBlk0wdata0Type) SetFlashcryptcnt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlk0wdata0FieldFlashcryptcntMask)|(uint32(value)<<RegisterBlk0wdata0FieldFlashcryptcntShift))
}

type RegisterBlk0wdata1Type uint32

func (r *RegisterBlk0wdata1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk0wdata1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk0wdata1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk0wdata1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk0wdata1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk0wdata1FieldWifimaccrclowShift = 0
	RegisterBlk0wdata1FieldWifimaccrclowMask  = 0xffffffff
)

func (r *RegisterBlk0wdata1Type) GetWifimaccrclow() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlk0wdata1FieldWifimaccrclowMask) >> RegisterBlk0wdata1FieldWifimaccrclowShift)
}

func (r *RegisterBlk0wdata1Type) SetWifimaccrclow(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlk0wdata1FieldWifimaccrclowMask)|(uint32(value)<<RegisterBlk0wdata1FieldWifimaccrclowShift))
}

type RegisterBlk0wdata2Type uint32

func (r *RegisterBlk0wdata2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk0wdata2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk0wdata2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk0wdata2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk0wdata2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk0wdata2FieldWifimaccrchighShift = 0
	RegisterBlk0wdata2FieldWifimaccrchighMask  = 0xffffff
)

func (r *RegisterBlk0wdata2Type) GetWifimaccrchigh() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlk0wdata2FieldWifimaccrchighMask) >> RegisterBlk0wdata2FieldWifimaccrchighShift)
}

func (r *RegisterBlk0wdata2Type) SetWifimaccrchigh(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlk0wdata2FieldWifimaccrchighMask)|(uint32(value)<<RegisterBlk0wdata2FieldWifimaccrchighShift))
}

type RegisterBlk0wdata3Type uint32

func (r *RegisterBlk0wdata3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk0wdata3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk0wdata3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk0wdata3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk0wdata3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk0wdata3FieldDisableappcpuShift = 0
	RegisterBlk0wdata3FieldDisableappcpuMask  = 0x1
)

func (r *RegisterBlk0wdata3Type) GetDisableappcpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBlk0wdata3FieldDisableappcpuMask) != 0
}

const (
	RegisterBlk0wdata3FieldDisablebtShift = 1
	RegisterBlk0wdata3FieldDisablebtMask  = 0x2
)

func (r *RegisterBlk0wdata3Type) GetDisablebt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBlk0wdata3FieldDisablebtMask) != 0
}

const (
	RegisterBlk0wdata3FieldChippackage4bitShift = 2
	RegisterBlk0wdata3FieldChippackage4bitMask  = 0x4
)

func (r *RegisterBlk0wdata3Type) GetChippackage4bit() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBlk0wdata3FieldChippackage4bitMask) != 0
}

const (
	RegisterBlk0wdata3FieldDiscacheShift = 3
	RegisterBlk0wdata3FieldDiscacheMask  = 0x8
)

func (r *RegisterBlk0wdata3Type) GetDiscache() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBlk0wdata3FieldDiscacheMask) != 0
}

const (
	RegisterBlk0wdata3FieldSpipadconfighdShift = 4
	RegisterBlk0wdata3FieldSpipadconfighdMask  = 0x1f0
)

func (r *RegisterBlk0wdata3Type) GetSpipadconfighd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBlk0wdata3FieldSpipadconfighdMask) >> RegisterBlk0wdata3FieldSpipadconfighdShift)
}

const (
	RegisterBlk0wdata3FieldChippackageShift = 9
	RegisterBlk0wdata3FieldChippackageMask  = 0xe00
)

func (r *RegisterBlk0wdata3Type) GetChippackage() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBlk0wdata3FieldChippackageMask) >> RegisterBlk0wdata3FieldChippackageShift)
}

func (r *RegisterBlk0wdata3Type) SetChippackage(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlk0wdata3FieldChippackageMask)|(uint32(value)<<RegisterBlk0wdata3FieldChippackageShift))
}

const (
	RegisterBlk0wdata3FieldChipcpufreqlowShift = 12
	RegisterBlk0wdata3FieldChipcpufreqlowMask  = 0x1000
)

func (r *RegisterBlk0wdata3Type) GetChipcpufreqlow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBlk0wdata3FieldChipcpufreqlowMask) != 0
}

func (r *RegisterBlk0wdata3Type) SetChipcpufreqlow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBlk0wdata3FieldChipcpufreqlowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBlk0wdata3FieldChipcpufreqlowMask)
	}
}

const (
	RegisterBlk0wdata3FieldChipcpufreqratedShift = 13
	RegisterBlk0wdata3FieldChipcpufreqratedMask  = 0x2000
)

func (r *RegisterBlk0wdata3Type) GetChipcpufreqrated() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBlk0wdata3FieldChipcpufreqratedMask) != 0
}

func (r *RegisterBlk0wdata3Type) SetChipcpufreqrated(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBlk0wdata3FieldChipcpufreqratedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBlk0wdata3FieldChipcpufreqratedMask)
	}
}

const (
	RegisterBlk0wdata3FieldBlk3partreserveShift = 14
	RegisterBlk0wdata3FieldBlk3partreserveMask  = 0x4000
)

func (r *RegisterBlk0wdata3Type) GetBlk3partreserve() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBlk0wdata3FieldBlk3partreserveMask) != 0
}

func (r *RegisterBlk0wdata3Type) SetBlk3partreserve(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBlk0wdata3FieldBlk3partreserveMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBlk0wdata3FieldBlk3partreserveMask)
	}
}

const (
	RegisterBlk0wdata3FieldChipverrev1Shift = 15
	RegisterBlk0wdata3FieldChipverrev1Mask  = 0x8000
)

func (r *RegisterBlk0wdata3Type) GetChipverrev1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBlk0wdata3FieldChipverrev1Mask) != 0
}

func (r *RegisterBlk0wdata3Type) SetChipverrev1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBlk0wdata3FieldChipverrev1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBlk0wdata3FieldChipverrev1Mask)
	}
}

const (
	RegisterBlk0wdata3FieldReserve0112Shift = 16
	RegisterBlk0wdata3FieldReserve0112Mask  = 0xffff0000
)

func (r *RegisterBlk0wdata3Type) GetReserve0112() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBlk0wdata3FieldReserve0112Mask) >> RegisterBlk0wdata3FieldReserve0112Shift)
}

func (r *RegisterBlk0wdata3Type) SetReserve0112(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlk0wdata3FieldReserve0112Mask)|(uint32(value)<<RegisterBlk0wdata3FieldReserve0112Shift))
}

type RegisterBlk0wdata4Type uint32

func (r *RegisterBlk0wdata4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk0wdata4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk0wdata4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk0wdata4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk0wdata4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk0wdata4FieldClk8mfreqShift = 0
	RegisterBlk0wdata4FieldClk8mfreqMask  = 0xff
)

func (r *RegisterBlk0wdata4Type) GetClk8mfreq() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBlk0wdata4FieldClk8mfreqMask) >> RegisterBlk0wdata4FieldClk8mfreqShift)
}

const (
	RegisterBlk0wdata4FieldAdcvrefShift = 8
	RegisterBlk0wdata4FieldAdcvrefMask  = 0x1f00
)

func (r *RegisterBlk0wdata4Type) GetAdcvref() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBlk0wdata4FieldAdcvrefMask) >> RegisterBlk0wdata4FieldAdcvrefShift)
}

func (r *RegisterBlk0wdata4Type) SetAdcvref(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlk0wdata4FieldAdcvrefMask)|(uint32(value)<<RegisterBlk0wdata4FieldAdcvrefShift))
}

const (
	RegisterBlk0wdata4FieldReserve0141Shift = 13
	RegisterBlk0wdata4FieldReserve0141Mask  = 0x2000
)

func (r *RegisterBlk0wdata4Type) GetReserve0141() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBlk0wdata4FieldReserve0141Mask) != 0
}

func (r *RegisterBlk0wdata4Type) SetReserve0141(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBlk0wdata4FieldReserve0141Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBlk0wdata4FieldReserve0141Mask)
	}
}

const (
	RegisterBlk0wdata4FieldXpdsdioShift = 14
	RegisterBlk0wdata4FieldXpdsdioMask  = 0x4000
)

func (r *RegisterBlk0wdata4Type) GetXpdsdio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBlk0wdata4FieldXpdsdioMask) != 0
}

const (
	RegisterBlk0wdata4FieldXpdsdiotiehShift = 15
	RegisterBlk0wdata4FieldXpdsdiotiehMask  = 0x8000
)

func (r *RegisterBlk0wdata4Type) GetXpdsdiotieh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBlk0wdata4FieldXpdsdiotiehMask) != 0
}

const (
	RegisterBlk0wdata4FieldXpdsdioforceShift = 16
	RegisterBlk0wdata4FieldXpdsdioforceMask  = 0x10000
)

func (r *RegisterBlk0wdata4Type) GetXpdsdioforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBlk0wdata4FieldXpdsdioforceMask) != 0
}

const (
	RegisterBlk0wdata4FieldReserve0145Shift = 17
	RegisterBlk0wdata4FieldReserve0145Mask  = 0xfffe0000
)

func (r *RegisterBlk0wdata4Type) GetReserve0145() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBlk0wdata4FieldReserve0145Mask) >> RegisterBlk0wdata4FieldReserve0145Shift)
}

func (r *RegisterBlk0wdata4Type) SetReserve0145(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlk0wdata4FieldReserve0145Mask)|(uint32(value)<<RegisterBlk0wdata4FieldReserve0145Shift))
}

type RegisterBlk0wdata5Type uint32

func (r *RegisterBlk0wdata5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk0wdata5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk0wdata5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk0wdata5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk0wdata5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk0wdata5FieldSpipadconfigclkShift = 0
	RegisterBlk0wdata5FieldSpipadconfigclkMask  = 0x1f
)

func (r *RegisterBlk0wdata5Type) GetSpipadconfigclk() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBlk0wdata5FieldSpipadconfigclkMask) >> RegisterBlk0wdata5FieldSpipadconfigclkShift)
}

const (
	RegisterBlk0wdata5FieldSpipadconfigqShift = 5
	RegisterBlk0wdata5FieldSpipadconfigqMask  = 0x3e0
)

func (r *RegisterBlk0wdata5Type) GetSpipadconfigq() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBlk0wdata5FieldSpipadconfigqMask) >> RegisterBlk0wdata5FieldSpipadconfigqShift)
}

const (
	RegisterBlk0wdata5FieldSpipadconfigdShift = 10
	RegisterBlk0wdata5FieldSpipadconfigdMask  = 0x7c00
)

func (r *RegisterBlk0wdata5Type) GetSpipadconfigd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBlk0wdata5FieldSpipadconfigdMask) >> RegisterBlk0wdata5FieldSpipadconfigdShift)
}

const (
	RegisterBlk0wdata5FieldSpipadconfigcs0Shift = 15
	RegisterBlk0wdata5FieldSpipadconfigcs0Mask  = 0xf8000
)

func (r *RegisterBlk0wdata5Type) GetSpipadconfigcs0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBlk0wdata5FieldSpipadconfigcs0Mask) >> RegisterBlk0wdata5FieldSpipadconfigcs0Shift)
}

const (
	RegisterBlk0wdata5FieldChipverrev2Shift = 20
	RegisterBlk0wdata5FieldChipverrev2Mask  = 0x100000
)

func (r *RegisterBlk0wdata5Type) GetChipverrev2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBlk0wdata5FieldChipverrev2Mask) != 0
}

const (
	RegisterBlk0wdata5FieldReserve0181Shift = 21
	RegisterBlk0wdata5FieldReserve0181Mask  = 0x200000
)

func (r *RegisterBlk0wdata5Type) GetReserve0181() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBlk0wdata5FieldReserve0181Mask) != 0
}

func (r *RegisterBlk0wdata5Type) SetReserve0181(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBlk0wdata5FieldReserve0181Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBlk0wdata5FieldReserve0181Mask)
	}
}

const (
	RegisterBlk0wdata5FieldVollevelhpinvShift = 22
	RegisterBlk0wdata5FieldVollevelhpinvMask  = 0xc00000
)

func (r *RegisterBlk0wdata5Type) GetVollevelhpinv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBlk0wdata5FieldVollevelhpinvMask) >> RegisterBlk0wdata5FieldVollevelhpinvShift)
}

const (
	RegisterBlk0wdata5FieldWaferversionminorShift = 24
	RegisterBlk0wdata5FieldWaferversionminorMask  = 0x3000000
)

func (r *RegisterBlk0wdata5Type) GetWaferversionminor() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBlk0wdata5FieldWaferversionminorMask) >> RegisterBlk0wdata5FieldWaferversionminorShift)
}

const (
	RegisterBlk0wdata5FieldReserve0186Shift = 26
	RegisterBlk0wdata5FieldReserve0186Mask  = 0xc000000
)

func (r *RegisterBlk0wdata5Type) GetReserve0186() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBlk0wdata5FieldReserve0186Mask) >> RegisterBlk0wdata5FieldReserve0186Shift)
}

func (r *RegisterBlk0wdata5Type) SetReserve0186(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlk0wdata5FieldReserve0186Mask)|(uint32(value)<<RegisterBlk0wdata5FieldReserve0186Shift))
}

const (
	RegisterBlk0wdata5FieldFlashcryptconfigShift = 28
	RegisterBlk0wdata5FieldFlashcryptconfigMask  = 0xf0000000
)

func (r *RegisterBlk0wdata5Type) GetFlashcryptconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBlk0wdata5FieldFlashcryptconfigMask) >> RegisterBlk0wdata5FieldFlashcryptconfigShift)
}

type RegisterBlk0wdata6Type uint32

func (r *RegisterBlk0wdata6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk0wdata6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk0wdata6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk0wdata6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk0wdata6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk0wdata6FieldCodingschemeShift = 0
	RegisterBlk0wdata6FieldCodingschemeMask  = 0x3
)

func (r *RegisterBlk0wdata6Type) GetCodingscheme() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBlk0wdata6FieldCodingschemeMask) >> RegisterBlk0wdata6FieldCodingschemeShift)
}

func (r *RegisterBlk0wdata6Type) SetCodingscheme(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlk0wdata6FieldCodingschemeMask)|(uint32(value)<<RegisterBlk0wdata6FieldCodingschemeShift))
}

const (
	RegisterBlk0wdata6FieldConsoledebugdisableShift = 2
	RegisterBlk0wdata6FieldConsoledebugdisableMask  = 0x4
)

func (r *RegisterBlk0wdata6Type) GetConsoledebugdisable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBlk0wdata6FieldConsoledebugdisableMask) != 0
}

func (r *RegisterBlk0wdata6Type) SetConsoledebugdisable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBlk0wdata6FieldConsoledebugdisableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBlk0wdata6FieldConsoledebugdisableMask)
	}
}

const (
	RegisterBlk0wdata6FieldDisablesdiohostShift = 3
	RegisterBlk0wdata6FieldDisablesdiohostMask  = 0x8
)

func (r *RegisterBlk0wdata6Type) GetDisablesdiohost() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBlk0wdata6FieldDisablesdiohostMask) != 0
}

func (r *RegisterBlk0wdata6Type) SetDisablesdiohost(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBlk0wdata6FieldDisablesdiohostMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBlk0wdata6FieldDisablesdiohostMask)
	}
}

const (
	RegisterBlk0wdata6FieldAbsdone0Shift = 4
	RegisterBlk0wdata6FieldAbsdone0Mask  = 0x10
)

func (r *RegisterBlk0wdata6Type) GetAbsdone0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBlk0wdata6FieldAbsdone0Mask) != 0
}

func (r *RegisterBlk0wdata6Type) SetAbsdone0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBlk0wdata6FieldAbsdone0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBlk0wdata6FieldAbsdone0Mask)
	}
}

const (
	RegisterBlk0wdata6FieldAbsdone1Shift = 5
	RegisterBlk0wdata6FieldAbsdone1Mask  = 0x20
)

func (r *RegisterBlk0wdata6Type) GetAbsdone1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBlk0wdata6FieldAbsdone1Mask) != 0
}

func (r *RegisterBlk0wdata6Type) SetAbsdone1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBlk0wdata6FieldAbsdone1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBlk0wdata6FieldAbsdone1Mask)
	}
}

const (
	RegisterBlk0wdata6FieldDisablejtagShift = 6
	RegisterBlk0wdata6FieldDisablejtagMask  = 0x40
)

func (r *RegisterBlk0wdata6Type) GetDisablejtag() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBlk0wdata6FieldDisablejtagMask) != 0
}

func (r *RegisterBlk0wdata6Type) SetDisablejtag(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBlk0wdata6FieldDisablejtagMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBlk0wdata6FieldDisablejtagMask)
	}
}

const (
	RegisterBlk0wdata6FieldDisabledlencryptShift = 7
	RegisterBlk0wdata6FieldDisabledlencryptMask  = 0x80
)

func (r *RegisterBlk0wdata6Type) GetDisabledlencrypt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBlk0wdata6FieldDisabledlencryptMask) != 0
}

func (r *RegisterBlk0wdata6Type) SetDisabledlencrypt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBlk0wdata6FieldDisabledlencryptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBlk0wdata6FieldDisabledlencryptMask)
	}
}

const (
	RegisterBlk0wdata6FieldDisabledldecryptShift = 8
	RegisterBlk0wdata6FieldDisabledldecryptMask  = 0x100
)

func (r *RegisterBlk0wdata6Type) GetDisabledldecrypt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBlk0wdata6FieldDisabledldecryptMask) != 0
}

func (r *RegisterBlk0wdata6Type) SetDisabledldecrypt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBlk0wdata6FieldDisabledldecryptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBlk0wdata6FieldDisabledldecryptMask)
	}
}

const (
	RegisterBlk0wdata6FieldDisabledlcacheShift = 9
	RegisterBlk0wdata6FieldDisabledlcacheMask  = 0x200
)

func (r *RegisterBlk0wdata6Type) GetDisabledlcache() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBlk0wdata6FieldDisabledlcacheMask) != 0
}

func (r *RegisterBlk0wdata6Type) SetDisabledlcache(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBlk0wdata6FieldDisabledlcacheMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBlk0wdata6FieldDisabledlcacheMask)
	}
}

const (
	RegisterBlk0wdata6FieldKeystatusShift = 10
	RegisterBlk0wdata6FieldKeystatusMask  = 0x400
)

func (r *RegisterBlk0wdata6Type) GetKeystatus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBlk0wdata6FieldKeystatusMask) != 0
}

func (r *RegisterBlk0wdata6Type) SetKeystatus(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBlk0wdata6FieldKeystatusMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBlk0wdata6FieldKeystatusMask)
	}
}

type RegisterBlk1rdata0Type uint32

func (r *RegisterBlk1rdata0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk1rdata0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk1rdata0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk1rdata0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk1rdata0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk1rdata0FieldRdblock1Shift = 0
	RegisterBlk1rdata0FieldRdblock1Mask  = 0xffffffff
)

func (r *RegisterBlk1rdata0Type) GetRdblock1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlk1rdata0FieldRdblock1Mask) >> RegisterBlk1rdata0FieldRdblock1Shift)
}

type RegisterBlk1rdata1Type uint32

func (r *RegisterBlk1rdata1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk1rdata1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk1rdata1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk1rdata1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk1rdata1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk1rdata1FieldRdblock11Shift = 0
	RegisterBlk1rdata1FieldRdblock11Mask  = 0xffffffff
)

func (r *RegisterBlk1rdata1Type) GetRdblock11() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlk1rdata1FieldRdblock11Mask) >> RegisterBlk1rdata1FieldRdblock11Shift)
}

type RegisterBlk1rdata2Type uint32

func (r *RegisterBlk1rdata2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk1rdata2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk1rdata2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk1rdata2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk1rdata2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk1rdata2FieldRdblock12Shift = 0
	RegisterBlk1rdata2FieldRdblock12Mask  = 0xffffffff
)

func (r *RegisterBlk1rdata2Type) GetRdblock12() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlk1rdata2FieldRdblock12Mask) >> RegisterBlk1rdata2FieldRdblock12Shift)
}

type RegisterBlk1rdata3Type uint32

func (r *RegisterBlk1rdata3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk1rdata3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk1rdata3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk1rdata3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk1rdata3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk1rdata3FieldRdblock13Shift = 0
	RegisterBlk1rdata3FieldRdblock13Mask  = 0xffffffff
)

func (r *RegisterBlk1rdata3Type) GetRdblock13() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlk1rdata3FieldRdblock13Mask) >> RegisterBlk1rdata3FieldRdblock13Shift)
}

type RegisterBlk1rdata4Type uint32

func (r *RegisterBlk1rdata4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk1rdata4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk1rdata4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk1rdata4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk1rdata4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk1rdata4FieldRdblock14Shift = 0
	RegisterBlk1rdata4FieldRdblock14Mask  = 0xffffffff
)

func (r *RegisterBlk1rdata4Type) GetRdblock14() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlk1rdata4FieldRdblock14Mask) >> RegisterBlk1rdata4FieldRdblock14Shift)
}

type RegisterBlk1rdata5Type uint32

func (r *RegisterBlk1rdata5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk1rdata5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk1rdata5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk1rdata5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk1rdata5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk1rdata5FieldRdblock15Shift = 0
	RegisterBlk1rdata5FieldRdblock15Mask  = 0xffffffff
)

func (r *RegisterBlk1rdata5Type) GetRdblock15() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlk1rdata5FieldRdblock15Mask) >> RegisterBlk1rdata5FieldRdblock15Shift)
}

type RegisterBlk1rdata6Type uint32

func (r *RegisterBlk1rdata6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk1rdata6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk1rdata6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk1rdata6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk1rdata6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk1rdata6FieldRdblock16Shift = 0
	RegisterBlk1rdata6FieldRdblock16Mask  = 0xffffffff
)

func (r *RegisterBlk1rdata6Type) GetRdblock16() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlk1rdata6FieldRdblock16Mask) >> RegisterBlk1rdata6FieldRdblock16Shift)
}

type RegisterBlk1rdata7Type uint32

func (r *RegisterBlk1rdata7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk1rdata7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk1rdata7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk1rdata7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk1rdata7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk1rdata7FieldRdblock17Shift = 0
	RegisterBlk1rdata7FieldRdblock17Mask  = 0xffffffff
)

func (r *RegisterBlk1rdata7Type) GetRdblock17() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlk1rdata7FieldRdblock17Mask) >> RegisterBlk1rdata7FieldRdblock17Shift)
}

type RegisterBlk2rdata0Type uint32

func (r *RegisterBlk2rdata0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk2rdata0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk2rdata0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk2rdata0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk2rdata0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk2rdata0FieldRdblock2Shift = 0
	RegisterBlk2rdata0FieldRdblock2Mask  = 0xffffffff
)

func (r *RegisterBlk2rdata0Type) GetRdblock2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlk2rdata0FieldRdblock2Mask) >> RegisterBlk2rdata0FieldRdblock2Shift)
}

type RegisterBlk2rdata1Type uint32

func (r *RegisterBlk2rdata1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk2rdata1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk2rdata1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk2rdata1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk2rdata1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk2rdata1FieldRdblock21Shift = 0
	RegisterBlk2rdata1FieldRdblock21Mask  = 0xffffffff
)

func (r *RegisterBlk2rdata1Type) GetRdblock21() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlk2rdata1FieldRdblock21Mask) >> RegisterBlk2rdata1FieldRdblock21Shift)
}

type RegisterBlk2rdata2Type uint32

func (r *RegisterBlk2rdata2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk2rdata2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk2rdata2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk2rdata2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk2rdata2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk2rdata2FieldRdblock22Shift = 0
	RegisterBlk2rdata2FieldRdblock22Mask  = 0xffffffff
)

func (r *RegisterBlk2rdata2Type) GetRdblock22() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlk2rdata2FieldRdblock22Mask) >> RegisterBlk2rdata2FieldRdblock22Shift)
}

type RegisterBlk2rdata3Type uint32

func (r *RegisterBlk2rdata3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk2rdata3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk2rdata3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk2rdata3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk2rdata3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk2rdata3FieldRdblock23Shift = 0
	RegisterBlk2rdata3FieldRdblock23Mask  = 0xffffffff
)

func (r *RegisterBlk2rdata3Type) GetRdblock23() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlk2rdata3FieldRdblock23Mask) >> RegisterBlk2rdata3FieldRdblock23Shift)
}

type RegisterBlk2rdata4Type uint32

func (r *RegisterBlk2rdata4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk2rdata4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk2rdata4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk2rdata4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk2rdata4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk2rdata4FieldRdblock24Shift = 0
	RegisterBlk2rdata4FieldRdblock24Mask  = 0xffffffff
)

func (r *RegisterBlk2rdata4Type) GetRdblock24() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlk2rdata4FieldRdblock24Mask) >> RegisterBlk2rdata4FieldRdblock24Shift)
}

type RegisterBlk2rdata5Type uint32

func (r *RegisterBlk2rdata5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk2rdata5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk2rdata5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk2rdata5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk2rdata5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk2rdata5FieldRdblock25Shift = 0
	RegisterBlk2rdata5FieldRdblock25Mask  = 0xffffffff
)

func (r *RegisterBlk2rdata5Type) GetRdblock25() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlk2rdata5FieldRdblock25Mask) >> RegisterBlk2rdata5FieldRdblock25Shift)
}

type RegisterBlk2rdata6Type uint32

func (r *RegisterBlk2rdata6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk2rdata6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk2rdata6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk2rdata6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk2rdata6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk2rdata6FieldRdblock26Shift = 0
	RegisterBlk2rdata6FieldRdblock26Mask  = 0xffffffff
)

func (r *RegisterBlk2rdata6Type) GetRdblock26() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlk2rdata6FieldRdblock26Mask) >> RegisterBlk2rdata6FieldRdblock26Shift)
}

type RegisterBlk2rdata7Type uint32

func (r *RegisterBlk2rdata7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk2rdata7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk2rdata7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk2rdata7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk2rdata7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk2rdata7FieldRdblock27Shift = 0
	RegisterBlk2rdata7FieldRdblock27Mask  = 0xffffffff
)

func (r *RegisterBlk2rdata7Type) GetRdblock27() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlk2rdata7FieldRdblock27Mask) >> RegisterBlk2rdata7FieldRdblock27Shift)
}

type RegisterBlk3rdata0Type uint32

func (r *RegisterBlk3rdata0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk3rdata0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk3rdata0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk3rdata0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk3rdata0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk3rdata0FieldRdcustommaccrcShift = 0
	RegisterBlk3rdata0FieldRdcustommaccrcMask  = 0xff
)

func (r *RegisterBlk3rdata0Type) GetRdcustommaccrc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBlk3rdata0FieldRdcustommaccrcMask) >> RegisterBlk3rdata0FieldRdcustommaccrcShift)
}

const (
	RegisterBlk3rdata0FieldRdcustommacShift = 8
	RegisterBlk3rdata0FieldRdcustommacMask  = 0xffffff00
)

func (r *RegisterBlk3rdata0Type) GetRdcustommac() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlk3rdata0FieldRdcustommacMask) >> RegisterBlk3rdata0FieldRdcustommacShift)
}

type RegisterBlk3rdata1Type uint32

func (r *RegisterBlk3rdata1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk3rdata1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk3rdata1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk3rdata1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk3rdata1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk3rdata1FieldRdcustommac1Shift = 0
	RegisterBlk3rdata1FieldRdcustommac1Mask  = 0xffffff
)

func (r *RegisterBlk3rdata1Type) GetRdcustommac1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlk3rdata1FieldRdcustommac1Mask) >> RegisterBlk3rdata1FieldRdcustommac1Shift)
}

const (
	RegisterBlk3rdata1FieldReserved356Shift = 24
	RegisterBlk3rdata1FieldReserved356Mask  = 0xff000000
)

func (r *RegisterBlk3rdata1Type) GetReserved356() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBlk3rdata1FieldReserved356Mask) >> RegisterBlk3rdata1FieldReserved356Shift)
}

type RegisterBlk3rdata2Type uint32

func (r *RegisterBlk3rdata2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk3rdata2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk3rdata2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk3rdata2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk3rdata2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk3rdata2FieldRdblk3reserved2Shift = 0
	RegisterBlk3rdata2FieldRdblk3reserved2Mask  = 0xffffffff
)

func (r *RegisterBlk3rdata2Type) GetRdblk3reserved2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlk3rdata2FieldRdblk3reserved2Mask) >> RegisterBlk3rdata2FieldRdblk3reserved2Shift)
}

type RegisterBlk3rdata3Type uint32

func (r *RegisterBlk3rdata3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk3rdata3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk3rdata3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk3rdata3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk3rdata3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk3rdata3FieldRdadc1tplowShift = 0
	RegisterBlk3rdata3FieldRdadc1tplowMask  = 0x7f
)

func (r *RegisterBlk3rdata3Type) GetRdadc1tplow() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBlk3rdata3FieldRdadc1tplowMask) >> RegisterBlk3rdata3FieldRdadc1tplowShift)
}

func (r *RegisterBlk3rdata3Type) SetRdadc1tplow(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlk3rdata3FieldRdadc1tplowMask)|(uint32(value)<<RegisterBlk3rdata3FieldRdadc1tplowShift))
}

const (
	RegisterBlk3rdata3FieldRdadc1tphighShift = 7
	RegisterBlk3rdata3FieldRdadc1tphighMask  = 0xff80
)

func (r *RegisterBlk3rdata3Type) GetRdadc1tphigh() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBlk3rdata3FieldRdadc1tphighMask) >> RegisterBlk3rdata3FieldRdadc1tphighShift)
}

func (r *RegisterBlk3rdata3Type) SetRdadc1tphigh(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlk3rdata3FieldRdadc1tphighMask)|(uint32(value)<<RegisterBlk3rdata3FieldRdadc1tphighShift))
}

const (
	RegisterBlk3rdata3FieldRdadc2tplowShift = 16
	RegisterBlk3rdata3FieldRdadc2tplowMask  = 0x7f0000
)

func (r *RegisterBlk3rdata3Type) GetRdadc2tplow() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBlk3rdata3FieldRdadc2tplowMask) >> RegisterBlk3rdata3FieldRdadc2tplowShift)
}

func (r *RegisterBlk3rdata3Type) SetRdadc2tplow(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlk3rdata3FieldRdadc2tplowMask)|(uint32(value)<<RegisterBlk3rdata3FieldRdadc2tplowShift))
}

const (
	RegisterBlk3rdata3FieldRdadc2tphighShift = 23
	RegisterBlk3rdata3FieldRdadc2tphighMask  = 0xff800000
)

func (r *RegisterBlk3rdata3Type) GetRdadc2tphigh() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBlk3rdata3FieldRdadc2tphighMask) >> RegisterBlk3rdata3FieldRdadc2tphighShift)
}

func (r *RegisterBlk3rdata3Type) SetRdadc2tphigh(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlk3rdata3FieldRdadc2tphighMask)|(uint32(value)<<RegisterBlk3rdata3FieldRdadc2tphighShift))
}

type RegisterBlk3rdata4Type uint32

func (r *RegisterBlk3rdata4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk3rdata4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk3rdata4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk3rdata4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk3rdata4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk3rdata4FieldRdsecureversionShift = 0
	RegisterBlk3rdata4FieldRdsecureversionMask  = 0xffffffff
)

func (r *RegisterBlk3rdata4Type) GetRdsecureversion() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlk3rdata4FieldRdsecureversionMask) >> RegisterBlk3rdata4FieldRdsecureversionShift)
}

type RegisterBlk3rdata5Type uint32

func (r *RegisterBlk3rdata5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk3rdata5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk3rdata5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk3rdata5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk3rdata5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk3rdata5FieldReserved3160Shift = 0
	RegisterBlk3rdata5FieldReserved3160Mask  = 0xffffff
)

func (r *RegisterBlk3rdata5Type) GetReserved3160() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlk3rdata5FieldReserved3160Mask) >> RegisterBlk3rdata5FieldReserved3160Shift)
}

const (
	RegisterBlk3rdata5FieldRdmacversionShift = 24
	RegisterBlk3rdata5FieldRdmacversionMask  = 0xff000000
)

func (r *RegisterBlk3rdata5Type) GetRdmacversion() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBlk3rdata5FieldRdmacversionMask) >> RegisterBlk3rdata5FieldRdmacversionShift)
}

type RegisterBlk3rdata6Type uint32

func (r *RegisterBlk3rdata6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk3rdata6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk3rdata6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk3rdata6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk3rdata6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk3rdata6FieldRdblk3reserved6Shift = 0
	RegisterBlk3rdata6FieldRdblk3reserved6Mask  = 0xffffffff
)

func (r *RegisterBlk3rdata6Type) GetRdblk3reserved6() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlk3rdata6FieldRdblk3reserved6Mask) >> RegisterBlk3rdata6FieldRdblk3reserved6Shift)
}

type RegisterBlk3rdata7Type uint32

func (r *RegisterBlk3rdata7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk3rdata7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk3rdata7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk3rdata7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk3rdata7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk3rdata7FieldRdblk3reserved7Shift = 0
	RegisterBlk3rdata7FieldRdblk3reserved7Mask  = 0xffffffff
)

func (r *RegisterBlk3rdata7Type) GetRdblk3reserved7() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlk3rdata7FieldRdblk3reserved7Mask) >> RegisterBlk3rdata7FieldRdblk3reserved7Shift)
}

type RegisterBlk1wdata0Type uint32

func (r *RegisterBlk1wdata0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk1wdata0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk1wdata0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk1wdata0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk1wdata0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk1wdata0FieldBlk1din0Shift = 0
	RegisterBlk1wdata0FieldBlk1din0Mask  = 0xffffffff
)

func (r *RegisterBlk1wdata0Type) GetBlk1din0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlk1wdata0FieldBlk1din0Mask) >> RegisterBlk1wdata0FieldBlk1din0Shift)
}

func (r *RegisterBlk1wdata0Type) SetBlk1din0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlk1wdata0FieldBlk1din0Mask)|(uint32(value)<<RegisterBlk1wdata0FieldBlk1din0Shift))
}

type RegisterBlk1wdata1Type uint32

func (r *RegisterBlk1wdata1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk1wdata1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk1wdata1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk1wdata1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk1wdata1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk1wdata1FieldBlk1din1Shift = 0
	RegisterBlk1wdata1FieldBlk1din1Mask  = 0xffffffff
)

func (r *RegisterBlk1wdata1Type) GetBlk1din1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlk1wdata1FieldBlk1din1Mask) >> RegisterBlk1wdata1FieldBlk1din1Shift)
}

func (r *RegisterBlk1wdata1Type) SetBlk1din1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlk1wdata1FieldBlk1din1Mask)|(uint32(value)<<RegisterBlk1wdata1FieldBlk1din1Shift))
}

type RegisterBlk1wdata2Type uint32

func (r *RegisterBlk1wdata2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk1wdata2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk1wdata2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk1wdata2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk1wdata2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk1wdata2FieldBlk1din2Shift = 0
	RegisterBlk1wdata2FieldBlk1din2Mask  = 0xffffffff
)

func (r *RegisterBlk1wdata2Type) GetBlk1din2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlk1wdata2FieldBlk1din2Mask) >> RegisterBlk1wdata2FieldBlk1din2Shift)
}

func (r *RegisterBlk1wdata2Type) SetBlk1din2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlk1wdata2FieldBlk1din2Mask)|(uint32(value)<<RegisterBlk1wdata2FieldBlk1din2Shift))
}

type RegisterBlk1wdata3Type uint32

func (r *RegisterBlk1wdata3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk1wdata3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk1wdata3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk1wdata3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk1wdata3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk1wdata3FieldBlk1din3Shift = 0
	RegisterBlk1wdata3FieldBlk1din3Mask  = 0xffffffff
)

func (r *RegisterBlk1wdata3Type) GetBlk1din3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlk1wdata3FieldBlk1din3Mask) >> RegisterBlk1wdata3FieldBlk1din3Shift)
}

func (r *RegisterBlk1wdata3Type) SetBlk1din3(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlk1wdata3FieldBlk1din3Mask)|(uint32(value)<<RegisterBlk1wdata3FieldBlk1din3Shift))
}

type RegisterBlk1wdata4Type uint32

func (r *RegisterBlk1wdata4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk1wdata4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk1wdata4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk1wdata4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk1wdata4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk1wdata4FieldBlk1din4Shift = 0
	RegisterBlk1wdata4FieldBlk1din4Mask  = 0xffffffff
)

func (r *RegisterBlk1wdata4Type) GetBlk1din4() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlk1wdata4FieldBlk1din4Mask) >> RegisterBlk1wdata4FieldBlk1din4Shift)
}

func (r *RegisterBlk1wdata4Type) SetBlk1din4(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlk1wdata4FieldBlk1din4Mask)|(uint32(value)<<RegisterBlk1wdata4FieldBlk1din4Shift))
}

type RegisterBlk1wdata5Type uint32

func (r *RegisterBlk1wdata5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk1wdata5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk1wdata5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk1wdata5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk1wdata5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk1wdata5FieldBlk1din5Shift = 0
	RegisterBlk1wdata5FieldBlk1din5Mask  = 0xffffffff
)

func (r *RegisterBlk1wdata5Type) GetBlk1din5() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlk1wdata5FieldBlk1din5Mask) >> RegisterBlk1wdata5FieldBlk1din5Shift)
}

func (r *RegisterBlk1wdata5Type) SetBlk1din5(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlk1wdata5FieldBlk1din5Mask)|(uint32(value)<<RegisterBlk1wdata5FieldBlk1din5Shift))
}

type RegisterBlk1wdata6Type uint32

func (r *RegisterBlk1wdata6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk1wdata6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk1wdata6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk1wdata6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk1wdata6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk1wdata6FieldBlk1din6Shift = 0
	RegisterBlk1wdata6FieldBlk1din6Mask  = 0xffffffff
)

func (r *RegisterBlk1wdata6Type) GetBlk1din6() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlk1wdata6FieldBlk1din6Mask) >> RegisterBlk1wdata6FieldBlk1din6Shift)
}

func (r *RegisterBlk1wdata6Type) SetBlk1din6(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlk1wdata6FieldBlk1din6Mask)|(uint32(value)<<RegisterBlk1wdata6FieldBlk1din6Shift))
}

type RegisterBlk1wdata7Type uint32

func (r *RegisterBlk1wdata7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk1wdata7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk1wdata7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk1wdata7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk1wdata7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk1wdata7FieldBlk1din7Shift = 0
	RegisterBlk1wdata7FieldBlk1din7Mask  = 0xffffffff
)

func (r *RegisterBlk1wdata7Type) GetBlk1din7() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlk1wdata7FieldBlk1din7Mask) >> RegisterBlk1wdata7FieldBlk1din7Shift)
}

func (r *RegisterBlk1wdata7Type) SetBlk1din7(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlk1wdata7FieldBlk1din7Mask)|(uint32(value)<<RegisterBlk1wdata7FieldBlk1din7Shift))
}

type RegisterBlk2wdata0Type uint32

func (r *RegisterBlk2wdata0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk2wdata0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk2wdata0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk2wdata0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk2wdata0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk2wdata0FieldBlk2din0Shift = 0
	RegisterBlk2wdata0FieldBlk2din0Mask  = 0xffffffff
)

func (r *RegisterBlk2wdata0Type) GetBlk2din0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlk2wdata0FieldBlk2din0Mask) >> RegisterBlk2wdata0FieldBlk2din0Shift)
}

func (r *RegisterBlk2wdata0Type) SetBlk2din0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlk2wdata0FieldBlk2din0Mask)|(uint32(value)<<RegisterBlk2wdata0FieldBlk2din0Shift))
}

type RegisterBlk2wdata1Type uint32

func (r *RegisterBlk2wdata1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk2wdata1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk2wdata1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk2wdata1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk2wdata1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk2wdata1FieldBlk2din1Shift = 0
	RegisterBlk2wdata1FieldBlk2din1Mask  = 0xffffffff
)

func (r *RegisterBlk2wdata1Type) GetBlk2din1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlk2wdata1FieldBlk2din1Mask) >> RegisterBlk2wdata1FieldBlk2din1Shift)
}

func (r *RegisterBlk2wdata1Type) SetBlk2din1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlk2wdata1FieldBlk2din1Mask)|(uint32(value)<<RegisterBlk2wdata1FieldBlk2din1Shift))
}

type RegisterBlk2wdata2Type uint32

func (r *RegisterBlk2wdata2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk2wdata2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk2wdata2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk2wdata2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk2wdata2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk2wdata2FieldBlk2din2Shift = 0
	RegisterBlk2wdata2FieldBlk2din2Mask  = 0xffffffff
)

func (r *RegisterBlk2wdata2Type) GetBlk2din2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlk2wdata2FieldBlk2din2Mask) >> RegisterBlk2wdata2FieldBlk2din2Shift)
}

func (r *RegisterBlk2wdata2Type) SetBlk2din2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlk2wdata2FieldBlk2din2Mask)|(uint32(value)<<RegisterBlk2wdata2FieldBlk2din2Shift))
}

type RegisterBlk2wdata3Type uint32

func (r *RegisterBlk2wdata3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk2wdata3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk2wdata3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk2wdata3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk2wdata3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk2wdata3FieldBlk2din3Shift = 0
	RegisterBlk2wdata3FieldBlk2din3Mask  = 0xffffffff
)

func (r *RegisterBlk2wdata3Type) GetBlk2din3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlk2wdata3FieldBlk2din3Mask) >> RegisterBlk2wdata3FieldBlk2din3Shift)
}

func (r *RegisterBlk2wdata3Type) SetBlk2din3(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlk2wdata3FieldBlk2din3Mask)|(uint32(value)<<RegisterBlk2wdata3FieldBlk2din3Shift))
}

type RegisterBlk2wdata4Type uint32

func (r *RegisterBlk2wdata4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk2wdata4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk2wdata4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk2wdata4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk2wdata4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk2wdata4FieldBlk2din4Shift = 0
	RegisterBlk2wdata4FieldBlk2din4Mask  = 0xffffffff
)

func (r *RegisterBlk2wdata4Type) GetBlk2din4() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlk2wdata4FieldBlk2din4Mask) >> RegisterBlk2wdata4FieldBlk2din4Shift)
}

func (r *RegisterBlk2wdata4Type) SetBlk2din4(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlk2wdata4FieldBlk2din4Mask)|(uint32(value)<<RegisterBlk2wdata4FieldBlk2din4Shift))
}

type RegisterBlk2wdata5Type uint32

func (r *RegisterBlk2wdata5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk2wdata5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk2wdata5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk2wdata5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk2wdata5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk2wdata5FieldBlk2din5Shift = 0
	RegisterBlk2wdata5FieldBlk2din5Mask  = 0xffffffff
)

func (r *RegisterBlk2wdata5Type) GetBlk2din5() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlk2wdata5FieldBlk2din5Mask) >> RegisterBlk2wdata5FieldBlk2din5Shift)
}

func (r *RegisterBlk2wdata5Type) SetBlk2din5(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlk2wdata5FieldBlk2din5Mask)|(uint32(value)<<RegisterBlk2wdata5FieldBlk2din5Shift))
}

type RegisterBlk2wdata6Type uint32

func (r *RegisterBlk2wdata6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk2wdata6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk2wdata6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk2wdata6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk2wdata6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk2wdata6FieldBlk2din6Shift = 0
	RegisterBlk2wdata6FieldBlk2din6Mask  = 0xffffffff
)

func (r *RegisterBlk2wdata6Type) GetBlk2din6() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlk2wdata6FieldBlk2din6Mask) >> RegisterBlk2wdata6FieldBlk2din6Shift)
}

func (r *RegisterBlk2wdata6Type) SetBlk2din6(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlk2wdata6FieldBlk2din6Mask)|(uint32(value)<<RegisterBlk2wdata6FieldBlk2din6Shift))
}

type RegisterBlk2wdata7Type uint32

func (r *RegisterBlk2wdata7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk2wdata7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk2wdata7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk2wdata7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk2wdata7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk2wdata7FieldBlk2din7Shift = 0
	RegisterBlk2wdata7FieldBlk2din7Mask  = 0xffffffff
)

func (r *RegisterBlk2wdata7Type) GetBlk2din7() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlk2wdata7FieldBlk2din7Mask) >> RegisterBlk2wdata7FieldBlk2din7Shift)
}

func (r *RegisterBlk2wdata7Type) SetBlk2din7(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlk2wdata7FieldBlk2din7Mask)|(uint32(value)<<RegisterBlk2wdata7FieldBlk2din7Shift))
}

type RegisterBlk3wdata0Type uint32

func (r *RegisterBlk3wdata0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk3wdata0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk3wdata0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk3wdata0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk3wdata0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk3wdata0FieldBlk3din0Shift = 0
	RegisterBlk3wdata0FieldBlk3din0Mask  = 0xffffffff
)

func (r *RegisterBlk3wdata0Type) GetBlk3din0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlk3wdata0FieldBlk3din0Mask) >> RegisterBlk3wdata0FieldBlk3din0Shift)
}

func (r *RegisterBlk3wdata0Type) SetBlk3din0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlk3wdata0FieldBlk3din0Mask)|(uint32(value)<<RegisterBlk3wdata0FieldBlk3din0Shift))
}

type RegisterBlk3wdata1Type uint32

func (r *RegisterBlk3wdata1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk3wdata1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk3wdata1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk3wdata1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk3wdata1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk3wdata1FieldBlk3din1Shift = 0
	RegisterBlk3wdata1FieldBlk3din1Mask  = 0xffffffff
)

func (r *RegisterBlk3wdata1Type) GetBlk3din1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlk3wdata1FieldBlk3din1Mask) >> RegisterBlk3wdata1FieldBlk3din1Shift)
}

func (r *RegisterBlk3wdata1Type) SetBlk3din1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlk3wdata1FieldBlk3din1Mask)|(uint32(value)<<RegisterBlk3wdata1FieldBlk3din1Shift))
}

type RegisterBlk3wdata2Type uint32

func (r *RegisterBlk3wdata2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk3wdata2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk3wdata2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk3wdata2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk3wdata2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk3wdata2FieldBlk3din2Shift = 0
	RegisterBlk3wdata2FieldBlk3din2Mask  = 0xffffffff
)

func (r *RegisterBlk3wdata2Type) GetBlk3din2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlk3wdata2FieldBlk3din2Mask) >> RegisterBlk3wdata2FieldBlk3din2Shift)
}

func (r *RegisterBlk3wdata2Type) SetBlk3din2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlk3wdata2FieldBlk3din2Mask)|(uint32(value)<<RegisterBlk3wdata2FieldBlk3din2Shift))
}

type RegisterBlk3wdata3Type uint32

func (r *RegisterBlk3wdata3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk3wdata3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk3wdata3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk3wdata3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk3wdata3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk3wdata3FieldAdc1tplowShift = 0
	RegisterBlk3wdata3FieldAdc1tplowMask  = 0x7f
)

func (r *RegisterBlk3wdata3Type) GetAdc1tplow() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBlk3wdata3FieldAdc1tplowMask) >> RegisterBlk3wdata3FieldAdc1tplowShift)
}

func (r *RegisterBlk3wdata3Type) SetAdc1tplow(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlk3wdata3FieldAdc1tplowMask)|(uint32(value)<<RegisterBlk3wdata3FieldAdc1tplowShift))
}

const (
	RegisterBlk3wdata3FieldAdc1tphighShift = 7
	RegisterBlk3wdata3FieldAdc1tphighMask  = 0xff80
)

func (r *RegisterBlk3wdata3Type) GetAdc1tphigh() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBlk3wdata3FieldAdc1tphighMask) >> RegisterBlk3wdata3FieldAdc1tphighShift)
}

func (r *RegisterBlk3wdata3Type) SetAdc1tphigh(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlk3wdata3FieldAdc1tphighMask)|(uint32(value)<<RegisterBlk3wdata3FieldAdc1tphighShift))
}

const (
	RegisterBlk3wdata3FieldAdc2tplowShift = 16
	RegisterBlk3wdata3FieldAdc2tplowMask  = 0x7f0000
)

func (r *RegisterBlk3wdata3Type) GetAdc2tplow() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBlk3wdata3FieldAdc2tplowMask) >> RegisterBlk3wdata3FieldAdc2tplowShift)
}

func (r *RegisterBlk3wdata3Type) SetAdc2tplow(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlk3wdata3FieldAdc2tplowMask)|(uint32(value)<<RegisterBlk3wdata3FieldAdc2tplowShift))
}

const (
	RegisterBlk3wdata3FieldAdc2tphighShift = 23
	RegisterBlk3wdata3FieldAdc2tphighMask  = 0xff800000
)

func (r *RegisterBlk3wdata3Type) GetAdc2tphigh() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBlk3wdata3FieldAdc2tphighMask) >> RegisterBlk3wdata3FieldAdc2tphighShift)
}

func (r *RegisterBlk3wdata3Type) SetAdc2tphigh(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlk3wdata3FieldAdc2tphighMask)|(uint32(value)<<RegisterBlk3wdata3FieldAdc2tphighShift))
}

type RegisterBlk3wdata4Type uint32

func (r *RegisterBlk3wdata4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk3wdata4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk3wdata4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk3wdata4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk3wdata4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk3wdata4FieldSecureversionShift = 0
	RegisterBlk3wdata4FieldSecureversionMask  = 0xffffffff
)

func (r *RegisterBlk3wdata4Type) GetSecureversion() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlk3wdata4FieldSecureversionMask) >> RegisterBlk3wdata4FieldSecureversionShift)
}

type RegisterBlk3wdata5Type uint32

func (r *RegisterBlk3wdata5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk3wdata5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk3wdata5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk3wdata5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk3wdata5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk3wdata5FieldBlk3din5Shift = 0
	RegisterBlk3wdata5FieldBlk3din5Mask  = 0xffffffff
)

func (r *RegisterBlk3wdata5Type) GetBlk3din5() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlk3wdata5FieldBlk3din5Mask) >> RegisterBlk3wdata5FieldBlk3din5Shift)
}

func (r *RegisterBlk3wdata5Type) SetBlk3din5(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlk3wdata5FieldBlk3din5Mask)|(uint32(value)<<RegisterBlk3wdata5FieldBlk3din5Shift))
}

type RegisterBlk3wdata6Type uint32

func (r *RegisterBlk3wdata6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk3wdata6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk3wdata6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk3wdata6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk3wdata6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk3wdata6FieldBlk3din6Shift = 0
	RegisterBlk3wdata6FieldBlk3din6Mask  = 0xffffffff
)

func (r *RegisterBlk3wdata6Type) GetBlk3din6() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlk3wdata6FieldBlk3din6Mask) >> RegisterBlk3wdata6FieldBlk3din6Shift)
}

func (r *RegisterBlk3wdata6Type) SetBlk3din6(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlk3wdata6FieldBlk3din6Mask)|(uint32(value)<<RegisterBlk3wdata6FieldBlk3din6Shift))
}

type RegisterBlk3wdata7Type uint32

func (r *RegisterBlk3wdata7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlk3wdata7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlk3wdata7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlk3wdata7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlk3wdata7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBlk3wdata7FieldBlk3din7Shift = 0
	RegisterBlk3wdata7FieldBlk3din7Mask  = 0xffffffff
)

func (r *RegisterBlk3wdata7Type) GetBlk3din7() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBlk3wdata7FieldBlk3din7Mask) >> RegisterBlk3wdata7FieldBlk3din7Shift)
}

func (r *RegisterBlk3wdata7Type) SetBlk3din7(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlk3wdata7FieldBlk3din7Mask)|(uint32(value)<<RegisterBlk3wdata7FieldBlk3din7Shift))
}

type RegisterClkType uint32

func (r *RegisterClkType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClkType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClkType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClkType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClkType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClkFieldSel0Shift = 0
	RegisterClkFieldSel0Mask  = 0xff
)

func (r *RegisterClkType) GetSel0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkFieldSel0Mask) >> RegisterClkFieldSel0Shift)
}

func (r *RegisterClkType) SetSel0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkFieldSel0Mask)|(uint32(value)<<RegisterClkFieldSel0Shift))
}

const (
	RegisterClkFieldSel1Shift = 8
	RegisterClkFieldSel1Mask  = 0xff00
)

func (r *RegisterClkType) GetSel1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkFieldSel1Mask) >> RegisterClkFieldSel1Shift)
}

func (r *RegisterClkType) SetSel1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkFieldSel1Mask)|(uint32(value)<<RegisterClkFieldSel1Shift))
}

const (
	RegisterClkFieldEnShift = 16
	RegisterClkFieldEnMask  = 0x10000
)

func (r *RegisterClkType) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkFieldEnMask) != 0
}

func (r *RegisterClkType) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkFieldEnMask)
	}
}

type RegisterConfType uint32

func (r *RegisterConfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterConfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterConfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterConfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterConfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterConfFieldOpcodeShift = 0
	RegisterConfFieldOpcodeMask  = 0xffff
)

func (r *RegisterConfType) GetOpcode() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldOpcodeMask) >> RegisterConfFieldOpcodeShift)
}

func (r *RegisterConfType) SetOpcode(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldOpcodeMask)|(uint32(value)<<RegisterConfFieldOpcodeShift))
}

const (
	RegisterConfFieldForcenowrrddisShift = 16
	RegisterConfFieldForcenowrrddisMask  = 0x10000
)

func (r *RegisterConfType) GetForcenowrrddis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldForcenowrrddisMask) != 0
}

func (r *RegisterConfType) SetForcenowrrddis(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldForcenowrrddisMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldForcenowrrddisMask)
	}
}

type RegisterStatusType uint32

func (r *RegisterStatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStatusFieldDebugShift = 0
	RegisterStatusFieldDebugMask  = 0xffffffff
)

func (r *RegisterStatusType) GetDebug() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldDebugMask) >> RegisterStatusFieldDebugShift)
}

type RegisterCmdType uint32

func (r *RegisterCmdType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCmdType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCmdType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCmdType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCmdType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCmdFieldReadcmdShift = 0
	RegisterCmdFieldReadcmdMask  = 0x1
)

func (r *RegisterCmdType) GetReadcmd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmdFieldReadcmdMask) != 0
}

func (r *RegisterCmdType) SetReadcmd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCmdFieldReadcmdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCmdFieldReadcmdMask)
	}
}

const (
	RegisterCmdFieldPgmcmdShift = 1
	RegisterCmdFieldPgmcmdMask  = 0x2
)

func (r *RegisterCmdType) GetPgmcmd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmdFieldPgmcmdMask) != 0
}

func (r *RegisterCmdType) SetPgmcmd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCmdFieldPgmcmdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCmdFieldPgmcmdMask)
	}
}

type RegisterIntrawType uint32

func (r *RegisterIntrawType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntrawType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntrawType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntrawType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntrawType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntrawFieldReaddoneintrawShift = 0
	RegisterIntrawFieldReaddoneintrawMask  = 0x1
)

func (r *RegisterIntrawType) GetReaddoneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldReaddoneintrawMask) != 0
}

const (
	RegisterIntrawFieldPgmdoneintrawShift = 1
	RegisterIntrawFieldPgmdoneintrawMask  = 0x2
)

func (r *RegisterIntrawType) GetPgmdoneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldPgmdoneintrawMask) != 0
}

type RegisterIntstType uint32

func (r *RegisterIntstType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntstType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntstType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntstType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntstType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntstFieldReaddoneintstShift = 0
	RegisterIntstFieldReaddoneintstMask  = 0x1
)

func (r *RegisterIntstType) GetReaddoneintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldReaddoneintstMask) != 0
}

const (
	RegisterIntstFieldPgmdoneintstShift = 1
	RegisterIntstFieldPgmdoneintstMask  = 0x2
)

func (r *RegisterIntstType) GetPgmdoneintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldPgmdoneintstMask) != 0
}

type RegisterIntenaType uint32

func (r *RegisterIntenaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntenaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntenaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntenaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntenaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntenaFieldReaddoneintenaShift = 0
	RegisterIntenaFieldReaddoneintenaMask  = 0x1
)

func (r *RegisterIntenaType) GetReaddoneintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldReaddoneintenaMask) != 0
}

func (r *RegisterIntenaType) SetReaddoneintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldReaddoneintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldReaddoneintenaMask)
	}
}

const (
	RegisterIntenaFieldPgmdoneintenaShift = 1
	RegisterIntenaFieldPgmdoneintenaMask  = 0x2
)

func (r *RegisterIntenaType) GetPgmdoneintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldPgmdoneintenaMask) != 0
}

func (r *RegisterIntenaType) SetPgmdoneintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldPgmdoneintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldPgmdoneintenaMask)
	}
}

type RegisterIntclrType uint32

func (r *RegisterIntclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntclrFieldReaddoneintclrShift = 0
	RegisterIntclrFieldReaddoneintclrMask  = 0x1
)

func (r *RegisterIntclrType) SetReaddoneintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldReaddoneintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldReaddoneintclrMask)
	}
}

const (
	RegisterIntclrFieldPgmdoneintclrShift = 1
	RegisterIntclrFieldPgmdoneintclrMask  = 0x2
)

func (r *RegisterIntclrType) SetPgmdoneintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldPgmdoneintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldPgmdoneintclrMask)
	}
}

type RegisterDacconfType uint32

func (r *RegisterDacconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDacconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDacconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDacconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDacconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDacconfFieldDacclkdivShift = 0
	RegisterDacconfFieldDacclkdivMask  = 0xff
)

func (r *RegisterDacconfType) GetDacclkdiv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDacconfFieldDacclkdivMask) >> RegisterDacconfFieldDacclkdivShift)
}

func (r *RegisterDacconfType) SetDacclkdiv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDacconfFieldDacclkdivMask)|(uint32(value)<<RegisterDacconfFieldDacclkdivShift))
}

const (
	RegisterDacconfFieldDacclkpadselShift = 8
	RegisterDacconfFieldDacclkpadselMask  = 0x100
)

func (r *RegisterDacconfType) GetDacclkpadsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDacconfFieldDacclkpadselMask) != 0
}

func (r *RegisterDacconfType) SetDacclkpadsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDacconfFieldDacclkpadselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDacconfFieldDacclkpadselMask)
	}
}

type RegisterDecstatusType uint32

func (r *RegisterDecstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDecstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDecstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDecstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDecstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDecstatusFieldDecwarningsShift = 0
	RegisterDecstatusFieldDecwarningsMask  = 0xfff
)

func (r *RegisterDecstatusType) GetDecwarnings() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDecstatusFieldDecwarningsMask) >> RegisterDecstatusFieldDecwarningsShift)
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
	RegisterDateFieldDateShift = 0
	RegisterDateFieldDateMask  = 0xffffffff
)

func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}

func (r *RegisterDateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldDateMask)|(uint32(value)<<RegisterDateFieldDateShift))
}
