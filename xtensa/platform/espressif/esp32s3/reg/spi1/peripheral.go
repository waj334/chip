//go:build xtensa && lx7 && atomics && (esp32s3 || esp32s3qemu)

package spi1

import (
	"unsafe"
	"volatile"
)

var (
	Spi1 = (*_spi1)(unsafe.Pointer(uintptr(0x60002000)))
)

type _spi1 struct {
	Cmd            RegisterCmdType
	Addr           RegisterAddrType
	Ctrl           RegisterCtrlType
	Ctrl1          RegisterCtrl1Type
	Ctrl2          RegisterCtrl2Type
	Clock          RegisterClockType
	User           RegisterUserType
	User1          RegisterUser1Type
	User2          RegisterUser2Type
	Mosidlen       RegisterMosidlenType
	Misodlen       RegisterMisodlenType
	Rdstatus       RegisterRdstatusType
	Extaddr        RegisterExtaddrType
	Misc           RegisterMiscType
	Txcrc          RegisterTxcrcType
	Cachefctrl     RegisterCachefctrlType
	_              [20]byte
	Fsm            RegisterFsmType
	W0             RegisterW0Type
	W1             RegisterW1Type
	W2             RegisterW2Type
	W3             RegisterW3Type
	W4             RegisterW4Type
	W5             RegisterW5Type
	W6             RegisterW6Type
	W7             RegisterW7Type
	W8             RegisterW8Type
	W9             RegisterW9Type
	W10            RegisterW10Type
	W11            RegisterW11Type
	W12            RegisterW12Type
	W13            RegisterW13Type
	W14            RegisterW14Type
	W15            RegisterW15Type
	Flashwaitictrl RegisterFlashwaitictrlType
	Flashsuscmd    RegisterFlashsuscmdType
	Flashsusctrl   RegisterFlashsusctrlType
	Susstatus      RegisterSusstatusType
	Timingcali     RegisterTimingcaliType
	_              [52]byte
	Ddr            RegisterDdrType
	_              [4]byte
	Clockgate      RegisterClockgateType
	_              [4]byte
	Intena         RegisterIntenaType
	Intclr         RegisterIntclrType
	Intraw         RegisterIntrawType
	Intst          RegisterIntstType
	_              [764]byte
	Date           RegisterDateType
}

// RegisterCmdType SPI1 memory command register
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
	RegisterCmdFieldFlashpeShift = 17
	RegisterCmdFieldFlashpeMask  = 0x20000
)

// GetFlashpe In user mode, it is set to indicate that program/erase operation will be triggered. The bit is combined with SPI_MEM_USR bit. The bit will be cleared once the operation done.1: enable 0: disable.
func (r *RegisterCmdType) GetFlashpe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmdFieldFlashpeMask) != 0
}

// SetFlashpe In user mode, it is set to indicate that program/erase operation will be triggered. The bit is combined with SPI_MEM_USR bit. The bit will be cleared once the operation done.1: enable 0: disable.
func (r *RegisterCmdType) SetFlashpe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCmdFieldFlashpeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCmdFieldFlashpeMask)
	}
}

const (
	RegisterCmdFieldUsrShift = 18
	RegisterCmdFieldUsrMask  = 0x40000
)

// GetUsr User define command enable. An operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable.
func (r *RegisterCmdType) GetUsr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmdFieldUsrMask) != 0
}

// SetUsr User define command enable. An operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable.
func (r *RegisterCmdType) SetUsr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCmdFieldUsrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCmdFieldUsrMask)
	}
}

const (
	RegisterCmdFieldFlashhpmShift = 19
	RegisterCmdFieldFlashhpmMask  = 0x80000
)

// GetFlashhpm Drive Flash into high performance mode. The bit will be cleared once the operation done.1: enable 0: disable.
func (r *RegisterCmdType) GetFlashhpm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmdFieldFlashhpmMask) != 0
}

// SetFlashhpm Drive Flash into high performance mode. The bit will be cleared once the operation done.1: enable 0: disable.
func (r *RegisterCmdType) SetFlashhpm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCmdFieldFlashhpmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCmdFieldFlashhpmMask)
	}
}

const (
	RegisterCmdFieldFlashresShift = 20
	RegisterCmdFieldFlashresMask  = 0x100000
)

// GetFlashres This bit combined with SPI_MEM_RESANDRES bit releases Flash from the power-down state or high performance mode and obtains the devices ID. The bit will be cleared once the operation done.1: enable 0: disable.
func (r *RegisterCmdType) GetFlashres() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmdFieldFlashresMask) != 0
}

// SetFlashres This bit combined with SPI_MEM_RESANDRES bit releases Flash from the power-down state or high performance mode and obtains the devices ID. The bit will be cleared once the operation done.1: enable 0: disable.
func (r *RegisterCmdType) SetFlashres(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCmdFieldFlashresMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCmdFieldFlashresMask)
	}
}

const (
	RegisterCmdFieldFlashdpShift = 21
	RegisterCmdFieldFlashdpMask  = 0x200000
)

// GetFlashdp Drive Flash into power down. An operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable.
func (r *RegisterCmdType) GetFlashdp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmdFieldFlashdpMask) != 0
}

// SetFlashdp Drive Flash into power down. An operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable.
func (r *RegisterCmdType) SetFlashdp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCmdFieldFlashdpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCmdFieldFlashdpMask)
	}
}

const (
	RegisterCmdFieldFlashceShift = 22
	RegisterCmdFieldFlashceMask  = 0x400000
)

// GetFlashce Chip erase enable. Chip erase operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable.
func (r *RegisterCmdType) GetFlashce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmdFieldFlashceMask) != 0
}

// SetFlashce Chip erase enable. Chip erase operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable.
func (r *RegisterCmdType) SetFlashce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCmdFieldFlashceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCmdFieldFlashceMask)
	}
}

const (
	RegisterCmdFieldFlashbeShift = 23
	RegisterCmdFieldFlashbeMask  = 0x800000
)

// GetFlashbe Block erase enable(32KB) . Block erase operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable.
func (r *RegisterCmdType) GetFlashbe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmdFieldFlashbeMask) != 0
}

// SetFlashbe Block erase enable(32KB) . Block erase operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable.
func (r *RegisterCmdType) SetFlashbe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCmdFieldFlashbeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCmdFieldFlashbeMask)
	}
}

const (
	RegisterCmdFieldFlashseShift = 24
	RegisterCmdFieldFlashseMask  = 0x1000000
)

// GetFlashse Sector erase enable(4KB). Sector erase operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable.
func (r *RegisterCmdType) GetFlashse() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmdFieldFlashseMask) != 0
}

// SetFlashse Sector erase enable(4KB). Sector erase operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable.
func (r *RegisterCmdType) SetFlashse(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCmdFieldFlashseMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCmdFieldFlashseMask)
	}
}

const (
	RegisterCmdFieldFlashppShift = 25
	RegisterCmdFieldFlashppMask  = 0x2000000
)

// GetFlashpp Page program enable(1 byte ~64 bytes data to be programmed). Page program operation will be triggered when the bit is set. The bit will be cleared once the operation done .1: enable 0: disable.
func (r *RegisterCmdType) GetFlashpp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmdFieldFlashppMask) != 0
}

// SetFlashpp Page program enable(1 byte ~64 bytes data to be programmed). Page program operation will be triggered when the bit is set. The bit will be cleared once the operation done .1: enable 0: disable.
func (r *RegisterCmdType) SetFlashpp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCmdFieldFlashppMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCmdFieldFlashppMask)
	}
}

const (
	RegisterCmdFieldFlashwrsrShift = 26
	RegisterCmdFieldFlashwrsrMask  = 0x4000000
)

// GetFlashwrsr Write status register enable. Write status operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable.
func (r *RegisterCmdType) GetFlashwrsr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmdFieldFlashwrsrMask) != 0
}

// SetFlashwrsr Write status register enable. Write status operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable.
func (r *RegisterCmdType) SetFlashwrsr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCmdFieldFlashwrsrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCmdFieldFlashwrsrMask)
	}
}

const (
	RegisterCmdFieldFlashrdsrShift = 27
	RegisterCmdFieldFlashrdsrMask  = 0x8000000
)

// GetFlashrdsr Read status register-1. Read status operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable.
func (r *RegisterCmdType) GetFlashrdsr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmdFieldFlashrdsrMask) != 0
}

// SetFlashrdsr Read status register-1. Read status operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable.
func (r *RegisterCmdType) SetFlashrdsr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCmdFieldFlashrdsrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCmdFieldFlashrdsrMask)
	}
}

const (
	RegisterCmdFieldFlashrdidShift = 28
	RegisterCmdFieldFlashrdidMask  = 0x10000000
)

// GetFlashrdid Read JEDEC ID . Read ID command will be sent when the bit is set. The bit will be cleared once the operation done. 1: enable 0: disable.
func (r *RegisterCmdType) GetFlashrdid() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmdFieldFlashrdidMask) != 0
}

// SetFlashrdid Read JEDEC ID . Read ID command will be sent when the bit is set. The bit will be cleared once the operation done. 1: enable 0: disable.
func (r *RegisterCmdType) SetFlashrdid(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCmdFieldFlashrdidMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCmdFieldFlashrdidMask)
	}
}

const (
	RegisterCmdFieldFlashwrdiShift = 29
	RegisterCmdFieldFlashwrdiMask  = 0x20000000
)

// GetFlashwrdi Write flash disable. Write disable command will be sent when the bit is set. The bit will be cleared once the operation done. 1: enable 0: disable.
func (r *RegisterCmdType) GetFlashwrdi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmdFieldFlashwrdiMask) != 0
}

// SetFlashwrdi Write flash disable. Write disable command will be sent when the bit is set. The bit will be cleared once the operation done. 1: enable 0: disable.
func (r *RegisterCmdType) SetFlashwrdi(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCmdFieldFlashwrdiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCmdFieldFlashwrdiMask)
	}
}

const (
	RegisterCmdFieldFlashwrenShift = 30
	RegisterCmdFieldFlashwrenMask  = 0x40000000
)

// GetFlashwren Write flash enable. Write enable command will be sent when the bit is set. The bit will be cleared once the operation done. 1: enable 0: disable.
func (r *RegisterCmdType) GetFlashwren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmdFieldFlashwrenMask) != 0
}

// SetFlashwren Write flash enable. Write enable command will be sent when the bit is set. The bit will be cleared once the operation done. 1: enable 0: disable.
func (r *RegisterCmdType) SetFlashwren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCmdFieldFlashwrenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCmdFieldFlashwrenMask)
	}
}

const (
	RegisterCmdFieldFlashreadShift = 31
	RegisterCmdFieldFlashreadMask  = 0x80000000
)

// GetFlashread Read flash enable. Read flash operation will be triggered when the bit is set. The bit will be cleared once the operation done. 1: enable 0: disable.
func (r *RegisterCmdType) GetFlashread() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmdFieldFlashreadMask) != 0
}

// SetFlashread Read flash enable. Read flash operation will be triggered when the bit is set. The bit will be cleared once the operation done. 1: enable 0: disable.
func (r *RegisterCmdType) SetFlashread(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCmdFieldFlashreadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCmdFieldFlashreadMask)
	}
}

// RegisterAddrType SPI1 address register
type RegisterAddrType uint32

func (r *RegisterAddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAddrFieldUsraddrvalueShift = 0
	RegisterAddrFieldUsraddrvalueMask  = 0xffffffff
)

// GetUsraddrvalue In user mode, it is the memory address. other then the bit0-bit23 is the memory address, the bit24-bit31 are the byte length of a transfer.
func (r *RegisterAddrType) GetUsraddrvalue() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAddrFieldUsraddrvalueMask) >> RegisterAddrFieldUsraddrvalueShift)
}

// SetUsraddrvalue In user mode, it is the memory address. other then the bit0-bit23 is the memory address, the bit24-bit31 are the byte length of a transfer.
func (r *RegisterAddrType) SetUsraddrvalue(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddrFieldUsraddrvalueMask)|(uint32(value)<<RegisterAddrFieldUsraddrvalueShift))
}

// RegisterCtrlType SPI1 control register
type RegisterCtrlType uint32

func (r *RegisterCtrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtrlFieldFdummyoutShift = 3
	RegisterCtrlFieldFdummyoutMask  = 0x8
)

// GetFdummyout In the DUMMY phase the signal level of SPI bus is output by the SPI0 controller.
func (r *RegisterCtrlType) GetFdummyout() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldFdummyoutMask) != 0
}

// SetFdummyout In the DUMMY phase the signal level of SPI bus is output by the SPI0 controller.
func (r *RegisterCtrlType) SetFdummyout(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldFdummyoutMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldFdummyoutMask)
	}
}

const (
	RegisterCtrlFieldFdoutoctShift = 4
	RegisterCtrlFieldFdoutoctMask  = 0x10
)

// GetFdoutoct Set this bit to enable 8-bit-mode(8-bm) in DOUT phase.
func (r *RegisterCtrlType) GetFdoutoct() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldFdoutoctMask) != 0
}

// SetFdoutoct Set this bit to enable 8-bit-mode(8-bm) in DOUT phase.
func (r *RegisterCtrlType) SetFdoutoct(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldFdoutoctMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldFdoutoctMask)
	}
}

const (
	RegisterCtrlFieldFdinoctShift = 5
	RegisterCtrlFieldFdinoctMask  = 0x20
)

// GetFdinoct Set this bit to enable 8-bit-mode(8-bm) in DIN phase.
func (r *RegisterCtrlType) GetFdinoct() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldFdinoctMask) != 0
}

// SetFdinoct Set this bit to enable 8-bit-mode(8-bm) in DIN phase.
func (r *RegisterCtrlType) SetFdinoct(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldFdinoctMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldFdinoctMask)
	}
}

const (
	RegisterCtrlFieldFaddroctShift = 6
	RegisterCtrlFieldFaddroctMask  = 0x40
)

// GetFaddroct Set this bit to enable 8-bit-mode(8-bm) in ADDR phase.
func (r *RegisterCtrlType) GetFaddroct() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldFaddroctMask) != 0
}

// SetFaddroct Set this bit to enable 8-bit-mode(8-bm) in ADDR phase.
func (r *RegisterCtrlType) SetFaddroct(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldFaddroctMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldFaddroctMask)
	}
}

const (
	RegisterCtrlFieldFcmddualShift = 7
	RegisterCtrlFieldFcmddualMask  = 0x80
)

// GetFcmddual Set this bit to enable 2-bit-mode(2-bm) in CMD phase.
func (r *RegisterCtrlType) GetFcmddual() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldFcmddualMask) != 0
}

// SetFcmddual Set this bit to enable 2-bit-mode(2-bm) in CMD phase.
func (r *RegisterCtrlType) SetFcmddual(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldFcmddualMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldFcmddualMask)
	}
}

const (
	RegisterCtrlFieldFcmdquadShift = 8
	RegisterCtrlFieldFcmdquadMask  = 0x100
)

// GetFcmdquad Set this bit to enable 4-bit-mode(4-bm) in CMD phase.
func (r *RegisterCtrlType) GetFcmdquad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldFcmdquadMask) != 0
}

// SetFcmdquad Set this bit to enable 4-bit-mode(4-bm) in CMD phase.
func (r *RegisterCtrlType) SetFcmdquad(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldFcmdquadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldFcmdquadMask)
	}
}

const (
	RegisterCtrlFieldFcmdoctShift = 9
	RegisterCtrlFieldFcmdoctMask  = 0x200
)

// GetFcmdoct Set this bit to enable 8-bit-mode(8-bm) in CMD phase.
func (r *RegisterCtrlType) GetFcmdoct() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldFcmdoctMask) != 0
}

// SetFcmdoct Set this bit to enable 8-bit-mode(8-bm) in CMD phase.
func (r *RegisterCtrlType) SetFcmdoct(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldFcmdoctMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldFcmdoctMask)
	}
}

const (
	RegisterCtrlFieldFcscrcenShift = 10
	RegisterCtrlFieldFcscrcenMask  = 0x400
)

// GetFcscrcen For SPI1, initialize crc32 module before writing encrypted data to flash. Active low.
func (r *RegisterCtrlType) GetFcscrcen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldFcscrcenMask) != 0
}

// SetFcscrcen For SPI1, initialize crc32 module before writing encrypted data to flash. Active low.
func (r *RegisterCtrlType) SetFcscrcen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldFcscrcenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldFcscrcenMask)
	}
}

const (
	RegisterCtrlFieldTxcrcenShift = 11
	RegisterCtrlFieldTxcrcenMask  = 0x800
)

// GetTxcrcen For SPI1, enable crc32 when writing encrypted data to flash. 1: enable 0:disable
func (r *RegisterCtrlType) GetTxcrcen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldTxcrcenMask) != 0
}

// SetTxcrcen For SPI1, enable crc32 when writing encrypted data to flash. 1: enable 0:disable
func (r *RegisterCtrlType) SetTxcrcen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldTxcrcenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldTxcrcenMask)
	}
}

const (
	RegisterCtrlFieldFastrdmodeShift = 13
	RegisterCtrlFieldFastrdmodeMask  = 0x2000
)

// GetFastrdmode This bit should be set when SPI_MEM_FREAD_QIO, SPI_MEM_FREAD_DIO, SPI_MEM_FREAD_QUAD or SPI_MEM_FREAD_DUAL is set.
func (r *RegisterCtrlType) GetFastrdmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldFastrdmodeMask) != 0
}

// SetFastrdmode This bit should be set when SPI_MEM_FREAD_QIO, SPI_MEM_FREAD_DIO, SPI_MEM_FREAD_QUAD or SPI_MEM_FREAD_DUAL is set.
func (r *RegisterCtrlType) SetFastrdmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldFastrdmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldFastrdmodeMask)
	}
}

const (
	RegisterCtrlFieldFreaddualShift = 14
	RegisterCtrlFieldFreaddualMask  = 0x4000
)

// GetFreaddual In hardware 0x3B read operation, DIN phase apply 2 signals. 1: enable 0: disable.
func (r *RegisterCtrlType) GetFreaddual() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldFreaddualMask) != 0
}

// SetFreaddual In hardware 0x3B read operation, DIN phase apply 2 signals. 1: enable 0: disable.
func (r *RegisterCtrlType) SetFreaddual(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldFreaddualMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldFreaddualMask)
	}
}

const (
	RegisterCtrlFieldResandresShift = 15
	RegisterCtrlFieldResandresMask  = 0x8000
)

// GetResandres The Device ID is read out to SPI_MEM_RD_STATUS register, this bit combine with spi_mem_flash_res bit. 1: enable 0: disable.
func (r *RegisterCtrlType) GetResandres() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldResandresMask) != 0
}

// SetResandres The Device ID is read out to SPI_MEM_RD_STATUS register, this bit combine with spi_mem_flash_res bit. 1: enable 0: disable.
func (r *RegisterCtrlType) SetResandres(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldResandresMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldResandresMask)
	}
}

const (
	RegisterCtrlFieldQpolShift = 18
	RegisterCtrlFieldQpolMask  = 0x40000
)

// GetQpol The bit is used to set MISO line polarity, 1: high 0, low
func (r *RegisterCtrlType) GetQpol() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldQpolMask) != 0
}

// SetQpol The bit is used to set MISO line polarity, 1: high 0, low
func (r *RegisterCtrlType) SetQpol(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldQpolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldQpolMask)
	}
}

const (
	RegisterCtrlFieldDpolShift = 19
	RegisterCtrlFieldDpolMask  = 0x80000
)

// GetDpol The bit is used to set MOSI line polarity, 1: high 0, low
func (r *RegisterCtrlType) GetDpol() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldDpolMask) != 0
}

// SetDpol The bit is used to set MOSI line polarity, 1: high 0, low
func (r *RegisterCtrlType) SetDpol(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldDpolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldDpolMask)
	}
}

const (
	RegisterCtrlFieldFreadquadShift = 20
	RegisterCtrlFieldFreadquadMask  = 0x100000
)

// GetFreadquad In hardware 0x6B read operation, DIN phase apply 4 signals(4-bit-mode). 1: enable 0: disable.
func (r *RegisterCtrlType) GetFreadquad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldFreadquadMask) != 0
}

// SetFreadquad In hardware 0x6B read operation, DIN phase apply 4 signals(4-bit-mode). 1: enable 0: disable.
func (r *RegisterCtrlType) SetFreadquad(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldFreadquadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldFreadquadMask)
	}
}

const (
	RegisterCtrlFieldWpShift = 21
	RegisterCtrlFieldWpMask  = 0x200000
)

// GetWp Write protect signal output when SPI is idle. 1: output high, 0: output low.
func (r *RegisterCtrlType) GetWp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldWpMask) != 0
}

// SetWp Write protect signal output when SPI is idle. 1: output high, 0: output low.
func (r *RegisterCtrlType) SetWp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldWpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldWpMask)
	}
}

const (
	RegisterCtrlFieldWrsr2bShift = 22
	RegisterCtrlFieldWrsr2bMask  = 0x400000
)

// GetWrsr2b Two bytes data will be written to status register when it is set. 1: enable 0: disable.
func (r *RegisterCtrlType) GetWrsr2b() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldWrsr2bMask) != 0
}

// SetWrsr2b Two bytes data will be written to status register when it is set. 1: enable 0: disable.
func (r *RegisterCtrlType) SetWrsr2b(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldWrsr2bMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldWrsr2bMask)
	}
}

const (
	RegisterCtrlFieldFreaddioShift = 23
	RegisterCtrlFieldFreaddioMask  = 0x800000
)

// GetFreaddio In hardware 0xBB read operation, ADDR phase and DIN phase apply 2 signals(2-bit-mode). 1: enable 0: disable.
func (r *RegisterCtrlType) GetFreaddio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldFreaddioMask) != 0
}

// SetFreaddio In hardware 0xBB read operation, ADDR phase and DIN phase apply 2 signals(2-bit-mode). 1: enable 0: disable.
func (r *RegisterCtrlType) SetFreaddio(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldFreaddioMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldFreaddioMask)
	}
}

const (
	RegisterCtrlFieldFreadqioShift = 24
	RegisterCtrlFieldFreadqioMask  = 0x1000000
)

// GetFreadqio In hardware 0xEB read operation, ADDR phase and DIN phase apply 4 signals(4-bit-mode). 1: enable 0: disable.
func (r *RegisterCtrlType) GetFreadqio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldFreadqioMask) != 0
}

// SetFreadqio In hardware 0xEB read operation, ADDR phase and DIN phase apply 4 signals(4-bit-mode). 1: enable 0: disable.
func (r *RegisterCtrlType) SetFreadqio(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldFreadqioMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldFreadqioMask)
	}
}

// RegisterCtrl1Type SPI1 control1 register
type RegisterCtrl1Type uint32

func (r *RegisterCtrl1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrl1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtrl1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtrl1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtrl1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtrl1FieldClkmodeShift = 0
	RegisterCtrl1FieldClkmodeMask  = 0x3
)

// GetClkmode SPI Bus clock (SPI_CLK) mode bits. 0: SPI Bus clock (SPI_CLK) is off when CS inactive 1: SPI_CLK is delayed one cycle after SPI_CS inactive 2: SPI_CLK is delayed two cycles after SPI_CS inactive 3: SPI_CLK is always on.
func (r *RegisterCtrl1Type) GetClkmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1FieldClkmodeMask) >> RegisterCtrl1FieldClkmodeShift)
}

// SetClkmode SPI Bus clock (SPI_CLK) mode bits. 0: SPI Bus clock (SPI_CLK) is off when CS inactive 1: SPI_CLK is delayed one cycle after SPI_CS inactive 2: SPI_CLK is delayed two cycles after SPI_CS inactive 3: SPI_CLK is always on.
func (r *RegisterCtrl1Type) SetClkmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1FieldClkmodeMask)|(uint32(value)<<RegisterCtrl1FieldClkmodeShift))
}

const (
	RegisterCtrl1FieldCsholddlyresShift = 2
	RegisterCtrl1FieldCsholddlyresMask  = 0xffc
)

// GetCsholddlyres After RES/DP/HPM/PES/PER command is sent, SPI1 may waits (SPI_MEM_CS_HOLD_DELAY_RES[9:0] * 4 or * 256) SPI_CLK cycles.
func (r *RegisterCtrl1Type) GetCsholddlyres() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1FieldCsholddlyresMask) >> RegisterCtrl1FieldCsholddlyresShift)
}

// SetCsholddlyres After RES/DP/HPM/PES/PER command is sent, SPI1 may waits (SPI_MEM_CS_HOLD_DELAY_RES[9:0] * 4 or * 256) SPI_CLK cycles.
func (r *RegisterCtrl1Type) SetCsholddlyres(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1FieldCsholddlyresMask)|(uint32(value)<<RegisterCtrl1FieldCsholddlyresShift))
}

// RegisterCtrl2Type SPI1 control2 register
type RegisterCtrl2Type uint32

func (r *RegisterCtrl2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrl2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtrl2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtrl2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtrl2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtrl2FieldSyncresetShift = 31
	RegisterCtrl2FieldSyncresetMask  = 0x80000000
)

// GetSyncreset The FSM will be reset.
func (r *RegisterCtrl2Type) GetSyncreset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2FieldSyncresetMask) != 0
}

// SetSyncreset The FSM will be reset.
func (r *RegisterCtrl2Type) SetSyncreset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl2FieldSyncresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl2FieldSyncresetMask)
	}
}

// RegisterClockType SPI_CLK clock division register when SPI1 accesses to flash or Ext_RAM.
type RegisterClockType uint32

func (r *RegisterClockType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClockType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClockType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClockType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClockType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClockFieldClkcntlShift = 0
	RegisterClockFieldClkcntlMask  = 0xff
)

// GetClkcntl It must equal to the value of SPI_MEM_CLKCNT_N.
func (r *RegisterClockType) GetClkcntl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClockFieldClkcntlMask) >> RegisterClockFieldClkcntlShift)
}

// SetClkcntl It must equal to the value of SPI_MEM_CLKCNT_N.
func (r *RegisterClockType) SetClkcntl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClockFieldClkcntlMask)|(uint32(value)<<RegisterClockFieldClkcntlShift))
}

const (
	RegisterClockFieldClkcnthShift = 8
	RegisterClockFieldClkcnthMask  = 0xff00
)

// GetClkcnth It must be a floor value of ((SPI_MEM_CLKCNT_N+1)/2-1).
func (r *RegisterClockType) GetClkcnth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClockFieldClkcnthMask) >> RegisterClockFieldClkcnthShift)
}

// SetClkcnth It must be a floor value of ((SPI_MEM_CLKCNT_N+1)/2-1).
func (r *RegisterClockType) SetClkcnth(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClockFieldClkcnthMask)|(uint32(value)<<RegisterClockFieldClkcnthShift))
}

const (
	RegisterClockFieldClkcntnShift = 16
	RegisterClockFieldClkcntnMask  = 0xff0000
)

// GetClkcntn When SPI1 accesses to flash or Ext_RAM, f_SPI_CLK = f_MSPI_CORE_CLK/(SPI_MEM_CLKCNT_N+1)
func (r *RegisterClockType) GetClkcntn() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClockFieldClkcntnMask) >> RegisterClockFieldClkcntnShift)
}

// SetClkcntn When SPI1 accesses to flash or Ext_RAM, f_SPI_CLK = f_MSPI_CORE_CLK/(SPI_MEM_CLKCNT_N+1)
func (r *RegisterClockType) SetClkcntn(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClockFieldClkcntnMask)|(uint32(value)<<RegisterClockFieldClkcntnShift))
}

const (
	RegisterClockFieldClkequsysclkShift = 31
	RegisterClockFieldClkequsysclkMask  = 0x80000000
)

// GetClkequsysclk When SPI1 access to flash or Ext_RAM, set this bit in 1-division mode, f_SPI_CLK = f_MSPI_CORE_CLK.
func (r *RegisterClockType) GetClkequsysclk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClockFieldClkequsysclkMask) != 0
}

// SetClkequsysclk When SPI1 access to flash or Ext_RAM, set this bit in 1-division mode, f_SPI_CLK = f_MSPI_CORE_CLK.
func (r *RegisterClockType) SetClkequsysclk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClockFieldClkequsysclkMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClockFieldClkequsysclkMask)
	}
}

// RegisterUserType SPI1 user register.
type RegisterUserType uint32

func (r *RegisterUserType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUserType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUserType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUserType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUserType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUserFieldCkoutedgeShift = 9
	RegisterUserFieldCkoutedgeMask  = 0x200
)

// GetCkoutedge This bit, combined with SPI_MEM_CK_IDLE_EDGE bit, is used to change the clock mode 0~3 of SPI_CLK.
func (r *RegisterUserType) GetCkoutedge() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldCkoutedgeMask) != 0
}

// SetCkoutedge This bit, combined with SPI_MEM_CK_IDLE_EDGE bit, is used to change the clock mode 0~3 of SPI_CLK.
func (r *RegisterUserType) SetCkoutedge(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUserFieldCkoutedgeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUserFieldCkoutedgeMask)
	}
}

const (
	RegisterUserFieldFwritedualShift = 12
	RegisterUserFieldFwritedualMask  = 0x1000
)

// GetFwritedual Set this bit to enable 2-bm in DOUT phase in SPI1 write operation.
func (r *RegisterUserType) GetFwritedual() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldFwritedualMask) != 0
}

// SetFwritedual Set this bit to enable 2-bm in DOUT phase in SPI1 write operation.
func (r *RegisterUserType) SetFwritedual(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUserFieldFwritedualMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUserFieldFwritedualMask)
	}
}

const (
	RegisterUserFieldFwritequadShift = 13
	RegisterUserFieldFwritequadMask  = 0x2000
)

// GetFwritequad Set this bit to enable 4-bm in DOUT phase in SPI1 write operation.
func (r *RegisterUserType) GetFwritequad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldFwritequadMask) != 0
}

// SetFwritequad Set this bit to enable 4-bm in DOUT phase in SPI1 write operation.
func (r *RegisterUserType) SetFwritequad(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUserFieldFwritequadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUserFieldFwritequadMask)
	}
}

const (
	RegisterUserFieldFwritedioShift = 14
	RegisterUserFieldFwritedioMask  = 0x4000
)

// GetFwritedio Set this bit to enable 2-bm in ADDR and DOUT phase in SPI1 write operation.
func (r *RegisterUserType) GetFwritedio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldFwritedioMask) != 0
}

// SetFwritedio Set this bit to enable 2-bm in ADDR and DOUT phase in SPI1 write operation.
func (r *RegisterUserType) SetFwritedio(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUserFieldFwritedioMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUserFieldFwritedioMask)
	}
}

const (
	RegisterUserFieldFwriteqioShift = 15
	RegisterUserFieldFwriteqioMask  = 0x8000
)

// GetFwriteqio Set this bit to enable 4-bit-mode(4-bm) in ADDR and DOUT phase in SPI1 write operation.
func (r *RegisterUserType) GetFwriteqio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldFwriteqioMask) != 0
}

// SetFwriteqio Set this bit to enable 4-bit-mode(4-bm) in ADDR and DOUT phase in SPI1 write operation.
func (r *RegisterUserType) SetFwriteqio(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUserFieldFwriteqioMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUserFieldFwriteqioMask)
	}
}

const (
	RegisterUserFieldUsrmisohighpartShift = 24
	RegisterUserFieldUsrmisohighpartMask  = 0x1000000
)

// GetUsrmisohighpart DIN phase only access to high-part of the buffer SPI_MEM_W8_REG~SPI_MEM_W15_REG. 1: enable 0: disable.
func (r *RegisterUserType) GetUsrmisohighpart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldUsrmisohighpartMask) != 0
}

// SetUsrmisohighpart DIN phase only access to high-part of the buffer SPI_MEM_W8_REG~SPI_MEM_W15_REG. 1: enable 0: disable.
func (r *RegisterUserType) SetUsrmisohighpart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUserFieldUsrmisohighpartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUserFieldUsrmisohighpartMask)
	}
}

const (
	RegisterUserFieldUsrmosihighpartShift = 25
	RegisterUserFieldUsrmosihighpartMask  = 0x2000000
)

// GetUsrmosihighpart DOUT phase only access to high-part of the buffer SPI_MEM_W8_REG~SPI_MEM_W15_REG. 1: enable 0: disable.
func (r *RegisterUserType) GetUsrmosihighpart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldUsrmosihighpartMask) != 0
}

// SetUsrmosihighpart DOUT phase only access to high-part of the buffer SPI_MEM_W8_REG~SPI_MEM_W15_REG. 1: enable 0: disable.
func (r *RegisterUserType) SetUsrmosihighpart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUserFieldUsrmosihighpartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUserFieldUsrmosihighpartMask)
	}
}

const (
	RegisterUserFieldUsrdummyidleShift = 26
	RegisterUserFieldUsrdummyidleMask  = 0x4000000
)

// GetUsrdummyidle SPI_CLK is disabled(No clock edges) in DUMMY phase when the bit is enable.
func (r *RegisterUserType) GetUsrdummyidle() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldUsrdummyidleMask) != 0
}

// SetUsrdummyidle SPI_CLK is disabled(No clock edges) in DUMMY phase when the bit is enable.
func (r *RegisterUserType) SetUsrdummyidle(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUserFieldUsrdummyidleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUserFieldUsrdummyidleMask)
	}
}

const (
	RegisterUserFieldUsrmosiShift = 27
	RegisterUserFieldUsrmosiMask  = 0x8000000
)

// GetUsrmosi Set this bit to enable the DOUT phase of an write-data operation.
func (r *RegisterUserType) GetUsrmosi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldUsrmosiMask) != 0
}

// SetUsrmosi Set this bit to enable the DOUT phase of an write-data operation.
func (r *RegisterUserType) SetUsrmosi(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUserFieldUsrmosiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUserFieldUsrmosiMask)
	}
}

const (
	RegisterUserFieldUsrmisoShift = 28
	RegisterUserFieldUsrmisoMask  = 0x10000000
)

// GetUsrmiso Set this bit to enable enable the DIN phase of a read-data operation.
func (r *RegisterUserType) GetUsrmiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldUsrmisoMask) != 0
}

// SetUsrmiso Set this bit to enable enable the DIN phase of a read-data operation.
func (r *RegisterUserType) SetUsrmiso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUserFieldUsrmisoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUserFieldUsrmisoMask)
	}
}

const (
	RegisterUserFieldUsrdummyShift = 29
	RegisterUserFieldUsrdummyMask  = 0x20000000
)

// GetUsrdummy Set this bit to enable enable the DUMMY phase of an operation.
func (r *RegisterUserType) GetUsrdummy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldUsrdummyMask) != 0
}

// SetUsrdummy Set this bit to enable enable the DUMMY phase of an operation.
func (r *RegisterUserType) SetUsrdummy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUserFieldUsrdummyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUserFieldUsrdummyMask)
	}
}

const (
	RegisterUserFieldUsraddrShift = 30
	RegisterUserFieldUsraddrMask  = 0x40000000
)

// GetUsraddr Set this bit to enable enable the ADDR phase of an operation.
func (r *RegisterUserType) GetUsraddr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldUsraddrMask) != 0
}

// SetUsraddr Set this bit to enable enable the ADDR phase of an operation.
func (r *RegisterUserType) SetUsraddr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUserFieldUsraddrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUserFieldUsraddrMask)
	}
}

const (
	RegisterUserFieldUsrcommandShift = 31
	RegisterUserFieldUsrcommandMask  = 0x80000000
)

// GetUsrcommand Set this bit to enable enable the CMD phase of an operation.
func (r *RegisterUserType) GetUsrcommand() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldUsrcommandMask) != 0
}

// SetUsrcommand Set this bit to enable enable the CMD phase of an operation.
func (r *RegisterUserType) SetUsrcommand(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUserFieldUsrcommandMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUserFieldUsrcommandMask)
	}
}

// RegisterUser1Type SPI1 user1 register.
type RegisterUser1Type uint32

func (r *RegisterUser1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUser1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUser1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUser1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUser1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUser1FieldUsrdummycyclelenShift = 0
	RegisterUser1FieldUsrdummycyclelenMask  = 0x3f
)

// GetUsrdummycyclelen The SPI_CLK cycle length minus 1 of DUMMY phase.
func (r *RegisterUser1Type) GetUsrdummycyclelen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUser1FieldUsrdummycyclelenMask) >> RegisterUser1FieldUsrdummycyclelenShift)
}

// SetUsrdummycyclelen The SPI_CLK cycle length minus 1 of DUMMY phase.
func (r *RegisterUser1Type) SetUsrdummycyclelen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUser1FieldUsrdummycyclelenMask)|(uint32(value)<<RegisterUser1FieldUsrdummycyclelenShift))
}

const (
	RegisterUser1FieldUsraddrbitlenShift = 26
	RegisterUser1FieldUsraddrbitlenMask  = 0xfc000000
)

// GetUsraddrbitlen The length in bits of ADDR phase. The register value shall be (bit_num-1).
func (r *RegisterUser1Type) GetUsraddrbitlen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUser1FieldUsraddrbitlenMask) >> RegisterUser1FieldUsraddrbitlenShift)
}

// SetUsraddrbitlen The length in bits of ADDR phase. The register value shall be (bit_num-1).
func (r *RegisterUser1Type) SetUsraddrbitlen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUser1FieldUsraddrbitlenMask)|(uint32(value)<<RegisterUser1FieldUsraddrbitlenShift))
}

// RegisterUser2Type SPI1 user2 register.
type RegisterUser2Type uint32

func (r *RegisterUser2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUser2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUser2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUser2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUser2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUser2FieldUsrcommandvalueShift = 0
	RegisterUser2FieldUsrcommandvalueMask  = 0xffff
)

// GetUsrcommandvalue The value of user defined(USR) command.
func (r *RegisterUser2Type) GetUsrcommandvalue() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterUser2FieldUsrcommandvalueMask) >> RegisterUser2FieldUsrcommandvalueShift)
}

// SetUsrcommandvalue The value of user defined(USR) command.
func (r *RegisterUser2Type) SetUsrcommandvalue(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUser2FieldUsrcommandvalueMask)|(uint32(value)<<RegisterUser2FieldUsrcommandvalueShift))
}

const (
	RegisterUser2FieldUsrcommandbitlenShift = 28
	RegisterUser2FieldUsrcommandbitlenMask  = 0xf0000000
)

// GetUsrcommandbitlen The length in bits of CMD phase. The register value shall be (bit_num-1)
func (r *RegisterUser2Type) GetUsrcommandbitlen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUser2FieldUsrcommandbitlenMask) >> RegisterUser2FieldUsrcommandbitlenShift)
}

// SetUsrcommandbitlen The length in bits of CMD phase. The register value shall be (bit_num-1)
func (r *RegisterUser2Type) SetUsrcommandbitlen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUser2FieldUsrcommandbitlenMask)|(uint32(value)<<RegisterUser2FieldUsrcommandbitlenShift))
}

// RegisterMosidlenType SPI1 write-data bit length register.
type RegisterMosidlenType uint32

func (r *RegisterMosidlenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMosidlenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMosidlenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMosidlenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMosidlenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMosidlenFieldUsrmosidbitlenShift = 0
	RegisterMosidlenFieldUsrmosidbitlenMask  = 0x3ff
)

// GetUsrmosidbitlen The length in bits of DOUT phase. The register value shall be (bit_num-1).
func (r *RegisterMosidlenType) GetUsrmosidbitlen() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterMosidlenFieldUsrmosidbitlenMask) >> RegisterMosidlenFieldUsrmosidbitlenShift)
}

// SetUsrmosidbitlen The length in bits of DOUT phase. The register value shall be (bit_num-1).
func (r *RegisterMosidlenType) SetUsrmosidbitlen(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMosidlenFieldUsrmosidbitlenMask)|(uint32(value)<<RegisterMosidlenFieldUsrmosidbitlenShift))
}

// RegisterMisodlenType SPI1 read-data bit length register.
type RegisterMisodlenType uint32

func (r *RegisterMisodlenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMisodlenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMisodlenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMisodlenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMisodlenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMisodlenFieldUsrmisodbitlenShift = 0
	RegisterMisodlenFieldUsrmisodbitlenMask  = 0x3ff
)

// GetUsrmisodbitlen The length in bits of DIN phase. The register value shall be (bit_num-1).
func (r *RegisterMisodlenType) GetUsrmisodbitlen() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterMisodlenFieldUsrmisodbitlenMask) >> RegisterMisodlenFieldUsrmisodbitlenShift)
}

// SetUsrmisodbitlen The length in bits of DIN phase. The register value shall be (bit_num-1).
func (r *RegisterMisodlenType) SetUsrmisodbitlen(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisodlenFieldUsrmisodbitlenMask)|(uint32(value)<<RegisterMisodlenFieldUsrmisodbitlenShift))
}

// RegisterRdstatusType SPI1 read control register.
type RegisterRdstatusType uint32

func (r *RegisterRdstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdstatusFieldStatusShift = 0
	RegisterRdstatusFieldStatusMask  = 0xffff
)

// GetStatus The value is stored when set SPI_MEM_FLASH_RDSR bit and SPI_MEM_FLASH_RES bit.
func (r *RegisterRdstatusType) GetStatus() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRdstatusFieldStatusMask) >> RegisterRdstatusFieldStatusShift)
}

// SetStatus The value is stored when set SPI_MEM_FLASH_RDSR bit and SPI_MEM_FLASH_RES bit.
func (r *RegisterRdstatusType) SetStatus(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRdstatusFieldStatusMask)|(uint32(value)<<RegisterRdstatusFieldStatusShift))
}

const (
	RegisterRdstatusFieldWbmodeShift = 16
	RegisterRdstatusFieldWbmodeMask  = 0xff0000
)

// GetWbmode Mode bits in the flash fast read mode it is combined with SPI_MEM_FASTRD_MODE bit.
func (r *RegisterRdstatusType) GetWbmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdstatusFieldWbmodeMask) >> RegisterRdstatusFieldWbmodeShift)
}

// SetWbmode Mode bits in the flash fast read mode it is combined with SPI_MEM_FASTRD_MODE bit.
func (r *RegisterRdstatusType) SetWbmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRdstatusFieldWbmodeMask)|(uint32(value)<<RegisterRdstatusFieldWbmodeShift))
}

// RegisterExtaddrType SPI1 extended address register.
type RegisterExtaddrType uint32

func (r *RegisterExtaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterExtaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterExtaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterExtaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterExtaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterExtaddrFieldExtaddrShift = 0
	RegisterExtaddrFieldExtaddrMask  = 0xffffffff
)

// GetExtaddr The register are the higher 32bits in the 64 bits address mode.
func (r *RegisterExtaddrType) GetExtaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterExtaddrFieldExtaddrMask) >> RegisterExtaddrFieldExtaddrShift)
}

// SetExtaddr The register are the higher 32bits in the 64 bits address mode.
func (r *RegisterExtaddrType) SetExtaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterExtaddrFieldExtaddrMask)|(uint32(value)<<RegisterExtaddrFieldExtaddrShift))
}

// RegisterMiscType SPI1 misc register.
type RegisterMiscType uint32

func (r *RegisterMiscType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMiscType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMiscType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMiscType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMiscType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMiscFieldCs0disShift = 0
	RegisterMiscFieldCs0disMask  = 0x1
)

// GetCs0dis Set this bit to raise high SPI_CS pin, which means that the SPI device(flash) connected to SPI_CS is in low level when SPI1 transfer starts.
func (r *RegisterMiscType) GetCs0dis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMiscFieldCs0disMask) != 0
}

// SetCs0dis Set this bit to raise high SPI_CS pin, which means that the SPI device(flash) connected to SPI_CS is in low level when SPI1 transfer starts.
func (r *RegisterMiscType) SetCs0dis(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMiscFieldCs0disMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMiscFieldCs0disMask)
	}
}

const (
	RegisterMiscFieldCs1disShift = 1
	RegisterMiscFieldCs1disMask  = 0x2
)

// GetCs1dis Set this bit to raise high SPI_CS1 pin, which means that the SPI device(Ext_RAM) connected to SPI_CS1 is in low level when SPI1 transfer starts.
func (r *RegisterMiscType) GetCs1dis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMiscFieldCs1disMask) != 0
}

// SetCs1dis Set this bit to raise high SPI_CS1 pin, which means that the SPI device(Ext_RAM) connected to SPI_CS1 is in low level when SPI1 transfer starts.
func (r *RegisterMiscType) SetCs1dis(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMiscFieldCs1disMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMiscFieldCs1disMask)
	}
}

const (
	RegisterMiscFieldCkidleedgeShift = 9
	RegisterMiscFieldCkidleedgeMask  = 0x200
)

// GetCkidleedge 1: SPI_CLK line is high when MSPI is idle. 0: SPI_CLK line is low when MSPI is idle.
func (r *RegisterMiscType) GetCkidleedge() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMiscFieldCkidleedgeMask) != 0
}

// SetCkidleedge 1: SPI_CLK line is high when MSPI is idle. 0: SPI_CLK line is low when MSPI is idle.
func (r *RegisterMiscType) SetCkidleedge(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMiscFieldCkidleedgeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMiscFieldCkidleedgeMask)
	}
}

const (
	RegisterMiscFieldCskeepactiveShift = 10
	RegisterMiscFieldCskeepactiveMask  = 0x400
)

// GetCskeepactive SPI_CS line keep low when the bit is set.
func (r *RegisterMiscType) GetCskeepactive() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMiscFieldCskeepactiveMask) != 0
}

// SetCskeepactive SPI_CS line keep low when the bit is set.
func (r *RegisterMiscType) SetCskeepactive(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMiscFieldCskeepactiveMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMiscFieldCskeepactiveMask)
	}
}

const (
	RegisterMiscFieldAutoperShift = 11
	RegisterMiscFieldAutoperMask  = 0x800
)

// GetAutoper Set this bit to enable auto PER function. Hardware will sent out PER command if PES command is sent.
func (r *RegisterMiscType) GetAutoper() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMiscFieldAutoperMask) != 0
}

// SetAutoper Set this bit to enable auto PER function. Hardware will sent out PER command if PES command is sent.
func (r *RegisterMiscType) SetAutoper(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMiscFieldAutoperMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMiscFieldAutoperMask)
	}
}

// RegisterTxcrcType SPI1 CRC data register.
type RegisterTxcrcType uint32

func (r *RegisterTxcrcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTxcrcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTxcrcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTxcrcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTxcrcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTxcrcFieldDataShift = 0
	RegisterTxcrcFieldDataMask  = 0xffffffff
)

// GetData For SPI1, the value of crc32.
func (r *RegisterTxcrcType) GetData() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTxcrcFieldDataMask) >> RegisterTxcrcFieldDataShift)
}

// RegisterCachefctrlType SPI1 bit mode control register.
type RegisterCachefctrlType uint32

func (r *RegisterCachefctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCachefctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCachefctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCachefctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCachefctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCachefctrlFieldCacheusrcmd4byteShift = 1
	RegisterCachefctrlFieldCacheusrcmd4byteMask  = 0x2
)

// GetCacheusrcmd4byte Set this bit to enable SPI1 transfer with 32 bits address. The value of SPI_MEM_USR_ADDR_BITLEN should be 31.
func (r *RegisterCachefctrlType) GetCacheusrcmd4byte() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachefctrlFieldCacheusrcmd4byteMask) != 0
}

// SetCacheusrcmd4byte Set this bit to enable SPI1 transfer with 32 bits address. The value of SPI_MEM_USR_ADDR_BITLEN should be 31.
func (r *RegisterCachefctrlType) SetCacheusrcmd4byte(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachefctrlFieldCacheusrcmd4byteMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachefctrlFieldCacheusrcmd4byteMask)
	}
}

const (
	RegisterCachefctrlFieldFdindualShift = 3
	RegisterCachefctrlFieldFdindualMask  = 0x8
)

// GetFdindual When SPI1 accesses to flash or Ext_RAM, set this bit to enable 2-bm in DIN phase.
func (r *RegisterCachefctrlType) GetFdindual() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachefctrlFieldFdindualMask) != 0
}

// SetFdindual When SPI1 accesses to flash or Ext_RAM, set this bit to enable 2-bm in DIN phase.
func (r *RegisterCachefctrlType) SetFdindual(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachefctrlFieldFdindualMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachefctrlFieldFdindualMask)
	}
}

const (
	RegisterCachefctrlFieldFdoutdualShift = 4
	RegisterCachefctrlFieldFdoutdualMask  = 0x10
)

// GetFdoutdual When SPI1 accesses to flash or Ext_RAM, set this bit to enable 2-bm in DOUT phase.
func (r *RegisterCachefctrlType) GetFdoutdual() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachefctrlFieldFdoutdualMask) != 0
}

// SetFdoutdual When SPI1 accesses to flash or Ext_RAM, set this bit to enable 2-bm in DOUT phase.
func (r *RegisterCachefctrlType) SetFdoutdual(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachefctrlFieldFdoutdualMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachefctrlFieldFdoutdualMask)
	}
}

const (
	RegisterCachefctrlFieldFaddrdualShift = 5
	RegisterCachefctrlFieldFaddrdualMask  = 0x20
)

// GetFaddrdual When SPI1 accesses to flash or Ext_RAM, set this bit to enable 2-bm in ADDR phase.
func (r *RegisterCachefctrlType) GetFaddrdual() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachefctrlFieldFaddrdualMask) != 0
}

// SetFaddrdual When SPI1 accesses to flash or Ext_RAM, set this bit to enable 2-bm in ADDR phase.
func (r *RegisterCachefctrlType) SetFaddrdual(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachefctrlFieldFaddrdualMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachefctrlFieldFaddrdualMask)
	}
}

const (
	RegisterCachefctrlFieldFdinquadShift = 6
	RegisterCachefctrlFieldFdinquadMask  = 0x40
)

// GetFdinquad When SPI1 accesses to flash or Ext_RAM, set this bit to enable 4-bm in DIN phase.
func (r *RegisterCachefctrlType) GetFdinquad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachefctrlFieldFdinquadMask) != 0
}

// SetFdinquad When SPI1 accesses to flash or Ext_RAM, set this bit to enable 4-bm in DIN phase.
func (r *RegisterCachefctrlType) SetFdinquad(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachefctrlFieldFdinquadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachefctrlFieldFdinquadMask)
	}
}

const (
	RegisterCachefctrlFieldFdoutquadShift = 7
	RegisterCachefctrlFieldFdoutquadMask  = 0x80
)

// GetFdoutquad When SPI1 accesses to flash or Ext_RAM, set this bit to enable 4-bm in DOUT phase.
func (r *RegisterCachefctrlType) GetFdoutquad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachefctrlFieldFdoutquadMask) != 0
}

// SetFdoutquad When SPI1 accesses to flash or Ext_RAM, set this bit to enable 4-bm in DOUT phase.
func (r *RegisterCachefctrlType) SetFdoutquad(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachefctrlFieldFdoutquadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachefctrlFieldFdoutquadMask)
	}
}

const (
	RegisterCachefctrlFieldFaddrquadShift = 8
	RegisterCachefctrlFieldFaddrquadMask  = 0x100
)

// GetFaddrquad When SPI1 accesses to flash or Ext_RAM, set this bit to enable 4-bm in ADDR phase.
func (r *RegisterCachefctrlType) GetFaddrquad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachefctrlFieldFaddrquadMask) != 0
}

// SetFaddrquad When SPI1 accesses to flash or Ext_RAM, set this bit to enable 4-bm in ADDR phase.
func (r *RegisterCachefctrlType) SetFaddrquad(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachefctrlFieldFaddrquadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachefctrlFieldFaddrquadMask)
	}
}

// RegisterFsmType SPI1 state machine(FSM) status register.
type RegisterFsmType uint32

func (r *RegisterFsmType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFsmType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFsmType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFsmType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFsmType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFsmFieldStShift = 0
	RegisterFsmFieldStMask  = 0x7
)

// GetSt The status of SPI1 state machine. 0: idle state(IDLE), 1: preparation state(PREP), 2: send command state(CMD), 3: send address state(ADDR), 4: red data state(DIN), 5:write data state(DOUT), 6: wait state(DUMMY), 7: done state(DONE).
func (r *RegisterFsmType) GetSt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFsmFieldStMask) >> RegisterFsmFieldStShift)
}

// RegisterW0Type SPI1 memory data buffer0
type RegisterW0Type uint32

func (r *RegisterW0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterW0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterW0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterW0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterW0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterW0FieldBuf0Shift = 0
	RegisterW0FieldBuf0Mask  = 0xffffffff
)

// GetBuf0 data buffer
func (r *RegisterW0Type) GetBuf0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterW0FieldBuf0Mask) >> RegisterW0FieldBuf0Shift)
}

// SetBuf0 data buffer
func (r *RegisterW0Type) SetBuf0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterW0FieldBuf0Mask)|(uint32(value)<<RegisterW0FieldBuf0Shift))
}

// RegisterW1Type SPI1 memory data buffer1
type RegisterW1Type uint32

func (r *RegisterW1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterW1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterW1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterW1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterW1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterW1FieldBuf1Shift = 0
	RegisterW1FieldBuf1Mask  = 0xffffffff
)

// GetBuf1 data buffer
func (r *RegisterW1Type) GetBuf1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterW1FieldBuf1Mask) >> RegisterW1FieldBuf1Shift)
}

// SetBuf1 data buffer
func (r *RegisterW1Type) SetBuf1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterW1FieldBuf1Mask)|(uint32(value)<<RegisterW1FieldBuf1Shift))
}

// RegisterW2Type SPI1 memory data buffer2
type RegisterW2Type uint32

func (r *RegisterW2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterW2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterW2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterW2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterW2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterW2FieldBuf2Shift = 0
	RegisterW2FieldBuf2Mask  = 0xffffffff
)

// GetBuf2 data buffer
func (r *RegisterW2Type) GetBuf2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterW2FieldBuf2Mask) >> RegisterW2FieldBuf2Shift)
}

// SetBuf2 data buffer
func (r *RegisterW2Type) SetBuf2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterW2FieldBuf2Mask)|(uint32(value)<<RegisterW2FieldBuf2Shift))
}

// RegisterW3Type SPI1 memory data buffer3
type RegisterW3Type uint32

func (r *RegisterW3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterW3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterW3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterW3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterW3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterW3FieldBuf3Shift = 0
	RegisterW3FieldBuf3Mask  = 0xffffffff
)

// GetBuf3 data buffer
func (r *RegisterW3Type) GetBuf3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterW3FieldBuf3Mask) >> RegisterW3FieldBuf3Shift)
}

// SetBuf3 data buffer
func (r *RegisterW3Type) SetBuf3(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterW3FieldBuf3Mask)|(uint32(value)<<RegisterW3FieldBuf3Shift))
}

// RegisterW4Type SPI1 memory data buffer4
type RegisterW4Type uint32

func (r *RegisterW4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterW4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterW4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterW4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterW4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterW4FieldBuf4Shift = 0
	RegisterW4FieldBuf4Mask  = 0xffffffff
)

// GetBuf4 data buffer
func (r *RegisterW4Type) GetBuf4() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterW4FieldBuf4Mask) >> RegisterW4FieldBuf4Shift)
}

// SetBuf4 data buffer
func (r *RegisterW4Type) SetBuf4(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterW4FieldBuf4Mask)|(uint32(value)<<RegisterW4FieldBuf4Shift))
}

// RegisterW5Type SPI1 memory data buffer5
type RegisterW5Type uint32

func (r *RegisterW5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterW5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterW5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterW5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterW5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterW5FieldBuf5Shift = 0
	RegisterW5FieldBuf5Mask  = 0xffffffff
)

// GetBuf5 data buffer
func (r *RegisterW5Type) GetBuf5() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterW5FieldBuf5Mask) >> RegisterW5FieldBuf5Shift)
}

// SetBuf5 data buffer
func (r *RegisterW5Type) SetBuf5(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterW5FieldBuf5Mask)|(uint32(value)<<RegisterW5FieldBuf5Shift))
}

// RegisterW6Type SPI1 memory data buffer6
type RegisterW6Type uint32

func (r *RegisterW6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterW6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterW6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterW6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterW6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterW6FieldBuf6Shift = 0
	RegisterW6FieldBuf6Mask  = 0xffffffff
)

// GetBuf6 data buffer
func (r *RegisterW6Type) GetBuf6() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterW6FieldBuf6Mask) >> RegisterW6FieldBuf6Shift)
}

// SetBuf6 data buffer
func (r *RegisterW6Type) SetBuf6(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterW6FieldBuf6Mask)|(uint32(value)<<RegisterW6FieldBuf6Shift))
}

// RegisterW7Type SPI1 memory data buffer7
type RegisterW7Type uint32

func (r *RegisterW7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterW7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterW7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterW7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterW7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterW7FieldBuf7Shift = 0
	RegisterW7FieldBuf7Mask  = 0xffffffff
)

// GetBuf7 data buffer
func (r *RegisterW7Type) GetBuf7() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterW7FieldBuf7Mask) >> RegisterW7FieldBuf7Shift)
}

// SetBuf7 data buffer
func (r *RegisterW7Type) SetBuf7(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterW7FieldBuf7Mask)|(uint32(value)<<RegisterW7FieldBuf7Shift))
}

// RegisterW8Type SPI1 memory data buffer8
type RegisterW8Type uint32

func (r *RegisterW8Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterW8Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterW8Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterW8Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterW8Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterW8FieldBuf8Shift = 0
	RegisterW8FieldBuf8Mask  = 0xffffffff
)

// GetBuf8 data buffer
func (r *RegisterW8Type) GetBuf8() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterW8FieldBuf8Mask) >> RegisterW8FieldBuf8Shift)
}

// SetBuf8 data buffer
func (r *RegisterW8Type) SetBuf8(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterW8FieldBuf8Mask)|(uint32(value)<<RegisterW8FieldBuf8Shift))
}

// RegisterW9Type SPI1 memory data buffer9
type RegisterW9Type uint32

func (r *RegisterW9Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterW9Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterW9Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterW9Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterW9Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterW9FieldBuf9Shift = 0
	RegisterW9FieldBuf9Mask  = 0xffffffff
)

// GetBuf9 data buffer
func (r *RegisterW9Type) GetBuf9() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterW9FieldBuf9Mask) >> RegisterW9FieldBuf9Shift)
}

// SetBuf9 data buffer
func (r *RegisterW9Type) SetBuf9(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterW9FieldBuf9Mask)|(uint32(value)<<RegisterW9FieldBuf9Shift))
}

// RegisterW10Type SPI1 memory data buffer10
type RegisterW10Type uint32

func (r *RegisterW10Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterW10Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterW10Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterW10Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterW10Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterW10FieldBuf10Shift = 0
	RegisterW10FieldBuf10Mask  = 0xffffffff
)

// GetBuf10 data buffer
func (r *RegisterW10Type) GetBuf10() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterW10FieldBuf10Mask) >> RegisterW10FieldBuf10Shift)
}

// SetBuf10 data buffer
func (r *RegisterW10Type) SetBuf10(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterW10FieldBuf10Mask)|(uint32(value)<<RegisterW10FieldBuf10Shift))
}

// RegisterW11Type SPI1 memory data buffer11
type RegisterW11Type uint32

func (r *RegisterW11Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterW11Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterW11Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterW11Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterW11Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterW11FieldBuf11Shift = 0
	RegisterW11FieldBuf11Mask  = 0xffffffff
)

// GetBuf11 data buffer
func (r *RegisterW11Type) GetBuf11() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterW11FieldBuf11Mask) >> RegisterW11FieldBuf11Shift)
}

// SetBuf11 data buffer
func (r *RegisterW11Type) SetBuf11(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterW11FieldBuf11Mask)|(uint32(value)<<RegisterW11FieldBuf11Shift))
}

// RegisterW12Type SPI1 memory data buffer12
type RegisterW12Type uint32

func (r *RegisterW12Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterW12Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterW12Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterW12Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterW12Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterW12FieldBuf12Shift = 0
	RegisterW12FieldBuf12Mask  = 0xffffffff
)

// GetBuf12 data buffer
func (r *RegisterW12Type) GetBuf12() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterW12FieldBuf12Mask) >> RegisterW12FieldBuf12Shift)
}

// SetBuf12 data buffer
func (r *RegisterW12Type) SetBuf12(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterW12FieldBuf12Mask)|(uint32(value)<<RegisterW12FieldBuf12Shift))
}

// RegisterW13Type SPI1 memory data buffer13
type RegisterW13Type uint32

func (r *RegisterW13Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterW13Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterW13Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterW13Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterW13Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterW13FieldBuf13Shift = 0
	RegisterW13FieldBuf13Mask  = 0xffffffff
)

// GetBuf13 data buffer
func (r *RegisterW13Type) GetBuf13() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterW13FieldBuf13Mask) >> RegisterW13FieldBuf13Shift)
}

// SetBuf13 data buffer
func (r *RegisterW13Type) SetBuf13(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterW13FieldBuf13Mask)|(uint32(value)<<RegisterW13FieldBuf13Shift))
}

// RegisterW14Type SPI1 memory data buffer14
type RegisterW14Type uint32

func (r *RegisterW14Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterW14Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterW14Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterW14Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterW14Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterW14FieldBuf14Shift = 0
	RegisterW14FieldBuf14Mask  = 0xffffffff
)

// GetBuf14 data buffer
func (r *RegisterW14Type) GetBuf14() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterW14FieldBuf14Mask) >> RegisterW14FieldBuf14Shift)
}

// SetBuf14 data buffer
func (r *RegisterW14Type) SetBuf14(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterW14FieldBuf14Mask)|(uint32(value)<<RegisterW14FieldBuf14Shift))
}

// RegisterW15Type SPI1 memory data buffer15
type RegisterW15Type uint32

func (r *RegisterW15Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterW15Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterW15Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterW15Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterW15Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterW15FieldBuf15Shift = 0
	RegisterW15FieldBuf15Mask  = 0xffffffff
)

// GetBuf15 data buffer
func (r *RegisterW15Type) GetBuf15() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterW15FieldBuf15Mask) >> RegisterW15FieldBuf15Shift)
}

// SetBuf15 data buffer
func (r *RegisterW15Type) SetBuf15(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterW15FieldBuf15Mask)|(uint32(value)<<RegisterW15FieldBuf15Shift))
}

// RegisterFlashwaitictrlType SPI1 wait idle control register
type RegisterFlashwaitictrlType uint32

func (r *RegisterFlashwaitictrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFlashwaitictrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFlashwaitictrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFlashwaitictrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFlashwaitictrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFlashwaitictrlFieldWaitienShift = 0
	RegisterFlashwaitictrlFieldWaitienMask  = 0x1
)

// GetWaitien Set this bit to enable auto-waiting flash idle operation when PP/SE/BE/CE/WRSR/PES command is sent.
func (r *RegisterFlashwaitictrlType) GetWaitien() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFlashwaitictrlFieldWaitienMask) != 0
}

// SetWaitien Set this bit to enable auto-waiting flash idle operation when PP/SE/BE/CE/WRSR/PES command is sent.
func (r *RegisterFlashwaitictrlType) SetWaitien(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFlashwaitictrlFieldWaitienMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFlashwaitictrlFieldWaitienMask)
	}
}

const (
	RegisterFlashwaitictrlFieldWaitidummyShift = 1
	RegisterFlashwaitictrlFieldWaitidummyMask  = 0x2
)

// GetWaitidummy Set this bit to enable DUMMY phase in auto wait flash idle transfer(RDSR).
func (r *RegisterFlashwaitictrlType) GetWaitidummy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFlashwaitictrlFieldWaitidummyMask) != 0
}

// SetWaitidummy Set this bit to enable DUMMY phase in auto wait flash idle transfer(RDSR).
func (r *RegisterFlashwaitictrlType) SetWaitidummy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFlashwaitictrlFieldWaitidummyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFlashwaitictrlFieldWaitidummyMask)
	}
}

const (
	RegisterFlashwaitictrlFieldWaiticmdShift = 2
	RegisterFlashwaitictrlFieldWaiticmdMask  = 0x3fc
)

// GetWaiticmd The command value of auto wait flash idle transfer(RDSR).
func (r *RegisterFlashwaitictrlType) GetWaiticmd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFlashwaitictrlFieldWaiticmdMask) >> RegisterFlashwaitictrlFieldWaiticmdShift)
}

// SetWaiticmd The command value of auto wait flash idle transfer(RDSR).
func (r *RegisterFlashwaitictrlType) SetWaiticmd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFlashwaitictrlFieldWaiticmdMask)|(uint32(value)<<RegisterFlashwaitictrlFieldWaiticmdShift))
}

const (
	RegisterFlashwaitictrlFieldWaitidummycyclelenShift = 10
	RegisterFlashwaitictrlFieldWaitidummycyclelenMask  = 0xfc00
)

// GetWaitidummycyclelen The dummy cycle length when wait flash idle(RDSR).
func (r *RegisterFlashwaitictrlType) GetWaitidummycyclelen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFlashwaitictrlFieldWaitidummycyclelenMask) >> RegisterFlashwaitictrlFieldWaitidummycyclelenShift)
}

// SetWaitidummycyclelen The dummy cycle length when wait flash idle(RDSR).
func (r *RegisterFlashwaitictrlType) SetWaitidummycyclelen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFlashwaitictrlFieldWaitidummycyclelenMask)|(uint32(value)<<RegisterFlashwaitictrlFieldWaitidummycyclelenShift))
}

// RegisterFlashsuscmdType SPI1 flash suspend control register
type RegisterFlashsuscmdType uint32

func (r *RegisterFlashsuscmdType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFlashsuscmdType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFlashsuscmdType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFlashsuscmdType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFlashsuscmdType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFlashsuscmdFieldFlashperShift = 0
	RegisterFlashsuscmdFieldFlashperMask  = 0x1
)

// GetFlashper program erase resume bit, program erase suspend operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable.
func (r *RegisterFlashsuscmdType) GetFlashper() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFlashsuscmdFieldFlashperMask) != 0
}

// SetFlashper program erase resume bit, program erase suspend operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable.
func (r *RegisterFlashsuscmdType) SetFlashper(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFlashsuscmdFieldFlashperMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFlashsuscmdFieldFlashperMask)
	}
}

const (
	RegisterFlashsuscmdFieldFlashpesShift = 1
	RegisterFlashsuscmdFieldFlashpesMask  = 0x2
)

// GetFlashpes program erase suspend bit, program erase suspend operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable.
func (r *RegisterFlashsuscmdType) GetFlashpes() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFlashsuscmdFieldFlashpesMask) != 0
}

// SetFlashpes program erase suspend bit, program erase suspend operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable.
func (r *RegisterFlashsuscmdType) SetFlashpes(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFlashsuscmdFieldFlashpesMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFlashsuscmdFieldFlashpesMask)
	}
}

const (
	RegisterFlashsuscmdFieldFlashperwaitenShift = 2
	RegisterFlashsuscmdFieldFlashperwaitenMask  = 0x4
)

// GetFlashperwaiten Set this bit to add delay time after program erase resume(PER) is sent.
func (r *RegisterFlashsuscmdType) GetFlashperwaiten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFlashsuscmdFieldFlashperwaitenMask) != 0
}

// SetFlashperwaiten Set this bit to add delay time after program erase resume(PER) is sent.
func (r *RegisterFlashsuscmdType) SetFlashperwaiten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFlashsuscmdFieldFlashperwaitenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFlashsuscmdFieldFlashperwaitenMask)
	}
}

const (
	RegisterFlashsuscmdFieldFlashpeswaitenShift = 3
	RegisterFlashsuscmdFieldFlashpeswaitenMask  = 0x8
)

// GetFlashpeswaiten Set this bit to add delay time after program erase suspend(PES) command is sent.
func (r *RegisterFlashsuscmdType) GetFlashpeswaiten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFlashsuscmdFieldFlashpeswaitenMask) != 0
}

// SetFlashpeswaiten Set this bit to add delay time after program erase suspend(PES) command is sent.
func (r *RegisterFlashsuscmdType) SetFlashpeswaiten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFlashsuscmdFieldFlashpeswaitenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFlashsuscmdFieldFlashpeswaitenMask)
	}
}

const (
	RegisterFlashsuscmdFieldPesperenShift = 4
	RegisterFlashsuscmdFieldPesperenMask  = 0x10
)

// GetPesperen Set this bit to enable PES transfer trigger PES transfer option.
func (r *RegisterFlashsuscmdType) GetPesperen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFlashsuscmdFieldPesperenMask) != 0
}

// SetPesperen Set this bit to enable PES transfer trigger PES transfer option.
func (r *RegisterFlashsuscmdType) SetPesperen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFlashsuscmdFieldPesperenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFlashsuscmdFieldPesperenMask)
	}
}

const (
	RegisterFlashsuscmdFieldPesridleenShift = 5
	RegisterFlashsuscmdFieldPesridleenMask  = 0x20
)

// GetPesridleen 1: Separate PER flash wait idle and PES flash wait idle. 0: Not separate.
func (r *RegisterFlashsuscmdType) GetPesridleen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFlashsuscmdFieldPesridleenMask) != 0
}

// SetPesridleen 1: Separate PER flash wait idle and PES flash wait idle. 0: Not separate.
func (r *RegisterFlashsuscmdType) SetPesridleen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFlashsuscmdFieldPesridleenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFlashsuscmdFieldPesridleenMask)
	}
}

// RegisterFlashsusctrlType SPI1 flash suspend command register
type RegisterFlashsusctrlType uint32

func (r *RegisterFlashsusctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFlashsusctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFlashsusctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFlashsusctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFlashsusctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFlashsusctrlFieldFlashpesenShift = 0
	RegisterFlashsusctrlFieldFlashpesenMask  = 0x1
)

// GetFlashpesen Set this bit to enable auto-suspend function.
func (r *RegisterFlashsusctrlType) GetFlashpesen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFlashsusctrlFieldFlashpesenMask) != 0
}

// SetFlashpesen Set this bit to enable auto-suspend function.
func (r *RegisterFlashsusctrlType) SetFlashpesen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFlashsusctrlFieldFlashpesenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFlashsusctrlFieldFlashpesenMask)
	}
}

const (
	RegisterFlashsusctrlFieldFlashpercommandShift = 1
	RegisterFlashsusctrlFieldFlashpercommandMask  = 0x1fe
)

// GetFlashpercommand Program/Erase resume command value.
func (r *RegisterFlashsusctrlType) GetFlashpercommand() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFlashsusctrlFieldFlashpercommandMask) >> RegisterFlashsusctrlFieldFlashpercommandShift)
}

// SetFlashpercommand Program/Erase resume command value.
func (r *RegisterFlashsusctrlType) SetFlashpercommand(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFlashsusctrlFieldFlashpercommandMask)|(uint32(value)<<RegisterFlashsusctrlFieldFlashpercommandShift))
}

const (
	RegisterFlashsusctrlFieldFlashpescommandShift = 9
	RegisterFlashsusctrlFieldFlashpescommandMask  = 0x1fe00
)

// GetFlashpescommand Program/Erase suspend command value.
func (r *RegisterFlashsusctrlType) GetFlashpescommand() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFlashsusctrlFieldFlashpescommandMask) >> RegisterFlashsusctrlFieldFlashpescommandShift)
}

// SetFlashpescommand Program/Erase suspend command value.
func (r *RegisterFlashsusctrlType) SetFlashpescommand(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFlashsusctrlFieldFlashpescommandMask)|(uint32(value)<<RegisterFlashsusctrlFieldFlashpescommandShift))
}

// RegisterSusstatusType SPI1 flash suspend status register
type RegisterSusstatusType uint32

func (r *RegisterSusstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSusstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSusstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSusstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSusstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSusstatusFieldFlashsusShift = 0
	RegisterSusstatusFieldFlashsusMask  = 0x1
)

// GetFlashsus The status of flash suspend. This bit is set when PES command is sent, and cleared when PER is sent. Only used in SPI1.
func (r *RegisterSusstatusType) GetFlashsus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSusstatusFieldFlashsusMask) != 0
}

// SetFlashsus The status of flash suspend. This bit is set when PES command is sent, and cleared when PER is sent. Only used in SPI1.
func (r *RegisterSusstatusType) SetFlashsus(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSusstatusFieldFlashsusMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSusstatusFieldFlashsusMask)
	}
}

const (
	RegisterSusstatusFieldFlashhpmdly256Shift = 2
	RegisterSusstatusFieldFlashhpmdly256Mask  = 0x4
)

// GetFlashhpmdly256 1: SPI1 waits (SPI_MEM_CS_HOLD_DELAY_RES[9:0] * 256) SPI_CLK cycles after HPM command is sent. 0: SPI1 waits (SPI_MEM_CS_HOLD_DELAY_RES[9:0] * 4) SPI_CLK cycles after HPM command is sent.
func (r *RegisterSusstatusType) GetFlashhpmdly256() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSusstatusFieldFlashhpmdly256Mask) != 0
}

// SetFlashhpmdly256 1: SPI1 waits (SPI_MEM_CS_HOLD_DELAY_RES[9:0] * 256) SPI_CLK cycles after HPM command is sent. 0: SPI1 waits (SPI_MEM_CS_HOLD_DELAY_RES[9:0] * 4) SPI_CLK cycles after HPM command is sent.
func (r *RegisterSusstatusType) SetFlashhpmdly256(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSusstatusFieldFlashhpmdly256Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSusstatusFieldFlashhpmdly256Mask)
	}
}

const (
	RegisterSusstatusFieldFlashresdly256Shift = 3
	RegisterSusstatusFieldFlashresdly256Mask  = 0x8
)

// GetFlashresdly256 1: SPI1 waits (SPI_MEM_CS_HOLD_DELAY_RES[9:0] * 256) SPI_CLK cycles after RES command is sent. 0: SPI1 waits (SPI_MEM_CS_HOLD_DELAY_RES[9:0] * 4) SPI_CLK cycles after RES command is sent.
func (r *RegisterSusstatusType) GetFlashresdly256() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSusstatusFieldFlashresdly256Mask) != 0
}

// SetFlashresdly256 1: SPI1 waits (SPI_MEM_CS_HOLD_DELAY_RES[9:0] * 256) SPI_CLK cycles after RES command is sent. 0: SPI1 waits (SPI_MEM_CS_HOLD_DELAY_RES[9:0] * 4) SPI_CLK cycles after RES command is sent.
func (r *RegisterSusstatusType) SetFlashresdly256(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSusstatusFieldFlashresdly256Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSusstatusFieldFlashresdly256Mask)
	}
}

const (
	RegisterSusstatusFieldFlashdpdly256Shift = 4
	RegisterSusstatusFieldFlashdpdly256Mask  = 0x10
)

// GetFlashdpdly256 1: SPI1 waits (SPI_MEM_CS_HOLD_DELAY_RES[9:0] * 256) SPI_CLK cycles after DP command is sent. 0: SPI1 waits (SPI_MEM_CS_HOLD_DELAY_RES[9:0] * 4) SPI_CLK cycles after DP command is sent.
func (r *RegisterSusstatusType) GetFlashdpdly256() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSusstatusFieldFlashdpdly256Mask) != 0
}

// SetFlashdpdly256 1: SPI1 waits (SPI_MEM_CS_HOLD_DELAY_RES[9:0] * 256) SPI_CLK cycles after DP command is sent. 0: SPI1 waits (SPI_MEM_CS_HOLD_DELAY_RES[9:0] * 4) SPI_CLK cycles after DP command is sent.
func (r *RegisterSusstatusType) SetFlashdpdly256(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSusstatusFieldFlashdpdly256Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSusstatusFieldFlashdpdly256Mask)
	}
}

const (
	RegisterSusstatusFieldFlashperdly256Shift = 5
	RegisterSusstatusFieldFlashperdly256Mask  = 0x20
)

// GetFlashperdly256 Valid when SPI_MEM_FLASH_PER_WAIT_EN is 1. 1: SPI1 waits (SPI_MEM_CS_HOLD_DELAY_RES[9:0] * 256) SPI_CLK cycles after PER command is sent. 0: SPI1 waits (SPI_MEM_CS_HOLD_DELAY_RES[9:0] * 4) SPI_CLK cycles after PER command is sent.
func (r *RegisterSusstatusType) GetFlashperdly256() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSusstatusFieldFlashperdly256Mask) != 0
}

// SetFlashperdly256 Valid when SPI_MEM_FLASH_PER_WAIT_EN is 1. 1: SPI1 waits (SPI_MEM_CS_HOLD_DELAY_RES[9:0] * 256) SPI_CLK cycles after PER command is sent. 0: SPI1 waits (SPI_MEM_CS_HOLD_DELAY_RES[9:0] * 4) SPI_CLK cycles after PER command is sent.
func (r *RegisterSusstatusType) SetFlashperdly256(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSusstatusFieldFlashperdly256Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSusstatusFieldFlashperdly256Mask)
	}
}

const (
	RegisterSusstatusFieldFlashpesdly256Shift = 6
	RegisterSusstatusFieldFlashpesdly256Mask  = 0x40
)

// GetFlashpesdly256 Valid when SPI_MEM_FLASH_PES_WAIT_EN is 1. 1: SPI1 waits (SPI_MEM_CS_HOLD_DELAY_RES[9:0] * 256) SPI_CLK cycles after PES command is sent. 0: SPI1 waits (SPI_MEM_CS_HOLD_DELAY_RES[9:0] * 4) SPI_CLK cycles after PES command is sent.
func (r *RegisterSusstatusType) GetFlashpesdly256() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSusstatusFieldFlashpesdly256Mask) != 0
}

// SetFlashpesdly256 Valid when SPI_MEM_FLASH_PES_WAIT_EN is 1. 1: SPI1 waits (SPI_MEM_CS_HOLD_DELAY_RES[9:0] * 256) SPI_CLK cycles after PES command is sent. 0: SPI1 waits (SPI_MEM_CS_HOLD_DELAY_RES[9:0] * 4) SPI_CLK cycles after PES command is sent.
func (r *RegisterSusstatusType) SetFlashpesdly256(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSusstatusFieldFlashpesdly256Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSusstatusFieldFlashpesdly256Mask)
	}
}

// RegisterTimingcaliType SPI1 timing compensation register when accesses to flash or Ext_RAM.
type RegisterTimingcaliType uint32

func (r *RegisterTimingcaliType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimingcaliType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimingcaliType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimingcaliType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimingcaliType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimingcaliFieldTimingcaliShift = 1
	RegisterTimingcaliFieldTimingcaliMask  = 0x2
)

// GetTimingcali Set this bit to add extra SPI_CLK cycles in DUMMY phase for all reading operations.
func (r *RegisterTimingcaliType) GetTimingcali() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimingcaliFieldTimingcaliMask) != 0
}

// SetTimingcali Set this bit to add extra SPI_CLK cycles in DUMMY phase for all reading operations.
func (r *RegisterTimingcaliType) SetTimingcali(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimingcaliFieldTimingcaliMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimingcaliFieldTimingcaliMask)
	}
}

const (
	RegisterTimingcaliFieldExtradummycyclelenShift = 2
	RegisterTimingcaliFieldExtradummycyclelenMask  = 0x1c
)

// GetExtradummycyclelen Extra SPI_CLK cycles added in DUMMY phase for timing compensation. Active when SPI_MEM_TIMING_CALI bit is set.
func (r *RegisterTimingcaliType) GetExtradummycyclelen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimingcaliFieldExtradummycyclelenMask) >> RegisterTimingcaliFieldExtradummycyclelenShift)
}

// SetExtradummycyclelen Extra SPI_CLK cycles added in DUMMY phase for timing compensation. Active when SPI_MEM_TIMING_CALI bit is set.
func (r *RegisterTimingcaliType) SetExtradummycyclelen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimingcaliFieldExtradummycyclelenMask)|(uint32(value)<<RegisterTimingcaliFieldExtradummycyclelenShift))
}

// RegisterDdrType SPI1 DDR control register
type RegisterDdrType uint32

func (r *RegisterDdrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDdrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDdrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDdrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDdrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDdrFieldSpifmemddrenShift = 0
	RegisterDdrFieldSpifmemddrenMask  = 0x1
)

// GetSpifmemddren 1: in DDR mode, 0: in SDR mode.
func (r *RegisterDdrType) GetSpifmemddren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDdrFieldSpifmemddrenMask) != 0
}

// SetSpifmemddren 1: in DDR mode, 0: in SDR mode.
func (r *RegisterDdrType) SetSpifmemddren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDdrFieldSpifmemddrenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDdrFieldSpifmemddrenMask)
	}
}

const (
	RegisterDdrFieldSpifmemvardummyShift = 1
	RegisterDdrFieldSpifmemvardummyMask  = 0x2
)

// GetSpifmemvardummy Set the bit to enable variable dummy cycle in DDRmode.
func (r *RegisterDdrType) GetSpifmemvardummy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDdrFieldSpifmemvardummyMask) != 0
}

// SetSpifmemvardummy Set the bit to enable variable dummy cycle in DDRmode.
func (r *RegisterDdrType) SetSpifmemvardummy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDdrFieldSpifmemvardummyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDdrFieldSpifmemvardummyMask)
	}
}

const (
	RegisterDdrFieldSpifmemddrrdatswpShift = 2
	RegisterDdrFieldSpifmemddrrdatswpMask  = 0x4
)

// GetSpifmemddrrdatswp Set the bit to reorder RX data of the word in DDR mode.
func (r *RegisterDdrType) GetSpifmemddrrdatswp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDdrFieldSpifmemddrrdatswpMask) != 0
}

// SetSpifmemddrrdatswp Set the bit to reorder RX data of the word in DDR mode.
func (r *RegisterDdrType) SetSpifmemddrrdatswp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDdrFieldSpifmemddrrdatswpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDdrFieldSpifmemddrrdatswpMask)
	}
}

const (
	RegisterDdrFieldSpifmemddrwdatswpShift = 3
	RegisterDdrFieldSpifmemddrwdatswpMask  = 0x8
)

// GetSpifmemddrwdatswp Set the bit to reorder TX data of the word in DDR mode.
func (r *RegisterDdrType) GetSpifmemddrwdatswp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDdrFieldSpifmemddrwdatswpMask) != 0
}

// SetSpifmemddrwdatswp Set the bit to reorder TX data of the word in DDR mode.
func (r *RegisterDdrType) SetSpifmemddrwdatswp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDdrFieldSpifmemddrwdatswpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDdrFieldSpifmemddrwdatswpMask)
	}
}

const (
	RegisterDdrFieldSpifmemddrcmddisShift = 4
	RegisterDdrFieldSpifmemddrcmddisMask  = 0x10
)

// GetSpifmemddrcmddis the bit is used to disable dual edge in command phase when DDR mode.
func (r *RegisterDdrType) GetSpifmemddrcmddis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDdrFieldSpifmemddrcmddisMask) != 0
}

// SetSpifmemddrcmddis the bit is used to disable dual edge in command phase when DDR mode.
func (r *RegisterDdrType) SetSpifmemddrcmddis(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDdrFieldSpifmemddrcmddisMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDdrFieldSpifmemddrcmddisMask)
	}
}

const (
	RegisterDdrFieldSpifmemoutminbytelenShift = 5
	RegisterDdrFieldSpifmemoutminbytelenMask  = 0xfe0
)

// GetSpifmemoutminbytelen It is the minimum output data length in the panda device.
func (r *RegisterDdrType) GetSpifmemoutminbytelen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDdrFieldSpifmemoutminbytelenMask) >> RegisterDdrFieldSpifmemoutminbytelenShift)
}

// SetSpifmemoutminbytelen It is the minimum output data length in the panda device.
func (r *RegisterDdrType) SetSpifmemoutminbytelen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDdrFieldSpifmemoutminbytelenMask)|(uint32(value)<<RegisterDdrFieldSpifmemoutminbytelenShift))
}

const (
	RegisterDdrFieldSpifmemusrddrdqsthdShift = 14
	RegisterDdrFieldSpifmemusrddrdqsthdMask  = 0x1fc000
)

// GetSpifmemusrddrdqsthd The delay number of data strobe which from memory based on SPI_CLK.
func (r *RegisterDdrType) GetSpifmemusrddrdqsthd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDdrFieldSpifmemusrddrdqsthdMask) >> RegisterDdrFieldSpifmemusrddrdqsthdShift)
}

// SetSpifmemusrddrdqsthd The delay number of data strobe which from memory based on SPI_CLK.
func (r *RegisterDdrType) SetSpifmemusrddrdqsthd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDdrFieldSpifmemusrddrdqsthdMask)|(uint32(value)<<RegisterDdrFieldSpifmemusrddrdqsthdShift))
}

const (
	RegisterDdrFieldSpifmemddrdqsloopShift = 21
	RegisterDdrFieldSpifmemddrdqsloopMask  = 0x200000
)

// GetSpifmemddrdqsloop 1: Use internal signal as data strobe, the strobe can not be delayed by input timing module. 0: Use input SPI_DQS signal from PAD as data strobe, the strobe can be delayed by input timing module
func (r *RegisterDdrType) GetSpifmemddrdqsloop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDdrFieldSpifmemddrdqsloopMask) != 0
}

// SetSpifmemddrdqsloop 1: Use internal signal as data strobe, the strobe can not be delayed by input timing module. 0: Use input SPI_DQS signal from PAD as data strobe, the strobe can be delayed by input timing module
func (r *RegisterDdrType) SetSpifmemddrdqsloop(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDdrFieldSpifmemddrdqsloopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDdrFieldSpifmemddrdqsloopMask)
	}
}

const (
	RegisterDdrFieldSpifmemddrdqsloopmodeShift = 22
	RegisterDdrFieldSpifmemddrdqsloopmodeMask  = 0x400000
)

// GetSpifmemddrdqsloopmode When SPI_FMEM_DDR_DQS_LOOP and SPI_FMEM_DDR_EN are set, 1: Use internal SPI_CLK as data strobe. 0: Use internal ~SPI_CLK as data strobe. Otherwise this bit is not active.
func (r *RegisterDdrType) GetSpifmemddrdqsloopmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDdrFieldSpifmemddrdqsloopmodeMask) != 0
}

// SetSpifmemddrdqsloopmode When SPI_FMEM_DDR_DQS_LOOP and SPI_FMEM_DDR_EN are set, 1: Use internal SPI_CLK as data strobe. 0: Use internal ~SPI_CLK as data strobe. Otherwise this bit is not active.
func (r *RegisterDdrType) SetSpifmemddrdqsloopmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDdrFieldSpifmemddrdqsloopmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDdrFieldSpifmemddrdqsloopmodeMask)
	}
}

const (
	RegisterDdrFieldSpifmemclkdiffenShift = 24
	RegisterDdrFieldSpifmemclkdiffenMask  = 0x1000000
)

// GetSpifmemclkdiffen Set this bit to enable the differential SPI_CLK#.
func (r *RegisterDdrType) GetSpifmemclkdiffen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDdrFieldSpifmemclkdiffenMask) != 0
}

// SetSpifmemclkdiffen Set this bit to enable the differential SPI_CLK#.
func (r *RegisterDdrType) SetSpifmemclkdiffen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDdrFieldSpifmemclkdiffenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDdrFieldSpifmemclkdiffenMask)
	}
}

const (
	RegisterDdrFieldSpifmemhyperbusmodeShift = 25
	RegisterDdrFieldSpifmemhyperbusmodeMask  = 0x2000000
)

// GetSpifmemhyperbusmode Set this bit to enable the SPI HyperBus mode.
func (r *RegisterDdrType) GetSpifmemhyperbusmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDdrFieldSpifmemhyperbusmodeMask) != 0
}

// SetSpifmemhyperbusmode Set this bit to enable the SPI HyperBus mode.
func (r *RegisterDdrType) SetSpifmemhyperbusmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDdrFieldSpifmemhyperbusmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDdrFieldSpifmemhyperbusmodeMask)
	}
}

const (
	RegisterDdrFieldSpifmemdqscainShift = 26
	RegisterDdrFieldSpifmemdqscainMask  = 0x4000000
)

// GetSpifmemdqscain Set this bit to enable the input of SPI_DQS signal in SPI phases of CMD and ADDR.
func (r *RegisterDdrType) GetSpifmemdqscain() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDdrFieldSpifmemdqscainMask) != 0
}

// SetSpifmemdqscain Set this bit to enable the input of SPI_DQS signal in SPI phases of CMD and ADDR.
func (r *RegisterDdrType) SetSpifmemdqscain(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDdrFieldSpifmemdqscainMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDdrFieldSpifmemdqscainMask)
	}
}

const (
	RegisterDdrFieldSpifmemhyperbusdummy2xShift = 27
	RegisterDdrFieldSpifmemhyperbusdummy2xMask  = 0x8000000
)

// GetSpifmemhyperbusdummy2x Set this bit to enable the vary dummy function in SPI HyperBus mode, when SPI0 accesses flash or SPI1 accesses flash or sram.
func (r *RegisterDdrType) GetSpifmemhyperbusdummy2x() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDdrFieldSpifmemhyperbusdummy2xMask) != 0
}

// SetSpifmemhyperbusdummy2x Set this bit to enable the vary dummy function in SPI HyperBus mode, when SPI0 accesses flash or SPI1 accesses flash or sram.
func (r *RegisterDdrType) SetSpifmemhyperbusdummy2x(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDdrFieldSpifmemhyperbusdummy2xMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDdrFieldSpifmemhyperbusdummy2xMask)
	}
}

const (
	RegisterDdrFieldSpifmemclkdiffinvShift = 28
	RegisterDdrFieldSpifmemclkdiffinvMask  = 0x10000000
)

// GetSpifmemclkdiffinv Set this bit to invert SPI_DIFF when accesses to flash. .
func (r *RegisterDdrType) GetSpifmemclkdiffinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDdrFieldSpifmemclkdiffinvMask) != 0
}

// SetSpifmemclkdiffinv Set this bit to invert SPI_DIFF when accesses to flash. .
func (r *RegisterDdrType) SetSpifmemclkdiffinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDdrFieldSpifmemclkdiffinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDdrFieldSpifmemclkdiffinvMask)
	}
}

const (
	RegisterDdrFieldSpifmemoctaramaddrShift = 29
	RegisterDdrFieldSpifmemoctaramaddrMask  = 0x20000000
)

// GetSpifmemoctaramaddr Set this bit to enable octa_ram address out when accesses to flash, which means ADDR_OUT[31:0] = {spi_usr_addr_value[25:4], 6'd0, spi_usr_addr_value[3:1], 1'b0}.
func (r *RegisterDdrType) GetSpifmemoctaramaddr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDdrFieldSpifmemoctaramaddrMask) != 0
}

// SetSpifmemoctaramaddr Set this bit to enable octa_ram address out when accesses to flash, which means ADDR_OUT[31:0] = {spi_usr_addr_value[25:4], 6'd0, spi_usr_addr_value[3:1], 1'b0}.
func (r *RegisterDdrType) SetSpifmemoctaramaddr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDdrFieldSpifmemoctaramaddrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDdrFieldSpifmemoctaramaddrMask)
	}
}

const (
	RegisterDdrFieldSpifmemhyperbuscaShift = 30
	RegisterDdrFieldSpifmemhyperbuscaMask  = 0x40000000
)

// GetSpifmemhyperbusca Set this bit to enable HyperRAM address out when accesses to flash, which means ADDR_OUT[31:0] = {spi_usr_addr_value[19:4], 13'd0, spi_usr_addr_value[3:1]}.
func (r *RegisterDdrType) GetSpifmemhyperbusca() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDdrFieldSpifmemhyperbuscaMask) != 0
}

// SetSpifmemhyperbusca Set this bit to enable HyperRAM address out when accesses to flash, which means ADDR_OUT[31:0] = {spi_usr_addr_value[19:4], 13'd0, spi_usr_addr_value[3:1]}.
func (r *RegisterDdrType) SetSpifmemhyperbusca(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDdrFieldSpifmemhyperbuscaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDdrFieldSpifmemhyperbuscaMask)
	}
}

// RegisterClockgateType SPI1 clk_gate register
type RegisterClockgateType uint32

func (r *RegisterClockgateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClockgateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClockgateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClockgateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClockgateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClockgateFieldClkenShift = 0
	RegisterClockgateFieldClkenMask  = 0x1
)

// GetClken Register clock gate enable signal. 1: Enable. 0: Disable.
func (r *RegisterClockgateType) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClockgateFieldClkenMask) != 0
}

// SetClken Register clock gate enable signal. 1: Enable. 0: Disable.
func (r *RegisterClockgateType) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClockgateFieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClockgateFieldClkenMask)
	}
}

// RegisterIntenaType SPI1 interrupt enable register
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
	RegisterIntenaFieldPerendintenaShift = 0
	RegisterIntenaFieldPerendintenaMask  = 0x1
)

// GetPerendintena The enable bit for SPI_MEM_PER_END_INT interrupt.
func (r *RegisterIntenaType) GetPerendintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldPerendintenaMask) != 0
}

// SetPerendintena The enable bit for SPI_MEM_PER_END_INT interrupt.
func (r *RegisterIntenaType) SetPerendintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldPerendintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldPerendintenaMask)
	}
}

const (
	RegisterIntenaFieldPesendintenaShift = 1
	RegisterIntenaFieldPesendintenaMask  = 0x2
)

// GetPesendintena The enable bit for SPI_MEM_PES_END_INT interrupt.
func (r *RegisterIntenaType) GetPesendintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldPesendintenaMask) != 0
}

// SetPesendintena The enable bit for SPI_MEM_PES_END_INT interrupt.
func (r *RegisterIntenaType) SetPesendintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldPesendintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldPesendintenaMask)
	}
}

const (
	RegisterIntenaFieldTotaltransendintenaShift = 2
	RegisterIntenaFieldTotaltransendintenaMask  = 0x4
)

// GetTotaltransendintena The enable bit for SPI_MEM_TOTAL_TRANS_END_INT interrupt.
func (r *RegisterIntenaType) GetTotaltransendintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTotaltransendintenaMask) != 0
}

// SetTotaltransendintena The enable bit for SPI_MEM_TOTAL_TRANS_END_INT interrupt.
func (r *RegisterIntenaType) SetTotaltransendintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTotaltransendintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTotaltransendintenaMask)
	}
}

const (
	RegisterIntenaFieldBrownoutintenaShift = 3
	RegisterIntenaFieldBrownoutintenaMask  = 0x8
)

// GetBrownoutintena The enable bit for SPI_MEM_BROWN_OUT_INT interrupt.
func (r *RegisterIntenaType) GetBrownoutintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldBrownoutintenaMask) != 0
}

// SetBrownoutintena The enable bit for SPI_MEM_BROWN_OUT_INT interrupt.
func (r *RegisterIntenaType) SetBrownoutintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldBrownoutintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldBrownoutintenaMask)
	}
}

// RegisterIntclrType SPI1 interrupt clear register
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
	RegisterIntclrFieldPerendintclrShift = 0
	RegisterIntclrFieldPerendintclrMask  = 0x1
)

// SetPerendintclr The clear bit for SPI_MEM_PER_END_INT interrupt.
func (r *RegisterIntclrType) SetPerendintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldPerendintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldPerendintclrMask)
	}
}

const (
	RegisterIntclrFieldPesendintclrShift = 1
	RegisterIntclrFieldPesendintclrMask  = 0x2
)

// SetPesendintclr The clear bit for SPI_MEM_PES_END_INT interrupt.
func (r *RegisterIntclrType) SetPesendintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldPesendintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldPesendintclrMask)
	}
}

const (
	RegisterIntclrFieldTotaltransendintclrShift = 2
	RegisterIntclrFieldTotaltransendintclrMask  = 0x4
)

// SetTotaltransendintclr The clear bit for SPI_MEM_TOTAL_TRANS_END_INT interrupt.
func (r *RegisterIntclrType) SetTotaltransendintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldTotaltransendintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldTotaltransendintclrMask)
	}
}

const (
	RegisterIntclrFieldBrownoutintclrShift = 3
	RegisterIntclrFieldBrownoutintclrMask  = 0x8
)

// SetBrownoutintclr The status bit for SPI_MEM_BROWN_OUT_INT interrupt.
func (r *RegisterIntclrType) SetBrownoutintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldBrownoutintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldBrownoutintclrMask)
	}
}

// RegisterIntrawType SPI1 interrupt raw register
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
	RegisterIntrawFieldPerendintrawShift = 0
	RegisterIntrawFieldPerendintrawMask  = 0x1
)

// GetPerendintraw The raw bit for SPI_MEM_PER_END_INT interrupt. 1: Triggered when Auto Resume command (0x7A) is sent and flash is resumed successfully. 0: Others.
func (r *RegisterIntrawType) GetPerendintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldPerendintrawMask) != 0
}

// SetPerendintraw The raw bit for SPI_MEM_PER_END_INT interrupt. 1: Triggered when Auto Resume command (0x7A) is sent and flash is resumed successfully. 0: Others.
func (r *RegisterIntrawType) SetPerendintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldPerendintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldPerendintrawMask)
	}
}

const (
	RegisterIntrawFieldPesendintrawShift = 1
	RegisterIntrawFieldPesendintrawMask  = 0x2
)

// GetPesendintraw The raw bit for SPI_MEM_PES_END_INT interrupt.1: Triggered when Auto Suspend command (0x75) is sent and flash is suspended successfully. 0: Others.
func (r *RegisterIntrawType) GetPesendintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldPesendintrawMask) != 0
}

// SetPesendintraw The raw bit for SPI_MEM_PES_END_INT interrupt.1: Triggered when Auto Suspend command (0x75) is sent and flash is suspended successfully. 0: Others.
func (r *RegisterIntrawType) SetPesendintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldPesendintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldPesendintrawMask)
	}
}

const (
	RegisterIntrawFieldTotaltransendintrawShift = 2
	RegisterIntrawFieldTotaltransendintrawMask  = 0x4
)

// GetTotaltransendintraw The raw bit for SPI_MEM_TOTAL_TRANS_END_INT interrupt. 1: Triggered when SPI1 transfer is done and flash is already idle. When WRSR/PP/SE/BE/CE is sent and PES/PER command is sent, this bit is set when WRSR/PP/SE/BE/CE is success. 0: Others.
func (r *RegisterIntrawType) GetTotaltransendintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTotaltransendintrawMask) != 0
}

// SetTotaltransendintraw The raw bit for SPI_MEM_TOTAL_TRANS_END_INT interrupt. 1: Triggered when SPI1 transfer is done and flash is already idle. When WRSR/PP/SE/BE/CE is sent and PES/PER command is sent, this bit is set when WRSR/PP/SE/BE/CE is success. 0: Others.
func (r *RegisterIntrawType) SetTotaltransendintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldTotaltransendintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldTotaltransendintrawMask)
	}
}

const (
	RegisterIntrawFieldBrownoutintrawShift = 3
	RegisterIntrawFieldBrownoutintrawMask  = 0x8
)

// GetBrownoutintraw The raw bit for SPI_MEM_BROWN_OUT_INT interrupt. 1: Triggered condition is that chip is loosing power and RTC module sends out brown out close flash request to SPI1. After SPI1 sends out suspend command to flash, this interrupt is triggered and MSPI returns to idle state. 0: Others.
func (r *RegisterIntrawType) GetBrownoutintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldBrownoutintrawMask) != 0
}

// SetBrownoutintraw The raw bit for SPI_MEM_BROWN_OUT_INT interrupt. 1: Triggered condition is that chip is loosing power and RTC module sends out brown out close flash request to SPI1. After SPI1 sends out suspend command to flash, this interrupt is triggered and MSPI returns to idle state. 0: Others.
func (r *RegisterIntrawType) SetBrownoutintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldBrownoutintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldBrownoutintrawMask)
	}
}

// RegisterIntstType SPI1 interrupt status register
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
	RegisterIntstFieldPerendintstShift = 0
	RegisterIntstFieldPerendintstMask  = 0x1
)

// GetPerendintst The status bit for SPI_MEM_PER_END_INT interrupt.
func (r *RegisterIntstType) GetPerendintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldPerendintstMask) != 0
}

const (
	RegisterIntstFieldPesendintstShift = 1
	RegisterIntstFieldPesendintstMask  = 0x2
)

// GetPesendintst The status bit for SPI_MEM_PES_END_INT interrupt.
func (r *RegisterIntstType) GetPesendintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldPesendintstMask) != 0
}

const (
	RegisterIntstFieldTotaltransendintstShift = 2
	RegisterIntstFieldTotaltransendintstMask  = 0x4
)

// GetTotaltransendintst The status bit for SPI_MEM_TOTAL_TRANS_END_INT interrupt.
func (r *RegisterIntstType) GetTotaltransendintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTotaltransendintstMask) != 0
}

const (
	RegisterIntstFieldBrownoutintstShift = 3
	RegisterIntstFieldBrownoutintstMask  = 0x8
)

// GetBrownoutintst The status bit for SPI_MEM_BROWN_OUT_INT interrupt.
func (r *RegisterIntstType) GetBrownoutintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldBrownoutintstMask) != 0
}

// RegisterDateType SPI0 version control register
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
	RegisterDateFieldDateMask  = 0xfffffff
)

// GetDate SPI register version.
func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}

// SetDate SPI register version.
func (r *RegisterDateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldDateMask)|(uint32(value)<<RegisterDateFieldDateShift))
}
