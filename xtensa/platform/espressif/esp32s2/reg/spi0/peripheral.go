//go:build xtensa && lx7 && esp32s2

package spi0

import (
	"unsafe"
	"volatile"
)

var (
	Spi0 = (*_spi0)(unsafe.Pointer(uintptr(0x3f403000)))
	Spi1 = (*_spi0)(unsafe.Pointer(uintptr(0x3f402000)))
	Spi2 = (*_spi0)(unsafe.Pointer(uintptr(0x3f424000)))
	Spi3 = (*_spi0)(unsafe.Pointer(uintptr(0x3f425000)))
	Spi4 = (*_spi0)(unsafe.Pointer(uintptr(0x3f437000)))
)

type _spi0 struct {
	Cmd              RegisterCmdType
	Addr             RegisterAddrType
	Ctrl             RegisterCtrlType
	Ctrl1            RegisterCtrl1Type
	Ctrl2            RegisterCtrl2Type
	Clock            RegisterClockType
	User             RegisterUserType
	User1            RegisterUser1Type
	User2            RegisterUser2Type
	Mosidlen         RegisterMosidlenType
	Misodlen         RegisterMisodlenType
	Misc             RegisterMiscType
	Slave            RegisterSlaveType
	Slave1           RegisterSlave1Type
	Slvwrbufdlen     RegisterSlvwrbufdlenType
	Slvrdbufdlen     RegisterSlvrdbufdlenType
	Slvrdbyte        RegisterSlvrdbyteType
	Fsm              RegisterFsmType
	Hold             RegisterHoldType
	Dmaconf          RegisterDmaconfType
	Dmaoutlink       RegisterDmaoutlinkType
	Dmainlink        RegisterDmainlinkType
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
	Dmaoutstatus     RegisterDmaoutstatusType
	Dmainstatus      RegisterDmainstatusType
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
	W16              RegisterW16Type
	W17              RegisterW17Type
	Dinmode          RegisterDinmodeType
	Dinnum           RegisterDinnumType
	Doutmode         RegisterDoutmodeType
	Doutnum          RegisterDoutnumType
	Lcdctrl          RegisterLcdctrlType
	Lcdctrl1         RegisterLcdctrl1Type
	Lcdctrl2         RegisterLcdctrl2Type
	Lcddmode         RegisterLcddmodeType
	Lcddnum          RegisterLcddnumType
	_                [760]byte
	Regdate          RegisterRegdateType
}

// RegisterCmdType Command control register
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
	RegisterCmdFieldConfbitlenShift = 0
	RegisterCmdFieldConfbitlenMask  = 0x7fffff
)

// GetConfbitlen Define the spi_clk cycles of SPI_CONF state. Can be configured in CONF state.
func (r *RegisterCmdType) GetConfbitlen() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCmdFieldConfbitlenMask) >> RegisterCmdFieldConfbitlenShift)
}

// SetConfbitlen Define the spi_clk cycles of SPI_CONF state. Can be configured in CONF state.
func (r *RegisterCmdType) SetConfbitlen(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCmdFieldConfbitlenMask)|(uint32(value)<<RegisterCmdFieldConfbitlenShift))
}

const (
	RegisterCmdFieldUsrShift = 24
	RegisterCmdFieldUsrMask  = 0x1000000
)

// GetUsr User define command enable. An operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable. Can not be changed by CONF_buf.
func (r *RegisterCmdType) GetUsr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmdFieldUsrMask) != 0
}

// SetUsr User define command enable. An operation will be triggered when the bit is set. The bit will be cleared once the operation done.1: enable 0: disable. Can not be changed by CONF_buf.
func (r *RegisterCmdType) SetUsr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCmdFieldUsrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCmdFieldUsrMask)
	}
}

// RegisterAddrType Address value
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

// GetUsraddrvalue [31:8]:address to slave, [7:0]:Reserved. Can be configured in CONF state.
func (r *RegisterAddrType) GetUsraddrvalue() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAddrFieldUsraddrvalueMask) >> RegisterAddrFieldUsraddrvalueShift)
}

// SetUsraddrvalue [31:8]:address to slave, [7:0]:Reserved. Can be configured in CONF state.
func (r *RegisterAddrType) SetUsraddrvalue(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddrFieldUsraddrvalueMask)|(uint32(value)<<RegisterAddrFieldUsraddrvalueShift))
}

// RegisterCtrlType SPI control register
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
	RegisterCtrlFieldExtholdenShift = 2
	RegisterCtrlFieldExtholdenMask  = 0x4
)

// GetExtholden Set the bit to hold spi. The bit is combined with SPI_USR_PREP_HOLD,SPI_USR_CMD_HOLD,SPI_USR_ADDR_HOLD,SPI_USR_DUMMY_HOLD,SPI_USR_DIN_HOLD,SPI_USR_DOUT_HOLD and SPI_USR_HOLD_POL. Can be configured in CONF state.
func (r *RegisterCtrlType) GetExtholden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldExtholdenMask) != 0
}

// SetExtholden Set the bit to hold spi. The bit is combined with SPI_USR_PREP_HOLD,SPI_USR_CMD_HOLD,SPI_USR_ADDR_HOLD,SPI_USR_DUMMY_HOLD,SPI_USR_DIN_HOLD,SPI_USR_DOUT_HOLD and SPI_USR_HOLD_POL. Can be configured in CONF state.
func (r *RegisterCtrlType) SetExtholden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldExtholdenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldExtholdenMask)
	}
}

const (
	RegisterCtrlFieldDummyoutShift = 3
	RegisterCtrlFieldDummyoutMask  = 0x8
)

// GetDummyout In the dummy phase the signal level of spi is output by the spi controller. Can be configured in CONF state.
func (r *RegisterCtrlType) GetDummyout() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldDummyoutMask) != 0
}

// SetDummyout In the dummy phase the signal level of spi is output by the spi controller. Can be configured in CONF state.
func (r *RegisterCtrlType) SetDummyout(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldDummyoutMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldDummyoutMask)
	}
}

const (
	RegisterCtrlFieldFaddrdualShift = 5
	RegisterCtrlFieldFaddrdualMask  = 0x20
)

// GetFaddrdual Apply 2-bit mode during addr phase 1:enable 0: disable. Can be configured in CONF state.
func (r *RegisterCtrlType) GetFaddrdual() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldFaddrdualMask) != 0
}

// SetFaddrdual Apply 2-bit mode during addr phase 1:enable 0: disable. Can be configured in CONF state.
func (r *RegisterCtrlType) SetFaddrdual(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldFaddrdualMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldFaddrdualMask)
	}
}

const (
	RegisterCtrlFieldFaddrquadShift = 6
	RegisterCtrlFieldFaddrquadMask  = 0x40
)

// GetFaddrquad Apply 4-bit mode during addr phase 1:enable 0: disable. Can be configured in CONF state.
func (r *RegisterCtrlType) GetFaddrquad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldFaddrquadMask) != 0
}

// SetFaddrquad Apply 4-bit mode during addr phase 1:enable 0: disable. Can be configured in CONF state.
func (r *RegisterCtrlType) SetFaddrquad(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldFaddrquadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldFaddrquadMask)
	}
}

const (
	RegisterCtrlFieldFaddroctShift = 7
	RegisterCtrlFieldFaddroctMask  = 0x80
)

// GetFaddroct Apply 8-bit mode during addr phase 1:enable 0: disable. Can be configured in CONF state.
func (r *RegisterCtrlType) GetFaddroct() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldFaddroctMask) != 0
}

// SetFaddroct Apply 8-bit mode during addr phase 1:enable 0: disable. Can be configured in CONF state.
func (r *RegisterCtrlType) SetFaddroct(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldFaddroctMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldFaddroctMask)
	}
}

const (
	RegisterCtrlFieldFcmddualShift = 8
	RegisterCtrlFieldFcmddualMask  = 0x100
)

// GetFcmddual Apply 2-bit mode during command phase 1:enable 0: disable. Can be configured in CONF state.
func (r *RegisterCtrlType) GetFcmddual() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldFcmddualMask) != 0
}

// SetFcmddual Apply 2-bit mode during command phase 1:enable 0: disable. Can be configured in CONF state.
func (r *RegisterCtrlType) SetFcmddual(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldFcmddualMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldFcmddualMask)
	}
}

const (
	RegisterCtrlFieldFcmdquadShift = 9
	RegisterCtrlFieldFcmdquadMask  = 0x200
)

// GetFcmdquad Apply 4-bit mode during command phase 1:enable 0: disable. Can be configured in CONF state.
func (r *RegisterCtrlType) GetFcmdquad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldFcmdquadMask) != 0
}

// SetFcmdquad Apply 4-bit mode during command phase 1:enable 0: disable. Can be configured in CONF state.
func (r *RegisterCtrlType) SetFcmdquad(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldFcmdquadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldFcmdquadMask)
	}
}

const (
	RegisterCtrlFieldFcmdoctShift = 10
	RegisterCtrlFieldFcmdoctMask  = 0x400
)

// GetFcmdoct Apply 8-bit mode during command phase 1:enable 0: disable. Can be configured in CONF state.
func (r *RegisterCtrlType) GetFcmdoct() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldFcmdoctMask) != 0
}

// SetFcmdoct Apply 8-bit mode during command phase 1:enable 0: disable. Can be configured in CONF state.
func (r *RegisterCtrlType) SetFcmdoct(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldFcmdoctMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldFcmdoctMask)
	}
}

const (
	RegisterCtrlFieldFreaddualShift = 14
	RegisterCtrlFieldFreaddualMask  = 0x4000
)

// GetFreaddual In the read operations, read-data phase is in 2-bit mode. 1: enable 0: disable. Can be configured in CONF state.
func (r *RegisterCtrlType) GetFreaddual() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldFreaddualMask) != 0
}

// SetFreaddual In the read operations, read-data phase is in 2-bit mode. 1: enable 0: disable. Can be configured in CONF state.
func (r *RegisterCtrlType) SetFreaddual(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldFreaddualMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldFreaddualMask)
	}
}

const (
	RegisterCtrlFieldFreadquadShift = 15
	RegisterCtrlFieldFreadquadMask  = 0x8000
)

// GetFreadquad In the read operations read-data phase is in 4-bit mode. 1: enable 0: disable. Can be configured in CONF state.
func (r *RegisterCtrlType) GetFreadquad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldFreadquadMask) != 0
}

// SetFreadquad In the read operations read-data phase is in 4-bit mode. 1: enable 0: disable. Can be configured in CONF state.
func (r *RegisterCtrlType) SetFreadquad(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldFreadquadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldFreadquadMask)
	}
}

const (
	RegisterCtrlFieldFreadoctShift = 16
	RegisterCtrlFieldFreadoctMask  = 0x10000
)

// GetFreadoct In the read operations read-data phase is in 8-bit mode. 1: enable 0: disable. Can be configured in CONF state.
func (r *RegisterCtrlType) GetFreadoct() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldFreadoctMask) != 0
}

// SetFreadoct In the read operations read-data phase is in 8-bit mode. 1: enable 0: disable. Can be configured in CONF state.
func (r *RegisterCtrlType) SetFreadoct(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldFreadoctMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldFreadoctMask)
	}
}

const (
	RegisterCtrlFieldQpolShift = 18
	RegisterCtrlFieldQpolMask  = 0x40000
)

// GetQpol The bit is used to set MISO line polarity, 1: high 0, low. Can be configured in CONF state.
func (r *RegisterCtrlType) GetQpol() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldQpolMask) != 0
}

// SetQpol The bit is used to set MISO line polarity, 1: high 0, low. Can be configured in CONF state.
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

// GetDpol The bit is used to set MOSI line polarity, 1: high 0, low. Can be configured in CONF state.
func (r *RegisterCtrlType) GetDpol() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldDpolMask) != 0
}

// SetDpol The bit is used to set MOSI line polarity, 1: high 0, low. Can be configured in CONF state.
func (r *RegisterCtrlType) SetDpol(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldDpolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldDpolMask)
	}
}

const (
	RegisterCtrlFieldWpShift = 21
	RegisterCtrlFieldWpMask  = 0x200000
)

// GetWp Write protect signal output when SPI is idle. 1: output high, 0: output low. Can be configured in CONF state.
func (r *RegisterCtrlType) GetWp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldWpMask) != 0
}

// SetWp Write protect signal output when SPI is idle. 1: output high, 0: output low. Can be configured in CONF state.
func (r *RegisterCtrlType) SetWp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldWpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldWpMask)
	}
}

const (
	RegisterCtrlFieldRdbitorderShift = 25
	RegisterCtrlFieldRdbitorderMask  = 0x2000000
)

// GetRdbitorder In read-data (MISO) phase 1: LSB first 0: MSB first. Can be configured in CONF state.
func (r *RegisterCtrlType) GetRdbitorder() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldRdbitorderMask) != 0
}

// SetRdbitorder In read-data (MISO) phase 1: LSB first 0: MSB first. Can be configured in CONF state.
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

// GetWrbitorder In command address write-data (MOSI) phases 1: LSB firs 0: MSB first. Can be configured in CONF state.
func (r *RegisterCtrlType) GetWrbitorder() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldWrbitorderMask) != 0
}

// SetWrbitorder In command address write-data (MOSI) phases 1: LSB firs 0: MSB first. Can be configured in CONF state.
func (r *RegisterCtrlType) SetWrbitorder(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldWrbitorderMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldWrbitorderMask)
	}
}

// RegisterCtrl1Type SPI control register 1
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

// GetClkmode SPI clock mode bits. 0: SPI clock is off when CS inactive 1: SPI clock is delayed one cycle after CS inactive 2: SPI clock is delayed two cycles after CS inactive 3: SPI clock is alwasy on. Can be configured in CONF state.
func (r *RegisterCtrl1Type) GetClkmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1FieldClkmodeMask) >> RegisterCtrl1FieldClkmodeShift)
}

// SetClkmode SPI clock mode bits. 0: SPI clock is off when CS inactive 1: SPI clock is delayed one cycle after CS inactive 2: SPI clock is delayed two cycles after CS inactive 3: SPI clock is alwasy on. Can be configured in CONF state.
func (r *RegisterCtrl1Type) SetClkmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1FieldClkmodeMask)|(uint32(value)<<RegisterCtrl1FieldClkmodeShift))
}

const (
	RegisterCtrl1FieldClkmode13Shift = 2
	RegisterCtrl1FieldClkmode13Mask  = 0x4
)

// GetClkmode13 {CPOL, CPHA},1: support spi clk mode 1 and 3, first edge output data B[0]/B[7]. 0: support spi clk mode 0 and 2, first edge output data B[1]/B[6].
func (r *RegisterCtrl1Type) GetClkmode13() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1FieldClkmode13Mask) != 0
}

// SetClkmode13 {CPOL, CPHA},1: support spi clk mode 1 and 3, first edge output data B[0]/B[7]. 0: support spi clk mode 0 and 2, first edge output data B[1]/B[6].
func (r *RegisterCtrl1Type) SetClkmode13(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1FieldClkmode13Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1FieldClkmode13Mask)
	}
}

const (
	RegisterCtrl1FieldRsckdataoutShift = 3
	RegisterCtrl1FieldRsckdataoutMask  = 0x8
)

// GetRsckdataout It saves half a cycle when tsck is the same as rsck. 1: output data at rsck posedge 0: output data at tsck posedge
func (r *RegisterCtrl1Type) GetRsckdataout() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1FieldRsckdataoutMask) != 0
}

// SetRsckdataout It saves half a cycle when tsck is the same as rsck. 1: output data at rsck posedge 0: output data at tsck posedge
func (r *RegisterCtrl1Type) SetRsckdataout(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1FieldRsckdataoutMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1FieldRsckdataoutMask)
	}
}

const (
	RegisterCtrl1FieldW1617wrenaShift = 4
	RegisterCtrl1FieldW1617wrenaMask  = 0x10
)

// GetW1617wrena 1:SPI_BUF16~SPI_BUF17 can be written 0:SPI_BUF16~SPI_BUF17 can not be written. Can be configured in CONF state.
func (r *RegisterCtrl1Type) GetW1617wrena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1FieldW1617wrenaMask) != 0
}

// SetW1617wrena 1:SPI_BUF16~SPI_BUF17 can be written 0:SPI_BUF16~SPI_BUF17 can not be written. Can be configured in CONF state.
func (r *RegisterCtrl1Type) SetW1617wrena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1FieldW1617wrenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1FieldW1617wrenaMask)
	}
}

const (
	RegisterCtrl1FieldCsholddelayShift = 14
	RegisterCtrl1FieldCsholddelayMask  = 0xfc000
)

// GetCsholddelay SPI cs signal is delayed by spi clock cycles. Can be configured in CONF state.
func (r *RegisterCtrl1Type) GetCsholddelay() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1FieldCsholddelayMask) >> RegisterCtrl1FieldCsholddelayShift)
}

// SetCsholddelay SPI cs signal is delayed by spi clock cycles. Can be configured in CONF state.
func (r *RegisterCtrl1Type) SetCsholddelay(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1FieldCsholddelayMask)|(uint32(value)<<RegisterCtrl1FieldCsholddelayShift))
}

// RegisterCtrl2Type SPI control register 2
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
	RegisterCtrl2FieldCssetuptimeShift = 0
	RegisterCtrl2FieldCssetuptimeMask  = 0x1fff
)

// GetCssetuptime (cycles+1) of prepare phase by spi clock this bits are combined with SPI_CS_SETUP bit. Can be configured in CONF state.
func (r *RegisterCtrl2Type) GetCssetuptime() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2FieldCssetuptimeMask) >> RegisterCtrl2FieldCssetuptimeShift)
}

// SetCssetuptime (cycles+1) of prepare phase by spi clock this bits are combined with SPI_CS_SETUP bit. Can be configured in CONF state.
func (r *RegisterCtrl2Type) SetCssetuptime(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrl2FieldCssetuptimeMask)|(uint32(value)<<RegisterCtrl2FieldCssetuptimeShift))
}

const (
	RegisterCtrl2FieldCsholdtimeShift = 13
	RegisterCtrl2FieldCsholdtimeMask  = 0x3ffe000
)

// GetCsholdtime delay cycles of cs pin by spi clock this bits are combined with SPI_CS_HOLD bit. Can be configured in CONF state.
func (r *RegisterCtrl2Type) GetCsholdtime() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2FieldCsholdtimeMask) >> RegisterCtrl2FieldCsholdtimeShift)
}

// SetCsholdtime delay cycles of cs pin by spi clock this bits are combined with SPI_CS_HOLD bit. Can be configured in CONF state.
func (r *RegisterCtrl2Type) SetCsholdtime(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrl2FieldCsholdtimeMask)|(uint32(value)<<RegisterCtrl2FieldCsholdtimeShift))
}

const (
	RegisterCtrl2FieldCsdelaymodeShift = 26
	RegisterCtrl2FieldCsdelaymodeMask  = 0x1c000000
)

// GetCsdelaymode spi_cs signal is delayed by spi_clk . 0: zero 1: if SPI_CK_OUT_EDGE or SPI_CK_IDLE_EDGE is set 1 delayed by half cycle else delayed by one cycle 2: if SPI_CK_OUT_EDGE or SPI_CK_IDLE_EDGE is set 1 delayed by one cycle, else delayed by half cycle 3: delayed one cycle. Can be configured in CONF state.
func (r *RegisterCtrl2Type) GetCsdelaymode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2FieldCsdelaymodeMask) >> RegisterCtrl2FieldCsdelaymodeShift)
}

// SetCsdelaymode spi_cs signal is delayed by spi_clk . 0: zero 1: if SPI_CK_OUT_EDGE or SPI_CK_IDLE_EDGE is set 1 delayed by half cycle else delayed by one cycle 2: if SPI_CK_OUT_EDGE or SPI_CK_IDLE_EDGE is set 1 delayed by one cycle, else delayed by half cycle 3: delayed one cycle. Can be configured in CONF state.
func (r *RegisterCtrl2Type) SetCsdelaymode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrl2FieldCsdelaymodeMask)|(uint32(value)<<RegisterCtrl2FieldCsdelaymodeShift))
}

const (
	RegisterCtrl2FieldCsdelaynumShift = 29
	RegisterCtrl2FieldCsdelaynumMask  = 0x60000000
)

// GetCsdelaynum spi_cs signal is delayed by system clock cycles. Can be configured in CONF state.
func (r *RegisterCtrl2Type) GetCsdelaynum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2FieldCsdelaynumMask) >> RegisterCtrl2FieldCsdelaynumShift)
}

// SetCsdelaynum spi_cs signal is delayed by system clock cycles. Can be configured in CONF state.
func (r *RegisterCtrl2Type) SetCsdelaynum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrl2FieldCsdelaynumMask)|(uint32(value)<<RegisterCtrl2FieldCsdelaynumShift))
}

// RegisterClockType SPI clock control register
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

// GetClkcntl In the master mode it must be equal to SPI_CLKCNT_N. In the slave mode it must be 0. Can be configured in CONF state.
func (r *RegisterClockType) GetClkcntl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClockFieldClkcntlMask) >> RegisterClockFieldClkcntlShift)
}

// SetClkcntl In the master mode it must be equal to SPI_CLKCNT_N. In the slave mode it must be 0. Can be configured in CONF state.
func (r *RegisterClockType) SetClkcntl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClockFieldClkcntlMask)|(uint32(value)<<RegisterClockFieldClkcntlShift))
}

const (
	RegisterClockFieldClkcnthShift = 6
	RegisterClockFieldClkcnthMask  = 0xfc0
)

// GetClkcnth In the master mode it must be floor((SPI_CLKCNT_N+1)/2-1). In the slave mode it must be 0. Can be configured in CONF state.
func (r *RegisterClockType) GetClkcnth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClockFieldClkcnthMask) >> RegisterClockFieldClkcnthShift)
}

// SetClkcnth In the master mode it must be floor((SPI_CLKCNT_N+1)/2-1). In the slave mode it must be 0. Can be configured in CONF state.
func (r *RegisterClockType) SetClkcnth(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClockFieldClkcnthMask)|(uint32(value)<<RegisterClockFieldClkcnthShift))
}

const (
	RegisterClockFieldClkcntnShift = 12
	RegisterClockFieldClkcntnMask  = 0x3f000
)

// GetClkcntn In the master mode it is the divider of spi_clk. So spi_clk frequency is system/(SPI_CLKDIV_PRE+1)/(SPI_CLKCNT_N+1). Can be configured in CONF state.
func (r *RegisterClockType) GetClkcntn() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClockFieldClkcntnMask) >> RegisterClockFieldClkcntnShift)
}

// SetClkcntn In the master mode it is the divider of spi_clk. So spi_clk frequency is system/(SPI_CLKDIV_PRE+1)/(SPI_CLKCNT_N+1). Can be configured in CONF state.
func (r *RegisterClockType) SetClkcntn(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClockFieldClkcntnMask)|(uint32(value)<<RegisterClockFieldClkcntnShift))
}

const (
	RegisterClockFieldClkdivpreShift = 18
	RegisterClockFieldClkdivpreMask  = 0x7ffc0000
)

// GetClkdivpre In the master mode it is pre-divider of spi_clk. Can be configured in CONF state.
func (r *RegisterClockType) GetClkdivpre() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterClockFieldClkdivpreMask) >> RegisterClockFieldClkdivpreShift)
}

// SetClkdivpre In the master mode it is pre-divider of spi_clk. Can be configured in CONF state.
func (r *RegisterClockType) SetClkdivpre(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClockFieldClkdivpreMask)|(uint32(value)<<RegisterClockFieldClkdivpreShift))
}

const (
	RegisterClockFieldClkequsysclkShift = 31
	RegisterClockFieldClkequsysclkMask  = 0x80000000
)

// GetClkequsysclk In the master mode 1: spi_clk is eqaul to system 0: spi_clk is divided from system clock. Can be configured in CONF state.
func (r *RegisterClockType) GetClkequsysclk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClockFieldClkequsysclkMask) != 0
}

// SetClkequsysclk In the master mode 1: spi_clk is eqaul to system 0: spi_clk is divided from system clock. Can be configured in CONF state.
func (r *RegisterClockType) SetClkequsysclk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClockFieldClkequsysclkMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClockFieldClkequsysclkMask)
	}
}

// RegisterUserType SPI USER control register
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

// GetDoutdin Set the bit to enable full duplex communication. 1: enable 0: disable. Can be configured in CONF state.
func (r *RegisterUserType) GetDoutdin() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldDoutdinMask) != 0
}

// SetDoutdin Set the bit to enable full duplex communication. 1: enable 0: disable. Can be configured in CONF state.
func (r *RegisterUserType) SetDoutdin(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUserFieldDoutdinMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUserFieldDoutdinMask)
	}
}

const (
	RegisterUserFieldQpimodeShift = 3
	RegisterUserFieldQpimodeMask  = 0x8
)

// GetQpimode Both for master mode and slave mode. 1: spi controller is in QPI mode. 0: others. Can be configured in CONF state.
func (r *RegisterUserType) GetQpimode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldQpimodeMask) != 0
}

// SetQpimode Both for master mode and slave mode. 1: spi controller is in QPI mode. 0: others. Can be configured in CONF state.
func (r *RegisterUserType) SetQpimode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUserFieldQpimodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUserFieldQpimodeMask)
	}
}

const (
	RegisterUserFieldOpimodeShift = 4
	RegisterUserFieldOpimodeMask  = 0x10
)

// GetOpimode Just for master mode. 1: spi controller is in OPI mode (all in 8-bit mode). 0: others. Can be configured in CONF state.
func (r *RegisterUserType) GetOpimode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldOpimodeMask) != 0
}

// SetOpimode Just for master mode. 1: spi controller is in OPI mode (all in 8-bit mode). 0: others. Can be configured in CONF state.
func (r *RegisterUserType) SetOpimode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUserFieldOpimodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUserFieldOpimodeMask)
	}
}

const (
	RegisterUserFieldTsckiedgeShift = 5
	RegisterUserFieldTsckiedgeMask  = 0x20
)

// GetTsckiedge In the slave mode, this bit can be used to change the polarity of tsck. 0: tsck = spi_ck_i. 1:tsck = !spi_ck_i.
func (r *RegisterUserType) GetTsckiedge() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldTsckiedgeMask) != 0
}

// SetTsckiedge In the slave mode, this bit can be used to change the polarity of tsck. 0: tsck = spi_ck_i. 1:tsck = !spi_ck_i.
func (r *RegisterUserType) SetTsckiedge(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUserFieldTsckiedgeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUserFieldTsckiedgeMask)
	}
}

const (
	RegisterUserFieldCsholdShift = 6
	RegisterUserFieldCsholdMask  = 0x40
)

// GetCshold spi cs keep low when spi is in done phase. 1: enable 0: disable. Can be configured in CONF state.
func (r *RegisterUserType) GetCshold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldCsholdMask) != 0
}

// SetCshold spi cs keep low when spi is in done phase. 1: enable 0: disable. Can be configured in CONF state.
func (r *RegisterUserType) SetCshold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUserFieldCsholdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUserFieldCsholdMask)
	}
}

const (
	RegisterUserFieldCssetupShift = 7
	RegisterUserFieldCssetupMask  = 0x80
)

// GetCssetup spi cs is enable when spi is in prepare phase. 1: enable 0: disable. Can be configured in CONF state.
func (r *RegisterUserType) GetCssetup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldCssetupMask) != 0
}

// SetCssetup spi cs is enable when spi is in prepare phase. 1: enable 0: disable. Can be configured in CONF state.
func (r *RegisterUserType) SetCssetup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUserFieldCssetupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUserFieldCssetupMask)
	}
}

const (
	RegisterUserFieldRsckiedgeShift = 8
	RegisterUserFieldRsckiedgeMask  = 0x100
)

// GetRsckiedge In the slave mode, this bit can be used to change the polarity of rsck. 0: rsck = !spi_ck_i. 1:rsck = spi_ck_i.
func (r *RegisterUserType) GetRsckiedge() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldRsckiedgeMask) != 0
}

// SetRsckiedge In the slave mode, this bit can be used to change the polarity of rsck. 0: rsck = !spi_ck_i. 1:rsck = spi_ck_i.
func (r *RegisterUserType) SetRsckiedge(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUserFieldRsckiedgeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUserFieldRsckiedgeMask)
	}
}

const (
	RegisterUserFieldCkoutedgeShift = 9
	RegisterUserFieldCkoutedgeMask  = 0x200
)

// GetCkoutedge the bit combined with SPI_DOUT_MODE register to set mosi signal delay mode. Can be configured in CONF state.
func (r *RegisterUserType) GetCkoutedge() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldCkoutedgeMask) != 0
}

// SetCkoutedge the bit combined with SPI_DOUT_MODE register to set mosi signal delay mode. Can be configured in CONF state.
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

// GetRdbyteorder In read-data (MISO) phase 1: big-endian 0: little_endian. Can be configured in CONF state.
func (r *RegisterUserType) GetRdbyteorder() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldRdbyteorderMask) != 0
}

// SetRdbyteorder In read-data (MISO) phase 1: big-endian 0: little_endian. Can be configured in CONF state.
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

// GetWrbyteorder In command address write-data (MOSI) phases 1: big-endian 0: litte_endian. Can be configured in CONF state.
func (r *RegisterUserType) GetWrbyteorder() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldWrbyteorderMask) != 0
}

// SetWrbyteorder In command address write-data (MOSI) phases 1: big-endian 0: litte_endian. Can be configured in CONF state.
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

// GetFwritedual In the write operations read-data phase is in 2-bit mode. Can be configured in CONF state.
func (r *RegisterUserType) GetFwritedual() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldFwritedualMask) != 0
}

// SetFwritedual In the write operations read-data phase is in 2-bit mode. Can be configured in CONF state.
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

// GetFwritequad In the write operations read-data phase is in 4-bit mode. Can be configured in CONF state.
func (r *RegisterUserType) GetFwritequad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldFwritequadMask) != 0
}

// SetFwritequad In the write operations read-data phase is in 4-bit mode. Can be configured in CONF state.
func (r *RegisterUserType) SetFwritequad(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUserFieldFwritequadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUserFieldFwritequadMask)
	}
}

const (
	RegisterUserFieldFwriteoctShift = 14
	RegisterUserFieldFwriteoctMask  = 0x4000
)

// GetFwriteoct In the write operations read-data phase is in 8-bit mode. Can be configured in CONF state.
func (r *RegisterUserType) GetFwriteoct() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldFwriteoctMask) != 0
}

// SetFwriteoct In the write operations read-data phase is in 8-bit mode. Can be configured in CONF state.
func (r *RegisterUserType) SetFwriteoct(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUserFieldFwriteoctMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUserFieldFwriteoctMask)
	}
}

const (
	RegisterUserFieldUsrconfnxtShift = 15
	RegisterUserFieldUsrconfnxtMask  = 0x8000
)

// GetUsrconfnxt 1: Enable the DMA CONF phase of next seg-trans operation, which means seg-trans will continue. 0: The seg-trans will end after the current SPI seg-trans or this is not seg-trans mode. Can be configured in CONF state.
func (r *RegisterUserType) GetUsrconfnxt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldUsrconfnxtMask) != 0
}

// SetUsrconfnxt 1: Enable the DMA CONF phase of next seg-trans operation, which means seg-trans will continue. 0: The seg-trans will end after the current SPI seg-trans or this is not seg-trans mode. Can be configured in CONF state.
func (r *RegisterUserType) SetUsrconfnxt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUserFieldUsrconfnxtMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUserFieldUsrconfnxtMask)
	}
}

const (
	RegisterUserFieldSioShift = 16
	RegisterUserFieldSioMask  = 0x10000
)

// GetSio Set the bit to enable 3-line half duplex communication mosi and miso signals share the same pin. 1: enable 0: disable. Can be configured in CONF state.
func (r *RegisterUserType) GetSio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldSioMask) != 0
}

// SetSio Set the bit to enable 3-line half duplex communication mosi and miso signals share the same pin. 1: enable 0: disable. Can be configured in CONF state.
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

// GetUsrholdpol It is combined with hold bits to set the polarity of spi hold line 1: spi will be held when spi hold line is high 0: spi will be held when spi hold line is low. Can be configured in CONF state.
func (r *RegisterUserType) GetUsrholdpol() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldUsrholdpolMask) != 0
}

// SetUsrholdpol It is combined with hold bits to set the polarity of spi hold line 1: spi will be held when spi hold line is high 0: spi will be held when spi hold line is low. Can be configured in CONF state.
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

// GetUsrdouthold spi is hold at data out state the bit are combined with SPI_USR_HOLD_POL bit. Can be configured in CONF state.
func (r *RegisterUserType) GetUsrdouthold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldUsrdoutholdMask) != 0
}

// SetUsrdouthold spi is hold at data out state the bit are combined with SPI_USR_HOLD_POL bit. Can be configured in CONF state.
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

// GetUsrdinhold spi is hold at data in state the bit are combined with SPI_USR_HOLD_POL bit. Can be configured in CONF state.
func (r *RegisterUserType) GetUsrdinhold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldUsrdinholdMask) != 0
}

// SetUsrdinhold spi is hold at data in state the bit are combined with SPI_USR_HOLD_POL bit. Can be configured in CONF state.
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

// GetUsrdummyhold spi is hold at dummy state the bit are combined with SPI_USR_HOLD_POL bit. Can be configured in CONF state.
func (r *RegisterUserType) GetUsrdummyhold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldUsrdummyholdMask) != 0
}

// SetUsrdummyhold spi is hold at dummy state the bit are combined with SPI_USR_HOLD_POL bit. Can be configured in CONF state.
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

// GetUsraddrhold spi is hold at address state the bit are combined with SPI_USR_HOLD_POL bit. Can be configured in CONF state.
func (r *RegisterUserType) GetUsraddrhold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldUsraddrholdMask) != 0
}

// SetUsraddrhold spi is hold at address state the bit are combined with SPI_USR_HOLD_POL bit. Can be configured in CONF state.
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

// GetUsrcmdhold spi is hold at command state the bit are combined with SPI_USR_HOLD_POL bit. Can be configured in CONF state.
func (r *RegisterUserType) GetUsrcmdhold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldUsrcmdholdMask) != 0
}

// SetUsrcmdhold spi is hold at command state the bit are combined with SPI_USR_HOLD_POL bit. Can be configured in CONF state.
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

// GetUsrprephold spi is hold at prepare state the bit are combined with SPI_USR_HOLD_POL bit. Can be configured in CONF state.
func (r *RegisterUserType) GetUsrprephold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldUsrprepholdMask) != 0
}

// SetUsrprephold spi is hold at prepare state the bit are combined with SPI_USR_HOLD_POL bit. Can be configured in CONF state.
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

// GetUsrmisohighpart read-data phase only access to high-part of the buffer SPI_BUF8~SPI_BUF17. 1: enable 0: disable. Can be configured in CONF state.
func (r *RegisterUserType) GetUsrmisohighpart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldUsrmisohighpartMask) != 0
}

// SetUsrmisohighpart read-data phase only access to high-part of the buffer SPI_BUF8~SPI_BUF17. 1: enable 0: disable. Can be configured in CONF state.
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

// GetUsrmosihighpart write-data phase only access to high-part of the buffer SPI_BUF8~SPI_BUF17. 1: enable 0: disable. Can be configured in CONF state.
func (r *RegisterUserType) GetUsrmosihighpart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldUsrmosihighpartMask) != 0
}

// SetUsrmosihighpart write-data phase only access to high-part of the buffer SPI_BUF8~SPI_BUF17. 1: enable 0: disable. Can be configured in CONF state.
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

// GetUsrdummyidle spi clock is disable in dummy phase when the bit is enable. Can be configured in CONF state.
func (r *RegisterUserType) GetUsrdummyidle() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldUsrdummyidleMask) != 0
}

// SetUsrdummyidle spi clock is disable in dummy phase when the bit is enable. Can be configured in CONF state.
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

// GetUsrmosi This bit enable the write-data phase of an operation. Can be configured in CONF state.
func (r *RegisterUserType) GetUsrmosi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldUsrmosiMask) != 0
}

// SetUsrmosi This bit enable the write-data phase of an operation. Can be configured in CONF state.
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

// GetUsrmiso This bit enable the read-data phase of an operation. Can be configured in CONF state.
func (r *RegisterUserType) GetUsrmiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldUsrmisoMask) != 0
}

// SetUsrmiso This bit enable the read-data phase of an operation. Can be configured in CONF state.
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

// GetUsrdummy This bit enable the dummy phase of an operation. Can be configured in CONF state.
func (r *RegisterUserType) GetUsrdummy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldUsrdummyMask) != 0
}

// SetUsrdummy This bit enable the dummy phase of an operation. Can be configured in CONF state.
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

// GetUsraddr This bit enable the address phase of an operation. Can be configured in CONF state.
func (r *RegisterUserType) GetUsraddr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldUsraddrMask) != 0
}

// SetUsraddr This bit enable the address phase of an operation. Can be configured in CONF state.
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

// GetUsrcommand This bit enable the command phase of an operation. Can be configured in CONF state.
func (r *RegisterUserType) GetUsrcommand() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldUsrcommandMask) != 0
}

// SetUsrcommand This bit enable the command phase of an operation. Can be configured in CONF state.
func (r *RegisterUserType) SetUsrcommand(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUserFieldUsrcommandMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUserFieldUsrcommandMask)
	}
}

// RegisterUser1Type SPI USER control register 1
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

// GetUsrdummycyclelen The length in spi_clk cycles of dummy phase. The register value shall be (cycle_num-1). Can be configured in CONF state.
func (r *RegisterUser1Type) GetUsrdummycyclelen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUser1FieldUsrdummycyclelenMask) >> RegisterUser1FieldUsrdummycyclelenShift)
}

// SetUsrdummycyclelen The length in spi_clk cycles of dummy phase. The register value shall be (cycle_num-1). Can be configured in CONF state.
func (r *RegisterUser1Type) SetUsrdummycyclelen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUser1FieldUsrdummycyclelenMask)|(uint32(value)<<RegisterUser1FieldUsrdummycyclelenShift))
}

const (
	RegisterUser1FieldUsraddrbitlenShift = 27
	RegisterUser1FieldUsraddrbitlenMask  = 0xf8000000
)

// GetUsraddrbitlen The length in bits of address phase. The register value shall be (bit_num-1). Can be configured in CONF state.
func (r *RegisterUser1Type) GetUsraddrbitlen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUser1FieldUsraddrbitlenMask) >> RegisterUser1FieldUsraddrbitlenShift)
}

// SetUsraddrbitlen The length in bits of address phase. The register value shall be (bit_num-1). Can be configured in CONF state.
func (r *RegisterUser1Type) SetUsraddrbitlen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUser1FieldUsraddrbitlenMask)|(uint32(value)<<RegisterUser1FieldUsraddrbitlenShift))
}

// RegisterUser2Type SPI USER control register 2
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

// GetUsrcommandvalue The value of command. Can be configured in CONF state.
func (r *RegisterUser2Type) GetUsrcommandvalue() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterUser2FieldUsrcommandvalueMask) >> RegisterUser2FieldUsrcommandvalueShift)
}

// SetUsrcommandvalue The value of command. Can be configured in CONF state.
func (r *RegisterUser2Type) SetUsrcommandvalue(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUser2FieldUsrcommandvalueMask)|(uint32(value)<<RegisterUser2FieldUsrcommandvalueShift))
}

const (
	RegisterUser2FieldUsrcommandbitlenShift = 28
	RegisterUser2FieldUsrcommandbitlenMask  = 0xf0000000
)

// GetUsrcommandbitlen The length in bits of command phase. The register value shall be (bit_num-1). Can be configured in CONF state.
func (r *RegisterUser2Type) GetUsrcommandbitlen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUser2FieldUsrcommandbitlenMask) >> RegisterUser2FieldUsrcommandbitlenShift)
}

// SetUsrcommandbitlen The length in bits of command phase. The register value shall be (bit_num-1). Can be configured in CONF state.
func (r *RegisterUser2Type) SetUsrcommandbitlen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUser2FieldUsrcommandbitlenMask)|(uint32(value)<<RegisterUser2FieldUsrcommandbitlenShift))
}

// RegisterMosidlenType MOSI length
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
	RegisterMosidlenFieldUsrmosidbitlenMask  = 0x7fffff
)

// GetUsrmosidbitlen The length in bits of write-data. The register value shall be (bit_num-1). Can be configured in CONF state.
func (r *RegisterMosidlenType) GetUsrmosidbitlen() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterMosidlenFieldUsrmosidbitlenMask) >> RegisterMosidlenFieldUsrmosidbitlenShift)
}

// SetUsrmosidbitlen The length in bits of write-data. The register value shall be (bit_num-1). Can be configured in CONF state.
func (r *RegisterMosidlenType) SetUsrmosidbitlen(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMosidlenFieldUsrmosidbitlenMask)|(uint32(value)<<RegisterMosidlenFieldUsrmosidbitlenShift))
}

// RegisterMisodlenType MISO length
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
	RegisterMisodlenFieldUsrmisodbitlenMask  = 0x7fffff
)

// GetUsrmisodbitlen The length in bits of read-data. The register value shall be (bit_num-1). Can be configured in CONF state.
func (r *RegisterMisodlenType) GetUsrmisodbitlen() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterMisodlenFieldUsrmisodbitlenMask) >> RegisterMisodlenFieldUsrmisodbitlenShift)
}

// SetUsrmisodbitlen The length in bits of read-data. The register value shall be (bit_num-1). Can be configured in CONF state.
func (r *RegisterMisodlenType) SetUsrmisodbitlen(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisodlenFieldUsrmisodbitlenMask)|(uint32(value)<<RegisterMisodlenFieldUsrmisodbitlenShift))
}

// RegisterMiscType SPI misc register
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

// GetCs0dis SPI CS0 pin enable, 1: disable CS0, 0: SPI_CS0 signal is from/to CS0 pin. Can be configured in CONF state.
func (r *RegisterMiscType) GetCs0dis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMiscFieldCs0disMask) != 0
}

// SetCs0dis SPI CS0 pin enable, 1: disable CS0, 0: SPI_CS0 signal is from/to CS0 pin. Can be configured in CONF state.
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

// GetCs1dis SPI CS1 pin enable, 1: disable CS1, 0: SPI_CS1 signal is from/to CS1 pin. Can be configured in CONF state.
func (r *RegisterMiscType) GetCs1dis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMiscFieldCs1disMask) != 0
}

// SetCs1dis SPI CS1 pin enable, 1: disable CS1, 0: SPI_CS1 signal is from/to CS1 pin. Can be configured in CONF state.
func (r *RegisterMiscType) SetCs1dis(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMiscFieldCs1disMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMiscFieldCs1disMask)
	}
}

const (
	RegisterMiscFieldCs2disShift = 2
	RegisterMiscFieldCs2disMask  = 0x4
)

// GetCs2dis SPI CS2 pin enable, 1: disable CS2, 0: SPI_CS2 signal is from/to CS2 pin. Can be configured in CONF state.
func (r *RegisterMiscType) GetCs2dis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMiscFieldCs2disMask) != 0
}

// SetCs2dis SPI CS2 pin enable, 1: disable CS2, 0: SPI_CS2 signal is from/to CS2 pin. Can be configured in CONF state.
func (r *RegisterMiscType) SetCs2dis(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMiscFieldCs2disMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMiscFieldCs2disMask)
	}
}

const (
	RegisterMiscFieldCs3disShift = 3
	RegisterMiscFieldCs3disMask  = 0x8
)

// GetCs3dis SPI CS3 pin enable, 1: disable CS3, 0: SPI_CS3 signal is from/to CS3 pin. Can be configured in CONF state.
func (r *RegisterMiscType) GetCs3dis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMiscFieldCs3disMask) != 0
}

// SetCs3dis SPI CS3 pin enable, 1: disable CS3, 0: SPI_CS3 signal is from/to CS3 pin. Can be configured in CONF state.
func (r *RegisterMiscType) SetCs3dis(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMiscFieldCs3disMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMiscFieldCs3disMask)
	}
}

const (
	RegisterMiscFieldCs4disShift = 4
	RegisterMiscFieldCs4disMask  = 0x10
)

// GetCs4dis SPI CS4 pin enable, 1: disable CS4, 0: SPI_CS4 signal is from/to CS4 pin. Can be configured in CONF state.
func (r *RegisterMiscType) GetCs4dis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMiscFieldCs4disMask) != 0
}

// SetCs4dis SPI CS4 pin enable, 1: disable CS4, 0: SPI_CS4 signal is from/to CS4 pin. Can be configured in CONF state.
func (r *RegisterMiscType) SetCs4dis(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMiscFieldCs4disMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMiscFieldCs4disMask)
	}
}

const (
	RegisterMiscFieldCs5disShift = 5
	RegisterMiscFieldCs5disMask  = 0x20
)

// GetCs5dis SPI CS5 pin enable, 1: disable CS5, 0: SPI_CS5 signal is from/to CS5 pin. Can be configured in CONF state.
func (r *RegisterMiscType) GetCs5dis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMiscFieldCs5disMask) != 0
}

// SetCs5dis SPI CS5 pin enable, 1: disable CS5, 0: SPI_CS5 signal is from/to CS5 pin. Can be configured in CONF state.
func (r *RegisterMiscType) SetCs5dis(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMiscFieldCs5disMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMiscFieldCs5disMask)
	}
}

const (
	RegisterMiscFieldCkdisShift = 6
	RegisterMiscFieldCkdisMask  = 0x40
)

// GetCkdis 1: spi clk out disable, 0: spi clk out enable. Can be configured in CONF state.
func (r *RegisterMiscType) GetCkdis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMiscFieldCkdisMask) != 0
}

// SetCkdis 1: spi clk out disable, 0: spi clk out enable. Can be configured in CONF state.
func (r *RegisterMiscType) SetCkdis(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMiscFieldCkdisMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMiscFieldCkdisMask)
	}
}

const (
	RegisterMiscFieldMastercspolShift = 7
	RegisterMiscFieldMastercspolMask  = 0x1f80
)

// GetMastercspol In the master mode the bits are the polarity of spi cs line, the value is equivalent to spi_cs ^ SPI_MASTER_CS_POL. Can be configured in CONF state.
func (r *RegisterMiscType) GetMastercspol() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMiscFieldMastercspolMask) >> RegisterMiscFieldMastercspolShift)
}

// SetMastercspol In the master mode the bits are the polarity of spi cs line, the value is equivalent to spi_cs ^ SPI_MASTER_CS_POL. Can be configured in CONF state.
func (r *RegisterMiscType) SetMastercspol(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMiscFieldMastercspolMask)|(uint32(value)<<RegisterMiscFieldMastercspolShift))
}

const (
	RegisterMiscFieldClkdatadtrenShift = 16
	RegisterMiscFieldClkdatadtrenMask  = 0x10000
)

// GetClkdatadtren 1: SPI master DTR mode is applied to SPI clk, data and spi_dqs. 0: SPI master DTR mode is only applied to spi_dqs. This bit should be used with bit 17/18/19.
func (r *RegisterMiscType) GetClkdatadtren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMiscFieldClkdatadtrenMask) != 0
}

// SetClkdatadtren 1: SPI master DTR mode is applied to SPI clk, data and spi_dqs. 0: SPI master DTR mode is only applied to spi_dqs. This bit should be used with bit 17/18/19.
func (r *RegisterMiscType) SetClkdatadtren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMiscFieldClkdatadtrenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMiscFieldClkdatadtrenMask)
	}
}

const (
	RegisterMiscFieldDatadtrenShift = 17
	RegisterMiscFieldDatadtrenMask  = 0x20000
)

// GetDatadtren 1: SPI clk and data of SPI_DOUT and SPI_DIN state are in DTR mode, including master 1/2/4/8-bm. 0: SPI clk and data of SPI_DOUT and SPI_DIN state are in STR mode. Can be configured in CONF state.
func (r *RegisterMiscType) GetDatadtren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMiscFieldDatadtrenMask) != 0
}

// SetDatadtren 1: SPI clk and data of SPI_DOUT and SPI_DIN state are in DTR mode, including master 1/2/4/8-bm. 0: SPI clk and data of SPI_DOUT and SPI_DIN state are in STR mode. Can be configured in CONF state.
func (r *RegisterMiscType) SetDatadtren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMiscFieldDatadtrenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMiscFieldDatadtrenMask)
	}
}

const (
	RegisterMiscFieldAddrdtrenShift = 18
	RegisterMiscFieldAddrdtrenMask  = 0x40000
)

// GetAddrdtren 1: SPI clk and data of SPI_SEND_ADDR state are in DTR mode, including master 1/2/4/8-bm. 0: SPI clk and data of SPI_SEND_ADDR state are in STR mode. Can be configured in CONF state.
func (r *RegisterMiscType) GetAddrdtren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMiscFieldAddrdtrenMask) != 0
}

// SetAddrdtren 1: SPI clk and data of SPI_SEND_ADDR state are in DTR mode, including master 1/2/4/8-bm. 0: SPI clk and data of SPI_SEND_ADDR state are in STR mode. Can be configured in CONF state.
func (r *RegisterMiscType) SetAddrdtren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMiscFieldAddrdtrenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMiscFieldAddrdtrenMask)
	}
}

const (
	RegisterMiscFieldCmddtrenShift = 19
	RegisterMiscFieldCmddtrenMask  = 0x80000
)

// GetCmddtren 1: SPI clk and data of SPI_SEND_CMD state are in DTR mode, including master 1/2/4/8-bm. 0: SPI clk and data of SPI_SEND_CMD state are in STR mode. Can be configured in CONF state.
func (r *RegisterMiscType) GetCmddtren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMiscFieldCmddtrenMask) != 0
}

// SetCmddtren 1: SPI clk and data of SPI_SEND_CMD state are in DTR mode, including master 1/2/4/8-bm. 0: SPI clk and data of SPI_SEND_CMD state are in STR mode. Can be configured in CONF state.
func (r *RegisterMiscType) SetCmddtren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMiscFieldCmddtrenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMiscFieldCmddtrenMask)
	}
}

const (
	RegisterMiscFieldCddatasetShift = 20
	RegisterMiscFieldCddatasetMask  = 0x100000
)

// GetCddataset 1: spi_cd = !SPI_CD_IDLE_EDGE when SPI_ST[3:0] is in SPI_DOUT or SPI_DIN state. 0: spi_cd = SPI_CD_IDLE_EDGE. Can be configured in CONF state.
func (r *RegisterMiscType) GetCddataset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMiscFieldCddatasetMask) != 0
}

// SetCddataset 1: spi_cd = !SPI_CD_IDLE_EDGE when SPI_ST[3:0] is in SPI_DOUT or SPI_DIN state. 0: spi_cd = SPI_CD_IDLE_EDGE. Can be configured in CONF state.
func (r *RegisterMiscType) SetCddataset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMiscFieldCddatasetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMiscFieldCddatasetMask)
	}
}

const (
	RegisterMiscFieldCddummysetShift = 21
	RegisterMiscFieldCddummysetMask  = 0x200000
)

// GetCddummyset 1: spi_cd = !SPI_CD_IDLE_EDGE when SPI_ST[3:0] is in SPI_DUMMY state. 0: spi_cd = SPI_CD_IDLE_EDGE. Can be configured in CONF state.
func (r *RegisterMiscType) GetCddummyset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMiscFieldCddummysetMask) != 0
}

// SetCddummyset 1: spi_cd = !SPI_CD_IDLE_EDGE when SPI_ST[3:0] is in SPI_DUMMY state. 0: spi_cd = SPI_CD_IDLE_EDGE. Can be configured in CONF state.
func (r *RegisterMiscType) SetCddummyset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMiscFieldCddummysetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMiscFieldCddummysetMask)
	}
}

const (
	RegisterMiscFieldCdaddrsetShift = 22
	RegisterMiscFieldCdaddrsetMask  = 0x400000
)

// GetCdaddrset 1: spi_cd = !SPI_CD_IDLE_EDGE when SPI_ST[3:0] is in SPI_SEND_ADDR state. 0: spi_cd = SPI_CD_IDLE_EDGE. Can be configured in CONF state.
func (r *RegisterMiscType) GetCdaddrset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMiscFieldCdaddrsetMask) != 0
}

// SetCdaddrset 1: spi_cd = !SPI_CD_IDLE_EDGE when SPI_ST[3:0] is in SPI_SEND_ADDR state. 0: spi_cd = SPI_CD_IDLE_EDGE. Can be configured in CONF state.
func (r *RegisterMiscType) SetCdaddrset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMiscFieldCdaddrsetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMiscFieldCdaddrsetMask)
	}
}

const (
	RegisterMiscFieldSlavecspolShift = 23
	RegisterMiscFieldSlavecspolMask  = 0x800000
)

// GetSlavecspol spi slave input cs polarity select. 1: inv 0: not change. Can be configured in CONF state.
func (r *RegisterMiscType) GetSlavecspol() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMiscFieldSlavecspolMask) != 0
}

// SetSlavecspol spi slave input cs polarity select. 1: inv 0: not change. Can be configured in CONF state.
func (r *RegisterMiscType) SetSlavecspol(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMiscFieldSlavecspolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMiscFieldSlavecspolMask)
	}
}

const (
	RegisterMiscFieldDqsidleedgeShift = 24
	RegisterMiscFieldDqsidleedgeMask  = 0x1000000
)

// GetDqsidleedge The default value of spi_dqs. Can be configured in CONF state.
func (r *RegisterMiscType) GetDqsidleedge() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMiscFieldDqsidleedgeMask) != 0
}

// SetDqsidleedge The default value of spi_dqs. Can be configured in CONF state.
func (r *RegisterMiscType) SetDqsidleedge(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMiscFieldDqsidleedgeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMiscFieldDqsidleedgeMask)
	}
}

const (
	RegisterMiscFieldCdcmdsetShift = 25
	RegisterMiscFieldCdcmdsetMask  = 0x2000000
)

// GetCdcmdset 1: spi_cd = !SPI_CD_IDLE_EDGE when SPI_ST[3:0] is in SPI_SEND_CMD state. 0: spi_cd = SPI_CD_IDLE_EDGE. Can be configured in CONF state.
func (r *RegisterMiscType) GetCdcmdset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMiscFieldCdcmdsetMask) != 0
}

// SetCdcmdset 1: spi_cd = !SPI_CD_IDLE_EDGE when SPI_ST[3:0] is in SPI_SEND_CMD state. 0: spi_cd = SPI_CD_IDLE_EDGE. Can be configured in CONF state.
func (r *RegisterMiscType) SetCdcmdset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMiscFieldCdcmdsetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMiscFieldCdcmdsetMask)
	}
}

const (
	RegisterMiscFieldCdidleedgeShift = 26
	RegisterMiscFieldCdidleedgeMask  = 0x4000000
)

// GetCdidleedge The default value of spi_cd. Can be configured in CONF state.
func (r *RegisterMiscType) GetCdidleedge() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMiscFieldCdidleedgeMask) != 0
}

// SetCdidleedge The default value of spi_cd. Can be configured in CONF state.
func (r *RegisterMiscType) SetCdidleedge(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMiscFieldCdidleedgeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMiscFieldCdidleedgeMask)
	}
}

const (
	RegisterMiscFieldCkidleedgeShift = 29
	RegisterMiscFieldCkidleedgeMask  = 0x20000000
)

// GetCkidleedge 1: spi clk line is high when idle 0: spi clk line is low when idle. Can be configured in CONF state.
func (r *RegisterMiscType) GetCkidleedge() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMiscFieldCkidleedgeMask) != 0
}

// SetCkidleedge 1: spi clk line is high when idle 0: spi clk line is low when idle. Can be configured in CONF state.
func (r *RegisterMiscType) SetCkidleedge(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMiscFieldCkidleedgeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMiscFieldCkidleedgeMask)
	}
}

const (
	RegisterMiscFieldCskeepactiveShift = 30
	RegisterMiscFieldCskeepactiveMask  = 0x40000000
)

// GetCskeepactive spi cs line keep low when the bit is set. Can be configured in CONF state.
func (r *RegisterMiscType) GetCskeepactive() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMiscFieldCskeepactiveMask) != 0
}

// SetCskeepactive spi cs line keep low when the bit is set. Can be configured in CONF state.
func (r *RegisterMiscType) SetCskeepactive(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMiscFieldCskeepactiveMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMiscFieldCskeepactiveMask)
	}
}

const (
	RegisterMiscFieldQuaddinpinswapShift = 31
	RegisterMiscFieldQuaddinpinswapMask  = 0x80000000
)

// GetQuaddinpinswap 1: spi quad input swap enable 0: spi quad input swap disable. Can be configured in CONF state.
func (r *RegisterMiscType) GetQuaddinpinswap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMiscFieldQuaddinpinswapMask) != 0
}

// SetQuaddinpinswap 1: spi quad input swap enable 0: spi quad input swap disable. Can be configured in CONF state.
func (r *RegisterMiscType) SetQuaddinpinswap(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMiscFieldQuaddinpinswapMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMiscFieldQuaddinpinswapMask)
	}
}

// RegisterSlaveType SPI slave control register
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
	RegisterSlaveFieldTransdoneShift = 4
	RegisterSlaveFieldTransdoneMask  = 0x10
)

// GetTransdone The interrupt raw bit for the completion of any operation in both the master mode and the slave mode. Can not be changed by CONF_buf.
func (r *RegisterSlaveType) GetTransdone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlaveFieldTransdoneMask) != 0
}

// SetTransdone The interrupt raw bit for the completion of any operation in both the master mode and the slave mode. Can not be changed by CONF_buf.
func (r *RegisterSlaveType) SetTransdone(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlaveFieldTransdoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlaveFieldTransdoneMask)
	}
}

const (
	RegisterSlaveFieldIntrdbufdoneenShift = 5
	RegisterSlaveFieldIntrdbufdoneenMask  = 0x20
)

// GetIntrdbufdoneen SPI_SLV_RD_BUF_DONE Interrupt enable. 1: enable 0: disable. Can be configured in CONF state.
func (r *RegisterSlaveType) GetIntrdbufdoneen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlaveFieldIntrdbufdoneenMask) != 0
}

// SetIntrdbufdoneen SPI_SLV_RD_BUF_DONE Interrupt enable. 1: enable 0: disable. Can be configured in CONF state.
func (r *RegisterSlaveType) SetIntrdbufdoneen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlaveFieldIntrdbufdoneenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlaveFieldIntrdbufdoneenMask)
	}
}

const (
	RegisterSlaveFieldIntwrbufdoneenShift = 6
	RegisterSlaveFieldIntwrbufdoneenMask  = 0x40
)

// GetIntwrbufdoneen SPI_SLV_WR_BUF_DONE Interrupt enable. 1: enable 0: disable. Can be configured in CONF state.
func (r *RegisterSlaveType) GetIntwrbufdoneen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlaveFieldIntwrbufdoneenMask) != 0
}

// SetIntwrbufdoneen SPI_SLV_WR_BUF_DONE Interrupt enable. 1: enable 0: disable. Can be configured in CONF state.
func (r *RegisterSlaveType) SetIntwrbufdoneen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlaveFieldIntwrbufdoneenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlaveFieldIntwrbufdoneenMask)
	}
}

const (
	RegisterSlaveFieldIntrddmadoneenShift = 7
	RegisterSlaveFieldIntrddmadoneenMask  = 0x80
)

// GetIntrddmadoneen SPI_SLV_RD_DMA_DONE Interrupt enable. 1: enable 0: disable. Can be configured in CONF state.
func (r *RegisterSlaveType) GetIntrddmadoneen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlaveFieldIntrddmadoneenMask) != 0
}

// SetIntrddmadoneen SPI_SLV_RD_DMA_DONE Interrupt enable. 1: enable 0: disable. Can be configured in CONF state.
func (r *RegisterSlaveType) SetIntrddmadoneen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlaveFieldIntrddmadoneenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlaveFieldIntrddmadoneenMask)
	}
}

const (
	RegisterSlaveFieldIntwrdmadoneenShift = 8
	RegisterSlaveFieldIntwrdmadoneenMask  = 0x100
)

// GetIntwrdmadoneen SPI_SLV_WR_DMA_DONE Interrupt enable. 1: enable 0: disable. Can be configured in CONF state.
func (r *RegisterSlaveType) GetIntwrdmadoneen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlaveFieldIntwrdmadoneenMask) != 0
}

// SetIntwrdmadoneen SPI_SLV_WR_DMA_DONE Interrupt enable. 1: enable 0: disable. Can be configured in CONF state.
func (r *RegisterSlaveType) SetIntwrdmadoneen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlaveFieldIntwrdmadoneenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlaveFieldIntwrdmadoneenMask)
	}
}

const (
	RegisterSlaveFieldInttransdoneenShift = 9
	RegisterSlaveFieldInttransdoneenMask  = 0x200
)

// GetInttransdoneen SPI_TRANS_DONE Interrupt enable. 1: enable 0: disable. Can be configured in CONF state.
func (r *RegisterSlaveType) GetInttransdoneen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlaveFieldInttransdoneenMask) != 0
}

// SetInttransdoneen SPI_TRANS_DONE Interrupt enable. 1: enable 0: disable. Can be configured in CONF state.
func (r *RegisterSlaveType) SetInttransdoneen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlaveFieldInttransdoneenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlaveFieldInttransdoneenMask)
	}
}

const (
	RegisterSlaveFieldIntdmasegtransenShift = 10
	RegisterSlaveFieldIntdmasegtransenMask  = 0x400
)

// GetIntdmasegtransen SPI_DMA_SEG_TRANS_DONE Interrupt enable. 1: enable 0: disable. Can be configured in CONF state.
func (r *RegisterSlaveType) GetIntdmasegtransen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlaveFieldIntdmasegtransenMask) != 0
}

// SetIntdmasegtransen SPI_DMA_SEG_TRANS_DONE Interrupt enable. 1: enable 0: disable. Can be configured in CONF state.
func (r *RegisterSlaveType) SetIntdmasegtransen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlaveFieldIntdmasegtransenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlaveFieldIntdmasegtransenMask)
	}
}

const (
	RegisterSlaveFieldSegmagicerrintenShift = 11
	RegisterSlaveFieldSegmagicerrintenMask  = 0x800
)

// GetSegmagicerrinten 1: Enable seg magic value error interrupt. 0: Others. Can be configured in CONF state.
func (r *RegisterSlaveType) GetSegmagicerrinten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlaveFieldSegmagicerrintenMask) != 0
}

// SetSegmagicerrinten 1: Enable seg magic value error interrupt. 0: Others. Can be configured in CONF state.
func (r *RegisterSlaveType) SetSegmagicerrinten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlaveFieldSegmagicerrintenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlaveFieldSegmagicerrintenMask)
	}
}

const (
	RegisterSlaveFieldTranscntShift = 23
	RegisterSlaveFieldTranscntMask  = 0x7800000
)

// GetTranscnt The operations counter in both the master mode and the slave mode.
func (r *RegisterSlaveType) GetTranscnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSlaveFieldTranscntMask) >> RegisterSlaveFieldTranscntShift)
}

const (
	RegisterSlaveFieldTransdoneautoclrenShift = 29
	RegisterSlaveFieldTransdoneautoclrenMask  = 0x20000000
)

// GetTransdoneautoclren SPI_TRANS_DONE auto clear enable, clear it 3 apb cycles after the pos edge of SPI_TRANS_DONE. 0:disable. 1: enable. Can be configured in CONF state.
func (r *RegisterSlaveType) GetTransdoneautoclren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlaveFieldTransdoneautoclrenMask) != 0
}

// SetTransdoneautoclren SPI_TRANS_DONE auto clear enable, clear it 3 apb cycles after the pos edge of SPI_TRANS_DONE. 0:disable. 1: enable. Can be configured in CONF state.
func (r *RegisterSlaveType) SetTransdoneautoclren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlaveFieldTransdoneautoclrenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlaveFieldTransdoneautoclrenMask)
	}
}

const (
	RegisterSlaveFieldModeShift = 30
	RegisterSlaveFieldModeMask  = 0x40000000
)

// GetMode Set SPI work mode. 1: slave mode 0: master mode.
func (r *RegisterSlaveType) GetMode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlaveFieldModeMask) != 0
}

// SetMode Set SPI work mode. 1: slave mode 0: master mode.
func (r *RegisterSlaveType) SetMode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlaveFieldModeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlaveFieldModeMask)
	}
}

const (
	RegisterSlaveFieldSoftresetShift = 31
	RegisterSlaveFieldSoftresetMask  = 0x80000000
)

// GetSoftreset Software reset enable, reset the spi clock line cs line and data lines. Can be configured in CONF state.
func (r *RegisterSlaveType) GetSoftreset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlaveFieldSoftresetMask) != 0
}

// SetSoftreset Software reset enable, reset the spi clock line cs line and data lines. Can be configured in CONF state.
func (r *RegisterSlaveType) SetSoftreset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlaveFieldSoftresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlaveFieldSoftresetMask)
	}
}

// RegisterSlave1Type SPI slave control register 1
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
	RegisterSlave1FieldSlvaddrerrclrShift = 10
	RegisterSlave1FieldSlvaddrerrclrMask  = 0x400
)

// GetSlvaddrerrclr 1: Clear SPI_SLV_ADDR_ERR. 0: not valid. Can be changed by CONF_buf.
func (r *RegisterSlave1Type) GetSlvaddrerrclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlave1FieldSlvaddrerrclrMask) != 0
}

// SetSlvaddrerrclr 1: Clear SPI_SLV_ADDR_ERR. 0: not valid. Can be changed by CONF_buf.
func (r *RegisterSlave1Type) SetSlvaddrerrclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlave1FieldSlvaddrerrclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlave1FieldSlvaddrerrclrMask)
	}
}

const (
	RegisterSlave1FieldSlvcmderrclrShift = 11
	RegisterSlave1FieldSlvcmderrclrMask  = 0x800
)

// GetSlvcmderrclr 1: Clear SPI_SLV_CMD_ERR. 0: not valid. Can be changed by CONF_buf.
func (r *RegisterSlave1Type) GetSlvcmderrclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlave1FieldSlvcmderrclrMask) != 0
}

// SetSlvcmderrclr 1: Clear SPI_SLV_CMD_ERR. 0: not valid. Can be changed by CONF_buf.
func (r *RegisterSlave1Type) SetSlvcmderrclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlave1FieldSlvcmderrclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlave1FieldSlvcmderrclrMask)
	}
}

const (
	RegisterSlave1FieldSlvnoqpienShift = 12
	RegisterSlave1FieldSlvnoqpienMask  = 0x1000
)

// GetSlvnoqpien 1: spi slave QPI mode is not supported. 0: spi slave QPI mode is supported.
func (r *RegisterSlave1Type) GetSlvnoqpien() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlave1FieldSlvnoqpienMask) != 0
}

// SetSlvnoqpien 1: spi slave QPI mode is not supported. 0: spi slave QPI mode is supported.
func (r *RegisterSlave1Type) SetSlvnoqpien(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlave1FieldSlvnoqpienMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlave1FieldSlvnoqpienMask)
	}
}

const (
	RegisterSlave1FieldSlvaddrerrShift = 13
	RegisterSlave1FieldSlvaddrerrMask  = 0x2000
)

// GetSlvaddrerr 1: The address value of the last SPI transfer is not supported by SPI slave. 0: The address value is supported or no address value is received.
func (r *RegisterSlave1Type) GetSlvaddrerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlave1FieldSlvaddrerrMask) != 0
}

const (
	RegisterSlave1FieldSlvcmderrShift = 14
	RegisterSlave1FieldSlvcmderrMask  = 0x4000
)

// GetSlvcmderr 1: The command value of the last SPI transfer is not supported by SPI slave. 0: The command value is supported or no command value is received.
func (r *RegisterSlave1Type) GetSlvcmderr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlave1FieldSlvcmderrMask) != 0
}

const (
	RegisterSlave1FieldSlvwrdmadoneShift = 15
	RegisterSlave1FieldSlvwrdmadoneMask  = 0x8000
)

// GetSlvwrdmadone The interrupt raw bit for the completion of dma write operation in the slave mode. Can not be changed by CONF_buf.
func (r *RegisterSlave1Type) GetSlvwrdmadone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlave1FieldSlvwrdmadoneMask) != 0
}

// SetSlvwrdmadone The interrupt raw bit for the completion of dma write operation in the slave mode. Can not be changed by CONF_buf.
func (r *RegisterSlave1Type) SetSlvwrdmadone(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlave1FieldSlvwrdmadoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlave1FieldSlvwrdmadoneMask)
	}
}

const (
	RegisterSlave1FieldSlvlastcommandShift = 16
	RegisterSlave1FieldSlvlastcommandMask  = 0xff0000
)

// GetSlvlastcommand In the slave mode it is the value of command.
func (r *RegisterSlave1Type) GetSlvlastcommand() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSlave1FieldSlvlastcommandMask) >> RegisterSlave1FieldSlvlastcommandShift)
}

// SetSlvlastcommand In the slave mode it is the value of command.
func (r *RegisterSlave1Type) SetSlvlastcommand(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSlave1FieldSlvlastcommandMask)|(uint32(value)<<RegisterSlave1FieldSlvlastcommandShift))
}

const (
	RegisterSlave1FieldSlvlastaddrShift = 24
	RegisterSlave1FieldSlvlastaddrMask  = 0xff000000
)

// GetSlvlastaddr In the slave mode it is the value of address.
func (r *RegisterSlave1Type) GetSlvlastaddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSlave1FieldSlvlastaddrMask) >> RegisterSlave1FieldSlvlastaddrShift)
}

// SetSlvlastaddr In the slave mode it is the value of address.
func (r *RegisterSlave1Type) SetSlvlastaddr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSlave1FieldSlvlastaddrMask)|(uint32(value)<<RegisterSlave1FieldSlvlastaddrShift))
}

// RegisterSlvwrbufdlenType SPI slave Wr_BUF interrupt and CONF control register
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
	RegisterSlvwrbufdlenFieldSlvwrbufdoneShift = 24
	RegisterSlvwrbufdlenFieldSlvwrbufdoneMask  = 0x1000000
)

// GetSlvwrbufdone The interrupt raw bit for the completion of write-buffer operation in the slave mode. Can not be changed by CONF_buf.
func (r *RegisterSlvwrbufdlenType) GetSlvwrbufdone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlvwrbufdlenFieldSlvwrbufdoneMask) != 0
}

// SetSlvwrbufdone The interrupt raw bit for the completion of write-buffer operation in the slave mode. Can not be changed by CONF_buf.
func (r *RegisterSlvwrbufdlenType) SetSlvwrbufdone(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlvwrbufdlenFieldSlvwrbufdoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlvwrbufdlenFieldSlvwrbufdoneMask)
	}
}

const (
	RegisterSlvwrbufdlenFieldConfbasebitlenShift = 25
	RegisterSlvwrbufdlenFieldConfbasebitlenMask  = 0xfe000000
)

// GetConfbasebitlen The basic spi_clk cycles of CONF state. The real cycle length of CONF state, if SPI_USR_CONF is enabled, is SPI_CONF_BASE_BITLEN[6:0] + SPI_CONF_BITLEN[23:0].
func (r *RegisterSlvwrbufdlenType) GetConfbasebitlen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSlvwrbufdlenFieldConfbasebitlenMask) >> RegisterSlvwrbufdlenFieldConfbasebitlenShift)
}

// SetConfbasebitlen The basic spi_clk cycles of CONF state. The real cycle length of CONF state, if SPI_USR_CONF is enabled, is SPI_CONF_BASE_BITLEN[6:0] + SPI_CONF_BITLEN[23:0].
func (r *RegisterSlvwrbufdlenType) SetConfbasebitlen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSlvwrbufdlenFieldConfbasebitlenMask)|(uint32(value)<<RegisterSlvwrbufdlenFieldConfbasebitlenShift))
}

// RegisterSlvrdbufdlenType SPI magic error and slave control register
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
	RegisterSlvrdbufdlenFieldSlvdmardbytelenShift = 0
	RegisterSlvrdbufdlenFieldSlvdmardbytelenMask  = 0xfffff
)

// GetSlvdmardbytelen In the slave mode it is the length in bytes for read operations. The register value shall be byte_num.
func (r *RegisterSlvrdbufdlenType) GetSlvdmardbytelen() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSlvrdbufdlenFieldSlvdmardbytelenMask) >> RegisterSlvrdbufdlenFieldSlvdmardbytelenShift)
}

// SetSlvdmardbytelen In the slave mode it is the length in bytes for read operations. The register value shall be byte_num.
func (r *RegisterSlvrdbufdlenType) SetSlvdmardbytelen(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSlvrdbufdlenFieldSlvdmardbytelenMask)|(uint32(value)<<RegisterSlvrdbufdlenFieldSlvdmardbytelenShift))
}

const (
	RegisterSlvrdbufdlenFieldSlvrdbufdoneShift = 24
	RegisterSlvrdbufdlenFieldSlvrdbufdoneMask  = 0x1000000
)

// GetSlvrdbufdone The interrupt raw bit for the completion of read-buffer operation in the slave mode. Can not be changed by CONF_buf.
func (r *RegisterSlvrdbufdlenType) GetSlvrdbufdone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlvrdbufdlenFieldSlvrdbufdoneMask) != 0
}

// SetSlvrdbufdone The interrupt raw bit for the completion of read-buffer operation in the slave mode. Can not be changed by CONF_buf.
func (r *RegisterSlvrdbufdlenType) SetSlvrdbufdone(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlvrdbufdlenFieldSlvrdbufdoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlvrdbufdlenFieldSlvrdbufdoneMask)
	}
}

const (
	RegisterSlvrdbufdlenFieldSegmagicerrShift = 25
	RegisterSlvrdbufdlenFieldSegmagicerrMask  = 0x2000000
)

// GetSegmagicerr 1: The recent magic value in CONF buffer is not right in master DMA seg-trans mode. 0: others.
func (r *RegisterSlvrdbufdlenType) GetSegmagicerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlvrdbufdlenFieldSegmagicerrMask) != 0
}

// SetSegmagicerr 1: The recent magic value in CONF buffer is not right in master DMA seg-trans mode. 0: others.
func (r *RegisterSlvrdbufdlenType) SetSegmagicerr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlvrdbufdlenFieldSegmagicerrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlvrdbufdlenFieldSegmagicerrMask)
	}
}

// RegisterSlvrdbyteType SPI interrupt control register
type RegisterSlvrdbyteType uint32

func (r *RegisterSlvrdbyteType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSlvrdbyteType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSlvrdbyteType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSlvrdbyteType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSlvrdbyteType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSlvrdbyteFieldSlvdatabytelenShift = 0
	RegisterSlvrdbyteFieldSlvdatabytelenMask  = 0xfffff
)

// GetSlvdatabytelen The full-duplex or half-duplex data byte length of the last SPI transfer in slave mode. In half-duplex mode, this value is controlled by bits [23:20].
func (r *RegisterSlvrdbyteType) GetSlvdatabytelen() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSlvrdbyteFieldSlvdatabytelenMask) >> RegisterSlvrdbyteFieldSlvdatabytelenShift)
}

// SetSlvdatabytelen The full-duplex or half-duplex data byte length of the last SPI transfer in slave mode. In half-duplex mode, this value is controlled by bits [23:20].
func (r *RegisterSlvrdbyteType) SetSlvdatabytelen(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSlvrdbyteFieldSlvdatabytelenMask)|(uint32(value)<<RegisterSlvrdbyteFieldSlvdatabytelenShift))
}

const (
	RegisterSlvrdbyteFieldSlvrddmabytelenenShift = 20
	RegisterSlvrdbyteFieldSlvrddmabytelenenMask  = 0x100000
)

// GetSlvrddmabytelenen 1: SPI_SLV_DATA_BYTELEN stores data byte length of master-read-slave data length in DMA controlled mode(Rd_DMA). 0: others
func (r *RegisterSlvrdbyteType) GetSlvrddmabytelenen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlvrdbyteFieldSlvrddmabytelenenMask) != 0
}

// SetSlvrddmabytelenen 1: SPI_SLV_DATA_BYTELEN stores data byte length of master-read-slave data length in DMA controlled mode(Rd_DMA). 0: others
func (r *RegisterSlvrdbyteType) SetSlvrddmabytelenen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlvrdbyteFieldSlvrddmabytelenenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlvrdbyteFieldSlvrddmabytelenenMask)
	}
}

const (
	RegisterSlvrdbyteFieldSlvwrdmabytelenenShift = 21
	RegisterSlvrdbyteFieldSlvwrdmabytelenenMask  = 0x200000
)

// GetSlvwrdmabytelenen 1: SPI_SLV_DATA_BYTELEN stores data byte length of master-write-to-slave data length in DMA controlled mode(Wr_DMA). 0: others
func (r *RegisterSlvrdbyteType) GetSlvwrdmabytelenen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlvrdbyteFieldSlvwrdmabytelenenMask) != 0
}

// SetSlvwrdmabytelenen 1: SPI_SLV_DATA_BYTELEN stores data byte length of master-write-to-slave data length in DMA controlled mode(Wr_DMA). 0: others
func (r *RegisterSlvrdbyteType) SetSlvwrdmabytelenen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlvrdbyteFieldSlvwrdmabytelenenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlvrdbyteFieldSlvwrdmabytelenenMask)
	}
}

const (
	RegisterSlvrdbyteFieldSlvrdbufbytelenenShift = 22
	RegisterSlvrdbyteFieldSlvrdbufbytelenenMask  = 0x400000
)

// GetSlvrdbufbytelenen 1: SPI_SLV_DATA_BYTELEN stores data byte length of master-read-slave data length in CPU controlled mode(Rd_BUF). 0: others
func (r *RegisterSlvrdbyteType) GetSlvrdbufbytelenen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlvrdbyteFieldSlvrdbufbytelenenMask) != 0
}

// SetSlvrdbufbytelenen 1: SPI_SLV_DATA_BYTELEN stores data byte length of master-read-slave data length in CPU controlled mode(Rd_BUF). 0: others
func (r *RegisterSlvrdbyteType) SetSlvrdbufbytelenen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlvrdbyteFieldSlvrdbufbytelenenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlvrdbyteFieldSlvrdbufbytelenenMask)
	}
}

const (
	RegisterSlvrdbyteFieldSlvwrbufbytelenenShift = 23
	RegisterSlvrdbyteFieldSlvwrbufbytelenenMask  = 0x800000
)

// GetSlvwrbufbytelenen 1: SPI_SLV_DATA_BYTELEN stores data byte length of master-write-to-slave data length in CPU controlled mode(Wr_BUF). 0: others
func (r *RegisterSlvrdbyteType) GetSlvwrbufbytelenen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlvrdbyteFieldSlvwrbufbytelenenMask) != 0
}

// SetSlvwrbufbytelenen 1: SPI_SLV_DATA_BYTELEN stores data byte length of master-write-to-slave data length in CPU controlled mode(Wr_BUF). 0: others
func (r *RegisterSlvrdbyteType) SetSlvwrbufbytelenen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlvrdbyteFieldSlvwrbufbytelenenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlvrdbyteFieldSlvwrbufbytelenenMask)
	}
}

const (
	RegisterSlvrdbyteFieldDmasegmagicvalueShift = 24
	RegisterSlvrdbyteFieldDmasegmagicvalueMask  = 0xf000000
)

// GetDmasegmagicvalue The magic value of BM table in master DMA seg-trans.
func (r *RegisterSlvrdbyteType) GetDmasegmagicvalue() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSlvrdbyteFieldDmasegmagicvalueMask) >> RegisterSlvrdbyteFieldDmasegmagicvalueShift)
}

// SetDmasegmagicvalue The magic value of BM table in master DMA seg-trans.
func (r *RegisterSlvrdbyteType) SetDmasegmagicvalue(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSlvrdbyteFieldDmasegmagicvalueMask)|(uint32(value)<<RegisterSlvrdbyteFieldDmasegmagicvalueShift))
}

const (
	RegisterSlvrdbyteFieldSlvrddmadoneShift = 30
	RegisterSlvrdbyteFieldSlvrddmadoneMask  = 0x40000000
)

// GetSlvrddmadone The interrupt raw bit for the completion of Rd-DMA operation in the slave mode. Can not be changed by CONF_buf.
func (r *RegisterSlvrdbyteType) GetSlvrddmadone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlvrdbyteFieldSlvrddmadoneMask) != 0
}

// SetSlvrddmadone The interrupt raw bit for the completion of Rd-DMA operation in the slave mode. Can not be changed by CONF_buf.
func (r *RegisterSlvrdbyteType) SetSlvrddmadone(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlvrdbyteFieldSlvrddmadoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlvrdbyteFieldSlvrddmadoneMask)
	}
}

const (
	RegisterSlvrdbyteFieldUsrconfShift = 31
	RegisterSlvrdbyteFieldUsrconfMask  = 0x80000000
)

// GetUsrconf 1: Enable the DMA CONF phase of current seg-trans operation, which means seg-trans will start. 0: This is not seg-trans mode.
func (r *RegisterSlvrdbyteType) GetUsrconf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlvrdbyteFieldUsrconfMask) != 0
}

// SetUsrconf 1: Enable the DMA CONF phase of current seg-trans operation, which means seg-trans will start. 0: This is not seg-trans mode.
func (r *RegisterSlvrdbyteType) SetUsrconf(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlvrdbyteFieldUsrconfMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlvrdbyteFieldUsrconfMask)
	}
}

// RegisterFsmType SPI master status and DMA read byte control register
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
	RegisterFsmFieldStMask  = 0xf
)

// GetSt The status of spi state machine. 0: idle state, 1: preparation state, 2: send command state, 3: send data state, 4: red data state, 5:write data state, 6: wait state, 7: done state.
func (r *RegisterFsmType) GetSt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFsmFieldStMask) >> RegisterFsmFieldStShift)
}

const (
	RegisterFsmFieldMstdmardbytelenShift = 12
	RegisterFsmFieldMstdmardbytelenMask  = 0xfffff000
)

// GetMstdmardbytelen Define the master DMA read byte length in non seg-conf-trans or seg-conf-trans mode. Invalid when SPI_RX_EOF_EN is 0. Can be configured in CONF state..
func (r *RegisterFsmType) GetMstdmardbytelen() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterFsmFieldMstdmardbytelenMask) >> RegisterFsmFieldMstdmardbytelenShift)
}

// SetMstdmardbytelen Define the master DMA read byte length in non seg-conf-trans or seg-conf-trans mode. Invalid when SPI_RX_EOF_EN is 0. Can be configured in CONF state..
func (r *RegisterFsmType) SetMstdmardbytelen(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFsmFieldMstdmardbytelenMask)|(uint32(value)<<RegisterFsmFieldMstdmardbytelenShift))
}

// RegisterHoldType SPI hold register
type RegisterHoldType uint32

func (r *RegisterHoldType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHoldType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHoldType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHoldType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHoldType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHoldFieldIntholdenaShift = 0
	RegisterHoldFieldIntholdenaMask  = 0x3
)

// GetIntholdena This register is for two SPI masters to share the same cs clock and data signals. The bits of one SPI are set, if the other SPI is busy, the SPI will be hold. 1(3): hold at idle phase 2: hold at prepare phase. Can be configured in CONF state.
func (r *RegisterHoldType) GetIntholdena() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHoldFieldIntholdenaMask) >> RegisterHoldFieldIntholdenaShift)
}

// SetIntholdena This register is for two SPI masters to share the same cs clock and data signals. The bits of one SPI are set, if the other SPI is busy, the SPI will be hold. 1(3): hold at idle phase 2: hold at prepare phase. Can be configured in CONF state.
func (r *RegisterHoldType) SetIntholdena(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHoldFieldIntholdenaMask)|(uint32(value)<<RegisterHoldFieldIntholdenaShift))
}

const (
	RegisterHoldFieldValShift = 2
	RegisterHoldFieldValMask  = 0x4
)

// GetVal spi hold output value, which should be used with SPI_HOLD_OUT_EN. Can be configured in CONF state.
func (r *RegisterHoldType) GetVal() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHoldFieldValMask) != 0
}

// SetVal spi hold output value, which should be used with SPI_HOLD_OUT_EN. Can be configured in CONF state.
func (r *RegisterHoldType) SetVal(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHoldFieldValMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHoldFieldValMask)
	}
}

const (
	RegisterHoldFieldOutenShift = 3
	RegisterHoldFieldOutenMask  = 0x8
)

// GetOuten Enable set spi output hold value to spi_hold_reg. It can be used to hold spi state machine with SPI_EXT_HOLD_EN and other usr hold signals. Can be configured in CONF state.
func (r *RegisterHoldType) GetOuten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHoldFieldOutenMask) != 0
}

// SetOuten Enable set spi output hold value to spi_hold_reg. It can be used to hold spi state machine with SPI_EXT_HOLD_EN and other usr hold signals. Can be configured in CONF state.
func (r *RegisterHoldType) SetOuten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHoldFieldOutenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHoldFieldOutenMask)
	}
}

const (
	RegisterHoldFieldOuttimeShift = 4
	RegisterHoldFieldOuttimeMask  = 0x70
)

// GetOuttime set the hold cycles of output spi_hold signal when SPI_HOLD_OUT_EN is enable. Can be configured in CONF state.
func (r *RegisterHoldType) GetOuttime() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHoldFieldOuttimeMask) >> RegisterHoldFieldOuttimeShift)
}

// SetOuttime set the hold cycles of output spi_hold signal when SPI_HOLD_OUT_EN is enable. Can be configured in CONF state.
func (r *RegisterHoldType) SetOuttime(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHoldFieldOuttimeMask)|(uint32(value)<<RegisterHoldFieldOuttimeShift))
}

const (
	RegisterHoldFieldDmasegtransdoneShift = 7
	RegisterHoldFieldDmasegtransdoneMask  = 0x80
)

// GetDmasegtransdone 1: spi master DMA full-duplex/half-duplex seg-trans ends or slave half-duplex seg-trans ends. And data has been pushed to corresponding memory. 0: seg-trans is not ended or not occurred. Can not be changed by CONF_buf.
func (r *RegisterHoldType) GetDmasegtransdone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHoldFieldDmasegtransdoneMask) != 0
}

// SetDmasegtransdone 1: spi master DMA full-duplex/half-duplex seg-trans ends or slave half-duplex seg-trans ends. And data has been pushed to corresponding memory. 0: seg-trans is not ended or not occurred. Can not be changed by CONF_buf.
func (r *RegisterHoldType) SetDmasegtransdone(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHoldFieldDmasegtransdoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHoldFieldDmasegtransdoneMask)
	}
}

// RegisterDmaconfType SPI DMA control register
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

// GetAhbmfiforst Reset spi dma ahb master fifo pointer.
func (r *RegisterDmaconfType) GetAhbmfiforst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaconfFieldAhbmfiforstMask) != 0
}

// SetAhbmfiforst Reset spi dma ahb master fifo pointer.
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

// GetAhbmrst Reset spi dma ahb master.
func (r *RegisterDmaconfType) GetAhbmrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaconfFieldAhbmrstMask) != 0
}

// SetAhbmrst Reset spi dma ahb master.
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

// GetOutautowrback when the bit is set, DMA continue to use the next inlink node when the length of inlink is 0.
func (r *RegisterDmaconfType) GetOutautowrback() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaconfFieldOutautowrbackMask) != 0
}

// SetOutautowrback when the bit is set, DMA continue to use the next inlink node when the length of inlink is 0.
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
	RegisterDmaconfFieldMemtransenShift = 13
	RegisterDmaconfFieldMemtransenMask  = 0x2000
)

// GetMemtransen 1: Internal memory data transfer enable bit. Send SPI DMA RX buffer data to SPI DMA TX buffer. 0: Disable this function.
func (r *RegisterDmaconfType) GetMemtransen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaconfFieldMemtransenMask) != 0
}

// SetMemtransen 1: Internal memory data transfer enable bit. Send SPI DMA RX buffer data to SPI DMA TX buffer. 0: Disable this function.
func (r *RegisterDmaconfType) SetMemtransen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaconfFieldMemtransenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaconfFieldMemtransenMask)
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

const (
	RegisterDmaconfFieldSlvlastsegpopclrShift = 17
	RegisterDmaconfFieldSlvlastsegpopclrMask  = 0x20000
)

// GetSlvlastsegpopclr 1: Clear spi_slv_seg_frt_pop_mask. 0 : others
func (r *RegisterDmaconfType) GetSlvlastsegpopclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaconfFieldSlvlastsegpopclrMask) != 0
}

// SetSlvlastsegpopclr 1: Clear spi_slv_seg_frt_pop_mask. 0 : others
func (r *RegisterDmaconfType) SetSlvlastsegpopclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaconfFieldSlvlastsegpopclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaconfFieldSlvlastsegpopclrMask)
	}
}

const (
	RegisterDmaconfFieldDmaslvsegtransenShift = 18
	RegisterDmaconfFieldDmaslvsegtransenMask  = 0x40000
)

// GetDmaslvsegtransen Enable dma segment transfer in spi dma half slave mode. 1: enable. 0: disable.
func (r *RegisterDmaconfType) GetDmaslvsegtransen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaconfFieldDmaslvsegtransenMask) != 0
}

// SetDmaslvsegtransen Enable dma segment transfer in spi dma half slave mode. 1: enable. 0: disable.
func (r *RegisterDmaconfType) SetDmaslvsegtransen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaconfFieldDmaslvsegtransenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaconfFieldDmaslvsegtransenMask)
	}
}

const (
	RegisterDmaconfFieldSlvrxsegtransclrenShift = 19
	RegisterDmaconfFieldSlvrxsegtransclrenMask  = 0x80000
)

// GetSlvrxsegtransclren 1: spi_dma_infifo_full_vld is cleared by spi slave CMD5. 0: spi_dma_infifo_full_vld is cleared by SPI_TRANS_DONE.
func (r *RegisterDmaconfType) GetSlvrxsegtransclren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaconfFieldSlvrxsegtransclrenMask) != 0
}

// SetSlvrxsegtransclren 1: spi_dma_infifo_full_vld is cleared by spi slave CMD5. 0: spi_dma_infifo_full_vld is cleared by SPI_TRANS_DONE.
func (r *RegisterDmaconfType) SetSlvrxsegtransclren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaconfFieldSlvrxsegtransclrenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaconfFieldSlvrxsegtransclrenMask)
	}
}

const (
	RegisterDmaconfFieldSlvtxsegtransclrenShift = 20
	RegisterDmaconfFieldSlvtxsegtransclrenMask  = 0x100000
)

// GetSlvtxsegtransclren 1: spi_dma_outfifo_empty_vld is cleared by spi slave CMD6. 0: spi_dma_outfifo_empty_vld is cleared by SPI_TRANS_DONE.
func (r *RegisterDmaconfType) GetSlvtxsegtransclren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaconfFieldSlvtxsegtransclrenMask) != 0
}

// SetSlvtxsegtransclren 1: spi_dma_outfifo_empty_vld is cleared by spi slave CMD6. 0: spi_dma_outfifo_empty_vld is cleared by SPI_TRANS_DONE.
func (r *RegisterDmaconfType) SetSlvtxsegtransclren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaconfFieldSlvtxsegtransclrenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaconfFieldSlvtxsegtransclrenMask)
	}
}

const (
	RegisterDmaconfFieldRxeofenShift = 21
	RegisterDmaconfFieldRxeofenMask  = 0x200000
)

// GetRxeofen 1: SPI_IN_SUC_EOF_INT_RAW is set when the number of dma pushed data bytes is equal to the value of SPI_SLV_DMA_RD_BYTELEN[19:0]/ SPI_MST_DMA_RD_BYTELEN[19:0] in spi dma transition. 0: SPI_IN_SUC_EOF_INT_RAW is set by SPI_TRANS_DONE in non-seg-trans or SPI_DMA_SEG_TRANS_DONE in seg-trans.
func (r *RegisterDmaconfType) GetRxeofen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaconfFieldRxeofenMask) != 0
}

// SetRxeofen 1: SPI_IN_SUC_EOF_INT_RAW is set when the number of dma pushed data bytes is equal to the value of SPI_SLV_DMA_RD_BYTELEN[19:0]/ SPI_MST_DMA_RD_BYTELEN[19:0] in spi dma transition. 0: SPI_IN_SUC_EOF_INT_RAW is set by SPI_TRANS_DONE in non-seg-trans or SPI_DMA_SEG_TRANS_DONE in seg-trans.
func (r *RegisterDmaconfType) SetRxeofen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaconfFieldRxeofenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaconfFieldRxeofenMask)
	}
}

const (
	RegisterDmaconfFieldDmainfifofullclrShift = 22
	RegisterDmaconfFieldDmainfifofullclrMask  = 0x400000
)

// GetDmainfifofullclr 1:Clear spi_dma_infifo_full_vld. 0: Do not control it.
func (r *RegisterDmaconfType) GetDmainfifofullclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaconfFieldDmainfifofullclrMask) != 0
}

// SetDmainfifofullclr 1:Clear spi_dma_infifo_full_vld. 0: Do not control it.
func (r *RegisterDmaconfType) SetDmainfifofullclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaconfFieldDmainfifofullclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaconfFieldDmainfifofullclrMask)
	}
}

const (
	RegisterDmaconfFieldDmaoutfifoemptyclrShift = 23
	RegisterDmaconfFieldDmaoutfifoemptyclrMask  = 0x800000
)

// GetDmaoutfifoemptyclr 1:Clear spi_dma_outfifo_empty_vld. 0: Do not control it.
func (r *RegisterDmaconfType) GetDmaoutfifoemptyclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaconfFieldDmaoutfifoemptyclrMask) != 0
}

// SetDmaoutfifoemptyclr 1:Clear spi_dma_outfifo_empty_vld. 0: Do not control it.
func (r *RegisterDmaconfType) SetDmaoutfifoemptyclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaconfFieldDmaoutfifoemptyclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaconfFieldDmaoutfifoemptyclrMask)
	}
}

const (
	RegisterDmaconfFieldExtmembksizeShift = 26
	RegisterDmaconfFieldExtmembksizeMask  = 0xc000000
)

// GetExtmembksize Select the external memory block size.
func (r *RegisterDmaconfType) GetExtmembksize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaconfFieldExtmembksizeMask) >> RegisterDmaconfFieldExtmembksizeShift)
}

// SetExtmembksize Select the external memory block size.
func (r *RegisterDmaconfType) SetExtmembksize(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaconfFieldExtmembksizeMask)|(uint32(value)<<RegisterDmaconfFieldExtmembksizeShift))
}

const (
	RegisterDmaconfFieldDmasegtransclrShift = 28
	RegisterDmaconfFieldDmasegtransclrMask  = 0x10000000
)

// GetDmasegtransclr 1: End slave seg-trans, which acts as 0x05 command. 2 or more end seg-trans signals will induce error in DMA RX. 0: others. Will be cleared in 1 APB CLK cycles by hardware..
func (r *RegisterDmaconfType) GetDmasegtransclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaconfFieldDmasegtransclrMask) != 0
}

// SetDmasegtransclr 1: End slave seg-trans, which acts as 0x05 command. 2 or more end seg-trans signals will induce error in DMA RX. 0: others. Will be cleared in 1 APB CLK cycles by hardware..
func (r *RegisterDmaconfType) SetDmasegtransclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaconfFieldDmasegtransclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaconfFieldDmasegtransclrMask)
	}
}

// RegisterDmaoutlinkType SPI DMA TX link configuration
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

const (
	RegisterDmaoutlinkFieldDmatxenaShift = 31
	RegisterDmaoutlinkFieldDmatxenaMask  = 0x80000000
)

// GetDmatxena spi dma write data status bit.
func (r *RegisterDmaoutlinkType) GetDmatxena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaoutlinkFieldDmatxenaMask) != 0
}

// SetDmatxena spi dma write data status bit.
func (r *RegisterDmaoutlinkType) SetDmatxena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaoutlinkFieldDmatxenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaoutlinkFieldDmatxenaMask)
	}
}

// RegisterDmainlinkType SPI DMA RX link configuration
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

// GetInlinkautoret when the bit is set, the inlink descriptor returns to the first link node when a packet is error.
func (r *RegisterDmainlinkType) GetInlinkautoret() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmainlinkFieldInlinkautoretMask) != 0
}

// SetInlinkautoret when the bit is set, the inlink descriptor returns to the first link node when a packet is error.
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

const (
	RegisterDmainlinkFieldDmarxenaShift = 31
	RegisterDmainlinkFieldDmarxenaMask  = 0x80000000
)

// GetDmarxena SPI DMA read data status bit.
func (r *RegisterDmainlinkType) GetDmarxena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmainlinkFieldDmarxenaMask) != 0
}

// SetDmarxena SPI DMA read data status bit.
func (r *RegisterDmainlinkType) SetDmarxena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmainlinkFieldDmarxenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmainlinkFieldDmarxenaMask)
	}
}

// RegisterDmaintenaType SPI DMA interrupt enable register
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

// GetInlinkdscremptyintena The enable bit for lack of enough inlink descriptors. Can be configured in CONF state.
func (r *RegisterDmaintenaType) GetInlinkdscremptyintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintenaFieldInlinkdscremptyintenaMask) != 0
}

// SetInlinkdscremptyintena The enable bit for lack of enough inlink descriptors. Can be configured in CONF state.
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

// GetOutlinkdscrerrorintena The enable bit for outlink descriptor error. Can be configured in CONF state.
func (r *RegisterDmaintenaType) GetOutlinkdscrerrorintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintenaFieldOutlinkdscrerrorintenaMask) != 0
}

// SetOutlinkdscrerrorintena The enable bit for outlink descriptor error. Can be configured in CONF state.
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

// GetInlinkdscrerrorintena The enable bit for inlink descriptor error. Can be configured in CONF state.
func (r *RegisterDmaintenaType) GetInlinkdscrerrorintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintenaFieldInlinkdscrerrorintenaMask) != 0
}

// SetInlinkdscrerrorintena The enable bit for inlink descriptor error. Can be configured in CONF state.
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

// GetIndoneintena The enable bit for completing usage of a inlink descriptor. Can be configured in CONF state.
func (r *RegisterDmaintenaType) GetIndoneintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintenaFieldIndoneintenaMask) != 0
}

// SetIndoneintena The enable bit for completing usage of a inlink descriptor. Can be configured in CONF state.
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

// GetInerreofintena The enable bit for receiving error. Can be configured in CONF state.
func (r *RegisterDmaintenaType) GetInerreofintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintenaFieldInerreofintenaMask) != 0
}

// SetInerreofintena The enable bit for receiving error. Can be configured in CONF state.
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

// GetInsuceofintena The enable bit for completing receiving all the packets from host. Can be configured in CONF state.
func (r *RegisterDmaintenaType) GetInsuceofintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintenaFieldInsuceofintenaMask) != 0
}

// SetInsuceofintena The enable bit for completing receiving all the packets from host. Can be configured in CONF state.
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

// GetOutdoneintena The enable bit for completing usage of a outlink descriptor . Can be configured in CONF state.
func (r *RegisterDmaintenaType) GetOutdoneintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintenaFieldOutdoneintenaMask) != 0
}

// SetOutdoneintena The enable bit for completing usage of a outlink descriptor . Can be configured in CONF state.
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

// GetOuteofintena The enable bit for sending a packet to host done. Can be configured in CONF state.
func (r *RegisterDmaintenaType) GetOuteofintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintenaFieldOuteofintenaMask) != 0
}

// SetOuteofintena The enable bit for sending a packet to host done. Can be configured in CONF state.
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

// GetOuttotaleofintena The enable bit for sending all the packets to host done. Can be configured in CONF state.
func (r *RegisterDmaintenaType) GetOuttotaleofintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintenaFieldOuttotaleofintenaMask) != 0
}

// SetOuttotaleofintena The enable bit for sending all the packets to host done. Can be configured in CONF state.
func (r *RegisterDmaintenaType) SetOuttotaleofintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintenaFieldOuttotaleofintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintenaFieldOuttotaleofintenaMask)
	}
}

const (
	RegisterDmaintenaFieldInfifofullerrintenaShift = 9
	RegisterDmaintenaFieldInfifofullerrintenaMask  = 0x200
)

// GetInfifofullerrintena The enable bit for infifo full error interrupt.
func (r *RegisterDmaintenaType) GetInfifofullerrintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintenaFieldInfifofullerrintenaMask) != 0
}

// SetInfifofullerrintena The enable bit for infifo full error interrupt.
func (r *RegisterDmaintenaType) SetInfifofullerrintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintenaFieldInfifofullerrintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintenaFieldInfifofullerrintenaMask)
	}
}

const (
	RegisterDmaintenaFieldOutfifoemptyerrintenaShift = 10
	RegisterDmaintenaFieldOutfifoemptyerrintenaMask  = 0x400
)

// GetOutfifoemptyerrintena The enable bit for outfifo empty error interrupt.
func (r *RegisterDmaintenaType) GetOutfifoemptyerrintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintenaFieldOutfifoemptyerrintenaMask) != 0
}

// SetOutfifoemptyerrintena The enable bit for outfifo empty error interrupt.
func (r *RegisterDmaintenaType) SetOutfifoemptyerrintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintenaFieldOutfifoemptyerrintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintenaFieldOutfifoemptyerrintenaMask)
	}
}

const (
	RegisterDmaintenaFieldSlvcmd6intenaShift = 11
	RegisterDmaintenaFieldSlvcmd6intenaMask  = 0x800
)

// GetSlvcmd6intena The enable bit for SPI slave CMD6 interrupt.
func (r *RegisterDmaintenaType) GetSlvcmd6intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintenaFieldSlvcmd6intenaMask) != 0
}

// SetSlvcmd6intena The enable bit for SPI slave CMD6 interrupt.
func (r *RegisterDmaintenaType) SetSlvcmd6intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintenaFieldSlvcmd6intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintenaFieldSlvcmd6intenaMask)
	}
}

const (
	RegisterDmaintenaFieldSlvcmd7intenaShift = 12
	RegisterDmaintenaFieldSlvcmd7intenaMask  = 0x1000
)

// GetSlvcmd7intena The enable bit for SPI slave CMD7 interrupt.
func (r *RegisterDmaintenaType) GetSlvcmd7intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintenaFieldSlvcmd7intenaMask) != 0
}

// SetSlvcmd7intena The enable bit for SPI slave CMD7 interrupt.
func (r *RegisterDmaintenaType) SetSlvcmd7intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintenaFieldSlvcmd7intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintenaFieldSlvcmd7intenaMask)
	}
}

const (
	RegisterDmaintenaFieldSlvcmd8intenaShift = 13
	RegisterDmaintenaFieldSlvcmd8intenaMask  = 0x2000
)

// GetSlvcmd8intena The enable bit for SPI slave CMD8 interrupt.
func (r *RegisterDmaintenaType) GetSlvcmd8intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintenaFieldSlvcmd8intenaMask) != 0
}

// SetSlvcmd8intena The enable bit for SPI slave CMD8 interrupt.
func (r *RegisterDmaintenaType) SetSlvcmd8intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintenaFieldSlvcmd8intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintenaFieldSlvcmd8intenaMask)
	}
}

const (
	RegisterDmaintenaFieldSlvcmd9intenaShift = 14
	RegisterDmaintenaFieldSlvcmd9intenaMask  = 0x4000
)

// GetSlvcmd9intena The enable bit for SPI slave CMD9 interrupt.
func (r *RegisterDmaintenaType) GetSlvcmd9intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintenaFieldSlvcmd9intenaMask) != 0
}

// SetSlvcmd9intena The enable bit for SPI slave CMD9 interrupt.
func (r *RegisterDmaintenaType) SetSlvcmd9intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintenaFieldSlvcmd9intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintenaFieldSlvcmd9intenaMask)
	}
}

const (
	RegisterDmaintenaFieldSlvcmdaintenaShift = 15
	RegisterDmaintenaFieldSlvcmdaintenaMask  = 0x8000
)

// GetSlvcmdaintena The enable bit for SPI slave CMDA interrupt.
func (r *RegisterDmaintenaType) GetSlvcmdaintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintenaFieldSlvcmdaintenaMask) != 0
}

// SetSlvcmdaintena The enable bit for SPI slave CMDA interrupt.
func (r *RegisterDmaintenaType) SetSlvcmdaintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintenaFieldSlvcmdaintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintenaFieldSlvcmdaintenaMask)
	}
}

// RegisterDmaintrawType SPI DMA interrupt raw register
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

// GetInlinkdscremptyintraw The raw bit for lack of enough inlink descriptors. Can be configured in CONF state.
func (r *RegisterDmaintrawType) GetInlinkdscremptyintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintrawFieldInlinkdscremptyintrawMask) != 0
}

const (
	RegisterDmaintrawFieldOutlinkdscrerrorintrawShift = 1
	RegisterDmaintrawFieldOutlinkdscrerrorintrawMask  = 0x2
)

// GetOutlinkdscrerrorintraw The raw bit for outlink descriptor error. Can be configured in CONF state.
func (r *RegisterDmaintrawType) GetOutlinkdscrerrorintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintrawFieldOutlinkdscrerrorintrawMask) != 0
}

const (
	RegisterDmaintrawFieldInlinkdscrerrorintrawShift = 2
	RegisterDmaintrawFieldInlinkdscrerrorintrawMask  = 0x4
)

// GetInlinkdscrerrorintraw The raw bit for inlink descriptor error. Can be configured in CONF state.
func (r *RegisterDmaintrawType) GetInlinkdscrerrorintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintrawFieldInlinkdscrerrorintrawMask) != 0
}

const (
	RegisterDmaintrawFieldIndoneintrawShift = 3
	RegisterDmaintrawFieldIndoneintrawMask  = 0x8
)

// GetIndoneintraw The raw bit for completing usage of a inlink descriptor. Can be configured in CONF state.
func (r *RegisterDmaintrawType) GetIndoneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintrawFieldIndoneintrawMask) != 0
}

const (
	RegisterDmaintrawFieldInerreofintrawShift = 4
	RegisterDmaintrawFieldInerreofintrawMask  = 0x10
)

// GetInerreofintraw The raw bit for receiving error. Can be configured in CONF state.
func (r *RegisterDmaintrawType) GetInerreofintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintrawFieldInerreofintrawMask) != 0
}

const (
	RegisterDmaintrawFieldInsuceofintrawShift = 5
	RegisterDmaintrawFieldInsuceofintrawMask  = 0x20
)

// GetInsuceofintraw The raw bit for completing receiving all the packets from host. Can be configured in CONF state.
func (r *RegisterDmaintrawType) GetInsuceofintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintrawFieldInsuceofintrawMask) != 0
}

const (
	RegisterDmaintrawFieldOutdoneintrawShift = 6
	RegisterDmaintrawFieldOutdoneintrawMask  = 0x40
)

// GetOutdoneintraw The raw bit for completing usage of a outlink descriptor. Can be configured in CONF state.
func (r *RegisterDmaintrawType) GetOutdoneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintrawFieldOutdoneintrawMask) != 0
}

const (
	RegisterDmaintrawFieldOuteofintrawShift = 7
	RegisterDmaintrawFieldOuteofintrawMask  = 0x80
)

// GetOuteofintraw The raw bit for sending a packet to host done. Can be configured in CONF state.
func (r *RegisterDmaintrawType) GetOuteofintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintrawFieldOuteofintrawMask) != 0
}

const (
	RegisterDmaintrawFieldOuttotaleofintrawShift = 8
	RegisterDmaintrawFieldOuttotaleofintrawMask  = 0x100
)

// GetOuttotaleofintraw The raw bit for sending all the packets to host done. Can be configured in CONF state.
func (r *RegisterDmaintrawType) GetOuttotaleofintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintrawFieldOuttotaleofintrawMask) != 0
}

const (
	RegisterDmaintrawFieldInfifofullerrintrawShift = 9
	RegisterDmaintrawFieldInfifofullerrintrawMask  = 0x200
)

// GetInfifofullerrintraw 1:SPI_DMA_INFIFO_FULL and spi_push_data_prep are valid, which means that DMA Rx buffer is full but push is valid. 0: Others. Can not be changed by CONF_buf.
func (r *RegisterDmaintrawType) GetInfifofullerrintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintrawFieldInfifofullerrintrawMask) != 0
}

const (
	RegisterDmaintrawFieldOutfifoemptyerrintrawShift = 10
	RegisterDmaintrawFieldOutfifoemptyerrintrawMask  = 0x400
)

// GetOutfifoemptyerrintraw 1:SPI_DMA_OUTFIFO_EMPTY and spi_pop_data_prep are valid, which means that there is no data to pop but pop is valid. 0: Others. Can not be changed by CONF_buf.
func (r *RegisterDmaintrawType) GetOutfifoemptyerrintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintrawFieldOutfifoemptyerrintrawMask) != 0
}

const (
	RegisterDmaintrawFieldSlvcmd6intrawShift = 11
	RegisterDmaintrawFieldSlvcmd6intrawMask  = 0x800
)

// GetSlvcmd6intraw The raw bit for SPI slave CMD6 interrupt.
func (r *RegisterDmaintrawType) GetSlvcmd6intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintrawFieldSlvcmd6intrawMask) != 0
}

// SetSlvcmd6intraw The raw bit for SPI slave CMD6 interrupt.
func (r *RegisterDmaintrawType) SetSlvcmd6intraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintrawFieldSlvcmd6intrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintrawFieldSlvcmd6intrawMask)
	}
}

const (
	RegisterDmaintrawFieldSlvcmd7intrawShift = 12
	RegisterDmaintrawFieldSlvcmd7intrawMask  = 0x1000
)

// GetSlvcmd7intraw The raw bit for SPI slave CMD7 interrupt.
func (r *RegisterDmaintrawType) GetSlvcmd7intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintrawFieldSlvcmd7intrawMask) != 0
}

// SetSlvcmd7intraw The raw bit for SPI slave CMD7 interrupt.
func (r *RegisterDmaintrawType) SetSlvcmd7intraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintrawFieldSlvcmd7intrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintrawFieldSlvcmd7intrawMask)
	}
}

const (
	RegisterDmaintrawFieldSlvcmd8intrawShift = 13
	RegisterDmaintrawFieldSlvcmd8intrawMask  = 0x2000
)

// GetSlvcmd8intraw The raw bit for SPI slave CMD8 interrupt.
func (r *RegisterDmaintrawType) GetSlvcmd8intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintrawFieldSlvcmd8intrawMask) != 0
}

// SetSlvcmd8intraw The raw bit for SPI slave CMD8 interrupt.
func (r *RegisterDmaintrawType) SetSlvcmd8intraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintrawFieldSlvcmd8intrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintrawFieldSlvcmd8intrawMask)
	}
}

const (
	RegisterDmaintrawFieldSlvcmd9intrawShift = 14
	RegisterDmaintrawFieldSlvcmd9intrawMask  = 0x4000
)

// GetSlvcmd9intraw The raw bit for SPI slave CMD9 interrupt.
func (r *RegisterDmaintrawType) GetSlvcmd9intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintrawFieldSlvcmd9intrawMask) != 0
}

// SetSlvcmd9intraw The raw bit for SPI slave CMD9 interrupt.
func (r *RegisterDmaintrawType) SetSlvcmd9intraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintrawFieldSlvcmd9intrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintrawFieldSlvcmd9intrawMask)
	}
}

const (
	RegisterDmaintrawFieldSlvcmdaintrawShift = 15
	RegisterDmaintrawFieldSlvcmdaintrawMask  = 0x8000
)

// GetSlvcmdaintraw The raw bit for SPI slave CMDA interrupt.
func (r *RegisterDmaintrawType) GetSlvcmdaintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintrawFieldSlvcmdaintrawMask) != 0
}

// SetSlvcmdaintraw The raw bit for SPI slave CMDA interrupt.
func (r *RegisterDmaintrawType) SetSlvcmdaintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintrawFieldSlvcmdaintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintrawFieldSlvcmdaintrawMask)
	}
}

// RegisterDmaintstType SPI DMA interrupt status register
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

const (
	RegisterDmaintstFieldInfifofullerrintstShift = 9
	RegisterDmaintstFieldInfifofullerrintstMask  = 0x200
)

// GetInfifofullerrintst The status bit for infifo full error.
func (r *RegisterDmaintstType) GetInfifofullerrintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintstFieldInfifofullerrintstMask) != 0
}

const (
	RegisterDmaintstFieldOutfifoemptyerrintstShift = 10
	RegisterDmaintstFieldOutfifoemptyerrintstMask  = 0x400
)

// GetOutfifoemptyerrintst The status bit for outfifo empty error.
func (r *RegisterDmaintstType) GetOutfifoemptyerrintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintstFieldOutfifoemptyerrintstMask) != 0
}

const (
	RegisterDmaintstFieldSlvcmd6intstShift = 11
	RegisterDmaintstFieldSlvcmd6intstMask  = 0x800
)

// GetSlvcmd6intst The status bit for SPI slave CMD6 interrupt.
func (r *RegisterDmaintstType) GetSlvcmd6intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintstFieldSlvcmd6intstMask) != 0
}

// SetSlvcmd6intst The status bit for SPI slave CMD6 interrupt.
func (r *RegisterDmaintstType) SetSlvcmd6intst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintstFieldSlvcmd6intstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintstFieldSlvcmd6intstMask)
	}
}

const (
	RegisterDmaintstFieldSlvcmd7intstShift = 12
	RegisterDmaintstFieldSlvcmd7intstMask  = 0x1000
)

// GetSlvcmd7intst The status bit for SPI slave CMD7 interrupt.
func (r *RegisterDmaintstType) GetSlvcmd7intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintstFieldSlvcmd7intstMask) != 0
}

// SetSlvcmd7intst The status bit for SPI slave CMD7 interrupt.
func (r *RegisterDmaintstType) SetSlvcmd7intst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintstFieldSlvcmd7intstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintstFieldSlvcmd7intstMask)
	}
}

const (
	RegisterDmaintstFieldSlvcmd8intstShift = 13
	RegisterDmaintstFieldSlvcmd8intstMask  = 0x2000
)

// GetSlvcmd8intst The status bit for SPI slave CMD8 interrupt.
func (r *RegisterDmaintstType) GetSlvcmd8intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintstFieldSlvcmd8intstMask) != 0
}

// SetSlvcmd8intst The status bit for SPI slave CMD8 interrupt.
func (r *RegisterDmaintstType) SetSlvcmd8intst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintstFieldSlvcmd8intstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintstFieldSlvcmd8intstMask)
	}
}

const (
	RegisterDmaintstFieldSlvcmd9intstShift = 14
	RegisterDmaintstFieldSlvcmd9intstMask  = 0x4000
)

// GetSlvcmd9intst The status bit for SPI slave CMD9 interrupt.
func (r *RegisterDmaintstType) GetSlvcmd9intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintstFieldSlvcmd9intstMask) != 0
}

// SetSlvcmd9intst The status bit for SPI slave CMD9 interrupt.
func (r *RegisterDmaintstType) SetSlvcmd9intst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintstFieldSlvcmd9intstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintstFieldSlvcmd9intstMask)
	}
}

const (
	RegisterDmaintstFieldSlvcmdaintstShift = 15
	RegisterDmaintstFieldSlvcmdaintstMask  = 0x8000
)

// GetSlvcmdaintst The status bit for SPI slave CMDA interrupt.
func (r *RegisterDmaintstType) GetSlvcmdaintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintstFieldSlvcmdaintstMask) != 0
}

// SetSlvcmdaintst The status bit for SPI slave CMDA interrupt.
func (r *RegisterDmaintstType) SetSlvcmdaintst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintstFieldSlvcmdaintstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintstFieldSlvcmdaintstMask)
	}
}

// RegisterDmaintclrType SPI DMA interrupt clear register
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

// GetInlinkdscremptyintclr The clear bit for lack of enough inlink descriptors. Can be configured in CONF state.
func (r *RegisterDmaintclrType) GetInlinkdscremptyintclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintclrFieldInlinkdscremptyintclrMask) != 0
}

// SetInlinkdscremptyintclr The clear bit for lack of enough inlink descriptors. Can be configured in CONF state.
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

// GetOutlinkdscrerrorintclr The clear bit for outlink descriptor error. Can be configured in CONF state.
func (r *RegisterDmaintclrType) GetOutlinkdscrerrorintclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintclrFieldOutlinkdscrerrorintclrMask) != 0
}

// SetOutlinkdscrerrorintclr The clear bit for outlink descriptor error. Can be configured in CONF state.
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

// GetInlinkdscrerrorintclr The clear bit for inlink descriptor error. Can be configured in CONF state.
func (r *RegisterDmaintclrType) GetInlinkdscrerrorintclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintclrFieldInlinkdscrerrorintclrMask) != 0
}

// SetInlinkdscrerrorintclr The clear bit for inlink descriptor error. Can be configured in CONF state.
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

// GetIndoneintclr The clear bit for completing usage of a inlink descriptor. Can be configured in CONF state.
func (r *RegisterDmaintclrType) GetIndoneintclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintclrFieldIndoneintclrMask) != 0
}

// SetIndoneintclr The clear bit for completing usage of a inlink descriptor. Can be configured in CONF state.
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

// GetInerreofintclr The clear bit for receiving error. Can be configured in CONF state.
func (r *RegisterDmaintclrType) GetInerreofintclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintclrFieldInerreofintclrMask) != 0
}

// SetInerreofintclr The clear bit for receiving error. Can be configured in CONF state.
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

// GetInsuceofintclr The clear bit for completing receiving all the packets from host. Can be configured in CONF state.
func (r *RegisterDmaintclrType) GetInsuceofintclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintclrFieldInsuceofintclrMask) != 0
}

// SetInsuceofintclr The clear bit for completing receiving all the packets from host. Can be configured in CONF state.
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

// GetOutdoneintclr The clear bit for completing usage of a outlink descriptor. Can be configured in CONF state.
func (r *RegisterDmaintclrType) GetOutdoneintclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintclrFieldOutdoneintclrMask) != 0
}

// SetOutdoneintclr The clear bit for completing usage of a outlink descriptor. Can be configured in CONF state.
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

// GetOuteofintclr The clear bit for sending a packet to host done. Can be configured in CONF state.
func (r *RegisterDmaintclrType) GetOuteofintclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintclrFieldOuteofintclrMask) != 0
}

// SetOuteofintclr The clear bit for sending a packet to host done. Can be configured in CONF state.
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

// GetOuttotaleofintclr The clear bit for sending all the packets to host done. Can be configured in CONF state.
func (r *RegisterDmaintclrType) GetOuttotaleofintclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintclrFieldOuttotaleofintclrMask) != 0
}

// SetOuttotaleofintclr The clear bit for sending all the packets to host done. Can be configured in CONF state.
func (r *RegisterDmaintclrType) SetOuttotaleofintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintclrFieldOuttotaleofintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintclrFieldOuttotaleofintclrMask)
	}
}

const (
	RegisterDmaintclrFieldInfifofullerrintclrShift = 9
	RegisterDmaintclrFieldInfifofullerrintclrMask  = 0x200
)

// GetInfifofullerrintclr 1: Clear SPI_INFIFO_FULL_ERR_INT_RAW. 0: not valid. Can be changed by CONF_buf.
func (r *RegisterDmaintclrType) GetInfifofullerrintclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintclrFieldInfifofullerrintclrMask) != 0
}

// SetInfifofullerrintclr 1: Clear SPI_INFIFO_FULL_ERR_INT_RAW. 0: not valid. Can be changed by CONF_buf.
func (r *RegisterDmaintclrType) SetInfifofullerrintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintclrFieldInfifofullerrintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintclrFieldInfifofullerrintclrMask)
	}
}

const (
	RegisterDmaintclrFieldOutfifoemptyerrintclrShift = 10
	RegisterDmaintclrFieldOutfifoemptyerrintclrMask  = 0x400
)

// GetOutfifoemptyerrintclr 1: Clear SPI_OUTFIFO_EMPTY_ERR_INT_RAW signal. 0: not valid. Can be changed by CONF_buf.
func (r *RegisterDmaintclrType) GetOutfifoemptyerrintclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintclrFieldOutfifoemptyerrintclrMask) != 0
}

// SetOutfifoemptyerrintclr 1: Clear SPI_OUTFIFO_EMPTY_ERR_INT_RAW signal. 0: not valid. Can be changed by CONF_buf.
func (r *RegisterDmaintclrType) SetOutfifoemptyerrintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintclrFieldOutfifoemptyerrintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintclrFieldOutfifoemptyerrintclrMask)
	}
}

const (
	RegisterDmaintclrFieldSlvcmd6intclrShift = 11
	RegisterDmaintclrFieldSlvcmd6intclrMask  = 0x800
)

// GetSlvcmd6intclr The clear bit for SPI slave CMD6 interrupt.
func (r *RegisterDmaintclrType) GetSlvcmd6intclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintclrFieldSlvcmd6intclrMask) != 0
}

// SetSlvcmd6intclr The clear bit for SPI slave CMD6 interrupt.
func (r *RegisterDmaintclrType) SetSlvcmd6intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintclrFieldSlvcmd6intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintclrFieldSlvcmd6intclrMask)
	}
}

const (
	RegisterDmaintclrFieldSlvcmd7intclrShift = 12
	RegisterDmaintclrFieldSlvcmd7intclrMask  = 0x1000
)

// GetSlvcmd7intclr The clear bit for SPI slave CMD7 interrupt.
func (r *RegisterDmaintclrType) GetSlvcmd7intclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintclrFieldSlvcmd7intclrMask) != 0
}

// SetSlvcmd7intclr The clear bit for SPI slave CMD7 interrupt.
func (r *RegisterDmaintclrType) SetSlvcmd7intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintclrFieldSlvcmd7intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintclrFieldSlvcmd7intclrMask)
	}
}

const (
	RegisterDmaintclrFieldSlvcmd8intclrShift = 13
	RegisterDmaintclrFieldSlvcmd8intclrMask  = 0x2000
)

// GetSlvcmd8intclr The clear bit for SPI slave CMD8 interrupt.
func (r *RegisterDmaintclrType) GetSlvcmd8intclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintclrFieldSlvcmd8intclrMask) != 0
}

// SetSlvcmd8intclr The clear bit for SPI slave CMD8 interrupt.
func (r *RegisterDmaintclrType) SetSlvcmd8intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintclrFieldSlvcmd8intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintclrFieldSlvcmd8intclrMask)
	}
}

const (
	RegisterDmaintclrFieldSlvcmd9intclrShift = 14
	RegisterDmaintclrFieldSlvcmd9intclrMask  = 0x4000
)

// GetSlvcmd9intclr The clear bit for SPI slave CMD9 interrupt.
func (r *RegisterDmaintclrType) GetSlvcmd9intclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintclrFieldSlvcmd9intclrMask) != 0
}

// SetSlvcmd9intclr The clear bit for SPI slave CMD9 interrupt.
func (r *RegisterDmaintclrType) SetSlvcmd9intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintclrFieldSlvcmd9intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintclrFieldSlvcmd9intclrMask)
	}
}

const (
	RegisterDmaintclrFieldSlvcmdaintclrShift = 15
	RegisterDmaintclrFieldSlvcmdaintclrMask  = 0x8000
)

// GetSlvcmdaintclr The clear bit for SPI slave CMDA interrupt.
func (r *RegisterDmaintclrType) GetSlvcmdaintclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintclrFieldSlvcmdaintclrMask) != 0
}

// SetSlvcmdaintclr The clear bit for SPI slave CMDA interrupt.
func (r *RegisterDmaintclrType) SetSlvcmdaintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintclrFieldSlvcmdaintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintclrFieldSlvcmdaintclrMask)
	}
}

// RegisterInerreofdesaddrType The latest SPI DMA RX descriptor address receiving error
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

// RegisterInsuceofdesaddrType The latest SPI DMA eof RX descriptor address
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

// RegisterInlinkdscrType Current SPI DMA RX descriptor pointer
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

// RegisterInlinkdscrbf0Type Next SPI DMA RX descriptor pointer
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

// RegisterInlinkdscrbf1Type Current SPI DMA RX buffer pointer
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

// RegisterOuteofbfrdesaddrType The latest SPI DMA eof TX buffer address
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

// RegisterOuteofdesaddrType The latest SPI DMA eof TX descriptor address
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

// RegisterOutlinkdscrType Current SPI DMA TX descriptor pointer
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

// RegisterOutlinkdscrbf0Type Next SPI DMA TX descriptor pointer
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

// RegisterOutlinkdscrbf1Type Current SPI DMA TX buffer pointer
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

// RegisterDmaoutstatusType SPI DMA TX status
type RegisterDmaoutstatusType uint32

func (r *RegisterDmaoutstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaoutstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaoutstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaoutstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaoutstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaoutstatusFieldDmaoutdscraddrShift = 0
	RegisterDmaoutstatusFieldDmaoutdscraddrMask  = 0x3ffff
)

// GetDmaoutdscraddr SPI dma out descriptor address.
func (r *RegisterDmaoutstatusType) GetDmaoutdscraddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDmaoutstatusFieldDmaoutdscraddrMask) >> RegisterDmaoutstatusFieldDmaoutdscraddrShift)
}

const (
	RegisterDmaoutstatusFieldDmaoutdscrstateShift = 18
	RegisterDmaoutstatusFieldDmaoutdscrstateMask  = 0xc0000
)

// GetDmaoutdscrstate SPI dma out descriptor state.
func (r *RegisterDmaoutstatusType) GetDmaoutdscrstate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaoutstatusFieldDmaoutdscrstateMask) >> RegisterDmaoutstatusFieldDmaoutdscrstateShift)
}

const (
	RegisterDmaoutstatusFieldDmaoutstateShift = 20
	RegisterDmaoutstatusFieldDmaoutstateMask  = 0x700000
)

// GetDmaoutstate SPI dma out data state.
func (r *RegisterDmaoutstatusType) GetDmaoutstate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaoutstatusFieldDmaoutstateMask) >> RegisterDmaoutstatusFieldDmaoutstateShift)
}

const (
	RegisterDmaoutstatusFieldDmaoutfifocntShift = 23
	RegisterDmaoutstatusFieldDmaoutfifocntMask  = 0x3f800000
)

// GetDmaoutfifocnt The remains of SPI dma outfifo data.
func (r *RegisterDmaoutstatusType) GetDmaoutfifocnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaoutstatusFieldDmaoutfifocntMask) >> RegisterDmaoutstatusFieldDmaoutfifocntShift)
}

const (
	RegisterDmaoutstatusFieldDmaoutfifofullShift = 30
	RegisterDmaoutstatusFieldDmaoutfifofullMask  = 0x40000000
)

// GetDmaoutfifofull SPI dma outfifo is full.
func (r *RegisterDmaoutstatusType) GetDmaoutfifofull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaoutstatusFieldDmaoutfifofullMask) != 0
}

const (
	RegisterDmaoutstatusFieldDmaoutfifoemptyShift = 31
	RegisterDmaoutstatusFieldDmaoutfifoemptyMask  = 0x80000000
)

// GetDmaoutfifoempty SPI dma outfifo is empty.
func (r *RegisterDmaoutstatusType) GetDmaoutfifoempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaoutstatusFieldDmaoutfifoemptyMask) != 0
}

// RegisterDmainstatusType SPI DMA RX status
type RegisterDmainstatusType uint32

func (r *RegisterDmainstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmainstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmainstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmainstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmainstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmainstatusFieldDmaindscraddrShift = 0
	RegisterDmainstatusFieldDmaindscraddrMask  = 0x3ffff
)

// GetDmaindscraddr SPI dma in descriptor address.
func (r *RegisterDmainstatusType) GetDmaindscraddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDmainstatusFieldDmaindscraddrMask) >> RegisterDmainstatusFieldDmaindscraddrShift)
}

const (
	RegisterDmainstatusFieldDmaindscrstateShift = 18
	RegisterDmainstatusFieldDmaindscrstateMask  = 0xc0000
)

// GetDmaindscrstate SPI dma in descriptor state.
func (r *RegisterDmainstatusType) GetDmaindscrstate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmainstatusFieldDmaindscrstateMask) >> RegisterDmainstatusFieldDmaindscrstateShift)
}

const (
	RegisterDmainstatusFieldDmainstateShift = 20
	RegisterDmainstatusFieldDmainstateMask  = 0x700000
)

// GetDmainstate SPI dma in data state.
func (r *RegisterDmainstatusType) GetDmainstate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmainstatusFieldDmainstateMask) >> RegisterDmainstatusFieldDmainstateShift)
}

const (
	RegisterDmainstatusFieldDmainfifocntShift = 23
	RegisterDmainstatusFieldDmainfifocntMask  = 0x3f800000
)

// GetDmainfifocnt The remains of SPI dma infifo data.
func (r *RegisterDmainstatusType) GetDmainfifocnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmainstatusFieldDmainfifocntMask) >> RegisterDmainstatusFieldDmainfifocntShift)
}

const (
	RegisterDmainstatusFieldDmainfifofullShift = 30
	RegisterDmainstatusFieldDmainfifofullMask  = 0x40000000
)

// GetDmainfifofull SPI dma infifo is full.
func (r *RegisterDmainstatusType) GetDmainfifofull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmainstatusFieldDmainfifofullMask) != 0
}

const (
	RegisterDmainstatusFieldDmainfifoemptyShift = 31
	RegisterDmainstatusFieldDmainfifoemptyMask  = 0x80000000
)

// GetDmainfifoempty SPI dma infifo is empty.
func (r *RegisterDmainstatusType) GetDmainfifoempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmainstatusFieldDmainfifoemptyMask) != 0
}

// RegisterW0Type Data buffer 0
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

// GetBuf0 32 bits data buffer 0, transferred in the unit of byte. Byte addressable in slave half-duplex mode.
func (r *RegisterW0Type) GetBuf0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterW0FieldBuf0Mask) >> RegisterW0FieldBuf0Shift)
}

// SetBuf0 32 bits data buffer 0, transferred in the unit of byte. Byte addressable in slave half-duplex mode.
func (r *RegisterW0Type) SetBuf0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterW0FieldBuf0Mask)|(uint32(value)<<RegisterW0FieldBuf0Shift))
}

// RegisterW1Type Data buffer 1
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

// GetBuf1 32 bits data buffer 1, transferred in the unit of byte. Byte addressable in slave half-duplex mode.
func (r *RegisterW1Type) GetBuf1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterW1FieldBuf1Mask) >> RegisterW1FieldBuf1Shift)
}

// SetBuf1 32 bits data buffer 1, transferred in the unit of byte. Byte addressable in slave half-duplex mode.
func (r *RegisterW1Type) SetBuf1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterW1FieldBuf1Mask)|(uint32(value)<<RegisterW1FieldBuf1Shift))
}

// RegisterW2Type Data buffer 2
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

// GetBuf2 32 bits data buffer 2, transferred in the unit of byte. Byte addressable in slave half-duplex mode.
func (r *RegisterW2Type) GetBuf2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterW2FieldBuf2Mask) >> RegisterW2FieldBuf2Shift)
}

// SetBuf2 32 bits data buffer 2, transferred in the unit of byte. Byte addressable in slave half-duplex mode.
func (r *RegisterW2Type) SetBuf2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterW2FieldBuf2Mask)|(uint32(value)<<RegisterW2FieldBuf2Shift))
}

// RegisterW3Type Data buffer 3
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

// GetBuf3 32 bits data buffer 3, transferred in the unit of byte. Byte addressable in slave half-duplex mode.
func (r *RegisterW3Type) GetBuf3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterW3FieldBuf3Mask) >> RegisterW3FieldBuf3Shift)
}

// SetBuf3 32 bits data buffer 3, transferred in the unit of byte. Byte addressable in slave half-duplex mode.
func (r *RegisterW3Type) SetBuf3(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterW3FieldBuf3Mask)|(uint32(value)<<RegisterW3FieldBuf3Shift))
}

// RegisterW4Type Data buffer 4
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

// GetBuf4 32 bits data buffer 4, transferred in the unit of byte. Byte addressable in slave half-duplex mode.
func (r *RegisterW4Type) GetBuf4() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterW4FieldBuf4Mask) >> RegisterW4FieldBuf4Shift)
}

// SetBuf4 32 bits data buffer 4, transferred in the unit of byte. Byte addressable in slave half-duplex mode.
func (r *RegisterW4Type) SetBuf4(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterW4FieldBuf4Mask)|(uint32(value)<<RegisterW4FieldBuf4Shift))
}

// RegisterW5Type Data buffer 5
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

// GetBuf5 32 bits data buffer 5, transferred in the unit of byte. Byte addressable in slave half-duplex mode.
func (r *RegisterW5Type) GetBuf5() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterW5FieldBuf5Mask) >> RegisterW5FieldBuf5Shift)
}

// SetBuf5 32 bits data buffer 5, transferred in the unit of byte. Byte addressable in slave half-duplex mode.
func (r *RegisterW5Type) SetBuf5(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterW5FieldBuf5Mask)|(uint32(value)<<RegisterW5FieldBuf5Shift))
}

// RegisterW6Type Data buffer 6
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

// GetBuf6 32 bits data buffer 6, transferred in the unit of byte. Byte addressable in slave half-duplex mode.
func (r *RegisterW6Type) GetBuf6() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterW6FieldBuf6Mask) >> RegisterW6FieldBuf6Shift)
}

// SetBuf6 32 bits data buffer 6, transferred in the unit of byte. Byte addressable in slave half-duplex mode.
func (r *RegisterW6Type) SetBuf6(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterW6FieldBuf6Mask)|(uint32(value)<<RegisterW6FieldBuf6Shift))
}

// RegisterW7Type Data buffer 7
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

// GetBuf7 32 bits data buffer 7, transferred in the unit of byte. Byte addressable in slave half-duplex mode.
func (r *RegisterW7Type) GetBuf7() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterW7FieldBuf7Mask) >> RegisterW7FieldBuf7Shift)
}

// SetBuf7 32 bits data buffer 7, transferred in the unit of byte. Byte addressable in slave half-duplex mode.
func (r *RegisterW7Type) SetBuf7(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterW7FieldBuf7Mask)|(uint32(value)<<RegisterW7FieldBuf7Shift))
}

// RegisterW8Type Data buffer 8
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

// GetBuf8 32 bits data buffer 8, transferred in the unit of byte. Byte addressable in slave half-duplex mode.
func (r *RegisterW8Type) GetBuf8() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterW8FieldBuf8Mask) >> RegisterW8FieldBuf8Shift)
}

// SetBuf8 32 bits data buffer 8, transferred in the unit of byte. Byte addressable in slave half-duplex mode.
func (r *RegisterW8Type) SetBuf8(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterW8FieldBuf8Mask)|(uint32(value)<<RegisterW8FieldBuf8Shift))
}

// RegisterW9Type Data buffer 9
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

// GetBuf9 32 bits data buffer 9, transferred in the unit of byte. Byte addressable in slave half-duplex mode.
func (r *RegisterW9Type) GetBuf9() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterW9FieldBuf9Mask) >> RegisterW9FieldBuf9Shift)
}

// SetBuf9 32 bits data buffer 9, transferred in the unit of byte. Byte addressable in slave half-duplex mode.
func (r *RegisterW9Type) SetBuf9(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterW9FieldBuf9Mask)|(uint32(value)<<RegisterW9FieldBuf9Shift))
}

// RegisterW10Type Data buffer 10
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

// GetBuf10 32 bits data buffer 10, transferred in the unit of byte. Byte addressable in slave half-duplex mode.
func (r *RegisterW10Type) GetBuf10() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterW10FieldBuf10Mask) >> RegisterW10FieldBuf10Shift)
}

// SetBuf10 32 bits data buffer 10, transferred in the unit of byte. Byte addressable in slave half-duplex mode.
func (r *RegisterW10Type) SetBuf10(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterW10FieldBuf10Mask)|(uint32(value)<<RegisterW10FieldBuf10Shift))
}

// RegisterW11Type Data buffer 11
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

// GetBuf11 32 bits data buffer 11, transferred in the unit of byte. Byte addressable in slave half-duplex mode.
func (r *RegisterW11Type) GetBuf11() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterW11FieldBuf11Mask) >> RegisterW11FieldBuf11Shift)
}

// SetBuf11 32 bits data buffer 11, transferred in the unit of byte. Byte addressable in slave half-duplex mode.
func (r *RegisterW11Type) SetBuf11(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterW11FieldBuf11Mask)|(uint32(value)<<RegisterW11FieldBuf11Shift))
}

// RegisterW12Type Data buffer 12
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

// GetBuf12 32 bits data buffer 12, transferred in the unit of byte. Byte addressable in slave half-duplex mode.
func (r *RegisterW12Type) GetBuf12() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterW12FieldBuf12Mask) >> RegisterW12FieldBuf12Shift)
}

// SetBuf12 32 bits data buffer 12, transferred in the unit of byte. Byte addressable in slave half-duplex mode.
func (r *RegisterW12Type) SetBuf12(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterW12FieldBuf12Mask)|(uint32(value)<<RegisterW12FieldBuf12Shift))
}

// RegisterW13Type Data buffer 13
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

// GetBuf13 32 bits data buffer 13, transferred in the unit of byte. Byte addressable in slave half-duplex mode.
func (r *RegisterW13Type) GetBuf13() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterW13FieldBuf13Mask) >> RegisterW13FieldBuf13Shift)
}

// SetBuf13 32 bits data buffer 13, transferred in the unit of byte. Byte addressable in slave half-duplex mode.
func (r *RegisterW13Type) SetBuf13(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterW13FieldBuf13Mask)|(uint32(value)<<RegisterW13FieldBuf13Shift))
}

// RegisterW14Type Data buffer 14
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

// GetBuf14 32 bits data buffer 14, transferred in the unit of byte. Byte addressable in slave half-duplex mode.
func (r *RegisterW14Type) GetBuf14() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterW14FieldBuf14Mask) >> RegisterW14FieldBuf14Shift)
}

// SetBuf14 32 bits data buffer 14, transferred in the unit of byte. Byte addressable in slave half-duplex mode.
func (r *RegisterW14Type) SetBuf14(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterW14FieldBuf14Mask)|(uint32(value)<<RegisterW14FieldBuf14Shift))
}

// RegisterW15Type Data buffer 15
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

// GetBuf15 32 bits data buffer 15, transferred in the unit of byte. Byte addressable in slave half-duplex mode.
func (r *RegisterW15Type) GetBuf15() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterW15FieldBuf15Mask) >> RegisterW15FieldBuf15Shift)
}

// SetBuf15 32 bits data buffer 15, transferred in the unit of byte. Byte addressable in slave half-duplex mode.
func (r *RegisterW15Type) SetBuf15(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterW15FieldBuf15Mask)|(uint32(value)<<RegisterW15FieldBuf15Shift))
}

// RegisterW16Type Data buffer 16
type RegisterW16Type uint32

func (r *RegisterW16Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterW16Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterW16Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterW16Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterW16Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterW16FieldBuf16Shift = 0
	RegisterW16FieldBuf16Mask  = 0xffffffff
)

// GetBuf16 32 bits data buffer 16, transferred in the unit of byte. Byte addressable in slave half-duplex mode.
func (r *RegisterW16Type) GetBuf16() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterW16FieldBuf16Mask) >> RegisterW16FieldBuf16Shift)
}

// SetBuf16 32 bits data buffer 16, transferred in the unit of byte. Byte addressable in slave half-duplex mode.
func (r *RegisterW16Type) SetBuf16(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterW16FieldBuf16Mask)|(uint32(value)<<RegisterW16FieldBuf16Shift))
}

// RegisterW17Type Data buffer 17
type RegisterW17Type uint32

func (r *RegisterW17Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterW17Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterW17Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterW17Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterW17Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterW17FieldBuf17Shift = 0
	RegisterW17FieldBuf17Mask  = 0xffffffff
)

// GetBuf17 32 bits data buffer 17, transferred in the unit of byte. Byte addressable in slave half-duplex mode.
func (r *RegisterW17Type) GetBuf17() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterW17FieldBuf17Mask) >> RegisterW17FieldBuf17Shift)
}

// SetBuf17 32 bits data buffer 17, transferred in the unit of byte. Byte addressable in slave half-duplex mode.
func (r *RegisterW17Type) SetBuf17(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterW17FieldBuf17Mask)|(uint32(value)<<RegisterW17FieldBuf17Shift))
}

// RegisterDinmodeType SPI input delay mode configuration
type RegisterDinmodeType uint32

func (r *RegisterDinmodeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDinmodeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDinmodeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDinmodeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDinmodeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDinmodeFieldDin0modeShift = 0
	RegisterDinmodeFieldDin0modeMask  = 0x7
)

// GetDin0mode the input signals are delayed by system clock cycles, 0: input without delayed, 1: input with the posedge of clk_apb,2 input with the negedge of clk_apb, 3: input with the spi_clk. Can be configured in CONF state.
func (r *RegisterDinmodeType) GetDin0mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinmodeFieldDin0modeMask) >> RegisterDinmodeFieldDin0modeShift)
}

// SetDin0mode the input signals are delayed by system clock cycles, 0: input without delayed, 1: input with the posedge of clk_apb,2 input with the negedge of clk_apb, 3: input with the spi_clk. Can be configured in CONF state.
func (r *RegisterDinmodeType) SetDin0mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinmodeFieldDin0modeMask)|(uint32(value)<<RegisterDinmodeFieldDin0modeShift))
}

const (
	RegisterDinmodeFieldDin1modeShift = 3
	RegisterDinmodeFieldDin1modeMask  = 0x38
)

// GetDin1mode the input signals are delayed by system clock cycles, 0: input without delayed, 1: input with the posedge of clk_apb,2 input with the negedge of clk_apb, 3: input with the spi_clk. Can be configured in CONF state.
func (r *RegisterDinmodeType) GetDin1mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinmodeFieldDin1modeMask) >> RegisterDinmodeFieldDin1modeShift)
}

// SetDin1mode the input signals are delayed by system clock cycles, 0: input without delayed, 1: input with the posedge of clk_apb,2 input with the negedge of clk_apb, 3: input with the spi_clk. Can be configured in CONF state.
func (r *RegisterDinmodeType) SetDin1mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinmodeFieldDin1modeMask)|(uint32(value)<<RegisterDinmodeFieldDin1modeShift))
}

const (
	RegisterDinmodeFieldDin2modeShift = 6
	RegisterDinmodeFieldDin2modeMask  = 0x1c0
)

// GetDin2mode the input signals are delayed by system clock cycles, 0: input without delayed, 1: input with the posedge of clk_apb,2 input with the negedge of clk_apb, 3: input with the spi_clk. Can be configured in CONF state.
func (r *RegisterDinmodeType) GetDin2mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinmodeFieldDin2modeMask) >> RegisterDinmodeFieldDin2modeShift)
}

// SetDin2mode the input signals are delayed by system clock cycles, 0: input without delayed, 1: input with the posedge of clk_apb,2 input with the negedge of clk_apb, 3: input with the spi_clk. Can be configured in CONF state.
func (r *RegisterDinmodeType) SetDin2mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinmodeFieldDin2modeMask)|(uint32(value)<<RegisterDinmodeFieldDin2modeShift))
}

const (
	RegisterDinmodeFieldDin3modeShift = 9
	RegisterDinmodeFieldDin3modeMask  = 0xe00
)

// GetDin3mode the input signals are delayed by system clock cycles, 0: input without delayed, 1: input with the posedge of clk_apb,2 input with the negedge of clk_apb, 3: input with the spi_clk. Can be configured in CONF state.
func (r *RegisterDinmodeType) GetDin3mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinmodeFieldDin3modeMask) >> RegisterDinmodeFieldDin3modeShift)
}

// SetDin3mode the input signals are delayed by system clock cycles, 0: input without delayed, 1: input with the posedge of clk_apb,2 input with the negedge of clk_apb, 3: input with the spi_clk. Can be configured in CONF state.
func (r *RegisterDinmodeType) SetDin3mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinmodeFieldDin3modeMask)|(uint32(value)<<RegisterDinmodeFieldDin3modeShift))
}

const (
	RegisterDinmodeFieldDin4modeShift = 12
	RegisterDinmodeFieldDin4modeMask  = 0x7000
)

// GetDin4mode the input signals are delayed by system clock cycles, 0: input without delayed, 1: input with the posedge of clk_apb,2 input with the negedge of clk_apb, 3: input with the spi_clk. Can be configured in CONF state.
func (r *RegisterDinmodeType) GetDin4mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinmodeFieldDin4modeMask) >> RegisterDinmodeFieldDin4modeShift)
}

// SetDin4mode the input signals are delayed by system clock cycles, 0: input without delayed, 1: input with the posedge of clk_apb,2 input with the negedge of clk_apb, 3: input with the spi_clk. Can be configured in CONF state.
func (r *RegisterDinmodeType) SetDin4mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinmodeFieldDin4modeMask)|(uint32(value)<<RegisterDinmodeFieldDin4modeShift))
}

const (
	RegisterDinmodeFieldDin5modeShift = 15
	RegisterDinmodeFieldDin5modeMask  = 0x38000
)

// GetDin5mode the input signals are delayed by system clock cycles, 0: input without delayed, 1: input with the posedge of clk_apb,2 input with the negedge of clk_apb, 3: input with the spi_clk. Can be configured in CONF state.
func (r *RegisterDinmodeType) GetDin5mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinmodeFieldDin5modeMask) >> RegisterDinmodeFieldDin5modeShift)
}

// SetDin5mode the input signals are delayed by system clock cycles, 0: input without delayed, 1: input with the posedge of clk_apb,2 input with the negedge of clk_apb, 3: input with the spi_clk. Can be configured in CONF state.
func (r *RegisterDinmodeType) SetDin5mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinmodeFieldDin5modeMask)|(uint32(value)<<RegisterDinmodeFieldDin5modeShift))
}

const (
	RegisterDinmodeFieldDin6modeShift = 18
	RegisterDinmodeFieldDin6modeMask  = 0x1c0000
)

// GetDin6mode the input signals are delayed by system clock cycles, 0: input without delayed, 1: input with the posedge of clk_apb,2 input with the negedge of clk_apb, 3: input with the spi_clk. Can be configured in CONF state.
func (r *RegisterDinmodeType) GetDin6mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinmodeFieldDin6modeMask) >> RegisterDinmodeFieldDin6modeShift)
}

// SetDin6mode the input signals are delayed by system clock cycles, 0: input without delayed, 1: input with the posedge of clk_apb,2 input with the negedge of clk_apb, 3: input with the spi_clk. Can be configured in CONF state.
func (r *RegisterDinmodeType) SetDin6mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinmodeFieldDin6modeMask)|(uint32(value)<<RegisterDinmodeFieldDin6modeShift))
}

const (
	RegisterDinmodeFieldDin7modeShift = 21
	RegisterDinmodeFieldDin7modeMask  = 0xe00000
)

// GetDin7mode the input signals are delayed by system clock cycles, 0: input without delayed, 1: input with the posedge of clk_apb,2 input with the negedge of clk_apb, 3: input with the spi_clk. Can be configured in CONF state.
func (r *RegisterDinmodeType) GetDin7mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinmodeFieldDin7modeMask) >> RegisterDinmodeFieldDin7modeShift)
}

// SetDin7mode the input signals are delayed by system clock cycles, 0: input without delayed, 1: input with the posedge of clk_apb,2 input with the negedge of clk_apb, 3: input with the spi_clk. Can be configured in CONF state.
func (r *RegisterDinmodeType) SetDin7mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinmodeFieldDin7modeMask)|(uint32(value)<<RegisterDinmodeFieldDin7modeShift))
}

const (
	RegisterDinmodeFieldTimingclkenaShift = 24
	RegisterDinmodeFieldTimingclkenaMask  = 0x1000000
)

// GetTimingclkena 1:enable hclk in spi_timing.v. 0: disable it. Can be configured in CONF state.
func (r *RegisterDinmodeType) GetTimingclkena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDinmodeFieldTimingclkenaMask) != 0
}

// SetTimingclkena 1:enable hclk in spi_timing.v. 0: disable it. Can be configured in CONF state.
func (r *RegisterDinmodeType) SetTimingclkena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDinmodeFieldTimingclkenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDinmodeFieldTimingclkenaMask)
	}
}

// RegisterDinnumType SPI input delay number configuration
type RegisterDinnumType uint32

func (r *RegisterDinnumType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDinnumType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDinnumType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDinnumType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDinnumType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDinnumFieldDin0numShift = 0
	RegisterDinnumFieldDin0numMask  = 0x3
)

// GetDin0num the input signals are delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterDinnumType) GetDin0num() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinnumFieldDin0numMask) >> RegisterDinnumFieldDin0numShift)
}

// SetDin0num the input signals are delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterDinnumType) SetDin0num(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinnumFieldDin0numMask)|(uint32(value)<<RegisterDinnumFieldDin0numShift))
}

const (
	RegisterDinnumFieldDin1numShift = 2
	RegisterDinnumFieldDin1numMask  = 0xc
)

// GetDin1num the input signals are delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterDinnumType) GetDin1num() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinnumFieldDin1numMask) >> RegisterDinnumFieldDin1numShift)
}

// SetDin1num the input signals are delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterDinnumType) SetDin1num(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinnumFieldDin1numMask)|(uint32(value)<<RegisterDinnumFieldDin1numShift))
}

const (
	RegisterDinnumFieldDin2numShift = 4
	RegisterDinnumFieldDin2numMask  = 0x30
)

// GetDin2num the input signals are delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterDinnumType) GetDin2num() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinnumFieldDin2numMask) >> RegisterDinnumFieldDin2numShift)
}

// SetDin2num the input signals are delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterDinnumType) SetDin2num(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinnumFieldDin2numMask)|(uint32(value)<<RegisterDinnumFieldDin2numShift))
}

const (
	RegisterDinnumFieldDin3numShift = 6
	RegisterDinnumFieldDin3numMask  = 0xc0
)

// GetDin3num the input signals are delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterDinnumType) GetDin3num() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinnumFieldDin3numMask) >> RegisterDinnumFieldDin3numShift)
}

// SetDin3num the input signals are delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterDinnumType) SetDin3num(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinnumFieldDin3numMask)|(uint32(value)<<RegisterDinnumFieldDin3numShift))
}

const (
	RegisterDinnumFieldDin4numShift = 8
	RegisterDinnumFieldDin4numMask  = 0x300
)

// GetDin4num the input signals are delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterDinnumType) GetDin4num() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinnumFieldDin4numMask) >> RegisterDinnumFieldDin4numShift)
}

// SetDin4num the input signals are delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterDinnumType) SetDin4num(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinnumFieldDin4numMask)|(uint32(value)<<RegisterDinnumFieldDin4numShift))
}

const (
	RegisterDinnumFieldDin5numShift = 10
	RegisterDinnumFieldDin5numMask  = 0xc00
)

// GetDin5num the input signals are delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterDinnumType) GetDin5num() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinnumFieldDin5numMask) >> RegisterDinnumFieldDin5numShift)
}

// SetDin5num the input signals are delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterDinnumType) SetDin5num(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinnumFieldDin5numMask)|(uint32(value)<<RegisterDinnumFieldDin5numShift))
}

const (
	RegisterDinnumFieldDin6numShift = 12
	RegisterDinnumFieldDin6numMask  = 0x3000
)

// GetDin6num the input signals are delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterDinnumType) GetDin6num() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinnumFieldDin6numMask) >> RegisterDinnumFieldDin6numShift)
}

// SetDin6num the input signals are delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterDinnumType) SetDin6num(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinnumFieldDin6numMask)|(uint32(value)<<RegisterDinnumFieldDin6numShift))
}

const (
	RegisterDinnumFieldDin7numShift = 14
	RegisterDinnumFieldDin7numMask  = 0xc000
)

// GetDin7num the input signals are delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterDinnumType) GetDin7num() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinnumFieldDin7numMask) >> RegisterDinnumFieldDin7numShift)
}

// SetDin7num the input signals are delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterDinnumType) SetDin7num(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinnumFieldDin7numMask)|(uint32(value)<<RegisterDinnumFieldDin7numShift))
}

// RegisterDoutmodeType SPI output delay mode configuration
type RegisterDoutmodeType uint32

func (r *RegisterDoutmodeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDoutmodeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDoutmodeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDoutmodeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDoutmodeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDoutmodeFieldDout0modeShift = 0
	RegisterDoutmodeFieldDout0modeMask  = 0x7
)

// GetDout0mode the output signals are delayed by system clock cycles, 0: output without delayed, 1: output with the posedge of clk_apb,2 output with the negedge of clk_apb, 3: output with the spi_clk. Can be configured in CONF state.
func (r *RegisterDoutmodeType) GetDout0mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDoutmodeFieldDout0modeMask) >> RegisterDoutmodeFieldDout0modeShift)
}

// SetDout0mode the output signals are delayed by system clock cycles, 0: output without delayed, 1: output with the posedge of clk_apb,2 output with the negedge of clk_apb, 3: output with the spi_clk. Can be configured in CONF state.
func (r *RegisterDoutmodeType) SetDout0mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDoutmodeFieldDout0modeMask)|(uint32(value)<<RegisterDoutmodeFieldDout0modeShift))
}

const (
	RegisterDoutmodeFieldDout1modeShift = 3
	RegisterDoutmodeFieldDout1modeMask  = 0x38
)

// GetDout1mode the output signals are delayed by system clock cycles, 0: output without delayed, 1: output with the posedge of clk_apb,2 output with the negedge of clk_apb, 3: output with the spi_clk. Can be configured in CONF state.
func (r *RegisterDoutmodeType) GetDout1mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDoutmodeFieldDout1modeMask) >> RegisterDoutmodeFieldDout1modeShift)
}

// SetDout1mode the output signals are delayed by system clock cycles, 0: output without delayed, 1: output with the posedge of clk_apb,2 output with the negedge of clk_apb, 3: output with the spi_clk. Can be configured in CONF state.
func (r *RegisterDoutmodeType) SetDout1mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDoutmodeFieldDout1modeMask)|(uint32(value)<<RegisterDoutmodeFieldDout1modeShift))
}

const (
	RegisterDoutmodeFieldDout2modeShift = 6
	RegisterDoutmodeFieldDout2modeMask  = 0x1c0
)

// GetDout2mode the output signals are delayed by system clock cycles, 0: output without delayed, 1: output with the posedge of clk_apb,2 output with the negedge of clk_apb, 3: output with the spi_clk. Can be configured in CONF state.
func (r *RegisterDoutmodeType) GetDout2mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDoutmodeFieldDout2modeMask) >> RegisterDoutmodeFieldDout2modeShift)
}

// SetDout2mode the output signals are delayed by system clock cycles, 0: output without delayed, 1: output with the posedge of clk_apb,2 output with the negedge of clk_apb, 3: output with the spi_clk. Can be configured in CONF state.
func (r *RegisterDoutmodeType) SetDout2mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDoutmodeFieldDout2modeMask)|(uint32(value)<<RegisterDoutmodeFieldDout2modeShift))
}

const (
	RegisterDoutmodeFieldDout3modeShift = 9
	RegisterDoutmodeFieldDout3modeMask  = 0xe00
)

// GetDout3mode the output signals are delayed by system clock cycles, 0: output without delayed, 1: output with the posedge of clk_apb,2 output with the negedge of clk_apb, 3: output with the spi_clk. Can be configured in CONF state.
func (r *RegisterDoutmodeType) GetDout3mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDoutmodeFieldDout3modeMask) >> RegisterDoutmodeFieldDout3modeShift)
}

// SetDout3mode the output signals are delayed by system clock cycles, 0: output without delayed, 1: output with the posedge of clk_apb,2 output with the negedge of clk_apb, 3: output with the spi_clk. Can be configured in CONF state.
func (r *RegisterDoutmodeType) SetDout3mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDoutmodeFieldDout3modeMask)|(uint32(value)<<RegisterDoutmodeFieldDout3modeShift))
}

const (
	RegisterDoutmodeFieldDout4modeShift = 12
	RegisterDoutmodeFieldDout4modeMask  = 0x7000
)

// GetDout4mode the output signals are delayed by system clock cycles, 0: output without delayed, 1: output with the posedge of clk_apb,2 output with the negedge of clk_apb, 3: output with the spi_clk. Can be configured in CONF state.
func (r *RegisterDoutmodeType) GetDout4mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDoutmodeFieldDout4modeMask) >> RegisterDoutmodeFieldDout4modeShift)
}

// SetDout4mode the output signals are delayed by system clock cycles, 0: output without delayed, 1: output with the posedge of clk_apb,2 output with the negedge of clk_apb, 3: output with the spi_clk. Can be configured in CONF state.
func (r *RegisterDoutmodeType) SetDout4mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDoutmodeFieldDout4modeMask)|(uint32(value)<<RegisterDoutmodeFieldDout4modeShift))
}

const (
	RegisterDoutmodeFieldDout5modeShift = 15
	RegisterDoutmodeFieldDout5modeMask  = 0x38000
)

// GetDout5mode the output signals are delayed by system clock cycles, 0: output without delayed, 1: output with the posedge of clk_apb,2 output with the negedge of clk_apb, 3: output with the spi_clk. Can be configured in CONF state.
func (r *RegisterDoutmodeType) GetDout5mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDoutmodeFieldDout5modeMask) >> RegisterDoutmodeFieldDout5modeShift)
}

// SetDout5mode the output signals are delayed by system clock cycles, 0: output without delayed, 1: output with the posedge of clk_apb,2 output with the negedge of clk_apb, 3: output with the spi_clk. Can be configured in CONF state.
func (r *RegisterDoutmodeType) SetDout5mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDoutmodeFieldDout5modeMask)|(uint32(value)<<RegisterDoutmodeFieldDout5modeShift))
}

const (
	RegisterDoutmodeFieldDout6modeShift = 18
	RegisterDoutmodeFieldDout6modeMask  = 0x1c0000
)

// GetDout6mode the output signals are delayed by system clock cycles, 0: output without delayed, 1: output with the posedge of clk_apb,2 output with the negedge of clk_apb, 3: output with the spi_clk. Can be configured in CONF state.
func (r *RegisterDoutmodeType) GetDout6mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDoutmodeFieldDout6modeMask) >> RegisterDoutmodeFieldDout6modeShift)
}

// SetDout6mode the output signals are delayed by system clock cycles, 0: output without delayed, 1: output with the posedge of clk_apb,2 output with the negedge of clk_apb, 3: output with the spi_clk. Can be configured in CONF state.
func (r *RegisterDoutmodeType) SetDout6mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDoutmodeFieldDout6modeMask)|(uint32(value)<<RegisterDoutmodeFieldDout6modeShift))
}

const (
	RegisterDoutmodeFieldDout7modeShift = 21
	RegisterDoutmodeFieldDout7modeMask  = 0xe00000
)

// GetDout7mode the output signals are delayed by system clock cycles, 0: output without delayed, 1: output with the posedge of clk_apb,2 output with the negedge of clk_apb, 3: output with the spi_clk. Can be configured in CONF state.
func (r *RegisterDoutmodeType) GetDout7mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDoutmodeFieldDout7modeMask) >> RegisterDoutmodeFieldDout7modeShift)
}

// SetDout7mode the output signals are delayed by system clock cycles, 0: output without delayed, 1: output with the posedge of clk_apb,2 output with the negedge of clk_apb, 3: output with the spi_clk. Can be configured in CONF state.
func (r *RegisterDoutmodeType) SetDout7mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDoutmodeFieldDout7modeMask)|(uint32(value)<<RegisterDoutmodeFieldDout7modeShift))
}

// RegisterDoutnumType SPI output delay number configuration
type RegisterDoutnumType uint32

func (r *RegisterDoutnumType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDoutnumType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDoutnumType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDoutnumType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDoutnumType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDoutnumFieldDout0numShift = 0
	RegisterDoutnumFieldDout0numMask  = 0x3
)

// GetDout0num the output signals are delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterDoutnumType) GetDout0num() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDoutnumFieldDout0numMask) >> RegisterDoutnumFieldDout0numShift)
}

// SetDout0num the output signals are delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterDoutnumType) SetDout0num(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDoutnumFieldDout0numMask)|(uint32(value)<<RegisterDoutnumFieldDout0numShift))
}

const (
	RegisterDoutnumFieldDout1numShift = 2
	RegisterDoutnumFieldDout1numMask  = 0xc
)

// GetDout1num the output signals are delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterDoutnumType) GetDout1num() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDoutnumFieldDout1numMask) >> RegisterDoutnumFieldDout1numShift)
}

// SetDout1num the output signals are delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterDoutnumType) SetDout1num(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDoutnumFieldDout1numMask)|(uint32(value)<<RegisterDoutnumFieldDout1numShift))
}

const (
	RegisterDoutnumFieldDout2numShift = 4
	RegisterDoutnumFieldDout2numMask  = 0x30
)

// GetDout2num the output signals are delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterDoutnumType) GetDout2num() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDoutnumFieldDout2numMask) >> RegisterDoutnumFieldDout2numShift)
}

// SetDout2num the output signals are delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterDoutnumType) SetDout2num(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDoutnumFieldDout2numMask)|(uint32(value)<<RegisterDoutnumFieldDout2numShift))
}

const (
	RegisterDoutnumFieldDout3numShift = 6
	RegisterDoutnumFieldDout3numMask  = 0xc0
)

// GetDout3num the output signals are delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterDoutnumType) GetDout3num() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDoutnumFieldDout3numMask) >> RegisterDoutnumFieldDout3numShift)
}

// SetDout3num the output signals are delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterDoutnumType) SetDout3num(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDoutnumFieldDout3numMask)|(uint32(value)<<RegisterDoutnumFieldDout3numShift))
}

const (
	RegisterDoutnumFieldDout4numShift = 8
	RegisterDoutnumFieldDout4numMask  = 0x300
)

// GetDout4num the output signals are delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterDoutnumType) GetDout4num() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDoutnumFieldDout4numMask) >> RegisterDoutnumFieldDout4numShift)
}

// SetDout4num the output signals are delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterDoutnumType) SetDout4num(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDoutnumFieldDout4numMask)|(uint32(value)<<RegisterDoutnumFieldDout4numShift))
}

const (
	RegisterDoutnumFieldDout5numShift = 10
	RegisterDoutnumFieldDout5numMask  = 0xc00
)

// GetDout5num the output signals are delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterDoutnumType) GetDout5num() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDoutnumFieldDout5numMask) >> RegisterDoutnumFieldDout5numShift)
}

// SetDout5num the output signals are delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterDoutnumType) SetDout5num(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDoutnumFieldDout5numMask)|(uint32(value)<<RegisterDoutnumFieldDout5numShift))
}

const (
	RegisterDoutnumFieldDout6numShift = 12
	RegisterDoutnumFieldDout6numMask  = 0x3000
)

// GetDout6num the output signals are delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterDoutnumType) GetDout6num() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDoutnumFieldDout6numMask) >> RegisterDoutnumFieldDout6numShift)
}

// SetDout6num the output signals are delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterDoutnumType) SetDout6num(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDoutnumFieldDout6numMask)|(uint32(value)<<RegisterDoutnumFieldDout6numShift))
}

const (
	RegisterDoutnumFieldDout7numShift = 14
	RegisterDoutnumFieldDout7numMask  = 0xc000
)

// GetDout7num the output signals are delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterDoutnumType) GetDout7num() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDoutnumFieldDout7numMask) >> RegisterDoutnumFieldDout7numShift)
}

// SetDout7num the output signals are delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterDoutnumType) SetDout7num(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDoutnumFieldDout7numMask)|(uint32(value)<<RegisterDoutnumFieldDout7numShift))
}

// RegisterLcdctrlType LCD frame control register
type RegisterLcdctrlType uint32

func (r *RegisterLcdctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLcdctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLcdctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLcdctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLcdctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLcdctrlFieldLcdhbfrontShift = 0
	RegisterLcdctrlFieldLcdhbfrontMask  = 0x7ff
)

// GetLcdhbfront It is the horizontal blank front porch of a frame. Can be configured in CONF state.
func (r *RegisterLcdctrlType) GetLcdhbfront() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLcdctrlFieldLcdhbfrontMask) >> RegisterLcdctrlFieldLcdhbfrontShift)
}

// SetLcdhbfront It is the horizontal blank front porch of a frame. Can be configured in CONF state.
func (r *RegisterLcdctrlType) SetLcdhbfront(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcdctrlFieldLcdhbfrontMask)|(uint32(value)<<RegisterLcdctrlFieldLcdhbfrontShift))
}

const (
	RegisterLcdctrlFieldLcdvaheightShift = 11
	RegisterLcdctrlFieldLcdvaheightMask  = 0x1ff800
)

// GetLcdvaheight It is the vertical active height of a frame. Can be configured in CONF state.
func (r *RegisterLcdctrlType) GetLcdvaheight() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLcdctrlFieldLcdvaheightMask) >> RegisterLcdctrlFieldLcdvaheightShift)
}

// SetLcdvaheight It is the vertical active height of a frame. Can be configured in CONF state.
func (r *RegisterLcdctrlType) SetLcdvaheight(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcdctrlFieldLcdvaheightMask)|(uint32(value)<<RegisterLcdctrlFieldLcdvaheightShift))
}

const (
	RegisterLcdctrlFieldLcdvtheightShift = 21
	RegisterLcdctrlFieldLcdvtheightMask  = 0x7fe00000
)

// GetLcdvtheight It is the vertical total height of a frame. Can be configured in CONF state.
func (r *RegisterLcdctrlType) GetLcdvtheight() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLcdctrlFieldLcdvtheightMask) >> RegisterLcdctrlFieldLcdvtheightShift)
}

// SetLcdvtheight It is the vertical total height of a frame. Can be configured in CONF state.
func (r *RegisterLcdctrlType) SetLcdvtheight(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcdctrlFieldLcdvtheightMask)|(uint32(value)<<RegisterLcdctrlFieldLcdvtheightShift))
}

const (
	RegisterLcdctrlFieldLcdmodeenShift = 31
	RegisterLcdctrlFieldLcdmodeenMask  = 0x80000000
)

// GetLcdmodeen 1: Enable LCD mode output vsync, hsync, de. 0: Disable. Can be configured in CONF state.
func (r *RegisterLcdctrlType) GetLcdmodeen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcdctrlFieldLcdmodeenMask) != 0
}

// SetLcdmodeen 1: Enable LCD mode output vsync, hsync, de. 0: Disable. Can be configured in CONF state.
func (r *RegisterLcdctrlType) SetLcdmodeen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcdctrlFieldLcdmodeenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcdctrlFieldLcdmodeenMask)
	}
}

// RegisterLcdctrl1Type LCD frame control1 register
type RegisterLcdctrl1Type uint32

func (r *RegisterLcdctrl1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLcdctrl1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLcdctrl1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLcdctrl1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLcdctrl1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLcdctrl1FieldLcdvbfrontShift = 0
	RegisterLcdctrl1FieldLcdvbfrontMask  = 0xff
)

// GetLcdvbfront It is the vertical blank front porch of a frame. Can be configured in CONF state.
func (r *RegisterLcdctrl1Type) GetLcdvbfront() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcdctrl1FieldLcdvbfrontMask) >> RegisterLcdctrl1FieldLcdvbfrontShift)
}

// SetLcdvbfront It is the vertical blank front porch of a frame. Can be configured in CONF state.
func (r *RegisterLcdctrl1Type) SetLcdvbfront(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcdctrl1FieldLcdvbfrontMask)|(uint32(value)<<RegisterLcdctrl1FieldLcdvbfrontShift))
}

const (
	RegisterLcdctrl1FieldLcdhawidthShift = 8
	RegisterLcdctrl1FieldLcdhawidthMask  = 0xfff00
)

// GetLcdhawidth It is the horizontal active width of a frame. Can be configured in CONF state.
func (r *RegisterLcdctrl1Type) GetLcdhawidth() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLcdctrl1FieldLcdhawidthMask) >> RegisterLcdctrl1FieldLcdhawidthShift)
}

// SetLcdhawidth It is the horizontal active width of a frame. Can be configured in CONF state.
func (r *RegisterLcdctrl1Type) SetLcdhawidth(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcdctrl1FieldLcdhawidthMask)|(uint32(value)<<RegisterLcdctrl1FieldLcdhawidthShift))
}

const (
	RegisterLcdctrl1FieldLcdhtwidthShift = 20
	RegisterLcdctrl1FieldLcdhtwidthMask  = 0xfff00000
)

// GetLcdhtwidth It is the horizontal total width of a frame. Can be configured in CONF state.
func (r *RegisterLcdctrl1Type) GetLcdhtwidth() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLcdctrl1FieldLcdhtwidthMask) >> RegisterLcdctrl1FieldLcdhtwidthShift)
}

// SetLcdhtwidth It is the horizontal total width of a frame. Can be configured in CONF state.
func (r *RegisterLcdctrl1Type) SetLcdhtwidth(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcdctrl1FieldLcdhtwidthMask)|(uint32(value)<<RegisterLcdctrl1FieldLcdhtwidthShift))
}

// RegisterLcdctrl2Type LCD frame control2 register
type RegisterLcdctrl2Type uint32

func (r *RegisterLcdctrl2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLcdctrl2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLcdctrl2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLcdctrl2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLcdctrl2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLcdctrl2FieldLcdvsyncwidthShift = 0
	RegisterLcdctrl2FieldLcdvsyncwidthMask  = 0x7f
)

// GetLcdvsyncwidth It is the position of spi_vsync active pulse in a line. Can be configured in CONF state.
func (r *RegisterLcdctrl2Type) GetLcdvsyncwidth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcdctrl2FieldLcdvsyncwidthMask) >> RegisterLcdctrl2FieldLcdvsyncwidthShift)
}

// SetLcdvsyncwidth It is the position of spi_vsync active pulse in a line. Can be configured in CONF state.
func (r *RegisterLcdctrl2Type) SetLcdvsyncwidth(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcdctrl2FieldLcdvsyncwidthMask)|(uint32(value)<<RegisterLcdctrl2FieldLcdvsyncwidthShift))
}

const (
	RegisterLcdctrl2FieldVsyncidlepolShift = 7
	RegisterLcdctrl2FieldVsyncidlepolMask  = 0x80
)

// GetVsyncidlepol It is the idle value of spi_vsync. Can be configured in CONF state.
func (r *RegisterLcdctrl2Type) GetVsyncidlepol() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcdctrl2FieldVsyncidlepolMask) != 0
}

// SetVsyncidlepol It is the idle value of spi_vsync. Can be configured in CONF state.
func (r *RegisterLcdctrl2Type) SetVsyncidlepol(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcdctrl2FieldVsyncidlepolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcdctrl2FieldVsyncidlepolMask)
	}
}

const (
	RegisterLcdctrl2FieldLcdhsyncwidthShift = 16
	RegisterLcdctrl2FieldLcdhsyncwidthMask  = 0x7f0000
)

// GetLcdhsyncwidth It is the position of spi_hsync active pulse in a line. Can be configured in CONF state.
func (r *RegisterLcdctrl2Type) GetLcdhsyncwidth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcdctrl2FieldLcdhsyncwidthMask) >> RegisterLcdctrl2FieldLcdhsyncwidthShift)
}

// SetLcdhsyncwidth It is the position of spi_hsync active pulse in a line. Can be configured in CONF state.
func (r *RegisterLcdctrl2Type) SetLcdhsyncwidth(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcdctrl2FieldLcdhsyncwidthMask)|(uint32(value)<<RegisterLcdctrl2FieldLcdhsyncwidthShift))
}

const (
	RegisterLcdctrl2FieldHsyncidlepolShift = 23
	RegisterLcdctrl2FieldHsyncidlepolMask  = 0x800000
)

// GetHsyncidlepol It is the idle value of spi_hsync. Can be configured in CONF state.
func (r *RegisterLcdctrl2Type) GetHsyncidlepol() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcdctrl2FieldHsyncidlepolMask) != 0
}

// SetHsyncidlepol It is the idle value of spi_hsync. Can be configured in CONF state.
func (r *RegisterLcdctrl2Type) SetHsyncidlepol(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcdctrl2FieldHsyncidlepolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcdctrl2FieldHsyncidlepolMask)
	}
}

const (
	RegisterLcdctrl2FieldLcdhsyncpositionShift = 24
	RegisterLcdctrl2FieldLcdhsyncpositionMask  = 0xff000000
)

// GetLcdhsyncposition It is the position of spi_hsync active pulse in a line. Can be configured in CONF state.
func (r *RegisterLcdctrl2Type) GetLcdhsyncposition() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcdctrl2FieldLcdhsyncpositionMask) >> RegisterLcdctrl2FieldLcdhsyncpositionShift)
}

// SetLcdhsyncposition It is the position of spi_hsync active pulse in a line. Can be configured in CONF state.
func (r *RegisterLcdctrl2Type) SetLcdhsyncposition(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcdctrl2FieldLcdhsyncpositionMask)|(uint32(value)<<RegisterLcdctrl2FieldLcdhsyncpositionShift))
}

// RegisterLcddmodeType LCD delay number
type RegisterLcddmodeType uint32

func (r *RegisterLcddmodeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLcddmodeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLcddmodeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLcddmodeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLcddmodeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLcddmodeFieldDdqsmodeShift = 0
	RegisterLcddmodeFieldDdqsmodeMask  = 0x7
)

// GetDdqsmode the output spi_dqs is delayed by system clock cycles, 0: output without delayed, 1: output with the posedge of clk_apb,2 output with the negedge of clk_apb, 3: output with the spi_clk. Can be configured in CONF state.
func (r *RegisterLcddmodeType) GetDdqsmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcddmodeFieldDdqsmodeMask) >> RegisterLcddmodeFieldDdqsmodeShift)
}

// SetDdqsmode the output spi_dqs is delayed by system clock cycles, 0: output without delayed, 1: output with the posedge of clk_apb,2 output with the negedge of clk_apb, 3: output with the spi_clk. Can be configured in CONF state.
func (r *RegisterLcddmodeType) SetDdqsmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcddmodeFieldDdqsmodeMask)|(uint32(value)<<RegisterLcddmodeFieldDdqsmodeShift))
}

const (
	RegisterLcddmodeFieldDcdmodeShift = 3
	RegisterLcddmodeFieldDcdmodeMask  = 0x38
)

// GetDcdmode the output spi_cd is delayed by system clock cycles, 0: output without delayed, 1: output with the posedge of clk_apb,2 output with the negedge of clk_apb, 3: output with the spi_clk. Can be configured in CONF state.
func (r *RegisterLcddmodeType) GetDcdmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcddmodeFieldDcdmodeMask) >> RegisterLcddmodeFieldDcdmodeShift)
}

// SetDcdmode the output spi_cd is delayed by system clock cycles, 0: output without delayed, 1: output with the posedge of clk_apb,2 output with the negedge of clk_apb, 3: output with the spi_clk. Can be configured in CONF state.
func (r *RegisterLcddmodeType) SetDcdmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcddmodeFieldDcdmodeMask)|(uint32(value)<<RegisterLcddmodeFieldDcdmodeShift))
}

const (
	RegisterLcddmodeFieldDdemodeShift = 6
	RegisterLcddmodeFieldDdemodeMask  = 0x1c0
)

// GetDdemode the output spi_de is delayed by system clock cycles, 0: output without delayed, 1: output with the posedge of clk_apb,2 output with the negedge of clk_apb, 3: output with the spi_clk. Can be configured in CONF state.
func (r *RegisterLcddmodeType) GetDdemode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcddmodeFieldDdemodeMask) >> RegisterLcddmodeFieldDdemodeShift)
}

// SetDdemode the output spi_de is delayed by system clock cycles, 0: output without delayed, 1: output with the posedge of clk_apb,2 output with the negedge of clk_apb, 3: output with the spi_clk. Can be configured in CONF state.
func (r *RegisterLcddmodeType) SetDdemode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcddmodeFieldDdemodeMask)|(uint32(value)<<RegisterLcddmodeFieldDdemodeShift))
}

const (
	RegisterLcddmodeFieldDhsyncmodeShift = 9
	RegisterLcddmodeFieldDhsyncmodeMask  = 0xe00
)

// GetDhsyncmode the output spi_hsync is delayed by system clock cycles, 0: output without delayed, 1: output with the posedge of clk_apb,2 output with the negedge of clk_apb, 3: output with the spi_clk. Can be configured in CONF state.
func (r *RegisterLcddmodeType) GetDhsyncmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcddmodeFieldDhsyncmodeMask) >> RegisterLcddmodeFieldDhsyncmodeShift)
}

// SetDhsyncmode the output spi_hsync is delayed by system clock cycles, 0: output without delayed, 1: output with the posedge of clk_apb,2 output with the negedge of clk_apb, 3: output with the spi_clk. Can be configured in CONF state.
func (r *RegisterLcddmodeType) SetDhsyncmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcddmodeFieldDhsyncmodeMask)|(uint32(value)<<RegisterLcddmodeFieldDhsyncmodeShift))
}

const (
	RegisterLcddmodeFieldDvsyncmodeShift = 12
	RegisterLcddmodeFieldDvsyncmodeMask  = 0x7000
)

// GetDvsyncmode the output spi_vsync is delayed by system clock cycles, 0: output without delayed, 1: output with the posedge of clk_apb,2 output with the negedge of clk_apb, 3: output with the spi_clk. Can be configured in CONF state.
func (r *RegisterLcddmodeType) GetDvsyncmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcddmodeFieldDvsyncmodeMask) >> RegisterLcddmodeFieldDvsyncmodeShift)
}

// SetDvsyncmode the output spi_vsync is delayed by system clock cycles, 0: output without delayed, 1: output with the posedge of clk_apb,2 output with the negedge of clk_apb, 3: output with the spi_clk. Can be configured in CONF state.
func (r *RegisterLcddmodeType) SetDvsyncmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcddmodeFieldDvsyncmodeMask)|(uint32(value)<<RegisterLcddmodeFieldDvsyncmodeShift))
}

const (
	RegisterLcddmodeFieldDeidlepolShift = 15
	RegisterLcddmodeFieldDeidlepolMask  = 0x8000
)

// GetDeidlepol It is the idle value of spi_de.
func (r *RegisterLcddmodeType) GetDeidlepol() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcddmodeFieldDeidlepolMask) != 0
}

// SetDeidlepol It is the idle value of spi_de.
func (r *RegisterLcddmodeType) SetDeidlepol(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcddmodeFieldDeidlepolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcddmodeFieldDeidlepolMask)
	}
}

const (
	RegisterLcddmodeFieldHsblankenShift = 16
	RegisterLcddmodeFieldHsblankenMask  = 0x10000
)

// GetHsblanken 1: The pulse of spi_hsync is out in vertical blanking lines in seg-trans or one trans. 0: spi_hsync pulse is valid only in active region lines in seg-trans.
func (r *RegisterLcddmodeType) GetHsblanken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcddmodeFieldHsblankenMask) != 0
}

// SetHsblanken 1: The pulse of spi_hsync is out in vertical blanking lines in seg-trans or one trans. 0: spi_hsync pulse is valid only in active region lines in seg-trans.
func (r *RegisterLcddmodeType) SetHsblanken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcddmodeFieldHsblankenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcddmodeFieldHsblankenMask)
	}
}

// RegisterLcddnumType LCD delay mode
type RegisterLcddnumType uint32

func (r *RegisterLcddnumType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLcddnumType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLcddnumType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLcddnumType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLcddnumType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLcddnumFieldDdqsnumShift = 0
	RegisterLcddnumFieldDdqsnumMask  = 0x3
)

// GetDdqsnum the output spi_dqs is delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterLcddnumType) GetDdqsnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcddnumFieldDdqsnumMask) >> RegisterLcddnumFieldDdqsnumShift)
}

// SetDdqsnum the output spi_dqs is delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterLcddnumType) SetDdqsnum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcddnumFieldDdqsnumMask)|(uint32(value)<<RegisterLcddnumFieldDdqsnumShift))
}

const (
	RegisterLcddnumFieldDcdnumShift = 2
	RegisterLcddnumFieldDcdnumMask  = 0xc
)

// GetDcdnum the output spi_cd is delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterLcddnumType) GetDcdnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcddnumFieldDcdnumMask) >> RegisterLcddnumFieldDcdnumShift)
}

// SetDcdnum the output spi_cd is delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterLcddnumType) SetDcdnum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcddnumFieldDcdnumMask)|(uint32(value)<<RegisterLcddnumFieldDcdnumShift))
}

const (
	RegisterLcddnumFieldDdenumShift = 4
	RegisterLcddnumFieldDdenumMask  = 0x30
)

// GetDdenum the output spi_de is delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterLcddnumType) GetDdenum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcddnumFieldDdenumMask) >> RegisterLcddnumFieldDdenumShift)
}

// SetDdenum the output spi_de is delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterLcddnumType) SetDdenum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcddnumFieldDdenumMask)|(uint32(value)<<RegisterLcddnumFieldDdenumShift))
}

const (
	RegisterLcddnumFieldDhsyncnumShift = 6
	RegisterLcddnumFieldDhsyncnumMask  = 0xc0
)

// GetDhsyncnum the output spi_hsync is delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterLcddnumType) GetDhsyncnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcddnumFieldDhsyncnumMask) >> RegisterLcddnumFieldDhsyncnumShift)
}

// SetDhsyncnum the output spi_hsync is delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterLcddnumType) SetDhsyncnum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcddnumFieldDhsyncnumMask)|(uint32(value)<<RegisterLcddnumFieldDhsyncnumShift))
}

const (
	RegisterLcddnumFieldDvsyncnumShift = 8
	RegisterLcddnumFieldDvsyncnumMask  = 0x300
)

// GetDvsyncnum the output spi_vsync is delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterLcddnumType) GetDvsyncnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcddnumFieldDvsyncnumMask) >> RegisterLcddnumFieldDvsyncnumShift)
}

// SetDvsyncnum the output spi_vsync is delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterLcddnumType) SetDvsyncnum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcddnumFieldDvsyncnumMask)|(uint32(value)<<RegisterLcddnumFieldDvsyncnumShift))
}

// RegisterRegdateType SPI version control
type RegisterRegdateType uint32

func (r *RegisterRegdateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRegdateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRegdateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRegdateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRegdateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRegdateFieldDateShift = 0
	RegisterRegdateFieldDateMask  = 0xfffffff
)

// GetDate SPI register version.
func (r *RegisterRegdateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRegdateFieldDateMask) >> RegisterRegdateFieldDateShift)
}

// SetDate SPI register version.
func (r *RegisterRegdateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegdateFieldDateMask)|(uint32(value)<<RegisterRegdateFieldDateShift))
}
