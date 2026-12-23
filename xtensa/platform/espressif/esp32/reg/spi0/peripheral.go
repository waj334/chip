//go:build xtensa && lx6 && atomics && (esp32 || esp32qemu)

package spi0

import (
	"unsafe"
	"volatile"
)

var (
	Spi0 = (*_spi0)(unsafe.Pointer(uintptr(0x3ff43000)))
	Spi1 = (*_spi0)(unsafe.Pointer(uintptr(0x3ff42000)))
	Spi2 = (*_spi0)(unsafe.Pointer(uintptr(0x3ff64000)))
	Spi3 = (*_spi0)(unsafe.Pointer(uintptr(0x3ff65000)))

	Instances = [4]*_spi0{
		Spi0,
		Spi1,
		Spi2,
		Spi3,
	}
)

type _spi0 struct {
	Cmd              RegisterCmdType
	Addr             RegisterAddrType
	Ctrl             RegisterCtrlType
	Ctrl1            RegisterCtrl1Type
	Rdstatus         RegisterRdstatusType
	Ctrl2            RegisterCtrl2Type
	Clock            RegisterClockType
	User             RegisterUserType
	User1            RegisterUser1Type
	User2            RegisterUser2Type
	Mosidlen         RegisterMosidlenType
	Misodlen         RegisterMisodlenType
	Slvwrstatus      RegisterSlvwrstatusType
	Pin              RegisterPinType
	Slave            RegisterSlaveType
	Slave1           RegisterSlave1Type
	Slave2           RegisterSlave2Type
	Slave3           RegisterSlave3Type
	Slvwrbufdlen     RegisterSlvwrbufdlenType
	Slvrdbufdlen     RegisterSlvrdbufdlenType
	Cachefctrl       RegisterCachefctrlType
	Cachesctrl       RegisterCachesctrlType
	Sramcmd          RegisterSramcmdType
	Sramdrdcmd       RegisterSramdrdcmdType
	Sramdwrcmd       RegisterSramdwrcmdType
	Slvrdbit         RegisterSlvrdbitType
	_                [24]byte
	W0               RegisterW0Type
	W1               RegisterW1Type
	W2               RegisterW2Type
	W3               RegisterW3Type
	W4               RegisterW4Type
	W5               RegisterW5Type
	W6               RegisterW6Type
	W7               RegisterW7Type
	W8               RegisterW8Type
	W9               RegisterW9Type
	W10              RegisterW10Type
	W11              RegisterW11Type
	W12              RegisterW12Type
	W13              RegisterW13Type
	W14              RegisterW14Type
	W15              RegisterW15Type
	Txcrc            RegisterTxcrcType
	_                [44]byte
	Ext0             RegisterExt0Type
	Ext1             RegisterExt1Type
	Ext2             RegisterExt2Type
	Ext3             RegisterExt3Type
	Dmaconf          RegisterDmaconfType
	Dmaoutlink       RegisterDmaoutlinkType
	Dmainlink        RegisterDmainlinkType
	Dmastatus        RegisterDmastatusType
	Dmaintena        RegisterDmaintenaType
	Dmaintraw        RegisterDmaintrawType
	Dmaintst         RegisterDmaintstType
	Dmaintclr        RegisterDmaintclrType
	Inerreofdesaddr  RegisterInerreofdesaddrType
	Insuceofdesaddr  RegisterInsuceofdesaddrType
	Inlinkdscr       RegisterInlinkdscrType
	Inlinkdscrbf0    RegisterInlinkdscrbf0Type
	Inlinkdscrbf1    RegisterInlinkdscrbf1Type
	Outeofbfrdesaddr RegisterOuteofbfrdesaddrType
	Outeofdesaddr    RegisterOuteofdesaddrType
	Outlinkdscr      RegisterOutlinkdscrType
	Outlinkdscrbf0   RegisterOutlinkdscrbf0Type
	Outlinkdscrbf1   RegisterOutlinkdscrbf1Type
	Dmarstatus       RegisterDmarstatusType
	Dmatstatus       RegisterDmatstatusType
	_                [684]byte
	Date             RegisterDateType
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
	RegisterCmdFieldFlashperShift = 16
	RegisterCmdFieldFlashperMask  = 0x10000
)

// GetFlashper program erase resume bit program erase suspend operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable.
func (r *RegisterCmdType) GetFlashper() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmdFieldFlashperMask) != 0
}

// SetFlashper program erase resume bit program erase suspend operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable.
func (r *RegisterCmdType) SetFlashper(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCmdFieldFlashperMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCmdFieldFlashperMask)
	}
}

const (
	RegisterCmdFieldFlashpesShift = 17
	RegisterCmdFieldFlashpesMask  = 0x20000
)

// GetFlashpes program erase suspend bit program erase suspend operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable.
func (r *RegisterCmdType) GetFlashpes() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmdFieldFlashpesMask) != 0
}

// SetFlashpes program erase suspend bit program erase suspend operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable.
func (r *RegisterCmdType) SetFlashpes(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCmdFieldFlashpesMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCmdFieldFlashpesMask)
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

// GetFlashres This bit combined with reg_resandres bit releases Flash from the power-down state or high performance mode and obtains the devices ID. The bit will be cleared once the operation done.1: enable 0: disable.
func (r *RegisterCmdType) GetFlashres() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmdFieldFlashresMask) != 0
}

// SetFlashres This bit combined with reg_resandres bit releases Flash from the power-down state or high performance mode and obtains the devices ID. The bit will be cleared once the operation done.1: enable 0: disable.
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

// GetFlashbe Block erase enable. A 64KB block is erased via SPI command D8H. Block erase operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable.
func (r *RegisterCmdType) GetFlashbe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmdFieldFlashbeMask) != 0
}

// SetFlashbe Block erase enable. A 64KB block is erased via SPI command D8H. Block erase operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable.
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

// GetFlashse Sector erase enable. A 4KB sector is erased via SPI command 20H. Sector erase operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable.
func (r *RegisterCmdType) GetFlashse() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmdFieldFlashseMask) != 0
}

// SetFlashse Sector erase enable. A 4KB sector is erased via SPI command 20H. Sector erase operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable.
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

// GetFlashpp Page program enable(1 byte ~256 bytes data to be programmed). Page program operation will be triggered when the bit is set. The bit will be cleared once the operation done .1: enable 0: disable.
func (r *RegisterCmdType) GetFlashpp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmdFieldFlashppMask) != 0
}

// SetFlashpp Page program enable(1 byte ~256 bytes data to be programmed). Page program operation will be triggered when the bit is set. The bit will be cleared once the operation done .1: enable 0: disable.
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
	RegisterCtrlFieldFcscrcenShift = 10
	RegisterCtrlFieldFcscrcenMask  = 0x400
)

// GetFcscrcen For SPI1 initialize crc32 module before writing encrypted data to flash. Active low.
func (r *RegisterCtrlType) GetFcscrcen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldFcscrcenMask) != 0
}

// SetFcscrcen For SPI1 initialize crc32 module before writing encrypted data to flash. Active low.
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

// GetTxcrcen For SPI1 enable crc32 when writing encrypted data to flash. 1: enable 0:disable
func (r *RegisterCtrlType) GetTxcrcen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldTxcrcenMask) != 0
}

// SetTxcrcen For SPI1 enable crc32 when writing encrypted data to flash. 1: enable 0:disable
func (r *RegisterCtrlType) SetTxcrcen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldTxcrcenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldTxcrcenMask)
	}
}

const (
	RegisterCtrlFieldWaitflashidleenShift = 12
	RegisterCtrlFieldWaitflashidleenMask  = 0x1000
)

// GetWaitflashidleen wait flash idle when program flash or erase flash. 1: enable 0: disable.
func (r *RegisterCtrlType) GetWaitflashidleen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldWaitflashidleenMask) != 0
}

// SetWaitflashidleen wait flash idle when program flash or erase flash. 1: enable 0: disable.
func (r *RegisterCtrlType) SetWaitflashidleen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldWaitflashidleenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldWaitflashidleenMask)
	}
}

const (
	RegisterCtrlFieldFastrdmodeShift = 13
	RegisterCtrlFieldFastrdmodeMask  = 0x2000
)

// GetFastrdmode This bit enable the bits: spi_fread_qio spi_fread_dio spi_fread_qout and spi_fread_dout. 1: enable 0: disable.
func (r *RegisterCtrlType) GetFastrdmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldFastrdmodeMask) != 0
}

// SetFastrdmode This bit enable the bits: spi_fread_qio spi_fread_dio spi_fread_qout and spi_fread_dout. 1: enable 0: disable.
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

// GetFreaddual In the read operations read-data phase apply 2 signals. 1: enable 0: disable.
func (r *RegisterCtrlType) GetFreaddual() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldFreaddualMask) != 0
}

// SetFreaddual In the read operations read-data phase apply 2 signals. 1: enable 0: disable.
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

// GetResandres The Device ID is read out to SPI_RD_STATUS register, this bit combine with spi_flash_res bit. 1: enable 0: disable.
func (r *RegisterCtrlType) GetResandres() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldResandresMask) != 0
}

// SetResandres The Device ID is read out to SPI_RD_STATUS register, this bit combine with spi_flash_res bit. 1: enable 0: disable.
func (r *RegisterCtrlType) SetResandres(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldResandresMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldResandresMask)
	}
}

const (
	RegisterCtrlFieldFreadquadShift = 20
	RegisterCtrlFieldFreadquadMask  = 0x100000
)

// GetFreadquad In the read operations read-data phase apply 4 signals. 1: enable 0: disable.
func (r *RegisterCtrlType) GetFreadquad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldFreadquadMask) != 0
}

// SetFreadquad In the read operations read-data phase apply 4 signals. 1: enable 0: disable.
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

// GetWp Write protect signal output when SPI is idle. 1: output high 0: output low.
func (r *RegisterCtrlType) GetWp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldWpMask) != 0
}

// SetWp Write protect signal output when SPI is idle. 1: output high 0: output low.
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

// GetWrsr2b two bytes data will be written to status register when it is set. 1: enable 0: disable.
func (r *RegisterCtrlType) GetWrsr2b() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldWrsr2bMask) != 0
}

// SetWrsr2b two bytes data will be written to status register when it is set. 1: enable 0: disable.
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

// GetFreaddio In the read operations address phase and read-data phase apply 2 signals. 1: enable 0: disable.
func (r *RegisterCtrlType) GetFreaddio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldFreaddioMask) != 0
}

// SetFreaddio In the read operations address phase and read-data phase apply 2 signals. 1: enable 0: disable.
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

// GetFreadqio In the read operations address phase and read-data phase apply 4 signals. 1: enable 0: disable.
func (r *RegisterCtrlType) GetFreadqio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldFreadqioMask) != 0
}

// SetFreadqio In the read operations address phase and read-data phase apply 4 signals. 1: enable 0: disable.
func (r *RegisterCtrlType) SetFreadqio(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldFreadqioMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldFreadqioMask)
	}
}

const (
	RegisterCtrlFieldRdbitorderShift = 25
	RegisterCtrlFieldRdbitorderMask  = 0x2000000
)

// GetRdbitorder In read-data (MISO) phase 1: LSB first 0: MSB first
func (r *RegisterCtrlType) GetRdbitorder() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldRdbitorderMask) != 0
}

// SetRdbitorder In read-data (MISO) phase 1: LSB first 0: MSB first
func (r *RegisterCtrlType) SetRdbitorder(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldRdbitorderMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldRdbitorderMask)
	}
}

const (
	RegisterCtrlFieldWrbitorderShift = 26
	RegisterCtrlFieldWrbitorderMask  = 0x4000000
)

// GetWrbitorder In command address write-data (MOSI) phases 1: LSB firs 0: MSB first
func (r *RegisterCtrlType) GetWrbitorder() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldWrbitorderMask) != 0
}

// SetWrbitorder In command address write-data (MOSI) phases 1: LSB firs 0: MSB first
func (r *RegisterCtrlType) SetWrbitorder(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldWrbitorderMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldWrbitorderMask)
	}
}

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
	RegisterCtrl1FieldCsholddelayresShift = 16
	RegisterCtrl1FieldCsholddelayresMask  = 0xfff0000
)

// GetCsholddelayres Delay cycles of resume Flash when resume Flash is enable by spi clock.
func (r *RegisterCtrl1Type) GetCsholddelayres() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1FieldCsholddelayresMask) >> RegisterCtrl1FieldCsholddelayresShift)
}

// SetCsholddelayres Delay cycles of resume Flash when resume Flash is enable by spi clock.
func (r *RegisterCtrl1Type) SetCsholddelayres(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1FieldCsholddelayresMask)|(uint32(value)<<RegisterCtrl1FieldCsholddelayresShift))
}

const (
	RegisterCtrl1FieldCsholddelayShift = 28
	RegisterCtrl1FieldCsholddelayMask  = 0xf0000000
)

// GetCsholddelay SPI cs signal is delayed by spi clock cycles
func (r *RegisterCtrl1Type) GetCsholddelay() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1FieldCsholddelayMask) >> RegisterCtrl1FieldCsholddelayShift)
}

// SetCsholddelay SPI cs signal is delayed by spi clock cycles
func (r *RegisterCtrl1Type) SetCsholddelay(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1FieldCsholddelayMask)|(uint32(value)<<RegisterCtrl1FieldCsholddelayShift))
}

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

// GetStatus In the slave mode, it is the status for master to read out.
func (r *RegisterRdstatusType) GetStatus() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRdstatusFieldStatusMask) >> RegisterRdstatusFieldStatusShift)
}

// SetStatus In the slave mode, it is the status for master to read out.
func (r *RegisterRdstatusType) SetStatus(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRdstatusFieldStatusMask)|(uint32(value)<<RegisterRdstatusFieldStatusShift))
}

const (
	RegisterRdstatusFieldWbmodeShift = 16
	RegisterRdstatusFieldWbmodeMask  = 0xff0000
)

// GetWbmode Mode bits in the flash fast read mode, it is combined with spi_fastrd_mode bit.
func (r *RegisterRdstatusType) GetWbmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdstatusFieldWbmodeMask) >> RegisterRdstatusFieldWbmodeShift)
}

// SetWbmode Mode bits in the flash fast read mode, it is combined with spi_fastrd_mode bit.
func (r *RegisterRdstatusType) SetWbmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRdstatusFieldWbmodeMask)|(uint32(value)<<RegisterRdstatusFieldWbmodeShift))
}

const (
	RegisterRdstatusFieldStatusextShift = 24
	RegisterRdstatusFieldStatusextMask  = 0xff000000
)

// GetStatusext In the slave mode,it is the status for master to read out.
func (r *RegisterRdstatusType) GetStatusext() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdstatusFieldStatusextMask) >> RegisterRdstatusFieldStatusextShift)
}

// SetStatusext In the slave mode,it is the status for master to read out.
func (r *RegisterRdstatusType) SetStatusext(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRdstatusFieldStatusextMask)|(uint32(value)<<RegisterRdstatusFieldStatusextShift))
}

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
	RegisterCtrl2FieldSetuptimeShift = 0
	RegisterCtrl2FieldSetuptimeMask  = 0xf
)

// GetSetuptime (cycles-1) of ¡°prepare¡± phase by spi clock, this bits combined with spi_cs_setup bit.
func (r *RegisterCtrl2Type) GetSetuptime() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2FieldSetuptimeMask) >> RegisterCtrl2FieldSetuptimeShift)
}

// SetSetuptime (cycles-1) of ¡°prepare¡± phase by spi clock, this bits combined with spi_cs_setup bit.
func (r *RegisterCtrl2Type) SetSetuptime(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrl2FieldSetuptimeMask)|(uint32(value)<<RegisterCtrl2FieldSetuptimeShift))
}

const (
	RegisterCtrl2FieldHoldtimeShift = 4
	RegisterCtrl2FieldHoldtimeMask  = 0xf0
)

// GetHoldtime delay cycles of cs pin by spi clock, this bits combined with spi_cs_hold bit.
func (r *RegisterCtrl2Type) GetHoldtime() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2FieldHoldtimeMask) >> RegisterCtrl2FieldHoldtimeShift)
}

// SetHoldtime delay cycles of cs pin by spi clock, this bits combined with spi_cs_hold bit.
func (r *RegisterCtrl2Type) SetHoldtime(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrl2FieldHoldtimeMask)|(uint32(value)<<RegisterCtrl2FieldHoldtimeShift))
}

const (
	RegisterCtrl2FieldCkoutlowmodeShift = 8
	RegisterCtrl2FieldCkoutlowmodeMask  = 0xf00
)

// GetCkoutlowmode modify spi clock duty ratio when the value is lager than 8, the bits are combined with spi_clkcnt_N bits and spi_clkcnt_L bits.
func (r *RegisterCtrl2Type) GetCkoutlowmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2FieldCkoutlowmodeMask) >> RegisterCtrl2FieldCkoutlowmodeShift)
}

// SetCkoutlowmode modify spi clock duty ratio when the value is lager than 8, the bits are combined with spi_clkcnt_N bits and spi_clkcnt_L bits.
func (r *RegisterCtrl2Type) SetCkoutlowmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrl2FieldCkoutlowmodeMask)|(uint32(value)<<RegisterCtrl2FieldCkoutlowmodeShift))
}

const (
	RegisterCtrl2FieldCkouthighmodeShift = 12
	RegisterCtrl2FieldCkouthighmodeMask  = 0xf000
)

// GetCkouthighmode modify spi clock duty ratio when the value is lager than 8, the bits are combined with spi_clkcnt_N bits and spi_clkcnt_H bits.
func (r *RegisterCtrl2Type) GetCkouthighmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2FieldCkouthighmodeMask) >> RegisterCtrl2FieldCkouthighmodeShift)
}

// SetCkouthighmode modify spi clock duty ratio when the value is lager than 8, the bits are combined with spi_clkcnt_N bits and spi_clkcnt_H bits.
func (r *RegisterCtrl2Type) SetCkouthighmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrl2FieldCkouthighmodeMask)|(uint32(value)<<RegisterCtrl2FieldCkouthighmodeShift))
}

const (
	RegisterCtrl2FieldMisodelaymodeShift = 16
	RegisterCtrl2FieldMisodelaymodeMask  = 0x30000
)

// GetMisodelaymode MISO signals are delayed by spi_clk. 0: zero 1: if spi_ck_out_edge or spi_ck_i_edge is set 1 delayed by half cycle else delayed by one cycle 2: if spi_ck_out_edge or spi_ck_i_edge is set 1 delayed by one cycle else delayed by half cycle 3: delayed one cycle
func (r *RegisterCtrl2Type) GetMisodelaymode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2FieldMisodelaymodeMask) >> RegisterCtrl2FieldMisodelaymodeShift)
}

// SetMisodelaymode MISO signals are delayed by spi_clk. 0: zero 1: if spi_ck_out_edge or spi_ck_i_edge is set 1 delayed by half cycle else delayed by one cycle 2: if spi_ck_out_edge or spi_ck_i_edge is set 1 delayed by one cycle else delayed by half cycle 3: delayed one cycle
func (r *RegisterCtrl2Type) SetMisodelaymode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrl2FieldMisodelaymodeMask)|(uint32(value)<<RegisterCtrl2FieldMisodelaymodeShift))
}

const (
	RegisterCtrl2FieldMisodelaynumShift = 18
	RegisterCtrl2FieldMisodelaynumMask  = 0x1c0000
)

// GetMisodelaynum MISO signals are delayed by system clock cycles
func (r *RegisterCtrl2Type) GetMisodelaynum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2FieldMisodelaynumMask) >> RegisterCtrl2FieldMisodelaynumShift)
}

// SetMisodelaynum MISO signals are delayed by system clock cycles
func (r *RegisterCtrl2Type) SetMisodelaynum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrl2FieldMisodelaynumMask)|(uint32(value)<<RegisterCtrl2FieldMisodelaynumShift))
}

const (
	RegisterCtrl2FieldMosidelaymodeShift = 21
	RegisterCtrl2FieldMosidelaymodeMask  = 0x600000
)

// GetMosidelaymode MOSI signals are delayed by spi_clk. 0: zero 1: if spi_ck_out_edge or spi_ck_i_edge is set 1 delayed by half cycle else delayed by one cycle 2: if spi_ck_out_edge or spi_ck_i_edge is set 1 delayed by one cycle else delayed by half cycle 3: delayed one cycle
func (r *RegisterCtrl2Type) GetMosidelaymode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2FieldMosidelaymodeMask) >> RegisterCtrl2FieldMosidelaymodeShift)
}

// SetMosidelaymode MOSI signals are delayed by spi_clk. 0: zero 1: if spi_ck_out_edge or spi_ck_i_edge is set 1 delayed by half cycle else delayed by one cycle 2: if spi_ck_out_edge or spi_ck_i_edge is set 1 delayed by one cycle else delayed by half cycle 3: delayed one cycle
func (r *RegisterCtrl2Type) SetMosidelaymode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrl2FieldMosidelaymodeMask)|(uint32(value)<<RegisterCtrl2FieldMosidelaymodeShift))
}

const (
	RegisterCtrl2FieldMosidelaynumShift = 23
	RegisterCtrl2FieldMosidelaynumMask  = 0x3800000
)

// GetMosidelaynum MOSI signals are delayed by system clock cycles
func (r *RegisterCtrl2Type) GetMosidelaynum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2FieldMosidelaynumMask) >> RegisterCtrl2FieldMosidelaynumShift)
}

// SetMosidelaynum MOSI signals are delayed by system clock cycles
func (r *RegisterCtrl2Type) SetMosidelaynum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrl2FieldMosidelaynumMask)|(uint32(value)<<RegisterCtrl2FieldMosidelaynumShift))
}

const (
	RegisterCtrl2FieldCsdelaymodeShift = 26
	RegisterCtrl2FieldCsdelaymodeMask  = 0xc000000
)

// GetCsdelaymode spi_cs signal is delayed by spi_clk . 0: zero 1: if spi_ck_out_edge or spi_ck_i_edge is set 1 delayed by half cycle else delayed by one cycle 2: if spi_ck_out_edge or spi_ck_i_edge is set 1 delayed by one cycle else delayed by half cycle 3: delayed one cycle
func (r *RegisterCtrl2Type) GetCsdelaymode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2FieldCsdelaymodeMask) >> RegisterCtrl2FieldCsdelaymodeShift)
}

// SetCsdelaymode spi_cs signal is delayed by spi_clk . 0: zero 1: if spi_ck_out_edge or spi_ck_i_edge is set 1 delayed by half cycle else delayed by one cycle 2: if spi_ck_out_edge or spi_ck_i_edge is set 1 delayed by one cycle else delayed by half cycle 3: delayed one cycle
func (r *RegisterCtrl2Type) SetCsdelaymode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrl2FieldCsdelaymodeMask)|(uint32(value)<<RegisterCtrl2FieldCsdelaymodeShift))
}

const (
	RegisterCtrl2FieldCsdelaynumShift = 28
	RegisterCtrl2FieldCsdelaynumMask  = 0xf0000000
)

// GetCsdelaynum spi_cs signal is delayed by system clock cycles
func (r *RegisterCtrl2Type) GetCsdelaynum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2FieldCsdelaynumMask) >> RegisterCtrl2FieldCsdelaynumShift)
}

// SetCsdelaynum spi_cs signal is delayed by system clock cycles
func (r *RegisterCtrl2Type) SetCsdelaynum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrl2FieldCsdelaynumMask)|(uint32(value)<<RegisterCtrl2FieldCsdelaynumShift))
}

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
	RegisterClockFieldClkcntlMask  = 0x3f
)

// GetClkcntl In the master mode it must be equal to spi_clkcnt_N. In the slave mode it must be 0.
func (r *RegisterClockType) GetClkcntl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClockFieldClkcntlMask) >> RegisterClockFieldClkcntlShift)
}

// SetClkcntl In the master mode it must be equal to spi_clkcnt_N. In the slave mode it must be 0.
func (r *RegisterClockType) SetClkcntl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClockFieldClkcntlMask)|(uint32(value)<<RegisterClockFieldClkcntlShift))
}

const (
	RegisterClockFieldClkcnthShift = 6
	RegisterClockFieldClkcnthMask  = 0xfc0
)

// GetClkcnth In the master mode it must be floor((spi_clkcnt_N+1)/2-1). In the slave mode it must be 0.
func (r *RegisterClockType) GetClkcnth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClockFieldClkcnthMask) >> RegisterClockFieldClkcnthShift)
}

// SetClkcnth In the master mode it must be floor((spi_clkcnt_N+1)/2-1). In the slave mode it must be 0.
func (r *RegisterClockType) SetClkcnth(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClockFieldClkcnthMask)|(uint32(value)<<RegisterClockFieldClkcnthShift))
}

const (
	RegisterClockFieldClkcntnShift = 12
	RegisterClockFieldClkcntnMask  = 0x3f000
)

// GetClkcntn In the master mode it is the divider of spi_clk. So spi_clk frequency is system/(spi_clkdiv_pre+1)/(spi_clkcnt_N+1)
func (r *RegisterClockType) GetClkcntn() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClockFieldClkcntnMask) >> RegisterClockFieldClkcntnShift)
}

// SetClkcntn In the master mode it is the divider of spi_clk. So spi_clk frequency is system/(spi_clkdiv_pre+1)/(spi_clkcnt_N+1)
func (r *RegisterClockType) SetClkcntn(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClockFieldClkcntnMask)|(uint32(value)<<RegisterClockFieldClkcntnShift))
}

const (
	RegisterClockFieldClkdivpreShift = 18
	RegisterClockFieldClkdivpreMask  = 0x7ffc0000
)

// GetClkdivpre In the master mode it is pre-divider of spi_clk.
func (r *RegisterClockType) GetClkdivpre() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterClockFieldClkdivpreMask) >> RegisterClockFieldClkdivpreShift)
}

// SetClkdivpre In the master mode it is pre-divider of spi_clk.
func (r *RegisterClockType) SetClkdivpre(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClockFieldClkdivpreMask)|(uint32(value)<<RegisterClockFieldClkdivpreShift))
}

const (
	RegisterClockFieldClkequsysclkShift = 31
	RegisterClockFieldClkequsysclkMask  = 0x80000000
)

// GetClkequsysclk In the master mode 1: spi_clk is eqaul to system 0: spi_clk is divided from system clock.
func (r *RegisterClockType) GetClkequsysclk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClockFieldClkequsysclkMask) != 0
}

// SetClkequsysclk In the master mode 1: spi_clk is eqaul to system 0: spi_clk is divided from system clock.
func (r *RegisterClockType) SetClkequsysclk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClockFieldClkequsysclkMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClockFieldClkequsysclkMask)
	}
}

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
	RegisterUserFieldDoutdinShift = 0
	RegisterUserFieldDoutdinMask  = 0x1
)

// GetDoutdin Set the bit to enable full duplex communication. 1: enable 0: disable.
func (r *RegisterUserType) GetDoutdin() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldDoutdinMask) != 0
}

// SetDoutdin Set the bit to enable full duplex communication. 1: enable 0: disable.
func (r *RegisterUserType) SetDoutdin(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUserFieldDoutdinMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUserFieldDoutdinMask)
	}
}

const (
	RegisterUserFieldCsholdShift = 4
	RegisterUserFieldCsholdMask  = 0x10
)

// GetCshold spi cs keep low when spi is in ¡°done¡± phase. 1: enable 0: disable.
func (r *RegisterUserType) GetCshold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldCsholdMask) != 0
}

// SetCshold spi cs keep low when spi is in ¡°done¡± phase. 1: enable 0: disable.
func (r *RegisterUserType) SetCshold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUserFieldCsholdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUserFieldCsholdMask)
	}
}

const (
	RegisterUserFieldCssetupShift = 5
	RegisterUserFieldCssetupMask  = 0x20
)

// GetCssetup spi cs is enable when spi is in ¡°prepare¡± phase. 1: enable 0: disable.
func (r *RegisterUserType) GetCssetup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldCssetupMask) != 0
}

// SetCssetup spi cs is enable when spi is in ¡°prepare¡± phase. 1: enable 0: disable.
func (r *RegisterUserType) SetCssetup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUserFieldCssetupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUserFieldCssetupMask)
	}
}

const (
	RegisterUserFieldCkiedgeShift = 6
	RegisterUserFieldCkiedgeMask  = 0x40
)

// GetCkiedge In the slave mode the bit is same as spi_ck_out_edge in master mode. It is combined with spi_miso_delay_mode bits.
func (r *RegisterUserType) GetCkiedge() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldCkiedgeMask) != 0
}

// SetCkiedge In the slave mode the bit is same as spi_ck_out_edge in master mode. It is combined with spi_miso_delay_mode bits.
func (r *RegisterUserType) SetCkiedge(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUserFieldCkiedgeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUserFieldCkiedgeMask)
	}
}

const (
	RegisterUserFieldCkoutedgeShift = 7
	RegisterUserFieldCkoutedgeMask  = 0x80
)

// GetCkoutedge the bit combined with spi_mosi_delay_mode bits to set mosi signal delay mode.
func (r *RegisterUserType) GetCkoutedge() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldCkoutedgeMask) != 0
}

// SetCkoutedge the bit combined with spi_mosi_delay_mode bits to set mosi signal delay mode.
func (r *RegisterUserType) SetCkoutedge(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUserFieldCkoutedgeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUserFieldCkoutedgeMask)
	}
}

const (
	RegisterUserFieldRdbyteorderShift = 10
	RegisterUserFieldRdbyteorderMask  = 0x400
)

// GetRdbyteorder In read-data (MISO) phase 1: big-endian 0: little_endian
func (r *RegisterUserType) GetRdbyteorder() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldRdbyteorderMask) != 0
}

// SetRdbyteorder In read-data (MISO) phase 1: big-endian 0: little_endian
func (r *RegisterUserType) SetRdbyteorder(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUserFieldRdbyteorderMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUserFieldRdbyteorderMask)
	}
}

const (
	RegisterUserFieldWrbyteorderShift = 11
	RegisterUserFieldWrbyteorderMask  = 0x800
)

// GetWrbyteorder In command address write-data (MOSI) phases 1: big-endian 0: litte_endian
func (r *RegisterUserType) GetWrbyteorder() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldWrbyteorderMask) != 0
}

// SetWrbyteorder In command address write-data (MOSI) phases 1: big-endian 0: litte_endian
func (r *RegisterUserType) SetWrbyteorder(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUserFieldWrbyteorderMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUserFieldWrbyteorderMask)
	}
}

const (
	RegisterUserFieldFwritedualShift = 12
	RegisterUserFieldFwritedualMask  = 0x1000
)

// GetFwritedual In the write operations read-data phase apply 2 signals
func (r *RegisterUserType) GetFwritedual() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldFwritedualMask) != 0
}

// SetFwritedual In the write operations read-data phase apply 2 signals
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

// GetFwritequad In the write operations read-data phase apply 4 signals
func (r *RegisterUserType) GetFwritequad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldFwritequadMask) != 0
}

// SetFwritequad In the write operations read-data phase apply 4 signals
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

// GetFwritedio In the write operations address phase and read-data phase apply 2 signals.
func (r *RegisterUserType) GetFwritedio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldFwritedioMask) != 0
}

// SetFwritedio In the write operations address phase and read-data phase apply 2 signals.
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

// GetFwriteqio In the write operations address phase and read-data phase apply 4 signals.
func (r *RegisterUserType) GetFwriteqio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldFwriteqioMask) != 0
}

// SetFwriteqio In the write operations address phase and read-data phase apply 4 signals.
func (r *RegisterUserType) SetFwriteqio(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUserFieldFwriteqioMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUserFieldFwriteqioMask)
	}
}

const (
	RegisterUserFieldSioShift = 16
	RegisterUserFieldSioMask  = 0x10000
)

// GetSio Set the bit to enable 3-line half duplex communication mosi and miso signals share the same pin. 1: enable 0: disable.
func (r *RegisterUserType) GetSio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldSioMask) != 0
}

// SetSio Set the bit to enable 3-line half duplex communication mosi and miso signals share the same pin. 1: enable 0: disable.
func (r *RegisterUserType) SetSio(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUserFieldSioMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUserFieldSioMask)
	}
}

const (
	RegisterUserFieldUsrholdpolShift = 17
	RegisterUserFieldUsrholdpolMask  = 0x20000
)

// GetUsrholdpol It is combined with hold bits to set the polarity of spi hold line 1: spi will be held when spi hold line is high 0: spi will be held when spi hold line is low
func (r *RegisterUserType) GetUsrholdpol() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldUsrholdpolMask) != 0
}

// SetUsrholdpol It is combined with hold bits to set the polarity of spi hold line 1: spi will be held when spi hold line is high 0: spi will be held when spi hold line is low
func (r *RegisterUserType) SetUsrholdpol(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUserFieldUsrholdpolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUserFieldUsrholdpolMask)
	}
}

const (
	RegisterUserFieldUsrdoutholdShift = 18
	RegisterUserFieldUsrdoutholdMask  = 0x40000
)

// GetUsrdouthold spi is hold at data out state the bit combined with spi_usr_hold_pol bit.
func (r *RegisterUserType) GetUsrdouthold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldUsrdoutholdMask) != 0
}

// SetUsrdouthold spi is hold at data out state the bit combined with spi_usr_hold_pol bit.
func (r *RegisterUserType) SetUsrdouthold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUserFieldUsrdoutholdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUserFieldUsrdoutholdMask)
	}
}

const (
	RegisterUserFieldUsrdinholdShift = 19
	RegisterUserFieldUsrdinholdMask  = 0x80000
)

// GetUsrdinhold spi is hold at data in state the bit combined with spi_usr_hold_pol bit.
func (r *RegisterUserType) GetUsrdinhold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldUsrdinholdMask) != 0
}

// SetUsrdinhold spi is hold at data in state the bit combined with spi_usr_hold_pol bit.
func (r *RegisterUserType) SetUsrdinhold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUserFieldUsrdinholdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUserFieldUsrdinholdMask)
	}
}

const (
	RegisterUserFieldUsrdummyholdShift = 20
	RegisterUserFieldUsrdummyholdMask  = 0x100000
)

// GetUsrdummyhold spi is hold at dummy state the bit combined with spi_usr_hold_pol bit.
func (r *RegisterUserType) GetUsrdummyhold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldUsrdummyholdMask) != 0
}

// SetUsrdummyhold spi is hold at dummy state the bit combined with spi_usr_hold_pol bit.
func (r *RegisterUserType) SetUsrdummyhold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUserFieldUsrdummyholdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUserFieldUsrdummyholdMask)
	}
}

const (
	RegisterUserFieldUsraddrholdShift = 21
	RegisterUserFieldUsraddrholdMask  = 0x200000
)

// GetUsraddrhold spi is hold at address state the bit combined with spi_usr_hold_pol bit.
func (r *RegisterUserType) GetUsraddrhold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldUsraddrholdMask) != 0
}

// SetUsraddrhold spi is hold at address state the bit combined with spi_usr_hold_pol bit.
func (r *RegisterUserType) SetUsraddrhold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUserFieldUsraddrholdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUserFieldUsraddrholdMask)
	}
}

const (
	RegisterUserFieldUsrcmdholdShift = 22
	RegisterUserFieldUsrcmdholdMask  = 0x400000
)

// GetUsrcmdhold spi is hold at command state the bit combined with spi_usr_hold_pol bit.
func (r *RegisterUserType) GetUsrcmdhold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldUsrcmdholdMask) != 0
}

// SetUsrcmdhold spi is hold at command state the bit combined with spi_usr_hold_pol bit.
func (r *RegisterUserType) SetUsrcmdhold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUserFieldUsrcmdholdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUserFieldUsrcmdholdMask)
	}
}

const (
	RegisterUserFieldUsrprepholdShift = 23
	RegisterUserFieldUsrprepholdMask  = 0x800000
)

// GetUsrprephold spi is hold at prepare state the bit combined with spi_usr_hold_pol bit.
func (r *RegisterUserType) GetUsrprephold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldUsrprepholdMask) != 0
}

// SetUsrprephold spi is hold at prepare state the bit combined with spi_usr_hold_pol bit.
func (r *RegisterUserType) SetUsrprephold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUserFieldUsrprepholdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUserFieldUsrprepholdMask)
	}
}

const (
	RegisterUserFieldUsrmisohighpartShift = 24
	RegisterUserFieldUsrmisohighpartMask  = 0x1000000
)

// GetUsrmisohighpart read-data phase only access to high-part of the buffer spi_w8~spi_w15. 1: enable 0: disable.
func (r *RegisterUserType) GetUsrmisohighpart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldUsrmisohighpartMask) != 0
}

// SetUsrmisohighpart read-data phase only access to high-part of the buffer spi_w8~spi_w15. 1: enable 0: disable.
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

// GetUsrmosihighpart write-data phase only access to high-part of the buffer spi_w8~spi_w15. 1: enable 0: disable.
func (r *RegisterUserType) GetUsrmosihighpart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldUsrmosihighpartMask) != 0
}

// SetUsrmosihighpart write-data phase only access to high-part of the buffer spi_w8~spi_w15. 1: enable 0: disable.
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

// GetUsrdummyidle spi clock is disable in dummy phase when the bit is enable.
func (r *RegisterUserType) GetUsrdummyidle() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldUsrdummyidleMask) != 0
}

// SetUsrdummyidle spi clock is disable in dummy phase when the bit is enable.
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

// GetUsrmosi This bit enable the write-data phase of an operation.
func (r *RegisterUserType) GetUsrmosi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldUsrmosiMask) != 0
}

// SetUsrmosi This bit enable the write-data phase of an operation.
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

// GetUsrmiso This bit enable the read-data phase of an operation.
func (r *RegisterUserType) GetUsrmiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldUsrmisoMask) != 0
}

// SetUsrmiso This bit enable the read-data phase of an operation.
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

// GetUsrdummy This bit enable the dummy phase of an operation.
func (r *RegisterUserType) GetUsrdummy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldUsrdummyMask) != 0
}

// SetUsrdummy This bit enable the dummy phase of an operation.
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

// GetUsraddr This bit enable the address phase of an operation.
func (r *RegisterUserType) GetUsraddr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldUsraddrMask) != 0
}

// SetUsraddr This bit enable the address phase of an operation.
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

// GetUsrcommand This bit enable the command phase of an operation.
func (r *RegisterUserType) GetUsrcommand() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldUsrcommandMask) != 0
}

// SetUsrcommand This bit enable the command phase of an operation.
func (r *RegisterUserType) SetUsrcommand(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUserFieldUsrcommandMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUserFieldUsrcommandMask)
	}
}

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
	RegisterUser1FieldUsrdummycyclelenMask  = 0xff
)

// GetUsrdummycyclelen The length in spi_clk cycles of dummy phase. The register value shall be (cycle_num-1).
func (r *RegisterUser1Type) GetUsrdummycyclelen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUser1FieldUsrdummycyclelenMask) >> RegisterUser1FieldUsrdummycyclelenShift)
}

// SetUsrdummycyclelen The length in spi_clk cycles of dummy phase. The register value shall be (cycle_num-1).
func (r *RegisterUser1Type) SetUsrdummycyclelen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUser1FieldUsrdummycyclelenMask)|(uint32(value)<<RegisterUser1FieldUsrdummycyclelenShift))
}

const (
	RegisterUser1FieldUsraddrbitlenShift = 26
	RegisterUser1FieldUsraddrbitlenMask  = 0xfc000000
)

// GetUsraddrbitlen The length in bits of address phase. The register value shall be (bit_num-1).
func (r *RegisterUser1Type) GetUsraddrbitlen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUser1FieldUsraddrbitlenMask) >> RegisterUser1FieldUsraddrbitlenShift)
}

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

// GetUsrcommandvalue The value of command.
func (r *RegisterUser2Type) GetUsrcommandvalue() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterUser2FieldUsrcommandvalueMask) >> RegisterUser2FieldUsrcommandvalueShift)
}

// SetUsrcommandvalue The value of command.
func (r *RegisterUser2Type) SetUsrcommandvalue(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUser2FieldUsrcommandvalueMask)|(uint32(value)<<RegisterUser2FieldUsrcommandvalueShift))
}

const (
	RegisterUser2FieldUsrcommandbitlenShift = 28
	RegisterUser2FieldUsrcommandbitlenMask  = 0xf0000000
)

// GetUsrcommandbitlen The length in bits of command phase. The register value shall be (bit_num-1)
func (r *RegisterUser2Type) GetUsrcommandbitlen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUser2FieldUsrcommandbitlenMask) >> RegisterUser2FieldUsrcommandbitlenShift)
}

// SetUsrcommandbitlen The length in bits of command phase. The register value shall be (bit_num-1)
func (r *RegisterUser2Type) SetUsrcommandbitlen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUser2FieldUsrcommandbitlenMask)|(uint32(value)<<RegisterUser2FieldUsrcommandbitlenShift))
}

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
	RegisterMosidlenFieldUsrmosidbitlenMask  = 0xffffff
)

// GetUsrmosidbitlen The length in bits of write-data. The register value shall be (bit_num-1).
func (r *RegisterMosidlenType) GetUsrmosidbitlen() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterMosidlenFieldUsrmosidbitlenMask) >> RegisterMosidlenFieldUsrmosidbitlenShift)
}

// SetUsrmosidbitlen The length in bits of write-data. The register value shall be (bit_num-1).
func (r *RegisterMosidlenType) SetUsrmosidbitlen(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMosidlenFieldUsrmosidbitlenMask)|(uint32(value)<<RegisterMosidlenFieldUsrmosidbitlenShift))
}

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
	RegisterMisodlenFieldUsrmisodbitlenMask  = 0xffffff
)

// GetUsrmisodbitlen The length in bits of read-data. The register value shall be (bit_num-1).
func (r *RegisterMisodlenType) GetUsrmisodbitlen() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterMisodlenFieldUsrmisodbitlenMask) >> RegisterMisodlenFieldUsrmisodbitlenShift)
}

// SetUsrmisodbitlen The length in bits of read-data. The register value shall be (bit_num-1).
func (r *RegisterMisodlenType) SetUsrmisodbitlen(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisodlenFieldUsrmisodbitlenMask)|(uint32(value)<<RegisterMisodlenFieldUsrmisodbitlenShift))
}

type RegisterSlvwrstatusType uint32

func (r *RegisterSlvwrstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSlvwrstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSlvwrstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSlvwrstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSlvwrstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSlvwrstatusFieldSlvwrstShift = 0
	RegisterSlvwrstatusFieldSlvwrstMask  = 0xffffffff
)

// GetSlvwrst In the slave mode this register are the status register for the master to write into. In the master mode this register are the higher 32bits in the 64 bits address condition.
func (r *RegisterSlvwrstatusType) GetSlvwrst() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSlvwrstatusFieldSlvwrstMask) >> RegisterSlvwrstatusFieldSlvwrstShift)
}

// SetSlvwrst In the slave mode this register are the status register for the master to write into. In the master mode this register are the higher 32bits in the 64 bits address condition.
func (r *RegisterSlvwrstatusType) SetSlvwrst(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSlvwrstatusFieldSlvwrstMask)|(uint32(value)<<RegisterSlvwrstatusFieldSlvwrstShift))
}

type RegisterPinType uint32

func (r *RegisterPinType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPinType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPinType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPinType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPinType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPinFieldCs0disShift = 0
	RegisterPinFieldCs0disMask  = 0x1
)

// GetCs0dis SPI CS0 pin enable, 1: disable CS0, 0: spi_cs0 signal is from/to CS0 pin
func (r *RegisterPinType) GetCs0dis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPinFieldCs0disMask) != 0
}

// SetCs0dis SPI CS0 pin enable, 1: disable CS0, 0: spi_cs0 signal is from/to CS0 pin
func (r *RegisterPinType) SetCs0dis(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPinFieldCs0disMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPinFieldCs0disMask)
	}
}

const (
	RegisterPinFieldCs1disShift = 1
	RegisterPinFieldCs1disMask  = 0x2
)

// GetCs1dis SPI CS1 pin enable, 1: disable CS1, 0: spi_cs1 signal is from/to CS1 pin
func (r *RegisterPinType) GetCs1dis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPinFieldCs1disMask) != 0
}

// SetCs1dis SPI CS1 pin enable, 1: disable CS1, 0: spi_cs1 signal is from/to CS1 pin
func (r *RegisterPinType) SetCs1dis(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPinFieldCs1disMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPinFieldCs1disMask)
	}
}

const (
	RegisterPinFieldCs2disShift = 2
	RegisterPinFieldCs2disMask  = 0x4
)

// GetCs2dis SPI CS2 pin enable, 1: disable CS2, 0: spi_cs2 signal is from/to CS2 pin
func (r *RegisterPinType) GetCs2dis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPinFieldCs2disMask) != 0
}

// SetCs2dis SPI CS2 pin enable, 1: disable CS2, 0: spi_cs2 signal is from/to CS2 pin
func (r *RegisterPinType) SetCs2dis(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPinFieldCs2disMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPinFieldCs2disMask)
	}
}

const (
	RegisterPinFieldCkdisShift = 5
	RegisterPinFieldCkdisMask  = 0x20
)

// GetCkdis 1: spi clk out disable 0: spi clk out enable
func (r *RegisterPinType) GetCkdis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPinFieldCkdisMask) != 0
}

// SetCkdis 1: spi clk out disable 0: spi clk out enable
func (r *RegisterPinType) SetCkdis(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPinFieldCkdisMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPinFieldCkdisMask)
	}
}

const (
	RegisterPinFieldMastercspolShift = 6
	RegisterPinFieldMastercspolMask  = 0x1c0
)

// GetMastercspol In the master mode the bits are the polarity of spi cs line the value is equivalent to spi_cs ^ spi_master_cs_pol.
func (r *RegisterPinType) GetMastercspol() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPinFieldMastercspolMask) >> RegisterPinFieldMastercspolShift)
}

// SetMastercspol In the master mode the bits are the polarity of spi cs line the value is equivalent to spi_cs ^ spi_master_cs_pol.
func (r *RegisterPinType) SetMastercspol(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPinFieldMastercspolMask)|(uint32(value)<<RegisterPinFieldMastercspolShift))
}

const (
	RegisterPinFieldMasterckselShift = 11
	RegisterPinFieldMasterckselMask  = 0x3800
)

// GetMastercksel In the master mode spi cs line is enable as spi clk it is combined with spi_cs0_dis spi_cs1_dis spi_cs2_dis.
func (r *RegisterPinType) GetMastercksel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPinFieldMasterckselMask) >> RegisterPinFieldMasterckselShift)
}

// SetMastercksel In the master mode spi cs line is enable as spi clk it is combined with spi_cs0_dis spi_cs1_dis spi_cs2_dis.
func (r *RegisterPinType) SetMastercksel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPinFieldMasterckselMask)|(uint32(value)<<RegisterPinFieldMasterckselShift))
}

const (
	RegisterPinFieldCkidleedgeShift = 29
	RegisterPinFieldCkidleedgeMask  = 0x20000000
)

// GetCkidleedge 1: spi clk line is high when idle 0: spi clk line is low when idle
func (r *RegisterPinType) GetCkidleedge() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPinFieldCkidleedgeMask) != 0
}

// SetCkidleedge 1: spi clk line is high when idle 0: spi clk line is low when idle
func (r *RegisterPinType) SetCkidleedge(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPinFieldCkidleedgeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPinFieldCkidleedgeMask)
	}
}

const (
	RegisterPinFieldCskeepactiveShift = 30
	RegisterPinFieldCskeepactiveMask  = 0x40000000
)

// GetCskeepactive spi cs line keep low when the bit is set.
func (r *RegisterPinType) GetCskeepactive() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPinFieldCskeepactiveMask) != 0
}

// SetCskeepactive spi cs line keep low when the bit is set.
func (r *RegisterPinType) SetCskeepactive(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPinFieldCskeepactiveMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPinFieldCskeepactiveMask)
	}
}

type RegisterSlaveType uint32

func (r *RegisterSlaveType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSlaveType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSlaveType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSlaveType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSlaveType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSlaveFieldSlvrdbufdoneShift = 0
	RegisterSlaveFieldSlvrdbufdoneMask  = 0x1
)

// GetSlvrdbufdone The interrupt raw bit for the completion of read-buffer operation in the slave mode.
func (r *RegisterSlaveType) GetSlvrdbufdone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlaveFieldSlvrdbufdoneMask) != 0
}

// SetSlvrdbufdone The interrupt raw bit for the completion of read-buffer operation in the slave mode.
func (r *RegisterSlaveType) SetSlvrdbufdone(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlaveFieldSlvrdbufdoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlaveFieldSlvrdbufdoneMask)
	}
}

const (
	RegisterSlaveFieldSlvwrbufdoneShift = 1
	RegisterSlaveFieldSlvwrbufdoneMask  = 0x2
)

// GetSlvwrbufdone The interrupt raw bit for the completion of write-buffer operation in the slave mode.
func (r *RegisterSlaveType) GetSlvwrbufdone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlaveFieldSlvwrbufdoneMask) != 0
}

// SetSlvwrbufdone The interrupt raw bit for the completion of write-buffer operation in the slave mode.
func (r *RegisterSlaveType) SetSlvwrbufdone(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlaveFieldSlvwrbufdoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlaveFieldSlvwrbufdoneMask)
	}
}

const (
	RegisterSlaveFieldSlvrdstadoneShift = 2
	RegisterSlaveFieldSlvrdstadoneMask  = 0x4
)

// GetSlvrdstadone The interrupt raw bit for the completion of read-status operation in the slave mode.
func (r *RegisterSlaveType) GetSlvrdstadone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlaveFieldSlvrdstadoneMask) != 0
}

// SetSlvrdstadone The interrupt raw bit for the completion of read-status operation in the slave mode.
func (r *RegisterSlaveType) SetSlvrdstadone(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlaveFieldSlvrdstadoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlaveFieldSlvrdstadoneMask)
	}
}

const (
	RegisterSlaveFieldSlvwrstadoneShift = 3
	RegisterSlaveFieldSlvwrstadoneMask  = 0x8
)

// GetSlvwrstadone The interrupt raw bit for the completion of write-status operation in the slave mode.
func (r *RegisterSlaveType) GetSlvwrstadone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlaveFieldSlvwrstadoneMask) != 0
}

// SetSlvwrstadone The interrupt raw bit for the completion of write-status operation in the slave mode.
func (r *RegisterSlaveType) SetSlvwrstadone(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlaveFieldSlvwrstadoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlaveFieldSlvwrstadoneMask)
	}
}

const (
	RegisterSlaveFieldTransdoneShift = 4
	RegisterSlaveFieldTransdoneMask  = 0x10
)

// GetTransdone The interrupt raw bit for the completion of any operation in both the master mode and the slave mode.
func (r *RegisterSlaveType) GetTransdone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlaveFieldTransdoneMask) != 0
}

// SetTransdone The interrupt raw bit for the completion of any operation in both the master mode and the slave mode.
func (r *RegisterSlaveType) SetTransdone(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlaveFieldTransdoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlaveFieldTransdoneMask)
	}
}

const (
	RegisterSlaveFieldIntenShift = 5
	RegisterSlaveFieldIntenMask  = 0x3e0
)

// GetInten Interrupt enable bits for the below 5 sources
func (r *RegisterSlaveType) GetInten() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSlaveFieldIntenMask) >> RegisterSlaveFieldIntenShift)
}

// SetInten Interrupt enable bits for the below 5 sources
func (r *RegisterSlaveType) SetInten(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSlaveFieldIntenMask)|(uint32(value)<<RegisterSlaveFieldIntenShift))
}

const (
	RegisterSlaveFieldCsimodeShift = 10
	RegisterSlaveFieldCsimodeMask  = 0xc00
)

// GetCsimode In the slave mode this bits used to synchronize the input spi cs signal and eliminate spi cs jitter.
func (r *RegisterSlaveType) GetCsimode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSlaveFieldCsimodeMask) >> RegisterSlaveFieldCsimodeShift)
}

// SetCsimode In the slave mode this bits used to synchronize the input spi cs signal and eliminate spi cs jitter.
func (r *RegisterSlaveType) SetCsimode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSlaveFieldCsimodeMask)|(uint32(value)<<RegisterSlaveFieldCsimodeShift))
}

const (
	RegisterSlaveFieldSlvlastcommandShift = 17
	RegisterSlaveFieldSlvlastcommandMask  = 0xe0000
)

// GetSlvlastcommand In the slave mode it is the value of command.
func (r *RegisterSlaveType) GetSlvlastcommand() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSlaveFieldSlvlastcommandMask) >> RegisterSlaveFieldSlvlastcommandShift)
}

const (
	RegisterSlaveFieldSlvlaststateShift = 20
	RegisterSlaveFieldSlvlaststateMask  = 0x700000
)

// GetSlvlaststate In the slave mode it is the state of spi state machine.
func (r *RegisterSlaveType) GetSlvlaststate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSlaveFieldSlvlaststateMask) >> RegisterSlaveFieldSlvlaststateShift)
}

const (
	RegisterSlaveFieldTranscntShift = 23
	RegisterSlaveFieldTranscntMask  = 0x7800000
)

// GetTranscnt The operations counter in both the master mode and the slave mode. 4: read-status
func (r *RegisterSlaveType) GetTranscnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSlaveFieldTranscntMask) >> RegisterSlaveFieldTranscntShift)
}

const (
	RegisterSlaveFieldSlvcmddefineShift = 27
	RegisterSlaveFieldSlvcmddefineMask  = 0x8000000
)

// GetSlvcmddefine 1: slave mode commands are defined in SPI_SLAVE3. 0: slave mode commands are fixed as: 1: write-status 2: write-buffer and 3: read-buffer.
func (r *RegisterSlaveType) GetSlvcmddefine() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlaveFieldSlvcmddefineMask) != 0
}

// SetSlvcmddefine 1: slave mode commands are defined in SPI_SLAVE3. 0: slave mode commands are fixed as: 1: write-status 2: write-buffer and 3: read-buffer.
func (r *RegisterSlaveType) SetSlvcmddefine(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlaveFieldSlvcmddefineMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlaveFieldSlvcmddefineMask)
	}
}

const (
	RegisterSlaveFieldSlvwrrdstaenShift = 28
	RegisterSlaveFieldSlvwrrdstaenMask  = 0x10000000
)

// GetSlvwrrdstaen write and read status enable in the slave mode
func (r *RegisterSlaveType) GetSlvwrrdstaen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlaveFieldSlvwrrdstaenMask) != 0
}

// SetSlvwrrdstaen write and read status enable in the slave mode
func (r *RegisterSlaveType) SetSlvwrrdstaen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlaveFieldSlvwrrdstaenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlaveFieldSlvwrrdstaenMask)
	}
}

const (
	RegisterSlaveFieldSlvwrrdbufenShift = 29
	RegisterSlaveFieldSlvwrrdbufenMask  = 0x20000000
)

// GetSlvwrrdbufen write and read buffer enable in the slave mode
func (r *RegisterSlaveType) GetSlvwrrdbufen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlaveFieldSlvwrrdbufenMask) != 0
}

// SetSlvwrrdbufen write and read buffer enable in the slave mode
func (r *RegisterSlaveType) SetSlvwrrdbufen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlaveFieldSlvwrrdbufenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlaveFieldSlvwrrdbufenMask)
	}
}

const (
	RegisterSlaveFieldModeShift = 30
	RegisterSlaveFieldModeMask  = 0x40000000
)

// GetMode 1: slave mode 0: master mode.
func (r *RegisterSlaveType) GetMode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlaveFieldModeMask) != 0
}

// SetMode 1: slave mode 0: master mode.
func (r *RegisterSlaveType) SetMode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlaveFieldModeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlaveFieldModeMask)
	}
}

const (
	RegisterSlaveFieldSyncresetShift = 31
	RegisterSlaveFieldSyncresetMask  = 0x80000000
)

// GetSyncreset Software reset enable, reset the spi clock line cs line and data lines.
func (r *RegisterSlaveType) GetSyncreset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlaveFieldSyncresetMask) != 0
}

// SetSyncreset Software reset enable, reset the spi clock line cs line and data lines.
func (r *RegisterSlaveType) SetSyncreset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlaveFieldSyncresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlaveFieldSyncresetMask)
	}
}

type RegisterSlave1Type uint32

func (r *RegisterSlave1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSlave1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSlave1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSlave1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSlave1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSlave1FieldSlvrdbufdummyenShift = 0
	RegisterSlave1FieldSlvrdbufdummyenMask  = 0x1
)

// GetSlvrdbufdummyen In the slave mode it is the enable bit of dummy phase for read-buffer operations.
func (r *RegisterSlave1Type) GetSlvrdbufdummyen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlave1FieldSlvrdbufdummyenMask) != 0
}

// SetSlvrdbufdummyen In the slave mode it is the enable bit of dummy phase for read-buffer operations.
func (r *RegisterSlave1Type) SetSlvrdbufdummyen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlave1FieldSlvrdbufdummyenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlave1FieldSlvrdbufdummyenMask)
	}
}

const (
	RegisterSlave1FieldSlvwrbufdummyenShift = 1
	RegisterSlave1FieldSlvwrbufdummyenMask  = 0x2
)

// GetSlvwrbufdummyen In the slave mode it is the enable bit of dummy phase for write-buffer operations.
func (r *RegisterSlave1Type) GetSlvwrbufdummyen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlave1FieldSlvwrbufdummyenMask) != 0
}

// SetSlvwrbufdummyen In the slave mode it is the enable bit of dummy phase for write-buffer operations.
func (r *RegisterSlave1Type) SetSlvwrbufdummyen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlave1FieldSlvwrbufdummyenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlave1FieldSlvwrbufdummyenMask)
	}
}

const (
	RegisterSlave1FieldSlvrdstadummyenShift = 2
	RegisterSlave1FieldSlvrdstadummyenMask  = 0x4
)

// GetSlvrdstadummyen In the slave mode it is the enable bit of dummy phase for read-status operations.
func (r *RegisterSlave1Type) GetSlvrdstadummyen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlave1FieldSlvrdstadummyenMask) != 0
}

// SetSlvrdstadummyen In the slave mode it is the enable bit of dummy phase for read-status operations.
func (r *RegisterSlave1Type) SetSlvrdstadummyen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlave1FieldSlvrdstadummyenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlave1FieldSlvrdstadummyenMask)
	}
}

const (
	RegisterSlave1FieldSlvwrstadummyenShift = 3
	RegisterSlave1FieldSlvwrstadummyenMask  = 0x8
)

// GetSlvwrstadummyen In the slave mode it is the enable bit of dummy phase for write-status operations.
func (r *RegisterSlave1Type) GetSlvwrstadummyen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlave1FieldSlvwrstadummyenMask) != 0
}

// SetSlvwrstadummyen In the slave mode it is the enable bit of dummy phase for write-status operations.
func (r *RegisterSlave1Type) SetSlvwrstadummyen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlave1FieldSlvwrstadummyenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlave1FieldSlvwrstadummyenMask)
	}
}

const (
	RegisterSlave1FieldSlvwraddrbitlenShift = 4
	RegisterSlave1FieldSlvwraddrbitlenMask  = 0x3f0
)

// GetSlvwraddrbitlen In the slave mode it is the address length in bits for write-buffer operation. The register value shall be (bit_num-1).
func (r *RegisterSlave1Type) GetSlvwraddrbitlen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSlave1FieldSlvwraddrbitlenMask) >> RegisterSlave1FieldSlvwraddrbitlenShift)
}

// SetSlvwraddrbitlen In the slave mode it is the address length in bits for write-buffer operation. The register value shall be (bit_num-1).
func (r *RegisterSlave1Type) SetSlvwraddrbitlen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSlave1FieldSlvwraddrbitlenMask)|(uint32(value)<<RegisterSlave1FieldSlvwraddrbitlenShift))
}

const (
	RegisterSlave1FieldSlvrdaddrbitlenShift = 10
	RegisterSlave1FieldSlvrdaddrbitlenMask  = 0xfc00
)

// GetSlvrdaddrbitlen In the slave mode it is the address length in bits for read-buffer operation. The register value shall be (bit_num-1).
func (r *RegisterSlave1Type) GetSlvrdaddrbitlen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSlave1FieldSlvrdaddrbitlenMask) >> RegisterSlave1FieldSlvrdaddrbitlenShift)
}

// SetSlvrdaddrbitlen In the slave mode it is the address length in bits for read-buffer operation. The register value shall be (bit_num-1).
func (r *RegisterSlave1Type) SetSlvrdaddrbitlen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSlave1FieldSlvrdaddrbitlenMask)|(uint32(value)<<RegisterSlave1FieldSlvrdaddrbitlenShift))
}

const (
	RegisterSlave1FieldSlvstatusreadbackShift = 25
	RegisterSlave1FieldSlvstatusreadbackMask  = 0x2000000
)

// GetSlvstatusreadback In the slave mode 1:read register of SPI_SLV_WR_STATUS 0: read register of SPI_RD_STATUS.
func (r *RegisterSlave1Type) GetSlvstatusreadback() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlave1FieldSlvstatusreadbackMask) != 0
}

// SetSlvstatusreadback In the slave mode 1:read register of SPI_SLV_WR_STATUS 0: read register of SPI_RD_STATUS.
func (r *RegisterSlave1Type) SetSlvstatusreadback(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlave1FieldSlvstatusreadbackMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlave1FieldSlvstatusreadbackMask)
	}
}

const (
	RegisterSlave1FieldSlvstatusfastenShift = 26
	RegisterSlave1FieldSlvstatusfastenMask  = 0x4000000
)

// GetSlvstatusfasten In the slave mode enable fast read status.
func (r *RegisterSlave1Type) GetSlvstatusfasten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlave1FieldSlvstatusfastenMask) != 0
}

// SetSlvstatusfasten In the slave mode enable fast read status.
func (r *RegisterSlave1Type) SetSlvstatusfasten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlave1FieldSlvstatusfastenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlave1FieldSlvstatusfastenMask)
	}
}

const (
	RegisterSlave1FieldSlvstatusbitlenShift = 27
	RegisterSlave1FieldSlvstatusbitlenMask  = 0xf8000000
)

// GetSlvstatusbitlen In the slave mode it is the length of status bit.
func (r *RegisterSlave1Type) GetSlvstatusbitlen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSlave1FieldSlvstatusbitlenMask) >> RegisterSlave1FieldSlvstatusbitlenShift)
}

// SetSlvstatusbitlen In the slave mode it is the length of status bit.
func (r *RegisterSlave1Type) SetSlvstatusbitlen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSlave1FieldSlvstatusbitlenMask)|(uint32(value)<<RegisterSlave1FieldSlvstatusbitlenShift))
}

type RegisterSlave2Type uint32

func (r *RegisterSlave2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSlave2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSlave2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSlave2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSlave2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSlave2FieldSlvrdstadummycyclelenShift = 0
	RegisterSlave2FieldSlvrdstadummycyclelenMask  = 0xff
)

// GetSlvrdstadummycyclelen In the slave mode it is the length in spi_clk cycles of dummy phase for read-status operations. The register value shall be (cycle_num-1).
func (r *RegisterSlave2Type) GetSlvrdstadummycyclelen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSlave2FieldSlvrdstadummycyclelenMask) >> RegisterSlave2FieldSlvrdstadummycyclelenShift)
}

// SetSlvrdstadummycyclelen In the slave mode it is the length in spi_clk cycles of dummy phase for read-status operations. The register value shall be (cycle_num-1).
func (r *RegisterSlave2Type) SetSlvrdstadummycyclelen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSlave2FieldSlvrdstadummycyclelenMask)|(uint32(value)<<RegisterSlave2FieldSlvrdstadummycyclelenShift))
}

const (
	RegisterSlave2FieldSlvwrstadummycyclelenShift = 8
	RegisterSlave2FieldSlvwrstadummycyclelenMask  = 0xff00
)

// GetSlvwrstadummycyclelen In the slave mode it is the length in spi_clk cycles of dummy phase for write-status operations. The register value shall be (cycle_num-1).
func (r *RegisterSlave2Type) GetSlvwrstadummycyclelen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSlave2FieldSlvwrstadummycyclelenMask) >> RegisterSlave2FieldSlvwrstadummycyclelenShift)
}

// SetSlvwrstadummycyclelen In the slave mode it is the length in spi_clk cycles of dummy phase for write-status operations. The register value shall be (cycle_num-1).
func (r *RegisterSlave2Type) SetSlvwrstadummycyclelen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSlave2FieldSlvwrstadummycyclelenMask)|(uint32(value)<<RegisterSlave2FieldSlvwrstadummycyclelenShift))
}

const (
	RegisterSlave2FieldSlvrdbufdummycyclelenShift = 16
	RegisterSlave2FieldSlvrdbufdummycyclelenMask  = 0xff0000
)

// GetSlvrdbufdummycyclelen In the slave mode it is the length in spi_clk cycles of dummy phase for read-buffer operations. The register value shall be (cycle_num-1).
func (r *RegisterSlave2Type) GetSlvrdbufdummycyclelen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSlave2FieldSlvrdbufdummycyclelenMask) >> RegisterSlave2FieldSlvrdbufdummycyclelenShift)
}

// SetSlvrdbufdummycyclelen In the slave mode it is the length in spi_clk cycles of dummy phase for read-buffer operations. The register value shall be (cycle_num-1).
func (r *RegisterSlave2Type) SetSlvrdbufdummycyclelen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSlave2FieldSlvrdbufdummycyclelenMask)|(uint32(value)<<RegisterSlave2FieldSlvrdbufdummycyclelenShift))
}

const (
	RegisterSlave2FieldSlvwrbufdummycyclelenShift = 24
	RegisterSlave2FieldSlvwrbufdummycyclelenMask  = 0xff000000
)

// GetSlvwrbufdummycyclelen In the slave mode it is the length in spi_clk cycles of dummy phase for write-buffer operations. The register value shall be (cycle_num-1).
func (r *RegisterSlave2Type) GetSlvwrbufdummycyclelen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSlave2FieldSlvwrbufdummycyclelenMask) >> RegisterSlave2FieldSlvwrbufdummycyclelenShift)
}

// SetSlvwrbufdummycyclelen In the slave mode it is the length in spi_clk cycles of dummy phase for write-buffer operations. The register value shall be (cycle_num-1).
func (r *RegisterSlave2Type) SetSlvwrbufdummycyclelen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSlave2FieldSlvwrbufdummycyclelenMask)|(uint32(value)<<RegisterSlave2FieldSlvwrbufdummycyclelenShift))
}

type RegisterSlave3Type uint32

func (r *RegisterSlave3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSlave3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSlave3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSlave3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSlave3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSlave3FieldSlvrdbufcmdvalueShift = 0
	RegisterSlave3FieldSlvrdbufcmdvalueMask  = 0xff
)

// GetSlvrdbufcmdvalue In the slave mode it is the value of read-buffer command.
func (r *RegisterSlave3Type) GetSlvrdbufcmdvalue() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSlave3FieldSlvrdbufcmdvalueMask) >> RegisterSlave3FieldSlvrdbufcmdvalueShift)
}

// SetSlvrdbufcmdvalue In the slave mode it is the value of read-buffer command.
func (r *RegisterSlave3Type) SetSlvrdbufcmdvalue(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSlave3FieldSlvrdbufcmdvalueMask)|(uint32(value)<<RegisterSlave3FieldSlvrdbufcmdvalueShift))
}

const (
	RegisterSlave3FieldSlvwrbufcmdvalueShift = 8
	RegisterSlave3FieldSlvwrbufcmdvalueMask  = 0xff00
)

// GetSlvwrbufcmdvalue In the slave mode it is the value of write-buffer command.
func (r *RegisterSlave3Type) GetSlvwrbufcmdvalue() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSlave3FieldSlvwrbufcmdvalueMask) >> RegisterSlave3FieldSlvwrbufcmdvalueShift)
}

// SetSlvwrbufcmdvalue In the slave mode it is the value of write-buffer command.
func (r *RegisterSlave3Type) SetSlvwrbufcmdvalue(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSlave3FieldSlvwrbufcmdvalueMask)|(uint32(value)<<RegisterSlave3FieldSlvwrbufcmdvalueShift))
}

const (
	RegisterSlave3FieldSlvrdstacmdvalueShift = 16
	RegisterSlave3FieldSlvrdstacmdvalueMask  = 0xff0000
)

// GetSlvrdstacmdvalue In the slave mode it is the value of read-status command.
func (r *RegisterSlave3Type) GetSlvrdstacmdvalue() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSlave3FieldSlvrdstacmdvalueMask) >> RegisterSlave3FieldSlvrdstacmdvalueShift)
}

// SetSlvrdstacmdvalue In the slave mode it is the value of read-status command.
func (r *RegisterSlave3Type) SetSlvrdstacmdvalue(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSlave3FieldSlvrdstacmdvalueMask)|(uint32(value)<<RegisterSlave3FieldSlvrdstacmdvalueShift))
}

const (
	RegisterSlave3FieldSlvwrstacmdvalueShift = 24
	RegisterSlave3FieldSlvwrstacmdvalueMask  = 0xff000000
)

// GetSlvwrstacmdvalue In the slave mode it is the value of write-status command.
func (r *RegisterSlave3Type) GetSlvwrstacmdvalue() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSlave3FieldSlvwrstacmdvalueMask) >> RegisterSlave3FieldSlvwrstacmdvalueShift)
}

// SetSlvwrstacmdvalue In the slave mode it is the value of write-status command.
func (r *RegisterSlave3Type) SetSlvwrstacmdvalue(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSlave3FieldSlvwrstacmdvalueMask)|(uint32(value)<<RegisterSlave3FieldSlvwrstacmdvalueShift))
}

type RegisterSlvwrbufdlenType uint32

func (r *RegisterSlvwrbufdlenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSlvwrbufdlenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSlvwrbufdlenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSlvwrbufdlenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSlvwrbufdlenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSlvwrbufdlenFieldSlvwrbufdbitlenShift = 0
	RegisterSlvwrbufdlenFieldSlvwrbufdbitlenMask  = 0xffffff
)

// GetSlvwrbufdbitlen In the slave mode it is the length in bits for write-buffer operations. The register value shall be (bit_num-1).
func (r *RegisterSlvwrbufdlenType) GetSlvwrbufdbitlen() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSlvwrbufdlenFieldSlvwrbufdbitlenMask) >> RegisterSlvwrbufdlenFieldSlvwrbufdbitlenShift)
}

// SetSlvwrbufdbitlen In the slave mode it is the length in bits for write-buffer operations. The register value shall be (bit_num-1).
func (r *RegisterSlvwrbufdlenType) SetSlvwrbufdbitlen(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSlvwrbufdlenFieldSlvwrbufdbitlenMask)|(uint32(value)<<RegisterSlvwrbufdlenFieldSlvwrbufdbitlenShift))
}

type RegisterSlvrdbufdlenType uint32

func (r *RegisterSlvrdbufdlenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSlvrdbufdlenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSlvrdbufdlenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSlvrdbufdlenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSlvrdbufdlenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSlvrdbufdlenFieldSlvrdbufdbitlenShift = 0
	RegisterSlvrdbufdlenFieldSlvrdbufdbitlenMask  = 0xffffff
)

// GetSlvrdbufdbitlen In the slave mode it is the length in bits for read-buffer operations. The register value shall be (bit_num-1).
func (r *RegisterSlvrdbufdlenType) GetSlvrdbufdbitlen() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSlvrdbufdlenFieldSlvrdbufdbitlenMask) >> RegisterSlvrdbufdlenFieldSlvrdbufdbitlenShift)
}

// SetSlvrdbufdbitlen In the slave mode it is the length in bits for read-buffer operations. The register value shall be (bit_num-1).
func (r *RegisterSlvrdbufdlenType) SetSlvrdbufdbitlen(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSlvrdbufdlenFieldSlvrdbufdbitlenMask)|(uint32(value)<<RegisterSlvrdbufdlenFieldSlvrdbufdbitlenShift))
}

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
	RegisterCachefctrlFieldCachereqenShift = 0
	RegisterCachefctrlFieldCachereqenMask  = 0x1
)

// GetCachereqen For SPI0 Cache access enable 1: enable 0:disable.
func (r *RegisterCachefctrlType) GetCachereqen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachefctrlFieldCachereqenMask) != 0
}

// SetCachereqen For SPI0 Cache access enable 1: enable 0:disable.
func (r *RegisterCachefctrlType) SetCachereqen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachefctrlFieldCachereqenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachefctrlFieldCachereqenMask)
	}
}

const (
	RegisterCachefctrlFieldCacheusrcmd4byteShift = 1
	RegisterCachefctrlFieldCacheusrcmd4byteMask  = 0x2
)

// GetCacheusrcmd4byte For SPI0 cache read flash with 4 bytes command 1: enable 0:disable.
func (r *RegisterCachefctrlType) GetCacheusrcmd4byte() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachefctrlFieldCacheusrcmd4byteMask) != 0
}

// SetCacheusrcmd4byte For SPI0 cache read flash with 4 bytes command 1: enable 0:disable.
func (r *RegisterCachefctrlType) SetCacheusrcmd4byte(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachefctrlFieldCacheusrcmd4byteMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachefctrlFieldCacheusrcmd4byteMask)
	}
}

const (
	RegisterCachefctrlFieldCacheflashusrcmdShift = 2
	RegisterCachefctrlFieldCacheflashusrcmdMask  = 0x4
)

// GetCacheflashusrcmd For SPI0 cache read flash for user define command 1: enable 0:disable.
func (r *RegisterCachefctrlType) GetCacheflashusrcmd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachefctrlFieldCacheflashusrcmdMask) != 0
}

// SetCacheflashusrcmd For SPI0 cache read flash for user define command 1: enable 0:disable.
func (r *RegisterCachefctrlType) SetCacheflashusrcmd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachefctrlFieldCacheflashusrcmdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachefctrlFieldCacheflashusrcmdMask)
	}
}

const (
	RegisterCachefctrlFieldCacheflashpesenShift = 3
	RegisterCachefctrlFieldCacheflashpesenMask  = 0x8
)

// GetCacheflashpesen For SPI0 spi1 send suspend command before cache read flash 1: enable 0:disable.
func (r *RegisterCachefctrlType) GetCacheflashpesen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachefctrlFieldCacheflashpesenMask) != 0
}

// SetCacheflashpesen For SPI0 spi1 send suspend command before cache read flash 1: enable 0:disable.
func (r *RegisterCachefctrlType) SetCacheflashpesen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachefctrlFieldCacheflashpesenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachefctrlFieldCacheflashpesenMask)
	}
}

type RegisterCachesctrlType uint32

func (r *RegisterCachesctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCachesctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCachesctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCachesctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCachesctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCachesctrlFieldUsrsramdioShift = 1
	RegisterCachesctrlFieldUsrsramdioMask  = 0x2
)

// GetUsrsramdio For SPI0 In the spi sram mode spi dual I/O mode enable 1: enable 0:disable
func (r *RegisterCachesctrlType) GetUsrsramdio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachesctrlFieldUsrsramdioMask) != 0
}

// SetUsrsramdio For SPI0 In the spi sram mode spi dual I/O mode enable 1: enable 0:disable
func (r *RegisterCachesctrlType) SetUsrsramdio(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachesctrlFieldUsrsramdioMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachesctrlFieldUsrsramdioMask)
	}
}

const (
	RegisterCachesctrlFieldUsrsramqioShift = 2
	RegisterCachesctrlFieldUsrsramqioMask  = 0x4
)

// GetUsrsramqio For SPI0 In the spi sram mode spi quad I/O mode enable 1: enable 0:disable
func (r *RegisterCachesctrlType) GetUsrsramqio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachesctrlFieldUsrsramqioMask) != 0
}

// SetUsrsramqio For SPI0 In the spi sram mode spi quad I/O mode enable 1: enable 0:disable
func (r *RegisterCachesctrlType) SetUsrsramqio(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachesctrlFieldUsrsramqioMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachesctrlFieldUsrsramqioMask)
	}
}

const (
	RegisterCachesctrlFieldUsrwrsramdummyShift = 3
	RegisterCachesctrlFieldUsrwrsramdummyMask  = 0x8
)

// GetUsrwrsramdummy For SPI0 In the spi sram mode it is the enable bit of dummy phase for write operations.
func (r *RegisterCachesctrlType) GetUsrwrsramdummy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachesctrlFieldUsrwrsramdummyMask) != 0
}

// SetUsrwrsramdummy For SPI0 In the spi sram mode it is the enable bit of dummy phase for write operations.
func (r *RegisterCachesctrlType) SetUsrwrsramdummy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachesctrlFieldUsrwrsramdummyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachesctrlFieldUsrwrsramdummyMask)
	}
}

const (
	RegisterCachesctrlFieldUsrrdsramdummyShift = 4
	RegisterCachesctrlFieldUsrrdsramdummyMask  = 0x10
)

// GetUsrrdsramdummy For SPI0 In the spi sram mode it is the enable bit of dummy phase for read operations.
func (r *RegisterCachesctrlType) GetUsrrdsramdummy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachesctrlFieldUsrrdsramdummyMask) != 0
}

// SetUsrrdsramdummy For SPI0 In the spi sram mode it is the enable bit of dummy phase for read operations.
func (r *RegisterCachesctrlType) SetUsrrdsramdummy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachesctrlFieldUsrrdsramdummyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachesctrlFieldUsrrdsramdummyMask)
	}
}

const (
	RegisterCachesctrlFieldCachesramusrrcmdShift = 5
	RegisterCachesctrlFieldCachesramusrrcmdMask  = 0x20
)

// GetCachesramusrrcmd For SPI0 In the spi sram mode cache read sram for user define command.
func (r *RegisterCachesctrlType) GetCachesramusrrcmd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachesctrlFieldCachesramusrrcmdMask) != 0
}

// SetCachesramusrrcmd For SPI0 In the spi sram mode cache read sram for user define command.
func (r *RegisterCachesctrlType) SetCachesramusrrcmd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachesctrlFieldCachesramusrrcmdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachesctrlFieldCachesramusrrcmdMask)
	}
}

const (
	RegisterCachesctrlFieldSrambyteslenShift = 6
	RegisterCachesctrlFieldSrambyteslenMask  = 0x3fc0
)

// GetSrambyteslen For SPI0 In the sram mode it is the byte length of spi read sram data.
func (r *RegisterCachesctrlType) GetSrambyteslen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCachesctrlFieldSrambyteslenMask) >> RegisterCachesctrlFieldSrambyteslenShift)
}

// SetSrambyteslen For SPI0 In the sram mode it is the byte length of spi read sram data.
func (r *RegisterCachesctrlType) SetSrambyteslen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCachesctrlFieldSrambyteslenMask)|(uint32(value)<<RegisterCachesctrlFieldSrambyteslenShift))
}

const (
	RegisterCachesctrlFieldSramdummycyclelenShift = 14
	RegisterCachesctrlFieldSramdummycyclelenMask  = 0x3fc000
)

// GetSramdummycyclelen For SPI0 In the sram mode it is the length in bits of address phase. The register value shall be (bit_num-1).
func (r *RegisterCachesctrlType) GetSramdummycyclelen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCachesctrlFieldSramdummycyclelenMask) >> RegisterCachesctrlFieldSramdummycyclelenShift)
}

// SetSramdummycyclelen For SPI0 In the sram mode it is the length in bits of address phase. The register value shall be (bit_num-1).
func (r *RegisterCachesctrlType) SetSramdummycyclelen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCachesctrlFieldSramdummycyclelenMask)|(uint32(value)<<RegisterCachesctrlFieldSramdummycyclelenShift))
}

const (
	RegisterCachesctrlFieldSramaddrbitlenShift = 22
	RegisterCachesctrlFieldSramaddrbitlenMask  = 0xfc00000
)

// GetSramaddrbitlen For SPI0 In the sram mode it is the length in bits of address phase. The register value shall be (bit_num-1).
func (r *RegisterCachesctrlType) GetSramaddrbitlen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCachesctrlFieldSramaddrbitlenMask) >> RegisterCachesctrlFieldSramaddrbitlenShift)
}

// SetSramaddrbitlen For SPI0 In the sram mode it is the length in bits of address phase. The register value shall be (bit_num-1).
func (r *RegisterCachesctrlType) SetSramaddrbitlen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCachesctrlFieldSramaddrbitlenMask)|(uint32(value)<<RegisterCachesctrlFieldSramaddrbitlenShift))
}

const (
	RegisterCachesctrlFieldCachesramusrwcmdShift = 28
	RegisterCachesctrlFieldCachesramusrwcmdMask  = 0x10000000
)

// GetCachesramusrwcmd For SPI0 In the spi sram mode cache write sram for user define command
func (r *RegisterCachesctrlType) GetCachesramusrwcmd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachesctrlFieldCachesramusrwcmdMask) != 0
}

// SetCachesramusrwcmd For SPI0 In the spi sram mode cache write sram for user define command
func (r *RegisterCachesctrlType) SetCachesramusrwcmd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachesctrlFieldCachesramusrwcmdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachesctrlFieldCachesramusrwcmdMask)
	}
}

type RegisterSramcmdType uint32

func (r *RegisterSramcmdType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSramcmdType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSramcmdType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSramcmdType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSramcmdType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSramcmdFieldSramdioShift = 0
	RegisterSramcmdFieldSramdioMask  = 0x1
)

// GetSramdio For SPI0 SRAM DIO mode enable . SRAM DIO enable command will be send when the bit is set. The bit will be cleared once the operation done.
func (r *RegisterSramcmdType) GetSramdio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSramcmdFieldSramdioMask) != 0
}

// SetSramdio For SPI0 SRAM DIO mode enable . SRAM DIO enable command will be send when the bit is set. The bit will be cleared once the operation done.
func (r *RegisterSramcmdType) SetSramdio(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSramcmdFieldSramdioMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSramcmdFieldSramdioMask)
	}
}

const (
	RegisterSramcmdFieldSramqioShift = 1
	RegisterSramcmdFieldSramqioMask  = 0x2
)

// GetSramqio For SPI0 SRAM QIO mode enable . SRAM QIO enable command will be send when the bit is set. The bit will be cleared once the operation done.
func (r *RegisterSramcmdType) GetSramqio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSramcmdFieldSramqioMask) != 0
}

// SetSramqio For SPI0 SRAM QIO mode enable . SRAM QIO enable command will be send when the bit is set. The bit will be cleared once the operation done.
func (r *RegisterSramcmdType) SetSramqio(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSramcmdFieldSramqioMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSramcmdFieldSramqioMask)
	}
}

const (
	RegisterSramcmdFieldSramrstioShift = 4
	RegisterSramcmdFieldSramrstioMask  = 0x10
)

// GetSramrstio For SPI0 SRAM IO mode reset enable. SRAM IO mode reset operation will be triggered when the bit is set. The bit will be cleared once the operation done
func (r *RegisterSramcmdType) GetSramrstio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSramcmdFieldSramrstioMask) != 0
}

// SetSramrstio For SPI0 SRAM IO mode reset enable. SRAM IO mode reset operation will be triggered when the bit is set. The bit will be cleared once the operation done
func (r *RegisterSramcmdType) SetSramrstio(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSramcmdFieldSramrstioMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSramcmdFieldSramrstioMask)
	}
}

type RegisterSramdrdcmdType uint32

func (r *RegisterSramdrdcmdType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSramdrdcmdType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSramdrdcmdType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSramdrdcmdType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSramdrdcmdType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSramdrdcmdFieldCachesramusrrdcmdvalueShift = 0
	RegisterSramdrdcmdFieldCachesramusrrdcmdvalueMask  = 0xffff
)

// GetCachesramusrrdcmdvalue For SPI0 When cache mode is enable it is the read command value of command phase for SRAM.
func (r *RegisterSramdrdcmdType) GetCachesramusrrdcmdvalue() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSramdrdcmdFieldCachesramusrrdcmdvalueMask) >> RegisterSramdrdcmdFieldCachesramusrrdcmdvalueShift)
}

// SetCachesramusrrdcmdvalue For SPI0 When cache mode is enable it is the read command value of command phase for SRAM.
func (r *RegisterSramdrdcmdType) SetCachesramusrrdcmdvalue(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramdrdcmdFieldCachesramusrrdcmdvalueMask)|(uint32(value)<<RegisterSramdrdcmdFieldCachesramusrrdcmdvalueShift))
}

const (
	RegisterSramdrdcmdFieldCachesramusrrdcmdbitlenShift = 28
	RegisterSramdrdcmdFieldCachesramusrrdcmdbitlenMask  = 0xf0000000
)

// GetCachesramusrrdcmdbitlen For SPI0 When cache mode is enable it is the length in bits of command phase for SRAM. The register value shall be (bit_num-1).
func (r *RegisterSramdrdcmdType) GetCachesramusrrdcmdbitlen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSramdrdcmdFieldCachesramusrrdcmdbitlenMask) >> RegisterSramdrdcmdFieldCachesramusrrdcmdbitlenShift)
}

// SetCachesramusrrdcmdbitlen For SPI0 When cache mode is enable it is the length in bits of command phase for SRAM. The register value shall be (bit_num-1).
func (r *RegisterSramdrdcmdType) SetCachesramusrrdcmdbitlen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramdrdcmdFieldCachesramusrrdcmdbitlenMask)|(uint32(value)<<RegisterSramdrdcmdFieldCachesramusrrdcmdbitlenShift))
}

type RegisterSramdwrcmdType uint32

func (r *RegisterSramdwrcmdType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSramdwrcmdType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSramdwrcmdType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSramdwrcmdType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSramdwrcmdType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSramdwrcmdFieldCachesramusrwrcmdvalueShift = 0
	RegisterSramdwrcmdFieldCachesramusrwrcmdvalueMask  = 0xffff
)

// GetCachesramusrwrcmdvalue For SPI0 When cache mode is enable it is the write command value of command phase for SRAM.
func (r *RegisterSramdwrcmdType) GetCachesramusrwrcmdvalue() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSramdwrcmdFieldCachesramusrwrcmdvalueMask) >> RegisterSramdwrcmdFieldCachesramusrwrcmdvalueShift)
}

// SetCachesramusrwrcmdvalue For SPI0 When cache mode is enable it is the write command value of command phase for SRAM.
func (r *RegisterSramdwrcmdType) SetCachesramusrwrcmdvalue(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramdwrcmdFieldCachesramusrwrcmdvalueMask)|(uint32(value)<<RegisterSramdwrcmdFieldCachesramusrwrcmdvalueShift))
}

const (
	RegisterSramdwrcmdFieldCachesramusrwrcmdbitlenShift = 28
	RegisterSramdwrcmdFieldCachesramusrwrcmdbitlenMask  = 0xf0000000
)

// GetCachesramusrwrcmdbitlen For SPI0 When cache mode is enable it is the in bits of command phase for SRAM. The register value shall be (bit_num-1).
func (r *RegisterSramdwrcmdType) GetCachesramusrwrcmdbitlen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSramdwrcmdFieldCachesramusrwrcmdbitlenMask) >> RegisterSramdwrcmdFieldCachesramusrwrcmdbitlenShift)
}

// SetCachesramusrwrcmdbitlen For SPI0 When cache mode is enable it is the in bits of command phase for SRAM. The register value shall be (bit_num-1).
func (r *RegisterSramdwrcmdType) SetCachesramusrwrcmdbitlen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramdwrcmdFieldCachesramusrwrcmdbitlenMask)|(uint32(value)<<RegisterSramdwrcmdFieldCachesramusrwrcmdbitlenShift))
}

type RegisterSlvrdbitType uint32

func (r *RegisterSlvrdbitType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSlvrdbitType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSlvrdbitType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSlvrdbitType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSlvrdbitType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSlvrdbitFieldSlvrdatabitShift = 0
	RegisterSlvrdbitFieldSlvrdatabitMask  = 0xffffff
)

// GetSlvrdatabit In the slave mode it is the bit length of read data. The value is the length - 1.
func (r *RegisterSlvrdbitType) GetSlvrdatabit() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSlvrdbitFieldSlvrdatabitMask) >> RegisterSlvrdbitFieldSlvrdatabitShift)
}

// SetSlvrdatabit In the slave mode it is the bit length of read data. The value is the length - 1.
func (r *RegisterSlvrdbitType) SetSlvrdatabit(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSlvrdbitFieldSlvrdatabitMask)|(uint32(value)<<RegisterSlvrdbitFieldSlvrdatabitShift))
}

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

// GetData For SPI1 the value of crc32 for 256 bits data.
func (r *RegisterTxcrcType) GetData() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTxcrcFieldDataMask) >> RegisterTxcrcFieldDataShift)
}

// SetData For SPI1 the value of crc32 for 256 bits data.
func (r *RegisterTxcrcType) SetData(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxcrcFieldDataMask)|(uint32(value)<<RegisterTxcrcFieldDataShift))
}

type RegisterExt0Type uint32

func (r *RegisterExt0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterExt0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterExt0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterExt0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterExt0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterExt0FieldTpptimeShift = 0
	RegisterExt0FieldTpptimeMask  = 0xfff
)

// GetTpptime page program delay time by system clock.
func (r *RegisterExt0Type) GetTpptime() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterExt0FieldTpptimeMask) >> RegisterExt0FieldTpptimeShift)
}

// SetTpptime page program delay time by system clock.
func (r *RegisterExt0Type) SetTpptime(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterExt0FieldTpptimeMask)|(uint32(value)<<RegisterExt0FieldTpptimeShift))
}

const (
	RegisterExt0FieldTppshiftShift = 16
	RegisterExt0FieldTppshiftMask  = 0xf0000
)

// GetTppshift page program delay time shift .
func (r *RegisterExt0Type) GetTppshift() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterExt0FieldTppshiftMask) >> RegisterExt0FieldTppshiftShift)
}

// SetTppshift page program delay time shift .
func (r *RegisterExt0Type) SetTppshift(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterExt0FieldTppshiftMask)|(uint32(value)<<RegisterExt0FieldTppshiftShift))
}

const (
	RegisterExt0FieldTppenaShift = 31
	RegisterExt0FieldTppenaMask  = 0x80000000
)

// GetTppena page program delay enable.
func (r *RegisterExt0Type) GetTppena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExt0FieldTppenaMask) != 0
}

// SetTppena page program delay enable.
func (r *RegisterExt0Type) SetTppena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExt0FieldTppenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExt0FieldTppenaMask)
	}
}

type RegisterExt1Type uint32

func (r *RegisterExt1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterExt1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterExt1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterExt1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterExt1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterExt1FieldTerasetimeShift = 0
	RegisterExt1FieldTerasetimeMask  = 0xfff
)

// GetTerasetime erase flash delay time by system clock.
func (r *RegisterExt1Type) GetTerasetime() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterExt1FieldTerasetimeMask) >> RegisterExt1FieldTerasetimeShift)
}

// SetTerasetime erase flash delay time by system clock.
func (r *RegisterExt1Type) SetTerasetime(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterExt1FieldTerasetimeMask)|(uint32(value)<<RegisterExt1FieldTerasetimeShift))
}

const (
	RegisterExt1FieldTeraseshiftShift = 16
	RegisterExt1FieldTeraseshiftMask  = 0xf0000
)

// GetTeraseshift erase flash delay time shift.
func (r *RegisterExt1Type) GetTeraseshift() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterExt1FieldTeraseshiftMask) >> RegisterExt1FieldTeraseshiftShift)
}

// SetTeraseshift erase flash delay time shift.
func (r *RegisterExt1Type) SetTeraseshift(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterExt1FieldTeraseshiftMask)|(uint32(value)<<RegisterExt1FieldTeraseshiftShift))
}

const (
	RegisterExt1FieldTeraseenaShift = 31
	RegisterExt1FieldTeraseenaMask  = 0x80000000
)

// GetTeraseena erase flash delay enable.
func (r *RegisterExt1Type) GetTeraseena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExt1FieldTeraseenaMask) != 0
}

// SetTeraseena erase flash delay enable.
func (r *RegisterExt1Type) SetTeraseena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExt1FieldTeraseenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExt1FieldTeraseenaMask)
	}
}

type RegisterExt2Type uint32

func (r *RegisterExt2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterExt2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterExt2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterExt2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterExt2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterExt2FieldStShift = 0
	RegisterExt2FieldStMask  = 0x7
)

// GetSt The status of spi state machine .
func (r *RegisterExt2Type) GetSt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterExt2FieldStMask) >> RegisterExt2FieldStShift)
}

type RegisterExt3Type uint32

func (r *RegisterExt3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterExt3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterExt3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterExt3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterExt3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterExt3FieldIntholdenaShift = 0
	RegisterExt3FieldIntholdenaMask  = 0x3
)

// GetIntholdena This register is for two SPI masters to share the same cs clock and data signals. The bits of one SPI are set if the other SPI is busy the SPI will be hold. 1(3): hold at ¡°idle¡± phase 2: hold at ¡°prepare¡± phase.
func (r *RegisterExt3Type) GetIntholdena() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterExt3FieldIntholdenaMask) >> RegisterExt3FieldIntholdenaShift)
}

// SetIntholdena This register is for two SPI masters to share the same cs clock and data signals. The bits of one SPI are set if the other SPI is busy the SPI will be hold. 1(3): hold at ¡°idle¡± phase 2: hold at ¡°prepare¡± phase.
func (r *RegisterExt3Type) SetIntholdena(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterExt3FieldIntholdenaMask)|(uint32(value)<<RegisterExt3FieldIntholdenaShift))
}

type RegisterDmaconfType uint32

func (r *RegisterDmaconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaconfFieldInrstShift = 2
	RegisterDmaconfFieldInrstMask  = 0x4
)

// GetInrst The bit is used to reset in dma fsm and in data fifo pointer.
func (r *RegisterDmaconfType) GetInrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaconfFieldInrstMask) != 0
}

// SetInrst The bit is used to reset in dma fsm and in data fifo pointer.
func (r *RegisterDmaconfType) SetInrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaconfFieldInrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaconfFieldInrstMask)
	}
}

const (
	RegisterDmaconfFieldOutrstShift = 3
	RegisterDmaconfFieldOutrstMask  = 0x8
)

// GetOutrst The bit is used to reset out dma fsm and out data fifo pointer.
func (r *RegisterDmaconfType) GetOutrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaconfFieldOutrstMask) != 0
}

// SetOutrst The bit is used to reset out dma fsm and out data fifo pointer.
func (r *RegisterDmaconfType) SetOutrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaconfFieldOutrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaconfFieldOutrstMask)
	}
}

const (
	RegisterDmaconfFieldAhbmfiforstShift = 4
	RegisterDmaconfFieldAhbmfiforstMask  = 0x10
)

// GetAhbmfiforst reset spi dma ahb master fifo pointer.
func (r *RegisterDmaconfType) GetAhbmfiforst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaconfFieldAhbmfiforstMask) != 0
}

// SetAhbmfiforst reset spi dma ahb master fifo pointer.
func (r *RegisterDmaconfType) SetAhbmfiforst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaconfFieldAhbmfiforstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaconfFieldAhbmfiforstMask)
	}
}

const (
	RegisterDmaconfFieldAhbmrstShift = 5
	RegisterDmaconfFieldAhbmrstMask  = 0x20
)

// GetAhbmrst reset spi dma ahb master.
func (r *RegisterDmaconfType) GetAhbmrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaconfFieldAhbmrstMask) != 0
}

// SetAhbmrst reset spi dma ahb master.
func (r *RegisterDmaconfType) SetAhbmrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaconfFieldAhbmrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaconfFieldAhbmrstMask)
	}
}

const (
	RegisterDmaconfFieldInlooptestShift = 6
	RegisterDmaconfFieldInlooptestMask  = 0x40
)

// GetInlooptest Set bit to test in link.
func (r *RegisterDmaconfType) GetInlooptest() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaconfFieldInlooptestMask) != 0
}

// SetInlooptest Set bit to test in link.
func (r *RegisterDmaconfType) SetInlooptest(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaconfFieldInlooptestMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaconfFieldInlooptestMask)
	}
}

const (
	RegisterDmaconfFieldOutlooptestShift = 7
	RegisterDmaconfFieldOutlooptestMask  = 0x80
)

// GetOutlooptest Set bit to test out link.
func (r *RegisterDmaconfType) GetOutlooptest() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaconfFieldOutlooptestMask) != 0
}

// SetOutlooptest Set bit to test out link.
func (r *RegisterDmaconfType) SetOutlooptest(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaconfFieldOutlooptestMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaconfFieldOutlooptestMask)
	}
}

const (
	RegisterDmaconfFieldOutautowrbackShift = 8
	RegisterDmaconfFieldOutautowrbackMask  = 0x100
)

// GetOutautowrback when the link is empty jump to next automatically.
func (r *RegisterDmaconfType) GetOutautowrback() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaconfFieldOutautowrbackMask) != 0
}

// SetOutautowrback when the link is empty jump to next automatically.
func (r *RegisterDmaconfType) SetOutautowrback(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaconfFieldOutautowrbackMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaconfFieldOutautowrbackMask)
	}
}

const (
	RegisterDmaconfFieldOuteofmodeShift = 9
	RegisterDmaconfFieldOuteofmodeMask  = 0x200
)

// GetOuteofmode out eof flag generation mode . 1: when dma pop all data from fifo 0:when ahb push all data to fifo.
func (r *RegisterDmaconfType) GetOuteofmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaconfFieldOuteofmodeMask) != 0
}

// SetOuteofmode out eof flag generation mode . 1: when dma pop all data from fifo 0:when ahb push all data to fifo.
func (r *RegisterDmaconfType) SetOuteofmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaconfFieldOuteofmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaconfFieldOuteofmodeMask)
	}
}

const (
	RegisterDmaconfFieldOutdscrburstenShift = 10
	RegisterDmaconfFieldOutdscrburstenMask  = 0x400
)

// GetOutdscrbursten read descriptor use burst mode when read data for memory.
func (r *RegisterDmaconfType) GetOutdscrbursten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaconfFieldOutdscrburstenMask) != 0
}

// SetOutdscrbursten read descriptor use burst mode when read data for memory.
func (r *RegisterDmaconfType) SetOutdscrbursten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaconfFieldOutdscrburstenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaconfFieldOutdscrburstenMask)
	}
}

const (
	RegisterDmaconfFieldIndscrburstenShift = 11
	RegisterDmaconfFieldIndscrburstenMask  = 0x800
)

// GetIndscrbursten read descriptor use burst mode when write data to memory.
func (r *RegisterDmaconfType) GetIndscrbursten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaconfFieldIndscrburstenMask) != 0
}

// SetIndscrbursten read descriptor use burst mode when write data to memory.
func (r *RegisterDmaconfType) SetIndscrbursten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaconfFieldIndscrburstenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaconfFieldIndscrburstenMask)
	}
}

const (
	RegisterDmaconfFieldOutdataburstenShift = 12
	RegisterDmaconfFieldOutdataburstenMask  = 0x1000
)

// GetOutdatabursten spi dma read data from memory in burst mode.
func (r *RegisterDmaconfType) GetOutdatabursten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaconfFieldOutdataburstenMask) != 0
}

// SetOutdatabursten spi dma read data from memory in burst mode.
func (r *RegisterDmaconfType) SetOutdatabursten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaconfFieldOutdataburstenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaconfFieldOutdataburstenMask)
	}
}

const (
	RegisterDmaconfFieldDmarxstopShift = 14
	RegisterDmaconfFieldDmarxstopMask  = 0x4000
)

// GetDmarxstop spi dma read data stop when in continue tx/rx mode.
func (r *RegisterDmaconfType) GetDmarxstop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaconfFieldDmarxstopMask) != 0
}

// SetDmarxstop spi dma read data stop when in continue tx/rx mode.
func (r *RegisterDmaconfType) SetDmarxstop(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaconfFieldDmarxstopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaconfFieldDmarxstopMask)
	}
}

const (
	RegisterDmaconfFieldDmatxstopShift = 15
	RegisterDmaconfFieldDmatxstopMask  = 0x8000
)

// GetDmatxstop spi dma write data stop when in continue tx/rx mode.
func (r *RegisterDmaconfType) GetDmatxstop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaconfFieldDmatxstopMask) != 0
}

// SetDmatxstop spi dma write data stop when in continue tx/rx mode.
func (r *RegisterDmaconfType) SetDmatxstop(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaconfFieldDmatxstopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaconfFieldDmatxstopMask)
	}
}

const (
	RegisterDmaconfFieldDmacontinueShift = 16
	RegisterDmaconfFieldDmacontinueMask  = 0x10000
)

// GetDmacontinue spi dma continue tx/rx data.
func (r *RegisterDmaconfType) GetDmacontinue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaconfFieldDmacontinueMask) != 0
}

// SetDmacontinue spi dma continue tx/rx data.
func (r *RegisterDmaconfType) SetDmacontinue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaconfFieldDmacontinueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaconfFieldDmacontinueMask)
	}
}

type RegisterDmaoutlinkType uint32

func (r *RegisterDmaoutlinkType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaoutlinkType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaoutlinkType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaoutlinkType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaoutlinkType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaoutlinkFieldOutlinkaddrShift = 0
	RegisterDmaoutlinkFieldOutlinkaddrMask  = 0xfffff
)

// GetOutlinkaddr The address of the first outlink descriptor.
func (r *RegisterDmaoutlinkType) GetOutlinkaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDmaoutlinkFieldOutlinkaddrMask) >> RegisterDmaoutlinkFieldOutlinkaddrShift)
}

// SetOutlinkaddr The address of the first outlink descriptor.
func (r *RegisterDmaoutlinkType) SetOutlinkaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaoutlinkFieldOutlinkaddrMask)|(uint32(value)<<RegisterDmaoutlinkFieldOutlinkaddrShift))
}

const (
	RegisterDmaoutlinkFieldOutlinkstopShift = 28
	RegisterDmaoutlinkFieldOutlinkstopMask  = 0x10000000
)

// GetOutlinkstop Set the bit to stop to use outlink descriptor.
func (r *RegisterDmaoutlinkType) GetOutlinkstop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaoutlinkFieldOutlinkstopMask) != 0
}

// SetOutlinkstop Set the bit to stop to use outlink descriptor.
func (r *RegisterDmaoutlinkType) SetOutlinkstop(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaoutlinkFieldOutlinkstopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaoutlinkFieldOutlinkstopMask)
	}
}

const (
	RegisterDmaoutlinkFieldOutlinkstartShift = 29
	RegisterDmaoutlinkFieldOutlinkstartMask  = 0x20000000
)

// GetOutlinkstart Set the bit to start to use outlink descriptor.
func (r *RegisterDmaoutlinkType) GetOutlinkstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaoutlinkFieldOutlinkstartMask) != 0
}

// SetOutlinkstart Set the bit to start to use outlink descriptor.
func (r *RegisterDmaoutlinkType) SetOutlinkstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaoutlinkFieldOutlinkstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaoutlinkFieldOutlinkstartMask)
	}
}

const (
	RegisterDmaoutlinkFieldOutlinkrestartShift = 30
	RegisterDmaoutlinkFieldOutlinkrestartMask  = 0x40000000
)

// GetOutlinkrestart Set the bit to mount on new outlink descriptors.
func (r *RegisterDmaoutlinkType) GetOutlinkrestart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaoutlinkFieldOutlinkrestartMask) != 0
}

// SetOutlinkrestart Set the bit to mount on new outlink descriptors.
func (r *RegisterDmaoutlinkType) SetOutlinkrestart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaoutlinkFieldOutlinkrestartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaoutlinkFieldOutlinkrestartMask)
	}
}

type RegisterDmainlinkType uint32

func (r *RegisterDmainlinkType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmainlinkType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmainlinkType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmainlinkType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmainlinkType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmainlinkFieldInlinkaddrShift = 0
	RegisterDmainlinkFieldInlinkaddrMask  = 0xfffff
)

// GetInlinkaddr The address of the first inlink descriptor.
func (r *RegisterDmainlinkType) GetInlinkaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDmainlinkFieldInlinkaddrMask) >> RegisterDmainlinkFieldInlinkaddrShift)
}

// SetInlinkaddr The address of the first inlink descriptor.
func (r *RegisterDmainlinkType) SetInlinkaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmainlinkFieldInlinkaddrMask)|(uint32(value)<<RegisterDmainlinkFieldInlinkaddrShift))
}

const (
	RegisterDmainlinkFieldInlinkautoretShift = 20
	RegisterDmainlinkFieldInlinkautoretMask  = 0x100000
)

// GetInlinkautoret when the bit is set inlink descriptor returns to the next descriptor while a packet is wrong
func (r *RegisterDmainlinkType) GetInlinkautoret() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmainlinkFieldInlinkautoretMask) != 0
}

// SetInlinkautoret when the bit is set inlink descriptor returns to the next descriptor while a packet is wrong
func (r *RegisterDmainlinkType) SetInlinkautoret(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmainlinkFieldInlinkautoretMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmainlinkFieldInlinkautoretMask)
	}
}

const (
	RegisterDmainlinkFieldInlinkstopShift = 28
	RegisterDmainlinkFieldInlinkstopMask  = 0x10000000
)

// GetInlinkstop Set the bit to stop to use inlink descriptor.
func (r *RegisterDmainlinkType) GetInlinkstop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmainlinkFieldInlinkstopMask) != 0
}

// SetInlinkstop Set the bit to stop to use inlink descriptor.
func (r *RegisterDmainlinkType) SetInlinkstop(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmainlinkFieldInlinkstopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmainlinkFieldInlinkstopMask)
	}
}

const (
	RegisterDmainlinkFieldInlinkstartShift = 29
	RegisterDmainlinkFieldInlinkstartMask  = 0x20000000
)

// GetInlinkstart Set the bit to start to use inlink descriptor.
func (r *RegisterDmainlinkType) GetInlinkstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmainlinkFieldInlinkstartMask) != 0
}

// SetInlinkstart Set the bit to start to use inlink descriptor.
func (r *RegisterDmainlinkType) SetInlinkstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmainlinkFieldInlinkstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmainlinkFieldInlinkstartMask)
	}
}

const (
	RegisterDmainlinkFieldInlinkrestartShift = 30
	RegisterDmainlinkFieldInlinkrestartMask  = 0x40000000
)

// GetInlinkrestart Set the bit to mount on new inlink descriptors.
func (r *RegisterDmainlinkType) GetInlinkrestart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmainlinkFieldInlinkrestartMask) != 0
}

// SetInlinkrestart Set the bit to mount on new inlink descriptors.
func (r *RegisterDmainlinkType) SetInlinkrestart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmainlinkFieldInlinkrestartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmainlinkFieldInlinkrestartMask)
	}
}

type RegisterDmastatusType uint32

func (r *RegisterDmastatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmastatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmastatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmastatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmastatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmastatusFieldDmarxenShift = 0
	RegisterDmastatusFieldDmarxenMask  = 0x1
)

// GetDmarxen spi dma read data status bit.
func (r *RegisterDmastatusType) GetDmarxen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmastatusFieldDmarxenMask) != 0
}

const (
	RegisterDmastatusFieldDmatxenShift = 1
	RegisterDmastatusFieldDmatxenMask  = 0x2
)

// GetDmatxen spi dma write data status bit.
func (r *RegisterDmastatusType) GetDmatxen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmastatusFieldDmatxenMask) != 0
}

type RegisterDmaintenaType uint32

func (r *RegisterDmaintenaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaintenaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaintenaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaintenaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaintenaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaintenaFieldInlinkdscremptyintenaShift = 0
	RegisterDmaintenaFieldInlinkdscremptyintenaMask  = 0x1
)

// GetInlinkdscremptyintena The enable bit for lack of enough inlink descriptors.
func (r *RegisterDmaintenaType) GetInlinkdscremptyintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintenaFieldInlinkdscremptyintenaMask) != 0
}

// SetInlinkdscremptyintena The enable bit for lack of enough inlink descriptors.
func (r *RegisterDmaintenaType) SetInlinkdscremptyintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintenaFieldInlinkdscremptyintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintenaFieldInlinkdscremptyintenaMask)
	}
}

const (
	RegisterDmaintenaFieldOutlinkdscrerrorintenaShift = 1
	RegisterDmaintenaFieldOutlinkdscrerrorintenaMask  = 0x2
)

// GetOutlinkdscrerrorintena The enable bit for outlink descriptor error.
func (r *RegisterDmaintenaType) GetOutlinkdscrerrorintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintenaFieldOutlinkdscrerrorintenaMask) != 0
}

// SetOutlinkdscrerrorintena The enable bit for outlink descriptor error.
func (r *RegisterDmaintenaType) SetOutlinkdscrerrorintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintenaFieldOutlinkdscrerrorintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintenaFieldOutlinkdscrerrorintenaMask)
	}
}

const (
	RegisterDmaintenaFieldInlinkdscrerrorintenaShift = 2
	RegisterDmaintenaFieldInlinkdscrerrorintenaMask  = 0x4
)

// GetInlinkdscrerrorintena The enable bit for inlink descriptor error.
func (r *RegisterDmaintenaType) GetInlinkdscrerrorintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintenaFieldInlinkdscrerrorintenaMask) != 0
}

// SetInlinkdscrerrorintena The enable bit for inlink descriptor error.
func (r *RegisterDmaintenaType) SetInlinkdscrerrorintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintenaFieldInlinkdscrerrorintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintenaFieldInlinkdscrerrorintenaMask)
	}
}

const (
	RegisterDmaintenaFieldIndoneintenaShift = 3
	RegisterDmaintenaFieldIndoneintenaMask  = 0x8
)

// GetIndoneintena The enable bit for completing usage of a inlink descriptor.
func (r *RegisterDmaintenaType) GetIndoneintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintenaFieldIndoneintenaMask) != 0
}

// SetIndoneintena The enable bit for completing usage of a inlink descriptor.
func (r *RegisterDmaintenaType) SetIndoneintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintenaFieldIndoneintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintenaFieldIndoneintenaMask)
	}
}

const (
	RegisterDmaintenaFieldInerreofintenaShift = 4
	RegisterDmaintenaFieldInerreofintenaMask  = 0x10
)

// GetInerreofintena The enable bit for receiving error.
func (r *RegisterDmaintenaType) GetInerreofintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintenaFieldInerreofintenaMask) != 0
}

// SetInerreofintena The enable bit for receiving error.
func (r *RegisterDmaintenaType) SetInerreofintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintenaFieldInerreofintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintenaFieldInerreofintenaMask)
	}
}

const (
	RegisterDmaintenaFieldInsuceofintenaShift = 5
	RegisterDmaintenaFieldInsuceofintenaMask  = 0x20
)

// GetInsuceofintena The enable bit for completing receiving all the packets from host.
func (r *RegisterDmaintenaType) GetInsuceofintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintenaFieldInsuceofintenaMask) != 0
}

// SetInsuceofintena The enable bit for completing receiving all the packets from host.
func (r *RegisterDmaintenaType) SetInsuceofintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintenaFieldInsuceofintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintenaFieldInsuceofintenaMask)
	}
}

const (
	RegisterDmaintenaFieldOutdoneintenaShift = 6
	RegisterDmaintenaFieldOutdoneintenaMask  = 0x40
)

// GetOutdoneintena The enable bit for completing usage of a outlink descriptor .
func (r *RegisterDmaintenaType) GetOutdoneintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintenaFieldOutdoneintenaMask) != 0
}

// SetOutdoneintena The enable bit for completing usage of a outlink descriptor .
func (r *RegisterDmaintenaType) SetOutdoneintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintenaFieldOutdoneintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintenaFieldOutdoneintenaMask)
	}
}

const (
	RegisterDmaintenaFieldOuteofintenaShift = 7
	RegisterDmaintenaFieldOuteofintenaMask  = 0x80
)

// GetOuteofintena The enable bit for sending a packet to host done.
func (r *RegisterDmaintenaType) GetOuteofintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintenaFieldOuteofintenaMask) != 0
}

// SetOuteofintena The enable bit for sending a packet to host done.
func (r *RegisterDmaintenaType) SetOuteofintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintenaFieldOuteofintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintenaFieldOuteofintenaMask)
	}
}

const (
	RegisterDmaintenaFieldOuttotaleofintenaShift = 8
	RegisterDmaintenaFieldOuttotaleofintenaMask  = 0x100
)

// GetOuttotaleofintena The enable bit for sending all the packets to host done.
func (r *RegisterDmaintenaType) GetOuttotaleofintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintenaFieldOuttotaleofintenaMask) != 0
}

// SetOuttotaleofintena The enable bit for sending all the packets to host done.
func (r *RegisterDmaintenaType) SetOuttotaleofintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintenaFieldOuttotaleofintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintenaFieldOuttotaleofintenaMask)
	}
}

type RegisterDmaintrawType uint32

func (r *RegisterDmaintrawType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaintrawType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaintrawType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaintrawType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaintrawType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaintrawFieldInlinkdscremptyintrawShift = 0
	RegisterDmaintrawFieldInlinkdscremptyintrawMask  = 0x1
)

// GetInlinkdscremptyintraw The raw bit for lack of enough inlink descriptors.
func (r *RegisterDmaintrawType) GetInlinkdscremptyintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintrawFieldInlinkdscremptyintrawMask) != 0
}

const (
	RegisterDmaintrawFieldOutlinkdscrerrorintrawShift = 1
	RegisterDmaintrawFieldOutlinkdscrerrorintrawMask  = 0x2
)

// GetOutlinkdscrerrorintraw The raw bit for outlink descriptor error.
func (r *RegisterDmaintrawType) GetOutlinkdscrerrorintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintrawFieldOutlinkdscrerrorintrawMask) != 0
}

const (
	RegisterDmaintrawFieldInlinkdscrerrorintrawShift = 2
	RegisterDmaintrawFieldInlinkdscrerrorintrawMask  = 0x4
)

// GetInlinkdscrerrorintraw The raw bit for inlink descriptor error.
func (r *RegisterDmaintrawType) GetInlinkdscrerrorintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintrawFieldInlinkdscrerrorintrawMask) != 0
}

const (
	RegisterDmaintrawFieldIndoneintrawShift = 3
	RegisterDmaintrawFieldIndoneintrawMask  = 0x8
)

// GetIndoneintraw The raw bit for completing usage of a inlink descriptor.
func (r *RegisterDmaintrawType) GetIndoneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintrawFieldIndoneintrawMask) != 0
}

const (
	RegisterDmaintrawFieldInerreofintrawShift = 4
	RegisterDmaintrawFieldInerreofintrawMask  = 0x10
)

// GetInerreofintraw The raw bit for receiving error.
func (r *RegisterDmaintrawType) GetInerreofintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintrawFieldInerreofintrawMask) != 0
}

const (
	RegisterDmaintrawFieldInsuceofintrawShift = 5
	RegisterDmaintrawFieldInsuceofintrawMask  = 0x20
)

// GetInsuceofintraw The raw bit for completing receiving all the packets from host.
func (r *RegisterDmaintrawType) GetInsuceofintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintrawFieldInsuceofintrawMask) != 0
}

const (
	RegisterDmaintrawFieldOutdoneintrawShift = 6
	RegisterDmaintrawFieldOutdoneintrawMask  = 0x40
)

// GetOutdoneintraw The raw bit for completing usage of a outlink descriptor.
func (r *RegisterDmaintrawType) GetOutdoneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintrawFieldOutdoneintrawMask) != 0
}

const (
	RegisterDmaintrawFieldOuteofintrawShift = 7
	RegisterDmaintrawFieldOuteofintrawMask  = 0x80
)

// GetOuteofintraw The raw bit for sending a packet to host done.
func (r *RegisterDmaintrawType) GetOuteofintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintrawFieldOuteofintrawMask) != 0
}

const (
	RegisterDmaintrawFieldOuttotaleofintrawShift = 8
	RegisterDmaintrawFieldOuttotaleofintrawMask  = 0x100
)

// GetOuttotaleofintraw The raw bit for sending all the packets to host done.
func (r *RegisterDmaintrawType) GetOuttotaleofintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintrawFieldOuttotaleofintrawMask) != 0
}

type RegisterDmaintstType uint32

func (r *RegisterDmaintstType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaintstType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaintstType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaintstType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaintstType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaintstFieldInlinkdscremptyintstShift = 0
	RegisterDmaintstFieldInlinkdscremptyintstMask  = 0x1
)

// GetInlinkdscremptyintst The status bit for lack of enough inlink descriptors.
func (r *RegisterDmaintstType) GetInlinkdscremptyintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintstFieldInlinkdscremptyintstMask) != 0
}

const (
	RegisterDmaintstFieldOutlinkdscrerrorintstShift = 1
	RegisterDmaintstFieldOutlinkdscrerrorintstMask  = 0x2
)

// GetOutlinkdscrerrorintst The status bit for outlink descriptor error.
func (r *RegisterDmaintstType) GetOutlinkdscrerrorintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintstFieldOutlinkdscrerrorintstMask) != 0
}

const (
	RegisterDmaintstFieldInlinkdscrerrorintstShift = 2
	RegisterDmaintstFieldInlinkdscrerrorintstMask  = 0x4
)

// GetInlinkdscrerrorintst The status bit for inlink descriptor error.
func (r *RegisterDmaintstType) GetInlinkdscrerrorintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintstFieldInlinkdscrerrorintstMask) != 0
}

const (
	RegisterDmaintstFieldIndoneintstShift = 3
	RegisterDmaintstFieldIndoneintstMask  = 0x8
)

// GetIndoneintst The status bit for completing usage of a inlink descriptor.
func (r *RegisterDmaintstType) GetIndoneintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintstFieldIndoneintstMask) != 0
}

const (
	RegisterDmaintstFieldInerreofintstShift = 4
	RegisterDmaintstFieldInerreofintstMask  = 0x10
)

// GetInerreofintst The status bit for receiving error.
func (r *RegisterDmaintstType) GetInerreofintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintstFieldInerreofintstMask) != 0
}

const (
	RegisterDmaintstFieldInsuceofintstShift = 5
	RegisterDmaintstFieldInsuceofintstMask  = 0x20
)

// GetInsuceofintst The status bit for completing receiving all the packets from host.
func (r *RegisterDmaintstType) GetInsuceofintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintstFieldInsuceofintstMask) != 0
}

const (
	RegisterDmaintstFieldOutdoneintstShift = 6
	RegisterDmaintstFieldOutdoneintstMask  = 0x40
)

// GetOutdoneintst The status bit for completing usage of a outlink descriptor.
func (r *RegisterDmaintstType) GetOutdoneintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintstFieldOutdoneintstMask) != 0
}

const (
	RegisterDmaintstFieldOuteofintstShift = 7
	RegisterDmaintstFieldOuteofintstMask  = 0x80
)

// GetOuteofintst The status bit for sending a packet to host done.
func (r *RegisterDmaintstType) GetOuteofintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintstFieldOuteofintstMask) != 0
}

const (
	RegisterDmaintstFieldOuttotaleofintstShift = 8
	RegisterDmaintstFieldOuttotaleofintstMask  = 0x100
)

// GetOuttotaleofintst The status bit for sending all the packets to host done.
func (r *RegisterDmaintstType) GetOuttotaleofintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintstFieldOuttotaleofintstMask) != 0
}

type RegisterDmaintclrType uint32

func (r *RegisterDmaintclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaintclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaintclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaintclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaintclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaintclrFieldInlinkdscremptyintclrShift = 0
	RegisterDmaintclrFieldInlinkdscremptyintclrMask  = 0x1
)

// GetInlinkdscremptyintclr The clear bit for lack of enough inlink descriptors.
func (r *RegisterDmaintclrType) GetInlinkdscremptyintclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintclrFieldInlinkdscremptyintclrMask) != 0
}

// SetInlinkdscremptyintclr The clear bit for lack of enough inlink descriptors.
func (r *RegisterDmaintclrType) SetInlinkdscremptyintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintclrFieldInlinkdscremptyintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintclrFieldInlinkdscremptyintclrMask)
	}
}

const (
	RegisterDmaintclrFieldOutlinkdscrerrorintclrShift = 1
	RegisterDmaintclrFieldOutlinkdscrerrorintclrMask  = 0x2
)

// GetOutlinkdscrerrorintclr The clear bit for outlink descriptor error.
func (r *RegisterDmaintclrType) GetOutlinkdscrerrorintclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintclrFieldOutlinkdscrerrorintclrMask) != 0
}

// SetOutlinkdscrerrorintclr The clear bit for outlink descriptor error.
func (r *RegisterDmaintclrType) SetOutlinkdscrerrorintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintclrFieldOutlinkdscrerrorintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintclrFieldOutlinkdscrerrorintclrMask)
	}
}

const (
	RegisterDmaintclrFieldInlinkdscrerrorintclrShift = 2
	RegisterDmaintclrFieldInlinkdscrerrorintclrMask  = 0x4
)

// GetInlinkdscrerrorintclr The clear bit for inlink descriptor error.
func (r *RegisterDmaintclrType) GetInlinkdscrerrorintclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintclrFieldInlinkdscrerrorintclrMask) != 0
}

// SetInlinkdscrerrorintclr The clear bit for inlink descriptor error.
func (r *RegisterDmaintclrType) SetInlinkdscrerrorintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintclrFieldInlinkdscrerrorintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintclrFieldInlinkdscrerrorintclrMask)
	}
}

const (
	RegisterDmaintclrFieldIndoneintclrShift = 3
	RegisterDmaintclrFieldIndoneintclrMask  = 0x8
)

// GetIndoneintclr The clear bit for completing usage of a inlink descriptor.
func (r *RegisterDmaintclrType) GetIndoneintclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintclrFieldIndoneintclrMask) != 0
}

// SetIndoneintclr The clear bit for completing usage of a inlink descriptor.
func (r *RegisterDmaintclrType) SetIndoneintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintclrFieldIndoneintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintclrFieldIndoneintclrMask)
	}
}

const (
	RegisterDmaintclrFieldInerreofintclrShift = 4
	RegisterDmaintclrFieldInerreofintclrMask  = 0x10
)

// GetInerreofintclr The clear bit for receiving error.
func (r *RegisterDmaintclrType) GetInerreofintclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintclrFieldInerreofintclrMask) != 0
}

// SetInerreofintclr The clear bit for receiving error.
func (r *RegisterDmaintclrType) SetInerreofintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintclrFieldInerreofintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintclrFieldInerreofintclrMask)
	}
}

const (
	RegisterDmaintclrFieldInsuceofintclrShift = 5
	RegisterDmaintclrFieldInsuceofintclrMask  = 0x20
)

// GetInsuceofintclr The clear bit for completing receiving all the packets from host.
func (r *RegisterDmaintclrType) GetInsuceofintclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintclrFieldInsuceofintclrMask) != 0
}

// SetInsuceofintclr The clear bit for completing receiving all the packets from host.
func (r *RegisterDmaintclrType) SetInsuceofintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintclrFieldInsuceofintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintclrFieldInsuceofintclrMask)
	}
}

const (
	RegisterDmaintclrFieldOutdoneintclrShift = 6
	RegisterDmaintclrFieldOutdoneintclrMask  = 0x40
)

// GetOutdoneintclr The clear bit for completing usage of a outlink descriptor.
func (r *RegisterDmaintclrType) GetOutdoneintclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintclrFieldOutdoneintclrMask) != 0
}

// SetOutdoneintclr The clear bit for completing usage of a outlink descriptor.
func (r *RegisterDmaintclrType) SetOutdoneintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintclrFieldOutdoneintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintclrFieldOutdoneintclrMask)
	}
}

const (
	RegisterDmaintclrFieldOuteofintclrShift = 7
	RegisterDmaintclrFieldOuteofintclrMask  = 0x80
)

// GetOuteofintclr The clear bit for sending a packet to host done.
func (r *RegisterDmaintclrType) GetOuteofintclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintclrFieldOuteofintclrMask) != 0
}

// SetOuteofintclr The clear bit for sending a packet to host done.
func (r *RegisterDmaintclrType) SetOuteofintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintclrFieldOuteofintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintclrFieldOuteofintclrMask)
	}
}

const (
	RegisterDmaintclrFieldOuttotaleofintclrShift = 8
	RegisterDmaintclrFieldOuttotaleofintclrMask  = 0x100
)

// GetOuttotaleofintclr The clear bit for sending all the packets to host done.
func (r *RegisterDmaintclrType) GetOuttotaleofintclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintclrFieldOuttotaleofintclrMask) != 0
}

// SetOuttotaleofintclr The clear bit for sending all the packets to host done.
func (r *RegisterDmaintclrType) SetOuttotaleofintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintclrFieldOuttotaleofintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintclrFieldOuttotaleofintclrMask)
	}
}

type RegisterInerreofdesaddrType uint32

func (r *RegisterInerreofdesaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInerreofdesaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInerreofdesaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInerreofdesaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInerreofdesaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInerreofdesaddrFieldDmainerreofdesaddrShift = 0
	RegisterInerreofdesaddrFieldDmainerreofdesaddrMask  = 0xffffffff
)

// GetDmainerreofdesaddr The inlink descriptor address when spi dma produce receiving error.
func (r *RegisterInerreofdesaddrType) GetDmainerreofdesaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInerreofdesaddrFieldDmainerreofdesaddrMask) >> RegisterInerreofdesaddrFieldDmainerreofdesaddrShift)
}

type RegisterInsuceofdesaddrType uint32

func (r *RegisterInsuceofdesaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInsuceofdesaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInsuceofdesaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInsuceofdesaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInsuceofdesaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInsuceofdesaddrFieldDmainsuceofdesaddrShift = 0
	RegisterInsuceofdesaddrFieldDmainsuceofdesaddrMask  = 0xffffffff
)

// GetDmainsuceofdesaddr The last inlink descriptor address when spi dma produce from_suc_eof.
func (r *RegisterInsuceofdesaddrType) GetDmainsuceofdesaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInsuceofdesaddrFieldDmainsuceofdesaddrMask) >> RegisterInsuceofdesaddrFieldDmainsuceofdesaddrShift)
}

type RegisterInlinkdscrType uint32

func (r *RegisterInlinkdscrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInlinkdscrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInlinkdscrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInlinkdscrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInlinkdscrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInlinkdscrFieldDmainlinkdscrShift = 0
	RegisterInlinkdscrFieldDmainlinkdscrMask  = 0xffffffff
)

// GetDmainlinkdscr The content of current in descriptor pointer.
func (r *RegisterInlinkdscrType) GetDmainlinkdscr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInlinkdscrFieldDmainlinkdscrMask) >> RegisterInlinkdscrFieldDmainlinkdscrShift)
}

type RegisterInlinkdscrbf0Type uint32

func (r *RegisterInlinkdscrbf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInlinkdscrbf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInlinkdscrbf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInlinkdscrbf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInlinkdscrbf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInlinkdscrbf0FieldDmainlinkdscrbf0Shift = 0
	RegisterInlinkdscrbf0FieldDmainlinkdscrbf0Mask  = 0xffffffff
)

// GetDmainlinkdscrbf0 The content of next in descriptor pointer.
func (r *RegisterInlinkdscrbf0Type) GetDmainlinkdscrbf0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInlinkdscrbf0FieldDmainlinkdscrbf0Mask) >> RegisterInlinkdscrbf0FieldDmainlinkdscrbf0Shift)
}

type RegisterInlinkdscrbf1Type uint32

func (r *RegisterInlinkdscrbf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInlinkdscrbf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInlinkdscrbf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInlinkdscrbf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInlinkdscrbf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInlinkdscrbf1FieldDmainlinkdscrbf1Shift = 0
	RegisterInlinkdscrbf1FieldDmainlinkdscrbf1Mask  = 0xffffffff
)

// GetDmainlinkdscrbf1 The content of current in descriptor data buffer pointer.
func (r *RegisterInlinkdscrbf1Type) GetDmainlinkdscrbf1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInlinkdscrbf1FieldDmainlinkdscrbf1Mask) >> RegisterInlinkdscrbf1FieldDmainlinkdscrbf1Shift)
}

type RegisterOuteofbfrdesaddrType uint32

func (r *RegisterOuteofbfrdesaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOuteofbfrdesaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOuteofbfrdesaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOuteofbfrdesaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOuteofbfrdesaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOuteofbfrdesaddrFieldDmaouteofbfrdesaddrShift = 0
	RegisterOuteofbfrdesaddrFieldDmaouteofbfrdesaddrMask  = 0xffffffff
)

// GetDmaouteofbfrdesaddr The address of buffer relative to the outlink descriptor that produce eof.
func (r *RegisterOuteofbfrdesaddrType) GetDmaouteofbfrdesaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOuteofbfrdesaddrFieldDmaouteofbfrdesaddrMask) >> RegisterOuteofbfrdesaddrFieldDmaouteofbfrdesaddrShift)
}

type RegisterOuteofdesaddrType uint32

func (r *RegisterOuteofdesaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOuteofdesaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOuteofdesaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOuteofdesaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOuteofdesaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOuteofdesaddrFieldDmaouteofdesaddrShift = 0
	RegisterOuteofdesaddrFieldDmaouteofdesaddrMask  = 0xffffffff
)

// GetDmaouteofdesaddr The last outlink descriptor address when spi dma produce to_eof.
func (r *RegisterOuteofdesaddrType) GetDmaouteofdesaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOuteofdesaddrFieldDmaouteofdesaddrMask) >> RegisterOuteofdesaddrFieldDmaouteofdesaddrShift)
}

type RegisterOutlinkdscrType uint32

func (r *RegisterOutlinkdscrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutlinkdscrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutlinkdscrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutlinkdscrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutlinkdscrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutlinkdscrFieldDmaoutlinkdscrShift = 0
	RegisterOutlinkdscrFieldDmaoutlinkdscrMask  = 0xffffffff
)

// GetDmaoutlinkdscr The content of current out descriptor pointer.
func (r *RegisterOutlinkdscrType) GetDmaoutlinkdscr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOutlinkdscrFieldDmaoutlinkdscrMask) >> RegisterOutlinkdscrFieldDmaoutlinkdscrShift)
}

type RegisterOutlinkdscrbf0Type uint32

func (r *RegisterOutlinkdscrbf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutlinkdscrbf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutlinkdscrbf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutlinkdscrbf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutlinkdscrbf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutlinkdscrbf0FieldDmaoutlinkdscrbf0Shift = 0
	RegisterOutlinkdscrbf0FieldDmaoutlinkdscrbf0Mask  = 0xffffffff
)

// GetDmaoutlinkdscrbf0 The content of next out descriptor pointer.
func (r *RegisterOutlinkdscrbf0Type) GetDmaoutlinkdscrbf0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOutlinkdscrbf0FieldDmaoutlinkdscrbf0Mask) >> RegisterOutlinkdscrbf0FieldDmaoutlinkdscrbf0Shift)
}

type RegisterOutlinkdscrbf1Type uint32

func (r *RegisterOutlinkdscrbf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutlinkdscrbf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutlinkdscrbf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutlinkdscrbf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutlinkdscrbf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutlinkdscrbf1FieldDmaoutlinkdscrbf1Shift = 0
	RegisterOutlinkdscrbf1FieldDmaoutlinkdscrbf1Mask  = 0xffffffff
)

// GetDmaoutlinkdscrbf1 The content of current out descriptor data buffer pointer.
func (r *RegisterOutlinkdscrbf1Type) GetDmaoutlinkdscrbf1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOutlinkdscrbf1FieldDmaoutlinkdscrbf1Mask) >> RegisterOutlinkdscrbf1FieldDmaoutlinkdscrbf1Shift)
}

type RegisterDmarstatusType uint32

func (r *RegisterDmarstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmarstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmarstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmarstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmarstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmarstatusFieldDmaoutstatusShift = 0
	RegisterDmarstatusFieldDmaoutstatusMask  = 0xffffffff
)

// GetDmaoutstatus spi dma read data from memory status.
func (r *RegisterDmarstatusType) GetDmaoutstatus() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDmarstatusFieldDmaoutstatusMask) >> RegisterDmarstatusFieldDmaoutstatusShift)
}

type RegisterDmatstatusType uint32

func (r *RegisterDmatstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmatstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmatstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmatstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmatstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmatstatusFieldDmainstatusShift = 0
	RegisterDmatstatusFieldDmainstatusMask  = 0xffffffff
)

// GetDmainstatus spi dma write data to memory status.
func (r *RegisterDmatstatusType) GetDmainstatus() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDmatstatusFieldDmainstatusMask) >> RegisterDmatstatusFieldDmainstatusShift)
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
	RegisterDateFieldDateMask  = 0xfffffff
)

// GetDate SPI register version.
func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}
